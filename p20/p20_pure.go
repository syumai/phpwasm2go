package p20

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p14"
	"math"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, aJ, aK, aL, aM, aN, aO, aP, y, i, O, q, P, Q int64
	var aQ, e, R, S, T, U, c, aR, r, aS, aT, z, A, aU, aV, aW int32
	var aX, aY, aZ, k, V, W, a0, a1, a2, g, s, X, B, a3, C, Y int32
	var D, E, a4, Z, a5, aa, l, ab, ac, a6, h, a7, a8, n, a9, ba int32
	var bb, o, f, bc, ad, ae, af, bd, be, bf, bg, bh, bi, t, u, bj int32
	var bk, ag, v, ah, bl, bm, bn, bo, ai, bp, bq, br, bs, bt, aj, ak int32
	var al, am, an, ao, F, ap, aq, ar, G, as, at, bu, bv, au, av, aw int32
	var bw, bx, w, x, ax, H, by, I, ay, J, K, bz, az, bA, aA, p int32
	var aB, bB, bC, bD, bE, bF, aC, d, aD, aE, bG, bH, aF, bI, L, aG int32
	var aH, aI int32
	_, _, _ = aK, bp, bF
	j = 0
	aQ = m.G0
	e = aQ - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	R = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	S = l0
	T = R
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(S) {
		goto g
	}
	U = 16
	c = e + U
	aR = m.G0
	r = aR - U
	m.G0 = r
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aT) <= uint32(aS) {
		A = 0
		goto h
	}
	m.StepsLeft = b - 1
	z = Fn46(m, c, r+8)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		A = z
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(r)+8))
	aJ = int64(uint64(N) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(N) & 7
	A = z
h:
	m.G0 = r + 16
	if A == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch aU {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aZ
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	V = k
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(W) < uint32(V) {
		goto o
	}
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = a1
	T = a0
	goto i
q:
	aM = *(*int64)(unsafe.Add(a, _consts[0]))
	if aM != 0 {
		i = j
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if a2&1 != 0 {
		i = j
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = 3870
	*(*int32)(unsafe.Add(a, _consts[4])) = 3871
	g = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = g
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[7])) = g
	s = 8537757
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn6385(m, s, 61)
	a = m.M
	b = m.StepsLeft
	if s == X {
		goto r
	}
	B = X - s
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))))
	if a3 != 0 {
		l = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if C == 0 {
		l = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y == 0 {
		l = g
		goto c
	}
	D = Y
	E = C + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a4 = Fn6395(m, s, D, B)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto t
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if aa != 0 {
		D = aa
		E = E + 4
		goto s
	}
	l = g
c:
	ab = l
v:
	if ab != 0 {
		goto w
	}
x:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ac
	base.MemoryCopy(m, int32(11203140), int32(11199104), int32(148))
	base.MemoryFill(m, int32(11203288), ac, int32(424))
	m.StepsLeft = b - 1
	Fn4405(m, 11203600, 8, 507, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = 8661568
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a7 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[11])) = 10451856
	*(*int32)(unsafe.Add(a, _consts[10])) = 10451760
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, 11199104)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto B
	}
	au = -1
C:
	av = au
D:
	if av != 0 {
		i = j
		goto b
	}
	aw = 0
	m.StepsLeft = b - 1
	bw = Fn731(m, aw, 10451952, aw, 2)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		i = j
		goto b
	}
	w = 8537757
	x = 0
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn6385(m, w, 61)
	a = m.M
	b = m.StepsLeft
	if w == ax {
		goto E
	}
	H = ax - w
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))))
	if by != 0 {
		p = x
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if I == 0 {
		p = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if ay == 0 {
		p = x
		goto d
	}
	J = ay
	K = I + 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bz = Fn6395(m, w, J, H)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto G
	}
H:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if aA != 0 {
		J = aA
		K = K + 4
		goto F
	}
	p = x
d:
	aB = p
I:
	if aB == 0 {
		goto J
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(bC)
K:
	bD = 0
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(bD)
	bE = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(bE)
	bF = 11299288
	aP = *(*int64)(unsafe.Add(a, _consts[18]))
	y = aP + 1
	*(*int64)(unsafe.Add(a, _consts[18])) = y
	*(*int64)(unsafe.Add(a, _consts[0])) = y
	i = y
b:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	O = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = O
	d = e + 4
	if base.B2i32(i == O) == aC {
		goto L
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	P = base.I64_extend_i32_u(aG) | base.I64_extend_i32_u(L)<<32
O:
	Q = P
P:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI != 0 {
		goto Q
	}
R:
	m.G0 = e + 32
	m.StepsLeft = b
	return Q
g:
	goto q
m:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aY + 4
	goto e
l:
	m.StepsLeft = b - 1
	aL = Fn40(m, c)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aX + base.I32_wrap_i64(aL)
	goto e
k:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aW + 8
	goto e
j:
	m.StepsLeft = b - 1
	aK = Fn40(m, c)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aV
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto p
r:
	ab = 0
	goto v
S:
	l = Z + 1
	goto c
t:
	Z = D + B
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a5 == 61 {
		goto S
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, _consts[19])) = 8467280
	goto x
a:
	m.StepsLeft = b
	return 0
z:
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if a9 == 1 {
		goto T
	}
U:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	f = Fn4825(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	ad = f + 16
	if o != 0 {
		goto V
	}
W:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ad))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	m.StepsLeft = b - 1
	af = Fn4436(m, 11203600, f, n)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if af != 0 {
		goto X
	}
	u = -1
Y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bj&64 != 0 {
		v = u
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = bk - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		v = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	v = u
f:
	ah = 16
	m.G0 = n + ah
	if v != -1 {
		h = h + ah
		goto y
	}
	goto A
T:
	ba = *(*int32)(unsafe.Add(a, _consts[21]))
	if ba != 0 {
		v = -1
		goto f
	}
	goto U
V:
	base.MemoryCopy(m, ad, bb, o)
	goto W
X:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if be&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	bh = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	t = bh
aa:
	*(*int32)(unsafe.Add(a, uint32(af))) = t
	aN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aO
	u = 0
	goto Y
Z:
	m.StepsLeft = b - 1
	bf = Fn4825(m, 16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = bf
	goto aa
B:
	*(*int32)(unsafe.Add(a, _consts[23])) = 11199252
	ai = 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ai
	bp = 11203428
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bq | ai
	m.StepsLeft = b - 1
	br = Fn6156(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == -1 {
		goto ab
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(aj)
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(aj)
	ak = 8566904
	al = 8566899
	am = 8566900
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	F = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = F
		goto ac
	}
	ar = ao
	G = F
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bu != 0 {
		ar = at
		G = G + as
		goto ad
	}
	m.StepsLeft = b - 1
	Fn841(m, 8538863, ak, at-ak, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	au = 0
	goto C
ab:
	m.StepsLeft = b - 1
	Fn6168(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	av = -1
	goto D
E:
	aB = 0
	goto I
ae:
	p = az + 1
	goto d
G:
	az = J + H
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bA == 61 {
		goto ae
	}
	goto H
J:
	bB = 0
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bB)
	goto K
L:
	m.StepsLeft = b - 1
	Fn48(m, d, base.I64_extend_i32_u(int32(0))|base.I64_extend_i32_u(int32(1))<<3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn56(m, d, 10)
	a = m.M
	b = m.StepsLeft
	q = i
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = base.I32_wrap_i64(q)
	if !(128 <= uint64(q)) {
		aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF + 1
		bI = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*uint8)(unsafe.Add(a, uint32(aF+bI))) = uint8(aD)
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE + 1
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = aD | 128
	*(*uint8)(unsafe.Add(a, uint32(aE+bG))) = uint8(bH)
	q = int64(uint64(q) >> 7)
	goto af
N:
	if L == 0 {
		P = 0
		goto O
	}
	m.StepsLeft = b - 1
	Fn6405(m, L)
	a = m.M
	b = m.StepsLeft
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	Q = 0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6405(m, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto R
}
func Fn171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = c - 1
	X = Fn707(m, l0, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	Z = *(*int32)(unsafe.Add(a, _consts[28]))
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
	if N == 71 {
		goto m
	}
	O = N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 71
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
	az = Fn4873(m, ay)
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
	j = Fn4433(m, D)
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
	h = *(*int32)(unsafe.Add(a, _consts[30]))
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
	e = Fn4873(m, v)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[30])) = e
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
	af = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ah = Fn4433(m, C)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto c
D:
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(ak+E))) = j
	g = j
	goto c
E:
	al = *(*int32)(unsafe.Add(a, _consts[29]))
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
	as = *(*int32)(unsafe.Add(a, _consts[29]))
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
func Fn221(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ah, H, ai, d, I, J, K, s, aj, ak, al, t, c, am, g int32
	var an, u, ao, ap, v, aq, ar, as, j, k, L, N, at, au, av, l int32
	var aw, ax, ay, az, e, aA, O, P, Q, aB, R, aC, aD, aE, S, T int32
	var n, aF, aG, aH, aI, aJ, h, aK, o, w, p, aL, x, aM, aN, aO int32
	var U, y, z, A, aP, q, V, aQ, aR, aS, aT, W, i, B, C, X int32
	var aU, Y, aV, Z, aa, aW, ab, ac, ad, aX, aY, aZ, f, a0, ae, a1 int32
	var a2, a3, D, E, r, F, a4, a5, a6, af, a7, a8, a9, ba, ag, bb int32
	var bc int32
	G = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ah == G {
		t = l0
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		goto n
	}
	s = H
o:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if aj != 0 {
		t = s
		goto g
	}
	m.StepsLeft = b - 1
	ak = Fn203(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = ak
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+196)))
	if am&16 == 0 {
		goto h
	}
	g = l0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	u = int32(uint32(an&16) >> 4)
	if u != 0 {
		l = u
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+132))
	switch ao {
	case 0:
		l = u
		goto c
	case 1:
		goto q
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+16))
	as = *(*int32)(unsafe.Add(a, uint32(v)+20))
	j = as
	k = ar
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	N = base.B2i32(j != L)
	if j == L {
		l = N
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if at != 0 {
		goto s
	}
t:
	j = j - 1
	k = k + (aq<<1&8 ^ 24)
	goto r
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if I != 0 {
		d = I
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if J != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	s = d
	goto o
v:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = K
	goto w
a:
	m.StepsLeft = b
	return
h:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ay != 0 {
		goto x
	}
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if S == 0 {
		goto d
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(S)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = T
d:
	if c == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aF&128 == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aG != 1 {
		goto A
	}
i:
	m.StepsLeft = b - 1
	Fn196(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b
	return
B:
	if l == 0 {
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	ax = aw | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(ax)
	m.StepsLeft = b
	return
c:
	goto B
q:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+136))
	g = ap
	goto p
s:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	av = Fn224(m, au)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		l = N
		goto c
	}
	goto t
x:
	m.StepsLeft = b - 1
	Fn4547(m, l0+112)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn204(m, e+128, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if O != 0 {
		goto C
	}
D:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Q
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R == Q {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
C:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = P
	goto D
E:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+68))
	h = base.I32_div_s(aI-aJ, int32(28))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	o = -1
	w = 12
	p = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == aK {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+100))
	x = aL + w
	aM = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if uint32(h) < uint32(aM) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if uint32(aN) <= uint32(h) {
		goto G
	}
H:
	U = p
I:
	o = U
	w = w + 16
	p = p + 1
	goto F
J:
	y = o + 1
	z = o<<4 | 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+100))
	q = aP + z
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(h) < uint32(V) {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(Z) <= uint32(h) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(aa+Z*28)+4))
	ab = c + aW
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == -1 {
		goto k
	}
	ad = aa + ac*28
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+26)))
	if aX&6 == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = b - 1
	Fn4547(m, c+aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae == 0 {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	y = y - 1
	z = z - 16
	goto K
j:
	goto J
G:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aO) <= uint32(h) {
		U = o
		goto I
	}
	goto H
b:
	m.StepsLeft = b - 1
	Fn196(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	af = 28
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + a6*af - af
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	a8 = a7 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(a8)
	m.StepsLeft = b - 1
	Fn205(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	if F != 0 {
		goto N
	}
O:
	ag = *(*int32)(unsafe.Add(a, _consts[32]))
	if ag != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = r
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	r = E
	F = D
	goto l
Q:
	D = i
	E = B
	goto f
m:
	goto Q
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR*28)+4))
	m.StepsLeft = b - 1
	Fn197(m, l0, c, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = aS + c
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if B == i {
		r = i
		F = i
		goto l
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	if C == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X == 0 {
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if aU != 149 {
		D = i
		E = B
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	D = Y
	E = aV
	goto f
M:
	m.StepsLeft = b - 1
	Fn4270(m, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
N:
	ba = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 11296016
	*(*int32)(unsafe.Add(a, _consts[33])) = F
	goto O
P:
	m.StepsLeft = b - 1
	Fn489(m, ag, r)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[35]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[35]))))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	av = *(*int32)(unsafe.Add(a, uint32(bh+au)))
	if av != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bi = Fn700(m, f)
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
	bp = Fn6380(m, o+16, l1+16, aA)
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
	bt = Fn4321(m, bs, l2)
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
	bH = Fn702(m, c, l1, bG)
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
	at = Fn3118(m, l0, l3)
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
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aR) <= uint32(int32(uint32(V-1)>>2)) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn4371(m, N, 8404548, N)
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
	Fn4371(m, K, 8476642, K)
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[35]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[35]))))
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
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[35]))))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn4371(m, J, 8476794, J)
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
	Fn4371(m, L, 8476442, L)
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
	bk = Fn4386(m, l1)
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
	Fn4371(m, aD, 8526032, d)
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
	aI = 8503326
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
	Fn4371(m, aK, 8525898, k+-16)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = aK
	goto b
ae:
	aI = 8480352
	goto af
ag:
	aJ = 8518399
	goto ah
O:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	aL = 0
	m.StepsLeft = b - 1
	Fn4371(m, aL, 8391765, k+-32)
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
	Fn3151(m, c, l1)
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
	bD = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn4371(m, aO, 8525982, k+-48)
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
func Fn512(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, d, aR, aS, f, aT, aU, aV, aW, q, R, r, aX, s, aY, aZ int32
	var S, a0, T, U, V, W, a1, X, a2, t, Y, j, u, Z, aa, a3 int32
	var v, a4, a5, k, ab, w, ac, ad, a6, x, l, y, ae, z, a7, A int32
	var a8, a9, af, ba, ag, ah, ai, bb, B, aj, C, bc, D, bd, be, ak int32
	var bf, al, am, an, ao, bg, bh, bi, ap, bj, bk, c, bl, E, aq, F int32
	var bm, G, bn, bo, ar, bp, as, at, au, av, bq, br, bs, g, bt, n int32
	var bu, o, bv, p, bw, H, e, aw, ax, ay, az, I, aA, aB, aC, J int32
	var aD, aE, bx, h, i, K, aF, L, by, N, bz, bA, aG, bB, aH, aI int32
	var aJ, bC, O, aK, P, bD, Q, bE, bF, aL, bG, aM, aN, aO, bH, bI int32
	var bJ, bK, aP, bL int32
	var bM, bN int64
	_, _, _, _, _, _ = aY, a8, bd, bn, bz, bE
	aQ = m.G0
	d = aQ - 32
	m.G0 = d
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aR == 10 {
		goto e
	}
	f = l0
f:
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	aU = Fn4910(m, l1, f, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aW - 7 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aS + 8
	goto f
a:
	m.StepsLeft = b
	return
h:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	m.StepsLeft = b - 1
	c = m.T0[bk].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aq + 7
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(F) < uint32(bm) {
		as = E
		at = F
		au = aq
		goto k
	}
	G = F
l:
	m.StepsLeft = b - 1
	bn = Fn4905(m, l1, G, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ar
	at = G
	au = bp
k:
	av = as + au
	bq = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(av)+19)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = at
	g = c + 16
	if g&3 == 0 {
		e = g
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bt == 0 {
		goto m
	}
	n = c + 17
	if n&3 == 0 {
		e = n
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bu == 0 {
		h = n
		goto d
	}
	o = c + 18
	if o&3 == 0 {
		e = o
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bv == 0 {
		h = o
		goto d
	}
	p = c + 19
	if p&3 == 0 {
		e = p
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bw == 0 {
		h = p
		goto d
	}
	H = c + 20
	if H&3 != 0 {
		h = H
		goto d
	}
	e = H
c:
	aw = e - 5
	ax = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	az = aw + ay
	I = ax + ay
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = -2139062144
	if (16843008-aA|aA)&aB == aB {
		aw = az
		ax = I
		goto n
	}
	aC = az
	J = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bx != 0 {
		aC = aE
		J = J + aD
		goto o
	}
	h = aE
d:
	i = h - g
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K != 0 {
		goto q
	}
	N = i
r:
	m.StepsLeft = b - 1
	bz = Fn4905(m, l1, N, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bB
	aI = N
	aJ = aG
s:
	if i != 0 {
		goto t
	}
u:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = aI
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aK + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(P) < uint32(bD) {
		aM = O
		aN = P
		aO = aK
		goto w
	}
	Q = P
x:
	m.StepsLeft = b - 1
	bE = Fn4905(m, l1, Q, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = aL
	aN = Q
	aO = bG
w:
	bH = 41
	*(*uint8)(unsafe.Add(a, uint32(aM+aO)+16)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = aN
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bJ&64 != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = bK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aj + 5
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(C) < uint32(bc) {
		al = B
		am = C
		an = aj
		goto z
	}
	D = C
A:
	m.StepsLeft = b - 1
	bd = Fn4905(m, l1, D, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = D
	an = bf
z:
	ao = al + an
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(ao)+20)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = am
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = R + 13
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(r) < uint32(aX) {
		T = q
		U = r
		V = R
		goto C
	}
	s = r
D:
	m.StepsLeft = b - 1
	aY = Fn4905(m, l1, s, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = s
	V = a0
C:
	W = T + V
	bM = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(W)+21)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = bN
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = U
	X = d + 31
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if t < 0 {
		goto E
	}
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(a5)
	k = t
	ab = X
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = ab - 1
	ac = 10
	ad = base.I32_div_u_s(k, ac)
	a6 = k - ad*ac | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a6)
	if 9 < uint32(k) {
		k = ad
		ab = w
		goto F
	}
	x = w
G:
	l = X - x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != 0 {
		goto H
	}
	A = l
I:
	m.StepsLeft = b - 1
	a8 = Fn4905(m, l1, A, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = ba
	ah = A
	ai = af
J:
	if l != 0 {
		goto K
	}
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ah
	goto b
B:
	s = 13
	goto D
E:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(Y)
	j = Y - t
	u = d + 30
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 10
	aa = base.I32_div_u_s(j, Z)
	a3 = j - aa*Z | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a3)
	v = u - 1
	if 9 < uint32(j) {
		j = aa
		u = v
		goto M
	}
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a4)
	x = v
	goto G
H:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = ae + l
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(z) < uint32(a7) {
		ag = ae
		ah = z
		ai = y
		goto J
	}
	A = z
	goto I
K:
	base.MemoryCopy(m, ag+ai+16, x, l)
	goto L
y:
	D = 5
	goto A
j:
	G = 7
	goto l
m:
	i = 0
	goto p
q:
	aF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aF + i
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(L) < uint32(by) {
		aH = aF
		aI = L
		aJ = K
		goto s
	}
	N = L
	goto r
t:
	base.MemoryCopy(m, aH+aJ+16, g, i)
	goto u
v:
	Q = 1
	goto x
}
func Fn630(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ap, cf, cg, aq, e, c, ch, ci, a7, cj, ck, a8, ar, as, a9, ba int32
	var bb, at, bc, bd, q, z, be, J, cl, bf, K, au, L, cm, bg, N int32
	var av, O, cn, aw, P, ax, Q, co, bh, bi, i, j, A, bj, cp, R int32
	var ay, cq, bk, bl, bm, bn, az, bo, aA, r, s, S, bp, cr, bq, br int32
	var aB, d, f, T, cs, bs, U, aC, V, ct, bt, W, aD, X, cu, aE int32
	var Y, aF, Z, cv, bu, bv, k, l, B, cw, aa, aG, cx, bw, bx, by int32
	var bz, aH, bA, aI, t, u, ab, bB, cy, bC, bD, v, bE, bF, bG, aJ int32
	var C, aK, D, aL, bH, cz, cA, aM, bI, bJ, bK, aN, aO, cB, cC, cD int32
	var E, aP, cE, aQ, bL, F, ac, ad, bM, bN, ae, aR, aS, bO, g, af int32
	var h, cF, bP, ag, aT, ah, cG, bQ, ai, aU, aj, cH, aV, ak, aW, al int32
	var cI, bR, bS, n, o, G, bT, cJ, am, aX, cK, bU, bV, bW, bX, aY int32
	var bY, aZ, w, x, an, bZ, cL, b0, b1, H, cM, cN, p, I, ao, a0 int32
	var b2, b3, cO, a1, b4, b5, b6, b7, a2, a3, cP, cQ, cR, cS, cT, a4 int32
	var y, b8, b9, cU, ca, cb, cV, cW, cX, cc, cY, cd, ce, a5, a6 int32
	m.StepsLeft = a - 1
	ap = Fn532(m)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if l0 != 0 {
		y = l0
		goto k
	}
	cg = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if cg != 1 {
		goto b
	}
	aq = 4
	e = *(*int32)(unsafe.Add(b, _consts[45]))
	if uint32(e) < uint32(aq) {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[46]))
	ch = *(*int32)(unsafe.Add(b, uint32(c)))
	if ch == -131072 {
		q = aq
		z = 10472540
		goto g
	}
	ci = *(*int32)(unsafe.Add(b, uint32(c)))
	if ci == 65279 {
		q = aq
		z = 10472544
		goto g
	}
	a7 = 2
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if cj == 65534 {
		q = a7
		z = 10472548
		goto g
	}
	ck = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ck == 65279 {
		q = a7
		z = 10472552
		goto g
	}
	a8 = 3
	ar = c
	as = 8388618
	a9 = a8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if ba == bb {
		goto y
	}
	bd = ba - bb
z:
	if bd != 0 {
		goto n
	}
	q = a8
	z = 10472556
g:
	be = *(*int32)(unsafe.Add(b, uint32(z)))
	if be == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = e - q
	*(*int32)(unsafe.Add(b, _consts[46])) = q + c
	y = be
k:
	*(*int64)(unsafe.Add(b, _consts[47])) = 0
	*(*int32)(unsafe.Add(b, _consts[48])) = y
	if y != ap {
		goto A
	}
	b8 = 0
B:
	if b8 == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	cV = Fn529(m, ap)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto D
	}
	cX = *(*int32)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	cc = Fn529(m, cX)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cc != 0 {
		goto E
	}
	cd = 258
F:
	if cc != 0 {
		goto G
	}
	ce = 256
H:
	a5 = cd
	a6 = ce
o:
	*(*int32)(unsafe.Add(b, _consts[49])) = a5
	*(*int32)(unsafe.Add(b, _consts[47])) = a6
l:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	a2 = *(*int32)(unsafe.Add(b, _consts[50]))
	if a2 == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[51]))
	if a3 == 0 {
		goto l
	}
	if 2 <= uint32(a3) {
		goto I
	}
	cT = *(*int32)(unsafe.Add(b, uint32(a2)))
	a4 = cT
J:
	if a4 == 0 {
		goto l
	}
	y = a4
	goto k
n:
	J = 0
	if base.B2i32(c&3 == J)|base.B2i32(e == J) == J {
		goto K
	}
	i = c
	j = e
	A = base.B2i32(e != J)
h:
	if A == 0 {
		goto p
	}
	bj = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(bj == cp)|base.B2i32(uint32(j) < 4) == bj {
		goto L
	}
	bo = i
	aA = j
M:
	if aA == 0 {
		goto p
	}
	r = bo
	s = aA
c:
	S = r
	bp = s
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 0 == cr {
		goto O
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		S = S + bq
		bp = br
		goto N
	}
p:
	aB = 0
P:
	if aB == 0 {
		goto b
	}
	d = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = aB - d
	if uint32(f) < 18 {
		goto q
	}
	T = 0
	if base.B2i32(d&3 == T)|base.B2i32(f == T) == T {
		goto Q
	}
	k = d
	l = f
	B = base.B2i32(f != T)
i:
	if B == 0 {
		goto r
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(95 == cw)|base.B2i32(uint32(l) < 4) == 0 {
		goto R
	}
	bA = k
	aI = l
S:
	if aI == 0 {
		goto r
	}
	t = bA
	u = aI
e:
	ab = t
	bB = u
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if 95 == cy {
		goto U
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		ab = ab + bC
		bB = bD
		goto T
	}
r:
	v = 0
V:
	if v == 0 {
		goto q
	}
	bE = v + 1
	bF = 8534341
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if bG != 0 {
		goto W
	}
	bK = bF
X:
	aN = bK
	aO = 0
s:
	m.StepsLeft = a - 1
	cB = Fn6299(m, aO)
	b = m.M
	a = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	m.StepsLeft = a - 1
	cD = Fn6299(m, cC)
	b = m.M
	a = m.StepsLeft
	if cB-cD != 0 {
		d = bE
		goto d
	}
	E = v + 15
	aP = v + 16
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aQ = cE - 9
	if 31 < uint32(aQ) {
		d = E
		goto d
	}
	if int32(1)<<(uint(aQ)%32)&8388627 != 0 {
		goto Z
	}
	if aQ != 31 {
		d = E
		goto d
	}
	F = aP
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if base.B2i32(uint32(ac-9) < 2)|base.B2i32(ac == 13)|base.B2i32(ac == 32) != 0 {
		goto ab
	}
	if ac != 41 {
		d = F
		goto d
	}
	ad = F + 1
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	bN = bM - 9
	if base.B2i32(23 < uint32(bN))|base.B2i32(int32(1)<<(uint(bN)%32)&8388627 == 0) != 0 {
		goto ad
	}
	ad = ad + 1
	goto ac
y:
	at = 1
	bc = a9 - at
	if bc != 0 {
		ar = ar + at
		as = as + at
		a9 = bc
		goto x
	}
	bd = 0
	goto z
K:
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cl == 0 {
		goto ae
	}
	bf = 1
	K = e - bf
	au = 0
	L = c + bf
	if base.B2i32(L&3 == au)|base.B2i32(K == au) != 0 {
		i = L
		j = K
		A = base.B2i32(K != au)
		goto h
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cm == 0 {
		r = L
		s = K
		goto c
	}
	bg = 2
	N = e - bg
	av = 0
	O = c + bg
	if base.B2i32(O&3 == av)|base.B2i32(N == av) != 0 {
		i = O
		j = N
		A = base.B2i32(N != av)
		goto h
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if cn == 0 {
		r = O
		s = N
		goto c
	}
	aw = 3
	P = e - aw
	ax = 0
	Q = c + aw
	if base.B2i32(Q&aw == ax)|base.B2i32(P == ax) != 0 {
		i = Q
		j = P
		A = base.B2i32(P != ax)
		goto h
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if co == 0 {
		r = Q
		s = P
		goto c
	}
	bh = 4
	bi = e - bh
	i = c + bh
	j = bi
	A = base.B2i32(bi != 0)
	goto h
ae:
	r = c
	s = e
	goto c
L:
	R = i
	ay = j
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = *(*int32)(unsafe.Add(b, uint32(R)))
	bk = cq ^ 0
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		r = R
		s = ay
		goto c
	}
	bm = 4
	bn = R + bm
	az = ay - bm
	if 3 < uint32(az) {
		R = bn
		ay = az
		goto af
	}
	bo = bn
	aA = az
	goto M
O:
	aB = S
	goto P
ad:
	if bM != 59 {
		d = ad
		goto d
	}
	goto b
q:
	ae = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = 2
	aS = 1
	if uint32(e) <= uint32(ae) {
		p = aR
		I = aS
		goto m
	}
	bO = e - ae
	if uint32(bO) < 3 {
		p = aR
		I = aS
		goto m
	}
	g = ae + c
	af = 0
	h = bO - 2
	if base.B2i32(g&3 == af)|base.B2i32(h == af) == af {
		goto ah
	}
	n = g
	o = h
	G = base.B2i32(h != af)
j:
	if G == 0 {
		goto t
	}
	bT = 0
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(bT == cJ)|base.B2i32(uint32(o) < 4) == bT {
		goto ai
	}
	bY = n
	aZ = o
aj:
	if aZ == 0 {
		goto t
	}
	w = bY
	x = aZ
f:
	an = w
	bZ = x
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if 0 == cL {
		goto al
	}
	b0 = 1
	b1 = bZ - b0
	if b1 != 0 {
		an = an + b0
		bZ = b1
		goto ak
	}
t:
	H = 0
am:
	if H == 0 {
		p = aR
		I = aS
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(H)+1)))
	if cM != 0 {
		goto u
	}
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(H)+2)))
	if cN != 0 {
		goto u
	}
	p = 4
	I = 0
m:
	ao = c
	a0 = e
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = 1
	if uint32(a0) < uint32(p) {
		a1 = b2
		goto v
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(ao+(p-1)))))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cO == 0 {
		goto ao
	}
	if b3 != 0 {
		goto w
	}
	a1 = 0
v:
	if I != 0 {
		goto ap
	}
	b4 = 10472540
aq:
	if I != 0 {
		goto ar
	}
	b5 = 10472544
as:
	if a1 != 0 {
		goto at
	}
	b6 = b5
au:
	b7 = *(*int32)(unsafe.Add(b, uint32(b6)))
	if b7 != 0 {
		y = b7
		goto k
	}
	goto b
Q:
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cs == 95 {
		goto av
	}
	bs = 1
	U = f - bs
	aC = 0
	V = d + bs
	if base.B2i32(V&3 == aC)|base.B2i32(U == aC) != 0 {
		k = V
		l = U
		B = base.B2i32(U != aC)
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if ct == 95 {
		t = V
		u = U
		goto e
	}
	bt = 2
	W = f - bt
	aD = 0
	X = d + bt
	if base.B2i32(X&3 == aD)|base.B2i32(W == aD) != 0 {
		k = X
		l = W
		B = base.B2i32(W != aD)
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cu == 95 {
		t = X
		u = W
		goto e
	}
	aE = 3
	Y = f - aE
	aF = 0
	Z = d + aE
	if base.B2i32(Z&aE == aF)|base.B2i32(Y == aF) != 0 {
		k = Z
		l = Y
		B = base.B2i32(Y != aF)
		goto i
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cv == 95 {
		t = Z
		u = Y
		goto e
	}
	bu = 4
	bv = f - bu
	k = d + bu
	l = bv
	B = base.B2i32(bv != 0)
	goto i
av:
	t = d
	u = f
	goto e
R:
	aa = k
	aG = l
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = *(*int32)(unsafe.Add(b, uint32(aa)))
	bw = cx ^ 1600085855
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		t = aa
		u = aG
		goto e
	}
	by = 4
	bz = aa + by
	aH = aG - by
	if 3 < uint32(aH) {
		aa = bz
		aG = aH
		goto aw
	}
	bA = bz
	aI = aH
	goto S
U:
	v = ab
	goto V
W:
	aJ = v + 2
	C = bF
	aK = 13
	D = bG
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bH = 0
	if base.B2i32(aL == bH)|base.B2i32(aK == bH) != 0 {
		aN = C
		aO = D
		goto s
	}
	if D != aL {
		goto ay
	}
az:
	aM = 1
	bI = C + aM
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if bJ != 0 {
		aJ = aJ + aM
		C = bI
		aK = aK - aM
		D = bJ
		goto ax
	}
	bK = bI
	goto X
ay:
	m.StepsLeft = a - 1
	cz = Fn6299(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cA = Fn6299(m, aL)
	b = m.M
	a = m.StepsLeft
	if cz != cA {
		aN = C
		aO = D
		goto s
	}
	goto az
Z:
	bL = 1
	E = E + bL
	aP = aP + bL
	goto Y
ab:
	F = F + 1
	goto aa
u:
	ae = H - c + 4
	goto ag
ah:
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cF == 0 {
		goto aA
	}
	bP = 1
	ag = h - bP
	aT = 0
	ah = g + bP
	if base.B2i32(ah&3 == aT)|base.B2i32(ag == aT) != 0 {
		n = ah
		o = ag
		G = base.B2i32(ag != aT)
		goto j
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if cG == 0 {
		w = ah
		x = ag
		goto f
	}
	bQ = 2
	ai = h - bQ
	aU = 0
	aj = g + bQ
	if base.B2i32(aj&3 == aU)|base.B2i32(ai == aU) != 0 {
		n = aj
		o = ai
		G = base.B2i32(ai != aU)
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if cH == 0 {
		w = aj
		x = ai
		goto f
	}
	aV = 3
	ak = h - aV
	aW = 0
	al = g + aV
	if base.B2i32(al&aV == aW)|base.B2i32(ak == aW) != 0 {
		n = al
		o = ak
		G = base.B2i32(ak != aW)
		goto j
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if cI == 0 {
		w = al
		x = ak
		goto f
	}
	bR = 4
	bS = h - bR
	n = g + bR
	o = bS
	G = base.B2i32(bS != 0)
	goto j
aA:
	w = g
	x = h
	goto f
ai:
	am = n
	aX = o
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = *(*int32)(unsafe.Add(b, uint32(am)))
	bU = cK ^ 0
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		w = am
		x = aX
		goto f
	}
	bW = 4
	bX = am + bW
	aY = aX - bW
	if 3 < uint32(aY) {
		am = bX
		aX = aY
		goto aB
	}
	bY = bX
	aZ = aY
	goto aj
al:
	H = an
	goto am
w:
	ao = p + ao
	a0 = a0 - p
	goto an
ao:
	if b3 != 0 {
		a1 = b2
		goto v
	}
	goto w
ap:
	b4 = 10472548
	goto aq
ar:
	b5 = 10472552
	goto as
at:
	b6 = b4
	goto au
I:
	cP = *(*int32)(unsafe.Add(b, _consts[46]))
	cQ = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	cR = Fn530(m, cP, cQ, a2, a3)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a4 = cR
	goto J
A:
	b8 = ap
	goto B
C:
	m.StepsLeft = a - 1
	b9 = Fn529(m, y)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if b9 != 0 {
		goto aC
	}
	ca = 255
aD:
	if b9 != 0 {
		goto aE
	}
	cb = 256
aF:
	a5 = ca
	a6 = cb
	goto o
aC:
	ca = 0
	goto aD
aE:
	cb = 0
	goto aF
D:
	a5 = 0
	a6 = 257
	goto o
E:
	cd = 257
	goto F
G:
	ce = 0
	goto H
}
func Fn744(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ae == 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = n
	m.StepsLeft = c - 1
	Fn6221(m, 1)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = k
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
	af = *(*int32)(unsafe.Add(a, _consts[55]))
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	S = 0
	T = K
	U = af + K*24
	goto d
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto c
	}
	ah = 11295584
	ai = *(*int32)(unsafe.Add(a, _consts[54]))
	C = b + 16
	*(*int32)(unsafe.Add(a, _consts[54])) = C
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
	*(*int32)(unsafe.Add(a, _consts[54])) = h
	goto v
s:
	*(*int32)(unsafe.Add(a, _consts[54])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = j
	m.StepsLeft = c - 1
	Fn6221(m, 1)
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
	aq = 11295584
	ar = *(*int32)(unsafe.Add(a, _consts[54]))
	E = b + 192
	*(*int32)(unsafe.Add(a, _consts[54])) = E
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
	Fn6208(m, G, aa)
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
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, k, v, aL, L, bA, bB, aM, e, aN, aO, w, N, x, aP, bC int32
	var bD, bE, bF, O, P, g, bG, Q, R, S, aQ, aR, aS, T, aT, U int32
	var V, bH, bI, bJ, l, W, bK, bL, X, bM, bN, bO, Y, h, bP, aU int32
	var aV, Z, aa, aW, aX, bQ, bR, aY, y, aZ, z, a0, a1, bS, ab, n int32
	var bT, bU, ac, bV, bW, bX, A, ad, bY, ae, af, ag, a2, a3, a4, ah int32
	var a5, ai, aj, bZ, b0, b1, ak, b2, b3, b4, o, al, b5, b6, am, b7 int32
	var b8, b9, an, i, p, ca, a6, a7, ao, ap, a8, a9, cb, cc, ba, B int32
	var bb, C, bc, cd, bd, aq, ce, ar, q, cf, cg, as, ch, ci, cj, D int32
	var at, ck, au, av, aw, be, bf, bg, ax, bh, ay, r, az, cl, cm, aA int32
	var cn, co, cp, aB, E, aC, cq, cr, cs, ct, aD, s, cu, cv, aE, cw int32
	var cx, cy, F, d, cz, bi, f, cA, aF, t, cB, cC, aG, cD, cE, cF int32
	var j, G, cG, bj, bk, aH, aI, bl, bm, cH, cI, bn, H, bo, I, bp int32
	var cJ, bq, br, aJ, aK, bs, bt, cK, cL, bu, J, bv, K, bw, cM, cN int32
	var cO, bx, cP, u, by, c, cQ, cR int32
	_ = cN
	bz = m.G0
	k = bz - 16
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = v & -8
	L = aL + 24
	if 32769 <= uint32(L) {
		goto G
	}
	aM = k - (aL+39)&-16
	m.G0 = aM
	e = aM
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aO = 16
	w = e + aO
	N = l0 + aO
	x = aN
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = N + x
	if uint32(aP) < uint32(N+v) {
		goto J
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(bE)
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bF)
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+260))
	if P != e {
		goto K
	}
L:
	if l1 == 0 {
		goto M
	}
	if l6 == 0 {
		goto N
	}
O:
	l = l2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if bK == 8 {
		goto Q
	}
	if W != 0 {
		Y = W
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X != 0 {
		goto R
	}
S:
	bO = *(*int32)(unsafe.Add(a, uint32(l)+32))
	l = bO
	goto P
G:
	m.StepsLeft = b - 1
	bA = Fn4873(m, L)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		e = bA
		goto H
	}
b:
	m.StepsLeft = b
	return 0
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(w+x))) = uint8(bD)
	x = x + 1
	goto I
a:
	if 32769 <= uint32(L) {
		goto T
	}
r:
	cR = *(*int32)(unsafe.Add(a, _consts[32]))
	m.G0 = k + 16
	m.StepsLeft = b
	return c & base.B2i32(cR == 0)
s:
	ad = *(*int32)(unsafe.Add(a, uint32(O)+264))
	if ad != e {
		goto U
	}
V:
	if l1 == 0 {
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 0 {
		goto X
	}
	if l6 == 0 {
		goto Y
	}
Z:
	o = l2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if b5 == 8 {
		goto ab
	}
	if al != 0 {
		an = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if am != 0 {
		goto ac
	}
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	o = b9
	goto aa
K:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if g != bG {
		goto s
	}
	Q = 0
	if g == Q {
		U = Q
		goto u
	}
	R = w
	S = P + 16
	aQ = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aR == aS {
		goto af
	}
	U = aR - aS
u:
	if U != 0 {
		goto s
	}
	goto L
af:
	T = 1
	aT = aQ - T
	if aT != 0 {
		R = R + T
		S = S + T
		aQ = aT
		goto ae
	}
	U = Q
	goto u
M:
	V = 0
	if l5 == V {
		c = V
		goto a
	}
	m.StepsLeft = b - 1
	bH = Fn4881(m, 8476591)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH
	c = V
	goto a
N:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504743, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	if h != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l1
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l1
	a1 = 1
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bS != 0 {
		c = a1
		goto a
	}
	ab = 0
	n = l2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		A = ab
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if bT == 8 {
		goto aj
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ac != 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(n)+32))
	n = bX
	goto ai
q:
	h = 0
	goto v
am:
	h = Y
	goto v
i:
	goto am
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = bL
	goto i
R:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bM != 1 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bN != 0 {
		Y = 0
		goto i
	}
	goto S
ag:
	if h == l1 {
		goto w
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bP&1 != 0 {
		goto an
	}
	aY = h
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = base.B2i32(y == l1)
	if y == l1 {
		z = aZ
		goto k
	}
	if y != 0 {
		aY = y
		goto ao
	}
	z = aZ
k:
	a0 = z
ap:
	if a0 != 0 {
		goto w
	}
	goto ah
an:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if aU == 0 {
		goto aq
	}
	aV = aU + 1
	Z = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = aV - 1
	aW = 0
	aX = base.B2i32(aa != aW)
	if aa == aW {
		z = aX
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+288))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+Z)))
	if bR != l1 {
		aV = aa
		Z = Z + 4
		goto ar
	}
	z = aX
	goto k
