package p30

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p24"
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
	Fn6199(m)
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
	Fn6210(m, o, 11299312, as)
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
	base.MemoryCopy(m, u+11299320, int32(19687936), v)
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
	Fn6405(m, aB)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if w == 0 {
		B = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn6405(m, w)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn6405(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn6405(m, aD)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn93(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ap, d, c, aq, X, Y, j, ar, z, k, as, at, A, l, au int32
	var av, n, B, e, C, aw, Z, o, D, ax, ay, p, E, az, aA, q int32
	var aa, r, s, ab, aB, t, aC, aD, F, aE, aF, G, u, aG, aH, aI int32
	var aJ, aK, aL, ac, aM, ad, ae, af, aN, aO, H, I, aP, ag, J, ah int32
	var v, w, aQ, ai, aR, aS, aj, K, ak, L, N, aT, al, f, g, O int32
	var aU, am, x, P, aV, aW, y, Q, aX, aY, h, R, S, an, aZ, a0 int32
	var T, U, ao, a1, a2, V, i int32
	_ = aN
	W = 0
	ap = m.G0
	d = ap - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c == W {
		i = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq&64 != 0 {
		goto r
	}
	X = 262
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	Y = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar&4 != 0 {
		goto t
	}
	A = 8
	l = Y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == j {
		n = j
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+A))))
	if av != 0 {
		goto v
	}
	A = A + 24
	l = l + 1
	goto u
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return i
r:
	X = 6
	goto s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if uint32(e) < uint32(B) {
		goto w
	}
	C = e
x:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = aw & 4
	if Z != 0 {
		goto y
	}
	p = e
	E = e*24 + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == C {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+E))))
	if aA != 0 {
		q = p
		goto g
	}
	p = p + 1
	E = E + 24
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n
	goto f
t:
	z = 8
	k = Y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == j {
		n = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+z))))
	if at == 0 {
		z = z + 16
		k = k + 1
		goto A
	}
	n = k
	goto b
v:
	n = l
	goto b
d:
	if r == 0 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	if aB&4 == 0 {
		G = ab
		goto h
	}
	m.StepsLeft = b - 1
	t = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, t, aD, int32(156))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if aE&64 != 0 {
		G = t
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
	G = t
h:
	u = 0
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Fn3107(m, G, aG, aH, u, 1, d+16, u, u)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aJ != 0 {
		i = u
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aK&32 == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aL) <= uint32(int32(uint32(ac-1)>>2)) {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = *(*int32)(unsafe.Add(a, uint32(aM+ac)))
	if ad != 0 {
		i = ad
		goto a
	}
j:
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af == 0 {
		goto C
	}
	H = af
D:
	I = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(I+(aP|H)<<2)))
	if ag == -1 {
		goto k
	}
	J = ag + I
	ah = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ah == l1 {
		L = J
		goto l
	}
	v = J
	w = ah
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(aQ != H) != 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ai != aR {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn6380(m, w+16, l1+16, ai)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		L = v
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aj == -1 {
		goto k
	}
	K = aj + I
	ak = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ak != l1 {
		v = K
		w = ak
		goto E
	}
	L = K
l:
	N = L
F:
	if N != 0 {
		goto G
	}
	al = d + 12
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(g) < uint32(f) {
		goto H
	}
	O = g
I:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = aU & 4
	if am != 0 {
		goto J
	}
	y = g
	Q = g*24 + 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == O {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+Q))))
	if aY != 0 {
		h = y
		goto n
	}
	y = y + 1
	Q = Q + 24
	goto K
w:
	C = B
	goto x
c:
	r = 0
	goto d
g:
	if uint32(B) <= uint32(q) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != 0 {
		goto L
	}
	r = aa + q*24
	goto d
y:
	o = e
	D = e<<4 | 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == C {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+D))))
	if ay != 0 {
		q = o
		goto g
	}
	o = o + 1
	D = D + 16
	goto M
L:
	r = aa + q<<4
	goto d
B:
	i = 0
	goto a
i:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	aN = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = aO
	goto D
k:
	N = 0
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	i = aT
	goto a
o:
	goto f
H:
	O = f
	goto I
e:
	goto o
n:
	if uint32(f) <= uint32(h) {
		goto e
	}
	if am != 0 {
		goto N
	}
	T = h
	U = h*24 + 32
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == f-1 {
		goto p
	}
	ao = T + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+U))))
	if a2 == 0 {
		T = ao
		U = U + 24
		goto O
	}
	V = ao
q:
	*(*int32)(unsafe.Add(a, uint32(al))) = V
	goto o
J:
	x = g
	P = g<<4 | 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == O {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+P))))
	if aW != 0 {
		h = x
		goto n
	}
	x = x + 1
	P = P + 16
	goto P
p:
	V = f
	goto q
N:
	R = h
	S = h<<4 + 24
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == f-1 {
		goto p
	}
	an = R + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+S))))
	if a0 == 0 {
		R = an
		S = S + 16
		goto Q
	}
	V = an
	goto q
}
func Fn95(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, d, l, aa, c, C, ab, ac, ad, ae, af, ag, ah, ai, e int32
	var n, aj, ak, D, h, al, am, o, an, ao, E, i, F, ap, G, H int32
	var f, I, aq, J, K, g, L, N, ar, as, at, p, q, O, au, P int32
	var av, aw, ax, Q, ay, R, az, j, r, s, t, aA, aB, aC, aD, aE int32
	var aF, u, v, w, aG, S, x, y, z, T, U, V, A, W, B, aH int32
	var aI, aJ, aK, X, k int32
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Z
	l = Y * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if aa == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C == 0 {
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac != ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ae != af {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != ah {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C == ai {
		k = d
		goto b
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto k
	}
	h = e
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o != 0 {
		goto m
	}
	i = 0
n:
	F = 1
	if h != 0 {
		goto o
	}
	H = F
	f = al
	I = e
p:
	if i != 0 {
		goto q
	}
	K = F
	g = am
	L = e
r:
	if f == g {
		r = 1
		goto d
	}
	if K&((I|L)&H) == 0 {
		j = e
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != ar {
		j = e
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if as != at {
		j = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p != q {
		goto s
	}
t:
	if N == 2 {
		goto u
	}
	if h != 0 {
		goto v
	}
	Q = f + 56
w:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if i != 0 {
		goto x
	}
	R = g + 56
y:
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	j = base.B2i32(ay == az)
c:
	r = j
d:
	if r != 0 {
		k = d
		goto b
	}
a:
	X = 24
	d = d + X
	l = l - X
	goto g
z:
	m.StepsLeft = b
	return k
b:
	goto z
h:
	k = 0
	goto b
A:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if aA&4 == 0 {
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if aB&4 == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC != aD {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aE != aF {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if u == v {
		k = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != aG {
		goto a
	}
	S = 16
	x = 0
	if w == x {
		B = x
		goto f
	}
	y = u + S
	z = v + S
	T = w
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if U == V {
		goto C
	}
	B = U - V
f:
	if B == 0 {
		k = d
		goto b
	}
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab == 0 {
		goto A
	}
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	if aj == ak {
		goto D
	}
	D = 0
E:
	h = D
	goto l
D:
	D = n
	goto E
m:
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	if an == ao {
		goto F
	}
	E = 0
G:
	i = E
	goto n
F:
	E = o
	goto G
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	G = int32(uint32(ap) >> 7)
	H = G
	f = h + 48
	I = G
	goto p
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	J = int32(uint32(aq) >> 7)
	K = J
	g = i + 48
	L = J
	goto r
s:
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if O != au {
		j = e
		goto c
	}
	P = 16
	m.StepsLeft = b - 1
	av = Fn6380(m, p+P, q+P, O)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		j = e
		goto c
	}
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	r = base.B2i32(aw == ax)
	goto d
v:
	Q = h + 212
	goto w
x:
	R = i + 212
	goto y
e:
	if s != t {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aH != aI {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aJ == aK {
		k = d
		goto b
	}
	goto a
C:
	A = 1
	W = T - A
	if W != 0 {
		y = y + A
		z = z + A
		T = W
		goto B
	}
	B = x
	goto f
}
func Fn114(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, i, s, f, t, c, u, v, w, j, k, g int32
	var x, y, z, A, B, C, D, E, F, G, H, d, I, l int32
	var h, J, n float64
	o = m.G0
	e = o - 16
	m.G0 = e
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(p)+244))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn3107(m, r, i, s, e, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u - 3 {
	case 0:
		goto b
	case 1:
		goto f
	case 2:
		goto g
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
	default:
	}
m:
	d = 0
a:
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	l = d - 1
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
d:
	l = -1
	goto n
c:
	m.StepsLeft = b
	return 0
o:
	d = 1
	goto a
b:
	goto o
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	c = H + 8
	goto e
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = base.B2i32(G != 0)
	goto a
j:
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
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d = base.B2i32(z != 0)
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	g = 0
	if k == g {
		d = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 48 {
		d = g
		goto a
	}
	goto b
g:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(h, h) != 0 {
		goto p
	}
	n = h
q:
	if base.F64_ne(n, float64(0)) != 0 {
		goto b
	}
	goto m
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(v != 0)
	goto a
p:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	n = J
	goto q
}
func Fn133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ad, k, ae, F, G, o, p, H, af, ag, I, ah, ai, aj, i int32
	var J, q, K, L, r, f, ak, g, N, s, t, O, d, c, j, P int32
	var al, am, an, ao, ap, aq, ar, as, e, Q, h, at, R, u, au, S int32
	var v, av, T, w, aw, U, x, ax, V, y, ay, W, X, az, z, Y int32
	var aA, Z, aa, l, aB, A, aC, aD, B, aE, C, n, ab, ac, aF, aG int32
	var aH, aI int32
	var D int64
	E = 0
	ad = m.G0
	k = ad - 16
	m.G0 = k
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if F == E {
		goto m
	}
	G = F + 1
	o = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = G - 1
	H = 0
	if p == H {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o)))
	if ag != ae {
		G = p
		o = o + 4
		goto n
	}
o:
	I = base.B2i32(p != H)
p:
	if I == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8485969, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = 0
	goto p
q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ah == 1 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 24 <= uint32(J-q) {
		goto s
	}
	K = 40
	L = J - i
	if uint32(L) <= uint32(K) {
		goto t
	}
	r = L
u:
	m.StepsLeft = b - 1
	f = Fn4873(m, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[14])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + r
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 40
	g = f + 16
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = g
	D = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	N = l1 + 44
	s = 8434838
	t = 11
	O = 0
	d = 5381
	c = O
	j = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = t + j
	if 8 <= uint32(P) {
		goto w
	}
	h = s - j
	switch P - 1 {
	case 0:
		goto x
	case 1:
		V = d
		y = h
		goto e
	case 2:
		goto y
	case 3:
		T = d
		w = h
		goto f
	case 4:
		goto z
	case 5:
		R = d
		u = h
		goto g
	case 6:
		goto A
	default:
		z = d
	}
B:
	Y = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Z = Y + (aA|z)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		goto D
	}
	l = aa + Y
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aB != z|-2147483648 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aC != t {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn6380(m, A+16, s, t)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		B = l
		goto h
	}
a:
	Z = l + 12
	goto C
r:
	m.StepsLeft = b - 1
	ai = Fn4825(m, 24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		g = ai
		goto d
	}
c:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 24
	g = q
	goto d
t:
	r = K
	goto u
E:
	if B != 0 {
		goto F
	}
	C = 0
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	n = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	ab = 0
	if base.B2i32(n == 26)|base.B2i32(n == ab)|base.B2i32(n == 18) == ab {
		goto H
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 18
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return 0
w:
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	e = 33
	Q = 8
	d = al + (am+(an+(ao+(ap+(aq+(ar+(as+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + Q
	j = j - Q
	goto v
j:
	az = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	z = az + W*33
	goto B
e:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	W = ay + V*33
	X = y + 1
	goto j
k:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	V = ax + U*33
	y = x + 1
	goto e
f:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	U = aw + T*33
	x = w + 1
	goto k
l:
	av = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	T = av + S*33
	w = v + 1
	goto f
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	S = au + R*33
	v = u + 1
	goto l
A:
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	R = at + d*33
	u = s - j + 1
	goto g
x:
	W = d
	X = h
	goto j
y:
	U = d
	x = h
	goto k
z:
	S = d
	v = h
	goto l
h:
	goto E
D:
	B = 0
	goto h
F:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aE
	goto G
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ac)+256))
	if aF != n {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aG != l1 {
		goto b
	}
	goto i
	goto i
}
func Fn173(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, L, l, d, N, O, P, Q, n, R, v, w, r, s, x int32
	var y, S, T, z, o, A, p, B, U, t, C, V, D, E, F, W int32
	var G, q, H, I, X, Y, J, K, Z, e, f, g, h, i, aa, j int32
	var k, ab int32
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto f
	}
	l = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto g
	}
	t = d
h:
	C = 1
	if t == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = 3
	f = l
	g = C
	h = V + 16
	i = 0
b:
	m.StepsLeft = b - 1
	Fn661(m, e, g, h, i, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn174(m, l1, l, G, k, j)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		e = 1
		f = c
		g = c
		h = c
		i = 0
		goto b
	}
c:
	m.StepsLeft = b
	return
d:
	D = l0 - -64
	E = 9
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 8 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	G = W
k:
	if u == 2 {
		j = P
		k = c
		goto a
	}
	q = l0 + 80
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch I - 6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if I == 1 {
		j = H
		k = c
		goto a
	}
m:
	J = 3
	m.StepsLeft = b - 1
	K = Fn678(m, q, J)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if K != 0 {
		j = K
		k = c
		goto a
	}
	e = E
	f = q
	g = J
	h = c
	i = 35
	goto b
g:
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if d == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if n == d {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto o
	}
	z = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(o == d)
	if o == d {
		p = A
		goto e
	}
	if o != 0 {
		z = o
		goto p
	}
	p = A
e:
	B = p
q:
	if B != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	t = U
	goto h
o:
	v = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if v == 0 {
		goto r
	}
	w = v + 1
	r = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = w - 1
	x = 0
	y = base.B2i32(s != x)
	if s == x {
		p = y
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+r)))
	if T != d {
		w = s
		r = r + 4
		goto s
	}
	p = y
	goto e
r:
	B = 0
	goto q
i:
	e = 9
	f = l
	g = C
	h = c
	i = 18
	goto b
j:
	if F == 1 {
		G = 0
		goto k
	}
	e = E
	f = D
	g = 2
	h = c
	i = 19
	goto b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	j = Y
	k = c
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	j = H
	k = X
	goto a
}
func Fn249(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, g, B, C, D, E, h, f, F, r, i, j, k, G int32
	var s, l, n, o, t, u, v, p, w, q, e, H, I, J, c, K int32
	var L, N, x, O, y, P, Q, R int32
	_ = L
	z = m.G0
	d = z - 16
	m.G0 = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8479610, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, _consts[24]))
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = E
	f = D
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8417580, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
h:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if i != j {
		goto i
	}
j:
	m.StepsLeft = b - 1
	e = Fn4825(m, 12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	I = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4626(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn4437(m, 11200600, c, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	y = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	if x&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	h = h - 1
	f = f + (B<<1&8 ^ 24)
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != G {
		goto c
	}
	s = 16
	l = 0
	if k == l {
		q = l
		goto d
	}
	n = i + s
	o = j + s
	t = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u == v {
		goto l
	}
	q = u - v
d:
	if q != 0 {
		goto c
	}
	goto j
l:
	p = 1
	w = t - p
	if w != 0 {
		n = n + p
		o = o + p
		t = w
		goto k
	}
	q = l
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn272(m *base.Module, l0 int32, l1 int32) {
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
	Fn660(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, e, e, e, e)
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
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if o&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	if r != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	x = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn269(m, c)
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
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn4371(m, l, 8442469, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn4371(m, p, 8442430, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn4371(m, s, 8398281, 0)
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
func Fn273(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, o, p, d, q, r, s, t, u, i, j, v, w int32
	var k, x, g, y, z, A, e, B int32
	var f int64
	l = m.G0
	c = l - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn660(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if n != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if q == 2 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn4371(m, s, 8511078, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn4371(m, o, 8398281, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	if j != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = v
	*(*int32)(unsafe.Add(a, _consts[25])) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	w = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if h != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
c:
	m.StepsLeft = b - 1
	Fn269(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if r == 0 {
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = i
	goto j
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if k&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto c
}
func Fn292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, E, d, F, n, s, t, c, G, e, H, o, f, u, v int32
	var w, p, g, h, q, i, I, x, y, j, z, r, A int32
	var B, J, K, C, D int64
	_ = E
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	E = base.B2i32(k < l)
	if k < l {
		goto a
	}
	d = l0
b:
	F = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if k < l {
		goto c
	}
	n = l1
d:
	s = *(*int32)(unsafe.Add(b, uint32(n)+16))
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = s + t
	G = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	e = Fn287(m, F+base.B2i32(G < c))
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	o = e + 20
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(o+c<<2) {
		goto g
	}
	u = 20
	v = n + u
	w = 2
	p = d + u
	g = o
	h = v
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v+s<<(uint(w)%32)) <= uint32(h) {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)))
	if y != 0 {
		goto j
	}
k:
	A = 4
	g = g + A
	h = h + A
	goto h
a:
	d = l1
	goto b
c:
	n = l0
	goto d
e:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	f = f + 4
	goto f
i:
	q = c<<2 + e + 16
	i = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < i {
		goto m
	}
	x = c >> 31 & c
n:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = x
	m.StepsLeft = a
	return e
o:
	q = q - 4
	i = i - 1
	goto l
m:
	I = *(*int32)(unsafe.Add(b, uint32(q)))
	if I == 0 {
		goto o
	}
	x = i
	goto n
j:
	j = 0
	B = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = g + j
	J = int64(*(*uint32)(unsafe.Add(b, uint32(z))))
	K = int64(*(*uint32)(unsafe.Add(b, uint32(j+p))))
	C = B + J + K*base.I64_extend_i32_u(y)
	*(*uint32)(unsafe.Add(b, uint32(z))) = uint32(C)
	D = int64(uint64(C) >> 32)
	r = j + 4
	if uint32(p+r) < uint32(p+t<<(uint(w)%32)) {
		j = r
		B = D
		goto p
	}
	*(*uint32)(unsafe.Add(b, uint32(g+r))) = uint32(D)
	goto k
}
func Fn346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, I, r, s, g, h, t, u, J, K, v, d, w, e, x int32
	var i, y, L, z, N, O, A, B, P, j, C, k, D, E, Q, R int32
	var S, T, l, f, n, F, U, G, V, W, o, X, H, Y, Z, aa int32
	var c int32
	p = 1
	if l0 == l1 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q&8 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	if q&131072 == 0 {
		goto g
	}
	z = i
h:
	m.StepsLeft = a - 1
	N = Fn346(m, z, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		c = p
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if A == 0 {
		goto i
	}
	B = 4
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if P&B != 0 {
		goto j
	}
	l = A
	f = 0
	n = B
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = base.B2i32(uint32(f) < uint32(l))
	if uint32(l) <= uint32(f) {
		c = F
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	G = U + n
	V = *(*int32)(unsafe.Add(b, uint32(G-4)))
	W = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	o = Fn3111(m, V, W, 1152)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	H = 0
	if base.B2i32(o == H)|base.B2i32(l0 == o) == H {
		goto l
	}
e:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	l = aa
	f = f + 1
	n = n + 8
	goto k
a:
	m.StepsLeft = a
	return c
f:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if I&1 != 0 {
		goto m
	}
	v = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(v)+8))
	w = base.B2i32(d == l1)
	if d == l1 {
		e = w
		goto c
	}
	if d != 0 {
		v = d
		goto n
	}
	e = w
c:
	x = e
o:
	c = x
	goto a
m:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if r == 0 {
		goto p
	}
	s = r + 1
	g = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s - 1
	t = 0
	u = base.B2i32(h != t)
	if h == t {
		e = u
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+g)))
	if K != l1 {
		s = h
		g = g + 4
		goto q
	}
	e = u
	goto c
p:
	x = 0
	goto o
g:
	m.StepsLeft = a - 1
	y = Fn3111(m, i, 0, 1152)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	z = y
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
j:
	j = 0
	C = -1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = C + 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	E = base.B2i32(uint32(k) < uint32(D))
	if uint32(D) <= uint32(k) {
		c = E
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	m.StepsLeft = a - 1
	S = Fn346(m, R, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		j = j + 4
		C = k
		goto r
	}
	c = E
	goto a
l:
	m.StepsLeft = a - 1
	Y = Fn346(m, o, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		c = F
		goto a
	}
	goto e
	goto e
}
func Fn385(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if base.B2i32(u == 0)|base.B2i32(l0 == u) != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, _consts[23]))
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
	K = *(*int32)(unsafe.Add(a, _consts[30]))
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
	ah = Fn4436(m, N, l1, e)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[31]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[31]))))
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
	R = *(*int32)(unsafe.Add(a, _consts[23]))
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[31]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[31]))))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	goto a
r:
	m.StepsLeft = b - 1
	Fn4463(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4870(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		aa = 11295232
		ab = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(ab)+180)) = 0
		ac = *(*int32)(unsafe.Add(a, _consts[30]))
		r = ac
		goto s
	}
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	s = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = 0
	m.StepsLeft = b - 1
	Fn4405(m, s, t, t, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(ag)+180)) = s
	N = s
	goto k
}
func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, n, B, C, o, D, E, F, c, G, p, H, q, r int32
	var I, g, J, K, s, L, N, O, P, Q, R, S, e, t, T, u int32
	var v, w, h, i, j, k, U, V, x, y, l, d int32
	_ = L
	z = m.G0
	f = z - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	n = A & 32768
	B = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if n|B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn3111(m, l1, 0, 1152)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if base.B2i32(n == p)&base.B2i32(H == 1) == p {
		goto g
	}
	if c == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 1 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if Q&32 == 0 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+320))
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	if R == S {
		d = c
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if e != T {
		goto c
	}
	u = 16
	v = t + u
	w = l1 + u
	if v == w {
		goto i
	}
	h = v
	i = w
	j = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	k = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[31]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[31]))))
	if x == y {
		h = h + k
		i = i + k
		j = j - k
		goto j
	}
	l = x - y
e:
	if l == 0 {
		d = l0
		goto b
	}
