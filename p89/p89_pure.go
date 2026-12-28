package p89

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p83"
	"math"
	"unsafe"
)

func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, P, c, n, Q, o, R, S, w, x, T, g, y, U, V, d int32
	var W, h, X, Y, Z, aa, ab, p, z, A, B, ac, ad, i, q, ae int32
	var af, C, ag, ah, D, E, F, r, s, t, u, ai, e, aj, G, ak int32
	var H, al, I, am, an, J, j, ao, ap, aq, K, ar, f, as, at, au int32
	var av, aw, ax, ay, az, L, aA, N, aB, aC, k, aD, v, aE, O, aF int32
	var aG int32
	var aH, aI int64
	_ = ax
	l = 0
	P = m.G0
	c = P - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967292 {
		goto j
	}
	o = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto k
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn9628(m, o, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		g = x
		goto e
	}
	r = 9
	s = o
	t = w
	u = 4
f:
	m.StepsLeft = b - 1
	Fn9611(m, r, t, 0, u, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(aj-8)))
	if G == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	H = Fn1096(m, G, g+16, ak, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an&64 != 0 {
		goto n
	}
	J = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	m.StepsLeft = b - 1
	j = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	aH = *(*int64)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	m.StepsLeft = b - 1
	f = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	ax = Fn10203(m, H, c+80, l1, aw, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+89)))
	if az == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aA - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn12032(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aD != 10 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if O&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn12033(m, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	r = F
	s = D
	t = E
	u = 0
	goto f
j:
	m.StepsLeft = b - 1
	Fn9610(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		D = l
		E = l
		F = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	y = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 10 {
		goto u
	}
	d = y
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W != 7 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(X) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn11462(m, h)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aa&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab - 1
d:
	if n == 2 {
		goto w
	}
	p = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 6 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	i = ad
i:
	if n != 4 {
		e = i
		goto c
	}
	q = l0 + 96
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ae == 4 {
		goto y
	}
	C = 4
	m.StepsLeft = b - 1
	ag = Fn9635(m, q, c+12, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		e = i
		goto c
	}
	D = q
	E = C
	F = 9
	goto h
k:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	g = S
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	d = V + 8
	goto v
w:
	e = 0
	goto c
x:
	if z == 1 {
		i = 0
		goto i
	}
	A = 3
	m.StepsLeft = b - 1
	B = Fn9628(m, p, A)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B != 0 {
		i = B
		goto i
	}
	r = 9
	s = p
	t = A
	u = 5
	goto f
y:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	e = i
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	I = 0
	m.StepsLeft = b - 1
	Fn9110(m, I, 1, 8999826, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	J = 6
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq&64 != 0 {
		goto z
	}
	K = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	goto q
z:
	K = 6
	goto A
r:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	goto b
s:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
	goto t
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, x, aL, y, aM, aN, aa, ab, aO, ac, ad, z, aP, n, ae, af int32
	var ag, aQ, e, A, B, ah, ai, aj, aR, o, p, q, r, aS, aT, c int32
	var g, aU, ak, aV, al, am, s, an, C, h, ao, D, E, F, G, aW int32
	var aX, ap, aq, H, ar, as, I, J, K, L, aY, aZ, at, au, N, av int32
	var aw, O, P, Q, R, a0, a1, ax, ay, S, a2, w, az, aA, T, U int32
	var V, W, a3, a4, aB, aC, X, aD, a5, aE, i, j, k, l, f, d int32
	var a6, a7, a8, a9, ba, bb, bc, t, Y, aF, bd, aG, be, bf, aH, bg int32
	var bh, bi, bj, bk, bl, u, Z, aI, bm, aJ, bn, bo, bp, bq, br, aK int32
	_ = a7
	v = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(x-5) <= 4294967292 {
		goto s
	}
	y = l0 + 48
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aM == 6 {
		goto t
	}
	aa = 1
	m.StepsLeft = a - 1
	ab = Fn9628(m, y, aa)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		ac = ab
		goto f
	}
	o = 4
	p = y
	q = aa
	r = 9
c:
	m.StepsLeft = a - 1
	Fn9611(m, r, q, 0, o, p)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return aK
b:
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn1410(m, d, ac)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1406(m, d, i)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(b, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(b, uint32(n)+16))
	bc = *(*int32)(unsafe.Add(b, uint32(n)+20))
	t = bb
	Y = bc
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y != 0 {
		goto v
	}
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1403(m, d, 8863151, 7)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(b, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(b, uint32(f)+20))
	u = bk
	Z = bl
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z == 0 {
		goto i
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(u+8))))
	if aI == 0 {
		goto j
	}
	if aI == 10 {
		goto x
	}
	aJ = u
y:
	m.StepsLeft = a - 1
	bn = Fn1461(m, d, aJ)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn592(m, d)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto g
z:
	aE = 1
	i = al
	j = v
	k = aE
	l = aE
	f = v
	goto b
k:
	am = 0
	s = base.B2i32(e == am)
	if c == am {
		goto A
	}
	an = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if an != 3 {
		w = an
		goto e
	}
	C = 0
	h = c + 16
	ao = 8887570
	if h == ao {
		goto B
	}
	D = h
	E = ao
	F = 3
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto D
	}
	G = 1
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(aX)+uint32(_consts[0]))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(aW)+uint32(_consts[0]))))
	if ap == aq {
		D = D + G
		E = E + G
		F = F - G
		goto C
	}
	H = ap - aq
l:
	if H == 0 {
		i = g
		j = c
		k = C
		l = s
		f = e
		goto b
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ar != 3 {
		w = ar
		goto e
	}
	as = 8885494
	if h == as {
		goto E
	}
	I = h
	J = as
	K = 3
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == 0 {
		goto G
	}
	L = 1
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(aZ)+uint32(_consts[0]))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(aY)+uint32(_consts[0]))))
	if at == au {
		I = I + L
		J = J + L
		K = K - L
		goto F
	}
	N = at - au
m:
	if N == 0 {
		i = g
		j = c
		k = C
		l = s
		f = e
		goto b
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if av != 3 {
		w = av
		goto e
	}
	aw = 8844712
	if h == aw {
		goto H
	}
	O = h
	P = aw
	Q = 3
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto J
	}
	R = 1
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[0]))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(a0)+uint32(_consts[0]))))
	if ax == ay {
		O = O + R
		P = P + R
		Q = Q - R
		goto I
	}
	S = ax - ay
n:
	if S == 0 {
		i = g
		j = c
		k = C
		l = s
		f = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = a2
e:
	if w != 5 {
		goto o
	}
	az = c + 16
	aA = 8849290
	if az == aA {
		goto K
	}
	T = az
	U = aA
	V = 5
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 0 {
		goto M
	}
	W = 1
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(a4)+uint32(_consts[0]))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(a3)+uint32(_consts[0]))))
	if aB == aC {
		T = T + W
		U = U + W
		V = V - W
		goto L
	}
	X = aB - aC
p:
	if X != 0 {
		goto o
	}
	i = g
	j = c
	k = 0
	l = s
	f = e
	goto b
N:
	al = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if al != 0 {
		goto z
	}
	goto g
d:
	g = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if g == 0 {
		aK = A
		goto h
	}
	if e == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if aU == g {
		goto k
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn9110(m, ak, 2, 9052634, ak)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
O:
	aT = *(*int32)(unsafe.Add(b, uint32(B)))
	c = aT
	goto d
s:
	m.StepsLeft = a - 1
	Fn9610(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		o = 0
		p = v
		q = v
		r = 1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	ad = l0 - -64
	z = 9
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aP != 7 {
		goto P
	}
	n = *(*int32)(unsafe.Add(b, uint32(ad)))
	if x == 2 {
		goto N
	}
	ae = l0 + 80
	af = 7
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ag != af {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(ae)))
	e = aQ
R:
	A = 0
	if x != 4 {
		c = A
		goto d
	}
	B = l0 + 96
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if ah == 6 {
		goto O
	}
	if ah == 1 {
		c = A
		goto d
	}
	ai = 4
	m.StepsLeft = a - 1
	aj = Fn9628(m, B, ai)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aj != 0 {
		c = aj
		goto d
	}
	o = 5
	p = B
	q = ai
	r = z
	goto c
t:
	aN = *(*int32)(unsafe.Add(b, uint32(y)))
	ac = aN
	goto f
P:
	o = 6
	p = ad
	q = 2
	r = z
	goto c
Q:
	if ag == 1 {
		e = 0
		goto R
	}
	o = af
	p = ae
	q = 3
	r = z
	goto c
A:
	i = g
	j = 0
	k = 1
	l = s
	f = e
	goto b
B:
	H = 0
	goto l
D:
	H = 0
	goto l
E:
	N = 0
	goto m
G:
	N = 0
	goto m
H:
	S = 0
	goto n
J:
	S = 0
	goto n
o:
	aD = 0
	m.StepsLeft = a - 1
	Fn9110(m, aD, 2, 9038217, aD)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
K:
	X = 0
	goto p
M:
	X = 0
	goto p
v:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(t+8))))
	if aF == 0 {
		goto q
	}
	if aF == 10 {
		goto S
	}
	aG = t
T:
	m.StepsLeft = a - 1
	be = Fn1409(m, d, aG)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto q
	}
	aH = 0
	m.StepsLeft = a - 1
	Fn9110(m, aH, 2, 9051808, aH)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1404(m, d, 1)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
q:
	t = t + (ba<<1&8 ^ 24)
	Y = Y - 1
	goto u
S:
	bd = *(*int32)(unsafe.Add(b, uint32(t)))
	aG = bd + 8
	goto T
i:
	if k == 0 {
		goto U
	}
r:
	aK = d
	goto h
j:
	u = u + (bj<<1&8 ^ 24)
	Z = Z - 1
	goto w
x:
	bm = *(*int32)(unsafe.Add(b, uint32(u)))
	aJ = bm + 8
	goto y
U:
	m.StepsLeft = a - 1
	Fn1403(m, d, 8907918, 9)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1405(m, d, j)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, bf, q, au, bg, x, bh, bi, av, aw, bj, ax, y, bk, bl, ay int32
	var az, bm, aA, aB, aC, aD, r, bn, bo, d, aE, z, l, n, f, e int32
	var bp, bq, k, aF, aG, aH, s, aI, A, B, C, D, br, bs, aJ, aK int32
	var E, bt, bu, aL, aM, F, G, H, I, bv, bw, aN, aO, J, bx, by int32
	var bz, t, aP, aQ, K, L, N, O, bA, bB, aR, aS, P, bC, bD, bE int32
	var bF, bG, aT, aU, aV, Q, R, S, T, bH, bI, aW, aX, U, bJ, bK int32
	var bL, V, aY, aZ, a0, W, X, Y, Z, bM, bN, a1, a2, aa, ab, a3 int32
	var a4, a5, ac, ad, ae, af, bO, bP, a6, a7, ag, a8, bQ, ah, ai, a9 int32
	var ba, aj, ak, al, am, bR, bS, bb, bc, an, g, h, i, j, u, v int32
	var p, w, o, bT, bU, bV, bW, bX, ao, bY, bZ, b0, b1, b2, b3, b4 int32
	var bd, be, ap, aq, ar, as, b5, at int32
	_ = bU
	c = 0
	bf = m.G0
	q = bf - 16
	m.G0 = q
	au = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if au&-2 != 2 {
		goto r
	}
	x = l0 + 48
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bh == 6 {
		goto s
	}
	av = 1
	m.StepsLeft = a - 1
	aw = Fn9628(m, x, av)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aw == 0 {
		bd = x
		be = av
		goto f
	}
	ax = aw
t:
	y = l0 - -64
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bk == 6 {
		goto u
	}
	ay = 2
	m.StepsLeft = a - 1
	az = Fn9628(m, y, ay)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if az == 0 {
		bd = y
		be = ay
		goto f
	}
	aA = az
v:
	if au == 2 {
		u = c
		v = c
		p = c
		w = c
		goto c
	}
	aB = l0 + 80
	aC = 7
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aD != aC {
		goto w
	}
	r = *(*int32)(unsafe.Add(b, uint32(aB)))
	if r == 0 {
		u = c
		v = c
		p = c
		w = c
		goto c
	}
	bn = *(*int32)(unsafe.Add(b, uint32(r)+20))
	bo = *(*int32)(unsafe.Add(b, uint32(r)+16))
	d = bo
	aE = 0
	z = bn
	l = c
	n = c
	f = c
	e = c
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		u = l
		v = n
		p = f
		w = e
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(r)+8)))
	if bp&4 != 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(b, uint32(d)+20))
	k = bq
	aF = d + 24
z:
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if aG == 0 {
		g = l
		h = n
		i = f
		j = e
		goto b
	}
	if k != 0 {
		goto A
	}
	if aG != 6 {
		g = l
		h = n
		i = f
		j = e
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	aY = *(*int32)(unsafe.Add(b, uint32(V)+12))
	if aY != 3 {
		ah = V
		ai = aY
		goto g
	}
	aZ = V + 16
	a0 = 8886071
	if aZ == a0 {
		goto B
	}
	W = aZ
	X = a0
	Y = 3
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 0 {
		goto D
	}
	Z = 1
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(bN)+uint32(_consts[0]))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(bM)+uint32(_consts[0]))))
	if a1 == a2 {
		W = W + Z
		X = X + Z
		Y = Y - Z
		goto C
	}
	aa = a1 - a2
h:
	if aa == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)))
	a3 = *(*int32)(unsafe.Add(b, uint32(ab)+12))
	if a3 != 3 {
		ah = ab
		ai = a3
		goto g
	}
	a4 = ab + 16
	a5 = 8844278
	if a4 == a5 {
		goto F
	}
	ac = a4
	ad = a5
	ae = 3
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae == 0 {
		goto H
	}
	af = 1
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(bP)+uint32(_consts[0]))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+uint32(_consts[0]))))
	if a6 == a7 {
		ac = ac + af
		ad = ad + af
		ae = ae - af
		goto G
	}
	ag = a6 - a7
i:
	if ag == 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(d)))
	bQ = *(*int32)(unsafe.Add(b, uint32(a8)+12))
	ah = a8
	ai = bQ
g:
	if ai != 12 {
		g = l
		h = n
		i = f
		j = e
		goto b
	}
	a9 = ah + 16
	ba = 8886062
	if a9 == ba {
		goto J
	}
	aj = a9
	ak = ba
	al = 12
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if al == 0 {
		goto L
	}
	am = 1
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(bS)+uint32(_consts[0]))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(bR)+uint32(_consts[0]))))
	if bb == bc {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto K
	}
	an = bb - bc
j:
	g = l
	h = n
	i = f
	j = base.B2i32(an == 0) | e
b:
	d = aF
	aE = k
	z = z - 1
	l = g
	n = h
	f = i
	e = j
	goto x
d:
	m.G0 = q + 16
	m.StepsLeft = a
	return at
e:
	m.StepsLeft = a - 1
	Fn9611(m, as, ar, 0, ap, aq)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	at = c
	goto d
r:
	m.StepsLeft = a - 1
	Fn9610(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg == 0 {
		ap = 0
		aq = c
		ar = c
		as = 1
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	ap = 4
	aq = bd
	ar = be
	as = 9
	goto e
s:
	bi = *(*int32)(unsafe.Add(b, uint32(x)))
	ax = bi
	goto t
u:
	bl = *(*int32)(unsafe.Add(b, uint32(y)))
	aA = bl
	goto v
c:
	m.StepsLeft = a - 1
	o = Fn1402(m, l2, 8869548, 3)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bU = Fn1410(m, o, ax)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bW = Fn1410(m, o, aA)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto M
	}
	if u&1 != 0 {
		goto N
	}
O:
	if v&1 != 0 {
		goto P
	}
Q:
	if w&1 != 0 {
		goto R
	}
S:
	if p != 0 {
		goto T
	}
k:
	at = o
	goto d
w:
	if aD == 1 {
		u = c
		v = c
		p = c
		w = c
		goto c
	}
	ap = aC
	aq = aB
	ar = 3
	as = 9
	goto e
y:
	k = aE
	aF = d + 16
	goto z
A:
	aH = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if aH != 3 {
		t = aH
		goto l
	}
	s = k + 16
	aI = 8886071
	if s == aI {
		goto U
	}
	A = s
	B = aI
	C = 3
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		goto W
	}
	D = 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(bs)+uint32(_consts[0]))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(br)+uint32(_consts[0]))))
	if aJ == aK {
		A = A + D
		B = B + D
		C = C - D
		goto V
	}
	E = aJ - aK
m:
	if E == 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if aL != 3 {
		t = aL
		goto l
	}
	aM = 8844278
	if s == aM {
		goto Y
	}
	F = s
	G = aM
	H = 3
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == 0 {
		goto aa
	}
	I = 1
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(bw)+uint32(_consts[0]))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(bv)+uint32(_consts[0]))))
	if aN == aO {
		F = F + I
		G = G + I
		H = H - I
		goto Z
	}
	J = aN - aO
n:
	if J == 0 {
		goto ab
	}
	bz = *(*int32)(unsafe.Add(b, uint32(k)+12))
	t = bz
l:
	if t == 11 {
		goto ac
	}
	aT = t
ad:
	if aT != 12 {
		goto o
	}
	aU = k + 16
	aV = 8886062
	if aU == aV {
		goto ae
	}
	Q = aU
	R = aV
	S = 12
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S == 0 {
		goto ag
	}
	T = 1
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(bI)+uint32(_consts[0]))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(bH)+uint32(_consts[0]))))
	if aW == aX {
		Q = Q + T
		R = R + T
		S = S - T
		goto af
	}
	U = aW - aX
p:
	if U != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	bJ = Fn11880(m, d)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = l
	h = n
	i = f
	j = bJ
	goto b
U:
	E = 0
	goto m
W:
	E = 0
	goto m
X:
	m.StepsLeft = a - 1
	bt = Fn11880(m, d)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = 0
	h = bt
	i = f
	j = e
	goto b
Y:
	J = 0
	goto n
aa:
	J = 0
	goto n
ab:
	m.StepsLeft = a - 1
	bx = Fn11880(m, d)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = bx
	h = 0
	i = f
	j = e
	goto b
o:
	*(*int32)(unsafe.Add(b, uint32(q))) = k + 16
	m.StepsLeft = a - 1
	Fn9110(m, 0, 2, 9031749, q)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = l
	h = n
	i = f
	j = e
	goto b
ac:
	aP = k + 16
	aQ = 8886050
	if aP == aQ {
		goto ah
	}
	K = aP
	L = aQ
	N = 11
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N == 0 {
		goto aj
	}
	O = 1
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(bB)+uint32(_consts[0]))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[0]))))
	if aR == aS {
		K = K + O
		L = L + O
		N = N - O
		goto ai
	}
	P = aR - aS
q:
	if P == 0 {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(b, uint32(k)+12))
	aT = bG
	goto ad
ah:
	P = 0
	goto q
aj:
	P = 0
	goto q
ak:
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if bC == 4 {
		goto al
	}
	m.StepsLeft = a - 1
	bE = Fn11853(m, d, 0)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = l
	h = n
	i = bE
	j = e
	goto b
al:
	bD = *(*int32)(unsafe.Add(b, uint32(d)))
	g = l
	h = n
	i = bD
	j = e
	goto b
ae:
	U = 0
	goto p
ag:
	U = 0
	goto p
B:
	aa = 0
	goto h
D:
	aa = 0
	goto h
E:
	g = 0
	h = 1
	i = f
	j = e
	goto b
F:
	ag = 0
	goto i
H:
	ag = 0
	goto i
I:
	g = 1
	h = 0
	i = f
	j = e
	goto b
J:
	an = 0
	goto j
L:
	an = 0
	goto j
M:
	ao = 0
	m.StepsLeft = a - 1
	Fn9110(m, ao, 2, 9051808, ao)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1404(m, o, 1)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	at = ao
	goto d
N:
	m.StepsLeft = a - 1
	Fn1403(m, o, 8844278, 3)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = a - 1
	Fn1403(m, o, 8886071, 3)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = a - 1
	Fn1403(m, o, 8886062, 12)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = a - 1
	Fn1403(m, o, 8886050, 11)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1406(m, o, p)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, S, d, k, p, q, r, s, T, U, t, G, e, u, g, H int32
	var l, V, h, I, W, i, J, X, Y, K, L, Z, aa, n, v, w int32
	var j, o, ab, ac, c, x, f, y, z, ad, ae, A, N, B, C, af int32
	var D, E, O, ag int32
	var P, ah, ai, Q, R float64
	var aj, ak, al, am, an, ao, ap, aq, ar int64
	F = 0
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	k = F
	p = l4 + 4
	q = l6 - 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l6 == k {
		goto f
	}
	r = q
	s = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l4+k<<2)))
		U = *(*int32)(unsafe.Add(a, uint32(s)))
		m.StepsLeft = b - 1
		Fn1687(m, l0, l1, l2, T, U, l9, l5, d+28)
		a = m.M
		b = m.StepsLeft
		r = r - 1
		s = s + 4
		goto g
	}
	k = k + 1
	p = p + 4
	q = q - 1
	goto e
f:
	t = l6
	G = 1
	P = float64(0)
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = t
	u = t<<2 - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) < uint32(e) {
		goto j
	}
	m.G0 = d + 32
	m.StepsLeft = b
	return e
k:
	e = e - N
	u = u - 4
	goto i
j:
	ah = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	if base.F64_le(P, ah) != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = 1040
	l = l0 + g*H
	V = *(*int32)(unsafe.Add(a, uint32(l)+1024))
	h = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	I = l0 + h*H
	W = *(*int32)(unsafe.Add(a, uint32(I)+1024))
	*(*int32)(unsafe.Add(a, uint32(l)+1024)) = V + W
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 1024 {
		goto n
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	*(*float64)(unsafe.Add(a, uint32(l)+1032)) = ai
	K = 2
	L = l2 + g<<(uint(K)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2+h<<(uint(K)%32))))
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + aa
	n = l3
	v = l7
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == ag {
		goto q
	}
r:
	n = n + 4
	v = v - 1
	goto o
l:
	t = e
	G = l8
	P = float64(1e+99)
	goto h
n:
	J = i + l
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = *(*int32)(unsafe.Add(a, uint32(i+I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = X + Y
	i = i + 4
	goto m
p:
	w = e
	j = l4
	o = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != h {
		goto t
	}
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, j, j+4, o)
b:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = l5
	x = ac
	f = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	N = 1
	B = N
	C = l4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn1687(m, l0, l1, l2, g, af, l9, l5, d+28)
	a = m.M
	b = m.StepsLeft
	B = B + 1
	C = C + 4
	goto w
t:
	O = 4
	w = w - 1
	j = j + O
	o = o - O
	goto s
a:
	c = c + 24
	x = x - 1
	f = E
	goto u
c:
	E = f + 1
	goto a
d:
	D = l5 + f*24
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ar
	goto c
v:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == g {
		E = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if base.B2i32(z == h)|base.B2i32(h == y)|base.B2i32(z == g) != 0 {
		E = f
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	R = *(*float64)(unsafe.Add(a, uint32(c+16)))
	if base.F64_ne(Q, R) != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(ad-ae) <= uint32(z-y) {
		goto d
	}
y:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = ao
	A = l5 + f*24
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(A))) = aj
	goto c
x:
	if base.F64_gt(Q, R) != 0 {
		goto y
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	goto r
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, S, d, k, p, q, r, s, T, U, t, G, e, u, g, H int32
	var l, V, h, I, W, i, J, X, Y, K, L, Z, aa, n, v, w int32
	var j, o, ab, ac, c, x, f, y, z, ad, ae, A, N, B, C, af int32
	var D, E, O, ag int32
	var P, ah, ai, Q, R float64
	var aj, ak, al, am, an, ao, ap, aq, ar int64
	F = 0
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	k = F
	p = l4 + 4
	q = l6 - 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l6 == k {
		goto f
	}
	r = q
	s = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l4+k<<2)))
		U = *(*int32)(unsafe.Add(a, uint32(s)))
		m.StepsLeft = b - 1
		Fn1690(m, l0, l1, l2, T, U, l9, l5, d+28)
		a = m.M
		b = m.StepsLeft
		r = r - 1
		s = s + 4
		goto g
	}
	k = k + 1
	p = p + 4
	q = q - 1
	goto e
f:
	t = l6
	G = 1
	P = float64(0)
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = t
	u = t<<2 - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) < uint32(e) {
		goto j
	}
	m.G0 = d + 32
	m.StepsLeft = b
	return e
k:
	e = e - N
	u = u - 4
	goto i
j:
	ah = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	if base.F64_le(P, ah) != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = 2832
	l = l0 + g*H
	V = *(*int32)(unsafe.Add(a, uint32(l)+2816))
	h = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	I = l0 + h*H
	W = *(*int32)(unsafe.Add(a, uint32(I)+2816))
	*(*int32)(unsafe.Add(a, uint32(l)+2816)) = V + W
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 2816 {
		goto n
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	*(*float64)(unsafe.Add(a, uint32(l)+2824)) = ai
	K = 2
	L = l2 + g<<(uint(K)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2+h<<(uint(K)%32))))
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + aa
	n = l3
	v = l7
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == ag {
		goto q
	}
r:
	n = n + 4
	v = v - 1
	goto o
l:
	t = e
	G = l8
	P = float64(1e+99)
	goto h
n:
	J = i + l
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = *(*int32)(unsafe.Add(a, uint32(i+I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = X + Y
	i = i + 4
	goto m
p:
	w = e
	j = l4
	o = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != h {
		goto t
	}
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, j, j+4, o)
b:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = l5
	x = ac
	f = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	N = 1
	B = N
	C = l4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn1690(m, l0, l1, l2, g, af, l9, l5, d+28)
	a = m.M
	b = m.StepsLeft
	B = B + 1
	C = C + 4
	goto w
t:
	O = 4
	w = w - 1
	j = j + O
	o = o - O
	goto s
a:
	c = c + 24
	x = x - 1
	f = E
	goto u
c:
	E = f + 1
	goto a
d:
	D = l5 + f*24
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ar
	goto c
v:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == g {
		E = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if base.B2i32(z == h)|base.B2i32(h == y)|base.B2i32(z == g) != 0 {
		E = f
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	R = *(*float64)(unsafe.Add(a, uint32(c+16)))
	if base.F64_ne(Q, R) != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(ad-ae) <= uint32(z-y) {
		goto d
	}
y:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = ao
	A = l5 + f*24
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(A))) = aj
	goto c
x:
	if base.F64_gt(Q, R) != 0 {
		goto y
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	goto r
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, S, d, k, p, q, r, s, T, U, t, G, e, u, g, H int32
	var l, V, h, I, W, i, J, X, Y, K, L, Z, aa, n, v, w int32
	var j, o, ab, ac, c, x, f, y, z, ad, ae, A, N, B, C, af int32
	var D, E, O, ag int32
	var P, ah, ai, Q, R float64
	var aj, ak, al, am, an, ao, ap, aq, ar int64
	F = 0
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	k = F
	p = l4 + 4
	q = l6 - 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l6 == k {
		goto f
	}
	r = q
	s = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l4+k<<2)))
		U = *(*int32)(unsafe.Add(a, uint32(s)))
		m.StepsLeft = b - 1
		Fn1693(m, l0, l1, l2, T, U, l9, l5, d+28)
		a = m.M
		b = m.StepsLeft
		r = r - 1
		s = s + 4
		goto g
	}
	k = k + 1
	p = p + 4
	q = q - 1
	goto e
f:
	t = l6
	G = 1
	P = float64(0)
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = t
	u = t<<2 - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) < uint32(e) {
		goto j
	}
	m.G0 = d + 32
	m.StepsLeft = b
	return e
k:
	e = e - N
	u = u - 4
	goto i
j:
	ah = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	if base.F64_le(P, ah) != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = 2192
	l = l0 + g*H
	V = *(*int32)(unsafe.Add(a, uint32(l)+2176))
	h = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	I = l0 + h*H
	W = *(*int32)(unsafe.Add(a, uint32(I)+2176))
	*(*int32)(unsafe.Add(a, uint32(l)+2176)) = V + W
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 2176 {
		goto n
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	*(*float64)(unsafe.Add(a, uint32(l)+2184)) = ai
	K = 2
	L = l2 + g<<(uint(K)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2+h<<(uint(K)%32))))
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + aa
	n = l3
	v = l7
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == ag {
		goto q
	}
r:
	n = n + 4
	v = v - 1
	goto o
l:
	t = e
	G = l8
	P = float64(1e+99)
	goto h
n:
	J = i + l
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = *(*int32)(unsafe.Add(a, uint32(i+I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = X + Y
	i = i + 4
	goto m
p:
	w = e
	j = l4
	o = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != h {
		goto t
	}
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, j, j+4, o)
b:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = l5
	x = ac
	f = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	N = 1
	B = N
	C = l4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn1693(m, l0, l1, l2, g, af, l9, l5, d+28)
	a = m.M
	b = m.StepsLeft
	B = B + 1
	C = C + 4
	goto w
t:
	O = 4
	w = w - 1
	j = j + O
	o = o - O
	goto s
a:
	c = c + 24
	x = x - 1
	f = E
	goto u
c:
	E = f + 1
	goto a
d:
	D = l5 + f*24
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ar
	goto c
v:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == g {
		E = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if base.B2i32(z == h)|base.B2i32(h == y)|base.B2i32(z == g) != 0 {
		E = f
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	R = *(*float64)(unsafe.Add(a, uint32(c+16)))
	if base.F64_ne(Q, R) != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(ad-ae) <= uint32(z-y) {
		goto d
	}
y:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = ao
	A = l5 + f*24
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(A))) = aj
	goto c
x:
	if base.F64_gt(Q, R) != 0 {
		goto y
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	goto r
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var k, s, c, t, u, v, w, x, y, z, at, V, W, au, av, A int32
	var X, B, i, Y, f, l, Z, aw, aa, ab, C, ac, n, g, ad, D int32
	var j, E, ae, d, F, af, ax, ag, ah, ai, o, p, h, G, aj, H int32
	var I, ay, J, K, L, ak, N, O, az, P, al, aA, aB, am, an, aC int32
	var Q, R, e, S, ao, ap, aD, aE, q, r, aq, ar int32
	var T, aF, U, aG, as int64
	k = 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = l1
	c = 0
	t = l3 + 16
	u = 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = s
	w = l0 - 4 + s<<2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto i
	}
	x = v - 1
	y = *(*int32)(unsafe.Add(b, uint32(w)))
	if y == 0 {
		v = x
		w = w - 4
		goto h
	}
	z = l3 + c<<3
	*(*uint16)(unsafe.Add(b, uint32(z)+6)) = uint16(x)
	at = 65535
	*(*uint16)(unsafe.Add(b, uint32(z)+4)) = uint16(at)
	if uint32(k) < uint32(y) {
		goto j
	}
	V = k
k:
	*(*int32)(unsafe.Add(b, uint32(z))) = V
	W = 1
	s = x
	c = c + W
	t = t + 8
	u = u - W
	goto g
l:
	m.StepsLeft = a
	return
i:
	if c == 1 {
		goto m
	}
	if uint32(c) <= 12 {
		goto n
	}
	if uint32(c) < 57 {
		goto o
	}
	ac = 0
p:
	n = ac
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 6 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(n<<2)+uint32(_consts[1])))
	if uint32(g) < uint32(c) {
		goto r
	}
	ad = g
s:
	D = g << 3
	j = g
	E = l3
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != ad {
		goto u
	}
	n = n + 1
	goto q
j:
	V = y
	goto k
m:
	au = int32(*(*int16)(unsafe.Add(b, uint32(l3)+6)))
	av = 1
	*(*uint8)(unsafe.Add(b, uint32(l4+au))) = uint8(av)
	m.StepsLeft = a
	return
b:
	ag = 3
	as = -1
	*(*int64)(unsafe.Add(b, uint32(l3+c<<(uint(ag)%32)))) = as
	ah = 1
	ai = c + ah
	*(*int64)(unsafe.Add(b, uint32(l3+ai<<(uint(ag)%32)))) = as
	o = ai
	p = 0
	h = t
	G = u
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G != 0 {
		goto w
	}
	an = 1
	aC = m.G0
	Q = aC + -64
	*(*int32)(unsafe.Add(b, uint32(Q))) = -1
	R = c<<(uint(ah)%32) - an
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = l3 + R<<3
	ao = int32(*(*int16)(unsafe.Add(b, uint32(S)+4)))
	if 0 <= ao {
		goto x
	}
	aE = int32(*(*int16)(unsafe.Add(b, uint32(S)+6)))
	*(*uint8)(unsafe.Add(b, uint32(l4+aE))) = uint8(e)
	q = Q + e<<2
	r = e
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r < 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(b, uint32(q)))
	if aq == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = -1
	R = aq
	e = r
	goto c
n:
	A = 1
	if uint32(c) <= uint32(A) {
		goto B
	}
	X = c
C:
	B = l3
	i = A
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == X {
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(l3+i<<3)))
	Y = base.I32_wrap_i64(T)
	f = B
	l = i
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	if Y != Z {
		goto F
	}
	aw = int32(*(*int16)(unsafe.Add(b, uint32(f+6))))
	if base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(T)>>48))) <= aw {
		C = l
		goto d
	}
G:
	aa = 8
	aF = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(f+aa))) = aF
	ab = l - 1
	if ab != 0 {
		f = f - aa
		l = ab
		goto E
	}
	C = 0
d:
	*(*int64)(unsafe.Add(b, uint32(l3+C<<3))) = T
	B = B + 8
	i = i + 1
	goto D
B:
	X = A
	goto C
F:
	if uint32(Y) < uint32(Z) {
		goto G
	}
	C = l
	goto d
o:
	ac = 2
	goto p
r:
	ad = c
	goto s
a:
	*(*int64)(unsafe.Add(b, uint32(d+D))) = U
	j = j + 1
	E = E + 8
	goto t
u:
	U = *(*int64)(unsafe.Add(b, uint32(l3+j<<3)))
	ae = base.I32_wrap_i64(U)
	d = E
	F = j
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) < uint32(g) {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)))
	if ae != af {
		goto I
	}
	ax = int32(*(*int16)(unsafe.Add(b, uint32(d+6))))
	if base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(U)>>48))) <= ax {
		goto a
	}
J:
	aG = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(d+D))) = aG
	d = d + (0 - D)
	F = F - g
	goto H
I:
	if uint32(ae) < uint32(af) {
		goto J
	}
	goto a
w:
	aj = 3
	H = *(*int32)(unsafe.Add(b, uint32(l3+p<<(uint(aj)%32))))
	I = *(*int32)(unsafe.Add(b, uint32(l3+o<<(uint(aj)%32))))
	ay = base.B2i32(uint32(H) <= uint32(I))
	if uint32(H) <= uint32(I) {
		goto K
	}
	J = o
L:
	*(*uint16)(unsafe.Add(b, uint32(h-4))) = uint16(J)
	K = p + ay
	L = o + base.B2i32(uint32(I) < uint32(H))
	ak = 3
	N = *(*int32)(unsafe.Add(b, uint32(l3+K<<(uint(ak)%32))))
	O = *(*int32)(unsafe.Add(b, uint32(l3+L<<(uint(ak)%32))))
	az = base.B2i32(uint32(N) <= uint32(O))
	if uint32(N) <= uint32(O) {
		goto M
	}
	P = L
N:
	*(*uint16)(unsafe.Add(b, uint32(h-2))) = uint16(P)
	al = 3
	aA = *(*int32)(unsafe.Add(b, uint32(l3+P<<(uint(al)%32))))
	aB = *(*int32)(unsafe.Add(b, uint32(l3+J<<(uint(al)%32))))
	*(*int64)(unsafe.Add(b, uint32(h))) = -1
	am = 8
	*(*int32)(unsafe.Add(b, uint32(h-am))) = aB + aA
	o = L + base.B2i32(uint32(O) < uint32(N))
	p = K + az
	h = h + am
	G = G + 1
	goto v
K:
	J = p
	goto L
M:
	P = K
	goto N
e:
	if ar == 0 {
		k = k << (uint(an) % 32)
		goto f
	}
	goto l
x:
	if !(l2 <= e) {
		ap = e + 1
		aD = int32(*(*int16)(unsafe.Add(b, uint32(S)+6)))
		*(*int32)(unsafe.Add(b, uint32(Q+ap<<2))) = aD
		R = ao
		e = ap
		goto c
	}
	ar = 0
	goto e
z:
	ar = 1
	goto e
A:
	q = q - 4
	r = r - 1
	goto y
}
func Fn1783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, c, E, F, ab, q, ac, ad, G, H, ae, r, af, s, I int32
	var J, K, ag, t, u, v, w, ah, ai, l, x, aj, ak, al, y, am int32
	var n, an, L, ao, N, o, z, O, A, ap, B, aq, ar, P, as, Q int32
	var R, S, at, au, av, h, T, aw, i, ax, ay, U, az, C, aA, aB int32
	var d, e, aC, aD, aE, j, aF, aG, f, aH, V, W, X, Y, aI, aJ int32
	var D, aK, p, aL, Z, g int32
	_ = aq
	k = 0
	aa = m.G0
	c = aa - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto j
	}
	q = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 6 {
		goto k
	}
	G = 1
	m.StepsLeft = b - 1
	H = Fn9628(m, q, G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if H != 0 {
		r = H
		goto d
	}
	t = 9
	u = q
	v = G
	w = 4
e:
	m.StepsLeft = b - 1
	Fn9611(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
l:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	x = c + 8
	base.MemoryFill(m, x, int32(0), int32(64))
	m.StepsLeft = b - 1
	aj = Fn1774(m, x, l, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af
	m.StepsLeft = b - 1
	y = Fn9563(m, 524288)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 3 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1766(m, c+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n != 1 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if C != 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	p = aK
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aL&64 != 0 {
		goto q
	}
	Z = 262
r:
	g = Z
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto l
s:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	l = ai
	goto c
j:
	F = 1
	m.StepsLeft = b - 1
	Fn9610(m, F, 2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		t = F
		u = k
		v = k
		w = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if E == 1 {
		l = k
		goto c
	}
	s = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto s
	}
	if I == 1 {
		l = k
		goto c
	}
	J = 2
	m.StepsLeft = b - 1
	K = Fn9628(m, s, J)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if K != 0 {
		l = K
		goto c
	}
	t = 9
	u = s
	v = J
	w = 5
	goto e
k:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ad
	goto d
m:
	m.StepsLeft = b - 1
	Fn1766(m, x)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 524288
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	L = Fn1643(m, an, c+52, c+56, c+60, c - -64)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if N == 524288 {
		n = L
		goto f
	}
	o = 524288 - N
	z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if z != 0 {
		goto t
	}
	B = o
u:
	m.StepsLeft = b - 1
	aq = Fn11962(m, c+120, B, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+120))
	as = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = B
	S = as
v:
	if o != 0 {
		goto w
	}
x:
	at = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = R
	n = L
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = O + o
	ap = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(A) < uint32(ap) {
		Q = z
		R = A
		S = O
		goto v
	}
	B = A
	goto u
w:
	base.MemoryCopy(m, Q+S+16, y, o)
	goto x
o:
	h = 2
	T = 0
	m.StepsLeft = b - 1
	Fn9110(m, T, h, 8481759, T)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if i == 0 {
		g = h
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ax&64 != 0 {
		g = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	U = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = h
	goto b
p:
	aA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aA)+16)) = uint8(aB)
	d = *(*int32)(unsafe.Add(a, uint32(c)+120))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(aC) <= uint32(e) {
		goto y
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn9576(m, d, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aG & -513
	D = j
i:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = e
	p = D
	goto g
y:
	p = d
	goto g
h:
	m.StepsLeft = b - 1
	f = Fn9571(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(V) {
		goto z
	}
	W = V
A:
	X = W + 1
	if X != 0 {
		goto B
	}
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aI&64 != 0 {
		D = f
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ - 1
	D = f
	goto i
z:
	W = e
	goto A
B:
	Y = 16
	base.MemoryCopy(m, f+Y, d+Y, X)
	goto C
q:
	Z = 6
	goto r
}
func Fn2215(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, al, g, J, am, d, K, B, e, r, an, L, N, C, D, O int32
	var P, ao, ap, Q, s, R, t, S, aq, ar, T, as, E, U, at, V int32
	var W, X, au, u, h, F, av, aw, Y, Z, ax, aa, ab, ay, i, j int32
	var k, l, n, az, v, w, aA, ac, aB, ad, x, aC, aD, ae, aE, aF int32
	var aG, af, aH, f, aI, G, aJ, aK, y, aL, ag, ah, aM, H, z, I int32
	var aN, A, aO, aP, aQ, aR, aS, o, aT, ai, aU, aV, aW, aX, aj, aY int32
	var p, q, aZ, ak, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	_ = a2
	c = 0
	al = m.G0
	g = al - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(J-6) <= 4294967293 {
		goto l
	}
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K == 8 {
		goto m
	}
	T = K
n:
	if T&255 == 6 {
		goto o
	}
	E = 1
	m.StepsLeft = a - 1
	U = Fn9628(m, d, E)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	V = U
q:
	u = 0
	h = V
d:
	F = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if av == 6 {
		goto r
	}
	Y = 4
	m.StepsLeft = a - 1
	Z = Fn9628(m, F, Y)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if Z != 0 {
		aa = Z
		goto h
	}
	i = F
	j = 4
	k = Y
	l = 0
	n = 9
b:
	m.StepsLeft = a - 1
	Fn9611(m, n, k, l, j, i)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	m.G0 = g + 16
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a - 1
	w = Fn2277(m, u, h, 1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if w == 0 {
		goto s
	}
	ad = 0
	m.StepsLeft = a - 1
	x = Fn2287(m, l0+80, ad, 9104265, ad, 3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if x == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aF = Fn18052(m, w, x)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto u
	}
	f = 0
	if v == f {
		H = f
		z = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	G = Fn11430(m, aI, 8714321, 13)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		y = f
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(G)+8)))
	if aJ != 6 {
		y = f
		goto k
	}
	aK = *(*int32)(unsafe.Add(b, uint32(G)))
	y = aK + 16
k:
	aL = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	ag = Fn11430(m, aL, 8474842, 10)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		H = y
		z = f
		goto j
	}
	m.StepsLeft = a - 1
	ah = Fn2283(m, ag)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	H = y
	z = ah
j:
	m.StepsLeft = a - 1
	I = Fn17336(m, aa+16, H, x, w, z)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if I != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn2196(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
w:
	m.StepsLeft = a - 1
	Fn2282(m, z)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn16629(m, x)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn18212(m, w)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = a - 1
	Fn9610(m, 4, 5)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		i = c
		j = c
		k = c
		l = c
		n = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
p:
	W = 0
	X = *(*int32)(unsafe.Add(b, _consts[3]))
	if X == W {
		goto x
	}
	au = *(*int32)(unsafe.Add(b, uint32(X)+4))
	i = d
	j = 0
	k = E
	l = au + 16
	n = 5
	goto b
m:
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, _consts[3]))
	if e == 0 {
		u = B
		h = c
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if r == e {
		u = B
		h = c
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if an&1 != 0 {
		goto y
	}
	Q = r
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	R = base.B2i32(s == e)
	if s == e {
		t = R
		goto f
	}
	if s != 0 {
		Q = s
		goto z
	}
	t = R
f:
	S = t
A:
	if S != 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	T = ar
	goto n
y:
	L = *(*int32)(unsafe.Add(b, uint32(r)+272))
	if L == 0 {
		goto C
	}
	N = L + 1
	C = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = N - 1
	O = 0
	P = base.B2i32(D != O)
	if D == O {
		t = P
		goto f
	}
	ao = *(*int32)(unsafe.Add(b, uint32(r)+288))
	ap = *(*int32)(unsafe.Add(b, uint32(ao+C)))
	if ap != e {
		N = D
		C = C + 4
		goto D
	}
	t = P
	goto f
C:
	S = 0
	goto A
B:
	aq = *(*int32)(unsafe.Add(b, uint32(d)))
	u = aq
	h = c
	goto d
o:
	as = *(*int32)(unsafe.Add(b, uint32(d)))
	V = as
	goto q
x:
	i = d
	j = 34
	k = E
	l = W
	n = 9
	goto b
h:
	if J == 4 {
		goto E
	}
	ab = l0 + 112
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if ay == 7 {
		v = ab
		goto i
	}
	i = ab
	j = 6
	k = 5
	l = 0
	n = 9
	goto b
r:
	aw = *(*int32)(unsafe.Add(b, uint32(F)))
	aa = aw
	goto h
E:
	v = 0
	goto i
s:
	ac = 0
	m.StepsLeft = a - 1
	Fn9110(m, ac, 2, 8772751, ac)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
t:
	aD = *(*int32)(unsafe.Add(b, _consts[4]))
	if aD != 0 {
		goto c
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn9110(m, ae, 2, 8975890, ae)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
u:
	af = 0
	m.StepsLeft = a - 1
	Fn9110(m, af, 2, 8435880, af)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
v:
	m.StepsLeft = a - 1
	A = Fn15217(m, 58524484)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aP = Fn17348(m, A, I)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aR = Fn15231(m, A, 115, 0, g+12)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	aT = *(*int32)(unsafe.Add(b, uint32(o)+24))
	if aT != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn12034(m, o+8)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	p = *(*int32)(unsafe.Add(b, uint32(aj)))
	m.StepsLeft = a - 1
	q = Fn9571(m, p&-8+24)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	ak = q + 16
	if p != 0 {
		goto G
	}
H:
	a0 = 0
	*(*uint8)(unsafe.Add(b, uint32(p+ak))) = uint8(a0)
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = 262
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = q
I:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
J:
	m.StepsLeft = a - 1
	a2 = Fn15218(m, A)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17323(m, I)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto w
g:
	m.StepsLeft = a - 1
	Fn2196(m)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto J
F:
	ai = *(*int32)(unsafe.Add(b, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	aV = *(*int32)(unsafe.Add(b, uint32(ai)))
	m.StepsLeft = a - 1
	Fn9726(m, o, aU, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto I
G:
	base.MemoryCopy(m, ak, aY, p)
	goto H
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, f, O, ax, P, ay, Q, l, az, aA, n, aB, R, S, t int32
	var u, T, U, aC, aD, V, o, W, p, X, v, Y, aE, aF, aG, w int32
	var Z, aH, aI, aJ, g, j, aK, aL, c, k, aM, aa, x, ab, q, aN int32
	var aO, aP, aQ, d, y, ac, z, h, r, A, B, s, i, C, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, D, E, F, G, aq int32
	var ar, as, H, at, au, av, aR, I, J, K, L, N, aS int32
	e = 0
	aw = m.G0
	f = aw - 32
	m.G0 = f
	O = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax != O {
		goto k
	}
	l = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto l
	}
	if l2 != 0 {
		goto e
	}
	I = 0
	J = l
	K = 1
	L = 9
	N = 18
f:
	m.StepsLeft = b - 1
	Fn9611(m, L, K, I, N, J)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return
k:
	P = 1
	m.StepsLeft = b - 1
	Fn9610(m, P, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		Q = 0
		I = Q
		J = e
		K = e
		L = O
		N = Q
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = aR + 16
	J = l
	K = 1
	L = 3
	N = 0
	goto f
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if Y == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if Z == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g == j {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aK == 2 {
		goto p
	}
	c = j
	k = e
q:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != 2 {
		goto r
	}
	aa = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if base.B2i32(k == aa)|base.B2i32(c == aa)|base.B2i32(x != c) != 0 {
		goto g
	}
	ab = x + 44
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	if q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn3054(m, q, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aP = Fn3054(m, q, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		ab = q + 24
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 36
	goto a
l:
	if l2 == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if n == l2 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aB&1 != 0 {
		goto u
	}
	V = n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(o == l2)
	if o == l2 {
		p = W
		goto d
	}
	if o != 0 {
		V = o
		goto v
	}
	p = W
d:
	X = p
w:
	if X != 0 {
		goto c
	}
	goto e
u:
	R = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if R == 0 {
		goto x
	}
	S = R + 1
	t = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = S - 1
	T = 0
	U = base.B2i32(u != T)
	if u == T {
		p = U
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+288))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+t)))
	if aD != l2 {
		S = u
		t = t + 4
		goto y
	}
	p = U
	goto d
x:
	X = 0
	goto w
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8860010, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8860010, f+16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
p:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c = aL
	k = j
	goto q
h:
	ac = 0
	if base.B2i32(c == ac)|base.B2i32(d == ac) != 0 {
		goto i
	}
	z = c
	h = e
	r = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if A != 0 {
		goto A
	}
	B = d
	s = 0
	i = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C != 0 {
		goto C
	}
	if z != B {
		goto i
	}
	ad = 0
	if base.B2i32(k == ad)&s == ad {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	goto a
r:
	d = g
	y = e
	goto h
g:
	d = x
	y = g
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 34
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if c == d {
		goto F
	}
	au = base.B2i32(uint32(c) < uint32(d))
G:
	if au != 0 {
		goto H
	}
	av = 37
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto a
A:
	z = A
	h = h + 1
	r = base.B2i32(A == d) | r
	goto z
C:
	B = C
	s = base.B2i32(C == c) | s
	i = i + 1
	goto B
J:
	af = 0
	if base.B2i32(k == af)|ae != 0 {
		goto K
	}
	ag = 1
L:
	if ag != 0 {
		goto M
	}
	if s&1 != 0 {
		goto N
	}
	if r&1 != 0 {
		goto O
	}
	if uint32(i) < uint32(h) {
		goto P
	}
	if uint32(i) <= uint32(h) {
		D = c
		E = d
		goto j
	}
	am = d
	an = i
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ap = an - 1
	if uint32(h) < uint32(ap) {
		am = ao
		an = ap
		goto Q
	}
	D = c
	E = ao
j:
	F = D
	G = E
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aq != ar {
		F = aq
		G = ar
		goto R
	}
	as = F
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if G == H {
		goto T
	}
	if H != 0 {
		as = H
		goto S
	}
	at = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	goto a
D:
	ae = base.B2i32(c != d)
	if ae|base.B2i32(y == 0) != 0 {
		goto J
	}
	goto E
K:
	ag = r & base.B2i32(y == af)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
O:
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto a
P:
	ai = c
	aj = h
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	al = aj - 1
	if uint32(i) < uint32(al) {
		ai = ak
		aj = al
		goto U
	}
	D = ak
	E = d
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
F:
	au = base.B2i32(uint32(w) < uint32(v))
	goto G
H:
	av = 35
	goto I
}
func Fn3091(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, P, b, Q, R, S, T, U, V, l, W, X, Y, Z, aa, ab int32
	var n, w, x, d, ac, o, h, ad, ae, af, ag, ah, y, z, p, A int32
	var ai, g, aj, e, B, ak, al, q, am, C, D, an, f, ao, ap, aq int32
	var r, i, E, j, ar, as, at, F, au, av, aw, ax, s, ay, G, t int32
	var az, k, aA, aB, aC, aD, aE, aF, aG, H, aH, aI, aJ, aK, aL, aM int32
	var aN, I, aO, J, aP, aQ, K, aR, u, aS, L, aT, aU, aV, aW, aX int32
	var aY int32
	var N, O int64
	v = 0
	P = m.G0
	b = P - 20704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 20688
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 20692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20696
	m.StepsLeft = c - 1
	R = Fn9648(m, Q, 9052369, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	U = Fn3092(m, T)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 8392193
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4294967297
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	X = int32(uint32(W)>>13) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = l
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = N
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if Y&32 != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Z = Fn2136(m)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	n = int32(uint32((aa|ab)&2) >> 1)
d:
	if n != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b + 20648
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = x
	d = b + 40
	ac = m.G0
	o = ac - 16
	m.G0 = o
	m.StepsLeft = c - 1
	h = Fn5282(m, 27)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = h
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	if h != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		goto e
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 3 <= uint32(af) {
		goto p
	}
q:
	if h == 0 {
		goto e
	}
	base.MemoryFill(m, b+84, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b + 4232
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ah == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o + 12
f:
	m.G0 = o + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if y != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn3098(m, b+20616, b+20692, b+40, b+20648)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
t:
	m.StepsLeft = c - 1
	f = Fn5308(m, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	ap = Fn5313(m, f)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+108))
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if i != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	au = Fn3100(m, b+20628, f, r, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aw = Fn5314(m, f)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	s = Fn3251(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	t = Fn2852(m, f, b+36, int32(uint32(G&65536)>>16), int32(uint32(G^-1)>>31), s)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+45)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aE
	if t != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn5311(m, f)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3102(m, aL, aM, b+20636)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I != 0 {
		goto w
	}
	J = 8954686
x:
	m.StepsLeft = c - 1
	aP = Fn12616(m, J)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = aP
	aR = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = c - 1
	u = Fn3220(m, l1, aR, K, 0)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 10887488
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(aU+25))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = s
b:
	m.G0 = b + 20704
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
j:
	n = 0
	goto d
k:
	n = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1802
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1801
	goto m
e:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ag == 0 {
		goto f
	}
	goto r
n:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 136
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8388638
	goto q
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	p = 0
	if z == p {
		g = p
		goto h
	}
	m.StepsLeft = c - 1
	A = Fn4957(m, 21822240, y, z)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		g = p
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g = ai
h:
	if g == 0 {
		goto y
	}
	e = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = g
	B = b + 4232
	if g != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ak == 0 {
		goto i
	}
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if al == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 10866412
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	am = base.B2i32(g == q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	if g == q {
		goto B
	}
	C = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = C
	if g == q {
		goto D
	}
	D = B
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	goto t
y:
	m.StepsLeft = c - 1
	Fn9618(m, 3, 8666830, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
z:
	base.MemoryFill(m, b+84, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	goto A
B:
	C = x
	goto C
D:
	D = 0
	goto E
c:
	m.StepsLeft = c - 1
	Fn5311(m, f)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn2683(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
u:
	E = 4096
	if uint32(E) <= uint32(i) {
		goto F
	}
	j = i
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i - j
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	m.StepsLeft = c - 1
	as = Fn3099(m, b+20628, f, r, b+20616, ar+j, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j + F
	goto g
F:
	j = E
	goto G
v:
	m.StepsLeft = c - 1
	Fn3254(m, s)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if uint32(t) <= 4 {
		goto H
	}
	H = 8542757
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	m.StepsLeft = c - 1
	Fn2130(m, 0, 8526880, b)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5311(m, f)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aG = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[30])))
	H = aG
	goto I
w:
	aO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = aO
	goto x
}
func Fn4047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, G, H, I, J, l, K, n, L, g, N, o, O, p, P int32
	var q, Q, h, R, S, T, U, V, aL, aG, aM, aN, aO, aP, aQ, i int32
	var W, d, X, r, Y, s, Z, t, aa, u, ab, v, ac, ad, ae, af int32
	var ag, w, ah, e, ai, x, aj, y, ak, j, al, z, am, A, an, ao int32
	var ap, aq, ar, B, as, f, at, C, au, D, av, E, aw, F, ax, k int32
	var ay, az, aA, aB, aC, aD, aH, aR, aS, aT, aU, aV, aW, aX, aY, aE int32
	var aI, aZ, a0, a1, a2, a3, a4, a5, a6, aF, aJ, a7, a8, a9, ba, bb int32
	var bc, bd, be int32
	aK = m.G0
	c = aK + -64
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn26535(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	K = G
	L = I
	N = -16
	O = G
	P = H
	Q = I
	R = H
	T = J
	V = J
	l = K
	n = L
	g = N
	o = O
	p = P
	q = Q
	h = R
	S = T
	U = V
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
			aG = 2
			aM = *(*int32)(unsafe.Add(a, uint32(c+aL<<(uint(aG)%32))))
			aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))))
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
			aP = *(*int32)(unsafe.Add(a, uint32(c+aO<<(uint(aG)%32))))
			aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
			K = p
			L = base.I32_rotl(aP+(U+((n^h)&o^h))+1352829926, aQ)
			N = g + 1
			O = h
			P = q
			Q = base.I32_rotl(aM+(p^q^l+S), aN)
			R = n
			T = l
			V = o
			l = K
			n = L
			g = N
			o = O
			p = P
			q = Q
			h = R
			S = T
			U = V
			continue
		}
		break
		break
	}
	W = l
	X = 16
	Y = h
	Z = o
	aa = p
	ab = q
	ac = n
	ae = S
	ag = U
	i = W
	d = X
	r = Y
	s = Z
	t = aa
	u = ab
	v = ac
	ad = ae
	af = ag
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		aF = 2
		aJ = int32(uint32(d)>>(uint(aF)%32)) & 1073741820
		a7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(c+a8<<(uint(aF)%32))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
		bb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38])))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
		bd = *(*int32)(unsafe.Add(a, uint32(c+bc<<(uint(aF)%32))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))))
		W = t
		X = d + 1
		Y = v
		Z = r
		aa = u
		ab = base.I32_rotl(bb+(bd+((i^t)&u^i+ad)), be)
		ac = base.I32_rotl(a7+(a9+(v|(r^-1)^s+af)), ba)
		ae = i
		ag = s
		i = W
		d = X
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		ad = ae
		af = ag
		continue
		break
	}
	ah = i
	ai = 32
	aj = v
	ak = r
	al = s
	am = u
	an = t
	ap = ad
	ar = af
	w = ah
	e = ai
	x = aj
	y = ak
	j = al
	z = am
	A = an
	ao = ap
	aq = ar
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		aE = 2
		aI = int32(uint32(e)>>(uint(aE)%32)) & 1073741820
		aZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[35])))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
		a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(aE)%32))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
		a3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[38])))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
		a5 = *(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(aE)%32))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
		ah = A
		ai = e + 1
		aj = base.I32_rotl(aZ+(a1+((j^y)&x^j+aq)), a2)
		ak = x
		al = y
		am = base.I32_rotl(a3+(a5+(z|(A^-1)^w+ao)), a6)
		an = z
		ap = w
		ar = j
		w = ah
		e = ai
		x = aj
		y = ak
		j = al
		z = am
		A = an
		ao = ap
		aq = ar
		continue
		break
	}
	as = w
	at = 48
	au = x
	av = j
	aw = y
	ax = z
	ay = A
	aA = ao
	aC = aq
	B = as
	f = at
	C = au
	D = av
	E = aw
	F = ax
	k = ay
	az = aA
	aB = aC
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			aD = 2
			aH = int32(uint32(f)>>(uint(aD)%32)) & 1073741820
			aR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(aD)%32))))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[38])))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
			aX = *(*int32)(unsafe.Add(a, uint32(c+aW<<(uint(aD)%32))))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
			as = k
			at = f + 1
			au = base.I32_rotl(aR+(aT+(E^C^D+aB)), aU)
			av = E
			aw = C
			ax = base.I32_rotl(aV+(aX+((k^F)&B^k+az)), aY)
			ay = F
			aA = B
			aC = D
			B = as
			f = at
			C = au
			D = av
			E = aw
			F = ax
			k = ay
			az = aA
			aB = aC
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + J + E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az + G + C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + H + aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + I + D
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn4207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, d, T, U, V, W, c, X, Y, Z, aa, ab, ac, o, ad int32
	var B, C, ae, e, af, ag, ah, ai, f, aj, l, D, ak, E, al, am int32
	var j, an, F, ao, ap, aq, p, q, r, ar, as, s, at, au, G, H int32
	var k, av, I, aw, h, ax, ay, t, J, az, K, i, L, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, u, N, aJ, aK, aL, aM, aN, aO, aP, v int32
	var w, x, aQ, aR, y, aS, aT, aU, z, O, A, P, Q, R, aV, aW int32
	var aX, aY, aZ, a0, a1, S int32
	n = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g+-32))) = g + -16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g + -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g + -12
	m.StepsLeft = b - 1
	U = Fn9648(m, T, 8863363, g+-48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	c = Fn4181(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn9618(m, 1, 8623576, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if o < 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto j
	}
	C = B * 255
	if o <= C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	m.StepsLeft = b - 1
	Fn9618(m, 3, 8755073, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Y&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn9623(m, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn9618(m, 3, 8995801, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	e = Fn4191(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	f = Fn9571(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l != 0 {
		goto k
	}
	D = 9104265
l:
	if l != 0 {
		goto m
	}
	E = 0
n:
	m.StepsLeft = b - 1
	Fn4195(m, f, c, e, D, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	j = Fn9571(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn4196(m, j, c, e, f, F+16, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = f
	q = f
	r = aq
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4196(m, j, c, e, f, j, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	k = Fn9571(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	I = k + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	h = Fn9571(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = base.I32_div_u_s(ay-t, J)
	K = az + t
	i = t
	L = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(K) {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if P != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q != 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if R != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn9523(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4192(m, c, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aZ))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1&64 != 0 {
		goto A
	}
	S = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	goto c
k:
	D = l + 16
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = ak
	goto n
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = ar ^ 106
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(as)
	s = 1
	p = p + s
	q = q + s
	r = r - s
	goto o
q:
	base.MemoryFill(m, f, int32(0), G)
	goto r
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4195(m, f, c, e, j, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, e, f, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 2 <= uint32(i) {
		goto C
	}
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if u == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if N == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, e, u+16, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, e, g+-21, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32))(m, h, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = f
	w = f
	x = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4196(m, h, c, e, f, h, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = z * (i - 1)
	if i == K {
		goto G
	}
	A = z
H:
	if A != 0 {
		goto I
	}
J:
	i = i + 1
	L = z
	goto s
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32))(m, e, h, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aR = aQ ^ 106
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	y = 1
	v = v + y
	w = w + y
	x = x - y
	goto E
G:
	A = aU - O
	goto H
I:
	base.MemoryCopy(m, O+I, h, A)
	goto J
u:
	base.MemoryFill(m, f, int32(0), P)
	goto v
w:
	base.MemoryFill(m, h, int32(0), Q)
	goto x
y:
	base.MemoryFill(m, j, int32(0), R)
	goto z
A:
	S = 6
	goto B
}
func Fn4420(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, af, c, ag, ah, C, ai, D, aj, q, ak, al, E, F, am, G int32
	var H, I, J, an, r, ao, ap, aq, ar, as, at, e, au, d, s, K int32
	var f, g, h, L, av, aw, j, ax, k, N, ay, O, az, aA, P, Q int32
	var aB, aC, aD, R, t, aE, S, l, aF, T, u, aG, U, n, v, V int32
	var aH, w, W, X, Y, x, o, Z, aI, aa, ab, p, y, z, aJ, aK int32
	var A, aL, aM, ac, aN, aO, aP, ad, aQ, aR, aS, aT, aU, ae, B, aV int32
	var aW, aX, aY int32
	_, _, _, _, _, _, _ = ap, az, aB, aJ, aL, aV, aX
	i = 0
	af = m.G0
	c = af - 144
	m.G0 = c
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25677624
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	m.StepsLeft = b - 1
	Fn4263(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != C {
		goto g
	}
	q = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto h
	}
	E = 1
	m.StepsLeft = b - 1
	F = Fn9628(m, q, E)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if F != 0 {
		r = F
		goto b
	}
	G = E
	H = q
	I = 9
	J = 4
i:
	m.StepsLeft = b - 1
	Fn9611(m, I, G, 0, J, H)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	aX = Fn23018(m, c+80)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		m.G0 = c + 144
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	ap = Fn4386(m, c+80, r+16, ao, c+76)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, _consts[41])) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < as {
		goto j
	}
	e = c + 12
	au = m.G0
	d = au - 3488
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = 57563528
	s = -3200
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = d + 276
	f = K + s
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(f+3464))) = uint16(g)
	h = 25677624
	*(*int32)(unsafe.Add(a, uint32(f+3460))) = h
	*(*uint16)(unsafe.Add(a, uint32(f+3400))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(f+3396))) = h
	*(*uint16)(unsafe.Add(a, uint32(f+3336))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(f+3332))) = h
	*(*uint16)(unsafe.Add(a, uint32(f+3272))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(f+3268))) = h
	*(*uint16)(unsafe.Add(a, uint32(f+3208))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(f+3204))) = h
	L = s + 320
	if L != 0 {
		s = L
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(d)+3480)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 57563548
	base.MemoryFill(m, d+68, int32(0), int32(65))
	m.StepsLeft = b - 1
	Fn23788(m, d+136, c+80, K, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = m.G0
	j = aw - 16
	m.G0 = j
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(k+(d+116)))))
	if 0 < N {
		goto m
	}
n:
	Q = k + 1
	if Q != 16 {
		k = Q
		goto l
	}
	m.StepsLeft = b - 1
	aB = Fn23024(m, e, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if aD == 0 {
		goto d
	}
	R = 97
	t = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if S < t {
		goto o
	}
	l = S >> 5
p:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if T&2 != 0 {
		goto q
	}
	u = aF
r:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = base.I32_extend16_s(T)
	if U < 0 {
		goto s
	}
	n = U >> 5
t:
	if t < n {
		goto u
	}
	v = n
v:
	V = 0
	aH = m.G0
	w = aH - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(R)
	W = n - v
	if l < W {
		goto w
	}
	X = W
x:
	Y = 0
	if Y <= l {
		goto y
	}
	x = Y
z:
	if x <= 0 {
		p = V
		goto e
	}
	o = u + v<<1
	Z = x << 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if R == aI {
		goto B
	}
	aa = 2
	ab = Z - aa
	if ab != 0 {
		o = o + aa
		Z = ab
		goto A
	}
	p = V
e:
	m.G0 = w + 16
	if p != 0 {
		goto C
	}
	y = -1
D:
	if y < 0 {
		goto d
	}
	z = 0
	m.StepsLeft = b - 1
	aJ = Fn23015(m, e, y, 1, z, z, z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = 57563528
	A = 3140
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aL = Fn23018(m, d+276+A)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ac = A + -64
	if ac != -60 {
		A = ac
		goto E
	}
	m.G0 = d + 3488
	aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, _consts[41])) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < aO {
		goto F
	}
	m.StepsLeft = b - 1
	ad = Fn4387(m, c+12, c+76)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, _consts[41])) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < aS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if aU&64 != 0 {
		goto H
	}
	ae = 262
I:
	B = ae
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	m.StepsLeft = b - 1
	aV = Fn23018(m, c+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
g:
	D = 1
	m.StepsLeft = b - 1
	Fn9610(m, D, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = i
	H = i
	I = C
	J = 0
	goto i
h:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	r = al
	goto b
j:
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8662949)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(k+(d+100)))))
	O = N
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(ay)
	m.StepsLeft = b - 1
	az = Fn22999(m, e, j+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = O - 1
	if P != 0 {
		O = P
		goto J
	}
	goto n
o:
	l = aE
	goto p
q:
	u = c + 18
	goto r
s:
	n = aG
	goto t
u:
	v = t
	goto v
w:
	X = l
	goto x
y:
	x = X
	goto z
B:
	p = o
	goto e
C:
	y = (p - u) >> 1
	goto D
F:
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8581701)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	B = 2
	goto f
G:
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8954263)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	B = 2
	goto f
H:
	ae = 6
	goto I
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, ev, c, bW, j, d, bX, k, G, aC, bY, ew, l, W, s, aD int32
	var aE, aF, ex, X, t, bZ, b0, ey, b1, H, aG, I, aH, aI, ez, aJ int32
	var eA, b2, b3, b4, aK, aL, eB, aM, eC, eD, Y, b5, eE, b6, b7, eF int32
	var b8, b9, aN, ca, cb, f, aO, cc, cd, ce, cf, cg, J, ch, Z, eG int32
	var ci, cj, K, aa, ck, cl, i, aP, cm, u, aQ, v, w, eH, eI, ab int32
	var cn, co, eJ, eK, eL, eM, cp, eN, eO, eP, cq, x, aR, cr, ac, ad int32
	var cs, y, eQ, ct, cu, cv, eR, cw, eS, eT, cx, eU, n, ae, z, aS int32
	var aT, aU, eV, af, A, cy, cz, eW, cA, L, aV, N, aW, aX, eX, aY int32
	var eY, cB, cC, cD, aZ, a0, eZ, a1, e0, e1, ag, cE, e2, cF, cG, e3 int32
	var cH, cI, a2, cJ, cK, g, a3, cL, cM, cN, cO, cP, O, cQ, ah, e4 int32
	var e5, o, ai, B, a4, a5, a6, e6, aj, C, cR, cS, e7, cT, P, a7 int32
	var Q, a8, a9, e8, ba, e9, cU, cV, cW, bb, bc, fa, bd, fb, fc, ak int32
	var cX, fd, cY, cZ, fe, c0, c1, be, c2, c3, h, bf, c4, c5, c6, c7 int32
	var c8, R, c9, al, ff, da, fg, am, db, fh, e int32
	var dc, S, an, dd, bg, bh, de, bi, df, bj, bk, fi, dg, fj, bl, dh int64
	var bm, di, dj, bn, bo, dk, D, dl, ao, dm, dn, do, dp, dq, bp, bq int64
	var br, dr, bs, ds, dt, du, dv, bt, dw, dx, dy, ap, aq, ar, dz, dA int64
	var dB, dC, dD, T, as, dE, bu, bv, dF, bw, dG, bx, by, fk, dH, fl int64
	var bz, dI, bA, dJ, dK, bB, bC, dL, E, dM, at, dN, dO, dP, dQ, dR int64
	var bD, bE, bF, dS, bG, dT, dU, dV, dW, bH, dX, dY, dZ, au, av, aw int64
	var d0, d1, d2, d3, d4, U, ax, d5, bI, bJ, d6, bK, d7, bL, bM, fm int64
	var d8, fn, bN, d9, bO, ea, eb, bP, bQ, ec, F, ed, ay, ee, ef, eg int64
	var eh, ei, bR, bS, bT, ej, bU, ek, el, em, en, bV, eo, ep, eq, az int64
	var aA, aB, er, es, et, eu int64
	var p, fo, fp, fq, fr, q, r, fs float64
	V = 0
	ev = m.G0
	c = ev - 128
	m.G0 = c
	bW = l1 + 32
	j = l2
	d = V
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = d + c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if 9 < uint32((k-48)&255) {
		goto s
	}
	if d != 128 {
		goto t
	}
	G = 128
u:
	aC = j + 1
	if uint32(aC) < uint32(l3) {
		j = aC
		d = G
		goto r
	}
	bY = 0
	dc = 0
	ew = m.G0
	l = ew - 32
	m.G0 = l
	W = G + bY
	s = bY
	aD = W<<2 + 21812108
	aE = W<<3 + 21812136
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = c + s
	if uint32(c+G) <= uint32(aF) {
		goto w
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if ex != 48 {
		X = aF
		goto f
	}
	s = s + 1
	aD = aD - 4
	aE = aE - 8
	goto v
a:
	m.G0 = c + 128
	m.StepsLeft = a
	return e
s:
	if k != 46 {
		goto x
	}
	ci = j + 1
	if uint32(l3) <= uint32(ci) {
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	if uint32((cj-58)&255) < 246 {
		goto g
	}
	K = j + 2
	aa = d
	ck = cj
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = 128
	if aa != cl {
		goto z
	}
	i = cl
A:
	if uint32(l3) <= uint32(K) {
		goto B
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	cm = K + 1
	if uint32((aP-48)&255) < 10 {
		K = cm
		aa = i
		ck = aP
		goto y
	}
	u = i + c
	aQ = aP
	v = d - i
	w = cm - 1
C:
	if aQ&223 != 69 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(bW))) = w
	ab = w + 1
	if uint32(l3) <= uint32(ab) {
		goto E
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	switch eP - 43 {
	case 0:
		cq = V
		goto h
	default:
		x = ab
		aR = V
	case 2:
		goto F
	}
G:
	if uint32(l3) <= uint32(x) {
		goto i
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if uint32((cr-58)&255) < 246 {
		goto i
	}
	ac = x + 1
	ad = 0
	cs = cr
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < 214748364 {
		goto I
	}
	y = ad
J:
	if uint32(l3) <= uint32(ac) {
		goto K
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	cv = ac + 1
	if uint32((cu-48)&255) < 10 {
		ac = cv
		ad = y
		cs = cu
		goto H
	}
	eR = 1
	if aR != 0 {
		goto L
	}
	cw = y
M:
	m.StepsLeft = a - 1
	fr = Fn4921(m, c, u-c, cw+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eR)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fr
	m.StepsLeft = a - 1
	eS = Fn5020(m, l0, l1, cv-1, l3)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto e
	}
	e = eS
	goto a
t:
	*(*uint8)(unsafe.Add(b, uint32(bX))) = uint8(k)
	G = d + 1
	goto u
N:
	eG = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eG)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = p
	e = aC
	goto a
O:
	t = G - s
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = X + t
	b0 = bZ - 1
	if uint32(X) < uint32(b0) {
		goto Q
	}
R:
	if t == 0 {
		p = float64(0)
		goto b
	}
	b1 = W - s
	if 309 < b1 {
		p = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if b1 < -323 {
		p = float64(0)
		goto b
	}
	H = X
	S = dc
	aG = t
	I = s - W
	aH = aD
	aI = aE
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(bZ) <= uint32(H))|base.B2i32(1844674407370955160 < uint64(S)) == 0 {
		goto T
	}
	if aG != 0 {
		goto U
	}
	an = S
	dd = 0
V:
	b2 = 0 - I
	if an == 0 {
		goto W
	}
	bg = an
	bh = dc
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bg < 0 {
		bi = bh
		goto j
	}
	de = 1
	bg = bg << (uint(de) % 64)
	bh = bh + de
	goto X
f:
	goto O
w:
	X = c
	goto f
Q:
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(b0))))
	if ey == 48 {
		t = t - 1
		goto P
	}
	goto R
b:
	m.G0 = l + 32
	goto N
T:
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aJ = 1
	H = H + aJ
	S = S*10 + base.I64_extend_i32_u(ez-48)&255
	aG = aG - aJ
	I = I + aJ
	aH = aH - 4
	aI = aI - 8
	goto S
U:
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	an = S + base.I64_extend_i32_u(base.B2i32(52 < uint32(eA)))
	dd = 4
	goto V
j:
	if b2 < -348 {
		p = float64(0)
		goto b
	}
	df = bi & 4294967295
	bj = dd << (uint(df) % 64)
	bk = an << (uint(df) % 64)
	b3 = base.I32_wrap_i64(bi)
	b4 = 8
	aK = l + b4
	aL = 0
	*(*int32)(unsafe.Add(b, uint32(aK)+12)) = aL
	eB = base.I32_div_s(b2+348, b4)
	aM = eB << 4
	eC = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[42]))))
	*(*int32)(unsafe.Add(b, uint32(aK)+8)) = eC
	fi = *(*int64)(unsafe.Add(b, uint32(aM)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(aK))) = fi
	eD = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[44]))))
	*(*int32)(unsafe.Add(b, uint32(l+28))) = eD
	dg = *(*int64)(unsafe.Add(b, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(b, uint32(l)+28))
	if I == aL-Y {
		goto Y
	}
	b5 = 0 - (Y + I)
	if uint32(b5) <= 7 {
		goto Z
	}
	b6 = aL
	bl = 0
aa:
	if 19-t < b5 {
		goto ab
	}
	dh = bj
ac:
	bm = 32
	di = bl * (bk & 4294967295)
	dj = 2147483648
	bn = bl*int64(uint64(bk)>>(uint(bm)%64)) + int64(uint64(di)>>(uint(bm)%64)) + int64(uint64(di&dj+dj)>>(uint(bm)%64))
	bo = dh
	b7 = b6 - b3 - -64
ad:
	eF = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if bo == 0 {
		goto ae
	}
	dk = 9
af:
	D = 32
	dl = int64(uint64(bn) >> (uint(D) % 64))
	ao = 4294967295
	dm = dg & ao
	dn = dl * dm
	do = int64(uint64(dg) >> (uint(D) % 64))
	dp = bn & ao
	dq = dp * do
	bp = int64(uint64(dn)>>(uint(D)%64)) + dl*do + int64(uint64(dq)>>(uint(D)%64)) + int64(uint64(dn&ao+int64(uint64(dp*dm)>>(uint(D)%64))+dq&ao+2147483648)>>(uint(D)%64))
	if bp == 0 {
		goto ag
	}
	bq = bp
	br = 0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bq < 0 {
		bs = br
		goto k
	}
	dr = 1
	bq = bq << (uint(dr) % 64)
	br = br + dr
	goto ah
W:
	bi = 64
	goto j
Y:
	bn = bk
	bo = bj
	b7 = 0 - b3
	goto ad
Z:
	fj = *(*int64)(unsafe.Add(b, uint32(aI-Y<<3)))
	eE = *(*int32)(unsafe.Add(b, uint32(aH-Y<<2)))
	b6 = eE
	bl = fj
	goto aa
ab:
	dh = bj + 4
	goto ac
ae:
	dk = 8
	goto af
k:
	ds = bs & 4294967295
	dt = (dk + bo) << (uint(ds) % 64)
	du = bp << (uint(ds) % 64)
	b8 = b7 + eF
	b9 = base.I32_wrap_i64(bs)
	aN = b8 - b9
	ca = aN + 1202
	if uint32(ca) <= uint32(aN+128) {
		goto ai
	}
	cb = 0
aj:
	if -1086 < aN - -64 {
		goto ak
	}
	f = cb
al:
	if 3 < uint32(f) {
		goto am
	}
	dv = base.I64_extend_i32_u(4 - f)
	bt = int64(uint64(du) >> (uint(dv) % 64))
	dw = dt>>(uint(dv)%64) + 9
	aO = 60
an:
	cc = 4
	if uint32(cc) <= uint32(f) {
		goto ao
	}
	cd = f
ap:
	ce = 4
	if uint32(f) <= uint32(ce) {
		goto aq
	}
	cf = f
ar:
	cg = 1
	dx = base.I64_extend_i32_u(aO)
	dy = -1
	J = b8 + cd + cf - b9 - f<<(uint(cg)%32) + 1198
	ap = int64(uint64(bt)>>(uint(dx)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(aO-cg))%64)+dw) <= uint64(bt&(dy<<(uint(dx)%64)^dy)<<3)))
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(ap) {
		goto at
	}
	ch = J - 1074
	if 971 < ch {
		p = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if ch < -1074 {
		p = float64(0)
		goto b
	}
	Z = J
	aq = ap
	ar = base.I64_extend_i32_u(J+1) << 52
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = aq & 4503599627370496
	if base.B2i32(Z-1074 < -1073)|base.B2i32(dz != 0) == 0 {
		goto av
	}
	dA = 0
	if dz == dA {
		goto aw
	}
	dB = ar
ax:
	if Z != 0 {
		goto ay
	}
	dC = dB
az:
	p = base.F64_reinterpret_i64(aq&4503599627370495 | dC)
	goto b
ag:
	bs = 64
	goto k
ai:
	cb = ca
	goto aj
ak:
	f = 53
	goto al
am:
	bt = du
	dw = dt
	aO = 64 - f
	goto an
ao:
	cd = cc
	goto ap
aq:
	cf = ce
	goto ar
at:
	J = J + 1
	ap = int64(uint64(ap) >> 1)
	goto as
av:
	Z = Z - 1
	aq = aq << 1
	ar = ar - 4503599627370496
	goto au
aw:
	dB = dA
	goto ax
ay:
	dC = ar
	goto az
i:
	da = x - 1
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	m.StepsLeft = a - 1
	fs = Fn4921(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fs
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	if fg == aQ&255 {
		goto aA
	}
	am = x - 2
aB:
	m.StepsLeft = a - 1
	db = Fn5013(m, l0, bW, am, l3)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = am
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = db - am
	e = db
	goto a
B:
	d4 = 0
	e5 = m.G0
	o = e5 - 32
	m.G0 = o
	ai = i + (d - i)
	B = 0
	a4 = ai<<2 + 21812108
	a5 = ai<<3 + 21812136
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = c + B
	if uint32(c+i) <= uint32(a6) {
		goto aD
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if e6 != 48 {
		aj = a6
		goto l
	}
	B = B + 1
	a4 = a4 - 4
	a5 = a5 - 8
	goto aC
g:
	cx = 0
	dD = 0
	eU = m.G0
	n = eU - 32
	m.G0 = n
	ae = d + cx
	z = cx
	aS = ae<<2 + 21812108
	aT = ae<<3 + 21812136
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = c + z
	if uint32(c+d) <= uint32(aU) {
		goto aF
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if eV != 48 {
		af = aU
		goto m
	}
	z = z + 1
	aS = aS - 4
	aT = aT - 8
	goto aE
x:
	u = bX
	aQ = k
	v = V
	w = j
	goto C
z:
	*(*uint8)(unsafe.Add(b, uint32(aa+c))) = uint8(ck)
	i = aa + 1
	goto A
D:
	m.StepsLeft = a - 1
	fo = Fn4921(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fo
	m.StepsLeft = a - 1
	eH = Fn5020(m, l0, l1, w, l3)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI == 0 {
		e = eH
		goto a
	}
e:
	m.StepsLeft = a
	return 0
E:
	cn = 1
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = cn
	co = 0
	m.StepsLeft = a - 1
	eJ = Fn5003(m, l0, w, cn)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto e
	}
	if eJ != 0 {
		e = co
		goto a
	}
	m.StepsLeft = a - 1
	fp = Fn4921(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fp
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	m.StepsLeft = a - 1
	eL = Fn5007(m, l0)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto e
	}
	if eL != 0 {
		e = co
		goto a
	}
	cp = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = cp
	eN = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = eN - cp
	eO = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = eO
	e = ab
	goto a
h:
	x = w + 2
	aR = cq
	goto G
F:
	cq = 1
	goto h
I:
	y = ad*10 + cs&255 - 48
	goto J
K:
	eQ = 1
	if aR != 0 {
		goto aG
	}
	ct = y
aH:
	m.StepsLeft = a - 1
	fq = Fn4921(m, c, u-c, ct+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eQ)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fq
	e = l3
	goto a
aG:
	ct = 0 - y
	goto aH
L:
	cw = 0 - y
	goto M
aI:
	e4 = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(e4)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = q
	e = j
	goto a
aJ:
	A = d - z
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = af + A
	cz = cy - 1
	if uint32(af) < uint32(cz) {
		goto aL
	}
aM:
	if A == 0 {
		q = float64(0)
		goto c
	}
	cA = ae - z
	if 309 < cA {
		q = math.Float64frombits(uint64(0x7ff0000000000000))
		goto c
	}
	if cA < -323 {
		q = float64(0)
		goto c
	}
	L = af
	T = dD
	aV = A
	N = z - ae
	aW = aS
	aX = aT
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(cy) <= uint32(L))|base.B2i32(1844674407370955160 < uint64(T)) == 0 {
		goto aO
	}
	if aV != 0 {
		goto aP
	}
	as = T
	dE = 0
aQ:
	cB = 0 - N
	if as == 0 {
		goto aR
	}
	bu = as
	bv = dD
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bu < 0 {
		bw = bv
		goto n
	}
	dF = 1
	bu = bu << (uint(dF) % 64)
	bv = bv + dF
	goto aS
m:
	goto aJ
aF:
	af = c
	goto m
aL:
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(cz))))
	if eW == 48 {
		A = A - 1
		goto aK
	}
	goto aM
c:
	m.G0 = n + 32
	goto aI
aO:
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aY = 1
	L = L + aY
	T = T*10 + base.I64_extend_i32_u(eX-48)&255
	aV = aV - aY
	N = N + aY
	aW = aW - 4
	aX = aX - 8
	goto aN
aP:
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	as = T + base.I64_extend_i32_u(base.B2i32(52 < uint32(eY)))
	dE = 4
	goto aQ
n:
	if cB < -348 {
		q = float64(0)
		goto c
	}
	dG = bw & 4294967295
	bx = dE << (uint(dG) % 64)
	by = as << (uint(dG) % 64)
	cC = base.I32_wrap_i64(bw)
	cD = 8
	aZ = n + cD
	a0 = 0
	*(*int32)(unsafe.Add(b, uint32(aZ)+12)) = a0
	eZ = base.I32_div_s(cB+348, cD)
	a1 = eZ << 4
	e0 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[42]))))
	*(*int32)(unsafe.Add(b, uint32(aZ)+8)) = e0
	fk = *(*int64)(unsafe.Add(b, uint32(a1)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(aZ))) = fk
	e1 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[44]))))
	*(*int32)(unsafe.Add(b, uint32(n+28))) = e1
	dH = *(*int64)(unsafe.Add(b, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(n)+28))
	if N == a0-ag {
		goto aT
	}
	cE = 0 - (ag + N)
	if uint32(cE) <= 7 {
		goto aU
	}
	cF = a0
	bz = 0
aV:
	if 19-A < cE {
		goto aW
	}
	dI = bx
aX:
	bA = 32
	dJ = bz * (by & 4294967295)
	dK = 2147483648
	bB = bz*int64(uint64(by)>>(uint(bA)%64)) + int64(uint64(dJ)>>(uint(bA)%64)) + int64(uint64(dJ&dK+dK)>>(uint(bA)%64))
	bC = dI
	cG = cF - cC - -64
aY:
	e3 = *(*int32)(unsafe.Add(b, uint32(n)+16))
	if bC == 0 {
		goto aZ
	}
	dL = 9
a0:
	E = 32
	dM = int64(uint64(bB) >> (uint(E) % 64))
	at = 4294967295
	dN = dH & at
	dO = dM * dN
	dP = int64(uint64(dH) >> (uint(E) % 64))
	dQ = bB & at
	dR = dQ * dP
	bD = int64(uint64(dO)>>(uint(E)%64)) + dM*dP + int64(uint64(dR)>>(uint(E)%64)) + int64(uint64(dO&at+int64(uint64(dQ*dN)>>(uint(E)%64))+dR&at+2147483648)>>(uint(E)%64))
	if bD == 0 {
		goto a1
	}
	bE = bD
	bF = 0
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bE < 0 {
		bG = bF
		goto o
	}
	dS = 1
	bE = bE << (uint(dS) % 64)
	bF = bF + dS
	goto a2
aR:
	bw = 64
	goto n
aT:
	bB = by
	bC = bx
	cG = 0 - cC
	goto aY
aU:
	fl = *(*int64)(unsafe.Add(b, uint32(aX-ag<<3)))
	e2 = *(*int32)(unsafe.Add(b, uint32(aW-ag<<2)))
	cF = e2
	bz = fl
	goto aV
aW:
	dI = bx + 4
	goto aX
aZ:
	dL = 8
	goto a0
o:
	dT = bG & 4294967295
	dU = (dL + bC) << (uint(dT) % 64)
	dV = bD << (uint(dT) % 64)
	cH = cG + e3
	cI = base.I32_wrap_i64(bG)
	a2 = cH - cI
	cJ = a2 + 1202
	if uint32(cJ) <= uint32(a2+128) {
		goto a3
	}
	cK = 0
a4:
	if -1086 < a2 - -64 {
		goto a5
	}
	g = cK
a6:
	if 3 < uint32(g) {
		goto a7
	}
	dW = base.I64_extend_i32_u(4 - g)
	bH = int64(uint64(dV) >> (uint(dW) % 64))
	dX = dU>>(uint(dW)%64) + 9
	a3 = 60
a8:
	cL = 4
	if uint32(cL) <= uint32(g) {
		goto a9
	}
	cM = g
ba:
	cN = 4
	if uint32(g) <= uint32(cN) {
		goto bb
	}
	cO = g
bc:
	cP = 1
	dY = base.I64_extend_i32_u(a3)
	dZ = -1
	O = cH + cM + cO - cI - g<<(uint(cP)%32) + 1198
	au = int64(uint64(bH)>>(uint(dY)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(a3-cP))%64)+dX) <= uint64(bH&(dZ<<(uint(dY)%64)^dZ)<<3)))
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(au) {
		goto be
	}
	cQ = O - 1074
	if 971 < cQ {
		q = math.Float64frombits(uint64(0x7ff0000000000000))
		goto c
	}
	if cQ < -1074 {
		q = float64(0)
		goto c
	}
	ah = O
	av = au
	aw = base.I64_extend_i32_u(O+1) << 52
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d0 = av & 4503599627370496
	if base.B2i32(ah-1074 < -1073)|base.B2i32(d0 != 0) == 0 {
		goto bg
	}
	d1 = 0
	if d0 == d1 {
		goto bh
	}
	d2 = aw
bi:
	if ah != 0 {
		goto bj
	}
	d3 = d2
bk:
	q = base.F64_reinterpret_i64(av&4503599627370495 | d3)
	goto c
a1:
	bG = 64
	goto o
a3:
	cK = cJ
	goto a4
a5:
	g = 53
	goto a6
a7:
	bH = dV
	dX = dU
	a3 = 64 - g
	goto a8
a9:
	cM = cL
	goto ba
bb:
	cO = cN
	goto bc
be:
	O = O + 1
	au = int64(uint64(au) >> 1)
	goto bd
bg:
	ah = ah - 1
	av = av << 1
	aw = aw - 4503599627370496
	goto bf
bh:
	d2 = d1
	goto bi
bj:
	d3 = aw
	goto bk
bl:
	ff = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(ff)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = r
	e = K
	goto a
bm:
	C = i - B
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = aj + C
	cS = cR - 1
	if uint32(aj) < uint32(cS) {
		goto bo
	}
bp:
	if C == 0 {
		r = float64(0)
		goto d
	}
	cT = ai - B
	if 309 < cT {
		r = math.Float64frombits(uint64(0x7ff0000000000000))
		goto d
	}
	if cT < -323 {
		r = float64(0)
		goto d
	}
	P = aj
	U = d4
	a7 = C
	Q = B - ai
	a8 = a4
	a9 = a5
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(cR) <= uint32(P))|base.B2i32(1844674407370955160 < uint64(U)) == 0 {
		goto br
	}
	if a7 != 0 {
		goto bs
	}
	ax = U
	d5 = 0
bt:
	cU = 0 - Q
	if ax == 0 {
		goto bu
	}
	bI = ax
	bJ = d4
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bI < 0 {
		bK = bJ
		goto p
	}
	d6 = 1
	bI = bI << (uint(d6) % 64)
	bJ = bJ + d6
	goto bv
l:
	goto bm
aD:
	aj = c
	goto l
bo:
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	if e7 == 48 {
		C = C - 1
		goto bn
	}
	goto bp
d:
	m.G0 = o + 32
	goto bl
br:
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	ba = 1
	P = P + ba
	U = U*10 + base.I64_extend_i32_u(e8-48)&255
	a7 = a7 - ba
	Q = Q + ba
	a8 = a8 - 4
	a9 = a9 - 8
	goto bq
bs:
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	ax = U + base.I64_extend_i32_u(base.B2i32(52 < uint32(e9)))
	d5 = 4
	goto bt
p:
	if cU < -348 {
		r = float64(0)
		goto d
	}
	d7 = bK & 4294967295
	bL = d5 << (uint(d7) % 64)
	bM = ax << (uint(d7) % 64)
	cV = base.I32_wrap_i64(bK)
	cW = 8
	bb = o + cW
	bc = 0
	*(*int32)(unsafe.Add(b, uint32(bb)+12)) = bc
	fa = base.I32_div_s(cU+348, cW)
	bd = fa << 4
	fb = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[42]))))
	*(*int32)(unsafe.Add(b, uint32(bb)+8)) = fb
	fm = *(*int64)(unsafe.Add(b, uint32(bd)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(bb))) = fm
	fc = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[44]))))
	*(*int32)(unsafe.Add(b, uint32(o+28))) = fc
	d8 = *(*int64)(unsafe.Add(b, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(o)+28))
	if Q == bc-ak {
		goto bw
	}
	cX = 0 - (ak + Q)
	if uint32(cX) <= 7 {
		goto bx
	}
	cY = bc
	bN = 0
by:
	if 19-C < cX {
		goto bz
	}
	d9 = bL
bA:
	bO = 32
	ea = bN * (bM & 4294967295)
	eb = 2147483648
	bP = bN*int64(uint64(bM)>>(uint(bO)%64)) + int64(uint64(ea)>>(uint(bO)%64)) + int64(uint64(ea&eb+eb)>>(uint(bO)%64))
	bQ = d9
	cZ = cY - cV - -64
bB:
	fe = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if bQ == 0 {
		goto bC
	}
	ec = 9
bD:
	F = 32
	ed = int64(uint64(bP) >> (uint(F) % 64))
	ay = 4294967295
	ee = d8 & ay
	ef = ed * ee
	eg = int64(uint64(d8) >> (uint(F) % 64))
	eh = bP & ay
	ei = eh * eg
	bR = int64(uint64(ef)>>(uint(F)%64)) + ed*eg + int64(uint64(ei)>>(uint(F)%64)) + int64(uint64(ef&ay+int64(uint64(eh*ee)>>(uint(F)%64))+ei&ay+2147483648)>>(uint(F)%64))
	if bR == 0 {
		goto bE
	}
	bS = bR
	bT = 0
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bS < 0 {
		bU = bT
		goto q
	}
	ej = 1
	bS = bS << (uint(ej) % 64)
	bT = bT + ej
	goto bF
bu:
	bK = 64
	goto p
bw:
	bP = bM
	bQ = bL
	cZ = 0 - cV
	goto bB
bx:
	fn = *(*int64)(unsafe.Add(b, uint32(a9-ak<<3)))
	fd = *(*int32)(unsafe.Add(b, uint32(a8-ak<<2)))
	cY = fd
	bN = fn
	goto by
bz:
	d9 = bL + 4
	goto bA
bC:
	ec = 8
	goto bD
q:
	ek = bU & 4294967295
	el = (ec + bQ) << (uint(ek) % 64)
	em = bR << (uint(ek) % 64)
	c0 = cZ + fe
	c1 = base.I32_wrap_i64(bU)
	be = c0 - c1
	c2 = be + 1202
	if uint32(c2) <= uint32(be+128) {
		goto bG
	}
	c3 = 0
bH:
	if -1086 < be - -64 {
		goto bI
	}
	h = c3
bJ:
	if 3 < uint32(h) {
		goto bK
	}
	en = base.I64_extend_i32_u(4 - h)
	bV = int64(uint64(em) >> (uint(en) % 64))
	eo = el>>(uint(en)%64) + 9
	bf = 60
bL:
	c4 = 4
	if uint32(c4) <= uint32(h) {
		goto bM
	}
	c5 = h
bN:
	c6 = 4
	if uint32(h) <= uint32(c6) {
		goto bO
	}
	c7 = h
bP:
	c8 = 1
	ep = base.I64_extend_i32_u(bf)
	eq = -1
	R = c0 + c5 + c7 - c1 - h<<(uint(c8)%32) + 1198
	az = int64(uint64(bV)>>(uint(ep)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bf-c8))%64)+eo) <= uint64(bV&(eq<<(uint(ep)%64)^eq)<<3)))
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(az) {
		goto bR
	}
	c9 = R - 1074
	if 971 < c9 {
		r = math.Float64frombits(uint64(0x7ff0000000000000))
		goto d
	}
	if c9 < -1074 {
		r = float64(0)
		goto d
	}
	al = R
	aA = az
	aB = base.I64_extend_i32_u(R+1) << 52
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = aA & 4503599627370496
	if base.B2i32(al-1074 < -1073)|base.B2i32(er != 0) == 0 {
		goto bT
	}
	es = 0
	if er == es {
		goto bU
	}
	et = aB
bV:
	if al != 0 {
		goto bW
	}
	eu = et
bX:
	r = base.F64_reinterpret_i64(aA&4503599627370495 | eu)
	goto d
bE:
	bU = 64
	goto q
bG:
	c3 = c2
	goto bH
bI:
	h = 53
	goto bJ
bK:
	bV = em
	eo = el
	bf = 64 - h
	goto bL
bM:
	c5 = c4
	goto bN
bO:
	c7 = c6
	goto bP
bR:
	R = R + 1
	az = int64(uint64(az) >> 1)
	goto bQ
bT:
	al = al - 1
	aA = aA << 1
	aB = aB - 4503599627370496
	goto bS
bU:
	et = es
	goto bV
bW:
	eu = aB
	goto bX
aA:
	am = da
	goto aB
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, C, D, af, c, E, F, ag, G, ah, ai, aj, H, ak, al int32
	var am, an, ao, I, ap, aq, ar, as, d, t, at, au, i, av, J, aw int32
	var ax, ay, az, u, h, K, f, aA, aB, aC, n, v, L, e, aD, aE int32
	var aF, j, aG, k, w, N, aH, aI, O, P, aJ, o, aK, aL, aM, Q int32
	var R, aN, q, aO, aP, S, T, aQ, aR, r, x, aS, U, aT, V, W int32
	var y, z, aU, aV, aW, l, aX, aY, X, A, Y, Z, aa, ab, aZ, ac int32
	var s, a0, a1, a2, a3, B, a4, a5, ad, p int32
	ae = m.G0
	g = ae - 32
	m.G0 = g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 10 {
		goto t
	}
	c = l1
	E = C
u:
	switch E & 255 {
	case 0:
		goto b
	default:
	case 6:
		goto v
	case 7:
		goto i
	case 8:
		goto w
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa == 10 {
		goto x
	}
	ac = c
	s = aa
y:
	if s == 0 {
		goto z
	}
	if s == 8 {
		goto A
	}
	m.StepsLeft = b - 1
	a3 = Fn9606(m, s)
	a = m.M
	b = m.StepsLeft
	B = a3
j:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8609826, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a5 != 0 {
		goto d
	}
b:
	p = 0
e:
	m.G0 = g + 32
	m.StepsLeft = b
	return p
d:
	p = 1
	goto e
f:
	if d == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad & -97
	goto b
g:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = aB
	v = aC
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto C
	}
	if f == d {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z & -97
	goto f
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(av) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	J = Fn11462(m, i)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ax&64 == 0 {
		goto E
	}
	u = J
F:
	if u == 0 {
		goto f
	}
	h = u
G:
	if h == d {
		f = h
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K&96 != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K | 32
	f = h
	goto g
l:
	if d != 0 {
		goto H
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if au != 7 {
		goto b
	}
	goto k
I:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	goto l
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	d = ao
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	m.StepsLeft = b - 1
	Fn9110(m, 0, 8192, 8805959, g+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	if am != 0 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch an - 7 {
	case 0:
		goto i
	case 1:
		goto I
	default:
		goto b
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	G = Fn5591(m, F+16, ag, l3, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aj&64 != 0 {
		goto J
	}
	H = 262
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	if ak == 0 {
		goto b
	}
	goto d
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	c = D + 8
	E = af
	goto u
a:
	m.StepsLeft = b
	return 0
J:
	H = 6
	goto K
H:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&32 != 0 {
		goto d
	}
	if t&64 == 0 {
		goto L
	}
M:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if at == 7 {
		goto k
	}
	f = d
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t | 32
	goto M
D:
	h = i
	goto G
E:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay - 1
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	u = az
	goto F
m:
	n = n + (aA<<1&8 ^ 24)
	v = v - 1
	goto B
C:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if L != 12 {
		goto N
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aD != 10 {
		l = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if aF != 6 {
		l = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if aG&64 != 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+184))
	S = *(*int32)(unsafe.Add(a, uint32(aP+(e-j-32)>>2)))
	if S != 0 {
		z = S
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(T)+104))
	r = aR
	x = aQ * 24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto Q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if aS != 0 {
		goto R
	}
S:
	V = 24
	r = r + V
	x = x - V
	goto P
c:
	m.StepsLeft = b - 1
	aX = Fn5619(m, l0, l, l2, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto m
	}
	if f == d {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X&64 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X & -97
o:
	A = 1
	if d == 0 {
		p = A
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y&64 != 0 {
		p = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -97
	p = A
	goto e
N:
	if L != 0 {
		l = n
		goto c
	}
	goto m
n:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if aU&33554431 == 0 {
		l = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn10277(m, aV+24, z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	l = e
	goto c
p:
	if y == 0 {
		l = e
		goto c
	}
	z = y
	goto n
O:
	k = j
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = (e - k - 32) >> 4
	if w < 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aH <= w {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+184))
	O = *(*int32)(unsafe.Add(a, uint32(aI+w<<2)))
	if O == 0 {
		R = k
		goto r
	}
	q = O
h:
	y = q
	goto p
r:
	m.StepsLeft = b - 1
	aN = Fn11806(m, R, e)
	a = m.M
	b = m.StepsLeft
	q = aN
	goto h
U:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	Q = *(*int32)(unsafe.Add(a, uint32(aM+(e-o-32)>>2)))
	if Q != 0 {
		q = Q
		goto h
	}
	R = o
	goto r
q:
	P = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aJ < P {
		q = P
		goto h
	}
	m.StepsLeft = b - 1
	o = Fn11698(m, k)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if aK&64 != 0 {
		k = o
		goto T
	}
	goto U
V:
	y = W
	goto p
s:
	goto V
Q:
	W = 0
	goto s
R:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if aT == e-j {
		W = U
		goto s
	}
	goto S
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = ab + 8
	s = aZ
	goto y
z:
	B = 8631063
	goto j
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	B = a2 + 16
	goto j
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, v, w, x, y, z, k, A, B, C, h, f, d, D, E int32
	var F, G, H, I, J, e, l, g, K, L, N, O, P, Q, R, S int32
	var n, T, U, V, o, W, X, i, Y, Z, p, aa, ab, q, ac, ad int32
	var ae, j, r, af, s, ag, ah, ai, t, aj, ak, al int32
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l1 == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if x&16 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	y = Fn5590(m, l2, b+12, b+8, l1+4)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = 1126769691
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 4
f:
	h = l0
	f = l1 - 1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != -1 {
		goto h
	}
	if l3 == 0 {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag&1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ah = Fn5590(m, l2, b+12, b+8, 1)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = 15
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 1
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = al
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	B = Fn5590(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	goto f
a:
	m.StepsLeft = c
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(d) <= 1105 {
		goto i
	}
	if uint32(d+-8192) <= 1645 {
		goto j
	}
	if uint32(d-12032) <= 1245 {
		goto k
	}
	if uint32(d-19712) <= 21148 {
		goto l
	}
	if uint32(d-43776) <= 11427 {
		goto m
	}
	if uint32(d-63488) <= 523 {
		goto n
	}
	if 230 < uint32(d-65280) {
		e = 0
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[46]))))
	e = J
c:
	if uint32(e&255) < 161 {
		goto o
	}
	l = e - 32896
p:
	if uint32(e) < 41216 {
		goto q
	}
	g = l
r:
	if base.B2i32(uint32(g) <= 32896)&base.B2i32(8352 < uint32(g-128)) == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = S & 1
	if uint32(g) <= 127 {
		goto t
	}
	if n == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	ac = Fn5590(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = ae
v:
	r = 8
	af = g<<(uint(r)%32) | int32(uint32(g&65280)>>(uint(r)%32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	s = j + 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
x:
	h = h + 4
	f = f - 1
	goto g
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[47]))))
	e = D
	goto c
j:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[48]))))
	e = E
	goto c
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[49]))))
	e = F
	goto c
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[50]))))
	e = G
	goto c
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[51]))))
	e = H
	goto c
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[52]))))
	e = I
	goto c
o:
	l = d
	goto p
q:
	g = d
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = L
	m.StepsLeft = c - 1
	Fn5877(m, d, 3866, l2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	m.StepsLeft = c - 1
	Q = Fn5590(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto x
	}
	goto b
t:
	if n == 0 {
		goto y
	}
	m.StepsLeft = c - 1
	U = Fn5590(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = 15
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = X & -2
	i = o + 1
z:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(g)
	s = i + 1
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = T
	goto z
u:
	m.StepsLeft = c - 1
	Y = Fn5590(m, l2, b+12, b+8, f+3)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = 14
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab | q
	j = p + q
	goto v
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var bc, g, bd, ah, ai, aj, be, h, ak, c, b, i, Y, Q, p, al int32
	var am, an, A, Z, ao, bf, ap, q, aq, ar, as, B, at, au, r, av int32
	var aw, ax, C, D, s, R, ay, aa, l, az, bg, aA, bh, aB, e, bi int32
	var S, t, aC, aD, aE, E, ab, aF, bj, aG, u, aH, aI, aJ, F, aK int32
	var aL, v, aM, aN, aO, G, H, aP, w, T, aQ, ac, n, aR, bk, aS int32
	var bl, aT, f, bm, I, ad, J, K, U, aU, aV, bn, V, x, aW, aX int32
	var aY, L, ae, aZ, bo, a0, y, a1, a2, a3, N, a4, z, W, a5, af int32
	var o, a6, bp, a7, bq, a8, O, P, ag, a9, br, X, ba, j, k, bb int32
	bc = m.G0
	g = bc - 16
	m.G0 = g
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	aj = 1
	be = int32(uint32(ai) >> (uint(aj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(be)
	h = bd + ah
	ak = l2 + l3<<2 - 4
	c = l2
	b = ah
	i = ai & aj
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(h) <= uint32(b))|base.B2i32(uint32(ak) <= uint32(c)) != 0 {
		J = b
		K = c
		U = i
		goto p
	}
	if i == 0 {
		goto r
	}
	Y = 1
	if ak-c < 16 {
		J = b
		K = c
		U = Y
		goto p
	}
	Q = b + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al = p - 65
	if uint32(al&255) < 26 {
		A = al
		goto c
	}
	if uint32((p-97)&255) <= 25 {
		goto s
	}
	am = 255
	if uint32((p-48)&am) <= 9 {
		goto t
	}
	an = p - 43
	if 2 < uint32(an&255) {
		A = am
		goto c
	}
	A = int32(base.Ui32(int32(16531262)) >> (uint(an<<3&248) % 32))
c:
	Z = A & 255
	if 252 <= uint32(Z) {
		goto u
	}
	if Q == h {
		X = c
		goto n
	}
	ap = b + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aq = q - 65
	if uint32(aq&255) < 26 {
		B = aq
		goto d
	}
	if uint32((q-97)&255) <= 25 {
		goto v
	}
	ar = 255
	if uint32((q-48)&ar) <= 9 {
		goto w
	}
	as = q - 43
	if 2 < uint32(as&255) {
		B = ar
		goto d
	}
	B = int32(base.Ui32(int32(16531262)) >> (uint(as<<3&248) % 32))
d:
	at = B & 255
	if base.B2i32(h == ap)|base.B2i32(251 < uint32(at)) != 0 {
		j = c
		k = ap
		goto a
	}
	au = b + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	av = r - 65
	if uint32(av&255) < 26 {
		C = av
		goto e
	}
	if uint32((r-97)&255) <= 25 {
		goto x
	}
	aw = 255
	if uint32((r-48)&aw) <= 9 {
		goto y
	}
	ax = r - 43
	if 2 < uint32(ax&255) {
		C = aw
		goto e
	}
	C = int32(base.Ui32(int32(16531262)) >> (uint(ax<<3&248) % 32))
e:
	D = C & 255
	if 252 <= uint32(D) {
		j = c
		k = au
		goto a
	}
	s = at<<4 | Z<<10 | int32(uint32(D)>>2)
	R = g + 14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aa = s & 64512
	l = c
	az = base.B2i32(ay == 0)
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if az == 0 {
		goto A
	}
	if aa != 56320 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	e = l + 4
f:
	if au == h {
		goto C
	}
	S = b + 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aC = t - 65
	if uint32(aC&255) < 26 {
		E = aC
		goto g
	}
	if uint32((t-97)&255) <= 25 {
		goto D
	}
	aD = 255
	if uint32((t-48)&aD) <= 9 {
		goto E
	}
	aE = t - 43
	if 2 < uint32(aE&255) {
		E = aD
		goto g
	}
	E = int32(base.Ui32(int32(16531262)) >> (uint(aE<<3&248) % 32))
g:
	ab = E & 255
	if 252 <= uint32(ab) {
		goto F
	}
	if S == h {
		X = e
		goto n
	}
	aG = b + 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aH = u - 65
	if uint32(aH&255) < 26 {
		F = aH
		goto h
	}
	if uint32((u-97)&255) <= 25 {
		goto G
	}
	aI = 255
	if uint32((u-48)&aI) <= 9 {
		goto H
	}
	aJ = u - 43
	if 2 < uint32(aJ&255) {
		F = aI
		goto h
	}
	F = int32(base.Ui32(int32(16531262)) >> (uint(aJ<<3&248) % 32))
h:
	aK = F & 255
	if base.B2i32(h == aG)|base.B2i32(251 < uint32(aK)) != 0 {
		j = e
		k = aG
		goto a
	}
	aL = b + 6
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aM = v - 65
	if uint32(aM&255) < 26 {
		G = aM
		goto i
	}
	if uint32((v-97)&255) <= 25 {
		goto I
	}
	aN = 255
	if uint32((v-48)&aN) <= 9 {
		goto J
	}
	aO = v - 43
	if 2 < uint32(aO&255) {
		G = aN
		goto i
	}
	G = int32(base.Ui32(int32(16531262)) >> (uint(aO<<3&248) % 32))
i:
	H = G & 255
	if 252 <= uint32(H) {
		j = e
		k = aL
		goto a
	}
	aP = 14
	w = (ab<<8 | D<<(uint(aP)%32) | aK<<2 | int32(uint32(H)>>4)) & 65535
	T = g + aP
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	ac = w & 64512
	n = e
	aR = base.B2i32(aQ == 0)
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if aR == 0 {
		goto L
	}
	if ac != 56320 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	f = n + 4
j:
	if aL != h {
		goto N
	}
	if H&15 != 0 {
		I = f
		goto o
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bm == 0 {
		ad = f
		goto q
	}
	I = f
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = -1
	ad = I + 4
q:
	J = h
	K = ad
	U = Y
p:
	aU = 0
	if base.B2i32(U == aU)|base.B2i32(J != h) == aU {
		goto O
	}
	aV = K
P:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn<<1 + U
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - J
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = g + 16
	m.StepsLeft = d
	return (aV - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(bb)
	c = j + 4
	b = k
	i = bb
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = -1
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ba)
	c = X + 4
	b = h
	i = ba
	goto b
r:
	P = b + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag == 38 {
		goto Q
	}
	if uint32((ag-32)&255) <= 94 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
S:
	c = c + 4
	b = P
	i = 0
	goto b
N:
	V = b + 7
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aW = x - 65
	if uint32(aW&255) < 26 {
		L = aW
		goto k
	}
	if uint32((x-97)&255) <= 25 {
		goto T
	}
	aX = 255
	if uint32((x-48)&aX) <= 9 {
		goto U
	}
	aY = x - 43
	if 2 < uint32(aY&255) {
		L = aX
		goto k
	}
	L = int32(base.Ui32(int32(16531262)) >> (uint(aY<<3&248) % 32))
k:
	ae = L & 255
	if 252 <= uint32(ae) {
		goto V
	}
	if V == h {
		X = f
		goto n
	}
	a0 = b + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a1 = y - 65
	if uint32(a1&255) < 26 {
		N = a1
		goto l
	}
	if uint32((y-97)&255) <= 25 {
		goto W
	}
	a2 = 255
	if uint32((y-48)&a2) <= 9 {
		goto X
	}
	a3 = y - 43
	if 2 < uint32(a3&255) {
		N = a2
		goto l
	}
	N = int32(base.Ui32(int32(16531262)) >> (uint(a3<<3&248) % 32))
l:
	a4 = N & 255
	if 252 <= uint32(a4) {
		j = f
		k = a0
		goto a
	}
	z = (ae<<6 | H<<12 | a4) & 65535
	W = g + 14
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	af = z & 64512
	o = f
	a6 = base.B2i32(a5 == 0)
Y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if a6 == 0 {
		goto Z
	}
	if af != 56320 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	O = o + 4
m:
	c = O
	b = a0
	i = Y
	goto b
s:
	A = p - 71
	goto c
t:
	A = p + 4
	goto c
u:
	if Z == 255 {
		j = c
		k = Q
		goto a
	}
	ao = 0
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bf == ao {
		b = Q
		i = ao
		goto b
	}
	j = c
	k = Q
	goto a
v:
	B = q - 71
	goto d
w:
	B = q + 4
	goto d
x:
	C = r - 71
	goto e
y:
	C = r + 4
	goto e
A:
	if aa == 56320 {
		aA = 1023
		*(*int32)(unsafe.Add(a, uint32(c))) = s&aA | ay&aA<<10 + 65536
		bh = 0
		*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bh)
		e = c + 4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bg)
	l = l + 4
	az = 1
	goto z
ab:
	aB = l + 4
	if base.B2i32(s == 38)|base.B2i32(94 < uint32((s-32)&65535)) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	e = aB
	goto f
B:
	if aa != 55296 {
		goto ab
	}
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(s)
	e = l
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	e = aB
	goto f
C:
	if D&3 != 0 {
		I = e
		goto o
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bi != 0 {
		I = e
		goto o
	}
	ad = e
	goto q
D:
	E = t - 71
	goto g
E:
	E = t + 4
	goto g
F:
	if D&3|base.B2i32(ab == 255) != 0 {
		j = e
		k = S
		goto a
	}
	aF = 0
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bj == aF {
		c = e
		b = S
		i = aF
		goto b
	}
	j = e
	k = S
	goto a
G:
	F = u - 71
	goto h
H:
	F = u + 4
	goto h
I:
	G = v - 71
	goto i
J:
	G = v + 4
	goto i
L:
	if ac == 56320 {
		aS = 1023
		*(*int32)(unsafe.Add(a, uint32(e))) = w&aS | aQ&aS<<10 + 65536
		bl = 0
		*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bl)
		f = e + 4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bk)
	n = n + 4
	aR = 1
	goto K
ad:
	aT = n + 4
	if base.B2i32(w == 38)|base.B2i32(94 < uint32((w-32)&65535)) == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	f = aT
	goto j
M:
	if ac != 55296 {
		goto ad
	}
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(w)
	f = n
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	f = aT
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	aV = K + 4
	goto P
T:
	L = x - 71
	goto k
U:
	L = x + 4
	goto k
V:
	if H&15|base.B2i32(ae == 255) != 0 {
		j = f
		k = V
		goto a
	}
	aZ = 0
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bo == aZ {
		c = f
		b = V
		i = aZ
		goto b
	}
	j = f
	k = V
	goto a
W:
	N = y - 71
	goto l
X:
	N = y + 4
	goto l
Z:
	if af == 56320 {
		a7 = 1023
		*(*int32)(unsafe.Add(a, uint32(f))) = z&a7 | a5&a7<<10 + 65536
		bq = 0
		*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bq)
		O = f + 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bp)
	o = o + 4
	a6 = 1
	goto Y
af:
	a8 = o + 4
	if base.B2i32(z == 38)|base.B2i32(94 < uint32((z-32)&65535)) == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	O = a8
	goto m
aa:
	if af != 55296 {
		goto af
	}
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(z)
	O = o
	goto m
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	O = a8
	goto m
Q:
	a9 = 1
	if uint32(h) <= uint32(P) {
		b = P
		i = a9
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if br != 45 {
		b = P
		i = a9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 38
	c = c + 4
	b = b + 2
	i = 0
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	goto S
}
func Fn6036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Q, c, f, k, R, S, d, e, T, U, V, W, X, h, Y int32
	var Z, B, C, D, aa, ab, E, i, F, G, g, j, t, ac, ad, ae int32
	var l, u, af, n, ag, ah, ai, aj, ak, al, o, am, p, an, H, ao int32
	var q, I, ap, r, aq, ar, v, as, at, w, au, av, J, aw, K, x int32
	var y, ax, ay, az, L, aA, aB, aC, aD, aE, aF, aG, N, aH, aI, aJ int32
	var aK, aL, aM, aN, O, aO, aP, aQ int32
	var aR, P, aS, aT, z, aU int64
	var A, aV, aW float64
	s = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	if l4 != 0 {
		goto i
	}
	f = s
j:
	k = f + l1
	if k != 0 {
		goto k
	}
	d = s
l:
	if l4 != 0 {
		goto m
	}
	i = s
n:
	F = 0
	if F < l1 {
		goto o
	}
	G = F
p:
	g = l2
	j = d + f<<4
	t = G
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	if ap&4 == 0 {
		w = I
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, r, ar, int32(156))
	v = *(*int32)(unsafe.Add(a, uint32(r)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if as&64 != 0 {
		w = r
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
	w = r
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = 0
	m.StepsLeft = b - 1
	Fn10206(m, w, au, av, c, k, d, J, J)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
t:
	if l4 != 0 {
		goto u
	}
	L = 0
v:
	if L == 0 {
		goto w
	}
	if i == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aL == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn12033(m, aM+8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
d:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aP == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	f = 2
	goto j
k:
	m.StepsLeft = b - 1
	R = Fn9574(m, k, 16, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		d = R
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	e = Fn14077(m, l3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	h = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	aR = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aR
	B = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	C = h
	D = B
z:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = ab + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	i = e
	goto n
x:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = W
	D = X
	goto z
o:
	G = l1
	goto p
r:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad&63)+uint32(_consts[55]))))
	switch ae - 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	case 4:
		q = 1
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aj = Fn14045(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	o = Fn14046(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn9571(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	H = p + 16
	if o != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(o+H))) = uint8(ao)
	q = 262
f:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = q
	g = g + 4
	j = j + 16
	t = t - 1
	goto q
B:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aV = Fn14048(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(j))) = aV
	q = 5
	goto f
A:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	P = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if u&36 != 0 {
		goto E
	}
	if u&8 != 0 {
		goto F
	}
	if u&18 == 0 {
		z = P
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if af == 0 {
		z = P
		goto h
	}
	m.StepsLeft = b - 1
	aT = Fn13933(m, l)
	a = m.M
	b = m.StepsLeft
	z = aT
h:
	n = base.I32_wrap_i64(z)
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	q = 4
	goto f
E:
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	n = base.I32_wrap_i64(aS)
	goto c
F:
	A = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(A, float64(-9.223372036854775e+18)) != 0 {
		goto G
	}
	if base.F64_gt(A, float64(9.223372036854775e+18)) != 0 {
		goto H
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
	goto c
G:
	n = 0
	goto c
H:
	n = -1
	goto c
C:
	base.MemoryCopy(m, H, aj, o)
	goto D
s:
	if k < f {
		goto I
	}
	K = k
J:
	x = K - f
	y = d + f<<4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto L
	}
	if l4 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto t
I:
	K = f
	goto J
L:
	m.StepsLeft = b - 1
	Fn12033(m, y)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = x - 1
	y = y + 16
	goto K
M:
	m.StepsLeft = b - 1
	Fn12033(m, d+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto N
u:
	L = l2
	goto v
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aA {
	case 0:
		goto O
	case 1:
		goto P
	default:
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	}
	m.StepsLeft = b - 1
	aF = Fn11861(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
S:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	Fn14063(m, l3, N+16, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12033(m, i)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
O:
	m.StepsLeft = b - 1
	Fn14060(m, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
R:
	aW = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn14059(m, l3, aW)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
P:
	m.StepsLeft = b - 1
	Fn14062(m, l3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn14061(m, l3, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, cr, I, cs, bd, J, ax, K, ct, be, L, ay, N, cu, az, O int32
	var aA, P, cv, bf, bg, f, g, D, cw, Q, aB, cx, bh, bi, bj, bk int32
	var aC, bl, aD, p, q, R, bm, cy, bn, bo, h, bp, cz, aE, cA, cB int32
	var cC, cD, cE, bq, br, cF, bs, cG, cH, aF, r, cI, bt, s, aG, aH int32
	var aI, bu, bv, bw, aJ, bx, aK, by, bz, cJ, cK, aL, t, cL, bA, u int32
	var aM, aN, aO, bB, bC, bD, aP, bE, aQ, bF, bG, bH, bI, S, T, cM int32
	var U, aR, V, cN, W, aS, X, cO, bJ, Y, aT, Z, cP, bK, i, j int32
	var E, cQ, aa, aU, cR, bL, bM, bN, bO, aV, bP, aW, v, w, ab, bQ int32
	var cS, bR, bS, bT, c, bU, bV, ac, d, ad, cT, ae, aX, af, cU, ag int32
	var aY, ah, cV, bW, ai, aZ, aj, cW, bX, k, l, F, cX, ak, a0, cY int32
	var bY, bZ, b0, b1, a1, b2, a2, x, y, al, b3, cZ, b4, b5, b6, e int32
	var am, c0, b7, an, a3, ao, c1, b8, ap, a4, aq, c2, a5, ar, a6, as int32
	var c3, b9, ca, n, o, G, c4, at, a7, c5, cb, cc, cd, ce, a8, cf int32
	var a9, z, A, au, cg, c6, ch, ci, ba, cj, c7, c8, c9, ck, da, db int32
	var dc, cl, cm, dd, av, cn, B, C, aw, de, df, bb, dg, dh, H, co int32
	var cp, cq int32
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc
	if uint32(l1) < 2 {
		H = -1
		goto b
	}
	m.StepsLeft = b - 1
	Fn6210(m)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto m
	}
	I = 0
	if base.B2i32(l0&3 == I)|base.B2i32(l1 == I) == I {
		goto A
	}
	f = l0
	g = l1
	D = base.B2i32(l1 != I)
h:
	if D == 0 {
		goto r
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(47 == cw)|base.B2i32(uint32(g) < 4) == 0 {
		goto B
	}
	bl = f
	aD = g
C:
	if aD == 0 {
		goto r
	}
	p = bl
	q = aD
c:
	R = p
	bm = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 47 == cy {
		goto E
	}
	bn = 1
	bo = bm - bn
	if bo != 0 {
		R = R + bn
		bm = bo
		goto D
	}
r:
	h = 0
F:
	if base.B2i32(h == 0)|base.B2i32(l0 == h) != 0 {
		goto n
	}
	bp = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(h-bp))))
	aE = h - l0
	if base.B2i32(cz != 58)|base.B2i32(uint32(l1-bp) <= uint32(aE)) != 0 {
		goto s
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cA != 47 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
i:
	m.StepsLeft = b
	return -1
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	co = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = co
	m.StepsLeft = b
	return co
b:
	m.StepsLeft = b
	return H
m:
	m.StepsLeft = b
	return 0
n:
	cE = *(*int32)(unsafe.Add(a, _consts[56]))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if cE|bq&1 == 0 {
		goto d
	}
	if l6 != 0 {
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, _consts[58]))
	cH = *(*int32)(unsafe.Add(a, _consts[59]))
	aF = cG * 24
	r = cH
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		goto I
	}
	if bq&1 == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[60]))
	cK = *(*int32)(unsafe.Add(a, _consts[61]))
	aL = cJ * 24
	t = cK
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if cL == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if uint32(l1) < uint32(u) {
		goto o
	}
	aM = 0
	if u == aM {
		aQ = aM
		goto u
	}
	aN = l0
	aO = bA + 16
	bB = u
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bC == bD {
		goto L
	}
	aQ = bC - bD
u:
	if aQ != 0 {
		goto o
	}
	if l1 == u {
		B = l1
		C = t
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u))))
	if base.B2i32(bF == 0)|base.B2i32(bF == 47) != 0 {
		goto M
	}
o:
	bG = 24
	aL = aL - bG
	t = t + bG
	goto J
A:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cs == 47 {
		goto N
	}
	bd = 1
	J = l1 - bd
	ax = 0
	K = l0 + bd
	if base.B2i32(K&3 == ax)|base.B2i32(J == ax) != 0 {
		f = K
		g = J
		D = base.B2i32(J != ax)
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ct == 47 {
		p = K
		q = J
		goto c
	}
	be = 2
	L = l1 - be
	ay = 0
	N = l0 + be
	if base.B2i32(N&3 == ay)|base.B2i32(L == ay) != 0 {
		f = N
		g = L
		D = base.B2i32(L != ay)
		goto h
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cu == 47 {
		p = N
		q = L
		goto c
	}
	az = 3
	O = l1 - az
	aA = 0
	P = l0 + az
	if base.B2i32(P&az == aA)|base.B2i32(O == aA) != 0 {
		f = P
		g = O
		D = base.B2i32(O != aA)
		goto h
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cv == 47 {
		p = P
		q = O
		goto c
	}
	bf = 4
	bg = l1 - bf
	f = l0 + bf
	g = bg
	D = base.B2i32(bg != 0)
	goto h
N:
	p = l0
	q = l1
	goto c
B:
	Q = f
	aB = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	bh = cx ^ 791621423
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		p = Q
		q = aB
		goto c
	}
	bj = 4
	bk = Q + bj
	aC = aB - bj
	if 3 < uint32(aC) {
		Q = bk
		aB = aC
		goto O
	}
	bl = bk
	aD = aC
	goto C
E:
	h = R
	goto F
s:
	m.StepsLeft = b - 1
	cB = Fn11430(m, 75568436, l0, aE)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if cC != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	cD = Fn11430(m, 75568664, l0, aE)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto t
	}
	goto n
a:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + (B - de)
	df = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = df
	bb = 0
	switch l4 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		H = bb
		goto b
	default:
		goto i
	}
d:
	bH = l0 + l1
	bI = 1
	S = l0 + bI
	T = 0
	if base.B2i32(S&3 == T)|base.B2i32(l1 == T) == T {
		goto R
	}
	i = S
	j = l1
	E = base.B2i32(l1 != T)
j:
	if E == 0 {
		goto v
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(46 == cQ)|base.B2i32(uint32(j) < 4) == 0 {
		goto S
	}
	bP = i
	aW = j
T:
	if aW == 0 {
		goto v
	}
	v = bP
	w = aW
e:
	ab = v
	bQ = w
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 46 == cS {
		goto V
	}
	bR = 1
	bS = bQ - bR
	if bS != 0 {
		ab = ab + bR
		bQ = bS
		goto U
	}
v:
	bT = 0
W:
	c = bT
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		H = -1
		goto b
	}
	if l0 == c {
		goto w
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if bU != 0 {
		goto X
	}
	bV = 0
Y:
	if bV != 0 {
		goto w
	}
	ac = c + 1
	d = bH - bI - c
	ad = 0
	if base.B2i32(ac&3 == ad)|base.B2i32(d == ad) == ad {
		goto Z
	}
	k = ac
	l = d
	F = base.B2i32(d != ad)
k:
	if F == 0 {
		goto x
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(46 == cX)|base.B2i32(uint32(l) < 4) == 0 {
		goto aa
	}
	b2 = k
	a2 = l
ab:
	if a2 == 0 {
		goto x
	}
	x = b2
	y = a2
f:
	al = x
	b3 = y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if 46 == cZ {
		goto ad
	}
	b4 = 1
	b5 = b3 - b4
	if b5 != 0 {
		al = al + b4
		b3 = b5
		goto ac
	}
x:
	b6 = 0
ae:
	c = b6
	goto p
G:
	m.StepsLeft = b - 1
	br = Fn11430(m, 75568388, l0, l1)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		B = l1
		C = br
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if cF != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	bs = Fn11430(m, 75568708, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		B = l1
		C = bs
		goto a
	}
	goto d
af:
	B = s
	C = r
	goto a
I:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cI == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r+20)))
	s = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if uint32(l1) < uint32(s) {
		goto q
	}
	aG = 0
	if s == aG {
		aK = aG
		goto y
	}
	aH = l0
	aI = bt + 16
	bu = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bv == bw {
		goto ah
	}
	aK = bv - bw
y:
	if aK != 0 {
		goto q
	}
	if l1 == s {
		B = l1
		C = r
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if base.B2i32(by == 0)|base.B2i32(by == 47) != 0 {
		goto af
	}
q:
	bz = 24
	aF = aF - bz
	r = r + bz
	goto H
ah:
	aJ = 1
	bx = bu - aJ
	if bx != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bu = bx
		goto ag
	}
	aK = aG
	goto y
M:
	B = u
	C = t
	goto a
L:
	aP = 1
	bE = bB - aP
	if bE != 0 {
		aN = aN + aP
		aO = aO + aP
		bB = bE
		goto K
	}
	aQ = aM
	goto u
R:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cM == 46 {
		goto ai
	}
	U = l1 - 1
	aR = 0
	V = l0 + 2
	if base.B2i32(V&3 == aR)|base.B2i32(U == aR) != 0 {
		i = V
		j = U
		E = base.B2i32(U != aR)
		goto j
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cN == 46 {
		v = V
		w = U
		goto e
	}
	W = l1 - 2
	aS = 0
	cp = 3
	X = l0 + cp
	if base.B2i32(X&cp == aS)|base.B2i32(W == aS) != 0 {
		i = X
		j = W
		E = base.B2i32(W != aS)
		goto j
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cO == 46 {
		v = X
		w = W
		goto e
	}
	bJ = 3
	Y = l1 - bJ
	aT = 0
	Z = l0 + 4
	if base.B2i32(Z&bJ == aT)|base.B2i32(Y == aT) != 0 {
		i = Z
		j = Y
		E = base.B2i32(Y != aT)
		goto j
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cP == 46 {
		v = Z
		w = Y
		goto e
	}
	bK = l1 - 4
	i = l0 + 5
	j = bK
	E = base.B2i32(bK != 0)
	goto j
ai:
	v = S
	w = l1
	goto e
S:
	aa = i
	aU = j
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	bL = cR ^ 774778414
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		v = aa
		w = aU
		goto e
	}
	bN = 4
	bO = aa + bN
	aV = aU - bN
	if 3 < uint32(aV) {
		aa = bO
		aU = aV
		goto aj
	}
	bP = bO
	aW = aV
	goto T
V:
	bT = ab
	goto W
w:
	e = bH - c
	am = 0
	if base.B2i32(c&3 == am)|base.B2i32(e == am) == am {
		goto ak
	}
	n = c
	o = e
	G = base.B2i32(e != am)
l:
	if G == 0 {
		goto z
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(47 == c4)|base.B2i32(uint32(o) < 4) == 0 {
		goto al
	}
	cf = n
	a9 = o
am:
	if a9 == 0 {
		goto z
	}
	z = cf
	A = a9
g:
	au = z
	cg = A
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 47 == c6 {
		goto ao
	}
	ch = 1
	ci = cg - ch
	if ci != 0 {
		au = au + ch
		cg = ci
		goto an
	}
z:
	ba = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if ba == 0 {
		goto aq
	}
	ck = ba - c
	*(*int32)(unsafe.Add(a, uint32(l3))) = ck
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	db = Fn6211(m, l0, da, ck, l4, l5)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto m
	}
	if db == 0 {
		goto ar
	}
	cl = 46
	m.StepsLeft = b - 1
	cm = Fn26275(m, c+1, cl)
	a = m.M
	b = m.StepsLeft
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if dd == cl {
		goto as
	}
	av = 0
at:
	if av == 0 {
		c = av
		goto p
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn
	*(*int32)(unsafe.Add(a, uint32(l3))) = cn
	c = av
	goto p
X:
	bV = base.B2i32(bU != 47)
	goto Y
Z:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cT == 46 {
		goto au
	}
	ae = d - 1
	aX = 0
	af = c + 2
	if base.B2i32(af&3 == aX)|base.B2i32(ae == aX) != 0 {
		k = af
		l = ae
		F = base.B2i32(ae != aX)
		goto k
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cU == 46 {
		x = af
		y = ae
		goto f
	}
	ag = d - 2
	aY = 0
	cq = 3
	ah = c + cq
	if base.B2i32(ah&cq == aY)|base.B2i32(ag == aY) != 0 {
		k = ah
		l = ag
		F = base.B2i32(ag != aY)
		goto k
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cV == 46 {
		x = ah
		y = ag
		goto f
	}
	bW = 3
	ai = d - bW
	aZ = 0
	aj = c + 4
	if base.B2i32(aj&bW == aZ)|base.B2i32(ai == aZ) != 0 {
		k = aj
		l = ai
		F = base.B2i32(ai != aZ)
		goto k
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cW == 46 {
		x = aj
		y = ai
		goto f
	}
	bX = d - 4
	k = c + 5
	l = bX
	F = base.B2i32(bX != 0)
	goto k
au:
	x = ac
	y = d
	goto f
aa:
	ak = k
	a0 = l
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	bY = cY ^ 774778414
	bZ = -2139062144
	if (16843008-bY|bY)&bZ != bZ {
		x = ak
		y = a0
		goto f
	}
	b0 = 4
	b1 = ak + b0
	a1 = a0 - b0
	if 3 < uint32(a1) {
		ak = b1
		a0 = a1
		goto av
	}
	b2 = b1
	a2 = a1
	goto ab
ad:
	b6 = al
	goto ae
ak:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c0 == 47 {
		goto aw
	}
	b7 = 1
	an = e - b7
	a3 = 0
	ao = c + b7
	if base.B2i32(ao&3 == a3)|base.B2i32(an == a3) != 0 {
		n = ao
		o = an
		G = base.B2i32(an != a3)
		goto l
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if c1 == 47 {
		z = ao
		A = an
		goto g
	}
	b8 = 2
	ap = e - b8
	a4 = 0
	aq = c + b8
	if base.B2i32(aq&3 == a4)|base.B2i32(ap == a4) != 0 {
		n = aq
		o = ap
		G = base.B2i32(ap != a4)
		goto l
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if c2 == 47 {
		z = aq
		A = ap
		goto g
	}
	a5 = 3
	ar = e - a5
	a6 = 0
	as = c + a5
	if base.B2i32(as&a5 == a6)|base.B2i32(ar == a6) != 0 {
		n = as
		o = ar
		G = base.B2i32(ar != a6)
		goto l
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if c3 == 47 {
		z = as
		A = ar
		goto g
	}
	b9 = 4
	ca = e - b9
	n = c + b9
	o = ca
	G = base.B2i32(ca != 0)
	goto l
aw:
	z = c
	A = e
	goto g
al:
	at = n
	a7 = o
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	cb = c5 ^ 791621423
	cc = -2139062144
	if (16843008-cb|cb)&cc != cc {
		z = at
		A = a7
		goto g
	}
	cd = 4
	ce = at + cd
	a8 = a7 - cd
	if 3 < uint32(a8) {
		at = ce
		a7 = a8
		goto ax
	}
	cf = ce
	a9 = a8
	goto am
ao:
	ba = au
	goto ap
aq:
	m.StepsLeft = b - 1
	cj = Fn26283(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = cj
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c8 = Fn6211(m, l0, c7, cj, l4, l5)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto m
	}
	m.StepsLeft = b
	return c8
ar:
	m.StepsLeft = b
	return 0
as:
	av = cm
	goto at
Q:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+236)))
	if dh&128 != 0 {
		goto i
	}
	H = bb
	goto b
P:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+236)))
	if dg&128 != 0 {
		H = bb
		goto b
	}
	goto i
	goto i
}
func Fn6721(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, d, aJ, aK, L, k, aL, l, x, aM, aN, y, aO, N, n, aP int32
	var O, aQ, P, aR, Q, aS, R, o, S, T, aT, U, V, W, c, X int32
	var aU, aV, z, A, aW, Y, B, Z, p, q, aX, aa, aY, aZ, ab, C int32
	var ac, D, f, ad, ae, a0, af, ag, ah, g, a1, a2, E, F, ai, a3 int32
	var a4, r, aj, ak, a5, al, am, a6, a7, an, a8, s, ao, ap, a9, aq int32
	var ar, ba, bb, as, bc, bd, be, bf, bg, G, bh, at, bi, bj, bk, t int32
	var bl, bm, au, av, e, aw, bn, ax, bo, ay, bp, bq, az, aA, br, bs int32
	var bt, aB, bu, bv, bw, aC, u, H, I, aD, J, h, i, K, bx, by int32
	var aE, aF, aG, v, w, bz, bA, bB, bC, bD, bE, bF, bG, j, bH, bI int32
	var aH, bJ int32
	_, _ = aU, bE
	aI = m.G0
	d = aI - 32
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, _consts[62]))
	switch aJ {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
u:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	aR = P ^ 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(aR)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aS = P | Q
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aS)
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	if R == 0 {
		goto v
	}
	e = R
w:
	aw = e + 16
	m.StepsLeft = b - 1
	bn = Fn26278(m, aw, 8838744)
	a = m.M
	b = m.StepsLeft
	ax = bn + aw
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bo != 0 {
		goto x
	}
	ay = 0
y:
	if ay == 0 {
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bp&64 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	az = bq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto d
	}
	aA = e
z:
	m.StepsLeft = b - 1
	Fn9523(m, aA)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
h:
	m.StepsLeft = b - 1
	bs = Fn6725(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != -1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	j = *(*int32)(unsafe.Add(a, _consts[67]))
	if j == 0 {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bH&64 != 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = bI - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9523(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	L = Fn11615(m, 8554715, 20)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto C
	}
	k = 0
D:
	aL = *(*int32)(unsafe.Add(a, _consts[68]))
	if aL|base.B2i32(k == 0) != 0 {
		goto k
	}
	l = -128
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto F
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	if x != 0 {
		goto G
	}
H:
	l = l + 4
	goto E
t:
	m.StepsLeft = b - 1
	Fn6722(m, 8, 8777150)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
C:
	k = L + 16
	goto D
k:
	m.StepsLeft = b - 1
	N = Fn11615(m, 8554664, 25)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto I
	}
	n = 0
J:
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	if aP|base.B2i32(n == 0) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	O = Fn26591(m, n, 58500976)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[70])) = O
	if O != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8794090, d+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, _consts[68])) = y
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8794162, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	goto K
F:
	y = 0
	goto m
G:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	aN = Fn26272(m, k, aM)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		y = x
		goto m
	}
	goto H
I:
	n = N + 16
	goto J
l:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	goto u
v:
	if Q&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	o = Fn11430(m, 75657952, 8913191, 7)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if S == 10 {
		goto L
	}
	U = o
	V = S
M:
	if V != 7 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto N
	}
	z = X
O:
	A = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(A+(aW|z)<<2)))
	if Y == -1 {
		goto n
	}
	B = Y + A
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z == c {
		D = B
		goto o
	}
	p = B
	q = Z
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aX != z) != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != aY {
		goto p
	}
	m.StepsLeft = b - 1
	aZ = Fn26270(m, q+16, c+16, aa)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		D = p
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ab == -1 {
		goto n
	}
	C = ab + A
	ac = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ac != c {
		p = C
		q = ac
		goto P
	}
	D = C
o:
	f = D
Q:
	if f == 0 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 10 {
		goto R
	}
	af = f
	ag = ad
S:
	if ag != 6 {
		goto T
	}
	ah = 0
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a1&64 != 0 {
		E = g
		F = ah
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
	E = g
	F = ah
q:
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(F)
	*(*int32)(unsafe.Add(a, _consts[67])) = E
	ai = 0
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(ai)
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(ai)
e:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if a3 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a4 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	r = Fn11430(m, 75657952, 8853744, 4)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aj == 10 {
		goto U
	}
	al = r
	am = aj
V:
	if am&255 != 7 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	a7 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	an = Fn11432(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6723(m, an)
	a = m.M
	b = m.StepsLeft
f:
	a8 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a8 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	s = Fn11430(m, 75657952, 8847403, 5)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ao == 10 {
		goto W
	}
	aq = s
	ar = ao
X:
	if ar&255 != 7 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	bb = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	as = Fn11432(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6723(m, as)
	a = m.M
	b = m.StepsLeft
g:
	bc = *(*int32)(unsafe.Add(a, _consts[67]))
	if bc == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, _consts[72]))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 0 {
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bf == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	G = Fn11430(m, bg, 8876314, 12)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bh != 6 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bi == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	bk = Fn26291(m, at+16, bj)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bl&64 != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	au = bm - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au == 0 {
		aA = t
		goto z
	}
	goto d
L:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = aT
	goto M
N:
	m.StepsLeft = b - 1
	aU = Fn11993(m, c)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aV
	goto O
n:
	f = 0
	goto Q
R:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	af = ae + 8
	ag = a0
	goto S
T:
	E = 0
	F = 1
	goto q
c:
	av = *(*int32)(unsafe.Add(a, _consts[67]))
	if av == 0 {
		goto h
	}
	e = av
	goto w
U:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	al = ak + 8
	am = a5
	goto V
W:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	ar = a9
	goto X
x:
	ay = ax
	goto y
A:
	aB = *(*int32)(unsafe.Add(a, _consts[75]))
	bu = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bu == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[62]))
	if bv != 2 {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bw == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bE = Fn6726(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6720(m, 8444296)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto B
Y:
	aC = aB + 16
	u = 22979408
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H == 0 {
		goto b
	}
	I = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aD == I {
		v = aC
		w = I
		goto i
	}
	J = H + 1
	h = aC
	i = aD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		goto ab
	}
	if i == K {
		goto r
	}
	m.StepsLeft = b - 1
	bx = Fn26165(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	by = Fn26165(m, K)
	a = m.M
	b = m.StepsLeft
	if bx == by {
		goto r
	}
	v = h
	w = i
i:
	m.StepsLeft = b - 1
	bz = Fn26165(m, w)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	bB = Fn26165(m, bA)
	a = m.M
	b = m.StepsLeft
	if bz-bB != 0 {
		goto ac
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
ad:
	v = aF
	w = I
	goto i
ab:
	v = h
	w = i
	goto i
r:
	aE = 1
	aF = h + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aG != 0 {
		J = J + aE
		h = aF
		i = aG
		goto aa
	}
	goto ad
ac:
	u = u + 8
	goto Z
}
func Fn7534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, d, ap, aq, t, F, e, ar, as, f, G, at, u, H, au, I int32
	var v, J, q, r, av, K, aw, ax, L, w, N, x, c, ay, az, i int32
	var y, O, P, aA, Q, R, S, T, z, aB, j, s, aC, aD, U, aE int32
	var aF, aG, aH, V, l, aI, aJ, W, aK, aL, A, aM, aN, aO, X, aP int32
	var k, aQ, aR, aS, n, Y, B, aT, Z, aU, aa, ab, g, aV, aW, aX int32
	var o, ac, C, aY, ad, aZ, ae, af, D, p, a0, a1, a2, a3, a4, ag int32
	var E, a5, ah, a6, a7, a8, h, ai, aj, a9, ba, bb, bc, ak, bd, be int32
	var al, bf, bg, bh, bi, bj, am, bk, bl, an, bm int32
	var bn int64
	ao = m.G0
	d = ao - 16
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = ap
	F = 0
	e = aq
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto s
	}
	an = 1
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return an
c:
	t = t - 1
	F = f
	e = G
	goto r
g:
	m.StepsLeft = b - 1
	Fn12033(m, d)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ar&4 != 0 {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = as
	G = e + 24
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if at == 0 {
		goto c
	}
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	g = Fn11482(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aW == 0 {
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(aX != 10)|base.B2i32(ac != 1) == 0 {
		goto x
	}
	ae = ac
	af = o
y:
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
h:
	goto c
u:
	f = F
	G = e + 16
	goto v
e:
	an = 0
	goto t
d:
	m.StepsLeft = b - 1
	Fn10260(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ag == 8 {
		goto z
	}
	h = i
	ai = ag
A:
	if ai&255 == 7 {
		goto B
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if be != 0 {
		goto C
	}
D:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bh = Fn11482(m, bg, h)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto g
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bj == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bk - 1
	goto d
f:
	if D&255 != 7 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(a0) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a1 = Fn11462(m, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a3&64 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a4 - 1
	goto b
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u+(H|au)<<2)))
	if I == -1 {
		goto i
	}
	v = I + u
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == f {
		x = v
		goto j
	}
	q = v
	r = J
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(av != H) != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != aw {
		goto k
	}
	m.StepsLeft = b - 1
	ax = Fn26270(m, r+16, f+16, K)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		x = q
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if L == -1 {
		goto i
	}
	w = L + u
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N != f {
		q = w
		r = N
		goto E
	}
	x = w
j:
	c = x
F:
	if c != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	k = Fn11468(m, l0, f, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aR == 0 {
		goto l
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(aS != 10)|base.B2i32(Y != 1) == 0 {
		goto H
	}
	aa = Y
	ab = n
I:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
l:
	goto c
i:
	c = 0
	goto F
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ay == 10 {
		goto J
	}
	i = e
K:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	O = base.B2i32(y != 10)
	if O == 0 {
		goto L
	}
	Q = c
	R = y
M:
	S = 0
	T = 1
	if R != 7 {
		j = S
		s = T
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if z == 0 {
		j = S
		s = T
		goto m
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if aB&32 != 0 {
		goto N
	}
	j = z
	s = 0
m:
	if base.B2i32(e != c)|O != 0 {
		goto O
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD&1 == 0 {
		goto n
	}
N:
	U = 0
	m.StepsLeft = b - 1
	Fn12108(m, U, 8779542, U)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
J:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	i = az + 8
	goto K
L:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	R = aA
	goto M
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V != 10 {
		D = V
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	W = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W == 0 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&255 == 7 {
		goto Q
	}
	if A&65280 == 0 {
		D = A
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn11863(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto o
O:
	if y != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11863(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9674(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
P:
	m.StepsLeft = b - 1
	Fn9567(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	D = aL
	goto f
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aN = Fn11462(m, aM)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if Z&65280 == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = aU
	ab = B
	goto I
x:
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if ad&65280 == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aZ
	af = C
	goto y
z:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if ah&65280 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn11863(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = d
	ai = a8
	goto A
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
	goto S
B:
	if s != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aj&64 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj | 32
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bb = Fn7534(m, a9, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if s != 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&64 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak & -97
q:
	if bb != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12033(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
C:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
	goto D
}
func Fn7614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aq, c, ar, as, H, I, at, J, f, q, K, L, g, j, au int32
	var N, O, r, s, P, Q, av, aw, R, k, S, l, T, ax, ay, t int32
	var U, u, V, az, W, X, aA, v, w, x, y, z, aB, aC, e, d int32
	var aD, aE, aF, aG, Y, A, h, i, aH, Z, aI, aa, ab, n, B, aJ int32
	var o, aK, aL, aM, aN, ac, C, aO, ad, ae, af, ag, D, E, aP, aQ int32
	var ah, F, aR, aS, G, aT, ai, aj, aU, ak, al, am, aV, aW, aX, aY int32
	var aZ, an, a0, a1, a2, a3, a4, a5, ao, a6, a7, ap, a8, a9, ba int32
	_, _ = aV, a0
	p = 0
	aq = m.G0
	c = aq - 96
	m.G0 = c
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if ar == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-3) <= 4294967293 {
		goto q
	}
	if H == 1 {
		goto r
	}
	f = l0 - -64
	q = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 8 {
		goto s
	}
	t = K
t:
	if t == 6 {
		goto u
	}
	if t != 1 {
		goto v
	}
	U = q
w:
	e = U
	d = 0
c:
	m.StepsLeft = b - 1
	aD = Fn11880(m, l0+48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto x
	}
	if e != 0 {
		goto y
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if Y != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	if A == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn26283(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn9571(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Z = i + 16
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[78])) = 262
	*(*int32)(unsafe.Add(a, _consts[80])) = i
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(h+Z))) = uint8(aI)
B:
	aa = *(*int32)(unsafe.Add(a, _consts[81]))
	if aa == -1 {
		goto C
	}
	ad = aa
D:
	ae = ad
E:
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	if af != 0 {
		goto F
	}
	ag = 75658104
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	if D == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E != 0 {
		goto I
	}
J:
	ag = D + 32
	goto G
n:
	as = *(*int32)(unsafe.Add(a, _consts[83]))
	if 0 < as {
		goto p
	}
	goto o
i:
	e = L
	d = 0
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	e = q
	d = aC
	goto c
d:
	m.StepsLeft = b - 1
	Fn9611(m, w, x, v, z, y)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	I = 1
	m.StepsLeft = b - 1
	Fn9610(m, I, 2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		J = 0
		v = J
		w = I
		x = p
		y = p
		z = J
		goto d
	}
a:
	m.StepsLeft = b
	return
r:
	e = 0
	d = p
	goto c
v:
	u = 2
	m.StepsLeft = b - 1
	V = Fn9628(m, f, u)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if V != 0 {
		e = q
		d = V
		goto c
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	if X == W {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	v = aA + 16
	w = 6
	x = u
	y = f
	z = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, _consts[84]))
	if g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if j == g {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if au&1 != 0 {
		goto L
	}
	R = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(k == g)
	if k == g {
		l = S
		goto e
	}
	if k != 0 {
		R = k
		goto M
	}
	l = S
e:
	T = l
N:
	if T != 0 {
		goto O
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	t = ay
	goto t
L:
	N = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if N == 0 {
		goto P
	}
	O = N + 1
	r = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = O - 1
	P = 0
	Q = base.B2i32(s != P)
	if s == P {
		l = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+r)))
	if aw != g {
		O = s
		r = r + 4
		goto Q
	}
	l = Q
	goto e
P:
	T = 0
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	U = ax
	goto w
K:
	v = W
	w = 9
	x = u
	y = f
	z = 35
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	m.StepsLeft = b - 1
	Fn10149(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
j:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aY == 1 {
		goto R
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if a5 != 1 {
		goto f
	}
	if d != 0 {
		goto S
	}
	ao = 8582979
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8793898, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
f:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if a7 == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	if Y == 0 {
		goto j
	}
	goto B
z:
	base.MemoryCopy(m, Z, A, h)
	goto A
C:
	ab = 75658104
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto W
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if B != 0 {
		goto X
	}
Y:
	ab = n + 32
	goto V
Z:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	if aL == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aM != 149 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aN != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[88]))
	if ac != 0 {
		C = ac
		goto k
	}
g:
	C = o
k:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ad = aO
	goto D
W:
	ae = 0
	goto E
X:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ != 1 {
		goto Z
	}
	goto Y
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+68))
	C = aK
	goto k
l:
	if F == 0 {
		goto ab
	}
	G = F
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	if aT&64 != 0 {
		goto ad
	}
	aj = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aj
	if d == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU&64 != 0 {
		goto ag
	}
	ak = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ak
	al = ai
ai:
	am = c + 16
	m.StepsLeft = b - 1
	aV = Fn10203(m, 0, 75573960, am, al, c+32)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, am)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto j
F:
	ah = af
aj:
	F = ah
	goto l
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+104))
	ah = aQ
	goto aj
H:
	F = 0
	goto l
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aP != 1 {
		goto ak
	}
	goto J
ab:
	aR = *(*int32)(unsafe.Add(a, _consts[89]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	G = aS
	goto ac
ad:
	aj = 6
	goto ae
af:
	al = 3
	goto ai
ag:
	ak = 6
	goto ah
R:
	aZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if d != 0 {
		goto al
	}
	an = 0
am:
	m.StepsLeft = b - 1
	a0 = Fn10155(m, aZ, an, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if a2 != 1 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn10150(m, a3, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
al:
	an = d + 16
	goto am
S:
	ao = d + 16
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	if ap != 0 {
		goto an
	}
m:
	m.StepsLeft = b - 1
	Fn10180(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
an:
	m.StepsLeft = b - 1
	Fn10150(m, ap, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a9 != 0 {
		goto b
	}
	goto m
	goto m
}
func Fn7886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cp, bg, f, D, s, cq, X, aI, Y, cr, Z, aJ, aa, cs, bh int32
	var ab, aK, ac, ct, bi, x, y, Q, cu, ad, aL, cv, bj, bk, bl, bm int32
	var aM, bn, aN, E, F, ae, bo, cw, bp, bq, br, cx, cy, cz, cA, cB int32
	var af, R, cC, aO, cD, cE, G, cF, S, cG, bs, aP, cH, ag, bt, bu int32
	var t, h, o, ah, cI, bv, ai, aQ, aj, cJ, bw, ak, aR, al, cK, aS int32
	var am, aT, an, cL, bx, by, z, A, T, cM, ao, aU, cN, bz, bA, bB int32
	var bC, aV, bD, aW, H, I, ap, bE, cO, bF, bG, e, aX, g, aq, bH int32
	var l, bI, cP, cQ, d, ar, bJ, bK, bL, J, aY, cR, bM, bN, u, as int32
	var cS, at, aZ, au, cT, av, a0, aw, cU, bO, ax, a1, ay, cV, bP, B int32
	var C, U, cW, az, a2, cX, bQ, bR, bS, bT, a3, bU, a4, K, L, aA int32
	var bV, cY, bW, bX, N, aB, bY, q, a5, V, v, bZ, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, w, b0, O, c7, b1, a6, c8, b2, a7, c9, b3, a8 int32
	var da, b4, a9, db, b5, ba, dc, b6, b7, dd, b8, de, df, dg, dh, P int32
	var b9, di, dj, dk, dl, ca, dm, dn, do, dp, cb, cc, aC, c, dq, r int32
	var cd, ce, aD, aE, cf, k, p, dr, ds, j, i, dt, du, cg, ch, dv int32
	var dw, dx, bb, bc, dy, dz, dA, dB, ci, aF, n, dC, dD, cj, ck, dE int32
	var dF, dG, bd, be, dH, dI, dJ, dK, cl, aG, cm, dL, bf, aH, dM, cn int32
	var co int32
	W = 0
	cp = m.G0
	bg = 16
	f = cp - bg
	m.G0 = f
	D = l0 + bg
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(D&3 == W)|base.B2i32(s == W) == W {
		goto G
	}
	x = D
	y = s
	Q = base.B2i32(s != W)
h:
	if Q == 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(38 == cu)|base.B2i32(uint32(y) < 4) == 0 {
		goto H
	}
	bn = x
	aN = y
I:
	if aN == 0 {
		goto s
	}
	E = bn
	F = aN
d:
	ae = E
	bo = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 38 == cw {
		goto K
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ae = ae + bp
		bo = bq
		goto J
	}
s:
	br = 0
L:
	if br == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cz = Fn7887(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = cB
	R = cz
O:
	cC = base.I32_div_u_s(af, int32(5))
	aO = af + cC + 2
	if uint32(aO) < uint32(af) {
		goto P
	}
	m.StepsLeft = b - 1
	G = Fn9571(m, aO&-8+24)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	S = l2 & 48
	if l1 != 0 {
		goto Q
	}
	if S != 0 {
		goto R
	}
	bs = 23042324
S:
	aP = bs
T:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = D + cH
	bt = 0
	bu = G + 16
	t = bu
	h = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(h) {
		aH = t
		goto o
	}
	o = ag - h
	ah = 0
	if base.B2i32(h&3 == ah)|base.B2i32(o == ah) == ah {
		goto U
	}
	z = h
	A = o
	T = base.B2i32(o != ah)
i:
	if T == 0 {
		goto t
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(38 == cM)|base.B2i32(uint32(A) < 4) == 0 {
		goto V
	}
	bD = z
	aW = A
W:
	if aW == 0 {
		goto t
	}
	H = bD
	I = aW
e:
	ap = H
	bE = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 38 == cO {
		goto Y
	}
	bF = 1
	bG = bE - bF
	if bG != 0 {
		ap = ap + bF
		bE = bG
		goto X
	}
t:
	e = 0
Z:
	if e == 0 {
		goto aa
	}
	if h != e {
		goto ab
	}
	g = t
ac:
	aq = ag - e
	if aq <= 3 {
		goto ad
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bH
	l = e + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI == 35 {
		goto ae
	}
	bM = 32
	bN = ag - l
	if bM <= bN {
		goto af
	}
	u = bN
ag:
	as = 0
	if base.B2i32(l&3 == as)|base.B2i32(u == as) == as {
		goto ah
	}
	B = l
	C = u
	U = base.B2i32(u != as)
j:
	if U == 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(59 == cW)|base.B2i32(uint32(C) < 4) == 0 {
		goto ai
	}
	bU = B
	a4 = C
aj:
	if a4 == 0 {
		goto u
	}
	K = bU
	L = a4
f:
	aA = K
	bV = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 59 == cY {
		goto al
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		aA = aA + bW
		bV = bX
		goto ak
	}
u:
	N = 0
am:
	if base.B2i32(N == 0)|base.B2i32(N == l) != 0 {
		goto c
	}
	aB = N - l
	bY = 0
	q = 5381
	a5 = bY
	V = bY
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + a5
	bZ = aB + V
	if 8 <= uint32(bZ) {
		goto ao
	}
	O = l - V
	switch bZ - 1 {
	case 0:
		goto ap
	case 1:
		b5 = q
		ba = O
		goto v
	case 2:
		goto aq
	case 3:
		b3 = q
		a8 = O
		goto w
	case 4:
		goto ar
	case 5:
		b1 = q
		a6 = O
		goto x
	case 6:
		goto as
	default:
		b8 = q
	}
at:
	de = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aP)))
	dg = base.I32_rem_u_s(b8|-2147483648, df)
	dh = *(*int32)(unsafe.Add(a, uint32(de+dg<<2)))
	P = dh
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b9 == 0 {
		goto av
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(P+4))))
	if aB != di {
		goto y
	}
	m.StepsLeft = b - 1
	dj = Fn26270(m, l, b9, aB)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dl
	ca = 0
aw:
	if ca != -1 {
		goto ax
	}
	if base.B2i32(bI != 97)|base.B2i32(S != 32)|base.B2i32(aB != 4) != 0 {
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dn != 112 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if do != 111 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dp != 115 {
		goto c
	}
	cb = 39
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	cc = cb
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	aC = N
	c = cc
az:
	if base.B2i32(l2&1 == bt)&base.B2i32(c == 39)|base.B2i32(l2&2 == bt)&base.B2i32(c == 34) != 0 {
		goto p
	}
	if R == 0 {
		goto aA
	}
	r = -1
	switch R - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		aD = 127
		aE = 23130688
		goto k
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8, 9, 10:
		goto aI
	case 11, 12:
		goto aJ
	default:
		p = r
	}
b:
	if p == -1 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dr != 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = ds
	i = 0
aK:
	switch R {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto z
	default:
		ci = 0
	}
aM:
	aF = ci
q:
	n = aF + g
	if i != 0 {
		goto aN
	}
	cm = n
aO:
	t = cm
	h = aC + 1
	goto n
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return cn
l:
	cn = l0
	goto A
G:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cq == 38 {
		goto aP
	}
	X = s - 1
	aI = 0
	Y = l0 + 17
	if base.B2i32(Y&3 == aI)|base.B2i32(X == aI) != 0 {
		x = Y
		y = X
		Q = base.B2i32(X != aI)
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cr == 38 {
		E = Y
		F = X
		goto d
	}
	Z = s - 2
	aJ = 0
	aa = l0 + 18
	if base.B2i32(aa&3 == aJ)|base.B2i32(Z == aJ) != 0 {
		x = aa
		y = Z
		Q = base.B2i32(Z != aJ)
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cs == 38 {
		E = aa
		F = Z
		goto d
	}
	bh = 3
	ab = s - bh
	aK = 0
	ac = l0 + 19
	if base.B2i32(ac&bh == aK)|base.B2i32(ab == aK) != 0 {
		x = ac
		y = ab
		Q = base.B2i32(ab != aK)
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ct == 38 {
		E = ac
		F = ab
		goto d
	}
	bi = s - 4
	x = l0 + 20
	y = bi
	Q = base.B2i32(bi != 0)
	goto h
aP:
	E = D
	F = s
	goto d
H:
	ad = x
	aL = y
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = cv ^ 640034342
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		E = ad
		F = aL
		goto d
	}
	bl = 4
	bm = ad + bl
	aM = aL - bl
	if 3 < uint32(aM) {
		ad = bm
		aL = aM
		goto aQ
	}
	bn = bm
	aN = aM
	goto I
K:
	br = ae
	goto L
M:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cx&64 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy + 1
	goto l
N:
	af = s
	R = 1
	goto O
m:
	m.StepsLeft = b
	return 0
P:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cD&64 != 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE + 1
	goto l
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>2))+uint32(_consts[91])))
	aP = cG
	goto T
R:
	bs = 23042316
	goto S
aR:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aH - bu
	cn = G
	goto A
o:
	goto aR
U:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cI == 38 {
		goto aS
	}
	bv = 1
	ai = o - bv
	aQ = 0
	aj = h + bv
	if base.B2i32(aj&3 == aQ)|base.B2i32(ai == aQ) != 0 {
		z = aj
		A = ai
		T = base.B2i32(ai != aQ)
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cJ == 38 {
		H = aj
		I = ai
		goto e
	}
	bw = 2
	ak = o - bw
	aR = 0
	al = h + bw
	if base.B2i32(al&3 == aR)|base.B2i32(ak == aR) != 0 {
		z = al
		A = ak
		T = base.B2i32(ak != aR)
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cK == 38 {
		H = al
		I = ak
		goto e
	}
	aS = 3
	am = o - aS
	aT = 0
	an = h + aS
	if base.B2i32(an&aS == aT)|base.B2i32(am == aT) != 0 {
		z = an
		A = am
		T = base.B2i32(am != aT)
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cL == 38 {
		H = an
		I = am
		goto e
	}
	bx = 4
	by = o - bx
	z = h + bx
	A = by
	T = base.B2i32(by != 0)
	goto i
aS:
	H = h
	I = o
	goto e
V:
	ao = z
	aU = A
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = cN ^ 640034342
	bA = -2139062144
	if (16843008-bz|bz)&bA != bA {
		H = ao
		I = aU
		goto e
	}
	bB = 4
	bC = ao + bB
	aV = aU - bB
	if 3 < uint32(aV) {
		ao = bC
		aU = aV
		goto aT
	}
	bD = bC
	aW = aV
	goto W
Y:
	e = ap
	goto Z
aa:
	if o != 0 {
		goto aU
	}
aV:
	aH = o + t
	goto o
aU:
	base.MemoryCopy(m, t, h, o)
	goto aV
ab:
	aX = e - h
	if aX != 0 {
		goto aW
	}
aX:
	g = aX + t
	goto ac
aW:
	base.MemoryCopy(m, t, h, aX)
	goto aX
ad:
	if aq != 0 {
		goto aY
	}
aZ:
	aH = aq + g
	goto o
aY:
	base.MemoryCopy(m, g, e, aq)
	goto aZ
p:
	bf = aC - e
	if bf != 0 {
		goto a0
	}
a1:
	t = bf + g
	h = aC
	goto n
c:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dL)
	t = g + 1
	h = l
	goto n
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 2
	m.StepsLeft = b - 1
	cP = Fn7889(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto m
	}
	if cP == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l1 == 0)&(base.B2i32(63 < uint32(d))|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(d))%64)&-5764608364847824897 != 0)) != 0 {
		goto c
	}
	ar = 1
	switch base.I32_rotl(S, int32(28)) {
	case 0:
		goto a2
	case 1, 2:
		goto a3
	case 3:
		goto a4
	default:
		J = ar
	}
g:
	aY = J
B:
	if base.B2i32(aY == 0)|base.B2i32(S == 48)&base.B2i32(d == 13) != 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = cR
	c = d
	goto az
a3:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a5
	}
	bL = 0
a6:
	if base.B2i32(uint32(d-32) < 55264)|bL != 0 {
		J = ar
		goto g
	}
	J = base.B2i32(uint32(d-65536) < 4294967294) & base.B2i32(uint32(d-57344) < 1056768)
	goto g
a4:
	if base.B2i32(d != 11)&base.B2i32(uint32(d-9) < 5)|(base.B2i32(uint32(d-32) < 95)|base.B2i32(uint32(d-160) < 55136)) != 0 {
		J = ar
		goto g
	}
	bK = 65534
	if base.B2i32(d&bK == bK)|base.B2i32(uint32(d-1114112) < 4293910528) != 0 {
		J = 0
		goto g
	}
	aY = base.B2i32(uint32(d-65008) < 4294967264)
	goto B
a2:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a7
	}
	bJ = 0
a8:
	if base.B2i32(uint32(d-32) < 95)|bJ|base.B2i32(uint32(d-160) < 55136) != 0 {
		J = ar
		goto g
	}
	aY = base.B2i32(uint32(d-57344) < 1056768)
	goto B
a7:
	bJ = base.B2i32(uint32(d) <= 13)
	goto a8
a5:
	bL = base.B2i32(uint32(d) <= 13)
	goto a6
af:
	u = bM
	goto ag
ah:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cS == 59 {
		goto a9
	}
	at = u - 1
	aZ = 0
	au = e + 2
	if base.B2i32(au&3 == aZ)|base.B2i32(at == aZ) != 0 {
		B = au
		C = at
		U = base.B2i32(at != aZ)
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cT == 59 {
		K = au
		L = at
		goto f
	}
	av = u - 2
	a0 = 0
	co = 3
	aw = e + co
	if base.B2i32(aw&co == a0)|base.B2i32(av == a0) != 0 {
		B = aw
		C = av
		U = base.B2i32(av != a0)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cU == 59 {
		K = aw
		L = av
		goto f
	}
	bO = 3
	ax = u - bO
	a1 = 0
	ay = e + 4
	if base.B2i32(ay&bO == a1)|base.B2i32(ax == a1) != 0 {
		B = ay
		C = ax
		U = base.B2i32(ax != a1)
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cV == 59 {
		K = ay
		L = ax
		goto f
	}
	bP = u - 4
	B = e + 5
	C = bP
	U = base.B2i32(bP != 0)
	goto j
a9:
	K = l
	L = u
	goto f
ai:
	az = B
	a2 = C
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	bQ = cX ^ 993737531
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		K = az
		L = a2
		goto f
	}
	bS = 4
	bT = az + bS
	a3 = a2 - bS
	if 3 < uint32(a3) {
		az = bT
		a2 = a3
		goto ba
	}
	bU = bT
	a4 = a3
	goto aj
al:
	N = aA
	goto am
ao:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(v+7))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(v+6))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(v+5))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(v+4))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	w = 33
	b0 = 8
	q = cZ + (c0+(c1+(c2+(c3+(c4+(c5+(c6+q*w)*w)*w)*w)*w)*w)*w)*w
	a5 = a5 + b0
	V = V - b0
	goto an
C:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	b8 = dd + b6*33
	goto at
v:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	b6 = dc + b5*33
	b7 = ba + 1
	goto C
D:
	db = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	b5 = db + b4*33
	ba = a9 + 1
	goto v
w:
	da = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	b4 = da + b3*33
	a9 = a8 + 1
	goto D
E:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	b3 = c9 + b2*33
	a8 = a7 + 1
	goto w
x:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	b2 = c8 + b1*33
	a7 = a6 + 1
	goto E
as:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	b1 = c7 + q*33
	a6 = l - V + 1
	goto x
ap:
	b6 = q
	b7 = O
	goto C
aq:
	b4 = q
	a9 = O
	goto D
ar:
	b2 = q
	a7 = O
	goto E
av:
	ca = -1
	goto aw
y:
	P = P + 16
	goto au
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = dm
	goto ay
aA:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = c
	i = dq
	goto aK
a:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k
	p = 0
	goto b
aI:
	if 93 < uint32(c-32) {
		p = r
		goto b
	}
	k = c
	goto a
aJ:
	if c == 92 {
		p = r
		goto b
	}
	if 4294967202 <= uint32(c-126) {
		k = c
		goto a
	}
	p = r
	goto b
k:
	if uint32(c) < 128 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn7902(m, aE, c, aD)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		k = cf
		goto a
	}
	p = r
	goto b
aF:
	aD = 128
	aE = 23131712
	goto k
aH:
	aD = 128
	aE = 23131200
	goto k
aG:
	if c == 127 {
		p = r
		goto b
	}
	aD = 128
	aE = 23130176
	goto k
aC:
	if base.B2i32(uint32(c) < 128)|base.B2i32(uint32(c-160) < 96) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn7902(m, 23130064, c, 27)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		k = ce
		goto a
	}
	p = r
	goto b
aD:
	if base.B2i32(uint32(c) < 164)|base.B2i32(uint32(c-191) < 65) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn7902(m, 23129952, c, 27)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		k = cd
		goto a
	}
	p = r
	goto b
aE:
	if base.B2i32(c == 173)|base.B2i32(uint32(c) < 161) != 0 {
		k = c
		goto a
	}
	if c == 8470 {
		goto bb
	}
	if c == 167 {
		goto bc
	}
	if base.B2i32(c == 1037)|base.B2i32(94 < uint32(c-1025))|(base.B2i32(c == 1104)|base.B2i32(c == 1117)) != 0 {
		p = r
		goto b
	}
	k = c - 864
	goto a
aB:
	if uint32(c) <= 255 {
		k = c
		goto a
	}
	p = r
	goto b
bb:
	k = 240
	goto a
bc:
	k = 253
	goto a
z:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	ci = 1
	goto aM
aL:
	if uint32(j) <= 127 {
		goto z
	}
	if uint32(j) <= 2047 {
		goto bd
	}
	if uint32(j) <= 65535 {
		goto be
	}
	bb = 63
	bc = 128
	dy = j&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dy)
	dz = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dz)
	dA = int32(uint32(j)>>6)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dA)
	dB = int32(uint32(j)>>12)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dB)
	aF = 4
	goto q
bd:
	dt = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dt)
	du = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(du)
	aF = 2
	goto q
be:
	cg = 63
	ch = 128
	dv = j&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dv)
	dw = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dw)
	dx = int32(uint32(j)>>6)&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dx)
	aF = 3
	goto q
aN:
	switch R {
	case 0:
		goto bf
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto F
	default:
		cl = 0
	}
bg:
	aG = cl
r:
	cm = aG + n
	goto aO
F:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(i)
	cl = 1
	goto bg
bf:
	if uint32(i) <= 127 {
		goto F
	}
	if uint32(i) <= 2047 {
		goto bh
	}
	if uint32(i) <= 65535 {
		goto bi
	}
	bd = 63
	be = 128
	dH = i&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(dH)
	dI = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dI)
	dJ = int32(uint32(i)>>6)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dJ)
	dK = int32(uint32(i)>>12)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dK)
	aG = 4
	goto r
bh:
	dC = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dC)
	dD = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dD)
	aG = 2
	goto r
bi:
	cj = 63
	ck = 128
	dE = i&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dE)
	dF = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dF)
	dG = int32(uint32(i)>>6)&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dG)
	aG = 3
	goto r
a0:
	base.MemoryCopy(m, g, e, bf)
	goto a1
}
func Fn8081(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, aT, c, aU, R, aV, y, aW, aX, S, T, aY, U, z, aZ, a0 int32
	var V, a1, a2, A, a3, a4, W, a5, a6, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, a7, ag, a8, a9, ba, q, bb, d, ah, bc, f, ai, bd, be int32
	var bf, r, aj, ak, B, al, am, an, ao, C, s, ap, aq, ar, D, t int32
	var as, at, E, au, av, u, bg, aw, g, ax, h, bh, bi, bj, bk, v int32
	var bl, bm, w, ay, az, aA, F, aB, bn, i, j, bo, bp, aC, k, bq int32
	var aD int32
	var br, aE, n, e, aF, aG, o, aH float64
	var p, G, l, aI, aJ, aK, aL, H, aM, aN, aO, I, J, K, aP, aQ int64
	var L, N, x, O, aR, P, aS int64
	Q = 0
	aT = m.G0
	c = aT - 32
	m.G0 = c
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aU != 3 {
		goto i
	}
	y = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aW == 6 {
		goto j
	}
	S = 1
	m.StepsLeft = a - 1
	T = Fn9628(m, y, S)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if T != 0 {
		U = T
		goto e
	}
	Z = y
	aa = S
	ab = 4
k:
	ac = ab
	ad = Z
	ae = aa
	af = 9
l:
	m.StepsLeft = a - 1
	Fn9611(m, af, ae, 0, ac, ad)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(ag-37) <= 4294967260 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(a9-37) <= 4294967260 {
		goto n
	}
	q = c + 16
	m.StepsLeft = a - 1
	Fn8073(m, U, ag, q)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ah = 0
	bc = m.G0
	f = bc - 1104
	m.G0 = f
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(q)+8)))
	if ai != 4 {
		goto o
	}
	if 4294967260 < uint32(d-37) {
		goto p
	}
q:
	be = *(*int32)(unsafe.Add(b, _consts[2]))
	k = be
d:
	m.G0 = f + 1104
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	bq = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if bq&64 != 0 {
		goto r
	}
	aD = 262
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aD
	goto b
i:
	R = 3
	m.StepsLeft = a - 1
	Fn9610(m, R, R)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		ac = 0
		ad = Q
		ae = Q
		af = 1
		goto l
	}
a:
	m.StepsLeft = a
	return
e:
	z = l0 - -64
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aZ == 4 {
		goto t
	}
	V = 2
	m.StepsLeft = a - 1
	a1 = Fn9635(m, z, c+12, V)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		X = z
		Y = V
		goto u
	}
v:
	A = l0 + 80
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if a3 == 4 {
		goto w
	}
	W = 3
	m.StepsLeft = a - 1
	a5 = Fn9635(m, A, c+8, W)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto f
	}
	X = A
	Y = W
u:
	Z = X
	aa = Y
	ab = 0
	goto k
j:
	aX = *(*int32)(unsafe.Add(b, uint32(y)))
	U = aX
	goto e
t:
	a0 = *(*int32)(unsafe.Add(b, uint32(z)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a0
	goto v
w:
	a4 = *(*int32)(unsafe.Add(b, uint32(A)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = a4
	goto f
m:
	m.StepsLeft = a - 1
	Fn9618(m, 2, 9012895, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn9618(m, 3, 9012895, 0)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
p:
	bj = *(*int32)(unsafe.Add(b, uint32(q)))
	bk = m.G0
	v = bk - 48
	m.G0 = v
	if uint32(d-37) <= 4294967260 {
		goto x
	}
	bm = 0
	*(*uint8)(unsafe.Add(b, uint32(v)+32)) = uint8(bm)
	w = bj
	ay = ah
	az = v + 32
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 1
	F = az - aA
	aB = base.I32_div_u_s(w, d)
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(w-aB*d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(bn)
	i = ay + aA
	if uint32(d) <= uint32(w) {
		w = aB
		ay = i
		az = F
		goto y
	}
	m.StepsLeft = a - 1
	j = Fn9571(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	if i != 0 {
		goto z
	}
A:
	bp = 0
	*(*uint8)(unsafe.Add(b, uint32(j+i+16))) = uint8(bp)
	aC = j
B:
	m.G0 = v + 48
	k = aC
	goto d
C:
	bf = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+1092)) = uint8(bf)
	n = base.F64_convert_i32_u(d)
	r = f + 1091
	aj = ah
	e = aE
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = base.I64_reinterpret_f64(n)
	G = p << 1
	if base.B2i32(G == 0)|base.F64_ne(n, n) == 0 {
		goto E
	}
F:
	aF = base.F64_mul(e, n)
	o = base.F64_div(aF, aF)
c:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(o))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(bg)
	aw = 1
	g = aj + aw
	ax = r - aw
	if uint32(r) <= uint32(f+16) {
		goto G
	}
	aH = base.F64_div(e, n)
	if base.F64_ge(base.F64_abs(aH), float64(1)) != 0 {
		r = ax
		aj = g
		e = aH
		goto D
	}
G:
	m.StepsLeft = a - 1
	h = Fn9571(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	if g != 0 {
		goto H
	}
I:
	bi = 0
	*(*uint8)(unsafe.Add(b, uint32(h+g+16))) = uint8(bi)
	k = h
	goto d
o:
	if base.B2i32(ai != 5)|base.B2i32(uint32(d-37) < 4294967261) != 0 {
		goto q
	}
	br = *(*float64)(unsafe.Add(b, uint32(q)))
	aE = base.F64_floor(br)
	if base.F64_ne(base.F64_abs(aE), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	m.StepsLeft = a - 1
	Fn12112(m, 8816670, f)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	k = 0
	goto d
J:
	aI = l << 1
	if uint64(aI) <= uint64(G) {
		goto K
	}
	al = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if B == 0 {
		goto L
	}
	s = B
	H = l&4503599627370495 | 4503599627370496
M:
	if al == 0 {
		goto N
	}
	t = al
	I = p&4503599627370495 | 4503599627370496
O:
	if t < s {
		goto P
	}
	L = H
	E = s
Q:
	N = L - I
	if N < 0 {
		x = L
		goto g
	}
	if N != 0 {
		x = N
		goto g
	}
	o = base.F64_mul(e, float64(0))
	goto c
E:
	l = base.I64_reinterpret_f64(e)
	ak = 2047
	B = base.I32_wrap_i64(int64(uint64(l)>>52)) & ak
	if B != ak {
		goto J
	}
	goto F
K:
	if aI == G {
		goto R
	}
	aG = e
S:
	o = aG
	goto c
R:
	aG = base.F64_mul(e, float64(0))
	goto S
L:
	am = 0
	aJ = l << 12
	if 0 <= aJ {
		goto T
	}
	C = am
U:
	s = C
	H = l << (uint(base.I64_extend_i32_u(1-C)) % 64)
	goto M
T:
	aK = aJ
	an = am
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = an - 1
	aL = aK << 1
	if 0 <= aL {
		aK = aL
		an = ao
		goto V
	}
	C = ao
	goto U
N:
	ap = 0
	aM = p << 12
	if 0 <= aM {
		goto W
	}
	D = ap
X:
	t = D
	I = p << (uint(base.I64_extend_i32_u(1-D)) % 64)
	goto O
W:
	aN = aM
	aq = ap
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = aq - 1
	aO = aN << 1
	if 0 <= aO {
		aN = aO
		aq = ar
		goto Y
	}
	D = ar
	goto X
P:
	J = H
	as = s
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = J - I
	if K < 0 {
		aP = J
		goto h
	}
	if K != 0 {
		aP = K
		goto h
	}
	o = base.F64_mul(e, float64(0))
	goto c
aa:
	L = aQ
	E = t
	goto Q
h:
	aQ = aP << 1
	at = as - 1
	if t < at {
		J = aQ
		as = at
		goto Z
	}
	goto aa
g:
	if uint64(x) <= 4503599627370495 {
		goto ab
	}
	P = x
	u = E
ac:
	if 0 < u {
		goto ad
	}
	aS = int64(uint64(P) >> (uint(base.I64_extend_i32_u(1-u)) % 64))
ae:
	o = base.F64_reinterpret_i64(l&int64(-9223372036854775807-1) | aS)
	goto c
ab:
	O = x
	au = E
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = au - 1
	aR = O << 1
	if uint64(O) < 2251799813685248 {
		O = aR
		au = av
		goto af
	}
	P = aR
	u = av
	goto ac
ad:
	aS = P - 4503599627370496 | base.I64_extend_i32_u(u)<<52
	goto ae
H:
	base.MemoryCopy(m, h+16, ax+1, g)
	goto I
x:
	bl = *(*int32)(unsafe.Add(b, _consts[2]))
	aC = bl
	goto B
z:
	base.MemoryCopy(m, j+16, F, i)
	goto A
r:
	aD = 6
	goto s
}
func Fn8314(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ac, e, v, w, ad, o, ae, af, x, y, ag, d, z, p, ah int32
	var A, B, ai, aj, C, D, E, F, G, H, I, ak, al, q, am, r int32
	var s, an, ao, ap, aq, ar, J, as, c, at, K, au, av, aw, ax, L int32
	var ay, az, N, O, g, h, f, l, t, aA, j, aB, P, aC, aD, Q int32
	var aE, R, S, T, U, V, aF, W, i, k, aG, X, aH, aI, Y, aJ int32
	var Z, aa, ab, n, aK, aL int32
	u = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto h
	}
	x = 1
	m.StepsLeft = b - 1
	y = Fn9628(m, o, x)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto c
	}
	F = o
	G = 9
	H = x
	I = 4
i:
	m.StepsLeft = b - 1
	Fn9611(m, G, H, 0, I, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(s) <= uint32(r) {
		goto j
	}
	J = 1
	as = base.I32_div_u_s(s-J, r)
	m.StepsLeft = b - 1
	c = Fn11438(m, as+J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	K = 1
	m.StepsLeft = b - 1
	au = Fn11442(m, c, K, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = base.I32_div_u_s(ax, L)
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = d + 16
	g = L
	h = az + N<<4
	f = O
	l = N
	t = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = O + aF
	if W != f {
		goto o
	}
	n = l
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL + (n - aK)
	goto b
e:
	if 0 < q {
		r = q
		goto d
	}
	m.StepsLeft = b - 1
	Fn9618(m, 2, 8996413, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = al
	goto e
f:
	F = C
	G = D
	H = E
	I = 0
	goto i
g:
	m.StepsLeft = b - 1
	Fn9610(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		C = u
		D = v
		E = u
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	z = 1
	if w == z {
		r = z
		goto d
	}
	p = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto r
	}
	B = 2
	m.StepsLeft = b - 1
	ai = Fn9635(m, p, e+12, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto q
	}
	C = p
	D = 9
	E = B
	goto f
h:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	d = af
	goto c
r:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	q = A
	goto e
j:
	if s == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	an = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn9677(m, l1, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	goto b
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
	if aA != 0 {
		goto b
	}
	if 2 <= uint32(g) {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[93])))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aE&64 != 0 {
		goto w
	}
	R = 262
x:
	S = Q
	T = R
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h+8))) = T
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = V
	h = h + 16
	f = f + V
	l = l + U
	t = t - U
	goto m
v:
	m.StepsLeft = b - 1
	j = Fn9574(m, g, 1, 24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if g != 0 {
		goto z
	}
A:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+P))) = uint8(aC)
	S = j
	T = 262
	goto y
z:
	base.MemoryCopy(m, P, f, g)
	goto A
w:
	R = 6
	goto x
o:
	i = W - f
	if 2 <= uint32(i) {
		goto B
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[93])))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aJ&64 != 0 {
		goto C
	}
	Z = 262
D:
	aa = Y
	ab = Z
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ab
	n = l + 1
	goto p
B:
	m.StepsLeft = b - 1
	k = Fn9574(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if i != 0 {
		goto F
	}
G:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(aH)
	aa = k
	ab = 262
	goto E
F:
	base.MemoryCopy(m, X, f, i)
	goto G
C:
	Z = 6
	goto D
}
func Fn8398(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, av, i, aw, ax, ay, J, az, c, r, K, aA, aB, j, L, g int32
	var N, h, s, t, aC, d, aD, u, v, O, aE, P, aF, e, Q, aG int32
	var aH, w, x, aI, R, y, S, k, l, aJ, T, aK, aL, U, z, V int32
	var A, B, aM, W, aN, aO, X, aP, n, aQ, aR, Y, aS, Z, aa, aT int32
	var aU, aV, aW, aX, C, aY, ab, aZ, o, ac, ad, ae, a0, p, D, a1 int32
	var a2, af, a3, a4, a5, ag, ah, ai, a6, E, a7, a8, a9, aj, ak, ba int32
	var F, bb, bc, al, am, bd, G, H, be, an, bf, bg, ao, bh, q, bi int32
	var f, bj, ap, bk, aq, bl, ar, bm, as, at, bn, bo, bp, bq, au, br int32
	var bs, bt, bu, bv, bw, bx int32
	_, _, _, _, _, _ = ax, aG, aN, aU, a4, bb
	I = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	aw = *(*int32)(unsafe.Add(a, _consts[94]))
	if aw == I {
		goto l
	}
m:
	az = m.G0
	c = az - 16
	m.G0 = c
	r = i + 12
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+36))
	j = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn9570(m, j, 4080)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	j = bv
	goto n
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
l:
	ax = 75574764
	ay = *(*int32)(unsafe.Add(a, _consts[95]))
	J = ay - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = J
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	goto m
p:
	m.StepsLeft = b - 1
	Fn9523(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
o:
	L = I
	g = aA
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if au != 0 {
		goto s
	}
e:
	m.G0 = c + 16
	goto p
r:
	N = 0
	h = L
	s = N
	t = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if t < aC {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn9570(m, g, 4088)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = h
	g = bo
	goto q
u:
	d = g + s
	aD = *(*int32)(unsafe.Add(a, uint32(d+20)))
	switch aD - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		q = h
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if bi == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = bj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq == 26 {
		goto y
	}
	as = f
	at = aq
z:
	if at&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, as)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	h = q
	s = s + 16
	t = t + 1
	goto t
f:
	q = 1
	goto c
w:
	if h&1 == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bh | 256
	goto f
v:
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if h&1 != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(v)+4))
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = aX | 256
		goto f
	}
	O = 0
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = aE + 44
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	e = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == O {
		goto B
	}
	w = Q
C:
	x = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(x+(aI|w)<<2)))
	if R == -1 {
		goto g
	}
	y = R + x
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S == e {
		A = y
		goto h
	}
	k = y
	l = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aJ != w) != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != aK {
		goto i
	}
	m.StepsLeft = b - 1
	aL = Fn26270(m, l+16, e+16, T)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		A = k
		goto h
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == -1 {
		goto g
	}
	z = U + x
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V != e {
		k = z
		l = V
		goto D
	}
	A = z
h:
	B = A
E:
	if B != 0 {
		goto F
	}
	W = O
G:
	aN = 75574748
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aO + 1
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn10206(m, W, X, aP, c, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = base.B2i32(aR == Y) | base.B2i32(aS != Y)
	if Z != 0 {
		goto H
	}
I:
	aU = 75574748
	aV = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aV - 1
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = Z
	goto c
B:
	m.StepsLeft = b - 1
	aG = Fn11993(m, e)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = aH
	goto C
g:
	B = 0
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	W = aM
	goto G
a:
	m.StepsLeft = b
	return
H:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aT | 256
	goto I
A:
	C = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if ab&65280 != 0 {
		goto J
	}
K:
	o = d + 8
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	if a0&32 == ad {
		goto j
	}
	p = ac + 40
	D = ad
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(a1) <= uint32(D) {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a2 == 0 {
		goto M
	}
	af = p + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 | 2
M:
	p = p + 16
	D = D + 1
	goto L
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	goto K
N:
	a4 = 75574748
	a5 = *(*int32)(unsafe.Add(a, _consts[94]))
	ag = 1
	*(*int32)(unsafe.Add(a, _consts[94])) = a5 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+236))
	E = 0
	m.StepsLeft = b - 1
	Fn10206(m, a6, ah, ai, E, ag, c, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = *(*int32)(unsafe.Add(a, _consts[45]))
	aj = a8 | a9
	if aj != 0 {
		goto O
	}
P:
	F = 0
	bb = 75574748
	bc = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bc - 1
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am)+18)))
	if bd&32 == F {
		goto k
	}
	G = al + 40
	H = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(be) <= uint32(H) {
		goto k
	}
	an = G + 4
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf & -3
	G = G + 16
	H = H + 1
	goto Q
j:
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ba | 256
	goto P
R:
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	q = base.B2i32(aj != F)
	goto c
k:
	goto R
x:
	m.StepsLeft = b - 1
	Fn12032(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bl&2 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = ar
	at = bm
	goto z
s:
	m.StepsLeft = b - 1
	Fn11494(m, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn9568(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, au, G, v, av, w, H, I, J, c, h, k, l, aw, K, e int32
	var s, n, L, N, O, ax, P, Q, x, R, d, i, o, S, ay, y int32
	var T, p, j, z, U, V, W, az, X, aA, A, B, Y, Z, aB, aC int32
	var aa, ab, ac, ad, ae, q, r, af, aD, ag, ah, ai, aj, C, t, ak int32
	var D, E, al, am, an, aE, ao, aF, ap, aq, u, f, g, ar, aG, as int32
	var at int64
	F = 0
	at = 0
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = at
	*(*int64)(unsafe.Add(b, uint32(l2))) = at
	if uint32(l1) <= uint32(l0) {
		goto k
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if au != 58 {
		goto l
	}
	G = 10
	v = l0 + 1
	if uint32(l1) <= uint32(v) {
		goto m
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if av != 58 {
		f = v
		g = G
		goto a
	}
	w = 2
	H = w
	I = l2 + w
	J = l0 + w
n:
	c = J
	h = H
	k = I
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = l2 + h
	if uint32(l1) <= uint32(c) {
		ah = c
		ai = l
		goto e
	}
	if h == 16 {
		goto o
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aw != 58 {
		goto p
	}
	if k != 0 {
		goto q
	}
	O = h + 2
	c = c + 1
	h = O
	k = l2 + O
	goto d
a:
	m.StepsLeft = a - 1
	ar = Fn8642(m, f, g)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	if ar != 0 {
		goto r
	}
	as = 12
s:
	m.StepsLeft = a
	return as
c:
	m.StepsLeft = a
	return u
g:
	if aq-l2 == 16 {
		u = 0
		goto c
	}
	f = ap
	g = 14
	goto a
k:
	ap = l0
	aq = l2
	goto g
l:
	H = F
	I = F
	J = l0
	goto n
m:
	f = l0
	g = G
	goto a
h:
	if k == 0 {
		goto t
	}
	t = 14
	ak = int32(uint32(C-k) >> 1)
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 0
	if t == D {
		u = D
		goto c
	}
	E = ak & 65535
	if E == 0 {
		u = D
		goto c
	}
	al = 1
	am = 2
	an = k + E<<(uint(al)%32) - am
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(an))))
	ao = t + l2
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(ao))))
	*(*uint16)(unsafe.Add(b, uint32(an))) = uint16(aF)
	*(*uint16)(unsafe.Add(b, uint32(ao))) = uint16(aE)
	t = t - am
	ak = E - al
	goto u
e:
	aj = ah
	C = ai
	goto h
b:
	m.StepsLeft = a - 1
	af = Fn8642(m, r, q)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	if af != 0 {
		goto v
	}
	ag = 12
w:
	u = ag
	goto c
x:
	q = 16
	r = j
	goto b
o:
	f = c
	g = 11
	goto a
i:
	Q = P & 255
	if Q != 58 {
		goto y
	}
	ac = e + c
	ad = ac + 1
	if uint32(ad) < uint32(l1) {
		goto z
	}
	ae = ac + 1
A:
	f = ae
	g = 13
	goto a
B:
	if uint32(l1) <= uint32(n) {
		goto C
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	P = ax
	goto i
p:
	K = 0
	e = K
	s = K
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = e + c
	if base.B2i32(3 < uint32(e))|base.B2i32(uint32(l1) <= uint32(n)) != 0 {
		goto B
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[97]))))
	if N == 255 {
		P = L
		goto i
	}
	e = e + 1
	s = s<<4 | N
	goto D
q:
	f = c
	g = 12
	goto a
C:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(s)
	aj = n
	C = l + 2
	goto h
j:
	goto x
z:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(s)
	c = ad
	h = h + 2
	goto d
y:
	x = e + c
	if Q != 46 {
		ae = x
		goto A
	}
	if e == 0 {
		goto E
	}
	R = x - e
	if 12 < uint32(h) {
		goto F
	}
	d = R
	i = 0
	o = l
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l1) {
		goto H
	}
	if i == 4 {
		ah = d
		ai = o
		goto e
	}
	ab = d
I:
	q = 18
	r = ab
	goto b
E:
	f = x
	g = 16
	goto a
F:
	f = R
	g = 15
	goto a
H:
	if i != 0 {
		goto J
	}
	T = d
K:
	p = 65535
	j = T
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if uint32((z-58)&255) <= 245 {
		goto M
	}
	V = 65535
	W = p & V
	if W != V {
		goto N
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[98]))))
	A = aA
O:
	B = j + 1
	if uint32(B) < uint32(l1) {
		p = A
		j = B
		goto L
	}
	Y = A
	Z = B
P:
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	aC = aB<<8 + Y
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(aC)
	if i&-3 == 1 {
		goto Q
	}
	aa = 0
R:
	d = Z
	i = i + 1
	o = o + aa
	goto G
J:
	S = 16
	if 3 < uint32(i) {
		q = S
		r = d
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ay != 46 {
		q = S
		r = d
		goto b
	}
	y = d + 1
	if uint32(l1) <= uint32(y) {
		ab = y
		goto I
	}
	T = y
	goto K
M:
	U = 65535
	if p&U != U {
		Y = p
		Z = j
		goto P
	}
	goto j
N:
	if W == 0 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[98]))))
	X = base.I32_extend16_s(az + p*10)
	if X <= 255 {
		A = X
		goto O
	}
	q = 17
	r = j
	goto b
Q:
	aa = 2
	goto R
f:
	m.StepsLeft = a
	return 0
v:
	ag = af
	goto w
t:
	ap = aj
	aq = C
	goto g
r:
	as = ar
	goto s
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, B, C, D, E, F, G, c, H, s, I, J, q, K, L int32
	var N, u, O, v, P, w, x, r, Q, R, t, y, l, n, S, z int32
	var T, U, e, V, W, X, Y, f, Z, aa, ab, ac, g, ad, ae, af int32
	var ag, o, ah, ai, h, aj, ak, al, p, am, an, i, ao, ap, aq, j int32
	var ar, as, at, k int32
	var au, av, aw, ax, ay int64
	_ = J
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	C = Fn9648(m, B, 8566388, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	c = Fn11714(m, F, 8394278, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	s = 2
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		k = s
		goto c
	}
	J = 75658200
	q = *(*int32)(unsafe.Add(a, uint32(c)+72))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if K&4 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	P = *(*int32)(unsafe.Add(a, _consts[102]))
	w = v + (P|q)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto e
	}
	r = x + v
	Q = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if q == Q {
		goto i
	}
j:
	w = r + 12
	goto h
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto d
k:
	if t == 0 {
		k = s
		goto c
	}
	switch l2 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	l = Fn26283(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn9571(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	z = n + 16
	if l != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(T)
b:
	k = 262
	goto c
f:
	goto k
e:
	t = 0
	goto f
g:
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(L) <= uint32(q) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[101]))
	u = N + q<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O != 0 {
		t = u
		goto f
	}
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if R == 0 {
		t = r
		goto f
	}
	goto j
n:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+60)))
	switch U {
	case 0:
		goto q
	case 1:
		goto r
	case 2, 3, 4, 5:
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
	default:
		k = s
		goto c
	}
m:
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(av)
	k = 4
	goto c
l:
	au = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(au)
	k = 4
	goto c
o:
	base.MemoryCopy(m, z, y, l)
	goto p
x:
	m.StepsLeft = b - 1
	j = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+25)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	ay = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ay
	at = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(at)
	goto b
w:
	m.StepsLeft = b - 1
	i = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+25)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ax = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ax
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(aq)
	goto b
v:
	m.StepsLeft = b - 1
	p = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 7234316338219869540
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto b
u:
	m.StepsLeft = b - 1
	h = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aw = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aw
	al = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(al)
	goto b
t:
	m.StepsLeft = b - 1
	o = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 7234298806164024681
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto b
s:
	m.StepsLeft = b - 1
	g = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	af = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = ag
	goto b
r:
	m.StepsLeft = b - 1
	f = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ab = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(ac)
	goto b
q:
	m.StepsLeft = b - 1
	e = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	X = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	Y = int32(*(*uint16)(unsafe.Add(a, _consts[115])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(Y)
	goto b
}
func Fn9702(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ad, b, J, l, n, o, p, q, r, s, t, z, A, ae, af int32
	var K, ag, L, N, B, g, f, h, O, P, ah, ai, C, Q, R, aj int32
	var ak, al, am, an, S, T, U, D, i, j, e, k, u, V, v, w int32
	var ao, x, ap, aq, ar, E, W, X, as, at, au, av, aw, y, F, Y int32
	var ax, Z, aa, G, ab, H, ac, ay, I, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	var aI int64
	_, _, _, _ = ah, am, aq, av
	d = 0
	ad = m.G0
	b = ad - 400
	m.G0 = b
	J = -1
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
	t = d
	z = d
	A = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch J - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ae == 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[118]))
	L = ag
	N = 0
k:
	B = N
	g = L
	f = p
	h = r
	O = z
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 0 {
		goto l
	}
	if O == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = n
	m.StepsLeft = c - 1
	Fn26071(m, 1)
	a = m.M
	c = m.StepsLeft
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = b + 400
	m.StepsLeft = c
	return
b:
	ax = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	m.StepsLeft = c
	return
c:
	goto o
d:
	D = S
	i = l
	j = T
	e = q
	k = s
	u = t
	V = z
	v = U
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 0 {
		goto r
	}
	if V != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = c - 1
	av = m.T0[as].(func(*base.Module, int32, int32) int32)(m, at, au)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		Y = v
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = k
	y = i
	F = e
f:
	D = 0
	i = y
	j = j - 1
	e = F
	v = y
	goto e
h:
	L = o
	N = 1
	goto k
i:
	S = 1
	T = n
	U = A
	goto d
j:
	af = *(*int32)(unsafe.Add(a, _consts[120]))
	K = *(*int32)(unsafe.Add(a, _consts[121]))
	S = 0
	T = K
	U = af + K*24
	goto d
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto c
	}
	ah = 75658040
	ai = *(*int32)(unsafe.Add(a, _consts[119]))
	C = b + 16
	*(*int32)(unsafe.Add(a, _consts[119])) = C
	Q = b + 12
	R = 0
	if 0|base.B2i32(Q == R) == R {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = 1
	f = P
	h = ai
	O = 0
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	goto u
v:
	B = 0
	g = g + 4
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+84))
	al = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, aj, ak)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		Y = A
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = h
	goto v
s:
	*(*int32)(unsafe.Add(a, _consts[119])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = j
	m.StepsLeft = c - 1
	Fn26071(m, 1)
	a = m.M
	c = m.StepsLeft
	goto n
r:
	if j == 0 {
		goto c
	}
	w = v - 24
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v-16))))
	if ao == 0 {
		y = w
		F = e
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if ap == 0 {
		y = w
		F = x
		goto f
	}
	aq = 75658040
	ar = *(*int32)(unsafe.Add(a, _consts[119]))
	E = b + 192
	*(*int32)(unsafe.Add(a, _consts[119])) = E
	W = b + 12
	X = 0
	if 0|base.B2i32(W == X) == X {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	D = 1
	i = w
	e = x
	k = ar
	u = x + 40
	V = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	goto x
p:
	Z = int32(aI)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 12
	H = 0
	ac = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if base.B2i32(ac == H)|base.B2i32(ab == H) == H {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if I != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn26059(m, G, aa)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if ay == ab {
		goto B
	}
	I = 0
C:
	goto z
B:
	I = ac
	goto C
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+372))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+368))
	J = I
	l = aA
	n = az
	o = aE
	p = aF
	q = aB
	r = aG
	s = aD
	t = aC
	z = aa
	A = Y
	goto g
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, X, Y, b, Z, z, d, A, aa, ab, o, ac, ad, p, ae, q int32
	var af, ag, f, B, C, ah, ai, D, j, aj, E, ak, g, r, al, am int32
	var s, an, ao, F, t, ap, G, aq, k, h, H, u, I, J, v, e int32
	var ar, K, l, L, as, at, au, N, av, O, w, aw, ax, P, Q, R int32
	var ay, az, aA, aB, n, S, T, x, y, i, U, V, aC int32
	_, _ = X, ap
	W = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = c - 1
	X = Fn9657(m, l0, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	Z = *(*int32)(unsafe.Add(a, _consts[122]))
	if l4 != 0 {
		goto h
	}
	z = l2
i:
	if l2 != 0 {
		goto j
	}
	d = z
k:
	A = b + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 2 {
		goto l
	}
	base.MemoryCopy(m, A, l1, int32(92))
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au | 4194304
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 6776 {
		goto m
	}
	O = N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 6776
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aw&64 == 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P != 0 {
		goto q
	}
	Q = 0
r:
	if P != 0 {
		goto s
	}
	R = 0
t:
	y = Q
	i = R
u:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	if y == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V | 1
	if base.B2i32(i == 0)|V&16 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
e:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
h:
	z = Z
	goto i
j:
	d = l2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = d
	i = l4
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if T == 0 {
		x = n
		goto d
	}
	base.MemoryFill(m, n, int32(0), T)
	x = n
	goto d
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = c - 1
	az = Fn9571(m, ay)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = az
	S = aB | 67108864
	goto f
l:
	base.MemoryCopy(m, A, l1, int32(156))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab&-4194433 | 4194304
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ac&64 == 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p != 0 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if q&1 != 0 {
		goto z
	}
	f = q
A:
	if l5 == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if D == 0 {
		goto C
	}
	if f != 0 {
		g = f
		goto c
	}
	m.StepsLeft = c - 1
	j = Fn11462(m, D)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if E&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = j
	g = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
C:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r&1 != 0 {
		goto E
	}
	s = r
F:
	if s != 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F&4194304 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = base.B2i32(t != d)
	if t != d {
		goto H
	}
	G = 0
I:
	if G != 0 {
		goto b
	}
	if t != d {
		goto J
	}
K:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = (aq + 7) & -8
	h = *(*int32)(unsafe.Add(a, _consts[124]))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(k) <= uint32(H-u) {
		goto L
	}
	I = k + 16
	J = H - h
	if uint32(J) < uint32(I) {
		goto M
	}
	v = J
N:
	m.StepsLeft = c - 1
	e = Fn9571(m, v)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[124])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + v
	K = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = K + k
	l = K
O:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if L&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = l
	S = at & -67108865
	goto f
v:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto y
z:
	af = *(*int32)(unsafe.Add(a, _consts[123]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+q)))
	f = ag
	goto A
B:
	if f != 0 {
		C = f
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B != 0 {
		C = B
		goto g
	}
	g = 0
	goto c
g:
	m.StepsLeft = c - 1
	ah = Fn11462(m, C)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto c
D:
	ak = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(ak+E))) = j
	g = j
	goto c
E:
	al = *(*int32)(unsafe.Add(a, _consts[123]))
	am = *(*int32)(unsafe.Add(a, uint32(al+r)))
	s = am
	goto F
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an != d {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ao&4 == 0 {
		x = s
		goto d
	}
	goto b
H:
	G = F & 128
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = u + k
	l = u
	goto O
M:
	v = I
	goto N
P:
	as = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(as+L))) = l
	goto Q
m:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	O = av
	goto n
o:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	goto p
q:
	Q = d
	goto r
s:
	R = l4
	goto t
}
func Fn10129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, aQ, aR, V, aS, W, X, Y, Z, i, aa, ab, ac, p, q int32
	var r, s, aT, aU, ad, ae, t, aV, aW, g, u, af, aX, ag, ah, ai int32
	var v, w, x, y, aY, aZ, aj, ak, z, a0, a1, h, al, am, a2, an int32
	var ao, ap, A, B, C, D, a3, a4, aq, ar, E, a5, j, F, a6, a7 int32
	var G, a8, a9, ba, H, I, J, bb, K, bc, L, bd, as, N, be, at int32
	var bf, f, bg, au, bh, av, aw, bi, bj, l, ax, bk, bl, O, P, bm int32
	var ay, Q, az, n, o, bn, aA, bo, bp, aB, R, aC, S, T, aD, bq int32
	var c, aE, br, bs, bt, aF, aG, aH, aI, aJ, aK, bu, bv, aL, bw, U int32
	var aM, bx, by, bz, bA, bB, bC, bD, bE, aN, aO, bF, bG, bH, bI, bJ int32
	var aP, e int32
	_ = bk
	k = m.G0
	d = k + -64
	m.G0 = d
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aQ&32 != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[89]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+260))
	i = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if X == i {
		goto r
	}
	g = X
	u = Y
s:
	af = *(*int32)(unsafe.Add(a, uint32(u)+264))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aX == g {
		goto t
	}
	h = g
	al = u
u:
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a2 != h {
		goto e
	}
	an = 16
	ao = l0 + an
	ap = am + an
	if ao == ap {
		goto v
	}
	A = ao
	B = ap
	C = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto x
	}
	D = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[0]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[0]))))
	if aq == ar {
		A = A + D
		B = B + D
		C = C - D
		goto w
	}
	E = aq - ar
g:
	if E != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[116]))
	j = a5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if a6 == 8 {
		goto z
	}
	if F != 0 {
		H = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G != 0 {
		goto A
	}
B:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = ba
	goto y
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
c:
	e = 0
	goto b
d:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if bg&1 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if au == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, _consts[123]))
	av = *(*int32)(unsafe.Add(a, uint32(bh+au)))
	if av != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bi = Fn9650(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	l = bi
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == 0 {
		goto E
	}
	O = ax
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P+(bm|O)<<2)))
	if ay == -1 {
		goto k
	}
	Q = ay + P
	az = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if az == l1 {
		S = Q
		goto l
	}
	n = Q
	o = az
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bn != O) != 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aA != bo {
		goto m
	}
	m.StepsLeft = b - 1
	bp = Fn26270(m, o+16, l1+16, aA)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		S = n
		goto l
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aB == -1 {
		goto k
	}
	R = aB + P
	aC = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aC != l1 {
		n = R
		o = aC
		goto G
	}
	S = R
l:
	T = S
H:
	if T == 0 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aE&1 != 0 {
		goto J
	}
	if aE&4 != 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bt = Fn11782(m, bs, l2)
	a = m.M
	b = m.StepsLeft
	aF = bt
L:
	aG = aF
M:
	if aG == 0 {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bv&2 != 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = 0
	if base.B2i32(U&2048 == aM)|(U&16|l3&256) == aM {
		goto P
	}
Q:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE != 11 {
		e = c
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN&128 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN | 128
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn9652(m, c, l1, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ & -129
	if bH != 0 {
		goto S
	}
	aP = c
T:
	e = aP
	goto b
e:
	m.StepsLeft = b - 1
	at = Fn10217(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if at == 0 {
		goto c
	}
	f = at
	goto d
q:
	aR = *(*int32)(unsafe.Add(a, _consts[125]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aR) <= uint32(int32(uint32(V-1)>>2)) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[123]))
	W = *(*int32)(unsafe.Add(a, uint32(aS+V)))
	if W != 0 {
		f = W
		goto d
	}
	goto e
U:
	if l2 == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 0 {
		f = as
		goto d
	}
	N = 0
	m.StepsLeft = b - 1
	Fn12108(m, N, 8445197, N)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = N
	goto b
W:
	if l2 != 0 {
		f = l2
		goto d
	}
	K = 0
	m.StepsLeft = b - 1
	Fn12108(m, K, 8677018, K)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = K
	goto b
r:
	aa = 16
	ab = l0 + aa
	ac = Z + aa
	if ab == ac {
		goto X
	}
	p = ab
	q = ac
	r = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto Z
	}
	s = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[0]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[0]))))
	if ad == ae {
		p = p + s
		q = q + s
		r = r - s
		goto Y
	}
	t = ad - ae
n:
	if t == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, _consts[89]))
	g = aV
	u = aW
	goto s
X:
	t = 0
	goto n
Z:
	t = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto n
t:
	ag = 16
	ah = l0 + ag
	ai = af + ag
	if ah == ai {
		goto aa
	}
	v = ah
	w = ai
	x = g
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto ac
	}
	y = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[0]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto ab
	}
	z = aj - ak
o:
	if z == 0 {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	h = a0
	al = a1
	goto u
aa:
	z = 0
	goto o
ac:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto o
v:
	E = 0
	goto g
x:
	E = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto g
p:
	if I != 0 {
		f = I
		goto d
	}
	J = 0
	m.StepsLeft = b - 1
	Fn12108(m, J, 8677170, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = J
	goto b
h:
	I = 0
	goto p
ad:
	I = H
	goto p
f:
	goto ad
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = a7
	goto f
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a8 != 1 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a9 != 0 {
		H = 0
		goto f
	}
	goto B
a:
	m.StepsLeft = b
	return 0
V:
	L = 0
	m.StepsLeft = b - 1
	Fn12108(m, L, 8676818, L)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = L
	goto b
i:
	l = f + 132
	goto j
C:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		l = aw
		goto j
	}
	goto D
E:
	m.StepsLeft = b - 1
	bk = Fn11993(m, l1)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bl
	goto F
k:
	T = 0
	goto H
I:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	aD = 0
	m.StepsLeft = b - 1
	Fn12108(m, aD, 8855786, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = aD
	goto b
J:
	aF = 1
	goto L
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = base.B2i32(br == l2)
	goto M
N:
	if l3&256 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH&4 != 0 {
		goto ae
	}
	aI = 8779470
af:
	if aH&1 != 0 {
		goto ag
	}
	aJ = aI
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aJ
	aK = 0
	m.StepsLeft = b - 1
	Fn12108(m, aK, 8855652, k+-16)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = aK
	goto b
ae:
	aI = 8686966
	goto af
ag:
	aJ = 8820904
	goto ah
O:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	aL = 0
	m.StepsLeft = b - 1
	Fn12108(m, aL, 8399353, k+-32)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = aL
	goto b
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by == 2 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn10250(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == 2 {
		goto ak
	}
al:
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	if bD != 0 {
		goto c
	}
	goto Q
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U | 16
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC & -17
	goto al
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aO = 0
	m.StepsLeft = b - 1
	Fn12108(m, aO, 8855736, k+-48)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = aO
	goto b
S:
	aP = 0
	goto T
}
func Fn10470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, k, u, v, T, h, i, w, x, y, z, c, A, B, e, U int32
	var V, W, X, l, Y, C, Z, D, aa, ab, ac, E, ad, ae, af, n int32
	var ag, F, ah, G, ai, aj, ak, al, H, am, an, ao, ap, o, aq, I int32
	var ar, J, as, at, au, av, f, aw, ax, ay, az, aA, K, aB, aC, d int32
	var g, aD, L, aE, aF, aG, aH, p, aI, j, aJ, aK, aL, q, aM, aN int32
	var r, N, aO, aP, s, aQ, O, aR, P, aS, aT, aU, aV, aW, t, aX int32
	var Q, aY, R, aZ, a0, a1 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if u == 12 {
		goto l
	}
	h = k
	i = u
m:
	w = i & 255
	if w == 7 {
		goto n
	}
	if w == 10 {
		goto o
	}
	c = h
	A = i
p:
	B = A & 255
	switch B - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(B) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10460(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aQ == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aR - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12032(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 1
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aX == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aY - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn12032(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a1 + 56
l:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	h = v
	i = T
	goto m
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aD) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	L = Fn11462(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aF&64 != 0 {
		p = L
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG - 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aH
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	j = Fn11482(m, p, l0+aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aN
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if N&65280 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	goto b
n:
	d = h
	goto c
o:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	A = z
	goto p
q:
	m.StepsLeft = b - 1
	Fn10469(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ag == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn12032(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto b
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10458(m, e, 0, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Z - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn12032(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11805(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	if i&255 != 10 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if am == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn10267(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aq == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn12032(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	f = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ax != 2 {
		d = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
t:
	p = g
	goto h
u:
	m.StepsLeft = b - 1
	Fn10260(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, y, z, A, c, q, h, O, P, Q, R, S int32
	var B, T, U, V, W, C, X, Y, Z, aa, ab, i, ac, ad, ae, af int32
	var ag, D, ah, ai, d, j, aj, E, ak, al, am, an, r, ao, e, ap int32
	var p, aq, ar, s, as, at, au, av, aw, F, ax, t, ay, f, u, az int32
	var G, aA, n, aB, v, aC, aD, w, H, aE, k, aF, I, aG, aH, aI int32
	var aJ, aK, aL, x, aM, J, aN, K, aO, aP, aQ int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto k
	}
	if o == 10 {
		goto l
	}
	c = l
	q = o
m:
	switch q - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(q) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10460(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aM == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aN - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn12032(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn11462(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = E
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn10465(m, r, l0+ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto r
	}
	t = e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if G&65280 == 0 {
		n = f
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
i:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if H&65280 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	I = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A == 7 {
		d = z
		goto c
	}
	c = z
	q = A
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10459(m, c, l0+U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10458(m, h, l0+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	B = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11805(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	if o != 10 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn10267(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ad != 2 {
		d = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
q:
	r = j
	goto g
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto u
	}
	F = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = F
		goto h
	}
	t = F
	goto s
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn10273(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto i
t:
	m.StepsLeft = b - 1
	Fn12032(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, z, A, T, p, i, B, C, D, q, d, U, V, W, c int32
	var X, Y, Z, aa, ab, E, ac, ad, ae, g, e, af, F, ag, ah, ai int32
	var aj, h, ak, j, al, k, r, G, am, an, f, ao, s, H, ap, aq int32
	var l, ar, as, at, au, n, av, t, aw, ax, u, I, ay, az, aA, v int32
	var aB, J, aC, K, aD, aE, aF, aG, w, aH, L, aI, N, aJ, aK, aL int32
	var aM, aN, x, aO, O, aP, P, aQ, aR, aS, y, aT, Q, aU, R, aV int32
	var aW, aX int32
	_ = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if z == 12 {
		goto l
	}
	p = z
	i = o
m:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto n
	}
o:
	if q&255 == 8 {
		goto p
	}
	if uint32(q&255) <= 2 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10528(m, d, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aF&6 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aH == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aI - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn12032(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn12032(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if aT == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aU - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn12032(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	p = T
	i = A
	goto m
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn10531(m, h, l0+ak, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto r
	}
	if r != 8 {
		goto s
	}
	G = l0 + k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if am != 0 {
		f = G
		goto d
	}
	m.StepsLeft = b - 1
	Fn10270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 75657784
d:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ao != 10 {
		l = j
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	H = s + 8
	ap = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ap == 0 {
		l = H
		goto j
	}
	m.StepsLeft = b - 1
	Fn10520(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = H
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ax
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if I&65280 == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aB == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn12032(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(af) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	F = Fn11462(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		h = F
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aj
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		g = C
		goto f
	}
	q = D
	d = C
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10527(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	c = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		h = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
u:
	h = e
	goto c
r:
	f = l0 + k
	goto d
s:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[126])))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = l
	goto t
}
func Fn10730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, ab, e, ac, u, E, F, ad, v, q, G, H, I, r, J int32
	var K, ae, af, ag, L, ah, N, ai, aj, k, h, ak, O, al, am, an int32
	var ao, d, ap, f, w, x, aq, s, P, l, ar, y, z, Q, R, i int32
	var t, as, at, S, j, au, av, aw, ax, ay, az, n, aA, aB, aC, T int32
	var aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, p, A, aM, aN, aO, B int32
	var aP, U, aQ, V, aR, aS, aT, C, aU, W, aV, X, aW, aX, aY int32
	var c, Y, D, Z float64
	_, _ = aG, aM
	aa = m.G0
	g = aa - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + ac
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E == 12 {
		goto m
	}
	v = E
	q = u
n:
	switch v - 7 {
	case 0:
		k = q
		goto g
	default:
		r = v
		J = q
	case 3:
		goto o
	}
p:
	switch r - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(r) {
		goto s
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aP == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn12032(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aU == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aV - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn12032(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aY + 28
m:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	v = ad
	q = F
	goto n
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ak) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	O = Fn11462(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if am&64 != 0 {
		d = O
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an - 1
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	d = ao
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ap - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	Fn10729(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = G + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if I == 7 {
		k = H
		goto g
	}
	r = I
	J = H
	goto p
q:
	L = 0
	m.StepsLeft = b - 1
	Fn12108(m, L, 8480587, L)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, K, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	N = 0
	m.StepsLeft = b - 1
	Fn12108(m, N, 8725606, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto j
f:
	m.StepsLeft = b - 1
	aM = Fn11493(m, d, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = p
	goto f
A:
	m.StepsLeft = b - 1
	Fn10261(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p = aK
	goto e
w:
	p = 1
	goto e
v:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aG = Fn11490(m, d, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	o = aF
	goto d
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 == 0 {
		goto B
	}
C:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto D
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto E
	}
	n = base.I32_trunc_sat_f64_s(c)
k:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11496(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	p = av
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		o = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto H
	}
I:
	s = f + 16
	P = g + 12
	l = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	y = base.B2i32(ar == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(s+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = l
		goto c
	}
	Q = x - y
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= z) != 0 {
		j = l
		goto c
	}
	i = z - 48
	t = y + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if x == t {
		goto K
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	S = (at - 48) & 255
	if 9 < uint32(S) {
		j = l
		goto c
	}
	i = i*10 + S
	t = t + 1
	goto J
H:
	if w != 45 {
		o = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((aq-58)&255) < 246 {
		o = f
		goto d
	}
	goto I
L:
	if j == 0 {
		o = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = au
	goto f
c:
	goto L
K:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if as == 45 {
		goto M
	}
	if i < 0 {
		j = l
		goto c
	}
N:
	j = 1
	goto c
M:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto N
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	goto C
D:
	m.StepsLeft = b - 1
	Fn11849(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	goto k
E:
	m.StepsLeft = b - 1
	Fn11849(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto O
	}
	Z = D
P:
	n = base.I32_trunc_sat_f64_u(Z)
	goto k
O:
	Z = base.F64_add(base.F64_ceil(D), Y)
	goto P
F:
	m.StepsLeft = b - 1
	Fn11850(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
l:
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	if aE == 0 {
		A = n
		goto f
	}
	goto b
	goto b
}
func Fn10731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, g, Z, t, aa, u, E, F, ab, q, G, H, I, ac, v, ad int32
	var ae, J, w, K, af, ag, ah, L, ai, N, aj, ak, l, h, al, O int32
	var am, an, ao, ap, d, e, aq, f, x, y, ar, r, P, n, as, z int32
	var A, Q, R, i, s, at, au, S, j, av, aw, ax, ay, az, aA, aB int32
	var o, aC, aD, aE, T, aF, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO int32
	var aP, p, B, aQ, aR, aS, C, aT, U, aU, V, aV, aW, aX int32
	var c, W, D, X float64
	_, _ = aN, aQ
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aa
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E == 12 {
		goto l
	}
	q = u
	G = E
m:
	switch G - 7 {
	case 0:
		l = q
		goto g
	default:
		v = q
	case 3:
		goto n
	}
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ad == 0 {
		goto p
	}
	J = t
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	switch w - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 3 <= uint32(w) {
		goto t
	}
	if w != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aT == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aU - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn12032(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aX + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(al) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	O = Fn11462(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		d = O
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao - 1
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ap
i:
	e = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aq {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	default:
	case 9:
		goto D
	case 10:
		goto E
	}
	m.StepsLeft = b - 1
	Fn10729(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = H + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ac == 7 {
		l = I
		goto g
	}
	v = I
	goto o
l:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	q = F
	G = ab
	goto m
p:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		J = 75657784
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	L = 0
	m.StepsLeft = b - 1
	Fn12108(m, L, 8480587, L)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+52))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, K, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	N = 0
	m.StepsLeft = b - 1
	Fn12108(m, N, 8725606, N)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	d = h
	goto i
f:
	m.StepsLeft = b - 1
	aQ = Fn11493(m, d, B)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	B = p
	goto f
c:
	m.StepsLeft = b - 1
	aN = Fn11490(m, d, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	k = aM
	goto c
D:
	m.StepsLeft = b - 1
	Fn10261(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p = aK
	goto e
z:
	p = 1
	goto e
y:
	p = 0
	goto e
x:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	k = aH
	goto c
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 == 0 {
		goto F
	}
G:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto H
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto I
	}
	o = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11496(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ax + 8
	goto v
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aw
	goto e
C:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < x {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x <= 47 {
		goto L
	}
M:
	r = f + 16
	P = g + 12
	n = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = base.B2i32(as == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(r+z))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		j = n
		goto d
	}
	Q = y - z
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= A) != 0 {
		j = n
		goto d
	}
	i = A - 48
	s = z + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if y == s {
		goto O
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	S = (au - 48) & 255
	if 9 < uint32(S) {
		j = n
		goto d
	}
	i = i*10 + S
	s = s + 1
	goto N
L:
	if x != 45 {
		k = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		k = f
		goto c
	}
	goto M
P:
	if j == 0 {
		k = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = av
	goto f
d:
	goto P
O:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 45 {
		goto Q
	}
	if i < 0 {
		j = n
		goto d
	}
R:
	j = 1
	goto d
Q:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto R
F:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	goto G
H:
	m.StepsLeft = b - 1
	Fn11849(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	goto j
I:
	m.StepsLeft = b - 1
	Fn11849(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), W)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto S
	}
	X = D
T:
	o = base.I32_trunc_sat_f64_u(X)
	goto j
S:
	X = base.F64_add(base.F64_ceil(D), W)
	goto T
J:
	m.StepsLeft = b - 1
	Fn11850(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto K
k:
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG == 0 {
		B = o
		goto f
	}
	goto b
	goto b
}
func Fn11004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aF, B, T, U, aG, c, V, W, X, aH, e, o, aI, i, aJ int32
	var Y, aK, aL, C, aM, Z, D, aN, l, p, aO, aP, d, E, F, aQ int32
	var aa, G, ab, aR, j, aS, aT, aU, aV, aW, aX, q, aY, aZ, ac, a0 int32
	var ad, ae, a1, af, a2, f, a3, r, a4, ag, ah, H, I, ai, aj, a5 int32
	var a6, ak, s, al, t, am, u, a7, a8, an, a9, ao, ap, ba, aq, bb int32
	var g, bc, v, bd, ar, as, J, K, at, au, be, bf, av, w, aw, x int32
	var ax, L, n, bg, bh, bi, bj, k, N, bk, bl, O, bm, bn, bo, P int32
	var h, bp, y, bq, ay, az, Q, R, aA, aB, br, bs, aC, z, aD, A int32
	var aE, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + aF
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if T == 12 {
		goto r
	}
	c = B
	V = T
s:
	W = *(*int32)(unsafe.Add(a, uint32(S)+28))
	X = V & 255
	if X == 10 {
		goto t
	}
	e = c
u:
	o = W - 12
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if int32(uint32(aI)>>(uint(X)%32))&1 != 0 {
		goto a
	}
	if e == c {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if aJ&16 != 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = 0
	if Z&65280 == D {
		l = c
		p = D
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	l = c
	p = D
e:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if int32(uint32(aO)>>(uint(aP)%32))&1 == 0 {
		d = l
		E = p
		goto l
	}
a:
	m.StepsLeft = b
	return l1 + 28
r:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	c = U
	V = aG
	goto s
t:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	e = aH + 8
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if F&29360128 == 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ != 8 {
		goto c
	}
	aa = W - 16
	if F&4194304 != 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if a7&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aq = Fn10217(m, u, 388)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if aq == 0 {
		goto c
	}
	g = aq
m:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if v == g {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bd&1 != 0 {
		goto A
	}
	av = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = base.B2i32(w == g)
	if w == g {
		x = aw
		goto f
	}
	if w != 0 {
		av = w
		goto B
	}
	x = aw
f:
	ax = x
C:
	if ax != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L&4096 != 0 {
		goto D
	}
E:
	if L&32768 == 0 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bi != 8 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, _consts[116]))
	k = bj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bk == 8 {
		goto G
	}
	if N != 0 {
		P = N
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 0 {
		goto H
	}
I:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bo
	goto F
v:
	d = e
	E = 0
	goto l
w:
	l = e
	p = i
	goto e
x:
	bG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(c))) = bG
	m.StepsLeft = b - 1
	Fn9567(m, i)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		l = c
		p = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
h:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn10242(m, bD, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bF
J:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	m.StepsLeft = b - 1
	bB = Fn10241(m, G, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB == 0 {
		goto h
	}
	goto a
y:
	G = *(*int32)(unsafe.Add(a, uint32(aa)))
	if F&524288 != 0 {
		goto J
	}
	ab = G + 4
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	j = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab+aR<<3) <= uint32(j) {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aS&8 != 0 {
		goto L
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aY&32 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	af = Fn10217(m, q, 388)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if af == 0 {
		goto i
	}
	f = af
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if r == f {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a4&1 != 0 {
		goto N
	}
	ak = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(s == f)
	if s == f {
		t = al
		goto j
	}
	if s != 0 {
		ak = s
		goto O
	}
	t = al
j:
	am = t
P:
	if am != 0 {
		goto a
	}
i:
	j = j + 8
	goto K
L:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	m.StepsLeft = b - 1
	aW = Fn10241(m, aT, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		goto i
	}
	goto a
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[125]))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ac-1)>>2)) < uint32(aZ) {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	ae = Fn10210(m, q, 0, 128)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if ae != 0 {
		f = ae
		goto o
	}
	goto i
Q:
	a0 = *(*int32)(unsafe.Add(a, _consts[123]))
	ad = *(*int32)(unsafe.Add(a, uint32(a0+ac)))
	if ad != 0 {
		f = ad
		goto o
	}
	goto R
N:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if ag == 0 {
		goto S
	}
	ah = ag + 1
	H = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ah - 1
	ai = 0
	aj = base.B2i32(I != ai)
	if I == ai {
		t = aj
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+288))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+H)))
	if a6 != f {
		ah = I
		H = H + 4
		goto T
	}
	t = aj
	goto j
S:
	am = 0
	goto P
z:
	a8 = *(*int32)(unsafe.Add(a, _consts[125]))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(an-1)>>2)) < uint32(a8) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	ap = Fn10210(m, u, 0, 128)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if ap != 0 {
		g = ap
		goto m
	}
	goto c
U:
	a9 = *(*int32)(unsafe.Add(a, _consts[123]))
	ao = *(*int32)(unsafe.Add(a, uint32(a9+an)))
	if ao != 0 {
		g = ao
		goto m
	}
	goto V
A:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if ar == 0 {
		goto W
	}
	as = ar + 1
	J = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = as - 1
	at = 0
	au = base.B2i32(K != at)
	if K == at {
		x = au
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bf = *(*int32)(unsafe.Add(a, uint32(be+J)))
	if bf != g {
		as = K
		J = J + 4
		goto X
	}
	x = au
	goto f
W:
	ax = 0
	goto C
D:
	n = 0
	m.StepsLeft = b - 1
	bg = Fn9714(m, d, n, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto E
d:
	if E != 0 {
		goto Y
	}
p:
	bu = *(*int32)(unsafe.Add(a, _consts[116]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	bx = Fn10229(m, L, d, int32(uint32(bw)>>31), 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if bx != 0 {
		goto a
	}
	goto h
q:
	if h == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if y == h {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bq&1 != 0 {
		goto Z
	}
	aC = y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(z == h)
	if z == h {
		A = aD
		goto k
	}
	if z != 0 {
		aC = z
		goto aa
	}
	A = aD
k:
	aE = A
ab:
	if aE != 0 {
		goto a
	}
	goto d
n:
	h = 0
	goto q
ac:
	h = P
	goto q
g:
	goto ac
G:
	bl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = bl
	goto g
H:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bm != 1 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bn != 0 {
		P = 0
		goto g
	}
	goto I
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if ay == 0 {
		goto ad
	}
	az = ay + 1
	Q = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = az - 1
	aA = 0
	aB = base.B2i32(R != aA)
	if R == aA {
		A = aB
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)+288))
	bs = *(*int32)(unsafe.Add(a, uint32(br+Q)))
	if bs != h {
		az = R
		Q = Q + 4
		goto ae
	}
	A = aB
	goto k
ad:
	aE = 0
	goto ab
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bt != 0 {
		goto h
	}
	goto p
	goto p
}
func Fn11016(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, A, n, i, B, s, C, D, aa, o, ab, h, c, ac, E, F int32
	var g, ad, t, ae, af, G, ag, j, d, ah, H, ai, I, aj, ak, al int32
	var am, e, an, ao, ap, aq, J, ar, u, as, at, K, au, av, aw, L int32
	var ax, ay, az, N, aA, aB, aC, v, aD, p, aE, aF, O, aG, aH, P int32
	var w, aI, aJ, Q, aK, R, aL, S, aM, q, x, aN, T, k, U, aO int32
	var V, aP, W, X, Y, y, aQ, l, z, aR, r, f int32
	Z = m.G0
	A = 16
	n = Z - A
	m.G0 = n
	i = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto j
	}
	C = s - 1
	D = C + i
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aa != 58 {
		s = C
		goto i
	}
	o = D
k:
	if uint32(o) <= uint32(i) {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if ab != 58 {
		goto c
	}
	h = o + (i ^ -1)
	m.StepsLeft = b - 1
	c = Fn9571(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	E = c + 16
	if h != 0 {
		goto l
	}
m:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(F)
	m.StepsLeft = b - 1
	g = Fn10220(m, c, F, 512)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	j = B - h - 2
	m.StepsLeft = b - 1
	d = Fn9571(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = d + 16
	if j != 0 {
		goto o
	}
p:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j+H))) = uint8(ai)
	I = *(*int32)(unsafe.Add(a, uint32(g)+260))
	if I != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	al = Fn11791(m, g, d, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
r:
	if e == 0 {
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	N = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aB&16 == 0 {
		goto t
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if P != 2 {
		T = P
		k = e
		U = g
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if w&1 != 0 {
		goto v
	}
	Q = w
w:
	if Q != 0 {
		q = e
		x = g
		goto f
	}
	m.StepsLeft = b - 1
	Fn10282(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = e
	x = g
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	T = aN
	k = q
	U = x
u:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+44))
	V = l1 + aO + 3
	if T != 1 {
		goto x
	}
	Y = V
y:
	y = Y << 4
	aQ = *(*int32)(unsafe.Add(a, _consts[127]))
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if uint32(aQ-l) < uint32(y) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = l + y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 33554432
	r = l
A:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	f = r
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b - 1
	R = Fn10280(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if R != 0 {
		q = R
		x = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	S = 0
	m.StepsLeft = b - 1
	Fn12108(m, S, 9027839, n)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = S
	goto b
j:
	o = 0
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	base.MemoryCopy(m, E, i, h)
	goto m
n:
	t = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		f = t
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	G = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		f = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = t
	goto b
o:
	base.MemoryCopy(m, H, h+i+2, j)
	goto p
q:
	m.StepsLeft = b - 1
	aj = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	goto r
s:
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	if an == 0 {
		goto B
	}
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	u = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		f = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		f = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = u
	goto b
B:
	m.StepsLeft = b - 1
	Fn10257(m, g, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	m.StepsLeft = b - 1
	Fn10258(m, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aD&4 == v {
		f = v
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aE&64 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aF - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9523(m, p)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn11784(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = v
	goto b
v:
	aI = *(*int32)(unsafe.Add(a, _consts[123]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+w)))
	Q = aJ
	goto w
x:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+60))
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(W) < uint32(l1) {
		goto D
	}
	X = l1
E:
	Y = aP + V - X
	goto y
D:
	X = W
	goto E
z:
	m.StepsLeft = b - 1
	z = Fn10225(m, y)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 33816576
	r = z
	goto A
}
func Fn11132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, f, p, q, K, L, r, N, s, O, P, Q, d, R, S int32
	var c, i, t, T, U, V, u, W, X, Y, Z, aa, ab, v, ac, g int32
	var w, x, y, j, ad, ae, af, k, z, ag, ah, ai, aj, ak, l, al int32
	var am, n, A, an, B, e, ao, C, D, ap, aq, ar, as, E, at, F int32
	var au, av, aw, G, ax, ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH int32
	var I, aI, aJ, aK, aL, o int32
	var aM int64
	J = m.G0
	h = J - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto i
	}
	r = q
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if N&2 != 0 {
		goto k
	}
	d = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch R - 7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	}
p:
	H = 0
	m.StepsLeft = b - 1
	Fn12108(m, H, 8513497, H)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aL
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
i:
	m.StepsLeft = b - 1
	Fn10270(m, p, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 75657784
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	s = 0
	m.StepsLeft = b - 1
	Fn12108(m, s, 8540337, s)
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
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = 1
	goto d
m:
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = aM
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aH != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	Fn11399(m, f, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
n:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if t == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[129]))
	if T == i {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	e = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, i, d, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C != 0 {
		goto w
	}
	D = e
x:
	if D == 0 {
		goto y
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = E
	at = *(*int32)(unsafe.Add(a, uint32(e)+64))
	F = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if F == E {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11377(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto l
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if V == 0 {
		goto A
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if aa == 0 {
		goto B
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)+92))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + am
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
g:
	o = l1 + 28
	goto d
A:
	u = 0
	m.StepsLeft = b - 1
	Fn12108(m, u, 8679784, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ab == 0 {
		k = c
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if v == 0 {
		goto C
	}
	j = v
D:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ad != 0 {
		k = j
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn11401(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = ae
h:
	if k != f {
		goto u
	}
	z = 0
	m.StepsLeft = b - 1
	Fn12108(m, z, 8580291, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if w != 0 {
		g = w
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if x != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	j = g
	goto D
F:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = y
	goto G
w:
	D = B
	goto x
y:
	if C == 0 {
		goto H
	}
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8539775, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
z:
	m.StepsLeft = b - 1
	Fn11805(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	goto t
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
	goto r
}
func Fn11162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, d, Y, Z, aa, ab, ac, v, ad, ae, w, x, af, ag int32
	var ah, f, ai, y, aj, z, A, ak, al, i, o, B, am, C, p, D int32
	var j, k, an, E, ao, ap, F, q, G, r, s, c, aq, H, I, ar int32
	var as, at, J, K, L, N, O, au, av, aw, ax, P, ay, az, aA, aB int32
	var t, Q, R, aC, aD, aE, aF, aG, aH, aI, aJ, u, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, S, h, l, aY, aZ, n int32
	var T, U, V, a0, a1, a2, a3, a4, a5, a6, a7, g int32
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn10217(m, 0, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == ad {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ai&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if y == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[123]))
	z = *(*int32)(unsafe.Add(a, uint32(aj+y)))
	if z != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ak = Fn9650(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = ak
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(B|am)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == f {
		r = p
		goto h
	}
	j = p
	k = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(an != B) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != ao {
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn26270(m, k+16, f+16, E)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		r = j
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != f {
		j = q
		k = G
		goto p
	}
	r = q
h:
	s = r
q:
	if s == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&1 != 0 {
		goto s
	}
	if I&4 != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	at = Fn11782(m, as, H)
	a = m.M
	b = m.StepsLeft
	J = at
u:
	K = J
v:
	if K == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P&2 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = t & 2048
	R = 0
	if base.B2i32(Q == R)|t&16 == R {
		goto y
	}
	u = P
z:
	if u&268435456 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(aK == 0)|u&4096 != 0 {
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aL != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn9653(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aP
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aa
	goto b
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8855786, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a6)+8)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a7
	goto b
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a3
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aZ
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if T&65280 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&15 != 8 {
		goto B
	}
	V = 0
C:
	if V == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn12037(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
l:
	ae = *(*int32)(unsafe.Add(a, uint32(v+4)))
	h = ae
	goto d
m:
	m.StepsLeft = b - 1
	Fn10235(m, x)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto b
e:
	i = d + 132
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		i = A
		goto f
	}
	goto o
g:
	s = 0
	goto q
s:
	J = 1
	goto u
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = base.B2i32(ar == H)
	goto v
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L&4 != 0 {
		goto E
	}
	N = 8779470
F:
	if L&1 != 0 {
		goto G
	}
	O = N
H:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8855652, e+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax
	goto b
E:
	N = 8686966
	goto F
G:
	O = 8820904
	goto H
x:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8399353, e+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aB
	goto b
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 2 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn10250(m, c, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 2 {
		goto K
	}
L:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	if aI != 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = aJ
	goto z
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t | 16
	goto J
K:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH & -17
	goto L
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ != 11 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aS = Fn9652(m, c, f, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = 0
		aV = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aV
		goto b
	}
M:
	if Q != 0 {
		h = c
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = aW + aX
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	h = c
	goto d
B:
	V = U & 128
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
	goto j
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, j, z, W, X, Y, Z, aa, k, A, c, l, f, n, o, B int32
	var ab, p, q, ac, C, ad, D, E, r, s, e, ae, af, F, t, ag int32
	var ah, G, H, ai, aj, u, I, ak, J, g, v, al, w, d, K, am int32
	var L, an, ao, N, ap, O, aq, ar, as, at, P, au, Q, av, aw, ax int32
	var ay, az, R, S, T, aA, h, x, i, aB, U, aC, aD, aE, aF, V int32
	var aG int32
	var aH, aI, aJ, aK int64
	y = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 1 < uint32(j) {
		goto b
	}
	z = 0
	if base.B2i32(l3 == z)|base.B2i32(j == z) != 0 {
		goto c
	}
	if l1 != 1516 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W&4 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4294967296
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Y&4 != 0 {
		goto f
	}
	k = j
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != A {
		goto h
	}
	r = k
	s = 12
	e = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(e) {
		F = r
		t = e
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+s))) = e
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = af
	s = s + 24
	e = e + 1
	goto i
f:
	m.StepsLeft = b - 1
	Fn11451(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = aa
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ag&4 == 0 {
		goto j
	}
	u = F
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao&4 != 0 {
		goto m
	}
	N = 5345
n:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, N)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq&4 == O {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11451(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	F = c
	t = c
	goto e
h:
	c = 0
	l = 8
	f = y
	n = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(f) {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = o + l
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab != 0 {
		goto r
	}
	D = c
	E = n
s:
	c = D
	l = l + 24
	f = f + 1
	n = E
	goto q
r:
	if c != f {
		goto t
	}
	C = o
u:
	*(*int32)(unsafe.Add(a, uint32(C+c*24)+12)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = c + 1
	E = ad
	goto s
t:
	p = o + c*24
	q = B - 8
	aH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aJ
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ac
	goto u
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = ah << 2
	H = 0 - G
	if H != 0 {
		goto v
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = aj
	goto k
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ai+G, int32(255), H)
	goto w
o:
	m.StepsLeft = b - 1
	Fn11448(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if as&4 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = at<<4 | 8
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if av&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ay = Fn9571(m, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = ay
z:
	S = au<<2 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	T = R + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA | 20
	h = Q
	x = 0
	i = T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x) < uint32(aB) {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aD&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn9523(m, S)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(aF-8))) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aG-4))) = V
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, 7874)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	v = 20
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == t {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = al + v
	*(*int32)(unsafe.Add(a, uint32(w-4))) = g
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d != 0 {
		goto F
	}
G:
	g = g + 1
	v = v + 24
	goto E
F:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	L = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	if K&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto G
H:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
m:
	N = 7875
	goto n
y:
	m.StepsLeft = b - 1
	aw = Fn9521(m, P)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = aw
	goto z
B:
	aK = *(*int64)(unsafe.Add(a, uint32(h)))
	U = 8
	aC = *(*int32)(unsafe.Add(a, uint32(h+U)))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = aC
	*(*int64)(unsafe.Add(a, uint32(i))) = aK
	h = h + 24
	x = x + 1
	i = i + 16
	goto A
C:
	m.StepsLeft = b - 1
	Fn26296(m, S)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn11796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, S, e, g, T, U, k, r, s, h, V, W, X, Y, Z, aa int32
	var ab, ac, ad, t, u, ae, af, ag, ah, v, ai, c, d, w, aj, ak int32
	var al, am, an, ao, x, y, ap, aq, z, ar, l, n, A, as, at, B int32
	var C, D, E, F, au, G, av, aw, H, ax, ay, az, aA, I, aB, aC int32
	var o, aD, aE, aF, J, aG, aH, p, K, aI, aJ, L, aK, aL, aM, aN int32
	var N, i, O, aO, aP, P, aQ, aR, aS, aT, Q, R, aU, q, aV, aW int32
	var f int32
	_ = U
	j = 0
	S = m.G0
	e = S - 32
	m.G0 = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != T {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		f = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741823 < uint32(am) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741823 < uint32(an) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if ao == 0 {
		f = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&32 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | 32
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + z
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + z
	l = 0
	n = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if as <= n {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+184))
	B = *(*int32)(unsafe.Add(a, uint32(at+l)))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = d + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	F = c + C
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if au != 0 {
		goto s
	}
	if E != 0 {
		goto h
	}
g:
	l = l + 4
	n = n + 1
	goto q
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
o:
	U = base.B2i32(g == 8)
	if g == 8 {
		goto t
	}
	k = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 8 {
		goto v
	}
	s = l0
w:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, r, e+16, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto x
	}
y:
	if g == 8 {
		goto z
	}
	m.StepsLeft = b - 1
	ag = Fn11897(m, l0, e+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = ag
A:
	m.StepsLeft = b - 1
	Fn12033(m, e+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = v
	goto b
t:
	k = l0
	goto u
v:
	s = l1
	goto w
a:
	m.StepsLeft = b
	return 0
x:
	if h&254 == 4 {
		goto B
	}
	if g == 8 {
		goto C
	}
	t = -1
D:
	f = t
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	goto y
E:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4607182418800017408
	u = 5
	goto i
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	m.StepsLeft = b - 1
	Fn12102(m, 8, 8526140, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h != 4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	u = 4
	goto i
C:
	t = 1
	goto D
z:
	m.StepsLeft = b - 1
	ae = Fn11897(m, e+16, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = ae
	goto A
f:
	f = 1
	goto b
j:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&-1008 != 0 {
		f = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = q
	goto b
k:
	m.StepsLeft = b - 1
	Fn11805(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = R
	goto b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aO & -33
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11377(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		q = i
		goto j
	}
	R = i
	goto k
h:
	i = 1
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + H
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + H
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ay) {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I != 0 {
		o = I
		goto l
	}
	m.StepsLeft = b - 1
	aB = Fn11745(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = aB
l:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(aD) {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J != 0 {
		p = J
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn11745(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	p = aG
m:
	m.StepsLeft = b - 1
	K = Fn11902(m, o, p)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11377(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		R = K
		goto k
	}
	q = K
	goto j
p:
	y = 0
	m.StepsLeft = b - 1
	Fn12108(m, y, 8930461, y)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
r:
	i = 0
	goto d
J:
	m.StepsLeft = b - 1
	G = Fn11897(m, F, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto d
	}
	goto g
s:
	if E != 0 {
		goto J
	}
	goto h
G:
	m.StepsLeft = b - 1
	az = Fn11706(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = az
	goto l
H:
	m.StepsLeft = b - 1
	aE = Fn11706(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = aE
	goto m
I:
	m.StepsLeft = b - 1
	Fn11805(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
F:
	m.StepsLeft = b - 1
	Fn11805(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12352(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, h, d, ai, s, k, E, l, t, i, aj, u, v, F, G, f int32
	var H, n, ak, al, c, j, I, w, J, am, an, K, ao, L, N, O int32
	var P, x, Q, y, ap, R, aq, S, T, U, V, W, ar, as, z, at int32
	var X, au, Y, Z, aa, ab, ac, av, aw, ax, e, ay, ad, o, A, az int32
	var B, ae, af, p, aA, g, aB, ag, aC, q, C, aD, ah, aE, D, aF int32
	var aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	_ = aj
	r = 0
	if base.B2i32(l0 == r)|base.B2i32(l1 == r) == r {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	f = 0
h:
	if uint32(h) <= uint32(f) {
		c = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if H == 0 {
		c = f
		goto a
	}
	n = H + f*20
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak != d {
		c = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = al
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aI
	m.StepsLeft = b
	return
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(j) < uint32(h+1) {
		goto i
	}
	e = h
j:
	if uint32(e) <= uint32(c) {
		goto c
	}
	if (e-c)&1 != 0 {
		goto k
	}
	B = e
l:
	if c+1 == e {
		goto c
	}
	ae = 20
	af = B
	p = B*ae - ae
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = aA + p
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g+36))) = aB
	aL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g+28))) = aL
	ag = 20
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g+ag))) = aM
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = aC + p
	C = q - ag
	aN = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aD
	aO = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	ah = af - 2
	if uint32(c) < uint32(ah) {
		af = ah
		p = p - 40
		goto m
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	D = aE + c*20
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aF
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(D))) = aQ
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aG + 1
	goto e
f:
	c = -1
	goto a
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = h
	k = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	l = int32(uint32(s-k)>>(uint(E)%32)) + k
	t = l - E
	i = *(*int32)(unsafe.Add(a, uint32(ai+t*20)))
	aj = base.B2i32(uint32(i) < uint32(d))
	if i == d {
		goto o
	}
	if uint32(i) < uint32(d) {
		goto p
	}
	u = k
q:
	if uint32(d) < uint32(i) {
		goto r
	}
	v = s
s:
	if uint32(u) <= uint32(v) {
		s = v
		k = u
		goto n
	}
o:
	if uint32(i) < uint32(d) {
		goto t
	}
	F = t
u:
	if l != 0 {
		goto v
	}
	G = 0
w:
	f = G
	goto h
p:
	u = l + 1
	goto q
r:
	v = t
	goto s
t:
	F = l
	goto u
v:
	G = F
	goto w
i:
	if j <= 0 {
		goto x
	}
	if 107374182 < uint32(j) {
		goto y
	}
	I = 1
	w = int32(uint32(j+I)>>(uint(I)%32)) + j
z:
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	an = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	K = m.T0[an].(func(*base.Module, int32, int32) int32)(m, am, w*20)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if K != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	L = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if O == N {
		goto B
	}
	aa = J
	ab = O
	ac = 500
C:
	av = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	m.StepsLeft = b - 1
	Fn12196(m, ab, aa, av, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = K
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = ax
	goto j
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if at == -554844497 {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(z)+88))
	Y = au
	Z = 0
F:
	aa = Y
	ab = Z
	ac = 4
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	P = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = P
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if Q != 0 {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if ap == -554844497 {
		goto H
	}
I:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+88))
	S = aq
	T = 0
J:
	U = S
	V = T
	W = 4
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	m.StepsLeft = b - 1
	Fn12196(m, V, U, ar, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	m.StepsLeft = b
	return
x:
	w = 4
	goto z
b:
	m.StepsLeft = b
	return
G:
	U = x
	V = Q
	W = 500
	goto K
H:
	R = *(*int32)(unsafe.Add(a, uint32(y)+124))
	if R != 0 {
		S = x
		T = R
		goto J
	}
	goto I
D:
	X = *(*int32)(unsafe.Add(a, uint32(z)+124))
	if X != 0 {
		Y = J
		Z = X
		goto F
	}
	goto E
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = 20
	o = ay + e*ad
	A = o - ad
	az = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = az
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aK
	B = e - 1
	goto l
}
func Fn13177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, Y, Z, d, aa, u, ab, ac, v, w, q, x, l, ad, f int32
	var ae, y, af, z, ag, ah, A, ai, aj, ak, al, am, g, B, an, C int32
	var ao, ap, aq, ar, D, as, at, E, au, F, av, G, n, H, I, r int32
	var o, J, aw, h, ax, K, ay, L, az, aA, N, aB, aC, aD, aE, aF int32
	var i, O, e, P, Q, R, s, S, p, aG, j, aH, T, aI, U, aJ int32
	var aK, V, aL, aM, aN, aO, aP, k, W, aQ, X, aR, aS, aT, aU, aV int32
	var aW int32
	t = 0
	if l1 == t {
		goto f
	}
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn13174(m, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Z - 1 {
	case 0, 8:
		goto l
	case 1, 2:
		goto b
	case 3:
		goto m
	default:
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto o
	}
p:
	aV = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto f
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if c != 0 {
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < H {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	m.StepsLeft = b
	return
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if au <= E {
		goto n
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == F {
		goto f
	}
	n = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 40 < aa {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(ab <= u) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		ac = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ac
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		n = d
		goto g
	}
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != 0 {
		goto v
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < w {
		goto x
	}
	C = v
y:
	ao = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto w
x:
	q = 0
	x = t
	l = w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ad+q)))
	if f == 0 {
		g = l
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != 18 {
		g = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == 0 {
		g = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if af == 18 {
		g = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z != 0 {
		goto A
	}
B:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != 0 {
		goto C
	}
D:
	ak = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	g = am
c:
	B = x + 1
	if B < g {
		q = q + 4
		x = B
		l = g
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = an
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto D
s:
	as = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
q:
	I = 0
	r = I
	o = H
	J = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aw+r)))
	if h == 0 {
		i = o
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax != 18 {
		i = o
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		i = o
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ay == 18 {
		i = o
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L != 0 {
		goto F
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N != 0 {
		goto H
	}
I:
	aD = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	i = aF
d:
	O = J + 1
	if O < i {
		r = r + 4
		o = i
		J = O
		goto E
	}
	goto r
F:
	az = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
H:
	aB = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto I
o:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P != 0 {
		goto J
	}
K:
	aT = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
J:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Q {
		goto L
	}
	X = P
M:
	aR = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto K
L:
	R = 0
	s = R
	S = R
	p = Q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aG+s)))
	if j == 0 {
		k = p
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aH != 18 {
		k = p
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == 0 {
		k = p
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aI == 18 {
		k = p
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U != 0 {
		goto O
	}
P:
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != 0 {
		goto Q
	}
h:
	aN = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	k = aP
e:
	W = S + 1
	if W < k {
		s = s + 4
		S = W
		p = k
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = aQ
	goto M
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto P
Q:
	aL = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13392(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var l, c, af, n, d, o, p, ag, ah, q, r, ai, s, aj, t, ak int32
	var u, al, v, am, w, an, x, y, z, A, h, B, ao, ap, C, D int32
	var e, E, F, aq, ar, G, as, H, at, I, au, J, av, K, aw, L int32
	var ax, N, O, P, Q, i, R, ay, az, S, T, f, aA, U, aB, V int32
	var aC, W, aD, X, Y, j, aE, aF, Z, g, aG, aa, aH, ab, aI, ac int32
	var aJ, ad, ae, k, aK, aL int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch af - 8 {
	case 0:
		goto b
	default:
	case 8:
		goto c
	}
a:
	m.StepsLeft = b
	return
c:
	switch l - 2 {
	case 0:
		goto d
	default:
		goto a
	case 4:
		goto e
	}
b:
	switch l - 2 {
	case 0:
	default:
		goto a
	case 4:
		goto f
	}
	if c == 0 {
		goto a
	}
	D = c & 3
	if 4 <= uint32(c) {
		goto g
	}
	P = l1
h:
	Q = D
	i = P
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = i + 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ay)
	S = Q - 1
	if S != 0 {
		Q = S
		i = i + 3
		goto i
	}
	goto a
f:
	if c == 0 {
		goto a
	}
	n = c & 3
	if 4 <= uint32(c) {
		goto j
	}
	z = l1
k:
	A = n
	h = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = h + 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ao)
	C = A - 1
	if C != 0 {
		A = C
		h = h + 4
		goto l
	}
	goto a
j:
	d = l1
	o = c & -4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = d + 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	q = 4
	r = d + q
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = d + 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ai)
	t = d + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = d + 10
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ak)
	v = d + 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = d + 14
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	x = d + 16
	y = o - q
	if y != 0 {
		d = x
		o = y
		goto m
	}
	if n == 0 {
		goto a
	}
	z = x
	goto k
g:
	e = l1
	E = c & -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = e + 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aq)
	G = e + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = e + 5
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(as)
	I = e + 6
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = e + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(au)
	K = e + 9
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = e + 11
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aw)
	N = e + 12
	O = E - 4
	if O != 0 {
		e = N
		E = O
		goto n
	}
	if D == 0 {
		goto a
	}
	P = N
	goto h
d:
	if c == 0 {
		goto a
	}
	if c != 1 {
		goto o
	}
	k = l1
p:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aK)
	goto a
e:
	if c == 0 {
		goto a
	}
	if c != 1 {
		goto q
	}
	j = l1
r:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aE)
	m.StepsLeft = b
	return
q:
	T = c & -2
	f = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	U = f + 4
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aA)
	V = f + 8
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	W = f + 12
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aD)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aC)
	X = f + 16
	Y = T - 2
	if Y != 0 {
		T = Y
		f = X
		goto s
	}
	if c&1 == 0 {
		goto a
	}
	j = X
	goto r
o:
	Z = c & -2
	g = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aa = g + 4
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aH)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(aG)
	ab = g + 6
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ac = g + 10
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(aI)
	ad = g + 12
	ae = Z - 2
	if ae != 0 {
		Z = ae
		g = ad
		goto t
	}
	if c&1 == 0 {
		goto a
	}
	k = ad
	goto p
}
func Fn13619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, af, c, E, F, G, H, d, e, h, f, n, I, ag, o, ah int32
	var i, ai, J, K, L, aj, N, ak, y, O, al, am, P, an, ao, ap int32
	var aq, Q, ar, R, v, as, S, at, T, au, U, av, aw, ax, V, ay int32
	var az, aA, W, aB, w, z, x, p, A, B, X, aC, aD, aE, g, j int32
	var k, l, Y, Z, aa, ab, ac, ad, C, q, r, s, t, u, ae int32
	D = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != 0 {
		goto j
	}
	aa = E
	ab = F
	ac = D
	ad = G
k:
	q = aa
	r = ab
	s = 0
	t = ac
	u = ad
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	ae = t
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return ae
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	q = C
	r = e
	s = h
	t = -1
	u = n
	goto c
g:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = E
	e = F
	h = H
	f = D
	n = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+28, n, h)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o < 0 {
		goto n
	}
	if d == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Q = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, ap, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if Q != -1 {
		w = Q
		z = f
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R&-128 == 917504 {
		g = o
		j = d
		k = e
		l = f
		goto b
	}
	v = f + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if as != 0 {
		goto p
	}
q:
	T = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if au&1 != 0 {
		x = d
		p = T
		A = e
		B = v
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if U != 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	W = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, 65533, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if W != -1 {
		w = W
		z = v
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 25
	C = d
	goto d
s:
	aa = j
	ab = k
	ac = l
	ad = Y
	goto k
b:
	if uint32(h) < uint32(g) {
		goto g
	}
	Y = g + n
	Z = h - g
	if Z != 0 {
		d = j
		e = k
		h = Z
		f = l
		n = Y
		goto m
	}
	goto s
a:
	m.StepsLeft = b
	return 0
n:
	if o&1 != 0 {
		goto t
	}
	if o == -2 {
		goto u
	}
	g = int32(uint32(-2-o) >> 1)
	j = d
	k = e
	l = f
	goto b
t:
	i = int32(uint32(o^-1) >> 1)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if ai&2 != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if L != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 25
	q = d
	r = e
	s = h - i
	t = -1
	u = i + n
	goto c
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 18 < uint32(J) {
		goto h
	}
	K = int32(1) << (uint(J) % 32)
	if K&100124 == 0 {
		goto x
	}
	g = i + 2
	j = d
	k = e
	l = f
	goto b
h:
	g = i + 1
	j = d
	k = e
	l = f
	goto b
x:
	if K&407776 == 0 {
		goto h
	}
	g = i + 4
	j = d
	k = e
	l = f
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = aj - 2
	if uint32(N) <= 16 {
		goto y
	}
	y = 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	O = i + n
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32))(m, O, y, 8333, c+12, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = P
	q = d
	r = e
	s = h - i
	t = -1
	u = O
	goto c
y:
	ak = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[134])))
	y = ak
	goto z
A:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = y + i
	j = an
	k = ao
	l = f + 1
	goto b
u:
	*(*int32)(unsafe.Add(a, _consts[133])) = 28
	q = d
	r = e
	s = h
	t = -1
	u = n
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
	C = 0
	goto d
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if X != 0 {
		goto B
	}
i:
	if uint32(x) < uint32(p) {
		goto g
	}
	g = o
	j = x - p
	k = p + A
	l = B
	goto b
e:
	if 0 <= w {
		x = d
		p = w
		A = e
		B = z
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
	C = d
	goto d
p:
	m.StepsLeft = b - 1
	S = Fn13626(m, l0, R, e, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if S != -1 {
		w = S
		z = v
		goto e
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32, int32, int32))(m, av, 8332, c+12, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if V != 0 {
		*(*int32)(unsafe.Add(a, _consts[133])) = V
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
		ae = -1
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ay
	p = T
	A = az
	B = v
	goto f
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn14237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, c, o, p, x, V, y, z, W, j, X, A, Y, q, r int32
	var k, Z, aa, B, ab, C, l, D, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, E, F, aq, ar, as, s, at, au, G, t int32
	var n, u, v, H, av, aw, ax, I, J, K, f, ay, L, N, O, g int32
	var P, Q, e int32
	var az, d, aA, aB, w, h, aC, aD, aE, aF, aG, R, S, aH, T int64
	_, _, _, _ = ag, ai, ar, at
	i = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(o <= i)|base.B2i32(l3+base.I64_extend_i32_s(l2) <= base.I64_extend_i32_u(o)) == i {
		goto e
	}
	if 0 < l3 {
		goto f
	}
	if l3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto c
	}
	if l2 != 0 {
		goto g
	}
h:
	e = i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
e:
	az = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	X = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	A = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, y, l0, x&17334143, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A != 0 {
		E = A
		goto d
	}
	if j != 0 {
		goto i
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = ao
	goto b
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	s = l0 + 24
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	e = E
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	q = z
	r = j
	h = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w < h+base.I64_extend_i32_s(q) {
		goto n
	}
	k = q
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	B = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, r+4, k, h)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		E = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C != 0 {
		q = k
		r = C
		h = h + base.I64_extend_i32_s(k)
		goto m
	}
	l = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, _consts[135]))
	if ac != 0 {
		goto q
	}
r:
	ak = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D != 0 {
		l = D
		goto p
	}
	goto j
n:
	k = base.I32_wrap_i64(w - h)
	goto o
q:
	ad = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 75669648
	ah = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ah - ae
	ai = 75669684
	aj = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aj - 1
	goto r
k:
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto l
c:
	if l2 <= 0 {
		e = i
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = l1
	n = l2
	R = aG
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = base.I64_rem_s(R, base.I64_extend_i32_s(v))
	if base.B2i32(S == 0) == 0 {
		goto t
	}
	H = 0
	av = *(*int32)(unsafe.Add(a, _consts[140]))
	if av == H {
		goto u
	}
	I = H
v:
	J = 3082
	K = v + 4
	if I|base.B2i32(K <= 0) != 0 {
		e = J
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn13928(m, base.I64_extend_i32_u(K))
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if f == 0 {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if u != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	L = f
y:
	N = base.I32_wrap_i64(S)
	O = v - N
	if n < O {
		goto z
	}
	g = O
A:
	if g != 0 {
		goto B
	}
C:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	T = aH + base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	P = 0
	Q = n - g
	if P < Q {
		t = t + g
		n = Q
		R = T
		goto s
	}
	e = P
	goto b
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l3 == aF {
		goto c
	}
	m.StepsLeft = b - 1
	at = Fn14238(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
g:
	base.MemoryCopy(m, G+4, l1, l2)
	goto h
t:
	L = u
	goto y
u:
	m.StepsLeft = b - 1
	aw = Fn13927(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = base.B2i32(aw != 0)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	goto x
z:
	g = n
	goto A
B:
	base.MemoryCopy(m, L+N+4, t, g)
	goto C
}
func Fn14363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Q, j, x, y, R, k, z, g, A, l, B, C, n, o, p int32
	var h, D, q, r, E, S, c, T, U, s, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, F, G, H, I, ah, ai, J, aj, ak, al int32
	var i, am, an, ao, ap, aq, t, ar, as, at, u, au, av, K, aw, d int32
	var v int32
	var ax, e, ay, L, N, O, P, f, az int64
	_, _, _, _ = aa, ac, ag, as
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	if l1 == w {
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn26283(m, l1)
	a = m.M
	b = m.StepsLeft
	j = Q & 1073741823
	if uint32(j) < 2 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(x != 92)&base.B2i32(x != 47) != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	if y <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[142]))
	k = R
	z = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+52))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(l == 0)|base.B2i32(l != B) != 0 {
		q = l
		r = B
		goto e
	}
	C = 1
	n = A + C
	o = l1 + C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if h == 0 {
		q = h
		r = p
		goto e
	}
	D = 1
	if h == p {
		n = n + D
		o = o + D
		goto k
	}
	q = h
	r = p
e:
	if q-r != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = S + 1
	v = g
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v
	if l4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 24998152
	m.StepsLeft = b
	return 0
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 3
	az = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	v = d
	goto f
g:
	m.StepsLeft = b
	return 7
b:
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	if ah != 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	K = m.T0[av].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K != 0 {
		d = K
		goto c
	}
h:
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn13928(m, base.I64_extend_i32_u(j+59))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[142]))
	ax = int64(*(*int32)(unsafe.Add(a, _consts[141])))
	m.StepsLeft = b - 1
	s = Fn13930(m, U, ax<<2+4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s == 0 {
		goto p
	}
	ag = 75669920
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(s+F<<2))) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, _consts[142])) = s
	G = 1
	*(*int32)(unsafe.Add(a, _consts[141])) = F + G
	H = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	ay = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	I = j + G
	if I != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	v = c
	goto f
l:
	E = z - 1
	if E != 0 {
		k = k + 4
		z = E
		goto j
	}
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	if W != 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return 7
s:
	X = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 75669648
	ab = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ab - Y
	ac = 75669684
	ad = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ad - 1
	goto t
q:
	base.MemoryCopy(m, H, l1, I)
	goto r
o:
	ai = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	J = m.T0[ai].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[146]))
	if uint32(ak) <= 55 {
		goto u
	}
v:
	L = *(*int64)(unsafe.Add(a, _consts[147]))
	if L <= 0 {
		goto i
	}
	N = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	O = base.I64_extend_i32_s(J)
	if L-O <= N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = 0
i:
	al = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	i = m.T0[al].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[138]))
	t = ao + aq
	*(*int32)(unsafe.Add(a, _consts[138])) = t
	ar = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(ar) < uint32(t) {
		goto x
	}
y:
	as = 75669684
	at = *(*int32)(unsafe.Add(a, _consts[139]))
	u = at + 1
	*(*int32)(unsafe.Add(a, _consts[139])) = u
	au = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(u) <= uint32(au) {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = u
	d = i
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[146])) = 56
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[148])) = 1
	P = *(*int64)(unsafe.Add(a, _consts[151]))
	if base.B2i32(P == 0)|base.B2i32(N < P-O) != 0 {
		goto i
	}
	goto h
x:
	*(*int32)(unsafe.Add(a, _consts[149])) = t
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 | 128
	goto n
}
func Fn14454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, r, E, n, s, F, o, G, H, t, I, p, u, v, w, J int64
	var K, L, N int64
	var O, P, Q, R, f, d, x, e, j, S, T, U, V, W, X, Y int32
	var Z, y, k, l, aa, ab, z, c, i, ac, ad, ae, af, ag, q, h int32
	var g, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, A, aE, aF, aG, aH, B, aI, aJ int32
	var aK, aL, C int32
	if l1 == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(D) <= uint64(r+base.I64_extend_i32_u(l2)+2) {
		goto f
	}
	n = r
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = 34
	*(*uint8)(unsafe.Add(a, uint32(Q+base.I32_wrap_i64(n)))) = uint8(R)
	f = l1
	d = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	if 4 <= uint32(d) {
		goto i
	}
	k = x
j:
	if uint32(d) <= uint32(k) {
		c = k
		goto a
	}
	l = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+l))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[152]))))
	if ab != 0 {
		goto l
	}
	c = l
a:
	if uint32(c) < uint32(d) {
		goto m
	}
	i = c
n:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto o
	}
	o = s
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = 34
	*(*uint8)(unsafe.Add(a, uint32(ad+base.I32_wrap_i64(o)))) = uint8(ae)
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	O = Fn14446(m, l0, l2+2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = E
	goto g
c:
	m.StepsLeft = b
	return
m:
	if c != 0 {
		goto q
	}
	q = f
	h = d
r:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch g - 34 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto t
	default:
	}
	if g != 92 {
		goto e
	}
s:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(H) < uint64(t+base.I64_extend_i32_u(h)+3) {
		goto u
	}
	p = t
v:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p + u
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 92
	*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_wrap_i64(p)))) = uint8(ak)
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v + u
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(al+base.I32_wrap_i64(v)))) = uint8(g)
d:
	C = 1
	f = q + C
	d = h - C
	goto h
w:
	c = e + 3
	goto a
x:
	c = e + 1
	goto a
y:
	c = e + 2
	goto a
i:
	e = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[152]))))
	if T == 0 {
		c = e
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[152]))))
	if V == 0 {
		goto x
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[152]))))
	if X == 0 {
		goto y
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[152]))))
	if Z == 0 {
		goto w
	}
	y = e + 4
	if uint32(e+7) < uint32(d) {
		e = y
		goto z
	}
	k = y
	goto j
l:
	z = l + 1
	if z != d {
		l = z
		goto k
	}
	i = d
	goto n
o:
	if i != 0 {
		goto A
	}
B:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = F + base.I64_extend_i32_u(i)
	goto p
A:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ac+base.I32_wrap_i64(s), f, i)
	goto B
q:
	if c != 0 {
		goto C
	}
D:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G + base.I64_extend_i32_u(c)
	q = f + c
	h = d - c
	goto r
C:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, af+ag, f, c)
	goto D
e:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(J) < uint64(K+base.I64_extend_i32_u(h)+7) {
		goto E
	}
F:
	if int32(1)<<(uint(g)%32)&-14081 == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 92
	*(*uint8)(unsafe.Add(a, uint32(aw+ax))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = 117
	*(*uint8)(unsafe.Add(a, uint32(az+aA+1))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 48
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+2))) = uint8(A)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+3))) = uint8(A)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(B)%32)))+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(aG+aH+B))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+5))) = uint8(aL)
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N + 6
	goto d
t:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = 39
	*(*uint8)(unsafe.Add(a, uint32(am+base.I32_wrap_i64(w)))) = uint8(an)
	goto d
u:
	m.StepsLeft = b - 1
	ah = Fn14446(m, l0, h+3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	p = I
	goto v
E:
	m.StepsLeft = b - 1
	ao = Fn14446(m, l0, h+7)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if ao != 0 {
		goto b
	}
	goto F
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = 92
	*(*uint8)(unsafe.Add(a, uint32(aq+ar))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(at+au+1))) = uint8(av)
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L + 2
	goto d
}
func Fn14563(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, af, f, e, y, ag, o, z, A, ah, c, i, p, B, q, C int32
	var D, E, F, r, G, ai, aj, H, I, J, K, L, N, O, j, ak int32
	var al, s, t, u, P, am, an, Q, R, v, S, ao, ap, aq, T, ar int32
	var U, as, at, au, av, V, aw, W, ax, X, ay, az, Y, aA, aB, aC int32
	var Z, aD, d, aa, aE, aF, aG, aH, aI, aJ, aK, aL, ab, g, aM, w int32
	var aN, aO, ac, aP, h, aQ, k, aR, ad, aS, aT, aU, l, x, aV, aW int32
	var aX, aY, ae, aZ int32
	_, _ = ap, aN
	n = 0
	af = m.G0
	f = af - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == n {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = ag + 12
	z = -1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + 1
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != ah {
		o = o + 16
		z = A
		goto g
	}
	c = A
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 0 {
		goto i
	}
	r = n
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if G != 0 {
		goto k
	}
	I = i + 12
	J = i + 16
l:
	K = 75670044
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == 0 {
		v = K
		goto d
	}
	N = J
	O = L
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if r != ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = p
	t = al
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if u == P {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[155]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[155]))))
	if am != an {
		goto e
	}
p:
	Q = 1
	s = s + Q
	t = t + Q
	goto n
f:
	c = -32768
	goto h
i:
	q = p + 1
	C = B
	D = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = (D + C&223) * -1640531535
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F != 0 {
		q = q + 1
		C = F
		D = E
		goto q
	}
	r = E
	goto j
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = base.I32_rem_u_s(r, ai)
	H = G + aj<<3
	I = H
	J = H + 4
	goto l
d:
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if S == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if ao == 0 {
		goto b
	}
	ap = base.B2i32(c == 1)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(aq+c<<4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if ar == 0 {
		goto r
	}
	W = e
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W)+201)))
	if ax != 0 {
		goto b
	}
	if c == 1 {
		goto t
	}
	X = 8549907
u:
	m.StepsLeft = b - 1
	ay = Fn14528(m, l0, 9, X, 0, T)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto v
	}
	d = Y
w:
	aa = c << 4
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aa+aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	m.StepsLeft = b - 1
	Fn14544(m, l0, 9033337, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+aa)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	ab = aL + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+112))
	w = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if aM <= w {
		goto x
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = w + ac
	aP = *(*int32)(unsafe.Add(a, uint32(g)+104))
	h = aP + w*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = 101
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aR <= k {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = k + 1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+104))
	l = aU + k*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = 158
	x = k
A:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+83)))
	if aW != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if x < 0 {
		goto B
	}
	ae = x
C:
	m.StepsLeft = b - 1
	Fn14111(m, d, aX+ae*20, aQ, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
D:
	v = K
	goto d
e:
	R = O - 1
	if R != 0 {
		N = j
		O = R
		goto m
	}
	goto D
o:
	if u != 0 {
		goto p
	}
	v = j
	goto d
r:
	if c == 1 {
		goto E
	}
	U = 16
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	au = Fn14528(m, l0, U, as, at, T)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)+372))
	if aw == 0 {
		goto b
	}
	W = V
	goto s
E:
	U = 14
	goto F
a:
	m.StepsLeft = b
	return
t:
	X = 8549888
	goto u
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aA == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Z = Fn14108(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	d = Z
	goto w
G:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aC = aB | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aC)
	goto H
x:
	m.StepsLeft = b - 1
	aN = Fn14121(m, g, 101, c, 1, ab)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto y
z:
	ad = 0
	m.StepsLeft = b - 1
	aS = Fn14121(m, d, 158, c, ad, ad)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = aS
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ae = aY - 1
	goto C
}
func Fn15324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, I, J, ay, c, k, l, az, aA, e, f, d, x, y, K, L int32
	var g, h, N, O, z, P, Q, A, R, S, T, U, V, B, aB, W int32
	var X, C, Y, D, Z, aa, ab, ac, ad, n, ae, aC, o, af, ag, E int32
	var F, p, ah, ai, aD, q, aj, ak, aE, r, al, am, an, ao, i, ap int32
	var aF, s, aq, G, H, t, ar, as, aG, u, at, au, aH, v, av, aw int32
	var ax, j int32
	w = 0
	if l1 != 0 {
		goto c
	}
	I = w
d:
	if I == 0 {
		goto e
	}
	ay = m.G0
	c = ay - 16
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if az&4 == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e < f {
		goto h
	}
	d = f
i:
	if d <= 0 {
		n = w
		goto j
	}
	x = l
	y = k
	K = d
	L = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	N = g ^ h
	O = 31
	z = (g - h ^ h | N ^ g) >> (uint(O) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	P = -1
	Q = z ^ P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	A = (h ^ (g ^ (h - g) | N)) >> (uint(O) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	R = A ^ P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	S = 1
	T = R&(z|L&Q) | A&S
	U = 4
	V = K - S
	if V != 0 {
		x = x + U
		y = y + U
		K = V
		L = T
		goto k
	}
	n = T
j:
	if e <= f {
		i = n
		goto b
	}
	ae = e - d
	if ae&1 != 0 {
		goto l
	}
	E = n
	F = d
m:
	if ae == 1 {
		i = E
		goto b
	}
	p = l + F<<2
	ah = e - F
	ai = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD != 0 {
		goto o
	}
	q = -1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aj = -1
	ak = q ^ aj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	aE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aE != 0 {
		goto q
	}
	r = aj
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	al = r ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	am = 1
	an = al&am | r&(ak&am|ai&q)
	ao = ah - 2
	if ao != 0 {
		p = p + 8
		ah = ao
		ai = an
		goto n
	}
	i = an
b:
	if f <= e {
		j = i
		goto a
	}
	ap = f - d
	if ap&1 != 0 {
		goto s
	}
	G = d
	H = i
t:
	if ap == 1 {
		j = H
		goto a
	}
	t = k + G<<2
	ar = f - G
	as = H
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if aG != 0 {
		goto v
	}
	u = -1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	at = -1
	au = u ^ at
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	aH = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aH != 0 {
		goto x
	}
	v = at
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	av = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	aw = av | v&(au|as&u)
	ax = ar - 2
	if ax != 0 {
		t = t + 8
		ar = ax
		as = aw
		goto u
	}
	j = aw
a:
	m.StepsLeft = b
	return j
c:
	I = l0
	goto d
e:
	J = 0
	m.StepsLeft = b
	return base.B2i32(l1 == J) - base.B2i32(l0 == J)
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = B - aB
	if W != 0 {
		j = W
		goto a
	}
	X = B<<2 - 4
	C = X + k
	Y = B + 1
	D = l + X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = Y - 1
	if Z <= 0 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = 4
	if ab == aa {
		C = C - ac
		Y = Z
		D = D - ac
		goto A
	}
	if uint32(aa) < uint32(ab) {
		goto C
	}
	ad = -1
D:
	j = ad
	goto a
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aA&4 == 0 {
		goto z
	}
	goto g
h:
	d = e
	goto i
B:
	m.StepsLeft = b
	return 0
C:
	ad = 1
	goto D
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l+d<<2)))
	if aC != 0 {
		goto E
	}
	o = -1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	af = o ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	ag = 1
	E = af&ag | o&n
	F = d + ag
	goto m
E:
	o = 0
	goto F
o:
	q = 0
	goto p
q:
	r = 0
	goto r
s:
	aF = *(*int32)(unsafe.Add(a, uint32(k+d<<2)))
	if aF != 0 {
		goto G
	}
	s = -1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	aq = s ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	G = d + 1
	H = aq | s&i
	goto t
G:
	s = 0
	goto H
v:
	u = 0
	goto w
x:
	v = 0
	goto y
}
func Fn15376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, fH, fI, fJ, a9, ba, fK, fL, bb, bc, bd, fM, fN, be, bf, bg int32
	var bh, fO, fP, bi, bj, bk, bl, bm, fQ, fR, bn, bo, bp, bq, br, bs int32
	var fS, fT, bt, bu, bv, bw, bx, by, bz, fU, fV, bA, bB, bC, bD, bE int32
	var bF, fW, fX, bG, bH, bI, bJ, bK, fY, fZ, bL, bM, bN, bO, f0, f1 int32
	var bP, bQ, bR, f2, f3, bS, bT, f4, f5, bU, f6, s, bV, bW, ah, x int32
	var t, bX, oF, f7, oG, oH, y, R, ai, bY, bZ, aj, oI, oJ, b0, oK int32
	var oL, b1, oM, oN, b2, f8, oO, oP, f9, ga, gb, gc, ak, z, c, q int32
	var S, u, gd, b3, ge, oQ, gf, gg, b4, gh, oR, gi, gj, gk, gl, gm int32
	var gn, gp, b5, b6, gq, gr, gs, gt, gu, al, am, d, r, an, gv, b7 int32
	var gw, oS, gx, gy, b8, gz, oT, gA, gB, gC, gD, gE, gF, gG, b9, ca int32
	var gH, gI, gJ, gK, gL, ao, ap, gM, A, p, e, gN, gO, gP, cb, cc int32
	var gQ, gR, cd, ce, cf, gS, gT, cg, ch, ci, cj, gU, gV, ck, cl, cm int32
	var cn, co, gW, gX, cp, cq, cr, cs, ct, cu, gY, gZ, cv, cw, cx, cy int32
	var cz, cA, cB, g0, g1, cC, cD, cE, cF, cG, cH, g2, g3, cI, cJ, cK int32
	var cL, cM, g4, g5, cN, cO, cP, cQ, g6, g7, cR, cS, cT, g8, g9, cU int32
	var cV, ha, hb, cW, hc, v, hd, he, hf, hg, cX, cY, hh, hi, cZ, c0 int32
	var c1, hj, hk, c2, c3, c4, c5, hl, hm, c6, c7, c8, c9, da, hn, ho int32
	var db, dc, dd, de, df, dg, hp, hq, dh, di, dj, dk, dl, dm, dn, hr int32
	var hs, do, dp, dq, dr, ds, dt, ht, hu, du, dv, dw, dx, dy, hv, hw int32
	var dz, dA, dB, dC, hx, hy, dD, dE, dF, hz, hA, dG, dH, hB, hC, dI int32
	var hD, o, hE, hF, hG, dJ, dK, hH, hI, dL, dM, dN, hJ, hK, dO, dP int32
	var dQ, dR, hL, hM, dS, dT, dU, dV, dW, hN, hO, dX, dY, dZ, d0, d1 int32
	var d2, hP, hQ, d3, d4, d5, d6, d7, d8, d9, hR, hS, ea, eb, ec, ed int32
	var ee, ef, hT, hU, eg, eh, ei, ej, ek, hV, hW, el, em, en, eo, hX int32
	var hY, ep, eq, er, hZ, h0, es, et, h1, h2, eu, h3, h4, B, C, D int32
	var h5, T, ev, ew, ex, h6, h7, h8, aq, ey, ez, eA, eB, U, h9, ar int32
	var eC, ia, ib, V, as, at, au, av, eD, eE, ic, eF, id, ie, ig, eG int32
	var eH, ih, aw, eI, E, F, G, ii, W, eJ, eK, eL, ij, ik, il, ax int32
	var eM, eN, eO, eP, X, im, ay, eQ, in, io, Y, az, aA, aB, aC, eR int32
	var eS, ip, eT, iq, aD, eU, H, I, J, ir, eV, is, it, iu, iv, iw int32
	var ix, eW, eX, iy, eY, iz, eZ, iA, e0, iB, e1, iC, e2, e3, iD, iE int32
	var iF, aE, aF, aG, aH, Z, aI, iG, iH, iI, e4, iJ, iK, iL, e5, iM int32
	var aJ, aK, aL, e6, iN, iO, iP, iQ, e7, iR, iS, iT, iU, iV, e8, iW int32
	var e9, iX, iY, aM, iZ, K, L, N, i0, aa, fa, fb, fc, i1, i2, i3 int32
	var aN, fd, fe, ff, fg, ab, i4, aO, fh, i5, i6, ac, aP, aQ, aR, aS int32
	var fi, fj, i7, i8, i9, ja, jb, ad, fk, jc, jd, O, P, Q, je, ae int32
	var fl, fm, fn, jf, jg, jh, aT, fo, fp, fq, fr, af, ji, aU, fs, jj int32
	var jk, ag, aV, aW, aX, aY, ft, fu, jl, jm, jn, jo, jp, jq, aZ, oU int32
	var jr int32
	var oV, oW, js, oX, oY, oZ, o0, f, jt, j, ju, o1, o2, o3, o4, o5 int64
	var o6, jv, jw, jx, o7, o8, o9, pa, pb, pc, pd, pe, jy, jz, jA, jB int64
	var pf, pg, ph, pi, pj, pk, pl, pm, pn, po, jC, jD, jE, jF, jG, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, jH, jI, jJ, jK, jL int64
	var jM, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, jN int64
	var jO, jP, jQ, jR, jS, jT, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY int64
	var pZ, p0, p1, p2, p3, p4, jU, jV, jW, jX, jY, jZ, j0, j1, p5, p6 int64
	var p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, j2, j3, j4, j5 int64
	var j6, j7, j8, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, j9 int64
	var ka, kb, kc, kd, ke, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, kf int64
	var kg, kh, ki, kj, qF, qG, qH, qI, qJ, qK, qL, qM, kk, kl, km, kn int64
	var qN, qO, qP, qQ, qR, qS, ko, kp, kq, qT, qU, qV, qW, kr, ks, qX int64
	var qY, kt, qZ, q0, ku, q1, q2, q3, q4, g, kv, k, kw, q5, q6, q7 int64
	var q8, q9, ra, kx, ky, kz, rb, rc, rd, re, rf, rg, rh, ri, kA, kB int64
	var kC, kD, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, kE, kF, kG, kH int64
	var kI, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, kJ, kK, kL int64
	var kM, kN, kO, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int64
	var rS, kP, kQ, kR, kS, kT, kU, kV, rT, rU, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, r6, r7, r8, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, k4, k5 int64
	var k6, k7, k8, k9, la, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx int64
	var sy, lb, lc, ld, le, lf, lg, sz, sA, sB, sC, sD, sE, sF, sG, sH int64
	var sI, lh, li, lj, lk, ll, sJ, sK, sL, sM, sN, sO, sP, sQ, lm, ln int64
	var lo, lp, sR, sS, sT, sU, sV, sW, lq, lr, ls, sX, sY, sZ, s0, lt int64
	var lu, s1, s2, lv, w, s3, s4, lw, s5, s6, s7, s8, h, lx, l, ly int64
	var s9, ta, tb, tc, td, te, lz, lA, lB, tf, tg, th, ti, tj, tk, tl int64
	var tm, lC, lD, lE, lF, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, lG int64
	var lH, lI, lJ, lK, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI int64
	var lL, lM, lN, lO, lP, lQ, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS int64
	var tT, tU, tV, tW, lR, lS, lT, lU, lV, lW, lX, tX, tY, tZ, t0, t1 int64
	var t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, lY, lZ, l7, l8, l9 int64
	var ma, mb, mc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up int64
	var uq, md, me, mf, mg, mh, mi, mj, ur, us, ut, uu, uv, uw, ux, uy int64
	var uz, uA, uB, uC, mk, ml, mm, mn, mo, mp, uD, uE, uF, uG, uH, uI int64
	var uJ, uK, uL, uM, mq, mr, ms, mt, mu, uN, uO, uP, uQ, uR, uS, uT int64
	var uU, mv, mw, mx, my, uV, uW, uX, uY, uZ, u0, mz, mA, mB, u1, u2 int64
	var u3, u4, mC, mD, u5, u6, mE, u7, u8, mF, u9, va, vb, vc, i, mG int64
	var n, mH, vd, ve, vf, vg, vh, vi, mI, mJ, mK, vj, vk, vl, vm, vn int64
	var vo, vp, vq, mL, mM, mN, mO, vr, vs, vt, vu, vv, vw, vx, vy, vz int64
	var vA, mP, mQ, mR, mS, mT, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK int64
	var vL, vM, mU, mV, mW, mX, mY, mZ, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, vX, vY, vZ, v0, m0, m1, m2, m3, m4, m5, m6, v1, v2, v3 int64
	var v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, m7, m8, m9 int64
	var na, nb, nc, nd, ne, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr int64
	var ws, wt, wu, nf, ng, nh, ni, nj, nk, nl, wv, ww, wx, wy, wz, wA int64
	var wB, wC, wD, wE, wF, wG, nm, nn, no, np, nq, nr, wH, wI, wJ, wK int64
	var wL, wM, wN, wO, wP, wQ, ns, nt, nu, nv, nw, wR, wS, wT, wU, wV int64
	var wW, wX, wY, nx, ny, nz, nA, wZ, w0, w1, w2, w3, w4, nB, nC, nD int64
	var w5, w6, w7, w8, nE, nF, w9, xa, nG, nH, nI, xb, xc, nJ, xd, xe int64
	var a0, nK, xf, xg, nL, xh, xi, nM, fv, nN, nO, xj, xk, nP, fw, nQ int64
	var xl, xm, nR, xn, xo, a1, nS, xp, xq, nT, xr, xs, nU, nV, fx, nW int64
	var nX, xt, xu, nY, xv, xw, a2, nZ, xx, xy, n0, xz, xA, n1, fy, n2 int64
	var n3, xB, xC, n4, fz, n5, xD, xE, n6, xF, xG, a3, n7, xH, xI, n8 int64
	var xJ, xK, n9, oa, fA, ob, oc, xL, xM, od, xN, xO, a4, oe, xP, xQ int64
	var of, xR, xS, og, fB, oh, oi, xT, xU, oj, fC, ok, xV, xW, ol, xX int64
	var xY, a5, om, xZ, x0, on, x1, x2, oo, op, fD, oq, or, x3, x4, os int64
	var x5, x6, a6, ot, x7, x8, ou, x9, ya, ov, fE, ow, ox, yb, yc, oy int64
	var fF, oz, yd, ye, oA, yf, yg, a7, oB, yh, yi, oC, yj, yk, oD, oE int64
	var fG int64
	_ = oF
	a8 = l4 | l5
	if a8|base.B2i32(l3 != 8) == 0 {
		goto s
	}
	s = base.I32_div_s(l3, int32(2))
	if l3 <= 15 {
		goto t
	}
	ak = 1
	z = s << 2
	c = l1 + z
	q = l4 + s
	S = 0
	u = S - l4
	if S <= u {
		goto h
	}
	gd = 2
	b3 = q<<(uint(gd)%32) - u<<(uint(gd)%32) + c - 4
	ge = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if oQ == 0 {
		goto v
	}
	am = -1
d:
	d = l2 + z
	r = l5 + s
	an = 0
	if an <= l5 {
		goto i
	}
	gv = 2
	b7 = r<<(uint(gv)%32) - l5<<(uint(gv)%32) + l2 - 4
	gw = l5
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if oS == 0 {
		goto x
	}
	ap = -1
e:
	switch am*3 + ap + 4 {
	case 0:
		goto y
	case 1, 3, 4, 5, 7:
		goto z
	case 2:
		goto A
	case 6:
		goto B
	case 8:
		goto C
	default:
		A = ak
	}
b:
	if base.B2i32(l3&2147483646 != 16)|a8 != 0 {
		goto D
	}
	p = l6 + l3<<2
	e = l6 + 32
	qZ = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	q0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	ku = qZ * q0
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(ku)
	q1 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	q2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	q3 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	q4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	g = 32
	kv = q3*q4 + int64(uint64(ku)>>(uint(g)%64))
	k = 4294967295
	kw = q1*q2 + kv&k
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(kw)
	q5 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	q6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	q7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	q8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gN = base.I32_wrap_i64(int64(uint64(kw) >> (uint(g) % 64)))
	gO = gN + base.I32_wrap_i64(int64(uint64(kv)>>(uint(g)%64)))
	q9 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	kx = base.I64_extend_i32_u(gO) + q9*ra
	ky = q7*q8 + kx&k
	kz = q5*q6 + ky&k
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(kz)
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rd = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	re = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	rg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gP = base.I32_wrap_i64(int64(uint64(kx) >> (uint(g) % 64)))
	cb = gP + base.B2i32(uint32(gO) < uint32(gN))
	cc = cb + base.I32_wrap_i64(int64(uint64(ky)>>(uint(g)%64)))
	gQ = cc + base.I32_wrap_i64(int64(uint64(kz)>>(uint(g)%64)))
	rh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ri = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kA = base.I64_extend_i32_u(gQ) + rh*ri
	kB = rf*rg + kA&k
	kC = rd*re + kB&k
	kD = rb*rc + kC&k
	*(*uint32)(unsafe.Add(a, uint32(p)+12)) = uint32(kD)
	rj = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	rk = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	rm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	rn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	ro = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	gR = base.B2i32(uint32(cb) < uint32(gP)) + base.B2i32(uint32(cc) < uint32(cb)) + base.B2i32(uint32(gQ) < uint32(cc))
	cd = gR + base.I32_wrap_i64(int64(uint64(kA)>>(uint(g)%64)))
	ce = cd + base.I32_wrap_i64(int64(uint64(kB)>>(uint(g)%64)))
	cf = ce + base.I32_wrap_i64(int64(uint64(kC)>>(uint(g)%64)))
	gS = cf + base.I32_wrap_i64(int64(uint64(kD)>>(uint(g)%64)))
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	kE = base.I64_extend_i32_u(gS) + rr*rs
	kF = rp*rq + kE&k
	kG = rn*ro + kF&k
	kH = rl*rm + kG&k
	kI = rj*rk + kH&k
	*(*uint32)(unsafe.Add(a, uint32(p)+16)) = uint32(kI)
	rt = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	rx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	ry = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rz = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	rA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rB = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	rC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gT = base.B2i32(uint32(cd) < uint32(gR)) + base.B2i32(uint32(ce) < uint32(cd)) + base.B2i32(uint32(cf) < uint32(ce)) + base.B2i32(uint32(gS) < uint32(cf))
	cg = gT + base.I32_wrap_i64(int64(uint64(kE)>>(uint(g)%64)))
	ch = cg + base.I32_wrap_i64(int64(uint64(kF)>>(uint(g)%64)))
	ci = ch + base.I32_wrap_i64(int64(uint64(kG)>>(uint(g)%64)))
	cj = ci + base.I32_wrap_i64(int64(uint64(kH)>>(uint(g)%64)))
	gU = cj + base.I32_wrap_i64(int64(uint64(kI)>>(uint(g)%64)))
	rD = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	rE = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kJ = base.I64_extend_i32_u(gU) + rD*rE
	kK = rB*rC + kJ&k
	kL = rz*rA + kK&k
	kM = rx*ry + kL&k
	kN = rv*rw + kM&k
	kO = rt*ru + kN&k
	*(*uint32)(unsafe.Add(a, uint32(p)+20)) = uint32(kO)
	rF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	rG = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	rH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	rI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	rJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	rK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	rM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	rO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	rP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	gV = base.B2i32(uint32(cg) < uint32(gT)) + base.B2i32(uint32(ch) < uint32(cg)) + base.B2i32(uint32(ci) < uint32(ch)) + base.B2i32(uint32(cj) < uint32(ci)) + base.B2i32(uint32(gU) < uint32(cj))
	ck = gV + base.I32_wrap_i64(int64(uint64(kJ)>>(uint(g)%64)))
	cl = ck + base.I32_wrap_i64(int64(uint64(kK)>>(uint(g)%64)))
	cm = cl + base.I32_wrap_i64(int64(uint64(kL)>>(uint(g)%64)))
	cn = cm + base.I32_wrap_i64(int64(uint64(kM)>>(uint(g)%64)))
	co = cn + base.I32_wrap_i64(int64(uint64(kN)>>(uint(g)%64)))
	gW = co + base.I32_wrap_i64(int64(uint64(kO)>>(uint(g)%64)))
	rR = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	kP = base.I64_extend_i32_u(gW) + rR*rS
	kQ = rP*rQ + kP&k
	kR = rN*rO + kQ&k
	kS = rL*rM + kR&k
	kT = rJ*rK + kS&k
	kU = rH*rI + kT&k
	kV = rF*rG + kU&k
	*(*uint32)(unsafe.Add(a, uint32(p)+24)) = uint32(kV)
	rT = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	rV = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	rY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	rZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	r0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	r1 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	r3 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	r4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	r5 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	r6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gX = base.B2i32(uint32(ck) < uint32(gV)) + base.B2i32(uint32(cl) < uint32(ck)) + base.B2i32(uint32(cm) < uint32(cl)) + base.B2i32(uint32(cn) < uint32(cm)) + base.B2i32(uint32(co) < uint32(cn)) + base.B2i32(uint32(gW) < uint32(co))
	cp = gX + base.I32_wrap_i64(int64(uint64(kP)>>(uint(g)%64)))
	cq = cp + base.I32_wrap_i64(int64(uint64(kQ)>>(uint(g)%64)))
	cr = cq + base.I32_wrap_i64(int64(uint64(kR)>>(uint(g)%64)))
	cs = cr + base.I32_wrap_i64(int64(uint64(kS)>>(uint(g)%64)))
	ct = cs + base.I32_wrap_i64(int64(uint64(kT)>>(uint(g)%64)))
	cu = ct + base.I32_wrap_i64(int64(uint64(kU)>>(uint(g)%64)))
	gY = cu + base.I32_wrap_i64(int64(uint64(kV)>>(uint(g)%64)))
	r7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	r8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kW = base.I64_extend_i32_u(gY) + r7*r8
	kX = r5*r6 + kW&k
	kY = r3*r4 + kX&k
	kZ = r1*r2 + kY&k
	k0 = rZ*r0 + kZ&k
	k1 = rX*rY + k0&k
	k2 = rV*rW + k1&k
	k3 = rT*rU + k2&k
	*(*uint32)(unsafe.Add(a, uint32(p)+28)) = uint32(k3)
	r9 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sa = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	sb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	sd = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	se = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	sf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	sg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	si = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	gZ = base.B2i32(uint32(cp) < uint32(gX)) + base.B2i32(uint32(cq) < uint32(cp)) + base.B2i32(uint32(cr) < uint32(cq)) + base.B2i32(uint32(cs) < uint32(cr)) + base.B2i32(uint32(ct) < uint32(cs)) + base.B2i32(uint32(cu) < uint32(ct)) + base.B2i32(uint32(gY) < uint32(cu))
	cv = gZ + base.I32_wrap_i64(int64(uint64(kW)>>(uint(g)%64)))
	cw = cv + base.I32_wrap_i64(int64(uint64(kX)>>(uint(g)%64)))
	cx = cw + base.I32_wrap_i64(int64(uint64(kY)>>(uint(g)%64)))
	cy = cx + base.I32_wrap_i64(int64(uint64(kZ)>>(uint(g)%64)))
	cz = cy + base.I32_wrap_i64(int64(uint64(k0)>>(uint(g)%64)))
	cA = cz + base.I32_wrap_i64(int64(uint64(k1)>>(uint(g)%64)))
	cB = cA + base.I32_wrap_i64(int64(uint64(k2)>>(uint(g)%64)))
	g0 = cB + base.I32_wrap_i64(int64(uint64(k3)>>(uint(g)%64)))
	sl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	k4 = base.I64_extend_i32_u(g0) + sl*sm
	k5 = sj*sk + k4&k
	k6 = sh*si + k5&k
	k7 = sf*sg + k6&k
	k8 = sd*se + k7&k
	k9 = sb*sc + k8&k
	la = r9*sa + k9&k
	*(*uint32)(unsafe.Add(a, uint32(p)+32)) = uint32(la)
	sn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	so = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	sp = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	sq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	sr = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ss = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	st = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	su = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	g1 = base.B2i32(uint32(cv) < uint32(gZ)) + base.B2i32(uint32(cw) < uint32(cv)) + base.B2i32(uint32(cx) < uint32(cw)) + base.B2i32(uint32(cy) < uint32(cx)) + base.B2i32(uint32(cz) < uint32(cy)) + base.B2i32(uint32(cA) < uint32(cz)) + base.B2i32(uint32(cB) < uint32(cA)) + base.B2i32(uint32(g0) < uint32(cB))
	cC = g1 + base.I32_wrap_i64(int64(uint64(k4)>>(uint(g)%64)))
	cD = cC + base.I32_wrap_i64(int64(uint64(k5)>>(uint(g)%64)))
	cE = cD + base.I32_wrap_i64(int64(uint64(k6)>>(uint(g)%64)))
	cF = cE + base.I32_wrap_i64(int64(uint64(k7)>>(uint(g)%64)))
	cG = cF + base.I32_wrap_i64(int64(uint64(k8)>>(uint(g)%64)))
	cH = cG + base.I32_wrap_i64(int64(uint64(k9)>>(uint(g)%64)))
	g2 = cH + base.I32_wrap_i64(int64(uint64(la)>>(uint(g)%64)))
	sx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sy = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	lb = base.I64_extend_i32_u(g2) + sx*sy
	lc = sv*sw + lb&k
	ld = st*su + lc&k
	le = sr*ss + ld&k
	lf = sp*sq + le&k
	lg = sn*so + lf&k
	*(*uint32)(unsafe.Add(a, uint32(p)+36)) = uint32(lg)
	sz = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	sB = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sD = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	sE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	sG = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g3 = base.B2i32(uint32(cC) < uint32(g1)) + base.B2i32(uint32(cD) < uint32(cC)) + base.B2i32(uint32(cE) < uint32(cD)) + base.B2i32(uint32(cF) < uint32(cE)) + base.B2i32(uint32(cG) < uint32(cF)) + base.B2i32(uint32(cH) < uint32(cG)) + base.B2i32(uint32(g2) < uint32(cH))
	cI = g3 + base.I32_wrap_i64(int64(uint64(lb)>>(uint(g)%64)))
	cJ = cI + base.I32_wrap_i64(int64(uint64(lc)>>(uint(g)%64)))
	cK = cJ + base.I32_wrap_i64(int64(uint64(ld)>>(uint(g)%64)))
	cL = cK + base.I32_wrap_i64(int64(uint64(le)>>(uint(g)%64)))
	cM = cL + base.I32_wrap_i64(int64(uint64(lf)>>(uint(g)%64)))
	g4 = cM + base.I32_wrap_i64(int64(uint64(lg)>>(uint(g)%64)))
	sH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	sI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lh = base.I64_extend_i32_u(g4) + sH*sI
	li = sF*sG + lh&k
	lj = sD*sE + li&k
	lk = sB*sC + lj&k
	ll = sz*sA + lk&k
	*(*uint32)(unsafe.Add(a, uint32(p)+40)) = uint32(ll)
	sJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	sK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	sL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	sM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	sN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	g5 = base.B2i32(uint32(cI) < uint32(g3)) + base.B2i32(uint32(cJ) < uint32(cI)) + base.B2i32(uint32(cK) < uint32(cJ)) + base.B2i32(uint32(cL) < uint32(cK)) + base.B2i32(uint32(cM) < uint32(cL)) + base.B2i32(uint32(g4) < uint32(cM))
	cN = g5 + base.I32_wrap_i64(int64(uint64(lh)>>(uint(g)%64)))
	cO = cN + base.I32_wrap_i64(int64(uint64(li)>>(uint(g)%64)))
	cP = cO + base.I32_wrap_i64(int64(uint64(lj)>>(uint(g)%64)))
	cQ = cP + base.I32_wrap_i64(int64(uint64(lk)>>(uint(g)%64)))
	g6 = cQ + base.I32_wrap_i64(int64(uint64(ll)>>(uint(g)%64)))
	sP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	lm = base.I64_extend_i32_u(g6) + sP*sQ
	ln = sN*sO + lm&k
	lo = sL*sM + ln&k
	lp = sJ*sK + lo&k
	*(*uint32)(unsafe.Add(a, uint32(p)+44)) = uint32(lp)
	sR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g7 = base.B2i32(uint32(cN) < uint32(g5)) + base.B2i32(uint32(cO) < uint32(cN)) + base.B2i32(uint32(cP) < uint32(cO)) + base.B2i32(uint32(cQ) < uint32(cP)) + base.B2i32(uint32(g6) < uint32(cQ))
	cR = g7 + base.I32_wrap_i64(int64(uint64(lm)>>(uint(g)%64)))
	cS = cR + base.I32_wrap_i64(int64(uint64(ln)>>(uint(g)%64)))
	cT = cS + base.I32_wrap_i64(int64(uint64(lo)>>(uint(g)%64)))
	g8 = cT + base.I32_wrap_i64(int64(uint64(lp)>>(uint(g)%64)))
	sV = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lq = base.I64_extend_i32_u(g8) + sV*sW
	lr = sT*sU + lq&k
	ls = sR*sS + lr&k
	*(*uint32)(unsafe.Add(a, uint32(p)+48)) = uint32(ls)
	sX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	g9 = base.B2i32(uint32(cR) < uint32(g7)) + base.B2i32(uint32(cS) < uint32(cR)) + base.B2i32(uint32(cT) < uint32(cS)) + base.B2i32(uint32(g8) < uint32(cT))
	cU = g9 + base.I32_wrap_i64(int64(uint64(lq)>>(uint(g)%64)))
	cV = cU + base.I32_wrap_i64(int64(uint64(lr)>>(uint(g)%64)))
	ha = cV + base.I32_wrap_i64(int64(uint64(ls)>>(uint(g)%64)))
	sZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	lt = base.I64_extend_i32_u(ha) + sZ*s0
	lu = sX*sY + lt&k
	*(*uint32)(unsafe.Add(a, uint32(p)+52)) = uint32(lu)
	hb = base.B2i32(uint32(cU) < uint32(g9)) + base.B2i32(uint32(cV) < uint32(cU)) + base.B2i32(uint32(ha) < uint32(cV))
	cW = hb + base.I32_wrap_i64(int64(uint64(lt)>>(uint(g)%64)))
	hc = cW + base.I32_wrap_i64(int64(uint64(lu)>>(uint(g)%64)))
	s1 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lv = base.I64_extend_i32_u(hc) + s1*s2
	*(*uint32)(unsafe.Add(a, uint32(p)+56)) = uint32(lv)
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = base.I32_wrap_i64(int64(uint64(lv)>>(uint(g)%64))) + (base.B2i32(uint32(cW) < uint32(hb)) + base.B2i32(uint32(hc) < uint32(cW)))
	hd = A
E:
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	s4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lw = s3 * s4
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(lw)
	s5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	s6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	s7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	s8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	h = 32
	lx = s7*s8 + int64(uint64(lw)>>(uint(h)%64))
	l = 4294967295
	ly = s5*s6 + lx&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ly)
	s9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ta = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	he = base.I32_wrap_i64(int64(uint64(ly) >> (uint(h) % 64)))
	hf = he + base.I32_wrap_i64(int64(uint64(lx)>>(uint(h)%64)))
	td = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	te = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	lz = base.I64_extend_i32_u(hf) + td*te
	lA = tb*tc + lz&l
	lB = s9*ta + lA&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(lB)
	tf = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	th = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ti = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hg = base.I32_wrap_i64(int64(uint64(lz) >> (uint(h) % 64)))
	cX = hg + base.B2i32(uint32(hf) < uint32(he))
	cY = cX + base.I32_wrap_i64(int64(uint64(lA)>>(uint(h)%64)))
	hh = cY + base.I32_wrap_i64(int64(uint64(lB)>>(uint(h)%64)))
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lC = base.I64_extend_i32_u(hh) + tl*tm
	lD = tj*tk + lC&l
	lE = th*ti + lD&l
	lF = tf*tg + lE&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(lF)
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	hi = base.B2i32(uint32(cX) < uint32(hg)) + base.B2i32(uint32(cY) < uint32(cX)) + base.B2i32(uint32(hh) < uint32(cY))
	cZ = hi + base.I32_wrap_i64(int64(uint64(lC)>>(uint(h)%64)))
	c0 = cZ + base.I32_wrap_i64(int64(uint64(lD)>>(uint(h)%64)))
	c1 = c0 + base.I32_wrap_i64(int64(uint64(lE)>>(uint(h)%64)))
	hj = c1 + base.I32_wrap_i64(int64(uint64(lF)>>(uint(h)%64)))
	tv = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	lG = base.I64_extend_i32_u(hj) + tv*tw
	lH = tt*tu + lG&l
	lI = tr*ts + lH&l
	lJ = tp*tq + lI&l
	lK = tn*to + lJ&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(lK)
	tx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	ty = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	tz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	tB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hk = base.B2i32(uint32(cZ) < uint32(hi)) + base.B2i32(uint32(c0) < uint32(cZ)) + base.B2i32(uint32(c1) < uint32(c0)) + base.B2i32(uint32(hj) < uint32(c1))
	c2 = hk + base.I32_wrap_i64(int64(uint64(lG)>>(uint(h)%64)))
	c3 = c2 + base.I32_wrap_i64(int64(uint64(lH)>>(uint(h)%64)))
	c4 = c3 + base.I32_wrap_i64(int64(uint64(lI)>>(uint(h)%64)))
	c5 = c4 + base.I32_wrap_i64(int64(uint64(lJ)>>(uint(h)%64)))
	hl = c5 + base.I32_wrap_i64(int64(uint64(lK)>>(uint(h)%64)))
	tH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	tI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lL = base.I64_extend_i32_u(hl) + tH*tI
	lM = tF*tG + lL&l
	lN = tD*tE + lM&l
	lO = tB*tC + lN&l
	lP = tz*tA + lO&l
	lQ = tx*ty + lP&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(lQ)
	tJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	tK = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	tM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	tN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	tT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	hm = base.B2i32(uint32(c2) < uint32(hk)) + base.B2i32(uint32(c3) < uint32(c2)) + base.B2i32(uint32(c4) < uint32(c3)) + base.B2i32(uint32(c5) < uint32(c4)) + base.B2i32(uint32(hl) < uint32(c5))
	c6 = hm + base.I32_wrap_i64(int64(uint64(lL)>>(uint(h)%64)))
	c7 = c6 + base.I32_wrap_i64(int64(uint64(lM)>>(uint(h)%64)))
	c8 = c7 + base.I32_wrap_i64(int64(uint64(lN)>>(uint(h)%64)))
	c9 = c8 + base.I32_wrap_i64(int64(uint64(lO)>>(uint(h)%64)))
	da = c9 + base.I32_wrap_i64(int64(uint64(lP)>>(uint(h)%64)))
	hn = da + base.I32_wrap_i64(int64(uint64(lQ)>>(uint(h)%64)))
	tV = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	lR = base.I64_extend_i32_u(hn) + tV*tW
	lS = tT*tU + lR&l
	lT = tR*tS + lS&l
	lU = tP*tQ + lT&l
	lV = tN*tO + lU&l
	lW = tL*tM + lV&l
	lX = tJ*tK + lW&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(lX)
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	t3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	t9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ua = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ho = base.B2i32(uint32(c6) < uint32(hm)) + base.B2i32(uint32(c7) < uint32(c6)) + base.B2i32(uint32(c8) < uint32(c7)) + base.B2i32(uint32(c9) < uint32(c8)) + base.B2i32(uint32(da) < uint32(c9)) + base.B2i32(uint32(hn) < uint32(da))
	db = ho + base.I32_wrap_i64(int64(uint64(lR)>>(uint(h)%64)))
	dc = db + base.I32_wrap_i64(int64(uint64(lS)>>(uint(h)%64)))
	dd = dc + base.I32_wrap_i64(int64(uint64(lT)>>(uint(h)%64)))
	de = dd + base.I32_wrap_i64(int64(uint64(lU)>>(uint(h)%64)))
	df = de + base.I32_wrap_i64(int64(uint64(lV)>>(uint(h)%64)))
	dg = df + base.I32_wrap_i64(int64(uint64(lW)>>(uint(h)%64)))
	hp = dg + base.I32_wrap_i64(int64(uint64(lX)>>(uint(h)%64)))
	ub = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lY = base.I64_extend_i32_u(hp) + ub*uc
	lZ = t9*ua + lY&l
	l7 = t7*t8 + lZ&l
	l8 = t5*t6 + l7&l
	l9 = t3*t4 + l8&l
	ma = t1*t2 + l9&l
	mb = tZ*t0 + ma&l
	mc = tX*tY + mb&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(mc)
	ud = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ue = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	uh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ui = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	uj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	ul = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	um = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	un = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	uo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hq = base.B2i32(uint32(db) < uint32(ho)) + base.B2i32(uint32(dc) < uint32(db)) + base.B2i32(uint32(dd) < uint32(dc)) + base.B2i32(uint32(de) < uint32(dd)) + base.B2i32(uint32(df) < uint32(de)) + base.B2i32(uint32(dg) < uint32(df)) + base.B2i32(uint32(hp) < uint32(dg))
	dh = hq + base.I32_wrap_i64(int64(uint64(lY)>>(uint(h)%64)))
	di = dh + base.I32_wrap_i64(int64(uint64(lZ)>>(uint(h)%64)))
	dj = di + base.I32_wrap_i64(int64(uint64(l7)>>(uint(h)%64)))
	dk = dj + base.I32_wrap_i64(int64(uint64(l8)>>(uint(h)%64)))
	dl = dk + base.I32_wrap_i64(int64(uint64(l9)>>(uint(h)%64)))
	dm = dl + base.I32_wrap_i64(int64(uint64(ma)>>(uint(h)%64)))
	dn = dm + base.I32_wrap_i64(int64(uint64(mb)>>(uint(h)%64)))
	hr = dn + base.I32_wrap_i64(int64(uint64(mc)>>(uint(h)%64)))
	up = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	uq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	md = base.I64_extend_i32_u(hr) + up*uq
	me = un*uo + md&l
	mf = ul*um + me&l
	mg = uj*uk + mf&l
	mh = uh*ui + mg&l
	mi = uf*ug + mh&l
	mj = ud*ue + mi&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(mj)
	ur = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	us = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ut = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	uv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	ux = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	hs = base.B2i32(uint32(dh) < uint32(hq)) + base.B2i32(uint32(di) < uint32(dh)) + base.B2i32(uint32(dj) < uint32(di)) + base.B2i32(uint32(dk) < uint32(dj)) + base.B2i32(uint32(dl) < uint32(dk)) + base.B2i32(uint32(dm) < uint32(dl)) + base.B2i32(uint32(dn) < uint32(dm)) + base.B2i32(uint32(hr) < uint32(dn))
	do = hs + base.I32_wrap_i64(int64(uint64(md)>>(uint(h)%64)))
	dp = do + base.I32_wrap_i64(int64(uint64(me)>>(uint(h)%64)))
	dq = dp + base.I32_wrap_i64(int64(uint64(mf)>>(uint(h)%64)))
	dr = dq + base.I32_wrap_i64(int64(uint64(mg)>>(uint(h)%64)))
	ds = dr + base.I32_wrap_i64(int64(uint64(mh)>>(uint(h)%64)))
	dt = ds + base.I32_wrap_i64(int64(uint64(mi)>>(uint(h)%64)))
	ht = dt + base.I32_wrap_i64(int64(uint64(mj)>>(uint(h)%64)))
	uB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	mk = base.I64_extend_i32_u(ht) + uB*uC
	ml = uz*uA + mk&l
	mm = ux*uy + ml&l
	mn = uv*uw + mm&l
	mo = ut*uu + mn&l
	mp = ur*us + mo&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(mp)
	uD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	uF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	uH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hu = base.B2i32(uint32(do) < uint32(hs)) + base.B2i32(uint32(dp) < uint32(do)) + base.B2i32(uint32(dq) < uint32(dp)) + base.B2i32(uint32(dr) < uint32(dq)) + base.B2i32(uint32(ds) < uint32(dr)) + base.B2i32(uint32(dt) < uint32(ds)) + base.B2i32(uint32(ht) < uint32(dt))
	du = hu + base.I32_wrap_i64(int64(uint64(mk)>>(uint(h)%64)))
	dv = du + base.I32_wrap_i64(int64(uint64(ml)>>(uint(h)%64)))
	dw = dv + base.I32_wrap_i64(int64(uint64(mm)>>(uint(h)%64)))
	dx = dw + base.I32_wrap_i64(int64(uint64(mn)>>(uint(h)%64)))
	dy = dx + base.I32_wrap_i64(int64(uint64(mo)>>(uint(h)%64)))
	hv = dy + base.I32_wrap_i64(int64(uint64(mp)>>(uint(h)%64)))
	uL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mq = base.I64_extend_i32_u(hv) + uL*uM
	mr = uJ*uK + mq&l
	ms = uH*uI + mr&l
	mt = uF*uG + ms&l
	mu = uD*uE + mt&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(mu)
	uN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	uP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	uR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	hw = base.B2i32(uint32(du) < uint32(hu)) + base.B2i32(uint32(dv) < uint32(du)) + base.B2i32(uint32(dw) < uint32(dv)) + base.B2i32(uint32(dx) < uint32(dw)) + base.B2i32(uint32(dy) < uint32(dx)) + base.B2i32(uint32(hv) < uint32(dy))
	dz = hw + base.I32_wrap_i64(int64(uint64(mq)>>(uint(h)%64)))
	dA = dz + base.I32_wrap_i64(int64(uint64(mr)>>(uint(h)%64)))
	dB = dA + base.I32_wrap_i64(int64(uint64(ms)>>(uint(h)%64)))
	dC = dB + base.I32_wrap_i64(int64(uint64(mt)>>(uint(h)%64)))
	hx = dC + base.I32_wrap_i64(int64(uint64(mu)>>(uint(h)%64)))
	uT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	mv = base.I64_extend_i32_u(hx) + uT*uU
	mw = uR*uS + mv&l
	mx = uP*uQ + mw&l
	my = uN*uO + mx&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(my)
	uV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hy = base.B2i32(uint32(dz) < uint32(hw)) + base.B2i32(uint32(dA) < uint32(dz)) + base.B2i32(uint32(dB) < uint32(dA)) + base.B2i32(uint32(dC) < uint32(dB)) + base.B2i32(uint32(hx) < uint32(dC))
	dD = hy + base.I32_wrap_i64(int64(uint64(mv)>>(uint(h)%64)))
	dE = dD + base.I32_wrap_i64(int64(uint64(mw)>>(uint(h)%64)))
	dF = dE + base.I32_wrap_i64(int64(uint64(mx)>>(uint(h)%64)))
	hz = dF + base.I32_wrap_i64(int64(uint64(my)>>(uint(h)%64)))
	uZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	u0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mz = base.I64_extend_i32_u(hz) + uZ*u0
	mA = uX*uY + mz&l
	mB = uV*uW + mA&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(mB)
	u1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	u2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hA = base.B2i32(uint32(dD) < uint32(hy)) + base.B2i32(uint32(dE) < uint32(dD)) + base.B2i32(uint32(dF) < uint32(dE)) + base.B2i32(uint32(hz) < uint32(dF))
	dG = hA + base.I32_wrap_i64(int64(uint64(mz)>>(uint(h)%64)))
	dH = dG + base.I32_wrap_i64(int64(uint64(mA)>>(uint(h)%64)))
	hB = dH + base.I32_wrap_i64(int64(uint64(mB)>>(uint(h)%64)))
	u3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	u4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	mC = base.I64_extend_i32_u(hB) + u3*u4
	mD = u1*u2 + mC&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(mD)
	hC = base.B2i32(uint32(dG) < uint32(hA)) + base.B2i32(uint32(dH) < uint32(dG)) + base.B2i32(uint32(hB) < uint32(dH))
	dI = hC + base.I32_wrap_i64(int64(uint64(mC)>>(uint(h)%64)))
	hD = dI + base.I32_wrap_i64(int64(uint64(mD)>>(uint(h)%64)))
	u5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	u6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mE = base.I64_extend_i32_u(hD) + u5*u6
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(mE)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(mE)>>(uint(h)%64))) + (base.B2i32(uint32(dI) < uint32(hC)) + base.B2i32(uint32(hD) < uint32(dI)))
	o = l0 + l3<<2
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	mF = u7 * u8
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(mF)
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	va = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vc = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	i = 32
	mG = vb*vc + int64(uint64(mF)>>(uint(i)%64))
	n = 4294967295
	mH = u9*va + mG&n
	*(*uint32)(unsafe.Add(a, uint32(o)+4)) = uint32(mH)
	vd = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ve = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hE = base.I32_wrap_i64(int64(uint64(mH) >> (uint(i) % 64)))
	hF = hE + base.I32_wrap_i64(int64(uint64(mG)>>(uint(i)%64)))
	vh = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	mI = base.I64_extend_i32_u(hF) + vh*vi
	mJ = vf*vg + mI&n
	mK = vd*ve + mJ&n
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(mK)
	vj = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hG = base.I32_wrap_i64(int64(uint64(mI) >> (uint(i) % 64)))
	dJ = hG + base.B2i32(uint32(hF) < uint32(hE))
	dK = dJ + base.I32_wrap_i64(int64(uint64(mJ)>>(uint(i)%64)))
	hH = dK + base.I32_wrap_i64(int64(uint64(mK)>>(uint(i)%64)))
	vp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vq = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	mL = base.I64_extend_i32_u(hH) + vp*vq
	mM = vn*vo + mL&n
	mN = vl*vm + mM&n
	mO = vj*vk + mN&n
	*(*uint32)(unsafe.Add(a, uint32(o)+12)) = uint32(mO)
	vr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	vs = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	hI = base.B2i32(uint32(dJ) < uint32(hG)) + base.B2i32(uint32(dK) < uint32(dJ)) + base.B2i32(uint32(hH) < uint32(dK))
	dL = hI + base.I32_wrap_i64(int64(uint64(mL)>>(uint(i)%64)))
	dM = dL + base.I32_wrap_i64(int64(uint64(mM)>>(uint(i)%64)))
	dN = dM + base.I32_wrap_i64(int64(uint64(mN)>>(uint(i)%64)))
	hJ = dN + base.I32_wrap_i64(int64(uint64(mO)>>(uint(i)%64)))
	vz = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mP = base.I64_extend_i32_u(hJ) + vz*vA
	mQ = vx*vy + mP&n
	mR = vv*vw + mQ&n
	mS = vt*vu + mR&n
	mT = vr*vs + mS&n
	*(*uint32)(unsafe.Add(a, uint32(o)+16)) = uint32(mT)
	vB = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	vD = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	vK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hK = base.B2i32(uint32(dL) < uint32(hI)) + base.B2i32(uint32(dM) < uint32(dL)) + base.B2i32(uint32(dN) < uint32(dM)) + base.B2i32(uint32(hJ) < uint32(dN))
	dO = hK + base.I32_wrap_i64(int64(uint64(mP)>>(uint(i)%64)))
	dP = dO + base.I32_wrap_i64(int64(uint64(mQ)>>(uint(i)%64)))
	dQ = dP + base.I32_wrap_i64(int64(uint64(mR)>>(uint(i)%64)))
	dR = dQ + base.I32_wrap_i64(int64(uint64(mS)>>(uint(i)%64)))
	hL = dR + base.I32_wrap_i64(int64(uint64(mT)>>(uint(i)%64)))
	vL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	vM = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	mU = base.I64_extend_i32_u(hL) + vL*vM
	mV = vJ*vK + mU&n
	mW = vH*vI + mV&n
	mX = vF*vG + mW&n
	mY = vD*vE + mX&n
	mZ = vB*vC + mY&n
	*(*uint32)(unsafe.Add(a, uint32(o)+20)) = uint32(mZ)
	vN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	vO = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	vQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	vS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	hM = base.B2i32(uint32(dO) < uint32(hK)) + base.B2i32(uint32(dP) < uint32(dO)) + base.B2i32(uint32(dQ) < uint32(dP)) + base.B2i32(uint32(dR) < uint32(dQ)) + base.B2i32(uint32(hL) < uint32(dR))
	dS = hM + base.I32_wrap_i64(int64(uint64(mU)>>(uint(i)%64)))
	dT = dS + base.I32_wrap_i64(int64(uint64(mV)>>(uint(i)%64)))
	dU = dT + base.I32_wrap_i64(int64(uint64(mW)>>(uint(i)%64)))
	dV = dU + base.I32_wrap_i64(int64(uint64(mX)>>(uint(i)%64)))
	dW = dV + base.I32_wrap_i64(int64(uint64(mY)>>(uint(i)%64)))
	hN = dW + base.I32_wrap_i64(int64(uint64(mZ)>>(uint(i)%64)))
	vZ = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	m0 = base.I64_extend_i32_u(hN) + vZ*v0
	m1 = vX*vY + m0&n
	m2 = vV*vW + m1&n
	m3 = vT*vU + m2&n
	m4 = vR*vS + m3&n
	m5 = vP*vQ + m4&n
	m6 = vN*vO + m5&n
	*(*uint32)(unsafe.Add(a, uint32(o)+24)) = uint32(m6)
	v1 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	v3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	v4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	v5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	v6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	v9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	wd = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	we = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hO = base.B2i32(uint32(dS) < uint32(hM)) + base.B2i32(uint32(dT) < uint32(dS)) + base.B2i32(uint32(dU) < uint32(dT)) + base.B2i32(uint32(dV) < uint32(dU)) + base.B2i32(uint32(dW) < uint32(dV)) + base.B2i32(uint32(hN) < uint32(dW))
	dX = hO + base.I32_wrap_i64(int64(uint64(m0)>>(uint(i)%64)))
	dY = dX + base.I32_wrap_i64(int64(uint64(m1)>>(uint(i)%64)))
	dZ = dY + base.I32_wrap_i64(int64(uint64(m2)>>(uint(i)%64)))
	d0 = dZ + base.I32_wrap_i64(int64(uint64(m3)>>(uint(i)%64)))
	d1 = d0 + base.I32_wrap_i64(int64(uint64(m4)>>(uint(i)%64)))
	d2 = d1 + base.I32_wrap_i64(int64(uint64(m5)>>(uint(i)%64)))
	hP = d2 + base.I32_wrap_i64(int64(uint64(m6)>>(uint(i)%64)))
	wf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wg = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	m7 = base.I64_extend_i32_u(hP) + wf*wg
	m8 = wd*we + m7&n
	m9 = wb*wc + m8&n
	na = v9*wa + m9&n
	nb = v7*v8 + na&n
	nc = v5*v6 + nb&n
	nd = v3*v4 + nc&n
	ne = v1*v2 + nd&n
	*(*uint32)(unsafe.Add(a, uint32(o)+28)) = uint32(ne)
	wh = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	wj = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	wl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	wq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ws = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	hQ = base.B2i32(uint32(dX) < uint32(hO)) + base.B2i32(uint32(dY) < uint32(dX)) + base.B2i32(uint32(dZ) < uint32(dY)) + base.B2i32(uint32(d0) < uint32(dZ)) + base.B2i32(uint32(d1) < uint32(d0)) + base.B2i32(uint32(d2) < uint32(d1)) + base.B2i32(uint32(hP) < uint32(d2))
	d3 = hQ + base.I32_wrap_i64(int64(uint64(m7)>>(uint(i)%64)))
	d4 = d3 + base.I32_wrap_i64(int64(uint64(m8)>>(uint(i)%64)))
	d5 = d4 + base.I32_wrap_i64(int64(uint64(m9)>>(uint(i)%64)))
	d6 = d5 + base.I32_wrap_i64(int64(uint64(na)>>(uint(i)%64)))
	d7 = d6 + base.I32_wrap_i64(int64(uint64(nb)>>(uint(i)%64)))
	d8 = d7 + base.I32_wrap_i64(int64(uint64(nc)>>(uint(i)%64)))
	d9 = d8 + base.I32_wrap_i64(int64(uint64(nd)>>(uint(i)%64)))
	hR = d9 + base.I32_wrap_i64(int64(uint64(ne)>>(uint(i)%64)))
	wt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	wu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	nf = base.I64_extend_i32_u(hR) + wt*wu
	ng = wr*ws + nf&n
	nh = wp*wq + ng&n
	ni = wn*wo + nh&n
	nj = wl*wm + ni&n
	nk = wj*wk + nj&n
	nl = wh*wi + nk&n
	*(*uint32)(unsafe.Add(a, uint32(o)+32)) = uint32(nl)
	wv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ww = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wD = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	hS = base.B2i32(uint32(d3) < uint32(hQ)) + base.B2i32(uint32(d4) < uint32(d3)) + base.B2i32(uint32(d5) < uint32(d4)) + base.B2i32(uint32(d6) < uint32(d5)) + base.B2i32(uint32(d7) < uint32(d6)) + base.B2i32(uint32(d8) < uint32(d7)) + base.B2i32(uint32(d9) < uint32(d8)) + base.B2i32(uint32(hR) < uint32(d9))
	ea = hS + base.I32_wrap_i64(int64(uint64(nf)>>(uint(i)%64)))
	eb = ea + base.I32_wrap_i64(int64(uint64(ng)>>(uint(i)%64)))
	ec = eb + base.I32_wrap_i64(int64(uint64(nh)>>(uint(i)%64)))
	ed = ec + base.I32_wrap_i64(int64(uint64(ni)>>(uint(i)%64)))
	ee = ed + base.I32_wrap_i64(int64(uint64(nj)>>(uint(i)%64)))
	ef = ee + base.I32_wrap_i64(int64(uint64(nk)>>(uint(i)%64)))
	hT = ef + base.I32_wrap_i64(int64(uint64(nl)>>(uint(i)%64)))
	wF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	nm = base.I64_extend_i32_u(hT) + wF*wG
	nn = wD*wE + nm&n
	no = wB*wC + nn&n
	np = wz*wA + no&n
	nq = wx*wy + np&n
	nr = wv*ww + nq&n
	*(*uint32)(unsafe.Add(a, uint32(o)+36)) = uint32(nr)
	wH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	hU = base.B2i32(uint32(ea) < uint32(hS)) + base.B2i32(uint32(eb) < uint32(ea)) + base.B2i32(uint32(ec) < uint32(eb)) + base.B2i32(uint32(ed) < uint32(ec)) + base.B2i32(uint32(ee) < uint32(ed)) + base.B2i32(uint32(ef) < uint32(ee)) + base.B2i32(uint32(hT) < uint32(ef))
	eg = hU + base.I32_wrap_i64(int64(uint64(nm)>>(uint(i)%64)))
	eh = eg + base.I32_wrap_i64(int64(uint64(nn)>>(uint(i)%64)))
	ei = eh + base.I32_wrap_i64(int64(uint64(no)>>(uint(i)%64)))
	ej = ei + base.I32_wrap_i64(int64(uint64(np)>>(uint(i)%64)))
	ek = ej + base.I32_wrap_i64(int64(uint64(nq)>>(uint(i)%64)))
	hV = ek + base.I32_wrap_i64(int64(uint64(nr)>>(uint(i)%64)))
	wP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	wQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	ns = base.I64_extend_i32_u(hV) + wP*wQ
	nt = wN*wO + ns&n
	nu = wL*wM + nt&n
	nv = wJ*wK + nu&n
	nw = wH*wI + nv&n
	*(*uint32)(unsafe.Add(a, uint32(o)+40)) = uint32(nw)
	wR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	hW = base.B2i32(uint32(eg) < uint32(hU)) + base.B2i32(uint32(eh) < uint32(eg)) + base.B2i32(uint32(ei) < uint32(eh)) + base.B2i32(uint32(ej) < uint32(ei)) + base.B2i32(uint32(ek) < uint32(ej)) + base.B2i32(uint32(hV) < uint32(ek))
	el = hW + base.I32_wrap_i64(int64(uint64(ns)>>(uint(i)%64)))
	em = el + base.I32_wrap_i64(int64(uint64(nt)>>(uint(i)%64)))
	en = em + base.I32_wrap_i64(int64(uint64(nu)>>(uint(i)%64)))
	eo = en + base.I32_wrap_i64(int64(uint64(nv)>>(uint(i)%64)))
	hX = eo + base.I32_wrap_i64(int64(uint64(nw)>>(uint(i)%64)))
	wX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	nx = base.I64_extend_i32_u(hX) + wX*wY
	ny = wV*wW + nx&n
	nz = wT*wU + ny&n
	nA = wR*wS + nz&n
	*(*uint32)(unsafe.Add(a, uint32(o)+44)) = uint32(nA)
	wZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	w0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	w1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	w2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	hY = base.B2i32(uint32(el) < uint32(hW)) + base.B2i32(uint32(em) < uint32(el)) + base.B2i32(uint32(en) < uint32(em)) + base.B2i32(uint32(eo) < uint32(en)) + base.B2i32(uint32(hX) < uint32(eo))
	ep = hY + base.I32_wrap_i64(int64(uint64(nx)>>(uint(i)%64)))
	eq = ep + base.I32_wrap_i64(int64(uint64(ny)>>(uint(i)%64)))
	er = eq + base.I32_wrap_i64(int64(uint64(nz)>>(uint(i)%64)))
	hZ = er + base.I32_wrap_i64(int64(uint64(nA)>>(uint(i)%64)))
	w3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	w4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	nB = base.I64_extend_i32_u(hZ) + w3*w4
	nC = w1*w2 + nB&n
	nD = wZ*w0 + nC&n
	*(*uint32)(unsafe.Add(a, uint32(o)+48)) = uint32(nD)
	w5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	w6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	h0 = base.B2i32(uint32(ep) < uint32(hY)) + base.B2i32(uint32(eq) < uint32(ep)) + base.B2i32(uint32(er) < uint32(eq)) + base.B2i32(uint32(hZ) < uint32(er))
	es = h0 + base.I32_wrap_i64(int64(uint64(nB)>>(uint(i)%64)))
	et = es + base.I32_wrap_i64(int64(uint64(nC)>>(uint(i)%64)))
	h1 = et + base.I32_wrap_i64(int64(uint64(nD)>>(uint(i)%64)))
	w7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	w8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	nE = base.I64_extend_i32_u(h1) + w7*w8
	nF = w5*w6 + nE&n
	*(*uint32)(unsafe.Add(a, uint32(o)+52)) = uint32(nF)
	h2 = base.B2i32(uint32(es) < uint32(h0)) + base.B2i32(uint32(et) < uint32(es)) + base.B2i32(uint32(h1) < uint32(et))
	eu = h2 + base.I32_wrap_i64(int64(uint64(nE)>>(uint(i)%64)))
	h3 = eu + base.I32_wrap_i64(int64(uint64(nF)>>(uint(i)%64)))
	w9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	xa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	nG = base.I64_extend_i32_u(h3) + w9*xa
	*(*uint32)(unsafe.Add(a, uint32(o)+56)) = uint32(nG)
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = base.I32_wrap_i64(int64(uint64(nG)>>(uint(i)%64))) + (base.B2i32(uint32(eu) < uint32(h2)) + base.B2i32(uint32(h3) < uint32(eu)))
	nH = 0
	h4 = 0
	if l3 <= h4 {
		goto F
	}
	if 4 <= uint32(l3) {
		goto G
	}
	ey = l6
	ez = l0
	eA = o
	eB = l3
	nN = nH
H:
	nO = nN
	U = h4
	h9 = eB
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xj = int64(*(*uint32)(unsafe.Add(a, uint32(eA+U))))
	xk = int64(*(*uint32)(unsafe.Add(a, uint32(ez+U))))
	nP = xj + (nO + xk)
	*(*uint32)(unsafe.Add(a, uint32(ey+U))) = uint32(nP)
	fw = int64(uint64(nP) >> 32)
	ar = U + 4
	eC = h9 - 1
	if eC != 0 {
		nO = fw
		U = ar
		h9 = eC
		goto I
	}
	if uint32(eB) < 4 {
		fx = fw
		goto j
	}
	ia = 0
	ib = ia
	nQ = fw
	V = ia
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = V + (ey + ar)
	at = V + (eA + ar)
	xl = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	au = V + (ez + ar)
	xm = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	nR = xl + (nQ + xm)
	*(*uint32)(unsafe.Add(a, uint32(as))) = uint32(nR)
	av = 4
	xn = int64(*(*uint32)(unsafe.Add(a, uint32(at+av))))
	xo = int64(*(*uint32)(unsafe.Add(a, uint32(au+av))))
	a1 = 32
	nS = xn + (xo + int64(uint64(nR)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+av))) = uint32(nS)
	eD = 8
	xp = int64(*(*uint32)(unsafe.Add(a, uint32(at+eD))))
	xq = int64(*(*uint32)(unsafe.Add(a, uint32(au+eD))))
	nT = xp + (xq + int64(uint64(nS)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+eD))) = uint32(nT)
	eE = 12
	xr = int64(*(*uint32)(unsafe.Add(a, uint32(at+eE))))
	xs = int64(*(*uint32)(unsafe.Add(a, uint32(au+eE))))
	nU = xr + (xs + int64(uint64(nT)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+eE))) = uint32(nU)
	nV = int64(uint64(nU) >> (uint(a1) % 64))
	ic = ib + av
	if eC != ic {
		ib = ic
		nQ = nV
		V = V + 16
		goto J
	}
	fx = nV
j:
	eF = base.I32_wrap_i64(fx)
K:
	if hd == 0 {
		iq = eF
		goto k
	}
	iY = eF
L:
	aM = l6 + l3<<2
	ob = 0
	iZ = 0
	if l3 <= iZ {
		goto M
	}
	if 4 <= uint32(l3) {
		goto N
	}
	fd = aM
	fe = aM
	ff = l6
	fg = l3
	oh = ob
O:
	oi = oh
	ab = iZ
	i4 = fg
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(ff+ab))))
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(fe+ab))))
	oj = xT + (oi + xU)
	*(*uint32)(unsafe.Add(a, uint32(fd+ab))) = uint32(oj)
	fC = int64(uint64(oj) >> 32)
	aO = ab + 4
	fh = i4 - 1
	if fh != 0 {
		oi = fC
		ab = aO
		i4 = fh
		goto P
	}
	if uint32(fg) < 4 {
		fD = fC
		goto l
	}
	i5 = 0
	i6 = i5
	ok = fC
	ac = i5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = ac + (fd + aO)
	aQ = ac + (ff + aO)
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	aR = ac + (fe + aO)
	xW = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	ol = xV + (ok + xW)
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(ol)
	aS = 4
	xX = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+aS))))
	xY = int64(*(*uint32)(unsafe.Add(a, uint32(aR+aS))))
	a5 = 32
	om = xX + (xY + int64(uint64(ol)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+aS))) = uint32(om)
	fi = 8
	xZ = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+fi))))
	x0 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+fi))))
	on = xZ + (x0 + int64(uint64(om)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+fi))) = uint32(on)
	fj = 12
	x1 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+fj))))
	x2 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+fj))))
	oo = x1 + (x2 + int64(uint64(on)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+fj))) = uint32(oo)
	op = int64(uint64(oo) >> (uint(a5) % 64))
	i7 = i6 + aS
	if fh != i7 {
		i6 = i7
		ok = op
		ac = ac + 16
		goto Q
	}
	fD = op
l:
	i8 = base.I32_wrap_i64(fD)
R:
	i9 = i8 + iY
S:
	ja = 2
	jb = s << (uint(ja) % 32)
	ad = l0 + jb
	fk = l3 << (uint(ja) % 32)
	jc = l6 + fk
	oq = 0
	jd = 0
	if l3 <= jd {
		goto T
	}
	if 4 <= uint32(l3) {
		goto U
	}
	fo = ad
	fp = ad
	fq = jc
	fr = l3
	ow = oq
V:
	ox = ow
	af = jd
	ji = fr
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(fq+af))))
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(fp+af))))
	oy = yb + (ox + yc)
	*(*uint32)(unsafe.Add(a, uint32(fo+af))) = uint32(oy)
	fF = int64(uint64(oy) >> 32)
	aU = af + 4
	fs = ji - 1
	if fs != 0 {
		ox = fF
		af = aU
		ji = fs
		goto W
	}
	if uint32(fr) < 4 {
		fG = fF
		goto m
	}
	jj = 0
	jk = jj
	oz = fF
	ag = jj
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = ag + (fo + aU)
	aW = ag + (fq + aU)
	yd = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	aX = ag + (fp + aU)
	ye = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	oA = yd + (oz + ye)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(oA)
	aY = 4
	yf = int64(*(*uint32)(unsafe.Add(a, uint32(aW+aY))))
	yg = int64(*(*uint32)(unsafe.Add(a, uint32(aX+aY))))
	a7 = 32
	oB = yf + (yg + int64(uint64(oA)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+aY))) = uint32(oB)
	ft = 8
	yh = int64(*(*uint32)(unsafe.Add(a, uint32(aW+ft))))
	yi = int64(*(*uint32)(unsafe.Add(a, uint32(aX+ft))))
	oC = yh + (yi + int64(uint64(oB)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+ft))) = uint32(oC)
	fu = 12
	yj = int64(*(*uint32)(unsafe.Add(a, uint32(aW+fu))))
	yk = int64(*(*uint32)(unsafe.Add(a, uint32(aX+fu))))
	oD = yj + (yk + int64(uint64(oC)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+fu))) = uint32(oD)
	oE = int64(uint64(oD) >> (uint(a7) % 64))
	jl = jk + aY
	if fs != jl {
		jk = jl
		oz = oE
		ag = ag + 16
		goto X
	}
	fG = oE
m:
	jm = base.I32_wrap_i64(fG)
Y:
	jn = jm + i9
	if jn == 0 {
		goto c
	}
	jo = ad + fk
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = jp + jn
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq
	if uint32(jp) <= uint32(jq) {
		goto c
	}
	aZ = fk + jb + l0 + 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jr = oU + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jr
	if jr == 0 {
		aZ = aZ + 4
		goto Z
	}
c:
	m.StepsLeft = b
	return
s:
	oV = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	oW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	js = oV * oW
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(js)
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	f = 32
	jt = oZ*o0 + int64(uint64(js)>>(uint(f)%64))
	j = 4294967295
	ju = oX*oY + jt&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ju)
	o1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	o2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	o3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	o4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fH = base.I32_wrap_i64(int64(uint64(ju) >> (uint(f) % 64)))
	fI = fH + base.I32_wrap_i64(int64(uint64(jt)>>(uint(f)%64)))
	o5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	o6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	jv = base.I64_extend_i32_u(fI) + o5*o6
	jw = o3*o4 + jv&j
	jx = o1*o2 + jw&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(jx)
	o7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	o8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	o9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fJ = base.I32_wrap_i64(int64(uint64(jv) >> (uint(f) % 64)))
	a9 = fJ + base.B2i32(uint32(fI) < uint32(fH))
	ba = a9 + base.I32_wrap_i64(int64(uint64(jw)>>(uint(f)%64)))
	fK = ba + base.I32_wrap_i64(int64(uint64(jx)>>(uint(f)%64)))
	pd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pe = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jy = base.I64_extend_i32_u(fK) + pd*pe
	jz = pb*pc + jy&j
	jA = o9*pa + jz&j
	jB = o7*o8 + jA&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(jB)
	pf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fL = base.B2i32(uint32(a9) < uint32(fJ)) + base.B2i32(uint32(ba) < uint32(a9)) + base.B2i32(uint32(fK) < uint32(ba))
	bb = fL + base.I32_wrap_i64(int64(uint64(jy)>>(uint(f)%64)))
	bc = bb + base.I32_wrap_i64(int64(uint64(jz)>>(uint(f)%64)))
	bd = bc + base.I32_wrap_i64(int64(uint64(jA)>>(uint(f)%64)))
	fM = bd + base.I32_wrap_i64(int64(uint64(jB)>>(uint(f)%64)))
	pn = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	po = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	jC = base.I64_extend_i32_u(fM) + pn*po
	jD = pl*pm + jC&j
	jE = pj*pk + jD&j
	jF = ph*pi + jE&j
	jG = pf*pg + jF&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(jG)
	pp = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	pr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ps = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	px = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fN = base.B2i32(uint32(bb) < uint32(fL)) + base.B2i32(uint32(bc) < uint32(bb)) + base.B2i32(uint32(bd) < uint32(bc)) + base.B2i32(uint32(fM) < uint32(bd))
	be = fN + base.I32_wrap_i64(int64(uint64(jC)>>(uint(f)%64)))
	bf = be + base.I32_wrap_i64(int64(uint64(jD)>>(uint(f)%64)))
	bg = bf + base.I32_wrap_i64(int64(uint64(jE)>>(uint(f)%64)))
	bh = bg + base.I32_wrap_i64(int64(uint64(jF)>>(uint(f)%64)))
	fO = bh + base.I32_wrap_i64(int64(uint64(jG)>>(uint(f)%64)))
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jH = base.I64_extend_i32_u(fO) + pz*pA
	jI = px*py + jH&j
	jJ = pv*pw + jI&j
	jK = pt*pu + jJ&j
	jL = pr*ps + jK&j
	jM = pp*pq + jL&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(jM)
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fP = base.B2i32(uint32(be) < uint32(fN)) + base.B2i32(uint32(bf) < uint32(be)) + base.B2i32(uint32(bg) < uint32(bf)) + base.B2i32(uint32(bh) < uint32(bg)) + base.B2i32(uint32(fO) < uint32(bh))
	bi = fP + base.I32_wrap_i64(int64(uint64(jH)>>(uint(f)%64)))
	bj = bi + base.I32_wrap_i64(int64(uint64(jI)>>(uint(f)%64)))
	bk = bj + base.I32_wrap_i64(int64(uint64(jJ)>>(uint(f)%64)))
	bl = bk + base.I32_wrap_i64(int64(uint64(jK)>>(uint(f)%64)))
	bm = bl + base.I32_wrap_i64(int64(uint64(jL)>>(uint(f)%64)))
	fQ = bm + base.I32_wrap_i64(int64(uint64(jM)>>(uint(f)%64)))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	jN = base.I64_extend_i32_u(fQ) + pN*pO
	jO = pL*pM + jN&j
	jP = pJ*pK + jO&j
	jQ = pH*pI + jP&j
	jR = pF*pG + jQ&j
	jS = pD*pE + jR&j
	jT = pB*pC + jS&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(jT)
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	p0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	p1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fR = base.B2i32(uint32(bi) < uint32(fP)) + base.B2i32(uint32(bj) < uint32(bi)) + base.B2i32(uint32(bk) < uint32(bj)) + base.B2i32(uint32(bl) < uint32(bk)) + base.B2i32(uint32(bm) < uint32(bl)) + base.B2i32(uint32(fQ) < uint32(bm))
	bn = fR + base.I32_wrap_i64(int64(uint64(jN)>>(uint(f)%64)))
	bo = bn + base.I32_wrap_i64(int64(uint64(jO)>>(uint(f)%64)))
	bp = bo + base.I32_wrap_i64(int64(uint64(jP)>>(uint(f)%64)))
	bq = bp + base.I32_wrap_i64(int64(uint64(jQ)>>(uint(f)%64)))
	br = bq + base.I32_wrap_i64(int64(uint64(jR)>>(uint(f)%64)))
	bs = br + base.I32_wrap_i64(int64(uint64(jS)>>(uint(f)%64)))
	fS = bs + base.I32_wrap_i64(int64(uint64(jT)>>(uint(f)%64)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	p4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jU = base.I64_extend_i32_u(fS) + p3*p4
	jV = p1*p2 + jU&j
	jW = pZ*p0 + jV&j
	jX = pX*pY + jW&j
	jY = pV*pW + jX&j
	jZ = pT*pU + jY&j
	j0 = pR*pS + jZ&j
	j1 = pP*pQ + j0&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(j1)
	p5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	p6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	p7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	p8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	p9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	qb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qe = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	qg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fT = base.B2i32(uint32(bn) < uint32(fR)) + base.B2i32(uint32(bo) < uint32(bn)) + base.B2i32(uint32(bp) < uint32(bo)) + base.B2i32(uint32(bq) < uint32(bp)) + base.B2i32(uint32(br) < uint32(bq)) + base.B2i32(uint32(bs) < uint32(br)) + base.B2i32(uint32(fS) < uint32(bs))
	bt = fT + base.I32_wrap_i64(int64(uint64(jU)>>(uint(f)%64)))
	bu = bt + base.I32_wrap_i64(int64(uint64(jV)>>(uint(f)%64)))
	bv = bu + base.I32_wrap_i64(int64(uint64(jW)>>(uint(f)%64)))
	bw = bv + base.I32_wrap_i64(int64(uint64(jX)>>(uint(f)%64)))
	bx = bw + base.I32_wrap_i64(int64(uint64(jY)>>(uint(f)%64)))
	by = bx + base.I32_wrap_i64(int64(uint64(jZ)>>(uint(f)%64)))
	bz = by + base.I32_wrap_i64(int64(uint64(j0)>>(uint(f)%64)))
	fU = bz + base.I32_wrap_i64(int64(uint64(j1)>>(uint(f)%64)))
	qh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	j2 = base.I64_extend_i32_u(fU) + qh*qi
	j3 = qf*qg + j2&j
	j4 = qd*qe + j3&j
	j5 = qb*qc + j4&j
	j6 = p9*qa + j5&j
	j7 = p7*p8 + j6&j
	j8 = p5*p6 + j7&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(j8)
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	qk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ql = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	qn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fV = base.B2i32(uint32(bt) < uint32(fT)) + base.B2i32(uint32(bu) < uint32(bt)) + base.B2i32(uint32(bv) < uint32(bu)) + base.B2i32(uint32(bw) < uint32(bv)) + base.B2i32(uint32(bx) < uint32(bw)) + base.B2i32(uint32(by) < uint32(bx)) + base.B2i32(uint32(bz) < uint32(by)) + base.B2i32(uint32(fU) < uint32(bz))
	bA = fV + base.I32_wrap_i64(int64(uint64(j2)>>(uint(f)%64)))
	bB = bA + base.I32_wrap_i64(int64(uint64(j3)>>(uint(f)%64)))
	bC = bB + base.I32_wrap_i64(int64(uint64(j4)>>(uint(f)%64)))
	bD = bC + base.I32_wrap_i64(int64(uint64(j5)>>(uint(f)%64)))
	bE = bD + base.I32_wrap_i64(int64(uint64(j6)>>(uint(f)%64)))
	bF = bE + base.I32_wrap_i64(int64(uint64(j7)>>(uint(f)%64)))
	fW = bF + base.I32_wrap_i64(int64(uint64(j8)>>(uint(f)%64)))
	qt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	j9 = base.I64_extend_i32_u(fW) + qt*qu
	ka = qr*qs + j9&j
	kb = qp*qq + ka&j
	kc = qn*qo + kb&j
	kd = ql*qm + kc&j
	ke = qj*qk + kd&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(ke)
	qv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	qx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fX = base.B2i32(uint32(bA) < uint32(fV)) + base.B2i32(uint32(bB) < uint32(bA)) + base.B2i32(uint32(bC) < uint32(bB)) + base.B2i32(uint32(bD) < uint32(bC)) + base.B2i32(uint32(bE) < uint32(bD)) + base.B2i32(uint32(bF) < uint32(bE)) + base.B2i32(uint32(fW) < uint32(bF))
	bG = fX + base.I32_wrap_i64(int64(uint64(j9)>>(uint(f)%64)))
	bH = bG + base.I32_wrap_i64(int64(uint64(ka)>>(uint(f)%64)))
	bI = bH + base.I32_wrap_i64(int64(uint64(kb)>>(uint(f)%64)))
	bJ = bI + base.I32_wrap_i64(int64(uint64(kc)>>(uint(f)%64)))
	bK = bJ + base.I32_wrap_i64(int64(uint64(kd)>>(uint(f)%64)))
	fY = bK + base.I32_wrap_i64(int64(uint64(ke)>>(uint(f)%64)))
	qD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	kf = base.I64_extend_i32_u(fY) + qD*qE
	kg = qB*qC + kf&j
	kh = qz*qA + kg&j
	ki = qx*qy + kh&j
	kj = qv*qw + ki&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(kj)
	qF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	qH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	qJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fZ = base.B2i32(uint32(bG) < uint32(fX)) + base.B2i32(uint32(bH) < uint32(bG)) + base.B2i32(uint32(bI) < uint32(bH)) + base.B2i32(uint32(bJ) < uint32(bI)) + base.B2i32(uint32(bK) < uint32(bJ)) + base.B2i32(uint32(fY) < uint32(bK))
	bL = fZ + base.I32_wrap_i64(int64(uint64(kf)>>(uint(f)%64)))
	bM = bL + base.I32_wrap_i64(int64(uint64(kg)>>(uint(f)%64)))
	bN = bM + base.I32_wrap_i64(int64(uint64(kh)>>(uint(f)%64)))
	bO = bN + base.I32_wrap_i64(int64(uint64(ki)>>(uint(f)%64)))
	f0 = bO + base.I32_wrap_i64(int64(uint64(kj)>>(uint(f)%64)))
	qL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	kk = base.I64_extend_i32_u(f0) + qL*qM
	kl = qJ*qK + kk&j
	km = qH*qI + kl&j
	kn = qF*qG + km&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(kn)
	qN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	f1 = base.B2i32(uint32(bL) < uint32(fZ)) + base.B2i32(uint32(bM) < uint32(bL)) + base.B2i32(uint32(bN) < uint32(bM)) + base.B2i32(uint32(bO) < uint32(bN)) + base.B2i32(uint32(f0) < uint32(bO))
	bP = f1 + base.I32_wrap_i64(int64(uint64(kk)>>(uint(f)%64)))
	bQ = bP + base.I32_wrap_i64(int64(uint64(kl)>>(uint(f)%64)))
	bR = bQ + base.I32_wrap_i64(int64(uint64(km)>>(uint(f)%64)))
	f2 = bR + base.I32_wrap_i64(int64(uint64(kn)>>(uint(f)%64)))
	qR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ko = base.I64_extend_i32_u(f2) + qR*qS
	kp = qP*qQ + ko&j
	kq = qN*qO + kp&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(kq)
	qT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	f3 = base.B2i32(uint32(bP) < uint32(f1)) + base.B2i32(uint32(bQ) < uint32(bP)) + base.B2i32(uint32(bR) < uint32(bQ)) + base.B2i32(uint32(f2) < uint32(bR))
	bS = f3 + base.I32_wrap_i64(int64(uint64(ko)>>(uint(f)%64)))
	bT = bS + base.I32_wrap_i64(int64(uint64(kp)>>(uint(f)%64)))
	f4 = bT + base.I32_wrap_i64(int64(uint64(kq)>>(uint(f)%64)))
	qV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	kr = base.I64_extend_i32_u(f4) + qV*qW
	ks = qT*qU + kr&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(ks)
	f5 = base.B2i32(uint32(bS) < uint32(f3)) + base.B2i32(uint32(bT) < uint32(bS)) + base.B2i32(uint32(f4) < uint32(bT))
	bU = f5 + base.I32_wrap_i64(int64(uint64(kr)>>(uint(f)%64)))
	f6 = bU + base.I32_wrap_i64(int64(uint64(ks)>>(uint(f)%64)))
	qX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	kt = base.I64_extend_i32_u(f6) + qX*qY
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(kt)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(kt)>>(uint(f)%64))) + (base.B2i32(uint32(bU) < uint32(f5)) + base.B2i32(uint32(f6) < uint32(bU)))
	m.StepsLeft = b
	return
t:
	bV = l3 + l4
	bW = l3 + l5
	if bW <= bV {
		goto aa
	}
	ah = bV
	x = l2
	t = bW
	bX = l1
ab:
	if ah <= 0 {
		goto ac
	}
	f7 = l0 + t<<2
	oG = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.StepsLeft = b - 1
	oH = Fn15291(m, l0, x, t, oG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f7))) = oH
	if ah == 1 {
		goto a
	}
	y = ah
	R = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = R + f7
	bY = 4
	bZ = l0 + R
	aj = R + bX
	oI = *(*int32)(unsafe.Add(a, uint32(aj+bY)))
	m.StepsLeft = b - 1
	oJ = Fn15290(m, bZ+bY, x, t, oI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+bY))) = oJ
	if y == 2 {
		goto a
	}
	b0 = 8
	oK = *(*int32)(unsafe.Add(a, uint32(aj+b0)))
	m.StepsLeft = b - 1
	oL = Fn15290(m, bZ+b0, x, t, oK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b0))) = oL
	if uint32(y) < 4 {
		goto a
	}
	b1 = 12
	oM = *(*int32)(unsafe.Add(a, uint32(aj+b1)))
	m.StepsLeft = b - 1
	oN = Fn15290(m, bZ+b1, x, t, oM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b1))) = oN
	if y == 4 {
		goto a
	}
	b2 = 16
	f8 = R + b2
	oO = *(*int32)(unsafe.Add(a, uint32(aj+b2)))
	m.StepsLeft = b - 1
	oP = Fn15290(m, f8+l0, x, t, oO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b2))) = oP
	if 5 < uint32(y) {
		y = y - 4
		R = f8
		goto ad
	}
a:
	f9 = l4 + l5
	if 0 <= f9 {
		goto c
	}
	ga = 0
	gb = ga - f9<<2
	if gb == ga {
		goto c
	}
	gc = 2
	base.MemoryFill(m, l0+l3<<3+l4<<(uint(gc)%32)+l5<<(uint(gc)%32), int32(0), gb)
	m.StepsLeft = b
	return
aa:
	ah = bW
	x = l1
	t = bV
	bX = l2
	goto ab
ac:
	m.StepsLeft = b - 1
	oF = Fn15291(m, l0, x, t, 0)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	aD = l6 + l3<<2
	eU = 0
	if l3 <= eU {
		goto ae
	}
	if 4 <= uint32(l3) {
		goto af
	}
	aF = aD
	aG = l6
	aH = aD
	Z = l3
	aI = eU
ag:
	if Z&1 != 0 {
		goto ah
	}
	iJ = aF
	iK = aG
	iL = aH
	e5 = aI
	iM = Z
ai:
	if Z == 1 {
		e9 = e5
		goto n
	}
	aJ = iJ
	aK = iK
	aL = iL
	e6 = e5
	iN = iM
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aK)))
	iP = iO - e6
	iQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iP - iQ
	e7 = 4
	iR = *(*int32)(unsafe.Add(a, uint32(aK+e7)))
	iS = base.B2i32(uint32(iP) < uint32(iQ)) + base.B2i32(uint32(iO) < uint32(e6))
	iT = iR - iS
	iU = *(*int32)(unsafe.Add(a, uint32(aL+e7)))
	*(*int32)(unsafe.Add(a, uint32(aJ+e7))) = iT - iU
	iV = base.B2i32(uint32(iT) < uint32(iU)) + base.B2i32(uint32(iR) < uint32(iS))
	e8 = 8
	iW = iN - 2
	if iW != 0 {
		aJ = aJ + e8
		aK = aK + e8
		aL = aL + e8
		e6 = iV
		iN = iW
		goto aj
	}
	e9 = iV
n:
	iX = e9
ak:
	i9 = iq - iX
	goto S
o:
	aw = 0
	m.StepsLeft = b - 1
	Fn15376(m, l0, l1, l2, s, aw, aw, eH)
	a = m.M
	b = m.StepsLeft
	eI = l0 + l3<<2
	m.StepsLeft = b - 1
	Fn15376(m, eI, c, d, s, l4, l5, eH)
	a = m.M
	b = m.StepsLeft
	nW = 0
	if l3 <= aw {
		goto al
	}
	if 4 <= uint32(l3) {
		goto am
	}
	eM = l6
	eN = l0
	eO = eI
	eP = l3
	n2 = nW
an:
	n3 = n2
	X = aw
	im = eP
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xB = int64(*(*uint32)(unsafe.Add(a, uint32(eO+X))))
	xC = int64(*(*uint32)(unsafe.Add(a, uint32(eN+X))))
	n4 = xB + (n3 + xC)
	*(*uint32)(unsafe.Add(a, uint32(eM+X))) = uint32(n4)
	fz = int64(uint64(n4) >> 32)
	ay = X + 4
	eQ = im - 1
	if eQ != 0 {
		n3 = fz
		X = ay
		im = eQ
		goto ao
	}
	if uint32(eP) < 4 {
		fA = fz
		goto p
	}
	in = 0
	io = in
	n5 = fz
	Y = in
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = Y + (eM + ay)
	aA = Y + (eO + ay)
	xD = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	aB = Y + (eN + ay)
	xE = int64(*(*uint32)(unsafe.Add(a, uint32(aB))))
	n6 = xD + (n5 + xE)
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(n6)
	aC = 4
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(aA+aC))))
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(aB+aC))))
	a3 = 32
	n7 = xF + (xG + int64(uint64(n6)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(az+aC))) = uint32(n7)
	eR = 8
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(aA+eR))))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(aB+eR))))
	n8 = xH + (xI + int64(uint64(n7)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(az+eR))) = uint32(n8)
	eS = 12
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(aA+eS))))
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(aB+eS))))
	n9 = xJ + (xK + int64(uint64(n8)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(az+eS))) = uint32(n9)
	oa = int64(uint64(n9) >> (uint(a3) % 64))
	ip = io + aC
	if eQ != ip {
		io = ip
		n5 = oa
		Y = Y + 16
		goto ap
	}
	fA = oa
p:
	eT = base.I32_wrap_i64(fA)
aq:
	if ih != 0 {
		iY = eT
		goto L
	}
	iq = eT
	goto k
ar:
	eG = l3 << 2
	if eG != 0 {
		goto as
	}
at:
	eH = l6 + l3<<3
	ih = 1
	goto o
D:
	id = 2
	ie = 0
	ig = l6 + l3<<3
	m.StepsLeft = b - 1
	Fn15376(m, l6+l3<<(uint(id)%32), l6, l6+s<<(uint(id)%32), s, ie, ie, ig)
	a = m.M
	b = m.StepsLeft
	eH = ig
	ih = A
	goto o
z:
	if base.B2i32(l3&2147483646 != 16)|a8 != 0 {
		goto ar
	}
	v = l6 + l3<<2
	w = 0
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(v))) = w
	hd = ak
	goto E
C:
	m.StepsLeft = b - 1
	Fn15375(m, l6, l1, c, q, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15375(m, l6+z, d, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	A = ak
	goto b
B:
	m.StepsLeft = b - 1
	Fn15375(m, l6, l1, c, q, u)
	a = m.M
	b = m.StepsLeft
	gM = 0
	m.StepsLeft = b - 1
	Fn15375(m, l6+z, l2, d, r, gM-l5)
	a = m.M
	b = m.StepsLeft
	A = gM
	goto b
A:
	m.StepsLeft = b - 1
	Fn15375(m, l6, c, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15375(m, l6+z, d, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn15375(m, l6, c, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15375(m, l6+z, l2, d, r, 0-l5)
	a = m.M
	b = m.StepsLeft
	A = ak
	goto b
h:
	if u <= 0 {
		goto q
	}
	gg = 2
	b4 = u<<(uint(gg)%32) + q<<(uint(gg)%32) + l1 - 4
	gh = u + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if oR == 0 {
		goto av
	}
	am = 1
	goto d
v:
	gf = ge + 1
	if gf != 0 {
		b3 = b3 - 4
		ge = gf
		goto u
	}
	goto h
q:
	if q == 0 {
		al = S
		goto f
	}
	gj = (q - 1) << 2
	gk = *(*int32)(unsafe.Add(a, uint32(l1+gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(c+gj)))
	if gk != gl {
		goto aw
	}
	if q < 2 {
		al = S
		goto f
	}
	gn = q<<2 - 8
	gp = q - 1
	b5 = l1 + gn
	b6 = c + gn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b5)))
	gr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if gq == gr {
		goto ay
	}
	if uint32(gr) < uint32(gq) {
		goto az
	}
	gu = -1
aA:
	al = gu
f:
	am = al
	goto d
av:
	gi = gh - 1
	if 2 <= gi {
		b4 = b4 - 4
		gh = gi
		goto au
	}
	goto q
aw:
	if uint32(gl) < uint32(gk) {
		goto aB
	}
	gm = -1
aC:
	am = gm
	goto d
aB:
	gm = 1
	goto aC
ay:
	gs = 4
	gt = gp - 1
	if 0 < gt {
		gp = gt
		b5 = b5 - gs
		b6 = b6 - gs
		goto ax
	}
	al = S
	goto f
az:
	gu = 1
	goto aA
i:
	if l5 <= 0 {
		goto r
	}
	gy = 2
	b8 = l5<<(uint(gy)%32) + r<<(uint(gy)%32) + d - 4
	gz = l5 + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if oT == 0 {
		goto aE
	}
	ap = 1
	goto e
x:
	gx = gw + 1
	if gx != 0 {
		b7 = b7 - 4
		gw = gx
		goto w
	}
	goto i
r:
	if r == 0 {
		ao = an
		goto g
	}
	gB = (r - 1) << 2
	gC = *(*int32)(unsafe.Add(a, uint32(d+gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(l2+gB)))
	if gC != gD {
		goto aF
	}
	if r < 2 {
		ao = an
		goto g
	}
	gF = r<<2 - 8
	gG = r - 1
	b9 = d + gF
	ca = l2 + gF
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b9)))
	gI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gH == gI {
		goto aH
	}
	if uint32(gI) < uint32(gH) {
		goto aI
	}
	gL = -1
aJ:
	ao = gL
g:
	ap = ao
	goto e
aE:
	gA = gz - 1
	if 2 <= gA {
		b8 = b8 - 4
		gz = gA
		goto aD
	}
	goto r
aF:
	if uint32(gD) < uint32(gC) {
		goto aK
	}
	gE = -1
aL:
	ap = gE
	goto e
aK:
	gE = 1
	goto aL
aH:
	gJ = 4
	gK = gG - 1
	if 0 < gK {
		gG = gK
		b9 = b9 - gJ
		ca = ca - gJ
		goto aG
	}
	ao = an
	goto g
aI:
	gL = 1
	goto aJ
F:
	eF = 0
	goto K
G:
	B = l6
	C = l0
	D = o
	h5 = l3
	nI = nH
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	xc = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	nJ = xb + (nI + xc)
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(nJ)
	T = 4
	xd = int64(*(*uint32)(unsafe.Add(a, uint32(D+T))))
	xe = int64(*(*uint32)(unsafe.Add(a, uint32(C+T))))
	a0 = 32
	nK = xd + xe + int64(uint64(nJ)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(B+T))) = uint32(nK)
	ev = 8
	xf = int64(*(*uint32)(unsafe.Add(a, uint32(D+ev))))
	xg = int64(*(*uint32)(unsafe.Add(a, uint32(C+ev))))
	nL = xf + xg + int64(uint64(nK)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(B+ev))) = uint32(nL)
	ew = 12
	xh = int64(*(*uint32)(unsafe.Add(a, uint32(D+ew))))
	xi = int64(*(*uint32)(unsafe.Add(a, uint32(C+ew))))
	nM = xh + xi + int64(uint64(nL)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(B+ew))) = uint32(nM)
	fv = int64(uint64(nM) >> (uint(a0) % 64))
	ex = 16
	h6 = B + ex
	h7 = D + ex
	h8 = C + ex
	aq = h5 - T
	if uint32(T) <= uint32(aq) {
		B = h6
		C = h8
		D = h7
		h5 = aq
		nI = fv
		goto aM
	}
	if aq == 0 {
		fx = fv
		goto j
	}
	ey = h6
	ez = h8
	eA = h7
	eB = aq
	nN = fv
	goto H
as:
	base.MemoryFill(m, l6+eG, int32(0), eG)
	goto at
al:
	eT = 0
	goto aq
am:
	E = l6
	F = l0
	G = eI
	ii = l3
	nX = nW
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xt = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	xu = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	nY = xt + (nX + xu)
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(nY)
	W = 4
	xv = int64(*(*uint32)(unsafe.Add(a, uint32(G+W))))
	xw = int64(*(*uint32)(unsafe.Add(a, uint32(F+W))))
	a2 = 32
	nZ = xv + xw + int64(uint64(nY)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(E+W))) = uint32(nZ)
	eJ = 8
	xx = int64(*(*uint32)(unsafe.Add(a, uint32(G+eJ))))
	xy = int64(*(*uint32)(unsafe.Add(a, uint32(F+eJ))))
	n0 = xx + xy + int64(uint64(nZ)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(E+eJ))) = uint32(n0)
	eK = 12
	xz = int64(*(*uint32)(unsafe.Add(a, uint32(G+eK))))
	xA = int64(*(*uint32)(unsafe.Add(a, uint32(F+eK))))
	n1 = xz + xA + int64(uint64(n0)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(E+eK))) = uint32(n1)
	fy = int64(uint64(n1) >> (uint(a2) % 64))
	eL = 16
	ij = E + eL
	ik = G + eL
	il = F + eL
	ax = ii - W
	if uint32(W) <= uint32(ax) {
		E = ij
		F = il
		G = ik
		ii = ax
		nX = fy
		goto aN
	}
	if ax == 0 {
		fA = fy
		goto p
	}
	eM = ij
	eN = il
	eO = ik
	eP = ax
	n2 = fy
	goto an
ae:
	iX = 0
	goto ak
af:
	H = aD
	I = l6
	J = aD
	ir = l3
	eV = eU
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(I)))
	it = is - eV
	iu = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(H))) = it - iu
	iv = 4
	iw = *(*int32)(unsafe.Add(a, uint32(I+iv)))
	if uint32(is) < uint32(eV) {
		goto aP
	}
	ix = 0
aQ:
	eW = iw + (ix - base.B2i32(uint32(it) < uint32(iu)))
	eX = 4
	iy = *(*int32)(unsafe.Add(a, uint32(J+eX)))
	*(*int32)(unsafe.Add(a, uint32(H+iv))) = eW - iy
	eY = 8
	iz = *(*int32)(unsafe.Add(a, uint32(I+eY)))
	eZ = iz - base.B2i32(uint32(eW) < uint32(iy)) - base.B2i32(uint32(iw) < uint32(eW))
	iA = *(*int32)(unsafe.Add(a, uint32(J+eY)))
	*(*int32)(unsafe.Add(a, uint32(H+eY))) = eZ - iA
	e0 = 12
	iB = *(*int32)(unsafe.Add(a, uint32(I+e0)))
	e1 = iB - base.B2i32(uint32(eZ) < uint32(iA)) - base.B2i32(uint32(iz) < uint32(eZ))
	iC = *(*int32)(unsafe.Add(a, uint32(J+e0)))
	*(*int32)(unsafe.Add(a, uint32(H+e0))) = e1 - iC
	e2 = base.B2i32(uint32(iB) < uint32(e1)) + base.B2i32(uint32(e1) < uint32(iC))
	e3 = 16
	iD = H + e3
	iE = J + e3
	iF = I + e3
	aE = ir - eX
	if uint32(eX) <= uint32(aE) {
		H = iD
		I = iF
		J = iE
		ir = aE
		eV = e2
		goto aO
	}
	if aE == 0 {
		e9 = e2
		goto n
	}
	aF = iD
	aG = iF
	aH = iE
	Z = aE
	aI = e2
	goto ag
aP:
	ix = -1
	goto aQ
ah:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	iH = iG - aI
	iI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = iH - iI
	e4 = 4
	iJ = aF + e4
	iK = aG + e4
	iL = aH + e4
	e5 = base.B2i32(uint32(iH) < uint32(iI)) + base.B2i32(uint32(iG) < uint32(aI))
	iM = Z - 1
	goto ai
M:
	i8 = 0
	goto R
N:
	K = aM
	L = aM
	N = l6
	i0 = l3
	oc = ob
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	od = xL + (oc + xM)
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(od)
	aa = 4
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(N+aa))))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(L+aa))))
	a4 = 32
	oe = xN + xO + int64(uint64(od)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+aa))) = uint32(oe)
	fa = 8
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(N+fa))))
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(L+fa))))
	of = xP + xQ + int64(uint64(oe)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+fa))) = uint32(of)
	fb = 12
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(N+fb))))
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(L+fb))))
	og = xR + xS + int64(uint64(of)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+fb))) = uint32(og)
	fB = int64(uint64(og) >> (uint(a4) % 64))
	fc = 16
	i1 = K + fc
	i2 = N + fc
	i3 = L + fc
	aN = i0 - aa
	if uint32(aa) <= uint32(aN) {
		K = i1
		L = i3
		N = i2
		i0 = aN
		oc = fB
		goto aR
	}
	if aN == 0 {
		fD = fB
		goto l
	}
	fd = i1
	fe = i3
	ff = i2
	fg = aN
	oh = fB
	goto O
T:
	jm = 0
	goto Y
U:
	O = ad
	P = ad
	Q = jc
	je = l3
	or = oq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x3 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	os = x3 + (or + x4)
	*(*uint32)(unsafe.Add(a, uint32(O))) = uint32(os)
	ae = 4
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ae))))
	x6 = int64(*(*uint32)(unsafe.Add(a, uint32(P+ae))))
	a6 = 32
	ot = x5 + x6 + int64(uint64(os)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+ae))) = uint32(ot)
	fl = 8
	x7 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+fl))))
	x8 = int64(*(*uint32)(unsafe.Add(a, uint32(P+fl))))
	ou = x7 + x8 + int64(uint64(ot)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+fl))) = uint32(ou)
	fm = 12
	x9 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+fm))))
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(P+fm))))
	ov = x9 + ya + int64(uint64(ou)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+fm))) = uint32(ov)
	fE = int64(uint64(ov) >> (uint(a6) % 64))
	fn = 16
	jf = O + fn
	jg = Q + fn
	jh = P + fn
	aT = je - ae
	if uint32(ae) <= uint32(aT) {
		O = jf
		P = jh
		Q = jg
		je = aT
		or = fE
		goto aS
	}
	if aT == 0 {
		fG = fE
		goto m
	}
	fo = jf
	fp = jh
	fq = jg
	fr = aT
	ow = fE
	goto V
}
func Fn16005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, e, G, H, w, I, x, J, K, L, N, y, z int32
	var f, A, g, l, n, b, h, c, i, u, d, B, v, o, p, C int64
	var O, j, P, k, Q, q, R, r, S, T, s, aq, U, D, E, V int64
	var W, X, Y, Z, aa, ab, ar, ac, ad, t, as, ae, af, at, ag, ah int64
	var ai, au, aj, ak, al, av, aw, am, an, ax, ao, ap, ay, az int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 1
	f = base.I64_extend_i32_s(F << (uint(e) % 32))
	A = base.I64_extend_i32_s(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = base.I64_extend_i32_s(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = base.I64_extend_i32_s(H << (uint(e) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = base.I64_extend_i32_s(w << (uint(e) % 32))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = base.I64_extend_i32_s(I << (uint(e) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = base.I64_extend_i32_s(x)
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.I64_extend_i32_s(J << (uint(e) % 32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = 19
	i = base.I64_extend_i32_s(K * L)
	u = base.I64_extend_i32_s(K)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = 38
	d = base.I64_extend_i32_s(N * y)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = base.I64_extend_i32_s(z << (uint(e) % 32))
	v = base.I64_extend_i32_s(w)
	o = base.I64_extend_i32_s(H)
	p = base.I64_extend_i32_s(z * y)
	C = base.I64_extend_i32_s(z)
	O = b*f + o*o + c*g + p*C + i*base.I64_extend_i32_s(x<<(uint(e)%32)) + d*n
	j = 33554432
	P = O + j
	k = 26
	Q = b*g + l*A + v*c + i*B + d*h + P>>(uint(k)%64)
	q = 16777216
	R = Q + q
	r = 25
	S = f*A + g*l + n*b + h*c + i*u + d*B + R>>(uint(r)%64)
	T = S + j
	s = 4227858432
	aq = S - T&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aq)
	U = base.I64_extend_i32_s(I)
	D = base.I64_extend_i32_s(x * L)
	E = base.I64_extend_i32_s(G << (uint(e) % 32))
	V = base.I64_extend_i32_s(J)
	W = base.I64_extend_i32_s(w*y)*v + V*V + D*E + f*p + i*l + b*d
	X = W + j
	Y = n*D + c*U + g*p + i*f + d*o + X>>(uint(k)%64)
	Z = Y + q
	aa = c*o + b*U + D*h + n*p + i*E + d*f + Z>>(uint(r)%64)
	ab = aa + j
	ar = aa - ab&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(ar)
	ac = l*v + g*f + b*h + c*C + d*u + T>>(uint(k)%64)
	ad = ac + q
	t = 4261412864
	as = ac - ad&t
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(as)
	ae = c*A + b*o + h*p + i*n + d*g + ab>>(uint(k)%64)
	af = ae + q
	at = ae - af&t
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(at)
	ag = base.I64_extend_i32_s(N)
	ah = h*l + g*g + f*n + b*B + c*u + d*ag + ad>>(uint(r)%64)
	ai = ah + j
	au = ah - ai&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(au)
	aj = -67108864
	ak = O - P&aj + af>>(uint(r)%64)
	al = ak + j
	av = Q - R&t + int64(uint64(al)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(av)
	aw = ak - al&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(aw)
	am = f*h + v*E + l*C + b*u + c*ag + ai>>(uint(k)%64)
	an = am + q
	ax = am - an&t
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(ax)
	ao = W - X&aj + an>>(uint(r)%64)*19
	ap = ao + j
	ay = Y - Z&t + int64(uint64(ap)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ay)
	az = ao - ap&s
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(az)
	return
}
func Fn17303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bc, cJ, t, bd, cK, be, bf, J, v, K, L, bg, bh, N, bi, bj int32
	var bk, bl, bm, bn, cL, g, i, cM, cN, j, O, cO, P, Q, bo, cP int32
	var bp, bq, br, R, S, cQ, T, bs, U, V, bt, cR, W, X, cS, cT int32
	var k, cU, cV, l, Y, cW, Z, aa, bu, cX, bv, bw, bx, ab, ac, cY int32
	var ad, by, ae, af, bz, cZ, ag, ah, bA, bB, ai, w, aj, ak, bC, bD int32
	var al, bE, bF, bG, bH, bI, bJ, c0, d, c1, c2, n, am, c3, an, ao int32
	var bK, c4, bL, bM, bN, ap, aq, c5, ar, bO, as, at, bP, c6, au, c7 int32
	var c8, bQ, c9, da, db, o, av, dc, aw, ax, bR, dd, bS, bT, bU, ay int32
	var az, de, aA, bV, aB, aC, bW, df, aD, x, dg, dh, di, bX, dj, bY int32
	var bZ, aE, y, aF, aG, b0, b1, aH, b2, b3, b4, b5, b6, b7, dk, p int32
	var dl, dm, q, aI, dn, aJ, aK, b8, do, b9, ca, cb, aL, aM, dp, aN int32
	var cc, aO, aP, cd, dq, aQ, h, dr, ds, f, aR, dt, du, aS, aT, ce int32
	var dv, cf, cg, ch, aU, aV, dw, aW, ci, z, e, dx, dy, r, dz, dA int32
	var dB, s, aX, dC, aY, aZ, cj, dD, ck, cl, cm, a0, a1, dE, a2, cn int32
	var a3, a4, co, dF, a5, A, dG, dH, cp, dI, dJ, a6, dK, dL, cq, dM int32
	var cr, dN, dO, dP, cs, dQ, ct, dR, cu, cv, dS, u, a7, a8, cw, cx int32
	var B, a9, dT, cy, dU, ba, dV, dW, cz, dX, cA, cB, dY, cC, dZ, bb int32
	var cD, cE, d0, cF, d1, cG, d2, d3, d4, cH, d5, c int32
	var cI, C, D, E, F, G, H, I int64
	_, _, _, _, _, _, _ = cM, cU, c1, da, dl, dr, dA
	bc = 0
	cJ = m.G0
	t = cJ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = bc
	cI = 0
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = cI
	*(*int64)(unsafe.Add(b, uint32(l1))) = cI
	bd = 1
	if l0 == bc {
		c = bd
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch cK {
	case 0, 10:
		c = bd
		goto b
	default:
	}
	be = 8948799
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bf == 0 {
		goto q
	}
	J = l0 + 1
	v = be
	K = 9
	L = bf
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = 0
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(K == bg)|(base.B2i32(L != bh)|base.B2i32(bh == bg)) != 0 {
		bk = v
		bl = L
		goto s
	}
	N = 1
	bi = v + N
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bj != 0 {
		J = J + N
		v = bi
		K = K - N
		L = bj
		goto r
	}
	bk = bi
	bl = 0
s:
	bm = bk
	bn = bl
t:
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if bn-cL == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, cF, 8881732)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 107, cG, cG)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = cF
b:
	m.G0 = t + 16
	m.StepsLeft = a
	return c
v:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8881732)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 105, cH, cH)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	c = g
	goto b
q:
	bm = be
	bn = 0
	goto t
u:
	g = 0
	i = l0 + 10
	cM = 9104216
	cN = m.G0
	j = cN - 32
	C = 0
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(j))) = C
	O = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	if O == g {
		goto w
	}
	cO = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if cO != 0 {
		goto x
	}
	V = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = V + 1
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(i+V))))
	if cR == O {
		V = bt
		goto y
	}
	W = bt - 1
e:
	X = W + i
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cS != 52 {
		c = g
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(X)+1)))
	if cT != 44 {
		c = g
		goto b
	}
	k = X + 2
	cU = 9104216
	cV = m.G0
	l = cV - 32
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l))) = D
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	if Y == 0 {
		goto z
	}
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if cW != 0 {
		goto A
	}
	af = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = af + 1
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(k+af))))
	if cZ == Y {
		af = bz
		goto B
	}
	ag = bz - 1
f:
	ah = ag + k
	bA = 8918933
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bB == 0 {
		goto C
	}
	ai = ah + 1
	w = bA
	aj = 8
	ak = bB
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 0
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if base.B2i32(aj == bC)|(base.B2i32(ak != bD)|base.B2i32(bD == bC)) != 0 {
		bG = w
		bH = ak
		goto E
	}
	al = 1
	bE = w + al
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if bF != 0 {
		ai = ai + al
		w = bE
		aj = aj - al
		ak = bF
		goto D
	}
	bG = bE
	bH = 0
E:
	bI = bG
	bJ = bH
F:
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if bJ-c0 == 0 {
		goto G
	}
H:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8881732)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 106, bQ, bQ)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	c = g
	goto b
w:
	W = 0
	goto e
x:
	P = 9104217
	Q = O
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = j + int32(uint32(Q)>>3)&28
	cP = *(*int32)(unsafe.Add(b, uint32(bo)))
	bp = 1
	*(*int32)(unsafe.Add(b, uint32(bo))) = int32(int64(cP) | int64(bp<<(uint(Q)%32)))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bq != 0 {
		P = P + bp
		Q = bq
		goto I
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if br == 0 {
		U = i
		goto g
	}
	R = i
	S = br
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(j+int32(uint32(S)>>3)&28)))
	if int32(uint32(cQ)>>(uint(S)%32))&1 == 0 {
		U = R
		goto g
	}
	T = R + 1
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bs != 0 {
		R = T
		S = bs
		goto J
	}
	U = T
g:
	W = U - i
	goto e
K:
	da = 9061892
	db = m.G0
	o = db - 32
	F = 0
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+16)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(o))) = F
	av = int32(*(*uint8)(unsafe.Add(b, _consts[158])))
	if av == 0 {
		goto L
	}
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	if dc != 0 {
		goto M
	}
	aC = 0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = aC + 1
	df = int32(*(*uint8)(unsafe.Add(b, uint32(d+aC))))
	if df == av {
		aC = bW
		goto N
	}
	aD = bW - 1
h:
	x = aD + d
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if dg != 10 {
		goto O
	}
	bY = 8948508
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(x+1))))
	if bZ == 0 {
		goto P
	}
	aE = x + 2
	y = bY
	aF = 8
	aG = bZ
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = 0
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(aF == b0)|(base.B2i32(aG != b1)|base.B2i32(b1 == b0)) != 0 {
		b4 = y
		b5 = aG
		goto R
	}
	aH = 1
	b2 = y + aH
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if b3 != 0 {
		aE = aE + aH
		y = b2
		aF = aF - aH
		aG = b3
		goto Q
	}
	b4 = b2
	b5 = 0
R:
	b6 = b4
	b7 = b5
S:
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if b7-dk != 0 {
		goto v
	}
	p = x + 10
	dl = 9104216
	dm = m.G0
	q = dm - 32
	G = 0
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+16)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(q))) = G
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	if aI == 0 {
		goto T
	}
	dn = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if dn != 0 {
		goto U
	}
	aP = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = aP + 1
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(p+aP))))
	if dq == aI {
		aP = cd
		goto V
	}
	aQ = cd - 1
i:
	h = aQ + p
	dr = 9004692
	ds = m.G0
	f = ds - 32
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(b, _consts[160])))
	if aR != 0 {
		goto W
	}
X:
	m.StepsLeft = a - 1
	du = Fn26275(m, h, base.I32_extend8_s(aR))
	b = m.M
	a = m.StepsLeft
	z = du
c:
	m.G0 = f + 32
	e = z - h + h
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	dy = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dy)
	m.StepsLeft = a - 1
	r = Fn16535(m, h)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dx)
	dA = 9104216
	dB = m.G0
	s = dB - 32
	I = 0
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+16)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(s))) = I
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	if aX == 0 {
		goto Y
	}
	dC = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if dC != 0 {
		goto Z
	}
	a4 = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	co = a4 + 1
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(e+a4))))
	if dF == aX {
		a4 = co
		goto aa
	}
	a5 = co - 1
j:
	A = a5 + e
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = A
	if r == 0 {
		goto ab
	}
	if r == 0 {
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(r)+12))
	a6 = dJ
ad:
	if 0 < a6 {
		goto ae
	}
	if a6 != 0 {
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if dO != 44 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, cs, 8881732)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 130, ct, ct)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	c = cs
	goto b
z:
	ag = 0
	goto f
A:
	Z = 9104217
	aa = Y
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = l + int32(uint32(aa)>>3)&28
	cX = *(*int32)(unsafe.Add(b, uint32(bu)))
	bv = 1
	*(*int32)(unsafe.Add(b, uint32(bu))) = int32(int64(cX) | int64(bv<<(uint(aa)%32)))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bw != 0 {
		Z = Z + bv
		aa = bw
		goto af
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bx == 0 {
		ae = k
		goto k
	}
	ab = k
	ac = bx
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = *(*int32)(unsafe.Add(b, uint32(l+int32(uint32(ac)>>3)&28)))
	if int32(uint32(cY)>>(uint(ac)%32))&1 == 0 {
		ae = ab
		goto k
	}
	ad = ab + 1
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if by != 0 {
		ab = ad
		ac = by
		goto ag
	}
	ae = ad
k:
	ag = ae - k
	goto f
C:
	bI = bA
	bJ = 0
	goto F
G:
	d = ah + 9
	c1 = 9104134
	c2 = m.G0
	n = c2 - 32
	E = 0
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(n))) = E
	am = int32(*(*uint8)(unsafe.Add(b, _consts[161])))
	if am == 0 {
		goto ah
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[162])))
	if c3 != 0 {
		goto ai
	}
	at = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = at + 1
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(d+at))))
	if c6 == am {
		at = bP
		goto aj
	}
	au = bP - 1
l:
	if au != 0 {
		goto K
	}
	goto H
ah:
	au = 0
	goto l
ai:
	an = 9104135
	ao = am
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = n + int32(uint32(ao)>>3)&28
	c4 = *(*int32)(unsafe.Add(b, uint32(bK)))
	bL = 1
	*(*int32)(unsafe.Add(b, uint32(bK))) = int32(int64(c4) | int64(bL<<(uint(ao)%32)))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bM != 0 {
		an = an + bL
		ao = bM
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bN == 0 {
		as = d
		goto m
	}
	ap = d
	aq = bN
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(n+int32(uint32(aq)>>3)&28)))
	if int32(uint32(c5)>>(uint(aq)%32))&1 == 0 {
		as = ap
		goto m
	}
	ar = ap + 1
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bO != 0 {
		ap = ar
		aq = bO
		goto al
	}
	as = ar
m:
	au = as - d
	goto l
a:
	m.StepsLeft = a
	return 0
L:
	aD = 0
	goto h
M:
	aw = 9061893
	ax = av
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = o + int32(uint32(ax)>>3)&28
	dd = *(*int32)(unsafe.Add(b, uint32(bR)))
	bS = 1
	*(*int32)(unsafe.Add(b, uint32(bR))) = int32(int64(dd) | int64(bS<<(uint(ax)%32)))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if bT != 0 {
		aw = aw + bS
		ax = bT
		goto am
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bU == 0 {
		aB = d
		goto n
	}
	ay = d
	az = bU
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	de = *(*int32)(unsafe.Add(b, uint32(o+int32(uint32(az)>>3)&28)))
	if int32(uint32(de)>>(uint(az)%32))&1 == 0 {
		aB = ay
		goto n
	}
	aA = ay + 1
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if bV != 0 {
		ay = aA
		az = bV
		goto an
	}
	aB = aA
n:
	aD = aB - d
	goto h
O:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8881732)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bX = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 112, bX, bX)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	c = g
	goto b
P:
	b6 = bY
	b7 = 0
	goto S
T:
	aQ = 0
	goto i
U:
	aJ = 9104217
	aK = aI
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = q + int32(uint32(aK)>>3)&28
	do = *(*int32)(unsafe.Add(b, uint32(b8)))
	b9 = 1
	*(*int32)(unsafe.Add(b, uint32(b8))) = int32(int64(do) | int64(b9<<(uint(aK)%32)))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if ca != 0 {
		aJ = aJ + b9
		aK = ca
		goto ao
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if cb == 0 {
		aO = p
		goto o
	}
	aL = p
	aM = cb
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dp = *(*int32)(unsafe.Add(b, uint32(q+int32(uint32(aM)>>3)&28)))
	if int32(uint32(dp)>>(uint(aM)%32))&1 == 0 {
		aO = aL
		goto o
	}
	aN = aL + 1
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if cc != 0 {
		aL = aN
		aM = cc
		goto ap
	}
	aO = aN
o:
	aQ = aO - p
	goto i
aq:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(b, uint32(f))) = H
	aS = 9004693
	aT = aR
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = f + int32(uint32(aT)>>3)&28
	dv = *(*int32)(unsafe.Add(b, uint32(ce)))
	cf = 1
	*(*int32)(unsafe.Add(b, uint32(ce))) = int32(int64(dv) | int64(cf<<(uint(aT)%32)))
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if cg != 0 {
		aS = aS + cf
		aT = cg
		goto ar
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ch == 0 {
		z = h
		goto c
	}
	aU = h
	aV = ch
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dw = *(*int32)(unsafe.Add(b, uint32(f+int32(uint32(aV)>>3)&28)))
	if int32(uint32(dw)>>(uint(aV)%32))&1 != 0 {
		z = aU
		goto c
	}
	aW = aU + 1
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if ci != 0 {
		aU = aW
		aV = ci
		goto as
	}
	z = aW
	goto c
W:
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if dt != 0 {
		goto aq
	}
	goto X
Y:
	a5 = 0
	goto j
Z:
	aY = 9104217
	aZ = aX
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = s + int32(uint32(aZ)>>3)&28
	dD = *(*int32)(unsafe.Add(b, uint32(cj)))
	ck = 1
	*(*int32)(unsafe.Add(b, uint32(cj))) = int32(int64(dD) | int64(ck<<(uint(aZ)%32)))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cl != 0 {
		aY = aY + ck
		aZ = cl
		goto at
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cm == 0 {
		a3 = e
		goto p
	}
	a0 = e
	a1 = cm
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = *(*int32)(unsafe.Add(b, uint32(s+int32(uint32(a1)>>3)&28)))
	if int32(uint32(dE)>>(uint(a1)%32))&1 == 0 {
		a3 = a0
		goto p
	}
	a2 = a0 + 1
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cn != 0 {
		a0 = a2
		a1 = cn
		goto au
	}
	a3 = a2
p:
	a5 = a3 - e
	goto j
ab:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8881732)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cp = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 114, cp, cp)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = g
	goto b
d:
	cu = t + 12
	cv = l1 + 4
	if r == 0 {
		goto av
	}
	dS = *(*int32)(unsafe.Add(b, uint32(r)+12))
	u = dS
aw:
	a7 = *(*int32)(unsafe.Add(b, uint32(cu)))
	if 0 < u {
		goto ax
	}
	cD = a7
ay:
	*(*int32)(unsafe.Add(b, uint32(cu))) = cD
	cE = 1
az:
	c = cE
	goto b
ac:
	a6 = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = A + 1
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if dK == 44 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, cq, 8881732)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 129, cr, cr)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	c = cq
	goto b
av:
	u = 0
	goto aw
ax:
	if u != 0 {
		goto aA
	}
aB:
	a8 = 1
	cw = u << (uint(a8) % 32)
	if cw <= a8 {
		goto aC
	}
	cx = cw
aD:
	B = 0
	a9 = 0
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(B+a7))))
	cy = (dT - 48) & 255
	if uint32(cy) <= 54 {
		goto aF
	}
	ba = -1
aG:
	if ba < 0 {
		goto aH
	}
	cA = 1
	cB = cv + int32(uint32(B)>>(uint(cA)%32))
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(cB))))
	cC = 4
	dZ = int32(int64(dY) | int64(ba<<(uint((a9^-1)&cC)%32)))
	*(*uint8)(unsafe.Add(b, uint32(cB))) = uint8(dZ)
	bb = B + cA
	if cx != bb {
		B = bb
		a9 = a9 + cC
		goto aE
	}
	cD = bb + a7
	goto ay
aA:
	base.MemoryFill(m, cv, int32(0), u)
	goto aB
aC:
	cx = a8
	goto aD
aF:
	dU = *(*int32)(unsafe.Add(b, uint32(cy<<2)+uint32(_consts[164])))
	ba = dU
	goto aG
aH:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8419412)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cz = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 103, cz, cz)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cE = 0
	goto az
}
func Fn17304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, h, t, u, v, w, x, f, y, i, z, j, A, g, B int32
	var k, l, C, D, d, E, F, G, H, n, I, J, o, p, K, L int32
	var N, O, P, q, Q, r, R, S, T, e int32
	s = m.G0
	c = s - 1104
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = h
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	w = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 1024, 0, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
f:
	if f < 0 {
		goto g
	}
	g = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = l0 + 4
	l = c + 1024
	m.StepsLeft = a - 1
	C = Fn17298(m, B, k, c, f, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn16336(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	G = Fn16353(m, d, F, l, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	n = c + 1100
	m.StepsLeft = a - 1
	I = Fn16346(m, d, l1, n, l1, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+1100))
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	m.StepsLeft = a - 1
	p = Fn16350(m, d, l1+o, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	N = *(*int32)(unsafe.Add(b, uint32(c)+1100))
	*(*int32)(unsafe.Add(b, uint32(l2))) = L + N
	r = p
h:
	m.StepsLeft = a - 1
	Fn16337(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, c+1024, 64)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = r
b:
	m.G0 = c + 1104
	m.StepsLeft = a
	return e
d:
	e = 1
	goto b
e:
	m.StepsLeft = a - 1
	u = Fn17299(m, c, 1024, 0, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		f = u
		goto f
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, i, 8560429)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 104, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = i
	goto b
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8560429)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 101, q, q)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = g
	goto h
}
func Fn17623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, o, k, a2, a3, a4, ab, a5, p, l, r, C, D, E, a6, ac int32
	var a7, F, u, ad, ae, af, G, ag, ah, H, I, ai, aj, J, K, ak int32
	var L, N, al, O, P, am, an, ao, ap, aq, ar, as, at, a8, Q, au int32
	var av, R, aw, S, T, ax, U, V, ay, W, X, az, aA, v, a9, ba int32
	var aB, aC, bb, aD, n, q, bc, bd, aE, be, w, aF, aG, c, aH, x int32
	var bf, bg, bh, bi, e, d, bj, bk, bl, bm, bn, bo, bp, bq, br, aI int32
	var aJ, bs, bt, aK, bu, bv, aL, aM, bw, bx, aN, Y, aO, y, s, by int32
	var z, bz, bA, aP, aQ, bB, bC, bD, aR, aS, bE, bF, bG, aT, aU, bH int32
	var bI, bJ, A, aV, aW, aX, Z, B, bK, bL, bM, aa, aY, bN, bO, aZ int32
	var bP, bQ, bR, a0, bS, t, a1, f, g, h, i, bT, bU int32
	j = 0
	o = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	k = Fn16400(m, l3)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if k <= 0 {
		t = o
		goto c
	}
	switch o + 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		p = o
		l = k
		goto d
	}
	if -5 < o {
		goto j
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8987104)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn16181(m, 4, 136, ab, ab)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	t = o
c:
	a1 = 0
	f = a1
	g = t
	h = a1
	i = j
b:
	m.StepsLeft = a - 1
	Fn16237(m, f)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17009(m, h, g, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	C = 0
	D = *(*int32)(unsafe.Add(b, uint32(r)+4))
	E = D - 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(r)+16)))
	if a6&4 != 0 {
		goto k
	}
	if D == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(r)))
	Q = *(*int32)(unsafe.Add(b, uint32(a8+E<<2)))
	au = 0
	av = 16
	R = int32(uint32(Q) >> (uint(av) % 32))
	if R != 0 {
		goto m
	}
	aw = au
n:
	if R != 0 {
		goto o
	}
	S = Q
p:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto q
	}
	ax = 0
r:
	if T != 0 {
		goto s
	}
	U = S
t:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto u
	}
	ay = 0
v:
	if V != 0 {
		goto w
	}
	W = U
x:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto y
	}
	az = 0
z:
	if X != 0 {
		goto A
	}
	aA = W
B:
	v = E<<5 | base.B2i32(Q != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
e:
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	ba = Fn15305(m, a9)
	b = m.M
	a = m.StepsLeft
	aB = base.I32_div_s(ba+7, int32(8))
	aC = v & 7
	if aC == 1 {
		goto C
	}
	n = l1
	q = aB
D:
	if q < k+2 {
		goto E
	}
	w = q - k - 2
	if l == -3 {
		goto F
	}
	if w < l {
		goto G
	}
	c = l
H:
	aH = 0
	if c <= aH {
		e = aH
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn17003(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if x == 0 {
		t = c
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	bh = Fn17462(m, bg, x, c, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		e = x
		goto f
	}
	f = 0
	g = c
	h = x
	i = j
	goto b
i:
	p = -1
	l = -3
	goto d
h:
	p = k
	l = -3
	goto d
j:
	p = -1
	l = o
	goto d
k:
	ac = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if 0 < ac {
		goto I
	}
	as = C
J:
	if D != 0 {
		goto K
	}
	at = 0
L:
	v = at
	goto e
I:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)))
	F = a7
	u = E
	ad = C
	ae = ac
	af = C
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto N
	}
	G = -1
O:
	ag = 0
	ah = 16
	H = *(*int32)(unsafe.Add(b, uint32(F)))
	I = int32(uint32(H) >> (uint(ah) % 32))
	if I != 0 {
		goto P
	}
	ai = ag
Q:
	aj = 0
	if I != 0 {
		goto R
	}
	J = H
S:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto T
	}
	ak = aj
U:
	if K != 0 {
		goto V
	}
	L = J
W:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto X
	}
	al = 0
Y:
	if N != 0 {
		goto Z
	}
	O = L
aa:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto ab
	}
	am = 0
ac:
	if P != 0 {
		goto ad
	}
	an = O
ae:
	if u != 0 {
		goto af
	}
	ao = ai | base.B2i32(H != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ag:
	ap = (G^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		F = F + 4
		u = u - aq
		ad = ap
		ae = ar
		af = G
		goto M
	}
	as = ap
	goto J
N:
	G = af
	goto O
P:
	ai = ah
	goto Q
R:
	J = I
	goto S
T:
	ak = 8
	goto U
V:
	L = K
	goto W
X:
	al = 4
	goto Y
Z:
	O = N
	goto aa
ab:
	am = 2
	goto ac
ad:
	an = P
	goto ae
af:
	ao = ag
	goto ag
K:
	at = as
	goto L
l:
	v = 0
	goto e
m:
	aw = av
	goto n
o:
	S = R
	goto p
q:
	ax = 8
	goto r
s:
	U = T
	goto t
u:
	ay = 4
	goto v
w:
	W = V
	goto x
y:
	az = 2
	goto z
A:
	aA = X
	goto B
C:
	bb = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(bb)
	aD = 1
	n = l1 + aD
	q = aB - aD
	goto D
E:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8987104)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn16181(m, 4, 110, aE, aE)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = l
	goto c
G:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8987104)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a0 = 0
	m.StepsLeft = a - 1
	Fn16181(m, 4, 110, a0, a0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = l
	goto c
F:
	if w < p {
		goto ah
	}
	aF = p
ai:
	if p < 0 {
		goto aj
	}
	aG = aF
ak:
	c = aG
	goto H
ah:
	aF = w
	goto ai
aj:
	aG = w
	goto ak
f:
	m.StepsLeft = a - 1
	d = Fn16236(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if d == 0 {
		goto al
	}
	m.StepsLeft = a - 1
	bk = Fn16243(m, d, l3, 0)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	m.StepsLeft = a - 1
	bm = Fn16244(m, d, 25173136, 8)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	m.StepsLeft = a - 1
	bo = Fn16244(m, d, l2, k)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	if c != 0 {
		goto am
	}
an:
	aI = q + (k ^ -1)
	aJ = n + aI
	m.StepsLeft = a - 1
	bs = Fn16246(m, d, aJ, 0)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	if l4 != 0 {
		goto ao
	}
	aK = l3
ap:
	m.StepsLeft = a - 1
	bu = Fn17594(m, n, aI, aJ, k, aK)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	aL = n + (q - (c + k))
	aM = aL - 2
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	bx = bw ^ 1
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(bx)
	if c <= 0 {
		goto g
	}
	aN = c & 3
	Y = aL - 1
	aO = 0
	if 4 <= uint32(c) {
		goto aq
	}
	aV = aO
	aW = Y
ar:
	aX = aN
	Z = aV + e
	B = aW
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	bM = bK ^ bL
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(bM)
	aa = 1
	aY = aX - aa
	if aY != 0 {
		aX = aY
		Z = Z + aa
		B = B + aa
		goto as
	}
g:
	if aC != 1 {
		goto at
	}
au:
	aZ = 1
	bP = 188
	*(*uint8)(unsafe.Add(b, uint32(n+q-aZ))) = uint8(bP)
	*(*int32)(unsafe.Add(b, uint32(l5))) = c
	f = d
	g = c
	h = e
	i = aZ
	goto b
al:
	f = 0
	g = c
	h = e
	i = j
	goto b
am:
	m.StepsLeft = a - 1
	bq = Fn16244(m, d, e, c)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	goto an
ao:
	aK = l4
	goto ap
aq:
	y = aO
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = y + Y
	by = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	z = y + e
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bA = by ^ bz
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(bA)
	aP = 1
	aQ = s + aP
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(z+aP))))
	bD = bB ^ bC
	*(*uint8)(unsafe.Add(b, uint32(aQ))) = uint8(bD)
	aR = 2
	aS = s + aR
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(z+aR))))
	bG = bE ^ bF
	*(*uint8)(unsafe.Add(b, uint32(aS))) = uint8(bG)
	aT = 3
	aU = s + aT
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(z+aT))))
	bJ = bH ^ bI
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(bJ)
	A = y + 4
	if c&2147483644 != A {
		y = A
		goto av
	}
	if aN == 0 {
		goto g
	}
	aV = A
	aW = A + Y
	goto ar
at:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bO = bN & int32(base.Ui32(int32(255))>>(uint(8-(v-1)&7)%32))
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(bO)
	goto au
}
func Fn18371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, ab, b, I, ac, ad, ae, h, w, x, y, J, K, af, ag, ah int32
	var ai, L, z, A, i, N, O, aj, P, ak, al, B, am, an, ao, C int32
	var D, Q, ap, aq, ar, l, R, S, T, j, e, as, d, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, U, aJ, E int32
	var k, V, n, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, W, X, bp, bq int32
	var Y int32
	var br, bs, Z, aa, bt, f, o, p, q, r, s, t, u, g, bu, bv int64
	var F, G, H int64
	v = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	ac = I & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(ac)
	if I&48 != 16 {
		goto b
	}
	Y = v
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return Y
b:
	br = *(*int64)(unsafe.Add(a, uint32(l0)+131))
	*(*int64)(unsafe.Add(a, uint32(b)+39)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+139)))
	ae = ad | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ae)
	if l3 != 0 {
		goto d
	}
	T = 0
e:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(l3) << (uint(aa) % 64)
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt << (uint(aa) % 64)
	j = l0 + 152
	e = l0 + 92
	as = m.G0
	d = as - 16
	m.G0 = d
	if e&7 != 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(e)))
	F = bu
	G = bv
g:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F<<63 | int64(uint64(G)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = (0-G&H)&-2233785415175766016 ^ int64(uint64(F)>>(uint(H)%64))
	m.StepsLeft = c - 1
	Fn17224(m, j, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto h
	}
i:
	E = l3 & -16
	if E != 0 {
		goto j
	}
k:
	k = l3 & 15
	if k != 0 {
		goto l
	}
m:
	n = 16
	m.StepsLeft = c - 1
	Fn18375(m, j, b, b+n, n)
	a = m.M
	c = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+141)))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+142)))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+146)))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+147)))
	a7 = a5 ^ a6
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	ba = a8 ^ a9
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+149)))
	bd = bb ^ bc
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+150)))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	bl = bk & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	bn = Fn16345(m, bm, l0+108, b+32, b, n)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	W = 0
	X = base.B2i32(T|base.B2i32(bn == W) == W)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	bq = X<<2 | bp&235 | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(bq)
	Y = X
	goto c
d:
	h = l3
	w = l1
	x = l2
	y = v
	J = v
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = 16
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	ag = Fn16345(m, af, b - -64, b+60, b+32, K)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 1
	if 2 <= uint32(h) {
		goto o
	}
	D = 0
p:
	Q = D + y
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b - -64 + D))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	ar = ap ^ aq
	*(*uint8)(unsafe.Add(a, uint32(l2+Q))) = uint8(ar)
q:
	l = 16
	R = J | base.B2i32(ag == 0)
	S = y + l
	if uint32(S) < uint32(l3) {
		h = h - l
		w = w + l
		x = x + l
		y = S
		J = R
		goto n
	}
	T = base.B2i32(R != 0)
	goto e
a:
	m.StepsLeft = c
	return 0
o:
	L = 1
	if uint32(h) <= uint32(L) {
		goto r
	}
	z = h
s:
	if 16 <= uint32(z) {
		goto t
	}
	A = z
u:
	i = 0
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = i + x
	O = b - -64 + i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = i + w
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	al = aj ^ ak
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(al)
	B = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O+B))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P+B))))
	ao = am ^ an
	*(*uint8)(unsafe.Add(a, uint32(N+B))) = uint8(ao)
	C = i + 2
	if A&30 != C {
		i = C
		goto v
	}
	if A&1 == 0 {
		goto q
	}
	D = C
	goto p
r:
	z = L
	goto s
t:
	A = 16
	goto u
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aI)
	f = *(*int64)(unsafe.Add(a, uint32(d)))
	o = 56
	p = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	u = 8
	g = *(*int64)(unsafe.Add(a, uint32(d)+8))
	F = f<<(uint(o)%64) | f&p<<(uint(q)%64) | (f&r<<(uint(s)%64) | f&t<<(uint(u)%64)) | (int64(uint64(f)>>(uint(u)%64))&t | int64(uint64(f)>>(uint(s)%64))&r | (int64(uint64(f)>>(uint(q)%64))&p | int64(uint64(f)>>(uint(o)%64))))
	G = g<<(uint(o)%64) | g&p<<(uint(q)%64) | (g&r<<(uint(s)%64) | g&t<<(uint(u)%64)) | (int64(uint64(g)>>(uint(u)%64))&t | int64(uint64(g)>>(uint(s)%64))&r | (int64(uint64(g)>>(uint(q)%64))&p | int64(uint64(g)>>(uint(o)%64))))
	goto g
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn18375(m, j, b, U, (aJ+15)&-16)
	a = m.M
	c = m.StepsLeft
	goto i
j:
	m.StepsLeft = c - 1
	Fn18375(m, j, b, l2, E)
	a = m.M
	c = m.StepsLeft
	goto k
l:
	V = 16 - k
	if V != 0 {
		goto w
	}
x:
	if k != 0 {
		goto y
	}
z:
	m.StepsLeft = c - 1
	Fn18375(m, j, b, b - -64, 16)
	a = m.M
	c = m.StepsLeft
	goto m
w:
	base.MemoryFill(m, b - -64 | k, int32(0), V)
	goto x
y:
	base.MemoryCopy(m, b - -64, l2+E, k)
	goto z
}
func Fn18685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, c, s, O, P, Q, R, S, T, U, t, u, V, W, X int32
	var v, Y, Z, aa, ab, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al int32
	var am, an, h, x, ao, ap, aq, ar, y, as, at, z, A, au, av, aw int32
	var ax, ay, i, g, az, d, B, C, aA, j, D, aB, k, E, aC, l int32
	var F, aD, n, G, aE, o, H, aF, p, I, aG, q, J, aH, aI, aJ int32
	var aK, aL, K, L, f, aM, aN, N, aO int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto g
	}
	e = l0 + 53
	c = l1
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn18679(m, s)
	a = m.M
	b = m.StepsLeft
	switch O - 35 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 17:
		goto n
	case 18:
		goto o
	case 19:
		goto p
	case 40:
		goto q
	}
b:
	K = c + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		c = K
		s = L
		goto h
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8498901)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, f, N, N)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	f = 104
	goto f
d:
	m.StepsLeft = b
	return 0
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	m.StepsLeft = b - 1
	aK = Fn17074(m, c, int32(uint32(aJ)>>3)&1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto b
	}
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if as != 5 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	z = 20
	if at&z != z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, au)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A-1) < uint32(i) {
		goto r
	}
	g = i
s:
	if g != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = e + az
	B = 1
	C = d - B
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	j = aA + B
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(j)
	if j&255 == j {
		goto e
	}
	D = d - 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(k)
	if k&255 == k {
		goto e
	}
	E = d - 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	l = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(l)
	if l&255 == l {
		goto e
	}
	F = d - 4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	n = aD + 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(n)
	if n&255 == n {
		goto e
	}
	G = d - 5
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(o)
	if o&255 == o {
		goto e
	}
	H = d - 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = aF + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(p)
	if p&255 == p {
		goto e
	}
	I = d - 7
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	q = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(q)
	if q&255 == q {
		goto e
	}
	J = d - 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aI)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	goto b
j:
	h = 110
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(x-17) < 4294967280 {
		f = h
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ao&1 == 0 {
		f = h
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap == -1 {
		f = h
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn17089(m, c, l0+181, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto c
	}
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	am = Fn17074(m, c, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(af) < uint32(w) {
		goto v
	}
	m.StepsLeft = b - 1
	ag = Fn17089(m, c, e, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aj = Fn17095(m, c, e, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(Y) < uint32(v) {
		goto w
	}
	m.StepsLeft = b - 1
	Z = Fn17089(m, c, e, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ac = Fn17095(m, c, e, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == -1 {
		goto x
	}
	u = t
y:
	m.StepsLeft = b - 1
	V = Fn17074(m, c, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	T = Fn17074(m, c, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Q = Fn17074(m, c, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
x:
	u = 16
	goto y
w:
	f = 109
	goto f
v:
	f = 109
	goto f
r:
	g = A
	goto s
t:
	base.MemoryCopy(m, y, i+e-g, g)
	goto u
}
func Fn19557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ab, g, ac, ad, ae, af, ag, B, ah, ai, aj, ak, C, al, am int32
	var D, an, ao, ap, E, k, aq, ar, as, F, at, G, u, au, av, H int32
	var aw, l, ax, ay, az, c, aA, n, o, q, I, j, aB, aC, aD, aE int32
	var aF, aG, J, aH, aI, h, K, v, L, aJ, aK, N, aL, aM, aN, aO int32
	var O, r, p, aP, s, aQ, aR, P, Q, aS, aT, aU, R, S, aV, aW int32
	var aX, T, U, aY, aZ, a0, w, x, t, y, V, a1, a2, a3, z, W int32
	var X, Y, d, e, a4, a5, i int32
	var A, Z, aa int64
	f = 0
	ab = m.G0
	g = ab - 80
	m.G0 = g
	m.StepsLeft = a - 1
	ac = Fn19558(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		i = f
		goto c
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ae == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ai == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	A = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	k = Fn16400(m, E)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if k <= 0 {
		i = f
		goto c
	}
	if base.B2i32(l2 != -1)|base.B2i32(k != 1) == 0 {
		goto i
	}
	if am == 0 {
		goto d
	}
	G = 112
	if uint32(l2<<3) < uint32(G) {
		goto j
	}
	if D < 16 {
		u = G
		goto e
	}
	if 999 < uint64(A) {
		goto d
	}
	u = 123
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678498)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, u, H, H)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = f
c:
	m.G0 = g + 80
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678494)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 130, B, B)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = f
	goto c
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678494)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 131, C, C)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = f
	goto c
i:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678498)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 105, F, F)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = f
	goto c
d:
	m.StepsLeft = a - 1
	l = Fn16770(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l == 0 {
		i = f
		goto c
	}
	m.StepsLeft = a - 1
	ay = Fn16767(m, l, ap, ao, E, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		d = f
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn16770(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	n = l1
	o = l2
	q = 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 16711935
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = base.I32_rotr(q, int32(24))&I | base.I32_rotr(q&I, int32(8))
	j = 0
	m.StepsLeft = a - 1
	aB = Fn16772(m, c, l)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		d = c
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	aD = Fn16768(m, c, an, D)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = c
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	aF = Fn16768(m, c, g+12, 4)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		d = c
		e = j
		goto b
	}
	J = g + 16
	m.StepsLeft = a - 1
	aH = Fn16769(m, c, J, 0)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = c
		e = j
		goto b
	}
	if o < k {
		goto n
	}
	h = k
o:
	if h != 0 {
		goto p
	}
q:
	if 2 <= uint64(A) {
		goto r
	}
s:
	X = 1
	Y = o - h
	if Y != 0 {
		n = n + h
		o = Y
		q = q + X
		goto m
	}
	d = c
	e = X
b:
	m.StepsLeft = a - 1
	Fn16771(m, d)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16771(m, l)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = e
	goto c
j:
	u = 171
	goto e
k:
	d = 0
	e = f
	goto b
l:
	d = c
	e = 1
	goto b
n:
	h = o
	goto o
p:
	base.MemoryCopy(m, n, J, h)
	goto q
r:
	K = 1
	if h <= K {
		goto t
	}
	v = h
u:
	L = v & 3
	Z = 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aJ = Fn16772(m, c, l)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		d = c
		e = j
		goto b
	}
	N = g + 16
	m.StepsLeft = a - 1
	aL = Fn16768(m, c, N, k)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = c
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	aN = Fn16769(m, c, N, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = c
		e = j
		goto b
	}
	if o <= 0 {
		goto f
	}
	O = 0
	if 4 <= h {
		goto w
	}
	x = O
x:
	t = n + x
	y = g + 16 + x
	V = L
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	a3 = a1 ^ a2
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(a3)
	z = 1
	W = V - z
	if W != 0 {
		t = t + z
		y = y + z
		V = W
		goto y
	}
f:
	aa = Z + 1
	if aa != A {
		Z = aa
		goto v
	}
	goto s
t:
	v = K
	goto u
w:
	r = O
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = n + r
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	s = g + 16 + r
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aR)
	P = 1
	Q = p + P
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(s+P))))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(aU)
	R = 2
	S = p + R
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(s+R))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(aX)
	T = 3
	U = p + T
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(s+T))))
	a0 = aY ^ aZ
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(a0)
	w = r + 4
	if v&2147483644 != w {
		r = w
		goto z
	}
	if L == 0 {
		goto f
	}
	x = w
	goto x
}
func Fn19673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, d, P, Q, s, R, t, S, l, T, o, u, U, V, p int32
	var W, X, v, Y, Z, aa, w, ab, ac, q, ad, ae, x, j, af, ag int32
	var ah, i, ai, aj, ak, n, y, z, A, al, am, an, B, ao, C, ap int32
	var aq, D, ar, as, at, au, av, r, E, aw, ax, F, ay, az, aA, aB int32
	var aC, aD, aE, e, aF, f, aG, aH, aI, aJ, G, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, H, I, J, aV, aW, aX, aY, aZ, a0, g int32
	var h, a1, a2, a3, K, L, N, a4, a5, k int32
	O = m.G0
	c = O - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(P) <= 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = T + 32
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(u)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if l2 != 0 {
		goto g
	}
h:
	if U+V != l4 {
		goto i
	}
	q = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	i = Fn16712(m, af, ag, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i == 0 {
		g = j
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	aj = Fn16458(m, i, 8192)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= 0 {
		goto j
	}
	n = 0
	y = l3 + ae*p
	z = l1 + ad*p
	A = c + 28
	if base.B2i32(i == n)|base.B2i32(y == n)|(base.B2i32(x == n)|base.B2i32(z|A == n)) != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al != 8192 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if C == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, C, z, A, y, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = au
d:
	E = r
n:
	if E <= 0 {
		g = j
		h = i
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw != 32 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn16711(m, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	e = Fn16712(m, aC, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn16625(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aI = Fn16618(m, f, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= 0 {
		g = f
		h = e
		goto b
	}
	G = 1 - p
	m.StepsLeft = b - 1
	aK = Fn16647(m, f, l3+aA*G, aB)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn16448(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	aO = Fn16449(m, e, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	aQ = Fn16450(m, e, l1+G<<5, c+28)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		g = f
		h = e
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if aS == aU {
		K = 1
		L = f
		N = e
		goto r
	}
	H = f
	I = q
	J = e
s:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8687918)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	m.StepsLeft = b - 1
	Fn16181(m, 57, 786691, 8421245, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = H
	h = J
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	m.StepsLeft = b - 1
	Fn17010(m, l1, a2+32)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	K = 0
	L = g
	N = h
r:
	m.StepsLeft = b - 1
	Fn16711(m, N)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16629(m, L)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = K
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
e:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, s, 8687918)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 128, t, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		k = s
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = o
		k = 1
		goto c
	}
	k = 0
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(uint32(W) < uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, v, 8687918)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, 57, 106, 8631791, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = v
	goto c
i:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, w, 8687918)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	m.StepsLeft = b - 1
	Fn16181(m, 57, 251, 8421114, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = w
	goto c
j:
	g = j
	h = i
	goto b
k:
	E = 0
	goto n
l:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8687957)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 151, B, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = -1
	goto d
m:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8687957)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 150, D, D)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = -2
	goto d
o:
	H = j
	I = d + 8
	J = i
	goto s
p:
	g = j
	h = 0
	goto b
q:
	g = 0
	h = e
	goto b
}
func Fn20482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, aN, x, aO, ae, aP, af, aQ, y, s, aR, aS, aT, ag, aU, ah int32
	var q, o, t, aV, I, ai, aj, u, aW, k, c, aX, aY, p, aZ, ak int32
	var a0, l, a1, e, a2, d, a3, a4, a5, a6, a7, a8, a9, al, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, am, an, bm, z, v, ao int32
	var A, ap, B, bn, C, bo, aq, bp, bq, ar, br, bs, as, bt, bu, J int32
	var K, L, at, N, O, au, av, bv, bw, aw, P, ax, ay, az, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, r, bM, Q int32
	var bN, bO, bP, bQ, bR, bS, g, h, i, j, R, S, T, U, V, bT int32
	var bU, aA, bV, bW, bX, aB, f, w, aC, bY, aD, W, bZ, D, X, E int32
	var Y, aE, Z, aF, b0, b1, aa, ab, aG, ac, b2, b3, ad, b4, b5, aH int32
	var aI, b6, b7, b8, aJ, b9, aK, ca, aL, cb, cc, cd, aM, ce, F, G int32
	var H, cf, cg int32
	n = 0
	aN = m.G0
	x = aN - 16
	m.G0 = x
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = l2
	if l2 == n {
		goto j
	}
	y = 0
	m.StepsLeft = a - 1
	s = Fn15316(m, l0, l1, y)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8607822)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn16181(m, 53, 524291, ag, ag)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ah = y
l:
	F = -1
	G = 0
	H = ah
d:
	m.StepsLeft = a - 1
	Fn15753(m, H)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15308(m, G)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.G0 = x + 16
	m.StepsLeft = a
	return F
k:
	q = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	o = *(*int32)(unsafe.Add(b, uint32(q)+8))
	t = *(*int32)(unsafe.Add(b, uint32(q)+92))
	aV = *(*int32)(unsafe.Add(b, uint32(l4)+48))
	I = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	if I == 0 {
		goto m
	}
	ai = 524304
	if t != 0 {
		goto n
	}
	aj = ai
o:
	R = y
	S = 0
	T = n
	U = n
	V = aj
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8616545)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn16181(m, 53, V, aA, aA)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15308(m, U)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15308(m, T)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aB = R
	f = S
	w = n
p:
	if f != 0 {
		goto q
	}
g:
	m.StepsLeft = a - 1
	Fn15285(m, f)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15903(m, aB)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if w == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	aL = Fn15755(m, w, x+12)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aL < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = aL
	F = 1
	G = s
	H = w
	goto d
j:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, ae, 8607822)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn16181(m, 53, 786690, af, af)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		ah = ae
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	u = Fn15906(m, q)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if u == 0 {
		R = y
		S = 0
		T = n
		U = n
		V = ai
		goto f
	}
	k = 524291
	m.StepsLeft = a - 1
	c = Fn15281(m, aV)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn15286(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15288(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn15288(m, c)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn15288(m, c)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l == 0 {
		g = c
		h = n
		i = n
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17702(m, 1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn17702(m, 1)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(d == 0) != 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	a4 = Fn15661(m, p, o, c)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto c
	}
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(p)+16))
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = a6 | 4
	a7 = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	a8 = Fn15606(m, p, a7)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	al = 0
	m.StepsLeft = a - 1
	ba = Fn15926(m, q, u, p, al, al, c)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	bc = Fn15921(m, q, u, ak, 0, c)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	be = Fn15352(m, e, s, ak, o, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if bg == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	bh = Fn15350(m, l, o, e)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	bj = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	bk = Fn15606(m, l, bj)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(p)))
	an = *(*int32)(unsafe.Add(b, uint32(l)))
	bm = *(*int32)(unsafe.Add(b, uint32(o)+4))
	z = bm << 2
	v = 0
	if z == v {
		goto v
	}
	ao = z & 3
	if 4 <= uint32(z) {
		goto w
	}
	L = v
	at = v
x:
	N = am + L
	O = an + L
	au = at
	av = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aw = bv ^ bw | au
	P = 1
	ax = av - P
	if ax != 0 {
		N = N + P
		O = O + P
		au = aw
		av = ax
		goto y
	}
	ay = aw
z:
	az = ay & 255
A:
	if az == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	bx = Fn15347(m, d, I, 58525292)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bz = Fn15928(m, q, d, d, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bB = Fn15369(m, l, e, t, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bD = Fn15365(m, l, l, I, t, c)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bF = Fn15355(m, l, p, l, o)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bH = Fn15369(m, l, l, t, c)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bJ = Fn15364(m, d, l, d, t, c)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	bL = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if bL == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn15752(m)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if r == 0 {
		goto B
	}
	Q = 0
	if base.B2i32(e == Q)|base.B2i32(d == Q) == Q {
		goto C
	}
D:
	aB = u
	f = c
	w = r
	goto p
m:
	aj = 113
	goto o
b:
	R = u
	S = g
	T = h
	U = i
	V = j
	goto f
t:
	g = 0
	h = n
	i = n
	j = k
	goto b
c:
	g = c
	h = d
	i = e
	j = 786691
	goto b
e:
	m.StepsLeft = a - 1
	bR = Fn15661(m, p, o, c)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto u
	}
	goto c
v:
	az = 0
	goto A
w:
	A = v
	ap = v
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = am + A
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	C = an + A
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aq = 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(B+aq))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(C+aq))))
	ar = 2
	br = int32(*(*uint8)(unsafe.Add(b, uint32(B+ar))))
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(C+ar))))
	as = 3
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(B+as))))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(C+as))))
	J = ap | (bn ^ bo) | (bp ^ bq) | (br ^ bs) | (bt ^ bu)
	K = A + 4
	if z&-4 != K {
		A = K
		ap = J
		goto E
	}
	if ao == 0 {
		ay = J
		goto z
	}
	L = K
	at = J
	goto x
B:
	g = c
	h = d
	i = e
	j = 524330
	goto b
C:
	bN = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	Fn15306(m, bN)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	Fn15306(m, bP)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(r))) = e
	goto D
q:
	aC = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if aC != 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(b, uint32(f)+24))
	aD = bY - 1
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = aD
	W = *(*int32)(unsafe.Add(b, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(b, uint32(f)+20))
	D = *(*int32)(unsafe.Add(b, uint32(bZ+aD<<2)))
	if uint32(W) <= uint32(D) {
		goto h
	}
	X = *(*int32)(unsafe.Add(b, uint32(f)+12))
	E = W - D
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = X - E
	Y = 1
	aE = (X - Y) & 15
	if E&Y == 0 {
		aa = E
		ab = aE
		goto i
	}
	Z = 1
	aF = E - Z
	if X&15 != Z {
		aa = aF
		ab = aE - Z
		goto i
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(b, uint32(b0)+320))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = b1
	aa = aF
	ab = 15
i:
	if W == D+Y {
		goto h
	}
	aG = aa
	ac = ab
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == 0 {
		goto H
	}
	ad = ac - 1
I:
	if ad != 0 {
		goto J
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(b, uint32(b4)+320))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = b5
	aH = 15
K:
	aI = aG - 2
	if aI != 0 {
		aG = aI
		ac = aH
		goto G
	}
h:
	*(*int32)(unsafe.Add(b, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = D
	goto g
F:
	*(*int32)(unsafe.Add(b, uint32(f)+36)) = aC - 1
	goto g
H:
	b2 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b3 = *(*int32)(unsafe.Add(b, uint32(b2)+320))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = b3
	ad = 15
	goto I
J:
	aH = ad - 1
	goto K
r:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, aJ, 8607822)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn16181(m, 53, 786691, aK, aK)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	F = -1
	G = s
	H = aJ
	goto d
s:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8607822)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn16181(m, 53, 786691, aM, aM)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	F = -1
	G = s
	H = w
	goto d
}
func Fn20872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cZ, c, c0, c1, c2, c3, aO, c4, aP, aQ, ad, c5, ae, aR, c6 int32
	var c7, aS, c8, c9, aT, da, L, db, af, dc, dd, de, df, ag, aU, s int32
	var dg, A, dh, ah, di, dj, aV, aW, d, dk, aX, h, dl, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, dm, N, dn, a6, do, a7, a8, B, a9, ai, dp int32
	var dq, ba, bb, bc, t, u, O, dr, ds, dt, bd, be, P, bf, bg, Q int32
	var j, du, bh, dv, bi, bj, dw, aj, ak, bk, k, bl, C, dx, dy, dz int32
	var bm, bn, bo, bp, D, bq, br, dA, v, e, R, bs, dB, bt, al, bu int32
	var o, am, bv, bw, p, bx, by, bz, dC, S, bA, dD, bB, dE, bC, dF int32
	var an, bD, bE, bF, bG, bH, bI, T, bJ, bK, dG, bL, bM, bN, ao, ap int32
	var dH, bO, dI, aq, ar, as, bP, bQ, E, U, bR, bS, dJ, bT, dK, dL int32
	var at, au, bU, av, dM, bV, dN, dO, aw, bW, w, dP, F, dQ, ax, dR int32
	var dS, bX, bY, f, dT, bZ, i, dU, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var dV, V, dW, b8, dX, b9, ca, G, cb, ay, dY, dZ, cc, cd, ce, x int32
	var y, W, d0, d1, d2, cf, cg, X, ch, ci, Y, l, d3, cj, d4, ck int32
	var cl, d5, az, aA, cm, n, cn, H, d6, d7, d8, co, cp, cq, cr, I int32
	var cs, ct, d9, z, g, Z, cu, ea, cv, aB, cw, q, aC, cx, cy, r int32
	var cz, cA, cB, eb, aa, cC, ec, cD, ed, cE, ee, aD, cF, cG, cH, cI int32
	var cJ, cK, ab, cL, cM, ef, cN, cO, cP, aE, aF, eg, cQ, eh, aG, aH int32
	var aI, cR, cS, J, ac, cT, cU, ei, cV, ej, ek, aJ, aK, cW, aL, el int32
	var em, en, eo, ep, eq, aM, er, es, et, eu, ev, ew, aN, ex, ey, ez int32
	var eA, cX, eB, eC, cY, eD int64
	K = 0
	cZ = m.G0
	c = cZ - 7680
	m.G0 = c
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	base.MemoryFill(m, c+976|4, K, int32(2756))
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[165])))
	aO = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if c4 == K {
		goto a
	}
	aP = aO
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP - 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = aQ + 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c5 == 32 {
		aQ = ad
		goto q
	}
	ae = c + 16
	m.StepsLeft = b - 1
	aR = Fn20873(m, ad, l0, c+12, ae)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 1 < uint32(c7) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c8 = Fn20717(m, l1, aS, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+110)))
	if da == 0 {
		goto a
	}
	L = 0
	base.MemoryFill(m, ae, L, int32(952))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 281474976776192
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+3724)) = L
	db = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+3732)) = ae
	af = c + 976
	m.StepsLeft = b - 1
	dc = Fn20879(m, af, aT+108)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	de = Fn20891(m, af, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	if de != 0 {
		goto a
	}
	ag = 0
	aU = c + 1028
	s = *(*int32)(unsafe.Add(a, uint32(c+976)+60))
	if s != 0 {
		goto r
	}
	A = ag
s:
	dh = *(*int32)(unsafe.Add(a, uint32(af)+2756))
	ah = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	di = base.I32_div_s(ah, int32(256))
	if uint32(s) < uint32(A) {
		goto t
	}
u:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if bb != 0 {
		goto v
	}
	bg = ag
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	Q = c + 8
	j = l0 + 60
	du = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bh = base.I32_div_u_s(du, int32(100))
	dv = m.G0
	bi = dv - 16
	bj = 1
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch dw {
	case 0:
		av = bj
		goto f
	case 1:
		goto x
	default:
	}
	aj = -1
	ak = j
	bk = 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ak
	bl = aj
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = k + 12
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if dx < dy {
		goto A
	}
B:
	bo = 1
	bp = bk + bo
	D = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bp) < uint32(D) {
		aj = aj - bo
		ak = ak + 12
		bk = bp
		goto y
	}
	if uint32(D) < 2 {
		av = bj
		goto f
	}
	bq = 1
	br = D - bq
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	v = bq
	e = 0
	R = dA
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = base.B2i32(v == br)
	dB = *(*int32)(unsafe.Add(a, uint32(j+v*12)))
	bt = dB - R
	if bs|base.B2i32(bh < bt) == 0 {
		goto D
	}
	al = 0
	bu = bs & base.B2i32(bt <= bh)
	o = v + bu
	if uint32(o) <= uint32(e) {
		ao = al
		ap = e
		goto g
	}
	am = v + bu - e
	bv = 3
	bw = am & bv
	if uint32(bv) <= uint32(am-1) {
		goto E
	}
	bG = al
	bH = e
F:
	bI = 12
	T = j + bH*bI
	bJ = bG
	bK = bw * bI
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	bL = 12
	bM = bJ + dG
	bN = bK - bL
	if bN != 0 {
		T = T + bL
		bJ = bM
		bK = bN
		goto G
	}
	ao = bM
	ap = o
g:
	dH = base.I32_div_s(ao, ap)
	*(*int32)(unsafe.Add(a, uint32(j+e*12))) = dH
	if uint32(br) <= uint32(o) {
		aq = o
		ar = e
		as = R
		goto h
	}
	bO = o + 1
	dI = *(*int32)(unsafe.Add(a, uint32(j+bO*12)))
	aq = o
	ar = bO
	as = dI
h:
	bP = aq + 1
	if uint32(bP) < uint32(D) {
		v = bP
		e = ar
		R = as
		goto C
	}
	bQ = 1
	E = l0 + 72
	U = bQ
	bR = bQ
	bS = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dJ != 0 {
		goto I
	}
	at = U
	au = bS
J:
	bU = bR + 1
	if uint32(bU) < uint32(au) {
		E = E + 12
		U = at
		bR = bU
		bS = au
		goto H
	}
	av = at
f:
	*(*int32)(unsafe.Add(a, uint32(Q))) = av
x:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dM
	bV = c + 976
	m.StepsLeft = b - 1
	dN = Fn20891(m, bV, 1)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	if dN != 0 {
		goto a
	}
	aw = 0
	bW = c + 2376
	w = *(*int32)(unsafe.Add(a, uint32(c+2324)+60))
	if w != 0 {
		goto K
	}
	F = aw
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)+2756))
	ax = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dR = base.I32_div_s(ax, int32(256))
	if uint32(w) < uint32(F) {
		goto M
	}
N:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+2376))
	if cd != 0 {
		goto O
	}
	ci = aw
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	Y = c + 8
	l = l0 + 512
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cj = base.I32_div_u_s(d3, int32(100))
	d4 = m.G0
	ck = d4 - 16
	cl = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch d5 {
	case 0:
		aL = cl
		goto i
	case 1:
		goto Q
	default:
	}
	az = -1
	aA = l
	cm = 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = aA
	cn = az
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = n + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d6 < d7 {
		goto T
	}
U:
	cq = 1
	cr = cm + cq
	I = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(cr) < uint32(I) {
		az = az - cq
		aA = aA + 12
		cm = cr
		goto R
	}
	if uint32(I) < 2 {
		aL = cl
		goto i
	}
	cs = 1
	ct = I - cs
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	z = cs
	g = 0
	Z = d9
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = base.B2i32(z == ct)
	ea = *(*int32)(unsafe.Add(a, uint32(l+z*12)))
	cv = ea - Z
	if cu|base.B2i32(cj < cv) == 0 {
		goto W
	}
	aB = 0
	cw = cu & base.B2i32(cv <= cj)
	q = z + cw
	if uint32(q) <= uint32(g) {
		aE = aB
		aF = g
		goto j
	}
	aC = z + cw - g
	cx = 3
	cy = aC & cx
	if uint32(cx) <= uint32(aC-1) {
		goto X
	}
	cI = aB
	cJ = g
Y:
	cK = 12
	ab = l + cJ*cK
	cL = cI
	cM = cy * cK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	cN = 12
	cO = cL + ef
	cP = cM - cN
	if cP != 0 {
		ab = ab + cN
		cL = cO
		cM = cP
		goto Z
	}
	aE = cO
	aF = q
j:
	eg = base.I32_div_s(aE, aF)
	*(*int32)(unsafe.Add(a, uint32(l+g*12))) = eg
	if uint32(ct) <= uint32(q) {
		aG = q
		aH = g
		aI = Z
		goto k
	}
	cQ = q + 1
	eh = *(*int32)(unsafe.Add(a, uint32(l+cQ*12)))
	aG = q
	aH = cQ
	aI = eh
k:
	cR = aG + 1
	if uint32(cR) < uint32(I) {
		z = cR
		g = aH
		Z = aI
		goto V
	}
	cS = 1
	J = l0 + 524
	ac = cS
	cT = cS
	cU = I
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if ei != 0 {
		goto ab
	}
	aJ = ac
	aK = cU
ac:
	cW = cT + 1
	if uint32(cW) < uint32(aK) {
		J = J + 12
		ac = aJ
		cT = cW
		cU = aK
		goto aa
	}
	aL = aJ
i:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
Q:
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = el
a:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if en != 0 {
		goto ad
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eq = base.I32_div_s(ep*50, int32(2048))
	aM = eq
ae:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aM
	es = base.I32_div_s(aM, int32(5))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if et != 0 {
		goto af
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ew = base.I32_div_s(ev*50, int32(2048))
	aN = ew
ag:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+712)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = aN
	ey = base.I32_div_s(aN, int32(5))
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = ey
	m.StepsLeft = b - 1
	Fn20894(m, c+976)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez == 0 {
		m.G0 = c + 7680
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if em != 0 {
		aP = aR
		goto p
	}
	goto a
r:
	dg = *(*int32)(unsafe.Add(a, uint32(aU)))
	A = s + dg*44
	goto s
t:
	dj = base.I32_div_s(ah*6000, int32(2048))
	if uint32(ah+255) < 511 {
		goto ah
	}
	aV = di
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	d = s
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if dk == aW {
		goto ak
	}
al:
	a8 = d + 44
	if uint32(a8) < uint32(A) {
		d = a8
		goto aj
	}
	B = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = B + 20
	ai = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ai == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if B == dp {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	*(*int32)(unsafe.Add(a, uint32(B+24))) = dq
l:
	ba = B + 44
	if uint32(ba) < uint32(A) {
		B = ba
		goto am
	}
	goto u
ah:
	aV = 1
	goto ai
ak:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	h = s
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	if aW != 0-dl {
		goto c
	}
	aY = int32(*(*int16)(unsafe.Add(a, uint32(h+2))))
	if aY <= aX {
		goto c
	}
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(h+8))))
	if aZ < a0 {
		goto ao
	}
	a1 = a0
ap:
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(h+6))))
	if a3 < a2 {
		goto aq
	}
	a4 = a3
ar:
	a5 = a1 - a4
	if a5 < aV {
		goto c
	}
	dm = base.I32_div_s(dj, a5)
	N = aY - aX + dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if N < dn {
		goto as
	}
at:
	a6 = h + 28
	do = *(*int32)(unsafe.Add(a, uint32(a6)))
	if do <= N {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = d
	*(*int32)(unsafe.Add(a, uint32(a6))) = N
c:
	a7 = h + 44
	if uint32(a7) < uint32(A) {
		h = a7
		goto an
	}
	goto al
ao:
	a1 = aZ
	goto ap
aq:
	a4 = a2
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	goto at
v:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	t = ag
	u = bc
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+20)))
	if base.B2i32(O == 0)|base.B2i32(uint32(O) <= uint32(u)) != 0 {
		P = t
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if base.B2i32(u != dr)|base.B2i32(15 < uint32(t)) != 0 {
		P = t
		goto m
	}
	ds = int32(*(*int16)(unsafe.Add(a, uint32(u+2))))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(O)+2)))
	bd = ds - dt
	be = bd >> 31
	*(*int32)(unsafe.Add(a, uint32(l0+60+t*12))) = bd ^ be - be
	P = t + 1
m:
	bf = u + 44
	if uint32(bf) < uint32(bc+bb*44) {
		t = P
		u = bf
		goto au
	}
	bg = P
	goto w
A:
	eA = *(*int64)(unsafe.Add(a, uint32(k)))
	cX = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cX
	*(*int64)(unsafe.Add(a, uint32(C))) = eA
	dz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(bi))) = cX
	bn = bl + 1
	if bn != 0 {
		k = k - 12
		bl = bn
		goto z
	}
	goto B
D:
	aq = v
	ar = e
	as = R
	goto h
E:
	p = j + e*12
	bx = al
	by = am & -4
	bz = e
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	bA = p + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = S
	bB = p + 24
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = S
	bC = p + 36
	dF = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = S
	an = dF + (dE + (dD + (bx + dC)))
	bD = 4
	bE = bz + bD
	bF = by - bD
	if bF != 0 {
		p = p + 48
		bx = an
		by = bF
		bz = bE
		goto av
	}
	if bw == 0 {
		ao = an
		ap = o
		goto g
	}
	bG = an
	bH = bE
	goto F
I:
	bT = j + U*12
	dK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dK
	eB = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = eB
	dL = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = U + 1
	au = dL
	goto J
K:
	dP = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = w + dP*44
	goto L
M:
	dS = base.I32_div_s(ax*6000, int32(2048))
	if uint32(ax+255) < 511 {
		goto aw
	}
	bX = dR
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	f = w
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if dT == bY {
		goto az
	}
aA:
	ca = f + 44
	if uint32(ca) < uint32(F) {
		f = ca
		goto ay
	}
	G = w
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = G + 20
	ay = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ay == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if G == dY {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(G+24))) = dZ
n:
	cc = G + 44
	if uint32(cc) < uint32(F) {
		G = cc
		goto aB
	}
	goto N
aw:
	bX = 1
	goto ax
az:
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(f)+2)))
	i = w
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	if bY != 0-dU {
		goto d
	}
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(i+2))))
	if b0 <= bZ {
		goto d
	}
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(i+8))))
	if b1 < b2 {
		goto aD
	}
	b3 = b2
aE:
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+6)))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(i+6))))
	if b5 < b4 {
		goto aF
	}
	b6 = b5
aG:
	b7 = b3 - b6
	if b7 < bX {
		goto d
	}
	dV = base.I32_div_s(dS, b7)
	V = b0 - bZ + dV
	dW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if V < dW {
		goto aH
	}
aI:
	b8 = i + 28
	dX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dX <= V {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i+20))) = f
	*(*int32)(unsafe.Add(a, uint32(b8))) = V
d:
	b9 = i + 44
	if uint32(b9) < uint32(F) {
		i = b9
		goto aC
	}
	goto aA
aD:
	b3 = b1
	goto aE
aF:
	b6 = b4
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	goto aI
O:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	x = aw
	y = ce
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if base.B2i32(W == 0)|base.B2i32(uint32(W) <= uint32(y)) != 0 {
		X = x
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if base.B2i32(y != d0)|base.B2i32(15 < uint32(x)) != 0 {
		X = x
		goto o
	}
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(y+2))))
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(W)+2)))
	cf = d1 - d2
	cg = cf >> 31
	*(*int32)(unsafe.Add(a, uint32(l0+512+x*12))) = cf ^ cg - cg
	X = x + 1
o:
	ch = y + 44
	if uint32(ch) < uint32(ce+cd*44) {
		x = X
		y = ch
		goto aJ
	}
	ci = X
	goto P
T:
	eC = *(*int64)(unsafe.Add(a, uint32(n)))
	cY = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cY
	*(*int64)(unsafe.Add(a, uint32(H))) = eC
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(ck))) = cY
	cp = cn + 1
	if cp != 0 {
		n = n - 12
		cn = cp
		goto S
	}
	goto U
W:
	aG = z
	aH = g
	aI = Z
	goto k
X:
	r = l + g*12
	cz = aB
	cA = aC & -4
	cB = g
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	cC = r + 12
	ec = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aa
	cD = r + 24
	ed = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aa
	cE = r + 36
	ee = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aa
	aD = ee + (ed + (ec + (cz + eb)))
	cF = 4
	cG = cB + cF
	cH = cA - cF
	if cH != 0 {
		r = r + 48
		cz = aD
		cA = cH
		cB = cG
		goto aK
	}
	if cy == 0 {
		aE = aD
		aF = q
		goto j
	}
	cI = aD
	cJ = cG
	goto Y
ab:
	cV = l + ac*12
	ej = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = ej
	eD = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = eD
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	aJ = ac + 1
	aK = ek
	goto ac
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aM = eo
	goto ae
af:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	aN = eu
	goto ag
}
func Fn20950(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, u, B, C, c, d, n, D, E, F, e, G, H, o, I, J int32
	var K, f, L, N, p, O, P, Q, g, R, S, q, T, U, V, h int32
	var W, X, Y, r, s, v, Z, aa, w, ab, ac, ad, ae, x, af, ag int32
	var ah, ai, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF, z, aG, aH int32
	var i, j, k, l int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if u != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if c != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if z != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = 0
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+1240))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+1204))
	if q != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+2020))
	if Y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	af = *(*int32)(unsafe.Add(a, uint32(c)+1192))
	m.StepsLeft = b - 1
	Fn20720(m, x, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+1188))
	m.StepsLeft = b - 1
	Fn20720(m, x, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1188)) = 0
	m.StepsLeft = b - 1
	Fn20952(m, c+3108, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20951(m, d, c+1372)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+3056))
	if al != 0 {
		goto t
	}
u:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3052)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+3048)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+3060)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(c)+3088))
	m.StepsLeft = b - 1
	Fn20720(m, d, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3088)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1348))
	m.StepsLeft = b - 1
	Fn20720(m, d, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1348)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+1352))
	m.StepsLeft = b - 1
	Fn20720(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1352)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	m.StepsLeft = b - 1
	Fn20720(m, d, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	m.StepsLeft = b - 1
	Fn20720(m, d, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+3104))
	if y != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+3128))
	m.StepsLeft = b - 1
	Fn20720(m, d, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3128)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	m.StepsLeft = b - 1
	Fn20720(m, A, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = 0
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(n)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if E != 0 {
		goto x
	}
y:
	e = c + 108
	G = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn20720(m, D, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	goto k
x:
	m.StepsLeft = b - 1
	Fn20802(m, n, c+140)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto y
l:
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	if J != 0 {
		goto z
	}
A:
	f = c + 1240
	L = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	m.StepsLeft = b - 1
	Fn20720(m, I, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	goto m
z:
	m.StepsLeft = b - 1
	Fn20802(m, o, c+1272)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto A
n:
	O = *(*int32)(unsafe.Add(a, uint32(p)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if P != 0 {
		goto B
	}
C:
	g = c + 36
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn20720(m, O, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	goto o
B:
	m.StepsLeft = b - 1
	Fn20802(m, p, c+68)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto C
p:
	T = *(*int32)(unsafe.Add(a, uint32(q)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if U != 0 {
		goto D
	}
E:
	h = c + 1204
	W = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	m.StepsLeft = b - 1
	Fn20720(m, T, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(h))) = l
	goto q
D:
	m.StepsLeft = b - 1
	Fn20802(m, q, c+1236)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto E
r:
	r = c + 2024
	s = r
	v = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn20951(m, d, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = v + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+2020))
	if uint32(w) < uint32(ab) {
		s = s + 4
		v = w
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn20720(m, d, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn20802(m, am, c+3056)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+3100))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+3100))
	m.StepsLeft = b - 1
	Fn20720(m, d, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3100)) = 0
	goto w
i:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+72))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21015(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a5, n, X, F, b, Y, y, Z, a6, a7, a8, a9, aa, G, H, I int32
	var ab, ac, ad, J, ae, K, af, ba, bb, g, j, bc, ag, bd, be, bf int32
	var ah, bg, ai, s, o, aj, ak, al, am, an, bh, bi, d, bj, bk, bl int32
	var bm, bn, ao, bo, ap, L, aq, z, bp, t, A, bq, ar, B, br, as int32
	var at, C, N, au, D, av, aw, E, O, bs, ax, bt, e, k, bu, bv int32
	var bw, bx, by, bz, u, p, ay, az, aA, aB, aC, aD, aE, aF, bA, aG int32
	var bB, h, aH, P, Q, bC, R, aI, S, T, bD, f, l, bE, bF, bG int32
	var bH, bI, bJ, v, q, aJ, aK, aL, aM, aN, aO, aP, aQ, bK, aR, bL int32
	var i, aS, U, aT, aU, aV, aW, bM, aX, w, bN, V, r, bO, aY, bP int32
	var aZ, bQ, a0, bR, a1, a2, bS, a3, bT, W, bU, x int32
	var bV, a4 int64
	a5 = m.G0
	n = a5 - 16
	m.G0 = n
	X = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		x = X
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(F)+364))
	if b == 0 {
		x = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+584))
	y = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Z = *(*int32)(unsafe.Add(a, uint32(F)+360))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if a6 == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if a7 != Z {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if a8 != y {
		goto e
	}
	if y == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	aa = y << 2
	G = 0
	if aa == G {
		K = G
		goto h
	}
	H = Y
	I = a9
	ab = aa
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ac == ad {
		goto n
	}
	K = ac - ad
h:
	if K == 0 {
		goto g
	}
e:
	m.StepsLeft = c - 1
	af = Fn21004(m, b+552, Z, y, Y)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto i
	}
	if af != 0 {
		x = af
		goto d
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != 255 {
		goto o
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ah = 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ai = 16
	d = ((be|(bf<<(uint(ah)%32)|bg<<(uint(ai)%32)))<<(uint(ah)%32) + 32768) >> (uint(ai) % 32)
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bj) < uint32(d) {
		x = 3
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+556))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = (bm - bn - 4) >> 2
	bo = *(*int32)(unsafe.Add(a, uint32(b)+572))
	ap = bo * d
	if uint32(ao) < uint32(ap) {
		W = 161
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+600))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+596))
	z = d * 5
	if uint32(aq+z) <= uint32(L) {
		D = aq
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+592))
	t = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.StepsLeft = c - 1
	A = Fn20776(m, bl, 1, L, L+z, t, n+12)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ar != 0 {
		W = ar
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = A + B
	br = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = br + z
	if base.B2i32(t == 0)|base.B2i32(t == A) != 0 {
		D = B
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(at) <= uint32(as) {
		D = B
		goto f
	}
	C = as
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(uint32(N) < uint32(t))|base.B2i32(uint32(bp) <= uint32(N)) == 0 {
		goto q
	}
r:
	au = C + 4
	if uint32(au) < uint32(at) {
		C = au
		goto p
	}
	D = B
f:
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = z + D
	av = ao - ap
	aw = av + d
	if d != 0 {
		goto s
	}
	a3 = 0
t:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bT + aw<<2
	W = a3
j:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+553)) = uint8(bU)
	x = W
d:
	m.G0 = n + 16
	m.StepsLeft = c
	return x
n:
	J = 1
	ae = ab - J
	if ae != 0 {
		H = H + J
		I = I + J
		ab = ae
		goto m
	}
	K = G
	goto h
i:
	m.StepsLeft = c
	return 0
u:
	s = g + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch j - 28 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if uint32(j) <= 246 {
		goto x
	}
	an = base.B2i32(uint32(o) < uint32(s)) | base.B2i32(uint32(g+2) <= uint32(o))
	if uint32(j) <= 250 {
		goto y
	}
	if an == 0 {
		goto z
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	d = 64148 - (bi | j<<8)
	goto a
o:
	if j != 30 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = 0
	m.StepsLeft = c - 1
	bd = Fn21007(m, g, bc, ag, ag)
	a = m.M
	c = m.StepsLeft
	d = bd >> 16
	goto a
w:
	if base.B2i32(uint32(o) < uint32(s))|base.B2i32(uint32(g+5) <= uint32(o)) == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+1))
	am = 16711935
	d = base.I32_rotr(al&am, int32(8)) | base.I32_rotr(al, int32(24))&am
	goto a
v:
	if base.B2i32(uint32(o) < uint32(s))|base.B2i32(uint32(g+3) <= uint32(o)) != 0 {
		aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
		ak = 8
		d = base.I32_extend16_s(aj<<(uint(ak)%32) | int32(uint32(aj)>>(uint(ak)%32)))
		goto a
	}
	d = 0
	goto a
A:
	d = 0
	goto a
x:
	d = j - 139
	goto a
y:
	if an != 0 {
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		d = bh | j<<8 - 63124
		goto a
	}
	d = 0
	goto a
z:
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(C))) = N + (A - t)
	goto r
s:
	E = aw
	O = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+576))
	ax = (O + av) << 2
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ax+bt)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 255 {
		goto C
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	P = bw<<24 | (bx | by<<16 | bz<<8)
k:
	Q = P
D:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if 2 <= uint32(bC) {
		goto E
	}
	aX = E
	w = Q
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(bN+ax))) = V
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = V + r
	bO = 255
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bO)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aY + r
	bP = int32(uint32(w) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bP)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aZ + r
	bQ = int32(uint32(w) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bQ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = a0 + r
	bR = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bR)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = a1 + r
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(w)
	a2 = O + r
	if a2 != d {
		E = aX
		O = a2
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a3 = bS
	goto t
G:
	u = e + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch k - 28 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if uint32(k) <= 246 {
		h = k - 139
		goto b
	}
	aE = base.B2i32(uint32(p) < uint32(u)) | base.B2i32(uint32(e+2) <= uint32(p))
	if uint32(k) <= 250 {
		goto J
	}
	aG = 0
	if aE == aG {
		h = aG
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	h = 64148 - (bB | k<<8)
b:
	if 32767 < h {
		P = 2147483647
		goto k
	}
	if h < -32767 {
		goto K
	}
	aH = h << 16
L:
	P = aH
	goto k
C:
	if k != 30 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	bv = Fn21007(m, e, bu, 0, 0)
	a = m.M
	c = m.StepsLeft
	Q = bv
	goto D
I:
	aB = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(e+5) <= uint32(p)) == aB {
		h = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+1))
	aD = 16711935
	h = base.I32_rotr(aC&aD, int32(8)) | base.I32_rotr(aC, int32(24))&aD
	goto b
H:
	ay = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(e+3) <= uint32(p)) == ay {
		h = ay
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	aA = 8
	h = base.I32_extend16_s(az<<(uint(aA)%32) | int32(uint32(az)>>(uint(aA)%32)))
	goto b
J:
	aF = 0
	if aE == aF {
		h = aF
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	h = bA | k<<8 - 63124
	goto b
K:
	aH = -2147483647
	goto L
E:
	R = E << 2
	aI = Q
	S = 0
	T = bs + 4
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(bD+R)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 255 {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = bG<<24 | (bH | bI<<16 | bJ<<8)
l:
	aT = U
O:
	bV = int64(*(*int32)(unsafe.Add(a, uint32(T))))
	a4 = bV * base.I64_extend_i32_s(aT)
	aU = aI + base.I32_wrap_i64(int64(uint64(a4+a4>>63+32768)>>16))
	aV = 4
	aW = S + 1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if uint32(S+2) < uint32(bM) {
		R = R + aV
		aI = aU
		S = aW
		T = T + aV
		goto M
	}
	aX = E + aW
	w = aU
	goto F
P:
	v = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l - 28 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if uint32(l) <= 246 {
		i = l - 139
		goto c
	}
	aP = base.B2i32(uint32(q) < uint32(v)) | base.B2i32(uint32(f+2) <= uint32(q))
	if uint32(l) <= 250 {
		goto S
	}
	aR = 0
	if aP == aR {
		i = aR
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = 64148 - (bL | l<<8)
c:
	if 32767 < i {
		U = 2147483647
		goto l
	}
	if i < -32767 {
		goto T
	}
	aS = i << 16
U:
	U = aS
	goto l
N:
	if l != 30 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	bF = Fn21007(m, f, bE, 0, 0)
	a = m.M
	c = m.StepsLeft
	aT = bF
	goto O
R:
	aM = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(f+5) <= uint32(q)) == aM {
		i = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+1))
	aO = 16711935
	i = base.I32_rotr(aN&aO, int32(8)) | base.I32_rotr(aN, int32(24))&aO
	goto c
Q:
	aJ = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(f+3) <= uint32(q)) == aJ {
		i = aJ
		goto c
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	aL = 8
	i = base.I32_extend16_s(aK<<(uint(aL)%32) | int32(uint32(aK)>>(uint(aL)%32)))
	goto c
S:
	aQ = 0
	if aP == aQ {
		i = aQ
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = bK | l<<8 - 63124
	goto c
T:
	aS = -2147483647
	goto U
}
func Fn21303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, k, g, ay, S, D, T, az, e, E, U, aA, f, F, aB int32
	var aC, aD, aE, r, V, l, aF, s, W, n, o, X, t, G, Y, p int32
	var q, H, c, h, d, Z, aa, u, ab, I, J, ac, aG, ad, ae, K int32
	var af, ag, v, ah, w, x, aH, L, aI, ai, aJ, aj, aK, ak, i, y int32
	var al, z, am, N, O, an, aL, ao, ap, P, aq, ar, A, as, B, C int32
	var aM, Q, aN, at, aO, au, aP, av, aw, R int32
	j = 0
	ax = m.G0
	k = ax - 16
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+100))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	S = *(*int32)(unsafe.Add(a, uint32(g)+552))
	if l1 != 0 {
		goto d
	}
	e = j
e:
	if l2 != 0 {
		goto f
	}
	f = j
g:
	if base.B2i32(e|f == 0)|base.B2i32(uint32(f^-1) <= uint32(e)) != 0 {
		R = j
		goto b
	}
	F = e + f + 1
	if uint32(S) < uint32(F) {
		goto h
	}
i:
	r = 0
	if e == r {
		goto j
	}
	l = 0
	if f == l {
		c = r
		h = l
		d = l
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+548))
	s = r
	W = l
	n = l
	o = aF
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 2
	t = *(*int32)(unsafe.Add(a, uint32(l1+s<<(uint(X)%32))))
	G = *(*int32)(unsafe.Add(a, uint32(l2+n<<(uint(X)%32))))
	if uint32(t) < uint32(G) {
		goto l
	}
	if uint32(G) < uint32(t) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	Y = n + 1
n:
	p = s + 1
	q = Y
o:
	H = W + 1
	if uint32(e) <= uint32(p) {
		c = p
		h = H
		d = q
		goto a
	}
	if uint32(q) < uint32(f) {
		s = p
		W = H
		n = q
		o = o + 4
		goto k
	}
	c = p
	h = H
	d = q
a:
	if uint32(c) < uint32(e) {
		goto p
	}
	i = h
q:
	y = *(*int32)(unsafe.Add(a, uint32(g)+548))
	if uint32(d) < uint32(f) {
		goto r
	}
	aw = i
s:
	*(*int32)(unsafe.Add(a, uint32(y+aw<<2))) = 0
	R = y
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return R
d:
	D = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = D + 4
	az = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if az != 0 {
		D = T
		goto t
	}
	e = (T - 4) >> 2
	goto e
f:
	E = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = E + 4
	aA = *(*int32)(unsafe.Add(a, uint32(l2+E)))
	if aA != 0 {
		E = U
		goto u
	}
	f = (U - 4) >> 2
	goto g
h:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+548))
	m.StepsLeft = b - 1
	aC = Fn20776(m, ay, 4, S, F, aB, k+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+548)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aE != 0 {
		R = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+552)) = F
	goto i
v:
	m.StepsLeft = b
	return 0
j:
	V = 0
	c = r
	h = V
	d = V
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	Y = n
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	p = s
	q = n + 1
	goto o
p:
	Z = h + e
	aa = *(*int32)(unsafe.Add(a, uint32(g)+548))
	u = (e - c) & 3
	if u == 0 {
		goto w
	}
	ab = 2
	I = aa + h<<(uint(ab)%32)
	J = l1 + c<<(uint(ab)%32)
	ac = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	ad = 4
	ae = ac - 1
	if ae != 0 {
		I = I + ad
		J = J + ad
		ac = ae
		goto x
	}
	K = h + u
	af = c + u
y:
	if uint32(c-e) <= 4294967292 {
		goto z
	}
A:
	i = Z - c
	goto q
w:
	K = h
	af = c
	goto y
z:
	ag = 2
	v = 0
	ah = Z - K - c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + (aa + K<<(uint(ag)%32))
	x = v + (l1 + af<<(uint(ag)%32))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	L = 4
	aI = *(*int32)(unsafe.Add(a, uint32(x+L)))
	*(*int32)(unsafe.Add(a, uint32(w+L))) = aI
	ai = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(x+ai)))
	*(*int32)(unsafe.Add(a, uint32(w+ai))) = aJ
	aj = 12
	aK = *(*int32)(unsafe.Add(a, uint32(x+aj)))
	*(*int32)(unsafe.Add(a, uint32(w+aj))) = aK
	ak = ah - L
	if ak != 0 {
		v = v + 16
		ah = ak
		goto B
	}
	goto A
r:
	al = i + f
	z = (f - d) & 3
	if z == 0 {
		goto C
	}
	am = 2
	N = l2 + d<<(uint(am)%32)
	O = y + i<<(uint(am)%32)
	an = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aL
	ao = 4
	ap = an - 1
	if ap != 0 {
		N = N + ao
		O = O + ao
		an = ap
		goto D
	}
	P = i + z
	aq = d + z
E:
	if uint32(d-f) <= 4294967292 {
		goto F
	}
c:
	aw = al - d
	goto s
C:
	P = i
	aq = d
	goto E
F:
	ar = 2
	A = 0
	as = al - P - d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + (y + P<<(uint(ar)%32))
	C = A + (l2 + aq<<(uint(ar)%32))
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	Q = 4
	aN = *(*int32)(unsafe.Add(a, uint32(C+Q)))
	*(*int32)(unsafe.Add(a, uint32(B+Q))) = aN
	at = 8
	aO = *(*int32)(unsafe.Add(a, uint32(C+at)))
	*(*int32)(unsafe.Add(a, uint32(B+at))) = aO
	au = 12
	aP = *(*int32)(unsafe.Add(a, uint32(C+au)))
	*(*int32)(unsafe.Add(a, uint32(B+au))) = aP
	av = as - Q
	if av != 0 {
		A = A + 16
		as = av
		goto G
	}
	goto c
	goto c
}
func Fn21619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	g := m.M
	var i, a, K, k, L, at, t, N, u, O, P, Q, v, R, S, T int32
	var U, V, W, X, Y, w, Z, aa, ab, c, d, e, x, y, l, z int32
	var n, A, ac, B, o, C, ad, ae, af, ag, D, E, h, au, F, ah int32
	var ai, aj, j, ak, f, p, av, al, G, H, q, aw, am, ax, an, r int32
	var ay, ao, I, J, s, az, ap, aA, aq, ar, as int32
	_ = at
	i = l1 << 5
	a = base.I32_rem_u_s(l2, int32(70))
	if a == 0 {
		goto c
	}
	if uint32(a) <= 32 {
		goto d
	}
	if uint32(a) <= 63 {
		goto e
	}
	Y = 12
	w = 70 - a
	Z = 303335776
	aa = a - 38
	ab = 1762821251
	c = int32(int64(ab<<(uint(w)%32)) | int64(int32(uint32(Y)>>(uint(a+-64)%32))))
	d = int32(int64(Y<<(uint(w)%32)) | int64(int32(uint32(Z)>>(uint(aa)%32))))
	e = int32(int64(Z<<(uint(w)%32)) | int64(int32(uint32(ab)>>(uint(aa)%32))))
a:
	y = l1
	z = l0
	A = c
	B = d
	C = e
	x = y
	l = z
	n = A
	ac = B
	o = C
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(g, uint32(l))) = n
	if x == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(g, uint32(l+4))) = o
	ad = 26
	ae = 6
	af = x - 2
	if af != 0 {
		y = af
		z = l + 8
		A = ac | n<<(uint(ae)%32)
		B = int32(uint32(o) >> (uint(ad) % 32))
		C = int32(uint32(n)>>(uint(ad)%32)) | o<<(uint(ae)%32)
		x = y
		l = z
		n = A
		ac = B
		o = C
		goto f
	}
g:
	ag = 2
	D = l3
	E = 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = ag + 1
	au = *(*int32)(unsafe.Add(g, uint32(D)))
	if au&E != 0 {
		goto b
	}
	F = h & 1
	if F != 0 {
		goto i
	}
	ah = -1
j:
	ai = h * 3
	aj = ai + F
	j = ah + (aj+2)*h
	if l2+(i-1) < j {
		goto k
	}
	ak = 1
	f = (aj + ak) << (uint(ak) % 32)
	p = base.I32_rem_s(f, int32(32))
	if j < l2 {
		goto l
	}
	al = j
m:
	G = al - l2
	if G < i {
		goto n
	}
o:
	r = (ai+6)*h + F
	if r < l2 {
		goto p
	}
	ao = r
q:
	I = ao - l2
	if i <= I {
		goto b
	}
	J = I
	s = int32(1) << (uint(I) % 32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = base.I32_div_s(J, int32(32))
	ap = l0 + az<<2
	aA = *(*int32)(unsafe.Add(g, uint32(ap)))
	*(*int32)(unsafe.Add(g, uint32(ap))) = aA | s
	aq = J + f
	if aq < i {
		J = aq
		s = int32(int64(s<<(uint(p)%32)) | int64(int32(uint32(s)>>(uint(32-p)%32))))
		goto r
	}
b:
	ar = 1
	as = base.I32_rotl(E, ar)
	ag = h
	D = D + as&ar<<2
	E = as
	goto h
c:
	c = 1762821251
	d = 12
	e = 303335776
	goto a
d:
	K = 12
	k = 32
	L = k - a
	at = base.B2i32(a == k)
	if a == k {
		goto s
	}
	t = int32(int64(K<<(uint(L)%32)) | int64(int32(base.Ui32(int32(303335776))>>(uint(a)%32))))
t:
	N = 303335776
	if a == k {
		goto u
	}
	u = int32(int64(N<<(uint(L)%32)) | int64(int32(base.Ui32(int32(1762821251))>>(uint(a)%32))))
v:
	if uint32(a) <= 6 {
		goto w
	}
	O = 1762821251
	c = u
	d = int32(uint32(O) >> (uint(a-6) % 32))
	e = int32(int64(t) | int64(O<<(uint(38-a)%32)))
	goto a
s:
	t = K
	goto t
u:
	u = N
	goto v
w:
	c = u
	d = int32(int64(int32(1762821251)<<(uint(6-a)%32)) | int64(int32(base.Ui32(int32(12))>>(uint(a)%32))))
	e = t
	goto a
e:
	P = 303335776
	Q = a - 32
	v = int32(int64(int32(12)<<(uint(64-a)%32)) | int64(int32(uint32(P)>>(uint(Q)%32))))
	if !(uint32(a) <= 38) {
		U = 303335776
		V = 70 - a
		W = 1762821251
		X = a - 38
		c = int32(int64(v) | int64(W<<(uint(V)%32)))
		d = int32(uint32(U) >> (uint(X) % 32))
		e = int32(int64(U<<(uint(V)%32)) | int64(int32(uint32(W)>>(uint(X)%32))))
		goto a
	}
	R = 38
	S = R - a
	T = int32(int64(int32(1762821251)<<(uint(S)%32)) | int64(int32(base.Ui32(int32(12))>>(uint(Q)%32))))
	if a == R {
		c = v
		d = P
		e = T
		goto a
	}
	c = v
	d = int32(int64(int32(303335776)<<(uint(S)%32)) | int64(int32(base.Ui32(int32(1762821251))>>(uint(a-6)%32))))
	e = T
	goto a
k:
	m.StepsLeft = b
	return
i:
	ah = h
	goto j
l:
	av = base.I32_div_s(l2+(j^-1), f)
	al = (av+1)*f + j
	goto m
n:
	H = G
	q = int32(1) << (uint(G) % 32)
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.I32_div_s(H, int32(32))
	am = l0 + aw<<2
	ax = *(*int32)(unsafe.Add(g, uint32(am)))
	*(*int32)(unsafe.Add(g, uint32(am))) = ax | q
	an = H + f
	if an < i {
		H = an
		q = int32(int64(q<<(uint(p)%32)) | int64(int32(uint32(q)>>(uint(32-p)%32))))
		goto x
	}
	goto o
p:
	ay = base.I32_div_s(l2+(r^-1), f)
	ao = (ay+1)*f + r
	goto q
}
func Fn22087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, aB, A, aC, B, aD, aE, N, aF, O, P, aG, aH, t, h int32
	var Q, aI, aJ, R, S, i, j, aK, aL, u, aM, T, aN, U, V, C int32
	var W, X, aO, D, Y, Z, aP, aa, aQ, ab, aR, ac, aS, v, f, k int32
	var aT, l, aU, aV, aW, ad, aX, aY, n, ae, aZ, a0, o, af, d, w int32
	var p, a1, a2, ag, ah, q, a3, a4, x, a5, ai, a6, aj, ak, E, al int32
	var am, a7, F, an, ao, a8, ap, a9, aq, ba, bb, g, y, r, bc, s int32
	var bd, be, bf, ar, bg, bh, z, G, H, e, I, J, as, at, au, av int32
	var K, aw, ax, ay, az, aA, bi, bj, bk, bl int32
	_, _, _ = aG, aZ, bk
	L = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G0
	A = aB - 16
	m.G0 = A
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aD&1 != 0 {
		goto k
	}
l:
	N = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if O < N {
		goto m
	}
	P = O >> 5
n:
	m.StepsLeft = b - 1
	aG = Fn23015(m, l4, N, P, B, 0, (aC-B)>>1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	if l3 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aZ = Fn22127(m, c, l1, l2, l5, l6)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	m.G0 = A + 16
	m.StepsLeft = b
	return
k:
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aE)
	goto l
m:
	P = aF
	goto n
a:
	m.StepsLeft = b
	return
d:
	if l2 == 0 {
		goto p
	}
	az = l2
q:
	aA = 255
	m.StepsLeft = b - 1
	bi = Fn22115(m, l5, l1, (e-l1)>>1, 0, J&aA, I&aA, l6)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn22117(m, l5, e, az, l6)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto h
b:
	e = l1
	I = L
	J = 0
	goto d
e:
	e = G
	I = H
	J = n
	goto d
r:
	o = f
	af = n
	d = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = o + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p&63488 != 55296 {
		goto t
	}
	if p&1024|base.B2i32(w == l2) != 0 {
		goto i
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ag&64512 != 56320 {
		goto i
	}
	ah = o + 4
	q = p<<10 + ag - 56613888
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a3 <= q {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if a5 != 0 {
		goto v
	}
	ai = 2040
w:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(x+q>>14<<1+ai))))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x+int32(uint32(q)>>8)&62+a6<<1))))
	ak = aj & 65535
	E = int32(uint32(q) >> 4)
	al = E & 31
	if 0 <= aj {
		goto x
	}
	F = 1
	an = 2
	ao = x + ak&32767<<(uint(F)%32) + E&24<<(uint(F)%32) + int32(uint32(al)>>(uint(an)%32))&6
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	ap = E & 7 << (uint(F) % 32)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+ap)+2)))
	aq = a8<<(uint(ap+an)%32)&196608 | a9
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ah
	y = aq + q&15
	r = ba
f:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bc+y<<1))))
	if 64512 <= uint32(s) {
		goto z
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if uint32(s) < uint32(bd) {
		goto c
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(be) <= uint32(s) {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = bf + s&65534
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bg&128 == 0 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ar-2))))
	z = bh
A:
	if z&255 == 0 {
		goto c
	}
	if g != l2 {
		o = g
		af = z
		d = r
		goto s
	}
	G = g
	H = z
	goto e
o:
	if l2 == l1 {
		goto b
	}
	t = l1 + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if h&63488 != 55296 {
		goto B
	}
	if h&1024|base.B2i32(t == l2) != 0 {
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if R&64512 != 56320 {
		goto j
	}
	S = l1 + 4
	i = h<<10 + R - 56613888
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aK <= i {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if aM != 0 {
		goto D
	}
	T = 2040
E:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(u+i>>14<<1+T))))
	U = int32(*(*int16)(unsafe.Add(a, uint32(u+int32(uint32(i)>>8)&62+aN<<1))))
	V = U & 65535
	C = int32(uint32(i) >> 4)
	W = C & 31
	if 0 <= U {
		goto F
	}
	D = 1
	Y = 2
	Z = u + V&32767<<(uint(D)%32) + C&24<<(uint(D)%32) + int32(uint32(W)>>(uint(Y)%32))&6
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aa = C & 7 << (uint(D) % 32)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z+aa)+2)))
	ab = aP<<(uint(aa+Y)%32)&196608 | aQ
G:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v = ab + i&15
	f = S
	k = aR
g:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(aT+v<<1))))
	if uint32(l) <= 64511 {
		goto H
	}
	n = int32(uint32(l) >> 1)
I:
	ae = 0
	if n&255 == ae {
		e = l1
		I = L
		J = ae
		goto d
	}
	if f != l2 {
		goto r
	}
	G = f
	H = n
	goto e
B:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(h)>>5)&2046))))
	v = aJ + h&63
	f = t
	k = Q
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = aS - 1
	f = t
	k = ac
	goto g
C:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = aL - 2
	f = S
	k = j
	goto g
D:
	T = 128
	goto E
F:
	X = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(u+W<<(uint(X)%32)+V<<(uint(X)%32)))))
	ab = aO
	goto G
H:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if uint32(l) < uint32(aU) {
		goto b
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(aV) <= uint32(l) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ad = aW + l&65534
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aX&128 == 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad-2))))
	n = aY
	goto I
c:
	G = o
	H = af
	goto e
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+int32(uint32(p)>>5)&2046))))
	g = w
	y = a2 + p&63
	r = d
	goto f
i:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = w
	y = bb - 1
	r = d
	goto f
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = ah
	y = a4 - 2
	r = d
	goto f
v:
	ai = 128
	goto w
x:
	am = 1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(x+al<<(uint(am)%32)+ak<<(uint(am)%32)))))
	aq = a7
	goto y
z:
	z = int32(uint32(s) >> 1)
	goto A
p:
	as = 0
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if at == as {
		ax = e
		goto J
	}
	au = e
	av = at
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto L
	}
	K = au + 2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aw != as {
		au = K
		av = aw
		goto K
	}
	ax = K
J:
	ay = ax
M:
	az = ay
	goto q
L:
	ay = 0
	goto M
}
func Fn22208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bp, c, aq, bq, K, br, ar, as, at, au, z, L, ac, av, ad int32
	var N, h, O, bs, aw, ax, ay, az, v, aA, ae, af, P, bt, ag, ah int32
	var aB, ai, d, w, bu, n, bv, bw, bx, aC, aD, aE, by, Q, aF, R int32
	var f, g, aG, aH, aI, e, bz, aJ, aK, l, bA, bB, bC, aL, aM, aN int32
	var bD, A, B, aj, aO, aP, S, aQ, o, aR, bE, aS, aT, aU, aV, C int32
	var aW, ak, D, bF, aX, aY, aZ, p, bG, q, bH, bI, bJ, a0, a1, a2 int32
	var bK, E, a3, T, U, a4, bL, r, V, i, a5, a6, a7, F, W, X int32
	var al, Y, am, an, a8, G, Z, aa, H, bM, a9, ba, bb, bc, x, bd int32
	var ao, be, bf, bN, bg, I, bh, y, bO, bi, bj, bk, s, bP, t, bQ int32
	var bR, bS, bl, bm, bn, bT, J, ap, ab, bo, bU, j, k, bV, bW int32
	var bX, bY, bZ int64
	_ = bV
	u = 0
	bp = m.G0
	c = bp - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	m.StepsLeft = b - 1
	bX = Fn23293(m, l1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn23290(m, l1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if K < 0 {
		j = u
		k = u
		goto a
	}
	ar = base.I32_wrap_i64(bX)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as&2130706432 != 16777216 {
		goto u
	}
	switch K - 8204 {
	case 0:
		goto v
	case 1:
		z = 255
		goto i
	default:
	}
	at = K - as&2097151
	if 253 < uint32(at) {
		goto w
	}
	au = at
x:
	z = au
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	L = int32(uint32(z)>>23)&256 + z
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = ac + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 16 <= uint32(ad) {
		goto y
	}
	af = ad
	P = av
z:
	if af != 0 {
		goto A
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = bt
	ah = P + 1
B:
	aB = ag + 1
	if 5 <= ag {
		goto C
	}
	aG = aB
	aH = ah
D:
	aI = aG + 1
	e = aH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bz == L {
		goto F
	}
	aP = e + 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(S) < 162 {
		o = aP
		goto j
	}
	if uint32(S) <= 215 {
		o = e + 3
		goto j
	}
	if uint32(S) <= 251 {
		o = e + 4
		goto j
	}
	aQ = 1
	o = aP + int32(uint32(S)>>(uint(aQ)%32))&aQ + 3
j:
	aR = aI - 1
	if 2 < aR {
		aI = aR
		e = o
		goto E
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bE == L {
		goto G
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = aU
H:
	C = aV
e:
	D = C
q:
	m.StepsLeft = b - 1
	bY = Fn23293(m, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	aX = base.I32_wrap_i64(bY) - ar
	if D <= 1 {
		goto I
	}
	if l3 <= 0 {
		T = u
		goto r
	}
	if l6 != 0 {
		goto J
	}
K:
	if l4 != 0 {
		goto L
	}
M:
	a3 = 1
	if l5 == 0 {
		T = a3
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	T = a3
r:
	if D == 2 {
		j = 1
		k = T
		goto a
	}
	U = T
N:
	if l2 <= aX {
		goto O
	}
	m.StepsLeft = b - 1
	a4 = Fn23290(m, l1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	if a4 < 0 {
		goto P
	}
	r = 2
	V = a4
	i = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5&2130706432 != 16777216 {
		goto R
	}
	switch V - 8204 {
	case 0:
		goto S
	case 1:
		F = 255
		goto k
	default:
	}
	a6 = V - a5&2097151
	if 253 < uint32(a6) {
		goto T
	}
	a7 = a6
U:
	F = a7
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto V
	}
	X = W + 1
	al = int32(uint32(F)>>23)&256 + F
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= am {
		goto W
	}
	if 16 <= uint32(Y) {
		goto X
	}
	be = Y
	bf = X
Y:
	m.StepsLeft = b - 1
	bN = Fn21968(m, c, bf, be, al)
	a = m.M
	b = m.StepsLeft
	y = bN
l:
	m.StepsLeft = b - 1
	bZ = Fn23293(m, l1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	bi = base.I32_wrap_i64(bZ) - ar
	if 2 <= y {
		goto Z
	}
	if y == 0 {
		j = r
		k = i
		goto a
	}
	ab = i
aa:
	if l2 <= bi {
		j = r
		k = ab
		goto a
	}
	m.StepsLeft = b - 1
	bo = Fn23290(m, l1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	if 0 <= bo {
		r = r + 1
		V = bo
		i = ab
		goto Q
	}
	j = r
	k = ab
a:
	if l7 != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	bV = Fn21966(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return k
	}
c:
	m.StepsLeft = b
	return 0
u:
	z = K
	goto i
v:
	z = 254
	goto i
w:
	au = -1
	goto x
m:
	D = ak
	goto q
s:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	ak = aW
	goto m
y:
	N = ac
	h = ad
	O = av
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= 31 {
		goto ae
	}
	if h&1 != 0 {
		goto s
	}
	if uint32(h) < 162 {
		v = O
		goto n
	}
	if uint32(h) <= 215 {
		v = N + 2
		goto n
	}
	if uint32(h) <= 251 {
		v = N + 3
		goto n
	}
	az = 1
	v = O + int32(uint32(h)>>(uint(az)%32))&az + 3
n:
	aA = v + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 16 <= uint32(ae) {
		N = v
		h = ae
		O = aA
		goto ad
	}
	af = ae
	P = aA
	goto z
ae:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if L != bs {
		goto s
	}
	aw = N + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h - 17
	ax = 1
	if h != 16 {
		ak = ax
		goto m
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32(ay) < 32 {
		ak = ax
		goto m
	}
	D = ay&1 ^ 3
	goto q
A:
	ag = af
	ah = P
	goto B
C:
	ai = aB
	d = ah
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(uint32(ai) >> 1)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if L < bu {
		goto ag
	}
	Q = ai - w
	aF = d + 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(R) < 192 {
		f = Q
		g = aF
		goto b
	}
	if uint32(R) <= 239 {
		f = Q
		g = d + 3
		goto b
	}
	if uint32(R) <= 253 {
		f = Q
		g = d + 4
		goto b
	}
	f = Q
	g = aF + R&1 + 3
b:
	if 5 < f {
		ai = f
		d = g
		goto af
	}
	aG = f
	aH = g
	goto D
ag:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(n) < 192 {
		goto ah
	}
	if uint32(n) <= 239 {
		goto ai
	}
	if uint32(n) <= 253 {
		goto aj
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if n == 254 {
		f = w
		g = d + 5 + (aC | (aD<<8 | aE<<16))
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	f = w
	g = d + 6 + (by | (aD<<16 | aE<<24 | aC<<8))
	goto b
ah:
	f = w
	g = d + 2 + n
	goto b
ai:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = w
	g = bv | n<<8 + d - 49149
	goto b
aj:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = w
	g = bw | (n<<16 | bx<<8) + d - 15728636
	goto b
F:
	aJ = 1
	aK = e + aJ
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if l&aJ != 0 {
		goto ak
	}
	if uint32(l) <= 161 {
		goto al
	}
	if uint32(l) <= 215 {
		goto am
	}
	if uint32(l) <= 251 {
		goto an
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if l == 252 {
		goto ao
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	A = bD | (aM<<16 | aN<<24 | aL<<8)
	B = e + 6
f:
	aj = A + B
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if uint32(aO) < 32 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	C = aO&1 ^ 3
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	C = 2
	goto e
al:
	A = int32(uint32(l)>>1) - 16
	B = e + 2
	goto f
am:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	A = bA + l<<7 - 20736
	B = e + 3
	goto f
an:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	A = bB | (l<<15 + bC<<8) - 7077888
	B = e + 4
	goto f
ao:
	A = aM<<8 | aN<<16 | aL
	B = e + 5
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	C = 1
	goto e
G:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(aT) < 32 {
		aV = aS
		goto H
	}
	C = aT&1 ^ 3
	goto e
I:
	if D != 0 {
		U = u
		goto N
	}
	j = 1
	k = u
	goto a
J:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = 1
	p = aY + aZ
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	q = int32(uint32(bG) >> (uint(aZ) % 32))
	if q <= 80 {
		goto aq
	}
	if uint32(q) <= 107 {
		goto ar
	}
	if uint32(q) <= 125 {
		goto as
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q == 126 {
		goto at
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	E = bK | (a1<<16 | a2<<24 | a0<<8)
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	goto K
aq:
	E = q - 16
	goto g
ar:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = bH | q<<8 - 20736
	goto g
as:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = bI | (q<<16 | bJ<<8) - 7077888
	goto g
at:
	E = a1<<8 | a2<<16 | a0
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX
	goto M
O:
	j = 1
	k = U
	goto a
P:
	j = 1
	k = U
	goto a
R:
	F = V
	goto k
S:
	F = 254
	goto k
T:
	a7 = -1
	goto U
V:
	y = 0
	goto l
t:
	y = bh&1 ^ 3
	goto l
d:
	y = I
	goto l
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	I = bg
	goto d
W:
	if Y != al {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	an = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am - an
	if am != 0 {
		I = an
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(a8) < 32 {
		I = an
		goto d
	}
	bh = a8
	goto t
X:
	G = Y
	Z = W
	aa = X
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G & 255
	if uint32(H) <= 31 {
		goto av
	}
	if G&1 != 0 {
		goto o
	}
	if uint32(H) < 162 {
		x = aa
		goto p
	}
	if uint32(H) <= 215 {
		x = Z + 2
		goto p
	}
	if uint32(H) <= 251 {
		x = Z + 3
		goto p
	}
	bc = 1
	x = aa + int32(uint32(G)>>(uint(bc)%32))&bc + 3
p:
	bd = x + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 16 <= uint32(ao) {
		G = ao
		Z = x
		aa = bd
		goto au
	}
	be = ao
	bf = bd
	goto Y
av:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if al != bM {
		goto o
	}
	a9 = Z + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G - 17
	ba = 1
	if H != 16 {
		I = ba
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32(bb) < 32 {
		I = ba
		goto d
	}
	bh = bb
	goto t
Z:
	if i < l3 {
		goto aw
	}
	ap = i
ax:
	if y != 2 {
		ab = ap
		goto aa
	}
	j = r
	k = ap
	goto a
aw:
	if l6 != 0 {
		goto ay
	}
az:
	if l4 != 0 {
		goto aA
	}
aB:
	if l5 != 0 {
		goto aC
	}
aD:
	ap = i + 1
	goto ax
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = 1
	s = bj + bk
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	t = int32(uint32(bP) >> (uint(bk) % 32))
	if t <= 80 {
		goto aE
	}
	if uint32(t) <= 107 {
		goto aF
	}
	if uint32(t) <= 125 {
		goto aG
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 126 {
		goto aH
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	J = bT | (bm<<16 | bn<<24 | bl<<8)
h:
	*(*int32)(unsafe.Add(a, uint32(l6+i<<2))) = J
	goto az
aE:
	J = t - 16
	goto h
aF:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = bQ | t<<8 - 20736
	goto h
aG:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = bR | (t<<16 | bS<<8) - 7077888
	goto h
aH:
	J = bm<<8 | bn<<16 | bl
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(l4+i<<2))) = bi
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l5+i<<2))) = r
	goto aD
ab:
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	goto ac
}
func Fn22677(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, z, g, an, A, h, B, C, i, ao, D, ap, j, aq, E int32
	var k, F, G, l, ar, H, I, n, as, J, at, K, L, N, O, o int32
	var P, Q, R, S, p, au, T, U, q, V, r, W, X, b, av, Y int32
	var Z, aa, s, ab, ac, ad, ae, t, aw, af, ag, c, ah, u, ai, aj int32
	var v, w, d, e, ax, ak, f, ay, al, az, am int32
	if -64 <= l0 {
		if l0 <= 10512 {
			x = l0 + -64
			y = 243
			z = base.I32_div_s(base.I32_extend16_s(x), y)
			g = base.I32_extend16_s(x - z*y)
			if 20 <= g {
				A = g + 13
			} else {
				an = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))))
				A = an
			}
			return A | (z&65535<<8 + 53248) | 33554432
		}
		if uint32(l0) <= 187659 {
			h = l0 - 10513
			B = 243
			C = base.I32_div_u_s(h, B)
			i = h - C*B
			if 20 <= uint32(i) {
				D = i + 13
			} else {
				ao = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[166]))))
				D = ao
			}
			ap = base.I32_div_u_s(h, int32(59049))
			j = base.I32_rem_u_s(C&65535, int32(243))
			if 20 <= uint32(j) {
				E = j + 13
			} else {
				aq = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))))
				E = aq
			}
			return D | (ap<<16 + 16449536) | E<<8 | 50331648
		}
		k = l0 - 187660
		F = 243
		G = base.I32_div_u_s(k, F)
		l = k - G*F
		if 20 <= uint32(l) {
			H = l + 13
		} else {
			ar = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[166]))))
			H = ar
		}
		I = base.I32_div_u_s(k, int32(59049))
		n = base.I32_rem_u_s(G, int32(243))
		if 20 <= uint32(n) {
			J = n + 13
		} else {
			as = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[166]))))
			J = as
		}
		if 1368640 <= uint32(l0) {
			K = I + 13
		} else {
			at = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[166]))))
			K = at
		}
		return H | J<<8 | K<<16 | -33554432
	}
	if 4294956783 <= uint32(l0) {
		L = -64 - l0
		N = 65535
		O = 243
		o = base.I32_div_u_s(L&N, O)
		P = L - o*O
		Q = P & N
		if Q != 0 {
			R = o ^ -1
		} else {
			R = 0 - o
		}
		if Q != 0 {
			S = 243 - P
		} else {
			S = 0
		}
		p = S & 65535
		if 20 <= uint32(p) {
			T = p + 13
		} else {
			au = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[166]))))
			T = au
		}
		return T | (R<<8 + 20480) | 33554432
	}
	if 4294779636 <= uint32(l0) {
		U = -10513 - l0
		q = 243
		V = base.I32_div_u_s(U, q)
		r = U - V*q
		W = 0
		X = V + base.B2i32(r != W)
		if r != 0 {
			b = q - r
		} else {
			b = W
		}
		if 20 <= uint32(b) {
			Y = b + 13
		} else {
			av = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))))
			Y = av
		}
		Z = 65535
		aa = 243
		s = base.I32_div_u_s(X&Z, aa)
		ab = X - s*aa
		ac = ab & Z
		if ac != 0 {
			ad = s ^ -1
		} else {
			ad = 0 - s
		}
		if ac != 0 {
			ae = 243 - ab
		} else {
			ae = 0
		}
		t = ae & 65535
		if 20 <= uint32(t) {
			af = t + 13
		} else {
			aw = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[166]))))
			af = aw
		}
		return Y | (ad<<16 + 2424832) | af<<8 | 50331648
	}
	ag = -187660 - l0
	c = 243
	ah = base.I32_div_u_s(ag, c)
	u = ag - ah*c
	ai = 0
	aj = ah + base.B2i32(u != ai)
	v = base.I32_div_u_s(aj, c)
	w = aj - v*c
	if w != 0 {
		d = v ^ -1
	} else {
		d = ai - v
	}
	if u != 0 {
		e = 243 - u
	} else {
		e = 0
	}
	if 20 <= uint32(e) {
		ak = e + 13
	} else {
		ax = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
		ak = ax
	}
	if w != 0 {
		f = 243 - w
	} else {
		f = 0
	}
	if 20 <= uint32(f) {
		al = f + 13
	} else {
		ay = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))))
		al = ay
	}
	if -223 <= d {
		am = d + 256
	} else {
		az = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
		am = az
	}
	return ak | al<<8 | am<<16 | 553648128
}
func Fn22760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, az, c, aA, q, L, aB, aC, aD, aE, aF, aG, aH, N, O, P int32
	var x, aI, aJ, Q, R, aK, aL, S, aM, aN, T, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, U, g, aX, aY, aZ, a0, a1, a2, V, W, a3, a4 int32
	var a5, a6, a7, a8, a9, X, Y, ba, Z, r, bb, bc, bd, be, bf, s int32
	var bg, bh, bi, bj, aa, bk, bl, bm, bn, p, bo, bp, n, ab, bq, br int32
	var d, bs, j, bt, bu, bv, bw, bx, by, ac, e, bz, h, bA, bB, bC int32
	var bD, bE, ad, ae, af, y, ag, ah, ai, z, aj, A, ak, B, al, am int32
	var k, o, t, an, ao, ap, C, aq, ar, D, u, as, E, v, w, F int32
	var at, au, av, aw, ax, bF, bG, bH, bI, bJ, bK, bL, G, bM, bN, bO int32
	var H, ay, bP, bQ, bR, bS, bT, bU, bV, l, I, bW, bX, bY, i int32
	var J, K, bZ, b0, b1 int64
	_, _, _, _ = aG, aT, a8, bK
	f = 0
	az = m.G0
	c = az - 224
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < aA {
		i = f
		goto b
	}
	q = c + 196
	J = 0
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -1
	if 0 <= l1 {
		goto o
	}
	m.StepsLeft = b - 1
	aW = Fn26283(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	U = Fn26271(m, l0, 47, aW+1)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto p
	}
	g = l0
q:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aX == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aZ = Fn22753(m, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a1 {
		i = f
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn26271(m, g, 47, a2+1)
	a = m.M
	b = m.StepsLeft
	W = 75676956
	a3 = *(*int32)(unsafe.Add(a, _consts[168]))
	if a3 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[168]))
	if a4 != 0 {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if a5 == 0 {
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, _consts[168]))
	if a7 != 0 {
		goto f
	}
	a8 = 75676948
	a9 = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = W
	*(*int32)(unsafe.Add(a, _consts[171])) = a9
	*(*int32)(unsafe.Add(a, _consts[168])) = W
f:
	if V != 0 {
		goto u
	}
	X = g
v:
	m.StepsLeft = b - 1
	Y = Fn22783(m, aZ, X)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Y != 0 {
		goto w
	}
x:
	r = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < bb {
		i = r
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[172]))
	if bc == 2 {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn22870(m, 75676232)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[173]))
	if be == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn22871(m, 75676232)
	a = m.M
	b = m.StepsLeft
j:
	bf = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	s = Fn22749(m, c, bf, g, l0, 8470234, 1, l2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+196)+4))
	if bh != 0 {
		goto k
	}
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bi = Fn22750(m, s, l2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto k
	}
	aa = c + 196
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bk <= 0 {
		goto B
	}
C:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if base.B2i32(bl != 0) == 0 {
		goto A
	}
k:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bm {
		I = r
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+196)+4))
	if base.B2i32(bn != 0) == 0 {
		goto D
	}
	p = c + 196
	m.StepsLeft = b - 1
	Fn22745(m, p, l2)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = m.G0
	n = bp - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m.StepsLeft = b - 1
	ab = Fn22753(m, l2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < br {
		l = f
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn21879(m, 8)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	j = Fn22763(m, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bu {
		goto F
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bZ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b1
	bx = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bx
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bw)
	m.StepsLeft = b - 1
	by = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn26271(m, g, 47, by+1)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto G
	}
	e = g
H:
	m.StepsLeft = b - 1
	bz = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn21879(m, bz+1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto I
	}
	if (e^h)&3 != 0 {
		goto J
	}
	if e&3 == 0 {
		k = e
		o = h
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ad)
	if ad == 0 {
		goto d
	}
	ae = 1
	af = h + ae
	y = e + ae
	if y&3 == 0 {
		goto K
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	if ag == 0 {
		goto d
	}
	ah = 2
	ai = h + ah
	z = e + ah
	if z&3 == 0 {
		goto L
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if aj == 0 {
		goto d
	}
	A = 3
	ak = h + A
	B = e + A
	if B&A == 0 {
		goto M
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	if al == 0 {
		goto d
	}
	am = 4
	k = e + am
	o = h + am
e:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	an = -2139062144
	if (16843008-t|t)&an != an {
		E = k
		v = t
		w = o
		goto m
	}
	ao = k
	ap = t
	C = o
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	aq = 4
	ar = C + aq
	D = ao + aq
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	as = -2139062144
	if (16843008-u|u)&as == as {
		ao = D
		ap = u
		C = ar
		goto N
	}
	E = D
	v = u
	w = ar
m:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto d
	}
	F = E + 1
	at = w
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	av = at + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if aw != 0 {
		F = F + au
		at = av
		goto O
	}
d:
	ax = 75676956
	bF = *(*int32)(unsafe.Add(a, _consts[168]))
	if bF != 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, _consts[168]))
	if bG != 0 {
		goto g
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if bH == 0 {
		goto P
	}
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[168]))
	if bJ != 0 {
		goto g
	}
	bK = 75676948
	bL = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = ax
	*(*int32)(unsafe.Add(a, _consts[171])) = bL
	*(*int32)(unsafe.Add(a, _consts[168])) = ax
g:
	m.StepsLeft = b - 1
	G = Fn22783(m, ab, g)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if G != 0 {
		goto R
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn22785(m, ab, bN, d, n+12)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
S:
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ay = 0
	if base.B2i32(H != -127)&base.B2i32(H <= ay) == ay {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bV
c:
	m.G0 = n + 16
	I = l
l:
	m.StepsLeft = b - 1
	Fn21831(m, s+136)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, s+80)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, s+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	i = I
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return i
o:
	if 9 < uint32(l1) {
		i = f
		goto b
	}
	L = 75676956
	aB = *(*int32)(unsafe.Add(a, _consts[168]))
	if aB != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, _consts[168]))
	if aC != 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if aD == 0 {
		goto U
	}
V:
	aF = *(*int32)(unsafe.Add(a, _consts[168]))
	if aF != 0 {
		goto h
	}
	aG = 75676948
	aH = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = L
	*(*int32)(unsafe.Add(a, _consts[171])) = aH
	*(*int32)(unsafe.Add(a, _consts[168])) = L
h:
	N = l1 << 2
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	if O == 0 {
		goto W
	}
	R = O
X:
	i = R
	goto b
U:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(aE)
	goto V
n:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if aK == 218 {
		goto Y
	}
Z:
	S = 25699304
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	m.StepsLeft = b - 1
	Fn22745(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22751(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = 75676956
	aO = *(*int32)(unsafe.Add(a, _consts[168]))
	if aO != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, _consts[168]))
	if aP != 0 {
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if aQ == 0 {
		goto ab
	}
ac:
	aS = *(*int32)(unsafe.Add(a, _consts[168]))
	if aS != 0 {
		goto i
	}
	aT = 75676948
	aU = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = T
	*(*int32)(unsafe.Add(a, _consts[171])) = aU
	*(*int32)(unsafe.Add(a, _consts[168])) = T
i:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	i = aV
	goto b
W:
	if l1 == 0 {
		goto n
	}
	P = l1
	x = 75676864
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 25699296 {
		R = 0
		goto X
	}
	Q = P - 1
	if Q != 0 {
		P = Q
		x = x + 4
		goto ad
	}
	goto n
Y:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if aL == 39 {
		S = 25699296
		goto aa
	}
	goto Z
a:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	aR = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(aR)
	goto ac
p:
	g = U + 1
	goto q
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aY {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	i = f
	goto b
s:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(a6)
	goto t
u:
	X = V + 1
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		i = Z
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[173])) = 9104265
	m.StepsLeft = b - 1
	Fn22546(m, 24, 14423)
	a = m.M
	b = m.StepsLeft
	goto z
B:
	m.StepsLeft = b - 1
	Fn22761(m, aa)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	I = r
	goto l
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	l = f
	goto c
F:
	m.StepsLeft = b - 1
	Fn21881(m, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	l = f
	goto c
G:
	e = ac + 1
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn21881(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	l = f
	goto c
J:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = e
	v = bE
	w = h
	goto m
K:
	k = y
	o = af
	goto e
L:
	k = z
	o = ai
	goto e
M:
	k = B
	o = ak
	goto e
P:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	bI = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(bI)
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -127
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn21881(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn21881(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if G == 0 {
		l = f
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = bU
	goto c
}
func Fn23179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, e, aw, ax, ay, az, L, aA, N, f, O, w, aB, aC, l int32
	var aD, P, x, aE, aF, g, n, Q, y, R, aG, S, aH, aI, T, U int32
	var V, aJ, aK, aL, aM, W, o, aN, aO, aP, h, aQ, aR, aS, aT, aU int32
	var X, aV, aW, Y, aX, aY, aZ, a0, p, a1, z, a2, q, A, a3, a4 int32
	var a5, a6, a7, Z, aa, a8, a9, ba, ab, bb, ac, r, bc, ad, bd, ae int32
	var be, bf, s, af, ag, bg, ah, bh, ai, bi, aj, bj, bk, B, bl, C int32
	var bm, D, bn, t, E, bo, bp, bq, br, bs, bt, ak, bu, bv, al, am int32
	var an, bw, bx, by, F, bz, bA, bB, bC, ao, bD, bE, bF, bG, bH, i int32
	var d, G, bI, ap, j, aq, H, bJ, bK, u, bL, I, bM, bN, k, v int32
	var ar, J, as, bO, at, bP, bQ, au, K, bR, bS, bT int32
	_, _ = a6, br
	av = m.G0
	c = av - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = l1
	e = c + 276
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32, int32))(m, e, l2, l4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < az {
		goto b
	}
	L = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aA <= L {
		U = L
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = 0
	x = *(*int32)(unsafe.Add(a, uint32(aD+P)))
	if P <= x {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = l
	n = aF + x&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(c+300))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q != 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+0)))
	T = aI
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	U = 1
f:
	if U == 0 {
		goto b
	}
	V = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 3 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+300))
	bE = *(*int32)(unsafe.Add(a, uint32(ao)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32, int32, int32, int32))(m, ao, bD, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bH {
		goto b
	}
	i = c + 276
	d = V + 1
	G = 0
	if d < G {
		K = G
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bI <= d {
		K = G
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap != 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(bL+d<<2)))
	if 0 <= I {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = u
	v = bN + I&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(c+300))) = v
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ar != 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+d<<2)))
	au = bQ
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = au
	K = 1
e:
	if K != 0 {
		V = d
		goto k
	}
b:
	m.G0 = c + 304
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N+0))))
	if !(w < O) {
		aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		n = aC + w - O
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	n = aB + w
	goto c
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = l
	n = aE + x
	goto c
i:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Q+0))))
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if R <= y {
		goto r
	}
	S = y
s:
	T = S | 1610612736
	goto j
r:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	S = aG + (y - R)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	m.StepsLeft = b - 1
	Fn21831(m, c+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, c+88)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23135(m, c+164)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
l:
	W = c + 164
	o = 0
	base.MemoryFill(m, W, o, int32(112))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	h = Fn23178(m, aN, aO, o, -1, aP, o, o, W, l4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aR <= 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn23135(m, c+164)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25695496
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aU + 20
	X = c + 144
	aV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aV)>>28))+uint32(_consts[177]))))
	if aW != 2 {
		goto w
	}
	p = c + 88
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 97
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = z
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(z)
	q = c + 80
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if A == z {
		goto x
	}
	m.StepsLeft = b - 1
	a3 = Fn26283(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a3
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	a6 = Fn21875(m, p, a4, a5, l4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+300))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32))(m, Z, aa, c+144, l3, l4)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bb != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn21831(m, c+88)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
B:
	goto v
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+300))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32))(m, Y, aX, X, l3, l4)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
x:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto y
z:
	ac = ab + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = c + 24
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 33
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ad)
	ae = c + 88
	m.StepsLeft = b - 1
	Fn21869(m, r, ae, l4)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bf
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = 20
	ag = s + af
	bg = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	ah = Fn23211(m, ag, bg, c+af, c+16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ah != -1 {
		goto D
	}
	F = s
E:
	m.StepsLeft = b - 1
	Fn21831(m, c+24)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bA != 0 {
		ac = F + 8
		goto C
	}
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ag
	ai = c + 144
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bi)>>28))+uint32(_consts[177]))))
	if aj == 3 {
		goto F
	}
	al = s
	am = aj
G:
	if am != 2 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32, int32))(m, an, aa, c+144, l3, l4)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	F = al
	goto E
F:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+156))
	B = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	C = Fn23178(m, bj, bk, B, -1, bl, B, B, c+164, l4)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = D
	bn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(D)
	t = c + 8
	E = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	if E == D {
		goto H
	}
	m.StepsLeft = b - 1
	bo = Fn26283(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bo
I:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	br = Fn21875(m, ae, bp, bq, l4)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bt
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ak + 20
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bu)>>28))+uint32(_consts[177]))))
	al = ak
	am = bv
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto I
n:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(ap+d<<1))))
	if !(H < aq) {
		bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		v = bK + H - aq
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	v = bJ + H
	goto d
o:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = u
	v = bM + I
	goto d
p:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(ar+d<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if as <= J {
		goto J
	}
	at = J
K:
	au = at | 1610612736
	goto q
J:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+28))
	at = bO + (J - as)
	goto K
}
func Fn23798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, Z, y, z, aa, A, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, B, al, am, f, C, an, k, ao, ap, aq, ar, D, l, n int32
	var as, at, au, av, aw, o, ax, p, q, E, ay, az, aA, aB, aC, r int32
	var aD, aE, s, aF, aG, aH, aI, aJ, aK, F, aL, aM, G, H, I, J int32
	var t, K, L, N, u, v, aN, O, P, aO, aP, g, w, h, aQ, aR int32
	var x, Q, aS, R, S, aT, aU, aV, aW, aX, T, U, aY, aZ, a0, a1 int32
	var a2, a3, d, i, V, a4, a5, a6, a7, e, j, W, a8, a9, ba, bb int32
	var bc, bd, be, bf int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ab, ad, al, ao, aq, at, av, aD, aH, aJ, aQ, aT, aW, a0, a2, bc
	_ = be
	X = m.G0
	c = X - 288
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto e
	}
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(y)
	z = 25677624
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = z
	if l2 == 0 {
		goto c
	}
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677624
	A = c + 12
	m.StepsLeft = b - 1
	ab = Fn23026(m, c+224, A)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn23018(m, A)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	m.StepsLeft = b - 1
	ah = Fn23796(m, l1, af, l2, ag, l4, c+156)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aj {
		goto f
	}
	B = c + 160
	m.StepsLeft = b - 1
	al = Fn23024(m, B, ah)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(c)+156))
	m.StepsLeft = b - 1
	Fn23797(m, f, l1, B, C, l3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = c + 224
	m.StepsLeft = b - 1
	ao = Fn23026(m, k, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	l = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if l == 0 {
		goto g
	}
	n = 24576
	if base.B2i32(l2&n != n)|base.B2i32(l&n != 16384) == 0 {
		goto h
	}
	q = l
	E = D
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	m.StepsLeft = b - 1
	az = Fn23796(m, l1, ay, q, E, l4, c+156)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aB {
		goto j
	}
	r = c + 160
	m.StepsLeft = b - 1
	aD = Fn23024(m, r, az)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = c + 12
	aF = *(*int32)(unsafe.Add(a, uint32(c)+156))
	m.StepsLeft = b - 1
	Fn23797(m, s, l1, r, aF, l3)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn23026(m, r, s)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn23018(m, s)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	F = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	G = q & (aM ^ -1)
	if G != 0 {
		goto k
	}
	u = F
l:
	v = l1 + 224 + u<<6
	aN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if O < 0 {
		goto m
	}
	P = O >> 5
n:
	if P == 0 {
		goto c
	}
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25677624
	aP = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aP)
	g = c + 92
	w = 0
	h = c + 12
	m.StepsLeft = b - 1
	aQ = Fn23015(m, g, w, w, h, w, 1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = l1 + 1248 + u*192
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if R < Q {
		goto o
	}
	S = R >> 5
p:
	m.StepsLeft = b - 1
	aT = Fn23056(m, g, x, Q, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aV)
	m.StepsLeft = b - 1
	aW = Fn22999(m, g, h, 0, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 160
	T = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25677624
	m.StepsLeft = b - 1
	Fn23772(m, h, v, U, 3, l4)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23776(m, h, c+80, 3, T, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn23771(m, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn23018(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	d = c + 224
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677624
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	if i&2 != 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a5
	if i < 0 {
		goto r
	}
s:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
b:
	m.StepsLeft = b - 1
	bc = Fn23018(m, c+160)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	be = Fn23018(m, c+224)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
t:
	m.G0 = c + 288
	m.StepsLeft = b
	return
e:
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677624
	goto t
g:
	e = c + 224
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677624
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	if j&2 != 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	if j < 0 {
		goto v
	}
w:
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
d:
	goto b
a:
	m.StepsLeft = b
	return
f:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677624
	goto b
h:
	m.StepsLeft = b - 1
	Fn23797(m, f, l1, k, C, l3|1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn23026(m, k, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ax & -16385
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	if p == 0 {
		goto c
	}
	q = p
	E = o
	goto i
j:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677624
	goto b
k:
	H = F
	I = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	t = H + J
	K = I >> (uint(J) % 32)
	if K != 0 {
		H = t
		I = K
		goto x
	}
	L = 16
	if uint32(L) <= uint32(t) {
		goto y
	}
	N = t
z:
	u = N - 1
	goto l
y:
	N = L
	goto z
m:
	P = aN
	goto n
o:
	S = aS
	goto p
q:
	if l0 == d {
		goto b
	}
	V = i >> 5 << 1
	if V == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+6, c+230, V)
	goto b
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	goto s
u:
	if l0 == e {
		goto d
	}
	W = j >> 5 << 1
	if W == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+6, c+230, W)
	goto d
v:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	goto w
}
func Fn24691(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, U, b, V, x, y, r, W, z, A, B, X, Y, Z, C, aa int32
	var s, h, ab, f, ac, ad, D, ae, af, ag, i, g, E, t, j, ah int32
	var F, G, H, I, k, l, J, n, ai, K, o, aj, L, u, N, ak int32
	var al, am, an, ao, ap, O, aq, ar, as, at, au, av, aw, ax, ay, d int32
	var az, P, aA, Q, e, aB, v, aC, p, R, S, aD, aE, aF, aG, aH int32
	var aI, aJ, q int32
	var T, aK, aL, aM, aN, aO int64
	_, _ = aE, aI
	w = 0
	U = m.G0
	b = U - 192
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < V {
		q = w
		goto b
	}
	x = b + 16
	y = 96
	base.MemoryFill(m, x, int32(0), y)
	m.StepsLeft = c - 1
	r = Fn22006(m, l0, 8491310, x, y, l1)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = 0
	if base.B2i32(z <= A)&base.B2i32(z != -124) == A {
		goto j
	}
	if r <= 0 {
		goto d
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+r))) = uint8(X)
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if T == 32770348699510116 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if base.B2i32(Y^1769234798|(Z^6649449) == 0)|base.B2i32(T == 28538298379954534) != 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	if aK^8028075806769115764|(aL^7102830) != 0 {
		goto e
	}
c:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = b + 128
	m.StepsLeft = c - 1
	h = Fn23152(m, C, aa, s)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	f = Fn23160(m, h, 57588793, 0, s)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad == 7 {
		goto f
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	m.StepsLeft = c - 1
	ae = Fn23153(m, f, b+16, b+12, s)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ag == 7 {
		goto f
	}
	i = ae
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = g - 1
	if uint32(E) <= 94 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if am^1769234798|(an^6649449) != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32770348699510116
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	m.StepsLeft = c - 1
	aq = Fn23153(m, f, b+16, b+12, b+128)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 7 {
		i = aq
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	if f != 0 {
		goto p
	}
q:
	if h == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn23135(m, h)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	q = 0
b:
	m.G0 = b + 192
	m.StepsLeft = c
	return q
a:
	m.StepsLeft = c
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -128
	m.StepsLeft = c - 1
	d = Fn21879(m, 84)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto g
e:
	m.StepsLeft = c - 1
	ax = Fn24692(m, b+16, l1)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = ax
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32770348699510116
	goto c
j:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto d
h:
	if f != 0 {
		goto t
	}
u:
	if h != 0 {
		goto v
	}
w:
	if 95 <= uint32(E) {
		goto r
	}
	goto e
l:
	t = b + 16
	if g <= 0 {
		goto i
	}
	if g&1 != 0 {
		goto x
	}
	G = i
	H = t
	I = g
y:
	if g == 1 {
		goto i
	}
	k = G
	l = H
	J = I + 2
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(n) <= 127 {
		goto A
	}
B:
	K = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if uint32(o) <= 127 {
		goto D
	}
E:
	L = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(L)
	u = 2
	N = J - u
	if u < N {
		k = k + 4
		l = l + u
		J = N
		goto z
	}
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ak))) = uint8(al)
	goto h
x:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(j) <= 127 {
		goto G
	}
H:
	F = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(F)
	G = i + 2
	H = b + 17
	I = g - 1
	goto y
G:
	ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[178])))
	if int32(uint32(ah)>>(uint(j)%32))&1 != 0 {
		F = j
		goto I
	}
	goto H
A:
	ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[178])))
	if int32(uint32(ai)>>(uint(n)%32))&1 != 0 {
		K = n
		goto C
	}
	goto B
D:
	aj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&8188)+uint32(_consts[178])))
	if int32(uint32(aj)>>(uint(o)%32))&1 != 0 {
		L = o
		goto F
	}
	goto E
J:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	if aN^8028075806769115764|(aO^7102830) != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	goto o
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aM != 28538298379954534 {
		goto J
	}
	goto n
p:
	m.StepsLeft = c - 1
	Fn23135(m, f)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
t:
	m.StepsLeft = c - 1
	Fn23135(m, f)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn23135(m, h)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto w
s:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 10
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(d))) = 57588748
	Q = 25677624
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 57588764
	e = b + 128
	aB = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	v = *(*int32)(unsafe.Add(a, uint32(b+124)))
	if v == P {
		goto K
	}
	m.StepsLeft = c - 1
	p = Fn23267(m, v)
	a = m.M
	c = m.StepsLeft
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if p <= 1023 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	S = R | -32
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p + 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	m.StepsLeft = c - 1
	aE = Fn23000(m, d+4, e, 0)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(d)+73)) = aH
	m.StepsLeft = c - 1
	aI = Fn23018(m, e)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = d
	goto b
K:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aC)
	goto N
L:
	S = R&31 | p<<5
	goto M
}
func Fn24761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, j, c, Q, R, k, h, S, l, T, w, x, U, n, V int32
	var W, i, X, Y, Z, o, y, aa, z, ab, ac, ad, p, A, q, e int32
	var B, ae, C, af, D, r, ag, s, E, F, ah, G, ai, aj, H, ak int32
	var I, f, al, J, K, am, d, an, ao, g, ap, aq, L, ar, as, N int32
	var at, au, av, O, aw, ax, ay, t, u, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL int32
	_, _, _ = V, X, aK
	v = 0
	P = m.G0
	j = P + -64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57590156
	m.StepsLeft = b - 1
	c = Fn23012(m, j, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if k < 0 {
		goto h
	}
	h = k >> 5
i:
	if 2 <= h {
		goto j
	}
	if h == 0 {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
b:
	m.StepsLeft = b - 1
	aK = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = j - -64
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto l
	}
	y = o >> 5
m:
	if y == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto o
	}
	z = aa
p:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	switch ab - 35 {
	case 0, 13:
		goto q
	default:
	case 2:
		goto r
	case 27:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
h:
	h = R
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if k&2 != 0 {
		goto t
	}
	l = S
u:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	w = 1
	x = h - w
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l+x<<(uint(w)%32)))))
	if T != U {
		goto k
	}
	n = 0
	m.StepsLeft = b - 1
	V = Fn23015(m, c, x, 1, n, n, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	X = Fn23015(m, c, i, 1, i, i, i)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
t:
	l = l3 + 6
	goto u
l:
	y = Z
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	J = *(*int32)(unsafe.Add(a, uint32(al)+576))
	if J == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	K = Fn21879(m, 356)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if K == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	d = Fn23692(m, K, 0, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ao {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn21879(m, 2848)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	L = Fn23679(m, g, J)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if as <= 0 {
		goto y
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if N != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = O
	if g == O {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aG {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ad {
		f = v
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(ac)+352))
	if p == 0 {
		f = v
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto b
o:
	z = c + 6
	goto p
D:
	q = p + 4
	e = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if B&1 != 0 {
		goto G
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if C&1 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = base.I32_extend16_s(B)
	if D < 0 {
		goto H
	}
	r = D >> 5
I:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.I32_extend16_s(C)
	if s < 0 {
		goto J
	}
	E = s >> 5
K:
	if r != E {
		goto e
	}
	F = e + 4
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto L
	}
	G = ah
M:
	ai = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aj&2 != 0 {
		goto N
	}
	H = ai
O:
	m.StepsLeft = b - 1
	ak = Fn26270(m, H, G, r<<1)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		f = e
		goto c
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I != 0 {
		q = q + 4
		e = I
		goto F
	}
	goto E
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&1 == 0 {
		goto e
	}
	f = e
	goto c
H:
	r = af
	goto I
J:
	E = ag
	goto K
L:
	G = c + 6
	goto M
N:
	H = e + 10
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
d:
	goto B
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)+352))
	u = *(*int32)(unsafe.Add(a, uint32(t)+744))
	if u == 0 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+744)) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aC {
		goto Q
	}
R:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+352))
	m.StepsLeft = b - 1
	Fn24457(m, c, aD+8, 1, l4)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
Q:
	m.StepsLeft = b - 1
	Fn23693(m, d, l4)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aq {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
z:
	m.StepsLeft = b - 1
	at = Fn23694(m, N)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto A
P:
	*(*int32)(unsafe.Add(a, uint32(t)+744)) = L
	goto R
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25327(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, Z, e, aa, h, i, ab, A, j, B, k, l, C, ac int32
	var ad, ae, D, n, af, ag, E, ah, o, F, p, q, r, f, G, s int32
	var t, ai, aj, ak, g, al, H, am, I, an, J, u, ao, v, K, ap int32
	var L, aq, ar, N, as, at, au, av, w, x, O, P, aw, Q, ax, ay int32
	var az, aA, aB, aC, R, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM int32
	var aN, aO, aP, S, T, aQ, d, aR, aS, U, V, aT, W, z, aU, aV int32
	var aW, aX, aY, aZ int32
	var a0 int64
	_, _, _, _, _ = Y, au, az, aI, aY
	X = m.G0
	c = X - 224
	m.G0 = c
	m.StepsLeft = b - 1
	Y = Fn23024(m, l0+336, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+754)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+752)) = uint16(e)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if h < e {
		goto i
	}
	i = h >> 5
j:
	if 0 < i {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+92))
	m.StepsLeft = b - 1
	E = m.T0[ag].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if base.B2i32(o == 0)|base.B2i32(o != F) != 0 {
		s = o
		t = F
		goto f
	}
	p = E + 1
	q = 8694272
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if f == 0 {
		s = f
		t = r
		goto f
	}
	G = 1
	if f == r {
		p = p + G
		q = q + G
		goto m
	}
	s = f
	t = r
f:
	if s-t != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+534))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+532)))
	if ai|(aj^24938) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 57605888
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677624
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	g = l0 + 400
	m.StepsLeft = b - 1
	Fn23057(m, c+12, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+404)))
	if H&1 != 0 {
		goto n
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	J = base.I32_extend16_s(H)
	if J < 0 {
		goto o
	}
	u = J >> 5
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = base.I32_extend16_s(I)
	if v < 0 {
		goto q
	}
	K = v >> 5
r:
	if u != K {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v&2 != 0 {
		goto s
	}
	L = ap
t:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ar&2 != 0 {
		goto u
	}
	N = aq
v:
	m.StepsLeft = b - 1
	as = Fn26270(m, N, L, u<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(as == 0) == 0 {
		goto c
	}
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+754)))
	m.StepsLeft = b - 1
	au = Fn23018(m, c+12)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if at != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if w != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn23001(m, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	i = aa
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if h&2 != 0 {
		goto z
	}
	A = ab
A:
	j = e
	B = i
	k = A
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	C = base.B2i32(l == 39)
	if l == 24180 {
		goto C
	}
D:
	if j&255 != C {
		goto d
	}
	switch l - 109 {
	case 0:
		goto E
	default:
	case 6:
		goto F
	}
d:
	D = B - 1
	if D != 0 {
		j = j ^ C
		B = D
		k = k + 2
		goto B
	}
	goto l
z:
	A = l0 + 342
	goto A
C:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+754)) = uint8(ac)
	goto D
F:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+753)) = uint8(ae)
	goto d
E:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+752)) = uint8(ad)
	goto d
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if aB&1 == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+754)))
	if aC == 0 {
		goto b
	}
	R = 75679928
	aD = *(*int32)(unsafe.Add(a, _consts[184]))
	if aD != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[184]))
	if aE != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if aF == 0 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, _consts[184]))
	if aH != 0 {
		goto e
	}
	aI = 75676948
	aJ = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = R
	*(*int32)(unsafe.Add(a, _consts[185])) = aJ
	*(*int32)(unsafe.Add(a, _consts[184])) = R
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if aK == 0 {
		goto I
	}
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+728)))
	if aP != 0 {
		goto K
	}
	S = aN + aO
L:
	m.StepsLeft = b - 1
	T = Fn21985(m, c+12, l0+532, l0+550, S, 8565018)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	m.StepsLeft = b - 1
	d = Fn25298(m, T, c+216)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aS <= 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	aY = Fn21981(m, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	az = Fn23018(m, c+12)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if am&1 != 0 {
		goto w
	}
	goto c
o:
	u = an
	goto p
q:
	K = ao
	goto r
s:
	L = c + 18
	goto t
u:
	N = l0 + 406
	goto v
x:
	x = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = w + x
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto P
	}
Q:
	Q = x + 4
	if Q != 152 {
		x = Q
		goto O
	}
	m.StepsLeft = b - 1
	Fn21881(m, w)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = 0
	goto y
P:
	m.StepsLeft = b - 1
	Fn23400(m, P)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	goto Q
G:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	aG = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(aG)
	goto H
I:
	m.StepsLeft = b - 1
	y = Fn21879(m, 152)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if y != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = y
	goto J
R:
	base.MemoryFill(m, y, int32(0), int32(152))
	goto S
K:
	S = 9104265
	goto L
M:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if U == 255 {
		goto T
	}
	V = U
U:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	W = aT + base.I32_extend8_s(V)<<2
	z = *(*int32)(unsafe.Add(a, uint32(W)))
	if d == z {
		goto V
	}
	if z != 0 {
		goto W
	}
h:
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	if d != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV + 1
	}
V:
	m.StepsLeft = b - 1
	Fn23401(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4544(m, g, 57605888, -1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto N
T:
	V = 38
	goto U
W:
	m.StepsLeft = b - 1
	Fn23400(m, z)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn25681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, U, V, W, d, X, Y, Z, y, aa, g, z, A, ab, ac int32
	var ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, j, B, ao, C int32
	var p, D, ap, q, r, s, aq, ar, as, at, au, e, av, t, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, E, aF, u, k, aG, aH, aI, F, G int32
	var aJ, H, I, aK, aL, aM, aN, aO, aP, aQ, J, K, aR, h, L, N int32
	var aS, aT, aU, v, O, aV, l, f, aW, P, i, aX, w, aY, x, aZ int32
	var Q, R, a0, n, a1, a2, S int32
	var a3 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, ae, aj, al, ar, at, az, aB, aK, aM, aP, a1
	T = m.G0
	c = T - 160
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U <= 0 {
		goto g
	}
	S = -1
h:
	m.G0 = c + 160
	m.StepsLeft = b
	return S
g:
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25677624
	if l2|l3 != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn26041(m, l0, 57585032, 57561824, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	e = Fn26041(m, l0, 57585032, 57601984, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	switch l1 - 6 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	n = -1
c:
	m.StepsLeft = b - 1
	a1 = Fn23018(m, c+88)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	S = n
	goto h
i:
	m.StepsLeft = b - 1
	Fn23051(m, c+88, l2, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	v = c + 88
	O = c + 20
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if l < 0 {
		goto n
	}
	f = l >> 5
o:
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aW <= 0 {
		goto p
	}
	Q = f
q:
	R = Q
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	n = R
	goto c
s:
	K = c + 88
	aR = m.G0
	h = aR - 16
	m.G0 = h
	L = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if L != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn23001(m, K)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
v:
	m.G0 = h + 16
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	n = -1
	goto c
k:
	switch l1 {
	case 0:
		goto s
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	n = -1
	goto c
A:
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25677624
	j = d + 338
	if j == 0 {
		goto B
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ao == 0 {
		goto C
	}
	C = 0
	p = d + 340
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C + 1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ap != 0 {
		C = D
		p = p + 2
		goto D
	}
	q = D
	r = j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	s = c + 24
	m.StepsLeft = b - 1
	Fn23057(m, s, c+8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn23026(m, c+88, s)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn23018(m, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	o = c + 24
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+216))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, o, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn23026(m, c+88, o)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn23018(m, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	ae = Fn23735(m, d, c+88)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
x:
	y = c + 88
	aa = m.G0
	g = aa - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if z != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn23001(m, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
G:
	m.G0 = g + 16
	goto b
w:
	m.StepsLeft = b - 1
	Y = Fn23733(m, d, c+88)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	A = 1
	m.StepsLeft = b - 1
	Fn24236(m, z+752, A, A, y, g+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ac <= 0 {
		goto G
	}
	goto F
B:
	B = 0
	q = B
	r = B
	goto e
C:
	q = 0
	r = j
	goto e
m:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+152))
	m.StepsLeft = b - 1
	E = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if E <= 0 {
		goto b
	}
	u = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c + 24
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+156))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32))(m, k, e, u)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = c + 88
	G = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if H < G {
		goto I
	}
	I = H >> 5
J:
	m.StepsLeft = b - 1
	aK = Fn23056(m, F, k, G, I)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn23018(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aO)
	m.StepsLeft = b - 1
	aP = Fn22999(m, F, k, 0, 1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	J = u + 1
	if E != J {
		u = J
		goto H
	}
	goto b
l:
	t = c + 24
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+192))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, t, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn23026(m, c+88, t)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn23018(m, t)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
I:
	I = aJ
	goto J
t:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	m.StepsLeft = b - 1
	Fn24236(m, L+752, 1, N, K, h+12)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT <= 0 {
		goto v
	}
	goto u
n:
	f = aV
	goto o
p:
	P = 0
	if l&1|base.B2i32(l3 < P) == P {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	R = f
	goto r
M:
	if base.B2i32(l3 < f)|base.B2i32(f <= 0) != 0 {
		x = i
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if l&2 != 0 {
		goto N
	}
	w = aX
O:
	if w == i {
		x = i
		goto f
	}
	m.StepsLeft = b - 1
	Fn23277(m, i, w, f)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	x = aY
f:
	m.StepsLeft = b - 1
	aZ = Fn23281(m, x, l3, f, l4)
	a = m.M
	b = m.StepsLeft
	Q = aZ
	goto q
K:
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i|base.B2i32(l3 == 0) != 0 {
		goto M
	}
	goto L
N:
	w = c + 94
	goto O
}
func Fn26262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, au, d, i, s, S, av, f, aw, ax, T, U, ay, V, az, aA int32
	var aB, aC, t, W, E, X, F, j, G, u, Y, Z, aa, ab, e, k int32
	var g, H, l, v, ac, aD, h, aE, aF, aG, ad, aH, aI, aJ, aK, w int32
	var ae, af, ag, I, n, J, K, x, ah, ai, aj, ak, al, o, p, q int32
	var L, N, y, am, z, an, ao, c, ap, A, aL, r, O, aq, ar, P int32
	var Q, B, as, aM, at, C, D, aN int32
	R = 0
	au = m.G0
	d = au - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(i == R)&base.B2i32(s == 1) != 0 {
		goto e
	}
	S = l6 + l4<<2
	av = *(*int32)(unsafe.Add(b, uint32(S)))
	f = l0 - av
	m.StepsLeft = a - 1
	aw = Fn15553(m, f, l0, l2)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto e
	}
	T = 0
	U = T - l1
	if l5|base.B2i32(l4 < 2) == T {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	t = base.I32_ctz(s - 1)
	if t != 0 {
		goto l
	}
	W = base.I32_ctz(i)
	if W == 0 {
		goto m
	}
	E = W + 32
n:
	F = E
	j = E - 32
	G = i
	u = R
f:
	Y = l4 + F
	Z = int32(uint32(u) >> (uint(j) % 32))
	aa = 0
	ab = int32(int64(u<<(uint(32-j)%32)) | int64(int32(uint32(G)>>(uint(j)%32))))
	if base.B2i32(Z == aa)&base.B2i32(ab == 1) == aa {
		goto o
	}
	L = Y
	N = f
	y = 2
p:
	am = d + y<<2
	*(*int32)(unsafe.Add(b, uint32(am))) = d + 240
	if l1 == 0 {
		C = L
		D = N
		goto b
	}
	z = l1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(d)))
	ao = 256
	if uint32(ao) <= uint32(z) {
		goto r
	}
	c = z
s:
	ap = 0
	A = base.B2i32(c == ap)
	if A == ap {
		goto t
	}
u:
	r = d
	O = an
	aq = y & -2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = r + 4
	P = *(*int32)(unsafe.Add(b, uint32(ar)))
	if A == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(r))) = O + c
	Q = r + 8
	B = *(*int32)(unsafe.Add(b, uint32(Q)))
	if A == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(ar))) = c + P
	as = aq - 2
	if as != 0 {
		r = Q
		O = B
		aq = as
		goto v
	}
	if y&1 != 0 {
		goto A
	}
B:
	at = z - c
	if at != 0 {
		z = at
		goto q
	}
	C = L
	D = N
b:
	m.StepsLeft = a - 1
	Fn26261(m, D, l1, l2, C, l6)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
C:
	m.G0 = d + 496
	m.StepsLeft = a
	return
m:
	X = 0
	F = X
	j = X
	G = s
	u = i
	goto f
c:
	C = l4
	D = l0
	goto b
e:
	if l5 != 0 {
		goto C
	}
	goto c
a:
	m.StepsLeft = a
	return
j:
	ay = *(*int32)(unsafe.Add(b, uint32(S-8)))
	V = l0 + U
	m.StepsLeft = a - 1
	az = Fn15553(m, V, f, l2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto c
	}
	m.StepsLeft = a - 1
	aB = Fn15553(m, V-ay, f, l2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto c
	}
	goto k
l:
	if 31 < uint32(t) {
		E = 32
		goto n
	}
	F = t
	j = t
	G = s
	u = i
	goto f
o:
	e = Y
	k = Z
	g = f
	H = d | 8
	l = 2
	v = ab
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = l6 + e<<2
	aD = *(*int32)(unsafe.Add(b, uint32(ac)))
	h = g - aD
	m.StepsLeft = a - 1
	aE = Fn15553(m, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto E
	}
	if e < 2 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(b, uint32(ac-8)))
	ad = g + U
	m.StepsLeft = a - 1
	aH = Fn15553(m, ad, h, l2)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	m.StepsLeft = a - 1
	aJ = Fn15553(m, ad-aG, h, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto g
	}
	o = e
	p = g
	q = l
d:
	if uint32(q) < 2 {
		C = o
		D = p
		goto b
	}
	L = o
	N = p
	y = q
	goto p
E:
	o = e
	p = g
	q = l
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(H))) = h
	w = base.I32_ctz(v - 1)
	if w == 0 {
		goto G
	}
	ag = 32
	if uint32(ag) <= uint32(w) {
		I = ag
		goto h
	}
	n = w
	J = v
	K = w
	x = k
i:
	ah = 1
	ai = l + ah
	aj = e + K
	ak = int32(int64(x<<(uint(32-n)%32)) | int64(int32(uint32(J)>>(uint(n)%32))))
	al = int32(uint32(x) >> (uint(n) % 32))
	if base.B2i32(ak != ah)|al != 0 {
		e = aj
		k = al
		g = h
		H = H + 4
		l = ai
		v = ak
		goto D
	}
	o = aj
	p = h
	q = ai
	goto d
F:
	o = e
	p = g
	q = l
	goto d
h:
	n = I - 32
	J = k
	K = I
	x = 0
	goto i
G:
	ae = base.I32_ctz(k)
	if ae == 0 {
		af = 0
		n = af
		J = v
		K = af
		x = k
		goto i
	}
	I = ae + 32
	goto h
r:
	c = ao
	goto s
t:
	aL = *(*int32)(unsafe.Add(b, uint32(am)))
	base.MemoryCopy(m, aL, an, c)
	goto u
w:
	base.MemoryCopy(m, O, P, c)
	goto x
y:
	base.MemoryCopy(m, P, B, c)
	goto z
A:
	if A == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(b, uint32(Q))) = B + c
	goto B
H:
	aM = *(*int32)(unsafe.Add(b, uint32(r+12)))
	base.MemoryCopy(m, B, aM, c)
	goto I
}
func Fn26263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var R, ar, a, w, n, S, as, at, T, x, au, av, U, e, V, d int32
	var o, y, i, W, X, aw, z, Y, Z, f, ax, ay, az, aa, ab, aA int32
	var ac, p, A, ad, B, j, q, C, D, E, r, F, aB, ae, af, ag int32
	var g, h, k, s, t, ah, ai, aj, ak, G, al, u, H, I, aC, am int32
	var aD, an, J, aE, aF, aG, K, L, N, l, v, ao, ap, O, P, Q int32
	var aq int32
	_ = aA
	R = 0
	ar = m.G0
	a = ar - 208
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1
	w = l1 * l2
	if w == R {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	n = a + 16
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = n + 4
	as = *(*int32)(unsafe.Add(b, uint32(S)))
	at = *(*int32)(unsafe.Add(b, uint32(n)))
	T = as + (at + l2)
	*(*int32)(unsafe.Add(b, uint32(n+8))) = T
	if uint32(T) < uint32(w) {
		n = S
		goto f
	}
	x = w - l2
	if x <= 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(b, uint32(a)+12))
	av = *(*int32)(unsafe.Add(b, uint32(a)+8))
	U = 1
	e = U
	V = au
	d = U
	o = R
	y = x
	i = l0
	W = av
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 3
	if e&X == X {
		goto i
	}
	Z = a + 16
	f = d - 1
	ax = *(*int32)(unsafe.Add(b, uint32(Z+f<<2)))
	if uint32(y) <= uint32(ax) {
		goto j
	}
	m.StepsLeft = c - 1
	Fn26261(m, i, l2, l3, d, a+16)
	b = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	if d == 1 {
		goto l
	}
	aA = base.B2i32(31 < uint32(f))
	if 31 < uint32(f) {
		goto m
	}
	ac = V
n:
	if 31 < uint32(f) {
		goto o
	}
	p = f
p:
	if 31 < uint32(f) {
		goto q
	}
	A = e
r:
	ad = int32(int64(ac<<(uint(p)%32)) | int64(int32(uint32(A)>>(uint(32-p)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ad
	B = A << (uint(p) % 32)
	j = ad
	q = 1
d:
	C = B | 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = C
	D = i + l2
	if uint32(D) < uint32(x+l0) {
		e = C
		V = j
		d = q
		o = j
		y = y - l2
		i = D
		W = C
		goto h
	}
	E = j
	r = q
	F = D
s:
	m.StepsLeft = c - 1
	Fn26262(m, F, l2, l3, a+8, r, 0, a+16)
	b = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ae = 1
	af = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if base.B2i32(r != ae)|base.B2i32(af != ae)|E == 0 {
		goto c
	}
	ag = 0 - l2
	g = af
	h = E
	k = r
	s = F + ag
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k <= 1 {
		goto u
	}
	ak = int32(uint32(g) >> 30)
	G = 2
	al = ak | h<<(uint(G)%32)
	u = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(al) >> (uint(u) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g<<(uint(u)%32)&2147483646 | ak<<31 ^ 3
	H = a + 16
	I = k - G
	aC = *(*int32)(unsafe.Add(b, uint32(H+I<<(uint(G)%32))))
	am = a + 8
	m.StepsLeft = c - 1
	Fn26262(m, s-aC, l2, l3, am, k-u, u, H)
	b = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = al&-2 | int32(uint32(an)>>31)
	J = 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = an<<(uint(J)%32) | J
	m.StepsLeft = c - 1
	Fn26262(m, s, l2, l3, am, I, J, H)
	b = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(a)+12))
	aG = *(*int32)(unsafe.Add(b, uint32(a)+8))
	O = aG
	P = aF
	Q = I
v:
	aq = 1
	if P|(base.B2i32(Q != aq)|base.B2i32(O != aq)) != 0 {
		g = O
		h = P
		k = Q
		s = s + ag
		goto t
	}
c:
	m.G0 = a + 208
	m.StepsLeft = c
	return
g:
	E = 0
	r = 1
	F = l0
	goto s
i:
	m.StepsLeft = c - 1
	Fn26261(m, i, l2, l3, d, a+16)
	b = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		z = 2
		Y = int32(uint32(o) >> (uint(z) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = Y
		B = o<<30 | int32(uint32(e)>>(uint(z)%32))
		j = Y
		q = d + z
		goto d
	}
a:
	m.StepsLeft = c
	return
j:
	m.StepsLeft = c - 1
	Fn26262(m, i, l2, l3, a+8, d, 0, Z)
	b = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
l:
	aa = 1
	ab = o<<(uint(aa)%32) | int32(uint32(e)>>31)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ab
	B = e << (uint(aa) % 32)
	j = ab
	q = 0
	goto d
m:
	ac = W
	goto n
o:
	p = d - 33
	goto p
q:
	A = 0
	goto r
b:
	ao = int32(uint32(v) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ao
	ap = int32(int64(v<<(uint(32-l)%32)) | int64(int32(uint32(L)>>(uint(l)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ap
	O = ap
	P = ao
	Q = k + N
	goto v
e:
	L = h
	N = K
	l = K - 32
	v = 0
	goto b
u:
	t = base.I32_ctz(g - 1)
	if t == 0 {
		goto w
	}
	aj = 32
	if uint32(aj) <= uint32(t) {
		K = aj
		goto e
	}
	L = g
	N = t
	l = t
	v = h
	goto b
w:
	ah = base.I32_ctz(h)
	if ah == 0 {
		ai = 0
		L = g
		N = ai
		l = ai
		v = h
		goto b
	}
	K = ah + 32
	goto e
}
