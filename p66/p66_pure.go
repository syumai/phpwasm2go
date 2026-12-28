package p66

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p60"
	"unsafe"
)

func Fn395(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, aK, b, aL, r, H, aM, o, s, f, aN, I, J, K, L, aO int32
	var N, O, t, P, aP, aQ, aR, p, l, u, aS, aT, Q, q, g, v int32
	var aU, aV, R, S, w, x, d, y, n, T, e, U, aW, aX, V, W int32
	var aY, h, aZ, a0, X, Y, a1, Z, j, a2, a3, aa, ab, ac, a4, ad int32
	var ae, z, af, a5, A, ag, ah, ai, B, aj, ak, al, C, a6, am, an int32
	var a7, ao, a8, a9, ap, aq, ba, i, bb, bc, ar, as, bd, at, k, be int32
	var bf, au, av, aw, bg, ax, ay, az, bh, D, aA, aB, aC, E, aD, aE int32
	var aF, F, bi, aG, aH, aI, bj int32
	var aJ int64
	_, _ = a5, bh
	G = 0
	aK = m.G0
	b = aK - 176
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = r & 64
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = aM
	s = aL * 24
	f = G
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s != 0 {
		goto h
	}
	if H != 0 {
		d = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = aQ
	l = f
	u = aR
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u == 0 {
		d = l
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aS == 0 {
		x = l
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	if Q == 0 {
		x = l
		goto a
	}
	q = 0
	g = l
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q == 8 {
		x = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(q+Q)))
	if v == 0 {
		w = g
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aU&64 == 0 {
		w = g
		goto d
	}
	if g <= 2 {
		goto k
	}
	R = g
l:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	w = S
d:
	q = q + 4
	g = w
	goto j
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aN == 0 {
		t = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = 0
	if J&4 != 0 {
		goto m
	}
	L = H
n:
	if base.B2i32(J&64 == K)|L != 0 {
		t = f
		goto e
	}
	if f <= 2 {
		goto o
	}
	N = f
p:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	t = O
e:
	P = 24
	o = o + P
	s = s - P
	f = t
	goto g
m:
	L = K
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b+152+f<<2))) = I
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	N = aO
	goto p
c:
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r & -17
	m.G0 = b + 176
	m.StepsLeft = c
	return
a:
	p = p + (aP<<1&8 ^ 24)
	l = x
	u = u - 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b+152+g<<2))) = v
	aV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	R = aV
	goto l
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y&2 != 0 {
		goto r
	}
	if y&1 != 0 {
		goto s
	}
	if y&268435456 != 0 {
		goto t
	}
	n = 8481156
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r&268435524 == 0 {
		goto u
	}
	ao = 9076928
	if e != 0 {
		goto v
	}
	ap = ao
	aq = 57621664
w:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i != 0 {
		goto x
	}
	ar = ao
	as = 57621664
y:
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 9076928
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if k != 0 {
		goto z
	}
	au = at
	av = at
	aw = 57621664
A:
	bg = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ba
	if e != 0 {
		goto B
	}
	ax = 9076928
C:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+104))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bd
	if i != 0 {
		goto D
	}
	ay = 9076928
E:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+120))) = ar
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+132))) = av
	*(*int32)(unsafe.Add(a, uint32(b+136))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if e != 0 {
		goto F
	}
	az = 9076928
G:
	bh = base.B2i32(3 < d)
	if 3 < d {
		goto H
	}
	D = 9076928
I:
	if i != 0 {
		goto J
	}
	aA = D
K:
	if e != 0 {
		goto L
	}
	aB = D
M:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aB
	if i != 0 {
		goto N
	}
	aC = 9076928
O:
	if 3 < d {
		goto P
	}
	E = 9076928
Q:
	if k != 0 {
		goto R
	}
	aD = E
S:
	if i != 0 {
		goto T
	}
	aE = E
U:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aE
	if k != 0 {
		goto V
	}
	aF = 9076928
W:
	if 3 < d {
		goto X
	}
	F = 9076928
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bi != 0 {
		goto Z
	}
	aG = F
aa:
	if k != 0 {
		goto ab
	}
	aH = F
ac:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if 1 < d {
		goto ad
	}
	aI = 9076928
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	m.StepsLeft = c - 1
	Fn4519(m, 1, 8984811, b+80)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n = 8453291
	goto b
s:
	n = 8740647
	goto b
t:
	n = 8610617
	goto b
u:
	U = 9076928
	if e != 0 {
		goto af
	}
	V = U
	W = 57621664
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h != 0 {
		goto ah
	}
	X = U
	Y = 57621664
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 9076928
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if j != 0 {
		goto aj
	}
	aa = Z
	ab = Z
	ac = 57621664
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aY
	if e != 0 {
		goto al
	}
	ad = 9076928
am:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	*(*int32)(unsafe.Add(a, uint32(b+36))) = a1
	if h != 0 {
		goto an
	}
	ae = 9076928
ao:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+44))) = X
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if 1 < d {
		goto ap
	}
	z = 9076928
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	if e != 0 {
		goto ar
	}
	af = 9076928
as:
	a5 = base.B2i32(3 < d)
	if 3 < d {
		goto at
	}
	A = 9076928
au:
	if h != 0 {
		goto av
	}
	ag = A
aw:
	if e != 0 {
		goto ax
	}
	ah = A
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ah
	if h != 0 {
		goto az
	}
	ai = 9076928
aA:
	if 3 < d {
		goto aB
	}
	B = 9076928
aC:
	if j != 0 {
		goto aD
	}
	aj = B
aE:
	if h != 0 {
		goto aF
	}
	ak = B
aG:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	if j != 0 {
		goto aH
	}
	al = 9076928
aI:
	if 3 < d {
		goto aJ
	}
	C = 9076928
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a6 != 0 {
		goto aL
	}
	am = C
aM:
	if j != 0 {
		goto aN
	}
	an = C
aO:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	m.StepsLeft = c - 1
	Fn4519(m, 1, 8984884, b)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = aW + 16
	W = aX + 4
	goto ag
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = aZ + 16
	Y = a0 + 4
	goto ai
aj:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = a2 + 16
	ab = 8926907
	ac = a3 + 4
	goto ak
al:
	ad = 8926907
	goto am
an:
	ae = 8926907
	goto ao
ap:
	z = 8527722
	goto aq
ar:
	af = 8980583
	goto as
at:
	A = af
	goto au
av:
	ag = 9034615
	goto aw
ax:
	ah = ag
	goto ay
az:
	ai = 8980583
	goto aA
aB:
	B = ai
	goto aC
aD:
	aj = 9034615
	goto aE
aF:
	ak = aj
	goto aG
aH:
	al = 8980583
	goto aI
aJ:
	C = al
	goto aK
aL:
	am = 9034615
	goto aM
aN:
	an = am
	goto aO
f:
	m.StepsLeft = c
	return
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = a8 + 16
	aq = a9 + 4
	goto w
x:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = bb + 16
	as = bc + 4
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = be + 16
	av = 8926907
	aw = bf + 4
	goto A
B:
	ax = 8926907
	goto C
D:
	ay = 8926907
	goto E
F:
	az = 8980583
	goto G
H:
	D = az
	goto I
J:
	aA = 9034615
	goto K
L:
	aB = aA
	goto M
N:
	aC = 8980583
	goto O
P:
	E = aC
	goto Q
R:
	aD = 9034615
	goto S
T:
	aE = aD
	goto U
V:
	aF = 8980583
	goto W
X:
	F = aF
	goto Y
Z:
	aG = 9034615
	goto aa
ab:
	aH = aG
	goto ac
ad:
	aI = 8527722
	goto ae
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, f, h, Z, s, aa, ab, ac, ad, ae, af, B, ag, j, ah int32
	var ai, aj, ak, C, D, al, am, an, k, E, F, ao, G, t, ap, aq int32
	var ar, as, H, l, I, at, au, n, J, o, i, av, aw, ax, ay, az int32
	var aA, aB, aC, K, aD, u, aE, aF, aG, aH, v, aI, e, aJ, L, N int32
	var aK, w, aL, aM, aN, p, O, aO, aP, aQ, aR, aS, aT, P, aU, aV int32
	var aW, aX, aY, Q, R, aZ, a0, a1, q, S, T, a2, U, x, a3, a4 int32
	var a5, a6, V, r, a7, a8, y, a9, ba, z, g, bb, bc, bd, be, bf int32
	var bg, bh, bi, W, bj, A, bk, bl, bm, bn, bo, X, bp, bq, br, d int32
	var bs, bt, bu, bv, bw, bx, by int64
	Y = m.G0
	c = Y - 160
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1 {
	case 0, 1, 2, 3:
		goto m
	default:
		d = -2
	case 5:
		goto n
	case 9:
		goto o
	case 11:
		goto p
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 1
	y = 4
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	if l1 == y {
		goto q
	}
	if l1&-2 != 2 {
		goto r
	}
	if l3 == 0 {
		z = 1024
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = ba
f:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = z
r:
	m.StepsLeft = b - 1
	g = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+33)) = uint8(bc)
	bx = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = by
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bf = Fn3260(m, be, g, c+96, 3, c+112)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bh&64 != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	W = bi - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	A = -1
	if bf == A {
		goto s
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bo == 0 {
		d = A
		goto b
	}
	X = c + 96
	m.StepsLeft = b - 1
	bp = Fn4739(m, X)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, X)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = bp - 1
	goto b
o:
	m.StepsLeft = b - 1
	e = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(L)
	bu = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+23)) = bv
	if l2 == L {
		goto t
	}
	p = -1
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = O
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aQ = Fn3260(m, aP, e, c+112, 1, c+96)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aS&64 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	if aQ == -1 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch Q {
	case 0:
		d = p
		goto b
	default:
	case 2, 3:
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	q = c + 112
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if S == 10 {
		goto x
	}
	U = q
	x = S
y:
	switch x {
	case 0:
		V = 8620802
		goto i
	default:
	case 2:
		goto z
	case 3:
		goto A
	case 8:
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn686(m, x)
	a = m.M
	b = m.StepsLeft
	r = a6
c:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a1 + 16
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 77, 8601400, c - -64)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, q)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = p
	goto b
n:
	n = l2 & 4
	J = l2 & -5
	switch J - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	if J != 8 {
		o = n
		goto d
	}
	o = n | 3
d:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = o
	m.StepsLeft = b - 1
	i = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(aw)
	bt = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bt
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(i)+23)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	az = Fn3260(m, ay, i, c+112, 1, c+96)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	u = -1
	if az == u {
		goto E
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if v == 0 {
		d = u
		goto b
	}
	if v&254 == 2 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+112)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = -2
	goto b
p:
	m.StepsLeft = b - 1
	h = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(s)
	bs = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bs
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ac = Fn3260(m, ab, h, c+112, s, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	j = -1
	if ac == j {
		goto G
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch C {
	case 0:
		d = j
		goto b
	default:
	case 2, 3:
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	k = c + 112
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E == 10 {
		goto I
	}
	G = k
	t = E
J:
	switch t {
	case 0:
		H = 8620802
		goto l
	default:
	case 2:
		goto K
	case 3:
		goto L
	case 8:
		goto M
	}
	m.StepsLeft = b - 1
	as = Fn686(m, t)
	a = m.M
	b = m.StepsLeft
	l = as
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an + I
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 77, 8601348, c+I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, k)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 16
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 39, 8882977, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = j
	goto b
H:
	if C == 3 {
		goto N
	}
	D = 0
O:
	d = D
	goto b
N:
	D = -1
	goto O
I:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	t = ao
	goto J
l:
	l = H
	goto e
L:
	H = 8667596
	goto l
K:
	l = 8681743
	goto e
M:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto e
D:
	o = n | 2
	goto d
C:
	o = n | 1
	goto d
E:
	if l2 == 0 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 16
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 39, 9027022, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = u
	goto b
P:
	d = 0
	goto b
F:
	d = base.B2i32(v == 2)
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	N = c + 112
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = 0
	m.StepsLeft = b - 1
	aL = Fn790(m, N, aK, 2, w, w, w)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, N)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aL - 1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = p
	goto b
v:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX + 16
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 39, 9027095, c+48)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = p
	goto b
w:
	if Q != 3 {
		goto Q
	}
	R = 0
R:
	d = R
	goto b
Q:
	R = -1
	goto R
x:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	x = a2
	goto y
i:
	r = V
	goto c
A:
	V = 8667596
	goto i
z:
	r = 8681743
	goto c
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	r = a5 + 16
	goto c
q:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*uint32)(unsafe.Add(a, uint32(c)+128)) = uint32(bw)
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = a9
	goto f
s:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bm + 16
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 39, 9026913, c+80)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, ch, g, ci, cj, i, n, r, a2, G, ck, cl, W, cm, X, H int32
	var a3, a4, a5, a6, cn, Y, co, Z, cp, aa, cq, cr, cs, a7, ab, ct int32
	var cu, ac, ad, a8, ae, cv, af, cw, cx, a9, cy, ba, bb, bc, cz, ag int32
	var cA, bd, e, j, cB, cC, cD, s, cE, cF, o, cG, be, bf, bg, bh int32
	var cH, cI, t, cJ, ah, cK, c, h, d, I, cL, J, ai, K, cM, L int32
	var aj, N, cN, bi, O, ak, P, cO, bj, k, l, u, cP, Q, al, cQ int32
	var bk, bl, bm, bn, am, bo, an, p, q, R, bp, cR, bq, br, S, T int32
	var bs, cS, bt, cT, bu, f, bv, bw, bx, ao, v, ap, w, aq, by, cU int32
	var cV, ar, bz, bA, bB, as, at, cW, cX, cY, bC, bD, cZ, c0, bE, c1 int32
	var c2, c3, au, c4, c5, c6, x, av, bF, c7, c8, aw, c9, da, db, bG int32
	var ax, ay, bH, dc, dd, de, bI, bJ, az, y, aA, z, aB, bK, df, dg int32
	var aC, bL, bM, bN, aD, aE, dh, di, dj, dk, U, dl, bO, bP, aF, A int32
	var aG, B, aH, bQ, dm, dn, aI, bR, bS, bT, aJ, aK, do, dp, dq, dr int32
	var bU, ds, bV, dt, bW, aL, du, aM, dv, bX, bY, aN, C, aO, D, aP int32
	var bZ, dw, dx, aQ, b0, b1, b2, aR, aS, dy, dz, dA, b3, b4, aT, E int32
	var aU, F, aV, b5, dB, dC, aW, b6, b7, b8, aX, aY, dD, dE, dF, b9 int32
	var ca, dG, dH, cb, dI, dJ, dK, aZ, dL, dM, cc, dN, cd, dO, ce, dP int32
	var dQ, dR, dS, dT, cf, dU, a0, dV, V, cg int32
	_, _, _ = cq, cw, dR
	a1 = 0
	ch = m.G0
	g = ch - 32
	m.G0 = g
	if l5 == a1 {
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	switch ci - 10 {
	case 0, 3:
		goto e
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l6)))
	i = cj + l5 - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(i) < uint32(l5) {
		goto z
	}
	switch n - 9 {
	case 0:
		goto f
	case 1, 4:
		goto A
	case 2, 3:
		goto B
	default:
	}
	if n == 32 {
		goto f
	}
B:
	G = i + 1
h:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(l6))) = G - l5
	if base.B2i32(n == 32)|base.B2i32(n == 9) != 0 {
		goto C
	}
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(W != 32)&base.B2i32(W != 9) != 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	X = l5
	H = 0 - cm
	a3 = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 & 255
	if base.B2i32(a4 != 32)&base.B2i32(a4 != 9) == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = co + 1
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(Z) < uint32(cp) {
		a7 = Y
		ab = Z
		goto H
	}
	aa = Z
I:
	m.StepsLeft = b - 1
	cq = Fn5065(m, l4, aa, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	a7 = cs
	ab = aa
H:
	ct = 32
	*(*uint8)(unsafe.Add(a, uint32(a7+ab+15))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ab
	ac = 0 - H
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto J
	}
	af = ac
K:
	m.StepsLeft = b - 1
	cw = Fn5065(m, l4, af, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = cy
	bb = a9
	bc = af
L:
	if ac != 0 {
		goto M
	}
N:
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = bc
O:
	V = 1
g:
	m.G0 = g + 32
	m.StepsLeft = b
	return V
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag != 0 {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	c = cK
Q:
	h = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	if base.B2i32(h&3 == I)|base.B2i32(d == I) == I {
		goto R
	}
	k = h
	l = d
	u = base.B2i32(d != I)
d:
	if u == 0 {
		goto i
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(58 == cP)|base.B2i32(uint32(l) < 4) == 0 {
		goto S
	}
	bo = k
	an = l
T:
	if an == 0 {
		goto i
	}
	p = bo
	q = an
c:
	R = p
	bp = q
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 58 == cR {
		goto V
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		R = R + bq
		bp = br
		goto U
	}
i:
	S = 0
W:
	if S != 0 {
		goto X
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dT)
	cf = 0
	m.StepsLeft = b - 1
	Fn3111(m, l0, l2, l3, 62, 9027616, cf)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a0 = cf
j:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	V = a0
	goto g
f:
	r = i - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(l5) {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(a2 != 32)&base.B2i32(a2 != 9) != 0 {
		goto k
	}
	r = r - 1
	goto Y
z:
	if base.B2i32(n == 9)|base.B2i32(n == 32) != 0 {
		goto f
	}
	G = i + 1
	goto h
A:
	i = i - 1
	goto y
Z:
	G = r + 1
	goto h
k:
	goto Z
C:
	cl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cl == 0 {
		goto O
	}
	goto D
F:
	a5 = 1
	a6 = X + a5
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	X = a6
	H = H + a5
	a3 = cn
	goto E
G:
	aa = 1
	goto I
a:
	m.StepsLeft = b
	return 0
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = a8 - H
	cv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ae) < uint32(cv) {
		ba = a8
		bb = ad
		bc = ae
		goto L
	}
	af = ae
	goto K
M:
	base.MemoryCopy(m, ba+bb+16, X, ac)
	goto N
P:
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+cA)+16)) = uint8(bd)
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e == bd {
		ah = a1
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(cB) <= uint32(j) {
		goto aa
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cC&64 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	s = Fn5037(m, e, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cF & -513
	t = s
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cJ
	ah = t
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = ah
	goto Q
aa:
	ah = e
	goto l
m:
	m.StepsLeft = b - 1
	o = Fn5032(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(j) < uint32(be) {
		goto ab
	}
	bf = be
ac:
	bg = bf + 1
	if bg != 0 {
		goto ad
	}
ae:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cH&64 != 0 {
		t = o
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cI - 1
	t = o
	goto n
ab:
	bf = j
	goto ac
ad:
	bh = 16
	base.MemoryCopy(m, o+bh, e+bh, bg)
	goto ae
R:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cL == 58 {
		goto af
	}
	J = d - 1
	ai = 0
	K = c + 17
	if base.B2i32(K&3 == ai)|base.B2i32(J == ai) != 0 {
		k = K
		l = J
		u = base.B2i32(J != ai)
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cM == 58 {
		p = K
		q = J
		goto c
	}
	L = d - 2
	aj = 0
	N = c + 18
	if base.B2i32(N&3 == aj)|base.B2i32(L == aj) != 0 {
		k = N
		l = L
		u = base.B2i32(L != aj)
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cN == 58 {
		p = N
		q = L
		goto c
	}
	bi = 3
	O = d - bi
	ak = 0
	P = c + 19
	if base.B2i32(P&bi == ak)|base.B2i32(O == ak) != 0 {
		k = P
		l = O
		u = base.B2i32(O != ak)
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cO == 58 {
		p = P
		q = O
		goto c
	}
	bj = d - 4
	k = c + 20
	l = bj
	u = base.B2i32(bj != 0)
	goto d
af:
	p = h
	q = d
	goto c
S:
	Q = k
	al = l
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = cQ ^ 976894522
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		p = Q
		q = al
		goto c
	}
	bm = 4
	bn = Q + bm
	am = al - bm
	if 3 < uint32(am) {
		Q = bn
		al = am
		goto ag
	}
	bo = bn
	an = am
	goto T
V:
	S = R
	goto W
X:
	T = c + 17
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) < uint32(S) {
		goto ai
	}
	bu = 1
	f = S + bu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h+d-bu) <= uint32(f) {
		goto o
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bv != 32)&base.B2i32(bv != 9) != 0 {
		goto o
	}
	f = f + 1
	goto aj
ai:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(bs != 32)&base.B2i32(bs != 9) != 0 {
		goto ak
	}
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cS)
	bt = 0
	m.StepsLeft = b - 1
	Fn3111(m, l0, l2, l3, 62, 9027672, bt)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a0 = bt
	goto j
ak:
	T = T + 1
	goto ah
al:
	if uint32(d) < 9 {
		goto b
	}
	bw = 8926386
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bx != 0 {
		goto am
	}
	bB = bw
an:
	as = bB
	at = 0
p:
	m.StepsLeft = b - 1
	cW = Fn24439(m, at)
	a = m.M
	b = m.StepsLeft
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	cY = Fn24439(m, cX)
	a = m.M
	b = m.StepsLeft
	if cW-cY == 0 {
		goto ao
	}
	if uint32(d) < 13 {
		goto b
	}
	bI = 8926585
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bJ != 0 {
		goto ap
	}
	bN = bI
aq:
	aD = bN
	aE = 0
q:
	m.StepsLeft = b - 1
	dh = Fn24439(m, aE)
	a = m.M
	b = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	m.StepsLeft = b - 1
	dj = Fn24439(m, di)
	a = m.M
	b = m.StepsLeft
	if dh-dj == 0 {
		goto ar
	}
	if uint32(d) < 15 {
		goto b
	}
	bO = 8926484
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bP != 0 {
		goto as
	}
	bT = bO
at:
	aJ = bT
	aK = 0
r:
	m.StepsLeft = b - 1
	do = Fn24439(m, aK)
	a = m.M
	b = m.StepsLeft
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	m.StepsLeft = b - 1
	dq = Fn24439(m, dp)
	a = m.M
	b = m.StepsLeft
	if do-dq == 0 {
		goto au
	}
	if uint32(d) < 18 {
		goto b
	}
	bX = 8926500
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bY != 0 {
		goto av
	}
	b2 = bX
aw:
	aR = b2
	aS = 0
s:
	m.StepsLeft = b - 1
	dy = Fn24439(m, aS)
	a = m.M
	b = m.StepsLeft
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	dA = Fn24439(m, dz)
	a = m.M
	b = m.StepsLeft
	if dy-dA != 0 {
		goto b
	}
	b3 = 8782953
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b4 != 0 {
		goto ax
	}
	b8 = b3
ay:
	aX = b8
	aY = 0
t:
	m.StepsLeft = b - 1
	dD = Fn24439(m, aY)
	a = m.M
	b = m.StepsLeft
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	m.StepsLeft = b - 1
	dF = Fn24439(m, dE)
	a = m.M
	b = m.StepsLeft
	if dD-dF|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto u
	}
	b9 = 8560564
	ca = 8732216
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	dH = Fn24553(m, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cb = Fn4554(m, dG, b9, dH)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto az
	}
	dI = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.StepsLeft = b - 1
	dJ = Fn24553(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn4554(m, dI, ca, dJ)
	a = m.M
	b = m.StepsLeft
	aZ = dK
aA:
	if aZ == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	dL = Fn4739(m, aZ)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto b
	}
u:
	cc = *(*int32)(unsafe.Add(a, uint32(l9)))
	if cc != 0 {
		goto aB
	}
v:
	cd = 0
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	m.StepsLeft = b - 1
	ce = Fn1403(m, 8628481, cd, dO&1)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = ce
	if ce != 0 {
		a0 = cd
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	dQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.StepsLeft = b - 1
	dR = Fn4604(m, dQ, g+16)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	V = 0
	goto g
o:
	goto al
am:
	ao = c + 17
	v = bw
	ap = 8
	w = bx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	by = 0
	if base.B2i32(aq == by)|base.B2i32(ap == by) != 0 {
		as = v
		at = w
		goto p
	}
	if w != aq {
		goto aD
	}
aE:
	ar = 1
	bz = v + ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bA != 0 {
		ao = ao + ar
		v = bz
		ap = ap - ar
		w = bA
		goto aC
	}
	bB = bz
	goto an
aD:
	m.StepsLeft = b - 1
	cU = Fn24439(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn24439(m, aq)
	a = m.M
	b = m.StepsLeft
	if cU != cV {
		as = v
		at = w
		goto p
	}
	goto aE
ao:
	if l2 == 0 {
		goto w
	}
	bC = 8560564
	bD = 8589301
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	c0 = Fn24553(m, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bE = Fn4554(m, cZ, bC, c0)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aF
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	c2 = Fn24553(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn4554(m, c1, bD, c2)
	a = m.M
	b = m.StepsLeft
	au = c3
aG:
	if au == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	c4 = Fn4739(m, au)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(c4)
x:
	m.StepsLeft = b - 1
	x = Fn24553(m, f)
	a = m.M
	b = m.StepsLeft
	if uint32(x) <= 8182 {
		goto aH
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(g))) = 8182
	m.StepsLeft = b - 1
	Fn3111(m, l0, l2, l3, 62, 8501664, g)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	V = 0
	goto g
w:
	if base.B2i32(l7&-4 == 300)|base.B2i32(uint32(l7-307) < 2) != 0 {
		goto x
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(c6)
	goto x
aF:
	au = 0
	goto aG
aH:
	av = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if av == 0 {
		goto aI
	}
	aw = x + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	if uint32(x) < uint32(c9) {
		ay = aw
		bH = av
		goto aJ
	}
	m.StepsLeft = b - 1
	da = Fn5033(m, av, aw)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bG = aw
	ax = da
aK:
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = ax
	ay = bG
	bH = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = x
	if ay == 0 {
		goto b
	}
	base.MemoryCopy(m, bH, f, ay)
	goto b
aI:
	bF = x + 1
	m.StepsLeft = b - 1
	c7 = Fn5032(m, bF)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bG = bF
	ax = c7
	goto aK
ap:
	az = c + 17
	y = bI
	aA = 12
	z = bJ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bK = 0
	if base.B2i32(aB == bK)|base.B2i32(aA == bK) != 0 {
		aD = y
		aE = z
		goto q
	}
	if z != aB {
		goto aM
	}
aN:
	aC = 1
	bL = y + aC
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bM != 0 {
		az = az + aC
		y = bL
		aA = aA - aC
		z = bM
		goto aL
	}
	bN = bL
	goto aq
aM:
	m.StepsLeft = b - 1
	df = Fn24439(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn24439(m, aB)
	a = m.M
	b = m.StepsLeft
	if df != dg {
		aD = y
		aE = z
		goto q
	}
	goto aN
ar:
	if l2 == 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dk == 0 {
		goto b
	}
	U = 0
	m.StepsLeft = b - 1
	Fn3177(m, l2, 4, U, f, U, U, U)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
as:
	aF = c + 17
	A = bO
	aG = 14
	B = bP
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bQ = 0
	if base.B2i32(aH == bQ)|base.B2i32(aG == bQ) != 0 {
		aJ = A
		aK = B
		goto r
	}
	if B != aH {
		goto aP
	}
aQ:
	aI = 1
	bR = A + aI
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bS != 0 {
		aF = aF + aI
		A = bR
		aG = aG - aI
		B = bS
		goto aO
	}
	bT = bR
	goto at
aP:
	m.StepsLeft = b - 1
	dm = Fn24439(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dn = Fn24439(m, aH)
	a = m.M
	b = m.StepsLeft
	if dm != dn {
		aJ = A
		aK = B
		goto r
	}
	goto aQ
au:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((dr-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	bU = Fn24536(m, f, g+16, 10)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bV == 0 {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if dt != 0 {
		goto b
	}
	bW = 2147483647
	if uint32(bW) <= uint32(bU) {
		goto aR
	}
	aL = bU
aS:
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = aL
	if l2 == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	if du == 0 {
		goto b
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn3177(m, l2, 5, aM, h, aM, aM, aL)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
aR:
	aL = bW
	goto aS
av:
	cg = 17
	aN = c + cg
	C = bX
	aO = cg
	D = bY
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bZ = 0
	if base.B2i32(aP == bZ)|base.B2i32(aO == bZ) != 0 {
		aR = C
		aS = D
		goto s
	}
	if D != aP {
		goto aU
	}
aV:
	aQ = 1
	b0 = C + aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b1 != 0 {
		aN = aN + aQ
		C = b0
		aO = aO - aQ
		D = b1
		goto aT
	}
	b2 = b0
	goto aw
aU:
	m.StepsLeft = b - 1
	dw = Fn24439(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn24439(m, aP)
	a = m.M
	b = m.StepsLeft
	if dw != dx {
		aR = C
		aS = D
		goto s
	}
	goto aV
ax:
	aT = f + 1
	E = b3
	aU = 6
	F = b4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	b5 = 0
	if base.B2i32(aV == b5)|base.B2i32(aU == b5) != 0 {
		aX = E
		aY = F
		goto t
	}
	if F != aV {
		goto aX
	}
aY:
	aW = 1
	b6 = E + aW
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b7 != 0 {
		aT = aT + aW
		E = b6
		aU = aU - aW
		F = b7
		goto aW
	}
	b8 = b6
	goto ay
aX:
	m.StepsLeft = b - 1
	dB = Fn24439(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dC = Fn24439(m, aV)
	a = m.M
	b = m.StepsLeft
	if dB != dC {
		aX = E
		aY = F
		goto t
	}
	goto aY
az:
	aZ = 0
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1406(m, cc)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ai, c, k, L, aj, E, ak, al, N, O, am, F, e, G, an int32
	var ao, P, ap, aq, l, w, H, ar, Q, as, x, y, z, A, at, n int32
	var o, au, g, h, I, B, p, av, aw, ax, ay, az, aA, R, aB, S int32
	var i, aC, C, aD, aE, D, T, aF, aG, U, aH, aI, aJ, q, aK, aL int32
	var aM, aN, V, W, aO, X, aP, r, aQ, aR, aS, aT, aU, f, s, aV int32
	var aW, aX, Y, aY, Z, aa, aZ, ab, a0, t, a1, a2, a3, u, a4, a5 int32
	var a6, a7, v, a8, a9, ac, ba, bb, bc, bd, ad, be, ae, bf int32
	var bg, J, j float64
	var K, af, ag, ah int64
	_ = ax
	d = 0
	ai = m.G0
	c = ai - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-6) <= 4294967290 {
		goto n
	}
	E = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto o
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn708(m, E, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if O != 0 {
		F = O
		goto j
	}
	x = 9
	y = E
	z = N
	A = 4
d:
	m.StepsLeft = b - 1
	Fn691(m, x, z, 0, A, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return
p:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967295
	m.StepsLeft = b - 1
	Fn4519(m, ae, 8982894, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4519(m, ad, 8982894, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = F + 16
	if l2 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn3169(m, B, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aw
	m.StepsLeft = b - 1
	ax = Fn4498(m, c+104, 0, 8797513, c+80)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	R = aA - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4984(m, p)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if S <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S
	m.StepsLeft = b - 1
	i = Fn903(m, c+112, 32, 8797553, c - -64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = base.I64_extend_i32_u(i) + base.I64_extend_i32_u(e)
	if 4294967296 <= uint64(K) {
		goto q
	}
	if K == 4294967295 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn5032(m, base.I32_wrap_i64(K)+1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
t:
	if i != 0 {
		goto u
	}
v:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e+i))) = uint8(aE)
	D = C
	T = i + e
w:
	if base.F64_le(j, float64(1.844674407370955e+13))&base.F64_ge(j, float64(0))|base.F64_eq(j, float64(-1)) == 0 {
		goto x
	}
	af = base.I64_trunc_sat_f64_s(base.F64_mul(j, float64(1e+06)))
	ag = 1000000
	ah = base.I64_div_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = af - ah*ag
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	q = Fn837(m, D, T, 8, 2, aJ, c+112, 0, c+96, c+100)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < aL {
		goto y
	}
z:
	if q == 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if X != 0 {
		goto C
	}
D:
	if q == 0 {
		goto E
	}
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4701(m, t+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
k:
	if h == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if a4 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4701(m, u+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 6
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a7
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if v == 0 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a8&64 != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4984(m, v)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(q)+64)))
	bd = bc | 16
	*(*uint16)(unsafe.Add(a, uint32(q)+64)) = uint16(bd)
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	g = n
	h = o
	j = base.F64_convert_i32_s(au)
	I = l1 + 8
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = l
	h = w
	j = J
	I = l1 + 8
	goto f
n:
	L = 1
	m.StepsLeft = b - 1
	Fn690(m, L, 5)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		x = L
		y = d
		z = d
		A = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if k == 1 {
		n = d
		o = d
		goto c
	}
	G = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 4 {
		goto I
	}
	P = 2
	m.StepsLeft = b - 1
	ap = Fn715(m, G, c+108, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto l
	}
	x = 9
	y = G
	z = P
	A = 0
	goto d
o:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	F = al
	goto j
l:
	if uint32(k) < 3 {
		n = d
		o = d
		goto c
	}
	l = l0 + 80
	if k == 3 {
		n = l
		o = d
		goto c
	}
	w = l0 + 96
	if k != 5 {
		n = l
		o = w
		goto c
	}
	H = l0 + 112
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch ar - 1 {
	case 0:
		n = l
		o = w
		goto c
	default:
	case 4:
		goto J
	}
	Q = 5
	m.StepsLeft = b - 1
	J = Fn718(m, H, Q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		goto H
	}
	x = 9
	y = H
	z = Q
	A = 21
	goto d
I:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ao
	goto l
J:
	bg = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = l
	h = w
	j = bg
	I = l1 + 8
	goto f
r:
	D = B
	T = e
	goto w
s:
	base.MemoryCopy(m, C, B, e)
	goto t
u:
	base.MemoryCopy(m, C+e, c+112, i)
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < aF {
		goto K
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if U != 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 18446744073709
	m.StepsLeft = b - 1
	Fn698(m, 5, 8418774, c+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
K:
	m.StepsLeft = b - 1
	Fn4984(m, D)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4984(m, U)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto N
y:
	m.StepsLeft = b - 1
	Fn4984(m, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	aN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aN
	V = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if V != 0 {
		goto O
	}
	W = 8536127
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8985644, c+32)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto B
O:
	W = V + 16
	goto P
C:
	m.StepsLeft = b - 1
	Fn4984(m, X)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto D
E:
	if g == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aQ != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4701(m, r+8)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f == 0 {
		goto b
	}
	if h != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	goto e
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	Fn797(m, r, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto m
R:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aV != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4701(m, s+8)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aY&64 != 0 {
		goto U
	}
	Z = 262
V:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Z
	goto b
T:
	m.StepsLeft = b - 1
	Fn800(m, s, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
U:
	Z = 6
	goto V
S:
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn797(m, t, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
G:
	m.StepsLeft = b - 1
	Fn799(m, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, T, y, U, V, o, W, X, Y, Z, z, A, B, C, D int32
	var i, aa, E, F, p, ab, ac, G, H, ad, n, I, q, ae, af, J int32
	var K, ag, ah, r, ai, s, aj, ak, L, N, al, j, t, O, P, Q int32
	var am, d, e, f, g, an, ao, k, l, ap, aq, ar, as, u, v, w int32
	var x, R, at, au, S, av, aw int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-7) <= 4294967290 {
		goto j
	}
	y = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 9 {
		goto k
	}
l:
	z = 1
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	if A != 0 {
		goto m
	}
	B = 9
n:
	if A != 0 {
		goto o
	}
	C = 14
p:
	d = y
	e = z
	f = B
	g = C
b:
	m.StepsLeft = b - 1
	Fn691(m, f, e, 0, g, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	R = Fn3154(m, v, 5)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if R != -500 {
		goto q
	}
r:
	m.StepsLeft = b
	return
s:
	if ai != 1 {
		goto t
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	u = ar
	v = k
	w = l
	x = as
	goto d
e:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8545473, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	if I == 1 {
		goto s
	}
	goto e
u:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	k = j
	l = ao
	goto c
j:
	m.StepsLeft = b - 1
	Fn690(m, 2, 6)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = c
		e = c
		f = 1
		g = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	D = l0 - -64
	i = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 7 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = 34
	if h == 2 {
		u = F
		v = c
		w = c
		x = 44
		goto d
	}
	p = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 6 {
		goto w
	}
	G = 3
	m.StepsLeft = b - 1
	H = Fn708(m, p, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if H != 0 {
		n = H
		goto g
	}
	d = p
	e = G
	f = i
	g = 4
	goto b
k:
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if X == Y {
		goto f
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8734676, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	B = z
	goto n
o:
	C = 0
	goto p
v:
	d = D
	e = 2
	f = i
	g = 6
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 4 <= uint32(h) {
		goto x
	}
	if I != 1 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	u = F
	v = c
	w = c
	x = ah
	goto d
w:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	n = ac
	goto g
h:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h == 4 {
		k = c
		l = c
		goto c
	}
	s = l0 + 112
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aj == 6 {
		goto y
	}
	L = 5
	m.StepsLeft = b - 1
	N = Fn708(m, s, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if N != 0 {
		j = N
		goto i
	}
	d = s
	e = L
	f = i
	g = 4
	goto b
x:
	q = l0 + 96
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ae == 6 {
		goto z
	}
	J = 4
	m.StepsLeft = b - 1
	K = Fn708(m, q, J)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if K != 0 {
		r = K
		goto h
	}
	d = q
	e = J
	f = i
	g = 4
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	r = af
	goto h
i:
	if h != 6 {
		k = j
		l = c
		goto c
	}
	t = l0 + 128
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if O == 6 {
		goto u
	}
	if O == 1 {
		k = j
		l = c
		goto c
	}
	P = 6
	m.StepsLeft = b - 1
	Q = Fn708(m, t, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if Q != 0 {
		k = j
		l = Q
		goto c
	}
	d = t
	e = P
	f = i
	g = 5
	goto b
y:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	j = ak
	goto i
t:
	m.StepsLeft = b - 1
	Fn698(m, 4, 8545473, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn3102(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn3156(m, E, D, base.I32_extend8_s(x), base.I32_extend8_s(u), R, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3105(m, E)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if !(S < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cB, s, a8, t, ad, Q, aq, a9, cC, ba, cD, bb, cE, ar, ae, as int32
	var bc, at, bd, cF, cG, af, cH, ag, au, g, av, n, u, aw, R, cI int32
	var cJ, ax, be, bf, bg, bh, bi, bj, cK, bk, ay, bl, bm, bn, bo, cL int32
	var cM, S, ah, T, az, bp, bq, br, bs, bt, J, ai, cN, aA, cO, bu int32
	var o, c, d, F, e, r, h, j, i, p, aB, aC, U, aj, aD, aE int32
	var K, ak, bv, L, cP, cQ, bw, bx, cR, cS, by, bz, v, al, V, aF int32
	var bA, cT, bB, cU, bC, cV, aG, am, aH, bD, aI, cW, aJ, aK, bE, bF int32
	var bG, bH, bI, aL, aM, aN, w, f, x, y, z, q, A, B, C, cX int32
	var aO, bJ, bK, bL, bM, bN, bO, cY, bP, aP, bQ, bR, bS, bT, cZ, c0 int32
	var W, aQ, bU, G, N, H, I, O, bV, c1, bW, k, c2, aR, bX, bY int32
	var bZ, b0, b1, b2, c3, b3, aS, b4, b5, b6, b7, c4, c5, X, aT, aU int32
	var aV, b8, an, b9, D, P, ca, c6, cb, l, c7, aW, cc, cd, ce, cf int32
	var cg, ch, c8, ci, aX, cj, ck, cl, cm, c9, da, Y, aY, cn, aZ, co int32
	var E, ao, Z, a0, cp, db, cq, dc, cr, dd, a1, ap, a2, cs, ct, de int32
	var cu, a3, cv, cw, aa, cx, a4, cy, cz, ab, ac, df, cA, dg, dh, di int32
	var a5, a6, a7, dj, dk int32
	_, _, _, _ = cE, cV, dd, dh
	cB = m.G0
	s = cB - 32
	m.G0 = s
	a8 = 0
	t = l5
	ad = l4
	Q = a8
	aq = a8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto p
	}
	a9 = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cC == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn24482(m, t, ad)
	a = m.M
	b = m.StepsLeft
	switch ba + 2 {
	case 0, 1:
		goto R
	case 2:
		goto p
	default:
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ar = cD
	ae = ba
	as = Q
q:
	t = t + ae
	ad = ad - ae
	Q = ar
	aq = as
	goto P
r:
	bd = l5 - at + l4
	m.StepsLeft = b - 1
	cF = Fn5032(m, l4+bd+1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ag = l1 & 255
	au = l4
	g = l5
	av = 1
	n = at
	u = cF
	aw = bd
	R = l5
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	if cI != 0 {
		a5 = u
		a6 = af
		a7 = R
		goto l
	}
	if uint32(g) < uint32(n) {
		goto T
	}
	if base.B2i32(g == n)&av != 0 {
		goto s
	}
	b8 = g
U:
	an = b8
	b9 = 0
V:
	D = an
	P = b9
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch P + 2 {
	case 0, 1:
		goto t
	case 2:
		cn = P
		goto u
	case 3:
		goto t
	default:
		cb = P
	}
W:
	l = D + cb
	if uint32(n) <= uint32(l) {
		D = l
		P = 0
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c7 == 0 {
		D = l
		P = 1
		goto m
	}
	aW = n - l
	cc = 0
	if l == cc {
		aY = cc
		goto v
	}
	if aW == 0 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ce = base.I32_extend8_s(cd)
	if 0 <= ce {
		goto X
	}
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	if cf != 0 {
		goto Y
	}
	cg = 74433188
	*(*int32)(unsafe.Add(a, _consts[15])) = cg
	ch = cg
Z:
	c8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if c8 == 0 {
		Y = 1
		goto h
	}
	ci = cd - 194
	if 50 < uint32(ci) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ci<<2)+uint32(_consts[16])))
	cj = 6
	if base.B2i32(aX<<(uint(aW*cj-cj)%32) < 0)&base.B2i32(uint32(aW) <= 3) != 0 {
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cl = int32(uint32(ck) >> 3)
	if 7 < uint32(cl-16|(cl+aX>>26)) {
		goto b
	}
	cm = ck - 128 | aX<<6
	if 0 <= cm {
		Y = 2
		goto h
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if 63 < uint32(c9-128) {
		goto b
	}
	if 0 <= cm<<6 {
		Y = 3
		goto h
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if 63 < uint32(da-128) {
		goto b
	}
	Y = 4
h:
	aY = Y
v:
	D = l
	P = aY
	goto m
aa:
	switch Q - 10 {
	case 0:
		goto ab
	default:
		bc = t
	case 3:
		goto w
	}
ac:
	at = bc
	goto r
p:
	goto aa
Q:
	ar = 0
	ae = a9
	as = Q
	goto q
R:
	bb = 0
	m.StepsLeft = b - 1
	cE = Fn24482(m, bb, bb)
	a = m.M
	b = m.StepsLeft
	ar = Q
	ae = a9
	as = aq
	goto q
w:
	bc = t - 1
	goto ac
ab:
	if aq&255 != 13 {
		goto w
	}
	at = t - 2
	goto r
a:
	m.StepsLeft = b
	return 0
ad:
	m.StepsLeft = b - 1
	Fn4984(m, a5)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if l0 != 0 {
		goto ae
	}
x:
	m.G0 = s + 32
	m.StepsLeft = b
	return a6
l:
	goto ad
y:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cz)
	ab = a3 - aa
	m.StepsLeft = b - 1
	ac = Fn5032(m, ab&-8+24)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	cA = ac + 16
	if ab != 0 {
		goto af
	}
ag:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+cA))) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ac
	m.StepsLeft = b - 1
	dh = Fn4605(m, af, s+8)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if cv != 0 {
		au = cu
		g = cy
		av = cz
		n = cw
		u = aa
		aw = cx
		R = a4
		goto S
	}
	a5 = aa
	a6 = af
	a7 = a4
	goto l
ah:
	if ai == 0 {
		b8 = J
		goto U
	}
	aA = l2 & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aA != cO {
		an = J
		b9 = ai
		goto V
	}
	bu = J + 1
	o = au
	c = bu
	d = bu
	F = ai
	e = u
	r = 0
	h = n
	j = u
	i = aw
	p = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch F + 2 {
	case 0, 1:
		goto z
	case 2:
		goto ai
	case 3:
		goto z
	default:
	}
	switch r - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	w = o
	f = c + F
	x = d
	y = e
	z = r
	q = h
	A = j
	B = i
	C = p
g:
	if uint32(q) <= uint32(f) {
		o = w
		c = f
		d = x
		F = 0
		e = y
		r = z
		h = q
		j = A
		i = B
		p = C
		goto n
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cX == 0 {
		o = w
		c = f
		d = x
		F = 1
		e = y
		r = z
		h = q
		j = A
		i = B
		p = C
		goto n
	}
	aO = q - f
	bJ = 0
	if f == bJ {
		aQ = bJ
		goto A
	}
	if aO == 0 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bL = base.I32_extend8_s(bK)
	if 0 <= bL {
		goto al
	}
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	if bM != 0 {
		goto am
	}
	bN = 74433188
	*(*int32)(unsafe.Add(a, _consts[15])) = bN
	bO = bN
an:
	cY = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cY == 0 {
		W = 1
		goto i
	}
	bP = bK - 194
	if 50 < uint32(bP) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[16])))
	bQ = 6
	if base.B2i32(aP<<(uint(aO*bQ-bQ)%32) < 0)&base.B2i32(uint32(aO) <= 3) != 0 {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bS = int32(uint32(bR) >> 3)
	if 7 < uint32(bS-16|(bS+aP>>26)) {
		goto c
	}
	bT = bR - 128 | aP<<6
	if 0 <= bT {
		W = 2
		goto i
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 63 < uint32(cZ-128) {
		goto c
	}
	if 0 <= bT<<6 {
		W = 3
		goto i
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 63 < uint32(c0-128) {
		goto c
	}
	W = 4
i:
	aQ = W
A:
	o = w
	c = f
	d = x
	F = aQ
	e = y
	r = z
	h = q
	j = A
	i = B
	p = C
	goto n
s:
	m.StepsLeft = b - 1
	Fn4618(m, af)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a5 = u
	a6 = 0
	a7 = R
	goto l
B:
	if av&base.B2i32(J == n) == 0 {
		goto ah
	}
	goto s
C:
	if uint32(T) < uint32(n) {
		goto ao
	}
	br = g
ap:
	bs = 255
	if bq&bs == l2&bs {
		goto aq
	}
	bt = g
ar:
	J = bt
	ai = 1
	goto B
T:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cJ != 0 {
		goto as
	}
at:
	T = g
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ag == az {
		goto av
	}
	bp = az - 9
	if base.B2i32(23 < uint32(bp))|base.B2i32(int32(1)<<(uint(bp)%32)&8388639 == 0) != 0 {
		bq = az
		goto C
	}
	T = T + 1
	goto au
as:
	ax = n - g
	be = 0
	if g == be {
		ah = be
		goto D
	}
	if ax == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bg = base.I32_extend8_s(bf)
	if 0 <= bg {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, _consts[15]))
	if bh != 0 {
		goto ax
	}
	bi = 74433188
	*(*int32)(unsafe.Add(a, _consts[15])) = bi
	bj = bi
ay:
	cK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cK == 0 {
		S = 1
		goto j
	}
	bk = bf - 194
	if 50 < uint32(bk) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[16])))
	bl = 6
	if base.B2i32(ay<<(uint(ax*bl-bl)%32) < 0)&base.B2i32(uint32(ax) <= 3) != 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bn = int32(uint32(bm) >> 3)
	if 7 < uint32(bn-16|(bn+ay>>26)) {
		goto d
	}
	bo = bm - 128 | ay<<6
	if 0 <= bo {
		S = 2
		goto j
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 63 < uint32(cL-128) {
		goto d
	}
	if 0 <= bo<<6 {
		S = 3
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 63 < uint32(cM-128) {
		goto d
	}
	S = 4
j:
	ah = S
D:
	if ah != 1 {
		J = g
		ai = ah
		goto B
	}
	goto at
d:
	*(*int32)(unsafe.Add(a, _consts[17])) = 25
	S = -1
	goto j
aw:
	ah = base.B2i32(bg != 0)
	goto D
ax:
	bj = bh
	goto ay
av:
	bq = l1
	goto C
ao:
	br = T
	goto ap
aq:
	bt = br
	goto ar
e:
	I = N
	O = F
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch O + 2 {
	case 0, 1:
		goto E
	case 2:
		aU = O
		goto F
	case 3:
		goto E
	default:
		bW = O
	}
az:
	k = I + bW
	if uint32(h) <= uint32(k) {
		I = k
		O = 0
		goto o
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c2 == 0 {
		I = k
		O = 1
		goto o
	}
	aR = h - k
	bX = 0
	if k == bX {
		aT = bX
		goto G
	}
	if aR == 0 {
		goto f
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bZ = base.I32_extend8_s(bY)
	if 0 <= bZ {
		goto aA
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b0 != 0 {
		goto aB
	}
	b1 = 74433188
	*(*int32)(unsafe.Add(a, _consts[15])) = b1
	b2 = b1
aC:
	c3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if c3 == 0 {
		X = 1
		goto k
	}
	b3 = bY - 194
	if 50 < uint32(b3) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[16])))
	b4 = 6
	if base.B2i32(aS<<(uint(aR*b4-b4)%32) < 0)&base.B2i32(uint32(aR) <= 3) != 0 {
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	b6 = int32(uint32(b5) >> 3)
	if 7 < uint32(b6-16|(b6+aS>>26)) {
		goto f
	}
	b7 = b5 - 128 | aS<<6
	if 0 <= b7 {
		X = 2
		goto k
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 63 < uint32(c4-128) {
		goto f
	}
	if 0 <= b7<<6 {
		X = 3
		goto k
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 63 < uint32(c5-128) {
		goto f
	}
	X = 4
k:
	aT = X
G:
	I = k
	O = aT
	goto o
aD:
	bU = base.B2i32(uint32(h) < uint32(c))
	G = K - bU&base.B2i32(K == c)
	N = c - bU
	H = ak
	goto e
z:
	switch r - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l3 == base.I32_extend8_s(bF) {
		goto aG
	}
	bG = r
aH:
	if l3 != -1 {
		goto aI
	}
	bH = r
aJ:
	if bF == aA {
		goto aK
	}
	bI = bH
aL:
	w = o
	f = c + 1
	x = d
	y = e
	z = bI
	q = h
	A = j
	B = i
	C = p
	goto g
ai:
	switch r - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		U = d
		aj = e
	}
aO:
	if U == h {
		goto aP
	}
	aD = c - U
	if aD != 0 {
		goto aQ
	}
aR:
	aE = aD + aj
	K = c
aS:
	if i != 0 {
		goto aT
	}
aU:
	ak = aE + i
	if l0 == 0 {
		goto aV
	}
	bv = 0
	m.StepsLeft = b - 1
	L = Fn3187(m, l0, bv, bv, s+28)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if L == 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bw = cQ + o
	m.StepsLeft = b - 1
	bx = Fn5033(m, j, bw)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, p)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bz = 0
	v = L
	al = by
	V = bz
	aF = bz
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto H
	}
	bA = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cT == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	bB = Fn24482(m, v, al)
	a = m.M
	b = m.StepsLeft
	switch bB + 2 {
	case 0, 1:
		goto aY
	case 2:
		goto H
	default:
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aG = cU
	am = bB
	aH = V
I:
	v = v + am
	al = al - am
	V = aG
	aF = aH
	goto aW
aM:
	aC = c - d
	if aC != 0 {
		goto aZ
	}
a0:
	U = c
	aj = aC + e
	goto aO
aN:
	aB = c + (d ^ -1)
	if aB != 0 {
		goto a1
	}
a2:
	G = c
	N = c
	H = aB + e
	goto e
a1:
	base.MemoryCopy(m, e, d, aB)
	goto a2
aZ:
	base.MemoryCopy(m, e, d, aC)
	goto a0
aP:
	aE = aj
	K = U
	goto aS
aQ:
	base.MemoryCopy(m, aj, U, aD)
	goto aR
aT:
	base.MemoryCopy(m, aE, h, i)
	goto aU
aV:
	if uint32(c) <= uint32(h) {
		G = K
		N = c
		H = ak
		goto e
	}
	G = K - base.B2i32(K == c)
	N = c - 1
	H = ak
	goto e
J:
	w = bw
	f = L
	x = L
	y = bx + (ak - j)
	z = 0
	q = aI
	A = bx
	B = by + L - aI
	C = L
	goto g
a3:
	switch V - 10 {
	case 0:
		goto a4
	default:
		bD = v
	case 3:
		goto K
	}
a5:
	aI = bD
	goto J
H:
	goto a3
aX:
	aG = 0
	am = bA
	aH = V
	goto I
aY:
	bC = 0
	m.StepsLeft = b - 1
	cV = Fn24482(m, bC, bC)
	a = m.M
	b = m.StepsLeft
	aG = V
	am = bA
	aH = aF
	goto I
K:
	bD = v - 1
	goto a5
a4:
	if aF&255 != 13 {
		goto K
	}
	aI = v - 2
	goto J
aF:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != cW {
		goto a6
	}
	aK = c - d
	if aK != 0 {
		goto a7
	}
a8:
	bE = c + 1
	w = o
	f = bE
	x = bE
	y = aK + e
	z = 0
	q = h
	A = j
	B = i
	C = p
	goto g
aE:
	w = o
	f = c + 1
	x = d
	y = e
	z = 0
	q = h
	A = j
	B = i
	C = p
	goto g
a6:
	aJ = c + (d ^ -1)
	if aJ != 0 {
		goto a9
	}
ba:
	G = c
	N = c
	H = aJ + e
	goto e
a9:
	base.MemoryCopy(m, e, d, aJ)
	goto ba
a7:
	base.MemoryCopy(m, e, d, aK)
	goto a8
aG:
	bG = 1
	goto aH
aI:
	bH = bG
	goto aJ
aK:
	bI = 2
	goto aL
aj:
	aM = c + F
	aN = aM - d
	if aN != 0 {
		goto bb
	}
bc:
	w = o
	f = aM
	x = aM
	y = aN + e
	z = 0
	q = h
	A = j
	B = i
	C = p
	goto g
ak:
	aL = c + (d ^ -1)
	if aL != 0 {
		goto bd
	}
be:
	G = c
	N = c
	H = aL + e
	goto e
bd:
	base.MemoryCopy(m, e, d, aL)
	goto be
bb:
	base.MemoryCopy(m, e, d, aN)
	goto bc
c:
	*(*int32)(unsafe.Add(a, _consts[17])) = 25
	W = -1
	goto i
al:
	aQ = base.B2i32(bL != 0)
	goto A
am:
	bO = bM
	goto an
bf:
	aV = I - G
	if aV != 0 {
		goto bg
	}
bh:
	cu = o
	a3 = aV + H
	cv = aU
	cw = h
	aa = j
	cx = i
	a4 = p
	cy = I + aU
	goto y
F:
	goto bf
E:
	bV = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if c1 == ag {
		aU = bV
		goto F
	}
	bW = bV
	goto az
f:
	*(*int32)(unsafe.Add(a, _consts[17])) = 25
	X = -1
	goto k
aA:
	aT = base.B2i32(bZ != 0)
	goto G
aB:
	b2 = b0
	goto aC
bg:
	base.MemoryCopy(m, H, G, aV)
	goto bh
bi:
	aZ = D - an
	if aZ != 0 {
		goto bj
	}
bk:
	co = 0
	E = u
	ao = aZ
	Z = co
	a0 = co
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto L
	}
	cp = 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if db == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	cq = Fn24482(m, E, ao)
	a = m.M
	b = m.StepsLeft
	switch cq + 2 {
	case 0, 1:
		goto bn
	case 2:
		goto L
	default:
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a1 = dc
	ap = cq
	a2 = Z
M:
	E = E + ap
	ao = ao - ap
	Z = a1
	a0 = a2
	goto bl
u:
	goto bi
t:
	ca = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if c6 == ag {
		cn = ca
		goto u
	}
	cb = ca
	goto W
b:
	*(*int32)(unsafe.Add(a, _consts[17])) = 25
	Y = -1
	goto h
X:
	aY = base.B2i32(ce != 0)
	goto v
Y:
	ch = cf
	goto Z
bj:
	base.MemoryCopy(m, u, an, aZ)
	goto bk
N:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cu = au
	a3 = ct
	cv = cn
	cw = n
	aa = u
	cx = aw
	a4 = R
	cy = D + base.B2i32(de == ag)
	goto y
bo:
	switch Z - 10 {
	case 0:
		goto bp
	default:
		cs = E
	case 3:
		goto O
	}
bq:
	ct = cs
	goto N
L:
	goto bo
bm:
	a1 = 0
	ap = cp
	a2 = Z
	goto M
bn:
	cr = 0
	m.StepsLeft = b - 1
	dd = Fn24482(m, cr, cr)
	a = m.M
	b = m.StepsLeft
	a1 = Z
	ap = cp
	a2 = a0
	goto M
O:
	cs = E - 1
	goto bq
bp:
	if a0&255 != 13 {
		goto O
	}
	ct = E - 2
	goto N
af:
	base.MemoryCopy(m, cA, aa, ab)
	goto ag
ae:
	m.StepsLeft = b - 1
	Fn4984(m, a7)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, d, aS, c, X, Y, Z, aa, E, ab, e, h, ac, aT, F, aU int32
	var ad, aV, ae, aW, aX, aY, aZ, a0, a1, a2, a3, a4, af, a5, a6, a7 int32
	var a8, a9, ba, bb, ag, bc, bd, ah, be, bf, bg, bh, f, ai, u, bi int32
	var aj, ak, bj, bk, al, k, bl, bm, bn, v, bo, am, an, bp, bq, l int32
	var br, ao, ap, aq, bs, G, ar, bt, w, bu, bv, s, as, bw, bx, H int32
	var I, by, at, bz, bA, au, bB, bC, bD, bE, av, i, p, bF, bG, j int32
	var J, K, bH, x, aw, t, bI, L, N, ax, ay, q, y, bJ, bK, az int32
	var r, bL, bM, bN, bO, bP, g, aA, bQ, bR, O, P, bS, aB, Q, aC int32
	var z, A, bT, aD, bU, bV, aE, R, aF, S, T, aG, B, bW, bX, bY int32
	var aH, bZ, aI, b0, aJ, aK, C, b1, b2, U, n, aL, aM, aN, b3, V int32
	var aO, b4, D, b5 int32
	var o, aP, W, aQ float64
	var b6, b7, b8 int64
	_, _ = bi, bQ
	aR = m.G0
	d = aR - 32
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aS
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch X - 7 {
	case 0:
		av = l0
		goto k
	default:
		E = l0
		ab = X
	case 3:
		goto u
	}
v:
	switch ab - 6 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bC == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
k:
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	p = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bF - 4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	m.StepsLeft = b - 1
	bM = Fn3318(m, i, p, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	switch bM - 4 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
g:
	n = 57623504
h:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aL&65280 == 0 {
		D = n
		goto l
	}
	if aL&255 == 10 {
		goto G
	}
	V = n
H:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b4 + 1
	D = V
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(D)))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto b
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Y + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if aa == 7 {
		av = Z
		goto k
	}
	E = Z
	ab = aa
	goto v
I:
	m.StepsLeft = b - 1
	Fn3315(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
x:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bl + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bm == 0 {
		goto J
	}
	v = l1
K:
	if l2 == 1 {
		goto L
	}
	an = v
M:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	l = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, an, 3, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if l != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
e:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	au = bA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4422(m, k)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
w:
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	h = l1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ac {
	case 0:
		goto P
	case 1, 2, 3, 5:
		ah = ac
		goto m
	case 4:
		goto Q
	case 6:
		goto R
	default:
		goto I
	case 10:
		goto S
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = 0
	bi = base.B2i32(f < u)
	if f < u {
		goto T
	}
	aj = f + 1
U:
	if uint32(aj) <= uint32(ai) {
		goto V
	}
	al = 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	goto b
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	f = bh
	goto c
X:
	m.StepsLeft = b - 1
	bf = Fn4713(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = bf
	goto c
S:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	h = be + 8
	goto O
m:
	if ah&255 != 5 {
		goto X
	}
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		f = 0
		goto c
	}
	if base.F64_lt(o, float64(-2.147483648e+09))|base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		goto Y
	}
	f = base.I32_trunc_sat_f64_s(o)
	goto c
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a7&64 == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn3316(m, l4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
R:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aT)
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(F)+16)))
	if 57 < aU {
		goto o
	}
	ad = 16
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ae = 0
	m.StepsLeft = b - 1
	aW = Fn4706(m, F+ad, aV, d+ad, ae, 1, ae, d+28)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 4 {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aY != 1 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 == 0 {
		goto ab
	}
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	m.StepsLeft = b - 1
	Fn4517(m, 2, 9022817, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a3&64 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	af = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = a6
	goto c
a:
	m.StepsLeft = b
	return
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
	goto ac
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + 1
	goto aa
n:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	ah = bd
	goto m
Y:
	aP = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aP)), o)
	if base.F64_lt(W, float64(0)) != 0 {
		goto ad
	}
	aQ = W
ae:
	f = base.I32_trunc_sat_f64_u(aQ)
	goto c
ad:
	aQ = base.F64_add(base.F64_ceil(W), aP)
	goto ae
T:
	aj = u - f
	goto U
V:
	if f < u {
		goto af
	}
	ak = f
ag:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e+ak+16))))
	bk = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = 6
	goto W
af:
	ak = f + ai
	goto ag
J:
	m.StepsLeft = b - 1
	Fn3316(m, l4)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = 57623504
	goto K
L:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bo == 1 {
		goto ah
	}
	am = 0
ai:
	an = v + am
	goto M
ah:
	am = 16
	goto ai
N:
	if l != c {
		goto aj
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bv != 10 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as - 1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	by = *(*int32)(unsafe.Add(a, uint32(H)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if at&65280 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	goto e
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ao&65280 == 0 {
		w = l
		goto p
	}
	if ao&255 == 10 {
		goto al
	}
	G = l
am:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt + 1
	w = G
p:
	b6 = *(*int64)(unsafe.Add(a, uint32(w)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	goto e
al:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = ap + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if bs == 0 {
		w = aq
		goto p
	}
	G = aq
	goto am
ak:
	b7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(c))) = b7
	m.StepsLeft = b - 1
	Fn5028(m, s)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
y:
	m.StepsLeft = b - 1
	Fn3316(m, l4)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bW&4 != 0 {
		goto an
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = aI + (b0|B)<<2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == -1 {
		goto ap
	}
	C = aK + aI
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == b1 {
		goto aq
	}
ar:
	aJ = C + 12
	goto ao
f:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aA == 0 {
		goto as
	}
	O = aA
at:
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(P+(bS|O)<<2)))
	if aB == -1 {
		goto q
	}
	Q = aB + P
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aC == g {
		S = Q
		goto r
	}
	z = Q
	A = aC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(bT != O) != 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aD != bU {
		goto s
	}
	m.StepsLeft = b - 1
	bV = Fn24540(m, A+16, g+16, aD)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		S = z
		goto r
	}
s:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aE == -1 {
		goto q
	}
	R = aE + P
	aF = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aF != g {
		z = R
		A = aF
		goto au
	}
	S = R
r:
	T = S
av:
	if T != 0 {
		goto aw
	}
	aG = 57623504
ax:
	n = aG
	goto h
D:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bL + 8
	goto A
C:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < J {
		g = j
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J <= 47 {
		goto ay
	}
az:
	x = j + 16
	aw = d + 28
	t = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	L = base.B2i32(bI == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(x+L))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(K)) != 0 {
		r = t
		goto d
	}
	ax = K - L
	ay = 10
	if base.B2i32(ay < ax)|base.B2i32(ax == ay)&base.B2i32(51 <= N) != 0 {
		r = t
		goto d
	}
	q = N - 48
	y = L + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if K == y {
		goto aB
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	az = (bK - 48) & 255
	if 9 < uint32(az) {
		r = t
		goto d
	}
	q = q*10 + az
	y = y + 1
	goto aA
B:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bG
	goto j
ay:
	if J != 45 {
		g = j
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((bH-58)&255) < 246 {
		g = j
		goto f
	}
	goto az
aC:
	if r != 0 {
		goto j
	}
	g = j
	goto f
d:
	goto aC
aB:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 45 {
		goto aD
	}
	if q < 0 {
		r = t
		goto d
	}
aE:
	r = 1
	goto d
aD:
	if q-1 < 0 {
		r = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0 - q
	goto aE
E:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bP
	goto j
F:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = bO
	goto f
as:
	m.StepsLeft = b - 1
	bQ = Fn4538(m, g)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = bR
	goto at
q:
	T = 0
	goto av
aw:
	aG = T
	goto ax
an:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bX) <= uint32(B) {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = bY + B<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bZ == 0 {
		goto g
	}
	n = aH
	goto h
aF:
	if U != 0 {
		n = U
		goto h
	}
	goto g
t:
	goto aF
ap:
	U = 0
	goto t
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if b2 == 0 {
		U = C
		goto t
	}
	goto ar
G:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = aM + 8
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if b3 == 0 {
		D = aN
		goto l
	}
	V = aN
	goto H
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, j, d, w, E, T, aQ, aR, s, aS, c, e, aT, k, aU, aV int32
	var aW, U, V, aX, aY, W, aZ, X, a0, t, n, o, F, Y, Z, a1 int32
	var p, G, a2, a3, a4, aa, ab, ac, ad, a5, a6, a7, a8, g, ae, H int32
	var a9, ba, x, af, ag, ah, bb, f, bc, ai, bd, be, bf, bg, bh, bi int32
	var bj, aj, bk, ak, bl, bm, al, am, bn, an, I, bo, bp, bq, br, ao int32
	var y, bs, bt, bu, z, ap, aq, ar, bv, as, J, bw, bx, by, bz, at int32
	var A, bA, h, bB, bC, bD, K, bE, au, bF, av, bG, bH, bI, bJ, aw int32
	var bK, bL, bM, u, ax, bN, bO, bP, bQ, bR, bS, L, bT, bU, ay, bV int32
	var bW, az, aA, aB, bX, bY, i, bZ, aC, b0, b1, aD, l, N, O, b2 int32
	var B, aE, v, b3, P, Q, aF, aG, q, C, b4, b5, aH, r, b6, D int32
	var b7, b8, b9, aI, ca, aJ, cb, cc, cd, ce, cf, cg, ch, aK, ci, aL int32
	var cj, ck, aM, cl, cm, cn, co, cp, cq, cr, cs, R, ct, aN, cu, aO int32
	var cv, cw, cx, aP int32
	var cy int64
	_, _, _ = be, bK, b7
	S = 0
	j = m.G0
	d = j + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E&6 != 0 {
		goto t
	}
	if E != 8 {
		goto u
	}
	T = l0 + w
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aQ != 0 {
		s = T
		goto e
	}
	m.StepsLeft = b - 1
	Fn3775(m, w, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = 57623504
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	e = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aT - 7 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al == 10 {
		goto z
	}
	an = e
	I = al
A:
	switch I {
	case 0:
		ao = 8620802
		goto m
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	br = Fn686(m, I)
	a = m.M
	b = m.StepsLeft
	y = br
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8602365, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cr&6 == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ct == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	cu = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cu - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4699(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
i:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = cx + 28
E:
	m.G0 = d - -64
	m.StepsLeft = b
	return aP
t:
	s = l0 + w
	goto e
u:
	if E != 1 {
		s = S
		goto e
	}
	s = w
	goto e
a:
	m.StepsLeft = b
	return 0
x:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if z != 0 {
		goto F
	}
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aq == 10 {
		goto H
	}
	as = e
	J = aq
I:
	switch J {
	case 0:
		at = 8620802
		goto n
	default:
	case 2:
		goto J
	case 3:
		goto K
	case 8:
		goto L
	}
	m.StepsLeft = b - 1
	bz = Fn686(m, J)
	a = m.M
	b = m.StepsLeft
	A = bz
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	m.StepsLeft = b - 1
	Fn4525(m, 8602365, j+-48)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
y:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bt + 8
	goto v
w:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aU&4 == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aV != 0 {
		goto M
	}
N:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if U == 0-V {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4577(m, c, U+V, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = aZ + X<<(uint(W)%32)
	n = a0
	o = X
	F = aY << (uint(W) % 32)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6 + (o - a5)
	goto c
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = a8
	ae = S
	H = a7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a9&4 != 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = ba
	af = g + 24
S:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag == 0 {
		goto k
	}
	if ag != 10 {
		f = g
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bb != 1 {
		f = g
		goto p
	}
	f = ah + 8
p:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bc != 0 {
		goto T
	}
U:
	if x != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bg = Fn4604(m, c, f)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3313(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bj == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bk - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4699(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 == 0 {
		goto o
	}
	goto N
P:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if Y != 0 {
		goto W
	}
	ab = t
	ac = o
X:
	ad = 16
	t = ab
	n = n + ad
	o = ac
	F = F - ad
	goto O
W:
	if Y != 10 {
		p = n
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a1 != 1 {
		p = n
		goto q
	}
	p = Z + 8
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a2 != 0 {
		goto Y
	}
	aa = G
Z:
	cy = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	ab = t + 16
	ac = o + 1
	goto X
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = a4
	goto Z
R:
	x = ae
	af = g + 16
	goto S
k:
	g = af
	ae = x
	H = H - 1
	goto Q
T:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
	goto U
V:
	m.StepsLeft = b - 1
	be = Fn4590(m, c, x, f)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto k
z:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	an = am + 8
	I = bn
	goto A
m:
	y = ao
	goto h
C:
	ao = 8667596
	goto m
B:
	y = 8681743
	goto h
D:
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	y = bq + 16
	goto h
aa:
	m.StepsLeft = b - 1
	h = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, z, e, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if h == 0 {
		goto ab
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ax != 0 {
		goto ac
	}
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	L = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	if bU != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ay != 0 {
		goto ad
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aA
	aB = aA
ae:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bX == 10 {
		goto af
	}
	i = L
ag:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bZ != 0 {
		goto ah
	}
	aD = aB
ai:
	if aD&255 != 6 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < N {
		D = l
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N <= 47 {
		goto aj
	}
ak:
	B = l + 16
	aE = j + -20
	v = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	P = base.B2i32(b3 == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(B+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	aF = O - P
	aG = 10
	if base.B2i32(aG < aF)|base.B2i32(aF == aG)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	C = P + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	if O == C {
		goto am
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	aH = (b5 - 48) & 255
	if 9 < uint32(aH) {
		r = v
		goto d
	}
	q = q*10 + aH
	C = C + 1
	goto al
F:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+256))
	if ap != 0 {
		goto aa
	}
	goto G
H:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	J = bv
	goto I
n:
	A = at
	goto j
K:
	at = 8667596
	goto n
J:
	A = 8681743
	goto j
L:
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	A = by + 16
	goto j
ab:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bC&6 == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bE == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bF - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4699(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
l:
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	if bI == 0 {
		goto an
	}
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bM
	goto E
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bJ
	aw = 0
	m.StepsLeft = b - 1
	bK = Fn545(m, aw, aw, 8533242, j+-32)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ao
ac:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto r
ap:
	m.StepsLeft = b - 1
	Fn116(m, h)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
b:
	goto ap
g:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[11]))
	if cp == 0 {
		goto r
	}
	goto b
aq:
	aM = 0
	m.StepsLeft = b - 1
	Fn4523(m, aM, 8654261, aM)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, h, j+-16)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	if bW != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	switch az - 4 {
	case 0, 2:
		aB = az
		goto ae
	default:
		goto aq
	}
af:
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	i = bY + 8
	goto ag
s:
	m.StepsLeft = b - 1
	Fn4700(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn4604(m, c, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3313(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ch == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = ci - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	aD = b1
	goto ai
f:
	m.StepsLeft = b - 1
	b7 = Fn4590(m, c, D, i)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if b9 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn4984(m, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto g
aj:
	if N != 45 {
		D = l
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((b2-58)&255) < 246 {
		D = l
		goto f
	}
	goto ak
ar:
	if r != 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = b6
	goto f
d:
	goto ar
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b4 == 45 {
		goto as
	}
	if q < 0 {
		r = v
		goto d
	}
at:
	r = 1
	goto d
as:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0 - q
	goto at
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, d, c, e, I, aW, aX, aY, aZ, ad, ae, a0, a1, J, K, a2 int32
	var af, L, ag, z, A, a3, ah, a4, a5, ai, N, aj, O, P, a6, a7 int32
	var ak, a8, l, n, al, am, Q, R, an, a9, ao, g, ba, S, ap, B int32
	var aq, ar, T, bb, bc, o, as, at, bd, be, U, au, av, C, aw, ax int32
	var D, ay, V, az, p, aA, aB, bf, bg, bh, bi, E, W, i, f, h int32
	var q, F, bj, bk, bl, bm, X, bn, bo, bp, t, u, bq, br, bs, bt int32
	var v, bu, bv, aC, bw, Y, bx, by, bz, bA, bB, Z, bC, w, aD, aE int32
	var bD, aF, bE, bF, bG, aa, bH, aG, aH, bI, aI, bJ, aJ, bK, bL, bM int32
	var aK, bN, aL, x, r, aM, bO, bP, aN, aO, bQ, aP, bR, bS, s, bT int32
	var y, ab, bU, bV, bW, bX, G, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var j, b7, b8, b9, ca, aQ, aR, cb, ac, cc, cd, ce, aS, cf, cg, ch int32
	var ci, cj, aT, ck, k, cl, cm, cn, H, co, aU, cp, cq int32
	var cr int64
	_ = a0
	aV = m.G0
	d = aV - 48
	m.G0 = d
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if l2 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != aW {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = aX
	f = aY
n:
	if 16 <= i {
		goto B
	}
	if i < 0 {
		goto C
	}
	aJ = 0
	if i == aJ {
		s = aJ
		goto c
	}
o:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8837946, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
D:
	*(*int32)(unsafe.Add(a, uint32(H))) = aU | 4
	m.StepsLeft = b - 1
	Fn4471(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cq & -5
	goto b
g:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bU&-1073741824 != 1073741824 {
		goto p
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if bV&64 != 0 {
		goto E
	}
	G = c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+19)))
	if bZ&64 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b0 = Fn4449(m, G, l1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b2&4 != 0 {
		c = G
		goto d
	}
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+208))
	if b4 == 0 {
		aT = y
		goto q
	}
	if y == 0 {
		goto G
	}
	j = y
H:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b7&4 == 0 {
		goto I
	}
	if ab != 0 {
		aT = j
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4457(m, ci, l1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
c:
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	if bT != 0 {
		goto b
	}
	y = 0
	ab = s
	goto g
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == 0 {
		s = x
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= uint32(aM) {
		goto J
	}
	aP = r
K:
	m.StepsLeft = b - 1
	bR = Fn4612(m, aP, l1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != -1 {
		goto b
	}
	y = 0
	ab = 1
	goto g
h:
	aL = -1
	if l2 == 0 {
		x = aL
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	x = aL
	goto e
r:
	aK = 0
	if I != 0 {
		s = aK
		goto c
	}
	m.StepsLeft = b - 1
	Fn4446(m, l, e, l1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	s = aK
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto b
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aZ != 0 {
		goto L
	}
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a6 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 == 0 {
		goto h
	}
	ak = 0
	if I != 0 {
		s = ak
		goto c
	}
	m.StepsLeft = b - 1
	Fn4443(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = ak
	goto c
N:
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n&14 == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	if al == 0 {
		goto O
	}
	g = al
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ba == g {
		goto i
	}
	if n&8 != 0 {
		goto Q
	}
R:
	if n&4 != 0 {
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if g == 0 {
		goto T
	}
	au = 1
	if U == g {
		V = au
		goto t
	}
	av = U
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if g != C {
		goto V
	}
	aw = 0
W:
	if aw != 0 {
		av = C
		goto U
	}
	if C != 0 {
		V = au
		goto t
	}
	ax = g
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if D != 0 {
		goto Y
	}
	ay = 0
Z:
	if ay != 0 {
		ax = D
		goto X
	}
	V = base.B2i32(D != 0)
t:
	az = V
aa:
	if az == 0 {
		goto r
	}
i:
	p = l
	aA = n
ab:
	if aA&16 != 0 {
		goto ac
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if bh != 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if bi&33554431 != 0 {
		goto ae
	}
	E = 0
af:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if l2 == 0 {
		i = W
		f = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	i = W
	f = E
	goto n
L:
	ad = e + 88
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto ag
	}
	J = ae
ah:
	K = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K+(a2|J)<<2)))
	if af == -1 {
		goto u
	}
	L = af + K
	ag = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ag == l1 {
		O = L
		goto v
	}
	z = L
	A = ag
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(a3 != J) != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah != a4 {
		goto w
	}
	m.StepsLeft = b - 1
	a5 = Fn24540(m, A+16, l1+16, ah)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		O = z
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ai == -1 {
		goto u
	}
	N = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj != l1 {
		z = N
		A = aj
		goto ai
	}
	O = N
v:
	P = O
aj:
	if P != 0 {
		goto N
	}
	goto M
ag:
	m.StepsLeft = b - 1
	a0 = Fn4538(m, l1)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = a1
	goto ah
u:
	P = 0
	goto aj
a:
	m.StepsLeft = b
	return
O:
	am = 57623824
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(am)))
	if Q == 0 {
		goto al
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 0 {
		goto am
	}
an:
	am = Q + 32
	goto ak
ao:
	g = ao
	goto P
x:
	goto ao
al:
	ao = 0
	goto x
am:
	an = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if an|base.B2i32(a9 != 1) != 0 {
		ao = an
		goto x
	}
	goto an
Q:
	S = 0
	if base.B2i32(g == S)|base.B2i32(g == e) != 0 {
		o = S
		goto j
	}
	ap = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if g != B {
		goto aq
	}
	aq = 0
ar:
	if aq != 0 {
		ap = B
		goto ap
	}
	if B == 0 {
		o = S
		goto j
	}
	m.StepsLeft = b - 1
	ar = Fn4556(m, g+88, l1)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if bb&4 == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bc == g {
		o = T
		goto j
	}
y:
	o = 0
j:
	if o != 0 {
		goto as
	}
at:
	if n&1 != 0 {
		goto i
	}
	goto R
aq:
	aq = B
	goto ar
as:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = 16
	if base.B2i32(as&at == 0)|n&at != 0 {
		p = o
		aA = as
		goto ab
	}
	goto at
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bd != e {
		goto h
	}
	goto r
T:
	az = 0
	goto aa
V:
	aw = C
	goto W
Y:
	ay = base.B2i32(U != D)
	goto Z
ac:
	aB = -1
	if I != 0 {
		x = aB
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	m.StepsLeft = b - 1
	Fn4517(m, 8, 8803139, d+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = aB
	goto e
ad:
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto o
ae:
	E = p
	goto af
B:
	h = c + i
	q = 0
	if f == q {
		w = q
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F&7296 == 0 {
		w = q
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bj != 0 {
		t = F
		u = q
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bk&1 != 0 {
		t = F
		u = q
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+208))
	if bm == 0 {
		t = F
		u = q
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn4449(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bo&4 == 0 {
		w = X
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = bp
	u = X
k:
	if t&128 == 0 {
		goto l
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bq == 0 {
		goto l
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if br&2 != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = m.G0
	v = bt - 16
	m.G0 = v
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8837374, v)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.G0 = v + 16
	goto b
f:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aD != 0 {
		goto au
	}
	aG = 1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aH&aG == 0 {
		y = w
		ab = aG
		goto g
	}
	if aH&4 == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bI) < 1073741824 {
		goto s
	}
	m.StepsLeft = b - 1
	aI = Fn4431(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aI != 0 {
		c = aI
		goto d
	}
	goto b
l:
	if t&7168 == 0 {
		w = u
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	if aC == 0 {
		goto av
	}
	Y = aC
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Y == bx {
		goto ax
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if by&8 == 0 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	m.StepsLeft = b - 1
	bB = Fn4445(m, bA, Y)
	a = m.M
	b = m.StepsLeft
	Z = bB
z:
	if Z != 0 {
		w = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn3289(m, f, 8455096)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = b - 1
	bw = Fn3252(m)
	a = m.M
	b = m.StepsLeft
	Y = bw
	goto aw
ax:
	Z = 1
	goto z
ay:
	Z = 0
	goto z
au:
	if aD != 10 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	aF = 0
	if base.B2i32(bD == aF)|base.B2i32(f == aF) != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3330(m, aE+24, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
A:
	cr = *(*int64)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Fn4700(m, d+32)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bH | 32
	goto b
C:
	x = i
	goto e
J:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bO&64 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM - 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = bP
aA:
	m.StepsLeft = b - 1
	aO = Fn4586(m, aN)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO
	aP = aO
	goto K
az:
	aN = r
	goto aA
E:
	m.StepsLeft = b - 1
	bW = Fn4425(m, c)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto F
q:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ck) < 1073741824 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4431(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if aT == 0 {
		c = k
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+19)))
	if cn&64 == 0 {
		c = k
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn4449(m, k, l1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU&4 != 0 {
		c = k
		goto d
	}
	goto D
G:
	m.StepsLeft = b - 1
	b5 = Fn4449(m, c, l1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = b5
	goto H
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b9 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ca&64 != 0 {
		goto aB
	}
	aQ = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+208))
	ac = 0
	m.StepsLeft = b - 1
	Fn3258(m, cb, c, aR, ac, 1, d+32, ac, ac)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cd & -5
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		goto aD
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cg&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
aB:
	aQ = 6
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4422(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cb, cc, I, aO, J, K, aP, cd, aQ, k, aR, L, aS, N, O, aT int32
	var ce, aU, l, cf, aV, cg, P, aW, Q, R, aX, ch, aY, n, aZ, S int32
	var a0, T, U, a1, ci, a2, o, cj, a3, ck, V, a4, W, X, a5, cl int32
	var a6, p, cm, Y, a7, Z, aa, a8, cn, a9, q, co, r, cp, cq, ba int32
	var c, cr, cs, ab, bb, ac, ad, bc, ct, bd, s, be, ae, bf, af, ag int32
	var bg, cu, bh, t, cv, bi, cw, ah, bj, ai, aj, bk, cx, bl, u, bm int32
	var ak, bn, al, am, bo, cy, bp, v, cz, bq, cA, an, br, ao, ap, bs int32
	var cB, bt, w, bu, aq, bv, ar, as, bw, cC, bx, x, cD, by, cE, at int32
	var bz, au, av, bA, cF, bB, y, cG, aw, bC, ax, ay, bD, cH, bE, z int32
	var cI, A, cJ, f, cK, bF, B, bG, cL, bH, bI, g, bJ, bK, az, bL int32
	var cM, h, C, aA, aB, aC, bM, cN, bN, bO, bP, aD, cO, cP, bQ, cQ int32
	var cR, cS, e, cT, cU, bR, bS, aE, aF, bT, cV, bU, D, cW, cX, bV int32
	var cY, aG, bW, aH, aI, bX, cZ, bY, E, c0, bZ, c1, c2, c3, b0, c4 int32
	var b1, c5, c6, F, b2, aJ, aK, b3, c7, b4, G, c8, c9, b5, da, db int32
	var dc, i, b6, j, aL, H, dd, aM, b7, de, df, b8, dg, d, b9, aN int32
	var ca int32
	cb = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if cb == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cc != 1 {
		c = l2
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aO = 8704108
	if I == aO {
		goto E
	}
	if I == 0 {
		goto F
	}
	J = I
	K = aO
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aP != cd {
		goto H
	}
	aQ = 1
	if aP != 0 {
		J = J + aQ
		K = K + aQ
		goto G
	}
	k = 1
e:
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if k != 0 {
		goto I
	}
	aV = aR
J:
	if aV == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cg != 1 {
		c = l2
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aW = 8704277
	if P == aW {
		goto K
	}
	if P == 0 {
		goto L
	}
	Q = P
	R = aW
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aX != ch {
		goto N
	}
	aY = 1
	if aX != 0 {
		Q = Q + aY
		R = R + aY
		goto M
	}
	n = 1
f:
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if n != 0 {
		goto O
	}
	a3 = aZ
P:
	if a3 == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if ck != 1 {
		c = l2
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	a4 = 8704520
	if V == a4 {
		goto Q
	}
	if V == 0 {
		goto R
	}
	W = V
	X = a4
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if a5 != cl {
		goto T
	}
	a6 = 1
	if a5 != 0 {
		W = W + a6
		X = X + a6
		goto S
	}
	p = 1
g:
	if p == 0 {
		c = l2
		goto d
	}
	cm = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(b, uint32(cm)+8))
	a7 = 8972078
	if Y == a7 {
		goto U
	}
	if Y == 0 {
		goto V
	}
	Z = Y
	aa = a7
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if a8 != cn {
		goto X
	}
	a9 = 1
	if a8 != 0 {
		Z = Z + a9
		aa = aa + a9
		goto W
	}
	q = 1
h:
	if q == 0 {
		c = l2
		goto d
	}
y:
	co = *(*int32)(unsafe.Add(b, uint32(l2)))
	switch co - 4 {
	case 0, 5:
		c = l2
		goto d
	default:
	}
	m.StepsLeft = a - 1
	r = Fn5742(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if r == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(r)+28)) = l2
	cq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if cq&1 != 0 {
		goto Z
	}
	ba = 4
aa:
	*(*int32)(unsafe.Add(b, uint32(r))) = ba
	c = r
d:
	cr = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if cr == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cs != 1 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bb = 8704108
	if ab == bb {
		goto ab
	}
	if ab == 0 {
		goto ac
	}
	ac = ab
	ad = bb
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bc != ct {
		goto ae
	}
	bd = 1
	if bc != 0 {
		ac = ac + bd
		ad = ad + bd
		goto ad
	}
	s = 1
i:
	be = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if s != 0 {
		goto af
	}
	bi = be
ag:
	if bi == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cw != 1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bj = 8704277
	if ah == bj {
		goto ah
	}
	if ah == 0 {
		goto ai
	}
	ai = ah
	aj = bj
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bk != cx {
		goto ak
	}
	bl = 1
	if bk != 0 {
		ai = ai + bl
		aj = aj + bl
		goto aj
	}
	u = 1
j:
	bm = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if u != 0 {
		goto al
	}
	bq = bm
am:
	if bq == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cA != 1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	br = 8704520
	if an == br {
		goto an
	}
	if an == 0 {
		goto ao
	}
	ao = an
	ap = br
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bs != cB {
		goto aq
	}
	bt = 1
	if bs != 0 {
		ao = ao + bt
		ap = ap + bt
		goto ap
	}
	w = 1
k:
	bu = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if w != 0 {
		goto ar
	}
	by = bu
as:
	if by == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cE != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bz = 8738807
	if at == bz {
		goto at
	}
	if at == 0 {
		goto au
	}
	au = at
	av = bz
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bA != cF {
		goto aw
	}
	bB = 1
	if bA != 0 {
		au = au + bB
		av = av + bB
		goto av
	}
	y = 1
l:
	if y == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	aw = *(*int32)(unsafe.Add(b, uint32(cG)+8))
	bC = 8972078
	if aw == bC {
		goto ax
	}
	if aw == 0 {
		goto ay
	}
	ax = aw
	ay = bC
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bD != cH {
		goto aA
	}
	bE = 1
	if bD != 0 {
		ax = ax + bE
		ay = ay + bE
		goto az
	}
	z = 1
m:
	if z == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(b, uint32(l2)))
	if cI == 17 {
		i = l2
		goto z
	}
	m.StepsLeft = a - 1
	A = Fn5742(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if A != 0 {
		goto aB
	}
	m.StepsLeft = a
	return 0
c:
	if l2 != d {
		goto aC
	}
aD:
	m.StepsLeft = a
	return d
aE:
	b8 = 0
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1007, 9037376, b8, b8)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = i
	goto c
b:
	de = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1006, 9044568, de, 0)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
E:
	k = 1
	goto e
F:
	k = 0
	goto e
H:
	k = 0
	goto e
I:
	L = *(*int32)(unsafe.Add(b, uint32(aR)+8))
	aS = 8972078
	if L == aS {
		goto aF
	}
	if L == 0 {
		goto aG
	}
	N = L
	O = aS
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aT != ce {
		goto aI
	}
	aU = 1
	if aT != 0 {
		N = N + aU
		O = O + aU
		goto aH
	}
	l = 1
n:
	if l != 0 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	aV = cf
	goto J
aF:
	l = 1
	goto n
aG:
	l = 0
	goto n
aI:
	l = 0
	goto n
K:
	n = 1
	goto f
L:
	n = 0
	goto f
N:
	n = 0
	goto f
O:
	S = *(*int32)(unsafe.Add(b, uint32(aZ)+8))
	a0 = 8972078
	if S == a0 {
		goto aJ
	}
	if S == 0 {
		goto aK
	}
	T = S
	U = a0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if a1 != ci {
		goto aM
	}
	a2 = 1
	if a1 != 0 {
		T = T + a2
		U = U + a2
		goto aL
	}
	o = 1
o:
	if o != 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	a3 = cj
	goto P
aJ:
	o = 1
	goto o
aK:
	o = 0
	goto o
aM:
	o = 0
	goto o
Q:
	p = 1
	goto g
R:
	p = 0
	goto g
T:
	p = 0
	goto g
U:
	q = 1
	goto h
V:
	q = 0
	goto h
X:
	q = 0
	goto h
a:
	m.StepsLeft = a
	return 0
Y:
	m.StepsLeft = a
	return 0
Z:
	ba = 9
	goto aa
ab:
	s = 1
	goto i
ac:
	s = 0
	goto i
ae:
	s = 0
	goto i
z:
	b6 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if b6 == 0 {
		goto aE
	}
	j = 0
	aL = b6
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn5785(m, l0, aL, i)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if H == 0 {
		aM = j
		goto A
	}
	if j != 0 {
		goto aO
	}
aP:
	aM = H
A:
	b7 = *(*int32)(unsafe.Add(b, uint32(aL)+24))
	if b7 != 0 {
		j = aM
		aL = b7
		goto aN
	}
	d = i
	goto c
aB:
	*(*int32)(unsafe.Add(b, uint32(A))) = 17
	*(*int32)(unsafe.Add(b, uint32(A)+28)) = l2
	i = A
	goto z
aQ:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	b0 = Fn5520(m, l1, 8491895)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = b0
	if b0 == 0 {
		goto aR
	}
aS:
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if c6&1 == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if F == 0 {
		goto p
	}
	b2 = 8491464
	if F == b2 {
		goto aT
	}
	if F == 0 {
		goto aU
	}
	aJ = F
	aK = b2
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b3 != c7 {
		goto aW
	}
	b4 = 1
	if b3 != 0 {
		aJ = aJ + b4
		aK = aK + b4
		goto aV
	}
	G = 1
q:
	if G == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1122, 9056022, c8, 0)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
p:
	b5 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if b5 == 0 {
		d = c
		goto c
	}
	da = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	db = Fn5788(m, l0, b5, base.B2i32(da == 9))
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = db
	d = c
	goto c
aX:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	bZ = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if bZ == 0 {
		d = c
		goto c
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c2 = Fn5788(m, l0, bZ, base.B2i32(c1 == 9))
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c2
	d = c
	goto c
aY:
	m.StepsLeft = a - 1
	f = Fn5491(m, l1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bF = 0
	if f == bF {
		goto r
	}
	B = bF
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = f + B
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	bH = cL - 9
	bI = 0
	if base.B2i32(23 < uint32(bH))|base.B2i32(int32(1)<<(uint(bH)%32)&8388627 == bI) == bI {
		goto a0
	}
	if B == 0 {
		goto a1
	}
	h = f
	C = bG
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	switch aA {
	case 0:
		aD = h
		goto s
	default:
		bN = aA
		bO = C
	case 9, 10, 13, 32:
		goto a3
	}
a4:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(bN)
	bP = 1
	h = h + bP
	C = bO + bP
	goto a2
af:
	ae = *(*int32)(unsafe.Add(b, uint32(be)+8))
	bf = 8972078
	if ae == bf {
		goto a5
	}
	if ae == 0 {
		goto a6
	}
	af = ae
	ag = bf
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bg != cu {
		goto a8
	}
	bh = 1
	if bg != 0 {
		af = af + bh
		ag = ag + bh
		goto a7
	}
	t = 1
t:
	if t != 0 {
		goto aY
	}
	cv = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	bi = cv
	goto ag
a5:
	t = 1
	goto t
a6:
	t = 0
	goto t
a8:
	t = 0
	goto t
ah:
	u = 1
	goto j
ai:
	u = 0
	goto j
ak:
	u = 0
	goto j
al:
	ak = *(*int32)(unsafe.Add(b, uint32(bm)+8))
	bn = 8972078
	if ak == bn {
		goto a9
	}
	if ak == 0 {
		goto ba
	}
	al = ak
	am = bn
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bo != cy {
		goto bc
	}
	bp = 1
	if bo != 0 {
		al = al + bp
		am = am + bp
		goto bb
	}
	v = 1
u:
	if v != 0 {
		goto aX
	}
	cz = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	bq = cz
	goto am
a9:
	v = 1
	goto u
ba:
	v = 0
	goto u
bc:
	v = 0
	goto u
an:
	w = 1
	goto k
ao:
	w = 0
	goto k
aq:
	w = 0
	goto k
ar:
	aq = *(*int32)(unsafe.Add(b, uint32(bu)+8))
	bv = 8972078
	if aq == bv {
		goto bd
	}
	if aq == 0 {
		goto be
	}
	ar = aq
	as = bv
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bw != cC {
		goto bg
	}
	bx = 1
	if bw != 0 {
		ar = ar + bx
		as = as + bx
		goto bf
	}
	x = 1
v:
	if x != 0 {
		goto aQ
	}
	cD = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	by = cD
	goto as
bd:
	x = 1
	goto v
be:
	x = 0
	goto v
bg:
	x = 0
	goto v
at:
	y = 1
	goto l
au:
	y = 0
	goto l
aw:
	y = 0
	goto l
ax:
	z = 1
	goto m
ay:
	z = 0
	goto m
aA:
	z = 0
	goto m
bh:
	m.StepsLeft = a - 1
	cP = Fn24862(m, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	if cP == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if bQ != 0 {
		goto bi
	}
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1019, 9054593, f, 0)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	e = Fn5520(m, l1, 8491895)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	bR = 0
	if base.B2i32(cU&1 == bR)|base.B2i32(e == bR) != 0 {
		goto C
	}
	bS = 8491464
	if e == bS {
		goto bj
	}
	if e == 0 {
		goto bk
	}
	aE = e
	aF = bS
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bT != cV {
		goto bm
	}
	bU = 1
	if bT != 0 {
		aE = aE + bU
		aF = aF + bU
		goto bl
	}
	D = 1
w:
	if D == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1122, 9056022, e, 0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
C:
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	bV = 0
	if base.B2i32(cX&1 == bV)|base.B2i32(e == bV) != 0 {
		d = c
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cY != 0 {
		d = c
		goto c
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+8))
	bW = 8491487
	if aG == bW {
		goto bn
	}
	if aG == 0 {
		goto bo
	}
	aH = aG
	aI = bW
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bX != cZ {
		goto bq
	}
	bY = 1
	if bX != 0 {
		aH = aH + bY
		aI = aI + bY
		goto bp
	}
	E = 1
x:
	if E == 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1121, 9055977, e, 0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = c
	goto c
r:
	goto bh
a0:
	B = B + 1
	goto aZ
s:
	cO = 0
	*(*uint8)(unsafe.Add(b, uint32(aD))) = uint8(cO)
	goto r
a1:
	g = f
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch bJ {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		goto br
	}
	g = g + 1
	goto D
br:
	bK = bJ
	az = g
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch bK & 255 {
	case 0:
		aD = g
		goto s
	default:
	case 9, 10, 13, 32:
		goto bt
	}
	g = az
	goto D
bt:
	bL = az + 1
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	bK = cM
	az = bL
	goto bs
a3:
	aB = aA
	aC = C
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aB & 255 {
	case 0:
		aD = h
		goto s
	default:
		bN = aB
		bO = aC
		goto a4
	case 9, 10, 13, 32:
	}
	bM = aC + 1
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	aB = cN
	aC = bM
	goto bu
bi:
	cQ = *(*int32)(unsafe.Add(b, uint32(bQ)+8))
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1019, 9054477, cQ, f)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto B
bj:
	D = 1
	goto w
bk:
	D = 0
	goto w
bm:
	D = 0
	goto w
bn:
	E = 1
	goto x
bo:
	E = 0
	goto x
bq:
	E = 0
	goto x
aR:
	b1 = 0
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1057, 9052855, b1, b1)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aS
aT:
	G = 1
	goto q
aU:
	G = 0
	goto q
aW:
	G = 0
	goto q
aO:
	if i == H {
		aM = j
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(j)+32)) = H
	goto aP
aC:
	b9 = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if b9 == 0 {
		goto bv
	}
	aN = b9
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = *(*int32)(unsafe.Add(b, uint32(aN)+32))
	if ca != 0 {
		aN = ca
		goto bw
	}
	*(*int32)(unsafe.Add(b, uint32(aN)+32)) = d
	goto aD
bv:
	*(*int32)(unsafe.Add(b, uint32(l2)+40)) = d
	m.StepsLeft = a
	return d
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, i, p, j, k, q, E, r, d, F, l, s, n, o, t int32
	var G, u, e, v, H, I, w, J, K, x, L, f, N, y, z, g int32
	var h, c, O, P, Q, A, B int32
	C = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if D != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	p = 8435714
	if i == p {
		goto f
	}
	if i == 0 {
		goto g
	}
	j = i
	k = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != E {
		goto i
	}
	r = 1
	if q != 0 {
		j = j + r
		k = k + r
		goto h
	}
	d = 1
c:
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = *(*int32)(unsafe.Add(b, uint32(F)+8))
	s = 8972078
	if l == s {
		goto j
	}
	if l == 0 {
		goto k
	}
	n = l
	o = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if t != G {
		goto m
	}
	u = 1
	if t != 0 {
		n = n + u
		o = o + u
		goto l
	}
	e = 1
d:
	if e != 0 {
		goto n
	}
b:
	v = 0
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1028, 9054906, v, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
n:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if I != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if K == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	f = Fn5742(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 2
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y == 0 {
		goto e
	}
	if l2 != 0 {
		goto s
	}
	z = 4
t:
	g = 0
	h = y
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn5742(m, l0, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	m.StepsLeft = a - 1
	P = Fn5785(m, l0, h, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto v
	}
	A = g
w:
	B = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if B != 0 {
		g = A
		h = B
		goto u
	}
e:
	m.StepsLeft = a
	return f
f:
	d = 1
	goto c
g:
	d = 0
	goto c
i:
	d = 0
	goto c
j:
	e = 1
	goto d
k:
	e = 0
	goto d
m:
	e = 0
	goto d
a:
	m.StepsLeft = a
	return 0
o:
	w = 0
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1029, 9054932, w, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	x = 0
	m.StepsLeft = a - 1
	Fn5737(m, l0, l1, 1027, 9039733, x, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return 0
s:
	z = 9
	goto t
v:
	if g == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = c
y:
	A = c
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = c
	goto y
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, aL, aM, S, aN, n, T, aO, d, aP, aQ, U, V, W, aR int32
	var aS, aT, aU, X, aV, Y, Z, aW, o, aa, ab, ac, ad, aX, aY, aZ int32
	var a0, a1, ae, a2, a3, a4, a5, a6, a7, a8, a9, A, ba, bb, af, k int32
	var bc, ag, bd, be, ah, l, bf, p, bg, c, bh, q, bi, bj, bk, bl int32
	var r, bm, ai, bn, B, s, bo, C, bp, bq, D, aj, br, ak, al, am int32
	var an, ao, ap, h, bs, bt, t, bu, aq, bv, bw, ar, bx, by, bz, bA int32
	var u, bB, i, as, bC, bD, E, bE, at, bF, bG, bH, F, au, bI, bJ int32
	var bK, bL, av, aw, bM, ax, ay, bN, G, az, H, I, aA, bO, aB, v int32
	var J, aC, K, L, aD, bP, aE, w, N, aF, O, P, aG, bQ, aH, x int32
	var bR, bS, Q, bT, bU, R, aI, bV, bW, y, aJ, aK, bX, bY, bZ, j int32
	var e, f, b0 int32
	g = 0
	z = -1
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		j = z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aL - 1000 {
	case 0, 1, 2, 3, 7:
		goto r
	case 4:
		at = 34
		goto k
	case 5, 9, 10, 11:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	default:
		e = g
		f = l2
	}
c:
	if l2 != 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5864(m, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b
	return 1717
b:
	m.StepsLeft = b
	return j
l:
	aJ = 1717
	aK = 0
	m.StepsLeft = b - 1
	Fn5872(m, d, aJ, ab, l0, 9007614, aa, y, aK, aK)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if y == 0 {
		j = aJ
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	bV = Fn5090(m, aI, 8994161)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	y = bV
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	e = g
	f = l2
	goto c
n:
	j = -1
	goto b
x:
	m.StepsLeft = b - 1
	Fn5864(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto n
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = 8663925
	if G == az {
		goto y
	}
	if G == 0 {
		goto z
	}
	H = G
	I = az
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aA != bO {
		goto B
	}
	aB = 1
	if aA != 0 {
		H = H + aB
		I = I + aB
		goto A
	}
	v = 1
f:
	if v != 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = 8740231
	if J == aC {
		goto D
	}
	if J == 0 {
		goto E
	}
	K = J
	L = aC
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aD != bP {
		goto G
	}
	aE = 1
	if aD != 0 {
		K = K + aE
		L = L + aE
		goto F
	}
	w = 1
g:
	if w != 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = 8680827
	if N == aF {
		goto I
	}
	if N == 0 {
		goto J
	}
	O = N
	P = aF
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG != bQ {
		goto L
	}
	aH = 1
	if aG != 0 {
		O = O + aH
		P = P + aH
		goto K
	}
	x = 1
h:
	if x != 0 {
		goto M
	}
	if l2 == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = 0
	m.StepsLeft = b - 1
	Fn5872(m, l2, 1717, bR, l1, 8753324, bS, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	bF = Fn6033(m, at)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = 0
	m.StepsLeft = b - 1
	au = Fn6042(m, bF, bH, l0+32, F, F, 1, F)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if au == 0 {
		e = g
		f = l2
		goto c
	}
	if au < 0 {
		goto N
	}
	if l2 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = av - 1000
	if uint32(aw) <= 11 {
		goto O
	}
	ax = 8539103
P:
	if av == 1004 {
		goto Q
	}
	ay = 8550986
R:
	m.StepsLeft = b - 1
	Fn5872(m, l2, 1717, bK, l1, 9007862, bL, ax, ay, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
s:
	at = 33
	goto k
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	bf = m.G0
	p = bf - 16
	m.G0 = p
	if ah == l {
		i = l
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		i = l
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	m.StepsLeft = b - 1
	q = Fn5076(m, ah)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bl = Fn24553(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	r = Fn5106(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	if r == 0 {
		u = l
		goto j
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	m.StepsLeft = b - 1
	Fn5107(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bo == 124 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ak = s
	al = br
U:
	if al == 0 {
		goto o
	}
	am = ak
V:
	an = 1450
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = 8484580
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	h = 0
	m.StepsLeft = b - 1
	bs = Fn5544(m, h, h, h, h, h, 14, an, 3, h, ap, ao, h, am-ao, 9047893, p)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 <= bs {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	t = 0
	m.StepsLeft = b - 1
	Fn5534(m, t, t, t, 14, t)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
o:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv != 0 {
		u = aq
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = 2
	m.StepsLeft = b - 1
	Fn5108(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != 0 {
		u = aq
		goto j
	}
	m.StepsLeft = b - 1
	bz = Fn5109(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	u = bz
j:
	m.StepsLeft = b - 1
	Fn5110(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	i = u
i:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	if i != 0 {
		goto W
	}
	as = 1756
X:
	if base.B2i32(l2 == 0)|i != 0 {
		e = as
		f = l2
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = 0
	m.StepsLeft = b - 1
	Fn5872(m, l2, 1756, bC, l1, 8591759, bD, E, E, E)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1756
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aM == 1 {
		n = l1
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if S != 0 {
		n = S
		goto p
	}
	m.StepsLeft = b - 1
	Fn5870(m, l2, 8458431, 8692136)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
p:
	if l2 == 0 {
		goto Y
	}
	d = l2
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = l0 + 32
	V = 1
	m.StepsLeft = b - 1
	W = Fn5871(m, d, aP, n, aQ, U, V, V, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if W != 0 {
		goto aa
	}
	if l2 == 0 {
		e = g
		f = d
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a5 != 0 {
		e = g
		f = d
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn5076(m, 9034392)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn5090(m, a6, 8757868)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn5090(m, a8, 9070996)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bb - 1 {
	case 0:
		goto ab
	case 1:
		af = 1818
		goto q
	default:
	}
ac:
	ag = 0
	if A == ag {
		j = ag
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
Y:
	m.StepsLeft = b - 1
	T = Fn5863(m, 8981276)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if T == 0 {
		j = z
		goto b
	}
	d = T
	goto Z
aa:
	if W < 0 {
		goto ad
	}
	if l2 == 0 {
		goto ae
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if ac == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aY = Fn5076(m, 8389528)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn5090(m, aY, ac)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn5090(m, a0, 8389356)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if o == 0 {
		aI = ae
		goto m
	}
	m.StepsLeft = b - 1
	a3 = Fn5090(m, ae, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = a3
	goto l
ad:
	if l2 == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aU - 1000
	if uint32(X) <= 11 {
		goto ag
	}
	Y = 8539103
ah:
	Z = 0
	m.StepsLeft = b - 1
	Fn5872(m, d, 3069, aS, 0, 8692224, aT, Y, Z, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto n
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[22])))
	Y = aV
	goto ah
ae:
	e = 1717
	f = d
	goto c
af:
	if o == 0 {
		goto ai
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn5872(m, d, 1717, ab, l0, 9007614, aa, o, ad, ad)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
ai:
	aI = 0
	goto m
q:
	k = 0
	m.StepsLeft = b - 1
	Fn5873(m, d, 2, af, k, k, A, 8458431, k, k, k)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto ac
ab:
	af = 3069
	goto q
S:
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = l
	goto i
T:
	C = s
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp != 0 {
		am = C
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 1
	m.StepsLeft = b - 1
	Fn5107(m, c, B)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == 124 {
		C = D
		goto aj
	}
	ak = D
	al = aj
	goto U
W:
	as = 0
	goto X
N:
	if l2 == 0 {
		j = z
		goto b
	}
	m.StepsLeft = b - 1
	Fn5870(m, l2, 8458431, 8668606)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
O:
	bM = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[22])))
	ax = bM
	goto P
Q:
	ay = 8550932
	goto R
y:
	v = 1
	goto f
z:
	v = 0
	goto f
B:
	v = 0
	goto f
C:
	R = 1
	goto e
D:
	w = 1
	goto g
E:
	w = 0
	goto g
G:
	w = 0
	goto g
H:
	R = 2
	goto e
I:
	x = 1
	goto h
J:
	x = 0
	goto h
L:
	x = 0
	goto h
M:
	R = 3
	goto e
v:
	m.StepsLeft = b
	return e
w:
	m.StepsLeft = b
	return e
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, eS, q, eT, ad, ae, af, eU, cn, eV, ag, z, co, cp, cq, ah int32
	var cr, cs, ai, aj, ct, cu, ak, al, cv, am, an, cw, ao, ap, cx, cy int32
	var cz, cA, cB, cC, cD, cE, eW, aq, cF, cG, ar, cH, as, at, cI, au int32
	var av, cJ, aw, ax, cK, cL, A, eX, eY, eZ, e0, e1, e2, B, e3, C int32
	var e4, d, e5, f, e6, e7, g, e8, e9, fa, cM, ay, fb, az, aA, D int32
	var cN, aB, r, E, F, s, aC, cO, cP, i, fc, G, cQ, fd, cR, fe int32
	var cS, ff, fg, fh, cT, fi, fj, fk, aD, aE, aF, fl, cU, fm, aG, H int32
	var cV, cW, cX, aH, cY, cZ, aI, aJ, c0, c1, aK, aL, c2, aM, aN, c3 int32
	var aO, aP, c4, c5, c6, c7, c8, c9, da, db, fn, aQ, dc, dd, aR, de int32
	var aS, aT, df, aU, aV, dg, aW, aX, dh, di, aY, aZ, a0, a1, fo, dj int32
	var fp, a2, I, dk, dl, dm, a3, dn, do, a4, a5, dp, dq, a6, a7, dr int32
	var a8, a9, ds, ba, bb, dt, du, dv, dw, dx, dy, dz, dA, fq, bc, dB int32
	var dC, bd, dD, be, bf, dE, bg, bh, dF, bi, bj, dG, dH, bk, c, fr int32
	var fs, dI, bl, dJ, ft, fu, bm, dK, fv, fw, dL, fx, dM, dN, bn, fy int32
	var J, h, j, k, K, t, e, L, N, O, u, P, dO, dP, dQ, fz int32
	var dR, bo, bp, bq, dS, dT, dU, br, bs, dV, bt, dW, dX, fA, fB, bu int32
	var dY, dZ, d0, d1, d2, bv, d3, fC, d4, d5, v, fD, fE, bw, l, w int32
	var x, bx, by, bz, y, bA, bB, d6, n, d7, bC, fF, d8, fG, bD, fH int32
	var d9, fI, Q, ea, fJ, fK, eb, fL, fM, bE, ec, R, ed, fN, fO, ee int32
	var fP, fQ, bF, ef, bG, bH, eg, S, eh, ei, bI, ej, bJ, bK, ek, bL int32
	var bM, el, bN, bO, em, en, eo, fR, ep, bP, fS, T, bQ, U, bR, eq int32
	var bS, er, fT, fU, bT, bU, es, bV, fV, fW, bW, fX, fY, et, eu, ev int32
	var fZ, ew, bX, f0, V, bY, W, bZ, ex, b0, ey, f1, f2, b1, b2, ez int32
	var b3, f3, f4, b4, f5, f6, eA, eB, X, f7, Y, b5, f8, eC, b6, eD int32
	var f9, ga, eE, gb, eF, b7, gc, Z, b8, aa, b9, eG, ca, eH, gd, ge int32
	var cb, cc, eI, cd, gf, gg, ce, gh, gi, eJ, eK, gj, gk, o, eL, gl int32
	var eM, cf, gm, ab, cg, ac, ch, eN, ci, eO, gn, gp, cj, ck, eP, cl int32
	var gq, gr, cm, gs, gt, eQ, eR int32
	_ = fx
	p = 0
	m.StepsLeft = b - 1
	Fn6447(m, l3)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if q == 0 {
		o = p
		goto c
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae - 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eU&4 != 0 {
		goto A
	}
	if ae == 0 {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(eW+af<<2)))
	cF = 0
	cG = 16
	ar = int32(uint32(aq) >> (uint(cG) % 32))
	if ar != 0 {
		goto C
	}
	cH = cF
D:
	if ar != 0 {
		goto E
	}
	as = aq
F:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto G
	}
	cI = 0
H:
	if at != 0 {
		goto I
	}
	au = as
J:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto K
	}
	cJ = 0
L:
	if av != 0 {
		goto M
	}
	aw = au
N:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto O
	}
	cK = 0
P:
	if ax != 0 {
		goto Q
	}
	cL = aw
R:
	A = af<<5 | base.B2i32(aq != cF) | cH | cI | cJ | cK + base.B2i32(1 < uint32(cL))
d:
	if A < 2 {
		o = p
		goto c
	}
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eX = Fn6922(m, q, A-1, -1, 0, l3)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		o = p
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eZ == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	e0 = Fn6939(m, l0, l1, q, l2, l3)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		o = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn6447(m, l3)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	e7 = m.G0
	g = e7 - 32
	m.G0 = g
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e8 <= 0 {
		goto T
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cM = fa & 1
U:
	if cM == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ay <= 0 {
		goto V
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = ay
	aA = 0
	D = ay << 5
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = az - 1
	aB = *(*int32)(unsafe.Add(a, uint32(fb+cN<<2)))
	if aB != 0 {
		goto X
	}
	i = aA
Y:
	if 1 < az {
		az = cN
		aA = i
		D = D - 32
		goto W
	}
	if i <= 0 {
		G = i
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(661 < fc)|base.B2i32(5 < uint32(i)) != 0 {
		goto e
	}
	G = i
f:
	cQ = -1
	*(*int32)(unsafe.Add(a, uint32(g+G<<2))) = cQ
	if G != cQ {
		goto Z
	}
e:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cR = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, cR, 8742889)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cS = 0
	m.StepsLeft = b - 1
	Fn11755(m, 3, 106, cS, cS)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cT = cR
aa:
	m.G0 = g + 32
	if cT == 0 {
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fi == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fj = Fn6516(m, f, l2)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = aE - 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fl&4 != 0 {
		goto ab
	}
	if aE == 0 {
		goto ac
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fn+aF<<2)))
	dc = 0
	dd = 16
	aR = int32(uint32(aQ) >> (uint(dd) % 32))
	if aR != 0 {
		goto ad
	}
	de = dc
ae:
	if aR != 0 {
		goto af
	}
	aS = aQ
ag:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto ah
	}
	df = 0
ai:
	if aT != 0 {
		goto aj
	}
	aU = aS
ak:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto al
	}
	dg = 0
am:
	if aV != 0 {
		goto an
	}
	aW = aU
ao:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto ap
	}
	dh = 0
aq:
	if aX != 0 {
		goto ar
	}
	di = aW
as:
	aY = aF<<5 | base.B2i32(aQ != dc) | de | df | dg | dh + base.B2i32(1 < uint32(di))
g:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = a0 - 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fo&4 != 0 {
		goto at
	}
	if a0 == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(fq+a1<<2)))
	dB = 0
	dC = 16
	bd = int32(uint32(bc) >> (uint(dC) % 32))
	if bd != 0 {
		goto av
	}
	dD = dB
aw:
	if bd != 0 {
		goto ax
	}
	be = bc
ay:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto az
	}
	dE = 0
aA:
	if bf != 0 {
		goto aB
	}
	bg = be
aC:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aD
	}
	dF = 0
aE:
	if bh != 0 {
		goto aF
	}
	bi = bg
aG:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto aH
	}
	dG = 0
aI:
	if bj != 0 {
		goto aJ
	}
	dH = bi
aK:
	bk = a1<<5 | base.B2i32(bc != dB) | dD | dE | dF | dG + base.B2i32(1 < uint32(dH))
h:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	fr = Fn6517(m, d, c)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c <= bl {
		goto i
	}
	dJ = (c - bl) << 2
	if dJ == 0 {
		goto i
	}
	base.MemoryFill(m, dI+bl<<2, int32(0), dJ)
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	m.StepsLeft = b - 1
	ft = Fn6517(m, B, c)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if c < 2 {
		goto j
	}
	dK = c<<2 - 4
	if dK == 0 {
		goto j
	}
	base.MemoryFill(m, bm+4, int32(0), dK)
j:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	m.StepsLeft = b - 1
	fv = Fn6517(m, C, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	fx = base.B2i32(c <= 0)
	if c <= 0 {
		goto k
	}
	dM = c << 2
	if dM == 0 {
		goto k
	}
	base.MemoryFill(m, dL, int32(0), dM)
k:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	dN = 1
	bn = c - dN
	fy = *(*int32)(unsafe.Add(a, uint32(f)))
	J = aY
	h = dI
	j = bm
	k = bk
	K = dL
	t = d
	e = B
	L = f
	N = fy
	O = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto m
	}
	u = J
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P&1 == 0 {
		goto aM
	}
	if 32 < u {
		v = u
		goto aN
	}
	d4 = u
	d5 = P
aO:
	switch d5 {
	case 0:
		goto b
	case 1:
		goto aP
	default:
		v = d4
	}
aN:
	if k <= v {
		goto aQ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(t)))
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = k
	l = N
	w = K
	x = fE
	bx = L
	by = O
	bz = t
	y = fD
	bA = e
	bB = v
aR:
	if c <= 0 {
		goto n
	}
	if bn == 0 {
		goto aS
	}
	d6 = 0
	n = d6
	d7 = d6
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = l + n
	fF = *(*int32)(unsafe.Add(a, uint32(bC)))
	d8 = n + y
	fG = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fF ^ fG
	bD = n + w
	fH = *(*int32)(unsafe.Add(a, uint32(bD)))
	d9 = n + x
	fI = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fH ^ fI
	Q = 4
	ea = bC + Q
	fJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	fK = *(*int32)(unsafe.Add(a, uint32(d8+Q)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = fJ ^ fK
	eb = bD + Q
	fL = *(*int32)(unsafe.Add(a, uint32(eb)))
	fM = *(*int32)(unsafe.Add(a, uint32(d9+Q)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = fL ^ fM
	bE = d7 + 2
	if c&2147483646 != bE {
		n = n + 8
		d7 = bE
		goto aT
	}
	if c&dN == 0 {
		goto n
	}
	ec = bE
aU:
	R = ec << 2
	ed = l + R
	fN = *(*int32)(unsafe.Add(a, uint32(ed)))
	fO = *(*int32)(unsafe.Add(a, uint32(R+y)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = fN ^ fO
	ee = w + R
	fP = *(*int32)(unsafe.Add(a, uint32(ee)))
	fQ = *(*int32)(unsafe.Add(a, uint32(R+x)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = fP ^ fQ
n:
	if v != k {
		J = bw
		h = l
		j = w
		k = bB
		K = x
		t = bx
		e = by
		L = bz
		N = y
		O = bA
		goto l
	}
	bF = base.I32_div_s(bw-1, int32(32))
	ef = (bF ^ -1) << 5
	bG = l + bF<<2
	bH = bF
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = ef + 32
	S = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 0 {
		goto aW
	}
	if S == 0 {
		ef = eg
		bG = bG - 4
		bH = bH - 1
		goto aV
	}
aW:
	eh = 0
	ei = 16
	bI = int32(uint32(S) >> (uint(ei) % 32))
	if bI != 0 {
		goto aX
	}
	ej = eh
aY:
	if bI != 0 {
		goto aZ
	}
	bJ = S
a0:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto a1
	}
	ek = 0
a2:
	if bK != 0 {
		goto a3
	}
	bL = bJ
a4:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto a5
	}
	el = 0
a6:
	if bM != 0 {
		goto a7
	}
	bN = bL
a8:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto a9
	}
	em = 0
ba:
	if bO != 0 {
		goto bb
	}
	en = bN
bc:
	J = base.B2i32(S != eh) | ej | ek | el | em + base.B2i32(1 < uint32(en)) - eg
	h = l
	j = w
	k = bB
	K = x
	t = bx
	e = by
	L = bz
	N = y
	O = bA
	goto l
a:
	m.StepsLeft = b
	return 0
c:
	if l3 != 0 {
		goto bd
	}
o:
	m.StepsLeft = b
	return o
A:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cn {
		goto be
	}
	cD = ad
bf:
	if ae != 0 {
		goto bg
	}
	cE = 0
bh:
	A = cE
	goto d
be:
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = eV
	z = af
	co = ad
	cp = cn
	cq = ad
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto bj
	}
	ah = -1
bk:
	cr = 0
	cs = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(cs) % 32))
	if aj != 0 {
		goto bl
	}
	ct = cr
bm:
	cu = 0
	if aj != 0 {
		goto bn
	}
	ak = ai
bo:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto bp
	}
	cv = cu
bq:
	if al != 0 {
		goto br
	}
	am = ak
bs:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto bt
	}
	cw = 0
bu:
	if an != 0 {
		goto bv
	}
	ao = am
bw:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bx
	}
	cx = 0
by:
	if ap != 0 {
		goto bz
	}
	cy = ao
bA:
	if z != 0 {
		goto bB
	}
	cz = ct | base.B2i32(ai != cu) | cv | cw | cx + base.B2i32(1 < uint32(cy))
bC:
	cA = (ah^-1)&32 + co + cz
	cB = 1
	cC = cp - cB
	if cC != 0 {
		ag = ag + 4
		z = z - cB
		co = cA
		cp = cC
		cq = ah
		goto bi
	}
	cD = cA
	goto bf
bj:
	ah = cq
	goto bk
bl:
	ct = cs
	goto bm
bn:
	ak = aj
	goto bo
bp:
	cv = 8
	goto bq
br:
	am = al
	goto bs
bt:
	cw = 4
	goto bu
bv:
	ao = an
	goto bw
bx:
	cx = 2
	goto by
bz:
	cy = ap
	goto bA
bB:
	cz = cr
	goto bC
bg:
	cE = cD
	goto bh
B:
	A = 0
	goto d
C:
	cH = cG
	goto D
E:
	as = ar
	goto F
G:
	cI = 8
	goto H
I:
	au = at
	goto J
K:
	cJ = 4
	goto L
M:
	aw = av
	goto N
O:
	cK = 2
	goto P
Q:
	cL = ax
	goto R
aP:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < X {
		goto bD
	}
	eD = X
bE:
	if eD == 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	f9 = Fn6516(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if l3 != 0 {
		goto bH
	}
p:
	if f9 == 0 {
		o = p
		goto c
	}
	m.StepsLeft = b - 1
	gj = Fn6939(m, l0, l0, q, l2, l3)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	o = base.B2i32(gj != 0)
	goto c
b:
	if l3 != 0 {
		goto bI
	}
q:
	if l3 != 0 {
		goto bJ
	}
r:
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	fg = Fn6935(m, d, l0, g)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cT = fg
	goto aa
T:
	cM = 0
	goto U
V:
	G = 0
	goto f
X:
	r = aA
	E = -2147483648
	F = 32
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&aB != 0 {
		goto bL
	}
	s = r
bM:
	if int32(uint32(E)>>1)&aB != 0 {
		goto bN
	}
	aC = s
bO:
	cO = 2
	cP = F - cO
	if cP != 0 {
		r = aC
		E = int32(uint32(E) >> (uint(cO) % 32))
		F = cP
		goto bK
	}
	i = aC
	goto Y
bL:
	if r <= 5 {
		goto bP
	}
bQ:
	s = r + 1
	goto bM
bP:
	*(*int32)(unsafe.Add(a, uint32(g+r<<2))) = D + F - 33
	goto bQ
bN:
	if s <= 5 {
		goto bR
	}
bS:
	aC = s + 1
	goto bO
bR:
	*(*int32)(unsafe.Add(a, uint32(g+s<<2))) = D + F - 34
	goto bS
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cU {
		goto bT
	}
	da = aD
bU:
	if aE != 0 {
		goto bV
	}
	db = 0
bW:
	aY = db
	goto g
bT:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = fm
	H = aF
	cV = aD
	cW = cU
	cX = aD
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto bY
	}
	aH = -1
bZ:
	cY = 0
	cZ = 16
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = int32(uint32(aI) >> (uint(cZ) % 32))
	if aJ != 0 {
		goto b0
	}
	c0 = cY
b1:
	c1 = 0
	if aJ != 0 {
		goto b2
	}
	aK = aI
b3:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		goto b4
	}
	c2 = c1
b5:
	if aL != 0 {
		goto b6
	}
	aM = aK
b7:
	aN = int32(uint32(aM) >> 4)
	if aN != 0 {
		goto b8
	}
	c3 = 0
b9:
	if aN != 0 {
		goto ca
	}
	aO = aM
cb:
	aP = int32(uint32(aO) >> 2)
	if aP != 0 {
		goto cc
	}
	c4 = 0
cd:
	if aP != 0 {
		goto ce
	}
	c5 = aO
cf:
	if H != 0 {
		goto cg
	}
	c6 = c0 | base.B2i32(aI != c1) | c2 | c3 | c4 + base.B2i32(1 < uint32(c5))
ch:
	c7 = (aH^-1)&32 + cV + c6
	c8 = 1
	c9 = cW - c8
	if c9 != 0 {
		aG = aG + 4
		H = H - c8
		cV = c7
		cW = c9
		cX = aH
		goto bX
	}
	da = c7
	goto bU
bY:
	aH = cX
	goto bZ
b0:
	c0 = cZ
	goto b1
b2:
	aK = aJ
	goto b3
b4:
	c2 = 8
	goto b5
b6:
	aM = aL
	goto b7
b8:
	c3 = 4
	goto b9
ca:
	aO = aN
	goto cb
cc:
	c4 = 2
	goto cd
ce:
	c5 = aP
	goto cf
cg:
	c6 = cY
	goto ch
bV:
	db = da
	goto bW
ac:
	aY = 0
	goto g
ad:
	de = dd
	goto ae
af:
	aS = aR
	goto ag
ah:
	df = 8
	goto ai
aj:
	aU = aT
	goto ak
al:
	dg = 4
	goto am
an:
	aW = aV
	goto ao
ap:
	dh = 2
	goto aq
ar:
	di = aX
	goto as
at:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < dj {
		goto ci
	}
	dz = aZ
cj:
	if a0 != 0 {
		goto ck
	}
	dA = 0
cl:
	bk = dA
	goto h
ci:
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = fp
	I = a1
	dk = aZ
	dl = dj
	dm = aZ
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto cn
	}
	a3 = -1
co:
	dn = 0
	do = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(do) % 32))
	if a5 != 0 {
		goto cp
	}
	dp = dn
cq:
	dq = 0
	if a5 != 0 {
		goto cr
	}
	a6 = a4
cs:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto ct
	}
	dr = dq
cu:
	if a7 != 0 {
		goto cv
	}
	a8 = a6
cw:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto cx
	}
	ds = 0
cy:
	if a9 != 0 {
		goto cz
	}
	ba = a8
cA:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto cB
	}
	dt = 0
cC:
	if bb != 0 {
		goto cD
	}
	du = ba
cE:
	if I != 0 {
		goto cF
	}
	dv = dp | base.B2i32(a4 != dq) | dr | ds | dt + base.B2i32(1 < uint32(du))
cG:
	dw = (a3^-1)&32 + dk + dv
	dx = 1
	dy = dl - dx
	if dy != 0 {
		a2 = a2 + 4
		I = I - dx
		dk = dw
		dl = dy
		dm = a3
		goto cm
	}
	dz = dw
	goto cj
cn:
	a3 = dm
	goto co
cp:
	dp = do
	goto cq
cr:
	a6 = a5
	goto cs
ct:
	dr = 8
	goto cu
cv:
	a8 = a7
	goto cw
cx:
	ds = 4
	goto cy
cz:
	ba = a9
	goto cA
cB:
	dt = 2
	goto cC
cD:
	du = bb
	goto cE
cF:
	dv = dn
	goto cG
ck:
	dA = dz
	goto cl
au:
	bk = 0
	goto h
av:
	dD = dC
	goto aw
ax:
	be = bd
	goto ay
az:
	dE = 8
	goto aA
aB:
	bg = bf
	goto aC
aD:
	dF = 4
	goto aE
aF:
	bi = bh
	goto aG
aH:
	dG = 2
	goto aI
aJ:
	dH = bj
	goto aK
m:
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	d4 = 0
	d5 = fC
	goto aO
aM:
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	dP = 0 - dO&1
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	fz = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = dP&fz ^ dO
	if 2 <= c {
		goto cH
	}
	dZ = dR
	d0 = P
	d1 = 0
cI:
	d2 = d1 << 2
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(h+d2))) = int32(uint32(d0) >> (uint(bv) % 32))
	*(*int32)(unsafe.Add(a, uint32(d2+j))) = int32(uint32(dZ) >> (uint(bv) % 32))
	d3 = u - bv
	if d3 != 0 {
		u = d3
		goto aL
	}
	goto m
cH:
	bo = j
	bp = h
	bq = dQ + 4
	dS = dR
	dT = P
	dU = bn
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = 4
	dV = bp + bs
	bt = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = 31
	*(*int32)(unsafe.Add(a, uint32(bp))) = int32(uint32(dT)>>(uint(br)%32)) | bt<<(uint(dW)%32)
	dX = bo + bs
	fA = *(*int32)(unsafe.Add(a, uint32(dX)))
	fB = *(*int32)(unsafe.Add(a, uint32(bq)))
	bu = fA ^ fB&dP
	*(*int32)(unsafe.Add(a, uint32(bo))) = bu<<(uint(dW)%32) | int32(uint32(dS)>>(uint(br)%32))
	dY = dU - br
	if dY != 0 {
		bo = dX
		bp = dV
		bq = bq + bs
		dS = bu
		dT = bt
		dU = dY
		goto cJ
	}
	dZ = bu
	d0 = bt
	d1 = bn
	goto cI
aQ:
	bw = v
	l = h
	w = j
	x = K
	bx = t
	by = e
	bz = L
	y = N
	bA = O
	bB = k
	goto aR
aS:
	ec = 0
	goto aU
aX:
	ej = ei
	goto aY
aZ:
	bJ = bI
	goto a0
a1:
	ek = 8
	goto a2
a3:
	bL = bK
	goto a4
a5:
	el = 4
	goto a6
a7:
	bN = bM
	goto a8
a9:
	em = 2
	goto ba
bb:
	en = bO
	goto bc
bI:
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eo != 0 {
		goto cK
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ep = fR - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ep
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	T = *(*int32)(unsafe.Add(a, uint32(fS+ep<<2)))
	if uint32(bP) <= uint32(T) {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	U = bP - T
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bQ - U
	bR = 1
	eq = (bQ - bR) & 15
	if U&bR == 0 {
		bT = U
		bU = eq
		goto t
	}
	bS = 1
	er = U - bS
	if bQ&15 != bS {
		bT = er
		bU = eq - bS
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fU
	bT = er
	bU = 15
t:
	if bP == T+bR {
		goto s
	}
	es = bT
	bV = bU
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == 0 {
		goto cM
	}
	bW = bV - 1
cN:
	if bW != 0 {
		goto cO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fY
	et = 15
cP:
	eu = es - 2
	if eu != 0 {
		es = eu
		bV = et
		goto cL
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = T
	goto q
cK:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eo - 1
	goto q
cM:
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fW
	bW = 15
	goto cN
cO:
	et = bW - 1
	goto cP
bJ:
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if ev != 0 {
		goto cQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ew = fZ - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ew
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f0+ew<<2)))
	if uint32(bX) <= uint32(V) {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	W = bX - V
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bY - W
	bZ = 1
	ex = (bY - bZ) & 15
	if W&bZ == 0 {
		b1 = W
		b2 = ex
		goto v
	}
	b0 = 1
	ey = W - b0
	if bY&15 != b0 {
		b1 = ey
		b2 = ex - b0
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f2
	b1 = ey
	b2 = 15
v:
	if bX == V+bZ {
		goto u
	}
	ez = b1
	b3 = b2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		goto cS
	}
	b4 = b3 - 1
cT:
	if b4 != 0 {
		goto cU
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f6
	eA = 15
cV:
	eB = ez - 2
	if eB != 0 {
		ez = eB
		b3 = eA
		goto cR
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = V
	goto r
cQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = ev - 1
	goto r
cS:
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f4
	b4 = 15
	goto cT
cU:
	eA = b4 - 1
	goto cV
bD:
	f7 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	b5 = f7 + X<<2 - 4
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if f8 != 0 {
		b6 = Y
		goto cX
	}
	eC = 1
	if eC < Y {
		Y = Y - eC
		b5 = b5 - 4
		goto cW
	}
	b6 = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b6
	eD = b6
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto bG
bH:
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eE != 0 {
		goto cY
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eF = gb - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eF
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(gc+eF<<2)))
	if uint32(b7) <= uint32(Z) {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aa = b7 - Z
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = b8 - aa
	b9 = 1
	eG = (b8 - b9) & 15
	if aa&b9 == 0 {
		cb = aa
		cc = eG
		goto x
	}
	ca = 1
	eH = aa - ca
	if b8&15 != ca {
		cb = eH
		cc = eG - ca
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ge
	cb = eH
	cc = 15
x:
	if b7 == Z+b9 {
		goto w
	}
	eI = cb
	cd = cc
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto c0
	}
	ce = cd - 1
c1:
	if ce != 0 {
		goto c2
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gi
	eJ = 15
c3:
	eK = eI - 2
	if eK != 0 {
		eI = eK
		cd = eJ
		goto cZ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = Z
	goto p
cY:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eE - 1
	goto p
c0:
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gg
	ce = 15
	goto c1
c2:
	eJ = ce - 1
	goto c3
bd:
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eL != 0 {
		goto c4
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eM = gl - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eM
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(gm+eM<<2)))
	if uint32(cf) <= uint32(ab) {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ac = cf - ab
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cg - ac
	ch = 1
	eN = (cg - ch) & 15
	if ac&ch == 0 {
		cj = ac
		ck = eN
		goto z
	}
	ci = 1
	eO = ac - ci
	if cg&15 != ci {
		cj = eO
		ck = eN - ci
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gp
	cj = eO
	ck = 15
z:
	if cf == ab+ch {
		goto y
	}
	eP = cj
	cl = ck
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl == 0 {
		goto c6
	}
	cm = cl - 1
c7:
	if cm != 0 {
		goto c8
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gt
	eQ = 15
c9:
	eR = eP - 2
	if eR != 0 {
		eP = eR
		cl = eQ
		goto c5
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = ab
	goto o
c4:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eL - 1
	goto o
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gr
	cm = 15
	goto c7
c8:
	eQ = cm - 1
	goto c9
}
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bi, e, ab, j, ac, bj, ad, k, q, c, bk, r, l, bl, bm int32
	var ae, s, af, bn, bo, bp, bq, ag, B, br, ah, C, ai, aj, t, bs int32
	var bt, bu, ak, bv, bw, bx, al, by, D, bz, bA, bB, am, bC, bD, bE int32
	var an, bF, bG, bH, bI, E, bJ, bK, ao, bL, F, bM, bN, ap, bO, bP int32
	var aq, ar, as, u, at, G, H, bQ, bR, au, bS, av, I, aw, v, ax int32
	var bT, J, bU, bV, ay, bW, az, K, aA, w, aB, bX, L, bY, bZ, aC int32
	var b0, aD, N, aE, x, aF, b1, O, b2, b3, aG, b4, aH, aI, aJ, b5 int32
	var aK, aL, g, h, d, i, b6, b7, aM, b8, aN, aO, P, y, Q, R int32
	var aP, aQ, S, aR, aS, aT, aU, aV, aW, b9, aX, aY, T, z, U, V int32
	var aZ, a0, W, a1, a2, a3, a4, a5, a6, ca, cb, cc, cd, a7, a8, X int32
	var A, Y, Z, a9, ba, aa, bb, bc, bd, be, bf, bg, ce, cf, cg, bh int32
	var ch, n, o, f int32
	p = 0
	bi = m.G0
	e = bi - 16
	m.G0 = e
	if l0 == p {
		goto b
	}
	ab = 0
	if l1 <= ab {
		k = l1
		q = p
		c = ab
		goto h
	}
	j = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l0 + j
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bj == 58 {
		goto l
	}
	ad = j + 1
	if l1 != ad {
		j = ad
		goto k
	}
	k = l1
	q = p
	c = 0
h:
	if k == -1 {
		goto m
	}
	r = k
n:
	l = -588
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if bl == r {
		goto p
	}
q:
	aj = l + 12
	if aj != 0 {
		l = aj
		goto o
	}
r:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8810548)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 194, 8515696, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	f = -1
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
f:
	f = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	goto f
l:
	k = j
	q = j ^ -1 + l1
	c = ac + 1
	goto h
m:
	m.StepsLeft = b - 1
	bk = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	r = bk
	goto n
s:
	if t&65536 == 0 {
		goto t
	}
	switch t - 65537 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto f
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	}
B:
	t = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	if t != -1 {
		goto s
	}
	goto r
p:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	ae = 0
	if r == ae {
		goto C
	}
	s = ae
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = bm + s
	bn = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	m.StepsLeft = b - 1
	bo = Fn6296(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(a, uint32(l0+s))))
	m.StepsLeft = b - 1
	bq = Fn6296(m, bp)
	a = m.M
	b = m.StepsLeft
	ag = bo - bq
	if ag != 0 {
		C = ag
		goto i
	}
	B = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if br == B {
		C = B
		goto i
	}
	ah = s + 1
	if uint32(ah) < uint32(r) {
		s = ah
		goto D
	}
	C = B
i:
	ai = C
E:
	if ai == 0 {
		goto B
	}
	goto q
C:
	ai = 0
	goto E
a:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = t
	ak = 0
	if c != 0 {
		f = ak
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	if bv == 0 {
		f = ak
		goto c
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8810548)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 189, al, al)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
A:
	if c == 0 {
		goto F
	}
	aN = 8876143
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO == 0 {
		goto G
	}
	P = c + 1
	y = aN
	Q = 4
	R = aO
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(Q == aP)|(base.B2i32(R != aQ)|base.B2i32(aQ == aP)) != 0 {
		aT = y
		aU = R
		goto I
	}
	S = 1
	aR = y + S
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != 0 {
		P = P + S
		y = aR
		Q = Q - S
		R = aS
		goto H
	}
	aT = aR
	aU = 0
I:
	aV = aT
	aW = aU
J:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW-b9 == 0 {
		goto K
	}
	aX = 8930026
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto L
	}
	T = c + 1
	z = aX
	U = 3
	V = aY
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(U == aZ)|(base.B2i32(V != a0)|base.B2i32(a0 == aZ)) != 0 {
		a3 = z
		a4 = V
		goto N
	}
	W = 1
	a1 = z + W
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a2 != 0 {
		T = T + W
		z = a1
		U = U - W
		V = a2
		goto M
	}
	a3 = a1
	a4 = 0
N:
	a5 = a3
	a6 = a4
O:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6-ca == 0 {
		goto P
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cb != 72 {
		goto g
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cc != 69 {
		goto g
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cd != 88 {
		goto g
	}
	n = l2
	o = 3
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	n = d
	o = i
	goto e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if O == 20 {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = O + 1
	aI = 20
	aJ = l2 + O*aI + aI
	if aH == -1 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	aK = b5
	aL = aH
S:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	g = 0
	h = aK
	d = aJ
	i = 0
	goto d
w:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if L == 20 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = L + N
	aE = 20
	x = l2 + L*aE + aE
	aF = 0
	if aD == -1 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	g = aF
	h = b1
	d = x
	i = N
	goto d
z:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if J == 20 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = J + K
	aA = 20
	w = l2 + J*aA + aA
	aB = 0
	if az == -1 {
		goto W
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	g = K
	h = bX
	d = w
	i = aB
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if H == 20 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = H + I
	aw = 20
	v = l2 + H*aw + aw
	ax = 0
	if av == -1 {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	g = I
	h = bT
	d = v
	i = ax
	goto d
v:
	an = -1
	m.StepsLeft = b - 1
	bF = Fn7447(m, c, q, e+12, e+8)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		f = an
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != -1 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if F == 20 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = F + 1
	if E != -1 {
		goto ab
	}
	aq = bH
	ar = bI
ac:
	as = 20
	u = l2 + F*as + as
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	at = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	G = at
j:
	if G != 0 {
		goto f
	}
	f = an
	goto c
u:
	D = -1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz != D {
		goto ad
	}
	m.StepsLeft = b - 1
	bD = Fn7447(m, c, q, l2, l2+4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto f
	}
	f = D
	goto c
ad:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8810548)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 181, am, am)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = D
	goto c
Z:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8559499)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 179, ao, ao)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	G = 0
	goto j
aa:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8559499)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 174, ap, ap)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	G = 0
	goto j
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	aq = E
	ar = bP
	goto ac
X:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8559499)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 174, au, au)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(v))) = 16
	g = I
	h = 0
	d = v
	i = ax
	goto d
V:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8559499)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 174, ay, ay)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(w))) = 17
	g = K
	h = 0
	d = w
	i = aB
	goto d
T:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8559499)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 174, aC, aC)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = 3
	g = aF
	h = 0
	d = x
	i = N
	goto d
Q:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8559499)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 174, aG, aG)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
R:
	aK = 0
	aL = 4
	goto S
F:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8810548)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 160, aM, aM)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
G:
	aV = aN
	aW = 0
	goto J
K:
	n = l2
	o = 1
	goto e
L:
	a5 = aX
	a6 = 0
	goto O
P:
	n = l2
	o = 2
	goto e
g:
	a7 = 8829205
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 == 0 {
		goto ae
	}
	X = c + 1
	A = a7
	Y = 6
	Z = a8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(Y == a9)|(base.B2i32(Z != ba)|base.B2i32(ba == a9)) != 0 {
		bd = A
		be = Z
		goto ag
	}
	aa = 1
	bb = A + aa
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bc != 0 {
		X = X + aa
		A = bb
		Y = Y - aa
		Z = bc
		goto af
	}
	bd = bb
	be = 0
ag:
	bf = bd
	bg = be
ah:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if bg-ce == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8810548)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bh = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 160, bh, bh)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
ae:
	bf = a7
	bg = 0
	goto ah
ai:
	n = l2
	o = 4
	goto e
}
func Fn8944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	s := m.StepsLeft
	a := m.M
	var Z, O, g, t, u, aa, P, ab, Q, ac, R, ad, S, T, e, o int32
	var p, q, r, N, ae, v, w, af, x, b, ag, y, ah, z, ai, h int32
	var aj, ak, al, am, an, i, ao, ap, aq, ar, as, j, at, au, av, aw int32
	var ax, k, ay, A, B, az, C, c, aA, D, aB, E, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, U, aN, aO, aP, aQ, aR, F, aS, G int32
	var H, aT, I, d, aU, J, K, aV, l, L, aW, f, V, n, aX, aY int32
	var aZ, a0, a1, W, a2, a3, a4, a5, a6, X, a7, a8, a9, ba, bb, Y int32
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 16711935
	t = 8
	u = 24
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	S = 1
	T = ad >> (uint(S) % 32)
	e = l2
	o = ac ^ (base.I32_rotr(R&g, t) | base.I32_rotr(R, u)&g)
	p = Z ^ (base.I32_rotr(O&g, t) | base.I32_rotr(O, u)&g)
	q = aa ^ (base.I32_rotr(P&g, t) | base.I32_rotr(P, u)&g)
	r = ab ^ (base.I32_rotr(Q&g, t) | base.I32_rotr(Q, u)&g)
	N = T - S
	for {
		s--
		if s < 0 {
			s = base.StepsOut(m, s)
		}
		ae = *(*int32)(unsafe.Add(a, uint32(e+28)))
		v = 255
		w = 2
		af = *(*int32)(unsafe.Add(a, uint32(q&v<<(uint(w)%32))+uint32(_consts[26])))
		x = 6
		b = 1020
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(x)%32))&b)+uint32(_consts[27])))
		y = 14
		ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(y)%32))&b)+uint32(_consts[28])))
		z = 22
		ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(z)%32))&b)+uint32(_consts[29])))
		h = ae ^ (af ^ (ag ^ (ah ^ ai)))
		aj = *(*int32)(unsafe.Add(a, uint32(e+24)))
		ak = *(*int32)(unsafe.Add(a, uint32(r&v<<(uint(w)%32))+uint32(_consts[26])))
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(x)%32))&b)+uint32(_consts[27])))
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(y)%32))&b)+uint32(_consts[28])))
		an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(z)%32))&b)+uint32(_consts[29])))
		i = aj ^ (ak ^ (al ^ (am ^ an)))
		ao = *(*int32)(unsafe.Add(a, uint32(e+20)))
		ap = *(*int32)(unsafe.Add(a, uint32(o&v<<(uint(w)%32))+uint32(_consts[26])))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(x)%32))&b)+uint32(_consts[27])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(y)%32))&b)+uint32(_consts[28])))
		as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(z)%32))&b)+uint32(_consts[29])))
		j = ao ^ (ap ^ (aq ^ (ar ^ as)))
		at = *(*int32)(unsafe.Add(a, uint32(e+16)))
		au = *(*int32)(unsafe.Add(a, uint32(p&v<<(uint(w)%32))+uint32(_consts[26])))
		av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(x)%32))&b)+uint32(_consts[27])))
		aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(y)%32))&b)+uint32(_consts[28])))
		ax = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(z)%32))&b)+uint32(_consts[29])))
		k = at ^ (au ^ (av ^ (aw ^ ax)))
		if N != 0 {
			ay = *(*int32)(unsafe.Add(a, uint32(e+44)))
			A = 255
			B = 2
			az = *(*int32)(unsafe.Add(a, uint32(i&A<<(uint(B)%32))+uint32(_consts[26])))
			C = 6
			c = 1020
			aA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(C)%32))&c)+uint32(_consts[27])))
			D = 14
			aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(D)%32))&c)+uint32(_consts[28])))
			E = 22
			aC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(E)%32))&c)+uint32(_consts[29])))
			aD = *(*int32)(unsafe.Add(a, uint32(e+40)))
			aE = *(*int32)(unsafe.Add(a, uint32(j&A<<(uint(B)%32))+uint32(_consts[26])))
			aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(C)%32))&c)+uint32(_consts[27])))
			aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(D)%32))&c)+uint32(_consts[28])))
			aH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(E)%32))&c)+uint32(_consts[29])))
			aI = *(*int32)(unsafe.Add(a, uint32(e+36)))
			aJ = *(*int32)(unsafe.Add(a, uint32(k&A<<(uint(B)%32))+uint32(_consts[26])))
			aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(C)%32))&c)+uint32(_consts[27])))
			aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(D)%32))&c)+uint32(_consts[28])))
			aM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(E)%32))&c)+uint32(_consts[29])))
			U = e + 32
			aN = *(*int32)(unsafe.Add(a, uint32(U)))
			aO = *(*int32)(unsafe.Add(a, uint32(h&A<<(uint(B)%32))+uint32(_consts[26])))
			aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(C)%32))&c)+uint32(_consts[27])))
			aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(D)%32))&c)+uint32(_consts[28])))
			aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(E)%32))&c)+uint32(_consts[29])))
			e = U
			o = aN ^ (aO ^ (aP ^ (aQ ^ aR)))
			p = ay ^ (az ^ (aA ^ (aB ^ aC)))
			q = aD ^ (aE ^ (aF ^ (aG ^ aH)))
			r = aI ^ (aJ ^ (aK ^ (aL ^ aM)))
			N = N - 1
			continue
		}
		break
		break
	}
	F = l2 + T<<5
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 255
	H = 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h&G<<(uint(H)%32))+uint32(_consts[28]))))
	I = 14
	d = 1020
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(I)%32))&d)+uint32(_consts[30]))))
	J = 16
	K = 22
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(K)%32))&d)+uint32(_consts[31]))))
	l = 24
	L = 6
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(L)%32))&d)+uint32(_consts[32]))))
	f = 8
	V = aS ^ (aT | (aU<<(uint(J)%32) | aV<<(uint(l)%32) | aW<<(uint(f)%32)))
	n = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(V&n, f) | base.I32_rotr(V, l)&n
	aX = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k&G<<(uint(H)%32))+uint32(_consts[28]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(I)%32))&d)+uint32(_consts[30]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(K)%32))&d)+uint32(_consts[31]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(L)%32))&d)+uint32(_consts[32]))))
	W = aX ^ (aY | (aZ<<(uint(J)%32) | a0<<(uint(l)%32) | a1<<(uint(f)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(W&n, f) | base.I32_rotr(W, l)&n
	a2 = *(*int32)(unsafe.Add(a, uint32(F+f)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j&G<<(uint(H)%32))+uint32(_consts[28]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(I)%32))&d)+uint32(_consts[30]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(K)%32))&d)+uint32(_consts[31]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(L)%32))&d)+uint32(_consts[32]))))
	X = a2 ^ (a3 | (a4<<(uint(J)%32) | a5<<(uint(l)%32) | a6<<(uint(f)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.I32_rotr(X&n, f) | base.I32_rotr(X, l)&n
	a7 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i&G<<(uint(H)%32))+uint32(_consts[28]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(I)%32))&d)+uint32(_consts[30]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(K)%32))&d)+uint32(_consts[31]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(L)%32))&d)+uint32(_consts[32]))))
	Y = a7 ^ (a8 | (a9<<(uint(J)%32) | ba<<(uint(l)%32) | bb<<(uint(f)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_rotr(Y&n, f) | base.I32_rotr(Y, l)&n
	m.StepsLeft = s
	return
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, f, r, G, c, H, ah, I, d, J, bc, bd, be, bf, ai, bg int32
	var bh, bi, aj, bj, bk, bl, ak, bm, bn, bo, al, bp, bq, br, am, bs int32
	var bt, bu, an, bv, bw, bx, ao, by, bz, bA, ap, bB, bC, bD, aq, bE int32
	var bF, bG, ar, bH, bI, bJ, as, bK, bL, bM, at, bN, bO, bP, au, bQ int32
	var bR, bS, av, bT, bU, bV, aw, ax, bW, bX, bY, K, ay, L, N, s int32
	var O, h, P, az, Q, o, R, bZ, b0, b1, aA, b2, b3, aB, b4, b5 int32
	var aC, b6, b7, S, aD, T, U, V, W, X, t, u, Y, aE, b8, j int32
	var aF, v, b9, aG, aH, aI, ca, aJ, cb, cc, w, cd, aK, ce, cf, cg int32
	var aL, Z, aM, aN, aa, i, k, aO, ch, ci, cj, ck, aP, cl, cm, cn int32
	var aQ, co, cp, cq, aR, cr, cs, ct, ab, aS, aT, ac, x, y, p, g int32
	var l, e, cu, n, aU, cv, aV, ad, cw, aW, cx, cy, z, cz, aX, cA int32
	var cB, cC, A, aY, q, aZ, cD, a0, cE, cF, cG, B, a1, a2, C, cH int32
	var a3, a4, a5, D, ae, a6, af, E, F, cI, a7, cJ, a8, cK, a9, cL int32
	var ag, ba int32
	var cM, cN int64
	bb = m.G0
	f = bb - 16
	m.G0 = f
	if l2 == 0 {
		goto c
	}
	if l0 != l1 {
		goto e
	}
	if (l0|l4)&3 != 0 {
		goto f
	}
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	i = l0
	k = l1
	aO = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, i, f, l3)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	cj = *(*int32)(unsafe.Add(a, uint32(l4)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cj ^ ck
	*(*int32)(unsafe.Add(a, uint32(l4))) = ci
	aP = 4
	cl = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(k+aP))) = cm ^ cn
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cl
	aQ = 8
	co = *(*int32)(unsafe.Add(a, uint32(i+aQ)))
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k+aQ))) = cp ^ cq
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = co
	aR = 12
	cr = *(*int32)(unsafe.Add(a, uint32(i+aR)))
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k+aR))) = cs ^ ct
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = cr
	ab = 16
	aS = k + ab
	aT = i + ab
	ac = aO - ab
	if 15 < uint32(ac) {
		i = aT
		k = aS
		aO = ac
		goto g
	}
	x = aT
	y = aS
	p = ac
d:
	if p == 0 {
		goto c
	}
	g = x
	l = y
	e = p
b:
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, g, f, l3)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if e == 1 {
		goto h
	}
	n = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = g + n
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = l + n
	ad = l4 + n
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aW = n + f
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cy = cw ^ cx
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cv)
	z = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aU+z))))
	aX = ad + z
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aW+z))))
	cC = cA ^ cB
	*(*uint8)(unsafe.Add(a, uint32(aV+z))) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cz)
	A = n + 2
	if e&-2 != A {
		n = A
		goto i
	}
	aY = A - e
	if e&1 == 0 {
		goto j
	}
	q = A
	aZ = aY + 17
k:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	a0 = l4 + q
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(q+f))))
	cG = cE ^ cF
	*(*uint8)(unsafe.Add(a, uint32(l+q))) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cD)
	B = aZ
l:
	a1 = (B - e) & 3
	if a1 != 0 {
		goto m
	}
	D = e
n:
	if 4294967292 < uint32(e-B) {
		goto c
	}
	ae = g
	a6 = B
	af = l4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = af + D
	F = ae + D
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cI)
	a7 = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+a7))))
	*(*uint8)(unsafe.Add(a, uint32(E+a7))) = uint8(cJ)
	a8 = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(F+a8))))
	*(*uint8)(unsafe.Add(a, uint32(E+a8))) = uint8(cK)
	a9 = 3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(F+a9))))
	*(*uint8)(unsafe.Add(a, uint32(E+a9))) = uint8(cL)
	ag = 4
	ba = a6 - ag
	if D != ba {
		ae = ae + ag
		a6 = ba
		af = af + ag
		goto o
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
e:
	if (l1|l4|l0)&3 != 0 {
		goto p
	}
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	O = l0
	P = l1
	Q = l2
	R = l4
	s = O
	h = P
	az = Q
	o = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, s, h, l3)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 ^ b1
	aA = h + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 ^ b3
	aB = h + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b4 ^ b5
	aC = h + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 ^ b7
	S = 16
	aD = h + S
	T = s + S
	U = az - S
	if 15 < uint32(U) {
		O = T
		P = aD
		Q = U
		R = s
		s = O
		h = P
		az = Q
		o = R
		goto q
	}
	V = T
	W = aD
	X = U
	t = T - 16
r:
	if t == l4 {
		x = V
		y = W
		p = X
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cN
	x = V
	y = W
	p = X
	goto d
p:
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	G = l0
	H = l1
	I = l2
	J = l4
	r = G
	c = H
	ah = I
	d = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, r, c, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bf = bd ^ be
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bf)
	ai = c + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bi = bg ^ bh
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bi)
	aj = c + 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bl = bj ^ bk
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bl)
	ak = c + 3
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bo = bm ^ bn
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bo)
	al = c + 4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	br = bp ^ bq
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(br)
	am = c + 5
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	bu = bs ^ bt
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bu)
	an = c + 6
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	bx = bv ^ bw
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bx)
	ao = c + 7
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	bA = by ^ bz
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bA)
	ap = c + 8
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bD = bB ^ bC
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bD)
	aq = c + 9
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	bG = bE ^ bF
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bG)
	ar = c + 10
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	bJ = bH ^ bI
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bJ)
	as = c + 11
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bM = bK ^ bL
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bM)
	at = c + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bP = bN ^ bO
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bP)
	au = c + 13
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	bS = bQ ^ bR
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bS)
	av = c + 14
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	bV = bT ^ bU
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bV)
	aw = 15
	ax = c + aw
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	bY = bW ^ bX
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bY)
	K = 16
	ay = c + K
	L = r + K
	N = ah - K
	if uint32(aw) < uint32(N) {
		G = L
		H = ay
		I = N
		J = r
		r = G
		c = H
		ah = I
		d = J
		goto s
	}
	V = L
	W = ay
	X = N
	t = L - 16
	goto r
a:
	m.StepsLeft = b
	return
f:
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	u = l0
	Y = l1
	aE = l2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, u, f, l3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	j = -16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = u + j
	v = 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+v))))
	aG = Y + j
	aH = l4 + j
	aI = aH + v
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = j + f
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+v))))
	cc = ca ^ cb
	*(*uint8)(unsafe.Add(a, uint32(aG+v))) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(b9)
	w = 17
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aF+w))))
	aK = aH + w
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+w))))
	cg = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(aG+w))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cd)
	aL = j + 2
	if aL != 0 {
		j = aL
		goto u
	}
	Z = 16
	aM = Y + Z
	aN = u + Z
	aa = aE - Z
	if 15 < uint32(aa) {
		u = aN
		Y = aM
		aE = aa
		goto t
	}
	x = aN
	y = aM
	p = aa
	goto d
j:
	B = aY + 16
	goto l
h:
	q = 0
	aZ = 17 - e
	goto k
m:
	a2 = a1
	C = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	*(*uint8)(unsafe.Add(a, uint32(l4+C))) = uint8(cH)
	a3 = 1
	a4 = C + a3
	a5 = a2 - a3
	if a5 != 0 {
		a2 = a5
		C = a4
		goto v
	}
	D = a4
	goto n
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, r, aV, aW, aX, s, A, B, C, D, E, h int32
	var i, o, f, F, G, t, O, aY, aZ, P, a0, d, Q, a1, R, a2 int32
	var S, a3, T, a4, U, a5, V, a6, W, a7, X, a8, Y, a9, Z, ba int32
	var aa, bb, ab, bc, ac, bd, ad, be, bf, bg, bh, bi, u, ae, af, j int32
	var k, ag, bj, bk, ah, bl, c, ai, bm, aj, bn, ak, bo, al, bp, am int32
	var bq, an, br, ao, bs, ap, bt, aq, bu, ar, bv, as, bw, at, bx, au int32
	var by, av, bz, bA, bB, bC, aw, bD, bE, bF, bG, ax, bH, bI, H, ay int32
	var az, I, J, K, g, l, bJ, bK, aA, aB, bL, e, aC, bM, aD, bN int32
	var aE, bO, aF, bP, aG, bQ, aH, bR, aI, bS, aJ, bT, aK, bU, aL, bV int32
	var aM, bW, aN, bX, aO, bY, aP, bZ, b0, b1, b2, b3, aQ, n, aR, p int32
	var aS, aT, b4, aU, b5, b6, L, b7, b8, b9, N, q int32
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(w == v)|base.B2i32(l2 == v) == v {
		goto d
	}
	h = l0
	i = l1
	o = w
	f = l2
b:
	if (i|l5|h)&3 != 0 {
		goto e
	}
	if 16 <= uint32(f) {
		goto f
	}
	J = h
	K = i
	g = o
	l = f
g:
	if l == 0 {
		q = g
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	aA = 1
	aB = bK + aA
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(aB)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	e = 8
	aC = bL + int32(uint32(aB)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(aC)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	aD = bM + int32(uint32(aC)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(aD)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	aE = bN + int32(uint32(aD)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(aE)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
	aF = bO + int32(uint32(aE)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(aF)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	aG = bP + int32(uint32(aF)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(aG)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	aH = bQ + int32(uint32(aG)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(aH)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	aI = bR + int32(uint32(aH)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(aI)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	aJ = bS + int32(uint32(aI)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(aJ)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	aK = bT + int32(uint32(aJ)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(aK)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	aL = bU + int32(uint32(aK)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(aL)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	aM = bV + int32(uint32(aL)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(aM)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	aN = bW + int32(uint32(aM)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(aN)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	aO = bX + int32(uint32(aN)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(aO)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	aP = bY + int32(uint32(aO)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(aP)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	b0 = bZ + int32(uint32(aP)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(b0)
	if l&aA != 0 {
		goto h
	}
	n = g
	aR = l
i:
	if l == 1 {
		q = n
		goto a
	}
	p = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = p + (K + n)
	aT = p + (l5 + n)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = p + (J + n)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	b6 = b4 ^ b5
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(b6)
	L = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+L))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+L))))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(aS+L))) = uint8(b9)
	N = p + 2
	if aR != N {
		p = N
		goto j
	}
	q = N + n
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	m.StepsLeft = b
	return
d:
	x = l0
	y = l1
	z = l2
	r = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l5+r))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aX)
	s = 1
	A = z - s
	B = y + s
	C = x + s
	D = 15
	E = (r + s) & D
	if r&D == D {
		h = C
		i = B
		o = E
		f = A
		goto b
	}
	if z != 1 {
		x = C
		y = B
		z = A
		r = E
		goto k
	}
	h = C
	i = B
	o = E
	f = A
	goto b
e:
	if f == 0 {
		q = o
		goto a
	}
	F = h
	G = i
	t = o
	O = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto m
	}
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l5+t))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bi = bg ^ bh
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bi)
	u = 1
	ae = (t + u) & 15
	af = O - u
	if af != 0 {
		F = F + u
		G = G + u
		t = ae
		O = af
		goto l
	}
	q = ae
	goto a
m:
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
		P = aZ + 1
		*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(P)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
		d = 8
		Q = a0 + int32(uint32(P)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(Q)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
		R = a1 + int32(uint32(Q)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(R)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
		S = a2 + int32(uint32(R)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(S)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
		T = a3 + int32(uint32(S)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(T)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
		U = a4 + int32(uint32(T)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(U)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
		V = a5 + int32(uint32(U)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(V)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
		W = a6 + int32(uint32(V)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(W)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
		X = a7 + int32(uint32(W)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(X)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
		Y = a8 + int32(uint32(X)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(Y)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
		Z = a9 + int32(uint32(Y)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(Z)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
		aa = ba + int32(uint32(Z)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(aa)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
		ab = bb + int32(uint32(aa)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(ab)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
		ac = bc + int32(uint32(ab)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(ac)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
		ad = bd + int32(uint32(ac)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(ad)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
		bf = be + int32(uint32(ad)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bf)
		goto n
	}
c:
	m.StepsLeft = b
	return
f:
	j = h
	k = i
	ag = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	ah = bk + 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(ah)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	c = 8
	ai = bl + int32(uint32(ah)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(ai)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	aj = bm + int32(uint32(ai)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(aj)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	ak = bn + int32(uint32(aj)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(ak)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
	al = bo + int32(uint32(ak)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(al)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	am = bp + int32(uint32(al)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(am)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	an = bq + int32(uint32(am)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(an)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	ao = br + int32(uint32(an)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(ao)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	ap = bs + int32(uint32(ao)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(ap)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	aq = bt + int32(uint32(ap)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(aq)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	ar = bu + int32(uint32(aq)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(ar)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	as = bv + int32(uint32(ar)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(as)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	at = bw + int32(uint32(as)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(at)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	au = bx + int32(uint32(at)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(au)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	av = by + int32(uint32(au)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(av)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	bA = bz + int32(uint32(av)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bB ^ bC
	aw = 4
	bD = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(j+aw)))
	*(*int32)(unsafe.Add(a, uint32(k+aw))) = bD ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j+c)))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = bF ^ bG
	ax = 12
	bH = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(j+ax)))
	*(*int32)(unsafe.Add(a, uint32(k+ax))) = bH ^ bI
	H = 16
	ay = j + H
	az = k + H
	I = ag - H
	if 15 < uint32(I) {
		j = ay
		k = az
		ag = I
		goto o
	}
	J = ay
	K = az
	g = 0
	l = I
	goto g
h:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+g))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(J+g))))
	b3 = b1 ^ b2
	*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(b3)
	aQ = 1
	n = g + aQ
	aR = l - aQ
	goto i
}
func Fn9757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a3, h, a4, a5, I, k, a6, a7, J, a8, a9, ba, bb, K, bc int32
	var bd, be, bf, L, bg, N, j, A, O, l, P, bh, Q, bi, bj, R int32
	var bk, d, bl, S, bm, bn, bo, bp, bq, br, B, bs, bt, bu, bv, C int32
	var T, bw, i, bx, by, U, bz, bA, bB, V, bC, W, D, q, E, X int32
	var bD, Y, Z, o, bE, aa, bF, bG, ab, ac, bH, bI, ad, ae, bJ, bK int32
	var af, ag, ah, ai, aj, r, ak, bL, F, al, bM, bN, p, s, am, bO int32
	var bP, bQ, bR, bS, an, bT, ao, t, ap, bU, bV, aq, bW, bX, bY, bZ int32
	var b0, b1, G, b2, b3, b4, b5, ar, H, b6, b7, as, b8, at, au, av int32
	var aw, b9, ca, ax, ay, cb, cc, az, cd, g, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aA, cw, cx, cy int32
	var aB, cz, aC, cA, aD, cB, cC, e, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aN, u, aO, v, c3 int32
	var w, c4, aP, c5, c6, aQ, c7, c8, aR, c9, da, aS, aT, aU, x, aV int32
	var y, db, z, dc, aW, dd, de, aX, df, dg, aY, dh, di, aZ, a0, dj int32
	var a1, dk, a2, dl, f, dm, dn, n int32
	c = 0
	a3 = m.G0
	h = a3 - 80
	m.G0 = h
	m.StepsLeft = b - 1
	a4 = Fn9758(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		n = c
		goto c
	}
	I = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if k == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bd == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(I)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == l2 {
		goto e
	}
	P = 0
	if k == P {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = bh
m:
	if base.B2i32(base.B2i32(l2 != 21)|base.B2i32(l != 24) == P)&base.B2i32(Q == 44) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8883897)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 139, R, R)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = c
c:
	m.G0 = h + 80
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8666313)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 155, J, J)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = c
	goto c
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8666313)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 128, K, K)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = c
	goto c
k:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8666313)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 156, L, L)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = c
	goto c
e:
	m.StepsLeft = b - 1
	d = Fn8550(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if d == 0 {
		n = c
		goto c
	}
	S = 0
	m.StepsLeft = b - 1
	bm = Fn8565(m, d, k, N, S, S)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	bo = Fn8591(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != l {
		goto n
	}
o:
	B = 0
	m.StepsLeft = b - 1
	bs = Fn8565(m, d, B, B, O, B)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	bu = Fn8570(m, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		f = c
		goto b
	}
	C = 0
	if d == C {
		i = C
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		i = C
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = bw
f:
	if i == 0 {
		goto p
	}
	if uint32(i) <= uint32(j-1) {
		goto q
	}
	if j != i {
		goto r
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, h+16, A, j)
d:
	if l2 == 0 {
		goto g
	}
	al = h + 48
	m.StepsLeft = b - 1
	bM = Fn8559(m, d, al, h+12, h+16, i)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		f = c
		goto b
	}
	p = al
	s = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	bO = Fn8563(m, d, p, h+12)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		f = c
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bQ != 0 {
		goto t
	}
	ao = l2 - s
	if uint32(am) < uint32(ao) {
		goto u
	}
	t = ao
v:
	if t != 0 {
		goto w
	}
x:
	ap = t + s
	if uint32(l2) <= uint32(ap) {
		goto g
	}
	m.StepsLeft = b - 1
	bU = Fn8548(m, d)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		f = c
		goto b
	}
	aq = 0
	m.StepsLeft = b - 1
	bW = Fn8565(m, d, k, N, aq, aq)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	bY = Fn8591(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != l {
		goto y
	}
z:
	G = 0
	m.StepsLeft = b - 1
	b2 = Fn8565(m, d, G, G, O, G)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	b4 = Fn8570(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		f = c
		goto b
	}
	ar = h + 16
	if p == ar {
		goto A
	}
	H = ar
B:
	m.StepsLeft = b - 1
	b6 = Fn8559(m, d, H, h+12, p, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		p = H
		s = ap
		goto s
	}
	f = c
b:
	m.StepsLeft = b - 1
	Fn8551(m, d)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, h+16, 64)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	n = f
	goto c
l:
	Q = 0
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn8569(m, d, l)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		f = c
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8883897)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 155, U, U)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = c
	goto b
q:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8883897)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 157, V, V)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = c
	goto b
r:
	D = i
	E = j
	W = D
	q = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = base.I32_rem_u_s(W, q)
	if X != 0 {
		D = q
		E = X
		W = D
		q = E
		goto C
	}
	if i != 0 {
		goto D
	}
E:
	bD = base.I32_div_u_s(j*i, q)
	Y = bD - 1
	if Y < 0 {
		goto d
	}
	Z = 0
	o = Y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = base.I32_rem_u_s(o, i)
	aa = h + 16 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bG = base.I32_div_u_s(o, j)
	ab = bG * 13
	ac = o - int32(uint32(ab)>>3)
	bH = base.I32_rem_u_s(ac, j)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A+bH))))
	ad = ab & 7
	ae = 1
	bJ = base.I32_rem_u_s(ac-ae, j)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A+bJ))))
	af = 8
	ag = Z + bF + (int32(uint32(bI)>>(uint(ad)%32)) | bK<<(uint(af-ad)%32)&254)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ag)
	ah = int32(uint32(ag) >> (uint(af) % 32))
	if o != 0 {
		Z = ah
		o = o - ae
		goto F
	}
	ai = 0
	aj = i - 1
	if base.B2i32(ah == ai)|base.B2i32(aj < ai) != 0 {
		goto d
	}
	r = aj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = h + 16 + r
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	F = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(F)
	if r == 0 {
		goto d
	}
	if F&255 != F {
		r = r - 1
		goto G
	}
	goto d
D:
	base.MemoryFill(m, h+16, int32(0), i)
	goto E
g:
	as = 1
	if k == 0 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	at = b8
I:
	if base.B2i32(l2 != l)|base.B2i32(at != 44) != 0 {
		f = as
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+14))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(aw)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	ax = 4
	ay = 16
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	az = 2
	cd = b9<<6&64 | (au<<5&32 | (ca<<(uint(ax)%32)&ay | (cb<<3&8 | (cc<<(uint(az)%32)&ax | av<<1&az)))) | aw<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(cd)
	g = l1 + ay
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(ct)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+11)))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cv
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(cu)
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aA)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aB = 4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aC = 8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aD = 2
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	cC = cw<<6&64 | (cx<<5&32 | (cy<<(uint(aB)%32)&16 | (cz<<3&aC | (cA<<(uint(aD)%32)&aB | cB<<1&aD)))) | aA<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(cC)
	e = l1 + aC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cS)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aH = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	cT = aE<<6&64 | (aF<<5&32 | (aG<<(uint(aH)%32)&16 | (aI<<3&8 | (aJ<<(uint(aK)%32)&aH | aL<<1&aK)))) | aM<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(c2)
	aN = 0
	u = aN
	aO = aN
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l1 + u
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = e + u
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aP = 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aP))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(w+aP))))
	aQ = 2
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aQ))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+aQ))))
	aR = 3
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aR))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(w+aR))))
	aS = aO | (c3 ^ c4) | (c5 ^ c6) | (c7 ^ c8) | (c9 ^ da)
	aT = u + 4
	if 8 != aT {
		u = aT
		aO = aS
		goto J
	}
	if aS&255 != 0 {
		goto K
	}
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a1 = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, a1, 8883897)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 121, a2, a2)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f = a1
	goto b
t:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8883897)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 107, an, an)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = c
	goto b
u:
	t = am
	goto v
w:
	base.MemoryCopy(m, l1+s, p, t)
	goto x
y:
	m.StepsLeft = b - 1
	b0 = Fn8569(m, d, l)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 <= 0 {
		f = c
		goto b
	}
	goto z
A:
	H = p + 32
	goto B
H:
	at = 0
	goto I
K:
	aU = 0
	x = aU
	aV = aU
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = e + x
	db = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = g + x
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aW = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(y+aW))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(z+aW))))
	aX = 2
	df = int32(*(*uint8)(unsafe.Add(a, uint32(y+aX))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(z+aX))))
	aY = 3
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(y+aY))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(z+aY))))
	aZ = aV | (db ^ dc) | (dd ^ de) | (df ^ dg) | (dh ^ di)
	a0 = x + 4
	if 8 != a0 {
		x = a0
		aV = aZ
		goto L
	}
	if aZ&255 != 0 {
		f = as
		goto b
	}
	goto h
	goto h
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	J := m.StepsLeft
	a := m.M
	var eE, f, b7, X, bM, b8, Y, b9, Z, aa, ab, G, ca, cb, cc, cd int32
	var ac, bN, ce, cf, ad, cg, eF, eG, ae, g, b, eH, eI, eJ, eK, eL int32
	var eM, h, eN, i, j, eO, k, eP, ch, eQ, eR, af, eS, eT, eU, eV int32
	var ci, eW, ag, eX, eY, eZ, e0, cj, e1, e2, ah, e3, e4, e5, e6, ck int32
	var e7, e8, ai, e9, fa, fb, fc, cl, fd, aj, fe, ff, fg, fh, cm, fi int32
	var fj, ak, fk, fl, fm, fn, cn, fo, fp, al, fq, fr, fs, ft, co, fu int32
	var am, fv, fw, fx, fy, cp, fz, fA, an, fB, fC, fD, fE, cq, fF, fG int32
	var ao, fH, fI, fJ, fK, bO, fL, ap, fM, fN, fO, fP, bP, fQ, fR, fS int32
	var aq, ar, l, fT, fU, as, fV, at, au, fW, av, fX, cr, fY, fZ, aw int32
	var f0, f1, f2, f3, cs, f4, ax, f5, f6, f7, f8, ct, f9, ga, ay, gb int32
	var gc, gd, ge, cu, cv, cw, L, N, Q, gf, cx, gg, cy, gh, gi, gj int32
	var gk, cz, cA, cB, bQ, I, K, F, cC, az, cD, cE, cF, R, cG, S int32
	var cH, gl, cI, cJ, cK, gm, cL, cM, cN, gn, cO, cP, cQ, gp, cR, cS int32
	var cT, cU, gq, cV, cW, cX, cY, gr, cZ, c0, c1, gs, c2, c3, aA, c4 int32
	var gt, gu, aB, n, c, gv, gw, gx, gy, gz, gA, o, gB, p, q, gC int32
	var r, gD, c5, gE, gF, aC, gG, gH, gI, gJ, c6, gK, aD, gL, gM, gN int32
	var gO, c7, gP, gQ, aE, gR, gS, gT, gU, c8, gV, gW, aF, gX, gY, gZ int32
	var g0, c9, g1, aG, g2, g3, g4, g5, da, g6, g7, aH, g8, g9, ha, hb int32
	var db, hc, hd, aI, he, hf, hg, hh, dc, hi, aJ, hj, hk, hl, hm, dd int32
	var hn, ho, aK, hp, hq, hr, hs, de, ht, hu, aL, hv, hw, hx, hy, bR int32
	var hz, aM, hA, hB, hC, hD, bS, hE, hF, hG, aN, aO, s, hH, hI, aP int32
	var hJ, aQ, aR, hK, aS, hL, df, hM, hN, aT, hO, hP, hQ, hR, dg, hS int32
	var aU, hT, hU, hV, hW, dh, hX, hY, aV, hZ, h0, h1, h2, di, dj, T int32
	var U, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, aW, H, dB, dC, dD, dE, aX, bT, dF, bU, dG, bV, aY, bW int32
	var dH, h3, h4, h5, aZ, a0, t, h6, h7, a1, h8, a2, a3, h9, a4, ia int32
	var dI, ib, a5, ic, id, ie, ig, dJ, ih, ii, a6, ij, ik, il, im, dK int32
	var in, io, a7, ip, iq, ir, is, bX, dL, it, iu, iv, iw, ix, iy, iz int32
	var a8, u, d, iA, v, w, iB, x, iC, y, iD, dM, iE, iF, a9, iG int32
	var iH, iI, iJ, dN, iK, iL, ba, iM, iN, iO, iP, dO, iQ, bb, iR, iS int32
	var iT, iU, dP, iV, iW, bc, iX, iY, iZ, i0, dQ, i1, i2, bd, i3, i4 int32
	var i5, i6, dR, i7, be, i8, i9, ja, jb, dS, jc, jd, bf, je, jf, jg int32
	var jh, dT, ji, jj, bg, jk, jl, jm, jn, dU, jo, bh, jp, jq, jr, js int32
	var dV, jt, ju, bi, jv, jw, jx, jy, dW, bj, jz, jA, jB, jC, dX, jD int32
	var bk, jE, bl, V, jF, dY, jG, dZ, jH, jI, jJ, jK, d0, d1, d2, bY int32
	var bZ, b0, bm, d3, b1, bn, d4, bo, d5, b2, d6, b3, bp, b4, d7, jL int32
	var jM, jN, bq, br, z, jO, jP, bs, jQ, bt, bu, jR, bv, jS, d8, jT int32
	var bw, jU, jV, jW, jX, d9, jY, jZ, bx, j0, j1, j2, j3, ea, j4, j5 int32
	var by, j6, j7, j8, j9, b5, eb, ka, kb, kc, kd, ke, kf, kg, bz, A int32
	var e, kh, B, C, ki, D, kj, E, kk, ec, kl, km, bA, kn, ko, kp int32
	var kq, ed, kr, ks, bB, kt, ku, kv, kw, ee, kx, bC, ky, kz, kA, kB int32
	var ef, kC, kD, bD, kE, kF, kG, kH, eg, kI, kJ, bE, kK, kL, kM, kN int32
	var eh, kO, bF, kP, kQ, kR, kS, ei, kT, kU, bG, kV, kW, kX, kY, ej int32
	var kZ, k0, bH, k1, k2, k3, k4, ek, k5, bI, k6, k7, k8, k9, el, la int32
	var lb, bJ, lc, ld, le, lf, em, bK, lg, lh, li, lj, W, en, lk, b6 int32
	var ll, bL, eo, lm, ep, eq, ln, er, es, lo, et, eu, ev, ew, lp, ex int32
	var ey, lq, ez, lr, O, P, eA, ls, eB, lt, eC, lu, lv, lw, lx, eD int32
	eE = m.G0
	f = eE - 16
	m.G0 = f
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	X = 16711935
	bM = 8
	b8 = 24
	Y = base.I32_rotr(b7&X, bM) | base.I32_rotr(b7, b8)&X
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = base.I32_rotr(b9&X, bM) | base.I32_rotr(b9, b8)&X
	aa = l2 - bM
	if l5 != 0 {
		goto n
	}
	if l2 < 8 {
		goto o
	}
	aW = l0
	H = l1
	dB = Z
	dC = Y
	dD = l2
p:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 16711935
	bT = 8
	dF = 24
	bU = base.I32_rotr(dE&aX, bT) | base.I32_rotr(dE, dF)&aX
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bU
	dG = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	bV = base.I32_rotr(dG&aX, bT) | base.I32_rotr(dG, dF)&aX
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bV
	aY = f + bT
	bW = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(aY)))
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if h3 == 0 {
		goto q
	}
	bX = bW
	dL = dH
r:
	it = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(l3)))
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ix = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	iz = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	a8 = base.I32_rotl(iy-bX, iz)
	u = 6
	d = 1020
	iA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(u)%32))&d)+uint32(_consts[34])))
	v = 255
	w = 2
	iB = *(*int32)(unsafe.Add(a, uint32(a8&v<<(uint(w)%32))+uint32(_consts[36])))
	x = 22
	iC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(x)%32))&d)+uint32(_consts[37])))
	y = 14
	iD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dM = dL ^ (iA + iB ^ iC - iD)
	iE = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	iF = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	a9 = base.I32_rotl(dM^iE, iF)
	iG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(y)%32))&d)+uint32(_consts[35])))
	iH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(x)%32))&d)+uint32(_consts[37])))
	iI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(u)%32))&d)+uint32(_consts[34])))
	iJ = *(*int32)(unsafe.Add(a, uint32(a9&v<<(uint(w)%32))+uint32(_consts[36])))
	dN = bX ^ (iG ^ (iH + (iI - iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	iL = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	ba = base.I32_rotl(dN+iK, iL)
	iM = *(*int32)(unsafe.Add(a, uint32(ba&v<<(uint(w)%32))+uint32(_consts[36])))
	iN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(u)%32))&d)+uint32(_consts[34])))
	iO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(x)%32))&d)+uint32(_consts[37])))
	iP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dO = iM ^ iN - iO + iP ^ dM
	iQ = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bb = base.I32_rotl(ix-dO, iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(bb&v<<(uint(w)%32))+uint32(_consts[36])))
	iS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(u)%32))&d)+uint32(_consts[34])))
	iT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(x)%32))&d)+uint32(_consts[37])))
	iU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dP = iR + iS ^ iT - iU ^ dN
	iV = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	iW = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	bc = base.I32_rotl(dP^iV, iW)
	iX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(y)%32))&d)+uint32(_consts[35])))
	iY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(x)%32))&d)+uint32(_consts[37])))
	iZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(u)%32))&d)+uint32(_consts[34])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bc&v<<(uint(w)%32))+uint32(_consts[36])))
	dQ = iX ^ (iY + (iZ - i0)) ^ dO
	i1 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	i2 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bd = base.I32_rotl(dQ+i1, i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(bd&v<<(uint(w)%32))+uint32(_consts[36])))
	i4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(u)%32))&d)+uint32(_consts[34])))
	i5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(x)%32))&d)+uint32(_consts[37])))
	i6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dR = i3 ^ i4 - i5 + i6 ^ dP
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	be = base.I32_rotl(iw-dR, i7)
	i8 = *(*int32)(unsafe.Add(a, uint32(be&v<<(uint(w)%32))+uint32(_consts[36])))
	i9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(u)%32))&d)+uint32(_consts[34])))
	ja = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(x)%32))&d)+uint32(_consts[37])))
	jb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dS = i8 + i9 ^ ja - jb ^ dQ
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	jd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bf = base.I32_rotl(dS^jc, jd)
	je = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(y)%32))&d)+uint32(_consts[35])))
	jf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(x)%32))&d)+uint32(_consts[37])))
	jg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(u)%32))&d)+uint32(_consts[34])))
	jh = *(*int32)(unsafe.Add(a, uint32(bf&v<<(uint(w)%32))+uint32(_consts[36])))
	dT = je ^ (jf + (jg - jh)) ^ dR
	ji = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bg = base.I32_rotl(dT+ji, jj)
	jk = *(*int32)(unsafe.Add(a, uint32(bg&v<<(uint(w)%32))+uint32(_consts[36])))
	jl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(u)%32))&d)+uint32(_consts[34])))
	jm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(x)%32))&d)+uint32(_consts[37])))
	jn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dU = jk ^ jl - jm + jn ^ dS
	jo = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bh = base.I32_rotl(iv-dU, jo)
	jp = *(*int32)(unsafe.Add(a, uint32(bh&v<<(uint(w)%32))+uint32(_consts[36])))
	jq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(u)%32))&d)+uint32(_consts[34])))
	jr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(x)%32))&d)+uint32(_consts[37])))
	js = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(y)%32))&d)+uint32(_consts[35])))
	dV = jp + jq ^ jr - js ^ dT
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bi = base.I32_rotl(dV^jt, ju)
	jv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(y)%32))&d)+uint32(_consts[35])))
	jw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(x)%32))&d)+uint32(_consts[37])))
	jx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(u)%32))&d)+uint32(_consts[34])))
	jy = *(*int32)(unsafe.Add(a, uint32(bi&v<<(uint(w)%32))+uint32(_consts[36])))
	dW = jv ^ (jw + (jx - jy)) ^ dU
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dW
	bj = base.I32_rotl(dW+iu, it)
	jz = *(*int32)(unsafe.Add(a, uint32(bj&v<<(uint(w)%32))+uint32(_consts[36])))
	jA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(u)%32))&d)+uint32(_consts[34])))
	jB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(x)%32))&d)+uint32(_consts[37])))
	jC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(y)%32))&d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(aY))) = jz ^ jA - jB + jC ^ dV
	dX = 7
	jD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dC ^ jD
	*(*uint8)(unsafe.Add(a, uint32(H+dX))) = uint8(bk)
	jE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = dB ^ jE
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(bl)
	V = 8
	jF = int32(uint32(bk) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+6))) = uint8(jF)
	dY = 16
	jG = int32(uint32(bk) >> (uint(dY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+5))) = uint8(jG)
	dZ = 24
	jH = int32(uint32(bk) >> (uint(dZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+4))) = uint8(jH)
	jI = int32(uint32(bl) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(jI)
	jJ = int32(uint32(bl) >> (uint(dY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(jJ)
	jK = int32(uint32(bl) >> (uint(dZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(jK)
	d0 = aW + V
	d1 = H + V
	d2 = dD - V
	if uint32(dX) < uint32(d2) {
		aW = d0
		H = d1
		dB = bU
		dC = bV
		dD = d2
		goto p
	}
	bY = d0
	bZ = d1
	b0 = bU
	bm = l2 & 7
	d3 = l2 - aa&-8 - 16
	b1 = bV
s:
	if bm == 0 {
		goto t
	}
	bn = 8
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bo = 16711935
	d5 = 24
	b2 = base.I32_rotr(d4&bo, bn) | base.I32_rotr(d4, d5)&bo
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b2
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	b3 = base.I32_rotr(d6&bo, bn) | base.I32_rotr(d6, d5)&bo
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b3
	bp = f + bn
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	jL = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if jL == 0 {
		goto u
	}
	b5 = b4
	eb = d7
v:
	ka = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(l3)))
	kc = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	kf = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	kg = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	bz = base.I32_rotl(kf-b5, kg)
	A = 6
	e = 1020
	kh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(A)%32))&e)+uint32(_consts[34])))
	B = 255
	C = 2
	ki = *(*int32)(unsafe.Add(a, uint32(bz&B<<(uint(C)%32))+uint32(_consts[36])))
	D = 22
	kj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(D)%32))&e)+uint32(_consts[37])))
	E = 14
	kk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ec = eb ^ (kh + ki ^ kj - kk)
	kl = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	km = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	bA = base.I32_rotl(ec^kl, km)
	kn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kq = *(*int32)(unsafe.Add(a, uint32(bA&B<<(uint(C)%32))+uint32(_consts[36])))
	ed = b5 ^ (kn ^ (ko + (kp - kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	bB = base.I32_rotl(ed+kr, ks)
	kt = *(*int32)(unsafe.Add(a, uint32(bB&B<<(uint(C)%32))+uint32(_consts[36])))
	ku = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ee = kt ^ ku - kv + kw ^ ec
	kx = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bC = base.I32_rotl(ke-ee, kx)
	ky = *(*int32)(unsafe.Add(a, uint32(bC&B<<(uint(C)%32))+uint32(_consts[36])))
	kz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ef = ky + kz ^ kA - kB ^ ed
	kC = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	kD = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	bD = base.I32_rotl(ef^kC, kD)
	kE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(E)%32))&e)+uint32(_consts[35])))
	kF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kH = *(*int32)(unsafe.Add(a, uint32(bD&B<<(uint(C)%32))+uint32(_consts[36])))
	eg = kE ^ (kF + (kG - kH)) ^ ee
	kI = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	kJ = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bE = base.I32_rotl(eg+kI, kJ)
	kK = *(*int32)(unsafe.Add(a, uint32(bE&B<<(uint(C)%32))+uint32(_consts[36])))
	kL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&e)+uint32(_consts[35])))
	eh = kK ^ kL - kM + kN ^ ef
	kO = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bF = base.I32_rotl(kd-eh, kO)
	kP = *(*int32)(unsafe.Add(a, uint32(bF&B<<(uint(C)%32))+uint32(_consts[36])))
	kQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ei = kP + kQ ^ kR - kS ^ eg
	kT = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	kU = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bG = base.I32_rotl(ei^kT, kU)
	kV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&e)+uint32(_consts[35])))
	kW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&e)+uint32(_consts[37])))
	kX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(A)%32))&e)+uint32(_consts[34])))
	kY = *(*int32)(unsafe.Add(a, uint32(bG&B<<(uint(C)%32))+uint32(_consts[36])))
	ej = kV ^ (kW + (kX - kY)) ^ eh
	kZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bH = base.I32_rotl(ej+kZ, k0)
	k1 = *(*int32)(unsafe.Add(a, uint32(bH&B<<(uint(C)%32))+uint32(_consts[36])))
	k2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(A)%32))&e)+uint32(_consts[34])))
	k3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&e)+uint32(_consts[37])))
	k4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ek = k1 ^ k2 - k3 + k4 ^ ei
	k5 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bI = base.I32_rotl(kc-ek, k5)
	k6 = *(*int32)(unsafe.Add(a, uint32(bI&B<<(uint(C)%32))+uint32(_consts[36])))
	k7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(A)%32))&e)+uint32(_consts[34])))
	k8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&e)+uint32(_consts[37])))
	k9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&e)+uint32(_consts[35])))
	el = k6 + k7 ^ k8 - k9 ^ ej
	la = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bJ = base.I32_rotl(el^la, lb)
	lc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&e)+uint32(_consts[35])))
	ld = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&e)+uint32(_consts[37])))
	le = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(A)%32))&e)+uint32(_consts[34])))
	lf = *(*int32)(unsafe.Add(a, uint32(bJ&B<<(uint(C)%32))+uint32(_consts[36])))
	em = lc ^ (ld + (le - lf)) ^ ek
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = em
	bK = base.I32_rotl(em+kb, ka)
	lg = *(*int32)(unsafe.Add(a, uint32(bK&B<<(uint(C)%32))+uint32(_consts[36])))
	lh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(A)%32))&e)+uint32(_consts[34])))
	li = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&e)+uint32(_consts[37])))
	lj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(bp))) = lg ^ lh - li + lj ^ el
	W = bZ + bm
	en = bZ + d3
	lk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = lk ^ b1
	ll = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = ll ^ b0
	switch bm - 1 {
	case 0:
		ez = W
		goto a
	case 1:
		ex = W
		goto b
	case 2:
		ev = W
		goto c
	case 3:
		et = W
		goto d
	case 4:
		er = W
		goto e
	case 5:
		ep = bn
		goto f
	case 6:
		goto w
	default:
		O = b3
		P = b2
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(O)
	eA = 8
	ls = int32(uint32(P) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(ls)
	eB = 16
	lt = int32(uint32(P) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(lt)
	eC = 24
	lu = int32(uint32(P) >> (uint(eC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(lu)
	lv = int32(uint32(O) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(lv)
	lw = int32(uint32(O) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(lw)
	lx = int32(uint32(O) >> (uint(eC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(lx)
	eD = P
x:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(eD)
	m.G0 = f + 16
	m.StepsLeft = J
	return
n:
	if l2 < 8 {
		goto y
	}
	ab = l0
	G = l1
	ca = l2
	cb = Z
	cc = Y
z:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 16711935
	bN = 8
	ce = 24
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cb ^ (base.I32_rotr(cd&ac, bN) | base.I32_rotr(cd, ce)&ac)
	cf = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_rotr(cf&ac, bN) | base.I32_rotr(cf, ce)&ac ^ cc
	ad = f + bN
	cg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(l3)))
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = base.I32_rotl(cg+eF, eG)
	g = 6
	b = 1020
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[34])))
	eI = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = 14
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(h)%32))&b)+uint32(_consts[35])))
	i = 255
	j = 2
	eO = *(*int32)(unsafe.Add(a, uint32(ae&i<<(uint(j)%32))+uint32(_consts[36])))
	k = 22
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(k)%32))&b)+uint32(_consts[37])))
	ch = eM ^ (eN + (eO ^ eH - eP))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	af = base.I32_rotl(ch^eQ, eR)
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[35])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(k)%32))&b)+uint32(_consts[37])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[34])))
	eV = *(*int32)(unsafe.Add(a, uint32(af&i<<(uint(j)%32))+uint32(_consts[36])))
	ci = cg ^ (eS ^ (eT + (eU - eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ag = base.I32_rotl(eL-ci, eW)
	eX = *(*int32)(unsafe.Add(a, uint32(ag&i<<(uint(j)%32))+uint32(_consts[36])))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[34])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(k)%32))&b)+uint32(_consts[37])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[35])))
	cj = eX + eY ^ eZ - e0 ^ ch
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ah = base.I32_rotl(cj+e1, e2)
	e3 = *(*int32)(unsafe.Add(a, uint32(ah&i<<(uint(j)%32))+uint32(_consts[36])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(g)%32))&b)+uint32(_consts[34])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(k)%32))&b)+uint32(_consts[37])))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[35])))
	ck = e3 ^ e4 - e5 + e6 ^ ci
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ai = base.I32_rotl(ck^e7, e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(h)%32))&b)+uint32(_consts[35])))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fc = *(*int32)(unsafe.Add(a, uint32(ai&i<<(uint(j)%32))+uint32(_consts[36])))
	cl = e9 ^ (fa + (fb - fc)) ^ cj
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aj = base.I32_rotl(eK-cl, fd)
	fe = *(*int32)(unsafe.Add(a, uint32(aj&i<<(uint(j)%32))+uint32(_consts[36])))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[35])))
	cm = fe + ff ^ fg - fh ^ ck
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ak = base.I32_rotl(cm+fi, fj)
	fk = *(*int32)(unsafe.Add(a, uint32(ak&i<<(uint(j)%32))+uint32(_consts[36])))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(h)%32))&b)+uint32(_consts[35])))
	cn = fk ^ fl - fm + fn ^ cl
	fo = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	fp = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	al = base.I32_rotl(cn^fo, fp)
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[35])))
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(g)%32))&b)+uint32(_consts[34])))
	ft = *(*int32)(unsafe.Add(a, uint32(al&i<<(uint(j)%32))+uint32(_consts[36])))
	co = fq ^ (fr + (fs - ft)) ^ cm
	fu = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	am = base.I32_rotl(eJ-co, fu)
	fv = *(*int32)(unsafe.Add(a, uint32(am&i<<(uint(j)%32))+uint32(_consts[36])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[35])))
	cp = fv + fw ^ fx - fy ^ cn
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	an = base.I32_rotl(cp+fz, fA)
	fB = *(*int32)(unsafe.Add(a, uint32(an&i<<(uint(j)%32))+uint32(_consts[36])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[35])))
	cq = fB ^ fC - fD + fE ^ co
	fF = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	fG = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	ao = base.I32_rotl(cq^fF, fG)
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(h)%32))&b)+uint32(_consts[35])))
	fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fK = *(*int32)(unsafe.Add(a, uint32(ao&i<<(uint(j)%32))+uint32(_consts[36])))
	bO = fH ^ (fI + (fJ - fK)) ^ cp
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	ap = base.I32_rotl(eI-bO, fL)
	fM = *(*int32)(unsafe.Add(a, uint32(ap&i<<(uint(j)%32))+uint32(_consts[36])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(g)%32))&b)+uint32(_consts[34])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(k)%32))&b)+uint32(_consts[37])))
	fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[35])))
	bP = fM + fN ^ fO - fP ^ cq
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if fQ != 0 {
		goto A
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aq = base.I32_rotl(fR+bP, fS)
	ar = 6
	l = 1020
	fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ar)%32))&l)+uint32(_consts[34])))
	fU = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	as = 14
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(as)%32))&l)+uint32(_consts[35])))
	at = 255
	au = 2
	fW = *(*int32)(unsafe.Add(a, uint32(aq&at<<(uint(au)%32))+uint32(_consts[36])))
	av = 22
	fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(av)%32))&l)+uint32(_consts[37])))
	cr = fV + (fW ^ fT - fX) ^ bO
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	aw = base.I32_rotl(cr^fY, fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(as)%32))&l)+uint32(_consts[35])))
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&l)+uint32(_consts[37])))
	f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ar)%32))&l)+uint32(_consts[34])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw&at<<(uint(au)%32))+uint32(_consts[36])))
	cs = bP ^ (f0 ^ (f1 + (f2 - f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	ax = base.I32_rotl(fU-cs, f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(ax&at<<(uint(au)%32))+uint32(_consts[36])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ar)%32))&l)+uint32(_consts[34])))
	f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(av)%32))&l)+uint32(_consts[37])))
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(as)%32))&l)+uint32(_consts[35])))
	ct = f5 + f6 ^ f7 - f8 ^ cr
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	ay = base.I32_rotl(ct+f9, ga)
	gb = *(*int32)(unsafe.Add(a, uint32(ay&at<<(uint(au)%32))+uint32(_consts[36])))
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ar)%32))&l)+uint32(_consts[34])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&l)+uint32(_consts[37])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(as)%32))&l)+uint32(_consts[35])))
	cu = ct
	cv = gb ^ gc - gd + ge ^ cs
B:
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cu
	cw = 7
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+cw))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(N)
	Q = 8
	gf = int32(uint32(L) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+6))) = uint8(gf)
	cx = 16
	gg = int32(uint32(L) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+5))) = uint8(gg)
	cy = 24
	gh = int32(uint32(L) >> (uint(cy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+4))) = uint8(gh)
	gi = int32(uint32(N) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+2))) = uint8(gi)
	gj = int32(uint32(N) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(gj)
	gk = int32(uint32(N) >> (uint(cy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(gk)
	cz = ab + Q
	cA = G + Q
	cB = ca - Q
	if uint32(cw) < uint32(cB) {
		ab = cz
		G = cA
		ca = cB
		cb = N
		cc = L
		goto z
	}
	bQ = cz
	I = cA
	K = N
	F = L
	cC = l2 - aa&-8 - 16
	az = l2 & 7
C:
	if az == 0 {
		goto D
	}
	R = bQ + az
	cG = bQ + cC
	S = 0
	switch az - 1 {
	case 0:
		cZ = S
		c0 = R
		c1 = F
		goto h
	case 1:
		cV = S
		cW = R
		cX = F
		goto i
	case 2:
		cR = S
		cS = R
		cT = F
		goto j
	case 3:
		cO = R
		cP = F
		goto k
	case 4:
		cL = S
		cM = R
		goto l
	case 5:
		cI = S
		cJ = 8
		goto m
	case 6:
		goto E
	default:
		c2 = K
		c3 = F
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c2
	aA = f + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(l3)))
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aB = base.I32_rotl(c4+gt, gu)
	n = 6
	c = 1020
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(n)%32))&c)+uint32(_consts[34])))
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = 14
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(o)%32))&c)+uint32(_consts[35])))
	p = 255
	q = 2
	gC = *(*int32)(unsafe.Add(a, uint32(aB&p<<(uint(q)%32))+uint32(_consts[36])))
	r = 22
	gD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(r)%32))&c)+uint32(_consts[37])))
	c5 = gA ^ (gB + (gC ^ gv - gD))
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aC = base.I32_rotl(c5^gE, gF)
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(o)%32))&c)+uint32(_consts[35])))
	gH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(r)%32))&c)+uint32(_consts[37])))
	gI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(n)%32))&c)+uint32(_consts[34])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aC&p<<(uint(q)%32))+uint32(_consts[36])))
	c6 = c4 ^ (gG ^ (gH + (gI - gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aD = base.I32_rotl(gz-c6, gK)
	gL = *(*int32)(unsafe.Add(a, uint32(aD&p<<(uint(q)%32))+uint32(_consts[36])))
	gM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(n)%32))&c)+uint32(_consts[34])))
	gN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(r)%32))&c)+uint32(_consts[37])))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(o)%32))&c)+uint32(_consts[35])))
	c7 = gL + gM ^ gN - gO ^ c5
	gP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aE = base.I32_rotl(c7+gP, gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(aE&p<<(uint(q)%32))+uint32(_consts[36])))
	gS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(n)%32))&c)+uint32(_consts[34])))
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(r)%32))&c)+uint32(_consts[37])))
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(o)%32))&c)+uint32(_consts[35])))
	c8 = gR ^ gS - gT + gU ^ c6
	gV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	aF = base.I32_rotl(c8^gV, gW)
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(o)%32))&c)+uint32(_consts[35])))
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(r)%32))&c)+uint32(_consts[37])))
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(n)%32))&c)+uint32(_consts[34])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aF&p<<(uint(q)%32))+uint32(_consts[36])))
	c9 = gX ^ (gY + (gZ - g0)) ^ c7
	g1 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aG = base.I32_rotl(gy-c9, g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(aG&p<<(uint(q)%32))+uint32(_consts[36])))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(n)%32))&c)+uint32(_consts[34])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(r)%32))&c)+uint32(_consts[37])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(o)%32))&c)+uint32(_consts[35])))
	da = g2 + g3 ^ g4 - g5 ^ c8
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	aH = base.I32_rotl(da+g6, g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(aH&p<<(uint(q)%32))+uint32(_consts[36])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(n)%32))&c)+uint32(_consts[34])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(r)%32))&c)+uint32(_consts[37])))
	hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(o)%32))&c)+uint32(_consts[35])))
	db = g8 ^ g9 - ha + hb ^ c9
	hc = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	aI = base.I32_rotl(db^hc, hd)
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(o)%32))&c)+uint32(_consts[35])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(r)%32))&c)+uint32(_consts[37])))
	hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(n)%32))&c)+uint32(_consts[34])))
	hh = *(*int32)(unsafe.Add(a, uint32(aI&p<<(uint(q)%32))+uint32(_consts[36])))
	dc = he ^ (hf + (hg - hh)) ^ da
	hi = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	aJ = base.I32_rotl(gx-dc, hi)
	hj = *(*int32)(unsafe.Add(a, uint32(aJ&p<<(uint(q)%32))+uint32(_consts[36])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(n)%32))&c)+uint32(_consts[34])))
	hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(r)%32))&c)+uint32(_consts[37])))
	hm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(o)%32))&c)+uint32(_consts[35])))
	dd = hj + hk ^ hl - hm ^ db
	hn = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	ho = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	aK = base.I32_rotl(dd+hn, ho)
	hp = *(*int32)(unsafe.Add(a, uint32(aK&p<<(uint(q)%32))+uint32(_consts[36])))
	hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(n)%32))&c)+uint32(_consts[34])))
	hr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(r)%32))&c)+uint32(_consts[37])))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(o)%32))&c)+uint32(_consts[35])))
	de = hp ^ hq - hr + hs ^ dc
	ht = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aL = base.I32_rotl(de^ht, hu)
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(o)%32))&c)+uint32(_consts[35])))
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(r)%32))&c)+uint32(_consts[37])))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(n)%32))&c)+uint32(_consts[34])))
	hy = *(*int32)(unsafe.Add(a, uint32(aL&p<<(uint(q)%32))+uint32(_consts[36])))
	bR = hv ^ (hw + (hx - hy)) ^ dd
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	aM = base.I32_rotl(gw-bR, hz)
	hA = *(*int32)(unsafe.Add(a, uint32(aM&p<<(uint(q)%32))+uint32(_consts[36])))
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(n)%32))&c)+uint32(_consts[34])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(r)%32))&c)+uint32(_consts[37])))
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(o)%32))&c)+uint32(_consts[35])))
	bS = hA + hB ^ hC - hD ^ de
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if hE != 0 {
		goto G
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aN = base.I32_rotl(hF+bS, hG)
	aO = 6
	s = 1020
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&s)+uint32(_consts[34])))
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	aP = 14
	hJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aP)%32))&s)+uint32(_consts[35])))
	aQ = 255
	aR = 2
	hK = *(*int32)(unsafe.Add(a, uint32(aN&aQ<<(uint(aR)%32))+uint32(_consts[36])))
	aS = 22
	hL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aS)%32))&s)+uint32(_consts[37])))
	df = hJ + (hK ^ hH - hL) ^ bR
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	aT = base.I32_rotl(df^hM, hN)
	hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aP)%32))&s)+uint32(_consts[35])))
	hP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aS)%32))&s)+uint32(_consts[37])))
	hQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aO)%32))&s)+uint32(_consts[34])))
	hR = *(*int32)(unsafe.Add(a, uint32(aT&aQ<<(uint(aR)%32))+uint32(_consts[36])))
	dg = bS ^ (hO ^ (hP + (hQ - hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	aU = base.I32_rotl(hI-dg, hS)
	hT = *(*int32)(unsafe.Add(a, uint32(aU&aQ<<(uint(aR)%32))+uint32(_consts[36])))
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aO)%32))&s)+uint32(_consts[34])))
	hV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aS)%32))&s)+uint32(_consts[37])))
	hW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aP)%32))&s)+uint32(_consts[35])))
	dh = hT + hU ^ hV - hW ^ df
	hX = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	hY = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aV = base.I32_rotl(dh+hX, hY)
	hZ = *(*int32)(unsafe.Add(a, uint32(aV&aQ<<(uint(aR)%32))+uint32(_consts[36])))
	h0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aO)%32))&s)+uint32(_consts[34])))
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aS)%32))&s)+uint32(_consts[37])))
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aP)%32))&s)+uint32(_consts[35])))
	di = dh
	dj = hZ ^ h0 - h1 + h2 ^ dg
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = dj
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = di
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(U)
	dk = 8
	dl = int32(uint32(T) >> (uint(dk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(dl)
	dm = 16
	dn = int32(uint32(T) >> (uint(dm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(dn)
	do = 24
	dp = int32(uint32(T) >> (uint(do) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(dp)
	dq = int32(uint32(U) >> (uint(dk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(dq)
	dr = int32(uint32(U) >> (uint(dm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(dr)
	ds = int32(uint32(U) >> (uint(do) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ds)
	dt = dl
	du = ds
	dv = dq
	dw = dn
	dx = U
	dy = T
	dz = dp
	dA = dr
I:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(du)
	eD = dy
	goto x
y:
	bQ = l0
	I = l1
	K = Z
	F = Y
	cC = aa
	az = l2
	goto C
A:
	cu = bO
	cv = bP
	goto B
D:
	cD = 8
	cE = 16
	cF = 24
	dt = int32(uint32(F) >> (uint(cD) % 32))
	du = int32(uint32(K) >> (uint(cF) % 32))
	dv = int32(uint32(K) >> (uint(cD) % 32))
	dw = int32(uint32(F) >> (uint(cE) % 32))
	dx = K
	dy = F
	dz = int32(uint32(F) >> (uint(cF) % 32))
	dA = int32(uint32(K) >> (uint(cE) % 32))
	goto I
h:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c0-1))))
	c2 = gs<<24 | cZ ^ K
	c3 = c1
	goto F
i:
	cY = cW - 1
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	cZ = gr<<16 | cV
	c0 = cY
	c1 = cX
	goto h
j:
	cU = cS - 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	cV = gq<<8 | cR
	cW = cU
	cX = cT
	goto i
k:
	cQ = cO - 1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = gp
	cS = cQ
	cT = cP
	goto j
l:
	cN = cM - 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = cN
	cP = gn<<24 | cL ^ F
	goto k
m:
	cK = cJ + cG - 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cL = gm<<16 | cI
	cM = cK
	goto l
E:
	cH = 7
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cH))))
	cI = gl << 8
	cJ = cH
	goto m
G:
	di = bR
	dj = bS
	goto H
o:
	bY = l0
	bZ = l1
	b0 = Z
	bm = l2
	d3 = aa
	b1 = Y
	goto s
q:
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aZ = base.I32_rotl(h4+bW, h5)
	a0 = 6
	t = 1020
	h6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&t)+uint32(_consts[34])))
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	a1 = 14
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a1)%32))&t)+uint32(_consts[35])))
	a2 = 255
	a3 = 2
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ&a2<<(uint(a3)%32))+uint32(_consts[36])))
	a4 = 22
	ia = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a4)%32))&t)+uint32(_consts[37])))
	dI = h8 + (h9 ^ h6 - ia) ^ dH
	ib = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	a5 = base.I32_rotl(h7-dI, ib)
	ic = *(*int32)(unsafe.Add(a, uint32(a5&a2<<(uint(a3)%32))+uint32(_consts[36])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a0)%32))&t)+uint32(_consts[34])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a4)%32))&t)+uint32(_consts[37])))
	ig = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a1)%32))&t)+uint32(_consts[35])))
	dJ = bW ^ (ic + id ^ ie - ig)
	ih = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	a6 = base.I32_rotl(dJ^ih, ii)
	ij = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a1)%32))&t)+uint32(_consts[35])))
	ik = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a4)%32))&t)+uint32(_consts[37])))
	il = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a0)%32))&t)+uint32(_consts[34])))
	im = *(*int32)(unsafe.Add(a, uint32(a6&a2<<(uint(a3)%32))+uint32(_consts[36])))
	dK = ij ^ (ik + (il - im)) ^ dI
	in = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	io = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	a7 = base.I32_rotl(dK+in, io)
	ip = *(*int32)(unsafe.Add(a, uint32(a7&a2<<(uint(a3)%32))+uint32(_consts[36])))
	iq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a0)%32))&t)+uint32(_consts[34])))
	ir = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a4)%32))&t)+uint32(_consts[37])))
	is = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a1)%32))&t)+uint32(_consts[35])))
	bX = ip ^ iq - ir + is ^ dJ
	dL = dK
	goto r
t:
	O = b0
	P = b1
	goto g
u:
	jM = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	jN = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	bq = base.I32_rotl(jM+b4, jN)
	br = 6
	z = 1020
	jO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(br)%32))&z)+uint32(_consts[34])))
	jP = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	bs = 14
	jQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bs)%32))&z)+uint32(_consts[35])))
	bt = 255
	bu = 2
	jR = *(*int32)(unsafe.Add(a, uint32(bq&bt<<(uint(bu)%32))+uint32(_consts[36])))
	bv = 22
	jS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bv)%32))&z)+uint32(_consts[37])))
	d8 = jQ + (jR ^ jO - jS) ^ d7
	jT = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	bw = base.I32_rotl(jP-d8, jT)
	jU = *(*int32)(unsafe.Add(a, uint32(bw&bt<<(uint(bu)%32))+uint32(_consts[36])))
	jV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(br)%32))&z)+uint32(_consts[34])))
	jW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bv)%32))&z)+uint32(_consts[37])))
	jX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bs)%32))&z)+uint32(_consts[35])))
	d9 = b4 ^ (jU + jV ^ jW - jX)
	jY = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	jZ = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	bx = base.I32_rotl(d9^jY, jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bs)%32))&z)+uint32(_consts[35])))
	j1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bv)%32))&z)+uint32(_consts[37])))
	j2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(br)%32))&z)+uint32(_consts[34])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bx&bt<<(uint(bu)%32))+uint32(_consts[36])))
	ea = j0 ^ (j1 + (j2 - j3)) ^ d8
	j4 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	j5 = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	by = base.I32_rotl(ea+j4, j5)
	j6 = *(*int32)(unsafe.Add(a, uint32(by&bt<<(uint(bu)%32))+uint32(_consts[36])))
	j7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(br)%32))&z)+uint32(_consts[34])))
	j8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bv)%32))&z)+uint32(_consts[37])))
	j9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bs)%32))&z)+uint32(_consts[35])))
	b5 = j6 ^ j7 - j8 + j9 ^ d9
	eb = ea
	goto v
a:
	lr = int32(uint32(bL) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ez-1))) = uint8(lr)
	O = b3
	P = b2
	goto g
b:
	ey = ex - 1
	lq = int32(uint32(bL) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(lq)
	ez = ey
	goto a
c:
	ew = ev - 1
	lp = int32(uint32(bL) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(lp)
	ex = ew
	goto b
d:
	eu = et - 1
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(bL)
	ev = eu
	goto c
e:
	es = er - 1
	lo = int32(uint32(b6) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(lo)
	et = es
	goto d
f:
	eq = en + ep - 1
	ln = int32(uint32(b6) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(ln)
	er = eq
	goto e
w:
	eo = 7
	lm = int32(uint32(b6) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(en+eo))) = uint8(lm)
	ep = eo
	goto f
}
func Fn11338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	J := m.StepsLeft
	a := m.M
	var da, j, bF, a9, bs, bG, ba, bH, bb, bc, bd, G, bI, bJ, bK, bL int32
	var be, bt, bM, bN, bf, b, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, Q, k, f, dr, l, ds, n, dt, o, p int32
	var du, dv, dw, R, dx, dy, dz, dA, S, dB, dC, dD, dE, T, dF, dG int32
	var dH, dI, U, dJ, dK, dL, dM, V, dN, dO, dP, dQ, W, dR, dS, dT int32
	var dU, X, dV, dW, dX, dY, Y, dZ, d0, d1, d2, Z, d3, d4, d5, d6 int32
	var aa, d7, d8, d9, ea, ab, eb, ec, ed, ee, ac, ef, eg, eh, ei, ad int32
	var ej, ek, el, em, ae, en, eo, ep, eq, af, er, es, et, eu, ev, ew int32
	var bO, L, N, ag, ex, bP, ey, bQ, ez, eA, eB, eC, bR, bS, bT, bu int32
	var I, K, F, bU, bg, bV, bW, bX, ah, bY, ai, bZ, eD, b0, b1, b2 int32
	var eE, b3, b4, b5, eF, b6, b7, b8, eG, b9, ca, cb, cc, eH, cd, ce int32
	var cf, cg, eI, ch, ci, cj, eJ, ck, cl, bh, c, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, aj, q, g, e0, r int32
	var e1, s, e2, t, u, e3, e4, e5, ak, e6, e7, e8, e9, al, fa, fb int32
	var fc, fd, am, fe, ff, fg, fh, an, fi, fj, fk, fl, ao, fm, fn, fo int32
	var fp, ap, fq, fr, fs, ft, aq, fu, fv, fw, fx, ar, fy, fz, fA, fB int32
	var as, fC, fD, fE, fF, at, fG, fH, fI, fJ, au, fK, fL, fM, fN, av int32
	var fO, fP, fQ, fR, aw, fS, fT, fU, fV, ax, fW, fX, fY, fZ, ay, f0 int32
	var f1, f2, f3, f4, f5, az, aA, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, bi, H, cD, cE, cF, cG, bj, bv int32
	var cH, bw, cI, bx, bk, d, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, aB, v, h, gm, w, gn, x, gp, y, z int32
	var gq, gr, gs, aC, gt, gu, gv, gw, aD, gx, gy, gz, gA, aE, gB, gC int32
	var gD, gE, aF, gF, gG, gH, gI, aG, gJ, gK, gL, gM, aH, gN, gO, gP int32
	var gQ, aI, gR, gS, gT, gU, aJ, gV, gW, gX, gY, aK, gZ, g0, g1, g2 int32
	var aL, g3, g4, g5, g6, aM, g7, g8, g9, ha, aN, hb, hc, hd, he, aO int32
	var hf, hg, hh, hi, aP, hj, hk, hl, hm, aQ, hn, ho, hp, hq, hr, hs int32
	var cJ, ht, bl, hu, bm, aR, hv, cK, hw, cL, hx, hy, hz, hA, cM, cN int32
	var cO, by, bz, bA, bn, cP, bB, bo, cQ, bp, cR, bC, cS, bD, bq, e int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var aS, A, i, hR, B, hS, C, hT, D, E, hU, hV, hW, aT, hX, hY int32
	var hZ, h0, aU, h1, h2, h3, h4, aV, h5, h6, h7, h8, aW, h9, ia, ib int32
	var ic, aX, id, ie, ig, ih, aY, ii, ij, ik, il, aZ, im, in, io, ip int32
	var a0, iq, ir, is, it, a1, iu, iv, iw, ix, a2, iy, iz, iA, iB, a3 int32
	var iC, iD, iE, iF, a4, iG, iH, iI, iJ, a5, iK, iL, iM, iN, a6, iO int32
	var iP, iQ, iR, a7, iS, iT, iU, iV, iW, iX, a8, cT, iY, bE, iZ, br int32
	var cU, i0, cV, cW, i1, cX, cY, i2, cZ, c0, c1, c2, i3, c3, c4, i4 int32
	var c5, i5, O, P, c6, i6, c7, i7, c8, i8, i9, ja, jb, c9 int32
	da = m.G0
	j = da - 16
	m.G0 = j
	bF = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a9 = 16711935
	bs = 8
	bG = 24
	ba = base.I32_rotr(bF&a9, bs) | base.I32_rotr(bF, bG)&a9
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	bb = base.I32_rotr(bH&a9, bs) | base.I32_rotr(bH, bG)&a9
	bc = l2 - bs
	if l5 != 0 {
		goto n
	}
	if l2 < 8 {
		goto o
	}
	bi = l0
	H = l1
	cD = bb
	cE = ba
	cF = l2
p:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 16711935
	bv = 8
	cH = 24
	bw = base.I32_rotr(cG&bj, bv) | base.I32_rotr(cG, cH)&bj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bw
	cI = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bx = base.I32_rotr(cI&bj, bv) | base.I32_rotr(cI, cH)&bj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bx
	bk = j + bv
	d = l3 + 72
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aB = gk ^ gl
	v = 14
	h = 1020
	gm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(v)%32))&h)+1024))
	w = 22
	gn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(w)%32))&h)))
	x = 6
	gp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(x)%32))&h)+2048))
	y = 255
	z = 2
	gq = *(*int32)(unsafe.Add(a, uint32(d+aB&y<<(uint(z)%32))+3072))
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aC = gm + gn ^ gp + gq ^ (gr ^ gs)
	gt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(v)%32))&h)+1024))
	gu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(w)%32))&h)))
	gv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(x)%32))&h)+2048))
	gw = *(*int32)(unsafe.Add(a, uint32(d+aC&y<<(uint(z)%32))+3072))
	aD = gj ^ (gt + gu ^ gv + gw) ^ aB
	gx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)+1024))
	gy = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(w)%32))&h)))
	gz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(x)%32))&h)+2048))
	gA = *(*int32)(unsafe.Add(a, uint32(d+aD&y<<(uint(z)%32))+3072))
	aE = gi ^ (gx + gy ^ gz + gA) ^ aC
	gB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)+1024))
	gC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(w)%32))&h)))
	gD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(x)%32))&h)+2048))
	gE = *(*int32)(unsafe.Add(a, uint32(d+aE&y<<(uint(z)%32))+3072))
	aF = gh ^ (gB + gC ^ gD + gE) ^ aD
	gF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)+1024))
	gG = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(w)%32))&h)))
	gH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(x)%32))&h)+2048))
	gI = *(*int32)(unsafe.Add(a, uint32(d+aF&y<<(uint(z)%32))+3072))
	aG = gg ^ (gF + gG ^ gH + gI) ^ aE
	gJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)+1024))
	gK = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(w)%32))&h)))
	gL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(x)%32))&h)+2048))
	gM = *(*int32)(unsafe.Add(a, uint32(d+aG&y<<(uint(z)%32))+3072))
	aH = gf ^ (gJ + gK ^ gL + gM) ^ aF
	gN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)+1024))
	gO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(w)%32))&h)))
	gP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(x)%32))&h)+2048))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+aH&y<<(uint(z)%32))+3072))
	aI = ge ^ (gN + gO ^ gP + gQ) ^ aG
	gR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)+1024))
	gS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(w)%32))&h)))
	gT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(x)%32))&h)+2048))
	gU = *(*int32)(unsafe.Add(a, uint32(d+aI&y<<(uint(z)%32))+3072))
	aJ = gd ^ (gR + gS ^ gT + gU) ^ aH
	gV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)+1024))
	gW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(w)%32))&h)))
	gX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(x)%32))&h)+2048))
	gY = *(*int32)(unsafe.Add(a, uint32(d+aJ&y<<(uint(z)%32))+3072))
	aK = gc ^ (gV + gW ^ gX + gY) ^ aI
	gZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)+1024))
	g0 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(w)%32))&h)))
	g1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(x)%32))&h)+2048))
	g2 = *(*int32)(unsafe.Add(a, uint32(d+aK&y<<(uint(z)%32))+3072))
	aL = gb ^ (gZ + g0 ^ g1 + g2) ^ aJ
	g3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)+1024))
	g4 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(w)%32))&h)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(x)%32))&h)+2048))
	g6 = *(*int32)(unsafe.Add(a, uint32(d+aL&y<<(uint(z)%32))+3072))
	aM = ga ^ (g3 + g4 ^ g5 + g6) ^ aK
	g7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)+1024))
	g8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(w)%32))&h)))
	g9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(x)%32))&h)+2048))
	ha = *(*int32)(unsafe.Add(a, uint32(d+aM&y<<(uint(z)%32))+3072))
	aN = f9 ^ (g7 + g8 ^ g9 + ha) ^ aL
	hb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)+1024))
	hc = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(w)%32))&h)))
	hd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(x)%32))&h)+2048))
	he = *(*int32)(unsafe.Add(a, uint32(d+aN&y<<(uint(z)%32))+3072))
	aO = f8 ^ (hb + hc ^ hd + he) ^ aM
	hf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(v)%32))&h)+1024))
	hg = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(w)%32))&h)))
	hh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(x)%32))&h)+2048))
	hi = *(*int32)(unsafe.Add(a, uint32(d+aO&y<<(uint(z)%32))+3072))
	aP = f7 ^ (hf + hg ^ hh + hi) ^ aN
	hj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(v)%32))&h)+1024))
	hk = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(w)%32))&h)))
	hl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(x)%32))&h)+2048))
	hm = *(*int32)(unsafe.Add(a, uint32(d+aP&y<<(uint(z)%32))+3072))
	aQ = f6 ^ (hj + hk ^ hl + hm) ^ aO
	hn = *(*int32)(unsafe.Add(a, uint32(d+aQ&y<<(uint(z)%32))+3072))
	ho = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(x)%32))&h)+2048))
	hp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(v)%32))&h)+1024))
	hq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(w)%32))&h)))
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hs ^ aQ
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = hr ^ (hn + (ho ^ (hq + hp))) ^ aP
	cJ = 7
	ht = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = cE ^ ht
	*(*uint8)(unsafe.Add(a, uint32(H+cJ))) = uint8(bl)
	hu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = cD ^ hu
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(bm)
	aR = 8
	hv = int32(uint32(bl) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+6))) = uint8(hv)
	cK = 16
	hw = int32(uint32(bl) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+5))) = uint8(hw)
	cL = 24
	hx = int32(uint32(bl) >> (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+4))) = uint8(hx)
	hy = int32(uint32(bm) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(hy)
	hz = int32(uint32(bm) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(hz)
	hA = int32(uint32(bm) >> (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(hA)
	cM = bi + aR
	cN = H + aR
	cO = cF - aR
	if uint32(cJ) < uint32(cO) {
		bi = cM
		H = cN
		cD = bw
		cE = bx
		cF = cO
		goto p
	}
	by = cM
	bz = cN
	bA = bw
	bn = l2 & 7
	cP = l2 - bc&-8 - 16
	bB = bx
q:
	if bn == 0 {
		goto r
	}
	bo = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bp = 16711935
	cR = 24
	bC = base.I32_rotr(cQ&bp, bo) | base.I32_rotr(cQ, cR)&bp
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bC
	cS = *(*int32)(unsafe.Add(a, uint32(by)))
	bD = base.I32_rotr(cS&bp, bo) | base.I32_rotr(cS, cR)&bp
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bD
	bq = j + bo
	e = l3 + 72
	hB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	hP = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	aS = hP ^ hQ
	A = 14
	i = 1020
	hR = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(A)%32))&i)+1024))
	B = 22
	hS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(B)%32))&i)))
	C = 6
	hT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(C)%32))&i)+2048))
	D = 255
	E = 2
	hU = *(*int32)(unsafe.Add(a, uint32(e+aS&D<<(uint(E)%32))+3072))
	hV = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aT = hR + hS ^ hT + hU ^ (hV ^ hW)
	hX = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(A)%32))&i)+1024))
	hY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(B)%32))&i)))
	hZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(C)%32))&i)+2048))
	h0 = *(*int32)(unsafe.Add(a, uint32(e+aT&D<<(uint(E)%32))+3072))
	aU = hO ^ (hX + hY ^ hZ + h0) ^ aS
	h1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(A)%32))&i)+1024))
	h2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(B)%32))&i)))
	h3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(C)%32))&i)+2048))
	h4 = *(*int32)(unsafe.Add(a, uint32(e+aU&D<<(uint(E)%32))+3072))
	aV = hN ^ (h1 + h2 ^ h3 + h4) ^ aT
	h5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)+1024))
	h6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(B)%32))&i)))
	h7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(C)%32))&i)+2048))
	h8 = *(*int32)(unsafe.Add(a, uint32(e+aV&D<<(uint(E)%32))+3072))
	aW = hM ^ (h5 + h6 ^ h7 + h8) ^ aU
	h9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)+1024))
	ia = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(B)%32))&i)))
	ib = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(C)%32))&i)+2048))
	ic = *(*int32)(unsafe.Add(a, uint32(e+aW&D<<(uint(E)%32))+3072))
	aX = hL ^ (h9 + ia ^ ib + ic) ^ aV
	id = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)+1024))
	ie = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(B)%32))&i)))
	ig = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(C)%32))&i)+2048))
	ih = *(*int32)(unsafe.Add(a, uint32(e+aX&D<<(uint(E)%32))+3072))
	aY = hK ^ (id + ie ^ ig + ih) ^ aW
	ii = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)+1024))
	ij = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(B)%32))&i)))
	ik = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(C)%32))&i)+2048))
	il = *(*int32)(unsafe.Add(a, uint32(e+aY&D<<(uint(E)%32))+3072))
	aZ = hJ ^ (ii + ij ^ ik + il) ^ aX
	im = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)+1024))
	in = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(B)%32))&i)))
	io = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(C)%32))&i)+2048))
	ip = *(*int32)(unsafe.Add(a, uint32(e+aZ&D<<(uint(E)%32))+3072))
	a0 = hI ^ (im + in ^ io + ip) ^ aY
	iq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)+1024))
	ir = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(B)%32))&i)))
	is = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(C)%32))&i)+2048))
	it = *(*int32)(unsafe.Add(a, uint32(e+a0&D<<(uint(E)%32))+3072))
	a1 = hH ^ (iq + ir ^ is + it) ^ aZ
	iu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)+1024))
	iv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(B)%32))&i)))
	iw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(C)%32))&i)+2048))
	ix = *(*int32)(unsafe.Add(a, uint32(e+a1&D<<(uint(E)%32))+3072))
	a2 = hG ^ (iu + iv ^ iw + ix) ^ a0
	iy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)+1024))
	iz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(B)%32))&i)))
	iA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(C)%32))&i)+2048))
	iB = *(*int32)(unsafe.Add(a, uint32(e+a2&D<<(uint(E)%32))+3072))
	a3 = hF ^ (iy + iz ^ iA + iB) ^ a1
	iC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)+1024))
	iD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(B)%32))&i)))
	iE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(C)%32))&i)+2048))
	iF = *(*int32)(unsafe.Add(a, uint32(e+a3&D<<(uint(E)%32))+3072))
	a4 = hE ^ (iC + iD ^ iE + iF) ^ a2
	iG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(A)%32))&i)+1024))
	iH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(B)%32))&i)))
	iI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(C)%32))&i)+2048))
	iJ = *(*int32)(unsafe.Add(a, uint32(e+a4&D<<(uint(E)%32))+3072))
	a5 = hD ^ (iG + iH ^ iI + iJ) ^ a3
	iK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(A)%32))&i)+1024))
	iL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(B)%32))&i)))
	iM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(C)%32))&i)+2048))
	iN = *(*int32)(unsafe.Add(a, uint32(e+a5&D<<(uint(E)%32))+3072))
	a6 = hC ^ (iK + iL ^ iM + iN) ^ a4
	iO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(A)%32))&i)+1024))
	iP = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(B)%32))&i)))
	iQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(C)%32))&i)+2048))
	iR = *(*int32)(unsafe.Add(a, uint32(e+a6&D<<(uint(E)%32))+3072))
	a7 = hB ^ (iO + iP ^ iQ + iR) ^ a5
	iS = *(*int32)(unsafe.Add(a, uint32(e+a7&D<<(uint(E)%32))+3072))
	iT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(C)%32))&i)+2048))
	iU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(A)%32))&i)+1024))
	iV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(B)%32))&i)))
	iW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = iX ^ a7
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = iW ^ (iS + (iT ^ (iV + iU))) ^ a6
	a8 = bz + bn
	cT = bz + cP
	iY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = iY ^ bB
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = iZ ^ bA
	switch bn - 1 {
	case 0:
		c5 = a8
		goto a
	case 1:
		c3 = a8
		goto b
	case 2:
		c1 = a8
		goto c
	case 3:
		cZ = a8
		goto d
	case 4:
		cX = a8
		goto e
	case 5:
		cV = bo
		goto f
	case 6:
		goto s
	default:
		O = bD
		P = bC
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(O)
	c6 = 8
	i6 = int32(uint32(P) >> (uint(c6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(i6)
	c7 = 16
	i7 = int32(uint32(P) >> (uint(c7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(i7)
	c8 = 24
	i8 = int32(uint32(P) >> (uint(c8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(i8)
	i9 = int32(uint32(O) >> (uint(c6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(i9)
	ja = int32(uint32(O) >> (uint(c7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(ja)
	jb = int32(uint32(O) >> (uint(c8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(jb)
	c9 = P
t:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(c9)
	m.G0 = j + 16
	m.StepsLeft = J
	return
n:
	if l2 < 8 {
		goto u
	}
	bd = l0
	G = l1
	bI = l2
	bJ = bb
	bK = ba
v:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = 16711935
	bt = 8
	bM = 24
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bJ ^ (base.I32_rotr(bL&be, bt) | base.I32_rotr(bL, bM)&be)
	bN = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = base.I32_rotr(bN&be, bt) | base.I32_rotr(bN, bM)&be ^ bK
	bf = j + bt
	b = l3 + 72
	db = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	de = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	df = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	di = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	do = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	dq = *(*int32)(unsafe.Add(a, uint32(bf)))
	Q = dp ^ dq
	k = 14
	f = 1020
	dr = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Q)>>(uint(k)%32))&f)+1024))
	l = 22
	ds = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Q)>>(uint(l)%32))&f)))
	n = 6
	dt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Q)>>(uint(n)%32))&f)+2048))
	o = 255
	p = 2
	du = *(*int32)(unsafe.Add(a, uint32(b+Q&o<<(uint(p)%32))+3072))
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	R = dr + ds ^ dt + du ^ (dv ^ dw)
	dx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(R)>>(uint(k)%32))&f)+1024))
	dy = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(R)>>(uint(l)%32))&f)))
	dz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(R)>>(uint(n)%32))&f)+2048))
	dA = *(*int32)(unsafe.Add(a, uint32(b+R&o<<(uint(p)%32))+3072))
	S = do ^ (dx + dy ^ dz + dA) ^ Q
	dB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(k)%32))&f)+1024))
	dC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(l)%32))&f)))
	dD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(n)%32))&f)+2048))
	dE = *(*int32)(unsafe.Add(a, uint32(b+S&o<<(uint(p)%32))+3072))
	T = dn ^ (dB + dC ^ dD + dE) ^ R
	dF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(k)%32))&f)+1024))
	dG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(l)%32))&f)))
	dH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(n)%32))&f)+2048))
	dI = *(*int32)(unsafe.Add(a, uint32(b+T&o<<(uint(p)%32))+3072))
	U = dm ^ (dF + dG ^ dH + dI) ^ S
	dJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(k)%32))&f)+1024))
	dK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(l)%32))&f)))
	dL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(n)%32))&f)+2048))
	dM = *(*int32)(unsafe.Add(a, uint32(b+U&o<<(uint(p)%32))+3072))
	V = dl ^ (dJ + dK ^ dL + dM) ^ T
	dN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(k)%32))&f)+1024))
	dO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(l)%32))&f)))
	dP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(n)%32))&f)+2048))
	dQ = *(*int32)(unsafe.Add(a, uint32(b+V&o<<(uint(p)%32))+3072))
	W = dk ^ (dN + dO ^ dP + dQ) ^ U
	dR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(k)%32))&f)+1024))
	dS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(l)%32))&f)))
	dT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(n)%32))&f)+2048))
	dU = *(*int32)(unsafe.Add(a, uint32(b+W&o<<(uint(p)%32))+3072))
	X = dj ^ (dR + dS ^ dT + dU) ^ V
	dV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(k)%32))&f)+1024))
	dW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(l)%32))&f)))
	dX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(n)%32))&f)+2048))
	dY = *(*int32)(unsafe.Add(a, uint32(b+X&o<<(uint(p)%32))+3072))
	Y = di ^ (dV + dW ^ dX + dY) ^ W
	dZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(k)%32))&f)+1024))
	d0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(l)%32))&f)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(n)%32))&f)+2048))
	d2 = *(*int32)(unsafe.Add(a, uint32(b+Y&o<<(uint(p)%32))+3072))
	Z = dh ^ (dZ + d0 ^ d1 + d2) ^ X
	d3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(k)%32))&f)+1024))
	d4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(l)%32))&f)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(n)%32))&f)+2048))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+Z&o<<(uint(p)%32))+3072))
	aa = dg ^ (d3 + d4 ^ d5 + d6) ^ Y
	d7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(k)%32))&f)+1024))
	d8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(l)%32))&f)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(n)%32))&f)+2048))
	ea = *(*int32)(unsafe.Add(a, uint32(b+aa&o<<(uint(p)%32))+3072))
	ab = df ^ (d7 + d8 ^ d9 + ea) ^ Z
	eb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(k)%32))&f)+1024))
	ec = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(l)%32))&f)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(n)%32))&f)+2048))
	ee = *(*int32)(unsafe.Add(a, uint32(b+ab&o<<(uint(p)%32))+3072))
	ac = de ^ (eb + ec ^ ed + ee) ^ aa
	ef = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(k)%32))&f)+1024))
	eg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(l)%32))&f)))
	eh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(n)%32))&f)+2048))
	ei = *(*int32)(unsafe.Add(a, uint32(b+ac&o<<(uint(p)%32))+3072))
	ad = dd ^ (ef + eg ^ eh + ei) ^ ab
	ej = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(k)%32))&f)+1024))
	ek = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(l)%32))&f)))
	el = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(n)%32))&f)+2048))
	em = *(*int32)(unsafe.Add(a, uint32(b+ad&o<<(uint(p)%32))+3072))
	ae = dc ^ (ej + ek ^ el + em) ^ ac
	en = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(k)%32))&f)+1024))
	eo = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(l)%32))&f)))
	ep = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(n)%32))&f)+2048))
	eq = *(*int32)(unsafe.Add(a, uint32(b+ae&o<<(uint(p)%32))+3072))
	af = db ^ (en + eo ^ ep + eq) ^ ad
	er = *(*int32)(unsafe.Add(a, uint32(b+af&o<<(uint(p)%32))+3072))
	es = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(n)%32))&f)+2048))
	et = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(k)%32))&f)+1024))
	eu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(l)%32))&f)))
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew ^ af
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ev ^ (er + (es ^ (eu + et))) ^ ae
	bO = 7
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+bO))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(N)
	ag = 8
	ex = int32(uint32(L) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+6))) = uint8(ex)
	bP = 16
	ey = int32(uint32(L) >> (uint(bP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+5))) = uint8(ey)
	bQ = 24
	ez = int32(uint32(L) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+4))) = uint8(ez)
	eA = int32(uint32(N) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+2))) = uint8(eA)
	eB = int32(uint32(N) >> (uint(bP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(eB)
	eC = int32(uint32(N) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(eC)
	bR = bd + ag
	bS = G + ag
	bT = bI - ag
	if uint32(bO) < uint32(bT) {
		bd = bR
		G = bS
		bI = bT
		bJ = N
		bK = L
		goto v
	}
	bu = bR
	I = bS
	K = N
	F = L
	bU = l2 - bc&-8 - 16
	bg = l2 & 7
w:
	if bg == 0 {
		goto x
	}
	ah = bu + bg
	bY = bu + bU
	ai = 0
	switch bg - 1 {
	case 0:
		ch = ai
		ci = ah
		cj = F
		goto h
	case 1:
		cd = ai
		ce = ah
		cf = F
		goto i
	case 2:
		b9 = ai
		ca = ah
		cb = F
		goto j
	case 3:
		b6 = ah
		b7 = F
		goto k
	case 4:
		b3 = ai
		b4 = ah
		goto l
	case 5:
		b0 = ai
		b1 = 8
		goto m
	case 6:
		goto y
	default:
		ck = K
		cl = F
	}
z:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ck
	bh = j + 8
	c = l3 + 72
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = eY ^ eZ
	q = 14
	g = 1020
	e0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>(uint(q)%32))&g)+1024))
	r = 22
	e1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>(uint(r)%32))&g)))
	s = 6
	e2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>(uint(s)%32))&g)+2048))
	t = 255
	u = 2
	e3 = *(*int32)(unsafe.Add(a, uint32(c+aj&t<<(uint(u)%32))+3072))
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ak = e0 + e1 ^ e2 + e3 ^ (e4 ^ e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(q)%32))&g)+1024))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(r)%32))&g)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(s)%32))&g)+2048))
	e9 = *(*int32)(unsafe.Add(a, uint32(c+ak&t<<(uint(u)%32))+3072))
	al = eX ^ (e6 + e7 ^ e8 + e9) ^ aj
	fa = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(q)%32))&g)+1024))
	fb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(r)%32))&g)))
	fc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(s)%32))&g)+2048))
	fd = *(*int32)(unsafe.Add(a, uint32(c+al&t<<(uint(u)%32))+3072))
	am = eW ^ (fa + fb ^ fc + fd) ^ ak
	fe = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(q)%32))&g)+1024))
	ff = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(r)%32))&g)))
	fg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(s)%32))&g)+2048))
	fh = *(*int32)(unsafe.Add(a, uint32(c+am&t<<(uint(u)%32))+3072))
	an = eV ^ (fe + ff ^ fg + fh) ^ al
	fi = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(q)%32))&g)+1024))
	fj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(r)%32))&g)))
	fk = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(s)%32))&g)+2048))
	fl = *(*int32)(unsafe.Add(a, uint32(c+an&t<<(uint(u)%32))+3072))
	ao = eU ^ (fi + fj ^ fk + fl) ^ am
	fm = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(q)%32))&g)+1024))
	fn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(r)%32))&g)))
	fo = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(s)%32))&g)+2048))
	fp = *(*int32)(unsafe.Add(a, uint32(c+ao&t<<(uint(u)%32))+3072))
	ap = eT ^ (fm + fn ^ fo + fp) ^ an
	fq = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(q)%32))&g)+1024))
	fr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(r)%32))&g)))
	fs = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(s)%32))&g)+2048))
	ft = *(*int32)(unsafe.Add(a, uint32(c+ap&t<<(uint(u)%32))+3072))
	aq = eS ^ (fq + fr ^ fs + ft) ^ ao
	fu = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(q)%32))&g)+1024))
	fv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(r)%32))&g)))
	fw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(s)%32))&g)+2048))
	fx = *(*int32)(unsafe.Add(a, uint32(c+aq&t<<(uint(u)%32))+3072))
	ar = eR ^ (fu + fv ^ fw + fx) ^ ap
	fy = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(q)%32))&g)+1024))
	fz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(r)%32))&g)))
	fA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(s)%32))&g)+2048))
	fB = *(*int32)(unsafe.Add(a, uint32(c+ar&t<<(uint(u)%32))+3072))
	as = eQ ^ (fy + fz ^ fA + fB) ^ aq
	fC = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(q)%32))&g)+1024))
	fD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(r)%32))&g)))
	fE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(s)%32))&g)+2048))
	fF = *(*int32)(unsafe.Add(a, uint32(c+as&t<<(uint(u)%32))+3072))
	at = eP ^ (fC + fD ^ fE + fF) ^ ar
	fG = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(q)%32))&g)+1024))
	fH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(r)%32))&g)))
	fI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(s)%32))&g)+2048))
	fJ = *(*int32)(unsafe.Add(a, uint32(c+at&t<<(uint(u)%32))+3072))
	au = eO ^ (fG + fH ^ fI + fJ) ^ as
	fK = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(q)%32))&g)+1024))
	fL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(r)%32))&g)))
	fM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(s)%32))&g)+2048))
	fN = *(*int32)(unsafe.Add(a, uint32(c+au&t<<(uint(u)%32))+3072))
	av = eN ^ (fK + fL ^ fM + fN) ^ at
	fO = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(q)%32))&g)+1024))
	fP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(r)%32))&g)))
	fQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(s)%32))&g)+2048))
	fR = *(*int32)(unsafe.Add(a, uint32(c+av&t<<(uint(u)%32))+3072))
	aw = eM ^ (fO + fP ^ fQ + fR) ^ au
	fS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(q)%32))&g)+1024))
	fT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(r)%32))&g)))
	fU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(s)%32))&g)+2048))
	fV = *(*int32)(unsafe.Add(a, uint32(c+aw&t<<(uint(u)%32))+3072))
	ax = eL ^ (fS + fT ^ fU + fV) ^ av
	fW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(q)%32))&g)+1024))
	fX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(r)%32))&g)))
	fY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(s)%32))&g)+2048))
	fZ = *(*int32)(unsafe.Add(a, uint32(c+ax&t<<(uint(u)%32))+3072))
	ay = eK ^ (fW + fX ^ fY + fZ) ^ aw
	f0 = *(*int32)(unsafe.Add(a, uint32(c+ay&t<<(uint(u)%32))+3072))
	f1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(s)%32))&g)+2048))
	f2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(q)%32))&g)+1024))
	f3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(r)%32))&g)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f5 ^ ay
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = f4 ^ (f0 + (f1 ^ (f3 + f2))) ^ ax
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(aA)
	cm = 8
	cn = int32(uint32(az) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(cn)
	co = 16
	cp = int32(uint32(az) >> (uint(co) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(cp)
	cq = 24
	cr = int32(uint32(az) >> (uint(cq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(cr)
	cs = int32(uint32(aA) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(cs)
	ct = int32(uint32(aA) >> (uint(co) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(ct)
	cu = int32(uint32(aA) >> (uint(cq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cu)
	cv = cn
	cw = cu
	cx = cs
	cy = cp
	cz = aA
	cA = az
	cB = cr
	cC = ct
A:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cw)
	c9 = cA
	goto t
u:
	bu = l0
	I = l1
	K = bb
	F = ba
	bU = bc
	bg = l2
	goto w
x:
	bV = 8
	bW = 16
	bX = 24
	cv = int32(uint32(F) >> (uint(bV) % 32))
	cw = int32(uint32(K) >> (uint(bX) % 32))
	cx = int32(uint32(K) >> (uint(bV) % 32))
	cy = int32(uint32(F) >> (uint(bW) % 32))
	cz = K
	cA = F
	cB = int32(uint32(F) >> (uint(bX) % 32))
	cC = int32(uint32(K) >> (uint(bW) % 32))
	goto A
h:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci-1))))
	ck = eJ<<24 | ch ^ K
	cl = cj
	goto z
i:
	cg = ce - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	ch = eI<<16 | cd
	ci = cg
	cj = cf
	goto h
j:
	cc = ca - 1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	cd = eH<<8 | b9
	ce = cc
	cf = cb
	goto i
k:
	b8 = b6 - 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	b9 = eG
	ca = b8
	cb = b7
	goto j
l:
	b5 = b4 - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = b5
	b7 = eF<<24 | b3 ^ F
	goto k
m:
	b2 = b1 + bY - 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	b3 = eE<<16 | b0
	b4 = b2
	goto l
y:
	bZ = 7
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bY+bZ))))
	b0 = eD << 8
	b1 = bZ
	goto m
o:
	by = l0
	bz = l1
	bA = bb
	bn = l2
	cP = bc
	bB = ba
	goto q
r:
	O = bA
	P = bB
	goto g
a:
	i5 = int32(uint32(br) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c5-1))) = uint8(i5)
	O = bD
	P = bC
	goto g
b:
	c4 = c3 - 1
	i4 = int32(uint32(br) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(i4)
	c5 = c4
	goto a
c:
	c2 = c1 - 1
	i3 = int32(uint32(br) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(i3)
	c3 = c2
	goto b
d:
	c0 = cZ - 1
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(br)
	c1 = c0
	goto c
e:
	cY = cX - 1
	i2 = int32(uint32(bE) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(i2)
	cZ = cY
	goto d
f:
	cW = cT + cV - 1
	i1 = int32(uint32(bE) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(i1)
	cX = cW
	goto e
s:
	cU = 7
	i0 = int32(uint32(bE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cT+cU))) = uint8(i0)
	cV = cU
	goto f
}
func Fn11356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	e := m.StepsLeft
	a := m.M
	var qK, b, ev, q, ax, ew, r, ex, s, t, u, v, ey, ez, eA, eB int32
	var w, ay, eC, eD, x, eE, eF, qL, eG, eH, eI, eJ, az, eK, eL, aA int32
	var qM, eM, eN, aB, eO, eP, aC, eQ, eR, aD, eS, eT, aE, eU, eV, eW int32
	var aF, eX, eY, y, eZ, qN, e0, e1, e2, aG, e3, e4, aH, qO, e5, e6 int32
	var aI, e7, e8, aJ, e9, fa, aK, fb, fc, aL, fd, fe, ff, aM, fg, fh int32
	var z, fi, qP, fj, fk, fl, aN, fm, fn, aO, qQ, fo, fp, aP, fq, fr int32
	var aQ, fs, ft, aR, fu, fv, aS, fw, fx, fy, aT, fz, fA, A, fB, qR int32
	var fC, fD, fE, aU, fF, fG, aV, qS, fH, fI, aW, fJ, fK, aX, fL, fM int32
	var aY, fN, fO, aZ, fP, fQ, fR, a0, fS, fT, B, fU, qT, fV, fW, fX int32
	var a1, fY, fZ, a2, qU, f0, f1, a3, f2, f3, a4, f4, f5, a5, f6, f7 int32
	var a6, f8, f9, ga, a7, gb, gc, C, gd, qV, ge, gf, gg, a8, gh, gi int32
	var a9, qW, gj, gk, ba, gl, gm, bb, gn, gp, bc, gq, gr, bd, gs, gt int32
	var gu, be, gv, gw, D, gx, qX, gy, gz, gA, bf, gB, gC, bg, qY, gD int32
	var gE, bh, gF, gG, bi, gH, gI, bj, gJ, gK, bk, gL, gM, gN, bl, gO int32
	var gP, E, gQ, qZ, gR, gS, gT, bm, gU, gV, bn, q0, gW, gX, bo, gY int32
	var gZ, bp, g0, g1, bq, g2, g3, br, g4, g5, g6, bs, g7, g8, F, g9 int32
	var ha, hb, bt, hc, hd, he, q1, q2, hf, hg, bu, hh, hi, hj, hk, hl int32
	var G, H, k, hm, I, hn, ho, hp, bv, bw, f, c, hq, J, hr, hs int32
	var ht, l, hu, n, hv, q3, hw, hx, hy, q4, hz, hA, hB, q5, hC, hD int32
	var hE, q6, hF, hG, hH, hI, q7, hJ, hK, hL, hM, q8, hN, hO, hP, q9 int32
	var hQ, hR, K, hS, hT, ra, hU, hV, hW, hX, bx, hY, hZ, by, rb, h0 int32
	var h1, bz, h2, h3, bA, h4, h5, bB, h6, h7, bC, h8, h9, ia, bD, ib int32
	var ic, L, id, rc, ie, ig, ih, bE, ii, ij, bF, rd, ik, il, bG, im int32
	var in, bH, io, ip, bI, iq, ir, bJ, is, it, iu, bK, iv, iw, N, ix int32
	var re, iy, iz, iA, bL, iB, iC, bM, rf, iD, iE, bN, iF, iG, bO, iH int32
	var iI, bP, iJ, iK, bQ, iL, iM, iN, bR, iO, iP, O, iQ, rg, iR, iS int32
	var iT, bS, iU, iV, bT, rh, iW, iX, bU, iY, iZ, bV, i0, i1, bW, i2 int32
	var i3, bX, i4, i5, i6, bY, i7, i8, P, i9, ri, ja, jb, jc, bZ, jd int32
	var je, b0, rj, jf, jg, b1, jh, ji, b2, jj, jk, b3, jl, jm, b4, jn int32
	var jo, jp, b5, jq, jr, Q, js, rk, jt, ju, jv, b6, jw, jx, b7, rl int32
	var jy, jz, b8, jA, jB, b9, jC, jD, ca, jE, jF, cb, jG, jH, jI, cc int32
	var jJ, jK, R, jL, rm, jM, jN, jO, cd, jP, jQ, ce, rn, jR, jS, cf int32
	var jT, jU, cg, jV, jW, ch, jX, jY, ci, jZ, j0, j1, cj, j2, j3, S int32
	var j4, ro, j5, j6, j7, ck, j8, j9, cl, rp, ka, kb, cm, kc, kd, cn int32
	var ke, kf, co, kg, kh, cp, ki, kj, kk, cq, kl, km, T, kn, ko, kp int32
	var cr, kq, kr, ks, rq, rr, kt, ku, cs, kv, kw, kx, ky, kz, g, U int32
	var V, W, h, kA, kB, kC, kD, kE, kF, kG, kH, kI, X, d, kJ, kK int32
	var kL, kM, Y, ct, kN, cu, kO, cv, Z, kP, kQ, rs, kR, kS, kT, kU int32
	var cw, kV, kW, cx, rt, kX, kY, cy, kZ, k0, cz, k1, k2, cA, k3, k4 int32
	var cB, k5, k6, k7, cC, k8, k9, aa, la, ru, lb, lc, ld, cD, le, lf int32
	var cE, rv, lg, lh, cF, li, lj, cG, lk, ll, cH, lm, ln, cI, lo, lp int32
	var lq, cJ, lr, ls, ab, lt, rw, lu, lv, lw, cK, lx, ly, cL, rx, lz int32
	var lA, cM, lB, lC, cN, lD, lE, cO, lF, lG, cP, lH, lI, lJ, cQ, lK int32
	var lL, ac, lM, ry, lN, lO, lP, cR, lQ, lR, cS, rz, lS, lT, cT, lU int32
	var lV, cU, lW, lX, cV, lY, lZ, cW, l6, l7, l8, cX, l9, ma, ad, mb int32
	var rA, mc, md, me, cY, mf, mg, cZ, rB, mh, mi, c0, mj, mk, c1, ml int32
	var mm, c2, mn, mo, c3, mp, mq, mr, c4, ms, mt, ae, mu, rC, mv, mw int32
	var mx, c5, my, mz, c6, rD, mA, mB, c7, mC, mD, c8, mE, mF, c9, mG int32
	var mH, da, mI, mJ, mK, db, mL, mM, af, mN, rE, mO, mP, mQ, dc, mR int32
	var mS, dd, rF, mT, mU, de, mV, mW, df, mX, mY, dg, mZ, m0, dh, m1 int32
	var m2, m3, di, m4, m5, ag, m6, rG, m7, m8, m9, dj, na, nb, dk, rH int32
	var nc, nd, dl, ne, nf, dm, ng, nh, dn, ni, nj, do, nk, nl, nm, dp int32
	var nn, no, ah, np, nq, nr, dq, ns, nt, nu, rI, rJ, nv, nw, dr, nx int32
	var ny, nz, nA, nB, nC, rK, ai, rL, aj, o, rM, nD, rN, nE, rO, rP int32
	var rQ, rR, nF, nG, nH, ds, dt, du, ak, nI, dv, al, nJ, am, nK, dw int32
	var nL, dx, an, nM, nN, rS, nO, nP, nQ, nR, dy, nS, nT, dz, rT, nU int32
	var nV, dA, nW, nX, dB, nY, nZ, dC, n0, n1, dD, n2, n3, n4, dE, n5 int32
	var n6, ao, n7, rU, n8, n9, oa, dF, ob, oc, dG, rV, od, oe, dH, of int32
	var og, dI, oh, oi, dJ, oj, ok, dK, ol, om, on, dL, oo, op, ap, oq int32
	var rW, or, os, ot, dM, ou, ov, dN, rX, ow, ox, dO, oy, oz, dP, oA int32
	var oB, dQ, oC, oD, dR, oE, oF, oG, dS, oH, oI, aq, oJ, rY, oK, oL int32
	var oM, dT, oN, oO, dU, rZ, oP, oQ, dV, oR, oS, dW, oT, oU, dX, oV int32
	var oW, dY, oX, oY, oZ, dZ, o0, o1, ar, o2, r0, o3, o4, o5, d0, o6 int32
	var o7, d1, r1, o8, o9, d2, pa, pb, d3, pc, pd, d4, pe, pf, d5, pg int32
	var ph, pi, d6, pj, pk, as, pl, r2, pm, pn, po, d7, pp, pq, d8, r3 int32
	var pr, ps, d9, pt, pu, ea, pv, pw, eb, px, py, ec, pz, pA, pB, ed int32
	var pC, pD, at, pE, r4, pF, pG, pH, ee, pI, pJ, ef, r5, pK, pL, eg int32
	var pM, pN, eh, pO, pP, ei, pQ, pR, ej, pS, pT, pU, ek, pV, pW, au int32
	var pX, r6, pY, pZ, p0, el, p1, p2, em, r7, p3, p4, en, p5, p6, eo int32
	var p7, p8, ep, p9, qa, eq, qb, qc, qd, er, qe, qf, av, qg, qh, qi int32
	var es, qj, qk, ql, r8, r9, qm, qn, et, qo, qp, qq, qr, qs, p, qt int32
	var sa, eu, sb, aw, qu, sc, qv, qw, sd, qx, qy, se, qz, qA, qB, qC int32
	var sf, qD, qE, sg, qF, sh, i, j, qG, si, qH, sj, qI, sk, sl, sm int32
	var sn, qJ int32
	qK = m.G0
	b = qK - 16
	m.G0 = b
	ev = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	q = 16711935
	ax = 8
	ew = 24
	r = base.I32_rotr(ev&q, ax) | base.I32_rotr(ev, ew)&q
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	s = base.I32_rotr(ex&q, ax) | base.I32_rotr(ex, ew)&q
	t = l2 - ax
	if l5 != 0 {
		goto n
	}
	if l2 < 8 {
		goto o
	}
	X = l0
	d = l1
	kJ = s
	kK = r
	kL = l2
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	kM = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 16711935
	ct = 8
	kN = 24
	cu = base.I32_rotr(kM&Y, ct) | base.I32_rotr(kM, kN)&Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	kO = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cv = base.I32_rotr(kO&Y, ct) | base.I32_rotr(kO, kN)&Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	Z = b + ct
	kP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kQ = 16
	rs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(l3)))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)))
	kU = int32(uint32(kT) >> (uint(kQ) % 32))
	cw = kS * kU
	if cw != 0 {
		goto q
	}
	cx = 1 - (kU + kS)
r:
	rt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kX = rt + int32(uint32(kP)>>(uint(kQ)%32))
	kY = (cx ^ kX) & 65535
	cy = kR * kY
	if cy != 0 {
		goto s
	}
	cz = 1 - (kY + kR)
t:
	k1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	k2 = kP & 65535
	cA = k1 * k2
	if cA != 0 {
		goto u
	}
	cB = 1 - (k1 + k2)
v:
	k5 = kT + rs
	k6 = (cz + (cB ^ k5)) & 65535
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cC = k6 * k7
	if cC != 0 {
		goto w
	}
	aa = 1 - (k7 + k6)
x:
	la = aa + cz
	ru = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	lc = (aa ^ cx) & 65535
	ld = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cD = lc * ld
	if cD != 0 {
		goto y
	}
	cE = 1 - (ld + lc)
z:
	rv = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	lg = rv + (k5 ^ la)
	lh = (cE ^ lg) & 65535
	cF = lb * lh
	if cF != 0 {
		goto A
	}
	cG = 1 - (lh + lb)
B:
	lk = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ll = (cB ^ la) & 65535
	cH = lk * ll
	if cH != 0 {
		goto C
	}
	cI = 1 - (lk + ll)
D:
	lo = ru + (aa ^ kX)
	lp = (cG + (cI ^ lo)) & 65535
	lq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	cJ = lp * lq
	if cJ != 0 {
		goto E
	}
	ab = 1 - (lq + lp)
F:
	lt = ab + cG
	rw = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	lv = (ab ^ cE) & 65535
	lw = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	cK = lv * lw
	if cK != 0 {
		goto G
	}
	cL = 1 - (lw + lv)
H:
	rx = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	lz = rx + (lo ^ lt)
	lA = (cL ^ lz) & 65535
	cM = lu * lA
	if cM != 0 {
		goto I
	}
	cN = 1 - (lA + lu)
J:
	lD = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	lE = (cI ^ lt) & 65535
	cO = lD * lE
	if cO != 0 {
		goto K
	}
	cP = 1 - (lD + lE)
L:
	lH = rw + (ab ^ lg)
	lI = (cN + (cP ^ lH)) & 65535
	lJ = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	cQ = lI * lJ
	if cQ != 0 {
		goto M
	}
	ac = 1 - (lJ + lI)
N:
	lM = ac + cN
	ry = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	lN = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	lO = (ac ^ cL) & 65535
	lP = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	cR = lO * lP
	if cR != 0 {
		goto O
	}
	cS = 1 - (lP + lO)
P:
	rz = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	lS = rz + (lH ^ lM)
	lT = (cS ^ lS) & 65535
	cT = lN * lT
	if cT != 0 {
		goto Q
	}
	cU = 1 - (lT + lN)
R:
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	lX = (cP ^ lM) & 65535
	cV = lW * lX
	if cV != 0 {
		goto S
	}
	cW = 1 - (lW + lX)
T:
	l6 = ry + (ac ^ lz)
	l7 = (cU + (cW ^ l6)) & 65535
	l8 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	cX = l7 * l8
	if cX != 0 {
		goto U
	}
	ad = 1 - (l8 + l7)
V:
	mb = ad + cU
	rA = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	mc = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	md = (ad ^ cS) & 65535
	me = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	cY = md * me
	if cY != 0 {
		goto W
	}
	cZ = 1 - (me + md)
X:
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	mh = rB + (l6 ^ mb)
	mi = (cZ ^ mh) & 65535
	c0 = mc * mi
	if c0 != 0 {
		goto Y
	}
	c1 = 1 - (mi + mc)
Z:
	ml = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	mm = (cW ^ mb) & 65535
	c2 = ml * mm
	if c2 != 0 {
		goto aa
	}
	c3 = 1 - (ml + mm)
ab:
	mp = rA + (ad ^ lS)
	mq = (c1 + (c3 ^ mp)) & 65535
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	c4 = mq * mr
	if c4 != 0 {
		goto ac
	}
	ae = 1 - (mr + mq)
ad:
	mu = ae + c1
	rC = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	mv = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	mw = (ae ^ cZ) & 65535
	mx = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	c5 = mw * mx
	if c5 != 0 {
		goto ae
	}
	c6 = 1 - (mx + mw)
af:
	rD = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	mA = rD + (mp ^ mu)
	mB = (c6 ^ mA) & 65535
	c7 = mv * mB
	if c7 != 0 {
		goto ag
	}
	c8 = 1 - (mB + mv)
ah:
	mE = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	mF = (c3 ^ mu) & 65535
	c9 = mE * mF
	if c9 != 0 {
		goto ai
	}
	da = 1 - (mE + mF)
aj:
	mI = rC + (ae ^ mh)
	mJ = (c8 + (da ^ mI)) & 65535
	mK = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	db = mJ * mK
	if db != 0 {
		goto ak
	}
	af = 1 - (mK + mJ)
al:
	mN = af + c8
	rE = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	mO = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	mP = (af ^ c6) & 65535
	mQ = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	dc = mP * mQ
	if dc != 0 {
		goto am
	}
	dd = 1 - (mQ + mP)
an:
	rF = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	mT = rF + (mI ^ mN)
	mU = (dd ^ mT) & 65535
	de = mO * mU
	if de != 0 {
		goto ao
	}
	df = 1 - (mU + mO)
ap:
	mX = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	mY = (da ^ mN) & 65535
	dg = mX * mY
	if dg != 0 {
		goto aq
	}
	dh = 1 - (mX + mY)
ar:
	m1 = rE + (af ^ mA)
	m2 = (df + (dh ^ m1)) & 65535
	m3 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	di = m2 * m3
	if di != 0 {
		goto as
	}
	ag = 1 - (m3 + m2)
at:
	m6 = ag + df
	rG = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	m7 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	m8 = (ag ^ dd) & 65535
	m9 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	dj = m8 * m9
	if dj != 0 {
		goto au
	}
	dk = 1 - (m9 + m8)
av:
	rH = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	nc = rH + (m1 ^ m6)
	nd = (dk ^ nc) & 65535
	dl = m7 * nd
	if dl != 0 {
		goto aw
	}
	dm = 1 - (nd + m7)
ax:
	ng = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	nh = (dh ^ m6) & 65535
	dn = ng * nh
	if dn != 0 {
		goto ay
	}
	do = 1 - (ng + nh)
az:
	nk = rG + (ag ^ mT)
	nl = (dm + (do ^ nk)) & 65535
	nm = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	dp = nl * nm
	if dp != 0 {
		goto aA
	}
	ah = 1 - (nm + nl)
aB:
	np = ah + dm
	nq = (ah ^ dk) & 65535
	nr = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	dq = nq * nr
	if dq != 0 {
		goto aC
	}
	nu = 1 - (nr + nq)
aD:
	rI = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rJ = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	nv = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	nw = (do ^ np) & 65535
	dr = nv * nw
	if dr != 0 {
		goto aE
	}
	nz = 1 - (nw + nv)
aF:
	nA = 65535
	nB = 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = nz&nA | (rI+(ah^nc))<<(uint(nB)%32)
	*(*int32)(unsafe.Add(a, uint32(Z))) = (rJ+(np^nk))&nA | nu<<(uint(nB)%32)
	nC = 7
	rK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = kK ^ rK
	*(*uint8)(unsafe.Add(a, uint32(d+nC))) = uint8(ai)
	rL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = kJ ^ rL
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aj)
	o = 8
	rM = int32(uint32(ai) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(rM)
	nD = 16
	rN = int32(uint32(ai) >> (uint(nD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(rN)
	nE = 24
	rO = int32(uint32(ai) >> (uint(nE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(rO)
	rP = int32(uint32(aj) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(rP)
	rQ = int32(uint32(aj) >> (uint(nD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(rQ)
	rR = int32(uint32(aj) >> (uint(nE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rR)
	nF = X + o
	nG = d + o
	nH = kL - o
	if uint32(nC) < uint32(nH) {
		X = nF
		d = nG
		kJ = cu
		kK = cv
		kL = nH
		goto p
	}
	ds = nF
	dt = nG
	du = cu
	ak = l2 & 7
	nI = l2 - t&-8 - 16
	dv = cv
aG:
	if ak == 0 {
		goto aH
	}
	al = 8
	nJ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	am = 16711935
	nK = 24
	dw = base.I32_rotr(nJ&am, al) | base.I32_rotr(nJ, nK)&am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	nL = *(*int32)(unsafe.Add(a, uint32(ds)))
	dx = base.I32_rotr(nL&am, al) | base.I32_rotr(nL, nK)&am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	an = b + al
	nM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nN = 16
	rS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(l3)))
	nQ = *(*int32)(unsafe.Add(a, uint32(an)))
	nR = int32(uint32(nQ) >> (uint(nN) % 32))
	dy = nP * nR
	if dy != 0 {
		goto aI
	}
	dz = 1 - (nR + nP)
aJ:
	rT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	nU = rT + int32(uint32(nM)>>(uint(nN)%32))
	nV = (dz ^ nU) & 65535
	dA = nO * nV
	if dA != 0 {
		goto aK
	}
	dB = 1 - (nV + nO)
aL:
	nY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nZ = nM & 65535
	dC = nY * nZ
	if dC != 0 {
		goto aM
	}
	dD = 1 - (nY + nZ)
aN:
	n2 = nQ + rS
	n3 = (dB + (dD ^ n2)) & 65535
	n4 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dE = n3 * n4
	if dE != 0 {
		goto aO
	}
	ao = 1 - (n4 + n3)
aP:
	n7 = ao + dB
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	n8 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	n9 = (ao ^ dz) & 65535
	oa = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dF = n9 * oa
	if dF != 0 {
		goto aQ
	}
	dG = 1 - (oa + n9)
aR:
	rV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	od = rV + (n2 ^ n7)
	oe = (dG ^ od) & 65535
	dH = n8 * oe
	if dH != 0 {
		goto aS
	}
	dI = 1 - (oe + n8)
aT:
	oh = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	oi = (dD ^ n7) & 65535
	dJ = oh * oi
	if dJ != 0 {
		goto aU
	}
	dK = 1 - (oh + oi)
aV:
	ol = rU + (ao ^ nU)
	om = (dI + (dK ^ ol)) & 65535
	on = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	dL = om * on
	if dL != 0 {
		goto aW
	}
	ap = 1 - (on + om)
aX:
	oq = ap + dI
	rW = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	or = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	os = (ap ^ dG) & 65535
	ot = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	dM = os * ot
	if dM != 0 {
		goto aY
	}
	dN = 1 - (ot + os)
aZ:
	rX = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	ow = rX + (ol ^ oq)
	ox = (dN ^ ow) & 65535
	dO = or * ox
	if dO != 0 {
		goto a0
	}
	dP = 1 - (ox + or)
a1:
	oA = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	oB = (dK ^ oq) & 65535
	dQ = oA * oB
	if dQ != 0 {
		goto a2
	}
	dR = 1 - (oA + oB)
a3:
	oE = rW + (ap ^ od)
	oF = (dP + (dR ^ oE)) & 65535
	oG = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	dS = oF * oG
	if dS != 0 {
		goto a4
	}
	aq = 1 - (oG + oF)
a5:
	oJ = aq + dP
	rY = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	oK = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	oL = (aq ^ dN) & 65535
	oM = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	dT = oL * oM
	if dT != 0 {
		goto a6
	}
	dU = 1 - (oM + oL)
a7:
	rZ = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	oP = rZ + (oE ^ oJ)
	oQ = (dU ^ oP) & 65535
	dV = oK * oQ
	if dV != 0 {
		goto a8
	}
	dW = 1 - (oQ + oK)
a9:
	oT = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	oU = (dR ^ oJ) & 65535
	dX = oT * oU
	if dX != 0 {
		goto ba
	}
	dY = 1 - (oT + oU)
bb:
	oX = rY + (aq ^ ow)
	oY = (dW + (dY ^ oX)) & 65535
	oZ = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	dZ = oY * oZ
	if dZ != 0 {
		goto bc
	}
	ar = 1 - (oZ + oY)
bd:
	o2 = ar + dW
	r0 = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	o3 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	o4 = (ar ^ dU) & 65535
	o5 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	d0 = o4 * o5
	if d0 != 0 {
		goto be
	}
	d1 = 1 - (o5 + o4)
bf:
	r1 = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	o8 = r1 + (oX ^ o2)
	o9 = (d1 ^ o8) & 65535
	d2 = o3 * o9
	if d2 != 0 {
		goto bg
	}
	d3 = 1 - (o9 + o3)
bh:
	pc = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	pd = (dY ^ o2) & 65535
	d4 = pc * pd
	if d4 != 0 {
		goto bi
	}
	d5 = 1 - (pc + pd)
bj:
	pg = r0 + (ar ^ oP)
	ph = (d3 + (d5 ^ pg)) & 65535
	pi = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	d6 = ph * pi
	if d6 != 0 {
		goto bk
	}
	as = 1 - (pi + ph)
bl:
	pl = as + d3
	r2 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	pm = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	pn = (as ^ d1) & 65535
	po = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	d7 = pn * po
	if d7 != 0 {
		goto bm
	}
	d8 = 1 - (po + pn)
bn:
	r3 = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	pr = r3 + (pg ^ pl)
	ps = (d8 ^ pr) & 65535
	d9 = pm * ps
	if d9 != 0 {
		goto bo
	}
	ea = 1 - (ps + pm)
bp:
	pv = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	pw = (d5 ^ pl) & 65535
	eb = pv * pw
	if eb != 0 {
		goto bq
	}
	ec = 1 - (pv + pw)
br:
	pz = r2 + (as ^ o8)
	pA = (ea + (ec ^ pz)) & 65535
	pB = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	ed = pA * pB
	if ed != 0 {
		goto bs
	}
	at = 1 - (pB + pA)
bt:
	pE = at + ea
	r4 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	pF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	pG = (at ^ d8) & 65535
	pH = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	ee = pG * pH
	if ee != 0 {
		goto bu
	}
	ef = 1 - (pH + pG)
bv:
	r5 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	pK = r5 + (pz ^ pE)
	pL = (ef ^ pK) & 65535
	eg = pF * pL
	if eg != 0 {
		goto bw
	}
	eh = 1 - (pL + pF)
bx:
	pO = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	pP = (ec ^ pE) & 65535
	ei = pO * pP
	if ei != 0 {
		goto by
	}
	ej = 1 - (pO + pP)
bz:
	pS = r4 + (at ^ pr)
	pT = (eh + (ej ^ pS)) & 65535
	pU = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ek = pT * pU
	if ek != 0 {
		goto bA
	}
	au = 1 - (pU + pT)
bB:
	pX = au + eh
	r6 = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	pY = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	pZ = (au ^ ef) & 65535
	p0 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	el = pZ * p0
	if el != 0 {
		goto bC
	}
	em = 1 - (p0 + pZ)
bD:
	r7 = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	p3 = r7 + (pS ^ pX)
	p4 = (em ^ p3) & 65535
	en = pY * p4
	if en != 0 {
		goto bE
	}
	eo = 1 - (p4 + pY)
bF:
	p7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	p8 = (ej ^ pX) & 65535
	ep = p7 * p8
	if ep != 0 {
		goto bG
	}
	eq = 1 - (p7 + p8)
bH:
	qb = r6 + (au ^ pK)
	qc = (eo + (eq ^ qb)) & 65535
	qd = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	er = qc * qd
	if er != 0 {
		goto bI
	}
	av = 1 - (qd + qc)
bJ:
	qg = av + eo
	qh = (av ^ em) & 65535
	qi = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	es = qh * qi
	if es != 0 {
		goto bK
	}
	ql = 1 - (qi + qh)
bL:
	r8 = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	r9 = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	qm = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	qn = (eq ^ qg) & 65535
	et = qm * qn
	if et != 0 {
		goto bM
	}
	qq = 1 - (qn + qm)
bN:
	qr = 65535
	qs = 16
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = qq&qr | (r8+(av^p3))<<(uint(qs)%32)
	*(*int32)(unsafe.Add(a, uint32(an))) = (r9+(qg^qb))&qr | ql<<(uint(qs)%32)
	p = dt + ak
	qt = dt + nI
	sa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eu = sa ^ dv
	sb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = sb ^ du
	switch ak - 1 {
	case 0:
		qF = p
		goto a
	case 1:
		qD = p
		goto b
	case 2:
		qB = p
		goto c
	case 3:
		qz = p
		goto d
	case 4:
		qx = p
		goto e
	case 5:
		qv = al
		goto f
	case 6:
		goto bO
	default:
		i = dx
		j = dw
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(i)
	qG = 8
	si = int32(uint32(j) >> (uint(qG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(si)
	qH = 16
	sj = int32(uint32(j) >> (uint(qH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(sj)
	qI = 24
	sk = int32(uint32(j) >> (uint(qI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(sk)
	sl = int32(uint32(i) >> (uint(qG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(sl)
	sm = int32(uint32(i) >> (uint(qH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(sm)
	sn = int32(uint32(i) >> (uint(qI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(sn)
	qJ = j
bP:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(qJ)
	m.G0 = b + 16
	m.StepsLeft = e
	return
n:
	if l2 < 8 {
		goto bQ
	}
	u = l0
	v = l1
	ey = l2
	ez = s
	eA = r
bR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 16711935
	ay = 8
	eC = 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez ^ (base.I32_rotr(eB&w, ay) | base.I32_rotr(eB, eC)&w)
	eD = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_rotr(eD&w, ay) | base.I32_rotr(eD, eC)&w ^ eA
	x = b + ay
	eE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eF = 16
	qL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	eJ = int32(uint32(eI) >> (uint(eF) % 32))
	az = eH * eJ
	if az != 0 {
		goto bS
	}
	aA = 1 - (eJ + eH)
bT:
	qM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eM = qM + int32(uint32(eE)>>(uint(eF)%32))
	eN = (aA ^ eM) & 65535
	aB = eG * eN
	if aB != 0 {
		goto bU
	}
	aC = 1 - (eN + eG)
bV:
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eR = eE & 65535
	aD = eQ * eR
	if aD != 0 {
		goto bW
	}
	aE = 1 - (eQ + eR)
bX:
	eU = eI + qL
	eV = (aC + (aE ^ eU)) & 65535
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aF = eV * eW
	if aF != 0 {
		goto bY
	}
	y = 1 - (eW + eV)
bZ:
	eZ = y + aC
	qN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	e1 = (y ^ aA) & 65535
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = e1 * e2
	if aG != 0 {
		goto b0
	}
	aH = 1 - (e2 + e1)
b1:
	qO = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e5 = qO + (eU ^ eZ)
	e6 = (aH ^ e5) & 65535
	aI = e0 * e6
	if aI != 0 {
		goto b2
	}
	aJ = 1 - (e6 + e0)
b3:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	fa = (aE ^ eZ) & 65535
	aK = e9 * fa
	if aK != 0 {
		goto b4
	}
	aL = 1 - (e9 + fa)
b5:
	fd = qN + (y ^ eM)
	fe = (aJ + (aL ^ fd)) & 65535
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aM = fe * ff
	if aM != 0 {
		goto b6
	}
	z = 1 - (ff + fe)
b7:
	fi = z + aJ
	qP = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	fk = (z ^ aH) & 65535
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	aN = fk * fl
	if aN != 0 {
		goto b8
	}
	aO = 1 - (fl + fk)
b9:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	fo = qQ + (fd ^ fi)
	fp = (aO ^ fo) & 65535
	aP = fj * fp
	if aP != 0 {
		goto ca
	}
	aQ = 1 - (fp + fj)
cb:
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	ft = (aL ^ fi) & 65535
	aR = fs * ft
	if aR != 0 {
		goto cc
	}
	aS = 1 - (fs + ft)
cd:
	fw = qP + (z ^ e5)
	fx = (aQ + (aS ^ fw)) & 65535
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	aT = fx * fy
	if aT != 0 {
		goto ce
	}
	A = 1 - (fy + fx)
cf:
	fB = A + aQ
	qR = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	fD = (A ^ aO) & 65535
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	aU = fD * fE
	if aU != 0 {
		goto cg
	}
	aV = 1 - (fE + fD)
ch:
	qS = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	fH = qS + (fw ^ fB)
	fI = (aV ^ fH) & 65535
	aW = fC * fI
	if aW != 0 {
		goto ci
	}
	aX = 1 - (fI + fC)
cj:
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	fM = (aS ^ fB) & 65535
	aY = fL * fM
	if aY != 0 {
		goto ck
	}
	aZ = 1 - (fL + fM)
cl:
	fP = qR + (A ^ fo)
	fQ = (aX + (aZ ^ fP)) & 65535
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	a0 = fQ * fR
	if a0 != 0 {
		goto cm
	}
	B = 1 - (fR + fQ)
cn:
	fU = B + aX
	qT = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	fW = (B ^ aV) & 65535
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	a1 = fW * fX
	if a1 != 0 {
		goto co
	}
	a2 = 1 - (fX + fW)
cp:
	qU = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	f0 = qU + (fP ^ fU)
	f1 = (a2 ^ f0) & 65535
	a3 = fV * f1
	if a3 != 0 {
		goto cq
	}
	a4 = 1 - (f1 + fV)
cr:
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	f5 = (aZ ^ fU) & 65535
	a5 = f4 * f5
	if a5 != 0 {
		goto cs
	}
	a6 = 1 - (f4 + f5)
ct:
	f8 = qT + (B ^ fH)
	f9 = (a4 + (a6 ^ f8)) & 65535
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	a7 = f9 * ga
	if a7 != 0 {
		goto cu
	}
	C = 1 - (ga + f9)
cv:
	gd = C + a4
	qV = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	gf = (C ^ a2) & 65535
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	a8 = gf * gg
	if a8 != 0 {
		goto cw
	}
	a9 = 1 - (gg + gf)
cx:
	qW = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	gj = qW + (f8 ^ gd)
	gk = (a9 ^ gj) & 65535
	ba = ge * gk
	if ba != 0 {
		goto cy
	}
	bb = 1 - (gk + ge)
cz:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	gp = (a6 ^ gd) & 65535
	bc = gn * gp
	if bc != 0 {
		goto cA
	}
	bd = 1 - (gn + gp)
cB:
	gs = qV + (C ^ f0)
	gt = (bb + (bd ^ gs)) & 65535
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	be = gt * gu
	if be != 0 {
		goto cC
	}
	D = 1 - (gu + gt)
cD:
	gx = D + bb
	qX = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	gz = (D ^ a9) & 65535
	gA = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	bf = gz * gA
	if bf != 0 {
		goto cE
	}
	bg = 1 - (gA + gz)
cF:
	qY = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gD = qY + (gs ^ gx)
	gE = (bg ^ gD) & 65535
	bh = gy * gE
	if bh != 0 {
		goto cG
	}
	bi = 1 - (gE + gy)
cH:
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	gI = (bd ^ gx) & 65535
	bj = gH * gI
	if bj != 0 {
		goto cI
	}
	bk = 1 - (gH + gI)
cJ:
	gL = qX + (D ^ gj)
	gM = (bi + (bk ^ gL)) & 65535
	gN = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	bl = gM * gN
	if bl != 0 {
		goto cK
	}
	E = 1 - (gN + gM)
cL:
	gQ = E + bi
	qZ = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	gR = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	gS = (E ^ bg) & 65535
	gT = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	bm = gS * gT
	if bm != 0 {
		goto cM
	}
	bn = 1 - (gT + gS)
cN:
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	gW = q0 + (gL ^ gQ)
	gX = (bn ^ gW) & 65535
	bo = gR * gX
	if bo != 0 {
		goto cO
	}
	bp = 1 - (gX + gR)
cP:
	g0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	g1 = (bk ^ gQ) & 65535
	bq = g0 * g1
	if bq != 0 {
		goto cQ
	}
	br = 1 - (g0 + g1)
cR:
	g4 = qZ + (E ^ gD)
	g5 = (bp + (br ^ g4)) & 65535
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	bs = g5 * g6
	if bs != 0 {
		goto cS
	}
	F = 1 - (g6 + g5)
cT:
	g9 = F + bp
	ha = (F ^ bn) & 65535
	hb = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	bt = ha * hb
	if bt != 0 {
		goto cU
	}
	he = 1 - (hb + ha)
cV:
	q1 = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	q2 = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	hg = (br ^ g9) & 65535
	bu = hf * hg
	if bu != 0 {
		goto cW
	}
	hj = 1 - (hg + hf)
cX:
	hk = 65535
	hl = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hj&hk | (q1+(F^gW))<<(uint(hl)%32)
	*(*int32)(unsafe.Add(a, uint32(x))) = (q2+(g9^g4))&hk | he<<(uint(hl)%32)
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = 16711935
	k = 8
	hm = 24
	*(*int32)(unsafe.Add(a, uint32(v))) = base.I32_rotr(G&H, k) | base.I32_rotr(G, hm)&H
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(v+4))) = base.I32_rotr(I&H, k) | base.I32_rotr(I, hm)&H
	hn = u + k
	ho = v + k
	hp = ey - k
	if 7 < uint32(hp) {
		u = hn
		v = ho
		ey = hp
		ez = G
		eA = I
		goto bR
	}
	bv = hn
	bw = ho
	f = G
	c = I
	hq = l2 - t&-8 - 16
	J = l2 & 7
cY:
	if J == 0 {
		goto cZ
	}
	l = bv + J
	hu = bv + hq
	n = 0
	switch J - 1 {
	case 0:
		hN = n
		hO = l
		hP = c
		goto h
	case 1:
		hJ = n
		hK = l
		hL = c
		goto i
	case 2:
		hF = n
		hG = l
		hH = c
		goto j
	case 3:
		hC = l
		hD = c
		goto k
	case 4:
		hz = n
		hA = l
		goto l
	case 5:
		hw = n
		hx = 8
		goto m
	case 6:
		goto c0
	default:
		hQ = f
		hR = c
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hQ
	K = b + 8
	hS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hT = 16
	ra = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(l3)))
	hW = *(*int32)(unsafe.Add(a, uint32(K)))
	hX = int32(uint32(hW) >> (uint(hT) % 32))
	bx = hV * hX
	if bx != 0 {
		goto c2
	}
	by = 1 - (hX + hV)
c3:
	rb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h0 = rb + int32(uint32(hS)>>(uint(hT)%32))
	h1 = (by ^ h0) & 65535
	bz = hU * h1
	if bz != 0 {
		goto c4
	}
	bA = 1 - (h1 + hU)
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	h5 = hS & 65535
	bB = h4 * h5
	if bB != 0 {
		goto c6
	}
	bC = 1 - (h4 + h5)
c7:
	h8 = hW + ra
	h9 = (bA + (bC ^ h8)) & 65535
	ia = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bD = h9 * ia
	if bD != 0 {
		goto c8
	}
	L = 1 - (ia + h9)
c9:
	id = L + bA
	rc = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ig = (L ^ by) & 65535
	ih = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bE = ig * ih
	if bE != 0 {
		goto da
	}
	bF = 1 - (ih + ig)
db:
	rd = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ik = rd + (h8 ^ id)
	il = (bF ^ ik) & 65535
	bG = ie * il
	if bG != 0 {
		goto dc
	}
	bH = 1 - (il + ie)
dd:
	io = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ip = (bC ^ id) & 65535
	bI = io * ip
	if bI != 0 {
		goto de
	}
	bJ = 1 - (io + ip)
df:
	is = rc + (L ^ h0)
	it = (bH + (bJ ^ is)) & 65535
	iu = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bK = it * iu
	if bK != 0 {
		goto dg
	}
	N = 1 - (iu + it)
dh:
	ix = N + bH
	re = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	iz = (N ^ bF) & 65535
	iA = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	bL = iz * iA
	if bL != 0 {
		goto di
	}
	bM = 1 - (iA + iz)
dj:
	rf = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	iD = rf + (is ^ ix)
	iE = (bM ^ iD) & 65535
	bN = iy * iE
	if bN != 0 {
		goto dk
	}
	bO = 1 - (iE + iy)
dl:
	iH = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	iI = (bJ ^ ix) & 65535
	bP = iH * iI
	if bP != 0 {
		goto dm
	}
	bQ = 1 - (iH + iI)
dn:
	iL = re + (N ^ ik)
	iM = (bO + (bQ ^ iL)) & 65535
	iN = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bR = iM * iN
	if bR != 0 {
		goto do
	}
	O = 1 - (iN + iM)
dp:
	iQ = O + bO
	rg = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	iR = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	iS = (O ^ bM) & 65535
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	bS = iS * iT
	if bS != 0 {
		goto dq
	}
	bT = 1 - (iT + iS)
dr:
	rh = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	iW = rh + (iL ^ iQ)
	iX = (bT ^ iW) & 65535
	bU = iR * iX
	if bU != 0 {
		goto ds
	}
	bV = 1 - (iX + iR)
dt:
	i0 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	i1 = (bQ ^ iQ) & 65535
	bW = i0 * i1
	if bW != 0 {
		goto du
	}
	bX = 1 - (i0 + i1)
dv:
	i4 = rg + (O ^ iD)
	i5 = (bV + (bX ^ i4)) & 65535
	i6 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	bY = i5 * i6
	if bY != 0 {
		goto dw
	}
	P = 1 - (i6 + i5)
dx:
	i9 = P + bV
	ri = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	ja = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	jb = (P ^ bT) & 65535
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	bZ = jb * jc
	if bZ != 0 {
		goto dy
	}
	b0 = 1 - (jc + jb)
dz:
	rj = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	jf = rj + (i4 ^ i9)
	jg = (b0 ^ jf) & 65535
	b1 = ja * jg
	if b1 != 0 {
		goto dA
	}
	b2 = 1 - (jg + ja)
dB:
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	jk = (bX ^ i9) & 65535
	b3 = jj * jk
	if b3 != 0 {
		goto dC
	}
	b4 = 1 - (jj + jk)
dD:
	jn = ri + (P ^ iW)
	jo = (b2 + (b4 ^ jn)) & 65535
	jp = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	b5 = jo * jp
	if b5 != 0 {
		goto dE
	}
	Q = 1 - (jp + jo)
dF:
	js = Q + b2
	rk = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	ju = (Q ^ b0) & 65535
	jv = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	b6 = ju * jv
	if b6 != 0 {
		goto dG
	}
	b7 = 1 - (jv + ju)
dH:
	rl = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	jy = rl + (jn ^ js)
	jz = (b7 ^ jy) & 65535
	b8 = jt * jz
	if b8 != 0 {
		goto dI
	}
	b9 = 1 - (jz + jt)
dJ:
	jC = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	jD = (b4 ^ js) & 65535
	ca = jC * jD
	if ca != 0 {
		goto dK
	}
	cb = 1 - (jC + jD)
dL:
	jG = rk + (Q ^ jf)
	jH = (b9 + (cb ^ jG)) & 65535
	jI = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cc = jH * jI
	if cc != 0 {
		goto dM
	}
	R = 1 - (jI + jH)
dN:
	jL = R + b9
	rm = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	jM = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	jN = (R ^ b7) & 65535
	jO = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	cd = jN * jO
	if cd != 0 {
		goto dO
	}
	ce = 1 - (jO + jN)
dP:
	rn = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	jR = rn + (jG ^ jL)
	jS = (ce ^ jR) & 65535
	cf = jM * jS
	if cf != 0 {
		goto dQ
	}
	cg = 1 - (jS + jM)
dR:
	jV = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	jW = (cb ^ jL) & 65535
	ch = jV * jW
	if ch != 0 {
		goto dS
	}
	ci = 1 - (jV + jW)
dT:
	jZ = rm + (R ^ jy)
	j0 = (cg + (ci ^ jZ)) & 65535
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cj = j0 * j1
	if cj != 0 {
		goto dU
	}
	S = 1 - (j1 + j0)
dV:
	j4 = S + cg
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	j5 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	j6 = (S ^ ce) & 65535
	j7 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ck = j6 * j7
	if ck != 0 {
		goto dW
	}
	cl = 1 - (j7 + j6)
dX:
	rp = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	ka = rp + (jZ ^ j4)
	kb = (cl ^ ka) & 65535
	cm = j5 * kb
	if cm != 0 {
		goto dY
	}
	cn = 1 - (kb + j5)
dZ:
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	kf = (ci ^ j4) & 65535
	co = ke * kf
	if co != 0 {
		goto d0
	}
	cp = 1 - (ke + kf)
d1:
	ki = ro + (S ^ jR)
	kj = (cn + (cp ^ ki)) & 65535
	kk = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	cq = kj * kk
	if cq != 0 {
		goto d2
	}
	T = 1 - (kk + kj)
d3:
	kn = T + cn
	ko = (T ^ cl) & 65535
	kp = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	cr = ko * kp
	if cr != 0 {
		goto d4
	}
	ks = 1 - (kp + ko)
d5:
	rq = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rr = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	kt = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	ku = (cp ^ kn) & 65535
	cs = kt * ku
	if cs != 0 {
		goto d6
	}
	kx = 1 - (ku + kt)
d7:
	ky = 65535
	kz = 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = kx&ky | (rq+(T^ka))<<(uint(kz)%32)
	*(*int32)(unsafe.Add(a, uint32(K))) = (rr+(kn^ki))&ky | ks<<(uint(kz)%32)
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = 16711935
	V = 8
	W = 24
	*(*int32)(unsafe.Add(a, uint32(bw))) = base.I32_rotr(g&U, V) | base.I32_rotr(g, W)&U
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = base.I32_rotr(h&U, V) | base.I32_rotr(h, W)&U
	kA = 16
	kB = int32(uint32(h) >> (uint(V) % 32))
	kC = int32(uint32(g) >> (uint(kA) % 32))
	kD = int32(uint32(h) >> (uint(W) % 32))
	kE = g
	kF = h
	kG = int32(uint32(g) >> (uint(V) % 32))
	kH = int32(uint32(g) >> (uint(W) % 32))
	kI = int32(uint32(h) >> (uint(kA) % 32))
d8:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(kI)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(kD)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(kE)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(kG)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(kH)
	qJ = kF
	goto bP
bQ:
	bv = l0
	bw = l1
	f = s
	c = r
	hq = t
	J = l2
	goto cY
bS:
	eK = 16
	eL = az&65535 - int32(uint32(az)>>(uint(eK)%32))
	aA = eL - int32(uint32(eL)>>(uint(eK)%32))
	goto bT
bU:
	eO = 16
	eP = aB&65535 - int32(uint32(aB)>>(uint(eO)%32))
	aC = eP - int32(uint32(eP)>>(uint(eO)%32))
	goto bV
bW:
	eS = 16
	eT = aD&65535 - int32(uint32(aD)>>(uint(eS)%32))
	aE = eT - int32(uint32(eT)>>(uint(eS)%32))
	goto bX
bY:
	eX = 16
	eY = aF&65535 - int32(uint32(aF)>>(uint(eX)%32))
	y = eY - int32(uint32(eY)>>(uint(eX)%32))
	goto bZ
b0:
	e3 = 16
	e4 = aG&65535 - int32(uint32(aG)>>(uint(e3)%32))
	aH = e4 - int32(uint32(e4)>>(uint(e3)%32))
	goto b1
b2:
	e7 = 16
	e8 = aI&65535 - int32(uint32(aI)>>(uint(e7)%32))
	aJ = e8 - int32(uint32(e8)>>(uint(e7)%32))
	goto b3
b4:
	fb = 16
	fc = aK&65535 - int32(uint32(aK)>>(uint(fb)%32))
	aL = fc - int32(uint32(fc)>>(uint(fb)%32))
	goto b5
b6:
	fg = 16
	fh = aM&65535 - int32(uint32(aM)>>(uint(fg)%32))
	z = fh - int32(uint32(fh)>>(uint(fg)%32))
	goto b7
b8:
	fm = 16
	fn = aN&65535 - int32(uint32(aN)>>(uint(fm)%32))
	aO = fn - int32(uint32(fn)>>(uint(fm)%32))
	goto b9
ca:
	fq = 16
	fr = aP&65535 - int32(uint32(aP)>>(uint(fq)%32))
	aQ = fr - int32(uint32(fr)>>(uint(fq)%32))
	goto cb
cc:
	fu = 16
	fv = aR&65535 - int32(uint32(aR)>>(uint(fu)%32))
	aS = fv - int32(uint32(fv)>>(uint(fu)%32))
	goto cd
ce:
	fz = 16
	fA = aT&65535 - int32(uint32(aT)>>(uint(fz)%32))
	A = fA - int32(uint32(fA)>>(uint(fz)%32))
	goto cf
cg:
	fF = 16
	fG = aU&65535 - int32(uint32(aU)>>(uint(fF)%32))
	aV = fG - int32(uint32(fG)>>(uint(fF)%32))
	goto ch
ci:
	fJ = 16
	fK = aW&65535 - int32(uint32(aW)>>(uint(fJ)%32))
	aX = fK - int32(uint32(fK)>>(uint(fJ)%32))
	goto cj
ck:
	fN = 16
	fO = aY&65535 - int32(uint32(aY)>>(uint(fN)%32))
	aZ = fO - int32(uint32(fO)>>(uint(fN)%32))
	goto cl
cm:
	fS = 16
	fT = a0&65535 - int32(uint32(a0)>>(uint(fS)%32))
	B = fT - int32(uint32(fT)>>(uint(fS)%32))
	goto cn
co:
	fY = 16
	fZ = a1&65535 - int32(uint32(a1)>>(uint(fY)%32))
	a2 = fZ - int32(uint32(fZ)>>(uint(fY)%32))
	goto cp
cq:
	f2 = 16
	f3 = a3&65535 - int32(uint32(a3)>>(uint(f2)%32))
	a4 = f3 - int32(uint32(f3)>>(uint(f2)%32))
	goto cr
cs:
	f6 = 16
	f7 = a5&65535 - int32(uint32(a5)>>(uint(f6)%32))
	a6 = f7 - int32(uint32(f7)>>(uint(f6)%32))
	goto ct
cu:
	gb = 16
	gc = a7&65535 - int32(uint32(a7)>>(uint(gb)%32))
	C = gc - int32(uint32(gc)>>(uint(gb)%32))
	goto cv
cw:
	gh = 16
	gi = a8&65535 - int32(uint32(a8)>>(uint(gh)%32))
	a9 = gi - int32(uint32(gi)>>(uint(gh)%32))
	goto cx
cy:
	gl = 16
	gm = ba&65535 - int32(uint32(ba)>>(uint(gl)%32))
	bb = gm - int32(uint32(gm)>>(uint(gl)%32))
	goto cz
cA:
	gq = 16
	gr = bc&65535 - int32(uint32(bc)>>(uint(gq)%32))
	bd = gr - int32(uint32(gr)>>(uint(gq)%32))
	goto cB
cC:
	gv = 16
	gw = be&65535 - int32(uint32(be)>>(uint(gv)%32))
	D = gw - int32(uint32(gw)>>(uint(gv)%32))
	goto cD
cE:
	gB = 16
	gC = bf&65535 - int32(uint32(bf)>>(uint(gB)%32))
	bg = gC - int32(uint32(gC)>>(uint(gB)%32))
	goto cF
cG:
	gF = 16
	gG = bh&65535 - int32(uint32(bh)>>(uint(gF)%32))
	bi = gG - int32(uint32(gG)>>(uint(gF)%32))
	goto cH
cI:
	gJ = 16
	gK = bj&65535 - int32(uint32(bj)>>(uint(gJ)%32))
	bk = gK - int32(uint32(gK)>>(uint(gJ)%32))
	goto cJ
cK:
	gO = 16
	gP = bl&65535 - int32(uint32(bl)>>(uint(gO)%32))
	E = gP - int32(uint32(gP)>>(uint(gO)%32))
	goto cL
cM:
	gU = 16
	gV = bm&65535 - int32(uint32(bm)>>(uint(gU)%32))
	bn = gV - int32(uint32(gV)>>(uint(gU)%32))
	goto cN
cO:
	gY = 16
	gZ = bo&65535 - int32(uint32(bo)>>(uint(gY)%32))
	bp = gZ - int32(uint32(gZ)>>(uint(gY)%32))
	goto cP
cQ:
	g2 = 16
	g3 = bq&65535 - int32(uint32(bq)>>(uint(g2)%32))
	br = g3 - int32(uint32(g3)>>(uint(g2)%32))
	goto cR
cS:
	g7 = 16
	g8 = bs&65535 - int32(uint32(bs)>>(uint(g7)%32))
	F = g8 - int32(uint32(g8)>>(uint(g7)%32))
	goto cT
cU:
	hc = 16
	hd = bt&65535 - int32(uint32(bt)>>(uint(hc)%32))
	he = hd - int32(uint32(hd)>>(uint(hc)%32))
	goto cV
cW:
	hh = 16
	hi = bu&65535 - int32(uint32(bu)>>(uint(hh)%32))
	hj = hi - int32(uint32(hi)>>(uint(hh)%32))
	goto cX
cZ:
	hr = 8
	hs = 24
	ht = 16
	kB = int32(uint32(c) >> (uint(hr) % 32))
	kC = int32(uint32(f) >> (uint(ht) % 32))
	kD = int32(uint32(c) >> (uint(hs) % 32))
	kE = f
	kF = c
	kG = int32(uint32(f) >> (uint(hr) % 32))
	kH = int32(uint32(f) >> (uint(hs) % 32))
	kI = int32(uint32(c) >> (uint(ht) % 32))
	goto d8
h:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(hO-1))))
	hQ = q9<<24 | hN ^ f
	hR = hP
	goto c1
i:
	hM = hK - 1
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	hN = q8<<16 | hJ
	hO = hM
	hP = hL
	goto h
j:
	hI = hG - 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	hJ = q7<<8 | hF
	hK = hI
	hL = hH
	goto i
k:
	hE = hC - 1
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hF = q6
	hG = hE
	hH = hD
	goto j
l:
	hB = hA - 1
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	hC = hB
	hD = q5<<24 | hz ^ c
	goto k
m:
	hy = hx + hu - 1
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	hz = q4<<16 | hw
	hA = hy
	goto l
c0:
	hv = 7
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(hu+hv))))
	hw = q3 << 8
	hx = hv
	goto m
c2:
	hY = 16
	hZ = bx&65535 - int32(uint32(bx)>>(uint(hY)%32))
	by = hZ - int32(uint32(hZ)>>(uint(hY)%32))
	goto c3
c4:
	h2 = 16
	h3 = bz&65535 - int32(uint32(bz)>>(uint(h2)%32))
	bA = h3 - int32(uint32(h3)>>(uint(h2)%32))
	goto c5
c6:
	h6 = 16
	h7 = bB&65535 - int32(uint32(bB)>>(uint(h6)%32))
	bC = h7 - int32(uint32(h7)>>(uint(h6)%32))
	goto c7
c8:
	ib = 16
	ic = bD&65535 - int32(uint32(bD)>>(uint(ib)%32))
	L = ic - int32(uint32(ic)>>(uint(ib)%32))
	goto c9
da:
	ii = 16
	ij = bE&65535 - int32(uint32(bE)>>(uint(ii)%32))
	bF = ij - int32(uint32(ij)>>(uint(ii)%32))
	goto db
dc:
	im = 16
	in = bG&65535 - int32(uint32(bG)>>(uint(im)%32))
	bH = in - int32(uint32(in)>>(uint(im)%32))
	goto dd
de:
	iq = 16
	ir = bI&65535 - int32(uint32(bI)>>(uint(iq)%32))
	bJ = ir - int32(uint32(ir)>>(uint(iq)%32))
	goto df
dg:
	iv = 16
	iw = bK&65535 - int32(uint32(bK)>>(uint(iv)%32))
	N = iw - int32(uint32(iw)>>(uint(iv)%32))
	goto dh
di:
	iB = 16
	iC = bL&65535 - int32(uint32(bL)>>(uint(iB)%32))
	bM = iC - int32(uint32(iC)>>(uint(iB)%32))
	goto dj
dk:
	iF = 16
	iG = bN&65535 - int32(uint32(bN)>>(uint(iF)%32))
	bO = iG - int32(uint32(iG)>>(uint(iF)%32))
	goto dl
dm:
	iJ = 16
	iK = bP&65535 - int32(uint32(bP)>>(uint(iJ)%32))
	bQ = iK - int32(uint32(iK)>>(uint(iJ)%32))
	goto dn
do:
	iO = 16
	iP = bR&65535 - int32(uint32(bR)>>(uint(iO)%32))
	O = iP - int32(uint32(iP)>>(uint(iO)%32))
	goto dp
dq:
	iU = 16
	iV = bS&65535 - int32(uint32(bS)>>(uint(iU)%32))
	bT = iV - int32(uint32(iV)>>(uint(iU)%32))
	goto dr
ds:
	iY = 16
	iZ = bU&65535 - int32(uint32(bU)>>(uint(iY)%32))
	bV = iZ - int32(uint32(iZ)>>(uint(iY)%32))
	goto dt
du:
	i2 = 16
	i3 = bW&65535 - int32(uint32(bW)>>(uint(i2)%32))
	bX = i3 - int32(uint32(i3)>>(uint(i2)%32))
	goto dv
dw:
	i7 = 16
	i8 = bY&65535 - int32(uint32(bY)>>(uint(i7)%32))
	P = i8 - int32(uint32(i8)>>(uint(i7)%32))
	goto dx
dy:
	jd = 16
	je = bZ&65535 - int32(uint32(bZ)>>(uint(jd)%32))
	b0 = je - int32(uint32(je)>>(uint(jd)%32))
	goto dz
dA:
	jh = 16
	ji = b1&65535 - int32(uint32(b1)>>(uint(jh)%32))
	b2 = ji - int32(uint32(ji)>>(uint(jh)%32))
	goto dB
dC:
	jl = 16
	jm = b3&65535 - int32(uint32(b3)>>(uint(jl)%32))
	b4 = jm - int32(uint32(jm)>>(uint(jl)%32))
	goto dD
dE:
	jq = 16
	jr = b5&65535 - int32(uint32(b5)>>(uint(jq)%32))
	Q = jr - int32(uint32(jr)>>(uint(jq)%32))
	goto dF
dG:
	jw = 16
	jx = b6&65535 - int32(uint32(b6)>>(uint(jw)%32))
	b7 = jx - int32(uint32(jx)>>(uint(jw)%32))
	goto dH
dI:
	jA = 16
	jB = b8&65535 - int32(uint32(b8)>>(uint(jA)%32))
	b9 = jB - int32(uint32(jB)>>(uint(jA)%32))
	goto dJ
dK:
	jE = 16
	jF = ca&65535 - int32(uint32(ca)>>(uint(jE)%32))
	cb = jF - int32(uint32(jF)>>(uint(jE)%32))
	goto dL
dM:
	jJ = 16
	jK = cc&65535 - int32(uint32(cc)>>(uint(jJ)%32))
	R = jK - int32(uint32(jK)>>(uint(jJ)%32))
	goto dN
dO:
	jP = 16
	jQ = cd&65535 - int32(uint32(cd)>>(uint(jP)%32))
	ce = jQ - int32(uint32(jQ)>>(uint(jP)%32))
	goto dP
dQ:
	jT = 16
	jU = cf&65535 - int32(uint32(cf)>>(uint(jT)%32))
	cg = jU - int32(uint32(jU)>>(uint(jT)%32))
	goto dR
dS:
	jX = 16
	jY = ch&65535 - int32(uint32(ch)>>(uint(jX)%32))
	ci = jY - int32(uint32(jY)>>(uint(jX)%32))
	goto dT
dU:
	j2 = 16
	j3 = cj&65535 - int32(uint32(cj)>>(uint(j2)%32))
	S = j3 - int32(uint32(j3)>>(uint(j2)%32))
	goto dV
dW:
	j8 = 16
	j9 = ck&65535 - int32(uint32(ck)>>(uint(j8)%32))
	cl = j9 - int32(uint32(j9)>>(uint(j8)%32))
	goto dX
dY:
	kc = 16
	kd = cm&65535 - int32(uint32(cm)>>(uint(kc)%32))
	cn = kd - int32(uint32(kd)>>(uint(kc)%32))
	goto dZ
d0:
	kg = 16
	kh = co&65535 - int32(uint32(co)>>(uint(kg)%32))
	cp = kh - int32(uint32(kh)>>(uint(kg)%32))
	goto d1
d2:
	kl = 16
	km = cq&65535 - int32(uint32(cq)>>(uint(kl)%32))
	T = km - int32(uint32(km)>>(uint(kl)%32))
	goto d3
d4:
	kq = 16
	kr = cr&65535 - int32(uint32(cr)>>(uint(kq)%32))
	ks = kr - int32(uint32(kr)>>(uint(kq)%32))
	goto d5
d6:
	kv = 16
	kw = cs&65535 - int32(uint32(cs)>>(uint(kv)%32))
	kx = kw - int32(uint32(kw)>>(uint(kv)%32))
	goto d7
o:
	ds = l0
	dt = l1
	du = s
	ak = l2
	nI = t
	dv = r
	goto aG
q:
	kV = 16
	kW = cw&65535 - int32(uint32(cw)>>(uint(kV)%32))
	cx = kW - int32(uint32(kW)>>(uint(kV)%32))
	goto r
s:
	kZ = 16
	k0 = cy&65535 - int32(uint32(cy)>>(uint(kZ)%32))
	cz = k0 - int32(uint32(k0)>>(uint(kZ)%32))
	goto t
u:
	k3 = 16
	k4 = cA&65535 - int32(uint32(cA)>>(uint(k3)%32))
	cB = k4 - int32(uint32(k4)>>(uint(k3)%32))
	goto v
w:
	k8 = 16
	k9 = cC&65535 - int32(uint32(cC)>>(uint(k8)%32))
	aa = k9 - int32(uint32(k9)>>(uint(k8)%32))
	goto x
y:
	le = 16
	lf = cD&65535 - int32(uint32(cD)>>(uint(le)%32))
	cE = lf - int32(uint32(lf)>>(uint(le)%32))
	goto z
A:
	li = 16
	lj = cF&65535 - int32(uint32(cF)>>(uint(li)%32))
	cG = lj - int32(uint32(lj)>>(uint(li)%32))
	goto B
C:
	lm = 16
	ln = cH&65535 - int32(uint32(cH)>>(uint(lm)%32))
	cI = ln - int32(uint32(ln)>>(uint(lm)%32))
	goto D
E:
	lr = 16
	ls = cJ&65535 - int32(uint32(cJ)>>(uint(lr)%32))
	ab = ls - int32(uint32(ls)>>(uint(lr)%32))
	goto F
G:
	lx = 16
	ly = cK&65535 - int32(uint32(cK)>>(uint(lx)%32))
	cL = ly - int32(uint32(ly)>>(uint(lx)%32))
	goto H
I:
	lB = 16
	lC = cM&65535 - int32(uint32(cM)>>(uint(lB)%32))
	cN = lC - int32(uint32(lC)>>(uint(lB)%32))
	goto J
K:
	lF = 16
	lG = cO&65535 - int32(uint32(cO)>>(uint(lF)%32))
	cP = lG - int32(uint32(lG)>>(uint(lF)%32))
	goto L
M:
	lK = 16
	lL = cQ&65535 - int32(uint32(cQ)>>(uint(lK)%32))
	ac = lL - int32(uint32(lL)>>(uint(lK)%32))
	goto N
O:
	lQ = 16
	lR = cR&65535 - int32(uint32(cR)>>(uint(lQ)%32))
	cS = lR - int32(uint32(lR)>>(uint(lQ)%32))
	goto P
Q:
	lU = 16
	lV = cT&65535 - int32(uint32(cT)>>(uint(lU)%32))
	cU = lV - int32(uint32(lV)>>(uint(lU)%32))
	goto R
S:
	lY = 16
	lZ = cV&65535 - int32(uint32(cV)>>(uint(lY)%32))
	cW = lZ - int32(uint32(lZ)>>(uint(lY)%32))
	goto T
U:
	l9 = 16
	ma = cX&65535 - int32(uint32(cX)>>(uint(l9)%32))
	ad = ma - int32(uint32(ma)>>(uint(l9)%32))
	goto V
W:
	mf = 16
	mg = cY&65535 - int32(uint32(cY)>>(uint(mf)%32))
	cZ = mg - int32(uint32(mg)>>(uint(mf)%32))
	goto X
Y:
	mj = 16
	mk = c0&65535 - int32(uint32(c0)>>(uint(mj)%32))
	c1 = mk - int32(uint32(mk)>>(uint(mj)%32))
	goto Z
aa:
	mn = 16
	mo = c2&65535 - int32(uint32(c2)>>(uint(mn)%32))
	c3 = mo - int32(uint32(mo)>>(uint(mn)%32))
	goto ab
ac:
	ms = 16
	mt = c4&65535 - int32(uint32(c4)>>(uint(ms)%32))
	ae = mt - int32(uint32(mt)>>(uint(ms)%32))
	goto ad
ae:
	my = 16
	mz = c5&65535 - int32(uint32(c5)>>(uint(my)%32))
	c6 = mz - int32(uint32(mz)>>(uint(my)%32))
	goto af
ag:
	mC = 16
	mD = c7&65535 - int32(uint32(c7)>>(uint(mC)%32))
	c8 = mD - int32(uint32(mD)>>(uint(mC)%32))
	goto ah
ai:
	mG = 16
	mH = c9&65535 - int32(uint32(c9)>>(uint(mG)%32))
	da = mH - int32(uint32(mH)>>(uint(mG)%32))
	goto aj
ak:
	mL = 16
	mM = db&65535 - int32(uint32(db)>>(uint(mL)%32))
	af = mM - int32(uint32(mM)>>(uint(mL)%32))
	goto al
am:
	mR = 16
	mS = dc&65535 - int32(uint32(dc)>>(uint(mR)%32))
	dd = mS - int32(uint32(mS)>>(uint(mR)%32))
	goto an
ao:
	mV = 16
	mW = de&65535 - int32(uint32(de)>>(uint(mV)%32))
	df = mW - int32(uint32(mW)>>(uint(mV)%32))
	goto ap
aq:
	mZ = 16
	m0 = dg&65535 - int32(uint32(dg)>>(uint(mZ)%32))
	dh = m0 - int32(uint32(m0)>>(uint(mZ)%32))
	goto ar
as:
	m4 = 16
	m5 = di&65535 - int32(uint32(di)>>(uint(m4)%32))
	ag = m5 - int32(uint32(m5)>>(uint(m4)%32))
	goto at
au:
	na = 16
	nb = dj&65535 - int32(uint32(dj)>>(uint(na)%32))
	dk = nb - int32(uint32(nb)>>(uint(na)%32))
	goto av
aw:
	ne = 16
	nf = dl&65535 - int32(uint32(dl)>>(uint(ne)%32))
	dm = nf - int32(uint32(nf)>>(uint(ne)%32))
	goto ax
ay:
	ni = 16
	nj = dn&65535 - int32(uint32(dn)>>(uint(ni)%32))
	do = nj - int32(uint32(nj)>>(uint(ni)%32))
	goto az
aA:
	nn = 16
	no = dp&65535 - int32(uint32(dp)>>(uint(nn)%32))
	ah = no - int32(uint32(no)>>(uint(nn)%32))
	goto aB
aC:
	ns = 16
	nt = dq&65535 - int32(uint32(dq)>>(uint(ns)%32))
	nu = nt - int32(uint32(nt)>>(uint(ns)%32))
	goto aD
aE:
	nx = 16
	ny = dr&65535 - int32(uint32(dr)>>(uint(nx)%32))
	nz = ny - int32(uint32(ny)>>(uint(nx)%32))
	goto aF
aH:
	i = du
	j = dv
	goto g
aI:
	nS = 16
	nT = dy&65535 - int32(uint32(dy)>>(uint(nS)%32))
	dz = nT - int32(uint32(nT)>>(uint(nS)%32))
	goto aJ
aK:
	nW = 16
	nX = dA&65535 - int32(uint32(dA)>>(uint(nW)%32))
	dB = nX - int32(uint32(nX)>>(uint(nW)%32))
	goto aL
aM:
	n0 = 16
	n1 = dC&65535 - int32(uint32(dC)>>(uint(n0)%32))
	dD = n1 - int32(uint32(n1)>>(uint(n0)%32))
	goto aN
aO:
	n5 = 16
	n6 = dE&65535 - int32(uint32(dE)>>(uint(n5)%32))
	ao = n6 - int32(uint32(n6)>>(uint(n5)%32))
	goto aP
aQ:
	ob = 16
	oc = dF&65535 - int32(uint32(dF)>>(uint(ob)%32))
	dG = oc - int32(uint32(oc)>>(uint(ob)%32))
	goto aR
aS:
	of = 16
	og = dH&65535 - int32(uint32(dH)>>(uint(of)%32))
	dI = og - int32(uint32(og)>>(uint(of)%32))
	goto aT
aU:
	oj = 16
	ok = dJ&65535 - int32(uint32(dJ)>>(uint(oj)%32))
	dK = ok - int32(uint32(ok)>>(uint(oj)%32))
	goto aV
aW:
	oo = 16
	op = dL&65535 - int32(uint32(dL)>>(uint(oo)%32))
	ap = op - int32(uint32(op)>>(uint(oo)%32))
	goto aX
aY:
	ou = 16
	ov = dM&65535 - int32(uint32(dM)>>(uint(ou)%32))
	dN = ov - int32(uint32(ov)>>(uint(ou)%32))
	goto aZ
a0:
	oy = 16
	oz = dO&65535 - int32(uint32(dO)>>(uint(oy)%32))
	dP = oz - int32(uint32(oz)>>(uint(oy)%32))
	goto a1
a2:
	oC = 16
	oD = dQ&65535 - int32(uint32(dQ)>>(uint(oC)%32))
	dR = oD - int32(uint32(oD)>>(uint(oC)%32))
	goto a3
a4:
	oH = 16
	oI = dS&65535 - int32(uint32(dS)>>(uint(oH)%32))
	aq = oI - int32(uint32(oI)>>(uint(oH)%32))
	goto a5
a6:
	oN = 16
	oO = dT&65535 - int32(uint32(dT)>>(uint(oN)%32))
	dU = oO - int32(uint32(oO)>>(uint(oN)%32))
	goto a7
a8:
	oR = 16
	oS = dV&65535 - int32(uint32(dV)>>(uint(oR)%32))
	dW = oS - int32(uint32(oS)>>(uint(oR)%32))
	goto a9
ba:
	oV = 16
	oW = dX&65535 - int32(uint32(dX)>>(uint(oV)%32))
	dY = oW - int32(uint32(oW)>>(uint(oV)%32))
	goto bb
bc:
	o0 = 16
	o1 = dZ&65535 - int32(uint32(dZ)>>(uint(o0)%32))
	ar = o1 - int32(uint32(o1)>>(uint(o0)%32))
	goto bd
be:
	o6 = 16
	o7 = d0&65535 - int32(uint32(d0)>>(uint(o6)%32))
	d1 = o7 - int32(uint32(o7)>>(uint(o6)%32))
	goto bf
bg:
	pa = 16
	pb = d2&65535 - int32(uint32(d2)>>(uint(pa)%32))
	d3 = pb - int32(uint32(pb)>>(uint(pa)%32))
	goto bh
bi:
	pe = 16
	pf = d4&65535 - int32(uint32(d4)>>(uint(pe)%32))
	d5 = pf - int32(uint32(pf)>>(uint(pe)%32))
	goto bj
bk:
	pj = 16
	pk = d6&65535 - int32(uint32(d6)>>(uint(pj)%32))
	as = pk - int32(uint32(pk)>>(uint(pj)%32))
	goto bl
bm:
	pp = 16
	pq = d7&65535 - int32(uint32(d7)>>(uint(pp)%32))
	d8 = pq - int32(uint32(pq)>>(uint(pp)%32))
	goto bn
bo:
	pt = 16
	pu = d9&65535 - int32(uint32(d9)>>(uint(pt)%32))
	ea = pu - int32(uint32(pu)>>(uint(pt)%32))
	goto bp
bq:
	px = 16
	py = eb&65535 - int32(uint32(eb)>>(uint(px)%32))
	ec = py - int32(uint32(py)>>(uint(px)%32))
	goto br
bs:
	pC = 16
	pD = ed&65535 - int32(uint32(ed)>>(uint(pC)%32))
	at = pD - int32(uint32(pD)>>(uint(pC)%32))
	goto bt
bu:
	pI = 16
	pJ = ee&65535 - int32(uint32(ee)>>(uint(pI)%32))
	ef = pJ - int32(uint32(pJ)>>(uint(pI)%32))
	goto bv
bw:
	pM = 16
	pN = eg&65535 - int32(uint32(eg)>>(uint(pM)%32))
	eh = pN - int32(uint32(pN)>>(uint(pM)%32))
	goto bx
by:
	pQ = 16
	pR = ei&65535 - int32(uint32(ei)>>(uint(pQ)%32))
	ej = pR - int32(uint32(pR)>>(uint(pQ)%32))
	goto bz
bA:
	pV = 16
	pW = ek&65535 - int32(uint32(ek)>>(uint(pV)%32))
	au = pW - int32(uint32(pW)>>(uint(pV)%32))
	goto bB
bC:
	p1 = 16
	p2 = el&65535 - int32(uint32(el)>>(uint(p1)%32))
	em = p2 - int32(uint32(p2)>>(uint(p1)%32))
	goto bD
bE:
	p5 = 16
	p6 = en&65535 - int32(uint32(en)>>(uint(p5)%32))
	eo = p6 - int32(uint32(p6)>>(uint(p5)%32))
	goto bF
bG:
	p9 = 16
	qa = ep&65535 - int32(uint32(ep)>>(uint(p9)%32))
	eq = qa - int32(uint32(qa)>>(uint(p9)%32))
	goto bH
bI:
	qe = 16
	qf = er&65535 - int32(uint32(er)>>(uint(qe)%32))
	av = qf - int32(uint32(qf)>>(uint(qe)%32))
	goto bJ
bK:
	qj = 16
	qk = es&65535 - int32(uint32(es)>>(uint(qj)%32))
	ql = qk - int32(uint32(qk)>>(uint(qj)%32))
	goto bL
bM:
	qo = 16
	qp = et&65535 - int32(uint32(et)>>(uint(qo)%32))
	qq = qp - int32(uint32(qp)>>(uint(qo)%32))
	goto bN
a:
	sh = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(qF-1))) = uint8(sh)
	i = dx
	j = dw
	goto g
b:
	qE = qD - 1
	sg = int32(uint32(aw) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qE))) = uint8(sg)
	qF = qE
	goto a
c:
	qC = qB - 1
	sf = int32(uint32(aw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(qC))) = uint8(sf)
	qD = qC
	goto b
d:
	qA = qz - 1
	*(*uint8)(unsafe.Add(a, uint32(qA))) = uint8(aw)
	qB = qA
	goto c
e:
	qy = qx - 1
	se = int32(uint32(eu) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(qy))) = uint8(se)
	qz = qy
	goto d
f:
	qw = qt + qv - 1
	sd = int32(uint32(eu) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qw))) = uint8(sd)
	qx = qw
	goto e
bO:
	qu = 7
	sc = int32(uint32(eu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(qt+qu))) = uint8(sc)
	qv = qu
	goto f
}
func Fn11421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	n := m.StepsLeft
	a := m.M
	var b, ac, ad, ae, d, e, af, f, ag, o, c, ah, p, ai, aj, ak int32
	var bo, bp, bq, q, al, r, am, an, ao, br, bs, bt, s, ap, t, aq int32
	var ar, as, bu, bv, bw, u, at, v, au, av, aw, bx, by, bz, w, ax int32
	var x, ay, az, aA, bA, bB, bC, y, aB, z, aC, aD, aE, bD, bE, bF int32
	var A, aF, B, aG, aH, aI, bG, bH, bI, C, D, aJ, E, F, aK, aL int32
	var bJ, bK, bL, aM, aN, aO, h, i, G, g, l, aP, aQ, H, aR, I int32
	var J, aS, aT, bM, bN, bO, aU, aV, K, aW, L, N, aX, aY, bP, bQ int32
	var bR, aZ, a0, O, a1, P, Q, a2, a3, bS, bT, bU, a4, a5, R, a6 int32
	var S, T, a7, a8, bV, bW, bX, a9, ba, U, bb, V, W, bc, bd, bY int32
	var bZ, b0, be, bf, X, bg, Y, Z, bh, bi, b1, b2, b3, bj, aa, bk int32
	var ab, bl, bm, bn, b4, b5, b6, j, k int32
	b = l0 + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = int32(uint32(l1) >> 3)
	if ae != 0 {
		d = l2
		e = l3
		af = ac
		f = ad
		ag = ae
		for {
			n--
			if n < 0 {
				n = base.StepsOut(m, n)
			}
			o = 1
			c = 255
			ah = b + (f+o)&c
			p = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
			ai = af + p
			aj = b + ai&c
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
			*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ak)
			*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(p)
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+(p+ak)&c))))
			bq = bo ^ bp
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bq)
			q = 2
			al = b + (f+q)&c
			r = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
			am = ai + r
			an = b + am&c
			ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
			*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ao)
			*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(r)
			br = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
			bs = int32(*(*uint8)(unsafe.Add(a, uint32(b+(r+ao)&c))))
			bt = br ^ bs
			*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(bt)
			s = 3
			ap = b + (f+s)&c
			t = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
			aq = t + am
			ar = b + aq&c
			as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
			*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(as)
			*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(t)
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
			bv = int32(*(*uint8)(unsafe.Add(a, uint32(b+(t+as)&c))))
			bw = bu ^ bv
			*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(bw)
			u = 4
			at = b + (f+u)&c
			v = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
			au = v + aq
			av = b + au&c
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
			*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(aw)
			*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(v)
			bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
			by = int32(*(*uint8)(unsafe.Add(a, uint32(b+(v+aw)&c))))
			bz = bx ^ by
			*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(bz)
			w = 5
			ax = b + (f+w)&c
			x = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
			ay = x + au
			az = b + ay&c
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
			*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aA)
			*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(x)
			bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
			bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+(x+aA)&c))))
			bC = bA ^ bB
			*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(bC)
			y = 6
			aB = b + (f+y)&c
			z = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
			aC = z + ay
			aD = b + aC&c
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
			*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aE)
			*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(z)
			bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+w))))
			bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+(z+aE)&c))))
			bF = bD ^ bE
			*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(bF)
			A = 7
			aF = b + (f+A)&c
			B = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
			aG = B + aC
			aH = b + aG&c
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
			*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aI)
			*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(B)
			bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
			bH = int32(*(*uint8)(unsafe.Add(a, uint32(b+(B+aI)&c))))
			bI = bG ^ bH
			*(*uint8)(unsafe.Add(a, uint32(e+y))) = uint8(bI)
			C = 8
			D = f + C
			aJ = b + D&c
			E = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
			F = aG + E
			aK = b + F&c
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
			*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aL)
			*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(E)
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(b+(E+aL)&c))))
			bL = bJ ^ bK
			*(*uint8)(unsafe.Add(a, uint32(e+A))) = uint8(bL)
			aM = e + C
			aN = d + C
			aO = ag - o
			if aO != 0 {
				d = aN
				e = aM
				af = F
				f = D
				ag = aO
				continue
			}
			break
			break
		}
		h = aN
		i = aM
		G = F
		g = D
	} else {
		h = l2
		i = l3
		G = ac
		g = ad
	}
	l = l1 & 7
	if l == 0 {
		j = G
		k = g
	} else {
		aP = 1
		aQ = g + aP
		H = 255
		aR = b + aQ&H
		I = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
		J = I + G
		aS = b + J&H
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
		*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aT)
		*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(I)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(b+(I+aT)&H))))
		bO = bM ^ bN
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bO)
		if l == aP {
			j = J
			k = aQ
		} else {
			aU = 2
			aV = g + aU
			K = 255
			aW = b + aV&K
			L = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
			N = L + J
			aX = b + N&K
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
			*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aY)
			*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(L)
			bP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
			bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(L+aY)&K))))
			bR = bP ^ bQ
			*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bR)
			if l == aU {
				j = N
				k = aV
			} else {
				aZ = 3
				a0 = g + aZ
				O = 255
				a1 = b + a0&O
				P = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
				Q = P + N
				a2 = b + Q&O
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
				*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a3)
				*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(P)
				bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
				bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+(P+a3)&O))))
				bU = bS ^ bT
				*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bU)
				if l == aZ {
					j = Q
					k = a0
				} else {
					a4 = 4
					a5 = g + a4
					R = 255
					a6 = b + a5&R
					S = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
					T = S + Q
					a7 = b + T&R
					a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
					*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a8)
					*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(S)
					bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
					bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+(S+a8)&R))))
					bX = bV ^ bW
					*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(bX)
					if l == a4 {
						j = T
						k = a5
					} else {
						a9 = 5
						ba = g + a9
						U = 255
						bb = b + ba&U
						V = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
						W = V + T
						bc = b + W&U
						bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
						*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bd)
						*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(V)
						bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
						bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(V+bd)&U))))
						b0 = bY ^ bZ
						*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(b0)
						be = l - a9
						if be == 0 {
							j = W
							k = ba
						} else {
							bf = g + 6
							X = 255
							bg = b + bf&X
							Y = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
							Z = Y + W
							bh = b + Z&X
							bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
							*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bi)
							*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(Y)
							b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
							b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(bi+Y)&X))))
							b3 = b1 ^ b2
							*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(b3)
							if be == 1 {
								j = Z
								k = bf
							} else {
								bj = g + 7
								aa = 255
								bk = b + bj&aa
								ab = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
								bl = ab + Z
								bm = b + bl&aa
								bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
								*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bn)
								*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(ab)
								b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
								b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(ab+bn)&aa))))
								b6 = b4 ^ b5
								*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(b6)
								j = bl
								k = bj
							}
						}
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.StepsLeft = n
	return
}
func Fn11716(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ar, as, at, au, v, av, i, w, aw, ax, ay, x, j, az, aA int32
	var y, aB, aC, aD, aE, aF, aG, z, A, B, aH, aI, C, D, E, aJ int32
	var F, G, H, aK, I, J, aL, aM, aN, aO, aP, aQ, aR, aS, K, aT int32
	var aU, aV, L, g, aW, k, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5 int32
	var N, n, O, P, a6, a7, e, Q, R, a8, a9, o, ba, bb, bc, bd int32
	var be, bf, bg, S, bh, l, T, c, bi, U, bj, bk, p, q, f, r int32
	var bl, bm, bn, s, V, t, bo, W, X, bp, Y, bq, br, Z, aa, bs int32
	var ab, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, ac, ad, ae, bQ, af, ag, ah, bR int32
	var bS, bT, ai, aj, ak, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, u, al, b6, am, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, an, ao, ap, cj, ck, cl, cm, aq int32
	_, _, _, _, _, _, _, _, _ = aG, aI, aJ, a1, bq, bP, bQ, bT, ci
	h = 0
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if ar == h {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if as != 0 {
		goto c
	}
	at = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(at)
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	if au != -1 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[41]))
	if x != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn11771(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	Fn11771(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	aG = 57628848
	z = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(z) <= 255 {
		goto o
	}
p:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aH != 0 {
		goto q
	}
r:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aK != 0 {
		goto s
	}
t:
	aV = m.G0
	L = 16
	g = aV - L
	m.G0 = g
	aW = m.G0
	k = aW - L
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	m.StepsLeft = b - 1
	aX = Fn11772(m, 57626352, 4006)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		l = h
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if aZ == 0 {
		l = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a0 == 0 {
		l = h
		goto b
	}
	a1 = 57626360
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	a2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, _consts[49])) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn11765(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	N = a5
v:
	if 0 < N {
		goto d
	}
w:
	m.StepsLeft = b - 1
	Fn6263(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = 1
b:
	m.G0 = k + 16
	if l == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	c = Fn6262(m, T)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn6267(m, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bk
y:
	if 0 < p {
		goto z
	}
A:
	if c == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = bs
C:
	if ab == 0 {
		goto D
	}
E:
	bu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, _consts[50])) = bu
	bv = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn11765(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6263(m, T)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6278(m, U, 4007)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	m.G0 = g + 16
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn6285(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
	bB = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	Fn6263(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	bD = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn6263(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	bF = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn6249(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	Fn11771(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if bJ != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn11574(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 57330096
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(ai) <= 255 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[40])) = -1
	m.StepsLeft = b - 1
	Fn6420(m, 6)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, 1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, -1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn6278(m, bY, 3791)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn6278(m, b0, 3534)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	Fn6263(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn11771(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = u
	*(*int32)(unsafe.Add(a, _consts[55])) = u
	*(*int32)(unsafe.Add(a, _consts[57])) = u
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	if al != 0 {
		goto J
	}
K:
	am = *(*int32)(unsafe.Add(a, _consts[59]))
	if am != 0 {
		goto L
	}
M:
	cf = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Fn11771(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if ch != 0 {
		goto N
	}
O:
	cj = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	Fn11771(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	cl = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn6249(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = aq
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(aq)
c:
	m.StepsLeft = b
	return
k:
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(v) <= 255 {
		goto P
	}
	i = 0
Q:
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(w) <= 255 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn11576(m, 0, i)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11578(m, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, i, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto l
P:
	av = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[64])))
	i = av
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w<<3)+uint32(_consts[64]))) = 0
	goto S
a:
	m.StepsLeft = b
	return
m:
	j = x
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn11761(m, j, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto T
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[44])) = 257
	A = z << 3
	B = 0
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64]))) = B
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[65]))) = uint8(B)
	goto p
q:
	aI = 57628808
	C = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(C) <= 255 {
		goto U
	}
V:
	aJ = 57628812
	F = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(F) <= 255 {
		goto W
	}
X:
	goto r
U:
	*(*int32)(unsafe.Add(a, _consts[66])) = 257
	D = C << 3
	E = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[64]))) = E
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[65]))) = uint8(E)
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[67])) = 257
	G = F << 3
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64]))) = H
	*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[65]))) = uint8(H)
	goto X
s:
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	if I == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	aM = Fn11772(m, 57626376, 4008)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[69]))
	if aO == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ == 1) != 0 {
		*(*int32)(unsafe.Add(a, _consts[68])) = 0
	}
g:
	aR = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	Fn11771(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	if K != 0 {
		goto Y
	}
Z:
	aU = 0
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(aU)
	goto t
Y:
	m.StepsLeft = b - 1
	Fn8545(m, K)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto Z
u:
	N = -1
	goto v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	if d == n {
		e = n
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		e = n
		goto h
	}
	P = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+P<<2)))
	e = a7
h:
	if e != 0 {
		goto aa
	}
ab:
	if d == 0 {
		goto ac
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bg
ad:
	if 0 < S {
		goto d
	}
	goto w
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 0 {
		goto ae
	}
	o = Q
af:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ba - 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn11761(m, bb, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn11761(m, bd, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, e, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ab
ae:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	o = a9
	goto af
ac:
	S = -1
	goto ad
x:
	p = -1
	goto y
z:
	q = p + 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = q - 2
	r = 0
	if base.B2i32(c == r)|base.B2i32(f < r) != 0 {
		s = r
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= f {
		s = 0
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+f<<2)))
	s = bn
i:
	V = 0
	if base.B2i32(c == V)|base.B2i32(f < V) != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t <= f {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = bo + f<<2
	if t-1 != f {
		goto ah
	}
	Y = f
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
j:
	m.StepsLeft = b - 1
	bq = Fn6275(m, U, s)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Z = 1
	aa = q - Z
	if uint32(Z) < uint32(aa) {
		q = aa
		goto ag
	}
	goto A
ah:
	X = (t + (f ^ -1)) << 2
	if X != 0 {
		goto aj
	}
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = bp - 1
	goto ai
aj:
	base.MemoryCopy(m, W, W+4, X)
	goto ak
B:
	ab = -1
	goto C
D:
	m.StepsLeft = b - 1
	Fn6263(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn11577(m, 57628612)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11562(m, 57628612)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6284(m, 57628612)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	Fn11771(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	bP = 57628724
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(ac) <= 255 {
		goto al
	}
am:
	bQ = 57628776
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(af) <= 255 {
		goto an
	}
ao:
	bR = 0
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(bR)
	goto G
al:
	*(*int32)(unsafe.Add(a, _consts[73])) = 257
	ad = ac << 3
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[64]))) = ae
	*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[65]))) = uint8(ae)
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[74])) = 257
	ag = af << 3
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[64]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[65]))) = uint8(ah)
	goto ao
H:
	*(*int32)(unsafe.Add(a, _consts[40])) = 257
	aj = ai << 3
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[64]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[65]))) = uint8(ak)
	goto I
J:
	m.StepsLeft = b - 1
	Fn6278(m, al, 3977)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn6254(m, b7, 3119)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn6254(m, b9, 3120)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn6254(m, cb, 3121)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn6249(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	goto M
N:
	ci = 57628944
	an = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(an) <= 255 {
		goto ap
	}
aq:
	goto O
ap:
	*(*int32)(unsafe.Add(a, _consts[75])) = 257
	ao = an << 3
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[64]))) = ap
	*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[65]))) = uint8(ap)
	goto aq
}
func Fn12126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var g, z, A, B, C, j, D, E, l, F, G, H, I, J, q, b int32
	var t, c, K, h, ai, aj, u, ak, al, L, am, an, w, N, ao, O int32
	var ap, P, aq, Q, R, ar, S, T, as, r, at, au, U, V, av, aw int32
	var k, ax, W, X, ay, az, Y, Z, s, e, n, aa, aA, aB, aC, aD int32
	var x, d, ab, ac, i, aE, aF, v, aG, aH, ad, aI, aJ, y, ae, aK int32
	var af, aL, ag, aM, ah, o, p int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	z = l0 + 1
	if 64 < uint32((g-33)&255) {
		q = g
		b = z
		goto e
	}
	if uint32(g) <= 97 {
		goto j
	}
	C = g
k:
	j = C
f:
	D = g - j + 33
	E = D&255 - 39
	if base.B2i32(6 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&71 == 0) != 0 {
		goto l
	}
	l = l0 + 3
m:
	F = D & 255
	G = F - 35
	if uint32(G) <= 6 {
		goto n
	}
o:
	H = base.B2i32(F != 43)
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	if j != 33 {
		goto q
	}
	I = 29
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	d = l
s:
	ab = d + 1
	ac = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l1 == ac)|base.B2i32(uint32(i) < 192) == ac {
		goto t
	}
	o = i
	p = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = o
	m.StepsLeft = f
	return p
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	if l1|l2|base.B2i32(255 < uint32(e)) != 0 {
		goto u
	}
	aa = 0
v:
	if aa == 0 {
		goto w
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[76]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8+11022992+e&127<<1))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[77])))
	x = aD + e
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = x
	if x == e {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = -1
	m.StepsLeft = f
	return n
z:
	e = h
	n = K
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = s - b
	m.StepsLeft = f
	return s
A:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
	s = k + Z
	goto c
g:
	m.StepsLeft = f
	return Y
h:
	Y = 0
	goto g
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = ax - 98
	if 11 < uint32(W) {
		s = k
		goto c
	}
	X = int32(1) << (uint(W) % 32)
	if X&1331 != 0 {
		goto A
	}
	if X&524 != 0 {
		goto B
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = base.B2i32(ay|az == 0)
	s = k + 5
	goto c
C:
	k = b + 32
	goto i
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = av + (b + aw<<8) - 1
	goto i
E:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 10 {
		goto F
	}
	S = 2
	T = b + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = 8
G:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 32 <= uint32(r) {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+(as<<(uint(S)%32)+10985568)-8)))
	*(*int32)(unsafe.Add(a, uint32(r+l4))) = U
	if U != -1 {
		r = r + 4
		goto G
	}
	if q == 16 {
		goto I
	}
	V = 31
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = V
	m.StepsLeft = f
	return T
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	K = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(l1 == 0)|base.B2i32(uint32(h) < 192) != 0 {
		goto z
	}
	if h&32 == 0 {
		goto K
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	u = aj & 63
	if h&16 == 0 {
		goto L
	}
	if h&8 == 0 {
		goto M
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = 63
	N = an & w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	O = ao & w
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	P = ap & w
	if h&4 == 0 {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Q = 6
	e = aq&63 | (h<<30&1073741824 | u<<24 | P<<18 | O<<12 | N<<(uint(Q)%32))
	n = c + Q
	goto a
e:
	switch q - 6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		Y = b
		goto g
	case 8, 21, 22:
		goto h
	case 9, 10:
		goto E
	case 23, 25:
		d = b
		goto s
	case 24:
		goto O
	case 26:
		t = 31
		c = b
		goto d
	default:
	}
	switch q - 110 {
	case 0, 1:
		goto C
	case 2:
		goto D
	default:
		goto h
	}
j:
	if 84 < uint32(g) {
		goto P
	}
	if 71 < uint32(g) {
		goto Q
	}
	if 58 < uint32(g) {
		goto R
	}
	A = 46
	if uint32(g) < uint32(A) {
		goto S
	}
	B = A
T:
	C = B
	goto k
P:
	j = 85
	goto f
Q:
	j = 72
	goto f
R:
	j = 59
	goto f
S:
	B = 33
	goto T
l:
	l = z
	goto m
n:
	if int32(1)<<(uint(G)%32)&67 != 0 {
		H = 0
		goto p
	}
	goto o
U:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	b = l + 1
	goto e
V:
	t = 31
	c = l
	goto d
q:
	if j == 46 {
		t = 29
		c = l
		goto d
	}
	if j == 85 {
		goto U
	}
	if j == 72 {
		goto V
	}
	if j != 59 {
		q = g
		b = l
		goto e
	}
	I = 31
	goto r
O:
	t = 29
	c = b
	goto d
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = h<<6&1984 | ai&63
	n = c + 2
	goto a
L:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = ak&63 | (h<<12&61440 | u<<6)
	n = c + 3
	goto a
M:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	L = 63
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = al&L | (h<<18&1835008 | u<<12 | am&L<<6)
	n = c + 4
	goto a
N:
	e = h<<24&50331648 | u<<18 | P<<12 | O<<6 | N
	n = c + 5
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = R
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ar
	m.StepsLeft = f
	return b + 2
H:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = au
	m.StepsLeft = f
	return T
I:
	V = 29
	goto J
B:
	s = k + 1
	goto c
u:
	aa = base.B2i32(128 <= uint32(e))
	goto v
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	x = aA
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	m.StepsLeft = f
	return n
t:
	if i&32 == 0 {
		goto W
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	v = aF & 63
	if i&16 == 0 {
		goto X
	}
	if i&8 == 0 {
		goto Y
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = 63
	ae = aJ & y
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	af = aK & y
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ag = aL & y
	if i&4 == 0 {
		goto Z
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ah = 6
	o = aM&63 | (i<<30&1073741824 | v<<24 | ag<<18 | af<<12 | ae<<(uint(ah)%32))
	p = d + ah
	goto b
W:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	o = i<<6&1984 | aE&63
	p = d + 2
	goto b
X:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	o = aG&63 | (i<<12&61440 | v<<6)
	p = d + 3
	goto b
Y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ad = 63
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	o = aH&ad | (i<<18&1835008 | v<<12 | aI&ad<<6)
	p = d + 4
	goto b
Z:
	o = i<<24&50331648 | v<<18 | ag<<12 | af<<6 | ae
	p = d + 5
	goto b
}
func Fn12203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, as, c, g, at, au, F, O, G, e, P, Q, R, av, aw, ax int32
	var ay, S, az, aA, f, aB, x, aC, aD, aE, aF, aG, l, r, T, aH int32
	var U, aI, V, H, h, y, s, aJ, W, aK, X, n, t, aL, Y, aM int32
	var aN, aO, aP, z, aQ, Z, aR, aS, aa, ab, i, ac, ad, I, o, aT int32
	var aU, J, A, ae, aV, af, p, u, aW, ag, aX, aY, aZ, a0, B, a1 int32
	var ah, a2, a3, d, a4, a5, a6, a7, C, a8, a9, ba, K, ai, bb, aj int32
	var ak, bc, bd, be, bf, bg, v, al, am, D, j, bh, bi, bj, bk, k int32
	var bl, bm, an, bn, bo, bp, ao, ap, q, w, bq, aq, br, bs, bt, bu int32
	var E, bv, ar, L, bw, bx int32
	_, _, _ = aR, a2, bw
	N = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	F = l4 & 4
	O = 1
	G = l4 & O
	e = l1 + 16
	if uint32(l3-O) <= 4294967293 {
		goto n
	}
	P = -1
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	R = au + 1
	if Q|base.B2i32(32 < uint32(R)) == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	S = Fn12163(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if S != 0 {
		f = S
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	m.StepsLeft = b - 1
	Fn4700(m, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	if G != 0 {
		goto q
	}
r:
	if F != 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	ao = k + e
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ap - k
	if 2 <= uint32(q) {
		goto u
	}
	if ap == k {
		goto v
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[18])))
	E = bu
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bv&64 != 0 {
		goto w
	}
	ar = 262
x:
	L = ar
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	m.StepsLeft = b - 1
	bw = Fn4605(m, g, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
n:
	if l3 < 2 {
		k = N
		goto f
	}
	P = l3
	goto o
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = f + 56
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	aF = Fn12167(m, aC, e, aD, 0, (aB^-1)<<11&1073741824, f, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = aF
	r = N
	T = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	if aH != 0 {
		goto z
	}
	if 0 <= l {
		goto A
	}
	if l == -1 {
		j = r
		goto b
	}
	v = l
	al = r
B:
	if v != -36 {
		goto C
	}
	D = 5
d:
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	j = al
b:
	bh = *(*int32)(unsafe.Add(a, _consts[82]))
	if bh != f {
		goto D
	}
E:
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(Q)
	bj = *(*int32)(unsafe.Add(a, _consts[78]))
	if bj == 0 {
		k = j
		goto f
	}
	m.StepsLeft = b - 1
	Fn4700(m, l2)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
p:
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[82]))
	f = aw
	goto e
z:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	j = r
	goto b
A:
	if l == 0 {
		goto F
	}
	V = l
G:
	H = V
	h = r
	y = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(aJ) < uint32(s) {
		goto I
	}
	if base.B2i32(s == h)&G == 0 {
		goto J
	}
	i = y
K:
	if l4&2 == 0 {
		goto i
	}
	ac = 1
	if uint32(H) <= uint32(ac) {
		goto L
	}
	ad = H
M:
	I = ad - 1
	o = f + 64
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto i
	}
	if G != 0 {
		goto O
	}
P:
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if F != 0 {
		goto Q
	}
	af = A + e
	p = J - A
	if 2 <= uint32(p) {
		goto R
	}
	if J == A {
		goto S
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[18])))
	B = a0
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if a1&64 != 0 {
		goto T
	}
	ah = 262
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = b - 1
	a2 = Fn4605(m, g, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	I = I - 1
	o = o + 8
	goto N
F:
	U = 0
	m.StepsLeft = b - 1
	Fn24279(m, U, 8, 8497899, U)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = R
	goto G
l:
	if base.B2i32(i != -1)&base.B2i32(i < 2) != 0 {
		j = d
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	bf = Fn12167(m, bc, e, bd, ak, 1073741824, f, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	l = bf
	r = d
	T = i
	goto y
V:
	if C != -1 {
		v = C
		al = d
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(a9) <= uint32(d) {
		j = d
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ba&8 != 0 {
		goto W
	}
	aj = 1
X:
	ak = aj + d
	goto l
I:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	j = h
	goto b
J:
	if F != 0 {
		goto Y
	}
	X = h + e
	n = s - h
	if 2 <= uint32(n) {
		goto Z
	}
	if s == h {
		goto aa
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[18])))
	z = aP
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aQ&64 != 0 {
		goto ab
	}
	Z = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	aR = Fn4605(m, g, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
ad:
	aa = -1
	if y == aa {
		goto ae
	}
	ab = y - 1
af:
	i = ab
	goto K
Y:
	W = 0
	m.StepsLeft = b - 1
	Fn12180(m, g, e, h, s, W, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ad
Z:
	m.StepsLeft = b - 1
	t = Fn5035(m, n, 1, 24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	Y = t + 16
	if n != 0 {
		goto ag
	}
ah:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+n))) = uint8(aM)
	z = t
	goto m
ag:
	base.MemoryCopy(m, Y, X, n)
	goto ah
aa:
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	z = aN
	goto m
ab:
	Z = 6
	goto ac
ae:
	ab = aa
	goto af
i:
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d != a4 {
		goto ai
	}
	if base.B2i32(i != -1)&base.B2i32(i < 2) != 0 {
		j = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	C = Fn12167(m, a5, e, a6, d, -1073741816, f, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= C {
		H = C
		h = d
		y = i
		goto H
	}
	goto V
L:
	ad = ac
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aT == aU {
		goto k
	}
	goto P
Q:
	ae = 0
	m.StepsLeft = b - 1
	Fn12180(m, g, e, A, J, ae, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
R:
	m.StepsLeft = b - 1
	u = Fn5035(m, p, 1, 24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ag = u + 16
	if p != 0 {
		goto aj
	}
ak:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+p))) = uint8(aX)
	B = u
	goto j
aj:
	base.MemoryCopy(m, ag, af, p)
	goto ak
S:
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	B = aY
	goto j
T:
	ah = 6
	goto U
ai:
	ak = d
	goto l
W:
	K = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = K + 1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(K+(d+(l1+17))))))
	if bb < -64 {
		K = ai
		goto al
	}
	aj = ai
	goto X
am:
	if uint32(v+23) < 21 {
		goto an
	}
	am = 1
ao:
	D = am
	goto d
C:
	if v == -47 {
		D = 2
		goto d
	}
	if v != -53 {
		goto am
	}
	D = 3
	goto d
an:
	am = 4
	goto ao
D:
	m.StepsLeft = b - 1
	Fn12164(m, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto E
q:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bl) <= uint32(k) {
		goto c
	}
	goto r
s:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = 0
	m.StepsLeft = b - 1
	Fn12180(m, g, e, k, bm, an, an)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bo&64 != 0 {
		L = 6
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp + 1
	L = 262
	goto h
u:
	m.StepsLeft = b - 1
	w = Fn5035(m, q, 1, 24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aq = w + 16
	if q != 0 {
		goto ap
	}
aq:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+q))) = uint8(br)
	E = w
	goto g
ap:
	base.MemoryCopy(m, aq, ao, q)
	goto aq
v:
	bs = *(*int32)(unsafe.Add(a, _consts[9]))
	E = bs
	goto g
w:
	ar = 6
	goto x
}
func Fn12256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, bp, bq, L, N, br, bs, bt, bu, bv, o, O, P, bw, bx, by int32
	var bz, p, q, Q, j, r, k, s, R, S, l, t, bA, bB, u, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, v int32
	var w, x, y, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var c, aw, ax, d, ay, az, aA, aB, aC, aD, aE, e, aF, aG, f, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, z, A, B, aZ, a0, a1, a2, a3, a4, a5, a6, C, D, E, a7 int32
	var a8, a9, ba, bb, bc, bd, F, G, H, be, bf, bg, bh, bi, bj, I int32
	var J, K, bk, bl, n, g, bm, bn, bC, bD, bE int32
	var bF, bG, bH, bI, h, i int64
	_, _, _ = bx, bA, bC
	bo = *(*int32)(unsafe.Add(a, _consts[83]))
	if bo == 0 {
		goto d
	}
e:
	L = 0
	if l1 != 0 {
		goto f
	}
	N = L
g:
	if N != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
i:
	m.StepsLeft = b
	return
h:
	br = *(*int32)(unsafe.Add(a, _consts[84]))
	if br != 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, _consts[83]))
	if bt != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bu = Fn12234(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[94])) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, _consts[84])) = bG
k:
	h = 0
	*(*int64)(unsafe.Add(a, _consts[86])) = h
	*(*int64)(unsafe.Add(a, _consts[96])) = h
	*(*int64)(unsafe.Add(a, _consts[88])) = h
	*(*int64)(unsafe.Add(a, _consts[93])) = h
	*(*int64)(unsafe.Add(a, _consts[87])) = h
	O = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = O
	p = O
c:
	*(*int32)(unsafe.Add(a, _consts[99])) = p
	q = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(q)
	*(*int32)(unsafe.Add(a, _consts[86])) = q
	Q = q
l:
	j = Q & 255
	if uint32(j) < uint32(l0) {
		goto m
	}
	g = l0
	bm = l1
	bn = j
n:
	if g != 0 {
		goto o
	}
p:
	bC = 57636872
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	bE = bD - g
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(bE)
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	bp = Fn12234(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto i
	}
	goto e
a:
	m.StepsLeft = b
	return
f:
	N = base.B2i32(L < l0)
	goto g
j:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	Q = bs
	goto l
q:
	P = *(*int32)(unsafe.Add(a, _consts[120]))
	if P != 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+56))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, o, 44, 57636760)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[86]))
	p = bz
	goto c
b:
	bH = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, _consts[84])) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[94])) = bI
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	if o != 0 {
		goto q
	}
	goto k
r:
	i = 0
	*(*int64)(unsafe.Add(a, _consts[91])) = i
	*(*int64)(unsafe.Add(a, _consts[100])) = i
	*(*int64)(unsafe.Add(a, _consts[92])) = i
	*(*int64)(unsafe.Add(a, _consts[97])) = i
	*(*int64)(unsafe.Add(a, _consts[89])) = i
	*(*int32)(unsafe.Add(a, _consts[87])) = P
	p = 0
	goto c
m:
	r = l0
	k = l1
	s = j
	R = base.B2i32(j == 0)
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R&1 == 0 {
		goto t
	}
	l = r
	t = k
u:
	bA = 57636792
	bB = *(*int32)(unsafe.Add(a, _consts[86]))
	u = bB + 1
	*(*int32)(unsafe.Add(a, _consts[86])) = u
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	V = *(*int32)(unsafe.Add(a, _consts[88]))
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	X = *(*int32)(unsafe.Add(a, _consts[90]))
	Y = *(*int32)(unsafe.Add(a, _consts[91]))
	Z = *(*int32)(unsafe.Add(a, _consts[92]))
	aa = *(*int32)(unsafe.Add(a, _consts[93]))
	ab = *(*int32)(unsafe.Add(a, _consts[94]))
	ac = *(*int32)(unsafe.Add(a, _consts[95]))
	ad = *(*int32)(unsafe.Add(a, _consts[96]))
	ae = *(*int32)(unsafe.Add(a, _consts[97]))
	af = *(*int32)(unsafe.Add(a, _consts[98]))
	ag = *(*int32)(unsafe.Add(a, _consts[99]))
	ah = *(*int32)(unsafe.Add(a, _consts[100]))
	ai = u
	v = T
	w = W
	x = aa
	y = ae
	aj = U
	ak = V
	al = X
	am = Y
	an = ab
	ao = ad
	ap = ag
	aq = Z
	ar = ac
	as = 10
	at = af
	au = ah
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = y + at
	c = 16
	aw = base.I32_rotl(ap^av, c)
	ax = aw + au
	d = 12
	ay = base.I32_rotl(y^ax, d)
	az = ay + av
	aA = v + aj
	aB = base.I32_rotl(ai^aA, c)
	aC = aB + ak
	aD = base.I32_rotl(v^aC, d)
	aE = aD + aA
	e = 8
	aF = base.I32_rotl(aE^aB, e)
	aG = aF + aC
	f = 7
	aH = base.I32_rotl(aG^aD, f)
	aI = az + aH
	aJ = x + an
	aK = base.I32_rotl(ar^aJ, c)
	aL = aK + ao
	aM = base.I32_rotl(x^aL, d)
	aN = aM + aJ
	aO = base.I32_rotl(aN^aK, e)
	aP = base.I32_rotl(aI^aO, c)
	aQ = w + al
	aR = base.I32_rotl(am^aQ, c)
	aS = aR + aq
	aT = base.I32_rotl(w^aS, d)
	aU = aT + aQ
	aV = base.I32_rotl(aU^aR, e)
	aW = aV + aS
	aX = aP + aW
	aY = base.I32_rotl(aX^aH, d)
	z = aY + aI
	A = base.I32_rotl(z^aP, e)
	B = A + aX
	aZ = base.I32_rotl(B^aY, f)
	a0 = base.I32_rotl(az^aw, e)
	a1 = a0 + ax
	a2 = base.I32_rotl(a1^ay, f)
	a3 = aN + a2
	a4 = base.I32_rotl(aV^a3, c)
	a5 = aG + a4
	a6 = base.I32_rotl(a5^a2, d)
	C = a6 + a3
	D = base.I32_rotl(C^a4, e)
	E = D + a5
	a7 = base.I32_rotl(E^a6, f)
	a8 = aL + aO
	a9 = base.I32_rotl(a8^aM, f)
	ba = aU + a9
	bb = base.I32_rotl(aF^ba, c)
	bc = a1 + bb
	bd = base.I32_rotl(bc^a9, d)
	F = bd + ba
	G = base.I32_rotl(F^bb, e)
	H = G + bc
	be = base.I32_rotl(H^bd, f)
	bf = base.I32_rotl(aT^aW, f)
	bg = bf + aE
	bh = base.I32_rotl(a0^bg, c)
	bi = a8 + bh
	bj = base.I32_rotl(bi^bf, d)
	I = bj + bg
	J = base.I32_rotl(I^bh, e)
	K = J + bi
	bk = base.I32_rotl(K^bj, f)
	bl = as - 1
	if bl != 0 {
		ai = G
		v = aZ
		w = bk
		x = be
		y = a7
		aj = I
		ak = E
		al = F
		am = D
		an = C
		ao = K
		ap = J
		aq = B
		ar = A
		as = bl
		at = z
		au = H
		goto v
	}
	n = 64
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[101])) = J + ag
	*(*int32)(unsafe.Add(a, _consts[102])) = A + ac
	*(*int32)(unsafe.Add(a, _consts[103])) = D + Y
	*(*int32)(unsafe.Add(a, _consts[104])) = G + u
	*(*int32)(unsafe.Add(a, _consts[105])) = H + ah
	*(*int32)(unsafe.Add(a, _consts[106])) = K + ad
	*(*int32)(unsafe.Add(a, _consts[107])) = B + Z
	*(*int32)(unsafe.Add(a, _consts[108])) = E + V
	*(*int32)(unsafe.Add(a, _consts[109])) = a7 + ae
	*(*int32)(unsafe.Add(a, _consts[110])) = be + aa
	*(*int32)(unsafe.Add(a, _consts[111])) = bk + W
	*(*int32)(unsafe.Add(a, _consts[112])) = aZ + T
	*(*int32)(unsafe.Add(a, _consts[113])) = z + af
	*(*int32)(unsafe.Add(a, _consts[114])) = C + ab
	*(*int32)(unsafe.Add(a, _consts[115])) = F + X
	*(*int32)(unsafe.Add(a, _consts[116])) = I + U
	if n < l {
		r = l
		k = t
		s = n
		R = 0
		goto s
	}
	g = l
	bm = t
	bn = n
	goto n
t:
	if s != 0 {
		goto w
	}
x:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	l = r - S
	t = k + S
	goto u
w:
	base.MemoryCopy(m, k, int32(57636808), s)
	goto x
o:
	base.MemoryCopy(m, bm, bn-g+57636808, g)
	goto p
}
func Fn12603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ad, b, ae, d, g, af, ag, u, ah, v, w, ai, k, x, aj, o int32
	var ak, al, am, e, y, an, z, ao, A, ap, B, p, q, aq, C, ar int32
	var as, at, D, E, au, av, F, aw, G, h, H, I, ax, ay, az, f int32
	var J, aA, K, aB, aC, aD, L, N, aE, aF, aG, O, aH, P, Q, aI int32
	var aJ, R, S, aK, T, U, V, r, W, aL, aM, aN, X, Y, aO, aP int32
	var l, Z, aa, ab, i, aQ, n, aR, aS, aT, s, t, aU, j, aV, ac int32
	var aW int32
	ad = m.G0
	b = ad - 224
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2 == 0 {
		j = l3
		goto b
	}
	d = l2
	g = l3
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		j = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ag) <= uint32(d-1) {
		goto p
	}
	u = int32(1) << (uint(d&7) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = ah + int32(uint32(d)>>3)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if u&w != 0 {
		goto q
	}
	ai = int32(int64(w) | int64(u))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ai)
	k = g - 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+220))
	m.StepsLeft = c - 1
	o = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, d, b+212, 0)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if o != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if l1 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	T = 0
	if base.B2i32(aK == T)|base.B2i32(k == T) != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = 16711935
	r = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	m.StepsLeft = c - 1
	W = Fn12555(m, S, r, b+223, b+216)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	switch W {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto u
	default:
	}
	if W != 3082 {
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aM != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8419633, b+32)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	l = k
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = 16711935
	ab = base.I32_rotr(Z&aa, int32(8)) | base.I32_rotr(Z, int32(24))&aa
	i = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if i == 0 {
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if aQ&32 != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn12281(m, i)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
j:
	if ab != 0 {
		d = ab
		g = l
		goto o
	}
	j = l
b:
	if j == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != aV {
		goto k
	}
	if l1 != 0 {
		goto w
	}
	ac = 8636782
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3 - j
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8420231, b)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	m.G0 = b + 224
	m.StepsLeft = c
	return
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	Fn12604(m, l0, t, b+16)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	j = s
	goto b
e:
	goto y
p:
	s = g
	t = 8419782
	goto e
q:
	s = g
	t = 8420078
	goto e
a:
	m.StepsLeft = c
	return
r:
	if base.B2i32(o != 3082)&base.B2i32(o != 7) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
l:
	s = k
	t = 8420056
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8420155, b+80)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = g - 2
	goto i
s:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	z = an << 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	A = ao << 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	B = ap << 24
	p = y | (z | (A | B))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if aq != 0 {
		goto A
	}
	F = q
B:
	aw = *(*int32)(unsafe.Add(a, uint32(F)+40))
	G = 2
	if uint32(int32(uint32(aw)>>(uint(G)%32))-G) < uint32(p) {
		goto z
	}
	if 0 < p {
		goto C
	}
D:
	l = k - p
	goto i
A:
	m.StepsLeft = c - 1
	C = Fn12555(m, q, d, b+223, b+216)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	switch C {
	case 0:
		goto E
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto F
	default:
	}
	if C != 3082 {
		goto f
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if as != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8419633, b+176)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av
	goto B
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(D == 0)&base.B2i32(E == 2) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8983129, b+192)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
C:
	h = e + 11
	H = A + B + z + y
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	f = I | (ax<<16 | ay<<24 | az<<8)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aA == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	K = Fn12555(m, J, f, b+223, b+216)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch K {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto I
	default:
	}
	if K != 3082 {
		goto h
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aC != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8419633, b+128)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aF) <= uint32(f-1) {
		goto J
	}
	O = int32(1) << (uint(I&7) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = aH + int32(uint32(f)>>3)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if O&Q != 0 {
		goto K
	}
	aJ = int32(int64(O) | int64(Q))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aJ)
n:
	R = H - 1
	if R != 0 {
		h = h + 4
		H = R
		goto G
	}
	goto D
H:
	L = *(*int32)(unsafe.Add(a, uint32(b)+216))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(L == 0)&base.B2i32(N == 2) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8983129, b+144)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8419782, b+112)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto n
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8420078, b+96)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto n
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(X == 4)&base.B2i32(Y == d) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	m.StepsLeft = c - 1
	Fn12604(m, l0, 8983129, b+48)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
v:
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = aS - 1
	goto j
w:
	ac = 8663011
	goto x
}
func Fn12821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ag, b, d, ah, ai, v, aj, w, ak, al, x, y, am, n, z, o int32
	var p, an, ao, ap, A, aq, B, ar, as, at, au, q, av, aw, ax, C int32
	var D, ay, E, az, aA, aB, aC, r, aD, aE, aF, F, aG, aH, e, aI int32
	var aJ, g, aK, aL, G, H, I, aM, J, aN, aO, aP, s, aQ, aR, aS int32
	var K, L, aT, aU, h, aV, aW, i, aX, aY, N, O, P, aZ, Q, a0 int32
	var a1, a2, t, a3, a4, a5, R, a6, a7, a8, a9, S, T, ba, bb, U int32
	var bc, bd, V, be, bf, bg, bh, bi, f, W, X, Y, Z, j, bj, bk int32
	var bl, aa, ab, ac, bm, ad, u, bn, ae, bo, bp, bq, k, af, br, bs int32
	var bt, bu int32
	var l int64
	_, _, _, _ = aB, aO, a1, bo
	ag = m.G0
	b = ag - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	if ah != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+77)))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(aj)
	w = l0 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+78)))
	if al&1 == 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 2 <= n {
		goto m
	}
n:
	if ak&1 == 0 {
		goto o
	}
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	if as == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at | 16
e:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au != 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	q = 0
	if l4 == q {
		e = q
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if av != 60 {
		goto q
	}
	aA = 118
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aA)
	e = q
f:
	if l5 == 0 {
		h = e
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if aI == 60 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+248))
	aL = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	G = aK + aL
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7876
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e & -134254609
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if e&524288 != 0 {
		goto s
	}
	I = 7875
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(aM)+140))
	if J < G {
		goto u
	}
	m.StepsLeft = c - 1
	aO = Fn12414(m, b+84, l5)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+248))
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+248)) = aQ - aR
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aS | K&32784
	L = K | e&134254608
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < aT {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if 0 < aU {
		goto b
	}
	h = L
g:
	if l6 == 0 {
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if aV == 60 {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+248))
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	N = aX + aY
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7876
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h & -134254609
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	if h&524288 != 0 {
		goto w
	}
	P = 7875
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+140))
	if Q < N {
		goto y
	}
	m.StepsLeft = c - 1
	a1 = Fn12414(m, b+84, l6)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+248))
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+248)) = a3 - a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a5 | R&32784
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R | h&134254608
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < a6 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if 0 < a7 {
		goto b
	}
h:
	if l3 == 0 {
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a8 == 118 {
		goto z
	}
	S = 0
A:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(T)+372))
	if ba == 0 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+201)))
	if bb != 0 {
		goto c
	}
	U = 0
	m.StepsLeft = c - 1
	bc = Fn12835(m, l0, l1, S, U, U)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto B
	}
	f = V
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 4 <= W {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z + 4
	j = Z + 1
E:
	m.StepsLeft = c - 1
	Fn12834(m, l0, l4, j)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12834(m, l0, l5, j+1)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12834(m, l0, l6, j+2)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	aa = 0
	ab = j + 3
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = c - 1
	Fn13014(m, l0, aa, ab-ac, ab, ac, l2, aa)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = base.B2i32(l1 == 24)
	u = *(*int32)(unsafe.Add(a, uint32(f)+108))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if bn <= u {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = u + 1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+104))
	k = bq + u*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(k))) = 170
b:
	if l4 == 0 {
		goto G
	}
d:
	m.StepsLeft = c - 1
	Fn12230(m, d, l4)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
G:
	if l5 != 0 {
		goto H
	}
I:
	if l6 != 0 {
		goto J
	}
i:
	m.G0 = b + 112
	m.StepsLeft = c
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = br + 1
	goto b
k:
	x = 0
	m.StepsLeft = c - 1
	y = Fn12421(m, d, x, w, x)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if y != 0 {
		af = y
		goto j
	}
	goto l
a:
	m.StepsLeft = c
	return
m:
	z = 4
	o = n + 1
	p = n<<(uint(z)%32) - z
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an+p)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+78)))
	if ap&1 == 0 {
		goto L
	}
M:
	B = o - 1
	if 2 < uint32(B) {
		o = B
		p = p - 16
		goto K
	}
	goto n
L:
	m.StepsLeft = c - 1
	A = Fn12421(m, d, o-2, w, 0)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if A != 0 {
		af = A
		goto j
	}
	goto M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar & -2
	goto p
N:
	m.StepsLeft = c - 1
	aB = Fn12414(m, b+84, l4)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+248))
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+248)) = aD - aE
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aF | F&32784
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < aG {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 < aH {
		goto d
	}
	e = F
	goto f
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	C = aw + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 7875
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7876
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(ay)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	if C <= E {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	m.StepsLeft = c - 1
	Fn12288(m, l0, 8991578, b+32)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
r:
	aJ = 118
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aJ)
	h = e
	goto g
s:
	I = H
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	m.StepsLeft = c - 1
	Fn12288(m, g, 8991578, b+16)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
v:
	aW = 118
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aW)
	goto h
w:
	P = O
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	m.StepsLeft = c - 1
	Fn12288(m, i, 8991578, b)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = a9
	goto A
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if be == 0 {
		goto O
	}
P:
	m.StepsLeft = c - 1
	bh = Fn12415(m, l0)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto C
O:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	bg = bf | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(bg)
	goto P
D:
	X = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W - X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y + X
	j = Y
	goto E
F:
	ae = 0
	m.StepsLeft = c - 1
	bo = Fn12428(m, f, 170, ad, ae, ae)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = c - 1
	Fn12230(m, d, l5)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = c - 1
	Fn12230(m, d, l6)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13080(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, i, C, ab, ac, ad, ae, af, b, d, ag, ah, ai, aj, D, u int32
	var ak, E, al, am, an, p, F, G, v, ao, H, ap, aq, ar, q, I int32
	var J, w, as, at, au, av, j, K, L, aw, ax, ay, N, az, aA, O int32
	var aB, k, P, x, aC, aD, r, y, aE, aF, aG, aH, l, Q, e, g int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, R, a3, S, T, z, a4, a5, a6, a7, n, U int32
	var V, A, a8, W, a9, ba, bb, s, X, Y, B, bc, bd, be, bf, o int32
	var f, h, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, Z, bB, aa int32
	_, _, _, _, _, _, _, _, _, _, _ = al, ap, at, aF, aV, aX, a5, a9, bd, bt, bv
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if C == 0 {
		goto e
	}
	b = C
f:
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = c
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ab == 0 {
		goto i
	}
j:
	m.StepsLeft = c - 1
	ae = Fn12415(m, i)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = ae
	goto f
i:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i)+27)))
	ad = ac | 128
	*(*uint16)(unsafe.Add(a, uint32(i)+27)) = uint16(ad)
	goto j
a:
	m.StepsLeft = c
	return
g:
	d = t
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if ag != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if ai&16 == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aj == 91 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak <= u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = an + u*20
	F = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(p))) = 76
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao <= v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = ar + v*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q))) = 31
o:
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	J = *(*int32)(unsafe.Add(a, uint32(d)+60))
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as <= w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = av + w*20
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = 95
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+83)))
	if ax != 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = ay + L*20 - 40
s:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
b:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aa != 0 {
		d = aa
		goto k
	}
	goto h
d:
	az = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	O = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if O != 0 {
		goto t
	}
	k = 0
u:
	P = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if P != 0 {
		goto v
	}
	x = i
w:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(x)+27)))
	aD = aC | 2
	*(*uint16)(unsafe.Add(a, uint32(x)+27)) = uint16(aD)
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if l1 != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc <= B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = bf + B*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o))) = 168
z:
	f = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if bg != 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = bz + bA*20
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = f
	bB = 248
	*(*uint8)(unsafe.Add(a, uint32(Z-19))) = uint8(bB)
	goto b
l:
	E = 0
	m.StepsLeft = c - 1
	al = Fn12428(m, b, 76, E, D, E)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
n:
	H = 0
	m.StepsLeft = c - 1
	ap = Fn12428(m, b, 31, G, H, H)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = c - 1
	at = Fn12428(m, b, 95, J, 0, I)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	N = 57637072
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	k = aB
	goto u
v:
	x = P
	goto w
x:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE <= y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aH + y*20
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l))) = 169
C:
	e = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if aI != 0 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = a1 + a2*20
	*(*int32)(unsafe.Add(a, uint32(R-4))) = e
	a3 = 248
	*(*uint8)(unsafe.Add(a, uint32(R-19))) = uint8(a3)
c:
	S = *(*int32)(unsafe.Add(a, uint32(d)+56))
	T = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 <= z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = a7 + z*20
	U = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(n))) = 81
F:
	V = *(*int32)(unsafe.Add(a, uint32(d)+52))
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 <= A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = bb + A*20
	X = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(s))) = 76
	goto b
B:
	m.StepsLeft = c - 1
	aF = Fn12428(m, b, 169, r, k, 0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto C
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aJ&16 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(aK) <= uint32(e) {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(aL) <= uint32(e) {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if !(uint32(e) < uint32(aN)) {
		aO = *(*int32)(unsafe.Add(a, uint32(g)+344))
		*(*int32)(unsafe.Add(a, uint32(e))) = aO
		*(*int32)(unsafe.Add(a, uint32(g)+344)) = e
		goto c
	}
H:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if aP != 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, _consts[121]))
	if aR != 0 {
		goto K
	}
L:
	aZ = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
I:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = e
	goto c
J:
	m.StepsLeft = c - 1
	Fn12229(m, g, e)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
K:
	aS = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = c - 1
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 57636660
	aW = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = aW - aT
	aX = 57636696
	aY = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = aY - 1
	goto L
E:
	m.StepsLeft = c - 1
	a5 = Fn12428(m, b, 81, T, S, 0)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto F
G:
	W = 0
	m.StepsLeft = c - 1
	a9 = Fn12428(m, b, 76, W, V, W)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = c - 1
	bd = Fn12428(m, b, 168, r, k, Y)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
A:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bh&16 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+364))
	if uint32(bi) <= uint32(f) {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+356))
	if uint32(bj) <= uint32(f) {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+360))
	if !(uint32(f) < uint32(bl)) {
		bm = *(*int32)(unsafe.Add(a, uint32(h)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = bm
		*(*int32)(unsafe.Add(a, uint32(h)+344)) = f
		goto b
	}
M:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+536))
	if bn != 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, _consts[121]))
	if bp != 0 {
		goto P
	}
Q:
	bx = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = c - 1
	m.T0[bx].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
N:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	*(*int32)(unsafe.Add(a, uint32(h)+352)) = f
	goto b
O:
	m.StepsLeft = c - 1
	Fn12229(m, h, f)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
P:
	bq = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = c - 1
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 57636660
	bu = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = bu - br
	bv = 57636696
	bw = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = bw - 1
	goto Q
}
func Fn13118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, bm, H, bn, e, ah, bo, bp, c, bq, br, y, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, ai, aj, I, J, bC, K, ak, al, am int32
	var L, an, bD, bE, bF, bG, t, ao, ap, aq, ar, as, at, au, z, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, av, aw, N, O, bR, P, ax int32
	var ay, az, Q, aA, bS, bT, bU, bV, u, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, l, v, bW, R, S, w, n, aK, o, aL, aM, aN, aO, aP int32
	var aQ, T, i, U, bX, bY, V, bZ, b0, W, b1, aR, b2, X, b3, b4 int32
	var A, aS, aT, aU, aV, B, Y, b5, b6, Z, aW, aa, b7, b8, C, aX int32
	var b9, ab, aY, ca, ac, f, cb, cc, cd, ce, cf, cg, aZ, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, a0, a1, D, E, p, j, cr, cs, ad int32
	var ct, F, a2, cu, ae, g, cv, cw, cx, cy, cz, cA, a3, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, a4, a5, G, r, h, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var d, c5, a6, c6, c7, c8, c9, a7, da, db, a8, dc, dd, a9, ba, q int32
	var de, bb, df, bc, k int32
	var x, dg, bd, be, dh, bf, bg, bh, bi, di, bj, bk, bl, s, dj, dk int64
	var dl, dm, dn, do int64
	_, _ = cY, c0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af - 1
	ah = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if ah == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bo&512 == 0 {
		goto s
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	c = ah
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bq != bp {
		goto l
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if br&2 == 0 {
		goto l
	}
	y = 0
	bs = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if bs <= bt {
		goto t
	}
	bu = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if bu <= bv {
		goto t
	}
	ao = 0
D:
	if ao != 0 {
		goto E
	}
	z = 0
	bH = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if bH <= bI {
		goto u
	}
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if bJ <= bK {
		goto u
	}
	aB = 0
F:
	if aB == 0 {
		goto l
	}
	aC = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if aD < aC {
		goto G
	}
	aE = aD
H:
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(aE)
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if aG < aF {
		goto I
	}
	aH = aG + 1
J:
	aI = aH
K:
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aI)
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aJ != 0 {
		c = aJ
		goto C
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto L
	}
	ab = H + 60
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == 0 {
		D = ab
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ac = ab
	f = aY
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cb != ca {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if cc != cd {
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if ce&64 == 0 {
		goto m
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if cf != 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aZ = 513
	if cg&aZ != aZ {
		goto m
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	dh = *(*int64)(unsafe.Add(a, uint32(f)))
	if be&dh == be {
		D = ac
		goto e
	}
m:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(f)))
	bh = bf & bg
	if bh != bg {
		goto f
	}
	ch = int32(*(*int16)(unsafe.Add(a, uint32(f)+18)))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if ci < ch {
		goto f
	}
	cj = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if ck < cj {
		goto f
	}
	cl = int32(*(*int16)(unsafe.Add(a, uint32(f)+22)))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cm < cl {
		goto f
	}
	E = 0
N:
	if E == 0 {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p == 0 {
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if ct == 0 {
		d = p
		goto g
	}
	F = p + 56
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		G = F
		goto h
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ae = F
	g = a2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cv != cu {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if cw != cx {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if cy&64 == 0 {
		goto n
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if cz != 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = 513
	if cA&a3 != a3 {
		goto n
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	di = *(*int64)(unsafe.Add(a, uint32(g)))
	if bi&di == bi {
		G = ae
		goto h
	}
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(g)))
	bl = bj & bk
	if bl != bk {
		goto i
	}
	cB = int32(*(*int16)(unsafe.Add(a, uint32(g)+18)))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if cC < cB {
		goto i
	}
	cD = int32(*(*int16)(unsafe.Add(a, uint32(g)+20)))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cE < cD {
		goto i
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(g)+22)))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cG < cF {
		goto i
	}
	r = 0
S:
	if r == 0 {
		d = p
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		d = p
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	m.StepsLeft = b - 1
	Fn13074(m, e, h)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(cN) <= uint32(h) {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(cO) <= uint32(h) {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(h) < uint32(cQ) {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = h
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c4 != 0 {
		F = r
		goto Q
	}
	d = p
g:
	m.StepsLeft = b - 1
	Fn13122(m, e, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if uint32(a6) <= uint32(c6) {
		goto w
	}
	m.StepsLeft = b - 1
	c7 = Fn13102(m, e, d, a6)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if c7 == 0 {
		goto w
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = s
	q = 7
p:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if de&4 != 0 {
		k = q
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bb == 0 {
		k = q
		goto a
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+55)))
	bc = 3
	if df&bc != bc {
		k = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	k = q
a:
	m.StepsLeft = b
	return k
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		k = 101
		goto a
	}
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bm)
	m.StepsLeft = b
	return 101
t:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(bx) <= uint32(bw) {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if by != bz {
		goto q
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if bA != 0 {
		goto q
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if bB == 0 {
		goto x
	}
q:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if uint32(aj) < uint32(ai) {
		t = y
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if J-ai <= I-aj {
		t = y
		goto j
	}
	if I != 0 {
		goto U
	}
V:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bF&64 == 0 {
		goto x
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bG&64 == 0 {
		t = y
		goto j
	}
x:
	t = 1
j:
	ao = t
	goto D
U:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = I
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = K - 1
	al = *(*int32)(unsafe.Add(a, uint32(bC+ak<<2)))
	if al != 0 {
		goto X
	}
Y:
	if 1 < K {
		K = ak
		goto W
	}
	goto V
X:
	am = J + 1
	L = J<<2 - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am - 1
	if an <= 0 {
		t = y
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+L)))
	if bE != al {
		am = an
		L = L - 4
		goto Z
	}
	goto Y
E:
	ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if ap < aq {
		goto aa
	}
	ar = aq
ab:
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(ar)
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if as < at {
		goto ac
	}
	au = at - 1
ad:
	aI = au
	goto K
aa:
	ar = ap
	goto ab
ac:
	au = as
	goto ad
u:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(bM) <= uint32(bL) {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bN != bO {
		goto r
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if bP != 0 {
		goto r
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if bQ == 0 {
		goto y
	}
r:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if uint32(aw) < uint32(av) {
		u = z
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if O-av <= N-aw {
		u = z
		goto k
	}
	if N != 0 {
		goto ae
	}
af:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bU&64 == 0 {
		goto y
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bV&64 == 0 {
		u = z
		goto k
	}
y:
	u = 1
k:
	aB = u
	goto F
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	P = N
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = P - 1
	ay = *(*int32)(unsafe.Add(a, uint32(bR+ax<<2)))
	if ay != 0 {
		goto ah
	}
ai:
	if 1 < P {
		P = ax
		goto ag
	}
	goto af
ah:
	az = O + 1
	Q = O<<2 - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = az - 1
	if aA <= 0 {
		u = z
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+Q)))
	if bT != ay {
		az = aA
		Q = Q - 4
		goto aj
	}
	goto ai
G:
	aE = aC
	goto H
I:
	aH = aF
	goto J
L:
	v = 0
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if bW == v {
		k = v
		goto a
	}
	R = l + 8
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto z
	}
	aK = n
	o = l + 16
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = o - 8
	aM = int32(*(*int16)(unsafe.Add(a, uint32(o))))
	if w <= aM {
		goto al
	}
am:
	if aM <= w {
		goto an
	}
ao:
	aN = aK - 1
	if aN&65535 != 0 {
		aK = aN
		o = o + 16
		goto ak
	}
	if uint32(n) < 3 {
		goto z
	}
	aO = n - 1
	aP = 3
	aQ = aO & aP
	if uint32(aP) <= uint32((n-2)&65535) {
		goto ap
	}
	aT = R
	aU = 1
aq:
	aV = aQ
	B = l + aU<<4 + 8
	Y = aT
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(Y)+8)))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(B+8))))
	if b5 < b6 {
		goto as
	}
	Z = Y
at:
	aW = aV - 1
	if aW != 0 {
		aV = aW
		B = B + 16
		Y = Z
		goto ar
	}
	aa = Z
au:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(aa)+8)))
	if w < b7 {
		C = aa
		goto A
	}
	k = v
	goto a
av:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(o-8))) = x
	aX = o + 2
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(aX))))
	if b9 <= S {
		k = v
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(S)
	m.StepsLeft = b
	return 0
A:
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(C))) = x
	*(*uint16)(unsafe.Add(a, uint32(C)+10)) = uint16(S)
	m.StepsLeft = b
	return 0
z:
	b8 = n + 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b8)
	C = R + n<<4
	goto A
al:
	dg = *(*int64)(unsafe.Add(a, uint32(aL)))
	if dg&x == x {
		goto av
	}
	goto am
an:
	bd = *(*int64)(unsafe.Add(a, uint32(aL)))
	if bd&x == bd {
		k = v
		goto a
	}
	goto ao
ap:
	T = 0
	i = l
	U = R
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*int16)(unsafe.Add(a, uint32(U)+8)))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(i+32))))
	if bX < bY {
		goto ax
	}
	V = U
ay:
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(V)+8)))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(i+48))))
	if bZ < b0 {
		goto az
	}
	W = V
aA:
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(W)+8)))
	aR = i - -64
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(aR))))
	if b1 < b2 {
		goto aB
	}
	X = W
aC:
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(X)+8)))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(i+80))))
	if b3 < b4 {
		goto aD
	}
	A = X
aE:
	aS = T + 4
	if aO&-4 != aS {
		T = aS
		i = aR
		U = A
		goto aw
	}
	if aQ == 0 {
		aa = A
		goto au
	}
	aT = A
	aU = T + 5
	goto aq
ax:
	V = i + 24
	goto ay
az:
	W = i + 40
	goto aA
aB:
	X = i + 56
	goto aC
aD:
	A = i + 72
	goto aE
as:
	Z = B
	goto at
e:
	E = D
	goto N
aF:
	D = a0
	goto e
c:
	a0 = f + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if a1 != 0 {
		ac = a0
		f = a1
		goto M
	}
	goto aF
f:
	if bf != bh {
		goto c
	}
	cn = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	co = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cn < co {
		goto c
	}
	cp = int32(*(*int16)(unsafe.Add(a, uint32(f)+22)))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cq <= cp {
		D = ac
		goto e
	}
	goto c
O:
	m.StepsLeft = b
	return 0
P:
	m.StepsLeft = b - 1
	j = Fn12249(m, e, 72)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	if j == 0 {
		goto aG
	}
	cs = 3
	*(*uint16)(unsafe.Add(a, uint32(j)+48)) = uint16(cs)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+44)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = j + 60
	d = j
	goto g
b:
	m.StepsLeft = b
	return 0
aG:
	m.StepsLeft = b
	return 7
h:
	r = G
	goto S
aH:
	G = a4
	goto h
d:
	a4 = g + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if a5 != 0 {
		ae = a4
		g = a5
		goto R
	}
	goto aH
i:
	if bj != bl {
		goto d
	}
	cH = int32(*(*int16)(unsafe.Add(a, uint32(g)+20)))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cH < cI {
		goto d
	}
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(g)+22)))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cK <= cJ {
		G = ae
		goto h
	}
	goto d
v:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if cS != 0 {
		goto aI
	}
	cU = *(*int32)(unsafe.Add(a, _consts[121]))
	if cU != 0 {
		goto aJ
	}
aK:
	c2 = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	goto o
T:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = h
	goto o
aI:
	m.StepsLeft = b - 1
	Fn12229(m, e, h)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	goto o
aJ:
	cV = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = 57636660
	cZ = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = cZ - cW
	c0 = 57636696
	c1 = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = c1 - 1
	goto aK
w:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = do
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	a7 = c9 << 2
	if a7 != 0 {
		goto aL
	}
aM:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a8&1024 != 0 {
		goto aN
	}
	a9 = 0
	if a8&16384 == a9 {
		q = a9
		goto p
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ba
	q = ba
	goto p
aL:
	da = *(*int32)(unsafe.Add(a, uint32(d)+52))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, da, db, a7)
	goto aM
aN:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	dd = dc & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(dd)
	q = 0
	goto p
}
func Fn15722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var bH, i, bI, aF, b, s, ab, g, h, aG, aH, bJ, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aP, aQ, aR, aS, t, B, f, C, u, ac, ad, ae int32
	var bK, bL, aT, bM, bN, aU, aV, bO, aW, aX, af, aY, D, bP, E, o int32
	var bQ, F, G, aZ, a0, a1, H, a2, a3, bR, a4, a5, a6, bS, bT, ag int32
	var ah, bU, I, a7, bV, p, J, bW, bX, K, a8, ai, bY, bZ, aj, a9 int32
	var b0, L, ak, ba, al, bb, am, b1, bc, bd, be, b2, an, ao, ap, q int32
	var r, aq, v, b3, N, bf, ar, b4, O, b5, bg, b6, d, j, l, P int32
	var w, as, at, bh, au, av, bi, bj, Q, bk, bl, bm, bn, bo, b7, b8 int32
	var b9, bp, bq, R, S, aw, ax, T, U, ca, x, br, cb, V, bs, ay int32
	var cc, W, cd, bt, ce, n, e, k, X, y, az, aA, bu, aB, aC, bv int32
	var bw, Y, bx, by, bz, bA, bB, cf, cg, ch, bC, bD, Z, aa, aD, ci int32
	var aE, bE, cj, bF, z, ck, cl, cm, bG int32
	_ = bJ
	bH = m.G0
	i = bH - 528
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(i))) = l3
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bI
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aF
	b = i
	s = l2
	ab = l3
	g = l4
	h = aF
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = 0 - aG
	bJ = base.B2i32(h < g)
	if h < g {
		goto n
	}
	aI = g
o:
	if g < h {
		goto p
	}
	aJ = g
q:
	if base.B2i32(aH&aI <= s)&base.B2i32(s <= (aJ+aG-1)&aH) == 0 {
		goto r
	}
	if g == h {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h < g {
		goto s
	}
	t = 2
t:
	if aS != t {
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h < g {
		goto w
	}
	ax = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = ax - T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax - ca
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = ax - x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	if base.B2i32(q < T)|base.B2i32(x < r) != 0 {
		aE = U
		goto c
	}
	if T < r {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = (0 - cb) & U
y:
	if q < x {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = (bs + (x ^ -1)) & (0 - bs)
A:
	if br == ay {
		goto B
	}
	W = ay
C:
	if V < W {
		aE = U
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(cd) <= uint32(bt+int32(uint32(V-W)>>(uint(ce)%32))<<2+4) {
		goto D
	}
	n = bt
	e = b
	k = W
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < y {
		goto F
	}
	if k == y {
		goto G
	}
	bC = n
	bD = k
H:
	Z = bC
	aa = bD
	aD = e - 16
d:
	if aa <= V {
		n = Z
		e = aD
		k = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = ci
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0 - aE
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ab
	if b == i {
		bG = 0
		goto e
	}
	bE = b - 16
	cj = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = cj
	z = bE
I:
	ck = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b = z
	s = cl
	ab = bF
	g = ck
	h = cm
	goto m
e:
	m.G0 = i + 528
	m.StepsLeft = c
	return bG
b:
	bG = 1
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	goto b
n:
	aI = h
	goto o
p:
	aJ = h
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = s + h
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL >> (uint(A) % 32)
	aM = s + g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM >> (uint(A) % 32)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = ab + aN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO >> (uint(A) % 32)
	aP = aN + aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP >> (uint(A) % 32)
	aQ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (aM + aL) >> (uint(aQ) % 32)
	aR = (aO + aP) >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	bF = aR
	z = b + 16
	goto I
s:
	t = 1
	goto t
u:
	if aS != 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ah != 0 {
		goto M
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	a7 = I + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a7
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bV) <= uint32(a7) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	p = I
P:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(J)
	if t == 1 {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bZ <= aj&(a9-1) {
		goto R
	}
S:
	L = aj & (0 - a9)
	ak = aj
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if L < ba {
		goto T
	}
	al = ba
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bb < al {
		goto V
	}
	am = bb
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = am >> (uint(b1) % 32)
	bc = 0
	bd = 80
	if ak != am {
		an = t
		ao = bc
		ap = bd
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(be))) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = be + 4
	an = t
	ao = bc
	ap = bd
g:
	*(*int32)(unsafe.Add(a, uint32(l0+ap))) = an
	if ao != 0 {
		goto b
	}
	goto v
K:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	C = f + 28
	u = (B - C) >> 2
	if u < 0 {
		goto X
	}
	if C != B {
		goto Y
	}
Z:
	ag = 0
h:
	if ag != 0 {
		goto b
	}
	goto L
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 99
	ag = 1
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	ag = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if ae&8 != 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bM <= (ac+ad-1)&(0-ac)-ad {
		goto ac
	}
ad:
	aU = 1
	aV = u - aU
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aV
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = bO + aU
	aX = aW - u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX
	af = aW
	aY = C + aV<<2
	D = aX
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bP
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(E+o<<2))) = af
ah:
	F = o
	G = o<<2 + E - 4
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 0 {
		goto i
	}
	aZ = F - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if D < a0 {
		F = aZ
		G = G - 4
		goto ai
	}
	if aZ+1 <= 0 {
		goto i
	}
	if D <= a0 {
		goto aj
	}
i:
	a1 = E - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a1
	if uint32(a1) <= uint32(B) {
		goto aa
	}
	H = G
	a2 = D
	a3 = F
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	a4 = a3 - 1
	if 0 <= a4 {
		H = H - 4
		a2 = bR
		a3 = a4
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o + 1
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a5 == 0 {
		goto al
	}
	a6 = a5
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	bT = bS + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(bT)
	goto Z
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bK <= (ac-1)&ad {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = u + aT
	aY = C
	D = aT
	goto ae
an:
	bL = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bL)
	goto ao
ac:
	bN = ae | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bN)
	goto ad
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(E+o<<2)))
	if af <= bQ {
		goto ah
	}
	goto ag
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	a6 = f
	goto am
M:
	bU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bU == 0 {
		p = ah
		goto P
	}
	goto N
O:
	an = 98
	ao = 1
	ap = 36
	goto g
Q:
	bW = J | 8
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = (K + a8 - 1) & (0 - a8)
	if ai-K < bX {
		L = ai
		ak = K
		goto f
	}
	bY = J | 40
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(bY)
	L = ai
	ak = K
	goto f
R:
	b0 = J | 16
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(b0)
	goto S
T:
	al = L
	goto U
V:
	am = al
	goto W
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq < r {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q < v {
		goto a
	}
	if aq <= q {
		goto ap
	}
	N = q
aq:
	if r <= v {
		goto ar
	}
	ar = r
as:
	if v == ar {
		goto at
	}
	O = ar
au:
	if N < O {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b5) <= uint32(bg+int32(uint32(N-O)>>(uint(b6)%32))<<2+4) {
		goto J
	}
	d = b
	j = O
	l = bg
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j < w {
		goto aw
	}
	if j == w {
		goto ax
	}
	bp = j
	bq = l
ay:
	R = bp
	S = bq
	aw = d - 16
j:
	if R <= N {
		d = aw
		j = R
		l = S
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	goto a
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = aq & (0 - b3)
	goto aq
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = (v + bf - 1) & (0 - bf)
	goto as
at:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = b4 + v
	goto au
aw:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = w - at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au < bh {
		goto k
	}
	av = P - as
	if au < av {
		goto k
	}
	if 0-av <= au {
		goto az
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = P + bi
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj >> (uint(Q) % 32)
	bk = as + bi
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bk >> (uint(Q) % 32)
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = w + bl
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm >> (uint(Q) % 32)
	bn = bl + at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bn >> (uint(Q) % 32)
	bo = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = (bj + bk) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = (bm + bn) >> (uint(bo) % 32)
	R = j
	S = l
	aw = d + 16
	goto j
az:
	b7 = base.I32_div_s(av*(w-j), bh)
	*(*int32)(unsafe.Add(a, uint32(l))) = P - b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = b8 + j
	S = l + 4
	aw = d - 16
	goto j
ax:
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = b9 + j
	bq = l + 4
	goto ay
x:
	V = 0 - r
	goto y
z:
	ay = 0 - q
	goto A
B:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = cc - x
	goto C
F:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bu = y - aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB < bu {
		goto l
	}
	aC = X - az
	if aB < aC {
		goto l
	}
	if 0-aC <= aB {
		goto aA
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = X + bv
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw >> (uint(Y) % 32)
	bx = az + bv
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx >> (uint(Y) % 32)
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = y + by
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bz >> (uint(Y) % 32)
	bA = by + aA
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bA >> (uint(Y) % 32)
	bB = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (bw + bx) >> (uint(bB) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = (bz + bA) >> (uint(bB) % 32)
	Z = n
	aa = k
	aD = e + 16
	goto d
aA:
	cf = base.I32_div_s(aC*(y-k), bu)
	*(*int32)(unsafe.Add(a, uint32(n))) = X - cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = n + 4
	aa = cg + k
	aD = e - 16
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = n + 4
	bD = ch + k
	goto H
}
func Fn16605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ce, i, ak, A, B, cf, cg, al, j, C, D, p, am, an, ao, E int32
	var ap, aq, ar, as, at, au, F, av, aw, G, q, ax, ay, az, r, aA int32
	var k, aB, l, ch, H, ci, aC, cj, aD, ck, aE, cl, aF, cm, aG, cn int32
	var aH, aI, aJ, aK, I, J, c, aL, aM, aN, co, cp, d, n, cq, cr int32
	var aO, cs, ct, cu, cv, s, aP, t, u, v, aQ, aR, aS, cw, K, aT int32
	var L, aU, cx, N, aV, O, P, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var cy, Q, a5, a6, a7, R, S, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var w, x, bh, bi, bj, T, bk, bl, bm, U, y, bn, bo, V, W, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, X, bz, Y, bA, e, f, bB int32
	var bC, bD, cz, Z, cA, bE, cB, bF, cC, bG, cD, bH, cE, bI, cF, bJ int32
	var bK, bL, bM, aa, ab, ac, z, bN, bO, ad, ae, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, af, bZ, ag, b0, g, h, b1, b2, b3, cG, ah int32
	var cH, b4, cI, b5, cJ, b6, cK, b7, cL, b8, cM, b9, ca, cb, cc, ai int32
	var aj, o, cd, cN int32
	_, _ = cs, cu
	ce = m.G0
	i = ce - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ak = l2 + 1
	A = ak << 2
	if uint32(A) <= 32512 {
		goto i
	}
	m.StepsLeft = b - 1
	cf = Fn16530(m, i+12, A)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	al = i
	j = cf
j:
	if l2 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	c = l2 - l4
	aL = c << 2
	aM = aL + 4
	if uint32(aM) <= 32512 {
		goto m
	}
	m.StepsLeft = b - 1
	co = Fn16530(m, i+12, aM)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = co
n:
	m.StepsLeft = b - 1
	n = Fn16603(m, d, j, ak, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if cr == 0 {
		goto o
	}
	if l2 == l4 {
		o = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = c - 1
	if z == 0 {
		ai = l0
		aj = ac
		goto d
	}
	bN = d + 8
	bO = z & 7
	if bO != 0 {
		goto p
	}
	af = l0
	bZ = bN
	ag = ac
	b0 = z
q:
	if uint32(c-2) < 7 {
		ai = af
		aj = ag
		goto d
	}
	g = af
	h = bZ
	b1 = ag
	b2 = b0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b3 = 4
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g+b3))) = cG
	ah = 8
	cH = *(*int32)(unsafe.Add(a, uint32(h+b3)))
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = cH
	b4 = 12
	cI = *(*int32)(unsafe.Add(a, uint32(h+ah)))
	*(*int32)(unsafe.Add(a, uint32(g+b4))) = cI
	b5 = 16
	cJ = *(*int32)(unsafe.Add(a, uint32(h+b4)))
	*(*int32)(unsafe.Add(a, uint32(g+b5))) = cJ
	b6 = 20
	cK = *(*int32)(unsafe.Add(a, uint32(h+b5)))
	*(*int32)(unsafe.Add(a, uint32(g+b6))) = cK
	b7 = 24
	cL = *(*int32)(unsafe.Add(a, uint32(h+b6)))
	*(*int32)(unsafe.Add(a, uint32(g+b7))) = cL
	b8 = 28
	cM = *(*int32)(unsafe.Add(a, uint32(h+b7)))
	*(*int32)(unsafe.Add(a, uint32(g+b8))) = cM
	b9 = 32
	ca = g + b9
	cb = *(*int32)(unsafe.Add(a, uint32(h+b8)))
	cc = b2 - ah
	if cc != 0 {
		g = ca
		h = h + b9
		b1 = cb
		b2 = cc
		goto r
	}
	ai = ca
	aj = cb
d:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	o = n
b:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cd != 0 {
		goto s
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
i:
	B = i - (A+15)&-16
	m.G0 = B
	al = B
	j = B
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	C = j + 4
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = l2 - 1
	if p == 0 {
		I = D
		J = C
		goto f
	}
	am = p & 7
	if am == 0 {
		goto t
	}
	an = am
	ao = D
	E = C
	ap = l1
	aq = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	ar = 1
	as = aq - ar
	at = 4
	au = E + at
	F = ap + at
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	aw = an - ar
	if aw != 0 {
		an = aw
		ao = av
		E = au
		ap = F
		aq = as
		goto u
	}
	G = av
	q = au
	ax = F
	ay = as
v:
	if uint32(l2-2) < 7 {
		I = G
		J = q
		goto f
	}
	az = G
	r = 0
	aA = ay
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + r
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	aB = 4
	l = r + ax
	ch = *(*int32)(unsafe.Add(a, uint32(l+aB)))
	*(*int32)(unsafe.Add(a, uint32(k+aB))) = ch
	H = 8
	ci = *(*int32)(unsafe.Add(a, uint32(l+H)))
	*(*int32)(unsafe.Add(a, uint32(k+H))) = ci
	aC = 12
	cj = *(*int32)(unsafe.Add(a, uint32(l+aC)))
	*(*int32)(unsafe.Add(a, uint32(k+aC))) = cj
	aD = 16
	ck = *(*int32)(unsafe.Add(a, uint32(l+aD)))
	*(*int32)(unsafe.Add(a, uint32(k+aD))) = ck
	aE = 20
	cl = *(*int32)(unsafe.Add(a, uint32(l+aE)))
	*(*int32)(unsafe.Add(a, uint32(k+aE))) = cl
	aF = 24
	cm = *(*int32)(unsafe.Add(a, uint32(l+aF)))
	*(*int32)(unsafe.Add(a, uint32(k+aF))) = cm
	aG = 28
	cn = *(*int32)(unsafe.Add(a, uint32(l+aG)))
	*(*int32)(unsafe.Add(a, uint32(k+aG))) = cn
	aH = 32
	aI = r + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(l+aH)))
	aK = aA - H
	if aK != 0 {
		az = aJ
		r = aI
		aA = aK
		goto w
	}
	I = aJ
	J = q + aI
f:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	goto l
t:
	G = D
	q = C
	ax = l1
	ay = p
	goto v
m:
	aN = al - (aL+19)&-16
	m.G0 = aN
	d = aN
	goto n
o:
	aO = d + 4
	if l4 < c {
		goto x
	}
	m.StepsLeft = b - 1
	cu = Fn16564(m, j, l3, l4, aO, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
y:
	if n != 0 {
		goto z
	}
A:
	a7 = l2<<2 - 4
	R = j + a7
	S = l1 + a7
	a8 = l2 + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 - 1
	if a9 <= 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	bc = 4
	if ba == bb {
		R = R - bc
		S = S - bc
		a8 = a9
		goto B
	}
	if uint32(bb) <= uint32(ba) {
		goto g
	}
C:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd - 1
	be = d + 4
	if bd == 0 {
		goto D
	}
	if base.B2i32(l0 == be)|base.B2i32(c < 2) != 0 {
		goto c
	}
	bm = (l2 + (l4 ^ -1)) << 2
	if bm == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+4, d+8, bm)
c:
	o = n
	goto b
x:
	m.StepsLeft = b - 1
	cs = Fn16564(m, j, aO, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto y
g:
	if l2 == l4 {
		o = n
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = c - 1
	if y == 0 {
		aa = l0
		ab = U
		goto h
	}
	bn = d + 8
	bo = y & 7
	if bo != 0 {
		goto E
	}
	X = l0
	bz = bn
	Y = U
	bA = y
F:
	if uint32(c-2) < 7 {
		aa = X
		ab = Y
		goto h
	}
	e = X
	f = bz
	bB = Y
	bC = bA
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	bD = 4
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e+bD))) = cz
	Z = 8
	cA = *(*int32)(unsafe.Add(a, uint32(f+bD)))
	*(*int32)(unsafe.Add(a, uint32(e+Z))) = cA
	bE = 12
	cB = *(*int32)(unsafe.Add(a, uint32(f+Z)))
	*(*int32)(unsafe.Add(a, uint32(e+bE))) = cB
	bF = 16
	cC = *(*int32)(unsafe.Add(a, uint32(f+bE)))
	*(*int32)(unsafe.Add(a, uint32(e+bF))) = cC
	bG = 20
	cD = *(*int32)(unsafe.Add(a, uint32(f+bF)))
	*(*int32)(unsafe.Add(a, uint32(e+bG))) = cD
	bH = 24
	cE = *(*int32)(unsafe.Add(a, uint32(f+bG)))
	*(*int32)(unsafe.Add(a, uint32(e+bH))) = cE
	bI = 28
	cF = *(*int32)(unsafe.Add(a, uint32(f+bH)))
	*(*int32)(unsafe.Add(a, uint32(e+bI))) = cF
	bJ = 32
	bK = e + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(f+bI)))
	bM = bC - Z
	if bM != 0 {
		e = bK
		f = f + bJ
		bB = bL
		bC = bM
		goto G
	}
	aa = bK
	ab = bL
h:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	o = n
	goto b
z:
	s = j + c<<2
	aP = 0
	if l4 != 1 {
		goto H
	}
	a0 = s
	a1 = s
	a2 = l3
	a3 = aP
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	cy = *(*int32)(unsafe.Add(a, uint32(a1)))
	Q = a4 + cy
	a5 = Q + a3
	*(*int32)(unsafe.Add(a, uint32(a0))) = a5
	a6 = base.B2i32(uint32(Q) < uint32(a4)) | base.B2i32(uint32(a5) < uint32(Q))
J:
	if a6 != 0 {
		goto C
	}
	goto A
H:
	t = s
	u = s
	v = l3
	aQ = l4 & -2
	aR = aP
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	K = aS + cw
	aT = aR + K
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	L = 4
	aU = *(*int32)(unsafe.Add(a, uint32(v+L)))
	cx = *(*int32)(unsafe.Add(a, uint32(u+L)))
	N = aU + cx
	aV = N + (base.B2i32(uint32(K) < uint32(aS)) | base.B2i32(uint32(aT) < uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(t+L))) = aV
	O = base.B2i32(uint32(N) < uint32(aU)) | base.B2i32(uint32(aV) < uint32(N))
	P = 8
	aW = t + P
	aX = v + P
	aY = u + P
	aZ = aQ - 2
	if aZ != 0 {
		t = aW
		u = aY
		v = aX
		aQ = aZ
		aR = O
		goto K
	}
	if l4&1 == 0 {
		a6 = O
		goto J
	}
	a0 = aW
	a1 = aY
	a2 = aX
	a3 = O
	goto I
D:
	bf = 1
	if c <= bf {
		goto L
	}
	bg = c
M:
	w = 4
	x = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg-1 == x {
		goto O
	}
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(w+d+bh)))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l0+w))) = bi - bj
	T = w + bh
	bk = x + bj
	if bi == 0 {
		w = T
		x = bk
		goto N
	}
	if base.B2i32(l0 == be)|base.B2i32(c <= x+2) != 0 {
		goto c
	}
	bl = (l4 ^ -1 + l2 - bk) << 2
	if bl == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+T, T+d+4, bl)
	o = n
	goto b
L:
	bg = bf
	goto M
O:
	o = n - 1
	goto b
E:
	V = l0
	W = bn
	bp = U
	bq = y
	br = bo
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	bs = 1
	bt = bq - bs
	bu = 4
	bv = W + bu
	bw = V + bu
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	by = br - bs
	if by != 0 {
		V = bw
		W = bv
		bp = bx
		bq = bt
		br = by
		goto P
	}
	X = bw
	bz = bv
	Y = bx
	bA = bt
	goto F
p:
	ad = l0
	ae = bN
	bP = ac
	bQ = z
	bR = bO
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bP
	bS = 1
	bT = bQ - bS
	bU = 4
	bV = ae + bU
	bW = ad + bU
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	bY = bR - bS
	if bY != 0 {
		ad = bW
		ae = bV
		bP = bX
		bQ = bT
		bR = bY
		goto Q
	}
	af = bW
	bZ = bV
	ag = bX
	b0 = bT
	goto q
s:
	m.StepsLeft = b - 1
	Fn16531(m, cd)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	y := m.M
	var D, aM, aN, aO, ac, aP, ad, aQ, aR, aS, ae, b, af, p, ag, c int32
	var ah, q, ai, aj, C, r, ak, z, al, f, am, g, an, h, ao, E int32
	var s, aT, aU, aV, aW, F, aX, aY, aZ, ap, b5, a0, aq, G, ar, H int32
	var as, A, at, I, au, a1, av, a2, aw, J, a3, ax, K, L, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, N, t, be, bf, bg, bh, O, bi int32
	var bj, bk, ay, b6, bl, az, P, aA, Q, aB, B, aC, R, aD, bm, aE int32
	var bn, aF, S, bo, aG, aH, T, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, aI, d, e, u, v, w, x, i, bE, U int32
	var b7, bF, V, W, b8, bG, aJ, b9, bH, bI, bJ, bK, X, bL, bM, bN int32
	var bO, bP, bQ, j, bR, Y, ca, bS, Z, aa, cb, bT, aK, cc, bU, bV int32
	var bW, bX, aL, bY, bZ, b0, b1, b2, b3, b4, k, l, n, o, ab int32
	_, _, _, _ = b7, b8, ca, cb
	D = 0
	aM = 2
	if base.B2i32(uint32(l0) < uint32(aM))|base.B2i32(uint32(l2) < uint32(aM)) != 0 {
		ab = D
		goto b
	}
	if (base.B2i32(l0 != l2)|base.B2i32(uint32(l1) <= uint32(l3)))&base.B2i32(uint32(l0) <= uint32(l2)) == 0 {
		goto f
	}
	aO = l2 - l0 - base.B2i32(uint32(l3) < uint32(l1))
	if uint32(aO) < 2 {
		ab = D
		goto b
	}
	ac = l0
	aP = l1
	ad = aO
	aQ = l3 - l1
	aR = 1
	aS = 0
g:
	ae = 1
	af = ac
	ag = aP
	ah = ad
	ai = aQ
	C = base.B2i32(uint32(ac) < uint32(ad))
	ak = ae
	al = ae
	am = aR
	an = aS
	ao = ae
	b = af
	p = ag
	c = ah
	q = ai
	aj = C
	r = ak
	z = al
	f = am
	g = an
	h = ao
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aj == 0 {
		goto h
	}
	if b == c {
		goto i
	}
	if uint32(c) <= 65535 {
		goto j
	}
	t = c - b - base.B2i32(uint32(q) < uint32(p))
	if uint32(t) < 2 {
		goto k
	}
	be = q - p
	if uint32(t) <= uint32(b) {
		goto l
	}
	bf = 1
	if uint32(t) < 256 {
		goto m
	}
	bg = 9
n:
	if uint32(t) < 16777216 {
		goto o
	}
	bh = 25
p:
	if uint32(t) < 65536 {
		goto q
	}
	O = bh
r:
	bi = int32(*(*uint8)(unsafe.Add(y, uint32(int32(uint32(t)>>(uint(O)%32)))+uint32(_consts[126]))))
	if uint32(b) < 256 {
		goto s
	}
	bj = 9
t:
	if uint32(b) < 16777216 {
		goto u
	}
	bk = 25
v:
	if uint32(b) < 65536 {
		goto w
	}
	ay = bk
x:
	b6 = int32(*(*uint8)(unsafe.Add(y, uint32(int32(uint32(b)>>(uint(ay)%32)))+uint32(_consts[126]))))
	bl = ay + b6
	az = O + bi - bl
	aA = t
	aB = be
	aC = int32(int64(int32(uint32(int32(uint32(p)>>(uint(bf)%32)))>>(uint(31-az)%32))) + int64(b<<(uint(az)%32)))
	aD = p << (uint(az) % 32)
	aE = 0
	aF = O ^ -1 + bl - bi
	P = aA
	Q = aB
	B = aC
	R = aD
	bm = aE
	bn = aF
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == B {
		goto z
	}
	S = base.B2i32(uint32(B) < uint32(P))
A:
	if S != 0 {
		goto B
	}
	bo = 0
C:
	if S != 0 {
		goto D
	}
	aG = 0
E:
	aH = P - bo - base.B2i32(uint32(Q) < uint32(aG))
	T = 1
	bp = Q - aG
	bq = bm<<(uint(T)%32) | S
	br = bn + T
	if br != 0 {
		aA = aH
		aB = bp
		aC = int32(uint32(B) >> (uint(T) % 32))
		aD = B<<31 | int32(uint32(R)>>(uint(T)%32))
		aE = bq
		aF = br
		P = aA
		Q = aB
		B = aC
		R = aD
		bm = aE
		bn = aF
		goto y
	}
	bs = base.B2i32(1 < uint32(aH))
	bt = bq + bs
	bu = bt*h + f
	bv = bt*g + z
	if bs == 0 {
		k = bv
		l = bu
		n = g
		o = h
		goto a
	}
	bw = aH
	bx = bp
	by = bv
	bz = bu
F:
	ah = bw
	ai = bx
	C = 0
	ak = by
	am = bz
	c = ah
	q = ai
	aj = C
	r = ak
	f = am
	goto c
b:
	m.StepsLeft = a
	return ab
f:
	aN = l0 - l2 - base.B2i32(uint32(l1) < uint32(l3))
	if uint32(aN) < 2 {
		ab = D
		goto b
	}
	ac = aN
	aP = l1 - l3
	ad = l2
	aQ = l3
	aR = D
	aS = 1
	goto g
a:
	*(*int32)(unsafe.Add(y, uint32(l4)+12)) = o
	*(*int32)(unsafe.Add(y, uint32(l4)+8)) = l
	*(*int32)(unsafe.Add(y, uint32(l4)+4)) = n
	*(*int32)(unsafe.Add(y, uint32(l4))) = k
	ab = 1
	goto b
d:
	aI = bD
	d = bA
	e = bB
	u = bC
	v = f
	w = g
	x = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aI == 0 {
		goto G
	}
	j = d - e
	if uint32(j) < 131072 {
		k = u
		l = v
		n = w
		o = x
		goto a
	}
	if uint32(j) <= uint32(e) {
		goto H
	}
	if base.B2i32(uint32(j) < uint32(e<<3))&base.B2i32(uint32(e) <= 536870911) == 0 {
		goto I
	}
	Y = e << 2
	ca = base.B2i32(uint32(j) < uint32(Y))
	if uint32(j) < uint32(Y) {
		goto J
	}
	bS = Y
K:
	Z = j - bS
	aa = e << 1
	cb = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto L
	}
	bT = aa
M:
	aK = Z - bT
	cc = base.B2i32(uint32(e) <= uint32(aK))
	if uint32(e) <= uint32(aK) {
		goto N
	}
	bU = 0
O:
	if uint32(Z) < uint32(aa) {
		goto P
	}
	bV = 2
Q:
	if uint32(j) < uint32(Y) {
		goto R
	}
	bW = 4
S:
	bX = bV | bW | cc
	aL = aK - bU
T:
	bY = base.B2i32(131071 < uint32(aL))
	bZ = bX + bY
	b0 = bZ*x + v
	b1 = bZ*w + u
	if bY == 0 {
		k = b1
		l = b0
		n = w
		o = x
		goto a
	}
	b2 = aL
	b3 = b1
	b4 = b0
U:
	aI = 0
	d = b2
	u = b3
	v = b4
	goto e
V:
	bA = c<<(uint(N)%32) | int32(uint32(q)>>(uint(N)%32))
	bB = b<<(uint(N)%32) | int32(uint32(p)>>(uint(N)%32))
	bC = z
	bD = 1
	goto d
h:
	if b == c {
		k = r
		l = f
		n = g
		o = h
		goto a
	}
	if uint32(b) <= 65535 {
		goto W
	}
	s = b - c - base.B2i32(uint32(p) < uint32(q))
	if uint32(s) < 2 {
		k = r
		l = f
		n = g
		o = h
		goto a
	}
	aT = p - q
	if uint32(s) <= uint32(c) {
		goto X
	}
	aU = 1
	if uint32(s) < 256 {
		goto Y
	}
	aV = 9
Z:
	if uint32(s) < 16777216 {
		goto aa
	}
	aW = 25
ab:
	if uint32(s) < 65536 {
		goto ac
	}
	F = aW
ad:
	aX = int32(*(*uint8)(unsafe.Add(y, uint32(int32(uint32(s)>>(uint(F)%32)))+uint32(_consts[126]))))
	if uint32(c) < 256 {
		goto ae
	}
	aY = 9
af:
	if uint32(c) < 16777216 {
		goto ag
	}
	aZ = 25
ah:
	if uint32(c) < 65536 {
		goto ai
	}
	ap = aZ
aj:
	b5 = int32(*(*uint8)(unsafe.Add(y, uint32(int32(uint32(c)>>(uint(ap)%32)))+uint32(_consts[126]))))
	a0 = ap + b5
	aq = F + aX - a0
	ar = s
	as = aT
	at = int32(int64(int32(uint32(int32(uint32(q)>>(uint(aU)%32)))>>(uint(31-aq)%32))) + int64(c<<(uint(aq)%32)))
	au = q << (uint(aq) % 32)
	av = 0
	aw = F ^ -1 + a0 - aX
	G = ar
	H = as
	A = at
	I = au
	a1 = av
	a2 = aw
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == A {
		goto al
	}
	J = base.B2i32(uint32(A) < uint32(G))
am:
	if J != 0 {
		goto an
	}
	a3 = 0
ao:
	if J != 0 {
		goto ap
	}
	ax = 0
aq:
	K = G - a3 - base.B2i32(uint32(H) < uint32(ax))
	L = 1
	a4 = H - ax
	a5 = a1<<(uint(L)%32) | J
	a6 = a2 + L
	if a6 != 0 {
		ar = K
		as = a4
		at = int32(uint32(A) >> (uint(L) % 32))
		au = A<<31 | int32(uint32(I)>>(uint(L)%32))
		av = a5
		aw = a6
		G = ar
		H = as
		A = at
		I = au
		a1 = av
		a2 = aw
		goto ak
	}
	a7 = a5 + base.B2i32(1 < uint32(K))
	a8 = a7*f + h
	a9 = r*a7 + g
	if uint32(K) < 2 {
		k = r
		l = f
		n = a9
		o = a8
		goto a
	}
	ba = K
	bb = a4
	bc = a9
	bd = a8
ar:
	af = ba
	ag = bb
	C = 1
	al = r
	an = bc
	ao = bd
	b = af
	p = ag
	aj = C
	z = al
	g = an
	h = ao
	goto c
W:
	E = 16
	bA = c<<(uint(E)%32) | int32(uint32(q)>>(uint(E)%32))
	bB = b<<(uint(E)%32) | int32(uint32(p)>>(uint(E)%32))
	bC = r
	bD = 0
	goto d
X:
	ba = s
	bb = aT
	bc = r + g
	bd = f + h
	goto ar
Y:
	aV = aU
	goto Z
aa:
	aW = 17
	goto ab
ac:
	F = aV
	goto ad
ae:
	aY = 1
	goto af
ag:
	aZ = 17
	goto ah
ai:
	ap = aY
	goto aj
al:
	J = base.B2i32(uint32(I) <= uint32(H))
	goto am
an:
	a3 = A
	goto ao
ap:
	ax = I
	goto aq
i:
	k = z
	l = f
	n = g
	o = h
	goto a
j:
	N = 16
	goto V
k:
	k = z
	l = f
	n = g
	o = h
	goto a
l:
	bw = t
	bx = be
	by = z + g
	bz = f + h
	goto F
m:
	bg = bf
	goto n
o:
	bh = 17
	goto p
q:
	O = bg
	goto r
s:
	bj = 1
	goto t
u:
	bk = 17
	goto v
w:
	ay = bj
	goto x
z:
	S = base.B2i32(uint32(R) <= uint32(Q))
	goto A
B:
	bo = B
	goto C
D:
	aG = R
	goto E
G:
	i = e - d
	if uint32(i) < 131072 {
		k = u
		l = v
		n = w
		o = x
		goto a
	}
	if uint32(i) <= uint32(d) {
		goto as
	}
	if base.B2i32(uint32(i) < uint32(d<<3))&base.B2i32(uint32(d) <= 536870911) == 0 {
		goto at
	}
	U = d << 2
	b7 = base.B2i32(uint32(i) < uint32(U))
	if uint32(i) < uint32(U) {
		goto au
	}
	bF = U
av:
	V = i - bF
	W = d << 1
	b8 = base.B2i32(uint32(V) < uint32(W))
	if uint32(V) < uint32(W) {
		goto aw
	}
	bG = W
ax:
	aJ = V - bG
	b9 = base.B2i32(uint32(d) <= uint32(aJ))
	if uint32(d) <= uint32(aJ) {
		goto ay
	}
	bH = 0
az:
	if uint32(V) < uint32(W) {
		goto aA
	}
	bI = 2
aB:
	if uint32(i) < uint32(U) {
		goto aC
	}
	bJ = 4
aD:
	bK = bI | bJ | b9
	X = aJ - bH
aE:
	bL = bK + base.B2i32(131071 < uint32(X))
	bM = bL*v + x
	bN = bL*u + w
	if uint32(X) < 131072 {
		k = u
		l = v
		n = bN
		o = bM
		goto a
	}
	bO = X
	bP = bN
	bQ = bM
aF:
	aI = 1
	e = bO
	w = bP
	x = bQ
	goto e
as:
	bO = i
	bP = u + w
	bQ = v + x
	goto aF
at:
	bE = base.I32_div_u_s(i, d)
	bK = bE
	X = i - bE*d
	goto aE
au:
	bF = 0
	goto av
aw:
	bG = 0
	goto ax
ay:
	bH = d
	goto az
aA:
	bI = 0
	goto aB
aC:
	bJ = 0
	goto aD
H:
	b2 = j
	b3 = u + w
	b4 = v + x
	goto U
I:
	bR = base.I32_div_u_s(j, e)
	bX = bR
	aL = j - bR*e
	goto T
J:
	bS = 0
	goto K
L:
	bT = 0
	goto M
N:
	bU = e
	goto O
P:
	bV = 0
	goto Q
R:
	bW = 0
	goto S
}
func Fn16827(m *base.Module, l0 int32, l1 int32) {
	Q := m.StepsLeft
	a := m.M
	var aG, b, R, y, h, aD, z, aH, ak, al, am, an, ao, e, A, S int32
	var B, f, C, T, D, E, ap, aq, ar, as, F, G, H, I, at, au int32
	var av, aw, J, K, L, N, ax, ay, az, O, i, j, c, k, U, l int32
	var g, n, V, o, p, q, r, s, t, u, v, w, x, P, aA, aB int32
	var aE, d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var aC, aF int32
	aG = m.G0
	b = aG + -64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	for {
		Q--
		if Q < 0 {
			Q = base.StepsOut(m, Q)
		}
		if z != 64 {
			aH = *(*int32)(unsafe.Add(a, uint32(l1+z)))
			*(*int32)(unsafe.Add(a, uint32(z+b))) = aH
			z = z + 4
			continue
		}
		break
		break
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = 3
	A = base.I32_rotl(an+((y^R)&h^R+aD), e)
	S = 7
	B = base.I32_rotl(R+al+(A&(h^y)^y), S)
	f = 11
	C = base.I32_rotl(y+am+(B&(A^h)^h), f)
	T = 19
	D = base.I32_rotl(h+ak+(C&(A^B)^A), T)
	E = base.I32_rotl(ao+A+(D&(B^C)^B), e)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = base.I32_rotl(B+as+(E&(D^C)^C), S)
	G = base.I32_rotl(C+ar+(F&(D^E)^D), f)
	H = base.I32_rotl(D+aq+(G&(F^E)^E), T)
	I = base.I32_rotl(E+ap+(H&(G^F)^F), e)
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = base.I32_rotl(F+aw+(I&(G^H)^G), S)
	K = base.I32_rotl(G+av+(J&(H^I)^H), f)
	L = base.I32_rotl(H+au+(K&(J^I)^I), T)
	N = base.I32_rotl(I+at+(L&(J^K)^J), e)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = base.I32_rotl(J+az+(N&(K^L)^K), S)
	i = base.I32_rotl(K+ay+(O&(L^N)^L), f)
	j = base.I32_rotl(L+ax+(i&(N^O)^N), T)
	c = 1518500249
	k = base.I32_rotl(an+N+(j&(i|O)|i&O)+c, e)
	U = 5
	l = base.I32_rotl(O+ao+(k&(i|j)|i&j)+c, U)
	g = 9
	n = base.I32_rotl(i+ap+(l&(k|j)|k&j)+c, g)
	V = 13
	o = base.I32_rotl(j+at+(n&(l|k)|l&k)+c, V)
	p = base.I32_rotl(al+k+(o&(l|n)|l&n)+c, e)
	q = base.I32_rotl(l+as+(p&(o|n)|o&n)+c, U)
	r = base.I32_rotl(n+aw+(q&(o|p)|o&p)+c, g)
	s = base.I32_rotl(o+az+(r&(q|p)|q&p)+c, V)
	t = base.I32_rotl(am+p+(s&(q|r)|q&r)+c, e)
	u = base.I32_rotl(q+ar+(t&(s|r)|s&r)+c, U)
	v = base.I32_rotl(r+av+(u&(s|t)|s&t)+c, g)
	w = base.I32_rotl(s+ay+(v&(u|t)|u&t)+c, V)
	x = base.I32_rotl(ak+t+(w&(u|v)|u&v)+c, e)
	P = base.I32_rotl(u+aq+(x&(w|v)|w&v)+c, U)
	aA = base.I32_rotl(v+au+(P&(w|x)|w&x)+c, g)
	aB = base.I32_rotl(w+ax+(aA&(P|x)|P&x)+c, V)
	aE = aB ^ aA
	d = 1859775393
	W = base.I32_rotl(an+x+(aE^P)+d, e)
	X = base.I32_rotl(P+ap+(W^aE)+d, g)
	Y = base.I32_rotl(aA+ao+(X^(W^aB))+d, f)
	Z = 15
	aa = base.I32_rotl(aB+at+(X^W^Y)+d, Z)
	ab = base.I32_rotl(am+W+(Y^X^aa)+d, e)
	ac = base.I32_rotl(X+av+(Y^aa^ab)+d, g)
	ad = base.I32_rotl(Y+ar+(ac^(aa^ab))+d, f)
	ae = base.I32_rotl(aa+ay+(ac^ab^ad)+d, Z)
	af = base.I32_rotl(al+ab+(ad^ac^ae)+d, e)
	ag = base.I32_rotl(ac+aw+(ad^ae^af)+d, g)
	ah = base.I32_rotl(ad+as+(ag^(ae^af))+d, f)
	ai = base.I32_rotl(ae+az+(ag^af^ah)+d, Z)
	aj = base.I32_rotl(ak+af+(ah^ag^ai)+d, e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + aj
	aC = base.I32_rotl(ag+au+(ah^ai^aj)+d, g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + R
	aF = base.I32_rotl(ah+aq+(ai^aj^aC)+d, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(ai+ax+(aC^aj^aF)+d, Z) + h
	m.StepsLeft = Q
	return
}
func Fn17481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bz, e, bA, N, at, au, av, x, aw, O, P, ax, Q, bB, bC int32
	var ay, R, az, S, T, aA, bD, U, V, W, y, X, bE, bF, aB, aC int32
	var Y, Z, aa, ab, aD, ac, aE, bG, aF, bH, bI, aG, q, bJ, bK, bL int32
	var bM, bN, ad, ae, bO, bP, bQ, aH, af, n, r, s, aI, f, aJ, bR int32
	var h, bS, ag, bT, z, aK, aL, bU, bV, ah, bW, A, aM, aN, bX, B int32
	var ai, aO, bY, aP, bZ, b0, b1, b2, aQ, b3, b4, aR, b5, b6, aS, b7 int32
	var b8, aT, b9, aU, ca, cb, cc, cd, ce, t, cf, cg, d, aV, ch, i int32
	var ci, aj, cj, C, aW, aX, ck, cl, ak, cm, D, aY, aZ, cn, a0, al int32
	var E, co, cp, a1, u, cq, am, cr, F, a2, a3, cs, ct, cu, a4, cv int32
	var cw, a5, cx, cy, a6, cz, a7, cA, cB, cC, cD, cE, v, cF, cG, a8 int32
	var cH, j, cI, an, cJ, G, a9, ba, cK, bb, bc, k, c, cL, g, cM int32
	var cN, ao, cO, H, bd, be, cP, ap, cQ, bf, aq, bg, bh, cR, bi, cS int32
	var cT, bj, ar, cU, cV, cW, cX, o, cY, I, cZ, bk, bl, c0, c1, c2 int32
	var c3, p, J, bm, c4, c5, as, c6, K, bn, bo, c7, bp, bq, br, c8 int32
	var c9, da, db, bs, dc, dd, bt, de, df, bu, dg, bv, dh, di, dj, dk int32
	var dl, w, dm, dn, do, bw, bx, by, l int32
	_, _, _, _, _, _ = b3, cf, ct, cF, da, dm
	L = 0
	bz = m.G0
	e = bz - 208
	m.G0 = e
	bA = *(*int32)(unsafe.Add(a, uint32(l7)))
	if L < bA {
		l = L
		goto b
	}
	N = 1
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aA <= 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	V = aA
	W = at
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(V+W) >> 1)
	X = *(*int32)(unsafe.Add(a, uint32(bD+y<<2)))
	if 0 <= X {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aB = bF + X&2147483647
w:
	m.StepsLeft = b - 1
	aC = Fn24546(m, l2, aB)
	a = m.M
	b = m.StepsLeft
	if aC < 0 {
		goto x
	}
	if aC == 0 {
		aa = y
		ab = U
		goto i
	}
	Y = V
	Z = y + 1
y:
	if Z < Y {
		V = Y
		W = Z
		goto u
	}
	q = 0
c:
	if q == 0 {
		l = N
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, l3, l6, l7)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bN {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ad == 0 {
		l = N
		goto b
	}
	if ad <= 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ae = Fn17078(m, ad*12)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if ae == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	Fn17080(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae
	aH = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aH <= 0 {
		by = aH
		goto k
	}
	af = l0 + 60
	n = l0 + 4
	r = ae
	s = bL
	aI = L
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + 140
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G0
	h = bR - 32
	m.G0 = h
	switch aJ {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	B = base.I32_rem_u_s(aJ&16777215, int32(19683))
	ai = 27
	aO = base.I32_div_u_s(B, ai)
	bY = base.I32_rem_u_s(aO, ai)
	aP = 96
	bZ = bY | aP
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(bZ)
	b0 = B - aO*ai | aP
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(b0)
	if 729 <= uint32(B) {
		goto D
	}
	aQ = 2
E:
	m.StepsLeft = b - 1
	b3 = Fn17184(m, f, h+21, aQ)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
l:
	m.G0 = h + 32
	aR = -1
	b5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < b5 {
		t = aR
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if b6 == 1 {
		goto F
	}
	aS = e + 140
	m.StepsLeft = b - 1
	b7 = Fn17224(m, aS)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn17308(m, n, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aT != 0 {
		t = aT
		goto d
	}
	m.StepsLeft = b - 1
	aU = Fn17487(m, af, aS)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aU == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	cb = Fn17224(m, aU)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn17535(m, n, cb, l7)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	t = cd
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	m.StepsLeft = b - 1
	cf = Fn17192(m, e+140)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d = e + 76
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = m.G0
	i = ch - 32
	m.G0 = i
	switch aV {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a0 = int32(uint32(aV) >> 24)
	al = 0
	if 207 < uint32(a0) {
		u = al
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[127])))
	if E == 0 {
		u = al
		goto g
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(E)+uint32(_consts[128]))))
	if co <= 0 {
		u = al
		goto g
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[129]))))
	if cp != 0 {
		goto J
	}
	a1 = 0
K:
	u = a1
g:
	if u == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	ct = Fn17184(m, d, u, 4)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
h:
	m.G0 = i + 32
	a4 = -1
	cv = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cv {
		v = a4
		goto e
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if cw == 1 {
		goto M
	}
	a5 = e + 76
	m.StepsLeft = b - 1
	cx = Fn17224(m, a5)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn17308(m, n, cx)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if a6 != 0 {
		v = a6
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn17487(m, af, a5)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if a7 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cB = Fn17224(m, a7)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cD = Fn17535(m, n, cB, l7)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	v = cD
e:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = v
	m.StepsLeft = b - 1
	cF = Fn17192(m, e+76)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2 <= uint32(a8) {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 55115366
	j = e + 12
	cI = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(j))) = 23198628
	an = *(*int32)(unsafe.Add(a, uint32(e+204)))
	if an == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	G = Fn17119(m, an)
	a = m.M
	b = m.StepsLeft
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if G <= 1023 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	ba = a9 | -32
S:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G + 1
T:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cK
m:
	bs = -1
	dc = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dc {
		w = bs
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if dd == 1 {
		goto U
	}
	bt = e + 12
	m.StepsLeft = b - 1
	de = Fn17224(m, bt)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn17308(m, n, de)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if bu != 0 {
		w = bu
		goto f
	}
	m.StepsLeft = b - 1
	bv = Fn17487(m, af, bt)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if bv == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	di = Fn17224(m, bv)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dk = Fn17535(m, n, di, l7)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	w = dk
f:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = w
	m.StepsLeft = b - 1
	dm = Fn17192(m, e+12)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l7)))
	if do <= 0 {
		goto W
	}
	l = 0
b:
	m.G0 = e + 208
	m.StepsLeft = b
	return l
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD != 0 {
		goto X
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aa<<2)))
	aG = bI
Y:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aG
	q = 1
	goto c
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if av <= 0 {
		goto Z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(x)+20))
	O = av
	P = at
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = O + P
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(au+ax&-2))))
	if Q < aw {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ay = bC + Q + (0 - aw)
ac:
	R = int32(uint32(ax) >> 1)
	m.StepsLeft = b - 1
	az = Fn24546(m, l2, ay)
	a = m.M
	b = m.StepsLeft
	if az < 0 {
		goto ad
	}
	if az == 0 {
		aa = R
		ab = x
		goto i
	}
	S = O
	T = R + 1
ae:
	if T < S {
		O = S
		P = T
		goto aa
	}
	q = 0
	goto c
Z:
	q = 0
	goto c
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ay = bB + Q
	goto ac
ad:
	S = R
	T = P
	goto ae
t:
	q = 0
	goto c
v:
	bE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aB = bE + X
	goto w
x:
	Y = y
	Z = W
	goto y
X:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aD+aa<<1))))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if aE <= ac {
		goto af
	}
	aF = ac
ag:
	aG = aF | 1610612736
	goto Y
af:
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aF = bG + (ac - aE)
	goto ag
a:
	m.StepsLeft = b
	return 0
z:
	l = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = by * 3
	l = N
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	l = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 55115368
	bV = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	ah = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if ah == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	A = Fn17119(m, ah)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if A <= 1023 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	aN = aM | -32
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A + 1
ak:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bX
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 55115366
	bS = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	ag = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if ag == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	z = Fn17119(m, ag)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if z <= 1023 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	aL = aK | -32
an:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z + 1
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bU
	goto l
al:
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bT)
	goto ao
am:
	aL = aK&31 | z<<5
	goto an
ah:
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bW)
	goto ak
ai:
	aN = aM&31 | A<<5
	goto aj
D:
	b1 = base.I32_div_u_s(B, int32(729))
	b2 = b1 + 96
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(b2)
	aQ = 3
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 30
	t = aR
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	t = -1
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 55115378
	cl = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	ak = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if ak == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	D = Fn17119(m, ak)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if D <= 1023 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	aZ = aY | -32
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 1
as:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cn
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 55115366
	ci = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	aj = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if aj == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	C = Fn17119(m, aj)
	a = m.M
	b = m.StepsLeft
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if C <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	aX = aW | -32
av:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 1
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ck
	goto h
at:
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cj)
	goto aw
au:
	aX = aW&31 | C<<5
	goto av
ap:
	cm = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cm)
	goto as
aq:
	aZ = aY&31 | D<<5
	goto ar
J:
	a1 = E + 55091073
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 55115366
	cq = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	am = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if am == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	F = Fn17119(m, am)
	a = m.M
	b = m.StepsLeft
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if F <= 1023 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	a3 = a2 | -32
az:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F + 1
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cs
	goto h
ax:
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cr)
	goto aA
ay:
	a3 = a2&31 | F<<5
	goto az
M:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 30
	v = a4
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	v = -1
	goto e
aB:
	bb = a8 & 16777215
	bc = base.I32_div_u_s(bb, int32(19683))
	if uint32(bb) < 14348907 {
		goto aC
	}
	k = bc - 729
aD:
	if uint32(k) <= 26 {
		goto aE
	}
	bp = 27
	bq = base.I32_div_u_s(k&65535, bp)
	br = 64
	c8 = bq | br
	*(*uint8)(unsafe.Add(a, uint32(e)+205)) = uint8(c8)
	c9 = k - bq*bp | br
	*(*uint8)(unsafe.Add(a, uint32(e)+204)) = uint8(c9)
	m.StepsLeft = b - 1
	da = Fn17184(m, e+12, e+204, 2)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto m
O:
	cH = *(*int32)(unsafe.Add(a, uint32(l7)))
	if cH <= 0 {
		goto aB
	}
	goto P
Q:
	cJ = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cJ)
	goto T
R:
	ba = a9&31 | G<<5
	goto S
aC:
	k = bc
	goto aD
aE:
	c = e + 12
	cL = m.G0
	g = cL - 32
	m.G0 = g
	cM = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cM {
		goto aF
	}
	ap = 0
	if k < ap {
		ar = ap
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cQ <= k {
		ar = ap
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bf != 0 {
		goto aG
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+k<<2)))
	bj = cT
aH:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bj
	ar = 1
n:
	if ar != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 55115366
	c5 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	as = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if as == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	K = Fn17119(m, as)
	a = m.M
	b = m.StepsLeft
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if K <= 1023 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	bo = bn | -32
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 1
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c7
o:
	m.G0 = g + 32
	goto m
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 55115366
	cN = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	ao = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if ao == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	H = Fn17119(m, ao)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if H <= 1023 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	be = bd | -32
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H + 1
aQ:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cP
	goto o
aN:
	cO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
	goto aQ
aO:
	be = bd&31 | H<<5
	goto aP
aG:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bf+k<<1))))
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	if bh <= aq {
		goto aR
	}
	bi = aq
aS:
	bj = bi | 1610612736
	goto aH
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	bi = cR + (aq - bh)
	goto aS
aI:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, l3, g+28, l7)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cW
	o = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cY = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	I = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if I == 0 {
		goto aT
	}
	bk = -1
	bl = base.B2i32(o == bk)
	if bl&0|base.B2i32(o < bk) != 0 {
		goto p
	}
	if bl|0 != 0 {
		goto aU
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(I+o<<1))))
	if c0 != 0 {
		goto p
	}
	p = o
	J = 8
q:
	if p <= 1023 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	bm = J | -32
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 1
r:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c4
	goto o
aT:
	cZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cZ)
	goto r
aU:
	if o != -1 {
		p = o
		J = 8
		goto q
	}
	m.StepsLeft = b - 1
	c2 = Fn17119(m, I)
	a = m.M
	b = m.StepsLeft
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = c2
	J = c3
	goto q
p:
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c1)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto r
aV:
	bm = J&31 | p<<5
	goto aW
aJ:
	c6 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c6)
	goto aM
aK:
	bo = bn&31 | K<<5
	goto aL
U:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 30
	w = bs
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	w = -1
	goto f
W:
	bw = aI + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bx <= bw {
		by = bx
		goto k
	}
	r = r + 12
	s = s + 4
	aI = bw
	goto A
}
func Fn18082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var db, ag, c, aS, bb, ah, Q, bc, bd, be, B, ai, aj, k, bf, bg int32
	var bh, dc, bi, ak, u, bj, dd, R, bk, bl, bm, bn, de, bo, bp, df int32
	var bq, br, al, bs, aT, S, d, am, bt, dg, aU, an, bu, C, T, ao int32
	var ap, l, bv, bw, bx, dh, by, aq, v, bz, di, U, bA, bB, bC, bD int32
	var dj, bE, bF, dk, bG, bH, ar, bI, aV, w, bJ, as, bK, dl, bL, V int32
	var dm, aW, dn, n, do, at, dp, e, au, bM, bN, av, bO, D, aw, ax int32
	var o, bP, bQ, bR, dq, bS, ay, x, bT, dr, W, bU, bV, bW, bX, ds int32
	var bY, bZ, dt, b0, b1, az, b2, aX, X, f, b3, g, du, dv, b4, b5 int32
	var E, dw, dx, dy, dz, dA, dB, dC, aA, Y, dD, aY, dE, F, dF, dG int32
	var b6, G, dH, dI, H, dJ, dK, dL, dM, dN, dO, aB, dP, s, b7, dQ int32
	var dR, dS, dT, b8, b9, ca, cb, cc, dU, Z, aZ, I, a0, dV, dW, cd int32
	var ce, a1, cf, aC, cg, J, aD, aE, p, ch, ci, cj, dX, ck, aF, y int32
	var cl, dY, aa, cm, cn, co, cp, dZ, cq, cr, d0, cs, ct, aG, cu, a2 int32
	var ab, h, i, d1, d2, cv, cw, K, d3, d4, d5, d6, d7, d8, d9, aH int32
	var ac, ea, a3, eb, L, ec, ed, cx, N, ee, ef, O, eg, eh, ei, ej int32
	var ek, el, aI, em, t, cy, en, eo, ep, eq, cz, cA, cB, cC, cD, er int32
	var ad, aJ, es, et, cE, eu, cF, cG, ev, ew, ex, ey, ez, eA, cH, cI int32
	var aK, cJ, a4, cK, eB, eC, cL, cM, eD, cN, aL, cO, P, aM, aN, q int32
	var cP, cQ, cR, eE, cS, aO, z, cT, eF, ae, cU, cV, cW, cX, eG, cY int32
	var cZ, eH, c0, c1, aP, c2, a5, af, aQ, c3, a6, aR, eI, a7, a8, eJ int32
	var a9, c4, r, c5, c6, c7, A, ba, c8, eK, eL, c9, da, j int32
	_, _, _ = dV, es, eB
	db = m.G0
	ag = db - 16
	m.G0 = ag
	c = l0 + 380
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch aS - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = 0
	if base.B2i32(aQ == c3)|base.B2i32(aS < 3) == c3 {
		goto S
	}
	if aS == 0 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = da
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = da
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1
	goto s
V:
	m.G0 = ag + 16
	m.StepsLeft = b
	return j
a:
	goto V
R:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if cM == eD {
		goto U
	}
	cN = cM - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = cN
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(cN+aL))))
	P = cO & 255
	if 0 <= cO {
		j = P
		goto a
	}
	if P&192 != 128 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 0 {
		goto b
	}
	aN = aM - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aN))))
	if uint32((q+62)&255) <= 50 {
		goto W
	}
	if base.B2i32(aN <= 0)|base.B2i32(-65 < base.I32_extend8_s(q)) != 0 {
		goto b
	}
	cS = P & 63
	aO = aM - 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aO))))
	if uint32((z+32)&255) <= 20 {
		goto X
	}
	if base.B2i32(aO <= 0)|base.B2i32(-65 < base.I32_extend8_s(z)) != 0 {
		goto b
	}
	cY = aM - 3
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cY))))
	if 4 < uint32((cZ+16)&255) {
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>4))+uint32(_consts[130]))))
	c0 = cZ & 7
	if int32(uint32(eH)>>(uint(c0)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	c1 = z<<12&258048 | c0<<18
	aP = c1 | (q<<6&4032 | cS)
	c2 = 65534
	if base.B2i32(uint32(aP) < 64976)|1|(base.B2i32(aP&c2 != c2)|base.B2i32(1114111 < uint32(c1)))&base.B2i32(65008 <= uint32(aP)) != 0 {
		a5 = aP
		goto t
	}
	af = 1114111
l:
	j = af
	goto a
Q:
	bb = -1
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == 0 {
		j = bb
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(Q+ah-1))))
	if 0 <= bc {
		goto Y
	}
	bd = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	be = int32(*(*int8)(unsafe.Add(a, uint32(bd+Q))))
	B = be & 255
	if be < 0 {
		goto Z
	}
	d = B
aa:
	if d < 65536 {
		goto ab
	}
	am = (int32(uint32(d)>>10) + 55232) & 65535
ac:
	if am < 768 {
		goto ad
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>5))+uint32(_consts[131]))))
	if bt == 0 {
		goto ae
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[132])))
	if int32(uint32(dg)>>(uint(am)%32))&1 == 0 {
		goto af
	}
	if d&2096897 == 3841 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU == 0 {
		goto ag
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(an+aU-1))))
	if 0 <= bu {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aU - 1
	C = ag + 12
	T = bu & 255
	if T&192 != 128 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if ao <= 0 {
		goto c
	}
	ap = ao - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(an+ap))))
	if uint32((l+62)&255) <= 50 {
		goto ai
	}
	if base.B2i32(ap <= 0)|base.B2i32(-65 < base.I32_extend8_s(l)) != 0 {
		goto c
	}
	by = T & 63
	aq = ao - 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(an+aq))))
	if uint32((v+32)&255) <= 20 {
		goto aj
	}
	if base.B2i32(aq <= 0)|base.B2i32(-65 < base.I32_extend8_s(v)) != 0 {
		goto c
	}
	bE = ao - 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(an+bE))))
	if 4 < uint32((bF+16)&255) {
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>4))+uint32(_consts[130]))))
	bG = bF & 7
	if int32(uint32(dk)>>(uint(bG)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	bH = v<<12&258048 | bG<<18
	ar = bH | (l<<6&4032 | by)
	bI = 65534
	if base.B2i32(uint32(ar) < 64976)|1|(base.B2i32(ar&bI != bI)|base.B2i32(1114111 < uint32(bH)))&base.B2i32(65008 <= uint32(ar)) != 0 {
		aV = ar
		goto u
	}
	w = 1114111
m:
	bJ = 65535
	if bJ < w {
		goto ak
	}
	as = w
al:
	if 192 <= as {
		goto am
	}
an:
	j = d
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah - 1
	j = bc
	goto a
Z:
	if B&192 != 128 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 0 {
		goto d
	}
	aj = ai - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aj))))
	if uint32((k+62)&255) <= 50 {
		goto ao
	}
	if base.B2i32(aj <= 0)|base.B2i32(-65 < base.I32_extend8_s(k)) != 0 {
		goto d
	}
	bi = B & 63
	ak = ai - 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ak))))
	if uint32((u+32)&255) <= 20 {
		goto ap
	}
	if base.B2i32(ak <= 0)|base.B2i32(-65 < base.I32_extend8_s(u)) != 0 {
		goto d
	}
	bo = ai - 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bo))))
	if 4 < uint32((bp+16)&255) {
		goto d
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[130]))))
	bq = bp & 7
	if int32(uint32(df)>>(uint(bq)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	br = u<<12&258048 | bq<<18
	al = br | (k<<6&4032 | bi)
	bs = 65534
	if base.B2i32(uint32(al) < 64976)|1|(base.B2i32(al&bs != bs)|base.B2i32(1114111 < uint32(br)))&base.B2i32(65008 <= uint32(al)) != 0 {
		aT = al
		goto v
	}
	S = 1114111
n:
	d = S
	goto aa
F:
	S = 65533
	goto n
v:
	S = aT
	goto n
aq:
	aT = 65533
	goto v
d:
	goto aq
ao:
	if uint32(k) <= 223 {
		goto ar
	}
	if uint32(k) <= 239 {
		goto as
	}
	bg = k & 7
	bh = int32(uint32(B)>>4)&11 + 23198528
at:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if int32(uint32(dc)>>(uint(bg)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	goto F
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	S = B&63 | k<<6 - 12288
	goto n
as:
	bf = 5
	bg = int32(uint32(B)>>(uint(bf)%32)) & bf
	bh = k&15 + 8971421
	goto at
ap:
	if uint32(u) <= 239 {
		goto au
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[130]))))
	if int32(uint32(de)>>(uint(u&7)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto F
au:
	bj = u & 15
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[133]))))
	if int32(uint32(dd)>>(uint(int32(uint32(k)>>5))%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	R = k<<6&4032 | bj<<12 | bi
	if base.B2i32(uint32(R) < 64976)|1 != 0 {
		aT = R
		goto v
	}
	bk = 65535
	bl = 65534
	if R&bl == bl {
		goto av
	}
	bm = R
aw:
	if uint32(R) < 65008 {
		goto ax
	}
	bn = bm
ay:
	S = bn
	goto n
av:
	bm = bk
	goto aw
ax:
	bn = bk
	goto ay
ab:
	am = d
	goto ac
ad:
	j = d
	goto a
ae:
	j = d
	goto a
af:
	j = d
	goto a
h:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V + dm
	aW = 0
	dn = m.G0
	n = dn + -64
	m.G0 = n
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	if do <= aW {
		goto az
	}
	cL = aW
aA:
	m.G0 = n - -64
	if cL != 0 {
		goto s
	}
	j = bb
	goto a
E:
	if uint32(d) < 55296 {
		V = 3
		goto h
	}
	if uint32(d-1114112) < 4293910528 {
		V = 0
		goto h
	}
	if uint32(d) < 65536 {
		goto aB
	}
	bL = 4
aC:
	V = bL
	goto h
ag:
	j = d
	goto a
ah:
	j = d
	goto a
aD:
	dl = *(*int32)(unsafe.Add(a, uint32(bK<<2)+uint32(_consts[134])))
	if int32(uint32(dl)>>(uint(as)%32))&1 == 0 {
		goto aE
	}
	if uint32(d) < 128 {
		V = 1
		goto h
	}
	if 2048 <= uint32(d) {
		goto E
	}
	V = 2
	goto h
G:
	w = 65533
	goto m
u:
	w = aV
	goto m
aF:
	aV = 65533
	goto u
c:
	goto aF
ai:
	if uint32(l) <= 223 {
		goto aG
	}
	if uint32(l) <= 239 {
		goto aH
	}
	bw = l & 7
	bx = int32(uint32(T)>>4)&11 + 23198528
aI:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if int32(uint32(dh)>>(uint(bw)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	goto G
aG:
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	w = T&63 | l<<6 - 12288
	goto m
aH:
	bv = 5
	bw = int32(uint32(T)>>(uint(bv)%32)) & bv
	bx = l&15 + 8971421
	goto aI
aj:
	if uint32(v) <= 239 {
		goto aJ
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[130]))))
	if int32(uint32(dj)>>(uint(v&7)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	goto G
aJ:
	bz = v & 15
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[133]))))
	if int32(uint32(di)>>(uint(int32(uint32(l)>>5))%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	U = l<<6&4032 | bz<<12 | by
	if base.B2i32(uint32(U) < 64976)|1 != 0 {
		aV = U
		goto u
	}
	bA = 65535
	bB = 65534
	if U&bB == bB {
		goto aK
	}
	bC = U
aL:
	if uint32(U) < 65008 {
		goto aM
	}
	bD = bC
aN:
	w = bD
	goto m
aK:
	bC = bA
	goto aL
aM:
	bD = bA
	goto aN
ak:
	as = (int32(uint32(w)>>10) + 55232) & bJ
	goto al
am:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>5))+uint32(_consts[135]))))
	if bK != 0 {
		goto aD
	}
	goto an
aE:
	j = d
	goto a
aB:
	bL = 3
	goto aC
az:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	dp = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(dp)
	*(*int32)(unsafe.Add(a, uint32(n))) = 23198628
	e = l0 + 380
	au = at
	bM = aW
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = au - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = bN
	av = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(av+bN))))
	D = bO & 255
	if bO < 0 {
		goto aP
	}
	f = D
aQ:
	b3 = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if f < du {
		I = b3
		goto H
	}
	if uint32(f) <= 65535 {
		goto aR
	}
aS:
	if f&-1024 != 55296 {
		goto aT
	}
	aY = 1
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(aY) < uint32(dE) {
		s = aY
		goto o
	}
	F = aY
aU:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	if uint32(dF) <= uint32(F) {
		Z = 0
		goto i
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(dG) <= uint32(F) {
		s = F
		goto o
	}
	b6 = F & 6
	if 3 <= uint32(b6) {
		goto aV
	}
	aZ = int32(uint32(b6) >> 1)
I:
	I = aZ
H:
	a0 = I & 255
	if base.B2i32(a0 == 0)&base.B2i32(au != at) != 0 {
		a4 = au
		goto w
	}
	m.StepsLeft = b - 1
	dV = Fn17203(m, n, f)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto j
	}
	if a0 == 0 {
		goto J
	}
	cd = bM & 255
	if uint32(cd) < uint32(a0) {
		goto aW
	}
	ce = 0
aX:
	if ce == 0 {
		goto aY
	}
	if uint32(I) < 256 {
		goto x
	}
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 == 0 {
		goto x
	}
	cf = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = cf
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(aC+cf))))
	J = cg & 255
	if cg < 0 {
		goto aZ
	}
	h = J
a0:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if h < d1 {
		goto L
	}
	if uint32(h) <= 65535 {
		goto a1
	}
a2:
	if h&-1024 != 55296 {
		goto a3
	}
	a3 = 1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(i)+22)))
	if uint32(a3) < uint32(eb) {
		t = a3
		goto p
	}
	L = a3
a4:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(i)+30)))
	if uint32(ec) <= uint32(L) {
		ad = 0
		goto k
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(i)+26)))
	if uint32(ed) <= uint32(L) {
		t = L
		goto p
	}
	cx = L & 6
	if 3 <= uint32(cx) {
		goto a5
	}
	aJ = int32(uint32(cx) >> 1)
M:
	if aJ != 0 {
		goto a6
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
x:
	cE = 0
	eu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cF = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if cF < cE {
		goto a7
	}
	cG = cF >> 5
a8:
	m.StepsLeft = b - 1
	Fn17234(m, n, cG)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	Fn17733(m, ew, n, l0+404, l1)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ey {
		cK = cE
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 3
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if cH < 0 {
		goto ba
	}
	cI = cH >> 5
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = cI
bc:
	cK = 1
a9:
	m.StepsLeft = b - 1
	eB = Fn17192(m, n)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto j
	}
	cL = cK
	goto aA
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = a4
	goto bc
aP:
	if D&192 != 128 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw <= 0 {
		goto e
	}
	ax = aw - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(av+ax))))
	if uint32((o+62)&255) <= 50 {
		goto be
	}
	if base.B2i32(ax <= 0)|base.B2i32(-65 < base.I32_extend8_s(o)) != 0 {
		goto e
	}
	bS = D & 63
	ay = aw - 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(av+ay))))
	if uint32((x+32)&255) <= 20 {
		goto bf
	}
	if base.B2i32(ay <= 0)|base.B2i32(-65 < base.I32_extend8_s(x)) != 0 {
		goto e
	}
	bY = aw - 3
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(av+bY))))
	if 4 < uint32((bZ+16)&255) {
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[130]))))
	b0 = bZ & 7
	if int32(uint32(dt)>>(uint(b0)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	b1 = x<<12&258048 | b0<<18
	az = b1 | (o<<6&4032 | bS)
	b2 = 65534
	if base.B2i32(uint32(az) < 64976)|1|(base.B2i32(az&b2 != b2)|base.B2i32(1114111 < uint32(b1)))&base.B2i32(65008 <= uint32(az)) != 0 {
		aX = az
		goto y
	}
	X = 1114111
q:
	f = X
	goto aQ
N:
	X = 65533
	goto q
y:
	X = aX
	goto q
bg:
	aX = 65533
	goto y
e:
	goto bg
be:
	if uint32(o) <= 223 {
		goto bh
	}
	if uint32(o) <= 239 {
		goto bi
	}
	bQ = o & 7
	bR = int32(uint32(D)>>4)&11 + 23198528
bj:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if int32(uint32(dq)>>(uint(bQ)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	goto N
bh:
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	X = D&63 | o<<6 - 12288
	goto q
bi:
	bP = 5
	bQ = int32(uint32(D)>>(uint(bP)%32)) & bP
	bR = o&15 + 8971421
	goto bj
bf:
	if uint32(x) <= 239 {
		goto bk
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[130]))))
	if int32(uint32(ds)>>(uint(x&7)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	goto N
bk:
	bT = x & 15
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[133]))))
	if int32(uint32(dr)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	W = o<<6&4032 | bT<<12 | bS
	if base.B2i32(uint32(W) < 64976)|1 != 0 {
		aX = W
		goto y
	}
	bU = 65535
	bV = 65534
	if W&bV == bV {
		goto bl
	}
	bW = W
bm:
	if uint32(W) < 65008 {
		goto bn
	}
	bX = bW
bo:
	X = bX
	goto q
bl:
	bW = bU
	goto bm
bn:
	bX = bU
	goto bo
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(f)>>8)))))
	b5 = 0
	if base.B2i32(b4 == b5)|base.B2i32(int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&b4 == b5) != 0 {
		I = b3
		goto H
	}
	goto aS
i:
	aZ = Z
	goto I
o:
	b7 = 0
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if uint32(s) <= uint32(dQ) {
		Z = b7
		goto i
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if s == dR|1 {
		Z = b7
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(s) < uint32(b8) {
		goto bp
	}
	b9 = dT + (s - b8)
bq:
	ca = dS + b9&65534
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	cc = int32(uint32(cb) >> 8)
	if cb&128 == 0 {
		Z = cc
		goto i
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ca-1))))
	Z = dU<<8 | cc
	goto i
aT:
	E = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(f) <= 65535 {
		goto br
	}
	if uint32(f) <= 1114111 {
		goto bs
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aA = dC - 1
z:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(dw+aA<<1))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(Y) < uint32(dD) {
		s = Y
		goto o
	}
	if uint32(Y) < 64512 {
		F = Y
		goto aU
	}
	aZ = int32(uint32(Y)>>1) & 255 * 257
	goto I
br:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dx+int32(uint32(f)>>5)&134217726))))
	aA = dy + f&63
	goto z
bs:
	dz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if !(dz <= f) {
		m.StepsLeft = b - 1
		dB = Fn17626(m, E, f)
		a = m.M
		b = m.StepsLeft
		aA = dB
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aA = dA - 2
	goto z
aV:
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	H = f + int32(uint32(F)>>3) - dI
	if uint32(H) <= 65535 {
		goto bt
	}
	if uint32(H) <= 1114111 {
		goto bu
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aB = dO - 1
A:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dH+aB<<1))))
	s = dP
	goto o
bt:
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ+int32(uint32(H)>>5)&134217726))))
	aB = dK + H&63
	goto A
bu:
	dL = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if !(dL <= H) {
		m.StepsLeft = b - 1
		dN = Fn17626(m, G, H)
		a = m.M
		b = m.StepsLeft
		aB = dN
		goto A
	}
	dM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aB = dM - 2
	goto A
bp:
	b9 = s
	goto bq
w:
	goto bd
j:
	m.StepsLeft = b
	return 0
J:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = int32(uint32(I) >> 8)
	if cJ == 0 {
		a4 = aK
		goto w
	}
	if aK != 0 {
		au = aK
		bM = cJ
		goto aO
	}
	a4 = aK
	goto w
aW:
	ce = cd
	goto aX
aY:
	switch I - 33154 {
	case 0, 2:
		goto K
	default:
		goto J
	}
bv:
	goto x
aZ:
	if J&192 != 128 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= 0 {
		goto f
	}
	aE = aD - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aE))))
	if uint32((p+62)&255) <= 50 {
		goto bw
	}
	if base.B2i32(aE <= 0)|base.B2i32(-65 < base.I32_extend8_s(p)) != 0 {
		goto f
	}
	ck = J & 63
	aF = aD - 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aF))))
	if uint32((y+32)&255) <= 20 {
		goto bx
	}
	if base.B2i32(aF <= 0)|base.B2i32(-65 < base.I32_extend8_s(y)) != 0 {
		goto f
	}
	cq = aD - 3
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aC+cq))))
	if 4 < uint32((cr+16)&255) {
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>4))+uint32(_consts[130]))))
	cs = cr & 7
	if int32(uint32(d0)>>(uint(cs)%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	ct = y<<12&258048 | cs<<18
	aG = ct | (p<<6&4032 | ck)
	cu = 65534
	if base.B2i32(uint32(aG) < 64976)|1|(base.B2i32(aG&cu != cu)|base.B2i32(1114111 < uint32(ct)))&base.B2i32(65008 <= uint32(aG)) != 0 {
		a2 = aG
		goto B
	}
	ab = 1114111
r:
	h = ab
	goto a0
O:
	ab = 65533
	goto r
B:
	ab = a2
	goto r
by:
	a2 = 65533
	goto B
f:
	goto by
bw:
	if uint32(p) <= 223 {
		goto bz
	}
	if uint32(p) <= 239 {
		goto bA
	}
	ci = p & 7
	cj = int32(uint32(J)>>4)&11 + 23198528
bB:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if int32(uint32(dX)>>(uint(ci)%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	goto O
bz:
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	ab = J&63 | p<<6 - 12288
	goto r
bA:
	ch = 5
	ci = int32(uint32(J)>>(uint(ch)%32)) & ch
	cj = p&15 + 8971421
	goto bB
bx:
	if uint32(y) <= 239 {
		goto bC
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[130]))))
	if int32(uint32(dZ)>>(uint(y&7)%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	goto O
bC:
	cl = y & 15
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[133]))))
	if int32(uint32(dY)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	aa = p<<6&4032 | cl<<12 | ck
	if base.B2i32(uint32(aa) < 64976)|1 != 0 {
		a2 = aa
		goto B
	}
	cm = 65535
	cn = 65534
	if aa&cn == cn {
		goto bD
	}
	co = aa
bE:
	if uint32(aa) < 65008 {
		goto bF
	}
	cp = co
bG:
	ab = cp
	goto r
bD:
	co = cm
	goto bE
bF:
	cp = cm
	goto bG
a6:
	m.StepsLeft = b - 1
	es = Fn17203(m, n, h)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto j
	}
	if 255 < uint32(aJ) {
		goto K
	}
	goto bv
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d2+int32(uint32(h)>>8)))))
	cw = 0
	if base.B2i32(cv == cw)|base.B2i32(int32(1)<<(uint(int32(uint32(h)>>5)&7)%32)&cv == cw) != 0 {
		goto L
	}
	goto a2
k:
	aJ = ad
	goto M
p:
	cy = 0
	en = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	if uint32(t) <= uint32(en) {
		ad = cy
		goto k
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	if t == eo|1 {
		ad = cy
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(i)+22)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+26)))
	if uint32(t) < uint32(cz) {
		goto bH
	}
	cA = eq + (t - cz)
bI:
	cB = ep + cA&65534
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	cD = int32(uint32(cC) >> 8)
	if cC&128 == 0 {
		ad = cD
		goto k
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cB-1))))
	ad = er<<8 | cD
	goto k
a3:
	K = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(h) <= 65535 {
		goto bJ
	}
	if uint32(h) <= 1114111 {
		goto bK
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aH = d9 - 1
C:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d3+aH<<1))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(i)+22)))
	if uint32(ac) < uint32(ea) {
		t = ac
		goto p
	}
	if uint32(ac) < 64512 {
		L = ac
		goto a4
	}
	aJ = int32(uint32(ac)>>1) & 255 * 257
	goto M
bJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4+int32(uint32(h)>>5)&134217726))))
	aH = d5 + h&63
	goto C
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if !(d6 <= h) {
		m.StepsLeft = b - 1
		d8 = Fn17626(m, K, h)
		a = m.M
		b = m.StepsLeft
		aH = d8
		goto C
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aH = d7 - 2
	goto C
a5:
	N = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	O = h + int32(uint32(L)>>3) - ef
	if uint32(O) <= 65535 {
		goto bL
	}
	if uint32(O) <= 1114111 {
		goto bM
	}
	el = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aI = el - 1
D:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ee+aI<<1))))
	t = em
	goto p
bL:
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(eg+int32(uint32(O)>>5)&134217726))))
	aI = eh + O&63
	goto D
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if !(ei <= O) {
		m.StepsLeft = b - 1
		ek = Fn17626(m, N, O)
		a = m.M
		b = m.StepsLeft
		aI = ek
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aI = ej - 2
	goto D
bH:
	cA = t
	goto bI
a7:
	cG = eu
	goto a8
ba:
	cI = eA
	goto bb
P:
	af = 65533
	goto l
t:
	af = a5
	goto l
bN:
	a5 = 65533
	goto t
b:
	goto bN
W:
	if uint32(q) <= 223 {
		goto bO
	}
	if uint32(q) <= 239 {
		goto bP
	}
	cQ = q & 7
	cR = int32(uint32(P)>>4)&11 + 23198528
bQ:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if int32(uint32(eE)>>(uint(cQ)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	goto P
bO:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = P&63 | q<<6 - 12288
	goto l
bP:
	cP = 5
	cQ = int32(uint32(P)>>(uint(cP)%32)) & cP
	cR = q&15 + 8971421
	goto bQ
X:
	if uint32(z) <= 239 {
		goto bR
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[130]))))
	if int32(uint32(eG)>>(uint(z&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	goto P
bR:
	cT = z & 15
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[133]))))
	if int32(uint32(eF)>>(uint(int32(uint32(q)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	ae = q<<6&4032 | cT<<12 | cS
	if base.B2i32(uint32(ae) < 64976)|1 != 0 {
		a5 = ae
		goto t
	}
	cU = 65535
	cV = 65534
	if ae&cV == cV {
		goto bS
	}
	cW = ae
bT:
	if uint32(ae) < 65008 {
		goto bU
	}
	cX = cW
bV:
	af = cX
	goto l
bS:
	cW = cU
	goto bT
bU:
	cX = cU
	goto bV
S:
	a6 = l0 + 404
	aR = aQ - 1
	eI = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(a6)+4)))
	if a7 < 0 {
		goto bW
	}
	a8 = a7 >> 5
bX:
	if uint32(a8) <= uint32(aR) {
		A = 65535
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if a7&2 != 0 {
		goto bY
	}
	a9 = eJ
bZ:
	c4 = a9 + aR<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	if r&63488 != 55296 {
		A = r
		goto g
	}
	if r&1024 == 0 {
		goto b0
	}
	if aR <= 0 {
		A = r
		goto g
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c4-2))))
	if c7&64512 != 55296 {
		A = r
		goto g
	}
	A = r + c7<<10 - 56613888
g:
	ba = A
b1:
	if uint32(ba) < 65536 {
		goto b2
	}
	c8 = -2
b3:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = c8 + eK
	j = ba
	goto a
bW:
	a8 = eI
	goto bX
bY:
	a9 = l0 + 410
	goto bZ
b0:
	c5 = aR + 1
	if c5 == a8 {
		A = r
		goto g
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(a9+c5<<1))))
	if c6&64512 != 56320 {
		A = r
		goto g
	}
	ba = r<<10 + c6 - 56613888
	goto b1
b2:
	c8 = -1
	goto b3
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = aQ
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if aQ == eL {
		goto b4
	}
	c9 = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = c9
	goto s
b4:
	c9 = 1
	goto b5
}
func Fn18464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, i, ae, af, a9, ba, ag, ah, y, ai, aj, ak, J, z, bb int32
	var bc, bd, al, f, am, r, an, s, ao, A, be, bf, p, bg, ap, K int32
	var L, bh, bi, B, aq, de, df, C, ar, dg, dh, di, bj, bk, bl, bm int32
	var dj, bn, as, N, dk, dl, t, O, at, bo, bp, bq, br, bs, bt, au int32
	var D, bu, bv, dm, bw, bx, by, av, bz, bA, bB, bC, aw, E, bD, bE int32
	var ax, ay, bF, bG, bH, bI, bJ, az, aA, aB, bK, bL, bM, bN, aC, bO int32
	var aD, aE, aF, aG, aH, aI, bP, k, aJ, F, bQ, P, dn, Q, R, do int32
	var aK, bR, c, S, dp, dq, bS, aL, dr, e, T, bT, bU, aM, U, aN int32
	var bV, ds, bW, bX, bY, bZ, d, l, V, u, aO, b0, aP, aQ, b1, dt int32
	var aR, b2, b3, b4, b5, b6, b7, g, h, b8, du, b9, dv, ca, dw, cb int32
	var dx, cc, dy, cd, dz, ce, dA, cf, dB, W, cg, dC, dD, dE, dF, ch int32
	var X, Y, ci, cj, ck, aS, cl, dG, aT, cm, dH, dI, v, cn, co, dJ int32
	var cp, cq, dK, cr, cs, dL, ct, cu, dM, cv, Z, cw, cx, cy, cz, cA int32
	var cB, aU, cC, dN, cD, aV, cE, cF, cG, cH, G, aW, cI, H, I, aX int32
	var cJ, cK, cL, w, cM, cN, cO, aY, cP, aZ, a0, dO, cQ, cR, cS, cT int32
	var cU, cV, aa, n, o, cW, dP, cX, dQ, cY, dR, cZ, dS, c0, dT, c1 int32
	var dU, c2, dV, ab, dW, c3, c4, dX, a1, dY, c5, a2, dZ, ac, c6, c7 int32
	var c8, d0, c9, d1, d2, a3, da, a4, a5, db, a6, d3, a7, dc, dd, d4 int32
	var d5, d6, d7, d8, d9, ea, x, ad, eb, a8, ec int32
	j = 0
	q = m.G0
	i = q + -64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((ae-48)&255) < 10 {
		ag = 1
		ah = l1
		y = j
		ai = j
		aj = l1
		goto g
	}
	af = 0
	switch ae - 43 {
	case 0:
		goto v
	default:
		p = l1
		bg = ae
		ap = af
		K = j
		L = j
	case 2:
		goto w
	case 3:
		goto x
	}
y:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bh
	if base.B2i32(bg == 0)|L != 0 {
		ad = bh
		goto c
	}
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	B = bi
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p+B))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[136]))))
	if aq == de {
		goto l
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[137]))))
	if aq == df {
		goto l
	}
	C = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+C))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[138]))))
	if ar != dg {
		goto B
	}
C:
	if ar == 0 {
		goto m
	}
	C = C + 1
	goto A
d:
	m.G0 = i - -64
	m.StepsLeft = b
	return
h:
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ec | a8
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	eb = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(eb)
	a8 = ad
	goto h
a:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x == 0 {
		goto d
	}
	if x&221 == 0 {
		a8 = x
		goto h
	}
	if x&1073741824 == 0 {
		ad = x
		goto c
	}
	a8 = x & -1073741825
	goto h
n:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(dn != 48)|base.B2i32(uint32(k) <= uint32(F)) != 0 {
		c = aJ
		S = F
		goto o
	}
	Q = aJ
	R = F
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch do - 46 {
	case 0:
		aK = Q
		goto p
	default:
		c = Q
		S = R
	case 2:
		goto E
	}
o:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= dp {
		goto F
	}
	if c <= 49 {
		goto G
	}
	bS = c
H:
	m.StepsLeft = b - 1
	aL = Fn17078(m, bS)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto i
	}
	if aL != 0 {
		e = aL
		T = aL
		goto j
	}
	ad = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	bP = aD
	k = aE
	aJ = aF
	F = aG
	bQ = aH
	P = aI
	goto n
I:
	if A == 0 {
		goto J
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bw
	if A|32 != 101 {
		ad = bw
		goto c
	}
	bx = 1
	by = f + bx
	av = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = base.B2i32(av == 45) | base.B2i32(av == 43)
	if bz != 0 {
		goto K
	}
	bA = bx
L:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+bA))))
	if bB == 0 {
		goto a
	}
	if bz != 0 {
		goto M
	}
	bC = by
N:
	aw = bB
	E = bC + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&255 != 48 {
		goto P
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bD != 0 {
		aw = bD
		E = E + 1
		goto O
	}
P:
	bE = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if uint32((ax-58)&255) < 246 {
		goto Q
	}
	ay = bE
	bF = 0
	bG = ax
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 255
	bI = bF*10 + bG&bH - 48
	bJ = ay + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+E))))
	if 245 < uint32((az-58)&bH) {
		ay = bJ
		bF = bI
		bG = az
		goto R
	}
	aA = bJ
	aB = bI
	bK = az
S:
	if bK&255 != 0 {
		goto a
	}
	bL = 1999999998
	if aA != 10 {
		goto T
	}
	bM = aB
U:
	if 49 < base.I32_extend8_s(aw) {
		goto V
	}
	bN = bM
W:
	if uint32(aA) < 10 {
		goto X
	}
	aC = bN
Y:
	if av == 45 {
		goto Z
	}
	bO = aC
aa:
	aD = bO
	aE = J
	aF = z
	aG = r
	aH = y
	aI = s
	goto k
g:
	ak = l1
	J = aj
	z = ag
	bb = ah
	bc = ai
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = ak
	am = ak + 1
	an = bb
	ao = bc
	bd = al
	f = am
	r = an
	s = ao
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((A-48)&255) <= 9 {
		goto ad
	}
	if base.B2i32(A != 46)|s == 0 {
		goto ae
	}
	if J != 0 {
		goto I
	}
	p = f
	bg = A
	ap = z
	K = y
	L = s
	goto y
q:
	ag = af
	ah = ba
	y = j
	ai = a9
	aj = 0
	goto g
x:
	a9 = l1
	ba = l1 + 1
	goto q
w:
	ag = af
	ah = l1 + 1
	y = 128
	ai = j
	aj = 0
	goto g
v:
	a9 = j
	ba = l1 + 1
	goto q
ad:
	ak = f
	J = f
	z = z + 1
	bb = r
	bc = s
	goto ab
ae:
	be = 1
	bf = bd + be
	al = bf
	am = f + be
	an = r + base.B2i32(f == r)
	ao = bf
	bd = al
	f = am
	r = an
	s = ao
	goto ac
af:
	bj = 32
	bk = K | bj
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bl|bj != 115 {
		goto ag
	}
	bm = K | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bm)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bn = dj
	as = bm
	N = p + 1
ah:
	if (bn|32)&255 != 110 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if dk|32 != 97 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if dl|32 != 110 {
		goto a
	}
	t = N + 3
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 48 {
		goto aj
	}
	t = t + 1
	goto ai
ak:
	di = K | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(di)
	goto d
m:
	goto ak
l:
	if aq == 0 {
		goto m
	}
	B = B + 1
	goto z
B:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[139]))))
	if ar != dh {
		goto af
	}
	goto C
ag:
	bn = bl
	as = bk
	N = p
	goto ah
aj:
	if O == 0 {
		goto d
	}
	if 246 <= uint32((O-58)&255) {
		goto al
	}
	bt = O
	au = 0
	D = ap
am:
	if bt&255 != 0 {
		goto a
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < bv {
		aD = bu
		aE = au
		aF = D
		aG = t
		aH = as
		aI = L
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if dm != 0 {
		goto a
	}
	if D <= bv {
		aD = bu
		aE = au
		aF = D
		aG = t
		aH = as
		aI = L
		goto k
	}
	goto a
al:
	at = t - 1
	bo = ap
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	bq = at + bp
	br = bo + bp
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	if 245 < uint32((bs-58)&255) {
		at = bq
		bo = br
		goto an
	}
	bt = bs
	au = bq
	D = br
	goto am
J:
	bP = 0
	k = J
	aJ = z
	F = r
	bQ = y
	P = s
	goto n
K:
	bA = 2
	goto L
M:
	bC = f + 2
	goto N
Q:
	aA = bE
	aB = 0
	bK = ax
	goto S
T:
	bM = bL
	goto U
V:
	bN = bL
	goto W
X:
	aC = aB
	goto Y
Z:
	bO = 0 - aC
	goto aa
ao:
	c = aK
	S = k
	goto o
p:
	bR = R + 1
	if bR != k {
		Q = aK
		R = bR
		goto D
	}
	goto ao
E:
	aK = Q - 1
	goto p
j:
	if uint32(P) < uint32(k) {
		goto ap
	}
	bT = 0
aq:
	if P != 0 {
		goto ar
	}
	bU = 0
as:
	aM = bU + bP
	if uint32(S) <= uint32(k) {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bY < c {
		goto av
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d7-c < aM {
		goto aw
	}
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
ax:
	m.StepsLeft = b - 1
	Fn18466(m, l0, l2, q+-52, q+-56)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto i
	}
ay:
	if T == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17080(m, T)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto i
	}
	goto a
F:
	e = l0 + 9
	T = 0
	goto j
G:
	if c < 46 {
		e = q + -48
		T = 0
		goto j
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))))
	bS = dq
	goto H
i:
	m.StepsLeft = b
	return
ap:
	bT = P - k
	goto aq
ar:
	bU = bT
	goto as
at:
	U = e
	aN = k
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bV != 46 {
		goto aA
	}
	bW = U
aB:
	bX = aN - 1
	if uint32(S) <= uint32(bX) {
		U = bW
		aN = bX
		goto az
	}
	goto au
aA:
	ds = bV - 48
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ds)
	bW = U + 1
	goto aB
av:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bZ
	d = q + -52
	l = q + -56
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = c - V
	if u <= bZ {
		goto aC
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dE + u
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dF | 2048
	ch = 1
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= ch {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	if V < 0 {
		goto e
	}
	Y = ch
aE:
	if u == 1 {
		G = e
		aW = Y
		cI = 0
		goto aF
	}
	ci = c + (V ^ -1)
	cj = 3
	ck = ci & cj
	if uint32(cj) <= uint32(u-2) {
		goto aG
	}
	cz = e
	cA = Y
aH:
	cB = ck
	aU = cz
	cC = cA
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dN != 0 {
		goto aJ
	}
	aV = cC
aK:
	cE = 1
	cF = cB - cE
	if cF != 0 {
		cB = cF
		aU = aU + cE
		cC = aV
		goto aI
	}
	cG = aV
aL:
	cH = u - 1
	G = e + cH
	aW = cG
	cI = cH
aF:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = u - cI
	aX = I - 1
	if aX == 0 {
		goto aM
	}
	c4 = aX << 2
	dX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[141])))
	a1 = int32(uint32(dX*int32(uint32(H)>>(uint(aX)%32))) >> 17)
	dY = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[142])))
	if H != a1*dY {
		goto aN
	}
	c5 = aW
aO:
	a2 = int32(uint32(a1*6554) >> 16)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2*-10)+uint32(_consts[143]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = c5 + dZ
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	c6 = 1 - I
	if ac-c6 <= 0 {
		goto b
	}
	c7 = 1
	c8 = 2
	d0 = *(*int32)(unsafe.Add(a, uint32(c6<<(uint(c8)%32))+uint32(_consts[142])))
	c9 = I << (uint(c8) % 32)
	d1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[142])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[141])))
	a3 = G + c7
	da = a2
	a4 = l0 + 9
	a5 = ac - c7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a6 = int32(uint32(int32(uint32(db)>>(uint(I)%32))*d2) >> 17)
	d3 = da + (db-a6*d1)*d0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(d3)
	if a5 <= 0 {
		goto b
	}
	a7 = 1
	dc = a4 + a7
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(a6)
	dd = a5 - a7
	if 0 < I+dd {
		a3 = a3 + a7
		da = a6
		a4 = dc
		a5 = dd
		goto aP
	}
b:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 == 0 {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d6 | 32
f:
	goto ax
aC:
	aO = l0 + 9
	if e != aO {
		goto aQ
	}
aR:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if dC == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dD | 2080
	goto f
aQ:
	if c <= 0 {
		goto t
	}
	b0 = c & 7
	if b0 == 0 {
		goto aS
	}
	aP = e
	aQ = aO
	b1 = b0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dt)
	aR = 1
	b2 = aP + aR
	b3 = aQ + aR
	b4 = b1 - aR
	if b4 != 0 {
		aP = b2
		aQ = b3
		b1 = b4
		goto aT
	}
	b5 = b2
	b6 = b3
	b7 = c & -8
aU:
	if uint32(c) < 8 {
		goto t
	}
	g = b5
	h = b6
	b8 = b7 + 8
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(du)
	b9 = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g+b9))))
	*(*uint8)(unsafe.Add(a, uint32(h+b9))) = uint8(dv)
	ca = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g+ca))))
	*(*uint8)(unsafe.Add(a, uint32(h+ca))) = uint8(dw)
	cb = 3
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g+cb))))
	*(*uint8)(unsafe.Add(a, uint32(h+cb))) = uint8(dx)
	cc = 4
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g+cc))))
	*(*uint8)(unsafe.Add(a, uint32(h+cc))) = uint8(dy)
	cd = 5
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(g+cd))))
	*(*uint8)(unsafe.Add(a, uint32(h+cd))) = uint8(dz)
	ce = 6
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g+ce))))
	*(*uint8)(unsafe.Add(a, uint32(h+ce))) = uint8(dA)
	cf = 7
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g+cf))))
	*(*uint8)(unsafe.Add(a, uint32(h+cf))) = uint8(dB)
	W = 8
	cg = b8 - W
	if W < cg {
		g = g + W
		h = h + W
		b8 = cg
		goto aV
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto aR
aS:
	b5 = e
	b6 = aO
	b7 = c
	goto aU
aG:
	v = e
	cn = Y
	co = ci & -4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dJ != 0 {
		goto aX
	}
	cq = cn
aY:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if dK != 0 {
		goto aZ
	}
	cs = cq
a0:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if dL != 0 {
		goto a1
	}
	cu = cs
a2:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if dM != 0 {
		goto a3
	}
	Z = cu
a4:
	cw = 4
	cx = v + cw
	cy = co - cw
	if cy != 0 {
		v = cx
		cn = Z
		co = cy
		goto aW
	}
	if ck == 0 {
		cG = Z
		goto aL
	}
	cz = cx
	cA = Z
	goto aH
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dI)
	goto f
e:
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dH | 32
	goto u
a5:
	if X == 1 {
		goto e
	}
	if 0 < c {
		goto a6
	}
a7:
	if X == 0 {
		goto u
	}
	goto e
aD:
	if V < 0 {
		goto a5
	}
	Y = X
	goto aE
a6:
	aS = e
	cl = c + 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dG != 0 {
		goto a9
	}
	aT = 1
	cm = cl - aT
	if aT < cm {
		aS = aS + aT
		cl = cm
		goto a8
	}
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
aX:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	cq = cp
	goto aY
aZ:
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = cr
	goto a0
a1:
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	cu = ct
	goto a2
a3:
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	Z = cv
	goto a4
aJ:
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	aV = cD
	goto aK
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(d4)
	goto b
aM:
	if 5 <= uint32(H) {
		goto ba
	}
	if H == 0 {
		goto bb
	}
	cL = 3
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
bb:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	cM = l0 + 9
	cN = w & 7
	if cN == 0 {
		goto bd
	}
	cO = G
	aY = cM
	cP = cN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	a0 = cO + aZ
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(dO)
	cQ = aY + aZ
	cR = cP - aZ
	if cR != 0 {
		cO = a0
		aY = cQ
		cP = cR
		goto be
	}
	cS = a0
	cT = cQ
	cU = w & -8
bf:
	if uint32(w) < 8 {
		goto b
	}
	cV = cU + 8
	aa = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = cT + aa
	o = cS + aa
	cW = 1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(o+cW))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dP)
	cX = 2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+cX))))
	*(*uint8)(unsafe.Add(a, uint32(n+cW))) = uint8(dQ)
	cY = 3
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o+cY))))
	*(*uint8)(unsafe.Add(a, uint32(n+cX))) = uint8(dR)
	cZ = 4
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(n+cY))) = uint8(dS)
	c0 = 5
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o+c0))))
	*(*uint8)(unsafe.Add(a, uint32(n+cZ))) = uint8(dT)
	c1 = 6
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(o+c1))))
	*(*uint8)(unsafe.Add(a, uint32(n+c0))) = uint8(dU)
	c2 = 7
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(o+c2))))
	*(*uint8)(unsafe.Add(a, uint32(n+c1))) = uint8(dV)
	ab = 8
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o+ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+c2))) = uint8(dW)
	c3 = cV - ab
	if ab < c3 {
		cV = c3
		aa = aa + ab
		goto bg
	}
	goto b
ba:
	cJ = 5
	if H != cJ {
		goto bh
	}
	cK = aW + cJ
bi:
	cL = cK
	goto bc
bh:
	cK = 7
	goto bi
bd:
	cS = G
	cT = cM
	cU = w
	goto bf
aN:
	c5 = 1
	goto aO
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aM-1 <= d8-bY {
		goto ay
	}
	goto r
	goto r
}
func Fn19115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, c, a3, j, a4, q, an, a5, a6, ao, a7, y, a8, I, r int32
	var a9, ba, ap, aq, bb, ar, as, u, bc, v, i, J, K, at, au, L int32
	var n, s, z, k, N, av, bd, e, O, aw, be, P, ax, Q, ay, d int32
	var az, aA, aB, w, R, S, T, aC, aD, U, V, W, X, bf, A, Y int32
	var aE, aF, bg, bh, B, aG, Z, aH, o, aI, bi, bj, bk, C, aJ, aK int32
	var D, bl, p, t, l, aa, ab, aL, ac, ad, bm, aM, aN, aO, bn, bo int32
	var aP, bp, ae, x, E, aQ, af, F, aR, aS, ag, aT, aU, aV, aW, ah int32
	var aX, bq, aY, aZ, a0, ai, a1, aj, G, H, a2, f, g, h, ak int32
	_ = bf
	al = 0
	am = -9
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+254)))
	if al < a3 {
		ak = am
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+201)))
	if a4&2 != 0 {
		ak = am
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if a5 == 1 {
		goto o
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ba&16 != 0 {
		goto p
	}
	ap = 36
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aq == 0 {
		goto r
	}
	ar = aq
s:
	as = j + 28
	u = *(*int32)(unsafe.Add(a, uint32(j+ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(j)+44))
	i = an
	J = ar
	K = -1
	at = bc
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(i) {
		p = J
		t = K
		l = al
		goto b
	}
	au = q - i
	L = J
	n = K
	s = 0
	z = at
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = i + s
	N = k + 1
	av = L & 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = *(*int32)(unsafe.Add(a, uint32(u+av<<10+bd<<2)))
	if 0 <= e {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	ay = int32(uint32(e) >> 24)
	d = ay & 127
	az = int32(uint32(e)>>20) & 15
	switch az {
	case 0:
		goto w
	default:
	case 4:
		goto x
	case 5:
		goto y
	}
	if e&13631488 == 1048576 {
		goto z
	}
	switch az - 2 {
	case 0:
		goto A
	default:
		i = N
		J = d
		K = n
		at = 0
		goto t
	case 4:
		D = n
		goto d
	case 5:
		goto B
	case 6:
		goto C
	}
e:
	m.StepsLeft = b
	return ak
o:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a6&16 != 0 {
		goto D
	}
	ao = 36
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+ao)))
	y = an
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(y) {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	I = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	r = *(*int32)(unsafe.Add(a, uint32(a7+a8<<2)))
	if r <= -2146435073 {
		goto G
	}
	if r&13631488 == 1048576 {
		goto H
	}
	switch int32(uint32(r)>>20)&15 - 2 {
	case 0:
		goto I
	default:
		y = I
		goto F
	case 4:
		goto J
	case 5:
		goto f
	}
D:
	ao = 40
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	m.StepsLeft = b
	return 65535
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a9 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I - 1
	m.StepsLeft = b
	return -9
I:
	m.StepsLeft = b
	return r & 65535
G:
	m.StepsLeft = b
	return r & 65535
H:
	m.StepsLeft = b
	return r&1048575 + 65536
p:
	ap = 40
	goto q
r:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+29)))
	ar = bb
	goto s
a:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h & 255
	ak = f
	goto e
b:
	aa = i + l
	if 0 <= t {
		goto K
	}
	ab = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(l == ab)|(base.B2i32(aa != q)|base.B2i32(ab < aL)) == ab {
		goto L
	}
	aO = 1
	if 0 < aL {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
i:
	a2 = 65535
N:
	f = a2
	g = aa
	h = p
	goto a
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bl {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay & 127
	m.StepsLeft = b
	return -9
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	p = aK
	t = n
	l = s + 1
	goto b
B:
	aK = d
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	f = 65535
	g = k + 1
	h = d
	goto a
P:
	if o != 65535 {
		D = o
		goto d
	}
	goto k
Q:
	p = O
	t = C
	l = au
	goto b
g:
	aJ = s + 1
	if au != aJ {
		L = O
		n = C
		s = aJ
		z = aw
		goto u
	}
	goto Q
v:
	O = int32(uint32(e) >> 24)
	aw = e&16777215 + z
	if uint32(q) <= uint32(N) {
		C = n
		goto g
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = *(*int32)(unsafe.Add(a, uint32(u+O<<10+be<<2)))
	if P&-2131755008 != -2143289344 {
		C = n
		goto g
	}
	ax = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v+aw<<(uint(ax)%32)+P&65535<<(uint(ax)%32)))))
	if 65533 < uint32(Q) {
		C = Q
		goto g
	}
	f = Q
	g = k + 2
	h = int32(uint32(P)>>24) & 127
	goto a
y:
	aG = 1
	Z = k + aG
	aH = e&65535 + z
	o = int32(*(*uint16)(unsafe.Add(a, uint32(v+aH<<(uint(aG)%32)))))
	if uint32(o) < 55296 {
		goto R
	}
	aI = aH + 1
	if uint32(o) <= 57343 {
		goto S
	}
	if o&65534 != 57344 {
		goto P
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(v+aI<<1))))
	f = bj
	g = Z
	h = d
	goto a
x:
	aA = 1
	aB = s + aA
	w = e&65535 + z
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v+w<<(uint(aA)%32)))))
	if uint32(R) < 65534 {
		goto T
	}
	if R != 65534 {
		goto k
	}
	S = 65534
	T = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if T == 0 {
		B = S
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+20))
	aD = 0
	if T != 1 {
		goto U
	}
	aE = aD
V:
	aF = aC + aE<<3
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if w != bg {
		B = S
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	B = bh
l:
	if B == 65534 {
		D = S
		goto d
	}
	p = d
	t = B
	l = aB
	goto b
w:
	f = e & 65535
	g = k + 1
	h = d
	goto a
T:
	f = R
	g = i + aB
	h = d
	goto a
U:
	U = aD
	V = T
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(uint32(U+V) >> 1)
	X = *(*int32)(unsafe.Add(a, uint32(aC+W<<3)))
	bf = base.B2i32(uint32(w) < uint32(X))
	if uint32(w) < uint32(X) {
		goto X
	}
	A = W
Y:
	if uint32(w) < uint32(X) {
		goto Z
	}
	Y = V
aa:
	if uint32(A) < uint32(Y-1) {
		U = A
		V = Y
		goto W
	}
	aE = A
	goto V
X:
	A = U
	goto Y
Z:
	Y = W
	goto aa
R:
	f = o
	g = Z
	h = d
	goto a
S:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(v+aI<<1))))
	f = bi + o<<10&1047552 + 9216
	g = Z
	h = d
	goto a
z:
	f = e&1048575 + 65536
	g = k + 1
	h = d
	goto a
A:
	f = e & 65535
	g = k + 1
	h = d
	goto a
C:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+29)))
	if bk != 0 {
		aK = L
		goto j
	}
	D = n
	goto d
O:
	p = d
	t = D
	l = s + 1
	goto b
K:
	a2 = t
	goto N
L:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(l)
	ac = c + 37
	ad = i
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bm)
	aM = 1
	aN = ad + aM
	if uint32(aN) < uint32(q) {
		ac = ac + aM
		ad = aN
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto i
M:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+29)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(bo)
	aP = i + 1
	switch l {
	case 0:
		G = aP
		H = aO
		goto h
	case 1:
		goto ac
	default:
	}
	ae = c + 38
	x = aP
	E = aO
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	af = *(*int32)(unsafe.Add(a, uint32(u+p&255<<10+aQ<<2)))
	if 0 <= af {
		goto ae
	}
	a0 = int32(uint32(af)>>20) & 15
	if a0 == 7 {
		goto m
	}
	if base.B2i32(bn != 0)&base.B2i32(a0 == 8) == 0 {
		G = x
		H = E
		goto h
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aQ)
	ai = 1
	a1 = E + ai
	aj = x + ai
	if uint32(aj) < uint32(aa) {
		ae = ae + ai
		x = aj
		E = a1
		goto ad
	}
	G = aj
	H = a1
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(H)
	f = 65535
	g = G
	h = p
	goto a
ac:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bp)
	goto i
ae:
	F = u + int32(uint32(af)>>24)<<10
	aR = *(*int32)(unsafe.Add(a, uint32(F)+644))
	if base.B2i32(aR < 0)&base.B2i32(aR&15728640 != 7340032) != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)+260))
	if base.B2i32(aS < 0)&base.B2i32(aS&15728640 != 7340032) != 0 {
		goto c
	}
	ag = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = ag + F
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(aU < 0)&base.B2i32(aU&15728640 != 7340032) != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if base.B2i32(aV < 0)&base.B2i32(aV&15728640 != 7340032) != 0 {
		goto c
	}
	aW = ag + 8
	if aW != 1024 {
		ag = aW
		goto af
	}
	ah = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah+F)))
	if 0 <= aX {
		goto ah
	}
n:
	aY = ah + 4
	if aY != 1024 {
		ah = aY
		goto ag
	}
	aZ = 0
ai:
	if aZ == 0 {
		goto m
	}
	G = x
	H = E
	goto h
c:
	aZ = 1
	goto ai
ah:
	m.StepsLeft = b - 1
	bq = Fn19104(m, u, int32(uint32(aX)>>24))
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto c
	}
	goto n
	goto n
}
func Fn19737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, p, A, u, q, bp, e, bq, br, bs, j, aj, ak, bt, bu, bv int32
	var bw, B, al, bx, am, an, K, ao, ap, by, L, aq, ar, bz, as, bA int32
	var at, bB, r, N, bC, bD, bE, bF, au, O, bG, bH, bI, bJ, P, v int32
	var C, av, bK, bL, bM, bN, aw, ax, bO, bP, f, bQ, bR, bS, k, ay int32
	var az, bT, bU, bV, bW, D, aA, bX, aB, aC, Q, aD, aE, bY, R, aF int32
	var aG, bZ, aH, b0, aI, b1, s, S, b2, b3, b4, b5, aJ, T, c, b6 int32
	var U, aK, aL, aM, b7, d, aN, aO, b8, w, b9, ca, cb, cc, cd, aP int32
	var ce, V, aQ, E, W, cf, cg, ch, x, ci, cj, ck, cl, aR, h, cm int32
	var cn, co, aS, cp, cq, cr, aT, cs, aU, aV, ct, cu, cv, cw, l, cx int32
	var cy, aW, cz, X, cA, cB, cC, cD, cE, cF, cG, aX, cH, cI, cJ, Y int32
	var aY, F, Z, cK, cL, cM, G, cN, cO, y, cP, aa, cQ, cR, cS, aZ int32
	var z, cT, ab, cU, cV, cW, H, cX, cY, cZ, c0, a0, ac, c1, c2, c3 int32
	var c4, i, c5, c6, c7, c8, c9, da, ad, g, db, dc, dd, n, a1, a2 int32
	var de, df, dg, dh, I, a3, di, a4, a5, ae, a6, a7, dj, af, a8, a9 int32
	var dk, ba, dl, bb, dm, t, ag, dn, do, dp, dq, bc, ah, dr, bd, be int32
	var ds, dt, bf, du, dv, o, dw, dx, bg, dy, dz, dA, bh, bi, dB, dC int32
	var bj, J, ai, bk, dD, dE, bl int32
	var bm, dF, dG, bn int64
	_, _ = bO, co
	bo = m.G0
	p = bo - 16
	m.G0 = p
	if l2-l1 < 2 {
		goto h
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bm
	A = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = u + 480
	m.StepsLeft = b - 1
	Fn19698(m, q, base.I64_extend_i32_s(l1))
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn19700(m, q)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+592))
	j = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	if uint32(e) < 128 {
		r = e
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if aj != 0 {
		goto u
	}
	ak = 65535
v:
	if uint32(e) <= uint32(ak) {
		goto w
	}
	if uint32(e) <= 1114111 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = bB - 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+23)))
	switch bC {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		au = -1
	}
B:
	O = au
i:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+592))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	P = O
	v = e
	C = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+520))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+508))
	if av <= bK {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)+532))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+40))
	m.StepsLeft = b - 1
	dG = m.T0[bM].(func(*base.Module, int32) int64)(m, q)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bn = dG
D:
	aw = base.I32_wrap_i64(bn)
	ax = base.B2i32(l2 <= aw)
	if ax|base.B2i32(uint32(bJ) <= uint32(P&65535)) == 0 {
		goto E
	}
	if ax == 0 {
		goto F
	}
	bd = C
G:
	if bd <= 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be <= 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bf = dt
I:
	if l1 < bf {
		goto J
	}
	o = be
K:
	if o <= 0 {
		goto L
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+o<<2-4)))
	bg = dx
M:
	if l2 <= bg {
		J = o
		goto k
	}
	if -1 <= o {
		goto N
	}
O:
	m.StepsLeft = b - 1
	dz = Fn17602(m, A, o+1, p+12)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dz == 0 {
		J = bh
		goto k
	}
	bi = bh
P:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(dB+bi<<2))) = l2
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = dC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	J = bj
k:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	if J <= ai {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(bk+J<<2-4)))
	bl = dE
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bl
h:
	m.G0 = p + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	ak = 4095
	goto v
w:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt+int32(uint32(e)>>5)&134217726))))
	r = bu + e&63
	goto d
x:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bv <= e {
		goto S
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj != 0 {
		goto T
	}
	al = 2040
U:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(e)>>13)&524286+al))))
	am = int32(*(*int16)(unsafe.Add(a, uint32(B+int32(uint32(e)>>8)&62+bx<<1))))
	an = am & 65535
	K = int32(uint32(e) >> 4)
	ao = K & 31
	if 0 <= am {
		goto V
	}
	L = 1
	aq = 2
	ar = B + an&32767<<(uint(L)%32) + K&24<<(uint(L)%32) + int32(uint32(ao)>>(uint(aq)%32))&6
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	as = K & 7 << (uint(L) % 32)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(as+ar)+2)))
	at = bz<<(uint(as+aq)%32)&196608 | bA
W:
	r = at + e&15
	goto d
S:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = bw - 2
	goto d
T:
	al = 128
	goto U
V:
	ap = 1
	by = int32(*(*uint16)(unsafe.Add(a, uint32(B+ao<<(uint(ap)%32)+an<<(uint(ap)%32)))))
	at = by
	goto W
A:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(r+N))))
	au = bF
	goto B
z:
	bE = *(*int32)(unsafe.Add(a, uint32(N+r<<2)))
	O = bE
	goto i
y:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(N+r<<1))))
	O = bD
	goto i
C:
	dF = *(*int64)(unsafe.Add(a, uint32(u)+512))
	bn = dF + base.I64_extend_i32_u(av)
	goto D
E:
	m.StepsLeft = b - 1
	bO = Fn19694(m, q)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn19700(m, q)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+592))
	k = *(*int32)(unsafe.Add(a, uint32(bS)+24))
	if uint32(f) < 128 {
		s = f
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if ay != 0 {
		goto X
	}
	az = 65535
Y:
	if uint32(f) <= uint32(az) {
		goto Z
	}
	if uint32(f) <= 1114111 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = b1 - 1
e:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+23)))
	switch b2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		aJ = -1
	}
ae:
	T = aJ
l:
	P = T
	v = f
	goto j
X:
	az = 4095
	goto Y
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT+int32(uint32(f)>>5)&134217726))))
	s = bU + f&63
	goto e
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bV <= f {
		goto af
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay != 0 {
		goto ag
	}
	aA = 2040
ah:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(D+int32(uint32(f)>>13)&524286+aA))))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(D+int32(uint32(f)>>8)&62+bX<<1))))
	aC = aB & 65535
	Q = int32(uint32(f) >> 4)
	aD = Q & 31
	if 0 <= aB {
		goto ai
	}
	R = 1
	aF = 2
	aG = D + aC&32767<<(uint(R)%32) + Q&24<<(uint(R)%32) + int32(uint32(aD)>>(uint(aF)%32))&6
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	aH = Q & 7 << (uint(R) % 32)
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+aG)+2)))
	aI = bZ<<(uint(aH+aF)%32)&196608 | b0
aj:
	s = aI + f&15
	goto e
af:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = bW - 2
	goto e
ag:
	aA = 128
	goto ah
ai:
	aE = 1
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(D+aD<<(uint(aE)%32)+aC<<(uint(aE)%32)))))
	aI = bY
	goto aj
ad:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+S))))
	aJ = b5
	goto ae
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(S+s<<2)))
	T = b4
	goto l
ab:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(S+s<<1))))
	T = b3
	goto l
F:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = m.G0
	U = 16
	aK = b6 - U
	m.G0 = aK
	m.G0 = aK + U
	aL = c + 318
	aM = 0
	b7 = m.G0
	d = b7 - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if aN != 0 {
		aP = aN
		goto m
	}
	m.StepsLeft = b - 1
	aO = Fn17078(m, 24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aO != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 0
	i = aM
b:
	m.G0 = d + 16
	if i != 0 {
		goto am
	}
	ad = C
an:
	m.StepsLeft = b - 1
	g = Fn19700(m, q)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+592))
	n = *(*int32)(unsafe.Add(a, uint32(dd)+24))
	if uint32(g) < 128 {
		t = g
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if a1 != 0 {
		goto ao
	}
	a2 = 65535
ap:
	if uint32(g) <= uint32(a2) {
		goto aq
	}
	if uint32(g) <= 1114111 {
		goto ar
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = dm - 1
f:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+23)))
	switch dn {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
		bc = -1
	}
av:
	ah = bc
n:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dr <= 0 {
		P = ah
		v = g
		C = ad
		goto j
	}
	bd = ad
	goto G
m:
	ce = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	V = ce
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < V {
		goto ax
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	h = d + 12
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if aR < cm {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, _consts[144]))
	if cn == 2 {
		goto o
	}
	co = 57647916
	aS = 0
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if cp == aS {
		goto ay
	}
az:
	cr = *(*int32)(unsafe.Add(a, _consts[144]))
	if cr == 0 {
		goto aA
	}
	cs = *(*int32)(unsafe.Add(a, _consts[144]))
	if cs != 1 {
		aU = aS
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	w = Fn17328(m, aO, d+8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 55429280
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = w
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca <= 0 {
		aP = w
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto al
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+616))
	E = V - 1
	W = 0
	if E < W {
		x = W
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cf <= E {
		x = W
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+E<<2)))
	x = ch
q:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, x, v, aL)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		V = E
		goto aw
	}
	i = x
	goto b
g:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < cH {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, _consts[146]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	Y = cJ
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y <= 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, _consts[146]))
	F = Y - 1
	Z = 0
	if F < Z {
		G = Z
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cK <= F {
		G = Z
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+F<<2)))
	G = cM
s:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	m.StepsLeft = b - 1
	y = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, G, v, aL)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if y == 0 {
		Y = F
		goto aB
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+616))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cQ != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn17337(m, aa, y, d+8)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	i = y
	goto b
o:
	aX = *(*int32)(unsafe.Add(a, _consts[147]))
	if aX <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	goto g
aD:
	if aU == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aV = Fn17078(m, 24)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aV == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	cu = Fn19785(m, aV, 12282, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = cu
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < cw {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn17078(m, 8)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if l == 0 {
		goto aF
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = 55431564
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if cz <= aW {
		goto aG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[148])) = 12283
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[147])) = cG
	*(*int32)(unsafe.Add(a, _consts[144])) = 2
	goto g
ay:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	cq = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(cq)
	goto az
p:
	goto aD
aA:
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[144])) = aT
	aU = aT
	goto p
aE:
	*(*int32)(unsafe.Add(a, _consts[146])) = 0
	goto c
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < cy {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	goto c
aG:
	*(*int32)(unsafe.Add(a, _consts[149])) = l
	X = *(*int32)(unsafe.Add(a, _consts[146]))
	cA = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if cA != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn17337(m, X, l, h)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
aH:
	m.StepsLeft = b - 1
	Fn17338(m, X, l, h)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto c
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+620))
	if aZ != 0 {
		ac = aZ
		goto t
	}
	m.StepsLeft = b - 1
	z = Fn17078(m, 8)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if z != 0 {
		goto aI
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = ab
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cU <= ab {
		i = ab
		goto b
	}
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+616))
	m.StepsLeft = b - 1
	Fn17341(m, cV, z, 0, d+8)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+620))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cX <= 0 {
		ac = H
		goto t
	}
	if H != 0 {
		goto aK
	}
aL:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = a0
	i = a0
	goto b
aC:
	m.StepsLeft = b - 1
	Fn17338(m, aa, y, d+8)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	i = y
	goto b
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32, int32))(m, ac, v)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+620))
	i = c4
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = 55431532
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = z
	goto aJ
aK:
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aL
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(c5)+664)))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, i, q, aw, l2, A, c6, p+12)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ad = c9 + C
	goto an
ao:
	a2 = 4095
	goto ap
aq:
	de = *(*int32)(unsafe.Add(a, uint32(n)))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de+int32(uint32(g)>>5)&134217726))))
	t = df + g&63
	goto f
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dg <= g {
		goto aM
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 != 0 {
		goto aN
	}
	a3 = 2040
aO:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(I+int32(uint32(g)>>13)&524286+a3))))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(g)>>8)&62+di<<1))))
	a5 = a4 & 65535
	ae = int32(uint32(g) >> 4)
	a6 = ae & 31
	if 0 <= a4 {
		goto aP
	}
	af = 1
	a8 = 2
	a9 = I + a5&32767<<(uint(af)%32) + ae&24<<(uint(af)%32) + int32(uint32(a6)>>(uint(a8)%32))&6
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = ae & 7 << (uint(af) % 32)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(ba+a9)+2)))
	bb = dk<<(uint(ba+a8)%32)&196608 | dl
aQ:
	t = bb + g&15
	goto f
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = dh - 2
	goto f
aN:
	a3 = 128
	goto aO
aP:
	a7 = 1
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(I+a6<<(uint(a7)%32)+a5<<(uint(a7)%32)))))
	bb = dj
	goto aQ
au:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(t+ag))))
	bc = dq
	goto av
at:
	dp = *(*int32)(unsafe.Add(a, uint32(ag+t<<2)))
	ah = dp
	goto n
as:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(ag+t<<1))))
	ah = do
	goto n
H:
	bf = 0
	goto I
J:
	m.StepsLeft = b - 1
	Fn17600(m, A, l1, 0, p+12)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = dv
	goto K
L:
	bg = 0
	goto M
N:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < dy {
		bi = o
		goto P
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	bl = ai
	goto R
}
func Fn20083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ak, c, al, am, O, an, w, ao, ap, P, Q, aq, x, y, R int32
	var ar, as, S, at, au, T, z, U, V, W, X, av, Y, Z, A, aw int32
	var l, n, ax, ay, az, aA, aB, aC, e, B, aD, g, aE, aa, aF, ab int32
	var C, aG, aH, aI, aJ, aK, aL, aM, o, D, ac, aN, aO, aP, aQ, aR int32
	var aS, aT, q, aU, ad, E, f, aV, ae, h, i, aW, aX, af, aY, aZ int32
	var a0, a1, a2, F, a3, d, a4, a5, a6, p, a7, a8, G, a9, ba, bb int32
	var H, bc, bd, be, I, bf, bg, bh, r, bi, bj, bk, bl, ag, bm, bn int32
	var bo, J, bp, bq, br, bs, bt, bu, K, bv, L, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, ah, bF, bG, bH, ai, bI, bJ, s, t, u, v, bK int32
	var j, bL, bM int32
	var aj, N int64
	_, _, _, _, _, _, _, _, _ = ax, aG, aR, a5, ba, bd, bg, bI, bL
	k = 0
	ak = m.G0
	c = ak - 368
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 23198628
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+304)) = uint16(al)
	m.StepsLeft = b - 1
	Fn18195(m, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O&-2 != 2 {
		goto l
	}
	w = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto m
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn708(m, w, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q != 0 {
		x = Q
		goto f
	}
	s = 9
	t = w
	u = P
	v = 4
d:
	m.StepsLeft = b - 1
	Fn691(m, s, u, 0, v, t)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	j = -1
c:
	m.StepsLeft = b - 1
	bL = Fn17192(m, c+300)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM == 0 {
		m.G0 = c + 368
		m.StepsLeft = b
		return j
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 1
	t = k
	u = k
	v = k
	goto d
f:
	y = l0 - -64
	R = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 4 {
		goto n
	}
	S = 2
	m.StepsLeft = b - 1
	at = Fn715(m, y, c+364, S)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto g
	}
	s = 9
	t = y
	u = S
	v = k
	goto d
m:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ap
	goto f
g:
	if O == 2 {
		goto o
	}
	z = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U != 6 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y != 0 {
		A = Y
		goto h
	}
	Z = 0
	l = Z
	n = Z
e:
	if 157 <= uint32(R) {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = e - 16
	m.StepsLeft = b - 1
	Fn18195(m, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = e - 8
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE != 0 {
		goto r
	}
	ab = 0
	if base.B2i32(l == ab)|base.B2i32(n == ab) != 0 {
		goto i
	}
	C = e - 12
	m.StepsLeft = b - 1
	aG = Fn18261(m, c+300, l, n, C)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[150])) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ <= 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn18203(m, B, 8940214)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = -1
	goto c
n:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = as
	goto g
o:
	T = 0
	l = T
	n = T
	goto e
h:
	aw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = A + 16
	n = aw
	goto e
p:
	V = 0
	if U == 1 {
		l = V
		n = V
		goto e
	}
	W = 3
	m.StepsLeft = b - 1
	X = Fn708(m, z, W)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if X != 0 {
		A = X
		goto h
	}
	s = 9
	t = z
	u = W
	v = 5
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	m.StepsLeft = b - 1
	ax = Fn4498(m, c+96, 0, 8484279, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn18201(m, 1, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn4984(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = -1
	goto c
r:
	aa = 0
	m.StepsLeft = b - 1
	Fn4523(m, aa, 8763949, aa)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	j = -1
	goto c
i:
	if R != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aL = Fn21857(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = aL
t:
	D = 0
	m.StepsLeft = b - 1
	ac = Fn17527(m, c+96, o, D, D, D)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn17544(m, ac)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	m.StepsLeft = b - 1
	aR = Fn17523(m, ac)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aQ == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	q = Fn21858(m, o)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q != 0 {
		goto v
	}
	ad = o
w:
	E = 0
	m.StepsLeft = b - 1
	f = Fn17527(m, c+96, ad, E, E, E)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+364))
	switch ae {
	case 0:
		goto x
	default:
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	}
	m.StepsLeft = b - 1
	bt = Fn19514(m, f, ae, e-12)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
b:
	if q != 0 {
		goto F
	}
G:
	ah = e - 12
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, _consts[150])) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 0 < bG {
		goto H
	}
	ai = 0
I:
	m.StepsLeft = b - 1
	bI = Fn17523(m, f)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = ai
	goto c
s:
	o = x + 16
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	Fn698(m, 1, 8752610, c+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = -1
	goto c
v:
	ad = q
	goto w
j:
	m.StepsLeft = b - 1
	K = Fn17078(m, 356)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if K != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if i == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	br = Fn20077(m, f, 1, e-12)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	goto b
D:
	m.StepsLeft = b - 1
	bp = Fn20077(m, f, 0, e-12)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	goto b
B:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	m.StepsLeft = b - 1
	bi = Fn17549(m, f, 8486382, r, r, c+24)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 < bi {
		goto K
	}
	m.StepsLeft = b - 1
	ag = Fn17078(m, 676)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ag == 0 {
		J = r
		goto k
	}
	m.StepsLeft = b - 1
	bn = Fn20043(m, ag, 3, f, e-12)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	J = bn
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	goto b
A:
	m.StepsLeft = b - 1
	I = Fn17078(m, 676)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if I != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto b
z:
	m.StepsLeft = b - 1
	H = Fn17078(m, 676)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if H != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto b
y:
	m.StepsLeft = b - 1
	G = Fn17078(m, 676)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if G != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto b
C:
	m.StepsLeft = b - 1
	F = Fn17078(m, 676)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if F != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	goto b
x:
	h = e - 12
	m.StepsLeft = b - 1
	i = Fn17078(m, 2848)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	af = Fn18447(m, i, f, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ <= 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
T:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aX {
		goto b
	}
	goto j
R:
	m.StepsLeft = b - 1
	d = Fn18456(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = 256
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 3
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = 6294967296
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+318)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55424576
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+352)) = aj
	*(*int32)(unsafe.Add(a, uint32(d))) = 55434536
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = aj
	m.StepsLeft = b - 1
	a5 = Fn17528(m, d+368, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+580)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+572)) = N
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+672)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+670)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(d)+668)) = uint16(p)
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+608)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(d)+604)) = 23198628
	*(*int64)(unsafe.Add(a, uint32(d)+596)) = N
	*(*uint8)(unsafe.Add(a, uint32(d)+592)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+588)) = 7
	m.StepsLeft = b - 1
	Fn20038(m, d, c+300, p, c+24, e-12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto S
P:
	m.StepsLeft = b - 1
	ba = Fn20043(m, G, 0, f, e-12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto Q
N:
	m.StepsLeft = b - 1
	bd = Fn20043(m, H, 1, f, e-12)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto O
L:
	m.StepsLeft = b - 1
	bg = Fn20043(m, I, 2, f, e-12)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto M
K:
	m.StepsLeft = b - 1
	bk = Fn19514(m, f, 1, e-12)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	J = bk
	goto k
J:
	m.StepsLeft = b - 1
	L = Fn19413(m, K, i, h)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if bx <= 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	goto b
U:
	by = *(*int32)(unsafe.Add(a, uint32(L)+352))
	m.StepsLeft = b - 1
	Fn19289(m, c+300, by+8, 1, h)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19414(m, L, h)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto V
F:
	m.StepsLeft = b - 1
	Fn4984(m, q)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn18203(m, B, 8779016)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ai = -1
	goto I
}
func Fn21270(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bh, c, P, ap, bi, aq, ar, bj, Q, t, R, as, at, au, bk int32
	var av, aw, k, ax, bl, ay, d, u, l, bm, az, v, bn, bo, bp, bq int32
	var br, g, n, S, w, x, bs, bt, bu, T, U, aA, aB, bv, V, aC int32
	var bw, bx, by, aD, aE, aF, aG, aH, bz, bA, W, X, aI, aJ, bB, Y int32
	var bC, bD, bE, bF, bG, bH, aK, Z, aL, aM, aN, y, z, A, i, B int32
	var e, o, bI, aO, aP, aa, ab, aQ, aR, bJ, bK, aS, C, aT, D, aU int32
	var p, bL, aV, bM, bN, aW, bO, bP, aX, bQ, q, bR, aY, aZ, ac, ad int32
	var a0, a1, bS, bT, a2, E, a3, F, a4, G, bU, bV, a5, H, bW, ae int32
	var bX, bY, bZ, b0, b1, a6, b2, a7, a8, b3, b4, b5, b6, I, J, K int32
	var b7, af, b8, L, b9, ag, ca, ah, cb, cc, cd, ce, cf, cg, ch, a9 int32
	var ci, ai, cj, ba, ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu int32
	var bb, cv, j, bc, cw, aj, cx, cy, cz, cA, bd, be, cB, cC, cD, N int32
	var O, r, cE, cF, cG, ak, bf, cH, cI, cJ, s, cK, cL, cM, al, am int32
	var an, ao, cN int32
	var cO, cP float64
	var bg int64
	_, _, _, _, _, _, _ = bY, b0, cc, ce, cg, cl, cB
	f = 0
	bh = m.G0
	c = bh - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-4) <= 4294967292 {
		goto q
	}
	aq = l0 + 48
	ar = 9
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bj != 8 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aq)))
	if P == 1 {
		k = f
		goto c
	}
	t = l0 - -64
	if P != 3 {
		k = t
		goto c
	}
	R = l0 + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if as != 6 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if av == 0 {
		k = t
		goto c
	}
	aw = av
t:
	d = t
	u = aw + 16
u:
	l = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch bm - 1 {
	case 0:
		y = l
		z = d
		A = l
		i = u
		B = f
		goto d
	default:
	case 3:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	}
	m.StepsLeft = b - 1
	bD = Fn4721(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto b
	}
w:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG != 0 {
		y = l
		z = d
		A = l
		i = u
		B = 1
		goto d
	}
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8390710)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 304
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m, ao, al, 0, an, am)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
q:
	ap = 1
	m.StepsLeft = b - 1
	Fn690(m, ap, 3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		al = 0
		am = f
		an = f
		ao = ap
		goto e
	}
a:
	m.StepsLeft = b
	return
r:
	al = 1
	am = aq
	an = 18
	ao = ar
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if e != o {
		goto y
	}
z:
	p = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	if p == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+244))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+48))
	m.StepsLeft = b - 1
	aW = m.T0[bN].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cO = Fn20780(m, p, c+292)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = cO
	aX = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if aX <= 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn18201(m, aX, 8557892)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	s = aW
i:
	if s == 0 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	ax = Fn21857(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if k != 0 {
		d = k
		u = ax
		goto u
	}
	ay = 2
	y = ay
	z = 0
	A = ay
	i = ax
	B = f
	goto d
s:
	if as == 1 {
		k = t
		goto c
	}
	at = 3
	m.StepsLeft = b - 1
	au = Fn708(m, R, at)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if au != 0 {
		aw = au
		goto t
	}
	al = at
	am = R
	an = 5
	ao = ar
	goto e
j:
	aM = -1
	if Z == aM {
		goto C
	}
	aN = Z & -129
D:
	y = aN
	z = d
	A = aL
	i = u
	B = f
	goto d
E:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aK
	aL = aK
	goto j
v:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bz != 4 {
		Y = 0
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	W = -40
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 4
	aI = 0
	aJ = base.B2i32(X != aI)
	if X == aI {
		Y = aJ
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	if bB != bA {
		W = X
		goto F
	}
	Y = aJ
k:
	if Y != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8752508)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	az = 2
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if bn != az {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = *(*int32)(unsafe.Add(a, uint32(v)+20))
	g = bq
	n = 0
	S = br
	w = az
	x = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		Z = w
		aL = x
		goto j
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bs != 0 {
		goto I
	}
	aF = n
	aG = w
	aH = x
J:
	g = g + (bp<<1&8 ^ 24)
	n = aF
	S = S - 1
	w = aG
	x = aH
	goto H
G:
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8473345)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bt != 4 {
		V = 0
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	T = -40
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = T + 4
	aA = 0
	aB = base.B2i32(U != aA)
	if U == aA {
		V = aB
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[152])))
	if bv != bu {
		T = U
		goto K
	}
	V = aB
l:
	if V == 0 {
		goto L
	}
	if n == 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = by
	aE = x
N:
	aF = n + 1
	aG = aD
	aH = aE
	goto J
L:
	if n != 0 {
		goto O
	}
	aC = 8753183
P:
	m.StepsLeft = b - 1
	Fn18201(m, 1, aC)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	aC = 8753253
	goto P
M:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = w
	aE = bx
	goto N
C:
	aN = aM
	goto D
m:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	m.StepsLeft = b - 1
	m.T0[cI].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	s = bf
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if r != 0 {
		goto Q
	}
n:
	if N == 0 {
		s = O
		goto i
	}
	ak = N
	bf = O
	goto m
R:
	m.StepsLeft = b - 1
	Fn18201(m, 0, 8740556)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	if B != 0 {
		goto S
	}
	ai = c + 88
	m.StepsLeft = b - 1
	Fn17542(m, ai, i)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn21027(m, A, y, ai)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cl = Fn17523(m, ai)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if ba != 0 {
		h = ba
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+292))
	m.StepsLeft = b - 1
	Fn18201(m, cn, 8466026)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	N = 0
	O = I
	r = J
	goto f
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	I = aW
	J = b5
	goto o
T:
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	if q != e {
		goto U
	}
V:
	G = 0
	m.StepsLeft = b - 1
	bU = Fn21224(m, Q, c+296, c+16, G)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != -1 {
		goto W
	}
	a7 = G
	a8 = G
X:
	N = G
	O = a7
	r = a8
	goto f
y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bI&1 != 0 {
		goto Y
	}
	aS = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = base.B2i32(C == o)
	if C == o {
		D = aT
		goto g
	}
	if C != 0 {
		aS = C
		goto Z
	}
	D = aT
g:
	aU = D
aa:
	if aU == 0 {
		goto T
	}
	goto z
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if aO == 0 {
		goto ab
	}
	aP = aO + 1
	aa = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aP - 1
	aQ = 0
	aR = base.B2i32(ab != aQ)
	if ab == aQ {
		D = aR
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+288))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+aa)))
	if bK != o {
		aP = ab
		aa = aa + 4
		goto ac
	}
	D = aR
	goto g
ab:
	aU = 0
	goto aa
A:
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8399034)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
U:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if bR&1 != 0 {
		goto ad
	}
	a2 = e
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = base.B2i32(E == q)
	if E == q {
		F = a3
		goto h
	}
	if E != 0 {
		a2 = E
		goto ae
	}
	F = a3
h:
	a4 = F
af:
	if a4 == 0 {
		goto R
	}
	goto V
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if aY == 0 {
		goto ag
	}
	aZ = aY + 1
	ac = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = aZ - 1
	a0 = 0
	a1 = base.B2i32(ad != a0)
	if ad == a0 {
		F = a1
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+288))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+ac)))
	if bT != q {
		aZ = ad
		ac = ac + 4
		goto ah
	}
	F = a1
	goto h
ag:
	a4 = 0
	goto af
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	H = Fn17078(m, 648)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if H != 0 {
		goto ai
	}
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if a6 <= 0 {
		I = a5
		J = H
		goto o
	}
	m.StepsLeft = b - 1
	Fn18201(m, a6, 8557857)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a7 = a5
	a8 = H
	goto X
ai:
	ae = c + 88
	m.StepsLeft = b - 1
	Fn17542(m, ae, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bY = Fn20842(m, H, ae, c+292)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn17523(m, ae)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto aj
p:
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+68))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32, int32))(m, h, J)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32, int32))(m, h, I)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 23198628
	cP = *(*float64)(unsafe.Add(a, uint32(c)+296))
	cv = m.G0
	j = cv - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j))) = 55388512
	bc = c + 88
	m.StepsLeft = b - 1
	Fn21021(m, h, cP, bc, j)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.G0 = j + 16
	m.StepsLeft = b - 1
	aj = Fn18262(m, bc, c+292)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aj == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if cA&64 != 0 {
		goto al
	}
	bd = 262
am:
	be = bd
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	m.StepsLeft = b - 1
	cB = Fn17192(m, c+88)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ak = h
	bf = 0
	goto m
S:
	K = c + 80
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	af = b7 + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	if af == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	b8 = Fn24553(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b8
ap:
	m.StepsLeft = b - 1
	L = Fn17078(m, 776)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if L != 0 {
		goto aq
	}
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if a9 <= 0 {
		h = L
		goto p
	}
	m.StepsLeft = b - 1
	Fn18201(m, a9, 8465992)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	N = L
	O = I
	r = J
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	goto ap
aq:
	bg = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(c))) = bg
	ag = c + 16
	m.StepsLeft = b - 1
	Fn17194(m, ag, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ah = c + 88
	m.StepsLeft = b - 1
	Fn17542(m, ah, i)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn20957(m, L, ag, ah, c+292)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn17523(m, ah)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cg = Fn17192(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ar
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+292))
	m.StepsLeft = b - 1
	Fn18201(m, cy, 8932025)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	be = bb
	goto an
al:
	bd = 6
	goto am
Q:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn22008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, d, ag, ah, ai, aj, j, g, q, F, b, G, ak, al, am, an int32
	var ao, ap, aq, ar, H, as, k, r, s, t, u, I, at, au, f, J int32
	var v, K, l, L, w, N, x, av, aw, ax, O, P, Q, R, S, T int32
	var U, V, e, y, W, n, z, X, A, ay, az, B, aA, o, aB, C int32
	var Y, aC, aD, aE, h, aF, D, Z, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aa, i, aQ, aR, ab, ac, aS, E, aT, aU, ad, ae, p int32
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	m.StepsLeft = c - 1
	ai = Fn21896(m, l2, d+12, d+8, l1)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai != 0 {
		goto d
	}
	j = l0
	g = l1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ax
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	j = F
	g = q
	goto g
a:
	if base.B2i32(65407 < uint32(b-128))|e == 0 {
		goto o
	}
	h = b - 65536
	if uint32(h) <= 1048575 {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	m.StepsLeft = c - 1
	Fn22143(m, b, 14051, l2)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	m.StepsLeft = c - 1
	aO = Fn21896(m, l2, d+12, d+8, q)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO == 0 {
		j = F
		g = q
		goto g
	}
	goto d
f:
	e = 0
	goto a
s:
	if uint32(b) <= 58565 {
		goto t
	}
	Q = b + 6970
	R = 65535
	S = 96
	T = base.I32_div_u_s(Q&R, S)
	U = (Q - T*S) & R
	if 62 < uint32(U) {
		goto u
	}
	V = 64
v:
	e = T<<8 + (V + U) + 41216
	goto a
n:
	q = g - 1
	F = j + 4
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		goto w
	}
	if uint32(b) <= 1105 {
		goto x
	}
	if uint32(b+-8192) <= 1602 {
		goto y
	}
	if uint32(b-12288) <= 981 {
		goto z
	}
	if uint32(b-19968) <= 20991 {
		goto A
	}
	if uint32(b-63744) <= 302 {
		goto B
	}
	if uint32(b-65072) <= 31 {
		goto C
	}
	if uint32(b-65104) <= 31 {
		goto D
	}
	if uint32(b-65280) <= 254 {
		goto E
	}
	k = b - 57344
	if 2148 < uint32(k) {
		goto h
	}
	if uint32(b) < 59238 {
		goto s
	}
	r = 32
	s = 0
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(r) <= uint32(s) {
		goto h
	}
	t = int32(uint32(r+s) >> 1)
	u = t * 6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[154]))))
	if uint32(b) < uint32(I) {
		goto F
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[155]))))
	if uint32(at) < uint32(b&65535) {
		goto G
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))))
	f = au + (b - I)
b:
	if f != 0 {
		e = f
		goto a
	}
h:
	if 7981 < uint32(b-11905) {
		goto f
	}
	J = 0
	v = 79
	K = J
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = K
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v <= l {
		goto J
	}
	L = l + (v - 1)
	w = int32(uint32(L) >> 1)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L&-2)+uint32(_consts[157]))))
	if b < N {
		goto K
	}
	if uint32(b) <= uint32(N) {
		x = w
		goto j
	}
	l = w + 1
	goto I
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ak)
	p = G + 1
	goto e
x:
	if b != 505 {
		al = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[158]))))
		f = al
		goto b
	}
	e = 43199
	goto a
y:
	if b != 8364 {
		am = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[159]))))
		f = am
		goto b
	}
	e = 41699
	goto a
z:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[160]))))
	f = an
	goto b
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[161]))))
	f = ao
	goto b
B:
	if b == 63788 {
		goto L
	}
	if b != 63985 {
		goto M
	}
	e = 64928
	goto a
L:
	e = 64924
	goto a
N:
	if 29 < uint32(b-64012) {
		goto f
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[162]))))
	f = ap
	goto b
M:
	if b != 63893 {
		goto O
	}
	e = 64926
	goto a
P:
	e = 64927
	goto a
O:
	if b == 63975 {
		goto P
	}
	if b != 63865 {
		goto N
	}
	e = 64925
	goto a
C:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[163]))))
	f = aq
	goto b
D:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[163]))))
	f = ar
	goto b
E:
	H = b & 255
	if H == 4 {
		goto Q
	}
	if H == 94 {
		goto R
	}
	if uint32(b-65281) <= 92 {
		goto S
	}
	if 5 < uint32(b-65504) {
		goto f
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[164]))))
	f = as
	goto b
Q:
	e = 41447
	goto a
R:
	e = 41387
	goto a
S:
	e = b - 23392
	goto a
F:
	r = t
	goto i
G:
	s = t + 1
	goto i
T:
	if x < 0 {
		e = J
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[165]))))
	e = av
	goto a
j:
	goto T
J:
	x = -1
	goto j
K:
	v = w
	K = l
	goto H
t:
	O = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto U
	}
	P = 242
V:
	e = (O+P)<<8 | (k-O*94+161)&65535
	goto a
U:
	P = 170
	goto V
u:
	V = 65
	goto v
k:
	m.StepsLeft = c - 1
	aT = Fn21896(m, l2, d+12, d+8, g+3)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 16711935
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.I32_rotr(E, int32(24))&ae | base.I32_rotr(E&ae, int32(8))
	p = ad + 4
	goto e
l:
	if 16777216 <= uint32(i) {
		E = i
		goto k
	}
	m.StepsLeft = c - 1
	aQ = Fn21896(m, l2, d+12, d+8, g+1)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = 8
	aS = i<<(uint(ac)%32) | int32(uint32(i&65280)>>(uint(ac)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aS)
	p = ab + 2
	goto e
q:
	if 127 < uint32(e) {
		i = e
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(e)
	p = aa + 1
	goto e
o:
	y = 206
	W = 0
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = W
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y <= n {
		goto Y
	}
	z = n + (y - 1)
	X = 1
	A = z >> (uint(X) % 32)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(z&2147483646<<(uint(X)%32))+uint32(_consts[166]))))
	if uint32(b) < uint32(ay) {
		goto Z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1|2)+uint32(_consts[166]))))
	if uint32(b&65535) <= uint32(az) {
		B = A
		goto m
	}
	n = A + 1
	goto X
aa:
	if B < 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[167]))))
	o = b - aA
	aB = base.I32_div_u_s(o, int32(12600))
	C = 10
	Y = base.I32_div_u_s(o, C)
	aC = base.I32_rem_u_s(Y, int32(126))
	aD = base.I32_div_u_s(o, int32(1260))
	aE = base.I32_rem_u_s(aD, C)
	i = aB<<24 + (aC<<8 + (o - Y*C) + 33024 | aE<<16) - 2127560656
	goto l
m:
	goto aa
Y:
	B = -1
	goto m
Z:
	y = A
	W = n
	goto W
p:
	aF = base.I32_div_u_s(h, int32(12600))
	D = 10
	Z = base.I32_div_u_s(h, D)
	aG = base.I32_rem_u_s(Z, int32(126))
	aH = base.I32_div_u_s(h, int32(1260))
	aI = base.I32_rem_u_s(aH&65535, D)
	E = aF<<24 - 1879048192 | (aG<<8 + (h - Z*D) + 33024 | aI<<16) | 3145776
	goto k
}
func Fn22947(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, c, f, i, g, u, aa, j, E, ab, F, ac, aQ, p, ad, aR int32
	var aS, v, ae, w, aT, x, af, G, H, I, J, K, k, ag, ah, ai int32
	var aj, ak, al, am, y, aU, L, N, O, P, l, an, ao, ap, aq, ar int32
	var as, at, au, z, aV, Q, av, R, S, T, U, n, aw, ax, ay, az int32
	var aA, aB, aC, A, aW, V, aD, W, X, Y, Z, o, aE, aF, aG, aH int32
	var aI, aJ, aK, B, aX, aY, q, aL, aZ, a0, r, a1, s, aM, a2, C int32
	var D, aN, aO, h, d, e, aP int32
	t = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f-c <= 1 {
		goto h
	}
i:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch i - 45 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	if i == 0 {
		goto b
	}
	if i == 34 {
		goto m
	}
	if i == 39 {
		goto n
	}
	if i == 58 {
		goto o
	}
	if i == 63 {
		goto p
	}
	if i == 91 {
		goto q
	}
	if i == 96 {
		goto r
	}
k:
	g = c + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(g) {
		h = g
		goto c
	}
	u = 1
	aa = g + u
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch j - 45 {
	case 0, 2:
		d = g
		e = u
		goto a
	case 1:
		g = aa
		goto e
	default:
	}
	if base.B2i32(j == 0)|base.B2i32(j == 34)|(base.B2i32(j == 39)|base.B2i32(j == 58))|(base.B2i32(j == 63)|base.B2i32(j == 91)) != 0 {
		d = g
		e = u
		goto a
	}
	if j != 96 {
		g = aa
		goto e
	}
	d = g
	e = u
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	aP = e
s:
	m.StepsLeft = a
	return aP
h:
	if uint32(f-1) <= uint32(c) {
		aP = 6
		goto s
	}
	goto i
c:
	d = h
	e = 6
	goto a
f:
	d = aO
	e = 1
	goto a
b:
	aN = 1
	d = c + aN
	e = aN
	goto a
d:
	if D != 0 {
		aO = C
		goto f
	}
	goto b
o:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch a0 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto t
	case 10:
		goto u
	default:
		goto b
	}
p:
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aY != 63 {
		goto v
	}
	q = c + 2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(q) {
		h = q
		goto c
	}
	aL = 1
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aZ == 63 {
		q = q + aL
		goto w
	}
	d = q
	e = aL
	goto a
q:
	V = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aD == 0 {
		goto b
	}
	W = V
	X = V
	Y = aD
	Z = t
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y != 93 {
		goto y
	}
	o = X + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	if uint32(f) <= uint32(o) {
		h = o
		goto c
	}
	aE = 1
	aF = o + aE
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aG == 93 {
		o = aF
		goto z
	}
	if aG == 0 {
		d = o
		e = aE
		goto a
	}
	aH = aF - 1
	aI = aH
	aJ = aH
	aK = 3
A:
	B = aJ + 1
	if uint32(f) <= uint32(B) {
		goto B
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	W = aI
	X = B
	Y = aX
	Z = aK
	goto x
r:
	Q = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = Q
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if av == 0 {
		goto b
	}
	R = Q
	S = Q
	T = av
	U = t
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T != 96 {
		goto D
	}
	n = S + 1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	if uint32(f) <= uint32(n) {
		h = n
		goto c
	}
	aw = 1
	ax = n + aw
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ay == 96 {
		n = ax
		goto E
	}
	if ay == 0 {
		d = n
		e = aw
		goto a
	}
	az = ax - 1
	aA = az
	aB = az
	aC = 4
F:
	A = aB + 1
	if uint32(f) <= uint32(A) {
		goto G
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	R = aA
	S = A
	T = aW
	U = aC
	goto C
H:
	L = E
	N = E
	O = ab
	P = t
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O != 34 {
		goto J
	}
	l = N + 1
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if uint32(f) <= uint32(l) {
		h = l
		goto c
	}
	an = 1
	ao = l + an
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ap == 34 {
		l = ao
		goto K
	}
	if ap == 0 {
		d = l
		e = an
		goto a
	}
	aq = 1
	ar = ao - aq
	as = ar
	at = ar
	au = aq
L:
	z = at + 1
	if uint32(f) <= uint32(z) {
		goto M
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	L = as
	N = z
	O = aV
	P = au
	goto I
N:
	H = F
	I = F
	J = ac
	K = t
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J != 39 {
		goto P
	}
	k = I + 1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	if uint32(f) <= uint32(k) {
		h = k
		goto c
	}
	ag = 1
	ah = k + ag
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ai == 39 {
		k = ah
		goto Q
	}
	if ai == 0 {
		d = k
		e = ag
		goto a
	}
	aj = ah - 1
	ak = aj
	al = aj
	am = 2
R:
	y = al + 1
	if uint32(f) <= uint32(y) {
		goto S
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	H = ak
	I = y
	J = aU
	K = am
	goto O
l:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aS != 42 {
		goto b
	}
	v = c + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 6
	w = v + 1
	if uint32(f) <= uint32(w) {
		d = w
		e = ae
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aT != 42 {
		v = w
		goto g
	}
	x = v + 2
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(x) {
		goto U
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	G = x + 1
	if af == 42 {
		x = G
		goto T
	}
	if af == 47 {
		aO = G
		goto f
	}
	v = G - 1
	goto g
j:
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aQ != 45 {
		goto b
	}
	p = c + 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(p) {
		h = p
		goto c
	}
	ad = 1
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aR != 10 {
		p = p + ad
		goto V
	}
	d = p
	e = ad
	goto a
n:
	F = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ac == 0 {
		goto b
	}
	goto N
m:
	E = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ab == 0 {
		goto b
	}
	goto H
U:
	d = f
	e = ae
	goto a
P:
	if J == 0 {
		C = H
		D = K
		goto d
	}
	ak = H
	al = I
	am = K
	goto R
S:
	d = y
	e = 6
	goto a
J:
	if O == 0 {
		C = L
		D = P
		goto d
	}
	as = L
	at = N
	au = P
	goto L
M:
	d = z
	e = 6
	goto a
D:
	if T == 0 {
		C = R
		D = U
		goto d
	}
	aA = R
	aB = S
	aC = U
	goto F
G:
	d = A
	e = 6
	goto a
y:
	if Y == 0 {
		C = W
		D = Z
		goto d
	}
	aI = W
	aJ = X
	aK = Z
	goto A
B:
	d = B
	e = 6
	goto a
v:
	d = c + 1
	e = 3
	goto a
u:
	s = c + 2
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(s) {
		h = s
		goto c
	}
	aM = 1
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a2 == 58 {
		s = s + aM
		goto W
	}
	d = s
	e = aM
	goto a
t:
	r = c + 2
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(r) {
		h = r
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	switch a1 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
	default:
		d = r
		e = 2
		goto a
	}
	r = r + 1
	goto X
}
func Fn22999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, c, aV, f, Z, aW, l, n, o, aa, ab, ac, p, ad, q, ae int32
	var r, aX, aY, s, t, u, af, ag, ah, v, ai, w, aZ, aj, a0, a1 int32
	var ak, a2, a3, al, a4, a5, a6, a7, a8, a9, x, y, ba, bb, z, A int32
	var B, am, an, ao, C, ap, D, aq, bc, ar, as, bd, i, E, be, F int32
	var G, H, at, au, av, I, aw, J, bf, bg, bh, bi, ax, bj, bk, bl int32
	var ay, az, e, K, bm, bn, L, N, O, aA, aB, aC, P, aD, Q, R int32
	var bo, bp, bq, aE, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var aF, g, aG, bD, bE, bF, S, T, U, aH, aI, aJ, V, aK, W, X int32
	var bG, aL, bH, bI, bJ, bK, bL, aM, bM, aN, aO, j, bN, bO, bP, Y int32
	var k, bQ, aP, aQ, aR, bR, aS, aT, bS, h, bT, bU, bV, bW, bX, bY int32
	var d int32
	_, _, _, _, _, _, _, _, _ = a0, a6, a8, bf, bp, bv, bx, bH, bU
	aU = m.G0
	c = aU - 80
	m.G0 = c
	m.StepsLeft = b - 1
	Fn23183(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if l4 != 0 {
		goto t
	}
u:
	f = *(*int32)(unsafe.Add(a, _consts[168]))
	if f == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[169]))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aW != l1 {
		goto c
	}
	l = 0
	if l1 == l {
		q = l
		goto g
	}
	n = Z + 16
	o = l0
	aa = l1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == ac {
		goto w
	}
	q = ab - ac
g:
	if q != 0 {
		goto c
	}
	ae = 0
	if base.B2i32(l2 == ae)|base.B2i32(l3 == ae) != 0 {
		d = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	if aX&1 == 0 {
		goto x
	}
	if r == 0 {
		goto h
	}
	ak = r
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a3 = Fn4554(m, 57653100, a2, ak)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[168]))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	m.StepsLeft = b - 1
	a6 = Fn4614(m, 57653100, a4, a5)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b - 1
	a8 = Fn4596(m, 57653100, l2, l3, c - -64)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = l2
	*(*int32)(unsafe.Add(a, _consts[171])) = l3
	d = f
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto u
d:
	d = 0
	goto a
c:
	x = 0
	y = base.B2i32(l2 != x) & base.B2i32(l3 != x)
	if y == x {
		goto e
	}
	if f == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, _consts[171]))
	if l3 != ba {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[170]))
	z = 0
	if l3 == z {
		D = z
		goto j
	}
	A = l2
	B = bb
	am = l3
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == ao {
		goto A
	}
	D = an - ao
j:
	if D == 0 {
		i = f
		goto B
	}
i:
	m.StepsLeft = b - 1
	aq = Fn4554(m, 57653100, l2, l3)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto C
	}
	as = aq
D:
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	i = bd
B:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if l1 == be {
		goto E
	}
F:
	if l4 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	bh = Fn23000(m, i)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if l4 == 0 {
		goto d
	}
	ax = 0
	if bh != 0 {
		d = ax
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	Fn4984(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = ax
	goto a
w:
	p = 1
	ad = aa - p
	if ad != 0 {
		n = n + p
		o = o + p
		aa = ad
		goto v
	}
	q = l
	goto g
x:
	if r == l3 {
		goto I
	}
J:
	if l4 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ + 16
	aj = 0
	m.StepsLeft = b - 1
	a0 = Fn4498(m, l4, aj, 9020064, c+48)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	d = aj
	goto a
I:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = 0
	if l3 == s {
		w = s
		goto k
	}
	t = aY
	u = l2
	af = l3
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag == ah {
		goto L
	}
	w = ag - ah
k:
	if w == 0 {
		ak = l3
		goto y
	}
	goto J
L:
	v = 1
	ai = af - v
	if ai != 0 {
		t = t + v
		u = u + v
		af = ai
		goto K
	}
	w = s
	goto k
e:
	ay = 0
	if base.B2i32(l0 == ay)|base.B2i32(l1 == ay) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn4554(m, 57653052, l0, l1)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto M
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if bC != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	aF = Fn4554(m, 57653372, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 0
	if base.B2i32(l3 == aG)|base.B2i32(l2 == aG) != 0 {
		goto f
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+236)))
	if bD&1 != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bE == l3 {
		goto N
	}
O:
	X = 0
	if l4 == X {
		d = X
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG + aL
	m.StepsLeft = b - 1
	bH = Fn4498(m, l4, 0, 9020064, c+aL)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	d = X
	goto a
A:
	C = 1
	ap = am - C
	if ap != 0 {
		A = A + C
		B = B + C
		am = ap
		goto z
	}
	D = z
	goto j
C:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if bc != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn4554(m, 57653328, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto e
	}
	as = ar
	goto D
P:
	*(*int32)(unsafe.Add(a, _consts[168])) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[170])) = l2
	*(*int32)(unsafe.Add(a, _consts[169])) = bl
	*(*int32)(unsafe.Add(a, _consts[171])) = l3
	d = i
	goto a
E:
	F = 0
	if l1 == F {
		J = F
		goto m
	}
	G = E + 16
	H = l0
	at = l1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au == av {
		goto R
	}
	J = au - av
m:
	if J == 0 {
		goto P
	}
	goto F
R:
	I = 1
	aw = at - I
	if aw != 0 {
		G = G + I
		H = H + I
		at = aw
		goto Q
	}
	J = F
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 16
	m.StepsLeft = b - 1
	bf = Fn4498(m, l4, 0, 9020064, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto H
M:
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	if y != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[168])) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[169])) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[171])) = bB
	d = e
	goto a
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	if bm&1 == 0 {
		goto U
	}
	if K == 0 {
		goto n
	}
	aE = K
V:
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	bs = Fn4554(m, 57653100, br, aE)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	bv = Fn4614(m, 57653100, bt, bu)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	m.StepsLeft = b - 1
	bx = Fn4596(m, 57653100, l2, l3, c - -64)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	goto T
U:
	if l3 == K {
		goto W
	}
X:
	R = 0
	if l4 == R {
		d = R
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo + 16
	m.StepsLeft = b - 1
	bp = Fn4498(m, l4, 0, 9020064, c+32)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	d = R
	goto a
W:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = 0
	if l3 == L {
		Q = L
		goto o
	}
	N = bn
	O = l2
	aA = l3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aB == aC {
		goto Z
	}
	Q = aB - aC
o:
	if Q == 0 {
		aE = l3
		goto V
	}
	goto X
Z:
	P = 1
	aD = aA - P
	if aD != 0 {
		N = N + P
		O = O + P
		aA = aD
		goto Y
	}
	Q = L
	goto o
l:
	m.StepsLeft = b - 1
	aM = Fn4554(m, 57653100, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto aa
	}
	aO = aM
ab:
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, _consts[168])) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[169])) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, _consts[171])) = bP
	d = j
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[168])) = g
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[169])) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, _consts[171])) = bL
	d = g
	goto a
N:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = 0
	if l3 == S {
		W = S
		goto p
	}
	T = bF
	U = l2
	aH = l3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aI == aJ {
		goto ad
	}
	W = aI - aJ
p:
	if W == 0 {
		goto f
	}
	goto O
ad:
	V = 1
	aK = aH - V
	if aK != 0 {
		T = T + V
		U = U + V
		aH = aK
		goto ac
	}
	W = S
	goto p
q:
	Y = 0
	m.StepsLeft = b - 1
	k = Fn1443(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if k == 0 {
		d = Y
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn24553(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aQ = Fn4554(m, 57653052, k, aP)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto ae
	}
	aT = aQ
af:
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	h = bS
r:
	m.StepsLeft = b - 1
	Fn4984(m, k)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if h == 0 {
		d = Y
		goto a
	}
	if y != 0 {
		goto ag
	}
s:
	*(*int32)(unsafe.Add(a, _consts[168])) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[169])) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, _consts[170])) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, _consts[171])) = bY
	d = h
	goto a
aa:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if bM != 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aN = Fn4554(m, 57653328, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto q
	}
	aO = aN
	goto ab
ae:
	aR = 0
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if bR != 1 {
		h = aR
		goto r
	}
	m.StepsLeft = b - 1
	aS = Fn4554(m, 57653372, k, aP)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		h = aR
		goto r
	}
	aT = aS
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	bU = Fn4596(m, 57653100, l2, l3, c - -64)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn23101(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a5, c, a6, a7, a8, ae, a9, ba, h, r, bb, af, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, i, bl, bm, bn, bo, bp, bq, br, I, bs int32
	var bt, bu, bv, bw, bx, ag, ah, by, bz, J, K, bA, ai, L, aj, u int32
	var v, bB, ak, bC, bD, al, N, am, O, P, an, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ao, k, ap, bN, bO, Q, R, bP, aq, S, ar, w int32
	var x, bQ, as, bR, bS, at, T, au, U, V, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, av, b2, y, z, j, aw, b3, b4, b5, d, e, b6, ax int32
	var ay, az, b7, aA, aB, b8, b9, aC, ca, aD, cb, A, B, C, cc, aE int32
	var aF, s, W, cd, ce, cf, cg, ch, aG, aH, D, aI, aJ, aK, ci, aL int32
	var aM, cj, n, f, g, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, aN, l, aO, cC, cD, X, Y, cE, aP int32
	var Z, aQ, E, F, cF, aR, cG, cH, aS, aa, aT, ab, ac, cI, o, cJ int32
	var G, cK, cL, t, cM, cN, aU, cO, cP, cQ, cR, cS, cT, p, aV, cU int32
	var aW, cV, q, aX, cW, aY, cX, aZ, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a0, a1, a2, c8, c9, da, db, dc, dd, ad, a3, de, df, dg int32
	var dh, di, a4, dj, dk, dl, dm, dn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bj, bq, bw, by, bK, bN, b0, cc, cq, cz, cC, c0, c4, dh, dk
	H = 0
	a5 = m.G0
	c = a5 - 304
	m.G0 = c
	base.MemoryFill(m, c+168, H, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c + 164
	m.StepsLeft = b - 1
	a7 = Fn728(m, a6, 8859548, c+144)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ae - ba
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto A
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if be != 1 {
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+236)))
	if bf&128 != 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	bj = Fn545(m, bi, 0, 8399969, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
d:
	m.G0 = c + 304
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
A:
	bb = *(*int32)(unsafe.Add(a, _consts[175]))
	af = 0
	m.StepsLeft = b - 1
	bc = Fn545(m, bb, af, 8461540, af)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	bm = Fn22997(m, i+16, bl)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	bt = Fn22997(m, I+16, bs)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto C
	}
	ag = r + 36
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ah == 0 {
		goto D
	}
	J = ah
E:
	K = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(K+(bA|J)<<2)))
	if ai == -1 {
		goto l
	}
	L = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aj == i {
		O = L
		goto m
	}
	u = L
	v = aj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(bB != J) != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ak != bC {
		goto n
	}
	m.StepsLeft = b - 1
	bD = Fn24540(m, v+16, i+16, ak)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		O = u
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if al == -1 {
		goto l
	}
	N = al + K
	am = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if am != i {
		u = N
		v = am
		goto F
	}
	O = N
m:
	P = O
G:
	if P != 0 {
		goto H
	}
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bG
	bJ = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	bK = Fn545(m, bJ, 0, 8840322, c+48)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
B:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	bo = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	bp = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	bq = Fn545(m, bp, 0, 8840392, c+16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
C:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	bw = Fn545(m, bv, 0, 8840469, c+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
J:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bM + 36
	k = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ap == 0 {
		goto K
	}
	Q = ap
L:
	R = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(R+(bP|Q)<<2)))
	if aq == -1 {
		goto o
	}
	S = aq + R
	ar = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ar == k {
		U = S
		goto p
	}
	w = S
	x = ar
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bQ != Q) != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as != bR {
		goto q
	}
	m.StepsLeft = b - 1
	bS = Fn24540(m, x+16, k+16, as)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		U = w
		goto p
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if at == -1 {
		goto o
	}
	T = at + R
	au = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if au != k {
		w = T
		x = au
		goto M
	}
	U = T
p:
	V = U
N:
	if V == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+106)))
	if bU&4 != 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bW
	bZ = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	b0 = Fn545(m, bZ, 0, 8839971, c+128)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
D:
	m.StepsLeft = b - 1
	by = Fn4538(m, i)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = bz
	goto E
l:
	P = 0
	goto G
H:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(an)+106)))
	if bE&4 == 0 {
		goto J
	}
	goto I
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)+164))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = av + 16
	y = c + 152
	z = c + 156
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	switch aw - 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
h:
	d = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e) <= 91 {
		goto Q
	}
	if uint32(e) <= 236 {
		goto R
	}
	if uint32(e) <= 240 {
		goto S
	}
	if uint32(e) < 244 {
		goto T
	}
	aA = 7
	aB = 8545295
	if e != 244 {
		f = aA
		g = aB
		goto b
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= b8 {
		f = aA
		g = aB
		goto b
	}
s:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= ci {
		goto c
	}
	aL = 2
U:
	aM = aL + d
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aM)+1)))
	if -64 <= cj {
		goto c
	}
	n = aM + 1
f:
	d = n + 1
	goto e
K:
	m.StepsLeft = b - 1
	bN = Fn4538(m, k)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = bO
	goto L
o:
	V = 0
	goto N
V:
	if 2 <= uint32(f) {
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+237)))
	if ct&1 == 0 {
		o = an
		goto t
	}
	m.StepsLeft = b - 1
	cu = Fn23004(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = cB + 36
	l = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO == 0 {
		goto Y
	}
	X = aO
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(Y+(cE|X)<<2)))
	if aP == -1 {
		goto u
	}
	Z = aP + Y
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aQ == l {
		ab = Z
		goto v
	}
	E = Z
	F = aQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cF != X) != 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aR != cG {
		goto w
	}
	m.StepsLeft = b - 1
	cH = Fn24540(m, F+16, l+16, aR)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		ab = E
		goto v
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aS == -1 {
		goto u
	}
	aa = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aT != l {
		E = aa
		F = aT
		goto aa
	}
	ab = aa
v:
	ac = ab
ab:
	if ac == 0 {
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = cI
t:
	base.MemoryCopy(m, c+168, o, int32(112))
	m.StepsLeft = b - 1
	Fn23177(m, c+192)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cK&64 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = G
	t = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if t != 0 {
		goto af
	}
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aU != 0 {
		goto ah
	}
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if cQ == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	cS = Fn23012(m, o, c+168, c+284)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if cS != -1 {
		a0 = p
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aV&64 != 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = cU - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto i
	}
	if aV&128 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4984(m, p)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if q == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aX&64 != 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = cW - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto g
	}
	if aX&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4984(m, q)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aZ != 0 {
		goto am
	}
an:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	c0 = Fn3172(m, cZ, 3)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	c4 = Fn545(m, c3, 0, 8527702, c+96)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn4984(m, c6)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+280))) = g
	goto V
P:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b4 != 46 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b5 != 46 {
		goto h
	}
	f = 3
	g = 8736218
	goto b
O:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b3 != 46 {
		goto h
	}
	f = 4
	g = 8736190
	goto b
ao:
	f = 7
	g = 8545295
	goto b
c:
	goto ao
j:
	aL = 1
	goto U
ap:
	aG = 4
	aH = 8736190
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if D == 0 {
		f = aG
		g = aH
		goto b
	}
	if uint32(D) < 46 {
		d = s
		goto e
	}
	if D != 46 {
		goto aq
	}
	aI = 3
	aJ = 8736218
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aK == 47 {
		f = aI
		g = aJ
		goto b
	}
	if aK != 0 {
		d = s
		goto e
	}
	f = aI
	g = aJ
	goto b
T:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ch {
		goto c
	}
	goto s
ar:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((cg+112)&255) {
		goto c
	}
	goto s
as:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= cf {
		goto c
	}
	goto j
y:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ce {
		goto c
	}
	goto j
at:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= cd {
		goto c
	}
	n = d + 1
	goto f
au:
	s = d + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(W) < 46 {
		d = s
		goto e
	}
	if W == 46 {
		goto ap
	}
	if 48 <= uint32(W) {
		d = s
		goto e
	}
	f = 2
	g = 8639767
	goto b
av:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b9 == 47 {
		goto aw
	}
	A = j
	B = aw
ax:
	C = 1
	cc = base.B2i32(d+C+(A^-1) == B)
	if d+C+(A^-1) == B {
		goto ay
	}
	aE = 7
az:
	if d+C+(A^-1) == B {
		goto aA
	}
	aF = 8545295
aB:
	f = aE
	g = aF
	goto b
Q:
	if uint32(e) <= 41 {
		goto aC
	}
	if uint32(e) <= 47 {
		goto aD
	}
	if e != 63 {
		n = d
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b6 == 47 {
		goto aE
	}
	ay = j
aF:
	*(*int32)(unsafe.Add(a, uint32(z))) = d + 1 + (ay ^ -1)
	az = 0
	f = az
	g = az
	goto b
aC:
	if uint32(e) <= 12 {
		goto aG
	}
	if uint32(e) < 26 {
		goto c
	}
	n = d
	goto f
aG:
	if e == 0 {
		goto av
	}
	goto c
aD:
	if e == 47 {
		goto au
	}
	if e != 42 {
		n = d
		goto f
	}
	f = 6
	g = 8556220
	goto b
aE:
	ax = j + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	ay = ax
	goto aF
R:
	if uint32(e) <= 193 {
		goto aH
	}
	if uint32(e) < 224 {
		goto at
	}
	if e != 224 {
		goto y
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b7&224 != 160 {
		goto c
	}
	goto j
aH:
	if e == 92 {
		goto aI
	}
	if base.I32_extend8_s(e) < 0 {
		goto c
	}
	n = d
	goto f
aI:
	f = 5
	g = 8639756
	goto b
S:
	switch e - 237 {
	case 0:
		goto as
	default:
		goto y
	case 3:
		goto ar
	}
aw:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = j + aC
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = ca - aC
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	A = cb
	B = aD
	goto ax
ay:
	aE = C
	goto az
aA:
	aF = 0
	goto aB
aq:
	if 48 <= uint32(D) {
		d = s
		goto e
	}
	f = aG
	g = aH
	goto b
W:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cl
	cp = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	cq = Fn545(m, cp, 0, 8840054, c - -64)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
X:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	cz = Fn545(m, cy, 0, 8673753, c+112)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto d
Y:
	m.StepsLeft = b - 1
	cC = Fn4538(m, l)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = cD
	goto Z
u:
	ac = 0
	goto ab
ac:
	o = 0
	goto t
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cL + 1
	goto ae
af:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cM&64 == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = t
	goto ag
aJ:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cN + 1
	goto aK
ah:
	m.StepsLeft = b - 1
	cO = Fn5041(m, aU)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cO
	goto ai
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	m.StepsLeft = b - 1
	a2 = Fn4589(m, a1+36, a0, c+288)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if a2 != 0 {
		goto aL
	}
aM:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+236)))
	df = de | 2
	*(*uint16)(unsafe.Add(a, uint32(a3)+236)) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	dh = Fn23171(m, dg, c+284)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if a4 != 0 {
		goto aN
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+216))
	a0 = cR
	goto x
ak:
	m.StepsLeft = b - 1
	Fn24566(m, p)
	a = m.M
	b = m.StepsLeft
	goto i
al:
	m.StepsLeft = b - 1
	Fn24566(m, q)
	a = m.M
	b = m.StepsLeft
	goto g
am:
	m.StepsLeft = b - 1
	Fn4984(m, aZ)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto an
aL:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+40)))
	if c9&128 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dc = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ad = dc
aP:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ad
	base.MemoryCopy(m, ad, c+168, int32(112))
	goto aM
aO:
	m.StepsLeft = b - 1
	da = Fn4982(m, 112)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ad = da
	goto aP
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a4
	dj = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	dk = Fn545(m, dj, 0, 8527702, c+80)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn4984(m, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn23290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bf, f, Q, bg, bh, bi, R, am, bj, A, bk, bl, an, ao, bm int32
	var ap, bn, h, u, S, aq, ar, as, bo, T, U, V, W, bp, at, au int32
	var bq, av, X, br, bs, aw, ax, bt, ay, az, aA, aB, bu, bv, i, bw int32
	var bx, by, bz, bA, n, aC, B, aD, d, g, C, bB, aE, D, Y, E int32
	var bC, aF, F, Z, G, bD, aa, H, ab, I, bE, aG, aH, j, k, v int32
	var bF, J, ac, bG, aI, aJ, aK, aL, ad, aM, ae, o, p, K, aN, bH int32
	var aO, aP, q, bI, r, w, bJ, aQ, bK, aR, bL, c, af, ag, ah, bM int32
	var bN, bO, bP, bQ, aS, bR, aT, bS, aU, bT, aV, bU, ai, aW, aX, aY int32
	var aZ, a0, bV, a1, bW, bX, s, e, t, x, aj, y, ak, L, bY, bZ int32
	var a2, b0, b1, b2, a3, b3, a4, al, b4, b5, a5, l, a6, a7, b6, b7 int32
	var b8, b9, ca, cb, cc, N, a8, cd, a9, ba, ce, cf, cg, ch, ci, bb int32
	var O, cj, ck, bc, bd, cl, P, cm, cn, be, co, cp, cq int32
	var cr int64
	_, _ = bP, b8
	z = 0
	bf = m.G0
	f = bf - 32
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto q
	}
	at = 1
	if Q != at {
		goto r
	}
	X = l0 + 48
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if br == 6 {
		goto s
	}
	aw = 1
	m.StepsLeft = b - 1
	ax = Fn708(m, X, aw)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ax != 0 {
		n = ax
		goto d
	}
	ay = X
	az = 9
	aA = aw
	aB = 4
t:
	m.StepsLeft = b - 1
	Fn691(m, az, aA, 0, aB, ay)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8462239, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
g:
	co = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	Fn701(m, co, 1, 8703837, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = y - 32
	m.StepsLeft = b - 1
	L = Fn4779(m, aj, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if base.B2i32(t == 0)|base.B2i32(e != 8) != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[178]))
	if x != bZ {
		goto e
	}
	cr = *(*int64)(unsafe.Add(a, uint32(L)))
	if cr != 7308057374787985247 {
		goto e
	}
	m.StepsLeft = b - 1
	a2 = Fn199(m, t)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if a2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4700(m, ak)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	N = a2
	a8 = 776
u:
	*(*int32)(unsafe.Add(a, uint32(y-24))) = a8
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a9 = y - 16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != 0 {
		goto v
	}
w:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = O
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if cj&64 != 0 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ck + 1
	bc = 262
y:
	*(*int32)(unsafe.Add(a, uint32(bb)+40)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+48)) = P
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if cm&64 != 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cn + 1
	be = 262
A:
	*(*int32)(unsafe.Add(a, uint32(bd)+56)) = be
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = N
	*(*int32)(unsafe.Add(a, uint32(y-12))) = x
	goto b
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int32)(unsafe.Add(a, _consts[179]))
	if a0 != 0 {
		goto C
	}
	a1 = bV
D:
	m.StepsLeft = b - 1
	bW = Fn737(m, l1, a1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	s = l1
	e = af
	t = ai
	x = ah
	aj = ag
	goto j
k:
	s = l0 + 16
	e = aW
	t = aX
	x = aY
	aj = aZ
	goto j
l:
	m.StepsLeft = b - 1
	ah = Fn3263(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ah == 0 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU&64 != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto h
	}
	if aU&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
h:
	ai = 0
	if l2 == ai {
		goto B
	}
	aW = af
	aX = ai
	aY = ah
	aZ = ag
	goto k
d:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(aC) < 2 {
		goto g
	}
	B = n + 16
	aD = B + aC
	d = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD-2) < uint32(d) {
		goto g
	}
	g = aD - 1 - d
	C = 0
	if base.B2i32(d&3 == C)|base.B2i32(g == C) == C {
		goto H
	}
	j = d
	k = g
	v = base.B2i32(g != C)
f:
	if v == 0 {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(58 == bF)|base.B2i32(uint32(k) < 4) == 0 {
		goto I
	}
	aM = j
	ae = k
J:
	if ae == 0 {
		goto m
	}
	o = aM
	p = ae
c:
	K = o
	aN = p
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 58 == bH {
		goto L
	}
	aO = 1
	aP = aN - aO
	if aP != 0 {
		K = K + aO
		aN = aP
		goto K
	}
m:
	q = 0
M:
	if q == 0 {
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bI != 58 {
		d = q + 1
		goto G
	}
	r = q - B
	m.StepsLeft = b - 1
	w = Fn5032(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aQ = w + 16
	if r != 0 {
		goto N
	}
O:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aQ))) = uint8(bK)
	aR = 2
	bL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = w
	af = bL - r - aR
	ag = q + aR
	goto l
n:
	if u != 0 {
		goto i
	}
	n = h
	goto d
o:
	if u != 0 {
		goto P
	}
	if i == 0 {
		n = h
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if by&64 == 0 {
		goto Q
	}
R:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = h
	af = bA
	ag = i + 16
	goto l
S:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	i = bv
	goto o
q:
	if Q == 1 {
		goto T
	}
	R = Q
U:
	if uint32(R-3) <= 4294967293 {
		goto V
	}
	A = l0 + 48
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bk - 6 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	an = 1
	m.StepsLeft = b - 1
	ao = Fn708(m, A, an)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ao == 0 {
		goto Y
	}
	ap = ao
Z:
	h = ap
	u = 0
aa:
	if R == 1 {
		goto n
	}
	S = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto S
	}
	if aq == 1 {
		goto n
	}
	ar = 2
	m.StepsLeft = b - 1
	as = Fn708(m, S, ar)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if as != 0 {
		i = as
		goto o
	}
	T = 9
	U = S
	V = ar
	W = 5
p:
	m.StepsLeft = b - 1
	Fn691(m, T, V, 0, W, U)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8795565, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = bi
	goto U
a:
	m.StepsLeft = b
	return
V:
	am = 1
	m.StepsLeft = b - 1
	Fn690(m, am, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = am
	U = z
	V = z
	W = 0
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	h = z
	u = bn
	goto aa
Y:
	T = 9
	U = A
	V = an
	W = 34
	goto p
W:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = bl
	goto Z
r:
	au = 1
	m.StepsLeft = b - 1
	Fn690(m, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = 0
	ay = av
	az = at
	aA = z
	aB = av
	goto t
s:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	n = bs
	goto d
P:
	if i == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aW = bw
	aX = u
	aY = bx
	aZ = i + 16
	goto k
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
	goto R
H:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB == 58 {
		goto ab
	}
	aE = 1
	D = g - aE
	Y = 0
	E = d + aE
	if base.B2i32(E&3 == Y)|base.B2i32(D == Y) != 0 {
		j = E
		k = D
		v = base.B2i32(D != Y)
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bC == 58 {
		o = E
		p = D
		goto c
	}
	aF = 2
	F = g - aF
	Z = 0
	G = d + aF
	if base.B2i32(G&3 == Z)|base.B2i32(F == Z) != 0 {
		j = G
		k = F
		v = base.B2i32(F != Z)
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD == 58 {
		o = G
		p = F
		goto c
	}
	aa = 3
	H = g - aa
	ab = 0
	I = d + aa
	if base.B2i32(I&aa == ab)|base.B2i32(H == ab) != 0 {
		j = I
		k = H
		v = base.B2i32(H != ab)
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bE == 58 {
		o = I
		p = H
		goto c
	}
	aG = 4
	aH = g - aG
	j = d + aG
	k = aH
	v = base.B2i32(aH != 0)
	goto f
ab:
	o = d
	p = g
	goto c
I:
	J = j
	ac = k
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = bG ^ 976894522
	aJ = -2139062144
	if (16843008-aI|aI)&aJ != aJ {
		o = J
		p = ac
		goto c
	}
	aK = 4
	aL = J + aK
	ad = ac - aK
	if 3 < uint32(ad) {
		J = aL
		ac = ad
		goto ac
	}
	aM = aL
	ae = ad
	goto J
L:
	q = K
	goto M
N:
	base.MemoryCopy(m, aQ, B, r)
	goto O
E:
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	if bN == 0 {
		goto ad
	}
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS&64 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto b
	}
	if aS&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	bO = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	bP = Fn545(m, bO, 0, 8426019, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
C:
	a1 = a0
	goto D
e:
	m.StepsLeft = b - 1
	a3 = Fn4554(m, x+44, L, e)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto ag
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn4700(m, ak)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	N = cb
	a8 = 0
	goto u
ag:
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a4 = e & -8
	al = a4 + 24
	if 32769 <= uint32(al) {
		goto ah
	}
	a5 = f - (a4+39)&-16
	m.G0 = a5
	l = a5
ai:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	a6 = l + 16
	if e != 0 {
		goto aj
	}
ak:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+e))) = uint8(a7)
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	b7 = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	b8 = Fn545(m, b7, a7, 8425926, f+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if uint32(al) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, l)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	b4 = Fn5032(m, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	l = b4
	goto ai
aj:
	base.MemoryCopy(m, a6, aj, e)
	goto ak
v:
	m.StepsLeft = b - 1
	Fn23253(m, ba)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4700(m, cf+32)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4700(m, ch+48)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto w
x:
	bc = 6
	goto y
z:
	be = 6
	goto A
}
func Fn23600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, d, W, n, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, o, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, p, av, f, aw, ax, q, ay, j, az, aA, r int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, e, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, k, s, t, a1, a2 int32
	var a3, a4, g, a5, a6, u, a7, a8, a9, ba, l, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, i, bz, bA, v, bB, bC, bD, bE, bF, w int32
	_, _, _, _, _, _, _ = P, Y, ak, as, a8, be, bs
	x = 0
	y = m.G0
	c = y - 112
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(x)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 111
	m.StepsLeft = b - 1
	A = Fn728(m, z, 8807533, c+96)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[180]))
	if C != 2 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if E == 1 {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+111)))
	if G == 1 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn23589(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[182]))
	if d == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[183]))
	ab = *(*int32)(unsafe.Add(a, _consts[184]))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, 57653716, aa, d, ab)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	if ad != -1 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[182]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	am = *(*int32)(unsafe.Add(a, _consts[182]))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ao
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8992983, c+80)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn23580(m, 2, 8590949)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	m.StepsLeft = b - 1
	Fn23578(m, 8441326)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	aq = *(*int32)(unsafe.Add(a, _consts[182]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[180]))
	if au != 2 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, _consts[186]))
	if f != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, _consts[183]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	r = aA - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4984(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[183])) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[185]))
	aD = *(*int32)(unsafe.Add(a, _consts[187]))
	aE = *(*int32)(unsafe.Add(a, _consts[182]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, 57653716, aC, aD)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, _consts[182]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	m.StepsLeft = b - 1
	e = m.T0[aO].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = e
	if e == 0 {
		goto s
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if aV != 1 {
		h = e
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if aW == 0 {
		goto t
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if a0 == 0 {
		h = e
		goto c
	}
h:
	k = e
	s = -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	if t == 0 {
		h = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[182]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, 57653716, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[183]))
	if a3 != 0 {
		h = g
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	u = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
i:
	a8 = 57653672
	*(*int32)(unsafe.Add(a, _consts[183])) = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[182]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	m.StepsLeft = b - 1
	l = m.T0[ba].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	if l != 0 {
		k = l
		s = t
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, _consts[182]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[182]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bj
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8992634, c - -64)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, _consts[183]))
	I = *(*int32)(unsafe.Add(a, _consts[182]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 57653716, H)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[182]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	if R == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	S = *(*int32)(unsafe.Add(a, _consts[182]))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8992929, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
n:
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	p = 0
	m.StepsLeft = b - 1
	Fn24279(m, p, 2, 8591077, p)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[186])) = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[182]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8992595, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[182]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8992787, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[184]))
	bm = *(*int32)(unsafe.Add(a, _consts[182]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, 57653716, h, c+104, bl)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if i == 0 {
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bz&64 != 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	v = bA - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
d:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if bC == 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	bE = Fn23577(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto A
	}
	w = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
t:
	aX = *(*int32)(unsafe.Add(a, _consts[182]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if aY != 0 {
		goto h
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if aZ != 0 {
		goto h
	}
	h = e
	goto c
x:
	bq = *(*int32)(unsafe.Add(a, _consts[182]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, 57653716)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	if bu != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[182]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8992879, c+48)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
y:
	bD = 1
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(bD)
	goto z
A:
	w = 2
	goto B
}
func Fn24579(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aB, bi, b, v, aC, aD, aE, aF, aG, bj, aH, t, L, aI, bk, aJ int32
	var u, N, aK, h, f, aL, i, aM, aN, aO int32
	var aP, j, p, g, aQ, aR, q, aS, r, aT, O, aU, aV, aW, P, Q int64
	var aX, bl, R, S, T, aY, aZ, a0, U, V, bm, bn, w, x, W, X int64
	var Y, a1, a2, e, y, z, a3, a4, A, B, Z, aa, C, D, ab, E int64
	var a5, ac, F, ad, ae, a6, af, ag, a7, ah, ai, aj, ak, a8, al, am int64
	var an, ao, a9, G, H, I, ap, aq, J, k, l, n, o, ba, ar, as int64
	var bb, at, au, bc, av, aw, bd, ax, ay, bo, bp, bq, br, bs, bt, bu int64
	var bv, az, K, s, be, aA, bf, bg, bh, c, d int64
	_, _ = bj, bk
	aB = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	aP = 281474976710655
	j = l4 & aP
	p = (l2 ^ l4) & int64(-9223372036854775807-1)
	g = l2 & aP
	aQ = int64(uint64(g) >> 32)
	aR = 48
	v = 32767
	aC = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aR)%64))) & v
	aD = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aR)%64))) & v
	if base.B2i32(4294934529 < uint32(aC-v))&base.B2i32(4294934530 <= uint32(aD-v)) != 0 {
		w = l1
		x = l3
		N = aB
		W = j
		X = g
		Y = aQ
		goto b
	}
	q = l2 & 9223372036854775807
	aS = 9223090561878065152
	if q == aS {
		goto i
	}
	aE = base.B2i32(uint64(q) < uint64(aS))
j:
	if aE == 0 {
		goto k
	}
	r = l4 & 9223372036854775807
	aT = 9223090561878065152
	if r == aT {
		goto l
	}
	aF = base.B2i32(uint64(r) < uint64(aT))
m:
	if aF == 0 {
		goto n
	}
	if l1|(q^9223090561878065152) == 0 {
		goto o
	}
	if l3|(r^9223090561878065152) == 0 {
		goto p
	}
	if l1|q == 0 {
		goto q
	}
	if r|l3 == 0 {
		goto r
	}
	if uint64(q) <= 281474976710655 {
		goto s
	}
	R = l1
	L = aB
	S = g
	T = aQ
t:
	if 281474976710655 < uint64(r) {
		w = R
		x = l3
		N = L
		W = j
		X = S
		Y = T
		goto b
	}
	aI = b - -64
	bk = base.B2i32(j == 0)
	if j == 0 {
		goto u
	}
	aY = j
v:
	if j == 0 {
		goto w
	}
	aZ = 0
x:
	aJ = base.I32_wrap_i64(base.I64_clz(aY) + aZ)
	u = aJ - 15
	if u&64 != 0 {
		goto y
	}
	if u == 0 {
		U = l3
		V = j
		goto c
	}
	a0 = base.I64_extend_i32_u(u)
	U = l3 << (uint(a0) % 64)
	V = j<<(uint(a0)%64) | int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-u))%64))
c:
	*(*int64)(unsafe.Add(a, uint32(aI))) = U
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = V
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	w = R
	x = bn
	N = L - aJ + 16
	W = bm
	X = S
	Y = T
b:
	aK = aC + aD + N - 16383
	a1 = 15
	a2 = W << (uint(a1) % 64)
	e = 32
	y = int64(uint64(a2)>>(uint(e)%64)) | 2147483648
	z = int64(uint64(w) >> (uint(e) % 64))
	a3 = y * z
	a4 = x << (uint(a1) % 64)
	A = int64(uint64(a4) >> (uint(e) % 64))
	B = Y | 65536
	Z = a3 + A*B
	aa = 4294967295
	C = (int64(uint64(x)>>49) | a2) & aa
	D = X & aa
	ab = Z + C*D
	E = a4 & 4294934528
	a5 = E * D
	ac = a5 + z*A
	F = w & aa
	ad = ac + C*F
	ae = ab + (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a5))) + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))))
	a6 = C * B
	af = a6 + y*D
	ag = ae + af<<(uint(e)%64)
	a7 = B * E
	ah = a7 + A*D
	ai = ah + F*y
	aj = ai + C*z
	ak = ag + (int64(uint64(aj)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ai)))+(base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(a7)))+base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah)))))<<(uint(e)%64))
	a8 = z * E
	al = a8 + F*A
	am = ad + (int64(uint64(al)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(a8)))<<(uint(e)%64))
	an = am + aj<<(uint(e)%64)
	ao = ak + (base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(am))))
	a9 = al << (uint(e) % 64)
	G = a9 + F*E
	H = an + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(a9)))
	I = ao + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(an)))
	ap = base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(Z))) + y*B + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ab))) + (base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(a6)))<<(uint(e)%64) | int64(uint64(af)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(ag))) + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(ao)))
	if base.B2i32(ap&281474976710656 == 0) == 0 {
		goto z
	}
	aq = 63
	J = 1
	k = G << (uint(J) % 64)
	l = int64(uint64(G)>>(uint(aq)%64)) | H<<(uint(J)%64)
	n = ap<<(uint(J)%64) | int64(uint64(I)>>(uint(aq)%64))
	o = I<<(uint(J)%64) | int64(uint64(H)>>(uint(aq)%64))
	h = aK
A:
	if 32767 <= h {
		goto B
	}
	if h <= 0 {
		goto C
	}
	az = k
	K = l
	s = o
	be = n&281474976710655 | base.I64_extend_i32_u(h)<<48
D:
	aA = be | p
	bf = 0
	if K == int64(-9223372036854775807-1) {
		goto E
	}
	aO = base.B2i32(bf <= K)
F:
	if aO == 0 {
		goto G
	}
	if base.B2i32(az|(K^int64(-9223372036854775807-1)) == 0) == 0 {
		goto H
	}
	bh = s + s&1
	c = bh
	d = aA + base.I64_extend_i32_u(base.B2i32(uint64(bh) < uint64(s)))
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
i:
	aE = base.B2i32(l1 == 0)
	goto j
k:
	c = l1
	d = l2 | 140737488355328
	goto a
l:
	aF = base.B2i32(l3 == 0)
	goto m
n:
	c = l3
	d = l4 | 140737488355328
	goto a
o:
	if r|l3 != 0 {
		c = 0
		d = p | 9223090561878065152
		goto a
	}
	c = 0
	d = 9223231299366420480
	goto a
p:
	O = 0
	if l1|q != O {
		c = O
		d = p | 9223090561878065152
		goto a
	}
	c = O
	d = 9223231299366420480
	goto a
q:
	c = 0
	d = p
	goto a
r:
	c = 0
	d = p
	goto a
s:
	aG = b + 80
	bj = base.B2i32(g == 0)
	if g == 0 {
		goto I
	}
	aU = g
J:
	if g == 0 {
		goto K
	}
	aV = 0
L:
	aH = base.I32_wrap_i64(base.I64_clz(aU) + aV)
	t = aH - 15
	if t&64 != 0 {
		goto M
	}
	if t == 0 {
		P = l1
		Q = g
		goto d
	}
	aW = base.I64_extend_i32_u(t)
	P = l1 << (uint(aW) % 64)
	Q = g<<(uint(aW)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-t))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aG))) = P
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	R = bl
	L = 16 - aH
	S = aX
	T = int64(uint64(aX) >> 32)
	goto t
I:
	aU = l1
	goto J
K:
	aV = 64
	goto L
M:
	P = 0
	Q = l1 << (uint(base.I64_extend_i32_u(t+-64)) % 64)
	goto d
u:
	aY = l3
	goto v
w:
	aZ = 64
	goto x
y:
	U = 0
	V = l3 << (uint(base.I64_extend_i32_u(u+-64)) % 64)
	goto c
z:
	k = G
	l = H
	n = ap
	o = I
	h = aK + 1
	goto A
B:
	c = 0
	d = p | 9223090561878065152
	goto a
C:
	f = 1 - h
	if !(uint32(f) <= 127) {
		c = 0
		d = p
		goto a
	}
	aL = b + 48
	i = h + 127
	if i&64 != 0 {
		goto N
	}
	if i == 0 {
		ar = k
		as = l
		goto e
	}
	ba = base.I64_extend_i32_u(i)
	ar = k << (uint(ba) % 64)
	as = l<<(uint(ba)%64) | int64(uint64(k)>>(uint(base.I64_extend_i32_u(64-i))%64))
e:
	*(*int64)(unsafe.Add(a, uint32(aL))) = ar
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = as
	aM = b + 32
	if i&64 != 0 {
		goto O
	}
	if i == 0 {
		at = o
		au = n
		goto f
	}
	bb = base.I64_extend_i32_u(i)
	at = o << (uint(bb) % 64)
	au = n<<(uint(bb)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-i))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(aM))) = at
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = au
	aN = b + 16
	if f&64 != 0 {
		goto P
	}
	if f == 0 {
		av = k
		aw = l
		goto g
	}
	bc = base.I64_extend_i32_u(f)
	av = l<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(k)>>(uint(bc)%64))
	aw = int64(uint64(l) >> (uint(bc) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(aN))) = av
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aw
	if f&64 != 0 {
		goto Q
	}
	if f == 0 {
		ax = o
		ay = n
		goto h
	}
	bd = base.I64_extend_i32_u(f)
	ax = n<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(o)>>(uint(bd)%64))
	ay = int64(uint64(n) >> (uint(bd) % 64))
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	az = base.I64_extend_i32_u(base.B2i32(bo|bp != 0)) | (bq | br)
	K = bs | bt
	s = bu
	be = bv
	goto D
N:
	ar = 0
	as = k << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto e
O:
	at = 0
	au = o << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto f
P:
	av = int64(uint64(l) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	aw = 0
	goto g
Q:
	ax = int64(uint64(n) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	ay = 0
	goto h
E:
	aO = base.B2i32(az == bf)
	goto F
G:
	bg = s + 1
	c = bg
	d = aA + base.I64_extend_i32_u(base.B2i32(bg == 0))
	goto a
H:
	c = s
	d = aA
	goto a
}
func Fn24788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aj, f, ak, c, al, w, g, G, H, am, an, ao, ap, aq, ar int32
	var as, l, at, au, e, d, x, I, n, av, aw, J, K, ax, ay, az int32
	var aA, aB, aC, y, L, N, h, z, A, aD, O, aE, aF, aG, P, B int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Q, j, aS, R, aT int32
	var aU, aV, aW, aX, aY, aZ, C, D, S, T, E, a0, a1, a2, a3, U int32
	var k, a4, a5, a6, V, a7, o, s, W, a8, t, u, a9, X, ba, Y int32
	var bb, bc, bd, be, Z, bf, aa, p, i, ab, q, ac, ad, v, ae, af int32
	var ag, F, bg, bh int32
	var ah, ai, bi, bj int64
	_, _, _, _, _, _ = aE, aT, aV, a2, a4, bg
	r = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	ak = m.G0
	c = ak - 448
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r < al {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = 0
	if w|base.B2i32(g == G) == G {
		goto l
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+8)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+10)) = uint8(am)
	if g == H {
		goto m
	}
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+388)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 23198628
	if g <= 256 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	A = c + 128
	m.StepsLeft = b - 1
	Fn17194(m, A, c+24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = b - 1
	aE = Fn21843(m, l0, A, O, O, l6, l5, c+384, l3, l4)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = A
	k = r
o:
	m.StepsLeft = b - 1
	a4 = Fn17192(m, U)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17218(m, c+384, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l6|base.B2i32(l5 == 0) != 0 {
		goto c
	}
	V = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+388)))
	if o < V {
		goto p
	}
	s = o >> 5
q:
	W = s + k
	if W < 254 {
		goto c
	}
	if o&17 != 0 {
		t = V
		goto i
	}
	if o&2 != 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	t = a8
i:
	u = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) < uint32(t+s<<1) {
		goto t
	}
	if W != 254 {
		goto j
	}
	if 253 < k {
		goto c
	}
	X = 253 - k
	if uint32(s) <= uint32(X) {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if o&2 != 0 {
		goto u
	}
	Y = ba
v:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1+Y))))
	if bb == 46 {
		goto c
	}
j:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc | 4
c:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < be {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z&1984 != 0 {
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	if bf != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z | 2048
b:
	m.StepsLeft = b - 1
	bg = Fn17192(m, c+384)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	m.G0 = c + 448
	m.G0 = f + 16
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ | aR
	Q = e - d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d + l
	bi = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bi
	j = c + 60
	m.StepsLeft = b - 1
	Fn17194(m, j, c+16)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = c + 384
	m.StepsLeft = b - 1
	aT = Fn17200(m, R, j)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn17192(m, j)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, l2, l, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	C = c + 44
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d < D {
		goto y
	}
	S = D
z:
	T = 0
	if T <= d {
		goto A
	}
	E = T
B:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = D - E
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + E
	bj = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	m.StepsLeft = b - 1
	Fn17194(m, j, c+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn21843(m, l0, j, 0, Q, l6, l5, R, l3, l4)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = j
	k = d
	goto o
C:
	if l5 == 0 {
		goto g
	}
	if 64 <= g-h {
		goto D
	}
E:
	if l6 != 0 {
		goto g
	}
	P = z - 1
	B = 253
	if base.B2i32(uint32(P) < uint32(B))|base.B2i32(uint32(P) <= uint32(B))&base.B2i32(B < h) != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aH | 4
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aI | aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, l2, l, g)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	m.StepsLeft = b - 1
	l = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, g, g+20, c+128, 256, c+124)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r
	d = r
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = e + w
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = base.I32_extend8_s(I)
	if n < 0 {
		goto d
	}
	if uint32(n-65) <= 25 {
		goto G
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[193]))))
	J = 0
	if au&2 != 0 {
		goto H
	}
	K = J
I:
	if K != 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(n)
	switch I - 45 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		h = d
	}
e:
	z = e + 1
	if z != g {
		e = z
		d = h
		goto F
	}
	goto C
G:
	av = n | 32
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(av)
	h = d
	goto e
H:
	K = base.B2i32(aw < J)
	goto I
K:
	if l6 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = aB | base.B2i32(e == d)
	if 63 < e-d {
		goto L
	}
	L = y
M:
	if l5 != 0 {
		goto N
	}
	N = y
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC | N
	h = e + 1
	goto e
J:
	if d+3 == e {
		goto P
	}
Q:
	if e == d {
		goto R
	}
S:
	if e != g-1 {
		goto T
	}
U:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aA | 16
	h = d
	goto e
P:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if ax == 45 {
		goto d
	}
	goto Q
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ay | 8
	goto S
T:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if az != 46 {
		h = d
		goto e
	}
	goto U
L:
	L = y | 2
	goto M
N:
	N = L
	goto O
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aG | 2
	goto E
y:
	S = d
	goto z
A:
	E = S
	goto B
p:
	s = a7
	goto q
r:
	t = c + 390
	goto i
t:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(a9) <= 127 {
		u = u + 2
		goto s
	}
	goto c
u:
	Y = c + 390
	goto v
w:
	if k <= 0 {
		goto b
	}
	aa = 0
	p = aa
	i = aa
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = i + w
	q = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if q == 46 {
		goto W
	}
	if p == i {
		goto X
	}
	if 32 < q {
		v = p
		goto h
	}
	if base.B2i32(uint32((q-9)&255) < 5)|base.B2i32(27 < q) != 0 {
		ag = 0
		goto Y
	}
	v = p
h:
	ae = 1
	af = i + ae
	if k != af {
		p = v
		i = af
		goto V
	}
	ag = ae
Y:
	F = ag
k:
	if F != 0 {
		goto b
	}
	goto x
W:
	if i <= p {
		goto Z
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab-1))))
	ad = 255
	if base.B2i32(uint32((ac-48)&ad) < 10)|base.B2i32(uint32((ac&-33-65)&ad) <= 25) == 0 {
		F = 0
		goto k
	}
Z:
	v = i + 1
	goto h
X:
	if uint32((q&223-65)&255) < 26 {
		v = i
		goto h
	}
	F = 0
	goto k
}