c:
	d = 0
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
f:
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	o = Fn4403(m, C, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o|base.B2i32(l2 == 0) != 0 {
		d = o
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8529927, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
g:
	if c != 0 {
		d = c
		goto b
	}
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	if q != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	r = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = r
	g = 0
	m.StepsLeft = b - 1
	Fn4405(m, r, g, g, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[38]))
	s = K
m:
	m.StepsLeft = b - 1
	L = Fn4449(m, s, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
l:
	s = q
	goto m
h:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if P&16 != 0 {
		goto d
	}
	d = c
	goto b
i:
	l = 0
	goto e
k:
	l = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto e
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn6507(m, 8415222)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
r:
	m.StepsLeft = b - 1
	Fn666(m, l1, l3, l4)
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
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if L == 0 {
		goto B
	}
C:
	k = c
	goto b
m:
	m.StepsLeft = b - 1
	Fn665(m, l1, l2, l4)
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
	Fn664(m, l1, l2, l4)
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
	Fn663(m, l1, l2)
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
	Fn662(m, l1, l2)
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
		t = 8463158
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
	R = Fn656(m, l)
	a = m.M
	b = m.StepsLeft
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn667(m, l1, 8457070, c)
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
	t = 8477279
	goto g
F:
	g = 8481381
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
		x = 8463158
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
	Z = Fn656(m, n)
	a = m.M
	b = m.StepsLeft
	h = Z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn667(m, l1, 8456977, d)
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
	x = 8477279
	goto h
K:
	h = 8481381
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
		B = 8463158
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
	ah = Fn656(m, o)
	a = m.M
	b = m.StepsLeft
	i = ah
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn667(m, l1, 8455985, e)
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
	B = 8477279
	goto i
P:
	i = 8481381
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
		F = 8463158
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
	ap = Fn656(m, p)
	a = m.M
	b = m.StepsLeft
	j = ap
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b - 1
	Fn667(m, l1, 8456939, f)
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
	F = 8477279
	goto j
U:
	j = 8481381
	goto f
W:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ao + 16
	goto f
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn4619(m, o, l1, f+8)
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
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n != 0 {
		e = h
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4556(m, c)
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
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if t != 0 {
		goto b
	}
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4557(m, r)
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
	u = Fn681(m, 8404152, l2)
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
func Fn751(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var b, i, L, N, u, e, O, P, j, Q, R, v, f, w, S, x int32
	var y, c, z, T, A, B, d, C, D, U, V, W, k, l, n, X int32
	var E, o, p, q, F, G, H, r, I, s, Y, Z, J, aa, K, ab int32
	var g, t int32
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto d
	}
	e = b
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != 0 {
		goto f
	}
	f = 0
g:
	w = 1
	if e != 0 {
		goto h
	}
	y = w
	c = O
	z = b
i:
	if f != 0 {
		goto j
	}
	B = w
	d = P
	C = b
k:
	if c == d {
		t = 1
		goto b
	}
	if B&((z|C)&y) == 0 {
		g = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != U {
		g = b
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != W {
		g = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != l {
		goto l
	}
m:
	if D == 2 {
		goto n
	}
	if e != 0 {
		goto o
	}
	J = c + 56
p:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if f != 0 {
		goto q
	}
	K = d + 56
r:
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	g = base.B2i32(aa == ab)
a:
	t = g
b:
	m.StepsLeft = h
	return t
d:
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	if L == N {
		goto s
	}
	u = 0
t:
	e = u
	goto e
s:
	u = i
	goto t
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	if Q == R {
		goto u
	}
	v = 0
v:
	f = v
	goto g
u:
	v = j
	goto v
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	x = int32(uint32(S) >> 7)
	y = x
	c = e + 48
	z = x
	goto i
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	A = int32(uint32(T) >> 7)
	B = A
	d = f + 48
	C = A
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != X {
		g = b
		goto a
	}
	E = 16
	o = 0
	if n == o {
		s = o
		goto c
	}
	p = k + E
	q = l + E
	F = n
w:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G == H {
		goto x
	}
	s = G - H
c:
	if s != 0 {
		g = b
		goto a
	}
	goto m
x:
	r = 1
	I = F - r
	if I != 0 {
		p = p + r
		q = q + r
		F = I
		goto w
	}
	s = o
	goto c
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+68))
	t = base.B2i32(Y == Z)
	goto b
o:
	J = e + 212
	goto p
q:
	K = f + 212
	goto r
}
func Fn883(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, aL, d, aM, l, aN, n, aO, Q, o, aP, B, e, R, S int32
	var T, U, C, V, W, X, D, Y, Z, aQ, h, aa, ab, p, q, ac int32
	var ad, ae, aR, E, af, r, i, c, F, aS, ag, ah, ai, aj, ak, aT int32
	var G, aU, s, aV, t, aW, al, u, aX, H, f, am, an, ao, ap, I int32
	var aq, ar, as, J, at, au, aY, j, av, K, aZ, v, a0, w, a1, aw int32
	var x, a2, L, g, ax, ay, az, aA, N, aB, aC, aD, O, aE, aF, a3 int32
	var k, aG, aH, y, aI, P, a4, aJ, aK, a5, a6 int32
	_ = a4
	z = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z + 1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0+z))))
	if aL == 32 {
		z = A
		goto h
	}
	if A == 1 {
		goto g
	}
	d = l0 + A - 1
	if d&3 == 0 {
		e = d
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aM == 0 {
		goto i
	}
	l = d + 1
	if l&3 == 0 {
		e = l
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aN == 0 {
		h = l
		goto b
	}
	n = d + 2
	if n&3 == 0 {
		e = n
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aO == 0 {
		h = n
		goto b
	}
	Q = 3
	o = d + Q
	if o&Q == 0 {
		e = o
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aP == 0 {
		h = o
		goto b
	}
	B = d + 4
	if B&3 != 0 {
		h = B
		goto b
	}
	e = B
a:
	R = e - 5
	S = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 4
	U = R + T
	C = S + T
	V = *(*int32)(unsafe.Add(b, uint32(C)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = C
		goto j
	}
	X = U
	D = C
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 1
	Z = X + Y
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aQ != 0 {
		X = Z
		D = D + Y
		goto k
	}
	h = Z
b:
	aa = h - d
l:
	ab = aa + 1
	if ab == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, d, ab)
g:
	p = l0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(q == 32)|base.B2i32(q == 46) == 0 {
		goto n
	}
	a6 = 95
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(a6)
o:
	p = p + 1
	goto m
i:
	aa = 0
	goto l
n:
	if q != 91 {
		goto p
	}
	ac = 0
q:
	if ac != 0 {
		goto o
	}
	ad = 91
	m.StepsLeft = a - 1
	ae = Fn6385(m, l0, ad)
	b = m.M
	a = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if aR == ad {
		goto r
	}
	E = 0
s:
	if E != 0 {
		goto t
	}
u:
	m.StepsLeft = a
	return
p:
	ac = q
	goto q
r:
	E = ae
	goto s
t:
	af = E + 1
	r = af
	i = af
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		a5 = 0
		*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(a5)
		goto u
	}
	c = r
	F = r
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	ag = aS - 9
	ah = 0
	if base.B2i32(23 < uint32(ag))|base.B2i32(int32(1)<<(uint(ag)%32)&8388627 == ah) == ah {
		goto x
	}
	aj = 93
	m.StepsLeft = a - 1
	ak = Fn6385(m, c, aj)
	b = m.M
	a = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aT == aj {
		goto y
	}
	G = 0
z:
	if G != 0 {
		goto A
	}
	if c&3 == 0 {
		f = c
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aU == 0 {
		goto B
	}
	s = c + 1
	if s&3 == 0 {
		f = s
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aV == 0 {
		j = s
		goto d
	}
	t = c + 2
	if t&3 == 0 {
		f = t
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aW == 0 {
		j = t
		goto d
	}
	al = 3
	u = c + al
	if u&al == 0 {
		f = u
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aX == 0 {
		j = u
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		j = H
		goto d
	}
	f = H
c:
	am = f - 5
	an = f - 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 4
	ap = am + ao
	I = an + ao
	aq = *(*int32)(unsafe.Add(b, uint32(I)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = I
		goto C
	}
	as = ap
	J = I
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 1
	au = as + at
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aY != 0 {
		as = au
		J = J + at
		goto D
	}
	j = au
d:
	av = j - c
E:
	K = av + c
F:
	if c != i {
		goto G
	}
	y = K
H:
	aI = y + 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	a4 = base.B2i32(P == 91)
	if P == 91 {
		goto I
	}
	aJ = 0
J:
	if P == 91 {
		goto K
	}
	aK = y
L:
	r = aJ
	i = aK
	goto v
x:
	ai = 1
	c = c + ai
	F = F + ai
	goto w
y:
	G = ak
	goto z
A:
	K = G + 1
	goto F
B:
	av = 0
	goto E
G:
	if c&3 == 0 {
		g = c
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aZ == 0 {
		goto M
	}
	v = c + 1
	if v&3 == 0 {
		g = v
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if a0 == 0 {
		k = v
		goto f
	}
	w = c + 2
	if w&3 == 0 {
		g = w
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a1 == 0 {
		k = w
		goto f
	}
	aw = 3
	x = c + aw
	if x&aw == 0 {
		g = x
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a2 == 0 {
		k = x
		goto f
	}
	L = c + 4
	if L&3 != 0 {
		k = L
		goto f
	}
	g = L
e:
	ax = g - 5
	ay = g - 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 4
	aA = ax + az
	N = ay + az
	aB = *(*int32)(unsafe.Add(b, uint32(N)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = N
		goto N
	}
	aD = aA
	O = N
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 1
	aF = aD + aE
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if a3 != 0 {
		aD = aF
		O = O + aE
		goto O
	}
	k = aF
f:
	aG = k - c
P:
	aH = aG + 1
	if aH != 0 {
		goto Q
	}
R:
	y = K + i - F
	goto H
M:
	aG = 0
	goto P
Q:
	base.MemoryCopy(m, i, c, aH)
	goto R
I:
	aJ = aI
	goto J
K:
	aK = aI
	goto L
}
func Fn919(m *base.Module, l0 int32) int32 {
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
	c = Fn4880(m, 1, 20)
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
	Fn4827(m, c)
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
	as = Fn920(m, l0)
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
	at = Fn920(m, l0)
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
	av = Fn920(m, l0)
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
func Fn945(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, f, j, c, k, l, n, g, o, p, h, w int32
	var x, y, e, z, A, B, q, C, D, r, s, t, E, u, v int64
	i = 0
	if l0&3 != 0 {
		d = i
		goto a
	}
	x = base.I64_rem_s(l0, int64(100))
	if x != 0 {
		d = 1
		goto a
	}
	y = base.I64_rem_s(l0, int64(400))
	d = base.B2i32(y == 0)
a:
	e = l0 - 1
	if e&3 != 0 {
		f = i
		goto b
	}
	z = base.I64_rem_s(e, int64(100))
	if z != 0 {
		f = 1
		goto b
	}
	A = base.I64_rem_s(e, int64(400))
	f = base.B2i32(A == 0)
b:
	if l0&3 == 0 {
		goto d
	}
e:
	j = 9024208
f:
	D = int64(*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(l1)<<2))))
	r = 1
	m.StepsLeft = b - 1
	s = Fn941(m, l0, r, r, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn941(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto g
	}
	c = base.I32_wrap_i64(s)
h:
	k = 1
	if d != 0 {
		goto i
	}
	l = k
j:
	if l1 <= 2 {
		goto k
	}
	n = l
l:
	g = base.I32_wrap_i64(l2+D-1) + n
	if base.B2i32(c < 5)|base.B2i32(8-c < g) == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0
c:
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	if l0 == E {
		goto n
	}
o:
	m.StepsLeft = b
	return
d:
	B = base.I64_rem_s(l0, int64(400))
	q = 0
	C = base.I64_rem_s(l0, int64(100))
	if base.B2i32(B == q)|base.B2i32(C != q) != 0 {
		j = 9024144
		goto f
	}
	goto e
g:
	c = 7
	goto h
i:
	l = 2
	goto j
k:
	n = k
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l4))) = e
	o = 0
	if base.B2i32(f&base.B2i32(c == 6) == o)&base.B2i32(c != 5) != o {
		*(*int64)(unsafe.Add(a, uint32(l3))) = 52
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 53
	goto c
n:
	if d != 0 {
		goto p
	}
	p = 365
q:
	if t == 0 {
		goto r
	}
	h = base.I32_wrap_i64(t)
s:
	if p-g < 4-h {
		goto t
	}
	w = base.I32_div_s(c+g-h+6, int32(7))
	v = base.I64_extend_i32_s(w) - base.I64_extend_i32_u(base.B2i32(4 < c))
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	goto o
p:
	p = 367
	goto q
r:
	h = 7
	goto s
t:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0 + u
	v = u
	goto u
}
func Fn987(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, k, l, v, e, w, n, x, y, z, f, o, A, p, g int32
	var B, q, C, D, E, d, F, r, h, i, j, s, G, H, t, I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn685(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		p = 9
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = z
h:
	if 0 <= f {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	Fn668(m, o, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = o
g:
	h = e
	i = p
	j = 1
b:
	s = 0
	m.StepsLeft = a - 1
	Fn661(m, i, j, s, s, h)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn988(m, l1, f, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	if uint32(d) < 1000000000 {
		t = d
		goto d
	}
	m.StepsLeft = a - 1
	Fn668(m, 2, 8563749, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
e:
	l = 1
	m.StepsLeft = a - 1
	Fn660(m, l, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		h = 0
		i = l
		j = 0
		goto b
	}
a:
	m.StepsLeft = a
	return
i:
	if k == 1 {
		goto k
	}
	g = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B == 4 {
		goto l
	}
	m.StepsLeft = a - 1
	C = Fn685(m, g, c+8, 2)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		r = 9
		goto m
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = E
n:
	if 0 <= d {
		goto j
	}
	m.StepsLeft = a - 1
	Fn668(m, 2, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 1
m:
	h = g
	i = r
	j = 2
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	f = n
	goto h
k:
	t = 0
	goto d
l:
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = q
	d = q
	goto n
}
func Fn999(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, W, D, X, E, h, e, Y, Z, r, i, aa, F, G, s int32
	var t, H, I, ab, ac, J, j, K, k, L, ad, u, f, ae, N, c int32
	var af, d, ag, ah, ai, l, aj, O, ak, al, P, Q, n, am, an, o int32
	var R, ao, ap, v, aq, ar, p, S, as, at, g, au, av, w, T, aw int32
	var x, y, z, A, B, ax, ay, az int32
	var aA, aB, U, V, aC, aD, aE, aF int64
	_ = ay
	q = 0
	C = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != C {
		goto g
	}
	h = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[39]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto h
	}
	w = e
i:
	T = 1
	if w == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = T
	y = 3
	z = h
	A = aw + 16
	B = 0
e:
	m.StepsLeft = b - 1
	Fn661(m, y, x, A, B, z)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	ay = Fn990(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	D = 1
	m.StepsLeft = b - 1
	Fn660(m, D, D)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		E = 0
		x = E
		y = C
		z = q
		A = q
		B = E
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		u = r
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if i == e {
		u = r
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aa&1 != 0 {
		goto l
	}
	J = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(j == e)
	if j == e {
		k = K
		goto b
	}
	if j != 0 {
		J = j
		goto m
	}
	k = K
b:
	L = k
n:
	if L == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	u = ad
f:
	m.StepsLeft = b - 1
	f = Fn989(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	N = 16
	c = Z - N
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	d = u - N
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if af == ag {
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(U) < uint64(V) {
		n = -1
		goto c
	}
	if uint64(V) < uint64(U) {
		n = 1
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(P) < uint32(Q) {
		n = -1
		goto c
	}
	n = base.B2i32(uint32(Q) < uint32(P))
c:
	switch n {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = am - an
	aC = *(*int64)(unsafe.Add(a, uint32(d)))
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	if o < 0 {
		goto s
	}
	R = o
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	ap = Fn977(m, f, base.I64_extend_i32_s(o>>31)+(aC-aD), R, ao)
	a = m.M
	b = m.StepsLeft
	g = ap
d:
	if g == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn985(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	w = av
	goto i
l:
	F = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if F == 0 {
		goto u
	}
	G = F + 1
	s = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = G - 1
	H = 0
	I = base.B2i32(t != H)
	if t == H {
		k = I
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+288))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+s)))
	if ac != e {
		G = t
		s = s + 4
		goto v
	}
	k = I
	goto b
u:
	L = 0
	goto n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = ah + ai
	aj = base.B2i32(999999999 < uint32(l))
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	if 999999999 < uint32(l) {
		goto w
	}
	O = l
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	al = Fn977(m, f, base.I64_extend_i32_u(aj)+(aA+aB), O, ak)
	a = m.M
	b = m.StepsLeft
	g = al
	goto d
w:
	O = l - 1000000000
	goto x
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = aq - ar
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	if p < 0 {
		goto y
	}
	S = p
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	at = Fn977(m, f, base.I64_extend_i32_s(p>>31)+(aE-aF), S, as)
	a = m.M
	b = m.StepsLeft
	g = at
	goto d
q:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(v)
	g = v
	goto d
s:
	R = o + 1000000000
	goto t
y:
	S = p + 1000000000
	goto z
j:
	x = T
	y = 9
	z = h
	A = q
	B = 18
	goto e
}
func Fn1003(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn661(m, s, q, r, o, p)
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
	az = Fn979(m, D, E)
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
	Fn660(m, G, G)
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
	au = *(*int32)(unsafe.Add(a, _consts[39]))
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
	al = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ay = Fn979(m, E, D)
	a = m.M
	b = m.StepsLeft
	ae = ay
	goto o
}
func Fn1007(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, i, S, j, T, v, k, U, o, e, w, x, y, z, p, A int32
	var B, C, q, D, E, V, g, r, f, W, X, F, G, c, h, s int32
	var H, l, d, I, J, K, L, N, O, P, Y, Z, aa, ab, ac, n int32
	var t, Q, u, ad int32
	if l0&3 == 0 {
		e = l0
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if R == 0 {
		goto g
	}
	i = l0 + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S == 0 {
		g = i
		goto b
	}
	j = l0 + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if T == 0 {
		g = j
		goto b
	}
	v = 3
	k = l0 + v
	if k&v == 0 {
		e = k
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if U == 0 {
		g = k
		goto b
	}
	o = l0 + 4
	if o&3 != 0 {
		g = o
		goto b
	}
	e = o
a:
	w = e - 5
	x = e - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto h
	}
	C = z
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	V = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if V != 0 {
		C = E
		q = q + D
		goto i
	}
	g = E
b:
	r = g - l0
j:
	m.StepsLeft = a - 1
	f = Fn4876(m, r, 2, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	if r == 0 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(F)
	G = 1
	c = f + G
	h = l0 + G
	s = F
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = c - 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch d - 43 {
	case 0, 2:
		goto c
	case 1:
		goto n
	default:
	}
	if d == 95 {
		goto c
	}
	if d == 0 {
		goto o
	}
n:
	I = 48
	J = 10
	K = base.B2i32(uint32((d-I)&255) < uint32(J))
	L = 46
	N = base.B2i32(s == L)
	O = s - I
	if K|base.B2i32(d == L)|(base.B2i32(9 < uint32(O))|N) != 0 {
		goto p
	}
	P = 1
q:
	if P == 0 {
		goto r
	}
	if l == 46 {
		n = c
		t = d
		goto d
	}
	Y = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	n = c + 1
	t = Z
d:
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(t)
	Q = n
s:
	u = Q + 1
e:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = u
	h = h + 1
	s = ad
	goto m
g:
	r = 0
	goto j
k:
	m.StepsLeft = a
	return 0
l:
	X = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(X)
	m.StepsLeft = a
	return f
f:
	ac = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ac)
	Q = c
	goto s
o:
	if l == 46 {
		goto t
	}
	ab = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ab)
	m.StepsLeft = a
	return f
r:
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) != 0 {
		n = c
		t = d
		goto d
	}
	if l != 46 {
		goto f
	}
	u = c
	goto e
c:
	if l == 46 {
		u = c
		goto e
	}
	goto f
p:
	P = K & base.B2i32(N|base.B2i32(uint32(O) < uint32(J)) == 0)
	goto q
t:
	aa = 0
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(aa)
	m.StepsLeft = a
	return f
}
func Fn1040(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var k, aj, b, y, ak, al, am, z, an, ao, ap, A, aq, B, l, C int32
	var D, n, o, p, f, E, q, r, g, F, G, H, I, h, ar, c int32
	var s, as, at, au, d, t, av, aw, ax, J, K int32
	var L, N, O, P, ay, u, Q, az, aA, i, R, S, v, aB, aC, aD int64
	var w, T, aE, aF, j, U, V, x, aG, aH, W, X, aI, aJ int64
	var Y, Z, aa, ab, ac, ad, ae, af, aK, aL, ag, ah, ai float64
	_ = ar
	k = 0
	aj = m.G0
	b = aj - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if y != ak {
		g = k
		goto a
	}
	switch y - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		g = k
	}
a:
	F = g
e:
	if F != 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	ag = base.F64_abs(base.F64_div(base.F64_convert_i64_s(aI-aJ), float64(86400)))
	ah = float64(2.147483647e+09)
	if base.F64_le(ag, ah) != 0 {
		goto g
	}
	ai = ah
h:
	K = base.I32_trunc_sat_f64_s(ai)
i:
	m.G0 = b + 16
	m.StepsLeft = e
	return K
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(l == 0)|base.B2i32(l != C) != 0 {
		q = l
		r = C
		goto b
	}
	D = 1
	n = A + D
	o = B + D
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if f == 0 {
		q = f
		r = p
		goto b
	}
	E = 1
	if f == p {
		n = n + E
		o = o + E
		goto j
	}
	q = f
	r = p
b:
	if q-r != 0 {
		g = k
		goto a
	}
	g = 1
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = 3600
	an = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	F = base.B2i32(al+am*z == an+ao*z)
	goto e
f:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if L == N {
		goto k
	}
	if L < N {
		goto l
	}
	H = 1
m:
	I = H
n:
	h = I
o:
	ar = base.B2i32(h < 0)
	if h < 0 {
		goto p
	}
	c = l1
q:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y = base.F64_div(base.F64_convert_i32_s(as), float64(60))
	Z = base.F64_div(base.F64_convert_i32_s(at), float64(3600))
	aa = base.F64_div(base.F64_convert_i32_s(au), float64(3.6e+09))
	if 0 <= s {
		goto r
	}
	ab = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(s), Y), Z), aa)
s:
	*(*float64)(unsafe.Add(a, uint32(b+8))) = ab
	if h < 0 {
		goto t
	}
	d = l0
u:
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ac = base.F64_div(base.F64_convert_i32_s(av), float64(60))
	ad = base.F64_div(base.F64_convert_i32_s(aw), float64(3600))
	ae = base.F64_div(base.F64_convert_i32_s(ax), float64(3.6e+09))
	if 0 <= t {
		goto v
	}
	af = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(t), ac), ad), ae)
w:
	*(*float64)(unsafe.Add(a, uint32(b))) = af
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < u {
		goto x
	}
	Q = 9
y:
	az = base.I64_div_s((Q+u)*153+2, int64(5))
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = aA - base.I64_extend_i32_u(base.B2i32(u < 3))
	if i < 0 {
		goto z
	}
	R = i
A:
	S = base.I64_div_s(R, int64(400))
	v = S*-400 + i
	aB = base.I64_div_s(v, int64(4))
	aC = base.I64_div_s(v, int64(-100))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < w {
		goto B
	}
	T = 9
C:
	aE = base.I64_div_s((T+w)*153+2, int64(5))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = aF - base.I64_extend_i32_u(base.B2i32(w < 3))
	if j < 0 {
		goto D
	}
	U = j
E:
	V = base.I64_div_s(U, int64(400))
	x = V*-400 + j
	aG = base.I64_div_s(x, int64(4))
	aH = base.I64_div_s(x, int64(-100))
	W = ay + az + S*146097 + aB + v*365 + aC - 719469 - (aD + aE + V*146097 + aG + x*365 + aH - 719469)
	X = W >> 63
	J = base.I32_wrap_i64(W ^ X - X)
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	K = J - base.B2i32(0 < J)&base.F64_lt(aK, aL)
	goto i
k:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if O == P {
		I = 0
		goto n
	}
	if O < P {
		goto F
	}
	G = 1
G:
	h = G
	goto o
F:
	G = -1
	goto G
l:
	H = -1
	goto m
p:
	c = l0
	goto q
r:
	ab = base.F64_add(base.F64_add(base.F64_add(Y, base.F64_convert_i32_u(s)), Z), aa)
	goto s
t:
	d = l1
	goto u
v:
	af = base.F64_add(base.F64_add(base.F64_add(ac, base.F64_convert_i32_u(t)), ad), ae)
	goto w
x:
	Q = -3
	goto y
z:
	R = i - 399
	goto A
B:
	T = -3
	goto C
D:
	U = j - 399
	goto E
g:
	ai = ag
	goto h
}
func Fn1166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, c, j, k, v, d, w, x, l, y, z, e, A, B, n int32
	var C, D, f, E, F, o, G, H, g, h, p, q, r, s, I, J int32
	var t, K, L, N, O, P int32
	i = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	y = Fn685(m, d, c+12, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = d
		h = l
		goto c
	}
f:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	C = Fn685(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = e
		h = n
		goto c
	}
h:
	if k == 2 {
		goto b
	}
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 4 {
		goto i
	}
	o = 3
	m.StepsLeft = b - 1
	G = Fn685(m, f, c+4, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	g = f
	h = o
c:
	p = g
	q = h
	r = 9
j:
	s = 0
	m.StepsLeft = b - 1
	Fn661(m, r, q, s, s, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = Fn1049(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1165(m, c+16, L, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto k
d:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = i
		q = i
		r = j
		goto j
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	goto b
}
func Fn1184(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, C, e, l, D, n, E, F, o, p, q, r, G, H, f, I int32
	var J, s, K, L, N, d, t, h, O, P, c, u, v, w, i, j int32
	var x, y, z, k, A, B, Q, R int32
	var S int64
	g = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	l = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D != l {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 7 {
		goto f
	}
	o = 9
	p = 6
	q = 1
	r = l0 + 48
g:
	m.StepsLeft = a - 1
	Fn661(m, o, q, 0, p, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = H - 24
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	I = Fn1179(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+20))
	N = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = N
	t = g
	h = L
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if O&4 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = P
	u = d + 24
k:
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(v == 0)|base.B2i32(v == 10) != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w != 8 {
		goto l
	}
	S = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if S == 7308901816747256180 {
		goto b
	}
d:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1130(m, Q, c, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	d = u
	t = c
	h = h - 1
	goto i
e:
	n = 1
	m.StepsLeft = a - 1
	Fn660(m, n, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		o = l
		p = g
		q = g
		r = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	s = 0
	m.StepsLeft = a - 1
	Fn4371(m, s, 8410503, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
j:
	c = t
	u = d + 16
	goto k
l:
	if w != 13 {
		goto d
	}
	i = c + 16
	j = 8482992
	x = 13
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if y == z {
		goto n
	}
	B = y - z
o:
	if B != 0 {
		goto d
	}
	goto b
n:
	k = 1
	A = x - k
	if A != 0 {
		i = i + k
		j = j + k
		x = A
		goto m
	}
	B = 0
	goto o
}
func Fn1187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, r, d, s, t, u, v, f int32
	var g, w, x, y, z, h, A, B, C, D, i, E int32
	var F, G int64
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	p = Fn699(m, k, e, 8535385, c)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if s == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d-20)))
	switch y - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
b:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1116(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1116(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(d-16)))
	i = 4
	E = *(*int32)(unsafe.Add(a, uint32(d-i)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + E*3600
	goto a
g:
	G = *(*int64)(unsafe.Add(a, uint32(d-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(G)
	goto a
i:
	F = *(*int64)(unsafe.Add(a, uint32(g)+176))
	z = *(*int32)(unsafe.Add(a, uint32(d-16)))
	m.StepsLeft = b - 1
	h = Fn931(m, F, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	Fn964(m, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, d, q, r, s, t, g, u, h, v, f, i, j, k int32
	var e, w, x, y, z, l, A, n, B, C int32
	_, _ = s, y
	o = m.G0
	c = o - 32
	m.G0 = c
	if 2147483656 < uint32(l2-2147483640) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2147483640
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	s = Fn519(m, r, 0, 8516832, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	f = 1
	i = int32(uint32(l1)>>(uint(f)%32)) & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(i)
	j = (l1 ^ -1) & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(j)
	k = l2 + i + j
	if 2147483640 <= k {
		goto e
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	goto a
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2147483640
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	y = Fn519(m, x, 0, 8568218, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	if l&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn1212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, aD, aE, aF, aG, i, aH, aI, z, aJ, aK, aL, P, aM, aN int32
	var Q, d, aO, r, aP, s, aQ, R, t, aR, A, j, S, T, U, V int32
	var B, W, X, Y, C, Z, aa, aS, n, u, ab, e, D, o, f, ac int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, h, ad, k, a1, ae, E, a2, af int32
	var F, a3, ag, G, a4, ah, H, a5, ai, I, a6, aj, ak, a7, J, al int32
	var a8, am, an, v, a9, K, ba, bb, p, bc, bd, g, be, w, bf, x int32
	var bg, ao, y, bh, L, l, ap, aq, ar, as, N, at, au, av, O, aw int32
	var ax, bi, q, ay, bj, bk, az, bl, bm, aA, bn, bo, aB, bp int32
	var bq float32
	_ = bn
	aC = m.G0
	c = aC - 32
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aD != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aF = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	i = 9026080
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aH = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	z = c + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn712(m, z, 8401619, 3, base.B2i32(aJ != 0))
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bq = *(*float32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn710(m, z, 8408319, 6, base.I32_trunc_sat_f32_s(bq))
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if P != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn711(m, c+16, 8500121, 11)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d&3 == 0 {
		j = d
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto t
	}
	r = d + 1
	if r&3 == 0 {
		j = r
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		n = r
		goto c
	}
	s = d + 2
	if s&3 == 0 {
		j = s
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		n = s
		goto c
	}
	R = 3
	t = d + R
	if t&R == 0 {
		j = t
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 0 {
		n = t
		goto c
	}
	A = d + 4
	if A&3 != 0 {
		n = A
		goto c
	}
	j = A
b:
	S = j - 5
	T = j - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	B = T + U
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = B
		goto u
	}
	Y = V
	C = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aS != 0 {
		Y = aa
		C = C + Z
		goto v
	}
	n = aa
c:
	u = n - d
w:
	ab = 0
	e = 5381
	D = ab
	o = ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + D
	ac = u + o
	if 8 <= uint32(ac) {
		goto y
	}
	k = d - o
	switch ac - 1 {
	case 0:
		goto z
	case 1:
		ai = e
		I = k
		goto g
	case 2:
		goto A
	case 3:
		ag = e
		G = k
		goto h
	case 4:
		goto B
	case 5:
		ae = e
		E = k
		goto i
	case 6:
		goto C
	default:
		J = e
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	am = al + (a8|J)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == -1 {
		goto F
	}
	v = an + al
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a9 != J|-2147483648 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ba != u {
		goto f
	}
	m.StepsLeft = b - 1
	bb = Fn6380(m, K+16, d, u)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		p = v
		goto j
	}
f:
	am = v + 12
	goto E
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn715(m, z, 8500121, 11, P)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto s
l:
	m.StepsLeft = b - 1
	bn = Fn4451(m, aA, c+16)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aB = i + 16
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bp != 0 {
		i = aB
		goto q
	}
	goto k
t:
	u = 0
	goto w
G:
	if p == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = az
	goto l
y:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = 33
	ad = 8
	e = aT + (aU+(aV+(aW+(aX+(aY+(aZ+(a0+e*h)*h)*h)*h)*h)*h)*h)*h
	D = D + ad
	o = o - ad
	goto x
m:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	J = a7 + aj*33
	goto D
g:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aj = a6 + ai*33
	ak = I + 1
	goto m
n:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	ai = a5 + ah*33
	I = H + 1
	goto g
h:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ah = a4 + ag*33
	H = G + 1
	goto n
o:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ag = a3 + af*33
	G = F + 1
	goto h
i:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	af = a2 + ae*33
	F = E + 1
	goto o
C:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ae = a1 + e*33
	E = d - o + 1
	goto i
z:
	aj = e
	ak = k
	goto m
A:
	ah = e
	H = k
	goto n
B:
	af = e
	F = k
	goto o
j:
	goto G
F:
	p = 0
	goto j
H:
	m.StepsLeft = b - 1
	bc = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g&3 == 0 {
		l = g
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if be == 0 {
		goto I
	}
	w = g + 1
	if w&3 == 0 {
		l = w
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bf == 0 {
		q = w
		goto e
	}
	x = g + 2
	if x&3 == 0 {
		l = x
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg == 0 {
		q = x
		goto e
	}
	ao = 3
	y = g + ao
	if y&ao == 0 {
		l = y
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bh == 0 {
		q = y
		goto e
	}
	L = g + 4
	if L&3 != 0 {
		q = L
		goto e
	}
	l = L
d:
	ap = l - 5
	aq = l - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 4
	as = ap + ar
	N = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = N
		goto J
	}
	av = as
	O = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bi != 0 {
		av = ax
		O = O + aw
		goto K
	}
	q = ax
e:
	ay = q - g
L:
	m.StepsLeft = b - 1
	Fn717(m, l1, g, ay, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bk
	goto l
I:
	ay = 0
	goto L
}
func Fn1238(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn678(m, h, r)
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
	Fn661(m, l, p, 0, n, o)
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
	O = Fn1332(m, base.B2i32(f == 0), c)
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
	Fn660(m, q, 3)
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
	v = Fn682(m, u, t)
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
	K = Fn685(m, k, c+8, w)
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
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, d, f, n, D, g, E, F, o, p, G, q, h, H, I int32
	var r, J, K, i, s, t, u, L, j, k, l, v, w, x, y, N int32
	var O, e, P, z, A, Q, R, B int32
	c = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-4) <= 4294967292 {
		goto f
	}
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn678(m, g, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto c
	}
	j = g
	k = o
	l = 4
d:
	v = 9
	w = j
	x = l
	y = k
h:
	m.StepsLeft = b - 1
	Fn661(m, v, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto j
	}
	z = 0
k:
	m.StepsLeft = b - 1
	A = Fn1249(m, q, 1, P, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if R&64 != 0 {
		goto l
	}
	B = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto i
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = O
	goto b
f:
	n = 1
	m.StepsLeft = b - 1
	Fn660(m, n, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		v = n
		w = c
		x = c
		y = c
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	if f == 1 {
		e = c
		goto b
	}
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto o
	}
	r = 2
	m.StepsLeft = b - 1
	J = Fn685(m, h, d+12, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	j = h
	k = r
	l = 0
	goto d
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	q = F
	goto c
e:
	if f != 3 {
		e = c
		goto b
	}
	i = l0 + 80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s == 6 {
		goto n
	}
	if s == 1 {
		e = c
		goto b
	}
	t = 3
	m.StepsLeft = b - 1
	u = Fn678(m, i, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		e = u
		goto b
	}
	j = i
	k = t
	l = 5
	goto d
o:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto e
j:
	z = e + 16
	goto k
l:
	B = 6
	goto m
}
func Fn1305(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, p, c, h, f, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, g, i, E, F, G int32
	var e int64
	_, _, _, _ = r, v, z, B
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	if n == 0 {
		goto f
	}
	p = m.G0
	c = p - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	if f == 0 {
		g = h
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if q&32 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	m.StepsLeft = b - 1
	r = Fn1287(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u == 0 {
		goto d
	}
	v = 11202972
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = w - 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	z = Fn1284(m, x, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn408(m, 11202972, 11202988)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn1288(m, c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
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
f:
	m.StepsLeft = b - 1
	Fn6150(m, 8462320, 8, 8468920, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 16
	m.StepsLeft = b - 1
	Fn6150(m, 8462320, 8, 8570445, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1324(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, as, o, d, at, p, au, q, av, L, r, aw, x, h, N, O int32
	var P, Q, y, R, S, T, z, U, V, ax, k, A, e, ay, s, t int32
	var i, u, l, W, X, Y, Z, aa, ab, az, ac, c, B, n, f, ad int32
	var aA, aB, aC, aD, aE, aF, aG, aH, g, ae, j, aI, af, C, aJ, ag int32
	var D, aK, ah, E, aL, ai, F, aM, aj, G, aN, ak, al, aO, H, am int32
	var aP, an, ao, v, aQ, I, aR, aS, J, ap, aT, aq, aU, aV, aW, aX int32
	var K, aY, ar, aZ int32
	_ = az
	w = 0
	as = m.G0
	o = as - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	if d&3 == w {
		h = d
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at == 0 {
		goto p
	}
	p = d + 1
	if p&3 == 0 {
		h = p
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		k = p
		goto c
	}
	q = d + 2
	if q&3 == 0 {
		h = q
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == 0 {
		k = q
		goto c
	}
	L = 3
	r = d + L
	if r&L == 0 {
		h = r
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw == 0 {
		k = r
		goto c
	}
	x = d + 4
	if x&3 != 0 {
		k = x
		goto c
	}
	h = x
b:
	N = h - 5
	O = h - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	y = O + P
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = y
		goto q
	}
	T = Q
	z = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax != 0 {
		T = V
		z = z + U
		goto r
	}
	k = V
c:
	A = k - d
s:
	m.StepsLeft = b - 1
	e = Fn4882(m, d, A)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = w
	t = w
	i = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = s + e
	if uint32(u) < uint32(e+i) {
		goto u
	}
	az = 11203600
	ac = 0
	c = 5381
	B = ac
	n = ac
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + B
	ad = i + n
	if 8 <= uint32(ad) {
		goto w
	}
	j = e - n
	switch ad - 1 {
	case 0:
		goto x
	case 1:
		aj = c
		G = j
		goto f
	case 2:
		goto y
	case 3:
		ah = c
		E = j
		goto g
	case 4:
		goto z
	case 5:
		af = c
		C = j
		goto h
	case 6:
		goto A
	default:
		H = c
	}
B:
	am = *(*int32)(unsafe.Add(a, _consts[47]))
	aP = *(*int32)(unsafe.Add(a, _consts[48]))
	an = am + (aP|H)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == -1 {
		goto D
	}
	v = ao + am
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aQ != H|-2147483648 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aR != i {
		goto d
	}
	m.StepsLeft = b - 1
	aS = Fn6380(m, I+16, e, i)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		J = v
		goto i
	}
d:
	an = v + 12
	goto C
p:
	A = 0
	goto s
a:
	m.StepsLeft = b
	return
u:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = l - 32
	if 27 < uint32(W) {
		goto j
	}
	X = 0
	if int32(1)<<(uint(W)%32)&134221825 == X {
		goto j
	}
	Z = l
	aa = s
	ab = X
E:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ab)
	s = s + 1
	t = Z
	i = aa
	goto t
j:
	if uint32(l-65) < 26 {
		goto F
	}
	Y = l
G:
	Z = t
	aa = i
	ab = Y
	goto E
F:
	Y = l | 32
	goto G
e:
	m.G0 = o + 16
	m.StepsLeft = b
	return
k:
	if t&255 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	if K != 0 {
		goto J
	}
l:
	ar = *(*int32)(unsafe.Add(a, _consts[50]))
	if ar == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
K:
	if J != 0 {
		goto L
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aq
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	if aU != 0 {
		K = aq
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, 2, 8573431, o)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
w:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	g = 33
	ae = 8
	c = aA + (aB+(aC+(aD+(aE+(aF+(aG+(aH+c*g)*g)*g)*g)*g)*g)*g)*g
	B = B + ae
	n = n - ae
	goto v
m:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	H = aO + ak*33
	goto B
f:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ak = aN + aj*33
	al = G + 1
	goto m
n:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aj = aM + ai*33
	G = F + 1
	goto f
g:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ai = aL + ah*33
	F = E + 1
	goto n
o:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ah = aK + ag*33
	E = D + 1
	goto g
h:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ag = aJ + af*33
	D = C + 1
	goto o
A:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	af = aI + c*33
	C = e - n + 1
	goto h
x:
	ak = c
	al = j
	goto m
y:
	ai = c
	F = j
	goto n
z:
	ag = c
	D = j
	goto o
i:
	goto K
D:
	J = 0
	goto i
L:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, _consts[51])) = ap
	aT = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	K = aT
	goto k
H:
	*(*uint8)(unsafe.Add(a, uint32(u-1))) = uint8(t)
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1326(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, f, d, g, n, o, p, q, r, h, e, s, t, u int32
	var v, w, x, y, i, z, A, B, j, C, D int32
	var E int64
	_, _ = x, C
	k = m.G0
	c = k - 16416
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if l != 0 {
		goto g
	}
	f = 300
h:
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[54])))
	if d <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[55]))
	if g <= d {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8424362, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.G0 = c + 16416
	m.StepsLeft = a
	return
c:
	o = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	p = Fn913(m, 0, 16384, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[57])) = p
	r = *(*int32)(unsafe.Add(b, _consts[58]))
	if r == 0 {
		goto d
	}
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c + 32
	m.StepsLeft = a - 1
	e = Fn1325(m, h, 16384)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	u = Fn3033(m, t, h, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == e {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	x = Fn3046(m, w, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn6150(m, i, 2, 8510814, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(b, _consts[57]))
	j = 0
	m.StepsLeft = a - 1
	C = Fn3042(m, B, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
g:
	f = 408
	goto h
a:
	m.StepsLeft = a
	return
e:
	if d <= 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(b, _consts[59]))
	if E <= base.I64_extend_i32_u(d) {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8424252, c+16)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	if 16384 <= uint32(e) {
		goto i
	}
	goto b
	goto b
}
func Fn1364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, c, I, J, u, K, L, N, v, l, n, h, o, O, d, P int32
	var Q, e, R, S, T, U, i, V, j, W, k, X, p, f, w, x int32
	var y, z, q, A, B, C, r, D, E, Y, g, F, Z, aa, s, t int32
	var ab, ac, ad, G, ae, af, ag, ah int32
	_, _, _, _ = P, Z, ac, ae
	H = m.G0
	c = H - 192
	m.G0 = c
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8510041
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn1359(m, 2, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	m.G0 = c + 192
	m.StepsLeft = a
	return
g:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if I != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	G = c - -64
	m.StepsLeft = a - 1
	ae = Fn864(m, G, 128, 8431199, c+32)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8507732
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = G
	m.StepsLeft = a - 1
	Fn1359(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	J = *(*int32)(unsafe.Add(b, _consts[60]))
	if J != 0 {
		goto i
	}
	u = 8557907
j:
	m.StepsLeft = a - 1
	Fn1355(m, u, c+48)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if L&4 != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = N * 24
	n = v
	h = 1
	o = v + 20
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if O == 0 {
		s = h
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(o)))
	if d == 0 {
		s = h
		goto f
	}
	if h == 0 {
		goto l
	}
m:
	e = d + 16
	R = *(*int32)(unsafe.Add(b, _consts[60]))
	if R == 0 {
		goto n
	}
	if e&3 == 0 {
		f = e
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if U == 0 {
		goto o
	}
	i = d + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		g = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		g = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		g = k
		goto c
	}
	p = d + 20
	if p&3 != 0 {
		g = p
		goto c
	}
	f = p
b:
	w = f - 5
	x = f - 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	q = x + y
	A = *(*int32)(unsafe.Add(b, uint32(q)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = q
		goto p
	}
	C = z
	r = q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Y != 0 {
		C = E
		r = r + D
		goto q
	}
	g = E
c:
	F = g - e
r:
	m.StepsLeft = a - 1
	Z = Fn1284(m, e, F)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	s = 0
f:
	t = 24
	l = l - t
	n = n + t
	h = s
	o = o + t
	goto k
i:
	u = 8580431
	goto j
a:
	m.StepsLeft = a
	return
e:
	ab = *(*int32)(unsafe.Add(b, _consts[60]))
	if ab != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ac = Fn1284(m, 8584848, 11)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
l:
	m.StepsLeft = a - 1
	P = Fn1284(m, 8580915, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	S = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn1368(m, e, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
o:
	F = 0
	goto r
}
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, e, f, q, r, s, h, c, t, g, u, j, v, w, x int32
	var y, z, k, d, l, A, n, o int32
	i = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	m.StepsLeft = a - 1
	f = Fn1410(m, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	h = 0
d:
	switch l0 - 124 {
	case 0:
		goto e
	case 1:
		c = i
		goto a
	case 2:
		goto f
	default:
	}
	if l0 == 33 {
		goto g
	}
	if l0 == 38 {
		goto h
	}
	if l0 != 94 {
		c = i
		goto a
	}
	c = h ^ f
a:
	t = *(*int32)(unsafe.Add(b, _consts[61]))
	if t != 2 {
		goto i
	}
	n = c
	o = 4
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	r = Fn1410(m, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = r
	goto d
g:
	c = base.B2i32(f == 0)
	goto a
f:
	c = f ^ -1
	goto a
h:
	c = h & f
	goto a
e:
	c = h | f
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(e))) = c
	m.StepsLeft = a - 1
	g = Fn6363(m, e+4, 8517285, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = g&-8 + 24
	v = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if v == 1 {
		goto k
	}
	m.StepsLeft = a - 1
	y = Fn4873(m, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 22
	d = y
l:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	l = d + 16
	if g != 0 {
		goto m
	}
n:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(g+l))) = uint8(A)
	n = d
	o = 262
	goto j
k:
	m.StepsLeft = a - 1
	w = Fn4825(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = 150
	d = w
	goto l
m:
	base.MemoryCopy(m, l, e+4, g)
	goto n
}
func Fn1431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn668(m, 2, 8536336, 0)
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
	Fn668(m, 3, 8536336, 0)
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
	q = Fn4601(m, l3, l2)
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
	t = Fn4601(m, l3, l1)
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
	w = Fn4601(m, l1, l2)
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
	Fn668(m, 2, 8567227, 0)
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
func Fn1578(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn678(m, e, p)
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
	Fn661(m, z, y, 0, w, x)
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
	Fn1579(m, l1, r, Q, n, l)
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
	Fn660(m, 2, 3)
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
	H = Fn685(m, f, c+8, s)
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
	L = Fn685(m, g, c+12, v)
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
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, l, v, d, e, n, o, p, q, r, b, w, x, s int32
	var f, y, t, z, A, B, C, g, D, u, h int32
	if l2 < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) <= uint32(l) {
		d = l2
		e = l
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	h = 6
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	m.StepsLeft = c
	return
b:
	if l3 == 0 {
		goto f
	}
	b = e - d
c:
	if e == b {
		goto g
	}
	s = l1 + d + 16
	if 2 <= uint32(b) {
		goto h
	}
	if b == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[64])))
	g = C
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto j
	}
	u = 262
k:
	h = u
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = 0
	if uint32(j-l2) <= uint32(i) {
		goto l
	}
	k = j
m:
	d = k
	e = i
	goto b
l:
	k = i + l2
	goto m
f:
	if l4 < 0 {
		goto n
	}
	q = e - d
	if uint32(l4) < uint32(q) {
		goto o
	}
	r = q
p:
	b = r
	goto c
n:
	n = e - d
	o = 0
	if uint32(o-l4) <= uint32(n) {
		goto q
	}
	p = o
r:
	b = p
	goto c
q:
	p = n + l4
	goto r
o:
	r = l4
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 != 0 {
		h = 6
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	h = 262
	goto a
h:
	m.StepsLeft = c - 1
	f = Fn4876(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if b != 0 {
		goto t
	}
u:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(z)
	g = f
	goto d
s:
	m.StepsLeft = c
	return
t:
	base.MemoryCopy(m, t, s, b)
	goto u
i:
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	g = A
	goto d
j:
	u = 6
	goto k
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, g, t, u, v, j, w, e, k, x, y, f, h int32
	var z, A, B, C, D, l, E, F, i, n, G, H, I, o, p, J int32
	var K, L, q, N int32
	r = m.G0
	c = r - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if g&65280 != 0 {
		goto f
	}
	j = g
g:
	if j&255 == 6 {
		goto h
	}
	e = c + 16
	m.StepsLeft = b - 1
	k = Fn691(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		f = e
		h = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = e
i:
	m.StepsLeft = b - 1
	Fn4547(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn686(m, l2, c+12, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	if f != c+16 {
		goto j
	}
	q = f
	goto i
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	j = v
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = w
	goto b
a:
	m.StepsLeft = b
	return
c:
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch E - l {
	case 0:
		i = 0
		n = l
		goto e
	default:
	case 3:
		goto l
	}
	m.StepsLeft = b - 1
	G = Fn686(m, l3, c+8, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = I
	p = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1579(m, l0, h, J, p, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto c
m:
	m.StepsLeft = b - 1
	Fn666(m, 3, 1, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	o = i
	p = n
	goto n
l:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = F
	n = 0
	goto e
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u := m.M
	var d, v, e, w, F, Q, R, x, b, q, f, g, G, y, r, H int32
	var I, z, h, S, T, ak, al, U, V, W, X, i, A, j, B, J int32
	var Y, Z, C, c, s, k, l, K, D, t, L, N, E, n, aa, ab int32
	var am, an, ac, ad, ae, af, ao, o, ag, ah, O, p, ai, aj, P int32
	d = l0
	v = l1
	e = l2
	w = l3
	F = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = e + w
	R = d + v
	x = 0
	b = x
	q = d
	f = x
	g = x
	G = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) < uint32(R) {
		goto i
	}
	if b == 0 {
		goto j
	}
	if f == 0 {
		p = b
		goto a
	}
	if g == 0 {
		p = b
		goto a
	}
	if uint32(G) < 2 {
		p = b
		goto a
	}
	i = d
	A = f
	j = e
	B = g
	J = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = j + B
	Z = i + A
	C = 0
	c = C
	s = i
	k = C
	l = C
	K = C
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) < uint32(Z) {
		goto m
	}
	if c == 0 {
		goto n
	}
	if k == 0 {
		o = c
		goto b
	}
	if l == 0 {
		o = c
		goto b
	}
	if uint32(K) < 2 {
		o = c
		goto b
	}
	m.StepsLeft = a - 1
	ao = Fn1599(m, i, k, j, l)
	u = m.M
	a = m.StepsLeft
	o = ao + c
b:
	ag = c + k
	if uint32(A) <= uint32(ag) {
		O = o
		goto c
	}
	ah = c + l
	if uint32(B) <= uint32(ah) {
		O = o
		goto c
	}
	i = i + k + c
	A = A - ag
	j = j + l + c
	B = B - ah
	J = o + J
	goto k
o:
	m.StepsLeft = a
	return P + F
i:
	y = b
	r = e
	H = f
	I = g
	z = G
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(r) < uint32(Q)) {
		b = y
		q = q + 1
		f = H
		g = I
		G = z
		goto h
	}
	h = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = h + q
	if uint32(R) <= uint32(S) {
		goto d
	}
	T = h + r
	if uint32(Q) <= uint32(T) {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(u, uint32(S))))
	al = int32(*(*uint8)(unsafe.Add(u, uint32(T))))
	if ak != al {
		goto d
	}
	h = h + 1
	goto q
r:
	if uint32(y) < uint32(h) {
		goto s
	}
	U = y
	V = H
	W = I
	X = z
t:
	y = U
	r = r + 1
	H = V
	I = W
	z = X
	goto p
d:
	goto r
s:
	U = h
	V = q - d
	W = r - e
	X = z + 1
	goto t
e:
	goto o
j:
	P = 0
	goto e
a:
	ai = b + f
	if uint32(v) <= uint32(ai) {
		P = p
		goto e
	}
	aj = b + g
	if uint32(w) <= uint32(aj) {
		P = p
		goto e
	}
	d = d + f + b
	v = v - ai
	e = e + g + b
	w = w - aj
	F = p + F
	goto g
u:
	p = O + J + b
	goto a
m:
	D = c
	t = j
	L = k
	N = l
	E = K
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(t) < uint32(Y)) {
		c = D
		s = s + 1
		k = L
		l = N
		K = E
		goto l
	}
	n = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = n + s
	if uint32(Z) <= uint32(aa) {
		goto f
	}
	ab = n + t
	if uint32(Y) <= uint32(ab) {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(u, uint32(aa))))
	an = int32(*(*uint8)(unsafe.Add(u, uint32(ab))))
	if am != an {
		goto f
	}
	n = n + 1
	goto w
x:
	if uint32(D) < uint32(n) {
		goto y
	}
	ac = D
	ad = L
	ae = N
	af = E
z:
	D = ac
	t = t + 1
	L = ad
	N = ae
	E = af
	goto v
f:
	goto x
y:
	ac = n
	ad = s - i
	ae = t - j
	af = E + 1
	goto z
c:
	goto u
n:
	O = 0
	goto c
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, E, d, F, G, j, k, H, l, I, n, o, e, J, K int32
	var p, q, L, r, N, s, t, f, O, P, u, v, Q, w, R, x int32
	var y, z, S, g, h, A, B, C, D, T int32
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-5) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch F - 6 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn678(m, d, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		g = d
		h = j
		goto b
	}
	l = k
g:
	n = l
	o = 0
h:
	e = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch J - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	p = 2
	m.StepsLeft = a - 1
	q = Fn678(m, e, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		g = e
		h = p
		goto b
	}
	r = q
k:
	s = r
	t = 0
l:
	f = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch O - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	u = 3
	m.StepsLeft = a - 1
	v = Fn678(m, f, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		g = f
		h = u
		goto b
	}
	w = v
o:
	x = w
	y = 0
p:
	if i != 3 {
		goto q
	}
	z = 0
r:
	m.StepsLeft = a - 1
	Fn1609(m, l1, o, n, t, s, y, x, z, l2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn661(m, D, C, 0, A, B)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn660(m, 3, 4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		A = 0
		B = c
		C = c
		D = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	A = 26
	B = g
	C = h
	D = 9
	goto c
f:
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	n = c
	o = I
	goto h
e:
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	l = G
	goto g
j:
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	s = c
	t = N
	goto l
i:
	K = *(*int32)(unsafe.Add(b, uint32(e)))
	r = K
	goto k
n:
	R = *(*int32)(unsafe.Add(b, uint32(f)))
	x = 0
	y = R
	goto p
m:
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	w = P
	goto o
q:
	z = l0 + 96
	goto r
}
func Fn1635(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, C, n, D, f, E, F, o, p, G, g, h, H, I, q, r int32
	var J, s, t, u, v, w, x, K, i, y, L, j, z, k, A, l int32
	var c, d, N, B, O int32
	e = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 2 {
		goto c
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 6 {
		goto d
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn678(m, f, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p == 0 {
		s = f
		t = o
		goto e
	}
	g = p
f:
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 6 {
		goto g
	}
	q = 2
	m.StepsLeft = a - 1
	r = Fn678(m, h, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto b
	}
	s = h
	t = q
e:
	u = s
	v = 4
	w = t
	x = 9
h:
	m.StepsLeft = a - 1
	Fn661(m, x, w, 0, v, u)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if y == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+12))
	z = 16
	k = g + z
	A = i + z
	m.StepsLeft = a - 1
	l = Fn1559(m, k, A, j+k, y+A, 0)
	b = m.M
	a = m.StepsLeft
	if uint32(l) < uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	n = 2
	m.StepsLeft = a - 1
	Fn660(m, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		u = e
		v = e
		w = e
		x = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	g = F
	goto f
g:
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	i = I
	goto b
i:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8471104, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	c = j - l
	m.StepsLeft = a - 1
	d = Fn4873(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	B = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(c+B))) = uint8(O)
	m.StepsLeft = a
	return
k:
	base.MemoryCopy(m, B, l+k, c)
	goto l
}
func Fn1637(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn678(m, g, p)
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
	Fn661(m, s, t, 0, u, r)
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
	e = Fn4876(m, v, 2, 24)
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
	d = Fn4877(m, e, 1, c, 24)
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
	Fn660(m, o, o)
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
func Fn1648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, f, j, t, k, u, v, g, w, x, l, n, y, o, p int32
	var q, r, z, c, d, A, B, e, C, h, D, E int32
	var F int64
	i = 0
	s = m.G0
	f = s - 16
	m.G0 = f
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != j {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	n = Fn678(m, g, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto c
	}
	o = g
	p = 9
	q = l
	r = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) <= 1 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(D)
	F = *(*int64)(unsafe.Add(a, uint32(v-16)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	m.StepsLeft = b - 1
	Fn1631(m, f+8, h, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	k = 1
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	c = x
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
h:
	base.MemoryCopy(m, h, c+16, d)
	goto i
}
func Fn1871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, r, O, P, l, Q, s, R, t, S, u, T, g, n, v int32
	var U, w, o, x, i, j, V, y, W, X, z, p, A, q, B, C int32
	var D, Y, E, c, d, Z, aa, ab, F, ac, G, ad, H, I, k, ae int32
	var af, h, J, K, ag, ah, ai, aj, ak, al, am, L, an, e int32
	_, _ = aj, al
	N = m.G0
	f = N - 16
	m.G0 = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O + 1
	if r != 10 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if Y == D {
		goto j
	}
	E = l1
k:
	c = E
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ad|d)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	k = I + G
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if d == ae {
		goto n
	}
o:
	H = k + 12
	goto m
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P != 8 {
		e = 0
		goto a
	}
	if l2 != 0 {
		c = l1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != 1 {
		c = l1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(t)+232))
	if S != 0 {
		c = l1
		goto b
	}
	u = t + 44
	T = *(*int32)(unsafe.Add(a, _consts[23]))
	g = *(*int32)(unsafe.Add(a, uint32(T)+268))
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n+(v|U)<<2)))
	if w == -1 {
		goto e
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == g {
		q = o
		goto f
	}
	i = o
	j = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(V != v) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != W {
		goto g
	}
	m.StepsLeft = b - 1
	X = Fn6380(m, j+16, g+16, y)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		q = i
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto e
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != g {
		i = p
		j = A
		goto r
	}
	q = p
f:
	B = q
s:
	if B != 0 {
		c = l1
		goto b
	}
	e = 0
	goto a
p:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 1 {
		c = l1
		goto b
	}
	goto q
e:
	B = 0
	goto s
j:
	E = C + D
	goto k
t:
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	m.StepsLeft = b - 1
	aj = Fn4450(m, l0, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	al = Fn4450(m, l0, d+1, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
	e = 0
	goto a
d:
	goto t
c:
	h = 0
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(d) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ab + d<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ac != 0 {
		h = F
		goto d
	}
	goto c
n:
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if af == 0 {
		h = k
		goto d
	}
	goto o
u:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 10 {
		goto v
	}
	K = -1
	if J == K {
		e = K
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ah
	goto a
v:
	e = J
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = Fn4905(m, l0, n, 0)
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
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, c, h, F, i, s, G, H, e, I, t, J, j, K, k int32
	var l, u, L, n, v, w, N, O, f, x, P, o, p, Q, R, S int32
	var T, U, V, y, q, W, X, Y, Z, aa, z, A, B, ab, ac, ad int32
	var d, C, ae, D, af, ag, ah, g int32
	_, _, _ = I, P, ac
	r = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	base.MemoryFill(m, c+28, r, int32(44))
	h = -1
	if l0 == r {
		g = h
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if F == 0 {
		g = h
		goto c
	}
	i = 8444133
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[65])))
	m.StepsLeft = a - 1
	H = Fn6379(m, 8519534, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn6384(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn6384(m, i, 120)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto j
	}
	k = j
k:
	if e == 114 {
		goto l
	}
	l = k | 4096
m:
	if e == 119 {
		goto n
	}
	u = l
o:
	L = m.G0
	n = L - 16
	m.G0 = n
	m.StepsLeft = a - 1
	v = Fn6245(m, l0, n+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	O = Fn6241(m, v, N, u|base.B2i32(e == 97))
	b = m.M
	a = m.StepsLeft
	f = O
q:
	m.G0 = n + 16
	if f < 0 {
		o = s
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn6336(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn6233(m, f)
	b = m.M
	a = m.StepsLeft
	o = 0
d:
	p = o
r:
	if p == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn537(m, c+72, p, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	U = Fn4853(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 636
	q = U
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	Fn4405(m, q, 0, y, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = 70368744177664
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Z = Fn4865(m, 131072)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = Z
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = z
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	A = 0
	B = c + 28
	m.StepsLeft = a - 1
	Fn4405(m, B, 8, A, l2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1399(m, c+72, l2, 1, 637, c+16)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if C&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)))
	D = ae - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	if D != 0 {
		goto b
	}
	if C&128 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4463(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn545(m, c+72)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = A
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return g
e:
	*(*int32)(unsafe.Add(b, _consts[67])) = 28
	p = 0
	goto r
f:
	t = 67108864
	goto g
h:
	j = 335544320
	goto i
j:
	k = j | 16384
	goto k
l:
	l = k
	goto m
n:
	u = l | 32768
	goto o
p:
	*(*int32)(unsafe.Add(b, _consts[67])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4365(m, 32, 8473712, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		g = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
t:
	m.StepsLeft = a - 1
	S = Fn4825(m, 44)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 635
	q = S
	goto u
v:
	m.StepsLeft = a - 1
	X = Fn4825(m, 131072)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto w
x:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn1928(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, f, x, g, h, i, y, j, k, l, n, z, A int32
	var B, o, C, p, d, D, E, F, G, H, I, J, q, K, L, r int32
	var N, s, O, P, Q, R, t, S, T, U, u, V, W, X int32
	_ = I
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != e {
		goto d
	}
	h = l0 + 48
	i = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == i {
		goto e
	}
	j = 14
	k = i
	l = h
	n = 1
f:
	m.StepsLeft = b - 1
	Fn661(m, k, n, 0, j, l)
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
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	o = Fn83(m, A, 8493597, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn1341(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	F = Fn81(m, d, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	I = Fn707(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn769(m, K, q, 8408641, 6, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N - 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn776(m, O, s, P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn773(m, S, t, 8459254, 7, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn773(m, V, u, 8468349, 10, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	f = 1
	m.StepsLeft = b - 1
	Fn660(m, f, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn2081(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, S, c, s, t, T, u, v, w, U, n, V, W, X, Y, Z int32
	var x, y, z, A, B, C, D, E, aa, o, F, ab, d, ac, ad, ae int32
	var i, af, j, ag, k, ah, p, e, G, H, I, J, q, K, L, N int32
	var r, O, P, ai, g, f, h, aj, Q, ak, R int32
	l = 0
	S = m.G0
	c = S - 4112
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(s) {
		goto h
	}
	if s == 0 {
		o = l
		goto d
	}
	v = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 9 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U != V {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = Y
d:
	m.StepsLeft = b - 1
	F = Fn2076(m, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	d = c + 15
	m.StepsLeft = b - 1
	ac = Fn3061(m, F, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto l
	}
	R = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
e:
	m.G0 = c + 4112
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn661(m, B, D, 0, E, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
h:
	t = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		u = 0
		B = t
		C = u
		D = l
		E = u
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	x = 1
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if y != 0 {
		goto n
	}
	z = 9
o:
	if y != 0 {
		goto p
	}
	A = 15
q:
	B = z
	C = v
	D = x
	E = A
	goto f
i:
	if w != 1 {
		goto g
	}
	o = l
	goto d
r:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
j:
	W = *(*int32)(unsafe.Add(a, _consts[72]))
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W != X {
		goto r
	}
	goto k
n:
	z = x
	goto o
p:
	A = 0
	goto q
l:
	if d&3 == 0 {
		e = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae == 0 {
		goto s
	}
	i = c + 16
	if i&3 == 0 {
		e = i
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		g = i
		goto c
	}
	j = c + 17
	if j&3 == 0 {
		e = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		g = j
		goto c
	}
	k = c + 18
	if k&3 == 0 {
		e = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		g = k
		goto c
	}
	p = c + 19
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
b:
	G = e - 5
	H = e - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	q = H + I
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = q
		goto t
	}
	N = J
	r = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai != 0 {
		N = P
		r = r + O
		goto u
	}
	g = P
c:
	f = g - d
v:
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	Q = h + 16
	if f != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(f+Q))) = uint8(ak)
	R = 262
	goto m
s:
	f = 0
	goto v
w:
	base.MemoryCopy(m, Q, d, f)
	goto x
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, i, c, s, h, t, u, v, w, x, y, j, z, f, A int32
	var B, C, D, E, k, F, G, H, l, n, o, g, p, q, I, e int32
	var J int64
	r = m.G0
	d = r - 32
	m.G0 = d
	if l2 != 4097 {
		e = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	J = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	v = Fn3109(m, u, c, d+16, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	f = -1
	if v == f {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch E {
	case 0:
		e = f
		goto b
	default:
	case 2, 3:
		q = 0
		goto d
	case 6:
		goto e
	}
	k = d + 16
	m.StepsLeft = b - 1
	F = Fn4566(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4547(m, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = f
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 39, 8578117, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	Fn4547(m, d+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = q
	goto b
e:
	l = 4095
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l) <= uint32(o) {
		goto g
	}
	g = o
h:
	if g != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[75]))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(p)
	q = 4097
	goto d
g:
	g = l
	goto h
i:
	base.MemoryCopy(m, l1, n+16, g)
	goto j
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, o, p, q, f, r, s, d, t, u, v, w, c int32
	var x, g, y, z, A, B, C, h, D, E, F, i, G, H, I int32
	var j int64
	if l1&1 != 0 {
		goto d
	}
e:
	if l1&2 != 0 {
		goto f
	}
g:
	if l1&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != d {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	if l1&8 != 0 {
		goto k
	}
l:
	if l1&16 != 0 {
		goto m
	}
n:
	if l1&32 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l2, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != o {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
q:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto r
h:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l2, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) < uint32(y) {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = x
	goto s
t:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l2, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto u
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != D {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto n
v:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto w
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != G {
		goto x
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto p
x:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l2, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2174(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
		goto a
	}
	a = l0
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(a) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
		goto b
	default:
		c = b
	case 4:
		goto e
	}
a:
	m.StepsLeft = d
	return c
d:
	c = 1
	goto a
b:
	a = f + 1
	goto c
e:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto b
	default:
		c = b
		goto a
	}
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, j, k, l, n, o, p, g, q, r, s, t, u, v, h int32
	var d, w, x, y, z, i, A, B, C, D, E, F, G, H, I, J int32
	var e, K int32
	f = 0
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch p - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto g
	default:
	case 4:
		goto h
	case 14:
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	F = Fn2187(m, l0, E, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(H))) = 0
	m.StepsLeft = a - 1
	I = Fn2189(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
d:
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2191(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
i:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn2187(m, l0, s, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	h = c + 1
	m.StepsLeft = a - 1
	d = Fn2186(m, l0, h, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn2187(m, l0, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	i = Fn2188(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn2189(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn2187(m, l0, k, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a
	return 0
g:
	c = c + 1
	goto c
h:
	m.StepsLeft = a - 1
	g = Fn2184(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto c
	}
	goto e
j:
	m.StepsLeft = a - 1
	Fn2191(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn2208(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
		goto a
	}
	a = l0
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(a) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
		goto b
	default:
		c = b
	case 4:
		goto e
	}
a:
	m.StepsLeft = d
	return c
d:
	c = 1
	goto a
b:
	a = f + 1
	goto c
e:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto b
	default:
		c = b
		goto a
	}
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var a, g, b, h, i, j, f, c int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		c = a
		goto a
	}
	if l2 == 1 {
		goto c
	}
d:
	b = l0
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(b) {
		goto f
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch h - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = b
		goto b
	default:
		c = a
	case 4:
		goto g
	}
a:
	m.StepsLeft = d
	return c
c:
	if uint32(l1) <= uint32(l0) {
		c = a
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if g != 47 {
		c = a
		goto a
	}
	goto d
f:
	c = 1
	goto a
b:
	b = f + 1
	goto e
g:
	if l1-b < 3 {
		c = a
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(b)+1)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(b)+2)))
	switch j - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = b + 2
		goto b
	default:
		c = a
		goto a
	}
}
func Fn2217(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
		goto a
	}
	a = l0
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(a) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
		goto b
	default:
		c = b
	case 4:
		goto e
	}
a:
	m.StepsLeft = d
	return c
d:
	c = 1
	goto a
b:
	a = f + 1
	goto c
e:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto b
	default:
		c = b
		goto a
	}
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn2194(m, h, l0, l0+l1)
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
	w = Fn2171(m, c+92)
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
	D = Fn2228(m, d, g-d)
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
	F = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	G = Fn498(m, F, 8491092, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn2195(m, c+92)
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
	J = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	K = Fn498(m, J, 8537615, 0)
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
	o = Fn2226(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	r = Fn498(m, q, 8508931, 0)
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
	t = Fn2227(m, e, f, l2, l4)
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
	Fn2195(m, f)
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
	y = Fn2226(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	B = Fn498(m, A, 8537615, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn2229(m)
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
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 10968976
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
	e = 10883632
	f = -128024
	goto b
m:
	e = 10816400
	f = -334
	goto b
n:
	e = 10818288
	f = -16422
	goto b
i:
	e = 10886656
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
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, j, y, k, l, n, o, f, g, d, p, q, h, z, i, A int32
	var r, c, s, t, u, v, w, x int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = e
	n = j - k
	o = k
e:
	f = o
	g = l
	d = n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = i
	c = A<<8 + d
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto i
	}
	if c&-2048 != 55296 {
		x = c
		goto b
	}
	v = 56320
	if c&v != v {
		goto j
	}
k:
	m.StepsLeft = b
	return 2097151
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = y
	n = e
	o = 0
	goto e
l:
	f = 1
	d = q
	goto a
m:
	f = 0
	g = w
	goto a
b:
	m.StepsLeft = b
	return x
c:
	x = 3145727
	goto b
f:
	p = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(p) < uint32(l3) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = h
	c = z | d<<8
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) < uint32(l3) {
		goto m
	}
	goto c
i:
	t = c - 56320
	if !(uint32(t) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = r
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = s<<10 + t - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	m.StepsLeft = b
	return u
}
func Fn2470(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, c, h, i, d, a int32
	if 1114110 < uint32(l0) {
		a = 9394976
		goto b
	}
	if uint32(l0) <= 210041 {
		goto c
	}
	if uint32(l0) < 917505 {
		goto a
	}
	if uint32(l0) <= 983040 {
		goto d
	}
	if uint32(l0) < 1048573 {
		goto a
	}
	d = 9395200
	if uint32(l0) < 1048577 {
		a = d
		goto b
	}
	if uint32(l0) < 1114109 {
		goto a
	}
	if l0 != 1114110 {
		a = d
		goto b
	}
a:
	a = 9394976
b:
	return a
c:
	if uint32(l0) <= 83526 {
		goto e
	}
	if uint32(l0) < 90368 {
		goto a
	}
	if uint32(l0) <= 101874 {
		goto f
	}
	if uint32(l0) < 110576 {
		goto a
	}
	c = 2
	h = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(c)%32))+uint32(_consts[79])))
	return h<<(uint(c)%32) + 9394976
e:
	if uint32(l0) <= 57344 {
		goto g
	}
	if uint32(l0) < 63743 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[80]))))
	return f<<2 + 9394976
g:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[78]))))
	return e<<2 + 9394976
f:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[81]))))
	return g<<2 + 9394976
d:
	if uint32(l0) <= 917999 {
		goto h
	}
	if l0 != 983040 {
		goto a
	}
	a = 9395200
	goto b
h:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[82]))))
	return i<<2 + 9394976
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, i, e, j, t, k, u, c, v, w, l, n, o, p int32
	var x, y, d, z, A, B, C, D, E, F, f, G, q int32
	var H, r, I, J, K, L, N int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		goto c
	}
	e = 8593637
	j = 0
d:
	m.StepsLeft = b - 1
	Fn2496(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(k)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v != 0 {
		f = k
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	I = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = r
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	if e != 0 {
		goto e
	}
	n = c + 3
f:
	if e != 0 {
		goto g
	}
	o = 0
h:
	m.StepsLeft = b - 1
	p = Fn2504(m, l0, l, n, o, 12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 11289976 {
		goto i
	}
j:
	d = l0 + 12
	if p != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2501(m, c+24, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	f = 0
b:
	m.G0 = c + 48
	if f != 0 {
		goto n
	}
	q = 0
o:
	m.StepsLeft = b
	return q
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 8593637
q:
	e = i
	j = h
	goto d
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
e:
	n = e
	goto f
g:
	o = j
	goto h
i:
	m.StepsLeft = b - 1
	Fn2497(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2501(m, d, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	J = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	f = p
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn2546(m, l2, 8399633)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn2590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, v, Q, w, q, R, S, x, y, T, z, d, A, r, c int32
	var e, U, B, C, s, t, D, E, V, W, F, f, G, g, H, X int32
	var Y, I, J, K, L, Z, h, i, j, k, l, aa, n, N, u, O int32
	var P, ab int32
	o = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(p-4) <= 4294967292 {
		goto g
	}
	q = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R == 6 {
		goto h
	}
	x = 1
	m.StepsLeft = a - 1
	y = Fn678(m, q, x)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if y != 0 {
		z = y
		goto e
	}
	h = 0
	i = 9
	j = x
	k = q
	l = 4
c:
	m.StepsLeft = a - 1
	Fn661(m, i, j, h, l, k)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	if u != 0 {
		goto i
	}
	P = 0
j:
	m.StepsLeft = a - 1
	Fn2582(m, l0, l1, z, P, l2, l2, O)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	if p == 3 {
		goto k
	}
	N = 0
l:
	u = n
	O = N
	goto f
g:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, 3)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		w = 0
		h = w
		i = v
		j = o
		k = o
		l = w
		goto c
	}
b:
	m.StepsLeft = a
	return
e:
	if p == 1 {
		u = o
		O = 0
		goto f
	}
	d = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 8 {
		goto m
	}
	I = A
n:
	if I == 1 {
		n = 0
		goto a
	}
	J = 0
	K = 2
	L = *(*int32)(unsafe.Add(b, _consts[83]))
	if L == J {
		goto o
	}
	Z = *(*int32)(unsafe.Add(b, uint32(L)+4))
	h = Z + 16
	i = 4
	j = K
	k = d
	l = 0
	goto c
h:
	S = *(*int32)(unsafe.Add(b, uint32(q)))
	z = S
	goto e
m:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	c = *(*int32)(unsafe.Add(b, _consts[83]))
	if c == 0 {
		n = r
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if e == c {
		n = r
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if U&1 != 0 {
		goto p
	}
	F = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(f == c)
	if f == c {
		g = G
		goto d
	}
	if f != 0 {
		F = f
		goto q
	}
	g = G
d:
	H = g
r:
	if H != 0 {
		goto s
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	I = Y
	goto n
p:
	B = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if B == 0 {
		goto t
	}
	C = B + 1
	s = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = C - 1
	D = 0
	E = base.B2i32(t != D)
	if t == D {
		g = E
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(e)+288))
	W = *(*int32)(unsafe.Add(b, uint32(V+s)))
	if W != c {
		C = t
		s = s + 4
		goto u
	}
	g = E
	goto d
t:
	H = 0
	goto r
s:
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	n = X
	goto a
o:
	h = J
	i = 9
	j = K
	k = d
	l = 19
	goto c
k:
	N = l0 + 80
	goto l
i:
	P = u - 8
	goto j
}
func Fn2726(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, D, q, E, r, F, s, t, u, v, G, c, w, H, x int32
	var I, i, j, k, e, J, y, z, K, A, f, l, n, g, L, B int32
	var N, O, C, o, h int32
	d = 0
	p = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D != p {
		goto c
	}
	r = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 7 {
		goto d
	}
	s = 9
	t = r
	u = 6
	v = 1
e:
	m.StepsLeft = a - 1
	Fn661(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(r)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if w == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if H&4 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+20))
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	f = A + 20
	l = A
	n = K * 24
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l)+8)))
	if L != 0 {
		goto i
	}
	C = g
j:
	o = 24
	f = f + o
	l = l + o
	n = n - o
	g = C
	goto h
c:
	q = 1
	m.StepsLeft = a - 1
	Fn660(m, q, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		s = p
		t = d
		u = d
		v = 0
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	h = 3
	goto b
k:
	h = 2
	goto b
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if w == x {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+16))
	i = x << 4
	j = 0
	k = I
	e = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if J != 0 {
		goto m
	}
	y = e
n:
	z = 16
	i = i - z
	j = j + 1
	k = k + z
	e = y
	goto l
m:
	if j != e {
		goto k
	}
	y = e + 1
	goto n
i:
	B = 2
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	if N != 0 {
		h = B
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(f-4)))
	if O != g {
		h = B
		goto b
	}
	C = g + 1
	goto j
}
func Fn2731(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, e, l, A, n, o, B, p, q, r, C, s, h, t, D int32
	var E, i, f, u, g, F, G, j, v, H, d, I, J, K, L, w int32
	var N, x, k, y int32
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto e
	}
	n = l0 + 48
	o = 1
	if e == o {
		u = 0
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch B - 2 {
	case 0:
		goto f
	case 1:
		i = e
		f = o
		goto b
	default:
	}
	p = 2
	q = l0 - -64
	m.StepsLeft = a - 1
	r = Fn682(m, q, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r != 2 {
		goto g
	}
	s = 9
	h = p
	t = q
h:
	m.StepsLeft = a - 1
	Fn661(m, s, h, 0, h, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	if k != 0 {
		goto j
	}
	y = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto i
l:
	j = 0
	m.StepsLeft = a - 1
	v = Fn753(m, n, j, f, c+12, j, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if I != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4548(m, d+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	N = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if N&64 != 0 {
		goto n
	}
	x = 262
o:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = x
	k = v
	goto c
d:
	g = 0
	m.StepsLeft = a - 1
	F = Fn753(m, n, g, u, g, g, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
	goto c
b:
	if 3 <= uint32(i) {
		goto l
	}
	u = f
	goto d
f:
	i = e
	f = 0
	goto b
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = E
	f = base.B2i32(r != 0)
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	Fn660(m, l, 3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = l
		h = 0
		t = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
m:
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn761(m, d, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = v
	goto c
n:
	x = 6
	goto o
j:
	y = 3
	goto k
}
func Fn2740(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	i = Fn6234(m, D, 1, d+8)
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
	o = Fn682(m, n, l)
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
	H = Fn864(m, f, 65, 8397557, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(p)
	m.StepsLeft = b - 1
	S = Fn286(m, f, p)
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
	*(*int32)(unsafe.Add(a, _consts[67])) = i
	goto f
c:
	m.StepsLeft = b - 1
	Fn661(m, s, t, 0, r, u)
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
	Fn660(m, 0, k)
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
	K = Fn4411(m, c+32, c+16)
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
func Fn2754(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn661(m, e, f, 0, h, g)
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
	c = Fn2745(m, k+16, L, x, l, 2)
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
	Fn660(m, 2, -1)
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
	v = Fn678(m, d, u)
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
	A = *(*int32)(unsafe.Add(a, _consts[71]))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[72]))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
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
	P = Fn3033(m, F, c+16, O)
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2772(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, e, w, U, x, V, j, W, y, z, X, Y, c, A, Z int32
	var f, aa, k, ab, l, ac, n, ad, p, g, B, C, D, E, q, F int32
	var G, H, r, I, J, ae, h, K, s, t, u, v, af, ag, ah, d int32
	var L, N, O, P, Q, ai, aj, ak, al, R, am, i, an, S, ao int32
	o = 0
	T = m.G0
	e = T - 4112
	m.G0 = e
	w = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != w {
		goto f
	}
	j = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W != 6 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	c = Y
h:
	A = 16
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = c + A
	if f&3 == 0 {
		g = f
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aa == 0 {
		goto i
	}
	k = c + 17
	if k&3 == 0 {
		g = k
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 0 {
		h = k
		goto c
	}
	l = c + 18
	if l&3 == 0 {
		g = l
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac == 0 {
		h = l
		goto c
	}
	n = c + 19
	if n&3 == 0 {
		g = n
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ad == 0 {
		h = n
		goto c
	}
	p = c + 20
	if p&3 != 0 {
		h = p
		goto c
	}
	g = p
b:
	B = g - 5
	C = g - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	q = C + D
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = q
		goto j
	}
	H = E
	r = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae != 0 {
		H = J
		r = r + I
		goto k
	}
	h = J
c:
	K = h - f
l:
	if Z == K {
		goto m
	}
	s = 9
	t = j
	u = 1
	v = A
e:
	m.StepsLeft = b - 1
	Fn661(m, s, u, 0, v, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.G0 = e + 4112
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	ag = Fn1387(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	d = Fn6252(m, f, e+16, 4095)
	a = m.M
	b = m.StepsLeft
	if d == -1 {
		goto o
	}
	R = e + 16
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(R+d))) = uint8(am)
	m.StepsLeft = b - 1
	i = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = i + 16
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(ao)
	goto d
f:
	x = 1
	m.StepsLeft = b - 1
	Fn660(m, x, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		s = w
		t = o
		u = o
		v = o
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	y = 1
	m.StepsLeft = b - 1
	z = Fn678(m, j, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto h
	}
	s = 9
	t = j
	u = y
	v = 16
	goto e
i:
	K = 0
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	N = *(*int32)(unsafe.Add(a, _consts[85]))
	if N == 0 {
		goto r
	}
	P = N
s:
	if uint32(L) <= 76 {
		goto t
	}
	Q = 0
u:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[86]))))
	aj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	ak = Fn6301(m, ai+10453308, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432873, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
r:
	O = 28076628
	*(*int32)(unsafe.Add(a, _consts[85])) = O
	P = O
	goto s
t:
	Q = L
	goto u
p:
	base.MemoryCopy(m, S, R, d)
	goto q
}
func Fn2773(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, ae, e, A, af, B, ag, i, ah, C, D, ai, E, aj, d, F int32
	var G, j, ak, k, al, l, am, n, an, r, f, H, I, J, K, s int32
	var L, N, O, t, P, Q, ao, h, R, u, v, w, x, ap, g, S int32
	var aq, T, c, ar, U, y, z, V, W, as, o, X, at, p, Y, au int32
	var av, aw, ax, ay, az, aA, aB, aC, Z, aa, ab, ac, ad, aD, aE, aF int32
	var aG, aH, aI int32
	var aJ int64
	q = 0
	ae = m.G0
	e = ae - 160
	m.G0 = e
	base.MemoryFill(m, e+16, q, int32(144))
	A = 1
	af = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if af != A {
		goto h
	}
	i = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ah != 6 {
		goto i
	}
	E = *(*int32)(unsafe.Add(b, uint32(i)))
	if E != 0 {
		d = E
		goto g
	}
	aj = *(*int32)(unsafe.Add(b, 12))
	g = aj
	S = 0
j:
	if g == 0 {
		goto k
	}
	T = S + 16
	m.StepsLeft = a - 1
	c = Fn4882(m, T, g)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	U = 0
	if g == U {
		goto b
	}
	y = c + g
	z = U
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = z + (y - 1)
	if uint32(V) < uint32(c) {
		goto m
	}
	W = z - 1
	as = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if as == 47 {
		z = W
		goto l
	}
	o = W
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = o + y
	if uint32(c) <= uint32(X) {
		goto o
	}
	av = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(av)
b:
	m.StepsLeft = a - 1
	az = Fn1387(m, c)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	aC = Fn6505(m, T, e+16, 1)
	b = m.M
	a = m.StepsLeft
	if aC == -1 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	aJ = *(*int64)(unsafe.Add(b, uint32(e)+16))
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(aJ)
c:
	m.G0 = e + 160
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn661(m, v, u, 0, x, w)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
h:
	B = 1
	m.StepsLeft = a - 1
	Fn660(m, B, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		u = 0
		v = A
		w = q
		x = q
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	F = 16
	G = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = d + F
	if j&3 == 0 {
		f = j
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ak == 0 {
		goto r
	}
	k = d + 17
	if k&3 == 0 {
		f = k
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if al == 0 {
		h = k
		goto e
	}
	l = d + 18
	if l&3 == 0 {
		f = l
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if am == 0 {
		h = l
		goto e
	}
	n = d + 19
	if n&3 == 0 {
		f = n
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if an == 0 {
		h = n
		goto e
	}
	r = d + 20
	if r&3 != 0 {
		h = r
		goto e
	}
	f = r
d:
	H = f - 5
	I = f - 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 4
	K = H + J
	s = I + J
	L = *(*int32)(unsafe.Add(b, uint32(s)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = s
		goto s
	}
	O = K
	t = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 1
	Q = O + P
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ao != 0 {
		O = Q
		t = t + P
		goto t
	}
	h = Q
e:
	R = h - j
u:
	if G == R {
		g = G
		S = d
		goto j
	}
	u = 1
	v = 9
	w = i
	x = F
	goto f
i:
	C = 1
	m.StepsLeft = a - 1
	D = Fn678(m, i, C)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != 0 {
		d = D
		goto g
	}
	u = C
	v = 9
	w = i
	x = 16
	goto f
r:
	R = 0
	goto u
k:
	m.StepsLeft = a - 1
	Fn673(m, 1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
m:
	ay = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ay)
	goto b
v:
	ax = 0
	*(*uint8)(unsafe.Add(b, uint32(c+(g+p)+1))) = uint8(ax)
	goto b
w:
	aw = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aw)
	goto b
o:
	at = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if at != 47 {
		o = o - 1
		goto n
	}
	p = o
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = p + y
	if uint32(Y) < uint32(c) {
		goto w
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if au != 47 {
		goto v
	}
	p = p - 1
	goto x
p:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
q:
	Z = *(*int32)(unsafe.Add(b, _consts[67]))
	aa = *(*int32)(unsafe.Add(b, _consts[85]))
	if aa == 0 {
		goto y
	}
	ac = aa
z:
	if uint32(Z) <= 76 {
		goto A
	}
	ad = 0
B:
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(ad<<1)+uint32(_consts[86]))))
	aE = *(*int32)(unsafe.Add(b, uint32(ac)+20))
	m.StepsLeft = a - 1
	aF = Fn6301(m, aD+10453308, aE)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e))) = aF
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, e)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	goto c
y:
	ab = 28076628
	*(*int32)(unsafe.Add(b, _consts[85])) = ab
	ac = ab
	goto z
A:
	ad = Z
	goto B
}
func Fn2802(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, f, r, D, E, k, F, l, G, H, c, g, n, s, I int32
	var J, K, t, u, h, v, w, L, i, N, O, x, P, Q, R, o int32
	var S, j, T, U, V, W, X, d, Y, Z, e, y, p, aa, z, ab int32
	var A, B, ac int32
	q = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	r = l1 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	k = Fn4409(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = H
	g = q
	n = G
	s = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = f + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if I&4 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = K
	u = g
	h = J
	v = c + 24
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 0 {
		goto a
	}
	if w == 10 {
		goto g
	}
	i = c
h:
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	x = Fn85(m, i, 8461762, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn887(m, x, 536870915, f+12, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(o == -1)|base.B2i32(1023 < o) != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+S<<2) <= uint32(j) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != T {
		j = j + 4
		goto i
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn4437(m, k, h, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = W
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Y == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(Z != 10)|base.B2i32(y != 1) == 0 {
		goto l
	}
	A = y
	B = e
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
a:
	c = v
	g = u
	n = n - 1
	s = h
	goto c
e:
	t = g
	u = g + 1
	h = s
	v = c + 16
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L + 8
	goto h
j:
	m.StepsLeft = b - 1
	U = Fn4453(m, k, t, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = U
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if z&65280 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ab
	B = p
	goto m
}
func Fn2810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, u, L, h, N, i, O, v, j, P, o, d, w, x, y int32
	var z, p, A, B, C, q, D, E, Q, f, e, g, R, F, S, G int32
	var k, T, l, H, U, n, V, W, r, X, Y, s, Z, aa, t, ab int32
	var ac, I, ad, J, ae, af int32
	K = m.G0
	c = K - 96
	m.G0 = c
	u = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l3 != 0 {
		goto f
	}
	G = 1
g:
	k = 4
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(T)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	if U&k == 0 {
		s = H
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, n, W, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if X&64 != 0 {
		s = n
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	s = n
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = 0
	m.StepsLeft = b - 1
	Fn3107(m, s, Z, aa, t, 6, c, t, t)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ac == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ad - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4827(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return
f:
	if l3&3 == 0 {
		d = l3
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if L == 0 {
		goto h
	}
	h = l3 + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		f = h
		goto c
	}
	i = l3 + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		f = i
		goto c
	}
	v = 3
	j = l3 + v
	if j&v == 0 {
		d = j
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
		f = j
		goto c
	}
	o = l3 + 4
	if o&3 != 0 {
		f = o
		goto c
	}
	d = o
b:
	w = d - 5
	x = d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto i
	}
	C = z
	q = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Q != 0 {
		C = E
		q = q + D
		goto j
	}
	f = E
c:
	e = f - l3
k:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if e != 0 {
		goto l
	}
m:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	G = 262
	goto g
h:
	e = 0
	goto k
a:
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, F, l3, e)
	goto m
}
func Fn2824(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn661(m, g, f, 0, i, h)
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
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	v = Fn3032(m, r, 5, O, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2956(m, r)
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
	Fn660(m, j, j)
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
	H = Fn685(m, e, c+12, t)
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
	B = *(*int32)(unsafe.Add(a, _consts[71]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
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
	Fn668(m, 2, 8564782, 0)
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
func Fn2844(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, cL, d, aG, cM, aH, cN, E, cO, aI, aJ, cP, cQ, l, aK, cR int32
	var h, cS, F, cT, G, cU, H, cV, aa, p, aL, aM, aN, aO, ab, aP int32
	var aQ, aR, ac, aS, aT, cW, t, aU, ad, ae, af, ag, cX, aV, aW, aX int32
	var cY, ah, aY, aZ, cZ, a0, a1, f, c0, j, a2, ai, a3, c1, a4, I int32
	var u, a5, c2, aj, a6, a7, a8, J, c3, a9, ba, ak, bb, c4, bc, K int32
	var v, bd, c5, al, be, bf, bg, L, c6, bh, bi, am, bj, c7, bk, N int32
	var w, bl, c8, an, bm, bn, bo, O, c9, bp, bq, ao, br, da, bs, P int32
	var x, bt, db, ap, bu, bv, bw, dc, bx, dd, by, i, k, n, aq, bz int32
	var bA, bB, bC, ar, bD, bE, bF, as, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, Q, R, at, au, av, bV, bW, de, q int32
	var r, y, aw, bX, ax, bY, bZ, b0, b1, b2, b3, e, df, b4, dg, b5 int32
	var dh, b6, di, b7, dj, b8, dk, b9, dl, ca, dm, dn, cb, cc, cd, g int32
	var ce, ay, cf, do, cg, S, z, ch, dp, az, ci, cj, ck, T, dq, cl int32
	var cm, aA, cn, dr, co, U, A, cp, ds, aB, cq, cr, cs, V, dt, ct int32
	var cu, aC, cv, du, cw, W, B, cx, dv, aD, cy, cz, cA, X, dw, cB int32
	var cC, aE, cD, dx, cE, Y, C, cF, dy, aF, cG, cH, cI, dz, b, o int32
	var s, D, dA, cJ, dB int32
	var cK int64
	_, _, _, _, _, _, _, _ = c2, c5, c8, db, dp, ds, dv, dy
	Z = 0
	cL = m.G0
	d = cL - 32
	m.G0 = d
	aG = 1
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cM != aG {
		goto m
	}
	E = l0 + 48
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cO != 6 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	l = cQ
o:
	aK = 16
	cR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = l + aK
	if h&3 == 0 {
		p = h
		goto c
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cS == 0 {
		goto p
	}
	F = l + 17
	if F&3 == 0 {
		p = F
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cT == 0 {
		t = F
		goto d
	}
	G = l + 18
	if G&3 == 0 {
		p = G
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cU == 0 {
		t = G
		goto d
	}
	H = l + 19
	if H&3 == 0 {
		p = H
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cV == 0 {
		t = H
		goto d
	}
	aa = l + 20
	if aa&3 != 0 {
		t = aa
		goto d
	}
	p = aa
c:
	aL = p - 5
	aM = p - 4
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = 4
	aO = aL + aN
	ab = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = ab
		goto q
	}
	aR = aO
	ac = ab
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = 1
	aT = aR + aS
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cW != 0 {
		aR = aT
		ac = ac + aS
		goto r
	}
	t = aT
d:
	aU = t - h
s:
	if cR == aU {
		goto t
	}
	ad = 9
	ae = E
	af = 1
	ag = aK
j:
	m.StepsLeft = c - 1
	Fn661(m, ad, af, 0, ag, ae)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto f
	}
g:
	m.G0 = d + 32
	m.StepsLeft = c
	return
t:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aV)
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(d))) = cK
	aW = 58
	m.StepsLeft = c - 1
	aX = Fn6385(m, h, aW)
	a = m.M
	c = m.StepsLeft
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cY == aW {
		goto u
	}
	ah = aV
v:
	if ah != 0 {
		goto w
	}
	aY = 46
	m.StepsLeft = c - 1
	aZ = Fn6385(m, h, aY)
	a = m.M
	c = m.StepsLeft
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cZ == aY {
		goto x
	}
	a0 = 0
y:
	if a0 == 0 {
		goto z
	}
	a1 = 1
A:
	f = 0
	c0 = m.G0
	j = c0 - 16
	switch a1 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 5
	o = -1
b:
	if o <= 0 {
		goto D
	}
	if ah != 0 {
		goto E
	}
	s = 4
F:
	m.StepsLeft = c - 1
	D = Fn4873(m, s&16+24)
	a = m.M
	c = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	cJ = D + 16
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(s+cJ))) = uint8(dB)
	goto g
m:
	aH = 1
	m.StepsLeft = c - 1
	Fn660(m, aH, aH)
	a = m.M
	c = m.StepsLeft
	cN = m.ExcPending
	if cN == 0 {
		ad = aG
		ae = Z
		af = Z
		ag = Z
		goto j
	}
f:
	m.StepsLeft = c
	return
n:
	aI = 1
	m.StepsLeft = c - 1
	aJ = Fn678(m, E, aI)
	a = m.M
	c = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto f
	}
	if aJ != 0 {
		l = aJ
		goto o
	}
	ad = 9
	ae = E
	af = aI
	ag = 16
	goto j
p:
	aU = 0
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
u:
	ah = aX
	goto v
w:
	a1 = 2
	goto A
x:
	a0 = aZ
	goto y
a:
	o = b
	goto b
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bx == 58 {
		goto I
	}
	by = h
J:
	i = 0
	k = by
	n = -1
	aq = bx
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = 0
	if base.B2i32(aq&255 == 58)&base.B2i32(n < bz) == bz {
		goto L
	}
	as = 1
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(j|i&7<<(uint(as)%32)))) = uint16(bG)
	bH = k + as
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bI == bG {
		goto M
	}
	if i != 7 {
		cb = bH
		cc = i
		cd = bI
		goto k
	}
N:
	o = 0
	goto b
B:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ai = a2 - 48
	if 9 < uint32(ai) {
		b = f
		goto a
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if 9 < uint32(a3-48) {
		goto O
	}
	if a2 == 48 {
		b = f
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a4 = 48
	I = c1 - a4
	u = 10
	a5 = ai*u + a3 - a4
	c2 = base.B2i32(uint32(I) < uint32(u))
	if uint32(I) < uint32(u) {
		goto P
	}
	aj = a5
Q:
	if 255 < uint32(aj) {
		b = f
		goto a
	}
	if uint32(I) < uint32(u) {
		goto R
	}
	a6 = 2
S:
	a7 = aj
	a8 = a6
T:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a7)
	J = h + a8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c3 != 46 {
		b = f
		goto a
	}
	a9 = J + 1
	ba = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	ak = ba - 48
	if 9 < uint32(ak) {
		b = f
		goto a
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(J)+2)))
	if 9 < uint32(bb-48) {
		goto U
	}
	if ba == 48 {
		b = f
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(J)+3)))
	bc = 48
	K = c4 - bc
	v = 10
	bd = ak*v + bb - bc
	c5 = base.B2i32(uint32(K) < uint32(v))
	if uint32(K) < uint32(v) {
		goto V
	}
	al = bd
W:
	if 255 < uint32(al) {
		b = f
		goto a
	}
	if uint32(K) < uint32(v) {
		goto X
	}
	be = 2
Y:
	bf = al
	bg = be
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bf)
	L = bg + a9
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c6 != 46 {
		b = f
		goto a
	}
	bh = L + 1
	bi = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	am = bi - 48
	if 9 < uint32(am) {
		b = f
		goto a
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	if 9 < uint32(bj-48) {
		goto aa
	}
	if bi == 48 {
		b = f
		goto a
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	bk = 48
	N = c7 - bk
	w = 10
	bl = am*w + bj - bk
	c8 = base.B2i32(uint32(N) < uint32(w))
	if uint32(N) < uint32(w) {
		goto ab
	}
	an = bl
ac:
	if 255 < uint32(an) {
		b = f
		goto a
	}
	if uint32(N) < uint32(w) {
		goto ad
	}
	bm = 2
ae:
	bn = an
	bo = bm
af:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bn)
	O = bo + bh
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c9 != 46 {
		b = f
		goto a
	}
	bp = O + 1
	bq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	ao = bq - 48
	if 9 < uint32(ao) {
		b = f
		goto a
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if uint32(br-48) <= 9 {
		goto ag
	}
	bv = 1
	bw = ao
ah:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bw)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bv+bp))))
	o = base.B2i32(dc == 0)
	goto b
O:
	a7 = ai
	a8 = 1
	goto T
P:
	aj = I + a5*u
	goto Q
R:
	a6 = 3
	goto S
U:
	bf = ak
	bg = 1
	goto Z
V:
	al = K + bd*v
	goto W
X:
	be = 3
	goto Y
aa:
	bn = am
	bo = 1
	goto af
ab:
	an = N + bl*w
	goto ac
ad:
	bm = 3
	goto ae
ag:
	if bq == 48 {
		b = f
		goto a
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	bs = 48
	P = da - bs
	x = 10
	bt = ao*x + br - bs
	db = base.B2i32(uint32(P) < uint32(x))
	if uint32(P) < uint32(x) {
		goto ai
	}
	ap = bt
aj:
	if 255 < uint32(ap) {
		b = f
		goto a
	}
	if uint32(P) < uint32(x) {
		goto ak
	}
	bu = 2
al:
	bv = bu
	bw = ap
	goto ah
ai:
	ap = P + bt*x
	goto aj
ak:
	bu = 3
	goto al
I:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dd == 58 {
		by = l + 17
		goto J
	}
	o = 0
	goto b
am:
	g = 0
	ce = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	ay = ce - 48
	if 9 < uint32(ay) {
		b = g
		goto a
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32(cf-48) {
		goto an
	}
	if ce == 48 {
		b = g
		goto a
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	cg = 48
	S = do - cg
	z = 10
	ch = ay*z + cf - cg
	dp = base.B2i32(uint32(S) < uint32(z))
	if uint32(S) < uint32(z) {
		goto ao
	}
	az = ch
ap:
	if 255 < uint32(az) {
		b = g
		goto a
	}
	if uint32(S) < uint32(z) {
		goto aq
	}
	ci = 2
ar:
	cj = az
	ck = ci
as:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cj)
	T = r + ck
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dq != 46 {
		b = g
		goto a
	}
	cl = T + 1
	cm = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	aA = cm - 48
	if 9 < uint32(aA) {
		b = g
		goto a
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if 9 < uint32(cn-48) {
		goto at
	}
	if cm == 48 {
		b = g
		goto a
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	co = 48
	U = dr - co
	A = 10
	cp = aA*A + cn - co
	ds = base.B2i32(uint32(U) < uint32(A))
	if uint32(U) < uint32(A) {
		goto au
	}
	aB = cp
av:
	if 255 < uint32(aB) {
		b = g
		goto a
	}
	if uint32(U) < uint32(A) {
		goto aw
	}
	cq = 2
ax:
	cr = aB
	cs = cq
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(cr)
	V = cs + cl
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dt != 46 {
		b = g
		goto a
	}
	ct = V + 1
	cu = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	aC = cu - 48
	if 9 < uint32(aC) {
		b = g
		goto a
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(V)+2)))
	if 9 < uint32(cv-48) {
		goto az
	}
	if cu == 48 {
		b = g
		goto a
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(V)+3)))
	cw = 48
	W = du - cw
	B = 10
	cx = aC*B + cv - cw
	dv = base.B2i32(uint32(W) < uint32(B))
	if uint32(W) < uint32(B) {
		goto aA
	}
	aD = cx
aB:
	if 255 < uint32(aD) {
		b = g
		goto a
	}
	if uint32(W) < uint32(B) {
		goto aC
	}
	cy = 2
aD:
	cz = aD
	cA = cy
aE:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(cz)
	X = cA + ct
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dw != 46 {
		b = g
		goto a
	}
	cB = X + 1
	cC = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	aE = cC - 48
	if 9 < uint32(aE) {
		b = g
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(X)+2)))
	if uint32(cD-48) <= 9 {
		goto aF
	}
	cH = 1
	cI = aE
aG:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cI)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cB))))
	b = base.B2i32(dz == 0)
	goto a
k:
	i = i + 1
	k = cb
	n = cc
	aq = cd
	goto K
aH:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	cb = at + 1
	cc = n
	cd = dn
	goto k
h:
	if y < 0 {
		goto i
	}
	bX = 1
	ax = j + y<<(uint(bX)%32)
	bY = (q-y)<<(uint(bX)%32) + 2
	if bY != 0 {
		goto aI
	}
aJ:
	if 6 < q {
		goto i
	}
	bZ = 1
	b0 = 7 - q
	if b0 <= bZ {
		goto aK
	}
	b1 = b0
aL:
	b2 = b1 << 1
	if b2 == 0 {
		goto i
	}
	base.MemoryFill(m, ax, int32(0), b2)
i:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	e = 8
	df = b3<<(uint(e)%32) | int32(uint32(b3)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(df)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	dg = b4<<(uint(e)%32) | int32(uint32(b4)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(dg)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	dh = b5<<(uint(e)%32) | int32(uint32(b5)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dh)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	di = b6<<(uint(e)%32) | int32(uint32(b6)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(di)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	dj = b7<<(uint(e)%32) | int32(uint32(b7)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(dj)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	dk = b8<<(uint(e)%32) | int32(uint32(b8)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(dk)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+12)))
	dl = b9<<(uint(e)%32) | int32(uint32(b9)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(dl)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(j)+14)))
	dm = ca<<(uint(e)%32) | int32(uint32(ca)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(dm)
	if aw == 0 {
		goto am
	}
	o = 1
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(j|i&7<<1))) = uint16(Q)
	at = k + R
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au == 0 {
		goto aM
	}
	av = 0
	if i == 7 {
		b = av
		goto a
	}
	if au == 58 {
		goto aH
	}
	if base.B2i32(n < 0)&base.B2i32(uint32(i) <= 5)|base.B2i32(au != 46) != 0 {
		b = av
		goto a
	}
	bV = 1
	bW = i + bV
	de = 0
	*(*uint16)(unsafe.Add(a, uint32(j|bW&7<<(uint(bV)%32)))) = uint16(de)
	q = bW
	r = k
	y = n
	aw = av
	goto h
l:
	bK = 4
	bL = bJ + ar<<(uint(bK)%32)
	bM = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bN = bM - 48
	if 10 <= uint32(bN) {
		goto aN
	}
	bP = bN
aO:
	bQ = bL<<(uint(bK)%32) + bP
	bR = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	bS = bR - 48
	if 10 <= uint32(bS) {
		goto aP
	}
	bU = bS
aQ:
	Q = bQ<<4 + bU
	R = 4
	goto e
aR:
	bJ = bF - 87
	goto l
L:
	bA = base.I32_extend8_s(aq)
	bB = bA - 48
	if 10 <= uint32(bB) {
		goto aS
	}
	ar = bB
aT:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	bE = bD - 48
	if uint32(bE) < 10 {
		bJ = bE
		goto l
	}
	bF = bD | 32
	if uint32(bF-97) <= 5 {
		goto aR
	}
	Q = ar
	R = 1
	goto e
aS:
	bC = bA | 32
	if 5 < uint32(bC-97) {
		goto N
	}
	ar = bC - 87
	goto aT
M:
	q = i
	r = bH
	y = i
	aw = as
	goto h
aU:
	Q = bQ
	R = 3
	goto e
aV:
	Q = bL
	R = 2
	goto e
aN:
	bO = bM | 32
	if 5 < uint32(bO-97) {
		goto aV
	}
	bP = bO - 87
	goto aO
aP:
	bT = bR | 32
	if 5 < uint32(bT-97) {
		goto aU
	}
	bU = bT - 87
	goto aQ
aM:
	if base.B2i32(i == 7)|base.B2i32(0 <= n) != 0 {
		q = i
		r = k
		y = n
		aw = 1
		goto h
	}
	o = 0
	goto b
aI:
	base.MemoryCopy(m, ax-q<<1+14, ax, bY)
	goto aJ
aK:
	b1 = bZ
	goto aL
an:
	cj = ay
	ck = 1
	goto as
ao:
	az = S + ch*z
	goto ap
aq:
	ci = 3
	goto ar
at:
	cr = aA
	cs = 1
	goto ay
au:
	aB = U + cp*A
	goto av
aw:
	cq = 3
	goto ax
az:
	cz = aC
	cA = 1
	goto aE
aA:
	aD = W + cx*B
	goto aB
aC:
	cy = 3
	goto aD
aF:
	if cC == 48 {
		b = g
		goto a
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(X)+3)))
	cE = 48
	Y = dx - cE
	C = 10
	cF = aE*C + cD - cE
	dy = base.B2i32(uint32(Y) < uint32(C))
	if uint32(Y) < uint32(C) {
		goto aW
	}
	aF = cF
aX:
	if 255 < uint32(aF) {
		b = g
		goto a
	}
	if uint32(Y) < uint32(C) {
		goto aY
	}
	cG = 2
aZ:
	cH = cG
	cI = aF
	goto aG
aW:
	aF = Y + cF*C
	goto aX
aY:
	cG = 3
	goto aZ
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
E:
	s = 16
	goto F
G:
	base.MemoryCopy(m, cJ, d, s)
	goto H
}
func Fn2871(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, z, e, q, r, A, s, f, B, C, t, u, D, g, E, v int32
	var h, F, c, i, G, H, I, J, K, w, L, N, O, P, Q, x int32
	var R, d, j, S, T, U, V, W, y, X, Y, Z, aa, ab, ac, ad int32
	var k, l, n, o, ae int32
	_, _ = aa, ac
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, _consts[87]))
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn678(m, f, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto d
	}
	k = 4
	l = 9
	n = f
	o = t
e:
	m.StepsLeft = a - 1
	Fn661(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return
f:
	r = 1
	m.StepsLeft = a - 1
	Fn660(m, r, 2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		l = r
		n = p
		o = p
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	if q == 1 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch E - 2 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	v = l0 - -64
	m.StepsLeft = a - 1
	h = Fn682(m, v, 2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch h {
	case 0:
		goto c
	default:
	case 2:
		k = h
		l = 9
		n = v
		o = h
		goto e
	}
h:
	m.StepsLeft = a - 1
	P = Fn1295(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = 1
	d = e + 12
	j = 17
	m.StepsLeft = a - 1
	S = Fn320(m, 8405203, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	m.StepsLeft = a - 1
	T = Fn320(m, 8406771, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = T
	m.StepsLeft = a - 1
	U = Fn320(m, 8462624, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = U
	m.StepsLeft = a - 1
	V = Fn320(m, 8496581, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = V
	m.StepsLeft = a - 1
	W = Fn320(m, 8471040, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = W
	m.StepsLeft = a - 1
	y = Fn4376(m, 8492971)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn641(m, g, d, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = s
	m.StepsLeft = a - 1
	aa = Fn1294(m, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1293(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	g = C
	goto d
c:
	*(*int32)(unsafe.Add(b, _consts[87])) = 1
	c = e + 12
	i = 17
	m.StepsLeft = a - 1
	G = Fn320(m, 8405203, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	m.StepsLeft = a - 1
	H = Fn320(m, 8406771, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	m.StepsLeft = a - 1
	I = Fn320(m, 8462624, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	J = Fn320(m, 8496581, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = J
	m.StepsLeft = a - 1
	K = Fn320(m, 8471040, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	m.StepsLeft = a - 1
	w = Fn4376(m, 8492971)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn641(m, g, c, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = s
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
i:
	x = 0
	m.StepsLeft = a - 1
	Fn4371(m, x, 8440259, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, x, i, y, f, z, A, j, k, B, l, n, o, p, C int32
	var q, D, r, E, s, F, t, c, u, d, G, H, I, J, e, K int32
	var v, L, w int32
	g = 0
	h = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != h {
		goto d
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn678(m, f, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		q = k
		goto b
	}
	l = 9
	n = f
	o = j
	p = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	r = Fn4404(m, D, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+20))
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	if s != 0 {
		goto h
	}
	t = F
i:
	c = t
j:
	if c == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		w = c
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if u&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	e = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(L)
	m.StepsLeft = b
	return
d:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		l = h
		n = g
		o = g
		p = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	q = A
	goto b
g:
	c = 0
	goto j
h:
	t = s
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[64])))
	w = I
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	m.StepsLeft = b
	return
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
o:
	base.MemoryCopy(m, v, c+16, d)
	goto p
}
func Fn2882(m *base.Module, l0 int32, l1 int32) {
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
		e = 8563307
		goto c
	default:
	}
	j = 1
	k = l0 + 48
	m.StepsLeft = b - 1
	l = Fn682(m, k, j)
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
	Fn661(m, o, q, 0, p, n)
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
	f = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	m.StepsLeft = b - 1
	c = Fn4852(m)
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
	G = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	B = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	m.StepsLeft = b - 1
	Fn317(m, c, e)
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
	Fn4827(m, c)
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
	r = 8564815
k:
	e = r
	goto c
g:
	e = 8564815
	goto c
f:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	d = y
	goto b
d:
	h = 1
	i = 0
	m.StepsLeft = b - 1
	Fn660(m, i, h)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	d = u
	goto b
j:
	r = 8563307
	goto k
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn6356(m, l1, l2, K)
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	k = Fn6236(m, o, d+8, 1, d+4)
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
	x = *(*int32)(unsafe.Add(a, _consts[67]))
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
	l = Fn6236(m, y, e+8, 1, e+4)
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
	*(*int32)(unsafe.Add(a, _consts[67])) = p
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
	*(*int32)(unsafe.Add(a, _consts[67])) = q
	r = -1
	goto k
o:
	q = 8
	goto p
l:
	g = *(*int32)(unsafe.Add(a, _consts[67]))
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
	C = Fn808(m, g, c+16, 256)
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
	Fn2961(m, l0, s, 8, s, 3, 8431324, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn2898(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, p, e, g, B, f, C, D, E, F, G, k, l, n, q, ac int32
	var o, ad, H, ae, r, s, i, I, af, h, t, ag, J, c, K, ah int32
	var u, v, ai, aj, ak, L, N, O, al, P, Q, am, an, j, R, S int32
	var T, U, ao, w, x, V, W, X, ap, y, Y, aq, ar, z, as, Z int32
	var A, at, au, av, d int32
	var aa int64
	_, _, _ = aj, al, aq
	ab = m.G0
	p = ab - 16
	m.G0 = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = -1
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = g
	case 3, 5:
		goto h
	case 4:
		goto i
	}
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as != 0 {
		d = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z == -1 {
		d = g
		goto a
	}
	A = 0
	if l2 == A {
		d = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	av = au & 254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at&2 | 1
	d = A
	goto a
g:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ap
k:
	if y == -1 {
		d = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != 0 {
		goto l
	}
m:
	z = 0
	if l2 == z {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	d = z
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if S != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ao
o:
	if w == -1 {
		d = g
		goto a
	}
	x = 0
	if l2 == x {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	d = x
	goto a
f:
	if l2 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		goto p
	}
	R = B
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	goto c
p:
	f = p + 11
	C = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	E = D - 97
	if base.B2i32(22 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&4325377 == C) != 0 {
		goto r
	}
	F = D
s:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	G = 0
	k = G
	l = G
	n = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 3 {
		goto u
	}
v:
	if l != 0 {
		goto w
	}
	o = 1
x:
	if n != 0 {
		goto y
	}
	H = o
z:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(ae)
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = 0
	af = m.G0
	h = af - 32
	m.G0 = h
	t = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	ag = Fn6379(m, 8519534, t, 4)
	a = m.M
	b = m.StepsLeft
	if ag == I {
		goto A
	}
	J = 0
	m.StepsLeft = b - 1
	c = Fn6404(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == J {
		j = J
		goto d
	}
	K = 0
	base.MemoryFill(m, c, K, int32(112))
	m.StepsLeft = b - 1
	ah = Fn6384(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if ah == K {
		goto B
	}
	v = I
C:
	m.StepsLeft = b - 1
	ai = Fn6384(m, f, 101)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto D
	}
	L = t
E:
	if L&255 == 97 {
		goto F
	}
	Q = v
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if Q&8 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn6249(m, i)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3874
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3875
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3876
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3877
	m.StepsLeft = b - 1
	an = Fn6360(m, c)
	a = m.M
	b = m.StepsLeft
	j = an
d:
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		d = g
		goto a
	}
	R = j
	goto q
r:
	F = 119
	goto s
b:
	k = k + 1
	l = r
	n = s
	goto t
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+67)))))
	if q != 43 {
		goto H
	}
	r = l
	s = 1
	goto b
I:
	if q != 0 {
		r = l
		s = n
		goto b
	}
	goto v
H:
	if q != 98 {
		goto I
	}
	r = 1
	s = n
	goto b
w:
	ac = 98
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ac)
	o = 2
	goto x
y:
	ad = 43
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(ad)
	H = o + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	j = 0
	goto d
B:
	if t == 114 {
		goto J
	}
	u = 4
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	goto C
J:
	u = 8
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	m.StepsLeft = b - 1
	aj = Fn6219(m, i, 2, h+16)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = ak
	goto E
F:
	N = 0
	m.StepsLeft = b - 1
	O = Fn6219(m, i, 3, N)
	a = m.M
	b = m.StepsLeft
	if O&1 == N {
		goto L
	}
M:
	P = v | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	goto G
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = O | 1
	m.StepsLeft = b - 1
	al = Fn6219(m, i, 4, h)
	a = m.M
	b = m.StepsLeft
	goto M
n:
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if T < 0 {
		goto N
	}
	U = T
O:
	w = U
	goto o
N:
	*(*int32)(unsafe.Add(a, _consts[67])) = 8
	U = -1
	goto O
j:
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W < 0 {
		goto P
	}
	X = W
Q:
	y = X
	goto k
P:
	*(*int32)(unsafe.Add(a, _consts[67])) = 8
	X = -1
	goto Q
l:
	m.StepsLeft = b - 1
	aq = Fn6346(m, Y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto m
	}
	m.StepsLeft = b
	return 0
}
func Fn2952(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4406(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	q = Fn707(m, c, p)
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
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	if e != 0 {
		goto f
	}
	h = 8518178
g:
	m.StepsLeft = b - 1
	f = Fn267(m, t, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c + 16
	m.StepsLeft = b - 1
	Fn769(m, w, x, 8492997, 4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn774(m, A, B, 8491580, 7, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[93]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	k = 8593637
i:
	m.StepsLeft = b - 1
	Fn775(m, E, F, 8487651, 11, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[93]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn773(m, H, I, 8389924, 8, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[93]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	m.StepsLeft = b - 1
	Fn772(m, L, N, 8470413, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn4452(m, Q, c)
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
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[95])))
	e = s
	goto e
f:
	h = e
	goto g
h:
	k = j
	goto i
}
func Fn2980(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, h, i, x, y, e, z, A, B, C, j, k, l int32
	var n, o, p, q, D, c, E, r, F, s, d, t, G, H, I, J int32
	var K, L, N, O, P, Q, u, R, S int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto e
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 0 {
		goto h
	}
	k = 9
i:
	if j != 0 {
		goto j
	}
	l = 14
k:
	n = l
	o = k
	p = i
	q = 1
l:
	m.StepsLeft = b - 1
	Fn661(m, o, q, 0, n, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if E&128 != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if s == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn79(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	m.StepsLeft = b - 1
	Fn2954(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn77(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	S = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
e:
	g = 1
	m.StepsLeft = b - 1
	Fn660(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = 0
		n = h
		o = f
		p = 0
		q = h
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	k = 1
	goto i
j:
	l = 0
	goto k
m:
	r = 0
	m.StepsLeft = b - 1
	Fn6150(m, r, 2, 8507068, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn79(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = u
	m.StepsLeft = b - 1
	Fn2954(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2984(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, d, p, e, B, q, f, C, g, D, E, r, s, F, t int32
	var h, G, u, v, w, x, i, j, k, l, H, I, J, K, n, L int32
	var N, y, o, O, P, z, Q, R, S, T int32
	c = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	p = 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e) <= uint32(p) {
		goto e
	}
	q = l0 + 48
	f = 9
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C != f {
		goto f
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if D == 6 {
		goto g
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn678(m, g, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		t = s
		goto c
	}
	v = r
	w = f
	x = 4
h:
	i = v
	j = g
	k = w
	l = x
d:
	m.StepsLeft = a - 1
	Fn661(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
i:
	I = *(*int32)(unsafe.Add(b, uint32(q)))
	J = *(*int32)(unsafe.Add(b, _consts[71]))
	K = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	n = Fn82(m, I, 8488753, J, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	o = Fn3038(m, n, y, y, d+12)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2956(m, n)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	if h != 0 {
		goto k
	}
	z = 0
l:
	m.StepsLeft = a - 1
	Q = Fn1519(m, o, t+16, h, z, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, o)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if Q != -3 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6507(m, 8572085)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn660(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		i = 0
		j = c
		k = 1
		l = c
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	i = p
	j = q
	k = f
	l = 14
	goto d
c:
	h = e - 2
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if G&8 == 0 {
		goto i
	}
	if h != 0 {
		goto m
	}
	u = 2
n:
	v = u
	w = 10
	x = c
	goto h
g:
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	t = E
	goto c
m:
	u = e
	goto n
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
k:
	z = l0 + 80
	goto l
}
func Fn2991(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, x, y, Y, g, Z, z, A, aa, B, c, C, ab, h, ac, i int32
	var ad, j, ae, k, af, t, d, D, E, F, G, u, H, I, J, v int32
	var K, L, ag, e, N, O, P, Q, R, l, n, o, p, ah, ai, aj int32
	var ak, S, T, al, q, am, f, U, w, an, V, W, ao, ap, r, X int32
	var aq int32
	s = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto i
	}
	g = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Z != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	if B != 0 {
		c = B
		goto g
	}
	O = 0
k:
	if x == 1 {
		goto h
	}
	P = l0 - -64
	Q = 9
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if R == Q {
		goto l
	}
	if R == 1 {
		goto h
	}
	l = Q
	n = P
	o = 2
	p = 15
d:
	m.StepsLeft = a - 1
	Fn661(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
	U = O + 16
	m.StepsLeft = a - 1
	w = Fn3058(m, U, f, f)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if w == 0 {
		r = f
		goto f
	}
	V = *(*int32)(unsafe.Add(b, uint32(w)))
	if V == 0 {
		r = f
		goto f
	}
	W = *(*int32)(unsafe.Add(b, uint32(V)+36))
	if W == 0 {
		r = f
		goto f
	}
	m.StepsLeft = a - 1
	ao = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, U, 8, q)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	r = ao
f:
	if r != 0 {
		goto m
	}
	X = 2
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = X
	m.StepsLeft = a - 1
	Fn2954(m, q)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	S = *(*int32)(unsafe.Add(b, _consts[98]))
	if S != 0 {
		q = S
		goto e
	}
	m.StepsLeft = a - 1
	T = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = T
	q = T
	goto e
l:
	ai = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	aj = Fn84(m, P, 8398808, ai)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = aj
	goto e
i:
	y = 1
	m.StepsLeft = a - 1
	Fn660(m, y, 2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		l = y
		n = s
		o = s
		p = s
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	C = 16
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + C
	if h&3 == 0 {
		d = h
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ac == 0 {
		goto o
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 0 {
		e = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae == 0 {
		e = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if af == 0 {
		e = k
		goto c
	}
	t = c + 20
	if t&3 != 0 {
		e = t
		goto c
	}
	d = t
b:
	D = d - 5
	E = d - 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	u = E + F
	H = *(*int32)(unsafe.Add(b, uint32(u)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = u
		goto p
	}
	J = G
	v = u
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ag != 0 {
		J = L
		v = v + K
		goto q
	}
	e = L
c:
	N = e - h
r:
	if ab == N {
		O = c
		goto k
	}
	l = 9
	n = g
	o = 1
	p = C
	goto d
j:
	z = 1
	m.StepsLeft = a - 1
	A = Fn678(m, g, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto g
	}
	l = 9
	n = g
	o = z
	p = 16
	goto d
o:
	N = 0
	goto r
m:
	X = 3
	goto n
}
func Fn3004(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, k, z, l, n, A, B, d, C, D, E, F, o, p int32
	var q, r, e, s, G, t, u, H, I, f, g, h, i, J, K, v int32
	var L, N, O, j, P, Q, R, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	n = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p != 0 {
		goto i
	}
	q = 9
j:
	if p != 0 {
		goto k
	}
	r = 14
l:
	f = o
	g = q
	h = n
	i = r
c:
	m.StepsLeft = b - 1
	Fn661(m, g, f, 0, i, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if v <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn3030(m, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2956(m, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R&64 != 0 {
		goto o
	}
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = K
	goto d
f:
	k = 2
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn685(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	f = u
	g = 9
	h = e
	i = 0
	goto c
g:
	B = *(*int32)(unsafe.Add(a, _consts[71]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	v = t
	goto d
m:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 6
	goto p
}
func Fn3026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, c, h, u, f, S, v, w, x, y, z, g, l, A, n int32
	var o, p, B, q, i, T, C, U, V, D, W, E, X, d, Y, Z int32
	var aa, ab, F, G, r, H, j, I, J, ac, ad, e, K, L, s, N int32
	var k, O, P, ae, af, ag int32
	var Q int64
	t = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	if l1 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y | z
	l = c + 16
	n = l0 + 24
	p = c + 8
	q = t
	g = l
	A = n
	o = p
	B = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		E = B
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == T {
		goto k
	}
	C = 0
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	D = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, i, g, o, C, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if D != 2 {
		E = D
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	l = o
	n = i + 24
	p = g
	q = 2
	g = l
	A = n
	o = p
	B = q
	goto j
h:
	h = c + 16
	u = 0
	m.StepsLeft = b - 1
	f = Fn1340(m, l0, l1, l2, u, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f != v {
		goto m
	}
n:
	goto i
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto o
	}
	x = h
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	goto n
o:
	x = w
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X&-4097 | y&z
	switch E {
	case 0:
		goto r
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return ag
c:
	goto q
k:
	C = c + 28
	goto l
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N == 0 {
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	k = s
f:
	if k == 0 {
		goto t
	}
	P = k
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto b
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	aa = Fn3034(m, l0, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		j = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	j = r
g:
	if j == 0 {
		goto z
	}
	J = j
A:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto x
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	j = G
	goto g
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto B
	}
	J = I
	goto A
s:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	k = L
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto v
	}
	P = O
	goto u
}
func Fn3047(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, h, d, B, C, r, D, E, F, G, c, s, H, I, J, K int32
	var l, L, n, e, N, t, u, v, o, O, w, x, i, j, p, q int32
	var P, Q, R, S, f, g, T, U, V, W, y, z, A int32
	_, _, _ = P, R, V
	k = 0
	h = m.G0
	d = h + -8192
	m.G0 = d
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if C != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	D = Fn3032(m, l0, 9, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	G = m.G0
	c = G - 16
	m.G0 = c
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	H = Fn3032(m, l0, 9, 1, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	l = k
f:
	m.G0 = c + 16
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[100])))
	n = L
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, _consts[101]))
	if N != 0 {
		p = n
		q = e
		goto c
	}
	t = 2147483647
	u = n - e
	if uint32(t) <= uint32(u) {
		goto h
	}
	v = u
i:
	m.StepsLeft = a - 1
	o = Fn1284(m, e+l, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	if w < o {
		goto j
	}
	x = w
k:
	i = e + x
	j = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[100])))
	if o <= 0 {
		p = j
		q = i
		goto c
	}
	if uint32(i) < uint32(j) {
		n = j
		e = i
		goto g
	}
	p = j
	q = i
c:
	m.StepsLeft = a - 1
	P = Fn3042(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn3032(m, l0, 9, 2, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = q
l:
	m.G0 = d - -8192
	m.StepsLeft = a
	return A
b:
	f = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn3029(m, l0, d, 8192)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, _consts[101]))
	if U != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn1284(m, d, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		f = g + f
		goto m
	}
a:
	m.StepsLeft = a
	return 0
e:
	if d != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = K
	goto f
n:
	J = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[100]))) = J
	goto o
h:
	v = t
	goto i
j:
	x = o
	goto k
p:
	if f != 0 {
		goto q
	}
	y = g
r:
	if g < 0 {
		goto s
	}
	z = f
t:
	A = z
	goto l
d:
	goto p
q:
	y = f
	goto r
s:
	z = y
	goto t
}
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, t, f, u, j, k, v, w, x, y, z, A, B, l int32
	var n, C, D, E, g, h, F, G, H, I, o, J, K, L, i, N int32
	var O, p, q, P, Q, r, R, e int32
	d = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if l0 == d {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn242(m, l0, 8506338, 10, 0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u == 0 {
		e = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	w = Fn244(m, c+16, v, f, l1, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto c
	}
	r = -1
d:
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = r
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	l = 0
	m.StepsLeft = b - 1
	n = Fn777(m, y, z, B, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if D == 6 {
		goto e
	}
	g = j
f:
	h = 0
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+340))
	m.StepsLeft = b - 1
	o = Fn777(m, F, G, I, h, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if K == 6 {
		goto g
	}
	i = j
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if O != 0 {
		goto i
	}
	p = 8593637
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if N != 0 {
		goto k
	}
	q = 8593637
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	P = Fn4348(m, 0, 8525508, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	r = h
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	g = E
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	i = L
	goto h
i:
	p = 8580915
	goto j
k:
	q = 8579522
	goto l
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn3173(m, u, c, l3)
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
	Fn4546(m, C)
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
	Fn4530(m, f)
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
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3238(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn4593(m, l0+H, i, s)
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
	d = Fn4873(m, k&-8+24)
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
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 11295328
	goto d
}
func Fn3242(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn4593(m, l0+H, s, i)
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
	d = Fn4873(m, k&-8+24)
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 11295328
	goto d
}
func Fn3280(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4607(m, h, j)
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
	Fn4546(m, C)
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
	Fn4546(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3282(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 11295328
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
	y = Fn4607(m, d, l)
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
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, t, u, d, j, g, k, v, w, e, l, x, y, z int32
	var c, A, B, n, C, o, p, D, q, E, r, s, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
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
	d = 11295328
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11295328
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != x {
		c = 0
		goto d
	}
	if uint32(l) < 4 {
		c = 1
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn4607(m, d, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
d:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if D != 1 {
		r = p
		goto e
	}
	s = p
k:
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	if i != 10 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	d = t + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	if k != 10 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v + 8
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return r
l:
	if c == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if E == 1 {
		s = q
		goto k
	}
	r = q
	goto e
i:
	if n == 34 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3286(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4607(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = z
	c = x ^ 1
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
	Fn4546(m, C)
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
	Fn4546(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, u)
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
	c = 1
	goto b
g:
	e = d
	c = 0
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3288(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 11295328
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
	y = Fn4607(m, d, l)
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
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, t, u, d, j, g, k, v, w, e, l, x, y, z int32
	var c, A, B, n, C, o, p, D, q, E, r, s, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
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
	d = 11295328
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11295328
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != x {
		c = 1
		goto d
	}
	if uint32(l) < 4 {
		c = 0
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn4607(m, d, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y ^ 1
d:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if D != 1 {
		r = p
		goto e
	}
	s = p
k:
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	if i != 10 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	d = t + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	if k != 10 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v + 8
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return r
l:
	if c == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if E == 1 {
		s = q
		goto k
	}
	r = q
	goto e
i:
	if n == 34 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4601(m, c, d)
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
	Fn4546(m, y)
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
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, p)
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11295328
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11295328
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if e != 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	if e != 0 {
		goto o
	}
	k = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 2
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, d, v, w, x, y, z, A, B, C, e, f, D, E, g int32
	var F, p, h, i, j, q, r, s, k, t, l, G, H, I, J, K int32
	var L int32
	var N, O, P, Q, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 4 {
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
	I = Fn3291(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	m.StepsLeft = b
	return I
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_eq(n, o) != 0 {
		goto a
	}
	goto b
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if D <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != F {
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch w - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = N
	o = base.F64_convert_i32_s(z)
	goto d
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != y {
		goto b
	}
	goto a
n:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(B)
	o = Q
	goto d
o:
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	n = O
	o = P
	goto d
q:
	m.StepsLeft = b - 1
	G = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G != 0 {
		goto a
	}
	goto b
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if E < 58 {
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
func Fn3299(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn3291(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3194(m, l0, u)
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
	K = Fn4630(m, e, f)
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
func Fn3300(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn3291(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3194(m, l0, u)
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
	I = Fn4630(m, e, f)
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
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3291(m, l0, l1, d, c)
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
	H = Fn4630(m, e, f)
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
func Fn3305(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3291(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, u)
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
	L = Fn4630(m, e, f)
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
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn3291(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, u)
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
	J = Fn4630(m, e, f)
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
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4601(m, c, d)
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
	Fn4546(m, y)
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
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, p)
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11295328
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11295328
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if e == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	if e != 0 {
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
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, d, v, w, x, y, z, A, B, C, e, f, D, E, g int32
	var F, p, h, i, j, q, r, s, k, t, l, G, H, I, J, K int32
	var L int32
	var N, O, P, Q, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 4 {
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
	I = Fn3308(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	m.StepsLeft = b
	return I
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_ne(n, o) != 0 {
		goto a
	}
	goto b
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if D <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != F {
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch w - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = N
	o = base.F64_convert_i32_s(z)
	goto d
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == y {
		goto b
	}
	goto a
n:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(B)
	o = Q
	goto d
o:
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	n = O
	o = P
	goto d
q:
	m.StepsLeft = b - 1
	G = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G == 0 {
		goto a
	}
	goto b
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if E < 58 {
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
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn3308(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3194(m, l0, u)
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
	K = Fn4630(m, e, f)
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
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn3308(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3194(m, l0, u)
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
	I = Fn4630(m, e, f)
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
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3308(m, l0, l1, d, c)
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
	H = Fn4630(m, e, f)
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
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3308(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, u)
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
	L = Fn4630(m, e, f)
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
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn3308(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, u)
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
	J = Fn4630(m, e, f)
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
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4601(m, c, d)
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
	Fn4546(m, y)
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
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, p)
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11295328
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11295328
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4601(m, c, d)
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
	Fn4546(m, y)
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
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, p)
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11295328
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11295328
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3355(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4530(m, e)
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
	j = Fn3174(m, d, g, 2, int32(uint32(C)>>31), c+12)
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
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	f = 11295328
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, f)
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
	Fn4827(m, c)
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
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3421(m, g, l, l1, l0)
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
	Fn4546(m, N)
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
	Fn4546(m, S)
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[105])))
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
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = Fn3167(m, l0, f, d, l2)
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
	aj = Fn6380(m, p+16, c+16, K)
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
	ak = Fn3156(m, l0, c)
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
	ae = Fn4386(m, c)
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
	au = Fn3154(m, l0, C)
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
func Fn3441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, o, p, q, g, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, e, h, G, f, H, I, J int32
	var K, i, L, N, O int32
	_ = C
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	d = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[105])))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, d, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = l5 + F
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h&65280 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
c:
	if c+16 == d {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = K - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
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
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+v)+8)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn4254(m, l1, l2)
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
	Fn4620(m, d)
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
	Fn4253(m, f, 0, l2, l3)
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
	Fn4255(m, l1, d, 0, l2, l3)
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
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3194(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	v = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3194(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	v = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn3526(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4851(m)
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
	Fn4365(m, 8, 8494786, j)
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
	Fn4869(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, o, h, w, x, y, i, e, j, k, p, z, A, B int32
	var d, C, q, r, f, l, n, D, c, s, E, F, G, t, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g+v<<2))) = h
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if w != 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = y + 1
	e = 0
	j = g
	k = 512
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	r = l0 + B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k | 22
	f = d + 16
	l = q
	n = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l) <= uint32(D) {
		goto h
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	m.StepsLeft = b
	return l1 + 28
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto d
f:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = i - 1
	e = z + e
	j = j + 4
	k = k & A & 512
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	t = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	f = E + f
	l = l + 1
	n = n + 4
	goto g
i:
	base.MemoryCopy(m, f, c+16, s)
	goto j
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, j, s, e, t, u, v, k, d, w, x, g, y, z, l int32
	var n, A, h, o, B, f, C, p, D, E, q, i int32
	var F, G int64
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + r
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = j + s
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(u)>>(uint(v<<1+6)%32))&3 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto f
	}
	if g&65280 == 0 {
		f = b
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	h = b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	f = h
a:
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	i = l1
b:
	m.StepsLeft = c
	return i + 28
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	i = l1
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	q = E
	goto c
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 10 {
		goto i
	}
	if k == 0 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	d = Fn4851(m)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	q = d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto k
d:
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	Fn3165(m, l0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if A == 0 {
		f = n
		goto a
	}
	h = n
	goto h
}
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, y, f, z, A, g, B, j, C, k, D, E int32
	var F, G, h, l, n, H, c, o, p, I, J, d, K, L, q, N int32
	var i, O, r, P, s, Q, R, t int32
	var S int64
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	f = Fn3190(m, l0+4, w, e+12, x+y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if l == 12 {
		goto e
	}
	c = h
	o = l
f:
	if o&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	q = d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	t = l1 + 28
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
	goto i
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = H
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	q = J
	goto h
}
func Fn3584(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[106]))
	z = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = z + y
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
	C = *(*int32)(unsafe.Add(a, _consts[108]))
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
	ae = Fn6380(m, i+16, e+16, H)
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
	K = *(*int32)(unsafe.Add(a, _consts[108]))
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
	ai = Fn6380(m, k+16, f+16, P)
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
	aj = Fn3554(m, l0, l1)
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
	Fn3183(m, g)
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
	am = *(*int32)(unsafe.Add(a, _consts[10]))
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
	av = Fn3126(m, y)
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
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, d, j, k, y, e, l, n, z, o, f, A, B, g, C int32
	var c, p, q, D, E, F, G, H, r, I, J, h, K, s, L, t int32
	var N, O, P, i, Q, u, R, v, S, T, U int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 12 {
		goto f
	}
	e = d
	l = j
g:
	switch l&255 - 8 {
	case 0:
		o = e
		goto c
	default:
	case 2:
		goto h
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 28
c:
	f = l0 + w
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	c = g
	p = g
j:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, q, p, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if z != 8 {
		goto a
	}
	o = n + 8
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	e = k
	l = y
	goto g
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	p = B
	goto j
b:
	m.StepsLeft = b
	return 0
}
func Fn3894(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3160(m, f, j)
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
	e = Fn4851(m)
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
	Fn4546(m, H)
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
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 11295328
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
	Fn3160(m, f, l)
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
	e = Fn4851(m)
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
func Fn3899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, f, F, G, g, p, H, c, h, q, I, r, i, s, d int32
	var e, J, t, K, L, u, j, v, k, l, w, N, O, n, P, Q int32
	var R, S, x, y, z, T, U, A, B, V, C, W, X, Y, o int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if f != 0 {
		goto h
	}
i:
	g = -1
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(q|I)<<2)))
	if r == g {
		goto b
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto c
	}
	d = i
	e = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(J != q) != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn6380(m, e+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = d
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto b
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		d = j
		e = v
		goto j
	}
	k = j
c:
	l = k
k:
	if l == 0 {
		n = g
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		n = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = w
	n = 0
e:
	if n == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, _consts[109]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(P+Q))) = S<<(uint(x)%32) | x
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 34 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
a:
	m.StepsLeft = b
	return o
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 3
	o = l1 + 28
	goto a
g:
	m.StepsLeft = b - 1
	W = Fn3194(m, l0, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto o
	}
	m.StepsLeft = b
	return W
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if V != 1 {
		o = B
		goto a
	}
	C = B
	goto g
h:
	if f&1 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == int32(uint32(f)>>1) {
		goto l
	}
	goto i
b:
	l = 0
	goto k
m:
	if y != 18 {
		U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if T == 1 {
		C = z
		goto g
	}
	o = z
	goto a
p:
	if A != 18 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return 0
}
func Fn3929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, d, k, l, w, c, n, o, x, p, e, q, y, z, f int32
	var A, B, g, C, D, E, F, h, G, r, s, H, I, J, K, i int32
	var L, t, N, u, O, P, Q int32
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
	Fn3389(m, c, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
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
	Fn3930(m, e, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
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
	Fn3503(m, g, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 1
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if G&33554431 != 0 {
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
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, c, e, t, f, u, v, g, w, x, y, h, d, z, A int32
	var i, B, C, D, E, j, F, n, o, G, H, I, J, p, K, L int32
	var k, N, q, O, r, P, Q, R int32
	l = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if N == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return R + 28
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3930(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	h = v
	d = l
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 15 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = b - 1
	Fn3503(m, i, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 1
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if F&33554431 != 0 {
		goto k
	}
	n = 0
l:
	o = n
	goto j
k:
	n = j
	goto l
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4567(m, e)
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
	Fn3171(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
		e = 11295328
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
	Fn3930(m, f, h, c, l1, l0)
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
	Fn4827(m, d)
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
	Fn3503(m, i, r, l1, l0)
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
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, c, e, t, f, u, v, g, w, x, h, d, y, z, i int32
	var A, B, C, j, D, n, o, E, F, G, H, p, I, J, k, K int32
	var q, L, r, N, O, P int32
	l = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return P + 28
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	m.StepsLeft = b - 1
	i = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3940(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	if d == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	h = v
	d = l
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B == 15 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = b - 1
	Fn3505(m, i, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 1
	goto e
i:
	D = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if D&33554431 != 0 {
		goto k
	}
	n = 0
l:
	o = n
	goto j
k:
	n = j
	goto l
}
func Fn3945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, c, l, n, o, u, v, e, p, f, w, g, x, y, h int32
	var d, z, A, i, B, C, D, j, E, q, r, F, G, H, I, s int32
	var J, K int32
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
	g = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return K + 28
e:
	m.StepsLeft = b - 1
	Fn3171(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
		e = 11295328
		p = v
		goto f
	}
a:
	m.StepsLeft = b
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3940(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	s = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = w
	d = 0
	goto c
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 15 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto j
	}
	r = 0
k:
	m.StepsLeft = b - 1
	Fn3505(m, i, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 1
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if E&33554431 != 0 {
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
func Fn3952(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4546(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if ab != 1 {
		D = B
		goto e
	}
	E = B
o:
	m.StepsLeft = b - 1
	ad = Fn3194(m, l0, E)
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
	h = Fn3111(m, J, K, 128)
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn3955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, l, D, E, n, o, F, G, i, H, I, J, c, K, f int32
	var L, p, q, j, k, r, s, N, O, t, g, u, h, v, P, Q int32
	var d, R, S, w, T, x, y, U, z, V, A, B, W, X int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch l - 8 {
	case 0:
		goto g
	case 1:
		goto a
	case 2:
		goto h
	default:
	}
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	d = 0
d:
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if R != 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if U != 1 {
		A = y
		goto e
	}
	B = y
l:
	m.StepsLeft = b - 1
	W = Fn3194(m, l0, B)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return W
h:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	e = P + 8
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if n == 0 {
		goto m
	}
	c = n
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if c == f {
		d = 1
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto o
	}
	t = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto p
	}
	h = u
c:
	v = h
q:
	d = v
	goto d
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	i = Fn3111(m, F, G, 128)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(I+J))) = i
	c = i
	goto n
b:
	m.StepsLeft = b
	return 0
o:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto r
	}
	q = p + 1
	j = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		q = k
		j = j + 4
		goto s
	}
	h = s
	goto c
r:
	v = 0
	goto q
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S
e:
	m.StepsLeft = b
	return A
t:
	if d == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if V == 1 {
		B = z
		goto l
	}
	A = z
	goto e
j:
	if w == 34 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	x = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = x
	m.StepsLeft = b
	return l1 + 28
v:
	x = 3
	goto w
k:
	m.StepsLeft = b
	return l1 + 56
u:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, l, d, c, i, n, u, o, j, v, p, w, e, x, y int32
	var q, k, z, A, r, B, C, D, f, E, F, G, H, I, J, g int32
	var K, L, s, N, O int32
	_ = N
	h = 0
	t = m.G0
	l = 16
	d = t - l
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n == 8 {
		goto d
	}
	o = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = v + c
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w != j {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	q = l0 + x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = e
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	o = u + 16
	goto e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+128))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(z+A<<2)))
	if n != 8 {
		f = h
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if B&16 != 0 {
		f = h
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if C&16 != 0 {
		f = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	f = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn191(m, l0+E, r, F, j, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if c == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(H+c+4)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = L + c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	m.StepsLeft = b - 1
	N = Fn408(m, 11296732, d+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, v, w, e, j, x, f, y, c, k, l, z, n, A int32
	var B, C, D, E, F, o, G, d, H, I, p, J, q, r, K, s int32
	var L, t, u, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 0 {
		goto d
	}
	e = h
	j = i
e:
	if j&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto g
	}
	c = f
	k = f
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = z & 1
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, k, n, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if H != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if d == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn3194(m, l0, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b - 1
	Fn3171(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
		e = 11295328
		j = w
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = x
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
c:
	m.StepsLeft = b
	return t
m:
	if d != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if L == 1 {
		u = s
		goto l
	}
	t = s
	goto c
j:
	if p == 34 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto o
	}
	q = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 2
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4547(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+72)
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
	Fn4546(m, D)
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
	o = Fn4002(m, l0, l1)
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
	Fn4365(m, 8, 8494935, 0)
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
func Fn4009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, t, u, v, w, x, y, h, z, i, j, k, A int32
	var B, e, l, C, d, f, D, g, E, F, n, o, G, H, I, p int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if q&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+72)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if w&16 != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k == 0 {
		goto f
	}
	e = j
	l = k
g:
	if l == 10 {
		goto h
	}
	d = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 != 0 {
		goto j
	}
	n = g
k:
	if n&255 != 4 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if o <= G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	r = Fn4002(m, l0, l1)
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
d:
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8494935, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	e = 11295328
	l = B
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	d = C + 8
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	n = F
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	goto m
}
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4091(m, d, g, l0)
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
	Fn4546(m, C)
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
	Fn4546(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, r)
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
	w = Fn4090(m, v, g, l0)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
func Fn4236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, g, x, y, c, d, z, A, B, l, C, n, D, o, p int32
	var h, E, F, j, e, q, r, s, G, k, t, H, i, I, u, J int32
	var K, L, N, O, P, v int32
	var Q int64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x == 7 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3661(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = P
h:
	m.StepsLeft = b
	return v + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3155(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3657(m, g, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y != 4 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = n + (D|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto l
	}
	h = p + n
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == E {
		goto m
	}
n:
	o = h + 12
	goto k
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q&65280 == 0 {
		i = e
		goto e
	}
	if q&255 == 10 {
		goto o
	}
	k = e
p:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	i = k
e:
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(u))) = Q
	v = l1
	goto h
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(c) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = B + c<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if C != 0 {
		e = l
		goto d
	}
	goto b
q:
	if j == 0 {
		goto b
	}
	e = j
	goto d
f:
	goto q
l:
	j = 0
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if F == 0 {
		j = h
		goto f
	}
	goto n
o:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = r + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if G == 0 {
		i = s
		goto e
	}
	k = s
	goto p
a:
	m.StepsLeft = b
	return 0
}
func Fn4240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, g, C, n, o, D, p, E, j, F, c, d, G, H int32
	var I, q, J, r, K, s, t, h, L, N, k, e, u, v, w, O int32
	var l, x, P, i, Q, y, R, S, T, U, V, z int32
	var W int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 7 {
	case 0:
		j = g
		goto c
	default:
		p = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3661(m, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = V
j:
	m.StepsLeft = b
	return z + 28
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3657(m, j, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto c
	}
	p = o
	goto i
a:
	m.StepsLeft = b
	return 0
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3155(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
k:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&4 != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = r + (K|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto n
	}
	h = t + r
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == L {
		goto o
	}
p:
	s = h + 12
	goto m
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&65280 == 0 {
		i = e
		goto f
	}
	if u&255 == 10 {
		goto q
	}
	l = e
r:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	i = l
f:
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	z = l1
	goto j
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 0 {
		e = q
		goto e
	}
	goto b
s:
	if k == 0 {
		goto b
	}
	e = k
	goto e
g:
	goto s
n:
	k = 0
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N == 0 {
		k = h
		goto g
	}
	goto p
q:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if O == 0 {
		i = w
		goto f
	}
	l = w
	goto r
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[110])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[110])))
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
			q = *(*int32)(unsafe.Add(a, _consts[111]))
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
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[110])))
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
								v = *(*int32)(unsafe.Add(a, _consts[111]))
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
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[8]))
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
	L = 11295652
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = l1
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
	*(*int32)(unsafe.Add(a, _consts[112])) = N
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
	Fn4371(m, z, 8426311, z)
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
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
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
	e = Fn4564(m, t)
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
	Fn4827(m, e)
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
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, d, V, W, X, Y, h, c, Z, B, u, k, aa, C, ab int32
	var D, ac, ad, i, l, E, ae, n, af, F, ag, ah, ai, aj, e, ak int32
	var al, G, am, o, an, H, ao, ap, I, J, v, K, w, x, y, p int32
	var L, z, A, q, N, aq, O, ar, P, as, at, j, r, Q, au, s int32
	var av, R, aw, ax, ay, az, f, aA, S, g, T int32
	_ = W
	t = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if V == t {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 0
	aq = m.G0
	O = aq - 16
	m.G0 = O
	ar = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if ar != 0 {
		goto m
	}
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as != 0 {
		f = N
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at == 0 {
		f = N
		goto b
	}
	f = -1
b:
	m.G0 = O + 16
	switch f + 1 {
	case 0:
		g = f
		goto a
	case 1:
		goto d
	default:
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = 1
	g = aA&S - S
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
d:
	g = 0
	goto a
l:
	if l2 != 0 {
		g = t
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn4664(m, l1, d+12, d+8, d+4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	B = c + 16
	if h != 0 {
		goto o
	}
p:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(u)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = m.G0
	C = aa - 16
	m.G0 = C
	ab = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if ab != 0 {
		goto q
	}
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac != 0 {
		e = u
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		e = u
		goto c
	}
	e = -1
c:
	m.G0 = C + 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	G = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto e
	}
i:
	o = -1
	if 4294967293 < uint32(e-1) {
		g = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = an & 4
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap != 42 {
		goto s
	}
	if H != 0 {
		g = o
		goto a
	}
	goto d
e:
	m.StepsLeft = b
	return 0
o:
	base.MemoryCopy(m, B, Y, h)
	goto p
t:
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l&14 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[112]))
	if E == 0 {
		goto u
	}
	n = E
v:
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if af == n {
		goto f
	}
	if l&8 != 0 {
		goto w
	}
x:
	if l&4 != 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn4293(m, ai, n)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto j
	}
f:
	e = i
	goto c
q:
	m.StepsLeft = b - 1
	D = Fn4404(m, k+88, c)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto t
	}
	goto r
j:
	e = -1
	goto c
u:
	m.StepsLeft = b - 1
	ae = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	n = ae
	goto v
w:
	m.StepsLeft = b - 1
	F = Fn4292(m, n, k, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto z
	}
	if l&1 != 0 {
		goto f
	}
	goto x
z:
	e = F
	goto c
y:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ag != k {
		e = 0
		goto c
	}
	goto j
s:
	if H == 0 {
		g = o
		goto a
	}
	I = 17
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+I))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	if base.B2i32(v == 0)|base.B2i32(v != K) != 0 {
		z = v
		A = K
		goto k
	}
	T = 18
	w = l1 + T
	x = J + T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if p == 0 {
		z = p
		A = y
		goto k
	}
	L = 1
	if p == y {
		w = w + L
		x = x + L
		goto A
	}
	z = p
	A = y
k:
	if z-A == 0 {
		goto d
	}
	g = o
	goto a
B:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if r&14 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[112]))
	if Q == 0 {
		goto C
	}
	s = Q
D:
	av = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if av == s {
		goto g
	}
	if r&8 != 0 {
		goto E
	}
F:
	if r&4 != 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	m.StepsLeft = b - 1
	az = Fn4293(m, ay, s)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto h
	}
g:
	f = j
	goto b
m:
	m.StepsLeft = b - 1
	P = Fn4404(m, q+88, l1)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto B
	}
	goto n
h:
	f = -1
	goto b
C:
	m.StepsLeft = b - 1
	au = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	s = au
	goto D
E:
	m.StepsLeft = b - 1
	R = Fn4292(m, s, q, l1)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto H
	}
	if r&1 != 0 {
		goto g
	}
	goto F
H:
	f = R
	goto b
G:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aw != q {
		f = 0
		goto b
	}
	goto h
	goto h
}
func Fn4347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[113]))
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
	h = Fn4877(m, b, 1, e, 24)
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
	v = *(*int32)(unsafe.Add(a, _consts[63]))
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
	f = Fn4873(m, e&-8+24)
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
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4394(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, p, B, C, D, g, q, E, r, s, h, F, d, i int32
	var G, j, k, l, t, u, v, n, w, o, x, H, y, I, J, K int32
	var L, c, N, O, P, e int32
	_ = O
	z = m.G0
	f = z - 16
	m.G0 = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A&64 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto f
	}
	g = p
g:
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	r = q + (E|g)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto i
	}
	h = s + q
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if F != g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != G {
		goto c
	}
	j = 0
	if i == j {
		o = j
		goto d
	}
	k = d + 16
	l = l0 + 16
	t = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto k
	}
	o = u - v
d:
	if o == 0 {
		goto l
	}
c:
	r = h + 12
	goto h
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
e:
	e = l0
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	C = Fn4387(m, l0+16, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = D
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(J) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	K = Fn4396(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N | 320
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	O = Fn4439(m, 11293496, c, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = c
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x&64 != 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = H - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		e = d
		goto a
	}
	if x&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	e = d
	goto a
k:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto j
	}
	o = j
	goto d
o:
	m.StepsLeft = b - 1
	Fn6405(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
b:
	m.StepsLeft = b
	return 0
m:
	c = l0
	goto n
}
func Fn4446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, G, H, I, J, K, L, N, O, e, p, P, i, q int32
	var Q, r, j, R, k, s, S, t, l, T, n, u, U, v, w, V int32
	var x, o, y, W, X, Y, Z, aa, ab, z, A, ac, B, ad, ae, C int32
	var af, ag, ah, ai, f, D, aj, E, g, ak, al, am, F, an, ao, ap int32
	var aq int64
	_ = aa
	c = l1
	h = l2
	d = 5381
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(h) {
		goto j
	}
	switch h - 1 {
	case 0:
		goto k
	case 1:
		n = c
		u = d
		goto b
	case 2:
		goto l
	case 3:
		k = c
		s = d
		goto c
	case 4:
		goto m
	case 5:
		i = c
		q = d
		goto d
	case 6:
		goto n
	default:
		x = d
	}
o:
	o = x | -2147483648
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y&12 != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Y) < uint32(Z) {
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + A
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + A
	B = l2&-8 + 24
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = ae & 128
	if C != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn4873(m, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ah
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C | 22
	D = f + 16
	if l2 != 0 {
		goto t
	}
u:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+D))) = uint8(aj)
	E = z * 24
	g = ad + E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak & -17
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = (am | o) << 2
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(F+an)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ap+F))) = E
	m.StepsLeft = b
	return
j:
	G = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	p = 8
	c = c + p
	h = h - p
	d = G + (H+(I+(J+(K+(L+(N+(O+d*e)*e)*e)*e)*e)*e)*e)*e
	goto i
f:
	V = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	x = V + v*33
	goto o
b:
	U = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	v = U + u*33
	w = n + 1
	goto f
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	u = T + t*33
	goto b
c:
	S = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	t = S + s*33
	l = k + 1
	goto g
h:
	R = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	s = R + r*33
	goto c
d:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	r = Q + q*33
	j = i + 1
	goto h
n:
	P = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	q = P + d*33
	goto d
k:
	v = d
	w = c
	goto f
l:
	t = d
	l = c
	goto g
m:
	r = d
	j = c
	goto h
p:
	if y&8 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4423(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
v:
	m.StepsLeft = b - 1
	Fn4417(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	af = Fn4825(m, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	goto s
t:
	base.MemoryCopy(m, D, l1, l2)
	goto u
}
func Fn4457(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, h, i, j, k, l, v, w, c, f, x, n, o, y int32
	var z, g, e, A, p, q, r, s, B, C, D, E int32
	var F int64
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u - h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i - h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 24
	v = base.I32_div_u_s((l1-k)>>4*l, l)
	if j != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = j
	f = i<<4 + k - 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x == 0 {
		c = c - 1
		f = f - 16
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(n) < uint32(c) {
		goto d
	}
	o = c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	if w&16711680 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	g = y * 12
	e = z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == A {
		goto g
	}
h:
	s = 12
	g = g - s
	e = e + s
	goto f
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	o = n
	goto e
g:
	p = e + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(q) < uint32(c) {
		goto k
	}
	r = c
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	goto h
k:
	r = q
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto j
	}
	m.StepsLeft = b
	return
}
func Fn4506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, l, z, n, o, A, p, q, r, B, e, j, h, C, D int32
	var E, s, F, t, G, u, v, k, H, I, g, w, J, K, L, c int32
	var N, i, O, P, Q, R, S, x, T, f int32
	var U int64
	y = m.G0
	d = y - 32
	m.G0 = d
	if l1 == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto f
	}
	p = l1
	q = n
g:
	if q != 8 {
		goto h
	}
	e = l0 - 48
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	h = int32(uint32(j) >> 3)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C&4 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = t + (G|h)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto c
	}
	k = v + t
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if h == H {
		goto k
	}
l:
	u = k + 12
	goto j
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
e:
	l = 0
	m.StepsLeft = b - 1
	Fn4371(m, l, 8445855, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		f = l
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = A
	goto g
h:
	r = 0
	m.StepsLeft = b - 1
	Fn4373(m, 8410458, r)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = r
	goto a
m:
	w = 1
	if uint32(l2-w) <= uint32(w) {
		goto n
	}
	if g != 0 {
		f = g
		goto a
	}
	if l2 == 3 {
		f = 0
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = 0
	m.StepsLeft = b - 1
	Fn4371(m, x, 8445880, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	f = x
	goto a
d:
	goto m
c:
	g = 0
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(D) <= uint32(h) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = E + h<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if F != 0 {
		g = s
		goto d
	}
	goto c
k:
	I = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if I == 0 {
		g = k
		goto d
	}
	goto l
n:
	if g == 0 {
		goto o
	}
	c = g
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N == 10 {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	f = c
	goto a
o:
	m.StepsLeft = b - 1
	Fn4495(m, j, e|1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	m.StepsLeft = b - 1
	K = Fn4450(m, e, h, d+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K
	goto p
}
func Fn4567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, d, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, g, A, B, C, D, E, h, F, G, H, I, J, K int32
	var f, L, N, c int32
	var O float64
	i = m.G0
	e = i - 48
	m.G0 = e
	d = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch j - 3 {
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
	case 7:
		goto k
	default:
	}
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	c = k
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return c
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 != 0 {
		c = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	c = f
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	d = K + 8
	goto c
i:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, g, e+32, 6)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	h = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if F != 0 {
		c = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8471266, e+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = h
	goto a
h:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8453808, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if x != 0 {
		c = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+208))
	c = z
	goto a
f:
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	u = Fn4565(m, O)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn4564(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = s
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b - 1
	p = Fn4348(m, 0, 8516335, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
	goto a
d:
	l = *(*int32)(unsafe.Add(a, _consts[118]))
	c = l
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	E = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = E
	goto a
}
func Fn4570(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, h, i, B, C, D, E, j, F, G, H, I, J, g, K int32
	var L, f, N, O, d int32
	var P float64
	k = m.G0
	e = k - 48
	m.G0 = e
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch l - 3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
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
	default:
	}
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	d = n
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return d
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		d = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	d = f
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto d
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + 32
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, h, i, 6)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		g = i
		goto c
	}
	j = 11293488
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if F != 0 {
		g = j
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8471266, e+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	g = j
c:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	d = K
	goto a
i:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8453808, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+208))
	d = A
	goto a
g:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	w = Fn4565(m, P)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn4564(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = u
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.StepsLeft = b - 1
	r = Fn4348(m, 0, 8516335, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = r
	goto a
e:
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	d = o
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, e, f, n, o, p, g, q, r, s, t int32
	var u, v, w, x, y, z, A, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch j - 1 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
		h = l0
	case 5:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	h = l1
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 19)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if z == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if k < 58 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	m.StepsLeft = b - 1
	f = Fn4553(m, d+16, l, l1, l1, 1, e, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	if f != 0 {
		goto a
	}
	goto n
b:
	m.StepsLeft = b
	return 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430418, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto k
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&254 == 4 {
		goto a
	}
	goto c
	goto c
}
func Fn4649(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[120])))
	b = h
c:
	i = *(*int32)(unsafe.Add(d, _consts[121]))
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = b
	j = *(*int32)(unsafe.Add(d, uint32(l1<<2)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(d, uint32(e))) = j
	m.StepsLeft = c - 1
	k = Fn519(m, i, 0, 8431411, e)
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
	b = 8465976
	goto c
h:
	f = 4
	if l0 != f {
		a = f
		goto a
	}
	goto b
d:
	b = 8406148
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8497057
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
		b = 8497057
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
		b = 8497057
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
		b = 8497057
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
func Fn4723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d, s, g, t, u, v, w, x, y, z, A, B, C, b, D int32
	var i, E, F, j, G, H, I, h, k, l, J, K, L, N, O, n int32
	var o, P, Q, f, e, p, R, S, q, T, U, V, W int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = c - 1
	u = Fn4791(m, t)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn4789(m, d+24, g, 512)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4711(m, d, s)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l4 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	B = Fn4673(m, l0, 173, d, 0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D == 1 {
		goto i
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if l == 1 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(l)
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
c:
	if l3 == 0 {
		goto d
	}
	switch l2 - 1 {
	case 0, 3:
		goto l
	default:
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f == 173 {
		goto m
	}
	e = 3
n:
	switch l2 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
b:
	m.G0 = d + 48
	m.StepsLeft = c
	return b
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	w = v | 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(w)
	goto f
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	z = Fn4786(m, l0, 173, d, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto h
i:
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+124))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = E + F<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G != 6 {
		goto t
	}
	h = i
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	goto j
t:
	m.StepsLeft = c - 1
	Fn4563(m, j)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[123]))
	h = I
	goto u
k:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	L = Fn4759(m, K)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if O == 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q | 1
	goto d
m:
	e = 1
	goto n
s:
	W = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(W)
	goto b
r:
	V = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	goto b
q:
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = T + e*3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(U)
	goto b
p:
	S = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	goto b
o:
	R = e + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(R)
	goto b
}
func Fn4794(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4682(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, l1+12)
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
	c = Fn4691(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4692(m, l0+8, c, t)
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4789(m, d+24, g, 512)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4711(m, d, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn4673(m, l0, 181, 0, d)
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
	Fn4798(m, e, d+24)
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
	k = *(*int32)(unsafe.Add(a, _consts[123]))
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
	Fn4827(m, c)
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
func Fn4806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[124]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[125]))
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
	I = Fn783(m, f+8, H+j)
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
	P = Fn4751(m, c+48)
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
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4728(m, l0, (e-52)&255, o, o)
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
	B = Fn4675(m, c|8)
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
	Fn4711(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4675(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn4827(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, q, r, g, s, f, t, h, d, u, i, j, k, e, l int32
	var v, n, w, o, x, y, z, A, B int32
	c = *(*int32)(unsafe.Add(b, _consts[126]))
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
	Fn4841(m, c, f, h, o)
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
	Fn4824(m, 8502842)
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
	Fn4824(m, 8502842)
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
	Fn4824(m, 8569732)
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
	Fn4824(m, 8502842)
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
	Fn4840(m, c, l0)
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
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[127])))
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
func Fn4837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, c, z, A, B, l, n, o, p, h, i, q, r, s, j int32
	var d, t, u, v, e, f, w, C, x, y int32
	k = l1 << 2
	g = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[128])))
	m.StepsLeft = a - 1
	c = Fn4866(m, l0, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		B = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[127])))
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = A - B
		m.StepsLeft = a
		return c
	}
	l = c & -2097152
	n = int32(uint32(c)>>12) & 511
	*(*int32)(unsafe.Add(b, uint32(l|n<<2)+432)) = l1 | -2147483648
	if int32(1)<<(uint(l1)%32)&1072889856 != 0 {
		o = 2
		if uint32(g) <= uint32(o) {
			p = o
		} else {
			p = g
		}
		h = n<<2 + l + 436
		i = 65536
		q = p - 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(h))) = i | (l1 | -1073741824)
			r = q - 1
			if r != 0 {
				h = h + 4
				i = i + 65536
				q = r
				continue
			}
			break
			break
		}
	} else {
	}
	s = 2
	j = l1 << (uint(s) % 32)
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[127])))
	t = c + d
	*(*int32)(unsafe.Add(b, uint32(l0+j)+20)) = t
	u = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[129])))
	v = 1
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = e + (c + d<<(uint(v)%32))
		*(*int32)(unsafe.Add(b, uint32(e+t))) = f
		w = f - 4
		C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		x = 16711935
		*(*int32)(unsafe.Add(b, uint32(w))) = w ^ (C ^ (base.I32_rotr(f, int32(24))&x | base.I32_rotr(f&x, int32(8))))
		y = d + e
		if d*(u-s) != y {
			e = y
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(c+d*(u-v)))) = 0
	m.StepsLeft = a
	return c
}
func Fn4894(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[126]))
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
	N = Fn4833(m, c, f)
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
	u = Fn4879(m, l0, l1)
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
	T = Fn4450(m, S, int32(uint32(u)>>3), d+16)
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
	Fn4834(m, c, f)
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
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn4832(m, d)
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
	Fn4458(m, P, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4961(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	h := m.M
	var a, b, f, i, j, k, p, g, c, d, l, q, n, o int32
	a = l0
	b = 0
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	f = *(*int32)(unsafe.Add(h, uint32(a)))
	i = int32(uint32(f) >> 16)
	switch i - 32768 {
	case 0:
		g = 0
		goto b
	case 1:
		goto d
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto e
	case 3:
		goto f
	default:
	case 13:
		goto g
	case 24:
		goto h
	case 25:
		goto i
	case 41, 45, 47, 49, 51:
		goto j
	}
	if f < 0 {
		c = a
		d = b
		goto a
	}
	n = a
	o = b
k:
	a = n + 4
	b = o
	goto c
a:
	l = i & 32767
	if 63 < uint32(l) {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(h, uint32(l)+uint32(_consts[130]))))
	n = c + q<<2
	o = d
	goto k
b:
	m.StepsLeft = e
	return g
g:
	if l1 != 1 {
		c = a
		d = b
		goto a
	}
	g = a
	goto b
i:
	if b == 0 {
		goto m
	}
	c = a
	d = b - 1
	goto a
d:
	if l1|b != 0 {
		c = a
		d = b
		goto a
	}
	g = a
	goto b
e:
	c = a
	d = b + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(h, uint32(a)+4))
	c = a + p<<2
	d = b
	goto a
h:
	k = f & 65535
	if 2 <= uint32(k-27) {
		goto n
	}
	c = a + 8
	d = b
	goto a
f:
	if 9 < uint32(f&65534) {
		goto o
	}
	j = 0
p:
	c = a + j
	d = b
	goto a
o:
	j = 4
	goto p
n:
	if 1 < uint32(k-15) {
		c = a
		d = b
		goto a
	}
	c = a + 4
	d = b
	goto a
m:
	m.StepsLeft = e
	return a
l:
	m.StepsLeft = e
	return 0
}
func Fn5016(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, i, h, l, e, n, c, o, p, q, g, d, r, s, t int32
	var u, v, w, x, j, y int32
	var z, A int64
	m.StepsLeft = b - 1
	Fn4405(m, l0, 0, 2828, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[131]))
	if i == f {
		goto e
	}
	e = i
f:
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	if n == 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	if q == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[134]))
	if u != 0 {
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	w = Fn4965(m, 32, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = w
a:
	j = 1
	m.StepsLeft = b - 1
	Fn4405(m, 11296984, j, 2831, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	h = Fn4918(m, 2829, 2830)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = h
	if h == 0 {
		goto a
	}
	e = h
	goto f
g:
	m.StepsLeft = b - 1
	c = Fn4915(m, 48, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, c, int32(10218800), int32(48))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
c:
	*(*int32)(unsafe.Add(a, _consts[132])) = c
	if c == 0 {
		goto a
	}
	goto h
i:
	g = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	d = Fn4915(m, 44, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, d, int32(10218848), int32(44))
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
d:
	*(*int32)(unsafe.Add(a, _consts[133])) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[134]))
	if t == 0 {
		goto j
	}
	goto a
	goto a
}
func Fn5181(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, s, t, C, D, E, d, e, k, F, u, G, H, I, J int32
	var v, w, K, x, y, L, N, O, h, l, i, n, j, o, P, p int32
	var q, Q, R, S, f, g, r, T, z, U, V, W, X, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	C = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	E = D<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(E)
	d = c + 8
	e = l1 + 32
	k = t
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto c
	}
	w = 118
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(uint32(K)>>3) & 127
	if uint32(x) < uint32(w) {
		goto d
	}
	y = 246
e:
	m.StepsLeft = b - 1
	Fn5177(m, l1, 10412160, y-x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5177(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 63
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = 520192
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = 4032
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + (h&l | (i&n | j&o))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 33030144
	q = -33554432
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P + int32(uint32(h&n|(j&p|i&q))>>12)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + int32(uint32(h&o|(j&n|i&p))>>6)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R + base.I32_rotl(h&q|(j&l|i&o), int32(7))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + base.I32_rotl(h&p|(j&q|i&l), int32(13))
	f = l0
	g = l1
	r = 5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	u = 1
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(J)
	v = 4
	d = d + v
	e = e + v
	k = k - u
	goto b
d:
	y = w
	goto e
a:
	m.StepsLeft = b
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	z = 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(X)
	A = 4
	f = f + A
	g = g + A
	r = r - z
	goto f
}
func Fn5183(m *base.Module, l0 int32, l1 int32) {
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
	Fn5177(m, l1, 10412160, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5177(m, l1, c+6, 10)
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
func Fn5208(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, F, f, G, H, l, n, I, o, g, J, K, p, q, L int32
	var h, N, O, r, s, t, P, d, u, v, w, Q, R, x, y, S int32
	var z, A, i, j, k, B, C, D, E, T int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto f
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn678(m, f, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n == 0 {
		z = f
		A = l
		goto c
	}
	o = n
h:
	g = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if J == 6 {
		goto i
	}
	p = 2
	m.StepsLeft = a - 1
	q = Fn678(m, g, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		z = g
		A = p
		goto c
	}
	h = q
j:
	N = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if e != 2 {
		goto k
	}
	v = c
l:
	x = v
	y = 0
m:
	m.StepsLeft = a - 1
	Fn5209(m, l1, o, h+16, N, x, 0, y)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, E, D, 0, C, B)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn660(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		B = c
		C = c
		D = c
		E = 1
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	B = i
	C = j
	D = k
	E = 9
	goto d
c:
	i = z
	j = 4
	k = A
	goto b
g:
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	o = H
	goto h
i:
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	h = K
	goto j
n:
	w = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if Q != 7 {
		goto o
	}
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	x = d
	y = R
	goto m
k:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch O - 2 {
	case 0:
		goto p
	case 1:
		d = 1
		goto e
	default:
	}
	r = 3
	s = l0 + 80
	m.StepsLeft = a - 1
	t = Fn682(m, s, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t == 2 {
		i = s
		j = 2
		k = r
		goto b
	}
	d = base.B2i32(t != 0)
e:
	u = 4
	if e == u {
		goto n
	}
	v = d
	goto l
p:
	d = 0
	goto e
o:
	i = w
	j = 6
	k = u
	goto b
}
func Fn5221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, g, h, u, v, i, w, x, y, j int32
	var k, z, d, A, e, B, l, f, C, D, E, F, G, H, I, n int32
	_ = H
	o = m.G0
	c = o - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 1052
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 1048
	m.StepsLeft = b - 1
	r = Fn698(m, p, 8577815, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+1052))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g - 12
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+1048))
	if i != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if j != 0 {
		d = j
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = k
	d = k
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+1044))
	m.StepsLeft = b - 1
	e = Fn3062(m, A+16, 8519340, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8398712, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	x = Fn84(m, i, 8398808, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + 16
	m.StepsLeft = b - 1
	f = Fn3029(m, e, l, 1024)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < f {
		goto g
	}
	m.StepsLeft = b - 1
	H = Fn3023(m, e, 3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	n = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(g-16)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, l, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
h:
	n = 2
	goto i
}
func Fn5289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, i, r, s, j, t, u, v, c, w, x, g, y int32
	var z, h, A, B, C, D, k, E, e, F, l, G, d, H, I, J int32
	var K, L, N, n, O int32
	_ = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if q == 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f-32)))
	c = v + 48
	if c == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 2 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if x == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g&1 != 0 {
		goto g
	}
	h = g
h:
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 28
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = C + (D*k + E<<17>>31&k) + 16
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 183 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l&6 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = G + l&-8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	K = Fn4439(m, I, J, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
d:
	e = e + 28
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	if r == s {
		goto c
	}
	goto k
g:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(y+g)))
	h = z
	goto h
}
func Fn5314(m *base.Module, l0 int32, l1 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	B = Fn698(m, z, 8461897, d)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = Q
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn483(m, l1, v, R, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = A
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
	D = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	E = Fn498(m, D, 8436262, 0)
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
	K = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto h
}
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 11297420
c:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	z = Fn707(m, l1, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	n = Fn4849(m)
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
	q = 11297424
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 11297428
	goto k
f:
	i = u
	j = v
	k = p
	l = 11297424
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
func Fn5432(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn698(m, x, 8532791, c+16)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if d != D {
		e = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	k = *(*int32)(unsafe.Add(a, uint32(E)+100))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != F {
		e = 0
		goto d
	}
	l = 16
	m.StepsLeft = b - 1
	G = Fn4594(m, j+l, g, k+l, g)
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
	q = Fn180(m, H)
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
	K = Fn707(m, t, d)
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
	u = Fn180(m, N)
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
	Fn5319(m, d, u, 0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, t)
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
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	m.StepsLeft = b - 1
	Fn4371(m, i, 8410174, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, _consts[136]))
	if A == B {
		goto b
	}
	goto j
g:
	m.StepsLeft = b - 1
	Fn5319(m, d, q, 0, l1)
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
	v = Fn4403(m, d+44, R)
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
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	X = Fn519(m, W, 0, 8400296, c)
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
	Fn5319(m, d, v, 0, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, K, v, L, e, c, N, i, f, O, w, x, j, k, y int32
	var z, P, Q, A, g, B, h, C, R, l, S, D, E, T, U, F int32
	var V, W, n, G, X, o, p, q, r, s, Y, H, I, Z, J, t int32
	var aa, ab int32
	d = 0
	u = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != u {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[137]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto g
	}
	n = c
h:
	G = 1
	if n == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = G
	q = e
	r = X + 16
	s = 0
c:
	m.StepsLeft = b - 1
	Fn661(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
j:
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	if H != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
f:
	v = 1
	m.StepsLeft = b - 1
	Fn660(m, v, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		o = u
		p = d
		q = d
		r = d
		s = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if O&1 != 0 {
		goto m
	}
	A = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto b
	}
	if g != 0 {
		A = g
		goto n
	}
	h = B
b:
	C = h
o:
	if C == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	l = R
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if D != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E != 0 {
		goto q
	}
r:
	F = 0
	m.StepsLeft = b - 1
	Fn4371(m, F, 8410174, F)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	W = *(*int32)(unsafe.Add(a, _consts[137]))
	n = W
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto s
	}
	x = w + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		h = z
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+288))
	Q = *(*int32)(unsafe.Add(a, uint32(P+j)))
	if Q != c {
		x = k
		j = j + 4
		goto t
	}
	h = z
	goto b
s:
	C = 0
	goto o
q:
	T = *(*int32)(unsafe.Add(a, uint32(E)+16))
	U = *(*int32)(unsafe.Add(a, _consts[136]))
	if T == U {
		goto d
	}
	goto r
i:
	o = 9
	p = G
	q = e
	r = d
	s = 18
	goto c
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if Z != 1 {
		goto v
	}
	J = 0
w:
	t = *(*int32)(unsafe.Add(a, uint32(I+J)))
	if t == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	Fn5319(m, aa, t, 0, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if I != 0 {
		goto u
	}
	goto l
v:
	J = 4
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn5535(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	k = *(*int32)(unsafe.Add(a, _consts[109]))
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
	Fn4551(m, c)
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
	J = Fn4437(m, H, I, c)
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
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[136]))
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
func Fn5565(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, F, d, p, G, H, q, I, J, r, K, s int32
	var t, L, N, f, e, u, O, P, i, j, Q, v, k, w, g, h int32
	var R, x, S, T, y, l, z, n, o, U, V, W, X, Y, A, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _ = O, X, ad
	B = m.G0
	c = B - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	D = Fn698(m, C, 8532791, c+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if d == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if J&1 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(K+r)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn700(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto k
	}
	i = u
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if v == -1 {
		goto e
	}
	k = v + j
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == e {
		n = k
		goto f
	}
	g = k
	h = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(R != i) != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != S {
		goto g
	}
	m.StepsLeft = b - 1
	T = Fn6380(m, h+16, e+16, x)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		n = g
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto e
	}
	l = y + j
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != e {
		g = l
		h = z
		goto m
	}
	n = l
f:
	o = n
n:
	if o == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if Z&64 == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn5566(m, d, af, A, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p != 0 {
		goto q
	}
r:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[136]))
	if G == H {
		goto b
	}
	goto r
c:
	f = d + 132
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		f = t
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	O = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = P
	goto l
e:
	o = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	X = Fn519(m, W, 0, 8400172, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	ad = Fn519(m, ac, 0, 8481624, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5639(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, h, p, i, q, r, s, t, u, f, j, v int32
	var w, x, y, z, A, B, C, D, E, F, k, G, e, H, I, g int32
	var J, K, L int32
	_, _, _, _ = r, x, E, K
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = d - 32
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q & 16842751
	m.StepsLeft = b - 1
	r = Fn4451(m, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if t&1 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-52)))
	f = *(*int32)(unsafe.Add(a, uint32(d-56)))
	j = *(*int32)(unsafe.Add(a, uint32(d-48)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn4451(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4286(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4494(m, z, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4451(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4)))
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	if k == G {
		g = 1
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		g = 6
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	K = Fn4451(m, J, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
}
func Fn5756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, h, C, r, D, E, F, G, H, I, J, k int32
	var K, s, L, N, l, t, f, n, o, O, i, u, g, P, p, q int32
	var v, w, d, j, Q, R, x, e, S, T, U, V, W int32
	_, _, _ = I, T, V
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	A = Fn698(m, z, 8389051, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(h-48)))
	if C == -1 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h-39))))
	if E&1 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K != 0 {
		goto g
	}
	l = k
h:
	t = *(*int32)(unsafe.Add(a, uint32(h-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < n {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n <= 47 {
		goto i
	}
j:
	i = f + 16
	u = c + 44
	g = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = base.B2i32(P == 45)
	q = int32(*(*int8)(unsafe.Add(a, uint32(i+p))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(o)) != 0 {
		e = g
		goto a
	}
	v = o - p
	w = 10
	if base.B2i32(w < v)|base.B2i32(v == w)&base.B2i32(51 <= q) != 0 {
		e = g
		goto a
	}
	d = q - 48
	j = p + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	if o == j {
		goto l
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	x = (R - 48) & 255
	if 9 < uint32(x) {
		e = g
		goto a
	}
	d = d*10 + x
	j = j + 1
	goto k
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	r = 0
	m.StepsLeft = b - 1
	Fn4371(m, r, 8508962, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	I = Fn519(m, H, 0, 8568060, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l = N
	goto h
d:
	m.StepsLeft = b - 1
	V = Fn4437(m, t, f, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
i:
	if n != 45 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((O-58)&255) < 246 {
		goto d
	}
	goto j
m:
	if e == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	T = Fn4453(m, t, S, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
a:
	goto m
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 45 {
		goto n
	}
	if d < 0 {
		e = g
		goto a
	}
o:
	e = 1
	goto a
n:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - d
	goto o
}
func Fn5777(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn698(m, q, 8535708, c)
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
	Fn5609(m, j, E)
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
	X = Fn5778(m, h)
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
	Fn5779(m, h)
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
	Fn4371(m, i, 8508962, i)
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
	Fn5609(m, j, J)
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
func Fn5786(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn682(m, s, g)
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
	Fn661(m, j, k, 0, l, i)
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
	Fn660(m, o, 2)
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
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	C = Fn4615(m, A, B)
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
	P = Fn4472(m, O)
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
	J = Fn4406(m)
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
	w = 3403
n:
	m.StepsLeft = b - 1
	L = Fn5785(m, c, w, l1)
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
	w = 3402
	goto n
}
func Fn5803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, f, J, K, L, g, N, O, P, h, Q, R int32
	var S, i, T, U, V, q, l, W, r, s, t, u, X, v, Y, Z int32
	var w, n, aa, d, e, x, ab, o, y, z, ac, A, ad, B, C, j int32
	var k, D, p, E int32
	var ae, af int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4873(m, (F-int32(uint32(G^-1)>>30)&1)<<4+136)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	if l1 != 0 {
		goto d
	}
e:
	l = c + 88
	m.StepsLeft = b - 1
	Fn4257(m, l, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == r {
		goto b
	}
	t = c + 120
	u = s << 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if X&2 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if v == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+v)))
	w = Z
f:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto g
	}
	j = n
	k = t
	D = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	p = 16
	E = D - p
	if E != 0 {
		j = j + p
		k = k + p
		D = E
		goto h
	}
b:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
d:
	I = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	m.StepsLeft = b - 1
	f = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(K)
	L = 8316
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b - 1
	g = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(O)
	P = 8224
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	m.StepsLeft = b - 1
	h = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(R)
	S = 11644
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	m.StepsLeft = b - 1
	i = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(U)
	V = 11612
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	goto e
c:
	w = l0 + 32
	goto f
g:
	d = n
	e = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	ab = *(*int32)(unsafe.Add(a, uint32(d+x)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if z&65280 != 0 {
		goto j
	}
k:
	A = 12
	ad = *(*int32)(unsafe.Add(a, uint32(d+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = ad
	B = 16
	C = d + B
	if C != n+u {
		d = C
		e = e + B
		goto i
	}
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	goto k
}
func Fn5813(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, k, e, r, h, s, f, t, u, l, c, v, d, w, n, x int32
	var y, z, i, A, B, g, C, o, D, E, F, G, j, p, H, I int32
	var J, K, L int32
	_ = K
	q = m.G0
	k = 16
	e = q - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = l1 + k
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	f = Fn3060(m, h, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l) < 2 {
		goto c
	}
	c = l - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	if v != 47 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto i
	}
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(x)
	i = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto e
	}
	g = l0 - -64
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5815(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r&4096 == 0 {
		goto b
	}
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 46 {
		j = o
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E == 0 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 46 {
		j = o
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	j = base.B2i32(G == 0)
f:
	p = j
m:
	if p != 0 {
		goto k
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = u | 128
	goto h
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if y&64 != 0 {
		i = l1
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	i = l1
	goto d
i:
	base.MemoryCopy(m, n, h, c)
	goto j
e:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	J = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	K = Fn519(m, J, 0, 8575700, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	p = 1
	goto m
}
func Fn5868(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn682(m, l, k)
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
	Fn661(m, p, q, 0, r, o)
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
	Fn660(m, j, i)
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
	H = Fn5831(m, c-4168)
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
	Fn2903(m, J, 18, l1)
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
	Fn2903(m, P, 13, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, w, x, y, z, A, B, h, C, D, E int32
	var k, F, e, i, G, H, l, I, J, K, n, o, L, p, j, N int32
	var O, P, Q, q, f, R, S, T, U, V, W, g, X, Y, Z, aa int32
	var ab, d int32
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if s&8 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	if z != A {
		goto f
	}
	m.StepsLeft = b - 1
	aa = Fn5898(m, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
e:
	t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+108)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+109)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	w = Fn5897(m, l1, t, u, v, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		d = w
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5879(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	D = Fn3031(m, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = c + 16
	i = 0
	m.StepsLeft = b - 1
	G = Fn112(m, k, F, l1+104, 8485319, 14, e, i, i, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l == 0 {
		d = h
		goto b
	}
	if l != 6 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if T == 0 {
		goto h
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = V + 1
j:
	m.StepsLeft = b - 1
	Fn5879(m, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if X&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = g
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = 0
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 10 {
		goto m
	}
	p = e
	j = n
n:
	switch j {
	case 0:
		q = 8463158
		goto d
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	Q = Fn656(m, j)
	a = m.M
	b = m.StepsLeft
	f = Q
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn4373(m, 8508346, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = h
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	j = L
	goto n
d:
	f = q
	goto c
p:
	q = 8477279
	goto d
o:
	f = 8481381
	goto c
q:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f = P + 16
	goto c
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if U == 0 {
		goto j
	}
	goto i
k:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	goto l
}
func Fn5895(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn698(m, q, 8525503, b)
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
	l = Fn5896(m, B, k, 3)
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
	D = Fn5897(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1)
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
	Fn4371(m, f, 8500381, f)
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
	Fn668(m, 1, 8439532, 0)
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
	Fn668(m, 2, 8439532, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5900(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, b, e, l, n, o, f, p, q, r, g, h, s, t, u int32
	var i, v, j, w, x, y int32
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	n = Fn698(m, l, 8525503, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto c
	}
	g = 44
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h != 0 {
		goto e
	}
	i = 34
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	j = Fn3005(m, v, 3)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == -500 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e-4056))) = j
	*(*uint8)(unsafe.Add(a, uint32(e-4059))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e-4060))) = uint8(g)
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 1 {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		g = r
		goto d
	}
	m.StepsLeft = c - 1
	Fn668(m, 1, 8439532, 0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 1 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		i = u
		goto f
	}
	m.StepsLeft = c - 1
	Fn668(m, 2, 8439532, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e-4052))) = uint8(y)
	goto h
}
func Fn5956(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, d, g, at, au, av, e, aw, ax, ay, az, c, ad, q, aA, C int32
	var r, aB, aC, D, s, aD, aE, t, f, E, ae, h, i, F, aF, af int32
	var u, G, aG, aH, v, H, aI, aJ, j, I, J, ag, aK, aL, K, L int32
	var ah, aM, aN, N, aO, ai, aP, o, p, aj, aQ, O, P, ak, aR, aS int32
	var Q, R, al, aT, aU, S, aV, am, aW, an, w, aX, T, x, aY, aZ int32
	var U, y, a0, a1, z, k, l, V, a2, ao, A, W, a3, a4, B, X int32
	var a5, a6, n, Y, Z, ap, a7, a8, aa, ab, aq, a9, ba, ac, bb, ar int32
	var bc int32
	_ = ay
	as = m.G0
	d = as - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = d + 28
	m.StepsLeft = a - 1
	au = Fn698(m, at, 8465502, d+16)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	if au == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if 0 <= e {
		goto r
	}
s:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	ax = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	ay = Fn519(m, ax, 0, 8491117, d)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto f
	}
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
t:
	c = g + -64
	if e == 0 {
		goto u
	}
	f = g - 20
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	if E < e {
		goto v
	}
	if uint32(E) <= uint32(e) {
		goto a
	}
	o = g - 16
	if uint32(E-e) <= uint32(e) {
		goto g
	}
	an = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aX&4 != 0 {
		goto w
	}
	U = 8
	y = an
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == w {
		z = w
		goto b
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(a0+U))))
	if a1 != 0 {
		goto y
	}
	U = U + 24
	y = y + 1
	goto x
r:
	aw = *(*int32)(unsafe.Add(b, uint32(g-40)))
	if uint32(e) < uint32(aw) {
		goto t
	}
	goto s
u:
	ad = 0
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aA&4 != 0 {
		goto z
	}
	D = 8
	s = ad
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == q {
		t = q
		goto c
	}
	aD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+D))))
	if aE != 0 {
		goto B
	}
	D = D + 24
	s = s + 1
	goto A
C:
	*(*int32)(unsafe.Add(b, uint32(g-20))) = 0
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(g-16))) = t
	goto C
z:
	C = 8
	r = ad
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == q {
		t = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB+C))))
	if aC == 0 {
		C = C + 16
		r = r + 1
		goto D
	}
	t = r
	goto c
B:
	t = s
	goto c
v:
	ae = g - 16
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(i) < uint32(h) {
		goto F
	}
	F = i
G:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	af = aF & 4
	if af != 0 {
		goto H
	}
	v = i
	H = i*24 + 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == F {
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI+H))))
	if aJ != 0 {
		j = v
		goto h
	}
	v = v + 1
	H = H + 24
	goto I
i:
	aO = *(*int32)(unsafe.Add(b, uint32(f)))
	ai = aO + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ai
	aP = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ai < aP {
		goto E
	}
	goto a
F:
	F = h
	goto G
d:
	goto i
h:
	if uint32(h) <= uint32(j) {
		goto d
	}
	if af != 0 {
		goto J
	}
	K = j
	L = j*24 + 32
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == h-1 {
		goto j
	}
	ah = K + 1
	aM = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aM+L))))
	if aN == 0 {
		K = ah
		L = L + 24
		goto K
	}
	N = ah
k:
	*(*int32)(unsafe.Add(b, uint32(ae))) = N
	goto i
H:
	u = i
	G = i<<4 | 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == F {
		goto d
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG+G))))
	if aH != 0 {
		j = u
		goto h
	}
	u = u + 1
	G = G + 16
	goto L
j:
	N = h
	goto k
J:
	I = j
	J = j<<4 + 24
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == h-1 {
		goto j
	}
	ag = I + 1
	aK = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aK+J))))
	if aL == 0 {
		I = ag
		J = J + 16
		goto M
	}
	N = ag
	goto k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	aj = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(p) < uint32(aj) {
		goto N
	}
O:
	aV = *(*int32)(unsafe.Add(b, uint32(f)))
	am = aV - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = am
	aW = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if aW < am {
		goto g
	}
	goto a
N:
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aQ&4 != 0 {
		goto P
	}
	Q = p
	R = p*24 - 16
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto l
	}
	al = Q - 1
	aT = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(aT+R))))
	if aU == 0 {
		Q = al
		R = R - 24
		goto Q
	}
	S = al
m:
	*(*int32)(unsafe.Add(b, uint32(o))) = S
	goto O
l:
	S = aj
	goto m
P:
	O = p
	P = p<<4 - 8
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto l
	}
	ak = O - 1
	aR = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR+P))))
	if aS == 0 {
		O = ak
		P = P - 16
		goto R
	}
	S = ak
	goto m
S:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(l) < uint32(k) {
		goto U
	}
	V = l
V:
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = a2 & 4
	if ao != 0 {
		goto W
	}
	B = l
	X = l*24 + 8
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == V {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(a5+X))))
	if a6 != 0 {
		n = B
		goto n
	}
	B = B + 1
	X = X + 24
	goto X
b:
	*(*int32)(unsafe.Add(b, uint32(o))) = z
	goto S
w:
	T = 8
	x = an
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == w {
		z = w
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(aY+T))))
	if aZ == 0 {
		T = T + 16
		x = x + 1
		goto Y
	}
	z = x
	goto b
y:
	z = y
	goto b
o:
	bb = *(*int32)(unsafe.Add(b, uint32(f)))
	ar = bb + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ar
	bc = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ar < bc {
		goto T
	}
	goto a
U:
	V = k
	goto V
e:
	goto o
n:
	if uint32(k) <= uint32(n) {
		goto e
	}
	if ao != 0 {
		goto Z
	}
	aa = n
	ab = n*24 + 32
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa == k-1 {
		goto p
	}
	aq = aa + 1
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9+ab))))
	if ba == 0 {
		aa = aq
		ab = ab + 24
		goto aa
	}
	ac = aq
q:
	*(*int32)(unsafe.Add(b, uint32(o))) = ac
	goto o
W:
	A = l
	W = l<<4 | 8
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == V {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(a3+W))))
	if a4 != 0 {
		n = A
		goto n
	}
	A = A + 1
	W = W + 16
	goto ab
p:
	ac = k
	goto q
Z:
	Y = n
	Z = n<<4 + 24
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == k-1 {
		goto p
	}
	ap = Y + 1
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7+Z))))
	if a8 == 0 {
		Y = ap
		Z = Z + 16
		goto ac
	}
	ac = ap
	goto q
}
func Fn5959(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, d, t, u, v, j, w, x, y, z, e, f, g int32
	var A, h, i, B, C, D, k, E, l, F, n, G, H, o, I, p int32
	var J, K, L, N, O, P, Q, R, S int32
	_, _, _, _ = C, G, J, R
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	v = *(*int32)(unsafe.Add(a, uint32(d-40)))
	m.StepsLeft = b - 1
	j = Fn4409(m, v<<1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	x = *(*int32)(unsafe.Add(a, uint32(d-56)))
	y = *(*int32)(unsafe.Add(a, uint32(d-48)))
	z = *(*int32)(unsafe.Add(a, uint32(d-44)))
	e = y
	f = j
	g = z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = c + 16
	m.StepsLeft = b - 1
	J = Fn4451(m, I, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4286(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn4494(m, L, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	R = Fn4451(m, Q, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if A != 0 {
		goto f
	}
	o = f
g:
	e = e + (x<<1&8 ^ 24)
	f = o
	g = g - 1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	C = Fn4451(m, f, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = h + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if E != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	G = Fn4451(m, n, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = n
	goto g
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
	goto i
}
func Fn5971(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, i, Z, aa, j, ab, ac, c, k, O, l, ad, x, n, ae, af int32
	var y, o, ag, ah, p, z, A, e, B, ai, P, q, C, aj, ak, r int32
	var D, al, am, s, Q, t, an, E, ao, d, ap, R, aq, ar, u, as int32
	var at, S, au, av, aw, T, ax, U, f, g, F, ay, V, v, G, az int32
	var aA, w, H, aB, aC, h, I, J, W, aD, aE, K, L, X, aF, aG int32
	var N int32
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Z != 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(b, uint32(j-40)))
	if ab == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(b, uint32(j-12)))
	c = j + -64
	k = j - 16
	O = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ad&4 != 0 {
		goto p
	}
	y = 8
	o = O
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == l {
		p = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag+y))))
	if ah != 0 {
		goto r
	}
	y = y + 24
	o = o + 1
	goto q
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
s:
	z = ac & 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(e) < uint32(A) {
		goto u
	}
	B = e
v:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = ai & 4
	if P != 0 {
		goto w
	}
	r = e
	D = e*24 + 8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == B {
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al+D))))
	if am != 0 {
		s = r
		goto g
	}
	r = r + 1
	D = D + 24
	goto x
a:
	*(*int32)(unsafe.Add(b, uint32(k))) = p
	goto s
p:
	x = 8
	n = O
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == l {
		p = l
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+x))))
	if af == 0 {
		x = x + 16
		n = n + 1
		goto y
	}
	p = n
	goto a
r:
	p = o
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = z | 2
	goto b
e:
	if t != 0 {
		goto A
	}
	E = 0
B:
	if E == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(b, _consts[8]))
	if ao != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(b, uint32(E)))
	ap = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ap + 1
	R = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(b, uint32(R)+244))
	ar = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	u = 0
	m.StepsLeft = a - 1
	Fn3107(m, ar, d, R, i, u, u, u, u)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(b, uint32(d)))
	S = at - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = S
	if S == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if av&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4530(m, d)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
i:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if T == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn4547(m, i)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	U = base.B2i32(T == 3)
E:
	if U != z {
		goto F
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(g) < uint32(f) {
		goto G
	}
	F = g
H:
	ay = *(*int32)(unsafe.Add(b, uint32(c)+8))
	V = ay & 4
	if V != 0 {
		goto I
	}
	w = g
	H = g*24 + 8
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == F {
		goto f
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB+H))))
	if aC != 0 {
		h = w
		goto j
	}
	w = w + 1
	H = H + 24
	goto J
u:
	B = A
	goto v
d:
	t = 0
	goto e
g:
	if uint32(A) <= uint32(s) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if P != 0 {
		goto K
	}
	t = Q + s*24
	goto e
w:
	q = e
	C = e<<4 | 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == B {
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+C))))
	if ak != 0 {
		s = q
		goto g
	}
	q = q + 1
	C = C + 16
	goto L
K:
	t = Q + s<<4
	goto e
A:
	an = *(*int32)(unsafe.Add(b, uint32(t)))
	E = an
	goto B
h:
	goto z
C:
	m.StepsLeft = a - 1
	Fn4270(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	goto i
D:
	U = 0
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = z ^ 3
	goto b
k:
	goto t
G:
	F = f
	goto H
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if V != 0 {
		goto M
	}
	K = h
	L = h*24 + 32
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == f-1 {
		goto l
	}
	X = K + 1
	aF = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+L))))
	if aG == 0 {
		K = X
		L = L + 24
		goto N
	}
	N = X
m:
	*(*int32)(unsafe.Add(b, uint32(k))) = N
	goto k
I:
	v = g
	G = g<<4 | 8
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == F {
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az+G))))
	if aA != 0 {
		h = v
		goto j
	}
	v = v + 1
	G = G + 16
	goto O
l:
	N = f
	goto m
M:
	I = h
	J = h<<4 + 24
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == f-1 {
		goto l
	}
	W = I + 1
	aD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+J))))
	if aE == 0 {
		I = W
		J = J + 16
		goto P
	}
	N = W
	goto m
}
func Fn5985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, c, ao, k, ap, G, H, I, J, aq, K, ar, as, L, q int32
	var at, g, h, N, au, r, O, P, av, Q, aw, R, S, l, n, T int32
	var s, U, V, ax, W, o, t, X, u, v, e, d, j, Y, ay, az int32
	var aA, aB, aC, aD, aE, aF, f, Z, i, aG, aa, w, aH, ab, x, aI int32
	var ac, y, aJ, ad, z, aK, ae, A, aL, af, ag, aM, B, ah, aN, ai int32
	var aj, p, aO, C, aP, aQ, D, aR, E, aS, aT, aU, F, aV, aW, aX int32
	var ak, aY, aZ, al, a0, a1, a2, a3, a4, a5 int32
	var a6, a7 int64
	_ = a3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4873(m, (am-int32(uint32(an^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	k = c - -64
	m.StepsLeft = b - 1
	Fn4257(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == G {
		goto d
	}
	I = k + 32
	J = H << 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aq&2 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if K == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+K)))
	L = as
p:
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if at != 1 {
		goto q
	}
	l = q
	n = I
	T = J
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(n))) = a7
	s = 16
	U = T - s
	if U != 0 {
		l = l + s
		n = n + s
		T = U
		goto r
	}