aq:
	a0 = 0
	goto ap
as:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = A
	c = a1
	goto a
e:
	goto as
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	A = bU
	goto e
ak:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bV != 1 {
		A = ab
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bW != 0 {
		A = ab
		goto e
	}
	goto al
d:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(by)
	c = by
	goto a
x:
	at = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if at != e {
		goto at
	}
au:
	r = l2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if cl == 8 {
		goto aw
	}
	if az != 0 {
		aB = az
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aA != 0 {
		goto ax
	}
ay:
	cp = *(*int32)(unsafe.Add(a, uint32(r)+32))
	r = cp
	goto av
U:
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if g != bY {
		goto x
	}
	ae = 0
	if g == ae {
		ai = ae
		goto z
	}
	af = w
	ag = ad + 16
	a2 = g
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a3 == a4 {
		goto aA
	}
	ai = a3 - a4
z:
	if ai != 0 {
		goto x
	}
	goto V
aA:
	ah = 1
	a5 = a2 - ah
	if a5 != 0 {
		af = af + ah
		ag = ag + ah
		a2 = a5
		goto az
	}
	ai = ae
	goto z
W:
	aj = 0
	if l5 == aj {
		c = aj
		goto a
	}
	m.StepsLeft = b - 1
	bZ = Fn4881(m, 8476389)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bZ
	c = aj
	goto a
X:
	ak = 0
	if l5 == ak {
		c = ak
		goto a
	}
	m.StepsLeft = b - 1
	b2 = Fn4881(m, 8404486)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b2
	c = ak
	goto a
Y:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504700, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	goto Z
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	if i == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == p {
		aq = p
		goto C
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ca&1 != 0 {
		goto aB
	}
	ba = i
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bb = base.B2i32(B == p)
	if B == p {
		C = bb
		goto m
	}
	if B != 0 {
		ba = B
		goto aC
	}
	C = bb
m:
	bc = C
aD:
	if bc == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = cd
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aq
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ce != 0 {
		goto d
	}
	ar = 0
	q = l2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		D = ar
		goto f
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if cf == 8 {
		goto aF
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as != 0 {
		goto aG
	}
aH:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+32))
	q = cj
	goto aE
t:
	i = 0
	goto A
aI:
	i = an
	goto A
j:
	goto aI
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = b6
	goto j
ac:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if b7 != 1 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if b8 != 0 {
		an = 0
		goto j
	}
	goto ad
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bd
	aq = bd
	goto C
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if a6 == 0 {
		goto aJ
	}
	a7 = a6 + 1
	ao = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = a7 - 1
	a8 = 0
	a9 = base.B2i32(ap != a8)
	if ap == a8 {
		C = a9
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+288))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+ao)))
	if cc != p {
		a7 = ap
		ao = ao + 4
		goto aK
	}
	C = a9
	goto m
aJ:
	bc = 0
	goto aD
aL:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = D
	goto d
f:
	goto aL
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+16))
	D = cg
	goto f
aG:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ch != 1 {
		D = ar
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if ci != 0 {
		D = ar
		goto f
	}
	goto aH
D:
	m.StepsLeft = b - 1
	d = Fn3112(m, l0)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	if d != 0 {
		goto aM
	}
	if l5 == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	m.StepsLeft = b - 1
	cN = Fn4346(m, l5, 8497235, k)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	c = 0
	goto a
at:
	ck = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if g != ck {
		goto D
	}
	au = 0
	if g == au {
		ay = au
		goto E
	}
	av = w
	aw = at + 16
	be = g
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bf == bg {
		goto aP
	}
	ay = bf - bg
E:
	if ay != 0 {
		goto D
	}
	goto au
aP:
	ax = 1
	bh = be - ax
	if bh != 0 {
		av = av + ax
		aw = aw + ax
		be = bh
		goto aO
	}
	ay = au
	goto E
F:
	if E == 0 {
		goto aQ
	}
	if l6 == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ct != 0 {
		goto d
	}
	aD = 0
	s = l2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		F = aD
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if cu == 8 {
		goto aU
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aE != 0 {
		goto aV
	}
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(s)+32))
	s = cy
	goto aT
y:
	E = 0
	goto F
aX:
	E = aB
	goto F
l:
	goto aX
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = cm
	goto l
ax:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cn != 1 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if co != 0 {
		aB = 0
		goto l
	}
	goto ay
aQ:
	aC = 0
	if l5 == aC {
		c = aC
		goto a
	}
	m.StepsLeft = b - 1
	cq = Fn4881(m, 8476741)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = cq
	c = aC
	goto a
aR:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504784, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	goto aS
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = F
	goto d
g:
	goto aY
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	F = cv
	goto g
aV:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cw != 1 {
		F = aD
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cx != 0 {
		F = aD
		goto g
	}
	goto aW
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u
	goto d
n:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bx == 0 {
		u = d
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	u = cP
	goto c
aM:
	if l2 != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	goto n
a1:
	f = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	if f == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cA != 0 {
		goto n
	}
	aF = 0
	t = l2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		j = aF
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if cB == 8 {
		goto a3
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aG != 0 {
		goto a4
	}
a5:
	cF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	t = cF
	goto a2
aZ:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bi != 0 {
		goto a1
	}
	goto a0
a6:
	if j == 0 {
		u = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f != G {
		goto a7
	}
a8:
	if d != f {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = j
	cM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = cM
	goto c
h:
	goto a6
a3:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	j = cC
	goto h
a4:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cD != 1 {
		j = aF
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if cE != 0 {
		j = aF
		goto h
	}
	goto a5
a7:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cG&1 != 0 {
		goto bb
	}
	bn = G
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = base.B2i32(H == f)
	if H == f {
		I = bo
		goto o
	}
	if H != 0 {
		bn = H
		goto bc
	}
	I = bo
o:
	bp = I
bd:
	if bp == 0 {
		u = d
		goto c
	}
	goto a8
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(G)+272))
	if bj == 0 {
		goto be
	}
	bk = bj + 1
	aH = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bk - 1
	bl = 0
	bm = base.B2i32(aI != bl)
	if aI == bl {
		I = bm
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)+288))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+aH)))
	if cI != f {
		bk = aI
		aH = aH + 4
		goto bf
	}
	I = bm
	goto o
be:
	bp = 0
	goto bd
a9:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cJ&1 != 0 {
		goto bg
	}
	bu = f
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = base.B2i32(J == d)
	if J == d {
		K = bv
		goto p
	}
	if J != 0 {
		bu = J
		goto bh
	}
	K = bv
p:
	bw = K
bi:
	if bw == 0 {
		u = d
		goto c
	}
	goto ba
bg:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if bq == 0 {
		goto bj
	}
	br = bq + 1
	aJ = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = br - 1
	bs = 0
	bt = base.B2i32(aK != bs)
	if aK == bs {
		K = bt
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+288))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+aJ)))
	if cL != d {
		br = aK
		aJ = aJ + 4
		goto bk
	}
	K = bt
	goto p
bj:
	bw = 0
	goto bi
aN:
	c = 0
	goto a
T:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	goto r
	goto r
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, f, at, au, av, B, aw, ax, ay, az, i, aA, aB, aC, C int32
	var aD, aE, D, aF, E, aG, aH, F, aI, aJ, g, G, H, I, J, K int32
	var j, k, l, t, aK, n, aL, L, aM, u, v, aN, h, aO, aP, aQ int32
	var N, O, P, aR, o, w, aS, Q, R, S, T, x, U, y, p, q int32
	var r, V, aT, W, X, Y, Z, c, aa, ab, ac, aU, ad, ae, af, ag int32
	var z, s, aV, aW, ah, aX, aY, aZ, ai, aj, a0, a1, a2, ak, al, a3 int32
	var a4, am, a5, a6, an, a7, a8, ao, a9, ba, bb, bc, ap, bd, aq, be int32
	var ar, bf, A, bg, bh, e int32
	var bi, bj, bk, bl int64
	_, _, _, _ = at, ay, aY, bg
	as = m.G0
	d = as - 48
	m.G0 = d
	f = l1 & 536870911
	if base.B2i32(l2 == 0)|base.B2i32(4294967292 < uint32(f-6)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	at = Fn3040(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if B == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if aw&1 != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	ay = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ax, 0, d+40)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
e:
	if f == 4 {
		goto k
	}
	if f == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a1 == 0 {
		goto m
	}
	switch f - 3 {
	case 0, 2:
		goto f
	default:
	}
n:
	ak = -1
	if l3 == 0 {
		e = ak
		goto b
	}
	al = 0
	m.StepsLeft = b - 1
	Fn2961(m, l0, al, 2, 1, 51, 8460759, al)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = ak
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
k:
	i = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aA != 0 {
		e = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB != 0 {
		e = i
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if C == 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	aD = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		e = i
		goto b
	}
	e = 0
	goto b
c:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ap = bb - bc
	if l1&536870912|base.B2i32(ap <= 0) != 0 {
		goto i
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if bd&96 == 64 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = 0
	m.StepsLeft = b - 1
	Fn2961(m, l0, aq, 2, aq, 53, 8577832, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
i:
	ar = 0
	if f|base.B2i32(l2 == ar) == ar {
		goto o
	}
p:
	A = 0
	if l1&1073741824 == A {
		e = A
		goto b
	}
	m.StepsLeft = b - 1
	bg = Fn3023(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = A
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if D != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 11198108 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	if E == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aH != 0 {
		goto d
	}
	F = 0
	m.StepsLeft = b - 1
	aI = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, F, l2)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if base.B2i32(l2 == F)|base.B2i32(aI == 0) != 0 {
		goto c
	}
r:
	g = d + 40
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	I = H - 97
	if base.B2i32(22 < uint32(I))|base.B2i32(int32(1)<<(uint(I)%32)&4325377 == G) != 0 {
		goto s
	}
	J = H
t:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(J)
	K = 0
	j = K
	k = K
	l = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 3 {
		goto v
	}
w:
	if k != 0 {
		goto x
	}
	n = 1
y:
	if l != 0 {
		goto z
	}
	L = n
A:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(L+g))) = uint8(aM)
	bi = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bj
	aN = 8519534
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if aO == h&255 {
		goto B
	}
	aP = 8519535
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if aQ == h&255 {
		p = aP
		q = 3
		goto g
	}
	N = 2
	O = 8519536
	P = h & 255
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if base.B2i32(P == aR)|1 == 0 {
		goto C
	}
	U = O
	y = N
D:
	if y == 0 {
		goto E
	}
	p = U
	q = y
g:
	r = p
	V = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h&255 == aT {
		goto G
	}
	W = 1
	X = V - W
	if X != 0 {
		r = r + W
		V = X
		goto F
	}
E:
	Y = 0
H:
	if Y == 0 {
		goto I
	}
	Z = 0
	m.StepsLeft = b - 1
	c = Fn6404(m, 1168)
	a = m.M
	b = m.StepsLeft
	if c == Z {
		s = Z
		goto j
	}
	aa = 0
	base.MemoryFill(m, c, aa, int32(112))
	ab = 43
	m.StepsLeft = b - 1
	ac = Fn6385(m, g, ab)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aU == ab {
		goto J
	}
	ad = aa
K:
	if ad == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	af = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3878
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3879
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3880
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3881
	ag = d + 16
	bk = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 140
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	if z != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	s = c
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s != 0 {
		goto P
	}
	ai = 0
	aj = 1
	m.StepsLeft = b - 1
	Fn2961(m, l0, ai, aj, aj, 50, 8509328, ai)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = -1
	goto b
q:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	goto c
d:
	if l2 == 0 {
		goto c
	}
	goto r
s:
	J = 119
	goto t
h:
	j = j + 1
	k = u
	l = v
	goto u
v:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l0+67)))))
	if t != 43 {
		goto Q
	}
	u = k
	v = 1
	goto h
R:
	if t != 0 {
		u = k
		v = l
		goto h
	}
	goto w
Q:
	if t != 98 {
		goto R
	}
	u = 1
	v = l
	goto h
x:
	aK = 98
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aK)
	n = 2
	goto y
z:
	aL = 43
	*(*uint8)(unsafe.Add(a, uint32(n+g))) = uint8(aL)
	L = n + 1
	goto A
B:
	p = aN
	q = 4
	goto g
C:
	o = O
	w = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = aS ^ P*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		p = o
		q = w
		goto g
	}
	S = 4
	T = o + S
	x = w - S
	if 3 < uint32(x) {
		o = T
		w = x
		goto S
	}
	U = T
	y = x
	goto D
G:
	Y = r
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[64])) = 28
	s = 0
	goto j
J:
	ad = ac
	goto K
L:
	if h == 114 {
		goto T
	}
	ae = 4
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	goto M
T:
	ae = 8
	goto U
N:
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = c
	goto O
P:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aW = aV&65439 | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aW)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ah <= 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aY = Fn6357(m, aX, ah, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if am != 0 {
		goto V
	}
W:
	an = -1
	if l3 == 0 {
		e = an
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	ao = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(f<<(uint(ao)%32))+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, ao, 1, 51, 8431366, d+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = an
	goto b
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a2 == 0 {
		goto f
	}
	switch f - 3 {
	case 0, 2:
		goto f
	default:
		goto n
	}
V:
	m.StepsLeft = b - 1
	a5 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto c
	}
	goto W
o:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bf
	goto p
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, q, J, x, y, aw, ax, r, ay, az, aA, e, aB, aC, h, aD int32
	var aE, aF, aG, aH, aI, K, aJ, L, aK, aL, c, aM, N, aN, aO, aP int32
	var aQ, i, O, P, aR, z, aS, aT, Q, s, aU, aV, j, R, S, aW int32
	var A, aX, aY, T, f, aZ, k, t, a0, l, U, V, a1, B, a2, a3 int32
	var W, a4, a5, a6, a7, a8, d, a9, g, ba, bb, n, X, Y, bc, C int32
	var bd, be, Z, aa, bf, bg int32
	var u, bh, bi, ab, D, ac, E, F, ad, v, bj, bk, bl, bm, bn, o int64
	var bo, bp, G, bq, H, ae, br, bs, bt, af, I, bu, ag, bv, bw, bx int64
	var by, bz, bA, bB, p, bC, bD, bE, bF, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, w, bG, bH int64
	_, _, _, _, _ = aF, aT, aY, a3, be
	av = m.G0
	q = av - 16
	m.G0 = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = J - 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r-8))))
	if ay == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(r-16)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aB == 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	L = 0
	m.StepsLeft = b - 1
	Fn6150(m, L, 2, 8451556, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return
g:
	aw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn1116(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn1116(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
l:
	aL = *(*int32)(unsafe.Add(a, uint32(r-12)))
	if aL == 2 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn958(m, y)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, d+72, int32(0), int32(104))
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto n
	}
	ai = 0 - ah
o:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto p
	}
	ak = 0 - aj
q:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if g != 0 {
		goto r
	}
	am = 0 - al
s:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if g != 0 {
		goto t
	}
	ao = 0 - an
u:
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if g != 0 {
		goto v
	}
	aq = 0 - ap
w:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if g != 0 {
		goto x
	}
	as = 0 - ar
y:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	if g != 0 {
		goto z
	}
	au = 0 - at
A:
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = au
	m.StepsLeft = b - 1
	Fn953(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = m.G0
	n = bb - 16
	m.G0 = n
	w = *(*int64)(unsafe.Add(a, uint32(d)+176))
	X = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch bc - 1 {
	case 0, 1:
		goto B
	case 2:
		goto C
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, d, w)
	a = m.M
	b = m.StepsLeft
c:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	aa = d
D:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn956(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	goto b
i:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aC == 0 {
		goto l
	}
	goto j
k:
	m.StepsLeft = b - 1
	h = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 16
	aE = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	aF = Fn519(m, aE, 0, 8451550, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aI - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	c = Fn958(m, y)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aN == N {
		goto E
	}
F:
	base.MemoryCopy(m, c+72, e, int32(104))
	m.StepsLeft = b - 1
	Fn953(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	u = *(*int64)(unsafe.Add(a, uint32(c)+176))
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aR - 1 {
	case 0, 1:
		goto G
	case 2:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, c, u)
	a = m.M
	b = m.StepsLeft
d:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	m.G0 = i + 16
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if a6 == 3 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	aa = c
	goto D
L:
	s = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto M
	}
	D = 0 - ab
N:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto O
	}
	E = 0 - ac
P:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s != 0 {
		goto Q
	}
	ad = 0 - F
R:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ad
	if base.B2i32(D|(F|E) == 0) == 0 {
		goto S
	}
T:
	if s != 0 {
		goto U
	}
	v = 1
V:
	bj = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if bj == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	f = Fn961(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = f + 48
	t = f + 40
	G = *(*int64)(unsafe.Add(a, uint32(k)))
	if G < 0 {
		goto X
	}
	I = G
Y:
	if 1000000 <= uint64(I) {
		goto Z
	}
aa:
	by = *(*int64)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int64)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bB = *(*int64)(unsafe.Add(a, uint32(c)+176))
	p = bB - v*(bz*60+by*3600+bA)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch a1 - 1 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, c, p)
	a = m.M
	b = m.StepsLeft
e:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	m.G0 = l + 16
	bE = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bE - bF*v
	m.StepsLeft = b - 1
	Fn951(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn953(m, c, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn960(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
ad:
	m.StepsLeft = b - 1
	Fn951(m, c)
	a = m.M
	b = m.StepsLeft
	goto I
E:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aO == 0 {
		goto L
	}
	goto F
H:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	aS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aT = Fn932(m, u, aS, i+12, z, z)
	a = m.M
	b = m.StepsLeft
	bh = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn935(m, c, bh+bi)
	a = m.M
	b = m.StepsLeft
	goto d
G:
	m.StepsLeft = b - 1
	Fn935(m, c, base.I64_extend_i32_s(O*3600)+(u+base.I64_extend_i32_s(P)))
	a = m.M
	b = m.StepsLeft
	goto d
M:
	D = ab
	goto N
O:
	E = ac
	goto P
Q:
	ad = F
	goto R
S:
	m.StepsLeft = b - 1
	Fn953(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto T
U:
	v = -1
	goto V
W:
	bk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bm = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bn = *(*int64)(unsafe.Add(a, uint32(c)+176))
	o = bn - v*(bl*60+bk*3600+bm)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	aV = m.G0
	j = aV - 16
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aW - 1 {
	case 0, 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, c, o)
	a = m.M
	b = m.StepsLeft
f:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	m.G0 = j + 16
	goto ad
af:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	aX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aY = Fn932(m, o, aX, j+12, A, A)
	a = m.M
	b = m.StepsLeft
	bo = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bp = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn935(m, c, bo+bp)
	a = m.M
	b = m.StepsLeft
	goto f
ae:
	m.StepsLeft = b - 1
	Fn935(m, c, base.I64_extend_i32_s(R*3600)+(o+base.I64_extend_i32_s(S)))
	a = m.M
	b = m.StepsLeft
	goto f
X:
	bq = *(*int64)(unsafe.Add(a, uint32(t)))
	H = -1
	ae = 1000000
	br = base.I64_div_u_s(G^H, ae)
	*(*int64)(unsafe.Add(a, uint32(t))) = bq + (br ^ H)
	bs = *(*int64)(unsafe.Add(a, uint32(k)))
	bt = base.I64_rem_s(bs^H, ae)
	af = 999999 - bt
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	I = af
	goto Y
Z:
	bu = *(*int64)(unsafe.Add(a, uint32(t)))
	ag = 1000000
	bv = base.I64_div_u_s(I, ag)
	*(*int64)(unsafe.Add(a, uint32(t))) = bu + bv
	bw = *(*int64)(unsafe.Add(a, uint32(k)))
	bx = base.I64_rem_s(bw, ag)
	*(*int64)(unsafe.Add(a, uint32(k))) = bx
	goto aa
ac:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	a3 = Fn932(m, p, a2, l+12, B, B)
	a = m.M
	b = m.StepsLeft
	bC = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bD = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn935(m, c, bC+bD)
	a = m.M
	b = m.StepsLeft
	goto e
ab:
	m.StepsLeft = b - 1
	Fn935(m, c, base.I64_extend_i32_s(U*3600)+(p+base.I64_extend_i32_s(V)))
	a = m.M
	b = m.StepsLeft
	goto e
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn939(m, c, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto K
n:
	ai = ah
	goto o
p:
	ak = aj
	goto q
r:
	am = al
	goto s
t:
	ao = an
	goto u
v:
	aq = ap
	goto w
x:
	as = ar
	goto y
z:
	au = at
	goto A
C:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	bd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	be = Fn932(m, w, bd, n+12, C, C)
	a = m.M
	b = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn935(m, d, bG+bH)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	Fn935(m, d, base.I64_extend_i32_s(X*3600)+(w+base.I64_extend_i32_s(Y)))
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn1263(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, R, c, k, S, p, T, U, A, V, W, q, X, Y, B, Z int32
	var aa, r, ab, ac, C, D, ad, E, l, s, d, ae, af, ag, t, ah int32
	var ai, aj, u, ak, e, al, am, F, an, G, v, ao, ap, H, aq, ar int32
	var I, g, n, as, at, au, av, aw, J, K, h, L, i, N, ax, o int32
	var j, ay, O, az, aA, aB, aC, P, Q, w, x, y, z, aD int32
	_ = aw
	f = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 11
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 4 <= uint32(k) {
		goto o
	}
	if k == 0 {
		l = f
		goto b
	}
	p = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T == 4 {
		goto p
	}
	A = 1
	m.StepsLeft = a - 1
	V = Fn685(m, p, c+12, A)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		P = p
		Q = A
		goto g
	}
q:
	if k == 1 {
		l = f
		goto b
	}
	q = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if X == 4 {
		goto r
	}
	B = 2
	m.StepsLeft = a - 1
	Z = Fn685(m, q, c+8, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		P = q
		Q = B
		goto g
	}
s:
	if k != 3 {
		l = f
		goto b
	}
	r = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ab == 6 {
		goto t
	}
	C = 3
	m.StepsLeft = a - 1
	D = Fn678(m, r, C)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D != 0 {
		E = D
		goto h
	}
	w = 4
	x = r
	y = C
	z = 9
i:
	m.StepsLeft = a - 1
	Fn661(m, z, y, 0, w, x)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn660(m, 0, 3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		w = 0
		x = f
		y = f
		z = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
g:
	w = 0
	x = P
	y = Q
	z = 9
	goto i
b:
	s = 0
	m.StepsLeft = a - 1
	d = Fn1250(m, l, s)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = ag & 48
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = base.B2i32(af != 0) & base.B2i32(t != 16) & base.B2i32(uint32(d) < 9)
	m.StepsLeft = a - 1
	ah = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ah
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aj != 0 {
		goto u
	}
	if t != 0 {
		goto v
	}
	I = 9209248
w:
	g = s
	n = I
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 64 {
		goto d
	}
	as = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if as == 0 {
		goto e
	}
	if g != 34 {
		goto y
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if au&2 == 0 {
		goto e
	}
j:
	m.StepsLeft = a - 1
	Fn1264(m, n, g, 1, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	g = g + 1
	n = n + 12
	goto x
p:
	U = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	goto q
r:
	Y = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = Y
	goto s
h:
	l = E + 16
	goto b
t:
	ac = *(*int32)(unsafe.Add(b, uint32(r)))
	E = ac
	goto h
z:
	aw = base.B2i32(d == 1)
	if d == 1 {
		goto A
	}
	J = 64
B:
	if d == 1 {
		goto C
	}
	K = 30
D:
	h = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == K {
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(u+h<<2)))
	if L == 9055696 {
		goto k
	}
	i = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == J {
		goto k
	}
	N = L + i<<2
	ax = *(*int32)(unsafe.Add(b, uint32(N)))
	if ax == 9055952 {
		goto l
	}
	o = 4
	j = i<<6 | h<<12
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 772 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(b, uint32(N)))
	O = ay + o
	az = *(*int32)(unsafe.Add(b, uint32(O)))
	if az == 0 {
		goto c
	}
	if j != 34 {
		goto H
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aB&2 == 0 {
		goto c
	}
m:
	m.StepsLeft = a - 1
	Fn1264(m, O-4, j, d, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	o = o + 12
	j = j + 1
	goto G
u:
	if t == 48 {
		goto I
	}
	u = 9147168
J:
	if uint32(d) < 2 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[67])))
	e = s
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 256 {
		goto d
	}
	if e != 34 {
		goto L
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if am&2 == 0 {
		goto f
	}
n:
	F = 4
	an = *(*int32)(unsafe.Add(b, uint32(ak+int32(uint32(e)>>(uint(F)%32))&268435452)))
	G = 63
	v = int32(*(*uint16)(unsafe.Add(b, uint32(an+e&G<<1))))
	ao = *(*int32)(unsafe.Add(b, uint32(u+int32(uint32(v)>>10)&60)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao+int32(uint32(v)>>(uint(F)%32))&252)))
	H = ap + v&G*12
	aq = *(*int32)(unsafe.Add(b, uint32(H)+4))
	if aq == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1264(m, H, e, d, l1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	e = e + 1
	goto K
I:
	u = 9147040
	goto J
L:
	if e != 39 {
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if al&1 != 0 {
		goto n
	}
	goto f
v:
	I = 9144000
	goto w
y:
	if g != 39 {
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if at&1 != 0 {
		goto j
	}
	goto e
A:
	J = 4
	goto B
C:
	K = 1
	goto D
k:
	h = h + 1
	goto E
l:
	i = i + 1
	goto F
H:
	if j != 39 {
		goto m
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aA&1 != 0 {
		goto m
	}
	goto c
	goto c
}
func Fn1383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, as, c, r, at, au, av, K, L, aw, N, ax, s, ay, j, az int32
	var O, P, aA, t, aB, Q, aC, aD, aE, k, aF, aG, R, aH, aI, aJ int32
	var l, aK, aL, S, T, aM, u, U, v, aN, aO, aP, aQ, V, aR, W int32
	var n, aS, w, aT, x, aU, X, y, aV, A, h, Y, Z, aa, ab, B int32
	var ac, ad, ae, C, af, ag, aW, o, p, ah, D, aX, E, aY, aZ, ai int32
	var a0, aj, ak, al, a1, a2, F, a3, G, d, e, a4, a5, a6, q, a7 int32
	var a8, i, a9, am, an, ao, ap, ba, bb, H, I, bc, g, bd, be, bf int32
	var bg, bh, bi, z, aq, bj, ar, bk, f int32
	_, _ = aO, aY
	J = 0
	as = m.G0
	c = as - 4112
	m.G0 = c
	r = l2 + l3
	if base.B2i32(l5&15 == J)|base.B2i32(base.I32_popcnt(l5) != 1) == J {
		goto k
	}
	N = -1
	if l1 == 0 {
		f = N
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ax == 0 {
		f = N
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = 0
	m.StepsLeft = b - 1
	s = Fn4881(m, l1+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az == 0 {
		goto f
	}
	O = 58
	m.StepsLeft = b - 1
	P = Fn6385(m, j, O)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aA == O {
		goto m
	}
	t = 0
n:
	if t != 0 {
		goto o
	}
	Q = 0
p:
	m.StepsLeft = b - 1
	aC = Fn1384(m, j, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aH = Fn1385(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if l == 0 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aK&64 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aL - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto c
	}
	T = l
s:
	m.StepsLeft = b - 1
	Fn4827(m, T)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	f = -1
b:
	m.G0 = c + 4112
	m.StepsLeft = b
	return f
k:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if at == 1 {
		goto t
	}
u:
	K = 0
	if l1 != 0 {
		goto v
	}
	L = K
w:
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	aw = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(aw)
	f = K
	goto b
t:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4827(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return 0
v:
	L = l1 + 16
	goto w
x:
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if F != 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, _consts[70]))
	g = bc
z:
	m.StepsLeft = b - 1
	bd = Fn4881(m, g+16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if bf == 1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(bi)
	z = 0
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq&64 != 0 {
		f = z
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = bj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		f = z
		goto b
	}
	if aq&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = z
	goto b
f:
	goto x
m:
	t = P
	goto n
o:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aB)
	Q = t + 1
	goto p
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if u == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if U == 0 {
		n = u
		goto g
	}
	v = U + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if uint32(aN) <= uint32(v) {
		goto E
	}
	V = u
F:
	aR = 58
	*(*uint8)(unsafe.Add(a, uint32(V+v+15))) = uint8(aR)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = v
	n = W
g:
	if c&3 == 0 {
		h = c
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS == 0 {
		goto G
	}
	w = c + 1
	if w&3 == 0 {
		h = w
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aT == 0 {
		o = w
		goto e
	}
	x = c + 2
	if x&3 == 0 {
		h = x
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aU == 0 {
		o = x
		goto e
	}
	X = 3
	y = c + X
	if y&X == 0 {
		h = y
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aV == 0 {
		o = y
		goto e
	}
	A = c + 4
	if A&3 != 0 {
		o = A
		goto e
	}
	h = A
d:
	Y = h - 5
	Z = h - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	B = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = B
		goto H
	}
	ae = ab
	C = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aW != 0 {
		ae = ag
		C = C + af
		goto I
	}
	o = ag
e:
	p = o - c
J:
	if n != 0 {
		goto K
	}
	E = p
L:
	m.StepsLeft = b - 1
	aY = Fn4905(m, c+4104, E, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = E
	al = a0
M:
	if p != 0 {
		goto N
	}
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ak
	j = Q
	goto l
q:
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if k == 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aF&64 != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aG - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R == 0 {
		T = k
		goto s
	}
	goto c
D:
	n = 0
	goto g
E:
	m.StepsLeft = b - 1
	aO = Fn4905(m, c+4104, v, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	V = aQ
	goto F
G:
	p = 0
	goto J
K:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = ah + p
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if uint32(D) < uint32(aX) {
		aj = n
		ak = D
		al = ah
		goto M
	}
	E = D
	goto L
N:
	base.MemoryCopy(m, aj+al+16, c, p)
	goto O
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(F+a3)+16)) = uint8(G)
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if d == G {
		I = G
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if uint32(a4) <= uint32(e) {
		goto P
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn4877(m, d, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a8 & -513
	H = q
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = e
	I = H
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = 0
	g = I
	goto z
P:
	I = d
	goto h
i:
	m.StepsLeft = b - 1
	i = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(am) {
		goto Q
	}
	an = am
R:
	ao = an + 1
	if ao != 0 {
		goto S
	}
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ba&64 != 0 {
		H = i
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bb - 1
	H = i
	goto j
Q:
	an = e
	goto R
S:
	ap = 16
	base.MemoryCopy(m, i+ap, d+ap, ao)
	goto T
A:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4827(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	f = z
	goto b
}
func Fn1418(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aI, c, aJ, aK, Q, R, aL, S, g, w, T, U, h, n, aM int32
	var V, W, x, y, X, Y, aN, aO, Z, o, aa, p, ab, aP, aQ, z int32
	var ac, A, ad, aR, ae, af, aS, B, C, D, E, F, aT, aU, f, d int32
	var aV, aW, aX, aY, ag, e, aZ, q, a0, r, a1, ah, s, a2, G, i int32
	var ai, aj, ak, al, H, am, an, ao, I, ap, aq, a3, k, j, l, a4 int32
	var ar, a5, as, at, t, J, a6, u, a7, a8, a9, ba, au, K, bb, av int32
	var aw, ax, ay, L, N, bc, bd, az, O, be, bf, P, bg, aA, aB, bh int32
	var aC, aD, aE, bi, bj, bk, bl, bm, aF, bn, bo, bp, bq, br, bs, aG int32
	var bt, bu, aH, bv, bw, bx int32
	_, _ = bi, bn
	v = 0
	aI = m.G0
	c = aI - 96
	m.G0 = c
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if aJ == 1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q-3) <= 4294967293 {
		goto s
	}
	if Q == 1 {
		goto t
	}
	g = l0 - -64
	w = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 8 {
		goto u
	}
	z = T
v:
	if z == 6 {
		goto w
	}
	if z != 1 {
		goto x
	}
	ac = w
y:
	f = ac
	d = 0
c:
	m.StepsLeft = b - 1
	aV = Fn4584(m, l0+48)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto z
	}
	if f != 0 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if ag != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	if e == 0 {
		goto j
	}
	if e&3 == 0 {
		i = e
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aZ == 0 {
		goto B
	}
	q = e + 1
	if q&3 == 0 {
		i = q
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a0 == 0 {
		k = q
		goto e
	}
	r = e + 2
	if r&3 == 0 {
		i = r
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a1 == 0 {
		k = r
		goto e
	}
	ah = 3
	s = e + ah
	if s&ah == 0 {
		i = s
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a2 == 0 {
		k = s
		goto e
	}
	G = e + 4
	if G&3 != 0 {
		k = G
		goto e
	}
	i = G
d:
	ai = i - 5
	aj = i - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	H = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = H
		goto C
	}
	ao = al
	I = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a3 != 0 {
		ao = aq
		I = I + ap
		goto D
	}
	k = aq
e:
	j = k - e
E:
	m.StepsLeft = b - 1
	l = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ar = l + 16
	if j != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[73])) = 262
	*(*int32)(unsafe.Add(a, _consts[75])) = l
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ar))) = uint8(a5)
H:
	as = *(*int32)(unsafe.Add(a, _consts[76]))
	if as == -1 {
		goto I
	}
	av = as
J:
	aw = av
K:
	ax = *(*int32)(unsafe.Add(a, _consts[77]))
	if ax != 0 {
		goto L
	}
	ay = 11295648
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if L == 0 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != 0 {
		goto O
	}
P:
	ay = L + 32
	goto M
p:
	aK = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 < aK {
		goto r
	}
	goto q
k:
	f = U
	d = 0
	goto c
w:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	f = w
	d = aU
	goto c
f:
	m.StepsLeft = b - 1
	Fn661(m, C, D, B, F, E)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
s:
	R = 1
	m.StepsLeft = b - 1
	Fn660(m, R, 2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		S = 0
		B = S
		C = R
		D = v
		E = v
		F = S
		goto f
	}
a:
	m.StepsLeft = b
	return
t:
	f = 0
	d = v
	goto c
x:
	A = 2
	m.StepsLeft = b - 1
	ad = Fn678(m, g, A)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ad != 0 {
		f = w
		d = ad
		goto c
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[79]))
	if af == ae {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	B = aS + 16
	C = 6
	D = A
	E = g
	F = 0
	goto f
u:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, _consts[79]))
	if h == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if n == h {
		goto k
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aM&1 != 0 {
		goto R
	}
	Z = n
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(o == h)
	if o == h {
		p = aa
		goto g
	}
	if o != 0 {
		Z = o
		goto S
	}
	p = aa
g:
	ab = p
T:
	if ab != 0 {
		goto U
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	z = aQ
	goto v
R:
	V = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if V == 0 {
		goto V
	}
	W = V + 1
	x = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = W - 1
	X = 0
	Y = base.B2i32(y != X)
	if y == X {
		p = Y
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+288))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+x)))
	if aO != h {
		W = y
		x = x + 4
		goto W
	}
	p = Y
	goto g
V:
	ab = 0
	goto T
U:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = aP
	goto y
Q:
	B = ae
	C = 9
	D = A
	E = g
	F = 35
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
	m.StepsLeft = b - 1
	Fn492(m, f)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
l:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bl == 1 {
		goto X
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bs != 1 {
		goto h
	}
	if d != 0 {
		goto Y
	}
	aG = 8449227
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8509131, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
h:
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if bu == 1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	if ag == 0 {
		goto l
	}
	goto H
B:
	j = 0
	goto E
F:
	base.MemoryCopy(m, ar, e, j)
	goto G
I:
	at = 11295648
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if J != 0 {
		goto ad
	}
ae:
	at = t + 32
	goto ab
af:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a8 == 0 {
		goto i
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if a9 != 149 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ba != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	if au != 0 {
		K = au
		goto m
	}
i:
	K = u
m:
	bb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	av = bb
	goto J
ac:
	aw = 0
	goto K
ad:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a6 != 1 {
		goto af
	}
	goto ae
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+68))
	K = a7
	goto m
n:
	if O == 0 {
		goto ah
	}
	P = O
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	bg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	if bg&64 != 0 {
		goto aj
	}
	aB = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	if d == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh&64 != 0 {
		goto am
	}
	aC = 262
an:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aC
	aD = aA
ao:
	aE = c + 16
	m.StepsLeft = b - 1
	bi = Fn3104(m, 0, 11208064, aE, aD, c+32)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, aE)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto l
L:
	az = ax
ap:
	O = az
	goto n
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(N)+104))
	az = bd
	goto ap
N:
	O = 0
	goto n
O:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bc != 1 {
		goto aq
	}
	goto P
ah:
	be = *(*int32)(unsafe.Add(a, _consts[34]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
	P = bf
	goto ai
aj:
	aB = 6
	goto ak
al:
	aD = 3
	goto ao
am:
	aC = 6
	goto an
X:
	bm = *(*int32)(unsafe.Add(a, _consts[83]))
	if d != 0 {
		goto ar
	}
	aF = 0
as:
	m.StepsLeft = b - 1
	bn = Fn498(m, bm, aF, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if bp != 1 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn493(m, bq, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
ar:
	aF = d + 16
	goto as
Y:
	aG = d + 16
	goto Z
aa:
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
	if aH != 0 {
		goto at
	}
o:
	m.StepsLeft = b - 1
	Fn522(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
at:
	m.StepsLeft = b - 1
	Fn493(m, aH, 2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
	if bw != 0 {
		goto b
	}
	goto o
	goto o
}
func Fn1468(m *base.Module, l0 int32, l1 int32) {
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
	T = Fn678(m, y, S)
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
	Fn661(m, af, ae, 0, ac, ad)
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
	Fn1460(m, U, ag, q)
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
	be = *(*int32)(unsafe.Add(b, _consts[70]))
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
	Fn660(m, R, R)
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
	a1 = Fn685(m, z, c+12, V)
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
	a5 = Fn685(m, A, c+8, W)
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
	Fn668(m, 2, 8569628, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569628, 0)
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
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(w-aB*d)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(bn)
	i = ay + aA
	if uint32(d) <= uint32(w) {
		w = aB
		ay = i
		az = F
		goto y
	}
	m.StepsLeft = a - 1
	j = Fn4873(m, i&-8+24)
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
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(o))+uint32(_consts[84]))))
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
	h = Fn4873(m, g&-8+24)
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
	Fn4375(m, 8516994, f)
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
	bl = *(*int32)(unsafe.Add(b, _consts[70]))
	aC = bl
	goto B
z:
	base.MemoryCopy(m, j+16, F, i)
	goto A
r:
	aD = 6
	goto s
}
func Fn1634(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn678(m, o, x)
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
	Fn661(m, G, H, 0, I, F)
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
	c = Fn4410(m, as+J)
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
	au = Fn4414(m, c, K, K)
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
	Fn668(m, 2, 8564782, 0)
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
	Fn660(m, 1, 2)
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
	ai = Fn685(m, p, e+12, B)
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
	an = Fn4406(m)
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
	Fn722(m, l1, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	if aA != 0 {
		goto b
	}
	if 2 <= uint32(g) {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[86])))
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
	j = Fn4876(m, g, 1, 24)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[86])))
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
	k = Fn4876(m, i, 1, 24)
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
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, d, aq, ar, u, G, e, as, at, f, H, au, v, I, av, J int32
	var w, K, q, r, aw, L, ax, ay, N, x, O, y, c, az, aA, i int32
	var z, P, Q, aB, R, S, T, U, A, aC, j, s, aD, aE, V, aF int32
	var aG, aH, t, aI, aJ, aK, aL, W, l, aM, aN, X, aO, aP, B, aQ int32
	var aR, aS, Y, aT, k, aU, aV, aW, n, Z, C, aX, aa, aY, ab, ac int32
	var g, aZ, a0, a1, o, ad, D, a2, ae, a3, af, ag, E, p, a4, a5 int32
	var a6, a7, a8, ah, F, a9, ai, ba, bb, bc, h, aj, ak, bd, be, bf int32
	var bg, al, bh, bi, am, bj, bk, bl, bm, bn, an, bo, bp, ao, bq int32
	var br int64
	_ = aJ
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = aq
	G = 0
	e = ar
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto s
	}
	ao = 1
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return ao
c:
	u = u - 1
	G = f
	e = H
	goto r
g:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&4 != 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = at
	H = e + 24
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au == 0 {
		goto c
	}
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	g = Fn4451(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a0 == 0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(a1 != 10)|base.B2i32(ad != 1) == 0 {
		goto x
	}
	af = ad
	ag = o
y:
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
h:
	goto c
u:
	f = G
	H = e + 16
	goto v
e:
	ao = 0
	goto t
d:
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ah == 8 {
		goto z
	}
	h = i
	aj = ah
A:
	if aj&255 == 7 {
		goto B
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bi != 0 {
		goto C
	}
D:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bl = Fn4451(m, bk, h)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bn == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bo - 1
	goto d
f:
	if E&255 != 7 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(a4) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn4433(m, p)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a7&64 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 - 1
	goto b
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v+(I|av)<<2)))
	if J == -1 {
		goto i
	}
	w = J + v
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K == f {
		y = w
		goto j
	}
	q = w
	r = K
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aw != I) != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L != ax {
		goto k
	}
	m.StepsLeft = b - 1
	ay = Fn6380(m, r+16, f+16, L)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		y = q
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if N == -1 {
		goto i
	}
	x = N + v
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != f {
		q = x
		r = O
		goto E
	}
	y = x
j:
	c = y
F:
	if c != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	k = Fn4439(m, l0, f, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aV == 0 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(aW != 10)|base.B2i32(Z != 1) == 0 {
		goto H
	}
	ab = Z
	ac = n
I:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
l:
	goto c
i:
	c = 0
	goto F
G:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az == 10 {
		goto J
	}
	i = e
K:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	P = base.B2i32(z != 10)
	if P == 0 {
		goto L
	}
	R = c
	S = z
M:
	T = 0
	U = 1
	if S != 7 {
		j = T
		s = U
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(R)))
	if A == 0 {
		j = T
		s = U
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if aC&32 != 0 {
		goto N
	}
	j = A
	s = 0
m:
	if base.B2i32(e != c)|P != 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE&1 == 0 {
		goto n
	}
N:
	V = 0
	m.StepsLeft = b - 1
	Fn4371(m, V, 8503374, V)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
J:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	i = aA + 8
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aB
	goto M
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W != 10 {
		E = W
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	X = aN - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X == 0 {
		goto P
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&255 == 7 {
		goto Q
	}
	if B&65280 == 0 {
		E = B
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn4568(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto o
O:
	if z != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4568(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = m.G0
	t = aH - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aJ = Fn4451(m, aI, t)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		m.G0 = t + 16
		goto o
	}
a:
	m.StepsLeft = b
	return 0
P:
	m.StepsLeft = b - 1
	Fn4869(m, l)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	E = aP
	goto f
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aR = Fn4433(m, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	goto b
H:
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if aa&65280 == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = aY
	ac = C
	goto I
x:
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if ae&65280 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	af = a3
	ag = D
	goto y
z:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if ai&65280 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn4568(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = d
	aj = bc
	goto A
R:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
	goto S
B:
	if s != 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&64 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak | 32
p:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bf = Fn1769(m, bd, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if s != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if al&64 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al & -97
q:
	if bf != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto e
C:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
	goto D
}
func Fn1848(m *base.Module, l0 int32) {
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
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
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
	Fn4872(m, j, 4080)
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
	ax = 11291412
	ay = *(*int32)(unsafe.Add(a, _consts[88]))
	J = ay - 1
	*(*int32)(unsafe.Add(a, _consts[88])) = J
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	goto m
p:
	m.StepsLeft = b - 1
	Fn4827(m, l0)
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
	Fn4872(m, g, 4088)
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
	Fn4530(m, as)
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
	aF = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aL = Fn6380(m, l+16, e+16, T)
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
	aN = 11291396
	aO = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aO + 1
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3107(m, W, X, aP, c, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[85]))
	Z = base.B2i32(aR == Y) | base.B2i32(aS != Y)
	if Z != 0 {
		goto H
	}
I:
	aU = 11291396
	aV = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aV - 1
	m.StepsLeft = b - 1
	Fn4547(m, c)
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
	aG = Fn4386(m, e)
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
	a4 = 11291396
	a5 = *(*int32)(unsafe.Add(a, _consts[87]))
	ag = 1
	*(*int32)(unsafe.Add(a, _consts[87])) = a5 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+236))
	E = 0
	m.StepsLeft = b - 1
	Fn3107(m, a6, ah, ai, E, ag, c, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[32]))
	a9 = *(*int32)(unsafe.Add(a, _consts[85]))
	aj = a8 | a9
	if aj != 0 {
		goto O
	}
P:
	F = 0
	bb = 11291396
	bc = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bc - 1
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
	Fn4547(m, c)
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
	Fn4546(m, f)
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
	Fn4463(m, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn4870(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2099(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ab, aW, ac, aX, y, aY, ad, ae, aZ, af, g, ag, a0, z, a1 int32
	var A, a2, B, a3, C, a4, O, l, ah, ai, aj, ak, P, al, am, an int32
	var Q, ao, ap, a5, r, aq, R, S, T, U, a6, V, a7, n, o, ar int32
	var a8, a9, as, d, ba, at, bb, j, f, c, h, p, i, W, au, av int32
	var aw, ax, ay, az, bc, aA, X, aB, aC, aD, aE, bd, be, s, e, t int32
	var aF, aG, u, aH, aI, Y, aJ, D, aK, aL, bf, aM, E, Z, aN, bg int32
	var bh, aa, F, G, H, I, J, aO, aP, bi, aQ, K, L, bj, aR, k int32
	var aS, bk, bl, bm, aT, bn, bo, bp, bq, v, br, bs, q, bt, aU, bu int32
	var bv, w, N, bw, aV int32
	x = 0
	ab = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aW != ab {
		goto r
	}
	y = l0 + 48
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aY != 6 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af != 0 {
		g = af
		goto l
	}
	V = 0
t:
	a7 = m.G0
	n = a7 - 32
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(ar-3) < uint32(o) {
		goto u
	}
	as = V + 16
	m.StepsLeft = b - 1
	d = Fn4876(m, 4, o, 24)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	at = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o<<(uint(at)%32) | at
	bb = 39
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bb)
	j = d + 16
	f = 0
	c = 1
	h = 0
	p = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(o) {
		goto w
	}
	if c != h {
		goto x
	}
	L = h
y:
	bj = 39
	*(*uint16)(unsafe.Add(a, uint32(L+j))) = uint16(bj)
	aR = 1
	k = L + aR
	aS = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(aS+aR) < uint32(k) {
		goto z
	}
	if uint64(base.I64_extend_i32_u(o)<<2|3-base.I64_extend_i32_u(k)) < 4097 {
		goto A
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bp&64 != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	v = Fn4877(m, d, 1, k, 24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bs & -513
	w = v
f:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	N = w
n:
	m.G0 = n + 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	bw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bw&64 != 0 {
		goto B
	}
	aV = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn661(m, S, R, 0, T, U)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
r:
	ac = 1
	m.StepsLeft = b - 1
	Fn660(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		R = x
		S = ab
		T = x
		U = x
		goto g
	}
a:
	m.StepsLeft = b
	return
l:
	ag = 16
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = g + ag
	if z&3 == 0 {
		l = z
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a1 == 0 {
		goto D
	}
	A = g + 17
	if A&3 == 0 {
		l = A
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a2 == 0 {
		r = A
		goto d
	}
	B = g + 18
	if B&3 == 0 {
		l = B
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a3 == 0 {
		r = B
		goto d
	}
	C = g + 19
	if C&3 == 0 {
		l = C
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a4 == 0 {
		r = C
		goto d
	}
	O = g + 20
	if O&3 != 0 {
		r = O
		goto d
	}
	l = O
c:
	ah = l - 5
	ai = l - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	P = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = P
		goto E
	}
	an = ak
	Q = P
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a5 != 0 {
		an = ap
		Q = Q + ao
		goto F
	}
	r = ap
d:
	aq = r - z
G:
	if a0 == aq {
		V = g
		goto t
	}
	R = 1
	S = 9
	T = ag
	U = y
	goto g
s:
	ad = 1
	m.StepsLeft = b - 1
	ae = Fn678(m, y, ad)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ae != 0 {
		g = ae
		goto l
	}
	R = ad
	S = 9
	T = 16
	U = y
	goto g
D:
	aq = 0
	goto G
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	m.StepsLeft = b - 1
	Fn4375(m, 8423915, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[70]))
	N = a9
	goto n
w:
	if uint32(f) < uint32(p) {
		Y = p
		goto h
	}
	i = f + as
	W = o - f
	au = 0
	if i == au {
		e = au
		goto o
	}
	if W == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aw = base.I32_extend8_s(av)
	if 0 <= aw {
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, _consts[91]))
	if ax != 0 {
		goto I
	}
	ay = 28076628
	*(*int32)(unsafe.Add(a, _consts[91])) = ay
	az = ay
J:
	bc = *(*int32)(unsafe.Add(a, uint32(az)))
	if bc == 0 {
		s = 1
		goto e
	}
	aA = av - 194
	if 50 < uint32(aA) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[92])))
	aB = 6
	if base.B2i32(X<<(uint(W*aB-aB)%32) < 0)&base.B2i32(uint32(W) <= 3) != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aD = int32(uint32(aC) >> 3)
	if 7 < uint32(aD-16|(aD+X>>26)) {
		goto b
	}
	aE = aC - 128 | X<<6
	if 0 <= aE {
		s = 2
		goto e
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if 63 < uint32(bd-128) {
		goto b
	}
	if 0 <= aE<<6 {
		s = 3
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if 63 < uint32(be-128) {
		goto b
	}
	s = 4
e:
	e = s
o:
	if e < 0 {
		goto K
	}
	if uint32(e) < 2 {
		Y = p
		goto h
	}
	t = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == t {
		goto p
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i+t))))
	if uint32(aF) < 48 {
		goto p
	}
	if base.B2i32(uint32(e) < 3)|base.B2i32(base.I32_extend8_s(aF) < 58) != 0 {
		t = t + 1
		goto L
	}
p:
	if uint32(t) < uint32(e) {
		goto M
	}
	aG = f + e
	u = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != e {
		goto O
	}
P:
	if uint32(u) < uint32(e) {
		Y = aG
		goto h
	}
	if e != 0 {
		goto Q
	}
R:
	aI = e + c
	F = f + e - 1
	G = aI
	H = aI
	I = aG
i:
	f = F + 1
	c = G
	h = H
	p = I
	goto v
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+as))))
	if aJ == 39 {
		goto S
	}
	aa = c
T:
	*(*uint8)(unsafe.Add(a, uint32(aa+j))) = uint8(aJ)
	F = f
	G = aa + 1
	H = h
	I = Y
	goto i
b:
	*(*int32)(unsafe.Add(a, _consts[64])) = 25
	s = -1
	goto e
H:
	e = base.B2i32(aw != 0)
	goto o
I:
	az = ax
	goto J
K:
	F = f
	G = c
	H = h
	I = p
	goto i
M:
	F = f
	G = c
	H = h
	I = p
	goto i
O:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(i+u))))
	if base.B2i32(aH < 0)|base.B2i32(uint32((aH-48)&255) < 10) != 0 {
		u = u + 1
		goto N
	}
	goto P
Q:
	base.MemoryCopy(m, c+j, i, e)
	goto R
S:
	if h != c {
		goto U
	}
	Z = h
V:
	aN = Z + j
	bg = 23591
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(bg)
	bh = 39
	*(*uint8)(unsafe.Add(a, uint32(aN+2))) = uint8(bh)
	aa = Z + 3
	goto T
U:
	if uint32(c) < 2 {
		E = c
		goto j
	}
	D = j + c
	aK = D - 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if 9 < uint32((aL-48)&255) {
		E = c
		goto j
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(D-2))))
	if 0 <= bf {
		E = c
		goto j
	}
	aM = 39
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(aL)
	E = c + 2
