package p98

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p92"
	"unsafe"
)

func Fn1499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, ah, ai, aV, aj, r, aW, aX, ak, al, aY, am, an, aZ, s, t int32
	var u, v, a0, w, a1, a2, f, ao, d, e, x, j, a3, a4, c, ap int32
	var y, a5, n, aq, o, ar, z, A, B, C, a6, a7, as, at, D, au int32
	var av, E, F, G, H, a8, a9, aw, ax, I, ba, p, q, ay, J, K int32
	var L, N, bb, bc, az, aA, O, aB, aC, P, Q, R, S, bd, be, aD int32
	var aE, T, bf, U, aF, aG, V, W, X, Y, bg, bh, aH, aI, Z, aJ int32
	var bi, bj, aK, bk, bl, aL, bm, aM, aN, aa, ab, ac, ad, bn, bo, aO int32
	var aP, ae, aQ, bp, bq, g, h, i, af, aR, br, aS, aT, ag, aU, k int32
	var bs, bt, bu, bv, bw, bx, by int32
	_ = bt
	l = 0
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ah-3) <= 4294967293 {
		goto p
	}
	r = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aW == 6 {
		goto q
	}
	ak = 1
	m.StepsLeft = a - 1
	al = Fn9632(m, r, ak)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if al != 0 {
		am = al
		goto d
	}
	s = 9
	t = ak
	u = r
	v = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, s, t, 0, v, u)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	k = Fn1406(m, l2, 8844020, 5)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bt = Fn1414(m, k, am)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aS != 0 {
		goto r
	}
	if aU&1 != 0 {
		goto s
	}
g:
	m.StepsLeft = a
	return k
t:
	w = *(*int32)(unsafe.Add(b, uint32(an)))
	a1 = *(*int32)(unsafe.Add(b, uint32(w)+20))
	a2 = *(*int32)(unsafe.Add(b, uint32(w)+16))
	f = a2
	ao = 0
	d = -1
	e = l
	x = a1
	j = l
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == 0 {
		goto v
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(w)+8)))
	if a3&4 != 0 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(f)+20))
	c = a4
	ap = f + 24
x:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if y == 0 {
		g = d
		h = e
		i = j
		goto b
	}
	if c != 0 {
		goto y
	}
	if y != 6 {
		g = d
		h = e
		i = j
		goto b
	}
	aL = *(*int32)(unsafe.Add(b, uint32(f)))
	bm = *(*int32)(unsafe.Add(b, uint32(aL)+12))
	if bm != 7 {
		g = d
		h = e
		i = j
		goto b
	}
	aM = aL + 16
	aN = 8847643
	if aM == aN {
		goto z
	}
	aa = aM
	ab = aN
	ac = 7
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == 0 {
		goto B
	}
	ad = 1
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(bo)+uint32(_consts[0]))))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(bn)+uint32(_consts[0]))))
	if aO == aP {
		aa = aa + ad
		ab = ab + ad
		ac = ac - ad
		goto A
	}
	ae = aO - aP
h:
	if ae != 0 {
		g = d
		h = e
		i = j
		goto b
	}
	aQ = f
C:
	m.StepsLeft = a - 1
	bp = Fn11884(m, aQ)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = d
	h = 0
	i = bp
b:
	f = ap
	ao = c
	d = g
	e = h
	x = x - 1
	j = i
	goto u
p:
	ai = 1
	m.StepsLeft = a - 1
	Fn9614(m, ai, 2)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		aj = 0
		s = ai
		t = aj
		u = l
		v = aj
		goto e
	}
a:
	m.StepsLeft = a
	return 0
d:
	if ah == 1 {
		goto D
	}
	an = l0 - -64
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aZ == 7 {
		goto t
	}
	s = 9
	t = 2
	u = an
	v = 6
	goto e
q:
	aX = *(*int32)(unsafe.Add(b, uint32(r)))
	am = aX
	goto d
D:
	aS = 0
	aT = -1
	ag = l
	aU = l
	goto f
v:
	af = 0
	if base.B2i32(e == af)|base.B2i32(af < d) != 0 {
		aS = base.B2i32(e != af)
		aT = d
		ag = e
		aU = j
		goto f
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn9114(m, aR, 2, 8991791, aR)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
w:
	c = ao
	ap = f + 16
	goto x
y:
	if y == 10 {
		goto E
	}
	n = f
F:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aq != 2 {
		p = aq
		goto i
	}
	o = c + 16
	ar = 8844367
	if o == ar {
		goto G
	}
	z = o
	A = ar
	B = 2
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto I
	}
	C = 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(a7)+uint32(_consts[0]))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(a6)+uint32(_consts[0]))))
	if as == at {
		z = z + C
		A = A + C
		B = B - C
		goto H
	}
	D = as - at
j:
	if D == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if au != 2 {
		p = au
		goto i
	}
	av = 8843619
	if o == av {
		goto J
	}
	E = o
	F = av
	G = 2
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto L
	}
	H = 1
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[0]))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(a8)+uint32(_consts[0]))))
	if aw == ax {
		E = E + H
		F = F + H
		G = G - H
		goto K
	}
	I = aw - ax
k:
	if I == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = ba
i:
	if p != 4 {
		U = p
		goto l
	}
	q = c + 16
	ay = 8854592
	if q == ay {
		goto M
	}
	J = q
	K = ay
	L = 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == 0 {
		goto O
	}
	N = 1
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[0]))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(bb)+uint32(_consts[0]))))
	if az == aA {
		J = J + N
		K = K + N
		L = L - N
		goto N
	}
	O = az - aA
m:
	if O == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aB != 4 {
		U = aB
		goto l
	}
	aC = 8854587
	if q == aC {
		goto P
	}
	P = q
	Q = aC
	R = 4
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R == 0 {
		goto R
	}
	S = 1
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(be)+uint32(_consts[0]))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(bd)+uint32(_consts[0]))))
	if aD == aE {
		P = P + S
		Q = Q + S
		R = R - S
		goto Q
	}
	T = aD - aE
n:
	if T == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(b, uint32(c)+12))
	U = bf
l:
	if U != 7 {
		g = d
		h = e
		i = j
		goto b
	}
	aF = c + 16
	aG = 8847643
	if aF == aG {
		goto S
	}
	V = aF
	W = aG
	X = 7
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X == 0 {
		goto U
	}
	Y = 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(bh)+uint32(_consts[0]))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+uint32(_consts[0]))))
	if aH == aI {
		V = V + Y
		W = W + Y
		X = X - Y
		goto T
	}
	Z = aH - aI
o:
	if Z == 0 {
		aQ = n
		goto C
	}
	g = d
	h = e
	i = j
	goto b
E:
	a5 = *(*int32)(unsafe.Add(b, uint32(f)))
	n = a5 + 8
	goto F
c:
	aJ = c + 16
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if bi == 4 {
		goto V
	}
	aK = 0
	m.StepsLeft = a - 1
	bk = Fn11857(m, n, aK)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = bk
	h = aJ
	i = aK
	goto b
G:
	D = 0
	goto j
I:
	D = 0
	goto j
J:
	I = 0
	goto k
L:
	I = 0
	goto k
M:
	O = 0
	goto m
O:
	O = 0
	goto m
P:
	T = 0
	goto n
R:
	T = 0
	goto n
S:
	Z = 0
	goto o
U:
	Z = 0
	goto o
V:
	bj = *(*int32)(unsafe.Add(b, uint32(n)))
	g = bj
	h = aJ
	i = 0
	goto b
z:
	ae = 0
	goto h
B:
	ae = 0
	goto h
r:
	m.StepsLeft = a - 1
	bv = Fn26287(m, ag)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1407(m, k, ag, bv)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1410(m, k, aT)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
s:
	m.StepsLeft = a - 1
	Fn1407(m, k, 8847643, 7)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, aQ, al, r, aR, aS, am, an, aT, ao, aU, u, v, w, x int32
	var aV, ap, y, aW, aq, z, aX, aY, aZ, p, A, f, g, h, i, a0 int32
	var j, ar, d, as, B, C, D, E, a1, a2, at, au, F, av, aw, G int32
	var H, I, J, a3, a4, ax, ay, K, a5, az, aA, L, N, O, P, a6 int32
	var a7, aB, aC, Q, aD, aE, R, S, T, U, a8, a9, aF, aG, V, ba int32
	var aH, aI, W, X, Y, Z, bb, bc, aJ, aK, aa, bd, q, aL, aM, ab int32
	var ac, ad, ae, be, bf, aN, aO, af, k, l, n, o, ag, ah, ai, aj int32
	var aP, e, bg, bh, bi, bj, bk, bl, bm, s, ak, bn, bo, bp, bq int32
	_ = bh
	c = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(t) <= 2 {
		goto n
	}
	r = l0 + 48
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aR == 6 {
		goto o
	}
	am = 1
	m.StepsLeft = a - 1
	an = Fn9632(m, r, am)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if an != 0 {
		ao = an
		goto e
	}
	u = am
	v = r
	w = 9
	x = 4
f:
	m.StepsLeft = a - 1
	Fn9615(m, w, u, 0, x, v)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
p:
	ap = 1
	y = t - ap
	if y&ap == 0 {
		ag = c
		ah = c
		ai = c
		aj = c
		aP = c
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aW != 7 {
		goto d
	}
	aq = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	aX = *(*int32)(unsafe.Add(b, uint32(z)+8))
	aY = *(*int32)(unsafe.Add(b, uint32(z)+16))
	aZ = *(*int32)(unsafe.Add(b, uint32(z)+20))
	p = aY
	A = aZ
	f = c
	g = c
	h = c
	i = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		ag = aq
		ah = f
		ai = g
		aj = h
		aP = i
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(p+8))))
	if a0 != 6 {
		k = f
		l = g
		n = h
		o = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(p)))
	ar = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if ar != 2 {
		q = ar
		goto c
	}
	d = j + 16
	as = 8843706
	if d == as {
		goto r
	}
	B = d
	C = as
	D = 2
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto t
	}
	E = 1
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(a2)+uint32(_consts[0]))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[0]))))
	if at == au {
		B = B + E
		C = C + E
		D = D - E
		goto s
	}
	F = at - au
h:
	if F != 0 {
		goto u
	}
v:
	a5 = *(*int32)(unsafe.Add(b, uint32(p)))
	k = a5
	l = g
	n = h
	o = i
b:
	p = p + (aX<<(uint(aq)%32)&8 ^ 24)
	A = A - 1
	f = k
	g = l
	h = n
	i = o
	goto q
n:
	m.StepsLeft = a - 1
	Fn9614(m, 3, -1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		al = 0
		u = al
		v = c
		w = 1
		x = al
		goto f
	}
a:
	m.StepsLeft = a
	return 0
e:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if aU&8 == 0 {
		goto p
	}
	u = t
	v = r
	w = 10
	x = 0
	goto f
o:
	aS = *(*int32)(unsafe.Add(b, uint32(r)))
	ao = aS
	goto e
d:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	e = Fn1406(m, l2, 8921043, 4)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bh = Fn1414(m, e, ao)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ah != 0 {
		goto w
	}
x:
	if ai != 0 {
		goto y
	}
z:
	if aP != 0 {
		goto A
	}
B:
	if aj != 0 {
		goto C
	}
D:
	s = ag<<4 + l0 + 80
	ak = ag
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y <= ak {
		goto F
	}
	m.StepsLeft = a - 1
	bn = Fn1465(m, e, s-16)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn596(m, e)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
c:
	if q != 4 {
		k = f
		l = g
		n = h
		o = i
		goto b
	}
	aL = j + 16
	aM = 8878165
	if aL == aM {
		goto H
	}
	ab = aL
	ac = aM
	ad = 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad == 0 {
		goto J
	}
	ae = 1
	be = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(bf)+uint32(_consts[0]))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(be)+uint32(_consts[0]))))
	if aN == aO {
		ab = ab + ae
		ac = ac + ae
		ad = ad - ae
		goto I
	}
	af = aN - aO
i:
	if af != 0 {
		k = f
		l = g
		n = h
		o = i
		goto b
	}
	if y != 3 {
		goto d
	}
	k = f
	l = g
	n = 1
	o = i
	goto b
K:
	az = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if az != 2 {
		q = az
		goto c
	}
	aA = 8852041
	if d == aA {
		goto L
	}
	L = d
	N = aA
	O = 2
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto N
	}
	P = 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(a7)+uint32(_consts[0]))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(a6)+uint32(_consts[0]))))
	if aB == aC {
		L = L + P
		N = N + P
		O = O - P
		goto M
	}
	Q = aB - aC
j:
	if Q != 0 {
		goto O
	}
P:
	ba = *(*int32)(unsafe.Add(b, uint32(p)))
	k = f
	l = ba
	n = h
	o = i
	goto b
r:
	F = 0
	goto h
t:
	F = 0
	goto h
u:
	av = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if av != 2 {
		q = av
		goto c
	}
	aw = 8843472
	if d == aw {
		goto Q
	}
	G = d
	H = aw
	I = 2
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		goto S
	}
	J = 1
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(a4)+uint32(_consts[0]))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(a3)+uint32(_consts[0]))))
	if ax == ay {
		G = G + J
		H = H + J
		I = I - J
		goto R
	}
	K = ax - ay
k:
	if K != 0 {
		goto K
	}
	goto v
Q:
	K = 0
	goto k
S:
	K = 0
	goto k
T:
	aH = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if aH != 2 {
		q = aH
		goto c
	}
	aI = 8900376
	if d == aI {
		goto U
	}
	W = d
	X = aI
	Y = 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 0 {
		goto W
	}
	Z = 1
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[0]))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(bb)+uint32(_consts[0]))))
	if aJ == aK {
		W = W + Z
		X = X + Z
		Y = Y - Z
		goto V
	}
	aa = aJ - aK
l:
	if aa == 0 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(b, uint32(j)+12))
	q = bd
	goto c
L:
	Q = 0
	goto j
N:
	Q = 0
	goto j
O:
	aD = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if aD != 2 {
		q = aD
		goto c
	}
	aE = 8853145
	if d == aE {
		goto Y
	}
	R = d
	S = aE
	T = 2
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 0 {
		goto aa
	}
	U = 1
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[0]))))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(a8)+uint32(_consts[0]))))
	if aF == aG {
		R = R + U
		S = S + U
		T = T - U
		goto Z
	}
	V = aF - aG
m:
	if V != 0 {
		goto T
	}
	goto P
Y:
	V = 0
	goto m
aa:
	V = 0
	goto m
U:
	aa = 0
	goto l
W:
	aa = 0
	goto l
X:
	k = f
	l = g
	n = h
	o = 1
	goto b
H:
	af = 0
	goto i
J:
	af = 0
	goto i
w:
	m.StepsLeft = a - 1
	Fn1409(m, e, ah)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = a - 1
	Fn1409(m, e, ai)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = a - 1
	Fn1407(m, e, 8900376, 2)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = a - 1
	Fn1407(m, e, 8878165, 4)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto D
F:
	if aj != 0 {
		goto ab
	}
ac:
	m.StepsLeft = a
	return e
G:
	m.StepsLeft = a - 1
	Fn1419(m, e, s)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	s = s + 32
	ak = ak + 2
	goto E
ab:
	*(*int64)(unsafe.Add(b, uint32(e)+20)) = 19
	goto ac
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	c := m.StepsLeft
	a := m.M
	var t, h, n, f, o, U, i, u, b, p, v, q, d, w, x, y int32
	var z, A, g, B, C, D, j, E, F, V, G, H, I, J, W, X int32
	var k, e, r, K, Y, L, N, s, O, P, Z, l, Q, R, S, T int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int64
	t = l1
	h = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if l4 != h {
			n = *(*int32)(unsafe.Add(a, uint32(l11)))
			f = l3 + h<<4
			o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
			U = int32(*(*uint8)(unsafe.Add(a, uint32(l7+o))))
			i = n + U
			*(*int32)(unsafe.Add(a, uint32(l11))) = i
			u = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
			aa = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
			b = *(*int32)(unsafe.Add(a, uint32(f)))
			p = *(*int32)(unsafe.Add(a, uint32(f)+4))
			v = l12 + int32(uint32(n)>>3)
			ab = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
			ac = int64(*(*uint16)(unsafe.Add(a, uint32(l8+o<<1))))
			*(*int64)(unsafe.Add(a, uint32(v))) = ab | ac<<(uint(base.I64_extend_i32_u(n&7))%64)
			q = p & 33554431
			d = q + base.I32_extend8_s(int32(uint32(p)>>24)&128|int32(uint32(p)>>25))
			if uint32(b) < 6 {
				g = b
			} else {
				if uint32(b) <= 129 {
					w = 2
					x = b - w
					y = 1
					z = base.I32_clz(x) ^ 31 - y
					g = int32(uint32(x)>>(uint(z)%32)) + z<<(uint(y)%32) + w
				} else {
					if uint32(b) <= 2113 {
						g = base.I32_clz(b-66) ^ 31 + 10
					} else {
						if uint32(b) < 6210 {
							g = 21
						} else {
							if uint32(b) < 22594 {
								A = 22
							} else {
								A = 23
							}
							g = A
						}
					}
				}
			}
			if uint32(d) <= 9 {
				j = d + 65534
			} else {
				if uint32(d) <= 133 {
					B = d - 6
					C = 1
					D = base.I32_clz(B) ^ 31 - C
					j = int32(uint32(B)>>(uint(D)%32)) + D<<(uint(C)%32) + 4
				} else {
					if 2117 < uint32(d) {
						j = 23
					} else {
						j = base.I32_clz(d-70) ^ 31 + 12
					}
				}
			}
			E = 2
			F = j << (uint(E) % 32) & 262140
			V = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
			G = g << (uint(E) % 32)
			H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
			I = V + (H + i)
			*(*int32)(unsafe.Add(a, uint32(l11))) = I
			J = l12 + int32(uint32(i)>>3)
			ad = int64(*(*uint8)(unsafe.Add(a, uint32(J))))
			W = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
			X = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
			*(*int64)(unsafe.Add(a, uint32(J))) = ad | (base.I64_extend_i32_u(b-W)|base.I64_extend_i32_u(d-X)<<(uint(base.I64_extend_i32_u(H))%64))<<(uint(base.I64_extend_i32_u(i&7))%64)
			k = t
			e = I
			r = b
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if r != 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k&l2))))
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(l5+K))))
					L = e + Y
					*(*int32)(unsafe.Add(a, uint32(l11))) = L
					N = l12 + int32(uint32(e)>>3)
					ae = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
					s = 1
					af = int64(*(*uint16)(unsafe.Add(a, uint32(l6+K<<(uint(s)%32)))))
					*(*int64)(unsafe.Add(a, uint32(N))) = ae | af<<(uint(base.I64_extend_i32_u(e&7))%64)
					k = k + s
					e = L
					r = r - s
					continue
				}
				break
				break
			}
			O = 0
			if base.B2i32(q == O)|base.B2i32(uint32(o) < 128) == O {
				P = u & 1023
				Z = int32(*(*uint8)(unsafe.Add(a, uint32(l9+P))))
				l = e + Z
				*(*int32)(unsafe.Add(a, uint32(l11))) = l
				Q = 3
				R = l12 + int32(uint32(e)>>(uint(Q)%32))
				ag = int64(*(*uint8)(unsafe.Add(a, uint32(R))))
				ah = int64(*(*uint16)(unsafe.Add(a, uint32(l10+P<<1))))
				S = 7
				*(*int64)(unsafe.Add(a, uint32(R))) = ag | ah<<(uint(base.I64_extend_i32_u(e&S))%64)
				*(*int32)(unsafe.Add(a, uint32(l11))) = l + int32(uint32(u)>>10)
				T = l12 + int32(uint32(l)>>(uint(Q)%32))
				ai = int64(*(*uint8)(unsafe.Add(a, uint32(T))))
				*(*int64)(unsafe.Add(a, uint32(T))) = ai | aa<<(uint(base.I64_extend_i32_u(l&S))%64)
			} else {
			}
			t = k + q
			h = h + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return
}
func Fn1784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ag, e, ah, l, ai, A, B, aj, C, g, ak, D, al, am, an int32
	var ao, E, ap, aq, c, ar, as, at, F, au, av, aw, ax, j, ay, az int32
	var d, n, h, o, G, H, aA, p, k, I, i, q, J, K, L, f int32
	var aB, r, s, aC, t, u, v, N, O, P, w, Q, x, R, aD, aE int32
	var aF, S, aG, T, aH, y, U, V, aI, W, aJ, X, aK, aL, aM, aN int32
	var Y, Z, aO, aa, ab, ac, ad, ae, aP, aQ, af int32
	_, _, _, _, _ = am, ap, as, aE, aM
	z = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if l == z {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A == 0 {
		goto k
	}
	C = A
l:
	m.StepsLeft = b - 1
	g = Fn9469(m, l, 8825884, 8, 0, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == 58502644 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	c = Fn9454(m, g, -1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn9429(m, g, 3)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if F&2 == 0 {
		aa = F
		ab = c
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if au != 7 {
		goto p
	}
q:
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	j = Fn11434(m, ax, 8839973, 25)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ay != 6 {
		goto r
	}
s:
	d = e + 8
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d))) = -4942790177982912921
	n = c + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = 3
	H = o + h<<(uint(G)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA + base.B2i32(uint32(H) < uint32(o)) + int32(uint32(h)>>29)
	p = int32(uint32(o)>>(uint(G)%32)) & 63
	k = 64 - p
	if uint32(h) < uint32(k) {
		goto t
	}
	I = e + 48
	if k != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn4009(m, d, I)
	a = m.M
	b = m.StepsLeft
	i = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(i+63) {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4009(m, d, n+i)
	a = m.M
	b = m.StepsLeft
	i = i - -64
	goto w
g:
	if ac != 0 {
		goto y
	}
	af = -1
z:
	m.G0 = e + 112
	m.StepsLeft = b
	return af
e:
	ac = aa
	ad = ab
	goto g
h:
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = aO
	ab = Z
	goto e
b:
	aM = 75553312
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = aN & -3
	*(*int32)(unsafe.Add(a, _consts[8])) = Y
	ac = Y
	ad = z
	goto g
k:
	m.StepsLeft = b - 1
	B = Fn9472(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		*(*int32)(unsafe.Add(a, _consts[7])) = B
		C = B
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	D = 0
	m.StepsLeft = b - 1
	Fn9114(m, D, 2, 8398393, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 75553312
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = an & -3
	goto b
n:
	E = 0
	m.StepsLeft = b - 1
	ap = Fn9438(m, g, 2, E, E)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
c:
	if y != 0 {
		Z = y
		goto h
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
f:
	V = 0
	m.StepsLeft = b - 1
	Fn9114(m, V, 2, 8398258, V)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&64 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto b
	}
	if W&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	av = Fn9962(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto f
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn11862(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
C:
	L = l0 + 12
	m.StepsLeft = b - 1
	Fn26537(m, L, d, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn7614(m, L, 32)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if f == 0 {
		Z = c
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(r) < uint32(aC) {
		goto D
	}
E:
	R = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f + R
	*(*int32)(unsafe.Add(a, uint32(e))) = s + R
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 9009328, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 75553312
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = aF & -3
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&64 != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto d
	}
	if S&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	y = 0
G:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U&64 != 0 {
		goto c
	}
	if U&128 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn26301(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	K = h - q
	if K != 0 {
		goto H
	}
I:
	goto C
t:
	q = 0
	J = p
	goto i
u:
	base.MemoryCopy(m, p+I, n, k)
	goto v
x:
	q = i
	J = 0
	goto i
H:
	base.MemoryCopy(m, d+J+40, n+q, K)
	goto I
D:
	t = 0
	if r == t {
		x = t
		goto j
	}
	u = f + 16
	v = s + 17
	N = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto K
	}
	x = O - P
j:
	if x == 0 {
		y = c
		goto G
	}
	goto E
K:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto J
	}
	x = t
	goto j
F:
	m.StepsLeft = b - 1
	Fn26301(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
B:
	m.StepsLeft = b - 1
	Fn26301(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	ae = 0
	m.StepsLeft = b - 1
	aP = Fn1777(m, l0, ah, 22, ae, ad, ae)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	af = aP
	goto z
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	n = Fn11441(m, N)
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
	w = Fn11870(m, e)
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
	aa = Fn2410(m, l1, l4, l3, i, l7, c+28)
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
	ag = Fn11485(m, n, s, c+8)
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
	Fn9527(m, g)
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
	Fn9621(m, 1, 8612327, 0)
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
	Fn12038(m, j+8)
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
	F = Fn2410(m, l1, l4, l3, l6, l7, c+28)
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
	D = Fn2403(m, l2, l6, l6+16, C, l4, l7, c+28)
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
	Fn9527(m, d)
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
	Y = Fn2403(m, l2, i, i+16, X, l4, l7, c+28)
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
	Fn9527(m, f)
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
	ae = Fn11472(m, n, l, c+8)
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
	Fn9725(m, j, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2461(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, B, b, n, o, p, f, C, D, E, F, q, G, H, I, d int32
	var J, K, L, N, O, P, g, Q, R, S, r, T, s, t, i, U int32
	var j, V, W, u, X, v, w, k, Y, l, Z, aa, x, ab, ac, ad int32
	var ae, y int32
	var h, z, af, ag, A int64
	e = 0
	h = 0
	B = m.G0
	b = B - 192
	m.G0 = b
	n = b + 136
	o = 48
	base.MemoryFill(m, n, e, o)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	p = b - -64
	base.MemoryFill(m, p, e, o)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	m.StepsLeft = c - 1
	D = Fn9652(m, C, 8627723, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f-72))))
	if F == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	d = Fn9583(m, 1, 76)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f - 36
	K = *(*int32)(unsafe.Add(a, uint32(f-68)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	O = Fn14159(m, K, L+16, N, 1, d, 0, 1555, 1556)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn9527(m, d)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	Fn9651(m, b+112)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn9651(m, b+40)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.G0 = b + 192
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	q = 0
	m.StepsLeft = c - 1
	Fn12112(m, q, 8787559, q)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Q&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = af
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = S
	if base.I32_wrap_i64(z) == 75658968 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if i != 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j != 0 {
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = W
	ag = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ag
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = A
	if base.I32_wrap_i64(A) == 75658968 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if l != 0 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	x = f + -64
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	y = 3
	goto e
f:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto g
h:
	m.StepsLeft = c - 1
	r = Fn9560(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = d + 32
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, r, t, int32(156))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	goto m
n:
	m.StepsLeft = c - 1
	u = Fn9560(m)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = d + 52
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, u, w, int32(156))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto q
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	goto s
}
func Fn2598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, n, H, e, I, J, o, p, K, q, f, L, N, r int32
	var s, O, t, u, g, P, v, Q, R, w, S, x, T, h, y, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, z, af, ag, ah, A, ai int32
	var aj, B, ak, C, al, am, D, an, ao, ap, aq, ar, as, E, F, i int32
	var j, k, l, at int32
	_ = af
	d = 0
	G = m.G0
	c = G - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto h
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn9632(m, e, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		E = e
		F = o
		goto d
	}
	q = p
j:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	m.StepsLeft = b - 1
	s = Fn9632(m, f, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		E = f
		F = r
		goto d
	}
	t = s
l:
	u = 75559732
	if n == 2 {
		h = u
		goto b
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	v = 3
	m.StepsLeft = b - 1
	Q = Fn9639(m, g, c+332, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto o
	}
	i = 1
	j = g
	k = v
	l = 9
e:
	m.StepsLeft = b - 1
	Fn9615(m, l, k, 0, i, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	m.G0 = c + 336
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn9614(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		j = d
		k = d
		l = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	i = 4
	j = E
	k = F
	l = 9
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	t = N
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = c + 48
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	U = Fn2592(m, c+328, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn2592(m, c+324, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+328))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+324))
	m.StepsLeft = b - 1
	ac = Fn2639(m, aa, ab, c+320, c+316, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	A = Fn2651(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aj&64 != 0 {
		goto s
	}
	B = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	C = Fn2651(m, ak, y)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	am = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if am&64 != 0 {
		goto u
	}
	D = 262
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	m.StepsLeft = b - 1
	an = Fn11443(m, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
c:
	m.StepsLeft = b - 1
	Fn2647(m, c+328)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2647(m, c+324)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2647(m, c+320)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2647(m, c+316)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[11])) = 0
	goto f
g:
	if 0 <= x {
		h = c + 332
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn9622(m, 3, 8817524, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+332))
	x = S
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = 0
	h = u
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = w
	x = w
	goto g
p:
	m.StepsLeft = b - 1
	Fn9622(m, 1, 8792897, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn9622(m, 2, 8792897, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	z = 0
	m.StepsLeft = b - 1
	af = Fn10180(m, ae, z, 8573761, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
s:
	B = 6
	goto t
u:
	D = 6
	goto v
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Q, c, s, t, R, S, T, U, V, W, g, X, u, Y, Z int32
	var v, aa, ab, j, w, ac, ad, f, ae, x, af, k, ag, l, n, y int32
	var ah, o, z, A, ai, aj, h, B, ak, p, d, al, am, an, C, D int32
	var E, ao, ap, aq, ar, as, at, e, au, av, F, G, H, aw, ax, I int32
	var ay, az, J, K, aA, aB, aC, aD, aE, aF, L, aG, q, N, aH, aI int32
	var i, aJ, aK, O, aL, P, aM int32
	_, _, _, _, _, _, _, _ = ae, ak, aq, as, ay, aB, aD, aI
	r = 0
	Q = m.G0
	c = Q - 4192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = r
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 8 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 4176
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 4180
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 4172
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 4184
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 4188
	m.StepsLeft = b - 1
	T = Fn9652(m, t, 8633021, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	g = *(*int32)(unsafe.Add(a, uint32(W-40)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if X != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn9231(m, 0, c+60)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	if l2 == 8 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if F == -1 {
		goto j
	}
	H = F
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3740(m, g, e, H, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	I = 0
	m.StepsLeft = b - 1
	ay = Fn26246(m, e, I, I)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = c - -64
	m.StepsLeft = b - 1
	K = Fn26244(m, J, 4096, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aD = Fn26229(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = 16
	aG = m.G0
	q = aG - L
	m.G0 = q
	m.StepsLeft = b - 1
	N = Fn26107(m, aF+L, q+12, 75681456, 75681460, 1)
	a = m.M
	b = m.StepsLeft
	if N == -1 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aI = Fn26104(m, N, aH)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = q + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aJ&64 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	O = aK - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9527(m, i)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 4192
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 4172
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 4184
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 4188
	m.StepsLeft = b - 1
	R = Fn9652(m, t, 9052430, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
		goto f
	}
	goto b
a:
	m.StepsLeft = b
	return
h:
	P = 0
	m.StepsLeft = b - 1
	Fn9114(m, P, 2, 8720487, P)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if u != 0 {
		goto q
	}
r:
	v = 0
	m.StepsLeft = b - 1
	Fn9114(m, v, 2, 8714299, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	j = 8824774
	w = 0
	ac = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	m.StepsLeft = b - 1
	ad = Fn26273(m, 8828135, ac, 4)
	a = m.M
	b = m.StepsLeft
	if ad == w {
		goto t
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	ae = base.B2i32(f == 114)
	if f == 114 {
		goto u
	}
	x = 268435456
v:
	m.StepsLeft = b - 1
	af = Fn26278(m, j, 43)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto w
	}
	k = x
x:
	m.StepsLeft = b - 1
	ag = Fn26278(m, j, 120)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto y
	}
	l = k
z:
	if f == 114 {
		goto A
	}
	n = l | 4096
B:
	if f == 119 {
		goto C
	}
	y = n
D:
	ah = m.G0
	o = ah - 16
	m.G0 = o
	m.StepsLeft = b - 1
	z = Fn26107(m, ab, o+12, 75681456, 75681460, 1)
	a = m.M
	b = m.StepsLeft
	A = -1
	if z == A {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aj = Fn26100(m, z, ai, y|base.B2i32(f == 97))
	a = m.M
	b = m.StepsLeft
	h = aj
F:
	m.G0 = o + 16
	if h < 0 {
		p = w
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn26219(m, h, j)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		p = B
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn26090(m, h)
	a = m.M
	b = m.StepsLeft
	p = 0
d:
	d = p
G:
	if d == 0 {
		goto H
	}
	if l2 == 8 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if C == -1 {
		goto J
	}
	E = C
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3740(m, g, d, E, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
L:
	m.StepsLeft = b - 1
	aq = Fn26232(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn26229(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Y = Fn9100(m, u)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto s
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
	d = 0
	goto G
u:
	x = 67108864
	goto v
w:
	k = 335544320
	goto x
y:
	l = k | 16384
	goto z
A:
	n = l
	goto B
C:
	y = n | 32768
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[21])) = 44
	h = A
	goto F
H:
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8658791, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	m.StepsLeft = b - 1
	Fn3734(m, g, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto L
J:
	D = 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = D
	E = D
	goto K
i:
	m.StepsLeft = b - 1
	Fn3734(m, g, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto l
j:
	G = 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = G
	H = G
	goto k
n:
	m.StepsLeft = b - 1
	aB = Fn9110(m, J, K)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, _consts[21])) = 44
	goto p
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var S, b, T, U, w, z, j, k, A, e, f, B, x, C, g, D int32
	var y, E, d int32
	var l, V, W int64
	var F, G, X, H, Y, I, Z, aa, ab, ac, J, K, n, o, p, q float64
	var r, L, s, N, O, P, h, i, t, u, Q, v, R float64
	S = m.G0
	b = S - 80
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = base.F64_convert_i32_s(T)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = F
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = base.F64_convert_i32_s(U)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = G
	w = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		z = w + 16
		if z == 80 {
			break
		}
		j = b + 16 + w
		V = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
		W = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(b))) = W
		X = *(*float64)(unsafe.Add(a, uint32(l1)+32))
		H = *(*float64)(unsafe.Add(a, uint32(b)))
		Y = *(*float64)(unsafe.Add(a, uint32(l1)))
		I = *(*float64)(unsafe.Add(a, uint32(b)+8))
		Z = *(*float64)(unsafe.Add(a, uint32(l1)+16))
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(X, base.F64_add(base.F64_mul(H, Y), base.F64_mul(I, Z)))
		aa = *(*float64)(unsafe.Add(a, uint32(l1)+40))
		ab = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		ac = *(*float64)(unsafe.Add(a, uint32(l1)+24))
		*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(aa, base.F64_add(base.F64_mul(H, ab), base.F64_mul(I, ac)))
		w = z
		continue
		break
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+16))
	K = *(*float64)(unsafe.Add(a, uint32(b)+24))
	k = 0
	n = J
	o = J
	p = K
	q = K
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if k != 48 {
			A = b + 16 + k
			r = *(*float64)(unsafe.Add(a, uint32(A+24)))
			if base.F64_lt(q, r) != 0 {
				L = r
			} else {
				L = q
			}
			s = *(*float64)(unsafe.Add(a, uint32(A+16)))
			if base.F64_lt(n, s) != 0 {
				N = s
			} else {
				N = n
			}
			if base.F64_gt(p, r) != 0 {
				O = r
			} else {
				O = p
			}
			if base.F64_gt(o, s) != 0 {
				P = s
			} else {
				P = o
			}
			k = k + 16
			n = N
			o = P
			p = O
			q = L
			continue
		}
		break
		break
	}
	e = 0
	h = base.F64_floor(o)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		d = e
	} else {
		i = base.F64_floor(p)
		if 9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
			d = e
		} else {
			t = base.F64_sub(base.F64_ceil(n), h)
			if 9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
				d = e
			} else {
				u = base.F64_sub(base.F64_ceil(q), i)
				Q = float64(-2.147483648e+09)
				v = float64(2.147483647e+09)
				R = float64(0)
				if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(u)&9223372036854775807))|base.F64_lt(h, Q)|(base.F64_lt(i, Q)|base.F64_gt(h, v))|(base.F64_lt(t, R)|base.F64_gt(i, v)|(base.F64_lt(u, R)|base.F64_gt(t, v)))|base.F64_gt(u, v) != 0 {
					d = e
				} else {
					f = base.I32_trunc_sat_f64_s(h)
					B = 0
					x = base.I32_trunc_sat_f64_s(t)
					C = 2147483647
					if base.B2i32(f < B)&base.B2i32(f+C < x)|base.B2i32(f^C < x)&base.B2i32(B < f) != 0 {
						d = e
					} else {
						g = base.I32_trunc_sat_f64_s(i)
						D = 0
						y = base.I32_trunc_sat_f64_s(u)
						E = 2147483647
						if base.B2i32(g < D)&base.B2i32(g+E < y)|base.B2i32(g^E < y)&base.B2i32(D < g) != 0 {
							d = e
						} else {
							*(*int32)(unsafe.Add(a, uint32(l2)+12)) = y
							*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
							*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
							*(*int32)(unsafe.Add(a, uint32(l2))) = f
							d = 1
						}
					}
				}
			}
		}
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn4015(m *base.Module, l0 int32, l1 int32) {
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
			X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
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
func Fn4361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, i, k, t, l, u, j, v, w, n, x, y, o, p, q, r int32
	var z, A, B, c, C, D, E, d, F, G, e, H, I, f, J, K int32
	var L, g, N, O, P, h, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac int64
	s = m.G0
	i = s - 16
	m.G0 = i
	k = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != k {
		goto d
	}
	j = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	x = Fn9639(m, j, i+12, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	o = n
	p = j
	q = 9
f:
	r = 0
	m.StepsLeft = b - 1
	Fn9615(m, q, o, r, r, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4267(m, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch B {
	case 0:
		goto g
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
	default:
	}
	m.StepsLeft = b - 1
	Fn9622(m, 1, 8451359, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	l = 1
	m.StepsLeft = b - 1
	Fn9614(m, l, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		o = 0
		p = 0
		q = k
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	goto c
l:
	m.StepsLeft = b - 1
	h = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ac = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	goto b
k:
	m.StepsLeft = b - 1
	g = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ab = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = P
	goto b
j:
	m.StepsLeft = b - 1
	f = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aa = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	L = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	goto b
i:
	m.StepsLeft = b - 1
	e = Fn9552(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Y = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	goto b
h:
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(d)+22)) = X
	goto b
g:
	m.StepsLeft = b - 1
	c = Fn9552(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	U = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	E = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	goto b
}
func Fn4735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, c, i, X, z, Y, l, A, B, C, Z, D, n, aa, o int32
	var j, p, E, F, G, ab, H, q, ac, r, e, I, ad, J, K, L int32
	var ae, g, s, af, N, ag, ah, ai, aj, ak, al, am, an, ao, k, ap int32
	var O, aq, ar, as, at, P, Q, f, au, t, av, u, R, aw, ax, ay int32
	var az, aA, h, S, aB, aC, aD, aE, aF, aG, T, U, v, w, x, y int32
	var aH, V int32
	_, _ = ah, aB
	d = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto k
	}
	l = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		n = D
		goto e
	}
	o = d
	j = 0
f:
	p = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E != 6 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H != 0 {
		q = H
		goto g
	}
	r = d
	e = 0
h:
	I = 1
	if z == 2 {
		g = I
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ad - 2 {
	case 0:
		goto n
	case 1:
		g = I
		goto c
	default:
	}
	J = 3
	K = l0 + 80
	m.StepsLeft = b - 1
	L = Fn9636(m, K, J)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if L != 2 {
		goto o
	}
	v = K
	w = 2
	x = J
	y = 9
i:
	m.StepsLeft = b - 1
	Fn9615(m, y, x, 0, w, v)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	V = -1
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return V
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn9614(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = 0
	w = d
	x = d
	y = 1
	goto i
j:
	v = T
	w = 5
	x = U
	y = 9
	goto i
e:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = base.B2i32(156 < uint32(aa))
	j = n + 16
	goto f
l:
	B = 1
	if A == B {
		o = d
		j = 0
		goto f
	}
	m.StepsLeft = b - 1
	C = Fn9632(m, l, 1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C != 0 {
		n = C
		goto e
	}
	T = l
	U = B
	goto j
g:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = base.B2i32(4095 < uint32(ac))
	e = q + 16
	goto h
m:
	if E == 1 {
		r = d
		e = 0
		goto h
	}
	F = 2
	m.StepsLeft = b - 1
	G = Fn9632(m, p, F)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if G == 0 {
		T = p
		U = F
		goto j
	}
	q = G
	goto g
c:
	s = i - 8
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if af != 0 {
		goto q
	}
	if o != 0 {
		goto r
	}
	if j == 0 {
		goto s
	}
	k = j
t:
	if r != 0 {
		goto u
	}
	O = i - 12
	if g != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	as = Fn23177(m, e, k, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = as
w:
	Q = i - 16
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	f = i - 12
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[36])) = au
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < t {
		goto x
	}
	if g|base.B2i32(t&-2 != -128) != 0 {
		V = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = t
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	R = 0
	if f == R {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw <= 0 {
		goto z
	}
A:
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if e != 0 {
		goto B
	}
	S = 9016652
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b - 1
	aB = Fn12087(m, c+28, 0, 8525976, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4275(m, Q, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn9527(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
o:
	g = base.B2i32(L != 0)
	goto c
n:
	g = 0
	goto c
q:
	N = 0
	m.StepsLeft = b - 1
	Fn12112(m, N, 8779376, N)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	m.StepsLeft = b - 1
	ah = Fn12087(m, c+28, 0, 8489258, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4273(m, 1, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn9527(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	an = Fn4279(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = an
	goto t
u:
	m.StepsLeft = b - 1
	Fn9622(m, 2, 8657030, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	aq = Fn23156(m, e, k, O)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn4275(m, Q, 8721808)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
y:
	h = 0
	goto d
z:
	if u == 0 {
		goto D
	}
	switch R {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	h = 0
	goto d
F:
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto d
E:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto d
B:
	S = e
	goto C
}
func Fn4847(m *base.Module, l0 int32, l1 int32) {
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
	Fn12036(m, aq)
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
func Fn5494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aN, I, J, K, L, aO, j, N, O, P, k, Q, R, S, aP int32
	var l, n, T, U, aQ, V, d, W, X, aR, Y, Z, aS, aT, o, aa int32
	var aU, aV, aW, aX, ab, p, aY, aZ, q, f, r, s, ac, a0, a1, t int32
	var a2, a3, ad, u, ae, af, a4, ag, ah, a5, v, ai, aj, ak, w, al int32
	var am, an, a6, x, ao, ap, aq, ar, as, a7, y, at, au, av, z, g int32
	var a8, aw, a9, ax, A, ba, B, ay, az, bb, aA, e, aB, aC, bc, aD int32
	var aE, bd, be, h, aF, bf, bg, bh, C, bi, bj, D, i, E, F, aG int32
	var aH, bk, G, bl, bm, aI, H, aJ, aK, bn, aL, aM, bo, bp, bq int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aN&1 != 0 {
		goto o
	}
	ao = c - 179
	if int32(1)<<(uint(ao)%32)&1251 != 0 {
		goto p
	}
	ap = 0
q:
	if ap == 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = a7 + as<<2 - 4
	at = as + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 0
	av = at - 1
	if av == au {
		A = au
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(g != 185)&base.B2i32(g != 180) == 0 {
		goto u
	}
v:
	aw = 0
	if base.B2i32(197 < uint32(g))|0 == aw {
		goto w
	}
	ax = 0
x:
	if base.B2i32(ax != 0) == 0 {
		y = y - 4
		at = av
		goto t
	}
	A = aw
e:
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 25)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	bo = Fn5490(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b
	return bo
h:
	aL = c - 31
	if int32(1)<<(uint(aL)%32)&1553 != 0 {
		goto y
	}
	aM = 0
z:
	if base.B2i32(c == 101)|aM != 0 {
		goto b
	}
	goto g
f:
	B = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(bb+az<<2-4)))
	e = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = e - 142
	if int32(1)<<(uint(aB)%32)&61451 != 0 {
		goto B
	}
	aC = 0
C:
	if base.B2i32(aC|(base.B2i32(e == 44)|base.B2i32(e == 113)) == 0)&base.B2i32(e != 53) != 0 {
		goto c
	}
	if B == e {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn5464(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
o:
	I = c - 178
	if 11 < uint32(I) {
		goto h
	}
	J = int32(1) << (uint(I) % 32)
	if J&2371 == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	v = a5 + ah<<2 - 4
	ai = ah + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 0
	ak = ai - 1
	if ak == aj {
		x = aj
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(c == am)&base.B2i32(al == 2) != 0 {
		x = w
		goto i
	}
	an = 0
	m.StepsLeft = b - 1
	a6 = Fn5444(m, am, al, 64)
	a = m.M
	b = m.StepsLeft
	if a6 == an {
		v = v - 4
		ai = ak
		goto G
	}
	x = an
i:
	if x == 0 {
		goto b
	}
	goto f
F:
	if J&132 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aO + L<<2 - 4
	N = L + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	P = N - 1
	if P == O {
		l = O
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(c == R)&base.B2i32(Q == 2) != 0 {
		l = k
		goto j
	}
	S = 0
	m.StepsLeft = b - 1
	aP = Fn5444(m, R, Q, 64)
	a = m.M
	b = m.StepsLeft
	if aP == S {
		j = j - 4
		N = P
		goto H
	}
	l = S
j:
	if l == 0 {
		goto b
	}
	n = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+U<<2-4)))
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = d - 142
	if int32(1)<<(uint(W)%32)&61451 != 0 {
		goto J
	}
	X = 0
K:
	if base.B2i32(X|(base.B2i32(d == 44)|base.B2i32(d == 113)) == 0)&base.B2i32(d != 53) != 0 {
		goto d
	}
	if n == d {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn5464(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
N:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto O
	}
	o = n
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aa == aU {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ab = aX
S:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	q = p
	f = aY
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto T
	}
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = t
	u = a2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3747
	m.StepsLeft = b
	return 1
d:
	goto N
J:
	X = base.B2i32(uint32(W) <= 15)
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aR == n {
		goto d
	}
	goto M
O:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+Z<<2-4)))
	o = aT
	goto P
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aV == 2 {
		ab = aa
		goto S
	}
	goto R
a:
	m.StepsLeft = b
	return 0
T:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+s<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if a0 != ab {
		q = r
		f = s
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a1 != 2 {
		q = r
		f = s
		goto k
	}
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = u - 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+af<<2)))
	if a4 != 75567744 {
		ad = ae
		u = af
		goto V
	}
	goto X
p:
	ap = base.B2i32(uint32(ao) <= 10)
	goto q
r:
	aq = c - 35
	if base.B2i32(6 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&97 == 0) != 0 {
		goto g
	}
	goto s
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a8 == 2 {
		A = z
		goto e
	}
	goto v
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(g<<5)+uint32(_consts[37])))
	ax = a9 & 64
	goto x
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		goto Z
	}
	h = B
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF != 185 {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bg == 2 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	i = bi
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto ac
	}
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = G
	H = bl
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3747
	m.StepsLeft = b
	return 0
c:
	goto Y
B:
	aC = base.B2i32(uint32(aB) <= 15)
	goto C
D:
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bc == B {
		goto c
	}
	goto E
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+aE<<2-4)))
	h = be
	goto aa
ab:
	if aF != 180 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bf != 2 {
		goto m
	}
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i - 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(bj+F<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if base.B2i32(aH != 185)&base.B2i32(aH != 180) != 0 {
		D = E
		i = F
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bk != 2 {
		D = E
		i = F
		goto n
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = H - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+aK<<2)))
	if bn != 75567744 {
		aI = aJ
		H = aK
		goto ae
	}
	goto ag
y:
	aM = base.B2i32(uint32(aL) <= 10)
	goto z
}
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	o := m.StepsLeft
	b := m.M
	var G, k, t, H, p, a, i, q, j, u, v, r, I, f, w, J int32
	var K, c, x, l, y, z, n, A, B, C, s, D, L, N, O, P int32
	var g, h, E, F, d, e int32
	G = m.G0
	k = G - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = t + H
	a = l2
	i = t
c:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	if base.B2i32(uint32(p) <= uint32(i))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(a)) == 0 {
		goto d
	}
	v = a
	r = i
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p - r
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = k + 16
	m.StepsLeft = o
	return (v - l2) >> 2
a:
	a = d + 4
	i = e
	goto c
f:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	f = i + 2
	w = 1
	J = int32(*(*uint16)(unsafe.Add(b, uint32(I<<(uint(w)%32))+uint32(_consts[38]))))
	K = int32(*(*uint16)(unsafe.Add(b, uint32(j<<(uint(w)%32))+uint32(_consts[39]))))
	c = J + K
	if uint32(c) <= 137 {
		goto g
	}
	if uint32(c-10434) <= 281 {
		goto h
	}
	if uint32(c-1128) <= 93 {
		goto i
	}
	if 7807 < uint32(c) {
		goto j
	}
k:
	N = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[40]))))
	g = a
	h = N
b:
	if h != 0 {
		goto l
	}
	E = -1
m:
	*(*int32)(unsafe.Add(b, uint32(g))) = E
	d = g
	e = f
	goto a
d:
	q = i + 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = base.I32_extend8_s(j)
	if 0 <= u {
		goto n
	}
	if uint32((u+95)&255) <= 62 {
		goto o
	}
	if q != p {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	v = a + 4
	r = p
	goto e
n:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	d = a
	e = q
	goto a
o:
	*(*int32)(unsafe.Add(b, uint32(a))) = j + 65216
	d = a
	e = q
	goto a
p:
	if base.B2i32(base.B2i32(j == 160)|base.B2i32(uint32(j-253) < 3) == 0)&base.B2i32(j != 128) != 0 {
		goto q
	}
	F = q
r:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	d = a
	e = F
	goto a
j:
	if uint32(c-8272) <= 375 {
		goto s
	}
	if uint32(c-10716) <= 387 {
		goto t
	}
	if 1879 < uint32(c-8836) {
		goto p
	}
	g = a
	h = c + 48508
	goto b
g:
	switch c - 31 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	switch c - 80 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if c == 60 {
		goto z
	}
	if c != 137 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	d = a
	e = f
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	d = a
	e = f
	goto a
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	d = a
	e = f
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	d = a
	e = f
	goto a
w:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	d = a
	e = f
	goto a
v:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	d = a
	e = f
	goto a
u:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	d = a
	e = f
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 0
	x = k + 12
	if uint32(c-10434) <= 281 {
		goto A
	}
	C = 0
B:
	s = C
C:
	D = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if D == 0 {
		g = a
		h = s
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = D
	g = a + 4
	h = s
	goto b
A:
	if base.B2i32(c != 10596)&base.B2i32(9 < uint32(c-10598)) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(x))) = 0
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[41]))))
	if 57344 < uint32(n) {
		goto E
	}
	A = n
F:
	if 61440 < uint32(n) {
		goto G
	}
	B = A
H:
	C = B
	goto B
D:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[41]))))
	if 57344 < uint32(l) {
		goto I
	}
	y = l
J:
	if 61440 < uint32(l) {
		goto K
	}
	z = y
L:
	*(*int32)(unsafe.Add(b, uint32(x))) = z
	s = 8419
	goto C
I:
	y = l | 983040
	goto J
K:
	z = l | 65536
	goto L
E:
	A = n | 983040
	goto F
G:
	B = n | 65536
	goto H
i:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[42]))))
	g = a
	h = L
	goto b
s:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[43]))))
	g = a
	h = O
	goto b
t:
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[44]))))
	g = a
	h = P
	goto b
l:
	E = h
	goto m
q:
	F = f
	goto r
}
func Fn5710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	q := m.StepsLeft
	a := m.M
	var I, n, u, J, r, b, k, s, l, v, w, t, K, h, x, L int32
	var N, c, g, y, O, z, P, o, A, B, p, C, D, E, d, F int32
	var Q, R, S, T, i, j, G, H, e, f int32
	I = m.G0
	n = I - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = u + J
	b = l2
	k = u
e:
	q--
	if q < 0 {
		q = base.StepsOut(m, q)
	}
	if base.B2i32(uint32(r) <= uint32(k))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(b)) == 0 {
		goto f
	}
	w = b
	t = k
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - t
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = n + 16
	m.StepsLeft = q
	return (w - l2) >> 2
a:
	b = e + 4
	k = f
	goto e
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	h = k + 2
	x = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(x)%32))+uint32(_consts[38]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l<<(uint(x)%32))+uint32(_consts[39]))))
	c = L + N
	if uint32(c) <= 137 {
		goto i
	}
	if uint32(c-9400) <= 939 {
		goto j
	}
	if uint32(c-1128) <= 93 {
		goto k
	}
	if 7807 < uint32(c) {
		goto l
	}
m:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[40]))))
	i = b
	j = R
c:
	if j != 0 {
		goto n
	}
	G = -1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	e = i
	f = h
	goto a
f:
	s = k + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = base.I32_extend8_s(l)
	if 0 <= v {
		goto p
	}
	if uint32((v+95)&255) <= 62 {
		goto q
	}
	if s != r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	w = b + 4
	t = r
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = b
	f = s
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 65216
	e = b
	f = s
	goto a
r:
	if base.B2i32(base.B2i32(l == 160)|base.B2i32(uint32(l-253) < 3) == 0)&base.B2i32(l != 128) != 0 {
		goto s
	}
	H = s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = b
	f = H
	goto a
d:
	i = b
	j = c + 48508
	goto c
l:
	if uint32(c-8272) <= 375 {
		goto u
	}
	if uint32(c-10716) <= 387 {
		goto v
	}
	if 1879 < uint32(c-8836) {
		goto r
	}
	goto d
i:
	switch c - 31 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	switch c - 80 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if c == 60 {
		goto B
	}
	if c != 137 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 65506
	e = b
	f = h
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65505
	e = b
	f = h
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65504
	e = b
	f = h
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65293
	e = b
	f = h
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8741
	e = b
	f = h
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65374
	e = b
	f = h
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65340
	e = b
	f = h
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	g = n + 12
	if uint32(c-9400) <= 270 {
		goto C
	}
	if uint32(c-9964) <= 375 {
		goto D
	}
	E = 0
E:
	d = E
b:
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if F == 0 {
		i = b
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	i = b + 4
	j = d
	goto c
C:
	switch c - 9408 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if uint32(c-9541) <= 5 {
		goto H
	}
	if c == 9660 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[45]))))
	if 57344 < uint32(o) {
		goto J
	}
	A = o
K:
	if 61440 < uint32(o) {
		goto L
	}
	B = A
M:
	d = B
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127479
	d = 127482
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127466
	d = 127480
	goto b
H:
	y = c << 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[46]))))
	z = 127397
	*(*int32)(unsafe.Add(a, uint32(g))) = O + z
	P = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[47]))))
	d = P + z
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = 35
	d = 8419
	goto b
J:
	A = o | 983040
	goto K
L:
	B = o | 65536
	goto M
D:
	if c == 10064 {
		goto N
	}
	if uint32(c-10150) <= 8 {
		goto O
	}
	if c != 10288 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 48
	d = 8419
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127471
	d = 127477
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = c - 10101
	d = 8419
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[48]))))
	if 57344 < uint32(p) {
		goto R
	}
	C = p
S:
	if 61440 < uint32(p) {
		goto T
	}
	D = C
U:
	E = D
	goto E
P:
	if c != 10231 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 127482
	d = 127480
	goto b
R:
	C = p | 983040
	goto S
T:
	D = p | 65536
	goto U
k:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[42]))))
	i = b
	j = Q
	goto c
u:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[43]))))
	i = b
	j = S
	goto c
v:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[44]))))
	i = b
	j = T
	goto c
n:
	G = j
	goto o
s:
	H = h
	goto t
}
func Fn5983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, E, b, f, F, g, G, H, r, I, J, K, h, L, N, s int32
	var O, P, i, Q, R, t, S, T, U, u, e, j, V, W, X, Y int32
	var v, Z, aa, ab, w, ac, ad, x, y, z, ae, k, af, A, ag, l int32
	var ah, B, ai, aj, ak, al, am, an, ao, C, D, n, o, p, q, ap int32
	d = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	base.MemoryFill(m, b+16, d, int32(64))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-6) <= 4294967291 {
		goto i
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch G - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	r = 1
	m.StepsLeft = c - 1
	I = Fn9646(m, g, b+52, b+48, r)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	n = g
	o = 28
	p = r
	q = 9
e:
	m.StepsLeft = c - 1
	Fn9615(m, q, p, 0, o, n)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
i:
	m.StepsLeft = c - 1
	Fn9614(m, 2, 5)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		n = d
		o = d
		p = d
		q = 1
		goto e
	}
a:
	m.StepsLeft = c
	return
c:
	if f == 2 {
		e = d
		goto d
	}
	h = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto l
	}
	s = 3
	m.StepsLeft = c - 1
	O = Fn9639(m, h, b+12, s)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		C = h
		D = s
		goto f
	}
m:
	if uint32(f) < 4 {
		e = d
		goto d
	}
	i = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto n
	}
	t = 4
	m.StepsLeft = c - 1
	S = Fn9639(m, i, b+56, t)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		C = i
		D = t
		goto f
	}
o:
	if f != 5 {
		e = d
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if U != 1 {
		goto p
	}
	u = 0
q:
	e = u
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if V == 0 {
		goto r
	}
	v = j - 88
	m.StepsLeft = c - 1
	Z = Fn5967(m, v)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w != 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x <= 0 {
		goto t
	}
	y = x - 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if e == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if z&65280 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if A&65280 != 0 {
		goto v
	}
w:
	B = b + 16
	m.StepsLeft = c - 1
	ai = Fn5968(m, B, v, base.B2i32(l2 != 0))
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	goto c
f:
	n = C
	o = d
	p = D
	q = 9
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto o
p:
	u = l0 + 112
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	m.StepsLeft = c - 1
	Fn12112(m, 0, 8769679, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = c - 1
	Fn9622(m, 1, 8991394, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac != 0 {
		y = -1
		goto u
	}
	m.StepsLeft = c - 1
	Fn9627(m, 1)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	goto w
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ak != 0 {
		goto y
	}
z:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if am != 0 {
		goto A
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	m.StepsLeft = c - 1
	Fn12037(m, B)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = c - 1
	Fn12037(m, b+32)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, j, r, c, h, s, t, u, v, k, w, x, y, z, A int32
	var l, n, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, i, o, R, d, S, T, U, V, W, g, X, Y, Z, f, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	_ = T
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	j = Fn14164(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	if l1 != 0 {
		goto f
	}
	c = l0 + 32
g:
	if j != 0 {
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	c = l1 + 8
	goto g
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
c:
	O = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
k:
	L = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	goto b
l:
	J = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto b
m:
	H = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	goto b
n:
	F = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	goto b
o:
	D = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(D)
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9527(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	k = Fn13996(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	z = Fn9584(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = z
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch n - 18 {
	case 0:
		goto l
	case 1:
		goto k
	case 2, 3:
		goto c
	case 4:
		goto m
	default:
	}
	switch n - 9 {
	case 0:
		goto n
	default:
		goto c
	case 3:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn26301(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	m.StepsLeft = b - 1
	x = Fn9605(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto r
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = m.G0
	d = R - 48
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	T = Fn9661(m, d+16, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	g = d + 32
	m.StepsLeft = b - 1
	Fn9682(m, g, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9677(m, g, i)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9682(m, g, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	f = Fn12089(m, 0, 8528614, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9737(m, ab, ac, 8578652, 9, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[63]))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9741(m, ae, af, 8747188, 4, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[63]))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9742(m, ah, ai, 8731540, 7, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ak&64 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	p = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn12037(m, d+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10183(m, d+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.G0 = d + 48
	goto j
}
func Fn6372(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9632(m, k, y)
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
	Fn9615(m, E, G, 0, H, F)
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
	d = Fn9575(m, e&2147483640+24)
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
	an = *(*int32)(unsafe.Add(b, _consts[64]))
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
	Fn9614(m, u, u)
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
	aa = Fn9639(m, l, c+28, A)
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
	Fn9627(m, 1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn9622(m, 2, 8996536, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn9527(m, d)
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
	aj = *(*int32)(unsafe.Add(b, _consts[64]))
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
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	aq = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	Fn12112(m, aq, 8475102, c)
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
func Fn7508(m *base.Module, l0 int32, l1 int32) {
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
	Fn9615(m, A, d, s, s, s)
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
	Fn9614(m, z, -1)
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
	g = Fn7509(m, am, 0)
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
	Fn9622(m, 1, 8449940, 0)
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
	Fn9620(m, 1, 6, c)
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
	aw = Fn11901(m, Y, q)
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
func Fn7511(m *base.Module, l0 int32, l1 int32) {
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
	Fn9615(m, A, d, s, s, s)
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
	Fn9614(m, z, -1)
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
	g = Fn7509(m, am, 1)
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
	Fn9622(m, 1, 8449940, 0)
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
	Fn9620(m, 1, 6, c)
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
	aw = Fn11901(m, Y, q)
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
func Fn7533(m *base.Module, l0 int32, l1 int32) {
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
	Fn11493(m, u, W)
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
	Fn9615(m, A, C, 0, z, B)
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
	Fn9614(m, F, F)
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
	K = Fn11466(m, e)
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
	Fn11492(m, R, P)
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
	Fn9571(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn7553(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn9636(m, G, r)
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
	I = Fn11441(m, ak)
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
	Fn9615(m, y, z, 0, A, x)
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
	Fn9614(m, D, 2)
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
	Fn11447(m, I)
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
	aC = Fn11487(m, v, f)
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
	ay = Fn11472(m, v, q, f)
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
	aA = Fn11485(m, v, aa, f)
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
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	an = Fn9652(m, q, 9004848, c+32)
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
	J = 5343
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
		Q = 8631125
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
	aw = Fn9610(m, w)
	a = m.M
	b = m.StepsLeft
	i = aw
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9621(m, K, 8609082, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 75574560
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 75574512
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	al = Fn9652(m, q, 8673812, c+16)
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
	s = 5342
	goto n
a:
	m.StepsLeft = b
	return
l:
	J = I
	goto m
p:
	m.StepsLeft = b - 1
	ay = Fn11438(m)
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
	a3 = Fn11485(m, a2, g, f)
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
	Q = 8679773
	goto g
s:
	i = 8694171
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
	a8 = Fn11472(m, a7, e, f)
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
	aM = Fn26274(m, l+16, e+16, ab)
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
func Fn7716(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, V, c, q, w, W, l, X, x, y, Y, z, Z, n, A, B int32
	var aa, C, D, o, r, ab, ac, E, ad, ae, F, G, H, I, e, f int32
	var g, h, af, i, ag, ah, ai, aj, J, K, ak, al, j, am, s, L int32
	var N, O, P, an, ao, ap, aq, Q, ar, as, d, at, R, p, t, u int32
	var au, S, av, T, U, v, aw, ax, ay, az int32
	k = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-4) <= 4294967292 {
		goto g
	}
	l = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		n = z
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, 12))
	C = 0
	D = Z
i:
	o = 0
	if q == 1 {
		i = o
		goto c
	}
	r = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto j
	}
	E = 2
	m.StepsLeft = b - 1
	ad = Fn9639(m, r, c+12, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	e = 9
	f = r
	g = o
	h = E
d:
	m.StepsLeft = b - 1
	Fn9615(m, e, h, 0, g, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if D == 0 {
		goto k
	}
	if i != 0 {
		goto l
	}
	J = 0
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 3 <= uint32(K) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[66])))
	m.StepsLeft = b - 1
	j = Fn9479(m, C+16, c+8, J, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn11441(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	m.StepsLeft = b - 1
	Fn11447(m, Q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = at + R<<4
	t = 0
	u = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto q
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = U
	v = j + R
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax + (v - aw)
	if j == U {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9527(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	w = 1
	m.StepsLeft = b - 1
	Fn9614(m, w, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		e = w
		f = k
		g = k
		h = k
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	A = 16
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	aa = Fn26287(m, n+A)
	a = m.M
	b = m.StepsLeft
	if B == aa {
		C = n
		D = B
		goto i
	}
	e = 9
	f = l
	g = A
	h = 1
	goto d
h:
	x = 1
	m.StepsLeft = b - 1
	y = Fn9632(m, l, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto e
	}
	e = 9
	f = l
	g = 16
	h = x
	goto d
f:
	F = 3
	if q != F {
		i = o
		goto c
	}
	G = l0 + 80
	H = 9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == H {
		goto r
	}
	if I == 1 {
		i = o
		goto c
	}
	e = H
	f = G
	g = 15
	h = F
	goto d
j:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	goto f
r:
	i = G
	goto c
k:
	m.StepsLeft = b - 1
	Fn9627(m, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	ai = Fn11719(m, i, 8424520, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = ai
	goto m
n:
	m.StepsLeft = b - 1
	Fn9622(m, 2, 8478724, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	if L == 0 {
		goto s
	}
	O = L
t:
	if uint32(s) <= 76 {
		goto u
	}
	P = 0
v:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[69]))))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	ap = Fn26171(m, an+57620024, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8532631, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	N = 75681764
	*(*int32)(unsafe.Add(a, _consts[68])) = N
	O = N
	goto t
u:
	P = s
	goto v
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(au+t)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if av&64 != 0 {
		goto w
	}
	T = 262
x:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = T
	p = p + 16
	t = t + 4
	u = u - 1
	goto p
w:
	T = 6
	goto x
}
func Fn8035(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, ag, c, ah, w, ai, f, aj, x, y, ak, z, g, A, al, am int32
	var B, h, an, C, D, ao, ap, q, aq, E, ar, F, G, H, i, j int32
	var k, l, as, at, au, I, av, J, d, r, s, K, t, u, L, N int32
	var aw, n, O, ax, o, P, ay, az, aA, Q, R, aB, aC, e, aD, aE int32
	var S, aF, aG, aH, aI, aJ, T, aK, aL, aM, aN, aO, aP, v, U, V int32
	var W, X, aQ, aR, aS, Y, Z, aa, ab, ac, ad, ae, af, aT, aU, aV int32
	var aW int32
	p = 0
	ag = m.G0
	c = ag - 12304
	m.G0 = c
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ah != 2 {
		goto f
	}
	f = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aj != 6 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if z != 0 {
		g = z
		goto e
	}
	B = 0
h:
	h = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if an != 6 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(b, uint32(h)))
	q = ap
j:
	aq = *(*int32)(unsafe.Add(b, uint32(q)+12))
	E = q + 16
	m.StepsLeft = a - 1
	ar = Fn26287(m, E)
	b = m.M
	a = m.StepsLeft
	if aq == ar {
		goto k
	}
	F = 2
	G = h
	H = 9
l:
	i = H
	j = F
	k = G
	l = 16
d:
	m.StepsLeft = a - 1
	Fn9615(m, i, j, 0, l, k)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = c + 12304
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	at = Fn9097(m, E, c+8208)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto m
	}
	J = 16
	d = c + J
	base.MemoryCopy(m, d, c+8208, int32(4096))
	r = B + J
	m.StepsLeft = a - 1
	s = Fn26287(m, d)
	b = m.M
	a = m.StepsLeft
	K = 0
	if s == K {
		goto n
	}
	t = d + s
	u = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = u + (t - 1)
	if uint32(L) < uint32(d) {
		goto p
	}
	N = u - 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aw == 47 {
		u = N
		goto o
	}
	n = N
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = n + t
	if uint32(d) <= uint32(O) {
		goto r
	}
	az = 46
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(az)
	e = 1
c:
	m.StepsLeft = a - 1
	aD = Fn9099(m, r, c+4112, d, e)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	aG = Fn9464(m, c+8208, 0, 64)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto t
	}
u:
	T = 0
	m.StepsLeft = a - 1
	Fn9114(m, T, 2, 8889900, T)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	w = 2
	m.StepsLeft = a - 1
	Fn9614(m, w, w)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		i = 1
		j = p
		k = p
		l = p
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	A = 16
	al = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	am = Fn26287(m, g+A)
	b = m.M
	a = m.StepsLeft
	if al == am {
		B = g
		goto h
	}
	i = 9
	j = 1
	k = f
	l = A
	goto d
g:
	x = 1
	m.StepsLeft = a - 1
	y = Fn9632(m, f, x)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto e
	}
	F = x
	G = f
	H = 9
	goto l
i:
	C = 2
	m.StepsLeft = a - 1
	D = Fn9632(m, h, C)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if D != 0 {
		q = D
		goto j
	}
	i = 9
	j = C
	k = h
	l = 16
	goto d
m:
	I = 0
	m.StepsLeft = a - 1
	Fn9114(m, I, 2, 8394637, I)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
n:
	e = 0
	goto c
p:
	aC = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(aC)
	e = 1
	goto c
v:
	Q = s + o
	R = 1
	aB = 0
	*(*uint8)(unsafe.Add(b, uint32(d+Q+R))) = uint8(aB)
	e = Q + R
	goto c
w:
	aA = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(aA)
	e = 1
	goto c
r:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ax != 47 {
		n = n - 1
		goto q
	}
	o = n
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = o + t
	if uint32(P) < uint32(d) {
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ay != 47 {
		goto v
	}
	o = o - 1
	goto x
s:
	S = 0
	m.StepsLeft = a - 1
	Fn9114(m, S, 2, 8394637, S)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
y:
	m.StepsLeft = a - 1
	aL = Fn9100(m, c+4112)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aN = Fn9100(m, c+8208)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto A
	}
	aP = m.G0
	v = aP - 16
	m.G0 = v
	m.StepsLeft = a - 1
	U = Fn26107(m, c+8208, v+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	V = -1
	if U == V {
		goto B
	}
	W = *(*int32)(unsafe.Add(b, _consts[19]))
	X = 0
	m.StepsLeft = a - 1
	aQ = Fn26287(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aR = Fn26287(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aS = m.Wasi_snapshot_preview1.Path_symlink(m, r, aQ, U, W, aR)
	b = m.M
	a = m.StepsLeft
	Y = aS & 65535
	if Y == X {
		Z = X
		goto C
	}
	*(*int32)(unsafe.Add(b, _consts[21])) = Y
	Z = -1
C:
	aa = Z
D:
	m.G0 = v + 16
	if aa == -1 {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
t:
	m.StepsLeft = a - 1
	aI = Fn9464(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto y
	}
	goto u
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
A:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
B:
	*(*int32)(unsafe.Add(b, _consts[21])) = 44
	aa = V
	goto D
E:
	ab = *(*int32)(unsafe.Add(b, _consts[21]))
	ac = *(*int32)(unsafe.Add(b, _consts[68]))
	if ac == 0 {
		goto F
	}
	ae = ac
G:
	if uint32(ab) <= 76 {
		goto H
	}
	af = 0
I:
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(af<<1)+uint32(_consts[69]))))
	aU = *(*int32)(unsafe.Add(b, uint32(ae)+20))
	m.StepsLeft = a - 1
	aV = Fn26171(m, aT+57620024, aU)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = aV
	m.StepsLeft = a - 1
	Fn9114(m, 0, 2, 8534218, c)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
F:
	ad = 75681764
	*(*int32)(unsafe.Add(b, _consts[68])) = ad
	ae = ad
	goto G
H:
	af = ab
	goto I
}
func Fn8218(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = Fn9645(m, i, 1)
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
	Fn9620(m, 1, 4, i)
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
	Fn12037(m, G)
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
	z = Fn9645(m, c, 2)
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
	Fn9620(m, 2, 4, c)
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
	Fn8212(m, A, B, c+32)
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
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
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
	e = Fn9575(m, g&-8+24)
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
	Fn12037(m, v)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8244(m *base.Module, l0 int32, l1 int32) {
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
	aG = Fn9632(m, ac, aF)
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
	aI = Fn9632(m, ad, aH)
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
	aL = Fn9636(m, aK, aJ)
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
	Fn9615(m, aC, aB, 0, az, aA)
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
	Fn9614(m, 2, 3)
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
	D = Fn9575(m, C&-8+24)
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
	B = Fn9575(m, v&-8+24)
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
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, c, E, bo, ag, bp, bq, br, aF, bs, F, aG, bt, bu, G, h int32
	var H, bv, ah, bw, bx, by, aH, bz, aI, bA, bB, I, w, aJ, x, d int32
	var g, e, p, J, bC, K, ai, L, bD, N, aj, O, bE, aK, P, ak int32
	var Q, bF, aL, j, k, y, aM, bG, R, al, bH, aN, aO, aP, aQ, am int32
	var aR, an, q, r, S, aS, bI, aT, aU, aV, ao, aW, aX, aY, aZ, bJ int32
	var f, s, i, T, bK, a0, U, ap, V, bL, a1, W, aq, X, bM, ar int32
	var Y, as, Z, bN, a2, a3, l, n, z, a4, bO, aa, at, bP, a5, a6 int32
	var a7, a8, au, a9, av, t, u, ab, ba, bQ, bb, bc, v, bR, aw, ax int32
	var ay, bd, be, bf, az, bg, aA, bS, A, ac, ad, aB, bT, bh, bi, o int32
	var B, bU, bV, bW, bX, bj, aC, bY, ae, aD, C, D, bZ, bk, b0, af int32
	var bl, bm, b1, aE, b2 int32
	bn = m.G0
	c = bn - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bo == 6 {
		G = l1
		h = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	if ag&65280 != 0 {
		goto r
	}
	aF = ag
s:
	if aF&255 == 6 {
		goto t
	}
	F = c + 16
	m.StepsLeft = b - 1
	aG = Fn9645(m, F, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aG != 0 {
		G = F
		h = aG
		goto g
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 4, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bl = F
	bm = l2
u:
	m.StepsLeft = b - 1
	Fn12037(m, bl)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aE = bm
v:
	if aE == c {
		goto w
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bv == 6 {
		I = l2
		w = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	if ah&65280 != 0 {
		goto x
	}
	aH = ah
y:
	if aH&255 == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	aI = Fn9645(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aI != 0 {
		I = c
		w = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn9620(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	af = c
l:
	if G != c+16 {
		aE = af
		goto v
	}
	bl = G
	bm = af
	goto u
r:
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aF = br
	goto s
t:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 16
	h = bs
	goto g
a:
	m.StepsLeft = b
	return
h:
	aJ = 16
	x = w + aJ
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h + aJ
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch e {
	case 0:
		ae = g
		aD = d
		goto i
	case 1:
		goto A
	default:
	}
	if uint32(d) < uint32(e) {
		goto d
	}
	ao = g + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(e)) == 0 {
		goto B
	}
	bS = m.G0
	A = bS - 1024
	m.G0 = A
	if uint32(ao-g) <= uint32(e-1) {
		goto j
	}
	ac = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 1024 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac+A))) = e + 1
	ac = ac + 4
	goto C
x:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aH = by
	goto y
z:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c
	w = bz
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	af = I
	goto l
i:
	C = g - ae + aD
	m.StepsLeft = b - 1
	D = Fn9575(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	bk = D + 16
	if C != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(C+bk))) = uint8(b0)
	af = I
	goto l
m:
	if aC == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = aC
	aD = bY
	goto i
A:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	J = 0
	if base.B2i32(g&3 == J)|base.B2i32(d == J) == J {
		goto G
	}
	j = g
	k = d
	y = base.B2i32(d != J)
e:
	if y == 0 {
		goto n
	}
	aM = p & 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aM == bG)|base.B2i32(uint32(k) < 4) == 0 {
		goto H
	}
	aR = j
	an = k
I:
	if an == 0 {
		goto n
	}
	q = aR
	r = an
b:
	S = q
	aS = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p&255 == bI {
		goto K
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto J
	}
n:
	aV = 0
L:
	aC = aV
	goto m
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == p&255 {
		goto M
	}
	K = d - 1
	ai = 0
	L = h + 17
	if base.B2i32(L&3 == ai)|base.B2i32(K == ai) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ai)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == p&255 {
		q = L
		r = K
		goto b
	}
	N = d - 2
	aj = 0
	O = h + 18
	if base.B2i32(O&3 == aj)|base.B2i32(N == aj) != 0 {
		j = O
		k = N
		y = base.B2i32(N != aj)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bE == p&255 {
		q = O
		r = N
		goto b
	}
	aK = 3
	P = d - aK
	ak = 0
	Q = h + 19
	if base.B2i32(Q&aK == ak)|base.B2i32(P == ak) != 0 {
		j = Q
		k = P
		y = base.B2i32(P != ak)
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF == p&255 {
		q = Q
		r = P
		goto b
	}
	aL = d - 4
	j = h + 20
	k = aL
	y = base.B2i32(aL != 0)
	goto e
M:
	q = g
	r = d
	goto b
H:
	R = j
	al = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = bH ^ aM*16843009
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = al
		goto b
	}
	aP = 4
	aQ = R + aP
	am = al - aP
	if 3 < uint32(am) {
		R = aQ
		al = am
		goto N
	}
	aR = aQ
	an = am
	goto I
K:
	aV = S
	goto L
B:
	aW = e - 2
	aX = ao - e
	aY = 1
	aZ = e - aY
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	f = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(f) {
		goto d
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aX + aY - f
	T = 0
	if base.B2i32(f&3 == T)|base.B2i32(i == T) == T {
		goto P
	}
	l = f
	n = i
	z = base.B2i32(i != T)
f:
	if z == 0 {
		goto o
	}
	a4 = s & 255
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a4 == bO)|base.B2i32(uint32(n) < 4) == 0 {
		goto Q
	}
	a9 = l
	av = n
R:
	if av == 0 {
		goto o
	}
	t = a9
	u = av
c:
	ab = t
	ba = u
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if s&255 == bQ {
		goto T
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		ab = ab + bb
		ba = bc
		goto S
	}
o:
	v = 0
U:
	if v == 0 {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+v))))
	if bR == bJ {
		goto V
	}
W:
	f = v + 1
	goto O
P:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK == s&255 {
		goto X
	}
	a0 = 1
	U = i - a0
	ap = 0
	V = f + a0
	if base.B2i32(V&3 == ap)|base.B2i32(U == ap) != 0 {
		l = V
		n = U
		z = base.B2i32(U != ap)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bL == s&255 {
		t = V
		u = U
		goto c
	}
	a1 = 2
	W = i - a1
	aq = 0
	X = f + a1
	if base.B2i32(X&3 == aq)|base.B2i32(W == aq) != 0 {
		l = X
		n = W
		z = base.B2i32(W != aq)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bM == s&255 {
		t = X
		u = W
		goto c
	}
	ar = 3
	Y = i - ar
	as = 0
	Z = f + ar
	if base.B2i32(Z&ar == as)|base.B2i32(Y == as) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != as)
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN == s&255 {
		t = Z
		u = Y
		goto c
	}
	a2 = 4
	a3 = i - a2
	l = f + a2
	n = a3
	z = base.B2i32(a3 != 0)
	goto f
X:
	t = f
	u = i
	goto c
Q:
	aa = l
	at = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = bP ^ a4*16843009
	a6 = -2139062144
	if (16843008-a5|a5)&a6 != a6 {
		t = aa
		u = at
		goto c
	}
	a7 = 4
	a8 = aa + a7
	au = at - a7
	if 3 < uint32(au) {
		aa = a8
		at = au
		goto Y
	}
	a9 = a8
	av = au
	goto R
T:
	v = ab
	goto U
V:
	aw = 0
	if aW == aw {
		aA = aw
		goto p
	}
	ax = w + 17
	ay = v + 1
	bd = aW
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if be == bf {
		goto aa
	}
	aA = be - bf
p:
	if aA == 0 {
		ae = v
		aD = d
		goto i
	}
	goto W
aa:
	az = 1
	bg = bd - az
	if bg != 0 {
		ax = ax + az
		ay = ay + az
		bd = bg
		goto Z
	}
	aA = aw
	goto p
ab:
	aC = bj
	goto m
q:
	m.G0 = A + 1024
	goto ab
j:
	bj = 0
	goto q
D:
	ad = e
	aB = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto ad
	}
	bi = ao - e
	o = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) < uint32(o) {
		goto j
	}
	B = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		bj = o
		goto q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bU == bV {
		B = B + 1
		goto af
	}
	if o == bi {
		goto j
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+e))))
	bX = *(*int32)(unsafe.Add(a, uint32(A+bW<<2)))
	o = o + bX
	goto ae
ad:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*int32)(unsafe.Add(a, uint32(A+bT<<2))) = ad
	bh = 1
	ad = ad - bh
	aB = aB + bh
	goto ac
E:
	base.MemoryCopy(m, bk, ae, C)
	goto F
w:
	m.StepsLeft = b - 1
	Fn12037(m, aE)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8257(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, aB, i, N, aC, u, aD, aE, O, P, aF, f, v, aG, aH, Q int32
	var R, aI, j, aJ, w, aK, S, T, aL, aM, aN, g, U, aO, V, W int32
	var aP, x, X, o, Y, Z, aa, aQ, e, d, c, p, aR, y, ab, ac int32
	var aS, ad, z, ae, af, ag, aT, ah, aU, ai, A, aj, ak, aV, h, aW int32
	var B, C, D, al, am, an, E, ao, F, q, aX, l, r, s, ap, aq int32
	var ar, k, G, H, I, J, aY, aZ, a0, a1, a2, t, K, L, as, at int32
	var au, av, aw, ax, ay, az, aA, a3 int32
	n = 0
	aB = m.G0
	i = aB - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = n
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N&-2 != 2 {
		goto m
	}
	u = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aD == 6 {
		goto n
	}
	O = 1
	m.StepsLeft = a - 1
	P = Fn9632(m, u, O)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if P == 0 {
		as = u
		at = O
		goto g
	}
	f = P
o:
	v = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aG == 6 {
		goto p
	}
	Q = 2
	m.StepsLeft = a - 1
	R = Fn9632(m, v, Q)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if R == 0 {
		as = v
		at = Q
		goto g
	}
	j = R
q:
	if N == 2 {
		goto r
	}
	w = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aK == 4 {
		goto s
	}
	T = 3
	m.StepsLeft = a - 1
	aL = Fn9639(m, w, i+12, T)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		au = w
		av = T
		aw = 0
		goto h
	}
	aN = *(*int32)(unsafe.Add(b, uint32(i)+12))
	g = aN
t:
	if 0 <= g {
		goto u
	}
	if g != -2147483648 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	Fn9622(m, 3, 9012130, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn9615(m, aA, ay, 0, az, ax)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn9614(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		ax = n
		ay = n
		az = n
		aA = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	ax = au
	ay = av
	az = aw
	aA = 9
	goto i
g:
	au = as
	av = at
	aw = 4
	goto h
n:
	aE = *(*int32)(unsafe.Add(b, uint32(u)))
	f = aE
	goto o
p:
	aH = *(*int32)(unsafe.Add(b, uint32(v)))
	j = aH
	goto q
e:
	p = j + 16
	switch c {
	case 0:
		L = e
		goto f
	case 1:
		goto x
	default:
	}
	z = e - d
	ae = 0
	if ae < z {
		goto y
	}
	af = ae
z:
	if uint32(af) < uint32(c) {
		goto c
	}
	if base.B2i32(1023 < z)&base.B2i32(3 <= uint32(c)) == 0 {
		goto A
	}
	q = 0
	aX = m.G0
	l = aX - 1024
	m.G0 = l
	if uint32(e-d) <= uint32(c-1) {
		t = q
		goto d
	}
	r = q
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(r+l))) = c + 1
	r = r + 4
	goto B
j:
	aa = f + 16
	aQ = *(*int32)(unsafe.Add(b, uint32(j)+12))
	e = aa + Y
	d = aa + Z
	c = aQ
	goto e
r:
	aJ = *(*int32)(unsafe.Add(b, uint32(f)+12))
	Y = aJ
	Z = 0
	goto j
s:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = S
	g = S
	goto t
u:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(g) <= uint32(U) {
		Y = U
		Z = g
		goto j
	}
	m.StepsLeft = a - 1
	Fn9622(m, 3, 9012130, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
D:
	x = f + 16
	X = x + V
	o = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if uint32(W) < uint32(o) {
		e = X
		d = x
		c = o
		goto e
	}
	e = X + g + o
	d = x
	c = o
	goto e
v:
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	W = 0 - g
	if uint32(W) <= uint32(V) {
		goto D
	}
	goto w
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = L - f - 16
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
k:
	if K != 0 {
		L = K
		goto f
	}
	goto c
x:
	aR = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	y = e - d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto F
	}
	ab = y - 1
	ac = ab + d
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if aS != aR&255 {
		y = ab
		goto E
	}
	ad = ac
G:
	K = ad
	goto k
F:
	ad = 0
	goto G
y:
	af = z
	goto z
A:
	ag = c - 2
	aT = int32(*(*int8)(unsafe.Add(b, uint32(j)+16)))
	ah = c - 1
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(p+ah))))
	ai = e - c
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = ai - d + 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto J
	}
	aj = A - 1
	ak = aj + d
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aV != aT&255 {
		A = aj
		goto I
	}
	h = ak
K:
	if h == 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(h+ah))))
	if aW == aU {
		goto L
	}
M:
	if uint32(d) <= uint32(h) {
		ai = h - 1
		goto H
	}
	goto c
J:
	h = 0
	goto K
L:
	B = 0
	if ag == B {
		F = B
		goto l
	}
	C = j + 17
	D = h + 1
	al = ag
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if am == an {
		goto O
	}
	F = am - an
l:
	if F == 0 {
		L = h
		goto f
	}
	goto M
O:
	E = 1
	ao = al - E
	if ao != 0 {
		C = C + E
		D = D + E
		al = ao
		goto N
	}
	F = B
	goto l
P:
	K = t
	goto k
d:
	m.G0 = l + 1024
	goto P
C:
	s = c
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = s - 1
	if !(ap < 0) {
		a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s+(p-1)))))
		*(*int32)(unsafe.Add(b, uint32(l+a2<<2))) = s
		s = ap
		goto Q
	}
	aq = e
	ar = c
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = aq - ar
	if uint32(k) < uint32(d) {
		t = q
		goto d
	}
	G = c
	H = k
	I = p
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto T
	}
	J = 1
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aY == aZ {
		G = G - J
		H = H + J
		I = I + J
		goto S
	}
	if d == k {
		t = q
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	a1 = *(*int32)(unsafe.Add(b, uint32(l+a0<<2)))
	aq = k
	ar = a1
	goto R
T:
	t = k
	goto d
}
func Fn9084(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, V, b, q, r, s, j, B, C, W, X, Y, Z, t, D, E int32
	var F, g, e, G, aa, k, ab, ac, u, ad, ae, af, H, v, ag, ah int32
	var l, ai, aj, w, I, J, K, f, d, h, n, ak, al, am, L, N int32
	var an, O, x, ao, ap, aq, ar, P, o, as, Q, at, au, R, S, y int32
	var T, z, U, av, A, aw, ax, ay, az, aA, p int32
	var aB int64
	_ = Y
	i = 0
	V = m.G0
	b = V - 400
	m.G0 = b
	q = i
	r = i
	s = i
	j = i
	B = -1
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch B - 1 {
	case 0:
		K = q
		f = r
		d = s
		h = j
		goto e
	case 1:
		F = q
		g = r
		e = s
		goto f
	default:
	}
	C = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if W != 1 {
		p = C
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if X != 0 {
		p = C
		goto b
	}
	Y = 75658232
	Z = *(*int32)(unsafe.Add(a, _consts[72]))
	t = b + 192
	*(*int32)(unsafe.Add(a, _consts[72])) = t
	D = b + 8
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 400
	m.StepsLeft = c
	return p
l:
	*(*int32)(unsafe.Add(a, _consts[72])) = d
	p = Q
	goto b
c:
	p = -1
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[72])) = d
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aA)
	goto c
a:
	au = int32(m.ExcTag)
	aB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	m.StepsLeft = c
	return 0
e:
	if K != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	n = b + 368
	m.StepsLeft = c - 1
	ak = Fn11851(m, n, b+15)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if am == 1 {
		goto p
	}
	Q = ak
q:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	m.StepsLeft = c - 1
	Fn12037(m, b+368)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
f:
	if F == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(af)
	goto c
s:
	F = 0
	g = l1 + 13
	e = Z
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = 0
	m.StepsLeft = c - 1
	Fn10210(m, H, ag, ah, b+368, l, l, l, l)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	if aj == 0 {
		goto c
	}
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[72])) = w
	I = b + 8
	J = 0
	if 0|base.B2i32(I == J) == J {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = k
	v = k
	goto g
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if aa&4 == 0 {
		H = G
		v = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g
	m.StepsLeft = c - 1
	k = Fn9560(m)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	base.MemoryCopy(m, k, ac, int32(156))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ad&64 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
	goto h
u:
	K = 0
	f = g
	d = e
	h = v
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if L == 10 {
		goto v
	}
	O = n
	x = L
w:
	switch x {
	case 0:
		P = 8631125
		goto i
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = c - 1
	ar = Fn9610(m, x)
	a = m.M
	c = m.StepsLeft
	o = ar
d:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	m.StepsLeft = c - 1
	Fn12114(m, 8790884, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = -1
	goto q
v:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	x = an
	goto w
i:
	o = P
	goto d
y:
	P = 8679773
	goto i
x:
	o = 8694171
	goto d
z:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	o = aq + 16
	goto d
n:
	R = int32(aB)
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	T = b + 8
	z = 0
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(U == z)|base.B2i32(T == z) == z {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if A != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn26063(m, y, S)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == T {
		goto D
	}
	A = 0
E:
	goto B
D:
	A = U
	goto E
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+388))
	q = S
	r = aw
	s = ax
	j = ay
	B = A
	goto j
}
func Fn9509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, l, u, v, n, w, x, y, z, e, f, A, o, B int32
	var C, D, E, F, G, g, h, H, p, I, d, J, K, L, N, O int32
	var P, Q, q, R, S, T, U, V, W, r, X, s, i, Y, j int32
	var Z, aa int64
	t = m.G0
	c = t - 112
	m.G0 = c
	if 6 < uint32(l2) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(1) << (uint(l2) % 32)
	if l&104 != 0 {
		goto g
	}
	if l&20 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn26287(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9575(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto i
	}
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
b:
	m.StepsLeft = b - 1
	Fn9501(m, k, l4, c+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn26287(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn9575(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	p = h + 16
	if g != 0 {
		goto l
	}
m:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(K)
	Z = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(d)+23)) = aa
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	N = Fn10212(m, L, d, c+96, 3, c+48)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn12037(m, c+80)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if N == -1 {
		goto n
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if s&254 != 2 {
		i = 0
		goto e
	}
	i = base.B2i32(s == 3)
e:
	m.StepsLeft = b - 1
	Fn12037(m, c+96)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = i
f:
	m.G0 = c + 112
	m.StepsLeft = b
	return j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn9413(m, l0, l4, 8, 2, 1, 35, 8829001, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	goto f
h:
	if l2 != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	if l3 == 0 {
		goto b
	}
	n = c + 80
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	Fn9672(m, n, 0, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn9672(m, n, 1, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	base.MemoryCopy(m, o, l3, e)
	goto j
k:
	m.StepsLeft = b - 1
	Fn12037(m, c+80)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	goto f
l:
	base.MemoryCopy(m, p, l1, g)
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W + r
	m.StepsLeft = b - 1
	Fn9413(m, l0, l4, 8, 2, 1, 39, 9054108, c+r)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	goto e
}
func Fn9567(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, e, f, o, p, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j != 0 {
		goto a
	}
	e = l0 + 4095
	m.StepsLeft = a - 1
	f = Fn9568(m, c, int32(uint32(e)>>12))
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = a
	return i
a:
	k = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
b:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = p + e&-4096
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) < uint32(g) {
		goto e
	}
	h = d
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	i = f
	goto d
e:
	h = g
	goto f
}
func Fn9603(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[72])) = j
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	p = o & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn9526(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 3
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn12097(m)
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
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	if N != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[77])) = 2
	O = *(*int32)(unsafe.Add(a, _consts[75]))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	x = l & w
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = c - 1
	g = Fn9575(m, f&-8+24)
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
	h = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn9527(m, h)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[78])) = g
	C = base.B2i32(d == 0)
	if d != 0 {
		goto o
	}
p:
	U = 75658232
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	n = b + 16
	*(*int32)(unsafe.Add(a, _consts[72])) = n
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
	Fn26301(m, h)
	a = m.M
	c = m.StepsLeft
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	m.StepsLeft = c - 1
	Fn10184(m)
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
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = c - 1
	Fn12101(m, G, X, Y, Z)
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
	Fn26063(m, q, I)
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
func Fn10037(m *base.Module, l0 int32) {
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
	X = Fn9970(m, u, 70, l0, u)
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
	V = Fn9970(m, t, 70, l0, t)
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
	Fn12036(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto a
l:
	k = *(*int32)(unsafe.Add(a, _consts[81]))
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
	j = *(*int32)(unsafe.Add(a, _consts[81]))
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
func Fn10344(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn9580(m, c, 1, v, 24)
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
	Fn9527(m, c)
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
	Fn12108(m, 1, 8598227, 0)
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
	ai = Fn11893(m, l0+ah, k, F)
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
	Fn12036(m, an)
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
	g = Fn9575(m, A&-8+24)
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
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 75657976
	goto m
}
func Fn10472(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10464(m)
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
	Fn12036(m, aw)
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
	B = Fn11466(m, g)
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
	h = Fn11486(m, l, ai)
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
	Fn10473(m)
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
	Fn10462(m, e, 0, J, l1, l0)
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
	Fn11809(m, e)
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
	S = Fn10271(m, z)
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
	f = Fn11438(m)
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
	Fn10256(m)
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
	Fn11500(m, f)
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
	Fn10264(m)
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
func Fn10540(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10532(m, d, 0, l1, l0)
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
	Fn12036(m, as)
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
	f = Fn11486(m, h, 75657976)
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
	Fn10274(m, k, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 75657976
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[82])))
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
	Fn12036(m, am)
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
	x = Fn11466(m, e)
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
	Fn10531(m, F, 0, l1, l0)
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
	c = Fn11438(m)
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
	Fn10256(m)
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
	Fn11500(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = b - 1
	Fn10268(m, l0)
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
	Fn10264(m)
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
func Fn10638(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn9575(m, C&-8+24)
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
	Fn9527(m, c)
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
	f = Fn9575(m, q&-8+24)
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
	V = Fn11870(m, h)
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
	Fn10267(m, l0)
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
func Fn10642(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn9575(m, C&-8+24)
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
	Fn9527(m, c)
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
	f = Fn9575(m, q&-8+24)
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
	V = Fn11870(m, h)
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
	Fn10268(m, l0)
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
func Fn10821(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10268(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn10492(m, k, p, l1, l0)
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
	av = Fn26274(m, n+16, j+16, O)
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
	Fn10240(m, e, 8402415)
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
	F = *(*int32)(unsafe.Add(a, _consts[83]))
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
	ag = Fn11758(m, af, r)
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
	ab = Fn10204(m)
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
	Fn10238(m, e)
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
	J = Fn11466(m, I)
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
	aG = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn9571(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10967(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn11870(m, l)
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
	ag = Fn26274(m, j+16, d+16, A)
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
	Fn9527(m, f)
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
	Fn12036(m, an)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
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
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if aM != 1 {
		P = N
		goto j
	}
	Q = N
K:
	m.StepsLeft = b - 1
	aO = Fn10297(m, l0, Q)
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
	n = 75658144
	goto p
n:
	m.StepsLeft = b - 1
	Y = Fn10226(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = b - 1
	ab = Fn11997(m, d)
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
	if aB == 26 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn11885(m, c)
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
	Fn11860(m, 18)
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
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn11061(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn10663(m, l0, l1)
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
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	x = Fn9661(m, n, w)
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
	F = Fn9575(m, r)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = u
	if k&393216 == t {
		goto l
	}
	if k&131072 != 0 {
		goto m
	}
	if k&262144 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = l0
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
	A = Fn9575(m, (z+o)<<4+48)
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
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	if J == 6797 {
		j = f
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[86])) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b
	return N + 28 | 1
m:
	m.StepsLeft = b
	return 1
n:
	O = 75658288
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[86])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[89])) = Q
	*(*int32)(unsafe.Add(a, _consts[88])) = l
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = R - e
	if v == 16384 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[90]))
	if 31 < uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[91]))
	if v == Y {
		Z = 75659396
		aa = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
		*(*int32)(unsafe.Add(a, _consts[92])) = e
		ab = 75659400
		ac = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = ac + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	if 31 < uint32(S) {
		goto d
	}
	T = 75659404
	U = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[94])) = e
	V = 75659408
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = W + 1
	goto b
}
func Fn11152(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(ac))) = 24013224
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
	d = Fn11441(m, n)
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
	Fn11447(m, d)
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
func Fn11222(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10726(m, e, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 75657976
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
	Fn10726(m, f, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 75657976
c:
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if L != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[95]))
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
	Fn12036(m, ai)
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
	Fn12036(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	Fn12036(m, R)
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
	Fn12036(m, X)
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
	Fn10283(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn11482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = Fn11473(m, l0, 0)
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
	J = Fn11444(m, l0, 0)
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
	G = Fn11451(m, l0, 0)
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
	L = Fn11451(m, l0, 0)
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
	X = Fn11450(m, l0, 0)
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
	T = Fn9575(m, e<<4|8)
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
	P = Fn9525(m, e<<4|8)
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
	R = Fn9560(m)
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
func Fn11495(m *base.Module, l0 int32, l1 int32) {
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
	Fn9527(m, e)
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
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	ap = *(*int32)(unsafe.Add(a, _consts[97]))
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
	w = Fn11998(m, l1+16, R)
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
	Fn26301(m, e)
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
func Fn11668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, Q, f, A, B, q, R, S, g, C, D, E, r, F, h, l int32
	var c, T, U, n, e, d, G, H, s, V, i, t, I, J, W, X int32
	var Y, Z, K, aa, L, N, ab, j, o, p, u, O, ac, v, ad, ae int32
	var af, ag, P, w, x, y, k int32
	z = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	A = 8541757
	B = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if B == -2 {
		e = A
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = B
	q = 1
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	S = int32(*(*int16)(unsafe.Add(b, uint32(R))))
	g = int32(*(*int16)(unsafe.Add(b, uint32(S<<(uint(q)%32))+uint32(_consts[98]))))
	if g == -953 {
		goto d
	}
	C = 185
	D = 11086 - g
	if C <= D {
		goto g
	}
	E = D
h:
	r = 0
	if r < g {
		goto i
	}
	F = r
j:
	h = (r - g) & (g >> 31)
	l = F << 1
	c = z
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < E {
		goto l
	}
	switch c + 2 {
	case 0:
		k = c
		goto b
	default:
	case 2:
		goto d
	}
	switch c + 3 {
	case 0:
		k = -2
		goto b
	default:
		e = A
		d = c + 1
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	}
a:
	G = 0
	if G < d {
		goto q
	}
	H = G
r:
	s = 1
	m.StepsLeft = a - 1
	V = Fn26287(m, e)
	b = m.M
	a = m.StepsLeft
	i = V - d<<(uint(s)%32) + s
	t = f
	I = H + s
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = I - 1
	if J == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(b, uint32(t)))
	X = *(*int32)(unsafe.Add(b, uint32(W<<2)+uint32(_consts[99])))
	m.StepsLeft = a - 1
	Y = Fn11670(m, 0, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	K = Y + i
	if base.B2i32(K < i) == 0 {
		i = K
		t = t + 4
		I = J
		goto s
	}
	k = -2
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return k
d:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = -2
	e = 8528174
	d = q
	goto a
g:
	E = C
	goto h
i:
	F = g
	goto j
l:
	if h == 1 {
		n = c
		goto c
	}
	T = int32(*(*int16)(unsafe.Add(b, uint32(l)+uint32(_consts[100]))))
	if h != T {
		n = c
		goto c
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l)+uint32(_consts[101]))))
	if U == 64929 {
		n = c
		goto c
	}
	if c == 4 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(f|4+c<<2))) = h
	n = c + 1
c:
	h = h + 1
	l = l + 2
	c = n
	goto k
u:
	e = 8528174
	d = q
	goto a
p:
	e = 8525540
	d = 5
	goto a
o:
	e = 8525600
	d = 4
	goto a
n:
	e = 8525654
	d = 3
	goto a
m:
	e = 8527208
	d = 2
	goto a
q:
	H = d
	goto r
t:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aa < i {
		goto v
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = 0
	o = ab
	p = e
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(u)
	if u != 37 {
		goto x
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p)+1)))
	if base.B2i32(ac != 115)|base.B2i32(d <= j) == 0 {
		goto y
	}
	P = 1
	w = j
	x = P
	y = P
f:
	j = w
	o = o + y
	p = x + p
	goto w
e:
	m.StepsLeft = a
	return 0
v:
	L = i << 1
	if L < i {
		goto z
	}
	N = L
A:
	*(*int32)(unsafe.Add(b, uint32(l0))) = N
	k = -1
	goto b
z:
	N = 2147483647
	goto A
x:
	O = 1
	if u != 0 {
		w = j
		x = O
		y = O
		goto f
	}
	k = 0
	goto b
y:
	v = 2
	ad = *(*int32)(unsafe.Add(b, uint32(f+j<<(uint(v)%32))))
	ae = *(*int32)(unsafe.Add(b, uint32(ad<<(uint(v)%32))+uint32(_consts[99])))
	m.StepsLeft = a - 1
	af = Fn11670(m, o, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	w = j + 1
	x = v
	y = af
	goto f
}
func Fn11856(m *base.Module, l0 int32) {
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
	Fn12037(m, l0)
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
	Fn12037(m, l0)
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
	B = Fn11857(m, l0, 0)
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
	Fn9527(m, f)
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
	Fn12037(m, l0)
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
	Fn12037(m, l0)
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
	Fn11853(m, d)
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
	Fn11853(m, d)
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
	R = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8526202, c)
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
	Fn9571(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12098(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[76])) = y
	Q = 75658232
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	n = c + 368
	*(*int32)(unsafe.Add(a, _consts[72])) = n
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
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	m.StepsLeft = b - 1
	Fn11502(m, 75658392)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[103]))
	if aq != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	m.StepsLeft = b - 1
	Fn9526(m)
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
	*(*int32)(unsafe.Add(a, _consts[72])) = t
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
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	m.StepsLeft = b - 1
	Fn10190(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 75658232
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	o = c + 192
	*(*int32)(unsafe.Add(a, _consts[72])) = o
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
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(S)
	f = *(*int32)(unsafe.Add(a, _consts[105]))
	if f != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn11981(m, 75662668)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11981(m, 75662704)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11965(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11964(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[106])) = 0
	aa = 0
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aa)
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
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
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
	r = *(*int32)(unsafe.Add(a, _consts[108]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	Fn11498(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	Fn9572(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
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
	ai = Fn11606(m, ah, 8)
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
	Fn9940(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ar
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
	Fn26063(m, u, L)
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
func Fn12204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, J, h, K, r, L, N, s, O, P, t, Q, R, u, S, T int32
	var v, U, V, W, X, Y, Z, aa, ab, d, w, ac, f, x, ad, j int32
	var k, i, y, ae, l, z, af, A, ag, B, ah, ai, C, aj, ak, D int32
	var al, am, E, an, ao, F, ap, aq, G, H, I, n, o, p, q, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, g int32
	var e int64
	c = 0
	J = m.G0
	h = J - 16
	m.G0 = h
	if l4 == c {
		goto i
	}
	if l13 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Z = Fn12635(m, h+12, l13, l14)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		n = c
		o = c
		p = c
		q = c
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = ab
k:
	if d == 0 {
		goto l
	}
	if l6 == 0 {
		f = c
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn12620(m, l6)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto e
	}
	j = d
	k = 0
f:
	G = j
	H = k
	I = 0
m:
	n = G
	o = H
	p = I
	q = 0
d:
	ar = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
i:
	if l0 == 0 {
		g = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		g = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto t
	}
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	g = c
	goto b
n:
	L = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
t:
	S = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
v:
	U = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
g:
	if l9 != 0 {
		goto x
	}
	l = c
y:
	if l10 != 0 {
		goto z
	}
	A = 0
A:
	if l0 == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D != 0 {
		goto F
	}
G:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto H
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l12
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l11
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	g = 0
	goto b
j:
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, 8802689)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto k
l:
	j = 0
	k = c
	goto f
e:
	if l8 == 0 {
		i = c
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn12620(m, l8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto g
	}
	j = d
	k = f
	goto f
x:
	m.StepsLeft = b - 1
	y = Fn12620(m, l9)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		G = d
		H = f
		I = i
		goto m
	}
	l = y
	goto y
z:
	m.StepsLeft = b - 1
	z = Fn12620(m, l10)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z == 0 {
		n = d
		o = f
		p = i
		q = l
		goto d
	}
	A = z
	goto A
B:
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
D:
	aj = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto E
F:
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
H:
	an = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12310(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, k, l, I, n, o, p, q, J, r, f, s, d, t int32
	var u, K, v, w, L, N, x, O, P, y, Q, R, z, S, T, A int32
	var U, V, B, W, c, C, X, g, D, Y, E, Z, F, aa, G, ab int32
	var ac int32
	var H, h int64
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i <= 0 {
		goto d
	}
	e = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	k = e - j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != j {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if p == q {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12340(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < r {
		e = r
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = H
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = H
	d = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if d == s {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 9223372032559808512
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == t {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = K << 3
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, u, int32(0), v)
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if y != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if z != 0 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if A != 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto u
	}
v:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+468)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(X != c)
	g = l0 + 72
	if g != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if D != 0 {
		goto y
	}
z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if E != 0 {
		goto A
	}
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if F != 0 {
		goto C
	}
e:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ab == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12202(m, l0+384)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l+e<<2-8)))
	n = I
	goto h
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto r
s:
	U = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn12416(m, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn12217(m, D, 8099)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn12217(m, E, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 0
	goto B
C:
	m.StepsLeft = b - 1
	Fn12668(m, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12699(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, aH, j, aI, aJ, O, P, aK, aL, aM, aN, aO, aP, aQ, aR, c int32
	var g, aS, Q, aT, aU, R, aV, aW, n, aX, t, d, e, aY, h, aZ int32
	var a0, a1, S, a2, u, v, T, w, x, a3, a4, U, a5, V, W, X int32
	var Y, y, Z, z, A, a6, a7, aa, a8, ab, ac, ad, ae, B, af, C int32
	var D, a9, ba, ag, bb, ah, ai, aj, ak, E, al, F, G, bc, bd, am int32
	var be, an, ao, ap, aq, bf, H, ar, I, J, bg, bh, as, bi, at, au int32
	var av, aw, i, ax, l, bj, k, o, p, K, bk, bl, ay, L, q, N int32
	var az, aA, aB, r, f, bm, bn, bo, bp, bq, br, aC, aD, aE, aF, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, aG, bC, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aK, aM, aP, aZ, bk, bm, br, bs, bv, by, bA, bC
	s = 0
	aH = m.G0
	j = aH - 16
	m.G0 = j
	m.StepsLeft = a - 1
	aI = Fn12586(m, l0, 1, 9062005)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, uint32(O)+12))
	if P == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aK = Fn12615(m, l0, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn12586(m, l0, 1, 8949350)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	aO = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	aP = Fn12615(m, l0, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aR == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = 0
	if c == g {
		h = g
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch aS | 32 - 99 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		h = g
	case 6:
		d = 8571949
		e = c
		goto b
	case 10:
		goto k
	case 11:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	}
c:
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aZ = Fn12586(m, l0, 2, 9049781)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if a1 != 0 {
		i = s
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if S == 0 {
		i = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(S)+36))
	if a2 != 0 {
		i = s
		goto d
	}
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	T = 8673010
	if v != T {
		goto o
	}
p:
	X = 0
q:
	Y = X
r:
	if Y == 0 {
		i = u
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	Z = 8591817
	if y != Z {
		goto s
	}
t:
	ad = 0
u:
	ae = ad
v:
	if ae == 0 {
		i = u
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	af = 8819037
	if B != af {
		goto w
	}
x:
	aj = 0
y:
	ak = aj
z:
	if ak == 0 {
		i = u
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	al = 8717109
	if E != al {
		goto A
	}
B:
	ap = 0
C:
	aq = ap
D:
	if aq != 0 {
		i = 0
		goto d
	}
	bf = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(b, uint32(bf)+8))
	ar = 8837597
	if H != ar {
		goto E
	}
F:
	av = 0
G:
	aw = av
H:
	i = base.B2i32(aw == 0)
d:
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ax != 0 {
		goto I
	}
J:
	m.StepsLeft = a - 1
	bC = Fn12586(m, l0, 1, 9051904)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	m.G0 = j + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	aY = Fn12626(m, e+1, d)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(aY == 0)
	goto c
f:
	d = t
	e = c
	goto b
n:
	t = 8780668
	goto f
m:
	t = 8400018
	goto f
l:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aW&223 != 79 {
		h = g
		goto c
	}
	n = c + 2
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch aX | 32 - 104 {
	case 0:
		d = 8673071
		e = n
		goto b
	default:
		h = g
		goto c
	case 10:
		goto K
	case 11:
		goto L
	case 15:
		goto M
	}
k:
	t = 8719087
	goto f
j:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch aU | 32 - 101 {
	case 0:
		goto N
	default:
		h = g
		goto c
	case 4:
		d = 8798130
		e = c + 1
		goto b
	}
i:
	Q = c + 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch aT | 32 - 104 {
	case 0:
		d = 8799036
		e = Q
		goto b
	default:
		h = g
		goto c
	case 7:
	}
	d = 8468359
	e = Q
	goto b
N:
	R = c + 2
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch aV | 32 - 99 {
	case 0:
		d = 8700371
		e = R
		goto b
	default:
		h = g
		goto c
	case 3:
	}
	d = 8563303
	e = R
	goto b
M:
	d = 8571890
	e = n
	goto b
L:
	d = 8748390
	e = n
	goto b
K:
	d = 8673957
	e = n
	goto b
o:
	if v == 0 {
		goto O
	}
	w = v
	x = T
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(a3)+uint32(_consts[113]))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[113]))))
	V = a4 - a5
	if V != 0 {
		X = V
		goto q
	}
	W = 1
	if U != 0 {
		w = w + W
		x = x + W
		goto P
	}
	goto p
O:
	Y = -1
	goto r
s:
	if y == 0 {
		goto Q
	}
	z = y
	A = Z
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(a6)+uint32(_consts[113]))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[113]))))
	ab = a7 - a8
	if ab != 0 {
		ad = ab
		goto u
	}
	ac = 1
	if aa != 0 {
		z = z + ac
		A = A + ac
		goto R
	}
	goto t
Q:
	ae = -1
	goto v
w:
	if B == 0 {
		goto S
	}
	C = B
	D = af
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[113]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+uint32(_consts[113]))))
	ah = ba - bb
	if ah != 0 {
		aj = ah
		goto y
	}
	ai = 1
	if ag != 0 {
		C = C + ai
		D = D + ai
		goto T
	}
	goto x
S:
	ak = -1
	goto z
A:
	if E == 0 {
		goto U
	}
	F = E
	G = al
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[113]))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(am)+uint32(_consts[113]))))
	an = bd - be
	if an != 0 {
		ap = an
		goto C
	}
	ao = 1
	if am != 0 {
		F = F + ao
		G = G + ao
		goto V
	}
	goto B
U:
	aq = -1
	goto D
E:
	if H == 0 {
		goto W
	}
	I = H
	J = ar
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+uint32(_consts[113]))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(as)+uint32(_consts[113]))))
	at = bh - bi
	if at != 0 {
		av = at
		goto G
	}
	au = 1
	if as != 0 {
		I = I + au
		J = J + au
		goto X
	}
	goto F
W:
	aw = -1
	goto H
I:
	l = ax
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l)+4))
	switch bj - 3 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
e:
	aG = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if aG != 0 {
		l = aG
		goto Y
	}
	goto J
aa:
	m.StepsLeft = a - 1
	bv = Fn12586(m, l0, 1, 9040153)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	by = Fn12615(m, l0, bx)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn12586(m, l0, 1, 8948209)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
Z:
	k = *(*int32)(unsafe.Add(b, uint32(l)+40))
	if k == 0 {
		goto e
	}
	if i != 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn12585(m, l0, k, -1, 5)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
ab:
	o = 0
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = k + o
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(K != 32)&(base.B2i32(K == 11)|base.B2i32(uint32((K-14)&255) < 251)) == 0 {
		goto ad
	}
	if uint32(k) < uint32(p) {
		goto ae
	}
	ay = k
af:
	L = p
	q = ay
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L
	az = q ^ -1 + L
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 1
	aB = az + aA
	r = N + aA
	f = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if 93 < uint32((f-33)&255) {
		goto ai
	}
	if f&251 != 34 {
		N = r
		az = aB
		goto ah
	}
ai:
	if uint32(q) < uint32(r-1) {
		goto aj
	}
ak:
	if uint32((f-127)&255) <= 161 {
		goto al
	}
	br = base.B2i32(f == 34)
	if f == 34 {
		goto am
	}
	aC = 5
an:
	if f == 34 {
		goto ao
	}
	aD = 8947998
ap:
	aE = aC
	aF = aD
aq:
	m.StepsLeft = a - 1
	bs = Fn12586(m, l0, aE, aF)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	L = r
	q = r
	goto ag
ad:
	o = o + 1
	goto ac
ae:
	m.StepsLeft = a - 1
	bk = Fn12586(m, l0, o, k)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = p
	goto af
aj:
	m.StepsLeft = a - 1
	bm = Fn12586(m, l0, aB, q)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ak
al:
	if f == 0 {
		goto e
	}
	bo = 37
	*(*uint8)(unsafe.Add(b, uint32(j)+13)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(f&15)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(b, uint32(j)+15)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(f)>>4))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(b, uint32(j)+14)) = uint8(bq)
	aE = 3
	aF = j + 13
	goto aq
am:
	aC = 6
	goto an
ao:
	aD = 8947901
	goto ap
}
func Fn13397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, W, s, e, c, d, ah, ai, t, aj, u, v, w, X, Y, ak int32
	var Z, x, y, z, al, f, A, aa, g, B, ab, C, D, h, E, ac int32
	var am, i, F, G, H, I, J, K, an, j, ao, k, ap, l, L, ad int32
	var n, N, o, O, P, Q, R, S, p, aq, q, ar, r, T, ae, af int32
	var as, U, at, ag int32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if V == 0 {
	} else {
		W = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		if base.B2i32(W<<(uint(s)%32) <= V)|base.B2i32(base.I32_popcnt(s) != W) != 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
			c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			d = e + c
			ah = *(*int32)(unsafe.Add(a, uint32(l1)))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
			t = (0 - ah*ai) & 7
			switch base.I32_ctz(s) {
			case 0:
				if c == 0 {
				} else {
					as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					if int32(uint32(as)>>(uint(t)%32)) != 0 {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
					} else {
					}
					if c < 2 {
					} else {
						U = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
							if at != 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
							} else {
							}
							ag = U - 1
							if uint32(e) < uint32(ag) {
								U = ag
								continue
							}
							break
							break
						}
					}
				}
			case 1:
				if c == 0 {
				} else {
					am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					i = int32(uint32(am) >> (uint(t) % 32))
					F = int32(uint32(i) >> 6)
					G = 3
					H = int32(uint32(i)>>4) & G
					I = int32(uint32(i)>>2) & G
					J = i & G
					K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					an = base.B2i32(K < J)
					if K < J {
						j = J
					} else {
						j = K
					}
					ao = base.B2i32(uint32(j) < uint32(I))
					if uint32(j) < uint32(I) {
						k = I
					} else {
						k = j
					}
					ap = base.B2i32(uint32(k) < uint32(H))
					if uint32(k) < uint32(H) {
						l = H
					} else {
						l = k
					}
					if uint32(l) < uint32(F) {
						L = F
					} else {
						L = l
					}
					ad = 0
					if base.B2i32(ap|(ao|an) == ad)&base.B2i32(uint32(F) <= uint32(l)) == ad {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = L
					} else {
					}
					if c < 2 {
					} else {
						n = L
						N = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							o = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
							O = int32(uint32(o) >> 6)
							P = 3
							Q = int32(uint32(o)>>4) & P
							R = int32(uint32(o)>>2) & P
							S = o & P
							if n < S {
								p = S
							} else {
								p = n
							}
							aq = base.B2i32(uint32(p) < uint32(R))
							if uint32(p) < uint32(R) {
								q = R
							} else {
								q = p
							}
							ar = base.B2i32(uint32(q) < uint32(Q))
							if uint32(q) < uint32(Q) {
								r = Q
							} else {
								r = q
							}
							if uint32(r) < uint32(O) {
								T = O
							} else {
								T = r
							}
							ae = 0
							if base.B2i32(ar|(base.B2i32(uint32(n) < uint32(S))|aq) == ae)&base.B2i32(uint32(O) <= uint32(r)) == ae {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = T
							} else {
							}
							af = N - 1
							if uint32(e) < uint32(af) {
								n = T
								N = af
								continue
							}
							break
							break
						}
					}
				}
			case 2:
				if c == 0 {
				} else {
					ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					Z = int32(uint32(ak) >> (uint(t) % 32))
					x = int32(uint32(Z) >> 4)
					y = Z & 15
					z = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					al = base.B2i32(z < y)
					if z < y {
						f = y
					} else {
						f = z
					}
					if uint32(f) < uint32(x) {
						A = x
					} else {
						A = f
					}
					aa = 0
					if base.B2i32(al == aa)&base.B2i32(uint32(x) <= uint32(f)) == aa {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = A
					} else {
					}
					if c < 2 {
					} else {
						g = A
						B = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
							C = int32(uint32(ab) >> 4)
							D = ab & 15
							if g < D {
								h = D
							} else {
								h = g
							}
							if uint32(h) < uint32(C) {
								E = C
							} else {
								E = h
							}
							if base.B2i32(uint32(C) <= uint32(h))&base.B2i32(uint32(D) <= uint32(g)) == 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = E
							} else {
							}
							ac = B - 1
							if uint32(e) < uint32(ac) {
								g = E
								B = ac
								continue
							}
							break
							break
						}
					}
				}
			case 3:
				if c == 0 {
				} else {
					aj = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					u = d
					v = aj
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						if v < w {
							*(*int32)(unsafe.Add(a, uint32(l0)+428)) = w
							X = w
						} else {
							X = v
						}
						Y = u - 1
						if uint32(e) < uint32(Y) {
							u = Y
							v = X
							continue
						}
						break
						break
					}
				}
			default:
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn13486(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, z, aS, X, Y, aT, Z, aa, ab, aU, ac, aV, aW, aX, aY, ad int32
	var ae, af, ag, ah, ai, aj, aZ, A, B, a0, C, D, a1, g, E, a2 int32
	var a3, a4, a5, a6, F, ak, c, h, a7, G, al, am, i, H, I, j int32
	var k, J, a8, K, a9, e, an, ao, ap, s, aq, ba, L, ar, l, N int32
	var O, n, o, P, bb, Q, bc, f, as, at, au, t, av, bd, R, aw int32
	var u, ax, be, v, bf, bg, w, ay, p, az, bh, aA, aB, q, aC, bi int32
	var aD, S, aE, aF, bj, bk, bl int32
	var aG, aH, aI, aJ, aK, x, aL, T, U, aM, y, bm, aN, V, aO, aP int64
	var W, d, bn, bo, bp, r, aQ int64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aR&2 != 0 {
		goto q
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if l1 != -1 {
		d = l1
		goto b
	}
	if l4&8192 != 0 {
		goto r
	}
s:
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aJ = aI + 1
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if uint64(aK) <= uint64(aJ) {
		goto t
	}
	V = aI
	aO = aJ
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aO
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = aU + base.I32_wrap_i64(V)<<4
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+5)) = aP
	*(*int64)(unsafe.Add(a, uint32(ac))) = aP
	W = V
v:
	if 0 <= W {
		d = W
		goto b
	}
	m.StepsLeft = b
	return -1
q:
	z = l0 + 8
	if z != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return -1
w:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = 25
	goto x
b:
	if l2 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aV = Fn13521(m, l0, d, l2, l4)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if bn == aG {
		aQ = -1
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn13458(m, aX+base.I32_wrap_i64(d)<<4)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aG
	m.StepsLeft = b
	return -1
r:
	m.StepsLeft = b - 1
	aH = Fn13511(m, l0, l2, l4, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aH != -1 {
		d = aH
		goto b
	}
	goto s
a:
	m.StepsLeft = b
	return 0
t:
	X = l0 - -64
	Y = l0 + 56
	x = 16
	aL = aK << 1
	if uint64(aL) <= uint64(x) {
		goto y
	}
	T = aL
z:
	if 1024 <= uint64(T) {
		goto A
	}
	U = T
B:
	if base.B2i32(U == 0) == 0 {
		goto C
	}
D:
	ab = 1
E:
	if ab == 0 {
		W = -1
		goto v
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	V = aN
	aO = aN + 1
	goto u
y:
	T = x
	goto z
A:
	U = 1024
	goto B
h:
	aa = 0
	m.StepsLeft = b - 1
	Fn13464(m, l0+8, 14, aa)
	a = m.M
	b = m.StepsLeft
	ab = aa
	goto E
C:
	aM = *(*int64)(unsafe.Add(a, uint32(Y)))
	y = aM + U
	if uint64(aM) <= uint64(y) {
		goto F
	}
G:
	goto h
H:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Z = Fn26303(m, aT, base.I32_wrap_i64(x*y))
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = y
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	goto D
F:
	bm = base.I64_div_u_s(int64(4294967295), x)
	if uint64(y) <= uint64(bm) {
		goto H
	}
	goto G
g:
	m.StepsLeft = b
	return aQ
f:
	ad = -1
	ae = 18
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(bo) <= uint64(d) {
		A = ae
		goto i
	}
	af = base.I32_wrap_i64(d)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+af<<4)+4))
	if ah != 0 {
		B = ah
		goto j
	}
	ai = ag + af<<4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		A = ae
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+12)))
	if aZ&1 == 0 {
		B = aj
		goto j
	}
	A = 23
i:
	m.StepsLeft = b - 1
	Fn13464(m, l0+8, A, 0)
	a = m.M
	b = m.StepsLeft
	B = 0
j:
	if B == 0 {
		S = ad
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a0&2 != 0 {
		goto I
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(bp) <= uint64(d) {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = a1 + base.I32_wrap_i64(d)<<4
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E != 0 {
		goto K
	}
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3 != 0 {
		goto M
	}
	F = E
N:
	if F != 0 {
		al = F
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	c = Fn26300(m, 112)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	if c != 0 {
		al = c
		goto l
	}
	G = l0 + 8
	if G != 0 {
		goto Q
	}
R:
	v = -1
c:
	if v < 0 {
		S = ad
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+base.I32_wrap_i64(d)<<4)+4))
	w = bg + 52
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 0 {
		goto S
	}
	p = ay
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn26301(m, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26301(m, p)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		p = az
		goto T
	}
	aA = 0
U:
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aB == 0 {
		goto V
	}
	q = aB
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	Fn26301(m, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26301(m, q)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		q = aC
		goto W
	}
	aD = 0
X:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aD
	S = 0
k:
	aE = S
Y:
	if aE < 0 {
		goto Z
	}
	aF = base.I32_wrap_i64(d) << 4
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn13597(m, aF+bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(bl+aF)+8)) = l3
	aQ = d
	goto g
I:
	C = l0 + 8
	if C != 0 {
		goto aa
	}
ab:
	aE = -1
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 25
	goto ab
J:
	D = l0 + 8
	if D != 0 {
		goto ac
	}
ad:
	v = -1
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 18
	goto ad
m:
	v = 0
	goto c
K:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a2&8 != 0 {
		goto m
	}
	goto L
M:
	m.StepsLeft = b - 1
	a4 = Fn13478(m, l0, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		v = -1
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = a6
	goto N
l:
	am = l0 + 8
	i = al + 52
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == 0 {
		goto n
	}
	I = 0
	if H == I {
		goto ae
	}
	j = H
	k = I
	J = I
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	m.StepsLeft = b - 1
	e = Fn26300(m, 12)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto ag
	}
ah:
	ap = 0
	m.StepsLeft = b - 1
	Fn13464(m, am, 14, ap)
	a = m.M
	b = m.StepsLeft
	if k == ap {
		goto ai
	}
	s = k
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Fn26301(m, ba)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26301(m, s)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		s = aq
		goto aj
	}
	l = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	if l != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = be | 8
	goto m
O:
	if ak != 0 {
		goto al
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(c))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	Fn1645(m, c+52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -2118778880
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = r
am:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto P
al:
	base.MemoryCopy(m, c, ak, int32(112))
	goto am
Q:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = 14
	goto R
n:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if N == 0 {
		goto an
	}
	O = 0
	if N == O {
		goto ao
	}
	n = N
	o = O
	P = O
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	m.StepsLeft = b - 1
	f = Fn26300(m, 12)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto aq
	}
ar:
	au = 0
	m.StepsLeft = b - 1
	Fn13464(m, am, 14, au)
	a = m.M
	b = m.StepsLeft
	if o == au {
		goto as
	}
	t = o
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	Fn26301(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26301(m, t)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		t = av
		goto at
	}
	u = 0
e:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
an:
	goto ak
ae:
	l = 0
	goto d
au:
	l = L
	goto d
o:
	if J != 0 {
		goto av
	}
aw:
	if k != 0 {
		goto ax
	}
	L = e
ay:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar != 0 {
		j = ar
		k = L
		J = e
		goto af
	}
	goto au
az:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto o
ag:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a9)
	an = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if K == an {
		goto az
	}
	m.StepsLeft = b - 1
	ao = Fn13509(m, a8, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	if ao != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn26301(m, e)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	l = 0
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	goto aw
ax:
	L = k
	goto ay
ao:
	u = 0
	goto e
aA:
	u = R
	goto e
p:
	if P != 0 {
		goto aB
	}
aC:
	if o != 0 {
		goto aD
	}
	R = f
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if aw != 0 {
		n = aw
		o = R
		P = f
		goto ap
	}
	goto aA
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto p
aq:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bc)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if Q == as {
		goto aF
	}
	m.StepsLeft = b - 1
	at = Fn13509(m, bb, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	if at != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn26301(m, f)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	u = 0
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	goto aC
aD:
	R = o
	goto aE
S:
	aA = 0
	goto U
V:
	aD = 0
	goto X
Z:
	m.StepsLeft = b
	return -1
}
func Fn14024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, l, n, S, o, T, U, g, V, W, X, Y, Z, aa, p int32
	var q, ab, ac, ad, ae, af, h, ag, i, r, s, t, u, v, ah, ai int32
	var w, aj, x, ak, al, am, an, e, ao, y, z, ap, aq, A, ar, B int32
	var as, at, C, au, D, E, F, G, H, I, av, aw, J, ax, K, ay int32
	var j, L, f, az, aA, N, aB, aC, c int32
	var aD, O, P, Q, aE, k, aF, aG, aH int64
	R = m.G0
	d = R - 32
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		c = l
		goto b
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if base.B2i32(4 <= uint32(n))&base.B2i32(n != 5) == 0 {
		goto j
	}
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if X != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aa == 4 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto l
	}
	i = 0
m:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -2926318169871755815
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = 16711935
	t = 8
	u = 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_rotr(r&s, t) | base.I32_rotr(r, u)&s
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto n
	}
	P = 1
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	aE = base.I64_div_s(O-P, Q)
	k = (aE + P) * Q
o:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	w = m.T0[ai].(func(*base.Module, int32, int32, int32, int64) int32)(m, v, d+u, t, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	e = w
q:
	if e == 522 {
		goto f
	}
	if e != 0 {
		c = e
		goto b
	}
f:
	if i&1024 != 0 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	A = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, z, y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto b
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	C = m.T0[at].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, d+8, 12, aG)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto b
	}
	D = i
	E = 0
r:
	if D&1024 != 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if F == 3 {
		goto s
	}
	G = 0
t:
	H = G | F
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	J = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, I, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J != 0 {
		c = J
		goto b
	}
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aH
	if base.B2i32(l1 == 0)|E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b - 1
	K = Fn14251(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if K != 0 {
		c = K
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto u
	}
h:
	aB = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	c = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aD
	goto c
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)+48))
	m.StepsLeft = b - 1
	h = m.T0[af].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h&512 == 0 {
		i = h
		goto m
	}
	D = h
	E = 1
	goto r
v:
	c = 5
	goto b
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto i
	}
	goto v
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if S == 0 {
		goto x
	}
y:
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(W)
	goto k
x:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	m.StepsLeft = b - 1
	g = m.T0[U].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 5 {
		goto w
	}
	if g != 0 {
		c = g
		goto b
	}
	goto y
a:
	m.StepsLeft = b
	return 0
n:
	k = 0
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aF != -2926318169871755815 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int64) int32)(m, x, 24998572, 1, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	goto q
s:
	G = 16
	goto t
u:
	f = L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(f)+28)))
	aA = az & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aA)
	N = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if N != 0 {
		f = N
		goto z
	}
	goto h
	goto h
}
func Fn14272(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, i, c, x, T, q, y, j, z, U, r, A, V, W, X int32
	var B, C, Y, s, k, D, Z, aa, t, E, F, ab, f, ac, d, G int32
	var ad, H, ae, af, I, ag, ah, ai, u, aj, l, ak, v, J, K, al int32
	var g, am, e, L, an, N, ao, ap, O, aq, ar, as, w, at, n, h int32
	var P, au, av, Q int32
	var R, aw, S, ax, ay, az int64
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = p - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x <= o {
		goto i
	}
	q = 4
	y = x
	j = o
	z = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(U+q)))
	if r != 0 {
		goto k
	}
	s = y
	k = j
l:
	D = z + 1
	if D < s {
		q = q + 16
		y = s
		j = k
		z = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+516))
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = Z - 1
	if k != 0 {
		h = k
		goto b
	}
m:
	if l1 != 2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if aa == 0 {
		goto c
	}
	t = 0
	E = -1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if ab <= F {
		goto c
	}
	f = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+416))
	d = *(*int32)(unsafe.Add(a, uint32(ac+t)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == f {
		l = f
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae < 2 {
		l = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af + 1
	I = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if I == 0 {
		u = f
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag < p {
		u = f
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R & -268435457
	m.StepsLeft = b - 1
	ah = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw | R&268435456
	u = ah
e:
	m.StepsLeft = b - 1
	Fn14021(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = u
d:
	if l == 0 {
		t = t + 4
		E = F
		goto n
	}
	h = l
b:
	if l1 == 2 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	if P != 0 {
		goto q
	}
f:
	Q = h
r:
	m.StepsLeft = b
	return Q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+516))
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = T - 1
	goto m
k:
	if base.B2i32(l1 != 2) == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	W = Fn14278(m, r, 1, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = W
u:
	if j != 0 {
		goto v
	}
	C = B
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = Y
	k = C
	goto l
s:
	m.StepsLeft = b - 1
	A = Fn14278(m, r, 2, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A != 0 {
		B = A
		goto u
	}
	goto t
a:
	m.StepsLeft = b
	return 0
v:
	C = j
	goto w
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if ak == 0 {
		goto x
	}
	v = 0
	J = -1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if al <= K {
		goto z
	}
	g = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+416))
	e = *(*int32)(unsafe.Add(a, uint32(am+v)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == g {
		n = g
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if ao < 2 {
		n = g
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap + 1
	O = *(*int32)(unsafe.Add(a, uint32(N)+84))
	if O == 0 {
		w = g
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aq < p {
		w = g
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S & -268435457
	m.StepsLeft = b - 1
	ar = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax | S&268435456
	w = ar
h:
	m.StepsLeft = b - 1
	Fn14021(m, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = w
g:
	if n == 0 {
		v = v + 4
		J = K
		goto y
	}
	h = n
	goto b
x:
	h = 0
	goto b
z:
	h = 0
	goto b
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = az
	goto p
q:
	m.StepsLeft = b - 1
	au = m.T0[P].(func(*base.Module, int32) int32)(m, 203)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		Q = 778
		goto r
	}
	goto f
	goto f
}
func Fn14290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, z, n, A, B, C, D, E, o, g, F, G, H, I, J int32
	var d, K, L, N, h, O, P, Q, p, k, R, S, q, T, U, i int32
	var V, r, s, W, X, Y, t, Z, aa, ab, u, v, ac, ad, ae, af int32
	var ag, w int32
	var x, ah, ai, e, aj, y int64
	var l, ak, al, j float64
	_ = I
	f = l2
	x = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&1 != 0 {
		goto a
	}
	switch l1 - 65 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	}
	P = int32(uint32(b)>>3)&2 | b
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(P)
	m.StepsLeft = c - 1
	Fn14289(m, l0, 66, f)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	k = p & -1085
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(k)
	if f != 1 {
		goto k
	}
l:
	if p&2 == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if f == S {
		i = k
		goto e
	}
	m.StepsLeft = c - 1
	q = Fn14062(m, l0, f)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if q != 0 {
		w = q
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = U
e:
	if i&25090 != 2 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if V != 1 {
		goto a
	}
	if i&4096 != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac <= v {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+v))) = uint8(ae)
f:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ag = af | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ag)
a:
	w = 0
n:
	m.StepsLeft = c
	return w
j:
	if b&8 != 0 {
		goto p
	}
	if b&36 != 0 {
		goto q
	}
	if b&18 == 0 {
		h = b
		j = float64(0)
		goto d
	}
	m.StepsLeft = c - 1
	al = Fn13938(m, l0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	h = N
	j = al
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	O = h&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(O)
	goto a
i:
	if b&36 != 0 {
		goto r
	}
	if b&8 != 0 {
		goto s
	}
	if b&18 == 0 {
		d = b
		e = x
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		d = b
		e = x
		goto c
	}
	E = m.G0
	o = 16
	g = E - o
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = c - 1
	I = Fn14105(m, F, g+8, G, H)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + o
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = J
	e = ai
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	K = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(K)
	goto a
h:
	m.StepsLeft = c - 1
	Fn14329(m, l0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	if b&16 != 0 {
		B = b & 62032
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(B)
		goto a
	}
	m.StepsLeft = c - 1
	Fn14289(m, l0, 66, f)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if n&2 == 0 {
		goto a
	}
	A = n&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(A)
	goto a
b:
	m.StepsLeft = c
	return 0
r:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = b
	e = ah
	goto c
s:
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		goto t
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		goto u
	}
	d = b
	e = base.I64_trunc_sat_f64_s(l)
	goto c
t:
	d = b
	e = int64(-9223372036854775807 - 1)
	goto c
u:
	d = b
	e = 9223372036854775807
	goto c
p:
	ak = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = b
	j = ak
	goto d
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = b
	j = base.F64_convert_i64_s(aj)
	goto d
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R & -2
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(f)
	i = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 8581 {
		goto v
	}
	u = r
w:
	if u == 8582 {
		goto f
	}
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto x
	}
	y = 0
y:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint64(base.I64_extend_i32_s(t+1)) <= uint64(y) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = ab
	goto w
x:
	W = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = c - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	y = base.I64_extend_i32_s(X)
	goto y
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
	goto f
}
func Fn14314(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, h, j, q, I, J, r, k, K, e, s, L, N, O, P int32
	var t, Q, l, R, n, S, T, u, v, U, V, w, W, X, f, Y int32
	var i, Z, aa, ab, ac, o, x, ad, p, y, ae, af, ag, ah, ai, aj int32
	var ak, al, z, am, A, an, B, C, D, ao, g, ap, aq, ar, E, as int32
	var F, G, at, au, av, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	h = l0 + 70
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		goto c
	}
	if 3 <= uint32(j) {
		goto g
	}
	r = j
h:
	switch r&255 - 1 {
	case 0:
		c = 101
		goto a
	case 1:
		goto i
	default:
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	L = m.T0[s].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto d
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 80619
	*(*int32)(unsafe.Add(a, uint32(d))) = 8583516
	t = 11
	m.StepsLeft = b - 1
	Fn13921(m, t, 8838205, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = t
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
k:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+64))
	z = al + l<<1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	B = *(*int32)(unsafe.Add(a, uint32(aj+ak&(am<<(uint(A)%32)|an))))
	C = 16711935
	m.StepsLeft = b - 1
	D = Fn14331(m, l0, base.I32_rotr(B&C, A)|base.I32_rotr(B, int32(24))&C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto a
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap == 0 {
		goto m
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	av = au - 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(av)
	c = 0
	goto a
g:
	m.StepsLeft = b - 1
	q = Fn14137(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q != 0 {
		c = q
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = J
	goto h
b:
	m.StepsLeft = b
	return 0
i:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K < k {
		c = k
		goto a
	}
	goto c
n:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R != 0 {
		goto o
	}
	goto k
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if P != 0 {
		goto n
	}
	goto j
o:
	if l == 0 {
		goto e
	}
	x = l
p:
	ad = x - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(ad)
	p = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ae == p {
		c = p
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if af != 0 {
		c = p
		goto a
	}
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ai = ah & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ai)
	goto f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if n == 0 {
		goto q
	}
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(T)
	u = 1
	v = n - u
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(v)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	V = U & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(V)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h+base.I32_extend8_s(n)<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(w)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	X = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(v)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = X
	f = *(*int32)(unsafe.Add(a, uint32(W)+72))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if Y&32 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn13978(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	o = ac
s:
	if o == 0 {
		goto e
	}
	x = o
	goto p
q:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	c = 101
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+144))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = aa - 1
	o = w
	goto s
m:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	E = *(*int32)(unsafe.Add(a, uint32(aq+ar)+8))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(as)
	F = 16711935
	m.StepsLeft = b - 1
	G = Fn14331(m, l0, base.I32_rotr(E, int32(24))&F|base.I32_rotr(E&F, int32(8)))
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if G == 0 {
		goto l
	}
	c = G
	goto a
}
func Fn14394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, bu, k, aj, A, B, C, ak, al, p, am, an, ao, ap, D, aq int32
	var ar, as, at, E, bv, q, F, bw, r, au, av, s, bx, aw, by, f int32
	var l, bz, bA, i, t, bB, bC, bD, e, ax, u, G, bE, ay, az, H int32
	var bF, aA, aB, I, bG, aC, J, bH, aD, aE, K, bI, aF, aG, L, bJ int32
	var aH, N, bK, aI, aJ, aK, O, bL, aL, g, h, bM, bN, n, bO, P int32
	var v, aM, Q, aN, d, R, aO, aP, aQ, aR, aS, aT, aU, aV, aW, bP int32
	var aX, aY, w, aZ, a0, a1, a2, a3, a4, S, a5, a6, T, bQ, bR, bS int32
	var U, V, W, X, bT, a7, a8, Y, a9, ba, bb int32
	var bc, j, Z, bd, x, aa, be, ab, bf, ac, o, y, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, c, bq, ad, ae, br, af, bs, z, ag, bt int64
	var ah int64
	ai = 0
	bu = m.G0
	k = bu - 16
	m.G0 = k
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aj == ai {
		s = l0
		goto e
	}
	A = l0
	B = aj
	C = ai
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((B-48)&255) {
		q = A
		F = 0
		goto f
	}
	ak = A
	al = B
	bc = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = bc*10 + base.I64_extend_i32_u(al)&255 - 48
	p = ak + 1
	am = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32((am-48)&255) < 10 {
		ak = p
		al = am
		bc = j
		goto l
	}
	if 8 <= uint64(j) {
		goto m
	}
	if uint64(j) < 2 {
		q = p
		F = 0
		goto f
	}
	as = 40
	ab = j
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = ab << 1
	at = as - 10
	if uint64(ab) < 4 {
		as = at
		ab = bf
		goto n
	}
	E = at
	ac = bf
g:
	bv = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(ac)&7<<1)+uint32(_consts[117]))))
	q = p
	F = E + bv - 10
f:
	*(*uint16)(unsafe.Add(b, uint32(l2+C<<1))) = uint16(F)
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = q + base.B2i32(bw == 32)
	au = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if au == 0 {
		s = r
		goto e
	}
	av = C + 1
	if uint32(av) < uint32(l1) {
		A = r
		B = au
		C = av
		goto k
	}
	s = r
e:
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(l3)+55)))
	aw = bx & -69
	*(*uint16)(unsafe.Add(b, uint32(l3)+55)) = uint16(aw)
	by = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if by != 0 {
		goto o
	}
h:
	m.G0 = k + 16
	m.StepsLeft = a
	return
m:
	an = 40
	if 256 <= uint64(j) {
		goto p
	}
	D = an
	x = j
q:
	if uint64(x) < 16 {
		E = D
		ac = x
		goto g
	}
	aq = D
	aa = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int64(uint64(aa) >> 1)
	ar = aq + 10
	if 31 < uint64(aa) {
		aq = ar
		aa = be
		goto r
	}
	E = ar
	ac = be
	goto g
p:
	ao = an
	Z = j
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = int64(uint64(Z) >> 4)
	ap = ao + 40
	if 4095 < uint64(Z) {
		ao = ap
		Z = bd
		goto s
	}
	D = ap
	x = bd
	goto q
o:
	f = s
	l = aw
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bz = Fn14140(m, 9004956, f, 24995536, 91)
	b = m.M
	a = m.StepsLeft
	if bz != 0 {
		goto u
	}
	U = l | 4
v:
	*(*uint16)(unsafe.Add(b, uint32(l3)+55)) = uint16(U)
	V = U
i:
	W = f
	X = f - 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	a7 = 32
	if bT|a7 == a7 {
		goto x
	}
	ba = 1
	W = W + ba
	X = X + ba
	goto w
u:
	m.StepsLeft = a - 1
	bA = Fn14140(m, 9004981, f, 24995536, 91)
	b = m.M
	a = m.StepsLeft
	if bA == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	bS = Fn14140(m, 9004877, f, 24995536, 91)
	b = m.M
	a = m.StepsLeft
	if bS != 0 {
		V = l
		goto i
	}
	U = l | 64
	goto v
y:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 0
	i = f + 3
	o = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t == 45 {
		goto z
	}
	switch t - 43 {
	case 0:
		goto A
	default:
		P = i
		v = t
		bg = o
	case 5:
		goto B
	}
C:
	if uint32((v-58)&255) < 246 {
		goto c
	}
	if v&255 == 48 {
		goto D
	}
	d = P
	R = v
E:
	if 10 <= uint32((R-48)&255) {
		c = o
		goto a
	}
	bh = base.I64_extend_i32_u(R) & 15
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 9 < uint32((aO-48)&255) {
		c = bh
		goto a
	}
	bi = bh*10 + base.I64_extend_i32_u(aO)&15
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if 9 < uint32((aP-48)&255) {
		c = bi
		goto a
	}
	bj = bi*10 + base.I64_extend_i32_u(aP)&15
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if 9 < uint32((aQ-48)&255) {
		c = bj
		goto a
	}
	bk = bj*10 + base.I64_extend_i32_u(aQ)&15
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if 9 < uint32((aR-48)&255) {
		c = bk
		goto a
	}
	bl = bk*10 + base.I64_extend_i32_u(aR)&15
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	if 9 < uint32((aS-48)&255) {
		c = bl
		goto a
	}
	bm = bl*10 + base.I64_extend_i32_u(aS)&15
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	if 9 < uint32((aT-48)&255) {
		c = bm
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(aT)&15
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	if 9 < uint32((aU-48)&255) {
		c = bn
		goto a
	}
	bo = bn*10 + base.I64_extend_i32_u(aU)&15
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if 9 < uint32((aV-48)&255) {
		c = bo
		goto a
	}
	bp = bo*10 + base.I64_extend_i32_u(aV)&15
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if 9 < uint32((aW-48)&255) {
		c = bp
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d)+10)))
	if uint32((bP-48)&255) < 10 {
		goto c
	}
	c = bp*10 + base.I64_extend_i32_u(aW)&15
a:
	if 2147483647 < c+bg {
		goto c
	}
	if t == 45 {
		goto F
	}
	bq = c
G:
	aX = base.I32_wrap_i64(bq)
H:
	*(*int32)(unsafe.Add(b, uint32(k+12))) = aX
c:
	aY = 2
	w = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if w <= aY {
		goto I
	}
	aZ = w
J:
	ad = base.I64_extend_i32_u(aZ)
	if w <= 7 {
		goto K
	}
	a2 = 40
	if 256 <= uint32(w) {
		goto L
	}
	S = a2
	z = ad
M:
	if uint64(z) < 16 {
		T = S
		ah = z
		goto j
	}
	a5 = S
	ag = z
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int64(uint64(ag) >> 1)
	a6 = a5 + 10
	if 31 < uint64(ag) {
		a5 = a6
		ag = bt
		goto N
	}
	T = a6
	ah = bt
j:
	bQ = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(ah)&7<<1)+uint32(_consts[117]))))
	bR = T + bQ - 10
	*(*uint16)(unsafe.Add(b, uint32(l3)+48)) = uint16(bR)
	V = l
	goto i
d:
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	P = n
	v = bO
	bg = y
	goto C
z:
	n = f + 4
	y = -1
	goto d
A:
	n = f + 4
	y = o
	goto d
B:
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bB|32 != 120 {
		n = i
		y = o
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(bC)+uint32(_consts[118]))))
	if bD&8 == 0 {
		n = i
		y = o
		goto d
	}
	e = i
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = e + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e+2))))
	if u == 48 {
		e = ax
		goto O
	}
	G = 0
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[118]))))
	if bE&8 == G {
		g = G
		h = G
		goto b
	}
	ay = 1
	az = (int32(uint32(base.I32_extend8_s(u<<(uint(ay)%32)))>>7)&9 + u) & 15
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[118]))))
	if bF&8 == 0 {
		g = az
		h = ay
		goto b
	}
	aA = 4
	aB = (int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15 | az<<(uint(aA)%32)
	I = int32(*(*uint8)(unsafe.Add(b, uint32(e+aA))))
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[118]))))
	if bG&8 == 0 {
		goto P
	}
	aC = (int32(uint32(base.I32_extend8_s(I<<1))>>7)&9+I)&15 | aB<<4
	J = int32(*(*uint8)(unsafe.Add(b, uint32(e+5))))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(J)+uint32(_consts[118]))))
	if bH&8 == 0 {
		g = aC
		h = 3
		goto b
	}
	aD = 4
	aE = (int32(uint32(base.I32_extend8_s(J<<1))>>7)&9+J)&15 | aC<<(uint(aD)%32)
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e+6))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[118]))))
	if bI&8 == 0 {
		g = aE
		h = aD
		goto b
	}
	aF = 7
	aG = (int32(uint32(base.I32_extend8_s(K<<1))>>(uint(aF)%32))&9+K)&15 | aE<<4
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e+aF))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[118]))))
	if bJ&8 == 0 {
		goto Q
	}
	aH = (int32(uint32(base.I32_extend8_s(L<<1))>>7)&9+L)&15 | aG<<4
	bb = 8
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e+bb))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[118]))))
	if bK&bb == 0 {
		g = aH
		h = 6
		goto b
	}
	aI = 7
	aJ = 9
	aK = (int32(uint32(base.I32_extend8_s(N<<1))>>(uint(aI)%32))&aJ+N)&15 | aH<<4
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e+aJ))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[118]))))
	if bL&8 == 0 {
		g = aK
		h = aI
		goto b
	}
	aL = aK << 4
	if aL < 0 {
		goto c
	}
	g = aL | (int32(uint32(base.I32_extend8_s(O<<1))>>7)&9+O)&15
	h = 8
b:
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(h+ax+1))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(bM)+uint32(_consts[118]))))
	if bN&8 == 0 {
		aX = g
		goto H
	}
	goto c
P:
	g = aB
	h = 2
	goto b
Q:
	g = aG
	h = 5
	goto b
D:
	aM = P
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = aM + 1
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if aN == 48 {
		aM = Q
		goto R
	}
	d = Q
	R = aN
	goto E
F:
	bq = 0 - c
	goto G
I:
	aZ = aY
	goto J
K:
	a0 = 40
	ae = ad
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = ae << 1
	a1 = a0 - 10
	if uint64(ae) < 4 {
		a0 = a1
		ae = br
		goto S
	}
	T = a1
	ah = br
	goto j
L:
	a3 = a2
	af = ad
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int64(uint64(af) >> 4)
	a4 = a3 + 40
	if 4095 < uint64(af) {
		a3 = a4
		af = bs
		goto T
	}
	S = a4
	z = bs
	goto M
x:
	a8 = X
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = a8 + 1
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if a9 == 32 {
		a8 = Y
		goto U
	}
	if a9 != 0 {
		f = Y
		l = V
		goto t
	}
	goto h
	goto h
}
func Fn14438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, x, e, T int64
	var n, i, o, U, y, z, A, h, c, j, V, W, k, B, p, C int32
	var q, D, E, F, G, H, I, r, s, J, K, d, L, t, N, f int32
	var X, Y, Z, aa, ab, ac, ad, u, ae, v, af, ag, ah, w, O, P int32
	var Q, R, ai, aj, S, ak int32
	g = base.I64_extend_i32_u(l4) - base.I64_extend_i32_u(l2)
	if base.B2i32(l3 == 0)|base.B2i32(uint64(g) < 18446744073709551608) != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if uint32(n&15) < 3 {
		goto a
	}
	i = base.I32_wrap_i64(g)
	o = 0 - i
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(n)>>4) - 12 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto a
	default:
	}
	y = 1
	if y<<(uint(o)%32)&278 == 0 {
		goto a
	}
	h = y
	c = 1 - i
c:
	j = l1 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))))
	W = V | n&15
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(W)
	k = l4 - h
	if k != 0 {
		goto i
	}
j:
	if c&3 != 1 {
		goto k
	}
	H = c
	I = k
l:
	if uint32(c-2) < 3 {
		goto b
	}
	r = H
	s = I
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 16711935
	*(*int32)(unsafe.Add(a, uint32(r+(j-4)))) = base.I32_rotr(s, int32(24))&J | base.I32_rotr(s&J, int32(8))
	K = r - 4
	if K != 1 {
		r = K
		s = 0
		goto m
	}
b:
	m.StepsLeft = b
	return
a:
	if l2 != l4 {
		goto n
	}
o:
	S = 0
	if base.B2i32(l3 == S)|base.B2i32(l4 == S) != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, ak+l1, l3, l4)
	goto b
h:
	if g != -4 {
		goto a
	}
	h = 5
	c = 9
	goto c
g:
	if o&11 != 2 {
		goto a
	}
	A = 3
	h = A
	c = A - i
	goto c
f:
	if int32(1)<<(uint(o)%32)&138 == 0 {
		goto a
	}
	z = 2
	h = z
	c = z - i
	goto c
i:
	base.MemoryCopy(m, c+j, l3+h, k)
	goto j
k:
	B = 1
	p = c
	C = (c - B) & 3
	q = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(p+(j-B)))) = uint8(q)
	D = int32(uint32(q) >> 8)
	E = 1
	F = p - E
	G = C - E
	if G != 0 {
		p = F
		C = G
		q = D
		goto p
	}
	H = F
	I = D
	goto l
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = g + base.I64_extend_i32_u(L)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.I64_extend_i32_u(t) < l {
		goto q
	}
	w = d
	O = L
r:
	P = l1 + l2
	Q = O - P
	if Q != 0 {
		goto s
	}
t:
	R = base.I32_wrap_i64(g)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj + R
	goto o
q:
	if t != 0 {
		goto u
	}
	N = 100
v:
	x = base.I64_extend_i32_u(N)
	if uint64(x) < uint64(l) {
		goto w
	}
	e = x
x:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(Z) <= uint32(d) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(aa) <= uint32(d) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(d) < uint32(ab) {
		goto d
	}
	T = int64(*(*uint16)(unsafe.Add(a, uint32(f)+318)))
	if uint64(e) <= uint64(T) {
		v = d
		goto e
	}
d:
	m.StepsLeft = b - 1
	ac = Fn13947(m, f, d, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto A
	}
	u = ac
B:
	if u != 0 {
		v = u
		goto e
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ae)
	goto b
u:
	N = t << 1
	goto v
w:
	e = l + 100
	goto x
e:
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = ah
	O = ag
	goto r
y:
	m.StepsLeft = b - 1
	X = Fn13946(m, f, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		u = X
		goto B
	}
A:
	m.StepsLeft = b
	return
z:
	if 129 <= uint64(e) {
		goto d
	}
	v = d
	goto e
s:
	base.MemoryCopy(m, l1+w+l4, P+w, Q)
	goto t
}
func Fn14657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, h, d, i, k, l, N, O, j, u, P, Q, R, S int32
	var e, v, w, T, x, y, z, n, A, B, C, o, U, V, W, X int32
	var f, D, Y, E, F, G, Z, aa, H, p, ab, ac, ad, ae, g, af int32
	var ag, ah, ai, aj, I, ak, J, al, K, q, r, L, am int32
	_, _, _ = Q, V, ac
	s = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto f
	}
	G = s
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if Z&128 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	H = *(*int32)(unsafe.Add(a, uint32(l5+G<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab <= p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = ae + p*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 129
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if af != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+83)))
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = ai + aj*20
	*(*int32)(unsafe.Add(a, uint32(I-4))) = l1
	ak = 251
	*(*uint8)(unsafe.Add(a, uint32(I-19))) = uint8(ak)
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J <= 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l6 != 0 {
		goto j
	}
	K = 33
k:
	if aa != 0 {
		goto l
	}
	q = K
m:
	if l7 != 0 {
		goto n
	}
	r = q
o:
	if l8 != 0 {
		goto p
	}
	L = r
q:
	am = L & 255
	*(*uint16)(unsafe.Add(a, uint32(al+J*20-18))) = uint16(am)
b:
	m.StepsLeft = c
	return
f:
	if l8 != 0 {
		goto r
	}
	h = 0
s:
	d = t
	i = l5
	k = s
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if N == 0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	u = j + 2
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P <= j {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = S + j*20
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 51
a:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if w&3 == 2 {
		goto x
	}
	y = h
y:
	z = l3 + k
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	A = n + 1
	if w&8 != 0 {
		goto z
	}
	B = 52
A:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+B))))
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U <= o {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = X + o*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = 64908
C:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D <= 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(Y+D*20-18))) = uint16(y)
d:
	E = k + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		d = F
		i = i + 4
		k = E
		goto t
	}
	G = E
	goto g
r:
	h = 16
	goto s
u:
	if l6 == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if O&8 == 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = c - 1
	Q = Fn14125(m, b, 51, l, u, 0)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto a
	}
e:
	m.StepsLeft = c
	return
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T&128 != 0 {
		goto D
	}
	x = h
E:
	y = x
	goto y
D:
	x = h | l6&2 | 1
	goto E
z:
	B = 50
	goto A
B:
	m.StepsLeft = c - 1
	V = Fn14113(m, b, 140, z, n, A, C)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	goto C
h:
	m.StepsLeft = c - 1
	ac = Fn14125(m, b, 129, l2, H, l4)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	goto i
j:
	K = l6 | 1
	goto k
l:
	q = 0
	goto m
n:
	r = q | 8
	goto o
p:
	L = r | 16
	goto q
}
func Fn14706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, L, n, N, f, o, O, y, z, P, p, q, A, Q int32
	var R, S, T, U, r, V, h, W, B, X, Y, Z, i, s, aa, C int32
	var ab, j, e, ac, ad, D, g, t, ae, E, F, af, u, v, G, ag int32
	var ah, k, ai, H, aj, ak, al, l, d, am, an, ao, I, J, K int32
	w = l1 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if L&64 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if N&64 != 0 {
		goto b
	}
	f = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(o-173) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f = S
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	m.StepsLeft = b
	return K
g:
	e = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	if ad&64 == e {
		d = e
		goto a
	}
	D = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(t-173) {
		goto k
	}
	D = g + 12
	goto j
d:
	m.StepsLeft = b - 1
	r = Fn14704(m, l0, n, l5)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	W = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if W <= h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = Z + h*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i))) = 51
	s = h
m:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	C = Fn14704(m, l0, aa, l4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if s != 0 {
		I = C
		J = r
		K = s
		goto f
	}
	j = C
	goto g
b:
	m.StepsLeft = b - 1
	T = Fn14704(m, l0, x, l4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	j = T
	goto g
i:
	if o == 176 {
		goto n
	}
	y = o
o:
	z = y & 255
	switch z - 154 {
	case 0, 1, 2:
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	case 14:
		goto p
	default:
	}
	if z != 118 {
		goto d
	}
	goto b
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if P&32 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p == 0 {
		goto d
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if q < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if A == 0 {
		goto b
	}
	Q = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if Q <= q {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A+q*12)+4)))
	if R&15 != 0 {
		goto b
	}
	goto d
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	y = O
	goto o
c:
	m.StepsLeft = b
	return 0
l:
	B = 0
	m.StepsLeft = b - 1
	X = Fn14125(m, c, 51, r, B, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	s = X
	goto m
a:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = Fn14704(m, l0, am, l5)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	I = j
	J = an
	K = d
	goto f
q:
	d = k
	goto a
k:
	if t == 176 {
		goto r
	}
	E = t
s:
	F = E & 255
	switch F - 154 {
	case 0, 1, 2:
		d = e
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto e
	case 14:
		goto t
	default:
	}
	if F == 118 {
		d = e
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ai <= k {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+104))
	l = al + k*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l))) = 51
	goto q
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if af&32 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if u == 0 {
		goto e
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(g)+32)))
	if v < 0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if G == 0 {
		d = e
		goto a
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(u)+34)))
	if ag <= v {
		d = e
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G+v*12)+4)))
	if ah&15 != 0 {
		d = e
		goto a
	}
	goto e
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	E = ae
	goto s
u:
	H = 0
	m.StepsLeft = b - 1
	aj = Fn14125(m, c, 51, j, H, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	d = aj
	goto a
}
func Fn15264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, e, G, H, I, J, K, L, N, n, O, P, o, Q int32
	var R, k, S, T, p, q, r, s, t, g, h, i, u, v, w, j int32
	var x, y, U, V, W, l, X, z, Y, Z, aa, ab, ac, A, ad, ae int32
	var af, ag, ah, ai, B, aj, ak, al, am, an, C, ao, ap, D, aq, E int32
	var ar, c int32
	_, _, _ = O, S, V
	F = m.G0
	f = F - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	e = 1
	switch l1 - e {
	case 0:
		goto c
	case 1:
		goto g
	case 2:
		goto d
	case 3, 4, 5, 6, 9:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 10:
		goto k
	case 11:
		c = e
		goto b
	default:
	}
	switch l1 - 106 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 22:
		goto c
	case 27:
		goto d
	}
h:
	c = 0
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
o:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, D, 8628365)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16185(m, 32, 101, E, E)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = D
	goto b
k:
	m.StepsLeft = a - 1
	ag = Fn26232(m, d)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, B, 8628365)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	Fn16185(m, 2, ak, 9026276, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8628365)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16185(m, 32, 524290, C, C)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = B
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l2
	c = e
	goto b
i:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = af
	goto b
m:
	if l3 == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	c = e
	goto b
n:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if Q != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l2 & 1
	if l2&2 != 0 {
		goto r
	}
	q = 8837597
s:
	if l2&8 != 0 {
		g = q
		goto e
	}
	r = 6
	s = l2 & r
	if s == r {
		g = 9004827
		goto e
	}
	if s == 0 {
		goto o
	}
	if l2&4 != 0 {
		goto t
	}
	t = 8566450
u:
	g = t
e:
	h = f + 12
	i = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = h + i
	v = g + i
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w == 0 {
		goto w
	}
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(w)
	j = i + 1
	if 3 != j {
		i = j
		goto v
	}
	x = h + j
	y = g + j
x:
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(U)
	m.StepsLeft = a - 1
	V = Fn26287(m, y)
	b = m.M
	a = m.StepsLeft
	if l3 == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	W = Fn26236(m, l3, h)
	b = m.M
	a = m.StepsLeft
	l = W
z:
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = ae & -1
	c = e
	goto b
l:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	n = 0
	if base.B2i32(N == n)|base.B2i32(d == n) != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	O = Fn26229(m, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l3
	o = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l2 & o
	c = e
	goto b
d:
	m.StepsLeft = a - 1
	J = Fn26247(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
g:
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	c = int32(uint32(I)>>4) & 1
	goto b
c:
	m.StepsLeft = a - 1
	G = Fn26246(m, d, l2, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		c = G
		goto b
	}
a:
	m.StepsLeft = a
	return 0
p:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = 0
	if base.B2i32(R == k)|base.B2i32(d == k) == k {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	goto q
B:
	m.StepsLeft = a - 1
	S = Fn26229(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = p
	goto C
r:
	q = 9004840
	goto s
t:
	t = 8418512
	goto u
w:
	x = u
	y = v
	goto x
y:
	l = 0
	goto z
A:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, z, 8628365)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = l3
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = h
	Z = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	Fn16185(m, 2, Z, 9010722, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8628365)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16185(m, 32, 524290, A, A)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = z
	goto b
}
func Fn15359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, aw, ax, D, d, E, F, G, h, p, q, H, r, I, J int32
	var ay, az, K, s, aA, aB, t, i, j, k, aC, L, aD, l, N, O int32
	var P, e, n, Q, R, aE, S, u, aF, T, U, V, aG, W, v, aH int32
	var X, w, Y, x, Z, aa, ab, ac, aI, ad, y, aJ, ae, af, z, ag int32
	var ah, f, ai, o, aj, aK, ak, A, aL, al, am, an, aM, ao, B, aN int32
	var ap, aq, ar, C, as, at, au, av, aO, aP int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	aw = Fn15316(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto d
	}
	E = d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F != 0 {
		goto f
	}
	G = d
g:
	h = 0
	p = d
	q = g
	H = g
	r = g
	I = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 2
	ay = *(*int32)(unsafe.Add(a, uint32(G+q<<(uint(J)%32))))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 31
	s = ay & ((h - az) >> (uint(K) % 32))
	aA = *(*int32)(unsafe.Add(a, uint32(E+r<<(uint(J)%32))))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = aA & ((h - aB) >> (uint(K) % 32))
	*(*int32)(unsafe.Add(a, uint32(p))) = H + s - t
	if t == s {
		goto i
	}
	i = base.B2i32(uint32(s) < uint32(t))
j:
	j = 0 - i
	k = h + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = 31
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != c {
		h = k
		p = p + 4
		q = int32(uint32(k-aD)>>(uint(L)%32)) + q
		H = j
		r = int32(uint32(k-aC)>>(uint(L)%32)) + r
		I = i
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = c - 1
	if N == 0 {
		goto k
	}
	P = 0
	e = d
	n = l
	Q = P
	R = P
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	S = aE & j
	u = Q + S
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	T = u + aF
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = 4
	V = e + U
	aG = *(*int32)(unsafe.Add(a, uint32(n+U)))
	W = aG & j
	v = W + (base.B2i32(uint32(u) < uint32(S)) + base.B2i32(uint32(T) < uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	X = v + aH
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	w = base.B2i32(uint32(v) < uint32(W)) + base.B2i32(uint32(X) < uint32(v))
	Y = 8
	x = R + 2
	if c&-2 != x {
		e = e + Y
		n = n + Y
		Q = w
		R = x
		goto l
	}
	if c&1 == 0 {
		af = w
		goto m
	}
	Z = w
	aa = x
n:
	ab = aa << 2
	ac = d + ab
	aI = *(*int32)(unsafe.Add(a, uint32(l+ab)))
	ad = aI & j
	y = ad + Z
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = y + aJ
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	af = base.B2i32(uint32(y) < uint32(ad)) + base.B2i32(uint32(ae) < uint32(y))
m:
	z = af - i
	if N == 0 {
		goto o
	}
	ah = 0
	f = d
	ai = ah
	o = l
	aj = ah
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = aK & z
	A = ai + ak
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	al = A + aL
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	am = 4
	an = f + am
	aM = *(*int32)(unsafe.Add(a, uint32(o+am)))
	ao = aM & z
	B = ao + (base.B2i32(uint32(A) < uint32(ak)) + base.B2i32(uint32(al) < uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = B + aN
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	aq = base.B2i32(uint32(B) < uint32(ao)) + base.B2i32(uint32(ap) < uint32(B))
	ar = 8
	C = aj + 2
	if c&-2 != C {
		f = f + ar
		ai = aq
		o = o + ar
		aj = C
		goto p
	}
	if c&1 == 0 {
		goto a
	}
	as = aq
	at = C
q:
	au = at << 2
	av = d + au
	aO = *(*int32)(unsafe.Add(a, uint32(av)))
	aP = *(*int32)(unsafe.Add(a, uint32(l+au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aO + (aP&z + as)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	E = D
	goto e
f:
	G = F
	goto g
i:
	i = I
	goto j
k:
	O = 0
	Z = O
	aa = O
	goto n
o:
	ag = 0
	as = ag
	at = ag
	goto q
}
func Fn15544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, c, d, g, L, N, O, P, Q, R, S, k, l, n, o int32
	var p, q, r, s, t, u, v, i, w, x, y, T, U, V, W, z int32
	var e, X, Y, Z, aa, A, ab, ac, B, ad, ae, af, ag, ah, C, ai int32
	var aj, D, ak, E, al, am, an, ao, ap, F, aq, ar, as, at, au, G int32
	var av, H, aw, ax, I, ay, az, aA, aB, aC, j, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, J, aL, aM, aN, h int32
	f = 0
	K = m.G0
	c = K - 144
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	O = Fn17280(m, c, 50, N, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		h = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	R = Fn16648(m, Q, c - -64)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 2 {
		goto e
	}
	k = 1431192645
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = 16711935
	o = base.I32_rotr(l&n, int32(8)) | base.I32_rotr(l, int32(24))&n
	if o == k {
		goto f
	}
	t = o
	u = k
g:
	if uint32(t) < uint32(u) {
		goto h
	}
	v = 1
i:
	i = v
j:
	if i != 0 {
		goto k
	}
	w = 0
l:
	x = w
	y = base.B2i32(i != 0)
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	V = Fn18033(m, U, 52, -1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto d
	}
	z = 0
	m.StepsLeft = b - 1
	e = Fn18120(m, z, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
	A = 524299
o:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8712621)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn16185(m, 46, A, B, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15483(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	J = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn17011(m, aL, 9104388, J)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16237(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = J
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
e:
	x = c
	y = 1
	goto m
f:
	p = 17920
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	r = 8
	s = (q<<(uint(r)%32) | int32(uint32(q)>>(uint(r)%32))) & 65535
	if s == p {
		i = 0
		goto j
	}
	t = s
	u = p
	goto g
h:
	v = -1
	goto i
k:
	w = c
	goto l
d:
	m.StepsLeft = b - 1
	ag = Fn15536(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16237(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	D = aj
r:
	if g == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = ak
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	am = Fn16514(m, d, c+60, x, D, E, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao | 1024
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
u:
	if y == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	G = Fn15118(m, au, c+56, 58528004)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn16519(m, d, H, G)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto b
	}
	I = c - -64
	m.StepsLeft = b - 1
	ay = Fn16521(m, d, 0, I)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn17011(m, aA, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	j = Fn17007(m, aC, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aE = Fn16521(m, d, j, I)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16237(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn15082(m, aH, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = 1
	goto c
w:
	m.StepsLeft = b - 1
	Fn15483(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
n:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Z = Fn15534(m, l0, 52, Y, e, -1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		goto w
	}
	A = 524334
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	goto u
q:
	D = 0
	goto r
s:
	E = 0
	goto t
v:
	F = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	as = Fn15539(m, 58528004, F, F, aq, ar, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 < as {
		h = 1
		goto c
	}
	goto b
	goto b
}
func Fn15946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, bc, d, bd, be, c, bf, bg, bh, ag, bi, w, bj, bk, ah, bl int32
	var k, bm, ai, bn, bo, bp, bq, x, br, bs, aj, bt, bu, bv, bw, bx int32
	var ak, by, al, e, bz, bA, bB, am, bC, bD, bE, bF, bG, an, bH, bI int32
	var bJ, bK, bL, ao, bM, bN, bO, l, y, z, A, bP, ap, bQ, B, r int32
	var aq, ar, as, C, at, au, D, E, av, aw, F, G, ax, H, I, ay int32
	var J, K, az, aA, aB, aC, aD, aE, aF, aG, bR, L, aH, aI, N, aJ int32
	var O, P, aK, Q, R, aL, S, T, aM, aN, U, s, bS, bT, aO, bU int32
	var n, bV, aP, aQ, aR, V, o, aS, aT, aU, bW, aV, W, aW, X, p int32
	var aX, bX, bY, aY, aZ, a0, a1, a2, t, bZ, b0, a3, b1, q, a4, g int32
	var h, i, j, b2, b3, a5, b4, a6, Y, b5, u, Z, v, aa, a7, ab int32
	var a8, b6, b7, ac, ad, a9, ae, b8, b9, af, ca, cb, ba, bb, cc, cd int32
	f = 0
	bc = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	m.StepsLeft = a - 1
	d = Fn15285(m, bc)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn15290(m, d)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn15292(m, d)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if w == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	bm = *(*int32)(unsafe.Add(b, uint32(l3)+36))
	if bm&4096 == 0 {
		al = w
		goto f
	}
	ai = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if ai == 0 {
		x = f
		goto g
	}
	m.StepsLeft = a - 1
	bn = Fn15315(m, c, ai)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		x = f
		goto g
	}
	bp = *(*int32)(unsafe.Add(b, uint32(k)+12))
	bq = *(*int32)(unsafe.Add(b, uint32(bp)+4))
	x = base.B2i32(base.B2i32(bq == 0) == 0)
g:
	if x == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	bu = Fn15383(m, c, c, w, d)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		al = c
		goto f
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524291, ak, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	q = c
c:
	a4 = 0
	g = a4
	h = a4
	i = q
	j = f
b:
	m.StepsLeft = a - 1
	Fn15317(m, i)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15908(m, h)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
h:
	m.StepsLeft = a - 1
	Fn15289(m, d)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, g, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
e:
	q = 0
	goto c
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524291, ag, ag)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
m:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 125, ah, ah)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	q = c
	goto c
f:
	m.StepsLeft = a - 1
	e = Fn15910(m, k)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	bD = Fn15930(m, k, e, 0, l2, al, d)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	bI = Fn15925(m, k, e, c, 0, d)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	bN = Fn15919(m, k)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	l = base.I32_div_s(bN+7, int32(8))
	y = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	A = z - 1
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if bP&4 != 0 {
		goto s
	}
	if z == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(b, uint32(c)))
	L = *(*int32)(unsafe.Add(b, uint32(bR+A<<2)))
	aH = 0
	aI = 16
	N = int32(uint32(L) >> (uint(aI) % 32))
	if N != 0 {
		goto u
	}
	aJ = aH
v:
	if N != 0 {
		goto w
	}
	O = L
x:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto y
	}
	aK = 0
z:
	if P != 0 {
		goto A
	}
	Q = O
B:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto C
	}
	aL = 0
D:
	if R != 0 {
		goto E
	}
	S = Q
F:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto G
	}
	aM = 0
H:
	if T != 0 {
		goto I
	}
	aN = S
J:
	U = A<<5 | base.B2i32(L != aH) | aJ | aK | aL | aM + base.B2i32(1 < uint32(aN))
i:
	s = base.I32_div_s(U+7, int32(8))
	if uint32(l) < uint32(s) {
		goto K
	}
	m.StepsLeft = a - 1
	n = Fn17007(m, l, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if n == 0 {
		goto L
	}
	aP = l - s
	if aP != 0 {
		goto M
	}
N:
	aQ = n + l - s
	aR = 0
	m.StepsLeft = a - 1
	V = Fn15309(m, c)
	b = m.M
	a = m.StepsLeft
	o = base.I32_div_s(V+7, int32(8))
	aS = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aS == aR {
		goto O
	}
	if uint32(V+14) < 15 {
		goto P
	}
	aT = 1
	aU = 0
	bW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aV = 2
	W = aU - bW<<(uint(aV)%32)
	aW = aU
	X = o
	p = aR
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = 31
	bX = *(*int32)(unsafe.Add(b, uint32(c)))
	bY = *(*int32)(unsafe.Add(b, uint32(bX+p&-4)))
	aY = 255
	aZ = W >> (uint(aX) % 32) & int32(uint32(bY)>>(uint(p<<3)%32)) & aY
	a0 = aZ + aW
	*(*uint8)(unsafe.Add(b, uint32(X+(aQ-aT)))) = uint8(a0)
	a1 = 1
	a2 = X - a1
	if a2 != 0 {
		W = W + a1
		aW = base.B2i32(uint32(a0&aY) < uint32(aZ))
		X = a2
		p = int32(uint32(p+(aT-aS<<(uint(aV)%32)))>>(uint(aX)%32)) + p
		goto Q
	}
R:
	t = o
d:
	if t != s {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	g = 0
	h = e
	i = c
	j = 1
	goto b
n:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524304, aj, aj)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = c
	goto c
p:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524304, am, am)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = c
	goto c
q:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 155, an, an)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = 0
	h = e
	i = c
	j = f
	goto b
r:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 155, ao, ao)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = 0
	h = e
	i = c
	j = f
	goto b
s:
	ap = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < ap {
		goto T
	}
	aF = y
U:
	if z != 0 {
		goto V
	}
	aG = 0
W:
	U = aG
	goto i
T:
	bQ = *(*int32)(unsafe.Add(b, uint32(c)))
	B = bQ
	r = A
	aq = y
	ar = ap
	as = y
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto Y
	}
	C = -1
Z:
	at = 0
	au = 16
	D = *(*int32)(unsafe.Add(b, uint32(B)))
	E = int32(uint32(D) >> (uint(au) % 32))
	if E != 0 {
		goto aa
	}
	av = at
ab:
	aw = 0
	if E != 0 {
		goto ac
	}
	F = D
ad:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto ae
	}
	ax = aw
af:
	if G != 0 {
		goto ag
	}
	H = F
ah:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto ai
	}
	ay = 0
aj:
	if I != 0 {
		goto ak
	}
	J = H
al:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto am
	}
	az = 0
an:
	if K != 0 {
		goto ao
	}
	aA = J
ap:
	if r != 0 {
		goto aq
	}
	aB = av | base.B2i32(D != aw) | ax | ay | az + base.B2i32(1 < uint32(aA))
ar:
	aC = (C^-1)&32 + aq + aB
	aD = 1
	aE = ar - aD
	if aE != 0 {
		B = B + 4
		r = r - aD
		aq = aC
		ar = aE
		as = C
		goto X
	}
	aF = aC
	goto U
Y:
	C = as
	goto Z
aa:
	av = au
	goto ab
ac:
	F = E
	goto ad
ae:
	ax = 8
	goto af
ag:
	H = G
	goto ah
ai:
	ay = 4
	goto aj
ak:
	J = I
	goto al
am:
	az = 2
	goto an
ao:
	aA = K
	goto ap
aq:
	aB = at
	goto ar
V:
	aG = aF
	goto W
t:
	U = 0
	goto i
u:
	aJ = aI
	goto v
w:
	O = N
	goto x
y:
	aK = 8
	goto z
A:
	Q = P
	goto B
C:
	aL = 4
	goto D
E:
	S = R
	goto F
G:
	aM = 2
	goto H
I:
	aN = T
	goto J
K:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786691, aO, aO)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	g = 0
	h = e
	i = c
	j = f
	goto b
L:
	g = 0
	h = e
	i = c
	j = f
	goto b
M:
	base.MemoryFill(m, n, int32(0), aP)
	goto N
O:
	if uint32(V+14) < 15 {
		goto as
	}
	if o == 0 {
		goto R
	}
	base.MemoryFill(m, aQ, int32(0), o)
	t = o
	goto d
as:
	t = 0
	goto d
P:
	t = 0
	goto d
S:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403903)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524291, a3, a3)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = n
	h = e
	i = c
	j = f
	goto b
o:
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if a5 != 0 {
		goto at
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(d)+24))
	a6 = b4 - 1
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = a6
	Y = *(*int32)(unsafe.Add(b, uint32(d)+32))
	b5 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	u = *(*int32)(unsafe.Add(b, uint32(b5+a6<<2)))
	if uint32(Y) <= uint32(u) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	v = Y - u
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = Z - v
	aa = 1
	a7 = (Z - aa) & 15
	if v&aa == 0 {
		ac = v
		ad = a7
		goto k
	}
	ab = 1
	a8 = v - ab
	if Z&15 != ab {
		ac = a8
		ad = a7 - ab
		goto k
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(b, uint32(b6)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = b7
	ac = a8
	ad = 15
k:
	if Y == u+aa {
		goto j
	}
	a9 = ac
	ae = ad
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae == 0 {
		goto av
	}
	af = ae - 1
aw:
	if af != 0 {
		goto ax
	}
	ca = *(*int32)(unsafe.Add(b, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(b, uint32(ca)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cb
	ba = 15
ay:
	bb = a9 - 2
	if bb != 0 {
		a9 = bb
		ae = ba
		goto au
	}
j:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = u
	goto h
at:
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = a5 - 1
	goto h
av:
	b8 = *(*int32)(unsafe.Add(b, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(b, uint32(b8)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = b9
	af = 15
	goto aw
ax:
	ba = af - 1
	goto ay
}
func Fn16139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, u, h, c, v, i, w, j, k, l, x, y, n, z, o int32
	var p, A, B, d, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, g, X, Y, q, r, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, s, ai, aj, ak, al, f, am, an, ao, ap int32
	var aq int32
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == e {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	h = u
g:
	m.StepsLeft = b - 1
	c = Fn17008(m, 60, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	m.StepsLeft = b - 1
	i = Fn16804(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn17423(m, h, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if n == 0 {
		goto i
	}
	d = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	switch C {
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
	case 10:
		goto r
	case 11:
		goto s
	case 20:
		goto t
	}
a:
	d = d + 8
	goto j
f:
	h = 0
	goto g
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn16327(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn17133(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j - k
	if k < j {
		f = e
		goto c
	}
	l = 0
	m.StepsLeft = b - 1
	Fn17011(m, l, 9104388, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o - p
	if p < o {
		f = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17011(m, A, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto d
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(W == g)^base.B2i32(X == g) == g {
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q - r
	if q <= r {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8622626)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = b - 1
	Fn16185(m, 60, 786696, s, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	goto a
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	goto a
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	goto a
y:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn17136(m, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn16138(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
u:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Y != 0 {
		goto y
	}
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17011(m, Z, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn16327(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn17133(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	f = c
	goto c
}
func Fn16451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, v, w, j, x, k, y, z, i, e, g int32
	var h, d, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, f, l, W, X, n, Y, o, p, Z int32
	var aa, ab, ac, ad int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn17008(m, 60, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8622677)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16185(m, 6, 524294, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	m.StepsLeft = b - 1
	k = Fn16804(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o - p
	if o <= p {
		goto k
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	m.StepsLeft = b - 1
	s = Fn17136(m, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = 0
	e = i
	g = i
	h = i
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	switch A {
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
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	default:
		f = e
	}
b:
	e = f
	d = d + 8
	goto c
l:
	l = -3
	if e&l|(h&l|base.B2i32(g != 4)) == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8622677)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn16185(m, 6, 193, n, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
e:
	f = e + 1
	goto b
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if U != 0 {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if S != 0 {
		f = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto e
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Q != 0 {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	h = h + 1
	d = d + 8
	goto c
u:
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O != 0 {
		f = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	h = h + 1
	d = d + 8
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if L != 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	d = d + 8
	goto c
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if J != 0 {
		f = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	g = g + 1
	d = d + 8
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H != 0 {
		f = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	g = g + 1
	d = d + 8
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F != 0 {
		f = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	d = d + 8
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != 0 {
		f = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	g = g + 1
	d = d + 8
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B != 0 {
		f = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	g = g + 1
	d = d + 8
	goto c
w:
	m.StepsLeft = b
	return c
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn17011(m, Z, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17133(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, h, p, q, r, i, s, f, t, u, j, g, e, c int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, k, V, W, X, l, Y, Z int32
	var aa, ab int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	d = Fn17008(m, 64, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	f = Fn16804(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	j = 0
	g = j
	e = j
	c = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	switch v {
	case 0:
		goto g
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
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	default:
	}
b:
	c = c + 8
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	h = 0
	m.StepsLeft = b - 1
	Fn17011(m, h, 9104388, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8622704)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn16185(m, 6, 524294, i, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	m.StepsLeft = b - 1
	Fn17011(m, f, 9104388, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn17133(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17011(m, d, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	if base.B2i32(g == 1)&base.B2i32(e == 2) == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b
	return d
r:
	R = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = S
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Q
	c = c + 8
	goto c
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	c = c + 8
	goto c
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	c = c + 8
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	c = c + 8
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = H
	c = c + 8
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	g = g + 1
	c = c + 8
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	c = c + 8
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	e = e + 1
	c = c + 8
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	c = c + 8
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	e = e + 1
	c = c + 8
	goto c
s:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8622704)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn16185(m, 6, 193, k, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
t:
	m.StepsLeft = b - 1
	W = Fn17136(m, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn16523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, D, c, q, E, F, r, G, d, H, I, g, s, j, J, K int32
	var t, L, N, O, k, P, u, v, l, Q, R, S, T, n, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, o, af, ag, w, ah, x, ai int32
	var aj, ak, al, am, y, z, an, i, ao, ap, aq, ar, as, at, A, f int32
	var au, av, aw, ax, B, ay, az, aA, aB, aC, aD, C, aE, p, aF, aG int32
	var aH, e int32
	_, _ = Q, ab
	h = 0
	D = m.G0
	c = D - 112
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = h
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q&2048 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8637129)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 134, w, w)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 112
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8637129)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 188, r, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+84)))
	if x&1 != 0 {
		goto i
	}
	y = o
	z = x
j:
	an = z & 254
	*(*uint8)(unsafe.Add(b, uint32(d)+84)) = uint8(an)
	i = *(*int32)(unsafe.Add(b, uint32(y)+72))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+13)))
	if ao&2 != 0 {
		goto k
	}
	A = -1
	m.StepsLeft = a - 1
	f = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		e = A
		goto b
	}
	m.StepsLeft = a - 1
	av = Fn16255(m, f, l0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto l
	}
	if i != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	aC = Fn16250(m, f, c+32, c+108)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = aC
n:
	m.StepsLeft = a - 1
	Fn16241(m, f)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = C
o:
	if i|base.B2i32(p == 0) != 0 {
		e = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	aG = Fn16739(m, d, l1, l2, c+32, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	goto b
f:
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	if H != 256 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if I == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if s != 0 {
		goto p
	}
	j = 9104388
q:
	J = *(*int32)(unsafe.Add(b, uint32(g)+96))
	if J == 0 {
		goto r
	}
	if q&512 == 0 {
		goto s
	}
	v = d
	l = h
t:
	m.StepsLeft = a - 1
	Q = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(v)+24))
	T = *(*int32)(unsafe.Add(b, uint32(g)+96))
	m.StepsLeft = a - 1
	n = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, S, l1, l2)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn16189(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8637129)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = Z
	m.StepsLeft = a - 1
	Fn16185(m, 6, 234, 8523028, c+16)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	ab = Fn16190(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn16715(m, l)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = n
	goto b
c:
	o = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if o != 0 {
		goto h
	}
	goto g
p:
	j = s
	goto q
r:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, t, 8637129)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = N
	m.StepsLeft = a - 1
	Fn16185(m, 6, 237, 8523028, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = t
	goto b
s:
	m.StepsLeft = a - 1
	k = Fn16720(m, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto v
	}
	u = d
w:
	v = u
	l = k
	goto t
v:
	u = k
	goto w
u:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = ad | 2048
	e = n
	goto b
i:
	ai = *(*int32)(unsafe.Add(b, uint32(o)+128))
	m.StepsLeft = a - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, l0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		e = h
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(d)+64))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(d)+84)))
	y = al
	z = am
	goto j
k:
	if i != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	as = Fn16250(m, l0, c+32, c+108)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto o
x:
	m.StepsLeft = a - 1
	ap = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = ar | 2048
	e = ap
	goto b
l:
	m.StepsLeft = a - 1
	Fn16241(m, f)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = A
	goto b
m:
	B = *(*int32)(unsafe.Add(b, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(b, uint32(B)+64))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+72))
	m.StepsLeft = a - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, l1, l2, f)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = aA
	goto n
}
func Fn16626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, s, Y, B, C, f, l, c, d, t, Z, aa, ab, ac, ad int32
	var D, ae, af, E, ag, F, ah, u, ai, G, H, v, n, w, o, h int32
	var i, I, J, K, L, N, O, aj, ak, P, k, Q, al, am, an, ao int32
	var R, ap, aq, ar, as, at, au, p, x, y, z, av, S, T, aw, ax int32
	var ay, U, V, az, A, q, j, r, W, aA, aB, aC, g int32
	X = m.G0
	e = X - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y == 0 {
		goto l
	}
	if s == 0 {
		goto e
	}
	B = 0
	if l1 != 0 {
		goto m
	}
	C = B
n:
	if C == 0 {
		k = base.B2i32(l0|l1 == B)
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if c == d {
		o = c
		h = l
		i = f
		goto d
	}
	t = 0
	if base.B2i32(c == t)|base.B2i32(d == t) == t {
		goto o
	}
	if d == 0 {
		goto f
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if af == 0 {
		goto f
	}
	if l == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn16466(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	F = 0
	J = d
	K = base.B2i32(f == F)
	L = E
	N = f
	O = F
r:
	if O|K != 0 {
		P = 0
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn16487(m, J, L, N, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = aj
c:
	g = k
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ap != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	ar = Fn17273(m, R)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn16481(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto g
	}
	g = -1
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn17273(m, Q)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn16481(m, s, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto e
	}
	g = -1
	goto b
l:
	if s != 0 {
		goto s
	}
	g = -2
	goto b
m:
	C = l0
	goto n
j:
	k = P
	goto c
t:
	P = 1
	goto j
d:
	if h|i == 0 {
		goto t
	}
	I = 0
	J = o
	K = base.B2i32(i == I)
	L = h
	N = i
	O = base.B2i32(h == I)
	goto r
f:
	if c == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ah == 0 {
		v = d
		n = c
		w = f
		goto k
	}
	if f == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	u = Fn16466(m, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if u != 0 {
		goto w
	}
	G = d
x:
	if u != 0 {
		goto y
	}
	H = f
z:
	v = G
	n = c
	w = H
k:
	if v == n {
		o = n
		h = l
		i = w
		goto d
	}
	k = -2
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aa = Fn16481(m, c, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8653182)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn16185(m, 6, 101, D, D)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		k = -1
		goto c
	}
a:
	m.StepsLeft = b
	return 0
q:
	o = d
	h = 0
	i = f
	goto d
u:
	v = d
	n = 0
	w = f
	goto k
v:
	o = c
	h = l
	i = 0
	goto d
w:
	G = c
	goto x
y:
	H = u
	goto z
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if av == 0 {
		goto h
	}
	S = 0
	m.StepsLeft = b - 1
	T = Fn16627(m, l0, S, e+8, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = T
	j = ax
	r = y
i:
	W = -2
	if j == 0 {
		g = W
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != aA {
		g = W
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn16487(m, j, q, r, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = aB
	goto b
h:
	if p == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if ay == 0 {
		goto B
	}
	U = 0
	m.StepsLeft = b - 1
	V = Fn16627(m, l1, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	q = z
	j = A
	r = V
	goto i
A:
	g = -2
	goto b
B:
	q = z
	j = p
	r = y
	goto i
C:
	q = z
	j = A
	r = y
	goto i
}
func Fn16764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, l, at, d, au, i, av, Q, aw, g, ax, e, ay, y, n, az int32
	var aA, z, aB, R, h, aC, aD, S, o, A, T, U, V, aE, B, p int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, f, C, j, aN, W, aO, X, aP int32
	var Y, aQ, k, Z, aR, q, D, aS, aa, E, ab, r, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, ac, ad, F, s, a5, t, ae, u int32
	var af, ag, a6, ah, a7, ai, aj, v, G, ak, a8, a9, c, al, ba, am int32
	var H, bb, w, I, x, J, an, K, ao, bc, bd, L, N, ap, O, be int32
	var bf, P, bg, bh, aq, ar int32
	as = m.G0
	l = as + -64
	m.G0 = l
	m.StepsLeft = a - 1
	Fn15290(m, l0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn15292(m, l0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn15292(m, l0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn15292(m, l0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn15292(m, l0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn15292(m, l0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	y = -1
	n = l8 - 1
	m.StepsLeft = a - 1
	az = Fn15389(m, g, 58525484, n)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = y
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn16404(m, l1)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if z <= 0 {
		c = y
		goto b
	}
	if 0 <= l2 {
		goto j
	}
k:
	a9 = *(*int32)(unsafe.Add(b, uint32(l11)))
	*(*int32)(unsafe.Add(b, uint32(l11))) = a9 | 1
	c = 0
b:
	if l0 != 0 {
		goto l
	}
e:
	m.G0 = l - -64
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
i:
	c = -1
	goto b
j:
	R = y
	h = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	aC = Fn15668(m, l9, 0, h)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = R
		goto b
	}
n:
	S = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = S
	if 0 <= l3 {
		goto o
	}
p:
	f = -1
	C = 0
	if n < C {
		r = C
		goto c
	}
	j = int32(uint32(n) >> 5)
	aN = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aN <= j {
		r = C
		goto c
	}
	W = n & 31
	if W == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = j + 1
	aO = *(*int32)(unsafe.Add(b, uint32(d)))
	X = aO + j<<2
	aP = *(*int32)(unsafe.Add(b, uint32(X)))
	Y = -1
	*(*int32)(unsafe.Add(b, uint32(X))) = aP & int32(int64(Y<<(uint(W)%32))^int64(Y))
	aQ = *(*int32)(unsafe.Add(b, uint32(d)+4))
	k = aQ
r:
	Z = 1
	if 0 < k {
		goto s
	}
	ab = k
t:
	if ab != 0 {
		r = Z
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	r = Z
c:
	if r == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aT = Fn15315(m, i, d)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aV = Fn15351(m, i, i, g)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aX = Fn15387(m, e, l6)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	aZ = Fn15302(m, 0, Q, i, e, l0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	a1 = Fn15354(m, e, Q, 58525484)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	a3 = Fn15354(m, l7, i, e)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		c = f
		goto b
	}
	if g != 0 {
		goto u
	}
	ac = 0
v:
	if ac == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(b, uint32(l7)+12))
	if F != 0 {
		goto x
	}
	s = 1
y:
	a5 = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if F != a5 {
		v = s
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l7)+4))
	ae = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if ae < t {
		v = s
		goto d
	}
	if ae <= t {
		goto z
	}
A:
	if F != 0 {
		goto B
	}
	aj = -1
C:
	v = aj
d:
	G = v
f:
	if 0 <= G {
		goto D
	}
E:
	if l2 != h {
		R = f
		h = h + 1
		goto m
	}
	goto k
o:
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = l5
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < A {
		goto H
	}
I:
	p = -1
	m.StepsLeft = a - 1
	aF = Fn16256(m, l4, l5, l, 0, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = p
		goto b
	}
	m.StepsLeft = a - 1
	aH = Fn15320(m, l, z, e)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = p
		goto b
	}
	m.StepsLeft = a - 1
	aJ = Fn15389(m, e, e, o*(z<<3))
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		c = p
		goto b
	}
	m.StepsLeft = a - 1
	aL = Fn15351(m, d, d, e)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		c = p
		goto b
	}
	if l3 != o {
		o = o + 1
		goto F
	}
	goto p
H:
	T = 1
	U = A - T
	V = U + l4
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	B = aE + T
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(B)
	if B&255 != B {
		A = U
		goto G
	}
	goto I
q:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = j
	k = j
	goto r
s:
	aR = *(*int32)(unsafe.Add(b, uint32(d)))
	q = k
	D = aR + k<<2 - 4
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(D)))
	if aS != 0 {
		E = q
		goto K
	}
	aa = 1
	if aa < q {
		q = q - aa
		D = D - 4
		goto J
	}
	E = 0
K:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = E
	ab = E
	goto t
u:
	ac = l7
	goto v
w:
	if l7 != 0 {
		goto L
	}
	ad = base.B2i32(g != 0)
M:
	G = ad
	goto f
L:
	ad = -1
	goto M
x:
	s = -1
	goto y
z:
	u = t<<2 - 4
	af = t + 1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = af - 1
	if ag <= 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l7)))
	ah = *(*int32)(unsafe.Add(b, uint32(a6+u)))
	a7 = *(*int32)(unsafe.Add(b, uint32(g)))
	ai = *(*int32)(unsafe.Add(b, uint32(a7+u)))
	if uint32(ai) < uint32(ah) {
		v = s
		goto d
	}
	if uint32(ai) <= uint32(ah) {
		u = u - 4
		af = ag
		goto N
	}
	goto A
O:
	G = 0
	goto f
B:
	aj = 1
	goto C
D:
	m.StepsLeft = a - 1
	ak = Fn15673(m, l7, l0, l9)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < ak {
		goto P
	}
	if ak != 0 {
		c = f
		goto b
	}
	goto E
P:
	*(*int32)(unsafe.Add(b, uint32(l10))) = h
	c = 1
	goto b
l:
	al = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if al != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	am = ba - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = am
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(b, uint32(bb+am<<2)))
	if uint32(H) <= uint32(w) {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	x = H - w
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = I - x
	J = 1
	an = (I - J) & 15
	if x&J == 0 {
		L = x
		N = an
		goto h
	}
	K = 1
	ao = x - K
	if I&15 != K {
		L = ao
		N = an - K
		goto h
	}
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(b, uint32(bc)+320))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bd
	L = ao
	N = 15
h:
	if H == w+J {
		goto g
	}
	ap = L
	O = N
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto S
	}
	P = O - 1
T:
	if P != 0 {
		goto U
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(b, uint32(bg)+320))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bh
	aq = 15
V:
	ar = ap - 2
	if ar != 0 {
		ap = ar
		O = aq
		goto R
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = w
	goto e
Q:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = al - 1
	goto e
S:
	be = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(b, uint32(be)+320))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bf
	P = 15
	goto T
U:
	aq = P - 1
	goto V
}
func Fn17650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aO, c, aP, d, aQ, f, aR, g, aS, e, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, h, bb, bc int32
	var ab, bd, be, bf, k, bg, bh, bi, bj, bk, l, i, r, s, bl, ac int32
	var bm, t, n, ad, ae, af, u, ag, ah, v, w, ai, aj, x, y, ak int32
	var z, A, al, B, C, am, an, ao, ap, aq, ar, as, at, bn, D, au int32
	var av, E, aw, F, G, ax, H, I, ay, J, K, az, aA, L, aB, N int32
	var bo, aC, bp, bq, br, bs, aD, O, bt, P, bu, bv, bw, bx, by, aE int32
	var Q, bz, R, bA, bB, bC, bD, bE, bF, bG, o, bH, bI, bJ, bK, bL int32
	var bM, bN, aF, bO, S, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, aG, b1, b2, b3, b4, b5, aH, b6, aI, T, b7, p, U, q, V int32
	var aJ, W, aK, b8, b9, X, Y, aL, Z, ca, cb, aa, cc, cd, aM, aN int32
	j = 0
	m.StepsLeft = b - 1
	Fn15290(m, l3)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn15292(m, l3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15292(m, l3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn15292(m, l3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn15292(m, l3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn15292(m, l3)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU | 4
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV | 4
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW | 4
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX | 4
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY | 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	a1 = Fn15354(m, c, a0, 58525484)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a3 = Fn15354(m, d, aZ, 58525484)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a5 = Fn15383(m, g, c, d, l3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a7 = Fn15367(m, e, c, d, l3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	a9 = Fn15302(m, f, 0, g, e, l3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = base.B2i32(a9 != 0)
c:
	if h == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aD == 0 {
		goto k
	}
	P = aD
l:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bu | 4
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bx = Fn15302(m, 0, bv, bw, c, l3)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aE == 0 {
		goto m
	}
	R = aE
n:
	bA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bA | 4
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bD = Fn15302(m, 0, bB, bC, d, l3)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn15312(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn17706(m, 9)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	if o == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bI | 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	bM = Fn15366(m, bJ, bK, bL, l3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		S = -1
		goto d
	}
	aF = 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bO + aF
	aG = aF
o:
	m.StepsLeft = b - 1
	Fn15317(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15317(m, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15317(m, f)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15317(m, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15317(m, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if l3 != 0 {
		goto p
	}
e:
	m.StepsLeft = b
	return aG
a:
	m.StepsLeft = b
	return 0
d:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn15312(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn15312(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn15312(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn15312(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn15312(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn15312(m, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aG = S
	goto o
b:
	S = -1
	goto d
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn15312(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn15314(m, l2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	if ab == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn15310(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn17706(m, 9)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if k == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bh | 4
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bj = Fn15366(m, bi, l2, f, l3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto b
	}
	l = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = r - 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bl&4 != 0 {
		goto q
	}
	if r == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(bn+s<<2)))
	au = 0
	av = 16
	E = int32(uint32(D) >> (uint(av) % 32))
	if E != 0 {
		goto s
	}
	aw = au
t:
	if E != 0 {
		goto u
	}
	F = D
v:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto w
	}
	ax = 0
x:
	if G != 0 {
		goto y
	}
	H = F
z:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto A
	}
	ay = 0
B:
	if I != 0 {
		goto C
	}
	J = H
D:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto E
	}
	az = 0
F:
	if K != 0 {
		goto G
	}
	aA = J
H:
	L = s<<5 | base.B2i32(D != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
f:
	if L <= l1>>1 {
		S = l
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aB == 0 {
		goto I
	}
	aC = aB
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	br = Fn15383(m, aC, bp, bq, l3)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	goto j
q:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < ac {
		goto K
	}
	as = l
L:
	if r != 0 {
		goto M
	}
	at = 0
N:
	L = at
	goto f
K:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	t = bm
	n = s
	ad = l
	ae = ac
	af = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto P
	}
	u = -1
Q:
	ag = 0
	ah = 16
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	w = int32(uint32(v) >> (uint(ah) % 32))
	if w != 0 {
		goto R
	}
	ai = ag
S:
	aj = 0
	if w != 0 {
		goto T
	}
	x = v
U:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto V
	}
	ak = aj
W:
	if y != 0 {
		goto X
	}
	z = x
Y:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto Z
	}
	al = 0
aa:
	if A != 0 {
		goto ab
	}
	B = z
ac:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto ad
	}
	am = 0
ae:
	if C != 0 {
		goto af
	}
	an = B
ag:
	if n != 0 {
		goto ah
	}
	ao = ai | base.B2i32(v != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ai:
	ap = (u^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		t = t + 4
		n = n - aq
		ad = ap
		ae = ar
		af = u
		goto O
	}
	as = ap
	goto L
P:
	u = af
	goto Q
R:
	ai = ah
	goto S
T:
	x = w
	goto U
V:
	ak = 8
	goto W
X:
	z = y
	goto Y
Z:
	al = 4
	goto aa
ab:
	B = A
	goto ac
ad:
	am = 2
	goto ae
af:
	an = C
	goto ag
ah:
	ao = ag
	goto ai
M:
	at = as
	goto N
r:
	L = 0
	goto f
s:
	aw = av
	goto t
u:
	F = E
	goto v
w:
	ax = 8
	goto x
y:
	H = G
	goto z
A:
	ay = 4
	goto B
C:
	J = I
	goto D
E:
	az = 2
	goto F
G:
	aA = K
	goto H
I:
	m.StepsLeft = b - 1
	N = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	if N == 0 {
		goto b
	}
	aC = N
	goto J
k:
	m.StepsLeft = b - 1
	O = Fn17706(m, 9)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
	if O == 0 {
		goto b
	}
	P = O
	goto l
m:
	m.StepsLeft = b - 1
	Q = Fn17706(m, 9)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q
	if Q == 0 {
		goto b
	}
	R = Q
	goto n
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if aH != 0 {
		goto aj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aI = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aI
	T = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b7+aI<<2)))
	if uint32(T) <= uint32(p) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = T - p
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = U - q
	V = 1
	aJ = (U - V) & 15
	if q&V == 0 {
		X = q
		Y = aJ
		goto h
	}
	W = 1
	aK = q - W
	if U&15 != W {
		X = aK
		Y = aJ - W
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b9
	X = aK
	Y = 15
h:
	if T == p+V {
		goto g
	}
	aL = X
	Z = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto al
	}
	aa = Z - 1
am:
	if aa != 0 {
		goto an
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cd
	aM = 15
ao:
	aN = aL - 2
	if aN != 0 {
		aL = aN
		Z = aM
		goto ak
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = p
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = aH - 1
	goto e
al:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cb
	aa = 15
	goto am
an:
	aM = aa - 1
	goto ao
}
func Fn17734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, e, v, P, h, Q, w, l, R, x, n, o, S, T, U int32
	var p, i, V, y, W, q, r, X, Y, Z, c, aa, f, ab, g, s int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, z, al, am, A, an, ao, ap int32
	var aq, B, ar, as, C, at, D, E, F, G, t, j, H, au, I, av int32
	var aw, J, K, ax, L, N, ay, az, d, k int32
	var aA, aB int64
	u = 0
	O = m.G0
	e = O - 1040
	m.G0 = e
	v = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P != v {
		k = v
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Q + 36
	l = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if l == 0 {
		i = u
		goto d
	}
	if l == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	x = R
g:
	if x <= h {
		i = u
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = 0
	if base.B2i32(n == o)|base.B2i32(h < o) != 0 {
		p = o
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S <= h {
		p = 0
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	p = U
e:
	i = p
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 1
	if uint32(V-y) <= uint32(y) {
		goto h
	}
	q = -1
i:
	if 1024 <= q {
		goto j
	}
	r = q
k:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, r, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r < c {
		k = -1
		goto c
	}
	if c < 0 {
		goto l
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	ab = m.G0
	g = ab - 32
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s & -2
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ac - 1 {
	case 0, 1:
		goto m
	case 2:
		goto n
	default:
		d = f
	}
b:
	m.G0 = g + 32
	k = int32(uint32(d^-1) >> 31)
c:
	m.G0 = e + 1040
	m.StepsLeft = b
	return k
f:
	x = -1
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = W
	goto i
j:
	r = 1024
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	k = c
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 0 {
		goto o
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == D {
		d = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = E
	t = e + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = base.I32_extend8_s(G)
	m.StepsLeft = b - 1
	H = Fn26279(m, F, j)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au == j&255 {
		goto q
	}
	I = 0
r:
	if I != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	K = Fn26279(m, J, j)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ax == j&255 {
		goto t
	}
	L = 0
u:
	if L == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	d = f
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c < ad {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ah < c {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z == 0 {
		goto y
	}
	if c != 0 {
		goto z
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c <= ao {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	d = f
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s | 1
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414017)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(g))) = aA
	m.StepsLeft = b - 1
	Fn16185(m, 40, 101, 8489184, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = -1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s | 1
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414017)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aB
	m.StepsLeft = b - 1
	Fn16185(m, 40, 100, 8489184, g+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
y:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414017)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = b - 1
	Fn16185(m, 40, 105, A, A)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = -1
	goto b
z:
	base.MemoryCopy(m, z, e, c)
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+c))) = uint8(aq)
	goto C
o:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414017)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn16185(m, 40, 105, C, C)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = -1
	goto b
q:
	I = H
	goto r
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	d = f
	goto b
t:
	L = K
	goto u
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N == 0 {
		d = f
		goto b
	}
	G = N
	t = t + 1
	goto p
}
func Fn18109(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, c, ak, u, H, I, J, al, am, an, j, v, ao, ap, aq int32
	var w, ar, as, at, K, L, au, N, x, av, aw, ax, f, k, O, ay int32
	var y, l, az, P, Q, g, n, h, z, A, aA, aB, aC, d, aD, aE int32
	var o, R, aF, aG, S, T, aH, aI, p, i, B, aJ, aK, C, D, E int32
	var U, V, W, F, X, G, Y, q, r, Z, aa, ab, aL, ac, ad, ae int32
	var aM, af, ag, aN, aO, aP, aQ, aR, aS, aT, ah, aU, aV, aW, aX, aY int32
	var aZ, e, a0, ai, s int32
	t = 0
	aj = m.G0
	c = aj - 96
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if u <= t {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H != 0 {
		goto k
	}
l:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if base.B2i32(v == j)|0 != 0 {
		w = j
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao <= j {
		w = 0
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+0)))
	w = aq
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		s = t
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 95
	K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if K == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	N = au
n:
	if N <= 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	av = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn18216(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = k
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if O == k {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	y = ay
p:
	m.StepsLeft = b - 1
	l = Fn18198(m, ax, c+92)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 < l {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ai = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
	s = ai
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return s
k:
	I = 5
	if uint32(I) <= uint32(u) {
		goto t
	}
	J = u
u:
	al = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[121])))
	m.StepsLeft = b - 1
	am = Fn16621(m, H)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if al <= am {
		goto e
	}
	goto l
t:
	J = I
	goto u
a:
	m.StepsLeft = b
	return 0
b:
	if 0 < e {
		s = e
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if a0 != 0 {
		s = e
		goto d
	}
	ai = e
	goto s
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, base.B2i32(aW == 0), l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = base.B2i32(aY != 0)
	goto b
m:
	N = -1
	goto n
o:
	y = -1
	goto p
w:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, ac, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = base.B2i32(aS != 0)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	P = 65
	Q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < y {
		goto x
	}
	ac = k
	ad = P
	ae = Q
y:
	m.StepsLeft = b - 1
	Fn17011(m, ae, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ad
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == af {
		goto w
	}
	m.StepsLeft = b - 1
	aN = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = aN
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn17011(m, aP, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
x:
	g = k
	n = Q
	h = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = 0
	if base.B2i32(z == A)|base.B2i32(h < A) != 0 {
		d = A
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA <= h {
		d = 0
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+h<<2)))
	d = aC
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aD != 3 {
		q = g
		r = n
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aE != 1 {
		q = g
		r = n
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if g == o {
		p = g
		i = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	S = *(*int32)(unsafe.Add(a, uint32(aG+o<<2)))
	if S == 0 {
		goto B
	}
	T = c + 16
	m.StepsLeft = b - 1
	aH = Fn16256(m, R, l, T, c+12, S)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto z
	}
	p = o
	i = T
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != aJ {
		q = p
		r = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = 0
	if B == C {
		G = C
		goto j
	}
	D = i
	E = aK
	U = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if V == W {
		goto D
	}
	G = V - W
j:
	if G != 0 {
		q = p
		r = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	aa = Y
	ab = 1
E:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ac = ab
	ad = aa
	ae = aL
	goto y
F:
	aa = P
	ab = 0
	goto E
c:
	Z = h + 1
	if y != Z {
		g = q
		n = r
		h = Z
		goto A
	}
	goto F
B:
	p = o
	i = R
	goto i
D:
	F = 1
	X = U - F
	if X != 0 {
		D = D + F
		E = E + F
		U = X
		goto C
	}
	G = C
	goto j
v:
	m.StepsLeft = b - 1
	aU = m.T0[ah].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = aU
	goto b
}
func Fn18111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, d, c, K, az, L, aA, N, aB, ah, aC, O, s, h, P int32
	var k, i, t, Q, l, u, R, S, aD, aE, aF, e, T, aG, aH, aI int32
	var aJ, v, n, o, U, aK, aL, aM, aN, aO, aP, V, ai, aj, W, aQ int32
	var aR, ak, aS, al, am, aT, aU, X, aV, aW, aX, Y, aY, Z, an, w int32
	var j, aa, p, aZ, ao, ap, a0, a1, x, y, g, z, A, q, ab, a2 int32
	var a3, ac, ad, ae, aq, ar, as, af, at, ag, au, a4, av, a5, a6, B int32
	var C, r, D, E, F, G, aw, H, I, J, a7, ax int32
	f = 0
	ay = m.G0
	d = ay - 96
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l2 != 0 {
		goto j
	}
	K = 10
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l2 < az {
		goto l
	}
	L = K & 3
m:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aA < 0 {
		goto n
	}
	N = L & 12
o:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N&aB == 0 {
		H = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = aC
q:
	if O <= 0 {
		H = f
		goto b
	}
	s = 256
	h = s
	P = s
	k = f
	i = f
	t = s
	Q = s
	l = f
	u = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 0
	if base.B2i32(R == S)|base.B2i32(k < S) != 0 {
		e = S
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD <= k {
		e = 0
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+k<<2)))
	e = aF
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(uint32(N)>>(uint(T)%32))&1 == 0 {
		B = h
		C = P
		r = i
		D = t
		E = Q
		F = l
		G = u
		goto c
	}
	if T != t {
		goto s
	}
	v = P
	n = t
	o = Q
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if U != h {
		goto u
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if X == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+X))))
	if uint32(aX) < uint32(o) {
		B = h
		C = v
		r = i
		D = n
		E = o
		F = l
		G = u
		goto c
	}
	Y = X
w:
	if v == Y {
		x = h
		y = v
		g = i
		z = o
		A = l
		q = u
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = h
	an = aY
	w = Y
	j = i
	aa = o
	p = l
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(aZ+w<<2)))
	if ao == 0 {
		goto y
	}
	ap = d + 16
	m.StepsLeft = b - 1
	a0 = Fn16256(m, j, p, ap, d+12, ao)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto z
	}
	x = Z
	y = w
	g = j
	z = aa
	A = p
	q = ap
f:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != a2 {
		B = x
		C = y
		r = g
		D = n
		E = z
		F = A
		G = q
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = 0
	if ab == ac {
		ag = ac
		goto g
	}
	ad = q
	ae = a3
	aq = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ar == as {
		goto B
	}
	ag = ar - as
g:
	if ag != 0 {
		B = x
		C = y
		r = g
		D = n
		E = z
		F = A
		G = q
		goto c
	}
	au = int32(base.Ui32(int32(12))>>(uint(n)%32)) & 1
	if au == 0 {
		goto C
	}
D:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = av + 1
	if base.B2i32(0 < av) == 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn18216(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	I = au
	J = g
d:
	m.StepsLeft = b - 1
	Fn17011(m, J, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ax = I
F:
	m.G0 = d + 96
	m.StepsLeft = b
	return ax
b:
	I = 0
	J = H
	goto d
j:
	K = 5
	goto k
l:
	L = K
	goto m
n:
	N = L
	goto o
p:
	O = -1
	goto q
z:
	I = -1
	J = j
	goto d
c:
	aw = k + 1
	if O != aw {
		h = B
		P = C
		k = aw
		i = r
		t = D
		Q = E
		l = F
		u = G
		goto r
	}
	H = r
	goto b
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+aI))))
	v = 256
	n = T
	o = aJ
	goto t
u:
	m.StepsLeft = b - 1
	Fn17011(m, i, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	switch U {
	case 0:
		goto G
	case 1:
		goto H
	default:
		W = 133
	}
h:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8813584)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn16185(m, 11, W, ak, ak)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		ax = -1
		goto F
	}
a:
	m.StepsLeft = b
	return 0
I:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al+aT))))
	Z = U
	an = am
	w = al
	j = aj
	aa = aU
	p = V
	goto x
i:
	ai = 524301
	if V < 0 {
		W = ai
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if aj != 0 {
		goto I
	}
	W = ai
	goto h
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	aO = Fn18191(m, aN, d+92)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = aO
	goto i
G:
	m.StepsLeft = b - 1
	aL = Fn18215(m, l1, d+92)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = aL
	goto i
v:
	Y = 0
	goto w
y:
	x = Z
	y = w
	g = j
	z = aa
	A = p
	q = j
	goto f
B:
	af = 1
	at = aq - af
	if at != 0 {
		ad = ad + af
		ae = ae + af
		aq = at
		goto A
	}
	ag = ac
	goto g
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 <= a4 {
		H = g
		goto b
	}
	goto D
E:
	I = -1
	J = g
	goto d
}
func Fn18419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, R, c, S, j, T, s, U, V, t, u, W, X, v, w, Y int32
	var Z, aa, ab, ac, ad, p, ae, x int32
	var af, ag, ah, ai, y, d, e, z, f, k, g, l, h, n, A, B int64
	var C, D, E, i, F, G, q, H, I, J, K, L, N, O, P, r int64
	var Q, aj, ak int64
	o = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	j = Fn16526(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	x = o
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
a:
	m.StepsLeft = b
	return 0
d:
	if 16 <= uint32(l3) {
		goto f
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	if l3 != 0 {
		goto g
	}
h:
	v = 16
	w = c + v
	Y = 128
	*(*uint8)(unsafe.Add(a, uint32(w+l3))) = uint8(Y)
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = 56
	z = d << (uint(e) % 64)
	f = 65280
	k = 40
	g = 16711680
	l = 24
	h = 4278190080
	n = 8
	A = d&g<<(uint(l)%64) | d&h<<(uint(n)%64)
	B = z | d&f<<(uint(k)%64) | A
	C = B | (int64(uint64(d)>>(uint(n)%64))&h | int64(uint64(d)>>(uint(l)%64))&g | (int64(uint64(d)>>(uint(k)%64))&f | int64(uint64(d)>>(uint(e)%64))))
	D = 1
	E = C << (uint(D) % 64)
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = i << (uint(e) % 64)
	G = 63
	q = E | int64(uint64(F)>>(uint(G)%64))
	H = 7
	I = 23
	J = 39
	K = q<<(uint(e)%64) | q&f<<(uint(k)%64) | (q&g<<(uint(l)%64) | q&h<<(uint(n)%64)) | (int64(uint64(C)>>(uint(H)%64))&h | int64(uint64(A)>>(uint(I)%64))&g | (int64(uint64(B)>>(uint(J)%64))&f | int64(uint64(E)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	L = i&g<<(uint(l)%64) | i&h<<(uint(n)%64)
	N = L | (F | i&f<<(uint(k)%64))
	O = N | (int64(uint64(i)>>(uint(n)%64))&h | int64(uint64(i)>>(uint(l)%64))&g | (int64(uint64(i)>>(uint(k)%64))&f | int64(uint64(i)>>(uint(e)%64))))
	P = O << (uint(D) % 64)
	r = P ^ z>>(uint(G)%64)&135
	Q = r<<(uint(e)%64) | r&f<<(uint(k)%64) | (r&g<<(uint(l)%64) | r&h<<(uint(n)%64)) | (int64(uint64(O)>>(uint(H)%64))&h | int64(uint64(L)>>(uint(I)%64))&g | (int64(uint64(N)>>(uint(J)%64))&f | int64(uint64(P)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj ^ K
	ak = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak ^ Q
	m.StepsLeft = b - 1
	Z = Fn16529(m, j, w, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	p = o
b:
	m.StepsLeft = b - 1
	Fn16456(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = p
	goto e
c:
	m.StepsLeft = b - 1
	ab = Fn16530(m, j, l1, c+12, 16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(ab != 0) & base.B2i32(ad == 16)
	goto b
f:
	s = l3 - 16
	m.StepsLeft = b - 1
	U = Fn16529(m, j, l2, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		p = o
		goto b
	}
	t = l2 + s
	af = *(*int64)(unsafe.Add(a, uint32(t)))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af ^ ag
	ah = *(*int64)(unsafe.Add(a, uint32(t)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah ^ ai
	u = 16
	m.StepsLeft = b - 1
	W = Fn16529(m, j, c+u, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		p = o
		goto b
	}
	goto c
g:
	base.MemoryCopy(m, c+16, l2, l3)
	goto h
}
func Fn19586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, E, d, F, G, k, H, I, q, J, K, L, N, O, r, P int32
	var l, Q, R, s, S, n, T, U, t, V, u, W, X, v, Y, w int32
	var Z, aa, x, ab, ac, y, z, e, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, A, ao, ap, i, j, h, aq, ar, as, at, au, av, aw int32
	var ax, B, ay, az, C, o, p, D, f, aA, aB, g int32
	c = 0
	E = m.G0
	d = E - 96
	m.G0 = d
	m.StepsLeft = a - 1
	F = Fn19587(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = c
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	K = Fn16404(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if u == 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if w == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*uint8)(unsafe.Add(b, uint32(d)+95)) = uint8(w)
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	ae = Fn16247(m, e, k, 0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn16248(m, e, l, z)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn16248(m, e, n, y)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	ak = Fn16248(m, e, d+95, 1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	am = Fn16248(m, e, u, ac)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		f = c
		goto b
	}
	A = d + 16
	m.StepsLeft = a - 1
	ao = Fn16250(m, e, A, d+12)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(l2) < uint32(i) {
		goto k
	}
	if i != 0 {
		goto l
	}
m:
	if uint32(l2) <= uint32(i) {
		goto d
	}
	j = i
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	m.StepsLeft = a - 1
	aq = Fn16247(m, e, k, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	as = Fn16248(m, e, l, z)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	au = Fn16248(m, e, n, y)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	aw = Fn16248(m, e, l1, j)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		f = h
		goto b
	}
	B = d + 16
	m.StepsLeft = a - 1
	ay = Fn16250(m, e, B, d+12)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		f = h
		goto b
	}
	C = j + l1
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	p = o + j
	if uint32(l2) < uint32(p) {
		goto o
	}
	if o != 0 {
		goto p
	}
q:
	if uint32(p) < uint32(l2) {
		j = p
		goto n
	}
d:
	f = 1
b:
	m.StepsLeft = a - 1
	Fn16241(m, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17014(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = f
c:
	m.G0 = d + 96
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678368)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 129, q, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = c
	goto c
f:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678368)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 218, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = c
	goto c
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678368)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 128, s, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = c
	goto c
h:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678368)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 135, t, t)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = c
	goto c
i:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678368)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 133, v, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = c
	goto c
j:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678368)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 134, x, x)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = c
	goto c
k:
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, A, l2)
	goto d
l:
	base.MemoryCopy(m, l1, d+16, i)
	goto m
o:
	D = l2 - j
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, C, B, D)
	goto d
p:
	base.MemoryCopy(m, C, d+16, o)
	goto q
}
func Fn19655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, H, l, I, c, J, w, K, L, N, O, P, Q, R, S, T int32
	var U, V, n, g, W, X, Y, Z, d, aa, x, ab, y, z, ac, ad int32
	var ae, af, h, i, ag, ah, ai, aj, ak, al, am, an, A, ao, o, p int32
	var ap, f, s, B, aq, ar, t, as, C, at, D, au, q, r, j, av int32
	var aw, E, ax, F, ay, az, u, aA, aB, aC, G, aD, aE, v, aF, e int32
	k = 0
	H = m.G0
	l = H - 80
	m.G0 = l
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if I == 1 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8687876)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 125, A, A)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = l + 80
	m.StepsLeft = a
	return e
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, E, 8403318)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 220, F, F)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16050(m, q)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = E
	goto b
l:
	q = f
	r = f + 9
	goto e
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, C, 8403318)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 220, D, D)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = t
	r = C
	goto e
f:
	if s != g {
		goto m
	}
n:
	if f == 0 {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if ar&1 != 0 {
		goto l
	}
	t = f
	goto d
c:
	m.StepsLeft = a - 1
	Fn16050(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = 0
	s = o
	B = p
	goto f
g:
	o = g
	p = n
	goto c
i:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l1 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(b, uint32(l4)))
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(L) < uint32(N) {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	S = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(R) < uint32(S) {
		goto r
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+76))
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn16049(m, W, Y, 0, Z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		t = k
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn16051(m, d)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	y = 0
	if base.B2i32(g == y)|base.B2i32(n == y) != 0 {
		goto s
	}
	h = n
	i = g
t:
	m.StepsLeft = a - 1
	ag = Fn19652(m, d, x, i, h)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		o = i
		p = h
		goto c
	}
	m.StepsLeft = a - 1
	ai = Fn16053(m, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		o = i
		p = h
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	al = ak | 1
	*(*uint8)(unsafe.Add(b, uint32(d)+8)) = uint8(al)
	f = d
	s = i
	B = h
	goto f
p:
	if l2|l4 == 0 {
		e = k
		goto b
	}
	if l2 != 0 {
		goto u
	}
v:
	w = 1
	if l4 == 0 {
		e = w
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l4))) = K
	e = w
	goto b
u:
	J = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	goto v
q:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8572234)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 142, 8632040, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		e = k
		goto b
	}
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8572234)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 142, 8632061, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = k
	goto b
s:
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if 66 < uint32(z) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ad = Fn17461(m, ac, l, z, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		o = g
		p = n
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+28))
	h = af
	i = l
	goto t
m:
	m.StepsLeft = a - 1
	Fn17014(m, s, B)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	t = 0
	goto d
w:
	u = 0
	if r == u {
		v = u
		goto h
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aB = Fn19656(m, l0, l3, q, j, aA, j, r, j+9)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		v = u
		goto h
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if G != 0 {
		goto x
	}
y:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aD
	aE = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l4))) = aE
	v = 1
h:
	m.StepsLeft = a - 1
	Fn16050(m, q)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = v
	goto b
j:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if av&1 != 0 {
		goto w
	}
	goto k
x:
	base.MemoryCopy(m, l1, r, G)
	goto y
}
func Fn20074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, E, e, c, F, d, p, f, q, G, r, g, s, H, t, h int32
	var u, I, v, i, w, J, x, j, y, K, z, k, A, L, B, l int32
	var C, N, O, P, Q, R, S, T, U, V, D, W, X, n int32
	o = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	m.StepsLeft = a - 1
	c = Fn17008(m, 168, 9104388, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l8
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l7
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 1
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d == 0 {
		goto c
	}
	p = d
	f = l2 + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p != 8 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = G
g:
	r = d
	g = l2 + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 9 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = H
j:
	t = d
	h = l2 + 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 10 {
		goto l
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = I
m:
	v = d
	i = l2 + 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v != 15 {
		goto o
	}
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = J
p:
	x = d
	j = l2 + 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 7 {
		goto r
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = K
s:
	z = d
	k = l2 + 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z != 18 {
		goto u
	}
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = L
v:
	B = d
	l = l2 + 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B != 19 {
		goto x
	}
	N = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = N
c:
	*(*int32)(unsafe.Add(b, uint32(c)+120)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+92)) = 6442450943
	*(*int64)(unsafe.Add(b, uint32(c)+84)) = 9223372034707292159
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 2147483647
	*(*int64)(unsafe.Add(b, uint32(c)+112)) = 3600
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = 256
	m.StepsLeft = a - 1
	O = m.T0[l3].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	if l1 == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	Q = Fn20071(m, c, e+12)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+64))
	T = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(S) <= uint32(T) {
		goto z
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8417984)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 194, D, D)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = o
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
f:
	q = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if q != 0 {
		p = q
		f = f + 8
		goto e
	}
	goto g
i:
	s = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if s != 0 {
		r = s
		g = g + 8
		goto h
	}
	goto j
l:
	u = *(*int32)(unsafe.Add(b, uint32(h+4)))
	if u != 0 {
		t = u
		h = h + 8
		goto k
	}
	goto m
o:
	w = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if w != 0 {
		v = w
		i = i + 8
		goto n
	}
	goto p
r:
	y = *(*int32)(unsafe.Add(b, uint32(j+4)))
	if y != 0 {
		x = y
		j = j + 8
		goto q
	}
	goto s
u:
	A = *(*int32)(unsafe.Add(b, uint32(k+4)))
	if A != 0 {
		z = A
		k = k + 8
		goto t
	}
	goto v
x:
	C = *(*int32)(unsafe.Add(b, uint32(l+4)))
	if C != 0 {
		B = C
		l = l + 8
		goto w
	}
	goto c
y:
	n = c
	goto b
z:
	n = c
	goto b
}
func Fn20357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, V, r, u, W, X, v, Y, w, Z, aa, x, ab, ac, ad, ae int32
	var af, ag, y, s, e, ah, ai, z, aj, n, ak, o, al, h, f, am int32
	var i, g, an, j, ao, ap, aq, ar, as, at, A, B, k, C, D, E int32
	var p, F, G, H, au, av, aw, ax, ay, I, J, l, K, L, N, q int32
	var O, P, Q, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, t, aV, aW, R, aX, S, T int32
	var aY, aZ, a0, a1, U, a2, d int32
	var a3, a4, a5, a6 int64
	c = 0
	V = m.G0
	r = V - 16
	m.G0 = r
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+88)) = w + 1
	if base.B2i32(0 < w) == 0 {
		d = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17564(m, Z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	x = l1
g:
	m.StepsLeft = a - 1
	ab = Fn18266(m, x, l4, r+12)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l4
	*(*int64)(unsafe.Add(b, uint32(l0)+148)) = -4
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	ae = ad | 56
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(ae)
	af = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(af)+92))
	y = ag & 61440
	if y != 4096 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 6
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = s + 52
	if e == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(b, uint32(s+68)))
	ai = *(*int32)(unsafe.Add(b, _consts[122]))
	a3 = *(*int64)(unsafe.Add(b, uint32(e)))
	a4 = *(*int64)(unsafe.Add(b, _consts[123]))
	a5 = *(*int64)(unsafe.Add(b, _consts[124]))
	a6 = *(*int64)(unsafe.Add(b, uint32(s+60)))
	z = base.B2i32(base.I64_extend_i32_u(ah^ai)|(a3^a4|(a5^a6)) == 0)
j:
	if z != 0 {
		goto e
	}
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(b, uint32(e)))
	n = aj
l:
	if e == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)+8))
	o = ak
n:
	if e == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(b, uint32(e)+12))
	h = al
p:
	switch n - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	switch n - 1094 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if n != 64 {
		i = 0
		goto w
	}
	f = 58623632
c:
	am = *(*int32)(unsafe.Add(b, uint32(f)+4))
	i = am
w:
	switch o - 672 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	switch o - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if o != 64 {
		j = 0
		goto D
	}
	g = 58623632
d:
	an = *(*int32)(unsafe.Add(b, uint32(g)+4))
	j = an
D:
	if i == 0 {
		goto E
	}
	if j == 0 {
		goto F
	}
	A = l0 + 32
	B = 49
	k = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = A + k
	D = i + k
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if E == 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(E)
	p = k + 1
	if B != p {
		k = p
		goto G
	}
	F = A + p
	G = i + p
	H = B
I:
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(au)
	m.StepsLeft = a - 1
	av = Fn26287(m, G)
	b = m.M
	a = m.StepsLeft
	if 50 <= uint32(av+H) {
		goto J
	}
	I = l0 + 96
	J = 49
	l = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = I + l
	L = j + l
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if N == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(b, uint32(K))) = uint8(N)
	q = l + 1
	if J != q {
		l = q
		goto K
	}
	O = I + q
	P = j + q
	Q = J
M:
	az = 0
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(az)
	m.StepsLeft = a - 1
	aA = Fn26287(m, P)
	b = m.M
	a = m.StepsLeft
	if 50 <= uint32(aA+Q) {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+148)) = h
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aF = Fn20378(m, l0, j, aE)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		d = c
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aI = Fn20379(m, l0, i, aH)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		d = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if aK == 6 {
		goto O
	}
	S = 1
P:
	T = S
Q:
	if T == 0 {
		d = c
		goto b
	}
e:
	m.StepsLeft = a - 1
	aY = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = base.B2i32(aY != 0)
b:
	m.G0 = r + 16
	m.StepsLeft = a
	return d
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if u != 0 {
		x = u
		goto g
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453661)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 114, v, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		d = c
		goto b
	}
a:
	m.StepsLeft = a
	return 0
R:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453661)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 178, U, U)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = c
	goto b
h:
	if y != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 1
	goto e
i:
	z = 1
	goto j
k:
	n = 64
	goto l
m:
	o = 64
	goto n
o:
	h = 20
	goto p
v:
	f = 58623680
	goto c
u:
	f = 58623672
	goto c
s:
	f = 58623664
	goto c
r:
	f = 58623656
	goto c
q:
	f = 58623648
	goto c
t:
	f = 58623640
	goto c
C:
	g = 58623680
	goto d
B:
	g = 58623672
	goto d
z:
	g = 58623664
	goto d
y:
	g = 58623656
	goto d
x:
	g = 58623648
	goto d
A:
	g = 58623640
	goto d
E:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453661)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 122, 8623482, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = c
	goto b
F:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453661)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 122, 8623519, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = c
	goto b
H:
	F = C
	G = D
	H = k
	goto I
J:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453661)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 122, 8657444, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = c
	goto b
L:
	O = K
	P = L
	Q = l
	goto M
N:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453661)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 122, 8657439, 0)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = c
	goto b
O:
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(b, uint32(aL)+20))
	m.StepsLeft = a - 1
	aN = Fn15309(m, aM)
	b = m.M
	a = m.StepsLeft
	aO = base.I32_div_s(aN+7, int32(8))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aQ = Fn16404(m, aP)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(b, uint32(aS)+20))
	m.StepsLeft = a - 1
	aU = Fn15309(m, aT)
	b = m.M
	a = m.StepsLeft
	t = 0
	if base.B2i32(h < t)|base.B2i32(aO-aQ-base.B2i32(aU&7 == 1) < h) == t {
		goto S
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8487777)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 112, R, R)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	S = t
	goto P
S:
	*(*int32)(unsafe.Add(b, uint32(l0)+152)) = h
	T = 1
	goto Q
}
func Fn21289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, j, ab, w, ac, x, y, z, k, ad, ae, A, af, ag, h int32
	var B, c, d, C, D, ah, ai, aj, E, F, G, ak, H, I, J, K int32
	var l, n, o, i, al, am, an, L, ao, p, q, N, O, ap, P, Q int32
	var R, S, r, s, t, e, aq, ar, as, T, u, v, U, V, at, W int32
	var f, X, Y, Z int32
	aa = m.G0
	g = aa - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = ac
e:
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	k = j + 1
	if uint32(k) <= uint32(z) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	A = Fn20780(m, l1, 4, z, k, ae, g+12)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	h = A
i:
	if j != 0 {
		goto j
	}
	Y = h
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = h
l:
	m.G0 = g + 16
	m.StepsLeft = b
	return Z
d:
	x = w
	goto e
h:
	Z = 0
	goto l
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = ad
	goto i
g:
	m.StepsLeft = b
	return 0
j:
	if y == 15 {
		goto m
	}
	B = 5
n:
	c = h
	d = ab + 10
	C = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+7))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+3))
	F = 16711935
	G = base.I32_rotr(E&F, int32(8)) | base.I32_rotr(E, int32(24))&F
	if G == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = ak + G
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = 16711935
	K = base.I32_rotr(I&J, int32(8)) | base.I32_rotr(I, int32(24))&J
	if K == 0 {
		goto b
	}
	l = K
	n = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(l+n) >> 1)
	i = H + o<<2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	L = al<<8 | am<<16 | an
	if uint32(l2) < uint32(L) {
		goto q
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if uint32(l2) <= uint32(L+ao) {
		goto c
	}
	p = l
	q = o + 1
r:
	if uint32(q) < uint32(p) {
		l = p
		n = q
		goto p
	}
b:
	N = 16711935
	O = base.I32_rotr(D, int32(24))&N | base.I32_rotr(D&N, int32(8))
	if O == 0 {
		f = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = ap + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	if S == 0 {
		f = c
		goto a
	}
	r = S
	s = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(r+s) >> 1)
	e = P + t*B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	T = aq<<8 | ar<<16 | as
	if uint32(l2) < uint32(T) {
		goto t
	}
	if uint32(l2) <= uint32(T) {
		goto u
	}
	u = r
	v = t + 1
v:
	if uint32(v) < uint32(u) {
		r = u
		s = v
		goto s
	}
	f = c
a:
	X = C - 1
	if X != 0 {
		c = f
		d = d + 11
		C = X
		goto o
	}
	Y = f
	goto k
m:
	B = 6
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai<<8 | ah<<16 | aj
	f = c + 4
	goto a
q:
	p = o
	q = n
	goto r
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if y == 15 {
		goto w
	}
	W = V<<8 | U
x:
	if W == 0 {
		f = c
		goto a
	}
	goto c
t:
	u = t
	v = s
	goto v
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	W = at | (U<<8 | V<<16)
	goto x
}
func Fn21729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c5, g, a9, K, ba, N, O, G, bb, c6, c7, bc, c8, c9, bd, be int32
	var da, bf, bg, ar, db, bh, P, bi, bj, Q, bk, dc, t, u, v, w int32
	var R, bl, bm, bn, as, bo, at, bp, bq, br, au, c, av, r, aw, d int32
	var ax, s, ay, az, L, x, aA, H, aB, h, aC, i, aD, j, aE, S int32
	var y, bs, bt, bu, bv, T, bw, bx, by, aF, dd, bz, aG, U, aH, V int32
	var aI, I, aJ, W, aK, bA, aL, bB, aM, X, bC, aN, Y, Z, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, aa, z, bN, bO, bP, bQ, ab, bR int32
	var bS, bT, aO, de, bU, aP, ac, aQ, ad, aR, J, aS, ae, aT, bV, aU int32
	var bW, aV, af, bX, aW, aX, ag, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, aY, e, f, A, B, C, D, k, cd, ah int32
	var df, ce, ai, aj, dg, cf, aZ, dh, cg, ch, ci, cj, ak, ck, cl, cm int32
	var cn, co, cp, l, cq, al, di, cr, am, an, dj, cs, a0, dk, ct, cu int32
	var cv, cw, a1, cx, cy, cz, cA, cB, cC, cD, n, o, p, q, ao, a2 int32
	var cE, cF, cG, cH, a3, cI, cJ, cK, cL, cM, a4, cN, cO, a5, cP, ap int32
	var cQ, cR, aq, cS, E, cT, F, dl, a6, dm, cU, dn, cV, do, cW, dp int32
	var cX, dq, cY, dr, cZ, c0, c1, c2, a7, a8, ds, dt, du, dv, dw, dx int32
	var dy, dz, c3, dA, dB, dC, dD, c4 int32
	_, _, _, _, _, _, _, _ = df, dg, di, dj, dt, dv, dx, dz
	c5 = m.G0
	g = c5 - 16
	m.G0 = g
	a9 = 1
	K = l0 - a9
	ba = K << 2
	N = *(*int32)(unsafe.Add(a, uint32(l2+ba)))
	O = *(*int32)(unsafe.Add(a, uint32(l1+ba)))
	G = N | O
	if l3+a9 == l0 {
		goto j
	}
	if G < 0 {
		goto k
	}
	bd = l0 << 2
	be = bd - 12
	da = *(*int32)(unsafe.Add(a, uint32(l2+be)))
	if uint32(G) < 256 {
		goto l
	}
	bf = 9
m:
	if uint32(G) < 16777216 {
		goto n
	}
	bg = 25
o:
	if uint32(G) < 65536 {
		goto p
	}
	ar = bg
q:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(ar)%32)))+uint32(_consts[125]))))
	bh = ar + db
	P = bh - 1
	bi = bd - 8
	bj = *(*int32)(unsafe.Add(a, uint32(l2+bi)))
	Q = 33 - bh
	bk = *(*int32)(unsafe.Add(a, uint32(l1+bi)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1+be)))
	t = int32(int64(int32(uint32(da)>>(uint(P)%32))) | int64(bj<<(uint(Q)%32)))
	u = int32(int64(O<<(uint(Q)%32)) | int64(int32(uint32(bk)>>(uint(P)%32))))
	v = int32(int64(N<<(uint(Q)%32)) | int64(int32(uint32(bj)>>(uint(P)%32))))
	w = int32(int64(bk<<(uint(Q)%32)) | int64(int32(uint32(dc)>>(uint(P)%32))))
c:
	R = 0
	bl = 2
	if base.B2i32(uint32(u) < uint32(bl))|base.B2i32(uint32(v) < uint32(bl)) != 0 {
		ao = R
		goto b
	}
	if (base.B2i32(u != v)|base.B2i32(uint32(w) <= uint32(t)))&base.B2i32(uint32(u) <= uint32(v)) == 0 {
		goto r
	}
	bn = v - u - base.B2i32(uint32(t) < uint32(w))
	if uint32(bn) < 2 {
		ao = R
		goto b
	}
	as = u
	bo = w
	at = bn
	bp = t - w
	bq = 1
	br = 0
s:
	au = 1
	av = as
	aw = bo
	ax = at
	ay = bp
	L = base.B2i32(uint32(as) < uint32(at))
	aA = au
	aB = au
	aC = bq
	aD = br
	aE = au
	c = av
	r = aw
	d = ax
	s = ay
	az = L
	x = aA
	H = aB
	h = aC
	i = aD
	j = aE
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto t
	}
	if c == d {
		goto u
	}
	if uint32(d) <= 65535 {
		goto v
	}
	z = d - c - base.B2i32(uint32(s) < uint32(r))
	if uint32(z) < 2 {
		goto w
	}
	bN = s - r
	if uint32(z) <= uint32(c) {
		goto x
	}
	bO = 1
	if uint32(z) < 256 {
		goto y
	}
	bP = 9
z:
	if uint32(z) < 16777216 {
		goto A
	}
	bQ = 25
B:
	if uint32(z) < 65536 {
		goto C
	}
	ab = bQ
D:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(ab)%32)))+uint32(_consts[125]))))
	if uint32(c) < 256 {
		goto E
	}
	bS = 9
F:
	if uint32(c) < 16777216 {
		goto G
	}
	bT = 25
H:
	if uint32(c) < 65536 {
		goto I
	}
	aO = bT
J:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(aO)%32)))+uint32(_consts[125]))))
	bU = aO + de
	aP = ab + bR - bU
	aQ = z
	aR = bN
	aS = int32(int64(int32(uint32(int32(uint32(r)>>(uint(bO)%32)))>>(uint(31-aP)%32))) + int64(c<<(uint(aP)%32)))
	aT = r << (uint(aP) % 32)
	aU = 0
	aV = ab ^ -1 + bU - bR
	ac = aQ
	ad = aR
	J = aS
	ae = aT
	bV = aU
	bW = aV
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == J {
		goto L
	}
	af = base.B2i32(uint32(J) < uint32(ac))
M:
	if af != 0 {
		goto N
	}
	bX = 0
O:
	if af != 0 {
		goto P
	}
	aW = 0
Q:
	aX = ac - bX - base.B2i32(uint32(ad) < uint32(aW))
	ag = 1
	bY = ad - aW
	bZ = bV<<(uint(ag)%32) | af
	b0 = bW + ag
	if b0 != 0 {
		aQ = aX
		aR = bY
		aS = int32(uint32(J) >> (uint(ag) % 32))
		aT = J<<31 | int32(uint32(ae)>>(uint(ag)%32))
		aU = bZ
		aV = b0
		ac = aQ
		ad = aR
		J = aS
		ae = aT
		bV = aU
		bW = aV
		goto K
	}
	b1 = base.B2i32(1 < uint32(aX))
	b2 = bZ + b1
	b3 = b2*j + h
	b4 = b2*i + H
	if b1 == 0 {
		n = b4
		o = b3
		p = i
		q = j
		goto a
	}
	b5 = aX
	b6 = bY
	b7 = b4
	b8 = b3
R:
	ax = b5
	ay = b6
	L = 0
	aA = b7
	aC = b8
	d = ax
	s = ay
	az = L
	x = aA
	h = aC
	goto d
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return c4
f:
	m.StepsLeft = b - 1
	dC = Fn21711(m, l1, l2, l0, l3, 14210, l4, l5)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto S
	}
	c4 = dC
	goto e
j:
	if uint32(G) < 4 {
		goto f
	}
	bb = l0<<2 - 8
	c6 = *(*int32)(unsafe.Add(a, uint32(l2+bb)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1+bb)))
	t = c6
	u = O
	v = N
	w = c7
	goto c
k:
	bc = l0<<2 - 8
	c8 = *(*int32)(unsafe.Add(a, uint32(l2+bc)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1+bc)))
	t = c8
	u = O
	v = N
	w = c9
	goto c
l:
	bf = 1
	goto m
n:
	bg = 17
	goto o
p:
	ar = bf
	goto q
T:
	if ao == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn21722(m, l4, g, l5)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto U
	}
V:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	dt = Fn21671(m, l1, l5, l0, ds)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	dv = Fn21673(m, l1, l2, l0, du)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	dx = Fn21671(m, l2, l2, l0, dw)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	dz = Fn21673(m, l2, l5, l0, dy)
	a = m.M
	b = m.StepsLeft
	c3 = l0<<2 - 4
	dA = *(*int32)(unsafe.Add(a, uint32(l2+c3)))
	dB = *(*int32)(unsafe.Add(a, uint32(c3+l1)))
	c4 = l0 - base.B2i32(dA|dB == 0)
	goto e
b:
	goto T
r:
	bm = u - v - base.B2i32(uint32(w) < uint32(t))
	if uint32(bm) < 2 {
		ao = R
		goto b
	}
	as = bm
	bo = w - t
	at = v
	bp = t
	bq = R
	br = 1
	goto s
a:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	ao = 1
	goto b
g:
	aY = cc
	e = b9
	f = ca
	A = cb
	B = h
	C = i
	D = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto W
	}
	l = e - f
	if uint32(l) < 131072 {
		n = A
		o = B
		p = C
		q = D
		goto a
	}
	if uint32(l) <= uint32(f) {
		goto X
	}
	if base.B2i32(uint32(l) < uint32(f<<3))&base.B2i32(uint32(f) <= 536870911) == 0 {
		goto Y
	}
	al = f << 2
	di = base.B2i32(uint32(l) < uint32(al))
	if uint32(l) < uint32(al) {
		goto Z
	}
	cr = al
aa:
	am = l - cr
	an = f << 1
	dj = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto ab
	}
	cs = an
ac:
	a0 = am - cs
	dk = base.B2i32(uint32(f) <= uint32(a0))
	if uint32(f) <= uint32(a0) {
		goto ad
	}
	ct = 0
ae:
	if uint32(am) < uint32(an) {
		goto af
	}
	cu = 2
ag:
	if uint32(l) < uint32(al) {
		goto ah
	}
	cv = 4
ai:
	cw = cu | cv | dk
	a1 = a0 - ct
aj:
	cx = base.B2i32(131071 < uint32(a1))
	cy = cw + cx
	cz = cy*D + B
	cA = cy*C + A
	if cx == 0 {
		n = cA
		o = cz
		p = C
		q = D
		goto a
	}
	cB = a1
	cC = cA
	cD = cz
ak:
	aY = 0
	e = cB
	A = cC
	B = cD
	goto h
al:
	b9 = d<<(uint(aa)%32) | int32(uint32(s)>>(uint(aa)%32))
	ca = c<<(uint(aa)%32) | int32(uint32(r)>>(uint(aa)%32))
	cb = H
	cc = 1
	goto g
t:
	if c == d {
		n = x
		o = h
		p = i
		q = j
		goto a
	}
	if uint32(c) <= 65535 {
		goto am
	}
	y = c - d - base.B2i32(uint32(r) < uint32(s))
	if uint32(y) < 2 {
		n = x
		o = h
		p = i
		q = j
		goto a
	}
	bs = r - s
	if uint32(y) <= uint32(d) {
		goto an
	}
	bt = 1
	if uint32(y) < 256 {
		goto ao
	}
	bu = 9
ap:
	if uint32(y) < 16777216 {
		goto aq
	}
	bv = 25
ar:
	if uint32(y) < 65536 {
		goto as
	}
	T = bv
at:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(T)%32)))+uint32(_consts[125]))))
	if uint32(d) < 256 {
		goto au
	}
	bx = 9
av:
	if uint32(d) < 16777216 {
		goto aw
	}
	by = 25
ax:
	if uint32(d) < 65536 {
		goto ay
	}
	aF = by
az:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(aF)%32)))+uint32(_consts[125]))))
	bz = aF + dd
	aG = T + bw - bz
	aH = y
	aI = bs
	aJ = int32(int64(int32(uint32(int32(uint32(s)>>(uint(bt)%32)))>>(uint(31-aG)%32))) + int64(d<<(uint(aG)%32)))
	aK = s << (uint(aG) % 32)
	aL = 0
	aM = T ^ -1 + bz - bw
	U = aH
	V = aI
	I = aJ
	W = aK
	bA = aL
	bB = aM
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == I {
		goto aB
	}
	X = base.B2i32(uint32(I) < uint32(U))
aC:
	if X != 0 {
		goto aD
	}
	bC = 0
aE:
	if X != 0 {
		goto aF
	}
	aN = 0
aG:
	Y = U - bC - base.B2i32(uint32(V) < uint32(aN))
	Z = 1
	bD = V - aN
	bE = bA<<(uint(Z)%32) | X
	bF = bB + Z
	if bF != 0 {
		aH = Y
		aI = bD
		aJ = int32(uint32(I) >> (uint(Z) % 32))
		aK = I<<31 | int32(uint32(W)>>(uint(Z)%32))
		aL = bE
		aM = bF
		U = aH
		V = aI
		I = aJ
		W = aK
		bA = aL
		bB = aM
		goto aA
	}
	bG = bE + base.B2i32(1 < uint32(Y))
	bH = bG*h + j
	bI = x*bG + i
	if uint32(Y) < 2 {
		n = x
		o = h
		p = bI
		q = bH
		goto a
	}
	bJ = Y
	bK = bD
	bL = bI
	bM = bH
aH:
	av = bJ
	aw = bK
	L = 1
	aB = x
	aD = bL
	aE = bM
	c = av
	r = aw
	az = L
	H = aB
	i = aD
	j = aE
	goto d
am:
	S = 16
	b9 = d<<(uint(S)%32) | int32(uint32(s)>>(uint(S)%32))
	ca = c<<(uint(S)%32) | int32(uint32(r)>>(uint(S)%32))
	cb = x
	cc = 0
	goto g
an:
	bJ = y
	bK = bs
	bL = x + i
	bM = h + j
	goto aH
ao:
	bu = bt
	goto ap
aq:
	bv = 17
	goto ar
as:
	T = bu
	goto at
au:
	bx = 1
	goto av
aw:
	by = 17
	goto ax
ay:
	aF = bx
	goto az
aB:
	X = base.B2i32(uint32(W) <= uint32(V))
	goto aC
aD:
	bC = I
	goto aE
aF:
	aN = W
	goto aG
u:
	n = H
	o = h
	p = i
	q = j
	goto a
v:
	aa = 16
	goto al
w:
	n = H
	o = h
	p = i
	q = j
	goto a
x:
	b5 = z
	b6 = bN
	b7 = H + i
	b8 = h + j
	goto R
y:
	bP = bO
	goto z
A:
	bQ = 17
	goto B
C:
	ab = bP
	goto D
E:
	bS = 1
	goto F
G:
	bT = 17
	goto H
I:
	aO = bS
	goto J
L:
	af = base.B2i32(uint32(ae) <= uint32(ad))
	goto M
N:
	bX = J
	goto O
P:
	aW = ae
	goto Q
W:
	k = f - e
	if uint32(k) < 131072 {
		n = A
		o = B
		p = C
		q = D
		goto a
	}
	if uint32(k) <= uint32(e) {
		goto aI
	}
	if base.B2i32(uint32(k) < uint32(e<<3))&base.B2i32(uint32(e) <= 536870911) == 0 {
		goto aJ
	}
	ah = e << 2
	df = base.B2i32(uint32(k) < uint32(ah))
	if uint32(k) < uint32(ah) {
		goto aK
	}
	ce = ah
aL:
	ai = k - ce
	aj = e << 1
	dg = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto aM
	}
	cf = aj
aN:
	aZ = ai - cf
	dh = base.B2i32(uint32(e) <= uint32(aZ))
	if uint32(e) <= uint32(aZ) {
		goto aO
	}
	cg = 0
aP:
	if uint32(ai) < uint32(aj) {
		goto aQ
	}
	ch = 2
aR:
	if uint32(k) < uint32(ah) {
		goto aS
	}
	ci = 4
aT:
	cj = ch | ci | dh
	ak = aZ - cg
aU:
	ck = cj + base.B2i32(131071 < uint32(ak))
	cl = ck*B + D
	cm = ck*A + C
	if uint32(ak) < 131072 {
		n = A
		o = B
		p = cm
		q = cl
		goto a
	}
	cn = ak
	co = cm
	cp = cl
aV:
	aY = 1
	f = cn
	C = co
	D = cp
	goto h
aI:
	cn = k
	co = A + C
	cp = B + D
	goto aV
aJ:
	cd = base.I32_div_u_s(k, e)
	cj = cd
	ak = k - cd*e
	goto aU
aK:
	ce = 0
	goto aL
aM:
	cf = 0
	goto aN
aO:
	cg = e
	goto aP
aQ:
	ch = 0
	goto aR
aS:
	ci = 0
	goto aT
X:
	cB = l
	cC = A + C
	cD = B + D
	goto ak
Y:
	cq = base.I32_div_u_s(l, f)
	cw = cq
	a1 = l - cq*f
	goto aj
Z:
	cr = 0
	goto aa
ab:
	cs = 0
	goto ac
ad:
	ct = f
	goto ae
af:
	cu = 0
	goto ag
ah:
	cv = 0
	goto ai
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		goto aW
	}
	cE = K & 7
	if cE == 0 {
		goto aX
	}
	cF = a2
	cG = l1
	cH = cE
	a3 = l5
	cI = K
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cF
	cJ = 1
	cK = cI - cJ
	cL = 4
	cM = a3 + cL
	a4 = cG + cL
	cN = *(*int32)(unsafe.Add(a, uint32(a4)))
	cO = cH - cJ
	if cO != 0 {
		cF = cN
		cG = a4
		cH = cO
		a3 = cM
		cI = cK
		goto aY
	}
	a5 = cN
	cP = a4
	ap = cM
	cQ = cK
aZ:
	if uint32(l0-2) < 7 {
		a7 = a5
		a8 = ap
		goto i
	}
	cR = a5
	aq = 0
	cS = cQ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aq + ap
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	cT = 4
	F = cP + aq
	dl = *(*int32)(unsafe.Add(a, uint32(F+cT)))
	*(*int32)(unsafe.Add(a, uint32(E+cT))) = dl
	a6 = 8
	dm = *(*int32)(unsafe.Add(a, uint32(F+a6)))
	*(*int32)(unsafe.Add(a, uint32(E+a6))) = dm
	cU = 12
	dn = *(*int32)(unsafe.Add(a, uint32(F+cU)))
	*(*int32)(unsafe.Add(a, uint32(E+cU))) = dn
	cV = 16
	do = *(*int32)(unsafe.Add(a, uint32(F+cV)))
	*(*int32)(unsafe.Add(a, uint32(E+cV))) = do
	cW = 20
	dp = *(*int32)(unsafe.Add(a, uint32(F+cW)))
	*(*int32)(unsafe.Add(a, uint32(E+cW))) = dp
	cX = 24
	dq = *(*int32)(unsafe.Add(a, uint32(F+cX)))
	*(*int32)(unsafe.Add(a, uint32(E+cX))) = dq
	cY = 28
	dr = *(*int32)(unsafe.Add(a, uint32(F+cY)))
	*(*int32)(unsafe.Add(a, uint32(E+cY))) = dr
	cZ = 32
	c0 = aq + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(F+cZ)))
	c2 = cS - a6
	if c2 != 0 {
		cR = c1
		aq = c0
		cS = c2
		goto a0
	}
	a7 = c1
	a8 = c0 + ap
i:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	goto V
aW:
	a7 = a2
	a8 = l5
	goto i
aX:
	a5 = a2
	cP = l1
	ap = l5
	cQ = K
	goto aZ
S:
	m.StepsLeft = b
	return 0
}
func Fn21755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, o, U, a2, a3, a4, V, W, a5, a6, a7, a8, X, Y, a9 int32
	var ba, p, bb, q, bc, bd, be, bf, bg, bh, bi, bj, Z, aa, bk, r int32
	var s, t, bl, bm, bn, ei, ab, bo, ac, bp, ej, ad, bq, ae, af, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, ek, ag, bA, bB, k, bC, u, v int32
	var bD, bE, bF, ah, ai, bG, bH, bI, bJ, aj, ak, bK, bL, w, bM, x int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, al, am, l, bV, e, bW, y, z int32
	var A, bX, bY, bZ, el, an, b0, ao, b1, em, ap, b2, aq, ar, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, en, as, cc, cd, ce, cf, cg, at, au int32
	var av, eo, ch, ci, cj, ck, d, aw, cl, cm, ax, ay, cn, ep, co, cp int32
	var az, cq, cr, f, cs, g, eq, aA, er, ct, es, cu, et, cv, cw, cx int32
	var cy, cz, B, C, D, cA, cB, cC, eu, aB, cD, aC, cE, ev, aD, cF int32
	var aE, aF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ew, aG, cP, cQ, ex int32
	var h, c, aH, n, cR, ey, aI, aJ, cS, cT, cU, cV, aK, aL, cW, cX int32
	var E, cY, F, cZ, c0, c1, c2, c3, c4, c5, c6, aM, aN, c7, G, c8 int32
	var c9, da, db, dc, H, I, J, dd, aO, de, df, dg, aP, dh, di, dj int32
	var dk, dl, aQ, dm, dn, do, dp, dq, dr, ds, dt, ez, eA, du, K, L int32
	var N, dv, dw, dx, eB, aR, dy, aS, dz, eC, aT, dA, dB, aU, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, eD, eE, dK, O, P, Q, dL, aV, dM, dN int32
	var dO, aW, dP, dQ, dR, dS, dT, aX, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var eF, eG, d2, R, S, T, d3, d4, d5, eH, aY, d6, aZ, d7, eI, a0 int32
	var d8, d9, a1, ea, eb, ec, ed, ee, ef, eg, eh, eJ, eK int32
	i = 2
	j = l3 << (uint(i) % 32)
	o = 30
	U = l5 + j
	a2 = l2 + l3<<3 + j
	a3 = a2 - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = a4 << (uint(i) % 32)
	W = l3 - 1
	if W == 0 {
		Z = V
		aa = U
		goto a
	}
	if W&1 != 0 {
		goto g
	}
	a8 = a3
	X = V
	Y = U
	a9 = W
h:
	if l3 == 2 {
		Z = X
		aa = Y
		goto a
	}
	ba = 8
	p = a8 - ba
	bb = X
	q = Y - ba
	bc = a9
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 4
	be = *(*int32)(unsafe.Add(a, uint32(p+bd)))
	*(*int32)(unsafe.Add(a, uint32(q+bd))) = bb | int32(uint32(be)>>(uint(o)%32))
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = be<<(uint(i)%32) | int32(uint32(bf)>>(uint(o)%32))
	bg = 8
	bh = q - bg
	bi = bf << (uint(i) % 32)
	bj = bc - 2
	if bj != 0 {
		p = p - bg
		bb = bi
		q = bh
		bc = bj
		goto i
	}
	Z = bi
	aa = bh + 8
a:
	*(*int32)(unsafe.Add(a, uint32(aa-4))) = Z
	bk = 0
	if l3 != 1 {
		goto j
	}
	bv = l0
	bw = l5
	bx = l2
	by = bk
k:
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	ek = *(*int32)(unsafe.Add(a, uint32(bw)))
	ag = bz + ek
	bA = ag + by
	*(*int32)(unsafe.Add(a, uint32(bv))) = bA
	bB = base.B2i32(uint32(ag) < uint32(bz)) | base.B2i32(uint32(bA) < uint32(ag))
l:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = int32(uint32(a4)>>(uint(o)%32)) + bB
	k = 2
	bC = l4 << (uint(k) % 32)
	u = l5 + bC
	v = 30
	bD = l2 + l3*12 + bC
	bE = bD - 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ah = bF << (uint(k) % 32)
	ai = l4 - 1
	if ai == 0 {
		al = ah
		am = u
		goto b
	}
	if ai&1 != 0 {
		goto m
	}
	bJ = bE
	aj = ah
	ak = u
	bK = ai
n:
	if l4 == 2 {
		al = aj
		am = ak
		goto b
	}
	bL = 8
	w = bJ - bL
	bM = aj
	x = ak - bL
	bN = bK
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 4
	bP = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	*(*int32)(unsafe.Add(a, uint32(x+bO))) = bM | int32(uint32(bP)>>(uint(v)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bP<<(uint(k)%32) | int32(uint32(bQ)>>(uint(v)%32))
	bR = 8
	bS = x - bR
	bT = bQ << (uint(k) % 32)
	bU = bN - 2
	if bU != 0 {
		w = w - bR
		bM = bT
		x = bS
		bN = bU
		goto o
	}
	al = bT
	am = bS + 8
b:
	*(*int32)(unsafe.Add(a, uint32(am-4))) = al
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(uint32(bF) >> (uint(v) % 32))
	l = l2 + j
	if l4 < l3 {
		goto p
	}
	cy = l5 + j
	cz = 0
	if l3 != 1 {
		goto q
	}
	cK = l5
	cL = l
	cM = l5
	cN = cz
r:
	cO = *(*int32)(unsafe.Add(a, uint32(cM)))
	ew = *(*int32)(unsafe.Add(a, uint32(cL)))
	aG = cO + ew
	cP = aG + cN
	*(*int32)(unsafe.Add(a, uint32(cK))) = cP
	cQ = base.B2i32(uint32(aG) < uint32(cO)) | base.B2i32(uint32(cP) < uint32(aG))
s:
	ex = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cQ + ex
t:
	h = 1
	c = l3 + h
	aH = 31
	n = l5 + c<<2
	cR = n - 4
	ey = *(*int32)(unsafe.Add(a, uint32(cR)))
	aI = ey << (uint(h) % 32)
	aJ = c - h
	if aJ == 0 {
		aM = aI
		aN = n
		goto c
	}
	if aJ&1 != 0 {
		goto u
	}
	cV = cR
	aK = aI
	aL = n
	cW = aJ
v:
	if c == 2 {
		aM = aK
		aN = aL
		goto c
	}
	cX = 8
	E = cV - cX
	cY = aK
	F = aL - cX
	cZ = cW
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(E+c0)))
	*(*int32)(unsafe.Add(a, uint32(F+c0))) = cY | int32(uint32(c1)>>(uint(aH)%32))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c1<<(uint(h)%32) | int32(uint32(c2)>>(uint(aH)%32))
	c3 = 8
	c4 = F - c3
	c5 = c2 << (uint(h) % 32)
	c6 = cZ - 2
	if c6 != 0 {
		E = E - c3
		cY = c5
		F = c4
		cZ = c6
		goto w
	}
	aM = c5
	aN = c4 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(aN-4))) = aM
	c7 = 2
	G = l3 << (uint(c7) % 32)
	c8 = l3 + c7
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = c8 - 1
	if c9 <= 0 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	db = *(*int32)(unsafe.Add(a, uint32(G+l5)))
	if da == db {
		G = G - 4
		c8 = c9
		goto x
	}
	if uint32(db) < uint32(da) {
		goto d
	}
	dc = 0
	if c != 1 {
		goto y
	}
	dq = l1
	dr = l5
	ds = l0
	dt = dc
z:
	ez = *(*int32)(unsafe.Add(a, uint32(dr)))
	eA = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ez - eA - dt
A:
	du = 0
	if c != 1 {
		goto B
	}
	dG = l0
	dH = l0
	dI = l5
	dJ = du
C:
	eD = *(*int32)(unsafe.Add(a, uint32(dI)))
	eE = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = eD + eE + dJ
D:
	m.StepsLeft = b
	return -1
g:
	a5 = U - 4
	a6 = a2 - 8
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V | int32(uint32(a7)>>(uint(o)%32))
	a8 = a6
	X = a7 << (uint(i) % 32)
	Y = a5
	a9 = l3 - 2
	goto h
j:
	r = l0
	s = l5
	t = l2
	bl = l3 & -2
	bm = bk
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = bn + ei
	bo = bm + ab
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	ac = 4
	bp = *(*int32)(unsafe.Add(a, uint32(t+ac)))
	ej = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	ad = bp + ej
	bq = ad + (base.B2i32(uint32(ab) < uint32(bn)) | base.B2i32(uint32(bo) < uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(r+ac))) = bq
	ae = base.B2i32(uint32(ad) < uint32(bp)) | base.B2i32(uint32(bq) < uint32(ad))
	af = 8
	br = r + af
	bs = t + af
	bt = s + af
	bu = bl - 2
	if bu != 0 {
		r = br
		s = bt
		t = bs
		bl = bu
		bm = ae
		goto E
	}
	if l3&1 == 0 {
		bB = ae
		goto l
	}
	bv = br
	bw = bt
	bx = bs
	by = ae
	goto k
m:
	bG = u - 4
	bH = bD - 8
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ah | int32(uint32(bI)>>(uint(v)%32))
	bJ = bH
	aj = bI << (uint(k) % 32)
	ak = bG
	bK = l4 - 2
	goto n
p:
	bV = 0
	e = l4 + 1
	if e == bV {
		d = bV
		goto e
	}
	bW = 0
	if e != 1 {
		goto F
	}
	b7 = l5
	b8 = l
	b9 = l5
	ca = bW
G:
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	en = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = cb + en
	cc = as + ca
	*(*int32)(unsafe.Add(a, uint32(b7))) = cc
	cd = base.B2i32(uint32(as) < uint32(cb)) | base.B2i32(uint32(cc) < uint32(as))
H:
	if cd == 0 {
		goto I
	}
	ce = 2
	cf = l4 << (uint(ce) % 32)
	cg = 4
	at = cf + l3<<(uint(ce)%32) + l2 + cg
	au = e
	av = l5 + cf + cg
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == au {
		cx = 1
		goto K
	}
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	ch = 1
	ci = eo + ch
	*(*int32)(unsafe.Add(a, uint32(av))) = ci
	cj = 4
	ck = au + ch
	if ci == 0 {
		at = at + cj
		au = ck
		av = av + cj
		goto J
	}
	d = ck
e:
	if base.B2i32(l5 == l)|base.B2i32(l3 <= d) != 0 {
		goto f
	}
	aw = (l3 - d) & 3
	if aw != 0 {
		goto L
	}
	az = d
M:
	if 4294967292 < uint32(d-l3) {
		goto f
	}
	cq = 2
	cr = az << (uint(cq) % 32)
	f = l2 + (cr + l3<<(uint(cq)%32))
	cs = l3 - az
	g = l5 + cr
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	aA = 4
	er = *(*int32)(unsafe.Add(a, uint32(f+aA)))
	*(*int32)(unsafe.Add(a, uint32(g+aA))) = er
	ct = 8
	es = *(*int32)(unsafe.Add(a, uint32(f+ct)))
	*(*int32)(unsafe.Add(a, uint32(g+ct))) = es
	cu = 12
	et = *(*int32)(unsafe.Add(a, uint32(f+cu)))
	*(*int32)(unsafe.Add(a, uint32(g+cu))) = et
	cv = 16
	cw = cs - aA
	if cw != 0 {
		f = f + cv
		cs = cw
		g = g + cv
		goto N
	}
f:
	cx = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l5+l3<<2))) = cx
	goto t
F:
	y = l5
	z = l
	A = l5
	bX = e & -2
	bY = bW
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	an = bZ + el
	b0 = bY + an
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	ao = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(A+ao)))
	em = *(*int32)(unsafe.Add(a, uint32(z+ao)))
	ap = b1 + em
	b2 = ap + (base.B2i32(uint32(an) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(y+ao))) = b2
	aq = base.B2i32(uint32(ap) < uint32(b1)) | base.B2i32(uint32(b2) < uint32(ap))
	ar = 8
	b3 = y + ar
	b4 = A + ar
	b5 = z + ar
	b6 = bX - 2
	if b6 != 0 {
		y = b3
		z = b5
		A = b4
		bX = b6
		bY = aq
		goto O
	}
	if e&1 == 0 {
		cd = aq
		goto H
	}
	b7 = b3
	b8 = b5
	b9 = b4
	ca = aq
	goto G
I:
	d = e
	goto e
L:
	cl = 2
	cm = d << (uint(cl) % 32)
	ax = l2 + (cm + l3<<(uint(cl)%32))
	ay = l5 + cm
	cn = aw
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ep
	co = 4
	cp = cn - 1
	if cp != 0 {
		ax = ax + co
		ay = ay + co
		cn = cp
		goto P
	}
	az = d + aw
	goto M
q:
	B = l5
	C = l
	D = l5
	cA = l3 & -2
	cB = cz
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	eu = *(*int32)(unsafe.Add(a, uint32(C)))
	aB = cC + eu
	cD = cB + aB
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	aC = 4
	cE = *(*int32)(unsafe.Add(a, uint32(D+aC)))
	ev = *(*int32)(unsafe.Add(a, uint32(C+aC)))
	aD = cE + ev
	cF = aD + (base.B2i32(uint32(aB) < uint32(cC)) | base.B2i32(uint32(cD) < uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(B+aC))) = cF
	aE = base.B2i32(uint32(aD) < uint32(cE)) | base.B2i32(uint32(cF) < uint32(aD))
	aF = 8
	cG = B + aF
	cH = D + aF
	cI = C + aF
	cJ = cA - 2
	if cJ != 0 {
		B = cG
		C = cI
		D = cH
		cA = cJ
		cB = aE
		goto Q
	}
	if l3&1 == 0 {
		cQ = aE
		goto s
	}
	cK = cG
	cL = cI
	cM = cH
	cN = aE
	goto r
u:
	cS = n - 4
	cT = n - 8
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aI | int32(uint32(cU)>>(uint(aH)%32))
	cV = cT
	aK = cU << (uint(h) % 32)
	aL = cS
	cW = c - 2
	goto v
d:
	dK = 0
	if c != 1 {
		goto R
	}
	dY = l1
	dZ = l0
	d0 = l5
	d1 = dK
S:
	eF = *(*int32)(unsafe.Add(a, uint32(dZ)))
	eG = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = eF - eG - d1
T:
	d2 = 0
	if c != 1 {
		goto U
	}
	ee = l0
	ef = l0
	eg = l5
	eh = d2
V:
	eJ = *(*int32)(unsafe.Add(a, uint32(eg)))
	eK = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eJ + eK + eh
W:
	m.StepsLeft = b
	return 0
y:
	H = l1
	I = l5
	J = l0
	dd = c & -2
	aO = dc
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	dg = de - df
	*(*int32)(unsafe.Add(a, uint32(H))) = dg - aO
	aP = 4
	dh = *(*int32)(unsafe.Add(a, uint32(I+aP)))
	di = *(*int32)(unsafe.Add(a, uint32(J+aP)))
	dj = dh - di
	dk = base.B2i32(uint32(de) < uint32(df)) | base.B2i32(uint32(dg) < uint32(aO))
	*(*int32)(unsafe.Add(a, uint32(H+aP))) = dj - dk
	dl = base.B2i32(uint32(dh) < uint32(di)) | base.B2i32(uint32(dj) < uint32(dk))
	aQ = 8
	dm = H + aQ
	dn = J + aQ
	do = I + aQ
	dp = dd - 2
	if dp != 0 {
		H = dm
		I = do
		J = dn
		dd = dp
		aO = dl
		goto X
	}
	if c&1 == 0 {
		goto A
	}
	dq = dm
	dr = do
	ds = dn
	dt = dl
	goto z
B:
	K = l0
	L = l0
	N = l5
	dv = c & -2
	dw = du
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(N)))
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	aR = dx + eB
	dy = dw + aR
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	aS = 4
	dz = *(*int32)(unsafe.Add(a, uint32(N+aS)))
	eC = *(*int32)(unsafe.Add(a, uint32(L+aS)))
	aT = dz + eC
	dA = aT + (base.B2i32(uint32(aR) < uint32(dx)) | base.B2i32(uint32(dy) < uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(K+aS))) = dA
	dB = base.B2i32(uint32(aT) < uint32(dz)) | base.B2i32(uint32(dA) < uint32(aT))
	aU = 8
	dC = K + aU
	dD = N + aU
	dE = L + aU
	dF = dv - 2
	if dF != 0 {
		K = dC
		L = dE
		N = dD
		dv = dF
		dw = dB
		goto Y
	}
	if c&1 == 0 {
		goto D
	}
	dG = dC
	dH = dE
	dI = dD
	dJ = dB
	goto C
R:
	O = l1
	P = l0
	Q = l5
	dL = c & -2
	aV = dK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	dO = dM - dN
	*(*int32)(unsafe.Add(a, uint32(O))) = dO - aV
	aW = 4
	dP = *(*int32)(unsafe.Add(a, uint32(P+aW)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q+aW)))
	dR = dP - dQ
	dS = base.B2i32(uint32(dM) < uint32(dN)) | base.B2i32(uint32(dO) < uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(O+aW))) = dR - dS
	dT = base.B2i32(uint32(dP) < uint32(dQ)) | base.B2i32(uint32(dR) < uint32(dS))
	aX = 8
	dU = O + aX
	dV = Q + aX
	dW = P + aX
	dX = dL - 2
	if dX != 0 {
		O = dU
		P = dW
		Q = dV
		dL = dX
		aV = dT
		goto Z
	}
	if c&1 == 0 {
		goto T
	}
	dY = dU
	dZ = dW
	d0 = dV
	d1 = dT
	goto S
U:
	R = l0
	S = l0
	T = l5
	d3 = c & -2
	d4 = d2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = d5 + eH
	d6 = d4 + aY
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	aZ = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(T+aZ)))
	eI = *(*int32)(unsafe.Add(a, uint32(S+aZ)))
	a0 = d7 + eI
	d8 = a0 + (base.B2i32(uint32(aY) < uint32(d5)) | base.B2i32(uint32(d6) < uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(R+aZ))) = d8
	d9 = base.B2i32(uint32(a0) < uint32(d7)) | base.B2i32(uint32(d8) < uint32(a0))
	a1 = 8
	ea = R + a1
	eb = T + a1
	ec = S + a1
	ed = d3 - 2
	if ed != 0 {
		R = ea
		S = ec
		T = eb
		d3 = ed
		d4 = d9
		goto aa
	}
	if c&1 == 0 {
		goto W
	}
	ee = ea
	ef = ec
	eg = eb
	eh = d9
	goto V
}
func Fn21974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aX, V, W, aY, X, Y, aZ, z, n, f, q, Z, aa, A, B, H int32
	var I, ab, a0, t, ac, J, K, ad, ae, af, ag, ah, C, L, ai, D int32
	var aj, a1, N, ak, al, am, O, P, an, ao, ap, aq, ar, as, at, u int32
	var r, i, v, w, g, a2, Q, R, au, S, c, s, a3, o, a4, a5 int32
	var a6, av, aw, ax, a7, E, ay, F, e, h, az, aA, aB, d, a8, aC int32
	var aD, k, a9, ba, bb, aE, aF, aG, bc, x, y, T, aH, aI, G, aJ int32
	var p, aK, bd, aL, aM, aN, aO, l, aP, be, aQ, aR, bf, bg, aS, aT int32
	var aU, aV, aW, j, U int32
	if l2 < 0 {
		goto k
	}
	if l2 != 0 {
		goto h
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto m
	}
	W = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aY {
		j = W
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(X) < 32 {
		j = W
		goto a
	}
	U = X
i:
	m.StepsLeft = b
	return U&1 ^ 3
a:
	m.StepsLeft = b
	return j
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = l1
	n = l2
	f = aZ
	q = Y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= n {
		goto p
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if af != 0 {
		goto q
	}
	O = f
	P = q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	an = 1
	if 0 <= O {
		j = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(ao) < 32 {
		j = an
		goto a
	}
	U = ao
	goto i
k:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aX == 0 {
		goto l
	}
	goto h
m:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
s:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	j = aW
	goto a
c:
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	u = ap
	r = aq
	i = ar
	v = as
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = i + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(g) <= 15 {
		goto t
	}
	if uint32(g) <= 31 {
		goto u
	}
	if g&1 != 0 {
		goto c
	}
	if uint32(g) < 162 {
		i = w
		goto f
	}
	aS = 3
	aT = 1
	if uint32(g) <= 251 {
		goto v
	}
	aU = w + int32(uint32(g)>>(uint(aT)%32))&aT + aS
w:
	if uint32(g) <= 215 {
		goto x
	}
	aV = aU
y:
	i = aV
	goto f
z:
	ap = A + 1
	aq = 0 - I
	ar = B
	as = ab
	at = aa
	goto j
p:
	if n != 0 {
		goto A
	}
	J = f
	K = q
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	ad = 1
	if 0 <= J {
		j = ad
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(ae) < 32 {
		j = ad
		goto a
	}
	U = ae
	goto i
A:
	Z = -1
	if Z <= f {
		goto C
	}
	aa = f
D:
	A = z
	B = q
	H = f
	I = 1 - n
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if H < 0 {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab != a0 {
		goto c
	}
	t = 1
	ac = I + t
	if ac != t {
		A = A + t
		B = B + t
		H = H - t
		I = ac
		goto E
	}
	J = f - n
	K = n + q
	goto B
C:
	aa = Z
	goto D
q:
	ag = -1
	if ag <= f {
		goto F
	}
	ah = f
G:
	C = z + 1
	L = f
	ai = af
	D = q
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = base.I32_extend8_s(ai)
	if L < 0 {
		goto I
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj != a1 {
		goto c
	}
	N = 1
	ak = L - N
	al = D + N
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if am != 0 {
		C = C + N
		L = ak
		ai = am
		D = al
		goto H
	}
	O = ak
	P = al
	goto r
F:
	ah = ag
	goto G
I:
	ap = C
	aq = n
	ar = D
	as = aj
	at = ah
	goto j
t:
	if g != 0 {
		goto J
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Q = a2
	R = i + 2
K:
	au = Q + 1
	if 5 <= Q {
		goto L
	}
	az = au
	aA = R
M:
	aB = az + 1
	d = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 == v {
		goto O
	}
	aI = d + 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(G) < 162 {
		p = aI
		goto g
	}
	if uint32(G) <= 215 {
		p = d + 3
		goto g
	}
	if uint32(G) <= 251 {
		p = d + 4
		goto g
	}
	aJ = 1
	p = aI + int32(uint32(G)>>(uint(aJ)%32))&aJ + 3
g:
	aK = aB - 1
	if 2 < aK {
		aB = aK
		d = p
		goto N
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd == v {
		goto P
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = aN
Q:
	l = aO
d:
	if l == 0 {
		goto R
	}
	if r < 0 {
		goto S
	}
	if r == 0 {
		j = l
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aQ = r - 1
	aR = be
T:
	if l == 2 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = u + 1
	r = aQ
	i = bf
	v = base.I32_extend8_s(aR)
	goto f
J:
	Q = g
	R = w
	goto K
L:
	S = au
	c = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(S) >> 1)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v < a3 {
		goto V
	}
	E = S - s
	ay = c + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(F) < 192 {
		e = E
		h = ay
		goto b
	}
	if uint32(F) <= 239 {
		e = E
		h = c + 3
		goto b
	}
	if uint32(F) <= 253 {
		e = E
		h = c + 4
		goto b
	}
	e = E
	h = ay + F&1 + 3
b:
	if 5 < e {
		S = e
		c = h
		goto U
	}
	az = e
	aA = h
	goto M
V:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(o) < 192 {
		goto W
	}
	if uint32(o) <= 239 {
		goto X
	}
	if uint32(o) <= 253 {
		goto Y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if o == 254 {
		e = s
		h = c + 5 + (av | (aw<<8 | ax<<16))
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e = s
	h = c + 6 + (a7 | (aw<<16 | ax<<24 | av<<8))
	goto b
W:
	e = s
	h = c + 2 + o
	goto b
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = s
	h = a4 | o<<8 + c - 49149
	goto b
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = s
	h = a5 | (o<<16 | a6<<8) + c - 15728636
	goto b
O:
	aC = 1
	aD = d + aC
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if k&aC != 0 {
		goto Z
	}
	if uint32(k) <= 161 {
		goto aa
	}
	if uint32(k) <= 215 {
		goto ab
	}
	if uint32(k) <= 251 {
		goto ac
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if k == 252 {
		goto ad
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	x = bc | (aF<<16 | aG<<24 | aE<<8)
	y = d + 6
e:
	T = x + y
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(aH) < 32 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	l = aH&1 ^ 3
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	l = 2
	goto d
aa:
	x = int32(uint32(k)>>1) - 16
	y = d + 2
	goto e
ab:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = a9 + k<<7 - 20736
	y = d + 3
	goto e
ac:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = ba | (k<<15 + bb<<8) - 7077888
	y = d + 4
	goto e
ad:
	x = aF<<8 | aG<<16 | aE
	y = d + 5
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	l = 1
	goto d
P:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(aM) < 32 {
		aO = aL
		goto Q
	}
	l = aM&1 ^ 3
	goto d
R:
	m.StepsLeft = b
	return 0
S:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 0 {
		j = l
		goto a
	}
	aQ = r
	aR = aP
	goto T
u:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if v != bg {
		goto c
	}
	z = u
	n = r
	f = g - 17
	q = i + 2
	goto o
v:
	aU = i + aS
	goto w
x:
	aV = i + 2
	goto y
}
func Fn22652(m *base.Module, l0 int32, l1 int32) {
	n := m.StepsLeft
	a := m.M
	var t, k, o, g, Y, E, p, F, G, Z, H, I, u, b, e, l int32
	var c, J, K, L, v, w, x, N, O, y, z, A, P, Q, B, C int32
	var D, q, r, s, R, S, T, f, h, d, aa, U, V, W, ab, ac int32
	var i, j, ad, X int32
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = k + 37
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(E <= t)|base.B2i32(uint32(p) <= uint32(F)) == t {
		goto g
	}
	H = t
	I = 0
h:
	u = I
	b = Y
	e = E
	l = H
	c = F
d:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	if u == 0 {
		goto i
	}
	if 3 < uint32(e) {
		f = b
		h = e
		d = l
		goto a
	}
	if uint32(g) <= uint32(b) {
		q = b
		r = e
		s = l
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(K)
	L = 1
	v = b + L
	w = K | l<<8
	x = e + L
	if x == 4 {
		goto j
	}
	if uint32(g) <= uint32(v) {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x+o))) = uint8(N)
	O = 2
	y = b + O
	z = N | w<<8
	A = e + O
	if A == 4 {
		goto l
	}
	if uint32(g) <= uint32(y) {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(A+o))) = uint8(P)
	Q = 3
	B = b + Q
	C = P | z<<8
	D = e + Q
	if D == 4 {
		goto n
	}
	if uint32(B) < uint32(g) {
		goto o
	}
	q = B
	r = D
	s = C
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(R)+36)) = uint8(r)
	i = q
	j = c
b:
	if base.B2i32(uint32(j) < uint32(p))|base.B2i32(uint32(g) <= uint32(i)) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ad {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	m.StepsLeft = n
	return
p:
	H = Z - 1
	I = 1
	goto h
g:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(G)
	Z = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = G
	goto p
f:
	u = 0
	b = f
	e = h
	l = d
	c = X
	goto d
i:
	if uint32(g) <= uint32(b) {
		i = b
		j = c
		goto b
	}
	J = 0
	if uint32(p) <= uint32(c) {
		i = b
		j = c
		goto b
	}
	u = 1
	e = J
	l = J
	goto d
a:
	if base.B2i32(d&2095104 == 55296)|base.B2i32(1114111 < uint32(d)) == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ac)+36)) = uint8(h)
	i = f
	j = c
	goto b
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(D+o))) = uint8(S)
	T = 4
	f = b + T
	h = T
	d = S | C<<8
	goto a
j:
	f = v
	h = 4
	d = w
	goto a
k:
	q = v
	r = x
	s = w
	goto c
l:
	f = y
	h = 4
	d = z
	goto a
m:
	q = y
	r = A
	s = z
	goto c
n:
	f = B
	h = 4
	d = C
	goto a
q:
	if uint32(d) <= 65535 {
		goto r
	}
	aa = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aa)
	U = d&1023 | -9216
	V = c + 2
	if uint32(V) < uint32(p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(W)+116)) = uint16(U)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+65)) = uint8(ab)
	i = f
	j = V
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	X = c + 2
	goto f
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(U)
	X = c + 4
	goto f
}
func Fn22654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var C, u, c, l, aR, v, w, ah, D, i, E, F, G, H, aS, I int32
	var J, x, K, L, N, O, P, aT, Q, R, S, y, T, U, V, W int32
	var X, n, z, f, ai, aj, Y, ak, Z, aU, aa, al, am, an, ao, ap int32
	var aq, d, ar, e, aV, as, aW, at, aX, au, aY, av, aZ, aw, a0, ax int32
	var a1, ay, a2, A, az, aA, ab, a3, aB, aC, aD, h, ac, o, g, j int32
	var B, p, aE, k, aF, aG, aH, aI, a4, ad, aJ, a5, a6, q, ae, aK int32
	var a7, r, af, aL, a8, s, ag, aM, a9, aN, aO, ba, bb, bc, aP, aQ int32
	var t, bd int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) < uint32(u) {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aR == 1 {
		goto l
	}
	ab = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if aB == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = 0
	aC = 0
	aD = 1
o:
	h = a3
	ac = aD
	o = aB
	g = C
	j = aC
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto p
	}
	if uint32(u) <= uint32(g) {
		goto q
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aE&64512 != 56320 {
		aN = o
		aO = g
		goto d
	}
	k = o<<10 + aE - 56613888
	aF = g
	aG = g + 2
r:
	aH = int32(uint32(k) >> 8)
	aI = int32(uint32(k)>>16) & 31
	if uint32(h) < uint32(c) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a5 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a5)
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = h
t:
	if uint32(c) <= uint32(q) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aI)
	r = q + 1
v:
	if uint32(c) <= uint32(r) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aH)
	s = r + 1
x:
	if uint32(c) <= uint32(s) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(k)
	aP = s + 1
z:
	h = aP
	ac = 0
	o = k
	g = aF
	j = aG
	goto c
l:
	v = 25661716
	w = 4
	ah = l0 + 16
	D = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto e
	}
	if uint32(i) < uint32(c) {
		goto A
	}
	U = v
	V = i
	W = w
	X = E
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	n = U
	z = V
	f = W
b:
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	if 0 < f {
		goto B
	}
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+52)) = 0
	ab = aA
	goto m
A:
	L = v
	N = w
	O = i
	P = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	Q = 1
	R = N - Q
	S = P + 4
	y = O + Q
	T = L + Q
	if uint32(N) < 2 {
		U = T
		V = y
		W = R
		X = S
		goto f
	}
	if uint32(y) < uint32(c) {
		L = T
		N = R
		O = y
		P = S
		goto D
	}
	U = T
	V = y
	W = R
	X = S
	goto f
e:
	if uint32(c) <= uint32(i) {
		goto E
	}
	F = v
	G = w
	H = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aS)
	I = 1
	J = G - I
	x = H + I
	K = F + I
	if uint32(G) < 2 {
		n = K
		z = x
		f = J
		goto b
	}
	if uint32(x) < uint32(c) {
		F = K
		G = J
		H = x
		goto F
	}
	n = K
	z = x
	f = J
	goto b
E:
	n = v
	z = i
	f = w
	goto b
B:
	if l == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(f)
	ai = l + 76
	aj = f & 7
	if aj == 0 {
		goto G
	}
	Y = n
	ak = aj
	Z = ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aU)
	aa = 1
	al = Z + aa
	am = Y + aa
	an = ak - aa
	if an != 0 {
		Y = am
		ak = an
		Z = al
		goto H
	}
	ao = am
	ap = al
	aq = f & -8
I:
	if uint32(f) < 8 {
		goto g
	}
	d = ao
	ar = aq + 8
	e = ap
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aV)
	as = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+as))))
	*(*uint8)(unsafe.Add(a, uint32(e+as))) = uint8(aW)
	at = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+at))))
	*(*uint8)(unsafe.Add(a, uint32(e+at))) = uint8(aX)
	au = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(aY)
	av = 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+av))))
	*(*uint8)(unsafe.Add(a, uint32(e+av))) = uint8(aZ)
	aw = 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	*(*uint8)(unsafe.Add(a, uint32(e+aw))) = uint8(a0)
	ax = 6
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax))))
	*(*uint8)(unsafe.Add(a, uint32(e+ax))) = uint8(a1)
	ay = 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay))))
	*(*uint8)(unsafe.Add(a, uint32(e+ay))) = uint8(a2)
	A = 8
	az = ar - A
	if A < az {
		d = d + A
		ar = az
		e = e + A
		goto J
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	ao = n
	ap = ai
	aq = f
	goto I
n:
	aC = C
	aD = 0
	goto o
a:
	if base.B2i32(uint32(h) < uint32(c))|base.B2i32(uint32(u) <= uint32(t)) != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	t = aQ
	goto a
i:
	goto K
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = o
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bc != 0 {
		aQ = g
		goto i
	}
	t = g
	goto a
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = aN
	aQ = aO
	goto i
p:
	if uint32(u) <= uint32(j) {
		goto L
	}
	if uint32(c) <= uint32(h) {
		goto M
	}
	B = j + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if p&63488 != 55296 {
		k = p
		aF = B
		aG = B
		goto r
	}
	if p&56320 != 55296 {
		aN = p
		aO = B
		goto d
	}
	ac = 1
	o = p
	g = B
	goto c
L:
	t = j
	goto a
M:
	t = j
	goto a
s:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a4)
	q = h + 1
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a7 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a8 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag)+63)))
	a9 = aM + 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+63)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(ag+aM+76))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aP = s
	goto z
}
func Fn22659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var C, u, c, l, aR, v, w, ah, D, i, E, F, G, H, aS, I int32
	var J, x, K, L, N, O, P, aT, Q, R, S, y, T, U, V, W int32
	var X, n, z, f, ai, aj, Y, ak, Z, aU, aa, al, am, an, ao, ap int32
	var aq, d, ar, e, aV, as, aW, at, aX, au, aY, av, aZ, aw, a0, ax int32
	var a1, ay, a2, A, az, aA, ab, a3, aB, aC, aD, h, ac, o, g, j int32
	var B, p, aE, k, aF, aG, aH, aI, ad, aJ, a4, q, ae, aK, a5, r int32
	var af, aL, a6, s, ag, aM, a7, a8, a9, aN, aO, ba, bb, bc, aP, aQ int32
	var t, bd int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) < uint32(u) {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aR == 1 {
		goto l
	}
	ab = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if aB == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = 0
	aC = 0
	aD = 1
o:
	h = a3
	ac = aD
	o = aB
	g = C
	j = aC
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto p
	}
	if uint32(u) <= uint32(g) {
		goto q
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aE&64512 != 56320 {
		aN = o
		aO = g
		goto d
	}
	k = o<<10 + aE - 56613888
	aF = g
	aG = g + 2
r:
	aH = int32(uint32(k) >> 8)
	aI = int32(uint32(k)>>16) & 31
	if uint32(h) < uint32(c) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a4 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = h
t:
	if uint32(c) <= uint32(q) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aH)
	r = q + 1
v:
	if uint32(c) <= uint32(r) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	s = r + 1
x:
	if uint32(c) <= uint32(s) {
		goto y
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a9)
	aP = s + 1
z:
	h = aP
	ac = 0
	o = k
	g = aF
	j = aG
	goto c
l:
	v = 25661724
	w = 4
	ah = l0 + 16
	D = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto e
	}
	if uint32(i) < uint32(c) {
		goto A
	}
	U = v
	V = i
	W = w
	X = E
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	n = U
	z = V
	f = W
b:
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	if 0 < f {
		goto B
	}
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+52)) = 0
	ab = aA
	goto m
A:
	L = v
	N = w
	O = i
	P = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	Q = 1
	R = N - Q
	S = P + 4
	y = O + Q
	T = L + Q
	if uint32(N) < 2 {
		U = T
		V = y
		W = R
		X = S
		goto f
	}
	if uint32(y) < uint32(c) {
		L = T
		N = R
		O = y
		P = S
		goto D
	}
	U = T
	V = y
	W = R
	X = S
	goto f
e:
	if uint32(c) <= uint32(i) {
		goto E
	}
	F = v
	G = w
	H = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aS)
	I = 1
	J = G - I
	x = H + I
	K = F + I
	if uint32(G) < 2 {
		n = K
		z = x
		f = J
		goto b
	}
	if uint32(x) < uint32(c) {
		F = K
		G = J
		H = x
		goto F
	}
	n = K
	z = x
	f = J
	goto b
E:
	n = v
	z = i
	f = w
	goto b
B:
	if l == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(f)
	ai = l + 76
	aj = f & 7
	if aj == 0 {
		goto G
	}
	Y = n
	ak = aj
	Z = ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aU)
	aa = 1
	al = Z + aa
	am = Y + aa
	an = ak - aa
	if an != 0 {
		Y = am
		ak = an
		Z = al
		goto H
	}
	ao = am
	ap = al
	aq = f & -8
I:
	if uint32(f) < 8 {
		goto g
	}
	d = ao
	ar = aq + 8
	e = ap
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aV)
	as = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+as))))
	*(*uint8)(unsafe.Add(a, uint32(e+as))) = uint8(aW)
	at = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+at))))
	*(*uint8)(unsafe.Add(a, uint32(e+at))) = uint8(aX)
	au = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(aY)
	av = 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+av))))
	*(*uint8)(unsafe.Add(a, uint32(e+av))) = uint8(aZ)
	aw = 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	*(*uint8)(unsafe.Add(a, uint32(e+aw))) = uint8(a0)
	ax = 6
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax))))
	*(*uint8)(unsafe.Add(a, uint32(e+ax))) = uint8(a1)
	ay = 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay))))
	*(*uint8)(unsafe.Add(a, uint32(e+ay))) = uint8(a2)
	A = 8
	az = ar - A
	if A < az {
		d = d + A
		ar = az
		e = e + A
		goto J
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	ao = n
	ap = ai
	aq = f
	goto I
n:
	aC = C
	aD = 0
	goto o
a:
	if base.B2i32(uint32(h) < uint32(c))|base.B2i32(uint32(u) <= uint32(t)) != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	t = aQ
	goto a
i:
	goto K
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = o
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bc != 0 {
		aQ = g
		goto i
	}
	t = g
	goto a
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = aN
	aQ = aO
	goto i
p:
	if uint32(u) <= uint32(j) {
		goto L
	}
	if uint32(c) <= uint32(h) {
		goto M
	}
	B = j + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if p&63488 != 55296 {
		k = p
		aF = B
		aG = B
		goto r
	}
	if p&56320 != 55296 {
		aN = p
		aO = B
		goto d
	}
	ac = 1
	o = p
	g = B
	goto c
L:
	t = j
	goto a
M:
	t = j
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	q = h + 1
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a5 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a6 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag)+63)))
	a7 = aM + 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+63)) = uint8(a7)
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+aM+76))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aP = s
	goto z
}
func Fn23874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, d, p, ac, ad, ae, h, z, A, e, f, q, c, B, r, i int32
	var af, s, j, ag, C, t, D, E, F, G, H, I, u, J, K, L int32
	var N, O, P, Q, R, ah, ai, aj, ak, al, am, an, S, T, U, v int32
	var ao, w, V, k, x, W, X, ap, l, Y, aq, y, Z, aa, n, g int32
	var o int32
	ab = m.G0
	d = ab - 16
	m.G0 = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	A = z + l2
	*(*int32)(unsafe.Add(a, uint32(d+12))) = A
	if base.B2i32(l2 < 0)^base.B2i32(A < z) != 0 {
		goto d
	}
	if p != 0 {
		goto e
	}
	e = l0 + 84
f:
	if p != 0 {
		goto g
	}
	f = l0 + 4
h:
	if p != 0 {
		goto i
	}
	q = 40
j:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q < c {
		goto k
	}
	S = q - c
	T = f + S&-2
	U = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	v = U << 1
	if v != 0 {
		goto l
	}
	w = U
m:
	V = 1
	k = int32(uint32(S) >> (uint(V) % 32))
	x = (w - l1) << (uint(V) % 32)
	if x != 0 {
		goto n
	}
	l = w
o:
	Y = k + e
	if l != 0 {
		goto p
	}
	y = 0
q:
	if y == l1 {
		n = c
		g = k
		goto b
	}
	Z = y - l1
	if Z == 0 {
		n = c
		g = k
		goto b
	}
	aa = l1 + Y
	base.MemoryCopy(m, l2+aa, aa, Z)
	n = c
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	o = l1 + g
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	o = -1
	goto c
e:
	e = ad
	goto f
g:
	f = ae
	goto h
i:
	q = ac
	goto j
k:
	if 1073741824 <= c {
		goto r
	}
	B = 2
	r = base.I32_div_s(c, B)
	m.StepsLeft = b - 1
	i = Fn21883(m, c<<(uint(B)%32))
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = c << 1
	m.StepsLeft = b - 1
	j = Fn21883(m, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	if base.B2i32(i == 0)|base.B2i32(j == C) == C {
		goto s
	}
	m.StepsLeft = b - 1
	Fn21885(m, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21885(m, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	o = -1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	o = -1
	goto c
a:
	m.StepsLeft = b
	return 0
s:
	t = 1
	D = f + h<<(uint(t)%32)
	E = i + r<<(uint(t)%32)
	F = l1 << (uint(t) % 32)
	G = 0
	H = base.B2i32(F == G)
	if H|H == G {
		goto t
	}
u:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = I - l1
	J = u << 1
	K = 0
	L = base.B2i32(J == K)
	if L|L == K {
		goto v
	}
w:
	P = h + e
	Q = j + r
	if l1 != 0 {
		goto x
	}
y:
	R = 0
	if base.B2i32(u == R)|base.B2i32(l1 == I) == R {
		goto z
	}
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == 1 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = al
	g = r
	goto b
t:
	base.MemoryCopy(m, E, D, F)
	goto u
v:
	N = 1
	O = l1 << (uint(N) % 32)
	base.MemoryCopy(m, E+O+l2<<(uint(N)%32), D+O, J)
	goto w
x:
	base.MemoryCopy(m, Q, P, l1)
	goto y
z:
	base.MemoryCopy(m, l1+Q+l2, l1+P, u)
	goto A
B:
	m.StepsLeft = b - 1
	Fn21885(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21885(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto C
l:
	if v != 0 {
		goto D
	}
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = ao
	goto m
D:
	base.MemoryCopy(m, T, f+h<<1, v)
	goto E
n:
	if x != 0 {
		goto F
	}
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = ap
	goto o
F:
	W = 1
	X = T + l1<<(uint(W)%32)
	base.MemoryCopy(m, X+l2<<(uint(W)%32), X, x)
	goto G
p:
	if l != 0 {
		goto H
	}
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	y = aq
	goto q
H:
	base.MemoryCopy(m, Y, h+e, l)
	goto I
}
func Fn24622(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, B, C, f, D, n, i, o, E, p, F, q, G, d int32
	var H, j, I, g, r, s, J, K, L, t, N, O, u, P, e, Q int32
	var k, R, h, v, w, S, T, U, l, x, y, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq int64
	_, _, _, _, _, _, _ = X, Z, ab, ad, af, ah, aj
	z = m.G0
	b = z - 528
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 57586248
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25677816
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	m.StepsLeft = c - 1
	Fn23061(m, b+200, b - -64)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A&1 != 0 {
		goto b
	}
	f = 57586284
c:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if D == 0 {
		goto d
	}
	n = 0
	i = f + 2
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = n + 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if E != 0 {
		n = o
		i = i + 2
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	m.StepsLeft = c - 1
	Fn23006(m, b+264, b+200, b+56)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 57586288
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25677816
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	m.StepsLeft = c - 1
	Fn23061(m, b+136, b+40)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	t = b + 328
	m.StepsLeft = c - 1
	Fn23002(m, t, b+264, b+136)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 57586298
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	m.StepsLeft = c - 1
	Fn23006(m, b+392, t, b+32)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 57586288
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25677816
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	m.StepsLeft = c - 1
	Fn23061(m, b+72, b+16)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
j:
	l = b + 456
	x = b + 392
	y = b + 72
	m.StepsLeft = c - 1
	Fn23002(m, l, x, y)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 57586302
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	m.StepsLeft = c - 1
	Fn23006(m, l0, l, b+8)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	X = Fn23022(m, l)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Z = Fn23022(m, y)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ab = Fn23022(m, x)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ad = Fn23022(m, b+328)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	af = Fn23022(m, b+136)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ah = Fn23022(m, b+264)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aj = Fn23022(m, b+200)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = b + 528
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
b:
	f = 57586262
	goto c
d:
	p = 0
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = G
	d = b + 136
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	j = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if j == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	g = Fn23271(m, j)
	a = m.M
	c = m.StepsLeft
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	s = r | -32
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto h
k:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(I)
	goto n
l:
	s = r&31 | g<<5
	goto m
i:
	P = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = P
	e = b + 72
	Q = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	k = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if k == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	h = Fn23271(m, k)
	a = m.M
	c = m.StepsLeft
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if h <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	w = v | -32
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 1
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	goto j
o:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(R)
	goto r
p:
	w = v&31 | h<<5
	goto q
}
func Fn24784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Q, c, R, S, T, e, U, d, u, V, B, C, i, v, j int32
	var W, X, Y, D, k, Z, aa, l, ab, ac, ad, ae, af, p, ag, ah int32
	var ai, aj, ak, g, n, al, q, E, am, F, an, r, ao, ap, w, aq int32
	var x, G, H, ar, I, as, s, at, au, av, aw, y, J, f, h, ax int32
	var ay, az, K, L, aA, aB, aC, aD, z, N, O, aE, A, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, P int32
	var o int64
	var aV, aW float64
	_, _, _, _, _, _ = ao, at, ax, aM, aR, aT
	t = 0
	Q = m.G0
	c = Q - 256
	m.G0 = c
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if R == t {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn23016(m, c+192, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 25386908
	d = c + 112
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 57577716
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(u)
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if B < 0 {
		goto i
	}
	C = B >> 5
j:
	if C <= 0 {
		z = t
		goto d
	}
	i = 0
	v = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	m.StepsLeft = b - 1
	j = Fn23837(m, c+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn24760(m, X, e, c+180, float64(10), l6, l7, j)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = c + 12
	m.StepsLeft = b - 1
	k = Fn23847(m, j, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l5 == 0 {
		g = i
		n = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aa != 0 {
		q = i
		E = k
		goto l
	}
	if i != 0 {
		p = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	l = Fn24570(m, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ac {
		goto m
	}
	if l != 0 {
		p = l
		goto e
	}
	g = 0
	n = k
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if al == 0 {
		f = g
		h = v
		goto c
	}
	q = g
	E = n
l:
	m.StepsLeft = b - 1
	Fn24223(m, d, base.I32_extend8_s(E), 0, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+184))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F + an
	r = 0
	m.StepsLeft = b - 1
	ao = Fn23019(m, e, r, F, r, r, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = v + 1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if x < 0 {
		goto n
	}
	G = x >> 5
o:
	if G <= 0 {
		f = q
		h = w
		goto c
	}
	H = x
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H&2 != 0 {
		goto q
	}
	I = ar
r:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if as != 32 {
		f = q
		h = w
		goto c
	}
	s = 0
	m.StepsLeft = b - 1
	at = Fn23019(m, e, s, 1, s, s, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if y < 0 {
		goto s
	}
	J = y >> 5
t:
	if 0 < J {
		H = y
		goto p
	}
	f = q
	h = w
c:
	m.StepsLeft = b - 1
	ax = Fn23844(m, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if K < 0 {
		goto u
	}
	L = K >> 5
v:
	if 0 < L {
		goto w
	}
f:
	if f == 0 {
		z = h
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = h
d:
	N = 0
	O = N - z
	aE = m.G0
	A = aE - 16
	m.G0 = A
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == N {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aH = Fn22167(m, aG, O, c+120)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	aJ = Fn22167(m, aI, O, c+144)
	a = m.M
	b = m.StepsLeft
	if (aH|aJ)&255 != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aM = Fn22167(m, aK, aL, A+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = A + 16
	m.StepsLeft = b - 1
	aV = Fn24204(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	m.StepsLeft = b - 1
	aW = m.T0[aP].(func(*base.Module, int32, float64, float64) float64)(m, l0, aV, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn23850(m, l8, aW)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn24180(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn23022(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = 1
x:
	m.G0 = c + 256
	m.StepsLeft = b
	return P
h:
	m.StepsLeft = b - 1
	S = Fn24772(m, l0, l1, l2, l3, float64(0), l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		P = S
		goto x
	}
a:
	m.StepsLeft = b
	return 0
i:
	C = V
	goto j
e:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, p, e, j, c+180)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn23847(m, j, c+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = p
	n = aj
	goto b
m:
	if l == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	n = k
	goto b
y:
	g = 0
	n = k
	goto b
n:
	G = aq
	goto o
q:
	I = e + 6
	goto r
s:
	J = aw
	goto t
u:
	L = az
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aA != 0 {
		i = f
		v = h
		goto k
	}
	goto f
	goto f
}
func Fn24867(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, i, c, bu, X, f, d, bv, Y, bw, bx, v, k, w, Z, by int32
	var bz, x, y, bA, l, aa, ab, z, ac, ad, ae, af, ag, ah, e, A int32
	var ai, bB, aj, B, ak, al, j, am, C, an, ao, bC, bD, D, E, bE int32
	var n, ap, aq, F, ar, as, at, au, av, aw, o, ax, bF, bG, ay, az int32
	var G, aA, bH, bI, aB, H, p, aC, aD, q, aE, aF, aG, I, aH, g int32
	var aI, aJ, bJ, aK, aL, aM, aN, aO, J, bK, aP, aQ, bL, bM, bN, bO int32
	var aR, aS, aT, aU, K, aV, L, aW, bP, bQ, N, bR, aX, aY, bS, bT int32
	var bU, bV, O, bW, bX, aZ, P, r, s, a0, a1, a2, Q, a3, a4, a5 int32
	var h, a6, a7, bY, a8, a9, ba, bb, bc, R, bZ, bd, be, b0, b1, b2 int32
	var b3, b4, bf, bg, b5, bh, bi, S, T, t, b6, bj, b7, b8, b9, u int32
	var ca, bk, cb, cc, cd int32
	var bl, U, V, bm, bn, bo, bp, bq, br int64
	var bs, bt float64
	_, _, _, _, _, _, _ = bw, bL, bN, bS, bU, b0, b2
	W = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if X < W {
		goto f
	}
	f = X >> 5
g:
	d = l0 + 16
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bv == 0 {
		goto h
	}
	v = -1
	k = f >> 31 & f
	w = f - k
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if Z&1 != 0 {
		e = v
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	if by == 0 {
		e = v
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = base.I32_extend16_s(Z)
	if x&2 != 0 {
		goto i
	}
	y = bz
j:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x < 0 {
		goto k
	}
	l = x >> 5
l:
	if k < l {
		goto m
	}
	aa = l
n:
	ab = 0
	if ab <= k {
		goto o
	}
	z = ab
p:
	ac = l - z
	if w < ac {
		goto q
	}
	ad = ac
r:
	ae = 0
	if ae <= w {
		goto s
	}
	af = ae
t:
	m.StepsLeft = b - 1
	ag = Fn23269(m, y+z<<1, af, 57596522, v)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto u
	}
	ah = -1
v:
	e = ah
b:
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ai = A >> 5
	if e < 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A < 0 {
		goto x
	}
	B = ai
y:
	if e < B {
		goto z
	}
	ak = B
A:
	al = aj
	j = ak
B:
	if A < 0 {
		goto C
	}
	am = ai
D:
	C = am - j
	an = -1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ao&1 != 0 {
		o = an
		goto c
	}
	bC = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	if bC == 0 {
		o = an
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = base.I32_extend16_s(ao)
	if D&2 != 0 {
		goto E
	}
	E = bD
F:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < 0 {
		goto G
	}
	n = D >> 5
H:
	if j < n {
		goto I
	}
	ap = n
J:
	aq = 0
	if aq <= j {
		goto K
	}
	F = aq
L:
	ar = n - F
	if C < ar {
		goto M
	}
	as = ar
N:
	at = 0
	if at <= C {
		goto O
	}
	au = at
P:
	m.StepsLeft = b - 1
	av = Fn23269(m, E+F<<1, au, 57596528, -1)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto Q
	}
	aw = -1
R:
	o = aw
c:
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if ay < 0 {
		goto S
	}
	az = ay >> 5
T:
	if o < az-1 {
		goto U
	}
V:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aS == aR {
		goto W
	}
	bl = base.I64_extend_i32_u(aS)
	if aT&1 != 0 {
		goto X
	}
	U = 1
Y:
	aU = int32(uint32(aT) >> 1)
	if aU != 0 {
		goto Z
	}
	bq = U
aa:
	br = bq
ab:
	bs = base.F64_convert_i64_u(br)
	L = 0
	if base.B2i32(base.F64_ge(l1, float64(0)) == L)|base.B2i32(base.F64_lt(l1, float64(1)) == L) == L {
		goto ac
	}
	bt = base.F64_div(l1, bs)
ad:
	if ax < aR {
		goto ae
	}
	aW = ax >> 5
af:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn24880(m, c, bP, base.I32_trunc_sat_f64_s(bt), l5)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	N = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aX < N {
		goto ag
	}
	aY = aX >> 5
ah:
	m.StepsLeft = b - 1
	bS = Fn23058(m, l2, l3, N, c, N, aY)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bU = Fn23022(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 0 < e {
		goto ai
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bf < 0 {
		goto ak
	}
	bg = bf >> 5
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bh < 0 {
		goto am
	}
	bi = bh >> 5
an:
	S = aW + bg - bi
	T = e
ao:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t != 0 {
		goto ap
	}
aq:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u != 0 {
		goto ar
	}
as:
	m.G0 = c - -64
	m.StepsLeft = b
	return
f:
	f = bu
	goto g
h:
	Y = 0
	m.StepsLeft = b - 1
	bw = Fn23058(m, l2, l3, Y, d, Y, f)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		S = W
		T = f
		goto ao
	}
a:
	m.StepsLeft = b
	return
i:
	y = l0 + 22
	goto j
k:
	l = bA
	goto l
m:
	aa = k
	goto n
o:
	z = aa
	goto p
q:
	ad = w
	goto r
s:
	af = ad
	goto t
u:
	ah = (ag - y) >> 1
	goto v
w:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = bB
	j = 0
	goto B
x:
	B = aj
	goto y
z:
	ak = e
	goto A
C:
	am = al
	goto D
E:
	E = l0 + 22
	goto F
G:
	n = bE
	goto H
I:
	ap = j
	goto J
K:
	F = ap
	goto L
M:
	as = C
	goto N
O:
	au = as
	goto P
Q:
	aw = (av - E) >> 1
	goto R
S:
	az = bG
	goto T
U:
	G = o + 2
	aA = 2147483647
	bH = m.G0
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = base.I32_extend16_s(aB)
	if H < 0 {
		goto at
	}
	p = H >> 5
au:
	if G < p {
		goto av
	}
	aC = p
aw:
	aD = 0
	if aD <= G {
		goto ax
	}
	q = aD
ay:
	if aB&17 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	aI = i + -60
	aJ = d + q<<1 + 6
aB:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(bJ)
	aK = 0
	aM = aK
	aN = aK
	aO = aJ
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(bH-16)+12)) = aO
	J = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aP < J {
		goto aD
	}
	aQ = aP >> 5
aE:
	m.StepsLeft = b - 1
	bL = Fn23058(m, l2, l3, J, c, J, aQ)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bN = Fn23022(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto V
at:
	p = bI
	goto au
av:
	aC = G
	goto aw
ax:
	q = aC
	goto ay
aF:
	if uint32(g) <= 1023 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aL = 65512
aH:
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aL)
	aM = g
	aN = I
	aO = I
	goto aC
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	aG = i + -60
	I = aF + q<<1
	aH = p - q
	if aA < aH {
		goto aI
	}
	g = aH
aJ:
	if 0 <= g {
		goto aF
	}
	aI = aG
	aJ = I
	goto aB
az:
	if H&2 != 0 {
		goto aK
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aE != 0 {
		aF = aE
		goto d
	}
	goto aA
aK:
	aF = l0 + 22
	goto d
aI:
	g = aA
	goto aJ
aG:
	aL = g<<5 | 8
	goto aH
aD:
	aQ = bK
	goto aE
W:
	br = 0
	goto ab
X:
	U = bl
	goto Y
Z:
	K = aU
	V = bl
	bm = U
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = V * V
	if K&1 != 0 {
		goto aM
	}
	bo = 1
aN:
	bp = bo * bm
	aV = int32(uint32(K)>>1) & 32767
	if aV != 0 {
		K = aV
		V = bn
		bm = bp
		goto aL
	}
	bq = bp
	goto aa
aM:
	bo = bn
	goto aN
ac:
	bt = base.F64_floor(base.F64_add(base.F64_mul(l1, bs), float64(0.5)))
	goto ad
ae:
	aW = bF
	goto af
ag:
	aY = bR
	goto ah
ai:
	O = 0
	bW = m.G0
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	P = base.I32_extend16_s(aZ)
	if P < O {
		goto aO
	}
	r = P >> 5
aP:
	if O < r {
		goto aQ
	}
	s = r
aR:
	if aZ&17 == 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	a6 = i + -60
	a7 = d + s<<1 + 6
aU:
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(bY)
	a8 = 0
	ba = a8
	bb = a8
	bc = a7
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(bW-16)+12)) = bc
	R = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if bd < R {
		goto aW
	}
	be = bd >> 5
aX:
	m.StepsLeft = b - 1
	b0 = Fn23058(m, l2, l3, R, c, R, be)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b2 = Fn23022(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto aj
aO:
	r = bX
	goto aP
aQ:
	s = O
	goto aR
aY:
	if uint32(h) <= 1023 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	a9 = 65512
a0:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(a9)
	ba = h
	bb = Q
	bc = Q
	goto aV
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	a2 = i + -60
	Q = a1 + s<<1
	a3 = r - s
	if e < a3 {
		goto a1
	}
	a4 = a3
a2:
	a5 = 0
	if a5 <= e {
		goto a3
	}
	h = a5
a4:
	if 0 <= h {
		goto aY
	}
	a6 = a2
	a7 = Q
	goto aU
aS:
	if P&2 != 0 {
		goto a5
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a0 != 0 {
		a1 = a0
		goto e
	}
	goto aT
a5:
	a1 = l0 + 22
	goto e
a1:
	a4 = e
	goto a2
a3:
	h = a4
	goto a4
aZ:
	a9 = h<<5 | 8
	goto a0
aW:
	be = bZ
	goto aX
ak:
	bg = b4
	goto al
am:
	bi = b5
	goto an
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if T < b6 {
		goto a6
	}
	bj = 0
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, t, l1, l2, l3-bj, l4, l5)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aq
a6:
	bj = S
	goto a7
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T < ca {
		goto a8
	}
	bk = 0
a9:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, u, l1, l2, l3-bk, l4, l5)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto as
a8:
	bk = S
	goto a9
}
func Fn25069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, av, aw, B, C, D, E, ax, F, G, ay, H, i, j, I int32
	var J, az, K, aA, aB, aC, aD, k, aE, aF, aG, aH, aI, L, l, aJ int32
	var aK, aL, aM, aN, N, O, g, aO, n, o, aP, p, P, d, Q, R int32
	var S, h, e, q, aQ, r, aR, aS, aT, aU, T, s, aV, aW, aX, aY int32
	var U, V, W, aZ, t, X, u, Y, Z, aa, a0, v, ab, w, f, a1 int32
	var a2, a3, ac, ad, ae, af, a4, ag, ah, a5, a6, a7, x, a8, a9, ba int32
	var bb, ai, aj, ak, bc, y, al, z, am, an, ao, bd, A, be, bf, ap int32
	var aq, bg, ar, as, bh, bi, at, bj int32
	_, _, _, _, _ = aF, a5, a9, be, bh
	au = m.G0
	c = au - 128
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < av {
		goto b
	}
	if 9 <= l4 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < 0 {
		goto h
	}
	C = B >> 5
i:
	if 3 <= C {
		goto j
	}
	D = 0
	E = 2147483647
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if F&2 != 0 {
		goto k
	}
	G = ax
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = base.I32_extend16_s(F)
	if H < 0 {
		goto m
	}
	i = H >> 5
n:
	if D < i {
		goto o
	}
	j = i
p:
	I = i - j
	if E < I {
		goto q
	}
	J = I
r:
	m.StepsLeft = b - 1
	az = Fn23280(m, G+j<<1, J)
	a = m.M
	b = m.StepsLeft
	if az <= 1 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	if L < aI {
		goto b
	}
t:
	l = c + 76
	m.StepsLeft = b - 1
	Fn22780(m, l, 14426, 14265, 0, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aK {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 14264
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aL {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = 14264
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if N < 0 {
		goto u
	}
	O = N >> 5
v:
	if O <= 0 {
		goto d
	}
	g = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto x
	}
	o = n >> 5
y:
	if uint32(o) <= uint32(g) {
		h = 65535
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto z
	}
	p = aP
A:
	P = p + g<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if d&63488 != 55296 {
		h = d
		goto c
	}
	if d&1024 == 0 {
		goto B
	}
	if g <= 0 {
		h = d
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(P-2))))
	if S&64512 != 55296 {
		h = d
		goto c
	}
	h = d + S<<10 - 56613888
c:
	e = h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	m.StepsLeft = b - 1
	q = Fn23016(m, c+4, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	if base.B2i32(l1 == r)|base.B2i32(g == r) == r {
		goto D
	}
E:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn22796(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if uint32(e) < 65536 {
		goto F
	}
	T = 2
G:
	s = 0
	m.StepsLeft = b - 1
	aV = Fn23019(m, q, g, T, s, s, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25069(m, aV, l1, c+72, l3, l4+1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aY {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+72))
	V = c + 68
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	t = W * 12
	X = W
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = X + 1
	if aZ <= u {
		v = 0
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(U)))
	Z = 12
	aa = t + Z
	a0 = *(*int32)(unsafe.Add(a, uint32(Y+t+Z)))
	if a0 < 0 {
		t = aa
		X = u
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	v = aa + Y
I:
	if v == 0 {
		goto f
	}
	ab = v
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	f = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if f == 0 {
		goto K
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	if uint32(e) <= 65535 {
		goto L
	}
	if 1114111 < uint32(e) {
		goto M
	}
	a3 = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a3)
	ac = e&1023 | -9216
	ad = 8
	ae = 66
N:
	*(*uint16)(unsafe.Add(a, uint32(f+ad))) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ae)
M:
	af = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if ag < af {
		goto O
	}
	ah = ag >> 5
P:
	m.StepsLeft = b - 1
	a5 = Fn23060(m, f, w, af, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	x = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if x != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn22789(m, a7, x, f, l3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = c + 68
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	y = ak * 12
	al = ak
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = al + 1
	if bc <= z {
		A = 0
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(ai)))
	an = 12
	ao = y + an
	bd = *(*int32)(unsafe.Add(a, uint32(am+y+an)))
	if bd < 0 {
		y = ao
		al = z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	A = ao + am
T:
	if A != 0 {
		ab = A
		goto J
	}
f:
	m.StepsLeft = b - 1
	be = Fn23022(m, q)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if uint32(e) < 65536 {
		goto U
	}
	ap = 2
V:
	aq = ap + g
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ar < 0 {
		goto W
	}
	as = ar >> 5
X:
	if aq < as {
		g = aq
		goto w
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if at == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn22782(m, at)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	goto b
h:
	C = aw
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto t
k:
	G = l0 + 6
	goto l
m:
	i = ay
	goto n
o:
	j = D
	goto p
q:
	J = E
	goto r
s:
	m.StepsLeft = b - 1
	K = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aB = Fn23016(m, K, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	k = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if k != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn22789(m, aD, k, aB, l3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
Y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
Z:
	m.StepsLeft = b - 1
	aF = Fn23016(m, k, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto aa
u:
	O = aN
	goto v
ab:
	m.StepsLeft = b - 1
	bh = Fn23022(m, q)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto d
e:
	goto ab
x:
	o = aO
	goto y
z:
	p = l0 + 6
	goto A
B:
	Q = g + 1
	if Q == o {
		h = d
		goto c
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p+Q<<1))))
	if R&64512 != 56320 {
		h = d
		goto c
	}
	e = d<<10 + R - 56613888
	goto C
D:
	m.StepsLeft = b - 1
	aR = Fn22073(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto f
	}
	goto E
F:
	T = 1
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
L:
	ac = e
	ad = 6
	ae = 34
	goto N
O:
	ah = a4
	goto P
Q:
	m.StepsLeft = b - 1
	a9 = Fn23016(m, x, f)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto R
U:
	ap = 1
	goto V
W:
	as = bg
	goto X
}
func Fn25093(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, g, r, T, U, V, s, W, X, Y, t, Z, aa, ab int32
	var u, v, h, w, x, ac, y, ad, ae, af, ag, i, z, ah, A, ai int32
	var B, C, D, j, E, F, aj, G, ak, al, am, an, k, H, ao, I int32
	var ap, aq, ar, as, J, at, K, au, f, L, N, l, av, aw, ax, O int32
	var ay, az, aA, n, aB, aC, aD, P, aE, aF, aG, Q, aH, aI, aJ, o int32
	var aK, aL, aM, p, aN, aO, aP, d, R, S, aQ, aR, aS int32
	_ = aq
	e = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if e != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	if f != 0 {
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+572))
	if O != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+572)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+576))
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+576)) = 0
	P = *(*int32)(unsafe.Add(b, uint32(l0)+580))
	if P != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+580)) = 0
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+584))
	if Q != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+584)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+596))
	if o != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+596)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+672))
	if p != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(b, uint32(l0)+672)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+600))
	if d != 0 {
		goto s
	}
t:
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	if q != 0 {
		goto u
	}
	K = e
v:
	m.StepsLeft = a - 1
	Fn21885(m, K)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+352)) = 0
	goto d
u:
	c = q
	g = e + 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if r != 0 {
		goto x
	}
y:
	s = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if s != 0 {
		goto z
	}
A:
	t = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if t != 0 {
		goto B
	}
C:
	u = *(*int32)(unsafe.Add(b, uint32(c)+108))
	if u != 0 {
		goto D
	}
E:
	B = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if B != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	aq = Fn23022(m, c+4)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	if J != 0 {
		c = J
		g = g + 4
		goto w
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	K = at
	goto v
x:
	m.StepsLeft = a - 1
	T = Fn24858(m, r)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto y
	}
a:
	m.StepsLeft = a
	return
z:
	m.StepsLeft = a - 1
	W = Fn24858(m, s)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Z = Fn24858(m, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto C
D:
	v = *(*int32)(unsafe.Add(b, uint32(c)+112))
	if v != 0 {
		goto H
	}
	A = u
I:
	m.StepsLeft = a - 1
	Fn21885(m, A)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto E
H:
	h = 0
	w = v
	x = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+108))
	y = *(*int32)(unsafe.Add(b, uint32(ac+h)))
	if y != 0 {
		goto K
	}
	i = w
L:
	z = x + 1
	if uint32(z) < uint32(i) {
		h = h + 4
		w = i
		x = z
		goto J
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+108))
	A = ah
	goto I
K:
	m.StepsLeft = a - 1
	ad = Fn24858(m, y)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, ad)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+112))
	i = ag
	goto L
F:
	C = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if C != 0 {
		goto M
	}
	I = B
N:
	m.StepsLeft = a - 1
	Fn21885(m, I)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto G
M:
	D = 0
	j = D
	E = C
	F = D
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+68))
	G = *(*int32)(unsafe.Add(b, uint32(aj+j)))
	if G != 0 {
		goto P
	}
	k = E
Q:
	H = F + 1
	if uint32(H) < uint32(k) {
		j = j + 4
		E = k
		F = H
		goto O
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+68))
	I = ao
	goto N
P:
	m.StepsLeft = a - 1
	ak = Fn24858(m, G)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(c)+72))
	k = an
	goto Q
e:
	L = f - 4
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		goto R
	}
S:
	m.StepsLeft = a - 1
	Fn23075(m, L)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+356)) = 0
	goto f
R:
	l = N<<6 + f + -64
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	av = Fn23022(m, l)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if f != av {
		l = l + -64
		goto T
	}
	goto S
g:
	m.StepsLeft = a - 1
	ay = Fn25183(m, O)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, ay)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
i:
	aB = *(*int32)(unsafe.Add(b, uint32(n)))
	aC = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	m.StepsLeft = a - 1
	m.T0[aC].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	aE = Fn24858(m, P)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, aE)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	aH = Fn24858(m, Q)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, aH)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto n
o:
	aK = *(*int32)(unsafe.Add(b, uint32(o)))
	aL = *(*int32)(unsafe.Add(b, uint32(aK)+4))
	m.StepsLeft = a - 1
	m.T0[aL].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto p
q:
	aN = *(*int32)(unsafe.Add(b, uint32(p)))
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+4))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
s:
	R = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if R == 0 {
		goto b
	}
	S = R - 1
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	if S != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(d)))
	aR = *(*int32)(unsafe.Add(b, uint32(aQ)+4))
	m.StepsLeft = a - 1
	m.T0[aR].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+600)) = 0
	goto t
}
func Fn25327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bU, aH, aI, c, g, bV, X, Y, bW, Z, aJ, h, aK, aL, aM, w int32
	var i, aa, bX, ab, aN, bY, aO, ac, I, aP, bZ, ad, ae, b0, af, aQ int32
	var j, aR, aS, aT, x, aU, J, k, b1, aV, aW, b2, ag, ah, b3, ai int32
	var aX, l, aY, aZ, a0, y, u, aj, b4, ak, a1, b5, a2, a3, a4, al int32
	var z, am, a5, b6, an, ao, b7, ap, a6, n, a7, a8, a9, A, ba, K int32
	var o, b8, bb, bc, b9, aq, ar, ca, as, bd, p, be, bf, bg, B, v int32
	var at, cb, au, bh, bi, bj, cc, bk, bl, F, G, L, N, P, cd, Q int32
	var bm, av, aw, ce, bn, ax, bo, H, bp, R, cf, bq, br, O, f, cg int32
	var bs, bt, ch, ay, az, ci, aA, bu, q, bv, bw, bx, C, d, by, cj int32
	var bz, ck, cl, cm, S, bA, cn, co, bB, r, cp, bC, bD, cq, aB, aC int32
	var cr, aD, bE, s, bF, bG, bH, D, e, bI, cs, bJ, ct, cu, cv, T int32
	var bK, cw, cx, bL, cy, aE, aF, cz, aG, bM, t, bN, bO, bP, E, bQ int32
	var U, V, cA, bR, bS, bT, W int32
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aH < 0 {
		goto s
	}
	aI = aH >> 5
t:
	if 0 < aI {
		goto u
	}
	bT = l2
v:
	W = bT - l2
k:
	m.StepsLeft = b
	return W
s:
	aI = bU
	goto t
u:
	c = l2
	g = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if X < 0 {
		goto x
	}
	Y = X >> 5
y:
	if uint32(Y) <= uint32(g) {
		w = 65535
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X&2 != 0 {
		goto z
	}
	Z = bW
A:
	aJ = Z + g<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if h&63488 != 55296 {
		w = h
		goto a
	}
	if h&1024 == 0 {
		goto B
	}
	if g <= 0 {
		w = h
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ-2))))
	if aM&64512 != 55296 {
		w = h
		goto a
	}
	w = h + aM<<10 - 56613888
a:
	i = w
C:
	aa = 0
	if i < aa {
		ab = aa
		goto o
	}
	if uint32(i) <= 255 {
		goto D
	}
	if 27 < uint32(i-8206) {
		ab = aa
		goto o
	}
	ab = base.B2i32(uint32(i-8232) < 4294967272)
o:
	aN = ab
E:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aO < 0 {
		goto F
	}
	ac = aO >> 5
G:
	if uint32(i) < 65536 {
		goto H
	}
	I = 2
I:
	if aN != 0 {
		goto J
	}
	bL = -1
	if ac <= c {
		W = bL
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aE < 0 {
		goto K
	}
	aF = aE >> 5
L:
	if uint32(aF) <= uint32(c) {
		E = 65535
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aE&2 != 0 {
		goto M
	}
	aG = cz
N:
	bM = aG + c<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if t&63488 != 55296 {
		E = t
		goto b
	}
	if t&1024 == 0 {
		goto O
	}
	if c <= 0 {
		E = t
		goto b
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bM-2))))
	if bP&64512 != 55296 {
		E = t
		goto b
	}
	E = t + bP<<10 - 56613888
b:
	bQ = E
P:
	if bQ != i {
		W = bL
		goto k
	}
	U = I + g
	V = I + c
p:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bR < 0 {
		goto Q
	}
	bS = bR >> 5
R:
	if U < bS {
		c = V
		g = U
		goto w
	}
	bT = V
	goto v
x:
	Y = bV
	goto y
z:
	Z = l0 + 6
	goto A
B:
	aK = g + 1
	if aK == Y {
		w = h
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(Z+aK<<1))))
	if aL&64512 != 56320 {
		w = h
		goto a
	}
	i = h<<10 + aL - 56613888
	goto C
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[128]))))
	aN = int32(uint32(bX)>>2) & 1
	goto E
F:
	ac = bY
	goto G
H:
	I = 1
	goto I
J:
	aP = 0
	if ac <= c {
		L = c
		N = g
		P = aP
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ad < 0 {
		goto S
	}
	ae = ad >> 5
T:
	if uint32(ae) <= uint32(c) {
		x = 65535
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad&2 != 0 {
		goto U
	}
	af = b0
V:
	aQ = af + c<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if j&63488 != 55296 {
		x = j
		goto c
	}
	if j&1024 == 0 {
		goto W
	}
	if c <= 0 {
		x = j
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aQ-2))))
	if aT&64512 != 55296 {
		x = j
		goto c
	}
	x = j + aT<<10 - 56613888
c:
	aU = x
X:
	if aU != i {
		L = c
		N = g
		P = aP
		goto l
	}
	J = I + c
	k = I + g
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aV < 0 {
		goto Y
	}
	aW = aV >> 5
Z:
	if k == aW {
		F = J
		G = k
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ag < 0 {
		goto aa
	}
	ah = ag >> 5
ab:
	if uint32(ah) <= uint32(k) {
		y = 65535
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag&2 != 0 {
		goto ac
	}
	ai = b3
ad:
	aX = ai + k<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if l&63488 != 55296 {
		y = l
		goto e
	}
	if l&1024 == 0 {
		goto ae
	}
	if k <= 0 {
		y = l
		goto e
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aX-2))))
	if a0&64512 != 55296 {
		y = l
		goto e
	}
	y = l + a0<<10 - 56613888
e:
	u = y
af:
	aj = 0
	if u < aj {
		ak = aj
		goto q
	}
	if uint32(u) <= 255 {
		goto ag
	}
	if 27 < uint32(u-8206) {
		ak = aj
		goto q
	}
	ak = base.B2i32(uint32(u-8232) < 4294967272)
q:
	a1 = ak
ah:
	if a1 == 0 {
		F = J
		G = k
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a2 < 0 {
		goto ai
	}
	a3 = a2 >> 5
aj:
	if a3 <= J {
		F = J
		G = k
		goto d
	}
	if uint32(u) < 65536 {
		goto ak
	}
	a4 = 2
al:
	al = a4
	z = J
	am = k
	a5 = u
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if an < 0 {
		goto an
	}
	ao = an >> 5
ao:
	if uint32(ao) <= uint32(z) {
		A = 65535
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if an&2 != 0 {
		goto ap
	}
	ap = b7
aq:
	a6 = ap + z<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if n&63488 != 55296 {
		A = n
		goto f
	}
	if n&1024 == 0 {
		goto ar
	}
	if z <= 0 {
		A = n
		goto f
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if a9&64512 != 55296 {
		A = n
		goto f
	}
	A = n + a9<<10 - 56613888
f:
	ba = A
as:
	if ba != a5 {
		F = z
		G = am
		goto d
	}
	K = al + z
	o = al + am
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bb < 0 {
		goto at
	}
	bc = bb >> 5
au:
	if o == bc {
		F = K
		G = o
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aq < 0 {
		goto av
	}
	ar = aq >> 5
aw:
	if uint32(ar) <= uint32(o) {
		B = 65535
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq&2 != 0 {
		goto ax
	}
	as = ca
ay:
	bd = as + o<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if p&63488 != 55296 {
		B = p
		goto g
	}
	if p&1024 == 0 {
		goto az
	}
	if o <= 0 {
		B = p
		goto g
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bd-2))))
	if bg&64512 != 55296 {
		B = p
		goto g
	}
	B = p + bg<<10 - 56613888
g:
	v = B
aA:
	at = 0
	if v < at {
		au = at
		goto r
	}
	if uint32(v) <= 255 {
		goto aB
	}
	if 27 < uint32(v-8206) {
		au = at
		goto r
	}
	au = base.B2i32(uint32(v-8232) < 4294967272)
r:
	bh = au
aC:
	if bh == 0 {
		F = K
		G = o
		goto d
	}
	bi = 1
	if uint32(v) < 65536 {
		goto aD
	}
	bj = 2
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bk < 0 {
		goto aF
	}
	bl = bk >> 5
aG:
	if K < bl {
		al = bj
		z = K
		am = o
		a5 = v
		goto am
	}
	L = K
	N = o
	P = bi
l:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q&2 != 0 {
		goto aH
	}
	bm = cd
aI:
	if Q&17 != 0 {
		goto aJ
	}
	av = bm
aK:
	aw = av + N<<1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q < 0 {
		goto aL
	}
	bn = Q >> 5
aM:
	ax = bn - N
	if ax <= 0 {
		O = aw
		goto j
	}
	bo = 1
	H = aw
	bp = ax + bo
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if 256 <= uint32(R) {
		goto aO
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[128]))))
	if cf&4 == 0 {
		O = H
		goto j
	}
aP:
	bq = 1
	br = bp - bq
	if bq < br {
		H = H + 2
		bp = br
		goto aN
	}
	O = aw + ax<<(uint(bo)%32)
j:
	f = L
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bs < 0 {
		goto aR
	}
	bt = bs >> 5
aS:
	if f < bt {
		goto aT
	}
aU:
	bB = -1
	if (P^bB)&base.B2i32(L == f) != 0 {
		W = bB
		goto k
	}
	r = (O - av) >> 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bC < 0 {
		goto aW
	}
	bD = bC >> 5
aX:
	if bD <= r {
		U = r
		V = f
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aB < 0 {
		goto aY
	}
	aC = aB >> 5
aZ:
	if uint32(aC) <= uint32(r) {
		D = 65535
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB&2 != 0 {
		goto a0
	}
	aD = cr
a1:
	bE = aD + r<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if s&63488 != 55296 {
		D = s
		goto h
	}
	if s&1024 == 0 {
		goto a2
	}
	if r <= 0 {
		D = s
		goto h
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bE-2))))
	if bH&64512 != 55296 {
		D = s
		goto h
	}
	D = s + bH<<10 - 56613888
h:
	e = D
a3:
	if uint32(e) < 65536 {
		goto a4
	}
	bI = 2
a5:
	if uint32(e) <= 55295 {
		goto a6
	}
	if uint32(e) <= 65535 {
		goto a7
	}
	if 1114111 < uint32(e) {
		T = 5364
		goto m
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[129]))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+cu<<1)+uint32(_consts[130]))))
	T = e&31 + cv<<2
m:
	bK = 1
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(bK)%32))+uint32(_consts[130]))))
	cx = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[131])))
	if cx&bK != 0 {
		r = bI + r
		goto aV
	}
	U = r
	V = f
	goto p
S:
	ae = bZ
	goto T
U:
	af = l1 + 6
	goto V
W:
	aR = c + 1
	if aR == ae {
		x = j
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(af+aR<<1))))
	if aS&64512 != 56320 {
		x = j
		goto c
	}
	aU = j<<10 + aS - 56613888
	goto X
d:
	L = F
	N = G
	P = 1
	goto l
Y:
	aW = b1
	goto Z
aa:
	ah = b2
	goto ab
ac:
	ai = l0 + 6
	goto ad
ae:
	aY = k + 1
	if aY == ah {
		y = l
		goto e
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aY<<1))))
	if aZ&64512 != 56320 {
		y = l
		goto e
	}
	u = l<<10 + aZ - 56613888
	goto af
ag:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[128]))))
	a1 = int32(uint32(b4)>>2) & 1
	goto ah
ai:
	a3 = b5
	goto aj
ak:
	a4 = 1
	goto al
an:
	ao = b6
	goto ao
ap:
	ap = l1 + 6
	goto aq
ar:
	a7 = z + 1
	if a7 == ao {
		A = n
		goto f
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+a7<<1))))
	if a8&64512 != 56320 {
		A = n
		goto f
	}
	ba = n<<10 + a8 - 56613888
	goto as
at:
	bc = b8
	goto au
av:
	ar = b9
	goto aw
ax:
	as = l0 + 6
	goto ay
az:
	be = o + 1
	if be == ar {
		B = p
		goto g
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(as+be<<1))))
	if bf&64512 != 56320 {
		B = p
		goto g
	}
	v = p<<10 + bf - 56613888
	goto aA
aB:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[128]))))
	bh = int32(uint32(cb)>>2) & 1
	goto aC
aD:
	bj = bi
	goto aE
aF:
	bl = cc
	goto aG
aH:
	bm = l0 + 6
	goto aI
aJ:
	av = 0
	goto aK
aL:
	bn = ce
	goto aM
aO:
	if uint32((R-8234)&65535) < 65508 {
		O = H
		goto j
	}
	if 24 <= uint32((R-8208)&65535) {
		goto aP
	}
	O = H
	goto j
aR:
	bt = cg
	goto aS
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ay < 0 {
		goto a8
	}
	az = ay >> 5
a9:
	if uint32(az) <= uint32(f) {
		C = 65535
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ay&2 != 0 {
		goto ba
	}
	aA = ci
bb:
	bu = aA + f<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if q&63488 != 55296 {
		C = q
		goto i
	}
	if q&1024 == 0 {
		goto bc
	}
	if f <= 0 {
		C = q
		goto i
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bu-2))))
	if bx&64512 != 55296 {
		C = q
		goto i
	}
	C = q + bx<<10 - 56613888
i:
	d = C
bd:
	if uint32(d) < 65536 {
		goto be
	}
	by = 2
bf:
	if uint32(d) <= 55295 {
		goto bg
	}
	if uint32(d) <= 65535 {
		goto bh
	}
	if 1114111 < uint32(d) {
		S = 5364
		goto n
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[129]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cl<<1)+uint32(_consts[130]))))
	S = d&31 + cm<<2
n:
	bA = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(bA)%32))+uint32(_consts[130]))))
	co = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[131])))
	if co&bA != 0 {
		f = by + f
		goto aQ
	}
	goto aU
a8:
	az = ch
	goto a9
ba:
	aA = l1 + 6
	goto bb
bc:
	bv = f + 1
	if bv == az {
		C = q
		goto i
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aA+bv<<1))))
	if bw&64512 != 56320 {
		C = q
		goto i
	}
	d = q<<10 + bw - 56613888
	goto bd
be:
	by = 1
	goto bf
bg:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[130]))))
	S = d&31 + cj<<2
	goto n
bh:
	if uint32(d) < 56320 {
		goto bi
	}
	bz = 0
bj:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bz)+uint32(_consts[130]))))
	S = d&31 + ck<<2
	goto n
bi:
	bz = 640
	goto bj
aW:
	bD = cp
	goto aX
aY:
	aC = cq
	goto aZ
a0:
	aD = l0 + 6
	goto a1
a2:
	bF = r + 1
	if bF == aC {
		D = s
		goto h
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aD+bF<<1))))
	if bG&64512 != 56320 {
		D = s
		goto h
	}
	e = s<<10 + bG - 56613888
	goto a3
a4:
	bI = 1
	goto a5
a6:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[130]))))
	T = e&31 + cs<<2
	goto m
a7:
	if uint32(e) < 56320 {
		goto bk
	}
	bJ = 0
bl:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+bJ)+uint32(_consts[130]))))
	T = e&31 + ct<<2
	goto m
bk:
	bJ = 640
	goto bl
K:
	aF = cy
	goto L
M:
	aG = l1 + 6
	goto N
O:
	bN = c + 1
	if bN == aF {
		E = t
		goto b
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aG+bN<<1))))
	if bO&64512 != 56320 {
		E = t
		goto b
	}
	bQ = t<<10 + bO - 56613888
	goto P
Q:
	bS = cA
	goto R
}
func Fn25376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ai, e, aj, n, H, ak, r, al, I, o, s, J, am, p, an int32
	var t, K, u, ao, L, ap, v, aq, g, w, ar, N, O, as, P, at int32
	var k, f, au, x, q, y, z, av, aw, ax, ay, az, aA, aB, Q, aC int32
	var A, h, aD, i, B, aE, R, S, aF, T, aG, C, l, aH, D, E int32
	var aI, U, aJ, V, aK, j, F, aL, W, X, aM, Y, aN, G, Z, aO int32
	var aa, ab, ac, aP, aQ, aR, ad, aS, aT, ae, aU, d int32
	var af, ag, ah int64
	c = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < c {
		goto l
	}
	H = n >> 5
m:
	if H < 3 {
		d = c
		goto a
	}
	if n&17 != 0 {
		r = 0
		goto c
	}
	if n&2 != 0 {
		r = l0 + 6
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = ak
c:
	al = m.G0
	I = 16
	o = al - I
	m.G0 = o
	s = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	J = 3
	m.StepsLeft = b - 1
	am = Fn23251(m, r, J, 57607484, J, 69632, s, s, o+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = o + I
	if am != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < p {
		goto n
	}
	K = t >> 5
o:
	if uint32(K) < 4 {
		d = c
		goto a
	}
	u = l0 + 6
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t&2 != 0 {
		goto p
	}
	L = ao
q:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	switch ap - 43 {
	case 0:
		goto d
	default:
		d = c
	case 2:
		goto r
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
l:
	H = aj
	goto m
n:
	K = an
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	v = e + 12
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	g = aq
	w = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if N < 0 {
		goto t
	}
	O = N >> 5
u:
	if O <= g {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn23039(m, l0, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn22459(m, as, 10)
	a = m.M
	b = m.StepsLeft
	if P < 0 {
		goto e
	}
	af = base.I64_extend_i32_u(P) + base.I64_extend_i32_s(w)*10
	if af <= 2147483647 {
		g = g + 1
		w = base.I32_wrap_i64(af)
		goto s
	}
	k = -1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if x < 0 {
		goto v
	}
	q = x >> 5
w:
	if f == q {
		goto x
	}
	if base.B2i32(1 < uint32(f-5))|base.B2i32(uint32(q) <= uint32(f)) != 0 {
		d = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x&2 != 0 {
		goto y
	}
	Q = aB
z:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+Q))))
	if aC != 58 {
		d = c
		goto a
	}
	A = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	if A == q {
		d = c
		goto a
	}
	h = e + 12
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aD
	B = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if R < 0 {
		goto B
	}
	S = R >> 5
C:
	if S <= i {
		goto g
	}
	m.StepsLeft = b - 1
	aF = Fn23039(m, l0, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn22459(m, aF, 10)
	a = m.M
	b = m.StepsLeft
	if T < 0 {
		goto g
	}
	ag = base.I64_extend_i32_u(T) + base.I64_extend_i32_s(B)*10
	if ag <= 2147483647 {
		i = i + 1
		B = base.I32_wrap_i64(ag)
		goto A
	}
	C = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l-A != 2 {
		d = c
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if D < 0 {
		goto D
	}
	E = D >> 5
E:
	if E <= l {
		goto b
	}
	if uint32(E) <= uint32(l) {
		d = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&2 != 0 {
		goto F
	}
	U = aI
G:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+U))))
	if aJ != 58 {
		d = c
		goto a
	}
	V = l + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	j = aK
	F = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto I
	}
	X = W >> 5
J:
	if X <= j {
		goto i
	}
	m.StepsLeft = b - 1
	aM = Fn23039(m, l0, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn22459(m, aM, 10)
	a = m.M
	b = m.StepsLeft
	if Y < 0 {
		goto i
	}
	ah = base.I64_extend_i32_u(Y) + base.I64_extend_i32_s(F)*10
	if ah <= 2147483647 {
		j = j + 1
		F = base.I32_wrap_i64(ah)
		goto H
	}
	G = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z-V != 2 {
		d = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aa < 0 {
		goto K
	}
	ab = aa >> 5
L:
	if ab <= Z {
		goto b
	}
	d = c
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto d
p:
	L = u
	goto q
e:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	k = w
	goto f
t:
	O = ar
	goto u
M:
	k = -1
	goto f
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = 60
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = base.B2i32(aS < 24) & base.B2i32(aT < ae) & base.B2i32(aU < ae)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	goto b
N:
	ac = 100
	aP = base.I32_rem_s(k, ac)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = base.I32_div_s(aQ, ac)
	ad = aR
	goto k
v:
	q = au
	goto w
x:
	if 10 < uint32(f) {
		d = c
		goto a
	}
	y = int32(1) << (uint(f) % 32)
	if y&96 != 0 {
		goto b
	}
	if y&384 != 0 {
		goto N
	}
	if y&1536 == 0 {
		d = c
		goto a
	}
	z = 100
	av = base.I32_rem_s(k, z)
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = base.I32_div_s(aw, z)
	ay = base.I32_rem_s(ax, z)
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = base.I32_div_s(az, int32(10000))
	ad = aA
	goto k
y:
	Q = u
	goto z
g:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	C = B
	goto h
B:
	S = aE
	goto C
O:
	C = -1
	goto h
D:
	E = aH
	goto E
F:
	U = u
	goto G
i:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == aN {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	G = F
	goto j
I:
	X = aL
	goto J
P:
	G = -1
	goto j
K:
	ab = aO
	goto L
}
func Fn25411(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, d, B, C, D, e, E, F, G, f, H, I, J, o, K int32
	var L, N, p, O, P, Q, R, g, S, T, U, V, q, W, X, r int32
	var Y, Z, s, aa, ab, t, ac, ad, h, ae, af, ag, u, ah, ai, i int32
	var aj, ak, al, v, am, an, j, ao, ap, aq, w, ar, as, k, at, au int32
	var av, x, aw, ax, l, ay, az, aA, y, aB, aC, n, aD, aE, aF, aG int32
	var z, aH, aI, aJ int32
	var aK, aL, aM, aN, aO int64
	_, _, _, _, _, _, _, _, _, _, _ = K, W, Y, aa, ac, ah, am, ar, aw, aB, aH
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 != l1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1248))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1248)) = 0
	o = 320
	m.StepsLeft = b - 1
	K = Fn21981(m, l0+o, l1+o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+524))
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = N
	p = *(*int32)(unsafe.Add(a, uint32(l1)+528))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if g != 0 {
		goto k
	}
l:
	q = 536
	m.StepsLeft = b - 1
	W = Fn23028(m, l0+q, l1+q)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 1092
	m.StepsLeft = b - 1
	Y = Fn23028(m, l0+r, l1+r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 1156
	m.StepsLeft = b - 1
	aa = Fn23028(m, l0+s, l1+s)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = 600
	m.StepsLeft = b - 1
	ac = Fn23028(m, l0+t, l1+t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = 0
	u = 664
	m.StepsLeft = b - 1
	ah = Fn23028(m, l0+u, l1+u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1224))
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	v = 728
	m.StepsLeft = b - 1
	am = Fn23028(m, l0+v, l1+v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1228))
	if j != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1228)) = 0
	w = 792
	m.StepsLeft = b - 1
	ar = Fn23028(m, l0+w, l1+w)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1232)) = 0
	x = 856
	m.StepsLeft = b - 1
	aw = Fn23028(m, l0+x, l1+x)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
	if l != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+1236)) = 0
	y = 920
	m.StepsLeft = b - 1
	aB = Fn23028(m, l0+y, l1+y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1240))
	if n != 0 {
		goto w
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1240)) = 0
	m.StepsLeft = b - 1
	Fn25407(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = 1024
	m.StepsLeft = b - 1
	aH = Fn23028(m, l0+z, l1+z)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+1016)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0)+1008)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+1000)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+992))
	*(*int64)(unsafe.Add(a, uint32(l0)+992)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+984)) = aO
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+1088))
	*(*int32)(unsafe.Add(a, uint32(l0)+1088)) = aJ
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = U
	goto l
m:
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
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ax, ay, X, k, Y, Z, E, l, n, d, az, aA, aa, ab, e int32
	var O, q, aB, aC, aD, aE, aF, aG, aH, F, y, aI, P, aJ, r, aK int32
	var aL, ac, s, aM, aN, t, aO, aP, aQ, aR, aS, aT, G, aU, g, ad int32
	var aV, aW, aX, aY, ae, af, ag, ah, ai, aZ, z, Q, a0, o, h, A int32
	var R, i, c, aj, p, a1, a2, ak, al, H, am, f, S, u, a3, a4 int32
	var a5, a6, a7, a8, a9, I, B, ba, T, bb, v, bc, bd, an, w, be int32
	var bf, x, bg, bh, bi, bj, bk, bl, J, bm, j, ao, bn, bo, bp, bq int32
	var ap, aq, ar, as, at, br, C, U, bs, K, V, bt, au, bu, L, bv int32
	var D, bw, av, aw, bx, W int32
	N = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N < ax {
		W = N
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	k = X
	Y = ay
	Z = N
	E = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(n) < uint32(az) {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(n)>>8)))))
	if aa == 0 {
		goto v
	}
	if int32(1)<<(uint(int32(uint32(n)>>5)&7)%32)&aa == 0 {
		goto w
	}
	if base.B2i32(l == Y)|base.B2i32(n&64512 != 55296) != 0 {
		e = n
		O = l
		goto l
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ab&64512 != 56320 {
		e = n
		O = l
		goto l
	}
	e = n<<10 + ab - 56613888
	O = k + 4
l:
	if e&-1024 != 55296 {
		goto x
	}
	P = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(P) < uint32(aJ) {
		g = P
		goto c
	}
	r = P
y:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(aK) <= uint32(r) {
		z = 0
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(aL) <= uint32(r) {
		g = r
		goto c
	}
	ac = r & 6
	if 3 <= uint32(ac) {
		goto z
	}
	Q = int32(uint32(ac) >> 1)
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	o = Q
	h = O
	A = a0
e:
	R = int32(uint32(o) >> 8)
	if R|base.B2i32(k == A) == 0 {
		goto A
	}
	if R == 0 {
		goto B
	}
	if uint32(R) < uint32(Z&255) {
		goto n
	}
	switch o - 33154 {
	case 0, 2:
		goto n
	default:
	}
B:
	if o&255 != 0 {
		goto C
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = h
p:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(bx)
	W = 1
k:
	m.StepsLeft = b
	return W
u:
	o = 0
	h = l
	A = E
	goto e
v:
	o = 0
	h = l
	A = E
	goto e
w:
	o = 0
	h = l
	A = E
	goto e
a:
	Q = z
	goto m
c:
	ad = 0
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(g) <= uint32(aV) {
		z = ad
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if g == aW|1 {
		z = ad
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(g) < uint32(ae) {
		goto D
	}
	af = aY + (g - ae)
E:
	ag = aX + af&65534
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	ai = int32(uint32(ah) >> 8)
	if ah&128 == 0 {
		z = ai
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag-1))))
	z = aZ<<8 | ai
	goto a
x:
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(e) <= 65535 {
		goto F
	}
	if uint32(e) <= 1114111 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = aH - 1
f:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aB+F<<1))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(y) < uint32(aI) {
		g = y
		goto c
	}
	if uint32(y) < 64512 {
		r = y
		goto y
	}
	Q = int32(uint32(y)>>1) & 255 * 257
	goto m
F:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+int32(uint32(e)>>5)&134217726))))
	F = aD + e&63
	goto f
G:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(aE <= e) {
		m.StepsLeft = b - 1
		aG = Fn22741(m, q, e)
		a = m.M
		b = m.StepsLeft
		F = aG
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = aF - 2
	goto f
z:
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	t = e + int32(uint32(r)>>3) - aN
	if uint32(t) <= 65535 {
		goto H
	}
	if uint32(t) <= 1114111 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = aT - 1
g:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1))))
	g = aU
	goto c
H:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(t)>>5)&134217726))))
	G = aP + t&63
	goto g
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if !(aQ <= t) {
		m.StepsLeft = b - 1
		aS = Fn22741(m, s, t)
		a = m.M
		b = m.StepsLeft
		G = aS
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = aR - 2
	goto g
D:
	af = g
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = k
	goto p
n:
	i = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if i == aj {
		K = c
		goto h
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(p) < uint32(a1) {
		K = c
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>8)))))
	al = 0
	if base.B2i32(ak == al)|base.B2i32(int32(1)<<(uint(int32(uint32(p)>>5)&7)%32)&ak == al) != 0 {
		K = c
		goto h
	}
	H = i + 2
	if base.B2i32(aj == H)|base.B2i32(p&64512 != 55296) != 0 {
		f = p
		S = H
		goto q
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if am&64512 != 56320 {
		f = p
		S = H
		goto q
	}
	f = p<<10 + am - 56613888
	S = i + 4
q:
	if f&-1024 != 55296 {
		goto K
	}
	T = 1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(T) < uint32(bb) {
		j = T
		goto d
	}
	v = T
L:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(bc) <= uint32(v) {
		C = 0
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bd) <= uint32(v) {
		j = v
		goto d
	}
	an = v & 6
	if 3 <= uint32(an) {
		goto M
	}
	U = int32(uint32(an) >> 1)
r:
	if 255 < uint32(U) {
		i = S
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	K = bs
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	m.StepsLeft = b - 1
	Fn22132(m, K, V, i, l0+408, (i-V)>>1, l1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto N
	}
	au = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au < bu {
		W = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = V
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+412)))
	if L&17 != 0 {
		D = 0
		goto s
	}
	if L&2 != 0 {
		D = l0 + 414
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	D = bv
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if L < 0 {
		goto O
	}
	av = L >> 5
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = D + av<<1
	goto p
b:
	U = C
	goto r
d:
	ao = 0
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(j) <= uint32(bn) {
		C = ao
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if j == bo|1 {
		C = ao
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(j) < uint32(ap) {
		goto Q
	}
	aq = bq + (j - ap)
R:
	ar = bp + aq&65534
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	at = int32(uint32(as) >> 8)
	if as&128 == 0 {
		C = at
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ar-1))))
	C = br<<8 | at
	goto b
K:
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(f) <= 65535 {
		goto S
	}
	if uint32(f) <= 1114111 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	I = a9 - 1
i:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(a3+I<<1))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(B) < uint32(ba) {
		j = B
		goto d
	}
	if uint32(B) < 64512 {
		v = B
		goto L
	}
	U = int32(uint32(B)>>1) & 255 * 257
	goto r
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+int32(uint32(f)>>5)&134217726))))
	I = a5 + f&63
	goto i
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if !(a6 <= f) {
		m.StepsLeft = b - 1
		a8 = Fn22741(m, u, f)
		a = m.M
		b = m.StepsLeft
		I = a8
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	I = a7 - 2
	goto i
M:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	x = f + int32(uint32(v)>>3) - bf
	if uint32(x) <= 65535 {
		goto U
	}
	if uint32(x) <= 1114111 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	J = bl - 1
j:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(be+J<<1))))
	j = bm
	goto d
U:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+int32(uint32(x)>>5)&134217726))))
	J = bh + x&63
	goto j
V:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if !(bi <= x) {
		m.StepsLeft = b - 1
		bk = Fn22741(m, w, x)
		a = m.M
		b = m.StepsLeft
		J = bk
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	J = bj - 2
	goto j
Q:
	aq = j
	goto R
N:
	m.StepsLeft = b
	return 0
O:
	av = bw
	goto P
C:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aw != h {
		k = h
		Y = aw
		Z = o
		E = A
		goto t
	}
	goto o
	goto o
}
func Fn26066(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				Fn26317(m, e, b, 0, D+49)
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
func Fn26072(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	h = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	al = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	am = Fn26094(m, aH, P, s, aX, l0+28)
	a = m.M
	b = m.StepsLeft
	if am == al {
		av = al
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = am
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
	F = Fn26303(m, D, k)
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
	O = Fn26303(m, aF, r)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		*(*int32)(unsafe.Add(a, _consts[21])) = 48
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
	ap = Fn26107(m, o, Q+12, 75681456, 75681460, 1)
	a = m.M
	b = m.StepsLeft
	aq = -1
	if ap == aq {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aP = Fn26102(m, ap, aO, i, ao)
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
	aQ = Fn26102(m, an, o, i, ao)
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
	*(*int32)(unsafe.Add(a, _consts[21])) = 44
	ar = aq
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, _consts[21]))
	if aR == 44 {
		aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + j
		goto f
	}
	h = 0
	goto a
L:
	aU = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[132])))
	au = aU
	goto M
}