d:
	V = 0
	m.StepsLeft = b - 1
	Fn4405(m, c, V, 3637, V)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[144]))
	o = l0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	if o != W {
		goto t
	}
	if l0 == W {
		goto a
	}
	t = 0
	X = l0 + 44
	u = 8469058
	v = 7
	e = 5381
	d = t
	j = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = v + j
	if 8 <= uint32(Y) {
		goto v
	}
	i = u - j
	switch Y - 1 {
	case 0:
		goto w
	case 1:
		ae = e
		A = i
		goto f
	case 2:
		goto x
	case 3:
		ac = e
		y = i
		goto g
	case 4:
		goto y
	case 5:
		aa = e
		w = i
		goto h
	case 6:
		goto z
	default:
		B = e
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ai = ah + (aN|B)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == -1 {
		goto C
	}
	p = aj + ah
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aO != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aP != v {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn6380(m, C+16, u, v)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		D = p
		goto i
	}
c:
	ai = p + 12
	goto B
b:
	m.StepsLeft = b
	return 0
e:
	L = l0 + 32
	goto p
q:
	g = q
	h = I
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	au = *(*int32)(unsafe.Add(a, uint32(g+N)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	O = 8
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	*(*int32)(unsafe.Add(a, uint32(h+O))) = P
	*(*int32)(unsafe.Add(a, uint32(h+N))) = au
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if P&65280 != 0 {
		goto E
	}
F:
	Q = 12
	aw = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = aw
	R = 16
	S = g + R
	if S != q+J {
		g = S
		h = h + R
		goto D
	}
	goto d
E:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	goto F
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	o = a5
	goto s
a:
	if l1 != 0 {
		goto G
	}
j:
	m.StepsLeft = b
	return k
H:
	if D != 0 {
		goto I
	}
	E = t
J:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aT = *(*int32)(unsafe.Add(a, _consts[144]))
	if aS == aT {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1 | 3
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2 | 4
	goto a
v:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))))
	f = 33
	Z = 8
	e = ay + (az+(aA+(aB+(aC+(aD+(aE+(aF+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + Z
	j = j - Z
	goto u
k:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	B = aM + af*33
	goto A
f:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	af = aL + ae*33
	ag = A + 1
	goto k
l:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ae = aK + ad*33
	A = z + 1
	goto f
g:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ad = aJ + ac*33
	z = y + 1
	goto l
m:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	ac = aI + ab*33
	y = x + 1
	goto g
h:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ab = aH + aa*33
	x = w + 1
	goto m
z:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))))
	aa = aG + e*33
	w = u - j + 1
	goto h
w:
	af = e
	ag = i
	goto k
x:
	ad = e
	z = i
	goto l
y:
	ab = e
	x = i
	goto m
i:
	goto H
C:
	D = 0
	goto i
I:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aR
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aU != 0 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if F == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if aV == 0 {
		goto N
	}
O:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX | 1
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ak == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aY == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ | 2
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if al == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a0 != 0 {
		goto M
	}
	goto a
N:
	aW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aW == 0 {
		goto n
	}
	goto O
G:
	m.StepsLeft = b - 1
	a3 = Fn5943(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn6004(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, i, j, y, z, A, B, e, k, C, D int32
	var E, F, l, n, o, p, q, f, d, r, G, g, s, H, h, I int32
	var J, K, L, N, O int32
	var P int64
	t = m.G0
	c = t - 48
	m.G0 = c
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 43
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	m.StepsLeft = b - 1
	w = Fn698(m, v, 8389054, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 24
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if y == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= e {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn671(m, D, 1, 8491134, 0)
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
a:
	m.StepsLeft = b
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn5989(m, z, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(i-12)))
	l = F & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	f = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	if base.B2i32(d == r)|base.B2i32(e <= f) == r {
		goto l
	}
	if d != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn4547(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn671(m, N, 1, 8408305, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e < C {
		goto f
	}
	goto e
g:
	o = n
	goto h
i:
	p = 4
	goto j
l:
	q = d + o
	f = f + 1
	goto k
m:
	P = *(*int64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	if s&65280 != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto o
}
func Fn6018(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, g, l, f, n, o, B, C, D, E, d, F int32
	var G, H, I, p, q, r, s, t, h, e, u, i, j, J, v, K int32
	var k, L, w, N int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	z = Fn698(m, y, 8389011, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= g {
		goto c
	}
d:
	B = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn671(m, B, 1, 8491134, 0)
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
e:
	if g == o {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l-12)))
	p = I & 2
	q = 0
	if p != 0 {
		goto g
	}
	r = 4
h:
	if p != 0 {
		goto i
	}
	s = 0
j:
	t = G + s
	h = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	if base.B2i32(e == u)|base.B2i32(H <= h) == u {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	if v&65280 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N + 1
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g <= o {
		goto e
	}
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5989(m, n, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	r = q
	goto h
i:
	s = 4
	goto j
l:
	t = e + r
	h = h + 1
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	goto p
}
func Fn6038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, f, w, n, x, y, z, A, h, i, B, C, D, c int32
	var j, o, E, p, q, F, G, d, k, e, H, r, I, J, K, L int32
	var s, N, O, P, l, Q, R, S, t, T int32
	_, _ = J, Q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn4286(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = g - 16
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	z = Fn4409(m, x+y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = 0
	i = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B <= h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g-12)))
	l = P + i
	m.StepsLeft = b - 1
	Q = Fn4451(m, O, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if S != 0 {
		goto h
	}
i:
	h = h + 1
	i = i + 16
	goto f
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = D
	j = C
	o = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E&4 != 0 {
		goto k
	}
	p = c + 24
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 12 {
		d = c
		k = p
		e = q
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	d = G
	k = p
	e = q
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	r = 0
	if base.B2i32(H == r)|base.B2i32(e == r) != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn4439(m, I, e, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if L == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
d:
	c = k
	j = j - 1
	o = e
	goto j
k:
	d = c
	k = c + 16
	e = o
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	goto i
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, c, ae, n, af, B, C, D, E, ag, F, ah, ai, G, o int32
	var aj, e, f, H, ak, p, I, J, al, K, am, L, N, i, j, O int32
	var q, P, r, s, an, ao, ap, aq, g, h, t, u, ar, Q, as, v int32
	var at, R, au, d, S, av, aw, w, x, ax, T, y, U, k, l, ay int32
	var V, az, aA, W, z, X, A, Y, Z, aB, aC, aa int32
	var ab, aD, aE int64
	_ = av
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4873(m, (ac-int32(uint32(ad^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	n = c + 16
	m.StepsLeft = b - 1
	Fn4257(m, n, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == B {
		goto b
	}
	D = c + 48
	E = C << 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ag&2 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if F == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+F)))
	G = ai
i:
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj != 1 {
		goto j
	}
	i = o
	j = D
	O = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aE
	q = 16
	P = O - q
	if P != 0 {
		i = i + q
		j = j + q
		O = P
		goto k
	}
b:
	r = 0
	if base.B2i32(l1 == r)|base.B2i32(l2 == r) == r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
d:
	at = *(*int32)(unsafe.Add(a, _consts[154]))
	if l0 == at {
		goto e
	}
	R = l0 + 44
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	d = *(*int32)(unsafe.Add(a, uint32(au)+304))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto m
	}
	w = S
n:
	x = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(ax|w)<<2)))
	if T == -1 {
		goto f
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == d {
		A = y
		goto g
	}
	k = y
	l = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ay != w) != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != az {
		goto h
	}
	m.StepsLeft = b - 1
	aA = Fn6380(m, l+16, d+16, V)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		A = k
		goto g
	}
h:
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if W == -1 {
		goto f
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != d {
		k = z
		l = X
		goto o
	}
	A = z
g:
	Y = A
p:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aC = *(*int32)(unsafe.Add(a, _consts[154]))
	if aB != aC {
		goto q
	}
	aa = 0
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
e:
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
c:
	G = l0 + 32
	goto i
j:
	e = o
	f = D
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	ak = *(*int32)(unsafe.Add(a, uint32(e+H)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(e+I)))
	*(*int32)(unsafe.Add(a, uint32(f+I))) = J
	*(*int32)(unsafe.Add(a, uint32(f+H))) = ak
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if J&65280 != 0 {
		goto t
	}
u:
	K = 12
	am = *(*int32)(unsafe.Add(a, uint32(e+K)))
	*(*int32)(unsafe.Add(a, uint32(f+K))) = am
	L = 16
	N = e + L
	if N != o+E {
		e = N
		f = f + L
		goto s
	}
	goto b
t:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	goto u
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	m.StepsLeft = b - 1
	an = Fn6034(m, c, s)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto e
	}
	if s == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ap
	h = aq
	t = s << 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(h+4))) = ar
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if Q&65280 != 0 {
		goto w
	}
x:
	v = 16
	g = g + v
	h = h + v
	t = t - v
	goto v
w:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	goto x
m:
	m.StepsLeft = b - 1
	av = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = aw
	goto n
f:
	Y = 0
	goto p
q:
	aa = Z
	goto r
}
func Fn6077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, k, u, d, v, l, e, w, x, n, y, f, z, g int32
	var A, h, B, C, o, p, q, i, j, D, E, r, F, G int32
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = l - 16
	m.StepsLeft = b - 1
	w = Fn6073(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if n&65280 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if g&65280 != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if C != 0 {
		goto c
	}
	o = 3741
	p = g & 255
	if p == 5 {
		goto i
	}
	q = o
j:
	if p == 4 {
		goto k
	}
	i = q
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if D == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i == E {
		goto c
	}
	r = o
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6074(m, F, c, l0+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	k = 2
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	goto h
i:
	q = 3743
	goto j
k:
	i = 3742
	goto l
m:
	r = i
	goto n
}
func Fn6133(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, d, r, s, t, h, u, f, i, v, w, g int32
	var j, x, y, k, e, z, A, B, l int32
	var C int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn698(m, o, 8578509, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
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
	d = *(*int32)(unsafe.Add(a, _consts[155]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = d
	j = w
g:
	if j&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if y&64 != 0 {
		goto j
	}
	k = 262
k:
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto d
f:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C
	B = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(B)
	l = 262
	goto l
e:
	if d == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[155])) = f
	g = f
	j = i
	goto g
m:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	goto n
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto i
j:
	k = 6
	goto k
}
func Fn6136(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn696(m, y, d+32, d+12, d+8)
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
	Fn661(m, D, F, E, C, B)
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
	k = 8463470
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
	Fn697(m, d+12)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	N = 0
	m.StepsLeft = b - 1
	Fn6150(m, N, 8192, 8571877, N)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	if ae != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if O != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
h:
	x = 1
	m.StepsLeft = b - 1
	Fn660(m, x, x)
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
	o = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ar = Fn751(m, e, c)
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
	Fn4466(m, O)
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
	Fn697(m, c)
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
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Fn4458(m, aE, g)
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
	az = Fn6380(m, s+R, t+R, Q)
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
func Fn6147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, j, k, l, n, y, h, o, p, z, A, f, q int32
	var B, e, C, D, E, g, F, G, H, I, J, d, i, r, K, L int32
	var s, N, O, P, t, Q, R int32
	var u, S, T, U int64
	_, _ = C, O
	v = m.G0
	c = v - 32
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if w != 0 {
		goto b
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(x)
	j = *(*int32)(unsafe.Add(a, _consts[159]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	if 511 <= uint32(k-1) {
		goto f
	}
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	n = 16
	y = m.G0
	h = y - n
	m.G0 = h
	m.StepsLeft = b - 1
	o = Fn6245(m, j+n, h+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	p = -1
	if o == p {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	A = Fn6241(m, o, z, 268439553)
	a = m.M
	b = m.StepsLeft
	f = A
i:
	m.G0 = h + 16
	if f == -1 {
		goto c
	}
	q = c + 24
	B = m.G0
	e = B - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	u = 1000000000
	m.StepsLeft = b - 1
	C = Fn6234(m, 0, u, e+8)
	a = m.M
	b = m.StepsLeft
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	T = base.I64_div_u_s(S, u)
	if q != 0 {
		goto j
	}
k:
	m.G0 = e + 16
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	m.StepsLeft = b - 1
	g = Fn1090(m, 8496418, 13, U, D&E&1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8593619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 16
	m.StepsLeft = b - 1
	G = Fn4346(m, c+20, 8429014, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	m.StepsLeft = b - 1
	i = Fn6238(m, f, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto l
	}
m:
	m.G0 = d + 16
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto d
	}
	if s&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	O = Fn6233(m, f)
	a = m.M
	b = m.StepsLeft
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(P)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	if t != 0 {
		goto o
	}
e:
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(R)
	goto b
f:
	l = 420
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[67])) = 44
	f = p
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(q))) = T
	goto k
a:
	m.StepsLeft = b
	return
l:
	if i == 76 {
		goto p
	}
	r = i
q:
	*(*int32)(unsafe.Add(a, _consts[67])) = r
	goto m
p:
	r = 8
	goto q
n:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, k, Z, z, o, A, l, aa, ab, B, ac, ad, ae, C int32
	var D, af, E, p, q, F, d, c, h, G, ag, ah, ai, aj, ak, al int32
	var am, an, f, H, g, ao, I, r, ap, J, s, aq, K, t, ar, L int32
	var u, as, N, v, at, O, P, au, w, Q, av, R, S, n, aw, x int32
	var ax, ay, T, az, U, i, j, aA, V, W, aB, aC, y int32
	X = m.G0
	e = X - 32
	m.G0 = e
	if l1 != 0 {
		goto n
	}
	o = 1073741824
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(A) < uint32(o) {
		C = o
		D = A
		goto c
	}
	l = o
o:
	m.StepsLeft = b - 1
	aa = Fn4890(m, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l5 == 8 {
		goto d
	}
	B = -1
	if aa != B {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[126]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+140)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8568383, e+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = B
e:
	m.G0 = e + 32
	m.StepsLeft = b
	return y
f:
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	p = 8407113
	q = 16
	F = 0
	d = 5381
	c = F
	h = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = q + h
	if 8 <= uint32(G) {
		goto q
	}
	g = p - h
	switch G - 1 {
	case 0:
		goto r
	case 1:
		N = d
		v = g
		goto g
	case 2:
		goto s
	case 3:
		K = d
		t = g
		goto h
	case 4:
		goto t
	case 5:
		I = d
		r = g
		goto i
	case 6:
		goto u
	default:
		w = d
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = *(*int32)(unsafe.Add(a, uint32(E)+12))
	R = Q + (av|w)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto x
	}
	n = S + Q
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != w|-2147483648 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ax != q {
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn6380(m, x+16, p, q)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		T = n
		goto j
	}
b:
	R = n + 12
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8568459, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn327(m, l1, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(k) <= uint32(z) {
		l = k
		goto o
	}
	if k == -1 {
		goto f
	}
	C = k
	D = z
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[164])) = l
	y = 0
	goto e
y:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(az)+20))
	i = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	j = Fn4825(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	W = j + 16
	if i != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+W))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[164])) = aC
	y = V
	goto e
q:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	f = 33
	H = 8
	d = ag + (ah+(ai+(aj+(ak+(al+(am+(an+d*f)*f)*f)*f)*f)*f)*f)*f
	c = c + H
	h = h - H
	goto p
k:
	au = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	w = au + O*33
	goto v
g:
	at = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	O = at + N*33
	P = v + 1
	goto k
l:
	as = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	N = as + L*33
	v = u + 1
	goto g
h:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = ar + K*33
	u = t + 1
	goto l
m:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	K = aq + J*33
	t = s + 1
	goto h
i:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	J = ap + I*33
	s = r + 1
	goto m
u:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	I = ao + d*33
	r = p - h + 1
	goto i
r:
	O = d
	P = g
	goto k
s:
	L = d
	u = g
	goto l
t:
	J = d
	s = g
	goto m
j:
	goto y
x:
	T = 0
	goto j
z:
	base.MemoryCopy(m, W, U+16, i)
	goto A
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn6213(m, e, l1, b+280, b+80, b+240)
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
	E = Fn6213(m, l0, l1, b+280, b+80, b+240)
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
func Fn6224(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, b, r, h, f, s, i, t, g int32
	var c, u, v, w, x, j, d, k, l, n, o, p, y, z, A int64
	q = m.G0
	b = q + -64
	m.G0 = b
	m.StepsLeft = e - 1
	r = m.Wasi_snapshot_preview1.Fd_filestat_get(m, l0, b)
	a = m.M
	e = m.StepsLeft
	h = r & 65535
	if h != 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = h
		g = -1
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = w
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = p
		y = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(y)
		z = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(z)
		A = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (s - 2) & 255
		if 5 < uint32(i) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[173])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn6331(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
		Fn6417(m, a+32, l1, l2, 0, 9222809086901354496)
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
			Fn6417(m, a+16, l, k, 0, 9222809086901354496)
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
			Fn6417(m, a - -64, l1, l2, 0, 32088147345014784)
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
				Fn6417(m, a+48, o, n, 0, 32088147345014784)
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
	Fn6417(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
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
func Fn6335(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(b, _consts[85]))
	if f != 0 {
		goto f
	}
	g = 28076628
	*(*int32)(unsafe.Add(b, _consts[85])) = g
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
	*(*int32)(unsafe.Add(b, _consts[67])) = 25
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
func Fn6336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, X, e, Y, Z, aa, t, u, v, ab, g, k, ac, w, x int32
	var y, z, l, A, n, h, i, j, B, ad, C, D, E, F, c, G int32
	var H, I, ae, J, o, p, K, L, af, N, ag, ah, O, P, Q, ai int32
	var R, S, aj, f, T, U, ak, al, q, V, r, s int32
	_, _ = ag, ai
	W = m.G0
	d = W - 32
	m.G0 = d
	X = 8519534
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if Y == e&255 {
		goto e
	}
	Z = 8519535
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if aa == e&255 {
		h = Z
		i = 3
		goto a
	}
	t = 2
	u = 8519536
	v = e & 255
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if base.B2i32(v == ab)|1 == 0 {
		goto f
	}
	A = u
	n = t
g:
	if n == 0 {
		goto h
	}
	h = A
	i = n
a:
	j = h
	B = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e&255 == ad {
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
	c = Fn6404(m, 1144)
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
	I = Fn6385(m, l1, H)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae == H {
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
	L = Fn6385(m, l1, K)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if af == K {
		goto q
	}
	N = 0
r:
	if N != 0 {
		goto s
	}
	O = e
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
	aj = m.G0
	f = aj - 32
	m.G0 = f
	m.StepsLeft = b - 1
	T = Fn6235(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		q = T
		goto b
	}
	U = 59
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak != 2 {
		q = U
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if al&36 != 0 {
		q = U
		goto b
	}
	V = 1
w:
	m.G0 = f + 32
	if V == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3874
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3875
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3876
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3877
	r = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	if r != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[177])) = c
	s = c
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return s
e:
	h = X
	i = 4
	goto a
f:
	g = u
	k = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	w = ac ^ v*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		h = g
		i = k
		goto a
	}
	y = 4
	z = g + y
	l = k - y
	if 3 < uint32(l) {
		g = z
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
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	s = 0
	goto c
m:
	J = I
	goto n
o:
	if e == 114 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	ag = Fn6219(m, l0, 2, d+16)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ah
	goto t
u:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn6219(m, l0, 3, P)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = Q | 1
	m.StepsLeft = b - 1
	ai = Fn6219(m, l0, 4, d)
	a = m.M
	b = m.StepsLeft
	goto D
b:
	*(*int32)(unsafe.Add(a, _consts[67])) = q
	V = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = c
	goto y
}
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = Fn678(m, s, z)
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
	Fn661(m, n, l, i, j, k)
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
	ac = Fn707(m, l1, ab)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	P = 0
	m.StepsLeft = a - 1
	af = Fn1107(m, ae-8, p, q, P, o, P)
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
	Fn4547(m, l1)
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
	Fn660(m, 0, 2)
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
	O = *(*int32)(unsafe.Add(b, _consts[40]))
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
	c = *(*int32)(unsafe.Add(b, _consts[40]))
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
func Fn6456(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn661(m, h, g, 0, j, i)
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
	Fn2953(m)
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
	Q = Fn3032(m, f, l2, 2, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	m.StepsLeft = b - 1
	Fn2956(m, f)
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
	Fn660(m, l, l)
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
	I = Fn685(m, e, c+12, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[71]))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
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
	O = Fn3032(m, f, l2, v, v)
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
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, e, n, o, p, c, q, r, s, i, j, t, u, v, w int32
	var x, y, z, A, B, C, D, d, E, F, f int32
	var g, G, k float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 3 {
		goto f
	}
	if uint32(e) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 3 {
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
	d = l2
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = d
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = F
d:
	m.StepsLeft = b
	return f + 28
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+n)+8)) = l3
	f = l1
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = l2
	if e != 0 {
		f = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto p
	}
e:
	m.StepsLeft = b
	return 0
a:
	d = l3
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto h
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x == 0 {
		goto b
	}
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	if j == 0 {
		d = l2
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	d = l2
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto q
	}
	k = g
r:
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)))
	k = G
	goto r
}