j:
	Z = E
	goto V
x:
	if uint32(c) < 2 {
		K = c
		goto k
	}
	J = j + c
	aO = J - 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if 9 < uint32((aP-48)&255) {
		K = c
		goto k
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(J-2))))
	if 0 <= bi {
		K = c
		goto k
	}
	aQ = 39
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(aP)
	K = c + 2
k:
	L = K
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aS
	m.StepsLeft = b - 1
	Fn4375(m, 8423858, n+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl&64 != 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = bm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
q:
	bo = *(*int32)(unsafe.Add(a, _consts[70]))
	N = bo
	goto n
A:
	w = d
	goto f
m:
	m.StepsLeft = b - 1
	q = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aU = L + 2
	if aU != 0 {
		goto W
	}
X:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bu&64 != 0 {
		w = q
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv - 1
	w = q
	goto f
W:
	base.MemoryCopy(m, q+16, j, aU)
	goto X
B:
	aV = 6
	goto C
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn2506(m, f, g)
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
	af = Fn2506(m, r, q)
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
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[93]))))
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
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[94]))))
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
	az = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[94]))))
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
func Fn2587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aC, d, q, aD, H, aE, aF, Y, Z, aG, g, r, I, aH, J int32
	var aI, aJ, aa, aK, aL, t, ab, h, aM, u, aN, ac, ad, K, L, ae int32
	var af, aO, aP, ag, v, ah, w, ai, aQ, aj, ak, al, aR, am, i, j int32
	var k, l, n, aS, f, o, p, aT, aU, aV, aW, aX, aY, e, N, aZ int32
	var a0, x, O, a1, an, y, P, Q, R, a2, ao, ap, aq, ar, z, A int32
	var S, T, a3, a4, a5, as, U, B, C, a6, D, V, at, au, a7, E int32
	var s, a8, av, aw, W, X, ax, ay, a9, ba, az, F, aA, G, aB, bb int32
	var bc, bd, be, bf, bg int32
	c = 0
	aC = m.G0
	d = aC - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 5 <= uint32(q) {
		goto m
	}
	if q == 0 {
		f = c
		o = c
		p = c
		goto b
	}
	H = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 6 {
		goto n
	}
	Y = 1
	m.StepsLeft = b - 1
	Z = Fn678(m, H, Y)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if Z != 0 {
		g = Z
		goto j
	}
	i = 0
	j = 4
	k = Y
	l = H
	n = 9
c:
	m.StepsLeft = b - 1
	Fn661(m, n, k, i, j, l)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aU = Fn500(m, l0, p, aT, o)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		goto e
	}
	if f == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&4 != 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = 0
	A = ar + 20
	S = ar
	T = aq * 24
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		B = aq
		C = x
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if a3 != 0 {
		goto s
	}
	as = z
t:
	U = 24
	z = as
	A = A + U
	S = S + U
	T = T - U
	goto r
g:
	f = r
	o = t
	p = g
	goto b
m:
	m.StepsLeft = b - 1
	Fn660(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		i = 0
		j = c
		k = c
		l = c
		n = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
j:
	if q == 1 {
		goto u
	}
	r = l0 - -64
	I = 9
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH != 7 {
		goto v
	}
	if uint32(q) < 3 {
		f = r
		o = c
		p = g
		goto b
	}
	J = l0 + 80
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aI == 4 {
		goto w
	}
	aa = 3
	m.StepsLeft = b - 1
	aK = Fn685(m, J, d+28, aa)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto k
	}
	i = 0
	j = c
	k = aa
	l = J
	n = I
	goto c
n:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	g = aF
	goto j
u:
	f = 0
	o = c
	p = g
	goto b
v:
	i = 0
	j = 6
	k = 2
	l = r
	n = I
	goto c
k:
	if q != 4 {
		f = r
		o = c
		p = g
		goto b
	}
	t = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab == 8 {
		goto x
	}
	aj = ab
y:
	if aj&255 == 1 {
		f = r
		o = c
		p = g
		goto b
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	if al == ak {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = 4
	i = aR + 16
	j = c
	k = am
	l = t
	n = am
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ
	goto k
x:
	h = *(*int32)(unsafe.Add(a, _consts[79]))
	if h == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if u == h {
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aN&1 != 0 {
		goto A
	}
	ag = u
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(v == h)
	if v == h {
		w = ah
		goto h
	}
	if v != 0 {
		ag = v
		goto B
	}
	w = ah
h:
	ai = w
C:
	if ai != 0 {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	aj = aQ
	goto y
A:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ac == 0 {
		goto D
	}
	ad = ac + 1
	K = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = ad - 1
	ae = 0
	af = base.B2i32(L != ae)
	if L == ae {
		w = af
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+K)))
	if aP != h {
		ad = L
		K = K + 4
		goto E
	}
	w = af
	goto h
D:
	ai = 0
	goto C
z:
	i = ak
	j = 19
	k = 4
	l = t
	n = I
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10215564
	aW = *(*int32)(unsafe.Add(a, _consts[95]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn769(m, aW, aX, 8418480, 6, d+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
d:
	be = *(*int32)(unsafe.Add(a, _consts[96]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	m.StepsLeft = b - 1
	Fn668(m, 2, 8529792, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = a6
	V = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, _consts[95]))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn769(m, bb, bc, 8418480, 6, f)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = a0
	C = aZ
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if O == N {
		B = N
		C = x
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = 0
	y = an
	P = O << 4
	Q = an
	R = a1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto I
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if a2 != 0 {
		goto J
	}
	ao = y
K:
	ap = 16
	y = ao
	P = P - ap
	Q = Q + 1
	R = R + ap
	goto H
I:
	B = O
	C = x
	goto f
J:
	if y != Q {
		goto d
	}
	ao = y + 1
	goto K
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a4 != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A-4)))
	if a5 != z {
		goto d
	}
	as = z + 1
	goto t
G:
	at = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D+at))))
	if au != at {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	if E == s {
		goto l
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if a8&1 != 0 {
		goto M
	}
	az = E
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = base.B2i32(F == s)
	if F == s {
		G = aA
		goto i
	}
	if F != 0 {
		az = F
		goto N
	}
	G = aA
i:
	aB = G
O:
	if aB == 0 {
		goto d
	}
l:
	D = C<<1&8 ^ 24 + D
	V = V - 1
	goto F
L:
	if au == 0 {
		goto l
	}
	goto d
M:
	av = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if av == 0 {
		goto P
	}
	aw = av + 1
	W = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aw - 1
	ax = 0
	ay = base.B2i32(X != ax)
	if X == ax {
		G = ay
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+288))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+W)))
	if ba != s {
		aw = X
		W = W + 4
		goto Q
	}
	G = ay
	goto i
P:
	aB = 0
	goto O
}
func Fn2788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, T, c, j, B, U, x, V, W, C, D, X, y, Y, k, r int32
	var z, E, Z, aa, ab, ac, F, G, H, I, s, t, u, v, ad, g int32
	var e, f, ae, af, ag, ah, ai, J, K, aj, l, n, ak, al, am, L int32
	var o, an, ao, ap, aq, ar, N, w, as, at, h, O, au, p, av, aw int32
	var ax, ay, az, A, i, q, aA, aB, aC, P, aD, Q, aE, aF, R, aG int32
	var aH, aI, S, aJ, aK, aL, aM int32
	d = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-6) <= 4294967290 {
		goto m
	}
	x = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto n
	}
	C = 1
	m.StepsLeft = b - 1
	D = Fn678(m, x, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if D != 0 {
		y = D
		goto g
	}
	s = x
	t = 9
	u = 4
	v = C
d:
	m.StepsLeft = b - 1
	Fn661(m, t, v, 0, u, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g != 0 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ai&16 != 0 {
		l = 0
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[97]))
	if J != 0 {
		l = J
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = K
	l = K
e:
	if e == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ak != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4548(m, n+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
i:
	L = y + 16
	if f == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if an != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4548(m, o+8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 6
	aq = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = 0
	m.StepsLeft = b - 1
	w = Fn798(m, L, Y, 8, ar|1, N, N, l, c+20, c+28)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, l)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == 0 {
		goto r
	}
	if h == 0 {
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aI - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+64)))
	aM = aL | 16
	*(*uint16)(unsafe.Add(a, uint32(w)+64)) = uint16(aM)
	goto h
m:
	B = 1
	m.StepsLeft = b - 1
	Fn660(m, B, 5)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		s = d
		t = B
		u = d
		v = d
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if j == 1 {
		g = d
		e = d
		f = d
		goto b
	}
	k = l0 - -64
	if uint32(j) < 3 {
		g = d
		e = k
		f = d
		goto b
	}
	r = l0 + 80
	if j == 3 {
		g = d
		e = k
		f = r
		goto b
	}
	z = l0 + 96
	E = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Z == E {
		goto s
	}
	m.StepsLeft = b - 1
	ab = Fn685(m, z, c+24, 4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto k
	}
	s = z
	t = 9
	u = d
	v = E
	goto d
n:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W
	goto g
k:
	F = 5
	if j != F {
		g = d
		e = k
		f = r
		goto b
	}
	G = l0 + 112
	H = 9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if I == H {
		goto t
	}
	if I == 1 {
		g = d
		e = k
		f = r
		goto b
	}
	s = G
	t = H
	u = 15
	v = F
	goto d
s:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	goto k
t:
	g = G
	e = k
	f = r
	goto b
o:
	af = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	ag = Fn84(m, g, 8398808, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = ag
	goto e
p:
	m.StepsLeft = b - 1
	Fn758(m, n, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
q:
	m.StepsLeft = b - 1
	Fn760(m, o)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if h != 0 {
		goto u
	}
	O = 8436672
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8568812, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if av != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4548(m, p+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 4
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = az
l:
	A = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(f == A)|base.B2i32(i == A) == A {
		goto x
	}
	if i == 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
u:
	O = h + 16
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn758(m, p, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto l
x:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aA != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4548(m, q+8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aD&64 != 0 {
		goto z
	}
	Q = 262
A:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Q
	goto c
y:
	m.StepsLeft = b - 1
	Fn761(m, q, i)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
z:
	Q = 6
	goto A
}
func Fn2794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, c, i, T, s, U, V, l, W, X, Y, Z, t, u, v int32
	var w, x, aa, y, ab, n, ac, ad, ae, af, z, A, B, ag, o, C int32
	var ah, ai, D, E, F, aj, ak, G, p, q, al, am, H, an, ao, I int32
	var J, K, L, d, e, f, g, ap, h, N, r, aq, ar, as, at, O int32
	var P, au, j, Q, av, aw, ax, ay, az, aA, aB, aC, aD, R, aE int32
	k = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto m
	}
	s = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 9 {
		goto n
	}
o:
	t = 1
	u = *(*int32)(unsafe.Add(a, _consts[32]))
	if u != 0 {
		goto p
	}
	v = 9
q:
	if u != 0 {
		goto r
	}
	w = 14
s:
	d = s
	e = v
	f = t
	g = w
b:
	m.StepsLeft = b - 1
	Fn661(m, e, f, 0, g, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if r != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	if O != 0 {
		j = O
		goto f
	}
	m.StepsLeft = b - 1
	P = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = P
	j = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= 0 {
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn3042(m, y, Q, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 <= av {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2954(m, j)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8461467, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	r = N
	goto e
c:
	if G == 0 {
		r = h
		goto e
	}
	N = h
	goto h
m:
	m.StepsLeft = b - 1
	Fn660(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = k
		e = 1
		f = k
		g = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	x = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 9 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	if z != 0 {
		goto w
	}
	A = 9
x:
	if z != 0 {
		goto y
	}
	B = 14
z:
	d = x
	e = A
	f = 2
	g = B
	goto b
n:
	V = *(*int32)(unsafe.Add(a, _consts[99]))
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == Y {
		goto i
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
p:
	v = t
	goto q
r:
	w = 0
	goto s
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == 2 {
		goto A
	}
	o = l0 + 80
	C = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ah - C {
	case 0:
		D = 0
		E = C
		goto k
	default:
	case 3:
		goto B
	}
	F = 3
	m.StepsLeft = b - 1
	aj = Fn685(m, o, c+12, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto C
	}
	G = 0
D:
	p = 0
	if uint32(i) < 4 {
		h = p
		goto c
	}
	q = l0 + 96
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if al == 4 {
		goto E
	}
	H = 4
	m.StepsLeft = b - 1
	an = Fn685(m, q, c+8, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto l
	}
	d = q
	e = 9
	f = H
	g = 0
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == ac {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ad == ae {
		goto j
	}
	m.StepsLeft = b - 1
	Fn667(m, 2, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
w:
	A = 1
	goto x
y:
	B = 0
	goto z
A:
	N = 0
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	G = E
	goto D
B:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	D = ai
	E = 0
	goto k
C:
	d = o
	e = 9
	f = F
	g = 1
	goto b
l:
	I = 5
	if i != I {
		h = p
		goto c
	}
	J = l0 + 112
	K = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if L == K {
		goto F
	}
	if L == 1 {
		h = p
		goto c
	}
	d = J
	e = K
	f = I
	g = 15
	goto b
E:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	goto l
F:
	h = J
	goto c
t:
	ar = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	as = Fn84(m, r, 8398808, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = as
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aB = Fn3049(m, y, ag, aA, c+4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	R = 4
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	m.StepsLeft = b - 1
	Fn2954(m, j)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
G:
	R = 2
	goto H
}
func Fn2819(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, as, H, at, I, t, J, au, K, L, N, O, av, aw, ax, j int32
	var ay, u, h, P, p, Q, az, aA, i, R, k, c, S, T, l, U int32
	var f, v, w, x, n, y, V, z, aB, aC, aD, aE, aF, aG, o, W int32
	var A, aH, q, B, aI, aJ, X, Y, aK, aL, Z, C, aM, aN, D, aa int32
	var aO, aP, aQ, aR, aS, ab, d, ac, aT, aU, aV, aW, aX, ad, ae, E int32
	var af, r, ag, ah, aY, aZ, e, a0, a1, a2, a3, ai, a4, a5, aj, ak int32
	var F, al, s, am, an, a6, a7, ao, a8, g, a9, ap, ba, bb, bc, aq int32
	var bd int32
	var ar int64
	G = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != G {
		goto h
	}
	t = l0 + 48
	J = 9
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == J {
		goto i
	}
	K = 1
	L = J
	N = t
	O = 14
j:
	m.StepsLeft = b - 1
	Fn661(m, L, K, 0, O, N)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	j = Fn83(m, aw, 8438741, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
h:
	H = 1
	m.StepsLeft = b - 1
	Fn660(m, H, H)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		I = 0
		K = I
		L = G
		N = 0
		O = I
		goto j
	}
a:
	m.StepsLeft = b
	return
c:
	aq = 0
	m.StepsLeft = b - 1
	Fn6150(m, aq, 2, 8470042, aq)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if u != 0 {
		goto m
	}
n:
	goto c
o:
	P = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if u == h+8 {
		goto p
	}
	p = 4096
q:
	if P&p != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = P | p
	aA = m.G0
	i = aA - 16
	m.G0 = i
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(i))) = ar
	R = -1
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if k == 0 {
		g = R
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if c == 0 {
		g = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	T = c + 8
	if k == T {
		goto s
	}
	l = 4096
t:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S | l
	U = S & l
	v = i + 8
	x = i
	y = j
	z = 2
	f = v
	w = x
	n = y
	V = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aG&(l^-1) | U
	o = 0
	W = f
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A != 0 {
		goto x
	}
	q = 0
	if o == q {
		g = q
		goto b
	}
	if k == T {
		goto y
	}
	if k != c+24 {
		g = q
		goto b
	}
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		g = q
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	ai = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, a1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 < ai {
		goto A
	}
B:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al == 0 {
		s = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	s = F
d:
	if s == 0 {
		goto D
	}
	an = s
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a6
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto z
m:
	h = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if h != 0 {
		goto o
	}
	goto n
p:
	p = 2048
	goto q
r:
	Q = 0
	m.StepsLeft = b - 1
	Fn6150(m, Q, 2, 8510405, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
b:
	m.G0 = i + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = a9 & (p ^ ap)
	if g == ap {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn79(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1352(m, j)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto l
s:
	l = 2048
	goto t
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a8&(l^-1) | U
	g = ao
	goto b
G:
	ao = 0
	goto e
H:
	ao = -1
	goto e
v:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, n, f, w, 0, V)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	switch aD {
	case 0:
		goto H
	case 1:
		goto G
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(n)+24))
	v = w
	x = f
	y = aF
	z = 0
	f = v
	w = x
	n = y
	V = z
	goto u
x:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+16))
	o = aH + o
	W = A
	goto w
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if B <= 0 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	X = aJ - B
	if X != 0 {
		goto J
	}
K:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Z = aL - aK
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Z
	C = Z
L:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(aM-C) < uint32(o) {
		goto M
	}
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ac != 0 {
		goto O
	}
P:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aW + aX
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == 0 {
		r = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	r = E
g:
	if r == 0 {
		goto R
	}
	ah = r
S:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aY
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
I:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	C = aI
	goto L
J:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	base.MemoryCopy(m, Y, B+Y, X)
	goto K
M:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+124))
	D = aN + (o + C)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aO&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	aR = Fn4874(m, aa, D)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ab = aR
V:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ab
	goto f
U:
	m.StepsLeft = b - 1
	aP = Fn4879(m, aa, D)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ab = aP
	goto V
N:
	g = 0
	goto b
O:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aT+aU, aV, ac)
	goto P
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	r = ae
	goto g
R:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 0 {
		goto T
	}
	ah = ag
	goto S
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a5 + ai
	goto B
C:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	s = ak
	goto d
D:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if am == 0 {
		goto F
	}
	an = am
	goto E
}
func Fn2820(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aM, i, V, aN, W, aO, aP, C, aQ, aR, aS, aT, X, Y, Z int32
	var aa, D, c, aU, aV, ab, aW, aX, ac, E, aY, aZ, ad, ae, a0, af int32
	var ag, ah, F, G, H, I, a1, J, a2, f, d, ai, a3, a4, e, h int32
	var a5, aj, ak, k, a6, al, K, a7, a8, am, an, L, ao, ap, a9, v int32
	var ba, l, bb, bc, bd, n, N, aq, be, bf, g, o, ar, as, at, bg int32
	var bh, bi, au, av, w, aw, ax, p, x, bj, ay, az, q, bk, aA, O int32
	var bl, bm, aB, aC, P, aD, aE, bn, y, bo, r, bp, bq, br, s, z int32
	var t, aF, bs, bt, bu, bv, aG, Q, R, S, A, bw, bx, aH, T, u int32
	var j, by, aI, aJ, bz, bA, bB, bC, B, bD, aK, aL, bE int32
	U = 0
	aM = m.G0
	i = aM - 16
	m.G0 = i
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V&-2 != 2 {
		goto q
	}
	W = l0 + 48
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aO == 9 {
		goto r
	}
s:
	X = 1
	Y = *(*int32)(unsafe.Add(a, _consts[32]))
	if Y != 0 {
		goto t
	}
	Z = 9
u:
	if Y != 0 {
		goto v
	}
	aa = 14
w:
	F = Z
	G = aa
	H = W
	I = X
e:
	m.StepsLeft = b - 1
	Fn661(m, F, I, 0, G, H)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	m.G0 = i + 16
	m.StepsLeft = b
	return
g:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ai < 0 {
		goto x
	}
	if ai == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e == 0 {
		goto b
	}
	if d != 0 {
		goto A
	}
	aq = 0
B:
	be = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	g = be - bf
	o = aq
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto C
	}
	if uint32(e) <= uint32(g) {
		t = o
		goto i
	}
	ar = e - g
	as = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(ar) < uint32(as) {
		goto D
	}
	at = as
E:
	m.StepsLeft = b - 1
	bg = Fn3027(m, c, at+g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == -1 {
		goto F
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)+120))
	av = *(*int32)(unsafe.Add(a, uint32(c)+116))
	w = au - av
	if base.B2i32(d == 0)|base.B2i32(w == g) != 0 {
		goto H
	}
	aw = g - (d - 1)
	ax = 0
	if uint32(g) < uint32(aw) {
		goto I
	}
	p = aw
J:
	x = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+116))
	az = bj - ay
	if uint32(az) < uint32(e) {
		goto K
	}
	q = e
L:
	if uint32(q) <= uint32(p) {
		s = x
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aA = bk + ay
	O = aA + p
	if d == 1 {
		goto M
	}
	aB = q - p
	if uint32(aB) < uint32(d) {
		s = x
		goto c
	}
	aC = q + aA
	if base.B2i32(1023 < uint32(aB))&base.B2i32(9 <= uint32(d)) == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	br = Fn4632(m, O, f, d, aC)
	a = m.M
	b = m.StepsLeft
	s = br
c:
	z = s
j:
	if z == 0 {
		g = w
		o = ax
		goto h
	}
	t = z
i:
	if t != 0 {
		goto O
	}
	aF = 0
P:
	if aF == 0 {
		goto Q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	T = 1
	u = t - (bu + bv)
k:
	m.StepsLeft = b - 1
	j = Fn4884(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aI = j + 16
	m.StepsLeft = b - 1
	aJ = Fn3029(m, c, aI, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aJ
	if T != 0 {
		goto R
	}
S:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ))) = uint8(bC)
	B = j
T:
	if B != 0 {
		goto U
	}
	aL = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL
	m.StepsLeft = b - 1
	Fn2956(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto f
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f = J + 16
	d = a2
	goto g
q:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		F = 1
		G = 0
		H = U
		I = U
		goto e
	}
a:
	m.StepsLeft = b
	return
m:
	D = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aU == 4 {
		goto W
	}
	ab = 2
	m.StepsLeft = b - 1
	aW = Fn685(m, D, i+12, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto n
	}
	af = D
	ag = ab
	ah = 0
X:
	F = 9
	G = ah
	H = af
	I = ag
	goto e
r:
	aP = *(*int32)(unsafe.Add(a, _consts[99]))
	C = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aP == aQ {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, _consts[100]))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR == aS {
		goto m
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto s
t:
	Z = X
	goto u
v:
	aa = 0
	goto w
n:
	if V == 2 {
		goto Y
	}
	E = l0 + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aY == 6 {
		goto Z
	}
	ad = 3
	m.StepsLeft = b - 1
	ae = Fn678(m, E, ad)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ae != 0 {
		J = ae
		goto l
	}
	af = E
	ag = ad
	ah = 4
	goto X
W:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aV
	goto n
Y:
	ac = 0
	f = ac
	d = ac
	goto g
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	J = aZ
	goto l
x:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 8192
	goto z
b:
	B = 0
	goto T
A:
	h = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ak = a5 - aj
	if uint32(ak) < uint32(e) {
		goto aa
	}
	k = e
ab:
	if uint32(k) <= uint32(h) {
		n = h
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	al = a6 + aj
	K = al + h
	if d == 1 {
		goto ac
	}
	am = k - h
	if uint32(am) < uint32(d) {
		n = h
		goto d
	}
	an = k + al
	if base.B2i32(1023 < uint32(am))&base.B2i32(9 <= uint32(d)) == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bd = Fn4632(m, K, f, d, an)
	a = m.M
	b = m.StepsLeft
	n = bd
d:
	N = n
o:
	aq = N
	goto B
aa:
	k = ak
	goto ab
ac:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	a8 = Fn6379(m, K, a7, k-h)
	a = m.M
	b = m.StepsLeft
	N = a8
	goto o
ad:
	L = 1
	ao = an - d
	ap = d - L
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ap))))
	v = K
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) < uint32(v) {
		n = h
		goto d
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	l = Fn6379(m, v, ba, ao+L-v)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		n = h
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l+ap))))
	if a9 != bb {
		goto af
	}
	m.StepsLeft = b - 1
	bc = Fn6380(m, f+L, l+1, d-2)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		N = l
		goto o
	}
af:
	v = l + 1
	goto ae
ag:
	A = R - S
	if base.B2i32(d == 0)&base.B2i32(uint32(e) <= uint32(A)) != 0 {
		T = Q
		u = e
		goto k
	}
	if uint32(A) < uint32(e) {
		goto ah
	}
ai:
	if R == S {
		goto aj
	}
ak:
	if uint32(A) < uint32(e) {
		goto al
	}
	aH = e
am:
	T = Q
	u = aH
	goto k
p:
	goto ag
H:
	aG = 0
	if g != w {
		g = w
		o = aG
		goto h
	}
	Q = aG
	R = au
	S = av
	goto p
C:
	t = o
	goto i
D:
	at = ar
	goto E
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if bi&2 != 0 {
		goto b
	}
	goto G
I:
	p = ax
	goto J
K:
	q = az
	goto L
M:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	bm = Fn6379(m, O, bl, q-p)
	a = m.M
	b = m.StepsLeft
	z = bm
	goto j
N:
	P = 1
	aD = aC - d
	aE = d - P
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f+aE))))
	y = O
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(y) {
		s = x
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	r = Fn6379(m, y, bo, aD+P-y)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		s = x
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r+aE))))
	if bn != bp {
		goto ao
	}
	m.StepsLeft = b - 1
	bq = Fn6380(m, f+P, r+1, d-2)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		z = r
		goto j
	}
