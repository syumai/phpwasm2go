//go:build !arm64 && !amd64

package p83

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p77"
	"unsafe"
)

func Fn327(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ae, i, af, c, ag, C, j, d, ah, f, ai, D, r, aj, E int32
	var F, ak, al, am, an, e, g, s, k, l, G, H, I, ao, ap, J int32
	var K, t, u, L, N, O, P, aq, ar, v, as, Q, R, S, n, T int32
	var U, at, au, w, av, o, x, V, W, X, aw, ax, h, Y, Z, y int32
	var p, z, ay, az, aA, A, B, aa, aB, aC, aD, ab, aE, aF, ac, ad int32
	var aG int32
	_, _, _ = ag, aj, ak
	q = l2
	ae = l3
	i = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = base.B2i32(l1 < i)
	if l1 < i {
		goto d
	}
	C = 2
e:
	if l1 < i {
		goto f
	}
	j = l1
g:
	m.StepsLeft = b - 1
	d = Fn323(m, l0, C, j, c+12, c+11, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 9999 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if am == 1 {
		goto i
	}
	e = l4
j:
	if 0 <= f {
		goto k
	}
	if 4294967292 < uint32(f) {
		goto l
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I - f
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J == 0 {
		goto n
	}
	K = 2
	t = e + K
	u = d + K
	L = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(L)
	N = 1
	O = t + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 0 {
		t = O
		u = u + N
		L = P
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = O
	Y = aq
p:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ae)
	if Y&1 != 0 {
		goto q
	}
	Z = 43
r:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(Z)
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 10 <= y {
		goto s
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aE)
	aF = y + 48
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aF)
a:
	ac = d - 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(1) << (uint(ad) % 32)
	m.StepsLeft = b - 1
	Fn312(m, ac)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if aG == d {
		goto t
	}
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return l4
d:
	C = i
	goto e
f:
	j = 17
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ai != 0 {
		goto v
	}
	D = 9059171
w:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = base.B2i32(r == 73)
	if r == 73 {
		goto x
	}
	E = 9059171
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if r == 73 {
		goto z
	}
	F = 8854248
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	m.StepsLeft = b - 1
	ak = Fn23681(m, l4, j+1, 8512211, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
v:
	D = 8966645
	goto w
x:
	E = D
	goto y
z:
	F = 8870414
	goto A
i:
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(an)
	e = l4 + 1
	goto j
n:
	ax = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	h = e + 3
	Y = int32(uint32(f) >> 31)
	goto p
B:
	if l == 0 {
		X = g
		goto c
	}
	if k == d {
		goto C
	}
	w = g
D:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(q)
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w + 1
	x = d + av
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		X = o
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	W = 1
	o = o + W
	x = x + W
	goto E
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	ar = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	v = e + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(as)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + R
	S = v + R
	if Q < -1 {
		v = S
		goto F
	}
	n = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + n
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if U != 0 {
		goto H
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	goto a
I:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f - 1
	goto m
k:
	if uint32(j) < uint32(f) {
		goto I
	}
	g = e
	s = f
	k = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == 0 {
		goto B
	}
	if l != 0 {
		goto K
	}
	G = 48
L:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	H = 1
	g = g + H
	s = s - H
	k = k + base.B2i32(l != 0)
	goto J
K:
	G = l
	goto L
H:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	n = n + 1
	goto G
c:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aw)
	goto a
C:
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	w = g + 1
	goto D
q:
	Z = 45
	goto r
s:
	p = h + 2
	z = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 10 <= uint32(z) {
		goto N
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = p
	B = aA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto a
	}
	aa = 10
	aB = base.I32_rem_s(B, aa)
	aC = aB + 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = base.I32_div_s(aD, aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	A = A - 1
	B = ab
	goto O
N:
	ay = base.I32_div_u_s(z, int32(10))
	p = p + 1
	z = ay
	goto M
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	goto u
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Q, d, q, e, R, S, T, r, s, t, c, U, V, k, W int32
	var g, X, Y, l, u, Z, v, aa, w, ab, ac, ad, ae, af, x, ag int32
	var n, y, ah, ai, z, aj, ak, al, A, am, an, ao, ap, aq, ar, as int32
	var B, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, f, aE, h int32
	var D, E, aF, o, aG, aH, F, aI, G, aJ, p int32
	var H, I, J, K, L, N, O, P, aK, aL, aM, aN, aO, aP, aQ, i int64
	var aR, aS int64
	_, _ = ac, aH
	j = 0
	Q = m.G0
	d = Q - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = q - 8
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == j {
		goto h
	}
	r = d + 44
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if s != 0 {
		goto i
	}
	t = 9490196
j:
	m.StepsLeft = b - 1
	c = Fn1054(m, l1, l2, r, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1146(m, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W == 0 {
		goto e
	}
	if l3 != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(n)+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if y != 0 {
		goto l
	}
	z = 32
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_extend8_s(z)
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8522622, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn996(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	p = 0
f:
	m.G0 = d + 48
	m.StepsLeft = b
	return p
h:
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn1154(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		p = j
		goto f
	}
b:
	m.StepsLeft = b
	return 0
i:
	t = s
	goto j
e:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 72
	base.MemoryCopy(m, al+A, c+A, int32(104))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(am)+196)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ao)+204)) = 0
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	if H != -9999999 {
		goto n
	}
o:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if I != -9999999 {
		goto p
	}
q:
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if J != -9999999 {
		goto r
	}
s:
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K == -9999999 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = K
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if L != -9999999 {
		goto t
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = O
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = O
d:
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if P != -9999999 {
		goto u
	}
v:
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	if aK != 1970 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aL != 1 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aM != 1 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aN != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if aO != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if aP != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aQ != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn978(m, az, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn996(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn993(m, aC, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = m.G0
	h = aE - 16
	m.G0 = h
	i = *(*int64)(unsafe.Add(a, uint32(f)+176))
	D = *(*int32)(unsafe.Add(a, uint32(f)+68))
	E = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch aF - 1 {
	case 0, 1:
		goto w
	case 2:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn975(m, f, i)
	a = m.M
	b = m.StepsLeft
g:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = E
	m.G0 = h + 16
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = G
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryFill(m, aJ+72, G, int32(104))
	p = 1
	goto f
k:
	m.StepsLeft = b - 1
	g = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l)+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = 32
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	if u != 0 {
		goto y
	}
	w = v
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = base.I32_extend8_s(w)
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ac = Fn545(m, ab, 0, 8522616, d+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	x = af - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto c
y:
	w = u
	goto z
l:
	z = y
	goto m
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = H
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = I
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = J
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = L
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if N == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = N
	goto d
u:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(au)+48)) = P
	goto v
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m.StepsLeft = b - 1
	aH = Fn972(m, i, aG, h+12, o, o)
	a = m.M
	b = m.StepsLeft
	aR = *(*int64)(unsafe.Add(a, uint32(f)+176))
	aS = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	m.StepsLeft = b - 1
	Fn975(m, f, aR+aS)
	a = m.M
	b = m.StepsLeft
	goto g
w:
	m.StepsLeft = b - 1
	Fn975(m, f, base.I64_extend_i32_s(D*3600)+(i+base.I64_extend_i32_s(E)))
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bh, e, K, bi, bj, bk, L, bl, d, bm, aj, ak, bn, q, bo int32
	var al, bp, c, bq, br, am, N, an, bs, bt, ao, O, r, P, ap, aq int32
	var ar, as, s, at, au, av, t, aw, ax, ay, az, u, aA, f, g, o int32
	var h, bu, v, w, Q, R, aB, S, aC, aD, T, x, y, z, j, k int32
	var l, A, B, aE, aF, U, aG, aH, aI, C, D, bv, bw, aJ, bx, V int32
	var by, bz, aK, aL, aM, W, bA, bB, aN, E, bC, bD, X, bE, aO, aP int32
	var bF, aQ, Y, bG, bH, bI, Z, aR, bJ, bK, bL, aS, bM, i, aa, F int32
	var bN, aT, bO, bP, aU, bQ, n, aV, aW, ab, G, ac, ad, aX, aY, ae int32
	var aZ, a0, a1, a2, a3, a4, bR, a5, bS, bT, a6, a7, af, H, ag, ah int32
	var a8, a9, ai, ba, bb, bc, bd, be, bf, bU, bg, p, bV, bW, bX, bY int32
	var I int32
	_ = bw
	J = 0
	bh = m.G0
	e = bh - 32
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if K == J {
		I = J
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bi == 0 {
		I = J
		goto f
	}
	m.StepsLeft = b - 1
	bj = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(bj) {
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn5039(m, K)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm == 0 {
		goto i
	}
	aj = 58
	m.StepsLeft = b - 1
	ak = Fn23705(m, d, aj)
	a = m.M
	b = m.StepsLeft
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bn == aj {
		goto s
	}
	q = 0
t:
	if q != 0 {
		goto u
	}
	al = 0
v:
	bp = m.G0
	c = bp - 16432
	m.G0 = c
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 46 {
		goto j
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if br != 0 {
		goto j
	}
	am = c + 4112
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if am == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn23713(m, N)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(bs+1) {
		goto x
	}
	m.StepsLeft = b - 1
	bt = Fn23707(m, am, N)
	a = m.M
	b = m.StepsLeft
	ao = bt
y:
	O = ao
k:
	if O != 0 {
		goto z
	}
j:
	r = c + 4112
	P = 4095
	if (r^d)&3 != 0 {
		goto A
	}
	ap = 0
	if base.B2i32(d&3 == ap)|0 == ap {
		goto B
	}
	f = d
	g = P
	o = 1
	h = r
c:
	if o == 0 {
		C = f
		D = h
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bu == 0)|base.B2i32(uint32(g) < 4) != 0 {
		x = f
		y = h
		z = g
		goto l
	}
	v = f
	w = h
	Q = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = -2139062144
	if (16843008-R|R)&aB != aB {
		j = v
		k = w
		l = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	S = 4
	aC = w + S
	aD = v + S
	T = Q - S
	if 3 < uint32(T) {
		v = aD
		w = aC
		Q = T
		goto C
	}
	x = aD
	y = aC
	z = T
l:
	if z == 0 {
		C = x
		D = y
		goto g
	}
	j = x
	k = y
	l = z
b:
	A = j
	B = k
	aE = l
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aF)
	if aF == 0 {
		C = A
		D = B
		goto g
	}
	U = 1
	aG = B + U
	aH = A + U
	aI = aE - U
	if aI != 0 {
		A = aH
		B = aG
		aE = aI
		goto D
	}
	C = aH
	D = aG
g:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bv)
	m.StepsLeft = b - 1
	bw = Fn23713(m, C)
	a = m.M
	b = m.StepsLeft
z:
	aJ = -1
	m.StepsLeft = b - 1
	bx = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	if 4095 < uint32(bx) {
		p = aJ
		goto d
	}
	V = c + 12320
	m.StepsLeft = b - 1
	by = Fn1442(m, l0, V)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		p = aJ
		goto d
	}
	m.StepsLeft = b - 1
	aK = Fn23713(m, V)
	a = m.M
	b = m.StepsLeft
	aL = aK + 1
	if aL != 0 {
		goto E
	}
F:
	aM = aK
	W = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bA = Fn1440(m, c, c+12320)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto H
	}
	aQ = aM
I:
	Y = c + 8208
	m.StepsLeft = b - 1
	bG = Fn1442(m, c+4112, Y)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bI = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn23713(m, Y)
	a = m.M
	b = m.StepsLeft
	aR = Y + Z
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+bI-1))))
	if bJ == 47 {
		goto J
	}
K:
	bL = 47
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bL)
	aS = Z + 1
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+(c+8208)))) = uint8(bM)
	i = aS
L:
	aa = c + 12320
	m.StepsLeft = b - 1
	F = Fn23713(m, aa)
	a = m.M
	b = m.StepsLeft
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+aQ-1))))
	if bN != 47 {
		n = F
		goto m
	}
	aT = F + aa
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aT-1))))
	if bO == 47 {
		n = F
		goto m
	}
	bP = 47
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bP)
	aU = F + 1
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+aU))) = uint8(bQ)
	n = aU
m:
	aV = c + 12320
	if i == 0 {
		goto M
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	if aW == 0 {
		goto N
	}
	ab = c + 8209
	G = aV
	ac = i - 1
	ad = aW
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(ac == aX)|(base.B2i32(ad != aY)|base.B2i32(aY == aX)) != 0 {
		a1 = G
		a2 = ad
		goto P
	}
	ae = 1
	aZ = G + ae
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a0 != 0 {
		ab = ab + ae
		G = aZ
		ac = ac - ae
		ad = a0
		goto O
	}
	a1 = aZ
	a2 = 0
P:
	a3 = a1
	a4 = a2
Q:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = a4 - bR
R:
	if a5 == 0 {
		goto S
	}
	if i != n+1 {
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+i)+uint32(_consts[6]))))
	if bT != 47 {
		goto e
	}
	a6 = c + 12320
	if n == 0 {
		goto T
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	if a7 == 0 {
		goto U
	}
	af = c + 8209
	H = a6
	ag = n - 1
	ah = a7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(ag == a8)|(base.B2i32(ah != a9)|base.B2i32(a9 == a8)) != 0 {
		bc = H
		bd = ah
		goto W
	}
	ai = 1
	ba = H + ai
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bb != 0 {
		af = af + ai
		H = ba
		ag = ag - ai
		ah = bb
		goto V
	}
	bc = ba
	bd = 0
W:
	be = bc
	bf = bd
X:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bg = bf - bU
Y:
	if bg == 0 {
		goto h
	}
e:
	p = -1
d:
	m.G0 = c + 16432
	if p != 0 {
		d = al
		goto r
	}
	m.StepsLeft = b - 1
	Fn4982(m, L)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	I = 0
f:
	m.G0 = e + 32
	m.StepsLeft = b
	return I
n:
	I = -1
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = 4096
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8522518, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		*(*int32)(unsafe.Add(a, _consts[7])) = 28
		goto n
	}
a:
	m.StepsLeft = b
	return 0
i:
	if l1 != 0 {
		goto Z
	}
o:
	m.StepsLeft = b - 1
	Fn4982(m, L)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 63
	goto n
s:
	q = ak
	goto t
u:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bo)
	al = q + 1
	goto v
w:
	m.StepsLeft = b - 1
	an = Fn23709(m, N)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		ao = an
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 48
	O = 0
	goto k
x:
	*(*int32)(unsafe.Add(a, _consts[7])) = 68
	O = 0
	goto k
A:
	x = d
	y = r
	z = P
	goto l
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(aq)
	if aq == 0 {
		goto aa
	}
	ar = 4094
	as = c + 4113
	s = d + 1
	if base.B2i32(s&3 == 0)|0 != 0 {
		f = s
		g = ar
		o = 1
		h = as
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(at)
	if at == 0 {
		j = s
		k = as
		l = ar
		goto b
	}
	au = 4093
	av = c + 4114
	t = d + 2
	if base.B2i32(t&3 == 0)|0 != 0 {
		f = t
		g = au
		o = 1
		h = av
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(aw)
	if aw == 0 {
		j = t
		k = av
		l = au
		goto b
	}
	ax = 4092
	ay = 3
	az = c + 4115
	u = d + ay
	if base.B2i32(u&ay == 0)|0 != 0 {
		f = u
		g = ax
		o = 1
		h = az
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(aA)
	if aA == 0 {
		j = u
		k = az
		l = ax
		goto b
	}
	f = d + 4
	g = 4091
	o = 1
	h = c + 4116
	goto c
aa:
	j = d
	k = r
	l = P
	goto b
E:
	base.MemoryCopy(m, c, V, aL)
	goto F
h:
	p = 0
	goto d
H:
	if W != 0 {
		goto p
	}
	aN = c + 8208
	m.StepsLeft = b - 1
	E = Fn23547(m, c, aN, 4095)
	a = m.M
	b = m.StepsLeft
	if E == -1 {
		goto p
	}
	if E != 0 {
		goto ab
	}
ac:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(bC)
p:
	m.StepsLeft = b - 1
	bD = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn23701(m, c, 47, bD+1)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto e
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bE)
	aO = 1
	aP = X - c + aO
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bF != 0 {
		aM = aP
		W = W - aO
		goto G
	}
	aQ = aP
	goto I
ab:
	base.MemoryCopy(m, c, aN, E)
	goto ac
J:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aR-1))))
	if bK == 47 {
		i = Z
		goto L
	}
	goto K
M:
	a5 = 0
	goto R
N:
	a3 = aV
	a4 = 0
	goto Q
S:
	if uint32(n) <= uint32(i) {
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+i)+uint32(_consts[12]))))
	if bS != 47 {
		p = -1
		goto d
	}
	goto h
T:
	bg = 0
	goto Y
U:
	be = a6
	bf = 0
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bW
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8971381, e+16)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, u, X, p, Y, Z, v, w, aa, c, q, x, y, z, ab int32
	var A, B, C, D, E, F, G, ac, H, I, d, J, ad, K, ae, af int32
	var ag, ah, r, L, N, ai, h, aj, O, P, s, ak, Q, i, j, k int32
	var al, am, f, R, S, an, ao, l, e, ap, aq, T, g, U, ar, V int32
	var as, n, at, au, av, W int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto i
	}
	p = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto j
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn708(m, p, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto e
	}
	A = p
	B = v
	C = 4
k:
	D = 9
	E = C
	F = A
	G = B
l:
	m.StepsLeft = b - 1
	Fn691(m, D, G, 0, E, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	if L == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	O = L + aj
	P = O + 16
	if uint32(P) <= uint32(h) {
		goto n
	}
	s = r + 16
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Q = s + ak
	i = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(i) {
		goto p
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[16]))) = uint8(W)
	i = i + W
	goto o
c:
	r = c
	goto f
g:
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto b
	}
	if J&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	*(*int32)(unsafe.Add(a, _consts[14])) = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[15])) = ah
	r = I
	goto f
t:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto c
	}
	I = H
	goto g
i:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, 2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		D = u
		E = o
		F = o
		G = o
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	if t == 1 {
		goto c
	}
	q = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 6 {
		goto t
	}
	if x == 1 {
		goto c
	}
	y = 2
	m.StepsLeft = b - 1
	z = Fn708(m, q, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		I = z
		goto g
	}
	A = q
	B = y
	C = 5
	goto k
j:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	c = Z
	goto e
q:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	goto s
m:
	N = 0
	m.StepsLeft = b - 1
	Fn23443(m, N, 2, 8578887, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
p:
	j = h
	k = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[16]))))
	if am == 0 {
		goto v
	}
	if k != O-h+15 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	if U&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
y:
	n = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(n) {
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[16]))) = uint8(au)
	n = n + 1
	goto z
v:
	f = 17
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = j + f
	S = R - 16
	if uint32(S) < uint32(P) {
		goto B
	}
C:
	l = f - 16
	m.StepsLeft = b - 1
	e = Fn5030(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if l != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f))) = uint8(aq)
	*(*int32)(unsafe.Add(a, _consts[14])) = R - 15
	goto y
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[16]))))
	if ao == 0 {
		f = f + 1
		goto A
	}
	goto C
D:
	base.MemoryCopy(m, e+16, k+h, l)
	goto E
w:
	T = 1
	j = j + T
	k = k + T
	goto u
x:
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, c, I, bs, ai, bt, bu, bv, aH, bw, J, aI, bx, by, K, h int32
	var L, bz, aj, bA, bB, bC, aJ, bD, aK, bE, bF, p, z, bG, aL, bH int32
	var bI, ak, aM, A, e, f, d, q, N, bJ, O, al, P, bK, Q, am int32
	var R, bL, aN, S, an, T, bM, aO, j, k, B, aP, bN, U, ao, bO int32
	var aQ, aR, aS, aT, ap, aU, aq, r, s, V, aV, bP, aW, aX, aY, ar int32
	var aZ, a0, a1, a2, bQ, g, t, i, W, bR, a3, X, as, Y, bS, a4 int32
	var Z, at, aa, bT, au, ab, av, ac, bU, a5, a6, l, n, C, a7, bV int32
	var ad, aw, bW, a8, a9, ba, bb, ax, bc, ay, u, v, ae, bd, bX, be int32
	var bf, w, bY, az, aA, aB, bg, bh, bi, aC, bj, aD, bZ, D, af, ag int32
	var aE, b0, bk, bl, o, E, b1, b2, b3, b4, bm, aF, ah, x, F, b5 int32
	var bn, b6, b7, G, H, b8, bo, b9, y, bp, bq, ca, aG, cb int32
	br = m.G0
	c = br - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bs == 6 {
		K = l1
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	if ai&65280 != 0 {
		goto s
	}
	aH = ai
t:
	if aH&255 == 6 {
		goto u
	}
	J = c + 16
	m.StepsLeft = b - 1
	aI = Fn721(m, J, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aI != 0 {
		K = J
		h = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 4, J)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bp = J
	bq = l2
v:
	m.StepsLeft = b - 1
	Fn4698(m, bp)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aG = bq
w:
	if aG == c {
		goto x
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bz == 6 {
		p = l2
		z = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	if aj&65280 != 0 {
		goto y
	}
	aJ = aj
z:
	if aJ&255 == 6 {
		goto A
	}
	m.StepsLeft = b - 1
	aK = Fn721(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aK != 0 {
		p = c
		z = aK
		goto i
	}
	m.StepsLeft = b - 1
	Fn696(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = c
d:
	if K != c+16 {
		aG = y
		goto w
	}
	bp = K
	bq = y
	goto v
s:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aH = bv
	goto t
u:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = c + 16
	h = bw
	goto h
a:
	m.StepsLeft = b
	return
i:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch bG - 2 {
	case 0:
		goto B
	case 1:
		ak = 1
		goto j
	default:
	}
	m.StepsLeft = b - 1
	aL = Fn713(m, l3, 3)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aL != 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn696(m, 3, 2, l3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	y = p
	goto d
y:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bB + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aJ = bC
	goto z
A:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	p = c
	z = bD
	goto i
j:
	aM = 16
	A = z + aM
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = h + aM
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch d {
	case 0:
		ah = f
		goto k
	case 1:
		goto D
	default:
	}
	if uint32(e) < uint32(d) {
		goto e
	}
	ar = f + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto E
	}
	bZ = m.G0
	D = bZ - 1024
	m.G0 = D
	if uint32(ar-f) <= uint32(d-1) {
		goto l
	}
	af = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 1024 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(af+D))) = d + 1
	af = af + 4
	goto F
B:
	ak = 0
	goto j
C:
	ak = base.B2i32(aL != 0)
	goto j
k:
	x = ah - f
	if ak != 0 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = b7 - x
	m.StepsLeft = b - 1
	H = Fn5030(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	bo = H + 16
	if G != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bo+G))) = uint8(b9)
	y = p
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = p
	goto d
n:
	if aF != 0 {
		ah = aF
		goto k
	}
	goto e
D:
	q = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	N = 0
	if base.B2i32(f&3 == N)|base.B2i32(e == N) == N {
		goto K
	}
	j = f
	k = e
	B = base.B2i32(e != N)
f:
	if B == 0 {
		goto o
	}
	aP = q & 255
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aP == bN)|base.B2i32(uint32(k) < 4) == 0 {
		goto L
	}
	aU = j
	aq = k
M:
	if aq == 0 {
		goto o
	}
	r = aU
	s = aq
b:
	V = r
	aV = s
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if q&255 == bP {
		goto O
	}
	aW = 1
	aX = aV - aW
	if aX != 0 {
		V = V + aW
		aV = aX
		goto N
	}
o:
	aY = 0
P:
	aF = aY
	goto n
K:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bJ == q&255 {
		goto Q
	}
	O = e - 1
	al = 0
	P = h + 17
	if base.B2i32(P&3 == al)|base.B2i32(O == al) != 0 {
		j = P
		k = O
		B = base.B2i32(O != al)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bK == q&255 {
		r = P
		s = O
		goto b
	}
	Q = e - 2
	am = 0
	R = h + 18
	if base.B2i32(R&3 == am)|base.B2i32(Q == am) != 0 {
		j = R
		k = Q
		B = base.B2i32(Q != am)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bL == q&255 {
		r = R
		s = Q
		goto b
	}
	aN = 3
	S = e - aN
	an = 0
	T = h + 19
	if base.B2i32(T&aN == an)|base.B2i32(S == an) != 0 {
		j = T
		k = S
		B = base.B2i32(S != an)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bM == q&255 {
		r = T
		s = S
		goto b
	}
	aO = e - 4
	j = h + 20
	k = aO
	B = base.B2i32(aO != 0)
	goto f
Q:
	r = f
	s = e
	goto b
L:
	U = j
	ao = k
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = bO ^ aP*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		r = U
		s = ao
		goto b
	}
	aS = 4
	aT = U + aS
	ap = ao - aS
	if 3 < uint32(ap) {
		U = aT
		ao = ap
		goto R
	}
	aU = aT
	aq = ap
	goto M
O:
	aY = V
	goto P
E:
	aZ = d - 2
	a0 = ar - d
	a1 = 1
	a2 = d - a1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+a2))))
	g = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a0) < uint32(g) {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	i = a0 + a1 - g
	W = 0
	if base.B2i32(g&3 == W)|base.B2i32(i == W) == W {
		goto T
	}
	l = g
	n = i
	C = base.B2i32(i != W)
g:
	if C == 0 {
		goto p
	}
	a7 = t & 255
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a7 == bV)|base.B2i32(uint32(n) < 4) == 0 {
		goto U
	}
	bc = l
	ay = n
V:
	if ay == 0 {
		goto p
	}
	u = bc
	v = ay
c:
	ae = u
	bd = v
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if t&255 == bX {
		goto X
	}
	be = 1
	bf = bd - be
	if bf != 0 {
		ae = ae + be
		bd = bf
		goto W
	}
p:
	w = 0
Y:
	if w == 0 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(w+a2))))
	if bY == bQ {
		goto Z
	}
aa:
	g = w + 1
	goto S
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bR == t&255 {
		goto ab
	}
	a3 = 1
	X = i - a3
	as = 0
	Y = g + a3
	if base.B2i32(Y&3 == as)|base.B2i32(X == as) != 0 {
		l = Y
		n = X
		C = base.B2i32(X != as)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bS == t&255 {
		u = Y
		v = X
		goto c
	}
	a4 = 2
	Z = i - a4
	at = 0
	aa = g + a4
	if base.B2i32(aa&3 == at)|base.B2i32(Z == at) != 0 {
		l = aa
		n = Z
		C = base.B2i32(Z != at)
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bT == t&255 {
		u = aa
		v = Z
		goto c
	}
	au = 3
	ab = i - au
	av = 0
	ac = g + au
	if base.B2i32(ac&au == av)|base.B2i32(ab == av) != 0 {
		l = ac
		n = ab
		C = base.B2i32(ab != av)
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bU == t&255 {
		u = ac
		v = ab
		goto c
	}
	a5 = 4
	a6 = i - a5
	l = g + a5
	n = a6
	C = base.B2i32(a6 != 0)
	goto g
ab:
	u = g
	v = i
	goto c
U:
	ad = l
	aw = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	a8 = bW ^ a7*16843009
	a9 = -2139062144
	if (16843008-a8|a8)&a9 != a9 {
		u = ad
		v = aw
		goto c
	}
	ba = 4
	bb = ad + ba
	ax = aw - ba
	if 3 < uint32(ax) {
		ad = bb
		aw = ax
		goto ac
	}
	bc = bb
	ay = ax
	goto V
X:
	w = ae
	goto Y
Z:
	az = 0
	if aZ == az {
		aD = az
		goto q
	}
	aA = z + 17
	aB = w + 1
	bg = aZ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bh == bi {
		goto ae
	}
	aD = bh - bi
q:
	if aD == 0 {
		ah = w
		goto k
	}
	goto aa
ae:
	aC = 1
	bj = bg - aC
	if bj != 0 {
		aA = aA + aC
		aB = aB + aC
		bg = bj
		goto ad
	}
	aD = az
	goto q
af:
	aF = bm
	goto n
r:
	m.G0 = D + 1024
	goto af
l:
	bm = 0
	goto r
G:
	ag = d
	aE = A
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto ah
	}
	bl = ar - d
	o = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bl) < uint32(o) {
		goto l
	}
	E = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		bm = o
		goto r
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+E))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+E))))
	if b1 == b2 {
		E = E + 1
		goto aj
	}
	if o == bl {
		goto l
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	b4 = *(*int32)(unsafe.Add(a, uint32(D+b3<<2)))
	o = o + b4
	goto ai
ah:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*int32)(unsafe.Add(a, uint32(D+b0<<2))) = ag
	bk = 1
	ag = ag - bk
	aE = aE + bk
	goto ag
H:
	m.StepsLeft = b - 1
	F = Fn5030(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bn = F + 16
	if x != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bn))) = uint8(b6)
	y = p
	goto d
ak:
	base.MemoryCopy(m, bn, f, x)
	goto al
I:
	base.MemoryCopy(m, bo, ah, G)
	goto J
x:
	m.StepsLeft = b - 1
	Fn4698(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1663(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, z, T, A, p, U, V, B, C, W, D, E, F, G, X int32
	var q, l, i, Y, H, Z, aa, I, h, r, J, n, j, c, d, K int32
	var g, s, ab, ac, ad, ae, af, ag, ah, ai, t, u, v, w, aj, ak int32
	var L, N, al, am, an, k, O, o, x, P, Q, ao, ap, aq, e, f int32
	var R int32
	y = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != y {
		goto h
	}
	p = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	B = 1
	m.StepsLeft = b - 1
	C = Fn708(m, p, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if C != 0 {
		q = C
		goto d
	}
	D = B
	E = 9
	F = p
	G = 4
j:
	m.StepsLeft = b - 1
	Fn691(m, E, D, 0, G, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	i = Fn5030(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(Z)
	aa = m.G0
	I = 16
	h = aa - I
	m.G0 = h
	r = i + I
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = r + J
	j = r
	c = J
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(n) {
		goto n
	}
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	m.G0 = h + 16
	m.StepsLeft = b
	return
h:
	z = 1
	m.StepsLeft = b - 1
	Fn690(m, z, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		A = 0
		D = A
		E = y
		F = 0
		G = A
		goto j
	}
b:
	m.StepsLeft = b
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = V
	goto d
k:
	base.MemoryCopy(m, H, q+16, l)
	goto l
a:
	R = 1
	j = e + R
	c = f
	d = d + R
	goto m
c:
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = j + k
	o = O + 1
	if uint32(n) <= uint32(o) {
		goto e
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(x < 48)|base.B2i32(55 < uint32(x))|base.B2i32(2 < uint32(k)) != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(h+12+k))) = uint8(x)
	k = k + 1
	goto q
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K != 92 {
		goto f
	}
	g = j + 1
	if uint32(n) <= uint32(g) {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch s - 110 {
	case 0:
		goto r
	case 1, 2, 3, 5, 7, 9:
		goto c
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	default:
	}
	switch s - 97 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		goto c
	case 5:
		goto y
	default:
	}
	if s == 92 {
		goto z
	}
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	e = j
	f = c
	goto a
v:
	t = j + 2
	if uint32(n) <= uint32(t) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(uint32(u-48) < 10)|base.B2i32(uint32(u|32-97) < 6) == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(u)
	v = j + 3
	if uint32(n) <= uint32(v) {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(uint32(w-48) < 10)|base.B2i32(uint32(w|32-97) < 6) == 0 {
		goto g
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(w)
	L = v
	N = -3
A:
	m.StepsLeft = b - 1
	al = Fn23697(m, h+12, 0, 16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	e = L
	f = N + c
	goto a
z:
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	e = g
	f = c - 1
	goto a
y:
	ah = 12
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	e = g
	f = c - 1
	goto a
x:
	ag = 8
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	e = g
	f = c - 1
	goto a
u:
	af = 11
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	e = g
	f = c - 1
	goto a
t:
	ae = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	e = g
	f = c - 1
	goto a
w:
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	e = g
	f = c - 1
	goto a
s:
	ac = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
	e = g
	f = c - 1
	goto a
r:
	ab = 10
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	e = g
	f = c - 1
	goto a
g:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(ak)
	L = t
	N = -2
	goto A
o:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	goto p
B:
	if k != 0 {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	e = o
	f = c - 1
	goto a
e:
	goto B
C:
	P = h + 12
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(P+k))) = uint8(Q)
	m.StepsLeft = b - 1
	ao = Fn23697(m, P, Q, 8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	e = O
	f = c - k
	goto a
}
func Fn1686(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, bM, d, ai, bN, aj, bO, bP, aS, aT, bQ, ak, al, G, bR, bS int32
	var aU, aV, bT, H, c, am, an, bU, bV, aW, bW, bX, ao, bY, bZ, aX int32
	var aY, aZ, b0, b1, I, b2, a0, J, ap, K, b3, x, y, aq, a1, L int32
	var b4, ar, z, o, f, as, g, N, b5, a2, O, at, P, b6, a3, Q int32
	var au, R, b7, av, S, aw, T, b8, a4, a5, i, j, A, a6, b9, U int32
	var ax, ca, a7, a8, a9, ba, ay, bb, az, p, q, V, bc, cb, bd, be int32
	var aA, bf, bg, bh, bi, W, bj, B, r, bk, bl, cc, e, s, h, X int32
	var cd, bm, Y, aB, Z, ce, bn, aa, aC, ab, cf, aD, ac, aE, ad, cg int32
	var bo, bp, k, l, C, bq, ch, ae, aF, ci, br, bs, bt, bu, aG, bv int32
	var aH, t, u, af, bw, cj, bx, by, v, ck, aI, aJ, aK, bz, bA, bB int32
	var aL, bC, aM, cl, D, ag, ah, aN, cm, bD, bE, n, E, cn, co, cp int32
	var cq, aO, bF, F, bG, bH, aP, aQ, aR, bI, bJ, bK, bL, cr int32
	w = 0
	bM = m.G0
	d = bM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ai-5) <= 4294967292 {
		goto s
	}
	aj = l0 + 48
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bO == 6 {
		goto t
	}
	aS = 1
	m.StepsLeft = a - 1
	aT = Fn708(m, aj, aS)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aT == 0 {
		bG = aj
		bH = aS
		goto j
	}
	ak = aT
u:
	al = l0 - -64
	G = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bR == 6 {
		goto v
	}
	aU = 2
	m.StepsLeft = a - 1
	aV = Fn708(m, al, aU)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aV == 0 {
		bG = al
		bH = aU
		goto j
	}
	H = aV
w:
	c = *(*int32)(unsafe.Add(b, uint32(H)+12))
	am = 1
	if ai == 2 {
		I = am
		goto e
	}
	an = l0 + 80
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bU == 4 {
		goto x
	}
	aW = 3
	m.StepsLeft = a - 1
	bW = Fn715(m, an, d+12, aW)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto k
	}
	aP = an
	aQ = aW
	aR = 0
l:
	bI = aP
	bJ = aR
	bK = aQ
	bL = 9
y:
	m.StepsLeft = a - 1
	Fn691(m, bL, bK, 0, bJ, bI)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
s:
	m.StepsLeft = a - 1
	Fn690(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		bI = w
		bJ = w
		bK = w
		bL = 1
		goto y
	}
a:
	m.StepsLeft = a
	return
j:
	aP = bG
	aQ = bH
	aR = 4
	goto l
t:
	bP = *(*int32)(unsafe.Add(b, uint32(aj)))
	ak = bP
	goto u
v:
	bS = *(*int32)(unsafe.Add(b, uint32(al)))
	H = bS
	goto w
e:
	if c == 0 {
		goto z
	}
	a0 = ak + 16
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if J != 0 {
		goto A
	}
	x = a0
	y = G
B:
	if I == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = y
	ar = y
D:
	z = H + 16
	if c == 1 {
		goto E
	}
	bg = c - 2
	bh = 1
	bi = c - bh
	W = x + ar
	bj = W - c
	B = x
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = W - B
	if uint32(bk) < uint32(c) {
		F = r
		goto b
	}
	bl = 0
	if base.B2i32(base.B2i32(uint32(c) < 9) == bl)&base.B2i32(1023 < uint32(bk)) == bl {
		goto G
	}
	cl = m.G0
	D = cl - 1024
	m.G0 = D
	if uint32(W-B) <= uint32(c-1) {
		goto i
	}
	ag = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 1024 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(ag+D))) = c + 1
	ag = ag + 4
	goto H
k:
	if ai != 4 {
		I = am
		goto e
	}
	ao = l0 + 96
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	switch bY - 1 {
	case 0:
		aX = 0
		aY = am
		goto m
	default:
	case 3:
		goto J
	}
	aZ = 4
	m.StepsLeft = a - 1
	b0 = Fn715(m, ao, d+8, aZ)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		aP = ao
		aQ = aZ
		aR = 1
		goto l
	}
	I = 0
	goto e
x:
	bV = *(*int32)(unsafe.Add(b, uint32(an)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = bV
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aX
	I = aY
	goto e
J:
	bZ = *(*int32)(unsafe.Add(b, uint32(ao)))
	aX = bZ
	aY = 0
	goto m
z:
	m.StepsLeft = a - 1
	Fn703(m, 2)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto f
A:
	if J < 0 {
		goto K
	}
	K = J
L:
	if uint32(K) <= uint32(G) {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn698(m, 3, 8973178, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto f
M:
	x = a0 + K
	y = G - K
	goto B
K:
	ap = J + G
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ap
	if ap < 0 {
		goto N
	}
	K = ap
	goto L
C:
	aq = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if aq < 0 {
		goto O
	}
	L = aq
P:
	if base.B2i32(uint32(L) <= uint32(y))&base.B2i32(0 <= L) != 0 {
		ar = L
		goto D
	}
	m.StepsLeft = a - 1
	Fn698(m, 4, 8973178, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
O:
	a1 = aq + y
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = a1
	L = a1
	goto P
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto f
E:
	o = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	f = x
	as = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = x + ar - f
	N = 0
	if base.B2i32(f&3 == N)|base.B2i32(g == N) == N {
		goto R
	}
	i = f
	j = g
	A = base.B2i32(g != N)
g:
	if A == 0 {
		goto n
	}
	a6 = o & 255
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(a6 == b9)|base.B2i32(uint32(j) < 4) == 0 {
		goto S
	}
	bb = i
	az = j
T:
	if az == 0 {
		goto n
	}
	p = bb
	q = az
c:
	V = p
	bc = q
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if o&255 == cb {
		goto V
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		V = V + bd
		bc = be
		goto U
	}
n:
	aA = 0
W:
	if aA == 0 {
		F = as
		goto b
	}
	bf = 1
	f = aA + bf
	as = as + bf
	goto Q
R:
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if b5 == o&255 {
		goto X
	}
	a2 = 1
	O = g - a2
	at = 0
	P = f + a2
	if base.B2i32(P&3 == at)|base.B2i32(O == at) != 0 {
		i = P
		j = O
		A = base.B2i32(O != at)
		goto g
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b6 == o&255 {
		p = P
		q = O
		goto c
	}
	a3 = 2
	Q = g - a3
	au = 0
	R = f + a3
	if base.B2i32(R&3 == au)|base.B2i32(Q == au) != 0 {
		i = R
		j = Q
		A = base.B2i32(Q != au)
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if b7 == o&255 {
		p = R
		q = Q
		goto c
	}
	av = 3
	S = g - av
	aw = 0
	T = f + av
	if base.B2i32(T&av == aw)|base.B2i32(S == aw) != 0 {
		i = T
		j = S
		A = base.B2i32(S != aw)
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if b8 == o&255 {
		p = T
		q = S
		goto c
	}
	a4 = 4
	a5 = g - a4
	i = f + a4
	j = a5
	A = base.B2i32(a5 != 0)
	goto g
X:
	p = f
	q = g
	goto c
S:
	U = i
	ax = j
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = *(*int32)(unsafe.Add(b, uint32(U)))
	a7 = ca ^ a6*16843009
	a8 = -2139062144
	if (16843008-a7|a7)&a8 != a8 {
		p = U
		q = ax
		goto c
	}
	a9 = 4
	ba = U + a9
	ay = ax - a9
	if 3 < uint32(ay) {
		U = ba
		ax = ay
		goto Y
	}
	bb = ba
	az = ay
	goto T
V:
	aA = V
	goto W
o:
	B = bF + c
	r = r + 1
	goto F
G:
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(z+bi))))
	e = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bj) < uint32(e) {
		F = r
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	h = bj + bh - e
	X = 0
	if base.B2i32(e&3 == X)|base.B2i32(h == X) == X {
		goto aa
	}
	k = e
	l = h
	C = base.B2i32(h != X)
h:
	if C == 0 {
		goto p
	}
	bq = s & 255
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(bq == ch)|base.B2i32(uint32(l) < 4) == 0 {
		goto ab
	}
	bv = k
	aH = l
ac:
	if aH == 0 {
		goto p
	}
	t = bv
	u = aH
d:
	af = t
	bw = u
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if s&255 == cj {
		goto ae
	}
	bx = 1
	by = bw - bx
	if by != 0 {
		af = af + bx
		bw = by
		goto ad
	}
p:
	v = 0
af:
	if v == 0 {
		F = r
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(v+bi))))
	if ck == cc {
		goto ag
	}
ah:
	e = v + 1
	goto Z
aa:
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cd == s&255 {
		goto ai
	}
	bm = 1
	Y = h - bm
	aB = 0
	Z = e + bm
	if base.B2i32(Z&3 == aB)|base.B2i32(Y == aB) != 0 {
		k = Z
		l = Y
		C = base.B2i32(Y != aB)
		goto h
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ce == s&255 {
		t = Z
		u = Y
		goto d
	}
	bn = 2
	aa = h - bn
	aC = 0
	ab = e + bn
	if base.B2i32(ab&3 == aC)|base.B2i32(aa == aC) != 0 {
		k = ab
		l = aa
		C = base.B2i32(aa != aC)
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cf == s&255 {
		t = ab
		u = aa
		goto d
	}
	aD = 3
	ac = h - aD
	aE = 0
	ad = e + aD
	if base.B2i32(ad&aD == aE)|base.B2i32(ac == aE) != 0 {
		k = ad
		l = ac
		C = base.B2i32(ac != aE)
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cg == s&255 {
		t = ad
		u = ac
		goto d
	}
	bo = 4
	bp = h - bo
	k = e + bo
	l = bp
	C = base.B2i32(bp != 0)
	goto h
ai:
	t = e
	u = h
	goto d
ab:
	ae = k
	aF = l
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = *(*int32)(unsafe.Add(b, uint32(ae)))
	br = ci ^ bq*16843009
	bs = -2139062144
	if (16843008-br|br)&bs != bs {
		t = ae
		u = aF
		goto d
	}
	bt = 4
	bu = ae + bt
	aG = aF - bt
	if 3 < uint32(aG) {
		ae = bu
		aF = aG
		goto aj
	}
	bv = bu
	aH = aG
	goto ac
ae:
	v = af
	goto af
ag:
	aI = 0
	if bg == aI {
		aM = aI
		goto q
	}
	aJ = H + 17
	aK = v + 1
	bz = bg
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bA == bB {
		goto al
	}
	aM = bA - bB
q:
	if aM == 0 {
		bF = v
		goto o
	}
	goto ah
al:
	aL = 1
	bC = bz - aL
	if bC != 0 {
		aJ = aJ + aL
		aK = aK + aL
		bz = bC
		goto ak
	}
	aM = aI
	goto q
am:
	if aO == 0 {
		F = r
		goto b
	}
	bF = aO
	goto o
r:
	m.G0 = D + 1024
	goto am
i:
	aO = 0
	goto r
I:
	ah = c
	aN = z
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto ao
	}
	bE = W - c
	n = B
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(n) {
		goto i
	}
	E = 0
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == E {
		aO = n
		goto r
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(z+E))))
	co = int32(*(*uint8)(unsafe.Add(b, uint32(n+E))))
	if cn == co {
		E = E + 1
		goto aq
	}
	if n == bE {
		goto i
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	cq = *(*int32)(unsafe.Add(b, uint32(D+cp<<2)))
	n = n + cq
	goto ap
ao:
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*int32)(unsafe.Add(b, uint32(D+cm<<2))) = ah
	bD = 1
	ah = ah - bD
	aN = aN + bD
	goto an
}
func Fn1896(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, W, b, q, z, X, A, r, B, Y, Z, s, C, aa, ab, t int32
	var D, E, ac, u, ad, F, G, ae, af, ag, j, k, l, n, o, ah int32
	var ai, H, aj, ak, al, am, an, I, ao, h, v, ap, aq, J, K, p int32
	var d, w, ar, as, at, x, f, L, N, au, O, av, P, Q, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, R, aG, aH, aI, aJ, g, aK, aL int32
	var i, S, y, aM, T, aN, U, V int32
	_ = az
	e = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	base.MemoryFill(m, b+24, e, int32(48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	if uint32(q-4) <= 4294967292 {
		goto i
	}
	r = l0 + 48
	B = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto j
	}
	if q == 1 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 1 {
		goto k
	}
	C = l0 - -64
	m.StepsLeft = c - 1
	aa = Fn726(m, C, b+24, b+4, b+96)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t != 0 {
		goto l
	}
	D = 13
m:
	if t != 0 {
		goto n
	}
	E = 9
o:
	j = 2
	k = D
	l = C
	n = E
	o = t
e:
	m.StepsLeft = c - 1
	Fn691(m, n, j, o, k, l)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	m.StepsLeft = c
	return
g:
	if 3 <= uint32(H) {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if al == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	am = Fn4556(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		h = e
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	if ao == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	h = b + 96
h:
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	J = 0
	K = J
	p = J
	d = aq
	w = ap
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ar&4 != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = at
	f = as
	L = p
	N = d + 24
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au == 0 {
		goto b
	}
	if I != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	aE = Fn4737(m, d)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	aI = Fn4601(m, R, x, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aK == 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(aL != 10)|base.B2i32(S != 1) == 0 {
		goto z
	}
	U = S
	V = i
A:
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
b:
	K = f
	p = L
	d = N
	w = w - 1
	goto s
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = ai
	goto g
i:
	z = 1
	m.StepsLeft = c - 1
	Fn690(m, z, 3)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		A = 0
		j = A
		k = A
		l = e
		n = z
		o = e
		goto e
	}
a:
	m.StepsLeft = c
	return
j:
	j = 1
	k = 6
	l = r
	n = B
	o = e
	goto e
f:
	m.StepsLeft = c - 1
	Fn727(m, b+4)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q != 3 {
		goto d
	}
	u = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto B
	}
	G = 3
	m.StepsLeft = c - 1
	ae = Fn715(m, u, b+76, G)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = G
	k = 0
	l = u
	n = B
	o = ag
	goto e
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	goto f
l:
	D = 0
	goto m
n:
	E = 11
	goto o
B:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	H = F
	goto g
p:
	m.StepsLeft = c - 1
	Fn698(m, 3, 8864048, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	h = b + 112
	goto h
t:
	x = p
	f = K
	L = p + 1
	N = d + 16
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O != 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	m.StepsLeft = c - 1
	az = Fn3254(m, b+24, b+4)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	if aB != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aC = Fn1897(m, b+80)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto w
	}
	goto b
C:
	if f == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		goto G
	}
	P = 262
H:
	Q = P
I:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	if O == 2 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	Q = 4
	goto I
G:
	P = 6
	goto H
x:
	m.StepsLeft = c - 1
	aG = Fn4590(m, R, f, d)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = aG
	goto y
z:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if T&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	U = aN
	V = y
	goto A
}
func Fn2905(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, c, H, q, I, ai, J, f, r, K, u, aj, ak, L, N int32
	var al, v, am, w, O, P, Q, an, ao, i, x, ap, aq, y, ar, as int32
	var j, k, l, n, at, s, au, R, z, S, T, av, aw, ax, U, V int32
	var ay, W, A, az, aA, aB, aC, X, t, aD, Y, aE, aF, Z, B, aG int32
	var aa, aH, aI, aJ, aK, aL, ab, C, D, aM, aN, E, F, aO, d, e int32
	var aP, aQ, aR, o, aS, aT, g, aU, ac, ad, ae, af, aV, aW, G, aX int32
	var p, aY, ag int32
	h = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967291 {
		goto n
	}
	f = l0 + 48
	r = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if 1 < uint32((K-7)&255) {
		j = f
		k = H
		l = r
		n = 6
		goto b
	}
	if q == 1 {
		goto o
	}
	u = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto p
	}
	L = 2
	m.StepsLeft = b - 1
	N = Fn708(m, u, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if N != 0 {
		v = N
		goto f
	}
	j = u
	k = L
	l = r
	n = 4
b:
	m.StepsLeft = b - 1
	Fn691(m, l, k, 0, n, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	if z&255 == 8 {
		goto q
	}
	Z = z
r:
	B = 0
	switch Z&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		C = B
		D = B
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2904(m, C, c+8, R, T, 0, D, S, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	p = aX
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aY&64 != 0 {
		goto v
	}
	ag = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	goto g
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	R = v + 16
	z = au
	S = s
	T = am
	goto h
n:
	I = 1
	m.StepsLeft = b - 1
	Fn690(m, I, 4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		J = 0
		j = h
		k = J
		l = I
		n = J
		goto b
	}
a:
	m.StepsLeft = b
	return
o:
	R = 0
	z = K
	S = h
	T = h
	goto h
f:
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(q) < 3 {
		s = h
		goto c
	}
	w = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O != 6 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	i = ao
j:
	if q != 4 {
		s = i
		goto c
	}
	x = l0 + 96
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ap == 4 {
		goto y
	}
	y = 4
	m.StepsLeft = b - 1
	ar = Fn715(m, x, c+y, y)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		s = i
		goto c
	}
	j = x
	k = y
	l = r
	n = 0
	goto b
p:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ak
	goto f
x:
	if O == 1 {
		i = h
		goto j
	}
	P = 3
	m.StepsLeft = b - 1
	Q = Fn708(m, w, P)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q != 0 {
		i = Q
		goto j
	}
	j = w
	k = P
	l = r
	n = 5
	goto b
y:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	s = i
	goto c
q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	if ax&16 != 0 {
		goto z
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn23443(m, Y, 8192, 8779246, Y)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Z = aF
	goto r
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 10 {
		goto A
	}
	W = f
	A = U
B:
	switch A {
	case 0:
		X = 8615200
		goto k
	default:
	case 2:
		goto C
	case 3:
		goto D
	case 8:
		goto E
	}
	m.StepsLeft = b - 1
	aC = Fn686(m, A)
	a = m.M
	b = m.StepsLeft
	t = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn697(m, 1, 8596226, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
A:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	A = ay
	goto B
k:
	t = X
	goto e
D:
	X = 8660671
	goto k
C:
	t = 8674610
	goto e
E:
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	t = aB + 16
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto F
	}
	ab = 0
G:
	C = aJ
	D = ab
	goto i
s:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aG
	D = B
	goto i
F:
	ab = f
	goto G
u:
	F = 0
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+aO)+16)) = uint8(F)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == F {
		p = F
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aP) <= uint32(e) {
		goto H
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	o = Fn5035(m, d, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aT & -513
	G = o
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	p = G
	goto d
H:
	p = d
	goto d
l:
	m.StepsLeft = b - 1
	g = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(ac) {
		goto I
	}
	ad = ac
J:
	ae = ad + 1
	if ae != 0 {
		goto K
	}
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 != 0 {
		G = g
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW - 1
	G = g
	goto m
I:
	ad = e
	goto J
K:
	af = 16
	base.MemoryCopy(m, g+af, d+af, ae)
	goto L
v:
	ag = 6
	goto w
}
func Fn2930(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, y, X, z, Y, q, Z, aa, A, B, ab, C, D, E, F, ac int32
	var r, o, ad, G, ae, H, d, af, s, i, g, c, f, I, t, J int32
	var h, ag, ah, ai, u, e, K, aj, L, v, N, O, ak, al, P, Q int32
	var am, an, w, R, ao, j, ap, aq, k, ar, as, l, at, S, au, av int32
	var n, T, aw, ax, ay, U, V, x, az, W int32
	p = 0
	y = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != y {
		goto h
	}
	q = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto i
	}
	A = 1
	m.StepsLeft = b - 1
	B = Fn708(m, q, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto b
	}
	C = q
	D = 9
	E = A
	F = 4
j:
	m.StepsLeft = b - 1
	Fn691(m, D, E, 0, F, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if o == 0 {
		goto k
	}
	G = 3
	ae = base.I32_div_u_s(o*G, int32(66))
	H = ae + o + 1
	m.StepsLeft = b - 1
	d = Fn5033(m, G, H, 24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	i = o
	g = r + 16
	c = s
	f = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto l
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ao)
	j = c - s
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn5035(m, d, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as & -513
	x = k
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az&64 != 0 {
		goto n
	}
	W = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	m.StepsLeft = b
	return
h:
	z = 1
	m.StepsLeft = b - 1
	Fn690(m, z, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		C = p
		D = y
		E = p
		F = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aa
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	m.StepsLeft = b
	return
e:
	i = J
	g = t
	c = V
	f = U
	goto c
f:
	aw = 61
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ay)
	U = T
	V = n + 3
	goto e
p:
	n = c
	T = O
	goto f
l:
	I = 1
	t = g + I
	J = i - I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(J == 0)|base.B2i32(h != 13) != 0 {
		goto q
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag == 10 {
		ah = 13
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ai)
		u = 2
		i = i - u
		g = g + u
		c = c + u
		f = 0
		goto c
	}
q:
	e = base.I32_extend8_s(h)
	K = 0
	if base.B2i32(h == 127)|base.B2i32(uint32(h) < 32)|base.B2i32(e == 127)|(base.B2i32(e == 61)|base.B2i32(e < K)) == K {
		goto r
	}
s:
	L = 224
	v = -77
	N = 255
	O = f + 3
	if base.B2i32(base.B2i32(e&240 == L)&base.B2i32(uint32(f-67) <= uint32(v))|(base.B2i32(uint32((e+11)&N) < 203)&base.B2i32(76 <= uint32(O))|base.B2i32(e&L == 192)&base.B2i32(uint32(f-70) <= uint32(v))) == 0)&(base.B2i32(uint32(v) < uint32(f+-64))|base.B2i32(4 < uint32((e+16)&N))) != 0 {
		goto p
	}
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ak)
	al = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(al)
	P = 3
	n = c + P
	T = P
	goto f
g:
	Q = f + 1
	if 76 <= uint32(Q) {
		goto t
	}
	w = c
	R = Q
u:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(e)
	U = R
	V = w + 1
	goto e
r:
	if e != 32 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj != 13 {
		goto g
	}
	goto s
t:
	am = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	an = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(an)
	w = c + 3
	R = 1
	goto u
d:
	m.StepsLeft = b - 1
	l = Fn5030(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	S = j + 1
	if S != 0 {
		goto v
	}
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto x
	}
y:
	x = l
	goto m
v:
	base.MemoryCopy(m, l+16, s, S)
	goto w
x:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av - 1
	goto y
n:
	W = 6
	goto o
}
func Fn3120(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, c, k, y, ad, p, ae, z, A, af, B, q, C, ag, ah int32
	var D, E, F, ai, G, H, I, aj, d, J, K, r, L, l, t, N int32
	var ak, al, am, an, O, P, Q, u, ao, R, ap, aq, f, g, h, i int32
	var ar, S, as, T, at, n, o, v, U, au, av, aw, ax, V, W, ay int32
	var j, e, az, aA, aB, X, aC, aD, w, Y, Z, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, x, aM, aN, aa, aO, ab, aP, aQ, aR int32
	_, _, _ = aC, aG, aP
	s = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-6) <= 4294967290 {
		goto l
	}
	p = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B != 0 {
		q = B
		goto e
	}
	D = 0
n:
	E = 1
	if k == E {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai - 2 {
	case 0:
		goto p
	case 1:
		d = E
		goto f
	default:
	}
	G = 2
	H = l0 - -64
	m.StepsLeft = b - 1
	I = Fn712(m, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if I == 2 {
		goto q
	}
	d = base.B2i32(I != 0)
f:
	J = 3
	if uint32(k) < uint32(J) {
		goto r
	}
	K = l0 + 80
	r = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == r {
		goto s
	}
	if L != 1 {
		goto t
	}
	l = 0
u:
	if k == 3 {
		n = l
		o = d
		goto b
	}
	t = l0 + 96
	N = 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ak == N {
		goto v
	}
	m.StepsLeft = b - 1
	am = Fn715(m, t, c+12, 4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	O = t
	P = N
	Q = r
w:
	f = 0
	g = O
	h = P
	i = Q
c:
	m.StepsLeft = b - 1
	Fn691(m, i, h, 0, f, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if v != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	if V != 0 {
		j = V
		goto i
	}
	m.StepsLeft = b - 1
	W = Fn3214(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = W
	j = W
i:
	m.StepsLeft = b - 1
	e = Fn3211(m, D+16, 8797458, U|8, 0, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB == 45599052 {
		goto z
	}
A:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto j
	}
	Y = 0
	if w <= Y {
		goto B
	}
	Z = Y
C:
	m.StepsLeft = b - 1
	aE = Fn3190(m, e, w, Z)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 0 <= aE {
		goto j
	}
	m.StepsLeft = b - 1
	aG = Fn3171(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3102(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8611314, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	v = n
	U = o
	goto h
k:
	if 0 <= T {
		v = l
		U = d
		goto h
	}
	m.StepsLeft = b - 1
	Fn698(m, 5, 8958705, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
D:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = as
	goto k
E:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	T = S
	goto k
g:
	if k != 5 {
		n = l
		o = d
		goto b
	}
	u = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch ao - 1 {
	case 0:
		n = l
		o = d
		goto b
	default:
	case 3:
		goto E
	}
	R = 5
	m.StepsLeft = b - 1
	ap = Fn715(m, u, c+8, R)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto D
	}
	f = 1
	g = u
	h = R
	i = r
	goto c
l:
	y = 1
	m.StepsLeft = b - 1
	Fn690(m, y, 5)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		O = s
		P = s
		Q = y
		goto w
	}
a:
	m.StepsLeft = b
	return
e:
	C = 16
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	ah = Fn23713(m, q+C)
	a = m.M
	b = m.StepsLeft
	if ag == ah {
		D = q
		goto n
	}
	f = C
	g = p
	h = 1
	i = 9
	goto c
m:
	z = 1
	m.StepsLeft = b - 1
	A = Fn708(m, p, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		q = A
		goto e
	}
	f = 16
	g = p
	h = z
	i = 9
	goto c
o:
	F = 0
	n = F
	o = F
	goto b
p:
	d = 0
	goto f
q:
	f = 2
	g = H
	h = G
	i = 9
	goto c
r:
	n = 0
	o = d
	goto b
s:
	l = K
	goto u
t:
	f = 15
	g = K
	h = J
	i = r
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	goto g
x:
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	aw = Fn101(m, v, 8421123, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = aw
	goto i
y:
	m.StepsLeft = b - 1
	Fn3102(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
z:
	X = 0
	m.StepsLeft = b - 1
	aC = Fn3180(m, e, 2, X, X)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto A
j:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	x = Fn3196(m, e, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if x != 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	ab = 6
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	m.StepsLeft = b - 1
	aP = Fn3171(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3102(m, j)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
B:
	Z = 2
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aN&64 != 0 {
		goto H
	}
	aa = 262
I:
	ab = aa
	goto G
H:
	aa = 6
	goto I
}
func Fn3156(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, c, e, C, ak, D, al, am, k, an, ao, ap, aq, E, F int32
	var G, H, l, d, n, I, o, ar, as, J, K, L, at, au, p, q int32
	var r, av, aw, N, O, ax, s, P, t, ay, az, Q, R, aA, u, aB int32
	var v, aC, aD, S, T, aE, U, V, W, X, Y, f, g, h, i, aF int32
	var w, aG, aH, aI, Z, aa, aJ, x, y, z, A, ab, aK, ac, aL, aM int32
	var ad, ae, af, aN, aO, B, aP, aQ, aR, aS, aT, aU, ag, aV, ah, aW int32
	var aX, aY, aZ, ai int32
	j = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967290 {
		goto o
	}
	D = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 9 {
		goto p
	}
q:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	if F != 0 {
		goto r
	}
	G = 9
s:
	if F != 0 {
		goto t
	}
	H = 14
u:
	f = G
	g = H
	h = D
	i = E
c:
	m.StepsLeft = b - 1
	Fn691(m, f, i, 0, g, h)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	ab = Fn3153(m, x, 5)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ab == -500 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(ac == 0)|A != 0 {
		goto v
	}
	if uint32(ac) < 2147483647 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483646
	m.StepsLeft = b - 1
	Fn698(m, 2, 8789797, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
g:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	x = Z
	y = aa
	z = aJ
	A = p
	goto d
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	Z = w
	aa = aI
	goto g
h:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8541668, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
e:
	if P != 1 {
		goto h
	}
	if aB == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn698(m, 4, 8541668, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
o:
	C = 1
	m.StepsLeft = b - 1
	Fn690(m, C, 5)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		f = C
		g = 0
		h = j
		i = j
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 34
	I = 44
	if e == l {
		goto x
	}
	o = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ar - 1 {
	case 0:
		J = 0
		K = l
		goto j
	default:
	case 3:
		goto y
	}
	L = 2
	m.StepsLeft = b - 1
	at = Fn715(m, o, c+12, L)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		W = o
		X = L
		Y = 1
		goto k
	}
	p = 0
z:
	q = 0
	if uint32(e) < 3 {
		x = q
		y = n
		z = I
		A = p
		goto d
	}
	r = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 6 {
		goto A
	}
	N = 3
	m.StepsLeft = b - 1
	O = Fn708(m, r, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O == 0 {
		U = r
		V = N
		goto l
	}
	s = O
B:
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if e != 3 {
		goto C
	}
	if P == 1 {
		Z = q
		aa = n
		goto g
	}
	goto h
p:
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == ap {
		goto i
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
r:
	G = E
	goto s
t:
	H = 0
	goto u
x:
	x = 0
	y = n
	z = I
	A = l
	goto d
k:
	f = 9
	g = Y
	h = W
	i = X
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	p = K
	goto z
y:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	J = as
	K = 0
	goto j
l:
	W = U
	X = V
	Y = 4
	goto k
A:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aw
	goto B
m:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e != 5 {
		w = q
		goto e
	}
	v = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 6 {
		goto D
	}
	S = 5
	m.StepsLeft = b - 1
	T = Fn708(m, v, S)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T != 0 {
		w = T
		goto e
	}
	U = v
	V = S
	goto l
C:
	t = l0 + 96
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ay == 6 {
		goto E
	}
	Q = 4
	m.StepsLeft = b - 1
	R = Fn708(m, t, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if R != 0 {
		u = R
		goto m
	}
	f = 9
	g = 4
	h = t
	i = Q
	goto c
E:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	u = az
	goto m
D:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aD
	goto e
f:
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	B = Fn5030(m, ad+1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aR = Fn3186(m, d, B, aQ+1, c+8)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		ag = B
		goto n
	}
	m.StepsLeft = b - 1
	Fn4982(m, B)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3104(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto f
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ah = Fn3157(m, d, base.I32_extend8_s(z), base.I32_extend8_s(y), ab, aV, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3104(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ah == 0 {
		goto G
	}
	ai = ah
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	goto b
F:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn3186(m, d, ae, ae, c+8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if af != 0 {
		ag = af
		goto n
	}
	m.StepsLeft = b - 1
	Fn3104(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	m.StepsLeft = b - 1
	aY = Fn3158(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = aY
	goto H
}
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, aM, c, Z, j, e, y, t, aa, z, aN, aO, A, B, ab, ac int32
	var ad, C, ae, af, ag, aP, u, aQ, k, aR, aS, ah, aT, ai, l, D int32
	var aj, aU, ak, E, F, aV, g, h, n, al, am, an, G, o, H, p int32
	var I, ao, aW, aX, J, ap, aq, ar, K, L, aY, aZ, a0, as, at, au int32
	var N, q, O, r, P, av, a1, a2, Q, aw, ax, ay, R, S, a3, a4 int32
	var a5, az, aA, aB, a6, aC, v, a7, aD, f, a8, a9, s, T, aE, ba int32
	var aF, U, aG, w, x, bb, aH, bc, bd, aI, V, aJ, W, X, be, aK int32
	var bf, bg, bh, bi, bj, Y, bk, bl, aL, d int32
	i = 0
	aM = m.G0
	c = aM - 96
	m.G0 = c
	Z = *(*int32)(unsafe.Add(b, _consts[24]))
	if l1 != 0 {
		goto l
	}
m:
	if l2&2 == 0 {
		goto n
	}
	if l2&64 != 0 {
		goto o
	}
	aL = 45599040
p:
	d = aL
a:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
l:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	goto m
d:
	d = h
	goto a
n:
	if Z != 0 {
		goto q
	}
	j = 46098060
r:
	e = i
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = l0 + e
	t = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(uint32(t-48) < 10)|base.B2i32(uint32(t|32-97) < 26) == 0 {
		goto t
	}
u:
	e = e + 1
	goto s
q:
	j = Z
	goto r
v:
	z = 0
	if base.B2i32(t != 58)|base.B2i32(uint32(e) < 2) != 0 {
		f = i
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(y+1))))
	if aN == 47 {
		goto w
	}
x:
	if e != 4 {
		f = i
		goto c
	}
	A = 8913114
	B = l0
	ab = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ac == ad {
		goto z
	}
	af = ac - ad
A:
	if af == 0 {
		goto e
	}
	f = i
c:
	if l2&64 != 0 {
		d = 0
		goto a
	}
	a8 = *(*int32)(unsafe.Add(b, _consts[24]))
	if a8 == 0 {
		goto B
	}
	if f != 0 {
		d = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[25]))
	s = *(*int32)(unsafe.Add(b, uint32(a9)))
	T = *(*int32)(unsafe.Add(b, uint32(j)+16))
	aE = *(*int32)(unsafe.Add(b, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(b, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(b, uint32(T+(aE|ba)<<2)))
	if aF == -1 {
		goto f
	}
	U = aF + T
	aG = *(*int32)(unsafe.Add(b, uint32(U)+20))
	if aG == s {
		W = U
		goto g
	}
	w = U
	x = aG
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bb != aE) != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(b, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if aH != bc {
		goto h
	}
	m.StepsLeft = a - 1
	bd = Fn23700(m, x+16, s+16, aH)
	b = m.M
	a = m.StepsLeft
	if bd == 0 {
		W = w
		goto g
	}
h:
	aI = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aI == -1 {
		goto f
	}
	V = aI + T
	aJ = *(*int32)(unsafe.Add(b, uint32(V)+20))
	if aJ != s {
		w = V
		x = aJ
		goto C
	}
	W = V
g:
	X = W
D:
	if X != 0 {
		goto E
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn3108(m, 45599040, aK, l2, 2, 1, 15, 8581866, aK)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	d = 0
	goto a
t:
	aa = t - 43
	if base.B2i32(3 < uint32(aa))|base.B2i32(aa == 1) != 0 {
		goto v
	}
	goto u
F:
	if h == 0 {
		d = z
		goto a
	}
	if l2&8192 != 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if bg == 0 {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if bh == 1 {
		goto G
	}
	if l2&8 == 0 {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8955317, c+32)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	d = z
	goto a
e:
	m.StepsLeft = a - 1
	ag = Fn4552(m, j, l0, e)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	u = Fn5040(m, l0, e)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	k = u
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(u+e) {
		goto J
	}
	m.StepsLeft = a - 1
	ah = Fn4552(m, j, u, e)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto K
	}
	ai = 31
	if uint32(ai) <= uint32(e) {
		goto L
	}
	l = e
M:
	if l != 0 {
		goto N
	}
O:
	D = 0
	aj = c - -64
	*(*uint8)(unsafe.Add(b, uint32(aj+l))) = uint8(D)
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aj
	m.StepsLeft = a - 1
	Fn23443(m, D, 2, 8895340, c+48)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ak = l
	E = D
	F = 0
P:
	m.StepsLeft = a - 1
	Fn4982(m, u)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if E == 0 {
		f = F
		goto c
	}
	g = ak
	h = F
	n = E
Q:
	al = 8700308
	if g == 0 {
		goto R
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if am != 0 {
		goto S
	}
	ar = al
T:
	K = ar
	L = 0
i:
	m.StepsLeft = a - 1
	aY = Fn23599(m, L)
	b = m.M
	a = m.StepsLeft
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	a0 = Fn23599(m, aZ)
	b = m.M
	a = m.StepsLeft
	as = aY - a0
U:
	if as != 0 {
		goto F
	}
	at = 8959615
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if au != 0 {
		goto V
	}
	ay = at
W:
	R = ay
	S = 0
j:
	m.StepsLeft = a - 1
	a3 = Fn23599(m, S)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	m.StepsLeft = a - 1
	a5 = Fn23599(m, a4)
	b = m.M
	a = m.StepsLeft
	az = a3 - a5
	if az == 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l0+g+3))))
	if base.B2i32(aA == 0)|base.B2i32(aA == 47) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	aB = 0
	m.StepsLeft = a - 1
	Fn3108(m, 45599040, aB, l2, 2, 1, 44, 8523500, c)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	d = aB
	goto a
X:
	if l0 == 0 {
		f = i
		goto c
	}
	goto e
w:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(y+2))))
	if aO == 47 {
		goto X
	}
	goto x
z:
	C = 1
	ae = ab - C
	if ae != 0 {
		A = A + C
		B = B + C
		ab = ae
		goto y
	}
	af = 0
	goto A
H:
	aP = *(*int32)(unsafe.Add(b, uint32(ag)))
	g = e
	h = aP
	n = l0
	goto Q
b:
	m.StepsLeft = a
	return 0
J:
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(aS)
	k = k + 1
	goto I
K:
	aT = *(*int32)(unsafe.Add(b, uint32(ah)))
	ak = e
	E = l0
	F = aT
	goto P
L:
	l = ai
	goto M
N:
	base.MemoryCopy(m, c - -64, l0, l)
	goto O
R:
	as = 0
	goto U
S:
	an = 1
	G = n + an
	o = al
	H = g - an
	p = am
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	ao = 0
	if base.B2i32(I == ao)|base.B2i32(H == ao) != 0 {
		K = o
		L = p
		goto i
	}
	if p != I {
		goto Z
	}
aa:
	J = 1
	ap = o + J
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aq != 0 {
		G = G + J
		o = ap
		H = H - J
		p = aq
		goto Y
	}
	ar = ap
	goto T
Z:
	m.StepsLeft = a - 1
	aW = Fn23599(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aX = Fn23599(m, I)
	b = m.M
	a = m.StepsLeft
	if aW != aX {
		K = o
		L = p
		goto i
	}
	goto aa
k:
	if l1 == 0 {
		f = h
		goto c
	}
	if az != 0 {
		goto ab
	}
	aC = 12
ac:
	v = aC + g + l0 + 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aD = v + 1
	if a7 == 47 {
		v = aD
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = aD - 2
	f = h
	goto c
V:
	N = l0 + 1
	q = at
	O = 16
	r = au
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	av = 0
	if base.B2i32(P == av)|base.B2i32(O == av) != 0 {
		R = q
		S = r
		goto j
	}
	if r != P {
		goto af
	}
ag:
	Q = 1
	aw = q + Q
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ax != 0 {
		N = N + Q
		q = aw
		O = O - Q
		r = ax
		goto ae
	}
	ay = aw
	goto W
af:
	m.StepsLeft = a - 1
	a1 = Fn23599(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn23599(m, P)
	b = m.M
	a = m.StepsLeft
	if a1 != a2 {
		R = q
		S = r
		goto j
	}
	goto ag
ab:
	aC = 1
	goto ac
B:
	d = 45599040
	goto a
f:
	X = 0
	goto D
E:
	be = *(*int32)(unsafe.Add(b, uint32(X)))
	d = be
	goto a
G:
	bi = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if (bi|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if bj&1 != 0 {
		d = h
		goto a
	}
	Y = 0
	if l2&8 == Y {
		d = Y
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8955453, c+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	d = Y
	goto a
o:
	aL = 0
	goto p
}
func Fn3584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, y, z, T, p, i, A, B, C, q, d, U, V, W, c int32
	var X, Y, Z, aa, ab, D, ac, E, F, ad, ae, G, af, g, e, ag int32
	var H, ah, ai, aj, ak, h, al, j, am, k, r, I, an, ao, f, ap int32
	var s, J, aq, ar, l, as, at, au, av, n, aw, t, ax, ay, u, K int32
	var az, aA, aB, v, aC, L, aD, N, aE, aF, aG, aH, w, aI, O, aJ int32
	var P, aK, aL, aM, aN, aO, x, aP, Q, aQ, R, aR, aS, aT int32
	_ = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 12 {
		goto k
	}
	p = y
	i = o
l:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto m
	}
n:
	if q&255 == 8 {
		goto o
	}
	if uint32(q&255) <= 2 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ad != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3321(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 46101488
r:
	m.StepsLeft = b - 1
	Fn3579(m, d, G, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aI == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4697(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aP == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4697(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = T
	i = z
	goto l
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3582(m, h, l0+al, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto s
	}
	if r != 8 {
		goto t
	}
	I = l0 + k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an != 0 {
		f = I
		goto d
	}
	m.StepsLeft = b - 1
	Fn3321(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 46101488
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ap != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	J = s + 8
	aq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aq == 0 {
		l = J
		goto i
	}
	m.StepsLeft = b - 1
	Fn3571(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = J
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ay
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if K&65280 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
j:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4697(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ag) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	H = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		h = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ak
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto f
	}
	q = C
	d = B
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3578(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4556(m)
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
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
q:
	G = F
	goto r
v:
	h = e
	goto c
s:
	f = l0 + k
	goto d
t:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[30])))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = l
	goto u
}
func Fn3753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i, I, j, o, J, t, K, e, u, v, L, k, N, O, P int32
	var p, Q, w, R, x, S, T, f, U, y, V, W, q, X, z, Y int32
	var c, g, Z, aa, ab, l, r, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var ak, al, n, am, an, ao, ap, aq, ar, B, as, C, at, au, D, av int32
	var aw, ax, ay, az, h, aA, aB, aC, aD, aE, E int32
	var aF, aG int64
	var d, F, s, G float64
	_, _ = ay, aC
	H = m.G0
	i = H - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if J&1 != 0 {
		goto h
	}
	if o != 10 {
		c = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto i
	}
	q = f + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if X == 0 {
		c = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	c = q
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Z - 1 {
	case 0:
		goto j
	case 1:
		h = 0
		goto c
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		D = g
		goto e
	default:
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	Fn3769(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ar == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aE + 28
o:
	m.G0 = i + 16
	m.StepsLeft = b
	return E
h:
	if o == 12 {
		goto p
	}
	e = j
	u = o
q:
	if u&255 == 10 {
		goto r
	}
	m.StepsLeft = b - 1
	k = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149698
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = k
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if Q == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	x = R - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4697(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = e
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	e = t
	u = K
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto s
a:
	m.StepsLeft = b
	return 0
i:
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = aG
	m.StepsLeft = b - 1
	Fn5026(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = i
	goto b
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	m.StepsLeft = b - 1
	aC = Fn4604(m, aB, h, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	ay = Fn4588(m, aw, ax, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn3312(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	h = ap
	goto c
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(n)) != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	Fn4708(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = n
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8780869, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	if af == 0 {
		D = 46099648
		goto e
	}
	if r&65280 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aj
	goto o
k:
	h = 1
	goto c
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aa
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto w
t:
	m.StepsLeft = b - 1
	Fn4707(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	goto f
u:
	m.StepsLeft = b - 1
	Fn4707(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), F)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	G = s
y:
	n = base.I32_trunc_sat_f64_u(G)
	goto f
x:
	G = base.F64_add(base.F64_ceil(s), F)
	goto y
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, t, X, q, C, D, E, F, G, H, Y, u, Z, aa int32
	var I, v, J, ab, ac, ad, K, ae, L, af, ag, l, h, ah, N, ai int32
	var aj, ak, al, d, e, am, f, w, x, an, r, O, n, ao, y, z int32
	var P, Q, i, s, ap, aq, R, j, ar, as, at, au, av, aw, ax, o int32
	var ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, aL int32
	var p, A, aM, aN, aO int32
	var c, T, B, U float64
	_, _ = aJ, aM
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + X
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch C - 7 {
	case 0:
		l = q
		goto g
	default:
		G = q
		H = C
	case 3:
		goto k
	}
l:
	if H == 0 {
		goto m
	}
	u = G
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if Z == 0 {
		goto o
	}
	I = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch v - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(v) {
		goto s
	}
	if v != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aO + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		d = N
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	d = al
h:
	e = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch am {
	case 0:
		goto v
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
	case 6:
		goto B
	default:
	case 9:
		goto C
	case 10:
		goto D
	}
	m.StepsLeft = b - 1
	Fn3780(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		l = E
		goto g
	}
	G = E
	H = F
	goto l
m:
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		u = 46101488
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = 46101488
	goto p
q:
	K = 0
	m.StepsLeft = b - 1
	Fn4521(m, K, 8473742, K)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, J, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	L = 0
	m.StepsLeft = b - 1
	Fn4521(m, L, 8704557, L)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto h
f:
	m.StepsLeft = b - 1
	aM = Fn4613(m, d, A)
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
c:
	m.StepsLeft = b - 1
	aJ = Fn4610(m, d, k)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aI
	goto c
C:
	m.StepsLeft = b - 1
	Fn3312(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	p = aG
	goto e
y:
	p = 1
	goto e
x:
	p = 0
	goto e
w:
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aD
	goto c
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto E
	}
F:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto G
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_s(c)
i:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4616(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	e = at + 8
	goto u
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = as
	goto e
B:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		k = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto K
	}
L:
	r = f + 16
	O = g + 12
	n = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(ao == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = n
		goto d
	}
	P = x - y
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= z) != 0 {
		j = n
		goto d
	}
	i = z - 48
	s = y + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if x == s {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	R = (aq - 48) & 255
	if 9 < uint32(R) {
		j = n
		goto d
	}
	i = i*10 + R
	s = s + 1
	goto M
K:
	if w != 45 {
		k = f
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((an-58)&255) < 246 {
		k = f
		goto c
	}
	goto L
O:
	if j == 0 {
		k = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = ar
	goto f
d:
	goto O
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap == 45 {
		goto P
	}
	if i < 0 {
		j = n
		goto d
	}
Q:
	j = 1
	goto d
P:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto Q
E:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto F
G:
	m.StepsLeft = b - 1
	Fn4707(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	goto i
H:
	m.StepsLeft = b - 1
	Fn4707(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), T)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto R
	}
	U = B
S:
	o = base.I32_trunc_sat_f64_u(U)
	goto i
R:
	U = base.F64_add(base.F64_ceil(B), T)
	goto S
I:
	m.StepsLeft = b - 1
	Fn4708(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto J
j:
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	if aC == 0 {
		A = o
		goto f
	}
	goto b
	goto b
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, c, q, ag, r, G, H, ah, l, I, J, ai, K, d int32
	var aj, f, ak, s, g, al, e, L, N, am, t, an, ao, ap, aq, ar int32
	var u, as, v, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var w, j, x, S, aB, T, y, U, n, o, aC, V, aD, aE, W, z int32
	var X, A, B, Y, aF, aG, C, aH, aI, aJ, i, aK, aL, p, aM, aN int32
	var aO, aP, aQ, Z, aR, aS, aa, aT, D, aU, ab, aV, k, aW, E, F int32
	var aX, ac, aY, aZ, a0 int32
	var a1 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + af
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if G == 12 {
		goto l
	}
	l = r
	I = G
m:
	switch I - 8 {
	case 0:
		K = l
		goto d
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3539(m, l, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if aT == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = aU - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	if ab != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 12 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if ac&65280 == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
f:
	m.StepsLeft = b - 1
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ad + ae
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	m.StepsLeft = b - 1
	C = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 2, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aQ != 15 {
		Z = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	l = H
	I = ah
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= s {
		goto r
	}
	if 0 < s {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto s
	}
	w = h
t:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(S|aB)<<2)))
	if T == -1 {
		goto h
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == j {
		A = y
		goto i
	}
	n = y
	o = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aC != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn23700(m, o+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		A = n
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == -1 {
		goto h
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != j {
		n = z
		o = X
		goto u
	}
	A = z
i:
	B = A
v:
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
r:
	g = s + d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 == 0 {
		goto w
	}
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 8 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3287(m, e, 8401559)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
w:
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N == 0 {
		goto B
	}
	t = N
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == an {
		goto D
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn4443(m, aq, t)
	a = m.M
	b = m.StepsLeft
	u = ar
k:
	if u != 0 {
		goto a
	}
	goto x
B:
	m.StepsLeft = b - 1
	am = Fn3250(m)
	a = m.M
	b = m.StepsLeft
	t = am
	goto C
D:
	u = 1
	goto k
E:
	u = 0
	goto k
y:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if O&65280 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	goto a
z:
	m.StepsLeft = b - 1
	Fn3285(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return 0
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
G:
	m.StepsLeft = b - 1
	R = Fn4584(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	w = R
	goto t
F:
	Q = h
	goto G
h:
	B = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	i = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if c == i {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, _consts[17]))
	if aP == 0 {
		Z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
H:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM != 1 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = a1
	m.StepsLeft = b - 1
	Fn5026(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, c, F, ah, p, G, H, ai, q, I, J, aj, K, d int32
	var ak, f, al, r, g, am, e, L, N, an, s, ao, ap, aq, ar, as int32
	var t, at, u, au, O, av, aw, ax, ay, h, P, az, aA, Q, R, aB int32
	var v, j, w, S, aC, T, x, U, l, n, aD, V, aE, aF, W, y int32
	var X, z, A, Y, aG, aH, B, aI, aJ, aK, i, aL, aM, o, aN, aO int32
	var aP, aQ, Z, aa, aR, ab, aS, C, aT, ac, aU, k, aV, D, E, aW int32
	var ad, aX, aY, aZ int32
	var a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ag
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ah
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if G == 12 {
		goto l
	}
	q = p
	I = G
m:
	switch I - 8 {
	case 0:
		K = q
		goto d
	default:
	case 2:
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+9)))
	if aS == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = aT - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aV != 12 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if ad&65280 == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
f:
	m.StepsLeft = b - 1
	Fn4697(m, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 28
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ae + af
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == al {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	m.StepsLeft = b - 1
	B = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 5, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if B == 0 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Z == 15 {
		goto p
	}
	if Z != 0 {
		aa = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aj != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	q = H
	I = ai
	goto m
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= r {
		goto s
	}
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto t
	}
	v = h
u:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w+(S|aC)<<2)))
	if T == -1 {
		goto h
	}
	x = T + w
	U = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == j {
		z = x
		goto i
	}
	l = x
	n = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aD != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aE {
		goto j
	}
	m.StepsLeft = b - 1
	aF = Fn23700(m, n+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		z = l
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto h
	}
	y = W + w
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X != j {
		l = y
		n = X
		goto v
	}
	z = y
i:
	A = z
w:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
s:
	g = r + d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if am == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 == 0 {
		goto x
	}
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at == 8 {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aw&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3287(m, e, 8401559)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
x:
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N == 0 {
		goto C
	}
	s = N
D:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == ao {
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ap&8 == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	as = Fn4443(m, ar, s)
	a = m.M
	b = m.StepsLeft
	t = as
k:
	if t != 0 {
		goto a
	}
	goto y
C:
	m.StepsLeft = b - 1
	an = Fn3250(m)
	a = m.M
	b = m.StepsLeft
	s = an
	goto D
E:
	t = 1
	goto k
F:
	t = 0
	goto k
z:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if O&65280 == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
	goto a
A:
	m.StepsLeft = b - 1
	Fn3285(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return 0
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az&64 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = aA
H:
	m.StepsLeft = b - 1
	R = Fn4584(m, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	v = R
	goto u
G:
	Q = h
	goto H
h:
	A = 0
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	i = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if c == i {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aQ == 0 {
		aa = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
I:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aM != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if aN != 1 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(i))) = a0
	m.StepsLeft = b - 1
	Fn5026(m, o)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, n, ap, i, aq, q, ar, f, as, c, w, x, at, r, L, o int32
	var au, y, z, N, O, j, s, av, aw, P, k, ax, Q, p, ay, az int32
	var aA, R, aB, S, aC, T, U, t, aD, aE, A, aF, aG, aH, V, aI int32
	var aJ, B, C, aK, W, D, X, u, v, aL, Y, aM, aN, Z, E, aa int32
	var F, ab, h, ac, aO, G, ad, aP, aQ, d, aR, aS, aT, ae, af, H int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var g, e, ba, I, bb, ag, bc, ah, bd, be, bf, J, bg, ai, bh, aj int32
	var bi, bj, bk, bl, ak, bm, al, am, bn, bo, bp, l int32
	var K, bq, an float64
	_ = aI
	ao = m.G0
	n = ao - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ar == 7 {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a5&1 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a8 = Fn4019(m, q, i, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a8
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bb == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bc - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4697(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if bg == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4697(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	if bk != 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto t
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bn != 1 {
		l = am
		goto e
	}
	m.StepsLeft = b - 1
	bo = Fn3344(m, l0, am)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = bo
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
c:
	e = g ^ 1
	goto b
f:
	g = 1
	goto c
q:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch as - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn4017(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	if aH == 0 {
		h = aF
		goto h
	}
	e = 0
	goto b
h:
	ac = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aO&ac == 0 {
		goto x
	}
	if h == 0 {
		e = ac
		goto b
	}
	d = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aR - 3 {
	case 0:
		goto f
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
	g = 0
	goto c
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto H
	}
	B = V
I:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C+(aK|B)<<2)))
	if W == -1 {
		goto m
	}
	D = W + C
	X = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if X == c {
		F = D
		goto n
	}
	u = D
	v = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aL != B) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aM {
		goto o
	}
	m.StepsLeft = b - 1
	aN = Fn23700(m, v+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		F = u
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto m
	}
	E = Z + C
	aa = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aa != c {
		u = E
		v = aa
		goto J
	}
	F = E
n:
	ab = F
K:
	h = ab
	goto h
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay&4 != 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S + (aC|p)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto i
	}
	t = U + S
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aD {
		goto N
	}
O:
	T = t + 12
	goto M
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	p = Q
	goto p
w:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < w {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w <= 47 {
		goto P
	}
Q:
	r = c + 16
	L = n + 12
	o = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(au == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		k = o
		goto d
	}
	N = x - y
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= z) != 0 {
		k = o
		goto d
	}
	j = z - 48
	s = y + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	if x == s {
		goto S
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	P = (aw - 48) & 255
	if 9 < uint32(P) {
		k = o
		goto d
	}
	j = j*10 + P
	s = s + 1
	goto R
P:
	if w != 45 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((at-58)&255) < 246 {
		goto g
	}
	goto Q
T:
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = ax
	goto p
d:
	goto T
S:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 45 {
		goto U
	}
	if j < 0 {
		k = o
		goto d
	}
V:
	k = 1
	goto d
U:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - j
	goto V
W:
	h = A
	goto h
j:
	goto W
i:
	A = 0
	goto j
L:
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(az) <= uint32(p) {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = aA + p<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aB != 0 {
		A = R
		goto j
	}
	goto i
N:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aE == 0 {
		A = t
		goto j
	}
	goto O
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	aI = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aJ
	goto I
m:
	ab = 0
	goto K
x:
	G = 0
	if h == G {
		e = G
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ad) < 2 {
		e = G
		goto b
	}
	if ad != 10 {
		e = 1
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	e = base.B2i32(aQ != 1)
	goto b
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a4 + 8
	goto y
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	g = base.B2i32(a3 != 0)
	goto c
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if aZ == 17 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = Fn4738(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = a0
	goto c
C:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	g = base.B2i32(aW != 0)
	goto c
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 1 < uint32(af) {
		goto f
	}
	H = 0
	if af == H {
		g = H
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if aU == 48 {
		g = H
		goto c
	}
	goto f
A:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(K, K) != 0 {
		goto X
	}
	an = K
Y:
	if base.F64_ne(an, float64(0)) != 0 {
		goto f
	}
	goto G
z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(aS != 0)
	goto c
X:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(d)))
	an = bq
	goto Y
r:
	m.StepsLeft = b - 1
	a6 = Fn4018(m, q, i, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = a6
	goto b
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bl
	goto e
Z:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto u
t:
	if ak == 34 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto aa
	}
	al = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = al
	l = l1 + 28
	goto e
aa:
	al = 3
	goto ab
}
func Fn4077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, U, V, W, X, Y, Z, aa, ab, s, f, ac, k, j, g int32
	var ad, ae, t, af, ag, u, l, v, ah, w, h, x, y, z, A, B int32
	var C, D, E, F, ai, aj, G, n, H, I, o, ak, al, J, am, an int32
	var K, ao, ap, aq, ar, L, i, N, as, O, at, P, au, av, Q, p int32
	var aw, ax, ay, e, q, az, aA, aB, R, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, r, aP, S, T int32
	var aQ int64
	_, _, _, _, _ = ay, aD, aF, aJ, aL
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if V&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3298(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	if X == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if L != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&134479872 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = c
b:
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	if aO != 0 {
		goto l
	}
	T = l1 + 28
m:
	m.StepsLeft = b
	return T
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[34])) = c
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, c, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aq == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[34])) = l0
	goto d
a:
	m.StepsLeft = b
	return 0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ac) < uint32(f) {
		goto q
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aj&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f*28
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(f) < uint32(G) {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto t
	}
	J = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, _consts[34])) = c
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return am | 1
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ad&1 == 0 {
		goto v
	}
w:
	t = k << 4
	af = *(*int32)(unsafe.Add(a, uint32(j)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = af + ag
	if g == u {
		goto x
	}
	h = c + t
	x = 0
	y = g - k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = h + (u-g)<<4
	A = 40
	B = h + A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(z+A))) = C
	D = 32
	aQ = *(*int64)(unsafe.Add(a, uint32(h+D)))
	*(*int64)(unsafe.Add(a, uint32(z+D))) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	E = x | C
	F = y + 1
	if F != 0 {
		h = h - 16
		x = E
		y = F
		goto y
	}
	if E&65280 == 0 {
		goto f
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai | 524288
f:
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + g*28
	goto w
x:
	l = c + t + 41
	v = g - k
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto z
	}
	w = v + 1
	if w != 0 {
		l = l - 16
		v = w
		goto A
	}
	goto f
r:
	n = f<<4 + c + 56
	H = f - G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	I = H + 1
	if I != 0 {
		n = n + 16
		H = I
		goto B
	}
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, _consts[35]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto u
o:
	m.StepsLeft = b - 1
	Fn3330(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
i:
	i = c + 48
	N = L
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if as == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	P = at - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4697(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	Q = N - 1
	if Q != 0 {
		i = i + 16
		N = Q
		goto C
	}
	goto j
k:
	if p&134217728 != 0 {
		goto D
	}
E:
	if p&262144 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = c
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3338(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
F:
	ay = 46101800
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[33])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[37])) = aA
	*(*int32)(unsafe.Add(a, _consts[36])) = q
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = aB - e
	if R == 16384 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
	if 31 < uint32(aH) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[39]))
	if R == aI {
		aJ = 46102908
		aK = *(*int32)(unsafe.Add(a, _consts[40]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
		*(*int32)(unsafe.Add(a, _consts[40])) = e
		aL = 46102912
		aM = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, _consts[38])) = aM + 1
		goto b
	}
h:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
G:
	aC = *(*int32)(unsafe.Add(a, _consts[41]))
	if 31 < uint32(aC) {
		goto h
	}
	aD = 46102916
	aE = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[42])) = e
	aF = 46102920
	aG = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = aG + 1
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aP == 149 {
		T = r
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = r
	S = 46102176
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.StepsLeft = b
	return S
}
func Fn4225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, d, j, t, g, u, G, as, H, v, I, k, l, at int32
	var J, au, av, K, w, L, x, n, N, aw, O, P, ax, Q, ay, az int32
	var o, aA, aB, aC, R, aD, S, aE, T, U, p, aF, aG, h, V, aH int32
	var W, X, aI, Y, aJ, i, y, Z, aK, aa, z, ab, q, r, aL, ac int32
	var aM, aN, ad, A, ae, B, s, af, aO, ag, ah, aP, ai, aQ, aR, aj int32
	var C, D, E, aS, ak, aT, al, aU, aV, aW, am, an, aX, aY, F, aZ int32
	var ao, ap, a0, a1, a2, e, a3, a4, c int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 6 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az != 0 {
		goto p
	}
	if uint32(t) <= 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aj
	D = aR * 24
	E = aj + 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	aT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aT&64 != 0 {
		goto s
	}
	al = 262
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	m.StepsLeft = b - 1
	aU = Fn4754(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	if aW != 0 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 18 {
		goto u
	}
	if am == 34 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 3
	c = l1 + 28
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	a3 = Fn3344(m, l0, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	c = a3
	goto a
o:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u+(G|as)<<2)))
	if H == -1 {
		goto i
	}
	v = H + u
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == g {
		x = v
		goto j
	}
	k = v
	l = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(at != G) != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != au {
		goto k
	}
	m.StepsLeft = b - 1
	av = Fn23700(m, l+16, g+16, J)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		x = k
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto i
	}
	w = K + u
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L != g {
		k = w
		l = L
		goto w
	}
	x = w
j:
	n = x
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 18 {
		goto y
	}
	if n != 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if ax != 1 {
		c = P
		goto a
	}
	e = P
	goto b
i:
	n = 0
	goto x
A:
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if ay == 1 {
		e = Q
		goto b
	}
	c = Q
	goto a
y:
	if N == 34 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto C
	}
	O = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = O
	c = l1 + 28
	goto a
C:
	O = 3
	goto D
z:
	c = l1 + 56
	goto a
B:
	c = l1 + 56
	goto a
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a2
	goto a
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aZ != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao != 18 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if a0 == 1 {
		e = ap
		goto b
	}
	c = ap
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto e
p:
	if t != 4 {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA&4 != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = S + (aE|o)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto c
	}
	p = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aF {
		goto I
	}
J:
	T = p + 12
	goto H
K:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V != 18 {
		goto L
	}
	if h != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aI == 1 {
		e = X
		goto b
	}
	c = X
	goto a
d:
	goto K
c:
	h = 0
	goto d
G:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aB) <= uint32(o) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aC + o<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		h = R
		goto d
	}
	goto c
I:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aG == 0 {
		h = p
		goto d
	}
	goto J
N:
	if h == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aJ == 1 {
		e = Y
		goto b
	}
	c = Y
	goto a
L:
	if V == 34 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto P
	}
	W = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = W
	c = l1 + 28
	goto a
P:
	W = 3
	goto Q
M:
	c = l1 + 56
	goto a
O:
	c = l1 + 56
	goto a
q:
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y+(Z|aK)<<2)))
	if aa == -1 {
		goto l
	}
	z = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab == i {
		B = z
		goto m
	}
	q = z
	r = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aL != Z) != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aM {
		goto n
	}
	m.StepsLeft = b - 1
	aN = Fn23700(m, r+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = q
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == -1 {
		goto l
	}
	A = ad + y
	ae = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ae != i {
		q = A
		r = ae
		goto R
	}
	B = A
m:
	s = B
S:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af != 18 {
		goto T
	}
	if s != 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aP == 1 {
		e = ah
		goto b
	}
	c = ah
	goto a
l:
	s = 0
	goto S
V:
	if s == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aQ == 1 {
		e = ai
		goto b
	}
	c = ai
	goto a
T:
	if af == 34 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto X
	}
	ag = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = ag
	c = l1 + 28
	goto a
X:
	ag = 3
	goto Y
U:
	c = l1 + 56
	goto a
W:
	c = l1 + 56
	goto a
u:
	c = l1 + 56
	goto a
f:
	F = 24
	C = C + F
	D = D - F
	E = E + F
	goto r
s:
	al = 6
	goto t
g:
	m.StepsLeft = b
	return 0
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aX == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 2
	c = l1 + 28
	goto a
E:
	if ao != 34 {
		goto Z
	}
	c = l1 + 56
	goto a
}
func Fn4706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, e, g, C, D, E, k, F, G, H, I, o, J, K, p int32
	var L, N, r, O, l, P, Q, h, R, S, T, U, V, s, W, i int32
	var t, n, X, u, Y, Z, aa, ab, ac, v, ad, ae, w, af, ag, ah int32
	var ai, aj, ak, al, x, y, am, an, ao, c int32
	var d, z, q, A, j float64
	f = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	g = l0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 3 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4, 6:
		goto o
	case 5:
		goto p
	case 7:
		goto q
	default:
		c = f
	}
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
k:
	c = 1
	goto a
o:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ao)
	c = f
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	c = an
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = x + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if am != 4 {
		g = y
		goto j
	}
	goto r
p:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, w, e+8, 4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != -1 {
		goto s
	}
d:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ak)
	c = f
	goto a
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(I)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if J <= 57 {
		goto t
	}
u:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(N)
	c = f
	goto a
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto v
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto w
	}
	k = base.I32_trunc_sat_f64_s(d)
e:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(k)) == 0 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	if G == 0 {
		c = k
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	c = k
	goto a
v:
	m.StepsLeft = b - 1
	Fn4707(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		k = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn4707(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	A = q
A:
	k = base.I32_trunc_sat_f64_u(A)
	goto e
z:
	A = base.F64_add(base.F64_ceil(q), z)
	goto A
x:
	m.StepsLeft = b - 1
	Fn4708(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto y
B:
	r = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if O != 1 {
		i = r
		goto f
	}
	if p == 4 {
		h = r
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		h = l
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	h = l
g:
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8764016, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	if S == 0 {
		i = h
		goto f
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(T)
	if h == 0 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		c = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	s = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = f
	goto a
t:
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p = Fn4704(m, o+16, K, e+28, e+8, 1, 0, e+27)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if p != 0 {
		goto B
	}
	goto u
f:
	if p == 4 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		n = 0
		goto h
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto C
	}
	t = -2147483648
D:
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		n = t
		goto h
	}
	n = base.I32_trunc_sat_f64_s(j)
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	if base.F64_eq(j, base.F64_convert_i32_s(n)) != 0 {
		goto i
	}
	if i != 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	u = X
F:
	m.StepsLeft = b - 1
	Fn4709(m, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	if Z == 0 {
		goto i
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aa)
i:
	if i == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ac - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = ae
	goto a
C:
	t = 2147483647
	goto D
E:
	u = i
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = al
	goto a
s:
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	if aj == 0 {
		goto G
	}
	goto d
	goto d
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, g, p, K, L, N, O, c, P, Q, d, q, R, r, i, s int32
	var l, S, T, U, t, V, u, W, X, Y, Z, aa, v, ab, ac, ad int32
	var ae, af, ag, w, ah, x, y, ai, aj, z, ak, al, am, an, ao, ap int32
	var A, aq, B, ar, j, k, n, h, as, C, e, D, at, o, au, av int32
	var aw, ax, E, ay, F, G, az, H, aA, I, aB, aC, f int32
	J = m.G0
	g = J - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L != 4 {
		c = l1
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = O | N
d:
	f = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P == 10 {
		goto l
	}
	d = l2
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if q != 8 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if v == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = 0
		goto b
	}
e:
	m.StepsLeft = b - 1
	ad = Fn4706(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if af != 1 {
		x = ad
		goto i
	}
	m.StepsLeft = b - 1
	Fn4727(m, 8389350, c, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Q + 8
	goto m
f:
	m.StepsLeft = b - 1
	h = Fn5030(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	e = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(e) < uint32(at) {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ay - e + 1
	if F != 0 {
		goto r
	}
s:
	if l0 != c {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4982(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto d
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aq
u:
	if l0 == c {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B | x
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ah
	goto i
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 6 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(i) < uint32(l) {
		goto x
	}
	if i != 1 {
		goto y
	}
	if l != 1 {
		j = c
		k = i
		n = d
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4982(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto d
x:
	j = d
	k = l
	n = c
	goto f
y:
	j = c
	k = i
	n = d
	goto f
a:
	m.StepsLeft = b
	return 0
t:
	if y != 8 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = 0
		goto b
	}
j:
	m.StepsLeft = b - 1
	am = Fn4706(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ao != 1 {
		B = am
		goto u
	}
	m.StepsLeft = b - 1
	Fn4727(m, 8389350, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = A
	goto b
v:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
q:
	o = 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+D+o))))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+e+o))))
	ax = au | aw
	*(*uint8)(unsafe.Add(a, uint32(e+h+o))) = uint8(ax)
	e = e + 1
	goto p
r:
	G = 16
	base.MemoryCopy(m, e+h+G, E+e+G, F)
	goto s
}
func Fn4813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aw, a0, a1, a2, ax, ay, a3, x, l, a4, a5, a6, a7, a8, n int32
	var a9, y, ba, az, bb, aA, bc, u, bd, be, bf, bg, o, d, bh, bi int32
	var bj, bk, bl, U, bm, bn, p, V, bo, bp, W, bq, br, bs, X, Y int32
	var bt, z, bu, bv, Z, bw, bx, by, bz, aa, bA, bB, bC, bD, ab, bE int32
	var bF, bG, bH, ac, bI, bJ, bK, bL, ad, bM, bN, bO, bP, ae, bQ, bR int32
	var bS, bT, af, aB, ag, bU, bV, bW, bX, ah, bY, bZ, b0, b1, ai, b2 int32
	var b3, b4, b5, c, f, e, A, b6, B, aj, C, b7, D, ak, E, b8 int32
	var aC, F, al, G, b9, aD, g, h, v, ca, H, am, cb, aE, aF, aG int32
	var aH, an, aI, ao, q, r, I, aJ, cc, aK, aL, aM, J, cd, K, ap int32
	var L, ce, N, aq, O, cf, aN, P, ar, Q, cg, aO, i, j, w, ch int32
	var R, as, ci, aP, aQ, aR, aS, at, aT, au, s, t, S, aU, cj, aV int32
	var aW, aX, T, ck, aY, cl, aZ, cm, cn, co, cp, cq, av int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&524288 != 0 {
		goto q
	}
	if k&4194304 != 0 {
		goto r
	}
	if k&16777216 == 0 {
		o = 0
		d = k
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	be = Fn4815(m, bd, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = be
	d = k
h:
	if d&262143 == 1022 {
		goto s
	}
	if d&32768 != 0 {
		goto t
	}
	Z = o
u:
	if d&4096 != 0 {
		goto v
	}
	aa = Z
w:
	if d&256 != 0 {
		goto x
	}
	ab = aa
y:
	if d&128 != 0 {
		goto z
	}
	ac = ab
A:
	if d&64 != 0 {
		goto B
	}
	ad = ac
C:
	if d&16 != 0 {
		goto D
	}
	ae = ad
E:
	if d&32 != 0 {
		goto F
	}
	af = ae
G:
	aB = 12
	if d&aB == aB {
		ag = 212
		goto k
	}
	if d&4 != 0 {
		ag = 240
		goto k
	}
	if d&8 == 0 {
		ah = af
		goto H
	}
	ag = 244
k:
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bU)))
	m.StepsLeft = b - 1
	bW = Fn4816(m, af, bV, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = bW
H:
	if d&16384 != 0 {
		goto I
	}
	ai = ah
J:
	if d&131072 != 0 {
		goto K
	}
	c = ai
L:
	if d&2 == 0 {
		goto M
	}
	if c == 0 {
		goto l
	}
	f = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = 0
	if base.B2i32(f&3 == A)|base.B2i32(e == A) == A {
		goto N
	}
	g = f
	h = e
	v = base.B2i32(e != A)
d:
	if v == 0 {
		goto m
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(124 == ca)|base.B2i32(uint32(h) < 4) == 0 {
		goto O
	}
	aI = g
	ao = h
P:
	if ao == 0 {
		goto m
	}
	q = aI
	r = ao
b:
	I = q
	aJ = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 124 == cc {
		goto R
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		I = I + aK
		aJ = aL
		goto Q
	}
m:
	aM = 0
S:
	J = 0
	if base.B2i32(f&3 == J)|base.B2i32(e == J) == J {
		goto T
	}
	i = f
	j = e
	w = base.B2i32(e != J)
e:
	if w == 0 {
		goto n
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(38 == ch)|base.B2i32(uint32(j) < 4) == 0 {
		goto U
	}
	aT = i
	au = j
V:
	if au == 0 {
		goto n
	}
	s = aT
	t = au
c:
	S = s
	aU = t
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 38 == cj {
		goto X
	}
	aV = 1
	aW = aU - aV
	if aW != 0 {
		S = S + aV
		aU = aW
		goto W
	}
n:
	aX = 0
Y:
	if aM|aX != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	T = Fn4549(m, 8895694, 1, f, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aY&64 != 0 {
		av = T
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cl - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		av = T
		goto i
	}
	if aY&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return T
q:
	aw = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a1 = Fn4814(m, aw, a0, aw)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		o = a1
		d = k
		goto h
	}
a:
	m.StepsLeft = b
	return 0
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	d = bg
	goto h
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = ax + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	x = 0
	l = ay
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay+a3<<3) <= uint32(l) {
		goto aa
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a4&8 != 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	n = Fn4815(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4816(m, x, n, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if az&64 != 0 {
		u = y
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = bb - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		u = y
		goto f
	}
	if az&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4982(m, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = y
f:
	x = u
	l = l + 8
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	a6 = Fn4814(m, x, a5, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = a6
	goto f
ad:
	m.StepsLeft = b - 1
	Fn23726(m, n)
	a = m.M
	b = m.StepsLeft
	u = y
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	m.StepsLeft = b - 1
	bj = Fn4816(m, o, bi, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return bj
t:
	bl = *(*int32)(unsafe.Add(a, _consts[25]))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if l1 == 0 {
		z = U
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bm&1 != 0 {
		z = U
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
	p = bn
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if bo == 8 {
		goto af
	}
	if V != 0 {
		X = V
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != 0 {
		goto ag
	}
ah:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	p = bs
	goto ae
g:
	m.StepsLeft = b - 1
	bu = Fn4816(m, o, z, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Z = bu
	goto u
p:
	if Y == 0 {
		z = U
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = bt
	goto g
o:
	Y = 0
	goto p
ai:
	Y = X
	goto p
j:
	goto ai
af:
	bp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = bp
	goto j
ag:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bq != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if br != 0 {
		X = 0
		goto j
	}
	goto ah
v:
	bw = *(*int32)(unsafe.Add(a, _consts[25]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+224))
	m.StepsLeft = b - 1
	by = Fn4816(m, Z, bx, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, _consts[25]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn4816(m, aa, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = bC
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, _consts[25]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+184))
	m.StepsLeft = b - 1
	bG = Fn4816(m, ab, bF, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
	goto A
B:
	bI = *(*int32)(unsafe.Add(a, _consts[25]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+120))
	m.StepsLeft = b - 1
	bK = Fn4816(m, ac, bJ, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = bK
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+216))
	m.StepsLeft = b - 1
	bO = Fn4816(m, ad, bN, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = bO
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, _consts[25]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+220))
	m.StepsLeft = b - 1
	bS = Fn4816(m, ae, bR, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = bS
	goto G
I:
	bY = *(*int32)(unsafe.Add(a, _consts[25]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+232))
	m.StepsLeft = b - 1
	b0 = Fn4816(m, ah, bZ, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0
	goto J
K:
	b2 = *(*int32)(unsafe.Add(a, _consts[25]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+236))
	m.StepsLeft = b - 1
	b4 = Fn4816(m, ai, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b4
	goto L
M:
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b
	return av
l:
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+248))
	m.StepsLeft = b - 1
	cp = Fn4816(m, c, co, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	av = cp
	goto i
N:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b6 == 124 {
		goto aj
	}
	B = e - 1
	aj = 0
	C = c + 17
	if base.B2i32(C&3 == aj)|base.B2i32(B == aj) != 0 {
		g = C
		h = B
		v = base.B2i32(B != aj)
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b7 == 124 {
		q = C
		r = B
		goto b
	}
	D = e - 2
	ak = 0
	E = c + 18
	if base.B2i32(E&3 == ak)|base.B2i32(D == ak) != 0 {
		g = E
		h = D
		v = base.B2i32(D != ak)
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b8 == 124 {
		q = E
		r = D
		goto b
	}
	aC = 3
	F = e - aC
	al = 0
	G = c + 19
	if base.B2i32(G&aC == al)|base.B2i32(F == al) != 0 {
		g = G
		h = F
		v = base.B2i32(F != al)
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b9 == 124 {
		q = G
		r = F
		goto b
	}
	aD = e - 4
	g = c + 20
	h = aD
	v = base.B2i32(aD != 0)
	goto d
aj:
	q = f
	r = e
	goto b
O:
	H = g
	am = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = cb ^ 2088533116
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		q = H
		r = am
		goto b
	}
	aG = 4
	aH = H + aG
	an = am - aG
	if 3 < uint32(an) {
		H = aH
		am = an
		goto ak
	}
	aI = aH
	ao = an
	goto P
R:
	aM = I
	goto S
T:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd == 38 {
		goto al
	}
	K = e - 1
	ap = 0
	L = c + 17
	if base.B2i32(L&3 == ap)|base.B2i32(K == ap) != 0 {
		i = L
		j = K
		w = base.B2i32(K != ap)
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ce == 38 {
		s = L
		t = K
		goto c
	}
	N = e - 2
	aq = 0
	O = c + 18
	if base.B2i32(O&3 == aq)|base.B2i32(N == aq) != 0 {
		i = O
		j = N
		w = base.B2i32(N != aq)
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 38 {
		s = O
		t = N
		goto c
	}
	aN = 3
	P = e - aN
	ar = 0
	Q = c + 19
	if base.B2i32(Q&aN == ar)|base.B2i32(P == ar) != 0 {
		i = Q
		j = P
		w = base.B2i32(P != ar)
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cg == 38 {
		s = Q
		t = P
		goto c
	}
	aO = e - 4
	i = c + 20
	j = aO
	w = base.B2i32(aO != 0)
	goto e
al:
	s = f
	t = e
	goto c
U:
	R = i
	as = j
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = ci ^ 640034342
	aQ = -2139062144
	if (16843008-aP|aP)&aQ != aQ {
		s = R
		t = as
		goto c
	}
	aR = 4
	aS = R + aR
	at = as - aR
	if 3 < uint32(at) {
		R = aS
		as = at
		goto am
	}
	aT = aS
	au = at
	goto V
X:
	aX = S
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, c, e, f, B, k, C, D, l, E, n, s, F, t, G int32
	var g, u, H, I, j, J, o, K, L, v, N, O, h, P, w, Q int32
	var R, x, S, T, U, V, W, X, Y, y, Z, aa, d, ab, ac, p int32
	var q, r, z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	_, _, _, _, _, _ = Q, S, Z, ag, al, ap
	i = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if B != 256 {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if C != 64 {
		g = i
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D != 6 {
		g = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	n = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l == n {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if s != F {
		g = i
		goto b
	}
	t = 16
	m.StepsLeft = b - 1
	G = Fn23700(m, l+t, n+t, s)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(G == 0)
b:
	u = g
i:
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8494492, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8420520, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8835826, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4873(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4880(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J != 256 {
		h = j
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if K != 64 {
		h = j
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if L != 6 {
		h = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N != 7 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn23700(m, v+16, 8835881, 7)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(O == 0)
c:
	if h != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	w = 1
	m.StepsLeft = b - 1
	Q = Fn4935(m, c+56, f, w, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	S = Fn4881(m, c+32, e, x, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == 256 {
		goto m
	}
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == 67 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if Y == 8 {
		goto d
	}
	y = c + 32
	m.StepsLeft = b - 1
	Z = Fn4828(m, y, 140, y, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	d = Fn4936(m, P)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ac != 4 {
		goto o
	}
p:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(uint32(q-768) < 3) | base.B2i32(q == 516) | base.B2i32(q == 550)
	if d == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if z != 174 {
		goto q
	}
	ai = 33
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj&-2 | r
	if l0 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ak)
s:
	m.StepsLeft = b - 1
	al = Fn4906(m, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	if l0 == 0 {
		goto e
	}
	switch l2 {
	case 0, 3:
		goto t
	default:
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W == 64 {
		goto d
	}
	goto n
o:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(p-768) < 3)|base.B2i32(p == 516)|base.B2i32(p == 550) != 0 {
		goto k
	}
	goto p
f:
	m.StepsLeft = b - 1
	an = Fn4828(m, l0, 30, c+56, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	goto g
q:
	if z != 85 {
		goto f
	}
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae&-2 | r
	if l0 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(af)
v:
	m.StepsLeft = b - 1
	ag = Fn4906(m, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
u:
	au = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto v
r:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto s
t:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	ap = Fn4883(m, l0, 31, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, bg, al, g, am, x, y, an, bh, ao, h, z, ap, A, B, aq int32
	var bi, ar, i, d, C, as, j, at, bj, au, av, aw, bk, bl, ax, D int32
	var bm, bn, E, ay, F, G, az, bo, aA, k, bp, bq, br, H, l, bs int32
	var I, aB, J, aC, aD, bt, bu, aE, n, aF, K, L, aG, bv, aH, o int32
	var N, aI, O, P, aJ, bw, aK, p, Q, aL, R, S, aM, bx, aN, q int32
	var r, aO, s, by, aP, bz, aQ, t, u, aR, T, U, bA, bB, aS, bC int32
	var aT, aU, aV, aW, V, aX, W, X, bD, bE, aY, bF, aZ, a0, a1, a2 int32
	var v, Y, bG, bH, w, c, bI, a3, a4, bJ, bK, Z, aa, ab, ac, ad int32
	var a5, bL, a6, e, a7, bM, a8, ae, af, ag, ah, ai, a9, bN, ba, f int32
	var bb, aj, bc, bO, bd, bP, be, bQ, bR, bf, bS, bT int32
	ak = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ak == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if bg != 0 {
		goto a
	}
	if 2 <= uint32(l3) {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	if g == 0 {
		goto o
	}
	am = 8614377
	if g == am {
		goto v
	}
	if g == 0 {
		goto w
	}
	x = g
	y = am
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if an != bh {
		goto y
	}
	ao = 1
	if an != 0 {
		x = x + ao
		y = y + ao
		goto x
	}
	h = 1
h:
	if h != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ap = 8785992
	if z == ap {
		goto z
	}
	if z == 0 {
		goto A
	}
	A = z
	B = ap
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aq != bi {
		goto C
	}
	ar = 1
	if aq != 0 {
		A = A + ar
		B = B + ar
		goto B
	}
	i = 1
i:
	if i == 0 {
		H = l1
		l = l2
		goto D
	}
o:
	if l2 <= 0 {
		goto a
	}
	d = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	if base.B2i32(C != 32)&(base.B2i32(C == 11)|base.B2i32(uint32((C-14)&255) < 251)) != 0 {
		goto F
	}
	as = d + 1
	if l2 != as {
		d = as
		goto E
	}
	j = l2
G:
	at = *(*int32)(unsafe.Add(b, uint32(l0)))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if bj == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(b, uint32(at)+68))
	if av == 0 {
		goto p
	}
	aw = av
I:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, bk, l1, j)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
p:
	ax = l1 + j
	D = l2 - j
J:
	if D <= 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if bm&67117056 != 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(b, _consts[47]))
	if bn == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ay = 8785992
	if E == ay {
		goto K
	}
	if E == 0 {
		goto L
	}
	F = E
	G = ay
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if az != bo {
		goto N
	}
	aA = 1
	if az != 0 {
		F = F + aA
		G = G + aA
		goto M
	}
	k = 1
j:
	if k != 0 {
		goto O
	}
P:
	m.StepsLeft = a - 1
	Fn5270(m, l0, 8560527)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
q:
	br = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if 1 < br {
		goto a
	}
	H = ax
	l = D
D:
	if l3 != 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if bs != 0 {
		goto k
	}
	if 0 < l {
		goto Q
	}
R:
	bt = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if aE == 0 {
		goto b
	}
	if aE != 60 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	if n == 0 {
		goto b
	}
	aF = 8614377
	if n == aF {
		goto S
	}
	if n == 0 {
		goto T
	}
	K = n
	L = aF
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aG != bv {
		goto V
	}
	aH = 1
	if aG != 0 {
		K = K + aH
		L = L + aH
		goto U
	}
	o = 1
l:
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	aI = 8785992
	if N == aI {
		goto W
	}
	if N == 0 {
		goto X
	}
	O = N
	P = aI
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if aJ != bw {
		goto Z
	}
	aK = 1
	if aJ != 0 {
		O = O + aK
		P = P + aK
		goto Y
	}
	p = 1
m:
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	aL = 8406698
	if Q == aL {
		goto aa
	}
	if Q == 0 {
		goto ab
	}
	R = Q
	S = aL
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aM != bx {
		goto ad
	}
	aN = 1
	if aM != 0 {
		R = R + aN
		S = S + aN
		goto ac
	}
	q = 1
n:
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r == 0 {
		goto e
	}
	if r == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if aO != 0 {
		goto af
	}
ag:
	bz = *(*int32)(unsafe.Add(b, uint32(r)+44))
	aQ = bz
ah:
	t = aQ
ai:
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)+52))
	if u == 0 {
		goto e
	}
	aR = 8853956
	if u != aR {
		goto aj
	}
ak:
	aV = 0
al:
	aW = aV
am:
	if aW == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(t)+52))
	aX = 8853933
	if V != aX {
		goto an
	}
ao:
	a1 = 0
ap:
	a2 = a1
aq:
	if a2 == 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if v == 0 {
		goto c
	}
	Y = 0
	if v == Y {
		w = Y
		goto r
	}
	bG = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if bG == 18 {
		w = Y
		goto r
	}
	bH = *(*int32)(unsafe.Add(b, uint32(v)+16))
	w = bH
r:
	if w != 0 {
		goto ar
	}
as:
	a4 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	bJ = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	if bJ != 1 {
		goto at
	}
au:
	Z = -212
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ab = *(*int32)(unsafe.Add(b, uint32(Z)+uint32(_consts[48])))
	if aa == ab {
		goto aw
	}
	if aa == 0 {
		goto ax
	}
	if ab == 0 {
		goto ay
	}
	ac = aa
	ad = ab
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a5 != bL {
		goto aA
	}
	a6 = 1
	if a5 != 0 {
		ac = ac + a6
		ad = ad + a6
		goto az
	}
	e = 1
f:
	if e != 0 {
		goto c
	}
	a7 = Z + 4
	if a7 != 0 {
		Z = a7
		goto av
	}
	aj = 1
s:
	bc = aj
aB:
	if bc <= 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l0)))
	bd = *(*int32)(unsafe.Add(b, uint32(bO)+72))
	if bd == 0 {
		goto a
	}
	bf = bd
aC:
	bS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, bS, H, l)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
aD:
	bQ = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, bQ, l1, l2)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	goto a
t:
	al = *(*int32)(unsafe.Add(b, uint32(ak)+100))
	if al != 0 {
		goto aD
	}
	goto u
v:
	h = 1
	goto h
w:
	h = 0
	goto h
y:
	h = 0
	goto h
z:
	i = 1
	goto i
A:
	i = 0
	goto i
C:
	i = 0
	goto i
F:
	if d == 0 {
		ax = l1
		D = l2
		goto J
	}
	j = d
	goto G
H:
	au = *(*int32)(unsafe.Add(b, uint32(at)+72))
	if au != 0 {
		aw = au
		goto I
	}
	goto p
d:
	m.StepsLeft = a
	return
K:
	k = 1
	goto j
L:
	k = 0
	goto j
N:
	k = 0
	goto j
O:
	m.StepsLeft = a - 1
	Fn5269(m, l0, 8560527)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	goto P
k:
	bP = *(*int32)(unsafe.Add(b, uint32(l0)))
	be = *(*int32)(unsafe.Add(b, uint32(bP)+68))
	if be == 0 {
		goto a
	}
	bf = be
	goto aC
c:
	bc = 0
	goto aB
Q:
	I = H
	aB = l
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if J != 32 {
		goto aF
	}
aG:
	aC = 1
	aD = aB - aC
	if aD != 0 {
		I = I + aC
		aB = aD
		goto aE
	}
	goto R
aF:
	if base.B2i32(J == 11)|base.B2i32(uint32((J-14)&255) < 251) != 0 {
		aj = -1
		goto s
	}
	goto aG
b:
	aj = 1
	goto s
S:
	o = 1
	goto l
T:
	o = 0
	goto l
V:
	o = 0
	goto l
W:
	p = 1
	goto m
X:
	p = 0
	goto m
Z:
	p = 0
	goto m
aa:
	q = 1
	goto n
ab:
	q = 0
	goto n
ad:
	q = 0
	goto n
ae:
	t = 0
	goto ai
af:
	s = aO
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if by == 14 {
		aQ = s
		goto ah
	}
	aP = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if aP != 0 {
		s = aP
		goto aH
	}
	goto ag
aj:
	if u == 0 {
		goto aI
	}
	T = u
	U = aR
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[49]))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aS)+uint32(_consts[49]))))
	aT = bB - bC
	if aT != 0 {
		aV = aT
		goto al
	}
	aU = 1
	if aS != 0 {
		T = T + aU
		U = U + aU
		goto aJ
	}
	goto ak
aI:
	aW = -1
	goto am
an:
	if V == 0 {
		goto aK
	}
	W = V
	X = aX
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+uint32(_consts[49]))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(aY)+uint32(_consts[49]))))
	aZ = bE - bF
	if aZ != 0 {
		a1 = aZ
		goto ap
	}
	a0 = 1
	if aY != 0 {
		W = W + a0
		X = X + a0
		goto aL
	}
	goto ao
aK:
	a2 = -1
	goto aq
aM:
	if c == 0 {
		goto aN
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	a8 = base.B2i32(bM == 3)
aO:
	if a8 != 0 {
		goto c
	}
	ae = -212
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(ae)+uint32(_consts[48])))
	if af == ag {
		goto aQ
	}
	if af == 0 {
		goto aR
	}
	if ag == 0 {
		goto aS
	}
	ah = af
	ai = ag
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if a9 != bN {
		goto aU
	}
	ba = 1
	if a9 != 0 {
		ah = ah + ba
		ai = ai + ba
		goto aT
	}
	f = 1
g:
	if f != 0 {
		goto c
	}
	bb = ae + 4
	if bb != 0 {
		ae = bb
		goto aP
	}
	goto b
ar:
	c = w
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 8 {
		goto aM
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if a3 != 0 {
		c = a3
		goto aV
	}
	goto as
at:
	bK = *(*int32)(unsafe.Add(b, uint32(a4)+40))
	if bK != 0 {
		goto c
	}
	goto au
aw:
	e = 1
	goto f
ax:
	e = 0
	goto f
ay:
	e = 0
	goto f
aA:
	e = 0
	goto f
aN:
	a8 = 0
	goto aO
aQ:
	f = 1
	goto g
aR:
	f = 0
	goto g
aS:
	f = 0
	goto g
aU:
	f = 0
	goto g
}
func Fn6015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, c, B, e, g, ad, C, q, h, ae, D, E, r, F, s, G int32
	var H, t, u, af, ag, ah, v, ai, I, aj, ak, al, am, an, ao, f int32
	var ap, k, aq, J, ar, as, at, au, w, av, aw, x, ax, K, ay, l int32
	var az, aA, aB, aC, aD, aE, L, aF, aG, aH, i, N, O, aI, aJ, y int32
	var P, aK, Q, aL, aM, R, n, S, aN, aO, aP, aQ, T, aR, aS, aT int32
	var aU, U, aV, aW, z, V, A, W, aX, aY, X, aZ, Y, a0, j, a1 int32
	var Z, a2, a3, a4, a5, a6, aa, a7, a8, o, p, a9, ba, bb, bc, d int32
	var bd, be, bf, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = l1
	B = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = B
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e == B {
		goto n
	}
	g = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	C = ad - 9
	if base.B2i32(23 < uint32(C))|base.B2i32(int32(1)<<(uint(C)%32)&8388627 == 0) != 0 {
		goto p
	}
	g = g + 1
	goto o
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return ab
m:
	ab = -1
	goto d
b:
	bd = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	be = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	bf = *(*int32)(unsafe.Add(b, uint32(bd+be<<2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = bf
	ab = d
	goto d
e:
	p = 0
	m.StepsLeft = a - 1
	Fn5870(m, l0, 1851, p, K, 8574847, o, p, p, p)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
f:
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = bc
	goto b
g:
	m.StepsLeft = a - 1
	a7 = Fn5088(m, aa, 8979373)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = a7
	goto e
h:
	W = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = W
	m.StepsLeft = a - 1
	Fn5880(m, c+12, l0, W)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	X = Fn5088(m, aY, 8582892)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	m.StepsLeft = a - 1
	Y = Fn5088(m, X, 9053335)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	j = 0
	m.StepsLeft = a - 1
	Fn5871(m, l0, 2, 1852, j, j, Y, V, j, j, j)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Z != 0 {
		goto r
	}
s:
	if A != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = a6
	goto b
i:
	V = z
	A = z
	goto h
j:
	m.StepsLeft = a - 1
	aV = Fn5088(m, U, 8979373)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
	goto i
k:
	if u != -1 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn5868(m, l0, 8583113, 8993264)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = -1
	goto b
n:
	u = -1
	goto k
p:
	q = 1
	m.StepsLeft = a - 1
	h = Fn6115(m, g, -1, q)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(h == 0)|base.B2i32(g == h) != 0 {
		t = q
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ae == 58 {
		goto w
	}
	F = h
x:
	s = F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	H = G - 9
	if base.B2i32(23 < uint32(H))|base.B2i32(int32(1)<<(uint(H)%32)&8388627 == 0) != 0 {
		goto z
	}
	s = s + 1
	goto y
c:
	u = t
	goto k
w:
	D = 1
	E = h + D
	m.StepsLeft = a - 1
	r = Fn6115(m, E, -1, D)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(r == 0)|base.B2i32(E == r) != 0 {
		t = q
		goto c
	}
	F = r
	goto x
z:
	t = base.B2i32(G&255 != 0)
	goto c
v:
	if 0 < u {
		goto A
	}
	m.StepsLeft = a - 1
	v = Fn5431(m, e, c+8)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if v == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	al = Fn5554(m, I, v, -1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = al
C:
	ap = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	k = Fn5873(m, l0, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if J == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	m.T0[ar].(func(*base.Module, int32))(m, J)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	at = Fn6031(m, 21)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn5870(m, l0, 1824, 0, at, 8688109, e, w, w, w)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 2
	goto b
A:
	m.StepsLeft = a - 1
	af = Fn6031(m, 21)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5876(m, l0, 1824, 0, e, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		d = 1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
B:
	m.StepsLeft = a - 1
	aj = Fn5554(m, I, e, -1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto C
l:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	x = Fn5915(m, aw, f, k)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	if x == 0 {
		goto D
	}
	i = 0
	if l3 == i {
		d = i
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	if N&2048 == 0 {
		goto E
	}
F:
	y = 2
G:
	P = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	if N&4096 == 0 {
		goto H
	}
I:
	Q = y | 1
J:
	m.StepsLeft = a - 1
	aL = Fn6004(m, l0, x, P, Q)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = i
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = *(*int32)(unsafe.Add(b, uint32(R)+8))
	S = *(*int32)(unsafe.Add(b, uint32(R)+112))
	if S == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aN = Fn5074(m, 8389517)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn5088(m, aN, S)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn5088(m, aP, 8389348)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if n == 0 {
		U = T
		goto j
	}
	m.StepsLeft = a - 1
	aS = Fn5088(m, T, n)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = aS
	goto i
D:
	m.StepsLeft = a - 1
	K = Fn6031(m, 21)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	aB = Fn5074(m, 8389517)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn5088(m, aB, k)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5088(m, aD, 8389348)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f == 0 {
		aa = L
		goto g
	}
	m.StepsLeft = a - 1
	aG = Fn5088(m, L, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = aG
	goto e
L:
	if f == 0 {
		goto M
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5870(m, l0, 1851, l, K, 8574847, f, l, l, l)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = aA
	goto b
M:
	aa = 0
	goto g
E:
	O = 0
	aI = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+50)))
	if aJ&4 == O {
		y = O
		goto G
	}
	goto F
H:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(P)+50)))
	if aK&8 == 0 {
		Q = y
		goto J
	}
	goto I
K:
	if n != 0 {
		V = n
		A = i
		goto h
	}
	U = i
	goto j
r:
	a2 = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, Z)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto s
t:
	a4 = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto u
q:
	ba = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, aP, r, aQ, aR, F, aS, ae, aT, af, ag, aU, ah, l, v, ai int32
	var aj, ak, w, G, H, aV, al, aW, aX, I, aY, aZ, i, s, J, am int32
	var K, L, an, ao, ap, N, O, c, t, P, aq, x, n, ar, as, a0 int32
	var a1, e, at, a2, a3, a4, a5, au, Q, R, a6, av, aw, ax, f, d int32
	var ay, S, j, a7, y, a8, az, o, k, z, aA, aB, aC, A, T, U int32
	var a9, aD, ba, V, W, bb, p, bc, bd, B, aE, C, aF, aG, aH, D int32
	var X, Y, be, aI, bf, Z, aa, aJ, aK, ab, bg, E, bh, bi, u, bj int32
	var bk, ac, aL, aM, aN, aO, ad, g, bl, q int32
	_, _, _, _ = aW, ba, bc, bf
	h = 0
	aP = m.G0
	r = aP - 48
	m.G0 = r
	if base.B2i32(l0 == h)|base.B2i32(l1 <= h) == h {
		goto n
	}
o:
	if l2 == 0 {
		q = h
		goto c
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if aR == 0 {
		q = h
		goto c
	}
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	F = Fn6581(m, l2)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ae = Fn6571(m, F)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ae != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	ag = Fn6571(m, F)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(ag)))
	if ah == 0 {
		goto d
	}
	l = ah
r:
	if l0 != 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	aX = Fn23713(m, l)
	b = m.M
	a = m.StepsLeft
	q = aX
c:
	m.G0 = r + 48
	m.StepsLeft = a
	return q
n:
	aQ = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aQ)
	goto o
d:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if 586 < I {
		goto u
	}
	if I <= 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	i = l0
	s = l1
	J = 0
	am = I
	K = aZ
	L = h
	an = h
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = am - 1
	ap = 0
	N = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	if base.B2i32(ao == ap)&base.B2i32(N < ap) != 0 {
		g = J
		goto b
	}
	O = 0
	c = J
	t = ao
	P = O
	aq = N
	x = K + 1
	n = O
	ar = base.B2i32(O <= N)
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = aq & 127
	if n != 0 {
		goto y
	}
	e = P | as
z:
	if ar == 0 {
		goto A
	}
	if an == 0 {
		goto B
	}
	f = i
	d = s
	ay = e
	S = L
C:
	if n != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = ay
	p = r + 16
	m.StepsLeft = a - 1
	bc = Fn6360(m, p, 26, 8417948, r)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn23713(m, p)
	b = m.M
	a = m.StepsLeft
	aE = 0
	if base.B2i32(f == aE)|base.B2i32(d <= aE) != 0 {
		Z = f
		aa = d
		goto e
	}
	if 2 <= uint32(d) {
		goto E
	}
	if d == 0 {
		aI = p
		goto F
	}
	X = f
	Y = p
f:
	be = 0
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(be)
	aI = Y
F:
	m.StepsLeft = a - 1
	bf = Fn23713(m, aI)
	b = m.M
	a = m.StepsLeft
	if d < B {
		goto G
	}
	Z = f + B
	aa = d - B
e:
	aJ = Z
	aK = aa
	ab = B + S
H:
	if 0 < t {
		i = aJ
		s = aK
		J = c
		am = t
		K = x
		L = ab
		an = 1
		goto w
	}
	m.StepsLeft = a - 1
	Fn6511(m, c)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg == 0 {
		q = ab
		goto c
	}
a:
	m.StepsLeft = a
	return 0
p:
	af = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	if af != 0 {
		l = af
		goto r
	}
	goto q
s:
	if 2 <= uint32(l1) {
		goto I
	}
	if l1 == 0 {
		al = l
		goto J
	}
	G = l0
	H = l
g:
	aV = 0
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(aV)
	al = H
J:
	m.StepsLeft = a - 1
	aW = Fn23713(m, al)
	b = m.M
	a = m.StepsLeft
	goto t
I:
	v = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = l0 + v
	aj = l + v
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ak == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(b, uint32(ai))) = uint8(ak)
	w = v + 1
	if l1-1 != w {
		v = w
		goto K
	}
	G = l0 + w
	H = l + w
	goto g
L:
	G = ai
	H = aj
	goto g
b:
	m.StepsLeft = a - 1
	Fn6511(m, g)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	q = -1
	goto c
u:
	g = 0
	goto b
v:
	m.StepsLeft = a - 1
	Fn6511(m, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = h
	goto c
M:
	g = ac
	goto b
y:
	m.StepsLeft = a - 1
	a0 = Fn6490(m, c, as)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		e = P
		goto z
	}
	g = c
	goto b
h:
	aN = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	aO = base.B2i32(0 <= aN)
	ad = 1
	if aO|base.B2i32(t != ad) != 0 {
		c = ac
		t = t - ad
		P = aL
		aq = aN
		x = x + ad
		n = aM
		ar = aO
		goto x
	}
	goto M
i:
	m.StepsLeft = a - 1
	bj = Fn6469(m, u, u, 7)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		g = u
		goto b
	}
	ac = u
	aL = e
	aM = 1
	goto h
j:
	m.StepsLeft = a - 1
	bh = Fn6518(m, E, e)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		g = E
		goto b
	}
	u = E
	goto i
A:
	if n|base.B2i32(uint32(e) < 33554432) == 0 {
		goto N
	}
	if n != 0 {
		u = c
		goto i
	}
	ac = c
	aL = e << 7
	aM = 0
	goto h
N:
	if c != 0 {
		E = c
		goto j
	}
	m.StepsLeft = a - 1
	at = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if at != 0 {
		E = at
		goto j
	}
	g = 0
	goto b
B:
	if 80 <= uint32(e) {
		goto O
	}
	a5 = base.B2i32(39 < uint32(e))
	if 39 < uint32(e) {
		goto P
	}
	au = 0
Q:
	Q = au + e
	R = a5 | 48
k:
	if base.B2i32(i == 0)|base.B2i32(s < 2) != 0 {
		goto R
	}
	a6 = 0
	*(*uint8)(unsafe.Add(b, uint32(i)+1)) = uint8(a6)
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(R)
	av = 1
	aw = s - av
	ax = i + av
S:
	f = ax
	d = aw
	ay = Q
	S = L + 1
	goto C
O:
	if n == 0 {
		Q = e - 80
		R = 50
		goto k
	}
	m.StepsLeft = a - 1
	a3 = Fn6491(m, c, 80)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		Q = e
		R = 50
		goto k
	}
	g = c
	goto b
P:
	au = -40
	goto Q
R:
	aw = s
	ax = i
	goto S
D:
	m.StepsLeft = a - 1
	j = Fn6564(m, c)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if j == 0 {
		g = c
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn23713(m, j)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto T
	}
	if 2 <= d {
		goto U
	}
	o = f
	k = d
V:
	if 2 <= uint32(k) {
		goto W
	}
	if k == 0 {
		aD = j
		goto X
	}
	T = o
	U = j
l:
	a9 = 0
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(a9)
	aD = U
X:
	m.StepsLeft = a - 1
	ba = Fn23713(m, aD)
	b = m.M
	a = m.StepsLeft
	if k < y {
		goto Y
	}
	V = o + y
	W = k - y
m:
	m.StepsLeft = a - 1
	Fn11758(m, j, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aJ = V
	aK = W
	ab = y + S + 1
	goto H
T:
	V = 0
	W = d
	goto m
U:
	a8 = 46
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(a8)
	az = 1
	o = f + az
	k = d - az
	goto V
W:
	z = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = o + z
	aB = j + z
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if aC == 0 {
		goto aa
	}
	*(*uint8)(unsafe.Add(b, uint32(aA))) = uint8(aC)
	A = z + 1
	if k-1 != A {
		z = A
		goto Z
	}
	T = o + A
	U = j + A
	goto l
aa:
	T = aA
	U = aB
	goto l
Y:
	V = o + k
	W = 0
	goto m
E:
	C = 0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = f + C
	aG = p + C
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if aH == 0 {
		goto ac
	}
	*(*uint8)(unsafe.Add(b, uint32(aF))) = uint8(aH)
	D = C + 1
	if d-1 != D {
		C = D
		goto ab
	}
	X = f + D
	Y = p + D
	goto f
ac:
	X = aF
	Y = aG
	goto f
G:
	Z = f + d
	aa = 0
	goto e
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, ac, c, d, g, F, ad, r, h, G, ae, f, i, s, l, t int32
	var H, n, I, af, u, J, ag, v, K, L, ah, w, N, ai, x, y int32
	var O, aj, P, ak, al, Q, z, e, j, R, S, T, am, A, U, an int32
	var B, V, W, ao, o, X, ap, p, q, Y, Z, aa, C, ab, D, aq int32
	var ar, as, k int32
	E = 0
	if l0 == E {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ac&2 == 0 {
		goto c
	}
	c = 10811360
g:
	if l3 <= 0 {
		goto h
	}
	d = l3
	g = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if F < 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F+c))))
	if ad != 224 {
		goto d
	}
	r = 1
	if r < d {
		d = d - r
		g = g + r
		goto i
	}
	m.StepsLeft = b
	return 0
c:
	c = 10811488
	goto g
a:
	m.StepsLeft = b
	return k
b:
	s = -1
	if f&3 != 0 {
		k = s
		goto a
	}
	if f == 0 {
		goto j
	}
	if 5 <= f {
		goto k
	}
	e = l1
	j = i
	R = 3
l:
	S = 255
	T = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= T {
		goto m
	}
	A = S
n:
	U = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= U {
		goto o
	}
	B = S
p:
	V = 255
	W = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= W {
		goto q
	}
	o = V
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if 0 <= X {
		goto s
	}
	p = V
t:
	if base.I32_extend8_s(A|B|o|p) < 0 {
		k = s
		goto a
	}
	q = 255
	Y = B&q<<12 | A&q<<18
	Z = o << 6 & 16320
	aa = Y | Z
	C = int32(uint32(Y) >> 16)
	ab = 61
	if l4 == -1 {
		goto u
	}
	D = l4
v:
	switch D - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	ar = p | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	as = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(as)
e:
	k = R - D
	goto a
h:
	f = l3
	i = l2
	goto b
d:
	if uint32(d) < 4 {
		goto y
	}
	h = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l2+l3-1+h))))
	if G < 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G+c))))
	if ae&236 != 224 {
		goto f
	}
	if 4 < d+h {
		h = h - 1
		goto z
	}
	k = -1
	goto a
y:
	f = d
	i = g
	goto b
A:
	f = d + h
	i = g
	goto b
f:
	goto A
j:
	m.StepsLeft = b
	return 0
k:
	l = 0
	t = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 255
	n = i + t
	I = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= I {
		goto C
	}
	u = H
D:
	J = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if 0 <= J {
		goto E
	}
	v = H
F:
	K = 255
	L = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if 0 <= L {
		goto G
	}
	w = K
H:
	N = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	if 0 <= N {
		goto I
	}
	x = K
J:
	if base.I32_extend8_s(u|v|w|x) < 0 {
		k = s
		goto a
	}
	y = l + l1
	O = w << 6
	aj = x | O
	*(*uint8)(unsafe.Add(a, uint32(y+2))) = uint8(aj)
	P = v << 12
	ak = int32(uint32(P|O&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(ak)
	al = int32(uint32(P&983040|u<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(al)
	Q = l + 3
	z = t + 4
	if z < f-4 {
		l = Q
		t = z
		goto B
	}
	e = Q + l1
	j = i + z
	R = l + 6
	goto l
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I+c))))
	u = af
	goto D
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
	v = ag
	goto F
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	w = ah
	goto H
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	x = ai
	goto J
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(T+c))))
	A = am
	goto n
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(U+c))))
	B = an
	goto p
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+W))))
	o = ao
	goto r
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X+c))))
	p = ap
	goto t
w:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	aq = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
	goto e
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	goto e
u:
	D = base.B2i32(p&q == ab) + base.B2i32(o&q == ab)
	goto v
}
func Fn7235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, x, y, z, f, A, B, C, g, c, D, h, E, i, j int32
	var k, F, G, H, I, J, K, L, l, N, n, o, O, P, Q, R int32
	var S, T, U, d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, p, ar, as, q, at, au int32
	var r, s, av, aw, ax, ay, az, aA, aB, aC, aD, t, aE, aF, aG, u int32
	var v, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = w
g:
	m.StepsLeft = b - 1
	x = Fn8852(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn8859(m, x, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = C
i:
	m.StepsLeft = b - 1
	c = Fn11755(m, 64, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	m.StepsLeft = b - 1
	h = Fn6757(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	l = Fn6362(m, g, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if l == 0 {
		goto k
	}
	d = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	switch V {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
	case 10:
		goto t
	case 11:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	}
b:
	d = d + 8
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b
	return c
c:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	aP = aO | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(aP)
	m.StepsLeft = b
	return 0
f:
	e = 0
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	g = 0
	goto i
j:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i - j
	if j < i {
		goto c
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11758(m, k, 9059171, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6283(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11509(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n - o
	if o < n {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11758(m, O, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6283(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11509(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
m:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(aq == p) != base.B2i32(ar == p) {
		goto x
	}
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if au != 0 {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r - s
	if r <= s {
		goto B
	}
e:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8607112)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11752(m, 59, 786696, t, t)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto b
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	goto b
u:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	goto b
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = af
	goto b
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	goto b
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto b
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	goto b
z:
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aF = Fn11512(m, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u - v
	if v < u {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11758(m, aH, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6283(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11509(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
x:
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	q = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(as == q)^base.B2i32(at == q) != 0 {
		goto A
	}
	goto y
B:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11758(m, av, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6283(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11509(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, aw, bJ, bK, bL, bM, ax, bN, q, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, ay, b1, b2, b3, b4, az, b5, d, b6, e int32
	var b7, r, aA, b8, c, n, B, C, D, b9, aB, ca, E, s, aC, aD int32
	var aE, F, aF, aG, G, H, aH, aI, I, J, aJ, K, L, aK, N, O int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, cb, P, aT, aU, Q, aV, R, S int32
	var aW, T, U, aX, V, W, aY, aZ, h, cc, cd, i, ce, cf, cg, ch int32
	var X, a0, ci, cj, ck, cl, cm, cn, Y, co, g, cp, t, Z, cq, u int32
	var aa, a1, a2, v, ab, a3, cr, w, a4, cs, x, ac, a5, a6, a7, ct int32
	var y, o, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ad int32
	var a8, cH, cI, cJ, ae, af, cK, a9, cL, j, f, ba, cM, bb, cN, bc int32
	var cO, bd, cP, be, cQ, bf, bg, p, k, bh, cR, bi, bj, cS, bk, ag int32
	var cT, bl, bm, bn, cU, bo, ah, bp, bq, ai, cV, br, bs, bt, cW, bu int32
	var bv, bw, cX, bx, cY, cZ, c0, c1, c2, c3, c4, by, l, c5, c6, aj int32
	var c7, c8, c9, da, db, dc, dd, de, bz, bA, df, bB, ak, dg, z, al int32
	var A, am, bC, an, bD, dh, di, ao, ap, bE, aq, dj, dk, ar, dl, dm int32
	var bF, bG, as, at, dn, do, bH, dp, dq, dr, au, bI, ds, dt, du int32
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == av {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bJ == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bK != 0 {
		goto p
	}
f:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8555501)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn11752(m, 10, 101, ax, ax)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bO == 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if bU != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if bW != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if base.B2i32(bY != 0) == 0 {
		goto q
	}
c:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8555501)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn11752(m, 10, 112, ay, ay)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b2 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	d = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(e == r) != 0 {
		at = r
		goto g
	}
	if l1 == 0 {
		goto s
	}
	c = l1
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = C - 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b9&4 != 0 {
		goto u
	}
	if C == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(cb+D<<2)))
	aT = 0
	aU = 16
	Q = int32(uint32(P) >> (uint(aU) % 32))
	if Q != 0 {
		goto w
	}
	aV = aT
x:
	if Q != 0 {
		goto y
	}
	R = P
z:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto A
	}
	aW = 0
B:
	if S != 0 {
		goto C
	}
	T = R
D:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto E
	}
	aX = 0
F:
	if U != 0 {
		goto G
	}
	V = T
H:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto I
	}
	aY = 0
J:
	if W != 0 {
		goto K
	}
	aZ = V
L:
	h = D<<5 | base.B2i32(P != aT) | aV | aW | aX | aY + base.B2i32(1 < uint32(aZ))
h:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if h < 128 {
		goto b
	}
	i = cd + 2
	m.StepsLeft = b - 1
	ce = Fn6515(m, d, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cg = Fn6515(m, e, i)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l4 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cm = Fn6922(m, d, X, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto b
	}
i:
	Y = 0
	co = m.G0
	g = co - 16
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp != 0 {
		o = Y
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		o = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cq == Y {
		goto O
	}
	u = 0
P:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u ^ -1
	aa = u & 1
	if t < 2 {
		o = aa
		goto d
	}
	if t != 2 {
		goto Q
	}
	a6 = aa
	a7 = 1
R:
	ct = *(*int32)(unsafe.Add(a, uint32(Z+a7<<2)))
	if ct != 0 {
		goto S
	}
	y = -1
T:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y ^ -1
	o = y & a6
d:
	if o != 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu | 4
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cv | 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cw&1 != 0 {
		goto U
	}
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cC = Fn6474(m, e, d, cB)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cF = Fn6474(m, d, e, cE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto b
	}
	ad = 0
	if h < ad {
		ae = ad
		goto j
	}
	a8 = int32(uint32(h) >> 5)
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cH <= a8 {
		ae = ad
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+a8<<2)))
	ae = int32(uint32(cJ)>>(uint(h)%32)) & 1
j:
	af = 0
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G0
	j = cL - 16
	if ae != 0 {
		goto W
	}
	f = af
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ba = f & (a9 ^ cK)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9 ^ ba
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cM ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bc = f & (bb ^ cN)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb ^ bc
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cO ^ bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	be = f & (bd ^ cP) & 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd ^ be
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cQ ^ be
	if i <= 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 1 {
		goto Y
	}
	bp = af
Z:
	bq = bp << 2
	ai = bf + bq
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	br = bq + bg
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bt = f & (bs ^ cV)
	*(*int32)(unsafe.Add(a, uint32(br))) = bs ^ bt
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW ^ bt
k:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	if bx != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	c0 = Fn6927(m, q, bw, d, bv, c, bu)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto b
	}
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c3 = Fn6473(m, 0, q, q, c2, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	l = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if l == 0 {
		as = 0
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c8 = Fn6518(m, l, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	da = Fn6477(m, aj, by, l)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dc = Fn6927(m, l, d, aj, by, c, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		bz = l
		goto ad
	}
e:
	m.StepsLeft = b - 1
	Fn6511(m, l)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bz = 0
ad:
	if c != 0 {
		goto ae
	}
l:
	as = bz
ac:
	if as != 0 {
		goto af
	}
b:
	at = c
g:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8555501)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn11752(m, 10, 524291, bH, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	au = at
	bI = av
ag:
	if l1 != au {
		goto ah
	}
m:
	m.StepsLeft = b - 1
	Fn6509(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b
	return bI
r:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8555501)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = b - 1
	Fn11752(m, 10, 111, az, az)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
af:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6509(m, dq)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	au = c
	bI = 1
	goto ag
s:
	m.StepsLeft = b - 1
	aA = Fn6440(m, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aA == 0 {
		at = r
		goto g
	}
	c = aA
	goto t
u:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < aB {
		goto ai
	}
	aR = B
aj:
	if C != 0 {
		goto ak
	}
	aS = 0
al:
	h = aS
	goto h
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	E = ca
	s = D
	aC = B
	aD = aB
	aE = B
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto an
	}
	F = -1
ao:
	aF = 0
	aG = 16
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = int32(uint32(G) >> (uint(aG) % 32))
	if H != 0 {
		goto ap
	}
	aH = aF
aq:
	aI = 0
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto at
	}
	aJ = aI
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto ax
	}
	aK = 0
ay:
	if L != 0 {
		goto az
	}
	N = K
aA:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto aB
	}
	aL = 0
aC:
	if O != 0 {
		goto aD
	}
	aM = N
aE:
	if s != 0 {
		goto aF
	}
	aN = aH | base.B2i32(G != aI) | aJ | aK | aL + base.B2i32(1 < uint32(aM))
aG:
	aO = (F^-1)&32 + aC + aN
	aP = 1
	aQ = aD - aP
	if aQ != 0 {
		E = E + 4
		s = s - aP
		aC = aO
		aD = aQ
		aE = F
		goto am
	}
	aR = aO
	goto aj
an:
	F = aE
	goto ao
ap:
	aH = aG
	goto aq
ar:
	I = H
	goto as
at:
	aJ = 8
	goto au
av:
	K = J
	goto aw
ax:
	aK = 4
	goto ay
az:
	N = L
	goto aA
aB:
	aL = 2
	goto aC
aD:
	aM = O
	goto aE
aF:
	aN = aF
	goto aG
ak:
	aS = aR
	goto al
v:
	h = 0
	goto h
w:
	aV = aU
	goto x
y:
	R = Q
	goto z
A:
	aW = 8
	goto B
C:
	T = S
	goto D
E:
	aX = 4
	goto F
G:
	V = U
	goto H
I:
	aY = 2
	goto J
K:
	aZ = W
	goto L
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(l6 != 1) == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	ck = Fn6923(m, d, X, a0, l4, l5, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto i
	}
	goto b
aH:
	m.StepsLeft = b - 1
	ci = Fn7034(m, d, X, a0, l4, l5, l7, l8, l9)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto i
	}
	goto b
O:
	u = -1
	goto P
Q:
	a1 = 1
	a2 = t - a1
	v = Z + 8
	ab = 0
	a3 = aa
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v-4)))
	if cr != 0 {
		goto aJ
	}
	w = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w ^ a4
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if cs != 0 {
		goto aL
	}
	x = a4
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x ^ -1
	ac = x & (a3 & w)
	a5 = ab + 2
	if a2&-2 != a5 {
		v = v + 8
		ab = a5
		a3 = ac
		goto aI
	}
	if a2&a1 == 0 {
		o = ac
		goto d
	}
	a6 = ac
	a7 = ab + 3
	goto R
aJ:
	w = 0
	goto aK
aL:
	x = 0
	goto aM
S:
	y = 0
	goto T
U:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cz = Fn6506(m, l0+76, cx, cy, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	goto V
W:
	f = -1
	goto X
Y:
	p = bg
	k = bf
	bh = af
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bj = f & (bi ^ cR)
	*(*int32)(unsafe.Add(a, uint32(p))) = bi ^ bj
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cS ^ bj
	bk = 4
	ag = k + bk
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	bl = p + bk
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bn = f & (bm ^ cT)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm ^ bn
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU ^ bn
	bo = 8
	ah = bh + 2
	if i&2147483646 != ah {
		p = p + bo
		k = k + bo
		bh = ah
		goto aN
	}
	if i&1 == 0 {
		goto k
	}
	bp = ah
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[bx].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, q, bw, d, bv, c, bu)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto ab
	}
	goto b
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bA != 0 {
		goto aO
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = df - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(dg+bB<<2)))
	if uint32(ak) <= uint32(z) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak - z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al - A
	am = 1
	bC = (al - am) & 15
	if A&am == 0 {
		ao = A
		ap = bC
		goto o
	}
	an = 1
	bD = A - an
	if al&15 != an {
		ao = bD
		ap = bC - an
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	ao = bD
	ap = 15
o:
	if ak == z+am {
		goto n
	}
	bE = ao
	aq = ap
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto aQ
	}
	ar = aq - 1
aR:
	if ar != 0 {
		goto aS
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dm
	bF = 15
aT:
	bG = bE - 2
	if bG != 0 {
		bE = bG
		aq = bF
		goto aP
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	goto l
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA - 1
	goto l
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	ar = 15
	goto aR
aS:
	bF = ar - 1
	goto aT
ah:
	m.StepsLeft = b - 1
	Fn6444(m, au)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, d, o, x, R, S, T, j, U, y, V, W, z, X, Y, A int32
	var Z, B, aa, t, u, ab, f, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var C, al, D, am, E, an, c, ao, ap, k, aq, ar, v, F, as, at int32
	var au, av, aw, g, ax, ay, az, G, aA, aB, aC, aD, H, aE, aF, I int32
	var J, aG, aH, K, aI, aJ, w, aK, aL, aM, L, p, aN, aO, N, h int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, a2, a3 int32
	var O, a4, P, a5, l, n, a6, a7, q, r, s, a8, a9, e int32
	_, _, _, _, _ = aq, aK, aT, a1, a6
	Q = m.G0
	d = Q - 80
	m.G0 = d
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto i
	}
	j = x
j:
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	if U == 0 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if W != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn6432(m, 3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = z
	if z != 0 {
		goto e
	}
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, A, 8412506)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524299, B, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = A
b:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
i:
	m.StepsLeft = a - 1
	R = Fn7432(m, l0, l0, l8, l9)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = T
	goto j
a:
	m.StepsLeft = a
	return 0
n:
	e = 0
	goto b
e:
	t = 0
	m.StepsLeft = a - 1
	u = Fn6671(m, l0, l1, l2, 45643428, l4, l5, l6, l7, t, t, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u <= 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == C {
		goto p
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8243(m, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	aq = Fn6322(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = 0
	F = c + 8
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	at = *(*int32)(unsafe.Add(b, uint32(as)))
	m.StepsLeft = a - 1
	au = Fn6581(m, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if aw&1 != 0 {
		goto q
	}
	I = 0
r:
	w = I
f:
	switch w + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		l = v
		n = k
	}
c:
	m.StepsLeft = a - 1
	a6 = Fn6323(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = l
	r = n
	s = 1
d:
	m.StepsLeft = a - 1
	Fn7402(m, r)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, q, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = s
	goto b
k:
	m.StepsLeft = a - 1
	y = Fn6600(m, 45663472)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = y
	if y == 0 {
		goto m
	}
	goto l
o:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		e = u
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn8040(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn6430(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn8243(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn11758(m, ai, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	e = u
	goto b
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, D, 8412506)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 786691, E, E)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = D
	goto b
t:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if aM&1 != 0 {
		l = v
		n = k
		goto c
	}
	L = C - o
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = L
	if l5 != 0 {
		goto u
	}
	N = o
	h = 0
v:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = N
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)))
	m.StepsLeft = a - 1
	aR = Fn6580(m, d+16, 50, aQ, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	i = Fn7411(m, F, 8845410, 8565878, d+16, 134, aV, aW)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if i == 0 {
		l = h
		n = i
		goto c
	}
	m.StepsLeft = a - 1
	aY = Fn7384(m, i, d+76, d+12)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		l = h
		n = i
		goto c
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if a0 == 0 {
		l = h
		n = i
		goto c
	}
	m.StepsLeft = a - 1
	a1 = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, O, 8412506)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 110, P, P)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = h
	r = i
	s = O
	goto d
s:
	m.StepsLeft = a - 1
	aK = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = v
	r = k
	s = -1
	goto d
g:
	m.StepsLeft = a - 1
	Fn8243(m, g)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = 0
	goto f
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723959)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, J, K, K)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = a - 1
	g = Fn8239(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	aB = Fn8240(m, g, au)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(b, uint32(g)+8))
	H = *(*int32)(unsafe.Add(b, uint32(aD)+20))
	if H == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aE = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(F))) = g
	I = 1
	goto r
x:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723959)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524294, G, G)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = -1
	goto f
y:
	J = 111
	goto h
z:
	J = 124
	goto h
A:
	e = 0
	goto b
u:
	m.StepsLeft = a - 1
	p = Fn6310(m, o, L)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if p == 0 {
		goto A
	}
	aO = 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aO)
	N = p
	h = p
	goto v
w:
	m.StepsLeft = a - 1
	aT = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	q = h
	r = k
	s = 0
	goto d
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, c, F, u, i, d, G, H, I, e, o, p, J, K, L int32
	var n, N, O, P, Q, h, R, S, j, v, T, U, q, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, f, au, w, k, r, av, aw, ax, g, ay int32
	var az, aA, x, aB, aC, aD, y, aE, aF, aG, aH, s, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, z, aU, A, B, C, aV, D, l int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, R, V, X, Z, ab, ad, af, ah, aj, al, ap, ar, ay, aG
	_, _ = aM, aS
	t = 0
	E = m.G0
	c = E - 96
	m.G0 = c
	if l1 == t {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = F
k:
	if u <= 0 {
		l = 1
		goto c
	}
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(i < d) != 0 {
		e = d
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= i {
		e = 0
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	e = I
f:
	if e == 0 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		h = d
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		h = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J < 2 {
		h = d
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	n = K | L<<8
	switch n - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		h = n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9059171
	m.StepsLeft = b - 1
	R = Fn6354(m, l2, 8419223, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = h
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T < 3 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	switch q - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto s
	case 63:
		goto t
	case 64:
		goto u
	case 65:
		goto v
	default:
	}
	if q == 128 {
		goto w
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	m.StepsLeft = b - 1
	aj = Fn6354(m, l2, 8968865, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	switch ao {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
e:
	B = 1
	C = i + B
	if l1 == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = aV
A:
	if C < D {
		i = C
		goto l
	}
	l = B
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return l
j:
	u = -1
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9059171
	m.StepsLeft = b - 1
	P = Fn6354(m, l2, 8920519, c+80)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9059171
	m.StepsLeft = b - 1
	N = Fn6354(m, l2, 8930382, c - -64)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		j = n
		goto g
	}
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	al = Fn6342(m, l2, 8979181)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	ah = Fn6342(m, l2, 8977414)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	af = Fn6342(m, l2, 8978402)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	ad = Fn6342(m, l2, 8973055)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	ab = Fn6342(m, l2, 8978410)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Z = Fn6342(m, l2, 8969038)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	X = Fn6342(m, l2, 8969059)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	V = Fn6342(m, l2, 8969072)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	ar = Fn6342(m, l2, 9050670)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if f == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	w = au
C:
	if w <= 0 {
		goto e
	}
	k = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(f == r)|base.B2i32(k < r) != 0 {
		g = r
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= k {
		g = 0
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+k<<2)))
	g = ax
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3 + 2
	m.StepsLeft = b - 1
	ay = Fn6354(m, l2, 8511513, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	switch aA {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
i:
	z = k + 1
	if f == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aU
H:
	if z < A {
		k = z
		goto D
	}
	goto e
x:
	m.StepsLeft = b - 1
	ap = Fn6342(m, l2, 9023615)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
B:
	w = -1
	goto C
F:
	s = 0
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	aK = Fn7547(m, l2, j, s, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn6342(m, l2, 8966645)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	aQ = Fn7547(m, l2, j, 255, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aS = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
E:
	x = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aC = Fn7547(m, l2, j, x, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		l = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE<<3 - aF&7
	m.StepsLeft = b - 1
	aG = Fn6354(m, l2, 9040146, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
G:
	A = -1
	goto H
z:
	D = -1
	goto A
}
func Fn7547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, C, b, d, D, E, F, G, H, i, I, J, K, L, k, N int32
	var O, P, Q, R, S, l, n, o, p, q, r, T, U, V, W, X int32
	var Y, Z, aa, s, t, u, v, w, x, y, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, e, h, z, A, ar, as int32
	var at, au, j, B, av, aw, ax, ay, az, aA, f int32
	_, _, _, _, _, _, _, _ = F, K, P, X, at, av, ax, az
	g = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < g {
		f = g
		goto c
	}
	switch l1 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9059171
	m.StepsLeft = c - 1
	F = Fn6354(m, l0, 8413429, b+32)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H < 2 {
		goto d
	}
	i = 1
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8913361
	m.StepsLeft = c - 1
	K = Fn6354(m, l0, 8413429, b+16)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = i + 1
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < N {
		i = k
		goto j
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 7
	m.StepsLeft = c - 1
	P = Fn6354(m, l0, 8809372, b)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	f = 1
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return f
i:
	if 16 < uint32(d) {
		f = g
		goto c
	}
	if d == 0 {
		goto f
	}
	if d != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = aa & 7
	if s == 0 {
		goto f
	}
	t = b + d + 79
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = 8 - s
	if l2 != 0 {
		goto m
	}
	w = u & (int32(-256) >> (uint(v) % 32))
n:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(w)
f:
	x = 16
	y = x - d
	if y != 0 {
		goto o
	}
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if ab|ac != 0 {
		e = x
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if ad|ae != 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+90)))
	if af|ag != 0 {
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ah|ai != 0 {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if aj|ak != 0 {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if al|am != 0 {
		goto u
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	if an|ao != 0 {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ap|aq == 0 {
		goto w
	}
	e = 2
b:
	h = 0
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) < 14 {
		goto y
	}
	z = 9059171
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = b + 80 + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar<<8 | as
	m.StepsLeft = c - 1
	at = Fn6354(m, l0, 8511524, b - -64)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = h + 2
	if uint32(j) < uint32(e) {
		h = j
		goto x
	}
	B = 1
	if 13 < uint32(j-2) {
		f = B
		goto c
	}
	m.StepsLeft = c - 1
	av = Fn6342(m, l0, 8913361)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = B
	goto c
h:
	if 4 < uint32(d) {
		f = g
		goto c
	}
	if d == 0 {
		goto g
	}
	if d != 0 {
		goto A
	}
B:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l = S & 7
	if l == 0 {
		goto g
	}
	n = b + d + 79
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = 8 - l
	if l2 != 0 {
		goto C
	}
	q = o & (int32(-256) >> (uint(p) % 32))
D:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(q)
g:
	r = 4 - d
	if r != 0 {
		goto E
	}
F:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	m.StepsLeft = c - 1
	X = Fn6354(m, l0, 8787245, b+48)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return 0
A:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, R, d)
	goto B
C:
	q = o | int32(base.Ui32(int32(255))>>(uint(p)%32))
	goto D
E:
	base.MemoryFill(m, b+80+d, l2, r)
	goto F
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, Z, d)
	goto l
m:
	w = u | int32(base.Ui32(int32(255))>>(uint(v)%32))
	goto n
o:
	base.MemoryFill(m, b+80+d, l2, y)
	goto p
w:
	m.StepsLeft = c - 1
	ax = Fn6342(m, l0, 8913361)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	az = Fn6342(m, l0, 8913361)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
q:
	e = 14
	goto b
r:
	e = 12
	goto b
s:
	e = 10
	goto b
t:
	e = 8
	goto b
u:
	e = 6
	goto b
v:
	e = 4
	goto b
y:
	z = 8913361
	goto z
}
func Fn7712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, E, c, e, F, G, q, h, k, H, I, J, d, l, K, L int32
	var N, O, r, P, Q, R, S, T, f, U, g, V, s, W, n, X int32
	var Y, Z, o, aa, ab, ac, ad, ae, t, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, u, aq, v, p, ar, as, w, at, au, av, x, y int32
	var aw, ax, z, ay, j, az, aA, aB, A, aC, aD, B, aE, aF, aG, aH int32
	var C, aI, aJ, aK, D, aL int32
	i = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = i
	m.StepsLeft = b - 1
	e = Fn8502(m, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = G
g:
	if 0 < q {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8628797)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 154, w, w)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	Fn6561(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn6430(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	Fn6430(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7710(m, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = C
j:
	m.StepsLeft = b - 1
	Fn6276(m, e, 3456)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = b
	return D
k:
	m.StepsLeft = b - 1
	au = Fn6581(m, p)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+100))
	y = 0
	if base.B2i32(x == y)|base.B2i32(au&-3 != 665) == y {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn6600(m, 45652008)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	D = j
	goto j
a:
	m.StepsLeft = b
	return 0
f:
	q = -1
	goto g
h:
	h = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	if base.B2i32(e == k)|base.B2i32(h < k) != 0 {
		d = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= h {
		d = 0
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+h<<2)))
	d = J
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8628797)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 153, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = S
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if p != 0 {
		goto k
	}
	goto i
d:
	u = h + 1
	if e == 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	v = aq
s:
	if u < v {
		h = u
		goto n
	}
	goto q
t:
	m.StepsLeft = b - 1
	ak = Fn7713(m, d, c+108, c+104, c+100)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = ao
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c - -64)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	f = Fn7788(m, l1, l+1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if f != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8628797)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 135, t, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ai
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if K == 64 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L != 0 {
		goto t
	}
	goto p
v:
	g = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	s = V
y:
	if s <= g {
		goto z
	}
	n = 0
	if base.B2i32(f == n)|base.B2i32(g < n) != 0 {
		o = n
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X <= g {
		o = 0
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+g<<2)))
	o = Z
e:
	m.StepsLeft = b - 1
	aa = Fn7713(m, o, c+108, c+104, c+100)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		g = g + 1
		goto w
	}
	m.StepsLeft = b - 1
	Fn7789(m, l1, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
x:
	s = -1
	goto y
z:
	m.StepsLeft = b - 1
	Fn7789(m, l1, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
r:
	v = -1
	goto s
l:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8628797)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 159, z, z)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8628797)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 524301, A, A)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, v, b, w, x, y, z, A, B, n, C, o, D, E, l, i int32
	var g, h, c, j, e, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var f, p, q, r, ah, ai, s, aj, t, u, ak, al, am, an, ao int32
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = d - 1
	b = Fn11755(m, 72, 9059171, k)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if b != 0 {
		goto f
	}
g:
	m.StepsLeft = d - 1
	Fn11750(m)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11751(m, 9059171, 0, 8607163)
	a = m.M
	d = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = d - 1
	Fn11752(m, 6, 524294, n, n)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	m.StepsLeft = d - 1
	o = Fn6757(m, l1)
	a = m.M
	d = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if o != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t - u
	if t <= u {
		goto k
	}
d:
	m.StepsLeft = d
	return 0
b:
	m.StepsLeft = d
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	m.StepsLeft = d - 1
	x = Fn11512(m, l2)
	a = m.M
	d = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto h
	}
	m.StepsLeft = d - 1
	Fn11758(m, b, 9059171, 0)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	l = 0
	i = l
	g = l
	h = l
	c = v
	j = k
	e = k
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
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
	case 11:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	default:
		f = e
	}
a:
	c = c + 8
	e = f
	goto c
l:
	p = 3
	q = 1
	r = -3
	if base.B2i32(i != 2)|base.B2i32(uint32(p) < uint32(g))|(base.B2i32(g == q)|base.B2i32(uint32(p) < uint32(h)))|(base.B2i32(h == q)|base.B2i32(g != h)|(j&r|e&r)) == 0 {
		goto z
	}
	m.StepsLeft = d - 1
	Fn11750(m)
	a = m.M
	d = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11751(m, 9059171, 0, 8607163)
	a = m.M
	d = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = d - 1
	Fn11752(m, 6, 193, s, s)
	a = m.M
	d = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto j
e:
	f = e + 1
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		f = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto e
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad != 0 {
		f = e
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	goto e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab != 0 {
		f = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	c = c + 8
	j = j + 1
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 0 {
		f = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	c = c + 8
	j = j + 1
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		f = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	c = c + 8
	goto c
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		f = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	i = i + 1
	c = c + 8
	goto c
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	h = h + 1
	c = c + 8
	goto c
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R != 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	h = h + 1
	c = c + 8
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		f = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	h = h + 1
	c = c + 8
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		f = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	g = g + 1
	c = c + 8
	goto c
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K != 0 {
		f = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	g = g + 1
	c = c + 8
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		f = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	g = g + 1
	c = c + 8
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != 0 {
		f = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	i = i + 1
	c = c + 8
	goto c
z:
	m.StepsLeft = d
	return b
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = d - 1
	Fn11758(m, ak, 9059171, 0)
	a = m.M
	d = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = d - 1
	Fn11509(m, am)
	a = m.M
	d = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11758(m, b, 9059171, 0)
	a = m.M
	d = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, j, z, k, A, X, Y, B, C, D, Z, aa, ab, w, ac, ad int32
	var ae, d, E, af, ag, ah, o, F, ai, c, g, e, G, aj, ak, h int32
	var al, am, H, an, I, x, ao, J, K, ap, L, l, aq, N, ar, O int32
	var P, Q, f, as, y, p, at, n, au, av, aw, ax, R, ay, az, aA int32
	var q, r, s, aB, aC, aD, t, aE, aF, S, aG, u, v, aH, aI, T int32
	var aJ, i, U int32
	var aK, aL, V, aM, aN, aO, aP int64
	W = m.G0
	j = W - 16
	m.G0 = j
	z = -1
	if l0 == 0 {
		v = z
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		v = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if A != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if B&16777216 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if ah == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	F = j + 8
	ai = m.G0
	c = ai - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o
	g = c + 32
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8610432
	e = c + 12
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8492282
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	aK = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ak
	aM = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aN
	h = -1
	m.StepsLeft = b - 1
	al = Fn8568(m, l0, g)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto j
	}
	H = c + 32
	if H == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = base.B2i32(an != -1)
l:
	x = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	J = base.B2i32(I == x) | base.B2i32(ao == x)
	K = c + 52
	if K == x {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = base.B2i32(ap != -1)
n:
	l = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N = base.B2i32(L == l) | base.B2i32(aq == l)
	if base.B2i32(N == l)|base.B2i32(J == l) == l {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ar
	O = 0
	P = c + 32
	if N != 0 {
		goto p
	}
	Q = 1
q:
	f = P + Q*20
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	p = Fn11754(m, y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if p == 0 {
		r = O
		s = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	n = c + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	aO = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = aP
	m.StepsLeft = b - 1
	av = Fn8568(m, l0, P)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		q = h
		goto f
	}
	if f == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = base.B2i32(ax != -1)
s:
	if R == 0 {
		q = h
		goto f
	}
	m.StepsLeft = b - 1
	ay = Fn6623(m, c+92, c+8, y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		q = h
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	q = 1
f:
	r = p
	s = q
e:
	m.StepsLeft = b - 1
	Fn11758(m, r, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = c + 96
	u = s
t:
	if 0 < u {
		i = u
		goto c
	}
	v = u
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8412873)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 122, T, T)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	i = v
c:
	m.G0 = j + 16
	if i < 0 {
		goto u
	}
	U = i
v:
	m.StepsLeft = b
	return U
b:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8412873)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 107, S, S)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	i = -2
	goto c
g:
	if t != -2 {
		u = t
		goto t
	}
	goto b
h:
	m.StepsLeft = b - 1
	X = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		t = X
		goto g
	}
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	aC = Fn8576(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = aC
	goto g
i:
	C = B & 983047
	switch C - 65537 {
	case 0, 2:
		goto b
	case 1:
		goto x
	default:
	}
	switch C - 6 {
	case 0:
	case 1:
		goto b
	default:
		goto w
	}
	w = 0
	if base.B2i32(l1 == w)|base.B2i32(l2 == w) != 0 {
		v = w
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	E = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	af = Fn6668(m, 45636664, d+20, d+28)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = d + 32
	t = base.B2i32(af != 0)
	goto g
x:
	D = 1
	m.StepsLeft = b - 1
	Z = Fn8575(m, k, 8559507)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		i = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn6666(m, l1, 5, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = D
	goto c
j:
	r = 0
	s = h
	goto e
k:
	I = 0
	goto l
m:
	L = 0
	goto n
o:
	r = 0
	s = h
	goto e
p:
	Q = O - J
	goto q
r:
	R = 0
	goto s
u:
	U = -1
	goto v
}
func Fn9162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, d, j, am, s, k, t, an, u, v, e, ao, ap, w, aq, x int32
	var ar, f, y, as, z, at, A, au, B, C, av, D, aw, E, ax, ay int32
	var az, F, G, l, H, aA, I, J, n, aB, aC, aD, K, aE, L, aF int32
	var N, aG, O, aH, P, aI, Q, aJ, aK, aL, R, o, S, aM, T, U int32
	var g, aN, aO, V, aP, W, aQ, X, aR, aS, aT, Y, Z, p, h, aU int32
	var q, aa, aV, ab, r, ac, aW, ad, ae, i, aX, aY, af, aZ, ag, a0 int32
	var a1, a2, a3, a4, ah, a5, ai, a6, a7, aj, a8, ak, a9, c int32
	var ba, bb int64
	al = m.G0
	d = al - 16
	m.G0 = d
	j = 1
	if l1 == 0 {
		c = j
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(l1)))
	if am == 0 {
		c = j
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	k = l1
	t = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	an = Fn23706(m, 8651732, t)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto k
	}
	u = k + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		k = u
		t = v
		goto j
	}
d:
	e = 0
l:
	if e != 0 {
		goto m
	}
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto e
	}
	l = l1
	H = G
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn23706(m, 8600539, H)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto p
	}
	I = l + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		l = I
		H = J
		goto o
	}
e:
	n = 0
q:
	if n == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aB = Fn6722(m, n, d+12)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(N-14) <= 4294967288 {
		goto s
	}
	Q = 15 - N
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if Q == aJ {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = Q
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aL = aK & 251
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aL)
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(l1)))
	if R == 0 {
		goto g
	}
	o = l1
	S = R
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn23706(m, 8786071, S)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto u
	}
	T = o + 20
	U = *(*int32)(unsafe.Add(b, uint32(T)))
	if U != 0 {
		o = T
		S = U
		goto t
	}
g:
	g = 0
v:
	if g != 0 {
		goto w
	}
x:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ab == 0 {
		goto h
	}
	r = l1
	ac = ab
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aW = Fn23706(m, 8746771, ac)
	b = m.M
	a = m.StepsLeft
	if aW == 0 {
		goto z
	}
	ad = r + 20
	ae = *(*int32)(unsafe.Add(b, uint32(ad)))
	if ae != 0 {
		r = ad
		ac = ae
		goto y
	}
h:
	i = 0
A:
	if i == 0 {
		c = j
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if aX != 5 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if a1 == 4 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, ah, 8490356)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 109, ai, ai)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c = ah
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
k:
	e = k
	goto l
m:
	ao = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ao != 5 {
		goto D
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	y = 0
	if base.B2i32(f&1 == y)&base.B2i32(4294967282 < uint32(f-17)) == y {
		goto E
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if B != 0 {
		goto F
	}
	F = f
G:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = F
	goto n
D:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, w, 8490356)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, x, x)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		c = w
		goto b
	}
a:
	m.StepsLeft = a
	return 0
E:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, z, 8490356)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 118, A, A)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = z
	goto b
F:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C&1 != 0 {
		goto H
	}
	if f != 0 {
		goto I
	}
J:
	ay = C | 8
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(ay)
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	F = az
	goto G
H:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, D, 8490356)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 120, E, E)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = D
	goto b
I:
	base.MemoryCopy(m, l0+40, B, f)
	goto J
p:
	n = l
	goto q
r:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, K, 8490356)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, L, L)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = K
	goto b
s:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, O, 8490356)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 109, P, P)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = O
	goto b
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, aj, 8490356)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 115, ak, ak)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = aj
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	goto i
u:
	g = o
	goto v
w:
	aN = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if aN != 5 {
		goto K
	}
	X = *(*int32)(unsafe.Add(b, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if aR != 13 {
		goto c
	}
	ba = *(*int64)(unsafe.Add(b, uint32(X)+5))
	*(*int64)(unsafe.Add(b, uint32(l0)+45)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(X)))
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = bb
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 13
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+51)))
	Y = 8
	Z = aS | aT<<(uint(Y)%32)
	if uint32(Z) < uint32(Y) {
		goto c
	}
	p = Z - 8
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aU&1 == 0 {
		goto L
	}
	q = p
M:
	aa = 8
	aV = q<<(uint(aa)%32) | int32(uint32(q&65280)>>(uint(aa)%32))
	*(*uint16)(unsafe.Add(b, uint32(l0)+51)) = uint16(aV)
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
	goto x
K:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, V, 8490356)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, W, W)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = V
	goto b
L:
	if uint32(p) < uint32(h) {
		goto c
	}
	q = p - h
	goto M
z:
	i = r
	goto A
B:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, af, 8490356)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, ag, ag)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = af
	goto b
C:
	a2 = *(*int32)(unsafe.Add(b, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(b, uint32(a2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = a3
	c = j
	goto b
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aR, b, h, i, j, k, l, K, L, N, aS, O, aT, n, x, y int32
	var P, Q, R, z, A, d, o, S, p, e, T, f, U, aU, V, W int32
	var X, aV, Y, Z, aa, aW, ab, ac, ad, aX, ae, af, ag, ah, aY, ai int32
	var aj, ak, al, aZ, am, an, ao, a0, ap, aq, ar, as, q, r, at, au int32
	var av, B, aw, C, s, a1, a2, ax, ay, az, D, E, t, F, G, aA int32
	var H, I, aB, g, aC, a3, J, a4, u, aD, a5, aE, aF, a6, aG, aH int32
	var aI, aJ, a7, aK, aL, a8, aM, aN, a9, aO, aP, aQ, v, w int32
	aR = m.G0
	b = aR - 16
	m.G0 = b
	h = l2 - 8
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	D = l0
	E = l1
	t = l2
	F = i
	G = j
	aA = h
q:
	if t == 0 {
		aP = F
		aQ = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aB = 8
	m.StepsLeft = c - 1
	Fn9288(m, b+aB, l3, 0)
	a = m.M
	c = m.StepsLeft
	g = E + t
	aC = E + aA
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = a3 ^ F
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = a4 ^ G
	switch t - 1 {
	case 0:
		aO = g
		goto c
	case 1:
		aM = g
		goto d
	case 2:
		aK = g
		goto e
	case 3:
		aI = g
		goto f
	case 4:
		aG = g
		goto g
	case 5:
		aE = aB
		goto h
	case 6:
		goto r
	default:
		v = I
		w = H
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	v = aP
	w = aQ
	goto a
o:
	if l2 < 8 {
		goto s
	}
	k = l0
	l = l1
	K = l2
	L = i
	N = j
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS ^ N
	O = 4
	aT = *(*int32)(unsafe.Add(a, uint32(k+O)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT ^ L
	n = 8
	m.StepsLeft = c - 1
	Fn9288(m, b+n, l3, 1)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l+O))) = y
	P = k + n
	Q = l + n
	R = K - n
	if 7 < uint32(R) {
		k = P
		l = Q
		K = R
		L = y
		N = x
		goto t
	}
	z = P
	A = Q
	d = y
	o = x
	S = l2 - h&-8 - 16
	p = l2 & 7
u:
	if p == 0 {
		aP = d
		aQ = o
		goto b
	}
	e = z + p
	T = z + S
	f = 0
	switch p - 1 {
	case 0:
		am = f
		an = e
		ao = d
		goto i
	case 1:
		ai = f
		aj = e
		ak = d
		goto j
	case 2:
		ae = f
		af = e
		ag = d
		goto k
	case 3:
		ab = e
		ac = d
		goto l
	case 4:
		Y = f
		Z = e
		goto m
	case 5:
		V = f
		W = 8
		goto n
	case 6:
		goto v
	default:
		ap = d
		aq = o
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	m.StepsLeft = c - 1
	Fn9288(m, b+8, l3, 1)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	v = as
	w = ar
	goto a
s:
	z = l0
	A = l1
	d = i
	o = j
	S = h
	p = l2
	goto u
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(an-1))))
	ap = ao
	aq = am | a0 ^ o
	goto w
j:
	al = aj - 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	am = aZ<<8 | ai
	an = al
	ao = ak
	goto i
k:
	ah = af - 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = aY<<16 | ae
	aj = ah
	ak = ag
	goto j
l:
	ad = ab - 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = aX << 24
	af = ad
	ag = ac
	goto k
m:
	aa = Z - 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aa
	ac = Y | aW ^ d
	goto l
n:
	X = W + T - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = aV<<8 | V
	Z = X
	goto m
v:
	U = 7
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T+U))))
	V = aU << 16
	W = U
	goto n
p:
	q = l0
	r = l1
	at = l2
	au = i
	av = j
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	aw = 4
	C = *(*int32)(unsafe.Add(a, uint32(q+aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	s = 8
	m.StepsLeft = c - 1
	Fn9288(m, b+s, l3, 0)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(r+aw))) = au ^ a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = av ^ a2
	ax = q + s
	ay = r + s
	az = at - s
	if 7 < uint32(az) {
		q = ax
		r = ay
		at = az
		au = C
		av = B
		goto x
	}
	D = ax
	E = ay
	t = l2 & 7
	F = C
	G = B
	aA = l2 - h&-8 - 16
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(aO-1))) = uint8(u)
	v = I
	w = H
	goto a
d:
	aN = aM - 1
	a9 = int32(uint32(u) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(a9)
	aO = aN
	goto c
e:
	aL = aK - 1
	a8 = int32(uint32(u) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(a8)
	aM = aL
	goto d
f:
	aJ = aI - 1
	a7 = int32(uint32(u) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(a7)
	aK = aJ
	goto e
g:
	aH = aG - 1
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(J)
	aI = aH
	goto f
h:
	aF = aC + aE - 1
	a6 = int32(uint32(J) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(a6)
	aG = aF
	goto g
r:
	aD = 7
	a5 = int32(uint32(J) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aC+aD))) = uint8(a5)
	aE = aD
	goto h
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, w, x, y, z, A, aj, ak, al, dv, k, dw, l, d, am int32
	var an, ao, ap, aq, ar, as, B, at, au, C, av, aw, ax, ay, az, aA int32
	var aB, aC, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, U, V, W, aV, aW, aX, X, Y, D, h, aY int32
	var E, n, aZ, o, a0, dx, a1, a2, a3, dy, a4, a5, a6, dz, a7, a8 int32
	var a9, dA, ba, bb, bc, bd, dB, be, bf, bg, bh, dC, bi, bj, bk, dD int32
	var bl, bm, p, e, bn, bo, F, bp, bq, br, bs, bt, G, bu, bv, H int32
	var bw, bx, by, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, I, J, bY int32
	var bZ, b0, Z, q, aa, r, f, b1, b2, b3, b4, b5, b6, b7, b8, K int32
	var b9, ca, L, cb, cc, cd, ce, cf, cg, ch, ci, s, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, dE, dF int32
	var ab, cB, cC, cD, ac, ad, N, ae, af, cE, ag, ah, t, g, cF, cG int32
	var cH, O, cI, cJ, cK, cL, cM, P, cN, cO, Q, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, u, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, v, df, dG, ai, dH, R, dg, dI, dh, di int32
	var dJ, dj, dk, dl, dm, dK, dn, do, dL, dp, dq, dM, dr, ds, dt, S int32
	var T int32
	du = m.G0
	c = du - 16
	m.G0 = c
	w = l2 - 8
	x = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l7 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	ac = l0
	ad = l1
	N = l2
	ae = y
	af = x
	cE = w
q:
	if N == 0 {
		ds = ae
		dt = af
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	t = 8
	g = c + t
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = 4
	cI = 252645135
	cJ = (cG ^ int32(uint32(cH)>>(uint(O)%32))) & cI
	cK = cJ<<(uint(O)%32) ^ cH
	cL = 65535
	cM = cG ^ cJ
	P = 16
	cN = cK&cL ^ int32(uint32(cM)>>(uint(P)%32))
	cO = cN ^ cK
	Q = 2
	cP = cN<<(uint(P)%32) ^ cM
	cQ = 858993459
	cR = (int32(uint32(cO)>>(uint(Q)%32)) ^ cP) & cQ
	cS = cR ^ cP
	cT = cR<<(uint(Q)%32) ^ cO
	cU = 16711935
	cV = (int32(uint32(cS)>>(uint(t)%32)) ^ cT) & cU
	cW = cV ^ cT
	u = 1
	cX = cV<<(uint(t)%32) ^ cS
	cY = 1431655765
	cZ = (int32(uint32(cW)>>(uint(u)%32)) ^ cX) & cY
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ ^ cX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cZ<<(uint(u)%32) ^ cW
	m.StepsLeft = b - 1
	Fn9289(m, g, l5, cF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, g, l4, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, g, l3, cF)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c2 = (c0 ^ int32(uint32(c1)>>(uint(u)%32))) & cY
	c3 = c2 ^ c0
	c4 = c2<<(uint(u)%32) ^ c1
	c5 = (int32(uint32(c3)>>(uint(t)%32)) ^ c4) & cU
	c6 = c5 ^ c4
	c7 = c5<<(uint(t)%32) ^ c3
	c8 = (int32(uint32(c6)>>(uint(Q)%32)) ^ c7) & cQ
	c9 = c8<<(uint(Q)%32) ^ c6
	da = c7 ^ c8
	db = c9&cL ^ int32(uint32(da)>>(uint(P)%32))
	dc = db ^ c9
	dd = db<<(uint(P)%32) ^ da
	de = (int32(uint32(dc)>>(uint(O)%32)) ^ dd) & cI
	*(*int32)(unsafe.Add(a, uint32(g))) = de ^ dd
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = de<<(uint(O)%32) ^ dc
	v = ad + N
	df = ad + cE
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = dG ^ af
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dH ^ ae
	switch N - 1 {
	case 0:
		dr = v
		goto c
	case 1:
		dp = v
		goto d
	case 2:
		dn = v
		goto e
	case 3:
		dl = v
		goto f
	case 4:
		dj = v
		goto g
	case 5:
		dh = 8
		goto h
	case 6:
		goto r
	default:
		S = ah
		T = ag
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l6))) = T
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	S = dt
	T = ds
	goto a
o:
	if l2 < 8 {
		goto s
	}
	z = l0
	A = l1
	aj = l2
	ak = y
	al = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv ^ ak
	k = 4
	dw = *(*int32)(unsafe.Add(a, uint32(z+k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw ^ al
	l = 8
	d = c + l
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = 252645135
	ap = (am ^ int32(uint32(an)>>(uint(k)%32))) & ao
	aq = ap<<(uint(k)%32) ^ an
	ar = 65535
	as = am ^ ap
	B = 16
	at = aq&ar ^ int32(uint32(as)>>(uint(B)%32))
	au = at ^ aq
	C = 2
	av = at<<(uint(B)%32) ^ as
	aw = 858993459
	ax = (int32(uint32(au)>>(uint(C)%32)) ^ av) & aw
	ay = ax ^ av
	az = ax<<(uint(C)%32) ^ au
	aA = 16711935
	aB = (int32(uint32(ay)>>(uint(l)%32)) ^ az) & aA
	aC = aB ^ az
	i = 1
	aD = aB<<(uint(l)%32) ^ ay
	aE = 1431655765
	aF = (int32(uint32(aC)>>(uint(i)%32)) ^ aD) & aE
	*(*int32)(unsafe.Add(a, uint32(d))) = aF ^ aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF<<(uint(i)%32) ^ aC
	m.StepsLeft = b - 1
	Fn9289(m, d, l3, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, d, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, d, l5, i)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = (aG ^ int32(uint32(aH)>>(uint(i)%32))) & aE
	aJ = aI ^ aG
	aK = aI<<(uint(i)%32) ^ aH
	aL = (int32(uint32(aJ)>>(uint(l)%32)) ^ aK) & aA
	aM = aL ^ aK
	aN = aL<<(uint(l)%32) ^ aJ
	aO = (int32(uint32(aM)>>(uint(C)%32)) ^ aN) & aw
	aP = aO<<(uint(C)%32) ^ aM
	aQ = aN ^ aO
	aR = aP&ar ^ int32(uint32(aQ)>>(uint(B)%32))
	aS = aR ^ aP
	aT = aR<<(uint(B)%32) ^ aQ
	aU = (int32(uint32(aS)>>(uint(k)%32)) ^ aT) & ao
	*(*int32)(unsafe.Add(a, uint32(d))) = aU ^ aT
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU<<(uint(k)%32) ^ aS
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(A+4))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	W = 8
	aV = z + W
	aW = A + W
	aX = aj - W
	if 7 < uint32(aX) {
		z = aV
		A = aW
		aj = aX
		ak = V
		al = U
		goto t
	}
	X = aV
	Y = aW
	D = V
	h = U
	aY = l2 - w&-8 - 16
	E = l2 & 7
u:
	if E == 0 {
		ds = D
		dt = h
		goto b
	}
	n = X + E
	aZ = X + aY
	o = 0
	switch E - 1 {
	case 0:
		bi = o
		bj = n
		bk = h
		goto i
	case 1:
		be = o
		bf = n
		bg = h
		goto j
	case 2:
		ba = o
		bb = n
		bc = h
		goto k
	case 3:
		a7 = n
		a8 = h
		goto l
	case 4:
		a4 = o
		a5 = n
		goto m
	case 5:
		a1 = o
		a2 = 8
		goto n
	case 6:
		goto v
	default:
		bl = D
		bm = h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	p = 8
	e = c + p
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = 4
	bp = 252645135
	bq = (bn ^ int32(uint32(bo)>>(uint(F)%32))) & bp
	br = bq<<(uint(F)%32) ^ bo
	bs = 65535
	bt = bn ^ bq
	G = 16
	bu = br&bs ^ int32(uint32(bt)>>(uint(G)%32))
	bv = bu ^ br
	H = 2
	bw = bu<<(uint(G)%32) ^ bt
	bx = 858993459
	by = (int32(uint32(bv)>>(uint(H)%32)) ^ bw) & bx
	bz = by ^ bw
	bA = by<<(uint(H)%32) ^ bv
	bB = 16711935
	bC = (int32(uint32(bz)>>(uint(p)%32)) ^ bA) & bB
	bD = bC ^ bA
	j = 1
	bE = bC<<(uint(p)%32) ^ bz
	bF = 1431655765
	bG = (int32(uint32(bD)>>(uint(j)%32)) ^ bE) & bF
	*(*int32)(unsafe.Add(a, uint32(e))) = bG ^ bE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG<<(uint(j)%32) ^ bD
	m.StepsLeft = b - 1
	Fn9289(m, e, l3, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, e, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, e, l5, j)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = (bH ^ int32(uint32(bI)>>(uint(j)%32))) & bF
	bK = bJ ^ bH
	bL = bJ<<(uint(j)%32) ^ bI
	bM = (int32(uint32(bK)>>(uint(p)%32)) ^ bL) & bB
	bN = bM ^ bL
	bO = bM<<(uint(p)%32) ^ bK
	bP = (int32(uint32(bN)>>(uint(H)%32)) ^ bO) & bx
	bQ = bP<<(uint(H)%32) ^ bN
	bR = bO ^ bP
	bS = bQ&bs ^ int32(uint32(bR)>>(uint(G)%32))
	bT = bS ^ bQ
	bU = bS<<(uint(G)%32) ^ bR
	bV = (int32(uint32(bT)>>(uint(F)%32)) ^ bU) & bp
	*(*int32)(unsafe.Add(a, uint32(e))) = bV ^ bU
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV<<(uint(F)%32) ^ bT
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	S = bW
	T = bX
	goto a
s:
	X = l0
	Y = l1
	D = y
	h = x
	aY = w
	E = l2
	goto u
i:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bj-1))))
	bl = bi | dD ^ D
	bm = bk
	goto w
j:
	bh = bf - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = dC<<8 | be
	bj = bh
	bk = bg
	goto i
k:
	bd = bb - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = dB<<16 | ba
	bf = bd
	bg = bc
	goto j
l:
	a9 = a7 - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = dA << 24
	bb = a9
	bc = a8
	goto k
m:
	a6 = a5 - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = a6
	a8 = a4 | dz ^ h
	goto l
n:
	a3 = a2 + aZ - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = dy<<8 | a1
	a5 = a3
	goto m
v:
	a0 = 7
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+a0))))
	a1 = dx << 16
	a2 = a0
	goto n
p:
	I = l0
	J = l1
	bY = l2
	bZ = y
	b0 = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	q = 4
	aa = *(*int32)(unsafe.Add(a, uint32(I+q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	r = 8
	f = c + r
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = 252645135
	b5 = (b2 ^ int32(uint32(b3)>>(uint(q)%32))) & b4
	b6 = b5<<(uint(q)%32) ^ b3
	b7 = 65535
	b8 = b2 ^ b5
	K = 16
	b9 = b6&b7 ^ int32(uint32(b8)>>(uint(K)%32))
	ca = b9 ^ b6
	L = 2
	cb = b9<<(uint(K)%32) ^ b8
	cc = 858993459
	cd = (int32(uint32(ca)>>(uint(L)%32)) ^ cb) & cc
	ce = cd ^ cb
	cf = cd<<(uint(L)%32) ^ ca
	cg = 16711935
	ch = (int32(uint32(ce)>>(uint(r)%32)) ^ cf) & cg
	ci = ch ^ cf
	s = 1
	cj = ch<<(uint(r)%32) ^ ce
	ck = 1431655765
	cl = (int32(uint32(ci)>>(uint(s)%32)) ^ cj) & ck
	*(*int32)(unsafe.Add(a, uint32(f))) = cl ^ cj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cl<<(uint(s)%32) ^ ci
	m.StepsLeft = b - 1
	Fn9289(m, f, l5, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, f, l4, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9289(m, f, l3, b1)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = (cm ^ int32(uint32(cn)>>(uint(s)%32))) & ck
	cp = co ^ cm
	cq = co<<(uint(s)%32) ^ cn
	cr = (int32(uint32(cp)>>(uint(r)%32)) ^ cq) & cg
	cs = cr ^ cq
	ct = cr<<(uint(r)%32) ^ cp
	cu = (int32(uint32(cs)>>(uint(L)%32)) ^ ct) & cc
	cv = cu<<(uint(L)%32) ^ cs
	cw = ct ^ cu
	cx = cv&b7 ^ int32(uint32(cw)>>(uint(K)%32))
	cy = cx ^ cv
	cz = cx<<(uint(K)%32) ^ cw
	cA = (int32(uint32(cy)>>(uint(q)%32)) ^ cz) & b4
	*(*int32)(unsafe.Add(a, uint32(f))) = cA ^ cz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cA<<(uint(q)%32) ^ cy
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = b0 ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ ^ dF
	ab = 8
	cB = I + ab
	cC = J + ab
	cD = bY - ab
	if 7 < uint32(cD) {
		I = cB
		J = cC
		bY = cD
		bZ = Z
		b0 = aa
		goto x
	}
	ac = cB
	ad = cC
	N = l2 & 7
	ae = Z
	af = aa
	cE = l2 - w&-8 - 16
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(dr-1))) = uint8(R)
	S = ah
	T = ag
	goto a
d:
	dq = dp - 1
	dM = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(dM)
	dr = dq
	goto c
e:
	do = dn - 1
	dL = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(dL)
	dp = do
	goto d
f:
	dm = dl - 1
	dK = int32(uint32(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(dK)
	dn = dm
	goto e
g:
	dk = dj - 1
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ai)
	dl = dk
	goto f
h:
	di = df + dh - 1
	dJ = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dJ)
	dj = di
	goto g
r:
	dg = 7
	dI = int32(uint32(ai) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(df+dg))) = uint8(dI)
	dh = dg
	goto h
}
func Fn10402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, E, F, G, H, l, I, n, J, K, L, N, j, O, o int32
	var h, P, p, Q, R, S, q, T, e, U, V, r, s, i, W, X int32
	var t, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, u, ai, aj, ak, k int32
	var al, am, an, v, ao, ap, aq, ar, as, w, at, au, av, aw, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, z, aF, A, aG, aH, aI, aJ, B int32
	var aK, aL, C, aM, D, aN, aO, g, d int32
	f = m.G0
	c = f + -64
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(b, uint32(aC)+20))
	m.StepsLeft = a - 1
	aE = Fn6508(m, aD)
	b = m.M
	a = m.StepsLeft
	z = base.I32_div_s(aE+7, int32(8))
	if uint32(l3) < uint32(z) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	B = Fn7869(m, l5, l4, l1, aI, aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= B {
		g = B
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, C, 8537638)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524292, D, D)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = C
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return d
e:
	d = 1
	goto b
f:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(b, uint32(E)+20))
	m.StepsLeft = a - 1
	G = Fn6508(m, F)
	b = m.M
	a = m.StepsLeft
	H = base.I32_div_s(G+7, int32(8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = H
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	goto e
i:
	aO = *(*int32)(unsafe.Add(b, uint32(c)+60))
	g = aO
	goto c
g:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch I - 1 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, y, 8537638)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11752(m, 57, 168, 8748031, 0)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = y
	goto b
j:
	m.StepsLeft = a - 1
	k = Fn8593(m, l)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k <= 0 {
		goto l
	}
	if uint32(l3) < uint32(k) {
		goto m
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	w = 0
	at = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	au = Fn8296(m, as, w, w, l1, f+-4, l4, l5, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524292, x, x)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = 0
	goto b
k:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if n == 0 {
		goto n
	}
	o = n
o:
	h = 0
	P = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	p = Fn7869(m, l5, l4, o, P, 5)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p <= 0 {
		goto p
	}
	e = p - 1
	U = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e+U))))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch r - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if r != 64 {
		goto t
	}
	s = 51
u:
	i = s
d:
	if V != i {
		goto v
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aa = Fn8593(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != e {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	u = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if l1 == u {
		g = e
		goto c
	}
	if uint32(l3) < uint32(e) {
		goto x
	}
	if e == 0 {
		g = e
		goto c
	}
	base.MemoryCopy(m, l1, u, e)
	g = e
	goto c
n:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(b, uint32(J)+20))
	m.StepsLeft = a - 1
	L = Fn6508(m, K)
	b = m.M
	a = m.StepsLeft
	N = base.I32_div_s(L+7, int32(8))
	m.StepsLeft = a - 1
	j = Fn11754(m, N, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = j
	if j == 0 {
		d = 0
		goto b
	}
	o = j
	goto o
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524292, q, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = h
	goto b
s:
	i = 53
	goto d
r:
	i = 54
	goto d
q:
	i = 52
	goto d
t:
	s = -1
	goto u
v:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 173, t, t)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = h
	goto b
w:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	af = Fn8593(m, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = af
	m.StepsLeft = a - 1
	Fn11752(m, 57, 166, 8787711, f+-32)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = h
	goto b
x:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, 8789429, f+-48)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = h
	goto b
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 166, v, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = 0
	goto b
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8537638)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l3
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, 8789429, f+-16)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, A, 8537638)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, 8789429, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	l := m.StepsLeft
	a := m.M
	var cB, cC, cD, br, ca, I, hQ, cE, hR, cF, hS, cG, hT, cH, hU, cI int32
	var hV, cJ, hW, cK, cL, H, L, bh, bi, aB, cM, hX, hY, hZ, cN, cO int32
	var h0, b, cP, x, cQ, cb, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, C, n int32
	var N, bs, g, o, bt, O, bu, P, bv, Q, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, bw, bx, by, bz, cR, bj, cS, cc, cT, i4, cU, i5, cV, i6 int32
	var i7, cd, cW, i8, i9, ja, jb, cX, cY, jc, bA, jd, ce, cZ, je, jf int32
	var cf, jg, c, c0, y, c1, cg, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, D int32
	var p, R, bB, h, q, bC, S, bD, T, bE, U, kb, kc, kd, ke, kf int32
	var kg, kh, ki, bF, bG, bH, bI, c2, bk, c3, ch, c4, kj, c5, kk, c6 int32
	var kl, km, ci, c7, kn, ko, kp, kq, c8, c9, cj, da, db, dc, dd, kr int32
	var ks, de, kt, d, df, z, dg, ck, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int32
	var E, r, V, bJ, i, s, bK, W, bL, X, bM, Y, lo, lp, lq, lr int32
	var ls, lt, lu, lv, bN, bO, bP, bQ, dh, bl, di, cl, dj, lw, dk, lx int32
	var dl, ly, lz, cm, dm, lA, lB, lC, lD, dn, do, dp, cn, dq, dr, ds int32
	var dt, du, dv, co, bR, bS, cp, dw, cq, dx, bT, J, bm, K, bn, aC int32
	var bo, dy, lE, e, dz, A, dA, cr, lF, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var F, t, Z, bU, j, u, bV, aa, bW, ab, bX, ac, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, bY, bZ, b0, b1, dB, bp, dC, cs, dD, mK, dE, mL int32
	var dF, mM, mN, ct, dG, mO, mP, mQ, mR, dH, dI, dJ, dK, cu, cv, mS int32
	var f, dL, B, dM, cw, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, G, v, ad int32
	var b2, k, w, b3, ae, b4, af, b5, ag, nN, nO, nP, nQ, nR, nS, nT int32
	var nU, b6, b7, b8, b9, dN, bq, dO, cx, dP, nV, dQ, nW, dR, nX, nY int32
	var cy, dS, nZ, n0, n1, n2, dT, dU, dV, dW, cz, cA int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, n3, d5, d6, d7, d8, d9, ea, eb int64
	var ec, n4, ed, n5, ee, n6, ef, n7, eg, n8, eh, n9, ei, oa, ej, ob int64
	var ek, el, em, en, eo, ep, eq, er, es, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, ah, oc, ai, od, aj, oe, ak, of, og, oh, oi, oj, et, ok, ol int64
	var om, on, oo, op, oq, or, eu, os, ot, ou, ov, ow, ox, oy, oz, ev int64
	var oA, oB, oC, oD, oE, oF, oG, oH, ew, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, ex, oQ, oR, oS, oT, oU, oV, oW, oX, ey, oY, oZ, o0, o1, o2 int64
	var o3, o4, o5, ez, o6, o7, o8, o9, pa, pb, pc, pd, eA, pe, pf, pg int64
	var ph, pi, pj, pk, pl, eB, pm, pn, po, pp, pq, pr, ps, pt, eC, pu int64
	var pv, pw, px, py, pz, pA, pB, eD, pC, pD, pE, pF, pG, pH, pI, pJ int64
	var eE, pK, pL, pM, pN, pO, pP, pQ, pR, eF, pS, pT, pU, pV, pW, pX int64
	var pY, pZ, eG, p0, p1, p2, p3, p4, p5, p6, p7, p8, eH, p9, qa, qb int64
	var qc, qd, qe, qf, qg, eI, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int64
	var qr, qs, qt, qu, qv, qw, eJ, eK, eL, eM, eN, eO, eP, eQ, qx, eR int64
	var eS, eT, eU, eV, eW, eX, eY, qy, eZ, qz, e0, qA, e1, qB, e2, qC int64
	var e3, qD, e4, qE, e5, qF, e6, e7, e8, e9, fa, fb, fc, fd, fe, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, al, qG, am, qH, an, qI, ao, qJ, qK int64
	var qL, qM, qN, ff, qO, qP, qQ, qR, qS, qT, qU, qV, fg, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, fh, q4, q5, q6, q7, q8, q9, ra, rb, fi, rc int64
	var rd, re, rf, rg, rh, ri, rj, fj, rk, rl, rm, rn, ro, rp, rq, rr int64
	var fk, rs, rt, ru, rv, rw, rx, ry, rz, fl, rA, rB, rC, rD, rE, rF int64
	var rG, rH, fm, rI, rJ, rK, rL, rM, rN, rO, rP, fn, rQ, rR, rS, rT int64
	var rU, rV, rW, rX, fo, rY, rZ, r0, r1, r2, r3, r4, r5, fp, r6, r7 int64
	var r8, r9, sa, sb, sc, sd, fq, se, sf, sg, sh, si, sj, sk, sl, fr int64
	var sm, sn, so, sp, sq, sr, ss, st, fs, su, sv, sw, sx, sy, sz, sA int64
	var sB, sC, ft, sD, sE, sF, sG, sH, sI, sJ, sK, fu, sL, sM, sN, sO int64
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, fv, fw, fx, fy int64
	var fz, fA, fB, fC, s1, fD, fE, fF, fG, fH, fI, fJ, fK, s2, fL, s3 int64
	var fM, s4, fN, s5, fO, s6, fP, s7, fQ, s8, fR, s9, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, aT, aU, aV, aW, aX, aY, aZ, a0, ap, ta, aq int64
	var tb, ar, tc, as, td, te, tf, tg, th, f1, ti, tj, tk, tl, tm, tn int64
	var to, tp, f2, tq, tr, ts, tt, tu, tv, tw, tx, f3, ty, tz, tA, tB int64
	var tC, tD, tE, tF, f4, tG, tH, tI, tJ, tK, tL, tM, tN, f5, tO, tP int64
	var tQ, tR, tS, tT, tU, tV, f6, tW, tX, tY, tZ, t0, t1, t2, t3, f7 int64
	var t4, t5, t6, t7, t8, t9, ua, ub, f8, uc, ud, ue, uf, ug, uh, ui int64
	var uj, f9, uk, ul, um, un, uo, up, uq, ur, ga, us, ut, uu, uv, uw int64
	var ux, uy, uz, gb, uA, uB, uC, uD, uE, uF, uG, uH, gc, uI, uJ, uK int64
	var uL, uM, uN, uO, uP, gd, uQ, uR, uS, uT, uU, uV, uW, uX, ge, uY int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, gf, u7, u8, u9, va, vb, vc, vd int64
	var ve, gg, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs int64
	var vt, vu, gh, gi, gj, gk, gl, gm, gn, gp, vv, gq, gr, gs, gt, gu int64
	var gv, gw, gx, vw, gy, vx, gz, vy, gA, vz, gB, vA, gC, vB, gD, vC int64
	var gE, vD, gF, gG, gH, gI, gJ, gK, gL, gM, gN, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, at, vE, au, vF, av, vG, aw, vH, vI, vJ, vK, vL, gO int64
	var vM, vN, vO, vP, vQ, vR, vS, vT, gP, vU, vV, vW, vX, vY, vZ, v0 int64
	var v1, gQ, v2, v3, v4, v5, v6, v7, v8, v9, gR, wa, wb, wc, wd, we int64
	var wf, wg, wh, gS, wi, wj, wk, wl, wm, wn, wo, wp, gT, wq, wr, ws int64
	var wt, wu, wv, ww, wx, gU, wy, wz, wA, wB, wC, wD, wE, wF, gV, wG int64
	var wH, wI, wJ, wK, wL, wM, wN, gW, wO, wP, wQ, wR, wS, wT, wU, wV int64
	var gX, wW, wX, wY, wZ, w0, w1, w2, w3, gY, w4, w5, w6, w7, w8, w9 int64
	var xa, xb, gZ, xc, xd, xe, xf, xg, xh, xi, xj, g0, xk, xl, xm, xn int64
	var xo, xp, xq, xr, g1, xs, xt, xu, xv, xw, xx, xy, xz, xA, g2, xB int64
	var xC, xD, xE, xF, xG, xH, xI, g3, xJ, xK, xL, xM, xN, xO, xP, xQ int64
	var xR, xS, xT, xU, xV, xW, xX, xY, g4, g5, g6, g7, g8, g9, ha, hb int64
	var xZ, hc, hd, he, hf, hg, hh, hi, hj, x0, hk, x1, hl, x2, hm, x3 int64
	var hn, x4, ho, x5, hp, x6, hq, x7, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, a9, ba, bb, bc, bd, be, bf, bg, ax, x8, ay, x9, az, ya, aA int64
	var yb, yc, yd, ye, yf, hA, yg, yh, yi, yj, yk, yl, ym, yn, hB, yo int64
	var yp, yq, yr, ys, yt, yu, yv, hC, yw, yx, yy, yz, yA, yB, yC, yD int64
	var hD, yE, yF, yG, yH, yI, yJ, yK, yL, hE, yM, yN, yO, yP, yQ, yR int64
	var yS, yT, hF, yU, yV, yW, yX, yY, yZ, y0, y1, hG, y2, y3, y4, y5 int64
	var y6, y7, y8, y9, hH, za, zb, zc, zd, ze, zf, zg, zh, hI, zi, zj int64
	var zk, zl, zm, zn, zo, zp, hJ, zq, zr, zs, zt, zu, zv, zw, zx, hK int64
	var zy, zz, zA, zB, zC, zD, zE, zF, hL, zG, zH, zI, zJ, zK, zL, zM int64
	var zN, hM, zO, zP, zQ, zR, zS, zT, zU, zV, hN, zW, zX, zY, zZ, z0 int64
	var z1, z2, z3, z4, hO, z5, z6, z7, z8, z9, Aa, Ab, Ac, hP, Ad, Ae int64
	var Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As int64
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cC = cB + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cC
	cD = 7
	br = (0 - l2) & cD
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	I = ca & cD
	if uint32(cB) <= uint32(cC) {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cE = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cE
	if cE != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cF = hR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cF
	if cF != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cG = hS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cG
	if cG != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cH = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cH
	if cH != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cI = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cI
	if cI != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cJ = hV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cJ
	if cJ != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hW + 1
a:
	if I|br != 0 {
		goto g
	}
	dw = l1
	cq = l2
	dx = ca
h:
	if cq == 0 {
		goto b
	}
	bT = l0 - -64
	bm = dw
	bn = cq
	bo = dx
	J = bm
	K = bn
	aC = bo
c:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if aC != 0 {
		goto d
	}
	dy = int32(uint32(K) >> 9)
	if dy == 0 {
		goto d
	}
	lE = m.G0
	e = lE + -64
	dz = J & 7
	A = J
	dA = dy
i:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if dz != 0 {
		goto j
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l0)))
	vw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gx ^ vw
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	vx = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gy ^ vx
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	vy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gz ^ vy
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	vz = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gA ^ vz
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	vA = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gB ^ vA
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	vB = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gC ^ vB
	gD = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	vC = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gD ^ vC
	gE = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	vD = *(*int64)(unsafe.Add(a, uint32(A)+56))
	gF = gx
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gE
	gN = gE ^ vD
k:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gN
	cr = 16384
	a1 = gF
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = gK
	a7 = gL
	a8 = gM
l:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+62)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+63)))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+58)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+51)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+59)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	at = 29
	F = 2040
	t = 3
	vE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	au = 37
	vF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	av = 45
	vG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	aw = 53
	Z = 56
	vH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	bU = base.I32_wrap_i64(a4)
	j = 6
	u = 16320
	vI = *(*int64)(unsafe.Add(a, uint32(bU<<(uint(j)%32)&u)+uint32(_consts[54])))
	bV = base.I32_wrap_i64(a3)
	aa = 2
	vJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	bW = base.I32_wrap_i64(a2)
	ab = 10
	vK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	bX = base.I32_wrap_i64(a1)
	ac = 18
	vL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	gO = vE ^ (vF ^ (vG ^ (vH ^ (vI ^ (vJ ^ (vK ^ vL))))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	vM = *(*int64)(unsafe.Add(a, uint32(mC<<(uint(j)%32))+uint32(_consts[51])))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	vN = *(*int64)(unsafe.Add(a, uint32(mD<<(uint(j)%32))+uint32(_consts[52])))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	vO = *(*int64)(unsafe.Add(a, uint32(mE<<(uint(j)%32))+uint32(_consts[53])))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	vP = *(*int64)(unsafe.Add(a, uint32(mF<<(uint(j)%32))+uint32(_consts[58])))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	vQ = *(*int64)(unsafe.Add(a, uint32(mG<<(uint(j)%32))+uint32(_consts[54])))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	vR = *(*int64)(unsafe.Add(a, uint32(mH<<(uint(j)%32))+uint32(_consts[55])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vS = *(*int64)(unsafe.Add(a, uint32(mI<<(uint(j)%32))+uint32(_consts[57])))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	vT = *(*int64)(unsafe.Add(a, uint32(mJ<<(uint(j)%32))+uint32(_consts[56])))
	gP = gO ^ (vM ^ (vN ^ (vO ^ (vP ^ (vQ ^ (vR ^ (vS ^ vT)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gP
	bY = base.I32_wrap_i64(a8)
	vU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	vV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	vW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	vX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	vY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	vZ = *(*int64)(unsafe.Add(a, uint32(bV<<(uint(j)%32)&u)+uint32(_consts[54])))
	v0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	v1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	gQ = vU ^ (vV ^ (vW ^ (vX ^ (vY ^ (vZ ^ (v0 ^ v1))))))
	v2 = *(*int64)(unsafe.Add(a, uint32(mu<<(uint(j)%32))+uint32(_consts[57])))
	v3 = *(*int64)(unsafe.Add(a, uint32(mv<<(uint(j)%32))+uint32(_consts[51])))
	v4 = *(*int64)(unsafe.Add(a, uint32(mw<<(uint(j)%32))+uint32(_consts[52])))
	v5 = *(*int64)(unsafe.Add(a, uint32(mx<<(uint(j)%32))+uint32(_consts[53])))
	v6 = *(*int64)(unsafe.Add(a, uint32(my<<(uint(j)%32))+uint32(_consts[58])))
	v7 = *(*int64)(unsafe.Add(a, uint32(mz<<(uint(j)%32))+uint32(_consts[54])))
	v8 = *(*int64)(unsafe.Add(a, uint32(mA<<(uint(j)%32))+uint32(_consts[56])))
	v9 = *(*int64)(unsafe.Add(a, uint32(mB<<(uint(j)%32))+uint32(_consts[55])))
	gR = gQ ^ (v2 ^ (v3 ^ (v4 ^ (v5 ^ (v6 ^ (v7 ^ (v8 ^ v9)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gR
	wa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	bZ = base.I32_wrap_i64(a7)
	wb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	wc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	wd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	we = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	wf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	wg = *(*int64)(unsafe.Add(a, uint32(bW<<(uint(j)%32)&u)+uint32(_consts[54])))
	wh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	gS = wa ^ (wb ^ (wc ^ (wd ^ (we ^ (wf ^ (wg ^ wh))))))
	wi = *(*int64)(unsafe.Add(a, uint32(mm<<(uint(j)%32))+uint32(_consts[56])))
	wj = *(*int64)(unsafe.Add(a, uint32(mn<<(uint(j)%32))+uint32(_consts[57])))
	wk = *(*int64)(unsafe.Add(a, uint32(mo<<(uint(j)%32))+uint32(_consts[51])))
	wl = *(*int64)(unsafe.Add(a, uint32(mp<<(uint(j)%32))+uint32(_consts[52])))
	wm = *(*int64)(unsafe.Add(a, uint32(mq<<(uint(j)%32))+uint32(_consts[53])))
	wn = *(*int64)(unsafe.Add(a, uint32(mr<<(uint(j)%32))+uint32(_consts[58])))
	wo = *(*int64)(unsafe.Add(a, uint32(ms<<(uint(j)%32))+uint32(_consts[55])))
	wp = *(*int64)(unsafe.Add(a, uint32(mt<<(uint(j)%32))+uint32(_consts[54])))
	gT = gS ^ (wi ^ (wj ^ (wk ^ (wl ^ (wm ^ (wn ^ (wo ^ wp)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gT
	wq = *(*int64)(unsafe.Add(a, uint32(bY<<(uint(j)%32)&u)+uint32(_consts[54])))
	wr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	b0 = base.I32_wrap_i64(a6)
	ws = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	b1 = base.I32_wrap_i64(a5)
	wt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	wu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	wv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	ww = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	wx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	gU = wq ^ (wr ^ (ws ^ (wt ^ (wu ^ (wv ^ (ww ^ wx))))))
	wy = *(*int64)(unsafe.Add(a, uint32(me<<(uint(j)%32))+uint32(_consts[54])))
	wz = *(*int64)(unsafe.Add(a, uint32(mf<<(uint(j)%32))+uint32(_consts[55])))
	wA = *(*int64)(unsafe.Add(a, uint32(mg<<(uint(j)%32))+uint32(_consts[56])))
	wB = *(*int64)(unsafe.Add(a, uint32(mh<<(uint(j)%32))+uint32(_consts[57])))
	wC = *(*int64)(unsafe.Add(a, uint32(mi<<(uint(j)%32))+uint32(_consts[51])))
	wD = *(*int64)(unsafe.Add(a, uint32(mj<<(uint(j)%32))+uint32(_consts[52])))
	wE = *(*int64)(unsafe.Add(a, uint32(mk<<(uint(j)%32))+uint32(_consts[58])))
	wF = *(*int64)(unsafe.Add(a, uint32(ml<<(uint(j)%32))+uint32(_consts[53])))
	gV = gU ^ (wy ^ (wz ^ (wA ^ (wB ^ (wC ^ (wD ^ (wE ^ wF)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gV
	wG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	wH = *(*int64)(unsafe.Add(a, uint32(bZ<<(uint(j)%32)&u)+uint32(_consts[54])))
	wI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	wJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	wK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	wL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	wM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	wN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	gW = wG ^ (wH ^ (wI ^ (wJ ^ (wK ^ (wL ^ (wM ^ wN))))))
	wO = *(*int64)(unsafe.Add(a, uint32(l6<<(uint(j)%32))+uint32(_consts[58])))
	wP = *(*int64)(unsafe.Add(a, uint32(l7<<(uint(j)%32))+uint32(_consts[54])))
	wQ = *(*int64)(unsafe.Add(a, uint32(l8<<(uint(j)%32))+uint32(_consts[55])))
	wR = *(*int64)(unsafe.Add(a, uint32(l9<<(uint(j)%32))+uint32(_consts[56])))
	wS = *(*int64)(unsafe.Add(a, uint32(ma<<(uint(j)%32))+uint32(_consts[57])))
	wT = *(*int64)(unsafe.Add(a, uint32(mb<<(uint(j)%32))+uint32(_consts[51])))
	wU = *(*int64)(unsafe.Add(a, uint32(mc<<(uint(j)%32))+uint32(_consts[53])))
	wV = *(*int64)(unsafe.Add(a, uint32(md<<(uint(j)%32))+uint32(_consts[52])))
	gX = gW ^ (wO ^ (wP ^ (wQ ^ (wR ^ (wS ^ (wT ^ (wU ^ wV)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gX
	wW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	wX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	wY = *(*int64)(unsafe.Add(a, uint32(b0<<(uint(j)%32)&u)+uint32(_consts[54])))
	wZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	w0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	w1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	w2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	w3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	gY = wW ^ (wX ^ (wY ^ (wZ ^ (w0 ^ (w1 ^ (w2 ^ w3))))))
	w4 = *(*int64)(unsafe.Add(a, uint32(lV<<(uint(j)%32))+uint32(_consts[53])))
	w5 = *(*int64)(unsafe.Add(a, uint32(lW<<(uint(j)%32))+uint32(_consts[58])))
	w6 = *(*int64)(unsafe.Add(a, uint32(lX<<(uint(j)%32))+uint32(_consts[54])))
	w7 = *(*int64)(unsafe.Add(a, uint32(lY<<(uint(j)%32))+uint32(_consts[55])))
	w8 = *(*int64)(unsafe.Add(a, uint32(lZ<<(uint(j)%32))+uint32(_consts[56])))
	w9 = *(*int64)(unsafe.Add(a, uint32(l3<<(uint(j)%32))+uint32(_consts[57])))
	xa = *(*int64)(unsafe.Add(a, uint32(l4<<(uint(j)%32))+uint32(_consts[52])))
	xb = *(*int64)(unsafe.Add(a, uint32(l5<<(uint(j)%32))+uint32(_consts[51])))
	gZ = gY ^ (w4 ^ (w5 ^ (w6 ^ (w7 ^ (w8 ^ (w9 ^ (xa ^ xb)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gZ
	xc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	xd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	xe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	xf = *(*int64)(unsafe.Add(a, uint32(b1<<(uint(j)%32)&u)+uint32(_consts[54])))
	xg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	xh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	xi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	xj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	g0 = xc ^ (xd ^ (xe ^ (xf ^ (xg ^ (xh ^ (xi ^ xj))))))
	xk = *(*int64)(unsafe.Add(a, uint32(lN<<(uint(j)%32))+uint32(_consts[52])))
	xl = *(*int64)(unsafe.Add(a, uint32(lO<<(uint(j)%32))+uint32(_consts[53])))
	xm = *(*int64)(unsafe.Add(a, uint32(lP<<(uint(j)%32))+uint32(_consts[58])))
	xn = *(*int64)(unsafe.Add(a, uint32(lQ<<(uint(j)%32))+uint32(_consts[54])))
	xo = *(*int64)(unsafe.Add(a, uint32(lR<<(uint(j)%32))+uint32(_consts[55])))
	xp = *(*int64)(unsafe.Add(a, uint32(lS<<(uint(j)%32))+uint32(_consts[56])))
	xq = *(*int64)(unsafe.Add(a, uint32(lT<<(uint(j)%32))+uint32(_consts[51])))
	xr = *(*int64)(unsafe.Add(a, uint32(lU<<(uint(j)%32))+uint32(_consts[57])))
	g1 = g0 ^ (xk ^ (xl ^ (xm ^ (xn ^ (xo ^ (xp ^ (xq ^ xr)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g1
	xs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(aa)%32))&u)+uint32(_consts[55])))
	xt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ab)%32))&u)+uint32(_consts[56])))
	xu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ac)%32))&u)+uint32(_consts[57])))
	xv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[51])))
	xw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[52])))
	xx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[53])))
	xy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[54])))
	xz = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[54])))
	xA = *(*int64)(unsafe.Add(a, uint32(bX<<(uint(j)%32)&u)+uint32(_consts[54])))
	g2 = xs ^ (xt ^ (xu ^ (xv ^ (xw ^ (xx ^ (xy ^ (xz ^ xA)))))))
	xB = *(*int64)(unsafe.Add(a, uint32(lF<<(uint(j)%32))+uint32(_consts[55])))
	xC = *(*int64)(unsafe.Add(a, uint32(lG<<(uint(j)%32))+uint32(_consts[56])))
	xD = *(*int64)(unsafe.Add(a, uint32(lH<<(uint(j)%32))+uint32(_consts[57])))
	xE = *(*int64)(unsafe.Add(a, uint32(lI<<(uint(j)%32))+uint32(_consts[51])))
	xF = *(*int64)(unsafe.Add(a, uint32(lJ<<(uint(j)%32))+uint32(_consts[52])))
	xG = *(*int64)(unsafe.Add(a, uint32(lK<<(uint(j)%32))+uint32(_consts[53])))
	xH = *(*int64)(unsafe.Add(a, uint32(lL<<(uint(j)%32))+uint32(_consts[54])))
	xI = *(*int64)(unsafe.Add(a, uint32(lM<<(uint(j)%32))+uint32(_consts[58])))
	g3 = g2 ^ (xB ^ (xC ^ (xD ^ (xE ^ (xF ^ (xG ^ (xH ^ xI)))))))
	*(*int64)(unsafe.Add(a, uint32(e))) = g3
	dB = cr + 8
	if dB != 16464 {
		cr = dB
		a1 = g2
		a2 = gS
		a3 = gQ
		a4 = gO
		a5 = g0
		a6 = gY
		a7 = gW
		a8 = gU
		goto l
	}
	if dz != 0 {
		goto m
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(A)))
	xK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xJ ^ xK ^ g3
	xL = *(*int64)(unsafe.Add(a, uint32(A)+8))
	xM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xL ^ xM ^ gT
	xN = *(*int64)(unsafe.Add(a, uint32(A)+16))
	xO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xN ^ xO ^ gR
	xP = *(*int64)(unsafe.Add(a, uint32(A)+24))
	xQ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xP ^ xQ ^ gP
	xR = *(*int64)(unsafe.Add(a, uint32(A)+32))
	xS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xR ^ xS ^ g1
	xT = *(*int64)(unsafe.Add(a, uint32(A)+40))
	xU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = xT ^ xU ^ gZ
	xV = *(*int64)(unsafe.Add(a, uint32(A)+48))
	xW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = xV ^ xW ^ gX
	xX = *(*int64)(unsafe.Add(a, uint32(A)+56))
	xY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = xX ^ xY ^ gV
n:
	dI = dA - 1
	if dI != 0 {
		A = A - -64
		dA = dI
		goto i
	}
	dJ = K & 511
	if dJ != 0 {
		bm = J + int32(uint32(K)>>3)&536870848
		bn = dJ
		bo = 0
		J = bm
		K = bn
		aC = bo
		goto c
	}
b:
	m.StepsLeft = l
	return
g:
	if l2 == 0 {
		goto b
	}
	cK = 8
	cL = cK - I
	H = l0 - -64
	L = l1
	bh = l2
	bi = ca
o:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	aB = int32(uint32(bi) >> 3)
	if I == br {
		goto p
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bA = jc << (uint(br) % 32)
	if 9 <= uint32(bh) {
		goto q
	}
	if I != 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(H+aB))) = uint8(bA)
s:
	de = bh + bi
	if de != 512 {
		goto t
	}
	kt = m.G0
	d = kt + -64
	df = H & 7
	z = H
	dg = 1
u:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if df != 0 {
		goto v
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l0)))
	s2 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fK ^ s2
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fL ^ s3
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fM ^ s4
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s5 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fN ^ s5
	fO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	s6 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fO ^ s6
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	s7 = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fP ^ s7
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	s8 = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fQ ^ s8
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	s9 = *(*int64)(unsafe.Add(a, uint32(z)+56))
	fS = fK
	fT = fL
	fU = fM
	fV = fN
	fW = fO
	fX = fP
	fY = fQ
	fZ = fR
	f0 = fR ^ s9
w:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f0
	ck = 16384
	aT = fS
	aU = fT
	aV = fU
	aW = fV
	aX = fW
	aY = fX
	aZ = fY
	a0 = fZ
x:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ap = 29
	E = 2040
	r = 3
	ta = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	aq = 37
	tb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	ar = 45
	tc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	as = 53
	V = 56
	td = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	bJ = base.I32_wrap_i64(aW)
	i = 6
	s = 16320
	te = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(i)%32)&s)+uint32(_consts[54])))
	bK = base.I32_wrap_i64(aV)
	W = 2
	tf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(W)%32))&s)+uint32(_consts[55])))
	bL = base.I32_wrap_i64(aU)
	X = 10
	tg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(X)%32))&s)+uint32(_consts[56])))
	bM = base.I32_wrap_i64(aT)
	Y = 18
	th = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	f1 = ta ^ (tb ^ (tc ^ (td ^ (te ^ (tf ^ (tg ^ th))))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	ti = *(*int64)(unsafe.Add(a, uint32(lo<<(uint(i)%32))+uint32(_consts[51])))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	tj = *(*int64)(unsafe.Add(a, uint32(lp<<(uint(i)%32))+uint32(_consts[52])))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	tk = *(*int64)(unsafe.Add(a, uint32(lq<<(uint(i)%32))+uint32(_consts[53])))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	tl = *(*int64)(unsafe.Add(a, uint32(lr<<(uint(i)%32))+uint32(_consts[58])))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	tm = *(*int64)(unsafe.Add(a, uint32(ls<<(uint(i)%32))+uint32(_consts[54])))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	tn = *(*int64)(unsafe.Add(a, uint32(lt<<(uint(i)%32))+uint32(_consts[55])))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	to = *(*int64)(unsafe.Add(a, uint32(lu<<(uint(i)%32))+uint32(_consts[57])))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	tp = *(*int64)(unsafe.Add(a, uint32(lv<<(uint(i)%32))+uint32(_consts[56])))
	f2 = f1 ^ (ti ^ (tj ^ (tk ^ (tl ^ (tm ^ (tn ^ (to ^ tp)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f2
	bN = base.I32_wrap_i64(a0)
	tq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	tr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	ts = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	tt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	tu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	tv = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(i)%32)&s)+uint32(_consts[54])))
	tw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(W)%32))&s)+uint32(_consts[55])))
	tx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(X)%32))&s)+uint32(_consts[56])))
	f3 = tq ^ (tr ^ (ts ^ (tt ^ (tu ^ (tv ^ (tw ^ tx))))))
	ty = *(*int64)(unsafe.Add(a, uint32(lg<<(uint(i)%32))+uint32(_consts[57])))
	tz = *(*int64)(unsafe.Add(a, uint32(lh<<(uint(i)%32))+uint32(_consts[51])))
	tA = *(*int64)(unsafe.Add(a, uint32(li<<(uint(i)%32))+uint32(_consts[52])))
	tB = *(*int64)(unsafe.Add(a, uint32(lj<<(uint(i)%32))+uint32(_consts[53])))
	tC = *(*int64)(unsafe.Add(a, uint32(lk<<(uint(i)%32))+uint32(_consts[58])))
	tD = *(*int64)(unsafe.Add(a, uint32(ll<<(uint(i)%32))+uint32(_consts[54])))
	tE = *(*int64)(unsafe.Add(a, uint32(lm<<(uint(i)%32))+uint32(_consts[56])))
	tF = *(*int64)(unsafe.Add(a, uint32(ln<<(uint(i)%32))+uint32(_consts[55])))
	f4 = f3 ^ (ty ^ (tz ^ (tA ^ (tB ^ (tC ^ (tD ^ (tE ^ tF)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f4
	tG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(X)%32))&s)+uint32(_consts[56])))
	bO = base.I32_wrap_i64(aZ)
	tH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	tI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	tJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	tK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	tL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	tM = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(i)%32)&s)+uint32(_consts[54])))
	tN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(W)%32))&s)+uint32(_consts[55])))
	f5 = tG ^ (tH ^ (tI ^ (tJ ^ (tK ^ (tL ^ (tM ^ tN))))))
	tO = *(*int64)(unsafe.Add(a, uint32(k8<<(uint(i)%32))+uint32(_consts[56])))
	tP = *(*int64)(unsafe.Add(a, uint32(k9<<(uint(i)%32))+uint32(_consts[57])))
	tQ = *(*int64)(unsafe.Add(a, uint32(la<<(uint(i)%32))+uint32(_consts[51])))
	tR = *(*int64)(unsafe.Add(a, uint32(lb<<(uint(i)%32))+uint32(_consts[52])))
	tS = *(*int64)(unsafe.Add(a, uint32(lc<<(uint(i)%32))+uint32(_consts[53])))
	tT = *(*int64)(unsafe.Add(a, uint32(ld<<(uint(i)%32))+uint32(_consts[58])))
	tU = *(*int64)(unsafe.Add(a, uint32(le<<(uint(i)%32))+uint32(_consts[55])))
	tV = *(*int64)(unsafe.Add(a, uint32(lf<<(uint(i)%32))+uint32(_consts[54])))
	f6 = f5 ^ (tO ^ (tP ^ (tQ ^ (tR ^ (tS ^ (tT ^ (tU ^ tV)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f6
	tW = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(i)%32)&s)+uint32(_consts[54])))
	tX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32))&s)+uint32(_consts[55])))
	bP = base.I32_wrap_i64(aY)
	tY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(X)%32))&s)+uint32(_consts[56])))
	bQ = base.I32_wrap_i64(aX)
	tZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	t0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	t1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	t2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	t3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	f7 = tW ^ (tX ^ (tY ^ (tZ ^ (t0 ^ (t1 ^ (t2 ^ t3))))))
	t4 = *(*int64)(unsafe.Add(a, uint32(k0<<(uint(i)%32))+uint32(_consts[54])))
	t5 = *(*int64)(unsafe.Add(a, uint32(k1<<(uint(i)%32))+uint32(_consts[55])))
	t6 = *(*int64)(unsafe.Add(a, uint32(k2<<(uint(i)%32))+uint32(_consts[56])))
	t7 = *(*int64)(unsafe.Add(a, uint32(k3<<(uint(i)%32))+uint32(_consts[57])))
	t8 = *(*int64)(unsafe.Add(a, uint32(k4<<(uint(i)%32))+uint32(_consts[51])))
	t9 = *(*int64)(unsafe.Add(a, uint32(k5<<(uint(i)%32))+uint32(_consts[52])))
	ua = *(*int64)(unsafe.Add(a, uint32(k6<<(uint(i)%32))+uint32(_consts[58])))
	ub = *(*int64)(unsafe.Add(a, uint32(k7<<(uint(i)%32))+uint32(_consts[53])))
	f8 = f7 ^ (t4 ^ (t5 ^ (t6 ^ (t7 ^ (t8 ^ (t9 ^ (ua ^ ub)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f8
	uc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	ud = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(i)%32)&s)+uint32(_consts[54])))
	ue = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(W)%32))&s)+uint32(_consts[55])))
	uf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(X)%32))&s)+uint32(_consts[56])))
	ug = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	uh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	ui = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	uj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	f9 = uc ^ (ud ^ (ue ^ (uf ^ (ug ^ (uh ^ (ui ^ uj))))))
	uk = *(*int64)(unsafe.Add(a, uint32(kS<<(uint(i)%32))+uint32(_consts[58])))
	ul = *(*int64)(unsafe.Add(a, uint32(kT<<(uint(i)%32))+uint32(_consts[54])))
	um = *(*int64)(unsafe.Add(a, uint32(kU<<(uint(i)%32))+uint32(_consts[55])))
	un = *(*int64)(unsafe.Add(a, uint32(kV<<(uint(i)%32))+uint32(_consts[56])))
	uo = *(*int64)(unsafe.Add(a, uint32(kW<<(uint(i)%32))+uint32(_consts[57])))
	up = *(*int64)(unsafe.Add(a, uint32(kX<<(uint(i)%32))+uint32(_consts[51])))
	uq = *(*int64)(unsafe.Add(a, uint32(kY<<(uint(i)%32))+uint32(_consts[53])))
	ur = *(*int64)(unsafe.Add(a, uint32(kZ<<(uint(i)%32))+uint32(_consts[52])))
	ga = f9 ^ (uk ^ (ul ^ (um ^ (un ^ (uo ^ (up ^ (uq ^ ur)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ga
	us = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	ut = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	uu = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(i)%32)&s)+uint32(_consts[54])))
	uv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(W)%32))&s)+uint32(_consts[55])))
	uw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(X)%32))&s)+uint32(_consts[56])))
	ux = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	uy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	uz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	gb = us ^ (ut ^ (uu ^ (uv ^ (uw ^ (ux ^ (uy ^ uz))))))
	uA = *(*int64)(unsafe.Add(a, uint32(kK<<(uint(i)%32))+uint32(_consts[53])))
	uB = *(*int64)(unsafe.Add(a, uint32(kL<<(uint(i)%32))+uint32(_consts[58])))
	uC = *(*int64)(unsafe.Add(a, uint32(kM<<(uint(i)%32))+uint32(_consts[54])))
	uD = *(*int64)(unsafe.Add(a, uint32(kN<<(uint(i)%32))+uint32(_consts[55])))
	uE = *(*int64)(unsafe.Add(a, uint32(kO<<(uint(i)%32))+uint32(_consts[56])))
	uF = *(*int64)(unsafe.Add(a, uint32(kP<<(uint(i)%32))+uint32(_consts[57])))
	uG = *(*int64)(unsafe.Add(a, uint32(kQ<<(uint(i)%32))+uint32(_consts[52])))
	uH = *(*int64)(unsafe.Add(a, uint32(kR<<(uint(i)%32))+uint32(_consts[51])))
	gc = gb ^ (uA ^ (uB ^ (uC ^ (uD ^ (uE ^ (uF ^ (uG ^ uH)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gc
	uI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	uJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	uK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	uL = *(*int64)(unsafe.Add(a, uint32(bQ<<(uint(i)%32)&s)+uint32(_consts[54])))
	uM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(W)%32))&s)+uint32(_consts[55])))
	uN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(X)%32))&s)+uint32(_consts[56])))
	uO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	uP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	gd = uI ^ (uJ ^ (uK ^ (uL ^ (uM ^ (uN ^ (uO ^ uP))))))
	uQ = *(*int64)(unsafe.Add(a, uint32(kC<<(uint(i)%32))+uint32(_consts[52])))
	uR = *(*int64)(unsafe.Add(a, uint32(kD<<(uint(i)%32))+uint32(_consts[53])))
	uS = *(*int64)(unsafe.Add(a, uint32(kE<<(uint(i)%32))+uint32(_consts[58])))
	uT = *(*int64)(unsafe.Add(a, uint32(kF<<(uint(i)%32))+uint32(_consts[54])))
	uU = *(*int64)(unsafe.Add(a, uint32(kG<<(uint(i)%32))+uint32(_consts[55])))
	uV = *(*int64)(unsafe.Add(a, uint32(kH<<(uint(i)%32))+uint32(_consts[56])))
	uW = *(*int64)(unsafe.Add(a, uint32(kI<<(uint(i)%32))+uint32(_consts[51])))
	uX = *(*int64)(unsafe.Add(a, uint32(kJ<<(uint(i)%32))+uint32(_consts[57])))
	ge = gd ^ (uQ ^ (uR ^ (uS ^ (uT ^ (uU ^ (uV ^ (uW ^ uX)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ge
	uY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(W)%32))&s)+uint32(_consts[55])))
	uZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(X)%32))&s)+uint32(_consts[56])))
	u0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(Y)%32))&s)+uint32(_consts[57])))
	u1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[51])))
	u2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[52])))
	u3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[53])))
	u4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[54])))
	u5 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[54])))
	u6 = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(i)%32)&s)+uint32(_consts[54])))
	gf = uY ^ (uZ ^ (u0 ^ (u1 ^ (u2 ^ (u3 ^ (u4 ^ (u5 ^ u6)))))))
	u7 = *(*int64)(unsafe.Add(a, uint32(ku<<(uint(i)%32))+uint32(_consts[55])))
	u8 = *(*int64)(unsafe.Add(a, uint32(kv<<(uint(i)%32))+uint32(_consts[56])))
	u9 = *(*int64)(unsafe.Add(a, uint32(kw<<(uint(i)%32))+uint32(_consts[57])))
	va = *(*int64)(unsafe.Add(a, uint32(kx<<(uint(i)%32))+uint32(_consts[51])))
	vb = *(*int64)(unsafe.Add(a, uint32(ky<<(uint(i)%32))+uint32(_consts[52])))
	vc = *(*int64)(unsafe.Add(a, uint32(kz<<(uint(i)%32))+uint32(_consts[53])))
	vd = *(*int64)(unsafe.Add(a, uint32(kA<<(uint(i)%32))+uint32(_consts[54])))
	ve = *(*int64)(unsafe.Add(a, uint32(kB<<(uint(i)%32))+uint32(_consts[58])))
	gg = gf ^ (u7 ^ (u8 ^ (u9 ^ (va ^ (vb ^ (vc ^ (vd ^ ve)))))))
	*(*int64)(unsafe.Add(a, uint32(d))) = gg
	dh = ck + 8
	if dh != 16464 {
		ck = dh
		aT = gf
		aU = f5
		aV = f3
		aW = f1
		aX = gd
		aY = gb
		aZ = f9
		a0 = f7
		goto x
	}
	if df != 0 {
		goto y
	}
	vf = *(*int64)(unsafe.Add(a, uint32(z)))
	vg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vf ^ vg ^ gg
	vh = *(*int64)(unsafe.Add(a, uint32(z)+8))
	vi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vh ^ vi ^ f6
	vj = *(*int64)(unsafe.Add(a, uint32(z)+16))
	vk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vj ^ vk ^ f4
	vl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	vm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vl ^ vm ^ f2
	vn = *(*int64)(unsafe.Add(a, uint32(z)+32))
	vo = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vn ^ vo ^ ge
	vp = *(*int64)(unsafe.Add(a, uint32(z)+40))
	vq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = vp ^ vq ^ gc
	vr = *(*int64)(unsafe.Add(a, uint32(z)+48))
	vs = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = vr ^ vs ^ ga
	vt = *(*int64)(unsafe.Add(a, uint32(z)+56))
	vu = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = vt ^ vu ^ f8
z:
	do = dg - 1
	if do != 0 {
		z = z - -64
		dg = do
		goto u
	}
	dp = 0
	cn = dp
	dq = dp
A:
	if I == 0 {
		goto B
	}
	dr = L
	ds = 0
	dt = cn
	du = dq
	dv = bA << (uint(cL) % 32)
C:
	*(*uint8)(unsafe.Add(a, uint32(H+du))) = uint8(dv)
	co = dr
	bR = ds
	bS = dt
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bS
	if bR != 0 {
		L = co
		bh = bR
		bi = bS
		goto o
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cp
	dw = L + 1
	cq = bh - cN
	dx = cp
	goto h
f:
	goto D
p:
	cM = H + aB
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	hZ = hX | hY&int32(base.Ui32(int32(255))>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(hZ)
	cN = 8 - I
	cO = cN + bi
	if cO != 512 {
		cp = cO
		goto f
	}
	h0 = m.G0
	b = h0 + -64
	cP = H & 7
	x = H
	cQ = 1
E:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if cP != 0 {
		goto F
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l0)))
	n4 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec ^ n4
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed ^ n5
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n6 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee ^ n6
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	n7 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef ^ n7
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n8 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg ^ n8
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n9 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh ^ n9
	ei = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	oa = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei ^ oa
	ej = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ob = *(*int64)(unsafe.Add(a, uint32(x)+56))
	ek = ec
	el = ed
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ej
	es = ej ^ ob
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	cb = 16384
	aD = ek
	aE = el
	aF = em
	aG = en
	aH = eo
	aI = ep
	aJ = eq
	aK = er
H:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ah = 29
	C = 2040
	n = 3
	oc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	ai = 37
	od = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	aj = 45
	oe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	ak = 53
	N = 56
	of = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	bs = base.I32_wrap_i64(aG)
	g = 6
	o = 16320
	og = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(g)%32)&o)+uint32(_consts[54])))
	bt = base.I32_wrap_i64(aF)
	O = 2
	oh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(O)%32))&o)+uint32(_consts[55])))
	bu = base.I32_wrap_i64(aE)
	P = 10
	oi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(P)%32))&o)+uint32(_consts[56])))
	bv = base.I32_wrap_i64(aD)
	Q = 18
	oj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	et = oc ^ (od ^ (oe ^ (of ^ (og ^ (oh ^ (oi ^ oj))))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ok = *(*int64)(unsafe.Add(a, uint32(iW<<(uint(g)%32))+uint32(_consts[51])))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ol = *(*int64)(unsafe.Add(a, uint32(iX<<(uint(g)%32))+uint32(_consts[52])))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	om = *(*int64)(unsafe.Add(a, uint32(iY<<(uint(g)%32))+uint32(_consts[53])))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	on = *(*int64)(unsafe.Add(a, uint32(iZ<<(uint(g)%32))+uint32(_consts[58])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	oo = *(*int64)(unsafe.Add(a, uint32(i0<<(uint(g)%32))+uint32(_consts[54])))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	op = *(*int64)(unsafe.Add(a, uint32(i1<<(uint(g)%32))+uint32(_consts[55])))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	oq = *(*int64)(unsafe.Add(a, uint32(i2<<(uint(g)%32))+uint32(_consts[57])))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	or = *(*int64)(unsafe.Add(a, uint32(i3<<(uint(g)%32))+uint32(_consts[56])))
	eu = et ^ (ok ^ (ol ^ (om ^ (on ^ (oo ^ (op ^ (oq ^ or)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	bw = base.I32_wrap_i64(aK)
	os = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	ot = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	ou = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	ov = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	ow = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	ox = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(g)%32)&o)+uint32(_consts[54])))
	oy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(O)%32))&o)+uint32(_consts[55])))
	oz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(P)%32))&o)+uint32(_consts[56])))
	ev = os ^ (ot ^ (ou ^ (ov ^ (ow ^ (ox ^ (oy ^ oz))))))
	oA = *(*int64)(unsafe.Add(a, uint32(iO<<(uint(g)%32))+uint32(_consts[57])))
	oB = *(*int64)(unsafe.Add(a, uint32(iP<<(uint(g)%32))+uint32(_consts[51])))
	oC = *(*int64)(unsafe.Add(a, uint32(iQ<<(uint(g)%32))+uint32(_consts[52])))
	oD = *(*int64)(unsafe.Add(a, uint32(iR<<(uint(g)%32))+uint32(_consts[53])))
	oE = *(*int64)(unsafe.Add(a, uint32(iS<<(uint(g)%32))+uint32(_consts[58])))
	oF = *(*int64)(unsafe.Add(a, uint32(iT<<(uint(g)%32))+uint32(_consts[54])))
	oG = *(*int64)(unsafe.Add(a, uint32(iU<<(uint(g)%32))+uint32(_consts[56])))
	oH = *(*int64)(unsafe.Add(a, uint32(iV<<(uint(g)%32))+uint32(_consts[55])))
	ew = ev ^ (oA ^ (oB ^ (oC ^ (oD ^ (oE ^ (oF ^ (oG ^ oH)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	oI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(P)%32))&o)+uint32(_consts[56])))
	bx = base.I32_wrap_i64(aJ)
	oJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	oK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	oL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	oM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	oN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	oO = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(g)%32)&o)+uint32(_consts[54])))
	oP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(O)%32))&o)+uint32(_consts[55])))
	ex = oI ^ (oJ ^ (oK ^ (oL ^ (oM ^ (oN ^ (oO ^ oP))))))
	oQ = *(*int64)(unsafe.Add(a, uint32(iG<<(uint(g)%32))+uint32(_consts[56])))
	oR = *(*int64)(unsafe.Add(a, uint32(iH<<(uint(g)%32))+uint32(_consts[57])))
	oS = *(*int64)(unsafe.Add(a, uint32(iI<<(uint(g)%32))+uint32(_consts[51])))
	oT = *(*int64)(unsafe.Add(a, uint32(iJ<<(uint(g)%32))+uint32(_consts[52])))
	oU = *(*int64)(unsafe.Add(a, uint32(iK<<(uint(g)%32))+uint32(_consts[53])))
	oV = *(*int64)(unsafe.Add(a, uint32(iL<<(uint(g)%32))+uint32(_consts[58])))
	oW = *(*int64)(unsafe.Add(a, uint32(iM<<(uint(g)%32))+uint32(_consts[55])))
	oX = *(*int64)(unsafe.Add(a, uint32(iN<<(uint(g)%32))+uint32(_consts[54])))
	ey = ex ^ (oQ ^ (oR ^ (oS ^ (oT ^ (oU ^ (oV ^ (oW ^ oX)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	oY = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(g)%32)&o)+uint32(_consts[54])))
	oZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(O)%32))&o)+uint32(_consts[55])))
	by = base.I32_wrap_i64(aI)
	o0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(P)%32))&o)+uint32(_consts[56])))
	bz = base.I32_wrap_i64(aH)
	o1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	o2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	o3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	o4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	o5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	ez = oY ^ (oZ ^ (o0 ^ (o1 ^ (o2 ^ (o3 ^ (o4 ^ o5))))))
	o6 = *(*int64)(unsafe.Add(a, uint32(iy<<(uint(g)%32))+uint32(_consts[54])))
	o7 = *(*int64)(unsafe.Add(a, uint32(iz<<(uint(g)%32))+uint32(_consts[55])))
	o8 = *(*int64)(unsafe.Add(a, uint32(iA<<(uint(g)%32))+uint32(_consts[56])))
	o9 = *(*int64)(unsafe.Add(a, uint32(iB<<(uint(g)%32))+uint32(_consts[57])))
	pa = *(*int64)(unsafe.Add(a, uint32(iC<<(uint(g)%32))+uint32(_consts[51])))
	pb = *(*int64)(unsafe.Add(a, uint32(iD<<(uint(g)%32))+uint32(_consts[52])))
	pc = *(*int64)(unsafe.Add(a, uint32(iE<<(uint(g)%32))+uint32(_consts[58])))
	pd = *(*int64)(unsafe.Add(a, uint32(iF<<(uint(g)%32))+uint32(_consts[53])))
	eA = ez ^ (o6 ^ (o7 ^ (o8 ^ (o9 ^ (pa ^ (pb ^ (pc ^ pd)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	pe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	pf = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(g)%32)&o)+uint32(_consts[54])))
	pg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(O)%32))&o)+uint32(_consts[55])))
	ph = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(P)%32))&o)+uint32(_consts[56])))
	pi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	pj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	pk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	pl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	eB = pe ^ (pf ^ (pg ^ (ph ^ (pi ^ (pj ^ (pk ^ pl))))))
	pm = *(*int64)(unsafe.Add(a, uint32(iq<<(uint(g)%32))+uint32(_consts[58])))
	pn = *(*int64)(unsafe.Add(a, uint32(ir<<(uint(g)%32))+uint32(_consts[54])))
	po = *(*int64)(unsafe.Add(a, uint32(is<<(uint(g)%32))+uint32(_consts[55])))
	pp = *(*int64)(unsafe.Add(a, uint32(it<<(uint(g)%32))+uint32(_consts[56])))
	pq = *(*int64)(unsafe.Add(a, uint32(iu<<(uint(g)%32))+uint32(_consts[57])))
	pr = *(*int64)(unsafe.Add(a, uint32(iv<<(uint(g)%32))+uint32(_consts[51])))
	ps = *(*int64)(unsafe.Add(a, uint32(iw<<(uint(g)%32))+uint32(_consts[53])))
	pt = *(*int64)(unsafe.Add(a, uint32(ix<<(uint(g)%32))+uint32(_consts[52])))
	eC = eB ^ (pm ^ (pn ^ (po ^ (pp ^ (pq ^ (pr ^ (ps ^ pt)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	pu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	pv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	pw = *(*int64)(unsafe.Add(a, uint32(by<<(uint(g)%32)&o)+uint32(_consts[54])))
	px = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(O)%32))&o)+uint32(_consts[55])))
	py = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(P)%32))&o)+uint32(_consts[56])))
	pz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	pA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	pB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	eD = pu ^ (pv ^ (pw ^ (px ^ (py ^ (pz ^ (pA ^ pB))))))
	pC = *(*int64)(unsafe.Add(a, uint32(ii<<(uint(g)%32))+uint32(_consts[53])))
	pD = *(*int64)(unsafe.Add(a, uint32(ij<<(uint(g)%32))+uint32(_consts[58])))
	pE = *(*int64)(unsafe.Add(a, uint32(ik<<(uint(g)%32))+uint32(_consts[54])))
	pF = *(*int64)(unsafe.Add(a, uint32(il<<(uint(g)%32))+uint32(_consts[55])))
	pG = *(*int64)(unsafe.Add(a, uint32(im<<(uint(g)%32))+uint32(_consts[56])))
	pH = *(*int64)(unsafe.Add(a, uint32(in<<(uint(g)%32))+uint32(_consts[57])))
	pI = *(*int64)(unsafe.Add(a, uint32(io<<(uint(g)%32))+uint32(_consts[52])))
	pJ = *(*int64)(unsafe.Add(a, uint32(ip<<(uint(g)%32))+uint32(_consts[51])))
	eE = eD ^ (pC ^ (pD ^ (pE ^ (pF ^ (pG ^ (pH ^ (pI ^ pJ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	pK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	pL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	pM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	pN = *(*int64)(unsafe.Add(a, uint32(bz<<(uint(g)%32)&o)+uint32(_consts[54])))
	pO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(O)%32))&o)+uint32(_consts[55])))
	pP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(P)%32))&o)+uint32(_consts[56])))
	pQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	pR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	eF = pK ^ (pL ^ (pM ^ (pN ^ (pO ^ (pP ^ (pQ ^ pR))))))
	pS = *(*int64)(unsafe.Add(a, uint32(h9<<(uint(g)%32))+uint32(_consts[52])))
	pT = *(*int64)(unsafe.Add(a, uint32(ia<<(uint(g)%32))+uint32(_consts[53])))
	pU = *(*int64)(unsafe.Add(a, uint32(ib<<(uint(g)%32))+uint32(_consts[58])))
	pV = *(*int64)(unsafe.Add(a, uint32(ic<<(uint(g)%32))+uint32(_consts[54])))
	pW = *(*int64)(unsafe.Add(a, uint32(id<<(uint(g)%32))+uint32(_consts[55])))
	pX = *(*int64)(unsafe.Add(a, uint32(ie<<(uint(g)%32))+uint32(_consts[56])))
	pY = *(*int64)(unsafe.Add(a, uint32(ig<<(uint(g)%32))+uint32(_consts[51])))
	pZ = *(*int64)(unsafe.Add(a, uint32(ih<<(uint(g)%32))+uint32(_consts[57])))
	eG = eF ^ (pS ^ (pT ^ (pU ^ (pV ^ (pW ^ (pX ^ (pY ^ pZ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	p0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(O)%32))&o)+uint32(_consts[55])))
	p1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(P)%32))&o)+uint32(_consts[56])))
	p2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(Q)%32))&o)+uint32(_consts[57])))
	p3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[51])))
	p4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[52])))
	p5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[53])))
	p6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[54])))
	p7 = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[54])))
	p8 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(g)%32)&o)+uint32(_consts[54])))
	eH = p0 ^ (p1 ^ (p2 ^ (p3 ^ (p4 ^ (p5 ^ (p6 ^ (p7 ^ p8)))))))
	p9 = *(*int64)(unsafe.Add(a, uint32(h1<<(uint(g)%32))+uint32(_consts[55])))
	qa = *(*int64)(unsafe.Add(a, uint32(h2<<(uint(g)%32))+uint32(_consts[56])))
	qb = *(*int64)(unsafe.Add(a, uint32(h3<<(uint(g)%32))+uint32(_consts[57])))
	qc = *(*int64)(unsafe.Add(a, uint32(h4<<(uint(g)%32))+uint32(_consts[51])))
	qd = *(*int64)(unsafe.Add(a, uint32(h5<<(uint(g)%32))+uint32(_consts[52])))
	qe = *(*int64)(unsafe.Add(a, uint32(h6<<(uint(g)%32))+uint32(_consts[53])))
	qf = *(*int64)(unsafe.Add(a, uint32(h7<<(uint(g)%32))+uint32(_consts[54])))
	qg = *(*int64)(unsafe.Add(a, uint32(h8<<(uint(g)%32))+uint32(_consts[58])))
	eI = eH ^ (p9 ^ (qa ^ (qb ^ (qc ^ (qd ^ (qe ^ (qf ^ qg)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	cR = cb + 8
	if cR != 16464 {
		cb = cR
		aD = eH
		aE = ex
		aF = ev
		aG = et
		aH = eF
		aI = eD
		aJ = eB
		aK = ez
		goto H
	}
	if cP != 0 {
		goto I
	}
	qh = *(*int64)(unsafe.Add(a, uint32(x)))
	qi = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qh ^ qi ^ eI
	qj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	qk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qj ^ qk ^ ey
	ql = *(*int64)(unsafe.Add(a, uint32(x)+16))
	qm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ql ^ qm ^ ew
	qn = *(*int64)(unsafe.Add(a, uint32(x)+24))
	qo = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qn ^ qo ^ eu
	qp = *(*int64)(unsafe.Add(a, uint32(x)+32))
	qq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qp ^ qq ^ eG
	qr = *(*int64)(unsafe.Add(a, uint32(x)+40))
	qs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = qr ^ qs ^ eE
	qt = *(*int64)(unsafe.Add(a, uint32(x)+48))
	qu = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = qt ^ qu ^ eC
	qv = *(*int64)(unsafe.Add(a, uint32(x)+56))
	qw = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = qv ^ qw ^ eA
J:
	cY = cQ - 1
	if cY != 0 {
		x = x - -64
		cQ = cY
		goto E
	}
	cp = 0
	goto f
F:
	dX = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4 ^ n3
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5 ^ d3
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6 ^ d2
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7 ^ d1
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8 ^ d0
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d9 ^ dZ
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea ^ dY
	eb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ek = d4
	el = d5
	em = d6
	en = d7
	eo = d8
	ep = d9
	eq = ea
	er = eb
	es = eb ^ dX
	goto G
I:
	bj = -64
K:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	cS = l0 + bj
	cc = -64
	cT = cS - cc
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = x + bj
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cc))))
	cV = b + bj
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cV-cc))))
	i7 = i4 ^ (i5 ^ i6)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(i7)
	cd = 65
	cW = cS + cd
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+cd))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cV+cd))))
	jb = i8 ^ (i9 ^ ja)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(jb)
	cX = bj + 2
	if cX != 0 {
		bj = cX
		goto K
	}
	goto J
q:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ce = int32(int64(int32(uint32(jd)>>(uint(cK-br)%32))) | int64(bA))
	if I != 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(H+aB))) = uint8(ce)
M:
	cf = bi + 8
	if uint32(cf) < 512 {
		goto N
	}
	jg = m.G0
	c = jg + -64
	c0 = H & 7
	y = H
	c1 = 1
O:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if c0 != 0 {
		goto P
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l0)))
	qy = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eY ^ qy
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eZ ^ qz
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	qA = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e0 ^ qA
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	qB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e1 ^ qB
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	qC = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e2 ^ qC
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	qD = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e3 ^ qD
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e4 ^ qE
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	qF = *(*int64)(unsafe.Add(a, uint32(y)+56))
	e6 = eY
	e7 = eZ
	e8 = e0
	e9 = e1
	fa = e2
	fb = e3
	fc = e4
	fd = e5
	fe = e5 ^ qF
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fe
	cg = 16384
	aL = e6
	aM = e7
	aN = e8
	aO = e9
	aP = fa
	aQ = fb
	aR = fc
	aS = fd
R:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	al = 29
	D = 2040
	p = 3
	qG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	am = 37
	qH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	an = 45
	qI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	ao = 53
	R = 56
	qJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	bB = base.I32_wrap_i64(aO)
	h = 6
	q = 16320
	qK = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(h)%32)&q)+uint32(_consts[54])))
	bC = base.I32_wrap_i64(aN)
	S = 2
	qL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(S)%32))&q)+uint32(_consts[55])))
	bD = base.I32_wrap_i64(aM)
	T = 10
	qM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(T)%32))&q)+uint32(_consts[56])))
	bE = base.I32_wrap_i64(aL)
	U = 18
	qN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(U)%32))&q)+uint32(_consts[57])))
	ff = qG ^ (qH ^ (qI ^ (qJ ^ (qK ^ (qL ^ (qM ^ qN))))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	qO = *(*int64)(unsafe.Add(a, uint32(kb<<(uint(h)%32))+uint32(_consts[51])))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	qP = *(*int64)(unsafe.Add(a, uint32(kc<<(uint(h)%32))+uint32(_consts[52])))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	qQ = *(*int64)(unsafe.Add(a, uint32(kd<<(uint(h)%32))+uint32(_consts[53])))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	qR = *(*int64)(unsafe.Add(a, uint32(ke<<(uint(h)%32))+uint32(_consts[58])))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	qS = *(*int64)(unsafe.Add(a, uint32(kf<<(uint(h)%32))+uint32(_consts[54])))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	qT = *(*int64)(unsafe.Add(a, uint32(kg<<(uint(h)%32))+uint32(_consts[55])))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	qU = *(*int64)(unsafe.Add(a, uint32(kh<<(uint(h)%32))+uint32(_consts[57])))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	qV = *(*int64)(unsafe.Add(a, uint32(ki<<(uint(h)%32))+uint32(_consts[56])))
	fg = ff ^ (qO ^ (qP ^ (qQ ^ (qR ^ (qS ^ (qT ^ (qU ^ qV)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fg
	bF = base.I32_wrap_i64(aS)
	qW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(U)%32))&q)+uint32(_consts[57])))
	qX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	qY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	qZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	q0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	q1 = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(h)%32)&q)+uint32(_consts[54])))
	q2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(S)%32))&q)+uint32(_consts[55])))
	q3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(T)%32))&q)+uint32(_consts[56])))
	fh = qW ^ (qX ^ (qY ^ (qZ ^ (q0 ^ (q1 ^ (q2 ^ q3))))))
	q4 = *(*int64)(unsafe.Add(a, uint32(j3<<(uint(h)%32))+uint32(_consts[57])))
	q5 = *(*int64)(unsafe.Add(a, uint32(j4<<(uint(h)%32))+uint32(_consts[51])))
	q6 = *(*int64)(unsafe.Add(a, uint32(j5<<(uint(h)%32))+uint32(_consts[52])))
	q7 = *(*int64)(unsafe.Add(a, uint32(j6<<(uint(h)%32))+uint32(_consts[53])))
	q8 = *(*int64)(unsafe.Add(a, uint32(j7<<(uint(h)%32))+uint32(_consts[58])))
	q9 = *(*int64)(unsafe.Add(a, uint32(j8<<(uint(h)%32))+uint32(_consts[54])))
	ra = *(*int64)(unsafe.Add(a, uint32(j9<<(uint(h)%32))+uint32(_consts[56])))
	rb = *(*int64)(unsafe.Add(a, uint32(ka<<(uint(h)%32))+uint32(_consts[55])))
	fi = fh ^ (q4 ^ (q5 ^ (q6 ^ (q7 ^ (q8 ^ (q9 ^ (ra ^ rb)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fi
	rc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(T)%32))&q)+uint32(_consts[56])))
	bG = base.I32_wrap_i64(aR)
	rd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(U)%32))&q)+uint32(_consts[57])))
	re = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	rf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	rg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	rh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	ri = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(h)%32)&q)+uint32(_consts[54])))
	rj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(S)%32))&q)+uint32(_consts[55])))
	fj = rc ^ (rd ^ (re ^ (rf ^ (rg ^ (rh ^ (ri ^ rj))))))
	rk = *(*int64)(unsafe.Add(a, uint32(jV<<(uint(h)%32))+uint32(_consts[56])))
	rl = *(*int64)(unsafe.Add(a, uint32(jW<<(uint(h)%32))+uint32(_consts[57])))
	rm = *(*int64)(unsafe.Add(a, uint32(jX<<(uint(h)%32))+uint32(_consts[51])))
	rn = *(*int64)(unsafe.Add(a, uint32(jY<<(uint(h)%32))+uint32(_consts[52])))
	ro = *(*int64)(unsafe.Add(a, uint32(jZ<<(uint(h)%32))+uint32(_consts[53])))
	rp = *(*int64)(unsafe.Add(a, uint32(j0<<(uint(h)%32))+uint32(_consts[58])))
	rq = *(*int64)(unsafe.Add(a, uint32(j1<<(uint(h)%32))+uint32(_consts[55])))
	rr = *(*int64)(unsafe.Add(a, uint32(j2<<(uint(h)%32))+uint32(_consts[54])))
	fk = fj ^ (rk ^ (rl ^ (rm ^ (rn ^ (ro ^ (rp ^ (rq ^ rr)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	rs = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(h)%32)&q)+uint32(_consts[54])))
	rt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(S)%32))&q)+uint32(_consts[55])))
	bH = base.I32_wrap_i64(aQ)
	ru = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(T)%32))&q)+uint32(_consts[56])))
	bI = base.I32_wrap_i64(aP)
	rv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(U)%32))&q)+uint32(_consts[57])))
	rw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	rx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	ry = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	rz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	fl = rs ^ (rt ^ (ru ^ (rv ^ (rw ^ (rx ^ (ry ^ rz))))))
	rA = *(*int64)(unsafe.Add(a, uint32(jN<<(uint(h)%32))+uint32(_consts[54])))
	rB = *(*int64)(unsafe.Add(a, uint32(jO<<(uint(h)%32))+uint32(_consts[55])))
	rC = *(*int64)(unsafe.Add(a, uint32(jP<<(uint(h)%32))+uint32(_consts[56])))
	rD = *(*int64)(unsafe.Add(a, uint32(jQ<<(uint(h)%32))+uint32(_consts[57])))
	rE = *(*int64)(unsafe.Add(a, uint32(jR<<(uint(h)%32))+uint32(_consts[51])))
	rF = *(*int64)(unsafe.Add(a, uint32(jS<<(uint(h)%32))+uint32(_consts[52])))
	rG = *(*int64)(unsafe.Add(a, uint32(jT<<(uint(h)%32))+uint32(_consts[58])))
	rH = *(*int64)(unsafe.Add(a, uint32(jU<<(uint(h)%32))+uint32(_consts[53])))
	fm = fl ^ (rA ^ (rB ^ (rC ^ (rD ^ (rE ^ (rF ^ (rG ^ rH)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fm
	rI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	rJ = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(h)%32)&q)+uint32(_consts[54])))
	rK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(S)%32))&q)+uint32(_consts[55])))
	rL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(T)%32))&q)+uint32(_consts[56])))
	rM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(U)%32))&q)+uint32(_consts[57])))
	rN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	rO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	rP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	fn = rI ^ (rJ ^ (rK ^ (rL ^ (rM ^ (rN ^ (rO ^ rP))))))
	rQ = *(*int64)(unsafe.Add(a, uint32(jF<<(uint(h)%32))+uint32(_consts[58])))
	rR = *(*int64)(unsafe.Add(a, uint32(jG<<(uint(h)%32))+uint32(_consts[54])))
	rS = *(*int64)(unsafe.Add(a, uint32(jH<<(uint(h)%32))+uint32(_consts[55])))
	rT = *(*int64)(unsafe.Add(a, uint32(jI<<(uint(h)%32))+uint32(_consts[56])))
	rU = *(*int64)(unsafe.Add(a, uint32(jJ<<(uint(h)%32))+uint32(_consts[57])))
	rV = *(*int64)(unsafe.Add(a, uint32(jK<<(uint(h)%32))+uint32(_consts[51])))
	rW = *(*int64)(unsafe.Add(a, uint32(jL<<(uint(h)%32))+uint32(_consts[53])))
	rX = *(*int64)(unsafe.Add(a, uint32(jM<<(uint(h)%32))+uint32(_consts[52])))
	fo = fn ^ (rQ ^ (rR ^ (rS ^ (rT ^ (rU ^ (rV ^ (rW ^ rX)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fo
	rY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	rZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	r0 = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(h)%32)&q)+uint32(_consts[54])))
	r1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(S)%32))&q)+uint32(_consts[55])))
	r2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(T)%32))&q)+uint32(_consts[56])))
	r3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(U)%32))&q)+uint32(_consts[57])))
	r4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	r5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	fp = rY ^ (rZ ^ (r0 ^ (r1 ^ (r2 ^ (r3 ^ (r4 ^ r5))))))
	r6 = *(*int64)(unsafe.Add(a, uint32(jx<<(uint(h)%32))+uint32(_consts[53])))
	r7 = *(*int64)(unsafe.Add(a, uint32(jy<<(uint(h)%32))+uint32(_consts[58])))
	r8 = *(*int64)(unsafe.Add(a, uint32(jz<<(uint(h)%32))+uint32(_consts[54])))
	r9 = *(*int64)(unsafe.Add(a, uint32(jA<<(uint(h)%32))+uint32(_consts[55])))
	sa = *(*int64)(unsafe.Add(a, uint32(jB<<(uint(h)%32))+uint32(_consts[56])))
	sb = *(*int64)(unsafe.Add(a, uint32(jC<<(uint(h)%32))+uint32(_consts[57])))
	sc = *(*int64)(unsafe.Add(a, uint32(jD<<(uint(h)%32))+uint32(_consts[52])))
	sd = *(*int64)(unsafe.Add(a, uint32(jE<<(uint(h)%32))+uint32(_consts[51])))
	fq = fp ^ (r6 ^ (r7 ^ (r8 ^ (r9 ^ (sa ^ (sb ^ (sc ^ sd)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fq
	se = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	sf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	sg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	sh = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(h)%32)&q)+uint32(_consts[54])))
	si = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(S)%32))&q)+uint32(_consts[55])))
	sj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(T)%32))&q)+uint32(_consts[56])))
	sk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(U)%32))&q)+uint32(_consts[57])))
	sl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	fr = se ^ (sf ^ (sg ^ (sh ^ (si ^ (sj ^ (sk ^ sl))))))
	sm = *(*int64)(unsafe.Add(a, uint32(jp<<(uint(h)%32))+uint32(_consts[52])))
	sn = *(*int64)(unsafe.Add(a, uint32(jq<<(uint(h)%32))+uint32(_consts[53])))
	so = *(*int64)(unsafe.Add(a, uint32(jr<<(uint(h)%32))+uint32(_consts[58])))
	sp = *(*int64)(unsafe.Add(a, uint32(js<<(uint(h)%32))+uint32(_consts[54])))
	sq = *(*int64)(unsafe.Add(a, uint32(jt<<(uint(h)%32))+uint32(_consts[55])))
	sr = *(*int64)(unsafe.Add(a, uint32(ju<<(uint(h)%32))+uint32(_consts[56])))
	ss = *(*int64)(unsafe.Add(a, uint32(jv<<(uint(h)%32))+uint32(_consts[51])))
	st = *(*int64)(unsafe.Add(a, uint32(jw<<(uint(h)%32))+uint32(_consts[57])))
	fs = fr ^ (sm ^ (sn ^ (so ^ (sp ^ (sq ^ (sr ^ (ss ^ st)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fs
	su = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(S)%32))&q)+uint32(_consts[55])))
	sv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(T)%32))&q)+uint32(_consts[56])))
	sw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(U)%32))&q)+uint32(_consts[57])))
	sx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[51])))
	sy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[52])))
	sz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[53])))
	sA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[54])))
	sB = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[54])))
	sC = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(h)%32)&q)+uint32(_consts[54])))
	ft = su ^ (sv ^ (sw ^ (sx ^ (sy ^ (sz ^ (sA ^ (sB ^ sC)))))))
	sD = *(*int64)(unsafe.Add(a, uint32(jh<<(uint(h)%32))+uint32(_consts[55])))
	sE = *(*int64)(unsafe.Add(a, uint32(ji<<(uint(h)%32))+uint32(_consts[56])))
	sF = *(*int64)(unsafe.Add(a, uint32(jj<<(uint(h)%32))+uint32(_consts[57])))
	sG = *(*int64)(unsafe.Add(a, uint32(jk<<(uint(h)%32))+uint32(_consts[51])))
	sH = *(*int64)(unsafe.Add(a, uint32(jl<<(uint(h)%32))+uint32(_consts[52])))
	sI = *(*int64)(unsafe.Add(a, uint32(jm<<(uint(h)%32))+uint32(_consts[53])))
	sJ = *(*int64)(unsafe.Add(a, uint32(jn<<(uint(h)%32))+uint32(_consts[54])))
	sK = *(*int64)(unsafe.Add(a, uint32(jo<<(uint(h)%32))+uint32(_consts[58])))
	fu = ft ^ (sD ^ (sE ^ (sF ^ (sG ^ (sH ^ (sI ^ (sJ ^ sK)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = fu
	c2 = cg + 8
	if c2 != 16464 {
		cg = c2
		aL = ft
		aM = fj
		aN = fh
		aO = ff
		aP = fr
		aQ = fp
		aR = fn
		aS = fl
		goto R
	}
	if c0 != 0 {
		goto S
	}
	sL = *(*int64)(unsafe.Add(a, uint32(y)))
	sM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sL ^ sM ^ fu
	sN = *(*int64)(unsafe.Add(a, uint32(y)+8))
	sO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sN ^ sO ^ fk
	sP = *(*int64)(unsafe.Add(a, uint32(y)+16))
	sQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sP ^ sQ ^ fi
	sR = *(*int64)(unsafe.Add(a, uint32(y)+24))
	sS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sR ^ sS ^ fg
	sT = *(*int64)(unsafe.Add(a, uint32(y)+32))
	sU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sT ^ sU ^ fs
	sV = *(*int64)(unsafe.Add(a, uint32(y)+40))
	sW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = sV ^ sW ^ fq
	sX = *(*int64)(unsafe.Add(a, uint32(y)+48))
	sY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sX ^ sY ^ fo
	sZ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	s0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = sZ ^ s0 ^ fm
T:
	c9 = c1 - 1
	if c9 != 0 {
		y = y - -64
		c1 = c9
		goto O
	}
	cj = cf & 511
	da = 0
U:
	db = L + 1
	dc = bh - 8
	if I == 0 {
		co = db
		bR = dc
		bS = cj
		goto e
	}
	dr = db
	ds = dc
	dt = cj
	du = da
	dv = ce << (uint(cL) % 32)
	goto C
L:
	cZ = H + aB
	je = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	jf = je | int32(uint32(ce&255)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(jf)
	goto M
N:
	cj = cf
	da = aB + 1
	goto U
P:
	eJ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	qx = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eQ ^ qx
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eR ^ eP
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eS ^ eO
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eT ^ eN
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eU ^ eM
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eV ^ eL
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eW ^ eK
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e6 = eQ
	e7 = eR
	e8 = eS
	e9 = eT
	fa = eU
	fb = eV
	fc = eW
	fd = eX
	fe = eX ^ eJ
	goto Q
S:
	bk = -64
V:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	c3 = l0 + bk
	ch = -64
	c4 = c3 - ch
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c5 = y + bk
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c5-ch))))
	c6 = c + bk
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(c6-ch))))
	km = kj ^ (kk ^ kl)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(km)
	ci = 65
	c7 = c3 + ci
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c5+ci))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c6+ci))))
	kq = kn ^ (ko ^ kp)
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(kq)
	c8 = bk + 2
	if c8 != 0 {
		bk = c8
		goto V
	}
	goto T
r:
	dd = H + aB
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	ks = kr | int32(uint32(bA&255)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(ks)
	goto s
t:
	cn = de
	dq = aB + 1
	goto A
v:
	fv = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)))
	s1 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fC ^ s1
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fD ^ fB
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fE ^ fA
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fF ^ fz
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fG ^ fy
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fH ^ fx
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fI ^ fw
	fJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fS = fC
	fT = fD
	fU = fE
	fV = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fJ ^ fv
	goto w
y:
	bl = -64
W:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	di = l0 + bl
	cl = -64
	dj = di - cl
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	dk = z + bl
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(dk-cl))))
	dl = d + bl
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(dl-cl))))
	lz = lw ^ (lx ^ ly)
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(lz)
	cm = 65
	dm = di + cm
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dk+cm))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(dl+cm))))
	lD = lA ^ (lB ^ lC)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(lD)
	dn = bl + 2
	if dn != 0 {
		bl = dn
		goto W
	}
	goto z
B:
	co = L
	bR = 0
	bS = cn
	goto e
d:
	dK = int32(uint32(aC) >> 3)
	cu = 512 - aC
	if uint32(cu) <= uint32(K) {
		goto X
	}
	dV = int32(uint32(K) >> 3)
	if dV != 0 {
		goto Y
	}
Z:
	dW = J
	cz = K + aC
	cA = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cz
	if cA != 0 {
		bm = dW
		bn = cA
		bo = cz
		J = bm
		K = bn
		aC = bo
		goto c
	}
	goto b
j:
	gh = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l0)))
	vv = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gp ^ vv
	gq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gq ^ gn
	gr = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gr ^ gm
	gs = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gs ^ gl
	gt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gt ^ gk
	gu = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gu ^ gj
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gv ^ gi
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	gJ = gt
	gK = gu
	gL = gv
	gM = gw
	gN = gw ^ gh
	goto k
m:
	bp = -64
ab:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	dC = l0 + bp
	cs = -64
	dD = dC - cs
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	dE = A + bp
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dE-cs))))
	dF = e + bp
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(dF-cs))))
	mN = mK ^ (mL ^ mM)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(mN)
	ct = 65
	dG = dC + ct
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(dE+ct))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(dF+ct))))
	mR = mO ^ (mP ^ mQ)
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(mR)
	dH = bp + 2
	if dH != 0 {
		bp = dH
		goto ab
	}
	goto n
X:
	cv = int32(uint32(cu) >> 3)
	if cv != 0 {
		goto ac
	}
ad:
	mS = m.G0
	f = mS + -64
	dL = bT & 7
	B = bT
	dM = 1
ae:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if dL != 0 {
		goto af
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l0)))
	x0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hj ^ x0
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x1 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hk ^ x1
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x2 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hl ^ x2
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hm ^ x3
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x4 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hn ^ x4
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x5 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ho ^ x5
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	x6 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hp ^ x6
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x7 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	hr = hj
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hq
	hz = hq ^ x7
ag:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hz
	cw = 16384
	a9 = hr
	ba = hs
	bb = ht
	bc = hu
	bd = hv
	be = hw
	bf = hx
	bg = hy
ah:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	ax = 29
	G = 2040
	v = 3
	x8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	ay = 37
	x9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	az = 45
	ya = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	aA = 53
	ad = 56
	yb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	b2 = base.I32_wrap_i64(bc)
	k = 6
	w = 16320
	yc = *(*int64)(unsafe.Add(a, uint32(b2<<(uint(k)%32)&w)+uint32(_consts[54])))
	b3 = base.I32_wrap_i64(bb)
	ae = 2
	yd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	b4 = base.I32_wrap_i64(ba)
	af = 10
	ye = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(af)%32))&w)+uint32(_consts[56])))
	b5 = base.I32_wrap_i64(a9)
	ag = 18
	yf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	hA = x8 ^ (x9 ^ (ya ^ (yb ^ (yc ^ (yd ^ (ye ^ yf))))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	yg = *(*int64)(unsafe.Add(a, uint32(nN<<(uint(k)%32))+uint32(_consts[51])))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	yh = *(*int64)(unsafe.Add(a, uint32(nO<<(uint(k)%32))+uint32(_consts[52])))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	yi = *(*int64)(unsafe.Add(a, uint32(nP<<(uint(k)%32))+uint32(_consts[53])))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	yj = *(*int64)(unsafe.Add(a, uint32(nQ<<(uint(k)%32))+uint32(_consts[58])))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	yk = *(*int64)(unsafe.Add(a, uint32(nR<<(uint(k)%32))+uint32(_consts[54])))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	yl = *(*int64)(unsafe.Add(a, uint32(nS<<(uint(k)%32))+uint32(_consts[55])))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ym = *(*int64)(unsafe.Add(a, uint32(nT<<(uint(k)%32))+uint32(_consts[57])))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	yn = *(*int64)(unsafe.Add(a, uint32(nU<<(uint(k)%32))+uint32(_consts[56])))
	hB = hA ^ (yg ^ (yh ^ (yi ^ (yj ^ (yk ^ (yl ^ (ym ^ yn)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hB
	b6 = base.I32_wrap_i64(bg)
	yo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	yp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	yq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	yr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	ys = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	yt = *(*int64)(unsafe.Add(a, uint32(b3<<(uint(k)%32)&w)+uint32(_consts[54])))
	yu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	yv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(af)%32))&w)+uint32(_consts[56])))
	hC = yo ^ (yp ^ (yq ^ (yr ^ (ys ^ (yt ^ (yu ^ yv))))))
	yw = *(*int64)(unsafe.Add(a, uint32(nF<<(uint(k)%32))+uint32(_consts[57])))
	yx = *(*int64)(unsafe.Add(a, uint32(nG<<(uint(k)%32))+uint32(_consts[51])))
	yy = *(*int64)(unsafe.Add(a, uint32(nH<<(uint(k)%32))+uint32(_consts[52])))
	yz = *(*int64)(unsafe.Add(a, uint32(nI<<(uint(k)%32))+uint32(_consts[53])))
	yA = *(*int64)(unsafe.Add(a, uint32(nJ<<(uint(k)%32))+uint32(_consts[58])))
	yB = *(*int64)(unsafe.Add(a, uint32(nK<<(uint(k)%32))+uint32(_consts[54])))
	yC = *(*int64)(unsafe.Add(a, uint32(nL<<(uint(k)%32))+uint32(_consts[56])))
	yD = *(*int64)(unsafe.Add(a, uint32(nM<<(uint(k)%32))+uint32(_consts[55])))
	hD = hC ^ (yw ^ (yx ^ (yy ^ (yz ^ (yA ^ (yB ^ (yC ^ yD)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hD
	yE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(af)%32))&w)+uint32(_consts[56])))
	b7 = base.I32_wrap_i64(bf)
	yF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	yG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	yH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	yI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	yJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	yK = *(*int64)(unsafe.Add(a, uint32(b4<<(uint(k)%32)&w)+uint32(_consts[54])))
	yL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	hE = yE ^ (yF ^ (yG ^ (yH ^ (yI ^ (yJ ^ (yK ^ yL))))))
	yM = *(*int64)(unsafe.Add(a, uint32(nx<<(uint(k)%32))+uint32(_consts[56])))
	yN = *(*int64)(unsafe.Add(a, uint32(ny<<(uint(k)%32))+uint32(_consts[57])))
	yO = *(*int64)(unsafe.Add(a, uint32(nz<<(uint(k)%32))+uint32(_consts[51])))
	yP = *(*int64)(unsafe.Add(a, uint32(nA<<(uint(k)%32))+uint32(_consts[52])))
	yQ = *(*int64)(unsafe.Add(a, uint32(nB<<(uint(k)%32))+uint32(_consts[53])))
	yR = *(*int64)(unsafe.Add(a, uint32(nC<<(uint(k)%32))+uint32(_consts[58])))
	yS = *(*int64)(unsafe.Add(a, uint32(nD<<(uint(k)%32))+uint32(_consts[55])))
	yT = *(*int64)(unsafe.Add(a, uint32(nE<<(uint(k)%32))+uint32(_consts[54])))
	hF = hE ^ (yM ^ (yN ^ (yO ^ (yP ^ (yQ ^ (yR ^ (yS ^ yT)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	yU = *(*int64)(unsafe.Add(a, uint32(b6<<(uint(k)%32)&w)+uint32(_consts[54])))
	yV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	b8 = base.I32_wrap_i64(be)
	yW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(af)%32))&w)+uint32(_consts[56])))
	b9 = base.I32_wrap_i64(bd)
	yX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	yY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	yZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	y0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	y1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	hG = yU ^ (yV ^ (yW ^ (yX ^ (yY ^ (yZ ^ (y0 ^ y1))))))
	y2 = *(*int64)(unsafe.Add(a, uint32(np<<(uint(k)%32))+uint32(_consts[54])))
	y3 = *(*int64)(unsafe.Add(a, uint32(nq<<(uint(k)%32))+uint32(_consts[55])))
	y4 = *(*int64)(unsafe.Add(a, uint32(nr<<(uint(k)%32))+uint32(_consts[56])))
	y5 = *(*int64)(unsafe.Add(a, uint32(ns<<(uint(k)%32))+uint32(_consts[57])))
	y6 = *(*int64)(unsafe.Add(a, uint32(nt<<(uint(k)%32))+uint32(_consts[51])))
	y7 = *(*int64)(unsafe.Add(a, uint32(nu<<(uint(k)%32))+uint32(_consts[52])))
	y8 = *(*int64)(unsafe.Add(a, uint32(nv<<(uint(k)%32))+uint32(_consts[58])))
	y9 = *(*int64)(unsafe.Add(a, uint32(nw<<(uint(k)%32))+uint32(_consts[53])))
	hH = hG ^ (y2 ^ (y3 ^ (y4 ^ (y5 ^ (y6 ^ (y7 ^ (y8 ^ y9)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hH
	za = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	zb = *(*int64)(unsafe.Add(a, uint32(b7<<(uint(k)%32)&w)+uint32(_consts[54])))
	zc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	zd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(af)%32))&w)+uint32(_consts[56])))
	ze = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	zf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	zg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	zh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	hI = za ^ (zb ^ (zc ^ (zd ^ (ze ^ (zf ^ (zg ^ zh))))))
	zi = *(*int64)(unsafe.Add(a, uint32(nh<<(uint(k)%32))+uint32(_consts[58])))
	zj = *(*int64)(unsafe.Add(a, uint32(ni<<(uint(k)%32))+uint32(_consts[54])))
	zk = *(*int64)(unsafe.Add(a, uint32(nj<<(uint(k)%32))+uint32(_consts[55])))
	zl = *(*int64)(unsafe.Add(a, uint32(nk<<(uint(k)%32))+uint32(_consts[56])))
	zm = *(*int64)(unsafe.Add(a, uint32(nl<<(uint(k)%32))+uint32(_consts[57])))
	zn = *(*int64)(unsafe.Add(a, uint32(nm<<(uint(k)%32))+uint32(_consts[51])))
	zo = *(*int64)(unsafe.Add(a, uint32(nn<<(uint(k)%32))+uint32(_consts[53])))
	zp = *(*int64)(unsafe.Add(a, uint32(no<<(uint(k)%32))+uint32(_consts[52])))
	hJ = hI ^ (zi ^ (zj ^ (zk ^ (zl ^ (zm ^ (zn ^ (zo ^ zp)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hJ
	zq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	zr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	zs = *(*int64)(unsafe.Add(a, uint32(b8<<(uint(k)%32)&w)+uint32(_consts[54])))
	zt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	zu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(af)%32))&w)+uint32(_consts[56])))
	zv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	zw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	zx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	hK = zq ^ (zr ^ (zs ^ (zt ^ (zu ^ (zv ^ (zw ^ zx))))))
	zy = *(*int64)(unsafe.Add(a, uint32(m9<<(uint(k)%32))+uint32(_consts[53])))
	zz = *(*int64)(unsafe.Add(a, uint32(na<<(uint(k)%32))+uint32(_consts[58])))
	zA = *(*int64)(unsafe.Add(a, uint32(nb<<(uint(k)%32))+uint32(_consts[54])))
	zB = *(*int64)(unsafe.Add(a, uint32(nc<<(uint(k)%32))+uint32(_consts[55])))
	zC = *(*int64)(unsafe.Add(a, uint32(nd<<(uint(k)%32))+uint32(_consts[56])))
	zD = *(*int64)(unsafe.Add(a, uint32(ne<<(uint(k)%32))+uint32(_consts[57])))
	zE = *(*int64)(unsafe.Add(a, uint32(nf<<(uint(k)%32))+uint32(_consts[52])))
	zF = *(*int64)(unsafe.Add(a, uint32(ng<<(uint(k)%32))+uint32(_consts[51])))
	hL = hK ^ (zy ^ (zz ^ (zA ^ (zB ^ (zC ^ (zD ^ (zE ^ zF)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hL
	zG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	zH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	zI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	zJ = *(*int64)(unsafe.Add(a, uint32(b9<<(uint(k)%32)&w)+uint32(_consts[54])))
	zK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	zL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(af)%32))&w)+uint32(_consts[56])))
	zM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	zN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	hM = zG ^ (zH ^ (zI ^ (zJ ^ (zK ^ (zL ^ (zM ^ zN))))))
	zO = *(*int64)(unsafe.Add(a, uint32(m1<<(uint(k)%32))+uint32(_consts[52])))
	zP = *(*int64)(unsafe.Add(a, uint32(m2<<(uint(k)%32))+uint32(_consts[53])))
	zQ = *(*int64)(unsafe.Add(a, uint32(m3<<(uint(k)%32))+uint32(_consts[58])))
	zR = *(*int64)(unsafe.Add(a, uint32(m4<<(uint(k)%32))+uint32(_consts[54])))
	zS = *(*int64)(unsafe.Add(a, uint32(m5<<(uint(k)%32))+uint32(_consts[55])))
	zT = *(*int64)(unsafe.Add(a, uint32(m6<<(uint(k)%32))+uint32(_consts[56])))
	zU = *(*int64)(unsafe.Add(a, uint32(m7<<(uint(k)%32))+uint32(_consts[51])))
	zV = *(*int64)(unsafe.Add(a, uint32(m8<<(uint(k)%32))+uint32(_consts[57])))
	hN = hM ^ (zO ^ (zP ^ (zQ ^ (zR ^ (zS ^ (zT ^ (zU ^ zV)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hN
	zW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ae)%32))&w)+uint32(_consts[55])))
	zX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(af)%32))&w)+uint32(_consts[56])))
	zY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ag)%32))&w)+uint32(_consts[57])))
	zZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[51])))
	z0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[52])))
	z1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[53])))
	z2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[54])))
	z3 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[54])))
	z4 = *(*int64)(unsafe.Add(a, uint32(b5<<(uint(k)%32)&w)+uint32(_consts[54])))
	hO = zW ^ (zX ^ (zY ^ (zZ ^ (z0 ^ (z1 ^ (z2 ^ (z3 ^ z4)))))))
	z5 = *(*int64)(unsafe.Add(a, uint32(mT<<(uint(k)%32))+uint32(_consts[55])))
	z6 = *(*int64)(unsafe.Add(a, uint32(mU<<(uint(k)%32))+uint32(_consts[56])))
	z7 = *(*int64)(unsafe.Add(a, uint32(mV<<(uint(k)%32))+uint32(_consts[57])))
	z8 = *(*int64)(unsafe.Add(a, uint32(mW<<(uint(k)%32))+uint32(_consts[51])))
	z9 = *(*int64)(unsafe.Add(a, uint32(mX<<(uint(k)%32))+uint32(_consts[52])))
	Aa = *(*int64)(unsafe.Add(a, uint32(mY<<(uint(k)%32))+uint32(_consts[53])))
	Ab = *(*int64)(unsafe.Add(a, uint32(mZ<<(uint(k)%32))+uint32(_consts[54])))
	Ac = *(*int64)(unsafe.Add(a, uint32(m0<<(uint(k)%32))+uint32(_consts[58])))
	hP = hO ^ (z5 ^ (z6 ^ (z7 ^ (z8 ^ (z9 ^ (Aa ^ (Ab ^ Ac)))))))
	*(*int64)(unsafe.Add(a, uint32(f))) = hP
	dN = cw + 8
	if dN != 16464 {
		cw = dN
		a9 = hO
		ba = hE
		bb = hC
		bc = hA
		bd = hM
		be = hK
		bf = hI
		bg = hG
		goto ah
	}
	if dL != 0 {
		goto ai
	}
	Ad = *(*int64)(unsafe.Add(a, uint32(B)))
	Ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ad ^ Ae ^ hP
	Af = *(*int64)(unsafe.Add(a, uint32(B)+8))
	Ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Af ^ Ag ^ hF
	Ah = *(*int64)(unsafe.Add(a, uint32(B)+16))
	Ai = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ah ^ Ai ^ hD
	Aj = *(*int64)(unsafe.Add(a, uint32(B)+24))
	Ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Aj ^ Ak ^ hB
	Al = *(*int64)(unsafe.Add(a, uint32(B)+32))
	Am = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Al ^ Am ^ hN
	An = *(*int64)(unsafe.Add(a, uint32(B)+40))
	Ao = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = An ^ Ao ^ hL
	Ap = *(*int64)(unsafe.Add(a, uint32(B)+48))
	Aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Ap ^ Aq ^ hJ
	Ar = *(*int64)(unsafe.Add(a, uint32(B)+56))
	As = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Ar ^ As ^ hH
aj:
	dU = dM - 1
	if dU != 0 {
		B = B - -64
		dM = dU
		goto ae
	}
	dW = J + cv
	cz = 0
	cA = K - cu
	goto aa
ac:
	base.MemoryCopy(m, dK+bT, J, cv)
	goto ad
af:
	g4 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)))
	xZ = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hb ^ xZ
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hc ^ ha
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hd ^ g9
	he = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = he ^ g8
	hf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hf ^ g7
	hg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hg ^ g6
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hh ^ g5
	hi = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	hr = hb
	hs = hc
	ht = hd
	hu = he
	hv = hf
	hw = hg
	hx = hh
	hy = hi
	hz = hi ^ g4
	goto ag
ai:
	bq = -64
ak:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	dO = l0 + bq
	cx = -64
	dP = dO - cx
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	dQ = B + bq
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-cx))))
	dR = f + bq
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(dR-cx))))
	nY = nV ^ (nW ^ nX)
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(nY)
	cy = 65
	dS = dO + cy
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+cy))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(dR+cy))))
	n2 = nZ ^ (n0 ^ n1)
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(n2)
	dT = bq + 2
	if dT != 0 {
		bq = dT
		goto ak
	}
	goto aj
Y:
	base.MemoryCopy(m, dK+bT, J, dV)
	goto Z
}
func Fn11390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var c6, c, E, F, G, H, I, aX, aY, aZ, c7, c8, J, a0, a1, a2 int32
	var g, t, as, K, h, a3, at, c9, da, L, N, a4, a5, i, db, dc int32
	var a6, n, a7, u, a8, O, a9, ba, au, bb, P, Q, dd, bc, de, bd int32
	var df, be, dg, bf, bg, av, aw, ax, bh, bi, bj, ay, az, d, R, bk int32
	var S, v, bl, w, bm, dh, bn, bo, bp, di, bq, br, bs, dj, bt, bu int32
	var bv, dk, bw, bx, by, bz, dl, bA, bB, bC, bD, dm, bE, bF, bG, dn int32
	var bH, bI, T, bJ, bK, bL, j, x, aA, U, k, bM, aB, do, dp, V int32
	var W, bN, bO, l, dq, dr, bP, o, bQ, y, bR, X, bS, bT, aC, bU int32
	var Y, Z, ds, bV, dt, bW, du, bX, dv, bY, bZ, b0, b1, aa, ab, b2 int32
	var b3, b4, aD, aE, ac, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var e, ad, p, q, aF, cg, ch, dw, dx, dy, z, aG, A, dz, ae, af int32
	var aH, aI, ci, cj, ck, cl, cm, aJ, cn, ag, ah, dA, dB, co, dC, cp int32
	var dD, cq, dE, dF, aK, cr, cs, ct, aL, aM, ai, aN, aO, cu, aP, aQ int32
	var aj, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, f, ak, r, s int32
	var aR, cG, cH, dG, dH, dI, B, aS, C, dJ, al, am, aT, aU, cI, cJ int32
	var cK, cL, cM, aV, cN, an, ao, dK, dL, cO, dM, cP, dN, cQ, D, cR int32
	var dO, aW, dP, ap, cS, dQ, cT, cU, dR, cV, cW, cX, cY, dS, cZ, c0 int32
	var dT, c1, c2, dU, c3, c4, c5, aq, ar int32
	c6 = m.G0
	c = c6 - 16
	m.G0 = c
	E = l2 - 8
	F = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 != 0 {
		goto q
	}
	if 8 <= l2 {
		goto r
	}
	aL = l0
	aM = l1
	ai = l2
	aN = F
	aO = G
	cu = E
s:
	if ai == 0 {
		c4 = aN
		c5 = aO
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	aj = c + 8
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cw = 16
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	cy = cx
	cz = cv
	cA = int32(uint32(cx) >> (uint(cw) % 32))
	cB = l3 + 252
	cC = int32(uint32(cv) >> (uint(cw) % 32))
	cD = 3
	cE = 5
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 65535
	f = cy & cF
	ak = cz & cF
	r = cA
	s = cB
	aR = cC
	cG = cE
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 1
	dG = *(*int32)(unsafe.Add(a, uint32(s-12)))
	dH = *(*int32)(unsafe.Add(a, uint32(s-4)))
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	B = aR<<11 | int32(uint32(aR)>>5) - (dI + ((f^r)&ak ^ f))
	aS = -1
	C = ak<<13 | int32(uint32(ak)>>3) - (dH + f&r + B&(r^aS))
	dJ = *(*int32)(unsafe.Add(a, uint32(s-8)))
	al = r<<14 | int32(uint32(r)>>2) - (dJ + f&B + C&(f^aS))
	am = 65535
	aT = B & am
	aU = f<<15 | int32(uint32(f)>>(uint(cH)%32)) - (dG + C&B + al&(aT^aS))
	cI = aU & am
	cJ = C & am
	cK = al & am
	cL = s - 16
	cM = cG - cH
	if cM != 0 {
		f = cI
		ak = cJ
		r = cK
		s = cL
		aR = aT
		cG = cM
		goto u
	}
	aV = cD - 1
	if aV != 0 {
		goto v
	}
	cQ = 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cJ | aT<<(uint(cQ)%32)
	*(*int32)(unsafe.Add(a, uint32(aj))) = cI | cK<<(uint(cQ)%32)
	D = aM + ai
	cR = aM + cu
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = dO ^ aN
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = dP ^ aO
	switch ai - 1 {
	case 0:
		c3 = D
		goto c
	case 1:
		c1 = D
		goto d
	case 2:
		cZ = D
		goto e
	case 3:
		cX = D
		goto f
	case 4:
		cV = D
		goto g
	case 5:
		cT = 8
		goto h
	case 6:
		goto w
	default:
		aq = aQ
		ar = aP
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	aq = c4
	ar = c5
	goto a
q:
	if l2 < 8 {
		goto x
	}
	H = l0
	I = l1
	aX = l2
	aY = F
	aZ = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7 ^ aZ
	c8 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8 ^ aY
	J = c + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a1 = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	g = int32(uint32(a0) >> (uint(a1) % 32))
	t = a0
	as = a2
	K = int32(uint32(a2) >> (uint(a1) % 32))
	h = l3
	a3 = 3
	at = 5
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	L = -1
	N = 65535
	a4 = (da + (K&(g^L) + as + g&t)) & N
	a5 = 1
	i = a4<<(uint(a5)%32) | int32(uint32(a4)>>15)
	db = *(*int32)(unsafe.Add(a, uint32(h+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a6 = (dc + K + t&(i^L) + g&i) & N
	n = a6<<2 | int32(uint32(a6)>>14)
	a7 = (db + t + g&(n^L) + i&n) & N
	u = a7<<3 | int32(uint32(a7)>>13)
	a8 = (c9 + g + i&(u^L) + u&n) & N
	O = a8<<5 | int32(uint32(a8)>>11)
	a9 = h + 16
	ba = at - a5
	if ba != 0 {
		g = O
		t = u
		as = i
		K = n
		h = a9
		at = ba
		goto i
	}
	au = a3 - 1
	if au != 0 {
		goto z
	}
	bf = 65535
	bg = 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = u&bf | O<<(uint(bg)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = i&bf | n<<(uint(bg)%32)
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = aw
	ax = 8
	bh = H + ax
	bi = I + ax
	bj = aX - ax
	if 7 < uint32(bj) {
		H = bh
		I = bi
		aX = bj
		aY = aw
		aZ = av
		goto y
	}
	ay = bh
	az = bi
	d = aw
	R = av
	bk = l2 - E&-8 - 16
	S = l2 & 7
A:
	if S == 0 {
		c4 = d
		c5 = R
		goto b
	}
	v = ay + S
	bl = ay + bk
	w = 0
	switch S - 1 {
	case 0:
		bE = w
		bF = v
		bG = d
		goto j
	case 1:
		bA = w
		bB = v
		bC = d
		goto k
	case 2:
		bw = w
		bx = v
		by = d
		goto l
	case 3:
		bt = v
		bu = d
		goto m
	case 4:
		bq = w
		br = v
		goto n
	case 5:
		bn = w
		bo = 8
		goto o
	case 6:
		goto B
	default:
		bH = d
		bI = R
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI
	T = c + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bK = 16
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	j = int32(uint32(bJ) >> (uint(bK) % 32))
	x = bJ
	aA = bL
	U = int32(uint32(bL) >> (uint(bK) % 32))
	k = l3
	bM = 3
	aB = 5
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(k+12)))
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	V = -1
	W = 65535
	bN = (dp + (U&(j^V) + aA + j&x)) & W
	bO = 1
	l = bN<<(uint(bO)%32) | int32(uint32(bN)>>15)
	dq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	dr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bP = (dr + U + x&(l^V) + j&l) & W
	o = bP<<2 | int32(uint32(bP)>>14)
	bQ = (dq + x + j&(o^V) + l&o) & W
	y = bQ<<3 | int32(uint32(bQ)>>13)
	bR = (do + j + l&(y^V) + y&o) & W
	X = bR<<5 | int32(uint32(bR)>>11)
	bS = k + 16
	bT = aB - bO
	if bT != 0 {
		j = X
		x = y
		aA = l
		U = o
		k = bS
		aB = bT
		goto p
	}
	aC = bM - 1
	if aC != 0 {
		goto D
	}
	bY = 65535
	bZ = 16
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = y&bY | X<<(uint(bZ)%32)
	*(*int32)(unsafe.Add(a, uint32(T))) = l&bY | o<<(uint(bZ)%32)
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b1
	aq = b1
	ar = b0
	goto a
x:
	ay = l0
	az = l1
	d = F
	R = G
	bk = E
	S = l2
	goto A
z:
	if au == 2 {
		goto E
	}
	bb = 5
F:
	P = 63
	Q = 2
	dd = *(*int32)(unsafe.Add(a, uint32(l3+O&P<<(uint(Q)%32))))
	bc = dd + i
	de = *(*int32)(unsafe.Add(a, uint32(l3+bc&P<<(uint(Q)%32))))
	bd = de + n
	df = *(*int32)(unsafe.Add(a, uint32(l3+bd&P<<(uint(Q)%32))))
	be = df + u
	dg = *(*int32)(unsafe.Add(a, uint32(l3+be&P<<(uint(Q)%32))))
	g = dg + O
	t = be
	as = bc
	K = bd
	h = a9
	a3 = au
	at = bb
	goto i
E:
	bb = 6
	goto F
j:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bF-1))))
	bH = bG
	bI = bE | dn ^ R
	goto C
k:
	bD = bB - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = dm<<8 | bA
	bF = bD
	bG = bC
	goto j
l:
	bz = bx - 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = dl<<16 | bw
	bB = bz
	bC = by
	goto k
m:
	bv = bt - 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = dk << 24
	bx = bv
	by = bu
	goto l
n:
	bs = br - 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bt = bs
	bu = bq | dj ^ d
	goto m
o:
	bp = bo + bl - 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = di<<8 | bn
	br = bp
	goto n
B:
	bm = 7
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bm))))
	bn = dh << 16
	bo = bm
	goto o
D:
	if aC == 2 {
		goto G
	}
	bU = 5
H:
	Y = 63
	Z = 2
	ds = *(*int32)(unsafe.Add(a, uint32(l3+X&Y<<(uint(Z)%32))))
	bV = ds + l
	dt = *(*int32)(unsafe.Add(a, uint32(l3+bV&Y<<(uint(Z)%32))))
	bW = dt + o
	du = *(*int32)(unsafe.Add(a, uint32(l3+bW&Y<<(uint(Z)%32))))
	bX = du + y
	dv = *(*int32)(unsafe.Add(a, uint32(l3+bX&Y<<(uint(Z)%32))))
	j = dv + X
	x = bX
	aA = bV
	U = bW
	k = bS
	bM = aC
	aB = bU
	goto p
G:
	bU = 6
	goto H
r:
	aa = l0
	ab = l1
	b2 = l2
	b3 = F
	b4 = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	ac = c + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b6 = 16
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b8 = b7
	b9 = b5
	ca = int32(uint32(b7) >> (uint(b6) % 32))
	cb = l3 + 252
	cc = int32(uint32(b5) >> (uint(b6) % 32))
	cd = 3
	ce = 5
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 65535
	e = b8 & cf
	ad = b9 & cf
	p = ca
	q = cb
	aF = cc
	cg = ce
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	dw = *(*int32)(unsafe.Add(a, uint32(q-12)))
	dx = *(*int32)(unsafe.Add(a, uint32(q-4)))
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	z = aF<<11 | int32(uint32(aF)>>5) - (dy + ((e^p)&ad ^ e))
	aG = -1
	A = ad<<13 | int32(uint32(ad)>>3) - (dx + e&p + z&(p^aG))
	dz = *(*int32)(unsafe.Add(a, uint32(q-8)))
	ae = p<<14 | int32(uint32(p)>>2) - (dz + e&z + A&(e^aG))
	af = 65535
	aH = z & af
	aI = e<<15 | int32(uint32(e)>>(uint(ch)%32)) - (dw + A&z + ae&(aH^aG))
	ci = aI & af
	cj = A & af
	ck = ae & af
	cl = q - 16
	cm = cg - ch
	if cm != 0 {
		e = ci
		ad = cj
		p = ck
		q = cl
		aF = aH
		cg = cm
		goto K
	}
	aJ = cd - 1
	if aJ != 0 {
		goto L
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cj | aH<<(uint(cq)%32)
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci | ck<<(uint(cq)%32)
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = b3 ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4 ^ dF
	aK = 8
	cr = aa + aK
	cs = ab + aK
	ct = b2 - aK
	if 7 < uint32(ct) {
		aa = cr
		ab = cs
		b2 = ct
		b3 = aE
		b4 = aD
		goto I
	}
	aL = cr
	aM = cs
	ai = l2 & 7
	aN = aE
	aO = aD
	cu = l2 - E&-8 - 16
	goto s
L:
	if aJ == 2 {
		goto M
	}
	cn = 5
N:
	ag = 63
	ah = 2
	dA = *(*int32)(unsafe.Add(a, uint32(l3+ae&ag<<(uint(ah)%32))))
	dB = *(*int32)(unsafe.Add(a, uint32(l3+aI&ag<<(uint(ah)%32))))
	co = 65535
	dC = *(*int32)(unsafe.Add(a, uint32(l3+A&ag<<(uint(ah)%32))))
	cp = z - dC
	dD = *(*int32)(unsafe.Add(a, uint32(l3+cp&ag<<(uint(ah)%32))))
	b8 = aI - dD
	b9 = A - dA
	ca = (ae - dB) & co
	cb = cl
	cc = cp & co
	cd = aJ
	ce = cn
	goto J
M:
	cn = 6
	goto N
v:
	if aV == 2 {
		goto O
	}
	cN = 5
P:
	an = 63
	ao = 2
	dK = *(*int32)(unsafe.Add(a, uint32(l3+al&an<<(uint(ao)%32))))
	dL = *(*int32)(unsafe.Add(a, uint32(l3+aU&an<<(uint(ao)%32))))
	cO = 65535
	dM = *(*int32)(unsafe.Add(a, uint32(l3+C&an<<(uint(ao)%32))))
	cP = B - dM
	dN = *(*int32)(unsafe.Add(a, uint32(l3+cP&an<<(uint(ao)%32))))
	cy = aU - dN
	cz = C - dK
	cA = (al - dL) & cO
	cB = cL
	cC = cP & cO
	cD = aV
	cE = cN
	goto t
O:
	cN = 6
	goto P
c:
	*(*uint8)(unsafe.Add(a, uint32(c3-1))) = uint8(ap)
	aq = aQ
	ar = aP
	goto a
d:
	c2 = c1 - 1
	dU = int32(uint32(ap) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(dU)
	c3 = c2
	goto c
e:
	c0 = cZ - 1
	dT = int32(uint32(ap) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(dT)
	c1 = c0
	goto d
f:
	cY = cX - 1
	dS = int32(uint32(ap) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(dS)
	cZ = cY
	goto e
g:
	cW = cV - 1
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(aW)
	cX = cW
	goto f
h:
	cU = cR + cT - 1
	dR = int32(uint32(aW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(dR)
	cV = cU
	goto g
w:
	cS = 7
	dQ = int32(uint32(aW) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cR+cS))) = uint8(dQ)
	cT = cS
	goto h
}
func Fn11652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, aI, j, e, aJ, aK, h, aL, aM, g, aN, aO, i, T, C int32
	var aP, aQ, aR, aS, U, aT, aU, V, k, l, p, aV, aW, aX, aY, aZ int32
	var q, a0, W, X, a1, a2, a3, a4, a5, r, a6, Y, Z, aa, s, n int32
	var ab, t, ac, u, a7, v, a8, ad, a9, ba, ae, bb, bc, af, bd, be int32
	var D, E, F, ag, G, H, ah, ai, bf, bg, aj, I, ak, al, am, an int32
	var bh, f, bi, ao, J, bj, bk, bl, bm, ap, bn, bo, bp, bq, br, bs int32
	var aq, K, bt, bu, bv, bw, ar, w, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, x, bG, as, at, au, y, o, av, z, aw, A, bH, B, bI, ax int32
	var bJ, bK, ay, bL, bM, az, bN, bO, L, N, O, aA, P, Q, aB, aC int32
	var bP, bQ, aD, R, aE, aF, aG, bR, aH, bS, d int32
	var bT, bU int64
	c = l3
	S = 0
	aI = m.G0
	j = aI - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+248))
	if aJ == S {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if 0 <= aK {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	an = l1
i:
	if an != 0 {
		d = S
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+252))
	if bh == 0 {
		goto j
	}
	f = e + 280
	if l1 == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if bq != 0 {
		goto e
	}
	d = -1
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
f:
	d = -1
	goto a
c:
	m.StepsLeft = b - 1
	Fn6420(m, k, i)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	d = -1
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1 != l2 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(c) < uint32(aL+8) {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != 0 {
		goto n
	}
o:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bU
	g = h + 280
	aN = *(*int32)(unsafe.Add(a, uint32(h)+264))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+268))
	i = c - aO - 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = 14 - T&7
	if uint32(C) <= uint32(15-aN) {
		goto p
	}
	U = -1
q:
	if U != 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+272))
	m.StepsLeft = b - 1
	Fn9149(m, g, l0+48, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	V = 8
	k = l1 + V
	l = l2 + V
	p = *(*int32)(unsafe.Add(a, uint32(h)+328))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV != 0 {
		goto s
	}
	if p != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	a4 = Fn9151(m, g, l, k, i)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto c
	}
u:
	r = *(*int32)(unsafe.Add(a, uint32(h)+268))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = 2
	if int32(uint32(a6)>>(uint(Y)%32))&14+Y == r {
		goto v
	}
	Z = 0
w:
	if Z == 0 {
		goto c
	}
	aa = l + i
	s = *(*int32)(unsafe.Add(a, uint32(h)+268))
	n = 0
	if s == n {
		goto x
	}
	ab = s & 3
	if 4 <= uint32(s) {
		goto y
	}
	F = n
	ag = n
z:
	G = j + F
	H = aa + F
	ah = ag
	ai = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aj = bf ^ bg | ah
	I = 1
	ak = ai - I
	if ak != 0 {
		G = G + I
		H = H + I
		ah = aj
		ai = ak
		goto A
	}
	al = aj
B:
	am = al & 255
C:
	if am != 0 {
		goto c
	}
	d = i
	goto a
l:
	d = -1
	goto a
m:
	d = -1
	goto a
n:
	bT = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bT
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(i)
	aP = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(aP)
	aQ = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aQ)
	aR = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(aR)
	aS = T & 191
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aS)
	if C != 0 {
		goto D
	}
E:
	U = 0
	goto q
D:
	base.MemoryCopy(m, h+281, l0+32, C)
	goto E
r:
	d = -1
	goto a
b:
	m.StepsLeft = b
	return 0
s:
	if p != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aY = Fn9150(m, g, l, k, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		d = -1
		goto a
	}
G:
	q = *(*int32)(unsafe.Add(a, uint32(h)+268))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	W = 2
	if int32(uint32(a0)>>(uint(W)%32))&14+W == q {
		goto H
	}
	X = 0
I:
	if X == 0 {
		d = -1
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+268))
	d = i + a1 + 8
	goto a
F:
	m.StepsLeft = b - 1
	aW = Fn9152(m, g, l, k, i, p)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		goto G
	}
	d = -1
	goto a
H:
	if q != 0 {
		goto J
	}
K:
	X = q
	goto I
J:
	base.MemoryCopy(m, k+i, h+296, q)
	goto K
t:
	m.StepsLeft = b - 1
	a2 = Fn9154(m, g, l, k, i, p)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto u
	}
	goto c
v:
	if r != 0 {
		goto L
	}
M:
	Z = r
	goto w
L:
	base.MemoryCopy(m, j, h+296, r)
	goto M
x:
	am = 0
	goto C
y:
	t = n
	ac = n
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = j + t
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = aa + t
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ad = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ad))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v+ad))))
	ae = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u+ae))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+ae))))
	af = 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u+af))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v+af))))
	D = ac | (a7 ^ a8) | (a9 ^ ba) | (bb ^ bc) | (bd ^ be)
	E = t + 4
	if s&-4 != E {
		t = E
		ac = D
		goto N
	}
	if ab == 0 {
		al = D
		goto B
	}
	F = E
	ag = D
	goto z
h:
	an = 0
	goto i
j:
	d = -1
	goto a
k:
	if l2 == 0 {
		goto O
	}
	if c != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn9149(m, f, l2, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	d = c
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+264))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	J = 14 - ao&7
	if uint32(J) <= uint32(15-bi) {
		goto R
	}
	ap = -1
S:
	if ap != 0 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = 1
	d = c
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(c)
	bj = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(bj)
	bk = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(bk)
	bl = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bl)
	bm = ao & 191
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bm)
	if J != 0 {
		goto T
	}
U:
	ap = 0
	goto S
T:
	base.MemoryCopy(m, e+281, l0+32, J)
	goto U
P:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if bn == 0 {
		d = -1
		goto a
	}
	goto Q
e:
	br = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if br == 0 {
		goto V
	}
W:
	w = *(*int32)(unsafe.Add(a, uint32(e)+328))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bx != 0 {
		goto X
	}
	if w != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bE = Fn9151(m, f, l2, l1, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto d
	}
Z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+268))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	as = 2
	if int32(uint32(bG)>>(uint(as)%32))&14+as == x {
		goto aa
	}
	at = 0
ab:
	if at == 0 {
		goto d
	}
	au = l0 + 48
	y = *(*int32)(unsafe.Add(a, uint32(e)+268))
	o = 0
	if y == o {
		goto ac
	}
	av = y & 3
	if 4 <= uint32(y) {
		goto ad
	}
	O = o
	aA = o
ae:
	P = j + O
	Q = au + O
	aB = aA
	aC = av
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aD = bP ^ bQ | aB
	R = 1
	aE = aC - R
	if aE != 0 {
		P = P + R
		Q = Q + R
		aB = aD
		aC = aE
		goto af
	}
	aF = aD
ag:
	aG = aF & 255
ah:
	if aG|base.B2i32(c == -1) != 0 {
		goto d
	}
	aH = c
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+252)) = 0
	d = aH
	goto a
V:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+264))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = 14 - aq&7
	if uint32(K) <= uint32(15-bs) {
		goto aj
	}
	ar = -1
ak:
	if ar != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = 1
	goto W
aj:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(c)
	bt = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(bt)
	bu = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(bu)
	bv = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bv)
	bw = aq & 191
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bw)
	if K != 0 {
		goto am
	}
an:
	ar = 0
	goto ak
am:
	base.MemoryCopy(m, e+281, l0+32, K)
	goto an
al:
	d = -1
	goto a
X:
	if w != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	bA = Fn9150(m, f, l2, l1, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA != 0 {
		d = -1
		goto a
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 1
	d = c
	goto a
ao:
	m.StepsLeft = b - 1
	by = Fn9152(m, f, l2, l1, c, w)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == 0 {
		goto ap
	}
	d = -1
	goto a
d:
	m.StepsLeft = b - 1
	Fn6420(m, l1, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	aH = -1
	goto ai
Y:
	m.StepsLeft = b - 1
	bC = Fn9154(m, f, l2, l1, c, w)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto Z
	}
	goto d
aa:
	if x != 0 {
		goto aq
	}
ar:
	at = x
	goto ab
aq:
	base.MemoryCopy(m, j, e+296, x)
	goto ar
ac:
	aG = 0
	goto ah
ad:
	z = o
	aw = o
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = j + z
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = au + z
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ax = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+ax))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B+ax))))
	ay = 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A+ay))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B+ay))))
	az = 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A+az))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(B+az))))
	L = aw | (bH ^ bI) | (bJ ^ bK) | (bL ^ bM) | (bN ^ bO)
	N = z + 4
	if y&-4 != N {
		z = N
		aw = L
		goto as
	}
	if av == 0 {
		aF = L
		goto ag
	}
	O = N
	aA = L
	goto ae
}
func Fn11673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, aI, j, e, aJ, aK, h, aL, aM, g, aN, aO, i, T, C int32
	var aP, aQ, aR, aS, U, aT, aU, V, k, l, p, aV, aW, aX, aY, aZ int32
	var q, a0, W, X, a1, a2, a3, a4, a5, r, a6, Y, Z, aa, s, n int32
	var ab, t, ac, u, a7, v, a8, ad, a9, ba, ae, bb, bc, af, bd, be int32
	var D, E, F, ag, G, H, ah, ai, bf, bg, aj, I, ak, al, am, an int32
	var bh, f, bi, ao, J, bj, bk, bl, bm, ap, bn, bo, bp, bq, br, bs int32
	var aq, K, bt, bu, bv, bw, ar, w, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, x, bG, as, at, au, y, o, av, z, aw, A, bH, B, bI, ax int32
	var bJ, bK, ay, bL, bM, az, bN, bO, L, N, O, aA, P, Q, aB, aC int32
	var bP, bQ, aD, R, aE, aF, aG, bR, aH, bS, d int32
	var bT, bU int64
	c = l3
	S = 0
	aI = m.G0
	j = aI - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aJ == S {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+304))
	if 0 <= aK {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	an = l1
i:
	if an != 0 {
		d = S
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+284))
	if bh == 0 {
		goto j
	}
	f = e + 312
	if l1 == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if bq != 0 {
		goto e
	}
	d = -1
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
f:
	d = -1
	goto a
c:
	m.StepsLeft = b - 1
	Fn6420(m, k, i)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	d = -1
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1 != l2 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if uint32(c) < uint32(aL+8) {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != 0 {
		goto n
	}
o:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bU
	g = h + 312
	aN = *(*int32)(unsafe.Add(a, uint32(h)+296))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+300))
	i = c - aO - 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = 14 - T&7
	if uint32(C) <= uint32(15-aN) {
		goto p
	}
	U = -1
q:
	if U != 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+304))
	m.StepsLeft = b - 1
	Fn9149(m, g, l0+48, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	V = 8
	k = l1 + V
	l = l2 + V
	p = *(*int32)(unsafe.Add(a, uint32(h)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV != 0 {
		goto s
	}
	if p != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	a4 = Fn9151(m, g, l, k, i)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto c
	}
u:
	r = *(*int32)(unsafe.Add(a, uint32(h)+300))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = 2
	if int32(uint32(a6)>>(uint(Y)%32))&14+Y == r {
		goto v
	}
	Z = 0
w:
	if Z == 0 {
		goto c
	}
	aa = l + i
	s = *(*int32)(unsafe.Add(a, uint32(h)+300))
	n = 0
	if s == n {
		goto x
	}
	ab = s & 3
	if 4 <= uint32(s) {
		goto y
	}
	F = n
	ag = n
z:
	G = j + F
	H = aa + F
	ah = ag
	ai = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aj = bf ^ bg | ah
	I = 1
	ak = ai - I
	if ak != 0 {
		G = G + I
		H = H + I
		ah = aj
		ai = ak
		goto A
	}
	al = aj
B:
	am = al & 255
C:
	if am != 0 {
		goto c
	}
	d = i
	goto a
l:
	d = -1
	goto a
m:
	d = -1
	goto a
n:
	bT = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bT
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(i)
	aP = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(aP)
	aQ = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aQ)
	aR = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(aR)
	aS = T & 191
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aS)
	if C != 0 {
		goto D
	}
E:
	U = 0
	goto q
D:
	base.MemoryCopy(m, h+313, l0+32, C)
	goto E
r:
	d = -1
	goto a
b:
	m.StepsLeft = b
	return 0
s:
	if p != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aY = Fn9150(m, g, l, k, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		d = -1
		goto a
	}
G:
	q = *(*int32)(unsafe.Add(a, uint32(h)+300))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	W = 2
	if int32(uint32(a0)>>(uint(W)%32))&14+W == q {
		goto H
	}
	X = 0
I:
	if X == 0 {
		d = -1
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+300))
	d = i + a1 + 8
	goto a
F:
	m.StepsLeft = b - 1
	aW = Fn9152(m, g, l, k, i, p)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		goto G
	}
	d = -1
	goto a
H:
	if q != 0 {
		goto J
	}
K:
	X = q
	goto I
J:
	base.MemoryCopy(m, k+i, h+328, q)
	goto K
t:
	m.StepsLeft = b - 1
	a2 = Fn9154(m, g, l, k, i, p)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto u
	}
	goto c
v:
	if r != 0 {
		goto L
	}
M:
	Z = r
	goto w
L:
	base.MemoryCopy(m, j, h+328, r)
	goto M
x:
	am = 0
	goto C
y:
	t = n
	ac = n
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = j + t
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = aa + t
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ad = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ad))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v+ad))))
	ae = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u+ae))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+ae))))
	af = 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u+af))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v+af))))
	D = ac | (a7 ^ a8) | (a9 ^ ba) | (bb ^ bc) | (bd ^ be)
	E = t + 4
	if s&-4 != E {
		t = E
		ac = D
		goto N
	}
	if ab == 0 {
		al = D
		goto B
	}
	F = E
	ag = D
	goto z
h:
	an = 0
	goto i
j:
	d = -1
	goto a
k:
	if l2 == 0 {
		goto O
	}
	if c != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn9149(m, f, l2, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	d = c
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+296))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	J = 14 - ao&7
	if uint32(J) <= uint32(15-bi) {
		goto R
	}
	ap = -1
S:
	if ap != 0 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = 1
	d = c
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(c)
	bj = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(bj)
	bk = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(bk)
	bl = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bl)
	bm = ao & 191
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bm)
	if J != 0 {
		goto T
	}
U:
	ap = 0
	goto S
T:
	base.MemoryCopy(m, e+313, l0+32, J)
	goto U
P:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+292))
	if bn == 0 {
		d = -1
		goto a
	}
	goto Q
e:
	br = *(*int32)(unsafe.Add(a, uint32(e)+292))
	if br == 0 {
		goto V
	}
W:
	w = *(*int32)(unsafe.Add(a, uint32(e)+360))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bx != 0 {
		goto X
	}
	if w != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bE = Fn9151(m, f, l2, l1, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto d
	}
Z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+300))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	as = 2
	if int32(uint32(bG)>>(uint(as)%32))&14+as == x {
		goto aa
	}
	at = 0
ab:
	if at == 0 {
		goto d
	}
	au = l0 + 48
	y = *(*int32)(unsafe.Add(a, uint32(e)+300))
	o = 0
	if y == o {
		goto ac
	}
	av = y & 3
	if 4 <= uint32(y) {
		goto ad
	}
	O = o
	aA = o
ae:
	P = j + O
	Q = au + O
	aB = aA
	aC = av
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aD = bP ^ bQ | aB
	R = 1
	aE = aC - R
	if aE != 0 {
		P = P + R
		Q = Q + R
		aB = aD
		aC = aE
		goto af
	}
	aF = aD
ag:
	aG = aF & 255
ah:
	if aG|base.B2i32(c == -1) != 0 {
		goto d
	}
	aH = c
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+284)) = 0
	d = aH
	goto a
V:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+296))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = 14 - aq&7
	if uint32(K) <= uint32(15-bs) {
		goto aj
	}
	ar = -1
ak:
	if ar != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = 1
	goto W
aj:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(c)
	bt = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(bt)
	bu = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(bu)
	bv = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bv)
	bw = aq & 191
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bw)
	if K != 0 {
		goto am
	}
an:
	ar = 0
	goto ak
am:
	base.MemoryCopy(m, e+313, l0+32, K)
	goto an
al:
	d = -1
	goto a
X:
	if w != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	bA = Fn9150(m, f, l2, l1, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA != 0 {
		d = -1
		goto a
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 1
	d = c
	goto a
ao:
	m.StepsLeft = b - 1
	by = Fn9152(m, f, l2, l1, c, w)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == 0 {
		goto ap
	}
	d = -1
	goto a
d:
	m.StepsLeft = b - 1
	Fn6420(m, l1, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	aH = -1
	goto ai
Y:
	m.StepsLeft = b - 1
	bC = Fn9154(m, f, l2, l1, c, w)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto Z
	}
	goto d
aa:
	if x != 0 {
		goto aq
	}
ar:
	at = x
	goto ab
aq:
	base.MemoryCopy(m, j, e+328, x)
	goto ar
ac:
	aG = 0
	goto ah
ad:
	z = o
	aw = o
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = j + z
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = au + z
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ax = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+ax))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B+ax))))
	ay = 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A+ay))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B+ay))))
	az = 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A+az))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(B+az))))
	L = aw | (bH ^ bI) | (bJ ^ bK) | (bL ^ bM) | (bN ^ bO)
	N = z + 4
	if y&-4 != N {
		z = N
		aw = L
		goto as
	}
	if av == 0 {
		aF = L
		goto ag
	}
	O = N
	aA = L
	goto ae
}
func Fn12092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, c, v, k, U, o, V, W, w, x, X, p, y, l, Y int32
	var Z, z, aa, ab, ac, q, ad, ae, A, af, ag, r, ah, ai, B, aj int32
	var ak, C, D, s, t, u, E, F, G, H, al, I, e, am, an, J int32
	var ao, K, ap, aq, ar, as, at, n, au, av, L, aw, g, ax, h, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, N, O, aJ, aK, P, d int32
	var aL, Q, aM, aN, R, aO, i, aP, aQ, aR, f, aS, aT, S, aU, aV int32
	var aW int32
	j = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-7) <= 4294967291 {
		goto j
	}
	o = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto k
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn708(m, o, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto f
	}
	s = o
	t = w
	u = 4
g:
	E = u
	F = s
	G = 9
	H = t
l:
	m.StepsLeft = b - 1
	Fn691(m, G, H, 0, E, F)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	I = 0
	m.StepsLeft = b - 1
	e = Fn11835(m, l0+80, I, 9059171, I, 3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	as = Fn11987(m, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
o:
	if n != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8243(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn23443(m, L, 2, 8607445, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
j:
	m.StepsLeft = b - 1
	Fn690(m, 3, 6)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		E = 0
		F = j
		G = v
		H = j
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if k == 3 {
		goto c
	}
	l = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch Y - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	z = 4
	m.StepsLeft = b - 1
	aa = Fn722(m, l, c+28, c+24, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	s = l
	t = z
	u = 28
	goto g
k:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	p = W
	goto f
e:
	if uint32(k) < 5 {
		goto c
	}
	q = l0 + 112
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ad == 4 {
		goto r
	}
	A = 5
	m.StepsLeft = b - 1
	af = Fn715(m, q, c+20, A)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		C = q
		D = A
		goto s
	}
t:
	if k != 6 {
		goto c
	}
	r = l0 + 128
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ah == 4 {
		goto u
	}
	B = 6
	m.StepsLeft = b - 1
	aj = Fn715(m, r, c+16, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	C = r
	D = B
s:
	s = C
	t = D
	u = 0
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	goto e
r:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	goto c
m:
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	if an == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
v:
	J = 0
	m.StepsLeft = b - 1
	Fn23443(m, J, 2, 8404466, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
h:
	m.StepsLeft = b - 1
	g = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	h = 0
	m.StepsLeft = b - 1
	ay = Fn7607(m, g, c+12, n, h, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		f = h
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aC = Fn12093(m, aA, e, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		f = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aH = Fn12094(m, aE, e, aF, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		f = h
		goto b
	}
	N = c + 8
	O = p + 16
	m.StepsLeft = b - 1
	aJ = Fn7612(m, g, 0, N, O, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn5030(m, P&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Q = d + 16
	m.StepsLeft = b - 1
	aM = Fn7612(m, g, Q, N, O, y)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(R+Q))) = uint8(aO)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aP != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4699(m, i+8)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
i:
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	m.StepsLeft = b - 1
	Fn8447(m, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11988(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8243(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	ap = Fn11986(m, K+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
	goto o
b:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = 2
	goto z
x:
	f = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn800(m, i, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, q, j, G, H, r, I, J, c, K, k, L, N, h, O int32
	var i, P, e, s, Q, t, R, S, T, u, U, v, V, W, X, Y int32
	var Z, aa, ab, w, ac, x, ad, ae, af, y, ag, ah, z, ai, aj, f int32
	var A, ak, B, al, am, an, C, ao, D, ap, aq, ar, as, at, au, av int32
	var l, aw, g int32
	var E, n, o, p int64
	F = m.G0
	d = F - 80
	m.G0 = d
	if l6 != 0 {
		goto d
	}
	q = 0
e:
	if q == 0 {
		goto f
	}
	if uint32(l3) <= 2 {
		goto g
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l
	m.StepsLeft = b - 1
	Fn13134(m, l, l, 115, l, 9023095, d - -64)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return g
d:
	q = l0
	goto e
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn13134(m, j, j, 115, j, 9023095, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		g = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if H != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	c = m.T0[J].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967296
	N = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	h = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	m.StepsLeft = b - 1
	Fn5532(m, i, i, i, 21, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 9022169
	w = 0
	m.StepsLeft = b - 1
	Fn13134(m, w, l0, 1950, w, 8524179, d+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 9022363
	r = 0
	m.StepsLeft = b - 1
	Fn13134(m, r, l0, 1951, r, 8524179, d+48)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = -1
	goto b
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l3 == 1 {
		goto n
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn13135(m, c, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13136(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = -1
	goto b
i:
	k = 0
	m.StepsLeft = b - 1
	Fn5532(m, k, k, k, 21, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u != 0 {
		goto r
	}
s:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	Y = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
p:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = Q << 2
	if t != 0 {
		goto t
	}
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
t:
	base.MemoryFill(m, s, int32(0), t)
	goto u
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = U << 2
	if v != 0 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
v:
	base.MemoryFill(m, u, int32(0), v)
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l4
	goto o
c:
	m.StepsLeft = b - 1
	y = Fn5316(m, l6)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y < 0 {
		goto x
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if f != 0 {
		goto y
	}
z:
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = y
	goto b
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8547445
	z = 0
	m.StepsLeft = b - 1
	Fn13134(m, c, z, ah, z, 8524179, d+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13136(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = -1
	goto b
y:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A != 0 {
		goto A
	}
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C != 0 {
		goto C
	}
D:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = ak << 2
	if B != 0 {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto B
E:
	base.MemoryFill(m, A, int32(0), B)
	goto F
C:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = ao << 2
	if D != 0 {
		goto G
	}
H:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto D
G:
	base.MemoryFill(m, C, int32(0), D)
	goto H
}
func Fn13362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, x, aa, h, ab, y, z, ac, ad, i, ae, af, A, ag int32
	var ah, B, j, C, ai, k, aj, ak, r, al, am, s, an, ao, D, ap int32
	var l, aq, n, ar, as, E, at, F, au, av, G, aw, f, ax, H, I int32
	var t, u, J, K, ay, az, L, o, N, p, O, P, Q, aA, R, aB int32
	var aC, aD, S, v, T, aE, w, aF, aG, aH, aI, U, V, aJ, d, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, q, aT, W, aU, X, aV, aW, aX int32
	var e int32
	var g int64
	_, _ = ac, aB
	Y = m.G0
	c = Y - 80
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch Z {
	case 0:
		goto d
	case 1:
		goto h
	default:
	}
	m.StepsLeft = b - 1
	B = Fn4552(m, l1, l5, l6)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	if ai&4 == 0 {
		s = C
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, k, ak, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if al&64 != 0 {
		s = k
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	s = k
e:
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = 0
	m.StepsLeft = b - 1
	Fn3256(m, s, an, ao, c - -64, l4, l3, D, D)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if l == 0 {
		e = l
		goto b
	}
	if l == 8 {
		goto k
	}
	U = l
l:
	V = U & 255
	switch V - 2 {
	case 0, 1:
		goto m
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
	m.StepsLeft = b - 1
	Fn4716(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aQ = Fn5591(m, aP+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l2, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if aT == q {
		e = q
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		e = q
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4982(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8763949, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c - -64
	m.StepsLeft = b - 1
	h = Fn5030(m, l6&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	y = h + 16
	if l6 != 0 {
		goto p
	}
q:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+l6))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	ac = Fn3254(m, c+16, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ae&64 != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	if ah == 0 {
		goto j
	}
	e = -1
	goto b
d:
	x = 0
	m.StepsLeft = b - 1
	Fn4521(m, x, 8763857, x)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		e = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	base.MemoryCopy(m, y, l5, l6)
	goto q
o:
	m.StepsLeft = b - 1
	Fn4523(m, 8587263, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -1
	goto b
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	d = m.T0[aJ].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn5573(m, l2, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 0
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if E != 0 {
		goto t
	}
u:
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	f = au
v:
	if n != f {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == 0 {
		goto y
	}
	R = P
z:
	m.StepsLeft = b - 1
	aB = Fn4603(m, R, c - -64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	S = aD - 16
	v = 0
	if S == v {
		w = v
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		w = v
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	w = aE
g:
	m.StepsLeft = b - 1
	aF = Fn5583(m, w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l2, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = 0
	goto b
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	U = aI
	goto l
B:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if av&255 == 2 {
		goto C
	}
	G = 46116336
D:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	f = aw
	goto v
t:
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if F != 0 {
		goto B
	}
	goto u
C:
	G = 46116384
	goto D
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ax&1 != 0 {
		goto E
	}
	L = n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(o == f)
	if o == f {
		p = N
		goto c
	}
	if o != 0 {
		L = o
		goto F
	}
	p = N
c:
	O = p
G:
	if O == 0 {
		goto A
	}
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if H == 0 {
		goto H
	}
	I = H + 1
	t = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = I - 1
	J = 0
	K = base.B2i32(u != J)
	if u == J {
		p = K
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+288))
	az = *(*int32)(unsafe.Add(a, uint32(ay+t)))
	if az != f {
		I = u
		t = t + 4
		goto I
	}
	p = K
	goto c
H:
	O = 0
	goto G
y:
	m.StepsLeft = b - 1
	Q = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = Q
	goto z
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(V == 3)
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto s
}
func Fn13791(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, x, l, aj, ak, al, e, F, y, z, G, am, n, A, an, g int32
	var H, k, B, I, h, ao, ap, C, J, aq, ar, as, b, K, L, at int32
	var N, o, O, D, P, Q, p, R, au, av, aw, ax, S, ay, az, aA int32
	var aB, q, c, T, U, V, W, X, Y, r, Z, aa, ab, ac, ad, ae int32
	var f, s, af, ag, ah, t, u, i, v, w, ai, aC, aD, j int32
	E = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	e = aj
	F = E
	y = E
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = F + 1
	m.StepsLeft = d - 1
	G = Fn13629(m, x, z)
	a = m.M
	d = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if G != 0 {
		j = G
		goto a
	}
	n = 21
	A = e + 4
	if uint32(l) < uint32(A) {
		j = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+88))
	g = an + y
	H = 8
	k = g + H
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = B | I<<(uint(H)%32)
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(h)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+304)))
	C = 0
	if base.B2i32(ap == C)|base.B2i32(I&32 == C) == C {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	b = A
	K = e + 3
	L = as << 8
h:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = L | at
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if al <= N {
		j = n
		goto a
	}
	if B&1 != 0 {
		goto i
	}
	o = 2
j:
	O = h & 8
	if O != 0 {
		D = o + 2
		goto d
	}
	if h&64 != 0 {
		D = o + 4
		goto d
	}
	D = int32(uint32(h)>>4)&8 | o
d:
	if uint32(l) < uint32(D+b) {
		j = n
		goto a
	}
	P = h & 1
	if h&2 != 0 {
		goto k
	}
	if P != 0 {
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = aB
	c = b + 2
b:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = q
	if O != 0 {
		goto m
	}
	if h&64 != 0 {
		goto n
	}
	if h&128 == 0 {
		goto o
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	f = 8
	s = 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t = base.I32_extend16_s(af<<(uint(f)%32)|int32(uint32(af)>>(uint(f)%32))) << (uint(s) % 32)
	u = base.I32_extend16_s(ag<<(uint(f)%32)|int32(uint32(ag)>>(uint(f)%32))) << (uint(s) % 32)
	i = c + f
	v = base.I32_extend16_s(ae<<(uint(f)%32)|int32(uint32(ae)>>(uint(f)%32))) << (uint(s) % 32)
	w = base.I32_extend16_s(ah<<(uint(f)%32)|int32(uint32(ah)>>(uint(f)%32))) << (uint(s) % 32)
c:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = v
	*(*int32)(unsafe.Add(a, uint32(g+24))) = u
	*(*int32)(unsafe.Add(a, uint32(g+20))) = t
	*(*int32)(unsafe.Add(a, uint32(g+16))) = w
	ai = 32
	if B&ai != 0 {
		e = i
		F = z
		y = y + ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = z
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aD + i - l
	j = 0
a:
	m.StepsLeft = d
	return j
f:
	m.StepsLeft = d
	return 0
g:
	J = e + 5
	if uint32(l) < uint32(J) {
		j = n
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	b = J
	K = A
	L = aq<<8 | ar<<16
	goto h
i:
	o = 4
	goto j
k:
	if P == 0 {
		au = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(k))) = au
		av = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		q = av
		c = b + 2
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_extend16_s(Q<<(uint(p)%32) | int32(uint32(Q)>>(uint(p)%32)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	q = base.I32_extend16_s(R<<(uint(p)%32) | int32(uint32(R)>>(uint(p)%32)))
	c = b + 4
	goto b
l:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = aw | ax<<(uint(S)%32)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = ay | az<<(uint(S)%32)
	c = b + 4
	goto b
m:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	U = 2
	V = 0
	W = 8
	X = base.I32_extend16_s(T<<(uint(W)%32)|int32(uint32(T)>>(uint(W)%32))) << (uint(U) % 32)
	t = V
	u = V
	i = c + U
	v = X
	w = X
	goto c
n:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	r = 8
	Z = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ab = 0
	t = ab
	u = ab
	i = c + 4
	v = base.I32_extend16_s(Y<<(uint(r)%32)|int32(uint32(Y)>>(uint(r)%32))) << (uint(Z) % 32)
	w = base.I32_extend16_s(aa<<(uint(r)%32)|int32(uint32(aa)>>(uint(r)%32))) << (uint(Z) % 32)
	goto c
o:
	ac = 0
	ad = 65536
	t = ac
	u = ac
	i = c
	v = ad
	w = ad
	goto c
}
func Fn14351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Z, c, n, aa, A, ab, p, t, B, ac, C, D, q, ad, u int32
	var ae, E, af, F, v, ag, ah, G, i, ai, aj, ak, H, al, I, J int32
	var K, f, am, an, L, ao, ap, w, aq, ar, N, as, at, au, av, O int32
	var P, r, s, aw, ax, ay, Q, az, x, R, d, S, g, T, aA, U int32
	var aB, aC, y, aD, V, W, aE, aF, aG, j, h, X, aH, z, Y, aI int32
	var aJ, aK, aL, o, k, l, aM, aN, aO int32
	e = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	A = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1851878757, l1, c+8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	if A != 0 {
		o = e
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + 360
	m.StepsLeft = b - 1
	B = Fn13717(m, l1, 11403744, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	if B != 0 {
		o = e
		goto d
	}
	C = p + 6
	D = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	q = C + D*12
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = ad + p
	if uint32(u) < uint32(q) {
		goto g
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ae == 1 {
		goto h
	}
	O = D
	P = q
i:
	r = 0
	m.StepsLeft = b - 1
	s = Fn13680(m, n, 20, r, O, r, c+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	m.StepsLeft = b - 1
	Q = Fn13705(m, l1, ay*12)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if Q != 0 {
		goto k
	}
	x = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if R != 0 {
		goto l
	}
	z = x
	Y = 0
m:
	m.StepsLeft = b - 1
	aI = Fn13680(m, n, 20, Y, z, s, c+12)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = aI
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*uint16)(unsafe.Add(a, uint32(l0)+358)) = uint16(aL)
	o = x
d:
	k = 0
	l = o
b:
	m.StepsLeft = b - 1
	Fn13624(m, n, l)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13624(m, n, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = c + 16
		m.StepsLeft = b
		return aO
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 145
	o = e
	goto d
h:
	m.StepsLeft = b - 1
	E = Fn13697(m, l1, q)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if E != 0 {
		o = e
		goto d
	}
	F = c + 12
	m.StepsLeft = b - 1
	v = Fn13696(m, l1, F)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = v
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah != 0 {
		k = e
		l = e
		goto b
	}
	G = 0
	m.StepsLeft = b - 1
	i = Fn13680(m, n, 12, G, v, G, F)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj != 0 {
		k = i
		l = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	H = Fn13705(m, l1, ak<<2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if H != 0 {
		k = i
		l = e
		goto b
	}
	I = 2
	J = q + v<<(uint(I)%32) + I
	if i == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if K == 0 {
		goto e
	}
	f = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn13717(m, l1, 11403804, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = f + 4
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	w = ao + (ap + p)
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	if uint32(J) <= uint32(w) {
		goto o
	}
p:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ar)
q:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	N = f + 12
	if uint32(N) < uint32(i+K*12) {
		f = N
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn13697(m, l1, C)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	av = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	O = av
	P = J
	goto i
o:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(w+aq) <= uint32(u) {
		goto q
	}
	goto p
j:
	k = r
	l = s
	goto b
k:
	k = r
	l = s
	goto b
l:
	d = s
	S = R
	g = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	T = Fn13717(m, l1, 11403776, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	if T != 0 {
		j = d
		h = g
		goto c
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if U == 0 {
		j = d
		h = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	y = aB + (aC + p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if base.B2i32(uint32(y) < uint32(P))|base.B2i32(uint32(u) < uint32(y+U)) != 0 {
		j = d
		h = g
		goto c
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aD != 1 {
		goto f
	}
	V = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if 0 <= V {
		goto f
	}
	W = V&65535 - 32768
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if uint32(aE) <= uint32(W) {
		j = d
		h = g
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+W*12))))
	if aG == 0 {
		j = d
		h = g
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	j = d + 20
	h = g + 1
c:
	X = S - 1
	if X != 0 {
		d = j
		S = X
		g = h
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	z = h
	Y = aH
	goto m
}
func Fn14364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, f, ac, ad, ae, u, l, af, ag, ah, ai, aj, ak, al, v int32
	var am, g, an, ao, w, ap, x, aq, n, e, ar, as, at, au, av, aw int32
	var y, z, A, B, C, ax, D, ay, az, h, E, F, G, H, aA, i int32
	var I, J, K, L, o, aB, j, N, O, k, P, aC, Q, aD, R, aE int32
	var S, aF, T, U, p, V, W, aG, q, aH, X, aI, r, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, s, Y, Z, d, aV, aW, t int32
	var aa int64
	ab = m.G0
	c = ab - 16
	m.G0 = c
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+852)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+844)) = aa
	f = l0 + 844
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1128418371, l1, c+12)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto j
	}
	u = 1
	l = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1161972803, l1, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		g = u
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1651273571, l1, l)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		g = u
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	v = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1935829368, l1, l)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto b
	}
	g = 3
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = g
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(an) < 8 {
		d = 3
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	switch w - 1 {
	case 0, 1:
		goto k
	case 2:
		goto l
	default:
		X = w
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	switch X {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	r = c + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1128416340, l1, r)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1161970772, l1, r)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1650745716, l1, r)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Y = aS
p:
	if Y != 0 {
		t = 0
		goto f
	}
n:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = Z
	t = Z
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
b:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV != 0 {
		goto q
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+848)) = 0
	t = d
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	g = 2
	goto c
h:
	d = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = q
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	X = aH
	goto m
l:
	m.StepsLeft = b - 1
	D = Fn13705(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if D != 0 {
		d = D
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(h+1) < uint32(az) {
		goto r
	}
	G = 0
	H = h
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(i+1) < uint32(aA) {
		goto t
	}
	K = 0
	L = i
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = L
	o = K & 65535
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(j+3) < uint32(aB) {
		goto v
	}
	k = 0
	P = j
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = P
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if G&65535 == 0 {
		goto h
	}
	Q = 3
	if base.B2i32(o != 1)&base.B2i32(o != Q)|base.B2i32(65535 < uint32(k)) != 0 {
		d = Q
		goto b
	}
	if o == 3 {
		goto x
	}
y:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn13697(m, l1, aE-8)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if S != 0 {
		d = S
		goto b
	}
	T = 8
	U = 2
	if uint32(R) < uint32(k<<(uint(U)%32)+T) {
		goto z
	}
	p = k
A:
	V = p<<2 + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = V
	m.StepsLeft = b - 1
	W = Fn13704(m, l1, V, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if W != 0 {
		d = W
		goto b
	}
	q = p
	goto e
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn13704(m, l1, ap, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av<<16|aw<<24|65536 != 196608 {
		goto B
	}
C:
	A = as<<16 | ar<<24
	if A != 0 {
		d = 3
		goto b
	}
	B = 8
	C = at<<(uint(B)%32) | au
	if uint32(C*48|B) <= uint32(n) {
		goto D
	}
	ax = base.I32_div_u_s(n-8, int32(48))
	q = ax
	goto e
B:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	z = 8
	if (y<<(uint(z)%32)|int32(uint32(y)>>(uint(z)%32))|256)&65535 != 768 {
		goto h
	}
	goto C
D:
	q = C | A
	goto e
r:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	F = 8
	G = E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))
	H = h + 2
	goto s
t:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	J = 8
	K = I<<(uint(J)%32) | int32(uint32(I)>>(uint(J)%32))
	L = i + 2
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = 16711935
	k = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
	P = j + 4
	goto w
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD | 262144
	goto y
z:
	p = int32(uint32(R-T) >> (uint(U) % 32))
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = s
	Y = s
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = ao
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = aI
	goto i
d:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = aU
	goto i
q:
	m.StepsLeft = b - 1
	Fn13706(m, l1, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn14913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, au, c, R, av, w, h, aw, ax, x, ay, S, T, F, G, U int32
	var V, az, aA, W, y, X, z, Y, aB, H, Z, aC, r, I, aD, J int32
	var aE, aF, aa, aG, aH, K, aI, ab, aJ, aK, j, k, l, n, o, aL int32
	var ac, aM, A, ad, aN, ae, aO, L, aP, aQ, aR, aS, aT, af, N, O int32
	var d, aU, aV, ag, aW, aX, aY, f, g, aZ, i, B, P, a0, s, t int32
	var C, a1, a2, a3, ah, a4, ai, a5, aj, ak, D, a6, a7, p, a8, a9 int32
	var ba, bb, al, u, bc, bd, be, am, bf, an, bg, ao, ap, E, bh, bi int32
	var q, aq, bj, bk, bl, bm, ar, v, Q, bn, bo, as, bp, bq, br, bs int32
	var at, bt, bu, bv, bw int32
	e = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-5) <= 4294967293 {
		goto p
	}
	w = l0 + 48
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 8 {
		goto q
	}
	H = h
r:
	Z = 1
	if H == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = e
	k = aC + 16
	l = 3
	n = w
	o = Z
b:
	m.StepsLeft = b - 1
	Fn691(m, l, o, k, j, n)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	if d <= 2 {
		goto t
	}
	ag = 1
	if N < d<<(uint(ag)%32) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(aY-40)))
	m.StepsLeft = b - 1
	g = Fn5033(m, d, 8, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	i = ag
	B = g
	P = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	C = i - 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if a1&4 != 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aj = ai + (a5|C)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto d
	}
	D = ak + ai
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if C == a6 {
		goto z
	}
A:
	aj = D + 12
	goto y
l:
	L = 0
	m.StepsLeft = b - 1
	Fn23443(m, L, 8192, 8758520, L)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = L
	N = aR
	O = aS
	d = aT
	goto k
B:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ad = 1
	if A&ad != 0 {
		goto C
	}
	ae = A >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = ad
	N = A
	O = ac
	d = ae
	goto k
p:
	m.StepsLeft = b - 1
	Fn690(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		j = e
		k = e
		l = 1
		n = e
		o = e
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	r = l0 - -64
	I = 9
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aD != 7 {
		goto D
	}
	J = l0 + 80
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aE == 4 {
		goto E
	}
	aa = 3
	m.StepsLeft = b - 1
	aG = Fn715(m, J, c+12, aa)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto n
	}
	j = e
	k = e
	l = I
	n = J
	o = aa
	goto b
q:
	if h == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if x == h {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ay&1 != 0 {
		goto F
	}
	W = x
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(y == h)
	if y == h {
		z = X
		goto f
	}
	if y != 0 {
		W = y
		goto G
	}
	z = X
f:
	Y = z
H:
	if Y != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[61]))
	H = aB
	goto r
F:
	S = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if S == 0 {
		goto I
	}
	T = S + 1
	F = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = T - 1
	U = 0
	V = base.B2i32(G != U)
	if G == U {
		z = V
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(az+F)))
	if aA != h {
		T = G
		F = F + 4
		goto J
	}
	z = V
	goto f
I:
	Y = 0
	goto H
s:
	j = 18
	k = e
	l = 9
	n = w
	o = Z
	goto b
D:
	j = 6
	k = e
	l = I
	n = r
	o = 2
	goto b
n:
	if R == 3 {
		goto m
	}
	K = l0 + 96
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aI - 1 {
	case 0:
		goto m
	default:
	case 3:
		goto B
	}
	ab = 4
	m.StepsLeft = b - 1
	aJ = Fn715(m, K, c+8, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto l
	}
	j = 1
	k = e
	l = I
	n = K
	o = ab
	goto b
E:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	goto n
C:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8471147, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
t:
	if af != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn698(m, 3, 8939875, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
K:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8468786, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aW = base.I32_div_s(N, int32(2))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	m.StepsLeft = b - 1
	Fn4525(m, 8468733, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
L:
	m.StepsLeft = b - 1
	Fn14504(m, f, g, d, s)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
M:
	if 0 < d {
		goto N
	}
O:
	goto g
P:
	if d <= 0 {
		goto o
	}
	v = g
	Q = d - 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(v+4)))
	as = v + 8
	bp = *(*int32)(unsafe.Add(a, uint32(as)))
	bq = *(*int32)(unsafe.Add(a, uint32(v+12)))
	m.StepsLeft = b - 1
	Fn14495(m, f, bn, bo, bp, bq, s)
	a = m.M
	b = m.StepsLeft
	v = as
	Q = Q - 1
	goto Q
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if a0 != 0 {
		goto R
	}
	s = O
S:
	switch l2 {
	case 0:
		goto M
	case 1:
		goto L
	default:
		goto P
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = 1
	s = -7
	goto S
T:
	if p != 0 {
		goto U
	}
V:
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bc&4 != 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ao = an + (bg|i)<<2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto h
	}
	E = ap + an
	bh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if i == bh {
		goto Y
	}
Z:
	ao = E + 12
	goto X
i:
	goto T
d:
	p = 0
	goto i
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(a2) <= uint32(C) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ah = a3 + C<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if a4 != 0 {
		p = ah
		goto i
	}
	goto d
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if a7 == 0 {
		p = D
		goto i
	}
	goto A
U:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if a8 == 4 {
		goto aa
	}
	m.StepsLeft = b - 1
	ba = Fn4711(m, p, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = ba
ab:
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	goto V
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	al = a9
	goto ab
ac:
	if q != 0 {
		goto ad
	}
ae:
	i = i + 2
	B = B + 8
	P = P - 1
	goto v
j:
	goto ac
h:
	q = 0
	goto j
W:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(bd) <= uint32(i) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+16))
	am = be + i<<4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bf != 0 {
		q = am
		goto j
	}
	goto h
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bi == 0 {
		q = E
		goto j
	}
	goto Z
ad:
	aq = 4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bj == aq {
		goto af
	}
	m.StepsLeft = b - 1
	bl = Fn4711(m, q, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ar = bl
ag:
	*(*int32)(unsafe.Add(a, uint32(B+aq))) = ar
	goto ae
af:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = bk
	goto ag
o:
	goto g
N:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = g + d<<3
	bt = *(*int32)(unsafe.Add(a, uint32(at-8)))
	bu = *(*int32)(unsafe.Add(a, uint32(at-4)))
	m.StepsLeft = b - 1
	Fn14495(m, f, br, bs, bt, bu, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14515(m, f, g, d, s)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn14958(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, d, ah, O, ai, z, aj, ak, P, al, am, e, an, Q, ao int32
	var R, S, ap, T, A, aq, ar, as, at, U, r, au, B, C, D, V int32
	var av, aw, n, W, ax, s, ay, az, t, aA, aB, aC, f, g, aD, o int32
	var E, aE, h, aF, p, F, aG, i, aH, aI, j, q, X, aJ, aK, u int32
	var G, aL, aM, aN int32
	var aO, H, Y, v, aP, aQ, I, aR, aS, J, k, aT, aU, aV, aW, w float64
	var l, aX, aY, aZ, a0, x, Z, aa, ab, a1 float64
	var ac, ad, K, ae, L, af, ag, y int64
	N = 0
	c = m.G0
	d = c + -64
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto i
	}
	z = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 4 {
		goto j
	}
	P = 1
	m.StepsLeft = b - 1
	al = Fn715(m, z, c+-52, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		B = z
		C = 9
		D = P
		goto d
	}
k:
	e = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch an - 5 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	Q = 2
	m.StepsLeft = b - 1
	H = Fn718(m, e, Q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_ne(H, H) != 0 {
		goto n
	}
	Y = H
o:
	v = Y
	n = 0
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch W {
	case 0, 1:
		goto q
	case 2, 3, 4:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8683153, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
m:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	v = float64(0)
	n = aw
	goto p
d:
	V = 0
	m.StepsLeft = b - 1
	Fn691(m, C, D, V, V, B)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	O = 2
	m.StepsLeft = b - 1
	Fn690(m, O, O)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		B = N
		C = 1
		D = N
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	goto k
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 10 {
		goto s
	}
	T = e
	A = R
t:
	switch A {
	case 0:
		U = 8615200
		goto h
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	at = Fn686(m, A)
	a = m.M
	b = m.StepsLeft
	r = at
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn697(m, 2, 8595879, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = e
	C = 1
	D = Q
	goto d
l:
	aO = *(*float64)(unsafe.Add(a, uint32(e)))
	Y = aO
	goto o
s:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	A = ap
	goto t
h:
	r = U
	goto e
v:
	U = 8660671
	goto h
u:
	r = 8674610
	goto e
w:
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r = as + 16
	goto e
x:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8405830, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8405850, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
c:
	if q == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4565(m, X)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = 0
	G = c + -48
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 6 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn750(m, l1, u, a1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = u + 1
	G = G + 8
	goto A
B:
	j = c + -48
	y = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(j))) = I
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = y
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = y
	q = 1
	goto c
r:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn697(m, 2, 8553355, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	if n == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	s = Fn4552(m, n, 8413626, 1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ay == 5 {
		goto E
	}
	m.StepsLeft = b - 1
	aQ = Fn4722(m, s)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = aQ
F:
	m.StepsLeft = b - 1
	t = Fn4552(m, n, 8409518, 1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto x
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aA == 5 {
		goto G
	}
	m.StepsLeft = b - 1
	aS = Fn4722(m, t)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = aS
H:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto B
	}
	f = c + -48
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	q = 1
	goto c
D:
	m.StepsLeft = b - 1
	Fn697(m, 2, 8705497, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
E:
	aP = *(*float64)(unsafe.Add(a, uint32(s)))
	I = aP
	goto F
G:
	aR = *(*float64)(unsafe.Add(a, uint32(t)))
	J = aR
	goto H
C:
	switch W - 3 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	i = c + -48
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ag
	Z = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	m.StepsLeft = b - 1
	aa = Fn23619(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aa
	m.StepsLeft = b - 1
	ab = Fn23641(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(i))) = aa
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_neg(ab)
	q = 1
	goto c
J:
	h = c + -48
	L = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = L
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = L
	l = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	aF = m.G0
	p = aF - 16
	m.G0 = p
	F = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if uint32(F) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(F) {
		goto L
	}
	m.StepsLeft = b - 1
	aG = Fn23617(m, l, p)
	a = m.M
	b = m.StepsLeft
	aY = *(*float64)(unsafe.Add(a, uint32(p)))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	a0 = Fn23642(m, aY, aZ, aG&1)
	a = m.M
	b = m.StepsLeft
	x = a0
f:
	m.G0 = p + 16
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = x
	q = 1
	goto c
I:
	g = c + -48
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	k = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	aD = m.G0
	o = aD - 16
	m.G0 = o
	E = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(E) <= 1072243195 {
		goto M
	}
	if 2146435072 <= uint32(E) {
		goto N
	}
	m.StepsLeft = b - 1
	aE = Fn23617(m, k, o)
	a = m.M
	b = m.StepsLeft
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	aW = Fn23642(m, aU, aV, aE&1)
	a = m.M
	b = m.StepsLeft
	w = aW
g:
	m.G0 = o + 16
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = w
	q = 1
	goto c
M:
	if uint32(E) < 1044381696 {
		w = k
		goto g
	}
	m.StepsLeft = b - 1
	aT = Fn23642(m, k, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	w = aT
	goto g
N:
	w = base.F64_sub(k, k)
	goto g
K:
	if uint32(F) < 1044381696 {
		x = l
		goto f
	}
	m.StepsLeft = b - 1
	aX = Fn23642(m, l, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	x = aX
	goto f
L:
	x = base.F64_sub(l, l)
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn15415(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, B, f, C, D, E, aS, aT, aU, aV, aW, g, F, G, aX, H int32
	var j, I, J, K, h, k, u, aY, L, l, N, v, O, aZ, n, P int32
	var Q, w, R, S, a0, o, x, p, q, a1, T, r, U int32
	var a2, a3, a4, i, V, a5, a6, a7, c, d, W, X, s, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, a8, ak, al, a9, ba, am, bb int64
	var bc, y, an, ao, ap, aq, ar, as, bd, be, at, au, av, aw, t, ax int64
	var bf, bg, ay, bh, bi, az, bj, aA, aB, bk, bl, aC, bm, bn, aD, bo int64
	var aE, bp, bq, aF, br, bs, aG, bt, z, aH, aI, aJ, bu, bv, aK, bw int64
	var bx, aL, by, A, aM, bz, bA, aN, bB, bC, aO, bD, aP, aQ, e int64
	aR = m.G0
	B = 16
	f = aR - B
	m.G0 = f
	if uint32(l1) <= uint32(B) {
		if 9 <= uint32(l1) {
			a2 = *(*int64)(unsafe.Add(a, uint32(l0+l1-8)))
			a3 = *(*int64)(unsafe.Add(a, uint32(l3)+48))
			a4 = *(*int64)(unsafe.Add(a, uint32(l3)+40))
			i = a2 ^ (a3 ^ a4 - l2)
			V = 0
			a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
			a6 = *(*int64)(unsafe.Add(a, uint32(l3)+32))
			a7 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
			c = a5 ^ (a6 ^ a7 + l2)
			d = 32
			W = int64(uint64(c) >> (uint(d) % 64))
			X = int64(uint64(i) >> (uint(d) % 64))
			s = 4294967295
			Y = c & s
			Z = i & s
			aa = Y * Z
			ab = int64(uint64(aa)>>(uint(d)%64)) + Y*X
			ac = Z*W + ab&s
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = i*V + V*c + W*X + int64(uint64(ab)>>(uint(d)%64)) + int64(uint64(ac)>>(uint(d)%64))
			*(*int64)(unsafe.Add(a, uint32(f))) = aa&s | ac<<(uint(d)%64)
			ad = 56
			ae = 65280
			af = 40
			ag = 16711680
			ah = 24
			ai = 4278190080
			aj = 8
			a8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
			ak = base.I64_extend_i32_u(l1) + (c<<(uint(ad)%64) | c&ae<<(uint(af)%64) | (c&ag<<(uint(ah)%64) | c&ai<<(uint(aj)%64)) | (int64(uint64(c)>>(uint(aj)%64))&ai | int64(uint64(c)>>(uint(ah)%64))&ag | (int64(uint64(c)>>(uint(af)%64))&ae | int64(uint64(c)>>(uint(ad)%64))))) + i + (a8 ^ c*i)
			al = (int64(uint64(ak)>>37) ^ ak) * 1609587791953885689
			e = int64(uint64(al)>>32) ^ al
		} else {
			if 4 <= uint32(l1) {
				a9 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
				ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
				C = base.I32_wrap_i64(l2)
				D = 16711935
				am = 32
				bb = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1-4))))
				bc = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
				y = a9 ^ ba - (base.I64_extend_i32_u(base.I32_rotr(C&D, int32(8))|base.I32_rotr(C, int32(24))&D)<<(uint(am)%64) ^ l2) ^ (bb | bc<<(uint(am)%64))
				an = -6939452855193903323
				ao = (base.I64_rotl(y, int64(49)) ^ base.I64_rotl(y, int64(24)) ^ y) * an
				ap = (base.I64_extend_i32_u(l1) + int64(uint64(ao)>>35) ^ ao) * an
				e = int64(uint64(ap)>>28) ^ ap
			} else {
				if l1 != 0 {
					E = 1
					aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-E))))
					aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>(uint(E)%32))))))
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
					aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
					aW = *(*int32)(unsafe.Add(a, uint32(l3)))
					aq = base.I64_extend_i32_u(aS|(aT<<24|aU<<16)|l1<<8) ^ (l2 + base.I64_extend_i32_u(aV^aW))
					ar = (int64(uint64(aq)>>33) ^ aq) * -4417276706812531889
					as = (int64(uint64(ar)>>29) ^ ar) * 1609587929392839161
					e = int64(uint64(as)>>32) ^ as
				} else {
					bd = *(*int64)(unsafe.Add(a, uint32(l3)+56))
					be = *(*int64)(unsafe.Add(a, uint32(l3)+64))
					at = bd ^ be ^ l2
					au = (int64(uint64(at)>>33) ^ at) * -4417276706812531889
					av = (int64(uint64(au)>>29) ^ au) * 1609587929392839161
					e = int64(uint64(av)>>32) ^ av
				}
			}
		}
	} else {
		aw = base.I64_extend_i32_u(l1) * -7046029288634856825
		if 129 <= uint32(l1) {
			t = aw
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 128 {
					break
				}
				F = l0 + g
				G = l3 + g
				ax = 0
				aX = m.G0
				H = 16
				j = aX - H
				m.G0 = j
				bf = *(*int64)(unsafe.Add(a, uint32(F)+8))
				bg = *(*int64)(unsafe.Add(a, uint32(G)+8))
				ay = bf ^ (bg - l2)
				bh = *(*int64)(unsafe.Add(a, uint32(F)))
				bi = *(*int64)(unsafe.Add(a, uint32(G)))
				az = bh ^ (bi + l2)
				m.StepsLeft = b - 1
				Fn23744(m, j, ay, ax, az, ax)
				a = m.M
				b = m.StepsLeft
				bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
				m.G0 = j + H
				t = bj ^ az*ay + t
				g = g + 16
				continue
				break
			}
			aI = (int64(uint64(t)>>37) ^ t) * 1609587791953885689
			w = 16
			R = l0 + l1 - w
			S = l3 + 119
			aJ = 0
			a0 = m.G0
			o = a0 - w
			m.G0 = o
			bu = *(*int64)(unsafe.Add(a, uint32(R)+8))
			bv = *(*int64)(unsafe.Add(a, uint32(S)+8))
			aK = bu ^ (bv - l2)
			bw = *(*int64)(unsafe.Add(a, uint32(R)))
			bx = *(*int64)(unsafe.Add(a, uint32(S)))
			aL = bw ^ (bx + l2)
			m.StepsLeft = b - 1
			Fn23744(m, o, aK, aJ, aL, aJ)
			a = m.M
			b = m.StepsLeft
			by = *(*int64)(unsafe.Add(a, uint32(o)+8))
			m.G0 = o + w
			A = by ^ aL*aK
			x = int32(uint32(l1)>>4) - 8
			p = l0 + 128
			q = l3 + 3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if x != 0 {
					aM = 0
					a1 = m.G0
					T = 16
					r = a1 - T
					m.G0 = r
					bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
					bA = *(*int64)(unsafe.Add(a, uint32(q)+8))
					aN = bz ^ (bA - l2)
					bB = *(*int64)(unsafe.Add(a, uint32(p)))
					bC = *(*int64)(unsafe.Add(a, uint32(q)))
					aO = bB ^ (bC + l2)
					m.StepsLeft = b - 1
					Fn23744(m, r, aN, aM, aO, aM)
					a = m.M
					b = m.StepsLeft
					bD = *(*int64)(unsafe.Add(a, uint32(r)+8))
					m.G0 = r + T
					U = 16
					A = bD ^ aO*aN + A
					x = x - 1
					p = p + U
					q = q + U
					continue
				}
				break
				break
			}
			aP = A + (int64(uint64(aI)>>32) ^ aI)
			aQ = (int64(uint64(aP)>>37) ^ aP) * 1609587791953885689
			e = int64(uint64(aQ)>>32) ^ aQ
		} else {
			I = 1
			J = l1 - I
			K = int32(uint32(J)>>(uint(I)%32)) & 2147483632
			aA = aw
			h = l3 + J&-32
			k = l0 + K
			u = K ^ -16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aB = 0
				aY = m.G0
				L = 16
				l = aY - L
				m.G0 = l
				bk = *(*int64)(unsafe.Add(a, uint32(k)+8))
				bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
				aC = bk ^ (bl - l2)
				bm = *(*int64)(unsafe.Add(a, uint32(k)))
				bn = *(*int64)(unsafe.Add(a, uint32(h)))
				aD = bm ^ (bn + l2)
				m.StepsLeft = b - 1
				Fn23744(m, l, aC, aB, aD, aB)
				a = m.M
				b = m.StepsLeft
				bo = *(*int64)(unsafe.Add(a, uint32(l)+8))
				m.G0 = l + L
				N = u + (l0 + l1)
				v = 16
				O = h + v
				aE = 0
				aZ = m.G0
				n = aZ - v
				m.G0 = n
				bp = *(*int64)(unsafe.Add(a, uint32(N)+8))
				bq = *(*int64)(unsafe.Add(a, uint32(O)+8))
				aF = bp ^ (bq - l2)
				br = *(*int64)(unsafe.Add(a, uint32(N)))
				bs = *(*int64)(unsafe.Add(a, uint32(O)))
				aG = br ^ (bs + l2)
				m.StepsLeft = b - 1
				Fn23744(m, n, aF, aE, aG, aE)
				a = m.M
				b = m.StepsLeft
				bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
				m.G0 = n + v
				z = bo ^ aD*aC + aA + (bt ^ aG*aF)
				P = 16
				Q = u + P
				if Q != 0 {
					aA = z
					h = h - 32
					k = k - P
					u = Q
					continue
				}
				break
				break
			}
			aH = (int64(uint64(z)>>37) ^ z) * 1609587791953885689
			e = int64(uint64(aH)>>32) ^ aH
		}
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn15789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	U = Fn23701(m, l0, 47, aW+1)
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
	aZ = Fn15782(m, l2)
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
	a2 = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn23701(m, g, 47, a2+1)
	a = m.M
	b = m.StepsLeft
	W = 46120652
	a3 = *(*int32)(unsafe.Add(a, _consts[65]))
	if a3 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[65]))
	if a4 != 0 {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if a5 == 0 {
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, _consts[65]))
	if a7 != 0 {
		goto f
	}
	a8 = 46120644
	a9 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = W
	*(*int32)(unsafe.Add(a, _consts[68])) = a9
	*(*int32)(unsafe.Add(a, _consts[65])) = W
f:
	if V != 0 {
		goto u
	}
	X = g
v:
	m.StepsLeft = b - 1
	Y = Fn15723(m, aZ, X)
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
	bc = *(*int32)(unsafe.Add(a, _consts[69]))
	if bc == 2 {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn15512(m, 46120864)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[70]))
	if be == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn15513(m, 46120864)
	a = m.M
	b = m.StepsLeft
j:
	bf = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	s = Fn15778(m, c, bf, g, l0, 8463926, 1, l2)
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
	bi = Fn15779(m, s, l2)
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
	Fn15769(m, p, l2)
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
	ab = Fn15782(m, l2)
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
	d = Fn15493(m, 8)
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
	j = Fn15775(m, l2)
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
	by = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn23701(m, g, 47, by+1)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto G
	}
	e = g
H:
	m.StepsLeft = b - 1
	bz = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn15493(m, bz+1)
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
	ax = 46120652
	bF = *(*int32)(unsafe.Add(a, _consts[65]))
	if bF != 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, _consts[65]))
	if bG != 0 {
		goto g
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if bH == 0 {
		goto P
	}
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[65]))
	if bJ != 0 {
		goto g
	}
	bK = 46120644
	bL = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ax
	*(*int32)(unsafe.Add(a, _consts[68])) = bL
	*(*int32)(unsafe.Add(a, _consts[65])) = ax
g:
	m.StepsLeft = b - 1
	G = Fn15723(m, ab, g)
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
	Fn15725(m, ab, bN, d, n+12)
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
	Fn15975(m, s+136)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, s+80)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, s+24)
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
	L = 46120652
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	if aB != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
	if aC != 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aD == 0 {
		goto U
	}
V:
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	if aF != 0 {
		goto h
	}
	aG = 46120644
	aH = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = L
	*(*int32)(unsafe.Add(a, _consts[68])) = aH
	*(*int32)(unsafe.Add(a, _consts[65])) = L
h:
	N = l1 << 2
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	if O == 0 {
		goto W
	}
	R = O
X:
	i = R
	goto b
U:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aE)
	goto V
n:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if aK == 218 {
		goto Y
	}
Z:
	S = 11521832
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	m.StepsLeft = b - 1
	Fn15769(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15780(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = 46120652
	aO = *(*int32)(unsafe.Add(a, _consts[65]))
	if aO != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, _consts[65]))
	if aP != 0 {
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aQ == 0 {
		goto ab
	}
ac:
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
	if aS != 0 {
		goto i
	}
	aT = 46120644
	aU = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = T
	*(*int32)(unsafe.Add(a, _consts[68])) = aU
	*(*int32)(unsafe.Add(a, _consts[65])) = T
i:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	i = aV
	goto b
W:
	if l1 == 0 {
		goto n
	}
	P = l1
	x = 46120992
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 11521824 {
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
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if aL == 39 {
		S = 11521824
		goto aa
	}
	goto Z
a:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	aR = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aR)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(a6)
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
	*(*int32)(unsafe.Add(a, _consts[70])) = 9059171
	m.StepsLeft = b - 1
	Fn15514(m, 24, 9959)
	a = m.M
	b = m.StepsLeft
	goto z
B:
	m.StepsLeft = b - 1
	Fn15773(m, aa)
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
	Fn15495(m, d)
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
	Fn15495(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15495(m, d)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	bI = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(bI)
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -127
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn15495(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn15495(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15495(m, d)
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
func Fn15862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn15975(m, c+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, c+88)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15818(m, c+164)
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
	h = Fn15861(m, aN, aO, o, -1, aP, o, o, W, l4)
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
	Fn15818(m, c+164)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 43373800
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aU + 20
	X = c + 144
	aV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aV)>>28))+uint32(_consts[74]))))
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
	a3 = Fn23713(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a3
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	a6 = Fn15562(m, p, a4, a5, l4)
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
	Fn15975(m, c+88)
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
	Fn15556(m, r, ae, l4)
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
	ah = Fn15815(m, ag, bg, c+af, c+16)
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
	Fn15975(m, c+24)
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
	aj = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bi)>>28))+uint32(_consts[74]))))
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
	C = Fn15861(m, bj, bk, B, -1, bl, B, B, c+164, l4)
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
	bo = Fn23713(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bo
I:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	br = Fn15562(m, ae, bp, bq, l4)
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
	bv = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bu)>>28))+uint32(_consts[74]))))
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
func Fn15901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dN, b, aY, bS, aZ, a0, a1, ab, bT, a2, a3, a4, bU, a5, a6, a7 int32
	var ac, bV, a8, a9, bW, x, ba, bX, bY, bZ, bb, bc, b0, b1, ad, ae int32
	var bd, af, be, bf, b2, y, ag, ah, z, dO, b3, b4, b5, b6, o, b7 int32
	var bg, b8, b9, dP, ca, A, cb, ai, cc, aj, ak, bh, al, bi, bj, cd int32
	var B, am, an, C, dQ, ce, cf, cg, ch, p, ci, bk, cj, ck, dR, cl int32
	var D, cm, ao, bl, bm, cn, co, ap, aq, bn, ar, bo, bp, cp, E, as int32
	var at, F, dS, cq, cr, cs, ct, q, cu, bq, cv, cw, dT, cx, G, cy int32
	var au, br, av, aw, bs, ax, bt, bu, cz, H, ay, az, I, dU, cA, cB int32
	var cC, cD, r, cE, bv, cF, cG, dV, cH, J, cI, aA, cJ, cK, e, dW int32
	var f, dX, dY, dZ, cL, cM, cN, d0, g, d1, d2, d3, d4, d5, d6, d7 int32
	var bw, cO, bx, by, cP, cQ, aB, aC, bz, aD, bA, bB, cR, K, aE, aF int32
	var L, d8, cS, cT, cU, cV, s, cW, bC, cX, cY, d9, cZ, N, c0, aG int32
	var bD, aH, aI, bE, aJ, bF, bG, c1, O, aK, aL, P, ea, c2, c3, c4 int32
	var c5, t, c6, bH, c7, c8, eb, c9, Q, da, aM, db, dc, h, ec, i int32
	var ed, ee, ef, dd, de, df, eg, u, eh, ei, R, aN, bI, aO, bJ, bK int32
	var dg, S, aP, aQ, T, ej, dh, di, dj, dk, v, dl, bL, dm, dn, ek int32
	var do, U, dp, aR, dq, dr, j, el, k, em, en, eo, ds, dt, du, ep int32
	var V, bM, dv, aS, aT, bN, aU, bO, bP, dw, W, aV, aW, X, eq, dx int32
	var dy, dz, dA, w, dB, bQ, dC, dD, er, dE, Y, dF, aX, dG, dH, l int32
	var es, n, et, eu, ev, dI, dJ, dK, ew, Z, d, ex, ey int32
	var ez, bR, dL, aa, dM int64
	_ = ex
	dN = m.G0
	b = dN - 16
	m.G0 = b
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if base.B2i32(aY == 0)|base.B2i32(aY != bS) != 0 {
		a2 = aY
		a3 = bS
		goto O
	}
	aZ = l1 + 1
	a0 = 8738241
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ab == 0 {
		a2 = ab
		a3 = a1
		goto O
	}
	bT = 1
	if ab == a1 {
		aZ = aZ + bT
		a0 = a0 + bT
		goto ad
	}
	a2 = ab
	a3 = a1
O:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if base.B2i32(a4 == 0)|base.B2i32(a4 != bU) != 0 {
		a8 = a4
		a9 = bU
		goto P
	}
	a5 = l2 + 1
	a6 = 8389547
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ac == 0 {
		a8 = ac
		a9 = a7
		goto P
	}
	bV = 1
	if ac == a7 {
		a5 = a5 + bV
		a6 = a6 + bV
		goto ae
	}
	a8 = ac
	a9 = a7
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	if a2-a3 != 0 {
		goto af
	}
	x = 9059171
ag:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bX = ba - 97
	if 25 < uint32(bX) {
		goto p
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bY == 0 {
		goto p
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l0+bX<<3)+56))
	if bR == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW + base.I32_wrap_i64(bR)
	bZ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(bR)>>59)) - bZ
	bb = x + bZ
	bc = bY
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if b0 != 0 {
		goto ai
	}
	cc = (bc | 128) & 255
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto aj
	}
	ak = aj + 1
	bh = int32(uint32(cc)>>23)&256 + cc
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bi {
		goto ak
	}
	if 16 <= uint32(al) {
		goto al
	}
	cj = al
	ck = ak
am:
	m.StepsLeft = c - 1
	dR = Fn15882(m, b, ck, cj, bh)
	a = m.M
	c = m.StepsLeft
	ao = dR
q:
	switch ao - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto b
	default:
	}
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1 + base.I32_wrap_i64(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(dL)>>59)) - 2
	aa = 0
S:
	if a8-a9 != 0 {
		goto an
	}
	bw = 9059171
ao:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if cO != 0 {
		goto ap
	}
	bD = 42
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 0 {
		goto ar
	}
	aI = aH + 1
	bE = int32(uint32(bD)>>23)&256 + bD
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bF {
		goto as
	}
	if 16 <= uint32(aJ) {
		goto at
	}
	c7 = aJ
	c8 = aI
au:
	m.StepsLeft = c - 1
	eb = Fn15882(m, b, c8, c7, bE)
	a = m.M
	c = m.StepsLeft
	aM = eb
r:
	switch aM - 1 {
	case 0:
		goto b
	case 1:
		goto av
	case 2:
		d = 1
		goto a
	default:
	}
T:
	if aa == 0 {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = ei + base.I32_wrap_i64(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(aa)>>59)) - 2
	if R == 0 {
		goto ax
	}
	aN = R + 1
	bI = 42
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bJ {
		goto ay
	}
	if 16 <= uint32(aO) {
		goto az
	}
	dm = aO
	dn = aN
aA:
	m.StepsLeft = c - 1
	ek = Fn15882(m, b, dn, dm, bI)
	a = m.M
	c = m.StepsLeft
	aR = ek
s:
	switch aR - 2 {
	case 0:
		goto aB
	case 1:
		d = 1
		goto a
	default:
	}
b:
	dv = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS == dv {
		goto aC
	}
	aT = aS + 1
	bN = 42
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bO {
		goto aD
	}
	if 16 <= uint32(aU) {
		goto aE
	}
	dC = aU
	dD = aT
aF:
	m.StepsLeft = c - 1
	er = Fn15882(m, b, dD, dC, bN)
	a = m.M
	c = m.StepsLeft
	aX = er
t:
	switch aX - 1 {
	case 0:
		d = dv
		goto a
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	d = -1
a:
	m.StepsLeft = c - 1
	ex = Fn15880(m, b)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto aI
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return d
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = base.I64_extend_i32_s(d5-d6) | base.I64_extend_i32_u(d7+2)<<59
	goto S
aJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch g {
	case 0:
		aa = base.I64_extend_i32_s(d2-d3) | base.I64_extend_i32_u(d4+2)<<59
		goto S
	case 1:
		goto b
	default:
		d = g
		goto a
	}
R:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cK = 1
	e = cJ + cK
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	f = int32(uint32(dW) >> (uint(cK) % 32))
	if f <= 80 {
		goto aK
	}
	if uint32(f) <= 107 {
		goto aL
	}
	if uint32(f) <= 125 {
		goto aM
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f == 126 {
		goto aN
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	g = d0 | (cM<<16 | cN<<24 | cL<<8)
l:
	if 0 <= g {
		goto aJ
	}
	goto k
p:
	if ba != 0 {
		goto aO
	}
	br = 42
aP:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == 0 {
		goto aQ
	}
	aw = av + 1
	bs = int32(uint32(br)>>23)&256 + br
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bt {
		goto aR
	}
	if 16 <= uint32(ax) {
		goto aS
	}
	cF = ax
	cG = aw
aT:
	m.StepsLeft = c - 1
	dV = Fn15882(m, b, cG, cF, bs)
	a = m.M
	c = m.StepsLeft
	aA = dV
u:
	switch aA - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto b
	default:
		goto k
	}
af:
	x = l1
	goto ag
ai:
	b1 = bc & 255
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == 0 {
		goto aU
	}
	ae = ad + 1
	bd = int32(uint32(b1)>>23)&256 + b1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= be {
		goto aV
	}
	if 16 <= uint32(af) {
		goto aW
	}
	b8 = af
	b9 = ae
aX:
	m.StepsLeft = c - 1
	dP = Fn15882(m, b, b9, b8, bd)
	a = m.M
	c = m.StepsLeft
	ai = dP
v:
	if ai&1 != 0 {
		bb = bb + 1
		bc = b0
		goto ah
	}
	goto k
aU:
	ai = 0
	goto v
U:
	ai = cb&1 ^ 3
	goto v
c:
	ai = A
	goto v
w:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	A = ca
	goto c
aV:
	if af != bd {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be - bf
	if be != 0 {
		A = bf
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32(b2) < 32 {
		A = bf
		goto c
	}
	cb = b2
	goto U
aW:
	y = af
	ag = ad
	ah = ae
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = y & 255
	if uint32(z) <= 31 {
		goto aZ
	}
	if y&1 != 0 {
		goto w
	}
	if uint32(z) < 162 {
		o = ah
		goto x
	}
	if uint32(z) <= 215 {
		o = ag + 2
		goto x
	}
	if uint32(z) <= 251 {
		o = ag + 3
		goto x
	}
	b6 = 1
	o = ah + int32(uint32(y)>>(uint(b6)%32))&b6 + 3
x:
	b7 = o + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 16 <= uint32(bg) {
		y = bg
		ag = o
		ah = b7
		goto aY
	}
	b8 = bg
	b9 = b7
	goto aX
aZ:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bd != dO {
		goto w
	}
	b3 = ag + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y - 17
	b4 = 1
	if z != 16 {
		A = b4
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32(b5) < 32 {
		A = b4
		goto c
	}
	cb = b5
	goto U
aj:
	ao = 0
	goto q
V:
	ao = cm&1 ^ 3
	goto q
d:
	ao = D
	goto q
y:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	D = cl
	goto d
ak:
	if al != bh {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi - bj
	if bi != 0 {
		D = bj
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32(cd) < 32 {
		D = bj
		goto d
	}
	cm = cd
	goto V
al:
	B = al
	am = aj
	an = ak
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = B & 255
	if uint32(C) <= 31 {
		goto a1
	}
	if B&1 != 0 {
		goto y
	}
	if uint32(C) < 162 {
		p = an
		goto z
	}
	if uint32(C) <= 215 {
		p = am + 2
		goto z
	}
	if uint32(C) <= 251 {
		p = am + 3
		goto z
	}
	ch = 1
	p = an + int32(uint32(B)>>(uint(ch)%32))&ch + 3
z:
	ci = p + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 16 <= uint32(bk) {
		B = bk
		am = p
		an = ci
		goto a0
	}
	cj = bk
	ck = ci
	goto am
a1:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bh != dQ {
		goto y
	}
	ce = am + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B - 17
	cf = 1
	if C != 16 {
		D = cf
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32(cg) < 32 {
		D = cf
		goto d
	}
	cm = cg
	goto V
aO:
	bl = x + 1
	bm = ba
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cn == 0 {
		br = (bm | 128) & 255
		goto aP
	}
	co = bm & 255
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap == 0 {
		goto a3
	}
	aq = ap + 1
	bn = int32(uint32(co)>>23)&256 + co
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bo {
		goto a4
	}
	if 16 <= uint32(ar) {
		goto a5
	}
	cv = ar
	cw = aq
a6:
	m.StepsLeft = c - 1
	dT = Fn15882(m, b, cw, cv, bn)
	a = m.M
	c = m.StepsLeft
	au = dT
A:
	if au&1 != 0 {
		bl = bl + 1
		bm = cn
		goto a2
	}
	goto k
a3:
	au = 0
	goto A
W:
	au = cy&1 ^ 3
	goto A
e:
	au = G
	goto A
B:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	G = cx
	goto e
a4:
	if ar != bn {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo - bp
	if bo != 0 {
		G = bp
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32(cp) < 32 {
		G = bp
		goto e
	}
	cy = cp
	goto W
a5:
	E = ar
	as = ap
	at = aq
a7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = E & 255
	if uint32(F) <= 31 {
		goto a8
	}
	if E&1 != 0 {
		goto B
	}
	if uint32(F) < 162 {
		q = at
		goto C
	}
	if uint32(F) <= 215 {
		q = as + 2
		goto C
	}
	if uint32(F) <= 251 {
		q = as + 3
		goto C
	}
	ct = 1
	q = at + int32(uint32(E)>>(uint(ct)%32))&ct + 3
C:
	cu = q + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 16 <= uint32(bq) {
		E = bq
		as = q
		at = cu
		goto a7
	}
	cv = bq
	cw = cu
	goto a6
a8:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bn != dS {
		goto B
	}
	cq = as + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E - 17
	cr = 1
	if F != 16 {
		G = cr
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if uint32(cs) < 32 {
		G = cr
		goto e
	}
	cy = cs
	goto W
aQ:
	aA = 0
	goto u
X:
	aA = cI&1 ^ 3
	goto u
f:
	aA = J
	goto u
D:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	J = cH
	goto f
aR:
	if ax != bs {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt - bu
	if bt != 0 {
		J = bu
		goto f
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32(cz) < 32 {
		J = bu
		goto f
	}
	cI = cz
	goto X
aS:
	H = ax
	ay = av
	az = aw
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = H & 255
	if uint32(I) <= 31 {
		goto ba
	}
	if H&1 != 0 {
		goto D
	}
	if uint32(I) < 162 {
		r = az
		goto E
	}
	if uint32(I) <= 215 {
		r = ay + 2
		goto E
	}
	if uint32(I) <= 251 {
		r = ay + 3
		goto E
	}
	cD = 1
	r = az + int32(uint32(H)>>(uint(cD)%32))&cD + 3
E:
	cE = r + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 16 <= uint32(bv) {
		H = bv
		ay = r
		az = cE
		goto a9
	}
	cF = bv
	cG = cE
	goto aT
ba:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bs != dU {
		goto D
	}
	cA = ay + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H - 17
	cB = 1
	if I != 16 {
		J = cB
		goto f
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if uint32(cC) < 32 {
		J = cB
		goto f
	}
	cI = cC
	goto X
aK:
	g = f - 16
	goto l
aL:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = dX | f<<8 - 20736
	goto l
aM:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = dY | (f<<16 | dZ<<8) - 7077888
	goto l
aN:
	g = cM<<8 | cN<<16 | cL
	goto l
Y:
	if 0 < bM {
		d = bM
		goto a
	}
	goto b
an:
	bw = l2
	goto ao
ap:
	bx = bw + 1
	by = cO
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cP == 0 {
		bD = (by | 128) & 255
		goto aq
	}
	cQ = by & 255
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB == 0 {
		goto bc
	}
	aC = aB + 1
	bz = int32(uint32(cQ)>>23)&256 + cQ
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bA {
		goto bd
	}
	if 16 <= uint32(aD) {
		goto be
	}
	cX = aD
	cY = aC
bf:
	m.StepsLeft = c - 1
	d9 = Fn15882(m, b, cY, cX, bz)
	a = m.M
	c = m.StepsLeft
	aG = d9
F:
	if aG&1 != 0 {
		bx = bx + 1
		by = cP
		goto bb
	}
	goto T
bc:
	aG = 0
	goto F
Z:
	aG = c0&1 ^ 3
	goto F
g:
	aG = N
	goto F
G:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	N = cZ
	goto g
bd:
	if aD != bz {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA - bB
	if bA != 0 {
		N = bB
		goto g
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32(cR) < 32 {
		N = bB
		goto g
	}
	c0 = cR
	goto Z
be:
	K = aD
	aE = aB
	aF = aC
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = K & 255
	if uint32(L) <= 31 {
		goto bh
	}
	if K&1 != 0 {
		goto G
	}
	if uint32(L) < 162 {
		s = aF
		goto H
	}
	if uint32(L) <= 215 {
		s = aE + 2
		goto H
	}
	if uint32(L) <= 251 {
		s = aE + 3
		goto H
	}
	cV = 1
	s = aF + int32(uint32(K)>>(uint(cV)%32))&cV + 3
H:
	cW = s + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 16 <= uint32(bC) {
		K = bC
		aE = s
		aF = cW
		goto bg
	}
	cX = bC
	cY = cW
	goto bf
bh:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bz != d8 {
		goto G
	}
	cS = aE + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K - 17
	cT = 1
	if L != 16 {
		N = cT
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if uint32(cU) < 32 {
		N = cT
		goto g
	}
	c0 = cU
	goto Z
av:
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = 1
	h = db + dc
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	i = int32(uint32(ec) >> (uint(dc) % 32))
	if i <= 80 {
		goto bi
	}
	if uint32(i) <= 107 {
		goto bj
	}
	if uint32(i) <= 125 {
		goto bk
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == 126 {
		goto bl
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	u = eg | (de<<16 | df<<24 | dd<<8)
m:
	if 0 <= u {
		bM = u
		goto Y
	}
	goto T
ar:
	aM = 0
	goto r
aa:
	aM = da&1 ^ 3
	goto r
h:
	aM = Q
	goto r
I:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	Q = c9
	goto h
as:
	if aJ != bE {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF - bG
	if bF != 0 {
		Q = bG
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32(c1) < 32 {
		Q = bG
		goto h
	}
	da = c1
	goto aa
at:
	O = aJ
	aK = aH
	aL = aI
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = O & 255
	if uint32(P) <= 31 {
		goto bn
	}
	if O&1 != 0 {
		goto I
	}
	if uint32(P) < 162 {
		t = aL
		goto J
	}
	if uint32(P) <= 215 {
		t = aK + 2
		goto J
	}
	if uint32(P) <= 251 {
		t = aK + 3
		goto J
	}
	c5 = 1
	t = aL + int32(uint32(O)>>(uint(c5)%32))&c5 + 3
J:
	c6 = t + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 16 <= uint32(bH) {
		O = bH
		aK = t
		aL = c6
		goto bm
	}
	c7 = bH
	c8 = c6
	goto au
bn:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bE != ea {
		goto I
	}
	c2 = aK + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O - 17
	c3 = 1
	if P != 16 {
		Q = c3
		goto h
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if uint32(c4) < 32 {
		Q = c3
		goto h
	}
	da = c4
	goto aa
bi:
	u = i - 16
	goto m
bj:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ed | i<<8 - 20736
	goto m
bk:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ee | (i<<16 | ef<<8) - 7077888
	goto m
bl:
	u = de<<8 | df<<16 | dd
	goto m
aw:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh + base.I32_wrap_i64(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(dM)>>59)) - 2
	goto b
aB:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dr = 1
	j = dq + dr
	el = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	k = int32(uint32(el) >> (uint(dr) % 32))
	if k <= 80 {
		goto bo
	}
	if uint32(k) <= 107 {
		goto bp
	}
	if uint32(k) <= 125 {
		goto bq
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 126 {
		goto br
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	V = ep | (dt<<16 | du<<24 | ds<<8)
n:
	bM = V
	goto Y
ax:
	aR = 0
	goto s
ab:
	aR = dp&1 ^ 3
	goto s
i:
	aR = U
	goto s
K:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	U = do
	goto i
ay:
	if aO != bI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ - bK
	if bJ != 0 {
		U = bK
		goto i
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(dg) < 32 {
		U = bK
		goto i
	}
	dp = dg
	goto ab
az:
	S = aO
	aP = R
	aQ = aN
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = S & 255
	if uint32(T) <= 31 {
		goto bt
	}
	if S&1 != 0 {
		goto K
	}
	if uint32(T) < 162 {
		v = aQ
		goto L
	}
	if uint32(T) <= 215 {
		v = aP + 2
		goto L
	}
	if uint32(T) <= 251 {
		v = aP + 3
		goto L
	}
	dk = 1
	v = aQ + int32(uint32(S)>>(uint(dk)%32))&dk + 3
L:
	dl = v + 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 16 <= uint32(bL) {
		S = bL
		aP = v
		aQ = dl
		goto bs
	}
	dm = bL
	dn = dl
	goto aA
bt:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bI != ej {
		goto K
	}
	dh = aP + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S - 17
	di = 1
	if T != 16 {
		U = di
		goto i
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if uint32(dj) < 32 {
		U = di
		goto i
	}
	dp = dj
	goto ab
bo:
	V = k - 16
	goto n
bp:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	V = em | k<<8 - 20736
	goto n
bq:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	V = en | (k<<16 | eo<<8) - 7077888
	goto n
br:
	V = dt<<8 | du<<16 | ds
	goto n
aG:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dH = 1
	l = dG + dH
	es = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	n = int32(uint32(es) >> (uint(dH) % 32))
	if n <= 80 {
		goto bu
	}
	if uint32(n) <= 107 {
		goto bv
	}
	if uint32(n) <= 125 {
		goto bw
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 126 {
		goto bx
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	Z = ew | (dJ<<16 | dK<<24 | dI<<8)
o:
	d = Z
	goto a
aH:
	d = 1
	goto a
aC:
	aX = 0
	goto t
ac:
	aX = dF&1 ^ 3
	goto t
j:
	aX = Y
	goto t
M:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	Y = dE
	goto j
aD:
	if aU != bN {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO - bP
	if bO != 0 {
		Y = bP
		goto j
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32(dw) < 32 {
		Y = bP
		goto j
	}
	dF = dw
	goto ac
aE:
	W = aU
	aV = aS
	aW = aT
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = W & 255
	if uint32(X) <= 31 {
		goto bz
	}
	if W&1 != 0 {
		goto M
	}
	if uint32(X) < 162 {
		w = aW
		goto N
	}
	if uint32(X) <= 215 {
		w = aV + 2
		goto N
	}
	if uint32(X) <= 251 {
		w = aV + 3
		goto N
	}
	dA = 1
	w = aW + int32(uint32(W)>>(uint(dA)%32))&dA + 3
N:
	dB = w + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 16 <= uint32(bQ) {
		W = bQ
		aV = w
		aW = dB
		goto by
	}
	dC = bQ
	dD = dB
	goto aF
bz:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if bN != eq {
		goto M
	}
	dx = aV + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W - 17
	dy = 1
	if X != 16 {
		Y = dy
		goto j
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if uint32(dz) < 32 {
		Y = dy
		goto j
	}
	dF = dz
	goto ac
bu:
	Z = n - 16
	goto o
bv:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = et | n<<8 - 20736
	goto o
bw:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = eu | (n<<16 | ev<<8) - 7077888
	goto o
bx:
	Z = dJ<<8 | dK<<16 | dI
	goto o
aI:
	m.StepsLeft = c
	return 0
}
func Fn16114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var F, G, H, I, J, K, j, L, i, N, t, b, g, c, d, e int32
	var f, u, O, v, P, k, l, Q, R, n, w, S, x, o, T, p int32
	var q, U, V, W, y, z, X, r, Y, Z, A, aa, B, C, ab, s int32
	var D, ac, ad, ae, af, E, ag int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if F|G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H&1 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = h - 1
	J = Fn16110(m, l0, I+l2)
	a = m.M
	h = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 1
	b = N
	g = l3
	c = t
	d = t
	e = 0
	f = L
a:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	switch g & 255 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		goto a
	}
b:
	m.StepsLeft = h
	return
d:
	m.StepsLeft = h
	return
i:
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E == 0 {
		goto b
	}
	m.StepsLeft = h - 1
	Fn15495(m, E)
	a = m.M
	h = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto b
c:
	goto i
g:
	if f < b {
		goto j
	}
	if b < f {
		goto k
	}
	if b == 1114112 {
		goto c
	}
	s = 1
	D = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(D)%32))))
	ad = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(D)%32))))
	b = ad
	g = s
	c = c + s
	d = d + s
	f = ac
	goto a
f:
	if b < f {
		goto l
	}
	if f < b {
		goto m
	}
	if b == 1114112 {
		goto c
	}
	r = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(r)%32))))
	Z = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(r)%32))))
	A = 1
	b = Z
	g = r
	c = c + A
	d = d + A
	f = Y
	goto a
h:
	if b < f {
		goto n
	}
	if f < b {
		goto o
	}
	if b == 1114112 {
		goto c
	}
	p = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(p)%32)))) = b
	q = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(p)%32))))
	V = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(p)%32))))
	b = V
	g = 0
	c = c + q
	d = d + q
	e = e + q
	f = U
	goto a
e:
	if b < f {
		goto p
	}
	if f < b {
		goto q
	}
	if b == 1114112 {
		goto c
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(k)%32)))) = b
	l = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(k)%32))))
	R = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(k)%32))))
	b = R
	g = 3
	c = c + l
	d = d + l
	e = e + l
	f = Q
	goto a
p:
	u = 1
	O = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	b = O
	g = u
	c = c + u
	goto a
q:
	v = 2
	P = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(v)%32))))
	g = v
	d = d + 1
	f = P
	goto a
n:
	n = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(n)%32)))) = b
	w = 1
	S = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(n)%32))))
	b = S
	g = n
	c = c + w
	e = e + w
	goto a
o:
	x = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(x)%32)))) = f
	o = 1
	T = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(x)%32))))
	g = o
	d = d + o
	e = e + o
	f = T
	goto a
l:
	W = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	b = W
	g = 0
	c = c + 1
	goto a
m:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(y)%32)))) = f
	z = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(y)%32))))
	g = 3
	d = d + z
	e = e + z
	f = X
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	g = 0
	d = d + 1
	f = aa
	goto a
k:
	B = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(B)%32)))) = b
	C = 1
	ab = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(B)%32))))
	b = ab
	g = 3
	c = c + C
	e = e + C
	goto a
}
func Fn16908(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, f, co, j, aD, aE, cp, cq, p, q, cr, cs, ct, aF, cu int32
	var aG, V, W, cv, aH, aI, cw, r, cx, aJ, X, Y, cy, aK, aL, Z int32
	var B, s, cz, aa, ab, aM, cA, cB, cC, aN, C, cD, ac, D, cE, cF int32
	var cG, l, g, d, k, I, t, ad, aO, ae, af, aP, cH, ag, aQ, aR int32
	var aS, aT, aU, aV, h, i, aW, cI, aX, cJ, aY, cK, aZ, cL, a0, cM int32
	var a1, cN, a2, cO, a3, cP, J, a4, cQ, cR, cS, cT, a5, K, L, a6 int32
	var a7, a8, ah, a9, cU, ai, ba, cV, cW, u, bb, bc, cX, bd, be, cY int32
	var bf, bg, cZ, bh, bi, c0, bj, N, bk, bl, bm, bn, bo, bp, aj, bq int32
	var c1, br, ak, bs, bt, bu, bv, E, al, bw, F, G, am, bx, by, bz int32
	var v, bA, bB, bC, an, bD, ao, ap, c2, bE, bF, bG, bH, bI, bJ, O int32
	var n, o, bK, c3, bL, c4, bM, c5, bN, c6, bO, c7, bP, c8, bQ, c9 int32
	var P, da, bR, bS, db, aq, dc, bT, ar, dd, Q, bU, bV, bW, de, bX int32
	var df, dg, as, bY, at, au, bZ, av, dh, aw, b0, b1, di, dj, dk, dl int32
	var b2, b3, dm, b4, w, x, b5, dn, H, b6, b7, R, do, dp, dq, ax int32
	var b8, e, dr, y, ds, b9, ca, cb, z, S, T, dt, cc, cd, ce, cf int32
	var du, cg, ay, ch, dv, dw, U, az, ci, cj, ck, aA, dx, cl, cm, cn int32
	var dy, dz, A, dA, aB, dB int32
	aC = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + 60
	co = m.G0
	j = co - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aD&48 != 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aD)
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	l = c + 9
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j + 8
	k = j + 12
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	t = g - I
	if t <= 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cS + t
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cT | 2048
	a5 = 1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K <= a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	if I < 0 {
		goto c
	}
	L = a5
p:
	if t == 1 {
		E = l
		al = L
		bw = 0
		goto q
	}
	a6 = g + (I ^ -1)
	a7 = 3
	a8 = a6 & a7
	if uint32(a7) <= uint32(t-2) {
		goto r
	}
	bn = l
	bo = L
s:
	bp = a8
	aj = bn
	bq = bo
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c1 != 0 {
		goto u
	}
	ak = bq
v:
	bs = 1
	bt = bp - bs
	if bt != 0 {
		bp = bt
		aj = aj + bs
		bq = ak
		goto t
	}
	bu = ak
w:
	bv = t - 1
	E = l + bv
	al = bu
	bw = bv
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = t - bw
	am = G - 1
	if am == 0 {
		goto x
	}
	bS = am << 2
	db = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[77])))
	aq = int32(uint32(db*int32(uint32(F)>>(uint(am)%32))) >> 17)
	dc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[78])))
	if F != aq*dc {
		goto y
	}
	bT = al
z:
	ar = int32(uint32(aq*6554) >> 16)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ar*-10)+uint32(_consts[79]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + dd
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	bU = 1 - G
	if Q-bU <= 0 {
		goto b
	}
	bV = 1
	bW = 2
	de = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(bW)%32))+uint32(_consts[78])))
	bX = G << (uint(bW) % 32)
	df = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
	dg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[77])))
	as = E + bV
	bY = ar
	at = c + 9
	au = Q - bV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	av = int32(uint32(int32(uint32(bZ)>>(uint(G)%32))*dg) >> 17)
	dh = bY + (bZ-av*df)*de
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dh)
	if au <= 0 {
		goto b
	}
	aw = 1
	b0 = at + aw
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(av)
	b1 = au - aw
	if 0 < G+b1 {
		as = as + aw
		bY = av
		at = b0
		au = b1
		goto A
	}
b:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if dj == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dk | 32
d:
	m.StepsLeft = b - 1
	Fn16881(m, c, f, d, k)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto B
	}
	b2 = 0
	b3 = j + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dm&112 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if b4&1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4|base.B2i32(w != 1) == 0 {
		goto C
	}
	if w < 2 {
		goto a
	}
	x = c + 9
	b5 = w - 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = b2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+c+9))))
	if int32(uint32(int32(uint32(b6)>>1)*26215)>>17)*-10 != 0-b6 {
		goto E
	}
	b7 = H + 1
	if b5 != b7 {
		H = b7
		goto D
	}
	R = b5
F:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if do != 0 {
		goto G
	}
	e = R
H:
	if w <= 49 {
		goto I
	}
	y = w
J:
	if e != 0 {
		goto K
	}
g:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dy + e
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dz - e
	*(*int32)(unsafe.Add(a, uint32(b3))) = e
a:
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A != 0 {
		goto L
	}
M:
	m.G0 = j + 16
	m.StepsLeft = b
	return
m:
	aE = j + 12
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cp&16 != 0 {
		goto N
	}
O:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if p <= q {
		goto P
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cw)
	r = c + 9
	if q <= 49 {
		goto Q
	}
	aJ = q
R:
	X = r
	Y = c + 9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cy)
	aK = 1
	aL = X + aK
	if uint32(aL) < uint32(aJ+r) {
		X = aL
		Y = Y + aK
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 49 < Z {
		D = Z
		goto e
	}
	B = Z
T:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[80]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s <= B {
		goto f
	}
	if B <= 0 {
		goto U
	}
	aa = 1
	ab = s + r - aa
	aM = B - s + aa
	if aM != aa {
		goto V
	}
W:
	if uint32(ab) < uint32(r) {
		goto X
	}
	aN = c + 8
	C = s
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(C+aN))))
	if cD|base.B2i32(C == 1) != 0 {
		D = C
		goto e
	}
	ac = C - 1
	if uint32(r) <= uint32(aN+ac) {
		C = ac
		goto Y
	}
	D = ac
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cF = cE&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cF)
	goto a
N:
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq | 1073741952
	goto O
P:
	if c == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ct)
	if p < 2 {
		goto f
	}
	aF = c + 10
	if uint32(p) <= 49 {
		goto Z
	}
	aG = p
aa:
	V = aF
	W = aF
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cv)
	aH = 1
	aI = V + aH
	if uint32(aI) < uint32(aG+(c+9)) {
		V = aI
		W = W + aH
		goto ab
	}
	goto f
Z:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))))
	aG = cu
	goto aa
Q:
	if q == 0 {
		B = q
		goto T
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[80]))))
	aJ = cx
	goto R
U:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cz)
	D = 1
	goto e
V:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cB = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[78])))
	cC = base.I32_rem_u_s(cA, cB)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cC)
	goto W
X:
	D = s
	goto e
n:
	ad = c + 9
	if l != ad {
		goto ac
	}
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ == 0 {
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cR | 2080
	goto d
ac:
	if g <= 0 {
		goto i
	}
	aO = g & 7
	if aO == 0 {
		goto ae
	}
	ae = l
	af = ad
	aP = aO
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cH)
	ag = 1
	aQ = ae + ag
	aR = af + ag
	aS = aP - ag
	if aS != 0 {
		ae = aQ
		af = aR
		aP = aS
		goto af
	}
	aT = aQ
	aU = aR
	aV = g & -8
ag:
	if uint32(g) < 8 {
		goto i
	}
	h = aT
	i = aU
	aW = aV + 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cI)
	aX = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+aX))))
	*(*uint8)(unsafe.Add(a, uint32(i+aX))) = uint8(cJ)
	aY = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h+aY))))
	*(*uint8)(unsafe.Add(a, uint32(i+aY))) = uint8(cK)
	aZ = 3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(i+aZ))) = uint8(cL)
	a0 = 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h+a0))))
	*(*uint8)(unsafe.Add(a, uint32(i+a0))) = uint8(cM)
	a1 = 5
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(h+a1))))
	*(*uint8)(unsafe.Add(a, uint32(i+a1))) = uint8(cN)
	a2 = 6
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h+a2))))
	*(*uint8)(unsafe.Add(a, uint32(i+a2))) = uint8(cO)
	a3 = 7
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h+a3))))
	*(*uint8)(unsafe.Add(a, uint32(i+a3))) = uint8(cP)
	J = 8
	a4 = aW - J
	if J < a4 {
		h = h + J
		i = i + J
		aW = a4
		goto ah
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto ad
ae:
	aT = l
	aU = ad
	aV = g
	goto ag
r:
	u = l
	bb = L
	bc = a6 & -4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cX != 0 {
		goto aj
	}
	be = bb
ak:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if cY != 0 {
		goto al
	}
	bg = be
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if cZ != 0 {
		goto an
	}
	bi = bg
ao:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	if c0 != 0 {
		goto ap
	}
	N = bi
aq:
	bk = 4
	bl = u + bk
	bm = bc - bk
	if bm != 0 {
		u = bl
		bb = N
		bc = bm
		goto ai
	}
	if a8 == 0 {
		bu = N
		goto w
	}
	bn = bl
	bo = N
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cW)
	goto d
c:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cV | 32
	goto j
ar:
	if K == 1 {
		goto c
	}
	if 0 < g {
		goto as
	}
at:
	if K == 0 {
		goto j
	}
	goto c
o:
	if I < 0 {
		goto ar
	}
	L = K
	goto p
as:
	ah = l
	a9 = g + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cU != 0 {
		goto av
	}
	ai = 1
	ba = a9 - ai
	if ai < ba {
		ah = ah + ai
		a9 = ba
		goto au
	}
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
aj:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = bd
	goto ak
al:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	bg = bf
	goto am
an:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = bh
	goto ao
ap:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	N = bj
	goto aq
u:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	ak = br
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(di)
	goto b
x:
	if 5 <= uint32(F) {
		goto aw
	}
	if F == 0 {
		goto ax
	}
	bz = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
ax:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	bA = c + 9
	bB = v & 7
	if bB == 0 {
		goto az
	}
	bC = E
	an = bA
	bD = bB
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = bC + ao
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(c2)
	bE = an + ao
	bF = bD - ao
	if bF != 0 {
		bC = ap
		an = bE
		bD = bF
		goto aA
	}
	bG = ap
	bH = bE
	bI = v & -8
aB:
	if uint32(v) < 8 {
		goto b
	}
	bJ = bI + 8
	O = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = bH + O
	o = bG + O
	bK = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bK))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(c3)
	bL = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bL))))
	*(*uint8)(unsafe.Add(a, uint32(n+bK))) = uint8(c4)
	bM = 3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bM))))
	*(*uint8)(unsafe.Add(a, uint32(n+bL))) = uint8(c5)
	bN = 4
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bN))))
	*(*uint8)(unsafe.Add(a, uint32(n+bM))) = uint8(c6)
	bO = 5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bO))))
	*(*uint8)(unsafe.Add(a, uint32(n+bN))) = uint8(c7)
	bP = 6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bP))))
	*(*uint8)(unsafe.Add(a, uint32(n+bO))) = uint8(c8)
	bQ = 7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(n+bP))) = uint8(c9)
	P = 8
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	*(*uint8)(unsafe.Add(a, uint32(n+bQ))) = uint8(da)
	bR = bJ - P
	if P < bR {
		bJ = bR
		O = O + P
		goto aC
	}
	goto b
aw:
	bx = 5
	if F != bx {
		goto aD
	}
	by = al + bx
aE:
	bz = by
	goto ay
aD:
	by = 7
	goto aE
az:
	bG = E
	bH = bA
	bI = v
	goto aB
y:
	bT = 1
	goto z
B:
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto a
E:
	if H == 0 {
		goto a
	}
	R = H
	goto F
G:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = dp - (dn + dq) + 1
	if ax <= 0 {
		goto a
	}
	if R < ax {
		goto aF
	}
	b8 = ax
aG:
	e = b8
	goto H
aF:
	b8 = R
	goto aG
I:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))))
	y = dr
	goto J
K:
	if e == y {
		goto aH
	}
	if 49 < e {
		goto aI
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	ca = 1
	cb = b9 - ca
	z = e - cb
	if z != ca {
		goto aJ
	}
	S = b9
aK:
	if S < y {
		goto aL
	}
aM:
	goto g
aH:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ds)
	goto g
aJ:
	cd = z << 2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77])))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[80]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(x+cf))))
	cg = int32(uint32(ce*int32(uint32(du)>>(uint(z)%32))) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cg)
	ay = 1 - z
	ch = y - (e + ay)
	if ch <= 0 {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[78])))
	dw = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[78])))
	U = x
	az = e ^ -1 + y
	ci = cg
	cj = ch
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(U+(cf+1)))))
	aA = int32(uint32(int32(uint32(ck)>>(uint(z)%32))*ce) >> 17)
	dx = ci + (ck-aA*dw)*dv
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dx)
	if az <= 0 {
		goto k
	}
	cl = 1
	cm = U + cl
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(aA)
	cn = cj - z - ay
	if 0 < cn {
		U = cm
		az = az - cl
		ci = aA
		cj = cn
		goto aN
	}
k:
	goto g
aI:
	S = e
	goto aK
aL:
	T = x
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S+T))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dt)
	cc = T + 1
	if uint32(cc+S) < uint32(y+x) {
		T = cc
		goto aO
	}
	goto aM
L:
	if A&221 == 0 {
		aB = A
		goto l
	}
	if A&1073741824 != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	dA = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(dA)
	aB = A
l:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dB | aB
	goto M
aP:
	aB = A & -1073741825
	goto l
}
func Fn17128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, aS, d, aT, C, Z, aa, ab, ac, D, p, ad, aU, ae, E, af int32
	var w, aV, F, ag, aW, ah, aX, j, G, aY, H, ai, aZ, aj, I, ak int32
	var g, a0, J, K, a1, L, a2, N, k, al, a3, am, an, f, l, h int32
	var O, q, P, r, Q, a4, R, ao, a5, ap, a6, b, a7, aq, a8, a9 int32
	var ba, x, ar, as, at, S, au, n, av, T, aw, ax, ay, az, aA, aB int32
	var bb, aC, y, bc, U, aD, bd, aE, be, c, bf, aF, bg, bh, bi, s int32
	var t, u, aG, z, o, aH, bj, bk, bl, bm, aI, bn, bo, V, aJ, W int32
	var A, aK, X, bp, B, aL, bq, aM, br, aN, aO, aP, aQ, bs, Y, aR int32
	var bt, i int32
	v = 0
	aS = m.G0
	d = aS - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if C < v {
		goto o
	}
	Z = C >> 5
p:
	if Z <= 0 {
		i = l1
		goto a
	}
	aa = 6
	ab = l0 + aa
	ac = C
	D = v
	p = v
	ad = v
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ac&2 != 0 {
		goto r
	}
	ae = aU
s:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ae+D))))
	switch E - 32 {
	case 0:
		goto t
	case 1, 2:
		goto u
	case 3:
		goto v
	default:
	}
	if E == 126 {
		goto h
	}
u:
	aC = -1
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= y {
		i = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto w
	}
	aD = U >> 5
x:
	if uint32(y) < uint32(aD) {
		goto y
	}
	c = 65535
z:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		s = 3596
		goto d
	}
	if 919551 < uint32(c) {
		s = 13368
		goto d
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[81]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bh<<1)+uint32(_consts[82]))))
	s = c&31 + bi<<2
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[82]))))
	if t&8 == 0 {
		goto C
	}
	u = int32(uint32(t)>>3) & 8190
	aG = u + 43646098
	z = 0
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[83]))))
	if base.B2i32(t&2 == z)|base.B2i32(o&16 == z) == z {
		goto D
	}
	if o&1 == 0 {
		W = c
		goto e
	}
	if o&256 == 0 {
		goto E
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[85]))))
	A = bl<<16 | bm
f:
	if E == A&65535 {
		aP = p
		goto i
	}
	i = aC
a:
	m.G0 = d + 16
	m.StepsLeft = e
	return i
o:
	Z = aT
	goto p
F:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = bt
	goto a
i:
	aQ = ad + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if Y < 0 {
		goto G
	}
	aR = Y >> 5
H:
	if aQ < aR {
		ac = Y
		D = D + 2
		p = aP
		ad = aQ
		goto q
	}
	goto F
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	aP = aO
	goto i
h:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	X = base.I32_extend16_s(aK)
	if aK&17 != 0 {
		B = 0
		goto k
	}
	if X&2 != 0 {
		B = l0 + 6
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = bp
k:
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X < 0 {
		goto I
	}
	aM = X >> 5
J:
	m.StepsLeft = e - 1
	br = Fn15660(m, B+aL<<1, aM-aL)
	a = m.M
	e = m.StepsLeft
	aN = (br - B) >> 1
	aO = p
	goto j
K:
	aN = aB
	aO = p + 1
	goto j
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	aj = 0
	I = 10
	ak = d + 8
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	if l2 <= g {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if J < 0 {
		goto M
	}
	K = J >> 5
N:
	if uint32(K) <= uint32(g) {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J&2 != 0 {
		goto P
	}
	L = a1
Q:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(L+g<<1))))
	if a2 != 48 {
		goto R
	}
	N = 8
	k = g + 1
	if l2 <= k {
		goto S
	}
	if uint32(K) <= uint32(k) {
		goto T
	}
	al = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(L+k<<(uint(al)%32)))))
	if a3|32 != 120 {
		f = k
		l = al
		h = N
		goto b
	}
	am = 16
	an = g + 2
U:
	f = an
	l = 0
	h = am
b:
	if l2 < f {
		goto V
	}
	O = l2
W:
	q = f
	P = l
	r = 0
	Q = f << 1
X:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if q != O {
		goto Y
	}
	aw = O
Z:
	if P == 0 {
		az = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aw
	aA = r
aa:
	*(*int32)(unsafe.Add(a, uint32(l4+p<<2))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB != bb {
		goto K
	}
	i = -1
	goto a
t:
	af = -1
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= w {
		i = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if F < 0 {
		goto ab
	}
	ag = F >> 5
ac:
	if uint32(w) < uint32(ag) {
		goto ad
	}
	j = 65535
ae:
	G = 0
	if j < G {
		H = G
		goto m
	}
	if uint32(j) <= 255 {
		goto af
	}
	if 27 < uint32(j-8206) {
		H = G
		goto m
	}
	H = base.B2i32(uint32(j-8232) < 4294967272)
m:
	ai = H
ag:
	if ai == 0 {
		i = af
		goto a
	}
	goto h
r:
	ae = l3 + aa
	goto s
ab:
	ag = aV
	goto ac
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F&2 != 0 {
		goto ah
	}
	ah = aW
ai:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1+ah))))
	j = aX
	goto ae
ah:
	ah = ab
	goto ai
af:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[86]))))
	ai = int32(uint32(aY)>>2) & 1
	goto ag
L:
	am = I
	an = g
	goto U
M:
	K = a0
	goto N
O:
	f = g
	l = aj
	h = I
	goto b
P:
	L = l0 + 6
	goto Q
R:
	f = g
	l = aj
	h = I
	goto b
S:
	f = k
	l = 1
	h = N
	goto b
T:
	f = k
	l = 1
	h = N
	goto b
V:
	O = f
	goto W
l:
	aA = az
	goto aa
aj:
	az = 0
	goto l
ak:
	ax = 1
	ay = T + r*h
	if r < ay {
		q = q + ax
		P = P + ax
		r = ay
		Q = Q + 2
		goto X
	}
	goto aj
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if R < 0 {
		goto al
	}
	ao = R >> 5
am:
	if uint32(q) < uint32(ao) {
		goto an
	}
	b = 65535
ao:
	if 34 < uint32((h-2)&255) {
		n = -1
		goto c
	}
	if uint32(b) <= 55295 {
		goto ap
	}
	if uint32(b) <= 65535 {
		goto aq
	}
	if 1114111 < uint32(b) {
		x = 4876
		goto g
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[87]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+a9<<1)+uint32(_consts[88]))))
	x = b&31 + ba<<2
g:
	ar = 1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(ar)%32))+uint32(_consts[88]))))
	at = int32(uint32(as)>>6) - ar
	if 704 <= uint32(as) {
		goto ar
	}
	S = at
as:
	if S&128 == 0 {
		n = at
		goto c
	}
	if uint32(b-97) <= 25 {
		goto at
	}
	if uint32(b-65) <= 25 {
		goto au
	}
	if uint32(b-65345) <= 25 {
		goto av
	}
	if uint32(b-65313) < 26 {
		goto aw
	}
	au = S
ax:
	n = au
c:
	av = base.I32_extend8_s(n)
	if h <= av {
		goto ay
	}
	T = av
az:
	if 0 <= T {
		goto ak
	}
	aw = q
	goto Z
al:
	ao = a4
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R&2 != 0 {
		goto aA
	}
	ap = a5
aB:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+Q))))
	b = a6
	goto ao
aA:
	ap = l0 + 6
	goto aB
ap:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[88]))))
	x = b&31 + a7<<2
	goto g
aq:
	if uint32(b) < 56320 {
		goto aC
	}
	aq = 0
aD:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aq)+uint32(_consts[88]))))
	x = b&31 + a8<<2
	goto g
aC:
	aq = 640
	goto aD
ar:
	S = -1
	goto as
at:
	n = b - 87
	goto c
au:
	n = b - 55
	goto c
av:
	n = b - 55
	goto c
aw:
	au = b - 23
	goto ax
ay:
	T = -1
	goto az
w:
	aD = bc
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U&2 != 0 {
		goto aE
	}
	aE = bd
aF:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+aE))))
	c = be
	goto z
aE:
	aE = ab
	goto aF
e:
	A = W
	goto f
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[82]))))
	s = c&31 + bf<<2
	goto d
B:
	if uint32(c) < 56320 {
		goto aG
	}
	aF = 0
aH:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aF)+uint32(_consts[82]))))
	s = c&31 + bg<<2
	goto d
aG:
	aF = 640
	goto aH
C:
	if t&2 == 0 {
		W = c
		goto e
	}
	A = c + base.I32_extend16_s(t)>>7
	goto f
n:
	if o&1024 != 0 {
		goto aI
	}
	aJ = V
aJ:
	W = aJ + c
	goto e
aK:
	aI = aG + aH<<2
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+2)))
	V = bn<<16 | bo
	goto n
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[89]))))
	if o&256 != 0 {
		goto aK
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aG+aH<<1))))
	V = bj
	goto n
E:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))))
	A = bk
	goto f
aI:
	aJ = z - V
	goto aJ
I:
	aM = bq
	goto J
G:
	aR = bs
	goto H
}
func Fn17209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, c, v, h, s, w, x, y, z, r, k, A, B, C, D int32
	var E, F, G, H, n, f, I, o, J, K, L, N, O, t, P, Q int32
	var R, S, j, T, U, V, W, X, Y, Z, aa, ab, ac, p, g, ad int32
	var q, ae, af, ag, ah, ai, aj, ak, al, am, l, an, i int32
	var e int64
	_, _ = N, ah
	u = m.G0
	d = u - 48
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn15493(m, 164)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 43717296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = e
	h = 43714604
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, s, -8, d+44)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43714604
	m.StepsLeft = b - 1
	V = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738369
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	m.StepsLeft = b - 1
	X = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738370
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	m.StepsLeft = b - 1
	Z = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	m.StepsLeft = b - 1
	ab = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	p = c + 104
	g = d + 4
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ad
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	m.StepsLeft = b - 1
	ah = Fn17064(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aj {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = 43716992
	i = l
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	i = 0
	goto b
d:
	r = -24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 3
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 43714604
	m.StepsLeft = b - 1
	A = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	m.StepsLeft = b - 1
	C = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	m.StepsLeft = b - 1
	E = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = E
	m.StepsLeft = b - 1
	G = Fn17208(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	n = c + 4 + k*20
	f = d + 24
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	m.StepsLeft = b - 1
	N = Fn17064(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = r + 4
	if t != 0 {
		r = t
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = 43716992
	U = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	i = j
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	goto b
i:
	i = 0
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = 0
	goto b
f:
	i = 0
	goto b
}
func Fn17377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ae, c, af, C, v, ag, e, ah, ai, d, aj, ak, D, al, E int32
	var F, am, an, i, f, g, j, n, G, h, H, w, I, x, J, ao int32
	var K, L, ap, N, O, aq, P, ar, Q, y, z, o, A, R, p, S int32
	var T, as, at, U, q, r, s, au, av, aw, ax, ay, V, W, X, Y int32
	var Z, B, k, aa, t, az, ab, ac, aA, u, ad, aB int32
	_, _, _, _ = am, as, av, ax
	l = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < af {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	v = base.I32_extend16_s(C)
	if C&17 != 0 {
		e = 0
		goto e
	}
	if v&2 != 0 {
		e = l1 + 6
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = ag
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ai)
	d = l0 + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&1 != 0 {
		goto l
	}
m:
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if E < D {
		goto n
	}
	F = E >> 5
o:
	m.StepsLeft = b - 1
	am = Fn15604(m, d, D, F, c+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if v < 0 {
		goto p
	}
	i = v >> 5
q:
	if i <= 0 {
		goto r
	}
	f = l
	g = l
	j = l
	n = -1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	h = f + G
	H = f << (uint(G) % 32)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	if w == 39 {
		goto t
	}
	if j|base.B2i32(w != 123) != 0 {
		q = h
		r = w
		s = j
		goto c
	}
	if 0 < g {
		goto u
	}
	N = g
v:
	O = f + 2
	if i <= O {
		goto f
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<1))))
	P = aq - 48
	if 9 < uint32(P&65535) {
		goto f
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+O<<1))))
	if ar == 125 {
		p = P
		S = f
		goto w
	}
f:
	if i <= h {
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<1))))
	if 8 < uint32((Q-49)&65535) {
		goto g
	}
	y = H + (e + 4)
	z = Q - 48
	o = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == i-2 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32((A-48)&65535) <= 9 {
		goto y
	}
	if A != 125 {
		goto d
	}
	p = z
	S = o
w:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(p)
	T = 0
	m.StepsLeft = b - 1
	as = Fn15588(m, d, c+10, T, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if n < p {
		goto z
	}
	U = n
A:
	B = S + 3
	k = N
	aa = T
	t = U
B:
	if B < i {
		f = B
		g = k
		j = aa
		n = t
		goto s
	}
	if k <= 0 {
		u = t
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if ab < 0 {
		goto C
	}
	ac = ab >> 5
D:
	m.StepsLeft = b - 1
	Fn15641(m, d, k^-1+ac, (k+256)&65535)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = t
h:
	if u < l3 {
		goto E
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
l:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ak)
	goto m
n:
	F = al
	goto o
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
F:
	m.StepsLeft = b - 1
	Fn15641(m, d, 0, ad)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
p:
	i = ah
	goto q
r:
	u = -1
	goto h
j:
	B = X
	k = Y
	aa = Z
	t = n
	goto B
c:
	if g == 0 {
		goto G
	}
H:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(r)
	m.StepsLeft = b - 1
	ax = Fn15588(m, d, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = g + 1
	if V != 65279 {
		goto I
	}
	W = 0
J:
	X = q
	Y = W
	Z = s
	goto j
K:
	q = f + 2
	r = x
	s = 1
	goto c
t:
	if i <= h {
		x = 39
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<1))))
	if I != 39 {
		x = I
		goto k
	}
	q = f + 2
	r = 39
	s = j
	goto c
k:
	J = 0
	if j != 0 {
		X = h
		Y = g
		Z = J
		goto j
	}
	switch x - 123 {
	case 0, 2:
		goto K
	default:
		q = h
		r = 39
		s = J
		goto c
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if K < 0 {
		goto L
	}
	L = K >> 5
M:
	m.StepsLeft = b - 1
	Fn15641(m, d, g^-1+L, (g+256)&65535)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	goto v
L:
	L = ao
	goto M
y:
	R = z*10 + A - 48
	if uint32(R) <= 255 {
		y = y + 2
		z = R
		o = o + 1
		goto x
	}
	goto d
z:
	U = p
	goto A
G:
	au = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(au)
	m.StepsLeft = b - 1
	av = Fn15588(m, d, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	W = V
	goto J
C:
	ac = az
	goto D
E:
	ad = u + 1
	if l2 <= ad {
		goto F
	}
	goto i
	goto i
}
func Fn17455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, at, d, au, av, aw, ax, ay, B, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, C, aJ, aK, aL, aM, aN, aO, r, D, aP, aQ, E, F int32
	var G, j, k, s, t, H, I, aR, aS, J, aT, aU, K, L, aV, aW int32
	var l, aX, aY, N, O, aZ, a0, a1, a2, a3, P, u, a4, e, a5, a6 int32
	var a7, a8, n, o, v, Q, a9, ba, R, bb, bc, S, T, U, c, V int32
	var W, X, bd, be, bf, bg, Y, bh, bi, Z, bj, bk, bl, bm, bn, bo int32
	var aa, bp, bq, br, bs, bt, f, ab, ac, ad, w, ae, af, ag, ah, x int32
	var ai, aj, ak, y, z, bu, g, bv, bw, bx, by, p, q, A, al, bz int32
	var bA, am, bB, bC, an, ao, ap, aq, ar, as, bD, bE, bF, bG, h int32
	var bH, bI int64
	_, _, _, _, _ = aC, aM, a2, bm, bs
	i = 0
	at = m.G0
	d = at + -64
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto h
	}
	aO = m.G0
	r = aO + -64
	m.G0 = r
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = aP + aQ
	if E < D {
		goto i
	}
	F = E
j:
	G = F - 1
	if 0 <= G {
		goto k
	}
	c = i
l:
	m.G0 = r - -64
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V < W {
		goto m
	}
	X = W
n:
	if 0 <= X {
		goto o
	}
p:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if be&1 == 0 {
		goto q
	}
	Y = l3 + c
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bh == 1 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	aa = Fn15601(m, d, bo+4)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn17052(m, l2, Y, aa, 34, l4)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn15607(m, aa)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bq + c
c:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac < ad {
		goto s
	}
	w = ad
t:
	if w < 0 {
		goto u
	}
	ap = ab
v:
	aq = ap + f
	if aq != 0 {
		h = aq
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+1924))
	if as != -1 {
		goto w
	}
	m.StepsLeft = b - 1
	bF = Fn17052(m, l2, l3, ar+260, 32, l4)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = bF
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	B = Fn15601(m, d, ay+900)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn17052(m, l2, l3, B, 32, l4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn15607(m, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = aA
	goto b
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	C = Fn15601(m, d, aI+964)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn17052(m, l2, l3, C, 32, l4)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn15607(m, C)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = aK
	goto b
i:
	F = D
	goto j
k:
	j = l0 + 4
	k = i
	s = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	H = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	if 65533 < uint32((H-1)&65535) {
		l = t
		goto d
	}
	I = k - H
	if I < 0 {
		l = t
		goto d
	}
	aR = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	aS = base.I32_rem_s(I, aR)
	if aS != 0 {
		l = t
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = aT + aU
	if K < J {
		goto y
	}
	L = K
z:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	l = base.B2i32(aW <= L-1-aV+1)
d:
	if l != 0 {
		goto A
	}
	P = s
B:
	u = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = k - a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a5 == 1 {
		goto C
	}
	if 15 < uint32(e) {
		n = u
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	n = base.I32_wrap_i64(int64(uint64(bH)>>(uint(base.I64_extend_i32_u(e<<2))%64))) & 15
e:
	o = base.I32_extend8_s(n)
D:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+1924))
	if Q != -1 {
		goto E
	}
	if uint32(o-10) < 4294967287 {
		goto F
	}
	R = v + o<<6 + 1092
G:
	m.StepsLeft = b - 1
	bb = Fn17052(m, l2, l3, R, 32, l4)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	S = bb
H:
	T = S + P
	U = k + 1
	if G+1 != U {
		k = U
		s = T
		goto x
	}
	c = T
	goto l
y:
	L = J
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aY != 0 {
		goto I
	}
	N = 68
J:
	m.StepsLeft = b - 1
	O = Fn15601(m, r, aX+N)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn17052(m, l2, l3, O, 38, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn15607(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = s + a0
	goto B
I:
	N = 1092
	goto J
C:
	if e < 0 {
		n = u
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 <= e {
		n = u
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+e))))
	o = base.I32_extend8_s(a8)
	goto D
E:
	m.StepsLeft = b - 1
	a9 = Fn17050(m, l2, l3, o+Q, 32, l4)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	S = a9
	goto H
F:
	R = v + 260
	goto G
m:
	X = V
	goto n
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bd != 1 {
		f = c
		goto c
	}
	goto p
q:
	m.StepsLeft = b - 1
	bf = Fn17052(m, l2, l3+c, l0+24, 39, l4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = bf + c
	goto c
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Z = Fn15601(m, d, bi+644)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn17052(m, l2, Y, Z, 34, l4)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bm = Fn15607(m, Z)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = bk + c
	goto c
s:
	w = ac
	goto t
u:
	ae = 0
	af = 1
	ag = ae - w
	if ag <= af {
		goto K
	}
	ah = ag
L:
	x = ab
	ai = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = x + (l3 + f)
	ak = 1
	y = ai - ak
	z = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = y - bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bv == ak {
		goto N
	}
	if 15 < uint32(g) {
		p = z
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	p = base.I32_wrap_i64(int64(uint64(bI)>>(uint(base.I64_extend_i32_u(g<<2))%64))) & 15
f:
	q = base.I32_extend8_s(p)
O:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(A)+1924))
	if al != -1 {
		goto P
	}
	if uint32(q-10) < 4294967287 {
		goto Q
	}
	am = A + q<<6 + 1092
R:
	m.StepsLeft = b - 1
	bB = Fn17052(m, l2, aj, am, 33, l4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	an = bB
S:
	ao = an + x
	if ae-ah != y {
		x = ao
		ai = y
		goto M
	}
	ap = ao
	goto v
K:
	ah = af
	goto L
N:
	if g < 0 {
		p = z
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bw <= g {
		p = z
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+g))))
	q = base.I32_extend8_s(by)
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn17050(m, l2, aj, q+al, 33, l4)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = bz
	goto S
Q:
	am = A + 260
	goto R
w:
	m.StepsLeft = b - 1
	bD = Fn17050(m, l2, l3, as, 32, l4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	h = bD
	goto b
}
func Fn17505(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var k, G, ar, W, b, X, Y, y, Z, H, as, at, aa, ab, ac, ad int32
	var I, p, d, q, e, r, J, s, f, K, z, t, g, u, v, L int32
	var l, N, n, h, A, O, B, P, ae, au, av, Q, af, ag, ah, R int32
	var w, C, D, aw, E, ax, ai, aj, ay, S, T, i, x, o, F, j int32
	var ak, al, am, an, ao, ap, U, aq, V, az int32
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(Y <= k)|base.B2i32(uint32(y) <= uint32(Z)) == k {
		goto h
	}
	aa = W
	ab = k
	ac = k
	ad = 1
i:
	p = aa
	q = ar
	r = Z
	s = ad
	K = ab
	t = ac
	u = k
	L = W
	N = Y
	I = p
	d = q
	e = r
	J = s
	f = K
	z = t
	g = u
	v = L
	l = N
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if J == 0 {
		goto j
	}
	i = I
	x = d
	o = e
	F = g
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(uint32(G) <= uint32(i))|base.B2i32(uint32(y) <= uint32(o)) != 0 {
		U = i
		aq = x
		V = o
		goto b
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= j {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(j)
	al = 1
	if 4294967279 < uint32(j) {
		goto m
	}
	am = 2
n:
	if uint32((j+62)&255) <= 50 {
		goto o
	}
	an = 0
p:
	p = i
	q = x
	r = o
	s = 0
	K = an
	t = j & 255
	u = F
	L = i + al
	N = al
	I = p
	d = q
	e = r
	J = s
	f = K
	z = t
	g = u
	v = L
	l = N
	goto a
h:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(H)
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aa = k
	ab = at
	ac = as
	ad = H
	goto i
b:
	if base.B2i32(uint32(V) < uint32(y))|base.B2i32(uint32(G) <= uint32(U)) != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < az {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	m.StepsLeft = c
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ao)
	U = ap
	aq = d
	V = e
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	ao = A
	ap = O
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ao = w
	ap = D
	goto d
j:
	if f <= l {
		goto s
	}
	n = 0
	h = z
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = n + l
	O = n + v
	if uint32(G) <= uint32(O) {
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(n+(b+l+37)))) = uint8(B)
	P = base.I32_extend8_s(B)
	ae = 0
	if base.B2i32(base.B2i32(uint32(f) < 3) == ae)&base.B2i32(uint32(A) < 2) == ae {
		Q = base.B2i32(P < -64)
		goto e
	}
	if f == 3 {
		goto u
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>4))+uint32(_consts[91]))))
	Q = av & (int32(1) << (uint(h&7) % 32))
e:
	af = 1
	if base.B2i32(X != 43722636)|(A-af)|(base.B2i32(h != 237)|base.B2i32(-65 < P)) != 0 {
		goto v
	}
	ag = af
w:
	if ag == 0 {
		goto x
	}
	ah = h<<6 + B
	R = n + 1
	if l-f+R != 0 {
		n = R
		h = ah
		goto t
	}
	w = f
	C = ah
	D = R + v
f:
	if base.B2i32(X == 43722636)&base.B2i32(3 < w)|base.B2i32(w != f) != 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[92])))
	E = C - aw
	if uint32(E) <= 65535 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ax = int32(uint32(E)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ax)
	ai = E&1023 | -9216
	aj = e + 2
	if uint32(aj) < uint32(y) {
		goto z
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(ay)
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	S = d + 4
	T = aj
g:
	p = D
	q = S
	r = T
	s = 1
	t = C
	u = f + g
	I = p
	d = q
	e = r
	J = s
	z = t
	g = u
	goto a
s:
	w = l
	C = z
	D = v
	goto f
x:
	w = A
	C = h
	D = n + v
	goto f
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[93]))))
	Q = au & (int32(1) << (uint(int32(uint32(P&224)>>5)) % 32))
	goto e
v:
	ag = Q
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(E)
	S = d + 4
	T = e + 2
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ai)
	S = d + 8
	T = e + 4
	goto g
l:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(j)
	i = i + ak
	x = x + 4
	o = o + 2
	F = F + ak
	goto k
m:
	am = 3
	goto n
o:
	an = base.B2i32(4294967263 < uint32(j)) + am
	goto p
}
func Fn17672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var R, aP, h, d, e, x, y, z, A, B, S, T, U, V, W, i int32
	var j, aQ, f, X, c, Y, Z, C, o, D, E, aa, ab, F, ac, ad int32
	var ae, af, ag, ah, aR, k, g, l, ai, n, aS, aj, p, ak, q, al int32
	var r, am, s, t, u, aT, an, G, ao, ap, H, v, I, J, aq, ar int32
	var K, as, at, au, av, aw, ax, aU, ay, aV, az, aA, aW, aB, aC, aD int32
	var L, w, N, O, aE, aF, P, aG, aH, aI, aJ, aK, aL, aX, aY, aM int32
	var Q, aN, aO, aZ int32
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = l0
	R = l1 + 60
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aP
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + h
	e = l0 + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(x == 0)|base.B2i32(x == 44) != 0 {
		i = e
		j = d
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if base.B2i32(y == 0)|base.B2i32(y == 44) != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if base.B2i32(z == 0)|base.B2i32(z == 44) != 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if base.B2i32(A == 0)|base.B2i32(A == 44) != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	S = 0
	if base.B2i32(B == S)|base.B2i32(B == 44) == S {
		goto i
	}
	T = 4
	i = e + T
	j = d + T
b:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = l1
	f = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X != 44 {
		goto j
	}
	c = f + 1
k:
	Y = 8911821
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z == 0 {
		goto l
	}
	C = c + 1
	o = Y
	D = 6
	E = Z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(D == aa)|(base.B2i32(E != ab)|base.B2i32(ab == aa)) != 0 {
		ae = o
		af = E
		goto n
	}
	F = 1
	ac = o + F
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad != 0 {
		C = C + F
		o = ac
		D = D - F
		E = ad
		goto m
	}
	ae = ac
	af = 0
n:
	ag = ae
	ah = af
o:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah-aR == 0 {
		goto p
	}
	ao = 8911687
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap == 0 {
		goto q
	}
	H = c + 1
	v = ao
	I = 7
	J = ap
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(I == aq)|(base.B2i32(J != ar)|base.B2i32(ar == aq)) != 0 {
		au = v
		av = J
		goto s
	}
	K = 1
	as = v + K
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if at != 0 {
		H = H + K
		v = as
		I = I - K
		J = at
		goto r
	}
	au = as
	av = 0
s:
	aw = au
	ax = av
t:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax-aU == 0 {
		goto u
	}
	aC = 8614106
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD == 0 {
		goto v
	}
	L = c + 1
	w = aC
	N = 7
	O = aD
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(N == aE)|(base.B2i32(O != aF)|base.B2i32(aF == aE)) != 0 {
		aI = w
		aJ = O
		goto x
	}
	P = 1
	aG = w + P
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aH != 0 {
		L = L + P
		w = aG
		N = N - P
		O = aH
		goto w
	}
	aI = aG
	aJ = 0
x:
	aK = aI
	aL = aJ
y:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL-aX == 0 {
		goto z
	}
	Q = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = Q + 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aO == 44 {
		f = aN
		goto a
	}
	if aO != 0 {
		Q = aN
		goto A
	}
d:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aZ)
	m.StepsLeft = b
	return
f:
	W = 1
	i = e + W
	j = d + W
	goto b
g:
	V = 2
	i = e + V
	j = d + V
	goto b
h:
	U = 3
	i = e + U
	j = d + U
	goto b
i:
	if h == 55 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(B)
	h = h + 5
	goto e
j:
	if X != 0 {
		c = f
		goto k
	}
	goto d
l:
	ag = Y
	ah = 0
	goto o
p:
	k = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = l1 + k
	l = c + k
	ai = l + 7
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if base.B2i32(n == 0)|base.B2i32(n == 44) != 0 {
		goto D
	}
	if k == 156 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(g+60))) = uint8(n)
	aj = l + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if base.B2i32(p == 0)|base.B2i32(p == 44) != 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(g+61))) = uint8(p)
	ak = l + 9
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(q == 0)|base.B2i32(q == 44) != 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(g+62))) = uint8(q)
	al = l + 10
	r = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	am = 0
	if base.B2i32(r == am)|base.B2i32(r == 44) == am {
		goto H
	}
	s = al
	t = r
	u = g + 63
c:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aT)
	an = s
	G = t
I:
	if base.B2i32(G == 0)|base.B2i32(G == 44) != 0 {
		f = an
		goto a
	}
	goto d
D:
	s = ai
	t = n
	u = g + 60
	goto c
F:
	s = aj
	t = p
	u = g + 61
	goto c
G:
	s = ak
	t = q
	u = g + 62
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aS)
	an = l + 8
	G = n
	goto I
H:
	*(*uint8)(unsafe.Add(a, uint32(g+63))) = uint8(r)
	k = k + 4
	goto C
q:
	aw = ao
	ax = 0
	goto t
u:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if ay == 0 {
		goto J
	}
	aA = ay - 48
	if 9 < uint32(aA&254) {
		f = c + 8
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	aB = aW&-16 | aA
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = aB
	f = c + 9
	goto a
J:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	az = aV & -16
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = az
	m.StepsLeft = b
	return
v:
	aK = aC
	aL = 0
	goto y
z:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	aM = aY | 16
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = aM
	f = c + 8
	goto a
}
func Fn17674(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, c, K, L, N, q, O, P, Q, r, R, s, S, T, d int32
	var U, V, i, W, X, Y, t, e, j, Z, u, v, aa, w, x, ab int32
	var f, ac, ad, ae, y, af, ag, ah, ai, z, g, aj, ak, k, h, al int32
	var A, am, an, ao, ap, l, aq, n, ar, B, C, D, E, F, as, at int32
	var au, av, G, aw, ax, H, ay, az, o, I, aA int32
	var aB, aC, aD, aE, aF, aG int64
	_, _ = N, av
	p = 0
	J = m.G0
	c = J - 528
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < K {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	if L == 2 {
		goto c
	}
	N = 46124256
	q = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if O == q {
		goto i
	}
j:
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	if R != 1 {
		s = q
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 528
	m.StepsLeft = b
	return base.B2i32(aA <= 0)
c:
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	if I <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	goto b
l:
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[96])) = 11075
	m.StepsLeft = b - 1
	S = Fn17489(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto m
	}
	t = p
n:
	e = t
e:
	m.StepsLeft = b - 1
	j = Fn15693(m, e, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < u {
		o = u
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn15493(m, j<<2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = v
	if v == 0 {
		goto o
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = x
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ab
	aE = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = aG
	m.StepsLeft = b - 1
	f = Fn17670(m, x, c+304, c+272, c+268)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if 0 < ad {
		goto p
	}
	y = 0
	base.MemoryFill(m, c+8, y, int32(260))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+280)))
	if ah == y {
		goto q
	}
r:
	h = c + 8
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if A == 0 {
		l = h
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, h, c+272, c+268)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if an <= 0 {
		n = h
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+280)))
	if ao != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn17539(m, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 0
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if aq <= 0 {
		n = l
		goto h
	}
s:
	n = 0
h:
	m.StepsLeft = b - 1
	Fn17539(m, n)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = 0
	*(*uint16)(unsafe.Add(a, _consts[102])) = uint16(B)
	if B < j {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn15692(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = az
f:
	*(*int32)(unsafe.Add(a, _consts[95])) = o
	*(*int32)(unsafe.Add(a, _consts[94])) = 2
	goto b
i:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(P)
	goto j
d:
	goto l
k:
	r = 1
	*(*int32)(unsafe.Add(a, _consts[94])) = r
	s = r
	goto d
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	d = Fn15493(m, 28)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	aB = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	m.StepsLeft = b - 1
	i = Fn15493(m, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	t = d
	goto n
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	e = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = b - 1
	Fn15495(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	goto e
o:
	w = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	o = w
	goto f
p:
	m.StepsLeft = b - 1
	Fn17668(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = c + 8
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10961
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10962
	ai = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	z = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+71)))
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(ak)
	k = int32(*(*int8)(unsafe.Add(a, uint32(g)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(k)
	if k != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 1
	goto r
x:
	base.MemoryCopy(m, z, g+72, k)
	goto y
t:
	C = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = D
	E = c + 268
	m.StepsLeft = b - 1
	F = Fn15697(m, e, D, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn17673(m, F, E)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto A
	}
B:
	H = C - 1
	if H != 0 {
		C = H
		goto z
	}
	goto u
A:
	av = 46124180
	G = int32(*(*uint16)(unsafe.Add(a, _consts[102])))
	aw = G + 1
	*(*uint16)(unsafe.Add(a, _consts[102])) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(ax+G<<2))) = F
	goto B
}
func Fn18745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Z, b, aa, ab, C, D, p, E, F, ac, k, g, ad, h, ae int32
	var q, af, r, ag, ah, ai, aj, G, H, ak, al, I, am, J, d, an int32
	var ao, ap, K, aq, ar, as, at, L, i, au, s, t, N, av, l, O int32
	var aw, u, n, v, P, Q, R, o, ax, S, ay, T, az, U, aA, V int32
	var W, aB, w, aC, aD, aE, aF, aG, aH, x, aI, aJ, aK, e, aL, X int32
	var aM, y, aN, aO, z, Y, f int32
	var A, B, aP, aQ, aR, aS, aT, aU, aV int64
	_ = ag
	j = 0
	Z = m.G0
	b = Z - 464
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < aa {
		f = j
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto h
	}
	D = C >> 5
i:
	if 124 <= D {
		goto j
	}
	p = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	E = b + 44
	F = 128
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k < 0 {
		goto k
	}
	g = k >> 5
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto m
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		f = j
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if G < 0 {
		goto n
	}
	H = G >> 5
o:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(H<<1+p))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.StepsLeft = c - 1
	I = Fn15723(m, al, p)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if I == 0 {
		goto p
	}
	z = I
q:
	if z != 43764220 {
		goto r
	}
	Y = 0
s:
	f = Y
a:
	m.G0 = b + 464
	m.StepsLeft = c
	return f
h:
	D = ab
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = j
	goto a
k:
	g = ac
	goto l
m:
	if k&1|0 == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
v:
	if base.B2i32(F < g)|base.B2i32(g <= 0) != 0 {
		r = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&2 != 0 {
		goto w
	}
	q = ae
x:
	if q == h {
		r = h
		goto d
	}
	m.StepsLeft = c - 1
	Fn15544(m, h, q, g)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	r = af
d:
	m.StepsLeft = c - 1
	ag = Fn15548(m, r, F, g, l2)
	a = m.M
	c = m.StepsLeft
	goto c
t:
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h|0 != 0 {
		goto v
	}
	goto u
w:
	q = l1 + 6
	goto x
n:
	H = aj
	goto o
e:
	f = x
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
b:
	m.StepsLeft = c
	return 0
p:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43764512
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	d = b + 16
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < an {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(K) <= 31 {
		goto A
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = base.I32_extend16_s(K)
	if L < 0 {
		goto B
	}
	i = L >> 5
C:
	if uint32(i-124) <= 4294967165 {
		goto D
	}
	s = 0
	t = b + 320 | 5
	N = 124
	av = m.G0
	l = av - 16
	m.G0 = l
	O = 0
	if base.B2i32(t == O)|0 == O {
		goto E
	}
	T = s
F:
	m.G0 = l + 16
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(T+b+325))) = uint8(az)
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = U
	m.StepsLeft = c - 1
	Fn15841(m, ap, b+320, b+12, b+460)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if V <= 0 {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB != 43764890 {
		w = W
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = W
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 43764890 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aD == 43764890 {
		goto K
	}
L:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE == 43764890 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF == 43764890 {
		goto O
	}
P:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == 43764890 {
		goto Q
	}
R:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH == 43764890 {
		goto S
	}
T:
	x = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < aI {
		goto e
	}
	m.StepsLeft = c - 1
	aJ = Fn18722(m, l1)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aR = *(*int64)(unsafe.Add(a, uint32(b+32)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(b+40))))
	if aP|aQ|(aR|aS) == 0 {
		goto U
	}
	m.StepsLeft = c - 1
	e = Fn15493(m, 32)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if e == 0 {
		goto y
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(X)
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aV
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(X)
	y = e
V:
	m.StepsLeft = c - 1
	Fn15725(m, w, aJ, y, l2)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		f = x
		goto a
	}
	z = y
	goto q
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	w = ao
	goto g
A:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aq)
	goto f
B:
	i = at
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(au)
	goto f
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if u < 0 {
		goto W
	}
	n = u >> 5
X:
	if s < n {
		goto Y
	}
	v = n
Z:
	P = n - v
	if i < P {
		goto aa
	}
	Q = P
ab:
	R = 0
	if R <= i {
		goto ac
	}
	o = R
ad:
	if o <= N {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	m.StepsLeft = c - 1
	ay = Fn15549(m, t, N, o, l+12)
	a = m.M
	c = m.StepsLeft
	T = ay
	goto F
W:
	n = aw
	goto X
Y:
	v = s
	goto Z
aa:
	Q = i
	goto ab
ac:
	o = Q
	goto ad
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u&2 != 0 {
		goto ag
	}
	S = ax
ah:
	m.StepsLeft = c - 1
	Fn15521(m, v<<1+S, t, o)
	a = m.M
	c = m.StepsLeft
	goto af
ag:
	S = l1 + 6
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto T
U:
	y = 43764220
	goto V
r:
	Y = z
	goto s
}
func Fn19068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, w, o, K, L, N, i, x, c, y, O, P, Q, R, S int32
	var T, U, V, W, p, q, r, z, s, d, X, Y, Z, aa, ab, ac int32
	var ad, h, ae, af, ag, ah, ai, aj, ak, f, e, A, B, al, am, C int32
	var an, D, j, ao, ap, t, aq, ar, E, as, at, u, k, F, G, H int32
	var v, l, n, I int64
	_ = W
	g = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < J {
		goto c
	}
	w = l1 - 347997
	o = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(base.F64_mul(base.F64_convert_i32_s(w), float64(25920)), float64(765433))), float64(19)), float64(234)), float64(235))), float64(1)))
	m.StepsLeft = b - 1
	K = Fn19065(m, o, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto c
	}
	i = o
	x = K
	v = base.I64_extend_i32_s(o)*12 + 17
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = w - x
	if c <= 0 {
		goto h
	}
	m.StepsLeft = b - 1
	R = Fn19065(m, i+1, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	T = Fn19065(m, i, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < V {
		goto c
	}
	l = base.I64_rem_s(v, int64(19))
	if l < 0 {
		goto i
	}
	n = 12
j:
	W = base.B2i32(l < n)
	if l < n {
		goto k
	}
	p = 43773008
l:
	q = R - T
	if 380 < q {
		goto m
	}
	r = q
n:
	if r == 355 {
		goto o
	}
	z = 1
p:
	if r != 353 {
		goto q
	}
	s = 0
r:
	d = p + s<<1
	X = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if c <= X {
		goto d
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	if c <= Y {
		f = g
		e = 1
		goto a
	}
	Z = int32(*(*int16)(unsafe.Add(a, uint32(d+12))))
	if c <= Z {
		f = g
		e = 2
		goto a
	}
	aa = int32(*(*int16)(unsafe.Add(a, uint32(d+18))))
	if c <= aa {
		f = g
		e = 3
		goto a
	}
	ab = int32(*(*int16)(unsafe.Add(a, uint32(d+24))))
	if c <= ab {
		f = g
		e = 4
		goto a
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(d+30))))
	if c <= ac {
		f = g
		e = 5
		goto a
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d+36))))
	if c <= ad {
		f = g
		e = 6
		goto a
	}
	h = 1
	ae = int32(*(*int16)(unsafe.Add(a, uint32(d+42))))
	if c <= ae {
		f = h
		e = 7
		goto a
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(d+48))))
	if c <= af {
		f = h
		e = 8
		goto a
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(d+54))))
	if c <= ag {
		f = h
		e = 9
		goto a
	}
	ah = int32(*(*int16)(unsafe.Add(a, uint32(d+60))))
	if c <= ah {
		f = h
		e = 10
		goto a
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(d+66))))
	if c <= ai {
		f = h
		e = 11
		goto a
	}
	aj = int32(*(*int16)(unsafe.Add(a, uint32(d+72))))
	if c <= aj {
		f = h
		e = 12
		goto a
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(d+78))))
	if ak < c {
		goto d
	}
	f = h
	e = 13
a:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = A
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(A)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+148))
	m.StepsLeft = b - 1
	C = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	D = 1
	j = e - D
	ao = int32(*(*int16)(unsafe.Add(a, uint32(p+j*6+s<<(uint(D)%32)))))
	if C <= i {
		t = i
		goto e
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l0)+240)))
	if ap != 0 {
		t = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	y = i - 1
	m.StepsLeft = b - 1
	O = Fn19065(m, y, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q <= 0 {
		i = y
		x = O
		v = v - 12
		goto g
	}
	goto c
i:
	n = -7
	goto j
k:
	p = 43773104
	goto l
m:
	r = q - 30
	goto n
o:
	z = 2
	goto p
q:
	s = z
	goto r
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+148))
	m.StepsLeft = b - 1
	E = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if t <= E {
		u = t
		goto f
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l0)+240)))
	if at != 0 {
		u = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(k)
	I = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	F = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c - ao
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(F)
	if f != 0 {
		goto s
	}
	G = j
t:
	if l < n {
		goto u
	}
	H = j
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = H
	goto c
s:
	G = e - 2
	goto t
u:
	H = G
	goto v
}
func Fn19400(m *base.Module, l0 int32, l1 int32) {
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
	Y = Fn15613(m, l0+336, l1)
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if base.B2i32(o == 0)|base.B2i32(o != F) != 0 {
		s = o
		t = F
		goto f
	}
	p = E + 1
	q = 8674803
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
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 43787088
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	g = l0 + 400
	m.StepsLeft = b - 1
	Fn15646(m, c+12, c)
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
	as = Fn23700(m, N, L, u<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(as == 0) == 0 {
		goto c
	}
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+754)))
	m.StepsLeft = b - 1
	au = Fn15607(m, c+12)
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
	Fn15590(m, g)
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
	R = 46125908
	aD = *(*int32)(unsafe.Add(a, _consts[110]))
	if aD != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[110]))
	if aE != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aF == 0 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, _consts[110]))
	if aH != 0 {
		goto e
	}
	aI = 46120644
	aJ = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = R
	*(*int32)(unsafe.Add(a, _consts[111])) = aJ
	*(*int32)(unsafe.Add(a, _consts[110])) = R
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
	T = Fn15942(m, c+12, l0+532, l0+550, S, 8553192)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	m.StepsLeft = b - 1
	d = Fn19371(m, T, c+216)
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
	aY = Fn15938(m, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	az = Fn15607(m, c+12)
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
	Fn15495(m, w)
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
	Fn16006(m, P)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	aG = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aG)
	goto H
I:
	m.StepsLeft = b - 1
	y = Fn15493(m, 152)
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
	S = 9059171
	goto L
M:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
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
	Fn16007(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17946(m, g, 43787088, -1)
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
	Fn16006(m, z)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, W, z, X, Y, j, k, l, c, Z, aa, ab, A, ac int32
	var ad, B, n, C, D, e, h, E, ae, g, f, F, o, p, q, G int32
	var H, r, s, t, u, I, J, v, K, L, N, O, P, af, ag, ah int32
	var ai, aj, ak, al, Q, am, an, i, w, x, R, S, T, ao, y int32
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	z = l1 << 1
	m.StepsLeft = b - 1
	X = Fn20312(m, l2, d+12, d+8, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		goto e
	}
	j = l0
	k = l1
	l = z - 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	j = j + 4
	k = k - 1
	l = l - 2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = i & 255
	if i&256 != 0 {
		goto m
	}
	R = x + 126
n:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(R)
	S = int32(uint32(i)>>8) & 255
	if uint32(S) < 95 {
		goto o
	}
	T = 177
p:
	ao = int32(uint32(S+511)>>1) + T
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	y = w + 2
	goto d
l:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(c) <= 1119 {
		goto q
	}
	if c == 8254 {
		goto r
	}
	if uint32(c+-8192) <= 4351 {
		goto s
	}
	if uint32(c-19968) <= 20991 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(c) < uint32(A) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(ac) <= uint32(c) {
		goto h
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((c-A)<<1)+uint32(_consts[115]))))
	e = 0
	h = ad
b:
	switch c - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if c == 0 {
		goto x
	}
	if c == 165 {
		g = e
		f = 92
		goto a
	}
	if c != 8741 {
		goto y
	}
	g = e
	f = 8514
a:
	if g|base.B2i32(uint32(f) < 32896) != 0 {
		goto z
	}
	F = 0
A:
	if F == 0 {
		goto B
	}
	if 255 < uint32(f) {
		i = f
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(f)
	y = Q + 1
	goto d
q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[116]))))
	e = 0
	h = Z
	goto b
r:
	g = 0
	f = 126
	goto a
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[117]))))
	e = 0
	h = aa
	goto b
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[118]))))
	e = 0
	h = ab
	goto b
h:
	B = 0
	n = c - 57344
	if 1879 < uint32(n) {
		e = B
		h = B
		goto b
	}
	C = 94
	D = base.I32_div_u_s(n&65535, C)
	e = 1
	h = D<<8 | (n - D*C) + 32545
	goto b
C:
	g = e
	f = h & 65535
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ae)
	y = E + 1
	goto d
w:
	g = e
	f = 8780
	goto a
v:
	g = e
	f = 8562
	goto a
u:
	g = e
	f = 8561
	goto a
D:
	g = e
	f = 8541
	goto a
y:
	if c == 65293 {
		goto D
	}
	if c != 65340 {
		goto C
	}
	g = e
	f = 8512
	goto a
z:
	F = f
	goto A
B:
	o = 84
	p = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o <= p {
		goto E
	}
	q = (o + p) >> 1
	G = q << 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[119]))))
	if uint32(c) < uint32(H) {
		goto F
	}
	if uint32(H) < uint32(c) {
		goto G
	}
	r = G + 43914706
H:
	if r != 0 {
		goto I
	}
	s = 388
	t = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s <= t {
		goto J
	}
	u = (s + t) >> 1
	I = u << 2
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[120]))))
	if uint32(c) < uint32(J) {
		goto K
	}
	if uint32(J) < uint32(c) {
		goto L
	}
	v = I + 43916578
M:
	if v == 0 {
		goto N
	}
	K = v
	L = 37665
O:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	O = 94
	P = base.I32_div_u_s(N, O)
	i = P<<8 + (N-P*O+L)&65535
	goto g
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag
	m.StepsLeft = b - 1
	Fn20559(m, c, 13335, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	m.StepsLeft = b - 1
	ak = Fn20312(m, l2, d+12, d+8, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == 0 {
		goto f
	}
	goto e
E:
	r = 0
	goto H
F:
	o = q
	goto i
G:
	p = q + 1
	goto i
I:
	K = r
	L = 11553
	goto O
J:
	v = 0
	goto M
K:
	s = u
	goto j
L:
	t = u + 1
	goto j
m:
	R = x - base.B2i32(uint32(x) < 96) + 32
	goto n
o:
	T = 113
	goto p
}
func Fn20406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, y, W, X, i, j, k, c, Y, Z, aa, z, ab int32
	var ac, A, l, B, C, f, g, D, ad, e, E, n, o, p, F, G int32
	var q, r, s, t, H, I, u, J, K, L, N, O, ae, af, ag, ah int32
	var ai, aj, ak, P, al, am, h, v, w, Q, R, S, an, x int32
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	y = l1 << 1
	m.StepsLeft = b - 1
	W = Fn20312(m, l2, d+12, d+8, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W != 0 {
		goto e
	}
	i = l0
	j = l1
	k = y - 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = am
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	i = i + 4
	j = j - 1
	k = k - 2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = h & 255
	if h&256 != 0 {
		goto m
	}
	Q = w + 126
n:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(Q)
	R = int32(uint32(h)>>8) & 255
	if uint32(R) < 95 {
		goto o
	}
	S = 177
p:
	an = int32(uint32(R+511)>>1) + S
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(an)
	x = v + 2
	goto d
l:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c) <= 1119 {
		goto q
	}
	if uint32(c+-8192) <= 4351 {
		goto r
	}
	if uint32(c-19968) <= 20991 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(c) < uint32(z) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(ab) <= uint32(c) {
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32((c-z)<<1)+uint32(_consts[115]))))
	f = 0
	g = ac
b:
	switch c - 65504 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if c == 0 {
		goto w
	}
	if c == 165 {
		e = 8559
		goto a
	}
	if c != 8741 {
		goto x
	}
	e = 8514
a:
	if f|base.B2i32(uint32(e) < 32896) != 0 {
		goto y
	}
	E = 0
z:
	if E == 0 {
		goto A
	}
	if 255 < uint32(e) {
		h = e
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e)
	x = P + 1
	goto d
q:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[116]))))
	f = 0
	g = Y
	goto b
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[117]))))
	f = 0
	g = Z
	goto b
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[118]))))
	f = 0
	g = aa
	goto b
h:
	A = 0
	l = c - 57344
	if 1879 < uint32(l) {
		f = A
		g = A
		goto b
	}
	B = 94
	C = base.I32_div_u_s(l&65535, B)
	f = 1
	g = C<<8 | (l - C*B) + 32545
	goto b
B:
	e = g & 65535
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ad)
	x = D + 1
	goto d
v:
	e = 8780
	goto a
u:
	e = 8562
	goto a
t:
	e = 8561
	goto a
C:
	e = 8541
	goto a
x:
	if c == 65293 {
		goto C
	}
	if c != 65340 {
		goto B
	}
	e = 8512
	goto a
y:
	E = e
	goto z
A:
	n = 84
	o = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= o {
		goto D
	}
	p = (n + o) >> 1
	F = p << 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[119]))))
	if uint32(c) < uint32(G) {
		goto E
	}
	if uint32(G) < uint32(c) {
		goto F
	}
	q = F + 43914706
G:
	if q != 0 {
		goto H
	}
	r = 388
	s = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r <= s {
		goto I
	}
	t = (r + s) >> 1
	H = t << 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[120]))))
	if uint32(c) < uint32(I) {
		goto J
	}
	if uint32(I) < uint32(c) {
		goto K
	}
	u = H + 43916578
L:
	if u == 0 {
		goto M
	}
	J = u
	K = 37665
N:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	N = 94
	O = base.I32_div_u_s(L, N)
	h = O<<8 + (L-O*N+K)&65535
	goto g
M:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = af
	m.StepsLeft = b - 1
	Fn20559(m, c, 13335, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	m.StepsLeft = b - 1
	aj = Fn20312(m, l2, d+12, d+8, k)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj == 0 {
		goto f
	}
	goto e
D:
	q = 0
	goto G
E:
	n = p
	goto i
F:
	o = p + 1
	goto i
H:
	J = q
	K = 11553
	goto N
I:
	u = 0
	goto L
J:
	r = t
	goto j
K:
	s = t + 1
	goto j
m:
	Q = w - base.B2i32(uint32(w) < 96) + 32
	goto n
o:
	S = 113
	goto p
}
func Fn21147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, ac, z, n, ad, g, o, ae, af, ag, A, h int32
	var e, p, q, ah, ai, r, B, C, s, aj, D, ak, al, E, am, an int32
	var ao, t, ap, aq, ar, d, i, u, as, at, F, G, H, au, I, J int32
	var K, av, v, L, aw, j, N, ax, O, ay, az, aA, w, aB, aC, aD int32
	var aE, f, k, x, P, aF, Q, R, S, aG, y, T, aH, l, U, aI int32
	var V, aJ, aK, aL, aM, W, aN, aO, X, aP, aQ int32
	var aR, aS, aT int64
	_, _, _ = ak, aK, aP
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 15
	m.StepsLeft = b - 1
	ab = Fn728(m, aa, 8796315, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	n = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if base.B2i32(z&1 == n)|base.B2i32(o <= n) == n {
		goto h
	}
	O = 0
	if z&1|base.B2i32(o <= O) == O {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	aK = Fn737(m, l1, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = aM - 16
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aN
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = aT
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	aO = *(*int32)(unsafe.Add(a, _consts[122]))
	X = 0
	m.StepsLeft = b - 1
	aP = Fn545(m, aO, X, 8755198, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae&4 != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = A + 16
	e = 0
	p = A
	q = ag * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ah != 0 {
		goto n
	}
	C = e
o:
	s = 24
	h = h + s
	e = C
	p = p + s
	q = q - s
	goto l
d:
	m.StepsLeft = b - 1
	am = Fn21140(m, c+16, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = aq
	i = 0
	u = ap
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if as&4 != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = at
	G = i
	H = d + 24
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au != 0 {
		goto s
	}
t:
	d = H
	i = G
	u = u - 1
	goto p
k:
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = af
	goto d
m:
	if 2147483647 <= uint32(e) {
		goto j
	}
	E = e + 1
	goto d
u:
	aj = *(*int32)(unsafe.Add(a, _consts[122]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn545(m, aj, D, 8464433, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	goto u
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ai != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 0 {
		goto e
	}
	if uint32(e) < uint32(r) {
		goto v
	}
	B = e
w:
	C = B
	goto o
v:
	B = r
	goto w
q:
	F = i
	G = i + 1
	H = d + 16
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&65280 == 0 {
		j = d
		goto f
	}
	if I&255 == 10 {
		goto x
	}
	v = d
y:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	j = v
f:
	aR = *(*int64)(unsafe.Add(a, uint32(j)))
	N = ar + F<<4
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(N))) = aR
	goto t
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = J + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if av == 0 {
		j = K
		goto f
	}
	v = K
	goto y
i:
	m.StepsLeft = b - 1
	ay = Fn21140(m, c+16, o)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aC
	k = 0
	x = aD
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto c
	}
	P = f + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aF != 0 {
		goto A
	}
	V = k
B:
	f = f + (aB<<1&8 ^ 24)
	k = V
	x = x - 1
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&65280 == 0 {
		l = f
		goto g
	}
	if Q&255 == 10 {
		goto C
	}
	y = f
D:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
	l = y
g:
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	U = aE + k<<4
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(U))) = aS
	V = k + 1
	goto B
C:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = R + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if aG == 0 {
		l = S
		goto g
	}
	y = S
	goto D
}
func Fn21332(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, d, t, N, u, O, P, c, j, Q, R, v, S, T, w int32
	var x, y, z, U, V, W, X, A, e, Y, B, Z, aa, ab, k, ac int32
	var ad, ae, af, C, ag, D, ah, ai, aj, ak, f, g, al, E, am, an int32
	var ao, ap, h, aq, ar, as, at, F, au, G, av, aw, ax, ay, az, aA int32
	var H, aB, I, aC, aD, aE, l, J, n, o, p, i, K, q, r, aF int32
	var aG int32
	_ = ax
	s = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	t = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != t {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(P-8)))
	j = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 4 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	S = Fn715(m, j, d+12, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto c
	}
	w = 9
	x = j
	y = v
i:
	z = 0
	m.StepsLeft = b - 1
	Fn691(m, w, y, z, z, x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	V = int32(*(*uint16)(unsafe.Add(a, _consts[123])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if X != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch C - 3 {
	case 0:
		goto m
	default:
	case 5:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 16:
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if I == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aD = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, C, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	switch aD + 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		goto a
	}
g:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		w = t
		x = s
		y = s
		goto i
	}
b:
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	goto c
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	e = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == A {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto k
x:
	m.StepsLeft = b - 1
	Fn4420(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto d
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8745845, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aA&32 != 0 {
		goto y
	}
	H = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto a
t:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+38)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	goto a
q:
	m.StepsLeft = b - 1
	an = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aq&64 == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn755(m, l1, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if at == 0 {
		goto a
	}
	F = c + 72
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if au != 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ax = Fn4602(m, aw, F)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(am)
	goto a
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	goto a
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto a
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ag&1 != 0 {
		goto G
	}
	D = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto a
G:
	D = 3
	goto H
E:
	base.MemoryCopy(m, E, ak, f)
	goto F
A:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	goto B
C:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
	goto D
y:
	H = 3
	goto z
u:
	m.StepsLeft = b - 1
	Fn21315(m, c, 0, 8953098, 8499498)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
w:
	m.StepsLeft = b - 1
	Fn21315(m, c, 0, 8953098, 8665415)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
v:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if base.B2i32(l == 0)|base.B2i32(l != J) != 0 {
		q = l
		r = J
		goto e
	}
	n = c + 33
	o = 8957437
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if i == 0 {
		q = i
		r = p
		goto e
	}
	K = 1
	if i == p {
		n = n + K
		o = o + K
		goto I
	}
	q = i
	r = p
e:
	if q-r != 0 {
		goto J
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
J:
	m.StepsLeft = b - 1
	Fn21316(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn21596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, G, H, I, J, K, L, N, p, O, P, Q, R, q int32
	var S, g, T, U, r, V, s, t, W, u, X, Y, v, Z, w, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, aj, h, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, au, j, x, c int32
	var av, y, z, aw, A, k, f, ax, B, l, C, n, o, ay, D, az int64
	var aA, aB int64
	_, _ = H, an
	E = m.G0
	d = E - 160
	m.G0 = d
	switch l1 - 1 {
	case 0:
		goto g
	default:
		c = 12
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 9:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 15:
		goto n
	case 19:
		goto o
	case 39:
		goto p
	case 42:
		goto q
	}
a:
	m.G0 = d + 160
	m.StepsLeft = b
	return c
p:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	c = x
	goto a
o:
	i = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == i {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, aq, d+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		j = 1
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(au)+8))
	j = base.B2i32(aA != aB)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	c = i
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = int64(*(*int32)(unsafe.Add(a, uint32(ag)+8)))
	e = 0
	ah = *(*int32)(unsafe.Add(a, _consts[126]))
	if ah == e {
		goto r
	}
d:
	m.StepsLeft = b - 1
	h = Fn21363(m, az)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	an = Fn21388(m, am, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	c = e
	goto a
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	m.StepsLeft = b - 1
	ae = Fn21382(m, 8524179, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	c = 0
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < 0 {
		goto s
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if v == 0 {
		goto t
	}
	ab = w | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ab)
	c = 0
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < 0 {
		goto u
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if t == 0 {
		goto v
	}
	Y = u | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(Y)
	c = 0
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N <= 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, O, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto x
	}
	y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	z = av + y - 1
	aw = base.I64_rem_s(z, y)
	A = z - aw
	k = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if A <= k {
		c = p
		goto a
	}
	f = int64(*(*int32)(unsafe.Add(a, uint32(d)+72)))
	ax = base.I64_rem_s(k, f)
	B = k + (ax ^ -1) + f
	l = A - 1
	C = l + f
	if C <= B {
		c = p
		goto a
	}
	n = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < l {
		goto z
	}
	o = l
A:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn23521(m, q, o, 0)
	a = m.M
	b = m.StepsLeft
	if ay < 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	g = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, q, 9059171, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = base.B2i32(g < 0)
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if U&base.B2i32(r == 27) != 0 {
		goto B
	}
	if g < 0 {
		s = r
		goto e
	}
	if g != 1 {
		goto f
	}
	D = o + f
	if C <= D {
		c = 0
		goto a
	}
	n = D
	goto y
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	c = 0
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	c = 0
	goto a
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	c = 0
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		c = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
w:
	c = 0
	goto a
x:
	c = 1802
	goto a
f:
	c = 778
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	goto f
C:
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	s = V
	goto e
z:
	o = n
	goto A
u:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(W)>>2) & 1
	c = 0
	goto a
v:
	X = u & 65531
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(X)
	c = 0
	goto a
s:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(Z)>>4) & 1
	c = 0
	goto a
t:
	aa = w & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aa)
	c = 0
	goto a
r:
	m.StepsLeft = b - 1
	ai = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		c = e
		goto a
	}
	goto d
	goto d
}
func Fn21846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, z, j, A, k, p, l, q, d, r int64
	var e, B, C, D, s, E, F, G, H, I, f, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, n, ac, ad int32
	var ae, t, af, ag, ah, g, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, u, v, at, au, av, o, aw, ax, ay, w, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, x, aK, aL, y int32
	_, _, _, _, _, _, _ = F, O, Q, am, ao, aE, aG
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = base.I64_extend_i32_u(l1)
	if uint64(i) < uint64(h) {
		goto g
	}
	c = i + h + 10
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		d = c
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if B != 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if D&16 != 0 {
		d = c
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	j = z + i
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	A = int64(*(*int32)(unsafe.Add(a, uint32(E)+128)))
	k = A + 1
	if uint64(k) < uint64(j) {
		goto i
	}
	if uint64(c) < uint64(k) {
		goto j
	}
	l = k
k:
	if uint64(j) < uint64(l) {
		goto l
	}
	q = j + 1
m:
	d = q
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = av - 8
	aw = *(*int32)(unsafe.Add(a, _consts[126]))
	if aw == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	w = Fn21365(m, o, d+9)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if w != 0 {
		goto q
	}
r:
	aA = *(*int32)(unsafe.Add(a, _consts[130]))
	if aA != 0 {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	aL = aK | x
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aL)
	m.StepsLeft = b
	return 7
g:
	c = h << 1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	m.StepsLeft = b - 1
	F = Fn21418(m, s, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = I - 8
	p = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2 <= uint64(p) {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, _consts[130]))
	if J != 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	W = V | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(W)
	m.StepsLeft = b
	return 18
a:
	m.StepsLeft = b
	return 0
u:
	*(*int64)(unsafe.Add(a, uint32(f))) = p - 1
	goto c
v:
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 46129364
	P = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = P - L
	Q = 46129400
	R = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = R - 1
	goto w
j:
	l = c
	goto k
l:
	q = l
	goto m
d:
	m.StepsLeft = b
	return y
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	y = 0
	goto d
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if Y != 0 {
		y = 1
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[126]))
	if Z == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	n = Fn21363(m, d+9)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	ae = ad | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ae)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto B
	}
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ag != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = ah - 8
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(r) {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, _consts[130]))
	if ai != 0 {
		goto E
	}
F:
	aq = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	m.StepsLeft = b
	return 7
z:
	*(*int64)(unsafe.Add(a, uint32(n))) = 1
	u = n + 8
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto G
	}
H:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto e
x:
	m.StepsLeft = b - 1
	aa = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto A
	}
	goto y
B:
	m.StepsLeft = b - 1
	Fn21483(m, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = r - 1
	goto f
E:
	aj = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 46129364
	an = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = an - ak
	ao = 46129400
	ap = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = ap - 1
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u, at, v)
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 8
	goto e
o:
	m.StepsLeft = b - 1
	ax = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto r
	}
	goto p
s:
	aB = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 46129364
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = aF - aC
	aG = 46129400
	aH = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = aH - 1
	goto t
}
func Fn22175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, F, G, H, I, J, c, K, f, d, L, n, k, o, p int32
	var N, w, O, P, Q, x, R, S, y, q, T, U, V, W, g, z int32
	var X, Y, Z, A, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, B, at, r, h, au, av, aw, ax int32
	var i, C, s, ay, az, aA, aB, j, t, aC, D, aD, aE, aF, l, E int32
	_, _, _, _, _, _ = U, al, an, av, az, aD
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == u {
		goto c
	}
	c = v
d:
	if l1 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aC <= t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	l = aF + t*20
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(l))) = 9
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	I = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto d
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	H = G | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(H)
	goto h
a:
	m.StepsLeft = b
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn22024(m, K, f, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	if base.B2i32(d == n)|base.B2i32(f <= n) == n {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if T <= q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = W + q*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = 91
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+83)))
	if X != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+104))
	as = *(*int32)(unsafe.Add(a, uint32(c)+108))
	B = ar + as*20
	*(*int32)(unsafe.Add(a, uint32(B-4))) = d
	at = 247
	*(*uint8)(unsafe.Add(a, uint32(B-19))) = uint8(at)
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = r + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if au <= r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = ax + r*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = 14
o:
	C = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ay <= s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = aB + s*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 81
	m.StepsLeft = b
	return
i:
	k = l1 + 8
	o = d + 20
	p = u
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	w = Fn21550(m, l0, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	x = Q
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	*(*uint8)(unsafe.Add(a, uint32(R+p))) = uint8(S)
	y = p + 1
	if f != y {
		k = k + 16
		o = o + 4
		p = y
		goto q
	}
	goto j
r:
	x = w
	goto s
k:
	m.StepsLeft = b - 1
	U = Fn21529(m, c, 91, l3, l2, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
m:
	if d == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+536))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aa) <= uint32(d) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(ab) <= uint32(d) {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if !(uint32(d) < uint32(ad)) {
		ae = *(*int32)(unsafe.Add(a, uint32(e)+344))
		*(*int32)(unsafe.Add(a, uint32(d))) = ae
		*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
		goto b
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if af != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, _consts[130]))
	if ah != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	goto b
v:
	m.StepsLeft = b - 1
	Fn21357(m, e, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 46129364
	am = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = am - aj
	an = 46129400
	ao = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = ao - 1
	goto x
n:
	m.StepsLeft = b - 1
	av = Fn21529(m, c, 14, h, l4, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn21529(m, c, 81, l2, l3, C)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	D = 0
	m.StepsLeft = b - 1
	aD = Fn21529(m, c, 9, D, l4, D)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn22323(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, mx, p, av, gD, gE, my, mz, mA, mB, w, aw, gF, gG, mC, mD int32
	var mE, mF, cv, cw, bd, i, c, ax, mG, gH, cx, mH, gI, mI, mJ, gJ int32
	var cy, mK, mL, mM, gK, be, gL, mN, gM, mO, mP, mQ, mR, mS, gN, mT int32
	var gO, mU, gP, gQ, mV, mW, mX, cz, cA, mY, cB, gR, cC, mZ, gS, gT int32
	var cD, m0, cE, bf, gU, m1, m2, gV, m3, m4, cF, gW, m5, m6, m7, gX int32
	var gY, gZ, bg, cG, m8, m9, na, cH, cI, nb, nc, g0, g1, nd, ne, g2 int32
	var cJ, g3, nf, cK, cL, g4, ng, nh, cM, ni, nj, bh, ay, az, g5, g6 int32
	var nk, g7, cN, aA, g8, cO, cP, cQ, cR, g9, cS, ha, aB, hb, hc, hd int32
	var nl, cT, cU, aC, nm, cV, nn, no, np, bi, he, hf, cW, j, d, aD int32
	var nq, hg, cX, nr, hh, ns, nt, hi, cY, nu, nv, nw, hj, bj, hk, nx int32
	var hl, ny, nz, nA, nB, nC, hm, nD, hn, nE, ho, hp, nF, nG, nH, cZ int32
	var c0, nI, c1, hq, c2, nJ, hr, hs, c3, nK, c4, bk, ht, nL, nM, hu int32
	var nN, nO, c5, hv, nP, nQ, nR, hw, hx, hy, bl, c6, nS, nT, nU, c7 int32
	var c8, nV, nW, hz, hA, nX, nY, hB, c9, hC, nZ, da, db, hD, n0, n1 int32
	var dc, n2, n3, bm, aE, aF, hE, hF, n4, hG, dd, aG, hH, de, df, dg int32
	var dh, hI, di, hJ, aH, hK, hL, hM, n5, dj, dk, aI, n6, dl, n7, n8 int32
	var dm, bn, dn, bo, k, e, aJ, n9, hN, do, oa, hO, ob, oc, hP, dp int32
	var od, oe, of, hQ, bp, hR, og, hS, oh, oi, oj, ok, ol, hT, om, hU int32
	var on, hV, hW, oo, op, oq, dq, dr, or, ds, hX, dt, os, hY, hZ, du int32
	var ot, dv, bq, h0, ou, ov, h1, ow, ox, dw, h2, oy, oz, oA, h3, h4 int32
	var h5, br, dx, oB, oC, oD, dy, dz, oE, oF, h6, h7, oG, oH, h8, dA int32
	var h9, oI, dB, dC, ia, oJ, oK, dD, oL, oM, bs, aK, aL, ib, ic, oN int32
	var id, dE, aM, ie, dF, dG, dH, dI, ig, dJ, ih, aN, ii, ij, ik, oO int32
	var dK, dL, aO, oP, dM, oQ, oR, dN, il, dO, bt, im, bu, in, dP, io int32
	var bv, ip, l, f, aP, oS, iq, dQ, oT, ir, oU, oV, is, dR, oW, oX int32
	var oY, it, bw, iu, oZ, iv, o0, o1, o2, o3, o4, iw, o5, ix, o6, iy int32
	var iz, o7, o8, o9, dS, dT, pa, dU, iA, dV, pb, iB, iC, dW, pc, dX int32
	var bx, iD, pd, pe, iE, pf, pg, dY, iF, ph, pi, pj, iG, iH, iI, by int32
	var dZ, pk, pl, pm, d0, d1, pn, po, iJ, iK, pp, pq, iL, d2, iM, pr int32
	var d3, d4, iN, ps, pt, d5, pu, pv, bz, aQ, aR, iO, iP, pw, iQ, d6 int32
	var aS, iR, d7, d8, d9, ea, iS, eb, iT, aT, iU, iV, iW, px, ec, ed int32
	var aU, py, ee, pz, pA, pB, iX, iY, ef, eg, n, g, aV, pC, iZ, eh int32
	var pD, i0, pE, pF, i1, ei, pG, pH, pI, i2, bA, i3, pJ, i4, pK, pL int32
	var pM, pN, pO, i5, pP, i6, pQ, i7, i8, pR, pS, pT, ej, ek, pU, el int32
	var i9, em, pV, ja, jb, en, pW, eo, bB, jc, pX, pY, jd, pZ, p0, ep int32
	var je, p1, p2, p3, jf, jg, jh, bC, eq, p4, p5, p6, er, es, p7, p8 int32
	var ji, jj, p9, qa, jk, et, jl, qb, eu, ev, jm, qc, qd, ew, qe, qf int32
	var bD, aW, aX, jn, jo, qg, jp, ex, aY, jq, ey, ez, eA, eB, jr, eC int32
	var js, aZ, jt, ju, jv, qh, eD, eE, a0, qi, eF, qj, qk, eG, bE, eH int32
	var bF, o, h, a1, ql, jw, eI, qm, jx, qn, qo, jy, eJ, qp, qq, qr int32
	var jz, bG, jA, qs, jB, qt, qu, qv, qw, qx, jC, qy, jD, qz, jE, jF int32
	var qA, qB, qC, eK, eL, qD, eM, jG, eN, qE, jH, jI, eO, qF, eP, bH int32
	var jJ, qG, qH, jK, qI, qJ, eQ, jL, qK, qL, qM, jM, jN, jO, bI, eR int32
	var qN, qO, qP, eS, eT, qQ, qR, jP, jQ, qS, qT, jR, eU, jS, qU, eV int32
	var eW, jT, qV, qW, eX, qX, qY, bJ, a2, a3, jU, jV, qZ, jW, eY, a4 int32
	var jX, eZ, e0, e1, e2, jY, e3, jZ, a5, j0, j1, j2, q0, e4, e5, a6 int32
	var q1, e6, q2, q3, e7, bK, j3, e8, bL, bM, e9, q4, q5, q6, bN, q7 int32
	var q8, bO, q9, ra, rb, rc int32
	var bP, a7, j4, j5, fa, j6, bQ, j7, j8, fb, bR, j9, fc, fd, fe, ka int64
	var kb, kc, D, W, ff, kd, ke, kf, fg, fh, bS, fi, kg, kh, x, rd int64
	var re, rf, rg, ki, kj, kk, bT, kl, fj, km, kn, E, ko, kp, bU, fk int64
	var fl, kq, fm, X, fn, F, kr, ks, Y, bV, fo, Z, q, bW, a8, kt int64
	var ku, fp, kv, bX, kw, kx, fq, bY, ky, fr, fs, ft, kz, kA, kB, G int64
	var aa, fu, kC, kD, kE, fv, fw, bZ, fx, kF, kG, y, rh, ri, rj, rk int64
	var kH, kI, kJ, b0, kK, fy, kL, kM, H, kN, kO, b1, fz, fA, kP, fB int64
	var ab, fC, I, kQ, kR, ac, b2, fD, ad, r, b3, a9, kS, kT, fE, kU int64
	var b4, kV, kW, fF, b5, kX, fG, fH, fI, kY, kZ, k0, J, ae, fJ, k1 int64
	var k2, k3, fK, fL, b6, fM, k4, k5, z, rl, rm, rn, ro, k6, k7, k8 int64
	var b7, k9, fN, la, lb, K, lc, ld, b8, fO, fP, le, fQ, af, fR, L int64
	var lf, lg, ag, b9, fS, ah, s, ca, ba, lh, li, fT, lj, cb, lk, ll int64
	var fU, cc, lm, fV, fW, fX, ln, lo, lp, N, ai, fY, lq, lr, ls, fZ int64
	var f0, cd, f1, lt, lu, A, rp, rq, rr, rs, lv, lw, lx, ce, ly, f2 int64
	var lz, lA, O, lB, lC, cf, f3, f4, lD, f5, aj, f6, P, lE, lF, ak int64
	var cg, f7, al, t, ch, bb, lG, lH, f8, lI, ci, lJ, lK, f9, cj, lL int64
	var ga, gb, gc, lM, lN, lO, Q, am, gd, lP, lQ, lR, ge, gf, ck, gg int64
	var lS, lT, B, rt, ru, rv, rw, lU, lV, lW, cl, lX, gh, lY, lZ, R int64
	var l3, l4, cm, gi, gj, l5, gk, an, gl, S, l6, l7, ao, cn, gm, ap int64
	var u, co, bc, l8, l9, gn, ma, cp, mb, mc, gp, cq, md, gq, gr, gs int64
	var me, mf, mg, T, aq, gt, mh, mi, mj, gu, gv, cr, gw, mk, ml, C int64
	var rx, ry, rz, rA, mm, mn, mo, cs, mp, gx, mq, mr, U, ms, mt, ct int64
	var gy, gz, mu, gA, ar, gB, V, mv, mw, as, cu, gC, at, v int64
	au = 0
	mx = m.G0
	p = mx - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if av == au {
		w = au
		goto ae
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(av)+16)))
	gE = 514
	if gD&gE != gE {
		goto as
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	if my != 1 {
		goto as
	}
	mz = *(*int32)(unsafe.Add(a, uint32(av)+8))
	w = mz
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aw == 0 {
		goto m
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+16)))
	gG = 514
	if gF&gG != gG {
		goto at
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+18)))
	if mC != 1 {
		goto at
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cv = mD
bq:
	if base.B2i32(w == 0)|base.B2i32(cv == 0) != 0 {
		goto m
	}
	cw = 0
	bd = au
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cw == 186)|base.B2i32(cw == 22) == 0 {
		goto bs
	}
	bi = bd
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = he
	hf = bi + w
	cW = he
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = cW + hf
	d = p + 12
	bW = 0
	a8 = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[135]))))
	switch nq {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2, 27:
		H = a8
		goto t
	case 3:
		goto av
	case 4, 5:
		goto bw
	case 6:
		goto bx
	case 7:
		goto by
	case 8:
		goto bz
	case 9:
		goto bA
	case 10:
		goto bB
	case 11:
		goto bC
	case 12:
		goto bD
	case 13:
		goto bE
	case 14:
		goto bF
	case 15:
		goto bG
	case 16:
		goto bH
	case 17:
		goto bI
	case 18:
		goto bJ
	case 19:
		goto bK
	case 20:
		goto bL
	case 21:
		goto bM
	case 22:
		goto bN
	case 23:
		goto bO
	case 24:
		goto bP
	case 25:
		goto bQ
	case 26:
		goto bR
	default:
	case 29:
		goto bS
	case 30:
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
a:
	ac = 1
F:
	r = ac
g:
	dm = cW + base.I32_wrap_i64(r)
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bn&-2 == 184 {
		cW = dm
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	if bn == 22 {
		goto bU
	}
	bu = bn
	in = dm
bV:
	dP = in + bi
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	if bu != 120 {
		goto bW
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = io
	bv = io
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ip
	l = bv + (dP + w)
	f = p + 12
	ca = 0
	ba = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[135]))))
	switch oS {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2, 27:
		O = ba
		goto u
	case 3:
		goto aw
	case 4, 5:
		goto b0
	case 6:
		goto b1
	case 7:
		goto b2
	case 8:
		goto b3
	case 9:
		goto b4
	case 10:
		goto b5
	case 11:
		goto b6
	case 12:
		goto b7
	case 13:
		goto b8
	case 14:
		goto b9
	case 15:
		goto ca
	case 16:
		goto cb
	case 17:
		goto cc
	case 18:
		goto cd
	case 19:
		goto ce
	case 20:
		goto cf
	case 21:
		goto cg
	case 22:
		goto ch
	case 23:
		goto ci
	case 24:
		goto cj
	case 25:
		goto ck
	case 26:
		goto cl
	default:
	case 29:
		goto cm
	case 30:
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
b:
	ak = 1
G:
	t = ak
h:
	pB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 4294967293 < uint32(pB-186) {
		bv = base.I32_wrap_i64(t) + bv
		goto bX
	}
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = iX
	iY = bv + dP
	ef = w + iY
	eg = iX
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = eg + ef
	g = p + 12
	ch = 0
	bb = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[135]))))
	switch pC {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2, 27:
		R = bb
		goto v
	case 3:
		goto ax
	case 4, 5:
		goto cr
	case 6:
		goto cs
	case 7:
		goto ct
	case 8:
		goto cu
	case 9:
		goto cv
	case 10:
		goto cw
	case 11:
		goto cx
	case 12:
		goto cy
	case 13:
		goto cz
	case 14:
		goto cA
	case 15:
		goto cB
	case 16:
		goto cC
	case 17:
		goto cD
	case 18:
		goto cE
	case 19:
		goto cF
	case 20:
		goto cG
	case 21:
		goto cH
	case 22:
		goto cI
	case 23:
		goto cJ
	case 24:
		goto cK
	case 25:
		goto cL
	case 26:
		goto cM
	default:
	case 29:
		goto cN
	case 30:
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
c:
	ao = 1
H:
	u = ao
i:
	eG = eg + base.I32_wrap_i64(u)
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bE&-2 == 184 {
		eg = eG
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bE
	if bE != 22 {
		bM = bE
		e9 = eG
		goto ay
	}
	eH = eG
	bF = 1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = eH + ef
	h = p + 12
	co = 0
	bc = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[135]))))
	switch ql {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2, 27:
		U = bc
		goto w
	case 3:
		goto az
	case 4, 5:
		goto cS
	case 6:
		goto cT
	case 7:
		goto cU
	case 8:
		goto cV
	case 9:
		goto cW
	case 10:
		goto cX
	case 11:
		goto cY
	case 12:
		goto cZ
	case 13:
		goto c0
	case 14:
		goto c1
	case 15:
		goto c2
	case 16:
		goto c3
	case 17:
		goto c4
	case 18:
		goto c5
	case 19:
		goto c6
	case 20:
		goto c7
	case 21:
		goto c8
	case 22:
		goto c9
	case 23:
		goto da
	case 24:
		goto db
	case 25:
		goto dc
	case 26:
		goto dd
	default:
	case 29:
		goto de
	case 30:
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
d:
	as = 1
I:
	v = as
j:
	e7 = eH + base.I32_wrap_i64(v)
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch bK - 22 {
	case 0:
		goto dg
	case 1:
		goto dh
	default:
	}
	if bK != 186 {
		e8 = bK
		bL = bF
		goto af
	}
	bM = bK
	e9 = e7
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bM
	m.StepsLeft = b - 1
	q4 = Fn22318(m, l0, bM, ef, e9, cv, p+4)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto R
	}
	if q4 != 0 {
		goto m
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q6 != 0 {
		bi = iY
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+17)))
	if q7&144 == 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn21417(m, bN, 1)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto R
	}
m:
	m.G0 = p + 16
	m.StepsLeft = b
	return
as:
	if gD&1 != 0 {
		w = au
		goto ae
	}
	m.StepsLeft = b - 1
	mA = Fn21370(m, av, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB == 0 {
		w = mA
		goto ae
	}
R:
	m.StepsLeft = b
	return
at:
	if gF&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	mE = Fn21370(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto R
	}
	cv = mE
	goto bq
bs:
	i = bd + w
	c = p + 8
	bP = 0
	a7 = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[135]))))
	switch mG {
	case 0:
		goto dj
	case 1:
		goto dk
	case 2, 27:
		E = a7
		goto x
	case 3:
		goto aA
	case 4, 5:
		goto dl
	case 6:
		goto dm
	case 7:
		goto dn
	case 8:
		goto do
	case 9:
		goto dp
	case 10:
		goto dq
	case 11:
		goto dr
	case 12:
		goto ds
	case 13:
		goto dt
	case 14:
		goto du
	case 15:
		goto dv
	case 16:
		goto dw
	case 17:
		goto dx
	case 18:
		goto dy
	case 19:
		goto dz
	case 20:
		goto dA
	case 21:
		goto dB
	case 22:
		goto dC
	case 23:
		goto dD
	case 24:
		goto dE
	case 25:
		goto dF
	case 26:
		goto dG
	default:
	case 29:
		goto dH
	case 30:
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
e:
	Y = 1
J:
	q = Y
k:
	np = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cw = np
	bd = bd + base.I32_wrap_i64(q)
	goto br
n:
	q = 2
	goto k
y:
	q = Z
	goto k
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	Z = fo
	goto y
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	Z = bV
	goto y
K:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[136]))))
	if nm&70 == 0 {
		Y = F
		goto J
	}
	cV = base.I32_wrap_i64(F) + i + 1
	kr = F
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ks = kr + 1
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[136]))))
	if no&70 != 0 {
		cV = cV + 1
		kr = ks
		goto dJ
	}
	Y = ks
	goto J
ah:
	bh = 0
	ay = gQ
	az = gP
	bU = bP
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ay-58)&255) <= 245 {
		goto dL
	}
	g6 = az
dM:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bh+(i+1)))))
	bh = bh + 1
	ay = nk
	az = g6
	bU = bU + 1
	goto dK
x:
	cM = i + base.I32_wrap_i64(E)
	ko = E - 1
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = ko + 1
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni)+uint32(_consts[136]))))
	if nj&70 != 0 {
		cM = cM + 1
		ko = kp
		goto dN
	}
	fo = kp
	goto ag
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto e
dH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = 0
	goto k
dI:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ng != 187 {
		E = a7
		goto x
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nh != 191 {
		E = a7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = 3
	goto k
dj:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ne != 39 {
		E = a7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	g2 = i + 1
	kk = 1
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = kk + 1
	cJ = g2 + 1
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[136]))))
	if nf&8 != 0 {
		g2 = cJ
		kk = bT
		goto dO
	}
	if g3 == 39 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cK = cJ
	fj = bT
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	g4 = 0
	if base.B2i32(cL == g4)|base.B2i32(cL == 39) == g4 {
		goto dS
	}
	km = fj
	kn = base.I64_extend_i32_u(base.B2i32(cL != 0))
dT:
	q = kn + km
	goto k
dk:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+uint32(_consts[135]))))
	if 2 < uint32(m4) {
		E = a7
		goto x
	}
	cF = i + 2
	kh = 1
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = kh + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[135]))))
	if uint32(m5) < 3 {
		cF = cF + 1
		kh = x
		goto dU
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[136]))))
	if m6&70 != 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	rd = int64(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[137]))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	re = int64(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[137]))))
	rf = base.I64_rem_s(rd*3^re<<2^x, int64(127))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rf))+uint32(_consts[138]))))
	if gY != 0 {
		goto dW
	}
aC:
	q = x
	goto k
dl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gS == 0 {
		goto dX
	}
	gT = gS
	D = 1
	W = bP
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = gT & 255
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[136]))))
	if m0&70 != 0 {
		goto dZ
	}
	if base.B2i32(cD != 40)|base.B2i32(W <= 0) == 0 {
		goto d0
	}
	if cD != 58 {
		bS = D
		fi = W
		goto aD
	}
	ke = D + 1
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(ke)))))
	if m2 != 58 {
		bS = D
		fi = W
		goto aD
	}
	kf = ke
	fg = W
d1:
	fh = kf + 1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fh)))))
	if gV != 0 {
		gT = gV
		D = fh
		W = fg
		goto dY
	}
	bS = fh
	fi = fg
aD:
	if fi != 0 {
		Y = bS
		goto J
	}
	kg = bS
d2:
	bV = kg
	goto S
dm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cC = i + 1
	kb = bP
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = kb + 1
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if 246 <= uint32((mZ-58)&255) {
		cC = cC + 1
		kb = kc
		goto d3
	}
	Y = kc
	goto J
d4:
	cB = i + 1
	fe = 1
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gR == 0 {
		bV = fe
		goto S
	}
	ka = fe + 1
	if gR != 93 {
		cB = cB + 1
		fe = ka
		goto d5
	}
	fo = ka
	goto ag
aA:
	gP = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gQ != 48 {
		goto ah
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mV|32 != 120 {
		goto ah
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[136]))))
	if mX&8 == 0 {
		goto ah
	}
	cz = i + 3
	fd = 3
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[136]))))
	if mY&8 == 0 {
		goto d7
	}
d8:
	cz = cz + 1
	fd = fd + 1
	goto d6
dG:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((mU-58)&255) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto e
d9:
	gN = gH
	fb = 1
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN == ax {
		goto eb
	}
	j9 = fb
ec:
	fc = j9 + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fc)))))
	if gO != 0 {
		gN = gO
		fb = fc
		goto ea
	}
	bV = fc
	goto S
dF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto e
dE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto e
dD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto e
dq:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mS != 124 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto n
dv:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mR != 61 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto n
dt:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch mQ - 61 {
	case 0:
		goto ef
	case 1:
		goto eg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto e
ds:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch mP - 60 {
	case 0:
		goto eh
	case 1:
		goto ei
	case 2:
		goto ej
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto e
du:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mO == 61 {
		goto ek
	}
	j8 = 1
el:
	q = j8
	goto k
dC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto e
dw:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mM != 42 {
		goto aB
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if gK == 0 {
		goto aB
	}
	be = i + 3
	gL = gK
	bQ = 3
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL == 42 {
		goto en
	}
eo:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if gM == 0 {
		j7 = bQ
		goto aE
	}
	be = be + 1
	gL = gM
	bQ = bQ + 1
	goto em
dB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto e
dA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto e
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto e
dy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto e
dx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto e
dr:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	gJ = mJ - 45
	if gJ != 0 {
		goto ep
	}
	cy = i + 2
	fa = 2
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	switch mK {
	case 0, 10:
		goto er
	default:
	}
	cy = cy + 1
	fa = fa + 1
	goto eq
dn:
	cx = i + 1
	j4 = bP
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = j4 + 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	gI = 1
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+uint32(_consts[136]))))
	if mI&gI != 0 {
		cx = cx + gI
		j4 = j5
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	Z = j5
	goto y
do:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gH != 0 {
		goto d9
	}
	bV = 1
	goto S
dp:
	if ax != 93 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = 1
	goto k
et:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto e
eu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if mL == 62 {
		goto ev
	}
	j6 = 2
ew:
	q = j6
	goto k
ep:
	if gJ == 17 {
		goto eu
	}
	goto et
er:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	Z = fa
	goto y
ev:
	j6 = 3
	goto ew
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	Z = j7
	goto y
ex:
	j7 = bQ + 1
	goto aE
en:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if mN == 47 {
		goto ex
	}
	goto eo
ek:
	j8 = 2
	goto el
eh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto n
ej:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto n
ei:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto n
eg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto n
ef:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto n
ee:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto e
ed:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto e
ey:
	if ax == 39 {
		goto ez
	}
	fo = bR
	goto ag
eb:
	bR = fb + 1
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bR)))))
	if mT != ax {
		goto ey
	}
	j9 = bR
	goto ec
ez:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	Z = bR
	goto y
d7:
	if cA != 95 {
		aC = cA
		F = fd
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto d8
dX:
	kg = 1
	goto d2
dZ:
	kf = D
	fg = W + 1
	goto d1
d0:
	cE = i + base.I32_wrap_i64(D) + 1
	ff = D + 1
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if bf == 0 {
		goto eB
	}
	kd = ff + 1
	if bf != 41 {
		goto eC
	}
eD:
	if bf == 41 {
		Y = kd
		goto J
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = ff
	goto k
eC:
	gU = 1
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[136]))))
	if m1&gU == 0 {
		cE = cE + gU
		ff = kd
		goto eA
	}
	goto eD
dV:
	E = x + 1
	goto x
aF:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nd
	goto aC
dW:
	gZ = gY
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = gZ & 255
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[140]))))
	if x != rg {
		goto T
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[141]))))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[142]))))
	if gX&223 != m8 {
		goto T
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[143]))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m9 != na&223 {
		goto T
	}
	if x < 3 {
		goto aF
	}
	cH = i + 2
	cI = cG + 44641186
	ki = x - 2
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if nb != nc&223 {
		goto T
	}
	g0 = 1
	kj = ki - 1
	if base.B2i32(kj == 0) == 0 {
		cH = cH + g0
		cI = cI + g0
		ki = kj
		goto eF
	}
	goto aF
T:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[144]))))
	if g1 != 0 {
		gZ = g1
		goto eE
	}
	goto aC
dP:
	kl = 1
	if bT&kl == 0 {
		km = bT
		kn = kl
		goto dT
	}
	goto dQ
dS:
	cK = cK + 1
	fj = fj + 1
	goto dR
aG:
	if aB|32 != 101 {
		aC = aB
		F = X
		goto K
	}
	hc = i + ha
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+1))))
	if uint32((hd-58)&255) <= 245 {
		goto eG
	}
eH:
	if hb == 156 {
		goto eI
	}
eJ:
	cT = base.I32_wrap_i64(X) + i + 2
	fn = X + 2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if uint32((cU-58)&255) <= 245 {
		goto eL
	}
eM:
	cT = cT + 1
	fn = fn + 1
	goto eK
aH:
	aA = g7
	cO = az
	cQ = 154
	fl = bU
	cN = aA
	g8 = cO
	cP = cQ
	fk = fl
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == 0 {
		goto eN
	}
	cR = base.I32_wrap_i64(fk)
	kq = fk
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = cR + 1
	fm = kq + 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+(i+1)))))
	if 245 < uint32((cS-58)&255) {
		cR = g9
		kq = fm
		goto eO
	}
	if cS != 95 {
		ha = g9
		aB = cS
		hb = g8
		X = fm
		goto aG
	}
	aA = 0
	cQ = 183
	fl = fm
	cN = aA
	cP = cQ
	fk = fl
	goto aI
eP:
	g7 = 1
	goto aH
dL:
	if ay == 95 {
		g5 = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = g5
		g6 = g5
		goto dM
	}
	if ay != 46 {
		ha = bh
		aB = ay
		hb = az
		X = bU
		goto aG
	}
	if az != 156 {
		goto eP
	}
	g7 = 0
	goto aH
eN:
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	aA = 1
	cO = cP
	cN = aA
	g8 = cO
	goto aI
eG:
	switch hd - 43 {
	case 0, 2:
	default:
		aC = aB
		F = X
		goto K
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(hc+2))))
	if uint32((nl-58)&255) < 246 {
		aC = aB
		F = X
		goto K
	}
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto eJ
eL:
	if cU == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto eM
	}
	aC = cU
	F = fn
	goto K
di:
	rc = 4
	*(*uint16)(unsafe.Add(a, uint32(bN)+16)) = uint16(rc)
	*(*int64)(unsafe.Add(a, uint32(bN))) = 1
	goto m
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+17)))
	if q9&144 != 0 {
		goto eQ
	}
	rb = 4
	*(*uint16)(unsafe.Add(a, uint32(bO)+16)) = uint16(rb)
	*(*int64)(unsafe.Add(a, uint32(bO))) = 0
	goto m
o:
	r = 2
	goto g
z:
	r = ad
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	ad = fD
	goto z
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	ad = b2
	goto z
L:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[136]))))
	if n6&70 == 0 {
		ac = I
		goto F
	}
	dl = base.I32_wrap_i64(I) + j + 1
	kQ = I
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	kR = kQ + 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+uint32(_consts[136]))))
	if n8&70 != 0 {
		dl = dl + 1
		kQ = kR
		goto eR
	}
	ac = kR
	goto F
aj:
	bm = 0
	aE = hp
	aF = ho
	b1 = bW
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aE-58)&255) <= 245 {
		goto eT
	}
	hF = aF
eU:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+(j+1)))))
	bm = bm + 1
	aE = n4
	aF = hF
	b1 = b1 + 1
	goto eS
t:
	dc = j + base.I32_wrap_i64(H)
	kN = H - 1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = kN + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(n2)+uint32(_consts[136]))))
	if n3&70 != 0 {
		dc = dc + 1
		kN = kO
		goto eV
	}
	fD = kO
	goto ai
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = 0
	goto g
bT:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n0 != 187 {
		H = a8
		goto t
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if n1 != 191 {
		H = a8
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = 3
	goto g
bu:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nY != 39 {
		H = a8
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hB = j + 1
	kJ = 1
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = kJ + 1
	c9 = hB + 1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[136]))))
	if nZ&8 != 0 {
		hB = c9
		kJ = b0
		goto eW
	}
	if hC == 39 {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	da = c9
	fy = b0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	hD = 0
	if base.B2i32(db == hD)|base.B2i32(db == 39) == hD {
		goto e0
	}
	kL = fy
	kM = base.I64_extend_i32_u(base.B2i32(db != 0))
e1:
	r = kM + kL
	goto g
bv:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[135]))))
	if 2 < uint32(nO) {
		H = a8
		goto t
	}
	c5 = j + 2
	kG = 1
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = kG + 1
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[135]))))
	if uint32(nP) < 3 {
		c5 = c5 + 1
		kG = y
		goto e2
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[136]))))
	if nQ&70 != 0 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	rh = int64(*(*uint8)(unsafe.Add(a, uint32(nR)+uint32(_consts[137]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ri = int64(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[137]))))
	rj = base.I64_rem_s(rh*3^ri<<2^y, int64(127))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rj))+uint32(_consts[138]))))
	if hx != 0 {
		goto e4
	}
aL:
	r = y
	goto g
bw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hr == 0 {
		goto e5
	}
	hs = hr
	G = 1
	aa = bW
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = hs & 255
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[136]))))
	if nK&70 != 0 {
		goto e7
	}
	if base.B2i32(c3 != 40)|base.B2i32(aa <= 0) == 0 {
		goto e8
	}
	if c3 != 58 {
		bZ = G
		fx = aa
		goto aM
	}
	kD = G + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kD)))))
	if nM != 58 {
		bZ = G
		fx = aa
		goto aM
	}
	kE = kD
	fv = aa
e9:
	fw = kE + 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fw)))))
	if hu != 0 {
		hs = hu
		G = fw
		aa = fv
		goto e6
	}
	bZ = fw
	fx = fv
aM:
	if fx != 0 {
		ac = bZ
		goto F
	}
	kF = bZ
fa:
	b2 = kF
	goto U
bx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	c2 = j + 1
	kA = bW
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = kA + 1
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if 246 <= uint32((nJ-58)&255) {
		c2 = c2 + 1
		kA = kB
		goto fb
	}
	ac = kB
	goto F
fc:
	c1 = j + 1
	ft = 1
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if hq == 0 {
		b2 = ft
		goto U
	}
	kz = ft + 1
	if hq != 93 {
		c1 = c1 + 1
		ft = kz
		goto fd
	}
	fD = kz
	goto ai
av:
	ho = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hp != 48 {
		goto aj
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nF|32 != 120 {
		goto aj
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(nG)+uint32(_consts[136]))))
	if nH&8 == 0 {
		goto aj
	}
	cZ = j + 3
	fs = 3
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[136]))))
	if nI&8 == 0 {
		goto ff
	}
fg:
	cZ = cZ + 1
	fs = fs + 1
	goto fe
bR:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((nE-58)&255) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto a
fh:
	hm = hg
	fq = 1
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hm == aD {
		goto fj
	}
	ky = fq
fk:
	fr = ky + 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fr)))))
	if hn != 0 {
		hm = hn
		fq = fr
		goto fi
	}
	b2 = fr
	goto U
bQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto a
bB:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nC != 124 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto o
bG:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nB != 61 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto o
bE:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nA - 61 {
	case 0:
		goto fn
	case 1:
		goto fo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto a
bD:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nz - 60 {
	case 0:
		goto fp
	case 1:
		goto fq
	case 2:
		goto fr
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ny == 61 {
		goto fs
	}
	kx = 1
ft:
	r = kx
	goto g
bN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto a
bH:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nw != 42 {
		goto aK
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hj == 0 {
		goto aK
	}
	bj = j + 3
	hk = hj
	bX = 3
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hk == 42 {
		goto fv
	}
fw:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hl == 0 {
		kw = bX
		goto aN
	}
	bj = bj + 1
	hk = hl
	bX = bX + 1
	goto fu
bM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto a
bC:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	hi = nt - 45
	if hi != 0 {
		goto fx
	}
	cY = j + 2
	fp = 2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	switch nu {
	case 0, 10:
		goto fz
	default:
	}
	cY = cY + 1
	fp = fp + 1
	goto fy
by:
	cX = j + 1
	kt = bW
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = kt + 1
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	hh = 1
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr)+uint32(_consts[136]))))
	if ns&hh != 0 {
		cX = cX + hh
		kt = ku
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	ad = ku
	goto z
bz:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hg != 0 {
		goto fh
	}
	b2 = 1
	goto U
bA:
	if aD != 93 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = 1
	goto g
fB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto a
fC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if nv == 62 {
		goto fD
	}
	kv = 2
fE:
	r = kv
	goto g
fx:
	if hi == 17 {
		goto fC
	}
	goto fB
fz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	ad = fp
	goto z
fD:
	kv = 3
	goto fE
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	ad = kw
	goto z
fF:
	kw = bX + 1
	goto aN
fv:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if nx == 47 {
		goto fF
	}
	goto fw
fs:
	kx = 2
	goto ft
fp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto o
fr:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto o
fq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto o
fo:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto o
fn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto o
fm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto a
fl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto a
fG:
	if aD == 39 {
		goto fH
	}
	fD = bY
	goto ai
fj:
	bY = fq + 1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bY)))))
	if nD != aD {
		goto fG
	}
	ky = bY
	goto fk
fH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	ad = bY
	goto z
ff:
	if c0 != 95 {
		aI = c0
		I = fs
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto fg
e5:
	kF = 1
	goto fa
e7:
	kE = G
	fv = aa + 1
	goto e9
e8:
	c4 = j + base.I32_wrap_i64(G) + 1
	fu = G + 1
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if bk == 0 {
		goto fJ
	}
	kC = fu + 1
	if bk != 41 {
		goto fK
	}
fL:
	if bk == 41 {
		ac = kC
		goto F
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = fu
	goto g
fK:
	ht = 1
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[136]))))
	if nL&ht == 0 {
		c4 = c4 + ht
		fu = kC
		goto fI
	}
	goto fL
e3:
	H = y + 1
	goto t
aO:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = nX
	goto aL
e4:
	hy = hx
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = hy & 255
	rk = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[140]))))
	if y != rk {
		goto V
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[141]))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[142]))))
	if hw&223 != nS {
		goto V
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[143]))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nT != nU&223 {
		goto V
	}
	if y < 3 {
		goto aO
	}
	c7 = j + 2
	c8 = c6 + 44641186
	kH = y - 2
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if nV != nW&223 {
		goto V
	}
	hz = 1
	kI = kH - 1
	if base.B2i32(kI == 0) == 0 {
		c7 = c7 + hz
		c8 = c8 + hz
		kH = kI
		goto fN
	}
	goto aO
V:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[144]))))
	if hA != 0 {
		hy = hA
		goto fM
	}
	goto aL
eX:
	kK = 1
	if b0&kK == 0 {
		kL = b0
		kM = kK
		goto e1
	}
	goto eY
e0:
	da = da + 1
	fy = fy + 1
	goto eZ
aP:
	if aH|32 != 101 {
		aI = aH
		I = ab
		goto L
	}
	hL = j + hJ
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL+1))))
	if uint32((hM-58)&255) <= 245 {
		goto fO
	}
fP:
	if hK == 156 {
		goto fQ
	}
fR:
	dj = base.I32_wrap_i64(ab) + j + 2
	fC = ab + 2
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if uint32((dk-58)&255) <= 245 {
		goto fT
	}
fU:
	dj = dj + 1
	fC = fC + 1
	goto fS
aQ:
	aG = hG
	de = aF
	dg = 154
	fA = b1
	dd = aG
	hH = de
	df = dg
	fz = fA
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd == 0 {
		goto fV
	}
	dh = base.I32_wrap_i64(fz)
	kP = fz
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = dh + 1
	fB = kP + 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+(j+1)))))
	if 245 < uint32((di-58)&255) {
		dh = hI
		kP = fB
		goto fW
	}
	if di != 95 {
		hJ = hI
		aH = di
		hK = hH
		ab = fB
		goto aP
	}
	aG = 0
	dg = 183
	fA = fB
	dd = aG
	df = dg
	fz = fA
	goto aR
fX:
	hG = 1
	goto aQ
eT:
	if aE == 95 {
		hE = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hE
		hF = hE
		goto eU
	}
	if aE != 46 {
		hJ = bm
		aH = aE
		hK = aF
		ab = b1
		goto aP
	}
	if aF != 156 {
		goto fX
	}
	hG = 0
	goto aQ
fV:
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	aG = 1
	de = df
	dd = aG
	hH = de
	goto aR
fO:
	switch hM - 43 {
	case 0, 2:
	default:
		aI = aH
		I = ab
		goto L
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(hL+2))))
	if uint32((n5-58)&255) < 246 {
		aI = aH
		I = ab
		goto L
	}
	goto fP
fQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto fR
fT:
	if dk == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto fU
	}
	aI = dk
	I = fC
	goto L
bU:
	dn = dm
	bo = 1
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = dn + hf
	e = p + 12
	b3 = 0
	a9 = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[135]))))
	switch n9 {
	case 0:
		goto fZ
	case 1:
		goto f0
	case 2, 27:
		K = a9
		goto A
	case 3:
		goto aS
	case 4, 5:
		goto f1
	case 6:
		goto f2
	case 7:
		goto f3
	case 8:
		goto f4
	case 9:
		goto f5
	case 10:
		goto f6
	case 11:
		goto f7
	case 12:
		goto f8
	case 13:
		goto f9
	case 14:
		goto ga
	case 15:
		goto gb
	case 16:
		goto gc
	case 17:
		goto gd
	case 18:
		goto ge
	case 19:
		goto gf
	case 20:
		goto gg
	case 21:
		goto gh
	case 22:
		goto gi
	case 23:
		goto gj
	case 24:
		goto gk
	case 25:
		goto gl
	case 26:
		goto gm
	default:
	case 29:
		goto gn
	case 30:
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
f:
	ag = 1
M:
	s = ag
l:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch dN - 22 {
	case 0:
		goto gq
	case 1:
		goto gr
	default:
	}
	if dN == 186 {
		goto aJ
	}
	dO = dN
	bt = bo
aT:
	im = dn + base.I32_wrap_i64(s)
	if 0 < bt {
		dn = im
		bo = bt
		goto fY
	}
	bu = dO
	in = im
	goto bV
p:
	s = 2
	goto l
B:
	s = ah
	goto l
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	ah = fS
	goto B
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	ah = b9
	goto B
N:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[136]))))
	if oP&70 == 0 {
		ag = L
		goto M
	}
	dM = base.I32_wrap_i64(L) + k + 1
	lf = L
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	lg = lf + 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(oQ)+uint32(_consts[136]))))
	if oR&70 != 0 {
		dM = dM + 1
		lf = lg
		goto gs
	}
	ag = lg
	goto M
al:
	bs = 0
	aK = hW
	aL = hV
	b8 = b3
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aK-58)&255) <= 245 {
		goto gu
	}
	ic = aL
gv:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(k+1)))))
	bs = bs + 1
	aK = oN
	aL = ic
	b8 = b8 + 1
	goto gt
A:
	dD = k + base.I32_wrap_i64(K)
	lc = K - 1
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = lc + 1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+uint32(_consts[136]))))
	if oM&70 != 0 {
		dD = dD + 1
		lc = ld
		goto gw
	}
	fS = ld
	goto ak
aU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto f
gn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = 0
	goto l
gp:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oJ != 187 {
		K = a9
		goto A
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oK != 191 {
		K = a9
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = 3
	goto l
fZ:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oH != 39 {
		K = a9
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	h8 = k + 1
	k8 = 1
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = k8 + 1
	dA = h8 + 1
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[136]))))
	if oI&8 != 0 {
		h8 = dA
		k8 = b7
		goto gx
	}
	if h9 == 39 {
		goto gy
	}
gz:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dB = dA
	fN = b7
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	ia = 0
	if base.B2i32(dC == ia)|base.B2i32(dC == 39) == ia {
		goto gB
	}
	la = fN
	lb = base.I64_extend_i32_u(base.B2i32(dC != 0))
gC:
	s = lb + la
	goto l
f0:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[135]))))
	if 2 < uint32(ox) {
		K = a9
		goto A
	}
	dw = k + 2
	k5 = 1
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = k5 + 1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[135]))))
	if uint32(oy) < 3 {
		dw = dw + 1
		k5 = z
		goto gD
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[136]))))
	if oz&70 != 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	rl = int64(*(*uint8)(unsafe.Add(a, uint32(oA)+uint32(_consts[137]))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	rm = int64(*(*uint8)(unsafe.Add(a, uint32(h3)+uint32(_consts[137]))))
	rn = base.I64_rem_s(rl*3^rm<<2^z, int64(127))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rn))+uint32(_consts[138]))))
	if h4 != 0 {
		goto gF
	}
aV:
	s = z
	goto l
f1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if hY == 0 {
		goto gG
	}
	hZ = hY
	J = 1
	ae = b3
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = hZ & 255
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[136]))))
	if ot&70 != 0 {
		goto gI
	}
	if base.B2i32(du != 40)|base.B2i32(ae <= 0) == 0 {
		goto gJ
	}
	if du != 58 {
		b6 = J
		fM = ae
		goto aW
	}
	k2 = J + 1
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(k2)))))
	if ov != 58 {
		b6 = J
		fM = ae
		goto aW
	}
	k3 = k2
	fK = ae
gK:
	fL = k3 + 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fL)))))
	if h1 != 0 {
		hZ = h1
		J = fL
		ae = fK
		goto gH
	}
	b6 = fL
	fM = fK
aW:
	if fM != 0 {
		ag = b6
		goto M
	}
	k4 = b6
gL:
	b9 = k4
	goto W
f2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dt = k + 1
	kZ = b3
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = kZ + 1
	os = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if 246 <= uint32((os-58)&255) {
		dt = dt + 1
		kZ = k0
		goto gM
	}
	ag = k0
	goto M
gN:
	ds = k + 1
	fI = 1
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hX == 0 {
		b9 = fI
		goto W
	}
	kY = fI + 1
	if hX != 93 {
		ds = ds + 1
		fI = kY
		goto gO
	}
	fS = kY
	goto ak
aS:
	hV = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = hV
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if hW != 48 {
		goto al
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oo|32 != 120 {
		goto al
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op)+uint32(_consts[136]))))
	if oq&8 == 0 {
		goto al
	}
	dq = k + 3
	fH = 3
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[136]))))
	if or&8 == 0 {
		goto gQ
	}
gR:
	dq = dq + 1
	fH = fH + 1
	goto gP
gm:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((on-58)&255) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto f
gS:
	hT = hN
	fF = 1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hT == aJ {
		goto gU
	}
	kX = fF
gV:
	fG = kX + 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fG)))))
	if hU != 0 {
		hT = hU
		fF = fG
		goto gT
	}
	b9 = fG
	goto W
gl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto f
gk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto f
gj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto f
f6:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ol != 124 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	goto p
gb:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ok != 61 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto p
f9:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oj - 61 {
	case 0:
		goto gY
	case 1:
		goto gZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto f
f8:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oi - 60 {
	case 0:
		goto g0
	case 1:
		goto g1
	case 2:
		goto g2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto f
ga:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oh == 61 {
		goto g3
	}
	kW = 1
g4:
	s = kW
	goto l
gi:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto f
gc:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if of != 42 {
		goto aU
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if hQ == 0 {
		goto aU
	}
	bp = k + 3
	hR = hQ
	b4 = 3
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hR == 42 {
		goto g6
	}
g7:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hS == 0 {
		kV = b4
		goto aX
	}
	bp = bp + 1
	hR = hS
	b4 = b4 + 1
	goto g5
gh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto f
gg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto f
gf:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
ge:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto f
gd:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto f
f7:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	hP = oc - 45
	if hP != 0 {
		goto g8
	}
	dp = k + 2
	fE = 2
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	switch od {
	case 0, 10:
		goto ha
	default:
	}
	dp = dp + 1
	fE = fE + 1
	goto g9
f3:
	do = k + 1
	kS = b3
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = kS + 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	hO = 1
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(oa)+uint32(_consts[136]))))
	if ob&hO != 0 {
		do = do + hO
		kS = kT
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	ah = kT
	goto B
f4:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if hN != 0 {
		goto gS
	}
	b9 = 1
	goto W
f5:
	if aJ != 93 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = 1
	goto l
hc:
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto f
hd:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oe == 62 {
		goto he
	}
	kU = 2
hf:
	s = kU
	goto l
g8:
	if hP == 17 {
		goto hd
	}
	goto hc
ha:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	ah = fE
	goto B
he:
	kU = 3
	goto hf
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	ah = kV
	goto B
hg:
	kV = b4 + 1
	goto aX
g6:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if og == 47 {
		goto hg
	}
	goto g7
g3:
	kW = 2
	goto g4
g0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	goto p
g2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto p
g1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	goto p
gZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	goto p
gY:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	goto p
gX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto f
gW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto f
hh:
	if aJ == 39 {
		goto hi
	}
	fS = b5
	goto ak
gU:
	b5 = fF + 1
	om = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(b5)))))
	if om != aJ {
		goto hh
	}
	kX = b5
	goto gV
hi:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	ah = b5
	goto B
gQ:
	if dr != 95 {
		aO = dr
		L = fH
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto gR
gG:
	k4 = 1
	goto gL
gI:
	k3 = J
	fK = ae + 1
	goto gK
gJ:
	dv = k + base.I32_wrap_i64(J) + 1
	fJ = J + 1
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if bq == 0 {
		goto hk
	}
	k1 = fJ + 1
	if bq != 41 {
		goto hl
	}
hm:
	if bq == 41 {
		ag = k1
		goto M
	}
hk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fJ
	goto l
hl:
	h0 = 1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[136]))))
	if ou&h0 == 0 {
		dv = dv + h0
		fJ = k1
		goto hj
	}
	goto hm
gE:
	K = z + 1
	goto A
aY:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = oG
	goto aV
gF:
	h5 = h4
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = h5 & 255
	ro = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[140]))))
	if z != ro {
		goto X
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[141]))))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[142]))))
	if h3&223 != oB {
		goto X
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[143]))))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oC != oD&223 {
		goto X
	}
	if z < 3 {
		goto aY
	}
	dy = k + 2
	dz = dx + 44641186
	k6 = z - 2
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if oE != oF&223 {
		goto X
	}
	h6 = 1
	k7 = k6 - 1
	if base.B2i32(k7 == 0) == 0 {
		dy = dy + h6
		dz = dz + h6
		k6 = k7
		goto ho
	}
	goto aY
X:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[144]))))
	if h7 != 0 {
		h5 = h7
		goto hn
	}
	goto aV
gy:
	k9 = 1
	if b7&k9 == 0 {
		la = b7
		lb = k9
		goto gC
	}
	goto gz
gB:
	dB = dB + 1
	fN = fN + 1
	goto gA
aZ:
	if aN|32 != 101 {
		aO = aN
		L = af
		goto N
	}
	ij = k + ih
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij+1))))
	if uint32((ik-58)&255) <= 245 {
		goto hp
	}
hq:
	if ii == 156 {
		goto hr
	}
hs:
	dK = base.I32_wrap_i64(af) + k + 2
	fR = af + 2
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if uint32((dL-58)&255) <= 245 {
		goto hu
	}
hv:
	dK = dK + 1
	fR = fR + 1
	goto ht
a0:
	aM = id
	dF = aL
	dH = 154
	fP = b8
	dE = aM
	ie = dF
	dG = dH
	fO = fP
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == 0 {
		goto hw
	}
	dI = base.I32_wrap_i64(fO)
	le = fO
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = dI + 1
	fQ = le + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+(k+1)))))
	if 245 < uint32((dJ-58)&255) {
		dI = ig
		le = fQ
		goto hx
	}
	if dJ != 95 {
		ih = ig
		aN = dJ
		ii = ie
		af = fQ
		goto aZ
	}
	aM = 0
	dH = 183
	fP = fQ
	dE = aM
	dG = dH
	fO = fP
	goto a1
hy:
	id = 1
	goto a0
gu:
	if aK == 95 {
		ib = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = ib
		ic = ib
		goto gv
	}
	if aK != 46 {
		ih = bs
		aN = aK
		ii = aL
		af = b8
		goto aZ
	}
	if aL != 156 {
		goto hy
	}
	id = 0
	goto a0
hw:
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	aM = 1
	dF = dG
	dE = aM
	ie = dF
	goto a1
hp:
	switch ik - 43 {
	case 0, 2:
	default:
		aO = aN
		L = af
		goto N
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(ij+2))))
	if uint32((oO-58)&255) < 246 {
		aO = aN
		L = af
		goto N
	}
	goto hq
hr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto hs
hu:
	if dL == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto hv
	}
	aO = dL
	L = fR
	goto N
gr:
	il = 22
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = il
	dO = il
	bt = bo - 1
	goto aT
gq:
	dO = 22
	bt = bo + 1
	goto aT
bW:
	if bu != 186 {
		bi = dP
		goto au
	}
	goto aJ
q:
	t = 2
	goto h
C:
	t = al
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	al = f7
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	al = cg
	goto C
O:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[136]))))
	if py&70 == 0 {
		ak = P
		goto G
	}
	ee = base.I32_wrap_i64(P) + l + 1
	lE = P
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	lF = lE + 1
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(pz)+uint32(_consts[136]))))
	if pA&70 != 0 {
		ee = ee + 1
		lE = lF
		goto hz
	}
	ak = lF
	goto G
an:
	bz = ip
	aQ = iz
	aR = iy
	cf = ca
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aQ-58)&255) <= 245 {
		goto hB
	}
	iP = aR
hC:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(bz+(l+1)))))
	bz = bz + 1
	aQ = pw
	aR = iP
	cf = cf + 1
	goto hA
u:
	d5 = l + base.I32_wrap_i64(O)
	lB = O - 1
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = lB + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(pu)+uint32(_consts[136]))))
	if pv&70 != 0 {
		d5 = d5 + 1
		lB = lC
		goto hD
	}
	f7 = lC
	goto am
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto b
cm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = 0
	goto h
cn:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ps != 187 {
		O = ba
		goto u
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pt != 191 {
		O = ba
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = 3
	goto h
bY:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pq != 39 {
		O = ba
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iL = l + 1
	lx = 1
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = lx + 1
	d2 = iL + 1
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[136]))))
	if pr&8 != 0 {
		iL = d2
		lx = ce
		goto hE
	}
	if iM == 39 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	d3 = d2
	f2 = ce
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	iN = 0
	if base.B2i32(d4 == iN)|base.B2i32(d4 == 39) == iN {
		goto hI
	}
	lz = f2
	lA = base.I64_extend_i32_u(base.B2i32(d4 != 0))
hJ:
	t = lA + lz
	goto h
bZ:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf)+uint32(_consts[135]))))
	if 2 < uint32(pg) {
		O = ba
		goto u
	}
	dY = l + 2
	lu = 1
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = lu + 1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[135]))))
	if uint32(ph) < 3 {
		dY = dY + 1
		lu = A
		goto hK
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[136]))))
	if pi&70 != 0 {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(pj)+uint32(_consts[137]))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rq = int64(*(*uint8)(unsafe.Add(a, uint32(iG)+uint32(_consts[137]))))
	rr = base.I64_rem_s(rp*3^rq<<2^A, int64(127))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rr))+uint32(_consts[138]))))
	if iH != 0 {
		goto hM
	}
a3:
	t = A
	goto h
b0:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iB == 0 {
		goto hN
	}
	iC = iB
	N = 1
	ai = ca
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = iC & 255
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[136]))))
	if pc&70 != 0 {
		goto hP
	}
	if base.B2i32(dW != 40)|base.B2i32(ai <= 0) == 0 {
		goto hQ
	}
	if dW != 58 {
		cd = N
		f1 = ai
		goto a4
	}
	lr = N + 1
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lr)))))
	if pe != 58 {
		cd = N
		f1 = ai
		goto a4
	}
	ls = lr
	fZ = ai
hR:
	f0 = ls + 1
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(f0)))))
	if iE != 0 {
		iC = iE
		N = f0
		ai = fZ
		goto hO
	}
	cd = f0
	f1 = fZ
a4:
	if f1 != 0 {
		ak = cd
		goto G
	}
	lt = cd
hS:
	cg = lt
	goto Y
b1:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	dV = l + 1
	lo = ca
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = lo + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if 246 <= uint32((pb-58)&255) {
		dV = dV + 1
		lo = lp
		goto hT
	}
	ak = lp
	goto G
hU:
	dU = l + 1
	fX = 1
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if iA == 0 {
		cg = fX
		goto Y
	}
	ln = fX + 1
	if iA != 93 {
		dU = dU + 1
		fX = ln
		goto hV
	}
	f7 = ln
	goto am
aw:
	iy = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iy
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iz != 48 {
		goto an
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o7|32 != 120 {
		goto an
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(o8)+uint32(_consts[136]))))
	if o9&8 == 0 {
		goto an
	}
	dS = l + 3
	fW = 3
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[136]))))
	if pa&8 == 0 {
		goto hX
	}
hY:
	dS = dS + 1
	fW = fW + 1
	goto hW
cl:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((o6-58)&255) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto b
hZ:
	iw = iq
	fU = 1
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iw == aP {
		goto h1
	}
	lm = fU
h2:
	fV = lm + 1
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fV)))))
	if ix != 0 {
		iw = ix
		fU = fV
		goto h0
	}
	cg = fV
	goto Y
ck:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto b
b5:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o4 != 124 {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	goto q
ca:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o3 != 61 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto q
b8:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch o2 - 61 {
	case 0:
		goto h5
	case 1:
		goto h6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto b
b7:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch o1 - 60 {
	case 0:
		goto h7
	case 1:
		goto h8
	case 2:
		goto h9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o0 == 61 {
		goto ia
	}
	ll = 1
ib:
	t = ll
	goto h
ch:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto b
cb:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if oY != 42 {
		goto a2
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if it == 0 {
		goto a2
	}
	bw = l + 3
	iu = it
	cb = 3
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iu == 42 {
		goto id
	}
ie:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if iv == 0 {
		lk = cb
		goto a5
	}
	bw = bw + 1
	iu = iv
	cb = cb + 1
	goto ic
cg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto b
b6:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	is = oV - 45
	if is != 0 {
		goto ig
	}
	dR = l + 2
	fT = 2
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	switch oW {
	case 0, 10:
		goto ii
	default:
	}
	dR = dR + 1
	fT = fT + 1
	goto ih
b2:
	dQ = l + 1
	lh = ca
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = lh + 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	ir = 1
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(oT)+uint32(_consts[136]))))
	if oU&ir != 0 {
		dQ = dQ + ir
		lh = li
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	al = li
	goto C
b3:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iq != 0 {
		goto hZ
	}
	cg = 1
	goto Y
b4:
	if aP != 93 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = 1
	goto h
ik:
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto b
il:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if oX == 62 {
		goto im
	}
	lj = 2
in:
	t = lj
	goto h
ig:
	if is == 17 {
		goto il
	}
	goto ik
ii:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	al = fT
	goto C
im:
	lj = 3
	goto in
a5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	al = lk
	goto C
io:
	lk = cb + 1
	goto a5
id:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if oZ == 47 {
		goto io
	}
	goto ie
ia:
	ll = 2
	goto ib
h7:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	goto q
h9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto q
h8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	goto q
h6:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	goto q
h5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	goto q
h4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto b
h3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto b
ip:
	if aP == 39 {
		goto iq
	}
	f7 = cc
	goto am
h1:
	cc = fU + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(cc)))))
	if o5 != aP {
		goto ip
	}
	lm = cc
	goto h2
iq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	al = cc
	goto C
hX:
	if dT != 95 {
		aU = dT
		P = fW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto hY
hN:
	lt = 1
	goto hS
hP:
	ls = N
	fZ = ai + 1
	goto hR
hQ:
	dX = l + base.I32_wrap_i64(N) + 1
	fY = N + 1
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if bx == 0 {
		goto is
	}
	lq = fY + 1
	if bx != 41 {
		goto it
	}
iu:
	if bx == 41 {
		ak = lq
		goto G
	}
is:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fY
	goto h
it:
	iD = 1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[136]))))
	if pd&iD == 0 {
		dX = dX + iD
		fY = lq
		goto ir
	}
	goto iu
hL:
	O = A + 1
	goto u
a6:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = pp
	goto a3
hM:
	iI = iH
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = iI & 255
	rs = int64(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[140]))))
	if A != rs {
		goto Z
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[141]))))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[142]))))
	if iG&223 != pk {
		goto Z
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[143]))))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pl != pm&223 {
		goto Z
	}
	if A < 3 {
		goto a6
	}
	d0 = l + 2
	d1 = dZ + 44641186
	lv = A - 2
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if pn != po&223 {
		goto Z
	}
	iJ = 1
	lw = lv - 1
	if base.B2i32(lw == 0) == 0 {
		d0 = d0 + iJ
		d1 = d1 + iJ
		lv = lw
		goto iw
	}
	goto a6
Z:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[144]))))
	if iK != 0 {
		iI = iK
		goto iv
	}
	goto a3
hF:
	ly = 1
	if ce&ly == 0 {
		lz = ce
		lA = ly
		goto hJ
	}
	goto hG
hI:
	d3 = d3 + 1
	f2 = f2 + 1
	goto hH
a7:
	if aT|32 != 101 {
		aU = aT
		P = aj
		goto O
	}
	iV = l + iT
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV+1))))
	if uint32((iW-58)&255) <= 245 {
		goto ix
	}
iy:
	if iU == 156 {
		goto iz
	}
iA:
	ec = base.I32_wrap_i64(aj) + l + 2
	f6 = aj + 2
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if uint32((ed-58)&255) <= 245 {
		goto iC
	}
iD:
	ec = ec + 1
	f6 = f6 + 1
	goto iB
a8:
	aS = iQ
	d7 = aR
	d9 = 154
	f4 = cf
	d6 = aS
	iR = d7
	d8 = d9
	f3 = f4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d6 == 0 {
		goto iE
	}
	ea = base.I32_wrap_i64(f3)
	lD = f3
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = ea + 1
	f5 = lD + 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea+(l+1)))))
	if 245 < uint32((eb-58)&255) {
		ea = iS
		lD = f5
		goto iF
	}
	if eb != 95 {
		iT = iS
		aT = eb
		iU = iR
		aj = f5
		goto a7
	}
	aS = 0
	d9 = 183
	f4 = f5
	d6 = aS
	d8 = d9
	f3 = f4
	goto a9
iG:
	iQ = 1
	goto a8
hB:
	if aQ == 95 {
		iO = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iO
		iP = iO
		goto hC
	}
	if aQ != 46 {
		iT = bz
		aT = aQ
		iU = aR
		aj = cf
		goto a7
	}
	if aR != 156 {
		goto iG
	}
	iQ = 0
	goto a8
iE:
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	aS = 1
	d7 = d8
	d6 = aS
	iR = d7
	goto a9
ix:
	switch iW - 43 {
	case 0, 2:
	default:
		aU = aT
		P = aj
		goto O
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(iV+2))))
	if uint32((px-58)&255) < 246 {
		aU = aT
		P = aj
		goto O
	}
	goto iy
iz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto iA
iC:
	if ed == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto iD
	}
	aU = ed
	P = f6
	goto O
r:
	u = 2
	goto i
D:
	u = ap
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	ap = gm
	goto D
aa:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	ap = cn
	goto D
P:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[136]))))
	if qi&70 == 0 {
		ao = S
		goto H
	}
	eF = base.I32_wrap_i64(S) + n + 1
	l6 = S
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	l7 = l6 + 1
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj)+uint32(_consts[136]))))
	if qk&70 != 0 {
		eF = eF + 1
		l6 = l7
		goto iH
	}
	ao = l7
	goto H
ap:
	bD = 0
	aW = i8
	aX = i7
	cm = ch
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aW-58)&255) <= 245 {
		goto iJ
	}
	jo = aX
iK:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bD+(n+1)))))
	bD = bD + 1
	aW = qg
	aX = jo
	cm = cm + 1
	goto iI
v:
	ew = n + base.I32_wrap_i64(R)
	l3 = R - 1
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = l3 + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[136]))))
	if qf&70 != 0 {
		ew = ew + 1
		l3 = l4
		goto iL
	}
	gm = l4
	goto ao
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto c
cN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = 0
	goto i
cO:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qc != 187 {
		R = bb
		goto v
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qd != 191 {
		R = bb
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = 3
	goto i
cp:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qa != 39 {
		R = bb
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jk = n + 1
	lW = 1
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = lW + 1
	et = jk + 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[136]))))
	if qb&8 != 0 {
		jk = et
		lW = cl
		goto iM
	}
	if jl == 39 {
		goto iN
	}
iO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eu = et
	gh = cl
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	jm = 0
	if base.B2i32(ev == jm)|base.B2i32(ev == 39) == jm {
		goto iQ
	}
	lY = gh
	lZ = base.I64_extend_i32_u(base.B2i32(ev != 0))
iR:
	u = lZ + lY
	goto i
cq:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ)+uint32(_consts[135]))))
	if 2 < uint32(p0) {
		R = bb
		goto v
	}
	ep = n + 2
	lT = 1
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = lT + 1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[135]))))
	if uint32(p1) < 3 {
		ep = ep + 1
		lT = B
		goto iS
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[136]))))
	if p2&70 != 0 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(p3)+uint32(_consts[137]))))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ru = int64(*(*uint8)(unsafe.Add(a, uint32(jf)+uint32(_consts[137]))))
	rv = base.I64_rem_s(rt*3^ru<<2^B, int64(127))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rv))+uint32(_consts[138]))))
	if jg != 0 {
		goto iU
	}
bb:
	u = B
	goto i
cr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ja == 0 {
		goto iV
	}
	jb = ja
	Q = 1
	am = ch
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = jb & 255
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[136]))))
	if pW&70 != 0 {
		goto iX
	}
	if base.B2i32(en != 40)|base.B2i32(am <= 0) == 0 {
		goto iY
	}
	if en != 58 {
		ck = Q
		gg = am
		goto bc
	}
	lQ = Q + 1
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(lQ)))))
	if pY != 58 {
		ck = Q
		gg = am
		goto bc
	}
	lR = lQ
	ge = am
iZ:
	gf = lR + 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gf)))))
	if jd != 0 {
		jb = jd
		Q = gf
		am = ge
		goto iW
	}
	ck = gf
	gg = ge
bc:
	if gg != 0 {
		ao = ck
		goto H
	}
	lS = ck
i0:
	cn = lS
	goto aa
cs:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	em = n + 1
	lN = ch
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = lN + 1
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if 246 <= uint32((pV-58)&255) {
		em = em + 1
		lN = lO
		goto i1
	}
	ao = lO
	goto H
i2:
	el = n + 1
	gc = 1
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if i9 == 0 {
		cn = gc
		goto aa
	}
	lM = gc + 1
	if i9 != 93 {
		el = el + 1
		gc = lM
		goto i3
	}
	gm = lM
	goto ao
ax:
	i7 = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = i7
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if i8 != 48 {
		goto ap
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pR|32 != 120 {
		goto ap
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS)+uint32(_consts[136]))))
	if pT&8 == 0 {
		goto ap
	}
	ej = n + 3
	gb = 3
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[136]))))
	if pU&8 == 0 {
		goto i5
	}
i6:
	ej = ej + 1
	gb = gb + 1
	goto i4
cM:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((pQ-58)&255) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto c
i7:
	i5 = iZ
	f9 = 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i5 == aV {
		goto i9
	}
	lL = f9
ja:
	ga = lL + 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ga)))))
	if i6 != 0 {
		i5 = i6
		f9 = ga
		goto i8
	}
	cn = ga
	goto aa
cL:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto c
cJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto c
cw:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pO != 124 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	goto r
cB:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pN != 61 {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto r
cz:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch pM - 61 {
	case 0:
		goto jd
	case 1:
		goto je
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto c
cy:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch pL - 60 {
	case 0:
		goto jf
	case 1:
		goto jg
	case 2:
		goto jh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto c
cA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pK == 61 {
		goto ji
	}
	lK = 1
jj:
	u = lK
	goto i
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto c
cC:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pI != 42 {
		goto ba
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if i2 == 0 {
		goto ba
	}
	bA = n + 3
	i3 = i2
	ci = 3
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i3 == 42 {
		goto jl
	}
jm:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if i4 == 0 {
		lJ = ci
		goto bd
	}
	bA = bA + 1
	i3 = i4
	ci = ci + 1
	goto jk
cH:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto c
cG:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto c
cF:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
cE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto c
cD:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto c
cx:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	i1 = pF - 45
	if i1 != 0 {
		goto jn
	}
	ei = n + 2
	f8 = 2
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	switch pG {
	case 0, 10:
		goto jp
	default:
	}
	ei = ei + 1
	f8 = f8 + 1
	goto jo
ct:
	eh = n + 1
	lG = ch
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = lG + 1
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	i0 = 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+uint32(_consts[136]))))
	if pE&i0 != 0 {
		eh = eh + i0
		lG = lH
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	ap = lH
	goto D
cu:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if iZ != 0 {
		goto i7
	}
	cn = 1
	goto aa
cv:
	if aV != 93 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = 1
	goto i
jr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto c
js:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if pH == 62 {
		goto jt
	}
	lI = 2
ju:
	u = lI
	goto i
jn:
	if i1 == 17 {
		goto js
	}
	goto jr
jp:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	ap = f8
	goto D
jt:
	lI = 3
	goto ju
bd:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	ap = lJ
	goto D
jv:
	lJ = ci + 1
	goto bd
jl:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if pJ == 47 {
		goto jv
	}
	goto jm
ji:
	lK = 2
	goto jj
jf:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	goto r
jh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto r
jg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	goto r
je:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	goto r
jd:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	goto r
jc:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto c
jb:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto c
jw:
	if aV == 39 {
		goto jx
	}
	gm = cj
	goto ao
i9:
	cj = f9 + 1
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(cj)))))
	if pP != aV {
		goto jw
	}
	lL = cj
	goto ja
jx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	ap = cj
	goto D
i5:
	if ek != 95 {
		a0 = ek
		S = gb
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto i6
iV:
	lS = 1
	goto i0
iX:
	lR = Q
	ge = am + 1
	goto iZ
iY:
	eo = n + base.I32_wrap_i64(Q) + 1
	gd = Q + 1
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if bB == 0 {
		goto jz
	}
	lP = gd + 1
	if bB != 41 {
		goto jA
	}
jB:
	if bB == 41 {
		ao = lP
		goto H
	}
jz:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = gd
	goto i
jA:
	jc = 1
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[136]))))
	if pX&jc == 0 {
		eo = eo + jc
		gd = lP
		goto jy
	}
	goto jB
iT:
	R = B + 1
	goto v
be:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = p9
	goto bb
iU:
	jh = jg
jC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = jh & 255
	rw = int64(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[140]))))
	if B != rw {
		goto ab
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[141]))))
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[142]))))
	if jf&223 != p4 {
		goto ab
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[143]))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p5 != p6&223 {
		goto ab
	}
	if B < 3 {
		goto be
	}
	er = n + 2
	es = eq + 44641186
	lU = B - 2
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if p7 != p8&223 {
		goto ab
	}
	ji = 1
	lV = lU - 1
	if base.B2i32(lV == 0) == 0 {
		er = er + ji
		es = es + ji
		lU = lV
		goto jD
	}
	goto be
ab:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[144]))))
	if jj != 0 {
		jh = jj
		goto jC
	}
	goto bb
iN:
	lX = 1
	if cl&lX == 0 {
		lY = cl
		lZ = lX
		goto iR
	}
	goto iO
iQ:
	eu = eu + 1
	gh = gh + 1
	goto iP
bf:
	if aZ|32 != 101 {
		a0 = aZ
		S = an
		goto P
	}
	ju = n + js
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+1))))
	if uint32((jv-58)&255) <= 245 {
		goto jE
	}
jF:
	if jt == 156 {
		goto jG
	}
jH:
	eD = base.I32_wrap_i64(an) + n + 2
	gl = an + 2
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if uint32((eE-58)&255) <= 245 {
		goto jJ
	}
jK:
	eD = eD + 1
	gl = gl + 1
	goto jI
bg:
	aY = jp
	ey = aX
	eA = 154
	gj = cm
	ex = aY
	jq = ey
	ez = eA
	gi = gj
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ex == 0 {
		goto jL
	}
	eB = base.I32_wrap_i64(gi)
	l5 = gi
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = eB + 1
	gk = l5 + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+(n+1)))))
	if 245 < uint32((eC-58)&255) {
		eB = jr
		l5 = gk
		goto jM
	}
	if eC != 95 {
		js = jr
		aZ = eC
		jt = jq
		an = gk
		goto bf
	}
	aY = 0
	eA = 183
	gj = gk
	ex = aY
	ez = eA
	gi = gj
	goto bh
jN:
	jp = 1
	goto bg
iJ:
	if aW == 95 {
		jn = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = jn
		jo = jn
		goto iK
	}
	if aW != 46 {
		js = bD
		aZ = aW
		jt = aX
		an = cm
		goto bf
	}
	if aX != 156 {
		goto jN
	}
	jp = 0
	goto bg
jL:
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	aY = 1
	ey = ez
	ex = aY
	jq = ey
	goto bh
jE:
	switch jv - 43 {
	case 0, 2:
	default:
		a0 = aZ
		S = an
		goto P
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(ju+2))))
	if uint32((qh-58)&255) < 246 {
		a0 = aZ
		S = an
		goto P
	}
	goto jF
jG:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto jH
jJ:
	if eE == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto jK
	}
	a0 = eE
	S = gl
	goto P
jO:
	bM = e8
	e9 = e7
	goto ay
s:
	v = 2
	goto j
E:
	v = at
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	at = gC
	goto E
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	at = cu
	goto E
Q:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[136]))))
	if q1&70 == 0 {
		as = V
		goto I
	}
	e6 = base.I32_wrap_i64(V) + o + 1
	mv = V
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	mw = mv + 1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+uint32(_consts[136]))))
	if q3&70 != 0 {
		e6 = e6 + 1
		mv = mw
		goto jP
	}
	as = mw
	goto I
ar:
	bJ = 0
	a2 = jF
	a3 = jE
	ct = co
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a2-58)&255) <= 245 {
		goto jR
	}
	jV = a3
jS:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+(o+1)))))
	bJ = bJ + 1
	a2 = qZ
	a3 = jV
	ct = ct + 1
	goto jQ
w:
	eX = o + base.I32_wrap_i64(U)
	ms = U - 1
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = ms + 1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[136]))))
	if qY&70 != 0 {
		eX = eX + 1
		ms = mt
		goto jT
	}
	gC = mt
	goto aq
bi:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto d
de:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	v = 0
	goto j
df:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qV != 187 {
		U = bc
		goto w
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if qW != 191 {
		U = bc
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	v = 3
	goto j
cQ:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qT != 39 {
		U = bc
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	jR = o + 1
	mo = 1
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = mo + 1
	eU = jR + 1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[136]))))
	if qU&8 != 0 {
		jR = eU
		mo = cs
		goto jU
	}
	if jS == 39 {
		goto jV
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	eV = eU
	gx = cs
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	jT = 0
	if base.B2i32(eW == jT)|base.B2i32(eW == 39) == jT {
		goto jY
	}
	mq = gx
	mr = base.I64_extend_i32_u(base.B2i32(eW != 0))
jZ:
	v = mr + mq
	goto j
cR:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[135]))))
	if 2 < uint32(qJ) {
		U = bc
		goto w
	}
	eQ = o + 2
	ml = 1
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = ml + 1
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[135]))))
	if uint32(qK) < 3 {
		eQ = eQ + 1
		ml = C
		goto j0
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[136]))))
	if qL&70 != 0 {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(C)-1))))
	rx = int64(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[137]))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ry = int64(*(*uint8)(unsafe.Add(a, uint32(jM)+uint32(_consts[137]))))
	rz = base.I64_rem_s(rx*3^ry<<2^C, int64(127))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rz))+uint32(_consts[138]))))
	if jN != 0 {
		goto j2
	}
bj:
	v = C
	goto j
cS:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jH == 0 {
		goto j3
	}
	jI = jH
	T = 1
	aq = co
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = jI & 255
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[136]))))
	if qF&70 != 0 {
		goto j5
	}
	if base.B2i32(eO != 40)|base.B2i32(aq <= 0) == 0 {
		goto j6
	}
	if eO != 58 {
		cr = T
		gw = aq
		goto bk
	}
	mi = T + 1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(mi)))))
	if qH != 58 {
		cr = T
		gw = aq
		goto bk
	}
	mj = mi
	gu = aq
j7:
	gv = mj + 1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(gv)))))
	if jK != 0 {
		jI = jK
		T = gv
		aq = gu
		goto j4
	}
	cr = gv
	gw = gu
bk:
	if gw != 0 {
		as = cr
		goto I
	}
	mk = cr
j8:
	cu = mk
	goto ac
cT:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	eN = o + 1
	mf = co
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = mf + 1
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if 246 <= uint32((qE-58)&255) {
		eN = eN + 1
		mf = mg
		goto j9
	}
	as = mg
	goto I
ka:
	eM = o + 1
	gs = 1
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if jG == 0 {
		cu = gs
		goto ac
	}
	me = gs + 1
	if jG != 93 {
		eM = eM + 1
		gs = me
		goto kb
	}
	gC = me
	goto aq
az:
	jE = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = jE
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if jF != 48 {
		goto ar
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qA|32 != 120 {
		goto ar
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(qB)+uint32(_consts[136]))))
	if qC&8 == 0 {
		goto ar
	}
	eK = o + 3
	gr = 3
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[136]))))
	if qD&8 == 0 {
		goto kd
	}
ke:
	eK = eK + 1
	gr = gr + 1
	goto kc
dd:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((qz-58)&255) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto d
kf:
	jC = jw
	gp = 1
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jC == a1 {
		goto kh
	}
	md = gp
ki:
	gq = md + 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(gq)))))
	if jD != 0 {
		jC = jD
		gp = gq
		goto kg
	}
	cu = gq
	goto ac
dc:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto d
db:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto d
da:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto d
cX:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qx != 124 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	goto s
c2:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qw != 61 {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto s
c0:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch qv - 61 {
	case 0:
		goto kl
	case 1:
		goto km
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto d
cZ:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch qu - 60 {
	case 0:
		goto kn
	case 1:
		goto ko
	case 2:
		goto kp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto d
c1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qt == 61 {
		goto kq
	}
	mc = 1
kr:
	v = mc
	goto j
c9:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto d
c3:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qr != 42 {
		goto bi
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if jz == 0 {
		goto bi
	}
	bG = o + 3
	jA = jz
	cp = 3
ks:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jA == 42 {
		goto kt
	}
ku:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if jB == 0 {
		mb = cp
		goto bl
	}
	bG = bG + 1
	jA = jB
	cp = cp + 1
	goto ks
c8:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto d
c7:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto d
c6:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto d
c4:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto d
cY:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	jy = qo - 45
	if jy != 0 {
		goto kv
	}
	eJ = o + 2
	gn = 2
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	switch qp {
	case 0, 10:
		goto kx
	default:
	}
	eJ = eJ + 1
	gn = gn + 1
	goto kw
cU:
	eI = o + 1
	l8 = co
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = l8 + 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	jx = 1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[136]))))
	if qn&jx != 0 {
		eI = eI + jx
		l8 = l9
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	at = l9
	goto E
cV:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jw != 0 {
		goto kf
	}
	cu = 1
	goto ac
cW:
	if a1 != 93 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	v = 1
	goto j
kz:
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto d
kA:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if qq == 62 {
		goto kB
	}
	ma = 2
kC:
	v = ma
	goto j
kv:
	if jy == 17 {
		goto kA
	}
	goto kz
kx:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	at = gn
	goto E
kB:
	ma = 3
	goto kC
bl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	at = mb
	goto E
kD:
	mb = cp + 1
	goto bl
kt:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if qs == 47 {
		goto kD
	}
	goto ku
kq:
	mc = 2
	goto kr
kn:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	goto s
kp:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto s
ko:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	goto s
km:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	goto s
kl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	goto s
kk:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto d
kj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto d
kE:
	if a1 == 39 {
		goto kF
	}
	gC = cq
	goto aq
kh:
	cq = gp + 1
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(cq)))))
	if qy != a1 {
		goto kE
	}
	md = cq
	goto ki
kF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	at = cq
	goto E
kd:
	if eL != 95 {
		a6 = eL
		V = gr
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto ke
j3:
	mk = 1
	goto j8
j5:
	mj = T
	gu = aq + 1
	goto j7
j6:
	eP = o + base.I32_wrap_i64(T) + 1
	gt = T + 1
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if bH == 0 {
		goto kH
	}
	mh = gt + 1
	if bH != 41 {
		goto kI
	}
kJ:
	if bH == 41 {
		as = mh
		goto I
	}
kH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	v = gt
	goto j
kI:
	jJ = 1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[136]))))
	if qG&jJ == 0 {
		eP = eP + jJ
		gt = mh
		goto kG
	}
	goto kJ
j1:
	U = C + 1
	goto w
bm:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = qS
	goto bj
j2:
	jO = jN
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = jO & 255
	rA = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[140]))))
	if C != rA {
		goto ad
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[141]))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[142]))))
	if jM&223 != qN {
		goto ad
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[143]))))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qO != qP&223 {
		goto ad
	}
	if C < 3 {
		goto bm
	}
	eS = o + 2
	eT = eR + 44641186
	mm = C - 2
kL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if qQ != qR&223 {
		goto ad
	}
	jP = 1
	mn = mm - 1
	if base.B2i32(mn == 0) == 0 {
		eS = eS + jP
		eT = eT + jP
		mm = mn
		goto kL
	}
	goto bm
ad:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[144]))))
	if jQ != 0 {
		jO = jQ
		goto kK
	}
	goto bj
jV:
	mp = 1
	if cs&mp == 0 {
		mq = cs
		mr = mp
		goto jZ
	}
	goto jW
jY:
	eV = eV + 1
	gx = gx + 1
	goto jX
bn:
	if a5|32 != 101 {
		a6 = a5
		V = ar
		goto Q
	}
	j1 = o + jZ
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(j1+1))))
	if uint32((j2-58)&255) <= 245 {
		goto kM
	}
kN:
	if j0 == 156 {
		goto kO
	}
kP:
	e4 = base.I32_wrap_i64(ar) + o + 2
	gB = ar + 2
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if uint32((e5-58)&255) <= 245 {
		goto kR
	}
kS:
	e4 = e4 + 1
	gB = gB + 1
	goto kQ
bo:
	a4 = jW
	eZ = a3
	e1 = 154
	gz = ct
	eY = a4
	jX = eZ
	e0 = e1
	gy = gz
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 0 {
		goto kT
	}
	e2 = base.I32_wrap_i64(gy)
	mu = gy
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = e2 + 1
	gA = mu + 1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+(o+1)))))
	if 245 < uint32((e3-58)&255) {
		e2 = jY
		mu = gA
		goto kU
	}
	if e3 != 95 {
		jZ = jY
		a5 = e3
		j0 = jX
		ar = gA
		goto bn
	}
	a4 = 0
	e1 = 183
	gz = gA
	eY = a4
	e0 = e1
	gy = gz
	goto bp
kV:
	jW = 1
	goto bo
jR:
	if a2 == 95 {
		jU = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = jU
		jV = jU
		goto jS
	}
	if a2 != 46 {
		jZ = bJ
		a5 = a2
		j0 = a3
		ar = ct
		goto bn
	}
	if a3 != 156 {
		goto kV
	}
	jW = 0
	goto bo
kT:
	*(*int32)(unsafe.Add(a, uint32(h))) = e0
	a4 = 1
	eZ = e0
	eY = a4
	jX = eZ
	goto bp
kM:
	switch j2 - 43 {
	case 0, 2:
	default:
		a6 = a5
		V = ar
		goto Q
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(j1+2))))
	if uint32((q0-58)&255) < 246 {
		a6 = a5
		V = ar
		goto Q
	}
	goto kN
kO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto kP
kR:
	if e5 == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto kS
	}
	a6 = e5
	V = gB
	goto Q
af:
	if 0 < bL {
		eH = e7
		bF = bL
		goto cP
	}
	goto jO
dh:
	j3 = 22
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j3
	e8 = j3
	bL = bF - 1
	goto af
dg:
	e8 = 22
	bL = bF + 1
	goto af
eQ:
	m.StepsLeft = b - 1
	Fn21417(m, bO, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto R
	}
	goto m
	goto m
}
func Fn22561(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, B, C, d, h, D, i, E, F, j, k, G, H, l int32
	var I, J, K, n, L, N, O, P, Q, e, R, S, o, T, p, U int32
	var V, W, X, Y, q, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r int32
	var s, f, aj, ak, al, am, an, ao, ap, aq, ar, as, at, t, au, u int32
	var av, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, w, aG, aH, aI int32
	var x, aJ, aK, aL, aM, y, aN, aO, aP, z, aQ, aR, aS, aT, aU int32
	_, _, _, _, _, _, _, _, _, _, _ = E, I, L, ah, an, aq, aw, aB, aL, aO, aR
	A = m.G0
	c = A - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = g - C
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto g
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+236)))
	k = j & 128
	G = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if k|base.B2i32(G != 1) == 0 {
		goto h
	}
	if k != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 132
	m.StepsLeft = b - 1
	P = Fn723(m, O, 8611913, c+112)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 136
	m.StepsLeft = b - 1
	aE = Fn728(m, aD, 8838992, c+96)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+237)))
	if aG&1 == 0 {
		y = w
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn22478(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH != -1 {
		y = x
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	aL = Fn545(m, aK, 0, 8666816, c+80)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, _consts[145]))
	i = 0
	m.StepsLeft = b - 1
	E = Fn545(m, D, i, 8459427, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, _consts[147]))
	l = 0
	m.StepsLeft = b - 1
	I = Fn545(m, H, l, 8399630, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[147]))
	if j&64 != 0 {
		goto k
	}
	n = 8660208
l:
	m.StepsLeft = b - 1
	L = Fn545(m, K, 0, n, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	n = 8659854
	goto l
j:
	m.StepsLeft = b - 1
	e = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8760573, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	q = Fn102(m, W, 8611746, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[147]))
	v = 0
	m.StepsLeft = b - 1
	aB = Fn545(m, aA, v, 8611013, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+237)))
	if ab&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn22478(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	ah = Fn545(m, ag, 0, 8666816, c+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if r <= 0 {
		goto o
	}
	s = r
p:
	m.StepsLeft = b - 1
	f = Fn3196(m, q, s)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aq = Fn22646(m, ap, f, 0, c+140)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if as&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	t = at - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if u != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	s = -1
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	an = Fn545(m, am, 0, 9006273, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	av = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	aw = Fn545(m, av, 0, 8524179, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4982(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	aO = Fn22646(m, y, aN, 0, c+140)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	aQ = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	aR = Fn545(m, aQ, 0, 8524179, c - -64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4982(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22904(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, l, B, an, C, ao, D, f, ap, E, F, G, H, aq, I, d int32
	var J, ar, as, K, at, L, g, s, h, au, N, O, t, u, P, Q int32
	var av, aw, R, n, S, o, T, U, ax, v, V, ay, W, i, az, X int32
	var Y, Z, aA, w, aa, aB, p, aC, q, aD, aE, ab, aF, ac, aG, x int32
	var j, aH, aI, aJ, aK, ad, aL, aM, aN, aO, ae, aP, aQ, aR, c, aS int32
	var af, ag, ah, aT, y, ai, aU, aV, k, aj, aW, aX, z, A, aY, ak int32
	var aZ, e, a0, a1, a2, a3, al, a4, r, a5, a6, a7, a8 int32
	var a9, ba, bb int64
	_, _, _ = aJ, aM, a7
	am = m.G0
	l = am - 16
	m.G0 = l
	B = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != B {
		goto i
	}
	f = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto j
	}
	E = 1
	F = 9
	G = f
	H = 18
k:
	m.StepsLeft = b - 1
	Fn691(m, F, E, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if d == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	s = I - 12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if g != h {
		goto m
	}
	v = L
	V = g
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V != ay {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W < 16 {
		goto d
	}
	i = W + v
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X&65280 == 0 {
		p = i
		goto f
	}
	if X&255 == 10 {
		goto o
	}
	w = i
p:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
	p = w
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a9
	goto b
i:
	C = 1
	m.StepsLeft = b - 1
	Fn690(m, C, C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		D = 0
		E = D
		F = B
		G = 0
		H = D
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if J != 0 {
		goto q
	}
r:
	K = 0
	m.StepsLeft = b - 1
	Fn4521(m, K, 8459948, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
q:
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[149]))
	if ar == as {
		goto b
	}
	goto r
s:
	a6 = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	a7 = Fn524(m, a6, 8593378, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aE == ab {
		x = q
		goto g
	}
	if q != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	ac = Fn4554(m, ab+88, aD)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = aG
g:
	j = x
w:
	if j == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&16 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ad == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != 0 {
		goto y
	}
h:
	aM = 46101812
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[31])) = aO
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	m.StepsLeft = b - 1
	c = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ae, aP, 0, d+8, l)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = aN
	if c != l {
		goto z
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 10 {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj - 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ak&65280 == 0 {
		e = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
	e = c
c:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	goto b
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if au&1 != 0 {
		goto B
	}
	R = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(n == h)
	if n == h {
		o = S
		goto e
	}
	if n != 0 {
		R = n
		goto C
	}
	o = S
e:
	T = o
D:
	if T == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+16))
	v = U
	V = ax
	goto n
B:
	N = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if N == 0 {
		goto E
	}
	O = N + 1
	t = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = O - 1
	P = 0
	Q = base.B2i32(u != P)
	if u == P {
		o = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t)))
	if aw != h {
		O = u
		t = t + 4
		goto F
	}
	o = Q
	goto e
E:
	T = 0
	goto D
o:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if aA == 0 {
		p = Z
		goto f
	}
	w = Z
	goto p
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	a2 = Fn4474(m, j, 0, a1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	r = 0
	m.StepsLeft = b - 1
	Fn3256(m, a2, al, a4, l1, r, r, r, r)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aF&4 != 0 {
		x = q
		goto g
	}
	goto u
v:
	j = 0
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	aJ = Fn524(m, aI, 8505554, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af&65280 == 0 {
		e = c
		goto c
	}
	if af&255 == 10 {
		goto G
	}
	y = c
H:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU + 1
	e = y
	goto c
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aT == 0 {
		e = ah
		goto c
	}
	y = ah
	goto H
A:
	ba = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	m.StepsLeft = b - 1
	Fn5026(m, k)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn23097(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, d, h, e, i, o, j, z, p, V, q, W, X, A, Y int32
	var B, r, C, D, k, Z, aa, ab, ac, E, ad, F, G, H, s, l int32
	var I, t, ae, u, af, ag, J, ah, K, v, L, N, n, ai, aj, ak int32
	var al, O, am, P, w, an, ao, x, ap, aq, ar, as, f, at, au, Q int32
	var av, aw, y, ax, ay, az, R, aA, g, aB, aC, S, aD, aE, aF, aG int32
	var T int64
	_, _, _, _ = W, aa, af, aj
	U = m.G0
	b = U - 96
	m.G0 = b
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	d = 0
	h = -128
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	if H == 0 {
		w = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if s == 0 {
		w = d
		goto b
	}
	m.StepsLeft = c - 1
	l = Fn23713(m, s)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto g
	}
	u = l
h:
	m.StepsLeft = c - 1
	af = Fn5063(m, b+88, u, 0)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = J
	v = u
	L = ah
i:
	if l != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = v
	n = v + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(ai) <= uint32(n) {
		goto l
	}
	O = N
m:
	am = 32
	*(*uint8)(unsafe.Add(a, uint32(O+n+15))) = uint8(am)
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	w = P
b:
	d = w
	h = h + 4
	goto e
n:
	m.StepsLeft = c - 1
	Fn1414(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8772995
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8429955
	m.StepsLeft = c - 1
	Fn1417(m, 2, b - -64)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8689288
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8482576
	m.StepsLeft = c - 1
	Fn1417(m, 2, b+32)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8689288
	*(*int32)(unsafe.Add(a, uint32(b))) = 8482545
	m.StepsLeft = c - 1
	Fn1417(m, 2, b)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
r:
	m.StepsLeft = c - 1
	Fn1416(m)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1470(m, l0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.G0 = b + 96
	m.StepsLeft = c
	return
f:
	e = 0
	i = -384
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	if o != 0 {
		goto t
	}
	G = e
u:
	e = G
	i = i + 12
	goto s
t:
	m.StepsLeft = c - 1
	j = Fn23713(m, o)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto v
	}
	q = j
w:
	m.StepsLeft = c - 1
	W = Fn5063(m, b+80, q, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	r = q
	C = Y
x:
	if j != 0 {
		goto y
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	k = r + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(Z) <= uint32(k) {
		goto A
	}
	E = D
B:
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(E+k+15))) = uint8(ad)
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	G = F
	goto u
v:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = z + j
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(p) < uint32(V) {
		B = e
		r = p
		C = z
		goto x
	}
	q = p
	goto w
a:
	m.StepsLeft = c
	return
y:
	base.MemoryCopy(m, B+C+16, o, j)
	goto z
A:
	m.StepsLeft = c - 1
	aa = Fn5063(m, b+80, k, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E = ac
	goto B
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = I + l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(t) < uint32(ae) {
		K = d
		v = t
		L = I
		goto i
	}
	u = t
	goto h
j:
	base.MemoryCopy(m, K+L+16, s, l)
	goto k
l:
	m.StepsLeft = c - 1
	aj = Fn5063(m, b+88, n, 0)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	O = al
	goto m
o:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(x+ap)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8482576
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 16
	m.StepsLeft = c - 1
	Fn1417(m, 2, b+48)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto p
C:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = au - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4982(m, f)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto D
q:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(y+ax)+16)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8482545
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + R
	m.StepsLeft = c - 1
	Fn1417(m, 2, b+R)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto r
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aB&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aC - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4982(m, g)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto F
}
func Fn23195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, a5, h, aq, v, a6, F, a7, ar, as, i, at, G, w, au, c int32
	var av, aw, H, a8, a9, n, ax, ba, bb, bc, o, j, ay, I, az, bd int32
	var J, be, bf, aA, bg, bh, aB, K, aC, aD, aE, p, L, N, aF, aG int32
	var aH, O, bi, aI, aJ, aK, aL, e, P, Q, bj, R, S, T, aM, bk int32
	var aN, q, U, bl, V, W, X, aO, bm, aP, r, Y, bn, x, aQ, bo int32
	var aR, bp, aS, bq, y, k, l, br, Z, bs, aa, ab, ac, aT, bt, aU int32
	var s, ad, bu, z, aV, bv, aW, bw, aX, bx, A, by, ae, bz, bA, bB int32
	var bC, af, B, aY, bD, f, g, ag, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var t, bM, ah, ai, aj, bN, bO, d, C, bP, ak, bQ, al, am, an, aZ int32
	var bR, a0, u, ao, bS, D, a1, bT, a2, bU, a3, bV, E, bW, bX, a4 int32
	var bY int32
	ap = 0
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aq - 4 {
	case 0, 2:
		i = l1
		at = aq
		G = l1 + 8
		w = ap
		au = ap
		goto u
	default:
	}
	m.StepsLeft = b - 1
	v = Fn4720(m, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	F = 6
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = int32(uint32(a7&64) >> (uint(F) % 32))
	if ar != 0 {
		goto v
	}
	as = 262
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	i = h
	at = F
	G = h + 8
	w = v
	au = ar
u:
	c = l0 - 72
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av != 0 {
		goto x
	}
y:
	H = 0
	m.StepsLeft = b - 1
	Fn4521(m, H, 8745873, H)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	n = H
	ax = a9
z:
	if ax&255 != 4 {
		o = l2
		j = n
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	switch ba - 2 {
	case 0:
		goto A
	case 1:
		o = l2
		j = n
		goto k
	default:
	}
	o = 0
	j = n
k:
	ay = 1
	I = l0 - 56
	az = l0 - 44
	bd = *(*int32)(unsafe.Add(a, uint32(az)))
	switch bd - 2 {
	case 0:
		aB = o
		K = j
		aC = 0
		aD = ay
		goto p
	case 1:
		goto B
	default:
	}
	m.StepsLeft = b - 1
	J = Fn23127(m, c, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)+44))
	aE = o
	p = J
	L = bf
	N = ay
C:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if aF == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aH == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if O == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aI = bi + 1
	if aI == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aI
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE == 1 {
		goto D
	}
	if aJ != 4 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	if bA == 2 {
		goto F
	}
	af = p
G:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bD != 0 {
		goto H
	}
	if B != 0 {
		ai = aY
		goto I
	}
	ah = af
q:
	ai = ah
I:
	if ai == 0 {
		goto b
	}
	aj = ai
r:
	m.StepsLeft = b - 1
	Fn23203(m, aj)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
b:
	if au|base.B2i32(i != h) != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = bX - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4982(m, w)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
v:
	as = F
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		n = aw
		ax = at
		goto z
	}
	goto y
A:
	m.StepsLeft = b - 1
	bb = Fn23127(m, c, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = 0
	j = bb
	goto k
p:
	if K == 0 {
		goto b
	}
	aE = aB
	p = K
	L = aC
	N = aD
	goto C
B:
	m.StepsLeft = b - 1
	aA = Fn23127(m, c, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = 1
	K = aA
	aC = aA
	aD = base.B2i32(bh == 0)
	goto p
E:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = bO
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bP == 3 {
		d = C
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bQ + 16
	if ak == al {
		goto J
	}
	if ak == 0 {
		goto K
	}
	if al == 0 {
		goto L
	}
	am = ak
	an = al
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aZ != bR {
		goto N
	}
	a0 = 1
	if aZ != 0 {
		am = am + a0
		an = an + a0
		goto M
	}
	u = 1
e:
	if u == 0 {
		d = C
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ao == 0 {
		goto O
	}
	if D == 0 {
		goto P
	}
Q:
	if bS != 0 {
		goto R
	}
	a2 = 8
S:
	bU = *(*int32)(unsafe.Add(a, uint32(D+a2)))
	if ao != 0 {
		goto T
	}
	a3 = 0
U:
	m.StepsLeft = b - 1
	bV = Fn5077(m, bU, a3)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		E = 1
		goto l
	}
P:
	E = 0
l:
	if E == 0 {
		d = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn23203(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = C
	goto d
D:
	aK = l0 - 48
	aL = l0 - 52
	if aJ != 4 {
		goto V
	}
	k = 0
	l = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if br < k {
		goto b
	}
	if N == 0 {
		goto X
	}
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(aL)))
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if ad == 0 {
		goto Z
	}
	if z == 0 {
		goto aa
	}
ab:
	if bu != 0 {
		goto ac
	}
	aW = 8
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(z+aW)))
	if ad != 0 {
		goto ae
	}
	aX = 0
af:
	m.StepsLeft = b - 1
	bx = Fn5077(m, bw, aX)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		A = 1
		goto m
	}
aa:
	A = 0
m:
	if A == 0 {
		ae = k
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if by == k {
		goto ag
	}
	ae = k + 1
s:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	k = ae
	l = bz
	goto W
V:
	e = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N == 0 {
		goto ah
	}
ai:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	V = bl + 16
	if U == V {
		goto aj
	}
	if U == 0 {
		goto ak
	}
	if V == 0 {
		goto al
	}
	W = U
	X = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aO != bm {
		goto an
	}
	aP = 1
	if aO != 0 {
		W = W + aP
		X = X + aP
		goto am
	}
	r = 1
f:
	if r == 0 {
		e = P
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Y == 0 {
		goto ao
	}
	if x == 0 {
		goto ap
	}
aq:
	if bn != 0 {
		goto ar
	}
	aR = 8
as:
	bp = *(*int32)(unsafe.Add(a, uint32(x+aR)))
	if Y != 0 {
		goto at
	}
	aS = 0
au:
	m.StepsLeft = b - 1
	bq = Fn5077(m, bp, aS)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		y = 1
		goto o
	}
ap:
	y = 0
o:
	if y == 0 {
		e = P
		goto n
	}
	aj = e
	goto r
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	R = bj + 16
	if Q == R {
		goto av
	}
	if Q == 0 {
		goto aw
	}
	if R == 0 {
		goto ax
	}
	S = Q
	T = R
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aM != bk {
		goto az
	}
	aN = 1
	if aM != 0 {
		S = S + aN
		T = T + aN
		goto ay
	}
	q = 1
g:
	if q == 0 {
		e = P
		goto n
	}
	goto ai
av:
	q = 1
	goto g
aw:
	q = 0
	goto g
ax:
	q = 0
	goto g
az:
	q = 0
	goto g
aj:
	r = 1
	goto f
ak:
	r = 0
	goto f
al:
	r = 0
	goto f
an:
	r = 0
	goto f
ao:
	aQ = 1
	if x == 0 {
		y = aQ
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bo != 0 {
		goto aq
	}
	y = aQ
	goto o
ar:
	aR = 12
	goto as
at:
	aS = Y + 16
	goto au
X:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = bs + 16
	if Z == aa {
		goto aA
	}
	if Z == 0 {
		goto aB
	}
	if aa == 0 {
		goto aC
	}
	ab = Z
	ac = aa
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aT != bt {
		goto aE
	}
	aU = 1
	if aT != 0 {
		ab = ab + aU
		ac = ac + aU
		goto aD
	}
	s = 1
h:
	if s == 0 {
		ae = k
		goto s
	}
	goto Y
aA:
	s = 1
	goto h
aB:
	s = 0
	goto h
aC:
	s = 0
	goto h
aE:
	s = 0
	goto h
Z:
	aV = 1
	if z == 0 {
		A = aV
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bv != 0 {
		goto ab
	}
	A = aV
	goto m
ac:
	aW = 12
	goto ad
ae:
	aX = ad + 16
	goto af
ag:
	aj = l
	goto r
F:
	m.StepsLeft = b - 1
	bB = Fn23127(m, c, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	af = bB
	goto G
H:
	f = af
	g = aY
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	if base.B2i32(f == ag)|base.B2i32(base.B2i32(B < ag)|base.B2i32(g <= B) == ag) != 0 {
		ah = f
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bE != 1 {
		t = g
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn23128(m, f, bF, bG)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		t = g
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch bI - 1 {
	case 0:
		goto aG
	case 1:
		goto t
	default:
		t = g
	}
i:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f = bM
	g = t
	goto aF
t:
	if B == g {
		goto aH
	}
	t = g + 1
	goto i
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bL = Fn5077(m, bJ, bK+16)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		t = g
		goto i
	}
	goto t
aH:
	ah = f
	goto q
J:
	u = 1
	goto e
K:
	u = 0
	goto e
L:
	u = 0
	goto e
N:
	u = 0
	goto e
O:
	a1 = 1
	if D == 0 {
		E = a1
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bT != 0 {
		goto Q
	}
	E = a1
	goto l
R:
	a2 = 12
	goto S
T:
	a3 = ao + 16
	goto U
}
func Fn23629(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, t, Q, R, S, T, U, V, W, aQ, aR, u, d, e, v, X int64
	var w, Y, x, Z, y, aa, ab, aS, aT, ac, aU, ad, z, ae, aV, i int64
	var af, ag, ah, ai, aj, j, A, B, C, ak, aW, aX, al, D, am, o int64
	var E, F, an, ao, aY, aZ, G, p, H, ap, aq, ar, I, J, K, a0 int64
	var a1, g, h int64
	var a2, b, as, at, au, av, k, aw, ax, ay, az, L, aA, aB, aC, aD int32
	var aE, N, l, aF, aG, aH, aI, aJ, O, n, aK, q, r, aL, aM, P int32
	var aN, aO, s, aP int32
	f = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	t = l4 & 9223372036854775807
	Q = 9223090561878065152
	if t == Q {
		goto i
	}
	as = base.B2i32(uint64(Q) < uint64(t))
j:
	if as != 0 {
		av = 1
		goto k
	}
	if l3|f|(t|0) == 0 {
		goto l
	}
	if 0 <= l4&f {
		goto m
	}
	if l4 == f {
		goto n
	}
	au = base.B2i32(f < l4)
o:
	if au != 0 {
		goto p
	}
	av = base.B2i32(l3^f|(l4^f) != 0)
k:
	k = av
b:
	if k == 0 {
		goto e
	}
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto q
	}
	aw = base.B2i32(uint64(S) < uint64(R))
r:
	T = l4 & 9223372036854775807
	U = 9223090561878065152
	if T == U {
		goto s
	}
	ax = base.B2i32(uint64(U) < uint64(T))
t:
	if aw|ax != 0 {
		goto e
	}
	ay = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	az = 32767
	L = ay & az
	if L != az {
		goto u
	}
e:
	m.StepsLeft = a - 1
	Fn23739(m, b+16, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	V = *(*int64)(unsafe.Add(c, uint32(b)+16))
	W = *(*int64)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn23735(m, b, V, W, V, W)
	c = m.M
	a = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(c, uint32(b)+8))
	aR = *(*int64)(unsafe.Add(c, uint32(b)))
	g = aQ
	h = aR
a:
	*(*int64)(unsafe.Add(c, uint32(l0))) = h
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = g
	m.G0 = b + 128
	m.StepsLeft = a
	return
u:
	u = 9223372036854775807
	d = l2 & u
	e = l4 & u
	aA = 1
	v = d & u
	X = 9223090561878065152
	if v == X {
		goto v
	}
	aB = base.B2i32(uint64(X) < uint64(v))
w:
	if aB != 0 {
		N = aA
		goto f
	}
	w = e & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto x
	}
	aC = base.B2i32(uint64(Y) < uint64(w))
y:
	if aC != 0 {
		N = aA
		goto f
	}
	if l1|l3|(v|w) == 0 {
		goto z
	}
	if 0 <= d&e {
		goto A
	}
	if d == e {
		goto B
	}
	aE = base.B2i32(e < d)
C:
	if aE != 0 {
		goto D
	}
	N = base.B2i32(l1^l3|(d^e) != 0)
f:
	l = N
c:
	if l <= 0 {
		goto E
	}
	aK = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if L != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn23739(m, b+96, l1, d, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ac = *(*int64)(unsafe.Add(c, uint32(b)+104))
	aU = *(*int64)(unsafe.Add(c, uint32(b)+96))
	q = base.I32_wrap_i64(int64(uint64(ac)>>48)) - 120
	ad = ac
	z = aU
G:
	if aK == 0 {
		goto H
	}
	i = l3
	r = aK
	af = e
I:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if r < q {
		goto J
	}
	o = z
	P = q
	E = aj
K:
	F = E - ai - base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(i)))
	if F < 0 {
		goto L
	}
	an = o - i
	if F|an != 0 {
		G = an
		p = F
		goto g
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn23739(m, b+48, l1, l2, ao, ao)
	c = m.M
	a = m.StepsLeft
	aY = *(*int64)(unsafe.Add(c, uint32(b)+56))
	aZ = *(*int64)(unsafe.Add(c, uint32(b)+48))
	g = aY
	h = aZ
	goto a
i:
	as = base.B2i32(l3 != f)
	goto j
l:
	k = 0
	goto b
m:
	if l4 == f {
		goto M
	}
	at = base.B2i32(l4 < f)
N:
	if at != 0 {
		goto O
	}
	k = base.B2i32(l3^f|(l4^f) != 0)
	goto b
M:
	at = base.B2i32(uint64(l3) < uint64(f))
	goto N
O:
	k = -1
	goto b
n:
	au = base.B2i32(uint64(f) < uint64(l3))
	goto o
p:
	k = -1
	goto b
q:
	aw = base.B2i32(l3 != 0)
	goto r
s:
	ax = base.B2i32(l3 != 0)
	goto t
v:
	aB = base.B2i32(l1 != 0)
	goto w
x:
	aC = base.B2i32(l3 != 0)
	goto y
z:
	l = 0
	goto c
A:
	if d == e {
		goto P
	}
	aD = base.B2i32(d < e)
Q:
	if aD != 0 {
		goto R
	}
	l = base.B2i32(l1^l3|(d^e) != 0)
	goto c
P:
	aD = base.B2i32(uint64(l1) < uint64(l3))
	goto Q
R:
	l = -1
	goto c
B:
	aE = base.B2i32(uint64(l3) < uint64(l1))
	goto C
D:
	l = -1
	goto c
E:
	aF = 1
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto S
	}
	aG = base.B2i32(uint64(Z) < uint64(x))
T:
	if aG != 0 {
		O = aF
		goto h
	}
	y = e & 9223372036854775807
	aa = 9223090561878065152
	if y == aa {
		goto U
	}
	aH = base.B2i32(uint64(aa) < uint64(y))
V:
	if aH != 0 {
		O = aF
		goto h
	}
	if l1|l3|(x|y) == 0 {
		goto W
	}
	if 0 <= d&e {
		goto X
	}
	if d == e {
		goto Y
	}
	aJ = base.B2i32(e < d)
Z:
	if aJ != 0 {
		goto aa
	}
	O = base.B2i32(l1^l3|(d^e) != 0)
h:
	n = O
d:
	if n != 0 {
		goto ab
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn23739(m, b+112, l1, l2, ab, ab)
	c = m.M
	a = m.StepsLeft
	aS = *(*int64)(unsafe.Add(c, uint32(b)+120))
	aT = *(*int64)(unsafe.Add(c, uint32(b)+112))
	g = aS
	h = aT
	goto a
S:
	aG = base.B2i32(l1 != 0)
	goto T
U:
	aH = base.B2i32(l3 != 0)
	goto V
W:
	n = 0
	goto d
X:
	if d == e {
		goto ac
	}
	aI = base.B2i32(d < e)
ad:
	if aI != 0 {
		goto ae
	}
	n = base.B2i32(l1^l3|(d^e) != 0)
	goto d
ac:
	aI = base.B2i32(uint64(l1) < uint64(l3))
	goto ad
ae:
	n = -1
	goto d
Y:
	aJ = base.B2i32(uint64(l3) < uint64(l1))
	goto Z
aa:
	n = -1
	goto d
ab:
	g = l2
	h = l1
	goto a
F:
	q = L
	ad = d
	z = l1
	goto G
H:
	m.StepsLeft = a - 1
	Fn23739(m, b+80, l3, e, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ae = *(*int64)(unsafe.Add(c, uint32(b)+88))
	aV = *(*int64)(unsafe.Add(c, uint32(b)+80))
	i = aV
	r = base.I32_wrap_i64(int64(uint64(ae)>>48)) - 120
	af = ae
	goto I
J:
	j = z
	aL = q
	A = aj
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - ai - base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i)))
	if 0 <= B {
		goto ag
	}
	al = j
	D = A<<1 | int64(uint64(j)>>63)
ah:
	am = al << 1
	aM = aL - 1
	if r < aM {
		j = am
		aL = aM
		A = D
		goto af
	}
	o = am
	P = r
	E = D
	goto K
ag:
	C = j - i
	if B|C != 0 {
		al = C
		D = B<<1 | int64(uint64(C)>>63)
		goto ah
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn23739(m, b+32, l1, l2, ak, ak)
	c = m.M
	a = m.StepsLeft
	aW = *(*int64)(unsafe.Add(c, uint32(b)+40))
	aX = *(*int64)(unsafe.Add(c, uint32(b)+32))
	g = aW
	h = aX
	goto a
g:
	if uint64(p) <= 281474976710655 {
		goto ai
	}
	J = G
	s = P
	K = p
aj:
	aP = ay & 32768
	if s <= 0 {
		goto ak
	}
	g = K&281474976710655 | base.I64_extend_i32_u(s|aP)<<48
	h = J
	goto a
L:
	G = o
	p = E
	goto g
ai:
	H = G
	aN = P
	ap = p
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = aN - 1
	aq = 1
	ar = H << (uint(aq) % 64)
	I = int64(uint64(H)>>63) | ap<<(uint(aq)%64)
	if uint64(I) < 281474976710656 {
		H = ar
		aN = aO
		ap = I
		goto al
	}
	J = ar
	s = aO
	K = I
	goto aj
ak:
	m.StepsLeft = a - 1
	Fn23739(m, b - -64, J, K&281474976710655|base.I64_extend_i32_u(s+120|aP)<<48, 0, 4577627546245398528)
	c = m.M
	a = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(c, uint32(b)+72))
	a1 = *(*int64)(unsafe.Add(c, uint32(b)+64))
	g = a0
	h = a1
	goto a
}
