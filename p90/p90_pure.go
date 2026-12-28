package p90

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p84"
	"math"
	"unsafe"
)

func Fn518(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, j, D, E, F, G, H, k, l, I, J, n, o, p int32
	var K, q, f, r, L, s, N, t, i, O, u, P, c, Q, R, S int32
	var d, T, v, U, V, w, W, X, Y, e, Z, x, aa, ab, ac, ad int32
	var y, ae, af, ag, ah, ai, z, aj, ak, g, al, am, an, A, ao, ap int32
	var aq, ar int32
	var as, at int64
	_, _, _, _ = S, U, ai, am
	if l0 != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n == 0 {
		goto i
	}
	o = n
j:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto k
	}
	f = o
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L == 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if N == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	*(*int32)(unsafe.Add(a, uint32(f))) = 57624192
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn4519(m, 16, 8700477, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if O == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(u == 57529452)|base.B2i32(u == 57529784) != 0 {
		goto e
	}
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if R == 57529452 {
		goto f
	}
	S = 57624184
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	as = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = as
	v = c + 32
	m.StepsLeft = b - 1
	U = Fn432(m, 57624080, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = w
	m.StepsLeft = b - 1
	W = Fn3255(m, w, v, c, 1, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = d
c:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if ah != 0 {
		goto f
	}
	ai = 57624080
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if z <= 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	g = aj + ak*(z-1)
p:
	if g != 0 {
		at = *(*int64)(unsafe.Add(a, uint32(g)))
		al = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, _consts[4])) = al
		*(*int64)(unsafe.Add(a, _consts[5])) = at
		am = 57624080
		an = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, _consts[6])) = an - 1
	}
f:
	m.G0 = c + 48
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn519(m, A, 1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t == 0 {
		goto m
	}
	i = t
	goto d
h:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn515(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		o = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if l == I {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if l != J {
		i = l0
		goto d
	}
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if B == 57529452 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn515(m, l0, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	m.StepsLeft = b
	return
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn4422(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q == 0 {
		goto b
	}
	f = q
	goto l
e:
	m.StepsLeft = b - 1
	Fn519(m, i, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4508(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto t
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4683(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4683(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	goto u
w:
	m.StepsLeft = b - 1
	Fn4422(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
v:
	m.StepsLeft = b - 1
	Fn4422(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
o:
	g = 0
	goto p
}
func Fn1258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, k, f, aG, F, G, u, v, H, I, aH, aI, J, l int32
	var K, n, L, aJ, N, O, P, Q, aK, aL, R, aM, aN, aO, aP, aQ int32
	var S, g, T, U, V, o, h, aR, W, X, w, x, Y, Z, aS, aT int32
	var aa, p, ab, q, ac, aU, ad, ae, af, aV, ag, aW, aX, ah, aY, aZ int32
	var a0, ai, i, aj, ak, al, r, j, a1, am, an, y, z, ao, ap, a2 int32
	var a3, aq, s, ar, t, as, a4, at, au, av, a5, aw, a6, a7, ax, a8 int32
	var a9, ba, ay, A, d, bb, B, bc, bd, be, az, bf, bg, bh, bi, C int32
	var bj, aA, aB, aC, aD, aE, aF, c int32
	m.StepsLeft = b - 1
	e = Fn4554(m, l1, 8433670, 5)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 8 {
		goto h
	}
	S = D
i:
	if S != 1 {
		goto b
	}
j:
	m.StepsLeft = b - 1
	g = Fn4554(m, l1, 8747366, 3)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 8 {
		goto k
	}
	ai = T
l:
	if ai != 1 {
		goto b
	}
m:
	m.StepsLeft = b - 1
	i = Fn4554(m, l1, 8441852, 7)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj == 8 {
		goto n
	}
	ay = aj
o:
	if ay != 1 {
		goto b
	}
p:
	m.StepsLeft = b - 1
	A = Fn4554(m, l1, 8624500, 8)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto b
	}
	d = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bb != 8 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	if bc != bd {
		c = d
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B-8))))
	if be != 1 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az != 0 {
		goto q
	}
g:
	bg = *(*int32)(unsafe.Add(a, uint32(B-16)))
	m.StepsLeft = b - 1
	bh = Fn1001(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bh
	m.StepsLeft = b - 1
	C = Fn4554(m, l1, 8510508, 11)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		c = d
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bj != 4 {
		c = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA
	m.StepsLeft = b - 1
	aB = Fn4554(m, l1, 8677350, 18)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		c = d
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if aC&254 != 2 {
		c = d
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(base.B2i32(aC == 3))
	m.StepsLeft = b - 1
	aD = Fn4554(m, l1, 8677382, 16)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		c = d
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if aE&254 != 2 {
		c = d
		goto a
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(base.B2i32(aE == 3))
	c = aF
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	if k != f {
		goto r
	}
	N = E
s:
	O = N - 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		c = 0
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto t
	}
	R = P
u:
	m.StepsLeft = b - 1
	aM = Fn998(m, R)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	goto j
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	S = aQ
	goto i
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aG&1 != 0 {
		goto w
	}
	J = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(l == f)
	if l == f {
		n = K
		goto d
	}
	if l != 0 {
		J = l
		goto x
	}
	n = K
d:
	L = n
y:
	if L == 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	N = aJ
	goto s
w:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto z
	}
	G = F + 1
	u = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = G - 1
	H = 0
	I = base.B2i32(v != H)
	if v == H {
		n = I
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+u)))
	if aI != f {
		G = v
		u = u + 4
		goto A
	}
	n = I
	goto d
z:
	L = 0
	goto y
t:
	m.StepsLeft = b - 1
	Fn996(m, Q)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(O)))
		R = aL
		goto u
	}
c:
	m.StepsLeft = b
	return 0
k:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(V)+16))
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	if o != h {
		goto B
	}
	ad = V
C:
	ae = ad - 8
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		c = U
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aV == 0 {
		c = U
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag != 0 {
		goto D
	}
	ah = af
E:
	m.StepsLeft = b - 1
	aY = Fn998(m, ah)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	goto m
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	ai = a0
	goto l
B:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aR&1 != 0 {
		goto G
	}
	aa = o
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(p == h)
	if p == h {
		q = ab
		goto e
	}
	if p != 0 {
		aa = p
		goto H
	}
	q = ab
e:
	ac = q
I:
	if ac == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aU
	goto C
G:
	W = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if W == 0 {
		goto J
	}
	X = W + 1
	w = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = X - 1
	Y = 0
	Z = base.B2i32(x != Y)
	if x == Y {
		q = Z
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+288))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+w)))
	if aT != h {
		X = x
		w = w + 4
		goto K
	}
	q = Z
	goto e
J:
	ac = 0
	goto I
D:
	m.StepsLeft = b - 1
	Fn996(m, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = aX
	goto E
n:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(al)+16))
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	if r != j {
		goto L
	}
	at = al
M:
	au = at - 8
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		c = ak
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a5 == 0 {
		c = ak
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != 0 {
		goto N
	}
	ax = av
O:
	m.StepsLeft = b - 1
	a8 = Fn998(m, ax)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto p
P:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ay = ba
	goto o
L:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if a1&1 != 0 {
		goto Q
	}
	aq = r
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(s == j)
	if s == j {
		t = ar
		goto f
	}
	if s != 0 {
		aq = s
		goto R
	}
	t = ar
f:
	as = t
S:
	if as == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	at = a4
	goto M
Q:
	am = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if am == 0 {
		goto T
	}
	an = am + 1
	y = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = an - 1
	ao = 0
	ap = base.B2i32(z != ao)
	if z == ao {
		t = ap
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+288))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+y)))
	if a3 != j {
		an = z
		y = y + 4
		goto U
	}
	t = ap
	goto f
T:
	as = 0
	goto S
N:
	m.StepsLeft = b - 1
	Fn996(m, aw)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = a7
	goto O
q:
	m.StepsLeft = b - 1
	Fn1000(m, az)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, T, c, z, A, s, B, C, k, D, E, F, t, l, d, U int32
	var n, G, H, I, V, u, e, f, W, J, v, X, K, i, L, Y int32
	var N, w, g, h, o, j, O, Z, p, q, aa, r, x, ab, ac, ad int32
	var P, ae, af, Q, ag int32
	var R, S int64
	_ = V
	y = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	z = 31
	A = l0 >> (uint(z) % 32)
	s = l0 ^ A - A
	B = int32(uint32(l0) >> (uint(z) % 32))
	if y <= l1 {
		goto g
	}
	C = 0
	if uint32(l1) < 4294967287 {
		t = C
		l = C
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(9700256-l1<<2)))
	D = base.I32_div_u_s(s, k)
	E = (D + base.B2i32(uint32(int32(uint32(k)>>1)) <= uint32(s-k*D))) * k
	if E != 0 {
		goto h
	}
	F = 0
i:
	t = E
	l = F
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	m.StepsLeft = b - 1
	d = Fn4500(m, 0, 8420451, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l4 != 0 {
		goto j
	}
	H = n
k:
	I = H + l
	V = base.B2i32(l1 <= 0)
	if l1 <= 0 {
		e = I
		goto d
	}
	u = l1 + I
	if l2 == 0 {
		e = u
		goto d
	}
	S = base.I64_extend_i32_u(u) + base.I64_extend_i32_u(l3)
	if 4294967296 <= uint64(S) {
		goto l
	}
	e = base.I32_wrap_i64(S)
d:
	m.StepsLeft = b - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = e + f
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(J)
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1 <= 0 {
		w = v + 15
		goto e
	}
	K = 0
	i = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = i + v
	if i != K-l1 {
		goto n
	}
	if l2 == 0 {
		w = L + 15
		goto e
	}
	N = f + (e - l3) + i
	if l3 != 0 {
		goto o
	}
p:
	w = N + 15
e:
	g = w
	h = X + 15
	o = y
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = j + g
	if j+h < 16 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j+(h+d)))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Z)
	p = j - 1
	if l4 == 0 {
		j = p
		goto q
	}
	q = o + 1
	aa = base.I32_rem_u_s(q, int32(3))
	r = p + h
	if aa|base.B2i32(r == 15) != 0 {
		g = p + g
		h = r
		o = q
		goto b
	}
	x = g + (0 - l5) + p
	if l5 == 0 {
		g = x
		h = r
		o = q
		goto b
	}
	base.MemoryCopy(m, x+1, l4, l5)
	g = x
	h = r
	o = q
	goto b
g:
	t = s
	l = B
	goto c
h:
	F = B
	goto i
a:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 8647290
	m.StepsLeft = b - 1
	Fn4519(m, Q, 8982844, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8647290
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8982844, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = base.I32_div_u_s(n-1, int32(3))
	R = base.I64_extend_i32_u(n) + base.I64_extend_i32_u(G)*base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(R) {
		goto s
	}
	H = base.I32_wrap_i64(R)
	goto k
n:
	Y = 48
	*(*uint8)(unsafe.Add(a, uint32(L+15))) = uint8(Y)
	i = i - 1
	goto m
o:
	base.MemoryCopy(m, N+16, l2, l3)
	goto p
r:
	if l != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
t:
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ab)
	goto u
}
func Fn1637(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Y, g, n, x, Z, o, aa, ab, y, z, ac, j, A, B, p int32
	var ad, ae, C, af, ag, q, ah, ai, D, E, aj, r, ak, c, k, e int32
	var al, d, h, am, F, s, t, an, G, u, H, f, ao, I, J, l int32
	var i, K, v, L, N, ap, aq, O, P, Q, R, S, T, U, V, W int32
	var X, ar int32
	w = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 76
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto f
	}
	o = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto g
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn708(m, o, y)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z == 0 {
		P = o
		Q = y
		goto d
	}
	j = z
h:
	A = 2
	B = 9076799
	if n == 1 {
		c = A
		k = B
		goto c
	}
	p = l0 - -64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 4 {
		goto i
	}
	C = 2
	m.StepsLeft = b - 1
	af = Fn715(m, p, g+12, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	R = 9
	S = p
	T = C
j:
	U = R
	V = S
	W = T
	X = 0
k:
	m.StepsLeft = b - 1
	Fn691(m, U, W, 0, X, V)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	x = 1
	m.StepsLeft = b - 1
	Fn690(m, x, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		R = x
		S = w
		T = w
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	U = 9
	V = P
	W = Q
	X = 4
	goto k
g:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	j = ab
	goto h
c:
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e <= 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(d) < uint32(e) {
		goto m
	}
	G = base.I32_div_u_s(d, e)
	u = G * e
	H = G + base.B2i32(d != u)
	m.StepsLeft = b - 1
	f = Fn5046(m, H, c, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H*c + d
	I = 16
	J = j + I
	l = J
	i = f + I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(J+d-e+1) {
		goto o
	}
	if d != u {
		goto p
	}
	N = i
q:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq&64 != 0 {
		goto r
	}
	O = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto b
e:
	if n != 3 {
		c = A
		k = B
		goto c
	}
	q = l0 + 80
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 6 {
		goto t
	}
	D = 3
	m.StepsLeft = b - 1
	E = Fn708(m, q, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if E == 0 {
		P = q
		Q = D
		goto d
	}
	r = E
u:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = ak
	k = r + 16
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	goto e
t:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ai
	goto u
l:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8973360, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	h = Fn5046(m, d, 1, c&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	F = d + c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	s = h + 16
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if t != 0 {
		goto v
	}
w:
	if c != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(s+F))) = uint8(an)
	goto b
v:
	base.MemoryCopy(m, s, j+16, t)
	goto w
x:
	base.MemoryCopy(m, s+t, k, c)
	goto y
o:
	if e != 0 {
		goto z
	}
A:
	K = e + i
	if c != 0 {
		goto B
	}
C:
	l = l + e
	i = c + K
	goto n
z:
	base.MemoryCopy(m, i, l, e)
	goto A
B:
	base.MemoryCopy(m, K, k, c)
	goto C
p:
	v = d - u
	if v != 0 {
		goto D
	}
E:
	L = v + i
	if c != 0 {
		goto F
	}
G:
	N = L + c
	goto q
D:
	base.MemoryCopy(m, i, l, v)
	goto E
F:
	base.MemoryCopy(m, L, k, c)
	goto G
r:
	O = 6
	goto s
}
func Fn2067(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, u, l, v, w, x, y, n, ad, ae, b int32
	var c, z, af, A, ag, B, ah, C, ai, D, aj, E, ak, F, al, G int32
	var am, H, an, ao, ap, aq, ar, as, at, au, I, f, g, h, J, K int32
	var av, i, L, j, N, d, O, aw, P, Q, ax, R, S, ay, T, U int32
	var V, az, k, W, aA, X, aB, Y, aC, Z, aD, aa, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, ab, ac int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	q = 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	s = 16
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	u = 24
	l = o | (p<<(uint(q)%32) | r<<(uint(s)%32) | t<<(uint(u)%32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = v | (w<<(uint(q)%32) | x<<(uint(s)%32) | y<<(uint(u)%32))
	if l|n == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if n != ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if l == ae {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = n
	b = 1
	c = 508
	z = o << (uint(b) % 32) & c
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	A = p << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	B = r << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	C = t << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	D = v << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	E = w << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	F = x << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	G = y << (uint(b) % 32) & c
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	H = af | (ag | (ah | (ai | (aj | (ak | (al | am))))))
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	au = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	I = an | (ao | (ap | (aq | (ar | (as | (at | au))))))
	f = -16
	g = l1 + 76
	h = l1 + 264
	J = 0
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if f != 0 {
		K = -64
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
		i = J + av
		L = 28 - i
		j = int32(int64(int32(uint32(I)>>(uint(L)%32))) | int64(I<<(uint(i)%32)))
		N = 12
		d = 508
		O = int32(uint32(j)>>(uint(N)%32)) & d
		aw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
		P = 19
		Q = int32(uint32(j)>>(uint(P)%32)) & d
		ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
		R = 5
		S = int32(uint32(j)>>(uint(R)%32)) & d
		ay = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
		T = 127
		U = 2
		V = j & T << (uint(U) % 32)
		az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
		k = int32(int64(H<<(uint(i)%32)) | int64(int32(uint32(H)>>(uint(L)%32))))
		W = int32(uint32(k)>>(uint(P)%32)) & d
		aA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
		X = int32(uint32(k)>>(uint(N)%32)) & d
		aB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
		Y = int32(uint32(k)>>(uint(R)%32)) & d
		aC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
		Z = k & T << (uint(U) % 32)
		aD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
		aa = aw | ax | ay | az | aA | aB | aC | aD
		*(*int32)(unsafe.Add(a, uint32(g+K))) = aa
		*(*int32)(unsafe.Add(a, uint32(h+K))) = aa
		aE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[38])))
		aF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
		aG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
		aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
		aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
		aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[43])))
		aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
		aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
		ab = aE | (aF | (aG | (aH | (aI | (aJ | (aK | aL))))))
		*(*int32)(unsafe.Add(a, uint32(g))) = ab
		*(*int32)(unsafe.Add(a, uint32(h))) = ab
		ac = 4
		f = f + 1
		g = g + ac
		h = h - ac
		J = i
		goto c
	}
b:
	m.StepsLeft = e
	return
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, p, q, r, k, G, s, H, I, t, f, b, h, l, J, K int32
	var u, v, L, w, x, N, i, n, O, P, y, Q, z, R, c, S int32
	var g, o, A, T, B, C, D, U, d, E, F int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	b = f & 255
	if 0 <= f {
		E = b
		goto f
	}
	if uint32(f) <= 4294967263 {
		goto h
	}
	if uint32(f) <= 4294967279 {
		goto i
	}
	if 4294967284 < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 7
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == i {
		goto j
	}
	switch b - 240 {
	case 0:
		goto k
	default:
		c = 3
	case 4:
		goto l
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = S
	o = c
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(l2) <= uint32(g) {
		goto n
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -64 <= A {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A&63 | T<<6
	B = 1
	C = g + B
	D = o - B
	if D != 0 {
		g = C
		o = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = e
	return U
d:
	m.StepsLeft = e
	return 2097151
a:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(F)
	goto d
f:
	m.StepsLeft = e
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	E = 3145727
	goto f
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q == p {
		c = j
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(k) < uint32(q) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(G) < uint32(k) {
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + s
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k&63 | I<<6
	c = j - s
	goto c
h:
	if uint32(f) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 31
	c = 1
	goto c
e:
	c = 2
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 15
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == h {
		goto p
	}
	if b != 237 {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -97 < w {
		goto a
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + x
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w&31 | N<<6
	c = x
	goto c
p:
	l = 2
	if b == 237 {
		K = 40832
		*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(K)
		d = l
		goto b
	}
	if b != 224 {
		d = l
		goto b
	}
	J = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(J)
	d = l
	goto b
q:
	if b != 224 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((u - -64)&255) < 224 {
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | L<<6
	c = v
	goto c
j:
	n = 3
	switch b - 240 {
	case 0:
		goto r
	default:
		d = n
		goto b
	case 4:
	}
	P = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(P)
	d = n
	goto b
r:
	O = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(O)
	d = n
	goto b
l:
	z = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -113 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z&15 | R<<6
	goto e
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((y - -64)&255) < 208 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y&63 | Q<<6
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	d = o
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto a
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, g, l, D, n, E, j, F, o, p, G, q, H, h, r int32
	var s, I, t, u, v, w, x, y, J, z, c, k, K, d, L, A int32
	var N, e, f, O, B, P int32
	i = 0
	C = m.G0
	g = C + -64
	m.G0 = g
	l = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != l {
		goto f
	}
	j = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q != 0 {
		h = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, 12))
	z = 0
	c = H
h:
	k = z + 16
	if 256 <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 52
	m.StepsLeft = b - 1
	e = Fn24553(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = f + 16
	if e != 0 {
		goto j
	}
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
c:
	m.G0 = g - -64
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn691(m, v, w, 0, y, x)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
f:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		v = l
		w = i
		x = i
		y = i
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	v = 9
	w = t
	x = j
	y = u
	goto d
b:
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	I = Fn24553(m, h+r)
	a = m.M
	b = m.StepsLeft
	if s == I {
		z = h
		c = s
		goto h
	}
	t = 1
	u = r
	goto e
g:
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, j, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto b
	}
	t = o
	u = 16
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 255
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8484342, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+A))) = uint8(N)
	goto c
l:
	base.MemoryCopy(m, A, k, c)
	goto m
j:
	base.MemoryCopy(m, B, k, e)
	goto k
}
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ak, e, t, al, D, am, an, u, ao, ap, aq, ar, E, F, G int32
	var H, v, h, as, at, I, J, au, K, L, w, av, N, O, aw, ax int32
	var l, n, o, p, ay, az, q, x, y, z, i, P, Q, aA, R, S int32
	var T, aB, U, V, A, W, X, aC, Y, Z, aa, aD, ab, ac, ad, aE int32
	var ae, af, B, r, ag, ah, aF, c, aG, f, aH, aI, aJ, aK, ai, aL int32
	var s, aM, aN, d, aO, g, aP, aQ, aR, aS, aj, aT, j, aU, C, aV int32
	var aW, aX int32
	k = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(t-5) <= 4294967292 {
		goto l
	}
	D = l1 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if am == 9 {
		goto m
	}
n:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if F != 0 {
		goto o
	}
	G = 9
p:
	if F != 0 {
		goto q
	}
	H = 14
r:
	l = G
	n = D
	o = E
	p = H
c:
	m.StepsLeft = b - 1
	Fn691(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	ag = K + 16
	ah = 0
	if B&1 == ah {
		s = ah
		goto e
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	m.StepsLeft = b - 1
	c = Fn1403(m, ag, r, aF&1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	f = h + 8
	if l0 != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	s = c
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aM&2 != 0 {
		goto w
	}
	if s == 0 {
		goto x
	}
	j = s
f:
	aU = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	C = Fn98(m, j, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = C
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	goto b
g:
	i = h + 66
	P = 114
	m.StepsLeft = b - 1
	Q = Fn24545(m, i, P)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aA == P {
		goto y
	}
	R = 0
z:
	if R == 0 {
		goto A
	}
B:
	V = y | 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	A = V
C:
	W = 119
	m.StepsLeft = b - 1
	X = Fn24545(m, i, W)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aC == W {
		goto D
	}
	Y = 0
E:
	if Y != 0 {
		goto h
	}
	Z = 43
	m.StepsLeft = b - 1
	aa = Fn24545(m, i, Z)
	a = m.M
	b = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aD == Z {
		goto F
	}
	ab = 0
G:
	if ab != 0 {
		goto h
	}
	ac = 97
	m.StepsLeft = b - 1
	ad = Fn24545(m, i, ac)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == ac {
		goto H
	}
	ae = 0
I:
	if ae == 0 {
		B = A
		r = z
		goto d
	}
h:
	af = A | 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	B = af
	r = z
	goto d
i:
	if t == 4 {
		goto J
	}
	x = 0
K:
	if q&3 != 0 {
		B = q
		r = x
		goto d
	}
	y = q
	z = x
	goto g
L:
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = az
	goto i
l:
	m.StepsLeft = b - 1
	Fn690(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		l = 1
		n = k
		o = k
		p = k
		goto c
	}
a:
	m.StepsLeft = b
	return
j:
	v = l1 - -64
	h = *(*int32)(unsafe.Add(a, uint32(u)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if as == 6 {
		goto M
	}
	I = 2
	m.StepsLeft = b - 1
	J = Fn708(m, v, I)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto k
	}
	l = 9
	n = v
	o = I
	p = 4
	goto c
m:
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if an == ao {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ap == aq {
		goto j
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8734676, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto n
o:
	G = E
	goto p
q:
	H = 0
	goto r
k:
	if t == 2 {
		goto N
	}
	w = l1 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if av == 4 {
		goto O
	}
	O = 3
	m.StepsLeft = b - 1
	aw = Fn715(m, w, e+12, O)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto L
	}
	l = 9
	n = w
	o = O
	p = 0
	goto c
M:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	K = at
	goto k
N:
	L = 0
	y = L
	z = L
	goto g
O:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	q = N
	goto i
J:
	x = l1 + 96
	goto K
y:
	R = Q
	goto z
A:
	S = 43
	m.StepsLeft = b - 1
	T = Fn24545(m, i, S)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aB == S {
		goto P
	}
	U = 0
Q:
	if U == 0 {
		A = y
		goto C
	}
	goto B
P:
	U = T
	goto Q
D:
	Y = X
	goto E
F:
	ab = aa
	goto G
H:
	ae = ad
	goto I
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
t:
	m.StepsLeft = b - 1
	aH = Fn1408(m, f, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		s = c
		goto e
	}
	m.StepsLeft = b - 1
	Fn1411(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = c
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
w:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	m.StepsLeft = b - 1
	d = Fn1403(m, ag, r, aN&1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto R
	}
	g = h + 24
	if l0 != 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	j = d
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
S:
	m.StepsLeft = b - 1
	aP = Fn1408(m, g, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		j = d
		goto f
	}
	m.StepsLeft = b - 1
	Fn1411(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = d
	goto U
}
func Fn2972(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, c, o, U, u, V, W, p, X, Y, Z, aa, v, w, x int32
	var y, q, d, ab, z, A, B, ac, j, r, ad, ae, C, D, E, af int32
	var ag, k, F, G, H, ah, s, ai, aj, ak, al, am, I, J, K, e int32
	var f, g, h, an, l, n, ao, ap, L, N, O, P, aq, ar, Q, as int32
	var at, au, t, av, aw, R, S, ax, ay, az, aA, aB, aC int32
	i = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-5) <= 4294967292 {
		goto l
	}
	u = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 9 {
		goto m
	}
n:
	v = 1
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 0 {
		goto o
	}
	x = 9
p:
	if w != 0 {
		goto q
	}
	y = 14
r:
	e = x
	f = y
	g = u
	h = v
c:
	m.StepsLeft = b - 1
	Fn691(m, e, h, 0, f, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3102(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if n == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if N == 0 {
		goto f
	}
	O = 8617986
	P = 8743090
	aq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	ar = Fn24553(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn4554(m, aq, O, ar)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	at = Fn24553(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn4554(m, as, P, at)
	a = m.M
	b = m.StepsLeft
	t = au
u:
	if t != 0 {
		goto v
	}
f:
	m.StepsLeft = b - 1
	Fn3105(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn698(m, 3, 8574934, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn690(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		e = 1
		f = i
		g = i
		h = i
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	q = 1
	d = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ab - 2 {
	case 0:
		goto w
	case 1:
		j = q
		goto h
	default:
	}
	z = 2
	A = l0 - -64
	m.StepsLeft = b - 1
	B = Fn712(m, A, z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B == 2 {
		goto x
	}
	j = base.B2i32(B != 0)
h:
	if o == 2 {
		goto y
	}
	r = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ad - 1 {
	case 0:
		C = 0
		D = q
		goto i
	default:
	case 3:
		goto z
	}
	E = 3
	m.StepsLeft = b - 1
	af = Fn715(m, r, c+12, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto A
	}
	k = 0
B:
	F = 0
	if o != 4 {
		l = F
		n = k
		goto d
	}
	G = l0 + 96
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if H != 9 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ah != ai {
		goto D
	}
E:
	al = *(*int32)(unsafe.Add(a, uint32(s)+16))
	l = al
	n = k
	goto d
m:
	W = *(*int32)(unsafe.Add(a, _consts[48]))
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == X {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[49]))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Y == Z {
		goto g
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8734676, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	x = v
	goto p
q:
	y = 0
	goto r
w:
	j = 0
	goto h
x:
	e = 9
	f = z
	g = A
	h = 2
	goto c
y:
	l = 0
	n = q
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	k = D
	goto B
z:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	C = ae
	D = 0
	goto i
A:
	e = 9
	f = 1
	g = r
	h = E
	goto c
j:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if I != 0 {
		goto F
	}
	J = 9
G:
	if I != 0 {
		goto H
	}
	K = 15
I:
	e = J
	f = K
	g = G
	h = 4
	goto c
C:
	if H != 1 {
		goto j
	}
	l = F
	n = k
	goto d
J:
	m.StepsLeft = b - 1
	Fn697(m, 4, 8734676, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
D:
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aj != ak {
		goto J
	}
	goto E
F:
	J = 1
	goto G
H:
	K = 0
	goto I
e:
	m.StepsLeft = b - 1
	aA = Fn839(m, d, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3105(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	switch aA + 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	m.StepsLeft = b - 1
	ax = Fn838(m, d, S, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 <= ax {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3105(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = ap
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	S = R
	goto k
t:
	t = 0
	goto u
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, P, h, f, Q, z, R, A, S, T, o, U, V, r, W, B int32
	var X, C, Y, Z, aa, ab, D, ac, ad, s, ae, E, af, F, ag, ah int32
	var ai, aj, p, ak, t, al, am, an, u, ao, ap, aq, ar, g, v, w int32
	var i, G, as, at, H, au, av, j, I, q, aw, ax, ay, J, az, k int32
	var aA, x, aB, K, aC, L, aD, aE, e, l, n, y, aF, N, aG, aH int32
	var aI, O, aJ, aK, c int32
	d = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	switch Q {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l4+ai)))
	p = aj
m:
	if f != 1 {
		g = p
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	t = ak + l1
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al != p {
		u = p
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+4)))
	an = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	c = am
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
c:
	y = 0
	if e == y {
		c = y
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aF != 0 {
		goto n
	}
	switch l2 - 3 {
	case 0, 2:
		c = y
		goto a
	default:
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	if n == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH&2 != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	O = aI + l1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ+l1+8))) = aK
g:
	c = e
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if w&6|base.B2i32(w == 8) == 0 {
		goto o
	}
	i = l4 + v
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 6 {
		goto i
	}
	if base.B2i32(f != 8)|G == 0 {
		goto p
	}
j:
	m.StepsLeft = b - 1
	H = Fn4725(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	j = H
	I = H
q:
	m.StepsLeft = b - 1
	q = Fn4484(m, g, I, l2, h+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
e:
	k = 0
	if f&6 == k {
		e = q
		l = g
		n = k
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	x = l4 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aB == 0 {
		e = q
		l = g
		n = k
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aC - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		e = q
		l = g
		n = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4699(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	e = q
	l = g
	n = k
	goto c
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	aq = Fn4484(m, u, ap, l2, h+12)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = aq
	l = u
	n = 1
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	D = Fn3269(m, 0, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if D != 0 {
		p = D
		goto m
	}
	if f&6 == 0 {
		c = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = l4 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ae == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	F = af - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4699(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = d
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 1 {
		goto r
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	o = Fn3272(m, S, T, 512)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if o == 0 {
		goto t
	}
	if f == 1 {
		u = o
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(aa+l1))) = o
	g = o
	goto d
r:
	R = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	A = *(*int32)(unsafe.Add(a, uint32(R+l1)))
	if A != 0 {
		g = A
		goto d
	}
	goto s
b:
	m.StepsLeft = b
	return 0
t:
	if f&6 == 0 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = l4 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if W == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	C = X - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4699(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
	goto a
i:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 0
	I = av
	goto q
o:
	if w != 1 {
		i = 0
		goto h
	}
	i = v
	goto h
p:
	m.StepsLeft = b - 1
	Fn3323(m, v, l4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if at == 6 {
		goto i
	}
	goto j
	goto j
}
func Fn3347(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, j, e, F, G, k, H, I, J, g, K, f, l, L, N int32
	var n, O, P, Q, o, t, p, u, R, v, S, T, w, q, U, r int32
	var V, W, c, x, X, Y, Z, y, aa, ab, ac, ad, z, ae, i, af int32
	var A, h, ag, ah, B, ai, aj, ak, al, am, an, d, s, ao, ap, aq int32
	var C, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	_, _, _, _, _ = an, as, au, ay, aA
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 0
	e = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		g = j
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F == 8 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = J
	goto k
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = R + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 1 {
		goto o
	}
	w = v
p:
	q = w << 4
	U = *(*int32)(unsafe.Add(a, _consts[50]))
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(U-r) < uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = r + q
	c = r
	x = p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if X != 0 {
		goto s
	}
	y = 57623672
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != 0 {
		h = z
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn5032(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if A == 0 {
		h = i
		goto e
	}
	base.MemoryFill(m, i, int32(0), A)
	h = i
e:
	if h&1 != 0 {
		goto w
	}
	B = h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	if ai != -1 {
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if am&4 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = c
	goto j
B:
	if g != 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	f = K
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if L == 8 {
		goto E
	}
	if l != 0 {
		o = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto F
	}
G:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = Q
	goto D
b:
	goto B
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = G
	goto b
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 1 {
		g = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I != 0 {
		g = j
		goto b
	}
	goto n
C:
	p = 1245960
	u = g
	goto d
g:
	p = 1245184
	u = t
	goto d
f:
	t = 0
	goto g
H:
	t = o
	goto g
c:
	goto H
E:
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = N
	goto c
F:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != 0 {
		o = 0
		goto c
	}
	goto G
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = T + v
	goto p
q:
	m.StepsLeft = b - 1
	V = Fn3278(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		c = V
		x = p | 262144
		goto r
	}
a:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Y = Fn3274(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Y
	goto t
u:
	m.StepsLeft = b - 1
	Fn3275(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, _consts[54]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h)))
	B = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn162(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto z
A:
	an = 57623816
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[51])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[50])) = ap
	*(*int32)(unsafe.Add(a, _consts[55])) = s
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = aq - d
	if C == 16384 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, _consts[56]))
	if 31 < uint32(aw) {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	if C == ax {
		ay = 57624924
		az = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
		*(*int32)(unsafe.Add(a, _consts[58])) = d
		aA = 57624928
		aB = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, _consts[56])) = aB + 1
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b
	return
I:
	ar = *(*int32)(unsafe.Add(a, _consts[59]))
	if 31 < uint32(ar) {
		goto h
	}
	as = 57624932
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	au = 57624936
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = av + 1
	m.StepsLeft = b
	return
}
func Fn3587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, v, w, x, y, o, d, L, z, N, A, O, P, Q, c int32
	var R, S, T, U, V, B, W, X, Y, g, e, Z, C, aa, ab, ac int32
	var ad, h, ae, j, af, k, p, D, ag, ah, f, ai, q, E, aj, ak int32
	var l, al, am, an, ao, n, ap, r, aq, ar, s, F, as, at, au, t int32
	var av, G, aw, H, ax, ay, az, aA, u, aB, I, aC, J, aD, aE, aF int32
	var aG, aH int32
	_ = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch v - 7 {
	case 0:
		g = i
		goto f
	default:
		o = v
		d = i
	case 3:
		goto j
	}
k:
	if o == 8 {
		goto l
	}
	if uint32(o) <= 2 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3581(m, d, X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if az&6 == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aB == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4699(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+8)) = 1
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aH + 56
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3582(m, h, ae, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto n
	}
	if p != 8 {
		goto o
	}
	D = l0 + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ag != 0 {
		f = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3323(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 57623504
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ai != 10 {
		l = j
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	E = q + 8
	aj = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aj == 0 {
		l = E
		goto h
	}
	m.StepsLeft = b - 1
	Fn3573(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = E
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ar
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if F&65280 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4699(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Z) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	C = Fn4586(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		h = C
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac - 1
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ad
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		g = x
		goto f
	}
	o = y
	d = x
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if N == 1 {
		goto r
	}
	A = 0
s:
	m.StepsLeft = b - 1
	Fn3580(m, L, z+A, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
r:
	A = 16
	goto s
a:
	m.StepsLeft = b
	return 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	c = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if S != 2 {
		h = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	m.StepsLeft = b - 1
	Fn3305(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	B = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4618(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
t:
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto u
q:
	h = e
	goto c
n:
	f = l0 + k
	goto d
o:
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
h:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[61])))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = l
	goto p
}
func Fn3601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, d, J, w, x, K, L, g, i, j, l, y, N, O, c int32
	var z, A, P, B, n, Q, R, S, T, o, U, V, W, p, e, X int32
	var Y, k, Z, C, q, D, aa, ab, ac, ad, f, r, ae, af, ag, ah int32
	var ai, aj, h, ak, s, al, am, t, E, an, ao, ap, aq, F, ar, as int32
	var at, u, au, G, av, H, aw, ax, ay int32
	_ = ai
	v = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if K == v {
		goto l
	}
	g = x
m:
	i = l0 + J
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if l&6 != 0 {
		goto n
	}
	if l != 8 {
		goto o
	}
	y = l0 + j
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if N != 0 {
		c = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3323(m, j, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 57623504
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch z - 8 {
	case 0:
		B = i
		goto h
	case 1:
		goto e
	case 2:
		goto p
	default:
	}
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3541(m, i, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if as&6 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if au == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4699(m, aw)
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
	return ay + 56
l:
	m.StepsLeft = b - 1
	Fn3323(m, w, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		g = 57623504
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	c = l0 + j
	goto d
o:
	if l != 1 {
		c = 0
		goto d
	}
	c = j
	goto d
i:
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.StepsLeft = b - 1
	k = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, 2, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3593(m, n, p, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&64 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	o = Fn4722(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o != 0 {
		p = o
		e = o
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 6 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	p = R
	e = 0
	goto i
p:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if P != 8 {
		goto e
	}
	B = A + 8
	goto h
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 15 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 1
	goto c
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + am
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if E&65280 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ae&33554431 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3592(m, r, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = f
	goto g
s:
	if C != 10 {
		f = k
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	D = q + 8
	aa = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aa == 0 {
		f = D
		goto j
	}
	m.StepsLeft = b - 1
	Fn3573(m, q, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = D
	goto g
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[61])))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = f
	goto g
}
func Fn3617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, H, c, I, s, J, t, i, K, L, u, N, g, o, v, O int32
	var P, p, Q, w, R, S, h, T, U, j, V, W, X, Y, Z, x int32
	var k, aa, ab, y, ac, ad, e, z, ae, l, af, ag, ah, ai, aj, ak int32
	var al, am, A, an, ao, f, ap, q, aq, ar, r, B, as, d, at, C int32
	var au, D, av, E, aw, F, G, ax int32
	var ay int64
	n = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch I - 8 {
	case 0:
		t = l0
		goto f
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3541(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = n
c:
	z = 57623504
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch ae - 12 {
	case 0:
		goto m
	default:
	case 3:
		f = z
		goto d
	}
	A = 0
	m.StepsLeft = b - 1
	Fn4523(m, A, 8462999, A)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = z
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ap == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = l4 + ar
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if B&65280 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	C = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 26 {
		goto o
	}
	F = d
	G = D
p:
	if G&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4683(m, F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	u = Fn4725(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = u
	o = u
r:
	v = c + 32
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	m.StepsLeft = b - 1
	p = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, 1, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Z != 15 {
		x = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		e = k
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 != 0 {
		e = k
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		e = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = k
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if J != 8 {
		goto l
	}
	t = s + 8
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	o = L
	goto r
a:
	m.StepsLeft = b
	return
s:
	w = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	h = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, o, 1, v, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h == w {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if Y == 0 {
		x = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if U != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 1 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = ay
	m.StepsLeft = b - 1
	Fn5028(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if af&1 == 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag == 10 {
		goto i
	}
	m.StepsLeft = b - 1
	ah = Fn3604(m, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ah
	goto d
i:
	if e == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aj&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = Fn3637(m, e, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto d
j:
	m.StepsLeft = b - 1
	Fn3605(m, l, l2, c+12)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = l
	goto d
n:
	m.StepsLeft = b - 1
	Fn4699(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if av&2 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = E
	G = aw
	goto p
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, l, A, h, B, C, D, E, n, r, F, i, G, s, H int32
	var t, I, c, f, J, K, L, j, o, N, O, P, Q, R, u, S int32
	var T, U, V, W, k, X, Y, Z, aa, ab, ac, v, ad, w, ae, af int32
	var x, ag, ah, ai, aj, ak, g, al, am, an, ao, ap int32
	var aq int64
	var d, y, p, z float64
	_, _ = aj, an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = e
	r = l
j:
	if r&255 == 10 {
		goto k
	}
	i = n
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		c = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	c = i
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch J - 1 {
	case 0:
		goto m
	case 1:
		g = 0
		goto b
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		x = f
		goto e
	default:
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	Fn3771(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	c = e
	goto d
h:
	if l == 10 {
		goto r
	}
	if l == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	h = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	c = e
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto t
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3323(m, q, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	n = 57623504
	r = E
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	i = F + 8
	goto l
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	m.StepsLeft = b - 1
	an = Fn4606(m, am, g, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	aj = Fn4590(m, ah, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn3314(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g = aa
	goto b
p:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto u
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto v
	}
	k = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(k)) != 0 {
		g = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4710(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = k
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8790993, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == 0 {
		x = 57621664
		goto e
	}
	if o&65280 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U
n:
	g = 1
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto b
w:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto x
u:
	m.StepsLeft = b - 1
	Fn4709(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	goto f
v:
	m.StepsLeft = b - 1
	Fn4709(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	z = p
z:
	k = base.I32_trunc_sat_f64_u(z)
	goto f
y:
	z = base.F64_add(base.F64_ceil(p), y)
	goto z
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, p, X, q, Y, k, Z, E, aa, F, d, ab, f, ac, r int32
	var g, ad, e, G, H, ae, s, af, ag, ah, ai, aj, t, ak, u, al int32
	var I, am, an, ao, ap, J, aq, h, K, ar, as, L, N, at, v, j int32
	var w, O, au, P, x, Q, l, n, av, R, aw, ax, S, y, T, z int32
	var A, U, ay, az, B, aA, aB, aC, i, aD, aE, o, aF, aG, aH, aI int32
	var aJ, C, V, D, aK, aL, aM, aN int32
	var aO int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + W
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch Z - 8 {
	case 0:
		F = k
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3541(m, k, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = X + p&-4
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab == ac {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	m.StepsLeft = b - 1
	B = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, U, 1, f)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if B == 0 {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aJ != 15 {
		C = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aa != 8 {
		goto l
	}
	F = E + 8
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= r {
		goto o
	}
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(K) {
		goto p
	}
	v = h
q:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = *(*int32)(unsafe.Add(a, uint32(w+(O|au)<<2)))
	if P == -1 {
		goto f
	}
	x = P + w
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == j {
		z = x
		goto g
	}
	l = x
	n = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(av != O) != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R != aw {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn24540(m, n+16, j+16, R)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		z = l
		goto g
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if S == -1 {
		goto f
	}
	y = S + w
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T != j {
		l = y
		n = T
		goto r
	}
	z = y
g:
	A = z
s:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
o:
	g = d + r
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&7296 == 0 {
		goto i
	}
	if G&128 == 0 {
		goto t
	}
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ak == 8 {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if an&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3289(m, e, 8401919)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
i:
	J = p & 3
	if J == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3322(m, c, g, e, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
t:
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	if H == 0 {
		goto y
	}
	s = H
z:
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == af {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ag&8 == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn4445(m, ai, s)
	a = m.M
	b = m.StepsLeft
	t = aj
j:
	if t != 0 {
		goto i
	}
	goto u
y:
	m.StepsLeft = b - 1
	ae = Fn3252(m)
	a = m.M
	b = m.StepsLeft
	s = ae
	goto z
A:
	t = 1
	goto j
B:
	t = 0
	goto j
v:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if I&65280 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	goto a
w:
	m.StepsLeft = b - 1
	Fn3287(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		goto x
	}
b:
	m.StepsLeft = b
	return 0
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ar&64 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K - 1
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = as
D:
	m.StepsLeft = b - 1
	N = Fn4586(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	v = N
	goto q
C:
	L = h
	goto D
f:
	A = 0
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	V = p & 3
	if V == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aK&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3322(m, c, C, D, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
n:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	i = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, U, 1, f, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if c == i {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if aI == 0 {
		C = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
E:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aE != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF != 1 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(i))) = aO
	m.StepsLeft = b - 1
	Fn5028(m, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, ab, d, ac, j, s, A, ad, B, t, C, l, n, ae, D int32
	var af, ag, E, u, F, v, G, o, ah, ai, aj, H, ak, I, al, J int32
	var K, p, am, an, w, ao, ap, aq, f, L, ar, x, N, as, at, h int32
	var O, P, au, Q, av, c, aw, ax, ay, R, S, y, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, T, U, aL, aM, aN, aO, aP, e int32
	var i, aQ, aR, V, W, aS, X, aT, q, r, aU, aV, Y, aW, Z int32
	var z, aX, aa float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ab == 7 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK == 1 {
		goto q
	}
	T = 0
r:
	U = g + T
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aL&1 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aO = Fn4021(m, k, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	i = aO
g:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if aQ == 0 {
		goto t
	}
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aR
d:
	m.StepsLeft = b
	return l1 + 56
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != 0 {
		goto v
	}
	Z = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = Z
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	aU = Fn3346(m, l0, r)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b
	return aU
f:
	m.StepsLeft = b
	return q
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V != 18 {
		goto x
	}
	if i != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if aS == 1 {
		r = W
		goto e
	}
	q = W
	goto f
a:
	i = e ^ 1
	goto g
c:
	e = 1
	goto a
p:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ac - 4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	m.StepsLeft = b - 1
	ao = Fn4019(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if aq != 0 {
		goto u
	}
	f = ao
l:
	L = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ar&L == 0 {
		goto A
	}
	if f == 0 {
		i = L
		goto g
	}
	c = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aw - 3 {
	case 0:
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	default:
	}
J:
	e = 0
	goto a
y:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ah&4 != 0 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = I + (al|o)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto h
	}
	p = K + I
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == am {
		goto M
	}
N:
	J = p + 12
	goto L
z:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(s+(A|ad)<<2)))
	if B == -1 {
		goto m
	}
	t = B + s
	C = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if C == j {
		v = t
		goto n
	}
	l = t
	n = C
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(ae != A) != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D != af {
		goto o
	}
	m.StepsLeft = b - 1
	ag = Fn24540(m, n+16, j+16, D)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		v = l
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if E == -1 {
		goto m
	}
	u = E + s
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F != j {
		l = u
		n = F
		goto O
	}
	v = u
n:
	G = v
P:
	f = G
	goto l
m:
	G = 0
	goto P
Q:
	f = w
	goto l
i:
	goto Q
h:
	w = 0
	goto i
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ai) <= uint32(o) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = aj + o<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ak != 0 {
		w = H
		goto i
	}
	goto h
M:
	an = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if an == 0 {
		w = p
		goto i
	}
	goto N
b:
	m.StepsLeft = b
	return 0
A:
	x = 0
	if f == x {
		h = x
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(N) < 2 {
		h = x
		goto j
	}
	if N != 10 {
		h = 1
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	h = base.B2i32(at != 1)
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O != 18 {
		goto R
	}
	if h != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if au != 1 {
		q = P
		goto f
	}
	r = P
	goto e
S:
	if h == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if av == 1 {
		r = Q
		goto e
	}
	q = Q
	goto f
R:
	if O == 34 {
		goto S
	}
	Y = h
	goto k
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aJ + 8
	goto B
H:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	e = base.B2i32(aI != 0)
	goto a
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if aE == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	e = aF
	goto a
F:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	e = base.B2i32(aB != 0)
	goto a
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if 1 < uint32(S) {
		goto c
	}
	y = 0
	if S == y {
		e = y
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if az == 48 {
		e = y
		goto a
	}
	goto c
D:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(z, z) != 0 {
		goto T
	}
	aa = z
U:
	if base.F64_ne(aa, float64(0)) != 0 {
		goto c
	}
	goto J
C:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(ax != 0)
	goto a
T:
	m.StepsLeft = b - 1
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	aX = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = aX
	goto U
q:
	T = 16
	goto r
s:
	m.StepsLeft = b - 1
	aM = Fn4020(m, k, U, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	i = aM
	goto g
V:
	if i == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if aT == 1 {
		r = X
		goto e
	}
	q = X
	goto f
x:
	if V == 34 {
		goto V
	}
	Y = i
	goto k
v:
	Z = 3
	goto w
}
func Fn4542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aj, h, k, c, i, d, I, ak, al, am, an, ao, ap, aq, ar int32
	var f, J, g, as, l, K, at, L, n, au, o, N, av, O, p, aw int32
	var q, P, ax, Q, R, ay, r, j, S, az, T, U, s, aA, t, aB int32
	var u, v, w, V, W, X, x, Y, y, Z, aC, aa, ab, z, aD, A int32
	var aE, B, C, D, ac, ad, ae, E, af, F, ag, aF, aG, aH, aI, ah int32
	var e, ai, aJ, aK, aL, G int32
	_ = aK
	H = 0
	aj = m.G0
	h = aj - 16
	m.G0 = h
	k = H
	c = 5381
	i = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + k
	I = l1 + i
	if 8 <= uint32(I) {
		goto n
	}
	g = l0 - i
	switch I - 1 {
	case 0:
		goto o
	case 1:
		q = g
		P = c
		goto a
	case 2:
		goto p
	case 3:
		o = g
		N = c
		goto b
	case 4:
		goto q
	case 5:
		l = g
		K = c
		goto c
	case 6:
		goto r
	default:
		r = c
	}
s:
	j = r | -2147483648
	S = *(*int32)(unsafe.Add(a, _consts[65]))
	az = *(*int32)(unsafe.Add(a, _consts[66]))
	T = S + (r|az)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != -1 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	aC = *(*int32)(unsafe.Add(a, _consts[68]))
	aa = Z + (aC|j)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto w
	}
	ag = l1&-8 + 24
	if l2 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aH = Fn5032(m, ag)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	ah = 86
	e = aH
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	ai = e + 16
	if l1 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ai))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	m.StepsLeft = b - 1
	aK = Fn4592(m, 57623292, e, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	G = e
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return G
n:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	f = 33
	J = 8
	k = k + J
	c = ak + (al+(am+(an+(ao+(ap+(aq+(ar+c*f)*f)*f)*f)*f)*f)*f)*f
	i = i - J
	goto m
f:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	r = ay + Q*33
	goto s
a:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	Q = ax + P*33
	R = q + 1
	goto f
g:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	P = aw + O*33
	goto a
b:
	av = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	O = av + N*33
	p = o + 1
	goto g
h:
	au = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	N = au + L*33
	goto b
c:
	at = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	L = at + K*33
	n = l + 1
	goto h
r:
	as = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = l0 - i + 1
	K = as + c*33
	goto c
o:
	Q = c
	R = g
	goto f
p:
	O = c
	p = g
	goto g
q:
	L = c
	n = g
	goto h
u:
	s = U + S
	aA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aA != j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aB != l1 {
		goto i
	}
	u = 0
	if l1 == u {
		y = u
		goto j
	}
	v = t + 16
	w = l0
	V = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W == X {
		goto C
	}
	y = W - X
j:
	if y == 0 {
		G = t
		goto e
	}
i:
	T = s + 12
	goto t
C:
	x = 1
	Y = V - x
	if Y != 0 {
		v = v + x
		w = w + x
		V = Y
		goto B
	}
	y = u
	goto j
w:
	z = ab + Z
	aD = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aD != j {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aE != l1 {
		goto k
	}
	B = 0
	if l1 == B {
		F = B
		goto l
	}
	C = A + 16
	D = l0
	ac = l1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad == ae {
		goto E
	}
	F = ad - ae
l:
	if F == 0 {
		G = A
		goto e
	}
k:
	aa = z + 12
	goto v
E:
	E = 1
	af = ac - E
	if af != 0 {
		C = C + E
		D = D + E
		ac = af
		goto D
	}
	F = B
	goto l
x:
	m.StepsLeft = b - 1
	aF = Fn4982(m, ag)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		ah = 214
		e = aF
		goto y
	}
d:
	m.StepsLeft = b
	return 0
z:
	base.MemoryCopy(m, ai, l0, l1)
	goto A
}
func Fn5517(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, as, at, c, f, i, g, o, B, p, C, au, P, Q, R, S int32
	var T, D, av, U, E, aw, V, ax, F, W, X, ay, Y, Z, aa, G int32
	var H, I, az, ab, d, h, e, j, q, J, r, K, aA, ac, ad, ae int32
	var af, ag, L, aB, ah, N, aC, ai, aD, O, aj, ak, aE, s, t, u int32
	var v, w, x, al, am, y, an, ao, aF, ap, k, aq, l, ar, aG, z int32
	var A, aH, aI int32
	n = 0
	if l1 == n {
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if as != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if at != l0 {
		goto b
	}
	c = l1
	f = n
	i = n
	g = n
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if o == 0 {
		goto e
	}
	B = 0
	if g <= B {
		R = B
		S = o
		goto f
	}
	p = i
	C = B
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(p)))
	if o == au {
		goto q
	}
	Q = C + 1
	if g != Q {
		p = p + 8
		C = Q
		goto p
	}
	T = o
r:
	m.StepsLeft = a - 1
	D = Fn5489(m, l1, T)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	if g < f {
		goto s
	}
	if f <= 0 {
		goto t
	}
	if 268435455 < uint32(f) {
		goto c
	}
	U = 1
	E = int32(uint32(f+U)>>(uint(U)%32)) + f
u:
	aw = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	V = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, E<<3)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	F = V
	W = E
v:
	X = F + g<<3
	*(*int32)(unsafe.Add(b, uint32(X)+4)) = D
	ay = *(*int32)(unsafe.Add(b, uint32(c)+36))
	*(*int32)(unsafe.Add(b, uint32(X))) = ay
	Y = F
	Z = W
	aa = g + 1
w:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = D
	G = Y
	H = Z
	I = aa
x:
	az = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if az != 1 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if ab == 0 {
		goto g
	}
	d = H
	h = G
	e = I
	j = ab
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)+36))
	if q == 0 {
		v = d
		w = h
		x = e
		goto h
	}
	J = 0
	if e <= J {
		ae = J
		af = q
		goto i
	}
	r = h
	K = J
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(r)))
	if q == aA {
		goto A
	}
	ad = K + 1
	if e != ad {
		r = r + 8
		K = ad
		goto z
	}
	ag = q
B:
	m.StepsLeft = a - 1
	L = Fn5489(m, l1, ag)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L == 0 {
		s = d
		t = h
		u = e
		goto d
	}
	if e < d {
		goto C
	}
	if d <= 0 {
		goto D
	}
	if 268435455 < uint32(d) {
		s = d
		t = h
		u = e
		goto d
	}
	ah = 1
	N = int32(uint32(d+ah)>>(uint(ah)%32)) + d
E:
	aC = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	ai = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, N<<3)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ai != 0 {
		O = ai
		aj = N
		goto j
	}
	s = d
	t = h
	u = e
d:
	*(*int32)(unsafe.Add(b, uint32(j)+36)) = L
	v = s
	w = t
	x = u
h:
	al = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if al != 0 {
		d = v
		h = w
		e = x
		j = al
		goto y
	}
	am = v
	y = w
	an = x
F:
	ao = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ao != 0 {
		goto G
	}
H:
	if l1 == c {
		goto k
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if ap != 0 {
		A = ap
		goto l
	}
	k = c
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == k {
		goto J
	}
	aq = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if aq != 0 {
		goto K
	}
	l = k
L:
	if l1 != l {
		goto M
	}
m:
	aG = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if aG != 0 {
		k = l
		goto I
	}
	z = 0
n:
	if z == l1 {
		goto k
	}
	A = z
l:
	if A != 0 {
		c = A
		f = am
		i = y
		g = an
		goto o
	}
k:
	if y == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	m.T0[aH].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	G = i
	H = f
	I = g
	goto x
f:
	if R != g {
		goto e
	}
	T = S
	goto r
q:
	P = *(*int32)(unsafe.Add(b, uint32(p+4)))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = P
	R = C
	S = P
	goto f
c:
	Y = i
	Z = f
	aa = g
	goto w
a:
	m.StepsLeft = a
	return
s:
	F = i
	W = f
	goto v
t:
	E = 10
	goto u
g:
	am = H
	y = G
	an = I
	goto F
i:
	if ae != e {
		v = d
		w = h
		x = e
		goto h
	}
	ag = af
	goto B
A:
	ac = *(*int32)(unsafe.Add(b, uint32(r+4)))
	*(*int32)(unsafe.Add(b, uint32(j)+36)) = ac
	ae = K
	af = ac
	goto i
j:
	ak = O + e<<3
	*(*int32)(unsafe.Add(b, uint32(ak)+4)) = L
	aE = *(*int32)(unsafe.Add(b, uint32(j)+36))
	*(*int32)(unsafe.Add(b, uint32(ak))) = aE
	s = aj
	t = O
	u = e + 1
	goto d
C:
	O = h
	aj = d
	goto j
D:
	N = 10
	goto E
G:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aF != 5 {
		A = ao
		goto l
	}
	goto H
J:
	z = k
	goto n
K:
	l = aq
	goto L
M:
	ar = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if ar != 0 {
		z = ar
		goto n
	}
	goto m
	goto m
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var de, x, bJ, df, aU, dg, d, dh, c, K, Q, hl, hm, bK, bL, hn int32
	var ho, di, aD, hp, dj, dk, bM, hq, bN, dl, hr, hs, dm, dn, aV, aW int32
	var aX, k, aY, ad, aZ, a0, ht, do, aE, hu, dp, dq, bO, hv, bP, dr int32
	var hw, aF, ae, au, bQ, ds, dt, a1, hx, du, dv, bR, dw, bS, C, hy int32
	var hz, bT, bU, hA, hB, p, q, hC, hD, a2, dx, a3, dy, dz, dA, y int32
	var dB, dC, a4, dD, dE, dF, dG, af, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, bV, dQ, dR, hE, hF, hG, hH, hI, hJ, hK, dS, dT, bW, av, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, bX, d3, d4, hL, hM, hN, hO, hP int32
	var hQ, hR, d5, d6, bY, R, S, bZ, b0, d7, hS, hT, hU, hV, b1, b2 int32
	var hW, hX, d8, b3, ag, D, a5, d9, a6, ea, eb, h, e, L, T, hY int32
	var hZ, b4, b5, h0, h1, ec, aG, h2, ed, ee, b6, h3, b7, ef, h4, h5 int32
	var eg, eh, a7, a8, a9, l, ba, ah, bb, bc, h6, ei, aH, h7, ej, ek int32
	var b8, h8, b9, el, h9, aI, ai, aw, ca, em, en, bd, ia, eo, ep, cb int32
	var eq, cc, E, ib, ic, cd, ce, id, ie, r, s, ig, ih, be, er, bf int32
	var es, et, eu, z, ev, ew, bg, ex, ey, ez, eA, aj, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, cf, eK, eL, ii, ij, ik, il, im, in, io, eM int32
	var eN, cg, ax, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ch, eX, eY, ip int32
	var iq, ir, is, it, iu, iv, eZ, e0, ci, U, V, cj, ck, e1, iw, ix int32
	var iy, iz, cl, cm, iA, iB, e2, cn, ak, F, e3, bh, co, i, f, N int32
	var W, iC, iD, cp, cq, iE, iF, e4, aJ, iG, e5, e6, cr, iH, cs, e7 int32
	var iI, iJ, e8, e9, bi, bj, bk, n, bl, al, bm, bn, iK, fa, aK, iL int32
	var fb, fc, ct, iM, cu, fd, iN, aL, am, ay, cv, fe, ff, bo, iO, fg int32
	var fh, cw, fi, cx, G, iP, iQ, cy, cz, iR, iS, t, u, iT, iU, bp int32
	var fj, bq, fk, fl, fm, A, fn, fo, br, fp, fq, fr, fs, an, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, cA, fC, fD, iV, iW, iX, iY, iZ, i0 int32
	var i1, fE, fF, cB, az, fG, fH, fI, fJ, fK, fL, fM, fN, fO, cC, fP int32
	var fQ, i2, i3, i4, i5, i6, i7, i8, fR, fS, cD, X, Y, cE, cF, fT int32
	var i9, ja, jb, jc, cG, cH, jd, je, fU, cI, ao, H, fV, bs, cJ, j int32
	var g, O, Z, jf, jg, cK, cL, jh, ji, fW, aM, jj, fX, fY, cM, jk int32
	var cN, fZ, jl, jm, f0, f1, bt, bu, bv, o, bw, ap, bx, by, jn, f2 int32
	var aN, jo, f3, f4, cO, jp, cP, f5, jq, aO, aq, aA, cQ, f6, f7, bz int32
	var jr, f8, f9, cR, ga, cS, I, js, jt, cT, cU, ju, jv, v, w, jw int32
	var jx, bA, gb, bB, gc, gd, ge, B, gf, gg, bC, gh, gi, gj, gk, ar int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, cV, gv, gw, jy, jz, jA, jB int32
	var jC, jD, jE, gx, gy, cW, aB, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var cX, gI, gJ, jF, jG, jH, jI, jJ, jK, jL, gK, gL, cY, aa, ab, cZ int32
	var c0, gM, jM, jN, jO, jP, c1, c2, jQ, jR, gN, c3, as, J, gO, at int32
	var c4, bD, bE, gP, c5, jS, jT, gQ, gR, gS, aP, P, aQ, aC, gT, bF int32
	var c6, c7, aR, gU, gV, aS, gW, gX, gY, jU, gZ, g0, g1, c8, ac, c9 int32
	var jV, g2, g3, g4, g5, g6, da, g7, bG, aT, bH, bI, jW, db, g8, g9 int32
	var jX, dc, ha, jY, hb, jZ, j0, j1, hc, hd, he, j2, j3, hf, hg, j4 int32
	var j5, j6, hh, dd, hi, hj, hk int32
	de = 1
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	bJ = l1 - x
	if bJ == de {
		P = de
		goto H
	}
	df = l1 - 2
	if uint32(df) <= uint32(x) {
		goto as
	}
	a5 = l1 - 1
	d9 = 2
	a6 = x + d9
	ea = x << (uint(d9) % 32)
	eb = l0 + ea
	h = *(*int32)(unsafe.Add(a, uint32(eb)))
	e = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	L = 0
	if h == L {
		goto at
	}
	if e == 0 {
		goto au
	}
	if h == e {
		goto av
	}
	T = 1
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch hY - T {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2, 3, 6, 7:
		goto ay
	default:
		l = h
		ba = L
		ah = L
		bb = T
	case 17:
		ak = T
		goto e
	}
I:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(bc) {
		aI = L
		goto y
	}
	if int32(1)<<(uint(bc)%32)&408 == 0 {
		goto az
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ei != 0 {
		goto aA
	}
	ek = e
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	if b8 == 0 {
		aI = e
		goto y
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if h8 != 1 {
		aI = e
		goto y
	}
	b9 = b8
	el = 2
aC:
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	if 0 <= h9 {
		aI = e
		goto y
	}
	ai = b9
	aw = el
	ca = e
X:
	if ai == l {
		goto aD
	}
	if base.B2i32(aw != 3)|base.B2i32(uint32(ah) < 2) != 0 {
		goto Y
	}
	ep = l
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	if cb == 0 {
		goto Y
	}
	if cb != ai {
		ep = cb
		goto aE
	}
q:
	F = 1
a:
	e3 = 0
	if base.B2i32(F == -2)|base.B2i32(e3 <= F) == e3 {
		goto aF
	}
	if a6 == a5 {
		aP = a6
		goto C
	}
	bs = x<<2 + l0 + 8
	cJ = x
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	O = 0
	if j == O {
		goto aH
	}
	if g == 0 {
		goto aI
	}
	if j == g {
		goto aJ
	}
	Z = 1
	jf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch jf - Z {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2, 3, 6, 7:
		goto aM
	default:
		o = j
		bw = O
		ap = O
		bx = Z
	case 17:
		as = Z
		goto f
	}
J:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 18 < uint32(by) {
		aO = O
		goto z
	}
	if int32(1)<<(uint(by)%32)&408 == 0 {
		goto aN
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if f2 != 0 {
		goto aO
	}
	f4 = g
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	if cO == 0 {
		aO = g
		goto z
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if jp != 1 {
		aO = g
		goto z
	}
	cP = cO
	f5 = 2
aQ:
	jq = *(*int32)(unsafe.Add(a, uint32(cP)+40))
	if 0 <= jq {
		aO = g
		goto z
	}
	aq = cP
	aA = f5
	cQ = g
Z:
	if aq == o {
		goto aR
	}
	if base.B2i32(aA != 3)|base.B2i32(uint32(ap) < 2) != 0 {
		goto aa
	}
	f9 = o
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	if cR == 0 {
		goto aa
	}
	if cR != aq {
		f9 = cR
		goto aS
	}
r:
	J = 1
b:
	if base.B2i32(J != -2)&base.B2i32(J < 0) != 0 {
		goto aT
	}
	gO = cJ + 1
	if l1-3 != gO {
		bs = bs + 4
		cJ = gO
		goto aG
	}
	aP = a5
C:
	P = aP - x
H:
	if uint32(l3) < uint32(bJ) {
		goto aU
	}
	aQ = bJ
aV:
	if uint32(aQ) <= uint32(P) {
		goto aW
	}
	aC = l0 + x<<2
	if uint32(P) < uint32(aQ) {
		goto aX
	}
aY:
	jX = *(*int32)(unsafe.Add(a, uint32(l6)))
	dc = aQ
	ha = jX
aZ:
	jY = *(*int32)(unsafe.Add(a, uint32(l5)))
	hb = 3
	*(*int32)(unsafe.Add(a, uint32(l4+jY<<(uint(hb)%32)))) = ha
	jZ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4+jZ<<(uint(hb)%32))+4)) = dc
	j0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = j0 + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	hc = j1 + dc
	*(*int32)(unsafe.Add(a, uint32(l6))) = hc
	if l1 == hc {
		goto a0
	}
	hk = 1
a1:
	m.StepsLeft = b
	return hk
as:
	aU = 2
	dg = l0 + df<<(uint(aU)%32)
	d = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l0 + l1<<(uint(aU)%32) - 4
	c = *(*int32)(unsafe.Add(a, uint32(dh)))
	K = 0
	if d == K {
		goto a2
	}
	if c == 0 {
		goto a3
	}
	if d == c {
		goto a4
	}
	Q = 1
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch hl - Q {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2, 3, 6, 7:
		goto a7
	default:
		k = d
		aY = K
		ad = K
		aZ = Q
	case 17:
		ag = Q
		goto g
	}
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(a0) {
		aF = K
		goto A
	}
	if int32(1)<<(uint(a0)%32)&408 == 0 {
		goto a8
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if do != 0 {
		goto a9
	}
	dq = c
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if bO == 0 {
		aF = c
		goto A
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if hv != 1 {
		aF = c
		goto A
	}
	bP = bO
	dr = 2
bb:
	hw = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	if 0 <= hw {
		aF = c
		goto A
	}
	ae = bP
	au = dr
	bQ = c
ab:
	if ae == k {
		goto bc
	}
	if base.B2i32(au != 3)|base.B2i32(uint32(ad) < 2) != 0 {
		goto ac
	}
	dv = k
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if bR == 0 {
		goto ac
	}
	if bR != ae {
		dv = bR
		goto bd
	}
s:
	D = 1
c:
	if base.B2i32(D == -2)|base.B2i32(0 <= D) != 0 {
		P = aU
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = d
	*(*int32)(unsafe.Add(a, uint32(dg))) = c
	P = aU
	goto H
a2:
	D = -2
	goto c
a3:
	D = -2
	goto c
a4:
	D = 0
	goto c
h:
	D = -1
	goto c
g:
	D = ag
	goto c
i:
	hC = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if hC == q {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if hD == q {
		goto h
	}
	a2 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dx != 0 {
		goto be
	}
	y = a2
	dB = p
bf:
	dC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dC != 0 {
		goto bg
	}
	dG = q
	af = a2
bh:
	if dG != dB {
		goto bi
	}
	if af <= y {
		bW = q
		av = af
		goto ad
	}
	dH = (af - y) & 7
	if dH == 0 {
		goto bj
	}
	dI = af
	dJ = q
	dK = dH
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 1
	dM = dI - dL
	dN = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	dO = dK - dL
	if dO != 0 {
		dI = dM
		dJ = dN
		dK = dO
		goto bk
	}
	dP = dM
	bV = dN
bl:
	if 4294967288 < uint32(y-af) {
		bW = bV
		av = y
		goto ad
	}
	dQ = dP
	dR = bV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(hK)+20))
	dT = dQ - 8
	if y < dT {
		dQ = dT
		dR = dS
		goto bm
	}
	bW = dS
	av = y
ad:
	if y <= av {
		bY = p
		goto ae
	}
	dU = (y - av) & 7
	if dU == 0 {
		goto bn
	}
	dV = y
	dW = p
	dX = dU
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 1
	dZ = dV - dY
	d0 = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	d1 = dX - dY
	if d1 != 0 {
		dV = dZ
		dW = d0
		dX = d1
		goto bo
	}
	d2 = dZ
	bX = d0
bp:
	if 4294967288 < uint32(av-y) {
		bY = bX
		goto ae
	}
	d3 = d2
	d4 = bX
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+20))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+20))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(hR)+20))
	d6 = d3 - 8
	if av < d6 {
		d3 = d6
		d4 = d5
		goto bq
	}
	bY = d5
ae:
	R = bY
	S = bW
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if bZ == b0 {
		goto bs
	}
	if bZ == 0 {
		goto bt
	}
	if b0 != 0 {
		R = b0
		S = bZ
		goto br
	}
	D = -2
	goto c
L:
	p = c
	q = d
	goto i
D:
	k = aV
	aY = d
	ad = aW
	aZ = aX
	goto K
af:
	aV = dm
	aW = dn
	aX = 0
	goto D
a6:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dm = hs
	dn = 1
	goto af
a7:
	di = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if di != 0 {
		goto bu
	}
	dk = d
bv:
	bM = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if bM == 0 {
		goto bw
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if hq != 1 {
		goto bx
	}
	bN = bM
	dl = 2
by:
	hr = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	if hr < 0 {
		dm = bN
		dn = dl
		goto af
	}
	aV = d
	aW = 0
	aX = Q
	goto D
a5:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hm != 1 {
		k = d
		aY = K
		ad = K
		aZ = Q
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= bK {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bL {
		goto L
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hn != ho {
		goto L
	}
	if bL < bK {
		goto s
	}
	if !(bL <= bK) {
		goto h
	}
	k = d
	aY = 0
	ad = K
	aZ = Q
	goto K
bu:
	aD = di
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hp == 1 {
		bN = aD
		dl = 3
		goto by
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if dj != 0 {
		aD = dj
		goto bz
	}
	dk = aD
	goto bv
bw:
	aV = d
	aW = K
	aX = Q
	goto D
bx:
	aV = d
	aW = K
	aX = Q
	goto D
M:
	hy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hy != 1 {
		p = C
		q = k
		goto i
	}
	hz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hz != 1 {
		p = C
		q = k
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= bT {
		p = C
		q = k
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if 0 <= bU {
		p = C
		q = k
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if hA != hB {
		p = C
		q = k
		goto i
	}
	if bU < bT {
		goto s
	}
	if bU <= bT {
		p = C
		q = k
		goto i
	}
	goto h
A:
	if aZ != 0 {
		C = c
		goto M
	}
	ae = c
	au = 0
	bQ = aF
	goto ab
a8:
	if a0 == 2 {
		ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ae = ht
		au = 1
		bQ = c
		goto ab
	}
	if a0 != 18 {
		aF = K
		goto A
	}
	goto s
a9:
	aE = do
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hu == 1 {
		bP = aE
		dr = 3
		goto bb
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if dp != 0 {
		aE = dp
		goto bA
	}
	dq = aE
	goto ba
bc:
	if au == ad {
		goto bB
	}
	if ad < au {
		goto bC
	}
	du = -1
bD:
	D = du
	goto c
bB:
	ds = bQ
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	if a1 == 0 {
		ag = dt
		goto g
	}
	if a1 == aY {
		goto s
	}
	hx = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if hx != 1 {
		ds = a1
		goto bE
	}
	ag = dt
	goto g
bC:
	du = 1
	goto bD
ac:
	if base.B2i32(ad != 3)|base.B2i32(au < 2) != 0 {
		C = ae
		goto M
	}
	dw = ae
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if bS == 0 {
		C = ae
		goto M
	}
	if bS != k {
		dw = bS
		goto bF
	}
	ag = -1
	goto g
be:
	a3 = dx
	dy = a2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == q {
		ag = 1
		goto g
	}
	dz = dy + 1
	dA = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if dA != 0 {
		a3 = dA
		dy = dz
		goto bG
	}
	y = dz
	dB = a3
	goto bf
bg:
	a4 = dC
	dD = a2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == a4 {
		goto h
	}
	dE = dD + 1
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if dF != 0 {
		a4 = dF
		dD = dE
		goto bH
	}
	dG = a4
	af = dE
	goto bh
bi:
	D = -2
	goto c
bj:
	dP = af
	bV = q
	goto bl
bn:
	d2 = y
	bX = p
	goto bp
bs:
	d7 = 1
	hS = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == hS {
		ag = d7
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if hT == S {
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hU != 1 {
		goto t
	}
	hV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hV != 1 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if 0 <= b1 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if 0 <= b2 {
		goto t
	}
	hW = *(*int32)(unsafe.Add(a, uint32(S)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if hW != hX {
		goto t
	}
	if b2 < b1 {
		goto s
	}
	if b2 <= b1 {
		goto t
	}
	goto h
bt:
	D = -2
	goto c
t:
	d8 = S
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d8)+24))
	if b3 == 0 {
		goto h
	}
	if R != b3 {
		d8 = b3
		goto bI
	}
	ag = d7
	goto g
N:
	if uint32(at-1) <= uint32(x) {
		aP = at
		goto C
	}
	c4 = 2
	bD = l0 + x<<(uint(c4)%32)
	bE = at<<(uint(c4)%32) + l0 - 4
	gP = x
	c5 = at - c4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bD)))
	jT = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = jT
	*(*int32)(unsafe.Add(a, uint32(bE))) = jS
	gQ = 4
	gR = 1
	gS = gP + gR
	if uint32(gS) < uint32(c5) {
		bD = bD + gQ
		bE = bE - gQ
		gP = gS
		c5 = c5 - gR
		goto bJ
	}
	aP = at
	goto C
bK:
	at = co + 2
	goto N
at:
	F = -2
	goto a
au:
	F = -2
	goto a
av:
	F = 0
	goto a
j:
	F = -1
	goto a
e:
	F = ak
	goto a
k:
	ig = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ig == s {
		goto q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ih == s {
		goto j
	}
	be = 0
	er = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if er != 0 {
		goto bL
	}
	z = be
	ev = r
bM:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ew != 0 {
		goto bN
	}
	eA = s
	aj = be
bO:
	if eA != ev {
		goto bP
	}
	if aj <= z {
		cg = s
		ax = aj
		goto ag
	}
	eB = (aj - z) & 7
	if eB == 0 {
		goto bQ
	}
	eC = aj
	eD = s
	eE = eB
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 1
	eG = eC - eF
	eH = *(*int32)(unsafe.Add(a, uint32(eD)+20))
	eI = eE - eF
	if eI != 0 {
		eC = eG
		eD = eH
		eE = eI
		goto bR
	}
	eJ = eG
	cf = eH
bS:
	if 4294967288 < uint32(z-aj) {
		cg = cf
		ax = z
		goto ag
	}
	eK = eJ
	eL = cf
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	in = *(*int32)(unsafe.Add(a, uint32(im)+20))
	io = *(*int32)(unsafe.Add(a, uint32(in)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(io)+20))
	eN = eK - 8
	if z < eN {
		eK = eN
		eL = eM
		goto bT
	}
	cg = eM
	ax = z
ag:
	if z <= ax {
		ci = r
		goto ah
	}
	eO = (z - ax) & 7
	if eO == 0 {
		goto bU
	}
	eP = z
	eQ = r
	eR = eO
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 1
	eT = eP - eS
	eU = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	eV = eR - eS
	if eV != 0 {
		eP = eT
		eQ = eU
		eR = eV
		goto bV
	}
	eW = eT
	ch = eU
bW:
	if 4294967288 < uint32(ax-z) {
		ci = ch
		goto ah
	}
	eX = eW
	eY = ch
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(eY)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+20))
	it = *(*int32)(unsafe.Add(a, uint32(is)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(iv)+20))
	e0 = eX - 8
	if ax < e0 {
		eX = e0
		eY = eZ
		goto bX
	}
	ci = eZ
ah:
	U = ci
	V = cg
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if cj == ck {
		goto bZ
	}
	if cj == 0 {
		goto b0
	}
	if ck != 0 {
		U = ck
		V = cj
		goto bY
	}
	F = -2
	goto a
O:
	r = e
	s = h
	goto k
E:
	l = a7
	ba = h
	ah = a8
	bb = a9
	goto I
ai:
	a7 = eg
	a8 = eh
	a9 = 0
	goto E
ax:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eg = h5
	eh = 1
	goto ai
ay:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ec != 0 {
		goto b1
	}
	ee = h
b2:
	b6 = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	if b6 == 0 {
		goto b3
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if h3 != 1 {
		goto b4
	}
	b7 = b6
	ef = 2
b5:
	h4 = *(*int32)(unsafe.Add(a, uint32(b7)+40))
	if h4 < 0 {
		eg = b7
		eh = ef
		goto ai
	}
	a7 = h
	a8 = 0
	a9 = T
	goto E
aw:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hZ != 1 {
		l = h
		ba = L
		ah = L
		bb = T
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= b4 {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= b5 {
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if h0 != h1 {
		goto O
	}
	if b5 < b4 {
		goto q
	}
	if !(b5 <= b4) {
		goto j
	}
	l = h
	ba = 0
	ah = L
	bb = T
	goto I
b1:
	aG = ec
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if h2 == 1 {
		b7 = aG
		ef = 3
		goto b5
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if ed != 0 {
		aG = ed
		goto b6
	}
	ee = aG
	goto b2
b3:
	a7 = h
	a8 = L
	a9 = T
	goto E
b4:
	a7 = h
	a8 = L
	a9 = T
	goto E
P:
	ib = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ib != 1 {
		r = E
		s = l
		goto k
	}
	ic = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ic != 1 {
		r = E
		s = l
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 <= cd {
		r = E
		s = l
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if 0 <= ce {
		r = E
		s = l
		goto k
	}
	id = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ie = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if id != ie {
		r = E
		s = l
		goto k
	}
	if ce < cd {
		goto q
	}
	if ce <= cd {
		r = E
		s = l
		goto k
	}
	goto j
y:
	if bb != 0 {
		E = e
		goto P
	}
	ai = e
	aw = 0
	ca = aI
	goto X
az:
	if bc == 2 {
		h6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ai = h6
		aw = 1
		ca = e
		goto X
	}
	if bc != 18 {
		aI = L
		goto y
	}
	goto q
aA:
	aH = ei
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if h7 == 1 {
		b9 = aH
		el = 3
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if ej != 0 {
		aH = ej
		goto b7
	}
	ek = aH
	goto aB
aD:
	if aw == ah {
		goto b8
	}
	if ah < aw {
		goto b9
	}
	eo = -1
ca:
	F = eo
	goto a
b8:
	em = ca
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = -1
	bd = *(*int32)(unsafe.Add(a, uint32(em)+28))
	if bd == 0 {
		ak = en
		goto e
	}
	if bd == ba {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if ia != 1 {
		em = bd
		goto cb
	}
	ak = en
	goto e
b9:
	eo = 1
	goto ca
Y:
	if base.B2i32(ah != 3)|base.B2i32(aw < 2) != 0 {
		E = ai
		goto P
	}
	eq = ai
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	if cc == 0 {
		E = ai
		goto P
	}
	if cc != l {
		eq = cc
		goto cc
	}
	ak = -1
	goto e
bL:
	bf = er
	es = be
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == s {
		ak = 1
		goto e
	}
	et = es + 1
	eu = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if eu != 0 {
		bf = eu
		es = et
		goto cd
	}
	z = et
	ev = bf
	goto bM
bN:
	bg = ew
	ex = be
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == bg {
		goto j
	}
	ey = ex + 1
	ez = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if ez != 0 {
		bg = ez
		ex = ey
		goto ce
	}
	eA = bg
	aj = ey
	goto bO
bP:
	F = -2
	goto a
bQ:
	eJ = aj
	cf = s
	goto bS
bU:
	eW = z
	ch = r
	goto bW
bZ:
	e1 = 1
	iw = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if V == iw {
		ak = e1
		goto e
	}
	ix = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if ix == V {
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if iy != 1 {
		goto u
	}
	iz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if iz != 1 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if 0 <= cl {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if 0 <= cm {
		goto u
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if iA != iB {
		goto u
	}
	if cm < cl {
		goto q
	}
	if cm <= cl {
		goto u
	}
	goto j
b0:
	F = -2
	goto a
u:
	e2 = V
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e2)+24))
	if cn == 0 {
		goto j
	}
	if U != cn {
		e2 = cn
		goto cf
	}
	ak = e1
	goto e
aF:
	if a6 == a5 {
		at = a6
		goto N
	}
	bh = l0 + ea + 8
	co = x
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	N = 0
	if i == N {
		goto ch
	}
	if f == 0 {
		goto ci
	}
	if i == f {
		goto cj
	}
	W = 1
	iC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch iC - W {
	case 0:
		goto ck
	case 1:
		goto cl
	case 2, 3, 6, 7:
		goto cm
	default:
		n = i
		bl = N
		al = N
		bm = W
	case 17:
		ao = W
		goto l
	}
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(bn) {
		aL = N
		goto B
	}
	if int32(1)<<(uint(bn)%32)&408 == 0 {
		goto cn
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if fa != 0 {
		goto co
	}
	fc = f
cp:
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	if ct == 0 {
		aL = f
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if iM != 1 {
		aL = f
		goto B
	}
	cu = ct
	fd = 2
cq:
	iN = *(*int32)(unsafe.Add(a, uint32(cu)+40))
	if 0 <= iN {
		aL = f
		goto B
	}
	am = cu
	ay = fd
	cv = f
aj:
	if am == n {
		goto cr
	}
	if base.B2i32(ay != 3)|base.B2i32(uint32(al) < 2) != 0 {
		goto ak
	}
	fh = n
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if cw == 0 {
		goto ak
	}
	if cw != am {
		fh = cw
		goto cs
	}
v:
	H = 1
d:
	if base.B2i32(H == -2)|base.B2i32(0 <= H) != 0 {
		goto bK
	}
	fV = co + 1
	if l1-3 != fV {
		bh = bh + 4
		co = fV
		goto cg
	}
	at = a5
	goto N
ch:
	H = -2
	goto d
ci:
	H = -2
	goto d
cj:
	H = 0
	goto d
m:
	H = -1
	goto d
l:
	H = ao
	goto d
n:
	iT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if iT == u {
		goto v
	}
	iU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if iU == u {
		goto m
	}
	bp = 0
	fj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if fj != 0 {
		goto ct
	}
	A = bp
	fn = t
cu:
	fo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if fo != 0 {
		goto cv
	}
	fs = u
	an = bp
cw:
	if fs != fn {
		goto cx
	}
	if an <= A {
		cB = u
		az = an
		goto al
	}
	ft = (an - A) & 7
	if ft == 0 {
		goto cy
	}
	fu = an
	fv = u
	fw = ft
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	fy = fu - fx
	fz = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	fA = fw - fx
	if fA != 0 {
		fu = fy
		fv = fz
		fw = fA
		goto cz
	}
	fB = fy
	cA = fz
cA:
	if 4294967288 < uint32(A-an) {
		cB = cA
		az = A
		goto al
	}
	fC = fB
	fD = cA
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(fD)+20))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(i1)+20))
	fF = fC - 8
	if A < fF {
		fC = fF
		fD = fE
		goto cB
	}
	cB = fE
	az = A
al:
	if A <= az {
		cD = t
		goto am
	}
	fG = (A - az) & 7
	if fG == 0 {
		goto cC
	}
	fH = A
	fI = t
	fJ = fG
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 1
	fL = fH - fK
	fM = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	fN = fJ - fK
	if fN != 0 {
		fH = fL
		fI = fM
		fJ = fN
		goto cD
	}
	fO = fL
	cC = fM
cE:
	if 4294967288 < uint32(az-A) {
		cD = cC
		goto am
	}
	fP = fO
	fQ = cC
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(fQ)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+20))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(i8)+20))
	fS = fP - 8
	if az < fS {
		fP = fS
		fQ = fR
		goto cF
	}
	cD = fR
am:
	X = cD
	Y = cB
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if cE == cF {
		goto cH
	}
	if cE == 0 {
		goto cI
	}
	if cF != 0 {
		X = cF
		Y = cE
		goto cG
	}
	H = -2
	goto d
R:
	t = f
	u = i
	goto n
F:
	n = bi
	bl = i
	al = bj
	bm = bk
	goto Q
an:
	bi = e8
	bj = e9
	bk = 0
	goto F
cl:
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e8 = iJ
	e9 = 1
	goto an
cm:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if e4 != 0 {
		goto cJ
	}
	e6 = i
cK:
	cr = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	if cr == 0 {
		goto cL
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if iH != 1 {
		goto cM
	}
	cs = cr
	e7 = 2
cN:
	iI = *(*int32)(unsafe.Add(a, uint32(cs)+40))
	if iI < 0 {
		e8 = cs
		e9 = e7
		goto an
	}
	bi = i
	bj = 0
	bk = W
	goto F
ck:
	iD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if iD != 1 {
		n = i
		bl = N
		al = N
		bm = W
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= cp {
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= cq {
		goto R
	}
	iE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if iE != iF {
		goto R
	}
	if cq < cp {
		goto v
	}
	if !(cq <= cp) {
		goto m
	}
	n = i
	bl = 0
	al = N
	bm = W
	goto Q
cJ:
	aJ = e4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if iG == 1 {
		cs = aJ
		e7 = 3
		goto cN
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if e5 != 0 {
		aJ = e5
		goto cO
	}
	e6 = aJ
	goto cK
cL:
	bi = i
	bj = N
	bk = W
	goto F
cM:
	bi = i
	bj = N
	bk = W
	goto F
S:
	iP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if iP != 1 {
		t = G
		u = n
		goto n
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if iQ != 1 {
		t = G
		u = n
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cy {
		t = G
		u = n
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if 0 <= cz {
		t = G
		u = n
		goto n
	}
	iR = *(*int32)(unsafe.Add(a, uint32(n)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if iR != iS {
		t = G
		u = n
		goto n
	}
	if cz < cy {
		goto v
	}
	if cz <= cy {
		t = G
		u = n
		goto n
	}
	goto m
B:
	if bm != 0 {
		G = f
		goto S
	}
	am = f
	ay = 0
	cv = aL
	goto aj
cn:
	if bn == 2 {
		iK = *(*int32)(unsafe.Add(a, uint32(f)+20))
		am = iK
		ay = 1
		cv = f
		goto aj
	}
	if bn != 18 {
		aL = N
		goto B
	}
	goto v
co:
	aK = fa
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if iL == 1 {
		cu = aK
		fd = 3
		goto cq
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if fb != 0 {
		aK = fb
		goto cP
	}
	fc = aK
	goto cp
cr:
	if ay == al {
		goto cQ
	}
	if al < ay {
		goto cR
	}
	fg = -1
cS:
	H = fg
	goto d
cQ:
	fe = cv
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = -1
	bo = *(*int32)(unsafe.Add(a, uint32(fe)+28))
	if bo == 0 {
		ao = ff
		goto l
	}
	if bo == bl {
		goto v
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if iO != 1 {
		fe = bo
		goto cT
	}
	ao = ff
	goto l
cR:
	fg = 1
	goto cS
ak:
	if base.B2i32(al != 3)|base.B2i32(ay < 2) != 0 {
		G = am
		goto S
	}
	fi = am
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	if cx == 0 {
		G = am
		goto S
	}
	if cx != n {
		fi = cx
		goto cU
	}
	ao = -1
	goto l
ct:
	bq = fj
	fk = bp
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == u {
		ao = 1
		goto l
	}
	fl = fk + 1
	fm = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if fm != 0 {
		bq = fm
		fk = fl
		goto cV
	}
	A = fl
	fn = bq
	goto cu
cv:
	br = fo
	fp = bp
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == br {
		goto m
	}
	fq = fp + 1
	fr = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if fr != 0 {
		br = fr
		fp = fq
		goto cW
	}
	fs = br
	an = fq
	goto cw
cx:
	H = -2
	goto d
cy:
	fB = an
	cA = u
	goto cA
cC:
	fO = A
	cC = t
	goto cE
cH:
	fT = 1
	i9 = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if Y == i9 {
		ao = fT
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if ja == Y {
		goto m
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if jb != 1 {
		goto w
	}
	jc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if jc != 1 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if 0 <= cG {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if 0 <= cH {
		goto w
	}
	jd = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	je = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if jd != je {
		goto w
	}
	if cH < cG {
		goto v
	}
	if cH <= cG {
		goto w
	}
	goto m
cI:
	H = -2
	goto d
w:
	fU = Y
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(fU)+24))
	if cI == 0 {
		goto m
	}
	if X != cI {
		fU = cI
		goto cX
	}
	ao = fT
	goto l
aT:
	aP = cJ + 2
	goto C
aH:
	J = -2
	goto b
aI:
	J = -2
	goto b
aJ:
	J = 0
	goto b
o:
	J = -1
	goto b
f:
	J = as
	goto b
p:
	jw = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if jw == w {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if jx == w {
		goto o
	}
	bA = 0
	gb = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if gb != 0 {
		goto cY
	}
	B = bA
	gf = v
cZ:
	gg = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if gg != 0 {
		goto c0
	}
	gk = w
	ar = bA
c1:
	if gk != gf {
		goto c2
	}
	if ar <= B {
		cW = w
		aB = ar
		goto ao
	}
	gl = (ar - B) & 7
	if gl == 0 {
		goto c3
	}
	gm = ar
	gn = w
	gp = gl
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = 1
	gr = gm - gq
	gs = *(*int32)(unsafe.Add(a, uint32(gn)+20))
	gt = gp - gq
	if gt != 0 {
		gm = gr
		gn = gs
		gp = gt
		goto c4
	}
	gu = gr
	cV = gs
c5:
	if 4294967288 < uint32(B-ar) {
		cW = cV
		aB = B
		goto ao
	}
	gv = gu
	gw = cV
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(gw)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+20))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(jE)+20))
	gy = gv - 8
	if B < gy {
		gv = gy
		gw = gx
		goto c6
	}
	cW = gx
	aB = B
ao:
	if B <= aB {
		cY = v
		goto ap
	}
	gz = (B - aB) & 7
	if gz == 0 {
		goto c7
	}
	gA = B
	gB = v
	gC = gz
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = 1
	gE = gA - gD
	gF = *(*int32)(unsafe.Add(a, uint32(gB)+20))
	gG = gC - gD
	if gG != 0 {
		gA = gE
		gB = gF
		gC = gG
		goto c8
	}
	gH = gE
	cX = gF
c9:
	if 4294967288 < uint32(aB-B) {
		cY = cX
		goto ap
	}
	gI = gH
	gJ = cX
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+20))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+20))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(jL)+20))
	gL = gI - 8
	if aB < gL {
		gI = gL
		gJ = gK
		goto da
	}
	cY = gK
ap:
	aa = cY
	ab = cW
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if cZ == c0 {
		goto dc
	}
	if cZ == 0 {
		goto dd
	}
	if c0 != 0 {
		aa = c0
		ab = cZ
		goto db
	}
	J = -2
	goto b
T:
	v = g
	w = j
	goto p
G:
	o = bt
	bw = j
	ap = bu
	bx = bv
	goto J
aq:
	bt = f0
	bu = f1
	bv = 0
	goto G
aL:
	jm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f0 = jm
	f1 = 1
	goto aq
aM:
	fW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if fW != 0 {
		goto de
	}
	fY = j
df:
	cM = *(*int32)(unsafe.Add(a, uint32(fY)+20))
	if cM == 0 {
		goto dg
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if jk != 1 {
		goto dh
	}
	cN = cM
	fZ = 2
di:
	jl = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	if jl < 0 {
		f0 = cN
		f1 = fZ
		goto aq
	}
	bt = j
	bu = 0
	bv = Z
	goto G
aK:
	jg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jg != 1 {
		o = j
		bw = O
		ap = O
		bx = Z
		goto J
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= cK {
		goto T
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= cL {
		goto T
	}
	jh = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if jh != ji {
		goto T
	}
	if cL < cK {
		goto r
	}
	if !(cL <= cK) {
		goto o
	}
	o = j
	bw = 0
	ap = O
	bx = Z
	goto J
de:
	aM = fW
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if jj == 1 {
		cN = aM
		fZ = 3
		goto di
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	if fX != 0 {
		aM = fX
		goto dj
	}
	fY = aM
	goto df
dg:
	bt = j
	bu = O
	bv = Z
	goto G
dh:
	bt = j
	bu = O
	bv = Z
	goto G
U:
	js = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if js != 1 {
		v = I
		w = o
		goto p
	}
	jt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if jt != 1 {
		v = I
		w = o
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= cT {
		v = I
		w = o
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if 0 <= cU {
		v = I
		w = o
		goto p
	}
	ju = *(*int32)(unsafe.Add(a, uint32(o)+32))
	jv = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if ju != jv {
		v = I
		w = o
		goto p
	}
	if cU < cT {
		goto r
	}
	if cU <= cT {
		v = I
		w = o
		goto p
	}
	goto o
z:
	if bx != 0 {
		I = g
		goto U
	}
	aq = g
	aA = 0
	cQ = aO
	goto Z
aN:
	if by == 2 {
		jn = *(*int32)(unsafe.Add(a, uint32(g)+20))
		aq = jn
		aA = 1
		cQ = g
		goto Z
	}
	if by != 18 {
		aO = O
		goto z
	}
	goto r
aO:
	aN = f2
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if jo == 1 {
		cP = aN
		f5 = 3
		goto aQ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if f3 != 0 {
		aN = f3
		goto dk
	}
	f4 = aN
	goto aP
aR:
	if aA == ap {
		goto dl
	}
	if ap < aA {
		goto dm
	}
	f8 = -1
dn:
	J = f8
	goto b
dl:
	f6 = cQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = -1
	bz = *(*int32)(unsafe.Add(a, uint32(f6)+28))
	if bz == 0 {
		as = f7
		goto f
	}
	if bz == bw {
		goto r
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if jr != 1 {
		f6 = bz
		goto do
	}
	as = f7
	goto f
dm:
	f8 = 1
	goto dn
aa:
	if base.B2i32(ap != 3)|base.B2i32(aA < 2) != 0 {
		I = aq
		goto U
	}
	ga = aq
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ga)+20))
	if cS == 0 {
		I = aq
		goto U
	}
	if cS != o {
		ga = cS
		goto dp
	}
	as = -1
	goto f
cY:
	bB = gb
	gc = bA
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB == w {
		as = 1
		goto f
	}
	gd = gc + 1
	ge = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if ge != 0 {
		bB = ge
		gc = gd
		goto dq
	}
	B = gd
	gf = bB
	goto cZ
c0:
	bC = gg
	gh = bA
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == bC {
		goto o
	}
	gi = gh + 1
	gj = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if gj != 0 {
		bC = gj
		gh = gi
		goto dr
	}
	gk = bC
	ar = gi
	goto c1
c2:
	J = -2
	goto b
c3:
	gu = ar
	cV = w
	goto c5
c7:
	gH = B
	cX = v
	goto c9
dc:
	gM = 1
	jM = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if ab == jM {
		as = gM
		goto f
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if jN == ab {
		goto o
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if jO != 1 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if jP != 1 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if 0 <= c1 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if 0 <= c2 {
		goto x
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if jQ != jR {
		goto x
	}
	if c2 < c1 {
		goto r
	}
	if c2 <= c1 {
		goto x
	}
	goto o
dd:
	J = -2
	goto b
x:
	gN = ab
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	if c3 == 0 {
		goto o
	}
	if aa != c3 {
		gN = c3
		goto ds
	}
	as = gM
	goto f
aU:
	aQ = l3
	goto aV
aW:
	dc = P
	ha = x
	goto aZ
aX:
	gT = 2
	bF = P
	c6 = P - gT
	c7 = P<<(uint(gT)%32) + aC - 4
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = bF - 1
	gU = 2
	gV = *(*int32)(unsafe.Add(a, uint32(aC+aR<<(uint(gU)%32))))
	aS = *(*int32)(unsafe.Add(a, uint32(aC+bF<<(uint(gU)%32))))
	m.StepsLeft = b - 1
	gW = Fn5565(m, gV, aS)
	a = m.M
	b = m.StepsLeft
	gX = 0
	if base.B2i32(gW == -2)|base.B2i32(gX <= gW) == gX {
		goto du
	}
dv:
	g8 = 1
	g9 = bF + g8
	if g9 != aQ {
		bF = g9
		c6 = c6 + g8
		c7 = c7 + 4
		goto dt
	}
	goto aY
du:
	gY = 0
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	gZ = Fn5565(m, aS, jU)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(gZ == -2)|base.B2i32(gY < gZ) != 0 {
		aT = gY
		goto V
	}
	m.StepsLeft = b - 1
	g0 = Fn5565(m, aS, gV)
	a = m.M
	b = m.StepsLeft
	g1 = 0
	if base.B2i32(g0 == -2)|base.B2i32(g1 <= g0) == g1 {
		goto dw
	}
	c8 = aR
	ac = int32(uint32(aR) >> 1)
	c9 = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aC+ac<<2)))
	m.StepsLeft = b - 1
	g2 = Fn5565(m, aS, jV)
	a = m.M
	b = m.StepsLeft
	g3 = 0
	if base.B2i32(g2 != -2)&base.B2i32(g2 <= g3) == g3 {
		goto dy
	}
	g5 = c8 - ac
	if uint32(g5) <= 1 {
		goto dz
	}
	g6 = c8
	da = ac
	g7 = g5
dA:
	c8 = g6
	ac = int32(uint32(g7)>>1) + da
	c9 = da
	goto dx
W:
	*(*int32)(unsafe.Add(a, uint32(aC+db<<2))) = aS
	goto dv
V:
	bH = c6
	bI = c7
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI+4))) = jW
	if bH == -1 {
		db = aT
		goto W
	}
	if uint32(aT) <= uint32(bH) {
		bH = bH - 1
		bI = bI - 4
		goto dB
	}
	db = aT
	goto W
dw:
	aT = aR
	goto V
ar:
	if uint32(aR) < uint32(bG) {
		db = bG
		goto W
	}
	aT = bG
	goto V
dz:
	bG = ac + 1
	goto ar
dy:
	g4 = ac - c9
	if 2 <= uint32(g4) {
		g6 = ac
		da = c9
		g7 = g4
		goto dA
	}
	bG = ac
	goto ar
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 2 <= uint32(hd) {
		goto dC
	}
dD:
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if hi == 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn24566(m, hi)
	a = m.M
	b = m.StepsLeft
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = hj
	hk = hj
	goto a1
dC:
	he = hd
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5568(m, l0, l4, he, l2)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto dG
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	hf = l4 + j3<<3
	hg = hf - 12
	j4 = *(*int32)(unsafe.Add(a, uint32(hg)))
	j5 = *(*int32)(unsafe.Add(a, uint32(hf-4)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = j4 + j5
	j6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	hh = 1
	dd = j6 - hh
	*(*int32)(unsafe.Add(a, uint32(l5))) = dd
	if uint32(hh) < uint32(dd) {
		he = dd
		goto dF
	}
	goto dD
dG:
	m.StepsLeft = b
	return 0
dE:
	m.StepsLeft = b
	return 0
}
func Fn5605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, I, J, h, K, i, y, L, q, N, O, j, r, z, s, t int32
	var P, A, u, Q, k, R, S, T, U, V, W, B, v, C, l, X int32
	var D, w, Y, n, Z, aa, ab, ac, ad, E, F, ae, x, G, af, g int32
	var ag, ah, o, ai, aj, ak, d, al, H, am int32
	var an, ao, ap, e, aq, ar, as, at, p, f float64
	c = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch I - 1 {
	case 0, 8:
		goto h
	default:
		H = c
	}
i:
	m.StepsLeft = b - 1
	Fn5573(m, l4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return H
h:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0, 8:
		goto j
	default:
		d = c
	}
b:
	m.StepsLeft = b - 1
	Fn5573(m, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = d
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K <= 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if i == 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	q = m.T0[L].(func(*base.Module, int32) int32)(m, y<<3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		d = c
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+132))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+128))
	m.StepsLeft = b - 1
	Fn5534(m, ai, 0, aj, 12, o+136)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		d = c
		goto b
	}
a:
	m.StepsLeft = b
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O <= 0 {
		g = c
		goto c
	}
	j = 0
	r = base.B2i32(l2 != j)
	z = base.B2i32(l1 == j)
	s = j
	t = c
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = *(*int32)(unsafe.Add(a, uint32(P+t<<2)))
	if A == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	u = Fn5491(m, A)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ap = Fn5578(m, u)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = ap
f:
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 0 {
		x = 1
		goto e
	}
	B = 0
	v = B
	C = B
	l = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(X+v)))
	if D == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	w = Fn5491(m, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	at = Fn5578(m, w)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = at
g:
	*(*float64)(unsafe.Add(a, uint32(l))) = p
	f = p
t:
	if base.F64_ne(f, f) != 0 {
		goto d
	}
	if r&base.B2i32(l1 != j) != 0 {
		goto u
	}
	if z|r == 0 {
		goto v
	}
	if z&r == 0 {
		goto w
	}
	if base.F64_lt(f, e) == 0 {
		goto d
	}
	g = 1
c:
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = g
	goto b
x:
	g = 0
	goto c
m:
	an = *(*float64)(unsafe.Add(a, _consts[72]))
	e = an
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto y
	}
z:
	ao = *(*float64)(unsafe.Add(a, _consts[72]))
	e = ao
	goto f
y:
	R = *(*int32)(unsafe.Add(a, uint32(k)+132))
	S = *(*int32)(unsafe.Add(a, uint32(k)+128))
	m.StepsLeft = b - 1
	Fn5534(m, R, 0, S, 12, k+136)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto z
e:
	G = t + 1
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if G < af {
		s = x
		t = G
		goto l
	}
	goto x
o:
	x = s
	goto e
A:
	x = E
	goto e
q:
	aq = *(*float64)(unsafe.Add(a, uint32(l)))
	f = aq
	goto t
r:
	ar = *(*float64)(unsafe.Add(a, _consts[72]))
	p = ar
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto B
	}
C:
	as = *(*float64)(unsafe.Add(a, _consts[72]))
	p = as
	goto g
B:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5534(m, Z, 0, aa, 12, n+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto C
d:
	E = 1
	F = C + E
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if F < ae {
		v = v + 4
		C = F
		l = l + 8
		goto p
	}
	goto A
u:
	if base.F64_gt(f, e) == 0 {
		goto d
	}
	g = 1
	goto c
v:
	if base.F64_ge(f, e) == 0 {
		goto d
	}
	g = 1
	goto c
w:
	if l1|l2|base.B2i32(base.F64_le(f, e) == 0) != 0 {
		goto d
	}
	g = 1
	goto c
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, o, p, q, r, s, t, b, u, h, g, i, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, j, R, k, S, l, n, T, U, V, f int32
	_ = U
	e = 0
	if base.B2i32(l2 == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if o != -554844497 {
		f = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if r != 0 {
		f = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if s != 0 {
		f = e
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = d - 1
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 152)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if b == 0 {
		f = e
		goto a
	}
	h = 0
	base.MemoryFill(m, b+12, h, int32(136))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b))) = -599541215
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	g = b + 20
	if c == h {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A != 0 {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B != 0 {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D != 0 {
		goto v
	}
w:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if F != 0 {
		goto z
	}
A:
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if G != 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if H != 0 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if I != 0 {
		goto F
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if J != 0 {
		goto H
	}
I:
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if K != 0 {
		goto J
	}
K:
	L = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if L != 0 {
		goto L
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if N != 0 {
		goto N
	}
O:
	O = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if O != 0 {
		goto P
	}
Q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if P != 0 {
		goto R
	}
S:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if Q != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3017
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j != 0 {
		goto V
	}
d:
	k = 3017
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3019
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 3020
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3021
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3022
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = S
	n = b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = T | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	m.StepsLeft = d - 1
	U = Fn5934(m, l0)
	a = m.M
	d = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	f = b
a:
	m.StepsLeft = d
	return f
c:
	m.StepsLeft = d
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 2991
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2992
	i = 2993
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2994
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2995
	l = l0
	n = l0
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2996
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2997
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2998
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2999
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3000
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3001
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 3002
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3003
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3004
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3005
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3006
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3007
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3008
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3009
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3010
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 3011
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3012
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 3013
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3014
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 3015
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 3016
	goto U
V:
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if j != R {
		k = 3018
		goto W
	}
	goto d
	goto d
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aM, h, f, c, aN, aO, aP, e, aQ, i, j, k, l, aR, n int32
	var aS, L, N, O, P, Q, R, S, s, t, T, U, V, W, o, u int32
	var X, Y, Z, aa, v, w, ab, ac, x, y, z, ad, ae, A, B, C int32
	var af, aT, aU, aV, d, ag, ah, g, aW, D, ai, p, aX, aY, aj, aZ int32
	var a0, a1, a2, a3, a4, ak, a5, al, am, E, an, a6, a7, F, a8, a9 int32
	var ba, bb, ao, ap, bc, q, aq, bd, be, bf, bg, bh, bi, ar, bj, as int32
	var at, G, au, bk, bl, H, bm, bn, bo, bp, bq, br, bs, av, aw, bt int32
	var ax, bu, ay, az, aA, aB, bv, bw, r, bx, aC, by, bz, bA, bB, bC int32
	var bD, aD, bE, I, aE, aF, aG, bF, J, bG, bH, bI, bJ, bK, bL, aH int32
	var aI, bM, bN, bO, bP, bQ, bR, bS, aJ, bT, bU, bV, bW, aK, aL int32
	_, _, _, _, _, _, _, _, _ = a3, ba, bh, br, bC, bK, bO, bR, bV
	K = 0
	aM = m.G0
	h = aM - 16
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == K {
		goto g
	}
	e = l3
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if i != 0 {
		goto i
	}
j:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ah - 2 {
	case 0, 19, 20, 21, 22:
		goto k
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		D = ag
		goto e
	case 2, 3, 12:
		g = 36
		goto b
	case 4, 5, 6:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15, 23:
		goto o
	case 24:
		goto p
	default:
	}
	if ah != 2000 {
		D = ag
		goto e
	}
p:
	g = 20
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	D = aW
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	m.StepsLeft = b - 1
	Fn5889(m, l0, D, 3069, 2, ai, p, p, 9069866, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aL = p
q:
	m.G0 = h + 16
	m.StepsLeft = b
	return aL
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	aO = Fn5134(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		e = aO
		goto h
	}
a:
	m.StepsLeft = b
	return 0
r:
	if 0 <= l2 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 1073741824 {
		goto t
	}
	ax = q
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az <= ay {
		goto v
	}
	aA = az
w:
	m.StepsLeft = b - 1
	aB = Fn5136(m, bu, aA-1, ax)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	r = Fn5134(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bA = Fn5132(m, aC, f, 0, by, bz, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn5135(m, aC, bA, r)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if 0 < bE {
		goto x
	}
y:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bO = Fn5137(m, bN, r, f, aB)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bR = Fn5138(m, bQ, r, e, aB)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
c:
	aJ = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bT == aJ {
		goto z
	}
	aK = aJ
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = e
	aL = aK
	goto q
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = 0
	aR = m.G0
	n = aR - 16
	m.G0 = n
	if base.B2i32(i == l)|base.B2i32(j == l) != 0 {
		d = l
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aS == 0 {
		d = l
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	N = base.I32_rotl(L, int32(15))
	O = L ^ 15104
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P != 0 {
		goto B
	}
	V = N
	W = O
C:
	o = W * 9
	u = base.I32_rotl(V+o, int32(7)) * 5
	if k == 0 {
		x = u
		y = o
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		x = u
		y = o
		goto f
	}
	Y = X
	Z = u
	aa = o
	v = k + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = (aa + Y&255) * 9
	ab = base.I32_rotl(w+Z, int32(7)) * 5
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ac != 0 {
		Y = ac
		Z = ab
		aa = w
		v = v + 1
		goto D
	}
	x = ab
	y = w
f:
	z = 0
	ad = y * 9
	ae = 5
	A = base.I32_rotl(x+ad, int32(7)) * ae
	B = A ^ ad + base.I32_rotl(A, int32(14))
	C = B ^ A + base.I32_rotl(B, int32(26))
	af = C ^ B + base.I32_rotl(C, ae)
	m.StepsLeft = b - 1
	aT = Fn5157(m, i, j, k, z, af^C+base.I32_rotl(af, int32(24)), n+12)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aU == z {
		d = z
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	d = aV
d:
	m.G0 = n + 16
	if d != 0 {
		goto r
	}
	goto j
B:
	Q = P
	R = N
	S = O
	s = j + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = (S + Q&255) * 9
	T = base.I32_rotl(t+R, int32(7)) * 5
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if U != 0 {
		Q = U
		R = T
		S = t
		s = s + 1
		goto E
	}
	V = T
	W = t
	goto C
n:
	g = 32
	goto b
l:
	g = 16
	goto b
o:
	g = 24
	goto b
k:
	g = 12
	goto b
m:
	g = 52
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	aj = Fn5137(m, aY, f, 0, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	a3 = Fn5132(m, a0, aj, e, a1, a2, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if a5 <= 0 {
		goto c
	}
	al = 0
	am = ak
	E = al
	an = al
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	F = *(*int32)(unsafe.Add(a, uint32(a7+E)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	m.StepsLeft = b - 1
	ba = Fn5132(m, a6, aj, e, a8, a9, F)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ao = an + 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ao < bc {
		am = ap
		E = E + 4
		an = ao
		goto F
	}
	goto c
t:
	if q != 1 {
		ax = q - 1
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bf = Fn5132(m, aq, f, 0, bd, be, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn5135(m, aq, bf, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bj <= 0 {
		goto c
	}
	as = 0
	at = ar
	G = as
	au = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	H = *(*int32)(unsafe.Add(a, uint32(bl+G)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+52))
	m.StepsLeft = b - 1
	bo = Fn5132(m, bk, f, 0, bm, bn, H)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	br = Fn5135(m, bq, bo, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = au + 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if av < bt {
		at = aw
		G = G + 4
		au = av
		goto G
	}
	goto c
v:
	aA = ay
	goto w
x:
	I = 0
	aE = aD
	aF = K
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = *(*int32)(unsafe.Add(a, uint32(bF+I)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+52))
	m.StepsLeft = b - 1
	bI = Fn5132(m, aG, f, 0, bG, bH, J)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn5135(m, aG, bI, r)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aH = aF + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH < bM {
		I = I + 4
		aE = aI
		aF = aH
		goto H
	}
	goto y
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bV = Fn5135(m, bU, f, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = 1
	goto A
}
func Fn6461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var a6, e, a7, a8, a9, ba, t, bb, g, h, bc, G, bd, be, bf, bg int32
	var bh, H, ao, ap, aq, I, bi, ar, as, bj, J, bk, K, L, at, bl int32
	var bm, bn, bo, u, bp, N, au, i, bq, f, j, br, O, bs, bt, bu int32
	var bv, bw, bx, by, bz, P, v, Q, w, bA, bB, bC, bD, x, R, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, k, l, n, bM, y, av, aw, ax, bN int32
	var bO, bP, S, ay, az, aA, aB, z, bQ, T, aC, bR, bS, A, U, V int32
	var W, X, aD, aE, bT, bU, Y, bV, aF, aG, bW, c, d, aH, bX, bY int32
	var bZ, b0, b1, b2, aI, aJ, b3, b4, B, aK, aL, b5, b6, aM, aN, b7 int32
	var b8, b9, ca, cb, cc, o, p, cd, ce, cf, cg, ch, ci, q, r, s int32
	var cj, C, aO, aP, aQ, ck, cl, cm, Z, aR, aS, aT, aU, D, cn, aa int32
	var aV, co, cp, E, ab, ac, ad, ae, aW, aX, cq int32
	var cr, af, cs, dF, ct, dG, ag, cu, dH, cv, dI, cw, aY, cx, F, cy int64
	var dJ, cz, aZ, cA, dK, cB, dL, ah, cC, dM, cD, dN, cE, cF, a0, cG int64
	var ai, cH, dO, dP, cI, dQ, dR, aj, cJ, dS, dT, cK, dU, dV, cL, a1 int64
	var a2, a3, dW, dX, cM, a4, cN, dY, dZ, cO, d0, cP, d1, cQ, cR, a5 int64
	var cS, cT, d2, d3, cU, d4, d5, ak, cV, d6, d7, cW, d8, d9, cX, cY int64
	var cZ, c0, ea, eb, c1, c2, c3, ec, ed, c4, ee, ef, al, c5, eg, eh int64
	var c6, ei, ej, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, ek, el, dr, em, en, am, ds, eo, ep int64
	var dt, eq, er, du, dv, dw, dx, es, et, dy, dz, dA, eu, ev, dB, ew int64
	var ex, an, dC, ey, ez, dD, eA, eB, dE int64
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	*(*int32)(unsafe.Add(a, uint32(l0+l2<<3-4))) = a6
	e = l2 << 1
	if l2 < 2 {
		goto d
	}
	a7 = l2 << 2
	a8 = 4
	a9 = l0 + a8
	ba = l1 + a8
	t = l2 - 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = 0
	if t <= 0 {
		goto g
	}
	if 4 <= uint32(t) {
		goto h
	}
	ao = a9
	ap = ba
	aq = t
	cx = cr
i:
	F = base.I64_extend_i32_u(bb)
	I = 0
	cy = cx
	bi = aq
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(ap+I))))
	cz = dJ*F + cy
	*(*uint32)(unsafe.Add(a, uint32(ao+I))) = uint32(cz)
	ar = I + 4
	aZ = int64(uint64(cz) >> 32)
	as = bi - 1
	if as != 0 {
		I = ar
		cy = aZ
		bi = as
		goto j
	}
	if uint32(aq) < 4 {
		a0 = aZ
		goto e
	}
	bj = 0
	J = bj
	bk = bj
	cA = aZ
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + (ao + ar)
	L = J + (ap + ar)
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	cB = dK*F + cA
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(cB)
	at = 4
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(L+at))))
	ah = 32
	cC = dL*F + int64(uint64(cB)>>(uint(ah)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+at))) = uint32(cC)
	bl = 8
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(L+bl))))
	cD = dM*F + int64(uint64(cC)>>(uint(ah)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+bl))) = uint32(cD)
	bm = 12
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(L+bm))))
	cE = dN*F + int64(uint64(cD)>>(uint(ah)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+bm))) = uint32(cE)
	cF = int64(uint64(cE) >> (uint(ah) % 64))
	bn = bk + at
	if as != bn {
		J = J + 16
		bk = bn
		cA = cF
		goto k
	}
	a0 = cF
e:
	bo = base.I32_wrap_i64(a0)
l:
	*(*int32)(unsafe.Add(a, uint32(l0+a7))) = bo
	if l2 == 2 {
		goto d
	}
	u = l1 + 8
	bp = t
	N = l0 + 12
	au = l0 + a7 + 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = bp - 1
	bq = *(*int32)(unsafe.Add(a, uint32(u-4)))
	cG = 0
	if i <= 0 {
		goto n
	}
	if 4 <= uint32(i) {
		goto o
	}
	v = N
	Q = u
	w = i
	a2 = cG
p:
	a3 = base.I64_extend_i32_u(bq)
	if w&1 != 0 {
		goto q
	}
	bB = v
	bC = Q
	a4 = a2
	bD = w
r:
	if w == 1 {
		a5 = a4
		goto f
	}
	x = bB
	R = bC
	bE = bD
	cN = a4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	cO = cN + dY + dZ*a3
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(cO)
	bF = 4
	bG = x + bF
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(bG))))
	cP = 32
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(R+bF))))
	cQ = d0 + int64(uint64(cO)>>(uint(cP)%64)) + d1*a3
	*(*uint32)(unsafe.Add(a, uint32(bG))) = uint32(cQ)
	cR = int64(uint64(cQ) >> (uint(cP) % 64))
	bH = 8
	bI = bE - 2
	if bI != 0 {
		x = x + bH
		R = R + bH
		bE = bI
		cN = cR
		goto s
	}
	a5 = cR
f:
	bJ = base.I32_wrap_i64(a5)
t:
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ
	bK = 4
	if 1 < uint32(i) {
		u = u + bK
		bp = i
		N = N + 8
		au = au + bK
		goto m
	}
d:
	cS = 0
	bL = 0
	if e <= bL {
		goto a
	}
	if 4 <= uint32(e) {
		goto u
	}
	ay = l0
	az = l0
	aA = l0
	aB = e
	cZ = cS
v:
	c0 = cZ
	z = bL
	bQ = aB
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(aA+z))))
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(az+z))))
	c1 = ea + (c0 + eb)
	*(*uint32)(unsafe.Add(a, uint32(ay+z))) = uint32(c1)
	c2 = int64(uint64(c1) >> 32)
	T = z + 4
	aC = bQ - 1
	if aC != 0 {
		c0 = c2
		z = T
		bQ = aC
		goto w
	}
	if uint32(aB) < 4 {
		goto a
	}
	bR = 0
	bS = bR
	c3 = c2
	A = bR
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = A + (ay + T)
	V = A + (aA + T)
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	W = A + (az + T)
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	c4 = ec + (c3 + ed)
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(c4)
	X = 4
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(V+X))))
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(W+X))))
	al = 32
	c5 = ee + (ef + int64(uint64(c4)>>(uint(al)%64)))
	*(*uint32)(unsafe.Add(a, uint32(U+X))) = uint32(c5)
	aD = 8
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(V+aD))))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(W+aD))))
	c6 = eg + (eh + int64(uint64(c5)>>(uint(al)%64)))
	*(*uint32)(unsafe.Add(a, uint32(U+aD))) = uint32(c6)
	aE = 12
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(V+aE))))
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(W+aE))))
	c7 = ei + (ej + int64(uint64(c6)>>(uint(al)%64)))
	*(*uint32)(unsafe.Add(a, uint32(U+aE))) = uint32(c7)
	bT = bS + X
	if aC != bT {
		bS = bT
		c3 = int64(uint64(c7) >> (uint(al) % 64))
		A = A + 16
		goto x
	}
a:
	if l2 <= 0 {
		goto b
	}
	if uint32(l2) < 4 {
		goto y
	}
	bU = 4
	Y = l2 - bU
	if Y&bU == 0 {
		goto z
	}
	bV = l2
	aF = l3
	aG = l1
A:
	if 4 <= uint32(Y) {
		goto B
	}
	aJ = Y
	b3 = aF
	b4 = aG
C:
	if aJ == 0 {
		goto b
	}
	B = aJ
	aK = b3
	aL = b4
D:
	b5 = B & 3
	if b5 == 0 {
		goto E
	}
	b6 = b5
	aM = aK
	aN = aL
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	*(*int64)(unsafe.Add(a, uint32(aM))) = dk * dk
	b7 = aM + 8
	b8 = aN + 4
	b9 = b6 - 1
	if b9 != 0 {
		b6 = b9
		aM = b7
		aN = b8
		goto F
	}
	ca = b7
	cb = b8
	cc = B & -4
G:
	if uint32(B) < 4 {
		goto b
	}
	o = ca
	p = cb
	cd = cc
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(o))) = dl * dl
	ce = 8
	cf = 4
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(p+cf))))
	*(*int64)(unsafe.Add(a, uint32(o+ce))) = dm * dm
	cg = 16
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(p+ce))))
	*(*int64)(unsafe.Add(a, uint32(o+cg))) = dn * dn
	do = int64(*(*uint32)(unsafe.Add(a, uint32(p+12))))
	*(*int64)(unsafe.Add(a, uint32(o+24))) = do * do
	ch = cd - cf
	if ch != 0 {
		o = o + 32
		p = p + cg
		cd = ch
		goto H
	}
b:
	dp = 0
	ci = 0
	if e <= ci {
		goto c
	}
	if 4 <= uint32(e) {
		goto I
	}
	aR = l0
	aS = l0
	aT = l3
	aU = e
	dw = dp
J:
	dx = dw
	D = ci
	cn = aU
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int64(*(*uint32)(unsafe.Add(a, uint32(aT+D))))
	et = int64(*(*uint32)(unsafe.Add(a, uint32(aS+D))))
	dy = es + (dx + et)
	*(*uint32)(unsafe.Add(a, uint32(aR+D))) = uint32(dy)
	dz = int64(uint64(dy) >> 32)
	aa = D + 4
	aV = cn - 1
	if aV != 0 {
		dx = dz
		D = aa
		cn = aV
		goto K
	}
	if uint32(aU) < 4 {
		goto c
	}
	co = 0
	cp = co
	dA = dz
	E = co
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = E + (aR + aa)
	ac = E + (aT + aa)
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	ad = E + (aS + aa)
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	dB = eu + (dA + ev)
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(dB)
	ae = 4
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(ac+ae))))
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(ad+ae))))
	an = 32
	dC = ew + (ex + int64(uint64(dB)>>(uint(an)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ab+ae))) = uint32(dC)
	aW = 8
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(ac+aW))))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(ad+aW))))
	dD = ey + (ez + int64(uint64(dC)>>(uint(an)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ab+aW))) = uint32(dD)
	aX = 12
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(ac+aX))))
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(ad+aX))))
	dE = eA + (eB + int64(uint64(dD)>>(uint(an)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ab+aX))) = uint32(dE)
	cq = cp + ae
	if aV != cq {
		cp = cq
		dA = int64(uint64(dE) >> (uint(an) % 64))
		E = E + 16
		goto L
	}
c:
	m.StepsLeft = b
	return
g:
	bo = 0
	goto l
h:
	af = base.I64_extend_i32_u(bb)
	g = a9
	h = ba
	bc = t
	cs = cr
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	ct = dF*af + cs
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(ct)
	G = 4
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(h+G))))
	ag = 32
	cu = dG*af + int64(uint64(ct)>>(uint(ag)%64))
	*(*uint32)(unsafe.Add(a, uint32(g+G))) = uint32(cu)
	bd = 8
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(h+bd))))
	cv = dH*af + int64(uint64(cu)>>(uint(ag)%64))
	*(*uint32)(unsafe.Add(a, uint32(g+bd))) = uint32(cv)
	be = 12
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(h+be))))
	cw = dI*af + int64(uint64(cv)>>(uint(ag)%64))
	*(*uint32)(unsafe.Add(a, uint32(g+be))) = uint32(cw)
	aY = int64(uint64(cw) >> (uint(ag) % 64))
	bf = 16
	bg = g + bf
	bh = h + bf
	H = bc - G
	if uint32(G) <= uint32(H) {
		g = bg
		h = bh
		bc = H
		cs = aY
		goto M
	}
	if H == 0 {
		a0 = aY
		goto e
	}
	ao = bg
	ap = bh
	aq = H
	cx = aY
	goto i
n:
	bJ = 0
	goto t
o:
	ai = base.I64_extend_i32_u(bq)
	f = N
	j = u
	br = i
	cH = cG
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	cI = cH + dO + dP*ai
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(cI)
	O = 4
	bs = f + O
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(j+O))))
	aj = 32
	cJ = dQ + dR*ai + int64(uint64(cI)>>(uint(aj)%64))
	*(*uint32)(unsafe.Add(a, uint32(bs))) = uint32(cJ)
	bt = 8
	bu = f + bt
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(j+bt))))
	cK = dS + dT*ai + int64(uint64(cJ)>>(uint(aj)%64))
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(cK)
	bv = 12
	bw = f + bv
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(j+bv))))
	cL = dU + dV*ai + int64(uint64(cK)>>(uint(aj)%64))
	*(*uint32)(unsafe.Add(a, uint32(bw))) = uint32(cL)
	a1 = int64(uint64(cL) >> (uint(aj) % 64))
	bx = 16
	by = f + bx
	bz = j + bx
	P = br - O
	if uint32(O) <= uint32(P) {
		f = by
		j = bz
		br = P
		cH = a1
		goto N
	}
	if P == 0 {
		a5 = a1
		goto f
	}
	v = by
	Q = bz
	w = P
	a2 = a1
	goto p
q:
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	cM = a2 + dW + dX*a3
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(cM)
	bA = 4
	bB = v + bA
	bC = Q + bA
	a4 = int64(uint64(cM) >> 32)
	bD = w - 1
	goto r
u:
	k = l0
	l = l0
	n = l0
	bM = e
	cT = cS
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	d3 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	cU = d2 + (cT + d3)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(cU)
	y = 4
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(n+y))))
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(l+y))))
	ak = 32
	cV = d4 + d5 + int64(uint64(cU)>>(uint(ak)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+y))) = uint32(cV)
	av = 8
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(n+av))))
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(l+av))))
	cW = d6 + d7 + int64(uint64(cV)>>(uint(ak)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+av))) = uint32(cW)
	aw = 12
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(n+aw))))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(l+aw))))
	cX = d8 + d9 + int64(uint64(cW)>>(uint(ak)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+aw))) = uint32(cX)
	cY = int64(uint64(cX) >> (uint(ak) % 64))
	ax = 16
	bN = k + ax
	bO = n + ax
	bP = l + ax
	S = bM - y
	if uint32(y) <= uint32(S) {
		k = bN
		l = bP
		n = bO
		bM = S
		cT = cY
		goto O
	}
	if S == 0 {
		goto a
	}
	ay = bN
	az = bP
	aA = bO
	aB = S
	cZ = cY
	goto v
y:
	B = l2
	aK = l3
	aL = l1
	goto D
z:
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c8 * c8
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c9 * c9
	da = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = da * da
	db = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = db * db
	bV = Y
	aF = l3 + 32
	aG = l1 + 16
	goto A
B:
	bW = bV
	c = aF
	d = aG
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(c))) = dc * dc
	aH = 8
	bX = 4
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(d+bX))))
	*(*int64)(unsafe.Add(a, uint32(c+aH))) = dd * dd
	bY = 16
	de = int64(*(*uint32)(unsafe.Add(a, uint32(d+aH))))
	*(*int64)(unsafe.Add(a, uint32(c+bY))) = de * de
	bZ = 24
	df = int64(*(*uint32)(unsafe.Add(a, uint32(d+12))))
	*(*int64)(unsafe.Add(a, uint32(c+bZ))) = df * df
	b0 = 32
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(d+bY))))
	*(*int64)(unsafe.Add(a, uint32(c+b0))) = dg * dg
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(d+20))))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = dh * dh
	di = int64(*(*uint32)(unsafe.Add(a, uint32(d+bZ))))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = di * di
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(d+28))))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = dj * dj
	b1 = c - -64
	b2 = d + b0
	aI = bW - aH
	if uint32(bX) <= uint32(aI) {
		bW = aI
		c = b1
		d = b2
		goto P
	}
	aJ = aI
	b3 = b1
	b4 = b2
	goto C
E:
	ca = aK
	cb = aL
	cc = B
	goto G
I:
	q = l0
	r = l0
	s = l3
	cj = e
	dq = dp
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	el = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	dr = ek + (dq + el)
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(dr)
	C = 4
	em = int64(*(*uint32)(unsafe.Add(a, uint32(s+C))))
	en = int64(*(*uint32)(unsafe.Add(a, uint32(r+C))))
	am = 32
	ds = em + en + int64(uint64(dr)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+C))) = uint32(ds)
	aO = 8
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(s+aO))))
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(r+aO))))
	dt = eo + ep + int64(uint64(ds)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aO))) = uint32(dt)
	aP = 12
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(s+aP))))
	er = int64(*(*uint32)(unsafe.Add(a, uint32(r+aP))))
	du = eq + er + int64(uint64(dt)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aP))) = uint32(du)
	dv = int64(uint64(du) >> (uint(am) % 64))
	aQ = 16
	ck = q + aQ
	cl = s + aQ
	cm = r + aQ
	Z = cj - C
	if uint32(C) <= uint32(Z) {
		q = ck
		r = cm
		s = cl
		cj = Z
		dq = dv
		goto Q
	}
	if Z == 0 {
		goto c
	}
	aR = ck
	aS = cm
	aT = cl
	aU = Z
	dw = dv
	goto J
}
func Fn6500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, l, b1, b2, b3, b4, u, au, Q, av, R, aw, d, S, b5 int32
	var v, w, ax, ay, b6, az, b7, aA, b8, T, U, x, V, aB, b9, aC int32
	var aD, ca, W, aE, g, aF, cb, aG, e, h, aH, y, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, z, n, A, o, aQ, aR, aS, aT, p, B, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cc, cd, ce, C, cf, D int32
	var X, i, j, k, a6, Y, a7, a8, a9, ba, bb, bc, Z, aa, bd, ab int32
	var be, ac, bf, ad, bg, ae, bh, af, ag, bi, bj, bk, E, F, G, H int32
	var q, I, bl, bm, bn, ah, bo, bp, bq, ai, br, J, K, L, aj, bs int32
	var bt, bu, bv, ak, bw, bx, by, bz, bA, al, bB, am, bC, bD, N, an int32
	var bE, r, bF, s, cg, ch, bG, bH, bI, ci, bJ, cj, bK, ao, bL, bM int32
	var bN, ck, bO, cl, t int32
	var bP, O, bQ, cm, cn, bR, co, cp, P, bS, cq, cr, bT, cs, ct, bU int64
	var ap, aq, ar, cu, cv, bV, as, bW, cw, cx, bX, cy, bY, cz, bZ, b0 int64
	var at int64
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if c == f {
		goto e
	}
	l = c << 1
	m.StepsLeft = b - 1
	b1 = Fn6517(m, l1, l)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 == 0 {
		t = f
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b3 ^ b4
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if 0 < c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	a5 = f
g:
	m.StepsLeft = b - 1
	cc = Fn6517(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if cc == 0 {
		t = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = cf + c<<2
	X = 0
	if c <= X {
		goto h
	}
	if 4 <= uint32(c) {
		goto i
	}
	F = C
	G = D
	H = u
	q = c
	I = X
j:
	if q&1 != 0 {
		goto k
	}
	bo = F
	bp = G
	bq = H
	ai = I
	br = q
l:
	if q == 1 {
		am = ai
		goto c
	}
	J = bo
	K = bp
	L = bq
	aj = ai
	bs = br
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	bu = bt - aj
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bu - bv
	ak = 4
	bw = *(*int32)(unsafe.Add(a, uint32(K+ak)))
	bx = base.B2i32(uint32(bu) < uint32(bv)) + base.B2i32(uint32(bt) < uint32(aj))
	by = bw - bx
	bz = *(*int32)(unsafe.Add(a, uint32(L+ak)))
	*(*int32)(unsafe.Add(a, uint32(J+ak))) = by - bz
	bA = base.B2i32(uint32(by) < uint32(bz)) + base.B2i32(uint32(bw) < uint32(bx))
	al = 8
	bB = bs - 2
	if bB != 0 {
		J = J + al
		K = K + al
		L = L + al
		aj = bA
		bs = bB
		goto m
	}
	am = bA
c:
	bC = am
n:
	bD = 1
	if c <= 0 {
		t = bD
		goto a
	}
	N = a5 - bC
	an = N ^ -1
	bE = 0
	if c != 1 {
		goto o
	}
	bL = bE
p:
	bM = bL << 2
	bN = C + bM
	ck = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = D + bM
	cl = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ck&an | cl&N
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
q:
	t = 1
a:
	m.StepsLeft = b
	return t
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto q
b:
	m.StepsLeft = b
	return 0
f:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = 1
	if l <= av {
		goto r
	}
	R = l
s:
	aw = R & 3
	if c != 1 {
		goto t
	}
	U = f
u:
	x = Q + U<<2
	V = U - au
	aB = aw
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b9 & (V >> 31)
	aC = 1
	aD = aB - aC
	if aD != 0 {
		x = x + 4
		V = V + aC
		aB = aD
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	W = 0
	aE = c
	g = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = g + c<<2
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = cb * ca
	bP = 0
	if c <= 0 {
		goto y
	}
	if 4 <= uint32(c) {
		goto z
	}
	n = g
	A = u
	o = c
	aq = bP
A:
	ar = base.I64_extend_i32_u(aG)
	if o&1 != 0 {
		goto B
	}
	aR = n
	aS = A
	as = aq
	aT = o
C:
	if o == 1 {
		at = as
		goto d
	}
	p = aR
	B = aS
	aU = aT
	bW = as
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bX = bW + cw + cx*ar
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(bX)
	aV = 4
	aW = p + aV
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	bY = 32
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(B+aV))))
	bZ = cy + int64(uint64(bX)>>(uint(bY)%64)) + cz*ar
	*(*uint32)(unsafe.Add(a, uint32(aW))) = uint32(bZ)
	b0 = int64(uint64(bZ) >> (uint(bY) % 64))
	aX = 8
	aY = aU - 2
	if aY != 0 {
		p = p + aX
		B = B + aX
		aU = aY
		bW = b0
		goto D
	}
	at = b0
d:
	aZ = base.I32_wrap_i64(at)
E:
	a0 = aZ + W
	a1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	a2 = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(aF))) = a2
	a3 = (base.B2i32(a0 != 0) | W) & base.B2i32(uint32(a2) <= uint32(a1))
	a4 = aE - 1
	if a4 != 0 {
		W = a3
		aE = a4
		g = g + 4
		goto x
	}
	a5 = a3
	goto g
r:
	R = av
	goto s
t:
	d = Q
	S = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 0 - au + S
	w = 31
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 & (v >> (uint(w) % 32))
	ax = 4
	ay = d + ax
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = b6 & ((v + 1) >> (uint(w) % 32))
	az = d + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = b7 & ((v + 2) >> (uint(w) % 32))
	aA = d + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b8 & ((v + 3) >> (uint(w) % 32))
	T = S + ax
	if R&2147483644 != T {
		d = d + 16
		S = T
		goto F
	}
	if aw == 0 {
		goto w
	}
	U = T
	goto u
y:
	aZ = 0
	goto E
z:
	O = base.I64_extend_i32_u(aG)
	e = g
	h = u
	aH = c
	bQ = bP
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	bR = bQ + cm + cn*O
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(bR)
	y = 4
	aI = e + y
	co = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(h+y))))
	P = 32
	bS = co + cp*O + int64(uint64(bR)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aI))) = uint32(bS)
	aJ = 8
	aK = e + aJ
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(h+aJ))))
	bT = cq + cr*O + int64(uint64(bS)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aK))) = uint32(bT)
	aL = 12
	aM = e + aL
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(aM))))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(h+aL))))
	bU = cs + ct*O + int64(uint64(bT)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aM))) = uint32(bU)
	ap = int64(uint64(bU) >> (uint(P) % 64))
	aN = 16
	aO = e + aN
	aP = h + aN
	z = aH - y
	if uint32(y) <= uint32(z) {
		e = aO
		h = aP
		aH = z
		bQ = ap
		goto G
	}
	if z == 0 {
		at = ap
		goto d
	}
	n = aO
	A = aP
	o = z
	aq = ap
	goto A
B:
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bV = aq + cu + cv*ar
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(bV)
	aQ = 4
	aR = n + aQ
	aS = A + aQ
	as = int64(uint64(bV) >> 32)
	aT = o - 1
	goto C
h:
	bC = 0
	goto n
i:
	i = C
	j = D
	k = u
	a6 = c
	Y = X
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = a7 - Y
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 - a9
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(j+ba)))
	if uint32(a7) < uint32(Y) {
		goto I
	}
	bc = 0
J:
	Z = bb + (bc - base.B2i32(uint32(a8) < uint32(a9)))
	aa = 4
	bd = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	*(*int32)(unsafe.Add(a, uint32(i+ba))) = Z - bd
	ab = 8
	be = *(*int32)(unsafe.Add(a, uint32(j+ab)))
	ac = be - base.B2i32(uint32(Z) < uint32(bd)) - base.B2i32(uint32(bb) < uint32(Z))
	bf = *(*int32)(unsafe.Add(a, uint32(k+ab)))
	*(*int32)(unsafe.Add(a, uint32(i+ab))) = ac - bf
	ad = 12
	bg = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	ae = bg - base.B2i32(uint32(ac) < uint32(bf)) - base.B2i32(uint32(be) < uint32(ac))
	bh = *(*int32)(unsafe.Add(a, uint32(k+ad)))
	*(*int32)(unsafe.Add(a, uint32(i+ad))) = ae - bh
	af = base.B2i32(uint32(bg) < uint32(ae)) + base.B2i32(uint32(ae) < uint32(bh))
	ag = 16
	bi = i + ag
	bj = k + ag
	bk = j + ag
	E = a6 - aa
	if uint32(aa) <= uint32(E) {
		i = bi
		j = bk
		k = bj
		a6 = E
		Y = af
		goto H
	}
	if E == 0 {
		am = af
		goto c
	}
	F = bi
	G = bk
	H = bj
	q = E
	I = af
	goto j
I:
	bc = -1
	goto J
k:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	bm = bl - I
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bm - bn
	ah = 4
	bo = F + ah
	bp = G + ah
	bq = H + ah
	ai = base.B2i32(uint32(bm) < uint32(bn)) + base.B2i32(uint32(bl) < uint32(I))
	br = q - 1
	goto l
o:
	r = D
	bF = bE
	s = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cg&an | ch&N
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	bH = 4
	bI = s + bH
	ci = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = r + bH
	cj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ci&an | cj&N
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	bK = 8
	ao = bF + 2
	if c&2147483646 != ao {
		r = r + bK
		bF = ao
		s = s + bK
		goto K
	}
	if c&1 == 0 {
		t = bD
		goto a
	}
	bL = ao
	goto p
}
func Fn6704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d, t, ar, e, u, as, v, w, at, f, x, y, z, A, au int32
	var B, C, D, E, F, h, G, H, I, J, K, i, L, N, O, P int32
	var av, aw, ax, Q, R, c, S, ay, az, aA, aB, j, T, U, V, W int32
	var k, X, Y, Z, aa, ab, l, ac, ad, ae, af, aC, aD, aE, ag, aF int32
	var ah, aG, aH, aI, g int32
	var ai, n, aj, o, p, ak, al, am, q, an, r, s, ao, ap int64
	aq = m.G0
	d = aq - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = t - ar
	if e != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u&1 != 0 {
		g = 0
		goto b
	}
	if u&2 == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = as - v
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == at {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av&1 == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
k:
	Q = 0
	R = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = Q + 1
	S = int32(uint32(R) >> 8)
	if S != 0 {
		Q = c
		R = S
		goto l
	}
	if 8 < uint32(c) {
		goto e
	}
	m.StepsLeft = b - 1
	ay = Fn6703(m, l0, c, d+8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA + c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB + c
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto f
	}
	am = base.I64_extend_i32_u(e)
	T = c & 3
	if T == 0 {
		goto m
	}
	U = c
	V = T
	q = am
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	k = U - W
	X = k + j
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(q)
	an = int64(uint64(q) >> 8)
	Y = V - W
	if Y != 0 {
		U = k
		V = Y
		q = an
		goto n
	}
	Z = k
	aa = X
	r = an
o:
	if 4 <= uint32(c) {
		goto p
	}
	ap = r
q:
	if ap == 0 {
		goto f
	}
	g = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t - v
	goto h
e:
	g = 0
	goto b
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH
	m.StepsLeft = b - 1
	Fn11761(m, l1, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	g = 1
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto r
	}
	A = x
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = A + au
	ai = base.I64_extend_i32_u(e)
	C = f & 3
	if C == 0 {
		goto t
	}
	D = f
	E = C
	n = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	h = D - F
	G = h + B
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(n)
	aj = int64(uint64(n) >> 8)
	H = E - F
	if H != 0 {
		D = h
		E = H
		n = aj
		goto u
	}
	I = h
	J = G
	o = aj
v:
	if 4 <= uint32(f) {
		goto w
	}
	al = o
x:
	if al == 0 {
		goto a
	}
	g = 0
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto a
	}
	A = z
	goto s
t:
	I = f
	J = f + B
	o = ai
	goto v
w:
	K = I
	i = J - 4
	p = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = base.I32_wrap_i64(p)
	N = 16711935
	*(*int32)(unsafe.Add(a, uint32(i))) = base.I32_rotr(L&N, int32(8)) | base.I32_rotr(L, int32(24))&N
	O = 4
	ak = int64(uint64(p) >> 32)
	P = K - O
	if P != 0 {
		K = P
		i = i - O
		p = ak
		goto y
	}
	al = ak
	goto x
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ax&2 != 0 {
		goto a
	}
	goto k
c:
	m.StepsLeft = b
	return 0
f:
	if uint32(e) < 128 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn6703(m, l0, 1, d+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE + ag
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF + ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 0 {
		goto a
	}
	aG = c | 128
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aG)
	goto a
m:
	Z = c
	aa = c + j
	r = am
	goto o
p:
	ab = Z
	l = aa - 4
	s = r
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = base.I32_wrap_i64(s)
	ad = 16711935
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_rotr(ac&ad, int32(8)) | base.I32_rotr(ac, int32(24))&ad
	ae = 4
	ao = int64(uint64(s) >> 32)
	af = ab - ae
	if af != 0 {
		ab = af
		l = l - ae
		s = ao
		goto A
	}
	ap = ao
	goto q
z:
	g = 0
	goto b
}
func Fn6864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, W, c, f, z, k, X, l, A, Y, Z, aa, ab, g, B, C int32
	var D, n, ac, ad, o, ae, p, E, q, F, af, ag, ah, ai, G, H int32
	var I, aj, J, i, ak, h, al, am, an, r, s, K, ao, ap, aq, ar int32
	var L, as, at, N, O, P, t, u, j, au, av, v, Q, w, aw, R int32
	var x, S, ax, ay, az, aA, aB, aC, aD, aE, d, T, U, V, e int32
	_ = am
	y = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(y)
	f = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if l1&64 != 0 {
		goto g
	}
	g = y
h:
	if l1&128 == 0 {
		goto i
	}
j:
	n = -1
	m.StepsLeft = a - 1
	ac = Fn6863(m, l0, 9014452, 1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		d = n
		goto c
	}
	if l1&512 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aj
	J = c + 20
	m.StepsLeft = a - 1
	i = Fn6626(m, J, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if i <= 0 {
		d = n
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn11757(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if h == 0 {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	m.StepsLeft = a - 1
	am = Fn6626(m, J, c+16)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l0 == 0 {
		goto l
	}
	r = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = c + 30
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r+h))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(K&15)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(b, uint32(s)+1)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(K)>>4))+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ap)
	m.StepsLeft = a - 1
	aq = Fn6863(m, l0, s, 2)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto n
	}
	L = r + 1
	if L != i {
		r = L
		goto m
	}
l:
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = i << 1
	if N < 0 {
		goto d
	}
	d = N | 1
c:
	T = -1
	if uint32(g^2147483647) < uint32(d) {
		goto o
	}
	U = d + g
p:
	if d < 0 {
		goto q
	}
	V = U
r:
	e = V
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
g:
	z = -1
	if f&-9 == 258 {
		goto s
	}
	k = f
t:
	if 30 < uint32(k) {
		goto u
	}
	X = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[74])))
	l = X
v:
	m.StepsLeft = a - 1
	A = Fn24553(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Y = Fn6863(m, l0, l, A)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = z
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn6863(m, l0, 8927027, 1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		e = z
		goto b
	}
	g = A + 1
	goto h
s:
	k = f & 10
	goto t
u:
	l = 8987015
	goto v
a:
	m.StepsLeft = a
	return 0
d:
	d = -1
	goto c
e:
	j = -1
	au = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	av = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l1&16 != 0 {
		goto w
	}
	v = u
x:
	Q = l1 & 1039
	m.StepsLeft = a - 1
	w = Fn6865(m, au, av, v, Q, c+15, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if base.B2i32(w < 0)|base.B2i32(2147483645-g < w) != 0 {
		e = j
		goto b
	}
	R = w + g
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if x != 0 {
		goto y
	}
	S = R
z:
	if l0 == 0 {
		goto f
	}
	if x != 0 {
		goto A
	}
B:
	az = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	aA = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	aB = Fn6865(m, az, aA, v, Q, 0, l0)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		e = j
		goto b
	}
	if x == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aD = Fn6863(m, l0, 9025811, 1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		e = j
		goto b
	}
f:
	e = S
	goto b
C:
	O = int32(*(*int8)(unsafe.Add(b, uint32(f)+uint32(_consts[75]))))
	if f == 12 {
		goto D
	}
	P = O | 8
E:
	t = P
	u = O
	goto e
i:
	B = 9
	C = 1
	if l1&32 != 0 {
		t = B
		u = C
		goto e
	}
	D = 1
	if base.B2i32(D<<(uint(f)%32)&706998271 == 0)&base.B2i32(uint32(f-D) <= 29) != 0 {
		goto C
	}
	if l1&256 == 0 {
		t = B
		u = C
		goto e
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l0 != 0 {
		goto F
	}
G:
	I = o << 1
	if I < 0 {
		goto d
	}
	d = I | 1
	goto c
F:
	if o != 0 {
		goto H
	}
	d = 1
	goto c
I:
	p = ae
	E = o
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + 20
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(F&15)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(b, uint32(q)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(F)>>4))+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(ag)
	m.StepsLeft = a - 1
	ah = Fn6863(m, l0, q, 2)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto d
	}
	G = 1
	H = E - G
	if H != 0 {
		p = p + G
		E = H
		goto J
	}
	goto G
H:
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	goto I
n:
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
D:
	P = 1
	goto E
w:
	v = t
	goto x
y:
	S = R + 2
	goto z
A:
	m.StepsLeft = a - 1
	ax = Fn6863(m, l0, 9025811, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = j
		goto b
	}
	goto B
o:
	U = T
	goto p
q:
	V = T
	goto r
}
func Fn7000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, ah, B, x, ai, aj, I, J, z, v, A, ak, K, L, D, y int32
	var j, f, al, N, O, e, am, g, an, ao, P, ap, Q, aq, c, h int32
	var ar, i, as, u, at, au, av, w, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, C, aF, aG, R, aH, E, F, G, S, T, U, V, W, k, l int32
	var n, o, p, q, r, s, t, aI, aJ, X, aK, aL, Y, Z, aa, ab int32
	var ac, ad, ae, H, aM, aN, aO, aP, aQ, aR, aS, aT, aU, af, aV, aW int32
	var aX, aY, ag int32
	d = 0
	ah = m.G0
	B = ah - 16
	m.G0 = B
	if l1 <= d {
		goto d
	}
	x = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[76])))
	if l1 != ai {
		goto i
	}
	J = x + 57160512
j:
	z = *(*int32)(unsafe.Add(b, uint32(J)+4))
	v = 524291
	m.StepsLeft = a - 1
	A = Fn6442(m, l0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	K = 0
	L = z + 16
	D = *(*int32)(unsafe.Add(b, uint32(z)+4))
	y = L + D
	j = *(*int32)(unsafe.Add(b, uint32(z)+8))
	m.StepsLeft = a - 1
	f = Fn6521(m, y, j, K)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
	N = K
m:
	O = 0
	S = N
	T = v
	U = O
	V = d
	W = O
n:
	k = S
	l = 0
	n = T
	o = d
	p = U
	q = V
	r = d
	s = W
	t = d
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8812205)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, n, X, X)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8065(m, l)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Y = k
	Z = o
	aa = p
	ab = q
	ac = r
	ad = s
	ae = t
	H = d
o:
	m.StepsLeft = a - 1
	Fn8066(m, ac)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6446(m, A)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, aa)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, Y)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, ab)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, ad)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, Z)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, ae)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if H != 0 {
		ag = H
		goto p
	}
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, af, 8413325)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aW = Fn6575(m, l1)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(B))) = aW
	m.StepsLeft = a - 1
	Fn11755(m, 16, 129, 8515837, B)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = af
p:
	m.G0 = B + 16
	m.StepsLeft = a
	return ag
q:
	J = x + 57160528
	goto j
i:
	aj = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[77])))
	if aj == l1 {
		goto q
	}
	I = x + 32
	if I != 1312 {
		x = I
		goto h
	}
	goto d
l:
	m.StepsLeft = a - 1
	e = Fn6521(m, j+y, j, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	g = Fn6521(m, y+j<<1, j, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(b, uint32(z)))
	if ao == 406 {
		goto t
	}
	m.StepsLeft = a - 1
	Q = Fn6997(m, f, e, g, A)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	c = Q
u:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = base.B2i32(l1 != 0)
	m.StepsLeft = a - 1
	h = Fn8069(m, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if h == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	i = Fn6521(m, y+j*3, j, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if i == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	u = Fn6521(m, y+j<<2, j, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if u == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	au = Fn8084(m, c, h, i, u, A)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	w = Fn6521(m, y+j*5, j, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if w == 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(b, uint32(z)+12))
	m.StepsLeft = a - 1
	ay = Fn6520(m, i, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		k = e
		l = c
		n = v
		o = i
		p = f
		q = g
		r = h
		s = w
		t = u
		goto b
	}
	m.StepsLeft = a - 1
	aA = Fn8072(m, c, h, w, i)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto A
	}
	if D == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aC = Fn8077(m, c, L, D)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto f
	}
	k = e
	l = c
	n = 524304
	o = i
	p = f
	q = g
	r = h
	s = w
	t = u
	goto b
a:
	m.StepsLeft = a
	return 0
k:
	N = 0
	goto m
c:
	S = E
	T = F
	U = f
	V = G
	W = 0
	goto n
r:
	E = 0
	F = v
	G = d
	goto c
s:
	E = e
	F = v
	G = 0
	goto c
e:
	E = e
	F = 524304
	G = g
	goto c
t:
	m.StepsLeft = a - 1
	P = Fn6996(m, f, e, g, A)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if P != 0 {
		c = P
		goto u
	}
	goto e
v:
	k = e
	l = c
	n = 524304
	o = d
	p = f
	q = g
	r = 0
	s = d
	t = d
	goto b
w:
	k = e
	l = c
	n = v
	o = 0
	p = f
	q = g
	r = h
	s = d
	t = d
	goto b
x:
	k = e
	l = c
	n = v
	o = i
	p = f
	q = g
	r = h
	s = d
	t = 0
	goto b
y:
	k = e
	l = c
	n = 524304
	o = i
	p = f
	q = g
	r = h
	s = d
	t = u
	goto b
z:
	k = e
	l = c
	n = v
	o = i
	p = f
	q = g
	r = h
	s = 0
	t = u
	goto b
A:
	k = e
	l = c
	n = 524304
	o = i
	p = f
	q = g
	r = h
	s = w
	t = u
	goto b
f:
	aE = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if aE == 1 {
		goto B
	}
C:
	Y = e
	Z = i
	aa = f
	ab = g
	ac = h
	ad = w
	ae = u
	H = c
	goto o
B:
	m.StepsLeft = a - 1
	C = Fn6573(m, l1)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if C == 0 {
		goto D
	}
	if C == 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(b, uint32(C)+12))
	R = aG
F:
	if R == 0 {
		goto G
	}
g:
	m.StepsLeft = a - 1
	Fn6563(m, C)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
D:
	k = e
	l = c
	n = 524296
	o = i
	p = f
	q = g
	r = h
	s = w
	t = u
	goto b
E:
	R = 0
	goto F
G:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto g
	goto g
}
func Fn7079(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, g, Z, aa, C, ab, D, ac, E, F, ad, ae, q, G, af int32
	var ag, ah, H, ai, n, h, aj, I, ak, J, al, o, f, r, s, k int32
	var t, u, am, an, ao, d, ap, v, c, w, e, K, L, N, x, O int32
	var aq, ar, as, P, at, au, av, Q, R, y, i, aw, S, ax, z, T int32
	var p, A, U, V, ay, az, B, aA, W, l int32
	var X, aB, aC int64
	_, _ = aq, ar
	j = 0
	Y = m.G0
	g = Y - 32
	m.G0 = g
	if l0 == j {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ac
j:
	F = int32(uint32(E*20+27) >> 3)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = ae << 3
	if q == 0 {
		n = j
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn6438(m, q, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if G != 0 {
		n = G
		goto e
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8615903)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11755(m, 15, 111, H, H)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = j
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8615903)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11755(m, 15, 786690, C, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		l = j
		goto c
	}
a:
	m.StepsLeft = b
	return 0
i:
	E = -1
	goto j
e:
	m.StepsLeft = b - 1
	h = Fn11757(m, (F+ad)<<3, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	o = al
m:
	if o <= 0 {
		goto n
	}
	f = h
	r = n
	s = h + F<<3
	k = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = 0
	if base.B2i32(t == u)|base.B2i32(k < u) != 0 {
		d = u
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am <= k {
		d = 0
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+k<<2)))
	d = ao
f:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = v
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = c
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		goto p
	}
	e = s
q:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != 0 {
		goto r
	}
	L = K
s:
	if w != 0 {
		goto t
	}
	N = 0
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		goto v
	}
	switch v - 4 {
	case 0, 1:
		goto w
	case 2, 3:
		goto x
	default:
	}
	if 9 <= uint32(c) {
		goto y
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, e, d+32, c)
b:
	Q = k + 1
	if o != Q {
		f = f + 20
		r = r + N<<3
		s = s + L<<3
		k = Q
		goto o
	}
	R = o
z:
	y = g + 12
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(y))) = X
	i = h + R*20
	aw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aw
	aB = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(i))) = 545460846592
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	z = ax
B:
	if z <= 0 {
		l = h
		goto c
	}
	T = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = 0
	if p == A {
		B = A
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U == 0 {
		B = A
		goto g
	}
	V = U - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+V<<2)))
	B = az
g:
	m.StepsLeft = b - 1
	Fn11761(m, B, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = T - 1
	if W != 0 {
		T = W
		goto C
	}
	l = h
	goto c
k:
	I = 0
	m.StepsLeft = b - 1
	Fn6440(m, n, 9076928, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = I
	goto c
l:
	o = -1
	goto m
n:
	R = 0
	goto z
p:
	e = r
	goto q
r:
	L = 0
	goto s
t:
	N = K
	goto u
v:
	if v == 2 {
		goto D
	}
	if c < 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ar = Fn6524(m, x, e, c, 1, 0)
	a = m.M
	b = m.StepsLeft
E:
	goto b
D:
	if c < 0 {
		goto F
	}
	O = 1
	m.StepsLeft = b - 1
	aq = Fn6524(m, x, e, c, O, O)
	a = m.M
	b = m.StepsLeft
F:
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if P != 0 {
		goto G
	}
	if c == 0 {
		goto d
	}
	base.MemoryFill(m, e, int32(0), c)
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at != 4 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(av)
	goto b
x:
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	goto b
G:
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, e, P, c)
	goto d
y:
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), c)
	goto b
A:
	z = -1
	goto B
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, c, l, F, G, H, I, J, q, K, j, L, N, O, r int32
	var P, Q, h, R, S, s, T, n, U, V, t, W, u, X, Y, v int32
	var w, Z, aa, x, ab, o, y, ac, z, ad, i, ae, af, d, ag, ah int32
	var k, ai, A, aj, ak, al, am, B, C, an, ao, ap, aq, ar, f, g int32
	var as, at, p int32
	var au, av, aw, ax, ay, az, D, aA, aB int64
	e = 0
	E = m.G0
	c = E - 256
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn8594(m, l5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 16 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if H != 0 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412933)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 114, q, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = e
d:
	m.G0 = c + 256
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	j = Fn6671(m, 57162784, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	if l4 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	h = Q
i:
	if 17 <= uint32(h) {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 65 <= uint32(n) {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u != 0 {
		goto l
	}
	v = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = 0
	if l1 == x {
		o = x
		goto e
	}
	if l2 != -1 {
		o = l2
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	o = ab
e:
	m.StepsLeft = b - 1
	y = Fn8596(m, l5)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y <= 0 {
		goto n
	}
	m.StepsLeft = b - 1
	z = Fn7033(m, l7, 8965055, l8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn7029(m, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6771(m, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8479283
	d = c + 192
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8449761
	ag = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	au = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8543711
	ah = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ah
	aw = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	k = 0
	if base.B2i32(l == k)|k == k {
		goto p
	}
	A = k
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8429822
	aj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
	ay = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	ak = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ak
	aA = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aB
	m.StepsLeft = b - 1
	al = Fn7031(m, i, d, y, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		f = i
		g = e
		goto b
	}
	if n != 0 {
		goto r
	}
s:
	if h != 0 {
		goto t
	}
u:
	B = c + 128
	C = c + 112
	m.StepsLeft = b - 1
	an = Fn8557(m, l0, l4, B, C, l6)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = i
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn6422(m, c+192, 64)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, B, 64)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, C, 16)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = i
	g = 1
b:
	m.StepsLeft = b - 1
	Fn7030(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7085(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412933)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 114, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = e
	goto d
h:
	h = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412933)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 194, s, s)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	g = e
	goto b
k:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412933)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 130, t, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 0
	g = e
	goto b
l:
	m.StepsLeft = b - 1
	X = Fn6640(m, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
	goto m
n:
	f = 0
	g = e
	goto b
o:
	f = 0
	g = e
	goto b
p:
	m.StepsLeft = b - 1
	ai = Fn24553(m, l)
	a = m.M
	b = m.StepsLeft
	A = ai
	goto q
r:
	base.MemoryCopy(m, c+128, d, n)
	goto s
t:
	base.MemoryCopy(m, c+112, c-h+208, h)
	goto u
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aI, c, aJ, aK, l, h, aL, aM, aN, n, o, p, aO, R, aP int32
	var q, i, S, T, U, r, V, W, s, t, X, Y, u, v, Z, w int32
	var x, aa, y, z, ab, ac, ad, ae, af, ag, ah, ai, aQ, A, aj, ak int32
	var B, al, C, D, am, E, F, an, G, H, ao, ap, I, aR, aS, aq int32
	var J, aT, aU, j, aV, ar, aW, as, aX, aY, aZ, a0, f, K, at, a1 int32
	var a2, au, av, aw, ax, L, ay, N, az, a3, a4, aA, k, O, aB, a5 int32
	var a6, a7, a8, aC, aD, P, aE, Q, aF, a9, ba, aG, aH, bb, bc, d int32
	var bd, g int32
	e = 0
	aI = m.G0
	c = aI - 144
	m.G0 = c
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aK
	if l2 == e {
		g = e
		goto c
	}
	if l1 != 0 {
		goto f
	}
	l = 9076928
g:
	if l1 != 0 {
		goto h
	}
	h = 9076928
i:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aL == 0 {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = o - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aO&4 != 0 {
		goto k
	}
	if o == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aQ+p<<2)))
	aj = 0
	ak = 16
	B = int32(uint32(A) >> (uint(ak) % 32))
	if B != 0 {
		goto m
	}
	al = aj
n:
	if B != 0 {
		goto o
	}
	C = A
p:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto q
	}
	am = 0
r:
	if D != 0 {
		goto s
	}
	E = C
t:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto u
	}
	an = 0
v:
	if F != 0 {
		goto w
	}
	G = E
x:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto y
	}
	ao = 0
z:
	if H != 0 {
		goto A
	}
	ap = G
B:
	I = p<<5 | base.B2i32(A != aj) | al | am | an | ao + base.B2i32(1 < uint32(ap))
e:
	if I <= 32 {
		goto C
	}
	m.StepsLeft = b - 1
	j = Fn6565(m, l2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if j == 0 {
		g = e
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	aW = base.B2i32(ar == 45)
	if ar == 45 {
		goto D
	}
	as = 9076928
E:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = as
	m.StepsLeft = b - 1
	aX = Fn6356(m, l0, 9043808, c+112)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 136
	m.StepsLeft = b - 1
	aZ = Fn6356(m, l0, 8527702, c+96)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ <= 0 {
		d = e
		goto b
	}
	f = aW + j
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 56 <= K {
		goto F
	}
	if K == 0 {
		goto d
	}
	av = 1
	aw = K
	ax = 9076928
G:
	L = aw & 255
	if uint32(L-65) < 26 {
		goto H
	}
	ay = L
I:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(N-65) < 26 {
		goto J
	}
	az = N
K:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ax
	m.StepsLeft = b - 1
	a3 = Fn6356(m, l0, 8807365, c - -64)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		d = 0
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aA == 0 {
		goto d
	}
	k = f + 2
	O = av
	aB = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = base.I32_rem_u_s(O, int32(15))
	if a5 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 136
	m.StepsLeft = b - 1
	a6 = Fn6356(m, l0, 8527700, c+48)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 <= 0 {
		goto N
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aC = a8
	aD = 9076928
O:
	P = aC & 255
	if uint32(P-65) < 26 {
		goto P
	}
	aE = P
Q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if uint32(Q-65) < 26 {
		goto R
	}
	aF = Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	m.StepsLeft = b - 1
	a9 = Fn6356(m, l0, 8807365, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 <= 0 {
		goto T
	}
	aG = k + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH != 0 {
		k = aG
		O = O + 1
		aB = aH
		goto L
	}
d:
	m.StepsLeft = b - 1
	bb = Fn6356(m, l0, 9076877, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = base.B2i32(0 < bb)
b:
	m.StepsLeft = b - 1
	Fn11761(m, j, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = d
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return g
f:
	l = 9035021
	goto g
h:
	h = l1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	m.StepsLeft = b - 1
	aM = Fn6356(m, l0, 9068570, c+128)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		g = aM
		goto c
	}
a:
	m.StepsLeft = b
	return 0
k:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < R {
		goto U
	}
	ah = n
V:
	if o != 0 {
		goto W
	}
	ai = 0
X:
	I = ai
	goto e
U:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = aP
	i = p
	S = n
	T = R
	U = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto Z
	}
	r = -1
aa:
	V = 0
	W = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(W) % 32))
	if t != 0 {
		goto ab
	}
	X = V
ac:
	Y = 0
	if t != 0 {
		goto ad
	}
	u = s
ae:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto af
	}
	Z = Y
ag:
	if v != 0 {
		goto ah
	}
	w = u
ai:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto aj
	}
	aa = 0
ak:
	if x != 0 {
		goto al
	}
	y = w
am:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto an
	}
	ab = 0
ao:
	if z != 0 {
		goto ap
	}
	ac = y
aq:
	if i != 0 {
		goto ar
	}
	ad = X | base.B2i32(s != Y) | Z | aa | ab + base.B2i32(1 < uint32(ac))
as:
	ae = (r^-1)&32 + S + ad
	af = 1
	ag = T - af
	if ag != 0 {
		q = q + 4
		i = i - af
		S = ae
		T = ag
		U = r
		goto Y
	}
	ah = ae
	goto V
Z:
	r = U
	goto aa
ab:
	X = W
	goto ac
ad:
	u = t
	goto ae
af:
	Z = 8
	goto ag
ah:
	w = v
	goto ai
aj:
	aa = 4
	goto ak
al:
	y = x
	goto am
an:
	ab = 2
	goto ao
ap:
	ac = z
	goto aq
ar:
	ad = V
	goto as
W:
	ai = ah
	goto X
l:
	I = 0
	goto e
m:
	al = ak
	goto n
o:
	C = B
	goto p
q:
	am = 8
	goto r
s:
	E = D
	goto t
u:
	an = 4
	goto v
w:
	G = F
	goto x
y:
	ao = 2
	goto z
A:
	ap = H
	goto B
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aq
	if aS != 0 {
		goto at
	}
	J = 9076928
au:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	m.StepsLeft = b - 1
	aT = Fn6356(m, l0, 9071276, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
	goto c
at:
	J = 8980878
	goto au
D:
	as = 8988602
	goto E
F:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = at
	m.StepsLeft = b - 1
	a1 = Fn6356(m, l0, 8414127, c+80)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 <= 0 {
		d = at
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == 0 {
		goto d
	}
	av = 2
	aw = au
	ax = 8927027
	goto G
H:
	ay = L | 32
	goto I
J:
	az = N | 32
	goto K
M:
	aC = aB
	aD = 8927027
	goto O
N:
	d = 0
	goto b
P:
	aE = P | 32
	goto Q
R:
	aF = Q | 32
	goto S
T:
	d = 0
	goto b
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, an, o, b, Q, ao, p, R, S, T, d, ap, U, V, W, aq int32
	var x, q, r, X, y, Y, ar, j, Z, z, A, k, h, f, as, B int32
	var aa, s, at, au, av, C, D, aw, ax, ay, az, aA, ab, l, E, aB int32
	var t, ac, aC, aD, aE, F, ad, ae, af, ag, aF, ah, G, H, I, ai int32
	var J, aG, aj, K, aH, aI, aJ, ak, aK, al, L, u, N, O, e, aL int32
	var P, v, w, i, aM, am, aN, aO, aP, aQ, g int32
	n = 0
	an = m.G0
	o = an - 16
	m.G0 = o
	if l1 == n {
		g = n
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = 0
	if l0 == Q {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = ao
j:
	if base.B2i32(b == Q)|base.B2i32(p == 0) != 0 {
		g = n
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R <= 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = R - S
	if T < l2 {
		goto l
	}
	d = l2
m:
	if d != 0 {
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = ap + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = l2 - d
	W = l1 + d
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != U {
		x = W
		q = V
		r = d
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = W
	q = V
	r = d
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	if X == y {
		j = y
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		j = y
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = ar
f:
	if j == 0 {
		g = n
		goto a
	}
	if q <= 0 {
		goto p
	}
	if j != 1 {
		goto q
	}
	Z = 0
r:
	z = b + 32
	A = b + 320
	k = x
	h = q
	f = r
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as <= 0 {
		i = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == aa {
		goto t
	}
	C = aa - B
	if 0 < C {
		l = C
		E = B
		goto g
	}
	D = C
u:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if aw&8 == 0 {
		goto v
	}
	if f != 0 {
		goto w
	}
	ab = D
x:
	i = ab
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aM & -16
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(am)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(am)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aO | aP&15
	if i != 0 {
		g = i
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = aQ
a:
	m.G0 = o + 16
	m.StepsLeft = c
	return g
i:
	p = 0
	goto j
k:
	x = l1
	q = l2
	r = 0
	goto e
l:
	d = T
	goto m
n:
	base.MemoryCopy(m, l1, b+S+32, d)
	goto o
p:
	i = r
	goto b
q:
	Z = j
	goto r
y:
	i = w
	goto b
d:
	if 0 < v {
		k = P
		h = v
		f = w
		goto s
	}
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	P = ae
	v = ad
	w = af
	goto d
h:
	if N < u {
		goto A
	}
	e = u
B:
	if e <= 0 {
		i = O
		goto b
	}
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	P = L + e
	v = u - e
	w = e + O
	goto d
g:
	if 257 <= uint32(h) {
		goto E
	}
	G = k
	H = h
	I = l
	ai = E
	J = f
F:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = 256
	if uint32(aj) <= uint32(I) {
		goto G
	}
	K = I
H:
	m.StepsLeft = c - 1
	aH = Fn8558(m, aG, z, b, ai, K)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK + K
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al == 0 {
		P = G
		v = H
		w = J
		goto d
	}
	L = G
	u = H
	N = al
	O = J
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	m.StepsLeft = c - 1
	s = Fn6337(m, p, A, 4096)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if s <= 0 {
		D = s
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au + s
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = s
	E = av
	goto g
c:
	m.StepsLeft = c
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	ay = Fn8562(m, ax, z, b)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	L = k
	u = h
	N = aA
	O = f
	goto h
w:
	ab = f
	goto x
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = h - Z
	if l < t {
		goto J
	}
	ac = t
K:
	m.StepsLeft = c - 1
	aC = Fn8558(m, aB, k, o+12, E, ac)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC == 0 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = h - F
	ae = k + F
	af = f + F
	ag = l - t
	if ag <= 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = aF + t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	G = ae
	H = ad
	I = ag
	ai = ah
	J = af
	goto F
J:
	ac = l
	goto K
L:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aE & -16
	g = 0
	goto a
G:
	K = aj
	goto H
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ & -16
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	g = ak
	goto a
A:
	e = N
	goto B
C:
	base.MemoryCopy(m, L, z, e)
	goto D
}
func Fn8072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d5, d6, bD, d7, bE, d8, d9, ea, eb, ec, bF, ed, ee, ef, v int32
	var w, x, eg, bG, eh, y, l, bH, bI, bJ, z, bK, bL, A, B, bM int32
	var bN, C, D, bO, E, F, bP, G, H, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ei, I, bY, bZ, J, b0, K, L, b1, N, O, b2, P, Q, b3 int32
	var b4, R, g, S, T, U, ej, b5, ek, V, n, b6, b7, b8, W, b9 int32
	var ca, X, Y, cb, cc, Z, aa, cd, ab, ac, ce, ad, ae, cf, cg, ch int32
	var ci, cj, ck, cl, cm, el, af, cn, co, ag, cp, ah, ai, cq, aj, ak int32
	var cr, al, am, cs, ct, an, em, en, cu, eo, ep, eq, er, cv, es, cw int32
	var ao, et, cx, eu, ev, ew, ex, ey, ez, eA, eB, eC, d, h, ap, aq int32
	var eD, cy, eE, ar, o, cz, cA, cB, as, cC, cD, at, au, cE, cF, av int32
	var aw, cG, ax, ay, cH, az, aA, cI, cJ, cK, cL, cM, cN, cO, cP, eF int32
	var aB, cQ, cR, aC, cS, aD, aE, cT, aF, aG, cU, aH, aI, cV, cW, aJ int32
	var i, aK, aL, aM, eG, cX, eH, aN, p, cY, cZ, c0, aO, c1, c2, aP int32
	var aQ, c3, c4, aR, aS, c5, aT, aU, c6, aV, aW, c7, c8, c9, da, db int32
	var dc, dd, de, eI, aX, df, dg, aY, dh, aZ, a0, di, a1, a2, dj, a3 int32
	var a4, dk, dl, a5, eJ, dm, dn, eK, c, eL, eM, f, eN, eO, eP, do int32
	var j, a6, a7, a8, eQ, dp, eR, a9, q, dq, dr, ds, ba, dt, du, bb int32
	var bc, dv, dw, bd, be, dx, bf, bg, dy, bh, bi, dz, dA, dB, dC, dD int32
	var dE, dF, dG, eS, bj, dH, dI, bk, dJ, bl, bm, dK, bn, bo, dL, bp int32
	var bq, dM, dN, br, eT, eU, eV, eW, eX, eY, eZ, e0, e1, dO, e2, e3 int32
	var dP, e4, e5, dQ, e6, e7, e8, e, dR, e9, dS, bs, fa, r, bt, s int32
	var bu, dT, bv, dU, fb, fc, bw, bx, dV, by, fd, fe, bz, ff, fg, dW int32
	var dX, fh, bA, dY, dZ, d0, fi, fj, fk, d1, d2, fl, bB, fm, fn, fo int32
	var d3, bC, fp, fq, fr, fs, ft, fu, d4, t, fv, fw, fx, u int32
	k = 0
	if l1 == k {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bE == 0 {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if d8 == 0 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	if base.B2i32(ea != 0) == 0 {
		goto u
	}
g:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8533495)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bF = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 103, bF, bF)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8533495)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bD = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 786690, bD, bD)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
u:
	if l2 == 0 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ee == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ef != 0 {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = w - 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eg&4 != 0 {
		goto v
	}
	if w == 0 {
		goto w
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(ei+x<<2)))
	bY = 0
	bZ = 16
	J = int32(uint32(I) >> (uint(bZ) % 32))
	if J != 0 {
		goto x
	}
	b0 = bY
y:
	if J != 0 {
		goto z
	}
	K = I
A:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto B
	}
	b1 = 0
C:
	if L != 0 {
		goto D
	}
	N = K
E:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto F
	}
	b2 = 0
G:
	if O != 0 {
		goto H
	}
	P = N
I:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto J
	}
	b3 = 0
K:
	if Q != 0 {
		goto L
	}
	b4 = P
M:
	R = x<<5 | base.B2i32(I != bY) | b0 | b1 | b2 | b3 + base.B2i32(1 < uint32(b4))
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = T - 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ej&4 != 0 {
		goto N
	}
	if T == 0 {
		goto O
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(el+U<<2)))
	cn = 0
	co = 16
	ag = int32(uint32(af) >> (uint(co) % 32))
	if ag != 0 {
		goto P
	}
	cp = cn
Q:
	if ag != 0 {
		goto R
	}
	ah = af
S:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto T
	}
	cq = 0
U:
	if ai != 0 {
		goto V
	}
	aj = ah
W:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto X
	}
	cr = 0
Y:
	if ak != 0 {
		goto Z
	}
	al = aj
aa:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto ab
	}
	cs = 0
ac:
	if am != 0 {
		goto ad
	}
	ct = al
ae:
	an = U<<5 | base.B2i32(af != cn) | cp | cq | cr | cs + base.B2i32(1 < uint32(ct))
i:
	if R <= an+1 {
		goto af
	}
d:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8533495)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cu = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 122, cu, cu)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto c
af:
	if l3 == 0 {
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if base.B2i32(ep != 0) == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8533495)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cv = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 164, cv, cv)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto c
v:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bG {
		goto ag
	}
	bW = v
ah:
	if w != 0 {
		goto ai
	}
	bX = 0
aj:
	R = bX
	goto h
ag:
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = eh
	l = x
	bH = v
	bI = bG
	bJ = v
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto al
	}
	z = -1
am:
	bK = 0
	bL = 16
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(uint32(A) >> (uint(bL) % 32))
	if B != 0 {
		goto an
	}
	bM = bK
ao:
	bN = 0
	if B != 0 {
		goto ap
	}
	C = A
aq:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto ar
	}
	bO = bN
as:
	if D != 0 {
		goto at
	}
	E = C
au:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto av
	}
	bP = 0
aw:
	if F != 0 {
		goto ax
	}
	G = E
ay:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto az
	}
	bQ = 0
aA:
	if H != 0 {
		goto aB
	}
	bR = G
aC:
	if l != 0 {
		goto aD
	}
	bS = bM | base.B2i32(A != bN) | bO | bP | bQ + base.B2i32(1 < uint32(bR))
aE:
	bT = (z^-1)&32 + bH + bS
	bU = 1
	bV = bI - bU
	if bV != 0 {
		y = y + 4
		l = l - bU
		bH = bT
		bI = bV
		bJ = z
		goto ak
	}
	bW = bT
	goto ah
al:
	z = bJ
	goto am
an:
	bM = bL
	goto ao
ap:
	C = B
	goto aq
ar:
	bO = 8
	goto as
at:
	E = D
	goto au
av:
	bP = 4
	goto aw
ax:
	G = F
	goto ay
az:
	bQ = 2
	goto aA
aB:
	bR = H
	goto aC
aD:
	bS = bK
	goto aE
ai:
	bX = bW
	goto aj
w:
	R = 0
	goto h
x:
	b0 = bZ
	goto y
z:
	K = J
	goto A
B:
	b1 = 8
	goto C
D:
	N = L
	goto E
F:
	b2 = 4
	goto G
H:
	P = O
	goto I
J:
	b3 = 2
	goto K
L:
	b4 = Q
	goto M
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < b5 {
		goto aF
	}
	cl = S
aG:
	if T != 0 {
		goto aH
	}
	cm = 0
aI:
	an = cm
	goto i
aF:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ek
	n = U
	b6 = S
	b7 = b5
	b8 = S
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto aK
	}
	W = -1
aL:
	b9 = 0
	ca = 16
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	Y = int32(uint32(X) >> (uint(ca) % 32))
	if Y != 0 {
		goto aM
	}
	cb = b9
aN:
	cc = 0
	if Y != 0 {
		goto aO
	}
	Z = X
aP:
	aa = int32(uint32(Z) >> 8)
	if aa != 0 {
		goto aQ
	}
	cd = cc
aR:
	if aa != 0 {
		goto aS
	}
	ab = Z
aT:
	ac = int32(uint32(ab) >> 4)
	if ac != 0 {
		goto aU
	}
	ce = 0
aV:
	if ac != 0 {
		goto aW
	}
	ad = ab
aX:
	ae = int32(uint32(ad) >> 2)
	if ae != 0 {
		goto aY
	}
	cf = 0
aZ:
	if ae != 0 {
		goto a0
	}
	cg = ad
a1:
	if n != 0 {
		goto a2
	}
	ch = cb | base.B2i32(X != cc) | cd | ce | cf + base.B2i32(1 < uint32(cg))
a3:
	ci = (W^-1)&32 + b6 + ch
	cj = 1
	ck = b7 - cj
	if ck != 0 {
		V = V + 4
		n = n - cj
		b6 = ci
		b7 = ck
		b8 = W
		goto aJ
	}
	cl = ci
	goto aG
aK:
	W = b8
	goto aL
aM:
	cb = ca
	goto aN
aO:
	Z = Y
	goto aP
aQ:
	cd = 8
	goto aR
aS:
	ab = aa
	goto aT
aU:
	ce = 4
	goto aV
aW:
	ad = ac
	goto aX
aY:
	cf = 2
	goto aZ
a0:
	cg = ae
	goto a1
a2:
	ch = b9
	goto a3
aH:
	cm = cl
	goto aI
O:
	an = 0
	goto i
P:
	cp = co
	goto Q
R:
	ah = ag
	goto S
T:
	cq = 8
	goto U
V:
	aj = ai
	goto W
X:
	cr = 4
	goto Y
Z:
	al = ak
	goto aa
ab:
	cs = 2
	goto ac
ad:
	ct = am
	goto ae
j:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cw != 0 {
		cx = cw
		goto k
	}
	m.StepsLeft = b - 1
	ao = Fn8069(m, l0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	if ao != 0 {
		cx = ao
		goto k
	}
	goto c
k:
	m.StepsLeft = b - 1
	eu = Fn8070(m, cx, l1)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		u = k
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ex = Fn6516(m, ew, l2)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		u = k
		goto e
	}
	if l3 == 0 {
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ez == 0 {
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eB = Fn6516(m, eA, l3)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		u = k
		goto e
	}
a4:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if fi <= 0 {
		goto a5
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d0)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	d1 = fk & 1
a6:
	if d1 != 0 {
		goto a7
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6505(m, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	u = 1
e:
	m.StepsLeft = b
	return u
l:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = ap - 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if eD&4 != 0 {
		goto a8
	}
	if ap == 0 {
		goto a9
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(eF+aq<<2)))
	cQ = 0
	cR = 16
	aC = int32(uint32(aB) >> (uint(cR) % 32))
	if aC != 0 {
		goto ba
	}
	cS = cQ
bb:
	if aC != 0 {
		goto bc
	}
	aD = aB
bd:
	aE = int32(uint32(aD) >> 8)
	if aE != 0 {
		goto be
	}
	cT = 0
bf:
	if aE != 0 {
		goto bg
	}
	aF = aD
bh:
	aG = int32(uint32(aF) >> 4)
	if aG != 0 {
		goto bi
	}
	cU = 0
bj:
	if aG != 0 {
		goto bk
	}
	aH = aF
bl:
	aI = int32(uint32(aH) >> 2)
	if aI != 0 {
		goto bm
	}
	cV = 0
bn:
	if aI != 0 {
		goto bo
	}
	cW = aH
bp:
	aJ = aq<<5 | base.B2i32(aB != cQ) | cS | cT | cU | cV + base.B2i32(1 < uint32(cW))
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = aL - 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eG&4 != 0 {
		goto bq
	}
	if aL == 0 {
		goto br
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(eI+aM<<2)))
	df = 0
	dg = 16
	aY = int32(uint32(aX) >> (uint(dg) % 32))
	if aY != 0 {
		goto bs
	}
	dh = df
bt:
	if aY != 0 {
		goto bu
	}
	aZ = aX
bv:
	a0 = int32(uint32(aZ) >> 8)
	if a0 != 0 {
		goto bw
	}
	di = 0
bx:
	if a0 != 0 {
		goto by
	}
	a1 = aZ
bz:
	a2 = int32(uint32(a1) >> 4)
	if a2 != 0 {
		goto bA
	}
	dj = 0
bB:
	if a2 != 0 {
		goto bC
	}
	a3 = a1
bD:
	a4 = int32(uint32(a3) >> 2)
	if a4 != 0 {
		goto bE
	}
	dk = 0
bF:
	if a4 != 0 {
		goto bG
	}
	dl = a3
bH:
	a5 = aM<<5 | base.B2i32(aX != df) | dh | di | dj | dk + base.B2i32(1 < uint32(dl))
n:
	eJ = base.I32_div_s(a5+1, int32(2))
	if aJ <= eJ+3 {
		goto bI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	c = Fn6442(m, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if c == 0 {
		bA = 0
		goto o
	}
	m.StepsLeft = b - 1
	Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 407 {
		goto bJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	eW = Fn6516(m, f, eV)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		e = d
		goto b
	}
bK:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e0 = Fn6470(m, eY, eZ)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		e = d
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e2 = Fn6476(m, dO, dO, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		e = d
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e4 = Fn6476(m, dP, dP, 57121464)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		e = d
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e7 = Fn6475(m, dQ, 0, dQ, e6, c)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e = base.B2i32(e7 != 0)
b:
	if c != 0 {
		goto bL
	}
p:
	m.StepsLeft = b - 1
	Fn6446(m, c)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bA = e
o:
	if bA != 0 {
		goto a4
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = dZ
	goto c
a8:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < cy {
		goto bM
	}
	cO = d
bN:
	if ap != 0 {
		goto bO
	}
	cP = 0
bP:
	aJ = cP
	goto m
bM:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = eE
	o = aq
	cz = d
	cA = cy
	cB = d
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto bR
	}
	as = -1
bS:
	cC = 0
	cD = 16
	at = *(*int32)(unsafe.Add(a, uint32(ar)))
	au = int32(uint32(at) >> (uint(cD) % 32))
	if au != 0 {
		goto bT
	}
	cE = cC
bU:
	cF = 0
	if au != 0 {
		goto bV
	}
	av = at
bW:
	aw = int32(uint32(av) >> 8)
	if aw != 0 {
		goto bX
	}
	cG = cF
bY:
	if aw != 0 {
		goto bZ
	}
	ax = av
b0:
	ay = int32(uint32(ax) >> 4)
	if ay != 0 {
		goto b1
	}
	cH = 0
b2:
	if ay != 0 {
		goto b3
	}
	az = ax
b4:
	aA = int32(uint32(az) >> 2)
	if aA != 0 {
		goto b5
	}
	cI = 0
b6:
	if aA != 0 {
		goto b7
	}
	cJ = az
b8:
	if o != 0 {
		goto b9
	}
	cK = cE | base.B2i32(at != cF) | cG | cH | cI + base.B2i32(1 < uint32(cJ))
ca:
	cL = (as^-1)&32 + cz + cK
	cM = 1
	cN = cA - cM
	if cN != 0 {
		ar = ar + 4
		o = o - cM
		cz = cL
		cA = cN
		cB = as
		goto bQ
	}
	cO = cL
	goto bN
bR:
	as = cB
	goto bS
bT:
	cE = cD
	goto bU
bV:
	av = au
	goto bW
bX:
	cG = 8
	goto bY
bZ:
	ax = aw
	goto b0
b1:
	cH = 4
	goto b2
b3:
	az = ay
	goto b4
b5:
	cI = 2
	goto b6
b7:
	cJ = aA
	goto b8
b9:
	cK = cC
	goto ca
bO:
	cP = cO
	goto bP
a9:
	aJ = 0
	goto m
ba:
	cS = cR
	goto bb
bc:
	aD = aC
	goto bd
be:
	cT = 8
	goto bf
bg:
	aF = aE
	goto bh
bi:
	cU = 4
	goto bj
bk:
	aH = aG
	goto bl
bm:
	cV = 2
	goto bn
bo:
	cW = aI
	goto bp
bq:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < cX {
		goto cb
	}
	dd = aK
cc:
	if aL != 0 {
		goto cd
	}
	de = 0
ce:
	a5 = de
	goto n
cb:
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = eH
	p = aM
	cY = aK
	cZ = cX
	c0 = aK
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto cg
	}
	aO = -1
ch:
	c1 = 0
	c2 = 16
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	aQ = int32(uint32(aP) >> (uint(c2) % 32))
	if aQ != 0 {
		goto ci
	}
	c3 = c1
cj:
	c4 = 0
	if aQ != 0 {
		goto ck
	}
	aR = aP
cl:
	aS = int32(uint32(aR) >> 8)
	if aS != 0 {
		goto cm
	}
	c5 = c4
cn:
	if aS != 0 {
		goto co
	}
	aT = aR
cp:
	aU = int32(uint32(aT) >> 4)
	if aU != 0 {
		goto cq
	}
	c6 = 0
cr:
	if aU != 0 {
		goto cs
	}
	aV = aT
ct:
	aW = int32(uint32(aV) >> 2)
	if aW != 0 {
		goto cu
	}
	c7 = 0
cv:
	if aW != 0 {
		goto cw
	}
	c8 = aV
cx:
	if p != 0 {
		goto cy
	}
	c9 = c3 | base.B2i32(aP != c4) | c5 | c6 | c7 + base.B2i32(1 < uint32(c8))
cz:
	da = (aO^-1)&32 + cY + c9
	db = 1
	dc = cZ - db
	if dc != 0 {
		aN = aN + 4
		p = p - db
		cY = da
		cZ = dc
		c0 = aO
		goto cf
	}
	dd = da
	goto cc
cg:
	aO = c0
	goto ch
ci:
	c3 = c2
	goto cj
ck:
	aR = aQ
	goto cl
cm:
	c5 = 8
	goto cn
co:
	aT = aS
	goto cp
cq:
	c6 = 4
	goto cr
cs:
	aV = aU
	goto ct
cu:
	c7 = 2
	goto cv
cw:
	c8 = aW
	goto cx
cy:
	c9 = c1
	goto cz
cd:
	de = dd
	goto ce
br:
	a5 = 0
	goto n
bs:
	dh = dg
	goto bt
bu:
	aZ = aY
	goto bv
bw:
	di = 8
	goto bx
by:
	a1 = a0
	goto bz
bA:
	dj = 4
	goto bB
bC:
	a3 = a2
	goto bD
bE:
	dk = 2
	goto bF
bG:
	dl = a4
	goto bH
bI:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = dn
	bA = 1
	goto o
bJ:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = do
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = a7 - 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if eQ&4 != 0 {
		goto cA
	}
	if a7 == 0 {
		goto cB
	}
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(eS+a8<<2)))
	dH = 0
	dI = 16
	bk = int32(uint32(bj) >> (uint(dI) % 32))
	if bk != 0 {
		goto cC
	}
	dJ = dH
cD:
	if bk != 0 {
		goto cE
	}
	bl = bj
cF:
	bm = int32(uint32(bl) >> 8)
	if bm != 0 {
		goto cG
	}
	dK = 0
cH:
	if bm != 0 {
		goto cI
	}
	bn = bl
cJ:
	bo = int32(uint32(bn) >> 4)
	if bo != 0 {
		goto cK
	}
	dL = 0
cL:
	if bo != 0 {
		goto cM
	}
	bp = bn
cN:
	bq = int32(uint32(bp) >> 2)
	if bq != 0 {
		goto cO
	}
	dM = 0
cP:
	if bq != 0 {
		goto cQ
	}
	dN = bp
cR:
	br = a8<<5 | base.B2i32(bj != dH) | dJ | dK | dL | dM + base.B2i32(1 < uint32(dN))
q:
	m.StepsLeft = b - 1
	eT = Fn6531(m, f, br-1)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto bK
	}
	e = d
	goto b
cA:
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < dp {
		goto cS
	}
	dF = a6
cT:
	if a7 != 0 {
		goto cU
	}
	dG = 0
cV:
	br = dG
	goto q
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = eR
	q = a8
	dq = a6
	dr = dp
	ds = a6
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto cX
	}
	ba = -1
cY:
	dt = 0
	du = 16
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = int32(uint32(bb) >> (uint(du) % 32))
	if bc != 0 {
		goto cZ
	}
	dv = dt
c0:
	dw = 0
	if bc != 0 {
		goto c1
	}
	bd = bb
c2:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto c3
	}
	dx = dw
c4:
	if be != 0 {
		goto c5
	}
	bf = bd
c6:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto c7
	}
	dy = 0
c8:
	if bg != 0 {
		goto c9
	}
	bh = bf
da:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto db
	}
	dz = 0
dc:
	if bi != 0 {
		goto dd
	}
	dA = bh
de:
	if q != 0 {
		goto df
	}
	dB = dv | base.B2i32(bb != dw) | dx | dy | dz + base.B2i32(1 < uint32(dA))
dg:
	dC = (ba^-1)&32 + dq + dB
	dD = 1
	dE = dr - dD
	if dE != 0 {
		a9 = a9 + 4
		q = q - dD
		dq = dC
		dr = dE
		ds = ba
		goto cW
	}
	dF = dC
	goto cT
cX:
	ba = ds
	goto cY
cZ:
	dv = du
	goto c0
c1:
	bd = bc
	goto c2
c3:
	dx = 8
	goto c4
c5:
	bf = be
	goto c6
c7:
	dy = 4
	goto c8
c9:
	bh = bg
	goto da
db:
	dz = 2
	goto dc
dd:
	dA = bi
	goto de
df:
	dB = dt
	goto dg
cU:
	dG = dF
	goto cV
cB:
	br = 0
	goto q
cC:
	dJ = dI
	goto cD
cE:
	bl = bk
	goto cF
cG:
	dK = 8
	goto cH
cI:
	bn = bm
	goto cJ
cK:
	dL = 4
	goto cL
cM:
	bp = bo
	goto cN
cO:
	dM = 2
	goto cP
cQ:
	dN = bq
	goto cR
bL:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dR != 0 {
		goto dh
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dS = e9 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dS
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(fa+dS<<2)))
	if uint32(bs) <= uint32(r) {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = bs - r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt - s
	bu = 1
	dT = (bt - bu) & 15
	if s&bu == 0 {
		bw = s
		bx = dT
		goto s
	}
	bv = 1
	dU = s - bv
	if bt&15 != bv {
		bw = dU
		bx = dT - bv
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fc
	bw = dU
	bx = 15
s:
	if bs == r+bu {
		goto r
	}
	dV = bw
	by = bx
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 0 {
		goto dj
	}
	bz = by - 1
dk:
	if bz != 0 {
		goto dl
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fg
	dW = 15
dm:
	dX = dV - 2
	if dX != 0 {
		dV = dX
		by = dW
		goto di
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	goto p
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dR - 1
	goto p
dj:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fe
	bz = 15
	goto dk
dl:
	dW = bz - 1
	goto dm
a5:
	d1 = 0
	goto a6
a7:
	d2 = 0
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	bB = Fn6442(m, fl)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6505(m, fn)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d3
	if bB == d3 {
		t = d2
		goto f
	}
	m.StepsLeft = b - 1
	bC = Fn6504(m)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bC
	if bC == 0 {
		t = d2
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	fr = Fn6506(m, bC, fq, bB)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != 0 {
		t = 1
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6505(m, ft)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d4
	t = d4
f:
	m.StepsLeft = b - 1
	Fn6446(m, bB)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn8666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, p, c, q, r, s, k, t, i, u, v, l, g, h, b, e int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, f, Y, Z, n, aa int32
	var ab, ac, o, ad, ae, af, ag int32
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = d - 1
	c = Fn11758(m, 72, 9076928, j)
	a = m.M
	d = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	m.StepsLeft = d - 1
	i = Fn6759(m, l1)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	l = 0
	g = l
	h = l
	b = p
	e = j
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	switch w {
	case 0:
		goto h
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
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	default:
		f = e
	}
a:
	b = b + 8
	e = f
	goto c
b:
	m.StepsLeft = d
	return 0
g:
	m.StepsLeft = d - 1
	Fn11753(m)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11754(m, 9076928, 0, 8612723)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = d - 1
	Fn11755(m, 6, 524294, k, k)
	a = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
d:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = d - 1
	Fn11761(m, i, 9076928, o)
	a = m.M
	d = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = d - 1
	Fn11512(m, ae)
	a = m.M
	d = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	d = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
h:
	if base.B2i32(h+e == 3)&base.B2i32(g == 2) == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = d
	return c
f:
	f = 1
	goto a
u:
	W = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if W != 0 {
		f = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = X
	goto f
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if U != 0 {
		f = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = V
	b = b + 8
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if S != 0 {
		f = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	b = b + 8
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Q != 0 {
		f = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	b = b + 8
	goto c
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O != 0 {
		f = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	b = b + 8
	goto c
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if L != 0 {
		f = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	b = b + 8
	goto c
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if J != 0 {
		f = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K
	b = b + 8
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if H != 0 {
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	h = h + 1
	b = b + 8
	goto c
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F != 0 {
		f = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	h = h + 1
	b = b + 8
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D != 0 {
		f = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	g = g + 1
	b = b + 8
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 0 {
		f = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	b = b + 8
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x != 0 {
		f = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	g = g + 1
	b = b + 8
	goto c
v:
	m.StepsLeft = d - 1
	Fn11753(m)
	a = m.M
	d = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11754(m, 9076928, 0, 8612723)
	a = m.M
	d = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = d - 1
	Fn11755(m, 6, 193, n, n)
	a = m.M
	d = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto d
w:
	m.StepsLeft = d - 1
	ab = Fn11515(m, l2)
	a = m.M
	d = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn9837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, u, f, v, Y, k, A, l, n, B, Z, o, aa, ab int32
	var C, ac, ad, ae, D, af, ag, ah, E, ai, aj, ak, F, w, al, am int32
	var an, ao, p, g, x, G, H, I, d, J, K, ap, q, r, s, L int32
	var aq, t, ar, as, N, at, au, av, O, aw, ax, ay, P, az, aA, aB int32
	var Q, y, aC, aD, aE, aF, R, S, z, T, h, aG, aH, i int32
	var U, V, aI, aJ, W, X, aK, aL int64
	j = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	if base.B2i32(l1 == j)|base.B2i32(l2 == j) != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if u == 0 {
		p = l1
		g = l2
		x = j
		goto c
	}
	f = 16 - u
	if uint32(l2) < uint32(f) {
		p = l1
		g = l2
		x = j
		goto c
	}
	v = l0 + 76
	if f != 0 {
		goto e
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y != 16 {
		goto g
	}
	k = 32
h:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 16
	A = l0 + 96
	l = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l0 + l
	B = n + 96
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	o = c + l
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ab = Z ^ aa
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ab)
	C = n + 97
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	ae = ac ^ ad
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ae)
	D = n + 98
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	ah = af ^ ag
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ah)
	E = n + 99
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	ak = ai ^ aj
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ak)
	F = l + 4
	if k != F {
		l = F
		goto i
	}
	w = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	am = Fn8558(m, al, A, e+-4, A, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	if am == 0 {
		i = w
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ao != k {
		i = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	p = l1 + f
	g = l2 - f
	x = w
c:
	if 16 <= uint32(g) {
		goto j
	}
	T = p
	h = g
k:
	if h == 0 {
		goto b
	}
	if h != 0 {
		goto l
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aH + h
b:
	i = 1
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
e:
	base.MemoryCopy(m, v+u, l1, f)
	goto f
g:
	aI = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	k = 48
	goto h
d:
	m.StepsLeft = b
	return 0
j:
	G = l0 + 96
	H = e + -32
	I = e + -48
	d = p
	J = g
	K = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(I))) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap != 16 {
		goto o
	}
	q = 32
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 16
	r = K
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = l0 + r
	L = s + 96
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = c + r
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	as = aq ^ ar
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(as)
	N = s + 97
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	av = at ^ au
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(av)
	O = s + 98
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	ay = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ay)
	P = s + 99
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	aB = az ^ aA
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aB)
	Q = r + 4
	if q != Q {
		r = Q
		goto q
	}
	y = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aD = Fn8558(m, aC, G, e+-4, G, q)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	if aD == 0 {
		i = y
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aF != q {
		i = y
		goto a
	}
	R = 16
	S = d + R
	z = J - R
	if 15 < uint32(z) {
		d = S
		J = z
		K = y
		goto n
	}
	T = S
	h = z
	goto k
o:
	aK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(H))) = aL
	q = 48
	goto p
l:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, l0+aG+76, T, h)
	goto m
}
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, j, v, w, O, P, Q, R, S, T, x, U, k, V, W int32
	var d, X, f, y, Y, Z, aa, ab, ac, ad, z, A, B, C, ae, e int32
	var af, ag, o, D, ah, ai, aj, E, ak, l, F, G, al, am, an, ao int32
	var p, ap, H, I, J, aq, q, ar, K, n, g, c, as, at, au, L int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, r, s, aE, t, u, aF, i int32
	h = 0
	N = m.G0
	j = N - 16
	m.G0 = j
	if l0 == h {
		i = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 3
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		J = v
		goto e
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn7290(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		i = h
		goto b
	}
	f = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	ac = Fn7203(m, f, aa, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z != -1 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	m.StepsLeft = b - 1
	e = Fn6548(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ag&4 != 0 {
		goto r
	}
	I = 1
s:
	K = I
	n = e
	g = f
	c = d
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if as&3 != 0 {
		goto u
	}
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB & -61441
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aD | aC
	t = n
	u = c
i:
	m.StepsLeft = b - 1
	Fn6549(m, t)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = u
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return i
c:
	m.StepsLeft = b - 1
	Fn7291(m, s)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = r
	u = 0
	goto i
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn7251(m, aq, J)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		i = h
		goto b
	}
	K = 1
	n = 0
	g = q + 8
	c = q
	goto t
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 4 <= uint32(w) {
		goto w
	}
	if w != 3 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = base.I32_rotl(T-2048, int32(22))
	if uint32(x) <= 6 {
		goto x
	}
	k = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	if k == 0 {
		i = h
		goto b
	}
	J = k
	goto e
w:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8606872)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	m.StepsLeft = b - 1
	Fn11755(m, 57, 786691, 8799775, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		i = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
x:
	U = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[80])))
	k = U
	goto y
g:
	r = 0
	s = d
	goto c
k:
	m.StepsLeft = b - 1
	Y = Fn7209(m, f, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto g
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	goto h
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 5146
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto q
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = m.G0
	l = ak - 16
	m.G0 = l
	F = d + 8
	G = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if D == 1 {
		goto A
	}
	m.StepsLeft = b - 1
	an = Fn7275(m, G, F, 1, o, E, l+12, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = an
B:
	if 0 < p {
		goto C
	}
D:
	m.G0 = l + 16
	H = p
E:
	if H <= 0 {
		goto F
	}
	I = 0
	goto s
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	ai = Fn8316(m, d, o, ah, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = ai
	goto E
A:
	m.StepsLeft = b - 1
	al = Fn7276(m, G, F, o, E, l+12, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = al
	goto B
C:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ap + 1
	goto D
F:
	r = e
	s = d
	goto c
d:
	if K == 0 {
		t = n
		u = c
		goto i
	}
	r = n
	s = c
	goto c
u:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if au == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < L {
		goto G
	}
H:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw == 1 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ay & -5
J:
	m.StepsLeft = b - 1
	az = Fn7282(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		goto d
	}
	goto v
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	av = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = av + 1
	goto H
I:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ax | 4
	goto J
}
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, S, u, T, n, U, V, o, W, v, f, p, w, x, y int32
	var z, X, g, A, Y, q, r, s, i, t, Z, B, C, aa, D, E int32
	var F, G, H, I, ab, J, ac, ad, j, ae, c, K, L, N, af, O int32
	var ag, ah, ai, k, aj, P, ak, al, am, l, an, Q, ao, h int32
	var d, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	e = 0
	if l2 == e {
		h = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if R != 0 {
		h = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	if S != 0 {
		h = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if l1 != T {
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn8449(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n == 0 {
		h = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	o = Fn11757(m, V, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn10115(m, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Q = 0
f:
	m.StepsLeft = b - 1
	Fn8450(m, n)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = Q
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l2 + 88
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 56
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+40))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = d
	w = 9
	x = p << (uint(w) % 32)
	y = o + x
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = y
	z = y + p*p<<(uint(w)%32)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = z + x
	X = m.G0
	g = X - 32
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if v < A {
		goto g
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	J = l0 + ab
	m.StepsLeft = b - 1
	ac = Fn10124(m, J, n, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ap = *(*int64)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = J + ae
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	K = 8
	ar = *(*int64)(unsafe.Add(a, uint32(j+K)))
	as = *(*int64)(unsafe.Add(a, uint32(c+K)))
	L = 16
	at = *(*int64)(unsafe.Add(a, uint32(j+L)))
	au = *(*int64)(unsafe.Add(a, uint32(c+L)))
	N = 24
	av = *(*int64)(unsafe.Add(a, uint32(j+N)))
	aw = *(*int64)(unsafe.Add(a, uint32(c+N)))
	if base.B2i32(ap^aq|(ar^as)|(at^au|(av^aw)) == 0) == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	ax = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = aA
	l = 1
c:
	m.G0 = g + 32
	if l != 0 {
		Q = 1
		goto f
	}
	goto e
k:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, P, 8402205)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	m.StepsLeft = b - 1
	Fn11755(m, 57, 158, 8531195, g+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = P
	goto c
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	q = l0
	r = A
	s = Y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = q
	t = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = t + s
	C = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
	D = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	F = aa<<(uint(D)%32) | int32(uint32(E)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(B+C))) = uint16(F)
	G = Z | E<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(G)
	H = 3328
	if base.B2i32(uint32(H) < uint32(G))|base.B2i32(uint32(H) < uint32(F)) != 0 {
		goto k
	}
	I = t + 4
	if I != 512 {
		i = i + 3
		t = I
		goto m
	}
	if 1 < r {
		q = q + 384
		r = r - 1
		s = s + 512
		goto l
	}
	goto h
i:
	l = 0
	goto c
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, O, 8402205)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	m.StepsLeft = b - 1
	Fn11755(m, 57, 158, 8641771, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = O
	goto c
}
func Fn10648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, ag, c, l, n, d, j, g, o, C, ah, i, D, p, ai, aj int32
	var E, q, r, k, s, F, t, G, H, I, ak, J, K, u, L, v int32
	var N, O, P, e, w, x, Q, al, R, am, S, T, an, ao, ap, aq int32
	var ar, U, y, V, z, W, A, B, as, X, at, au, av, aw, Y, Z int32
	var ax, ay, az, aA, aa, ab, ac, aB, ad, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, f, aM, aN, aO, ae, af int32
	h = 0
	ag = m.G0
	c = ag - 1344
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+144))
	d = *(*int32)(unsafe.Add(b, uint32(n)+12))
	j = *(*int32)(unsafe.Add(b, uint32(n)+32))
	g = *(*int32)(unsafe.Add(b, uint32(n)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = h
	o = *(*int32)(unsafe.Add(b, uint32(l)+152))
	C = *(*int32)(unsafe.Add(b, uint32(o)+16))
	ah = *(*int32)(unsafe.Add(b, uint32(o)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l)+148))
	D = *(*int32)(unsafe.Add(b, uint32(i)+24))
	p = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	ai = Fn6707(m, c+44, c+80, 1120)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto d
	}
	af = h
e:
	m.G0 = c + 1344
	m.StepsLeft = a
	return af
a:
	m.StepsLeft = a
	return 0
d:
	if j != 0 {
		goto f
	}
g:
	ac = c + 76
	if ac == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c+44)+12))
	*(*int32)(unsafe.Add(b, uint32(ac))) = aB
	ad = 1
i:
	if ad == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(b, uint32(i)+40))
	m.StepsLeft = a - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, c, l4)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, c, 4)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	m.T0[aG].(func(*base.Module, int32, int32))(m, c, l4)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+76))
	aJ = *(*int32)(unsafe.Add(b, uint32(o)+20))
	m.StepsLeft = a - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, c, c+80, aI, l5, 32)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = aK
b:
	m.StepsLeft = a - 1
	aM = Fn6711(m, c+44)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+80, d*j)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aM != 0 {
		goto k
	}
	ae = 0
l:
	af = ae
	goto e
f:
	E = -1
	q = l2
	r = h
	k = h
	s = c + 1200
	F = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(g) {
		goto n
	}
	L = q
	v = r
	N = k
o:
	O = N - g
	*(*int32)(unsafe.Add(b, uint32(s))) = int32(uint32(v)>>(uint(O)%32)) & int32(int64(E<<(uint(g)%32))^int64(E))
	P = F + 1
	if P != j {
		q = L
		r = v
		k = O
		s = s + 4
		F = P
		goto m
	}
	e = 0
	w = e
	x = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c+1200+x<<2)))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l4, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = Q + w
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l4, R)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(S) < uint32(d) {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = S - d
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = T + d
	m.StepsLeft = a - 1
	an = Fn6702(m, c+44, d, c+72)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = e
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	aq = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, T, d, ap, d)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		f = e
		goto b
	}
	if g != 0 {
		goto q
	}
r:
	ab = x + 1
	if ab != j {
		w = int32(int64(w) + int64(int32(1)<<(uint(g)%32)))
		x = ab
		goto p
	}
	goto g
n:
	t = q
	G = r
	H = k
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = t + 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	J = 8
	K = ak | G<<(uint(J)%32)
	u = H + J
	if uint32(u) < uint32(g) {
		t = I
		G = K
		H = u
		goto s
	}
	L = I
	v = K
	N = u
	goto o
q:
	U = *(*int32)(unsafe.Add(b, uint32(c)+72))
	y = R
	V = 0
	z = Q
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(W) < uint32(d) {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = W - d
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = A + d
	B = V + 1
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l4, B)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if z&1 == 0 {
		goto u
	}
	Y = 1
	Z = int32(uint32(y-Y) >> (uint(Y) % 32))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l4, Z)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	az = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, A, ay, U, d)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		aa = Z
		goto c
	}
	f = e
	goto b
c:
	if B != g {
		y = aa
		V = B
		z = int32(uint32(z) >> 1)
		goto t
	}
	goto r
u:
	X = int32(uint32(y) >> 1)
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l4, X)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	av = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, au, A, U, d)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		aa = X
		goto c
	}
	f = e
	goto b
h:
	ad = 0
	goto i
j:
	f = 0
	goto b
k:
	ae = f
	goto l
}
func Fn11392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var f, n, y, o, z, c, A, g, h, i, an, B, ao, C, ap, D int32
	var aq, p, q, r, s, E, ar, t, F, G, H, I, J, d, K, L int32
	var as, N, O, P, at, u, Q, j, R, S, T, au, av, U, V, e int32
	var v, W, aw, w, X, Y, ax, Z, aa, ab, ac, k, ad, ae, af, ag int32
	var ay, ah, az, ai, aj, l, x, ak, aA, al, aB, am int32
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	n = 1024
	if uint32(n) <= uint32(l3) {
		goto c
	}
	y = l3
d:
	if l3 <= 0 {
		goto e
	}
	o = y
f:
	z = 128
	if z <= l1 {
		goto g
	}
	c = l1
h:
	if 0 < l1 {
		goto i
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c-1))))
	if l1 != 127 {
		goto k
	}
	R = G
	S = f
	T = c
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32((au+R)&255)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(T+l0))) = uint8(av)
a:
	U = 128
	V = 7
	e = int32(uint32(o+V) >> 3)
	v = U - e
	W = l0 + v
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aw&int32(base.Ui32(int32(255))>>(uint((0-o)&V)%32)))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(w)
	if e == U {
		goto b
	}
	if v&1 != 0 {
		goto m
	}
	aa = v
	ab = w
n:
	if e == 127 {
		goto b
	}
	ac = l0 - 2
	k = aa
	ad = ab
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ac + k
	af = 1
	ag = e + ac + k
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ag+af))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ay^ad&255)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+af))) = uint8(ah)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(az^ah)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(ai)
	aj = k - 2
	if aj != 0 {
		k = aj
		ad = ai
		goto o
	}
b:
	l = l0 + 252
	x = 131
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = l0 + x
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ak-5))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	al = 4
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(ak-7))))
	*(*int32)(unsafe.Add(a, uint32(l-al))) = aB
	am = x - al
	if 3 < am {
		l = l - 8
		x = am
		goto p
	}
	m.StepsLeft = b
	return
c:
	y = n
	goto d
e:
	o = n
	goto f
g:
	c = z
	goto h
i:
	A = c & 3
	if 4 <= l1 {
		goto q
	}
	q = f
r:
	r = l2 + q
	s = l0 + q
	E = A
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ar)
	t = 1
	F = E - t
	if F != 0 {
		r = r + t
		s = s + t
		E = F
		goto s
	}
t:
	if 127 < uint32(l1) {
		goto a
	}
	goto j
q:
	g = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + g
	i = l2 + g
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(an)
	B = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(ao)
	C = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
	*(*uint8)(unsafe.Add(a, uint32(h+C))) = uint8(ap)
	D = 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i+D))))
	*(*uint8)(unsafe.Add(a, uint32(h+D))) = uint8(aq)
	p = g + 4
	if c&252 != p {
		g = p
		goto u
	}
	if A == 0 {
		goto t
	}
	q = p
	goto r
k:
	H = 128 - c
	I = 0
	J = I
	d = l0
	K = G
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = d + c
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = 255
	O = int32(*(*uint8)(unsafe.Add(a, uint32((as+K)&N)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(O)
	P = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+P))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32((O+at)&N)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(L+P))) = uint8(u)
	Q = 2
	j = J - Q
	if I-H&-2 != j {
		J = j
		d = d + Q
		K = u
		goto v
	}
	if H&1 == 0 {
		goto a
	}
	R = u
	S = 0 - j
	T = c - j
	goto l
m:
	X = 127
	Y = X - e
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+X))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(ax^w&255)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(l0+Y))) = uint8(Z)
	aa = Y
	ab = Z
	goto n
}
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bq, c, v, V, W, br, X, bs, Y, bt, bu, F, bv, bw, bx, by int32
	var bz, bA, bB, l, G, Z, aa, g, n, ab, ac, ad, bC, bD, ae, af int32
	var bE, ag, bF, ah, ai, bG, aj, bH, H, w, bI, ak, bJ, al, am, an int32
	var ao, x, y, ap, bK, bL, I, aq, bM, bN, e, o, ar, bO, bP, as int32
	var J, f, bQ, bR, at, p, au, bS, bT, K, h, q, av, aw, ax, bU int32
	var bV, ay, az, bW, aA, bX, aB, aC, bY, aD, bZ, L, N, b0, aE, b1 int32
	var aF, O, aG, aH, i, r, aI, aJ, aK, b2, b3, aL, aM, b4, aN, b5 int32
	var aO, aP, b6, aQ, b7, P, z, b8, aR, b9, aS, aT, aU, aV, A, B int32
	var aW, ca, cb, Q, aX, aY, s, k, aZ, a0, cc, a1, cd, a2, ce, R int32
	var a3, cf, a4, j, t, a5, a6, a7, cg, ch, a8, a9, ci, ba, cj, bb int32
	var bc, ck, bd, cl, S, T, cm, be, cn, bf, co, cp, u, bg, cq, bh int32
	var cr, cs, ct, bi, C, bj, D, cu, E, cv, bk, cw, cx, bl, cy, cz int32
	var bm, cA, cB, bn, bo, bp, U, cC, cD, cE, cF, cG, d int32
	var cH, cI int64
	_, _, _, _ = bA, bM, bQ, co
	bq = m.G0
	c = bq - 48
	m.G0 = c
	v = -1
	if l3&-1073741817 != 0 {
		d = v
		goto b
	}
	V = 0
	W = l1 - l2
	if base.B2i32(l1 != l2)&base.B2i32(V < l3)&(base.B2i32(uint32(W) < uint32(l3))|base.B2i32(uint32(V-l3) < uint32(W))) != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bu != 0 {
		goto f
	}
	if uint32(l3) < 24 {
		d = v
		goto b
	}
	if l1 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 369832251558649162
	e = l0 + 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+384))
	if ar == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, c+40, 8, o, e)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
i:
	if l1 == l2 {
		goto j
	}
	J = l2
k:
	f = l3 - 16
	m.StepsLeft = b - 1
	bQ = Fn11589(m, l0, l1, J+8, f)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = J + l3 - 8
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	au = *(*int32)(unsafe.Add(a, uint32(p)+384))
	if au == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32))(m, at, c+32, 8, p, e)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
m:
	K = c + 40
	h = K
	q = c + 48
	av = 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = q - aw
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bU)
	ay = 2
	az = q - ay
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = h + aw
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bW)
	aB = 3
	aC = q - aB
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = h + ay
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bY)
	L = 4
	N = q - L
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aE = h + aB
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(b0)
	aF = av - L
	if aF != 0 {
		h = h + L
		q = N
		av = aF
		goto n
	}
	O = int32(uint32(f) >> 1)
	if O == 0 {
		goto c
	}
	aG = O & 3
	aH = l1 + f
	if 8 <= uint32(f) {
		goto o
	}
	aU = l1
	aV = aH
p:
	A = aU
	B = aV - 1
	aW = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ca)
	Q = 1
	aX = aW - Q
	if aX != 0 {
		A = A + Q
		B = B - Q
		aW = aX
		goto q
	}
c:
	aY = c + 32
	if aY != 0 {
		goto r
	}
	j = e
	t = l0 + 40
	a5 = 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = t - a6
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cg)
	a8 = 2
	a9 = t - a8
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = j + a6
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cj)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(ci)
	bb = 3
	bc = t - bb
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bd = j + a8
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ck)
	S = 4
	T = t - S
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	be = j + bb
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cm)
	bf = a5 - S
	if bf != 0 {
		j = j + S
		t = T
		a5 = bf
		goto s
	}
t:
	m.StepsLeft = b - 1
	co = Fn11589(m, l0, l1, l1, f)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+384))
	if bg == 0 {
		goto u
	}
	bh = c + 40
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32))(m, bh, bh, 8, u, e)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
v:
	m.StepsLeft = b - 1
	cs = Fn9339(m, l1, f, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto w
	}
	U = -1
x:
	m.StepsLeft = b - 1
	Fn6422(m, c+40, 8)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, c, 20)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, c+32, 8)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, e, 8)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if U != -1 {
		d = U
		goto b
	}
	m.StepsLeft = b - 1
	Fn6422(m, l1, f)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, X, 8549797)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 162, Y, Y)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt == 0 {
		d = X
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if l1 == 0 {
		goto y
	}
	F = l1 + 8
	if l3 != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	bv = Fn9339(m, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		d = v
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1+l3)+8)) = cH
	m.StepsLeft = b - 1
	Fn6422(m, c, 20)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	by = Fn8544(m, l0+32, 8)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by <= 0 {
		d = v
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
	m.StepsLeft = b - 1
	bA = Fn11589(m, l0, F, F, l3+8)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = l3 + 16
	G = int32(uint32(l) >> 1)
	if G == 0 {
		goto d
	}
	Z = G & 3
	aa = l1 + l
	if 8 <= uint32(l) {
		goto B
	}
	an = l1
	ao = aa
C:
	x = an
	y = ao - 1
	ap = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bK)
	I = 1
	aq = ap - I
	if aq != 0 {
		x = x + I
		y = y - I
		ap = aq
		goto D
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 369832251558649162
	m.StepsLeft = b - 1
	bM = Fn11589(m, l0, l1, l1, l)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = l
	goto b
y:
	d = l3 + 16
	goto b
z:
	base.MemoryCopy(m, F, l2, l3)
	goto A
B:
	g = l1
	n = aa
	ab = G & 2147483644
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = n - ac
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bC)
	ae = 2
	af = n - ae
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = g + ac
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bE)
	ah = 3
	ai = n - ah
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = g + ae
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bG)
	H = 4
	w = n - H
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ak = g + ah
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bI)
	al = g + H
	am = ab - H
	if am != 0 {
		g = al
		n = w
		ab = am
		goto E
	}
	if Z == 0 {
		goto d
	}
	an = al
	ao = w
	goto C
g:
	d = l3 - 16
	goto b
h:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn9296(m, l2, c+40, 8, o, o+128, o+256, e, bO)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	as = l3 - 8
	if as != 0 {
		goto F
	}
G:
	J = l2 - 8
	goto k
F:
	base.MemoryCopy(m, l1, l1+8, as)
	goto G
l:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn9296(m, at, c+32, 8, p, p+128, p+256, e, bS)
	a = m.M
	b = m.StepsLeft
	goto m
o:
	i = l1
	r = aH
	aI = O & 2147483644
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	aK = r - aJ
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(b2)
	aL = 2
	aM = r - aL
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = i + aJ
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(b4)
	aO = 3
	aP = r - aO
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = i + aL
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(b6)
	P = 4
	z = r - P
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aR = i + aO
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(b8)
	aS = i + P
	aT = aI - P
	if aT != 0 {
		i = aS
		r = z
		aI = aT
		goto H
	}
	if aG == 0 {
		goto c
	}
	aU = aS
	aV = z
	goto p
r:
	s = l0 + 40
	k = aY
	aZ = 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(s-a0))) = uint8(cc)
	a1 = 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k+a0))))
	*(*uint8)(unsafe.Add(a, uint32(s-a1))) = uint8(cd)
	a2 = 3
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(k+a1))))
	*(*uint8)(unsafe.Add(a, uint32(s-a2))) = uint8(ce)
	R = 4
	a3 = s - R
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k+a2))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cf)
	a4 = aZ - R
	if a4 != 0 {
		s = a3
		k = k + R
		aZ = a4
		goto I
	}
	goto t
u:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn9296(m, K, K, 8, u, u+128, u+256, e, cq)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	bi = 0
	C = bi
	bj = bi
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = c + C
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = c + 40 + C
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bk = 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(D+bk))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(E+bk))))
	bl = 2
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(D+bl))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(E+bl))))
	bm = 3
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(D+bm))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(E+bm))))
	bn = bj | (cu ^ cv) | (cw ^ cx) | (cy ^ cz) | (cA ^ cB)
	bo = C + 4
	if 8 != bo {
		C = bo
		bj = bn
		goto J
	}
	if bn&255 != 0 {
		goto K
	}
	bp = f
L:
	U = bp
	goto x
K:
	bp = -1
	goto L
}
func Fn12048(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, I, c, J, K, L, N, v, O, k, P, Q, l, R, S, w int32
	var T, U, g, V, x, W, d, X, Y, q, Z, y, aa, ab, ac, ad int32
	var ae, af, z, ag, r, A, ah, ai, s, aj, B, ak, t, al, am, an int32
	var ao, ap, C, aq, u, ar, n, o, as, i, at, D, p, au, E, av int32
	var aw, ax, ay, az, aA, h, aB, F, aC, aD, G, aE, aF, aG, H, e int32
	var f, aH, aI, aJ int32
	_, _ = ax, az
	j = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = j
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c+16))) = c + 36
	K = *(*int32)(unsafe.Add(b, _consts[82]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 32
	m.StepsLeft = a - 1
	L = Fn728(m, J, 8617468, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	v = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if v < 0 {
		goto g
	}
	k = 0
	P = *(*int32)(unsafe.Add(b, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	l = Fn11838(m, P, k, Q, v, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	g = Fn11990(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	d = Fn6602(m, 57179944)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)))
	ab = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	ad = Fn6429(m, ab, y, ac)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn24279(m, z, 2, 8813520, z)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = d
	f = g
b:
	m.StepsLeft = a - 1
	Fn11991(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8246(m, l)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7830(m, e)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn698(m, 2, 8645664, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
h:
	S = *(*int32)(unsafe.Add(b, _consts[0]))
	if S != 0 {
		e = k
		f = j
		goto b
	}
	w = 0
	m.StepsLeft = a - 1
	Fn24279(m, w, 2, 8404749, w)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = k
	f = j
	goto b
i:
	x = 0
	m.StepsLeft = a - 1
	Fn24279(m, x, 2, 8612857, x)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = k
	f = 0
	goto b
j:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn24279(m, q, 2, 8902076, q)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = q
	f = g
	goto b
d:
	r = 0
	if d == r {
		s = r
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	if A == 0 {
		s = r
		goto e
	}
	m.StepsLeft = a - 1
	ah = Fn7425(m, A, l)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = ah
e:
	if s == 0 {
		goto k
	}
	t = 0
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	an = Fn7832(m, 57179864, d+4, t, al, am, l, g, t, t)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto l
	}
	u = 0
	ar = m.G0
	n = ar - 16
	m.G0 = n
	m.StepsLeft = a - 1
	o = Fn7829(m, d, u)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if o <= 0 {
		h = u
		goto f
	}
	m.StepsLeft = a - 1
	i = Fn11757(m, o, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	p = Fn11757(m, o<<1, 9076928, D)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p != 0 {
		goto m
	}
	E = D
n:
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = i
	m.StepsLeft = a - 1
	ax = Fn7829(m, d, n+12)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn7161(m, 0, p, i, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = p
f:
	m.G0 = n + 16
	if h == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	aD = Fn24553(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	G = Fn4551(m, 8925551, 6, h, aD)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	aG = *(*int32)(unsafe.Add(b, uint32(G)+4))
	if aG&64 != 0 {
		goto q
	}
	H = 262
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = H
	e = d
	f = g
	goto b
k:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn24279(m, B, 2, 8405753, B)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = d
	f = g
	goto b
l:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn24279(m, C, 2, 8612944, C)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = d
	f = g
	goto b
m:
	E = i
	goto n
o:
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, p, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = u
	goto f
p:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn24279(m, F, 2, 8902103, F)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = d
	f = g
	goto b
q:
	H = 6
	goto r
}
func Fn12344(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, t, u, v, j, k, l, w, e, n, x, y, z, o, p int32
	var A, f, B, C, D, E, F, G, H, I, J, K, q, d, L, N int32
	var O, P, Q, R, r, S, T, s, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, g, h, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _ = F, H, O, Q, S, Y, ae, ag, ao, aq, ay, aA
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	m.StepsLeft = b - 1
	Fn12339(m, l0, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j - k
	if k < j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	if c == l {
		goto f
	}
	e = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if n != c {
		e = n
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12580(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if f != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if q != 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, _consts[84]))
	if ak != 0 {
		goto l
	}
m:
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto n
	}
o:
	if g != 0 {
		goto p
	}
q:
	au = *(*int32)(unsafe.Add(a, _consts[84]))
	if au != 0 {
		goto r
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[83])) = w
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[84]))
	if B != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
t:
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 57636660
	G = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = G - D
	H = 57636696
	I = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = I - 1
	goto u
j:
	d = q - 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(d) < uint32(L) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(N) <= uint32(d) {
		goto d
	}
	O = 57637024
	P = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	Q = 57636664
	R = *(*int32)(unsafe.Add(a, _consts[92]))
	r = 1
	*(*int32)(unsafe.Add(a, _consts[92])) = R - r
	S = 57637028
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	s = T + r
	*(*int32)(unsafe.Add(a, _consts[93])) = s
	U = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[95])) = base.B2i32(s < U)
v:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto k
d:
	V = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 57636668
	Z = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = Z - W
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	if aa != 0 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 57636660
	af = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = af - ac
	ag = 57636696
	ah = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ah - 1
	goto x
l:
	al = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 57636660
	ap = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ap - am
	aq = 57636696
	ar = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ar - 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 57636660
	az = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = az - aw
	aA = 57636696
	aB = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aB - 1
	goto s
}
func Fn12363(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, e, c, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, l, n, g, o, U int32
	var p, V, q, W, X, Y, Z, aa, r, j, ab, ac, ad, ae, af, f int32
	var ag, ah, ai, aj, ak, al, am, k, h, an, i int32
	var d, ao, s, t int64
	_, _ = J, L
	if l1 == 0 {
		goto h
	}
	if l2 < 0 {
		goto i
	}
	d = l2
	e = 2
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = int64(*(*int32)(unsafe.Add(a, uint32(c)+128)))
	if ao < d {
		goto k
	}
	if l3 == -1 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ad&144 == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn12349(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l3 == 7811 {
		goto p
	}
	if l3 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	h = e | 4096
c:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(an)
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(h)
f:
	i = 0
d:
	m.StepsLeft = b
	return i
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if u&144 == 0 {
		w = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(w)
		goto f
	}
	m.StepsLeft = b - 1
	Fn12293(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	x = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	d = base.I64_extend_i32_u(x)
	e = 514
	goto j
k:
	if 4294967293 < uint32(l3-1) {
		goto b
	}
	if l3 == 7811 {
		goto r
	}
	m.StepsLeft = b - 1
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if R&144 != 0 {
		goto s
	}
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(T)
t:
	l = 18
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		i = l
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+280))
	if g == 0 {
		i = l
		goto d
	}
	o = 18
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	U = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = U + 1
	m.StepsLeft = b
	return o
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(y) <= uint32(l1) {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(z) <= uint32(l1) {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if !(uint32(l1) < uint32(B)) {
		C = *(*int32)(unsafe.Add(a, uint32(c)+344))
		*(*int32)(unsafe.Add(a, uint32(l1))) = C
		*(*int32)(unsafe.Add(a, uint32(c)+344)) = l1
		goto b
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if D != 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, _consts[84]))
	if F != 0 {
		goto x
	}
y:
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l1
	goto b
w:
	m.StepsLeft = b - 1
	Fn12229(m, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
x:
	G = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 57636660
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = K - H
	L = 57636696
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = N - 1
	goto y
s:
	m.StepsLeft = b - 1
	Fn12293(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto t
l:
	s = 31
	if uint64(d) <= uint64(s) {
		goto z
	}
	t = d
A:
	p = base.I32_wrap_i64(t) + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p <= V {
		goto B
	}
	m.StepsLeft = b - 1
	Y = Fn12289(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		i = 7
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = aa
C:
	j = base.I32_wrap_i64(d)
	if j != 0 {
		goto D
	}
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+j))) = uint8(ac)
	h = e
	goto c
z:
	t = s
	goto A
B:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	X = W & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(X)
	r = q
	goto C
D:
	base.MemoryCopy(m, r, l1, j)
	goto E
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae == 0 {
		goto o
	}
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+368))
	if uint32(ag) <= uint32(l1) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(ah) <= uint32(l1) {
		k = 128
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(l1) < uint32(ai) {
		goto e
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+318)))
	k = aj
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	h = e
	goto c
e:
	ak = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = al
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	h = e | 8192
	goto c
}
func Fn12446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, C, k, d, D, h, E, F, G, H, o, I, p, J, q, r int32
	var i, K, s, l, t, u, e, v, c, L, N, O, P, Q, w, R int32
	var x, S, y, z, j, T, A, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, g, al, am, an, B, ao, ap, f int32
	_, _ = af, ah
	n = 0
	if l2 == n {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	k = 0
h:
	m.StepsLeft = b - 1
	d = Fn12235(m, base.I64_extend_i32_u(k+25))
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	l = d + 24
	t = k + 1
	if t != 0 {
		goto j
	}
k:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	e = d
	v = l
l:
	m.StepsLeft = b - 1
	c = Fn12466(m, l0+396, v, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	if c == e {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn12346(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = e
b:
	m.StepsLeft = b
	return f
f:
	e = n
	v = l1
	goto l
g:
	m.StepsLeft = b - 1
	C = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	k = C & 1073741823
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	h = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if E != 0 {
		f = h
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if F != 0 {
		f = h
		goto b
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < H {
		goto p
	}
q:
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(o)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = I + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if p == o {
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn12288(m, p, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 7
	r = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if r == 0 {
		f = h
		goto b
	}
	i = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	K = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = K + 1
	s = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if s != 0 {
		i = s
		goto r
	}
	f = h
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto q
j:
	base.MemoryCopy(m, l, l1, t)
	goto k
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if N != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if O != 0 {
		goto c
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < Q {
		goto s
	}
t:
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(w)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = R + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if x == w {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12288(m, x, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 7
	z = *(*int32)(unsafe.Add(a, uint32(y)+164))
	if z == 0 {
		goto c
	}
	j = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = T + 1
	A = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if A != 0 {
		j = A
		goto u
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(U) <= uint32(e) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(V) <= uint32(e) {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(e) < uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto t
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if Z != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	if ab != 0 {
		goto x
	}
y:
	aj = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
v:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn12229(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
x:
	ac = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 57636660
	ag = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ag - ad
	ah = 57636696
	ai = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ai - 1
	goto y
n:
	al = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = al | 16384
	am = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if am == 0 {
		goto z
	}
e:
	m.StepsLeft = b - 1
	Fn12226(m, l0, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto o
z:
	an = *(*int32)(unsafe.Add(a, uint32(g)+24))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	if B != 0 {
		goto A
	}
	goto e
	goto e
}
func Fn12804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, I, J, K, L, v, N, O, P, h, Q, R, S, T, U int32
	var p, V, W, X, q, Y, Z, aa, ab, i, r, s, ac, ad, ae, af int32
	var t, ag, ah, ai, c, f, w, j, e, aj, x, u, ak, k, l, n int32
	var y, z, al, A, B, C, am, D, an, ao, o int32
	var E, F, G, H int64
	_ = W
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == g {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = r<<2 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(ac) <= uint32(l1) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(ad) <= uint32(l1) {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(l1) < uint32(ae) {
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+318)))
	if uint32(af) < uint32(s) {
		goto b
	}
	c = l1
	f = r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if l2 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	e = Fn12249(m, d, base.I64_extend_i32_u(j)+1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	if j != 0 {
		goto j
	}
k:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(j+e))) = uint8(x)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[97]))))
	if x <= ak {
		goto f
	}
	if u == 91 {
		goto l
	}
	k = u
m:
	l = 1
	n = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l+e))))
	if k == y {
		goto o
	}
	A = l
	B = y
p:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(B)
	C = 1
	l = A + C
	n = n + C
	goto n
d:
	m.StepsLeft = b
	return o
q:
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	c = i
	f = g
	goto c
h:
	if d != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	if K != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = aa
t:
	if i != 0 {
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	I = Fn12249(m, d, 8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		i = I
		goto t
	}
a:
	m.StepsLeft = b
	return 0
s:
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	v = m.T0[L].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(O) <= 7 {
		goto u
	}
v:
	E = *(*int64)(unsafe.Add(a, _consts[101]))
	if E <= 0 {
		goto g
	}
	F = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	G = base.I64_extend_i32_s(v)
	if E-G <= F {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
g:
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	h = m.T0[P].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h == 0 {
		o = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	p = S + U
	*(*int32)(unsafe.Add(a, _consts[87])) = p
	V = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(V) < uint32(p) {
		goto x
	}
y:
	W = 57636696
	X = *(*int32)(unsafe.Add(a, _consts[88]))
	q = X + 1
	*(*int32)(unsafe.Add(a, _consts[88])) = q
	Y = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(Y) < uint32(q) {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	c = h
	f = g
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[100])) = 8
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[102])) = 1
	H = *(*int64)(unsafe.Add(a, _consts[105]))
	if base.B2i32(H == 0)|base.B2i32(F < H-G) != 0 {
		goto g
	}
	o = g
	goto d
x:
	*(*int32)(unsafe.Add(a, _consts[103])) = p
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[104])) = q
	goto A
b:
	m.StepsLeft = b - 1
	t = Fn12250(m, d, l1, base.I64_extend_i32_u(s))
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn12231(m, d, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	if 129 <= uint32(s) {
		goto b
	}
	c = l1
	f = r
	goto c
B:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	c = t
	f = ah
	goto c
f:
	D = 2
	*(*int32)(unsafe.Add(a, uint32(c+f<<(uint(D)%32)+4))) = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(an) < uint32(D) {
		o = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn12793(m, l0, e, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = c
	goto d
C:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(am)
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(c+f<<2+4))) = 0
	m.StepsLeft = b
	return c
j:
	base.MemoryCopy(m, e, w, j)
	goto k
l:
	k = 93
	goto m
o:
	z = l + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	if al != k {
		goto C
	}
	A = z
	B = k
	goto p
}
func Fn12887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, e, c, N, y, k, O, l, n, P, z, A, Q, B, R int32
	var o, C, S, T, D, p, U, q, V, r, s, E, W, X, Y, F int32
	var G, Z, aa, t, H, f, ab, ac, ad, d, ae, af, ag, u, ah, ai int32
	var aj, ak, v, j, al, I, J, K, w, am, an, ao, ap, aq, ar, L int32
	var as, at, au, av, aw, g int32
	var h int64
	i = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N != 0 {
		goto j
	}
k:
	switch x - 168 {
	case 0, 1, 11:
		goto c
	default:
	case 4:
		goto l
	}
d:
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	D = 2
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	if U != 0 {
		g = D
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		t = p
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V <= 0 {
		t = p
		goto e
	}
	r = 8
	s = 0
	E = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(r+E)))
	m.StepsLeft = b - 1
	X = Fn13015(m, 0, W, l1, -1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto n
	}
	F = s + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if F < Z {
		r = r + 16
		s = F
		E = G
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aa
e:
	H = 0
	m.StepsLeft = b - 1
	f = Fn12854(m, t, l1, H, H)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if f == 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ac != 169 {
		goto f
	}
	ad = 172
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah <= u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	v = d + u<<4
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+8))) = f
	j = d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	I = j
	J = -1
	K = 1
q:
	if I == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w | 134217728
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12230(m, an, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = h
	ap = 168
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ap)
	if K != 0 {
		goto r
	}
	L = J
s:
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w & 515
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+48))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = at
	if w&3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = am
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+83)))
	if aw != 0 {
		g = D
		goto a
	}
	goto d
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if S != T {
		g = i
		goto a
	}
	goto c
j:
	switch x - 168 {
	case 0:
	case 1:
		goto t
	default:
		g = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k <= 0 {
		A = i
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = y + 24
	n = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if O == P {
		A = n
		goto i
	}
	z = n + 1
	if k != z {
		l = l + 48
		n = z
		goto u
	}
	goto d
i:
	if A == k {
		g = i
		goto a
	}
	goto k
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if Q&1 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == R {
		m.StepsLeft = b
		return 1
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if C != 0 {
		o = C
		goto v
	}
	goto c
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = al
	J = s
	K = 0
	goto q
b:
	m.StepsLeft = b
	return 0
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	af = Fn12796(m, ae, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	j = af
	goto g
p:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	aj = Fn12865(m, ai, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	j = aj
	goto g
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	L = ar - 1
	goto s
}
func Fn12917(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, L, e, x, N, y, O, d, z, k, P, Q, l, A, n, R int32
	var S, T, U, g, V, W, c, B, X, Y, h, Z, aa, ab, C, i int32
	var ac, ad, D, ae, af, ag, E, ah, ai, aj, F, ak, al, am, an, ao int32
	var ap, aq, G, o, ar, as, at, au, p, av, aw, ax, q, ay, r, s int32
	var f, az, t, j, u, v, aA, H, aB, aC, aD, I, aE, aF, J, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, K, aR int32
	_, _ = S, aM
	w = 0
	L = m.G0
	e = L - 32
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = x + N
	if y == w {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if O != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = y + l - 1
	n = *(*int32)(unsafe.Add(a, uint32(d)+108))
	R = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if R <= n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = n + 1
	U = *(*int32)(unsafe.Add(a, uint32(d)+104))
	g = U + n*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(g))) = 76
h:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if V <= 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = W
	B = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X < 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if h != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn12288(m, l0, 8443099, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
c:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= ap {
		goto l
	}
m:
	K = B + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if K < aR {
		c = c + 24
		B = K
		goto i
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z != 0 {
		goto n
	}
	k = l0
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k)+27)))
	Q = P | 2
	*(*uint16)(unsafe.Add(a, uint32(k)+27)) = uint16(Q)
	goto f
n:
	k = z
	goto o
g:
	m.StepsLeft = b - 1
	S = Fn12428(m, d, 76, 0, l, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 1
	m.StepsLeft = b - 1
	i = Fn12931(m, ab, C, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i != 0 {
		goto q
	}
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = 0
	m.StepsLeft = b - 1
	ak = Fn12832(m, d, 119, aj, F, F, i, -9)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	m.StepsLeft = b - 1
	Fn12898(m, l0, 0, 8992182, e+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z == 1 {
		goto p
	}
	goto k
q:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	D = Fn12452(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D != 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	E = ag
t:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = E
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	goto r
s:
	E = D
	goto t
l:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	G = base.B2i32(aq == 0)
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if as != 0 {
		goto u
	}
	p = G
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if av != 0 {
		goto w
	}
	q = p
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	f = Fn12931(m, ay, s, q+1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = 0
	if base.B2i32(f == t)|base.B2i32(s <= t) == t {
		goto y
	}
z:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aH != 0 {
		goto d
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	aJ = aI + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aJ)
d:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	aM = Fn12832(m, d, 119, aK, aL+q, 0, f, -9)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	m.StepsLeft = b - 1
	Fn12898(m, l0, 0, 8992074, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto m
u:
	at = *(*int32)(unsafe.Add(a, uint32(o)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au + G
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax + p
	goto x
y:
	j = r + 8
	u = f + 20
	v = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	H = Fn12452(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if H != 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	I = aD
C:
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	*(*uint8)(unsafe.Add(a, uint32(aE+v))) = uint8(aF)
	J = v + 1
	if s != J {
		j = j + 16
		u = u + 4
		v = J
		goto A
	}
	goto z
B:
	I = H
	goto C
}
func Fn13044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, n, o, p, q, r, s, e, f, L, c, d, N, O, t, E int32
	var u, F, v, w, x, g, G, y, z, h, A, H, P, Q, i, B int32
	var I, R, S, j, C, J, T, U, k, D, K, V, W int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		goto f
	}
	if l&223 != 83 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n == 0 {
		goto h
	}
	if n&223 != 81 {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if o == 0 {
		goto j
	}
	if o&223 != 76 {
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if p == 0 {
		goto l
	}
	if p&223 != 73 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q == 0 {
		goto n
	}
	if q&223 != 84 {
		goto o
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if r == 0 {
		goto p
	}
	if r&223 != 69 {
		goto q
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if s == 0 {
		goto r
	}
	if s == 95 {
		goto s
	}
	e = 8820010
	f = s + 11112448
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = e
	d = L
a:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[106]))))
	if d != O {
		goto c
	}
s:
	t = 7
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E+t))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if base.B2i32(u == 0)|base.B2i32(u != F) != 0 {
		y = u
		z = F
		goto d
	}
	v = E + 8
	w = 8542578
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if g == 0 {
		y = g
		z = x
		goto d
	}
	G = 1
	if g == x {
		v = v + G
		w = w + G
		goto t
	}
	y = g
	z = x
d:
	if y-z == 0 {
		goto u
	}
	k = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))))
	if D == K {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[106]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[106]))))
	if V != W {
		goto c
	}
x:
	k = k + 1
	goto v
c:
	m.StepsLeft = b
	return 0
f:
	c = 8820004
	d = 0
	goto a
g:
	e = 8820004
	f = l + 11112448
	goto b
h:
	c = 8820005
	d = 0
	goto a
i:
	e = 8820005
	f = n + 11112448
	goto b
j:
	c = 8820006
	d = 0
	goto a
k:
	e = 8820006
	f = o + 11112448
	goto b
l:
	c = 8820007
	d = 0
	goto a
m:
	e = 8820007
	f = p + 11112448
	goto b
n:
	c = 8820008
	d = 0
	goto a
o:
	e = 8820008
	f = q + 11112448
	goto b
p:
	c = 8820009
	d = 0
	goto a
q:
	e = 8820009
	f = r + 11112448
	goto b
r:
	c = 8820010
	d = 0
	goto a
u:
	h = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))))
	if A == H {
		goto z
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[106]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[106]))))
	if P != Q {
		goto A
	}
B:
	h = h + 1
	goto y
A:
	if l2 == 0 {
		goto c
	}
	i = 7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[110]))))
	if B == I {
		goto D
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[106]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[106]))))
	if R == S {
		goto e
	}
	j = 7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[108]))))
	if C == J {
		goto F
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[106]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[106]))))
	if T != U {
		goto c
	}
G:
	j = j + 1
	goto E
z:
	if A != 0 {
		goto B
	}
	m.StepsLeft = b
	return 1
e:
	i = i + 1
	goto C
D:
	if B != 0 {
		goto e
	}
	m.StepsLeft = b
	return 1
F:
	if C != 0 {
		goto G
	}
	m.StepsLeft = b
	return 1
w:
	if D != 0 {
		goto x
	}
	m.StepsLeft = b
	return 1
}
func Fn13151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, d, O, P, e, B, Q, C, R, f, S, D, T, g int64
	var U, r, h, s, V, W, E, l, X, Y, Z, aa, F, i, t, ab int32
	var ac, G, n, ad, ae, af, ag, u, ah, ai, aj, ak, c, al, j, v int32
	var am, an, H, o, ao, ap, aq, ar, k, w, as, at, I, p, au, av int32
	var aw, ax, J, K, ay int32
	var x, y, z, A float64
	_, _, _, _ = aa, ag, ar, ax
	q = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(U)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if s&36 != 0 {
		goto f
	}
	if s&8 != 0 {
		goto g
	}
	if s&18 == 0 {
		d = q
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if V == 0 {
		d = q
		goto a
	}
	W = m.G0
	E = 16
	l = W - E
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	aa = Fn12408(m, X, l+8, Y, Z)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + E
	d = N
a:
	F = base.I32_wrap_i64(d)
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if t&36 != 0 {
		goto h
	}
	if t&8 != 0 {
		goto i
	}
	if t&18 == 0 {
		e = q
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ab == 0 {
		e = q
		goto b
	}
	ac = m.G0
	G = 16
	n = ac - G
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	m.StepsLeft = b - 1
	ag = Fn12408(m, ad, n+8, ae, af)
	a = m.M
	b = m.StepsLeft
	P = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + G
	e = P
b:
	u = F<<3 + 48
	B = base.I64_extend_i32_u(u)
	if r != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn12235(m, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	c = aj
k:
	if c == 0 {
		goto l
	}
	if u != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if v&36 != 0 {
		goto o
	}
	if v&8 != 0 {
		goto p
	}
	C = 0
	if v&18 == 0 {
		f = C
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if am == 0 {
		f = C
		goto c
	}
	an = m.G0
	H = 16
	o = an - H
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	m.StepsLeft = b - 1
	ar = Fn12408(m, ao, o+8, ap, aq)
	a = m.M
	b = m.StepsLeft
	R = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + H
	f = R
c:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if w&36 != 0 {
		goto q
	}
	if w&8 != 0 {
		goto r
	}
	D = 0
	if w&18 == 0 {
		g = D
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if as == 0 {
		g = D
		goto d
	}
	at = m.G0
	I = 16
	p = at - I
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = b - 1
	ax = Fn12408(m, au, p+8, av, aw)
	a = m.M
	b = m.StepsLeft
	T = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + I
	g = T
d:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_wrap_i64(e)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(g)
	K = 48
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + K
	m.StepsLeft = b - 1
	Fn12362(m, l0, c, K, J, 7912)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	d = L
	goto a
g:
	x = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto t
	}
	d = base.I64_trunc_sat_f64_s(x)
	goto a
s:
	d = int64(-9223372036854775807 - 1)
	goto a
t:
	d = 9223372036854775807
	goto a
h:
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	e = O
	goto b
i:
	y = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		goto u
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	e = base.I64_trunc_sat_f64_s(y)
	goto b
u:
	e = int64(-9223372036854775807 - 1)
	goto b
v:
	e = 9223372036854775807
	goto b
j:
	m.StepsLeft = b - 1
	ah = Fn12249(m, r, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		c = ah
		goto k
	}
e:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn12364(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	m.StepsLeft = b
	return
m:
	base.MemoryFill(m, c, int32(0), u)
	goto n
o:
	Q = *(*int64)(unsafe.Add(a, uint32(j)))
	f = Q
	goto c
p:
	z = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(z, float64(-9.223372036854775e+18)) != 0 {
		goto w
	}
	if base.F64_gt(z, float64(9.223372036854775e+18)) != 0 {
		goto x
	}
	f = base.I64_trunc_sat_f64_s(z)
	goto c
w:
	f = int64(-9223372036854775807 - 1)
	goto c
x:
	f = 9223372036854775807
	goto c
q:
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	g = S
	goto d
r:
	A = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(A, float64(-9.223372036854775e+18)) != 0 {
		goto y
	}
	if base.F64_gt(A, float64(9.223372036854775e+18)) != 0 {
		goto z
	}
	g = base.I64_trunc_sat_f64_s(A)
	goto d
y:
	g = int64(-9223372036854775807 - 1)
	goto d
z:
	g = 9223372036854775807
	goto d
}
func Fn13261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var cD, b, j, cE, cF, c, cG, cH, cI, cJ, cK, ar, cL, as, at, cM int32
	var au, ab, av, aw, ax, ay, az, cN, cO, cP, cQ, cR, ac, cS, aA, aB int32
	var cT, cU, cV, cW, aC, cX, aD, aE, cY, aF, ad, aG, aH, aI, aJ, aK int32
	var cZ, c0, c1, c2, c3, ae, c4, aL, aM, c5, af, aN, c6, c7, c8, C int32
	var ag, c9, da, aO, db, dc, l, D, E, aP, dd, de, df, aQ, aR, dg int32
	var aS, aT, dh, aU, di, dj, dk, dl, dm, aV, aW, dn, aX, do, F, G int32
	var dp, d, dq, dr, H, ah, ds, dt, aY, du, dv, n, I, J, aZ, dw int32
	var dx, dy, a0, a1, dz, a2, a3, dA, a4, dB, dC, dD, dE, dF, a5, a6 int32
	var dG, a7, K, a8, a9, ba, dH, dI, ai, bb, dJ, e, dK, dL, L, aj int32
	var dM, dN, bc, dO, dP, o, N, O, bd, dQ, dR, dS, be, bf, dT, bg int32
	var bh, dU, bi, dV, dW, dX, dY, dZ, bj, bk, d0, bl, bm, bn, ak, d1 int32
	var f, d2, d3, P, al, d4, d5, bo, d6, d7, p, Q, R, bp, d8, d9 int32
	var ea, bq, br, eb, bs, bt, ec, bu, ed, ee, ef, eg, eh, bv, bw, ei int32
	var ej, bx, S, T, ek, g, el, em, U, am, en, eo, by, ep, eq, q int32
	var V, W, bz, er, es, et, bA, bB, eu, bC, bD, ev, bE, ew, ex, ey int32
	var ez, eA, bF, bG, eB, bH, X, bI, bJ, bK, eC, eD, an, bL, eE, h int32
	var eF, eG, Y, ao, eH, eI, bM, eJ, eK, r, Z, aa, bN, eL, eM, eN int32
	var bO, bP, eO, bQ, bR, eP, bS, eQ, eR, eS, eT, eU, bT, bU, eV, bV int32
	var bW, bX, bY, bZ, b0, k, eW, eX, eY, b1, eZ, b2, b3, e0, b4, ap int32
	var b5, b6, b7, b8, b9, e1, e2, e3, e4, e5, aq, e6, ca, cb, e7, cc int32
	var e8, cd, e9, fa int32
	var ce, t, cf, fb, fc, cg, u, ch, fd, fe, s, ff, v, ci, cj, w int64
	var ck, cl, cm, x, cn, co, cp, cq, y, cr, cs, z, ct, cu, cv, A int64
	var cw, cx, cy, cz, cA, cB, B, cC, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp float64
	cD = m.G0
	b = cD - 160
	m.G0 = b
	j = b + 112
	m.StepsLeft = i - 1
	cE = Fn13253(m, l0, 1, l2, j)
	a = m.M
	i = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto n
	}
	c = b - -64
	m.StepsLeft = i - 1
	cG = Fn13253(m, l0, 1, l2+4, c)
	a = m.M
	i = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		goto n
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if cI != 0 {
		goto o
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if cJ == 0 {
		goto r
	}
	ce = *(*int64)(unsafe.Add(a, uint32(j)))
	if 464269060800000 <= uint64(ce) {
		goto s
	}
	cf = base.I64_div_u_s(ce+43200000, int64(86400000))
	ar = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cf), float64(32044.75)), float64(36524.25)))
	cL = base.I32_div_s(ar+48, int32(-4))
	as = base.I32_wrap_i64(cf) + ar + cL + 1498
	at = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(as), float64(-122.1)), float64(365.25)))
	cM = base.I32_div_u_s(at&32767*36525, int32(100))
	au = as - cM
	ab = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(au), float64(30.6001)))
	if ab < 14 {
		goto t
	}
	av = -13
u:
	aw = av + ab
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(ab), float64(30.6001)))
	if 2 < aw {
		goto v
	}
	ax = -4715
w:
	ay = ax + at
	az = 8
x:
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+41)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(j+az))) = ay
o:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if cO == 0 {
		goto y
	}
z:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if cU != 0 {
		goto p
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if cV == 0 {
		goto A
	}
	cg = *(*int64)(unsafe.Add(a, uint32(c)))
	if 464269060800000 <= uint64(cg) {
		goto B
	}
	ch = base.I64_div_u_s(cg+43200000, int64(86400000))
	aC = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ch), float64(32044.75)), float64(36524.25)))
	cX = base.I32_div_s(aC+48, int32(-4))
	aD = base.I32_wrap_i64(ch) + aC + cX + 1498
	aE = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(aD), float64(-122.1)), float64(365.25)))
	cY = base.I32_div_u_s(aE&32767*36525, int32(100))
	aF = aD - cY
	ad = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aF), float64(30.6001)))
	if ad < 14 {
		goto C
	}
	aG = -13
D:
	aH = aG + ad
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(ad), float64(30.6001)))
	if 2 < aH {
		goto E
	}
	aI = -4715
F:
	aJ = aI + aE
	aK = 8
G:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = aJ
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if c0 == 0 {
		goto H
	}
I:
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if ff <= s {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bn != ak {
		goto K
	}
L:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	S = ej - bx
	if S < 0 {
		goto M
	}
	T = S
N:
	if T != 0 {
		goto O
	}
P:
	bH = S>>31 + (bn - ak)
	cv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if cv < s {
		goto Q
	}
	bV = T
	bW = bH
	cz = cv
R:
	bX = bV
	bY = bW
	bZ = 45
	cA = cz - s
S:
	b0 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+153)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA + 148699540800000
	k = b + 112
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+41)))
	if eW != 0 {
		goto q
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if eX == 0 {
		goto T
	}
	cB = *(*int64)(unsafe.Add(a, uint32(k)))
	if 464269060800000 <= uint64(cB) {
		goto U
	}
	cC = base.I64_div_u_s(cB+43200000, int64(86400000))
	b1 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cC), float64(32044.75)), float64(36524.25)))
	eZ = base.I32_div_s(b1+48, int32(-4))
	b2 = base.I32_wrap_i64(cC) + b1 + eZ + 1498
	b3 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(b2), float64(-122.1)), float64(365.25)))
	e0 = base.I32_div_u_s(b3&32767*36525, int32(100))
	b4 = b2 - e0
	ap = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(b4), float64(30.6001)))
	if ap < 14 {
		goto V
	}
	b5 = -13
W:
	b6 = b5 + ap
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b4 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(ap), float64(30.6001)))
	if 2 < b6 {
		goto X
	}
	b7 = -4715
Y:
	b8 = b7 + b3
	b9 = 8
Z:
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(e1)
	*(*int32)(unsafe.Add(a, uint32(k+b9))) = b8
q:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+42)))
	if e2 == 0 {
		goto aa
	}
ab:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = fi
	fp = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b+24))) = fp
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8 - 1
	cd = b + 40
	m.StepsLeft = i - 1
	Fn12244(m, cd, 8661780, b)
	a = m.M
	i = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	m.StepsLeft = i - 1
	Fn12375(m, l0, cd, 1)
	a = m.M
	i = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
n:
	m.G0 = b + 160
	m.StepsLeft = i
	return
a:
	m.StepsLeft = i
	return
r:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294969296
	ay = 1
	az = 16
	goto x
s:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(j))) = t
	cK = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(cK)
	goto o
t:
	av = -1
	goto u
v:
	ax = -4716
	goto w
y:
	m.StepsLeft = i - 1
	Fn13254(m, j)
	a = m.M
	i = m.StepsLeft
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	cR = cQ & 254
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(cR)
	fb = *(*int64)(unsafe.Add(a, uint32(j)))
	fc = base.I64_rem_s(fb+43200000, int64(86400000))
	ac = base.I32_wrap_i64(fc)
	cS = base.I32_div_s(ac, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cS
	aA = 60000
	aB = base.I32_div_s(ac, aA)
	cT = base.I32_rem_s(base.I32_extend16_s(aB), int32(60))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cT
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_div(base.F64_convert_i32_s(ac-aB*aA), float64(1000))
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294969296
	aJ = 1
	aK = 16
	goto G
B:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	cW = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(cW)
	goto p
C:
	aG = -1
	goto D
E:
	aI = -4716
	goto F
H:
	m.StepsLeft = i - 1
	Fn13254(m, c)
	a = m.M
	i = m.StepsLeft
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	c3 = c2 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(c3)
	fd = *(*int64)(unsafe.Add(a, uint32(c)))
	fe = base.I64_rem_s(fd+43200000, int64(86400000))
	ae = base.I32_wrap_i64(fe)
	c4 = base.I32_div_s(ae, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c4
	aL = 60000
	aM = base.I32_div_s(ae, aL)
	c5 = base.I32_rem_s(base.I32_extend16_s(aM), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c5
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_div(base.F64_convert_i32_s(ae-aM*aL), float64(1000))
	goto I
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != aN {
		goto ac
	}
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	do = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = aX - do
	if F < 0 {
		goto ae
	}
	G = F
af:
	if G != 0 {
		goto ag
	}
ah:
	a7 = F>>31 + (af - aN)
	cm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if s < cm {
		goto ai
	}
	bl = G
	bm = a7
	cq = cm
aj:
	bX = bl
	bY = bm
	bZ = 43
	cA = s - cq
	goto S
ac:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if c7 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if c8 == 0 {
		goto ak
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aO-10000) < 4294952583 {
		goto al
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = db
	D = aO
	E = dc
h:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aP&1 == 0 {
		goto am
	}
al:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	dd = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dd)
an:
	goto ad
b:
	goto an
am:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(de)
	df = base.B2i32(l < 3)
	if l < 3 {
		goto ao
	}
	aQ = l
ap:
	aR = 306001
	dg = base.I32_div_s(aQ*aR+aR, int32(10000))
	aS = D - df
	aT = 100
	dh = base.I32_div_u_s(aS*36525+172251900, aT)
	aU = (aS + 4800) & 65535
	di = base.I32_div_u_s(aU, aT)
	dj = base.I32_div_u_s(aU, int32(400))
	ci = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(E+dg+dh-di+dj+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ci
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if dk == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fj = *(*float64)(unsafe.Add(a, uint32(c)+32))
	cj = base.I64_extend_i32_s(dl*60000+dm*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(fj, float64(1000)), float64(0.5))) + ci)
	*(*int64)(unsafe.Add(a, uint32(c))) = cj
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aV == 0 {
		goto b
	}
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW
	dn = aP&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dn)
	*(*int64)(unsafe.Add(a, uint32(c))) = cj - base.I64_extend_i32_s(aV*60000)
	goto b
ak:
	C = 1
	ag = 2000
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if c9 == 0 {
		l = C
		D = ag
		E = C
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if da != 24 {
		l = C
		D = ag
		E = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	l = C
	D = ag
	E = 2
	goto h
ao:
	aQ = l + 12
	goto ap
ae:
	G = F + 12
	goto af
ag:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	d = b - -64
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if dq != 0 {
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if dr == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aY-10000) < 4294952583 {
		goto ar
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = du
	I = aY
	J = dv
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aZ&1 == 0 {
		goto as
	}
ar:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	dw = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(dw)
at:
	goto ah
c:
	goto at
as:
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dx)
	dy = base.B2i32(n < 3)
	if n < 3 {
		goto au
	}
	a0 = n
av:
	a1 = 306001
	dz = base.I32_div_s(a0*a1+a1, int32(10000))
	a2 = I - dy
	a3 = 100
	dA = base.I32_div_u_s(a2*36525+172251900, a3)
	a4 = (a2 + 4800) & 65535
	dB = base.I32_div_u_s(a4, a3)
	dC = base.I32_div_u_s(a4, int32(400))
	ck = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(J+dz+dA-dB+dC+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ck
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if dD == 0 {
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fk = *(*float64)(unsafe.Add(a, uint32(d)+32))
	cl = base.I64_extend_i32_s(dE*60000+dF*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(fk, float64(1000)), float64(0.5))) + ck)
	*(*int64)(unsafe.Add(a, uint32(d))) = cl
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a5 == 0 {
		goto c
	}
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a6
	dG = aZ&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(dG)
	*(*int64)(unsafe.Add(a, uint32(d))) = cl - base.I64_extend_i32_s(a5*60000)
	goto c
aq:
	H = 1
	ah = 2000
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if ds == 0 {
		n = H
		I = ah
		J = H
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dt != 24 {
		n = H
		I = ah
		J = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	n = H
	I = ah
	J = 2
	goto i
au:
	a0 = n + 12
	goto av
ai:
	K = G
	a8 = a7
aw:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9 - ba
	if a9 <= ba {
		goto ax
	}
ay:
	dI = base.B2i32(K <= 0)
	if K <= 0 {
		goto az
	}
	ai = K - 1
aA:
	bb = a8 - dI
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dJ)
	e = b - -64
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if dK != 0 {
		goto d
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if dL == 0 {
		goto aB
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bc-10000) < 4294952583 {
		goto aC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = dO
	N = bc
	O = dP
j:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if bd&1 == 0 {
		goto aD
	}
aC:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	dQ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(dQ)
aE:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if s < cp {
		K = ai
		a8 = bb
		goto aw
	}
	bl = ai
	bm = bb
	cq = cp
	goto aj
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 12
	dH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH - 1
	goto ay
az:
	ai = 11
	goto aA
d:
	goto aE
aD:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(dR)
	dS = base.B2i32(o < 3)
	if o < 3 {
		goto aF
	}
	be = o
aG:
	bf = 306001
	dT = base.I32_div_s(be*bf+bf, int32(10000))
	bg = N - dS
	bh = 100
	dU = base.I32_div_u_s(bg*36525+172251900, bh)
	bi = (bg + 4800) & 65535
	dV = base.I32_div_u_s(bi, bh)
	dW = base.I32_div_u_s(bi, int32(400))
	cn = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(O+dT+dU-dV+dW+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cn
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if dX == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fl = *(*float64)(unsafe.Add(a, uint32(e)+32))
	co = base.I64_extend_i32_s(dY*60000+dZ*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(fl, float64(1000)), float64(0.5))) + cn)
	*(*int64)(unsafe.Add(a, uint32(e))) = co
	bj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bj == 0 {
		goto d
	}
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+41)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bk
	d0 = bd&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(d0)
	*(*int64)(unsafe.Add(a, uint32(e))) = co - base.I64_extend_i32_s(bj*60000)
	goto d
aB:
	L = 1
	aj = 2000
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if dM == 0 {
		o = L
		N = aj
		O = L
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dN != 24 {
		o = L
		N = aj
		O = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	o = L
	N = aj
	O = 2
	goto j
aF:
	be = o + 12
	goto aG
K:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(d1)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	f = b - -64
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if d2 != 0 {
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if d3 == 0 {
		goto aH
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bo-10000) < 4294952583 {
		goto aI
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = d6
	Q = bo
	R = d7
k:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if bp&1 == 0 {
		goto aJ
	}
aI:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	d8 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(d8)
aK:
	goto L
e:
	goto aK
aJ:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(d9)
	ea = base.B2i32(p < 3)
	if p < 3 {
		goto aL
	}
	bq = p
aM:
	br = 306001
	eb = base.I32_div_s(bq*br+br, int32(10000))
	bs = Q - ea
	bt = 100
	ec = base.I32_div_u_s(bs*36525+172251900, bt)
	bu = (bs + 4800) & 65535
	ed = base.I32_div_u_s(bu, bt)
	ee = base.I32_div_u_s(bu, int32(400))
	cr = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(R+eb+ec-ed+ee+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cr
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if ef == 0 {
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fm = *(*float64)(unsafe.Add(a, uint32(f)+32))
	cs = base.I64_extend_i32_s(eg*60000+eh*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(fm, float64(1000)), float64(0.5))) + cr)
	*(*int64)(unsafe.Add(a, uint32(f))) = cs
	bv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bv == 0 {
		goto e
	}
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bw
	ei = bp&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(ei)
	*(*int64)(unsafe.Add(a, uint32(f))) = cs - base.I64_extend_i32_s(bv*60000)
	goto e
aH:
	P = 1
	al = 2000
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if d4 == 0 {
		p = P
		Q = al
		R = P
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if d5 != 24 {
		p = P
		Q = al
		R = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	p = P
	Q = al
	R = 2
	goto k
aL:
	bq = p + 12
	goto aM
M:
	T = S + 12
	goto N
O:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	g = b - -64
	el = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if el != 0 {
		goto f
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if em == 0 {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(by-10000) < 4294952583 {
		goto aO
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = ep
	V = by
	W = eq
l:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if bz&1 == 0 {
		goto aP
	}
aO:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(g))) = z
	er = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(er)
aQ:
	goto P
f:
	goto aQ
aP:
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(es)
	et = base.B2i32(q < 3)
	if q < 3 {
		goto aR
	}
	bA = q
aS:
	bB = 306001
	eu = base.I32_div_s(bA*bB+bB, int32(10000))
	bC = V - et
	bD = 100
	ev = base.I32_div_u_s(bC*36525+172251900, bD)
	bE = (bC + 4800) & 65535
	ew = base.I32_div_u_s(bE, bD)
	ex = base.I32_div_u_s(bE, int32(400))
	ct = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(W+eu+ev-ew+ex+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ct
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if ey == 0 {
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fn = *(*float64)(unsafe.Add(a, uint32(g)+32))
	cu = base.I64_extend_i32_s(ez*60000+eA*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(fn, float64(1000)), float64(0.5))) + ct)
	*(*int64)(unsafe.Add(a, uint32(g))) = cu
	bF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bF == 0 {
		goto f
	}
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bG
	eB = bz&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(eB)
	*(*int64)(unsafe.Add(a, uint32(g))) = cu - base.I64_extend_i32_s(bF*60000)
	goto f
aN:
	U = 1
	am = 2000
	en = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if en == 0 {
		q = U
		V = am
		W = U
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if eo != 24 {
		q = U
		V = am
		W = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	q = U
	V = am
	W = 2
	goto l
aR:
	bA = q + 12
	goto aS
Q:
	X = T
	bI = bH
aT:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ + 1
	if 12 <= bJ {
		goto aU
	}
aV:
	eD = base.B2i32(X <= 0)
	if X <= 0 {
		goto aW
	}
	an = X - 1
aX:
	bL = bI - eD
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eE)
	h = b - -64
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if eF != 0 {
		goto g
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if eG == 0 {
		goto aY
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bM-10000) < 4294952583 {
		goto aZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = eJ
	Z = bM
	aa = eK
m:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if bN&1 == 0 {
		goto a0
	}
aZ:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	eL = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(eL)
a1:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if cy < s {
		X = an
		bI = bL
		goto aT
	}
	bV = an
	bW = bL
	cz = cy
	goto R
aU:
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	eC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC + bK
	goto aV
aW:
	an = 11
	goto aX
g:
	goto a1
a0:
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(eM)
	eN = base.B2i32(r < 3)
	if r < 3 {
		goto a2
	}
	bO = r
a3:
	bP = 306001
	eO = base.I32_div_s(bO*bP+bP, int32(10000))
	bQ = Z - eN
	bR = 100
	eP = base.I32_div_u_s(bQ*36525+172251900, bR)
	bS = (bQ + 4800) & 65535
	eQ = base.I32_div_u_s(bS, bR)
	eR = base.I32_div_u_s(bS, int32(400))
	cw = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aa+eO+eP-eQ+eR+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cw
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if eS == 0 {
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fo = *(*float64)(unsafe.Add(a, uint32(h)+32))
	cx = base.I64_extend_i32_s(eT*60000+eU*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(fo, float64(1000)), float64(0.5))) + cw)
	*(*int64)(unsafe.Add(a, uint32(h))) = cx
	bT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bT == 0 {
		goto g
	}
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bU
	eV = bN&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(h))) = cx - base.I64_extend_i32_s(bT*60000)
	goto g
aY:
	Y = 1
	ao = 2000
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if eH == 0 {
		r = Y
		Z = ao
		aa = Y
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if eI != 24 {
		r = Y
		Z = ao
		aa = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	r = Y
	Z = ao
	aa = 2
	goto m
a2:
	bO = r + 12
	goto a3
T:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294969296
	b8 = 1
	b9 = 16
	goto Z
U:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	eY = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(eY)
	goto q
V:
	b5 = -1
	goto W
X:
	b7 = -4716
	goto Y
aa:
	m.StepsLeft = i - 1
	Fn13254(m, k)
	a = m.M
	i = m.StepsLeft
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(e3)
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	e5 = e4 & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(e5)
	fg = *(*int64)(unsafe.Add(a, uint32(k)))
	fh = base.I64_rem_s(fg+43200000, int64(86400000))
	aq = base.I32_wrap_i64(fh)
	e6 = base.I32_div_s(aq, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e6
	ca = 60000
	cb = base.I32_div_s(aq, ca)
	e7 = base.I32_rem_s(base.I32_extend16_s(cb), int32(60))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = e7
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_div(base.F64_convert_i32_s(aq-cb*ca), float64(1000))
	goto ab
}
func Fn13415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, N, r, O, P, b, l, Q, R, S, T, s, U, t, u, h int32
	var V, W, X, v, Y, w, x, y, z, A, Z, B, g, aa, C, D int32
	var ab int32
	var n, e, ac, ad, E, i, f, j, ae, af, F, G, ag, ah, H, I int64
	var J, k, K, o, L, p, d int64
	if l2 == 2 {
		goto e
	}
	n = base.I64_extend_i32_s(l1)
	e = -1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(P)))
	if b == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(l != 31153)&base.B2i32(l != 7247) != 0 {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch Q + 5 {
	case 0, 5:
		goto f
	default:
		d = e
	}
a:
	if 0 <= d {
		goto g
	}
h:
	m.StepsLeft = c
	return -1
g:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(d)
	m.StepsLeft = c
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q != 0 {
		goto i
	}
	r = 0
j:
	m.StepsLeft = c - 1
	Fn3109(m, 0, r, 8, 2, 1, 6, 8759602, 0)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = N
	goto j
k:
	m.StepsLeft = c
	return 0
f:
	if 1 < uint32(l2) {
		d = e
		goto a
	}
	if l2 != 0 {
		goto l
	}
	i = 0
m:
	if base.B2i32(n < 0-i)|base.B2i32(i^9223372036854775807 < n) != 0 {
		d = e
		goto a
	}
	f = i + n
	if l == 7247 {
		goto n
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if f < G {
		d = e
		goto a
	}
	p = f - G
c:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
o:
	d = f
	goto a
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		goto p
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+96))
	E = ad
q:
	i = E + ac
	goto m
p:
	E = 0
	goto q
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	K = base.I64_extend_i32_u(C)
	if k < K {
		goto r
	}
	o = K
s:
	D = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = C - D
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + D
	L = o & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J + L
	p = k - L
	goto c
t:
	u = 0
	h = -1
	if b == u {
		g = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != 7247 {
		g = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch W + 5 {
	case 0, 5:
		goto u
	default:
		g = h
	}
b:
	if g == -1 {
		d = e
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	I = f - H
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 7247 {
		p = I
		goto c
	}
	J = H
	k = I
	goto d
n:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 1 {
		goto v
	}
	if f < j {
		goto t
	}
	J = j
	k = f - j
	goto d
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	af = Fn24357(m, T, f-(j+ae), 1)
	a = m.M
	c = m.StepsLeft
	if af == -1 {
		d = e
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s != 0 {
		goto w
	}
x:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	goto o
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != -4 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto x
y:
	m.StepsLeft = c - 1
	Fn24566(m, s)
	a = m.M
	c = m.StepsLeft
	goto z
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	ah = Fn24357(m, X, ag, 0)
	a = m.M
	c = m.StepsLeft
	if ah == -1 {
		g = h
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y == 7247 {
		goto A
	}
	x = u
	y = 88
B:
	*(*int32)(unsafe.Add(a, uint32(y+b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A != 0 {
		goto C
	}
D:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	g = z
	goto b
A:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = -1
	y = 48
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != -4 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto D
E:
	m.StepsLeft = c - 1
	Fn24566(m, A)
	a = m.M
	c = m.StepsLeft
	goto F
r:
	o = k
	goto s
}
func Fn14011(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, S, c, T, r, U, s, V, t, W, u, X, v, Y, w int32
	var Z, x, aa, y, ab, k, ac, h, i, l, q, ad, ae, af, d, ag int32
	var n, z, ah, A, ai, B, aj, C, ak, D, al, E, am, F, an, G int32
	var ao, H, ap, I, J, aq, f, K, ar, as, L, g, o, at, au, av int32
	var j, N, aw, ax, O, ay, az, aA int32
	var P, Q, R int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if p == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if az != 0 {
		goto i
	}
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	e = Fn2376(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
	if e == 0 {
		j = 3
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn2376(m, 1, 148)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	if c == 0 {
		l = 3
		goto f
	}
	m.StepsLeft = b - 1
	r = Fn2385(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	m.StepsLeft = b - 1
	s = Fn2407(m, r, 1024)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 0 {
		i = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	t = Fn2378(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	m.StepsLeft = b - 1
	u = Fn2394(m, t, 4096, 48)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u != 0 {
		i = u
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn2378(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	m.StepsLeft = b - 1
	w = Fn2394(m, v, 4096, 40)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn2378(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	m.StepsLeft = b - 1
	y = Fn2414(m, x, 16, 8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y != 0 {
		i = y
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn2374(m, 16384)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	if k == 0 {
		l = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = P
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8650
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 8561
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k + 16384
	i = h
c:
	l = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+120)) = af | 16
	m.StepsLeft = b - 1
	d = Fn2376(m, 1, 68)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		o = 3
		goto g
	}
	if n == 0 {
		o = 9
		goto g
	}
	m.StepsLeft = b - 1
	z = Fn2385(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	m.StepsLeft = b - 1
	A = Fn2386(m, z, 128)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn2385(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	m.StepsLeft = b - 1
	C = Fn2386(m, B, 128)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C != 0 {
		g = C
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn2378(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	m.StepsLeft = b - 1
	E = Fn2414(m, D, 64, 4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn2378(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	m.StepsLeft = b - 1
	G = Fn2414(m, F, 16, 8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn2378(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	I = 16
	m.StepsLeft = b - 1
	J = Fn2414(m, H, I, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J != 0 {
		g = J
		goto b
	}
	f = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if K != 0 {
		f = K
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ar + 1
l:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 1
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8679
	as = 256
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(as)
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 8680
	g = L
b:
	o = g
g:
	if o != 0 {
		goto m
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	j = 0
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if j != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+120))
	*(*int32)(unsafe.Add(a, uint32(O)+120)) = ay | 16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	ad = Fn13916(m, q)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	j = l
	goto d
m:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	au = Fn13975(m, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	j = o
	goto d
n:
	m.StepsLeft = b - 1
	aw = Fn14002(m, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aw
	m.StepsLeft = b
	return j
i:
	m.StepsLeft = b - 1
	Fn14001(m, p)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Z, o, h, d, i, l, H, p, aa, ab, ac, ad, y, z, I int32
	var J, K, L, k, q, ae, af, ag, ah, N, O, n, P, g, c, e int32
	var j, f, Q, r, R, s, A, S, t, u, B, C, D, ai, aj, v int32
	var E, F, T, U, V, W, X, w, Y, ak, G int32
	x = 0
	Z = m.G0
	o = Z - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	h = l2
	d = l1
	i = l1
	l = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H != 37 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if p != 37 {
		goto j
	}
	y = d - i + 1
	z = h
d:
	I = z
	J = d + 2
	K = y + l
	L = d + 1
k:
	h = I
	d = L + 1
	i = J
	l = K
	goto h
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return G
c:
	if k == -1 {
		G = x
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn2416(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	if q != 0 {
		goto l
	}
	n = 0
m:
	if n == 0 {
		G = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	g = k + P
	c = P
	e = l1
	j = l2
	f = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q != 37 {
		goto o
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if r != 37 {
		goto p
	}
	v = e - f + 1
	if uint32(g-c) < uint32(v) {
		goto a
	}
	if v != 0 {
		goto q
	}
r:
	E = j
	F = c + v
f:
	T = F
	U = E
	V = e + 2
	W = e + 1
s:
	c = T
	e = W + 1
	j = U
	f = V
	goto n
t:
	k = d - i + l
	goto c
u:
	k = -1
	goto c
i:
	if H == 0 {
		goto t
	}
	I = h
	J = i
	K = l
	L = d
	goto k
j:
	if p == 83 {
		ac = *(*int32)(unsafe.Add(a, uint32(h)))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
		y = ad + (d - i)
		z = h + 4
		goto d
	}
	if p == 115 {
		aa = *(*int32)(unsafe.Add(a, uint32(h)))
		m.StepsLeft = b - 1
		ab = Fn24553(m, aa)
		a = m.M
		b = m.StepsLeft
		y = ab + (d - i)
		z = h + 4
		goto d
	}
	if p != 0 {
		goto u
	}
	k = d - i + l + 1
	goto c
e:
	m.StepsLeft = b
	return 0
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ag = Fn2619(m, q, af, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	if ag == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 3
	O = q
w:
	n = O
	goto m
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N - 1
x:
	O = 0
	goto w
a:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	G = n
	goto b
g:
	if w != 0 {
		goto y
	}
z:
	Y = c + w
	if 0 < g-Y {
		goto A
	}
B:
	goto a
C:
	X = e - f
	if uint32(g-c) < uint32(X) {
		goto a
	}
	w = X
	goto g
o:
	if Q == 0 {
		goto C
	}
	T = c
	U = j
	V = f
	W = e
	goto s
p:
	if r != 83 {
		goto D
	}
	u = e - f
	if uint32(g-c) < uint32(u) {
		goto a
	}
	if u != 0 {
		goto E
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = c + u
	if uint32(g-D) < uint32(C) {
		goto a
	}
	if C != 0 {
		goto G
	}
H:
	aj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	E = j + 4
	F = D + aj
	goto f
D:
	if r != 115 {
		goto I
	}
	s = e - f
	if uint32(g-c) < uint32(s) {
		goto a
	}
	if s != 0 {
		goto J
	}
K:
	A = c + s
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	t = Fn24553(m, S)
	a = m.M
	b = m.StepsLeft
	if uint32(g-A) < uint32(t) {
		goto a
	}
	if t != 0 {
		goto L
	}
M:
	E = j + 4
	F = t + A
	goto f
I:
	if r != 0 {
		goto a
	}
	R = e - f + 1
	if uint32(R) <= uint32(g-c) {
		w = R
		goto g
	}
	goto a
J:
	base.MemoryCopy(m, c, f, s)
	goto K
L:
	base.MemoryCopy(m, A, S, t)
	goto M
E:
	base.MemoryCopy(m, c, f, u)
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, D, ai, C)
	goto H
q:
	base.MemoryCopy(m, c, f, v)
	goto r
y:
	base.MemoryCopy(m, c, f, w)
	goto z
A:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ak)
	goto B
}
func Fn14465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, S, n, v, i, T, U, V, W, X, Y, w, Z, x int32
	var aa, d, ab, ac, ad, j, ae, y, o, af, ag, ah, ai, aj, p, k int32
	var ak, q, al, am, an, ao, ap, z, c, aq, r, A, ar, as, B, s int32
	var C, at, au, av, D, aw, ax, ay, az, E, aA, t, F, G, H, I int32
	var f, aB, g, J, K, L, aC, N, O, aD, aE, h, aF, aG, P, aH int32
	var aI, aJ, l, aK, u int32
	_, _ = aC, aD
	Q = m.G0
	e = Q - 4112
	m.G0 = e
	if l0 != 0 {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
m:
	i = 11323640
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if l1 == 1 {
		goto o
	}
	if l3 < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn6095(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn6087(m, k, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if q != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn6094(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	z = 0
r:
	c = z
s:
	if c == 0 {
		goto d
	}
	if l5 != 0 {
		goto t
	}
u:
	if l1 == 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	if e == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	ar = Fn24553(m, r)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(ar+1) {
		goto w
	}
	m.StepsLeft = b - 1
	as = Fn24547(m, e, r)
	a = m.M
	b = m.StepsLeft
	B = as
x:
	s = B
f:
	if s == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if C != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	av = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	D = av + e
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if aw != 47 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	ay = Fn5222(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ay
e:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8785
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8786
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto C
	}
D:
	t = l4 | T
	F = 1
	G = t & F
	H = l4 | (W<<3|X<<4|U<<(uint(F)%32))&254
	if V != 0 {
		goto E
	}
	I = H | 256
F:
	f = G | I
	if c == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aB != 0 {
		goto G
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = f & g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = f & 133921791
	J = int32(uint32(f) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J & g
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = int32(uint32(f)>>7) & g
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = int32(uint32(f)>>4) & g
	K = 8
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = J&6 | int32(uint32(f)>>24)&K
	L = f ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = int32(uint32(L)>>12) & g
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = int32(uint32(L)>>(uint(K)%32)) & g
g:
	if G != 0 {
		goto H
	}
	O = 0
I:
	m.StepsLeft = b - 1
	aD = Fn6162(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if (base.B2i32(aF != 0)|t)&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5452(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l = -1
b:
	m.StepsLeft = b - 1
	Fn6094(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = l
h:
	m.G0 = e + 4112
	m.StepsLeft = b
	return u
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R-12)))
	n = S
	goto k
l:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v != 0 {
		i = v
		goto n
	}
	goto m
d:
	u = 0
	goto h
o:
	m.StepsLeft = b - 1
	Y = Fn24553(m, l2)
	a = m.M
	b = m.StepsLeft
	if Y != l3 {
		goto K
	}
	m.StepsLeft = b - 1
	x = Fn14464(m, l2, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn6095(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		p = 0
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ac != 0 {
		goto L
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	ae = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ae & 8087648
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = j
	y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = y
M:
	m.StepsLeft = b - 1
	o = Fn6084(m, d, x, 0, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if o != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn6094(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 0
i:
	c = p
	goto s
K:
	w = 0
	m.StepsLeft = b - 1
	Fn698(m, 1, 8501023, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		u = w
		goto h
	}
a:
	m.StepsLeft = b
	return 0
L:
	if d == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ad&6889572 | 0
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
P:
	goto M
N:
	m.StepsLeft = b - 1
	ag = Fn6105(m, d, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= ag {
		p = d
		goto i
	}
	m.StepsLeft = b - 1
	Fn6082(m, o)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto O
p:
	m.StepsLeft = b - 1
	am = Fn6105(m, k, q)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= am {
		z = k
		goto r
	}
	m.StepsLeft = b - 1
	Fn6082(m, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
t:
	m.StepsLeft = b - 1
	Fn6078(m, c, l5)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	A = Fn24549(m, r)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		B = A
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 48
	s = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, _consts[46])) = 68
	s = 0
	goto f
y:
	at = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
A:
	ax = 47
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ax)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = 8786
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aA)+84)) = 8785
	goto D
E:
	I = H
	goto F
G:
	m.StepsLeft = b - 1
	Fn5281(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto g
H:
	aC = 57623764
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = N | 2
	O = N
	goto I
J:
	if t&1 != 0 {
		goto Q
	}
R:
	if h == 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aG != 0 {
		l = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if P == 0 {
		l = h
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn5076(m, P)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aH
	l = h
	goto b
Q:
	*(*int32)(unsafe.Add(a, _consts[112])) = O
	goto R
S:
	l = 0
	goto b
}
func Fn14524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, R, f, p, S, d, e, q, n, z, A, B, T, C, D, U int32
	var c, V, E, g, h, W, F, X, Y, G, r, Z, i, j, aa, H int32
	var ab, ac, ad, I, J, K, ae, af, L, s, t, N, ag, ah, o, ai int32
	var aj, ak, al, u, v, O, am, w, an, ao, ap, aq, ar, x, as, k int32
	var l, at, P, au, av, aw, ax, Q int32
	var ay float64
	_ = aq
	y = 0
	R = m.G0
	f = R - 32
	m.G0 = f
	if l1 == y {
		Q = y
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn5035(m, l1, 16, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = p + l1<<4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = d - 16
	if uint32(e) < uint32(p) {
		Q = p
		goto c
	}
	q = 0
	if l0 == q {
		c = q
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		c = q
		goto d
	}
	z = 1
	A = n - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != z {
		goto h
	}
	C = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	D = B + A<<2
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	c = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	switch V - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
	m.StepsLeft = b - 1
	x = Fn5579(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn24553(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn5032(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	P = l + 16
	if k != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(k+P))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	av = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5573(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = e
	goto g
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return Q
a:
	m.StepsLeft = b
	return 0
j:
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto b
	}
l:
	ay = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 5
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto r
	}
	G = 2
s:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = G
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	g = Fn24553(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn5032(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	F = h + 16
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	goto b
h:
	T = *(*int32)(unsafe.Add(a, uint32(B+n<<2-8)))
	C = T
	goto i
t:
	base.MemoryCopy(m, F, E, g)
	goto u
r:
	G = 3
	goto s
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn4561(m, J)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	m.StepsLeft = b - 1
	Fn4567(m, K)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 0
	s = L
	t = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if ag <= s {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(N)+8))
	o = *(*int32)(unsafe.Add(a, uint32(ah+t)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ai == 18 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn14551(m, o, f+16, l3, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	aq = Fn4605(m, ap, f+16)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = s + 1
	t = t + 4
	goto v
p:
	m.StepsLeft = b - 1
	r = Fn5579(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn24553(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5032(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	H = j + 16
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(i+H))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	ac = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
y:
	base.MemoryCopy(m, H, r, i)
	goto z
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 10715036
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn14551(m, aj, f, l3, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	u = al - 16
	v = 0
	if u == v {
		w = v
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O == 0 {
		w = v
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	w = am
f:
	m.StepsLeft = b - 1
	Fn14719(m, w, o, f+16, u)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
n:
	base.MemoryCopy(m, P, x, k)
	goto o
}
func Fn14645(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, e, R, S, T, n, u, U, V, W, i, X, v, w, Y int32
	var x, y, z, A, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj int32
	var ak, B, al, p, j, C, c, am, an, g, k, ao, ap, d, aq, ar int32
	var D, E, q, as, F, at, G, H, I, J, K, au, av, r, L, s int32
	var aw, N, l, O, ax, ay, az, aA, P, aB, aC, t, aD, aE int32
	var f int64
	_, _, _, _, _ = ac, ae, ag, ai, ak
	h = 0
	Q = m.G0
	e = Q - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 44
	m.StepsLeft = b - 1
	S = Fn728(m, R, 8527722, e+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if u == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = X - 5
	if uint32(v) <= 13 {
		goto e
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+32))
	x = base.B2i32(Y == 0)
g:
	if x != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ab != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	U = *(*int32)(unsafe.Add(a, uint32(n)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
e:
	w = 1
	if int32(base.Ui32(int32(16035))>>(uint(v)%32))&w != 0 {
		x = w
		goto g
	}
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if y != 0 {
		goto k
	}
l:
	A = 11323640
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	m.StepsLeft = b - 1
	Fn13622(m, 7, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto m
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	ac = 57625504
	ad = *(*int32)(unsafe.Add(a, _consts[113]))
	o = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = o
	ae = 57625492
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = o
	ag = 57625508
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = o
	ai = 57625512
	aj = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	ak = 57625500
	B = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = 1
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = e + 36
	if j != 0 {
		goto o
	}
p:
	if p == 0 {
		t = 115
		goto c
	}
	C = 0
	m.StepsLeft = b - 1
	c = Fn6096(m, C, C)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		t = 2
		goto c
	}
	m.StepsLeft = b - 1
	Fn6145(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = g
	if base.B2i32(c == g)|base.B2i32(p == g) == g {
		goto q
	}
	N = g
r:
	l = N
s:
	if l != 0 {
		goto t
	}
u:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	P = aA
v:
	m.StepsLeft = b - 1
	Fn6082(m, l)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6094(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = P
c:
	*(*int32)(unsafe.Add(a, _consts[113])) = ad
	*(*int32)(unsafe.Add(a, _consts[114])) = af
	*(*int32)(unsafe.Add(a, _consts[115])) = ah
	*(*int32)(unsafe.Add(a, _consts[116])) = aj
	*(*int32)(unsafe.Add(a, _consts[117])) = B
	if B == 0 {
		goto w
	}
x:
	if t != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	Fn5481(m, i, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto p
q:
	m.StepsLeft = b - 1
	k = Fn5332(m, p, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if k != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = -1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if E != 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if as == -554844497 {
		goto B
	}
C:
	at = *(*int32)(unsafe.Add(a, uint32(q)+88))
	G = 0
	H = at
D:
	I = G
	J = H
	K = 4
E:
	au = *(*int32)(unsafe.Add(a, uint32(c+K)))
	m.StepsLeft = b - 1
	Fn5534(m, I, J, au, 1, c+384)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = 0
	goto s
F:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4294967297
	r = *(*int32)(unsafe.Add(a, uint32(k)+16))
	L = 0
	if base.B2i32(r == L)|base.B2i32(d == L) != 0 {
		goto G
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s + aw
G:
	N = d
	goto r
y:
	ap = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	d = m.T0[ap].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn5315(m, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto z
A:
	I = E
	J = h
	K = 500
	goto E
B:
	F = *(*int32)(unsafe.Add(a, uint32(q)+124))
	if F != 0 {
		G = F
		H = h
		goto D
	}
	goto C
t:
	m.StepsLeft = b - 1
	O = Fn6148(m, c, l, 0, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if j != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn5450(m, O)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
I:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az != 0 {
		P = 0
		goto v
	}
	goto u
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	goto I
w:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	goto x
}
func Fn15216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, X, e, k, y, f, Y, Z, z, c, A, B, l, aa, ab, ac int32
	var C, ad, ae, af, D, n, ag, ah, E, F, o, G, p, H, I, J int32
	var d, g, h, i, q, K, L, N, r, s, t, O, P, Q, R, S int32
	var j, u, v, w, T, U, V, W, ai int32
	x = 0
	X = m.G0
	e = X - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if y == x {
		goto e
	}
	c = y
f:
	if l1 != 0 {
		goto g
	}
h:
	if l2 == 0 {
		goto a
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V != l2 {
		goto j
	}
	W = 0
k:
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
a:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	m.StepsLeft = b
	return ai
e:
	m.StepsLeft = b - 1
	f = Fn14908(m, k, 420, e+12)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 0
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+416)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = f
	c = f
	goto f
b:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto l
	}
	if l1 != A {
		goto c
	}
	goto h
l:
	B = 0
	l = e + 12
	m.StepsLeft = b - 1
	aa = Fn14913(m, k, 32, B, l1, B, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aa
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	ad = Fn14913(m, k, 196, C, l1, C, l)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = ad
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	n = Fn14913(m, k, 16, D, l1, D, l)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = n
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = l0 + 464
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = l0 + 168
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l0 + 132
	if l1 == 1 {
		goto d
	}
	E = 3
	F = l1 + 1
	if uint32(F) <= uint32(E) {
		goto m
	}
	o = F
n:
	G = o - 2
	p = 3
	H = G & p
	I = *(*int32)(unsafe.Add(a, uint32(c)+216))
	J = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(o-p) < uint32(p) {
		goto o
	}
	d = c
	g = n
	h = I
	i = J
	q = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 16
	*(*int32)(unsafe.Add(a, uint32(d+292))) = g + K
	*(*int32)(unsafe.Add(a, uint32(d+220))) = h + 196
	L = 32
	*(*int32)(unsafe.Add(a, uint32(d+152))) = i + L
	*(*int32)(unsafe.Add(a, uint32(d+296))) = g + L
	*(*int32)(unsafe.Add(a, uint32(d+224))) = h + 392
	N = -64
	*(*int32)(unsafe.Add(a, uint32(d+156))) = i - N
	*(*int32)(unsafe.Add(a, uint32(d+300))) = g + 48
	*(*int32)(unsafe.Add(a, uint32(d+228))) = h + 588
	*(*int32)(unsafe.Add(a, uint32(d+160))) = i + 96
	r = g - N
	*(*int32)(unsafe.Add(a, uint32(d+304))) = r
	s = h + 784
	*(*int32)(unsafe.Add(a, uint32(d+232))) = s
	t = i + 128
	*(*int32)(unsafe.Add(a, uint32(d+164))) = t
	O = q + 4
	if G&-4 != O {
		d = d + K
		g = r
		h = s
		i = t
		q = O
		goto p
	}
	if H == 0 {
		goto d
	}
	P = r
	Q = s
	R = t
	S = q + 6
q:
	j = S<<2 + c + 284
	u = P + 16
	v = Q + 196
	w = R + 32
	T = H
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j-72))) = v
	*(*int32)(unsafe.Add(a, uint32(j-140))) = w
	U = T - 1
	if U != 0 {
		j = j + 4
		u = u + 16
		v = v + 196
		w = w + 32
		T = U
		goto r
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		goto i
	}
	goto a
m:
	o = E
	goto n
o:
	P = n
	Q = I
	R = J
	S = 2
	goto q
j:
	W = V
	goto k
}
func Fn15244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, aG, c, H, I, g, J, aH, aI, aJ, K, aK, aL, aM, L, aN int32
	var i, N, O, P, j, Q, R, S, T, U, q, V, W, aO, X, Y int32
	var Z, k, aa, ab, aP, aQ, ac, aR, l, ad, r, ae, n, af, ag, ah int32
	var ai, aj, ak, s, al, am, aS, an, ao, ap, t, aq, aT, u, ar, v int32
	var as, w, at, au, o, p, aU, x, y, av, aV, z, aW, A, B, C int32
	var D, aw, ax, ay, az, aA, E, f, F, h, aB, aC, aD, aX, aE, aY int32
	var aZ, a0, aF, d, e int32
	G = 0
	aG = m.G0
	c = aG - 16
	m.G0 = c
	H = 6
	if l0 == G {
		d = H
		e = c
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(I) <= uint32(l1) {
		d = H
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if J == 0 {
		goto f
	}
	u = 0
	ar = J + l1<<2
	v = *(*int32)(unsafe.Add(b, uint32(ar)))
	if v == u {
		goto g
	}
	as = I - l1
	w = ar + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(w)))
	if at != 0 {
		x = at
		y = v
		goto d
	}
	au = as - 1
	if au != 0 {
		as = au
		w = w + 4
		goto h
	}
	o = v
	p = u
c:
	aU = *(*int32)(unsafe.Add(b, uint32(g)+4))
	A = aU + 1
	B = 0
	C = o
	D = p
i:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(aw) <= uint32(A-B) {
		E = B
		f = C
		F = D
		h = c
		goto j
	}
	ax = aw
	ay = A
	az = C
	aA = D
k:
	E = ay - ax
	f = az
	F = aA
	h = c
j:
	aB = 0
	if base.B2i32(f == aB)|base.B2i32(uint32(E) <= uint32(f)) == aB {
		goto l
	}
	aF = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = aF
	*(*int32)(unsafe.Add(b, uint32(l2))) = aF
	d = F
	e = h
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
d:
	av = 0
	aV = *(*int32)(unsafe.Add(b, uint32(g)+4))
	z = aV + 1
	if uint32(x) <= uint32(z) {
		A = z
		B = x
		C = y
		D = av
		goto i
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ax = aW
	ay = z
	az = y
	aA = av
	goto k
f:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a - 1
	K = Fn14983(m, g, aH+aI+l1*aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if K != 0 {
		d = K
		e = c
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a - 1
	L = Fn14981(m, aL, c+8, aM)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if L != 0 {
		d = L
		e = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i != 0 {
		goto m
	}
n:
	aa = 0
	o = aa
	p = aa
	goto c
b:
	m.StepsLeft = a
	return 0
o:
	ab = l1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l0)))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a - 1
	ac = Fn14981(m, aP, c+12, aQ)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if ac != 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if l == 0 {
		goto e
	}
	ad = l & 3
	r = 0
	if 4 <= uint32(l) {
		goto q
	}
	aj = r
	ak = r
r:
	s = c + 12 + aj
	al = ak
	am = ad
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	an = aS | al<<8
	ao = 1
	ap = am - ao
	if ap != 0 {
		s = s + ao
		al = an
		am = ap
		goto s
	}
	t = an
t:
	if t != 0 {
		x = t
		y = k
		goto d
	}
e:
	aq = ab + 1
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(aq) < uint32(aT) {
		ab = aq
		goto p
	}
	o = k
	p = ac
	goto c
m:
	N = i & 3
	O = 0
	if 4 <= uint32(i) {
		goto u
	}
	T = O
	U = G
v:
	q = c + 8 + T
	V = N
	W = U
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	X = aO | W<<8
	Y = 1
	Z = V - Y
	if Z != 0 {
		q = q + Y
		V = Z
		W = X
		goto w
	}
	k = X
x:
	if k != 0 {
		goto o
	}
	goto n
u:
	P = O
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = P + 4
	if i&252 != j {
		P = j
		goto y
	}
	Q = *(*int32)(unsafe.Add(b, uint32(j+c+4)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	if N == 0 {
		k = S
		goto x
	}
	T = j
	U = S
	goto v
q:
	ae = r
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = ae + 4
	if l&252 != n {
		ae = n
		goto z
	}
	af = 8
	ag = *(*int32)(unsafe.Add(b, uint32(n+c+af)))
	ah = 16711935
	ai = base.I32_rotr(ag&ah, af) | base.I32_rotr(ag, int32(24))&ah
	if ad == 0 {
		t = ai
		goto t
	}
	aj = n
	ak = ai
	goto r
g:
	o = 0
	p = u
	goto c
l:
	aC = E - f
	*(*int32)(unsafe.Add(b, uint32(l3))) = aC
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aD != 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aE = Fn14983(m, g, f+aX-1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aE != 0 {
		d = aE
		e = h
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn14990(m, g, aC, l2)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	d = aZ
	e = h
	goto a
A:
	*(*int32)(unsafe.Add(b, uint32(l2))) = aD + f - 1
	d = F
	e = h
	goto a
}
func Fn15498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, bn, b, K, L, d, N, bo, y, bp, O, g, P, bq, r, z int32
	var k, Q, br, R, bs, S, T, bt, U, bu, bv, V, W, bw, X, h int32
	var e, Y, Z, bx, A, by, aa, i, ab, bz, s, B, l, ac, bA, ad int32
	var bB, ae, af, bC, ag, bD, bE, ah, ai, bF, aj, j, ak, bG, t, al int32
	var bH, C, am, bI, n, an, ao, bJ, bK, bL, bM, bN, f, ap, bO, u int32
	var aq, D, E, F, ar, bP, v, w, G, bQ, as, at, au, bR, av, H int32
	var bS, bT, I, bU, x, bV, aw, bW, bX, bY, bZ, b0, b1, b2, ax, b3 int32
	var b4, b5, b6, b7 int32
	var ay, az, aA, aB, b8, b9, aC, aD, aE, aF, aG, ca, cb, aH, aI, aJ int64
	var aK, aL, cc, cd, aM, aN, aO, aP, aQ, ce, cf, aR, aS, aT, aU, aV int64
	var cg, ch, aW, aX, aY, aZ, a0, ci, cj, a1, a2, a3, a4, a5, ck, cl int64
	var a6, a7, a8, a9, ba, cm, cn, bb, co, cp, cq, cr, bc, cs, bd, ct int64
	var be, bf, cu, bg, o, p, q, bh, bi, bj, cv, bk, cw, bl, cx, bm int64
	var cy, cz, cA, cB, cC int64
	J = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	d = b + 36
	N = b + 32
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[121]))))
	if bo != 0 {
		goto i
	}
j:
	e = b + 28
	Y = b + 24
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[121]))))
	if bx != 0 {
		goto k
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	t = 16
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bG + ((l4-l2)>>(uint(t)%32)*(l1>>(uint(t)%32)) - (l3-l1)>>(uint(t)%32)*(l2>>(uint(t)%32)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	C = al + bH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	n = am + bI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + al
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))))
	if bJ != 0 {
		goto m
	}
n:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))))
	if b0 != 0 {
		goto o
	}
p:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = cC
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = 4
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = an + l6
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = l5 + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = an + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = l3 + ao
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+5)))
	if b3 != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))) = l5
	m.G0 = b + 80
	m.StepsLeft = c
	return
i:
	y = l2 - L
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+236)))
	if O != 0 {
		goto r
	}
	g = y
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	r = 16
	z = l1 - K
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bq + (y>>(uint(r)%32)*(K>>(uint(r)%32)) - z>>(uint(r)%32)*(L>>(uint(r)%32)))
	if O != 0 {
		goto t
	}
	k = z
u:
	if 0 <= k {
		goto v
	}
	S = 0
	T = S - k
	if S <= g {
		goto w
	}
	if 0-g<<1 < T {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	W = 0
	if W-k<<1 < W-g {
		goto y
	}
	aN = base.I64_extend_i32_s(V) * -45874
	aO = 63
	aP = 32768
	aQ = 16
	ce = int64(uint64(aN+aN>>(uint(aO)%64)+aP) >> (uint(aQ) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ce)
	cf = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	aR = cf * 111411
	h = base.I32_wrap_i64(int64(uint64(aR+aR>>(uint(aO)%64)+aP) >> (uint(aQ) % 64)))
a:
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	goto j
r:
	g = 0 - y
	goto s
e:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	h = X
	goto a
t:
	k = 0 - z
	goto u
v:
	if 0 <= g {
		goto z
	}
	if 0-g<<1 < k {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if k<<1 < 0-g {
		goto A
	}
	aD = base.I64_extend_i32_s(R) * -45874
	aE = 63
	aF = 32768
	aG = 16
	ca = int64(uint64(aD+aD>>(uint(aE)%64)+aF) >> (uint(aG) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ca)
	cb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	aH = cb * 19661
	h = base.I32_wrap_i64(int64(uint64(aH+aH>>(uint(aE)%64)+aF) >> (uint(aG) % 64)))
	goto a
z:
	if g<<1 < k {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if !(k<<1 < g) {
		ay = base.I64_extend_i32_s(Q) * 45875
		az = 63
		aA = 32768
		aB = 16
		b8 = int64(uint64(ay+ay>>(uint(az)%64)+aA) >> (uint(aB) % 64))
		*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(b8)
		b9 = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
		aC = b9 * 19661
		h = base.I32_wrap_i64(int64(uint64(aC+aC>>(uint(az)%64)+aA) >> (uint(aB) % 64)))
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	h = br
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0 - R
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	h = bs
	goto a
w:
	if g<<1 < T {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if 0-k<<1 < g {
		goto C
	}
	aI = base.I64_extend_i32_s(U) * 45875
	aJ = 63
	aK = 32768
	aL = 16
	cc = int64(uint64(aI+aI>>(uint(aJ)%64)+aK) >> (uint(aL) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(cc)
	cd = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	aM = cd * 111411
	h = base.I32_wrap_i64(int64(uint64(aM+aM>>(uint(aJ)%64)+aK) >> (uint(aL) % 64)))
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	h = bt << 1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	h = bu
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	h = bv << 1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0 - V
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	h = bw
	goto a
k:
	A = l6 - l4
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(by)+236)))
	if aa != 0 {
		goto D
	}
	i = A
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	s = 16
	B = l5 - l3
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bz + (A>>(uint(s)%32)*(l3>>(uint(s)%32)) - B>>(uint(s)%32)*(l4>>(uint(s)%32)))
	if aa != 0 {
		goto F
	}
	l = B
G:
	if 0 <= l {
		goto H
	}
	ae = 0
	af = ae - l
	if ae <= i {
		goto I
	}
	if 0-i<<1 < af {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	ai = 0
	if ai-l<<1 < ai-i {
		goto K
	}
	a7 = base.I64_extend_i32_s(ah) * -45874
	a8 = 63
	a9 = 32768
	ba = 16
	cm = int64(uint64(a7+a7>>(uint(a8)%64)+a9) >> (uint(ba) % 64))
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(cm)
	cn = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	bb = cn * 111411
	j = base.I32_wrap_i64(int64(uint64(bb+bb>>(uint(a8)%64)+a9) >> (uint(ba) % 64)))
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	goto l
D:
	i = 0 - A
	goto E
f:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	j = aj
	goto b
F:
	l = 0 - B
	goto G
H:
	if 0 <= i {
		goto L
	}
	if 0-i<<1 < l {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if l<<1 < 0-i {
		goto M
	}
	aX = base.I64_extend_i32_s(ad) * -45874
	aY = 63
	aZ = 32768
	a0 = 16
	ci = int64(uint64(aX+aX>>(uint(aY)%64)+aZ) >> (uint(a0) % 64))
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ci)
	cj = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	a1 = cj * 19661
	j = base.I32_wrap_i64(int64(uint64(a1+a1>>(uint(aY)%64)+aZ) >> (uint(a0) % 64)))
	goto b
L:
	if i<<1 < l {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if !(l<<1 < i) {
		aS = base.I64_extend_i32_s(ac) * 45875
		aT = 63
		aU = 32768
		aV = 16
		cg = int64(uint64(aS+aS>>(uint(aT)%64)+aU) >> (uint(aV) % 64))
		*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(cg)
		ch = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
		aW = ch * 19661
		j = base.I32_wrap_i64(int64(uint64(aW+aW>>(uint(aT)%64)+aU) >> (uint(aV) % 64)))
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	j = bA
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0 - ad
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	j = bB
	goto b
I:
	if i<<1 < af {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if 0-l<<1 < i {
		goto O
	}
	a2 = base.I64_extend_i32_s(ag) * 45875
	a3 = 63
	a4 = 32768
	a5 = 16
	ck = int64(uint64(a2+a2>>(uint(a3)%64)+a4) >> (uint(a5) % 64))
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ck)
	cl = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	a6 = cl * 111411
	j = base.I32_wrap_i64(int64(uint64(a6+a6>>(uint(a3)%64)+a4) >> (uint(a5) % 64)))
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	j = bC << 1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	j = bD
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	j = bE << 1
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0 - ah
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	j = bF
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	co = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = co
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bK == 0 {
		goto P
	}
Q:
	cp = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135]))))
	cq = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))))
	f = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ap != 0 {
		goto R
	}
S:
	cr = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	bc = cr * base.I64_extend_i32_s(n)
	I = base.I32_wrap_i64(int64(uint64(bc+bc>>63+32768) >> 16))
g:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	bf = base.I64_extend_i32_s(I)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = int64(*(*int32)(unsafe.Add(a, uint32(x)+72)))
	bg = bf * cu
	o = 63
	p = 32768
	q = 16
	bh = cq * base.I64_extend_i32_s(n)
	bi = cp * base.I64_extend_i32_s(C)
	bj = base.I64_extend32_s(int64(uint64(bh+bh>>(uint(o)%64)+p)>>(uint(q)%64)) + int64(uint64(bi+bi>>(uint(o)%64)+p)>>(uint(q)%64)))
	cv = int64(*(*int32)(unsafe.Add(a, uint32(x)+64)))
	bk = bj * cv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU + base.I32_wrap_i64(int64(uint64(bg+bg>>(uint(o)%64)+p)>>(uint(q)%64))) + base.I32_wrap_i64(int64(uint64(bk+bk>>(uint(o)%64)+p)>>(uint(q)%64)))
	cw = int64(*(*int32)(unsafe.Add(a, uint32(x)+76)))
	bl = cw * bf
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	cx = int64(*(*int32)(unsafe.Add(a, uint32(x)+68)))
	bm = bj * cx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(int64(uint64(bl+bl>>(uint(o)%64)+p)>>(uint(q)%64))) + (bV + base.I32_wrap_i64(int64(uint64(bm+bm>>(uint(o)%64)+p)>>(uint(q)%64))))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = c - 1
	m.T0[bW].(func(*base.Module, int32, int32))(m, aw, b+40)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[139]))) = base.I64_extend_i32_u(C) | base.I64_extend_i32_u(n)<<32
	cy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = cy
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[140]))) = uint8(bY)
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = uint8(bZ)
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[141]))) = cz
	goto n
P:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142])))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	m.StepsLeft = c - 1
	Fn15496(m, l0, bL, bM)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		goto Q
	}
c:
	m.StepsLeft = c
	return
T:
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aq = ap - 1
	if uint32(aq) < uint32(u) {
		goto U
	}
	D = aq
V:
	E = u
	F = u*20 + f + 56
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == E {
		v = D
		goto X
	}
	ar = E + 1
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if bP <= n {
		E = ar
		F = F + 20
		goto W
	}
	v = ar - 1
X:
	if v != 0 {
		goto Y
	}
Z:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if au <= n {
		av = at
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cs = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	bd = cs * base.I64_extend_i32_s(n-au)
	I = bR + base.I32_wrap_i64(int64(uint64(bd+bd>>63+32768)>>16))
	goto g
R:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if bO != 0 {
		goto T
	}
	goto S
U:
	D = u
	goto V
h:
	H = f + av*20
	bS = *(*int32)(unsafe.Add(a, uint32(H)+40))
	ct = int64(*(*int32)(unsafe.Add(a, uint32(H)+44)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+36))
	be = ct * base.I64_extend_i32_s(n-bT)
	I = bS + base.I32_wrap_i64(int64(uint64(be+be>>63+32768)>>16))
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	av = w
	goto h
Y:
	w = v
	G = v*20 + f + 36
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bQ <= n {
		goto aa
	}
	as = w - 1
	if as != 0 {
		w = as
		G = G - 20
		goto ab
	}
	goto Z
o:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	m.StepsLeft = c - 1
	Fn15499(m, l0, l0+8, b+16, b, 0)
	a = m.M
	c = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	goto p
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145])))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[146])))
	m.StepsLeft = c - 1
	Fn15505(m, l0+8, b4, b5, ax, b6, 0)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn15852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, v, s, w, e, x, f, y, z, l, t, A, h, B, C, D int32
	var E, u, K, W, L, N, X, F, i, n, o, j, p, g, O, P int32
	var c, Q, R, d, q, k, S, T, U, G, H, V, I, J int32
	r = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	w = l2
	x = v
	y = r
	l = base.B2i32(base.B2i32(v&3 == r) == r)
	A = v
	B = r
	D = l2
	s = w
	e = x
	f = y
	z = l
	t = A
	h = B
	C = D
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto i
	}
	F = 0
	i = t
	n = F
	o = 2
	j = F
	p = F
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(j+C))))
	O = g - 65
	if uint32(O&255) <= 25 {
		c = O
		goto a
	}
	if uint32((g-97)&255) <= 25 {
		goto k
	}
	if uint32((g-48)&255) <= 9 {
		goto l
	}
	switch g - 43 {
	case 0:
		c = 62
		goto a
	default:
	case 4:
		goto m
	}
	if base.B2i32(3 < uint32(i))|j != 0 {
		goto f
	}
	P = base.B2i32(g == 45)
	w = P + C + j
	x = 0
	y = h + P
	l = 0
	s = w
	e = x
	f = y
	z = l
	goto e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = I
	m.StepsLeft = a
	return J<<1 ^ -1
n:
	I = t
	J = h
	goto b
f:
	goto n
o:
	l = 1
	A = N
	B = E
	D = s + N
	z = l
	t = A
	h = B
	C = D
	goto e
g:
	if k&3 == 0 {
		goto h
	}
	if o == 4 {
		goto p
	}
	V = d
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = V
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = k
	m.StepsLeft = a
	return j + h + 1
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = G
	m.StepsLeft = a
	return (H ^ -1) << 1
i:
	E = f + 1
	if uint32(l3) < uint32(E) {
		G = e
		H = f
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	K = base.I32_extend8_s(u)
	if K < 0 {
		I = e
		J = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(u)>>3))+uint32(_consts[147]))))
	if int32(uint32(W)>>(uint(u&7)%32))&1 != 0 {
		goto r
	}
	if K != 43 {
		I = e
		J = f
		goto b
	}
	L = f + 2
	if uint32(l3) < uint32(L) {
		G = e
		H = f
		goto c
	}
	N = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if X != 45 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 43
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = e
	m.StepsLeft = a
	return L
r:
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = e
	m.StepsLeft = a
	return E
s:
	G = t
	H = h
	goto c
a:
	switch i&3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	Q = 4
	d = i&-4 | n<<8 | int32(uint32(c)>>(uint(Q)%32))
	q = p + 1
	k = c<<(uint(Q)%32)&240 | 2
d:
	if o != q {
		goto w
	}
	if o != 2 {
		goto g
	}
	if d&-1024 != 55296 {
		goto g
	}
	S = 4
x:
	T = 1
	U = j + T
	if uint32(h+U+T) <= uint32(l3) {
		i = k
		n = d
		o = S
		j = U
		p = q
		goto j
	}
	goto s
k:
	c = g - 71
	goto a
l:
	c = g + 4
	goto a
m:
	c = 63
	goto a
v:
	R = 1
	d = i&-4 | n<<8 | c
	q = p + R
	k = R
	goto d
u:
	d = i&-4 | n<<8 | int32(uint32(c)>>2)
	q = p + 1
	k = c<<6&192 | 3
	goto d
t:
	d = n
	q = p
	k = c << 2
	goto d
w:
	S = o
	goto x
h:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if d&-67108864 != -671088640 {
		goto h
	}
	if d&64512 != 56320 {
		goto f
	}
	V = d&65535 + int32(uint32(d)>>6)&57670656 - 56613888
	goto q
}
func Fn16000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, W, f, d, e, q, j, r, s, X, g, t, u, v, w, x int32
	var y, k, z, Y, h, Z, A, aa, ab, ac, B, ad, ae, l, n, C int32
	var o, D, E, F, af, ag, i, G, H, I, J, K, L, N, O, ah int32
	var ai, aj, ak, p, P, Q, R, al, am, S, an, T, U, V, ao, ap int32
	var c int32
	a = l2
	W = m.G0
	f = W - 16
	m.G0 = f
	if uint32(a) <= 127 {
		goto g
	}
	if uint32(a) <= 255 {
		goto h
	}
	if uint32(a-768) < 352 {
		goto i
	}
	if uint32(a+-8192) < 800 {
		goto j
	}
	if uint32(a-9472) < 368 {
		goto k
	}
	if a&-256 == 12288 {
		goto l
	}
	if uint32(a-19968) < 20912 {
		goto m
	}
	if 239 < uint32(a-65280) {
		goto n
	}
	d = -16320
	e = 22315328
b:
	q = e + int32(uint32(a)>>2)&1073741820 + d
	if q != 0 {
		j = q
		goto e
	}
	h = -1
c:
	switch h + 1 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return c
g:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	c = 1
	goto a
o:
	if base.B2i32(a == 165)|base.B2i32(a == 8254)|base.B2i32(62 < uint32(a-65377)) == 0 {
		goto q
	}
	if uint32(a) <= 1119 {
		goto r
	}
	if uint32(a-8448) < 48 {
		goto s
	}
	if uint32(a-19968) < 20912 {
		goto t
	}
	if 95 < uint32(a-65280) {
		goto d
	}
	l = 22347424
	n = -16320
f:
	C = n + (l + int32(uint32(a)>>2)&1073741820)
	if C == 0 {
		goto d
	}
	o = C
u:
	D = int32(1) << (uint(a&15) % 32)
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o)+2)))
	if D&E == 0 {
		goto d
	}
	F = 3
	if uint32(l3) < uint32(F) {
		goto v
	}
	af = 143
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	i = 1
	G = E & (D - i)
	H = int32(uint32(G)>>(uint(i)%32))&5461 + G&21845
	I = int32(uint32(H)>>2)&4915 + H&13107
	J = 1799
	K = int32(uint32(I)>>4)&J + I&J
	L = 8
	N = int32(*(*uint16)(unsafe.Add(b, uint32(ag<<(uint(i)%32)+(K&15+int32(uint32(K)>>(uint(L)%32)))<<(uint(i)%32))+uint32(_consts[149]))))
	O = 128
	ah = N ^ O
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(ah)
	ai = int32(uint32(N)>>(uint(L)%32)) ^ O
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(ai)
	c = F
	goto a
p:
	if uint32(l3) < 2 {
		goto w
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(f)+14)))
	A = 128
	aa = Z ^ A
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(f)+15)))
	ac = ab ^ A
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(ac)
	c = 2
	goto a
e:
	r = int32(1) << (uint(a&15) % 32)
	s = int32(*(*uint16)(unsafe.Add(b, uint32(j)+2)))
	if r&s == 0 {
		goto x
	}
	X = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	g = 1
	t = s & (r - g)
	u = int32(uint32(t)>>(uint(g)%32))&5461 + t&21845
	v = 2
	w = int32(uint32(u)>>(uint(v)%32))&4915 + u&13107
	x = 1799
	y = int32(uint32(w)>>4)&x + w&x
	k = 8
	z = int32(*(*uint16)(unsafe.Add(b, uint32(X<<(uint(g)%32)+(y&15+int32(uint32(y)>>(uint(k)%32)))<<(uint(g)%32))+uint32(_consts[148]))))
	Y = z<<(uint(k)%32) | int32(uint32(z)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(b, uint32(f+14))) = uint16(Y)
	h = v
	goto c
h:
	j = int32(uint32(a)>>2)&1073741820 + 22309568
	goto e
i:
	d = -192
	e = 22309632
	goto b
j:
	d = -2048
	e = 22309728
	goto b
k:
	d = -2368
	e = 22309936
	goto b
l:
	d = -3072
	e = 22310032
	goto b
m:
	d = -4992
	e = 22310096
	goto b
n:
	h = -1
	goto c
x:
	h = -1
	goto c
w:
	c = -2
	goto a
q:
	B = 2
	if !(uint32(l3) < uint32(B)) {
		ad = 142
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(ad)
		ae = a - -64
		*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(ae)
		c = B
		goto a
	}
	c = -2
	goto a
d:
	if a != 8254 {
		goto y
	}
	ak = 126
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(ak)
	c = 1
	goto a
r:
	o = int32(uint32(a)>>2)&1073741820 + 22341888
	goto u
s:
	l = 22342168
	n = -2112
	goto f
t:
	l = 22342192
	n = -4992
	goto f
v:
	c = -2
	goto a
z:
	p = a - 57344
	if 1879 < uint32(p) {
		goto A
	}
	if uint32(a) <= 58283 {
		goto B
	}
	S = 3
	if uint32(l3) < uint32(S) {
		goto C
	}
	an = 143
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(an)
	T = a + 7252
	U = 94
	V = base.I32_div_u_s(T&65535, U)
	ao = V - 11
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(ao)
	ap = T - V*U - 95
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(ap)
	c = S
	goto a
y:
	if a != 165 {
		goto z
	}
	aj = 92
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(aj)
	c = 1
	goto a
A:
	c = -1
	goto a
B:
	P = 2
	if !(uint32(l3) < uint32(P)) {
		Q = 94
		R = base.I32_div_u_s(p&65535, Q)
		al = R - 11
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(al)
		am = p - R*Q - 95
		*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(am)
		c = P
		goto a
	}
	c = -2
	goto a
C:
	c = -2
	goto a
}
func Fn16009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, Z, e, c, o, aa, ab, B, C, h, ac, p, ad, ae, D, af int32
	var f, g, E, q, F, G, ag, i, H, I, J, K, L, N, r, O int32
	var ah, j, P, Q, s, ai, t, aj, ak, u, v, w, R, x, S, T int32
	var al, k, U, V, W, X, Y, y, am, z, A, an, l, n, d int32
	_ = ac
	b = l2
	Z = m.G0
	e = Z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(b) <= 127 {
		goto i
	}
	if b == 165 {
		goto j
	}
	if b != 8254 {
		goto k
	}
	C = 126
l:
	h = 1
	ac = base.B2i32(c == h)
	if c == h {
		goto m
	}
	p = 4
n:
	if uint32(l3) < uint32(p) {
		goto o
	}
	if c == h {
		goto p
	}
	ad = 74
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(ad)
	ae = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(ae)
	D = l1 + 3
q:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(C)
	l = p
	n = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	d = l
a:
	m.G0 = e + 16
	return d
i:
	if c != 0 {
		goto r
	}
	o = 1
s:
	if uint32(l3) < uint32(o) {
		goto t
	}
	if c != 0 {
		goto u
	}
	B = l1
v:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(b)
	l = o
	n = 0
	goto c
r:
	o = 4
	goto s
t:
	d = -2
	goto a
u:
	aa = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aa)
	ab = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(ab)
	B = l1 + 3
	goto v
k:
	if uint32(b-65377) < 63 {
		goto w
	}
x:
	if uint32(b) <= 255 {
		goto y
	}
	if uint32(b-768) < 352 {
		goto z
	}
	if uint32(b+-8192) < 800 {
		goto A
	}
	if uint32(b-9472) < 368 {
		goto B
	}
	if b&-256 == 12288 {
		goto C
	}
	if uint32(b-19968) < 20912 {
		goto D
	}
	if 239 < uint32(b-65280) {
		goto E
	}
	f = -16320
	g = 22315328
b:
	E = g + int32(uint32(b)>>2)&1073741820 + f
	if E != 0 {
		q = E
		goto f
	}
	j = -1
d:
	switch j + 1 {
	case 0:
		goto e
	default:
	case 3:
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	C = 92
	goto l
m:
	p = h
	goto n
o:
	d = -2
	goto a
p:
	D = l1
	goto q
w:
	af = b - -64
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(af)
	goto x
e:
	if uint32(b) <= 1119 {
		goto G
	}
	if uint32(b-8448) < 48 {
		goto H
	}
	if uint32(b-19968) < 20912 {
		goto I
	}
	if 95 < uint32(b-65280) {
		goto J
	}
	v = 22347424
	w = -16320
g:
	R = w + (v + int32(uint32(b)>>2)&1073741820)
	if R != 0 {
		x = R
		goto h
	}
	d = -1
	goto a
F:
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+14)))
	if P < 0 {
		goto e
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	if Q < 0 {
		goto e
	}
	s = 2
	ai = base.B2i32(c == s)
	if c == s {
		goto K
	}
	t = 5
L:
	if uint32(l3) < uint32(t) {
		goto M
	}
	if ai == 0 {
		goto N
	}
	u = l1
O:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(P)
	l = t
	n = 2
	goto c
f:
	F = int32(1) << (uint(b&15) % 32)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if F&G == 0 {
		goto P
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	i = 1
	H = G & (F - i)
	I = int32(uint32(H)>>(uint(i)%32))&5461 + H&21845
	J = 2
	K = int32(uint32(I)>>(uint(J)%32))&4915 + I&13107
	L = 1799
	N = int32(uint32(K)>>4)&L + K&L
	r = 8
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(i)%32)+(N&15+int32(uint32(N)>>(uint(r)%32)))<<(uint(i)%32))+uint32(_consts[148]))))
	ah = O<<(uint(r)%32) | int32(uint32(O)>>(uint(r)%32))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(ah)
	j = J
	goto d
y:
	q = int32(uint32(b)>>2)&1073741820 + 22309568
	goto f
z:
	f = -192
	g = 22309632
	goto b
A:
	f = -2048
	g = 22309728
	goto b
B:
	f = -2368
	g = 22309936
	goto b
C:
	f = -3072
	g = 22310032
	goto b
D:
	f = -4992
	g = 22310096
	goto b
E:
	j = -1
	goto d
P:
	j = -1
	goto d
K:
	t = s
	goto L
M:
	d = -2
	goto a
N:
	aj = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aj)
	ak = 9243
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(ak)
	u = l1 + 3
	goto O
h:
	S = int32(1) << (uint(b&15) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if S&T == 0 {
		goto Q
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	k = 1
	U = T & (S - k)
	V = int32(uint32(U)>>(uint(k)%32))&5461 + U&21845
	W = int32(uint32(V)>>2)&4915 + V&13107
	X = 1799
	Y = int32(uint32(W)>>4)&X + W&X
	y = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(k)%32)+(Y&15+int32(uint32(Y)>>8))<<(uint(k)%32))+uint32(_consts[149]))))
	if y&32896 != 0 {
		d = -1
		goto a
	}
	am = base.B2i32(c == 3)
	if c == 3 {
		goto R
	}
	z = 6
S:
	if uint32(l3) < uint32(z) {
		goto T
	}
	if am == 0 {
		goto U
	}
	A = l1
V:
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(y)
	an = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(an)
	l = z
	n = 3
	goto c
G:
	x = int32(uint32(b)>>2)&1073741820 + 22341888
	goto h
H:
	v = 22342168
	w = -2112
	goto g
I:
	v = 22342192
	w = -4992
	goto g
J:
	d = -1
	goto a
Q:
	d = -1
	goto a
R:
	z = 2
	goto S
T:
	d = -2
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1143481371
	A = l1 + 4
	goto V
}
func Fn16324(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ac, c, A, l, ad, ae, n, o, B, C, D, p, E, F, G int32
	var H, q, r, I, J, K, s, L, N, t, u, O, P, Q, v, R int32
	var S, af, ag, ah, ai, w, aj, ak, f, h, T, al, am, x, an, ao int32
	var ap, aq, ar, as, at, au, av, U, aw, ax, ay, az, i, aA, j, aB int32
	var V, d, aC, aD, W, X, Y, aE, aF, aG, aH, aI, y, aJ, aK, aL int32
	var Z, aa, k, z, aM, ab, aN, e int32
	_ = aq
	g = 0
	ac = m.G0
	c = ac - 1840
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	A = 768
	base.MemoryFill(m, c+784, g, A)
	base.MemoryFill(m, c+16, g, A)
	l = c + 1568
	m.StepsLeft = a - 1
	ad = Fn16111(m, l, 6, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 6 {
		e = g
		goto b
	}
	n = l
	o = 8883373
	B = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if C == D {
		goto h
	}
	F = C - D
i:
	if F != 0 {
		e = g
		goto b
	}
	G = 3
	H = l | G
	q = H
	r = 8819613
	I = G
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if J == K {
		goto k
	}
	N = J - K
l:
	if N != 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	af = Fn16111(m, c+1568, 7, l0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 7 {
		e = g
		goto b
	}
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1570)))
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1568)))
	w = int32(*(*int8)(unsafe.Add(b, uint32(c)+1572)))
	if w < 0 {
		goto o
	}
p:
	f = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	T = c + 1567
	m.StepsLeft = a - 1
	al = Fn16111(m, T, 1, l0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		e = h
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1567)))
	if x == 59 {
		e = h
		goto b
	}
	if x != 44 {
		goto q
	}
	m.StepsLeft = a - 1
	ay = Fn16111(m, c+1568, 9, l0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 9 {
		e = h
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1572)))
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1568)))
	if uint32(ai) < uint32(i+aA) {
		e = h
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1574)))
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1570)))
	if uint32(ah) < uint32(j+aB) {
		e = h
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1576)))
	m.StepsLeft = a - 1
	d = Fn15760(m, i, j)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		e = h
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1576)))
	W = int32(uint32(aD)>>6) & 1
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[150]))) = W
	if base.I32_extend8_s(V) < 0 {
		goto r
	}
	if 0 <= w {
		goto s
	}
t:
	m.StepsLeft = a - 1
	aJ = Fn16320(m, d, l0, i, j, c+784, W, c+12)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto c
	}
u:
	if f != -1 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = aa
	z = aa<<2 + d + 3084
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(b, uint32(z)))
	if aM == 0 {
		goto f
	}
	ab = k - 1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ab
	k = ab
	z = z - 4
	goto x
b:
	m.G0 = c + 1840
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
h:
	p = 1
	E = B - p
	if E != 0 {
		n = n + p
		o = o + p
		B = E
		goto g
	}
	F = 0
	goto i
k:
	s = 1
	L = I - s
	if L != 0 {
		q = q + s
		r = r + s
		I = L
		goto j
	}
	N = 0
	goto l
m:
	t = H
	u = 8819606
	O = 3
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if P == Q {
		goto z
	}
	S = P - Q
A:
	if S != 0 {
		e = g
		goto b
	}
	goto n
z:
	v = 1
	R = O - v
	if R != 0 {
		t = t + v
		u = u + v
		O = R
		goto y
	}
	S = 0
	goto A
o:
	m.StepsLeft = a - 1
	aj = Fn16319(m, l0, int32(2)<<(uint(w&7)%32), c+784)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		e = g
		goto b
	}
	goto p
q:
	if x != 33 {
		goto e
	}
	m.StepsLeft = a - 1
	an = Fn16111(m, T, 1, l0)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		e = h
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1567)))
	if ap == 249 {
		goto B
	}
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn16321(m, l0, c+1584, c+12)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto C
	}
	goto e
B:
	*(*int32)(unsafe.Add(b, uint32(c)+1584)) = 0
	m.StepsLeft = a - 1
	aq = Fn16321(m, l0, c+1584, c+12)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1587)))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1584)))
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	au = Fn16321(m, l0, c+1584, c+12)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto D
	}
	if at&1 != 0 {
		goto E
	}
	U = f
F:
	f = U
	goto e
E:
	U = as
	goto F
c:
	m.StepsLeft = a - 1
	Fn15762(m, d)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = h
	goto b
r:
	X = 1
	Y = c + 16
	m.StepsLeft = a - 1
	aE = Fn16319(m, l0, X<<(uint(V&7+X)%32), Y)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1576)))
	m.StepsLeft = a - 1
	aH = Fn16320(m, d, l0, i, j, Y, int32(uint32(aG)>>6)&1, c+12)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto u
	}
	goto c
s:
	y = 255
	*(*uint8)(unsafe.Add(b, uint32(c)+1297)) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(c)+1041)) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(c)+785)) = uint8(y)
	goto t
v:
	if f == -1 {
		goto G
	}
	if f < -1 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[151])))
	if aL != 0 {
		goto H
	}
	if 255 < uint32(f) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[152])))
	if Z != -1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[152]))) = f
	*(*int32)(unsafe.Add(b, uint32(d+f<<2)+uint32(_consts[153]))) = 127
d:
	goto w
G:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[152]))) = -1
	goto d
H:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[152]))) = f
	goto d
I:
	*(*int32)(unsafe.Add(b, uint32(d+Z<<2)+uint32(_consts[153]))) = 0
	goto J
K:
	if k == 0 {
		goto c
	}
	e = d
	goto b
f:
	goto K
}
func Fn16349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, X, c, Y, Z, aa, g, E, o, f, d, p, ab, ac, ad, ae int32
	var af, ag, F, j, G, q, r, s, k, t, H, u, v, ah, I, J int32
	var K, h, ai, aj, L, ak, al, w, x, y, N, l, z, A, am, an int32
	var ao, O, B, P, Q, n, C, ap, aq, R, S, T, D, ar, U, as int32
	var at, au, av, aw, ax, ay, az, aA, V, aB, aC, W, aD, e int32
	i = 0
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	Y = int32(*(*int16)(unsafe.Add(b, uint32(l2)+20)))
	Z = base.I32_div_s(int32(8), Y)
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if aa != 0 {
		e = 1
		goto b
	}
	g = base.I32_extend16_s(Z)
	E = l0 + 3088
	o = 0
	f = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = o
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if ab <= f {
		e = p
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ac < d {
		e = p
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn16105(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn16105(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	j = F + (f ^ -1)
	if base.B2i32(j < 0)|base.B2i32(F <= j) != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if G != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 3 <= w {
		goto h
	}
	switch w {
	case 0:
		goto f
	case 1:
		e = p
	case 2:
		goto i
	default:
		goto d
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
j:
	e = 1
	goto b
a:
	goto j
i:
	m.StepsLeft = a - 1
	aw = Fn16105(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if aw == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ay = Fn16105(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	V = aA + d
	aB = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aB < V {
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+4))
	W = aC + f
	aD = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if W < aD {
		o = V
		f = W
		goto e
	}
	e = 1
	goto b
f:
	o = 0
	f = f + 1
	goto e
c:
	m.StepsLeft = a
	return 0
g:
	q = G
	r = 0
	s = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q <= r {
		d = s
		goto d
	}
	k = 0
	t = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = k + r
	u = k + s
	v = k + 1
	if base.B2i32(g < v)|base.B2i32(t <= H) != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+4))
	I = -1
	J = int32(*(*int16)(unsafe.Add(b, uint32(l2)+20)))
	K = 8 - v*J
	h = ah & (int32(int64(I<<(uint(J)%32))^int64(I)) << (uint(K) % 32)) >> (uint(K) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	ai = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if base.B2i32(h < 0)|base.B2i32(ai <= u) != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aj <= h {
		goto a
	}
	L = E + h<<2
	ak = *(*int32)(unsafe.Add(b, uint32(L)))
	if ak != 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn15774(m, l0, u, j, h)
	b = m.M
	a = m.StepsLeft
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = v
	t = al
	goto l
m:
	q = t
	r = H
	s = u
	goto k
n:
	*(*int32)(unsafe.Add(b, uint32(L))) = 0
	goto o
h:
	x = 0
	y = x
	N = w
	l = d
	z = x
	A = x
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A < N {
		goto q
	}
	if y&1 == 0 {
		d = l
		goto d
	}
	m.StepsLeft = a - 1
	au = Fn16105(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au != 0 {
		d = l
		goto d
	}
	e = 1
	goto b
q:
	m.StepsLeft = a - 1
	am = Fn16105(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+4))
	O = ao + z
	if O < g {
		goto r
	}
	B = g
s:
	P = 0
	if P < B {
		goto t
	}
	Q = P
u:
	n = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = n + l
	if n == Q {
		goto w
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ap <= C {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = n + 1
	S = int32(*(*int16)(unsafe.Add(b, uint32(l2)+20)))
	T = -1
	D = aq >> (uint(8-R*S) % 32) & int32(int64(T<<(uint(S)%32))^int64(T))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ar <= D {
		goto a
	}
	U = E + D<<2
	as = *(*int32)(unsafe.Add(b, uint32(U)))
	if as != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn15774(m, l0, C, j, D)
	b = m.M
	a = m.StepsLeft
	n = R
	goto v
r:
	B = O
	goto s
t:
	Q = B
	goto u
w:
	at = *(*int32)(unsafe.Add(b, uint32(c)+4))
	y = y + 1
	N = at
	l = C
	z = z - g
	A = g + A
	goto p
x:
	*(*int32)(unsafe.Add(b, uint32(U))) = 0
	goto y
	goto f
}
func Fn16488(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aQ, e, aR, W, aS, w, f, aT, aU, x, aV, X, Y, G, H int32
	var Z, aa, aW, aX, ab, y, ac, z, ad, aY, I, ae, J, aZ, a0, af int32
	var a1, a2, a3, K, a4, ag, ah, a5, a6, i, j, k, l, n, a7, a8 int32
	var h, ai, a9, c, ba, aj, o, bb, p, bc, q, bd, be, L, A, bf int32
	var bg, bh, bi, ak, al, r, am, an, ao, N, s, ap, aq, O, t, ar int32
	var as, P, u, at, bj, v, au, av, aw, B, Q, bk, R, ax, C, ay int32
	var S, T, bl, az, aA, aB, g, D, U, E, F, bm, bn, aC, bo, aD int32
	var bp, aE, bq, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, V, aP int32
	d = 0
	aQ = m.G0
	e = aQ - 16
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR != 3 {
		goto h
	}
	w = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[154]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 8 {
		goto i
	}
	I = f
j:
	ae = 1
	if I != 0 {
		goto k
	}
	i = 18
	j = ae
	k = w
	l = d
	n = 9
a:
	m.StepsLeft = b - 1
	Fn691(m, n, j, l, i, k)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	ai = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	c = *(*int32)(unsafe.Add(a, uint32(a9-40)))
	if base.B2i32(c == ai)|base.B2i32(uint32(h-256) < 4294966785) != 0 {
		V = d
		goto c
	}
	if h == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if ba != 0 {
		goto n
	}
	aj = 10174
o:
	o = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb <= o {
		V = 1
		goto c
	}
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p < bc {
		goto r
	}
	o = o + 1
	goto p
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a8
	goto f
h:
	W = 3
	m.StepsLeft = b - 1
	Fn690(m, W, W)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	K = l0 + 80
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a4 == 4 {
		goto t
	}
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn715(m, K, e+12, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto s
	}
	i = 0
	j = ah
	k = K
	l = d
	n = 9
	goto a
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = 0
	j = ae
	k = w
	l = a3 + 16
	n = 3
	goto a
d:
	J = l0 - -64
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aZ == 4 {
		goto u
	}
	af = 2
	m.StepsLeft = b - 1
	a1 = Fn715(m, J, e+8, af)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto g
	}
	i = 0
	j = af
	k = J
	l = d
	n = 9
	goto a
i:
	if f == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if x == f {
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aV&1 != 0 {
		goto v
	}
	ab = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(y == f)
	if y == f {
		z = ac
		goto e
	}
	if y != 0 {
		ab = y
		goto w
	}
	z = ac
e:
	ad = z
x:
	if ad != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[154]))
	I = aY
	goto j
v:
	X = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if X == 0 {
		goto y
	}
	Y = X + 1
	G = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = Y - 1
	Z = 0
	aa = base.B2i32(H != Z)
	if H == Z {
		z = aa
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+288))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+G)))
	if aX != f {
		Y = H
		G = G + 4
		goto z
	}
	z = aa
	goto e
y:
	ad = 0
	goto x
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	h = ag
	goto f
c:
	if V == 1 {
		goto A
	}
	aP = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	goto l
m:
	V = 1
	goto c
n:
	aj = 10173
	goto o
r:
	m.StepsLeft = b - 1
	q = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, p, o)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if be != 0 {
		goto C
	}
	A = q << 2
	bf = *(*int32)(unsafe.Add(a, uint32(c+6200+A)))
	bg = *(*int32)(unsafe.Add(a, uint32(A+(c+2064))))
	bh = *(*int32)(unsafe.Add(a, uint32(A+(c+1040))))
	bi = *(*int32)(unsafe.Add(a, uint32(A+(c+16))))
	ak = bg
	al = bh
	r = bf
	am = bi
D:
	an = am + h
	ao = 0
	if ao < an {
		goto E
	}
	N = ao
F:
	if 255 <= N {
		goto G
	}
	s = N
H:
	ap = h + al
	aq = 0
	if aq < ap {
		goto I
	}
	O = aq
J:
	if 255 <= O {
		goto K
	}
	t = O
L:
	ar = h + ak
	as = 0
	if as < ar {
		goto M
	}
	P = as
N:
	if 255 <= P {
		goto O
	}
	u = P
P:
	at = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if bj == at {
		goto Q
	}
	S = t<<8 + s<<16 + u + r<<24
R:
	if S == -1 {
		goto S
	}
	aO = S
T:
	m.StepsLeft = b - 1
	Fn15774(m, c, p, o, aO)
	a = m.M
	b = m.StepsLeft
	p = p + 1
	goto q
C:
	L = 255
	ak = q & L
	al = int32(uint32(q)>>8) & L
	r = int32(uint32(q)>>24) & 127
	am = int32(uint32(q)>>16) & L
	goto D
E:
	N = an
	goto F
G:
	s = 255
	goto H
I:
	O = ap
	goto J
K:
	t = 255
	goto L
M:
	P = ar
	goto N
O:
	u = 255
	goto P
Q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = 0
	if au < v {
		goto U
	}
	av = au
V:
	aw = c + 3088
	B = at
	Q = aw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != av {
		goto X
	}
	if v == 256 {
		ay = -1
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 1
	R = v
Z:
	ax = R << 2
	*(*int32)(unsafe.Add(a, uint32(aw+ax))) = 0
	C = c + ax
	*(*int32)(unsafe.Add(a, uint32(C+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(C+16))) = s
	*(*int32)(unsafe.Add(a, uint32(C+2064))) = u
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153]))) = r
	ay = R
Y:
	S = ay
	goto R
U:
	av = v
	goto V
X:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bk != 0 {
		R = B
		goto Z
	}
	B = B + 1
	Q = Q + 4
	goto W
S:
	T = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if bl == T {
		goto aa
	}
	aN = t<<8 + s<<16 + u + r<<24
ab:
	aO = aN
	goto T
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = 0
	if aA < az {
		goto ac
	}
	aB = aA
ad:
	g = c + 6200
	D = -1
	U = 1
	E = T
	F = T
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == aB {
		aN = D
		goto ab
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if bm == 0 {
		goto af
	}
	aK = D
	aL = U
	aM = F
ag:
	g = g + 4
	D = aK
	U = aL
	E = E + 1
	F = aM
	goto ae
ac:
	aB = az
	goto ad
af:
	bn = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bn - t
	bo = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bo - s
	bp = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bp - u
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = bq - r
	aG = aC*aC + aD*aD + aE*aE + aF*aF
	aH = U | base.B2i32(aG < F)
	if aH != 0 {
		goto ah
	}
	aI = F
ai:
	if aH != 0 {
		goto aj
	}
	aJ = D
ak:
	aK = aJ
	aL = 0
	aM = aI
	goto ag
ah:
	aI = aG
	goto ai
aj:
	aJ = E
	goto ak
A:
	aP = 3
	goto B
}
func Fn16686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aT, k, w, l, L, x, N, O, P, Q, R, S, T, U, y int32
	var V, W, n, z, X, Y, Z, o, aa, c, ab, d, aU, A, aV, ac int32
	var aW, ad, aX, ae, aY, af, aZ, ag, a0, ah, ai, aj, ak, B, C, a1 int32
	var p, g, i, a2, a3, a4, a5, a6, a7, a8, a9, al, am, an, ao, D int32
	var ba, q, E, r, ap, F, aq, ar, as, at, au, av, aw, ax, G, ay int32
	var az, s, H, aA, aB, aC, t, aD, e, aE, f, bb, I, bc, aF, bd int32
	var aG, be, aH, bf, aI, bg, aJ, bh, aK, aL, aM, aN, J, K, bi, u int32
	var h, j, bj, bk, bl, bm, bn, bo, bp, bq, aO, aP, aQ, aR, aS int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = aT
		g = 0
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		l = v - 1
		if l == 0 {
			B = l2
			C = w
		} else {
			L = l & 7
			if L == 0 {
				n = l2
				z = w
				X = l
				Y = k
			} else {
				x = l2
				N = w
				O = L
				P = l
				Q = k
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					*(*int32)(unsafe.Add(a, uint32(x))) = N
					R = 1
					S = P - R
					T = 4
					U = x + T
					y = Q + T
					V = *(*int32)(unsafe.Add(a, uint32(y)))
					W = O - R
					if W != 0 {
						x = U
						N = V
						O = W
						P = S
						Q = y
						continue
					}
					break
					break
				}
				n = U
				z = V
				X = S
				Y = y
			}
			if uint32(v-2) < 7 {
				B = n
				C = z
			} else {
				Z = z
				o = 0
				aa = X
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					c = n + o
					*(*int32)(unsafe.Add(a, uint32(c))) = Z
					ab = 4
					d = o + Y
					aU = *(*int32)(unsafe.Add(a, uint32(d+ab)))
					*(*int32)(unsafe.Add(a, uint32(c+ab))) = aU
					A = 8
					aV = *(*int32)(unsafe.Add(a, uint32(d+A)))
					*(*int32)(unsafe.Add(a, uint32(c+A))) = aV
					ac = 12
					aW = *(*int32)(unsafe.Add(a, uint32(d+ac)))
					*(*int32)(unsafe.Add(a, uint32(c+ac))) = aW
					ad = 16
					aX = *(*int32)(unsafe.Add(a, uint32(d+ad)))
					*(*int32)(unsafe.Add(a, uint32(c+ad))) = aX
					ae = 20
					aY = *(*int32)(unsafe.Add(a, uint32(d+ae)))
					*(*int32)(unsafe.Add(a, uint32(c+ae))) = aY
					af = 24
					aZ = *(*int32)(unsafe.Add(a, uint32(d+af)))
					*(*int32)(unsafe.Add(a, uint32(c+af))) = aZ
					ag = 28
					a0 = *(*int32)(unsafe.Add(a, uint32(d+ag)))
					*(*int32)(unsafe.Add(a, uint32(c+ag))) = a0
					ah = 32
					ai = o + ah
					aj = *(*int32)(unsafe.Add(a, uint32(d+ah)))
					ak = aa - A
					if ak != 0 {
						Z = aj
						o = ai
						aa = ak
						continue
					}
					break
					break
				}
				B = n + ai
				C = aj
			}
		}
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		p = k
		g = a1
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a3 = Fn16529(m, p, l2, g, a2)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	a5 = Fn16532(m, p, i, g, a4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	a7 = Fn16529(m, i, i, g, a6)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a9 = Fn16532(m, i, l2, g, a8)
	a = m.M
	b = m.StepsLeft
	al = g << 2
	am = a3 + a5
	*(*int32)(unsafe.Add(a, uint32(p+al))) = am
	an = a9 + a7
	*(*int32)(unsafe.Add(a, uint32(al+i))) = an
	ao = g + base.B2i32(an|am != 0)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		u = ba
		h = 0
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		E = *(*int32)(unsafe.Add(a, uint32(q)))
		r = D - 1
		if r == 0 {
			J = l2
			K = E
		} else {
			ap = r & 7
			if ap == 0 {
				s = l2
				H = E
				aA = r
				aB = q
			} else {
				F = l2
				aq = E
				ar = ap
				as = r
				at = q
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					*(*int32)(unsafe.Add(a, uint32(F))) = aq
					au = 1
					av = as - au
					aw = 4
					ax = F + aw
					G = at + aw
					ay = *(*int32)(unsafe.Add(a, uint32(G)))
					az = ar - au
					if az != 0 {
						F = ax
						aq = ay
						ar = az
						as = av
						at = G
						continue
					}
					break
					break
				}
				s = ax
				H = ay
				aA = av
				aB = G
			}
			if uint32(D-2) < 7 {
				J = s
				K = H
			} else {
				aC = H
				t = 0
				aD = aA
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					e = s + t
					*(*int32)(unsafe.Add(a, uint32(e))) = aC
					aE = 4
					f = t + aB
					bb = *(*int32)(unsafe.Add(a, uint32(f+aE)))
					*(*int32)(unsafe.Add(a, uint32(e+aE))) = bb
					I = 8
					bc = *(*int32)(unsafe.Add(a, uint32(f+I)))
					*(*int32)(unsafe.Add(a, uint32(e+I))) = bc
					aF = 12
					bd = *(*int32)(unsafe.Add(a, uint32(f+aF)))
					*(*int32)(unsafe.Add(a, uint32(e+aF))) = bd
					aG = 16
					be = *(*int32)(unsafe.Add(a, uint32(f+aG)))
					*(*int32)(unsafe.Add(a, uint32(e+aG))) = be
					aH = 20
					bf = *(*int32)(unsafe.Add(a, uint32(f+aH)))
					*(*int32)(unsafe.Add(a, uint32(e+aH))) = bf
					aI = 24
					bg = *(*int32)(unsafe.Add(a, uint32(f+aI)))
					*(*int32)(unsafe.Add(a, uint32(e+aI))) = bg
					aJ = 28
					bh = *(*int32)(unsafe.Add(a, uint32(f+aJ)))
					*(*int32)(unsafe.Add(a, uint32(e+aJ))) = bh
					aK = 32
					aL = t + aK
					aM = *(*int32)(unsafe.Add(a, uint32(f+aK)))
					aN = aD - I
					if aN != 0 {
						aC = aM
						t = aL
						aD = aN
						continue
					}
					break
					break
				}
				J = s + aL
				K = aM
			}
		}
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		u = q
		h = bi
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bk = Fn16529(m, u, l2, h, bj)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	bm = Fn16532(m, u, j, h, bl)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bo = Fn16529(m, j, j, h, bn)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	bq = Fn16532(m, j, l2, h, bp)
	a = m.M
	b = m.StepsLeft
	aO = h << 2
	aP = bk + bm
	*(*int32)(unsafe.Add(a, uint32(u+aO))) = aP
	aQ = bq + bo
	*(*int32)(unsafe.Add(a, uint32(aO+j))) = aQ
	aR = h + base.B2i32(aQ|aP != 0)
	if aR < ao {
		aS = ao
	} else {
		aS = aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	m.StepsLeft = b
	return
}
func Fn16800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, D, ag, E, h, ah, ai, aj, F, G, ak, H, l, al int32
	var am, an, ao, I, j, ap, n, aq, J, K, ar, as, at, o, au, e int32
	var av, aw, ax, d, f, ay, g, p, i, az, q, L, r, N, O, k int32
	var s, aA, aB, aC, t, P, aD, u, Q, aE, aF, aG, aH, v, R, aI int32
	var aJ, w, x, S, T, y, U, z, V, W, X, Y, Z, aa, ab, ac int32
	var aK, aL, aM, A, B, C, ad, aN int32
	_, _ = aE, aI
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 2 {
		goto k
	}
	E = 1
	h = l0 + 48
	m.StepsLeft = b - 1
	ah = Fn16772(m, h, c+24, E)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto l
	}
	n = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto m
	}
	K = 2
	m.StepsLeft = b - 1
	ar = Fn715(m, n, c+28, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = at
o:
	if o <= 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o&1 != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 <= av {
		goto f
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8665426, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	ad = 0
	m.StepsLeft = b - 1
	Fn691(m, C, A, ad, ad, B)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
k:
	D = 2
	m.StepsLeft = b - 1
	Fn690(m, D, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		A = 0
		B = 0
		C = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	A = 1
	B = h
	C = E
	goto d
l:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if aj != 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F == 10 {
		goto q
	}
	H = h
	l = F
r:
	switch l {
	case 0:
		I = 8620802
		goto h
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	ao = Fn686(m, l)
	a = m.M
	b = m.StepsLeft
	j = ao
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, c+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
q:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	l = ak
	goto r
h:
	j = I
	goto e
t:
	I = 8667596
	goto h
s:
	j = 8681743
	goto e
u:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	j = an + 16
	goto e
m:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	o = J
	goto o
n:
	A = K
	B = n
	C = 9
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	m.StepsLeft = b - 1
	Fn698(m, 2, 8418839, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	Fn16761(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = m.G0
	g = ay - 16
	m.G0 = g
	p = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(f&1 == p)&base.B2i32(i < p) == p {
		goto v
	}
	m.StepsLeft = b - 1
	Fn16521(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto c
x:
	m.StepsLeft = b - 1
	Fn16522(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(f) <= 1 {
		goto y
	}
	if i == 0 {
		goto z
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	L = i >> 31
	r = i ^ L - L
	N = 1
	O = r - N
	k = base.I32_div_u_s(O, f)
	s = k + N
	if base.B2i32(d == q)|base.B2i32(d == e) == q {
		goto A
	}
	t = s << 2
	if 32512 < uint32(t) {
		goto B
	}
	P = g - (t+15)&-16
	m.G0 = P
	v = P
C:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aI = Fn16728(m, v, 0, R, r, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	w = v
	x = R
D:
	if i < 0 {
		goto E
	}
	S = s
F:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	if d != e {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(f) <= uint32(O) {
		goto G
	}
	aa = T
	ab = x
H:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
i:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ac != 0 {
		goto I
	}
b:
	m.G0 = g + 16
	goto w
y:
	if f == 0 {
		goto x
	}
	if base.B2i32(d == 0)|base.B2i32(d == e) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16524(m, d, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
z:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto b
B:
	m.StepsLeft = b - 1
	aG = Fn16530(m, g+12, t)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	v = aG
	goto C
j:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aE = Fn16728(m, u, 0, Q, r, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = u
	x = Q
	goto D
J:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aD
	goto j
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if k < aA {
		goto J
	}
	m.StepsLeft = b - 1
	aB = Fn16523(m, d, s)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = aB
	goto j
E:
	S = k ^ -1
	goto F
G:
	y = w + 4
	U = T
	z = x
	V = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	W = 4
	X = z + W
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = V - 1
	if Z != 0 {
		y = y + W
		U = Y
		z = X
		V = Z
		goto K
	}
	aa = Y
	ab = X
	goto H
I:
	m.StepsLeft = b - 1
	Fn16531(m, ac)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, v, b, j, g, w, r, k, e, x, h, ag, ah, ai, y, aj int32
	var z, s, ak, A, B, t, al, C, D, E, u, F, G, H, I, J int32
	var K, L, i, N, c, l, O, n, o, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, f, d, p, q, ab, ac, ad int32
	var ae int64
	af = m.G0
	v = 16
	b = af - v
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l1 + v
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = x & 15
	switch h - 1 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto e
	case 8, 9, 10, 11:
		goto f
	case 12, 13, 14:
		goto g
	default:
		F = g
		G = w
		H = r
		I = k
	}
h:
	J = F ^ j
	K = j ^ I
	L = j ^ H
	i = J + (K + L) + (j ^ G)
	N = i + L
	c = 16
	l = -2048144789
	O = (int32(uint32(N)>>(uint(c)%32)) ^ N) * l
	n = 13
	o = -1028477387
	P = (int32(uint32(O)>>(uint(n)%32)) ^ O) * o
	Q = int32(uint32(P)>>(uint(c)%32)) ^ P
	R = (int32(uint32(i)>>(uint(c)%32)) ^ i) * l
	S = (int32(uint32(R)>>(uint(n)%32)) ^ R) * o
	T = i + K
	U = (int32(uint32(T)>>(uint(c)%32)) ^ T) * l
	V = (int32(uint32(U)>>(uint(n)%32)) ^ U) * o
	W = int32(uint32(V)>>(uint(c)%32)) ^ V
	X = i + J
	Y = (int32(uint32(X)>>(uint(c)%32)) ^ X) * l
	Z = (int32(uint32(Y)>>(uint(n)%32)) ^ Y) * o
	aa = int32(uint32(Z)>>(uint(c)%32)) ^ Z
	f = Q + (int32(uint32(S)>>(uint(c)%32)) ^ S) + W + aa
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + Q
	d = 16711935
	p = 8
	q = 24
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotr(f&d, p) | base.I32_rotr(f, q)&d
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotr(ab&d, p) | base.I32_rotr(ab, q)&d
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotr(ac&d, p) | base.I32_rotr(ac, q)&d
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(ad&d, p) | base.I32_rotr(ad, q)&d
	m.G0 = b + c
	return
a:
	F = C
	G = w ^ (u*-888307712|int32(uint32(u*597399067)>>17))*-1425107063
	H = D
	I = E
	goto h
b:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	C = A
	D = r ^ (t*-1752629248|int32(uint32(t*-1425107063)>>16))*951274213
	E = B
	u = al
	goto a
c:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = z
	B = k ^ (s*-1781923840|int32(uint32(s*951274213)>>15))*-1578923117
	t = ak
	goto b
g:
	y = int32(uint32(x) >> (uint(128-h<<3) % 32))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = (int32(uint32(y*-1578923117)>>14)|y*776732672)*597399067 ^ g
	s = aj
	goto c
f:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = g
	s = int32(uint32(ai) >> (uint(96-h<<3) % 32))
	goto c
e:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = g
	B = k
	t = int32(uint32(ah) >> (uint(64-h<<3) % 32))
	goto b
d:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	C = g
	D = r
	E = k
	u = int32(uint32(ag) >> (uint(32-h<<3) % 32))
	goto a
}
func Fn17064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, c, J, K, L, N, l, O, P, w, Q, R, S, T, x int32
	var U, n, o, i, p, V, W, X, y, Y, d, Z, aa, z, ab, ac int32
	var ad, ae, af, A, ag, j, q, r, e, ah, ai, B, s, t, f, C int32
	var u, k, D, aj, g, ak, al, am, E, an, ao, ap, aq, ar, as, at int32
	var F, au, av, G, h, aw, ax, H, ay int32
	_ = ap
	v = 0
	I = m.G0
	c = I - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 68
	m.StepsLeft = b - 1
	K = Fn728(m, J, 9025900, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if N == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(Q) < 64 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8484388, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	S = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	o = x + 16
	p = U
	n = o
	i = p
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[155]))
	if V != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+72))
	X = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	y = Fn17062(m, c+56, n, i, W, c+52, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if y != 0 {
		goto j
	}
	if d == 0 {
		goto b
	}
	A = d + 16
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = A + ag
	q = d + 17
	r = d
	e = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(e) {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ah == 58 {
		goto l
	}
	u = 1
	q = q + u
	r = r + u
	e = e + u
	goto k
h:
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	if l != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	P = Fn24828(m, 57654976)
	a = m.M
	b = m.StepsLeft
	w = P
o:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	goto f
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if O != 0 {
		w = l
		goto o
	}
	goto n
j:
	if d == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn17052(m, y, ac, 8909017)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4618(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aw&64 != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ax - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	o = G
	p = i + n - G
	n = o
	i = p
	goto i
p:
	D = j - k
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	g = Fn4554(m, aj, t, s)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn746(m, l1, t, s, k, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
g:
	goto p
l:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ai)
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = r - B
	t = B + 16
	f = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(f) {
		goto s
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(C != 32)&base.B2i32(C != 9) != 0 {
		k = f
		goto g
	}
	f = f + 1
	goto r
s:
	k = j
	goto g
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ak != 7 {
		goto t
	}
	F = g
u:
	m.StepsLeft = b - 1
	Fn757(m, F, k, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	al = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	ap = Fn4604(m, ao, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	as = Fn4597(m, ar, t, s, c+32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = as
	goto u
}
func Fn17300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, b, af, ag int32
	if l3 < 8 {
		goto b
	}
	if uint32(l3) < 14 {
		goto c
	}
	if uint32(l3) < 32 {
		goto d
	}
	if uint32(l3) < 62 {
		goto e
	}
	if uint32(l3) < 128 {
		goto f
	}
	if uint32(l3) < 252 {
		goto g
	}
	if uint32(l3) < 510 {
		goto h
	}
	if uint32(l3) < 1022 {
		goto i
	}
	if uint32(l3) < 2040 {
		goto j
	}
	if uint32(l3) < 4094 {
		goto k
	}
	if uint32(l3) < 8192 {
		goto l
	}
	if uint32(l3) < 16382 {
		goto m
	}
	if uint32(l3) < 32750 {
		goto n
	}
	if uint32(l3) < 65522 {
		goto o
	}
	if uint32(l3) < 131072 {
		goto p
	}
	if uint32(l3) < 262140 {
		goto q
	}
	if uint32(l3) < 524288 {
		goto r
	}
	if uint32(l3) < 1048574 {
		goto s
	}
	if uint32(l3) < 2097144 {
		goto t
	}
	if uint32(l3) < 4194302 {
		goto u
	}
	if uint32(l3) < 8388594 {
		goto v
	}
	if uint32(l3) < 16777214 {
		goto w
	}
	if uint32(l3) < 33554394 {
		goto x
	}
	if uint32(l3) < 67108860 {
		goto y
	}
	if uint32(l3) < 134217690 {
		goto z
	}
	if uint32(l3) < 268435400 {
		goto A
	}
	if uint32(l3) < 536870910 {
		goto B
	}
	if 1073741789 < uint32(l3) {
		goto C
	}
	b = 27
D:
	m.StepsLeft = a - 1
	af = Fn17299(m, l0, l1, l2, b, l4)
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a
	return af
b:
	m.StepsLeft = a - 1
	c = Fn17299(m, l0, l1, l2, 0, l4)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn17299(m, l0, l1, l2, 1, l4)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	g = Fn17299(m, l0, l1, l2, 2, l4)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a - 1
	i = Fn17299(m, l0, l1, l2, 3, l4)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
f:
	m.StepsLeft = a - 1
	k = Fn17299(m, l0, l1, l2, 4, l4)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
g:
	m.StepsLeft = a - 1
	n = Fn17299(m, l0, l1, l2, 5, l4)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
h:
	m.StepsLeft = a - 1
	p = Fn17299(m, l0, l1, l2, 6, l4)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
i:
	m.StepsLeft = a - 1
	r = Fn17299(m, l0, l1, l2, 7, l4)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
j:
	m.StepsLeft = a - 1
	t = Fn17299(m, l0, l1, l2, 8, l4)
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
k:
	m.StepsLeft = a - 1
	v = Fn17299(m, l0, l1, l2, 9, l4)
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
l:
	m.StepsLeft = a - 1
	x = Fn17299(m, l0, l1, l2, 10, l4)
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
m:
	m.StepsLeft = a - 1
	z = Fn17299(m, l0, l1, l2, 11, l4)
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
n:
	m.StepsLeft = a - 1
	B = Fn17299(m, l0, l1, l2, 12, l4)
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
o:
	m.StepsLeft = a - 1
	D = Fn17299(m, l0, l1, l2, 13, l4)
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
p:
	m.StepsLeft = a - 1
	F = Fn17299(m, l0, l1, l2, 14, l4)
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
q:
	m.StepsLeft = a - 1
	H = Fn17299(m, l0, l1, l2, 15, l4)
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return H
r:
	m.StepsLeft = a - 1
	J = Fn17299(m, l0, l1, l2, 16, l4)
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return J
s:
	m.StepsLeft = a - 1
	L = Fn17299(m, l0, l1, l2, 17, l4)
	a = m.StepsLeft
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	m.StepsLeft = a
	return L
t:
	m.StepsLeft = a - 1
	N = Fn17299(m, l0, l1, l2, 18, l4)
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return N
u:
	m.StepsLeft = a - 1
	P = Fn17299(m, l0, l1, l2, 19, l4)
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return P
v:
	m.StepsLeft = a - 1
	R = Fn17299(m, l0, l1, l2, 20, l4)
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return R
w:
	m.StepsLeft = a - 1
	T = Fn17299(m, l0, l1, l2, 21, l4)
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return T
x:
	m.StepsLeft = a - 1
	V = Fn17299(m, l0, l1, l2, 22, l4)
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return V
y:
	m.StepsLeft = a - 1
	X = Fn17299(m, l0, l1, l2, 23, l4)
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return X
z:
	m.StepsLeft = a - 1
	Z = Fn17299(m, l0, l1, l2, 24, l4)
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return Z
A:
	m.StepsLeft = a - 1
	ab = Fn17299(m, l0, l1, l2, 25, l4)
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return ab
B:
	m.StepsLeft = a - 1
	ad = Fn17299(m, l0, l1, l2, 26, l4)
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a
	return ad
C:
	b = 28
	goto D
}
func Fn18446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, e, K, g, L, N, O, P, Q, R, q, S, r int32
	var s, T, U, V, n, W, X, t, Y, u, v, Z, aa, ab, ac, w int32
	var h, ad, x, i, j, y, k, ae, z, l, af, A, o, B, ag, f int32
	var p, ah, d, ai, aj, ak, al, am, C, an, ao, D, ap, aq, ar, E int32
	var as, at, au, av, aw, ax, F, G, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	_, _, _, _, _, _, _, _, _, _ = T, Z, ab, aj, an, aF, aH, aJ, aL, aP
	H = m.G0
	c = H - 240
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	m.G0 = c + 240
	m.StepsLeft = b
	return
d:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 23198628
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	e = c + 168
	K = m.G0
	g = K - 16
	m.G0 = g
	m.StepsLeft = b - 1
	L = Fn18432(m, l1, J, 0, g+12, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O <= 0 {
		goto f
	}
g:
	m.G0 = g + 16
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V <= 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	w = c + 164
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(h) <= 127 {
		goto j
	}
k:
	x = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	i = l1 + 2
	j = c + 165
	y = 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto n
	}
o:
	z = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto q
	}
r:
	A = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(A)
	o = 2
	B = y - o
	if o < B {
		i = i + 4
		j = j + o
		y = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	f = c + 160
	m.StepsLeft = b - 1
	p = Fn17420(m, 8528884, ag, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn17422(m, p, 8509361, 0, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn17422(m, d, w, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if 0 < al {
		goto b
	}
	if d == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+108))
	C = am
u:
	if C < 3 {
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn17415(m, d, 2, d, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = D
	m.StepsLeft = b - 1
	ap = Fn17418(m, d, D, c+156, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = ap
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	E = Fn17418(m, d, 1, c+28, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	at = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if at <= 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn17175(m, c+92)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
w:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	m.StepsLeft = b - 1
	G = Fn17418(m, d, F, c+236, c+160)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	az = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if az <= 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn17175(m, c+28)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
y:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if aE <= 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	aJ = Fn17192(m, c+28)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn17192(m, c+92)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	if d != 0 {
		goto B
	}
C:
	if p != 0 {
		goto D
	}
c:
	m.StepsLeft = b - 1
	aP = Fn17192(m, c+168)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&1 != 0 {
		goto E
	}
F:
	q = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if r < q {
		goto G
	}
	s = r >> 5
H:
	m.StepsLeft = b - 1
	T = Fn17189(m, e, q, s, L, 0, P)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
E:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(R)
	goto F
G:
	s = S
	goto H
h:
	n = l0 + 580
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if W&1 != 0 {
		goto I
	}
J:
	t = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+584)))
	if u < t {
		goto K
	}
	v = u >> 5
L:
	m.StepsLeft = b - 1
	Z = Fn17189(m, n, t, v, l1, 0, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn17198(m, l0+516, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto i
I:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(X)
	goto J
K:
	v = Y
	goto L
j:
	ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(ad)>>(uint(h)%32))&1 != 0 {
		x = h
		goto l
	}
	goto k
n:
	ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(ae)>>(uint(k)%32))&1 != 0 {
		z = k
		goto p
	}
	goto o
q:
	af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(af)>>(uint(l)%32))&1 != 0 {
		A = l
		goto s
	}
	goto r
t:
	C = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = E
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn17185(m, c+92, 1, c+236, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	Fn17185(m, c+28, 1, c+232, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	goto y
z:
	m.StepsLeft = b - 1
	aF = Fn17198(m, l0+1092, c+28)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn17198(m, l0+644, c+92)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn17403(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn17403(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, q, c, A, r, B, i, C, aj, D, s, t, d, E, j int32
	var F, ak, G, al, k, am, an, H, I, J, ao, K, L, g, u, v int32
	var l, N, O, h, P, Q, n, R, S, ap, aq, T, U, ar, as, V int32
	var w, W, X, x, Y, Z, aa, ab, ac, ad, at, au, ae, af, y, o int32
	var av, ag, z, p, aw, ah, ai, ax int32
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if f < e {
		goto e
	}
	K = e
	L = f
f:
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if g <= 0 {
		goto a
	}
	u = base.I32_extend16_s(K)
	v = base.I32_extend16_s(L)
	l = 0
	if g != 1 {
		goto g
	}
	Y = l
	Z = l
h:
	aa = 2
	ab = Y << (uint(aa) % 32)
	ac = 4
	ad = ab + (l0 + (v-u)<<(uint(aa)%32) + ac)
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+ac+ab)))
	ae = at - (Z + au)
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae & 268435455
	af = ae
i:
	if 0 <= af {
		goto a
	}
	y = 2
	o = v<<(uint(y)%32) + g<<(uint(y)%32) - u<<(uint(y)%32) + l0 + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = av - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag & 268435455
	if ag < 0 {
		o = o + 4
		goto j
	}
a:
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < z {
		goto k
	}
	if z != 0 {
		goto b
	}
c:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ax)
b:
	m.StepsLeft = b
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = e - f
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	A = q + c
	if 128 < A {
		goto l
	}
	if c <= 0 {
		goto d
	}
	if c&3 == 0 {
		goto m
	}
	r = 2
	B = c & 3
	i = l0 + c<<(uint(r)%32)
	C = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i+(e<<(uint(r)%32)-f<<(uint(r)%32))))) = aj
	D = C - 1
	if D != 0 {
		i = i - 4
		C = D
		goto n
	}
	s = c - B
o:
	if uint32(c) < 4 {
		goto d
	}
	t = 2
	d = s<<(uint(t)%32) + l0 - 12
	E = s + 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = d + (e<<(uint(t)%32) - f<<(uint(t)%32))
	F = 12
	ak = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(j+F))) = ak
	G = 8
	al = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*int32)(unsafe.Add(a, uint32(j+G))) = al
	k = 4
	am = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(j+k))) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	H = E - k
	if k < H {
		d = d - 16
		E = H
		goto p
	}
d:
	I = q << 2
	if I != 0 {
		goto q
	}
r:
	J = e - q
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	K = J
	L = ao
	goto f
m:
	s = c
	goto o
q:
	base.MemoryFill(m, l0+4, int32(0), I)
	goto r
g:
	N = 2
	O = 8
	h = v<<(uint(N)%32) - u<<(uint(N)%32) + l0 + O
	P = l
	Q = l
	n = l1 + O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 4
	S = h - R
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	aq = *(*int32)(unsafe.Add(a, uint32(n-R)))
	T = ap - (Q + aq)
	U = 268435455
	*(*int32)(unsafe.Add(a, uint32(S))) = T & U
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	V = 31
	w = ar - (as + int32(uint32(T)>>(uint(V)%32)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w & U
	W = int32(uint32(w) >> (uint(V) % 32))
	X = 8
	x = P + 2
	if g&32766 != x {
		h = h + X
		P = x
		Q = W
		n = n + X
		goto s
	}
	if g&1 == 0 {
		af = w
		goto i
	}
	Y = x
	Z = W
	goto h
k:
	p = z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+p&65535<<2)))
	if aw != 0 {
		goto b
	}
	ah = 1
	ai = p - ah
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ai)
	if ah < base.I32_extend16_s(p) {
		p = ai
		goto t
	}
	goto c
	goto c
}
func Fn19037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, d, L, a3, a4, a5, a6, N, p, a7, a8, O, a9, ba, bb int32
	var bc, P, Q, n, R, S, T, c, U, q, bd, be, bf, bg, V, W int32
	var bh, bi, r, X, j, Y, bj, h, s, Z, bk, o, bl, aa, ab, bm int32
	var t, bn, f, bo, u, ac, bp, ad, ae, af, ag, v, ah, ai, bq, aj int32
	var br, ak, al, am, bs, w, an, ao, bt, ap, bu, aq, ar, as, at, bv int32
	var au, bw, av, aw, ax, bx, x, y, ay, by, z, bz, az, aA, aB, bA int32
	var A, aC, aD, bB, e, aE, bC, bD, B, aF, aG, aH, bE, C, aI, g int32
	var bF, bG, D, aJ, bH, aK, bI, E, F, aL, G, aM, aN, bJ, bK, bL int32
	var bM, bN, H, aO, aP, bO, aQ, aR, I, bP, bQ, bR, bS, aS, bT, aT int32
	var bU, bV, aU, aV, bW, i, bX int32
	var aW, aX, aY, aZ, a0, a1, J, K, bY, k, bZ, b0, b1, b2, b3 int64
	_, _ = bC, bR
	l = 0
	a2 = m.G0
	d = a2 - 80
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32, int32, int32, int32))(m, L, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 <= 0 {
		goto h
	}
i:
	m.G0 = d + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	N = l2 + 96
	p = l0 + 124
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn18707(m, N, l1, l0+124, l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ba == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = bb + bc - 1
l:
	Q = O
	n = P - O
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = 0
	T = m.G0
	c = T + -64
	m.G0 = c
	if n < S {
		g = S
		goto f
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(p)+697)))
	if n < U {
		goto n
	}
	q = U
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto g
	}
	aW = 0
	V = 17
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	r = bh + bi
	X = W + r - 1
	if V <= X {
		goto p
	}
	j = X
q:
	if 0 <= j {
		goto r
	}
	J = aW
s:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bl&1 != 0 {
		goto t
	}
	K = J
u:
	if 1 < uint64(K) {
		goto g
	}
	if base.I32_wrap_i64(K) == 1 {
		goto v
	}
	aa = 28
w:
	ab = *(*int32)(unsafe.Add(a, uint32(aa+p+q<<5)))
	if ab != 0 {
		g = ab
		goto f
	}
g:
	if R != 0 {
		goto x
	}
	B = 5
y:
	aF = 5
	aG = p + q<<(uint(aF)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4+B<<2)))
	if aH|base.B2i32(B == aF) == 0 {
		goto z
	}
	C = aH
A:
	if C != 55400510 {
		goto B
	}
	aI = 0
C:
	g = aI
f:
	m.G0 = c - -64
	if g == 0 {
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1236)))
	if bF != 0 {
		goto D
	}
	bM = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23198628
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bN != 0 {
		goto E
	}
	aQ = l
F:
	aR = l0 + 824
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	bY = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d))) = bY
	I = d + 8
	m.StepsLeft = b - 1
	Fn17231(m, I, d)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19286(m, I, aR, l3)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn17192(m, I)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	bT = 44
	*(*uint8)(unsafe.Add(a, uint32(aS)+20)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	m.StepsLeft = b - 1
	bU = Fn18534(m, l1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(aT)+252)) = bU
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	if aU != 0 {
		goto G
	}
	aV = 0
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aV
c:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bW + (0 - Q)
	i = d + 8
	k = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(i))) = k
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bX)
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+37))
	*(*int64)(unsafe.Add(a, uint32(l2)+125)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = b3
	goto i
j:
	m.StepsLeft = b - 1
	Fn18708(m, N, l1, l3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Q = l
	n = 0
	goto m
k:
	P = 0
	goto l
n:
	q = n
	goto o
p:
	j = V
	goto q
r:
	Y = 2
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	h = j - r
	s = j<<(uint(Y)%32) - r<<(uint(Y)%32)
	aY = aW
	aZ = base.I64_extend_i32_u(j) + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj&1 != 0 {
		goto J
	}
	if 15 < uint32(h) {
		o = 0
		goto e
	}
	o = base.I32_wrap_i64(int64(uint64(aX)>>(uint(base.I64_extend_i32_u(s))%64))) & 15
e:
	a0 = base.I64_extend8_s(base.I64_extend_i32_u(o)) + aY*10
	a1 = aZ - 1
	if 0 < a1 {
		h = h - 1
		s = s - 4
		aY = a0
		aZ = a1
		goto I
	}
	J = a0
	goto s
J:
	Z = 0
	if base.B2i32(h < Z)|base.B2i32(W <= h) != 0 {
		o = Z
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(aX)))))
	o = bk
	goto e
t:
	K = 0 - J
	goto u
v:
	aa = 32
	goto w
x:
	m.StepsLeft = b - 1
	Fn18757(m, c, R, l1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	t = 5
	bn = m.G0
	f = bn - 32
	m.G0 = f
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if u < 0 {
		goto K
	}
	ac = u >> (uint(t) % 32)
L:
	switch ac - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	default:
	}
d:
	e = -1
b:
	m.G0 = f + 32
	if e < 0 {
		goto R
	}
	aE = e
S:
	m.StepsLeft = b - 1
	bC = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	B = aE
	goto y
Q:
	A = 0
	aC = 5
	aD = 55393640
	m.StepsLeft = b - 1
	bB = Fn17206(m, c, A, aC, aD, A, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aD
	if bB == A {
		e = t
		goto b
	}
	goto d
P:
	x = 4
	y = 0
	ay = 55393620
	m.StepsLeft = b - 1
	by = Fn17206(m, c, y, x, ay, y, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ay
	if by == y {
		e = x
		goto b
	}
	z = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if az < z {
		goto T
	}
	aA = az >> 5
U:
	aB = 55393630
	m.StepsLeft = b - 1
	bA = Fn17206(m, c, z, aA, aB, 0, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aB
	if bA != 0 {
		goto d
	}
	e = z
	goto b
O:
	w = 0
	an = 3
	ao = 55393596
	m.StepsLeft = b - 1
	bt = Fn17206(m, c, w, an, ao, w, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ao
	if bt == w {
		goto V
	}
	ap = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aq < ap {
		goto W
	}
	ar = aq >> 5
X:
	as = 55393604
	at = 0
	m.StepsLeft = b - 1
	bv = Fn17206(m, c, ap, ar, as, at, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	if bv == at {
		goto Y
	}
	au = 0
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if av < au {
		goto Z
	}
	aw = av >> 5
aa:
	ax = 55393612
	m.StepsLeft = b - 1
	bx = Fn17206(m, c, au, aw, ax, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	if bx != 0 {
		goto d
	}
	e = 3
	goto b
N:
	v = 0
	ah = 2
	ai = 55393584
	m.StepsLeft = b - 1
	bq = Fn17206(m, c, v, ah, ai, v, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	if bq == v {
		goto ab
	}
	aj = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ak < aj {
		goto ac
	}
	al = ak >> 5
ad:
	am = 55393590
	m.StepsLeft = b - 1
	bs = Fn17206(m, c, aj, al, am, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if bs != 0 {
		goto d
	}
	e = 7
	goto b
M:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u&2 != 0 {
		goto ae
	}
	ad = bp
af:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ae == 49 {
		goto ag
	}
	af = -1
ah:
	if ae == 48 {
		goto ai
	}
	ag = af
aj:
	e = ag
	goto b
K:
	ac = bo
	goto L
ae:
	ad = T + -58
	goto af
ag:
	af = 7
	goto ah
ai:
	ag = 6
	goto aj
ab:
	e = 6
	goto b
ac:
	al = br
	goto ad
V:
	e = 1
	goto b
W:
	ar = bu
	goto X
Y:
	e = 2
	goto b
Z:
	aw = bw
	goto aa
T:
	aA = bz
	goto U
R:
	aE = t
	goto S
z:
	bE = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	C = bE
	goto A
B:
	aI = C
	goto C
D:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bG <= 0 {
		goto c
	}
	D = 0
	aJ = l
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = bH + D
	bI = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	E = g
	F = bI
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if G == 0 {
		goto am
	}
	aM = 2
	if aL == G {
		E = E + aM
		F = F + aM
		goto al
	}
am:
	if G-aL != 0 {
		goto an
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	Fn18796(m, bK, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
an:
	aN = aJ + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aN < bJ {
		D = D + 8
		aJ = aN
		goto ak
	}
	goto c
E:
	H = g + 2
	aO = l
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO + 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if bO != 0 {
		H = H + 2
		aO = aP
		goto ao
	}
	aQ = aP
	goto F
G:
	aV = aU + 4
	goto H
}
func Fn19158(m *base.Module, l0 int32, l1 int32) {
	q := m.StepsLeft
	a := m.M
	var r, l, s, i, ac, ad, H, t, I, J, ae, K, L, x, b, f int32
	var n, c, d, o, N, O, P, y, z, A, Q, R, B, C, D, S int32
	var T, E, F, G, u, v, w, U, V, W, g, h, e, af, X, Y int32
	var Z, ag, ah, j, k, p, ai, aa, ab int32
	r = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = l + 37
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(l)+36)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(H <= r)|base.B2i32(uint32(t) <= uint32(I)) == r {
		goto g
	}
	K = r
	L = 0
h:
	x = L
	b = ad
	f = H
	n = K
	c = I
	d = ac
	o = r
d:
	q--
	if q < 0 {
		q = base.StepsOut(m, q)
	}
	if x == 0 {
		goto i
	}
	if 3 < uint32(f) {
		g = b
		h = f
		e = n
		goto a
	}
	if uint32(i) <= uint32(b) {
		u = b
		v = f
		w = n
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(O)
	P = 1
	y = b + P
	z = O | n<<8
	A = f + P
	if A == 4 {
		goto j
	}
	if uint32(i) <= uint32(y) {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A+s))) = uint8(Q)
	R = 2
	B = b + R
	C = Q | z<<8
	D = f + R
	if D == 4 {
		goto l
	}
	if uint32(i) <= uint32(B) {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(D+s))) = uint8(S)
	T = 3
	E = b + T
	F = S | C<<8
	G = f + T
	if G == 4 {
		goto n
	}
	if uint32(E) < uint32(i) {
		goto o
	}
	u = E
	v = G
	w = F
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = w + 1
	*(*uint8)(unsafe.Add(a, uint32(U)+36)) = uint8(v)
	j = u
	k = c
	p = d
b:
	if base.B2i32(uint32(k) < uint32(t))|base.B2i32(uint32(i) <= uint32(j)) != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ai {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	m.StepsLeft = q
	return
p:
	K = ae - 1
	L = 1
	goto h
g:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(J)
	ae = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = J
	goto p
f:
	x = 0
	b = g
	f = h
	n = e
	c = aa
	d = ab
	o = h + o
	goto d
i:
	if uint32(i) <= uint32(b) {
		j = b
		k = c
		p = d
		goto b
	}
	N = 0
	if uint32(t) <= uint32(c) {
		j = b
		k = c
		p = d
		goto b
	}
	x = 1
	f = N
	n = N
	goto d
a:
	if base.B2i32(e&2095104 == 55296)|base.B2i32(1114111 < uint32(e)) == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ah)+36)) = uint8(h)
	j = g
	k = c
	p = d
	goto b
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(G+s))) = uint8(V)
	W = 4
	g = b + W
	h = W
	e = V | F<<8
	goto a
j:
	g = y
	h = 4
	e = z
	goto a
k:
	u = y
	v = A
	w = z
	goto c
l:
	g = B
	h = 4
	e = C
	goto a
m:
	u = B
	v = D
	w = C
	goto c
n:
	g = E
	h = 4
	e = F
	goto a
q:
	if uint32(e) <= 65535 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	af = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(af)
	X = e&1023 | -9216
	Y = c + 2
	if uint32(Y) < uint32(t) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(Z)+116)) = uint16(X)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+65)) = uint8(ag)
	j = g
	k = Y
	p = d + 4
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	aa = c + 2
	ab = d + 4
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(X)
	aa = c + 4
	ab = d + 8
	goto f
}
func Fn19430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, ax, N, O, P, Q, ay, az, aA, f, aB, aC, aD, c, aE int32
	var e, aF, aG, aH, aI, j, o, R, aJ, p, S, aK, T, u, aL, v int32
	var U, V, aM, W, aN, aO, X, aP, Y, h, g, Z, aQ, q, aa, aR int32
	var ab, w, aS, x, ac, ad, aT, ae, aU, aV, af, aW, ag, aX, r, ah int32
	var aY, ai, y, aZ, z, aj, ak, a0, al, a1, a2, am, a3, an, ao, a4 int32
	var a5, a6, ap, A, aq, B, C, D, s, ar, E, F, as, G, at, H int32
	var I, J, t, au, K, L, d, k, l, av, aw int32
	i = 0
	m.StepsLeft = b - 1
	n = Fn17083(m, l1, 55388564, 55424524, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	if n == 0 {
		l = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if N == 0 {
		l = i
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+352))
	if O == 0 {
		l = i
		goto b
	}
	P = 8
	Q = 0
	m.StepsLeft = b - 1
	ay = Fn18616(m, N+P, O+P, Q)
	a = m.M
	b = m.StepsLeft
	if ay == Q {
		l = i
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+156))
	m.StepsLeft = b - 1
	f = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+156))
	m.StepsLeft = b - 1
	c = m.T0[aD].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	e = 0
	if c == f {
		k = 1
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2836)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2836)))
	if aF != aG {
		d = e
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2837)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2837)))
	if aH != aI {
		d = e
		goto a
	}
	j = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = j + f
	R = int32(*(*uint16)(unsafe.Add(a, uint32(o+8))))
	if R&1 != 0 {
		goto h
	}
	p = c + j
	S = int32(*(*uint16)(unsafe.Add(a, uint32(p+8))))
	if S&1 != 0 {
		d = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o+12)))
	T = base.I32_extend16_s(R)
	if T < 0 {
		goto i
	}
	u = T >> 5
j:
	aL = *(*int32)(unsafe.Add(a, uint32(p+12)))
	v = base.I32_extend16_s(S)
	if v < 0 {
		goto k
	}
	U = v >> 5
l:
	if u != U {
		d = e
		goto a
	}
	V = o + 4
	aM = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if v&2 != 0 {
		goto m
	}
	W = aM
n:
	aN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if aO&2 != 0 {
		goto o
	}
	X = aN
p:
	m.StepsLeft = b - 1
	aP = Fn24540(m, X, W, u<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aP == 0) == 0 {
		d = e
		goto a
	}
q:
	Y = j - -64
	if Y != 1856 {
		j = Y
		goto g
	}
	h = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = h + f
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g+2456))))
	if Z&1 != 0 {
		goto s
	}
	q = c + h
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(q+2456))))
	if aa&1 != 0 {
		d = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+2460)))
	ab = base.I32_extend16_s(Z)
	if ab < 0 {
		goto t
	}
	w = ab >> 5
u:
	aS = *(*int32)(unsafe.Add(a, uint32(q+2460)))
	x = base.I32_extend16_s(aa)
	if x < 0 {
		goto v
	}
	ac = x >> 5
w:
	if w != ac {
		d = e
		goto a
	}
	ad = g + 2452
	aT = *(*int32)(unsafe.Add(a, uint32(q+2468)))
	if x&2 != 0 {
		goto x
	}
	ae = aT
y:
	aU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	if aV&2 != 0 {
		goto z
	}
	af = aU
A:
	m.StepsLeft = b - 1
	aW = Fn24540(m, af, ae, w<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aW == 0) == 0 {
		d = e
		goto a
	}
B:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(g+2648))))
	if ag&1 != 0 {
		goto C
	}
	r = c + h
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(r+2648))))
	if ah&1 != 0 {
		d = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+2652)))
	ai = base.I32_extend16_s(ag)
	if ai < 0 {
		goto D
	}
	y = ai >> 5
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(r+2652)))
	z = base.I32_extend16_s(ah)
	if z < 0 {
		goto F
	}
	aj = z >> 5
G:
	if y != aj {
		d = e
		goto a
	}
	ak = g + 2644
	a0 = *(*int32)(unsafe.Add(a, uint32(r+2660)))
	if z&2 != 0 {
		goto H
	}
	al = a0
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	if a2&2 != 0 {
		goto J
	}
	am = a1
K:
	m.StepsLeft = b - 1
	a3 = Fn24540(m, am, al, y<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(a3 == 0) == 0 {
		d = e
		goto a
	}
L:
	an = h - -64
	if an != 192 {
		h = an
		goto r
	}
	ao = 1928
	a4 = *(*int32)(unsafe.Add(a, uint32(c+ao)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(f+ao)+32))
	m.StepsLeft = b - 1
	a6 = Fn24546(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(a6 == 0) == 0 {
		d = e
		goto a
	}
	ap = 2289
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+ap))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+ap))))
	if base.B2i32(A == 0)|base.B2i32(A != aq) != 0 {
		E = A
		F = aq
		goto e
	}
	av = 2290
	B = f + av
	C = c + av
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if s == 0 {
		E = s
		F = D
		goto e
	}
	ar = 1
	if s == D {
		B = B + ar
		C = C + ar
		goto M
	}
	E = s
	F = D
e:
	if E-F != 0 {
		d = e
		goto a
	}
	as = 2132
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+as))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	if base.B2i32(G == 0)|base.B2i32(G != at) != 0 {
		K = G
		L = at
		goto f
	}
	aw = 2133
	H = f + aw
	I = c + aw
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if t == 0 {
		K = t
		L = J
		goto f
	}
	au = 1
	if t == J {
		H = H + au
		I = I + au
		goto N
	}
	K = t
	L = J
f:
	d = base.B2i32(K-L == 0)
a:
	k = d
c:
	l = k
b:
	m.StepsLeft = b
	return l
d:
	m.StepsLeft = b
	return 0
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+j+8))))
	if aJ&1 != 0 {
		goto q
	}
	k = 0
	goto c
i:
	u = aK
	goto j
k:
	U = aL
	goto l
m:
	W = p + 10
	goto n
o:
	X = o + 10
	goto p
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+2456))))
	if aQ&1 != 0 {
		goto B
	}
	k = 0
	goto c
t:
	w = aR
	goto u
v:
	ac = aS
	goto w
x:
	ae = q + 2458
	goto y
z:
	af = g + 2458
	goto A
C:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+2648))))
	if aX&1 != 0 {
		goto L
	}
	k = 0
	goto c
D:
	y = aY
	goto E
F:
	aj = aZ
	goto G
H:
	al = r + 2650
	goto I
J:
	am = g + 2650
	goto K
}
func Fn19608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aA, h, aB, aC, l, i, f, N, aD, w, O, P, Q, aE, n int32
	var o, R, x, aF, S, y, p, T, U, q, d, c, aG, z, aH, V int32
	var W, A, B, X, Y, aI, aJ, aK, aL, aM, C, Z, aN, j, aa, ab int32
	var aO, ac, e, D, ad, g, ae, aP, r, af, aQ, E, s, ag, ah, F int32
	var ai, aj, ak, t, aR, al, aS, aT, aU, aV, aW, aX, aY, u, am, an int32
	var ao, aZ, G, ap, aq, a0, ar, a1, as, k, H, at, a2, I, J, au int32
	var av, aw, a3, ax, a4, ay, v, K, a5 int32
	var a6, az float64
	_ = aS
	L = 0
	aA = m.G0
	h = aA - 144
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, uint32(l5)))
	if L < aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if l < 0 {
		goto i
	}
	i = l >> 5
j:
	if uint32(i) <= uint32(l1) {
		goto a
	}
	f = l1 + 1
	N = 32767
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l&2 != 0 {
		goto k
	}
	w = aD
l:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w+l1<<1))))
	switch O - 43 {
	case 0:
		goto m
	default:
		n = f
		o = O
		R = N
		x = L
	case 2:
		goto n
	}
o:
	if o == 8734 {
		goto p
	}
	if 9 < uint32((o-48)&65535) {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l&2 != 0 {
		goto q
	}
	S = aF
r:
	y = n<<1 + S
	p = n
	T = o
	U = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = T + U*10 - 48
	if R < q {
		goto a
	}
	if l2 == p {
		goto t
	}
	if uint32(i) <= uint32(p) {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32((ac-48)&65535) < 10 {
		y = y + 2
		p = p + 1
		T = ac
		U = q
		goto s
	}
a:
	e = l2 - l1
	if 127 < e {
		goto b
	}
	D = l0 + 8
	ad = 16
	g = h + ad
	ae = 128
	aP = m.G0
	r = aP - ad
	m.G0 = r
	af = 0
	if base.B2i32(g == af)|0 == af {
		goto u
	}
v:
	m.G0 = r + 16
	m.StepsLeft = b - 1
	aT = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	if aT < e {
		goto b
	}
	m.StepsLeft = b - 1
	a6 = Fn46(m, g, h+12)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aV != e+g {
		goto b
	}
	m.StepsLeft = b - 1
	Fn19616(m, l0, a6, l1, e, l5)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
c:
	m.G0 = h + 144
	m.StepsLeft = b
	return
b:
	aY = m.G0
	u = aY - 16
	m.G0 = u
	if l4 != 0 {
		goto w
	}
x:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65799
	goto c
p:
	if base.B2i32(l3 == 0)|base.B2i32(l2 != n) != 0 {
		goto b
	}
	if x != 0 {
		goto y
	}
	az = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	m.StepsLeft = b - 1
	Fn19616(m, l0, az, l1, l2-l1, l5)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto c
i:
	i = aC
	goto j
f:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	n = l1 + 2
	o = aE
	R = P
	x = Q
	goto o
m:
	if l2 == f {
		goto b
	}
	if uint32(i) <= uint32(f) {
		goto a
	}
	P = N
	Q = 0
	goto f
n:
	if l2 == f {
		goto b
	}
	if uint32(i) <= uint32(f) {
		goto a
	}
	P = 32768
	Q = 1
	goto f
k:
	w = l0 + 14
	goto l
q:
	S = l0 + 14
	goto r
t:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG <= d {
		goto A
	}
	C = d
	Z = c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = C + 1
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = aN + C<<4
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	if x != 0 {
		goto C
	}
	ab = q
D:
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(ab)
	aO = l2 - l1
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = 12
	goto c
A:
	if d <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn17078(m, d<<5)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	if z == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d < W {
		goto E
	}
	A = W
F:
	B = d << 1
	if A < B {
		goto G
	}
	X = B
H:
	Y = X << 4
	if Y != 0 {
		goto I
	}
J:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI != 0 {
		goto K
	}
L:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	C = aM
	Z = aL
	goto B
d:
	m.StepsLeft = b
	return
E:
	A = d
	goto F
G:
	X = A
	goto H
I:
	base.MemoryCopy(m, z, V, Y)
	goto J
K:
	m.StepsLeft = b - 1
	Fn17080(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	goto L
C:
	ab = aa - q
	goto D
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if E < 0 {
		goto M
	}
	s = E >> 5
N:
	if l1 < s {
		goto O
	}
	ag = s
P:
	ah = 0
	if ah <= l1 {
		goto Q
	}
	F = ah
R:
	ai = s - F
	if e < ai {
		goto S
	}
	aj = ai
T:
	ak = 0
	if ak <= e {
		goto U
	}
	t = ak
V:
	if t <= ae {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	m.StepsLeft = b - 1
	aS = Fn17134(m, g, ae, t, r+12)
	a = m.M
	b = m.StepsLeft
	goto v
M:
	s = aQ
	goto N
O:
	ag = l1
	goto P
Q:
	F = ag
	goto R
S:
	aj = e
	goto T
U:
	t = aj
	goto V
W:
	aR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E&2 != 0 {
		goto Y
	}
	al = aR
Z:
	m.StepsLeft = b - 1
	Fn17106(m, F<<1+al, g, t)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	al = l0 + 14
	goto Z
y:
	az = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l1
	am = l0 + 8
	if l1 < 16 {
		k = l1
		goto g
	}
	an = 15
	ao = l1 - an
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if G < 0 {
		goto aa
	}
	ap = G >> 5
ab:
	if uint32(ap) <= uint32(ao) {
		k = an
		goto g
	}
	aq = 14
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G&2 != 0 {
		goto ac
	}
	ar = a0
ad:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1+ar))))
	if a1&64512 == 56320 {
		goto ae
	}
	as = 15
af:
	k = as
g:
	H = l4 + 8
	m.StepsLeft = b - 1
	Fn17213(m, am, l1-k, k, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(H+k<<1))) = uint16(at)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if I < at {
		goto ag
	}
	J = I >> 5
ah:
	au = J - l1
	if au < 16 {
		v = au
		goto h
	}
	av = l1 + 14
	if uint32(J) <= uint32(av) {
		v = 15
		goto h
	}
	aw = 14
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I&2 != 0 {
		goto ai
	}
	ax = a3
aj:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1+ax))))
	if a4&64512 == 55296 {
		goto ak
	}
	ay = 15
al:
	v = ay
h:
	K = l4 + 40
	m.StepsLeft = b - 1
	Fn17213(m, am, l1, v, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(K+v<<1))) = uint16(a5)
	goto x
aa:
	ap = aZ
	goto ab
ac:
	ar = l0 + aq
	goto ad
ae:
	as = aq
	goto af
ag:
	J = a2
	goto ah
ai:
	ax = l0 + aw
	goto aj
ak:
	ay = aw
	goto al
}
func Fn19811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, e, x, y, z, A, B, C, D, E, q, F, c, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, k, V, f int32
	var l, n, o, W, X, i, Y, Z, aa, ab, r, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, s, j, al, am, an, ao, t, ap, aq, ar, as, at int32
	var p, au, g, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG int32
	var u, aH, aI, aJ, aK int32
	_, _ = H, R
	v = m.G0
	d = v - 208
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < w {
		goto c
	}
	e = l3 - l2
	if 0 <= e {
		goto f
	}
g:
	m.StepsLeft = b - 1
	y = Fn17602(m, l4, e, l6)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
h:
	if 0 <= e {
		goto i
	}
j:
	m.StepsLeft = b - 1
	B = Fn17602(m, l5, e, l6)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if D <= 0 {
		goto e
	}
c:
	m.G0 = d + 208
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e <= x {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	q = Fn17525(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn19932(m, q, l6)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn17523(m, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	if J <= 0 {
		goto k
	}
	if c == 0 {
		goto c
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < E {
		goto c
	}
	goto e
i:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if e <= A {
		goto l
	}
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, c, l1, l6)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < O {
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+52))
	m.StepsLeft = b - 1
	k = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == -1 {
		goto o
	}
	if l3 <= k {
		goto p
	}
	l = k
	o = l2
	f = l
	n = o
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 < f {
		goto r
	}
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+52))
	m.StepsLeft = b - 1
	p = m.T0[at].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p == -1 {
		g = f
		goto d
	}
	if p < l3 {
		l = p
		o = f
		f = l
		n = o
		goto q
	}
	g = f
d:
	if l3 <= g {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < av {
		goto b
	}
	m.StepsLeft = b - 1
	Fn19702(m, l1, base.I64_extend_i32_s(g), base.I64_extend_i32_s(l3), d, l6)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ax {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17763(m, l4, g, l6)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = m.G0
	h = az - 16
	m.G0 = h
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aC = Fn17309(m, aB, d, h+15)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if aE == 0 {
		goto t
	}
	u = aC
u:
	m.G0 = h + 16
	m.StepsLeft = b - 1
	Fn17763(m, l5, u, l6)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+64))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	g = l2
	goto d
p:
	g = l2
	goto d
r:
	m.StepsLeft = b - 1
	Fn19702(m, l1, base.I64_extend_i32_s(n), base.I64_extend_i32_s(f), d, l6)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < X {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= i {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Z = Fn17602(m, l4, i+1, l6)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	r = ab
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(ac+r<<2))) = n
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ad + 1
x:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+207)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ag = Fn17309(m, af, d, d+207)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+207)))
	if ai == 0 {
		goto z
	}
	s = ag
A:
	j = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if -1 <= j {
		goto B
	}
C:
	m.StepsLeft = b - 1
	am = Fn17602(m, l5, j+1, l6)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	t = ao
E:
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(ap+t<<2))) = s
	aq = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aq + 1
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ar {
		goto b
	}
	goto s
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if i < Y {
		r = i
		goto y
	}
	goto w
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	s = ak
	goto A
B:
	al = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if j < al {
		t = j
		goto E
	}
	goto C
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	u = aG
	goto u
}
func Fn20067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, av, aw, p, q, ax, ay, az, aA, d, aB, r, aC, k, J int32
	var K, aD, aE, s, L, g, t, N, aF, O, aG, P, u, aH, v, Q int32
	var R, aI, S, aJ, aK, T, aL, U, i, aM, aN, aO, e, aP, w, aQ int32
	var l, V, W, aR, X, Y, Z, x, aS, y, f, aT, z, aa, A, ab int32
	var aU, B, n, C, ac, ad, ae, j, aV, af, D, aW, ag, ah, ai, aj int32
	var aX, E, o, ak, aY, aZ, a0, a1, a2, a3, a4, F, al, h, G, am int32
	var a5, an, a6, ao, H, a7, I, ap, aq, a8, ar, a9, ba, as, bb, at int32
	_, _, _ = aM, aY, a1
	au = m.G0
	c = au - 96
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < av {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(aw) <= 31 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 55434740
	e = c + 32
	aP = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if w == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	l = Fn17119(m, w)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if l <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	W = V | -32
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l + 1
n:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	X = 1
	Y = aR & X
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if Z&X != 0 {
		goto o
	}
	if Y != 0 {
		goto p
	}
	x = 0
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = base.I32_extend16_s(Z)
	if y < x {
		goto q
	}
	f = y >> 5
r:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y&2 != 0 {
		goto s
	}
	z = aT
t:
	aa = 0
	if aa < f {
		goto u
	}
	A = aa
v:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ab&1 != 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = base.I32_extend16_s(ab)
	if B < 0 {
		goto x
	}
	n = B >> 5
y:
	if x < n {
		goto z
	}
	C = n
A:
	ac = n - C
	if f < ac {
		goto B
	}
	ad = ac
C:
	ae = 0
	if ae <= f {
		goto D
	}
	j = ae
E:
	if z == 0 {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = f & (f >> 31) << 1
	D = z + af
	if A < 0 {
		goto G
	}
	ag = A
H:
	if ag != j {
		goto I
	}
	ah = 1
	if j == 0 {
		E = ah
		goto g
	}
	if B&2 != 0 {
		goto J
	}
	ai = aV
K:
	aj = C<<1 + ai
	if aj == D {
		E = ah
		goto g
	}
	m.StepsLeft = b - 1
	aX = Fn17130(m, aj, D, j)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(aX == 0)
g:
	o = E
d:
	ak = base.B2i32(o == 0)
L:
	m.StepsLeft = b - 1
	aY = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	if ak != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if p != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn20042(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
M:
	q = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, p, q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	d = c + 32
	aB = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	r = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if r == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	k = Fn17119(m, r)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if k <= 1023 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	K = J | -32
P:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 1
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aE {
		i = q
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if s == 0 {
		i = q
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = i
	m.StepsLeft = b - 1
	aM = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
N:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aC)
	goto Q
O:
	K = J&31 | k<<5
	goto P
R:
	g = L
	t = s + 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if N&1 != 0 {
		goto U
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if O&1 != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = base.I32_extend16_s(N)
	if P < 0 {
		goto V
	}
	u = P >> 5
W:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = base.I32_extend16_s(O)
	if v < 0 {
		goto X
	}
	Q = v >> 5
Y:
	if u != Q {
		goto e
	}
	R = g + 4
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v&2 != 0 {
		goto Z
	}
	S = aI
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if aK&2 != 0 {
		goto ab
	}
	T = aJ
ac:
	m.StepsLeft = b - 1
	aL = Fn24540(m, T, S, u<<1)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		i = g
		goto c
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U != 0 {
		g = U
		t = t + 4
		goto T
	}
	goto S
U:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&1 == 0 {
		goto e
	}
	i = g
	goto c
V:
	u = aG
	goto W
X:
	Q = aH
	goto Y
Z:
	S = c + 38
	goto aa
ab:
	T = g + 10
	goto ac
k:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aQ)
	goto n
l:
	W = V&31 | l<<5
	goto m
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a4 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if F == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if al != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
p:
	m.StepsLeft = b - 1
	a1 = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	goto h
o:
	ak = base.B2i32(Y == 0)
	goto L
q:
	f = aS
	goto r
s:
	z = c + 38
	goto t
u:
	A = f
	goto v
w:
	o = 0
	goto d
x:
	n = aU
	goto y
z:
	C = x
	goto A
B:
	ad = f
	goto C
D:
	j = ad
	goto E
F:
	o = base.B2i32(j == 0)
	goto d
G:
	m.StepsLeft = b - 1
	aW = Fn17119(m, D+af)
	a = m.M
	b = m.StepsLeft
	ag = aW
	goto H
I:
	o = 0
	goto d
J:
	ai = l1 + 6
	goto K
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = h
	goto a
ad:
	h = al
	G = F + 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if am&1 != 0 {
		goto ag
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if an&1 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = base.I32_extend16_s(am)
	if ao < 0 {
		goto ah
	}
	H = ao >> 5
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = base.I32_extend16_s(an)
	if I < 0 {
		goto aj
	}
	ap = I >> 5
ak:
	if H != ap {
		goto f
	}
	aq = h + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I&2 != 0 {
		goto al
	}
	ar = a8
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if ba&2 != 0 {
		goto an
	}
	as = a9
ao:
	m.StepsLeft = b - 1
	bb = Fn24540(m, as, ar, H<<1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto i
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if at != 0 {
		h = at
		G = G + 4
		goto af
	}
	goto ae
ag:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if a5&1 == 0 {
		goto f
	}
	goto i
ah:
	H = a6
	goto ai
aj:
	ap = a7
	goto ak
al:
	ar = l1 + 6
	goto am
an:
	as = h + 10
	goto ao
}
func Fn20250(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, i, c, N, O, P, Q, R, f, S, T, U, V, W, X, Y int32
	var Z, s, j, k, aa, t, ab, ac, ad, d, ae, af, u, ag, ah, ai int32
	var v, aj, w, x, ak, y, z, al, A, am, an, ao, ap, B, C, aq int32
	var D, E, ar, F, as, at, au, av, G, l, n, g, aw, H, ax, o int32
	var I, p, ay, J, az, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, e int32
	var K, L int64
	var q, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT float64
	_, _, _, _ = ao, au, aF, aH
	r = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	if r < N {
		e = r
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+44))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		e = 1
		goto a
	}
	f = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l2, f, i+-4, i+-12, l5)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < V {
		e = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l1, l2, 0, i+-8, i+-16, l5)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < Z {
		e = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l4 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if s != ab {
		e = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ac != ad {
		e = f
		goto a
	}
g:
	d = i + -40
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = 55441852
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 55441852
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	q = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	m.StepsLeft = b - 1
	u = m.T0[af].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, q, 0, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	m.StepsLeft = b - 1
	v = m.T0[ai].(func(*base.Module, int32, float64, int32, int32) int32)(m, l1, q, 0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if l4 == 0 {
		goto d
	}
	if u == 0 {
		goto e
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(l3, aJ) == 0 {
		goto e
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+68))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	al = *(*int32)(unsafe.Add(a, uint32(y)+68))
	A = 0
	if base.B2i32(x+ak != z+al)|base.B2i32(x == A)|base.B2i32(z == A) != 0 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+56))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, aK, 0, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(l3, aL) != 0 {
		goto i
	}
e:
	if v == 0 {
		goto d
	}
	aM = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(l3, aM) == 0 {
		goto d
	}
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = 0
	if base.B2i32(C+aq != E+ar)|base.B2i32(C == F)|base.B2i32(E == F) != 0 {
		goto d
	}
	aN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+56))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, float64, int32, int32) int32)(m, l1, aN, 0, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(l3, aO) != 0 {
		goto j
	}
d:
	G = 0
	if u != 0 {
		goto k
	}
	l = G
l:
	if v != 0 {
		goto m
	}
	n = G
n:
	if n|l == 0 {
		h = 1
		goto c
	}
	g = 0
	if n&l == g {
		h = g
		goto c
	}
	aR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(aR, aS) != 0 {
		h = g
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	if l4 != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+68))
	if H != aA {
		h = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if aC != aE {
		h = g
		goto c
	}
p:
	aT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	q = aT
	goto h
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if k != 0 {
		goto q
	}
	t = j
r:
	if base.B2i32(s+j != k+aa)|t != 0 {
		e = f
		goto a
	}
	if j|base.B2i32(k == 0) != 0 {
		goto g
	}
	e = f
	goto a
q:
	t = 0
	goto r
s:
	m.StepsLeft = b - 1
	aF = Fn20188(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn20188(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	e = h
	goto a
k:
	aP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	l = base.F64_ge(l3, aP)
	goto l
m:
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	n = base.F64_ge(l3, aQ)
	goto n
c:
	goto s
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(I)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if p != 0 {
		goto t
	}
	J = o
u:
	if base.B2i32(H+o != p+ay)|J != 0 {
		h = g
		goto c
	}
	if base.B2i32(p == 0)|o != 0 {
		goto p
	}
	h = g
	goto c
t:
	J = 0
	goto u
}
func Fn20303(m *base.Module, l0 int32, l1 int32) float64 {
	d := m.StepsLeft
	a := m.M
	var b, as, t, H, at, I, i, u, au, J, j, av, K, v, L, N int32
	var aw, O, w, P, Q, ax, R, x, S, k, ay, T, l, az, U, y int32
	var V, W, X, z, aA, Y, n, aB, Z, A, e, f, g, aa, c, h int32
	var o, p, aC, ab, B, aD, ac, C, ad, aE, ae, q, aF, af, D, ag int32
	var ah, ai, aj, ak, r, aG, aH, E, aI, al, aJ, aK, aL, am, F int32
	var G, s float64
	var an, ao, ap, aq, ar, aM int64
	b = 0
	G = float64(0)
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < as {
		s = G
		goto b
	}
	t = 0
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	H = t + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0+t))))
	if at != 0 {
		t = H
		goto g
	}
	I = (H - 2) >> 1
	switch I - 10 {
	case 0, 6:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	m.StepsLeft = d
	return float64(0)
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	m.StepsLeft = d
	return float64(0)
b:
	m.StepsLeft = d
	return s
h:
	i = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < u {
		c = b
		h = u
		o = i
		p = b
		goto c
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	J = au - 48
	if 10 <= uint32(J&65535) {
		goto i
	}
	j = J
j:
	if j < 0 {
		e = b
		f = i
		g = b
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	K = av - 48
	if 10 <= uint32(K&65535) {
		goto k
	}
	v = K
l:
	if v < 0 {
		goto m
	}
	L = 10
	N = v + j*L
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	O = aw - 48
	if uint32(L) <= uint32(O&65535) {
		goto n
	}
	w = O
o:
	if w < 0 {
		e = N
		f = i
		g = b
		goto a
	}
	P = 10
	Q = w + N*P
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	R = ax - 48
	if uint32(P) <= uint32(R&65535) {
		goto p
	}
	x = R
q:
	if x < 0 {
		e = Q
		f = i
		g = b
		goto a
	}
	S = 10
	k = x + Q*S
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	T = ay - 48
	if uint32(S) <= uint32(T&65535) {
		goto r
	}
	l = T
s:
	if 0 <= l {
		goto t
	}
	V = 0
u:
	W = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	c = k
	h = W
	o = V - 1
	p = b
c:
	if I != 16 {
		goto v
	}
	if 0 < h {
		s = G
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ab = aC - 48
	if 10 <= uint32(ab&65535) {
		goto w
	}
	B = ab
x:
	if B < 0 {
		goto d
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	ac = aD - 48
	if 10 <= uint32(ac&65535) {
		goto y
	}
	C = ac
z:
	if C < 0 {
		goto d
	}
	ad = 10
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	ae = aE - 48
	if uint32(ad) <= uint32(ae&65535) {
		goto A
	}
	q = ae
B:
	if q < 0 {
		ag = 0
		goto e
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	af = aF - 48
	if 10 <= uint32(af&65535) {
		goto C
	}
	D = af
D:
	if D < 0 {
		goto E
	}
	ai = D + q*10
	aj = h
F:
	ak = aj
	an = base.I64_extend_i32_u((C + B*ad) * 3600000)
	ao = base.I64_extend_i32_s(ai * 60000)
G:
	if 0 < ak {
		s = G
		goto b
	}
	r = c - 1
	ap = base.I64_extend_i32_s(r) * 365
	if 0 < c {
		goto H
	}
	E = 0 - c
	aI = base.I32_div_u_s(E, int32(400))
	al = -1
	aJ = base.I32_div_u_s(E, int32(100))
	aq = base.I64_extend_i32_s(1721422-int32(uint32(E)>>2)) + base.I64_extend_i32_s(aI^al) + ap
	ar = base.I64_extend_i32_s(aJ ^ al)
I:
	if c&3 != 0 {
		F = 0
		goto f
	}
	aK = base.I32_rem_s(c, int32(100))
	if aK != 0 {
		F = 12
		goto f
	}
	aL = base.I32_rem_s(c, int32(400))
	if aL != 0 {
		goto J
	}
	am = 12
K:
	F = am
f:
	aM = int64(*(*int16)(unsafe.Add(a, uint32(o<<1+F<<1)+uint32(_consts[158]))))
	s = base.F64_convert_i64_s(an + ao + (aM+(base.I64_extend_i32_s(p)+aq-ar)-2440586)*86400000)
	goto b
a:
	aa = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	c = e
	h = aa
	o = f
	p = g
	goto c
i:
	j = -1
	goto j
k:
	v = -1
	goto l
m:
	e = j
	f = i
	g = b
	goto a
n:
	w = -1
	goto o
p:
	x = -1
	goto q
L:
	X = 10
	z = y + l*X - 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	Y = aA - 48
	if uint32(X) <= uint32(Y&65535) {
		goto M
	}
	n = Y
N:
	if n < 0 {
		e = k
		f = z
		g = b
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	Z = aB - 48
	if 10 <= uint32(Z&65535) {
		goto O
	}
	A = Z
P:
	if A < 0 {
		goto Q
	}
	c = k
	h = u
	o = z
	p = A + n*10
	goto c
r:
	l = -1
	goto s
t:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	U = az - 48
	if 10 <= uint32(U&65535) {
		goto R
	}
	y = U
S:
	if 0 <= y {
		goto L
	}
	V = l
	goto u
R:
	y = -1
	goto S
M:
	n = -1
	goto N
O:
	A = -1
	goto P
Q:
	e = k
	f = z
	g = n
	goto a
v:
	ak = h
	an = 0
	ao = 0
	goto G
w:
	B = -1
	goto x
y:
	C = -1
	goto z
e:
	ah = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	ai = ag
	aj = ah
	goto F
A:
	q = -1
	goto B
C:
	D = -1
	goto D
E:
	ag = q
	goto e
H:
	aG = base.I32_div_u_s(r, int32(400))
	aH = base.I32_div_u_s(r, int32(100))
	aq = base.I64_extend_i32_u(aG) + (ap + base.I64_extend_i32_u(int32(uint32(r)>>2)+1721423))
	ar = base.I64_extend_i32_u(aH)
	goto I
J:
	am = 0
	goto K
}
func Fn20812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, Y, j, Z, aa, ab, k, ac, ad, ae, y, af, ag, ah, b, ai int32
	var aj, z, A, B, d, p, C, q, ak, al, am, an, D, E, e, r int32
	var f, g, F, s, t, u, G, v, H, w, I, J, K, L, l, N int32
	var O, P, Q, ao, R, x, S, n, ap, aq, ar, as, T, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, U, aE, aF, aG, o, V, aH, aI int32
	var aJ, W, aK, X, h int32
	i = 0
	Y = m.G0
	j = Y - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < Z {
		h = i
		goto b
	}
	if 24 <= uint32(l1) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	m.StepsLeft = c - 1
	k = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	m.StepsLeft = c - 1
	y = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if k == y {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = c - 1
	b = m.T0[ah].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(aj)
	z = b + 128
	A = l1 << 2
	B = A + b + 8
	p = k
	q = k
	d = p
	C = q
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ak != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	D = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if D == 10000 {
		goto j
	}
	x = D
k:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x + S
	*(*int32)(unsafe.Add(a, uint32(z+A))) = x
	*(*uint8)(unsafe.Add(a, uint32(l1+b+104))) = uint8(S)
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < ap {
		o = n
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+124))
	m.StepsLeft = c - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = 0
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < at {
		o = T
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if au == 0 {
		goto l
	}
m:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aw)
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ax)
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	m.StepsLeft = c - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	U = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U < aE {
		o = U
		goto c
	}
	aF = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aF)
o:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	o = aG
c:
	if o == d {
		goto p
	}
	V = C
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = c - 1
	m.T0[aI].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK <= W {
		goto r
	}
	X = W
s:
	h = X
b:
	m.G0 = j + 16
	m.StepsLeft = c
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = i
	goto b
a:
	m.StepsLeft = c
	return 0
e:
	h = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	h = i
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+128))
	m.StepsLeft = c - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, b, j+12)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	E = 0
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+224))
	r = 10000
	f = b + 136
	g = 0
	F = -1
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f-4)))
	u = *(*int32)(unsafe.Add(a, uint32(f-8)))
	G = base.B2i32(e < u) & base.B2i32(u < r)
	if G != 0 {
		goto v
	}
	v = r
w:
	H = base.B2i32(e < t) & base.B2i32(t < v)
	if H != 0 {
		goto x
	}
	w = v
y:
	I = base.B2i32(e < s) & base.B2i32(s < w)
	if I != 0 {
		goto z
	}
	J = w
A:
	if G != 0 {
		goto B
	}
	K = F
C:
	if H != 0 {
		goto D
	}
	L = K
E:
	if I != 0 {
		goto F
	}
	l = L
G:
	N = g + 3
	if N != 24 {
		r = J
		f = f + 12
		g = N
		F = l
		goto u
	}
	if l < 0 {
		R = e
		goto H
	}
	O = 1
	P = e + O
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int32)(unsafe.Add(a, uint32(z+l<<2))) = P
	Q = E + O
	if Q != 24 {
		E = Q
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+224))
	R = ao
H:
	x = R + 1
	goto k
v:
	v = u
	goto w
x:
	w = t
	goto y
z:
	J = s
	goto A
B:
	K = g
	goto C
D:
	L = g + 1
	goto E
F:
	l = g + 2
	goto G
I:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ay)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aA != 0 {
		goto o
	}
	goto n
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if av != 0 {
		goto I
	}
	goto m
p:
	if y < d {
		p = d - 1
		q = d
		d = p
		C = q
		goto g
	}
	V = d
	goto q
r:
	X = V
	goto s
}
func Fn21104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, N, c, O, P, r, Q, j, R, S, s, t, T, k, l, u int32
	var U, V, v, w, W, x, y, z, A, B, C, X, n, Y, Z, aa int32
	var ab, ac, ad, D, i, d, g, ae, o, af, ag, ah, ai, E, aj, ak int32
	var F, al, am, h, p, an, G, ao, H, I, ap, aq, ar, as, at, au int32
	var q, av, e, J, aw, ax, ay, az, K, aA, aB, aC, aD, aE, aF, aG int32
	var aH, L int32
	_, _ = Y, aw
	f = 0
	N = m.G0
	c = N - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	m.StepsLeft = b - 1
	Fn18195(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 2 {
		goto e
	}
	j = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn708(m, j, s)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		x = j
		y = s
		goto g
	}
	k = t
h:
	l = l0 - -64
	u = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 6 {
		goto i
	}
	v = 2
	m.StepsLeft = b - 1
	w = Fn708(m, l, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		n = w
		goto d
	}
	x = l
	y = v
g:
	z = 4
	A = x
	B = y
	C = 9
j:
	m.StepsLeft = b - 1
	Fn691(m, C, B, 0, z, A)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	L = -1
k:
	m.G0 = c + 112
	m.StepsLeft = b
	return L
a:
	m.StepsLeft = b
	return 0
d:
	if 157 <= uint32(u) {
		goto l
	}
	D = n + 16
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = d - 32
	m.StepsLeft = b - 1
	Fn18195(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if i != 0 {
		goto m
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = E
n:
	if u != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aj = Fn21857(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = aj
p:
	al = *(*int32)(unsafe.Add(a, uint32(c)+108))
	am = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = d - 28
	m.StepsLeft = b - 1
	p = Fn21099(m, al, am, F, c+32, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if G != 0 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H <= 0 {
		goto s
	}
	if p == 0 {
		q = H
		goto t
	}
	m.StepsLeft = b - 1
	Fn17094(m, p)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
u:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	q = au
t:
	if q == 65799 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = q
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG <= 0 {
		L = 0
		goto k
	}
	m.StepsLeft = b - 1
	Fn18203(m, g, 8779080)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
e:
	r = 2
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	A = f
	B = f
	C = 1
	goto j
f:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	k = S
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	n = V
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	m.StepsLeft = b - 1
	Y = Fn4498(m, c+32, 0, 8484279, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn18201(m, 1, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4984(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	o = d - 28
	m.StepsLeft = b - 1
	Fn18189(m, c+108, c+104, D, i, o)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[159])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah <= 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn18203(m, g, 8940214)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
o:
	F = k + 16
	goto p
q:
	m.StepsLeft = b - 1
	Fn4984(m, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
s:
	I = d - 20
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	ar = Fn5042(m, D, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = i
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	*(*int32)(unsafe.Add(a, uint32(d-24))) = p
	goto u
w:
	m.StepsLeft = b - 1
	Fn21102(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	Fn18206(m, c+20, c+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto y
	}
	J = 8535753
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	aw = Fn4498(m, c+28, 0, 8985396, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[159])) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn18203(m, g, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4984(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
y:
	J = e + 16
	goto z
}
func Fn21617(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, c, U, V, r, W, k, X, Y, s, Z, aa, l, ab, ac int32
	var t, u, ad, v, w, x, y, z, A, B, ae, af, C, ag, f, ah int32
	var D, ai, aj, ak, E, F, G, al, n, e, o, H, am, p, h, an int32
	var q, I, ao, d, ap, J, K, L, N, O, aq, i, P, ar, Q, as int32
	var at, j, au, R, av, S int32
	g = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	m.StepsLeft = b - 1
	Fn18195(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 2 {
		goto g
	}
	k = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 4 {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	Z = Fn715(m, k, c+28, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto e
	}
	v = k
	w = s
	x = 0
i:
	y = x
	z = v
	A = w
	B = 9
j:
	m.StepsLeft = b - 1
	Fn691(m, B, A, 0, y, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = af - 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	m.StepsLeft = b - 1
	Fn18195(m, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 2 <= uint32(aj) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	if F < 0 {
		goto m
	}
	n = 0
	e = f + 4
	m.StepsLeft = b - 1
	Fn17167(m, n, n, n, E+16, F, -1, e)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = 0
	if base.B2i32(o <= H)|base.B2i32(o == 15) == H {
		goto n
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	h = Fn21618(m, c+8, p, p, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	I = 0
	if base.B2i32(q <= I)|base.B2i32(q == 15) == I {
		goto o
	}
	m.StepsLeft = b - 1
	d = Fn5032(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	K = d + 16
	L = h + 1
	if L < h {
		goto p
	}
	N = L
q:
	m.StepsLeft = b - 1
	O = Fn21618(m, c+8, K, N, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i <= 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		j = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		j = i
		goto c
	}
	if P&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	j = at
c:
	m.StepsLeft = b - 1
	Fn18202(m, f, j, 8573628)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	r = 2
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 0
	z = g
	A = g
	B = 1
	goto j
e:
	l = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto t
	}
	t = 2
	m.StepsLeft = b - 1
	u = Fn708(m, l, t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	if u != 0 {
		goto f
	}
	v = l
	w = t
	x = 4
	goto i
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	goto e
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	goto f
k:
	D = 0
	m.StepsLeft = b - 1
	Fn4523(m, D, 8547601, D)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8869162, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
r:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*uint8)(unsafe.Add(a, uint32(O+K))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av&64 != 0 {
		goto u
	}
	S = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
m:
	G = 15
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	m.StepsLeft = b - 1
	Fn18202(m, f, G, 8940284)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn18202(m, f, o, 8940284)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	Fn18202(m, f, q, 8573628)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
p:
	N = 2147483647
	goto q
s:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	j = i
	goto c
u:
	S = 6
	goto v
}
func Fn21711(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ad, c, u, ae, j, af, ag, v, w, ah, k, l, ai, aj, ak int32
	var x, y, al, z, n, am, an, A, B, ao, C, D, E, F, g, ap int32
	var aq, ar, as, at, G, au, h, H, I, av, J, K, aw, L, N, O int32
	var P, ax, i, Q, R, ay, S, T, az, U, V, W, X, aA, aB, Y int32
	var aC, Z, d, aD, aE, aF, aG, aH, aI, aJ, aK, aa, e, aL, ab, aM int32
	var ac, aN, o, p, q, r, s, t, aO int32
	f = 0
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-5) <= 4294967293 {
		goto m
	}
	j = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto n
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn708(m, j, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if w == 0 {
		o = j
		p = v
		goto d
	}
	k = w
o:
	l = l0 - -64
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto p
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn708(m, l, x)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if y == 0 {
		o = l
		p = x
		goto d
	}
	z = y
q:
	n = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 6 {
		goto r
	}
	A = 3
	m.StepsLeft = b - 1
	B = Fn708(m, n, A)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if B == 0 {
		o = n
		p = A
		goto d
	}
	C = B
s:
	if u == 3 {
		g = 0
		goto f
	}
	D = l0 + 96
	E = 7
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F == E {
		g = D
		goto f
	}
	if F != 1 {
		goto t
	}
	g = 0
f:
	m.StepsLeft = b - 1
	Fn18195(m, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn21696(m, 0, c+28, C+16)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn21696(m, 0, c+24, z+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if g != 0 {
		goto u
	}
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Y = Fn21710(m, aA, aB, k+16, ai, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Y != 0 {
		goto w
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z <= 0 {
		goto h
	}
	d = Z
i:
	if uint32(d) <= 31 {
		goto y
	}
	if uint32(d+128) <= 8 {
		goto z
	}
	if uint32(d-65536) <= 34 {
		goto A
	}
	if d&-32 == 65792 {
		goto B
	}
	if uint32(d-66048) <= 13 {
		goto C
	}
	if uint32(d-66304) <= 21 {
		goto D
	}
	if uint32(d-66560) <= 8 {
		goto E
	}
	if d&-2 == 66816 {
		goto F
	}
	aa = 8820650
G:
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn21692(m, 0, d, 8525675, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ab != 0 {
		goto H
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ac == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn19124(m, ac)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m, t, r, 0, s, q)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
m:
	m.StepsLeft = b - 1
	Fn690(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		q = f
		r = f
		s = f
		t = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	q = o
	r = p
	s = 4
	t = 9
	goto e
n:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	k = ag
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	z = ak
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	C = an
	goto s
t:
	q = D
	r = 4
	s = E
	t = 9
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
u:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if au == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4554(m, G, 8430166, 10)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H == 10 {
		goto I
	}
	J = h
	K = H
J:
	if K != 6 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	N = c + 20
	O = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 128 <= uint32(O) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn19126(m, aw, L+16, O, N)
	a = m.M
	b = m.StepsLeft
L:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < P {
		d = P
		goto i
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	i = Fn4554(m, ax, 8430157, 8)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q == 10 {
		goto M
	}
	S = i
	T = Q
N:
	if T&255 != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	V = c + 20
	W = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if 128 <= uint32(W) {
		goto O
	}
	m.StepsLeft = b - 1
	Fn19126(m, az, U+16, W, V)
	a = m.M
	b = m.StepsLeft
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < X {
		d = X
		goto i
	}
	goto v
I:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	J = I + 8
	K = av
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	goto L
M:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	T = ay
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[160])))
	e = aD
	goto b
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[161])))
	e = aE
	goto b
A:
	aF = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[162])))
	e = aF
	goto b
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[163])))
	e = aG
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[164])))
	e = aH
	goto b
D:
	aI = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[165])))
	e = aI
	goto b
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[166])))
	e = aJ
	goto b
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[167])))
	aa = aK
	goto G
H:
	m.StepsLeft = b - 1
	Fn19124(m, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn21882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, o, p, q, r, s, f, t, u, g int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, h, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, x, z, B, D, F, H, J, L, O, Q, S, U, W, Y, aa
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ac, ae, ag, ai, ak, am, ao, aq, as, au, aw, ay, aA
	j = m.G0
	c = j - 336
	m.G0 = c
	d = c + 4
	base.MemoryFill(m, d, int32(0), int32(332))
	k = *(*int32)(unsafe.Add(b, _consts[168]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8709865, 16, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = 55505584
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10705764
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	e = Fn784(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[169])) = e
	*(*int32)(unsafe.Add(b, uint32(e)+252)) = 13962
	p = *(*int32)(unsafe.Add(b, _consts[170]))
	base.MemoryFill(m, d, int32(0), int32(332))
	q = *(*int32)(unsafe.Add(b, _consts[168]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8576667, 13, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10705764
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	m.StepsLeft = a - 1
	t = Fn781(m, d, p, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[171])) = t
	g = 1
	m.StepsLeft = a - 1
	v = Fn417(m, 8882572, 12, g, g, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn417(m, 8859709, 12, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn417(m, 8846048, 13, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn417(m, 8830427, 13, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn417(m, 8835390, 17, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn417(m, 8874525, 18, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn417(m, 8849686, 22, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn417(m, 8830874, 17, 128, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn417(m, 8893051, 22, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn417(m, 8854010, 28, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn417(m, 8863596, 27, 1024, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn417(m, 8845197, 31, 2048, 1, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	U = Fn417(m, 8824740, 20, h, h, l1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn417(m, 8880519, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn417(m, 8887873, 24, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aa = Fn417(m, 8885843, 28, 2097152, 1, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn417(m, 8853990, 19, 4194304, 1, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ae = Fn417(m, 8888675, 15, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	ag = Fn417(m, 8876571, 16, i, i, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn417(m, 8879253, 25, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn417(m, 8858542, 20, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn417(m, 8826094, 17, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn417(m, 8929982, 15, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn417(m, 8864539, 20, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn417(m, 8866648, 21, 7, 1, l1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	au = Fn417(m, 8888282, 27, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn417(m, 8889233, 32, 9, 1, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ay = Fn417(m, 8939901, 16, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn417(m, 8867463, 26, 11, 1, l1)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		m.G0 = c + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn21976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, n, y, z, i, j, g, d, o, p, A, h, f int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, q, r int32
	var e, k, l, s, t, Q, u, R, S int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	n = l1 << 1
	m.StepsLeft = c - 1
	y = Fn21896(m, l2, b+12, b+8, n)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	i = l0
	j = l1
	g = n - 2
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = S
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
d:
	i = i + 4
	j = j - 1
	g = g - 2
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(d) <= 1119 {
		goto j
	}
	o = d << 1
	if uint32(d+-8192) <= 4351 {
		h = o + 55526032
		goto e
	}
	if uint32(d-19968) <= 20991 {
		h = o + 55511184
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	if uint32(d) < uint32(p) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	if uint32(A) <= uint32(d) {
		goto f
	}
	h = (d-p)<<1 + 55593104
e:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if f != 0 {
		goto k
	}
f:
	switch d - 65504 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if d == 0 {
		goto o
	}
	if d == 165 {
		goto p
	}
	if base.B2i32(d == 175)|base.B2i32(d == 8254) != 0 {
		goto q
	}
	if d == 8741 {
		goto r
	}
	if d != 65293 {
		goto s
	}
	e = 8541
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = e & 255
	if e&256 != 0 {
		goto t
	}
	s = l + 126
u:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(s)
	if uint32(e) < 24320 {
		goto v
	}
	t = 177
w:
	Q = int32(uint32(int32(uint32(e)>>8)+511)>>1) + t
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	u = k + 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto d
r:
	e = 8514
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	u = r + 1
	goto x
y:
	if 255 < uint32(f) {
		e = f
		goto a
	}
	q = f
	goto g
q:
	e = 8497
	goto a
k:
	if uint32(f) < 32896 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J
	m.StepsLeft = c - 1
	Fn22143(m, d, 14036, l2)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	O = Fn21896(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
	goto c
j:
	h = d<<1 + 55540176
	goto e
z:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	m.StepsLeft = c - 1
	Fn22143(m, d, 14036, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	m.StepsLeft = c - 1
	G = Fn21896(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	goto d
n:
	e = 8780
	goto a
m:
	e = 8562
	goto a
l:
	e = 8561
	goto a
o:
	q = 0
	goto g
p:
	e = 8559
	goto a
s:
	if d != 65340 {
		goto z
	}
	e = 8512
	goto a
t:
	s = l - base.B2i32(uint32(l) < 96) + 32
	goto u
v:
	t = 113
	goto w
}
func Fn23067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, ai, aj, B, C, ak, D, al, am, an, ao, E, F, G int32
	var ap, aq, ar, as, at, au, H, I, k, l, av, aw, J, e, K, L int32
	var N, O, n, f, o, g, p, P, ax, ay, q, Q, R, S, r, s int32
	var az, aA, aB, T, d, aC, t, u, aD, U, v, w, x, V, W, X int32
	var y, Y, z, aE, aF, Z, aG, aH, aI, aJ, aK, aL, aM, aa, aN, i int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, j, aY, aZ, a0, ab, a1 int32
	var a2, ac, a3, A, ad, a4, a5, h, ae, a6, af, a7 int32
	_, _, _, _, _, _, _ = al, ap, at, aJ, aR, aW, a5
	ag = m.G0
	c = ag - 96
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 88
	m.StepsLeft = b - 1
	ai = Fn728(m, ah, 8861128, c+80)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+88))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	an = Fn23161(m, B+16, C, 0, 8, c+84, c+92)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, _consts[174]))
	if H != 0 {
		goto l
	}
	I = 57623824
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if k == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto o
	}
p:
	I = k + 32
	goto m
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	ak = *(*int32)(unsafe.Add(a, _consts[175]))
	D = 0
	m.StepsLeft = b - 1
	al = Fn545(m, ak, D, 9025706, D)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
k:
	E = *(*int32)(unsafe.Add(a, _consts[175]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+88))
	G = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if G != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	at = Fn545(m, E, 0, 9023404, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	m.StepsLeft = b - 1
	ap = Fn545(m, E, 0, 8526527, c+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4984(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+237)))
	if aO&1 != 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aT != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aY&64 == 0 {
		goto t
	}
	ab = i
u:
	*(*int64)(unsafe.Add(a, _consts[176])) = 0
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	m.StepsLeft = b - 1
	Fn23164(m, ab)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ac = 16
	a3 = m.G0
	A = a3 - ac
	m.G0 = A
	m.StepsLeft = b - 1
	ad = Fn24377(m, a2+ac, A+12, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	if ad == -1 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	a5 = Fn24374(m, ad, a4)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = A + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ae&64 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	af = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto d
	}
	if ae&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	if e == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(K) < 7 {
		goto c
	}
	L = e + 16
	N = 8975408
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if O != 0 {
		goto y
	}
	S = N
z:
	r = S
	s = 0
f:
	m.StepsLeft = b - 1
	az = Fn24439(m, s)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	aB = Fn24439(m, aA)
	a = m.M
	b = m.StepsLeft
	if az-aB != 0 {
		goto c
	}
	T = 0
	m.StepsLeft = b - 1
	d = Fn23188(m, L, K, T, 2, T)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if t != d {
		goto A
	}
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	aJ = Fn545(m, aI, 0, 8660578, c - -64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
l:
	J = H
C:
	e = J
	goto e
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+104))
	J = aw
	goto C
n:
	e = 0
	goto e
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if av != 1 {
		goto D
	}
	goto p
y:
	n = e + 17
	f = N
	o = 6
	g = O
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	P = 0
	if base.B2i32(p == P)|base.B2i32(o == P) != 0 {
		r = f
		s = g
		goto f
	}
	if g != p {
		goto F
	}
G:
	q = 1
	Q = f + q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if R != 0 {
		n = n + q
		f = Q
		o = o - q
		g = R
		goto E
	}
	S = Q
	goto z
F:
	m.StepsLeft = b - 1
	ax = Fn24439(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn24439(m, p)
	a = m.M
	b = m.StepsLeft
	if ax != ay {
		r = f
		s = g
		goto f
	}
	goto G
h:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aL&64 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != aD {
		goto h
	}
	U = 16
	v = 0
	if u == v {
		z = v
		goto i
	}
	w = d + U
	x = t + U
	V = u
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W == X {
		goto I
	}
	z = W - X
i:
	if z != 0 {
		goto h
	}
	goto B
I:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto H
	}
	z = v
	goto i
r:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	aR = Fn545(m, aQ, 0, 9001600, c+48)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
s:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	aW = Fn545(m, aV, 0, 9001665, c+32)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ab = a0
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	goto w
x:
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn23076(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, c, n, E, F, G, o, H, I, d, h, J, p, K, L int32
	var N, O, i, j, q, k, f, P, e, Q, R, S, r, T, U, V int32
	var s, W, X, Y, t, Z, aa, ab, u, ac, ad, ae, af, v, ag, ah int32
	var ai, w, aj, ak, al, am, x, an, ao, ap, y, aq, ar, g, z, A int32
	var as, at, au, B, av, C, aw, ax int32
	_, _, _, _, _, _, _, _, _ = K, T, W, Z, ac, ag, aj, an, aq
	l = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(n)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 30
	m.StepsLeft = b - 1
	F = Fn728(m, E, 9026091, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = o - I
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if N == 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	switch i {
	case 0:
		j = h
		goto d
	case 1:
		goto g
	case 2, 3:
		f = i
		goto h
	default:
	}
	if i != 9021976 {
		goto i
	}
	j = h
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j)+236)))
	if q&64 != 0 {
		goto j
	}
	if q&32 == 0 {
		goto k
	}
	k = 3
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	f = k
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if P == 0 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+168))
	g = R & 15728640
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+236)))
	as = A | 128
	*(*uint16)(unsafe.Add(a, uint32(z)+236)) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	B = Fn23075(m, at, f, au, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(C)+236)))
	ax = aw&65407 | A&128
	*(*uint16)(unsafe.Add(a, uint32(C)+236)) = uint16(ax)
	if B != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[179]))
	p = 0
	m.StepsLeft = b - 1
	K = Fn545(m, J, p, 8461540, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
p:
	if e != 8192 {
		goto q
	}
	if f == 3 {
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if al != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[179]))
	x = 0
	m.StepsLeft = b - 1
	an = Fn545(m, am, x, 8633739, x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, _consts[179]))
	t = 0
	m.StepsLeft = b - 1
	Z = Fn545(m, Y, t, 8859966, t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
g:
	V = *(*int32)(unsafe.Add(a, _consts[181]))
	s = 0
	m.StepsLeft = b - 1
	W = Fn545(m, V, s, 8860039, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, _consts[181]))
	r = 0
	m.StepsLeft = b - 1
	T = Fn545(m, S, r, 8860039, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	j = O
	goto d
j:
	k = 2
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e == 0 {
		g = e
		goto c
	}
	if e != 9021976 {
		goto p
	}
	goto n
t:
	ap = *(*int32)(unsafe.Add(a, _consts[179]))
	y = 0
	m.StepsLeft = b - 1
	aq = Fn545(m, ap, y, 8955027, y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	if e != 4096 {
		goto t
	}
	if f == 3 {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if ae != 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, _consts[179]))
	v = 0
	m.StepsLeft = b - 1
	ag = Fn545(m, af, v, 8633597, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	ab = *(*int32)(unsafe.Add(a, _consts[179]))
	u = 0
	m.StepsLeft = b - 1
	ac = Fn545(m, ab, u, 8592308, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	g = 1048576
	goto c
r:
	ai = *(*int32)(unsafe.Add(a, _consts[179]))
	w = 0
	m.StepsLeft = b - 1
	aj = Fn545(m, ai, w, 8592404, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
s:
	g = 2097152
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
}
func Fn24060(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, l, s, O, P, Q, R, S, T, t, aC, u, c, U, V, aD int32
	var aE, v, aF, w, W, X, aG, aH, x, y, aI, aJ, aK, Y, aL, aM int32
	var e, aN, z, A, Z, B, aO, aP, f, aQ, C, D, aa, E, aR, aS int32
	var aT, ab, aU, aV, aW, d, ac, F, G, ad, ae, i, g, af, ag, ah int32
	var ai, aX, aj, ak, aY, aZ, a0, n int32
	var a1, j, al, am, an, H, k, ao, ap, a2, o, a3, I, aq, ar, a4 int64
	var as, p, a5, a6, J, at, au, a7, q, K, h, av, r, a8, aw, ax int64
	var ay, a9, ba, bb, bc, bd, be, bf, L, bg, az, aA, N int64
	aB = m.G0
	l = aB - 16
	m.G0 = l
	s = -1
	O = 18
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(a1) <= uint64(l1) {
		u = O
		goto d
	}
	P = base.I32_wrap_i64(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	R = l2 & 8
	if R == 0 {
		goto h
	}
i:
	T = Q + P<<4
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if t == 0 {
		u = O
		goto d
	}
	if R != 0 {
		c = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	if aC&1 == 0 {
		c = t
		goto b
	}
	u = 23
d:
	m.StepsLeft = b - 1
	Fn23968(m, l0+8, u, 0)
	a = m.M
	b = m.StepsLeft
	c = 0
b:
	if c == 0 {
		n = s
		goto c
	}
	U = l0 + 8
	m.StepsLeft = b - 1
	V = Fn24052(m, l0, l1, l2, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)+48))
	m.StepsLeft = b - 1
	aE = Fn24026(m, aD, 0, l2, U)
	a = m.M
	b = m.StepsLeft
	v = aE
k:
	if v == 0 {
		n = s
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = aF + base.I32_wrap_i64(l1)<<4
	W = l2 & 8
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if X == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aG = Fn23976(m, X, l3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto l
	}
	if aG < 0 {
		goto m
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	al = j & 64
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y == -1 {
		goto n
	}
	if base.B2i32(al == 0) == 0 {
		goto o
	}
	an = j
p:
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(y)
	H = an | 64
q:
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
	k = H
r:
	ao = 68
	if k&ao != ao {
		o = k
		goto f
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aK != 0 {
		o = k
		goto f
	}
	ap = k | 8
	*(*int64)(unsafe.Add(a, uint32(l3))) = ap
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = a2
	o = ap
f:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		h = o
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aL&32 == 0 {
		h = o
		goto a
	}
	aM = m.G0
	e = aM - 48
	m.G0 = e
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aN == 1 {
		goto s
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z & 31
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(A) >> 11)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = int32(uint32(z)>>9) + 80
	Z = 5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(A)>>(uint(Z)%32)) & 63
	B = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A << (uint(B) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = int32(uint32(z)>>(uint(Z)%32))&15 - B
	m.StepsLeft = b - 1
	aq = Fn24421(m, e)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aq
	ar = aq
t:
	m.G0 = e + 48
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ar
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	K = a4 | 16
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = K
	h = K
a:
	if W != 0 {
		N = h
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aV&8 == 0 {
		N = h
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	if av == 0 {
		goto v
	}
	az = h
	aA = av
w:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aA
	a0 = 8
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(a0)
	N = az&4294967207 | 80
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l3))) = N | 3
	n = 0
c:
	m.G0 = l + 16
	m.StepsLeft = b
	return n
h:
	S = *(*int32)(unsafe.Add(a, uint32(Q+P<<4)+4))
	if S != 0 {
		c = S
		goto b
	}
	goto i
j:
	v = 0
	goto k
e:
	as = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = p
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = aO
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = a5
	aP = m.G0
	f = aP - 48
	m.G0 = f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aQ == 1 {
		goto x
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = J
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C & 31
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32(D) >> 11)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = int32(uint32(C)>>9) + 80
	aa = 5
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(D)>>(uint(aa)%32)) & 63
	E = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D << (uint(E) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = int32(uint32(C)>>(uint(aa)%32))&15 - E
	m.StepsLeft = b - 1
	at = Fn24421(m, f)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = at
	au = at
y:
	m.G0 = f + 48
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = au
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = a7
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	*(*uint16)(unsafe.Add(a, uint32(l3)+54)) = uint16(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	q = base.I64_extend_i32_u(aT<<5|220) & 252
	*(*int64)(unsafe.Add(a, uint32(l3))) = q
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ab == 0 {
		h = q
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aU&1 == 0 {
		h = q
		goto a
	}
	K = q & 244
	goto u
l:
	m.StepsLeft = b
	return 0
m:
	x = l0 + 8
	if x != 0 {
		goto z
	}
A:
	n = s
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = 15
	goto A
n:
	if base.B2i32(al == 0) == 0 {
		goto B
	}
C:
	H = j & 4294967223
	goto q
B:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aI != 0 {
		k = j
		goto r
	}
	goto C
o:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if y == aJ {
		goto D
	}
	am = j & 4294967287
E:
	an = am
	goto p
D:
	am = j
	goto E
s:
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	ar = a3
	goto t
x:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	au = a6
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 563657728
	aW = m.G0
	d = aW - 48
	m.G0 = d
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	ac = l + 12
	F = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F & 31
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(G) >> 11)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = int32(uint32(F)>>9) + 80
	ad = 5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(G)>>(uint(ad)%32)) & 63
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G << (uint(ae) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = int32(uint32(F)>>(uint(ad)%32))&15 - ae
	i = m.G0
	g = i + -64
	m.G0 = g
	m.StepsLeft = b - 1
	a8 = Fn24420(m, d)
	a = m.M
	b = m.StepsLeft
	af = i + -16
	ag = i + -12
	ah = i + -52
	ai = i + -8
	m.StepsLeft = b - 1
	Fn24416(m, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if ak != aY {
		goto F
	}
	aw = r
G:
	if 0 <= ak {
		goto H
	}
	ax = 0
I:
	ay = a8 - (ax + base.I64_extend_i32_s(aj))
	m.StepsLeft = b - 1
	Fn24416(m, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	a9 = int64(*(*int32)(unsafe.Add(a, uint32(g)+52)))
	m.StepsLeft = b - 1
	aZ = Fn24415(m, ay+a9, i+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= aZ {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 61
	L = -1
K:
	m.G0 = g - -64
	m.G0 = d + 48
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	az = bg
	aA = L
	goto w
F:
	aw = base.I64_extend_i32_s(aX - aj)
	goto G
H:
	ax = aw
	goto I
J:
	ba = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bf
	L = ay
	goto K
}
func Fn24076(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, L, e, x, y, z, c, A, p, j, B, q, N, C, O, P int32
	var D, Q, E, r, s, k, R, F, S, T, U, t, G, u, H, V int32
	var d, f, I, h, W, l, X, Y, g, J, Z, v, aa, ab, ac, ad int32
	var ae, n, af, ag, ah, ai, aj, o int32
	var i, K, ak, al int64
	w = 0
	L = m.G0
	e = L - 80
	m.G0 = e
	x = l3 - 257
	if l2 != 0 {
		goto g
	}
	y = 1
h:
	if y != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	c = Fn24565(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto j
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16
	p = x<<6 + 128
	j = int32(uint32(p&65528) >> 3)
	B = 0
	m.StepsLeft = b - 1
	q = Fn8467(m, B, 8965518, B)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	D = w
l:
	m.StepsLeft = b - 1
	Fn8445(m, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	E = 20
	r = p & 65535
	if r != 256 {
		goto n
	}
	s = 57354596
d:
	m.StepsLeft = b - 1
	k = Fn8550(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	F = 0
	m.StepsLeft = b - 1
	S = Fn8565(m, k, s, F, e, F)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 1 {
		u = k
		goto p
	}
	m.StepsLeft = b - 1
	Fn8551(m, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = E
e:
	G = 0
	if l5 != 0 {
		goto q
	}
r:
	u = G
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u == 0 {
		goto b
	}
	H = 0
	V = m.G0
	d = V - 80
	m.G0 = d
	m.StepsLeft = b - 1
	f = Fn24565(m, 8)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto s
	}
t:
	if l5 != 0 {
		goto u
	}
v:
	n = H
f:
	m.G0 = d + 80
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if n == 0 {
		goto b
	}
	if l4 != 0 {
		goto w
	}
x:
	base.MemoryFill(m, e, int32(0), int32(66))
	o = c
c:
	m.G0 = e + 80
	m.StepsLeft = b
	return o
g:
	y = base.B2i32(l0 == w) | (base.B2i32(l1 == 0) | base.B2i32(2 < uint32(x&65535)))
	goto h
i:
	z = 0
	if l5 != 0 {
		goto y
	}
z:
	o = z
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto z
j:
	A = 0
	if l5 != 0 {
		goto A
	}
B:
	o = A
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto B
a:
	m.StepsLeft = b
	return 0
k:
	C = 0
	m.StepsLeft = b - 1
	O = Fn7092(m, l0, base.I32_wrap_i64(l1), l2, int32(uint32(j)>>1), 1000, q, j<<1|2, e, C, C)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	D = O
	goto l
b:
	base.MemoryFill(m, e, int32(0), int32(66))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn24068(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24070(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(44))
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto c
m:
	if l5 != 0 {
		goto C
	}
D:
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto D
n:
	if r == 192 {
		s = 57353504
		goto d
	}
	if r != 128 {
		t = E
		goto e
	}
	s = 57352412
	goto d
o:
	t = 14
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	goto r
E:
	g = d + 32
	J = 8965518
	m.StepsLeft = b - 1
	Z = Fn24553(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8429822
	v = d + 12
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(v))) = K
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aa
	ak = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = al
	m.StepsLeft = b - 1
	ab = Fn8671(m, l, j+e, base.I32_wrap_i64(base.I64_extend_i32_u(j)), g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto F
	}
	if l5 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn7030(m, l)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6771(m, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
	n = H
	goto f
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	m.StepsLeft = b - 1
	h = Fn8665(m, I, 8901924, 8449236)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	if h != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
	goto t
I:
	m.StepsLeft = b - 1
	l = Fn8668(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	if l != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn6771(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto J
u:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto v
F:
	n = f
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto H
w:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(p&65532)>>2)))))
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(af)
	goto x
}
func Fn24113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, q, e, a4, r, a5, n, a6, a7, a8, a9, ba, an, o, bb, ao int32
	var ap, aq, ar, as, bc, bd, be, at, d, c, bf, au, av, bg, aw, s int32
	var bh, t, bi, bj, bk, bl, Q, ax, ay, bm, u, bn, bo, bp, bq, br int32
	var bs, R, az, aA, aB, aC, aD, bt, bu, f, aE, aF, aG, S, T, v int32
	var w, U, aH, V, W, x, y, X, aI, z, Y, A, B, Z, aJ, aa int32
	var aK, h, j, i, p, bv, ab, C, D, ac, aL, ad, aM, aN, ae, E int32
	var af, F, aO, aP, aQ, ag, ah, G, aR, ai, aS, aT, aj, k, l, aU int32
	var aV, aW, aX, aY, aZ, bw, bx, by, H, I, J, ak, a0, bz, al, K int32
	var L, am, N, a1, O, bA, a2, a3, bB, bC, g int32
	_, _, _, _, _ = a7, bj, bp, by, bB
	P = 0
	q = m.G0
	e = q + -64
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn24566(m, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= r {
		goto l
	}
m:
	m.StepsLeft = b - 1
	n = Fn24565(m, 128)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = r
	m.StepsLeft = b - 1
	a7 = Fn24520(m, n, 128, 8798742, q+-16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+127)) = uint8(a9)
	m.StepsLeft = b - 1
	ba = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	al = n
	K = n
	L = ba
	am = P
	N = 1
f:
	if L != -1 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn24566(m, K)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, _consts[183]))
	g = bA
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return g
q:
	an = r << 3
	o = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[184])))
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[185])))
	switch bb - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
		g = o
		goto a
	}
l:
	a5 = *(*int32)(unsafe.Add(a, _consts[186]))
	if r < a5 {
		goto q
	}
	goto m
n:
	a6 = *(*int32)(unsafe.Add(a, _consts[183]))
	g = a6
	goto a
d:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	ak = Fn24553(m, I)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	a0 = Fn24553(m, o)
	a = m.M
	b = m.StepsLeft
	if uint32(-3-a0) < uint32(ak) {
		goto v
	}
	al = I
	K = J
	L = ak + a0 + 2
	am = o
	N = P
	goto f
e:
	I = H
	J = H
	goto g
w:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[187]))
	if aA == 0 {
		goto x
	}
	aC = aA
y:
	if uint32(az) <= 76 {
		goto z
	}
	aD = 0
A:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[188]))))
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	m.StepsLeft = b - 1
	f = Fn24441(m, bt+56375288, bu)
	a = m.M
	b = m.StepsLeft
	if (c^f)&3 != 0 {
		goto B
	}
	aE = 0
	aF = base.B2i32(d != aE)
	if f&3 == aE {
		goto C
	}
	if d == 0 {
		goto D
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	if aG == 0 {
		goto E
	}
	S = 1
	T = c + S
	v = d - S
	w = 0
	U = f + S
	if base.B2i32(U&3 == w)|base.B2i32(v == w) == w {
		goto F
	}
	h = v
	j = U
	i = T
	p = base.B2i32(v != w)
c:
	if p == 0 {
		aj = i
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bv == 0 {
		goto G
	}
	if uint32(h) < 4 {
		E = h
		af = j
		F = i
		goto i
	}
	ab = h
	C = j
	D = i
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = -2139062144
	if (16843008-ac|ac)&aL != aL {
		aO = ab
		aP = C
		aQ = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	ad = 4
	aM = D + ad
	aN = C + ad
	ae = ab - ad
	if 3 < uint32(ae) {
		ab = ae
		C = aN
		D = aM
		goto H
	}
	E = ae
	af = aN
	F = aM
i:
	if E == 0 {
		aj = F
		goto h
	}
	aO = E
	aP = af
	aQ = F
I:
	ag = aO
	ah = aP
	G = aQ
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	if aR == 0 {
		goto K
	}
	ai = 1
	aS = G + ai
	aT = ag - ai
	if aT != 0 {
		ag = aT
		ah = ah + ai
		G = aS
		goto J
	}
	aj = aS
h:
	k = 0
	l = aj
b:
	if k != 0 {
		goto L
	}
M:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(at+c))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[187]))
	if aW == aU {
		goto N
	}
	aY = aW
O:
	if uint32(aV) <= 76 {
		goto P
	}
	aZ = 0
Q:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[188]))))
	bx = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.StepsLeft = b - 1
	by = Fn24441(m, bw+56375288, bx)
	a = m.M
	b = m.StepsLeft
	H = c
	goto e
j:
	if R != 0 {
		I = R
		J = 0
		goto g
	}
	g = o
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = aw & 255
	if s == 0 {
		g = o
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[189]))
	if bh <= s {
		goto R
	}
	Q = s << 3
	ax = 8388607
	ay = int32(uint32(aw)>>8) & ax
	if ay == ax {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[190])))
	if bm != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	u = Fn24565(m, 128)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bo
	m.StepsLeft = b - 1
	bp = Fn24520(m, u, 128, 8525662, q+-48)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+127)) = uint8(br)
	H = u
	goto e
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au-3) < 4294967287 {
		goto T
	}
	av = 2 - au
U:
	bg = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[192])))
	R = bg
	goto j
r:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, _consts[187]))
	if ap == 0 {
		goto V
	}
	ar = ap
W:
	if uint32(ao) <= 76 {
		goto X
	}
	as = 0
Y:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[188]))))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	be = Fn24441(m, bc+56375288, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn24553(m, be)
	a = m.M
	b = m.StepsLeft
	d = at + 1
	m.StepsLeft = b - 1
	c = Fn24565(m, d)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, _consts[183]))
	g = bf
	goto a
V:
	aq = 74433188
	*(*int32)(unsafe.Add(a, _consts[187])) = aq
	ar = aq
	goto W
X:
	as = ao
	goto Y
T:
	av = 9
	goto U
R:
	m.StepsLeft = b - 1
	t = Fn24565(m, 128)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	m.StepsLeft = b - 1
	bj = Fn24520(m, t, 128, 8419758, q+-32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+127)) = uint8(bl)
	H = t
	goto e
Z:
	bi = *(*int32)(unsafe.Add(a, _consts[183]))
	g = bi
	goto a
k:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	R = bs
	goto j
S:
	bn = *(*int32)(unsafe.Add(a, _consts[183]))
	g = bn
	goto a
x:
	aB = 74433188
	*(*int32)(unsafe.Add(a, _consts[187])) = aB
	aC = aB
	goto y
z:
	aD = az
	goto A
B:
	E = d
	af = f
	F = c
	goto i
C:
	h = d
	j = f
	i = c
	p = aF
	goto c
D:
	h = d
	j = f
	i = c
	p = aF
	goto c
E:
	k = d
	l = c
	goto b
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aH)
	if aH == 0 {
		k = v
		l = T
		goto b
	}
	V = 2
	W = c + V
	x = d - V
	y = 0
	X = f + V
	if base.B2i32(X&3 == y)|base.B2i32(x == y) != y {
		h = x
		j = X
		i = W
		p = base.B2i32(x != y)
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aI)
	if aI == 0 {
		k = x
		l = W
		goto b
	}
	z = 3
	Y = c + z
	A = d - z
	B = 0
	Z = f + z
	if base.B2i32(Z&z == B)|base.B2i32(A == B) != B {
		h = A
		j = Z
		i = Y
		p = base.B2i32(A != B)
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aJ)
	if aJ == 0 {
		k = A
		l = Y
		goto b
	}
	aa = 4
	aK = d - aa
	h = aK
	j = f + aa
	i = c + aa
	p = base.B2i32(aK != 0)
	goto c
G:
	k = h
	l = i
	goto b
K:
	k = ag
	l = G
	goto b
L:
	base.MemoryFill(m, l, int32(0), k)
	goto M
N:
	aX = 74433188
	*(*int32)(unsafe.Add(a, _consts[187])) = aX
	aY = aX
	goto O
P:
	aZ = aV
	goto Q
u:
	al = I
	K = J
	L = ak
	am = 0
	N = 1
	goto f
v:
	m.StepsLeft = b - 1
	Fn24566(m, J)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, _consts[183]))
	g = bz
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	if N != 0 {
		goto ab
	}
	a2 = 9034321
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	if N != 0 {
		goto ad
	}
	a3 = am
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	m.StepsLeft = b - 1
	bB = Fn24520(m, O, a1, 8515028, e)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	m.StepsLeft = b - 1
	Fn24566(m, K)
	a = m.M
	b = m.StepsLeft
	g = O
	goto a
o:
	a1 = L + 1
	m.StepsLeft = b - 1
	O = Fn24565(m, a1)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto aa
	}
	goto p
ab:
	a2 = 9076928
	goto ac
ad:
	a3 = 9076928
	goto ae
}
func Fn24448(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if 1072693248 <= uint32(e) {
		goto a
	}
	if uint32(e) <= 1071644671 {
		goto b
	}
	if d < 0 {
		goto c
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
d:
	return o
a:
	if base.I32_wrap_i64(d)|(e-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	if 0 <= d {
		goto e
	}
	h = float64(3.141592653589793)
f:
	return h
e:
	h = float64(0)
	goto f
b:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto d
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
}
func Fn24721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, D, c, E, F, G, H, n, y, I, J, K, L, i, d, N int32
	var O, P, Q, R, S, z, T, o, e, U, V, f, W, A, g, X int32
	var Y, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, q, r, s, aq, ar, t, j, as, at, B, au, av, u int32
	var aw, h, ax, C, ay, k, l, v, az, aA, w, aB, aC, aD, aE, aF int32
	_ = ah
	x = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(x)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 36
	m.StepsLeft = b - 1
	F = Fn728(m, E, 8807498, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto d
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	L = m.G0
	i = L - 1024
	m.G0 = i
	m.StepsLeft = b - 1
	d = Fn17002(m, H)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8613536, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = i + 1024
	goto e
h:
	if l2 == 0 {
		o = x
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	if Q != y {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	z = Fn3212(m, n, 8808670, 8, 0, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		o = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if O&1 != 0 {
		goto h
	}
	goto g
c:
	m.StepsLeft = b - 1
	e = Fn17012(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn5032(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn5032(m, A&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	m.StepsLeft = b - 1
	Fn17016(m, f, d, e, I, J)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn17017(m, g+16, d, e, f, n, y)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	q = f
	r = f
	s = ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto m
	}
	j = g + 16
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn17017(m, j, d, e, f, j, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if B != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17013(m, d, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if K != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	h = Fn5035(m, u, 2, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u << 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = C
	l = j
	v = ay
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aD<<1))) = uint8(aE)
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
i:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8501023, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, e, f, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p = Fn3178(m, o, i, 1024)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < p {
		goto t
	}
	m.StepsLeft = b - 1
	ah = Fn3172(m, o, 3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= p {
		goto u
	}
	m.StepsLeft = b - 1
	Fn17013(m, d, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, e, i, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto s
u:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, g+16, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto k
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = aq ^ 106
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ar)
	t = 1
	q = q + t
	r = r + t
	s = s - t
	goto l
n:
	base.MemoryFill(m, f, int32(0), B)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(aw)
	goto b
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[194]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aA)
	w = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[194]))))
	*(*uint8)(unsafe.Add(a, uint32(k+w))) = uint8(aC)
	k = k + 2
	l = l + w
	v = v - w
	goto q
}