ao:
	y = r + 1
	goto an
O:
	aF = d
	goto P
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Q = base.B2i32(t != 0)
	R = bt
	S = bs
	goto p
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if bw&8 == 0 {
		goto b
	}
	goto ai
aj:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if bx&8 != 0 {
		goto b
	}
	goto ak
al:
	aH = A
	goto am
R:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bA + d
	bB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bB + d
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bD&64 != 0 {
		goto ap
	}
	aK = 262
aq:
	aL = aK
	goto V
ap:
	aK = 6
	goto aq
}
func Fn2840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, G, p, H, I, J, K, q, L, N, r, s, t, O, k int32
	var P, Q, l, n, R, S, T, U, f, V, W, u, X, d, v, Y int32
	var w, Z, e, x, aa, y, ab, ac, ad, ae, af, g, ag, ah, z, ai int32
	var h, aj, ak, A, al, am, an, i, ao, ap, B, aq, j, ar, as, C int32
	var at, D, au, av, aw, E, ax, ay, az, aA, aB, aC, F int32
	_, _ = K, N
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	if c != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4463(m, 11290644)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if J != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn6305(m, 6, 8542104)
	a = m.M
	b = m.StepsLeft
	q = 0
	m.StepsLeft = b - 1
	L = Fn6305(m, q, 8559520)
	a = m.M
	b = m.StepsLeft
	if L == q {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	if r != 0 {
		goto q
	}
	s = 28076628
	*(*int32)(unsafe.Add(a, _consts[91])) = s
	t = s
r:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O != 0 {
		goto s
	}
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(T)
t:
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(U)
f:
	f = *(*int32)(unsafe.Add(a, _consts[106]))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[106])) = 0
e:
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	if d != 0 {
		goto u
	}
v:
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if e != 0 {
		goto w
	}
x:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if ac != 0 {
		goto y
	}
z:
	ae = *(*int32)(unsafe.Add(a, _consts[109]))
	if ae != 0 {
		goto A
	}
B:
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	if g != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	if h != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	am = *(*int32)(unsafe.Add(a, _consts[114]))
	if am != 0 {
		goto G
	}
H:
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	if i != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[117]))
	if j != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	if D != 0 {
		goto M
	}
N:
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	if E != 0 {
		goto O
	}
P:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if aA != 0 {
		goto Q
	}
h:
	m.StepsLeft = b - 1
	Fn4547(m, 11291056)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = -1
	F = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = F
	m.StepsLeft = b
	return F
m:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto R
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
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	goto n
R:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	N = Fn6305(m, 0, 8542104)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	t = r
	goto r
s:
	m.StepsLeft = b - 1
	k = Fn6303(m, 14)
	a = m.M
	b = m.StepsLeft
	P = 1
	*(*uint16)(unsafe.Add(a, _consts[104])) = uint16(P)
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn6393(m, k)
	a = m.M
	b = m.StepsLeft
	l = 10216800
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	R = Fn6393(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn4594(m, k, Q, n, R)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		l = l + 4
		goto S
	}
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	if v&128 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[107])) = 0
	goto v
T:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	goto x
U:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	m.StepsLeft = b - 1
	Fn4547(m, 11208064)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn1268(m, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[124])) = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	goto B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
	goto D
E:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1268(m, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	goto H
I:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ao&64 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	goto J
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ar&64 != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	goto L
M:
	m.StepsLeft = b - 1
	Fn72(m, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Fn4827(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn4463(m, E)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	Fn4827(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1885(m, 11211212, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ba, c, C, Z, bb, o, bc, aa, ab, bd, ac, be, e, ad, ae int32
	var p, bf, q, bg, r, bh, s, bi, D, f, af, ag, ah, ai, E, aj int32
	var ak, al, F, am, an, bj, i, ao, ap, aq, t, G, bk, bl, ar, as int32
	var at, bm, bn, u, H, au, bo, bp, av, aw, ax, bq, br, g, j, ay int32
	var az, aA, bs, v, d, aB, w, bt, aC, I, k, J, l, K, aD, bu int32
	var bv, L, aE, aF, aG, N, O, bw, bx, by, bz, bA, bB, aH, bC, bD int32
	var aI, aJ, bE, aK, aL, bF, bG, bH, bI, P, aM, aN, bJ, bK, Q, aO int32
	var aP, aQ, R, aR, bL, bM, n, bN, aS, bO, S, bP, T, U, aT, bQ int32
	var V, aU, aV, bR, bS, x, aW, bT, W, X, aX, aY, aZ, a0, a1, bU int32
	var bV, bW, bX, bY, bZ, b0, a2, a3, a4, a5, a6, b1, b2, b3, b4, Y int32
	var b5, a7, a8, y, z, A, B, b6 int32
	var a9, b7, b8 int64
	_, _, _, _ = bG, bN, bT, bY
	h = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-4) <= 4294967292 {
		goto o
	}
	o = l0 + 48
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bc != 6 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac != 0 {
		e = ac
		goto g
	}
	be = *(*int32)(unsafe.Add(a, 12))
	ap = 0
	aq = be
q:
	t = 1
	if C == t {
		g = t
		j = t
		goto f
	}
	G = l0 - -64
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch bk - 1 {
	case 0:
		ar = 0
		as = t
		goto h
	default:
	case 3:
		goto r
	}
	at = 2
	m.StepsLeft = b - 1
	bm = Fn685(m, G, c+44, at)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		a7 = at
		a8 = G
		goto i
	}
	u = 0
s:
	if C != 3 {
		goto t
	}
	H = l0 + 80
	au = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch bo - au {
	case 0:
		av = au
		aw = 0
		goto j
	default:
	case 3:
		goto u
	}
	ax = 3
	m.StepsLeft = b - 1
	bq = Fn685(m, H, c+40, ax)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		a7 = ax
		a8 = H
		goto i
	}
	g = 0
	j = u
f:
	if aq == 0 {
		goto v
	}
	ay = g & j
	if ay != 0 {
		v = 0
		goto k
	}
	az = 1
	aA = j ^ az
	if g&aA == az {
		goto w
	}
	if aA|g == 0 {
		goto x
	}
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b7
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b8
	v = c + 24
k:
	d = ap + 16
	aB = 0
	m.StepsLeft = b - 1
	w = Fn3058(m, d, aB, aB)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if w == 11198096 {
		goto y
	}
	if w == 0 {
		goto l
	}
z:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+40))
	if aH == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bC = m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, d, 1, v, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto A
	}
	aI = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn661(m, y, z, 0, B, A)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
o:
	Z = 1
	m.StepsLeft = b - 1
	Fn660(m, Z, 3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb == 0 {
		y = Z
		z = h
		A = h
		B = h
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	ad = 16
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + ad
	if p&3 == 0 {
		f = p
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bf == 0 {
		goto C
	}
	q = e + 17
	if q&3 == 0 {
		f = q
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bg == 0 {
		i = q
		goto e
	}
	r = e + 18
	if r&3 == 0 {
		f = r
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bh == 0 {
		i = r
		goto e
	}
	s = e + 19
	if s&3 == 0 {
		f = s
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bi == 0 {
		i = s
		goto e
	}
	D = e + 20
	if D&3 != 0 {
		i = D
		goto e
	}
	f = D
d:
	af = f - 5
	ag = f - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	E = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = E
		goto D
	}
	al = ai
	F = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bj != 0 {
		al = an
		F = F + am
		goto E
	}
	i = an
e:
	ao = i - p
F:
	if ae == ao {
		ap = e
		aq = ae
		goto q
	}
	y = 9
	z = 1
	A = o
	B = ad
	goto c
p:
	aa = 1
	m.StepsLeft = b - 1
	ab = Fn678(m, o, aa)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ab != 0 {
		e = ab
		goto g
	}
	y = 9
	z = aa
	A = o
	B = 16
	goto c
C:
	ao = 0
	goto F
i:
	y = 9
	z = a7
	A = a8
	B = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	u = as
	goto s
r:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	ar = bl
	as = 0
	goto h
t:
	g = 1
	j = u
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aw
	g = av
	j = u
	goto f
u:
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	av = 0
	aw = bp
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	a9 = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	v = c + 24
	goto k
x:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8440986, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
G:
	bI = m.G0
	P = bI - 16
	m.G0 = P
	m.StepsLeft = b - 1
	aM = Fn6245(m, d, P+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	aN = -1
	if aM == aN {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[126]))
	bK = m.G0
	Q = bK - 96
	m.G0 = Q
	m.StepsLeft = b - 1
	aO = Fn6239(m, aM, 1, bJ, Q+32)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto I
	}
	aP = 0
J:
	m.G0 = Q + 96
	aQ = aP
K:
	m.G0 = P + 16
	if aQ != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	b0 = Fn6255(m, d, v)
	a = m.M
	b = m.StepsLeft
	if b0 == -1 {
		goto N
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn2898(m, Y, Y, Y)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
l:
	if ay == 0 {
		goto O
	}
	aK = 0
	m.StepsLeft = b - 1
	aL = Fn3062(m, d, 8519166, 8, aK, aK)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aL != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if aC != 0 {
		goto Q
	}
	aG = d
R:
	N = aG
	O = 0
m:
	m.StepsLeft = b - 1
	bw = Fn6299(m, O)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	m.StepsLeft = b - 1
	by = Fn6299(m, bx)
	a = m.M
	b = m.StepsLeft
	if bw-by == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bz = Fn1387(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Q:
	I = 8565105
	k = d
	J = 6
	l = aC
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aD = 0
	if base.B2i32(K == aD)|base.B2i32(J == aD) != 0 {
		N = k
		O = l
		goto m
	}
	if l != K {
		goto T
	}
U:
	L = 1
	aE = k + L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aF != 0 {
		I = I + L
		k = aE
		J = J - L
		l = aF
		goto S
	}
	aG = aE
	goto R
T:
	m.StepsLeft = b - 1
	bu = Fn6299(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn6299(m, K)
	a = m.M
	b = m.StepsLeft
	if bu != bv {
		N = k
		O = l
		goto m
	}
	goto U
A:
	aI = 3
	goto B
O:
	aJ = 0
	m.StepsLeft = b - 1
	Fn6150(m, aJ, 2, 8461603, aJ)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	m.StepsLeft = b - 1
	bG = Fn3023(m, aL, 3)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
H:
	*(*int32)(unsafe.Add(a, _consts[64])) = 44
	aQ = aN
	goto K
V:
	aP = -1
	goto J
I:
	*(*int32)(unsafe.Add(a, _consts[64])) = aO
	goto V
L:
	R = 8396625
	aR = 0
	bL = int32(*(*int8)(unsafe.Add(a, _consts[128])))
	m.StepsLeft = b - 1
	bM = Fn6379(m, 8519534, bL, 4)
	a = m.M
	b = m.StepsLeft
	if bM == aR {
		goto W
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	bN = base.B2i32(n == 114)
	if n == 114 {
		goto X
	}
	aS = 268435456
Y:
	m.StepsLeft = b - 1
	bO = Fn6384(m, R, 43)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto Z
	}
	S = aS
aa:
	m.StepsLeft = b - 1
	bP = Fn6384(m, R, 120)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		goto ab
	}
	T = S
ac:
	if n == 114 {
		goto ad
	}
	U = T | 4096
ae:
	if n == 119 {
		goto af
	}
	aT = U
ag:
	bQ = m.G0
	V = bQ - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aU = Fn6245(m, d, V+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	aV = -1
	if aU == aV {
		goto ah
	}
	bR = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	bS = Fn6241(m, aU, bR, aT|base.B2i32(n == 97))
	a = m.M
	b = m.StepsLeft
	x = bS
ai:
	m.G0 = V + 16
	if x < 0 {
		W = aR
		goto n
	}
	m.StepsLeft = b - 1
	aW = Fn6336(m, x, R)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		W = aW
		goto n
	}
	m.StepsLeft = b - 1
	bT = Fn6233(m, x)
	a = m.M
	b = m.StepsLeft
	W = 0
n:
	X = W
aj:
	if X == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bY = Fn6345(m, X)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto M
W:
	*(*int32)(unsafe.Add(a, _consts[64])) = 28
	X = 0
	goto aj
X:
	aS = 67108864
	goto Y
Z:
	S = 335544320
	goto aa
ab:
	T = S | 16384
	goto ac
ad:
	U = T
	goto ae
af:
	aT = U | 32768
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[64])) = 44
	x = aV
	goto ai
ak:
	aX = *(*int32)(unsafe.Add(a, _consts[64]))
	aY = *(*int32)(unsafe.Add(a, _consts[91]))
	if aY == 0 {
		goto al
	}
	a0 = aY
am:
	if uint32(aX) <= 76 {
		goto an
	}
	a1 = 0
ao:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[129]))))
	bV = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	m.StepsLeft = b - 1
	bW = Fn6301(m, bU+10453308, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8430990, c+16)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
al:
	aZ = 28076628
	*(*int32)(unsafe.Add(a, _consts[91])) = aZ
	a0 = aZ
	goto am
an:
	a1 = aX
	goto ao
N:
	a2 = *(*int32)(unsafe.Add(a, _consts[64]))
	a3 = *(*int32)(unsafe.Add(a, _consts[91]))
	if a3 == 0 {
		goto ap
	}
	a5 = a3
aq:
	if uint32(a2) <= 76 {
		goto ar
	}
	a6 = 0
as:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[129]))))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.StepsLeft = b - 1
	b3 = Fn6301(m, b1+10453308, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8431883, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ap:
	a4 = 28076628
	*(*int32)(unsafe.Add(a, _consts[91])) = a4
	a5 = a4
	goto aq
ar:
	a6 = a2
	goto as
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, g, d, r, s, t, ak, f, i, u, v, w, x, j, al, y int32
	var e, am, an, ao, ap, z, A, B, C, D, E, F, aq, ar, G, H int32
	var as, I, J, K, L, h, k, N, O, P, Q, R, S, at, au, l int32
	var av, n, aw, ax, T, U, V, W, ay, az, X, aA, aB, Y, Z, aa int32
	var ab, aC, ac, ad, ae, af, ag, o, aD, aE, aF, ah, aG, aH, c int32
	var p, aI, q, ai int64
	aj = m.G0
	g = aj - 48
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ak
g:
	i = -2
	switch l1 - 1 {
	case 0:
		goto h
	default:
		c = i
	case 2:
		goto i
	case 5:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 13:
		goto n
	}
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
f:
	s = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if s < 0 {
		goto o
	}
	t = s
p:
	f = t
	goto g
o:
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	t = -1
	goto p
c:
	c = 0
	goto a
m:
	ag = -1
	if f == ag {
		c = ag
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	m.StepsLeft = b - 1
	aD = Fn6219(m, f, 3, g+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn712(m, l3, 8399123, 9, o)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn712(m, l3, 8510244, 7, base.B2i32(aD&4 == 0))
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	ah = 3
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn712(m, l3, 8474573, ah, int32(uint32(aG&8)>>(uint(ah)%32)))
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = o
	goto a
l:
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		c = i
		goto a
	}
n:
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		c = -1
		goto a
	}
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if n == 0 {
		c = -1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if aw != ax {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6405(m, n-24)
	a = m.M
	b = m.StepsLeft
x:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	c = T
	goto a
y:
	p = *(*int64)(unsafe.Add(a, uint32(d)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p < base.I64_extend_i32_u(K) {
		goto z
	}
	h = K
	q = p
A:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.I64_extend_i32_u(k) <= q-base.I64_extend_i32_u(h) {
		goto B
	}
	N = 0
C:
	if N == 0 {
		goto D
	}
	P = k
E:
	Q = -1
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(R) {
		c = Q
		goto a
	}
	S = R << 2
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[130])))
	au = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131])))
	m.StepsLeft = b - 1
	l = Fn6204(m, P, at, au, f, base.I64_extend_i32_u(h))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l
	if l == -1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	goto c
d:
	c = -1
	goto a
k:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto v
	default:
		c = i
		goto a
	}
j:
	z = -1
	if f == z {
		c = z
		goto a
	}
	if l3 == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto c
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	if l3 == 0 {
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		c = -1
		goto a
	}
h:
	u = -1
	if f == u {
		c = u
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	m.StepsLeft = b - 1
	w = Fn6219(m, f, 3, g+16)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto L
	}
	x = 4
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = w&-5 | x
	j = -1
	m.StepsLeft = b - 1
	al = Fn6219(m, f, 4, g)
	a = m.M
	b = m.StepsLeft
	if al == j {
		goto N
	}
	y = int32(uint32(w^j)>>2) & 1
O:
	c = y
	goto a
L:
	x = v
	goto M
N:
	y = j
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap | 64
	c = 0
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	an = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if an == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 10
P:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao | 64
	c = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am | 64
	c = 0
	goto a
H:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0|D&16 != 0 {
		goto Q
	}
	E = C
R:
	if E == 0 {
		goto S
	}
	J = C
T:
	if J == 0 {
		goto y
	}
	goto d
G:
	A = -1
	if f == A {
		goto U
	}
	B = 0
V:
	c = B
	goto a
U:
	B = A
	goto V
Q:
	E = D & 4
	goto R
S:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = ar
X:
	m.StepsLeft = b - 1
	H = Fn6224(m, G, d+32)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 0 {
		goto Y
	}
	I = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as&-5 | I
	J = H
	goto T
W:
	m.StepsLeft = b - 1
	aq = Fn6348(m, F)
	a = m.M
	b = m.StepsLeft
	G = aq
	goto X
Y:
	I = 0
	goto Z
z:
	L = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	aI = *(*int64)(unsafe.Add(a, uint32(d)+80))
	h = L
	q = aI
	goto A
B:
	N = k
	goto C
D:
	O = base.I32_wrap_i64(q) - h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = O
	P = O
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
	c = Q
	goto a
w:
	*(*int32)(unsafe.Add(a, _consts[64])) = 28
	goto x
u:
	m.StepsLeft = b - 1
	aA = Fn2938(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto aa
	}
	Y = 0
ab:
	c = Y
	goto a
t:
	W = 0
	m.StepsLeft = b - 1
	ay = Fn2938(m, l0, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto ac
	}
	X = W
ad:
	c = X
	goto a
s:
	U = -1
	if f == U {
		goto ae
	}
	V = 0
af:
	c = V
	goto a
ae:
	V = U
	goto af
b:
	m.StepsLeft = b
	return 0
ac:
	X = -1
	goto ad
aa:
	Y = -1
	goto ab
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab < 0 {
		c = -1
		goto a
	}
	ai = base.I64_extend_i32_u(ab)
	if uint64(ai) < 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	aC = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, f, ai)
	a = m.M
	b = m.StepsLeft
	ac = aC & 65535
	if ac != 0 {
		ad = ac
		goto e
	}
	ae = 0
ah:
	if ae != 0 {
		goto ai
	}
	af = 0
aj:
	c = af
	goto a
q:
	Z = -1
	if f == Z {
		goto ak
	}
	aa = 0
al:
	c = aa
	goto a
ak:
	aa = Z
	goto al
e:
	*(*int32)(unsafe.Add(a, _consts[64])) = ad
	ae = -1
	goto ah
ag:
	ad = 28
	goto e
ai:
	af = -1
	goto aj
}
func Fn2974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, cj, l, aE, ba, ck, X, cl, bb, bc, cm, bd, h, be, cn, Y int32
	var co, Z, cp, aa, cq, ab, cr, aF, v, bf, bg, bh, bi, aG, bj, bk int32
	var bl, aH, bm, bn, cs, D, bo, bp, ac, aI, ct, cu, bq, cv, cw, br int32
	var bs, bt, bu, E, F, G, H, cx, I, ad, cy, cz, cA, cB, cC, cD int32
	var bv, bw, cE, w, e, cF, cG, cH, cI, n, cJ, ae, cK, J, cL, bx int32
	var cM, cN, K, L, af, ag, by, N, bz, cO, cP, i, cQ, bA, f, bB int32
	var bC, d, ah, O, bD, aJ, aK, cR, aL, bE, bF, cS, bG, aM, bH, aN int32
	var o, j, ai, cT, aj, aO, ak, cU, al, aP, am, cV, bI, an, aQ, ao int32
	var cW, bJ, p, q, P, bK, cX, ap, aR, cY, bL, bM, bN, bO, aS, bP int32
	var aT, x, y, aq, bQ, cZ, bR, bS, ar, bT, bU, bV, bW, aU, aV, aW int32
	var aX, aY, aZ, as, Q, at, r, a0, R, z, s, S, T, a1, U, bX int32
	var bY, V, c, a2, bZ, c0, b0, A, k, au, c1, b1, av, a3, aw, c2 int32
	var b2, ax, a4, ay, c3, a5, az, a6, aA, c4, b3, b4, t, u, W, b5 int32
	var c5, aB, a7, c6, b6, b7, b8, b9, a8, ca, a9, B, C, aC, cb, c7 int32
	var cc, cd, aD, c8, ce, cf, cg, ch, c9, da, db, dc, ci int32
	_ = da
	g = 0
	cj = m.G0
	l = cj - 16
	m.G0 = l
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = g
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(aE-4) <= 4294967292 {
		goto w
	}
	X = l0 + 48
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cl != 6 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(b, uint32(X)))
	if bd != 0 {
		h = bd
		goto n
	}
	bp = 0
y:
	ac = 0
	if aE == 1 {
		I = ac
		goto d
	}
	aI = l0 - -64
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ct == 4 {
		goto z
	}
	bq = 2
	m.StepsLeft = a - 1
	cv = Fn685(m, aI, l+12, bq)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto o
	}
	E = aI
	F = 9
	G = ac
	H = bq
e:
	m.StepsLeft = a - 1
	Fn661(m, F, H, 0, G, E)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
k:
	m.G0 = l + 16
	m.StepsLeft = a
	return
d:
	ad = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if ad&-24 != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if I != 0 {
		goto B
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(l)+12)))
	if cD&16 != 0 {
		w = g
		goto l
	}
	bv = *(*int32)(unsafe.Add(b, _consts[97]))
	if bv != 0 {
		w = bv
		goto l
	}
	m.StepsLeft = a - 1
	bw = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[97])) = bw
	w = bw
l:
	m.StepsLeft = a - 1
	e = Fn3062(m, bp+16, 8519340, ad&1|8, 0, w)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if e == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	cH = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = cH
	m.StepsLeft = a - 1
	n = Fn3048(m, e, -1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if n == 0 {
		goto p
	}
	ae = n + 16
	cK = *(*int32)(unsafe.Add(b, uint32(n)+12))
	J = ae + cK
	if n == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(b, uint32(n)+12))
	K = cN
	L = n + 16
E:
	af = *(*int32)(unsafe.Add(b, uint32(e)+84))
	if af&4 != 0 {
		goto F
	}
	if af&8 != 0 {
		goto G
	}
	m.StepsLeft = a - 1
	cP = Fn6379(m, L, 10, K)
	b = m.M
	a = m.StepsLeft
	i = cP
f:
	if i == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(e)+84))
	bA = cQ & 8
	if bA != 0 {
		goto I
	}
	f = 10
J:
	bB = 0
	if ad&2 != 0 {
		goto K
	}
	aU = i
	aV = g
	aW = bB
	aX = g
	aY = f
	aZ = 0
q:
	Q = aU
	r = aZ
	R = ae
	s = aV
	T = aW
	U = aX
	as = Q
	at = r
	a0 = R
	z = s
	S = T
	a1 = U
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch at {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	if base.B2i32(z == J)|a1 != 0 {
		goto N
	}
	V = z
	c = J
	a2 = 0
	bZ = 1
O:
	if bZ&1 == 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn720(m, l1, S, V, c-V)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	b0 = S + 1
	A = aY & 255
	k = J - c
	au = 0
	if base.B2i32(c&3 == au)|base.B2i32(k == au) == au {
		goto Q
	}
	t = c
	u = k
	W = base.B2i32(k != au)
g:
	if W == 0 {
		goto r
	}
	b5 = A & 255
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(b5 == c5)|base.B2i32(uint32(u) < 4) == 0 {
		goto R
	}
	ca = t
	a9 = u
S:
	if a9 == 0 {
		goto r
	}
	B = ca
	C = a9
b:
	aC = B
	cb = C
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if A&255 == c7 {
		goto U
	}
	cc = 1
	cd = cb - cc
	if cd != 0 {
		aC = aC + cc
		cb = cd
		goto T
	}
r:
	aD = 0
V:
	if aD != 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(b, _consts[85]))
	ce = aD
	cf = c
	cg = b0
	ch = c8
W:
	Q = ce
	r = 2
	R = V
	s = cf
	T = cg
	U = ch
	as = Q
	at = r
	a0 = R
	z = s
	S = T
	a1 = U
	goto m
