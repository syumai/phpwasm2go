package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p10"
	"math"
	"unsafe"
)

func Fn373(m *base.Module, l0 int32) {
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
	n = 8418044
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r&268435524 == 0 {
		goto u
	}
	ao = 8593637
	if e != 0 {
		goto v
	}
	ap = ao
	aq = 11293488
w:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i != 0 {
		goto x
	}
	ar = ao
	as = 11293488
y:
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 8593637
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if k != 0 {
		goto z
	}
	au = at
	av = at
	aw = 11293488
A:
	bg = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ba
	if e != 0 {
		goto B
	}
	ax = 8593637
C:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+104))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bd
	if i != 0 {
		goto D
	}
	ay = 8593637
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
	az = 8593637
G:
	bh = base.B2i32(3 < d)
	if 3 < d {
		goto H
	}
	D = 8593637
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
	aC = 8593637
O:
	if 3 < d {
		goto P
	}
	E = 8593637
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
	aF = 8593637
W:
	if 3 < d {
		goto X
	}
	F = 8593637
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
	aI = 8593637
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	m.StepsLeft = c - 1
	Fn4367(m, 1, 8568558, b+80)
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
	n = 8407547
	goto b
s:
	n = 8496289
	goto b
t:
	n = 8460057
	goto b
u:
	U = 8593637
	if e != 0 {
		goto af
	}
	V = U
	W = 11293488
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h != 0 {
		goto ah
	}
	X = U
	Y = 11293488
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 8593637
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if j != 0 {
		goto aj
	}
	aa = Z
	ab = Z
	ac = 11293488
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aY
	if e != 0 {
		goto al
	}
	ad = 8593637
am:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	*(*int32)(unsafe.Add(a, uint32(b+36))) = a1
	if h != 0 {
		goto an
	}
	ae = 8593637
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
	z = 8593637
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	if e != 0 {
		goto ar
	}
	af = 8593637
as:
	a5 = base.B2i32(3 < d)
	if 3 < d {
		goto at
	}
	A = 8593637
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
	ai = 8593637
aA:
	if 3 < d {
		goto aB
	}
	B = 8593637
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
	al = 8593637
aI:
	if 3 < d {
		goto aJ
	}
	C = 8593637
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
	Fn4367(m, 1, 8568631, b)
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
	ab = 8558608
	ac = a3 + 4
	goto ak
al:
	ad = 8558608
	goto am
an:
	ae = 8558608
	goto ao
ap:
	z = 8432874
	goto aq
ar:
	af = 8566879
	goto as
at:
	A = af
	goto au
av:
	ag = 8580915
	goto aw
ax:
	ah = ag
	goto ay
az:
	ai = 8566879
	goto aA
aB:
	B = ai
	goto aC
aD:
	aj = 8580915
	goto aE
aF:
	ak = aj
	goto aG
aH:
	al = 8566879
	goto aI
aJ:
	C = al
	goto aK
aL:
	am = 8580915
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
	av = 8558608
	aw = bf + 4
	goto A
B:
	ax = 8558608
	goto C
D:
	ay = 8558608
	goto E
F:
	az = 8566879
	goto G
H:
	D = az
	goto I
J:
	aA = 8580915
	goto K
L:
	aB = aA
	goto M
N:
	aC = 8566879
	goto O
P:
	E = aC
	goto Q
R:
	aD = 8580915
	goto S
T:
	aE = aD
	goto U
V:
	aF = 8566879
	goto W
X:
	F = aF
	goto Y
Z:
	aG = 8580915
	goto aa
ab:
	aH = aG
	goto ac
ad:
	aI = 8432874
	goto ae
}
func Fn516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, bw, bx, by, x, bz, ap, J, bA, aq, bB, y, ar, K, L int32
	var as, f, e, s, at, bC, bD, bE, bF, bG, bH, bI, bJ, j, au, p int32
	var bK, av, N, bL, aw, O, bM, ax, P, bN, ay, Q, bO, az, R, bP int32
	var aA, aB, bQ, S, aC, bR, aD, aE, z, bS, T, bT, bU, U, bV, aF int32
	var A, bW, d, V, g, aG, B, t, bX, aH, aI, W, X, aJ, aK, bY int32
	var bZ, aL, C, aM, D, aN, b0, aO, aP, Y, b1, aQ, b2, aR, b3, b4 int32
	var b5, Z, b6, b7, u, b8, b9, ca, cb, h, cc, aS, aa, cd, aT, ce int32
	var aU, cf, cg, ch, ab, ci, cj, v, ck, cl, cm, cn, k, co, aV, ac int32
	var cp, aW, cq, aX, cr, cs, ct, ad, cu, cv, cw, cx, cy, ae, cz, cA int32
	var cB, cC, cD, cE, aY, cF, cG, cH, af, cI, cJ, cK, aZ, cL, i, cM int32
	var q, cN, cO, cP, r, cQ, cR, cS, l, cT, ag, cU, cV, a0, cW, cX int32
	var cY, cZ, c0, E, c1, c2, a1, c3, c4, c5, a2, c6, c7, c8, a3, c9 int32
	var da, db, a4, dc, dd, a5, de, df, a6, ah, dg, a7, dh, a8, di, dj int32
	var dk, ai, dl, a9, ba, dm, F, bb, bc, bd, be, dn, do, w, n, dp int32
	var dq, bf, aj, dr, bg, ds, o, bh, G, dt, bi, bj, ak, al, bk, bl int32
	var du, dv, bm, H, bn, I, bo, dw, am, bp, dx, bq, an, dy, br, dz int32
	var bs, dA, dB, dC, ao, dD, dE, dF, dG, bt, dH, dI, dJ, dK, dL, bu int32
	var dM int64
	_ = cA
	bv = m.G0
	c = bv - 192
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bw != 0 {
		goto A
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	x = l0 + 16
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if ap != J {
		goto B
	}
	y = J
C:
	ar = y + 44
	K = 8470640
	L = 16
	as = 0
	f = 5381
	e = as
	s = as
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = L + s
	if 8 <= uint32(at) {
		goto E
	}
	p = K - s
	switch at - 1 {
	case 0:
		goto F
	case 1:
		az = f
		R = p
		goto g
	case 2:
		goto G
	case 3:
		ax = f
		P = p
		goto h
	case 4:
		goto H
	case 5:
		av = f
		N = p
		goto i
	case 6:
		goto I
	default:
		S = f
	}
J:
	aC = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aD = aC + (bR|S)<<2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == -1 {
		goto L
	}
	z = aE + aC
	bS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bS != S|-2147483648 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if T == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bT != L {
		goto c
	}
	m.StepsLeft = b - 1
	bU = Fn6380(m, T+16, K, L)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		U = z
		goto j
	}
c:
	aD = z + 12
	goto K
k:
	m.G0 = c + 192
	m.StepsLeft = b
	return
A:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	bA = Fn4616(m, ap, J)
	a = m.M
	b = m.StepsLeft
	if bA&1 != 0 {
		goto M
	}
	aq = 11201300
N:
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	y = bB
	goto C
M:
	aq = 11201176
	goto N
O:
	if U != 0 {
		goto P
	}
	aF = 0
Q:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aF
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = x
	V = base.B2i32(bW == 8)
	g = by
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V&1 == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if B != t {
		goto R
	}
	aO = aG
S:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if aP != Y {
		goto T
	}
	aR = Y
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	m.StepsLeft = b - 1
	Z = Fn777(m, aR, b3, b5, 0, c+160)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if b7 == 6 {
		goto V
	}
	m.StepsLeft = b - 1
	ca = Fn4570(m, Z)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	h = ca
n:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if aS != aa {
		goto W
	}
	aU = aa
X:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	ab = Fn777(m, aU, cf, ch, 0, c+160)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if cj == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	cm = Fn4570(m, ab)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	k = cm
o:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(co)+16))
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if aV != ac {
		goto Z
	}
	aX = ac
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	m.StepsLeft = b - 1
	ad = Fn777(m, aX, cr, ct, 0, c+160)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if cv == 4 {
		goto ab
	}
	m.StepsLeft = b - 1
	cx = Fn4559(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ae = cx
ac:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cz
	m.StepsLeft = b - 1
	cA = Fn3105(m, c+96, c+76)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if cC != 6 {
		goto ad
	}
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	if aY != cF {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	cH = Fn6401(m, h+16, 8579260)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	af = Fn4348(m, 0, 8508627, c - -64)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cJ&64 != 0 {
		i = af
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = cK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		i = af
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	i = af
d:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if cM != 6 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+176))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cN == 0 {
		goto q
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cO&64 != 0 {
		l = q
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cP + 1
	l = q
r:
	cT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cT != 0 {
		goto ah
	}
	ag = 8593637
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cW != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	m.StepsLeft = b - 1
	cZ = Fn4348(m, 0, 8525524, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	E = cZ
ak:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if c1&64 != 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
s:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if c4&64 != 0 {
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
t:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if c7&64 != 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
u:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if da&64 != 0 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = db - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
v:
	m.StepsLeft = b - 1
	Fn4547(m, c+176)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	de = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = de | 32
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if a6 != ah {
		goto al
	}
	a8 = ah
am:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, _consts[3]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+104))
	m.StepsLeft = b - 1
	ai = Fn777(m, a8, di, dk, 0, c+160)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if a9 == 10 {
		goto an
	}
	F = ai
	bb = a9
ao:
	bc = bb & 255
	bd = 8
	be = base.B2i32(bc == bd)
	if bc != bd {
		d = F
		V = be
		g = E
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	if do&32 == 0 {
		d = F
		V = be
		g = E
		goto l
	}
	w = E
ap:
	n = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dp != 8 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if bf != aj {
		goto aq
	}
	o = aj
ar:
	if o == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if o != G {
		goto as
	}
	am = bh
at:
	bp = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bp&32 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bp & -33
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if bq != an {
		goto au
	}
	bs = an
av:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+104))
	m.StepsLeft = b - 1
	ao = Fn777(m, bs, dA, dC, 0, c+160)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if dE != 10 {
		n = ao
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = dF + 8
	goto w
E:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	j = 33
	au = 8
	f = bC + (bD+(bE+(bF+(bG+(bH+(bI+(bJ+f*j)*j)*j)*j)*j)*j)*j)*j
	e = e + au
	s = s - au
	goto D
x:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	S = bQ + aA*33
	goto J
g:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aA = bP + az*33
	aB = R + 1
	goto x
y:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	az = bO + ay*33
	R = Q + 1
	goto g
h:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	ay = bN + ax*33
	Q = P + 1
	goto y
z:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	ax = bM + aw*33
	P = O + 1
	goto h
i:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aw = bL + av*33
	O = N + 1
	goto z
I:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	av = bK + f*33
	N = K - s + 1
	goto i
F:
	aA = f
	aB = p
	goto x
G:
	ay = f
	Q = p
	goto y
H:
	aw = f
	O = p
	goto z
j:
	goto O
L:
	U = 0
	goto j
P:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = bV
	goto Q
aw:
	w = g
	goto ap
m:
	goto aw
R:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if bX&1 != 0 {
		goto ax
	}
	aL = B
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = base.B2i32(C == t)
	if C == t {
		D = aM
		goto e
	}
	if C != 0 {
		aL = C
		goto ay
	}
	D = aM
e:
	aN = D
az:
	if aN == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = b0
	goto S
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if aH == 0 {
		goto aA
	}
	aI = aH + 1
	W = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aI - 1
	aJ = 0
	aK = base.B2i32(X != aJ)
	if X == aJ {
		D = aK
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+W)))
	if bZ != t {
		aI = X
		W = W + 4
		goto aB
	}
	D = aK
	goto e
aA:
	aN = 0
	goto az
T:
	m.StepsLeft = b - 1
	b1 = Fn4616(m, aP, Y)
	a = m.M
	b = m.StepsLeft
	if b1&1 != 0 {
		goto aC
	}
	aQ = 11201300
aD:
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = b2
	goto U
aC:
	aQ = 11201176
	goto aD
V:
	u = *(*int32)(unsafe.Add(a, uint32(Z)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if b8&64 != 0 {
		h = u
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
	h = u
	goto n
W:
	m.StepsLeft = b - 1
	cd = Fn4616(m, aS, aa)
	a = m.M
	b = m.StepsLeft
	if cd&1 != 0 {
		goto aE
	}
	aT = 11201300
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = ce
	goto X
aE:
	aT = 11201176
	goto aF
Y:
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ck&64 != 0 {
		k = v
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cl + 1
	k = v
	goto o
Z:
	m.StepsLeft = b - 1
	cp = Fn4616(m, aV, ac)
	a = m.M
	b = m.StepsLeft
	if cp&1 != 0 {
		goto aG
	}
	aW = 11201300
aH:
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cq
	goto aa
aG:
	aW = 11201176
	goto aH
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cw
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4547(m, c+176)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	goto ae
p:
	i = h
	goto d
af:
	cG = *(*int32)(unsafe.Add(a, _consts[13]))
	if aY != cG {
		goto p
	}
	goto ag
q:
	m.StepsLeft = b - 1
	r = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+26)) = uint8(cR)
	dM = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dM
	cS = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(r)+24)) = uint16(cS)
	l = r
	goto r
ah:
	ag = 8578823
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = g
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	m.StepsLeft = b - 1
	cX = Fn4348(m, 0, 8525519, c+32)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	E = cX
	goto ak
al:
	m.StepsLeft = b - 1
	dg = Fn4616(m, a6, ah)
	a = m.M
	b = m.StepsLeft
	if dg&1 != 0 {
		goto aI
	}
	a7 = 11201300
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dh
	goto am
aI:
	a7 = 11201176
	goto aJ
an:
	ba = *(*int32)(unsafe.Add(a, uint32(ai)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	F = ba + 8
	bb = dm
	goto ao
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dG&64 != 0 {
		goto aL
	}
	bt = 262
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bt
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	dI = *(*int32)(unsafe.Add(a, _consts[3]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+120))
	m.StepsLeft = b - 1
	Fn768(m, y, dH, dJ, c+144)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	dL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dL&64 != 0 {
		goto aN
	}
	bu = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bu
	goto k
b:
	goto aK
aq:
	m.StepsLeft = b - 1
	dr = Fn4616(m, bf, aj)
	a = m.M
	b = m.StepsLeft
	if dr&1 != 0 {
		goto aP
	}
	bg = 11201300
aQ:
	ds = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = ds
	goto ar
aP:
	bg = 11201176
	goto aQ
as:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dt&1 != 0 {
		goto aR
	}
	bm = G
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = base.B2i32(H == o)
	if H == o {
		I = bn
		goto f
	}
	if H != 0 {
		bm = H
		goto aS
	}
	I = bn
f:
	bo = I
aT:
	if bo == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	am = dw
	goto at
aR:
	bi = *(*int32)(unsafe.Add(a, uint32(G)+272))
	if bi == 0 {
		goto aU
	}
	bj = bi + 1
	ak = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bj - 1
	bk = 0
	bl = base.B2i32(al != bk)
	if al == bk {
		I = bl
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(G)+288))
	dv = *(*int32)(unsafe.Add(a, uint32(du+ak)))
	if dv != o {
		bj = al
		ak = ak + 4
		goto aV
	}
	I = bl
	goto f
aU:
	bo = 0
	goto aT
au:
	m.StepsLeft = b - 1
	dy = Fn4616(m, bq, an)
	a = m.M
	b = m.StepsLeft
	if dy&1 != 0 {
		goto aW
	}
	br = 11201300
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dz
	goto av
aW:
	br = 11201176
	goto aX
aL:
	bt = 6
	goto aM
aN:
	bu = 6
	goto aO
}
func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ag, b, E, F, s, t, ah, ai, aj, u, ak, G, H, d, e int32
	var I, al, am, an, ao, ap, aq, ar, as, k, at, au, av, aw, ax, l int32
	var J, ay, K, az, aA, aB, aC, aD, f, aE, aF, h, v, aG, aH, L int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, N, O, P, aR, o, aS, aT int32
	var p, n, Q, w, R, S, x, i, aU, g, y, T, aV, aW, z, aX int32
	var U, q, aY, aZ, a0, a1, a2, j, a3, V, a4, W, A, a5, a6, a7 int32
	var a8, X, a9, Y, ba, bb, Z, bc, aa, bd, be, bf, bg, ab, ac, ad int32
	var B, ae, C, af, bh, D, bi, bj, bk int32
	var bl int64
	_, _, _, _, _, _ = ai, al, an, a1, a6, ba
	r = 0
	ag = m.G0
	b = ag - 224
	m.G0 = b
	E = r
	F = -1
	s = r
	t = r
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 1 {
		goto j
	}
	d = s
	e = t
	I = E
k:
	if I == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = d
	*(*int32)(unsafe.Add(a, _consts[17])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	Fn4369(m)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4370(m)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4356(m)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 224
	m.StepsLeft = c
	return h
a:
	bg = int32(m.ExcTag)
	bl = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bg == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	m.StepsLeft = c
	return 0
e:
	if l3 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if aR == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l3
	o = P
p:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	aS = Fn4876(m, o, 4, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = aS
	p = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == o {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 160 <= uint32(Q-w) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	R = 176
	S = Q - n
	if uint32(S) <= uint32(R) {
		goto t
	}
	x = S
u:
	m.StepsLeft = c - 1
	i = Fn4873(m, x)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[18])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + x
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 176
	g = i + 16
v:
	y = 2
	T = p << (uint(y) % 32)
	aV = *(*int32)(unsafe.Add(a, uint32(T+(b+24))))
	base.MemoryCopy(m, g, aV, int32(156))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aW == y {
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 0 {
		goto g
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aY&64 != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(a0+T))) = g
	p = p + 1
	goto q
c:
	N = 1
	O = b + 24
	P = 1
	goto e
y:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aP != 2 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if aQ == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	N = 0
	O = b + 28
	P = 2
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	ah = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(ah)
	ai = 11295584
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	u = b + 32
	*(*int32)(unsafe.Add(a, _consts[17])) = u
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	G = b + 4
	H = 0
	if 0|base.B2i32(G == H) == H {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d = ak
	e = aj
	I = 0
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	goto A
l:
	al = 11294984
	am = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = am | 270436
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, _consts[21])) = l0
	an = 11294933
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ap = 1
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ar&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[23])) = l1
	m.StepsLeft = c - 1
	k = Fn638(m, 2)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(ao)
	m.StepsLeft = c - 1
	Fn4646(m, aq)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = e
	*(*int32)(unsafe.Add(a, _consts[16])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	Fn592(m, l0)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+128))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if J&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	K = ay - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto d
	}
	if J&128 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4827(m, l)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if aA&64 == 0 {
		goto E
	}
F:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+128))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	f = Fn561(m, l2, l4)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+128))
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aG&64 == 0 {
		goto G
	}
H:
	L = *(*int32)(unsafe.Add(a, uint32(h)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	Fn152(m, k)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4827(m, k)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	if aL&64 != 0 {
		goto y
	}
	goto c
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as + 1
	goto C
D:
	m.StepsLeft = c - 1
	Fn6405(m, l)
	a = m.M
	c = m.StepsLeft
	goto d
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aB + 1
	goto F
G:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	goto H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	a1 = Fn4439(m, 11296688, f, b+200)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l3 == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = bc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto b
	}
	if Z&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4827(m, f)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4369(m)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4370(m)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto m
f:
	if N != 0 {
		goto h
	}
	o = 1
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = o
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 160
	g = w
	goto v
t:
	x = R
	goto u
w:
	z = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if z != 0 {
		goto K
	}
L:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = U
	goto x
K:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	j = Fn4455(m, 11296688, l2)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if V != 6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	A = Fn4406(m)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	a6 = Fn4451(m, A, j)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	X = A
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a9&64 != 0 {
		goto O
	}
	Y = 262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	m.StepsLeft = c - 1
	ba = Fn4451(m, X, b+8)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = a8
	goto N
M:
	if V != 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a4&64 != 0 {
		goto R
	}
	W = 262
S:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto b
R:
	W = 6
	goto S
O:
	Y = 6
	goto P
J:
	m.StepsLeft = c - 1
	Fn6405(m, f)
	a = m.M
	c = m.StepsLeft
	goto b
n:
	ab = int32(bl)
	m.G0 = b
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	B = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = b + ac
	C = 0
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if base.B2i32(af == C)|base.B2i32(ae == C) == C {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if D != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	Fn6208(m, B, ad)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if bh == ae {
		goto W
	}
	D = 0
X:
	goto U
W:
	D = af
	goto X
V:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = ad
	F = D
	s = bi
	t = bj
	goto i
}
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, al, p, a1, q, a2, a3, am, a4, an, ao, ap, a5, a6, r, a7 int32
	var s, a8, t, a9, ba, bb, u, aq, bc, bd, d, be, i, v, bf, w int32
	var bg, x, bh, y, bi, bj, bk, z, ar, bl, bm, bn, A, bo, B, bp int32
	var C, bq, br, bs, D, as, bt, bu, c, at, bv, au, E, av, F, bw int32
	var G, bx, by, aw, bz, ax, ay, az, aA, bA, bB, bC, bD, aB, H, bE int32
	var I, bF, J, bG, bH, bI, K, aC, bJ, bK, aD, j, L, aE, N, bL int32
	var O, bM, bN, aF, bO, aG, aH, aI, aJ, bP, bQ, P, bR, Q, bS, R int32
	var bT, bU, bV, S, aK, bW, bX, bY, bZ, T, b0, U, b1, V, b2, b3 int32
	var b4, W, aL, b5, b6, k, X, aM, b7, Y, b8, e, b9, aN, Z, ca int32
	var aa, cb, cc, aO, cd, aP, aQ, aR, ce, cf, cg, ab, aS, ch, ac, ci int32
	var aT, ad, cj, ae, ck, cl, aU, cm, aV, aW, aX, aY, cn, co, cp, cq int32
	var cr, af, aZ, cs, ag, ct, f, g, cu, cv, cw, h, l, n, cx, cy int32
	var ah, cz, ai, cA, aj, cB, cC, cD, ak, a0, cE, cF, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a9, bi, bq, bx, bG, bM, bT, b2, cb, ck, cu, cB
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = al + 2
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(a1) {
		an = o
		ao = al
		ap = p
		goto f
	}
	q = p
g:
	m.StepsLeft = b - 1
	a2 = Fn4905(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = am
	ao = a4
	ap = q
f:
	a5 = 31520
	*(*uint16)(unsafe.Add(a, uint32(an+ao)+16)) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ap
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(a8) {
		u = s
		aq = r
		goto i
	}
	t = s
j:
	m.StepsLeft = b - 1
	a9 = Fn4905(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t
	aq = bb
i:
	bc = 10
	*(*uint8)(unsafe.Add(a, uint32(u+aq+15))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = u
	d = l2 + 1
	m.StepsLeft = b - 1
	Fn601(m, l0, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = 0
	v = l1 + 12
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bf) <= uint32(i) {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if at != 0 {
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&32 != 0 {
		goto o
	}
	aB = au
p:
	if aB&4096 != 0 {
		goto q
	}
r:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto s
	}
	O = j
t:
	m.StepsLeft = b - 1
	bM = Fn4905(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = aF
	aH = O
	aI = bO
u:
	if j != 0 {
		goto v
	}
w:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aH
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bQ != 0 {
		goto x
	}
y:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b9 == 287 {
		goto A
	}
	if e == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = aT + 3
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cj) {
		aV = aT
		aW = e
		aX = ad
		goto C
	}
	ae = ad
D:
	m.StepsLeft = b - 1
	ck = Fn4905(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = cm
	aW = aU
	aX = ae
C:
	aY = aV + aW
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(aY)+18)) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = aX
	m.StepsLeft = b - 1
	Fn600(m, l0, k, l2+2)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn601(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto E
	}
	aZ = 125
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = cs + 1
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(ct) {
		h = ag
		l = af
		n = aZ
		goto c
	}
	f = ag
	g = aZ
b:
	m.StepsLeft = b - 1
	cu = Fn4905(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = f
	l = cw
	n = g
c:
	*(*uint8)(unsafe.Add(a, uint32(h+l+15))) = uint8(n)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = h
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(cy-1) {
		goto F
	}
G:
	i = i + 1
	v = v + 4
	goto k
e:
	q = 2
	goto g
a:
	m.StepsLeft = b
	return
h:
	t = 1
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bh) {
		z = x
		ar = w
		goto I
	}
	y = x
J:
	m.StepsLeft = b - 1
	bi = Fn4905(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	ar = bk
I:
	bl = 10
	*(*uint8)(unsafe.Add(a, uint32(z+ar+15))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = z
	m.StepsLeft = b - 1
	Fn601(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bo + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bp) {
		D = B
		as = A
		goto L
	}
	C = B
M:
	m.StepsLeft = b - 1
	bq = Fn4905(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = C
	as = bs
L:
	bt = 125
	*(*uint8)(unsafe.Add(a, uint32(D+as+15))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = D
	m.StepsLeft = b
	return
H:
	y = 1
	goto J
K:
	C = 1
	goto M
m:
	m.StepsLeft = b - 1
	Fn597(m, l0, at, d, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = av + 6
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bw) {
		ax = av
		ay = E
		az = F
		goto O
	}
	G = F
P:
	m.StepsLeft = b - 1
	bx = Fn4905(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = bz
	ay = aw
	az = G
O:
	aA = ax + ay
	bA = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(aA)+20)) = uint16(bA)
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = az
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bD
	goto p
N:
	G = 6
	goto P
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bE + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(bF) {
		K = I
		aC = H
		goto R
	}
	J = I
S:
	m.StepsLeft = b - 1
	bG = Fn4905(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	aC = bI
R:
	bJ = 38
	*(*uint8)(unsafe.Add(a, uint32(K+aC+15))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = K
	goto r
Q:
	J = 1
	goto S
s:
	aE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aE + j
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(bL) {
		aG = L
		aH = N
		aI = aE
		goto u
	}
	O = N
	goto t
v:
	aJ = 16
	base.MemoryCopy(m, aG+aI+aJ, aD+aJ, j)
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto T
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bR + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(bS) {
		S = Q
		aK = P
		goto U
	}
	R = Q
V:
	m.StepsLeft = b - 1
	bT = Fn4905(m, l0, R, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = R
	aK = bV
U:
	bW = 40
	*(*uint8)(unsafe.Add(a, uint32(S+aK+15))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = S
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn596(m, l0, bY, 0, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = b0 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(b1) {
		W = U
		aL = T
		goto X
	}
	V = U
Y:
	m.StepsLeft = b - 1
	b2 = Fn4905(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V
	aL = b4
X:
	b5 = 41
	*(*uint8)(unsafe.Add(a, uint32(W+aL+15))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = W
	goto y
T:
	R = 1
	goto V
W:
	V = 1
	goto Y
d:
	f = 1
	g = 59
	goto b
z:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto d
	}
	aM = 59
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b8) <= uint32(Y) {
		f = Y
		g = aM
		goto b
	}
	h = Y
	l = X
	n = aM
	goto c
A:
	if e == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = aN + 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ca) {
		aP = aN
		aQ = e
		aR = Z
		goto aa
	}
	aa = Z
ab:
	m.StepsLeft = b - 1
	cb = Fn4905(m, l0, aa, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cd
	aQ = aO
	aR = aa
aa:
	*(*int32)(unsafe.Add(a, uint32(aP+aQ)+16)) = 540949792
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aR
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn596(m, l0, cf, 0, d)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto d
	}
	aS = 59
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ch + 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ci) <= uint32(ac) {
		f = ac
		g = aS
		goto b
	}
	h = ac
	l = ab
	n = aS
	goto c
Z:
	aa = 4
	goto ab
B:
	ae = 3
	goto D
E:
	f = 1
	g = 125
	goto b
F:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 0 {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = cz + 1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(cA) {
		ak = ai
		a0 = ah
		goto ad
	}
	aj = ai
ae:
	m.StepsLeft = b - 1
	cB = Fn4905(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = aj
	a0 = cD
ad:
	cE = 10
	*(*uint8)(unsafe.Add(a, uint32(ak+a0+15))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = ak
	m.StepsLeft = b - 1
	Fn601(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto G
ac:
	aj = 1
	goto ae
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, af, ag, be, e, ah, p, ai, q, bf, r, bg, bh, aj, bi int32
	var ak, al, am, bj, s, an, t, bk, u, bl, bm, ao, bn, ap, aq, ar int32
	var as, bo, bp, bq, v, at, w, br, x, bs, bt, au, bu, av, aw, ax int32
	var bv, ay, y, az, f, z, aA, aB, bw, A, bx, by, g, aC, B, aD int32
	var aE, bz, C, h, D, aF, E, bA, F, bB, bC, aG, bD, aH, aI, aJ int32
	var bE, bF, bG, G, bH, H, bI, I, bJ, bK, bL, aK, J, bM, bN, aL int32
	var K, bO, bP, L, i, d, N, aM, bQ, bR, bS, j, aN, k, aO, bT int32
	var O, aP, P, bU, Q, bV, bW, aQ, bX, aR, aS, aT, bY, bZ, b0, aU int32
	var R, l, aV, aW, b1, S, b2, b3, aX, n, T, aY, aZ, b4, U, o int32
	var V, a0, W, b5, X, b6, b7, a1, b8, a2, a3, a4, b9, Y, a5, Z int32
	var ca, aa, cb, cc, a6, cd, a7, a8, a9, ce, ba, cf, bb, ab, cg, ac int32
	var ch, ad, ci, cj, ck, ae, bc, cl, cm, cn, co, cp int32
	var cq float64
	_, _, _, _, _, _, _, _, _ = bg, bl, bs, bB, bJ, bV, b6, cb, ci
	bd = m.G0
	c = bd - 32
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af == 10 {
		goto c
	}
	e = l1
	ah = af
d:
	switch ah&255 - 2 {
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
	case 6, 7, 8:
		goto k
	case 9:
		goto l
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ai + 4
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bf) {
		ak = p
		al = ai
		am = q
		goto n
	}
	r = q
o:
	m.StepsLeft = b - 1
	bg = Fn4905(m, l0, r, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = bi
	am = r
n:
	*(*int32)(unsafe.Add(a, uint32(ak+al)+16)) = 1819047278
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = am
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	cq = *(*float64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4907(m, l0, cq, -1, 1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn596(m, l0, cn+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(bI) {
		aK = G
		J = H
		goto q
	}
	I = H
r:
	m.StepsLeft = b - 1
	bJ = Fn4905(m, l0, I, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = bL
	J = I
q:
	bM = 91
	*(*uint8)(unsafe.Add(a, uint32(aK+J+15))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = J
	aL = c + 31
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = 1
	i = 0
	d = bP
	N = bO
	aM = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cg + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ac) < uint32(ch) {
		ae = ac
		bc = ab
		goto v
	}
	ad = ac
w:
	m.StepsLeft = b - 1
	ci = Fn4905(m, l0, ad, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = ad
	bc = ck
v:
	cl = 93
	*(*uint8)(unsafe.Add(a, uint32(ae+bc+15))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ae
	goto b
i:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn617(m, l0, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
g:
	ay = c + 31
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y < 0 {
		goto x
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(by)
	g = y
	aC = ay
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aC - 1
	aD = 10
	aE = base.I32_div_u_s(g, aD)
	bz = g - aE*aD | 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bz)
	if 9 < uint32(g) {
		g = aE
		aC = B
		goto y
	}
	C = B
z:
	h = ay - C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto A
	}
	F = h
B:
	m.StepsLeft = b - 1
	bB = Fn4905(m, l0, F, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = F
	aI = aG
	aJ = bD
C:
	if h != 0 {
		goto D
	}
E:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = aH
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = at + 4
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(br) {
		av = v
		aw = at
		ax = w
		goto G
	}
	x = w
H:
	m.StepsLeft = b - 1
	bs = Fn4905(m, l0, x, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = bu
	ax = x
G:
	*(*int32)(unsafe.Add(a, uint32(av+aw)+16)) = 1702195828
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = ax
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = an + 5
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(bk) {
		ap = s
		aq = an
		ar = t
		goto J
	}
	u = t
K:
	m.StepsLeft = b - 1
	bl = Fn4905(m, l0, u, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = ao
	aq = bn
	ar = u
J:
	as = ap + aq
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ar
	goto b
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	e = ag + 8
	ah = be
	goto d
m:
	r = 4
	goto o
a:
	m.StepsLeft = b
	return
I:
	u = 5
	goto K
F:
	x = 4
	goto H
x:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(az)
	f = az - y
	z = c + 30
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 10
	aB = base.I32_div_u_s(f, aA)
	bw = f - aB*aA | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bw)
	A = z - 1
	if 9 < uint32(f) {
		f = aB
		z = A
		goto L
	}
	bx = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bx)
	C = A
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = aF + h
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(bA) {
		aH = E
		aI = D
		aJ = aF
		goto C
	}
	F = E
	goto B
D:
	base.MemoryCopy(m, aI+aJ+16, C, h)
	goto E
p:
	I = 1
	goto r
t:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bQ&4 != 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = bS
	aN = i
	k = bR
	aO = d + 24
N:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bT != 0 {
		goto O
	}
	bb = L
P:
	L = bb
	i = aN
	d = aO
	N = N - 1
	aM = k
	goto s
M:
	j = i
	aN = i + 1
	k = aM
	aO = d + 16
	goto N
O:
	if L&1 == 0 {
		goto Q
	}
R:
	if k != 0 {
		goto S
	}
	if j < 0 {
		goto T
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(b3)
	aX = aL
	n = j
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aX - 1
	aY = 10
	aZ = base.I32_div_u_s(n, aY)
	b4 = n - aZ*aY | 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b4)
	if 9 < uint32(n) {
		aX = T
		n = aZ
		goto U
	}
	U = T
V:
	o = aL - U
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto W
	}
	X = o
X:
	m.StepsLeft = b - 1
	b6 = Fn4905(m, l0, X, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = X
	a3 = b8
	a4 = a1
Y:
	if o != 0 {
		goto Z
	}
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = a2
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = a5 + 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ca) {
		a7 = Y
		a8 = a5
		a9 = Z
		goto ad
	}
	aa = Z
ae:
	m.StepsLeft = b - 1
	cb = Fn4905(m, l0, aa, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = a6
	a8 = cd
	a9 = aa
ad:
	*(*int32)(unsafe.Add(a, uint32(a7+a8)+16)) = 540949792
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = a9
	ba = 0
	m.StepsLeft = b - 1
	Fn615(m, l0, d, ba, l3)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bb = ba
	goto P
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aP + 2
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(bU) {
		aR = O
		aS = P
		aT = aP
		goto ag
	}
	Q = P
ah:
	m.StepsLeft = b - 1
	bV = Fn4905(m, l0, Q, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = aQ
	aS = Q
	aT = bX
ag:
	bY = 8236
	*(*uint16)(unsafe.Add(a, uint32(aR+aT)+16)) = uint16(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aS
	goto R
af:
	Q = 2
	goto ah
S:
	m.StepsLeft = b - 1
	Fn617(m, l0, k)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ab
T:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aU)
	R = c + 30
	l = aU - j
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 10
	aW = base.I32_div_u_s(l, aV)
	b1 = l - aW*aV | 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(b1)
	S = R - 1
	if 9 < uint32(l) {
		R = S
		l = aW
		goto ai
	}
	b2 = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b2)
	U = S
	goto V
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = a0 + o
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(b5) {
		a2 = W
		a3 = a0
		a4 = V
		goto Y
	}
	X = W
	goto X
Z:
	base.MemoryCopy(m, a3+a4+16, U, o)
	goto aa
ac:
	aa = 4
	goto ae
u:
	ad = 1
	goto w
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bM, f, bN, bO, c, d, g, h, ar, as, at, i, au, av, j, k int32
	var aw, ax, ay, l, az, aA, bP, n, o, aB, aC, aD, p, aE, aF, bQ int32
	var bR, bS, q, r, aG, aH, aI, s, aJ, aK, bT, bU, bV, bW, t, u int32
	var aL, aM, aN, v, aO, aP, bX, bY, bZ, b0, b1, w, x, aQ, aR, aS int32
	var y, aT, aU, b2, b3, b4, b5, b6, z, A, aV, aW, aX, B, aY, aZ int32
	var b7, b8, b9, ca, cb, C, D, a0, a1, a2, E, a3, a4, cc, cd, ce int32
	var cf, cg, F, G, a5, a6, a7, H, a8, a9, ch, ci, cj, ck, cl, I int32
	var J, ba, bb, bc, K, bd, be, cm, cn, co, cp, L, N, bf, bg, bh int32
	var O, bi, bj, cq, cr, cs, ct, cu, cv, cw, cx, cy, P, Q, bk, bl int32
	var bm, R, bn, bo, cz, cA, cB, cC, S, T, bp, bq, br, U, bs, bt int32
	var cD, cE, cF, cG, cH, V, W, bu, bv, bw, X, bx, by, cI, cJ, cK int32
	var cL, cM, Y, Z, cN, aa, ab, ac, bz, bA, bB, ad, bC, ae, cO, cP int32
	var af, cQ, ag, ah, ai, bD, bE, bF, aj, bG, ak, cR, cS, cT, cU, al int32
	var cV, am, an, ao, bH, bI, bJ, ap, bK, aq, cW, cX, cY, cZ, c0, c1 int32
	var e, bL, c2, c3, c4, c5, c6, c7 int32
	bM = m.G0
	f = bM - 16
	m.G0 = f
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if bN != 95 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if bO != 95 {
		goto b
	}
	c = l2 + 16
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch d - 5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	}
c:
	Y = *(*int32)(unsafe.Add(b, _consts[3]))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)+100))
	if Z != l2 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = m.G0
	e = c1 - 32
	m.G0 = e
	bL = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if bL&8192 == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c3 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = c3
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c2
	m.StepsLeft = a - 1
	Fn4367(m, l3, 8483492, e+16)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c
	W = 8480407
	bu = 11
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bv == bw {
		goto v
	}
	by = bv - bw
w:
	if by != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn741(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 256)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
p:
	S = c
	T = 8475985
	bp = 13
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bq == br {
		goto y
	}
	bt = bq - br
z:
	if bt != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
A:
	L = c
	N = 8447050
	bf = 11
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bg == bh {
		goto C
	}
	bj = bg - bh
D:
	if bj == 0 {
		goto E
	}
	P = c
	Q = 8476013
	bk = 11
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bl == bm {
		goto G
	}
	bo = bl - bm
H:
	if bo != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
I:
	I = c
	J = 8470657
	ba = 10
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bb == bc {
		goto K
	}
	be = bb - bc
L:
	if be != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
o:
	F = c
	G = 8517853
	a5 = 12
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if a6 == a7 {
		goto N
	}
	a9 = a6 - a7
O:
	if a9 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn741(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
k:
	C = c
	D = 8463508
	a0 = 6
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if a1 == a2 {
		goto Q
	}
	a4 = a1 - a2
R:
	if a4 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
S:
	w = c
	x = 8408146
	aQ = 7
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aR == aS {
		goto U
	}
	aU = aR - aS
V:
	if aU == 0 {
		goto W
	}
	z = c
	A = 8408025
	aV = 7
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aW == aX {
		goto Y
	}
	aZ = aW - aX
Z:
	if aZ != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 12)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
j:
	q = c
	r = 8409131
	aG = 5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aH == aI {
		goto ab
	}
	aK = aH - aI
ac:
	if aK == 0 {
		goto ad
	}
	t = c
	u = 8408511
	aL = 5
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aM == aN {
		goto af
	}
	aP = aM - aN
ag:
	if aP != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
l:
	n = c
	o = 8484978
	aB = 7
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aC == aD {
		goto ai
	}
	aF = aC - aD
aj:
	if aF != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
m:
	j = c
	k = 8409336
	aw = 10
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ax == ay {
		goto al
	}
	aA = ax - ay
am:
	if aA != 0 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
n:
	g = c
	h = 8409324
	ar = 11
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if as == at {
		goto ao
	}
	av = as - at
ap:
	if av != 0 {
		goto A
	}
	goto d
ao:
	i = 1
	au = ar - i
	if au != 0 {
		g = g + i
		h = h + i
		ar = au
		goto an
	}
	av = 0
	goto ap
al:
	l = 1
	az = aw - l
	if az != 0 {
		j = j + l
		k = k + l
		aw = az
		goto ak
	}
	aA = 0
	goto am
a:
	m.StepsLeft = a
	return
ai:
	p = 1
	aE = aB - p
	if aE != 0 {
		n = n + p
		o = o + p
		aB = aE
		goto ah
	}
	aF = 0
	goto aj
ab:
	s = 1
	aJ = aG - s
	if aJ != 0 {
		q = q + s
		r = r + s
		aG = aJ
		goto aa
	}
	aK = 0
	goto ac
ad:
	m.StepsLeft = a - 1
	Fn736(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
af:
	v = 1
	aO = aL - v
	if aO != 0 {
		t = t + v
		u = u + v
		aL = aO
		goto ae
	}
	aP = 0
	goto ag
U:
	y = 1
	aT = aQ - y
	if aT != 0 {
		w = w + y
		x = x + y
		aQ = aT
		goto T
	}
	aU = 0
	goto V
W:
	m.StepsLeft = a - 1
	Fn736(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn740(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
Y:
	B = 1
	aY = aV - B
	if aY != 0 {
		z = z + B
		A = A + B
		aV = aY
		goto X
	}
	aZ = 0
	goto Z
Q:
	E = 1
	a3 = a0 - E
	if a3 != 0 {
		C = C + E
		D = D + E
		a0 = a3
		goto P
	}
	a4 = 0
	goto R
N:
	H = 1
	a8 = a5 - H
	if a8 != 0 {
		F = F + H
		G = G + H
		a5 = a8
		goto M
	}
	a9 = 0
	goto O
K:
	K = 1
	bd = ba - K
	if bd != 0 {
		I = I + K
		J = J + K
		ba = bd
		goto J
	}
	be = 0
	goto L
C:
	O = 1
	bi = bf - O
	if bi != 0 {
		L = L + O
		N = N + O
		bf = bi
		goto B
	}
	bj = 0
	goto D
E:
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 130)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if cu&32 == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(cv-12))))
	if cw&2 == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = cx
	m.StepsLeft = a - 1
	Fn4365(m, 8192, 8512192, f)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
G:
	R = 1
	bn = bk - R
	if bn != 0 {
		P = P + R
		Q = Q + R
		bk = bn
		goto F
	}
	bo = 0
	goto H
y:
	U = 1
	bs = bp - U
	if bs != 0 {
		S = S + U
		T = T + U
		bp = bs
		goto x
	}
	bt = 0
	goto z
v:
	X = 1
	bx = bu - X
	if bx != 0 {
		V = V + X
		W = W + X
		bu = bx
		goto u
	}
	by = 0
	goto w
e:
	af = *(*int32)(unsafe.Add(b, uint32(Y)+268))
	if af != l2 {
		goto aq
	}
ar:
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
q:
	cN = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if d != cN {
		goto e
	}
	aa = 0
	if d == aa {
		ae = aa
		goto f
	}
	ab = c
	ac = Z + 16
	bz = d
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bA == bB {
		goto at
	}
	ae = bA - bB
f:
	if ae != 0 {
		goto e
	}
	goto r
at:
	ad = 1
	bC = bz - ad
	if bC != 0 {
		ab = ab + ad
		ac = ac + ad
		bz = bC
		goto as
	}
	ae = aa
	goto f
g:
	al = *(*int32)(unsafe.Add(b, uint32(Y)+272))
	if l2 != al {
		goto au
	}
av:
	m.StepsLeft = a - 1
	Fn736(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn737(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn738(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
aq:
	cQ = *(*int32)(unsafe.Add(b, uint32(af)+12))
	if d != cQ {
		goto g
	}
	ag = 0
	if d == ag {
		ak = ag
		goto h
	}
	ah = c
	ai = af + 16
	bD = d
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if bE == bF {
		goto ax
	}
	ak = bE - bF
h:
	if ak != 0 {
		goto g
	}
	goto ar
ax:
	aj = 1
	bG = bD - aj
	if bG != 0 {
		ah = ah + aj
		ai = ai + aj
		bD = bG
		goto aw
	}
	ak = ag
	goto h
au:
	cV = *(*int32)(unsafe.Add(b, uint32(al)+12))
	if d != cV {
		goto b
	}
	am = 0
	if d == am {
		aq = am
		goto i
	}
	an = c
	ao = al + 16
	bH = d
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if bI == bJ {
		goto az
	}
	aq = bI - bJ
i:
	if aq != 0 {
		goto b
	}
	goto av
az:
	ap = 1
	bK = bH - ap
	if bK != 0 {
		an = an + ap
		ao = ao + ap
		bH = bK
		goto ay
	}
	aq = am
	goto i
aA:
	c5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c6 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = c6
	*(*int32)(unsafe.Add(b, uint32(e))) = c5
	m.StepsLeft = a - 1
	Fn4367(m, l3, 8522792, e)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if bL&536870912 != 0 {
		goto aA
	}
	m.G0 = e + 32
	goto b
}
func Fn825(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, c, y, z, V, t, W, X, A, B, Y, u, Z, v, aa int32
	var ab, C, ac, ad, D, E, F, G, H, I, J, ae, d, af, w, e int32
	var ag, ah, f, ai, aj, ak, al, g, am, an, h, ao, ap, i, aq, ar int32
	var j, as, at, k, au, av, aw, K, ax, l, ay, az, aA, L, N, aB int32
	var aC, aD, aE, n, aF, aG, O, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, P, aV, aW, aX, aY, aZ, p, a0, a1, Q int32
	var a2, a3, a4, a5, a6, q, a7, a8, R, a9, ba, bb, bc, bd, r, be int32
	var bf, S, bg, bh, bi, bj, bk, s, bl, bm, T, bn, bo, bp, bq, br int32
	var bs int32
	_, _, _, _, _, _, _, _ = aD, aK, aR, aY, a5, bc, bj, bq
	x = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto g
	}
	t = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto h
	}
	A = 1
	m.StepsLeft = b - 1
	B = Fn678(m, t, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if B != 0 {
		u = B
		goto d
	}
	G = 9
	H = t
	I = A
	J = 4
i:
	m.StepsLeft = b - 1
	Fn661(m, G, I, 0, J, H)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	d = Fn822(m, u+16, Z, c+7)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if d == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= w {
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto n
	}
o:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aM == 1 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o != 0 {
		goto r
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q != 0 {
		goto v
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		goto x
	}
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bl&64 != 0 {
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bm + 1
	T = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+164))
	m.StepsLeft = b - 1
	bq = Fn4439(m, bn, bp, c+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn820(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto e
f:
	G = D
	H = E
	I = F
	J = 0
	goto i
g:
	z = 1
	m.StepsLeft = b - 1
	Fn660(m, z, 2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		D = z
		E = x
		F = x
		goto f
	}
b:
	m.StepsLeft = b
	return
d:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if y == 1 {
		goto c
	}
	v = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto B
	}
	C = 2
	m.StepsLeft = b - 1
	ac = Fn685(m, v, c+28, C)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto c
	}
	D = 9
	E = v
	F = C
	goto f
h:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X
	goto d
B:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
k:
	switch w {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn668(m, 2, 8457913, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
J:
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if au&64 != 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
I:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aq&64 != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
G:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 != 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
F:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if am&64 != 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if ak != 1 {
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto a
D:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
C:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ay&64 == 0 {
		goto Q
	}
	L = K
	N = 6
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	m.StepsLeft = b - 1
	aD = Fn4439(m, L, aC, c+8)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto m
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = aA
	N = 262
	goto R
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aF&64 != 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aG + 1
	O = 262
T:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+132))
	m.StepsLeft = b - 1
	aK = Fn4439(m, aH, aJ, c+8)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto o
S:
	O = 6
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+136))
	m.StepsLeft = b - 1
	aR = Fn4439(m, aO, aQ, c+8)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aT&64 != 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	P = 262
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	m.StepsLeft = b - 1
	aY = Fn4439(m, aV, aX, c+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto s
U:
	P = 6
	goto V
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a0&64 != 0 {
		goto W
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1 + 1
	Q = 262
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+148))
	m.StepsLeft = b - 1
	a5 = Fn4439(m, a2, a4, c+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto u
W:
	Q = 6
	goto X
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a7&64 != 0 {
		goto Y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a8 + 1
	R = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+156))
	m.StepsLeft = b - 1
	bc = Fn4439(m, a9, bb, c+8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto w
Y:
	R = 6
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if be&64 != 0 {
		goto aa
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
	S = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	m.StepsLeft = b - 1
	bj = Fn4439(m, bg, bi, c+8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto y
aa:
	S = 6
	goto ab
z:
	T = 6
	goto A
}
func Fn852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bJ, c, U, aq, ar, bK, as, at, au, bL, av, bM, aw, bN, ax, bO int32
	var bP, ay, bQ, az, bR, bS, i, d, bT, G, bU, H, bV, aA, I, bW int32
	var V, j, aB, aC, aD, aE, W, aF, aG, aH, X, aI, aJ, bX, q, k int32
	var r, bY, aK, aL, bZ, s, b0, b1, b2, b3, aM, b4, e, b5, J, b6 int32
	var K, b7, aN, L, b8, Y, l, aO, aP, aQ, aR, Z, aS, aT, aU, aa int32
	var aV, aW, b9, t, n, u, ca, aX, aY, cb, v, cc, cd, ce, cf, aZ int32
	var cg, f, ch, N, ci, O, cj, a0, P, ck, ab, o, a1, a2, a3, a4 int32
	var ac, a5, a6, a7, ad, a8, a9, cl, w, p, x, cm, ba, bb, cn, y int32
	var co, cp, cq, cr, bc, cs, ct, g, bd, cu, cv, cw, z, cx, cy, be int32
	var cz, A, cA, cB, cC, cD, bf, cE, ae, cF, B, cG, cH, cI, cJ, bg int32
	var cK, cL, cM, cN, C, af, bh, cO, bi, ag, bj, Q, R, cP, bk, cQ int32
	var cR, bl, ah, bm, ai, D, cS, bn, cT, bo, cU, cV, E, aj, bp, cW int32
	var bq, ak, br, S, T, cX, bs, cY, cZ, bt, al, bu, am, F, c0, bv int32
	var c1, an, bw, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, bx, di, by, dj, dk, bz, dl, dm, dn, do, dp, dq, bA int32
	var dr int32
	var bB, ds, bC, ao, h, bD, ap, bE float64
	var bF, bG, bH, bI, dt, du int64
	_, _, _, _, _, _ = cx, cM, cU, c6, db, dp
	bJ = m.G0
	c = bJ - 16
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if U == 0 {
		goto l
	}
	aq = 83
	m.StepsLeft = b - 1
	ar = Fn6385(m, U, aq)
	a = m.M
	b = m.StepsLeft
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bK == aq {
		goto z
	}
	as = 0
A:
	if as == 0 {
		goto B
	}
C:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bM == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn4546(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	ay = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 775
	*(*int32)(unsafe.Add(a, _consts[32])) = ay
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	if az != 0 {
		goto D
	}
	i = ay
E:
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	if d == 0 {
		goto i
	}
	if d&3 == 0 {
		j = d
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bT == 0 {
		goto F
	}
	G = d + 1
	if G&3 == 0 {
		j = G
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bU == 0 {
		q = G
		goto d
	}
	H = d + 2
	if H&3 == 0 {
		j = H
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bV == 0 {
		q = H
		goto d
	}
	aA = 3
	I = d + aA
	if I&aA == 0 {
		j = I
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bW == 0 {
		q = I
		goto d
	}
	V = d + 4
	if V&3 != 0 {
		q = V
		goto d
	}
	j = V
c:
	aB = j - 5
	aC = j - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 4
	aE = aB + aD
	W = aC + aD
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = W
		goto G
	}
	aH = aE
	X = W
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	aJ = aH + aI
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bX != 0 {
		aH = aJ
		X = X + aI
		goto H
	}
	q = aJ
d:
	k = q - d
I:
	m.StepsLeft = b - 1
	r = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aK = r + 16
	if k != 0 {
		goto J
	}
K:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aK))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	bZ = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	s = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, 8534082, 13, aL)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4438(m, i, s, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if b2&64 != 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
i:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e == 0 {
		goto j
	}
	if e&3 == 0 {
		l = e
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b5 == 0 {
		goto L
	}
	J = e + 1
	if J&3 == 0 {
		l = J
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b6 == 0 {
		t = J
		goto f
	}
	K = e + 2
	if K&3 == 0 {
		l = K
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b7 == 0 {
		t = K
		goto f
	}
	aN = 3
	L = e + aN
	if L&aN == 0 {
		l = L
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b8 == 0 {
		t = L
		goto f
	}
	Y = e + 4
	if Y&3 != 0 {
		t = Y
		goto f
	}
	l = Y
e:
	aO = l - 5
	aP = l - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	aR = aO + aQ
	Z = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = Z
		goto M
	}
	aU = aR
	aa = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if b9 != 0 {
		aU = aW
		aa = aa + aV
		goto N
	}
	t = aW
f:
	n = t - e
O:
	m.StepsLeft = b - 1
	u = Fn4873(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	aX = u + 16
	if n != 0 {
		goto P
	}
Q:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(n+aX))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	cb = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	v = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, 8523609, 11, aY)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4438(m, i, v, c)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ce&64 != 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	aZ = cf - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	if f == 0 {
		goto k
	}
	if f&3 == 0 {
		o = f
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ch == 0 {
		goto R
	}
	N = f + 1
	if N&3 == 0 {
		o = N
		goto g
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ci == 0 {
		w = N
		goto h
	}
	O = f + 2
	if O&3 == 0 {
		o = O
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cj == 0 {
		w = O
		goto h
	}
	a0 = 3
	P = f + a0
	if P&a0 == 0 {
		o = P
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ck == 0 {
		w = P
		goto h
	}
	ab = f + 4
	if ab&3 != 0 {
		w = ab
		goto h
	}
	o = ab
g:
	a1 = o - 5
	a2 = o - 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	a4 = a1 + a3
	ac = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a6 = -2139062144
	if (16843008-a5|a5)&a6 == a6 {
		a1 = a4
		a2 = ac
		goto S
	}
	a7 = a4
	ad = ac
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	a9 = a7 + a8
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cl != 0 {
		a7 = a9
		ad = ad + a8
		goto T
	}
	w = a9
h:
	p = w - f
U:
	m.StepsLeft = b - 1
	x = Fn4873(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	ba = x + 16
	if p != 0 {
		goto V
	}
W:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ba))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	cn = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	y = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, 8524033, 15, bb)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4438(m, i, y, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cq&64 != 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = cr - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, y)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
k:
	ct = m.G0
	g = ct - 16
	m.G0 = g
	bB = *(*float64)(unsafe.Add(a, _consts[39]))
	if base.F64_ne(bB, float64(0)) != 0 {
		ao = bB
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	if bd == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	cu = m.T0[bd].(func(*base.Module, int32) int32)(m, 11203592)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto o
	}
	ds = *(*float64)(unsafe.Add(a, _consts[39]))
	ao = ds
n:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = ao
	be = 0
	cz = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	A = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, 8525439, 18, be)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4438(m, i, A, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cC&64 != 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = cD - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, A)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
p:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		ae = be
		goto q
	}
	if base.F64_lt(h, float64(-2.147483648e+09))|base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto X
	}
	ae = base.I32_trunc_sat_f64_s(h)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	cF = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	B = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, 8540092, 12, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4438(m, i, B, c)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cI&64 != 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bg = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, B)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
r:
	cL = *(*int32)(unsafe.Add(a, _consts[41]))
	if cL != 0 {
		goto Y
	}
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if dd != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8475391, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	Fn848(m, df, 11299096)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
b:
	dn = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn856(m, dn)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dp = Fn4437(m, 11295496, l0, 11299096)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[32]))
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dr + 1
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
l:
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dh == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, _consts[32]))
	di = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = di - 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn4546(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	bz = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 775
	*(*int32)(unsafe.Add(a, _consts[32])) = bz
	m.StepsLeft = b - 1
	Fn4417(m, bz)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
z:
	as = ar
	goto A
B:
	at = 115
	m.StepsLeft = b - 1
	au = Fn6385(m, U, at)
	a = m.M
	b = m.StepsLeft
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bL == at {
		goto Z
	}
	av = 0
aa:
	if av == 0 {
		goto l
	}
	goto C
Z:
	av = au
	goto aa
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, 11299096)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[32]))
	i = bS
	goto E
F:
	k = 0
	goto I
J:
	base.MemoryCopy(m, aK, d, k)
	goto K
L:
	n = 0
	goto O
P:
	base.MemoryCopy(m, aX, e, n)
	goto Q
R:
	p = 0
	goto U
V:
	base.MemoryCopy(m, ba, f, p)
	goto W
o:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(g))) = bF
	cw = m.G0
	z = cw - 16
	m.G0 = z
	if g != 0 {
		goto ab
	}
ac:
	m.G0 = z + 16
	dt = *(*int64)(unsafe.Add(a, uint32(g)+8))
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	bC = base.F64_add(base.F64_div(base.F64_convert_i64_s(dt), float64(1e+06)), base.F64_convert_i64_s(du))
	*(*float64)(unsafe.Add(a, _consts[39])) = bC
	ao = bC
	goto n
ab:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	m.StepsLeft = b - 1
	cx = Fn6234(m, 0, 1000, z+8)
	a = m.M
	b = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(z)+8))
	bH = 1000000000
	bI = base.I64_div_u_s(bG, bH)
	*(*int64)(unsafe.Add(a, uint32(g))) = bI
	cy = base.I32_div_u_s(base.I32_wrap_i64(bG-bI*bH), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(cy)
	goto ac
X:
	bD = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bD)), h)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto ad
	}
	bE = ap
ae:
	ae = base.I32_trunc_sat_f64_u(bE)
	goto q
ad:
	bE = base.F64_add(base.F64_ceil(ap), bD)
	goto ae
Y:
	cM = 11295496
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(cN)+204))
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cO = *(*int32)(unsafe.Add(a, _consts[45]))
	bi = *(*int32)(unsafe.Add(a, uint32(af+(bh|cO)<<2)))
	if bi == -1 {
		goto t
	}
	ag = bi + af
	bj = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if bj == C {
		ai = ag
		goto u
	}
	Q = ag
	R = bj
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if base.B2i32(R == 0)|base.B2i32(cP != bh) != 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bk != cQ {
		goto v
	}
	m.StepsLeft = b - 1
	cR = Fn6380(m, R+16, C+16, bk)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		ai = Q
		goto u
	}
v:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bl == -1 {
		goto t
	}
	ah = bl + af
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bm != C {
		Q = ah
		R = bm
		goto af
	}
	ai = ah
u:
	D = ai
ag:
	if D == 0 {
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cS == 12 {
		goto ah
	}
	bo = D
ai:
	cU = 11295496
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(cV)+200))
	aj = *(*int32)(unsafe.Add(a, _consts[44]))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cW = *(*int32)(unsafe.Add(a, _consts[45]))
	bq = *(*int32)(unsafe.Add(a, uint32(aj+(bp|cW)<<2)))
	if bq == -1 {
		goto w
	}
	ak = bq + aj
	br = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if br == E {
		am = ak
		goto x
	}
	S = ak
	T = br
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if base.B2i32(T == 0)|base.B2i32(cX != bp) != 0 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bs != cY {
		goto y
	}
	m.StepsLeft = b - 1
	cZ = Fn6380(m, T+16, E+16, bs)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		am = S
		goto x
	}
y:
	bt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bt == -1 {
		goto w
	}
	al = bt + aj
	bu = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bu != E {
		S = al
		T = bu
		goto aj
	}
	am = al
x:
	F = am
ak:
	if F == 0 {
		goto b
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if c0 == 12 {
		goto al
	}
	an = F
am:
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c2 + 1
	c3 = *(*int32)(unsafe.Add(a, _consts[32]))
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+200))
	m.StepsLeft = b - 1
	c6 = Fn4437(m, c3, c5, an)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[32]))
	c9 = *(*int32)(unsafe.Add(a, _consts[3]))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+204))
	m.StepsLeft = b - 1
	db = Fn4437(m, c8, da, bo)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
t:
	D = 0
	goto ag
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if cT == 0 {
		goto b
	}
	bo = bn
	goto ai
w:
	F = 0
	goto ak
al:
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+8)))
	if c1 == 0 {
		goto b
	}
	an = bv
	goto am
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, N, b, O, P, Q, v, R, S, T, i, U, V, W, e, w int32
	var X, j, x, f, k, g, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, y, aA, aB, aC, aD, aE, z, aF, aG, aH, A, aI, aJ, aK int32
	var aL, aM, aN, d, l, B, n, aO, o, aP, aQ, C, aR, p, D, E int32
	var aS, q, aT, r, aU, aV, aW, s, F, t, G, H, I, J, aX, aY int32
	var K, aZ, a0, h, a1, L int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	_, _ = aP, aU
	u = 0
	N = m.G0
	b = N - 352
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 292
	if P == 8 {
		goto g
	}
	v = u
h:
	m.StepsLeft = c - 1
	R = Fn699(m, O, v, 8428691, b+272)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if U == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(i-16)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+292))
	X = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	if w != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	h = a0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a1&64 != 0 {
		goto k
	}
	L = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
d:
	m.G0 = b + 352
	m.StepsLeft = c
	return
g:
	v = l0 + 16
	goto h
a:
	m.StepsLeft = c
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = c - 1
	Fn1116(m, V)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
j:
	j = w
	x = 0
	f = u
	k = X
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
p:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aZ
	goto e
n:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		goto q
	}
	if g == 37 {
		H = f
		I = 1
		goto r
	}
	if f == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = aS + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(q) < uint32(aT) {
		s = q
		F = f
		goto t
	}
	r = q
u:
	m.StepsLeft = c - 1
	aU = Fn4905(m, b+344, r, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	s = r
	F = aW
t:
	*(*uint8)(unsafe.Add(a, uint32(s+F+15))) = uint8(g)
	t = s
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = t
	H = G
	I = 0
r:
	J = 1
	j = j - J
	x = I
	f = H
	k = k + J
	goto m
q:
	switch g - 97 {
	case 0:
		goto v
	case 1, 2, 4, 6, 9, 10, 11, 13, 14, 15, 16:
		goto c
	case 3:
		goto w
	case 5:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 12:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	default:
	}
	switch g - 68 {
	case 0:
		goto D
	case 1, 3, 6, 7, 8, 10, 11, 12, 13:
		goto c
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 9:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	default:
	}
	if g == 37 {
		goto K
	}
	if g != 121 {
		goto L
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(a3)
	m.StepsLeft = c - 1
	aa = Fn862(m, b+304, 33, 8517285, b+16)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if l != 0 {
		goto M
	}
	o = d
N:
	m.StepsLeft = c - 1
	aP = Fn4905(m, b+344, o, 0)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = o
	D = C
	E = aR
O:
	if d == 0 {
		t = p
		goto f
	}
	base.MemoryCopy(m, D+E+16, b+304, d)
	t = p
	goto f
c:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(g)
	aN = 37
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(aN)
	d = 2
	goto b
K:
	m.StepsLeft = c - 1
	aK = Fn862(m, b+304, 33, 8574324, 0)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
I:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aH != 0 {
		goto P
	}
	A = 43
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = A
	m.StepsLeft = c - 1
	aI = Fn862(m, b+304, 33, 8519165, b+256)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto b
B:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aE != 0 {
		goto R
	}
	z = 8593637
S:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	m.StepsLeft = c - 1
	aF = Fn862(m, b+304, 33, 8432873, b+240)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if y != -9999999 {
		goto T
	}
	m.StepsLeft = c - 1
	aC = Fn862(m, b+304, 33, 8569417, 0)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto b
x:
	bf = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(bf)
	m.StepsLeft = c - 1
	ay = Fn862(m, b+304, 33, 8517285, b+208)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto b
E:
	be = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(be)
	m.StepsLeft = c - 1
	aw = Fn862(m, b+304, 33, 8515929, b+192)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
	goto b
C:
	bd = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(bd)
	m.StepsLeft = c - 1
	au = Fn862(m, b+304, 33, 8517285, b+176)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
J:
	bc = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(bc)
	m.StepsLeft = c - 1
	as = Fn862(m, b+304, 33, 8516073, b+160)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	goto b
z:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(bb)
	m.StepsLeft = c - 1
	aq = Fn862(m, b+304, 33, 8517285, b+144)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
G:
	ba = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(ba)
	m.StepsLeft = c - 1
	ao = Fn862(m, b+304, 33, 8516073, b+128)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto b
y:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(a9)
	m.StepsLeft = c - 1
	am = Fn862(m, b+304, 33, 8517285, b+112)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
F:
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(a8)
	m.StepsLeft = c - 1
	ak = Fn862(m, b+304, 33, 8516073, b+96)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
w:
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(a7)
	m.StepsLeft = c - 1
	ai = Fn862(m, b+304, 33, 8517285, b+80)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	goto b
D:
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(a6)
	m.StepsLeft = c - 1
	ag = Fn862(m, b+304, 33, 8516073, b - -64)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = ag
	goto b
A:
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a5)
	m.StepsLeft = c - 1
	ae = Fn862(m, b+304, 33, 8517285, b+48)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	goto b
H:
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(a4)
	m.StepsLeft = c - 1
	ac = Fn862(m, b+304, 33, 8516073, b+32)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
L:
	if g != 89 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(a2)
	m.StepsLeft = c - 1
	Y = Fn862(m, b+304, 33, 8516073, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	m.StepsLeft = c - 1
	aA = Fn862(m, b+304, 33, 8517285, b+224)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
R:
	z = 8566904
	goto S
P:
	A = 45
	goto Q
M:
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = B + d
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(n) < uint32(aO) {
		p = n
		D = l
		E = B
		goto O
	}
	o = n
	goto N
s:
	r = 1
	goto u
o:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aX)+16)) = uint8(aY)
	K = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if K != 0 {
		h = K
		goto e
	}
	goto p
k:
	L = 6
	goto l
}
func Fn1388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, bH, c, bI, G, bJ, H, bK, aA, I, bL, af, h, aB, aC, aD int32
	var aE, ag, aF, aG, aH, ah, aI, aJ, bM, t, aK, J, ai, K, aL, bN int32
	var bO, bP, bQ, bR, aM, bS, aN, bT, bU, bV, g, aj, bW, d, aO, i int32
	var aP, L, aQ, aR, bX, f, N, bY, bZ, b0, b1, u, v, aS, aT, b2 int32
	var w, x, aU, b3, b4, O, b5, P, b6, aV, Q, b7, ak, j, aW, aX int32
	var aY, aZ, al, a0, a1, a2, am, a3, a4, b8, y, k, a5, b9, z, an int32
	var R, ca, cb, a6, a7, cc, cd, a8, l, ce, cf, cg, S, ch, T, ci int32
	var U, cj, ao, n, a9, ba, bb, bc, ap, bd, be, bf, aq, bg, bh, ck int32
	var A, o, B, cl, bi, cm, cn, V, co, bj, bk, ar, as, cp, cq, bl int32
	var C, p, bm, bn, W, at, bo, bp, au, bq, br, bs, cr, bt, bu, X int32
	var av, Y, bv, Z, cs, ct, aw, aa, cu, cv, ab, cw, cx, cy, bw, q int32
	var cz, cA, cB, ac, cC, ad, cD, ae, cE, ax, r, bx, by, bz, bA, ay int32
	var bB, bC, bD, az, bE, bF, cF, D, s, E, cG, bG, cH, cI, cJ, e int32
	F = 0
	bH = m.G0
	c = bH - 4256
	m.G0 = c
	if l0 == F {
		e = F
		goto a
	}
	if l0&3 == 0 {
		h = l0
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bI == 0 {
		goto u
	}
	G = l0 + 1
	if G&3 == 0 {
		h = G
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bJ == 0 {
		t = G
		goto e
	}
	H = l0 + 2
	if H&3 == 0 {
		h = H
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bK == 0 {
		t = H
		goto e
	}
	aA = 3
	I = l0 + aA
	if I&aA == 0 {
		h = I
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bL == 0 {
		t = I
		goto e
	}
	af = l0 + 4
	if af&3 != 0 {
		t = af
		goto e
	}
	h = af
d:
	aB = h - 5
	aC = h - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 4
	aE = aB + aD
	ag = aC + aD
	aF = *(*int32)(unsafe.Add(b, uint32(ag)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = ag
		goto v
	}
	aH = aE
	ah = ag
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = 1
	aJ = aH + aI
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bM != 0 {
		aH = aJ
		ah = ah + aI
		goto w
	}
	t = aJ
e:
	aK = t - l0
x:
	if aK != l1 {
		e = F
		goto a
	}
	J = F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = l0 + J
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if base.B2i32(uint32(K-48) < 10)|base.B2i32(uint32(K|32-97) < 26) == 0 {
		goto z
	}
A:
	J = J + 1
	goto y
a:
	m.G0 = c + 4256
	m.StepsLeft = a
	return e
u:
	aK = 0
	goto x
B:
	if base.B2i32(K != 58)|base.B2i32(J < 2) != 0 {
		goto n
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(ai+1))))
	if bN != 47 {
		goto n
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ai+2))))
	if bO != 47 {
		goto n
	}
	m.StepsLeft = a - 1
	bP = Fn3058(m, l0, c+156, 128)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 11198096 {
		goto q
	}
	bR = *(*int32)(unsafe.Add(b, uint32(c)+156))
	m.StepsLeft = a - 1
	aM = Fn1389(m, bR)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if aM != 0 {
		e = aM
		goto a
	}
q:
	e = 0
	goto a
z:
	aL = K - 43
	if base.B2i32(3 < uint32(aL))|base.B2i32(aL == 1) != 0 {
		goto B
	}
	goto A
n:
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aN != 46 {
		goto r
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	switch bT - 46 {
	case 0:
		goto C
	case 1:
		goto f
	default:
	}
r:
	if base.B2i32(l2 == 0)|base.B2i32(aN == 47) != 0 {
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if bV == 0 {
		goto f
	}
	g = l1 + 1
	aj = 4094
	bW = base.B2i32(uint32(aj) < uint32(l1))
	d = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto o
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aO == 0 {
		goto o
	}
	i = 0
	aP = aO
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = aP & 255
	if base.B2i32(uint32(L-48) < 10)|base.B2i32(uint32(L|32-97) < 26) == 0 {
		goto E
	}
F:
	aR = 1
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(d+i+aR))))
	i = i + aR
	aP = bX
	goto D
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	cI = Fn1389(m, l0)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	e = cI
	goto a
C:
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if bU == 47 {
		goto f
	}
	goto r
G:
	V = 0
	co = *(*int32)(unsafe.Add(b, _consts[47]))
	if base.B2i32(co != V) == 0 {
		e = V
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, _consts[48]))
	if bj != 0 {
		goto H
	}
	bk = 11295648
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = *(*int32)(unsafe.Add(b, uint32(bk)))
	if ar == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(b, uint32(ar)+12))
	if as != 0 {
		goto K
	}
L:
	bk = ar + 32
	goto I
o:
	goto G
M:
	f = d + i
	N = 1
	if base.B2i32(L != 58)|base.B2i32(i < 2) != 0 {
		u = f
		v = N
		goto g
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	if bY != 47 {
		u = f
		v = N
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(f+2))))
	if bZ != 47 {
		u = f
		v = N
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	if base.B2i32(b0 != 46)|base.B2i32(i != 2) == 0 {
		goto N
	}
O:
	u = f + 3
	v = 0
g:
	aS = 58
	m.StepsLeft = a - 1
	aT = Fn6385(m, u, aS)
	b = m.M
	a = m.StepsLeft
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if b2 == aS {
		goto P
	}
	w = 0
Q:
	if w != 0 {
		goto R
	}
	if d&3 == 0 {
		j = d
		goto h
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b4 == 0 {
		goto S
	}
	O = d + 1
	if O&3 == 0 {
		j = O
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if b5 == 0 {
		y = O
		goto i
	}
	P = d + 2
	if P&3 == 0 {
		j = P
		goto h
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b6 == 0 {
		y = P
		goto i
	}
	aV = 3
	Q = d + aV
	if Q&aV == 0 {
		j = Q
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if b7 == 0 {
		y = Q
		goto i
	}
	ak = d + 4
	if ak&3 != 0 {
		y = ak
		goto i
	}
	j = ak
h:
	aW = j - 5
	aX = j - 4
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = 4
	aZ = aW + aY
	al = aX + aY
	a0 = *(*int32)(unsafe.Add(b, uint32(al)))
	a1 = -2139062144
	if (16843008-a0|a0)&a1 == a1 {
		aW = aZ
		aX = al
		goto T
	}
	a2 = aZ
	am = al
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = 1
	a4 = a2 + a3
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if b8 != 0 {
		a2 = a4
		am = am + a3
		goto U
	}
	y = a4
i:
	k = y - d
V:
	if bW|base.B2i32(4096 < uint32(k))|base.B2i32(4094 < uint32(k+g)) != 0 {
		goto o
	}
	if k != 0 {
		goto W
	}
X:
	a5 = c + 160 + k
	b9 = 47
	*(*uint8)(unsafe.Add(b, uint32(a5))) = uint8(b9)
	if g != 0 {
		goto Y
	}
Z:
	z = 0
aa:
	an = c + 160
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = an
	if v != 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	R = Fn3058(m, an, c+156, 128)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if R == 0 {
		d = z
		goto c
	}
	if R != 11198096 {
		goto ac
	}
	cb = *(*int32)(unsafe.Add(b, uint32(c)+156))
	a6 = cb
ad:
	m.StepsLeft = a - 1
	a7 = Fn1389(m, a6)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if a7 == 0 {
		d = z
		goto c
	}
	e = a7
	goto a
E:
	aQ = L - 43
	if base.B2i32(3 < uint32(aQ))|base.B2i32(aQ == 1) != 0 {
		goto M
	}
	goto F
N:
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	if b1 == 46 {
		u = f
		v = N
		goto g
	}
	goto O
P:
	w = aT
	goto Q
R:
	if uint32(aj) < uint32(l1) {
		goto s
	}
	x = w - d
	if 4096 < x {
		goto s
	}
	if 4294963199 < uint32(x+(l1-aj)) {
		goto ae
	}
s:
	d = w + 1
	goto c
ae:
	if x != 0 {
		goto af
	}
ag:
	aU = c + 160 + x
	b3 = 47
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(b3)
	if g != 0 {
		goto ah
	}
ai:
	z = w + 1
	goto aa
af:
	base.MemoryCopy(m, c+160, d, x)
	goto ag
ah:
	base.MemoryCopy(m, aU+1, l0, g)
	goto ai
S:
	k = 0
	goto V
W:
	base.MemoryCopy(m, c+160, d, k)
	goto X
Y:
	base.MemoryCopy(m, a5+1, l0, g)
	goto Z
ac:
	cd = *(*int32)(unsafe.Add(b, uint32(R)))
	a8 = *(*int32)(unsafe.Add(b, uint32(cd)+12))
	if a8 == 0 {
		d = z
		goto c
	}
	l = c + 160
	m.StepsLeft = a - 1
	ce = m.T0[a8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, R, l, 2, c+8, 0)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if ce == 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(b, _consts[49]))
	if cn == 0 {
		d = z
		goto c
	}
	goto q
ab:
	a6 = an
	goto ad
aj:
	if l&3 == 0 {
		n = l
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if cg == 0 {
		goto ak
	}
	S = c + 161
	if S&3 == 0 {
		n = S
		goto j
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if ch == 0 {
		A = S
		goto k
	}
	T = c + 162
	if T&3 == 0 {
		n = T
		goto j
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if ci == 0 {
		A = T
		goto k
	}
	U = c + 163
	if U&3 == 0 {
		n = U
		goto j
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if cj == 0 {
		A = U
		goto k
	}
	ao = c + 164
	if ao&3 != 0 {
		A = ao
		goto k
	}
	n = ao
j:
	a9 = n - 5
	ba = n - 4
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = 4
	bc = a9 + bb
	ap = ba + bb
	bd = *(*int32)(unsafe.Add(b, uint32(ap)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = ap
		goto al
	}
	bf = bc
	aq = ap
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = 1
	bh = bf + bg
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if ck != 0 {
		bf = bh
		aq = aq + bg
		goto am
	}
	A = bh
k:
	o = A - l
an:
	m.StepsLeft = a - 1
	B = Fn4873(m, o&-8+24)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(b, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(B))) = 94489280513
	bi = B + 16
	if o != 0 {
		goto ao
	}
ap:
	cm = 0
	*(*uint8)(unsafe.Add(b, uint32(o+bi))) = uint8(cm)
	e = B
	goto a
ak:
	o = 0
	goto an
ao:
	base.MemoryCopy(m, bi, l, o)
	goto ap
t:
	if C == 0 {
		e = V
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if p == 0 {
		e = V
		goto a
	}
	bm = 1
	bn = p - bm
	W = 0
	at = C + 15
	bo = -2 - l1
	bp = c + 160 | bm
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = 1
	bq = bo + au
	br = W + au
	bs = bp - au
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(at+p))))
	if cr == 47 {
		goto ar
	}
	if W != bn {
		W = br
		at = at - 1
		bo = bq
		bp = bs
		goto aq
	}
ar:
	bt = 0
	if base.B2i32(W == bn)|base.B2i32(4093 < uint32(l1))|base.B2i32(4095 < uint32(p-bq)) != 0 {
		e = bt
		goto a
	}
	bu = p - br + 1
	if bu != 0 {
		goto as
	}
at:
	if g != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = c + 160
	X = bt
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = c + 160 + X
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if base.B2i32(uint32(Y-48) < 10)|base.B2i32(uint32(Y|32-97) < 26) == 0 {
		goto ax
	}
ay:
	X = X + 1
	goto aw
H:
	bl = bj
az:
	C = bl
	goto t
aA:
	cq = *(*int32)(unsafe.Add(b, uint32(as)+104))
	bl = cq
	goto az
J:
	C = 0
	goto t
K:
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cp != 1 {
		goto aA
	}
	goto L
as:
	base.MemoryCopy(m, c+160, C+16, bu)
	goto at
au:
	base.MemoryCopy(m, bs+p, l0, g)
	goto av
aB:
	Z = c + 160
	if base.B2i32(Y != 58)|base.B2i32(X < 2) != 0 {
		ab = Z
		goto p
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(av+1))))
	if cs != 47 {
		ab = Z
		goto p
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(av+2))))
	if ct != 47 {
		ab = Z
		goto p
	}
	aw = 0
	m.StepsLeft = a - 1
	aa = Fn3058(m, Z, c+156, 128)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if aa == 0 {
		e = aw
		goto a
	}
	if aa != 11198096 {
		goto aC
	}
	cv = *(*int32)(unsafe.Add(b, uint32(c)+156))
	ab = cv
p:
	m.StepsLeft = a - 1
	cw = Fn1389(m, ab)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	e = cw
	goto a
ax:
	bv = Y - 43
	if base.B2i32(3 < uint32(bv))|base.B2i32(bv == 1) != 0 {
		goto aB
	}
	goto ay
aC:
	cy = *(*int32)(unsafe.Add(b, uint32(aa)))
	bw = *(*int32)(unsafe.Add(b, uint32(cy)+12))
	if bw == 0 {
		e = aw
		goto a
	}
	q = c + 160
	m.StepsLeft = a - 1
	cz = m.T0[bw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aa, q, 2, c+8, 0)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if cz != 0 {
		e = aw
		goto a
	}
	if q&3 == 0 {
		r = q
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if cB == 0 {
		goto aD
	}
	ac = c + 161
	if ac&3 == 0 {
		r = ac
		goto l
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if cC == 0 {
		D = ac
		goto m
	}
	ad = c + 162
	if ad&3 == 0 {
		r = ad
		goto l
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cD == 0 {
		D = ad
		goto m
	}
	ae = c + 163
	if ae&3 == 0 {
		r = ae
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if cE == 0 {
		D = ae
		goto m
	}
	ax = c + 164
	if ax&3 != 0 {
		D = ax
		goto m
	}
	r = ax
l:
	bx = r - 5
	by = r - 4
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = 4
	bA = bx + bz
	ay = by + bz
	bB = *(*int32)(unsafe.Add(b, uint32(ay)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = ay
		goto aE
	}
	bD = bA
	az = ay
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = 1
	bF = bD + bE
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if cF != 0 {
		bD = bF
		az = az + bE
		goto aF
	}
	D = bF
m:
	s = D - q
aG:
	m.StepsLeft = a - 1
	E = Fn4873(m, s&-8+24)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(E))) = 94489280513
	bG = E + 16
	if s != 0 {
		goto aH
	}
aI:
	cH = 0
	*(*uint8)(unsafe.Add(b, uint32(s+bG))) = uint8(cH)
	e = E
	goto a
aD:
	s = 0
	goto aG
aH:
	base.MemoryCopy(m, bG, q, s)
	goto aI
}
func Fn1419(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ap, q, n, H, aq, A, ar, I, J, as, at, au, K, h, av int32
	var aw, r, ax, ay, L, az, i, c, aA, aB, aC, aD, aE, aF, N, aG int32
	var aH, aI, O, aJ, aK, aL, s, aM, aN, P, aO, j, d, aP, aQ, aR int32
	var aS, aT, aU, aV, Q, aW, aX, aY, R, aZ, a0, a1, t, a2, a3, S int32
	var a4, k, e, a5, a6, a7, a8, a9, ba, T, bb, bc, bd, U, be, bf int32
	var V, bg, B, bh, f, bi, x, bj, y, bk, W, z, bl, C, o, X int32
	var Y, Z, aa, D, ab, ac, ad, E, ae, af, bm, u, p, v, bn, ag int32
	var bo, bp, bq, ah, br, F, bs, bt, bu, w, bv, bw, ai, bx, l, g int32
	var by, bz, bA, bB, bC, bD, aj, bE, bF, bG, ak, bH, bI, al, am, an int32
	var ao, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ int64
	_, _, _, _ = aC, aS, a7, bA
	G = 0
	ap = m.G0
	q = ap - 16
	m.G0 = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto s
	}
	A = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 4 {
		goto t
	}
	J = 1
	m.StepsLeft = b - 1
	as = Fn685(m, A, q+12, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		al = A
		am = 9
		an = J
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = au
u:
	h = l0 - -64
	switch K - 1 {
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
	default:
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8406214, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return
j:
	ao = 0
	m.StepsLeft = b - 1
	Fn661(m, am, an, ao, ao, al)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
s:
	H = 1
	m.StepsLeft = b - 1
	Fn660(m, H, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		al = G
		am = H
		an = G
		goto j
	}
a:
	m.StepsLeft = b
	return
t:
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = I
	K = I
	goto u
z:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if n != 2 {
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bu == 6 {
		goto A
	}
	m.StepsLeft = b - 1
	ai = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	l = ai
k:
	m.StepsLeft = b - 1
	g = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(bz)
	bP = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bQ
	m.StepsLeft = b - 1
	bA = Fn316(m, g, l, 64)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bC&64 != 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = bD - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
l:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bF&64 != 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = bG - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	goto b
w:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if bf != 0 {
		goto B
	}
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	if f != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
f:
	if n != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, 11208064)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bq == 1 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, _consts[53])) = ah
	br = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, _consts[55])) = br
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[56])) = F
	if ah&65280 == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bs + 1
	goto b
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if n != 2 {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a1 == 6 {
		goto E
	}
	m.StepsLeft = b - 1
	S = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	k = S
m:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(a6)
	bN = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(e)+22)) = bO
	m.StepsLeft = b - 1
	a7 = Fn316(m, e, k, 64)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a9&64 != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	T = ba - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
n:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bc&64 != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	U = bd - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	goto b
x:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if n != 2 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 6 {
		goto F
	}
	m.StepsLeft = b - 1
	P = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	j = P
o:
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(aQ)
	bM = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM
	aR = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = aR
	m.StepsLeft = b - 1
	aS = Fn316(m, d, j, 64)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aU&64 != 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aX&64 != 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aY - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	goto b
v:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if n != 2 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 6 {
		goto G
	}
	m.StepsLeft = b - 1
	L = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	i = L
q:
	m.StepsLeft = b - 1
	c = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
	bK = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = bL
	m.StepsLeft = b - 1
	aC = Fn316(m, c, i, 64)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aH&64 != 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	O = aI - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto b
G:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ax&64 != 0 {
		i = r
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	i = r
	goto q
F:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aM&64 != 0 {
		j = s
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aN + 1
	j = s
	goto o
E:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a2&64 != 0 {
		k = t
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	k = t
	goto m
B:
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if V&65280 == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bh + 1
	goto f
C:
	if f&3 == 0 {
		o = f
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bi == 0 {
		goto H
	}
	x = f + 1
	if x&3 == 0 {
		o = x
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bj == 0 {
		u = x
		goto d
	}
	y = f + 2
	if y&3 == 0 {
		o = y
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bk == 0 {
		u = y
		goto d
	}
	W = 3
	z = f + W
	if z&W == 0 {
		o = z
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bl == 0 {
		u = z
		goto d
	}
	C = f + 4
	if C&3 != 0 {
		u = C
		goto d
	}
	o = C
c:
	X = o - 5
	Y = o - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	D = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = D
		goto I
	}
	ad = aa
	E = D
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bm != 0 {
		ad = af
		E = E + ae
		goto J
	}
	u = af
d:
	p = u - f
K:
	m.StepsLeft = b - 1
	v = Fn4873(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	ag = v + 16
	if p != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ag))) = uint8(bo)
	goto f
H:
	p = 0
	goto K
L:
	base.MemoryCopy(m, ag, f, p)
	goto M
D:
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	goto b
A:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bv&64 != 0 {
		l = w
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
	l = w
	goto k
}
func Fn1613(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, aQ, h, Y, Z, aR, I, aS, aT, aa, ab, aU, D, f, J, aV int32
	var aW, ac, aX, aY, ad, ae, af, ag, ah, ai, aj, aZ, a0, K, d, a1 int32
	var ak, a2, a3, al, am, E, L, an, N, O, i, P, Q, ao, ap, aq int32
	var ar, R, as, t, F, u, a4, at, j, au, v, av, a5, aw, k, S int32
	var ax, l, ay, a6, az, aA, G, w, n, c, aB, T, aC, aD, aE, aF int32
	var x, a7, aG, aH, o, y, z, p, aI, aJ, U, a8, V, A, a9, aK int32
	var H, g, B, ba, aL, aM, e, W, aN, bb, q, bc, C, X, bd, r int32
	var aO, aP, be, bf int32
	s = 0
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = s
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(Y-3) <= 4294967293 {
		goto m
	}
	I = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aS == 6 {
		goto n
	}
	aa = 1
	m.StepsLeft = a - 1
	ab = Fn678(m, I, aa)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ab != 0 {
		D = ab
		goto h
	}
	ad = I
	ae = aa
	af = 4
o:
	ag = 9
	ah = ad
	ai = af
	aj = ae
p:
	m.StepsLeft = a - 1
	Fn661(m, ag, aj, 0, ai, ah)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
i:
	m.G0 = h + 16
	m.StepsLeft = a
	return
c:
	if f == 0 {
		goto q
	}
	K = D + 16
	m.StepsLeft = a - 1
	d = Fn4873(m, f+1)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	ak = d + f
	a2 = 0
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if uint32((a3+32)&255) < 27 {
		goto r
	}
	al = 1
s:
	am = 1
	E = f - am
	L = 0
	an = al
	N = K
	O = ak - am
	i = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if an != 2 {
		goto u
	}
	k = L
	S = N
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = S + 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	ay = 32
	if base.B2i32(uint32((l+ay)&255) < 27)|base.B2i32(l == 9)|base.B2i32(l == ay) == 0 {
		goto w
	}
	if uint32(E) <= uint32(k) {
		goto d
	}
x:
	k = k + 1
	S = ax
	goto v
m:
	Z = 1
	m.StepsLeft = a - 1
	Fn660(m, Z, 2)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		ag = Z
		ah = s
		ai = s
		aj = s
		goto p
	}
b:
	m.StepsLeft = a
	return
h:
	f = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if Y == 1 {
		goto c
	}
	J = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aV == 4 {
		goto y
	}
	ac = 2
	m.StepsLeft = a - 1
	aX = Fn685(m, J, h+12, ac)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		goto c
	}
	ad = J
	ae = ac
	af = 0
	goto o
n:
	aT = *(*int32)(unsafe.Add(b, uint32(I)))
	D = aT
	goto h
y:
	aW = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = aW
	goto c
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	a0 = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = a0
	goto i
r:
	al = 2
	goto s
z:
	m.StepsLeft = a - 1
	x = Fn4873(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(x))) = 94489280513
	aG = x + 16
	aH = f
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	y = aH - 1
	z = 0
	p = y
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto C
	}
	if p != 0 {
		goto j
	}
	H = z
	g = 0
e:
	if base.B2i32(H != o)|base.B2i32(o < 0) != 0 {
		e = g
		goto f
	}
	B = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == o {
		e = g
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(B+(g+d)))))
	aL = ba - 9
	if int32(1)<<(uint(aL)%32)&8388627 != 0 {
		goto E
	}
	aM = 0
F:
	if aM == 0 {
		goto G
	}
	e = B + g
f:
	W = e + d
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if base.B2i32(aN != 32)&base.B2i32(aN != 9) == 0 {
		goto H
	}
I:
	q = e
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) < uint32(q) {
		goto K
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(q+d))))
	switch bc - 10 {
	case 0, 3:
		goto L
	default:
	}
K:
	C = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = C + aG
	if uint32(C+q) <= uint32(y) {
		goto N
	}
	r = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = r + X
	if uint32(y) < uint32(r+e) {
		goto P
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(r+W))))
	switch aP - 10 {
	case 0, 3:
		goto Q
	default:
	}
P:
	if e != 0 {
		aG = aO
		aH = e
		goto A
	}
	be = 0
	*(*uint8)(unsafe.Add(b, uint32(r+X))) = uint8(be)
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	goto i
k:
	if uint32(T) < uint32(E) {
		L = T
		an = aF
		N = aC
		O = aD
		i = aE
		goto t
	}
	goto z
u:
	P = L
	Q = N + 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 1
	ap = Q + ao
	aq = P + ao
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if base.B2i32(ar == 10)|base.B2i32(228 < uint32((ar+5)&255)) != 0 {
		goto S
	}
	if uint32(P) < uint32(E) {
		P = aq
		Q = ap
		goto R
	}
S:
	R = aq - 1
	if uint32(i) < uint32(R) {
		goto T
	}
	as = R
U:
	t = R
	F = ap - 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if base.B2i32(u == 9)|base.B2i32(u == 32) != 0 {
		goto W
	}
	if uint32(u-33) <= 93 {
		goto X
	}
	at = 1
Y:
	if base.B2i32(at == 0) == 0 {
		j = t
		goto l
	}
	switch u - 45 {
	case 0, 2:
		j = t
		goto l
	default:
	}
W:
	if uint32(i) < uint32(t) {
		goto Z
	}
	j = as
l:
	au = 1
	v = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = v + O
	if uint32(i+au) <= uint32(j+v+1) {
		goto ab
	}
	T = j
	aC = F
	aD = av
	aE = j + au
	aF = 2
	goto k
T:
	as = i
	goto U
Z:
	aw = 1
	t = t - aw
	F = F - aw
	goto V
X:
	m.StepsLeft = a - 1
	a4 = Fn6287(m, u)
	b = m.M
	a = m.StepsLeft
	at = a4
	goto Y
ab:
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(v+(j+K)))))
	*(*uint8)(unsafe.Add(b, uint32(av))) = uint8(a5)
	v = v - 1
	goto aa
ac:
	aA = k + 1
	G = i + 16
	w = O
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) < uint32(G-15) {
		goto ae
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(G+D))))
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(n)
	switch n - 91 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	switch n - 40 {
	case 0:
		c = 41
		goto a
	case 1:
		goto ai
	default:
	}
	switch n - 60 {
	case 0:
		goto aj
	case 1:
		goto g
	case 2:
		goto ak
	default:
	}
	switch n - 123 {
	case 0:
		goto al
	case 1:
		goto g
	case 2:
		goto am
	default:
	}
	if n != 47 {
		goto g
	}
	c = 92
a:
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(c)
g:
	aB = 1
	G = G + aB
	w = w - aB
	goto ad
d:
	goto ac
w:
	if uint32(l-33) <= 93 {
		goto an
	}
	az = 1
ao:
	if base.B2i32(base.B2i32(az == 0) == 0)&base.B2i32(l != 10) != 0 {
		goto d
	}
	if uint32(k) < uint32(E) {
		goto x
	}
	goto d
an:
	m.StepsLeft = a - 1
	a6 = Fn6287(m, l)
	b = m.M
	a = m.StepsLeft
	az = a6
	goto ao
ae:
	T = k
	aC = S
	aD = w
	aE = aA
	aF = 1
	goto k
ag:
	c = 47
	goto a
ak:
	c = 60
	goto a
aj:
	c = 62
	goto a
am:
	c = 123
	goto a
al:
	c = 125
	goto a
ah:
	c = 91
	goto a
af:
	c = 93
	goto a
ai:
	c = 40
	goto a
ap:
	V = aJ
	A = U
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto ar
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(A+d-1))))
	switch a9 - 10 {
	case 0, 3:
		goto as
	default:
		H = V
		g = A
		goto e
	}
j:
	aI = 1
	aJ = z + aI
	U = p - aI
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(U+d))))
	switch a8 - 10 {
	case 0, 3:
		goto ap
	default:
		z = aJ
		p = U
		goto B
	}
C:
	if o <= 0 {
		e = p
		goto f
	}
	if base.B2i32(p == 0)|base.B2i32(o <= z) != 0 {
		H = z
		g = p
		goto e
	}
	goto j
ar:
	H = y
	g = 0
	goto e
as:
	aK = 1
	V = V + aK
	A = A - aK
	goto aq
E:
	aM = base.B2i32(uint32(aL) <= 23)
	goto F
G:
	B = B + 1
	goto D
H:
	bb = 10
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(bb)
	goto I
L:
	q = q + 1
	goto J
N:
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(C+(q+d)))))
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(bd)
	C = C + 1
	goto M
Q:
	*(*uint8)(unsafe.Add(b, uint32(aO))) = uint8(aP)
	r = r + 1
	goto O
}
func Fn1643(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, e, ac, aL, aM, K, aN, ad, aO, L, aP, ae, aQ, p, i int32
	var aR, N, q, aS, af, ag, O, P, ah, ai, aT, aU, aj, r, ak, s int32
	var al, aV, Q, aW, am, aX, aY, R, aZ, an, a0, t, a1, a2, u, a3 int32
	var a4, a5, v, a6, a7, ao, a8, w, a9, ba, bb, x, bc, bd, ap, aq int32
	var y, z, A, B, C, be int32
	var bf, S, c, bg, T, d, bh, bi, f, U, ar, D, as, at, E, bj float64
	var bk, g, V, au, F, av, aw, n, bl, bm, h, W, ax, G, ay, az float64
	var H, bn, bo, j, X, aA, I, aB, aC, aD, aE, o float64
	var bp, Y, bq, Z, aa, br, bs, ab, k, bt, aF, bu, aG, J, aH, bv int64
	var aI, bw, bx, aJ int64
	l = 0
	aK = m.G0
	e = aK - 32
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac&-2 != 2 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 5 {
		goto m
	}
	ad = 1
	m.StepsLeft = b - 1
	S = Fn688(m, K, ad)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if base.F64_ne(S, S) != 0 {
		ap = K
		aq = ad
		goto h
	}
	c = S
n:
	L = l0 - -64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP == 5 {
		goto o
	}
	ae = 2
	m.StepsLeft = b - 1
	T = Fn688(m, L, ae)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if base.F64_ne(T, T) != 0 {
		ap = L
		aq = ae
		goto h
	}
	d = T
p:
	if ac == 2 {
		goto q
	}
	p = l0 + 80
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aR != 8 {
		R = i
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		Q = N
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if q == i {
		Q = N
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aS&1 != 0 {
		goto r
	}
	aj = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(r == i)
	if r == i {
		s = ak
		goto e
	}
	if r != 0 {
		aj = r
		goto s
	}
	s = ak
e:
	al = s
t:
	if al == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = aV
j:
	aW = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	am = aW
v:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807) < 9218868437227405312 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8479922, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn661(m, C, A, B, y, z)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		y = 0
		z = l
		A = l
		B = l
		C = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	y = 20
	z = ap
	A = aq
	B = l
	C = 9
	goto c
m:
	bf = *(*float64)(unsafe.Add(a, uint32(K)))
	c = bf
	goto n
o:
	bg = *(*float64)(unsafe.Add(a, uint32(L)))
	d = bg
	goto p
w:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto x
	}
	t = aM - 16
	switch am - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		goto b
	}
i:
	if R == 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	an = 3
	y = 0
	z = p
	A = an
	B = aZ + 16
	C = an
	goto c
u:
	aY = *(*int32)(unsafe.Add(a, _consts[66]))
	R = aY
	goto i
q:
	am = 1
	goto v
r:
	af = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if af == 0 {
		goto D
	}
	ag = af + 1
	O = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ag - 1
	ah = 0
	ai = base.B2i32(P != ah)
	if P == ah {
		s = ai
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+O)))
	if aU != i {
		ag = P
		O = O + 4
		goto E
	}
	s = ai
	goto e
D:
	al = 0
	goto t
C:
	y = 18
	z = p
	A = 3
	B = l
	C = 9
	goto c
x:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8479922, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
B:
	if base.F64_ge(c, d) != 0 {
		goto F
	}
	bv = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bv
	bb = m.G0
	x = bb - 16
	m.G0 = x
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bo = Fn6327(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	j = base.F64_sub(d, bo)
H:
	X = base.F64_div(d, j)
	aA = base.F64_div(c, j)
	I = base.F64_sub(X, aA)
	aB = base.F64_ceil(I)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto I
	}
	aC = base.F64_sub(X, base.F64_add(aA, I))
J:
	aI = base.I64_trunc_sat_f64_u(aB) + base.I64_extend_i32_u(base.F64_eq(I, aB)&base.F64_gt(aC, float64(0)))
	if base.B2i32(uint64(aI) < 2)|base.F64_ge(c, d) != 0 {
		o = math.Float64frombits(uint64(0x7ff8000000000000))
		goto k
	}
	bw = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	m.StepsLeft = b - 1
	bx = Fn1653(m, x+8, aI-2)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aJ = bx + 1
	aD = base.F64_mul(j, base.F64_convert_i64_u(aJ&3))
	aE = base.F64_mul(j, base.F64_convert_i64_u(int64(uint64(aJ)>>2)))
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto K
	}
	o = base.F64_add(aD, base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), aE), float64(4)))
k:
	m.G0 = x + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	if base.F64_eq(o, o) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4375(m, 8567328, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
A:
	if base.F64_ge(c, d) != 0 {
		goto L
	}
	bt = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
	ao = 16
	a8 = m.G0
	w = a8 - ao
	m.G0 = w
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bm = Fn6327(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	h = base.F64_sub(d, bm)
N:
	W = base.F64_div(d, h)
	ax = base.F64_div(c, h)
	G = base.F64_sub(W, ax)
	ay = base.F64_ceil(G)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto O
	}
	az = base.F64_sub(W, base.F64_add(ax, G))
P:
	aF = base.I64_trunc_sat_f64_u(ay) + base.I64_extend_i32_u(base.F64_eq(G, ay)&base.F64_gt(az, float64(0)))
	if base.B2i32(aF == 0)|base.F64_ge(c, d) != 0 {
		H = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e+ao)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bu
	aG = aF - 1
	m.StepsLeft = b - 1
	J = Fn1653(m, w+8, aG)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto Q
	}
	if J == aG {
		H = d
		goto f
	}
	aH = J + 1
	H = base.F64_add(base.F64_mul(h, base.F64_convert_i64_u(aH&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(aH)>>2)))), float64(4)))
f:
	m.G0 = w + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = H
	goto b
z:
	if base.F64_gt(c, d) != 0 {
		goto R
	}
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	a5 = m.G0
	v = a5 - 16
	m.G0 = v
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bk = Fn6327(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	g = base.F64_sub(d, bk)
T:
	if base.F64_gt(c, d) != 0 {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bs
	V = base.F64_div(d, g)
	au = base.F64_div(c, g)
	F = base.F64_sub(V, au)
	av = base.F64_ceil(F)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto U
	}
	aw = base.F64_sub(V, base.F64_add(au, F))
V:
	ab = base.I64_trunc_sat_f64_u(av) + base.I64_extend_i32_u(base.F64_eq(F, av)&base.F64_gt(aw, float64(0)))
	m.StepsLeft = b - 1
	k = Fn1653(m, v+8, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto W
	}
	if k == ab {
		n = d
		goto d
	}
	n = base.F64_add(base.F64_mul(g, base.F64_convert_i64_u(k&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(k)>>2)))), float64(4)))
d:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = n
	goto b
y:
	if base.F64_ge(c, d) != 0 {
		goto X
	}
	bp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bp
	a2 = m.G0
	u = a2 - 16
	m.G0 = u
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bi = Fn6327(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	f = base.F64_sub(d, bi)
Z:
	U = base.F64_div(d, f)
	ar = base.F64_div(c, f)
	D = base.F64_sub(U, ar)
	as = base.F64_ceil(D)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto aa
	}
	at = base.F64_sub(U, base.F64_add(ar, D))
ab:
	Y = base.I64_trunc_sat_f64_u(as) + base.I64_extend_i32_u(base.F64_eq(D, as)&base.F64_gt(at, float64(0)))
	if base.B2i32(Y == 0)|base.F64_ge(c, d) != 0 {
		E = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bq
	m.StepsLeft = b - 1
	Z = Fn1653(m, u+8, Y-1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto ac
	}
	E = base.F64_add(base.F64_mul(f, base.F64_convert_i64_u(Z&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(Z)>>2)))), float64(4)))
g:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = E
	goto b
X:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8569520, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
Y:
	m.StepsLeft = b - 1
	bh = Fn6327(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	f = base.F64_sub(bh, c)
	goto Z
aa:
	at = base.F64_sub(base.F64_div(base.F64_neg(c), f), base.F64_sub(D, U))
	goto ab
ac:
	aa = Z + 1
	if aa == Y {
		E = c
		goto g
	}
	E = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(aa)>>2)))), float64(4)), base.F64_mul(f, base.F64_convert_i64_u(aa&3)))
	goto g
R:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8569468, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	bj = Fn6327(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	g = base.F64_sub(bj, c)
	goto T
U:
	aw = base.F64_sub(base.F64_div(base.F64_neg(c), g), base.F64_sub(F, V))
	goto V
W:
	if k == ab {
		n = c
		goto d
	}
	n = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(k)>>2)))), float64(4)), base.F64_mul(g, base.F64_convert_i64_u(k&3)))
	goto d
L:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8569520, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	bl = Fn6327(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	h = base.F64_sub(bl, c)
	goto N
O:
	az = base.F64_sub(base.F64_div(base.F64_neg(c), h), base.F64_sub(G, W))
	goto P
Q:
	H = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(J)>>2)))), float64(4)), base.F64_mul(h, base.F64_convert_i64_u(J&3)))
	goto f
F:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8569520, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	bn = Fn6327(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	j = base.F64_sub(bn, c)
	goto H
I:
	aC = base.F64_sub(base.F64_div(base.F64_neg(c), j), base.F64_sub(I, X))
	goto J
K:
	o = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), aE), float64(4)), aD)
	goto k
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ad, ae, aZ, af, a0, c, a1, ag, ah, ai, a2, u, aj, ak, a3 int32
	var e, v, C, al, a4, a5, a6, am, l, an, ao, D, ap, a7, aq, ar int32
	var as, a8, a9, ba, bb, p, E, F, bc, at, w, f, au, G, bd, be int32
	var bf, av, j, aw, ax, bg, bh, bi, bj, bk, g, H, ay, x, bl, bm int32
	var bn, az, n, aA, aB, aC, bo, bp, q, r, bq, br, I, bs, aD, J int32
	var K, L, aE, aF, aG, N, aH, O, bt, bu, bv, d, P, aI, y, bw int32
	var bx, by, aJ, o, aK, aL, z, bz, bA, s, t, bB, bC, Q, bD, aM int32
	var R, S, T, aN, aO, aP, U, aQ, V, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, aR, aS, h, A, W, bO, bP, bQ, k, aT, aU, aV, X int32
	var aW, bR, aX, aY, bS, bT, bU, bV, Y, Z, aa, ab, bW, B, bX, ac int32
	var bY, bZ, b0, b1 float64
	i = 0
	ad = 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae&-2 != ad {
		goto u
	}
	af = 9
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a0 != 7 {
		goto v
	}
	c = l0 + 48
	if ae == 2 {
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - 2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
	ag = 3
	ah = l0 + 80
	m.StepsLeft = b - 1
	ai = Fn682(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	switch ai {
	case 0:
		goto i
	default:
	case 2:
		Y = af
		Z = ah
		aa = ai
		ab = ag
		goto j
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 4 {
		goto x
	}
	e = ak
	v = 0
	C = aj
	al = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if a4&4 != 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = a6
	l = a5
	an = v
	ao = e + 24
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 0 {
		goto k
	}
	if D == 10 {
		goto B
	}
	aq = e
	ar = D
C:
	as = ar & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != a8 {
		goto k
	}
	if 4 <= uint32(as) {
		goto D
	}
E:
	if l2 == 0 {
		goto e
	}
	if l != 0 {
		goto F
	}
	ac = am
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
m:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bX + 1
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn661(m, Y, ab, 0, aa, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		Y = 1
		Z = i
		aa = i
		ab = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
v:
	Y = af
	Z = l0 - -64
	aa = 6
	ab = ad
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
x:
	aR = 0
	aS = aR
	h = ak
	A = aR
	W = aj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bO&4 != 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = bP
	aT = bQ
	aU = A
	aV = h + 24
I:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if X == 0 {
		goto n
	}
	if X == 10 {
		goto J
	}
	aX = h
	aY = X
K:
	if aY&255 != 4 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS != bT {
		goto n
	}
	if l2 == 0 {
		goto e
	}
	if k != 0 {
		goto L
	}
	ac = aT
	goto q
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bc - 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	d = F
	P = E
	aI = i
	y = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bw&4 != 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = by
	o = bx
	aK = y
	aL = d + 24
Q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bz - 4 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
o:
	m.StepsLeft = b - 1
	bG = Fn4601(m, c, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto c
	}
b:
	d = aL
	P = P - 1
	aI = o
	y = aK
	goto O
z:
	am = v
	l = al
	an = v + 1
	ao = e + 16
	goto A
k:
	e = ao
	v = an
	C = C - 1
	al = l
	goto y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	ar = a7
	goto C
D:
	m.StepsLeft = b - 1
	a9 = Fn4607(m, c, aq)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto k
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bb&64 != 0 {
		goto f
	}
	B = l
	goto m
r:
	if l2 == 0 {
		goto e
	}
	if j != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	m.StepsLeft = b
	return
N:
	g = F
	H = E
	ay = i
	x = i
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bl&4 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = bn
	n = bm
	aA = x
	aB = g + 24
X:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aC != 6 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == r {
		goto g
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if bq <= 57 {
		goto Z
	}
aa:
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if I != bs {
		goto h
	}
	aD = 16
	J = 0
	if I == J {
		O = J
		goto s
	}
	K = q + aD
	L = r + aD
	aE = I
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == aG {
		goto ac
	}
	O = aF - aG
s:
	if O == 0 {
		goto g
	}
h:
	g = aB
	H = H - 1
	ay = n
	x = aA
	goto V
M:
	at = 0
	w = at
	f = F
	au = at
	G = E
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bd&4 != 0 {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = bf
	j = be
	aw = w
	ax = f + 24
af:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bg {
	case 0:
		goto p
	default:
	case 4:
		goto ag
	}
	m.StepsLeft = b - 1
	bh = Fn4601(m, c, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto p
	}
	goto r
ae:
	av = w
	j = au
	aw = w + 1
	ax = f + 16
	goto af
p:
	w = aw
	f = ax
	au = j
	G = G - 1
	goto ad
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == bk {
		goto r
	}
	goto p
W:
	az = x
	n = ay
	aA = x + 1
	aB = g + 16
	goto X
g:
	if l2 == 0 {
		goto e
	}
	if n != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	m.StepsLeft = b
	return
Y:
	if aC == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn4601(m, c, g)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto h
	}
	goto g
ai:
	m.StepsLeft = b - 1
	bt = Fn4630(m, q, r)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto h
	}
	goto g
Z:
	br = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if br < 58 {
		goto ai
	}
	goto aa
ac:
	N = 1
	aH = aE - N
	if aH != 0 {
		K = K + N
		L = L + N
		aE = aH
		goto ab
	}
	O = J
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bv&64 != 0 {
		goto f
	}
	B = n
	goto m
aj:
	if l2 == 0 {
		goto e
	}
	if o != 0 {
		goto ak
	}
	ac = aJ
	goto q
P:
	aJ = y
	o = aI
	aK = y + 1
	aL = d + 16
	goto Q
c:
	goto aj
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ == bK {
		goto c
	}
	goto b
am:
	b1 = *(*float64)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(b1, base.F64_convert_i32_s(bI)) != 0 {
		goto b
	}
	goto c
T:
	if z != 6 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == t {
		goto c
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if bB <= 57 {
		goto an
	}
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Q != bD {
		goto b
	}
	aM = 16
	R = 0
	if Q == R {
		V = R
		goto t
	}
	S = s + aM
	T = t + aM
	aN = Q
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO == aP {
		goto aq
	}
	V = aO - aP
t:
	if V == 0 {
		goto c
	}
	goto b
S:
	switch z - 4 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto o
	}
R:
	switch z - 4 {
	case 0:
		goto al
	case 1:
		goto am
	default:
		goto o
	}
ar:
	b0 = *(*float64)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(b0, base.F64_convert_i32_s(bA)) != 0 {
		goto c
	}
	goto b
as:
	bY = *(*float64)(unsafe.Add(a, uint32(c)))
	bZ = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bY, bZ) != 0 {
		goto c
	}
	goto b
at:
	m.StepsLeft = b - 1
	bE = Fn4630(m, s, t)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto c
	}
	goto b
an:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bC < 58 {
		goto at
	}
	goto ao
aq:
	U = 1
	aQ = aN - U
	if aQ != 0 {
		S = S + U
		T = T + U
		aN = aQ
		goto ap
	}
	V = R
	goto t
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bL&64 != 0 {
		goto f
	}
	B = o
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bM&64 != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bN + 1
	goto l
H:
	k = aS
	aT = A
	aU = A + 1
	aV = h + 16
	goto I
n:
	aS = k
	h = aV
	A = aU
	W = W - 1
	goto G
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	aX = aW + 8
	aY = bR
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bU&64 != 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bV + 1
	goto l
}
func Fn1782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, c, al, aR, am, aS, H, d, aT, an, aU, ao, aV, aW, aX int32
	var I, ap, J, aY, aq, aZ, a0, a1, ar, a2, r, K, as, a3, a4, a5 int32
	var e, a6, at, a7, a8, j, s, Q, t, au, a9, u, ba, av, bb, bc int32
	var aw, ax, bd, be, v, w, R, S, T, bf, L, ay, x, bg, U, V int32
	var az, aA, k, N, bh, bi, aB, l, bj, y, n, aC, bk, bl, bm, f int32
	var bn, aD, bo, bp, z, W, o, g, aE, bq, aF, br, bs, X, bt, bu int32
	var Y, Z, bv, bw, A, B, aa, ab, ac, bx, O, aG, C, by, ad, ae int32
	var aH, aI, p, P, bz, bA, aJ, q, bB, D, E, bC, bD, bE, bF, bG int32
	var F, af, aK, bH, h, bI, aL, bJ, bK, bL, aM, bM, G, bN, bO, ag int32
	var bP, aN, bQ, bR, bS, bT, bU, bV, aO, aP, ah, ai, aj, ak, bW int32
	var bX, bY int64
	_, _ = bQ, bU
	i = 0
	aQ = m.G0
	c = aQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al&-2 != 2 {
		goto n
	}
	am = 9
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS != 7 {
		goto o
	}
	H = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aT - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	ao = 2
	m.StepsLeft = b - 1
	aV = Fn692(m, H, c+60, c+56, ao)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto j
	}
	aO = H
	aP = ao
s:
	ah = aO
	ai = aP
	aj = am
	ak = 29
k:
	m.StepsLeft = b - 1
	Fn661(m, aj, ai, 0, ak, ah)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		ah = i
		ai = i
		aj = 1
		ak = 0
		goto k
	}
a:
	m.StepsLeft = b
	return
o:
	ah = l0 + 48
	ai = 1
	aj = am
	ak = 6
	goto k
h:
	ap = 1
	if al == 2 {
		r = ap
		goto i
	}
	J = l0 + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aY - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	aq = 3
	m.StepsLeft = b - 1
	aZ = Fn692(m, J, c+52, c+48, aq)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aO = J
		aP = aq
		goto s
	}
w:
	r = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if K == 0 {
		goto x
	}
	if r&I == 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w == 0 {
		goto z
	}
	R = 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < S {
		y = v
		n = R
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if S <= 47 {
		goto A
	}
B:
	L = w + 16
	ay = c + 44
	x = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	U = base.B2i32(bg == 45)
	V = int32(*(*int8)(unsafe.Add(a, uint32(L+U))))
	if base.B2i32(V == 48)&base.B2i32(2 <= uint32(T)) != 0 {
		l = x
		goto b
	}
	az = T - U
	aA = 10
	if base.B2i32(aA < az)|base.B2i32(az == aA)&base.B2i32(51 <= V) != 0 {
		l = x
		goto b
	}
	k = V - 48
	N = U + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	if T == N {
		goto D
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	aB = (bi - 48) & 255
	if 9 < uint32(aB) {
		l = x
		goto b
	}
	k = k*10 + aB
	N = N + 1
	goto C
j:
	I = 0
	goto h
r:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	I = 1
	goto h
q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = an
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aU
	I = an
	goto h
u:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	r = ar
	goto i
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	r = ap
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto f
y:
	m.StepsLeft = b - 1
	as = Fn4409(m, K)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	m.StepsLeft = b - 1
	Fn4415(m, as)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = at
	s = a7
	Q = a8
	t = a6 + at<<4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
		bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
		be = *(*int32)(unsafe.Add(a, uint32(e)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = be + (j - bd)
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if au != 0 {
		goto F
	}
	aw = j
	ax = t
G:
	j = aw
	s = s + (a5<<1&8 ^ 24)
	Q = Q - 1
	t = ax
	goto E
F:
	if au == 10 {
		goto H
	}
	u = s
I:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ba != 0 {
		goto J
	}
K:
	bX = *(*int64)(unsafe.Add(a, uint32(u)))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(t))) = bX
	aw = j + 1
	ax = t + 16
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	u = a9 + 8
	goto I
J:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if r != 0 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if B == 0 {
		goto M
	}
	aa = 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(B)+16)))
	if 57 < ab {
		D = A
		E = aa
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ab <= 47 {
		goto N
	}
O:
	O = B + 16
	aG = c + 28
	C = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ad = base.B2i32(by == 45)
	ae = int32(*(*int8)(unsafe.Add(a, uint32(O+ad))))
	if base.B2i32(ae == 48)&base.B2i32(2 <= uint32(ac)) != 0 {
		q = C
		goto c
	}
	aH = ac - ad
	aI = 10
	if base.B2i32(aI < aH)|base.B2i32(aH == aI)&base.B2i32(51 <= ae) != 0 {
		q = C
		goto c
	}
	p = ae - 48
	P = ad + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = p
	if ac == P {
		goto Q
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	aJ = (bA - 48) & 255
	if 9 < uint32(aJ) {
		q = C
		goto c
	}
	p = p*10 + aJ
	P = P + 1
	goto P
z:
	y = v
	n = 0
	goto d
A:
	if S != 45 {
		y = v
		n = R
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bf-58)&255) < 246 {
		y = v
		n = R
		goto d
	}
	goto B
R:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = bj
	n = l ^ 1
	goto d
b:
	goto R
D:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bh == 45 {
		goto S
	}
	if k < 0 {
		l = x
		goto b
	}
T:
	l = 1
	goto b
S:
	if k-1 < 0 {
		l = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - k
	goto T
L:
	m.StepsLeft = b - 1
	aC = Fn4409(m, K)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	m.StepsLeft = b - 1
	Fn4415(m, aC)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = bo
	W = bp
	o = bn + aD<<4
	g = aD
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
		bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
		bw = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = bw + (g - bv)
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if aE == 0 {
		Y = o
		Z = g
		goto l
	}
	if aE == 10 {
		goto V
	}
	aF = z
W:
	br = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	X = Fn1783(m, aF, br, bs, n, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if X == 0 {
		Y = o
		Z = g
		goto l
	}
	bY = *(*int64)(unsafe.Add(a, uint32(X)))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(o))) = bY
	Y = o + 16
	Z = g + 1
l:
	z = z + (bm<<1&8 ^ 24)
	W = W - 1
	o = Y
	g = Z
	goto U
V:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = bq + 8
	goto W
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	bC = Fn4409(m, K)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = bF
	af = bG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if aK == 0 {
		goto g
	}
	if aK == 10 {
		goto Y
	}
	h = F
Z:
	if I != 0 {
		goto aa
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	aM = Fn1783(m, h, bK, bL, n, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aM == 0 {
		goto g
	}
	G = aM
m:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	ag = Fn1783(m, h, bN, bO, E, c+16, c)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bU = Fn4451(m, aN, G)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
g:
	F = F + (bE<<1&8 ^ 24)
	af = af - 1
	goto X
M:
	D = A
	E = 0
	goto e
N:
	if ab != 45 {
		D = A
		E = aa
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if uint32((bx-58)&255) < 246 {
		D = A
		E = aa
		goto e
	}
	goto O
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = bB
	E = q ^ 1
	goto e
c:
	goto ac
Q:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bz == 45 {
		goto ad
	}
	if p < 0 {
		q = C
		goto c
	}
ae:
	q = 1
	goto c
ad:
	if p-1 < 0 {
		q = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0 - p
	goto ae
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	h = bH + 8
	goto Z
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bI == 0 {
		G = h
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ + 1
	G = h
	goto m
ab:
	m.StepsLeft = b - 1
	bQ = Fn725(m, aN, ag, G)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, G)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, ag)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var ag, aL, j, ah, k, f, g, aM, ai, ac, aj, aN, z, q, G, aO int32
	var aP, aQ, aR, H, aS, ak, I, aT, aU, A, l, J, aV, al, aW, aX int32
	var B, aY, aZ, a0, a1, a2, u, v, w, a3, h, r, b, c, d, a4 int32
	var am, K, a5, a6, n, C, L, ad, a7, a8, a9, an, ba, ao, bb, bc int32
	var bd, be, bf, bg, ap, N, bh, bi, o, D, O, bj, aq, bk, bl, ar int32
	var bm, as, bn, bo, bp, bq, br, bs, at, au, av, aw, ax, ae, P, Q int32
	var R, S, T, s, i, x, t, y, U, ay, az, bt, aA, aB, V, bu int32
	var bv, p, E, W, bw, af, bx, by, F, aC, bz, aD, bA, bB, aE, bC int32
	var bD, bE, bF, aF, X, Y, Z, aa, ab, aG, aH, aI, aJ, aK, bG int32
	ag = 0
	aL = m.G0
	j = aL - 16
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	if l2 != 0 {
		goto l
	}
	ah = ag
m:
	if ah == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch a4 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		P = d
		Q = b
		R = r
		S = c
		T = h
	}
d:
	s = P
	i = Q
	x = R
	t = S
	y = T
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(x) <= 2 {
		goto r
	}
	if 3 < uint32(y) {
		p = s
		E = t
		W = y
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aB == 0 {
		p = s
		E = t
		W = y
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(t) < uint32(V) {
		X = s
		Y = i
		Z = x
		aa = t
		ab = y
		goto b
	}
	if V != 0 {
		goto s
	}
t:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = s + V
	E = t - bu
	W = bv
e:
	if uint32(E) < 4 {
		X = p
		Y = i
		Z = x
		aa = E
		ab = W
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(af)%32)))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = 4
	aC = i + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 255
	bA = int32(*(*uint8)(unsafe.Add(a, uint32((by<<(uint(F)%32)|int32(uint32(bz)>>(uint(F)%32)))&aD)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = i + af
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32((bB<<(uint(af)%32)|int32(uint32(bC)>>6))&aD)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(bF)
	aF = 3
	s = p + F
	i = i + aF
	x = x - aF
	t = E - F
	y = W - F
	goto q
c:
	m.StepsLeft = e
	return 2
l:
	ah = l1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch aM {
	case 0:
		u = f
		v = g
		w = k
		goto a
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	u = f
	v = g
	w = k
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = e
	return a3
v:
	if 3 < uint32(k) {
		A = f
		l = g
		J = k
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == 0 {
		A = f
		l = g
		J = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < uint32(I) {
		goto c
	}
	if I != 0 {
		goto w
	}
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = f - aT
	l = I + g
	J = aU
f:
	if uint32(A) <= 3 {
		goto y
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	al = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(al)%32)))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	B = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32((aX<<(uint(B)%32)|int32(uint32(aY)>>(uint(B)%32)))&255)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	a1 = 61
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0<<(uint(al)%32)&252)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = A - B
	v = l + B
	w = J - B
	goto a
u:
	if 3 < uint32(k) {
		z = f
		q = g
		G = k
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		z = f
		q = g
		G = k
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < uint32(ac) {
		goto c
	}
	if ac != 0 {
		goto z
	}
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = f - aj
	q = aj + g
	G = aN
g:
	if uint32(z) <= 3 {
		goto B
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>2))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aR = 15677
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aR)
	H = 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ<<(uint(H)%32)&240)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = z - H
	v = q + H
	w = G - H
	goto a
z:
	base.MemoryCopy(m, g, ai, ac)
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
	u = z
	v = q
	w = G
	goto a
w:
	base.MemoryCopy(m, g, ak, I)
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
	u = A
	v = l
	w = J
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG
	*(*int32)(unsafe.Add(a, uint32(l4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = e
	return bG
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	aG = X
	aH = Z
	aI = Y
	aJ = aa
	aK = ab
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ae = 4
	P = at + ae
	Q = b + av
	R = r + ax
	S = au - ae
	T = aw - ae
	goto d
p:
	if r == 0 {
		goto C
	}
	if 3 < uint32(h) {
		o = d
		D = c
		O = h
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap == 0 {
		o = d
		D = c
		O = h
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) < uint32(N) {
		goto c
	}
	if N != 0 {
		goto D
	}
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = d + N
	D = c - bh
	O = bi
j:
	if uint32(D) < 4 {
		X = o
		Y = b
		Z = r
		aa = D
		ab = O
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aq = 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aq)%32)))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	ar = 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	as = 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32((bl<<(uint(ar)%32)|int32(uint32(bm)>>(uint(ar)%32)))&as)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32((bo<<(uint(aq)%32)|int32(uint32(bp)>>6))&as)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bs)
	at = o
	au = D
	av = 1
	aw = O
	ax = -1
	goto i
o:
	if uint32(r) < 2 {
		P = d
		Q = b
		R = r
		S = c
		T = h
		goto d
	}
	if 3 < uint32(h) {
		n = d
		C = c
		L = h
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am == 0 {
		n = d
		C = c
		L = h
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) < uint32(K) {
		goto c
	}
	if K != 0 {
		goto F
	}
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = d + K
	C = c - a5
	L = a6
k:
	if uint32(C) < 4 {
		X = n
		Y = b
		Z = r
		aa = C
		ab = L
		goto b
	}
	ad = 2
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ad)%32)))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	an = 4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ao = 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32((a9<<(uint(an)%32)|int32(uint32(ba)>>(uint(an)%32)))&ao)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32((bc<<(uint(ad)%32)|int32(uint32(bd)>>6))&ao)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(bg)
	at = n
	au = C
	av = ad
	aw = L
	ax = -2
	goto i
F:
	base.MemoryCopy(m, d, am, K)
	goto G
C:
	P = d
	Q = b
	R = 0
	S = c
	T = h
	goto d
D:
	base.MemoryCopy(m, d, ap, N)
	goto E
H:
	aG = s
	aH = 0
	aI = ay
	aJ = t
	aK = y
	goto h
r:
	U = 0
I:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ay = i + U
	if x == U {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(l0+37+az))) = uint8(bt)
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + aA
	U = U + aA
	goto I
s:
	base.MemoryCopy(m, s, aB, V)
	goto t
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, a8, d, a9, ba, x, y, ap, T, aq, bb, z, A, ar, U, bc int32
	var V, as, W, X, bd, at, be, au, o, Y, av, bf, aw, p, Z, aa int32
	var ax, bg, q, ay, az, aA, aB, bh, B, r, aC, c, h, s, aD, i int32
	var bi, t, aE, aF, C, aG, aH, bj, bk, bl, aI, bm, u, ab, D, bn int32
	var l, j, ac, E, aJ, F, bo, aK, aL, G, ad, ae, af, ag, aM, bp int32
	var aN, bq, br, bs, H, aO, v, aP, bt, bu, I, J, e, K, f, bv int32
	var aQ, aR, bw, bx, by, aS, ah, ai, aT, aU, aV, aj, bz, bA, bB, bC int32
	var aW, aX, bD, L, ak, bE, al, bF, n, aY, aZ, a0, a1, w, g, bG int32
	var a2, a3, N, am, O, bH, bI, a4, bJ, bK, bL, P, Q, an, bM, bN int32
	var bO, a5, bP, bQ, bR, a6, bS, bT, bU, bV, bW, bX, bY, R, S, k int32
	var a7 int64
	ao = 0
	a8 = m.G0
	d = a8 - 16416
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = ao
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if a9 != 126 {
		B = l0
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ba&8 == 0 {
		B = l0
		goto b
	}
	x = ao
	y = l0 + 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = x + d
	if x == 8190 {
		goto h
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if base.B2i32(T == 0)|base.B2i32(T == 47) != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(T)
	x = x + 1
	y = y + 2
	goto q
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = B
	c = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aC + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	if s != 42 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bU | 256
	if c != d {
		goto u
	}
i:
	bW = 32810
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bW)
j:
	R = h - 2
	S = c
f:
	aC = R
	c = S + 2
	goto r
v:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bb == aq {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if av == 0 {
		B = l0
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bf
y:
	p = 0
	Z = aw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = p + d
	if 8190 <= uint32(p) {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ax == 0 {
		goto k
	}
	bg = base.I32_extend8_s(ax)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bg)
	p = p + 2
	Z = Z + 1
	goto z
h:
	goto v
w:
	z = 8540087
	A = 0
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn6385(m, z, 61)
	a = m.M
	b = m.StepsLeft
	if z == ar {
		goto A
	}
	U = ar - z
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[69]))))
	if bc != 0 {
		o = A
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[70]))
	if V == 0 {
		o = A
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as == 0 {
		o = A
		goto c
	}
	W = as
	X = V + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bd = Fn6395(m, z, W, U)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto C
	}
D:
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if au != 0 {
		W = au
		X = X + 4
		goto B
	}
	o = A
c:
	Y = o
E:
	if Y != 0 {
		aw = Y
		goto y
	}
	goto x
A:
	Y = 0
	goto E
F:
	o = at + 1
	goto c
C:
	at = W + U
	be = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if be == 61 {
		goto F
	}
	goto D
G:
	q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = aa + q
	if 8189 < uint32(p+q) {
		aB = ay
		goto I
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q+y))))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(az)
	aA = q + 2
	if az != 0 {
		q = aA
		goto H
	}
	aB = aa + aA
I:
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bh)
	B = d
	goto b
k:
	goto G
a:
	m.G0 = d + 16416
	m.StepsLeft = b
	return k
J:
	k = -3
	goto a
l:
	goto J
K:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bX | 256
	bY = 32831
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
	goto j
t:
	if s != 0 {
		goto L
	}
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bC != 0 {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == ak {
		goto O
	}
	al = 0
	if L&32 != 0 {
		k = al
		goto a
	}
	if L&16384 != 0 {
		goto P
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = 2
	m.StepsLeft = b - 1
	Fn6373(m, bQ+bR<<(uint(a6)%32)+r<<(uint(a6)%32), ak-r, 4, 731)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto g
	}
	k = al
	goto a
Q:
	bT = s & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bT)
	goto j
L:
	if s == 63 {
		goto K
	}
	if s != 91 {
		goto Q
	}
	aD = h - 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if i != 33 {
		goto R
	}
S:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	t = h
	aE = bi
T:
	if aE&65535 != 0 {
		goto U
	}
V:
	bj = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bj)
	if base.B2i32(i == 94)|base.B2i32(i == 33) == 0 {
		goto W
	}
	R = t - 2
	S = c
	goto f
X:
	bk = 32859
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	if base.B2i32(i == 94)|base.B2i32(i == 33) != 0 {
		goto Y
	}
	aI = c + 2
Z:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	u = aF
	ab = bm
	D = aI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab&65535 != 91 {
		e = u
		K = ab
		f = D
		goto d
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bn != 58 {
		I = u
		J = D
		goto e
	}
	l = u
	j = D
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l + 2
	E = ac
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 58 == aJ {
		F = E
		goto ad
	}
	if aJ != 0 {
		E = E + 2
		goto ac
	}
	F = 0
ad:
	if F == 0 {
		I = l
		J = j
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if bo != 93 {
		I = l
		J = j
		goto e
	}
	aK = F - ac
	aL = aK >> 1
	G = 9229776
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == 0 {
		goto af
	}
	ae = ac
	af = aL
	ag = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ah
	}
ai:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ad))))
	if bq == 0 {
		goto aj
	}
ak:
	G = G + 8
	goto ae
R:
	if i != 94 {
		t = aD
		aE = i
		goto T
	}
	goto S
U:
	aF = t + 2
	C = aF
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 93 == aG {
		aH = C
		goto am
	}
	if aG != 0 {
		C = C + 2
		goto al
	}
	aH = 0
am:
	if aH != 0 {
		goto X
	}
	goto V
W:
	R = t
	S = c
	goto f
Y:
	bl = 32801
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bl)
	aI = c + 4
	goto Z
an:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bz | 256
	bA = 32861
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bA)
	R = aV
	S = aj
	goto f
m:
	goto an
d:
	bv = K & 255
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bv)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aQ != 45 {
		aS = aQ
		goto n
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if aR == 93 {
		aS = 45
		goto n
	}
	bw = 32813
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bw)
	bx = aR & 255
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ah = by
	ai = f + 6
	aT = e + 4
ao:
	aU = aT + 2
	if ah&65535 != 93 {
		u = aU
		ab = ah
		D = ai
		goto aa
	}
	aV = aU
	aj = ai
	goto m
e:
	e = I
	K = 91
	f = J
	goto d
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bu&16 != 0 {
		e = l
		K = 91
		f = j
		goto d
	}
	goto l
ap:
	br = 32826
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(br)
	bs = int32(uint32(G-9229776) >> 3)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bs)
	H = j + 4
	aO = l + aK
	v = aO + 8
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+6))))
	switch aP - 91 {
	case 0:
		goto aq
	default:
		e = v
		K = aP
		f = H
		goto d
	case 2:
		aV = v
		aj = H
		goto m
	}
aj:
	goto ap
ah:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aM != bp {
		goto ak
	}
	aN = 1
	if aM != 0 {
		ae = ae + 2
		af = af - aN
		ag = ag + aN
		goto ag
	}
	goto ai
aq:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bt != 58 {
		I = v
		J = H
		goto e
	}
	l = v
	j = H
	goto ab
n:
	ah = aS
	ai = f + 2
	aT = e
	goto ao
M:
	aW = d + 8224
	m.StepsLeft = b - 1
	aX = Fn2065(m, aW, aW, d+16414, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto g
	}
	if aX != 0 {
		k = aX
		goto a
	}
	goto N
g:
	m.StepsLeft = b
	return 0
O:
	if base.B2i32(L&16 == 0)&base.B2i32(L&768 != 512) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bE = Fn2066(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	k = bE
	goto a
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ak - r
	aY = 8
	aZ = 0
	if n == aZ {
		w = aZ
		goto o
	}
	a7 = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(aY)
	a0 = base.I32_wrap_i64(a7)
	if uint32(n|aY) < 65536 {
		w = a0
		goto o
	}
	if base.I32_wrap_i64(int64(uint64(a7)>>32)) != 0 {
		goto ar
	}
	a1 = a0
as:
	w = a1
o:
	m.StepsLeft = b - 1
	g = Fn6404(m, w)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto p
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	a2 = 0
	if base.B2i32(bG&3 == a2)|base.B2i32(w == a2) != 0 {
		goto p
	}
	base.MemoryFill(m, g, int32(0), w)
p:
	if g == 0 {
		goto at
	}
	a3 = bF + r
	N = g
	am = n
	O = a3 << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn6373(m, g, n, 8, 730)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto g
	}
	P = g
	Q = a3 << 2
	an = n
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	k = al
	goto a
ar:
	a1 = -1
	goto as
at:
	k = -1
	goto a
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	a4 = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+O)))
	*(*int32)(unsafe.Add(a, uint32(N+a4))) = bK
	N = N + 8
	am = am - 1
	O = O + a4
	goto au
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(bM+Q))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = 4
	bP = *(*int32)(unsafe.Add(a, uint32(P+a5)))
	*(*int32)(unsafe.Add(a, uint32(bO+Q))) = bP
	P = P + 8
	Q = Q + a5
	an = an - 1
	goto aw
u:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if bV == 32810 {
		h = h + 2
		goto s
	}
	goto i
	goto i
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a1, c, a2, d, j, H, ag, p, k, I, J, ah, ai, aj, a3, ak int32
	var a4, al, am, K, L, N, an, ao, ap, a5, a6, a7, a8, a9, aq, ar int32
	var ba, bb, as, at, O, P, Q, au, av, aw, bc, bd, be, bf, ax, bg int32
	var bh, bi, R, S, y, ay, bj, az, bk, z, bl, l, bm, bn, T, U int32
	var V, aA, aB, aC, bo, bp, bq, br, bs, W, aD, bt, X, aE, bu, Y int32
	var aF, g, aG, Z, aH, aa, ab, ac, aI, aJ, aK, bv, bw, bx, by, bz int32
	var bA, aL, A, ad, bB, bC, aM, bD, bE, ae, q, aN, aO, B, aP, bF int32
	var e, r, s, t, n, h, o, C, D, u, aQ, bG, aR, i, bH, bI int32
	var bJ, v, E, af, F, aS, bK, bL, bM, aT, aU, G, w, bN, aV, bO int32
	var aW, aX, aY, aZ, bP, bQ, bR, a0, bS, x, bT, bU, bV, bW, bX, bY int32
	var bZ, f int32
	_, _ = bu, bZ
	a1 = m.G0
	c = a1 - 4240
	m.G0 = c
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	d = l1
	j = l3
	H = a2
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H&65535 != 0 {
		goto r
	}
	ak = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(ak)
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+13)))
	if a4&32 == ak {
		goto j
	}
	al = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	*(*int32)(unsafe.Add(b, uint32(l5)+4)) = al + 1
	if uint32(al) < 2048 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
	f = -1
a:
	m.G0 = c + 4240
	m.StepsLeft = a
	return f
e:
	f = 0
	goto a
g:
	f = 1
	goto a
s:
	if uint32(l2) < uint32(d) {
		f = 1
		goto a
	}
	z = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(z)
	*(*int32)(unsafe.Add(b, _consts[71])) = z
	bl = m.G0
	l = bl - 4096
	m.G0 = l
	bm = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if bm == z {
		goto t
	}
	T = l0
	U = l
	V = 4096
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 0 {
		aC = 1
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(aA)
	aB = 1
	if aA != 0 {
		T = T + 2
		U = U + aB
		V = V - aB
		goto u
	}
	aC = 0
v:
	if aC != 0 {
		g = z
		goto k
	}
w:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bo&64 != 0 {
		goto x
	}
	bs = m.G0
	W = bs - 16
	m.G0 = W
	m.StepsLeft = a - 1
	aD = Fn6245(m, l, W+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	if aD == -1 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	X = Fn6241(m, aD, bt, 67117060)
	b = m.M
	a = m.StepsLeft
	if X == -1 {
		Y = 0
		goto l
	}
	m.StepsLeft = a - 1
	aE = Fn6242(m, X)
	b = m.M
	a = m.StepsLeft
	if aE != 0 {
		Y = aE
		goto l
	}
	m.StepsLeft = a - 1
	bu = Fn6233(m, X)
	b = m.M
	a = m.StepsLeft
	Y = 0
l:
	aF = Y
z:
	m.G0 = W + 16
	g = aF
k:
	m.G0 = l + 4096
	if g == 0 {
		goto A
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bz&64 != 0 {
		goto B
	}
	aL = 732
C:
	A = j + k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if ad == 0 {
		goto D
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+13)))
	if bC&32 == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	*(*int32)(unsafe.Add(b, uint32(l5)+8)) = aM + 1
	if uint32(aM) < 16384 {
		goto m
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
	x = -1
i:
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bT&64 != 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(b, uint32(g)))
	bX = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	Fn6405(m, bX)
	b = m.M
	a = m.StepsLeft
	bY = *(*int32)(unsafe.Add(b, uint32(g)+32))
	m.StepsLeft = a - 1
	Fn6405(m, bY)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6405(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bZ = Fn6233(m, bW)
	b = m.M
	a = m.StepsLeft
	f = x
	goto a
F:
	if I == 0 {
		goto G
	}
	goto s
r:
	ag = 0
	p = H
	k = ag
	I = ag
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = d + k
	ah = p & 65535
	if base.B2i32(ah == 0)|base.B2i32(ah == 47) != 0 {
		goto F
	}
	if uint32(l2) < uint32(J+2) {
		goto g
	}
	*(*uint16)(unsafe.Add(b, uint32(J))) = uint16(p)
	if base.I32_extend16_s(p) < 0 {
		goto I
	}
	ai = I
J:
	aj = 2
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(j+k+aj))))
	p = a3
	k = k + aj
	I = ai
	goto H
I:
	ai = 1
	goto J
j:
	am = c + 144
	K = l0
	L = am
	N = 4096
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N == 0 {
		ap = 1
		goto L
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(an)
	ao = 1
	if an != 0 {
		K = K + 2
		L = L + ao
		N = N - ao
		goto K
	}
	ap = 0
L:
	if ap != 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if a5&64 != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	a9 = Fn6505(m, c+144, c, 1)
	b = m.M
	a = m.StepsLeft
	aq = a9
N:
	if aq != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	if ar&8 == 0 {
		goto c
	}
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(d-2))))
	if ba == 47 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(b, uint32(c)+24))
	as = bb & 61440
	if as != 16384 {
		goto O
	}
P:
	if uint32(l2) < uint32(d+2) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
c:
	bh = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	*(*int32)(unsafe.Add(b, uint32(l4)+4)) = bh + 1
	m.StepsLeft = a - 1
	bi = Fn2066(m, l0, l4, l5, c)
	b = m.M
	a = m.StepsLeft
	f = bi
	goto a
M:
	a6 = *(*int32)(unsafe.Add(b, uint32(l4)+40))
	m.StepsLeft = a - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, am, c)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		aq = a7
		goto N
	}
b:
	m.StepsLeft = a
	return 0
O:
	if as != 40960 {
		goto c
	}
	at = c + 144
	O = l0
	P = at
	Q = 4096
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		aw = 1
		goto R
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(au)
	av = 1
	if au != 0 {
		O = O + 2
		P = P + av
		Q = Q - av
		goto Q
	}
	aw = 0
R:
	if aw != 0 {
		goto c
	}
	if ar&64 != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	bf = Fn6505(m, c+144, c, 0)
	b = m.M
	a = m.StepsLeft
	ax = bf
T:
	if ax != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bg&61440 != 16384 {
		goto c
	}
	goto P
S:
	bc = *(*int32)(unsafe.Add(b, uint32(l4)+44))
	m.StepsLeft = a - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, at, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	ax = bd
	goto T
G:
	R = j + k
	S = p
	y = J
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S&65535 != 47 {
		goto V
	}
	ay = y + 2
	if uint32(l2) < uint32(ay) {
		goto g
	}
	bj = 47
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(bj)
	az = R + 2
	bk = int32(*(*uint16)(unsafe.Add(b, uint32(az))))
	R = az
	S = bk
	y = ay
	goto U
V:
	d = y
	j = R
	H = S
	goto q
t:
	bn = 46
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bn)
	goto w
x:
	bp = *(*int32)(unsafe.Add(b, uint32(l4)+36))
	m.StepsLeft = a - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	g = bq
	goto k
y:
	*(*int32)(unsafe.Add(b, _consts[71])) = 44
	aF = 0
	goto z
A:
	aG = *(*int32)(unsafe.Add(b, uint32(l4)+24))
	if aG == 0 {
		goto e
	}
	Z = -2
	aH = c + 144
	aa = l0
	ab = aH
	ac = 4096
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == 0 {
		aK = 1
		goto X
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	*(*uint8)(unsafe.Add(b, uint32(ab))) = uint8(aI)
	aJ = 1
	if aI != 0 {
		aa = aa + 2
		ab = ab + aJ
		ac = ac - aJ
		goto W
	}
	aK = 0
X:
	if aK != 0 {
		f = Z
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	bw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aH, bv)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw != 0 {
		f = Z
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if by&4 == 0 {
		goto e
	}
	f = Z
	goto a
B:
	bA = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	aL = bA
	goto C
D:
	x = 0
	goto i
m:
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+9)))
	if bD == 46 {
		goto Y
	}
Z:
	ae = ad + 9
	q = d
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) < uint32(l2) {
		goto ab
	}
	B = q
ac:
	if uint32(B) < uint32(l2) {
		goto ad
	}
	bF = 0
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(bF)
	x = 1
	goto i
Y:
	bE = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if bE != 46 {
		goto h
	}
	goto Z
ab:
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(aN)
	aO = q + 2
	if aN != 0 {
		ae = ae + 1
		q = aO
		goto aa
	}
	B = aO
	goto ac
ae:
	e = d
	r = j
	s = aP
	t = aP
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = r
	h = s
	o = t
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(A) <= uint32(n) {
		goto ag
	}
	C = n + 2
	D = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if D != 32810 {
		goto ah
	}
	i = C
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(A) <= uint32(i) {
		goto n
	}
	bH = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if bH != 32810 {
		goto n
	}
	i = i + 2
	goto ai
ad:
	aP = 0
	goto ae
o:
	m.StepsLeft = a - 1
	a0 = Fn2065(m, l0, B-2, l2, A, l4, l5)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if a0 == 0 {
		goto h
	}
	x = a0
	goto i
aj:
	bR = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(bR)
	goto h
p:
	goto aj
d:
	if h != 0 {
		e = h
		r = o
		s = h
		t = o
		goto f
	}
	goto p
ag:
	bQ = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bQ == 0 {
		goto o
	}
	goto d
ak:
	bP = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bP == D {
		e = e + 2
		r = C
		s = h
		t = o
		goto f
	}
	goto d
al:
	v = 0
	E = aR
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = E + 2
	F = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if F != 32826 {
		goto an
	}
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(af))))
	if uint32(aS) <= 11 {
		goto ao
	}
	aU = v
ap:
	G = aU
	w = E + 4
aq:
	bN = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if bN != 32813 {
		goto ar
	}
	if uint32(F) <= uint32(u) {
		goto as
	}
	aX = G
at:
	aY = aX
	aZ = w + 4
au:
	v = aY
	E = aZ
	goto am
av:
	bJ = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bJ != 0 {
		e = e + 2
		r = C
		s = h
		t = o
		goto f
	}
	goto d
ah:
	if D == 32831 {
		goto av
	}
	if D != 32859 {
		goto ak
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if u == 0 {
		goto d
	}
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(n)+2)))
	bG = base.B2i32(aQ == 32801)
	if aQ == 32801 {
		goto aw
	}
	aR = C
ax:
	goto al
aw:
	aR = n + 4
	goto ax
ay:
	if i == A {
		goto o
	}
	bI = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bI == 0 {
		goto p
	}
	n = i
	h = e + 2
	o = i - 2
	goto af
n:
	goto ay
az:
	if v == bG {
		goto d
	}
	e = e + 2
	r = af
	s = h
	t = o
	goto f
an:
	if F == 32861 {
		goto az
	}
	G = v
	w = af
	goto aq
ao:
	bK = *(*int32)(unsafe.Add(b, uint32(aS<<3)+uint32(_consts[73])))
	m.StepsLeft = a - 1
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, u)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		goto aA
	}
	aT = v
aB:
	aU = aT
	goto ap
aA:
	aT = 1
	goto aB
ar:
	if u == F {
		goto aC
	}
	aV = G
aD:
	aY = aV
	aZ = w
	goto au
aC:
	aV = 1
	goto aD
as:
	bO = int32(*(*uint16)(unsafe.Add(b, uint32(w)+2)))
	if uint32(u) <= uint32(bO) {
		goto aE
	}
	aW = G
aF:
	aX = aW
	goto at
aE:
	aW = 1
	goto aF
E:
	bU = *(*int32)(unsafe.Add(b, uint32(l4)+28))
	m.StepsLeft = a - 1
	m.T0[bU].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	f = x
	goto a
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn4852(m)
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
	bx = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = by
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bf = Fn3109(m, be, g, c+96, 3, c+112)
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
	Fn4827(m, g)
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
	bp = Fn4584(m, X)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, X)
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
	e = Fn4851(m)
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
	bu = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[78]))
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
	aQ = Fn3109(m, aP, e, c+112, 1, c+96)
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
	Fn4827(m, e)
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
		V = 8463158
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
	a6 = Fn656(m, x)
	a = m.M
	b = m.StepsLeft
	r = a6
c:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a1 + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 77, 8456882, c - -64)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, q)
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
	i = Fn4851(m)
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
	bt = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bt
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(i)+23)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	az = Fn3109(m, ay, i, c+112, 1, c+96)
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
	Fn4827(m, i)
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
	Fn4547(m, c+112)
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
	h = Fn4851(m)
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
	bs = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bs
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ac = Fn3109(m, ab, h, c+112, s, s)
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
	Fn4827(m, h)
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
		H = 8463158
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
	as = Fn656(m, t)
	a = m.M
	b = m.StepsLeft
	l = as
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an + I
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 77, 8456830, c+I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, k)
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
	Fn2961(m, l0, 0, 2, 1, 39, 8538794, c)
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
	H = 8477279
	goto l
K:
	l = 8481381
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
	Fn2961(m, l0, 0, 2, 1, 39, 8578262, c+32)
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
	aL = Fn753(m, N, aK, 2, w, w, w)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, N)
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
	Fn4827(m, e)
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
	Fn2961(m, l0, 0, 2, 1, 39, 8578335, c+48)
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
	V = 8477279
	goto i
z:
	r = 8481381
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
	Fn2961(m, l0, 0, 2, 1, 39, 8578153, c+80)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bJ, dP, d, bK, bL, an, n, ao, o, ap, bM, dQ, dR, aq, bN, bO int32
	var bP, ar, as, dS, dT, dU, bQ, c, bR, bS, at, p, au, q, av, bT int32
	var dV, dW, aw, bU, bV, bW, ax, ay, dX, dY, dZ, bX, bY, az, r, aA int32
	var s, aB, bZ, d0, d1, aC, b0, b1, b2, aD, aE, d2, d3, d4, b3, b4 int32
	var d5, d6, b5, d7, d8, b6, d9, ea, b7, aF, b8, aG, t, u, aH, eb int32
	var ec, b9, ca, cb, T, U, ed, ee, ef, eg, eh, cc, ei, ej, cd, aI int32
	var ce, aJ, v, w, aK, ek, el, cf, cg, ch, V, W, em, en, eo, ci int32
	var ep, eq, cj, aL, ck, aM, x, y, aN, er, es, cl, cm, cn, X, Y int32
	var et, eu, ev, ew, co, ex, aO, ey, aP, cp, ez, eA, eB, cq, eC, eD int32
	var eE, cr, aQ, cs, aR, z, A, aS, eF, eG, ct, cu, cv, Z, aa, eH int32
	var eI, eJ, aT, eK, cw, eL, cx, aU, cy, aV, B, C, aW, eM, eN, cz int32
	var cA, cB, ab, ac, eO, eP, eQ, cC, aX, cD, aY, D, E, aZ, eR, eS int32
	var cE, cF, cG, ad, ae, eT, eU, eV, cH, cI, a0, F, a1, G, a2, cJ int32
	var eW, eX, a3, cK, cL, cM, a4, a5, eY, eZ, e0, cN, a6, cO, a7, a8 int32
	var a9, af, cP, ba, bb, e1, e2, e3, cQ, bc, e4, cR, e5, e6, cS, e7 int32
	var bd, cT, cU, cV, cW, e8, e9, fa, fb, cX, cY, be, H, bf, I, bg int32
	var cZ, fc, fd, bh, c0, c1, c2, bi, bj, fe, ff, fg, c3, c4, fh, c5 int32
	var c6, c7, fi, c8, bk, c9, da, fj, db, dc, dd, fk, de, df, dg, fl int32
	var dh, bl, J, fm, ag, fn, ah, fo, ai, fp, bm, j, di, dj, dk, dl int32
	var bn, dm, dn, do, bo, dp, dq, fq, K, dr, L, fr, bp, bq, fs, ft int32
	var i, fu, fv, fw, ds, dt, du, aj, dv, br, fx, N, fy, dw, fz, bs int32
	var fA, fB, ak, f, dx, dy, bt, O, bu, P, bv, dz, fC, fD, bw, dA int32
	var dB, dC, bx, by, fE, fF, fG, fH, fI, dD, dE, bz, Q, bA, R, bB int32
	var dF, fJ, fK, bC, dG, dH, dI, bD, bE, fL, fM, fN, fO, fP, fQ, fR int32
	var bF, dJ, al, bG, fS, S, fT, dK, fU, bH, fV, fW, am, fX, fY, fZ int32
	var f0, dL, f1, f2, f3, dM, f4, g, dN, f5, f6, h, f7, f8, k, f9 int32
	var ga, gb, dO, l, gc, gd, ge, e int32
	var bI, gf int64
	_, _, _, _ = ez, fZ, f2, ge
	bJ = 0
	dP = m.G0
	d = dP - 176
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+172)) = bJ
	bK = 8565097
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bL != 0 {
		goto L
	}
	bP = bK
M:
	ar = bP
	as = 0
p:
	m.StepsLeft = a - 1
	dS = Fn6299(m, as)
	b = m.M
	a = m.StepsLeft
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	m.StepsLeft = a - 1
	dU = Fn6299(m, dT)
	b = m.M
	a = m.StepsLeft
	if dS-dU != 0 {
		goto N
	}
	bQ = 6
O:
	c = l1 + bQ
	bR = 8445128
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bS != 0 {
		goto P
	}
	bW = bR
Q:
	ax = bW
	ay = 0
q:
	m.StepsLeft = a - 1
	dX = Fn6299(m, ay)
	b = m.M
	a = m.StepsLeft
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	dZ = Fn6299(m, dY)
	b = m.M
	a = m.StepsLeft
	if dX-dZ == 0 {
		goto R
	}
	b7 = 8391154
	aF = 0
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b8 == aF {
		T = b7
		U = aF
		goto h
	}
	aG = c + 1
	t = b7
	u = b8
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aH == 0 {
		goto T
	}
	if u == aH {
		goto r
	}
	m.StepsLeft = a - 1
	eb = Fn6299(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ec = Fn6299(m, aH)
	b = m.M
	a = m.StepsLeft
	if eb == ec {
		goto r
	}
	T = t
	U = u
h:
	m.StepsLeft = a - 1
	ed = Fn6299(m, U)
	b = m.M
	a = m.StepsLeft
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	m.StepsLeft = a - 1
	ef = Fn6299(m, ee)
	b = m.M
	a = m.StepsLeft
	if ed-ef == 0 {
		goto U
	}
	cd = 8398960
	aI = 0
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ce == aI {
		V = cd
		W = aI
		goto i
	}
	aJ = c + 1
	v = cd
	w = ce
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aK == 0 {
		goto W
	}
	if w == aK {
		goto s
	}
	m.StepsLeft = a - 1
	ek = Fn6299(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	el = Fn6299(m, aK)
	b = m.M
	a = m.StepsLeft
	if ek == el {
		goto s
	}
	V = v
	W = w
i:
	m.StepsLeft = a - 1
	em = Fn6299(m, W)
	b = m.M
	a = m.StepsLeft
	en = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	eo = Fn6299(m, en)
	b = m.M
	a = m.StepsLeft
	if em-eo == 0 {
		goto X
	}
	cj = 8399030
	aL = 0
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ck == aL {
		X = cj
		Y = aL
		goto j
	}
	aM = c + 1
	x = cj
	y = ck
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aN == 0 {
		goto Z
	}
	if y == aN {
		goto t
	}
	m.StepsLeft = a - 1
	er = Fn6299(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	es = Fn6299(m, aN)
	b = m.M
	a = m.StepsLeft
	if er == es {
		goto t
	}
	X = x
	Y = y
j:
	m.StepsLeft = a - 1
	et = Fn6299(m, Y)
	b = m.M
	a = m.StepsLeft
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	m.StepsLeft = a - 1
	ev = Fn6299(m, eu)
	b = m.M
	a = m.StepsLeft
	if et-ev == 0 {
		goto aa
	}
	cr = 8455130
	aQ = 0
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cs == aQ {
		Z = cr
		aa = aQ
		goto k
	}
	aR = c + 1
	z = cr
	A = cs
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aS == 0 {
		goto ac
	}
	if A == aS {
		goto u
	}
	m.StepsLeft = a - 1
	eF = Fn6299(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eG = Fn6299(m, aS)
	b = m.M
	a = m.StepsLeft
	if eF == eG {
		goto u
	}
	Z = z
	aa = A
k:
	m.StepsLeft = a - 1
	eH = Fn6299(m, aa)
	b = m.M
	a = m.StepsLeft
	eI = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	m.StepsLeft = a - 1
	eJ = Fn6299(m, eI)
	b = m.M
	a = m.StepsLeft
	if eH-eJ == 0 {
		goto ad
	}
	cx = 8399116
	aU = 0
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cy == aU {
		ab = cx
		ac = aU
		goto l
	}
	aV = c + 1
	B = cx
	C = cy
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aW == 0 {
		goto af
	}
	if C == aW {
		goto v
	}
	m.StepsLeft = a - 1
	eM = Fn6299(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eN = Fn6299(m, aW)
	b = m.M
	a = m.StepsLeft
	if eM == eN {
		goto v
	}
	ab = B
	ac = C
l:
	m.StepsLeft = a - 1
	eO = Fn6299(m, ac)
	b = m.M
	a = m.StepsLeft
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	m.StepsLeft = a - 1
	eQ = Fn6299(m, eP)
	b = m.M
	a = m.StepsLeft
	if eO-eQ == 0 {
		goto ag
	}
	cC = 8433092
	aX = 0
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cD == aX {
		ad = cC
		ae = aX
		goto m
	}
	aY = c + 1
	D = cC
	E = cD
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aZ == 0 {
		goto ai
	}
	if E == aZ {
		goto w
	}
	m.StepsLeft = a - 1
	eR = Fn6299(m, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eS = Fn6299(m, aZ)
	b = m.M
	a = m.StepsLeft
	if eR == eS {
		goto w
	}
	ad = D
	ae = E
m:
	m.StepsLeft = a - 1
	eT = Fn6299(m, ae)
	b = m.M
	a = m.StepsLeft
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	m.StepsLeft = a - 1
	eV = Fn6299(m, eU)
	b = m.M
	a = m.StepsLeft
	if eT-eV == 0 {
		goto aj
	}
	cH = 8564865
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cI != 0 {
		goto ak
	}
	cM = cH
al:
	a4 = cM
	a5 = 0
x:
	m.StepsLeft = a - 1
	eY = Fn6299(m, a5)
	b = m.M
	a = m.StepsLeft
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	m.StepsLeft = a - 1
	e0 = Fn6299(m, eZ)
	b = m.M
	a = m.StepsLeft
	if eY-e0 == 0 {
		goto am
	}
	cX = 8564841
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cY != 0 {
		goto an
	}
	c2 = cX
ao:
	bi = c2
	bj = 0
y:
	m.StepsLeft = a - 1
	fe = Fn6299(m, bj)
	b = m.M
	a = m.StepsLeft
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	m.StepsLeft = a - 1
	fg = Fn6299(m, ff)
	b = m.M
	a = m.StepsLeft
	if fe-fg == 0 {
		goto ap
	}
	dM = 0
	m.StepsLeft = a - 1
	Fn2960(m, l0, l5, l3, 2, 1, 61, 8510693, dM)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	e = dM
b:
	m.G0 = d + 176
	m.StepsLeft = a
	return e
L:
	an = l1 + 1
	n = bK
	ao = 5
	o = bL
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bM = 0
	if base.B2i32(ap == bM)|base.B2i32(ao == bM) != 0 {
		ar = n
		as = o
		goto p
	}
	if o != ap {
		goto ar
	}
as:
	aq = 1
	bN = n + aq
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bO != 0 {
		an = an + aq
		n = bN
		ao = ao - aq
		o = bO
		goto aq
	}
	bP = bN
	goto M
ar:
	m.StepsLeft = a - 1
	dQ = Fn6299(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dR = Fn6299(m, ap)
	b = m.M
	a = m.StepsLeft
	if dQ != dR {
		ar = n
		as = o
		goto p
	}
	goto as
N:
	bQ = bJ
	goto O
P:
	at = c + 1
	p = bR
	au = 3
	q = bS
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	bT = 0
	if base.B2i32(av == bT)|base.B2i32(au == bT) != 0 {
		ax = p
		ay = q
		goto q
	}
	if q != av {
		goto au
	}
av:
	aw = 1
	bU = p + aw
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bV != 0 {
		at = at + aw
		p = bU
		au = au - aw
		q = bV
		goto at
	}
	bW = bU
	goto Q
au:
	m.StepsLeft = a - 1
	dV = Fn6299(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dW = Fn6299(m, av)
	b = m.M
	a = m.StepsLeft
	if dV != dW {
		ax = p
		ay = q
		goto q
	}
	goto av
R:
	bX = 8558361
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if bY != 0 {
		goto aw
	}
	b2 = bX
ax:
	aD = b2
	aE = 0
z:
	m.StepsLeft = a - 1
	d2 = Fn6299(m, aE)
	b = m.M
	a = m.StepsLeft
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	m.StepsLeft = a - 1
	d4 = Fn6299(m, d3)
	b = m.M
	a = m.StepsLeft
	if d2-d4 != 0 {
		b5 = 2097152
		goto A
	}
	b3 = 0
	m.StepsLeft = a - 1
	b4 = Fn6377(m, c+15, b3, 10)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if 0 <= b4 {
		b5 = b4
		goto A
	}
	m.StepsLeft = a - 1
	Fn668(m, 2, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	e = b3
	goto b
A:
	m.StepsLeft = a - 1
	d7 = Fn6384(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if d7 != 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	d8 = Fn6398(m, l2, 8566914)
	b = m.M
	a = m.StepsLeft
	b6 = base.B2i32(d8 == 0)
az:
	m.StepsLeft = a - 1
	d9 = Fn914(m, b6, b5)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	e = d9
	goto b
aw:
	az = c + 5
	r = bX
	aA = 10
	s = bY
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	bZ = 0
	if base.B2i32(aB == bZ)|base.B2i32(aA == bZ) != 0 {
		aD = r
		aE = s
		goto z
	}
	if s != aB {
		goto aB
	}
aC:
	aC = 1
	b0 = r + aC
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if b1 != 0 {
		az = az + aC
		r = b0
		aA = aA - aC
		s = b1
		goto aA
	}
	b2 = b0
	goto ax
aB:
	m.StepsLeft = a - 1
	d0 = Fn6299(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d1 = Fn6299(m, aB)
	b = m.M
	a = m.StepsLeft
	if d0 != d1 {
		aD = r
		aE = s
		goto z
	}
	goto aC
a:
	m.StepsLeft = a
	return 0
ay:
	b6 = 4
	goto az
aD:
	T = ca
	U = aF
	goto h
T:
	T = t
	U = u
	goto h
r:
	b9 = 1
	ca = t + b9
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cb != 0 {
		aG = aG + b9
		t = ca
		u = cb
		goto S
	}
	goto aD
U:
	m.StepsLeft = a - 1
	eg = Fn6384(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if eg != 0 {
		goto aE
	}
	m.StepsLeft = a - 1
	eh = Fn6398(m, l2, 8566914)
	b = m.M
	a = m.StepsLeft
	cc = base.B2i32(eh == 0)
aF:
	m.StepsLeft = a - 1
	ei = Fn904(m, cc)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	e = ei
	goto b
aE:
	cc = 4
	goto aF
aG:
	V = cg
	W = aI
	goto i
W:
	V = v
	W = w
	goto i
s:
	cf = 1
	cg = v + cf
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if ch != 0 {
		aJ = aJ + cf
		v = cg
		w = ch
		goto V
	}
	goto aG
X:
	ci = 0
	m.StepsLeft = a - 1
	ep = Fn3021(m, 9230232, ci, ci, 8519192)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	e = ep
	goto b
aH:
	X = cm
	Y = aL
	goto j
Z:
	X = x
	Y = y
	goto j
t:
	cl = 1
	cm = x + cl
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cn != 0 {
		aM = aM + cl
		x = cm
		y = cn
		goto Y
	}
	goto aH
aa:
	if l3&128 == 0 {
		goto B
	}
	ew = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if ew&1 != 0 {
		goto B
	}
	co = 0
	m.StepsLeft = a - 1
	Fn2960(m, l0, l5, l3, 2, 1, 15, 8452392, co)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	e = co
	goto b
B:
	m.StepsLeft = a - 1
	aO = Fn4880(m, 1, 8)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, _consts[84]))
	*(*int32)(unsafe.Add(b, uint32(aO))) = aP
	if aP != 0 {
		goto aI
	}
	eB = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	cq = Fn913(m, 0, 16384, eB)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[84])) = cq
	*(*int32)(unsafe.Add(b, uint32(aO))) = cq
aJ:
	m.StepsLeft = a - 1
	eD = Fn3021(m, 9230268, aO, 0, 8519340)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	e = eD
	goto b
aI:
	cp = 0
	m.StepsLeft = a - 1
	ez = Fn3042(m, aP, cp, cp)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto aJ
c:
	e = 0
	goto b
d:
	dN = d + 24
	base.MemoryFill(m, dN, int32(0), int32(144))
	if g < 3 {
		goto e
	}
	m.StepsLeft = a - 1
	f5 = Fn6224(m, g, dN)
	b = m.M
	a = m.StepsLeft
	if f5 != 0 {
		goto e
	}
	f6 = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if f6&61440 != 49152 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn4851(m)
	b = m.M
	a = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	bI = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = bI
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = bI
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = bI
	f8 = 1
	*(*uint8)(unsafe.Add(b, uint32(h)+4)) = uint8(f8)
	gf = int64(*(*int32)(unsafe.Add(b, _consts[86])))
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = gf
	*(*int32)(unsafe.Add(b, uint32(h))) = g
	m.StepsLeft = a - 1
	k = Fn3021(m, 8661276, h, 0, 8566917)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if k == 0 {
		goto aK
	}
	gb = *(*int32)(unsafe.Add(b, uint32(k)+84))
	*(*int32)(unsafe.Add(b, uint32(k)+84)) = gb | 16
aL:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = 8661312
	e = k
	goto b
aM:
	Z = cu
	aa = aQ
	goto k
ac:
	Z = z
	aa = A
	goto k
u:
	ct = 1
	cu = z + ct
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if cv != 0 {
		aR = aR + ct
		z = cu
		A = cv
		goto ab
	}
	goto aM
ad:
	aT = 0
	if l3&128 == aT {
		g = aT
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if eK&1 != 0 {
		g = aT
		goto d
	}
	cw = 0
	m.StepsLeft = a - 1
	Fn2960(m, l0, l5, l3, 2, 1, 15, 8452392, cw)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	e = cw
	goto b
aN:
	ab = cA
	ac = aU
	goto l
af:
	ab = B
	ac = C
	goto l
v:
	cz = 1
	cA = B + cz
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if cB != 0 {
		aV = aV + cz
		B = cA
		C = cB
		goto ae
	}
	goto aN
ag:
	g = 1
	goto d
aO:
	ad = cF
	ae = aX
	goto m
ai:
	ad = D
	ae = E
	goto m
w:
	cE = 1
	cF = D + cE
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cG != 0 {
		aY = aY + cE
		D = cF
		E = cG
		goto ah
	}
	goto aO
aj:
	g = 2
	goto d
ak:
	a0 = c + 1
	F = cH
	a1 = 2
	G = cI
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	cJ = 0
	if base.B2i32(a2 == cJ)|base.B2i32(a1 == cJ) != 0 {
		a4 = F
		a5 = G
		goto x
	}
	if G != a2 {
		goto aQ
	}
aR:
	a3 = 1
	cK = F + a3
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if cL != 0 {
		a0 = a0 + a3
		F = cK
		a1 = a1 - a3
		G = cL
		goto aP
	}
	cM = cK
	goto al
aQ:
	m.StepsLeft = a - 1
	eW = Fn6299(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eX = Fn6299(m, a2)
	b = m.M
	a = m.StepsLeft
	if eW != eX {
		a4 = F
		a5 = G
		goto x
	}
	goto aR
am:
	cN = *(*int32)(unsafe.Add(b, _consts[87]))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	cO = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if base.B2i32(a6 == 0)|base.B2i32(a6 != cO) != 0 {
		ba = a6
		bb = cO
		goto C
	}
	a7 = cN + 1
	a8 = 8467281
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if af == 0 {
		ba = af
		bb = a9
		goto C
	}
	cP = 1
	if af == a9 {
		a7 = a7 + cP
		a8 = a8 + cP
		goto aS
	}
	ba = af
	bb = a9
C:
	if ba-bb != 0 {
		goto aT
	}
	if l3&128 == 0 {
		goto D
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if e2&1 != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn2960(m, l0, l5, l3, 2, 1, 15, 8452392, 0)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto c
aT:
	m.StepsLeft = a - 1
	Fn2960(m, l0, l5, l3, 2, 1, 15, 8535199, 0)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto c
D:
	cQ = c + 3
	m.StepsLeft = a - 1
	bc = Fn6377(m, cQ, d+24, 10)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if cQ != cR {
		goto aU
	}
aV:
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 61, 8543284, 0)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto c
aW:
	cS = 0
	if base.B2i32(bc < 3)&base.B2i32(cS <= bc) == cS {
		goto aX
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 52
	bd = *(*int32)(unsafe.Add(b, _consts[71]))
	cT = *(*int32)(unsafe.Add(b, _consts[89]))
	if cT == 0 {
		goto aY
	}
	cV = cT
aZ:
	if uint32(bd) <= 76 {
		goto a0
	}
	cW = 0
a1:
	e8 = int32(*(*uint16)(unsafe.Add(b, uint32(cW<<1)+uint32(_consts[90]))))
	e9 = *(*int32)(unsafe.Add(b, uint32(cV)+20))
	m.StepsLeft = a - 1
	fa = Fn6301(m, e8+10453308, e9)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = fa
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bd
	*(*int32)(unsafe.Add(b, uint32(d))) = bc
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 23, 8431989, d)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto c
aU:
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(cR))))
	if e5 == 0 {
		goto aW
	}
	goto aV
aX:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 3
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 64, 8516928, d+16)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto c
aY:
	cU = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = cU
	cV = cU
	goto aZ
a0:
	cW = bd
	goto a1
an:
	be = c + 1
	H = cX
	bf = 6
	I = cY
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	cZ = 0
	if base.B2i32(bg == cZ)|base.B2i32(bf == cZ) != 0 {
		bi = H
		bj = I
		goto y
	}
	if I != bg {
		goto a3
	}
a4:
	bh = 1
	c0 = H + bh
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	if c1 != 0 {
		be = be + bh
		H = c0
		bf = bf - bh
		I = c1
		goto a2
	}
	c2 = c0
	goto ao
a3:
	m.StepsLeft = a - 1
	fc = Fn6299(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fd = Fn6299(m, bg)
	b = m.M
	a = m.StepsLeft
	if fc != fd {
		bi = H
		bj = I
		goto y
	}
	goto a4
ap:
	c3 = 114
	m.StepsLeft = a - 1
	c4 = Fn6385(m, l2, c3)
	b = m.M
	a = m.StepsLeft
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if fh == c3 {
		goto a5
	}
	c5 = 0
a6:
	if c5 != 0 {
		goto E
	}
	c6 = 43
	m.StepsLeft = a - 1
	c7 = Fn6385(m, l2, c6)
	b = m.M
	a = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	if fi == c6 {
		goto a7
	}
	c8 = 0
a8:
	if c8 != 0 {
		goto E
	}
	bk = 0
a9:
	c9 = 119
	m.StepsLeft = a - 1
	da = Fn6385(m, l2, c9)
	b = m.M
	a = m.StepsLeft
	fj = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	if fj == c9 {
		goto ba
	}
	db = 0
bb:
	if db != 0 {
		goto F
	}
	dc = 43
	m.StepsLeft = a - 1
	dd = Fn6385(m, l2, dc)
	b = m.M
	a = m.StepsLeft
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(dd))))
	if fk == dc {
		goto bc
	}
	de = 0
bd:
	if de != 0 {
		goto F
	}
	df = 97
	m.StepsLeft = a - 1
	dg = Fn6385(m, l2, df)
	b = m.M
	a = m.StepsLeft
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(dg))))
	if fl == df {
		goto be
	}
	dh = 0
bf:
	if dh == 0 {
		bl = bk
		goto bg
	}
F:
	bl = bk | 2
bg:
	J = c + 6
	if J&3 == 0 {
		j = J
		goto f
	}
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if fm == 0 {
		goto bh
	}
	ag = c + 7
	if ag&3 == 0 {
		j = ag
		goto f
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if fn == 0 {
		K = ag
		goto g
	}
	ah = c + 8
	if ah&3 == 0 {
		j = ah
		goto f
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if fo == 0 {
		K = ah
		goto g
	}
	ai = c + 9
	if ai&3 == 0 {
		j = ai
		goto f
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if fp == 0 {
		K = ai
		goto g
	}
	bm = c + 10
	if bm&3 != 0 {
		K = bm
		goto g
	}
	j = bm
f:
	di = j - 5
	dj = j - 4
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = 4
	dl = di + dk
	bn = dj + dk
	dm = *(*int32)(unsafe.Add(b, uint32(bn)))
	dn = -2139062144
	if (16843008-dm|dm)&dn == dn {
		di = dl
		dj = bn
		goto bi
	}
	do = dl
	bo = bn
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dp = 1
	dq = do + dp
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if fq != 0 {
		do = dq
		bo = bo + dp
		goto bj
	}
	K = dq
g:
	dr = K - J
bk:
	m.StepsLeft = a - 1
	L = Fn4882(m, J, dr)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn6401(m, L, 8558216)
	b = m.M
	a = m.StepsLeft
	if bp == 0 {
		goto bl
	}
	m.StepsLeft = a - 1
	i = Fn3062(m, bp+10, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if i == 0 {
		goto bm
	}
	fw = 0
	*(*uint8)(unsafe.Add(b, uint32(bp))) = uint8(fw)
	ds = 1
	dt = L + ds
	du = 8565129
	aj = d + 172
	if dt != 0 {
		br = dt
		goto G
	}
	dv = *(*int32)(unsafe.Add(b, uint32(aj)))
	if dv != 0 {
		br = dv
		goto G
	}
	ak = 0
n:
	f = ak
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto H
	}
	dx = 8558227
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dy != 0 {
		goto bo
	}
	dC = dx
bp:
	bx = dC
	by = 0
I:
	m.StepsLeft = a - 1
	fE = Fn6299(m, by)
	b = m.M
	a = m.StepsLeft
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	m.StepsLeft = a - 1
	fG = Fn6299(m, fF)
	b = m.M
	a = m.StepsLeft
	if fE-fG == 0 {
		goto bq
	}
	dD = 8558186
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dE != 0 {
		goto br
	}
	dI = dD
bs:
	bD = dI
	bE = 0
J:
	m.StepsLeft = a - 1
	fL = Fn6299(m, bE)
	b = m.M
	a = m.StepsLeft
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	m.StepsLeft = a - 1
	fN = Fn6299(m, fM)
	b = m.M
	a = m.StepsLeft
	if fL-fN == 0 {
		goto bt
	}
	m.StepsLeft = a - 1
	fQ = Fn2128(m, i, f, bl&ds, bl&2, l5)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bF = fQ
K:
	if bF == -1 {
		goto H
	}
	dJ = 8565129
	al = d + 172
	bG = *(*int32)(unsafe.Add(b, uint32(al)))
	if bG != 0 {
		goto bu
	}
	am = 0
o:
	f = am
	goto bn
E:
	bk = 1
	goto a9
a5:
	c5 = c4
	goto a6
a7:
	c8 = c7
	goto a8
ba:
	db = da
	goto bb
bc:
	de = dd
	goto bd
be:
	dh = dg
	goto bf
bh:
	dr = 0
	goto bk
bl:
	bq = 0
	m.StepsLeft = a - 1
	Fn4371(m, bq, 8510667, bq)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, L)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	e = bq
	goto b
bm:
	m.StepsLeft = a - 1
	Fn4827(m, L)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = a - 1
	fx = Fn6400(m, br, du)
	b = m.M
	a = m.StepsLeft
	N = fx + br
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if fy == 0 {
		goto bv
	}
	m.StepsLeft = a - 1
	fz = Fn6388(m, N, du)
	b = m.M
	a = m.StepsLeft
	bs = fz + N
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if fA != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(b, uint32(aj))) = 0
	ak = N
	goto n
bv:
	dw = 0
	*(*int32)(unsafe.Add(b, uint32(aj))) = dw
	ak = dw
	goto n
bw:
	fB = 0
	*(*uint8)(unsafe.Add(b, uint32(bs))) = uint8(fB)
	*(*int32)(unsafe.Add(b, uint32(aj))) = bs + 1
	ak = N
	goto n
bx:
	m.StepsLeft = a - 1
	Fn4827(m, L)
	b = m.M
	a = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(b, _consts[49]))
	if fY != 0 {
		goto by
	}
	if f == 0 {
		goto bz
	}
	dL = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 20, 8418589, dL)
	b = m.M
	a = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f2 = Fn3023(m, i, 3)
	b = m.M
	a = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	e = dL
	goto b
H:
	goto bx
bo:
	bt = f + 1
	O = dx
	bu = 4
	P = dy
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	dz = 0
	if base.B2i32(bv == dz)|base.B2i32(bu == dz) != 0 {
		bx = O
		by = P
		goto I
	}
	if P != bv {
		goto bB
	}
bC:
	bw = 1
	dA = O + bw
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if dB != 0 {
		bt = bt + bw
		O = dA
		bu = bu - bw
		P = dB
		goto bA
	}
	dC = dA
	goto bp
bB:
	m.StepsLeft = a - 1
	fC = Fn6299(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fD = Fn6299(m, bv)
	b = m.M
	a = m.StepsLeft
	if fC != fD {
		bx = O
		by = P
		goto I
	}
	goto bC
bq:
	m.StepsLeft = a - 1
	fH = Fn2128(m, i, f+5, 1, 0, l5)
	b = m.M
	a = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bF = fH
	goto K
br:
	bz = f + 1
	Q = dD
	bA = 5
	R = dE
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	dF = 0
	if base.B2i32(bB == dF)|base.B2i32(bA == dF) != 0 {
		bD = Q
		bE = R
		goto J
	}
	if R != bB {
		goto bE
	}
bF:
	bC = 1
	dG = Q + bC
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	if dH != 0 {
		bz = bz + bC
		Q = dG
		bA = bA - bC
		R = dH
		goto bD
	}
	dI = dG
	goto bs
bE:
	m.StepsLeft = a - 1
	fJ = Fn6299(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fK = Fn6299(m, bB)
	b = m.M
	a = m.StepsLeft
	if fJ != fK {
		bD = Q
		bE = R
		goto J
	}
	goto bF
bt:
	m.StepsLeft = a - 1
	fO = Fn2128(m, i, f+6, 0, 1, l5)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bF = fO
	goto K
bu:
	m.StepsLeft = a - 1
	fS = Fn6400(m, bG, dJ)
	b = m.M
	a = m.StepsLeft
	S = fS + bG
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if fT == 0 {
		goto bG
	}
	m.StepsLeft = a - 1
	fU = Fn6388(m, S, dJ)
	b = m.M
	a = m.StepsLeft
	bH = fU + S
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if fV != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(b, uint32(al))) = 0
	am = S
	goto o
bG:
	dK = 0
	*(*int32)(unsafe.Add(b, uint32(al))) = dK
	am = dK
	goto o
bH:
	fW = 0
	*(*uint8)(unsafe.Add(b, uint32(bH))) = uint8(fW)
	*(*int32)(unsafe.Add(b, uint32(al))) = bH + 1
	am = S
	goto o
by:
	m.StepsLeft = a - 1
	fZ = Fn3023(m, i, 3)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto c
bz:
	e = i
	goto b
e:
	dO = 0
	m.StepsLeft = a - 1
	l = Fn2927(m, g, l2, dO, dO)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if uint32(g) <= 2 {
		goto bI
	}
	if l != 0 {
		e = l
		goto b
	}
	m.StepsLeft = a - 1
	ge = Fn6233(m, g)
	b = m.M
	a = m.StepsLeft
	goto c
aK:
	m.StepsLeft = a - 1
	Fn4827(m, h)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto aL
bI:
	if l == 0 {
		goto c
	}
	gd = *(*int32)(unsafe.Add(b, uint32(l)+84))
	*(*int32)(unsafe.Add(b, uint32(l)+84)) = gd | 32
	e = l
	goto b
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, v, as, j, w, at, x, y, z, A, au, av, aw, ax, ay int32
	var k, az, B, aA, aB, C, aC, D, aD, E, F, aE, aF, G, H, I int32
	var l, J, e, f, K, c, aG, L, N, g, d, aH, aI, n, o, O int32
	var aJ, P, aK, Q, R, S, aL, aM, aN, T, U, aO, p, V, aP, W int32
	var X, aQ, aR, q, Y, aS, Z, aa, aT, aU, r, ab, aV, ac, ad, aW int32
	var aX, s, ae, aY, af, ag, aZ, ah, a0, ai, aj, ak, al, a1, a2, a3 int32
	var t, a4, am, a5, an, ao, ap, aq, a6, a7, a8, ar, a9, u int32
	_ = aG
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == h {
		goto c
	}
	v = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if as == v {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(az) {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(aA) {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = aC
	I = C
m:
	l = I
	J = i
	e = H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(d) {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aI) <= uint32(aH) {
		u = 15
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		goto p
	}
	if uint32((o+1)&255) <= 129 {
		goto q
	}
	T = d + 1
	if uint32(T) < uint32(l2) {
		goto r
	}
	U = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	m.StepsLeft = b
	return U
a:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return u
c:
	H = h
	I = 1
	goto m
j:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == j {
		u = v
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(at) < uint32(x+y) {
		goto s
	}
	A = x << 2
	if A != 0 {
		goto t
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av + aw
	goto c
s:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, au+y<<2, w, A)
	goto u
v:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + D
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 2
	*(*int32)(unsafe.Add(a, uint32(aD+k<<(uint(E)%32)))) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + D
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aE+F<<(uint(E)%32)))) = aF
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	goto c
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(k+2) <= uint32(ay) {
		goto v
	}
	goto a
l:
	B = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	u = B
	goto d
w:
	m.StepsLeft = b
	return 1
e:
	goto w
b:
	l = 1
	goto g
r:
	l = 0
	J = o
	e = T
	goto g
f:
	t = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t == 2097151 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9+ar<<2))) = t
	goto b
i:
	if 0 <= c {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a0) < uint32(ai+aj) {
		goto A
	}
	al = ai << 2
	if al != 0 {
		goto B
	}
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2 + a3
	goto b
D:
	if g != 0 {
		goto f
	}
	goto i
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aX) < uint32(s+2) {
		goto F
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + ae
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = 2
	*(*int32)(unsafe.Add(a, uint32(aY+s<<(uint(af)%32)))) = 234
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ+ag<<(uint(af)%32)))) = 780
	goto b
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aU) < uint32(r+2) {
		goto H
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + ab
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 2
	*(*int32)(unsafe.Add(a, uint32(aV+r<<(uint(ac)%32)))) = 234
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ab
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+ad<<(uint(ac)%32)))) = 772
	goto b
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aR) < uint32(q+2) {
		goto J
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + Y
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(aS+q<<(uint(Z)%32)))) = 202
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+aa<<(uint(Z)%32)))) = 780
	goto b
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aO) < uint32(p+2) {
		goto L
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + V
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 2
	*(*int32)(unsafe.Add(a, uint32(aP+p<<(uint(W)%32)))) = 202
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + V
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ+X<<(uint(W)%32)))) = 772
	goto b
M:
	switch g - 1164 {
	case 0:
		goto G
	case 1:
		goto f
	case 2:
		goto E
	default:
		goto D
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	K = f + -64
	c = base.I32_extend8_s(f)
	if base.B2i32(62 < uint32(K))&base.B2i32(94 <= uint32((f+95)&255)) != 0 {
		goto i
	}
	aG = base.B2i32(uint32(c) < 127)
	if uint32(c) < 127 {
		goto N
	}
	L = -20351
O:
	if uint32(c) < 127 {
		goto P
	}
	N = f
Q:
	g = J&255*157 + L + N
	switch g - 1133 {
	case 0:
		goto K
	case 1:
		goto f
	case 2:
		goto I
	default:
		goto M
	}
N:
	L = -20253
	goto O
P:
	N = K
	goto Q
o:
	m.StepsLeft = b
	return 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+O<<2))) = n
	goto h
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aK) < uint32(Q+R) {
		goto R
	}
	S = Q << 2
	if S != 0 {
		goto S
	}
T:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM + aN
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
S:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aL+R<<2, P, S)
	goto T
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto z
A:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ak)
	goto a
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a1+aj<<2, ah, al)
	goto C
x:
	if 0 <= c {
		goto U
	}
V:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a5) < uint32(an+ao) {
		goto W
	}
	aq = an << 2
	if aq != 0 {
		goto X
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	goto b
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4 - 1
	goto V
W:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	goto a
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+ao<<2, am, aq)
	goto Y
}
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, bd, J, be, ah, bf, ai, aj, bg, bh, r, ak, al, bi, am int32
	var bj, an, bk, bl, s, v, A, bm, ao, t, B, C, K, ap, aq, L int32
	var ar, bn, as, bo, at, au, av, aw, bp, bq, D, ax, ay, az, aA, br int32
	var bs, bt, bu, bv, bw, aB, aC, aD, bx, aE, by, bz, aF, bA, bB, bC int32
	var c, aG, bD, N, O, aH, aI, bE, bF, P, aJ, bG, bH, w, aK, aL int32
	var Q, k, R, u, aM, aN, bI, aO, bJ, aP, S, l, T, E, F, G int32
	var bK, aQ, U, V, n, o, g, bL, W, bM, bN, X, aR, aS, aT, Y int32
	var aU, H, bO, x, h, e, p, bP, aV, aW, bQ, aX, aY, aZ, bR, bS int32
	var bT, bU, bV, a0, Z, y, aa, a1, a2, a3, a4, ab, ac, I, a5, a6 int32
	var bW, a7, i, q, bX, d int32
	var ad, a8, a9, ae, ba, af, z, bb, bY, ag, bc, bZ int64
	_ = bG
	f = m.G0
	j = f + -64
	m.G0 = j
	if uint32(l1) <= uint32(l0) {
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd != 91 {
		goto h
	}
	J = l1 - 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if be != 93 {
		goto o
	}
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	m.StepsLeft = b - 1
	bg = Fn2524(m, l0+1, J, l2+aj)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = bg
b:
	m.G0 = j - -64
	m.StepsLeft = b
	return d
h:
	if l4&1 != 0 {
		goto p
	}
	s = l2 + 4
	v = l1 - l0
	m.StepsLeft = b - 1
	A = Fn2507(m, s, l3, v+1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if l4&2 == 0 {
		goto q
	}
	if A != 0 {
		d = A
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l0
	B = l4
	C = ao
	K = ao
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(l1) {
		goto s
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K - bq
	aB = B
t:
	if aB&4 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	if aC == 0 {
		goto u
	}
	aF = aC
v:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bC = m.G0
	c = bC - 4112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = c + 4096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = c
	m.StepsLeft = b - 1
	aG = Fn2480(m, aF, bA, bB, 822, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aG == 0 {
		goto w
	}
	P = aG
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if c != aJ {
		goto y
	}
z:
	m.G0 = c + 4112
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aK
	*(*uint16)(unsafe.Add(a, uint32(w)+32)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aL
	if P != 0 {
		d = P
		goto b
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	R = k + Q
	u = k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(u) {
		goto B
	}
	aM = u + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if aN < 0 {
		u = aM
		goto j
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[97]))))
	if bI == 255 {
		u = aM
		goto j
	}
	m.StepsLeft = b - 1
	aO = Fn2506(m, u, 2)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aO != 0 {
		goto C
	}
	aP = 12
D:
	d = aP
	goto b
o:
	m.StepsLeft = b - 1
	ah = Fn2506(m, J, 9)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ah != 0 {
		goto E
	}
	ai = 12
F:
	d = ai
	goto b
a:
	m.StepsLeft = b
	return 0
E:
	ai = ah
	goto F
g:
	d = 0
	goto b
q:
	if A != 0 {
		d = A
		goto b
	}
	if l4 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2494(m, s, l3, l0, v)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto i
H:
	m.StepsLeft = b - 1
	Fn2500(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
p:
	if l0 == l1 {
		goto H
	}
	r = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(r) {
		goto I
	}
	ak = r + 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if al < 0 {
		r = ak
		goto k
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[98]))))
	if bi == 255 {
		r = ak
		goto k
	}
	m.StepsLeft = b - 1
	am = Fn2506(m, r, 3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am != 0 {
		goto J
	}
	an = 12
K:
	d = an
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	bk = Fn2509(m, l0, l1, l2+4, l3, 10150864, 1, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = bk
	goto b
J:
	an = am
	goto K
l:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ay)
	aA = 1
	t = az
	B = ax
	C = C + aA
	K = K + aA
	goto r
d:
	ax = B
	ay = D
	az = ap
	goto l
s:
	ap = t + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aq != 37 {
		D = aq
		goto d
	}
	L = 37
	ar = t + 3
	if uint32(l1) < uint32(ar) {
		D = L
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[99]))))
	if as == 255 {
		D = L
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[99]))))
	if at == 255 {
		D = L
		goto d
	}
	au = 4
	av = base.I32_extend8_s(at | as<<(uint(au)%32))
	if av < 0 {
		goto L
	}
	aw = B
M:
	ax = aw
	ay = av
	az = ar
	goto l
L:
	aw = au
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	if v != 0 {
		goto N
	}
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+bu))) = uint8(bv)
	aB = l4
	goto t
N:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, bs, l0, v)
	goto O
u:
	m.StepsLeft = b - 1
	aD = Fn2267(m, 40)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = aD
	m.StepsLeft = b - 1
	aE = Fn2476(m, aD)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aE != 0 {
		d = aE
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[92]))
	aF = bz
	goto v
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if uint32(O) < uint32(N) {
		goto P
	}
	aI = N
Q:
	m.StepsLeft = b - 1
	bE = Fn2531(m, O, aI-O, f+-56)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	P = bE
	goto x
P:
	aH = N - 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = aH
	aI = aH
	goto Q
y:
	m.StepsLeft = b - 1
	bG = Fn2270(m, aJ)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto z
A:
	d = 12
	goto b
B:
	S = 1
	l = k + Q - S
	T = S
	E = S
	F = R
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[99]))))
	if bK == 255 {
		goto S
	}
T:
	aQ = T
	U = base.B2i32(uint32((G-48)&255) < 10) & E
	V = F
U:
	if uint32(k) < uint32(l) {
		l = l - 1
		T = aQ
		E = U
		F = V
		goto R
	}
	n = U
	o = V
	g = k
V:
	bL = base.B2i32(g == o)
	if bL|n&1 == 0 {
		goto W
	}
	if g == o {
		goto e
	}
X:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	h = 0
	e = k
	p = k
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(R) {
		goto Z
	}
	if uint32(p) < uint32(e) {
		goto aa
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if bT != 46 {
		y = h
		goto ab
	}
	m.StepsLeft = b - 1
	bU = Fn2506(m, p, 4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = h
	Z = bU
ac:
	if Z != 0 {
		i = Z
		q = n
		goto c
	}
	y = a0
ab:
	aa = 13
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if base.B2i32(a1 != -1)&base.B2i32(y != a1) != 0 {
		i = aa
		q = n
		goto c
	}
	a2 = f + -48
	a3 = 3
	bb = *(*int64)(unsafe.Add(a, uint32(a2+y<<(uint(a3)%32))))
	bY = *(*int64)(unsafe.Add(a, uint32((5-y)<<(uint(a3)%32))+uint32(_consts[100])))
	if uint64(bY) <= uint64(bb) {
		i = aa
		q = n
		goto c
	}
	a4 = 1
	ab = a4
	ac = a2 | 8
	I = 10151944
	ag = bb
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(y-a4) {
		goto ae
	}
	i = 0
	q = base.I32_wrap_i64(ag)
c:
	m.StepsLeft = b - 1
	Fn2490(m, s, l3)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	goto g
C:
	aP = aO
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
af:
	n = E
	o = F
	g = l + 1
	goto V
S:
	if G == 46 {
		goto ag
	}
	if G&223 != 88 {
		goto e
	}
	goto T
ag:
	if l+1 != F {
		goto af
	}
	if T&1 != 0 {
		aQ = 0
		U = E
		V = l
		goto U
	}
	goto e
W:
	ad = 0
	if uint32(o) <= uint32(g) {
		goto ah
	}
	W = g + 1
	if uint32(o) <= uint32(W) {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bM != 48 {
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bN|32 != 120 {
		goto ai
	}
	X = g + 2
	a8 = 16
	aR = 10147264
aj:
	aS = 20
	if uint32(o) <= uint32(X) {
		x = aS
		z = ad
		goto f
	}
	aT = X
	Y = aS
	aU = aR
	a9 = a8
ak:
	H = aT
	ae = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(H) {
		x = Y
		z = ae
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aU+bO))))
	if ba == 255 {
		goto am
	}
	af = a9*ae + ba
	if uint64(af) < 4294967296 {
		H = H + 1
		ae = af
		goto al
	}
	x = Y
	z = af
f:
	*(*int64)(unsafe.Add(a, uint32(f+-48))) = z
	if x != 1 {
		goto X
	}
	goto e
ah:
	x = 1
	z = ad
	goto f
m:
	aT = g
	Y = 0
	aU = 10147008
	a9 = 10
	goto ak
ai:
	X = W
	a8 = 8
	aR = 10151664
	goto aj
am:
	x = 1
	z = 0
	goto f
n:
	m.StepsLeft = b - 1
	a6 = Fn2506(m, p, 5)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if a6 != 0 {
		goto an
	}
	a7 = 12
ao:
	i = a7
	q = n
	goto c
Z:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bP == 46 {
		goto ap
	}
	aX = h
	aY = p
aq:
	h = aX
	e = e + 1
	p = aY
	goto Y
ap:
	if h == 4 {
		goto n
	}
	aV = h + 1
	m.StepsLeft = b - 1
	aW = Fn2533(m, p, e, f+-48, f+-4, aV)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aW != 0 {
		i = aW
		q = n
		goto c
	}
	aX = aV
	aY = e + 1
	goto aq
aa:
	if h == 4 {
		goto n
	}
	aZ = h + 1
	m.StepsLeft = b - 1
	bR = Fn2533(m, p, e, f+-48, f+-4, aZ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a0 = aZ
	Z = bR
	goto ac
ae:
	bc = *(*int64)(unsafe.Add(a, uint32(ac)))
	if 255 < uint64(bc) {
		i = aa
		q = I
		goto c
	}
	a5 = 8
	bZ = *(*int64)(unsafe.Add(a, uint32(I)))
	ab = ab + 1
	ac = ac + a5
	I = I - a5
	ag = bZ*bc + ag
	goto ad
an:
	a7 = a6
	goto ao
}
func Fn2563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, ai, aj, g, ak, al, am, G, an, B, ao, d, j int32
	var ap, aq, ar, r, as, at, l, au, H, I, J, K, av, aw, ax, n int32
	var L, N, ay, az, aA, O, aB, aC, aD, aE, C, aF, D, aG, E, aH int32
	var aI, aJ, P, y, aK, o, aL, aM, aN, Q, aO, z, e, k, aP, aQ int32
	var aR, s, aS, aT, p, aU, R, S, T, U, aV, aW, t, aX, aY, aZ int32
	var a0, V, W, h, a1, a2, a3, X, a4, a5, a6, f, i, a7, a8, a9 int32
	var u, ba, bb, q, bc, Y, Z, aa, ab, bd, be, F, bf, A, bg, ac int32
	var bh, v, w, bi, ad, ae, bj, x int32
	_, _, _, _, _, _ = ai, ay, aD, aH, aY, a0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch ag {
	case 0:
		goto l
	default:
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	}
	if l1 == 2 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	w = Fn4873(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	ae = w + 16
	if v != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(v+ae))) = uint8(bj)
	x = ad
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
b:
	x = -1
	goto d
f:
	x = 0
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	x = 0
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	L = 1
	N = c + 8
	m.StepsLeft = b - 1
	ay = Fn4905(m, N, L, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = 16
	aB = 91
	*(*uint8)(unsafe.Add(a, uint32(aA+O))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 1
	m.StepsLeft = b - 1
	aD = Fn2530(m, l0+O, N)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto s
	}
	E = L
t:
	m.StepsLeft = b - 1
	aH = Fn4905(m, c+8, E, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = aJ
	y = E
u:
	aK = 93
	*(*uint8)(unsafe.Add(a, uint32(P+y+15))) = uint8(aK)
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	aL = *(*int32)(unsafe.Add(a, _consts[106]))
	if aL != 0 {
		goto v
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+o)+16)) = uint8(z)
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == z {
		t = z
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aP) <= uint32(k) {
		goto w
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aQ&64 != 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	s = Fn4877(m, e, 1, k, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	aT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aT & -513
	t = s
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	x = z
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ai = Fn2529(m, ah, c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	if ak != 0 {
		goto x
	}
	if g != 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto f
a:
	m.StepsLeft = b
	return 0
x:
	if g == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
y:
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(g+ao)+16)) = uint8(B)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == B {
		n = B
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ap) <= uint32(j) {
		goto z
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	r = Fn4877(m, d, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = at & -513
	n = r
	goto c
z:
	n = d
	goto c
h:
	m.StepsLeft = b - 1
	l = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(j) < uint32(H) {
		goto A
	}
	I = H
B:
	J = I + 1
	if J != 0 {
		goto C
	}
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if av&64 != 0 {
		n = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw - 1
	n = l
	goto c
A:
	I = j
	goto B
C:
	K = 16
	base.MemoryCopy(m, l+K, d+K, J)
	goto D
s:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) < uint32(aG) {
		P = C
		y = D
		goto u
	}
	E = D
	goto t
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = aN - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
w:
	t = e
	goto e
g:
	m.StepsLeft = b - 1
	p = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(k) < uint32(R) {
		goto E
	}
	S = R
F:
	T = S + 1
	if T != 0 {
		goto G
	}
H:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aV&64 != 0 {
		t = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aW - 1
	t = p
	goto e
E:
	S = k
	goto F
G:
	U = 16
	base.MemoryCopy(m, p+U, e+U, T)
	goto H
p:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aY = Fn2527(m, 11290256, l0+12, c+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 11290256
	V = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = V
	*(*uint16)(unsafe.Add(a, _consts[102])) = uint16(V)
	W = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[104])) = W
	*(*int32)(unsafe.Add(a, _consts[105])) = W
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, _consts[106]))
	if a1 != 0 {
		goto I
	}
	if h != 0 {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	A = bf
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bg&64 != 0 {
		goto K
	}
	ac = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ac
	goto f
I:
	if h == 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a2&64 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	X = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+a5)+16)) = uint8(a6)
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a7) <= uint32(i) {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a8&64 != 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	u = Fn4877(m, f, 1, i, 24)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bb & -513
	F = u
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	A = F
	goto i
M:
	A = f
	goto i
j:
	m.StepsLeft = b - 1
	q = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(i) < uint32(Y) {
		goto N
	}
	Z = Y
O:
	aa = Z + 1
	if aa != 0 {
		goto P
	}
Q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bd&64 != 0 {
		F = q
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = be - 1
	F = q
	goto k
N:
	Z = i
	goto O
P:
	ab = 16
	base.MemoryCopy(m, q+ab, f+ab, aa)
	goto Q
K:
	ac = 6
	goto L
q:
	base.MemoryCopy(m, ae, bh, v)
	goto r
}
func Fn2677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, cz, g, cA, cB, i, n, t, ba, I, cC, cD, ab, cE, ac, J int32
	var bb, bc, bd, be, cF, ad, cG, ae, cH, af, cI, cJ, cK, bf, ag, cL int32
	var cM, ah, ai, bg, aj, cN, ak, cO, cP, bh, cQ, bi, bj, bk, cR, al int32
	var cS, bl, f, j, cT, cU, cV, u, cW, cX, o, cY, bm, bn, bo, bp int32
	var cZ, c0, v, c1, am, c2, d, h, e, K, c3, L, an, N, c4, O int32
	var ao, P, c5, bq, Q, ap, R, c6, br, k, l, w, c7, S, aq, c8 int32
	var bs, bt, bu, bv, ar, bw, as, p, q, T, bx, c9, by, bz, U, V int32
	var bA, da, bB, db, bC, c, bD, bE, bF, at, x, au, y, av, bG, dc int32
	var dd, aw, bH, bI, bJ, ax, ay, de, df, dg, bK, bL, dh, di, bM, dj int32
	var dk, dl, az, dm, dn, do, dp, W, dq, X, dr, bN, Y, ds, aA, r int32
	var bO, bP, bQ, bR, aB, bS, bT, bU, aC, bV, bW, dt, z, s, aD, bX int32
	var du, dv, aE, dw, dx, dy, bY, aF, aG, bZ, dz, dA, dB, b0, b1, aH int32
	var A, aI, B, aJ, b2, dC, dD, aK, b3, b4, b5, aL, aM, dE, dF, dG int32
	var dH, Z, dI, b6, b7, aN, C, aO, D, aP, b8, dJ, dK, aQ, b9, ca int32
	var cb, aR, aS, dL, dM, dN, dO, cc, dP, cd, dQ, ce, aT, dR, aU, dS int32
	var cf, cg, aV, E, aW, F, aX, ch, dT, dU, aY, ci, cj, ck, aZ, a0 int32
	var dV, dW, dX, cl, cm, a1, G, a2, H, a3, cn, dY, dZ, a4, co, cp int32
	var cq, a5, a6, d0, d1, d2, cr, cs, d3, d4, ct, d5, d6, d7, a7, d8 int32
	var d9, cu, ea, cv, eb, cw, ec, ed, ee, ef, eg, cx, eh, a8, ei, aa int32
	var cy int32
	_, _, _ = cI, cO, ee
	a9 = 0
	cz = m.G0
	g = cz - 32
	m.G0 = g
	if l5 == a9 {
		goto g
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	switch cA - 10 {
	case 0, 3:
		goto g
	default:
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l6)))
	i = cB + l5 - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(i) < uint32(l5) {
		goto B
	}
	switch n - 9 {
	case 0:
		goto h
	case 1, 4:
		goto C
	case 2, 3:
		goto D
	default:
	}
	if n == 32 {
		goto h
	}
D:
	I = i + 1
j:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(l6))) = I - l5
	if base.B2i32(n == 32)|base.B2i32(n == 9) != 0 {
		goto E
	}
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(ab != 32)&base.B2i32(ab != 9) != 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l6)))
	ac = l5
	J = 0 - cE
	bb = ab
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = bb & 255
	if base.B2i32(bc != 32)&base.B2i32(bc != 9) == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad == 0 {
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = cG + 1
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ae) < uint32(cH) {
		bf = ad
		ag = ae
		goto J
	}
	af = ae
K:
	m.StepsLeft = b - 1
	cI = Fn4905(m, l4, af, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l4)))
	bf = cK
	ag = af
J:
	cL = 32
	*(*uint8)(unsafe.Add(a, uint32(bf+ag+15))) = uint8(cL)
	cM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = ag
	ah = 0 - J
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ai != 0 {
		goto L
	}
	ak = ah
M:
	m.StepsLeft = b - 1
	cO = Fn4905(m, l4, ak, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = cQ
	bj = bh
	bk = ak
N:
	if ah != 0 {
		goto O
	}
P:
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = bk
Q:
	aa = 1
i:
	m.G0 = g + 32
	m.StepsLeft = b
	return aa
g:
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if al != 0 {
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c2
S:
	h = d + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = 0
	if base.B2i32(h&3 == K)|base.B2i32(e == K) == K {
		goto T
	}
	k = h
	l = e
	w = base.B2i32(e != K)
d:
	if w == 0 {
		goto k
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(58 == c7)|base.B2i32(uint32(l) < 4) == 0 {
		goto U
	}
	bw = k
	as = l
V:
	if as == 0 {
		goto k
	}
	p = bw
	q = as
c:
	T = p
	bx = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 58 == c9 {
		goto X
	}
	by = 1
	bz = bx - by
	if bz != 0 {
		T = T + by
		bx = bz
		goto W
	}
k:
	U = 0
Y:
	if U != 0 {
		goto Z
	}
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(eg)
	cx = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l2, l3, 62, 8578653, cx)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a8 = cx
l:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aa = a8
	goto i
h:
	t = i - 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(l5) {
		goto m
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(ba != 32)&base.B2i32(ba != 9) != 0 {
		goto m
	}
	t = t - 1
	goto aa
B:
	if base.B2i32(n == 9)|base.B2i32(n == 32) != 0 {
		goto h
	}
	I = i + 1
	goto j
C:
	i = i - 1
	goto A
ab:
	I = t + 1
	goto j
m:
	goto ab
E:
	cD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cD == 0 {
		goto Q
	}
	goto F
H:
	bd = 1
	be = ac + bd
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ac = be
	J = J + bd
	bb = cF
	goto G
I:
	af = 1
	goto K
a:
	m.StepsLeft = b
	return 0
L:
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = bg - J
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(aj) < uint32(cN) {
		bi = bg
		bj = ai
		bk = aj
		goto N
	}
	ak = aj
	goto M
O:
	base.MemoryCopy(m, bi+bj+16, ac, ah)
	goto P
R:
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cS)+16)) = uint8(bl)
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f == bl {
		am = a9
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(cT) <= uint32(j) {
		goto ac
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cU&64 != 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if cV != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	u = Fn4877(m, f, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	cX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cX & -513
	v = u
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c1
	am = v
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = am
	goto S
ac:
	am = f
	goto n
o:
	m.StepsLeft = b - 1
	o = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(j) < uint32(bm) {
		goto ad
	}
	bn = bm
ae:
	bo = bn + 1
	if bo != 0 {
		goto af
	}
ag:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cZ&64 != 0 {
		v = o
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c0 - 1
	v = o
	goto p
ad:
	bn = j
	goto ae
af:
	bp = 16
	base.MemoryCopy(m, o+bp, f+bp, bo)
	goto ag
T:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c3 == 58 {
		goto ah
	}
	L = e - 1
	an = 0
	N = d + 17
	if base.B2i32(N&3 == an)|base.B2i32(L == an) != 0 {
		k = N
		l = L
		w = base.B2i32(L != an)
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c4 == 58 {
		p = N
		q = L
		goto c
	}
	O = e - 2
	ao = 0
	P = d + 18
	if base.B2i32(P&3 == ao)|base.B2i32(O == ao) != 0 {
		k = P
		l = O
		w = base.B2i32(O != ao)
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c5 == 58 {
		p = P
		q = O
		goto c
	}
	bq = 3
	Q = e - bq
	ap = 0
	R = d + 19
	if base.B2i32(R&bq == ap)|base.B2i32(Q == ap) != 0 {
		k = R
		l = Q
		w = base.B2i32(Q != ap)
		goto d
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c6 == 58 {
		p = R
		q = Q
		goto c
	}
	br = e - 4
	k = d + 20
	l = br
	w = base.B2i32(br != 0)
	goto d
ah:
	p = h
	q = e
	goto c
U:
	S = k
	aq = l
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = c8 ^ 976894522
	bt = -2139062144
	if (16843008-bs|bs)&bt != bt {
		p = S
		q = aq
		goto c
	}
	bu = 4
	bv = S + bu
	ar = aq - bu
	if 3 < uint32(ar) {
		S = bv
		aq = ar
		goto ai
	}
	bw = bv
	as = ar
	goto V
X:
	U = T
	goto Y
Z:
	V = d + 17
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) < uint32(U) {
		goto ak
	}
	bC = 1
	c = U + bC
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h+e-bC) <= uint32(c) {
		goto q
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(bD != 32)&base.B2i32(bD != 9) != 0 {
		goto q
	}
	c = c + 1
	goto al
ak:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(bA != 32)&base.B2i32(bA != 9) != 0 {
		goto am
	}
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(da)
	bB = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l2, l3, 62, 8578709, bB)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a8 = bB
	goto l
am:
	V = V + 1
	goto aj
an:
	if uint32(e) < 9 {
		goto b
	}
	bE = 8558445
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bF != 0 {
		goto ao
	}
	bJ = bE
ap:
	ax = bJ
	ay = 0
r:
	m.StepsLeft = b - 1
	de = Fn6299(m, ay)
	a = m.M
	b = m.StepsLeft
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	dg = Fn6299(m, df)
	a = m.M
	b = m.StepsLeft
	if de-dg == 0 {
		goto aq
	}
	if uint32(e) < 13 {
		goto b
	}
	b0 = 8558526
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b1 != 0 {
		goto ar
	}
	b5 = b0
as:
	aL = b5
	aM = 0
s:
	m.StepsLeft = b - 1
	dE = Fn6299(m, aM)
	a = m.M
	b = m.StepsLeft
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	m.StepsLeft = b - 1
	dG = Fn6299(m, dF)
	a = m.M
	b = m.StepsLeft
	if dE-dG == 0 {
		goto at
	}
	if uint32(e) < 15 {
		goto b
	}
	b6 = 8558477
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b7 != 0 {
		goto au
	}
	cb = b6
av:
	aR = cb
	aS = 0
t:
	m.StepsLeft = b - 1
	dL = Fn6299(m, aS)
	a = m.M
	b = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	dN = Fn6299(m, dM)
	a = m.M
	b = m.StepsLeft
	if dL-dN == 0 {
		goto aw
	}
	if uint32(e) < 18 {
		goto b
	}
	cf = 8558493
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cg != 0 {
		goto ax
	}
	ck = cf
ay:
	aZ = ck
	a0 = 0
u:
	m.StepsLeft = b - 1
	dV = Fn6299(m, a0)
	a = m.M
	b = m.StepsLeft
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	m.StepsLeft = b - 1
	dX = Fn6299(m, dW)
	a = m.M
	b = m.StepsLeft
	if dV-dX != 0 {
		goto b
	}
	cl = 8510236
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cm != 0 {
		goto az
	}
	cq = cl
aA:
	a5 = cq
	a6 = 0
v:
	m.StepsLeft = b - 1
	d0 = Fn6299(m, a6)
	a = m.M
	b = m.StepsLeft
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	m.StepsLeft = b - 1
	d2 = Fn6299(m, d1)
	a = m.M
	b = m.StepsLeft
	if d0-d2|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto w
	}
	cr = 8444833
	cs = 8492700
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	d4 = Fn6393(m, cr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ct = Fn4402(m, d3, cr, d4)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto aB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	d6 = Fn6393(m, cs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d7 = Fn4402(m, d5, cs, d6)
	a = m.M
	b = m.StepsLeft
	a7 = d7
aC:
	if a7 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	d8 = Fn4584(m, a7)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto b
	}
w:
	cu = *(*int32)(unsafe.Add(a, uint32(l9)))
	if cu != 0 {
		goto aD
	}
x:
	cv = 0
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	m.StepsLeft = b - 1
	cw = Fn1346(m, 8466087, cv, eb&1)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = cw
	if cw != 0 {
		a8 = cv
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	ed = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.StepsLeft = b - 1
	ee = Fn4451(m, ed, g+16)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aa = 0
	goto i
q:
	goto an
ao:
	at = d + 17
	x = bE
	au = 8
	y = bF
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bG = 0
	if base.B2i32(av == bG)|base.B2i32(au == bG) != 0 {
		ax = x
		ay = y
		goto r
	}
	if y != av {
		goto aF
	}
aG:
	aw = 1
	bH = x + aw
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bI != 0 {
		at = at + aw
		x = bH
		au = au - aw
		y = bI
		goto aE
	}
	bJ = bH
	goto ap
aF:
	m.StepsLeft = b - 1
	dc = Fn6299(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dd = Fn6299(m, av)
	a = m.M
	b = m.StepsLeft
	if dc != dd {
		ax = x
		ay = y
		goto r
	}
	goto aG
aq:
	if l2 == 0 {
		goto y
	}
	bK = 8444833
	bL = 8452927
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	di = Fn6393(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bM = Fn4402(m, dh, bK, di)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto aH
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.StepsLeft = b - 1
	dk = Fn6393(m, bL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dl = Fn4402(m, dj, bL, dk)
	a = m.M
	b = m.StepsLeft
	az = dl
aI:
	if az == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	dm = Fn4584(m, az)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(dm)
z:
	if c&3 == 0 {
		r = c
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dp == 0 {
		goto aJ
	}
	W = c + 1
	if W&3 == 0 {
		r = W
		goto e
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dq == 0 {
		z = W
		goto f
	}
	X = c + 2
	if X&3 == 0 {
		r = X
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dr == 0 {
		z = X
		goto f
	}
	bN = 3
	Y = c + bN
	if Y&bN == 0 {
		r = Y
		goto e
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ds == 0 {
		z = Y
		goto f
	}
	aA = c + 4
	if aA&3 != 0 {
		z = aA
		goto f
	}
	r = aA
e:
	bO = r - 5
	bP = r - 4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 4
	bR = bO + bQ
	aB = bP + bQ
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bT = -2139062144
	if (16843008-bS|bS)&bT == bT {
		bO = bR
		bP = aB
		goto aK
	}
	bU = bR
	aC = aB
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 1
	bW = bU + bV
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dt != 0 {
		bU = bW
		aC = aC + bV
		goto aL
	}
	z = bW
f:
	s = z - c
aM:
	if uint32(s) <= 8182 {
		goto aN
	}
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(g))) = 8182
	m.StepsLeft = b - 1
	Fn2962(m, l0, l2, l3, 62, 8424424, g)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aa = 0
	goto i
y:
	if base.B2i32(l7&-4 == 300)|base.B2i32(uint32(l7-307) < 2) != 0 {
		goto z
	}
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(do)
	goto z
aH:
	az = 0
	goto aI
aJ:
	s = 0
	goto aM
aN:
	aD = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if aD == 0 {
		goto aO
	}
	aE = s + 1
	dw = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	if uint32(s) < uint32(dw) {
		aG = aE
		bZ = aD
		goto aP
	}
	m.StepsLeft = b - 1
	dx = Fn4874(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bY = aE
	aF = dx
aQ:
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = aF
	aG = bY
	bZ = aF
aP:
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = s
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, bZ, c, aG)
	goto b
aO:
	bX = s + 1
	m.StepsLeft = b - 1
	du = Fn4873(m, bX)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bY = bX
	aF = du
	goto aQ
ar:
	aH = d + 17
	A = b0
	aI = 12
	B = b1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	b2 = 0
	if base.B2i32(aJ == b2)|base.B2i32(aI == b2) != 0 {
		aL = A
		aM = B
		goto s
	}
	if B != aJ {
		goto aS
	}
aT:
	aK = 1
	b3 = A + aK
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b4 != 0 {
		aH = aH + aK
		A = b3
		aI = aI - aK
		B = b4
		goto aR
	}
	b5 = b3
	goto as
aS:
	m.StepsLeft = b - 1
	dC = Fn6299(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dD = Fn6299(m, aJ)
	a = m.M
	b = m.StepsLeft
	if dC != dD {
		aL = A
		aM = B
		goto s
	}
	goto aT
at:
	if l2 == 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dH == 0 {
		goto b
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn3028(m, l2, 4, Z, c, Z, Z, Z)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
au:
	aN = d + 17
	C = b6
	aO = 14
	D = b7
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	b8 = 0
	if base.B2i32(aP == b8)|base.B2i32(aO == b8) != 0 {
		aR = C
		aS = D
		goto t
	}
	if D != aP {
		goto aV
	}
aW:
	aQ = 1
	b9 = C + aQ
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ca != 0 {
		aN = aN + aQ
		C = b9
		aO = aO - aQ
		D = ca
		goto aU
	}
	cb = b9
	goto av
aV:
	m.StepsLeft = b - 1
	dJ = Fn6299(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn6299(m, aP)
	a = m.M
	b = m.StepsLeft
	if dJ != dK {
		aR = C
		aS = D
		goto t
	}
	goto aW
aw:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((dO-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	cc = Fn6376(m, c, g+16, 10)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cd == 0 {
		goto b
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if dQ != 0 {
		goto b
	}
	ce = 2147483647
	if uint32(ce) <= uint32(cc) {
		goto aX
	}
	aT = cc
aY:
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = aT
	if l2 == 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dR == 0 {
		goto b
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn3028(m, l2, 5, aU, h, aU, aU, aT)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto b
aX:
	aT = ce
	goto aY
ax:
	cy = 17
	aV = d + cy
	E = cf
	aW = cy
	F = cg
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ch = 0
	if base.B2i32(aX == ch)|base.B2i32(aW == ch) != 0 {
		aZ = E
		a0 = F
		goto u
	}
	if F != aX {
		goto a0
	}
a1:
	aY = 1
	ci = E + aY
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cj != 0 {
		aV = aV + aY
		E = ci
		aW = aW - aY
		F = cj
		goto aZ
	}
	ck = ci
	goto ay
a0:
	m.StepsLeft = b - 1
	dT = Fn6299(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dU = Fn6299(m, aX)
	a = m.M
	b = m.StepsLeft
	if dT != dU {
		aZ = E
		a0 = F
		goto u
	}
	goto a1
az:
	a1 = c + 1
	G = cl
	a2 = 6
	H = cm
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cn = 0
	if base.B2i32(a3 == cn)|base.B2i32(a2 == cn) != 0 {
		a5 = G
		a6 = H
		goto v
	}
	if H != a3 {
		goto a3
	}
a4:
	a4 = 1
	co = G + a4
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cp != 0 {
		a1 = a1 + a4
		G = co
		a2 = a2 - a4
		H = cp
		goto a2
	}
	cq = co
	goto aA
a3:
	m.StepsLeft = b - 1
	dY = Fn6299(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dZ = Fn6299(m, a3)
	a = m.M
	b = m.StepsLeft
	if dY != dZ {
		a5 = G
		a6 = H
		goto v
	}
	goto a4
aB:
	a7 = 0
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1348(m, cu)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	O = Fn678(m, E, N)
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
	Fn661(m, x, z, 0, A, y)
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
	Fn4367(m, ae, 8567614, c+16)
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
	Fn4367(m, ad, 8567614, c)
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
	p = Fn3020(m, B, e)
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
	ax = Fn4346(m, c+104, 8516212, c+80)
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
	Fn4827(m, p)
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
	i = Fn864(m, c+112, 32, 8516252, c - -64)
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
	C = Fn4873(m, base.I32_wrap_i64(K)+1)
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
	q = Fn798(m, D, T, 8, 2, aJ, c+112, 0, c+96, c+100)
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
	Fn4548(m, t+8)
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
	Fn4548(m, u+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 6
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4827(m, v)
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
	au = *(*int32)(unsafe.Add(a, _consts[86]))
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
	Fn660(m, L, 5)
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
	ap = Fn685(m, G, c+108, P)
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
	J = Fn688(m, H, Q)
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
	Fn668(m, 5, 8397502, c+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
K:
	m.StepsLeft = b - 1
	Fn4827(m, D)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4827(m, U)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto N
y:
	m.StepsLeft = b - 1
	Fn4827(m, D)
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
	W = 8436672
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8569047, c+32)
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
	Fn4827(m, X)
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
	Fn4548(m, r+8)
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
	Fn4827(m, f)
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
	Fn758(m, r, aR)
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
	Fn4548(m, s+8)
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
	Fn761(m, s, f)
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
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn758(m, t, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
G:
	m.StepsLeft = b - 1
	Fn760(m, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ba = Fn6334(m, t, ad)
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
	cF = Fn4873(m, l4+bd+1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn4406(m)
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
	cI = *(*int32)(unsafe.Add(a, _consts[106]))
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
	cf = *(*int32)(unsafe.Add(a, _consts[89]))
	if cf != 0 {
		goto Y
	}
	cg = 28076628
	*(*int32)(unsafe.Add(a, _consts[89])) = cg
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
	aX = *(*int32)(unsafe.Add(a, uint32(ci<<2)+uint32(_consts[107])))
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
	cE = Fn6334(m, bb, bb)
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
	Fn4827(m, a5)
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
	ac = Fn4873(m, ab&-8+24)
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
	dh = Fn4452(m, af, s+8)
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
	bM = *(*int32)(unsafe.Add(a, _consts[89]))
	if bM != 0 {
		goto am
	}
	bN = 28076628
	*(*int32)(unsafe.Add(a, _consts[89])) = bN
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
	aP = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[107])))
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
	Fn4465(m, af)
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
	bh = *(*int32)(unsafe.Add(a, _consts[89]))
	if bh != 0 {
		goto ax
	}
	bi = 28076628
	*(*int32)(unsafe.Add(a, _consts[89])) = bi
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
	ay = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = 25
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
	b0 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b0 != 0 {
		goto aB
	}
	b1 = 28076628
	*(*int32)(unsafe.Add(a, _consts[89])) = b1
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
	aS = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[107])))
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
	L = Fn3038(m, l0, bv, bv, s+28)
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
	bx = Fn4874(m, j, bw)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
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
	bB = Fn6334(m, v, al)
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
	cV = Fn6334(m, bC, bC)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = 25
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
	*(*int32)(unsafe.Add(a, _consts[71])) = 25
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
	cq = Fn6334(m, E, ao)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = 25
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
	dd = Fn6334(m, cr, cr)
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
	Fn4827(m, a7)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bM = Fn3166(m, i, p, d+16, l4)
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
	n = 11295328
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
	Fn3163(m, h, 0)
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
	Fn4270(m, k)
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
	bf = Fn4559(m, h, 0)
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
	Fn3164(m, l4)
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
	Fn4827(m, e)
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
	aW = Fn4553(m, F+ad, aV, d+ad, ae, 1, ae, d+28)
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
	Fn4365(m, 2, 8575782, d)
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
	Fn4827(m, e)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = 6
	goto W
af:
	ak = f + ai
	goto ag
J:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = 11295328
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
	Fn4869(m, s)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
y:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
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
	bV = Fn6380(m, A+16, g+16, aD)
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
	aG = 11295328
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
	bQ = Fn4386(m, g)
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
func Fn3967(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3623(m, w, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = 11295328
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
		ao = 8463158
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
	br = Fn656(m, I)
	a = m.M
	b = m.StepsLeft
	y = br
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8457171, d)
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
	Fn4546(m, cv)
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
		at = 8463158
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
	bz = Fn656(m, J)
	a = m.M
	b = m.StepsLeft
	A = bz
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	m.StepsLeft = b - 1
	Fn4373(m, 8457171, j+-48)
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
	Fn4425(m, c, U+V, 1)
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
	bg = Fn4451(m, c, f)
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
	Fn3161(m)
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
	Fn4546(m, bl)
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
	be = Fn4437(m, c, x, f)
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
	ao = 8477279
	goto m
B:
	y = 8481381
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
	bR = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bU = *(*int32)(unsafe.Add(a, _consts[49]))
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
	at = 8477279
	goto n
J:
	A = 8481381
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
	Fn4546(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
l:
	bI = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bK = Fn519(m, aw, aw, 8435786, j+-32)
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
	Fn97(m, h)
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
	cp = *(*int32)(unsafe.Add(a, _consts[49]))
	if cp == 0 {
		goto r
	}
	goto b
aq:
	aM = 0
	m.StepsLeft = b - 1
	Fn4371(m, aM, 8472924, aM)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, j+-16)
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
	bW = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn4547(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn4451(m, c, i)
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
	Fn3161(m)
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
	Fn4546(m, cj)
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
	b7 = Fn4437(m, c, D, i)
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
	Fn4827(m, cb)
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
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, o, x, y, p, z, c, aE, aF, I, J, aG, K, q, L, r int32
	var N, aH, s, O, P, aI, aJ, t, aK, aL, aM, Q, aN, R, aO, S int32
	var d, T, U, aP, V, aQ, aR, aS, W, aT, aU, aV, aW, A, aX, aY int32
	var aZ, e, a0, B, a1, a2, X, a3, Y, h, a4, C, u, i, a5, a6 int32
	var Z, a7, a8, aa, D, ab, a9, ac, j, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, ba, bb, am, E, an, ao, F, bc, bd, ap, aq, be, bf, bg int32
	var k, ar, bh, as, bi, bj, at, au, l, bk, av, bl, aw, bm, bn, ax int32
	var bo, bp, bq, G, v, ay, br, n, bs, az, bt, bu, bv, bw, bx, f int32
	var H, by, bz, bA, aA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, w, bN, bO, aB, aC, g int32
	var bP, bQ int64
	_, _, _, _, _ = bx, bC, bE, bI, bK
	aD = m.G0
	o = aD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto l
	}
	t = 0
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[47])) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aM&16 != 0 {
		goto n
	}
	Q = 216
o:
	aN = *(*int32)(unsafe.Add(a, uint32(aL+Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aN
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = R
	aO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if t != 0 {
		goto p
	}
	S = 7
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = S
	if t != 0 {
		goto r
	}
	d = 10215564
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if aO&64 != 0 {
		goto t
	}
	T = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = T
	U = x & 134217728
	if U == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aP == 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aS) < 2 {
		goto w
	}
	m.StepsLeft = b - 1
	W = Fn4433(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = W
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aU&64 != 0 {
		A = W
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV - 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = aW
f:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4471(m, A, aX, 303)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4323(m, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a0 == 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	if y != 0 {
		goto y
	}
	k = o
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[109]))
	if ar != 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	as = bh
B:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[47])) = bj
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 0 {
		goto C
	}
D:
	if U != 0 {
		goto E
	}
F:
	if k != o {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4547(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	G = 1
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if v == 0 {
		g = G
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ay == 0 {
		g = G
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if x&131072|base.B2i32(br == 1) != 0 {
		g = G
		goto b
	}
	if x&2097152 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	az = bs - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az == 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bu&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, n)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
c:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bw&4 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = l0
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = *(*int32)(unsafe.Add(a, _consts[49]))
	if bN != 0 {
		goto I
	}
	g = w + 28 | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
l:
	m.StepsLeft = b - 1
	c = Fn4409(m, z)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4415(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = l0 + 48
	J = 4
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = I
	L = K
	r = aG + K<<(uint(J)%32)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int64)(unsafe.Add(a, uint32(q)))
	N = 8
	aH = *(*int32)(unsafe.Add(a, uint32(q+N)))
	*(*int32)(unsafe.Add(a, uint32(r+N))) = aH
	*(*int64)(unsafe.Add(a, uint32(r))) = bP
	s = L + 1
	O = 16
	P = q + O
	if P != I+z<<(uint(J)%32) {
		q = P
		L = s
		r = r + O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ - aI + s
	t = c
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	Q = 220
	goto o
p:
	S = 775
	goto q
r:
	d = t
	goto s
t:
	T = 6
	goto u
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aR
	goto e
w:
	A = d
	goto f
x:
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if B&1 != 0 {
		goto K
	}
	X = B
L:
	if X == 0 {
		goto M
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(a4) < uint32(h) {
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bb&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + h*28
h:
	am = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(h) < uint32(am) {
		goto P
	}
Q:
	F = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if F&1 != 0 {
		goto R
	}
	ap = F
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	aq = *(*int32)(unsafe.Add(a, _consts[111]))
	if aq == 1718 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bf | 131072
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto g
K:
	a1 = *(*int32)(unsafe.Add(a, _consts[112]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+B)))
	X = a2
	goto L
M:
	m.StepsLeft = b - 1
	Fn3183(m, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto N
O:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if a5&1 == 0 {
		goto U
	}
V:
	Z = C << 4
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	aa = a7 + a8
	if i == aa {
		goto W
	}
	j = l0 + Z
	ad = 0
	ae = i - C
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = j + (aa-i)<<4
	ag = 40
	ah = j + ag
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(af+ag))) = ai
	aj = 32
	bQ = *(*int64)(unsafe.Add(a, uint32(j+aj)))
	*(*int64)(unsafe.Add(a, uint32(af+aj))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ak = ad | ai
	al = ae + 1
	if al != 0 {
		j = j - 16
		ad = ak
		ae = al
		goto X
	}
	if ak&65280 == 0 {
		goto i
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ba | 524288
i:
	goto h
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6 + i*28
	goto V
W:
	D = l0 + Z + 41
	ab = i - C
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 != 0 {
		goto Y
	}
	ac = ab + 1
	if ac != 0 {
		D = D - 16
		ab = ac
		goto Z
	}
	goto i
P:
	E = h<<4 + l0 + 56
	an = h - am
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ao = an + 1
	if ao != 0 {
		E = E + 16
		an = ao
		goto aa
	}
	goto Q
R:
	bc = *(*int32)(unsafe.Add(a, _consts[112]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+F)))
	ap = bd
	goto S
T:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = be | 1
	goto b
y:
	k = y
	goto z
A:
	as = ar
	goto B
C:
	au = at
	l = l0 + 48
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bk == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bl - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	ax = au - 1
	if ax != 0 {
		au = ax
		l = l + 16
		goto ab
	}
	goto D
E:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3188(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4270(m, n)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
H:
	bx = 11295640
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, _consts[110])) = by
	bz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, _consts[114])) = bz
	*(*int32)(unsafe.Add(a, _consts[113])) = H
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = bA - f
	if aA == 16384 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, _consts[115]))
	if 31 < uint32(bG) {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, _consts[116]))
	if aA == bH {
		bI = 11296748
		bJ = *(*int32)(unsafe.Add(a, _consts[117]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
		*(*int32)(unsafe.Add(a, _consts[117])) = f
		bK = 11296752
		bL = *(*int32)(unsafe.Add(a, _consts[115]))
		*(*int32)(unsafe.Add(a, _consts[115])) = bL + 1
		goto d
	}
k:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
ac:
	bB = *(*int32)(unsafe.Add(a, _consts[118]))
	if 31 < uint32(bB) {
		goto k
	}
	bC = 11296756
	bD = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bD
	*(*int32)(unsafe.Add(a, _consts[119])) = f
	bE = 11296760
	bF = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = bF + 1
	goto d
I:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if bO != 149 {
		goto ad
	}
	aC = w
ae:
	g = aC | 1
	goto b
ad:
	*(*int32)(unsafe.Add(a, _consts[120])) = w
	aB = 11296016
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	aC = aB
	goto ae
}
func Fn4062(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, f, aT, e, h, P, p, aU, aV, q, Q, aW, aX, g, R, aY int32
	var aZ, S, a0, a1, r, a2, T, a3, U, a4, a5, d, a6, V, W, s int32
	var t, u, v, a7, a8, X, Y, w, a9, Z, i, ba, bb, aa, bc, bd int32
	var x, be, ab, bf, ac, bg, bh, bi, ad, bj, ae, af, bk, bl, j, ag int32
	var bm, bn, y, z, bo, ah, A, ai, k, l, bp, aj, bq, br, ak, B int32
	var al, C, D, c, bs, am, an, bt, bu, bv, ao, ap, aq, ar, as, bw int32
	var bx, by, at, bz, bA, E, bB, au, bC, av, bD, bE, aw, bF, bG, bH int32
	var ax, bI, bJ, F, bK, ay, bL, az, bM, bN, G, aA, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, H, bW, bX, bY, bZ, b0, aB, b1, b2, I, b3, aC int32
	var b4, aD, b5, b6, b7, aE, b8, b9, J, ca, aF, cb, aG, cc, cd, ce int32
	var cf, cg, ch, ci, aH, cj, ck, K, cl, aI, cm, aJ, cn, co, cp, cq int32
	var cr, aK, cs, ct, L, cu, aL, cv, aM, cw, cx, n, cy, cz, o, aN int32
	var aO, aP, cA, cB, cC, cD, N, cE, aQ, cF, aR, cG, cH, cI, O int32
	_ = bm
	aS = m.G0
	f = aS - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if P&6 != 0 {
		goto q
	}
	q = l0 + h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Q != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3623(m, h, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	g = 11295328
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if R != 6 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 != 5 {
		goto g
	}
	V = d + 16
	W = 8417823
	if V == W {
		goto t
	}
	s = V
	t = W
	u = 5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto v
	}
	v = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[121]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[121]))))
	if X == Y {
		s = s + v
		t = t + v
		u = u - v
		goto u
	}
	w = X - Y
h:
	if w != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + a9
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ba&64 != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
	aa = 262
x:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bc&6 == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if be == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
e:
	O = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return O
q:
	if P == 2 {
		goto y
	}
	p = l0 + h
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aU != 10 {
		g = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	g = aV + 8
	goto c
y:
	g = l0 + h
	goto c
r:
	if Q != 10 {
		g = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	g = aW + 8
	goto c
b:
	m.StepsLeft = b
	return 0
a:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = cI
	goto i
s:
	m.StepsLeft = b - 1
	Fn3136(m, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = S
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == S {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a2 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto a
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if bi&1 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if ad == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, _consts[112]))
	ae = *(*int32)(unsafe.Add(a, uint32(bj+ad)))
	if ae != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	bk = Fn700(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	j = bk
k:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 0 {
		goto B
	}
	y = ag
C:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(z+(bo|y)<<2)))
	if ah == -1 {
		goto l
	}
	A = ah + z
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ai == d {
		C = A
		goto m
	}
	k = A
	l = ai
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bp != y) != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != bq {
		goto n
	}
	m.StepsLeft = b - 1
	br = Fn6380(m, l+16, d+16, aj)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		C = k
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak == -1 {
		goto l
	}
	B = ak + z
	al = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if al != d {
		k = B
		l = al
		goto D
	}
	C = B
m:
	D = C
E:
	if D != 0 {
		goto F
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8526032, f)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = aK
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cs&6 == aK {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cu == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4546(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto a
t:
	w = 0
	goto h
v:
	w = 0
	goto h
w:
	aa = 6
	goto x
j:
	j = e + 132
	goto k
z:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af != 0 {
		j = af
		goto k
	}
	goto A
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cz
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aN&65280 == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aO&15 != 8 {
		goto G
	}
	aP = 0
H:
	if aP == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4551(m, o)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
p:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cC&6 == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cE == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	cF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cF - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4546(m, cG)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
f:
	O = l1 + 28
	goto i
B:
	m.StepsLeft = b - 1
	bm = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bn
	goto C
l:
	D = 0
	goto E
F:
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an&1 != 0 {
		goto J
	}
	if an&4 != 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bv = Fn4321(m, bu, am)
	a = m.M
	b = m.StepsLeft
	ao = bv
L:
	ap = ao
M:
	if ap == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw&2 != 0 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = 0
	if base.B2i32(G&2048 == aA)|G&16 == aA {
		goto P
	}
	H = aw
Q:
	if H&268435456 == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+308))
	if base.B2i32(bW == 0)|H&4096 != 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bX != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	bY = Fn703(m, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if bY != -1 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b0)+8)) = aB
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b1&6 == aB {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b3 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4546(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	goto a
J:
	ao = 1
	goto L
K:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = base.B2i32(bt == am)
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq&4 != 0 {
		goto R
	}
	ar = 8503326
S:
	if aq&1 != 0 {
		goto T
	}
	as = ar
U:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8525898, f+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0+by)+8)) = at
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bz&6 == at {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bB == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bC - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn4546(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
R:
	ar = 8480352
	goto S
T:
	as = 8518399
	goto U
O:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bF
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8391765, f+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bH)+8)) = ax
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bI&6 == ax {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bK == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bL - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4546(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto a
d:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ce != 11 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cg = Fn702(m, c, d, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ci)+8)) = aH
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cj&6 == aH {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + ck
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cl == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4546(m, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	goto a
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b7)+8)) = aE
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b8&6 == aE {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ca == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cb - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4546(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	goto a
P:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bP == 2 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn3151(m, c, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS == 2 {
		goto Y
	}
Z:
	bU = *(*int32)(unsafe.Add(a, _consts[49]))
	if bU != 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = bV
	goto Q
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G | 16
	goto X
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT & -17
	goto Z
G:
	aP = aO & 128
	goto H
I:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cA + 1
	goto p
}
func Fn4077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, j, bk, d, bl, f, k, g, ae, bm, bn, F, G, bo, af, H int32
	var ag, p, q, bp, ah, bq, br, ai, I, aj, J, r, ak, bs, al, am int32
	var bt, an, bu, bv, s, bw, bx, by, ao, bz, ap, bA, aq, ar, t, bB int32
	var bC, l, as, bD, at, au, bE, av, bF, aw, bG, K, bH, h, ax, bI int32
	var bJ, L, N, bK, ay, O, az, u, v, bL, aA, bM, bN, aB, P, aC int32
	var Q, w, aD, bO, aE, aF, bP, aG, bQ, x, bR, bS, bT, aH, bU, aI int32
	var bV, aJ, aK, y, bW, bX, n, aL, bY, aM, aN, bZ, aO, b0, b1, b2 int32
	var o, R, aP, b3, aQ, S, aR, z, A, b4, aS, b5, b6, aT, T, aU int32
	var U, B, aV, b7, aW, aX, b8, aY, b9, aZ, a0, ca, i, a1, cb, cc int32
	var V, W, cd, a2, X, a3, C, D, ce, a4, cf, cg, a5, Y, a6, Z int32
	var E, a7, ch, a8, a9, ci, ba, cj, bb, ck, bc, aa, ab, ac, cl, bd int32
	var cm, be, cn, co, cp, bf, bg, cq, cr, ad, cs, bh, ct, bi, cu, cv int32
	var e, cw, cx, c int32
	_, _, _ = bm, bI, cb
	bj = m.G0
	j = bj - 16
	m.G0 = j
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + bl
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k == 6 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bv != 0 {
		goto y
	}
	if uint32(k) <= 2 {
		goto z
	}
	if k != 10 {
		bb = f
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = aZ + 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if ca != 6 {
		bb = a0
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a1 == 0 {
		goto A
	}
	V = a1
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(W+(cd|V)<<2)))
	if a2 == -1 {
		goto k
	}
	X = a2 + W
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a3 == i {
		Z = X
		goto l
	}
	C = X
	D = a3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(ce != V) != 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a4 != cf {
		goto m
	}
	m.StepsLeft = b - 1
	cg = Fn6380(m, D+16, i+16, a4)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		Z = C
		goto l
	}
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a5 == -1 {
		goto k
	}
	Y = a5 + W
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a6 != i {
		C = Y
		D = a6
		goto C
	}
	Z = Y
l:
	E = Z
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 != 18 {
		goto E
	}
	if E != 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ci == 1 {
		e = a9
		goto b
	}
	c = a9
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	cw = Fn3194(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	c = cw
	goto a
x:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ae == 0 {
		goto G
	}
	F = ae
H:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(G+(bo|F)<<2)))
	if af == -1 {
		goto n
	}
	H = af + G
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ag == g {
		J = H
		goto o
	}
	p = H
	q = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(bp != F) != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ah != bq {
		goto p
	}
	m.StepsLeft = b - 1
	br = Fn6380(m, q+16, g+16, ah)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		J = p
		goto o
	}
p:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ai == -1 {
		goto n
	}
	I = ai + G
	aj = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aj != g {
		p = I
		q = aj
		goto I
	}
	J = I
o:
	r = J
J:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto K
	}
	if r != 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bt != 1 {
		c = am
		goto a
	}
	e = am
	goto b
G:
	m.StepsLeft = b - 1
	bm = Fn4386(m, g)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = bn
	goto H
n:
	r = 0
	goto J
M:
	if r == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bu == 1 {
		e = an
		goto b
	}
	c = an
	goto a
K:
	if ak == 34 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto O
	}
	al = 2
P:
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = al
	c = l1 + 28
	goto a
O:
	al = 3
	goto P
L:
	c = l1 + 56
	goto a
N:
	c = l1 + 56
	goto a
Q:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cv)+8)) = 2
	c = l1 + 28
	goto a
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if cu == 1 {
		e = bi
		goto b
	}
	c = bi
	goto a
e:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ct
	goto a
c:
	cs = *(*int32)(unsafe.Add(a, _consts[49]))
	if cs != 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bh == 18 {
		goto R
	}
	if bh != 34 {
		goto Q
	}
	c = l1 + 56
	goto a
y:
	if k == 4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aw != 10 {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	switch bH - 4 {
	case 0:
		goto U
	default:
		goto c
	case 2:
		goto V
	}
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bw&4 != 0 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = ap + (bA|s)<<2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == -1 {
		goto f
	}
	t = ar + ap
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if s == bB {
		goto Y
	}
Z:
	aq = t + 12
	goto X
aa:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as != 18 {
		goto ab
	}
	if l != 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bE == 1 {
		e = au
		goto b
	}
	c = au
	goto a
g:
	goto aa
f:
	l = 0
	goto g
W:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bx) <= uint32(s) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = by + s<<4
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bz != 0 {
		l = ao
		goto g
	}
	goto f
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bC == 0 {
		l = t
		goto g
	}
	goto Z
ad:
	if l == 0 {
		goto ae
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bF == 1 {
		e = av
		goto b
	}
	c = av
	goto a
ab:
	if as == 34 {
		goto ad
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto af
	}
	at = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+bD)+8)) = at
	c = l1 + 28
	goto a
af:
	at = 3
	goto ag
ac:
	c = l1 + 56
	goto a
ae:
	c = l1 + 56
	goto a
T:
	if aw != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
U:
	x = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bR&4 != 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = aI + (bV|x)<<2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == -1 {
		goto h
	}
	y = aK + aI
	bW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if x == bW {
		goto aj
	}
ak:
	aJ = y + 12
	goto ai
V:
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ax == 0 {
		goto al
	}
	L = ax
am:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(N+(bK|L)<<2)))
	if ay == -1 {
		goto q
	}
	O = ay + N
	az = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if az == h {
		Q = O
		goto r
	}
	u = O
	v = az
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(bL != L) != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aA != bM {
		goto s
	}
	m.StepsLeft = b - 1
	bN = Fn6380(m, v+16, h+16, aA)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		Q = u
		goto r
	}
s:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aB == -1 {
		goto q
	}
	P = aB + N
	aC = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aC != h {
		u = P
		v = aC
		goto an
	}
	Q = P
r:
	w = Q
ao:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD != 18 {
		goto ap
	}
	if w != 0 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bP == 1 {
		e = aF
		goto b
	}
	c = aF
	goto a
al:
	m.StepsLeft = b - 1
	bI = Fn4386(m, h)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = bJ
	goto am
q:
	w = 0
	goto ao
ar:
	if w == 0 {
		goto as
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bQ == 1 {
		e = aG
		goto b
	}
	c = aG
	goto a
ap:
	if aD == 34 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto at
	}
	aE = 2
au:
	*(*int32)(unsafe.Add(a, uint32(l0+bO)+8)) = aE
	c = l1 + 28
	goto a
at:
	aE = 3
	goto au
aq:
	c = l1 + 56
	goto a
as:
	c = l1 + 56
	goto a
av:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL != 18 {
		goto aw
	}
	if n != 0 {
		goto ax
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bZ == 1 {
		e = aN
		goto b
	}
	c = aN
	goto a
i:
	goto av
h:
	n = 0
	goto i
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bS) <= uint32(x) {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = bT + x<<4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bU != 0 {
		n = aH
		goto i
	}
	goto h
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bX == 0 {
		n = y
		goto i
	}
	goto ak
ay:
	if n == 0 {
		goto az
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if b0 == 1 {
		e = aO
		goto b
	}
	c = aO
	goto a
aw:
	if aL == 34 {
		goto ay
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto aA
	}
	aM = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+bY)+8)) = aM
	c = l1 + 28
	goto a
aA:
	aM = 3
	goto aB
ax:
	c = l1 + 56
	goto a
az:
	c = l1 + 56
	goto a
z:
	if k == 0 {
		goto aC
	}
aD:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(R+(aP|b3)<<2)))
	if aQ == -1 {
		goto t
	}
	S = aQ + R
	aR = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aR == o {
		U = S
		goto u
	}
	z = S
	A = aR
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(b4 != aP) != 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aS != b5 {
		goto v
	}
	m.StepsLeft = b - 1
	b6 = Fn6380(m, A+16, o+16, aS)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		U = z
		goto u
	}
v:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aT == -1 {
		goto t
	}
	T = aT + R
	aU = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aU != o {
		z = T
		A = aU
		goto aE
	}
	U = T
u:
	B = U
aF:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV != 18 {
		goto aG
	}
	if B != 0 {
		goto aH
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if b8 == 1 {
		e = aX
		goto b
	}
	c = aX
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b2 != 0 {
		goto e
	}
	goto aD
t:
	B = 0
	goto aF
aI:
	if B == 0 {
		goto aJ
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if b9 == 1 {
		e = aY
		goto b
	}
	c = aY
	goto a
aG:
	if aV == 34 {
		goto aI
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B != 0 {
		goto aK
	}
	aW = 2
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+b7)+8)) = aW
	c = l1 + 28
	goto a
aK:
	aW = 3
	goto aL
aH:
	c = l1 + 56
	goto a
aJ:
	c = l1 + 56
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = bc
	ab = ck * 24
	ac = bc + 20
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if cl == 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	cm = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if cm&64 != 0 {
		goto aN
	}
	be = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = be
	m.StepsLeft = b - 1
	cn = Fn4601(m, bb, j)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto d
	}
	if cn != 0 {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, _consts[49]))
	if cp != 0 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bf == 18 {
		goto aP
	}
	if bf == 34 {
		goto aQ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = 3
	c = l1 + 28
	goto a
A:
	m.StepsLeft = b - 1
	cb = Fn4386(m, i)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = cc
	goto B
k:
	E = 0
	goto D
aR:
	if E == 0 {
		goto aS
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if cj == 1 {
		e = ba
		goto b
	}
	c = ba
	goto a
E:
	if a7 == 34 {
		goto aR
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto aT
	}
	a8 = 2
aU:
	*(*int32)(unsafe.Add(a, uint32(l0+ch)+8)) = a8
	c = l1 + 28
	goto a
aT:
	a8 = 3
	goto aU
F:
	c = l1 + 56
	goto a
aS:
	c = l1 + 56
	goto a
aP:
	c = l1 + 56
	goto a
w:
	ad = 24
	aa = aa + ad
	ab = ab - ad
	ac = ac + ad
	goto aM
aN:
	be = 6
	goto aO
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if cq == 1 {
		e = bg
		goto b
	}
	c = bg
	goto a
}
func Fn4318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, g, c, f, D, a2, a3, a4, a5, ah, ai, a6, a7, E, F, a8 int32
	var aj, G, ak, t, u, a9, al, ba, bb, am, H, an, I, J, bc, bd int32
	var be, o, p, ao, ap, K, L, aq, bf, ar, h, bg, N, as, v, at int32
	var au, O, bh, bi, q, av, aw, bj, bk, P, ax, ay, w, az, aA, x int32
	var aB, Q, aC, aD, j, bl, bm, bn, bo, R, aE, s, S, k, aF, bp int32
	var bq, aG, br, T, bs, bt, y, bu, bv, aH, aI, e, i, bw, bx, by int32
	var bz, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, bJ, aJ, l, bK, bL int32
	var bM, z, bN, aK, bO, bP, bQ, bR, bS, bT, bU, bV, aL, aM, bW, V int32
	var bX, bY, bZ, b0, b1, W, b2, aN, aO, b3, X, b4, b5, b6, b7, b8 int32
	var Y, b9, ca, cb, aP, r, aQ, cc, cd, aR, aS, ce, Z, aT, cf, cg int32
	var aa, ab, ch, aU, ac, aV, A, B, ci, aW, cj, ck, aX, ad, aY, ae int32
	var af, cl, cm, cn, co, cp, ag, cq, cr, n, cs, ct, cu, C, cv, aZ int32
	var cw, cx, cy, a0, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var d int32
	_, _, _ = a6, cf, cD
	a1 = m.G0
	g = a1 - 48
	m.G0 = g
	c = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if l3 == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != a2 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = a3
	S = a4
E:
	if 16 <= s {
		aI = s
		e = S
		goto F
	}
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto f
	}
	k = S
m:
	aF = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if bp&2 != 0 {
		d = aF
		goto b
	}
	m.StepsLeft = b - 1
	bq = Fn4302(m, k)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		y = 1
		goto g
	}
	aG = 0
	br = *(*int32)(unsafe.Add(a, _consts[47]))
	T = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if T == c {
		y = aG
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bs&-1073741824 == 1073741824 {
		goto G
	}
H:
	y = 1
g:
	if y != 0 {
		d = aF
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if bv&33554431 != 0 {
		goto I
	}
	aH = 0
J:
	aI = bu
	e = aH
F:
	i = c + aI
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bw == 0 {
		goto K
	}
	if e == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aN&7296 == 0 {
		goto d
	}
	if aN&128 != 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[123]))
	if aO == 0 {
		goto L
	}
	X = aO
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if X == b4 {
		goto N
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if b5&8 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	m.StepsLeft = b - 1
	b8 = Fn4293(m, b7, X)
	a = m.M
	b = m.StepsLeft
	Y = b8
n:
	if Y != 0 {
		d = i
		goto b
	}
h:
	d = 0
b:
	m.G0 = g + 48
	m.StepsLeft = b
	return d
o:
	d = 11295344
	goto b
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if a0&8192 != 0 {
		goto Q
	}
	if a0&32768 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cA = Fn4312(m, c, l1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto p
	}
	d = 11295344
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ | 1
	m.StepsLeft = b - 1
	cw = Fn4318(m, n, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cy & -2
	d = cw
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r != 0 {
		goto S
	}
T:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+200))
	if cm != 0 {
		goto U
	}
V:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cq) < 1073741824 {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	m.StepsLeft = b - 1
	n = Fn4279(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	if cr == 0 {
		c = n
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+19)))
	if cu&64 == 0 {
		c = n
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn4297(m, n, l1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aZ&1 != 0 {
		c = n
		goto c
	}
	goto R
i:
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto e
f:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+200))
	if cb != 0 {
		goto W
	}
	aP = 11295344
X:
	d = aP
	goto b
q:
	if D != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4294(m, o, f, l1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto f
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if a5 != 0 {
		goto Y
	}
Z:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bc != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bd == 0 {
		goto i
	}
	if D != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4291(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
aa:
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&14 == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, _consts[123]))
	if ao == 0 {
		goto ab
	}
	h = ao
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bg == h {
		goto j
	}
	if p&8 != 0 {
		goto ad
	}
ae:
	if p&4 != 0 {
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+32))
	P = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if h == 0 {
		goto ag
	}
	ax = 1
	if P == h {
		Q = ax
		goto r
	}
	ay = P
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if h != w {
		goto ai
	}
	az = 0
aj:
	if az != 0 {
		ay = w
		goto ah
	}
	if w != 0 {
		Q = ax
		goto r
	}
	aA = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if x != 0 {
		goto al
	}
	aB = 0
am:
	if aB != 0 {
		aA = x
		goto ak
	}
	Q = base.B2i32(x != 0)
r:
	aC = Q
an:
	if aC == 0 {
		goto q
	}
j:
	aD = p
	j = o
ao:
	if aD&16 != 0 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if bn != 0 {
		goto aq
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bo&33554431 != 0 {
		goto ar
	}
	R = 0
as:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto at
	}
au:
	s = aE
	S = R
	goto E
Y:
	ah = f + 88
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == 0 {
		goto av
	}
	E = ai
aw:
	F = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F+(a8|E)<<2)))
	if aj == -1 {
		goto s
	}
	G = aj + F
	ak = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ak == l1 {
		I = G
		goto t
	}
	t = G
	u = ak
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(a9 != E) != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if al != ba {
		goto u
	}
	m.StepsLeft = b - 1
	bb = Fn6380(m, u+16, l1+16, al)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		I = t
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am == -1 {
		goto s
	}
	H = am + F
	an = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if an != l1 {
		t = H
		u = an
		goto ax
	}
	I = H
t:
	J = I
ay:
	if J != 0 {
		goto aa
	}
	goto Z
av:
	m.StepsLeft = b - 1
	a6 = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = a7
	goto aw
s:
	J = 0
	goto ay
a:
	m.StepsLeft = b
	return 0
ab:
	ap = 11295648
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ap)))
	if K == 0 {
		goto aA
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != 0 {
		goto aB
	}
aC:
	ap = K + 32
	goto az
aD:
	h = ar
	goto ac
v:
	goto aD
aA:
	ar = 0
	goto v
aB:
	aq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aq|base.B2i32(bf != 1) != 0 {
		ar = aq
		goto v
	}
	goto aC
ad:
	N = 0
	if base.B2i32(h == N)|base.B2i32(h == f) != 0 {
		q = N
		goto k
	}
	as = f
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if h != v {
		goto aF
	}
	at = 0
aG:
	if at != 0 {
		as = v
		goto aE
	}
	if v == 0 {
		q = N
		goto k
	}
	m.StepsLeft = b - 1
	au = Fn4404(m, h+88, l1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if bh&4 == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bi == h {
		q = O
		goto k
	}
w:
	q = 0
k:
	if q != 0 {
		goto aH
	}
aI:
	if p&1 != 0 {
		goto j
	}
	goto ae
aF:
	at = v
	goto aG
aH:
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = 16
	if base.B2i32(av&aw == 0)|p&aw != 0 {
		aD = av
		j = q
		goto ao
	}
	goto aI
af:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bj != f {
		goto i
	}
	goto q
ag:
	aC = 0
	goto an
ai:
	az = w
	goto aj
al:
	aB = base.B2i32(P != x)
	goto am
ap:
	if D != 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bl
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8517979, g+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
aq:
	if l3 == 0 {
		k = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	k = j
	goto m
ar:
	R = j
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto au
G:
	m.StepsLeft = b - 1
	bt = Fn4274(m, T)
	a = m.M
	b = m.StepsLeft
	if bt == c {
		y = aG
		goto g
	}
	goto H
I:
	aH = k
	goto J
d:
	d = i
	goto b
K:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+200))
	if by == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bz = Fn4297(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bB&1 != 0 {
		goto x
	}
	U = 0
	if e == U {
		d = U
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bC&1 == 0 {
		d = U
		goto b
	}
x:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bD) < 1073741824 {
		goto y
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bE&4 == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+200))
	if bG != 0 {
		goto aJ
	}
	aJ = 0
aK:
	m.StepsLeft = b - 1
	l = Fn4279(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if l == 0 {
		goto o
	}
	if aJ == 0 {
		c = l
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+19)))
	if bM&64 == 0 {
		c = l
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn4297(m, l, l1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK&1 != 0 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK | 1
	m.StepsLeft = b - 1
	bO = Fn4318(m, l, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ & -2
	d = bO
	goto b
y:
	if l2 == 2 {
		goto aL
	}
	if e != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
aJ:
	m.StepsLeft = b - 1
	bH = Fn4297(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	aJ = bJ & 1
	goto aK
aL:
	if e != 0 {
		goto aO
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bT
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527545, g+16)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bV != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
aO:
	m.StepsLeft = b - 1
	Fn4306(m, e, l1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = 11295344
	goto b
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL&7296 != 0 {
		goto aP
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b2&33554431 != 0 {
		goto d
	}
	goto aN
aP:
	if aL&128 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, _consts[123]))
	if aM == 0 {
		goto aQ
	}
	V = aM
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if V == bX {
		goto aS
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bY&8 == 0 {
		goto aT
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	m.StepsLeft = b - 1
	b1 = Fn4293(m, b0, V)
	a = m.M
	b = m.StepsLeft
	W = b1
z:
	if W != 0 {
		d = i
		goto b
	}
	goto h
aQ:
	m.StepsLeft = b - 1
	bW = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	V = bW
	goto aR
aS:
	W = 1
	goto z
aT:
	W = 0
	goto z
L:
	m.StepsLeft = b - 1
	b3 = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	X = b3
	goto M
N:
	Y = 1
	goto n
O:
	Y = 0
	goto n
W:
	aP = 0
	goto X
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= uint32(aQ) {
		goto aU
	}
	Z = r
aV:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == 0 {
		goto aW
	}
	aa = aT
aX:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ab+(ch|aa)<<2)))
	if aU == -1 {
		goto A
	}
	ac = aU + ab
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if aV == l1 {
		ae = ac
		goto B
	}
	A = ac
	B = aV
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(ci != aa) != 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aW != cj {
		goto C
	}
	m.StepsLeft = b - 1
	ck = Fn6380(m, B+16, l1+16, aW)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		ae = A
		goto B
	}
C:
	aX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aX == -1 {
		goto A
	}
	ad = aX + ab
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if aY != l1 {
		A = ad
		B = aY
		goto aY
	}
	ae = ad
B:
	af = ae
aZ:
	if af != 0 {
		d = af
		goto b
	}
	goto T
aU:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cc&64 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ - 1
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = cd
a1:
	m.StepsLeft = b - 1
	aS = Fn4433(m, aR)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	Z = aS
	goto aV
a0:
	aR = r
	goto a1
aW:
	m.StepsLeft = b - 1
	cf = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = cg
	goto aX
A:
	af = 0
	goto aZ
U:
	m.StepsLeft = b - 1
	cn = Fn4297(m, c, l1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if cp&1 == 0 {
		d = 0
		goto b
	}
	goto V
Q:
	m.StepsLeft = b - 1
	Fn4311(m, ag, l1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d = 11295344
	goto b
p:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cC == 0 {
		goto a2
	}
a3:
	if l2 == 2 {
		goto a4
	}
D:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cJ = Fn4436(m, cI, l1, 11295328)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	d = cJ
	goto b
a2:
	m.StepsLeft = b - 1
	cD = Fn4284(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto a3
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527545, g)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn4319(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4371(m, 0, 8527112, d)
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
	Fn4319(m, k, l1, l2)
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
	b0 = Fn4297(m, G, l1)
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
	Fn4305(m, ci, l1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
c:
	bT = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bR = Fn4459(m, aP, l1)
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
	Fn4294(m, l, e, l1)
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
	Fn4291(m)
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
	al = *(*int32)(unsafe.Add(a, _consts[123]))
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
	a5 = Fn6380(m, A+16, l1+16, ah)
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
	a0 = Fn4386(m, l1)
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
	am = 11295648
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
	ar = Fn4404(m, g+88, l1)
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
	Fn4365(m, 8, 8517979, d+16)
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
	X = Fn4297(m, c, l1)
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
	Fn4371(m, 0, 8526582, v)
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
	aI = Fn4279(m, c)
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
	aC = *(*int32)(unsafe.Add(a, _consts[123]))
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
	bB = Fn4293(m, bA, Y)
	a = m.M
	b = m.StepsLeft
	Z = bB
z:
	if Z != 0 {
		w = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn3137(m, f, 8408148)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = b - 1
	bw = Fn3101(m)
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
	Fn3178(m, aE+24, f)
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
	Fn4547(m, d+32)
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
	aO = Fn4433(m, aN)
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
	bW = Fn4273(m, c)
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
	k = Fn4279(m, c)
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
	H = Fn4297(m, k, l1)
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
	b5 = Fn4297(m, c, l1)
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
	Fn3107(m, cb, c, aR, ac, 1, d+32, ac, ac)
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
	Fn4530(m, c)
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
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, r, s, t, u, v, w, x, y, e int32
	var f, z, g, h, c, i, A, j, B, C int32
	var D int64
	_, _, _ = o, q, u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&12 != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < uint32(t) {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e * 24
	c = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = g + (i|A)<<2
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4387(m, l1+16, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto d
e:
	if d&8 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto f
i:
	m.StepsLeft = b - 1
	o = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -17
	goto h
}
func Fn4618(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, e, b, Y, t, u, Z, aa, ab, ac, v, ad, w, ae, af, x int32
	var ag, y, ah, z, ai, aj, d, ak, al, am, an, ao, A, ap, B, aq int32
	var ar, as, C, D, g, at, au, i, av, E, aw, ax, j, ay, F, az int32
	var aA, aB, aC, o, l, f, aD, G, aE, H, I, p, J, aF, aG, K int32
	var h, aH, k, q, aI, aJ, L, aK, r, aL, aM, aN, aO, N, O, aP int32
	var P, aQ, aR, aS, aT, aU, Q, aV, R, S, aW, aX, aY, aZ, a0, T int32
	var U, a1, V, s, a2, a3, a4, a5, W, n, a6 int32
	var a7, a8 float64
	var a9, ba int64
	_ = aE
	X = m.G0
	e = X - 32
	m.G0 = e
	b = l0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch Y - 2 {
	case 0, 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5, 7:
		goto g
	case 6:
		goto r
	case 8:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
c:
	m.G0 = e + 32
	m.StepsLeft = c
	return
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto c
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 10 {
		goto v
	}
	V = b
	s = T
w:
	switch s {
	case 0:
		W = 8463158
		goto h
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = c - 1
	a5 = Fn656(m, s)
	a = m.M
	c = m.StepsLeft
	n = a5
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	m.StepsLeft = c - 1
	Fn4373(m, 8429920, e)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
g:
	goto u
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if aP != 0 {
		goto A
	}
	R = N
	S = O
B:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+72))
	m.StepsLeft = c - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, R, e+8, 19)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	ba = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	goto f
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aO + 8
	goto f
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4365(m, 2, 8534935, 0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	aa = Fn4619(m, Z, e+28, e+8)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	switch aa - 4 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 == 0 {
		goto E
	}
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8514352, 0)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	if ao != 0 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = as & 64
	if C != 0 {
		goto H
	}
	D = 262
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto J
	}
	if C != 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(ax) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB & -513
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	o = am
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = aC + 15 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((f-97)&255) <= 25 {
		goto N
	}
	if uint32((f-65)&255) <= 25 {
		goto O
	}
	if 9 < uint32((f-48)&255) {
		goto b
	}
	if f == 57 {
		goto P
	}
	I = f + 1
Q:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	if f != 57 {
		goto b
	}
	p = 2
j:
	J = o - 1
	if J != 0 {
		o = J
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = aG + 1
	m.StepsLeft = c - 1
	h = Fn4873(m, K&-8+24)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if q != 0 {
		goto R
	}
S:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(h+q+17))) = uint8(aI)
	aJ = int32(base.Ui32(int32(3228001)) >> (uint(p<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aJ)
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if L&64 != 0 {
		goto k
	}
	if L&128 != 0 {
		goto T
	}
	m.StepsLeft = c - 1
	Fn4827(m, k)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
b:
	goto c
p:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(a7, float64(1))
	goto c
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 1
	if t <= u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	r = 4
	goto e
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ag == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4827(m, ai)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(a8, float64(1))
	r = 5
	goto e
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ac == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4827(m, ae)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x != 2147483647 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	r = 5
	goto e
a:
	m.StepsLeft = c
	return
E:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	goto F
G:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	Fn4827(m, d)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = c - 1
	Fn6405(m, d)
	a = m.M
	c = m.StepsLeft
	goto b
H:
	D = 6
	goto I
J:
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	goto b
K:
	m.StepsLeft = c - 1
	i = Fn4873(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if g != 0 {
		goto W
	}
X:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto i
W:
	base.MemoryCopy(m, E, d+16, g)
	goto X
L:
	m.StepsLeft = c - 1
	j = Fn4873(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	F = j + 16
	if g != 0 {
		goto Y
	}
Z:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA - 1
	goto i
Y:
	base.MemoryCopy(m, F, d+16, g)
	goto Z
N:
	aD = base.B2i32(f == 122)
	if f == 122 {
		goto aa
	}
	G = f + 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	if aD == 0 {
		goto b
	}
	p = 0
	goto j
aa:
	G = 97
	goto ab
O:
	aE = base.B2i32(f == 90)
	if f == 90 {
		goto ac
	}
	H = f + 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	if f == 90 {
		p = 1
		goto j
	}
	goto b
ac:
	H = 65
	goto ad
P:
	I = 48
	goto Q
R:
	base.MemoryCopy(m, h+17, k+16, q)
	goto S
T:
	m.StepsLeft = c - 1
	Fn6405(m, k)
	a = m.M
	c = m.StepsLeft
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	m.StepsLeft = c - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, b, b, e+8)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	R = Q
	S = aV
	goto B
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	s = a1
	goto w
h:
	n = W
	goto d
y:
	W = 8477279
	goto h
x:
	n = 8481381
	goto d
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	n = a4 + 16
	goto d
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[125]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8+10263568+e&127<<1))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[126])))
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
	U = *(*int32)(unsafe.Add(a, uint32(r+(as<<(uint(S)%32)+10226144)-8)))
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
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	g = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[127])) = 0
	F = l4 & 4
	O = 1
	G = l4 & O
	e = l1 + 16
	if uint32(l3-O) <= 4294967293 {
		goto n
	}
	P = -1
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	R = au + 1
	if Q|base.B2i32(32 < uint32(R)) == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	S = Fn4966(m, ax, ay)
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
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
	m.StepsLeft = b - 1
	Fn4547(m, l2)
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
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[108])))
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
	bw = Fn4452(m, g, c)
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
	aE = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	aF = Fn4970(m, aC, e, aD, 0, (aB^-1)<<11&1073741824, f, aE)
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
	aH = *(*int32)(unsafe.Add(a, _consts[106]))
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
	*(*int32)(unsafe.Add(a, _consts[127])) = D
	j = al
b:
	bh = *(*int32)(unsafe.Add(a, _consts[131]))
	if bh != f {
		goto D
	}
E:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(Q)
	bj = *(*int32)(unsafe.Add(a, _consts[127]))
	if bj == 0 {
		k = j
		goto f
	}
	m.StepsLeft = b - 1
	Fn4547(m, l2)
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
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[131]))
	f = aw
	goto e
z:
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[108])))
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
	a2 = Fn4452(m, g, c)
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
	Fn6150(m, U, 8, 8423177, U)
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
	be = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	bf = Fn4970(m, bc, e, bd, ak, 1073741824, f, be)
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
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[108])))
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
	aR = Fn4452(m, g, c)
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
	Fn4979(m, g, e, h, s, W, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ad
Z:
	m.StepsLeft = b - 1
	t = Fn4876(m, n, 1, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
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
	a7 = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	C = Fn4970(m, a5, e, a6, d, -1073741816, f, a7)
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
	Fn4979(m, g, e, A, J, ae, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
R:
	m.StepsLeft = b - 1
	u = Fn4876(m, p, 1, 24)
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
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4967(m, f)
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
	Fn4979(m, g, e, k, bm, an, an)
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
	w = Fn4876(m, q, 1, 24)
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
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bs
	goto g
w:
	ar = 6
	goto x
}
func Fn5025(m *base.Module, l0 int32, l1 int32) {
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
func Fn5071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, c, Y, Z, aa, ab, ac, n, ad, h, ae, o, af, p, ag, ah int32
	var ai, aj, ak, q, al, r, am, s, an, t, ao, u, ap, bV, bk, bW int32
	var bl, bm, bn, bX, bY, bo, bp, bq, v, aq, d, ar, as, at, au, av int32
	var i, aw, w, ax, x, ay, j, az, y, aA, z, aB, A, aC, B, aD int32
	var e, aE, C, aF, D, aG, aH, aI, aJ, aK, E, aL, F, aM, G, aN int32
	var H, aO, I, aP, k, aQ, f, aR, aS, aT, aU, aV, J, aW, K, aX int32
	var L, aY, N, aZ, O, a0, P, a1, l, a2, Q, a3, g, a4, R, a5 int32
	var S, a6, a7, a8, a9, ba, T, bb, U, bc, V, bd, W, be, X, bf int32
	var bg, br, bZ, b0, b1, bs, bt, bu, b2, b3, b4, bv, bw, bx, bh, by int32
	var b5, b6, b7, bz, bA, bB, b8, b9, ca, bC, bD, bE, bi, bF, cb, cc int32
	var cd, bG, bH, bI, bJ, ce, cf, cg, bK, bL, bM, bj, bN, ch, ci, cj int32
	var bO, bP, bQ, ck, cl, cm, bR, bS, bT int32
	bU = m.G0
	c = bU + -64
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6482(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	ad = aa
	ae = -16
	af = ab
	ag = Z
	ai = ac
	ak = ac
	al = aa
	am = Z
	an = Y
	ao = Y
	ap = ab
	n = ad
	h = ae
	o = af
	p = ag
	ah = ai
	aj = ak
	q = al
	r = am
	s = an
	t = ao
	u = ap
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))))
			bk = 2
			bW = *(*int32)(unsafe.Add(a, uint32(c+bV<<(uint(bk)%32))))
			bl = bW + (n ^ o ^ p + ah)
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))))
			bn = 32
			bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))))
			bY = *(*int32)(unsafe.Add(a, uint32(c+bX<<(uint(bk)%32))))
			bo = bY + (aj + (q | (r ^ -1) ^ u)) + 1352829926
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))))
			bq = 10
			ad = o
			ae = h + 1
			af = int32(int64(bl<<(uint(bm)%32))+int64(s)) + int32(uint32(bl)>>(uint(bn-bm)%32))
			ag = base.I32_rotl(n, bq)
			ai = s
			ak = t
			al = u
			am = base.I32_rotl(q, bq)
			an = p
			ao = r
			ap = int32(int64(bo<<(uint(bp)%32))+int64(t)) + int32(uint32(bo)>>(uint(bn-bp)%32))
			n = ad
			h = ae
			o = af
			p = ag
			ah = ai
			aj = ak
			q = al
			r = am
			s = an
			t = ao
			u = ap
			continue
		}
		break
		break
	}
	aq = n
	ar = 16
	at = ah
	av = aj
	aw = q
	ax = s
	ay = t
	az = p
	aA = o
	aB = u
	aC = r
	v = aq
	d = ar
	as = at
	au = av
	i = aw
	w = ax
	x = ay
	j = az
	y = aA
	z = aB
	A = aC
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		bj = 2
		bN = int32(uint32(d)>>(uint(bj)%32)) & 1073741820
		ch = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[136])))
		ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))))
		cj = *(*int32)(unsafe.Add(a, uint32(c+ci<<(uint(bj)%32))))
		bO = ch + (cj + ((i^z)&A ^ i + au))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))))
		bQ = 32
		ck = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[139])))
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
		cm = *(*int32)(unsafe.Add(a, uint32(c+cl<<(uint(bj)%32))))
		bR = ck + (cm + ((v^j)&y ^ j + as))
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
		bT = 10
		aq = y
		ar = d + 1
		at = w
		av = x
		aw = z
		ax = j
		ay = A
		az = base.I32_rotl(v, bT)
		aA = int32(int64(bR<<(uint(bS)%32))+int64(w)) + int32(uint32(bR)>>(uint(bQ-bS)%32))
		aB = int32(int64(bO<<(uint(bP)%32))+int64(x)) + int32(uint32(bO)>>(uint(bQ-bP)%32))
		aC = base.I32_rotl(i, bT)
		v = aq
		d = ar
		as = at
		au = av
		i = aw
		w = ax
		x = ay
		j = az
		y = aA
		z = aB
		A = aC
		continue
		break
	}
	aD = v
	aE = 32
	aF = j
	aG = A
	aI = as
	aK = au
	aL = i
	aM = y
	aN = w
	aO = x
	aP = z
	B = aD
	e = aE
	C = aF
	D = aG
	aH = aI
	aJ = aK
	E = aL
	F = aM
	G = aN
	H = aO
	I = aP
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		bi = 2
		bF = int32(uint32(e)>>(uint(bi)%32)) & 1073741820
		cb = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[136])))
		cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))))
		cd = *(*int32)(unsafe.Add(a, uint32(c+cc<<(uint(bi)%32))))
		bG = -1
		bH = cb + (cd + (I | (E ^ bG) ^ D + aJ))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))))
		bJ = 32
		ce = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[139])))
		cf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))))
		cg = *(*int32)(unsafe.Add(a, uint32(c+cf<<(uint(bi)%32))))
		bK = ce + (cg + (F | (B ^ bG) ^ C + aH))
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))))
		bM = 10
		aD = F
		aE = e + 1
		aF = base.I32_rotl(B, bM)
		aG = base.I32_rotl(E, bM)
		aI = G
		aK = H
		aL = I
		aM = int32(int64(bK<<(uint(bL)%32))+int64(G)) + int32(uint32(bK)>>(uint(bJ-bL)%32))
		aN = C
		aO = D
		aP = int32(int64(bH<<(uint(bI)%32))+int64(H)) + int32(uint32(bH)>>(uint(bJ-bI)%32))
		B = aD
		e = aE
		C = aF
		D = aG
		aH = aI
		aJ = aK
		E = aL
		F = aM
		G = aN
		H = aO
		I = aP
		continue
		break
	}
	aQ = B
	aR = 48
	aT = aH
	aV = aJ
	aW = E
	aX = G
	aY = H
	aZ = C
	a0 = F
	a1 = I
	a2 = D
	k = aQ
	f = aR
	aS = aT
	aU = aV
	J = aW
	K = aX
	L = aY
	N = aZ
	O = a0
	P = a1
	l = a2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		bh = 2
		by = int32(uint32(f)>>(uint(bh)%32)) & 1073741820
		b5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[136])))
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))))
		b7 = *(*int32)(unsafe.Add(a, uint32(c+b6<<(uint(bh)%32))))
		bz = b5 + (b7 + ((l^J)&P ^ l + aU))
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))))
		bB = 32
		b8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[139])))
		b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
		ca = *(*int32)(unsafe.Add(a, uint32(c+b9<<(uint(bh)%32))))
		bC = b8 + (ca + ((k^O)&N ^ k + aS))
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
		bE = 10
		aQ = O
		aR = f + 1
		aT = K
		aV = L
		aW = P
		aX = N
		aY = l
		aZ = base.I32_rotl(k, bE)
		a0 = int32(int64(bC<<(uint(bD)%32))+int64(K)) + int32(uint32(bC)>>(uint(bB-bD)%32))
		a1 = int32(int64(bz<<(uint(bA)%32))+int64(L)) + int32(uint32(bz)>>(uint(bB-bA)%32))
		a2 = base.I32_rotl(J, bE)
		k = aQ
		f = aR
		aS = aT
		aU = aV
		J = aW
		K = aX
		L = aY
		N = aZ
		O = a0
		P = a1
		l = a2
		continue
		break
	}
	a3 = k
	a4 = 64
	a5 = l
	a6 = P
	a8 = aS
	ba = aU
	bb = J
	bc = O
	bd = K
	be = L
	bf = N
	Q = a3
	g = a4
	R = a5
	S = a6
	a7 = a8
	a9 = ba
	T = bb
	U = bc
	V = bd
	W = be
	X = bf
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 80 {
			bg = 2
			br = int32(uint32(g)>>(uint(bg)%32)) & 1073741820
			bZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[136])))
			b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))))
			b1 = *(*int32)(unsafe.Add(a, uint32(c+b0<<(uint(bg)%32))))
			bs = bZ + (b1 + (S ^ T ^ R + a9))
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))))
			bu = 32
			b2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[139])))
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))))
			b4 = *(*int32)(unsafe.Add(a, uint32(c+b3<<(uint(bg)%32))))
			bv = b2 + (b4 + (Q | (X ^ -1) ^ U + a7))
			bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))))
			bx = 10
			a3 = U
			a4 = g + 1
			a5 = base.I32_rotl(T, bx)
			a6 = int32(int64(bs<<(uint(bt)%32))+int64(W)) + int32(uint32(bs)>>(uint(bu-bt)%32))
			a8 = V
			ba = W
			bb = S
			bc = int32(int64(bv<<(uint(bw)%32))+int64(V)) + int32(uint32(bv)>>(uint(bu-bw)%32))
			bd = X
			be = R
			bf = base.I32_rotl(Q, bx)
			Q = a3
			g = a4
			R = a5
			S = a6
			a7 = a8
			a9 = ba
			T = bb
			U = bc
			V = bd
			W = be
			X = bf
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U + ac + T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + Y + S
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V + Z + a9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + aa + W
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + ab + R
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn5079(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, c, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, n, Y, h, Z int32
	var o, aa, p, ab, ac, ad, q, ae, af, ag, r, ah, s, ai, t, aj int32
	var u, ak, b0, bp, b1, bq, br, bs, b2, b3, bt, bu, bv, v, al, d int32
	var am, an, ao, ap, aq, i, ar, j, as, w, at, x, au, y, av, z int32
	var aw, A, ax, B, ay, e, az, C, aA, D, aB, aC, aD, E, aE, aF int32
	var aG, F, aH, G, aI, H, aJ, I, aK, k, aL, f, aM, aN, aO, aP int32
	var aQ, J, aR, K, aS, L, aT, N, aU, O, aV, l, aW, P, aX, Q int32
	var aY, g, aZ, R, a0, S, a1, a2, a3, T, a4, a5, a6, U, a7, V int32
	var a8, W, a9, X, ba, bb, bw, b4, b5, b6, bx, by, bz, b7, b8, b9 int32
	var bA, bB, bC, bc, bD, ca, cb, cc, bE, bF, bG, cd, ce, cf, bH, bI int32
	var bJ, bd, bK, cg, ch, ci, bL, bM, bN, bO, cj, ck, cl, bP, bQ, bR int32
	var be, bS, cm, cn, co, bT, bU, bV, cp, cq, cr, bW, bX, bY int32
	bZ = m.G0
	c = bZ + -64
	m.G0 = c
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6482(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	Y = bm
	Z = -16
	aa = bg
	ab = bi
	ad = bo
	ae = bl
	ag = bj
	ah = bh
	ai = bn
	aj = bk
	ak = bf
	n = Y
	h = Z
	o = aa
	p = ab
	ac = ad
	q = ae
	af = ag
	r = ah
	s = ai
	t = aj
	u = ak
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))))
			bp = 2
			b1 = *(*int32)(unsafe.Add(a, uint32(c+b0<<(uint(bp)%32))))
			bq = b1 + (n ^ s ^ q + ac)
			br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))))
			bs = 32
			b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))))
			b3 = *(*int32)(unsafe.Add(a, uint32(c+b2<<(uint(bp)%32))))
			bt = b3 + (af + (r | (o ^ -1) ^ p)) + 1352829926
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))))
			bv = 10
			Y = s
			Z = h + 1
			aa = base.I32_rotl(r, bv)
			ab = int32(int64(bt<<(uint(bu)%32))+int64(u)) + int32(uint32(bt)>>(uint(bs-bu)%32))
			ad = t
			ae = base.I32_rotl(n, bv)
			ag = u
			ah = p
			ai = int32(int64(bq<<(uint(br)%32))+int64(t)) + int32(uint32(bq)>>(uint(bs-br)%32))
			aj = q
			ak = o
			n = Y
			h = Z
			o = aa
			p = ab
			ac = ad
			q = ae
			af = ag
			r = ah
			s = ai
			t = aj
			u = ak
			continue
		}
		break
		break
	}
	al = n
	am = 16
	ao = ac
	aq = af
	ar = r
	as = q
	at = s
	au = t
	av = u
	aw = o
	ax = p
	v = al
	d = am
	an = ao
	ap = aq
	i = ar
	j = as
	w = at
	x = au
	y = av
	z = aw
	A = ax
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		be = 2
		bS = int32(uint32(d)>>(uint(be)%32)) & 1073741820
		cm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[136])))
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))))
		co = *(*int32)(unsafe.Add(a, uint32(c+cn<<(uint(be)%32))))
		bT = cm + (co + ((w^i)&z ^ i + ap))
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))))
		bV = 32
		cp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[139])))
		cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
		cr = *(*int32)(unsafe.Add(a, uint32(c+cq<<(uint(be)%32))))
		bW = cp + (cr + ((v^j)&A ^ j + an))
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
		bY = 10
		al = A
		am = d + 1
		ao = x
		aq = y
		ar = w
		as = base.I32_rotl(v, bY)
		at = int32(int64(bT<<(uint(bU)%32))+int64(y)) + int32(uint32(bT)>>(uint(bV-bU)%32))
		au = j
		av = z
		aw = base.I32_rotl(i, bY)
		ax = int32(int64(bW<<(uint(bX)%32))+int64(x)) + int32(uint32(bW)>>(uint(bV-bX)%32))
		v = al
		d = am
		an = ao
		ap = aq
		i = ar
		j = as
		w = at
		x = au
		y = av
		z = aw
		A = ax
		continue
		break
	}
	ay = v
	az = 32
	aA = A
	aB = w
	aD = an
	aE = z
	aG = ap
	aH = i
	aI = j
	aJ = x
	aK = y
	B = ay
	e = az
	C = aA
	D = aB
	aC = aD
	E = aE
	aF = aG
	F = aH
	G = aI
	H = aJ
	I = aK
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		bd = 2
		bK = int32(uint32(e)>>(uint(bd)%32)) & 1073741820
		cg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[136])))
		ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))))
		ci = *(*int32)(unsafe.Add(a, uint32(c+ch<<(uint(bd)%32))))
		bL = -1
		bM = cg + (ci + (D | (F ^ bL) ^ G + aF))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))))
		bO = 32
		cj = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[139])))
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))))
		cl = *(*int32)(unsafe.Add(a, uint32(c+ck<<(uint(bd)%32))))
		bP = cj + (cl + (C | (B ^ bL) ^ E + aC))
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))))
		bR = 10
		ay = C
		az = e + 1
		aA = int32(int64(bP<<(uint(bQ)%32))+int64(H)) + int32(uint32(bP)>>(uint(bO-bQ)%32))
		aB = int32(int64(bM<<(uint(bN)%32))+int64(I)) + int32(uint32(bM)>>(uint(bO-bN)%32))
		aD = H
		aE = base.I32_rotl(B, bR)
		aG = I
		aH = D
		aI = base.I32_rotl(F, bR)
		aJ = E
		aK = G
		B = ay
		e = az
		C = aA
		D = aB
		aC = aD
		E = aE
		aF = aG
		F = aH
		G = aI
		H = aJ
		I = aK
		continue
		break
	}
	aL = B
	aM = 48
	aO = aC
	aQ = aF
	aR = F
	aS = E
	aT = C
	aU = H
	aV = I
	aW = G
	aX = D
	k = aL
	f = aM
	aN = aO
	aP = aQ
	J = aR
	K = aS
	L = aT
	N = aU
	O = aV
	l = aW
	P = aX
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		bc = 2
		bD = int32(uint32(f)>>(uint(bc)%32)) & 1073741820
		ca = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[136])))
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))))
		cc = *(*int32)(unsafe.Add(a, uint32(c+cb<<(uint(bc)%32))))
		bE = ca + (cc + ((J^l)&P ^ l + aN))
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))))
		bG = 32
		cd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[139])))
		ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
		cf = *(*int32)(unsafe.Add(a, uint32(c+ce<<(uint(bc)%32))))
		bH = cd + (cf + ((k^L)&K ^ k + aP))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
		bJ = 10
		aL = L
		aM = f + 1
		aO = O
		aQ = N
		aR = P
		aS = base.I32_rotl(k, bJ)
		aT = int32(int64(bH<<(uint(bI)%32))+int64(N)) + int32(uint32(bH)>>(uint(bG-bI)%32))
		aU = K
		aV = l
		aW = base.I32_rotl(J, bJ)
		aX = int32(int64(bE<<(uint(bF)%32))+int64(O)) + int32(uint32(bE)>>(uint(bG-bF)%32))
		k = aL
		f = aM
		aN = aO
		aP = aQ
		J = aR
		K = aS
		L = aT
		N = aU
		O = aV
		l = aW
		P = aX
		continue
		break
	}
	aY = k
	aZ = 64
	a0 = L
	a1 = K
	a3 = aN
	a4 = P
	a6 = aP
	a7 = J
	a8 = l
	a9 = N
	ba = O
	Q = aY
	g = aZ
	R = a0
	S = a1
	a2 = a3
	T = a4
	a5 = a6
	U = a7
	V = a8
	W = a9
	X = ba
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 80 {
			bb = 2
			bw = int32(uint32(g)>>(uint(bb)%32)) & 1073741820
			b4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[136])))
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))))
			b6 = *(*int32)(unsafe.Add(a, uint32(c+b5<<(uint(bb)%32))))
			bx = b4 + (b6 + (Q ^ T ^ V + a2))
			by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))))
			bz = 32
			b7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[139])))
			b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))))
			b9 = *(*int32)(unsafe.Add(a, uint32(c+b8<<(uint(bb)%32))))
			bA = b7 + (b9 + (U | (S ^ -1) ^ R + a5))
			bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))))
			bC = 10
			aY = T
			aZ = g + 1
			a0 = int32(int64(bA<<(uint(bB)%32))+int64(W)) + int32(uint32(bA)>>(uint(bz-bB)%32))
			a1 = base.I32_rotl(U, bC)
			a3 = X
			a4 = int32(int64(bx<<(uint(by)%32))+int64(X)) + int32(uint32(bx)>>(uint(bz-by)%32))
			a6 = W
			a7 = R
			a8 = base.I32_rotl(Q, bC)
			a9 = S
			ba = V
			Q = aY
			g = aZ
			R = a0
			S = a1
			a2 = a3
			T = a4
			a5 = a6
			U = a7
			V = a8
			W = a9
			X = ba
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W + bf
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q + bh
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T + bi
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a2 + bj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + bl
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 + bo
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn5189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, q, g, w, x, l, k, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, G, am, an, ao, H, d, y, z, n, I, h, ap int32
	var aq, ar, as, at, au, t, av, J, aw, K, ax, L, ay, N, O, az int32
	var aA, aB, P, e, A, B, o, i, aC, aD, aE, aF, Q, aG, aH, aI int32
	var C, aJ, R, aK, aL, aM, aN, aO, S, aP, aQ, f, D, E, p, j int32
	var aR, aS, aT, aU, aV, aW, r, aX, T, aY, u, aZ, F, a0, U, V int32
	var a1, v, W, a2, X, s, Y, a3, a4, a5 int32
	Z = m.G0
	c = Z - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6482(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	q = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if q == 32 {
			break
		}
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		*(*int32)(unsafe.Add(a, uint32(c+128+q))) = a5
		q = q + 4
		continue
		break
	}
	g = -64
	w = c
	x = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			l = c + 128
			k = 2
			aa = *(*int32)(unsafe.Add(a, uint32(w)))
			ab = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
			ac = *(*int32)(unsafe.Add(a, uint32(ab<<(uint(k)%32)+l)))
			ad = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))))
			ae = *(*int32)(unsafe.Add(a, uint32(ad<<(uint(k)%32)+l)))
			af = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))))
			ag = *(*int32)(unsafe.Add(a, uint32(af<<(uint(k)%32)+l)))
			ah = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))))
			ai = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(k)%32)+l)))
			aj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))))
			ak = *(*int32)(unsafe.Add(a, uint32(aj<<(uint(k)%32)+l)))
			al = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))))
			G = *(*int32)(unsafe.Add(a, uint32(al<<(uint(k)%32)+l)))
			am = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))))
			an = *(*int32)(unsafe.Add(a, uint32(am<<(uint(k)%32)+l)))
			ao = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
			H = *(*int32)(unsafe.Add(a, uint32(ao<<(uint(k)%32)+l)))
			*(*int32)(unsafe.Add(a, uint32(l+(x^-1)&7<<(uint(k)%32)))) = aa + base.I32_rotl(ac, int32(21)) + base.I32_rotl(ae&ag^(ai&ak^G&an)^G&H^H, int32(25))
			g = g + k
			w = w + 4
			x = x + 1
			continue
		}
		break
		break
	}
	d = -64
	y = 0
	z = 10411456
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			n = c + 128
			I = -1
			h = 2
			ap = *(*int32)(unsafe.Add(a, uint32(z)))
			aq = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))))
			ar = *(*int32)(unsafe.Add(a, uint32(c+aq<<(uint(h)%32))))
			as = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
			at = *(*int32)(unsafe.Add(a, uint32(as<<(uint(h)%32)+n)))
			au = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
			t = *(*int32)(unsafe.Add(a, uint32(au<<(uint(h)%32)+n)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
			J = *(*int32)(unsafe.Add(a, uint32(av<<(uint(h)%32)+n)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
			K = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(h)%32)+n)))
			ax = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
			L = *(*int32)(unsafe.Add(a, uint32(ax<<(uint(h)%32)+n)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
			N = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(h)%32)+n)))
			O = L & N
			az = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
			aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(h)%32)+n)))
			aB = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
			P = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(h)%32)+n)))
			*(*int32)(unsafe.Add(a, uint32(n+(y^I)&7<<(uint(h)%32)))) = ap + (ar + base.I32_rotl(at, int32(21))) + base.I32_rotl(t&(J&(K^I))^J&L^O&t^N&K^aA&t^P&t^O^P, int32(25))
			d = d + h
			y = y + 1
			z = z + 4
			continue
		}
		break
		break
	}
	e = -64
	A = 10411648
	B = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			o = c + 128
			i = 2
			aC = *(*int32)(unsafe.Add(a, uint32(A)))
			aD = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))))
			aE = *(*int32)(unsafe.Add(a, uint32(c+aD<<(uint(i)%32))))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+o)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))))
			aH = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+o)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))))
			C = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+o)))
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))))
			R = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+o)))
			aK = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))))
			aL = *(*int32)(unsafe.Add(a, uint32(aK<<(uint(i)%32)+o)))
			aM = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))))
			aN = *(*int32)(unsafe.Add(a, uint32(aM<<(uint(i)%32)+o)))
			aO = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))))
			S = *(*int32)(unsafe.Add(a, uint32(aO<<(uint(i)%32)+o)))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
			aQ = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(i)%32)+o)))
			*(*int32)(unsafe.Add(a, uint32(o+(B^-1)&7<<(uint(i)%32)))) = aC + (aE + (base.I32_rotl(Q&aH^C&(Q&R)^aL&R^aN&C^S&C^S, int32(25)) + base.I32_rotl(aQ, int32(21))))
			e = e + i
			A = A + 4
			B = B + 1
			continue
		}
		break
		break
	}
	f = -64
	D = 0
	E = 10411840
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			p = c + 128
			j = 2
			aR = *(*int32)(unsafe.Add(a, uint32(E)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(j)%32))))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+p)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
			r = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+p)))
			aX = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
			T = *(*int32)(unsafe.Add(a, uint32(aX<<(uint(j)%32)+p)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
			u = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+p)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))))
			F = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(j)%32)+p)))
			a0 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
			U = *(*int32)(unsafe.Add(a, uint32(a0<<(uint(j)%32)+p)))
			V = U & r
			a1 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
			v = *(*int32)(unsafe.Add(a, uint32(a1<<(uint(j)%32)+p)))
			W = u & r
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
			X = *(*int32)(unsafe.Add(a, uint32(a2<<(uint(j)%32)+p)))
			*(*int32)(unsafe.Add(a, uint32(p+(D^-1)&7<<(uint(j)%32)))) = aR + (aT + base.I32_rotl(aV, int32(21))) + base.I32_rotl(r&T^u&(F&T)^V&F^U&u^v&W^v&F^v&u^v&r^X&r^V^W^X, int32(25))
			f = f + j
			D = D + 1
			E = E + 4
			continue
		}
		break
		break
	}
	s = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if s != 32 {
			Y = l0 + s
			a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
			a4 = *(*int32)(unsafe.Add(a, uint32(c+128+s)))
			*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + a4
			s = s + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn5234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c7, y, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, a6 int32
	var d7, d8, a7, V, W, a8, j, c, G, a9, d9, ea, eb, ec, ed, ee int32
	var ef, eg, r, ba, z, eh, bb, X, ei, bc, Y, ej, bd, Z, ek, be int32
	var aa, el, bf, ab, em, bg, bh, en, ac, bi, eo, bj, bk, O, ep, ad int32
	var eq, er, bl, bm, es, et, bn, eu, ev, ew, bo, ae, af, bp, k, d int32
	var H, bq, ex, ey, ez, eA, eB, eC, eD, eE, s, br, A, eF, bs, ag int32
	var eG, bt, ah, eH, bu, ai, eI, bv, aj, eJ, bw, ak, eK, bx, by, eL int32
	var al, bz, eM, bA, bB, P, eN, am, eO, eP, bC, bD, eQ, eR, bE, eS int32
	var eT, eU, bF, an, ao, bG, l, e, I, bH, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, t, bI, B, e3, bJ, ap, e4, bK, aq, e5, bL, ar, e6, bM int32
	var as, e7, bN, at, e8, bO, bP, e9, au, bQ, fa, bR, bS, Q, fb, av int32
	var fc, fd, bT, bU, fe, ff, bV, fg, fh, fi, bW, aw, ax, bX, n, f int32
	var J, bY, fj, fk, fl, fm, fn, fo, fp, fq, u, bZ, C, fr, b0, ay int32
	var fs, b1, az, ft, b2, aA, fu, b3, aB, fv, b4, aC, fw, b5, b6, fx int32
	var aD, b7, fy, b8, b9, R, fz, aE, fA, fB, ca, cb, fC, fD, cc, fE int32
	var cd, fF, fG, ce, aF, aG, cf, o, g, K, cg, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, v, ch, D, fP, ci, aH, fQ, cj, aI, fR, ck, aJ, fS int32
	var cl, aK, fT, cm, aL, fU, cn, co, fV, aM, cp, fW, cq, cr, S, fX int32
	var aN, fY, fZ, cs, ct, f0, f1, cu, f2, f3, f4, cv, aO, aP, cw, p int32
	var h, L, cx, f5, f6, f7, f8, f9, ga, gb, gc, w, cy, E, gd, cz int32
	var aQ, ge, cA, aR, gf, cB, aS, gg, cC, aT, gh, cD, aU, gi, cE, cF int32
	var gj, aV, cG, gk, cH, cI, T, gl, aW, gm, gn, cJ, cK, gp, gq, cL int32
	var gr, cM, gs, gt, cN, aX, aY, cO, q, i, N, cP, gu, gv, gw, gx int32
	var gy, gz, gA, gB, x, cQ, F, gC, cR, aZ, gD, cS, a0, gE, cT, a1 int32
	var gF, cU, a2, gG, cV, a3, gH, cW, cX, gI, a4, cY, gJ, cZ, c0, U int32
	var gK, a5, gL, gM, c1, c2, gN, gO, c3, gP, c4, gQ, gR, c5, gS, gT int32
	var gU, c6, gV, gW int32
	_, _, _, _, _, _, _, _ = d7, ev, eT, fh, fF, f3, gs, gQ
	c7 = m.G0
	y = c7 - 336
	m.G0 = y
	m.StepsLeft = b - 1
	Fn4405(m, 11297052, 35, 0, 1)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562108, 10352876)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561129, 10352824)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8560833, 10352772)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562673, 10353248)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561318, 10353352)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8560109, 10353300)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561196, 10353404)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561325, 10353560)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8560142, 10353508)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562434, 10353456)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561336, 10355220)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8560153, 10355272)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561203, 10355324)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562454, 10355376)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8559475, 10355428)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8563609, 10355480)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8560099, 10355532)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8563659, 10355584)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8462403, 10356112)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561914, 10380848)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561980, 10380900)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561958, 10380952)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561468, 10381004)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561534, 10381056)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561512, 10381108)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8397329, 10381160)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8560089, 10381160)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8399638, 10405808)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8446233, 10405860)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562317, 10405912)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562343, 10409040)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8519439, 10409092)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8518890, 10409144)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562373, 10409196)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562359, 10409248)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561280, 10409300)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561272, 10409352)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8412303, 10409404)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8522133, 10409456)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8518881, 10409508)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8475658, 10409560)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8562337, 10409612)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561258, 10409664)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561604, 10409716)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8559468, 10409768)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561925, 10410048)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561991, 10410144)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561969, 10410196)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561947, 10410248)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561936, 10410300)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561479, 10410352)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561545, 10410404)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561523, 10410456)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561501, 10410508)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561490, 10410560)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561044, 10410612)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561088, 10410664)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561077, 10410716)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561066, 10410768)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5201(m, 8561055, 10410820)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	a6 = 1
	m.StepsLeft = b - 1
	d7 = Fn395(m, 8542053, 9, a6, a6, l1)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[153]))
	V = 8518807
	W = 9
	a8 = 0
	j = 5381
	c = a8
	G = a8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = W + G
	if 8 <= uint32(a9) {
		goto ag
	}
	z = V - G
	switch a9 - 1 {
	case 0:
		goto ah
	case 1:
		bf = j
		ab = z
		goto i
	case 2:
		goto ai
	case 3:
		bd = j
		Z = z
		goto j
	case 4:
		goto aj
	case 5:
		bb = j
		X = z
		goto k
	case 6:
		goto ak
	default:
		ac = j
	}
al:
	bi = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	bj = bi + (eo|ac)<<2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == -1 {
		goto an
	}
	O = bk + bi
	ep = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if ep != ac|-2147483648 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ad == 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if eq != W {
		goto b
	}
	m.StepsLeft = b - 1
	er = Fn6380(m, ad+16, V, W)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		bl = O
		goto l
	}
b:
	bj = O + 12
	goto am
a:
	m.StepsLeft = b
	return 0
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	es = *(*int32)(unsafe.Add(a, _consts[3]))
	et = *(*int32)(unsafe.Add(a, uint32(es)+328))
	bn = 0
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	m.StepsLeft = b - 1
	ev = Fn247(m, bm+32, et, bn, base.B2i32(eu != 2), 3, bn)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[153]))
	ae = 8488256
	af = 14
	bp = 0
	k = 5381
	d = bp
	H = bp
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = af + H
	if 8 <= uint32(bq) {
		goto aq
	}
	A = ae - H
	switch bq - 1 {
	case 0:
		goto ar
	case 1:
		bw = k
		ak = A
		goto m
	case 2:
		goto as
	case 3:
		bu = k
		ai = A
		goto n
	case 4:
		goto at
	case 5:
		bs = k
		ag = A
		goto o
	case 6:
		goto au
	default:
		al = k
	}
av:
	bz = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bA = bz + (eM|al)<<2
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB == -1 {
		goto ax
	}
	P = bB + bz
	eN = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if eN != al|-2147483648 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if am == 0 {
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if eO != af {
		goto c
	}
	m.StepsLeft = b - 1
	eP = Fn6380(m, am+16, ae, af)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		bC = P
		goto p
	}
c:
	bA = P + 12
	goto aw
ag:
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))))
	ea = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))))
	eb = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))))
	ec = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	ed = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))))
	ee = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))))
	r = 33
	ba = 8
	j = d9 + (ea+(eb+(ec+(ed+(ee+(ef+(eg+j*r)*r)*r)*r)*r)*r)*r)*r
	c = c + ba
	G = G - ba
	goto af
q:
	en = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	ac = en + bg*33
	goto al
i:
	em = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bg = em + bf*33
	bh = ab + 1
	goto q
r:
	el = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	bf = el + be*33
	ab = aa + 1
	goto i
j:
	ek = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	be = ek + bd*33
	aa = Z + 1
	goto r
s:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	bd = ej + bc*33
	Z = Y + 1
	goto j
k:
	ei = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	bc = ei + bb*33
	Y = X + 1
	goto s
ak:
	eh = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))))
	bb = eh + j*33
	X = V - G + 1
	goto k
ah:
	bg = j
	bh = z
	goto q
ai:
	be = j
	aa = z
	goto r
aj:
	bc = j
	Y = z
	goto s
l:
	goto ao
an:
	bl = 0
	goto l
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	eQ = *(*int32)(unsafe.Add(a, _consts[3]))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+328))
	bE = 0
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	m.StepsLeft = b - 1
	eT = Fn247(m, bD+32, eR, bE, base.B2i32(eS != 2), 3, bE)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[153]))
	an = 8407072
	ao = 9
	bG = 0
	l = 5381
	e = bG
	I = bG
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = ao + I
	if 8 <= uint32(bH) {
		goto aA
	}
	B = an - I
	switch bH - 1 {
	case 0:
		goto aB
	case 1:
		bN = l
		at = B
		goto t
	case 2:
		goto aC
	case 3:
		bL = l
		ar = B
		goto u
	case 4:
		goto aD
	case 5:
		bJ = l
		ap = B
		goto v
	case 6:
		goto aE
	default:
		au = l
	}
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bR = bQ + (fa|au)<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == -1 {
		goto aH
	}
	Q = bS + bQ
	fb = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fb != au|-2147483648 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if av == 0 {
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fc != ao {
		goto d
	}
	m.StepsLeft = b - 1
	fd = Fn6380(m, av+16, an, ao)
	a = m.M
	b = m.StepsLeft
	if fd == 0 {
		bT = Q
		goto w
	}
d:
	bR = Q + 12
	goto aG
aq:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))))
	ey = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
	ez = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
	eA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))))
	eB = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))))
	eC = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
	eD = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))))
	eE = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))))
	s = 33
	br = 8
	k = ex + (ey+(ez+(eA+(eB+(eC+(eD+(eE+k*s)*s)*s)*s)*s)*s)*s)*s
	d = d + br
	H = H - br
	goto ap
x:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	al = eL + bx*33
	goto av
m:
	eK = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bx = eK + bw*33
	by = ak + 1
	goto x
y:
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bw = eJ + bv*33
	ak = aj + 1
	goto m
n:
	eI = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bv = eI + bu*33
	aj = ai + 1
	goto y
z:
	eH = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bu = eH + bt*33
	ai = ah + 1
	goto n
o:
	eG = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bt = eG + bs*33
	ah = ag + 1
	goto z
au:
	eF = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))))
	bs = eF + k*33
	ag = ae - H + 1
	goto o
ar:
	bx = k
	by = A
	goto x
as:
	bv = k
	aj = A
	goto y
at:
	bt = k
	ah = A
	goto z
p:
	goto ay
ax:
	bC = 0
	goto p
aI:
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	fe = *(*int32)(unsafe.Add(a, _consts[3]))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+328))
	bV = 0
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	m.StepsLeft = b - 1
	fh = Fn247(m, bU+32, ff, bV, base.B2i32(fg != 2), 3, bV)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[153]))
	aw = 8562089
	ax = 11
	bX = 0
	n = 5381
	f = bX
	J = bX
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = ax + J
	if 8 <= uint32(bY) {
		goto aK
	}
	C = aw - J
	switch bY - 1 {
	case 0:
		goto aL
	case 1:
		b4 = n
		aC = C
		goto A
	case 2:
		goto aM
	case 3:
		b2 = n
		aA = C
		goto B
	case 4:
		goto aN
	case 5:
		b0 = n
		ay = C
		goto C
	case 6:
		goto aO
	default:
		aD = n
	}
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	b8 = b7 + (fy|aD)<<2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == -1 {
		goto aR
	}
	R = b9 + b7
	fz = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fz != aD|-2147483648 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aE == 0 {
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if fA != ax {
		goto e
	}
	m.StepsLeft = b - 1
	fB = Fn6380(m, aE+16, aw, ax)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		ca = R
		goto D
	}
e:
	b8 = R + 12
	goto aQ
aA:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))))
	eW = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	eX = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))))
	eY = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))))
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))))
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))))
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[176]))))
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))))
	t = 33
	bI = 8
	l = eV + (eW+(eX+(eY+(eZ+(e0+(e1+(e2+l*t)*t)*t)*t)*t)*t)*t)*t
	e = e + bI
	I = I - bI
	goto az
E:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	au = e9 + bO*33
	goto aF
t:
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bO = e8 + bN*33
	bP = at + 1
	goto E
F:
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bN = e7 + bM*33
	at = as + 1
	goto t
u:
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bM = e6 + bL*33
	as = ar + 1
	goto F
G:
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bL = e5 + bK*33
	ar = aq + 1
	goto u
v:
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bK = e4 + bJ*33
	aq = ap + 1
	goto G
aE:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))))
	bJ = e3 + l*33
	ap = an - I + 1
	goto v
aB:
	bO = l
	bP = B
	goto E
aC:
	bM = l
	as = B
	goto F
aD:
	bK = l
	aq = B
	goto G
w:
	goto aI
aH:
	bT = 0
	goto w
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	fC = *(*int32)(unsafe.Add(a, _consts[3]))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+328))
	cc = 0
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	cd = 2
	m.StepsLeft = b - 1
	fF = Fn247(m, cb+32, fD, cc, base.B2i32(fE != cd), cd, cc)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[153]))
	aF = 8422270
	aG = 11
	cf = 0
	o = 5381
	g = cf
	K = cf
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = aG + K
	if 8 <= uint32(cg) {
		goto aU
	}
	D = aF - K
	switch cg - 1 {
	case 0:
		goto aV
	case 1:
		cm = o
		aL = D
		goto H
	case 2:
		goto aW
	case 3:
		ck = o
		aJ = D
		goto I
	case 4:
		goto aX
	case 5:
		ci = o
		aH = D
		goto J
	case 6:
		goto aY
	default:
		aM = o
	}
aZ:
	cp = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cq = cp + (fW|aM)<<2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == -1 {
		goto a1
	}
	S = cr + cp
	fX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if fX != aM|-2147483648 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aN == 0 {
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if fY != aG {
		goto f
	}
	m.StepsLeft = b - 1
	fZ = Fn6380(m, aN+16, aF, aG)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		cs = S
		goto K
	}
f:
	cq = S + 12
	goto a0
aK:
	fj = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))))
	fk = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))))
	fl = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))))
	fm = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))))
	fn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[182]))))
	fo = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))))
	fp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))))
	u = 33
	bZ = 8
	n = fj + (fk+(fl+(fm+(fn+(fo+(fp+(fq+n*u)*u)*u)*u)*u)*u)*u)*u
	f = f + bZ
	J = J - bZ
	goto aJ
L:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	aD = fx + b5*33
	goto aP
A:
	fw = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	b5 = fw + b4*33
	b6 = aC + 1
	goto L
M:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	b4 = fv + b3*33
	aC = aB + 1
	goto A
B:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	b3 = fu + b2*33
	aB = aA + 1
	goto M
N:
	ft = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	b2 = ft + b1*33
	aA = az + 1
	goto B
C:
	fs = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	b1 = fs + b0*33
	az = ay + 1
	goto N
aO:
	fr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))))
	b0 = fr + n*33
	ay = aw - J + 1
	goto C
aL:
	b5 = n
	b6 = C
	goto L
aM:
	b3 = n
	aB = C
	goto M
aN:
	b1 = n
	az = C
	goto N
D:
	goto aS
aR:
	ca = 0
	goto D
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	f0 = *(*int32)(unsafe.Add(a, _consts[3]))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+328))
	cu = 0
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	m.StepsLeft = b - 1
	f3 = Fn247(m, ct+32, f1, cu, base.B2i32(f2 != 2), 1, cu)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[153]))
	aO = 8422270
	aP = 11
	cw = 0
	p = 5381
	h = cw
	L = cw
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = aP + L
	if 8 <= uint32(cx) {
		goto a4
	}
	E = aO - L
	switch cx - 1 {
	case 0:
		goto a5
	case 1:
		cD = p
		aU = E
		goto O
	case 2:
		goto a6
	case 3:
		cB = p
		aS = E
		goto P
	case 4:
		goto a7
	case 5:
		cz = p
		aQ = E
		goto Q
	case 6:
		goto a8
	default:
		aV = p
	}
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cH = cG + (gk|aV)<<2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == -1 {
		goto bb
	}
	T = cI + cG
	gl = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if gl != aV|-2147483648 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aW == 0 {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if gm != aP {
		goto g
	}
	m.StepsLeft = b - 1
	gn = Fn6380(m, aW+16, aO, aP)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		cJ = T
		goto R
	}
g:
	cH = T + 12
	goto ba
aU:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))))
	fI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[187]))))
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[188]))))
	fK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[190]))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[191]))))
	fN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))))
	fO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))))
	v = 33
	ch = 8
	o = fH + (fI+(fJ+(fK+(fL+(fM+(fN+(fO+o*v)*v)*v)*v)*v)*v)*v)*v
	g = g + ch
	K = K - ch
	goto aT
S:
	fV = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	aM = fV + cn*33
	goto aZ
H:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	cn = fU + cm*33
	co = aL + 1
	goto S
T:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	cm = fT + cl*33
	aL = aK + 1
	goto H
I:
	fS = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	cl = fS + ck*33
	aK = aJ + 1
	goto T
U:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	ck = fR + cj*33
	aJ = aI + 1
	goto I
J:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	cj = fQ + ci*33
	aI = aH + 1
	goto U
aY:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))))
	ci = fP + o*33
	aH = aF - K + 1
	goto J
aV:
	cn = o
	co = D
	goto S
aW:
	cl = o
	aK = D
	goto T
aX:
	cj = o
	aI = D
	goto U
K:
	goto a2
a1:
	cs = 0
	goto K
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gp = *(*int32)(unsafe.Add(a, _consts[3]))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+328))
	cL = 0
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cM = 2
	m.StepsLeft = b - 1
	gs = Fn247(m, cK+32, gq, cL, base.B2i32(gr != cM), cM, cL)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, _consts[153]))
	aX = 8475619
	aY = 9
	cO = 0
	q = 5381
	i = cO
	N = cO
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = aY + N
	if 8 <= uint32(cP) {
		goto be
	}
	F = aX - N
	switch cP - 1 {
	case 0:
		goto bf
	case 1:
		cV = q
		a3 = F
		goto V
	case 2:
		goto bg
	case 3:
		cT = q
		a1 = F
		goto W
	case 4:
		goto bh
	case 5:
		cR = q
		aZ = F
		goto X
	case 6:
		goto bi
	default:
		a4 = q
	}
bj:
	cY = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cZ = cY + (gJ|a4)<<2
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == -1 {
		goto bl
	}
	U = c0 + cY
	gK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if gK != a4|-2147483648 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a5 == 0 {
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if gL != aY {
		goto h
	}
	m.StepsLeft = b - 1
	gM = Fn6380(m, a5+16, aX, aY)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		c1 = U
		goto Y
	}
h:
	cZ = U + 12
	goto bk
a4:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[186]))))
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[187]))))
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[188]))))
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[189]))))
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[190]))))
	ga = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))))
	gb = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[192]))))
	gc = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[193]))))
	w = 33
	cy = 8
	p = f5 + (f6+(f7+(f8+(f9+(ga+(gb+(gc+p*w)*w)*w)*w)*w)*w)*w)*w
	h = h + cy
	L = L - cy
	goto a3
Z:
	gj = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	aV = gj + cE*33
	goto a9
O:
	gi = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	cE = gi + cD*33
	cF = aU + 1
	goto Z
aa:
	gh = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	cD = gh + cC*33
	aU = aT + 1
	goto O
P:
	gg = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	cC = gg + cB*33
	aT = aS + 1
	goto aa
ab:
	gf = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	cB = gf + cA*33
	aS = aR + 1
	goto P
Q:
	ge = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	cA = ge + cz*33
	aR = aQ + 1
	goto ab
a8:
	gd = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[193]))))
	cz = gd + p*33
	aQ = aO - L + 1
	goto Q
a5:
	cE = p
	cF = E
	goto Z
a6:
	cC = p
	aT = E
	goto aa
a7:
	cA = p
	aR = E
	goto ab
R:
	goto bc
bb:
	cJ = 0
	goto R
bm:
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+328))
	c3 = 0
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	c4 = 2
	m.StepsLeft = b - 1
	gQ = Fn247(m, c2+32, gO, c3, base.B2i32(gP != c4), c4, c3)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c5 = y + 4
	base.MemoryFill(m, c5, int32(0), int32(332))
	gS = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	gT = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, 8398780, 11, 1)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+324)) = 10412800
	*(*int32)(unsafe.Add(a, uint32(y)+244)) = 10206340
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gT
	m.StepsLeft = b - 1
	c6 = Fn745(m, c5, 0, 32)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+252)) = 3012
	gW = 11297100
	base.MemoryCopy(m, gW, int32(10206340), int32(104))
	*(*int32)(unsafe.Add(a, _consts[195])) = 3013
	*(*int32)(unsafe.Add(a, _consts[196])) = 3014
	*(*int32)(unsafe.Add(a, _consts[197])) = 16
	m.G0 = y + 336
	m.StepsLeft = b
	return 0
be:
	gu = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[198]))))
	gv = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[199]))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[200]))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[201]))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[202]))))
	gz = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))))
	gA = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[204]))))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[205]))))
	x = 33
	cQ = 8
	q = gu + (gv+(gw+(gx+(gy+(gz+(gA+(gB+q*x)*x)*x)*x)*x)*x)*x)*x
	i = i + cQ
	N = N - cQ
	goto bd
ac:
	gI = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	a4 = gI + cW*33
	goto bj
V:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	cW = gH + cV*33
	cX = a3 + 1
	goto ac
ad:
	gG = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	cV = gG + cU*33
	a3 = a2 + 1
	goto V
W:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cU = gF + cT*33
	a2 = a1 + 1
	goto ad
ae:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	cT = gE + cS*33
	a1 = a0 + 1
	goto W
X:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	cS = gD + cR*33
	a0 = aZ + 1
	goto ae
bi:
	gC = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[205]))))
	cR = gC + q*33
	aZ = aX - N + 1
	goto X
bf:
	cW = q
	cX = F
	goto ac
bg:
	cU = q
	a2 = F
	goto ad
bh:
	cS = q
	a0 = F
	goto ae
Y:
	goto bm
bl:
	c1 = 0
	goto Y
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, a3, e, U, i, a4, j, a5, a6, V, a7, W, X, Y, Z int32
	var a8, aa, k, a9, l, ba, bb, ab, bc, ac, ad, ae, af, bd, ag, be int32
	var bf, d, bg, g, n, ah, o, bh, p, bi, bj, ai, bk, aj, ak, al int32
	var am, bl, q, bm, r, bn, s, bo, bp, bq, t, an, br, bs, ao, bt int32
	var ap, bu, aq, u, bv, v, bw, w, bx, by, bz, x, ar, bA, bB, bC int32
	var as, y, at, z, bD, A, bE, bF, au, bG, av, aw, ax, ay, bH, bI int32
	var bJ, bK, bL, bM, bN, B, az, C, bO, D, bP, bQ, aA, bR, aB, aC int32
	var aD, aE, bS, bT, bU, E, h, F, aF, G, bV, H, bW, bX, aG, bY int32
	var aH, aI, aJ, aK, bZ, I, aL, J, b0, K, b1, b2, aM, b3, aN, aO int32
	var aP, aQ, b4, b5, b6, f, L, b7, b8, N, O, aR, P, b9, Q, ca int32
	var cb, aS, cc, aT, aU, aV, aW, cd, ce, cf, cg, R, aX, S, ch, T int32
	var ci, cj, aY, ck, aZ, a0, a1, cl, cm int32
	var cn, co, cp, cq int64
	_, _, _, _, _, _, _, _, _, _, _ = a5, ba, bi, bo, bx, bE, bP, bW, b1, ca, ci
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8579655, c+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 == 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = aa + 11
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(a9) {
		ac = e
		ad = k
		ae = aa
		goto f
	}
	l = k
g:
	m.StepsLeft = b - 1
	ba = Fn4905(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	ad = l
	ae = bc
f:
	af = ac + ae
	bd = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(af)+23)) = bd
	co = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = co
	ag = ad
h:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ag
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf&33554431 == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cp
	m.StepsLeft = b - 1
	d = Fn4662(m, c+8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto i
	}
	p = g
j:
	m.StepsLeft = b - 1
	bi = Fn4905(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = p
	ak = ai
	al = bk
k:
	if g != 0 {
		goto l
	}
m:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aj
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(bn) {
		t = r
		an = q
		goto o
	}
	s = r
p:
	m.StepsLeft = b - 1
	bo = Fn4905(m, l0, s, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s
	an = bq
o:
	br = 32
	*(*uint8)(unsafe.Add(a, uint32(t+an+15))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao&64 != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bt - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto c
	}
	if ao&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq&100663296 != 0 {
		goto r
	}
	as = aq
s:
	if as&134217728 != 0 {
		goto t
	}
u:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8527779, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	if bM&8 != 0 {
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bN == 1 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = b6
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if base.B2i32(2 <= uint32(L-63))&base.B2i32(L != 164) == 0 {
		goto x
	}
y:
	f = f + 28
	goto w
a:
	m.StepsLeft = b
	return
d:
	if e == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = U + 11
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(a4) {
		W = e
		X = i
		Y = U
		goto A
	}
	j = i
B:
	m.StepsLeft = b - 1
	a5 = Fn4905(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = V
	X = j
	Y = a7
A:
	Z = W + Y
	a8 = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(Z)+23)) = a8
	cn = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = cn
	ag = X
	goto h
z:
	j = 11
	goto B
e:
	l = 11
	goto g
i:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = ah + g
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(bh) {
		aj = o
		ak = n
		al = ah
		goto k
	}
	p = o
	goto j
l:
	am = 16
	base.MemoryCopy(m, ak+al+am, d+am, g)
	goto m
n:
	s = 1
	goto p
q:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
r:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bv + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(bw) {
		x = v
		ar = u
		goto D
	}
	w = v
E:
	m.StepsLeft = b - 1
	bx = Fn4905(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w
	ar = bz
D:
	bA = 38
	*(*uint8)(unsafe.Add(a, uint32(x+ar+15))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = x
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = bC
	goto s
C:
	w = 1
	goto E
t:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = at + 3
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bD) {
		av = y
		aw = z
		ax = at
		goto G
	}
	A = z
H:
	m.StepsLeft = b - 1
	bE = Fn4905(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = A
	ax = bG
G:
	ay = av + ax
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+18)) = uint8(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, _consts[211])))
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aw
	goto u
F:
	A = 3
	goto H
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = aX + 2
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(ch) {
		aZ = R
		a0 = aX
		a1 = S
		goto J
	}
	T = S
K:
	m.StepsLeft = b - 1
	ci = Fn4905(m, l0, T, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = aY
	a0 = ck
	a1 = T
J:
	cl = 23840
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0)+16)) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = a1
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = az + 3
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bO) {
		aB = C
		aC = B
		aD = az
		goto M
	}
	D = C
N:
	m.StepsLeft = b - 1
	bP = Fn4905(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = D
	aC = aA
	aD = bR
M:
	aE = aC + aD
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	*(*uint8)(unsafe.Add(a, uint32(aE)+18)) = uint8(bS)
	bT = int32(*(*uint16)(unsafe.Add(a, _consts[213])))
	*(*uint16)(unsafe.Add(a, uint32(aE)+16)) = uint16(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = aB
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != 0 {
		goto O
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = aL + 9
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(b0) {
		aN = I
		aO = aL
		aP = J
		goto Q
	}
	K = J
R:
	m.StepsLeft = b - 1
	b1 = Fn4905(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = aM
	aO = b3
	aP = K
Q:
	aQ = aN + aO
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+24)) = uint8(b4)
	cq = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = cq
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = aP
	goto b
L:
	D = 3
	goto N
O:
	h = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto S
	}
	H = h
T:
	m.StepsLeft = b - 1
	bW = Fn4905(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bY
	aI = H
	aJ = aG
U:
	if h != 0 {
		goto V
	}
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aI
	goto b
S:
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aF + h
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bV) {
		aH = aF
		aI = G
		aJ = F
		goto U
	}
	H = G
	goto T
V:
	aK = 16
	base.MemoryCopy(m, aH+aJ+aK, E+aK, h)
	goto W
P:
	K = 9
	goto R
X:
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aR + 3
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(b9) {
		aT = O
		aU = P
		aV = aR
		goto Z
	}
	Q = P
aa:
	m.StepsLeft = b - 1
	ca = Fn4905(m, l0, Q, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = aS
	aU = Q
	aV = cc
Z:
	aW = aT + aV
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	*(*uint8)(unsafe.Add(a, uint32(aW)+18)) = uint8(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, _consts[213])))
	*(*uint16)(unsafe.Add(a, uint32(aW)+16)) = uint16(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = aU
	m.StepsLeft = b - 1
	Fn5329(m, l0, N)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
ab:
	if L == 64 {
		goto ac
	}
	N = 0
ad:
	goto X
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b7 == l3+1 {
		goto ab
	}
	goto y
ac:
	b8 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	N = b8
	goto ad
Y:
	Q = 3
	goto aa
I:
	T = 2
	goto K
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bH, h, W, bI, bJ, bK, X, aB, bL, G, bM, bN, aC, aD, bO int32
	var aE, bP, k, z, Y, aF, aG, aH, bQ, Z, aa, ab, ac, bR, aI, aJ int32
	var bS, aK, ad, bT, bU, aL, aM, bV, aN, aO, aP, aQ, bW, bX, l, bY int32
	var bZ, b0, b1, b2, r, aR, H, aS, d, i, I, b3, aT, J, ae, K int32
	var b4, aU, L, af, N, b5, ag, O, ah, P, b6, aV, aW, n, o, A int32
	var b7, Q, ai, b8, aX, aY, aZ, a0, aj, a1, ak, s, t, R, a2, b9 int32
	var a3, a4, u, ca, v, B, cb, a5, cc, a6, cd, c, al, am, an, ce int32
	var cf, cg, ch, ci, a7, cj, a8, ck, a9, cl, ba, cm, ao, bb, bc, bd int32
	var be, bf, cn, bg, co, cp, w, e, x, C, ap, D, aq, p, cq, cr int32
	var bh, cs, ct, cu, bi, bj, f, ar, E, g, bk, cv, cw, cx, cy, cz int32
	var cA, cB, cC, j, bl, y, cD, bm, as, cE, bn, at, cF, bo, au, cG int32
	var bp, av, cH, bq, aw, cI, br, bs, cJ, ax, bt, cK, bu, bv, S, cL int32
	var ay, cM, cN, az, cO, bw, aA, cP, cQ, bx, q, by, bz, cR, cS, cT int32
	var cU, cV, cW, cX, T, bA, cY, bB, bC, cZ, c0, c1, c2, c3, bD, U int32
	var c4, c5, bE, bF, c6, V, c7, c8, bG, c9, da, db int32
	var dc int64
	_, _ = ch, cT
	F = 0
	bH = m.G0
	h = bH - 32
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto y
	}
	aI = 1
	if W != aI {
		goto z
	}
	ad = l0 + 48
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bT == 6 {
		goto A
	}
	aL = 1
	m.StepsLeft = b - 1
	aM = Fn678(m, ad, aL)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aM != 0 {
		r = aM
		goto d
	}
	aN = ad
	aO = 9
	aP = aL
	aQ = 4
B:
	m.StepsLeft = b - 1
	Fn661(m, aO, aP, 0, aQ, aN)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	m.G0 = h + 32
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8410295, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
g:
	c9 = *(*int32)(unsafe.Add(a, _consts[216]))
	m.StepsLeft = b - 1
	Fn671(m, c9, 1, 8487574, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = D - 32
	m.StepsLeft = b - 1
	p = Fn4624(m, ap, e)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if base.B2i32(x == 0)|base.B2i32(e != 8) != 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, _consts[217]))
	if C != cr {
		goto e
	}
	dc = *(*int64)(unsafe.Add(a, uint32(p)))
	if dc != 7308057374787985247 {
		goto e
	}
	m.StepsLeft = b - 1
	bh = Fn180(m, x)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if bh == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4547(m, aq)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cu + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	T = bh
	bA = 776
C:
	*(*int32)(unsafe.Add(a, uint32(D-24))) = bA
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bB = D - 16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC != 0 {
		goto D
	}
E:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+32)) = U
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if c4&64 != 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
	bE = 262
G:
	*(*int32)(unsafe.Add(a, uint32(bD)+40)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	*(*int32)(unsafe.Add(a, uint32(bF)+48)) = V
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if c7&64 != 0 {
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c8 + 1
	bG = 262
I:
	*(*int32)(unsafe.Add(a, uint32(bF)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(D-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = T
	*(*int32)(unsafe.Add(a, uint32(D-12))) = C
	goto b
J:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = *(*int32)(unsafe.Add(a, _consts[218]))
	if bf != 0 {
		goto K
	}
	bg = cn
L:
	m.StepsLeft = b - 1
	co = Fn707(m, l1, bg)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto b
	}
	w = l1
	e = al
	x = ao
	C = an
	ap = am
	goto k
l:
	w = l0 + 16
	e = bb
	x = bc
	C = bd
	ap = be
	goto k
m:
	m.StepsLeft = b - 1
	an = Fn3112(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if an == 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a9&64 != 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cl - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto h
	}
	if a9&128 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
h:
	ao = 0
	if l2 == ao {
		goto J
	}
	bb = al
	bc = ao
	bd = an
	be = am
	goto l
d:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(aR) < 2 {
		goto g
	}
	H = r + 16
	aS = H + aR
	d = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS-2) < uint32(d) {
		goto g
	}
	i = aS - 1 - d
	I = 0
	if base.B2i32(d&3 == I)|base.B2i32(i == I) == I {
		goto P
	}
	n = d
	o = i
	A = base.B2i32(i != I)
f:
	if A == 0 {
		goto n
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(58 == b7)|base.B2i32(uint32(o) < 4) == 0 {
		goto Q
	}
	a1 = n
	ak = o
R:
	if ak == 0 {
		goto n
	}
	s = a1
	t = ak
c:
	R = s
	a2 = t
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 58 == b9 {
		goto T
	}
	a3 = 1
	a4 = a2 - a3
	if a4 != 0 {
		R = R + a3
		a2 = a4
		goto S
	}
n:
	u = 0
U:
	if u == 0 {
		goto g
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ca != 58 {
		d = u + 1
		goto O
	}
	v = u - H
	m.StepsLeft = b - 1
	B = Fn4873(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	a5 = B + 16
	if v != 0 {
		goto V
	}
W:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(v+a5))) = uint8(cc)
	a6 = 2
	cd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = B
	al = cd - v - a6
	am = u + a6
	goto m
o:
	if z != 0 {
		goto j
	}
	r = k
	goto d
p:
	if z != 0 {
		goto X
	}
	if l == 0 {
		r = k
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b0&64 == 0 {
		goto Y
	}
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = k
	al = b2
	am = l + 16
	goto m
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = bX
	goto p
y:
	if W == 1 {
		goto ab
	}
	X = W
ac:
	if uint32(X-3) <= 4294967293 {
		goto ad
	}
	G = l0 + 48
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bM - 6 {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	}
	aC = 1
	m.StepsLeft = b - 1
	aD = Fn678(m, G, aC)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aD == 0 {
		goto ag
	}
	aE = aD
ah:
	k = aE
	z = 0
ai:
	if X == 1 {
		goto o
	}
	Y = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 6 {
		goto aa
	}
	if aF == 1 {
		goto o
	}
	aG = 2
	m.StepsLeft = b - 1
	aH = Fn678(m, Y, aG)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aH != 0 {
		l = aH
		goto p
	}
	Z = 9
	aa = Y
	ab = aG
	ac = 5
q:
	m.StepsLeft = b - 1
	Fn661(m, Z, ab, 0, ac, aa)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
ab:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8515517, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[49]))
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = bK
	goto ac
a:
	m.StepsLeft = b
	return
ad:
	aB = 1
	m.StepsLeft = b - 1
	Fn660(m, aB, 2)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Z = aB
	aa = F
	ab = F
	ac = 0
	goto q
af:
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	k = F
	z = bP
	goto ai
ag:
	Z = 9
	aa = G
	ab = aC
	ac = 34
	goto q
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = bN
	goto ah
z:
	aJ = 1
	m.StepsLeft = b - 1
	Fn660(m, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aK = 0
	aN = aK
	aO = aI
	aP = F
	aQ = aK
	goto B
A:
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = bU
	goto d
X:
	if l == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bb = bY
	bc = z
	bd = bZ
	be = l + 16
	goto l
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
	goto Z
P:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b3 == 58 {
		goto aj
	}
	aT = 1
	J = i - aT
	ae = 0
	K = d + aT
	if base.B2i32(K&3 == ae)|base.B2i32(J == ae) != 0 {
		n = K
		o = J
		A = base.B2i32(J != ae)
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b4 == 58 {
		s = K
		t = J
		goto c
	}
	aU = 2
	L = i - aU
	af = 0
	N = d + aU
	if base.B2i32(N&3 == af)|base.B2i32(L == af) != 0 {
		n = N
		o = L
		A = base.B2i32(L != af)
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b5 == 58 {
		s = N
		t = L
		goto c
	}
	ag = 3
	O = i - ag
	ah = 0
	P = d + ag
	if base.B2i32(P&ag == ah)|base.B2i32(O == ah) != 0 {
		n = P
		o = O
		A = base.B2i32(O != ah)
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if b6 == 58 {
		s = P
		t = O
		goto c
	}
	aV = 4
	aW = i - aV
	n = d + aV
	o = aW
	A = base.B2i32(aW != 0)
	goto f
aj:
	s = d
	t = i
	goto c
Q:
	Q = n
	ai = o
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	aX = b8 ^ 976894522
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		s = Q
		t = ai
		goto c
	}
	aZ = 4
	a0 = Q + aZ
	aj = ai - aZ
	if 3 < uint32(aj) {
		Q = a0
		ai = aj
		goto ak
	}
	a1 = a0
	ak = aj
	goto R
T:
	u = R
	goto U
V:
	base.MemoryCopy(m, a5, H, v)
	goto W
M:
	cf = *(*int32)(unsafe.Add(a, _consts[49]))
	if cf == 0 {
		goto al
	}
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7&64 != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = cj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto b
	}
	if a7&128 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	cg = *(*int32)(unsafe.Add(a, _consts[216]))
	m.StepsLeft = b - 1
	ch = Fn519(m, cg, 0, 8400389, h)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
K:
	bg = bf
	goto L
e:
	bi = C + 44
	bj = 0
	f = 5381
	ar = bj
	E = bj
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = p + ar
	bk = e + E
	if 8 <= uint32(bk) {
		goto ap
	}
	y = p - E
	switch bk - 1 {
	case 0:
		goto aq
	case 1:
		bq = f
		aw = y
		goto r
	case 2:
		goto ar
	case 3:
		bo = f
		au = y
		goto s
	case 4:
		goto as
	case 5:
		bm = f
		as = y
		goto t
	case 6:
		goto at
	default:
		ax = f
	}
au:
	bt = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bu = bt + (cK|ax)<<2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == -1 {
		goto aw
	}
	S = bv + bt
	cL = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cL != ax|-2147483648 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ay == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if cM != e {
		goto i
	}
	m.StepsLeft = b - 1
	cN = Fn6380(m, ay+16, p, e)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		az = S
		goto u
	}
i:
	bu = S + 12
	goto av
ax:
	if az == 0 {
		goto ay
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn4547(m, aq)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	T = cW
	bA = 0
	goto C
ap:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	j = 33
	bl = 8
	f = cv + (cw+(cx+(cy+(cz+(cA+(cB+(cC+f*j)*j)*j)*j)*j)*j)*j)*j
	ar = ar + bl
	E = E - bl
	goto ao
v:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	ax = cJ + br*33
	goto au
r:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	br = cI + bq*33
	bs = aw + 1
	goto v
w:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bq = cH + bp*33
	aw = av + 1
	goto r
s:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bp = cG + bo*33
	av = au + 1
	goto w
x:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bo = cF + bn*33
	au = at + 1
	goto s
t:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bn = cE + bm*33
	at = as + 1
	goto x
at:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bm = cD + f*33
	as = p - E + 1
	goto t
aq:
	br = f
	bs = y
	goto v
ar:
	bp = f
	av = y
	goto w
as:
	bn = f
	at = y
	goto x
u:
	goto ax
aw:
	az = 0
	goto u
ay:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bw = e & -8
	aA = bw + 24
	if 32769 <= uint32(aA) {
		goto az
	}
	bx = h - (bw+39)&-16
	m.G0 = bx
	q = bx
aA:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	by = q + 16
	if e != 0 {
		goto aB
	}
aC:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(by+e))) = uint8(bz)
	cR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	cS = *(*int32)(unsafe.Add(a, _consts[216]))
	m.StepsLeft = b - 1
	cT = Fn519(m, cS, bz, 8400296, h+16)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if uint32(aA) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, q)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	cP = Fn4873(m, aA)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	q = cP
	goto aA
aB:
	base.MemoryCopy(m, by, ap, e)
	goto aC
D:
	m.StepsLeft = b - 1
	Fn5326(m, bC)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4547(m, c0+32)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4547(m, c2+48)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto E
F:
	bE = 6
	goto G
H:
	bG = 6
	goto I
}
func Fn6220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, n, aa, j, k, ab, v, w, aR, ac, ad, ae, o, p, aS int32
	var af, ag, ah, q, r, K, ai, x, y, aj, aT, ak, al, am, z, A int32
	var an, B, s, ao, L, N, ap, e, O, aq, C, f, P, aU, D, ar int32
	var E, l, F, Q, as, at, au, d, av, g, R, aw, S, ax, aV, ay int32
	var az, aA, i, aB, aC, c, aD, aW, aX, aY, aZ, G, aE, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, aF, H, t, aG, aH, aI, T, a8, aJ, U, a9 int32
	var aK, V, W, aL, aM, aN, X, ba, aO, aP, I int32
	var J, Y, Z, u int64
	h = 0
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	aa = 1
	j = n - (l1<<(uint(aa)%32)|aa)*48
	m.G0 = j
	if l1 != 0 {
		goto i
	}
	E = h
j:
	if 0 <= l2 {
		goto k
	}
	F = E
l:
	Q = j - F<<5
	m.G0 = Q
	m.StepsLeft = b - 1
	as = Fn6240(m, j, Q, F, n+12)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto m
	}
	if l1 == 0 {
		goto f
	}
	at = l1 & 7
	au = 0
	if 8 <= uint32(l1) {
		goto n
	}
	aw = au
o:
	S = aw<<3 + l0 + 6
	ax = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aV)
	ay = ax - 1
	if ay != 0 {
		S = S + 8
		ax = ay
		goto p
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if az == 0 {
		goto q
	}
	aA = az
	i = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	aC = 1
	if uint32(aC) < uint32((aB-aC)&255) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(i+8))))
	switch aD {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7:
		goto t
	case 8:
		goto u
	default:
	}
	if aD == 64 {
		goto v
	}
t:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aZ = aY | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aZ)
a:
	aF = aA - 1
	if aF != 0 {
		aA = aF
		i = i + 32
		goto r
	}
q:
	if l1 == 0 {
		goto w
	}
	H = 0
	if l1 != 1 {
		goto x
	}
	aL = H
	aM = H
y:
	aN = l0 + aM<<3
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if X&8192 != 0 {
		goto z
	}
	aO = X
A:
	I = aL + base.B2i32(aO != 0)
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return I
c:
	I = -1
	goto b
m:
	if F != 0 {
		goto B
	}
	aP = 58
C:
	*(*int32)(unsafe.Add(a, _consts[71])) = aP
	goto c
D:
	*(*int32)(unsafe.Add(a, _consts[71])) = 52
	goto c
i:
	if l1 != 1 {
		goto E
	}
	ai = h
	x = h
	y = h
F:
	aj = l0 + ai<<3
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aT < 0 {
		z = x
		A = y
		goto d
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if ak == 0 {
		z = x
		A = y
		goto d
	}
	al = ak & 65023
	am = 0
	z = base.B2i32(al == am) | x
	A = base.B2i32(al != am) | y
d:
	an = 1
	if base.B2i32(A&an == 0)&(z&an) != 0 {
		goto D
	}
	B = l0
	s = 0
	ao = l1
	J = base.I64_extend_i32_u(l0)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L < 0 {
		D = s
		goto e
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(B+4))))
	ap = N & 1
	if ap != 0 {
		goto H
	}
	C = s
I:
	if N&2 != 0 {
		goto J
	}
	if base.B2i32(N&65023 == 0)|ap != 0 {
		D = C
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 52
	goto c
E:
	k = l0
	ab = h
	v = h
	w = h
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if aR < 0 {
		o = v
		p = w
		goto g
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if ac == 0 {
		o = v
		p = w
		goto g
	}
	ad = ac & 65023
	ae = 0
	o = base.B2i32(ad == ae) | v
	p = base.B2i32(ad != ae) | w
g:
	aS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aS < 0 {
		q = o
		r = p
		goto h
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k+12))))
	if af == 0 {
		q = o
		r = p
		goto h
	}
	ag = af & 65023
	ah = 0
	q = base.B2i32(ag == ah) | o
	r = base.B2i32(ag != ah) | p
h:
	K = ab + 2
	if l1&-2 != K {
		k = k + 16
		ab = K
		v = q
		w = r
		goto K
	}
	if l1&1 == 0 {
		z = q
		A = r
		goto d
	}
	ai = K
	x = q
	y = r
	goto F
L:
	E = D
	goto j
e:
	ar = ao - 1
	if ar != 0 {
		B = B + 8
		s = D
		ao = ar
		J = J + 8
		goto G
	}
	goto L
H:
	e = j + s*48
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+9)) = O
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = O
	C = s + aq
	goto I
J:
	f = j + C*48
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+9)) = P
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = P
	D = C + 1
	goto e
k:
	l = j + E*48
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l))) = u
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(l2) * 1000000
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = u
	F = E + 1
	goto l
n:
	d = l0
	av = au
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d+62))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+54))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+46))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+38))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+30))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+22))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(g)
	R = av + 8
	if l1&-8 != R {
		d = d - -64
		av = R
		goto M
	}
	if at == 0 {
		goto f
	}
	aw = R
	goto o
v:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	a7 = a6 | 8192
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a7)
	goto a
s:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if aB == 1 {
		goto N
	}
	a3 = G | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if a4&1 == 0 {
		goto a
	}
	a5 = G | 8194
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a5)
	goto a
u:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aX = aW | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aX)
	goto a
N:
	aE = 1
	a0 = G | aE
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if a1&aE == 0 {
		goto a
	}
	a2 = G | 8193
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a2)
	goto a
w:
	I = 0
	goto b
x:
	t = l0 + 14
	aG = H
	aH = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = t - 8
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if T&8192 != 0 {
		goto P
	}
	aJ = T
Q:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if U&8192 != 0 {
		goto R
	}
	aK = U
S:
	V = aG + base.B2i32(aJ != 0) + base.B2i32(aK != 0)
	W = aH + 2
	if l1&-2 != W {
		t = t + 16
		aG = V
		aH = W
		goto O
	}
	if l1&1 == 0 {
		I = V
		goto b
	}
	aL = V
	aM = W
	goto y
P:
	a8 = T & 65533
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(a8)
	aJ = 1
	goto Q
R:
	a9 = U & 65533
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(a9)
	aK = 1
	goto S
z:
	ba = X & 65533
	*(*uint16)(unsafe.Add(a, uint32(aN)+6)) = uint16(ba)
	aO = 1
	goto A
B:
	aP = as
	goto C
}
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, cM, aX, h, aY, q, aZ, ae, c, e, u, v, af, ag, ah, ai int32
	var a0, I, aj, cN, ak, a1, a2, cO, cP, a3, cQ, a4, a5, w, g, d int32
	var a6, a7, a8, cR, a9, cS, ba, cT, J, al, bb, bc, bd, j, cU, K int32
	var cV, L, cW, be, N, cX, am, r, bf, bg, bh, bi, an, bj, bk, bl int32
	var ao, bm, bn, cY, x, O, bo, bp, ap, y, aq, z, ar, bq, cZ, c0 int32
	var as, br, bs, bt, at, au, c1, c2, c3, bu, c4, c5, bv, bw, bx, k int32
	var c6, P, c7, Q, c8, by, R, c9, av, s, bz, bA, bB, bC, aw, bD int32
	var bE, bF, ax, bG, bH, da, A, S, bI, bJ, ay, B, az, C, aA, bK int32
	var db, dc, aB, bL, bM, bN, aC, aD, dd, de, df, bO, dg, bP, dh, bQ int32
	var bR, bS, di, bT, dj, bU, dk, bV, dl, bW, bX, bY, dm, bZ, dn, b0 int32
	var b1, b2, do, b3, dp, b4, b5, dq, i, l, n, p, dr, b6, T, aE int32
	var b7, ds, b8, b9, aF, ca, cb, cc, aG, cd, ce, aH, U, aI, D, cf int32
	var dt, E, aJ, du, cg, V, aK, ch, dv, ci, aL, cj, ck, cl, aM, W int32
	var cm, cn, co, aN, cp, X, cq, cr, cs, o, ct, dw, Y, dx, Z, dy int32
	var cu, aa, dz, aO, t, cv, cw, cx, cy, aP, cz, cA, cB, aQ, cC, cD int32
	var dA, F, ab, cE, cF, aR, G, aS, H, aT, cG, dB, dC, aU, cH, cI int32
	var cJ, aV, aW, dD, dE, dF, cK, dG, ac, dH, cL, f int32
	_ = cN
	ad = 0
	cM = m.G0
	aX = 16
	h = cM - aX
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = ad
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = ad
	aY = l2 + aX
	q = l2 + 8
	aZ = l2 + 24
	ae = l2 + 20
	c = l0
	e = l1
	u = ad
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if v != 0 {
		goto t
	}
	if u == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(ae))) = ac
	if u&2 != 0 {
		goto u
	}
	if 68 < ac {
		goto m
	}
	cL = ac + 100
v:
	*(*int32)(unsafe.Add(b, uint32(ae))) = cL
m:
	f = c
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return f
t:
	if v != 37 {
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	cN = base.B2i32(aj == 43)
	if aj == 43 {
		goto x
	}
	ak = e + 1
y:
	if aj == 43 {
		goto z
	}
	a1 = 1
A:
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(e+a1))))
	if uint32(a2-48) <= 9 {
		goto B
	}
	a4 = ak
	a5 = a2
	w = -1
C:
	g = a4 + 1
	d = 0
	switch a5&255 - 37 {
	case 0:
		goto D
	default:
		f = d
		goto b
	case 28, 60:
		cn = 131072
		co = aZ
		aN = 7
		goto n
	case 29, 61, 67:
		goto E
	case 30:
		goto F
	case 31:
		goto G
	case 35:
		goto H
	case 36:
		goto I
	case 40:
		goto J
	case 45:
		goto K
	case 46:
		i = l2
		l = 61
		n = d
		p = d
		goto c
	case 47:
		goto L
	case 48, 50:
		goto M
	case 51:
		goto N
	case 52:
		goto O
	case 62:
		goto P
	case 63, 64:
		goto Q
	case 69:
		goto R
	case 72:
		goto S
	case 73, 79:
		goto T
	case 75:
		goto U
	case 77:
		goto V
	case 82:
		goto W
	case 83:
		goto X
	case 84:
		goto Y
	}
w:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(v != 32)&base.B2i32(uint32(base.I32_extend8_s(v)-14) < 4294967291) == 0 {
		goto Z
	}
	if v != af&255 {
		goto aa
	}
	I = c + 1
k:
	c = I
	e = e + 1
	goto a
Z:
	if af&255 == 0 {
		I = c
		goto k
	}
	ag = c
	ah = af
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(ah&255 != 32)&base.B2i32(uint32(base.I32_extend8_s(ah)-14) < 4294967291) != 0 {
		I = ag
		goto k
	}
	ai = ag + 1
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if a0 != 0 {
		ag = ai
		ah = a0
		goto ab
	}
	I = ai
	goto k
aa:
	f = 0
	goto b
x:
	ak = e + 2
	goto y
z:
	a1 = 2
	goto A
B:
	m.StepsLeft = a - 1
	cO = Fn6376(m, ak, h, 10)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP == 0 {
		a3 = *(*int32)(unsafe.Add(b, uint32(h)))
		cQ = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
		a4 = a3
		a5 = cQ
		w = cO
		goto C
	}
d:
	m.StepsLeft = a
	return 0
n:
	cp = 1
	X = aN << (uint(cp) % 32)
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X <= 0 {
		f = d
		goto b
	}
	cq = *(*int32)(unsafe.Add(b, _consts[89]))
	if cq != 0 {
		goto ad
	}
	cr = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = cr
	cs = cr
ae:
	m.StepsLeft = a - 1
	o = Fn6302(m, X+(cn-cp), cs)
	b = m.M
	a = m.StepsLeft
	ct = X - 1
	if o&3 == 0 {
		t = o
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if dw == 0 {
		goto af
	}
	Y = o + 1
	if Y&3 == 0 {
		t = Y
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if dx == 0 {
		F = Y
		goto f
	}
	Z = o + 2
	if Z&3 == 0 {
		t = Z
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if dy == 0 {
		F = Z
		goto f
	}
	cu = 3
	aa = o + cu
	if aa&cu == 0 {
		t = aa
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if dz == 0 {
		F = aa
		goto f
	}
	aO = o + 4
	if aO&3 != 0 {
		F = aO
		goto f
	}
	t = aO
e:
	cv = t - 5
	cw = t - 4
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = 4
	cy = cv + cx
	aP = cw + cx
	cz = *(*int32)(unsafe.Add(b, uint32(aP)))
	cA = -2139062144
	if (16843008-cz|cz)&cA == cA {
		cv = cy
		cw = aP
		goto ag
	}
	cB = cy
	aQ = aP
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = 1
	cD = cB + cC
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if dA != 0 {
		cB = cD
		aQ = aQ + cC
		goto ah
	}
	F = cD
f:
	ab = F - o
ai:
	if ab == 0 {
		goto aj
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cE != 0 {
		goto ak
	}
	cJ = o
al:
	aV = cJ
	aW = 0
o:
	m.StepsLeft = a - 1
	dD = Fn6299(m, aW)
	b = m.M
	a = m.StepsLeft
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	m.StepsLeft = a - 1
	dF = Fn6299(m, dE)
	b = m.M
	a = m.StepsLeft
	cK = dD - dF
am:
	if cK != 0 {
		X = ct
		goto ac
	}
	dG = base.I32_rem_u_s(ct, aN)
	*(*int32)(unsafe.Add(b, uint32(co))) = dG
	c = c + ab
	e = g
	goto a
E:
	cn = 131086
	co = aY
	aN = 12
	goto n
l:
	cf = 1
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch dt - 43 {
	case 0:
		goto an
	default:
		E = c
		aJ = cf
	case 2:
		goto ao
	}
p:
	du = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	if 9 < uint32(du-48) {
		f = d
		goto b
	}
	cg = 0
	*(*int32)(unsafe.Add(b, uint32(D))) = cg
	if U <= cg {
		goto ap
	}
	V = E
	aK = 0
	ch = U
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dv = int32(*(*int8)(unsafe.Add(b, uint32(V))))
	ci = dv - 48
	if 9 < uint32(ci) {
		aM = V
		W = aK
		goto q
	}
	aL = ci + aK*10
	*(*int32)(unsafe.Add(b, uint32(D))) = aL
	cj = 1
	ck = V + cj
	cl = ch - cj
	if cl != 0 {
		V = ck
		aK = aL
		ch = cl
		goto aq
	}
	aM = ck
	W = aL
q:
	if aJ != 0 {
		goto ar
	}
	cm = 0 - W
as:
	*(*int32)(unsafe.Add(b, uint32(D))) = cm + aH
	c = aM
	e = g
	u = aI
	goto a
F:
	cd = 0
	if w < cd {
		goto at
	}
	ce = w
au:
	aH = cd
	U = ce
	aI = u | 2
	D = h + 8
	goto l
c:
	dr = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 9 < uint32(dr-48) {
		f = d
		goto b
	}
	b6 = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = b6
	T = c
	aE = b6
	b7 = 1
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ds = int32(*(*int8)(unsafe.Add(b, uint32(T))))
	b8 = ds - 48
	if uint32(b8) <= 9 {
		goto aw
	}
	cc = T
	aG = aE
ax:
	if uint32(l) <= uint32(aG-n) {
		goto ay
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = aG + p
	c = cc
	e = g
	goto a
Q:
	i = l2 + 12
	l = 31
	n = 1
	p = d
	goto c
D:
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dq == 37 {
		c = c + 1
		e = g
		goto a
	}
	f = d
	goto b
O:
	b4 = 0
	if w < b4 {
		goto az
	}
	b5 = w
aA:
	aH = -1900
	U = b5
	aI = b4
	D = ae
	goto l
Y:
	aH = 0
	U = 2
	aI = u | 1
	D = h + 4
	goto l
N:
	b0 = *(*int32)(unsafe.Add(b, _consts[89]))
	if b0 != 0 {
		goto aB
	}
	b1 = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = b1
	b2 = b1
aC:
	m.StepsLeft = a - 1
	do = Fn6302(m, 131114, b2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b3 = Fn6284(m, c, do, l2)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto d
	}
	if b3 != 0 {
		c = b3
		e = g
		goto a
	}
	f = d
	goto b
X:
	bW = *(*int32)(unsafe.Add(b, _consts[89]))
	if bW != 0 {
		goto aD
	}
	bX = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = bX
	bY = bX
aE:
	m.StepsLeft = a - 1
	dm = Fn6302(m, 131113, bY)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bZ = Fn6284(m, c, dm, l2)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto d
	}
	if bZ != 0 {
		c = bZ
		e = g
		goto a
	}
	f = d
	goto b
W:
	i = aZ
	l = 7
	n = d
	p = d
	goto c
M:
	i = h + 12
	l = 54
	n = d
	p = d
	goto c
L:
	m.StepsLeft = a - 1
	bV = Fn6284(m, c, 8532683, l2)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto d
	}
	if bV != 0 {
		c = bV
		e = g
		goto a
	}
	f = d
	goto b
K:
	m.StepsLeft = a - 1
	bU = Fn6284(m, c, 8536580, l2)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto d
	}
	if bU != 0 {
		c = bU
		e = g
		goto a
	}
	f = d
	goto b
V:
	bQ = *(*int32)(unsafe.Add(b, _consts[89]))
	if bQ != 0 {
		goto aF
	}
	bR = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = bR
	bS = bR
aG:
	m.StepsLeft = a - 1
	di = Fn6302(m, 131115, bS)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bT = Fn6284(m, c, di, l2)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	if bT != 0 {
		c = bT
		e = g
		goto a
	}
	f = d
	goto b
U:
	bb = *(*int32)(unsafe.Add(b, _consts[89]))
	if bb != 0 {
		goto aH
	}
	bc = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = bc
	bd = bc
aI:
	m.StepsLeft = a - 1
	j = Fn6302(m, 131110, bd)
	b = m.M
	a = m.StepsLeft
	if j&3 == 0 {
		r = j
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if cU == 0 {
		goto aJ
	}
	K = j + 1
	if K&3 == 0 {
		r = K
		goto g
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if cV == 0 {
		x = K
		goto h
	}
	L = j + 2
	if L&3 == 0 {
		r = L
		goto g
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cW == 0 {
		x = L
		goto h
	}
	be = 3
	N = j + be
	if N&be == 0 {
		r = N
		goto g
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cX == 0 {
		x = N
		goto h
	}
	am = j + 4
	if am&3 != 0 {
		x = am
		goto h
	}
	r = am
g:
	bf = r - 5
	bg = r - 4
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = 4
	bi = bf + bh
	an = bg + bh
	bj = *(*int32)(unsafe.Add(b, uint32(an)))
	bk = -2139062144
	if (16843008-bj|bj)&bk == bk {
		bf = bi
		bg = an
		goto aK
	}
	bl = bi
	ao = an
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = 1
	bn = bl + bm
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cY != 0 {
		bl = bn
		ao = ao + bm
		goto aL
	}
	x = bn
h:
	O = x - j
aM:
	if O == 0 {
		goto aN
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bo != 0 {
		goto aO
	}
	bt = j
aP:
	at = bt
	au = 0
r:
	m.StepsLeft = a - 1
	c1 = Fn6299(m, au)
	b = m.M
	a = m.StepsLeft
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	m.StepsLeft = a - 1
	c3 = Fn6299(m, c2)
	b = m.M
	a = m.StepsLeft
	bu = c1 - c3
aQ:
	if bu == 0 {
		goto aR
	}
	bv = *(*int32)(unsafe.Add(b, _consts[89]))
	if bv != 0 {
		goto aS
	}
	bw = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = bw
	bx = bw
aT:
	m.StepsLeft = a - 1
	k = Fn6302(m, 131111, bx)
	b = m.M
	a = m.StepsLeft
	if k&3 == 0 {
		s = k
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if c6 == 0 {
		goto aU
	}
	P = k + 1
	if P&3 == 0 {
		s = P
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if c7 == 0 {
		A = P
		goto j
	}
	Q = k + 2
	if Q&3 == 0 {
		s = Q
		goto i
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if c8 == 0 {
		A = Q
		goto j
	}
	by = 3
	R = k + by
	if R&by == 0 {
		s = R
		goto i
	}
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if c9 == 0 {
		A = R
		goto j
	}
	av = k + 4
	if av&3 != 0 {
		A = av
		goto j
	}
	s = av
i:
	bz = s - 5
	bA = s - 4
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = 4
	bC = bz + bB
	aw = bA + bB
	bD = *(*int32)(unsafe.Add(b, uint32(aw)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aw
		goto aV
	}
	bF = bC
	ax = aw
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = 1
	bH = bF + bG
	da = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if da != 0 {
		bF = bH
		ax = ax + bG
		goto aW
	}
	A = bH
j:
	S = A - k
aX:
	if S == 0 {
		goto aY
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bI != 0 {
		goto aZ
	}
	bN = k
a0:
	aC = bN
	aD = 0
s:
	m.StepsLeft = a - 1
	dd = Fn6299(m, aD)
	b = m.M
	a = m.StepsLeft
	de = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	m.StepsLeft = a - 1
	df = Fn6299(m, de)
	b = m.M
	a = m.StepsLeft
	bO = dd - df
a1:
	if bO != 0 {
		f = d
		goto b
	}
	dg = *(*int32)(unsafe.Add(b, uint32(q)))
	bP = 12
	dh = base.I32_rem_s(dg, bP)
	*(*int32)(unsafe.Add(b, uint32(q))) = dh + bP
	c = c + S
	e = g
	goto a
T:
	J = c
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if base.B2i32(al == 0)|base.B2i32(al != 32)&base.B2i32(uint32(base.I32_extend8_s(al)-14) < 4294967291) != 0 {
		c = J
		e = g
		goto a
	}
	J = J + 1
	goto a2
J:
	i = l2 + 4
	l = 60
	n = d
	p = d
	goto c
S:
	i = aY
	l = 12
	n = 1
	p = -1
	goto c
R:
	i = l2 + 28
	l = 366
	n = 1
	p = -1
	goto c
I:
	i = q
	l = 12
	n = 1
	p = d
	goto c
H:
	i = q
	l = 24
	n = d
	p = d
	goto c
G:
	m.StepsLeft = a - 1
	ba = Fn6284(m, c, 8394926, l2)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto d
	}
	if ba != 0 {
		c = ba
		e = g
		goto a
	}
	f = d
	goto b
P:
	a6 = *(*int32)(unsafe.Add(b, _consts[89]))
	if a6 != 0 {
		goto a3
	}
	a7 = 28076628
	*(*int32)(unsafe.Add(b, _consts[89])) = a7
	a8 = a7
a4:
	m.StepsLeft = a - 1
	cR = Fn6302(m, 131112, a8)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a9 = Fn6284(m, c, cR, l2)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto d
	}
	if a9 != 0 {
		c = a9
		e = g
		goto a
	}
	f = d
	goto b
a3:
	a8 = a6
	goto a4
aH:
	bd = bb
	goto aI
aJ:
	O = 0
	goto aM
aN:
	bu = 0
	goto aQ
aO:
	bp = 1
	ap = c + bp
	y = j
	aq = O - bp
	z = bo
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	bq = 0
	if base.B2i32(ar == bq)|base.B2i32(aq == bq) != 0 {
		at = y
		au = z
		goto r
	}
	if z != ar {
		goto a6
	}
a7:
	as = 1
	br = y + as
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bs != 0 {
		ap = ap + as
		y = br
		aq = aq - as
		z = bs
		goto a5
	}
	bt = br
	goto aP
a6:
	m.StepsLeft = a - 1
	cZ = Fn6299(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c0 = Fn6299(m, ar)
	b = m.M
	a = m.StepsLeft
	if cZ != c0 {
		at = y
		au = z
		goto r
	}
	goto a7
aR:
	c4 = *(*int32)(unsafe.Add(b, uint32(q)))
	c5 = base.I32_rem_s(c4, int32(12))
	*(*int32)(unsafe.Add(b, uint32(q))) = c5
	c = c + O
	e = g
	goto a
aS:
	bx = bv
	goto aT
aU:
	S = 0
	goto aX
aY:
	bO = 0
	goto a1
aZ:
	bJ = 1
	ay = c + bJ
	B = k
	az = S - bJ
	C = bI
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bK = 0
	if base.B2i32(aA == bK)|base.B2i32(az == bK) != 0 {
		aC = B
		aD = C
		goto s
	}
	if C != aA {
		goto a9
	}
ba:
	aB = 1
	bL = B + aB
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bM != 0 {
		ay = ay + aB
		B = bL
		az = az - aB
		C = bM
		goto a8
	}
	bN = bL
	goto a0
a9:
	m.StepsLeft = a - 1
	db = Fn6299(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dc = Fn6299(m, aA)
	b = m.M
	a = m.StepsLeft
	if db != dc {
		aC = B
		aD = C
		goto s
	}
	goto ba
aF:
	bS = bQ
	goto aG
aD:
	bY = bW
	goto aE
aB:
	b2 = b0
	goto aC
az:
	b5 = 4
	goto aA
aw:
	b9 = 10
	aF = b8 + aE*b9
	*(*int32)(unsafe.Add(b, uint32(i))) = aF
	ca = T + 1
	cb = b7 * b9
	if uint32(cb) <= uint32(l+n) {
		T = ca
		aE = aF
		b7 = cb
		goto av
	}
	cc = ca
	aG = aF
	goto ax
ay:
	f = 0
	goto b
at:
	ce = 2
	goto au
ao:
	E = c + 1
	aJ = 0
	goto p
an:
	E = c + 1
	aJ = cf
	goto p
ap:
	aM = E
	W = 0
	goto q
ar:
	cm = W
	goto as
ad:
	cs = cq
	goto ae
af:
	ab = 0
	goto ai
aj:
	cK = 0
	goto am
ak:
	cF = 1
	aR = c + cF
	G = o
	aS = ab - cF
	H = cE
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	cG = 0
	if base.B2i32(aT == cG)|base.B2i32(aS == cG) != 0 {
		aV = G
		aW = H
		goto o
	}
	if H != aT {
		goto bc
	}
bd:
	aU = 1
	cH = G + aU
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if cI != 0 {
		aR = aR + aU
		G = cH
		aS = aS - aU
		H = cI
		goto bb
	}
	cJ = cH
	goto al
bc:
	m.StepsLeft = a - 1
	dB = Fn6299(m, H)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dC = Fn6299(m, aT)
	b = m.M
	a = m.StepsLeft
	if dB != dC {
		aV = G
		aW = H
		goto o
	}
	goto bd
u:
	dH = *(*int32)(unsafe.Add(b, uint32(h)+8))
	cL = ac + dH*100 - 1900
	goto v
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a4, n, G, a5, a6, a7, a8, o, H, I, a9, ba, bb, bc, p int32
	var h, ak, J, bd, be, bf, bg, t, K, bh, bi, bj, bk, L, al, bl int32
	var am, bm, N, an, ao, O, bn, bo, bp, P, ap, aq, Q, R, S, ar int32
	var as, T, bq, br, bs, bt, at, U, V, W, X, bu, bv, bw, bx, u int32
	var Y, c, i, au, av, aw, ax, ay, Z, by, bz, bA, bB, v, az, aA int32
	var w, bC, aB, aa, bD, bE, bF, bG, x, aC, aD, aE, ab, bH, bI, bJ int32
	var bK, y, ac, z, bL, aF, aG, ad, bM, bN, bO, bP, q, aH, d, e int32
	var bQ, ae, bR, bS, bT, bU, aI, bV, aJ, r, bW int32
	var af, A, bX, ag, aK, bY, ah, ai, aL, aM, s, aN, aO, B, aP, aQ int64
	var aR, C, aS, D, aj, aT, aU, j, aV, k, aW, aX, E, aY, aZ, a0 int64
	var a1, a2, bZ, f, l, b0, a3, g int64
	F = 0
	af = 0
	a4 = m.G0
	n = a4 - 16
	m.G0 = n
	if base.B2i32(l1 == 1)|base.B2i32(36 < uint32(l1)) == F {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 28
	g = 0
c:
	m.G0 = n + 16
	m.StepsLeft = b
	return g
d:
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if 0 <= b0 {
		goto j
	}
k:
	if uint64(l) < uint64(l3) {
		goto g
	}
	if base.I32_wrap_i64(l3)&1|r == 0 {
		goto l
	}
	if uint64(l) <= uint64(l3) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 68
	g = l3
	goto c
a:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[219]))))
	if uint32(d) <= uint32(bQ) {
		r = h
		l = f
		goto d
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ae != bR {
		goto n
	}
	m.StepsLeft = b - 1
	bT = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	aI = bT
o:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[219]))))
	if uint32(bV) < uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 68
	if l3&1 == 0 {
		goto p
	}
	aJ = 0
q:
	r = aJ
	l = l3
	goto d
f:
	if c&(c-1) != 0 {
		goto r
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[219]))))
	if uint32(c) <= uint32(av) {
		d = c
		e = i
		f = af
		goto a
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c*23)>>5)&7)+uint32(_consts[220]))))
	ax = av
	ay = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Z != by {
		goto t
	}
	m.StepsLeft = b - 1
	bA = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	v = bA
u:
	az = ay << (uint(aw) % 32)
	aA = int32(int64(ax) | int64(az))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[219]))))
	bC = base.B2i32(uint32(c) <= uint32(w))
	if base.B2i32(bC == 0)&base.B2i32(uint32(az) < 134217728) != 0 {
		ax = w
		ay = aA
		goto s
	}
	B = base.I64_extend_i32_u(aA)
	if uint32(c) <= uint32(w) {
		d = c
		e = v
		f = B
		goto a
	}
	aP = base.I64_extend_i32_u(aw)
	aQ = int64(base.Ui64(int64(-1)) >> (uint(aP) % 64))
	if uint64(aQ) < uint64(B) {
		d = c
		e = v
		f = B
		goto a
	}
	aB = w
	aR = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa != bD {
		goto w
	}
	m.StepsLeft = b - 1
	bF = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	x = bF
x:
	C = aR<<(uint(aP)%64) | base.I64_extend_i32_u(aB)&255
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[219]))))
	if uint32(c) <= uint32(aC) {
		d = c
		e = x
		f = C
		goto a
	}
	if uint64(C) <= uint64(aQ) {
		aB = aC
		aR = C
		goto v
	}
	d = c
	e = x
	f = C
	goto a
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G != a5 {
		goto y
	}
	m.StepsLeft = b - 1
	a7 = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	o = a7
z:
	if uint32(o-9) < 5 {
		goto e
	}
	switch o - 32 {
	case 0:
		goto e
	default:
		p = o
		h = F
	case 11, 13:
		goto A
	}
h:
	ak = 0
	if base.B2i32(l1 != ak)&base.B2i32(l1 != 16)|base.B2i32(p != 48) == ak {
		goto B
	}
	if l1 != 0 {
		goto C
	}
	O = 10
D:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[219]))))
	if uint32(bn) < uint32(O) {
		Q = O
		R = p
		goto i
	}
	aK = 0
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aK <= bY {
		goto E
	}
F:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ah
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(bp - P)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(ap-P) <= ah) != 0 {
		goto G
	}
	aq = P + base.I32_wrap_i64(ah)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aq
	*(*int32)(unsafe.Add(a, _consts[71])) = 28
	g = aK
	goto c
A:
	if o == 45 {
		goto I
	}
	H = 0
J:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if I != a9 {
		goto K
	}
	m.StepsLeft = b - 1
	bb = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	p = bb
	h = H
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = a6
	goto z
b:
	m.StepsLeft = b
	return 0
I:
	H = -1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = ba
	h = H
	goto h
i:
	if Q != 10 {
		c = Q
		i = R
		goto f
	}
	S = R - 48
	if uint32(S) <= 9 {
		goto L
	}
	W = S
	ai = af
M:
	if 9 < uint32(W) {
		r = h
		l = ai
		goto d
	}
	aL = ai * 10
	aM = base.I64_extend_i32_u(W)
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if X != bu {
		goto O
	}
	m.StepsLeft = b - 1
	bw = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	u = bw
P:
	Y = u - 48
	s = aL + aM
	if base.B2i32(uint32(Y) <= 9)&base.B2i32(uint64(s) < 1844674407370955162) == 0 {
		goto Q
	}
	aN = s * 10
	aO = base.I64_extend_i32_u(Y)
	if uint64(aN) <= uint64(aO^-1) {
		aL = aN
		aM = aO
		goto N
	}
	d = 10
	e = u
	f = s
	goto a
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if J != bd {
		goto R
	}
	m.StepsLeft = b - 1
	bf = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	t = bf
S:
	if t&-33 == 88 {
		goto T
	}
	if l1 != 0 {
		Q = l1
		R = t
		goto i
	}
	c = 8
	i = t
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	t = be
	goto S
T:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if K != bh {
		goto U
	}
	m.StepsLeft = b - 1
	bj = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	L = bj
V:
	al = 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[219]))))
	if uint32(bl) < uint32(al) {
		c = al
		i = L
		goto f
	}
	A = 0
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if A <= bX {
		goto W
	}
	if l2 != 0 {
		g = A
		goto c
	}
X:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(bm - N)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(an-N) <= ag) != 0 {
		goto Y
	}
	ao = N + base.I32_wrap_i64(ag)
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao
	g = A
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = bi
	goto V
W:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am - 1
	if l2 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am - 2
	g = A
	goto c
Y:
	ao = an
	goto Z
C:
	O = l1
	goto D
E:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo - 1
	goto F
G:
	aq = ap
	goto H
L:
	ar = S
	as = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if T != bq {
		goto ab
	}
	m.StepsLeft = b - 1
	bs = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	at = bs
ac:
	U = as*10 + ar
	V = at - 48
	if base.B2i32(uint32(U) < 429496729)&base.B2i32(uint32(V) <= 9) != 0 {
		ar = V
		as = U
		goto aa
	}
	W = V
	ai = base.I64_extend_i32_u(U)
	goto M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	at = br
	goto ac
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	u = bv
	goto P
Q:
	if 9 < uint32(Y) {
		r = h
		l = s
		goto d
	}
	d = 10
	e = u
	f = s
	goto a
ad:
	aD = 0
	aE = au
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ab != bH {
		goto af
	}
	m.StepsLeft = b - 1
	bJ = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	y = bJ
ag:
	ac = aE + c*aD
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[219]))))
	bL = base.B2i32(uint32(c) <= uint32(z))
	if base.B2i32(bL == 0)&base.B2i32(uint32(ac) < 119304647) != 0 {
		aD = ac
		aE = z
		goto ae
	}
	aS = base.I64_extend_i32_u(ac)
	if uint32(c) <= uint32(z) {
		d = c
		e = y
		f = aS
		goto a
	}
	D = base.I64_extend_i32_u(c)
	aF = y
	aG = z
	aj = aS
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aj * D
	aU = base.I64_extend_i32_u(aG) & 255
	if uint64(aU^-1) < uint64(aT) {
		d = c
		e = aF
		f = aj
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ad != bM {
		goto ai
	}
	m.StepsLeft = b - 1
	bO = Fn6271(m, l0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	q = bO
aj:
	j = aT + aU
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[219]))))
	if uint32(c) <= uint32(aH) {
		d = c
		e = q
		f = j
		goto a
	}
	aV = 0
	k = 32
	aW = int64(uint64(j) >> (uint(k) % 64))
	aX = int64(uint64(D) >> (uint(k) % 64))
	E = 4294967295
	aY = j & E
	aZ = D & E
	a0 = aY * aZ
	a1 = int64(uint64(a0)>>(uint(k)%64)) + aY*aX
	a2 = aZ*aW + a1&E
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = D*aV + aV*j + aW*aX + int64(uint64(a1)>>(uint(k)%64)) + int64(uint64(a2)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0&E | a2<<(uint(k)%64)
	bZ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if bZ == 0 {
		aF = q
		aG = aH
		aj = j
		goto ah
	}
	d = c
	e = q
	f = j
	goto a
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[219]))))
	if uint32(au) < uint32(c) {
		goto ad
	}
	d = c
	e = i
	f = af
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	v = bz
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	x = bE
	goto x
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	y = bI
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	q = bN
	goto aj
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aI = bS
	goto o
p:
	aJ = h
	goto q
j:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bW - 1
	goto k
g:
	a3 = base.I64_extend_i32_s(r)
	g = l ^ a3 - a3
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[71])) = 68
	g = l3 - 1
	goto c
}
func Fn6417(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