w:
	ba = 1
	m.StepsLeft = a - 1
	Fn660(m, ba, 3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck == 0 {
		E = g
		F = ba
		G = g
		H = g
		goto e
	}
a:
	m.StepsLeft = a
	return
n:
	be = 16
	cn = *(*int32)(unsafe.Add(b, uint32(h)+12))
	Y = h + be
	if Y&3 == 0 {
		v = Y
		goto h
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if co == 0 {
		goto X
	}
	Z = h + 17
	if Z&3 == 0 {
		v = Z
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cp == 0 {
		D = Z
		goto i
	}
	aa = h + 18
	if aa&3 == 0 {
		v = aa
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if cq == 0 {
		D = aa
		goto i
	}
	ab = h + 19
	if ab&3 == 0 {
		v = ab
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cr == 0 {
		D = ab
		goto i
	}
	aF = h + 20
	if aF&3 != 0 {
		D = aF
		goto i
	}
	v = aF
h:
	bf = v - 5
	bg = v - 4
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = 4
	bi = bf + bh
	aG = bg + bh
	bj = *(*int32)(unsafe.Add(b, uint32(aG)))
	bk = -2139062144
	if (16843008-bj|bj)&bk == bk {
		bf = bi
		bg = aG
		goto Y
	}
	bl = bi
	aH = aG
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = 1
	bn = bl + bm
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if cs != 0 {
		bl = bn
		aH = aH + bm
		goto Z
	}
	D = bn
i:
	bo = D - Y
aa:
	if cn == bo {
		bp = h
		goto y
	}
	E = X
	F = 9
	G = be
	H = 1
	goto e
x:
	bb = 1
	m.StepsLeft = a - 1
	bc = Fn678(m, X, bb)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if bc != 0 {
		h = bc
		goto n
	}
	E = X
	F = 9
	G = 16
	H = bb
	goto e
X:
	bo = 0
	goto aa
o:
	br = 3
	if aE != br {
		I = ac
		goto d
	}
	bs = l0 + 80
	bt = 9
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bu == bt {
		goto ab
	}
	if bu == 1 {
		I = ac
		goto d
	}
	E = bs
	F = bt
	G = 15
	H = br
	goto e
z:
	cu = *(*int32)(unsafe.Add(b, uint32(aI)))
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = cu
	goto o
ab:
	I = bs
	goto d
A:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8478545, 0)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto k
B:
	cA = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	cB = Fn84(m, I, 8398808, cA)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	w = cB
	goto l
C:
	m.StepsLeft = a - 1
	Fn2954(m, w)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto k
p:
	m.StepsLeft = a - 1
	da = Fn3023(m, e, 3)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2954(m, w)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto k
t:
	aU = bT
	aV = bU
	aW = bV
	aX = bW
	aY = f
	aZ = 2
	goto q
H:
	aU = i
	aV = J
	aW = 0
	aX = g
	aY = 10
	aZ = 1
	goto q
D:
	cL = *(*int32)(unsafe.Add(b, uint32(e)+120))
	bx = *(*int32)(unsafe.Add(b, uint32(e)+116))
	cM = *(*int32)(unsafe.Add(b, uint32(e)+108))
	K = cL - bx
	L = cM + bx
	goto E
F:
	m.StepsLeft = a - 1
	ag = Fn6379(m, L, 13, K)
	b = m.M
	a = m.StepsLeft
	by = 0
	m.StepsLeft = a - 1
	N = Fn6379(m, L, 10, K)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(ag == by)|base.B2i32(N == ag+1) == by {
		goto ac
	}
	if N == 0 {
		i = 0
		goto f
	}
ad:
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = af & -5
	i = N
	goto f
ac:
	if uint32(N) < uint32(ag) {
		goto ae
	}
	bz = 0
af:
	if bz != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = af&-13 | 8
	i = ag
	goto f
ae:
	bz = N
	goto af
G:
	m.StepsLeft = a - 1
	cO = Fn6379(m, L, 13, K)
	b = m.M
	a = m.StepsLeft
	i = cO
	goto f
I:
	f = 13
	goto J
K:
	bC = *(*int32)(unsafe.Add(b, _consts[85]))
	d = i
	ah = ae
	O = bB
	bD = bC
	aJ = bC
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bD != 0 {
		bT = d
		bU = ah
		bV = O
		bW = aJ
		goto t
	}
	aK = 0
	if bA != 0 {
		aL = aK
		goto u
	}
	if d == ae {
		aL = 0
		goto u
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(d-1))))
	aL = base.B2i32(cR == 13)
u:
	bE = aL + ah
	if bE == d {
		goto ah
	}
	bF = aK
ai:
	if bF == 0 {
		goto aj
	}
	aM = O
	bH = aK
	aN = aJ
ak:
	o = d + 1
	j = J - o
	ai = 0
	if base.B2i32(o&3 == ai)|base.B2i32(j == ai) == ai {
		goto al
	}
	p = o
	q = j
	P = base.B2i32(j != ai)
j:
	if P == 0 {
		goto v
	}
	bK = f & 255
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(bK == cX)|base.B2i32(uint32(q) < 4) == 0 {
		goto am
	}
	bP = p
	aT = q
an:
	if aT == 0 {
		goto v
	}
	x = bP
	y = aT
c:
	aq = x
	bQ = y
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if f&255 == cZ {
		goto ap
	}
	bR = 1
	bS = bQ - bR
	if bS != 0 {
		aq = aq + bR
		bQ = bS
		goto ao
	}
v:
	ar = 0
aq:
	if ar != 0 {
		d = ar
		ah = o
		O = aM
		bD = bH
		aJ = aN
		goto ag
	}
	bT = ar
	bU = o
	bV = aM
	bW = aN
	goto t
ah:
	bF = ad & 4
	goto ai
aj:
	m.StepsLeft = a - 1
	Fn720(m, l1, O, ah, d-bE)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(b, _consts[85]))
	aM = O + 1
	bH = bG
	aN = bG
	goto ak
al:
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if cT == f&255 {
		goto ar
	}
	aj = j - 1
	aO = 0
	ak = d + 2
	if base.B2i32(ak&3 == aO)|base.B2i32(aj == aO) != 0 {
		p = ak
		q = aj
		P = base.B2i32(aj != aO)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cU == f&255 {
		x = ak
		y = aj
		goto c
	}
	al = j - 2
	aP = 0
	ci = 3
	am = d + ci
	if base.B2i32(am&ci == aP)|base.B2i32(al == aP) != 0 {
		p = am
		q = al
		P = base.B2i32(al != aP)
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cV == f&255 {
		x = am
		y = al
		goto c
	}
	bI = 3
	an = j - bI
	aQ = 0
	ao = d + 4
	if base.B2i32(ao&bI == aQ)|base.B2i32(an == aQ) != 0 {
		p = ao
		q = an
		P = base.B2i32(an != aQ)
		goto j
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cW == f&255 {
		x = ao
		y = an
		goto c
	}
	bJ = j - 4
	p = d + 5
	q = bJ
	P = base.B2i32(bJ != 0)
	goto j
ar:
	x = o
	y = j
	goto c
am:
	ap = p
	aR = q
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = *(*int32)(unsafe.Add(b, uint32(ap)))
	bL = cY ^ bK*16843009
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		x = ap
		y = aR
		goto c
	}
	bN = 4
	bO = ap + bN
	aS = aR - bN
	if 3 < uint32(aS) {
		ap = bO
		aR = aS
		goto as
	}
	bP = bO
	aT = aS
	goto an
ap:
	ar = aq
	goto aq
s:
	Q = aD
	r = 0
	R = c
	s = c
	T = b0
	U = a2
	as = Q
	at = r
	a0 = R
	z = s
	S = T
	a1 = U
	goto m
N:
	m.StepsLeft = a - 1
	Fn4827(m, n)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto p
M:
	bY = *(*int32)(unsafe.Add(b, _consts[85]))
	V = a0
	c = z
	a2 = bY
	bZ = base.B2i32(bY == 0)
	goto O
L:
	bX = 1
	r = bX
	s = as + bX
	at = r
	z = s
	goto m
P:
	ce = as
	cf = V
	cg = S
	ch = a2
	goto W
Q:
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if c1 == A&255 {
		goto at
	}
	b1 = 1
	av = k - b1
	a3 = 0
	aw = c + b1
	if base.B2i32(aw&3 == a3)|base.B2i32(av == a3) != 0 {
		t = aw
		u = av
		W = base.B2i32(av != a3)
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if c2 == A&255 {
		B = aw
		C = av
		goto b
	}
	b2 = 2
	ax = k - b2
	a4 = 0
	ay = c + b2
	if base.B2i32(ay&3 == a4)|base.B2i32(ax == a4) != 0 {
		t = ay
		u = ax
		W = base.B2i32(ax != a4)
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if c3 == A&255 {
		B = ay
		C = ax
		goto b
	}
	a5 = 3
	az = k - a5
	a6 = 0
	aA = c + a5
	if base.B2i32(aA&a5 == a6)|base.B2i32(az == a6) != 0 {
		t = aA
		u = az
		W = base.B2i32(az != a6)
		goto g
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if c4 == A&255 {
		B = aA
		C = az
		goto b
	}
	b3 = 4
	b4 = k - b3
	t = c + b3
	u = b4
	W = base.B2i32(b4 != 0)
	goto g
at:
	B = c
	C = k
	goto b
R:
	aB = t
	a7 = u
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(aB)))
	b6 = c6 ^ b5*16843009
	b7 = -2139062144
	if (16843008-b6|b6)&b7 != b7 {
		B = aB
		C = a7
		goto b
	}
	b8 = 4
	b9 = aB + b8
	a8 = a7 - b8
	if 3 < uint32(a8) {
		aB = b9
		a7 = a8
		goto au
	}
	ca = b9
	a9 = a8
	goto S
U:
	aD = aC
	goto V
	goto s
}
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, T, x, U, l, n, y, i, j, V, d, W, z, A int32
	var X, B, Y, Z, aa, o, C, ab, ac, ad, D, ae, af, E, ag, F int32
	var ah, ai, aj, ak, G, al, k, am, H, an, ao, ap, aq, f, ar, as int32
	var p, q, I, at, au, J, av, K, aw, ax, L, ay, r, N, O, az int32
	var aA, aB, aC, P, aD, Q, aE, aF, R, s, aG, aH, t, u, aI, aJ int32
	var v, w, aK, aL, S, aM, aN, aO, g int32
	_, _ = an, az
	c = l0
	e = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	if e&40 == 0 {
		goto n
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if x != 0 {
		goto p
	}
	l = 0
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if n&32 == 0 {
		goto r
	}
s:
	i = 1
t:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	switch int32(uint32(j)>>1) & 3 {
	case 0:
		d = e
		goto g
	case 1:
		goto u
	default:
		g = h
	}
b:
	m.StepsLeft = b
	return g
v:
	A = 0
	if base.B2i32(i == A)|base.B2i32(j&96 != 64) == A {
		goto w
	}
	B = 0
	if B <= n {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Z = Fn3024(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
z:
	if d&8 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn79(m, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn77(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
d:
	if d&1 == 0 {
		f = h
		goto c
	}
	if i != 0 {
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if D&96 != 64 {
		goto h
	}
	ae = D & 65497
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	E = Fn6345(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E != 0 {
		goto A
	}
	F = o
B:
	m.StepsLeft = b
	return F
n:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if T&4 != 0 {
		g = h
		goto b
	}
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(x)+16))
	l = U
	goto q
r:
	y = 0
	if base.B2i32(e&8 == y)|base.B2i32(n&512 == y) != 0 {
		i = int32(uint32(e)>>2) & 1
		goto t
	}
	goto s
g:
	W = (j+2)&6 | j&65529
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(W)
	if base.B2i32(d&3 == 0)|base.B2i32(d&40 != 8) != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	c = z
	e = d&-106 | 65
	goto m
u:
	if e&32 == 0 {
		g = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if V != 0 {
		g = h
		goto b
	}
	d = e | 8
	goto g
i:
	goto v
w:
	X = j | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(X)
	m.StepsLeft = b
	return 0
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y == 0 {
		o = B
		goto z
	}
	goto y
a:
	m.StepsLeft = b
	return 0
c:
	if d&2 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ar != 0 {
		goto C
	}
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if K != 0 {
		goto D
	}
	L = p
E:
	m.StepsLeft = b - 1
	Fn1352(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ah != 0 {
		goto F
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	m.StepsLeft = b - 1
	G = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, base.B2i32(i == 0))
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if G != 0 {
		goto H
	}
	k = o
I:
	if i != 0 {
		f = k
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if am&96 != 32 {
		f = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if H == 0 {
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	an = Fn6345(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	aq = ap & 65439
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(aq)
	f = k
	goto c
A:
	F = E
	goto B
F:
	m.StepsLeft = b - 1
	Fn1962(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto G
H:
	k = G
	goto I
e:
	if l == 0 {
		g = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	Fn77(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = f
	goto b
C:
	m.StepsLeft = b - 1
	Fn1962(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
J:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, r, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aB != 0 {
		goto K
	}
L:
	P = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if P == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn72(m, P)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4827(m, Q)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if s != 0 {
		goto N
	}
	t = R
O:
	u = 0
	if base.B2i32(d&16 == u)|base.B2i32(t&1 == u) == u {
		goto P
	}
	v = t
Q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if w != 0 {
		goto R
	}
	S = v
S:
	if S&1 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q == 0 {
		goto J
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if I != 0 {
		goto U
	}
	J = q
V:
	m.StepsLeft = b - 1
	Fn1352(m, J)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
U:
	m.StepsLeft = b - 1
	Fn79(m, I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = au
	goto V
D:
	m.StepsLeft = b - 1
	Fn79(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = ax
	goto E
K:
	m.StepsLeft = b - 1
	Fn4547(m, c+48)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto L
M:
	m.StepsLeft = b - 1
	Fn6405(m, Q)
	a = m.M
	b = m.StepsLeft
	goto l
N:
	if R&1 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	t = aH
	goto O
W:
	m.StepsLeft = b - 1
	Fn6405(m, s)
	a = m.M
	b = m.StepsLeft
	goto X
P:
	m.StepsLeft = b - 1
	Fn4469(m, 11295788, 1713, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	v = aJ
	goto Q
R:
	if v&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4827(m, w)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	S = aL
	goto S
Y:
	m.StepsLeft = b - 1
	Fn6405(m, w)
	a = m.M
	b = m.StepsLeft
	goto Z
T:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn3125(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, q, y, z, W, l, o, A, B, C, D, c, E, F int32
	var h, X, G, H, Y, I, Z, aa, ab, J, ac, ad, ae, af, K, ag int32
	var ah, ai, aj, ak, i, al, am, an, ao, ap, L, aq, ar, d, j, as int32
	var N, at, au, av, aw, r, ax, e, ay, p, az, aA, s, aB, aC, aD int32
	var aE, aF, O, aG, t, aH, f, u, aI, P, aJ, n, aK, v, aL, aM int32
	var w, Q, aN, k, aO, R, aP, aQ, aR, aS, aT, aU, x, aV, S, aW int32
	var T, aX, aY, aZ int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + V
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y == 12 {
		goto k
	}
	l = q
	o = y
l:
	A = o & 255
	if A == 7 {
		goto m
	}
	if A == 10 {
		goto n
	}
	c = l
	E = o
o:
	F = E & 255
	switch F - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(F) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 1
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aV == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aZ + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	l = z
	o = W
	goto l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(as) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	N = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 != 0 {
		r = N
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av - 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3362(m, r, ax, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if az == 0 {
		f = e
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA == 10 {
		goto t
	}
	t = e
u:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if P&65280 == 0 {
		n = f
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	n = f
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aM
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if Q&65280 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aO - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
m:
	d = l
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	E = D
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, ad, ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if Y == G {
		goto w
	}
	I = 0
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, h, H+I, Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	J = ab - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
w:
	I = 16
	goto x
a:
	m.StepsLeft = b
	return 0
r:
	if o&255 != 10 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if ag == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ah = Fn3168(m, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if am != 2 {
		d = c
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	L = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
s:
	r = j
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aB != 0 {
		goto y
	}
	O = s + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aG == 0 {
		f = O
		goto h
	}
	t = O
	goto u
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	aE = Fn3174(m, e, p, 1, int32(uint32(aD)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
	goto i
v:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3361(m)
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
	Fn4546(m, aS)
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
	Fn4546(m, aZ)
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
	L = Fn4433(m, g)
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
	j = Fn4451(m, p, l0+aI)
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
	Fn3370(m)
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
	Fn4546(m, ai)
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
	Fn3359(m, e, 0, l0+V, l1, l0)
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
	Fn4546(m, aa)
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
	Fn4270(m, e)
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
	an = Fn3168(m, H)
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
	Fn4546(m, as)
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
	f = Fn4406(m)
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
	Fn3153(m)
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
	Fn4465(m, f)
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
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, g, U, l, p, A, B, C, c, r, h, V, D, E, W, F int32
	var G, s, H, X, Y, Z, aa, I, ab, ac, ad, ae, af, i, ag, ah int32
	var ai, aj, ak, J, al, am, an, t, ao, ap, K, aq, d, j, ar, L int32
	var as, at, au, av, u, aw, e, ax, N, O, ay, az, n, aA, aB, v int32
	var aC, aD, aE, aF, aG, P, aH, w, aI, f, aJ, aK, q, x, aL, Q int32
	var aM, o, aN, y, aO, aP, z, R, aQ, k, aR, S, aS, aT, aU, aV int32
	var aW, aX int32
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p == 7 {
		goto k
	}
	if p == 10 {
		goto l
	}
	c = l
	r = p
m:
	switch r - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(r) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aX + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		u = L
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3362(m, u, aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ay == 0 {
		goto r
	}
	n = O
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB == 10 {
		goto t
	}
	w = e
u:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ == 10 {
		goto v
	}
	q = n
w:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if Q&65280 == 0 {
		o = f
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	o = f
i:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aP
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if R&65280 == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	r = C
	goto m
d:
	m.StepsLeft = b - 1
	Fn3359(m, h, E+F, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	K = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn3171(m, G, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 11295328
	goto d
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if W == D {
		goto z
	}
	F = 0
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if H == 0 {
		goto y
	}
	if H != 10 {
		t = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto d
z:
	F = 16
	goto A
a:
	m.StepsLeft = b
	return 0
p:
	if p != 10 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ab == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn3168(m, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ah != 2 {
		d = c
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ak - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
q:
	u = j
	goto g
r:
	m.StepsLeft = b - 1
	Fn3171(m, N, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 11295328
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC != 0 {
		goto B
	}
	P = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = P
		goto h
	}
	w = P
	goto u
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = Fn3174(m, e, n, 8, int32(uint32(aE)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
	goto i
v:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3361(m)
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
	Fn4546(m, aO)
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
	E = Fn4433(m, j)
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
	e = Fn3366(m, r, l0+ao, l0)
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
	Fn4530(m, k)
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
	Fn3360(m, c, l0+U, V, l1, l0)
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
	Fn3359(m, h, l0+P, Q, l1, l0)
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
	Fn4270(m, h)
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
	Y = Fn3168(m, C)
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
	i = Fn4406(m)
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
	Fn3153(m)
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
	Fn4465(m, i)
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
	av = Fn3174(m, e, p, 1, int32(uint32(au)>>31), g+12)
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
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, O, l, o, x, y, z, c, q, h, P, Q, A, R, S int32
	var B, T, U, V, C, W, X, Y, Z, D, aa, ab, ac, E, ad, ae int32
	var af, ag, i, ah, ai, aj, ak, al, F, am, an, G, ao, ap, d, j int32
	var aq, H, ar, as, at, au, r, av, e, aw, p, ax, ay, s, az, aA int32
	var aB, aC, aD, I, aE, t, aF, f, u, aG, J, aH, n, aI, v, aJ int32
	var aK, w, K, aL, k, aM, L, aN, aO, aP, aQ, aR, aS int32
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + O
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto j
	}
	if o == 10 {
		goto k
	}
	c = l
	q = o
l:
	switch q - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(q) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G)+8)))
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, G, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 1
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aS + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aq) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	H = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		r = H
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	r = au
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, r, l0+av, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ax == 0 {
		f = e
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ay == 10 {
		goto q
	}
	t = e
r:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	f = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if J&65280 == 0 {
		n = f
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	n = f
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aK
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if K&65280 == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aO&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
j:
	d = l
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+X, Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if R != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 11295328
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, h, B, T, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
t:
	B = A
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	if o != 10 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if aa == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn3168(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E)+8)))
	if ad == 0 {
		goto v
	}
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af&6 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ai != 2 {
		d = c
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	F = al - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = b - 1
	Fn3171(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
p:
	r = j
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if az != 0 {
		goto x
	}
	I = s + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aE == 0 {
		f = I
		goto g
	}
	t = I
	goto r
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	aC = Fn3174(m, e, p, 1, int32(uint32(aB)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = aC
	goto h
s:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3431(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3429(m, d, l0+ad, l1, l0)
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
	Fn4546(m, aJ)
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
	Fn4546(m, aQ)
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
	Fn4546(m, aV)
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
	j = Fn3432(m, h, l0+ak, l0)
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
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 11295328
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
	Fn3421(m, s, f, l1, l0)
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
	Fn4546(m, aD)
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
	F = Fn4433(m, e)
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
	Fn3428(m, U, l0+V, l1, l0)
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
	c = Fn4406(m)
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
	Fn3153(m)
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
	Fn4465(m, c)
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
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[133])))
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
func Fn3528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, d, i, I, J, K, L, p, N, O, P, f, Q, R int32
	var S, T, h, U, q, j, V, W, g, X, Y, Z, r, aa, ab, ac int32
	var ad, ae, k, e, af, s, ag, ah, ai, aj, l, ak, al, am, an, t int32
	var ao, ap, aq, ar, as, at, n, au, av, aw, ax, u, ay, az, v, aA int32
	var aB, aC, aD, w, aE, aF, x, aG, y, aH, z, aI, aJ, A, aK, aL int32
	var o, aM, B, aN, C, aO, aP, aQ int32
	var aR, aS, D, E, F float64
	var aT int64
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch i - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == i {
		goto l
	}
	if i == 7 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	aq = Fn4263(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch as - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
f:
	m.StepsLeft = b - 1
	v = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = v
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	m.StepsLeft = b - 1
	w = Fn4439(m, v, aD, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aF == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aM == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aN - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aQ + 28
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	S = Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto q
	}
	q = 262
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N == 5 {
		goto s
	}
	m.StepsLeft = b - 1
	aS = Fn4569(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = aS
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = D
	goto b
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	K = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = K
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto b
u:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J
	goto v
a:
	m.StepsLeft = b
	return 0
s:
	aR = *(*float64)(unsafe.Add(a, uint32(d)))
	D = aR
	goto t
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		h = f
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	h = f
	goto g
q:
	q = 6
	goto r
l:
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	goto e
c:
	m.StepsLeft = b - 1
	y = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn4450(m, y, 0, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aJ == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	goto b
m:
	switch j - 5 {
	case 0:
		goto w
	case 1, 2:
		goto c
	case 3:
		goto x
	default:
	}
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10215564
	goto b
x:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	if X == Y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Z != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if aa != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if ab != 253 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ac&-1073741824 == 1073741824 {
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn4285(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	goto b
w:
	E = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(E, E) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4562(m, 7)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
d:
	k = 1
	m.StepsLeft = b - 1
	e = Fn4341(m, d, k)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10215564
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != 0 {
		l = k
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ai != 10206340 {
		l = k
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = int32(uint32(aj&32) >> 5)
h:
	m.StepsLeft = b - 1
	ak = Fn4494(m, e, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	t = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	F = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(F, F) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4562(m, 8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
o:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	n = Fn4493(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av&64 != 0 {
		goto y
	}
	u = n
z:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = u
	goto b
y:
	m.StepsLeft = b - 1
	aw = Fn4433(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = aw
	goto z
}
func Fn3536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, k, U, e, c, n, V, s, W, X, t, Y, Z, u, v int32
	var aa, w, ab, ac, x, g, ad, ae, y, af, z, A, ag, B, ah, C int32
	var i, ai, D, p, aj, E, ak, F, al, am, G, an, l, ao, ap, aq int32
	var ar, d, f, H, as, at, au, I, av, J, aw, ax, K, ay, L, j int32
	var az, N, q, aA, O, aB, aC, aD, P, aE, aF, Q, aG, aH, r, aI int32
	var R, aJ, S, aK, aL, aM, aN, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if U == 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	aq = Fn4570(m, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = ay + H
	m.StepsLeft = b - 1
	j = Fn4873(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	N = j + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto k
	}
l:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = aA + 1
	if O != 0 {
		goto m
	}
n:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aD
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aB&aC&512 | 22
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto c
	}
o:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aM
b:
	m.StepsLeft = b
	return h + 28
f:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = l1
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = v & aa & 512
	if v&64 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 1 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = ac + n
	m.StepsLeft = b - 1
	g = Fn4877(m, c, 1, x, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = ae & -513
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = af + 1
	if z != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | w
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	h = l1
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + V
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	t = 262
t:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		h = l1
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	u = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		h = l1
		goto b
	}
	goto f
s:
	t = 6
	goto t
g:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = ah + n
	m.StepsLeft = b - 1
	i = Fn4873(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	D = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = aj + 1
	if E != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w | 22
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		h = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		goto f
	}
	h = l1
	goto b
a:
	m.StepsLeft = b
	return 0
q:
	A = 16
	base.MemoryCopy(m, g+n+A, e+A, z)
	goto r
u:
	base.MemoryCopy(m, D, c+16, p)
	goto v
w:
	base.MemoryCopy(m, D+p, e+16, E)
	goto x
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 != 0 {
		d = l
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	d = l
	goto d
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if as != 0 {
		goto y
	}
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + au
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if av&64 != 0 {
		goto A
	}
	J = 262
B:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = J
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		goto o
	}
	goto c
y:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	goto z
A:
	J = 6
	goto B
k:
	base.MemoryCopy(m, N, d+16, q)
	goto l
m:
	base.MemoryCopy(m, q+N, f+16, O)
	goto n
}
func Fn3541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, i, V, j, W, X, e, f, t, Y, n, Z, aa, u, ab, o int32
	var ac, ad, ae, af, v, g, ag, w, p, ah, x, ai, y, q, z, aj int32
	var ak, al, k, am, an, c, A, ao, ap, aq, l, ar, as, d, B, at int32
	var C, au, D, av, aw, E, F, ax, G, ay, H, az, aA, I, J, h int32
	var aB, K, r, aC, L, aD, aE, aF, N, aG, aH, O, aI, aJ, aK, P int32
	var s, aL, aM, Q, R, S, T int32
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W != 6 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if X != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = u + t
	m.StepsLeft = b - 1
	g = Fn4873(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	w = g + 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = ah + 1
	if x != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae&af&512 | 22
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	q = y
d:
	R = q
	S = 262
p:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	T = l1
q:
	m.StepsLeft = b
	return T + 28
e:
	R = Q
	S = 6
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if z != 6 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if am&64 != 0 {
		c = k
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	c = k
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A != 6 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		d = l
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	d = l
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		goto u
	}
	J = F + B
	m.StepsLeft = b - 1
	h = Fn4873(m, J&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	K = h + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = aC + 1
	if L != 0 {
		goto x
	}
y:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aE&aD&512 | 22
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&64 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto b
	}
	s = d
i:
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aM
	goto q
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 != 0 {
		Q = n
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	q = n
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ac&64 != 0 {
		Q = o
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
	q = o
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	base.MemoryCopy(m, w, f+16, p)
	goto m
n:
	base.MemoryCopy(m, p+w, e+16, x)
	goto o
r:
	if z == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	ak = Fn4570(m, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto f
z:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto A
s:
	if A == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	ap = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = ap
	goto g
B:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + at
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au&64 != 0 {
		goto D
	}
	D = 262
E:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		s = c
		goto i
	}
	goto b
D:
	D = 6
	goto E
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay&64 != 0 {
		goto F
	}
	H = 262
G:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		s = d
		goto i
	}
	goto b
F:
	H = 6
	goto G
v:
	base.MemoryCopy(m, K, c+16, r)
	goto w
x:
	base.MemoryCopy(m, r+K, d+16, L)
	goto y
}
func Fn3614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, k, D, e, s, W, l, X, Y, Z, aa, E, v, ab, n, ac int32
	var F, ad, G, ae, c, af, g, ag, f, w, x, ah, t, H, o, ai int32
	var y, z, I, J, i, u, aj, ak, K, j, al, am, an, p, A, ao int32
	var ap, aq, ar, as, L, at, au, av, aw, q, ax, ay, az, aA, aB, aC int32
	var r, aD, aE, aF, aG, aH, aI, N, aJ, O, aK, aL, h, P, aM, aN int32
	var aO, aP, aQ, B, aR, Q, aS, R, aT, aU, aV, S int32
	var aW int64
	var d, T, C, U float64
	_, _ = az, aO
	V = m.G0
	k = V - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + D
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&1 != 0 {
		goto k
	}
	if s == 0 {
		goto l
	}
	E = s
	v = e
m:
	if E&255 == 10 {
		goto n
	}
	n = v
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ac == 0 {
		c = n
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	c = n
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ag - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	Fn3619(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aI == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aR == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aS - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4546(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aV + 28
w:
	m.G0 = k + 16
	m.StepsLeft = b
	return S
x:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
	c = e
	goto f
k:
	if s == 10 {
		goto x
	}
	if s == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	l = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aW
	c = e
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto z
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn3171(m, D, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	E = aa
	v = 11295328
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	n = ab + 8
	goto o
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	m.StepsLeft = b - 1
	aO = Fn4453(m, aN, P, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	P = h
	goto h
v:
	m.StepsLeft = b - 1
	Fn3162(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	h = aG
	goto b
r:
	h = 1
	goto b
q:
	h = 0
	goto b
t:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto B
	}
	r = base.I32_trunc_sat_f64_s(d)
i:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(r)) != 0 {
		h = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn4556(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = r
	goto b
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	m.StepsLeft = b - 1
	az = Fn4437(m, ay, q, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
p:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	if ar != 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, _consts[70]))
	q = aw
	goto d
s:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	h = am
	goto b
u:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		q = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto F
	}
G:
	t = f + 16
	H = k + 12
	o = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	y = base.B2i32(ai == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(t+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = o
		goto c
	}
	I = x - y
	J = 10
	if base.B2i32(J < I)|base.B2i32(I == J)&base.B2i32(51 <= z) != 0 {
		j = o
		goto c
	}
	i = z - 48
	u = y + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	if x == u {
		goto I
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	K = (ak - 48) & 255
	if 9 < uint32(K) {
		j = o
		goto c
	}
	i = i*10 + K
	u = u + 1
	goto H
F:
	if w != 45 {
		q = f
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ah-58)&255) < 246 {
		q = f
		goto d
	}
	goto G
J:
	if j == 0 {
		q = f
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = al
	goto h
c:
	goto J
I:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj == 45 {
		goto K
	}
	if i < 0 {
		j = o
		goto c
	}
L:
	j = 1
	goto c
K:
	if i-1 < 0 {
		j = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - i
	goto L
C:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	goto D
E:
	if A&65280 == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	L = as - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = av
	goto w
A:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	goto i
B:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), T)), d)
	if base.F64_lt(C, float64(0)) != 0 {
		goto M
	}
	U = C
N:
	r = base.I32_trunc_sat_f64_u(U)
	goto i
M:
	U = base.F64_add(base.F64_ceil(C), T)
	goto N
}
func Fn3618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, C, e, s, T, n, U, V, W, X, v, D, Y, o, Z int32
	var E, aa, F, ab, c, ac, f, ad, g, w, x, ae, t, G, p, af int32
	var y, z, H, I, i, u, ag, ah, J, j, ai, aj, ak, al, q, A int32
	var am, an, ao, ap, aq, K, ar, as, at, au, av, aw, r, ax, ay, az int32
	var aA, aB, aC, k, aD, aE, aF, aG, aH, aI, L, aJ, N, aK, aL, h int32
	var O, aM, aN, aO, aP, aQ, P int32
	var aR int64
	var d, Q, B, R float64
	_, _ = aF, aO
	S = m.G0
	l = S - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if T&1 != 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3171(m, C, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	v = 11295328
	D = X
l:
	if D&255 == 10 {
		goto m
	}
	o = v
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Z == 0 {
		c = o
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
	c = o
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ac
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ad {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	default:
	case 9:
		goto w
	case 10:
		goto x
	}
	m.StepsLeft = b - 1
	Fn3619(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aI == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aQ + 28
y:
	m.G0 = l + 16
	m.StepsLeft = b
	return P
z:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
	c = e
	goto f
j:
	if s == 10 {
		goto z
	}
	if s == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	n = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aR
	c = e
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto B
a:
	m.StepsLeft = b
	return 0
k:
	v = e
	D = s
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	o = Y + 8
	goto n
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	m.StepsLeft = b - 1
	aO = Fn4453(m, aN, O, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	O = h
	goto g
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	m.StepsLeft = b - 1
	aF = Fn4437(m, aE, k, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
p:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[70]))
	k = aC
	goto c
w:
	m.StepsLeft = b - 1
	Fn3162(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	h = aA
	goto b
s:
	h = 1
	goto b
r:
	h = 0
	goto b
u:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto C
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto D
	}
	r = base.I32_trunc_sat_f64_s(d)
h:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(r)) != 0 {
		h = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn4556(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = r
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ap = *(*int32)(unsafe.Add(a, _consts[32]))
	if ap != 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, _consts[70]))
	k = au
	goto c
x:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ak + 8
	goto o
t:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	h = aj
	goto b
v:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < w {
		k = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w <= 47 {
		goto H
	}
I:
	t = g + 16
	G = l + 12
	p = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	y = base.B2i32(af == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(t+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = p
		goto d
	}
	H = x - y
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= z) != 0 {
		j = p
		goto d
	}
	i = z - 48
	u = y + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	if x == u {
		goto K
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	J = (ah - 48) & 255
	if 9 < uint32(J) {
		j = p
		goto d
	}
	i = i*10 + J
	u = u + 1
	goto J
H:
	if w != 45 {
		k = g
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((ae-58)&255) < 246 {
		k = g
		goto c
	}
	goto I
L:
	if j == 0 {
		k = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = ai
	goto g
d:
	goto L
K:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag == 45 {
		goto M
	}
	if i < 0 {
		j = p
		goto d
	}
N:
	j = 1
	goto d
M:
	if i-1 < 0 {
		j = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - i
	goto N
E:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	goto F
G:
	if A&65280 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = at
	goto y
C:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = 0
	goto h
D:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Q)), d)
	if base.F64_lt(B, float64(0)) != 0 {
		goto O
	}
	R = B
P:
	r = base.I32_trunc_sat_f64_u(R)
	goto h
O:
	R = base.F64_add(base.F64_ceil(B), Q)
	goto P
}
func Fn3631(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3153(m)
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
	Fn4546(m, aR)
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
	Fn4546(m, aW)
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
	O = Fn4433(m, h)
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
	Fn3630(m, e)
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
	Fn4371(m, L, 8416386, L)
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
	Fn4371(m, N, 8490065, N)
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
	aM = Fn4462(m, d, A)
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
	Fn3162(m, e)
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
	aG = Fn4459(m, d, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn4465(m, d)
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
	Fn4555(m, c)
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
	Fn4555(m, c)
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
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
l:
	aE = *(*int32)(unsafe.Add(a, _consts[32]))
	if aE == 0 {
		A = n
		goto f
	}
	goto b
	goto b
}
func Fn3632(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3153(m)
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
	Fn4546(m, aV)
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
	O = Fn4433(m, h)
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
	Fn3630(m, e)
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
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		J = 11295328
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	L = 0
	m.StepsLeft = b - 1
	Fn4371(m, L, 8416386, L)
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
	Fn4371(m, N, 8490065, N)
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
	aQ = Fn4462(m, d, B)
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
	aN = Fn4459(m, d, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[70]))
	k = aM
	goto c
D:
	m.StepsLeft = b - 1
	Fn3162(m, e)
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
	aH = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn4465(m, d)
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
	Fn4555(m, c)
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
	Fn4555(m, c)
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
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto K
k:
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	if aG == 0 {
		B = o
		goto f
	}
	goto b
	goto b
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, f, av, n, aw, ax, o, ay, az, aA, p, aB, P, aC, Q, aD int32
	var aE, aF, aG, c, e, aH, aI, aJ, aK, aL, g, R, aM, aN, q, r int32
	var aO, S, s, T, i, j, aP, U, aQ, aR, V, t, W, u, h, aS int32
	var v, w, aT, X, x, y, z, Y, Z, aa, A, ab, B, C, aU, aV int32
	var aW, ac, aX, aY, aZ, a0, a1, k, a2, a3, D, E, a4, ad, F, G int32
	var H, ae, af, ag, I, ah, J, K, a5, ai, a6, a7, d, a8, a9, L int32
	var ba, aj, bb, ak, bc, bd, be, bf, al, bg, am, an, ao, bh, N, ap int32
	var bi, l, bj, aq, bk, bl, ar, as, bm, bn, bo, bp, at, bq, br, O int32
	var bs int64
	_, _ = aJ, aM
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aw == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	o = Fn4567(m, n)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o != 0 {
		c = o
		e = o
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if az&8 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aG
i:
	m.G0 = f + 32
	m.StepsLeft = b
	return O
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aH&10 != 0 {
		goto r
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aI&16 == 0 {
		goto s
	}
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = aL
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto v
	}
	q = R
w:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(r+(aO|q)<<2)))
	if S == -1 {
		goto j
	}
	s = S + r
	T = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if T == c {
		u = s
		goto k
	}
	i = s
	j = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aP != q) != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aQ {
		goto l
	}
	m.StepsLeft = b - 1
	aR = Fn6380(m, j+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		u = i
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V == -1 {
		goto j
	}
	t = V + r
	W = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if W != c {
		i = t
		j = W
		goto x
	}
	u = t
k:
	h = u
y:
	if h == 0 {
		goto z
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if a1 != 12 {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a2 != 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	D = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	if c == D {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == a4 {
		goto A
	}
B:
	K = 11295328
	switch l2 - 1 {
	case 0:
		goto C
	default:
	case 2, 4:
		d = K
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	if a5&2 != 0 {
		goto D
	}
	ai = 8593637
E:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527734, f+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l2 != 2 {
		d = K
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a7 != 0 {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
m:
	d = k
b:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a8&8 != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if ba == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bb - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4546(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	if e == 0 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if be&64 != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	al = bf - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	switch l2 {
	case 0, 3:
		goto F
	default:
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = d
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = bl
	as = 12
G:
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = as
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = bm + 28
	goto i
q:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ax
	e = 0
	goto h
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4256(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bo&64 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	at = bp - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = br + 28
	goto i
r:
	g = 11295496
	goto u
s:
	m.StepsLeft = b - 1
	aJ = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto t
v:
	m.StepsLeft = b - 1
	aM = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aN
	goto w
j:
	h = 0
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	v = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	if c == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == aT {
		goto H
	}
I:
	C = 11295328
	switch l2 - 1 {
	case 0:
		goto J
	default:
	case 2, 4:
		d = C
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if aW&2 != 0 {
		goto K
	}
	ac = 8593637
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527734, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l2 != 2 {
		d = C
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	if aY != 0 {
		d = C
		goto b
	}
	m.StepsLeft = b - 1
	aZ = Fn4437(m, g, c, 11295328)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = aZ
	goto b
H:
	X = 16
	x = 0
	if w == x {
		B = x
		goto n
	}
	y = c + X
	z = v + X
	Y = w
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z == aa {
		goto N
	}
	B = Z - aa
n:
	if B == 0 {
		goto c
	}
	goto I
N:
	A = 1
	ab = Y - A
	if ab != 0 {
		y = y + A
		z = z + A
		Y = ab
		goto M
	}
	B = x
	goto n
J:
	m.StepsLeft = b - 1
	aU = Fn4439(m, g, c, 11295328)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
K:
	ac = 8579368
	goto L
A:
	ad = 16
	F = 0
	if E == F {
		J = F
		goto o
	}
	G = c + ad
	H = D + ad
	ae = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if af == ag {
		goto P
	}
	J = af - ag
o:
	if J == 0 {
		goto c
	}
	goto B
P:
	I = 1
	ah = ae - I
	if ah != 0 {
		G = G + I
		H = H + I
		ae = ah
		goto O
	}
	J = F
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto m
D:
	ai = 8579368
	goto E
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am&65280 == 0 {
		l = d
		goto p
	}
	if am&255 == 10 {
		goto Q
	}
	N = d
R:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi + 1
	l = N
p:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0+aq))) = bs
	ar = aq
	as = bj
	goto G
Q:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = an + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+17)))
	if bh == 0 {
		l = ao
		goto p
	}
	N = ao
	goto R
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, f, at, j, N, au, av, p, aw, ax, ay, az, c, e, aA, aB int32
	var aC, aD, aE, h, O, aF, aG, q, r, aH, P, s, Q, k, l, aI int32
	var R, aJ, aK, S, t, T, u, i, aL, v, w, aM, U, x, y, z int32
	var V, W, X, A, Y, B, aN, aO, aP, aQ, aR, Z, aS, aa, aT, aU int32
	var aV, g, ab, aW, ac, aX, aY, n, aZ, a0, C, D, a1, ad, E, F int32
	var G, ae, af, ag, H, ah, I, J, a2, ai, a3, a4, d, a5, a6, aj int32
	var a7, ak, al, am, a8, K, an, a9, o, ba, ao, bb, bc, ap, aq, bd int32
	var be, bf, bg, ar, bh, bi, L int32
	var bj int64
	_, _ = aC, aF
	as = m.G0
	f = as - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + at
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if N == 6 {
		goto f
	}
	if N == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	p = Fn4567(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if p != 0 {
		c = p
		e = p
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = ay
h:
	m.G0 = f + 32
	m.StepsLeft = b
	return L
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aA&10 != 0 {
		goto s
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aB&16 == 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = aE
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto w
	}
	q = O
x:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(r+(aH|q)<<2)))
	if P == -1 {
		goto i
	}
	s = P + r
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if Q == c {
		u = s
		goto j
	}
	k = s
	l = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aI != q) != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn6380(m, l+16, c+16, R)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		u = k
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S == -1 {
		goto i
	}
	t = S + r
	T = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if T != c {
		k = t
		l = T
		goto y
	}
	u = t
j:
	i = u
z:
	if i == 0 {
		goto A
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aY != 12 {
		d = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ != 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	C = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	if c == C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == a1 {
		goto B
	}
C:
	J = 11295328
	switch l2 - 1 {
	case 0:
		goto D
	default:
	case 2, 4:
		d = J
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	if a2&2 != 0 {
		goto E
	}
	ai = 8593637
F:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527734, f+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l2 != 2 {
		d = J
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a4 != 0 {
		d = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
l:
	d = n
b:
	if e == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a5&64 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	switch l2 {
	case 0, 3:
		goto G
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb))) = d
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = bc
	aq = 12
H:
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = bd + 28
	goto h
f:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	c = az
	e = 0
	goto g
q:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 6 {
		goto f
	}
	goto r
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4256(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bf&64 != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bg - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = bi + 28
	goto h
s:
	h = 11295496
	goto v
t:
	m.StepsLeft = b - 1
	aC = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aF = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aG
	goto x
i:
	i = 0
	goto z
A:
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	v = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if c == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == aM {
		goto I
	}
J:
	switch l2 - 1 {
	case 0:
		goto K
	default:
	case 2, 4:
		d = 11295328
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 == 0 {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if aR&2 != 0 {
		goto N
	}
	Z = 8593637
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527734, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = 11295328
	if l2 != 2 {
		g = aa
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	if aT != 0 {
		g = aa
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn4437(m, h, c, 11295328)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = aU
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		d = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = g
		goto b
	}
	if ab&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = g
	goto b
I:
	U = 16
	x = 0
	if w == x {
		B = x
		goto n
	}
	y = c + U
	z = v + U
	V = w
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W == X {
		goto R
	}
	B = W - X
n:
	if B == 0 {
		goto c
	}
	goto J
R:
	A = 1
	Y = V - A
	if Y != 0 {
		y = y + A
		z = z + A
		V = Y
		goto Q
	}
	B = x
	goto n
K:
	m.StepsLeft = b - 1
	aN = Fn4439(m, h, c, 11295328)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aN
	goto b
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	goto M
N:
	Z = 8579368
	goto O
P:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	d = g
	goto b
B:
	ad = 16
	E = 0
	if D == E {
		I = E
		goto o
	}
	F = c + ad
	G = C + ad
	ae = D
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if af == ag {
		goto T
	}
	I = af - ag
o:
	if I == 0 {
		goto c
	}
	goto C
T:
	H = 1
	ah = ae - H
	if ah != 0 {
		F = F + H
		G = G + H
		ae = ah
		goto S
	}
	I = E
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	goto l
E:
	ai = 8579368
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak&65280 == 0 {
		o = d
		goto p
	}
	if ak&255 == 10 {
		goto U
	}
	K = d
V:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	o = K
p:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0+ao))) = bj
	ap = ao
	aq = ba
	goto H
U:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = al + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if a8 == 0 {
		o = am
		goto p
	}
	K = am
	goto V
}
func Fn3691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, q, ai, r, aj, s, J, K, ak, l, L, N, al, O, d int32
	var am, f, an, t, g, ao, e, P, Q, ap, u, aq, ar, as, at, au int32
	var v, av, w, aw, R, ax, ay, az, aA, S, aB, h, T, aC, aD, U int32
	var V, aE, x, j, y, W, aF, X, z, Y, n, o, aG, Z, aH, aI int32
	var aa, A, ab, B, C, ac, aJ, aK, D, aL, aM, aN, i, aO, aP, p int32
	var aQ, aR, aS, aT, aU, E, ad, F, aV, aW, aX, aY, ae, aZ, G, a0 int32
	var af, a1, k, a2, H, I, a3, ag, a4, a5, a6 int32
	var a7 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ah
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aj
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if J == 12 {
		goto m
	}
	l = s
	L = J
n:
	switch L&255 - 8 {
	case 0:
		O = l
		goto d
	default:
	case 2:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn3389(m, l, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+9)))
	if aZ == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	af = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	if af != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a2 != 12 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if ag&65280 == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
f:
	m.StepsLeft = b - 1
	Fn4546(m, G)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a6 + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ai + q&-4
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == an {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	m.StepsLeft = b - 1
	D = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ac, 1, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if D == 0 {
		goto r
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aU != 15 {
		E = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if al != 8 {
		goto p
	}
	O = N + 8
	goto d
m:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	l = K
	L = ak
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= t {
		goto s
	}
	if 0 < t {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(T) {
		goto t
	}
	x = h
u:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = *(*int32)(unsafe.Add(a, uint32(y+(W|aF)<<2)))
	if X == -1 {
		goto h
	}
	z = X + y
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y == j {
		B = z
		goto i
	}
	n = z
	o = Y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aG != W) != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Z != aH {
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn6380(m, o+16, j+16, Z)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		B = n
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa == -1 {
		goto h
	}
	A = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab != j {
		n = A
		o = ab
		goto v
	}
	B = A
i:
	C = B
w:
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto a
s:
	g = t + d
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&7296 == 0 {
		goto k
	}
	if P&128 == 0 {
		goto x
	}
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av == 8 {
		goto z
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
k:
	S = q & 3
	if S == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, g, e, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
x:
	Q = *(*int32)(unsafe.Add(a, _consts[136]))
	if Q == 0 {
		goto C
	}
	u = Q
D:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u == aq {
		goto E
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ar&8 == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	m.StepsLeft = b - 1
	au = Fn4293(m, at, u)
	a = m.M
	b = m.StepsLeft
	v = au
l:
	if v != 0 {
		goto k
	}
	goto y
C:
	m.StepsLeft = b - 1
	ap = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	u = ap
	goto D
E:
	v = 1
	goto l
F:
	v = 0
	goto l
z:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if R&65280 == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	goto a
A:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return 0
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aC&64 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = aD
H:
	m.StepsLeft = b - 1
	V = Fn4433(m, U)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	x = V
	goto u
G:
	U = h
	goto H
h:
	C = 0
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	ad = q & 3
	if ad == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aV&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, E, F, ad)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
r:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	i = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ac, 1, f, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if c == i {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	if aT == 0 {
		E = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aP != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aQ != 1 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(i))) = a7
	m.StepsLeft = b - 1
	Fn4869(m, p)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, g, Z, w, aa, ab, i, ac, x, ad, y, ae, af, ag int32
	var j, ah, z, ai, A, aj, ak, al, k, am, c, B, an, ao, ap, d int32
	var aq, ar, as, at, au, av, l, aw, C, ax, D, ay, az, aA, E, aB int32
	var aC, aD, n, aE, F, aF, G, aG, aH, aI, o, aJ, H, aK, I, aL int32
	var aM, p, aN, J, aO, K, aP, aQ, q, aR, aS, L, aT, aU, r, aV int32
	var N, aW, O, aX, aY, s, aZ, a0, P, a1, a2, a3, Q, t, h, a4 int32
	var R, a5, a6, S, T, U, u, a7, v, a8, a9, f, V, ba, bb, W int32
	X = m.G0
	e = X - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z != 6 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if am == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3839(m, k, g)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aE == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aF - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aJ == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aK - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = bb
k:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
i:
	w = 0
	m.StepsLeft = b - 1
	Fn4371(m, w, 8472083, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ac == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ah == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == c {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + J
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aO - J
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aQ != 2 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q&1 != 0 {
		goto m
	}
	L = q
n:
	if L != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aV == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aW - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aZ&16 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	P = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	Q = B
	t = 0
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	R = h + a4 + 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a5 != 1 {
		goto s
	}
	U = R
t:
	u = U << 4
	a7 = *(*int32)(unsafe.Add(a, _consts[137]))
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(a7-v) < uint32(u) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = v + u
	f = v
	V = t
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	W = l1 + 28
	goto k
j:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	m.StepsLeft = b - 1
	d = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, e+12, an, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	if ar == 0 {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aw == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ax - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto h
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
h:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn3158(m, as, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto x
m:
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+q)))
	L = aS
	goto n
o:
	Q = s
	t = 2097928
	goto r
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn4270(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a3 != 0 {
		goto b
	}
	goto q
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(S) < uint32(h) {
		goto y
	}
	T = h
z:
	U = a6 + R - T
	goto t
y:
	T = S
	goto z
u:
	m.StepsLeft = b - 1
	a8 = Fn3126(m, u)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = a8
	V = t | 262144
	goto v
}
func Fn3871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, o, ar, y, r, as, f, i, at, d, z, A, au, s, N, p int32
	var av, B, C, O, P, j, t, aw, ax, Q, k, ay, R, az, aA, D int32
	var E, aB, S, F, T, u, v, aC, U, aD, aE, V, G, W, H, X int32
	var Y, q, aF, aG, aH, Z, aI, aa, aJ, ab, ac, w, aK, aL, I, aM int32
	var aN, aO, aP, h, ad, aQ, J, ae, aR, aS, l, af, aT, ag, ah, aU int32
	var ai, aV, e, aW, aX, aY, aj, ak, K, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, g, n, bf, bg, al, bh, am int32
	var an, bi, ao, bj, x, bk, bl, c int32
	var L, bm, ap float64
	_ = az
	aq = m.G0
	o = aq - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + ar
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if as == 7 {
		goto q
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ba&1 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bd = Fn3869(m, r, y, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	n = bd
h:
	bf = *(*int32)(unsafe.Add(a, _consts[32]))
	if bf == 0 {
		goto s
	}
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bg
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	bk = Fn3194(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	c = bk
	goto a
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al != 18 {
		goto u
	}
	if n != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bi == 1 {
		x = an
		goto f
	}
	c = an
	goto a
b:
	n = g ^ 1
	goto h
e:
	g = 1
	goto b
q:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	i = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch at - 4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	m.StepsLeft = b - 1
	aN = Fn3867(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[32]))
	if aP != 0 {
		goto t
	}
	h = aN
l:
	ad = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aQ&ad == 0 {
		goto A
	}
	if h == 0 {
		n = ad
		goto h
	}
	e = h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aW - 3 {
	case 0:
		goto e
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
	g = 0
	goto b
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aM + 8
	goto w
m:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF&4 != 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = aa + (aJ|q)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto i
	}
	w = ac + aa
	aK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if q == aK {
		goto M
	}
N:
	ab = w + 12
	goto L
x:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	q = Y
	goto m
y:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto O
	}
P:
	s = d + 16
	N = o + 12
	p = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = base.B2i32(av == 45)
	C = int32(*(*int8)(unsafe.Add(a, uint32(s+B))))
	if base.B2i32(C == 48)&base.B2i32(2 <= uint32(A)) != 0 {
		k = p
		goto d
	}
	O = A - B
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= C) != 0 {
		k = p
		goto d
	}
	j = C - 48
	t = B + 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	if A == t {
		goto R
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	Q = (ax - 48) & 255
	if 9 < uint32(Q) {
		k = p
		goto d
	}
	j = j*10 + Q
	t = t + 1
	goto Q
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		goto S
	}
	D = R
T:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(E+(aB|D)<<2)))
	if S == -1 {
		goto n
	}
	F = S + E
	T = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if T == d {
		H = F
		goto o
	}
	u = F
	v = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aC != D) != 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != aD {
		goto p
	}
	m.StepsLeft = b - 1
	aE = Fn6380(m, v+16, d+16, U)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		H = u
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if V == -1 {
		goto n
	}
	G = V + E
	W = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if W != d {
		u = G
		v = W
		goto U
	}
	H = G
o:
	X = H
V:
	h = X
	goto l
O:
	if z != 45 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((au-58)&255) < 246 {
		goto g
	}
	goto P
W:
	if k == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = ay
	goto m
d:
	goto W
R:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 45 {
		goto X
	}
	if j < 0 {
		k = p
		goto d
	}
Y:
	k = 1
	goto d
X:
	if j-1 < 0 {
		k = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - j
	goto Y
S:
	m.StepsLeft = b - 1
	az = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aA
	goto T
n:
	X = 0
	goto V
Z:
	h = I
	goto l
j:
	goto Z
i:
	I = 0
	goto j
K:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aG) <= uint32(q) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = aH + q<<4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aI != 0 {
		I = Z
		goto j
	}
	goto i
M:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aL == 0 {
		I = w
		goto j
	}
	goto N
c:
	m.StepsLeft = b
	return 0
A:
	J = 0
	if h == J {
		l = J
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ae) < 2 {
		l = J
		goto k
	}
	if ae != 10 {
		l = 1
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	l = base.B2i32(aS != 1)
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af != 18 {
		goto aa
	}
	if l != 0 {
		goto ab
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if aU != 1 {
		c = ah
		goto a
	}
	x = ah
	goto f
ac:
	if l == 0 {
		goto ad
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if aV == 1 {
		x = ai
		goto f
	}
	c = ai
	goto a
aa:
	if af == 34 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto ae
	}
	ag = 2
af:
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = ag
	c = l1 + 28
	goto a
ae:
	ag = 3
	goto af
ab:
	c = l1 + 56
	goto a
ad:
	c = l1 + 56
	goto a
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	e = a9 + 8
	goto B
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	g = base.B2i32(a8 != 0)
	goto b
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if a4 == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	a5 = Fn4585(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	g = a5
	goto b
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	g = base.B2i32(a1 != 0)
	goto b
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 1 < uint32(ak) {
		goto e
	}
	K = 0
	if ak == K {
		g = K
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if aZ == 48 {
		g = K
		goto b
	}
	goto e
D:
	L = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(L, L) != 0 {
		goto ag
	}
	ap = L
ah:
	if base.F64_ne(ap, float64(0)) != 0 {
		goto e
	}
	goto J
C:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(aX != 0)
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	bm = *(*float64)(unsafe.Add(a, uint32(e)))
	ap = bm
	goto ah
r:
	m.StepsLeft = b - 1
	bb = Fn3868(m, r, y, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	n = bb
	goto h
ai:
	if n == 0 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bj != 1 {
		c = ao
		goto a
	}
	x = ao
	goto f
u:
	if al == 34 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto ak
	}
	am = 2
al:
	*(*int32)(unsafe.Add(a, uint32(l0+bh)+8)) = am
	c = l1 + 28
	goto a
ak:
	am = 3
	goto al
v:
	c = l1 + 56
	goto a
aj:
	c = l1 + 56
	goto a
}
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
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
	aq = Fn3118(m, u, 388)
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
	bj = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn4869(m, i)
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
	Fn3143(m, bD, d)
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
	bB = Fn3142(m, G, bA)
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
	af = Fn3118(m, q, 388)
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
	aW = Fn3142(m, aT, aV)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ac-1)>>2)) < uint32(aZ) {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	ae = Fn3111(m, q, 0, 128)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(an-1)>>2)) < uint32(a8) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	ap = Fn3111(m, u, 0, 128)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bg = Fn753(m, d, n, n, n, n, n)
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
	bu = *(*int32)(unsafe.Add(a, _consts[21]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	bx = Fn3130(m, L, d, int32(uint32(bw)>>31), 0)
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
func Fn3907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, aD, d, U, aE, e, l, aF, aG, aH, aI, aJ, i, aK int32
	var V, aL, aM, A, aN, W, B, aO, C, D, X, aP, aQ, c, o, E int32
	var aR, Y, F, Z, aS, j, aT, aU, aV, aW, aX, aY, p, aZ, a0, aa int32
	var a1, ab, ac, a2, ad, a3, f, a4, q, a5, ae, af, G, H, ag, ah int32
	var a6, a7, ai, r, aj, s, ak, t, a8, a9, al, ba, am, an, bb, ao int32
	var bc, g, bd, u, be, ap, aq, I, J, ar, as, bf, bg, at, v, au int32
	var w, av, K, n, bh, bi, bj, bk, k, L, bl, bm, N, bn, bo, bp int32
	var O, h, bq, x, br, aw, ax, P, Q, ay, az, bs, bt, aA, y, aB int32
	var z, aC, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH int64
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + aD
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U == 10 {
		goto s
	}
	e = d
t:
	l = T - 12
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if int32(uint32(aF)>>(uint(U)%32))&1 != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aG == 0 {
		goto u
	}
	if d == e {
		c = e
		o = R
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if aK&16 == 0 {
		goto v
	}
	D = e
	X = i
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if int32(uint32(aP)>>(uint(aQ)%32))&1 == 0 {
		c = D
		o = X
		goto e
	}
a:
	m.StepsLeft = b
	return l1 + 28
s:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aE + 8
	goto t
l:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bG
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E&29360128 == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aR != 8 {
		goto c
	}
	Y = T - 16
	if E&4194304 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a8&32 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ao = Fn3118(m, t, 388)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if ao == 0 {
		goto c
	}
	g = ao
m:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if u == g {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if be&1 != 0 {
		goto z
	}
	at = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(v == g)
	if v == g {
		w = au
		goto f
	}
	if v != 0 {
		at = v
		goto A
	}
	w = au
f:
	av = w
B:
	if av != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K&4096 != 0 {
		goto C
	}
D:
	if K&32768 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj != 8 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, _consts[21]))
	k = bk
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bl == 8 {
		goto F
	}
	if L != 0 {
		O = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N != 0 {
		goto G
	}
H:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bp
	goto E
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[32]))
	if aI != 0 {
		goto l
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aJ&2 == 0 {
		goto I
	}
	goto a
b:
	m.StepsLeft = b
	return 0
I:
	c = 11295328
	o = R
	goto e
v:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V - 1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	B = 0
	if W&65280 == B {
		C = B
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	C = B
o:
	D = d
	X = C
	goto w
J:
	bH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(d))) = bH
	m.StepsLeft = b - 1
	Fn4869(m, i)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	C = 0
	goto o
h:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3143(m, bE, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto l
K:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn3142(m, F, bB)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto h
	}
	goto a
x:
	F = *(*int32)(unsafe.Add(a, uint32(Y)))
	if E&524288 != 0 {
		goto K
	}
	Z = F + 4
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	j = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z+aS<<3) <= uint32(j) {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aT&8 != 0 {
		goto M
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aZ&32 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	ad = Fn3118(m, p, 388)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if ad == 0 {
		goto i
	}
	f = ad
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if q == f {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a5&1 != 0 {
		goto O
	}
	ai = q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(r == f)
	if r == f {
		s = aj
		goto j
	}
	if r != 0 {
		ai = r
		goto P
	}
	s = aj
j:
	ak = s
Q:
	if ak != 0 {
		goto a
	}
i:
	j = j + 8
	goto L
M:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	m.StepsLeft = b - 1
	aX = Fn3142(m, aU, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		goto i
	}
	goto a
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[36]))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(a0) {
		goto R
	}
S:
	m.StepsLeft = b - 1
	ac = Fn3111(m, p, 0, 128)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if ac != 0 {
		f = ac
		goto p
	}
	goto i
R:
	a1 = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = *(*int32)(unsafe.Add(a, uint32(a1+aa)))
	if ab != 0 {
		f = ab
		goto p
	}
	goto S
O:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ae == 0 {
		goto T
	}
	af = ae + 1
	G = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = af - 1
	ag = 0
	ah = base.B2i32(H != ag)
	if H == ag {
		s = ah
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+G)))
	if a7 != f {
		af = H
		G = G + 4
		goto U
	}
	s = ah
	goto j
T:
	ak = 0
	goto Q
y:
	a9 = *(*int32)(unsafe.Add(a, _consts[36]))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(al-1)>>2)) < uint32(a9) {
		goto V
	}
W:
	m.StepsLeft = b - 1
	an = Fn3111(m, t, 0, 128)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if an != 0 {
		g = an
		goto m
	}
	goto c
V:
	ba = *(*int32)(unsafe.Add(a, _consts[29]))
	am = *(*int32)(unsafe.Add(a, uint32(ba+al)))
	if am != 0 {
		g = am
		goto m
	}
	goto W
z:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ap == 0 {
		goto X
	}
	aq = ap + 1
	I = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aq - 1
	ar = 0
	as = base.B2i32(J != ar)
	if J == ar {
		w = as
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)+288))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+I)))
	if bg != g {
		aq = J
		I = I + 4
		goto Y
	}
	w = as
	goto f
X:
	av = 0
	goto B
C:
	n = 0
	m.StepsLeft = b - 1
	bh = Fn753(m, c, n, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
	goto D
d:
	if o != 0 {
		goto Z
	}
q:
	bv = *(*int32)(unsafe.Add(a, _consts[21]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.StepsLeft = b - 1
	by = Fn3130(m, K, c, int32(uint32(bx)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto a
	}
	goto h
r:
	if h == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if x == h {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if br&1 != 0 {
		goto aa
	}
	aA = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = base.B2i32(y == h)
	if y == h {
		z = aB
		goto k
	}
	if y != 0 {
		aA = y
		goto ab
	}
	z = aB
k:
	aC = z
ac:
	if aC != 0 {
		goto a
	}
	goto d
n:
	h = 0
	goto r
ad:
	h = O
	goto r
g:
	goto ad
F:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = bm
	goto g
G:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bn != 1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bo != 0 {
		O = 0
		goto g
	}
	goto H
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aw == 0 {
		goto ae
	}
	ax = aw + 1
	P = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ax - 1
	ay = 0
	az = base.B2i32(Q != ay)
	if Q == ay {
		z = az
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+288))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+P)))
	if bt != h {
		ax = Q
		P = P + 4
		goto af
	}
	z = az
	goto k
ae:
	aC = 0
	goto ac
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bu != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn3917(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4873(m, h&-8+24)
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
	g = Fn3121(m, c, F, 512)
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
	d = Fn4873(m, j&-8+24)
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
	al = Fn4330(m, g, d, 0)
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
	Fn4827(m, c)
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
	Fn4827(m, d)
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
	Fn3183(m, e)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[137]))
	l = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(aQ-l) < uint32(y) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = l + y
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
	R = Fn3181(m, l0)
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
	Fn4371(m, S, 8573010, n)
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
	Fn4827(m, c)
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
	an = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn4827(m, c)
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
	Fn4827(m, d)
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
	Fn3158(m, g, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	m.StepsLeft = b - 1
	Fn3159(m, e)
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
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4323(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = v
	goto b
v:
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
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
	z = Fn3126(m, y)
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
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4371(m, H, 8425993, H)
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
	Fn3171(m, p, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 11295328
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	s = 0
	m.StepsLeft = b - 1
	Fn4371(m, s, 8436112, s)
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
	Fn201(m, f, c)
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
	T = *(*int32)(unsafe.Add(a, _consts[140]))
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
	C = *(*int32)(unsafe.Add(a, _consts[32]))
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
	av = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn4530(m, e)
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
	Fn4371(m, u, 8477341, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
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
	ae = Fn203(m, c)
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
	Fn4371(m, z, 8447970, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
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
	Fn4371(m, 0, 8435786, h)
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
	Fn4270(m, e)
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
func Fn4059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, ab, ac, w, x, y, z, ad, ae, o, af, ag, ah, ai, aj int32
	var d, A, B, ak, al, am, f, an, C, ao, D, E, ap, aq, i, p int32
	var F, ar, G, q, H, j, k, as, I, at, au, J, r, K, s, t int32
	var c, av, L, N, aw, ax, ay, O, P, Q, R, S, az, aA, aB, aC int32
	var T, aD, aE, aF, aG, u, U, V, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var v, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, W int32
	var h, l, a3, a4, n, X, Y, Z, a5, a6, a7, a8, a9, ba, bb, bc int32
	var g int32
	aa = m.G0
	e = aa - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = ab + ac
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x != 0 {
		h = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == 0 {
		goto k
	}
	d = y
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B != 6 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if an&1 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if C == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	D = *(*int32)(unsafe.Add(a, uint32(ao+C)))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ap = Fn700(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = ap
f:
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(p+(F|ar)<<2)))
	if G == -1 {
		goto g
	}
	q = G + p
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H == f {
		s = q
		goto h
	}
	j = q
	k = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(as != F) != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I != at {
		goto i
	}
	m.StepsLeft = b - 1
	au = Fn6380(m, k+16, f+16, I)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		s = j
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J == -1 {
		goto g
	}
	r = J + p
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if K != f {
		j = r
		k = K
		goto p
	}
	s = r
h:
	t = s
q:
	if t == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N&1 != 0 {
		goto s
	}
	if N&4 != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ay = Fn4321(m, ax, L)
	a = m.M
	b = m.StepsLeft
	O = ay
u:
	P = O
v:
	if P == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T&2 != 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = u & 2048
	V = 0
	if base.B2i32(U == V)|u&16 == V {
		goto y
	}
	v = T
z:
	if v&268435456 == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(aP == 0)|v&4096 != 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aQ != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn703(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != -1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aU
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8526032, e)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bc
	goto b
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a7)+8)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + a4
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if X&65280 == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y&15 != 8 {
		goto B
	}
	Z = 0
C:
	if Z == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4551(m, n)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	o = Fn3121(m, ad, ae, 512)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if o == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ai+aj))) = o
	d = o
	goto l
a:
	m.StepsLeft = b
	return 0
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto b
m:
	m.StepsLeft = b - 1
	Fn3136(m, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = am
	goto b
e:
	i = d + 132
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		i = E
		goto f
	}
	goto o
g:
	t = 0
	goto q
s:
	O = 1
	goto u
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = base.B2i32(aw == L)
	goto v
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q&4 != 0 {
		goto F
	}
	R = 8503326
G:
	if Q&1 != 0 {
		goto H
	}
	S = R
I:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8525898, e+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aC
	goto b
F:
	R = 8480352
	goto G
H:
	S = 8518399
	goto I
x:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aD
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8391765, e+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aG
	goto b
y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == 2 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn3151(m, c, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == 2 {
		goto L
	}
M:
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	if aN != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = aO
	goto z
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u | 16
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM & -17
	goto M
c:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 11 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aX = Fn702(m, c, f, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
		a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = a0
		goto b
	}
N:
	if U != 0 {
		h = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	h = c
	goto d
B:
	Z = Y & 128
	goto C
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
	goto j
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3118(m, 0, X)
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
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	z = *(*int32)(unsafe.Add(a, uint32(aj+y)))
	if z != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ak = Fn700(m, d)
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
	ap = Fn6380(m, k+16, f+16, E)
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
	at = Fn4321(m, as, H)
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
	aM = Fn703(m, d)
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
	Fn4371(m, 0, 8526032, e)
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
	Fn4551(m, n)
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
	Fn3136(m, x)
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
	N = 8503326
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
	Fn4371(m, 0, 8525898, e+32)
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
	N = 8480352
	goto F
G:
	O = 8518399
	goto H
x:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8391765, e+16)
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
	Fn3151(m, c, f)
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
	aI = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aS = Fn702(m, c, f, aR)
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
func Fn4126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aO, e, W, A, d, B, X, aP, aQ, aR, aS, Y, aT, Z, aa int32
	var ab, l, C, aU, D, c, E, F, G, ac, aV, i, aW, aX, aY, aZ int32
	var a0, a1, n, a2, a3, ad, a4, ae, af, a5, ag, a6, f, a7, o, a8 int32
	var ah, ai, H, I, aj, ak, a9, ba, al, p, am, q, an, r, bb, bc int32
	var ao, bd, ap, aq, be, ar, bf, g, bg, s, bh, as, at, J, K, au int32
	var av, bi, bj, aw, t, ax, u, ay, L, v, bk, bl, bm, bn, j, N int32
	var bo, bp, O, bq, br, bs, P, h, bt, w, bu, az, aA, Q, R, aB int32
	var aC, bv, bw, aD, x, aE, y, aF, bx, S, by, aG, aH, bz, T, bA int32
	var bB, bC, bD, bE, bF, k, bG, aI, aJ, bH, aK, U, bI, bJ, bK, bL int32
	var aL, z, bM, aM, bN, aN, bO, bP int32
	var bQ int64
	V = 0
	aO = m.G0
	e = aO - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6|base.B2i32(A == 8) == V {
		goto s
	}
	d = l0 + W
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == X&255 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[141]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ+aS*24)))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Z = int32(uint32(X) >> 16)
	aa = aT + Z*20
	ab = aa - 12
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	if B == 10 {
		goto t
	}
	D = B
	c = d
	E = V
u:
	if int32(uint32(l)>>(uint(D)%32))&1 != 0 {
		goto a
	}
	F = aa - 16
	if base.B2i32(l&29360128 == 0)|base.B2i32(D&255 != 8) != 0 {
		goto c
	}
	if l&4194304 != 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bb&32 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ar = Fn3118(m, r, 388)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ar == 0 {
		goto c
	}
	g = ar
m:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if s == g {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bh&1 != 0 {
		goto x
	}
	aw = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(t == g)
	if t == g {
		u = ax
		goto e
	}
	if t != 0 {
		aw = t
		goto y
	}
	u = ax
e:
	ay = u
z:
	if ay != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(ab)))
	if L&4096 != 0 {
		goto A
	}
B:
	if L&32768 == 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bm != 8 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, _consts[21]))
	j = bn
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if bo == 8 {
		goto D
	}
	if N != 0 {
		P = N
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != 0 {
		goto E
	}
F:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = bs
	goto C
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return bP + 28
s:
	if A != 1 {
		d = 0
		goto l
	}
	d = W
	goto l
t:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = aU
	c = C + 8
	E = C
	goto u
g:
	bQ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bQ
	m.StepsLeft = b - 1
	k = Fn4662(m, e+8)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aI == 10 {
		goto G
	}
	aK = d
	U = aI
H:
	switch U {
	case 0:
		aL = 8463158
		goto o
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	bL = Fn656(m, U)
	a = m.M
	b = m.StepsLeft
	z = bL
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	m.StepsLeft = b - 1
	Fn672(m, Y, Z, 8457226, e)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aM&64 != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = bN - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto a
	}
	if aM&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	goto a
M:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	m.StepsLeft = b - 1
	bE = Fn3142(m, G, bD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto a
	}
	goto g
v:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if l&524288 != 0 {
		goto M
	}
	ac = G + 4
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	i = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac+aV<<3) <= uint32(i) {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if aW&8 != 0 {
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a2&32 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ag = Fn3118(m, n, 388)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if ag == 0 {
		goto i
	}
	f = ag
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if o == f {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a8&1 != 0 {
		goto Q
	}
	al = o
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(p == f)
	if p == f {
		q = am
		goto j
	}
	if p != 0 {
		al = p
		goto R
	}
	q = am
j:
	an = q
S:
	if an != 0 {
		goto a
	}
i:
	i = i + 8
	goto N
O:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	m.StepsLeft = b - 1
	a0 = Fn3142(m, aX, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		goto i
	}
	goto a
b:
	m.StepsLeft = b
	return 0
P:
	a3 = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(ad-1)>>2)) < uint32(a3) {
		goto T
	}
U:
	m.StepsLeft = b - 1
	af = Fn3111(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if af != 0 {
		f = af
		goto p
	}
	goto i
T:
	a4 = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+ad)))
	if ae != 0 {
		f = ae
		goto p
	}
	goto U
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if ah == 0 {
		goto V
	}
	ai = ah + 1
	H = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ai - 1
	aj = 0
	ak = base.B2i32(I != aj)
	if I == aj {
		q = ak
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+288))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+H)))
	if ba != f {
		ai = I
		H = H + 4
		goto W
	}
	q = ak
	goto j
V:
	an = 0
	goto S
w:
	bc = *(*int32)(unsafe.Add(a, _consts[36]))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(int32(uint32(ao-1)>>2)) < uint32(bc) {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	aq = Fn3111(m, r, 0, 128)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if aq != 0 {
		g = aq
		goto m
	}
	goto c
X:
	bd = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = *(*int32)(unsafe.Add(a, uint32(bd+ao)))
	if ap != 0 {
		g = ap
		goto m
	}
	goto Y
x:
	as = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if as == 0 {
		goto Z
	}
	at = as + 1
	J = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = at - 1
	au = 0
	av = base.B2i32(K != au)
	if K == au {
		u = av
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)+288))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+J)))
	if bj != g {
		at = K
		J = J + 4
		goto aa
	}
	u = av
	goto e
Z:
	ay = 0
	goto z
A:
	v = 0
	m.StepsLeft = b - 1
	bk = Fn753(m, c, v, 2, v, v, v)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto a
	}
	goto B
d:
	if E != 0 {
		goto ab
	}
ac:
	S = 0
	by = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = *(*int32)(unsafe.Add(a, uint32(by)+32))
	if aG == S {
		T = S
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if aH == 0 {
		T = S
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	T = int32(uint32(bz) >> 31)
q:
	m.StepsLeft = b - 1
	bA = Fn3130(m, L, c, T, 1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA == 0 {
		goto g
	}
	goto a
r:
	if h == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if w == h {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bu&1 != 0 {
		goto ad
	}
	aD = w
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = base.B2i32(x == h)
	if x == h {
		y = aE
		goto k
	}
	if x != 0 {
		aD = x
		goto ae
	}
	y = aE
k:
	aF = y
af:
	if aF != 0 {
		goto a
	}
	goto d
n:
	h = 0
	goto r
ag:
	h = P
	goto r
f:
	goto ag
D:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = bp
	goto f
E:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bq != 1 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if br != 0 {
		P = 0
		goto f
	}
	goto F
ad:
	az = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if az == 0 {
		goto ah
	}
	aA = az + 1
	Q = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = aA - 1
	aB = 0
	aC = base.B2i32(R != aB)
	if R == aB {
		y = aC
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)+288))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+Q)))
	if bw != h {
		aA = R
		Q = Q + 4
		goto ai
	}
	y = aC
	goto k
ah:
	aF = 0
	goto af
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bx != 0 {
		goto g
	}
	goto ac
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	aK = aJ + 8
	U = bH
	goto H
o:
	z = aL
	goto h
J:
	aL = 8477279
	goto o
I:
	z = 8481381
	goto h
K:
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	z = bK + 16
	goto h
L:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn4265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, C, D, E, o, q, d, aq, g, ar, F, as, G, at, H int32
	var au, I, J, av, K, aw, ax, j, L, r, ay, N, az, O, P, aA int32
	var aB, aC, aD, aE, Q, aF, s, aG, aH, aI, R, aJ, h, aK, aL, aM int32
	var aN, S, t, T, u, v, U, aO, aP, aQ, aR, V, aS, aT, aU, w int32
	var W, aV, aW, i, x, X, e, aX, Y, aY, aZ, k, Z, y, a0, aa int32
	var a1, ab, ac, f, ad, ae, a2, l, a3, a4, a5, a6, a7, a8, a9, ba int32
	var af, bb, ag, bc, bd, be, bf, bg, bh, ah, ai, aj, bi, p, z, bj int32
	var bk, ak, bl, al, bm, n, bn, am, an, bo, A, B, bp, ao, bq int32
	var br, bs, bt, bu int64
	_ = bg
	ap = m.G0
	c = ap - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+196))
	E = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if E != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if base.B2i32(h == 0)|D != 0 {
		t = h
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aK != 10206340 {
		T = h
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aL&64 != 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = aN
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if D == 0 {
		goto h
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+18)))
	if bi&32 == ai {
		goto i
	}
	p = l0 + 40
	z = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if uint32(bj) <= uint32(z) {
		goto i
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bk == 0 {
		goto q
	}
	ak = p + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl | 2
q:
	p = p + 16
	z = z + 1
	goto p
g:
	u = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	m.StepsLeft = b - 1
	Fn4425(m, v, aQ+u, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	w = 32
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aS | aU&w
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+16))
	i = aW
	x = aV * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if X == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(i+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 12 {
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aY == 0 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(aZ != 10)|base.B2i32(Z != 1) == 0 {
		goto v
	}
	ab = Z
	ac = k
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bg = Fn4450(m, f, aX, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	ah = 24
	i = i + ah
	x = x - ah
	goto t
f:
	if t == 0 {
		goto c
	}
	T = t
	goto g
m:
	o = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = l0 + o
	d = q + 32
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+41))))
	if aq == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == 26 {
		goto A
	}
	I = g
	J = G
B:
	if J&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, I)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	K = o + (l1 + 32)
	br = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aw == 0 {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(ax != 10)|base.B2i32(L != 1) == 0 {
		goto C
	}
	O = L
	P = j
D:
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q+40))))
	if aA != 10 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if aC == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	Q = *(*int32)(unsafe.Add(a, uint32(aE+(d-l0-32)>>2)))
	if Q != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aF = Fn4271(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = aF
F:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aG&33554431 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3172(m, aH+24, s)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	R = o + 16
	if E<<4 != R {
		o = R
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = aJ
	goto f
z:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if at&2 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = au
	goto B
C:
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if N&65280 == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	O = az
	P = r
	goto D
E:
	s = Q
	goto F
n:
	S = h
	goto o
r:
	m.StepsLeft = b - 1
	U = Fn4409(m, u)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	m.StepsLeft = b - 1
	Fn4417(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + w + (Y - (l1 + w))
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if aa&65280 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = a1
	ac = y
	goto w
x:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad + 1
	bu = *(*int64)(unsafe.Add(a, uint32(c)))
	ae = ad * 24
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = ae + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a4&64 != 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5 & -17
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a6&64 == 0 {
		goto H
	}
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a8 == 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		ba = Fn4387(m, e+16, a9)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = af
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = (af | bb) << 2
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ag+bc)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(be+ag))) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bf + 1
	goto j
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
	goto I
J:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(al)+196))
	n = 0
	m.StepsLeft = b - 1
	Fn3107(m, bm, l0, al, n, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	if bo&32 == am {
		goto l
	}
	A = l0 + 40
	B = am
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if uint32(bp) <= uint32(B) {
		goto l
	}
	ao = A + 4
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bq & -3
	A = A + 16
	B = B + 1
	goto K
i:
	goto J
l:
	goto h
}
func Fn4335(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = Fn4601(m, l0, e+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = ag
A:
	m.StepsLeft = b - 1
	Fn4547(m, e+16)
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
	ac = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8430418, e)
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
	ae = Fn4601(m, e+16, l1)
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
	Fn4530(m, d)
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
	Fn4270(m, d)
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
	Fn4530(m, c)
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
	aB = Fn4284(m, c)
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
	aG = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	p = aG
m:
	m.StepsLeft = b - 1
	K = Fn4606(m, o, p)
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
	Fn4530(m, c)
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
	Fn4371(m, y, 8542345, y)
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
	G = Fn4601(m, F, D)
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
	az = Fn4282(m, c)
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
	aE = Fn4282(m, d)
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
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
F:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4420(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var x, aD, aE, O, aF, P, Q, aG, R, aH, aI, aJ, o, y, aK, S int32
	var aL, T, U, aM, V, z, aN, p, d, A, e, aO, aP, f, W, i int32
	var X, Y, n, Z, q, B, aa, ab, aQ, aR, ac, aS, aT, aU, ad, aV int32
	var aW, aX, aY, j, r, C, aZ, D, ae, af, ag, ah, g, k, h, ai int32
	var E, s, l, F, aj, ak, a0, a1, al, a2, a3, a4, am, G, a5, a6 int32
	var a7, t, H, a8, an, a9, ao, ba, bb, bc, c, u, I, bd, J, ap int32
	var aq, ar, as, at, be, bf, bg, au, bh, bi, bj, av, K, L, aw, bk int32
	var bl, bm, v, N, bn, ax, bo, ay, w, az, aA, bp, bq, aB, br, bs int32
	var bt, aC, bu int32
	var bv, bw int64
	x = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD == x {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = aL << 2
	U = 0 - T
	if U != 0 {
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z != aN {
		goto i
	}
	w = x
	az = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = w + V
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aB = (bp | bq) << 2
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aB+br)))
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bt+aB))) = w
	aC = az + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aC) < uint32(bu) {
		w = w + 24
		az = aC
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&8 != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = aF << 2
	Q = O - P
	if Q != 0 {
		goto k
	}
l:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aH == R {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[143]))
	aJ = *(*int32)(unsafe.Add(a, _consts[144]))
	o = aJ
	y = aI * 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == aK {
		goto n
	}
o:
	S = 12
	o = o + S
	y = y - S
	goto m
k:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aG+P, int32(255), Q)
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	goto o
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aM+T, int32(255), U)
	goto h
i:
	p = x
	d = 0
	A = z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = p + V
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aO == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	au = (bf | bg) << 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(au+bh)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bj+au))) = p
	av = d + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av) < uint32(K) {
		p = p + 24
		d = av
		A = K
		goto p
	}
	aw = K
r:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bk == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[143]))
	bm = *(*int32)(unsafe.Add(a, _consts[144]))
	v = bm
	N = bl * 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto t
	}
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	aw = L
	goto r
b:
	goto u
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aP == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, _consts[143]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aY = *(*int32)(unsafe.Add(a, _consts[144]))
	j = aX
	r = aY
	C = aW * 12
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto x
	}
	g = e
	k = e
	h = d
	ai = A
	E = d
	s = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = E + 1
	if uint32(ai) <= uint32(l) {
		L = h
		goto b
	}
	F = k + 24
	aj = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if aj == 0 {
		k = F
		E = l
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g))) = bw
	ak = *(*int32)(unsafe.Add(a, uint32(k+40)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a1
	al = (ak | a0) << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(al+a2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a4+al))) = h * 24
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(uint32(am) <= uint32(h))|base.B2i32(uint32(l) < uint32(am)) == 0 {
		goto y
	}
z:
	if uint32(s) <= uint32(l) {
		goto A
	}
	at = s
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = g + 24
	k = F
	h = h + 1
	ai = be
	E = l
	s = at
	goto c
v:
	f = e
	W = e
	i = d
	X = A
	Y = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = W
	Z = Y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = Z + 1
	if uint32(X) <= uint32(q) {
		L = i
		goto b
	}
	B = n + 24
	aa = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if aa == 0 {
		n = B
		Z = q
		goto D
	}
	bv = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = bv
	ab = *(*int32)(unsafe.Add(a, uint32(n+40)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(n+44)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aR
	ac = (ab | aQ) << 2
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ac+aS)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aU+ac))) = i * 24
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(uint32(ad) <= uint32(i))|base.B2i32(uint32(q) < uint32(ad)) == 0 {
		goto E
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = f + 24
	W = B
	i = i + 1
	X = aV
	Y = q
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	goto F
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if l0 == aZ {
		goto G
	}
	ag = j
H:
	ah = 12
	j = ag
	r = r + ah
	C = C - ah
	goto w
G:
	D = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(D) < uint32(j) {
		goto I
	}
	ae = j
J:
	if uint32(D) < uint32(d+1) {
		goto K
	}
	af = ae
L:
	ag = af
	goto H
I:
	ae = D
	goto J
K:
	af = j
	goto L
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	goto z
A:
	G = s
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a5 != 0 {
		goto N
	}
O:
	ba = *(*int32)(unsafe.Add(a, _consts[143]))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(a, _consts[144]))
	c = bb
	u = bc
	I = ba * 12
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto Q
	}
	if uint32(c) <= uint32(l) {
		G = c
		goto M
	}
	at = c
	goto B
N:
	a6 = *(*int32)(unsafe.Add(a, _consts[143]))
	a7 = *(*int32)(unsafe.Add(a, _consts[144]))
	t = a7
	H = a6 * 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a8 != l0 {
		goto d
	}
	an = t + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a9 != G {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = h
d:
	ao = 12
	t = t + ao
	H = H - ao
	goto R
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if l0 == bd {
		goto S
	}
	ar = c
T:
	as = 12
	c = ar
	u = u + as
	I = I - as
	goto P
S:
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(J) < uint32(c) {
		goto U
	}
	ap = c
V:
	if uint32(J) < uint32(G+1) {
		goto W
	}
	aq = ap
X:
	ar = aq
	goto T
U:
	ap = J
	goto V
W:
	aq = c
	goto X
t:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn != l0 {
		goto e
	}
	ax = v + 4
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bo != z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
e:
	ay = 12
	v = v + ay
	N = N - ay
	goto s
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ag, j, n, d, k, e, E, ah, ai, aj, ak, al, am, an, ao int32
	var f, F, i, ap, o, G, aq, H, p, ar, q, I, as, J, r, at int32
	var s, K, au, L, N, av, t, O, aw, u, P, v, c, ax, g, ay int32
	var w, x, y, Q, R, S, z, T, A, U, az, V, aA, W, aB, aC int32
	var aD, aE, X, Y, Z, aF, B, h, aG, aH, aa, ab, aI, aJ, aK, l int32
	var C, aL, ac, ad, ae, af, aM, aN, aO, aP int32
	var aQ int64
	D = 0
	ag = m.G0
	j = ag - 16
	m.G0 = j
	n = D
	d = 5381
	k = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l1 + n
	E = l2 + k
	if 8 <= uint32(E) {
		goto n
	}
	i = l1 - k
	switch E - 1 {
	case 0:
		goto o
	case 1:
		s = i
		K = d
		goto e
	case 2:
		goto p
	case 3:
		q = i
		I = d
		goto f
	case 4:
		goto q
	case 5:
		o = i
		G = d
		goto g
	case 6:
		goto r
	default:
		t = d
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 0
	P = O + (t|aw)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	if v == -1 {
		goto b
	}
	c = v + O
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax != t|-2147483648 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ay != l2 {
		goto a
	}
	w = 0
	if l2 == w {
		A = w
		goto h
	}
	x = g + 16
	y = l1
	Q = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R == S {
		goto v
	}
	A = R - S
h:
	if A != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&64 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	V = az - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto c
	}
	if U&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aB+(aC|aD)<<2))) = W
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aE - X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = Y - X
	aF = base.I32_div_u_s(v, int32(24))
	if Z != aF {
		goto d
	}
	B = Y*24 - 40
	h = Z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h == 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+B))))
	if aH == 0 {
		B = B - 24
		h = h - 1
		goto z
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aa) < uint32(h) {
		goto B
	}
	ab = h
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ab
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aI == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[143]))
	aK = *(*int32)(unsafe.Add(a, _consts[144]))
	l = aK
	C = aJ * 12
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aL {
		goto E
	}
F:
	af = 12
	l = l + af
	C = C - af
	goto D
n:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	F = 8
	n = n + F
	d = ah + (ai+(aj+(ak+(al+(am+(an+(ao+d*f)*f)*f)*f)*f)*f)*f)*f
	k = k - F
	goto m
j:
	av = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	t = av + L*33
	goto s
e:
	au = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	L = au + K*33
	N = s + 1
	goto j
k:
	at = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	K = at + J*33
	goto e
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	J = as + I*33
	r = q + 1
	goto k
l:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	I = ar + H*33
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	H = aq + G*33
	p = o + 1
	goto l
r:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = l1 - k + 1
	G = ap + d*33
	goto g
o:
	L = d
	N = i
	goto j
p:
	J = d
	r = i
	goto k
q:
	H = d
	p = i
	goto l
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
a:
	u = c
	P = c + 12
	goto t
v:
	z = 1
	T = Q - z
	if T != 0 {
		x = x + z
		y = y + z
		Q = T
		goto u
	}
	A = w
	goto h
w:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	goto y
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aM == 0 {
		goto G
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto i
	}
	goto b
B:
	ab = aa
	goto C
E:
	ac = l + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ad) < uint32(h) {
		goto H
	}
	ae = h
I:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	goto F
H:
	ae = ad
	goto I
}
func Fn4468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Y, d, Z, i, aa, ab, g, ac, u, ad, ae, v, w, x, y int32
	var af, n, e, ag, ah, z, A, ai, aj, ak, k, o, al, B, C, D int32
	var E, am, an, ao, ap, j, aq, p, ar, c, as, F, at, G, au, av int32
	var H, I, J, K, q, h, L, aw, N, ax, O, ay, az, aA, aB, P int32
	var Q, R, r, f, aC, aD, S, T, aE, aF, aG, l, s, aH, U, V int32
	var W, X, aI, aJ, aK, aL int32
	var aM, aN int64
	t = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto h
	}
	j = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aq) <= uint32(j) {
		goto b
	}
	p = j * 24
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = p + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 0 {
		goto j
	}
k:
	j = j + 1
	goto i
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(i) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ab + i<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac != 0 {
		goto m
	}
n:
	i = i + 1
	goto l
m:
	m.StepsLeft = b - 1
	u = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u&1 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = w - v
	y = 24
	af = base.I32_div_u_s(i*y, y)
	if x != af {
		goto e
	}
	n = w<<4 - 24
	e = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+n))))
	if ah == 0 {
		n = n - 16
		e = e - 1
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(z) < uint32(e) {
		goto q
	}
	A = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[143]))
	ak = *(*int32)(unsafe.Add(a, _consts[144]))
	k = ak
	o = aj * 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == al {
		goto t
	}
u:
	E = 12
	k = k + E
	o = o - E
	goto s
d:
	if u&2 != 0 {
		goto b
	}
	goto n
a:
	m.StepsLeft = b
	return
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if am != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto d
q:
	A = z
	goto r
t:
	B = k + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) < uint32(e) {
		goto w
	}
	D = e
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto u
w:
	D = C
	goto x
v:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	F = m.T0[l1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if F&1 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G+(au|av)<<2)))
	if p != H {
		goto y
	}
	q = 0
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto A
	}
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ay+(az|aA)<<2))) = O
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB - P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = Q - P
	if R != j {
		goto f
	}
	r = Q*24 - 40
	f = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+r))))
	if aD == 0 {
		r = r - 24
		f = f - 1
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(S) < uint32(f) {
		goto G
	}
	T = f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aE == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[143]))
	aG = *(*int32)(unsafe.Add(a, _consts[144]))
	l = aG
	s = aF * 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aH {
		goto J
	}
K:
	X = 12
	l = l + X
	s = s - X
	goto I
c:
	if F&2 != 0 {
		goto b
	}
	goto k
y:
	I = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + G
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != p {
		I = K
		goto L
	}
	q = J
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L&64 != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto g
	}
	if L&128 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto B
M:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	goto D
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aI != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
G:
	T = S
	goto H
J:
	U = l + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(V) < uint32(f) {
		goto O
	}
	W = f
P:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	goto K
O:
	W = V
	goto P
N:
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Y, d, Z, i, aa, ab, g, ac, u, ad, ae, v, w, x, y int32
	var af, n, e, ag, ah, z, A, ai, aj, ak, k, o, al, B, C, D int32
	var E, am, an, ao, ap, j, aq, p, ar, c, as, F, at, G, au, av int32
	var H, I, J, K, q, h, L, aw, N, ax, O, ay, az, aA, aB, P int32
	var Q, R, r, f, aC, aD, S, T, aE, aF, aG, l, s, aH, U, V int32
	var W, X, aI, aJ, aK, aL int32
	var aM, aN int64
	t = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto h
	}
	j = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aq) <= uint32(j) {
		goto b
	}
	p = j * 24
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = p + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 0 {
		goto j
	}
k:
	j = j + 1
	goto i
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(i) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ab + i<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac != 0 {
		goto m
	}
n:
	i = i + 1
	goto l
m:
	m.StepsLeft = b - 1
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u&1 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = w - v
	y = 24
	af = base.I32_div_u_s(i*y, y)
	if x != af {
		goto e
	}
	n = w<<4 - 24
	e = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+n))))
	if ah == 0 {
		n = n - 16
		e = e - 1
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(z) < uint32(e) {
		goto q
	}
	A = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[143]))
	ak = *(*int32)(unsafe.Add(a, _consts[144]))
	k = ak
	o = aj * 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == al {
		goto t
	}
u:
	E = 12
	k = k + E
	o = o - E
	goto s
d:
	if u&2 != 0 {
		goto b
	}
	goto n
a:
	m.StepsLeft = b
	return
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if am != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto d
q:
	A = z
	goto r
t:
	B = k + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) < uint32(e) {
		goto w
	}
	D = e
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto u
w:
	D = C
	goto x
v:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if F&1 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G+(au|av)<<2)))
	if p != H {
		goto y
	}
	q = 0
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto A
	}
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ay+(az|aA)<<2))) = O
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB - P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = Q - P
	if R != j {
		goto f
	}
	r = Q*24 - 40
	f = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+r))))
	if aD == 0 {
		r = r - 24
		f = f - 1
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(S) < uint32(f) {
		goto G
	}
	T = f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aE == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[143]))
	aG = *(*int32)(unsafe.Add(a, _consts[144]))
	l = aG
	s = aF * 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aH {
		goto J
	}
K:
	X = 12
	l = l + X
	s = s - X
	goto I
c:
	if F&2 != 0 {
		goto b
	}
	goto k
y:
	I = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + G
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != p {
		I = K
		goto L
	}
	q = J
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L&64 != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto g
	}
	if L&128 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto B
M:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	goto D
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aI != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
G:
	T = S
	goto H
J:
	U = l + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(V) < uint32(f) {
		goto O
	}
	W = f
P:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	goto K
O:
	W = V
	goto P
N:
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, d, v, ad, o, w, j, k, ae, c, af, x, ag, y, ah, ai int32
	var z, A, B, C, p, g, D, aj, E, ak, F, al, am, an, ao, G int32
	var H, I, ap, q, e, aq, ar, J, K, as, at, au, l, r, av, L int32
	var N, O, P, aw, ax, ay, az, s, Q, aA, i, h, aB, R, aC, aD int32
	var S, T, U, V, aE, t, f, aF, aG, W, X, aH, aI, aJ, n, u int32
	var aK, Y, Z, aa, ab, aL, aM, aN, aO int32
	var aP, aQ int64
	ac = m.G0
	d = ac - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad&4 == 0 {
		goto h
	}
	s = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto a
	}
	Q = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Q - 1
	h = aA + i<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aB == 0 {
		s = i
		goto i
	}
	m.StepsLeft = b - 1
	R = m.T0[l1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if R&1 == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD - S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = T - S
	V = 24
	aE = base.I32_div_u_s(i*V, V)
	if U != aE {
		goto d
	}
	t = T<<4 - 24
	f = U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+t))))
	if aG == 0 {
		t = t - 16
		f = f - 1
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(W) < uint32(f) {
		goto m
	}
	X = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aH == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[143]))
	aJ = *(*int32)(unsafe.Add(a, _consts[144]))
	n = aJ
	u = aI * 12
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 == aK {
		goto p
	}
q:
	ab = 12
	n = n + ab
	u = u - ab
	goto o
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	o = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	w = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = w - 1
	k = j * 24
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = k + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af == 0 {
		o = j
		goto r
	}
	m.StepsLeft = b - 1
	x = m.T0[l1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if x&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y+(ah|ai)<<2)))
	if k != z {
		goto t
	}
	p = 0
u:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(al+(am|an)<<2))) = F
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = H - G
	ap = base.I32_div_u_s(k, int32(24))
	if I != ap {
		goto f
	}
	q = H*24 - 40
	e = I
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+q))))
	if ar == 0 {
		q = q - 24
		e = e - 1
		goto z
	}
A:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(e) {
		goto B
	}
	K = e
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if as == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[143]))
	au = *(*int32)(unsafe.Add(a, _consts[144]))
	l = au
	r = at * 12
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == av {
		goto E
	}
F:
	P = 12
	l = l + P
	r = r - P
	goto D
e:
	if j == 0 {
		goto a
	}
	if x&2 == 0 {
		w = j
		goto s
	}
	goto a
b:
	m.StepsLeft = b
	return
t:
	A = z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + y
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != k {
		A = C
		goto G
	}
	p = B
	goto u
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto g
	}
	if D&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto w
H:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	goto y
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aw != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
B:
	K = J
	goto C
E:
	L = l + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(e) {
		goto J
	}
	O = e
K:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	goto F
J:
	O = N
	goto K
I:
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto e
c:
	if i == 0 {
		goto a
	}
	if R&2 == 0 {
		Q = i
		goto j
	}
	goto a
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto c
m:
	X = W
	goto n
p:
	Y = n + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) < uint32(f) {
		goto M
	}
	aa = f
N:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
	goto q
M:
	aa = Z
	goto N
L:
	aQ = *(*int64)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(d))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if l1 != 152 {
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
	Fn4423(m, l0)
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
	N = 631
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
	Fn4423(m, l0)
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
	Fn4420(m, l0)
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
	ay = Fn4873(m, P)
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
	Fn4827(m, S)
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
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, 2766)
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
	Fn4827(m, d)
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
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
m:
	N = 2767
	goto n
y:
	m.StepsLeft = b - 1
	aw = Fn4825(m, P)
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
	Fn6405(m, S)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, f, aC, c, B, C, R, S, T, U, p, D, q, V, aD int32
	var W, aE, X, Y, Z, aa, ab, E, j, v, r, ac, s, t, aF, aG int32
	var ad, ae, aH, af, d, h, e, u, ag, ah, ai, aj, aI, ak, F, k int32
	var l, n, al, aJ, am, o, G, H, I, aK, an, ao, ap, aq, aL, ar int32
	var J, as, K, L, N, w, at, O, P, au, aM, aN, av, aO, aw, ax int32
	var ay, az, x, y, z, A, g int32
	var aA, aP, Q, aQ float64
	i = 0
	aA = float64(0)
	aB = m.G0
	f = aB - 16
	m.G0 = f
	if l1 == i {
		g = i
		goto a
	}
	if l5 != 0 {
		goto j
	}
k:
	if l6 != 0 {
		goto l
	}
m:
	c = l0
	B = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = C - 9
	S = 0
	if base.B2i32(23 < uint32(R))|base.B2i32(int32(1)<<(uint(R)%32)&8388639 == S) == S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	switch C - 43 {
	case 0, 2:
		goto p
	default:
	}
	p = c
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((D-48)&255) <= 9 {
		goto r
	}
	if D != 46 {
		g = i
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((aE-48)&255) {
		g = i
		goto a
	}
	X = p
	Y = 0
	Z = l4
	aa = i
	ab = 1
s:
	E = ab
	j = X
	v = Y
	r = i
	ac = Z
	s = aa
	t = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto t
	}
	if l3 != 0 {
		goto u
	}
	if ac&1 != 0 {
		goto v
	}
	ad = 1
	ae = j + ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aH == 46 {
		goto w
	}
	af = 2
x:
	d = ae
	h = 5
	e = af
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((u-48)&255) <= 9 {
		goto y
	}
	if base.B2i32(u != 46)|e == 0 {
		goto z
	}
	if u != 101 {
		goto A
	}
	if 1 < uint32(e) {
		k = d
		l = h
		n = e
		goto b
	}
B:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ai - 43 {
	case 0, 2:
		goto C
	default:
		ak = ai
		F = d
	}
D:
	if uint32((ak-48)&255) < 10 {
		x = F
		y = l4
		z = h
		A = e
		goto c
	}
	k = F
	l = h
	n = e
b:
	if r < 11 {
		o = k
		G = l
		Q = aA
		goto d
	}
	al = 1
	if l5 == 0 {
		x = k
		y = al
		z = l
		A = n
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ == 45 {
		goto E
	}
	am = 1
F:
	*(*int32)(unsafe.Add(a, uint32(l5))) = am
	x = k
	y = al
	z = l
	A = n
c:
	E = 1
	j = x
	ac = y
	s = z
	t = A
	goto g
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto k
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aC)
	goto m
o:
	T = 1
	c = c + T
	B = B - T
	goto n
p:
	U = c + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	p = U
	goto q
r:
	q = p + 1
	V = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 48 {
		W = 0
		X = q - 1
		Y = W
		Z = i
		aa = 4
		ab = W
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	q = q + 1
	V = aD
	goto G
H:
	E = 0
	j = ah
	v = v*10 + u - 48
	r = r + ag
	s = h
	t = e
	goto g
d:
	if o == c+B {
		goto e
	}
	H = l0 + l1
	I = o
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	an = aK - 9
	ao = 0
	if base.B2i32(23 < uint32(an))|base.B2i32(int32(1)<<(uint(an)%32)&8388639 == ao) == ao {
		goto J
	}
	if H == o {
		goto e
	}
	aq = 0
	if l4 == aq {
		g = aq
		goto a
	}
	if l6 == 0 {
		goto e
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aL)
e:
	if G == 4 {
		goto K
	}
	az = 5
	if l3 == 0 {
		g = az
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = Q
	g = az
	goto a
t:
	if base.B2i32(l3 == 0)&(l4^1) != 0 {
		d = j
		h = s
		e = t
		goto h
	}
	if 10 < r {
		k = j
		l = s
		n = t
		goto b
	}
	d = j
	h = s
	e = t
	goto h
u:
	m.StepsLeft = b - 1
	aP = Fn286(m, c, f+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
		o = aG
		G = 5
		Q = aP
		goto d
	}
L:
	m.StepsLeft = b
	return 0
v:
	o = j
	G = 5
	Q = aA
	goto d
w:
	af = ad
	goto x
y:
	ag = 1
	ah = d + ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	goto H
z:
	x = d
	y = l4
	z = h
	A = e
	goto c
A:
	if u != 69 {
		k = d
		l = h
		n = e
		goto b
	}
	if uint32(e) < 2 {
		goto B
	}
	k = d
	l = h
	n = e
	goto b
C:
	aj = d + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ak = aI
	F = aj
	goto D
E:
	am = -1
	goto F
J:
	ap = 1
	H = H - ap
	I = I + ap
	goto I
K:
	if r != 10 {
		goto f
	}
	ar = o - 10
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if base.B2i32(J == 0)|base.B2i32(J != as) != 0 {
		O = J
		P = as
		goto i
	}
	K = ar + 1
	L = 10216813
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if w == 0 {
		O = w
		P = N
		goto i
	}
	at = 1
	if w == N {
		K = K + at
		L = L + at
		goto M
	}
	O = w
	P = N
i:
	au = O - P
	if au < 0 {
		goto f
	}
	if au == 0 {
		goto N
	}
O:
	if l3 != 0 {
		goto P
	}
Q:
	av = 5
	if l5 == 0 {
		g = av
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO == 45 {
		goto R
	}
	aw = 1
S:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aw
	g = av
	goto a
f:
	ax = 4
	if l2 == 0 {
		g = ax
		goto a
	}
	if C == 45 {
		goto T
	}
	ay = v
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay
	g = ax
	goto a
N:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aM == 45 {
		goto f
	}
	goto O
P:
	m.StepsLeft = b - 1
	aQ = Fn286(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = aQ
	goto Q
R:
	aw = -1
	goto S
T:
	ay = 0 - v
	goto U
}
func Fn4620(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, d, b, D, h, i, j, E, F, G, H, I, J, K, k, L int32
	var l, N, O, n, P, o, Q, p, R, S, e, T, U, V, W, q int32
	var X, r, Y, Z, aa, s, ab, ac, ad, ae, af, ag, ah, t, u, ai int32
	var aj, ak, al, am, an, v, ao, w, x, ap, aq, ar, as, at, y, z int32
	var au, A, g, av, aw, ax, ay, B, f, az int32
	var aA, aB float64
	var aC, aD, aE int64
	C = m.G0
	d = C - 32
	m.G0 = d
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch D - 2 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5, 7:
		goto e
	case 6:
		goto m
	case 8:
		goto n
	default:
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4365(m, 2, 8535111, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 10 {
		goto q
	}
	A = b
	g = y
r:
	switch g {
	case 0:
		B = 8463158
		goto f
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = c - 1
	ay = Fn656(m, g)
	a = m.M
	c = m.StepsLeft
	f = ay
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = c - 1
	Fn4373(m, 8429940, d)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
e:
	goto p
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if ai != 0 {
		goto v
	}
	w = t
	x = u
w:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+72))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, w, d+8, 19)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ah + 8
	goto d
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4365(m, 2, 8535023, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	I = Fn4619(m, j, d+28, d+8)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	switch I - 4 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8505906, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	if W != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto D
	}
	s = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	goto a
k:
	aA = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aA, float64(-1))
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h - 1
	if i < h {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
x:
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8518197, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		goto a
	}
b:
	m.StepsLeft = c
	return
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4827(m, R)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aB, float64(-1))
	goto a
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4827(m, N)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = n - 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	r = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn4827(m, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
F:
	m.StepsLeft = c - 1
	Fn6405(m, e)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	s = 6
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, d+8)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = v
	x = ao
	goto w
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	g = au
	goto r
f:
	f = B
	goto c
t:
	B = 8477279
	goto f
s:
	f = 8481381
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = ax + 16
	goto c
}
func Fn4813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bC, f, k, bD, bE, J, bF, bG, aE, af, aF, aG, l, g, j int32
	var K, bH, aH, L, ag, N, bI, aI, O, ah, P, bJ, ai, Q, aj, R int32
	var bK, aJ, aK, n, o, A, bL, S, ak, bM, aL, aM, aN, aO, al, aP int32
	var am, s, t, T, aQ, bN, aR, aS, U, aT, an, aU, bO, bP, bQ, bR int32
	var bS, u, ao, ap, aq, aV, aW, bT, aX, aY, d, h, v, ar, B, e int32
	var V, bU, aZ, W, as, X, bV, a0, Y, at, Z, bW, au, aa, av, ab int32
	var bX, a1, a2, p, q, C, bY, ac, aw, bZ, a3, a4, a5, a6, ax, a7 int32
	var ay, w, x, ad, a8, b0, a9, ba, y, bb, bc, az, b1, D, E, b2 int32
	var bd, be, b3, b4, bf, b5, b6, b7, F, aA, bg, aB, G, b8, b9, ca int32
	var cb, cc, bh, cd, ce, cf, cg, bi, ch, ci, bj, bk, bl, bm, cj, H int32
	var ck, bn, bo, cl, cm, bp, cn, co, ae, c, bq, cp, cq, r, br, cr int32
	var cs, ct, cu, cv, bs, bt, cw, cx, cy, cz, bu, bv, cA, cB, cC, cD int32
	var cE, bw, I, bx, aC, z, by, cF, bz, cG, bA, cH, cI, bB, cJ, cK int32
	var cL, cM, cN, cO, i int32
	var cP int64
	_, _ = cs, cE
	aD = 0
	bC = m.G0
	f = bC - 32
	m.G0 = f
	k = -1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bD == aD {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4682(m, l1+12)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bF != 64 {
		i = k
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bG != 6 {
		i = k
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if 255 < uint32(af) {
		i = k
		goto b
	}
	aF = aE + 16
	aG = aF + af
	l = 0
	g = aF
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = aG - g
	K = 0
	if base.B2i32(g&3 == K)|base.B2i32(j == K) == K {
		goto n
	}
	n = g
	o = j
	A = base.B2i32(j != K)
e:
	if A == 0 {
		goto j
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(37 == bL)|base.B2i32(uint32(o) < 4) == 0 {
		goto o
	}
	aP = n
	am = o
p:
	if am == 0 {
		goto j
	}
	s = aP
	t = am
c:
	T = s
	aQ = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 37 == bN {
		goto r
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		T = T + aR
		aQ = aS
		goto q
	}
j:
	U = 0
s:
	if U != 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != bO-1 {
		i = k
		goto b
	}
	if af == 0 {
		goto u
	}
	if l != 0 {
		goto v
	}
	u = 0
w:
	ao = l1 + 16
	ap = l
	aq = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 0 {
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn4711(m, aq, cN)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ao = ao + 4
	ap = ap - 1
	aq = aq + 24
	goto x
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
n:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bH == 37 {
		goto z
	}
	aH = 1
	L = j - aH
	ag = 0
	N = g + aH
	if base.B2i32(N&3 == ag)|base.B2i32(L == ag) != 0 {
		n = N
		o = L
		A = base.B2i32(L != ag)
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bI == 37 {
		s = N
		t = L
		goto c
	}
	aI = 2
	O = j - aI
	ah = 0
	P = g + aI
	if base.B2i32(P&3 == ah)|base.B2i32(O == ah) != 0 {
		n = P
		o = O
		A = base.B2i32(O != ah)
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bJ == 37 {
		s = P
		t = O
		goto c
	}
	ai = 3
	Q = j - ai
	aj = 0
	R = g + ai
	if base.B2i32(R&ai == aj)|base.B2i32(Q == aj) != 0 {
		n = R
		o = Q
		A = base.B2i32(Q != aj)
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bK == 37 {
		s = R
		t = Q
		goto c
	}
	aJ = 4
	aK = j - aJ
	n = g + aJ
	o = aK
	A = base.B2i32(aK != 0)
	goto e
z:
	s = g
	t = j
	goto c
o:
	S = n
	ak = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	aL = bM ^ 623191333
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		s = S
		t = ak
		goto c
	}
	aN = 4
	aO = S + aN
	al = ak - aN
	if 3 < uint32(al) {
		S = aO
		ak = al
		goto A
	}
	aP = aO
	am = al
	goto p
r:
	U = T
	goto s
t:
	aT = U + 1
	if aT == aG {
		i = k
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if an != 37 {
		goto B
	}
	aU = l
C:
	l = aU
	g = U + 2
	goto m
B:
	if base.B2i32(an != 115)&base.B2i32(an != 100) != 0 {
		i = k
		goto b
	}
	aU = l + 1
	goto C
u:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	bQ = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	i = 0
	goto b
v:
	m.StepsLeft = b - 1
	bR = Fn4876(m, 24, l, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	u = bR
	goto w
y:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aW = aV + 16
	bT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = aW + bT
	aY = 0
	d = aW
	h = aY
	v = aY
	ar = aD
	B = -1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aX - d
	V = 0
	if base.B2i32(d&3 == V)|base.B2i32(e == V) == V {
		goto E
	}
	p = d
	q = e
	C = base.B2i32(e != V)
f:
	if C == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(37 == bY)|base.B2i32(uint32(q) < 4) == 0 {
		goto F
	}
	a7 = p
	ay = q
G:
	if ay == 0 {
		goto k
	}
	w = a7
	x = ay
d:
	ad = w
	a8 = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 37 == b0 {
		goto I
	}
	a9 = 1
	ba = a8 - a9
	if ba != 0 {
		ad = ad + a9
		a8 = ba
		goto H
	}
k:
	y = 0
J:
	if y != 0 {
		goto K
	}
	if d == aX {
		goto L
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cj)
	m.StepsLeft = b - 1
	H = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	bn = H + 16
	if e != 0 {
		goto M
	}
N:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+e))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	if h == bo {
		goto O
	}
	bp = B
P:
	m.StepsLeft = b - 1
	cn = Fn4818(m, l0, h, f+8)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ae = h + 1
	c = cn
	bq = bp
Q:
	cp = *(*int32)(unsafe.Add(a, _consts[146]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+68))
	r = cq + bq*28
	switch ae - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ae
	cD = 56
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cD)
	m.StepsLeft = b - 1
	Fn4746(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cE = 11294916
	bw = *(*int32)(unsafe.Add(a, _consts[146]))
	I = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	*(*int32)(unsafe.Add(a, uint32(bw)+44)) = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	bx = *(*int32)(unsafe.Add(a, _consts[146]))
	aC = int32(uint32(ae<<2+15) >> 4)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aC) <= 1 {
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bx)+44))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(bx)+44)) = cI + bB
	aC = aC - bB
	goto T
E:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bU == 37 {
		goto V
	}
	aZ = 1
	W = e - aZ
	as = 0
	X = d + aZ
	if base.B2i32(X&3 == as)|base.B2i32(W == as) != 0 {
		p = X
		q = W
		C = base.B2i32(W != as)
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bV == 37 {
		w = X
		x = W
		goto d
	}
	a0 = 2
	Y = e - a0
	at = 0
	Z = d + a0
	if base.B2i32(Z&3 == at)|base.B2i32(Y == at) != 0 {
		p = Z
		q = Y
		C = base.B2i32(Y != at)
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bW == 37 {
		w = Z
		x = Y
		goto d
	}
	au = 3
	aa = e - au
	av = 0
	ab = d + au
	if base.B2i32(ab&au == av)|base.B2i32(aa == av) != 0 {
		p = ab
		q = aa
		C = base.B2i32(aa != av)
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bX == 37 {
		w = ab
		x = aa
		goto d
	}
	a1 = 4
	a2 = e - a1
	p = d + a1
	q = a2
	C = base.B2i32(a2 != 0)
	goto f
V:
	w = d
	x = e
	goto d
F:
	ac = p
	aw = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = bZ ^ 623191333
	a4 = -2139062144
	if (16843008-a3|a3)&a4 != a4 {
		w = ac
		x = aw
		goto d
	}
	a5 = 4
	a6 = ac + a5
	ax = aw - a5
	if 3 < uint32(ax) {
		ac = a6
		aw = ax
		goto W
	}
	a7 = a6
	ay = ax
	goto G
I:
	y = ad
	goto J
K:
	bb = y + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if bc == 37 {
		goto X
	}
	az = y
Y:
	if d == az {
		goto Z
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b1)
	D = az - d
	m.StepsLeft = b - 1
	E = Fn4873(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	bd = E + 16
	if D != 0 {
		goto aa
	}
ab:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+D))) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	if h == be {
		goto ac
	}
	bf = B
ad:
	m.StepsLeft = b - 1
	b5 = Fn4818(m, l0, h, f+8)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	F = h + 1
	aA = b7
	bg = b5
	aB = bf
ae:
	if aA == 37 {
		goto af
	}
	if aA != 100 {
		goto ag
	}
	bh = u + v*24
	m.StepsLeft = b - 1
	cd = Fn4728(m, bh, 51, bh, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 4
g:
	if F == 0 {
		goto ah
	}
	bi = aB
ai:
	m.StepsLeft = b - 1
	ch = Fn4818(m, l0, F, u+v*24)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bj = F + 1
	bk = v + 1
	bl = ch
	bm = bi
aj:
	d = y + 2
	h = bj
	v = bk
	ar = bl
	B = bm
	goto D
X:
	az = bb
	goto Y
Z:
	F = h
	aA = bc
	bg = ar
	aB = B
	goto ae
aa:
	base.MemoryCopy(m, bd, d, D)
	goto ab
ac:
	b3 = *(*int32)(unsafe.Add(a, _consts[146]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	bf = b4
	goto ad
af:
	bj = F
	bk = v
	bl = bg
	bm = aB
	goto aj
ag:
	G = u + v*24
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b8 != 1 {
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	switch b9 - 6 {
	case 0:
		goto g
	case 1:
		goto ak
	default:
	}
	m.StepsLeft = b - 1
	Fn4563(m, G+8)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto g
ak:
	m.StepsLeft = b - 1
	ca = Fn4728(m, G, 51, G, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 6
	goto g
ah:
	cf = *(*int32)(unsafe.Add(a, _consts[146]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+64))
	bi = cg
	goto ai
L:
	ae = h
	c = ar
	bq = B
	goto Q
M:
	base.MemoryCopy(m, bn, d, e)
	goto N
O:
	cl = *(*int32)(unsafe.Add(a, _consts[146]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	bp = cm
	goto P
i:
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	i = 0
	goto b
l:
	goto i
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	cJ = 51
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cJ)
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cL
	m.StepsLeft = b - 1
	Fn4746(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto l
S:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	cA = 53
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cC
	m.StepsLeft = b - 1
	Fn4746(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = -1
	goto i
R:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if br != 1 {
		goto al
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cr)
	cs = 11294916
	ct = *(*int32)(unsafe.Add(a, _consts[146]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = 4
	bt = cu + cv<<(uint(bs)%32)
	cP = *(*int64)(unsafe.Add(a, uint32(bt)))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cx = *(*int32)(unsafe.Add(a, _consts[146]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+124))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(cy+cz<<(uint(bs)%32))+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	goto i
U:
	z = c - 24
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = z + 24
	if by == r {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(by-4))))
	switch cF - 54 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
h:
	z = z - 28
	goto am
an:
	bA = z + 8
	cH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cH != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = I
	goto h
ao:
	bz = z + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cG != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	*(*int32)(unsafe.Add(a, uint32(bz))) = I
	goto h
}
func Fn4942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ax, a3, c, a4, d, T, O, ay, a5, az, P, F, G, e, Q, r int32
	var U, R, a6, aA, V, S, W, aB, X, aC, i, s, a7, Y, aD, aE int32
	var aF, Z, H, aa, ab, a8, f, j, aG, aH, ac, ad, aI, t, u, v int32
	var ae, a9, k, af, ba, bb, I, aJ, aK, ag, aL, l, w, bc, ah, aM int32
	var aN, aO, ai, J, aj, ak, bd, g, n, aP, aQ, al, am, aR, x, y int32
	var z, an, be, bf, aS, K, aT, aU, ao, aV, o, A, bg, ap, aW, aX int32
	var aY, aq, L, ar, as, bh, h, p, aZ, a0, at, au, a1, B, C, D int32
	var av, bi, bj, bk, bl, bm, N, a2, aw, bn, bo, E, bp, q int32
	ax = 0
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 65536
	d = a4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(d) {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(T != 32)&base.B2i32(T != 9) == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if 9 < uint32((T-48)&255) {
		P = d
		F = 1
		goto g
	}
	O = d + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	if uint32(l1) <= uint32(O) {
		goto A
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	az = O + 1
	if uint32((a5-48)&255) < 10 {
		O = az
		goto z
	}
	P = az - 1
	F = ay
g:
	G = P
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	if uint32(l1) <= uint32(G) {
		q = e
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(Q == 9)|base.B2i32(Q == 32) == 0 {
		goto C
	}
	G = G + 1
	goto B
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	P = d
	F = 1
	goto g
y:
	d = d + 1
	goto w
A:
	P = l1
	F = ay
	goto g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
i:
	aB = c + 12
	X = -1
	aC = 65535
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	if 1|base.B2i32(uint32(l1) <= uint32(s)) == i {
		goto D
	}
	aE = s
	aF = 0
E:
	Z = aC
	H = aE
	aa = aF
	ab = i
j:
	if uint32(l1) <= uint32(H) {
		ae = i
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 9 < uint32((a8-48)&255) {
		ae = i
		goto k
	}
	f = H
	j = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(f) {
		goto l
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((aG-48)&255) {
		goto l
	}
	aH = f + 1
	ac = j*10 + aG - 48
	if uint32(ac) <= uint32(Z) {
		f = aH
		j = ac
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	t = aH
	u = ac
	v = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	*(*int32)(unsafe.Add(a, uint32(aB))) = t
	ae = v
k:
	if ae != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ba != 0 {
		E = e
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = bb + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(I) {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(aJ != 32)&base.B2i32(aJ != 9) != 0 {
		goto m
	}
	I = I + 1
	goto H
h:
	S = V
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(S) {
		q = e
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(W == 9)|base.B2i32(W == 32) != 0 {
		goto J
	}
	if W == 125 {
		goto i
	}
	q = e
	goto a
K:
	if F != 0 {
		q = e
		goto a
	}
	V = r
	goto h
L:
	if F != 0 {
		q = e
		goto a
	}
	goto i
M:
	if 9 < uint32((U-48)&255) {
		goto K
	}
	R = r + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(R) {
		goto O
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aA = R + 1
	if uint32((a6-48)&255) < 10 {
		R = aA
		goto N
	}
	V = aA - 1
	goto h
C:
	if Q == 125 {
		goto L
	}
	if Q != 44 {
		q = e
		goto a
	}
	r = G + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(r) {
		q = e
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(U != 32)&base.B2i32(U != 9) != 0 {
		goto M
	}
	r = r + 1
	goto P
O:
	V = l1
	goto h
J:
	S = S + 1
	goto I
b:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bp
	q = E
	goto a
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bm
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(N) {
		goto n
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(a2 != 32)&base.B2i32(a2 != 9) != 0 {
		goto n
	}
	N = N + 1
	goto Q
o:
	if aS != 125 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	aS = af
	goto o
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aS = bf
	goto o
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch a7 - 43 {
	case 0:
		goto U
	default:
		Z = aC
		H = s
		aa = i
		ab = i
		goto j
	case 2:
	}
	aD = 1
	aE = s + aD
	aF = aD
	goto E
U:
	Y = 1
	Z = 65536
	H = s + Y
	aa = Y
	ab = Y
	goto j
l:
	ad = 1
	if base.B2i32(aa == 0)|1 != 0 {
		t = f
		u = j
		v = ad
		goto c
	}
	if j == 0 {
		goto V
	}
	if ab != 0 {
		goto W
	}
	if X < j {
		goto X
	}
	t = f
	u = X - j + 1
	v = ad
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	aI = 0
	t = f
	u = aI
	v = aI
	goto c
W:
	t = f
	u = X + j
	v = ad
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	t = f
	u = j
	v = 0
	goto c
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = a9
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(k) {
		goto T
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(af != 32)&base.B2i32(af != 9) != 0 {
		goto S
	}
	k = k + 1
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	aK = c + 12
	ag = -1
	aL = 65535
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	if 1|base.B2i32(uint32(l1) <= uint32(w)) == l {
		goto aa
	}
	aN = w
	aO = 0
ab:
	ai = aL
	J = aN
	aj = aO
	ak = l
p:
	if uint32(l1) <= uint32(J) {
		an = l
		goto q
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 9 < uint32((bd-48)&255) {
		an = l
		goto q
	}
	g = J
	n = l
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(g) {
		goto r
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32((aP-48)&255) {
		goto r
	}
	aQ = g + 1
	al = n*10 + aP - 48
	if uint32(al) <= uint32(ai) {
		g = aQ
		n = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	x = aQ
	y = al
	z = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	an = z
q:
	if an != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if be == 0 {
		goto f
	}
	E = e
	goto b
m:
	goto Z
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch bc - 43 {
	case 0:
		goto ad
	default:
		ai = aL
		J = w
		aj = l
		ak = l
		goto p
	case 2:
	}
	aM = 1
	aN = w + aM
	aO = aM
	goto ab
ad:
	ah = 1
	ai = 65536
	J = w + ah
	aj = ah
	ak = ah
	goto p
r:
	am = 1
	if base.B2i32(aj == 0)|1 != 0 {
		x = g
		y = n
		z = am
		goto d
	}
	if n == 0 {
		goto ae
	}
	if ak != 0 {
		goto af
	}
	if ag < n {
		goto ag
	}
	x = g
	y = ag - n + 1
	z = am
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	aR = 0
	x = g
	y = aR
	z = aR
	goto d
af:
	x = g
	y = ag + n
	z = am
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	x = g
	y = n
	z = 0
	goto d
R:
	K = k + 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if uint32(l1) <= uint32(K) {
		goto s
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(aT != 32)&base.B2i32(aT != 9) != 0 {
		goto s
	}
	K = K + 1
	goto ah
ai:
	aU = c + 12
	ao = -1
	aV = 65535
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	if 1|base.B2i32(uint32(l1) <= uint32(A)) == o {
		goto aj
	}
	aX = A
	aY = 0
ak:
	aq = aV
	L = aX
	ar = aY
	as = o
t:
	if uint32(l1) <= uint32(L) {
		av = o
		goto u
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 9 < uint32((bh-48)&255) {
		av = o
		goto u
	}
	h = L
	p = o
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(h) {
		goto v
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 9 < uint32((aZ-48)&255) {
		goto v
	}
	a0 = h + 1
	at = p*10 + aZ - 48
	if uint32(at) <= uint32(aq) {
		h = a0
		p = at
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	B = a0
	C = at
	D = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	av = D
u:
	if av == 0 {
		goto am
	}
an:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= bj {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 104
	E = 0
	goto b
s:
	goto ai
aj:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bg - 43 {
	case 0:
		goto ao
	default:
		aq = aV
		L = A
		ar = o
		as = o
		goto t
	case 2:
	}
	aW = 1
	aX = A + aW
	aY = aW
	goto ak
ao:
	ap = 1
	aq = 65536
	L = A + ap
	ar = ap
	as = ap
	goto t
v:
	au = 1
	if base.B2i32(ar == 0)|1 != 0 {
		B = h
		C = p
		D = au
		goto e
	}
	if p == 0 {
		goto ap
	}
	if as != 0 {
		goto aq
	}
	if ao < p {
		goto ar
	}
	B = h
	C = ao - p + 1
	D = au
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	a1 = 0
	B = h
	C = a1
	D = a1
	goto e
aq:
	B = h
	C = ao + p
	D = au
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	B = h
	C = p
	D = 0
	goto e
am:
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bi != 0 {
		E = 0
		goto b
	}
	goto an
as:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N + aw
	if l2 != 0 {
		goto at
	}
au:
	if l3 == 0 {
		E = aw
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bo
	E = aw
	goto b
n:
	goto as
at:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bn
	goto au
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, Z, k, l, aM, aa, ab, aN, ac, aO, H, ad, ae, r, af, ag int32
	var ah, e, ai, n, c, o, aj, ak, aP, aQ, al, I, aR, am, f, g int32
	var J, d, s, an, aS, ao, aT, ap, aU, aq, aV, aW, aX, ar, as, at int32
	var t, u, v, K, au, aY, av, L, aZ, a0, aw, ax, a1, ay, az, aA int32
	var aB, aC, aD, h, p, N, aE, aF, aG, O, a2, a3, q, w, aH, a4 int32
	var P, a5, aI, i, j, a6, Q, R, aJ, S, x, T, a7, y, z, A int32
	var a8, a9, ba, aK, B, U, aL, V, C, W, bb, D, E, F, bc, bd int32
	var be, X, Y int32
	G = 0
	Z = 255
	if uint32(Z) <= uint32(l6) {
		goto h
	}
	k = l6
i:
	if l2&8 == 0 {
		aC = G
		goto b
	}
	if l2&655360 == 0 {
		goto j
	}
	H = l2 & -9
	ad = l5
	ae = l6
	r = l5
	af = G
	ag = k
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = ad
	e = ae
	ai = af
	n = ag
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = ah
	o = ai
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(e) {
		goto m
	}
	aA = 255
	if uint32(aA) <= uint32(e) {
		goto n
	}
	aB = e
o:
	aD = H
	h = e
	p = r
	N = o
	aE = n
	aF = aB
p:
	aG = aD & 524288
	if aG != 0 {
		goto q
	}
	O = aF
r:
	a2 = *(*int32)(unsafe.Add(b, uint32(l4)+148))
	if uint32(a2) < uint32(p) {
		goto s
	}
t:
	q = p
	w = N
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) <= uint32(aE) {
		goto v
	}
	aI = 256
	if uint32(p) <= uint32(aI) {
		goto w
	}
	i = p
x:
	if uint32(O) < uint32(i) {
		Y = w
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aG == 0 {
		X = j
		goto d
	}
	if uint32(i) < uint32(h) {
		goto y
	}
	if i != h {
		X = j
		goto d
	}
	aK = 1
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aK)
	B = j + aK
z:
	U = 0
	aL = *(*int32)(unsafe.Add(b, _consts[147]))
	if U < aL {
		goto A
	}
	V = U
B:
	C = U
	W = 10219280
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C != V {
		goto D
	}
	D = V
E:
	E = h
	F = D
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < F {
		goto G
	}
	bd = *(*int32)(unsafe.Add(b, uint32(D<<2)+uint32(_consts[148])))
	be = bd | E
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(be)
	X = D + 1 + B
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = X
	Y = w
c:
	m.StepsLeft = a
	return Y
h:
	k = Z
	goto i
b:
	aD = l2
	h = l6
	p = l5
	N = aC
	aE = k
	aF = k
	goto p
j:
	l = G
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(l5+l) {
		aC = l
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(aM+l5+l))))
	ab = l0 + int32(uint32(aa)>>3)
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	ac = 1
	aO = int32(int64(aN) | int64(ac<<(uint(aa&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(ab))) = uint8(aO)
	l = l + ac
	goto H
I:
	ad = g + 1
	ae = e
	r = f
	af = o
	ag = n
	goto k
m:
	aj = base.I32_div_s(c, int32(128))
	ak = 1
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(aj<<(uint(ak)%32))+uint32(_consts[149]))))
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(aP<<8+10263568+(c-aj<<7)<<(uint(ak)%32)))))
	al = aQ * 12
	I = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[150]))))
	if I != 0 {
		goto J
	}
K:
	am = *(*int32)(unsafe.Add(b, uint32(al)+uint32(_consts[151])))
	if am == 0 {
		goto L
	}
	f = c + am
	g = c
	J = c<<1 + 10263570
	d = f
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 1
	if uint32(e) < uint32(s) {
		goto e
	}
	an = base.I32_div_s(s, int32(128))
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[149]))))
	ao = 8
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(J+(aS<<(uint(ao)%32)-an<<(uint(ao)%32))))))
	ap = aT * 12
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[150]))))
	if aU != 0 {
		goto e
	}
	aq = d + 1
	aV = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[151])))
	if aq == aV+s {
		g = s
		J = J + 2
		d = aq
		goto M
	}
e:
	aW = *(*int32)(unsafe.Add(b, uint32(l4)+148))
	if uint32(aW) <= uint32(f) {
		goto N
	}
O:
	if base.B2i32(uint32(f) < uint32(r))&base.B2i32(uint32(r-1) <= uint32(d)) != 0 {
		goto I
	}
	if base.B2i32(uint32(e+1) < uint32(f))|base.B2i32(uint32(d) <= uint32(e)) != 0 {
		goto P
	}
	ar = 255
	if uint32(ar) <= uint32(d) {
		goto Q
	}
	as = d
R:
	if uint32(n) < uint32(d) {
		goto S
	}
	at = n
T:
	ah = g + 1
	e = d
	ai = o
	n = at
	goto l
f:
	c = ay
	o = az + o
	goto a
P:
	m.StepsLeft = a - 1
	a1 = Fn4963(m, l0, l1, H, l3, l4, f, d)
	b = m.M
	a = m.StepsLeft
	ay = g + 1
	az = a1
	goto f
g:
	t = I<<2 + 10226144
	u = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(t)))
	if v != -1 {
		goto V
	}
	ay = c + 1
	az = u
	goto f
J:
	if l3&128 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(b, uint32(I<<2)+uint32(_consts[152])))
	if 127 < uint32(aR) {
		goto g
	}
	goto K
L:
	c = c + 1
	goto a
N:
	aX = *(*int32)(unsafe.Add(b, uint32(l4)+152))
	if uint32(d) <= uint32(aX) {
		c = g + 1
		goto a
	}
	goto O
Q:
	as = ar
	goto R
S:
	at = as
	goto T
V:
	if c != v {
		goto W
	}
	aw = u
	ax = 1
X:
	t = t + ax<<2
	u = aw
	goto U
W:
	K = t + 4
	au = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = *(*int32)(unsafe.Add(b, uint32(K)))
	av = K + 4
	L = au + 1
	if aY == v+L {
		K = av
		au = L
		goto Y
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(av-8)))
	m.StepsLeft = a - 1
	a0 = Fn4963(m, l0, l1, H, l3, l4, v, aZ)
	b = m.M
	a = m.StepsLeft
	aw = a0 + u
	ax = L
	goto X
n:
	aB = aA
	goto o
q:
	O = h
	goto r
s:
	a3 = *(*int32)(unsafe.Add(b, uint32(l4)+152))
	if uint32(O) < uint32(a3) {
		Y = N
		goto c
	}
	goto t
v:
	aH = l0 + int32(uint32(q)>>3)
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	P = 1
	a5 = int32(int64(a4) | int64(P<<(uint(q&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(aH))) = uint8(a5)
	q = q + P
	w = w + P
	goto u
w:
	i = aI
	goto x
y:
	a6 = 2
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a6)
	Q = j + 1
	R = 0
	aJ = *(*int32)(unsafe.Add(b, _consts[147]))
	if R < aJ {
		goto Z
	}
	S = R
aa:
	x = R
	T = 10219280
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != S {
		goto ac
	}
	y = S
ad:
	z = i
	A = y
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < A {
		goto af
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(y<<2)+uint32(_consts[148])))
	ba = a9 | z
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(ba)
	B = y + 1 + Q
	goto z
Z:
	S = aJ
	goto aa
ag:
	x = x + 1
	T = T + 4
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(b, uint32(T)))
	if a7 < i {
		goto ag
	}
	y = x
	goto ad
af:
	a8 = z&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(Q+A))) = uint8(a8)
	z = int32(uint32(z) >> 6)
	A = A - 1
	goto ae
A:
	V = aL
	goto B
ah:
	C = C + 1
	W = W + 4
	goto C
D:
	bb = *(*int32)(unsafe.Add(b, uint32(W)))
	if bb < h {
		goto ah
	}
	D = C
	goto E
G:
	bc = E&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(B+F))) = uint8(bc)
	E = int32(uint32(E) >> 6)
	F = F - 1
	goto F
}
func Fn5004(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, g, y, W, s, X, Y, z, A, Z, B, C, D, aa, t int32
	var ab, ac, E, ad, ae, k, l, n, o, af, e, ag, ah, ai, aj, i int32
	var ak, F, G, al, am, an, ao, H, ap, p, I, aq, u, ar, as, c int32
	var q, J, v, at, au, av, K, w, h, L, N, O, aw, ax, d, x int32
	var ay, az, aA, f, aB, P, aC, aD, Q, aE, aF, aG, aH, R, aI, aJ int32
	var aK, aL, aM, S, r, aN, aO, T, aP, aQ, aR, aS, aT, U, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	_, _, _, _ = aF, aJ, aL, aQ
	j = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y&-2 != 2 {
		goto k
	}
	s = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto l
	}
	z = 1
	m.StepsLeft = b - 1
	A = Fn678(m, s, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A != 0 {
		B = A
		goto h
	}
	k = z
	l = s
	n = 9
	o = 4
e:
	m.StepsLeft = b - 1
	Fn661(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	e = Fn4974(m, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	F = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if G|base.B2i32(uint32(aj-32) < 4294967263) == F {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	H = Fn4966(m, an, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if H != 0 {
		p = H
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 1
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a0 - 1
	goto i
k:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		k = j
		l = j
		n = 1
		o = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	C = l0 - -64
	D = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 7 {
		goto p
	}
	if y == 2 {
		goto f
	}
	t = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 4 {
		goto q
	}
	E = 3
	m.StepsLeft = b - 1
	ad = Fn685(m, t, g+12, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	k = E
	l = t
	n = D
	o = 0
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	B = Y
	goto h
p:
	k = 2
	l = C
	n = D
	o = 6
	goto e
q:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
j:
	I = ai & 1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+20))
	as = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c = as
	q = 0
	J = j
	v = ar
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if at&4 != 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = q
	w = av
	h = au
	L = c + 24
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N != 6 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	x = ax
v:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	f = Fn4970(m, ay, x+16, az, 0, (aq^-1)<<11&1073741824, p, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= f {
		goto w
	}
	if f == -1 {
		goto x
	}
	if f != -36 {
		goto y
	}
	r = 5
g:
	*(*int32)(unsafe.Add(a, _consts[153])) = r
	if d == 0 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, _consts[157]))
	if aV != p {
		goto z
	}
A:
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(G)
	aX = *(*int32)(unsafe.Add(a, _consts[153]))
	if aX != 0 {
		goto B
	}
C:
	goto o
n:
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(al)
	am = *(*int32)(unsafe.Add(a, _consts[157]))
	p = am
	goto j
s:
	K = q + 1
	w = q
	h = J
	L = c + 16
	goto t
c:
	c = L
	q = K
	J = h
	v = v - 1
	goto r
u:
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn4570(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = O
	x = O
	goto v
b:
	if d == 0 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&64 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
D:
	m.StepsLeft = b - 1
	aQ = Fn4453(m, i, w, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
w:
	if f == 0 {
		goto E
	}
F:
	if I != 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aD != 0 {
		goto G
	}
H:
	if h == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aF = Fn4437(m, i, h, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
E:
	P = 0
	m.StepsLeft = b - 1
	Fn6150(m, P, 8, 8423177, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE + 1
	goto H
x:
	if I == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aH != 0 {
		goto I
	}
J:
	if h != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aL = Fn4453(m, i, w, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
I:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
	goto J
K:
	m.StepsLeft = b - 1
	aJ = Fn4437(m, i, h, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
L:
	if uint32(f+23) < 21 {
		goto M
	}
	S = 1
N:
	r = S
	goto g
y:
	if f == -47 {
		r = 2
		goto g
	}
	if f != -53 {
		goto L
	}
	r = 3
	goto g
M:
	S = 4
	goto N
z:
	m.StepsLeft = b - 1
	Fn4967(m, p)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4465(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto C
}
func Fn5067(m *base.Module, l0 int32, l1 int32) {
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
	Fn6482(m, c, l1, 64)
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
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
			aG = 2
			aM = *(*int32)(unsafe.Add(a, uint32(c+aL<<(uint(aG)%32))))
			aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))))
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
			aP = *(*int32)(unsafe.Add(a, uint32(c+aO<<(uint(aG)%32))))
			aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))))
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
		a7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[162])))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(c+a8<<(uint(aF)%32))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
		bb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[165])))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))))
		bd = *(*int32)(unsafe.Add(a, uint32(c+bc<<(uint(aF)%32))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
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
		aZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))))
		a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(aE)%32))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))))
		a3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[165])))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
		a5 = *(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(aE)%32))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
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
			aR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[162])))
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(aD)%32))))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[164]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[165])))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))))
			aX = *(*int32)(unsafe.Add(a, uint32(c+aW<<(uint(aD)%32))))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))))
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
func Fn5075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, aC, aD, aE, aF, aG, aH, aI, aJ, l, G, n, H, g, I int32
	var o, J, p, K, q, L, h, N, O, P, Q, R, aP, aK, aQ, aR int32
	var aS, aT, aU, i, S, d, T, r, U, s, V, t, W, u, X, v int32
	var Y, Z, aa, ab, ac, w, ad, e, ae, x, af, y, ag, j, ah, z int32
	var ai, A, aj, ak, al, am, an, B, ao, f, ap, C, aq, k, ar, D int32
	var as, E, at, F, au, av, aw, ax, ay, az, aL, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, aA, aM, a3, a4, a5, a6, a7, a8, a9, ba, aB, aN, bb int32
	var bc, bd, be, bf, bg, bh, bi int32
	aO = m.G0
	c = aO + -64
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6482(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	G = aG
	H = aE
	I = -16
	J = aH
	K = aC
	L = aI
	N = aD
	P = aJ
	R = aF
	l = G
	n = H
	g = I
	o = J
	p = K
	q = L
	h = N
	O = P
	Q = R
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
			aK = 2
			aQ = *(*int32)(unsafe.Add(a, uint32(c+aP<<(uint(aK)%32))))
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))))
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(aK)%32))))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))))
			G = o
			H = base.I32_rotl(aT+(Q+((n^h)&p^h))+1352829926, aU)
			I = g + 1
			J = q
			K = h
			L = base.I32_rotl(aQ+(q^o^l+O), aR)
			N = n
			P = l
			R = p
			l = G
			n = H
			g = I
			o = J
			p = K
			q = L
			h = N
			O = P
			Q = R
			continue
		}
		break
		break
	}
	S = l
	T = 16
	U = h
	V = q
	W = p
	X = o
	Y = n
	aa = O
	ac = Q
	i = S
	d = T
	r = U
	s = V
	t = W
	u = X
	v = Y
	Z = aa
	ab = ac
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		aB = 2
		aN = int32(uint32(d)>>(uint(aB)%32)) & 1073741820
		bb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[162])))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
		bd = *(*int32)(unsafe.Add(a, uint32(c+bc<<(uint(aB)%32))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
		bf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[165])))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))))
		bh = *(*int32)(unsafe.Add(a, uint32(c+bg<<(uint(aB)%32))))
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
		S = u
		T = d + 1
		U = v
		V = base.I32_rotl(bf+(bh+((i^u)&s^i+ab)), bi)
		W = r
		X = s
		Y = base.I32_rotl(bb+(bd+(v|(r^-1)^t+Z)), be)
		aa = t
		ac = i
		i = S
		d = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		Z = aa
		ab = ac
		continue
		break
	}
	ad = i
	ae = 32
	af = v
	ag = r
	ah = t
	ai = u
	aj = s
	al = Z
	an = ab
	w = ad
	e = ae
	x = af
	y = ag
	j = ah
	z = ai
	A = aj
	ak = al
	am = an
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		aA = 2
		aM = int32(uint32(e)>>(uint(aA)%32)) & 1073741820
		a3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[162])))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))))
		a5 = *(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(aA)%32))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))))
		a7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[165])))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(c+a8<<(uint(aA)%32))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
		ad = z
		ae = e + 1
		af = base.I32_rotl(a7+(a9+(x|(z^-1)^w+am)), ba)
		ag = A
		ah = y
		ai = x
		aj = base.I32_rotl(a3+(a5+((y^j)&A^j+ak)), a6)
		al = j
		an = w
		w = ad
		e = ae
		x = af
		y = ag
		j = ah
		z = ai
		A = aj
		ak = al
		am = an
		continue
		break
	}
	ao = w
	ap = 48
	aq = A
	ar = y
	as = j
	at = x
	au = z
	aw = ak
	ay = am
	B = ao
	f = ap
	C = aq
	k = ar
	D = as
	E = at
	F = au
	av = aw
	ax = ay
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			az = 2
			aL = int32(uint32(f)>>(uint(az)%32)) & 1073741820
			aV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[162])))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))))
			aX = *(*int32)(unsafe.Add(a, uint32(c+aW<<(uint(az)%32))))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[164]))))
			aZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[165])))
			a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))))
			a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(az)%32))))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))))
			ao = k
			ap = f + 1
			aq = base.I32_rotl(aV+(aX+(C^F^D+av)), aY)
			ar = E
			as = F
			at = base.I32_rotl(aZ+(a1+((k^E)&B^k+ax)), a2)
			au = C
			aw = D
			ay = B
			B = ao
			f = ap
			C = aq
			k = ar
			D = as
			E = at
			F = au
			av = aw
			ax = ay
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F + aD
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + aE
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + aG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + aJ
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn5226(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn698(m, T, 8531947, g+-48)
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
	c = Fn5200(m, W)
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
	Fn668(m, 1, 8460707, 0)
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
	Fn668(m, 3, 8496432, d)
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
	Fn673(m, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	e = Fn5210(m, c)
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
	f = Fn4873(m, ai)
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
	D = 8593637
l:
	if l != 0 {
		goto m
	}
	E = 0
n:
	m.StepsLeft = b - 1
	Fn5214(m, f, c, e, D, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	j = Fn4873(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn5215(m, j, c, e, f, F+16, ao)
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
	Fn5215(m, j, c, e, f, j, at)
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
	k = Fn4873(m, H&-8+24)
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
	h = Fn4873(m, aw)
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
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5211(m, c, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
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
	Fn5214(m, f, c, e, j, L)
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
	Fn5215(m, h, c, e, f, h, aS)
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
func Fn5501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aq, l, B, C, ar, D, E, F, G, H, I, J, as, f, t int32
	var e, K, at, au, L, av, n, aw, ax, ay, g, az, N, O, P, aA int32
	var u, Q, aB, o, aC, aD, R, h, S, T, i, aE, U, V, v, w int32
	var W, X, aF, aG, Y, p, Z, q, aa, ab, aH, ac, ad, aI, ae, j int32
	var aJ, af, ag, ah, aK, x, ai, aL, r, aM, aN, aO, aP, aj, aQ, aR int32
	var aS, c, aT, ak, al, am, aU, y, an, aV, aW, k, ao, aX, aY, z int32
	var A, aZ, ap, a0, d, a1, a2, a3, a4 int32
	var a5, a6, a7, a8 int64
	_, _ = aN, a3
	s = 0
	aq = m.G0
	l = aq - 16
	m.G0 = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(B) {
		goto j
	}
	if B == 0 {
		f = s
		goto d
	}
	E = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto k
	}
	if F == 1 {
		f = s
		goto d
	}
	G = 9
	H = 19
	I = E
	J = 1
l:
	m.StepsLeft = b - 1
	Fn661(m, G, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if e == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aw&16 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t-12)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	g = Fn779(m, ax, ay, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N&65280 == 0 {
		o = g
		goto h
	}
	if N&255 == 10 {
		goto n
	}
	u = g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
	o = u
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	goto a
j:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		D = 0
		G = C
		H = s
		I = D
		J = D
		goto l
	}
b:
	m.StepsLeft = b
	return
k:
	f = E
	goto d
m:
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	if K != 0 {
		goto p
	}
q:
	L = 0
	m.StepsLeft = b - 1
	Fn4371(m, L, 8410174, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(K)+16))
	au = *(*int32)(unsafe.Add(a, _consts[168]))
	if at == au {
		goto a
	}
	goto q
g:
	if f == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(R)+16))
	S = t - 12
	if n != 0 {
		goto s
	}
	T = S
t:
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	if h != i {
		goto u
	}
	ac = R
	ad = h
v:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad != aI {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae < 16 {
		goto e
	}
	j = ae + ac
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aJ == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if af&65280 == 0 {
		r = j
		goto i
	}
	if af&255 == 10 {
		goto w
	}
	x = j
x:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
	r = x
i:
	a6 = *(*int64)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l1))) = a6
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = O + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if aA == 0 {
		o = P
		goto h
	}
	u = P
	goto o
r:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8426270, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	a3 = Fn498(m, a2, 8455345, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto a
e:
	aN = 11295652
	aO = *(*int32)(unsafe.Add(a, _consts[136]))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, _consts[136])) = aP
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	c = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aj, aQ, 0, e+8, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = aO
	if c != l {
		goto z
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW != 10 {
		d = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao - 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ap&65280 == 0 {
		d = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
	d = c
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l1))) = a8
	goto a
s:
	T = n + 20
	goto t
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aE&1 != 0 {
		goto B
	}
	Y = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(p == i)
	if p == i {
		q = Z
		goto f
	}
	if p != 0 {
		Y = p
		goto C
	}
	q = Z
f:
	aa = q
D:
	if aa == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ac = ab
	ad = aH
	goto v
B:
	U = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if U == 0 {
		goto E
	}
	V = U + 1
	v = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = V - 1
	W = 0
	X = base.B2i32(w != W)
	if w == W {
		q = X
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+288))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	if aG != i {
		V = w
		v = v + 4
		goto F
	}
	q = X
	goto f
E:
	aa = 0
	goto D
w:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = ag + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aK == 0 {
		r = ah
		goto i
	}
	x = ah
	goto x
z:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak&65280 == 0 {
		d = c
		goto c
	}
	if ak&255 == 10 {
		goto G
	}
	y = c
H:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
	d = y
	goto c
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aU == 0 {
		d = am
		goto c
	}
	y = am
	goto H
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	d = c
	goto c
}
func Fn5958(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, u, J, K, L, N, e, O, P, h, Q, R, v, l, S int32
	var T, U, V, W, X, w, i, n, o, j, Y, p, Z, q, x, aa int32
	var ab, ac, y, ad, ae, af, ag, ah, ai, aj, ak, al, am, r, z, A int32
	var an, B, C, ao, f, ap, aq, ar, as, at, au, D, av, E, F, aw int32
	var ax, ay, az, aA, aB, G, aC, g, aD, k, s, aE, aF, aG, d, aH int32
	var aI, aJ, H, t, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	_ = aZ
	I = m.G0
	c = I - 80
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 76
	m.StepsLeft = b - 1
	K = Fn698(m, J, 8432874, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if N == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	m.StepsLeft = b - 1
	O = Fn1847(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if R != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h + 2
	v = c - -64
	m.StepsLeft = b - 1
	l = Fn1853(m, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	U = Fn1854(m, l, c+68, e+T, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if W != 4 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = X - 1
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w < 0 {
		goto b
	}
	i = u + -64
	n = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < n {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aH != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aI != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aJ != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 3
	H = c - -64
	m.StepsLeft = b - 1
	t = Fn1853(m, H)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aM = Fn1854(m, t, c+68, e+aL, H)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aO != 7 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn706(m, u, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1848(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1848(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW - aX
	aY = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	aZ = Fn519(m, aY, 0, 8424141, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
g:
	o = c - -64
	m.StepsLeft = b - 1
	j = Fn1853(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if base.B2i32(base.B2i32(q == 67)|base.B2i32(q == 114) == 0)&base.B2i32(q != 79) != 0 {
		goto b
	}
	x = c + 68
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	ab = Fn1854(m, j, x, e+aa, o)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ad == 44 {
		goto h
	}
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ah != 8 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	aj = Fn5935(m, c+56, i, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto j
	}
	r = c + 56
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if z != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	B = Fn4475(m, i, an)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto e
	}
	C = B
l:
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	f = ao
m:
	m.StepsLeft = b - 1
	Fn5937(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	D = c + 40
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if av != 0 {
		goto p
	}
	E = 0
q:
	m.StepsLeft = b - 1
	F = Fn5933(m, i, au, E)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if F != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4547(m, D)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	if ay == 0 {
		goto b
	}
s:
	az = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1848(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	G = c + 40
	aC = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	g = aC + 32
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4547(m, G)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = n - 1
	goto f
d:
	m.StepsLeft = b - 1
	Fn4547(m, c+40)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = y + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	af = Fn1854(m, c+40, x, e+ae, o)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4547(m, c+40)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	if am != 0 {
		goto s
	}
	goto b
e:
	f = 0
	goto m
k:
	m.StepsLeft = b - 1
	A = Fn4404(m, i, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		C = A
		goto l
	}
	goto e
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aq != 0 {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	m.StepsLeft = b - 1
	Fn1852(m, c - -64, c+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto o
v:
	m.StepsLeft = b - 1
	Fn1852(m, c - -64, f+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
p:
	E = D
	goto q
u:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	k = g + 8
	s = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(s < aD) {
		aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
		g = aF
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == aE {
		goto y
	}
z:
	k = k + 4
	s = s + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 8
	goto z
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, d, Y, Z, ay, az, aA, aB, aC, o, aa, p, aD, D, q, aE int32
	var aF, E, r, aG, aH, s, ab, F, e, G, aI, ac, t, H, aJ, aK int32
	var u, I, aL, aM, v, ad, w, aN, f, aO, c, aP, J, ae, aQ, aR int32
	var af, aS, aT, K, x, aU, ag, aV, ah, aW, aX, y, aY, aZ, a0, a1 int32
	var ai, a2, a3, a4, a5, a6, a7, a8, aj, a9, ak, ba, bb, bc, bd, al int32
	var be, bf, am, bg, bh, bi, bj, bk, an, l, L, N, bl, z, ao, n int32
	var bm, O, P, ap, aq, g, A, bn, bo, ar, h, bp, bq, br, bs, bt int32
	var bu, bv, as, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, at, bH int32
	var bI, bJ, bK, i, j, Q, bL, au, B, R, bM, bN, C, S, bO, bP int32
	var k, T, U, av, bQ, bR, V, W, aw, bS, bT, X, bU, bV int32
	_, _, _, _, _, _, _, _, _ = az, a7, be, bj, bq, bs, bB, bE, bU
	ax = m.G0
	d = ax - 48
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y <= 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aB = Fn4409(m, Y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	o = l0 + 48
	aa = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto w
	}
	E = 8
	r = aa
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == p {
		s = p
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+E))))
	if aH != 0 {
		goto y
	}
	E = E + 24
	r = r + 1
	goto x
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
v:
	if l1 == 1 {
		goto z
	}
	Z = 8393087
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	ay = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	az = Fn519(m, ay, 0, 8434887, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
z:
	Z = 8404445
	goto A
a:
	m.StepsLeft = b
	return
B:
	if l1 == 1 {
		goto C
	}
	ab = 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(e) < uint32(F) {
		goto D
	}
	G = e
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = aI & 4
	if ac != 0 {
		goto F
	}
	u = e
	I = e*24 + 8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == G {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+I))))
	if aM != 0 {
		v = u
		goto k
	}
	u = u + 1
	I = I + 24
	goto G
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	goto B
w:
	D = 8
	q = aa
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == p {
		s = p
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+D))))
	if aF == 0 {
		D = D + 16
		q = q + 1
		goto H
	}
	s = q
	goto d
y:
	s = r
	goto d
C:
	ab = 8
	goto j
I:
	m.StepsLeft = b - 1
	bU = Fn498(m, al, 8434922, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
g:
	if w != 0 {
		goto J
	}
	f = 0
K:
	if f == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	if aO != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if ae&65280 != 0 {
		goto L
	}
M:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+244))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	K = d + 24
	x = 0
	m.StepsLeft = b - 1
	Fn3107(m, aT, c, af, K, x, x, x, x)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if ag == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4547(m, K)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ag != 3 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+244))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ab)))
	y = 0
	m.StepsLeft = b - 1
	Fn3107(m, aX, c, ah, K, y, y, y, y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if aZ != 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn4547(m, d+8)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	a7 = Fn498(m, a6, 8496931, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
D:
	G = F
	goto E
f:
	w = 0
	goto g
k:
	if uint32(F) <= uint32(v) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		goto P
	}
	w = ad + v*24
	goto g
F:
	t = e
	H = e<<4 | 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == G {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+H))))
	if aK != 0 {
		v = t
		goto k
	}
	t = t + 1
	H = H + 16
	goto Q
P:
	w = ad + v<<4
	goto g
J:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aN
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
	goto M
n:
	if am&2 != 0 {
		goto R
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bE = Fn4451(m, bD, d+24)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bI&-1008 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn4547(m, d+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(j) < uint32(i) {
		goto T
	}
	Q = j
U:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = bL & 4
	if au != 0 {
		goto V
	}
	C = j
	S = j*24 + 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == Q {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+S))))
	if bP != 0 {
		k = C
		goto p
	}
	C = C + 1
	S = S + 24
	goto W
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aj&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	am = aj
	goto n
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = a0
	goto n
O:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto m
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		goto Y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb&-1008 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn4547(m, d+8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[170]))
	if l1 != 1 {
		goto I
	}
	m.StepsLeft = b - 1
	be = Fn498(m, al, 8434963, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
Y:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto q
R:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch bg - 4 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4547(m, d+24)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bx&-1008 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn4547(m, d+8)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	bB = Fn498(m, bA, 8536912, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
aa:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if L <= 47 {
		goto ac
	}
ad:
	z = l + 16
	ao = d + 44
	n = 0
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	O = base.B2i32(bm == 45)
	P = int32(*(*int8)(unsafe.Add(a, uint32(z+O))))
	if base.B2i32(P == 48)&base.B2i32(2 <= uint32(N)) != 0 {
		h = n
		goto c
	}
	ap = N - O
	aq = 10
	if base.B2i32(aq < ap)|base.B2i32(ap == aq)&base.B2i32(51 <= P) != 0 {
		h = n
		goto c
	}
	g = P - 48
	A = O + 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	if N == A {
		goto af
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	ar = (bo - 48) & 255
	if 9 < uint32(ar) {
		h = n
		goto c
	}
	g = g*10 + ar
	A = A + 1
	goto ae
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bj = Fn4453(m, bh, bi, d+24)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto h
e:
	m.StepsLeft = b - 1
	bs = Fn4437(m, an, l, d+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto h
ac:
	if L != 45 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((bl-58)&255) < 246 {
		goto e
	}
	goto ad
ag:
	if h == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	bq = Fn4453(m, an, bp, d+24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
c:
	goto ag
af:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bn == 45 {
		goto ah
	}
	if g < 0 {
		h = n
		goto c
	}
ai:
	h = 1
	goto c
ah:
	if g-1 < 0 {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0 - g
	goto ai
ab:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto r
S:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto o
s:
	goto j
T:
	Q = i
	goto U
i:
	goto s
p:
	if uint32(i) <= uint32(k) {
		goto i
	}
	if au != 0 {
		goto aj
	}
	V = k
	W = k*24 + 32
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == i-1 {
		goto t
	}
	aw = V + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+W))))
	if bT == 0 {
		V = aw
		W = W + 24
		goto ak
	}
	X = aw
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	goto s
V:
	B = j
	R = j<<4 | 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == Q {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+R))))
	if bN != 0 {
		k = B
		goto p
	}
	B = B + 1
	R = R + 16
	goto al
t:
	X = i
	goto u
aj:
	T = k
	U = k<<4 + 24
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == i-1 {
		goto t
	}
	av = T + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+U))))
	if bR == 0 {
		T = av
		U = U + 16
		goto am
	}
	X = av
	goto u
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	aw = Fn6374(m, f, l0, l2)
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
	Fn6371(m, D, l1, l2, C, l6)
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
	az = Fn6374(m, V, f, l2)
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
	aB = Fn6374(m, V-ay, f, l2)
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
	aE = Fn6374(m, h, l0, l2)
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
	aH = Fn6374(m, ad, h, l2)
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
	aJ = Fn6374(m, ad-aG, h, l2)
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
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn6371(m, i, l2, l3, d, a+16)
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
	Fn6372(m, F, l2, l3, a+8, r, 0, a+16)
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
	Fn6372(m, s-aC, l2, l3, am, k-u, u, H)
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
	Fn6372(m, s, l2, l3, am, I, J, H)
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
	Fn6371(m, i, l2, l3, d, a+16)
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
	Fn6372(m, i, l2, l3, a+8, d, 0, Z)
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
