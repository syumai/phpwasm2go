package p81

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p75"
	"unsafe"
)

func Fn505(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, c, U, V, bj, bk, bl, x, W, bm, i, bn, bo, y, bp, o int32
	var bq, br, bs, bt, bu, t, bv, bw, bx, h, by, bz, bA, u, bB, X int32
	var aA, bC, aB, bD, Y, bE, aC, Z, bF, d, aD, bG, aa, aE, e, ab int32
	var z, bH, aF, A, ac, B, bI, aG, C, ad, D, bJ, ae, E, af, F int32
	var bK, aH, aI, j, k, v, aJ, bL, G, ag, bM, aK, aL, aM, aN, ah int32
	var aO, ai, p, q, H, aP, bN, aQ, aR, aS, aT, aj, bO, bP, aU, bQ int32
	var aV, aW, ak, bR, bS, bT, bU, al, bV, am, bW, aX, an, bX, f, aY int32
	var bY, g, I, bZ, aZ, J, ao, K, b0, a0, L, ap, N, b1, aq, O int32
	var ar, P, b2, a1, a2, l, n, w, a3, b3, Q, as, b4, a4, a5, a6 int32
	var a7, at, a8, au, r, s, R, a9, b5, ba, bb, bc, b6, b7, b8, b9 int32
	var ca, bd, cb, cc, av, aw, ax, cd, ce, cf, cg, be, ch, ci int32
	var cj, ck, S, cl, cm, cn, bf, T, ay, co, az, cp, cq, bg, bh int64
	_, _, _, _ = bT, cb, cf, ch
	bi = m.G0
	c = bi - 1072
	m.G0 = c
	U = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(V)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(V)+20))
	x = bk
	W = bl
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cf = Fn10155(m, ce, 8801840, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	be = -1
q:
	m.G0 = c + 1072
	m.StepsLeft = b
	return be
f:
	x = x + (bj<<1&8 ^ 24)
	W = W - 1
	goto o
j:
	m.StepsLeft = b - 1
	ch = Fn584(m, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto f
p:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bm == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if i == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bn = Fn694(m, i)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto f
	}
	y = 0
	bp = m.G0
	o = bp - 16
	m.G0 = o
	m.StepsLeft = b - 1
	bq = Fn581(m, i, 9103702, 28)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq < 0 {
		h = y
		goto g
	}
	m.StepsLeft = b - 1
	bs = Fn593(m, i, o+12, o)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs < 0 {
		h = y
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cj = *(*int64)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	t = Fn483(m, i, bu, 0, cj)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if t == 0 {
		h = y
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if bw != 42 {
		goto k
	}
	ck = *(*int64)(unsafe.Add(a, uint32(t)+32))
	if ck <= 0 {
		goto k
	}
	h = t
g:
	m.G0 = o + 16
	if h == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn11497(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.MemoryFill(m, U, int32(0), int32(65536))
	S = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if S < cl {
		goto s
	}
	m.StepsLeft = b - 1
	Fn481(m, h, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bd = 0
	m.StepsLeft = b - 1
	cb = Fn584(m, i, bd, 1)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc == 0 {
		be = bd
		goto q
	}
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn481(m, t, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	h = y
	goto g
l:
	aw = U + aa<<2
	ax = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(aE) {
		goto u
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+1054)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(c)+1052)) = uint16(T)
	m.StepsLeft = b - 1
	Fn11727(m, av+8, c+1052)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	S = S + 1
	goto r
s:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+40))
	u = *(*int32)(unsafe.Add(a, uint32(bA+base.I32_wrap_i64(S)<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if bB != 42 {
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(u)+32))
	if cm < 3 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bC != 58 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bD != 58 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bE != 42 {
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	if cn < 2 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(aC)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bF != 36 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if d == 0 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bf <= 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bG != 58 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	aa = base.I32_wrap_i64(T)
	ay = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	aE = base.I32_wrap_i64(ay)
	if base.B2i32(uint32(aE) < uint32(aa))|base.B2i32((T|ay)&4294950912 != 0) != 0 {
		goto b
	}
	e = base.I32_wrap_i64(bf)
	if 253 < uint32(e-1) {
		goto b
	}
	co = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	ab = base.I32_wrap_i64(co)
	if 65535 < uint32(ab) {
		goto b
	}
	z = 0
	if base.B2i32(d&3 == z)|base.B2i32(e == z) == z {
		goto v
	}
	j = d
	k = e
	v = base.B2i32(e != z)
h:
	if v == 0 {
		goto m
	}
	aJ = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aJ == bL)|base.B2i32(uint32(k) < 4) == aJ {
		goto w
	}
	aO = j
	ai = k
x:
	if ai == 0 {
		goto m
	}
	p = aO
	q = ai
d:
	H = p
	aP = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 0 == bN {
		goto z
	}
	aQ = 1
	aR = aP - aQ
	if aR != 0 {
		H = H + aQ
		aP = aR
		goto y
	}
m:
	aS = 0
A:
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aT = c + 16
	m.StepsLeft = b - 1
	aj = Fn9301(m, aT, 1024, 8419787, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 1023 < uint32(aj) {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	aU = Fn11430(m, bP, aT, aj)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto B
	}
	aV = 65535
	aW = base.I32_wrap_i64(T) & aV
	m.StepsLeft = b - 1
	ak = Fn504(m, l0, d, e, ab&aV, aW, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = ak
	m.StepsLeft = b - 1
	bT = Fn11473(m, bS, c+16, aj, c+1056)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	al = 12
	az = 3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int64)(unsafe.Add(a, uint32(u)+32))
	if cp <= az {
		av = ak
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)+40))
	am = *(*int32)(unsafe.Add(a, uint32(bV+al)))
	bW = *(*int32)(unsafe.Add(a, uint32(am)))
	if bW != 42 {
		goto c
	}
	cq = *(*int64)(unsafe.Add(a, uint32(am)+32))
	if cq < 2 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(am)+40))
	an = *(*int32)(unsafe.Add(a, uint32(aX)))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if bX != 36 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if f == 0 {
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if bg <= 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if bY != 58 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if bh&4294901760 != 0 {
		goto c
	}
	g = base.I32_wrap_i64(bg)
	if 253 < uint32(g-1) {
		goto c
	}
	I = 0
	if base.B2i32(f&3 == I)|base.B2i32(g == I) == I {
		goto D
	}
	l = f
	n = g
	w = base.B2i32(g != I)
i:
	if w == 0 {
		goto n
	}
	a3 = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a3 == b3)|base.B2i32(uint32(n) < 4) == a3 {
		goto E
	}
	a8 = l
	au = n
F:
	if au == 0 {
		goto n
	}
	r = a8
	s = au
e:
	R = r
	a9 = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 0 == b5 {
		goto H
	}
	ba = 1
	bb = a9 - ba
	if bb != 0 {
		R = R + ba
		a9 = bb
		goto G
	}
n:
	bc = 0
I:
	if bc != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	b6 = Fn504(m, l0, f, g, base.I32_wrap_i64(bh)&65535, aW, 1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn499(m, ak, b6)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
c:
	al = al + 4
	az = az + 1
	goto C
b:
	base.MemoryFill(m, U, int32(0), int32(65536))
	m.StepsLeft = b - 1
	Fn481(m, h, 1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
v:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bH == 0 {
		goto J
	}
	aF = 1
	A = e - aF
	ac = 0
	B = d + aF
	if base.B2i32(B&3 == ac)|base.B2i32(A == ac) != 0 {
		j = B
		k = A
		v = base.B2i32(A != ac)
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bI == 0 {
		p = B
		q = A
		goto d
	}
	aG = 2
	C = e - aG
	ad = 0
	D = d + aG
	if base.B2i32(D&3 == ad)|base.B2i32(C == ad) != 0 {
		j = D
		k = C
		v = base.B2i32(C != ad)
		goto h
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bJ == 0 {
		p = D
		q = C
		goto d
	}
	ae = 3
	E = e - ae
	af = 0
	F = d + ae
	if base.B2i32(F&ae == af)|base.B2i32(E == af) != 0 {
		j = F
		k = E
		v = base.B2i32(E != af)
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bK == 0 {
		p = F
		q = E
		goto d
	}
	aH = 4
	aI = e - aH
	j = d + aH
	k = aI
	v = base.B2i32(aI != 0)
	goto h
J:
	p = d
	q = e
	goto d
w:
	G = j
	ag = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = bM ^ 0
	aL = -2139062144
	if (16843008-aK|aK)&aL != aL {
		p = G
		q = ag
		goto d
	}
	aM = 4
	aN = G + aM
	ah = ag - aM
	if 3 < uint32(ah) {
		G = aN
		ag = ah
		goto K
	}
	aO = aN
	ai = ah
	goto x
z:
	aS = H
	goto A
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	av = bQ
	goto l
D:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bZ == 0 {
		goto L
	}
	aZ = 1
	J = g - aZ
	ao = 0
	K = f + aZ
	if base.B2i32(K&3 == ao)|base.B2i32(J == ao) != 0 {
		l = K
		n = J
		w = base.B2i32(J != ao)
		goto i
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b0 == 0 {
		r = K
		s = J
		goto e
	}
	a0 = 2
	L = g - a0
	ap = 0
	N = f + a0
	if base.B2i32(N&3 == ap)|base.B2i32(L == ap) != 0 {
		l = N
		n = L
		w = base.B2i32(L != ap)
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b1 == 0 {
		r = N
		s = L
		goto e
	}
	aq = 3
	O = g - aq
	ar = 0
	P = f + aq
	if base.B2i32(P&aq == ar)|base.B2i32(O == ar) != 0 {
		l = P
		n = O
		w = base.B2i32(O != ar)
		goto i
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if b2 == 0 {
		r = P
		s = O
		goto e
	}
	a1 = 4
	a2 = g - a1
	l = f + a1
	n = a2
	w = base.B2i32(a2 != 0)
	goto i
L:
	r = f
	s = g
	goto e
E:
	Q = l
	as = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a4 = b4 ^ 0
	a5 = -2139062144
	if (16843008-a4|a4)&a5 != a5 {
		r = Q
		s = as
		goto e
	}
	a6 = 4
	a7 = Q + a6
	at = as - a6
	if 3 < uint32(at) {
		Q = a7
		as = at
		goto M
	}
	a8 = a7
	au = at
	goto F
H:
	bc = R
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	aw = aw + 4
	ax = ax + 1
	goto t
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, c, J, k, r, K, i, s, L, N, t, O, e, f, P int32
	var u, Q, R, g, h, S, v, T, U, V, W, l, X, Y, Z, aa int32
	var ab, j, ac, n, ad, w, ae, af, x, ag, ah, y, z, A, ai, aj int32
	var ak, al, B, am, an, ao, ap, C, aq, ar, as, D, E, at, F, au int32
	var av, aw int32
	var o, G, ax, p, ay, az, q, H, aA int64
	_ = aj
	I = m.G0
	d = I - 48
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn482(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(k)+128)))
	if c == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 1 {
		goto i
	}
	switch i - 36 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 8:
		goto c
	case 6:
		goto k
	case 7:
		goto l
	case 9:
		goto m
	default:
	}
	if i != 58 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(q-2147483648) <= 18446744069414584319 {
		goto n
	}
	z = base.I32_wrap_i64(q)
	A = 4
o:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	aj = Fn11482(m, ai, d+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn481(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
d:
	m.G0 = d + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	if r != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9675(m, l1+81952, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
i:
	switch i - 36 {
	case 0:
		goto q
	case 1, 2, 3, 4, 5, 8:
		goto e
	case 6:
		goto r
	case 7:
		goto s
	case 9:
		goto t
	default:
	}
	if i != 58 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(o-2147483648) <= 18446744069414584319 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(o)
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
r:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 0 <= ax {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+166)))
	if U != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
q:
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if G < 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = base.I32_wrap_i64(G)
	m.StepsLeft = b - 1
	h = Fn9571(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = h + 16
	if g != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(T)
	goto a
s:
	if l2 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	m.StepsLeft = b - 1
	s = Fn12085(m, 0, 8763025, d+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if N&64 != 0 {
		goto z
	}
	t = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	goto a
z:
	t = 6
	goto A
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	f = Fn9571(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(Q)
	goto a
B:
	base.MemoryCopy(m, u, O, e)
	goto C
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
w:
	base.MemoryCopy(m, v, R, g)
	goto x
f:
	m.StepsLeft = b - 1
	V = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	l = 0
	p = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if p < ay {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if ac != 10 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if w&65280 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn12033(m, d+32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
E:
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(X+l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+166)))
	m.StepsLeft = b - 1
	Fn545(m, Y, aa, d+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	l = l + 4
	p = p + 1
	goto D
F:
	az = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	goto H
c:
	m.StepsLeft = b - 1
	Fn9675(m, l1+81952, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+166)))
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 0 <= aA {
		F = D
		goto g
	}
	E = 0
	if D == E {
		F = E
		goto g
	}
	m.StepsLeft = b - 1
	Fn9674(m, l1+81952)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
j:
	C = l1 + 81952
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if H < 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn9679(m, C, ar, base.I32_wrap_i64(H))
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
l:
	B = l1 + 81952
	if l2 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn9675(m, B, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
m:
	m.StepsLeft = b - 1
	Fn9675(m, l1+81952, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	x = Fn12085(m, 0, 8763025, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ah&64 != 0 {
		goto K
	}
	y = 262
L:
	z = x
	A = y
	goto o
K:
	y = 6
	goto L
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn9679(m, B, am, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
I:
	m.StepsLeft = b - 1
	Fn9674(m, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn545(m, c, F, l1+81952)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn580(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, n, e, o, p, q, c, r, s, t, h, i, f, u, j int32
	var v, w, k, x, y, z, d int32
	l = m.G0
	g = l - 4096
	m.G0 = g
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	m.StepsLeft = a - 1
	o = Fn579(m, l0, e+8)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.G0 = e + 16
	if o != 0 {
		goto d
	}
	c = 0
e:
	if c == 0 {
		d = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	s = Fn581(m, l0, c+16, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = h & 64
	f = -1
	if s < 0 {
		goto f
	}
	if i != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	y = Fn582(m, l0, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y - 1
b:
	m.G0 = g + 4096
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	c = q
	goto e
f:
	if i != 0 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	j = u - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		d = f
		goto b
	}
	if h&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	d = f
	goto b
g:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, e, k, l, f, c int32
	_ = k
	d = 0
	m.StepsLeft = a - 1
	g = Fn583(m, l0, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = -1
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn490(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == l2 {
		c = l2
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	k = Fn584(m, l0, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = -1
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = f
	c = f
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, e, l, n, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn585(m, l0, l1, 4095, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g < 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch i - 43 {
	case 0:
		goto d
	default:
		d = 0
	case 2:
		goto e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	d = 0
	goto c
b:
	m.StepsLeft = a
	return 0
e:
	e = 1
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn586(m, l0, l1+e, l-e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if j != 79 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if k != 75 {
		goto a
	}
	d = 1
	goto c
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, s, t, u, v, w, x, k, y, z, h, l, e, A, B int32
	var C, D, E, F, i, G, H, c, n, o, p, I, J, K, L, N int32
	var O, P, Q, R, S, d, q, T, U, r, V, W, X, f int32
	_, _, _, _ = u, C, T, W
	g = 0
	if l0 == g {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if s != -1 {
		goto g
	}
d:
	if l2 != 0 {
		f = -1
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	u = Fn10155(m, t, 8787611, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return f
g:
	*(*int32)(unsafe.Add(b, _consts[4])) = 0
	m.StepsLeft = a - 1
	w = Fn9433(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = g
		goto c
	}
	k = 8734977
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+128)))
	if y == 1 {
		d = k
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+77)))
	if z != 0 {
		d = k
		goto b
	}
	h = l0 + 56
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 0
	l = 8426748
	if l1 != 0 {
		d = l
		goto b
	}
	e = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if uint32(A) <= uint32(e) {
		d = l
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if B != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	F = *(*int32)(unsafe.Add(b, uint32(E<<2)+uint32(_consts[5])))
	m.StepsLeft = a - 1
	i = m.T0[F].(func(*base.Module, int32, int32) int32)(m, h, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	I = Fn587(m, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 0
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	L = Fn9433(m, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	O = Fn580(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 2
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if Q == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	R = Fn588(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto f
	}
	d = 8658895
b:
	q = 1
	m.StepsLeft = a - 1
	T = Fn584(m, l0, q, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = -1
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = r
	if l2 != 0 {
		f = r
		goto c
	}
	V = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	W = Fn10155(m, V, d, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	C = Fn584(m, l0, 1, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	n = 1000000
	o = base.I32_div_u_s(i, n)
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(o)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = (i - o*n) * 1000
	m.StepsLeft = a - 1
	p = Fn26077(m, c)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto n
	}
o:
	m.G0 = c + 16
	goto l
n:
	*(*int32)(unsafe.Add(b, _consts[4])) = p
	goto o
e:
	e = e + 1
	goto h
m:
	d = 8658928
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 3
	f = 0
	goto c
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, e, f, o, p, q, r, g, s, t int32
	var u, v, w, d int32
	_, _, _, _ = o, q, s, v
	h = m.G0
	c = h - 32
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn583(m, l0, 1, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		d = -1
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn598(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		d = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = n + 16
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a - 1
	q = Fn9301(m, l1, l2, 8814157, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 1
	m.StepsLeft = a - 1
	s = Fn584(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	v = Fn10155(m, u, l1, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	o = Fn9301(m, l1, l2, 8526015, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn588(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, j, k, l, n, o, p, q, r, s, e int32
	f = m.G0
	d = f - 4096
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn1402(m, l0, 8854201, 6)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	Fn1406(m, c, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1421(m, c)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn1421(m, c)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	o = Fn581(m, l0, j, k+(l-n))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn592(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn582(m, l0, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r - 1
c:
	m.G0 = d + 4096
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	e = -1
	goto c
}
func Fn657(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, W, X, Y, Z, o, aa, ab, ac, d, e, p, g, h, ad int32
	var ae, af, t, i, ag, u, v, ah, w, ai, aj, x, y, ak, z, al int32
	var am, A, B, an, q, ao, C, ap, aq, D, ar, E, as, j, at, au int32
	var av, aw, ax, F, k, ay, G, az, H, I, aA, J, aB, aC, K, L int32
	var aD, r, aE, aF, aG, aH, l, N, aI, O, aJ, aK, P, Q, aL, R int32
	var aM, aN, aO, S, aP, T, aQ, aR, n, aS, s, aT, U, aU, aV, f int32
	var aW int64
	_ = aG
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	Y = Fn11437(m, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d = 0
	e = ab
	p = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aO == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aP - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12032(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aS != 10 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	U = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if U&65280 != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn12033(m, c+16)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
s:
	f = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	f = -1
	goto b
n:
	g = e + 8
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == 0 {
		l = d
		goto e
	}
	if d != 0 {
		goto t
	}
	switch h - 6 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		F = h
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 10 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if G&65280 != 0 {
		r = k
		goto i
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aG = Fn11482(m, aF, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	l = 0
e:
	d = l
	e = e + (aa<<1&8 ^ 24)
	p = p - 1
	goto m
t:
	if h == 7 {
		goto y
	}
	t = h
z:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 10 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if u&65280 != 0 {
		q = i
		goto k
	}
l:
	C = 16
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn9667(m, c+C, d+C, ap, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&64 != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
k:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	goto l
A:
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if B&65280 == 0 {
		goto l
	}
	q = A
	goto k
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	w = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto f
	}
	if v&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aj == 0 {
		goto d
	}
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		f = x
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = x
	goto b
y:
	m.StepsLeft = b - 1
	ad = Fn657(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto C
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = af
	goto z
D:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
B:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	goto j
x:
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if L&65280 == 0 {
		goto j
	}
	r = K
	goto i
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if az == 0 {
		goto d
	}
	H = -1
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aA - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		f = H
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = H
	goto b
v:
	m.StepsLeft = b - 1
	av = Fn657(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto E
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = ax
	goto w
u:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		l = j
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	l = j
	goto e
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N&64 != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	O = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto g
	}
	if N&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aK == 0 {
		goto d
	}
	P = -1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		f = P
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = P
	goto b
F:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto g
p:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto s
q:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
	goto r
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, e, D, l, E, ae, r, af, ag, F, G, ah, s, t, H int32
	var I, J, ai, aj, i, ak, n, u, K, al, am, an, ao, v, ap, aq int32
	var L, ar, as, w, at, au, N, O, av, P, Q, g, f, h, aw, ax int32
	var R, x, ay, c, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, y, aO, aP, aQ, o, z, S, aR, aS, p, aT, aU, j int32
	var aV, aW, T, aX, U, aY, q, aZ, a0, a1, a2, k, a3, a4, V, a5 int32
	var W, a6, a7, a8, a9, ba, bb, bc, bd, be, X, Y, A, B, C, Z int32
	var aa, ab, ac, bf int32
	d = 0
	ad = m.G0
	e = ad - 16
	m.G0 = e
	D = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-7) <= 4294967289 {
		goto n
	}
	r = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto o
	}
	F = 1
	m.StepsLeft = b - 1
	G = Fn9628(m, r, F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if G == 0 {
		P = r
		Q = F
		goto p
	}
	s = G
q:
	if l == 1 {
		g = d
		f = d
		h = d
		goto b
	}
	t = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 6 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	i = aj
g:
	if uint32(l) < 3 {
		g = i
		f = d
		h = d
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak != 1 {
		goto s
	}
	n = 0
t:
	if l == 3 {
		g = i
		f = n
		h = d
		goto b
	}
	u = l0 + 96
	K = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if al == K {
		goto u
	}
	m.StepsLeft = b - 1
	an = Fn9635(m, u, e+12, 4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		X = u
		Y = K
		goto h
	}
v:
	if uint32(l) < 5 {
		g = i
		f = n
		h = d
		goto b
	}
	v = l0 + 112
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ap == 4 {
		goto w
	}
	L = 5
	m.StepsLeft = b - 1
	ar = Fn9635(m, v, e+8, L)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		X = v
		Y = L
		goto h
	}
x:
	if l != 6 {
		g = i
		f = n
		h = d
		goto b
	}
	w = l0 + 128
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if at == 6 {
		goto y
	}
	N = 6
	m.StepsLeft = b - 1
	O = Fn9628(m, w, N)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O != 0 {
		g = i
		f = n
		h = O
		goto b
	}
	P = w
	Q = N
p:
	A = P
	B = Q
	C = 4
i:
	Z = 9
	aa = A
	ab = C
	ac = B
z:
	m.StepsLeft = b - 1
	Fn9611(m, Z, ac, 0, ab, aa)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
n:
	E = 1
	m.StepsLeft = b - 1
	Fn9610(m, E, 6)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		Z = E
		aa = d
		ab = d
		ac = d
		goto z
	}
a:
	m.StepsLeft = b
	return
h:
	A = X
	B = Y
	C = 0
	goto i
b:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aw != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ag
	goto q
r:
	if H == 1 {
		i = d
		goto g
	}
	I = 2
	m.StepsLeft = b - 1
	J = Fn9628(m, t, I)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if J != 0 {
		i = J
		goto g
	}
	A = t
	B = I
	C = 5
	goto i
s:
	n = l0 + 80
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	goto v
w:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	g = i
	f = n
	h = au
	goto b
C:
	m.StepsLeft = b - 1
	c = Fn1402(m, x, 8848021, 4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn1410(m, c, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto D
	}
	if g == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aD == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1403(m, c, 8842750, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1405(m, c, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
j:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG < 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aH < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1403(m, c, 8852677, 5)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn1406(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn1406(m, c, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
k:
	if f == 0 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aN - 6 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	m.StepsLeft = b - 1
	a1 = Fn11866(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = a1
l:
	m.StepsLeft = b - 1
	Fn1403(m, c, 8853861, 3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1405(m, c, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if V&64 != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	W = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	if V&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
d:
	if l2 != 0 {
		goto H
	}
I:
	if l3 != 0 {
		goto J
	}
K:
	if h == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1403(m, c, 8909172, 5)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bb = Fn1410(m, c, h)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn592(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
A:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ax == 8 {
		goto L
	}
	R = 0
M:
	m.StepsLeft = b - 1
	x = Fn728(m, R, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if x != 0 {
		goto C
	}
	goto B
L:
	R = l0 + 16
	goto M
D:
	m.StepsLeft = b - 1
	Fn592(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
E:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aZ&64 != 0 {
		k = q
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
	k = q
	goto l
F:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	o = aP
	z = aQ
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if S != 6 {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aT&64 != 0 {
		j = p
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
	j = p
m:
	m.StepsLeft = b - 1
	Fn1403(m, c, 8853861, 3)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1405(m, c, j)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if T&64 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	U = aX - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto e
	}
	if T&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn9523(m, j)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	o = o + (aO<<1&8 ^ 24)
	z = z - 1
	goto N
O:
	if S == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aR = Fn11866(m, o)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = aR
	goto m
P:
	m.StepsLeft = b - 1
	Fn26296(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
G:
	m.StepsLeft = b - 1
	Fn26296(m, k)
	a = m.M
	b = m.StepsLeft
	goto d
H:
	m.StepsLeft = b - 1
	Fn1403(m, c, 8921715, 4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1403(m, c, 8929833, 5)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto K
f:
	m.StepsLeft = b - 1
	Fn746(m, l0, l1, x, c, 309)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ab, c, y, z, l, e, ac, ad, A, ae, f, af, g, ag, ah int32
	var d, ai, aj, h, ak, al, n, am, an, B, C, D, ao, ap, aq, E int32
	var ar, F, as, at, au, G, av, H, aw, ax, ay, o, I, az, J, aA int32
	var K, i, j, aB, L, aC, aD, aE, aF, N, aG, O, aH, aI, aJ, P int32
	var aK, Q, aL, aM, aN, aO, aP, k, p, R, S, aQ, T, aR, aS, aT int32
	var q, r, aU, s, t, u, U, V, W, v, X, w, Y, aV, aW, aX int32
	var Z, aY, aa, aZ, a0, a1 int32
	var a2, a3, a4 int64
	_, _ = ao, aD
	x = 0
	ab = m.G0
	c = ab - 96
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if y == x {
		goto e
	}
	z = 0
	l = y
	e = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ac <= e {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = ad + e<<4
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ae+e<<2)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if af == 1 {
		goto l
	}
	m.StepsLeft = b - 1
	h = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1398359371
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	n = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 42
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	B = n
m:
	C = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	m.StepsLeft = b - 1
	ao = Fn10203(m, A, c+32, c+16, D, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aq == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ar - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if au == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn12032(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ay == 7 {
		goto n
	}
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if az == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aA - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		goto h
	}
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = a1
	e = e + 1
	goto k
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	g = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 6003937404304837971
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	d = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 103079215104
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		aj = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(aj)
		a2 = *(*int64)(unsafe.Add(a, _consts[6]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = a2
		a3 = *(*int64)(unsafe.Add(a, _consts[7]))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = a3
		a4 = *(*int64)(unsafe.Add(a, _consts[8]))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = a4
		B = d
		goto m
	}
a:
	m.StepsLeft = b
	return
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
p:
	if base.B2i32(l1 != z)&base.B2i32(l2 != z) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	j = Fn9571(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	L = j + 16
	if i != 0 {
		goto q
	}
r:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(i+L))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 80
	m.StepsLeft = b - 1
	aD = Fn10204(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if aF == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aG - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn12032(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+89)))
	if aJ == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aK - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn12032(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	k = aO
	p = aP
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto t
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aX == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto c
	}
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if I != 0 {
		goto p
	}
	goto o
q:
	base.MemoryCopy(m, L, f+16, i)
	goto r
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if R == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if R != 6 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	T = Fn1096(m, l0, S+16, aQ, c+48)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	q = *(*int32)(unsafe.Add(a, uint32(aS+aT<<2)))
	if f == q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == aU {
		goto u
	}
v:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	Fn1102(m, Y+16, aV, A, T)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	k = k + (aN<<1&8 ^ 24)
	p = p - 1
	goto s
u:
	s = 0
	if r == s {
		w = s
		goto j
	}
	t = f + 16
	u = q + 16
	U = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if V == W {
		goto x
	}
	w = V - W
j:
	if w == 0 {
		goto b
	}
	goto v
x:
	v = 1
	X = U - v
	if X != 0 {
		t = t + v
		u = u + v
		U = X
		goto w
	}
	w = s
	goto j
}
func Fn1483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b5, n, s, aS, b6, o, b7, b8, aT, aU, b9, c, e, ca, aV int32
	var t, u, v, w, aW, cb, aX, aY, aZ, a0, x, y, z, A, cc, cd int32
	var a1, a2, B, ce, C, a3, a4, a5, D, E, F, G, cf, cg, a6, a7 int32
	var H, ch, I, a8, a9, J, K, L, N, ci, cj, ba, bb, O, ck, P int32
	var bc, p, bd, Q, R, S, T, cl, cm, be, bf, U, bg, bh, V, W int32
	var X, Y, cn, co, bi, bj, Z, cp, q, bk, bl, aa, ab, ac, ad, cq int32
	var cr, bm, bn, ae, cs, af, bo, bp, ag, ah, ai, aj, ct, cu, bq, br int32
	var ak, cv, al, bs, bt, am, an, ao, ap, cw, cx, bu, bv, aq, bw, bx int32
	var cy, by, r, bz, ar, as, at, au, cz, cA, bA, bB, av, bC, bD, cB int32
	var bE, bF, aw, ax, ay, az, cC, cD, bG, bH, aA, bI, bJ, cE, cF, i int32
	var bK, bL, aB, aC, aD, aE, cG, cH, bM, bN, aF, bO, aG, cI, cJ, bP int32
	var bQ, bR, aH, aI, aJ, aK, cK, cL, bS, bT, aL, cM, bU, cN, bV, bW int32
	var aM, aN, aO, aP, cO, cP, bX, bY, aQ, bZ, cQ, d, b0, j, cR, cS int32
	var b1, b2, k, aR, cT, l, cU, cV, cW, cX, f, cY, b3, cZ, b4, c0 int32
	var g int32
	h = 0
	b5 = m.G0
	n = b5 - 16
	m.G0 = n
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == h {
		goto B
	}
	o = l0 + 48
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b7 == 6 {
		goto C
	}
	aT = 1
	m.StepsLeft = b - 1
	aU = Fn9628(m, o, aT)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aU != 0 {
		c = aU
		goto g
	}
	t = 9
	u = o
	v = aT
	w = 4
h:
	aW = 0
	m.StepsLeft = b - 1
	Fn9611(m, t, v, aW, w, u)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = aW
c:
	m.G0 = n + 16
	m.StepsLeft = b
	return g
D:
	aX = l0 - -64
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 3 {
		goto E
	}
	C = aY
F:
	a3 = 4
	if C == a3 {
		goto G
	}
	I = C
H:
	if I == 5 {
		goto I
	}
	P = I
J:
	if P != 4 {
		q = P
		goto i
	}
	bc = 1
	p = c + 16
	bd = 8920990
	if p == bd {
		goto K
	}
	Q = p
	R = bd
	S = 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto M
	}
	T = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[9]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[9]))))
	if be == bf {
		Q = Q + T
		R = R + T
		S = S - T
		goto L
	}
	U = be - bf
j:
	if U == 0 {
		d = bc
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bg != 4 {
		q = bg
		goto i
	}
	bh = 8906550
	if p == bh {
		goto N
	}
	V = p
	W = bh
	X = 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto P
	}
	Y = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[9]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[9]))))
	if bi == bj {
		V = V + Y
		W = W + Y
		X = X - Y
		goto O
	}
	Z = bi - bj
k:
	if Z == 0 {
		d = bc
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = cp
i:
	if q == 7 {
		goto Q
	}
	af = q
R:
	if af == 6 {
		goto S
	}
	al = af
T:
	if al != 7 {
		i = al
		goto d
	}
	bs = c + 16
	bt = 8876290
	if bs == bt {
		goto U
	}
	am = bs
	an = bt
	ao = 7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto W
	}
	ap = 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[9]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[9]))))
	if bu == bv {
		am = am + ap
		an = an + ap
		ao = ao - ap
		goto V
	}
	aq = bu - bv
l:
	if aq == 0 {
		goto X
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != 7 {
		i = by
		goto d
	}
	r = c + 16
	bz = 8876306
	if r == bz {
		goto Y
	}
	ar = r
	as = bz
	at = 7
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		goto aa
	}
	au = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[9]))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[9]))))
	if bA == bB {
		ar = ar + au
		as = as + au
		at = at - au
		goto Z
	}
	av = bA - bB
m:
	if av == 0 {
		goto ab
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bE != 7 {
		i = bE
		goto d
	}
	bF = 8876298
	if r == bF {
		goto ac
	}
	aw = r
	ax = bF
	ay = 7
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		goto ae
	}
	az = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[9]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[9]))))
	if bG == bH {
		aw = aw + az
		ax = ax + az
		ay = ay - az
		goto ad
	}
	aA = bG - bH
n:
	if aA == 0 {
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = cF
d:
	if i == 6 {
		goto ag
	}
	bP = i
ah:
	if bP != 3 {
		goto o
	}
	bQ = c + 16
	bR = 8900723
	if bQ == bR {
		goto ai
	}
	aH = bQ
	aI = bR
	aJ = 3
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 0 {
		goto ak
	}
	aK = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[9]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[9]))))
	if bS == bT {
		aH = aH + aK
		aI = aI + aK
		aJ = aJ - aK
		goto aj
	}
	aL = bS - bT
p:
	if aL != 0 {
		goto o
	}
	if e <= 0 {
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cM != 6 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aX)))
	cN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if cN != 5 {
		goto e
	}
	bV = bU + 16
	bW = 8853507
	if bV == bW {
		goto al
	}
	aM = bV
	aN = bW
	aO = 5
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto an
	}
	aP = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[9]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[9]))))
	if bX == bY {
		aM = aM + aP
		aN = aN + aP
		aO = aO - aP
		goto am
	}
	aQ = bX - bY
q:
	if aQ == 0 {
		goto r
	}
e:
	d = 10
b:
	if e != 0 {
		goto ao
	}
	b0 = 0
ap:
	m.StepsLeft = b - 1
	j = Fn1402(m, l2, 8892422, 3)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1405(m, j, c)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	b1 = 0
	if b1 < e {
		goto aq
	}
	b2 = b1
ar:
	k = b0
	aR = b2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	g = j
	goto c
B:
	aS = 1
	m.StepsLeft = b - 1
	Fn9610(m, aS, -1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 == 0 {
		t = aS
		u = h
		v = h
		w = h
		goto h
	}
a:
	m.StepsLeft = b
	return 0
g:
	e = s - 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ca&8 == 0 {
		goto D
	}
	if e != 0 {
		goto au
	}
	aV = 1
av:
	t = 10
	u = o
	v = aV
	w = h
	goto h
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	c = b8
	goto g
au:
	aV = s
	goto av
s:
	d = 4
	goto b
E:
	aZ = c + 16
	a0 = 8854922
	if aZ == a0 {
		goto aw
	}
	x = aZ
	y = a0
	z = 3
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto ay
	}
	A = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[9]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[9]))))
	if a1 == a2 {
		x = x + A
		y = y + A
		z = z - A
		goto ax
	}
	B = a1 - a2
t:
	if B == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = ce
	goto F
aw:
	B = 0
	goto t
ay:
	B = 0
	goto t
G:
	a4 = c + 16
	a5 = 8847613
	if a4 == a5 {
		goto az
	}
	D = a4
	E = a5
	F = 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto aB
	}
	G = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[9]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[9]))))
	if a6 == a7 {
		D = D + G
		E = E + G
		F = F - G
		goto aA
	}
	H = a6 - a7
u:
	if H == 0 {
		d = a3
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = ch
	goto H
az:
	H = 0
	goto u
aB:
	H = 0
	goto u
I:
	a8 = c + 16
	a9 = 8864694
	if a8 == a9 {
		goto aC
	}
	J = a8
	K = a9
	L = 5
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto aE
	}
	N = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[9]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[9]))))
	if ba == bb {
		J = J + N
		K = K + N
		L = L - N
		goto aD
	}
	O = ba - bb
v:
	if O == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = ck
	goto J
aC:
	O = 0
	goto v
aE:
	O = 0
	goto v
K:
	U = 0
	goto j
M:
	U = 0
	goto j
N:
	Z = 0
	goto k
P:
	Z = 0
	goto k
w:
	d = 2
	goto b
Q:
	bk = c + 16
	bl = 8863786
	if bk == bl {
		goto aF
	}
	aa = bk
	ab = bl
	ac = 7
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aH
	}
	ad = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[9]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[9]))))
	if bm == bn {
		aa = aa + ad
		ab = ab + ad
		ac = ac - ad
		goto aG
	}
	ae = bm - bn
x:
	if ae == 0 {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = cs
	goto R
aF:
	ae = 0
	goto x
aH:
	ae = 0
	goto x
S:
	bo = c + 16
	bp = 8896485
	if bo == bp {
		goto aI
	}
	ag = bo
	ah = bp
	ai = 6
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto aK
	}
	aj = 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[9]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[9]))))
	if bq == br {
		ag = ag + aj
		ah = ah + aj
		ai = ai - aj
		goto aJ
	}
	ak = bq - br
y:
	if ak == 0 {
		goto w
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = cv
	goto T
aI:
	ak = 0
	goto y
aK:
	ak = 0
	goto y
r:
	d = 1
	goto b
U:
	aq = 0
	goto l
W:
	aq = 0
	goto l
X:
	bw = 0
	if bw < e {
		goto r
	}
	bx = 0
	m.StepsLeft = b - 1
	Fn9110(m, bx, 2, 8446324, bx)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = bw
	goto c
Y:
	av = 0
	goto m
aa:
	av = 0
	goto m
ab:
	bC = 0
	if bC < e {
		goto aL
	}
	bD = 0
	m.StepsLeft = b - 1
	Fn9110(m, bD, 2, 8446410, bD)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	g = bC
	goto c
aL:
	d = 3
	goto b
ac:
	aA = 0
	goto n
ae:
	aA = 0
	goto n
af:
	bI = 0
	if bI < e {
		goto aM
	}
	bJ = 0
	m.StepsLeft = b - 1
	Fn9110(m, bJ, 2, 8446367, bJ)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = bI
	goto c
aM:
	d = 9
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 16
	bZ = 0
	m.StepsLeft = b - 1
	Fn9110(m, bZ, 2, 9032133, n)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	g = bZ
	goto c
ag:
	bK = c + 16
	bL = 8882474
	if bK == bL {
		goto aN
	}
	aB = bK
	aC = bL
	aD = 6
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		goto aP
	}
	aE = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[9]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[9]))))
	if bM == bN {
		aB = aB + aE
		aC = aC + aE
		aD = aD - aE
		goto aO
	}
	aF = bM - bN
z:
	if aF == 0 {
		goto aQ
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = cJ
	goto ah
aN:
	aF = 0
	goto z
aP:
	aF = 0
	goto z
aQ:
	bO = 1
	if bO < e {
		d = bO
		goto b
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn9110(m, aG, 2, 8476696, aG)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	g = aG
	goto c
ai:
	aL = 0
	goto p
ak:
	aL = 0
	goto p
al:
	aQ = 0
	goto q
an:
	aQ = 0
	goto q
ao:
	b0 = aX
	goto ap
aq:
	b2 = e
	goto ar
at:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if cT == 6 {
		goto aR
	}
	m.StepsLeft = b - 1
	cW = Fn11866(m, k)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f = cW
A:
	m.StepsLeft = b - 1
	Fn1405(m, j, f)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b3&64 != 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b4 = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto f
	}
	if b3&128 != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn9523(m, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
f:
	k = k + 16
	aR = aR - 1
	goto as
aR:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cU&64 != 0 {
		f = l
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cV + 1
	f = l
	goto A
aS:
	m.StepsLeft = b - 1
	Fn26296(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, bf, r, aq, bg, ar, E, bh, bi, as, at, bj, au, F, bk, bl int32
	var av, aw, bm, ax, G, bn, bo, ay, az, bp, aA, H, aB, bq, br, bs int32
	var bt, aC, aD, bu, s, aE, bv, aF, bw, bx, aG, y, aH, by, bz, e int32
	var I, aI, g, h, c, f, bA, bB, p, aJ, aK, aL, z, aM, J, K int32
	var L, N, bC, bD, aN, aO, O, aP, bE, aQ, aR, P, Q, R, S, bF int32
	var bG, aS, aT, T, aU, bH, bI, U, aV, aW, V, W, X, Y, bJ, bK int32
	var aX, aY, Z, bL, bM, bN, bO, aa, aZ, a0, a1, ab, ac, ad, ae, bP int32
	var bQ, a2, a3, af, a4, bR, a5, a6, a7, a8, ag, ah, ai, aj, bS, bT int32
	var a9, ba, ak, bb, i, j, k, l, bc, al, A, t, am, d, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, B, an, b4, b5, bd, b6, b7, b8 int32
	var b9, ca, cb, cc, ao, ap, u, v, w, x, be, cd, C int32
	var n, ce, cf, o, D int64
	_ = bV
	q = 0
	bf = m.G0
	r = bf - 16
	m.G0 = r
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(aq-7) <= 4294967293 {
		goto p
	}
	E = l0 + 48
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bh == 6 {
		goto q
	}
	as = 1
	m.StepsLeft = a - 1
	at = Fn9628(m, E, as)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if at == 0 {
		ao = as
		ap = E
		goto d
	}
	au = at
r:
	F = l0 - -64
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bk == 6 {
		goto s
	}
	av = 2
	m.StepsLeft = a - 1
	aw = Fn9628(m, F, av)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aw == 0 {
		ao = av
		ap = F
		goto d
	}
	ax = aw
t:
	G = l0 + 80
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bn == 6 {
		goto u
	}
	ay = 3
	m.StepsLeft = a - 1
	az = Fn9628(m, G, ay)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if az == 0 {
		ao = ay
		ap = G
		goto d
	}
	aA = az
v:
	H = l0 + 96
	aB = 4
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if bq == aB {
		goto w
	}
	m.StepsLeft = a - 1
	bs = Fn9635(m, H, r+12, 4)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto f
	}
	u = aB
	v = H
	w = 9
	x = 0
c:
	be = 0
	m.StepsLeft = a - 1
	Fn9611(m, w, u, be, x, v)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	C = be
e:
	m.G0 = r + 16
	m.StepsLeft = a
	return C
p:
	m.StepsLeft = a - 1
	Fn9610(m, 5, 6)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg == 0 {
		ar = 0
		u = ar
		v = q
		w = 1
		x = ar
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	u = ao
	v = ap
	w = 9
	x = 4
	goto c
q:
	bi = *(*int32)(unsafe.Add(b, uint32(E)))
	au = bi
	goto r
s:
	bl = *(*int32)(unsafe.Add(b, uint32(F)))
	ax = bl
	goto t
u:
	bo = *(*int32)(unsafe.Add(b, uint32(G)))
	aA = bo
	goto v
f:
	aC = l0 + 112
	aD = 9
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if bu != 7 {
		goto x
	}
	s = *(*int32)(unsafe.Add(b, uint32(aC)))
	if aq != 5 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if bx == 0 {
		goto g
	}
	aG = 1
	al = aG
	A = -1
	t = q
	D = -1
	am = aG
h:
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, 8888084, 6)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bV = Fn1410(m, d, au)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1405(m, d, ax)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1405(m, d, aA)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	Fn1406(m, d, bZ)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	b2 = *(*int32)(unsafe.Add(b, uint32(s)+16))
	b3 = *(*int32)(unsafe.Add(b, uint32(s)+20))
	B = b2
	an = b3
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if an != 0 {
		goto A
	}
	bd = 0
	if base.B2i32(t == bd)|base.B2i32(D == -1) == bd {
		goto B
	}
C:
	if A != -1 {
		goto D
	}
E:
	if al == 0 {
		goto F
	}
i:
	if am != 0 {
		C = d
		goto e
	}
	m.StepsLeft = a - 1
	Fn1403(m, d, 8917893, 6)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	C = d
	goto e
w:
	br = *(*int32)(unsafe.Add(b, uint32(H)))
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = br
	goto f
x:
	u = 5
	v = aC
	w = aD
	x = 6
	goto c
g:
	C = 0
	goto e
G:
	y = *(*int32)(unsafe.Add(b, uint32(aE)))
	if y == 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(b, uint32(y)+20))
	bz = *(*int32)(unsafe.Add(b, uint32(y)+16))
	e = bz
	I = by
	aI = 0
	g = -1
	h = q
	c = q
	f = q
	n = -1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I != 0 {
		goto J
	}
	bc = 0
	al = base.B2i32(f == bc)
	A = g
	t = h
	D = n
	am = base.B2i32(c == bc)
	goto h
y:
	aE = l0 + 128
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if bv != 7 {
		goto K
	}
	bw = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if bw != 0 {
		goto G
	}
	goto g
K:
	aF = 6
	u = aF
	v = aE
	w = aD
	x = aF
	goto c
H:
	aH = 1
	al = aH
	A = -1
	t = q
	D = -1
	am = aH
	goto h
J:
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if bA&4 != 0 {
		goto L
	}
	bB = *(*int32)(unsafe.Add(b, uint32(e)+20))
	p = bB
	aJ = e + 24
M:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if aK == 0 {
		i = g
		j = h
		k = c
		l = f
		o = n
		goto b
	}
	if p != 0 {
		goto N
	}
	if aK != 6 {
		i = g
		j = h
		k = c
		l = f
		o = n
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(e)))
	aZ = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	if aZ == 5 {
		goto O
	}
	a5 = aa
	a6 = aZ
P:
	if a6 != 6 {
		i = g
		j = h
		k = c
		l = f
		o = n
		goto b
	}
	a7 = a5 + 16
	a8 = 8917893
	if a7 == a8 {
		goto Q
	}
	ag = a7
	ah = a8
	ai = 6
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ai == 0 {
		goto S
	}
	aj = 1
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(bT)+uint32(_consts[9]))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(bS)+uint32(_consts[9]))))
	if a9 == ba {
		ag = ag + aj
		ah = ah + aj
		ai = ai - aj
		goto R
	}
	ak = a9 - ba
j:
	if ak != 0 {
		goto T
	}
	bb = 1
U:
	i = g
	j = h
	k = bb
	l = f
	o = n
b:
	e = aJ
	I = I - 1
	aI = p
	g = i
	h = j
	c = k
	f = l
	n = o
	goto I
L:
	p = aI
	aJ = e + 16
	goto M
N:
	aL = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if aL != 4 {
		U = aL
		goto k
	}
	z = p + 16
	aM = 8910625
	if z == aM {
		goto V
	}
	J = z
	K = aM
	L = 4
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == 0 {
		goto X
	}
	N = 1
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+uint32(_consts[9]))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(bC)+uint32(_consts[9]))))
	if aN == aO {
		J = J + N
		K = K + N
		L = L - N
		goto W
	}
	O = aN - aO
l:
	if O == 0 {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if aQ != 4 {
		U = aQ
		goto k
	}
	aR = 8912324
	if z == aR {
		goto Z
	}
	P = z
	Q = aR
	R = 4
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R == 0 {
		goto ab
	}
	S = 1
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(bG)+uint32(_consts[9]))))
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(bF)+uint32(_consts[9]))))
	if aS == aT {
		P = P + S
		Q = Q + S
		R = R - S
		goto aa
	}
	T = aS - aT
m:
	if T == 0 {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(b, uint32(p)+12))
	U = bI
k:
	if U != 10 {
		i = g
		j = h
		k = c
		l = f
		o = n
		goto b
	}
	aV = p + 16
	aW = 8849249
	if aV == aW {
		goto ad
	}
	V = aV
	W = aW
	X = 10
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X == 0 {
		goto af
	}
	Y = 1
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(bK)+uint32(_consts[9]))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(bJ)+uint32(_consts[9]))))
	if aX == aY {
		V = V + Y
		W = W + Y
		X = X - Y
		goto ae
	}
	Z = aX - aY
n:
	if Z != 0 {
		i = g
		j = h
		k = c
		l = f
		o = n
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if bL == 4 {
		goto ag
	}
	m.StepsLeft = a - 1
	bN = Fn11853(m, e, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	i = bN
	j = h
	k = c
	l = f
	o = n
	goto b
V:
	O = 0
	goto l
X:
	O = 0
	goto l
Y:
	aP = 8910625
	m.StepsLeft = a - 1
	ce = Fn1589(m, aP, e)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = g
	j = aP
	k = c
	l = f
	o = ce
	goto b
Z:
	T = 0
	goto m
ab:
	T = 0
	goto m
ac:
	aU = 8912324
	m.StepsLeft = a - 1
	cf = Fn1589(m, aU, e)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	i = g
	j = aU
	k = c
	l = f
	o = cf
	goto b
ad:
	Z = 0
	goto n
af:
	Z = 0
	goto n
ag:
	bM = *(*int32)(unsafe.Add(b, uint32(e)))
	i = bM
	j = h
	k = c
	l = f
	o = n
	goto b
O:
	a0 = aa + 16
	a1 = 8914893
	if a0 == a1 {
		goto ah
	}
	ab = a0
	ac = a1
	ad = 5
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad == 0 {
		goto aj
	}
	ae = 1
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(bQ)+uint32(_consts[9]))))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(bP)+uint32(_consts[9]))))
	if a2 == a3 {
		ab = ab + ae
		ac = ac + ae
		ad = ad - ae
		goto ai
	}
	af = a2 - a3
o:
	if af == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(e)))
	bR = *(*int32)(unsafe.Add(b, uint32(a4)+12))
	a5 = a4
	a6 = bR
	goto P
ah:
	af = 0
	goto o
aj:
	af = 0
	goto o
ak:
	i = g
	j = h
	k = c
	l = 1
	o = n
	goto b
Q:
	ak = 0
	goto j
S:
	ak = 0
	goto j
T:
	bb = c
	goto U
A:
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(B+8))))
	if b4 != 0 {
		goto al
	}
am:
	B = B + (b1<<1&8 ^ 24)
	an = an - 1
	goto z
al:
	m.StepsLeft = a - 1
	Fn1414(m, d, B)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto am
B:
	m.StepsLeft = a - 1
	b6 = Fn26283(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1403(m, d, t, b6)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1411(m, d, D)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = a - 1
	Fn1403(m, d, 8849249, 10)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1406(m, d, A)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = a - 1
	Fn1403(m, d, 8914893, 5)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aG, c, l, d, x, aH, Y, y, n, z, i, o, A, Z, p int32
	var B, aa, ab, ac, ad, C, ae, D, g, q, aI, E, af, aJ, aK, F int32
	var j, ag, k, r, ah, ai, G, aL, aM, H, I, J, aN, K, aO, aP int32
	var aj, e, L, ak, al, am, an, N, ao, ap, O, P, s, aq, t, Q int32
	var ar, aQ, as, aR, f, h, at, au, R, av, aw, ax, ay, S, u, az int32
	var v, T, aA, aB, aC, U, aD, aE, aS, V int32
	var aF, aT, aU, w, aV, aW, W, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc int64
	X = 0
	aF = 0
	aG = m.G0
	c = aG - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	l = X
	d = X
	x = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == l {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if aH != 0 {
		goto e
	}
	Y = d
f:
	l = l + 1
	d = Y
	x = x + 4
	goto d
g:
	y = 4
	n = y
	z = l2 - 1
	i = y
	o = y
	A = 5
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto i
	}
	if uint32(d) <= 1 {
		goto j
	}
	if l1 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1733(m, l0, l1, 15, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.G0
	g = D + -64
	w = 0
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = w
	q = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 != q {
		goto n
	}
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(F)
	j = F
	ag = F
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 30 {
		goto p
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(D+-32+j))))
	aj = (ag + aP) << 1
	*(*uint16)(unsafe.Add(a, uint32(j+(g|2)))) = uint16(aj)
	j = j + 2
	ag = aj
	goto o
b:
	goto g
e:
	if uint32(d) <= 3 {
		goto q
	}
	if d != 4 {
		goto b
	}
r:
	Y = d + 1
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c+d<<2))) = l
	goto r
i:
	Z = 1
	n = n + Z
	z = int32(uint32(z) >> (uint(Z) % 32))
	i = i + 2
	o = o + 3
	A = A + 4
	goto h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(l6)))
	B = p + 4
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	aa = 3
	ab = l7 + int32(uint32(p)>>(uint(aa)%32))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(ab))) = aT | int64(1)<<(uint(base.I64_extend_i32_u(p&ac))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = p + n
	ad = l7 + int32(uint32(B)>>(uint(aa)%32))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(ad))))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = aU | base.I64_extend_i32_u(C)<<(uint(base.I64_extend_i32_u(B&ac))%64)
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(C+l4))) = uint8(ae)
	*(*uint16)(unsafe.Add(a, uint32(l5+C<<1))) = uint16(ae)
	goto a
k:
	base.MemoryFill(m, l4, int32(0), l1)
	goto l
s:
	if uint32(d) <= 4 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1671(m, l4, l1, l3, l6, l7)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4+q))))
	E = 1
	af = D + -32 + aI<<(uint(E)%32)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aK = aJ + E
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(aK)
	q = q + E
	goto m
p:
	k = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == k {
		goto s
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4+k))))
	if r != 0 {
		goto v
	}
w:
	k = k + 1
	goto u
v:
	ah = 1
	ai = g + r<<(uint(ah)%32)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aL = G + ah
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(G&15<<2)+uint32(_consts[10])))
	H = G
	I = 4
	J = aM
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(I) < uint32(r)) {
		aO = int32(uint32(J) >> (uint((0-r)&3) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l5+k<<1))) = uint16(aO)
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>2)&60)+uint32(_consts[10])))
	K = 4
	H = int32(uint32(H)>>(uint(K)%32)) & 4095
	I = I + K
	J = aN | J<<(uint(K)%32)
	goto x
t:
	e = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = e + 2
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	ak = 3
	al = l7 + int32(uint32(e)>>(uint(ak)%32))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	am = 7
	*(*int64)(unsafe.Add(a, uint32(al))) = aV | int64(1)<<(uint(base.I64_extend_i32_u(e&am))%64)
	an = 4
	N = e + an
	*(*int32)(unsafe.Add(a, uint32(l6))) = N
	ao = l7 + int32(uint32(L)>>(uint(ak)%32))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = d - 1
	*(*int64)(unsafe.Add(a, uint32(ao))) = aW | base.I64_extend_i32_u(ap)<<(uint(base.I64_extend_i32_u(L&am))%64)
	O = c | an
	P = ap
	s = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != d {
		goto z
	}
	f = n + e
	h = l7 + int32(uint32(N)>>3)
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	W = base.I64_extend_i32_u(at) << (uint(base.I64_extend_i32_u(N&7)) % 64)
	switch d - 2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(h))) = W | a5
	S = e + i
	*(*int32)(unsafe.Add(a, uint32(l6))) = S
	u = 3
	az = l7 + int32(uint32(f)>>(uint(u)%32))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(az))))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	v = 7
	*(*int64)(unsafe.Add(a, uint32(az))) = a6 | a7<<(uint(base.I64_extend_i32_u(f&v))%64)
	T = e + o
	*(*int32)(unsafe.Add(a, uint32(l6))) = T
	aA = l7 + int32(uint32(S)>>(uint(u)%32))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = a8 | a9<<(uint(base.I64_extend_i32_u(S&v))%64)
	aB = e + A
	aC = 1
	U = aB - aC
	*(*int32)(unsafe.Add(a, uint32(l6))) = U
	aD = l7 + int32(uint32(T)>>(uint(u)%32))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = ba | bb<<(uint(base.I64_extend_i32_u(T&v))%64)
	aE = l7 + int32(uint32(U)>>(uint(u)%32))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(at+l4))))
	*(*int64)(unsafe.Add(a, uint32(aE))) = bc | base.I64_extend_i32_u(base.B2i32(aS == aC))<<(uint(base.I64_extend_i32_u(U&v))%64)
	V = aB
c:
	*(*int32)(unsafe.Add(a, uint32(l6))) = V
	goto a
C:
	O = O + 4
	P = P - 1
	s = s + 1
	goto y
z:
	aq = c + s<<2
	t = O
	Q = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4+ar))))
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l4+as))))
	if uint32(aQ) < uint32(aR) {
		goto E
	}
F:
	t = t + 4
	Q = Q - 1
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	goto F
B:
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(h))) = W | a0
	R = e + i
	*(*int32)(unsafe.Add(a, uint32(l6))) = R
	av = 3
	aw = l7 + int32(uint32(f)>>(uint(av)%32))
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(aw))) = a1 | a2<<(uint(base.I64_extend_i32_u(f&ax))%64)
	ay = l7 + int32(uint32(R)>>(uint(av)%32))
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(ay))))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = a3 | a4<<(uint(base.I64_extend_i32_u(R&ax))%64)
	V = e + o
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(h))) = W | aX
	au = l7 + int32(uint32(f)>>3)
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	*(*int64)(unsafe.Add(a, uint32(au))) = aY | aZ<<(uint(base.I64_extend_i32_u(f&7))%64)
	V = e + i
	goto c
}
func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, af, j, aM, ag, aN, ah, e, ai, aj, E, F, aO, ak int32
	var aP, al, aQ, k, aR, aS, aT, G, l, n, o, am, H, c, p, aU int32
	var I, an, aV, aW, J, f, ao, g, q, ap, aq, K, aX, aY, L, N int32
	var O, aZ, P, a0, a1, ar, as, Q, d, r, a2, R, at, a3, a4, S int32
	var h, au, i, s, av, aw, T, a5, a6, U, V, W, a7, X, a8, a9 int32
	var ax, ay, Y, t, Z, aa, ba, bb, bc, ab, u, ac, az, aA, v, bd int32
	var w, aB, aC, aD, aE, be, aF, aG, aH, bf, x, y, ad, aI, bg, aJ int32
	var aK, ae, aL int32
	var bh, bi, bj, bk, bl, bm, bn, bo, z, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, A, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	B = 0
	base.MemoryFill(m, l0, B, int32(1024))
	C = l0 + 1792
	base.MemoryFill(m, C, B, int32(896))
	D = l0 + 2432
	af = l0 + 2304
	j = B
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l2 != j {
			aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
			ag = l0 + aM<<2
			aN = *(*int32)(unsafe.Add(a, uint32(ag)))
			ah = 1
			*(*int32)(unsafe.Add(a, uint32(ag))) = aN + ah
			j = j + ah
			continue
		}
		break
		break
	}
	e = l0 + 2688
	ai = l0 + 1024
	aj = l0 + 1280
	m.StepsLeft = b - 1
	Fn1672(m, e, l0, l2, 8, ai, aj, l5, l6)
	a = m.M
	b = m.StepsLeft
	E = l3
	F = l4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if F != 0 {
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
			ak = C + aO<<2
			aP = *(*int32)(unsafe.Add(a, uint32(ak)))
			al = 1
			*(*int32)(unsafe.Add(a, uint32(ak))) = aP + al
			E = E + 4
			F = F - al
			continue
		}
		break
		break
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+1796))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = aQ + k
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+1800))
	*(*int32)(unsafe.Add(a, uint32(l0)+1800)) = aR + k
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+2048))
	*(*int32)(unsafe.Add(a, uint32(l0)+2048)) = aS + k
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = aT + k
	G = 0
	l = l0 + 6792
	base.MemoryFill(m, l, G, int32(704))
	n = 64
	m.StepsLeft = b - 1
	Fn1733(m, C, n, 15, e, af)
	a = m.M
	b = m.StepsLeft
	o = l0 + 2368
	m.StepsLeft = b - 1
	Fn1733(m, l0+2048, n, 14, e, o)
	a = m.M
	b = m.StepsLeft
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+2344))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+2336))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+2304))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+2352))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+2312))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+2360))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+2320))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bo
	am = l0 + 7496
	H = m.G0
	c = H + -64
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	p = G
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n != p {
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
			I = 1
			an = H + -32 + aU<<(uint(I)%32)
			aV = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
			aW = aV + I
			*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(aW)
			p = p + I
			continue
		}
		break
		break
	}
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(J)
	f = J
	ao = J
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 30 {
			break
		}
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(H+-32+f))))
		ar = (ao + a1) << 1
		*(*uint16)(unsafe.Add(a, uint32(f+(c|2)))) = uint16(ar)
		f = f + 2
		ao = ar
		continue
		break
	}
	g = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n != g {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
			if q != 0 {
				ap = 1
				aq = c + q<<(uint(ap)%32)
				K = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
				aX = K + ap
				*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(aX)
				aY = *(*int32)(unsafe.Add(a, uint32(K&15<<2)+uint32(_consts[10])))
				L = K
				N = 4
				O = aY
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if uint32(N) < uint32(q) {
						aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>2)&60)+uint32(_consts[10])))
						P = 4
						L = int32(uint32(L)>>(uint(P)%32)) & 4095
						N = N + P
						O = aZ | O<<(uint(P)%32)
						continue
					}
					break
					break
				}
				a0 = int32(uint32(O) >> (uint((0-q)&3) % 32))
				*(*uint16)(unsafe.Add(a, uint32(am+g<<1))) = uint16(a0)
			} else {
			}
			g = g + 1
			continue
		}
		break
		break
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(D))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2456)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2472)) = bu
	base.MemoryCopy(m, l0+2480, am, int32(48))
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l0)+2552)) = by
	as = 64
	Q = m.G0
	d = Q + -64
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	r = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if as != r {
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+r))))
			R = 1
			at = Q + -32 + a2<<(uint(R)%32)
			a3 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
			a4 = a3 + R
			*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(a4)
			r = r + R
			continue
		}
		break
		break
	}
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(S)
	h = S
	au = S
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 30 {
			break
		}
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+-32+h))))
		ax = (au + a9) << 1
		*(*uint16)(unsafe.Add(a, uint32(h+(d|2)))) = uint16(ax)
		h = h + 2
		au = ax
		continue
		break
	}
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if as != i {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(o+i))))
			if s != 0 {
				av = 1
				aw = d + s<<(uint(av)%32)
				T = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
				a5 = T + av
				*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(a5)
				a6 = *(*int32)(unsafe.Add(a, uint32(T&15<<2)+uint32(_consts[10])))
				U = T
				V = 4
				W = a6
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if uint32(V) < uint32(s) {
						a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>2)&60)+uint32(_consts[10])))
						X = 4
						U = int32(uint32(U)>>(uint(X)%32)) & 4095
						V = V + X
						W = a7 | W<<(uint(X)%32)
						continue
					}
					break
					break
				}
				a8 = int32(uint32(W) >> (uint((0-s)&3) % 32))
				*(*uint16)(unsafe.Add(a, uint32(l0+2560+i<<1))) = uint16(a8)
			} else {
			}
			i = i + 1
			continue
		}
		break
		break
	}
	ay = 0
	base.MemoryFill(m, l0+6800, ay, int32(56))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+2336))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+2344))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+2352))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+2360))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = bD
	Y = G
	t = ay
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if t != 8 {
			Z = l0 + Y
			aa = l0 + t
			ba = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2304))))
			*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[30]))) = uint8(ba)
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2312))))
			*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[33]))) = uint8(bb)
			bc = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2320))))
			*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[34]))) = uint8(bc)
			Y = Y + 8
			t = t + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	Fn1671(m, l, 704, e, l5, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1671(m, o, 64, e, l5, l6)
	a = m.M
	b = m.StepsLeft
	ab = l1
	u = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l4 != u {
			ac = *(*int32)(unsafe.Add(a, uint32(l5)))
			az = 2
			aA = *(*int32)(unsafe.Add(a, uint32(l3+u<<(uint(az)%32))))
			v = aA & 255
			bd = int32(*(*uint8)(unsafe.Add(a, uint32(af+v))))
			w = ac + bd
			*(*int32)(unsafe.Add(a, uint32(l5))) = w
			aB = 3
			aC = l6 + int32(uint32(ac)>>(uint(aB)%32))
			bE = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
			bF = int64(*(*uint16)(unsafe.Add(a, uint32(D+v<<1))))
			aD = 7
			*(*int64)(unsafe.Add(a, uint32(aC))) = bE | bF<<(uint(base.I64_extend_i32_u(ac&aD))%64)
			aE = v << (uint(az) % 32)
			be = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
			aF = be + w
			*(*int32)(unsafe.Add(a, uint32(l5))) = aF
			aG = l6 + int32(uint32(w)>>(uint(aB)%32))
			bG = int64(*(*uint8)(unsafe.Add(a, uint32(aG))))
			aH = int32(uint32(aA) >> 8)
			*(*int64)(unsafe.Add(a, uint32(aG))) = bG | base.I64_extend_i32_u(aH)<<(uint(base.I64_extend_i32_u(w&aD))%64)
			if 23 < uint32(v) {
				aL = ab
			} else {
				bf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[36])))
				x = aF
				y = ab
				ad = bf + aH
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if ad == 0 {
						aL = y
						break
					}
					aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
					bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aI))))
					aJ = x + bg
					*(*int32)(unsafe.Add(a, uint32(l5))) = aJ
					aK = l6 + int32(uint32(x)>>3)
					bH = int64(*(*uint8)(unsafe.Add(a, uint32(aK))))
					ae = 1
					bI = int64(*(*uint16)(unsafe.Add(a, uint32(aj+aI<<(uint(ae)%32)))))
					*(*int64)(unsafe.Add(a, uint32(aK))) = bH | bI<<(uint(base.I64_extend_i32_u(x&7))%64)
					x = aJ
					y = y + ae
					ad = ad - ae
					continue
					break
				}
			}
			ab = aL
			u = u + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn2260(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Q, c, s, R, S, T, U, V, t, r, W, X, u, v, Y int32
	var Z, aa, w, ab, x, g, d, e, ac, ad, ae, af, j, ag, y, ah int32
	var k, ai, aj, z, ak, f, A, o, al, B, am, an, p, ao, C, ap int32
	var aq, ar, D, l, E, F, as, at, au, av, i, G, aw, ax, ay, az int32
	var H, I, aA, aB, aC, aD, J, aE, q, aF, K, L, aG, aH, aI, aJ int32
	var aK, aL, N, aM, aN, aO, aP, aQ, h, aR, O int32
	var P int64
	_ = aN
	n = 0
	Q = m.G0
	c = Q - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n
	s = 9104265
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c+44))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+36))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 104
	m.StepsLeft = b - 1
	S = Fn9648(m, R, 9052204, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+104))
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	W = *(*int32)(unsafe.Add(a, uint32(c)+100))
	X = *(*int32)(unsafe.Add(a, uint32(c)+96))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+88))
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+84))
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if r < e {
		goto i
	}
	if u < 0 {
		goto j
	}
	if x < 0 {
		goto k
	}
	if w < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn2307(m, W)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	k = Fn16336(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if k == 0 {
		goto n
	}
	f = g + -36
	A = 0
	m.StepsLeft = b - 1
	o = Fn16387(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	if base.B2i32(1 < uint32(o-6))&base.B2i32(2 <= uint32(o-65539)) == A {
		goto o
	}
	m.StepsLeft = b - 1
	am = Fn12147(m, j)
	a = m.M
	b = m.StepsLeft
	if am == 1018 {
		goto p
	}
f:
	if v&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	p = Fn7611(m, t, r, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = ar
	l = p
	E = p + 16
s:
	F = g + -36
	m.StepsLeft = b - 1
	as = Fn2295(m, j, k, F, g+-4, g+-8, g+-46, g+-12, g+-16, g+-45, aa, w, v, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		q = e
		goto d
	}
	m.StepsLeft = b - 1
	au = Fn2296(m, j, k, F, g+-52, g+-44, E, D, ab, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		q = e
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if aw != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ax = Fn16350(m, k, G+i+16, g+-40)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	H = az
v:
	I = H + G
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(i+I+16))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	q = i
d:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aF == 1 {
		goto w
	}
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aH == 1 {
		goto y
	}
z:
	if l == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aK&64 != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, l)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	aN = Fn16334(m, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16337(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2309(m, j)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = q
b:
	m.G0 = d - -64
	if h != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn9623(m, 2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	Fn12112(m, 8656867, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = e
	goto b
j:
	m.StepsLeft = b - 1
	Fn12112(m, 8656782, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = e
	goto b
k:
	m.StepsLeft = b - 1
	Fn12112(m, 8656824, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = e
	goto b
l:
	m.StepsLeft = b - 1
	Fn12112(m, 8656659, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = e
	goto b
m:
	y = 0
	m.StepsLeft = b - 1
	Fn9110(m, y, 2, 8623031, y)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = e
	goto b
n:
	m.StepsLeft = b - 1
	Fn2309(m, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn9110(m, z, 2, 8423407, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 73014444048
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(base.B2i32(o == 65539))
	B = base.B2i32(o == 7)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(base.B2i32(o == 65540))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(B)
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 73014444048
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(an)
	goto f
q:
	D = r
	l = 0
	E = t
	goto s
r:
	C = 0
	m.StepsLeft = b - 1
	Fn9110(m, C, 2, 8425761, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16337(m, k)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = e
	goto b
u:
	m.StepsLeft = b - 1
	Fn2196(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aC&64 != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9523(m, i)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	q = 0
	goto d
t:
	H = 0
	goto v
w:
	K = *(*int32)(unsafe.Add(a, uint32(d)+60))
	L = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if L != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn9523(m, K)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto x
B:
	base.MemoryFill(m, K, int32(0), L)
	goto C
y:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	Fn9523(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aR&64 != 0 {
		goto D
	}
	O = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto c
D:
	O = 6
	goto E
}
func Fn2410(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, af, c, p, ag, q, ah, r, u, ai, aj, J, K, ak, L, al int32
	var s, l, v, am, an, N, ao, ap, w, x, aq, ar, O, as, at, y int32
	var z, A, B, C, D, E, au, j, av, aw, F, ax, ay, az, P, f int32
	var d, e, G, n, Q, aA, aB, t, R, aC, aD, k, S, aE, aF, aG int32
	var aH, T, aI, aJ, aK, aL, aM, aN, aO, aP, U, aQ, aR, V, aS, W int32
	var aT, aU, H, I, aV, X, Y, Z, o, aW, aX, aY, aZ, a0, a1, aa int32
	var g, h, a2, a3, ab, a4, ac, a5, ad, a6 int32
	var ae, a7 int64
	i = 0
	af = m.G0
	c = af - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-6) <= 4294967291 {
		goto l
	}
	q = 9
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 7 {
		goto m
	}
	r = l0 - -64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai - 6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	J = 2
	m.StepsLeft = b - 1
	K = Fn9628(m, r, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K == 0 {
		goto p
	}
	L = K
q:
	s = L
	l = 0
r:
	if p == 2 {
		j = i
		goto c
	}
	v = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 4 {
		goto s
	}
	N = 3
	m.StepsLeft = b - 1
	ao = Fn9635(m, v, c+92, N)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		y = v
		z = N
		A = q
		goto f
	}
t:
	if uint32(p) < 4 {
		j = i
		goto c
	}
	w = l0 + 96
	if p != 5 {
		j = w
		goto c
	}
	x = l0 + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aq == 4 {
		goto u
	}
	O = 5
	m.StepsLeft = b - 1
	as = Fn9635(m, x, c+88, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		j = w
		goto c
	}
	y = x
	z = O
	A = q
f:
	B = y
	C = z
	D = A
	E = 0
g:
	m.StepsLeft = b - 1
	Fn9611(m, D, C, 0, E, B)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	if l != 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aw&64 != 0 {
		goto h
	}
	F = s
w:
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ax + 1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(u)+20))
	az = *(*int32)(unsafe.Add(a, uint32(u)+16))
	P = 0
	f = az
	d = s
	e = l
	G = ay
	n = P
	Q = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aA&4 != 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = aB
	R = f + 24
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aC != 0 {
		goto B
	}
	X = d
	Y = e
	Z = n
C:
	f = R
	d = X
	e = Y
	G = G - 1
	n = Z
	Q = t
	goto x
l:
	m.StepsLeft = b - 1
	Fn9610(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		y = i
		z = i
		A = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
m:
	B = l0 + 48
	C = 1
	D = q
	E = 6
	goto g
o:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	s = i
	l = al
	goto r
p:
	B = r
	C = J
	D = q
	E = 26
	goto g
n:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	L = aj
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = an
	goto t
u:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ar
	j = w
	goto c
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if av&64 == 0 {
		F = l
		goto w
	}
	goto h
d:
	if h != 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto b
	}
	if ac&128 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn9523(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	g = d
	h = e
	goto d
y:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aW != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn12034(m, o+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
i:
	if e != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1&64 != 0 {
		goto I
	}
	aa = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	goto b
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t = Q
	R = f + 16
	goto A
B:
	if t == 0 {
		goto L
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	S = 48
	base.MemoryFill(m, c+16, k, S)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	m.StepsLeft = b - 1
	aF = Fn9714(m, f, k, k, k, c - -64, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto M
	}
	T = c - -64
	aI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	aK = Fn2408(m, c, t, 0, c+16, T, d, e, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9647(m, T)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aN - 2 {
	case 0, 1, 2, 3:
		goto K
	case 4:
		goto N
	case 5:
		goto O
	default:
		goto F
	}
L:
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8470786, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = d
	h = e
	goto d
M:
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8501814, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = d
	h = e
	goto d
j:
	aV = *(*int32)(unsafe.Add(a, _consts[37]))
	if aV != 0 {
		g = H
		h = I
		goto d
	}
	X = H
	Y = I
	Z = n + aK
	goto C
N:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V&64 != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto e
	}
	if V&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aU
	I = e
	goto j
O:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	U = aP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11496(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	H = d
	I = aR
	goto j
P:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
G:
	m.StepsLeft = b - 1
	Fn9721(m, o, n)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 == 0 {
		goto b
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a0)
	goto b
I:
	aa = 6
	goto J
D:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a2&64 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11496(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn26296(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3670(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, au, c, av, K, aw, n, j, ax, ay, o, az, L, N, v, w int32
	var O, P, aA, aB, Q, p, R, q, S, T, x, U, k, l, aC, aD int32
	var r, aE, V, W, y, z, X, Y, aF, aG, Z, s, aa, t, ab, aH int32
	var A, ac, ad, aI, ae, af, ag, aJ, u, B, aK, aL, ah, aM, aN, aO int32
	var C, ai, aP, aQ, aR, aS, D, aT, aU, aj, aV, aW, E, aX, aY, ak int32
	var aZ, a0, F, a1, a2, al, a3, a4, G, a5, a6, am, a7, a8, H, a9 int32
	var ba, an, bb, bc, I, bd, ao, ap, be, bf, e, f, g, h, i, bg int32
	var bh, J, aq, bi, ar, bj, as, bk, bl, bm, at, bn, bo, bp, bq, br int32
	var bs, bt, bu int32
	d = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 10 {
		goto q
	}
	n = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 8 {
		goto r
	}
	x = j
s:
	U = 1
	if x != 0 {
		goto t
	}
	e = 18
	f = 9
	g = n
	h = U
	i = d
b:
	m.StepsLeft = b - 1
	Fn9611(m, f, h, i, e, g)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq <= 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar <= 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as <= 0 {
		goto w
	}
	if J <= 0 {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	at = 40
	bn = *(*int32)(unsafe.Add(a, uint32(bm-at)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo-at)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn3898(m, bn, bp, bq, br, bs, bt, aq, ar, as, J)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
y:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = bh
	goto g
q:
	K = 10
	m.StepsLeft = b - 1
	Fn9610(m, K, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		e = 0
		f = 1
		g = d
		h = d
		i = d
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	C = l0 + 96
	ai = 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aP == ai {
		goto z
	}
	m.StepsLeft = b - 1
	aR = Fn9635(m, C, c+8, 4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto i
	}
	e = 0
	f = 9
	g = C
	h = ai
	i = d
	goto b
t:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = 0
	f = 3
	g = n
	h = U
	i = aO + 16
	goto b
d:
	B = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aK == 4 {
		goto A
	}
	ah = 3
	m.StepsLeft = b - 1
	aM = Fn9635(m, B, c+12, ah)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto h
	}
	e = 0
	f = 9
	g = B
	h = ah
	i = d
	goto b
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = 0
	f = 3
	g = l
	h = ac
	i = aJ + 16
	goto b
j:
	e = ag
	f = 9
	g = af
	h = ae
	i = d
	goto b
C:
	ad = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 8 {
		u = ad
		goto d
	}
	ae = 2
	af = ad
	ag = 18
	goto j
k:
	l = l0 - -64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 8 {
		goto D
	}
	A = k
E:
	ac = 2
	if A != 0 {
		goto B
	}
	ae = ac
	af = l
	ag = 18
	goto j
r:
	if j == 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if o == j {
		k = j
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if az&1 != 0 {
		goto F
	}
	Q = o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(p == j)
	if p == j {
		q = R
		goto e
	}
	if p != 0 {
		Q = p
		goto G
	}
	q = R
e:
	S = q
H:
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	if S != 0 {
		k = T
		goto k
	}
	x = T
	goto s
F:
	L = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if L == 0 {
		goto I
	}
	N = L + 1
	v = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = N - 1
	O = 0
	P = base.B2i32(w != O)
	if w == O {
		q = P
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+288))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+v)))
	if aB != j {
		N = w
		v = v + 4
		goto J
	}
	q = P
	goto e
I:
	S = 0
	goto H
D:
	if k == 0 {
		u = l
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if r == k {
		u = l
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aE&1 != 0 {
		goto K
	}
	Z = r
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(s == k)
	if s == k {
		t = aa
		goto f
	}
	if s != 0 {
		Z = s
		goto L
	}
	t = aa
f:
	ab = t
M:
	if ab != 0 {
		u = l
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
	A = aH
	goto E
K:
	V = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if V == 0 {
		goto N
	}
	W = V + 1
	y = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = W - 1
	X = 0
	Y = base.B2i32(z != X)
	if z == X {
		t = Y
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+288))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+y)))
	if aG != k {
		W = z
		y = y + 4
		goto O
	}
	t = Y
	goto f
N:
	ab = 0
	goto M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	goto h
i:
	D = l0 + 112
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aT == 4 {
		goto P
	}
	aj = 5
	m.StepsLeft = b - 1
	aV = Fn9635(m, D, c+28, aj)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto l
	}
	e = 0
	f = 9
	g = D
	h = aj
	i = d
	goto b
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	goto i
l:
	E = l0 + 128
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aX == 4 {
		goto Q
	}
	ak = 6
	m.StepsLeft = b - 1
	aZ = Fn9635(m, E, c+24, ak)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto m
	}
	e = 0
	f = 9
	g = E
	h = ak
	i = d
	goto b
P:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aU
	goto l
m:
	F = l0 + 144
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if a1 == 4 {
		goto R
	}
	al = 7
	m.StepsLeft = b - 1
	a3 = Fn9635(m, F, c+4, al)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto n
	}
	e = 0
	f = 9
	g = F
	h = al
	i = d
	goto b
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	goto m
n:
	G = l0 + 160
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if a5 == 4 {
		goto S
	}
	am = 8
	m.StepsLeft = b - 1
	a7 = Fn9635(m, G, c, am)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto o
	}
	e = 0
	f = 9
	g = G
	h = am
	i = d
	goto b
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	goto n
o:
	H = l0 + 176
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if a9 == 4 {
		goto T
	}
	an = 9
	m.StepsLeft = b - 1
	bb = Fn9635(m, H, c+20, an)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto p
	}
	e = 0
	f = an
	g = H
	h = 9
	i = d
	goto b
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	goto o
p:
	I = l0 + 192
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if bd == 4 {
		goto U
	}
	ap = 10
	m.StepsLeft = b - 1
	be = Fn9635(m, I, c+16, ap)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto y
	}
	e = 0
	f = 9
	g = I
	h = ap
	i = d
	goto b
T:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	goto p
U:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	J = ao
	goto g
u:
	m.StepsLeft = b - 1
	Fn9618(m, 7, 8996413, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
v:
	m.StepsLeft = b - 1
	Fn9618(m, 8, 8996413, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
w:
	m.StepsLeft = b - 1
	Fn9618(m, 9, 8996413, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
x:
	m.StepsLeft = b - 1
	Fn9618(m, 10, 8996413, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, U, a, t, V, W, X, Y, Z, aa, ab, ac, h, i, ad, ae int32
	var u, af, ag, ah, j, ai, aj, ak, al, am, an, e, k, v, l, ao int32
	var n, o, w, x, y, p, z, A, ap, B, C, D, E, aq, F, G int32
	var H, ar, as, at, au, I, J, K, av, aw, ax, ay, q, az, L, aA int32
	var aB, g, r, aC, aD int32
	var f, aE, s, aF, aG, N, O, P, Q, R, S, T float64
	d = 0
	U = m.G0
	a = U - 240
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+228)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+220)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+156)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+152)) = d
	base.MemoryFill(m, a+112, d, int32(40))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l2 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(b, _consts[38]))
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = X
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 224
	*(*int32)(unsafe.Add(b, uint32(a+52))) = a + 220
	*(*int32)(unsafe.Add(b, uint32(a+56))) = a + 228
	*(*int32)(unsafe.Add(b, uint32(a+60))) = a + 152
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = a + 212
	*(*int32)(unsafe.Add(b, uint32(a+68))) = a + 156
	*(*int32)(unsafe.Add(b, uint32(a+72))) = a + 216
	*(*int32)(unsafe.Add(b, uint32(a+76))) = a + 232
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 236
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 168
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 160
	m.StepsLeft = c - 1
	Y = Fn9648(m, t, 8827907, a+32)
	b = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a)+236))
	ab = *(*int32)(unsafe.Add(b, uint32(aa)))
	ac = *(*int32)(unsafe.Add(b, uint32(ab-40)))
	h = 2
	i = ac
f:
	f = *(*float64)(unsafe.Add(b, uint32(a)+168))
	if base.F64_lt(f, float64(-3.3554432e+07))|base.F64_ge(f, float64(3.3554431984375e+07)) != 0 {
		goto g
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto h
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+160))
	s = base.F64_mul(aE, float64(0.017453292519943295))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	u = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if u == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(b, uint32(u)))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if ai&4 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(b, uint32(j)+20))
	an = *(*int32)(unsafe.Add(b, uint32(j)+16))
	e = an
	k = am * 24
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+220))
	D = *(*int32)(unsafe.Add(b, uint32(a)+224))
	E = *(*int32)(unsafe.Add(b, uint32(a)+228))
	O = *(*float64)(unsafe.Add(b, uint32(a)+160))
	P = *(*float64)(unsafe.Add(b, uint32(a)+168))
	aq = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if aq == 0 {
		I = C
		J = D
		K = E
		S = P
		T = O
		goto d
	}
	F = C
	G = D
	H = E
	Q = P
	R = O
m:
	ar = *(*int32)(unsafe.Add(b, uint32(a)+152))
	as = *(*int32)(unsafe.Add(b, uint32(a)+156))
	m.StepsLeft = c - 1
	at = Fn3911(m, i, a+176, H, ar, Q, R, G, F, as, a+112)
	b = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = at
n:
	if q != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	L = Fn11434(m)
	b = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = L
	m.StepsLeft = c - 1
	Fn11443(m, L)
	b = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = 0
	r = a + 176
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g == 8 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = c - 1
	Fn9668(m, l1, g, aC)
	b = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = g + 1
	r = r + 4
	goto p
b:
	m.G0 = a + 240
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(b, uint32(a+104))) = a + 232
	*(*int32)(unsafe.Add(b, uint32(a+100))) = a + 216
	*(*int32)(unsafe.Add(b, uint32(a+96))) = a + 156
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = a + 212
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = a + 152
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 160
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = a + 168
	m.StepsLeft = c - 1
	V = Fn9648(m, t, 8827918, a+80)
	b = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		h = 1
		i = d
		goto f
	}
	goto b
a:
	m.StepsLeft = c
	return
g:
	*(*int64)(unsafe.Add(b, uint32(a))) = 144115188042301440
	m.StepsLeft = c - 1
	Fn9618(m, h, 8817061, a)
	b = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = c - 1
	Fn9618(m, h, 8686049, 0)
	b = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	av = *(*int32)(unsafe.Add(b, uint32(a)+152))
	aw = *(*int32)(unsafe.Add(b, uint32(a)+156))
	m.StepsLeft = c - 1
	ax = Fn3911(m, i, a+176, K, av, S, T, J, I, aw, 0)
	b = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = ax
	goto n
i:
	af = *(*int32)(unsafe.Add(b, uint32(a)+220))
	ag = *(*int32)(unsafe.Add(b, uint32(a)+224))
	ah = *(*int32)(unsafe.Add(b, uint32(a)+228))
	I = af
	J = ag
	K = ah
	S = f
	T = s
	goto d
j:
	aj = *(*int32)(unsafe.Add(b, uint32(a)+220))
	ak = *(*int32)(unsafe.Add(b, uint32(a)+224))
	al = *(*int32)(unsafe.Add(b, uint32(a)+228))
	F = aj
	G = ak
	H = al
	Q = f
	R = s
	goto m
l:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if v == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(e+20)))
	if l == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if ao != 11 {
		goto c
	}
	n = l + 16
	o = 8668552
	w = 11
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if x == y {
		goto r
	}
	A = x - y
s:
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 1
	if v == 5 {
		goto t
	}
	m.StepsLeft = c - 1
	aG = Fn11865(m, e)
	b = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = aG
u:
	*(*float64)(unsafe.Add(b, uint32(a)+120)) = N
c:
	B = 24
	e = e + B
	k = k - B
	goto k
r:
	p = 1
	z = w - p
	if z != 0 {
		n = n + p
		o = o + p
		w = z
		goto q
	}
	A = 0
	goto s
t:
	aF = *(*float64)(unsafe.Add(b, uint32(e)))
	N = aF
	goto u
o:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = q
	m.StepsLeft = c - 1
	Fn9110(m, 0, 2, 8534156, a+16)
	b = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn3690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bB, j, aN, bC, U, k, bD, bE, V, bF, aO, aP, an, ao, aQ int32
	var aR, bG, bH, aS, W, aT, X, aU, bI, ap, aV, aq, bJ, bK, aW, bL int32
	var bM, bN, ar, bO, bP, aX, bQ, bR, bS, aY, aZ, a0, bT, u, v, w int32
	var x, y, bU, Y, bV, c, as, h, a1, d, bW, E, e, bX, bY, bZ int32
	var b0, b1, F, Z, b2, b3, b4, b5, b6, b7, a2, b8, b9, ca, cb, cc int32
	var G, at, au, cd, a3, a4, av, a5, a6, aw, ce, a7, a8, ax, a9, ba int32
	var aa, ab, bb, bc, f, cf, H, g, cg, z, l, ac, ay, az, aA, aB int32
	var A, n, ad, o, p, q, r, ch, ci, B, cj, ck, ae, cl, cm, cn int32
	var co, cp, cq, bd, cr, cs, ct, cu, cv, I, C, cw, aC, af, cx, cy int32
	var cz, cA, be, bf, bg, bh, J, K, L, N, O, P, aD, aE, aF, aG int32
	var bi, cB, Q, bj, bk, bl, bm, s, t, D, R, S, cC, cD, cE, bn int32
	var cF, bo, cG, bp, cH, bq, aH, aI, T, br, ag, ah, ai, aj, aJ, cI int32
	var bs, bt, aK, bu, bv, aL, cJ, bw, bx, aM, by, bz, ak, al, am, bA int32
	i = 0
	bB = m.G0
	j = bB - 16
	m.G0 = j
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aN-5) <= 4294967293 {
		goto r
	}
	U = l0 + 48
	k = *(*int32)(unsafe.Add(a, _consts[38]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bD == 8 {
		goto s
	}
	ap = k
t:
	aV = 1
	if ap != 0 {
		goto u
	}
	u = 9
	v = U
	w = 18
	x = i
	y = aV
a:
	m.StepsLeft = b - 1
	Fn9611(m, u, y, x, w, v)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
v:
	m.G0 = j + 16
	m.StepsLeft = b
	return
d:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	c = *(*int32)(unsafe.Add(a, uint32(bV-40)))
	as = 0
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h <= as {
		am = i
		goto i
	}
	if h == 1 {
		goto l
	}
	switch Y {
	case 0:
		goto w
	case 1:
		goto x
	default:
		am = i
	}
i:
	if am != 0 {
		goto y
	}
	bA = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA
	goto v
A:
	Y = 0
	goto d
r:
	m.StepsLeft = b - 1
	Fn9610(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		u = 1
		v = i
		w = 0
		x = i
		y = i
		goto a
	}
c:
	m.StepsLeft = b
	return
m:
	ar = l0 + 80
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bO == 4 {
		goto B
	}
	aX = 3
	m.StepsLeft = b - 1
	bQ = Fn9635(m, ar, j+8, aX)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	if bQ != 0 {
		goto n
	}
	u = 9
	v = ar
	w = 0
	x = i
	y = aX
	goto a
u:
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	u = 3
	v = U
	w = 0
	x = bN + 16
	y = aV
	goto a
j:
	aq = l0 - -64
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bJ == 4 {
		goto C
	}
	aW = 2
	m.StepsLeft = b - 1
	bL = Fn9635(m, aq, j+12, aW)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	if bL != 0 {
		goto m
	}
	u = 9
	v = aq
	w = 0
	x = i
	y = aW
	goto a
s:
	if k == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if V == k {
		goto j
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bF&1 != 0 {
		goto D
	}
	aS = V
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = base.B2i32(W == k)
	if W == k {
		X = aT
		goto k
	}
	if W != 0 {
		aS = W
		goto E
	}
	X = aT
k:
	aU = X
F:
	if aU != 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, _consts[38]))
	ap = bI
	goto t
D:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if aO == 0 {
		goto G
	}
	aP = aO + 1
	an = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = aP - 1
	aQ = 0
	aR = base.B2i32(ao != aQ)
	if ao == aQ {
		X = aR
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)+288))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+an)))
	if bH != k {
		aP = ao
		an = an + 4
		goto H
	}
	X = aR
	goto k
G:
	aU = 0
	goto F
C:
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bK
	goto m
n:
	if aN == 3 {
		Y = 0
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch bS - 2 {
	case 0:
		goto A
	case 1:
		Y = 1
		goto d
	default:
	}
	aY = 4
	aZ = l0 + 96
	m.StepsLeft = b - 1
	a0 = Fn9632(m, aZ, aY)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	if a0 == 2 {
		goto I
	}
	Y = base.B2i32(a0 != 0)
	goto d
B:
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bP
	goto n
I:
	u = 9
	v = aZ
	w = 2
	x = i
	y = aY
	goto a
l:
	am = 1
	goto i
x:
	bb = 1
	bc = h - bb
	f = as
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf <= f {
		am = bb
		goto i
	}
	H = f + bc
	g = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < cg {
		goto L
	}
	f = h + f
	goto J
w:
	a1 = h - 1
	d = as
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW <= d {
		goto l
	}
	E = d + a1
	e = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(e < bX) {
		d = d + h
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if d < bY {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if bZ < d {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if e < b0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if b1 < e {
		goto b
	}
	F = a1 + e
	Z = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if d < b2 {
		G = Z
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if b3 < d {
		G = Z
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if e < b4 {
		G = Z
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if b5 < e {
		G = Z
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if b6 != 0 {
		goto O
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+d<<2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+e))))
	G = cc
e:
	at = G
P:
	if base.B2i32(e != F)|base.B2i32(d != E) == 0 {
		goto Q
	}
	if E < d {
		goto R
	}
	au = E
S:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = cd - 1
	if au < a3 {
		goto T
	}
	a4 = a3
U:
	if d < E {
		goto V
	}
	av = E
W:
	a5 = 0
	if a5 < av {
		goto X
	}
	a6 = a5
Y:
	if F < e {
		goto Z
	}
	aw = F
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = ce - 1
	if aw < a7 {
		goto ab
	}
	a8 = a7
ac:
	if e < F {
		goto ad
	}
	ax = F
ae:
	a9 = 0
	if a9 < ax {
		goto af
	}
	ba = a9
ag:
	aa = a6
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 < aa {
		goto o
	}
	ab = ba
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab <= a8 {
		goto aj
	}
	aa = aa + 1
	goto ah
b:
	e = e + h
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	a2 = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+d<<(uint(a2)%32))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+e<<(uint(a2)%32))))
	at = b9
	goto P
o:
	goto b
Q:
	m.StepsLeft = b - 1
	Fn3874(m, c, e, d, at)
	a = m.M
	b = m.StepsLeft
	goto o
R:
	au = d
	goto S
T:
	a4 = au
	goto U
V:
	av = d
	goto W
X:
	a6 = av
	goto Y
Z:
	aw = e
	goto aa
ab:
	a8 = aw
	goto ac
ad:
	ax = e
	goto ae
af:
	ba = ax
	goto ag
aj:
	m.StepsLeft = b - 1
	Fn3874(m, c, ab, aa, at)
	a = m.M
	b = m.StepsLeft
	ab = ab + 1
	goto ai
L:
	z = 0
	l = z
	ac = z
	ay = z
	az = z
	aA = z
	aB = z
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != ac {
		goto al
	}
	if 0 < l {
		goto am
	}
an:
	g = g + h
	goto K
al:
	A = f + ac
	n = l
	ad = 0
	o = ay
	p = az
	q = aA
	r = aB
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == h {
		l = n
		ac = ac + 1
		ay = o
		az = p
		aA = q
		aB = r
		goto ak
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if A < ch {
		J = n
		K = o
		L = p
		N = q
		O = r
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if ci < A {
		J = n
		K = o
		L = p
		N = q
		O = r
		goto f
	}
	B = g + ad
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if B < cj {
		J = n
		K = o
		L = p
		N = q
		O = r
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if ck < B {
		J = n
		K = o
		L = p
		N = q
		O = r
		goto f
	}
	ae = 0
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if A < cl {
		I = ae
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if cm < A {
		I = ae
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if B < cn {
		I = ae
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if co < B {
		I = ae
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if cp != 0 {
		goto ap
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+A<<2)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+B))))
	I = cv
g:
	C = I
aq:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if cw != 0 {
		goto ar
	}
	af = C << 2
	cx = *(*int32)(unsafe.Add(a, uint32(c+2064+af)))
	cy = *(*int32)(unsafe.Add(a, uint32(af+(c+1040))))
	cz = *(*int32)(unsafe.Add(a, uint32(af+(c+16))))
	cA = *(*int32)(unsafe.Add(a, uint32(af+(c+6200))))
	be = cx
	bf = cy
	bg = cz
	bh = cA
as:
	J = n + 1
	K = bh + o
	L = p + bg
	N = q + bf
	O = r + be
f:
	n = J
	ad = ad + 1
	o = K
	p = L
	q = N
	r = O
	goto ao
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	bd = 2
	cr = *(*int32)(unsafe.Add(a, uint32(cq+A<<(uint(bd)%32))))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+B<<(uint(bd)%32))))
	C = cs
	goto aq
ar:
	aC = 255
	be = C & aC
	bf = int32(uint32(C)>>8) & aC
	bg = int32(uint32(C)>>16) & aC
	bh = int32(uint32(C)>>24) & 127
	goto as
am:
	P = g + bc
	aD = base.I32_div_s(az, l)
	aE = base.I32_div_s(aA, l)
	aF = base.I32_div_s(aB, l)
	aG = base.I32_div_s(ay, l)
	bi = 0
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if cB == bi {
		goto at
	}
	aj = aE<<8 + aD<<16 + aF + aG<<24
p:
	if base.B2i32(g != P)|base.B2i32(f != H) == 0 {
		goto au
	}
	if H < f {
		goto av
	}
	aJ = H
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = cI - 1
	if aJ < bs {
		goto ax
	}
	bt = bs
ay:
	if f < H {
		goto az
	}
	aK = H
aA:
	bu = 0
	if bu < aK {
		goto aB
	}
	bv = bu
aC:
	if P < g {
		goto aD
	}
	aL = P
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = cJ - 1
	if aL < bw {
		goto aF
	}
	bx = bw
aG:
	if g < P {
		goto aH
	}
	aM = P
aI:
	by = 0
	if by < aM {
		goto aJ
	}
	bz = by
aK:
	ak = bv
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt < ak {
		goto q
	}
	al = bz
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al <= bx {
		goto aN
	}
	ak = ak + 1
	goto aL
at:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = 0
	if bj < Q {
		goto aO
	}
	bk = bj
aP:
	bl = -1
	bm = c + 6200
	s = bm
	t = bi
	D = bl
	R = bl
	S = 260100
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != bk {
		goto aR
	}
	if D == -1 {
		goto aS
	}
	aI = D
aT:
	T = aI << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+T))) = aE
	*(*int32)(unsafe.Add(a, uint32(T+(c+16)))) = aD
	*(*int32)(unsafe.Add(a, uint32(T+(c+2064)))) = aF
	*(*int32)(unsafe.Add(a, uint32(T+bm))) = aG
	*(*int32)(unsafe.Add(a, uint32(T+(c+3088)))) = 0
	br = aI
aU:
	aj = br
	goto p
aO:
	bk = Q
	goto aP
h:
	s = s + 4
	t = t + 1
	D = ag
	R = ah
	S = ai
	goto aQ
aR:
	cC = *(*int32)(unsafe.Add(a, uint32(s-3112)))
	if cC != 0 {
		goto aV
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if t == cD {
		ag = D
		ah = R
		ai = S
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s-5160)))
	bn = cE - aE
	cF = *(*int32)(unsafe.Add(a, uint32(s-6184)))
	bo = cF - aD
	cG = *(*int32)(unsafe.Add(a, uint32(s-4136)))
	bp = cG - aF
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = cH - aG
	aH = bn*bn + bo*bo + bp*bp + bq*bq
	if S <= aH {
		ag = D
		ah = R
		ai = S
		goto h
	}
	if aH != 0 {
		ag = D
		ah = t
		ai = aH
		goto h
	}
	aj = t
	goto p
aV:
	ag = t
	ah = R
	ai = S
	goto h
aS:
	if Q == 256 {
		br = R
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 1
	aI = Q
	goto aT
q:
	goto an
au:
	m.StepsLeft = b - 1
	Fn3874(m, c, g, f, aj)
	a = m.M
	b = m.StepsLeft
	goto q
av:
	aJ = f
	goto aw
ax:
	bt = aJ
	goto ay
az:
	aK = f
	goto aA
aB:
	bv = aK
	goto aC
aD:
	aL = g
	goto aE
aF:
	bx = aL
	goto aG
aH:
	aM = g
	goto aI
aJ:
	bz = aM
	goto aK
aN:
	m.StepsLeft = b - 1
	Fn3874(m, c, al, ak, aj)
	a = m.M
	b = m.StepsLeft
	al = al + 1
	goto aM
y:
	bA = 3
	goto z
}
func Fn3732(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, au, c, av, aw, I, J, ax, ay, az, aA, aB, d, aC, aD, aE int32
	var aF, aG, K, aH, aI, aJ, aK, aL, L, aM, aN, aO, aP, aQ, aR, aS int32
	var N, aT, aU, aV, l, aW, O, P, Q, y, z, n, R, S, A, T int32
	var U, V, B, aX, W, X, aY, k, f, Y, Z, aa, o, ab, aZ, ac int32
	var C, p, q, r, a0, ad, ae, a1, af, a2, a3, a4, a5, ag, ah, ai int32
	var aj, g, s, t, D, ak, al, E, a6, u, F, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, am, v, G, h, bi, bj, bk, an, ao, bl int32
	var bm, bn, ap, aq, ar, bo, bp, bq, i, j, br, bs, bt, bu, w, x int32
	var as, at, bv, H int32
	e = 0
	au = m.G0
	c = au - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a - 1
	av = Fn3733(m, l0, c+44, c+40, c+28, c+24, c+20, c+36, c+32, c+16)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		H = e
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+40))
	J = *(*int32)(unsafe.Add(b, uint32(c)+44))
	ax = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(ax-3) <= 1 {
		goto i
	}
	m.StepsLeft = a - 1
	aA = Fn3860(m, J, I)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
j:
	if d != 0 {
		goto k
	}
l:
	aG = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = 0
	at = aG
m:
	m.StepsLeft = a - 1
	Fn9523(m, at)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	H = as
e:
	m.G0 = c + 48
	m.StepsLeft = a
	return H
a:
	m.StepsLeft = a
	return 0
n:
	K = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	aH = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	aJ = Fn3835(m, aH, aI)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+36))
	L = *(*int32)(unsafe.Add(b, uint32(c)+32))
	aM = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	aN = Fn3835(m, L, aM)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	aR = Fn3835(m, aP, aQ)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto c
	}
	if K != 0 {
		goto o
	}
	N = 1
p:
	aT = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	aU = Fn3835(m, N, aT)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		i = 0
		j = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(b, uint32(c)+20))
	switch aW - 2 {
	case 0, 2:
		goto q
	default:
		k = 0
		f = e
		Y = e
	}
r:
	Z = 0
	aa = Z
	o = Z
	ab = e
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if o < aZ {
		goto t
	}
	if f != 0 {
		goto u
	}
v:
	if k == 0 {
		w = d
		x = l
		goto f
	}
	m.StepsLeft = a - 1
	Fn9523(m, k)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	w = d
	x = l
f:
	if x == 0 {
		H = w
		goto e
	}
	as = w
	at = x
	goto m
i:
	m.StepsLeft = a - 1
	ay = Fn3861(m, J, I)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto j
k:
	aC = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	aD = Fn3726(m, l0, d, base.B2i32(aC == 2))
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn3862(m, d)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto l
b:
	m.StepsLeft = a - 1
	Fn3862(m, d)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if j != 0 {
		goto w
	}
x:
	if i != 0 {
		goto y
	}
g:
	bu = *(*int32)(unsafe.Add(b, uint32(c)+16))
	w = 0
	x = bu
	goto f
c:
	i = 0
	j = e
	goto b
o:
	N = 4
	goto p
q:
	O = aL * L
	P = 0
	if P < O {
		goto z
	}
	Q = P
A:
	y = Q
	z = l + 4
	n = e
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y != 0 {
		goto C
	}
	A = 0
	T = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if K != 0 {
		goto D
	}
	U = A
E:
	V = T << (uint(U) % 32) * T
	m.StepsLeft = a - 1
	B = Fn3479(m, V, 1)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if B == 0 {
		goto F
	}
	W = 1
	m.StepsLeft = a - 1
	X = Fn3479(m, n+W, W)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if X == 0 {
		i = A
		j = B
		goto b
	}
	k = X
	f = B
	Y = V
	goto r
z:
	Q = O
	goto A
C:
	R = *(*int32)(unsafe.Add(b, uint32(z)))
	if n < R {
		goto G
	}
	S = n
H:
	y = y - 1
	z = z + 8
	n = S
	goto B
G:
	S = R
	goto H
D:
	U = 2
	goto E
F:
	i = A
	j = 0
	goto b
d:
	i = k
	j = f
	goto b
I:
	m.StepsLeft = a - 1
	Fn3857(m, 9078467, 0)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
t:
	ac = 0
	C = aa
	p = ac
	q = ac
	r = ab
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if !(q < a0) {
		aa = C
		o = o + 1
		ab = r
		goto s
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+28))
	ae = *(*int32)(unsafe.Add(b, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	switch a1 - 2 {
	case 0, 2:
		goto K
	default:
		ag = C
	}
L:
	ah = ad * o
	ai = ah + ad
	if ai < ae {
		goto M
	}
	aj = ae
N:
	g = ah
	s = ag
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < aj {
		goto P
	}
	ar = 1
	C = s
	p = p + 4
	q = q + ar
	r = r + ar
	goto J
K:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	af = l + r<<3
	a2 = *(*int32)(unsafe.Add(b, uint32(af)))
	a3 = *(*int32)(unsafe.Add(b, uint32(af)+4))
	m.StepsLeft = a - 1
	a4 = Fn3734(m, a2, k, a3, f, c+12, l0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto d
	}
	ag = 0
	goto L
M:
	aj = ai
	goto N
P:
	t = *(*int32)(unsafe.Add(b, uint32(c)+28))
	D = t * q
	ak = D + t
	al = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ak < al {
		goto Q
	}
	E = al
R:
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	switch a6 - 2 {
	case 0, 2:
		goto S
	default:
	}
	u = D
	F = t * p
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E <= u {
		aq = s
		goto h
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	if a7 != 0 {
		goto U
	}
	m.StepsLeft = a - 1
	bd = Fn3808(m, c+8, l0)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(b, uint32(d)))
	bg = *(*int32)(unsafe.Add(b, uint32(bf+g<<2)))
	bh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*uint8)(unsafe.Add(b, uint32(bg+u))) = uint8(bh)
V:
	u = u + 1
	F = F + 4
	goto T
Q:
	E = ak
	goto R
h:
	g = g + 1
	s = aq
	goto O
S:
	am = g << 2
	v = D
	G = t * p
	h = s
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E <= v {
		aq = h
		goto h
	}
	bi = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	if bi != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(b, uint32(d)))
	bm = *(*int32)(unsafe.Add(b, uint32(bl+am)))
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(h+f))))
	*(*uint8)(unsafe.Add(b, uint32(bm+v))) = uint8(bn)
	ap = h + 1
Y:
	v = v + 1
	G = G + 4
	h = ap
	goto W
U:
	a8 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	a9 = *(*int32)(unsafe.Add(b, uint32(a8+g<<2)))
	m.StepsLeft = a - 1
	ba = Fn3811(m, a9+F, l0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto V
	}
	m.StepsLeft = a - 1
	Fn3857(m, 9078467, 0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
X:
	bj = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	bk = *(*int32)(unsafe.Add(b, uint32(bj+am)))
	an = *(*int32)(unsafe.Add(b, uint32(h+f)))
	ao = 16711935
	*(*int32)(unsafe.Add(b, uint32(bk+G))) = base.I32_rotr(an&ao, int32(8)) | base.I32_rotr(an, int32(24))&ao
	ap = h + 4
	goto Y
u:
	m.StepsLeft = a - 1
	Fn9523(m, f)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = a - 1
	Fn9523(m, j)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = a - 1
	Fn9523(m, i)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, ax, Q, R, S, B, ay, az, c, aA, aB, aC, T, aD, U, n int32
	var o, V, aE, aF, aG, W, aH, C, D, E, aI, aJ, aK, aL, aM, g int32
	var X, h, Y, Z, e, i, j, p, aN, aO, q, F, aP, aQ, aR, G int32
	var H, aS, aT, aa, d, f, aU, ab, aV, aW, I, aX, aY, k, J, aZ int32
	var a0, ac, a1, ad, r, K, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, a2, a3, L int32
	var N, s, t, O, P, l, a4, aw, a5, u, v, w, x, y, z float64
	A = 0
	if l1 != l3 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn26130(m, 8615992, 989, 8485993)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return L
f:
	ax = *(*int32)(unsafe.Add(b, uint32(l6)))
	N = *(*float64)(unsafe.Add(b, uint32(l6)+8))
	s = base.F64_div(base.F64_convert_i32_u(l3), base.F64_convert_i32_u(l1))
	Q = base.F64_lt(s, float64(1))
	if Q != 0 {
		goto g
	}
	t = N
h:
	R = 1
	S = base.I32_trunc_sat_f64_s(base.F64_ceil(t)) << (uint(R) % 32)
	B = S | R
	m.StepsLeft = a - 1
	ay = Fn3835(m, B, 8)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		L = A
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn9583(m, 12)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		L = A
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = B
	m.StepsLeft = a - 1
	aB = Fn3835(m, l3, 12)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn9583(m, l3*12)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = T
	if T == 0 {
		goto c
	}
	if Q != 0 {
		goto i
	}
	O = float64(1)
j:
	U = 0
	n = U
	o = U
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l3 == n {
		goto l
	}
	m.StepsLeft = a - 1
	aE = Fn9583(m, B<<3)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(aG+o))) = aE
	W = *(*int32)(unsafe.Add(b, uint32(c)))
	aH = *(*int32)(unsafe.Add(b, uint32(W+o)))
	if aH == 0 {
		goto m
	}
	n = n + 1
	o = o + 12
	goto k
g:
	t = base.F64_div(N, s)
	goto h
a:
	m.StepsLeft = a
	return 0
n:
	g = A
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l3 == g {
		goto p
	}
	P = base.F64_div(base.F64_convert_i32_u(g), s)
	X = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(t, P)))
	if V < X {
		goto q
	}
	h = X
r:
	Y = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_sub(P, t)))
	Z = 0
	if Z < Y {
		goto s
	}
	e = Z
t:
	if h-e <= S {
		i = e
		j = h
		goto d
	}
	if e < l1 {
		goto u
	}
	i = e
	j = h - 1
d:
	p = g * 12
	aN = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(p+aN)+4)) = i
	aO = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(aO+p)+8)) = j
	q = i
	F = 0
	l = float64(0)
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q <= j {
		goto w
	}
	if base.F64_lt(l, float64(0)) != 0 {
		goto x
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto e
	}
	G = 0
	H = i
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j < H {
		goto e
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)))
	aT = *(*int32)(unsafe.Add(b, uint32(aS+p)))
	aa = aT + G
	a5 = *(*float64)(unsafe.Add(b, uint32(aa)))
	*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_div(a5, l)
	G = G + 8
	H = H + 1
	goto y
c:
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	O = s
	goto j
z:
	m.StepsLeft = a - 1
	Fn9523(m, E)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
l:
	V = l1 - 1
	goto n
m:
	C = n
	D = 0
	E = W
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(b, uint32(D+E)))
	m.StepsLeft = a - 1
	Fn9523(m, aI)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)))
	C = C - 1
	D = D + 12
	E = aK
	goto A
e:
	g = g + 1
	goto o
p:
	d = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 != d {
		goto C
	}
	m.StepsLeft = a - 1
	Fn3784(m, c)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	L = 1
	goto b
q:
	h = V
	goto r
s:
	e = Y
	goto t
u:
	i = e + 1
	j = h
	goto d
w:
	m.StepsLeft = a - 1
	a4 = m.T0[ax].(func(*base.Module, float64, float64) float64)(m, base.F64_mul(O, base.F64_sub(P, base.F64_convert_i32_u(q))), N)
	b = m.M
	a = m.StepsLeft
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP+p)))
	aw = base.F64_mul(O, a4)
	*(*float64)(unsafe.Add(b, uint32(aQ+F))) = aw
	q = q + 1
	F = F + 8
	l = base.F64_add(l, aw)
	goto v
x:
	m.StepsLeft = a - 1
	Fn3784(m, c)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
D:
	d = d + 1
	goto B
C:
	f = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == l3 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l2)+uint32(_consts[44])))
	if l5 != 0 {
		goto F
	}
	ab = d
G:
	aV = *(*int32)(unsafe.Add(b, uint32(aU+ab<<2)))
	aW = *(*int32)(unsafe.Add(b, uint32(c)))
	I = aW + f*12
	aX = *(*int32)(unsafe.Add(b, uint32(I)+8))
	aY = *(*int32)(unsafe.Add(b, uint32(I)+4))
	u = float64(0)
	k = aY
	J = 0
	v = u
	w = u
	x = u
	y = u
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= aX {
		goto I
	}
	af = 127
	if base.F64_lt(v, float64(0)) != 0 {
		goto J
	}
	ag = af
K:
	ah = base.I32_trunc_sat_f64_s(base.F64_add(v, float64(0.5)))
	if uint32(af) < uint32(ah) {
		goto L
	}
	ai = ah
M:
	if l5 != 0 {
		goto N
	}
	aj = f
O:
	ak = 255
	if base.F64_lt(y, float64(0)) != 0 {
		goto P
	}
	al = ak
Q:
	am = base.I32_trunc_sat_f64_s(base.F64_add(y, float64(0.5)))
	if uint32(ak) < uint32(am) {
		goto R
	}
	an = am
S:
	ao = 255
	if base.F64_lt(x, float64(0)) != 0 {
		goto T
	}
	ap = ao
U:
	aq = base.I32_trunc_sat_f64_s(base.F64_add(x, float64(0.5)))
	if uint32(ao) < uint32(aq) {
		goto V
	}
	ar = aq
W:
	as = 255
	if base.F64_lt(w, float64(0)) != 0 {
		goto X
	}
	at = as
Y:
	au = base.I32_trunc_sat_f64_s(base.F64_add(w, float64(0.5)))
	if uint32(as) < uint32(au) {
		goto Z
	}
	av = au
aa:
	*(*int32)(unsafe.Add(b, uint32(aV+aj<<2))) = an&255<<16 | ai&255<<24 | ar&255<<8 | av&255
	f = f + 1
	goto E
F:
	ab = f
	goto G
I:
	aZ = *(*int32)(unsafe.Add(b, uint32(I)))
	z = *(*float64)(unsafe.Add(b, uint32(aZ+J)))
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[44])))
	if l5 != 0 {
		goto ab
	}
	ac = d
ac:
	a1 = *(*int32)(unsafe.Add(b, uint32(a0+ac<<2)))
	if l5 != 0 {
		goto ad
	}
	ad = k
ae:
	r = *(*int32)(unsafe.Add(b, uint32(a1+ad<<2)))
	K = 255
	ae = 8
	k = k + 1
	J = J + ae
	v = base.F64_add(v, base.F64_mul(z, base.F64_convert_i32_u(int32(uint32(r)>>24)&127)))
	w = base.F64_add(w, base.F64_mul(z, base.F64_convert_i32_u(r&K)))
	x = base.F64_add(x, base.F64_mul(z, base.F64_convert_i32_u(int32(uint32(r)>>(uint(ae)%32))&K)))
	y = base.F64_add(y, base.F64_mul(z, base.F64_convert_i32_u(int32(uint32(r)>>16)&K)))
	goto H
ab:
	ac = k
	goto ac
ad:
	ad = d
	goto ae
J:
	ag = 0
	goto K
L:
	ai = ag
	goto M
N:
	aj = d
	goto O
P:
	al = 0
	goto Q
R:
	an = al
	goto S
T:
	ap = 0
	goto U
V:
	ar = ap
	goto W
X:
	at = 0
	goto Y
Z:
	av = at
	goto aa
}
func Fn4208(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, c, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al int32
	var am, f, an, ao, ap, aq, ar, g, as, at, k, au, av, e, aw, ax int32
	var n, ay, az, aA, aB, aC, u, v, w, aD, aE, x, K, y, z, L int32
	var A, N, o, B, O, aF, P, p, aG, aH, l, aI, Q, aJ, h, R int32
	var S, aK, aL, aM, T, C, aN, aO, aP, aQ, aR, aS, q, D, E, aT int32
	var aU, aV, F, G, U, V, aW, W, aX, aY, aZ, a0, a1, a2, X, i int32
	var a3, Y, a4, r, s, t, H, a5, a6, I, a7, a8, a9, J, ba, bb int32
	j = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 51
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 72
	m.StepsLeft = b - 1
	ab = Fn9648(m, aa, 8654973, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	d = Fn4181(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn9618(m, 1, 8623576, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 2147483644 <= uint32(ah) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj <= 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if al < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	f = Fn4191(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32, int32))(m, f, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	g = Fn9571(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	k = Fn9571(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	e = Fn9571(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	n = Fn9571(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4195(m, g, d, f, az, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	u = k
	v = g
	w = aC
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if y == 0 {
		goto m
	}
	if K&1 != 0 {
		o = y
		goto c
	}
	A = y
n:
	N = base.I32_div_s(A, int32(2))
	o = N + (A - N<<1)
c:
	B = 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aF = base.I32_div_u_s(o-B, O)
	P = aF + B
	m.StepsLeft = b - 1
	p = Fn9574(m, P, O, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	l = Fn9574(m, aH, 1, 4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Q != 0 {
		goto o
	}
p:
	h = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h <= P {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if U != 0 {
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V != 0 {
		goto u
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W = aW + 4
	if W != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn9523(m, g)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4192(m, d, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	i = Fn9571(m, X&-8+24)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if a4 == 1 {
		goto y
	}
	s = Y
	t = p
	H = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	J = a9
d:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(i+J+16))) = uint8(ba)
	m.StepsLeft = b - 1
	Fn9523(m, p)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if af&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn9618(m, 3, 8507746, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn9618(m, 4, 8996413, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn9618(m, 5, 8995801, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
l:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = aD ^ 106
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aE)
	x = 1
	u = u + x
	v = v + x
	w = w - x
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	if K&1 != 0 {
		o = z
		goto c
	}
	L = z << 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	A = L
	goto n
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	base.MemoryCopy(m, l, aJ, Q)
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = 16711935
	*(*int32)(unsafe.Add(a, uint32(l+R))) = base.I32_rotr(h, int32(24))&S | base.I32_rotr(h&S, int32(8))
	m.StepsLeft = b - 1
	Fn4196(m, e, d, f, g, l, R+4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4196(m, e, d, f, k, e, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if T != 0 {
		goto B
	}
C:
	C = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if C < aN {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G != 0 {
		goto F
	}
G:
	h = h + 1
	goto q
B:
	base.MemoryCopy(m, n, e, T)
	goto C
E:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4196(m, e, d, f, g, e, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4196(m, e, d, f, k, e, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = n
	D = aS
	E = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		C = C + 1
		goto D
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aV)
	F = 1
	q = q + F
	D = D - F
	E = E + F
	goto H
F:
	base.MemoryCopy(m, p+G*(h-1), n, G)
	goto G
s:
	base.MemoryFill(m, g, int32(0), U)
	goto t
u:
	base.MemoryFill(m, k, int32(0), V)
	goto v
w:
	base.MemoryFill(m, l, int32(0), W)
	goto x
y:
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		J = r
		goto d
	}
	base.MemoryCopy(m, Y, p, r)
	J = r
	goto d
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>4))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	I = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7&15)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(s+I))) = uint8(a8)
	s = s + 2
	t = t + I
	H = H - I
	goto z
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bg, c, bh, f, aj, ak, bi, t, al, bj, u, am, v, bk, w int32
	var bl, bm, an, bn, ao, ap, aq, bo, bp, ar, g, x, as, y, bq, z int32
	var br, bs, at, bt, au, av, aw, ax, bu, A, bv, bw, bx, d, h, i int32
	var B, ay, by, az, aA, bz, C, aB, D, bA, E, bB, bC, aC, bD, aD int32
	var aE, aF, bE, bF, aG, j, F, aH, G, bG, H, bH, bI, aI, bJ, aJ int32
	var aK, aL, aM, bK, aN, aO, aP, I, aQ, J, K, L, k, aR, N, O int32
	var aS, P, aT, Q, R, S, l, aU, T, U, aV, V, aW, W, X, Y int32
	var n, aX, Z, aa, ab, e, o, ac, bL, bM, bN, p, aY, aZ, bO, a0 int32
	var a1, bP, ad, a2, ae, bQ, af, bR, bS, a3, bT, a4, a5, a6, bU, bV int32
	var a7, q, ag, a8, ah, bW, ai, bX, bY, a9, bZ, ba, bb, bc, bd, b0 int32
	var be, bf, r int32
	_, _, _, _, _, _, _ = bl, br, bB, bH, bL, bR, bX
	s = 0
	bg = m.G0
	c = bg - 48
	m.G0 = c
	m.StepsLeft = b - 1
	bh = Fn26283(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn11430(m, l1, l2, bh)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto h
	}
	aP = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if base.B2i32(I == aP)|base.B2i32(I != aQ) != 0 {
		N = I
		O = aQ
		goto c
	}
	J = l2 + 1
	K = 8451835
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if k == 0 {
		N = k
		O = L
		goto c
	}
	aR = 1
	if k == L {
		J = J + aR
		K = K + aR
		goto i
	}
	N = k
	O = L
c:
	if N-O != 0 {
		goto j
	}
	aS = 15
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(P == 0)|base.B2i32(P != aT) != 0 {
		T = P
		U = aT
		goto d
	}
	Q = l2 + 1
	R = 8668606
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if l == 0 {
		T = l
		U = S
		goto d
	}
	aU = 1
	if l == S {
		Q = Q + aU
		R = R + aU
		goto l
	}
	T = l
	U = S
d:
	if T-U != 0 {
		goto m
	}
	aV = 3
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(V == 0)|base.B2i32(V != aW) != 0 {
		Z = V
		aa = aW
		goto e
	}
	W = l2 + 1
	X = 8686967
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if n == 0 {
		Z = n
		aa = Y
		goto e
	}
	aX = 1
	if n == Y {
		W = W + aX
		X = X + aX
		goto o
	}
	Z = n
	aa = Y
e:
	if Z-aa != 0 {
		goto p
	}
	ab = 15
q:
	e = s
	o = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == ab {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	ac = c + 16
	m.StepsLeft = b - 1
	bL = Fn9301(m, ac, 30, 8813758, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bN = Fn26283(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn11430(m, l1, ac, bN)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto s
	}
	be = o
t:
	e = e + 1
	o = be
	goto r
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return r
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aj == 10 {
		goto u
	}
	t = f
	al = aj
v:
	switch al&255 - 6 {
	case 0:
		goto w
	case 1:
	default:
		r = -1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+20))
	d = bw
	h = s
	i = bx
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if B != 0 {
		goto y
	}
	aN = h
z:
	d = d + (bv<<1&8 ^ 24)
	h = aN
	i = i - 1
	goto x
w:
	m.StepsLeft = b - 1
	Fn4729(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = am + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(bk) {
		ao = u
		ap = am
		aq = v
		goto B
	}
	w = v
C:
	m.StepsLeft = b - 1
	bl = Fn11962(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an
	ap = bn
	aq = w
B:
	bo = 95
	*(*uint8)(unsafe.Add(a, uint32(ao+ap)+16)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto D
	}
	z = g
E:
	m.StepsLeft = b - 1
	br = Fn11962(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = z
	av = bt
	aw = at
F:
	if g != 0 {
		goto G
	}
H:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = au
	r = 0
	goto b
u:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	t = ak + 8
	al = bi
	goto v
a:
	m.StepsLeft = b
	return 0
A:
	w = 1
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = as + g
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bq) {
		au = y
		av = as
		aw = x
		goto F
	}
	z = y
	goto E
G:
	ax = 16
	base.MemoryCopy(m, av+aw+ax, ar+ax, g)
	goto H
I:
	if i != 0 {
		goto J
	}
	aO = 0
K:
	r = aO
	goto b
g:
	goto I
y:
	if B == 10 {
		goto L
	}
	az = d
	aA = B
M:
	if aA&255 != 6 {
		goto g
	}
	if h == 0 {
		goto N
	}
O:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aB + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bA) {
		aD = D
		aE = C
		aF = aB
		goto Q
	}
	E = D
R:
	m.StepsLeft = b - 1
	bB = Fn11962(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = E
	aE = aC
	aF = bD
Q:
	bE = 95
	*(*uint8)(unsafe.Add(a, uint32(aE+aF)+16)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = aD
	aG = *(*int32)(unsafe.Add(a, uint32(az)))
	j = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto S
	}
	H = j
T:
	m.StepsLeft = b - 1
	bH = Fn11962(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = aI
	aK = H
	aL = bJ
U:
	if j != 0 {
		goto V
	}
W:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = aK
	aN = h + 1
	goto z
L:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	az = ay + 8
	aA = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn4729(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto O
P:
	E = 1
	goto R
S:
	aH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aH + j
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bG) {
		aJ = F
		aK = G
		aL = aH
		goto U
	}
	H = G
	goto T
V:
	aM = 16
	base.MemoryCopy(m, aJ+aL+aM, aG+aM, j)
	goto W
J:
	aO = -1
	goto K
j:
	aS = aP
	goto k
m:
	aV = aS
	goto n
p:
	ab = aV
	goto q
X:
	if uint32(e) < uint32(ab) {
		goto Y
	}
	bf = 0
Z:
	r = bf
	goto b
f:
	goto X
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aY == 10 {
		goto aa
	}
	a0 = p
	a1 = aY
ab:
	if a1&255 != 6 {
		goto f
	}
	if o == 0 {
		goto ac
	}
ad:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = a2 + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(bQ) {
		a4 = ae
		a5 = ad
		a6 = a2
		goto af
	}
	af = ae
ag:
	m.StepsLeft = b - 1
	bR = Fn11962(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = af
	a5 = a3
	a6 = bT
af:
	bU = 95
	*(*uint8)(unsafe.Add(a, uint32(a5+a6)+16)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto ah
	}
	ai = q
ai:
	m.StepsLeft = b - 1
	bX = Fn11962(m, l0, ai, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = a9
	bb = ai
	bc = bZ
aj:
	if q != 0 {
		goto ak
	}
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bb
	be = o + 1
	goto t
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	a0 = aZ + 8
	a1 = bO
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4729(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ad
ae:
	af = 1
	goto ag
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = a8 + q
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(bW) {
		ba = ag
		bb = ah
		bc = a8
		goto aj
	}
	ai = ah
	goto ai
ak:
	bd = 16
	base.MemoryCopy(m, ba+bc+bd, a7+bd, q)
	goto al
Y:
	bf = -1
	goto Z
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, c, D, al, E, v, w, F, x, y, G, am, H, h, an int32
	var g, ao, z, i, n, I, s, J, A, ap, o, aq, K, ar, B, as int32
	var at, d, L, N, au, j, O, av, P, p, aw, ax, ay, az, aA, Q int32
	var R, aB, S, C, T, aC, U, aD, aE, aF, aG, V, aH, W, aI, X int32
	var aJ, e, Y, k, q, Z, aa, aK, aL, aM, aN, ab, t, aO, aP, aQ int32
	var aR, ac, aS, aT, aU, aV, aW, l, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var ad, a5, a6, a7, a8, a9, ba, bb, ae, bc, af, bd, ag, ah, be, ai int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aj, bq, br, bs, u int32
	var bt, bu, r int32
	_, _ = aP, aY
	f = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if l2 == f {
		r = f
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D == 0 {
		r = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D
	v = 1
	w = l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E & 255
	if F != 0 {
		goto k
	}
	H = v << 1
	m.StepsLeft = b - 1
	h = Fn3479(m, H, 4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if h == 0 {
		r = f
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn3479(m, H, 4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
m:
	u = 0
f:
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if g == 0 {
		r = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	r = u
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
k:
	x = al
	y = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if G == 0 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
		E = am
		v = y
		w = w + 1
		goto j
	}
	x = x + 1
	y = y + base.B2i32(F == G)
	goto n
a:
	m.StepsLeft = b
	return 0
l:
	z = l2
	i = 0
	n = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = c + 24
	if z != 0 {
		A = z
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		A = J
		goto g
	}
	d = 0
e:
	if d != 0 {
		goto p
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aB != 0 {
		goto q
	}
	S = 75655716
r:
	C = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 0
	if base.B2i32(T <= C)&base.B2i32(uint32(n) <= uint32(C<<1)) == T {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch U {
	case 0:
		e = 22940036
		goto c
	case 1:
		goto t
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	m.StepsLeft = b - 1
	V = Fn5594(m, h, g, n, aF, U, aG, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if V != 0 {
		e = V
		goto c
	}
	W = 22940036
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aI != 1 {
		e = W
		goto c
	}
	X = 0
	m.StepsLeft = b - 1
	Fn9110(m, X, 2, 8666899, X)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = W
c:
	Y = -2
	k = h
	q = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = Y + 2
	if uint32(n) <= uint32(Z) {
		u = e
		goto f
	}
	if e == 22940036 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 22940036 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	ab = c + 16
	m.StepsLeft = b - 1
	t = Fn5876(m, aK, aL, e, aa, aM, aN, ab)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 75567744
	aQ = *(*int32)(unsafe.Add(a, _consts[54]))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[54])) = aQ + aR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ac = 4
	aS = *(*int32)(unsafe.Add(a, uint32(k+ac)))
	aT = *(*int32)(unsafe.Add(a, uint32(q+ac)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	l = Fn5876(m, aS, aT, e, aU, aV, aW, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 75567744
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[54])) = aZ + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	a2 = Fn9581(m, l+16, a1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = t + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a4, ad, c+28, a5, c+20)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto v
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ae&64 != 0 {
		goto i
	}
	if ae&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9523(m, t)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if af&64 != 0 {
		goto d
	}
	if af&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn9523(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
d:
	aj = 8
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn9523(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[56]))
	if bs == 0 {
		Y = Z
		k = k + aj
		q = q + aj
		goto u
	}
	goto m
g:
	m.StepsLeft = b - 1
	ap = Fn26290(m, A, I)
	a = m.M
	b = m.StepsLeft
	o = ap + A
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ar = Fn26278(m, o, I)
	a = m.M
	b = m.StepsLeft
	B = ar + o
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	d = o
	goto e
z:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	d = K
	goto e
A:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
	d = o
	goto e
p:
	L = 61
	m.StepsLeft = b - 1
	N = Fn26275(m, d, L)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if au == L {
		goto B
	}
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	O = i + g
	if j != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	az = Fn26283(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aA = Fn8368(m, d, d, az)
	a = m.M
	b = m.StepsLeft
	Q = i + h
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 9104265
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(i+g))) = aA
	R = 0
E:
	*(*int32)(unsafe.Add(a, uint32(O+4))) = R
	z = 0
	i = i + 8
	n = n + 2
	goto o
B:
	j = N
	goto C
D:
	m.StepsLeft = b - 1
	av = Fn8368(m, d, d, j-d)
	a = m.M
	b = m.StepsLeft
	P = i + h
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	*(*int32)(unsafe.Add(a, uint32(O))) = av
	p = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(P+4))) = p
	m.StepsLeft = b - 1
	ax = Fn26283(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn8368(m, p, p, ax)
	a = m.M
	b = m.StepsLeft
	R = ay
	goto E
q:
	S = 75656624
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 9001526, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = f
	goto f
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	e = aE
	goto c
h:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = 4
	be = *(*int32)(unsafe.Add(a, uint32(k+ah)))
	ai = q + ah
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	bg = Fn9581(m, be, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bg
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bk = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bi, ag, c+28, bj, c+20)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn9234(m, ag, bn, bo, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn9234(m, ad, a9, ba, l1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn26296(m, t)
	a = m.M
	b = m.StepsLeft
	goto i
y:
	m.StepsLeft = b - 1
	Fn26296(m, l)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, ak, h, c, d, q, e, j, r, al, am, s, N, f, O, t int32
	var P, u, Q, i, R, g, S, v, T, k, U, w, V, x, y, W int32
	var z, X, l, Y, A, Z, B, an, C, D, n, aa, E, F, G, H int32
	var ab, ac, I, ad, o, ae, J, af, K, ao, p, ag, ah, ai, aj, ap int32
	var aq int32
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = L + ak
	c = l2
	d = L
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(h) <= uint32(d))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(c)) == 0 {
		goto n
	}
	P = c
	u = d
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - u
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.StepsLeft = b
	return (P - l2) >> 2
b:
	c = c + 4
	d = Q
	goto a
e:
	c = c + 4
	d = q
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto e
q:
	Q = d + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((i-127)&255) <= 161 {
		goto r
	}
	switch O - 2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	ag = f*94 + i - 3102
	if uint32(ag) <= 7840 {
		goto u
	}
g:
	ai = -1
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	goto b
n:
	q = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if e < 0 {
		goto p
	}
	if e == 27 {
		goto w
	}
	f = e & 255
	if base.B2i32(e == 127)|base.B2i32(uint32(e) < 33) != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O == 0 {
		goto f
	}
	if q != h {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
h:
	P = t
	u = h
	goto o
w:
	if h-q <= 1 {
		goto x
	}
	j = d + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch al - 36 {
	case 0:
		goto y
	default:
	case 4:
		goto z
	}
	N = d + 2
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	c = c + 4
	d = N
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	c = c + 4
	d = j
	goto a
z:
	if r != 66 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = j
	goto a
y:
	if r != 40 {
		goto C
	}
	if j == h {
		goto B
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	s = d + 4
	switch am - 80 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		N = s
		goto A
	}
C:
	if r != 66 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = j
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = s
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = s
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto b
F:
	aj = x << 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+uint32(_consts[57]))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+uint32(_consts[58]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	c = c + 8
	d = Q
	goto a
t:
	D = f - 33
	if base.B2i32(f&124 == 44)|base.B2i32(109 < uint32(e))|base.B2i32(D == 7)|base.B2i32(D != 1)&base.B2i32(uint32(e) < 38) == 0 {
		p = -1
		goto c
	}
	n = -52
	aa = e
	E = -5701 - (i + f*94)
	F = f*188 + i<<1 + 22623930
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		H = aa
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[59]))))
	if D == G {
		H = G
		goto j
	}
	n = n + 2
	aa = G
	E = E - 94
	F = F + 188
	goto G
s:
	R = 8
	g = f<<(uint(R)%32) | i
	S = 0
	if base.B2i32(base.B2i32(uint32(g-9335) < 5)|base.B2i32(uint32(g-9591) < uint32(R))|(base.B2i32(g == 9848)|base.B2i32(g == 11076))|base.B2i32(g&32632 == 11080) == S)&base.B2i32(1 < uint32(g-11109)) == S {
		goto H
	}
I:
	y = f*94 + i - 3135
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[60]))))
	if W != 0 {
		C = W
		goto d
	}
	z = 303
	X = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z <= l {
		goto L
	}
	Y = l + (z - 1)
	A = int32(uint32(Y) >> 1)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y&-2)+uint32(_consts[61]))))
	if y < Z {
		goto M
	}
	if uint32(y) <= uint32(Z) {
		B = A
		goto k
	}
	l = A + 1
	goto K
H:
	v = 25
	T = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v <= k {
		goto P
	}
	U = k + (v - 1)
	w = int32(uint32(U) >> 1)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U&-2)+uint32(_consts[62]))))
	if g < V {
		goto Q
	}
	if uint32(g) <= uint32(V) {
		x = w
		goto l
	}
	k = w + 1
	goto O
R:
	if 0 <= x {
		goto F
	}
	goto I
l:
	goto R
P:
	x = -1
	goto l
Q:
	v = w
	T = k
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto b
S:
	if B < 0 {
		goto T
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[63]))))
	C = an | 131072
	goto d
k:
	goto S
L:
	B = -1
	goto k
M:
	z = A
	X = l
	goto J
T:
	C = -1
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto b
U:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(F+H*-188))))
	if ab != 0 {
		p = ab
		goto c
	}
	ac = H*-94 - E
	I = 303
	ad = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I <= o {
		goto X
	}
	ae = o + (I - 1)
	J = int32(uint32(ae) >> 1)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae&-2)+uint32(_consts[61]))))
	if ac < af {
		goto Y
	}
	if uint32(ac) <= uint32(af) {
		K = J
		goto m
	}
	o = J + 1
	goto W
j:
	goto U
Z:
	if K < 0 {
		p = -1
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[63]))))
	p = ao | 131072
	goto c
m:
	goto Z
X:
	K = -1
	goto m
Y:
	I = J
	ad = o
	goto V
u:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[64]))))
	if ah != 0 {
		ai = ah
		goto v
	}
	goto g
	goto g
}
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var A, d, B, C, D, E, k, i, n, r, a, j, g, F, h, G int32
	var H, o, p, s, t, u, v, I, J, l, f, w, K, L, N, O int32
	var P, Q, R, S, x, e, T, U, y, z, V, q int32
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = B
	C = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = C
	m.StepsLeft = c - 1
	D = Fn5590(m, l2, d+12, d+8, l1)
	b = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D != 0 {
		goto e
	}
	k = l0
	i = l1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = J
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = q
	k = r
	i = n
	goto g
a:
	m.StepsLeft = c - 1
	T = Fn5590(m, l2, d+12, d+8, i+1)
	b = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if T != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = 8
	V = e<<(uint(z)%32) | int32(uint32(e&65280)>>(uint(z)%32))
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(V)
	q = y + 2
	goto f
l:
	e = 41285
	goto a
m:
	if 128 < uint32(f) {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(f)
	q = x + 1
	goto f
h:
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = L
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = N
	m.StepsLeft = c - 1
	Fn5877(m, a, 3884, l2)
	b = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = P
	Q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = Q
	m.StepsLeft = c - 1
	R = Fn5590(m, l2, d+12, d+8, n)
	b = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	if R == 0 {
		k = r
		i = n
		goto g
	}
	goto e
b:
	if f != 0 {
		goto m
	}
	if a != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(K)
	q = w + 1
	goto f
i:
	if base.B2i32(a == 1025)|base.B2i32(uint32(a-162) < 2)|(base.B2i32(uint32(a-1044) < 9)|base.B2i32(uint32(a-1059) < 45))|(base.B2i32(a == 1105)|base.B2i32(a == 8226)|(base.B2i32(a == 8254)|base.B2i32(a == 8764)))|(base.B2i32(a == 9737)|base.B2i32(uint32(a-9312) < 30)|(base.B2i32(a == 9793)|base.B2i32(a == 12293))|(base.B2i32(a == 65380)|base.B2i32(uint32(a-12330) < 214))) != 0 {
		goto h
	}
	switch a - 65504 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		f = l
		goto b
	case 3:
		goto p
	default:
	}
	switch a - 8853 {
	case 0:
		goto q
	case 1, 2, 3:
		f = l
		goto b
	case 4:
		goto r
	default:
	}
	if a == 175 {
		goto s
	}
	if a == 65374 {
		goto t
	}
	if a == 8231 {
		goto l
	}
	if a != 8725 {
		goto u
	}
	e = 41537
	goto a
k:
	n = i - 1
	r = k + 4
	a = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(a) <= 1105 {
		goto v
	}
	j = a << 1
	if uint32(a+-8192) <= 1602 {
		g = j + 22858912
		goto c
	}
	if uint32(a-12032) <= 1237 {
		g = j + 22854448
		goto c
	}
	if uint32(a-19712) <= 21156 {
		g = j + 22841568
		goto c
	}
	if uint32(a-64000) <= 13 {
		g = j + 22795312
		goto c
	}
	if 485 < uint32(a-65024) {
		goto w
	}
	g = j + 22793296
c:
	F = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	l = F
	goto i
w:
	if 6216 < uint32(a-57344) {
		l = 0
		goto i
	}
	h = -40
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h == 0 {
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint32(h)+uint32(_consts[65]))))
	if uint32(a&65535) <= uint32(G) {
		goto j
	}
	h = h + 8
	goto x
v:
	g = a<<1 + 22873072
	goto c
y:
	H = int32(*(*uint16)(unsafe.Add(b, uint32(h)+uint32(_consts[66]))))
	o = a - H
	p = int32(*(*uint16)(unsafe.Add(b, uint32(h)+uint32(_consts[67]))))
	if p&255 == 64 {
		goto z
	}
	f = p + o
	goto b
j:
	goto y
z:
	s = 157
	t = base.I32_div_s(o, s)
	u = o - t*s
	if 62 < u {
		goto A
	}
	v = 64
B:
	f = (p+t<<8)&-256 | (v + u)
	goto b
A:
	v = 98
	goto B
C:
	e = 41470
	goto a
p:
	e = 41411
	goto a
o:
	e = 41543
	goto a
n:
	e = 41542
	goto a
t:
	e = 41443
	goto a
D:
	e = 41536
	goto a
E:
	e = 41538
	goto a
F:
	e = 41294
	goto a
G:
	e = 41306
	goto a
r:
	e = 41459
	goto a
q:
	e = 41458
	goto a
s:
	e = 41410
	goto a
u:
	if a == 9588 {
		goto G
	}
	if a == 65105 {
		goto F
	}
	if a == 65128 {
		goto E
	}
	if a == 65295 {
		goto C
	}
	if a == 65340 {
		goto D
	}
	if a != 717 {
		f = l
		goto b
	}
	e = 41413
	goto a
}
func Fn6045(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, r, e, U, x, V, W, X, Y, f, Z, y, aa, ab, ac, c int32
	var d, ad, z, ae, af, ag, p, A, ah, B, ai, aj, s, g, ak, C int32
	var al, am, an, ao, h, ap, D, aq, ar, as, at, au, E, av, aw, w int32
	var ax, ay, q, F, az, G, aA, aB, t, i, aC, H, aD, aE, aF, aG int32
	var j, aH, I, aI, aJ, aK, aL, u, k, aM, J, aN, aO, aP, aQ, l int32
	var aR, K, aS, aT, aU, aV, v, n, aW, L, aX, aY, aZ, a0, o, a1 int32
	var N, a2, a3, a4, a5 int32
	var O, P, Q, R, S int64
	_, _ = af, ax
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto p
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F&64 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	if G != 0 {
		goto c
	}
	if F&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9523(m, q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB != 0 {
		goto t
	}
u:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL != 0 {
		goto v
	}
w:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aV != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto n
p:
	r = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11377(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn9647(m, r)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11377(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(r))) = O
	goto n
z:
	m.StepsLeft = b - 1
	Fn11805(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
A:
	m.StepsLeft = b - 1
	Fn11805(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		m.StepsLeft = b
		return
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto B
	}
C:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if A&64 != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	B = ah - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	if B != 0 {
		goto f
	}
	if A&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn9523(m, p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto o
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	af = Fn14169(m, z, ae+16, d, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn26296(m, p)
	a = m.M
	b = m.StepsLeft
	goto f
E:
	s = d + 8
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	C = ak - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11377(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn9647(m, s)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ar&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11377(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	goto F
G:
	m.StepsLeft = b - 1
	Fn11805(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
H:
	m.StepsLeft = b - 1
	Fn11805(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
q:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	ax = Fn14155(m, E, av+16, aw, 1, c, w, w, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn26296(m, q)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	t = c + 12
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	H = aC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aE&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11377(m, i)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn9647(m, t)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	I = aH - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aJ&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11377(m, j)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(t))) = Q
	goto u
I:
	m.StepsLeft = b - 1
	Fn11805(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
J:
	m.StepsLeft = b - 1
	Fn11805(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto j
v:
	u = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	J = aM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J == 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aO&-1008 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11377(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn9647(m, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	K = aR - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aT&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11377(m, l)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(u))) = R
	goto w
K:
	m.StepsLeft = b - 1
	Fn11805(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto k
L:
	m.StepsLeft = b - 1
	Fn11805(m, l)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
x:
	v = c + 52
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if n == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	L = aW - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L == 0 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aY&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11377(m, n)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn9647(m, v)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	N = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a3&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(v))) = S
	goto y
M:
	m.StepsLeft = b - 1
	Fn11805(m, n)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto m
N:
	m.StepsLeft = b - 1
	Fn11805(m, o)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, d, g, v, bd, be, aw, bf, j, Z, bg, bh, bi, ax, ay, bj int32
	var bk, w, x, bl, bm, az, bn, y, bo, bp, aA, bq, br, bs, aB, bt int32
	var bu, bv, bw, c, bx, k, by, bz, q, bA, e, aC, h, C, bB, aD int32
	var D, aa, E, bC, aE, F, ab, G, bD, ac, H, ad, I, bE, aF, aG int32
	var l, n, z, bF, J, ae, bG, aH, aI, aJ, aK, af, aL, ag, r, s int32
	var K, aM, bH, aN, aO, L, aP, N, i, O, bI, P, ah, Q, bJ, R int32
	var ai, S, bK, aQ, T, aj, U, bL, aR, o, p, A, bM, V, ak, bN int32
	var aS, aT, aU, aV, al, aW, am, t, u, W, aX, bO, aY, aZ, an, ao int32
	var bP, a0, bQ, bR, bS, B, bT, a1, bU, bV, bW, bX, a2, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, a3, b7, b8, ap, aq, b9, a4, ar, a5, X int32
	var Y, ca, a6, cb, cc, a7, as, a8, at, au, cd, ce, cf, cg, av, ch int32
	var ci, cj, ck, cl, a9, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var ba, cx, cy, cz, cA, cB, f, bb int32
	_, _, _, _, _, _, _, _, _ = bv, bW, b2, b6, b7, ch, ck, cs, cv
	bc = m.G0
	d = bc - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	g = -1
	v = l0 + 16
	m.StepsLeft = b - 1
	bd = Fn9096(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn9465(m, v, 8825792, 18, d+60, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aw != 0 {
		goto r
	}
	if j == 0 {
		goto g
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if br&64 != 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = bs - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9523(m, j)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
g:
	if l2 != 0 {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bu&1 == 0 {
		goto h
	}
	if l3&8 == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	m.StepsLeft = b - 1
	bv = Fn12083(m, l5, 0, 8399817, d+48)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = g
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
r:
	if j != 0 {
		goto s
	}
	Z = l0
t:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	bh = Fn6212(m, aw, Z+16, bg, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if y == 0 {
		f = g
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bo&64 != 0 {
		f = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = bp - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, y)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = g
	goto b
s:
	Z = j
	goto t
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+236)))
	if ay&128 == 0 {
		goto v
	}
w:
	bk = ay | 4
	*(*uint16)(unsafe.Add(a, uint32(ax)+236)) = uint16(bk)
x:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if x == w {
		f = w
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bl&64 != 0 {
		f = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	az = bm - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		f = w
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, x)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = w
	goto b
v:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bj&1 != 0 {
		goto x
	}
	goto w
h:
	m.StepsLeft = b - 1
	c = Fn9579(m, 1, 240)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn9093(m, v, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if k == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	q = Fn26283(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bA = Fn26283(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn26271(m, k, 47, bA+1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto i
	}
	aC = q + k
	h = aC - e
	C = 0
	if base.B2i32(e&3 == C)|base.B2i32(h == C) == C {
		goto z
	}
	l = e
	n = h
	z = base.B2i32(h != C)
e:
	if z == 0 {
		goto j
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(46 == bF)|base.B2i32(uint32(n) < 4) == 0 {
		goto A
	}
	aL = l
	ag = n
B:
	if ag == 0 {
		goto j
	}
	r = aL
	s = ag
c:
	K = r
	aM = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 46 == bH {
		goto D
	}
	aN = 1
	aO = aM - aN
	if aO != 0 {
		K = K + aN
		aM = aO
		goto C
	}
j:
	L = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	if e == L {
		goto F
	}
	ao = L
G:
	if ao == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC - ao
i:
	m.StepsLeft = b - 1
	Fn11433(m, c+36, 112, 4229, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	a0 = 0
	m.StepsLeft = b - 1
	Fn11433(m, c+124, 4, a0, a0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+236)))
	m.StepsLeft = b - 1
	Fn11433(m, c+80, 4, 0, int32(uint32(bR&256)>>8))
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn9571(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	a1 = B + 16
	if q != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(q+a1))) = uint8(bU)
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8990946
	m.StepsLeft = b - 1
	bW = Fn9301(m, c+20, 12, 8534156, d+32)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = a2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+236)))
	bZ = base.B2i32(l1 == a2) | bY&65522 | 12
	*(*uint16)(unsafe.Add(a, uint32(c)+236)) = uint16(bZ)
	m.StepsLeft = b - 1
	Fn6210(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	m.StepsLeft = b - 1
	b2 = Fn11465(m, 75568388, b1, d - -64)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if l2 != 0 {
		goto J
	}
	if l1 != 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m.StepsLeft = b - 1
	cy = Fn9581(m, ba+16, cx)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cy
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cB
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	f = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = g
	goto b
z:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bB == 46 {
		goto L
	}
	aD = 1
	D = h - aD
	aa = 0
	E = e + aD
	if base.B2i32(E&3 == aa)|base.B2i32(D == aa) != 0 {
		l = E
		n = D
		z = base.B2i32(D != aa)
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bC == 46 {
		r = E
		s = D
		goto c
	}
	aE = 2
	F = h - aE
	ab = 0
	G = e + aE
	if base.B2i32(G&3 == ab)|base.B2i32(F == ab) != 0 {
		l = G
		n = F
		z = base.B2i32(F != ab)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD == 46 {
		r = G
		s = F
		goto c
	}
	ac = 3
	H = h - ac
	ad = 0
	I = e + ac
	if base.B2i32(I&ac == ad)|base.B2i32(H == ad) != 0 {
		l = I
		n = H
		z = base.B2i32(H != ad)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bE == 46 {
		r = I
		s = H
		goto c
	}
	aF = 4
	aG = h - aF
	l = e + aF
	n = aG
	z = base.B2i32(aG != 0)
	goto e
L:
	r = e
	s = h
	goto c
A:
	J = l
	ae = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	aH = bG ^ 774778414
	aI = -2139062144
	if (16843008-aH|aH)&aI != aI {
		r = J
		s = ae
		goto c
	}
	aJ = 4
	aK = J + aJ
	af = ae - aJ
	if 3 < uint32(af) {
		J = aK
		ae = af
		goto M
	}
	aL = aK
	ag = af
	goto B
D:
	L = K
	goto E
F:
	aP = 1
	N = e + aP
	i = h - aP
	O = 0
	if base.B2i32(N&3 == O)|base.B2i32(i == O) == O {
		goto N
	}
	o = N
	p = i
	A = base.B2i32(i != O)
f:
	if A == 0 {
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(46 == bM)|base.B2i32(uint32(p) < 4) == 0 {
		goto O
	}
	aW = o
	am = p
P:
	if am == 0 {
		goto l
	}
	t = aW
	u = am
d:
	W = t
	aX = u
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 46 == bO {
		goto R
	}
	aY = 1
	aZ = aX - aY
	if aZ != 0 {
		W = W + aY
		aX = aZ
		goto Q
	}
l:
	an = 0
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	ao = an
	goto G
N:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bI == 46 {
		goto T
	}
	P = i - 1
	ah = 0
	Q = e + 2
	if base.B2i32(Q&3 == ah)|base.B2i32(P == ah) != 0 {
		o = Q
		p = P
		A = base.B2i32(P != ah)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bJ == 46 {
		t = Q
		u = P
		goto d
	}
	R = i - 2
	ai = 0
	bb = 3
	S = e + bb
	if base.B2i32(S&bb == ai)|base.B2i32(R == ai) != 0 {
		o = S
		p = R
		A = base.B2i32(R != ai)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bK == 46 {
		t = S
		u = R
		goto d
	}
	aQ = 3
	T = i - aQ
	aj = 0
	U = e + 4
	if base.B2i32(U&aQ == aj)|base.B2i32(T == aj) != 0 {
		o = U
		p = T
		A = base.B2i32(T != aj)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bL == 46 {
		t = U
		u = T
		goto d
	}
	aR = i - 4
	o = e + 5
	p = aR
	A = base.B2i32(aR != 0)
	goto f
T:
	t = N
	u = i
	goto d
O:
	V = o
	ak = p
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = bN ^ 774778414
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		t = V
		u = ak
		goto d
	}
	aU = 4
	aV = V + aU
	al = ak - aU
	if 3 < uint32(al) {
		V = aV
		ak = al
		goto U
	}
	aW = aV
	am = al
	goto P
R:
	an = W
	goto S
H:
	base.MemoryCopy(m, a1, k, q)
	goto I
J:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+236)))
	b5 = b4 | 192
	*(*uint16)(unsafe.Add(a, uint32(c)+236)) = uint16(b5)
	goto k
K:
	b6 = 75568436
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 0 {
		goto V
	}
	ap = a3
W:
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	a4 = *(*int32)(unsafe.Add(a, uint32(aq+(b9|ap)<<2)))
	if a4 == -1 {
		goto m
	}
	ar = a4 + aq
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if a5 == l1 {
		at = ar
		goto n
	}
	X = ar
	Y = a5
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if base.B2i32(Y == 0)|base.B2i32(ca != ap) != 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 != cb {
		goto o
	}
	m.StepsLeft = b - 1
	cc = Fn26270(m, Y+16, l1+16, a6)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		at = X
		goto n
	}
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if a7 == -1 {
		goto m
	}
	as = a7 + aq
	a8 = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if a8 != l1 {
		X = as
		Y = a8
		goto X
	}
	at = as
n:
	au = at
Y:
	if au == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	ce = Fn6271(m, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	av = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg + av
	m.StepsLeft = b - 1
	ch = Fn12083(m, l5, 4096, 8678775, d+av)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ck = Fn11490(m, 75568388, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = g
	goto b
p:
	a9 = l1 + 16
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	cn = Fn9581(m, a9, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	m.StepsLeft = b - 1
	cq = Fn11465(m, 75568436, l1, d - -64)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto k
	}
	if l3&8 != 0 {
		goto Z
	}
q:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cv = Fn11490(m, 75568388, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = g
	goto b
V:
	m.StepsLeft = b - 1
	b7 = Fn11993(m, l1)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = b8
	goto W
m:
	au = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	cs = Fn12083(m, l5, 0, 8692657, d)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, c, j, d, w, af, ag, x, ah, y, ai, aj, ak, al, am int32
	var an, q, z, ao, A, B, C, D, E, ap, aq, F, G, ar, as, at int32
	var H, I, k, r, e, au, av, aw, ax, ay, J, az, K, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, f, g, aJ, L, N, s, t, O, P, aK int32
	var aL, Q, l, R, n, S, aM, aN, aO, aP, aQ, aR, T, aS, aT, o int32
	var aU, aV, p, aW, U, V, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, W, ba, X, bb, bc, bd, be, h, Y, bf, bg, u, v int32
	var Z, bh, bi, bj, aa, ab, ac, ad, bk int32
	var bl, bm int64
	_, _, _, _ = am, aG, aO, a6
	i = 0
	ae = m.G0
	c = ae - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == i {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 76
	m.StepsLeft = b - 1
	ar = Fn9648(m, q, 8655043, c+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = at
	I = i
	k = 0
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H&16 != 0 {
		goto n
	}
	if r == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == g {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aJ&1 != 0 {
		goto p
	}
	Q = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(l == g)
	if l == g {
		n = R
		goto e
	}
	if l != 0 {
		Q = l
		goto q
	}
	n = R
e:
	S = n
r:
	if S != 0 {
		goto h
	}
	if l2 == 0 {
		goto s
	}
t:
	aN = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	aO = Fn10155(m, aN, 8607540, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	if w != 0 {
		goto u
	}
v:
	x = 0
	m.StepsLeft = b - 1
	Fn12108(m, x, 8466016, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	af = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ag = *(*int32)(unsafe.Add(a, _consts[71]))
	if af == ag {
		goto b
	}
	goto v
a:
	m.StepsLeft = b
	return
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	al = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	am = Fn10176(m, al, 0, 9027687, c+48)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn9611(m, aa, ab, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
l:
	if q == 0 {
		goto w
	}
	B = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 8 {
		goto x
	}
	D = B
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	E = q - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ap&8 != 0 {
		goto z
	}
	F = 0
A:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	if E != 0 {
		goto B
	}
	G = 0
C:
	H = y
	I = E
	k = G
	goto m
w:
	z = 1
	m.StepsLeft = b - 1
	Fn9610(m, z, -1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 0
	aa = z
	ab = A
	ac = A
	ad = i
	goto i
x:
	if C == 1 {
		D = 0
		goto y
	}
	aa = 9
	ab = 1
	ac = 19
	ad = B
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = aq
	goto A
B:
	G = l0 - -64
	goto C
c:
	m.StepsLeft = b - 1
	a8 = Fn6403(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W != 0 {
		goto D
	}
	X = 0
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j-12)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn10206(m, a8, X, bb, c+56, I, k, bc, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if be != 10 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y - 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	if Z&65280 == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
d:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj
	bm = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bm
	goto b
n:
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn10193(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn12102(m, 8192, 8551669, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	if J&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	goto c
G:
	m.StepsLeft = b - 1
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
o:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	aF = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	aG = Fn10176(m, aF, 0, 8466073, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
h:
	aQ = *(*int32)(unsafe.Add(a, _consts[72]))
	if f != aQ {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j-24))))
	if aR == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j-32)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if T == aT {
		goto c
	}
	o = T + 48
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	p = aV + 48
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = 8388608
	V = aW & U
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if V != aX&U {
		goto g
	}
	if V != 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if a2 == a3 {
		goto c
	}
g:
	if l2 == 0 {
		goto I
	}
J:
	a5 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	a6 = Fn10155(m, a5, 8697590, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if L == 0 {
		goto K
	}
	N = L + 1
	s = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = N - 1
	O = 0
	P = base.B2i32(t != O)
	if t == O {
		n = P
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+s)))
	if aL != g {
		N = t
		s = s + 4
		goto L
	}
	n = P
	goto e
K:
	S = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto t
H:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aY != aZ {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a0 == a1 {
		goto c
	}
	goto g
I:
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto J
D:
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	X = ba
	goto E
F:
	bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bl
	m.StepsLeft = b - 1
	Fn9567(m, h)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6749(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, c, ax, ay, az, aA, aB, aC, aD, aE, J, r, aF, aG, d int32
	var K, s, g, aH, aI, e, L, k, aJ, aK, t, u, N, O, P, v int32
	var Q, R, aL, aM, aN, aO, aP, aQ, w, x, S, aR, y, aS, T, U int32
	var V, aT, z, W, aU, aV, aW, A, aX, X, aY, h, Y, Z, aZ, a0 int32
	var aa, a1, ab, a2, a3, ac, a4, a5, a6, a7, ad, a8, B, ae, C, p int32
	var a9, ba, bb, af, bc, ag, ah, ai, aj, bd, be, bf, bg, l, bh, bi int32
	var ak, bj, bk, bl, bm, al, bn, i, D, E, am, bo, F, bp, an, ao int32
	var ap, bq, G, aq, ar, as, br, at, H, bs, bt, bu, bv, au, q, bw int32
	var av, bx, by, bz, n, bA, j, bB, aw, bC, bD, bE, bF, I, bG, bH int32
	var bI int32
	_, _, _, _ = aZ, a5, ba, bH
	o = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + -12
	m.StepsLeft = b - 1
	ay = Fn9648(m, ax, 8827927, f+-16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[73]))
	if aA == 2 {
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aC != 1 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aD&1 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6720(m, 8444437)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn6722(m, 8, 8676116)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if J == 0 {
		av = o
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d = aG
	K = o
	s = aF
	g = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		av = g
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aH&4 != 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = aI
	L = d + 24
u:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 0 {
		i = g
		goto c
	}
	if e == 0 {
		goto v
	}
	if base.B2i32(int32(1)<<(uint(k)%32)&92 == 0)|base.B2i32(6 < uint32(k)) != 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aK != 14 {
		goto h
	}
	t = e + 16
	u = 8693445
	N = 14
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O == P {
		goto y
	}
	R = O - P
z:
	if R != 0 {
		goto h
	}
	switch k - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	m.StepsLeft = b - 1
	aL = Fn11853(m, d, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	A = aL
i:
	i = base.B2i32(0 < A)
c:
	d = L
	K = e
	s = s - 1
	g = i
	goto s
g:
	m.StepsLeft = b - 1
	Fn6721(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[73]))
	if by != 2 {
		goto C
	}
	if av != 0 {
		goto D
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
w:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	if E == D {
		G = D
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bo == 1 {
		ap = am
		goto l
	}
	m.StepsLeft = b - 1
	F = Fn10190(m, E)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch bp - 1 {
	case 0:
		ap = F
		goto l
	case 1:
		goto E
	default:
		G = D
	}
k:
	aq = G
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ar == 10 {
		goto G
	}
	at = d
	H = ar
H:
	switch H {
	case 0:
		au = 8631063
		goto m
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	bv = Fn9606(m, H)
	a = m.M
	b = m.StepsLeft
	q = bv
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	m.StepsLeft = b - 1
	Fn12110(m, 8610827, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
t:
	e = K
	L = d + 16
	goto u
v:
	m.StepsLeft = b - 1
	Fn9618(m, 1, 8661238, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	if k == 6 {
		goto L
	}
	m.StepsLeft = b - 1
	X = Fn11866(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = X
	Y = X
M:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	Z = f + -8
	m.StepsLeft = b - 1
	aZ = Fn11962(m, Z, 7, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = aa + a1
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(ab)+19)) = a3
	ac = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 7
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(a4) <= 8 {
		goto N
	}
	ad = ac
O:
	a8 = 46
	*(*uint8)(unsafe.Add(a, uint32(ad+23))) = uint8(a8)
	B = 8
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = C + B
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(a9) <= uint32(p) {
		goto P
	}
	ag = B
	ah = ae
Q:
	if C != 0 {
		goto R
	}
S:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aj)+16)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bf = Fn11609(m, be, Y, 16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bh&64 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = bi - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, l)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
e:
	if bf == -1 {
		goto T
	}
U:
	if h == 0 {
		i = g
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bl&64 != 0 {
		i = g
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	al = bm - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		i = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = g
	goto c
y:
	v = 1
	Q = N - v
	if Q != 0 {
		t = t + v
		u = u + v
		N = Q
		goto x
	}
	R = 0
	goto z
A:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aW
	goto i
B:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aO = Fn11915(m, aN, f+-8, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 4 {
		goto V
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	if x == w {
		z = w
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aR == 1 {
		V = S
		goto o
	}
	m.StepsLeft = b - 1
	y = Fn10190(m, x)
	a = m.M
	b = m.StepsLeft
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch aS - 1 {
	case 0:
		V = y
		goto o
	case 1:
		goto W
	default:
		z = w
	}
n:
	W = z
X:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn12110(m, 8613978, f+-48)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = aQ
	goto i
o:
	aT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	z = aT + 16
	goto n
W:
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if T != 0 {
		goto Y
	}
	U = 8607164
Z:
	W = U
	goto X
Y:
	U = T + 16
	goto Z
L:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	Y = aX
	goto M
N:
	m.StepsLeft = b - 1
	a5 = Fn11962(m, Z, 8, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ad = a7
	goto O
P:
	m.StepsLeft = b - 1
	ba = Fn11962(m, f+-8, p, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = bc
	ah = af
	goto Q
R:
	ai = 16
	base.MemoryCopy(m, ag+ah+ai, e+ai, C)
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8796921, f+-32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto U
l:
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	G = bq + 16
	goto k
E:
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if an != 0 {
		goto aa
	}
	ao = 8607164
ab:
	aq = ao
	goto F
aa:
	ao = an + 16
	goto ab
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	at = as + 8
	H = br
	goto H
m:
	q = au
	goto d
J:
	au = 8679681
	goto m
I:
	q = 8694079
	goto d
K:
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	q = bu + 16
	goto d
C:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if bz != 10 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, _consts[80]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bA != 7 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bB) < 2 {
		goto ac
	}
	m.StepsLeft = b - 1
	aw = Fn11462(m, j)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bD&64 != 0 {
		I = aw
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bE - 1
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = bF
q:
	m.StepsLeft = b - 1
	Fn11497(m, I)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ac:
	I = j
	goto q
D:
	m.StepsLeft = b - 1
	bH = Fn6730(m, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, f, F, ad, ae, af, ag, s, G, t, H, d, g, I, ah int32
	var ai, aj, u, J, v, w, ak, al, am, i, an, K, L, N, ao, ap int32
	var aq, ar, x, y, as, at, au, av, z, aw, ax, o, p, ay, O, P int32
	var e, h, az, A, Q, aA, R, aB, aC, aD, aE, S, B, q, aF, j int32
	var aG, T, U, V, aH, aI, aJ, aK, C, D, aL, aM, aN, aO, E, aP int32
	var aQ, aR, W, k, aS, X, Y, Z, aT, aU, aV, aa, l, n, aW, aX int32
	var r, aY, ab int32
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l3 != 0 {
		goto h
	}
	f = 64
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l3 != 0 {
		goto j
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	if l6 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	af = Fn9571(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	H = 1
	d = s
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	O = d
	P = g
q:
	e = O
	h = P
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(W) < uint32(h) {
		goto s
	}
	if l6 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aU + (l4 - aV)
	ab = 0
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
h:
	f = l4
	goto i
j:
	F = l4
	goto k
l:
	m.StepsLeft = b - 1
	ad = Fn9521(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		s = ad
		goto m
	}
a:
	m.StepsLeft = b
	return 0
e:
	if l6 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn9523(m, r)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
w:
	ab = -1
	goto u
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, l, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = n
	goto e
g:
	l = 8558972
	n = aa
	goto b
x:
	l = 8626918
	n = d
	goto b
y:
	l = 8542689
	n = e
	goto b
z:
	l = 8749455
	n = d
	goto b
n:
	O = s
	P = f
	goto q
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, c+20, c+8, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	switch ai - 1 {
	case 0:
		l = 8542689
		n = d
		goto b
	case 1:
		goto A
	case 2:
		goto z
	case 3:
		goto x
	default:
		o = d
		p = g
	case 5:
		goto B
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ay
	d = o
	g = p
	goto o
A:
	if g < 0 {
		goto C
	}
	y = g << 1
	if l6 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	au = Fn9572(m, d, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = au
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + g
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + (ax - d)
	o = z
	p = y
	goto c
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == 0 {
		o = d
		p = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		o = d
		p = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if 127 < uint32(v) {
		aa = d
		goto g
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + w
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = v + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*uint8)(unsafe.Add(a, uint32(v+t))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J - w
	al = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	o = d
	p = g
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn9333(m, l1, d, g-am, 1, l6)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 0 {
		r = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != K {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aq = Fn9571(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = aq
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	o = x
	p = f
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L != 0 {
		goto J
	}
	N = l2
K:
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	goto G
J:
	N = L
	goto K
H:
	m.StepsLeft = b - 1
	ao = Fn9521(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
	goto I
D:
	m.StepsLeft = b - 1
	as = Fn9578(m, d, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = as
	goto E
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aD = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, c+28, c+12, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = aD
M:
	switch S - 1 {
	case 0:
		goto y
	case 1:
		goto N
	case 2:
		l = 8749455
		n = e
		goto b
	default:
	case 5:
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aR != 0 {
		goto d
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
L:
	R = 0
	m.StepsLeft = b - 1
	aB = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, R, R, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = aB
	goto M
N:
	if h < 0 {
		goto Q
	}
	D = h << 1
	if l6 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	aN = Fn9572(m, e, D)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = aN
S:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP + h
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E + (aQ - e)
	e = E
	h = D
	goto d
O:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B == 0 {
		goto T
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 128 < uint32(q) {
		aa = e
		goto g
	}
	if q != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q + B
	goto P
T:
	l = 8505712
	n = e
	goto b
U:
	base.MemoryCopy(m, l0+12, B, q)
	goto V
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	j = Fn9333(m, l1, e, h-aF, 1, l6)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == 0 {
		r = e
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j != T {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aJ = Fn9571(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = aJ
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	e = C
	h = f
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U != 0 {
		goto aa
	}
	V = l2
ab:
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
	goto X
aa:
	V = U
	goto ab
Y:
	m.StepsLeft = b - 1
	aH = Fn9521(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = aH
	goto Z
R:
	m.StepsLeft = b - 1
	aL = Fn9578(m, e, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = aL
	goto S
s:
	m.StepsLeft = b - 1
	k = Fn9333(m, l1, e, h-W, 1, l6)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if k == 0 {
		r = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != X {
		goto ac
	}
ad:
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y != 0 {
		goto ae
	}
	Z = l2
af:
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	goto ad
ae:
	Z = Y
	goto af
t:
	m.StepsLeft = b - 1
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
v:
	m.StepsLeft = b - 1
	Fn26296(m, r)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn8236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ax, g, J, K, ay, x, az, aA, L, N, aB, y, f, z, aC int32
	var O, P, aD, aE, Q, R, S, T, U, V, W, aF, aG, A, aH, p int32
	var aI, B, d, aJ, X, C, D, Y, Z, aK, q, aa, aL, r, ab, aM int32
	var aN, aO, aP, aQ, h, k, aR, ac, aS, aT, aU, aV, s, aW, ad, aX int32
	var ae, c, aY, E, aZ, af, t, ag, F, ah, ai, a0, i, a1, j, l int32
	var a2, aj, a3, ak, al, a4, a5, am, a6, n, o, a7, an, a8, ao, a9 int32
	var ba, u, ap, bb, bc, bd, aq, be, bf, ar, bg, bh, e, bi, as, G int32
	var H, at, au, bj, v, av, bk, w, aw, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv int32
	I = 0
	ax = m.G0
	g = ax - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 15
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-3) <= 4294967293 {
		goto m
	}
	x = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 6 {
		goto n
	}
	L = 1
	m.StepsLeft = b - 1
	N = Fn9628(m, x, L)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if N != 0 {
		y = N
		goto e
	}
	T = 9
	U = x
	V = L
	W = 4
o:
	m.StepsLeft = b - 1
	Fn9611(m, T, V, 0, W, U)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	if base.B2i32(uint32(base.I32_popcnt(p)) < 2)|base.B2i32(14 < uint32(p)) == 0 {
		goto p
	}
	B = y + 16
	if p == 1 {
		goto q
	}
	ae = 0
	m.StepsLeft = b - 1
	c = Fn8231(m, B, f, ae, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == 2 {
		goto r
	}
	t = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = ag
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto t
	}
	ah = F - 1
	ai = ah + t
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a0 != 46 {
		F = ah
		goto s
	}
	i = ai
u:
	if i == 0 {
		goto v
	}
	j = ag + t + (i ^ -1)
	if E != 4 {
		goto w
	}
	m.StepsLeft = b - 1
	l = Fn9571(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aj = l + 16
	if j != 0 {
		goto x
	}
y:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+j))) = uint8(a3)
	ak = l
	al = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a4&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	if 4294967280 < uint32(A-16) {
		p = A
		goto f
	}
	m.StepsLeft = b - 1
	Fn9618(m, 2, 8478817, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = aG
	goto g
h:
	T = Q
	U = R
	V = S
	W = 0
	goto o
m:
	K = 1
	m.StepsLeft = b - 1
	Fn9610(m, K, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		Q = K
		R = I
		S = I
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if J == 1 {
		goto B
	}
	z = l0 - -64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 4 {
		goto C
	}
	P = 2
	m.StepsLeft = b - 1
	aD = Fn9635(m, z, g+12, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto A
	}
	Q = 9
	R = z
	S = P
	goto h
n:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aA
	goto e
B:
	p = 15
	goto f
C:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	A = O
	goto g
p:
	m.StepsLeft = b - 1
	Fn9618(m, 2, 8478772, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	d = Fn9581(m, B, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = 0
	if f == X {
		goto c
	}
	C = d + f
	D = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = D + (C - 1)
	if uint32(Y) < uint32(d) {
		goto E
	}
	Z = D - 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aK == 47 {
		D = Z
		goto D
	}
	q = Z
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = q + C
	if uint32(d) <= uint32(aa) {
		goto G
	}
	aN = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aN)
c:
	m.StepsLeft = b - 1
	h = Fn26283(m, d)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(h) {
		goto H
	}
	if h == 0 {
		goto I
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[81])))
	s = aV
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aW&64 != 0 {
		goto J
	}
	ad = 262
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
E:
	aQ = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aQ)
	goto c
L:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(d+(f+r)+1))) = uint8(aP)
	goto c
M:
	aO = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aO)
	goto c
G:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aL != 47 {
		q = q - 1
		goto F
	}
	r = q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = r + C
	if uint32(ab) < uint32(d) {
		goto M
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aM != 47 {
		goto L
	}
	r = r - 1
	goto N
H:
	m.StepsLeft = b - 1
	k = Fn9574(m, h, 1, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ac = k + 16
	if h != 0 {
		goto O
	}
P:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ac))) = uint8(aS)
	s = k
	goto i
O:
	base.MemoryCopy(m, ac, d, h)
	goto P
I:
	aT = *(*int32)(unsafe.Add(a, _consts[82]))
	s = aT
	goto i
J:
	ad = 6
	goto K
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aZ&64 != 0 {
		goto Q
	}
	af = 262
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	goto b
Q:
	af = 6
	goto R
j:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb == 8 {
		goto S
	}
	m.StepsLeft = b - 1
	bg = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	m.StepsLeft = b - 1
	e = Fn9581(m, B, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = 0
	if f == as {
		goto d
	}
	G = e + f
	H = as
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = H + (G - 1)
	if uint32(at) < uint32(e) {
		goto U
	}
	au = H - 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bj == 47 {
		H = au
		goto T
	}
	v = au
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = v + G
	if uint32(e) <= uint32(av) {
		goto W
	}
	bm = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bm)
d:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bq != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8713851, 8, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
k:
	m.StepsLeft = b - 1
	Fn9664(m, l1, 8714215, 8, u)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
aa:
	ao = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a9&64 == ao {
		goto ab
	}
ac:
	u = c
	ap = ao
	goto j
w:
	n = i - t
	m.StepsLeft = b - 1
	o = Fn9571(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	an = o + 16
	if n != 0 {
		goto ad
	}
ae:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+an))) = uint8(a8)
	u = o
	ap = j
	goto j
t:
	i = 0
	goto u
v:
	if E != 4 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[82]))
	ak = a1
	al = 6
	goto z
x:
	base.MemoryCopy(m, aj, i+1, j)
	goto y
ad:
	base.MemoryCopy(m, an, t, n)
	goto ae
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
	goto ac
S:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bd - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	bf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bf&64 != 0 {
		goto af
	}
	ar = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	goto b
af:
	ar = 6
	goto ag
U:
	bp = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bp)
	goto d
ah:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(e+(f+w)+1))) = uint8(bo)
	goto d
ai:
	bn = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bn)
	goto d
W:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bk != 47 {
		v = v - 1
		goto V
	}
	w = v
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = w + G
	if uint32(aw) < uint32(e) {
		goto ai
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bl != 47 {
		goto ah
	}
	w = w - 1
	goto aj
X:
	m.StepsLeft = b - 1
	Fn9665(m, l1, 8713514, 7, e)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9666(m, l1, 8604819, 9, i+1, ap)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, c, t, g, E, F, G, H, I, h, o, i, J, K, L int32
	var N, O, j, p, u, P, Q, d, R, S, T, v, U, V, W, X int32
	var Y, w, q, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, aj, k int32
	var ak, r, al, am, an, ao, ap, y, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, z, aA, aB, aC, aD, A, aE, aF, aG, aH, aI, aJ, aK, s int32
	var aL, B, aM, aN, e, C, aO, aP, aQ, aR, f, aS, l int32
	n = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	t = 2
	if base.B2i32(l2 == n)|(base.B2i32(l0 == n)|base.B2i32(l1 == n)) != 0 {
		l = t
		goto h
	}
	g = 0
	E = *(*int32)(unsafe.Add(a, _consts[83]))
	if E == g {
		h = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[84]))
	if F == 0 {
		h = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[85]))
	if G == 0 {
		h = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[86]))
	if H == 0 {
		h = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	h = base.B2i32(I != 0)
d:
	if h != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	o = 0
	if base.B2i32(l2 == o)|(base.B2i32(c == o)|base.B2i32(l1 == o)) != 0 {
		f = t
		goto e
	}
	i = 0
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	if J == i {
		j = i
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	if K == 0 {
		j = i
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[85]))
	if L == 0 {
		j = i
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[86]))
	if N == 0 {
		j = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	j = base.B2i32(O != 0)
f:
	if j != 1 {
		f = 10
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto m
	}
n:
	if uint32(l2) <= uint32(l1) {
		f = p
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 62, 93:
		goto o
	default:
	case 4:
		goto p
	case 14:
		goto q
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto r
	}
	m.StepsLeft = b - 1
	aH = Fn8760(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = aH
b:
	if e == 0 {
		goto c
	}
	if e == l2 {
		f = p
		goto e
	}
	if uint32(e) < uint32(l2) {
		goto s
	}
	C = l2
t:
	m.StepsLeft = b - 1
	Fn8764(m, c, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = aR
e:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn8766(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = f
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return l
l:
	l = 10
	goto h
m:
	base.MemoryFill(m, u, int32(0), int32(84))
	goto n
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aQ) <= uint32(l2) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto i
g:
	m.StepsLeft = b - 1
	Fn8762(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	aM = Fn8760(m, c, B, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = d
	if s == 0 {
		goto c
	}
	B = s
	goto j
v:
	m.StepsLeft = b - 1
	aJ = Fn8763(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = aJ
	goto k
q:
	m.StepsLeft = b - 1
	A = Fn8763(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn8760(m, c, A, l2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
p:
	m.StepsLeft = b - 1
	z = Fn8755(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = l1
	m.StepsLeft = b - 1
	aC = Fn8756(m, c, z, l2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l1
	m.StepsLeft = b - 1
	ay = Fn8756(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l1
	d = l1 + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch T - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 11, 26, 28, 31, 62, 93:
		goto y
	default:
	case 4:
		goto z
	case 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto A
	case 14:
		goto B
	case 25:
		goto C
	}
	m.StepsLeft = b - 1
	at = Fn8754(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn8760(m, c, d, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	goto b
C:
	k = d + 1
	if uint32(k) < uint32(l2) {
		goto D
	}
	y = l2
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = d
	B = y
	goto j
B:
	w = d + 1
	m.StepsLeft = b - 1
	q = Fn8757(m, c, w, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	ac = Fn8758(m, c, ab, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	m.StepsLeft = b - 1
	af = Fn8758(m, c, w, q)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn8759(m, c, q, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn8760(m, c, x, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto b
y:
	m.StepsLeft = b - 1
	X = Fn8756(m, c, d+1, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto b
z:
	m.StepsLeft = b - 1
	v = Fn8755(m, c, d, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn8756(m, c, v, l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
	goto b
x:
	m.StepsLeft = b - 1
	R = Fn8754(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = l2
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return 0
A:
	d = d + 1
	goto w
F:
	m.StepsLeft = b - 1
	ar = Fn8759(m, c, r, l2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = ar
	goto k
D:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ak - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto G
	default:
	case 14:
		goto v
	}
	y = k
	goto E
G:
	m.StepsLeft = b - 1
	r = Fn8761(m, c, k, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = d
	goto c
H:
	m.StepsLeft = b - 1
	am = Fn8758(m, c, k, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn8762(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto I
s:
	C = e
	goto t
u:
	l = 0
	goto h
}
func Fn9920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, u, e, O, P, v, w, x, Q, y, R, z, S, T, A int32
	var h, U, V, p, i, W, X, B, Y, Z, aa, ab, j, ac, ad, C int32
	var ae, af, ag, ah, D, ai, E, aj, ak, al, am, an, ao, q, ap, aq int32
	var r, ar, as, at, au, f, s, F, av, G, aw, H, k, t, ax, I int32
	var ay, az, aA, aB, J, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, o, aV, aW, K, g, aX int32
	var L, aY, aZ, a0, a1, a2, a3, a4, N, a5, a6, a7 int32
	_, _, _, _, _, _, _, _ = aa, ag, al, aA, aG, aM, a1, a6
	d = m.G0
	c = d + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	e = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if P&128 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if W&64 != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	B = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	Y = *(*int32)(unsafe.Add(a, _consts[88]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+196))
	m.StepsLeft = b - 1
	aa = Fn11466(m, e, Z, d+-16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	C = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	ae = *(*int32)(unsafe.Add(a, _consts[88]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	ag = Fn11466(m, e, af, d+-16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	E = D
k:
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	ak = *(*int32)(unsafe.Add(a, uint32(E+aj)))
	m.StepsLeft = b - 1
	al = Fn11466(m, e, ak, d+-16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if an != 2 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ao == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if q&1 != 0 {
		goto l
	}
	r = q
m:
	m.StepsLeft = b - 1
	ar = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(r)+20))
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	f = au
	s = at * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if aD != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn12033(m, d+-16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if l != 0 {
		goto q
	}
r:
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aO == 0 {
		goto s
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	aR = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = 0
	o = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != aT+int32(uint32(aU)>>14)&1 {
		goto v
	}
	m.StepsLeft = b - 1
	a6 = Fn11473(m, e, 8552206, 9, d+-16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if v != 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		p = 6
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	p = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	E = 8
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = 16
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	z = Fn12007(m, w+x, Q, 8949107, 2, y+x, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if T&64 != 0 {
		goto x
	}
	A = 262
y:
	p = A
	goto d
x:
	A = 6
	goto y
g:
	B = 6
	goto h
i:
	C = 6
	goto j
l:
	ap = *(*int32)(unsafe.Add(a, _consts[89]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+q)))
	r = aq
	goto m
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F != 0 {
		goto z
	}
A:
	J = 24
	f = f + J
	s = s - J
	goto n
z:
	av = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if F == 10 {
		goto B
	}
	k = f
C:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if I&65280 != 0 {
		goto D
	}
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	aA = Fn11468(m, az, av, d+-32)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto A
B:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if aw == 1 {
		goto F
	}
	H = f
G:
	k = H
	goto C
F:
	H = G + 8
	goto G
D:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	goto E
p:
	aE = *(*int32)(unsafe.Add(a, _consts[88]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	m.StepsLeft = b - 1
	aG = Fn11466(m, e, aF, d+-16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aK = *(*int32)(unsafe.Add(a, _consts[88]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	m.StepsLeft = b - 1
	aM = Fn11466(m, e, aL, d+-32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto r
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if aP&64 == 0 {
		goto c
	}
	goto t
v:
	aV = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	if aV&100663296 != 0 {
		goto H
	}
	K = 9104265
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	m.StepsLeft = b - 1
	g = Fn12085(m, 0, 8856225, d+-48)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if uint32(n) < uint32(aQ) {
		goto J
	}
	L = 8931829
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	aY = Fn12085(m, 0, 8534156, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	a1 = Fn11466(m, a0, g, d+-32)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a3&64 != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	N = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	n = n + 1
	o = o + 20
	goto u
H:
	K = 9040030
	goto I
J:
	L = 8932375
	goto K
}
func Fn9980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, al, f, am, an, O, o, y, z, k, A, g, ao, P, ap, aq int32
	var ar, B, as, Q, at, au, av, aw, R, ax, ay, az, p, S, aA, aB int32
	var q, aC, C, r, c, aD, aE, D, aF, aG, d, T, E, aH, aI, s int32
	var U, aJ, V, aK, aL, aM, aN, aO, W, aP, X, Y, aQ, Z, F, aR int32
	var aS, aT, aU, aa, t, aV, aW, ab, aX, h, aY, ac, l, G, H, aZ int32
	var u, ad, n, a0, I, J, ae, af, i, v, a1, a2, ag, j, a3, a4 int32
	var a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, ah, bm, ai, bn, bo, bp, bq, br, bs, bt, x int32
	var e, aj, K, ak, bu, L float64
	_, _, _, _, _, _, _ = aK, a4, a6, a9, bc, bf, bs
	N = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if am == 1 {
		goto n
	}
o:
	O = l1 + 12
	o = N
	y = O
	z = N
	k = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) < uint32(A) {
		goto q
	}
	S = 0
	if k == S {
		x = S
		goto e
	}
	if A == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn11437(m, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aC) <= uint32(q) {
		x = 1
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(O+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = r + 8
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aD == 258 {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aW != 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if h != 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bj = Fn11482(m, bi, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto b
	}
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if bl == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn12033(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = 0
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
n:
	m.StepsLeft = b - 1
	Fn12102(m, 64, 8600854, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
q:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto x
	}
y:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	B = g + 8
	m.StepsLeft = b - 1
	Fn9975(m, B)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 258 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	p = base.B2i32(az == 64) & k
g:
	o = g
	y = y + 4
	z = z + 1
	k = p
	goto p
x:
	if o != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn12102(m, 64, 8471325, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ao&65534 == 64 {
		goto C
	}
	P = 4
D:
	ap = *(*int32)(unsafe.Add(a, uint32(o+P)))
	*(*int32)(unsafe.Add(a, _consts[90])) = ap
	goto B
C:
	P = 20
	goto D
z:
	Q = g + 12
	m.StepsLeft = b - 1
	Fn9975(m, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if au != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if aw != 64 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		p = k
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ax == 64 {
		p = k
		goto g
	}
j:
	p = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24013032
	x = 1
	goto e
b:
	q = q + 1
	goto s
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	bs = Fn11484(m, bq, br, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if aE == 7 {
		goto F
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 10 {
		goto G
	}
	Z = c
	F = X
H:
	switch F {
	case 0:
		aa = 8631063
		goto k
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	aU = Fn9606(m, F)
	a = m.M
	b = m.StepsLeft
	t = aU
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8611970, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = aG
	T = 0
	E = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aH&4 != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aI
	U = d + 24
N:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aM = Fn11482(m, V, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto f
	}
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aO == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
l:
	d = U
	T = s
	E = E - 1
	goto L
M:
	s = T
	U = d + 16
	goto N
O:
	m.StepsLeft = b - 1
	aK = Fn11466(m, V, s, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto P
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	F = aQ
	goto H
k:
	t = aa
	goto h
J:
	aa = 8679681
	goto k
I:
	t = 8694079
	goto h
K:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	t = aT + 16
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	goto v
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch aY - 1 {
	case 0:
		goto i
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto E
	case 4:
		goto S
	case 5:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8703309, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bf = Fn11484(m, be, 1, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bc = Fn11484(m, bb, 0, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
S:
	e = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		goto U
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto V
	}
	w = base.I32_trunc_sat_f64_s(e)
	L = e
m:
	if base.F64_ne(L, base.F64_convert_i32_s(w)) != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a9 = Fn11484(m, a8, w, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if G <= 47 {
		goto W
	}
X:
	u = l + 16
	ad = f + 12
	n = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = base.B2i32(a0 == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(u+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	ae = H - I
	af = 10
	if base.B2i32(af < ae)|base.B2i32(ae == af)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	v = I + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	if H == v {
		goto Z
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	ag = (a2 - 48) & 255
	if 9 < uint32(ag) {
		j = n
		goto c
	}
	i = i*10 + ag
	v = v + 1
	goto Y
d:
	m.StepsLeft = b - 1
	a6 = Fn11466(m, ac, l, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
W:
	if G != 45 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((aZ-58)&255) < 246 {
		goto d
	}
	goto X
aa:
	if j == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a4 = Fn11484(m, ac, a3, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
c:
	goto aa
Z:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a1 == 45 {
		goto ab
	}
	if i < 0 {
		j = n
		goto c
	}
ac:
	j = 1
	goto c
ab:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - i
	goto ac
U:
	w = 0
	L = e
	goto m
V:
	aj = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aj)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ad
	}
	ak = K
ae:
	bu = *(*float64)(unsafe.Add(a, uint32(h)+8))
	w = base.I32_trunc_sat_f64_u(ak)
	L = bu
	goto m
ad:
	ak = base.F64_add(base.F64_ceil(K), aj)
	goto ae
}
func Fn10467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, C, D, ad, p, l, E, F, G, H, c, I, J int32
	var h, ae, af, K, s, L, ag, ah, ai, aj, N, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, O, au, av, aw, t, ax, ay, P, az, d int32
	var j, aA, Q, aB, aC, aD, aE, u, aF, e, aG, R, S, aH, aI, n int32
	var aJ, aK, v, aL, aM, aN, aO, aP, T, aQ, w, aR, f, aS, aT, q int32
	var x, aU, U, aV, o, aW, y, aX, aY, z, V, aZ, k, a0, W, a1 int32
	var a2, a3, a4, a5, a6, A, a7, X, a8, Y, a9, ba, bb, B, bc, Z int32
	var bd, aa, be, bf, bg int32
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C == 12 {
		goto m
	}
	p = C
	l = r
n:
	E = p & 255
	if E == 7 {
		goto o
	}
	if E == 10 {
		goto p
	}
	c = l
	I = p
q:
	J = I & 255
	switch J - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(J) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10460(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn12032(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bc == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bd - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn12032(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bg + 56
m:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	p = ad
	l = D
	goto n
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aA) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn11462(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		u = Q
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD - 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn10465(m, u, l0+aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = l0 + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aH == 0 {
		goto v
	}
	n = S
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK == 10 {
		goto x
	}
	w = e
y:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
j:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS == 10 {
		goto z
	}
	q = n
A:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if U&65280 == 0 {
		o = f
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aY
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if V&65280 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
l:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	W = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
o:
	d = l
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto q
d:
	m.StepsLeft = b - 1
	Fn10458(m, h, l0+af, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	P = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11805(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn10270(m, K, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 75657784
	goto d
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10459(m, c, l0+ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if L == 0 {
		goto C
	}
	if L != 10 {
		t = s
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto d
a:
	m.StepsLeft = b
	return 0
t:
	if p&255 != 10 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if ak == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn10267(m, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aq != 2 {
		d = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
u:
	u = j
	goto i
v:
	m.StepsLeft = b - 1
	Fn10270(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 75657784
	goto w
x:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto D
	}
	T = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = T
		goto j
	}
	w = T
	goto y
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn10273(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
	goto k
z:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
	goto A
B:
	m.StepsLeft = b - 1
	Fn12032(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, B, C, D, c, p, g, Y, Z, aa, ab, ac int32
	var q, ad, E, ae, F, af, ag, ah, G, ai, aj, ak, al, am, r, an int32
	var H, ao, I, ap, aq, J, ar, as, at, au, s, av, K, aw, L, ax int32
	var ay, az, aA, h, aB, aC, aD, aE, aF, N, aG, aH, d, i, aI, O int32
	var aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v, aS, aT, aU int32
	var aV, aW, P, aX, w, aY, l, aZ, o, a0, x, a1, a2, y, Q, a3 int32
	var j, a4, R, a5, a6, a7, a8, z, a9, S, ba, T, bb, bc, bd, be int32
	var bf, A, bg, U, bh, V, bi, bj, bk int32
	var bl int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto m
	}
	if n == 10 {
		goto n
	}
	c = k
	p = n
o:
	switch p - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(p) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10460(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ba - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn12032(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bg == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bh - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn12032(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bk + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aI) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	O = Fn11462(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = O
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn10465(m, t, l0+aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto t
	}
	w = e
u:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
i:
	bl = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	o = l
v:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Q&65280 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	R = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
m:
	d = k
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	p = D
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10459(m, c, l0+aj, l0+ak, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if an == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn12032(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10458(m, g, l0+Z, l0+aa, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ad == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn12032(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11805(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	if n != 10 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn10267(m, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12032(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aC != 2 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
s:
	t = i
	goto h
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto x
	}
	P = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = P
		goto i
	}
	w = P
	goto u
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn10273(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto v
w:
	m.StepsLeft = b - 1
	Fn12032(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, Y, k, n, A, B, C, c, p, g, Z, aa, D, ab, ac int32
	var E, ad, ae, af, q, ag, F, ah, G, ai, aj, ak, H, al, am, an int32
	var ao, ap, r, aq, I, ar, J, as, at, K, au, av, aw, L, ax, ay int32
	var az, s, aA, N, aB, O, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK int32
	var P, aL, aM, Q, aN, aO, d, i, aP, R, aQ, aR, aS, aT, t, aU int32
	var e, aV, aW, u, aX, aY, v, aZ, a0, a1, a2, a3, S, a4, w, a5 int32
	var l, a6, o, a7, x, a8, a9, y, T, ba, j, bb, U, bc, bd, be int32
	var bf, z, bg, V, bh, W, bi, bj, bk, bl, bm int32
	var bn int64
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto l
	}
	if n == 10 {
		goto m
	}
	c = k
	p = n
n:
	switch p - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(p) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10460(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aN != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10270(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bg == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bh - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn12032(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bl)+8)) = 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bm + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aP) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	R = Fn11462(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aR&64 != 0 {
		t = R
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS - 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aT
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn10465(m, t, l0+aU, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aX == 0 {
		l = e
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aY == 10 {
		goto s
	}
	w = e
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	l = w
h:
	bn = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l))) = bn
	o = l
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a9
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if T&65280 == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bb - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bd&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
l:
	d = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	p = C
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10459(m, c, l0+am, l0+an, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn12032(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ab != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 75657784
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10458(m, g, E, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ag == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn12032(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11805(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
w:
	E = D
	goto x
a:
	m.StepsLeft = b
	return 0
q:
	if n != 10 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if au == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn10267(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L)+8)))
	if ax == 0 {
		goto y
	}
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aA == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aB - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12032(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aE&6 == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	h = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aH != 2 {
		d = c
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	m.StepsLeft = b - 1
	Fn10252(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
y:
	m.StepsLeft = b - 1
	Fn10270(m, L, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto z
r:
	t = i
	goto g
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aZ != 0 {
		goto A
	}
	S = v + 8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a4 == 0 {
		l = S
		goto h
	}
	w = S
	goto t
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	a2 = Fn10273(m, e, u, 2, int32(uint32(a1)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = a2
	goto u
v:
	m.StepsLeft = b - 1
	Fn12032(m, j)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, c, ar, p, as, P, at, Q, e, R, au, av, q, aw, r int32
	var ax, ay, j, az, v, aA, aB, d, w, aC, aD, aE, aF, k, S, aG int32
	var aH, T, U, aI, x, y, V, aJ, W, z, X, s, t, aK, Y, aL int32
	var aM, Z, A, aa, B, C, ab, aN, aO, aP, ac, aQ, aR, aS, aT, aU int32
	var D, aV, aW, E, ad, aX, F, aY, ae, aZ, a0, a1, af, G, H, a2 int32
	var a3, a4, g, a5, a6, I, a7, a8, a9, ba, bb, ag, bc, J, bd, h int32
	var K, be, ah, bf, o, bg, L, bh, bi, N, ai, bj, l, bk, bl, bm int32
	var bn, bo, bp, bq, br, i, bs, aj, ak, al, am, bt, O, an, bu, u int32
	var bv, ao, bw, n, bx, ap, by, bz, bA, bB int32
	var bC int64
	_, _ = aE, aS
	aq = m.G0
	f = aq - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch as - 8 {
	case 0:
		Q = p
		goto e
	default:
	case 2:
		goto p
	}
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10488(m, p, a0, l1, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
r:
	i = 75657784
f:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aj = 0
	if base.B2i32(bs == aj)|base.B2i32(i == aj) != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak&65280 == 0 {
		u = i
		goto g
	}
	if ak&255 == 10 {
		goto s
	}
	O = i
t:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bu + 1
	u = O
g:
	bC = *(*int64)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(ao))) = bC
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = bx - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bz&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11377(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bB + 56
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bl, c, bm+bn)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = bq
	goto f
h:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a5 == 0 {
		h = g
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a6 == 10 {
		goto v
	}
	J = g
w:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bd
	h = J
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if ah&65280 == 0 {
		o = h
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	o = h
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bi
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if ai&65280 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	goto b
k:
	H = af + e
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a2 == 0 {
		l = e
		goto c
	}
	if G == 0 {
		g = H
		goto h
	}
	m.StepsLeft = b - 1
	a3 = Fn10489(m, G, H, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	i = a3
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = au + av
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != aw {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto x
	}
	if r < 0 {
		goto y
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aY&33554431 != 0 {
		goto z
	}
	ae = 0
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	af = aZ
	G = ae
	goto k
p:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if at != 8 {
		goto q
	}
	Q = P + 8
	goto e
x:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = r
	G = ax
	goto k
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(az) {
		goto B
	}
	d = e
	w = R
C:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if aC != 0 {
		goto l
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aD&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aE = Fn11745(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto D
	}
E:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+204))
	if aN != 0 {
		l = d
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aO&128 == 0 {
		l = d
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP != 0 {
		goto F
	}
G:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aS = Fn11468(m, aR, j, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aW
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ad&65280 == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aX + 1
	goto b
B:
	m.StepsLeft = b - 1
	v = Fn11703(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if v == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aB
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(S) {
		goto H
	}
	x = k
I:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y+(V|aJ)<<2)))
	if W == -1 {
		goto m
	}
	z = W + y
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == j {
		B = z
		goto n
	}
	s = z
	t = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aK != V) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Y != aL {
		goto o
	}
	m.StepsLeft = b - 1
	aM = Fn26270(m, t+16, j+16, Y)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		B = s
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == -1 {
		goto m
	}
	A = Z + y
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != j {
		s = A
		t = aa
		goto J
	}
	B = A
n:
	C = B
K:
	if C != 0 {
		g = C
		goto h
	}
	goto E
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aG&64 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S - 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = aH
M:
	m.StepsLeft = b - 1
	U = Fn11462(m, T)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	x = U
	goto I
L:
	T = k
	goto M
m:
	C = 0
	goto K
F:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	goto G
z:
	ae = F
	goto A
v:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a7 != 0 {
		goto N
	}
	ag = I + 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bc == 0 {
		h = ag
		goto i
	}
	J = ag
	goto w
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	ba = Fn10273(m, g, c, 1, int32(uint32(a9)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ba
	goto j
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = al + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if bt == 0 {
		u = am
		goto g
	}
	O = am
	goto t
u:
	m.StepsLeft = b - 1
	Fn12032(m, n)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, V, A, f, i, l, W, X, n, B, Y, Z, c, g, j, o int32
	var aa, ab, p, C, ac, ad, d, h, k, q, ae, af, r, D, ag, ah int32
	var e, ai, aj, ak, s, al, E, am, F, an, ao, ap, aq, t, ar, G int32
	var as, H, at, au, av, aw, u, ax, I, ay, J, az, aA, aB, aC, K int32
	var L, v, aD, aE, N, aF, O, aG, aH, aI, aJ, aK, aL, aM, aN, w int32
	var aO, P, aP, Q, aQ, aR, aS, aT, aU, aV, x, aW, R, aX, S, aY int32
	var aZ, a0, a1, a2, a3, y, a4, T, a5, U, a6, a7, a8, a9, ba int32
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto l
	}
	if i != 8 {
		goto m
	}
	n = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10722(m, f, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 75657784
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto o
	}
	if j != 8 {
		goto p
	}
	p = l0 + g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10722(m, g, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = 75657784
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto r
	}
	if k != 8 {
		goto s
	}
	r = l0 + h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10270(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = 75657784
d:
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	if ai != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, _consts[91]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(aC+K<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if v&1 != 0 {
		goto v
	}
	N = v
w:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == 1 {
		goto x
	}
	O = 75662920
y:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = *(*int32)(unsafe.Add(a, uint32(N+aG<<2)))
	if aH != 3 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[92]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+K<<2)))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, A, c, d, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aM&6 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn12032(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aS&6 != 0 {
		goto B
	}
C:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aU&6 == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aW == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aX - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn12032(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 != 0 {
		goto D
	}
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if a2&6 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a4 == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn12032(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if a8 == 1 {
		goto F
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ba + 56
l:
	if i == 2 {
		goto G
	}
	l = l0 + f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if W != 10 {
		c = l
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	c = X + 8
	goto b
G:
	c = l0 + f
	goto b
m:
	if i != 1 {
		c = z
		goto b
	}
	c = f
	goto b
n:
	if B != 10 {
		c = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Y + 8
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	if j == 2 {
		goto H
	}
	o = l0 + g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aa != 10 {
		d = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	d = ab + 8
	goto c
H:
	d = l0 + g
	goto c
p:
	if j != 1 {
		d = z
		goto c
	}
	d = g
	goto c
q:
	if C != 10 {
		d = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ac + 8
	goto c
r:
	if k == 2 {
		goto I
	}
	q = l0 + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ae != 10 {
		e = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	e = af + 8
	goto d
I:
	e = l0 + h
	goto d
s:
	if k != 1 {
		e = 0
		goto d
	}
	e = h
	goto d
t:
	if D != 10 {
		e = r
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ag + 8
	goto d
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aj&6 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12032(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn12032(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ax == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn12032(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aB
v:
	aD = *(*int32)(unsafe.Add(a, _consts[89]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+v)))
	N = aE
	goto w
x:
	O = 75662924
	goto y
z:
	m.StepsLeft = b - 1
	Fn10243(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto A
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
	goto C
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn10279(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn11897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, g, c, j, k, f, d, h, i, q, r, S, s, t, T, u int32
	var v, w, x, U, V, W, X, y, z, Y, Z, aa, ab, A, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var B, au, l, n, av, C, aw, D, ax, ay, az, aA, E, aB, aC, aD int32
	var aE, aF, F, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, H, e int32
	var I, J, K, L, N, O, o, p, P, Q float64
	_ = au
	R = m.G0
	g = R - 48
	m.G0 = g
	c = l0
	j = l1
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = f<<4 | h
	switch i - 17 {
	case 0, 1:
		goto c
	case 2, 7:
		goto g
	case 3, 4, 6:
		goto e
	case 5:
		goto j
	default:
	}
	switch i - 97 {
	case 0:
		goto k
	case 1, 2:
		goto e
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	switch i - 68 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	switch i - 84 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if uint32(i-33) < 2 {
		goto c
	}
	switch i - 49 {
	case 0:
		goto f
	case 1:
		goto e
	case 2:
		goto c
	default:
	}
	if i == 119 {
		goto u
	}
	if i != 129 {
		goto e
	}
f:
	e = 1
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
c:
	e = 0
	goto a
v:
	if f == 7 {
		goto w
	}
	H = -1
x:
	e = H
	goto a
h:
	if uint32(f) <= 2 {
		goto y
	}
	if f == 3 {
		goto z
	}
	if uint32(h) <= 2 {
		goto A
	}
	if h == 3 {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn11901(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = Fn11901(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	G = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a0 == 0 {
		c = aW
		j = aY
		k = G
		goto d
	}
	e = G
	goto a
C:
	if h == 3 {
		goto c
	}
	if uint32(h) < 3 {
		goto f
	}
	if h == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aM = Fn11901(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	j = aM
	k = 1
	goto d
D:
	if f == 3 {
		goto c
	}
	if f == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aK = Fn11901(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = aK
	j = d
	k = 1
	goto d
g:
	e = -1
	goto a
E:
	B = 8
	if base.B2i32(f != B)&base.B2i32(h != B) == 0 {
		goto F
	}
	if k&1 != 0 {
		goto v
	}
	if f == 5 {
		goto G
	}
H:
	if h != 5 {
		goto h
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(Q, Q) != 0 {
		goto h
	}
	if 3 <= uint32(f) {
		goto D
	}
	goto g
e:
	if base.B2i32(f != 10) == 0 {
		goto I
	}
	if h == 10 {
		goto J
	}
	goto E
m:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aq = Fn11900(m, p, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = 0 - aq
	goto a
t:
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(o, o) != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	an = Fn11900(m, o, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = an
	goto a
l:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ak = Fn11899(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = 0 - ak
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ag = Fn11899(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = ag
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	e = base.B2i32(ad != 0)
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto K
	}
	A = 0
L:
	e = A
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn11898(m, y, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
	goto a
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	W = Fn11902(m, U, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = W
	goto a
s:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(N, O) != 0 {
		goto M
	}
	w = 1
N:
	if base.F64_ne(N, O) != 0 {
		goto O
	}
	x = 0
P:
	e = x
	goto a
p:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.F64_convert_i32_s(T)
	if base.F64_gt(K, L) != 0 {
		goto Q
	}
	u = 1
R:
	if base.F64_ne(K, L) != 0 {
		goto S
	}
	v = 0
T:
	e = v
	goto a
r:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.F64_convert_i32_s(S)
	if base.F64_lt(I, J) != 0 {
		goto U
	}
	s = 1
V:
	if base.F64_ne(I, J) != 0 {
		goto W
	}
	t = 0
X:
	e = t
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = base.B2i32(r < q) - base.B2i32(q < r)
	goto a
U:
	s = -1
	goto V
W:
	t = s
	goto X
Q:
	u = -1
	goto R
S:
	v = u
	goto T
M:
	w = -1
	goto N
O:
	x = w
	goto P
b:
	m.StepsLeft = b
	return 0
K:
	A = -1
	goto L
I:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	c = as + 8
	goto d
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	d = at + 8
	goto i
F:
	au = base.B2i32(f == 8)
	if f == 8 {
		goto Y
	}
	l = d
Z:
	if f == 8 {
		goto aa
	}
	n = c
ab:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch av - 2 {
	case 0, 1:
		goto ac
	default:
	case 6:
		goto ad
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aF
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+96))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = aI
	goto a
Y:
	l = c
	goto Z
ac:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, g, 18)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == -1 {
		goto af
	}
	if c == l {
		goto ag
	}
	m.StepsLeft = b - 1
	aD = Fn11897(m, n, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	e = aD
	goto a
ad:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == aw {
		goto c
	}
	F = C
	goto ae
aa:
	n = d
	goto ab
af:
	if c == l {
		goto ah
	}
	E = -1
ai:
	e = E
	goto a
ah:
	E = 1
	goto ai
ag:
	m.StepsLeft = b - 1
	aB = Fn11897(m, g, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	e = aB
	goto a
G:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(P, P) != 0 {
		goto C
	}
	goto H
y:
	m.StepsLeft = b - 1
	aO = Fn11880(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	e = 0 - aO
	goto a
z:
	m.StepsLeft = b - 1
	aQ = Fn11880(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	e = aQ ^ 1
	goto a
A:
	m.StepsLeft = b - 1
	aS = Fn11880(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = aS
	goto a
B:
	m.StepsLeft = b - 1
	aU = Fn11880(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	e = aU - 1
	goto a
w:
	H = 1
	goto x
}
func Fn12243(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, al, i, d, e, am, an, ao, Q, ap, aq, ar, as, at, j, au int32
	var av, aw, ax, ay, az, p, R, S, aA, g, q, z, T, aB, A, aC int32
	var aD, aE, aF, aG, v, k, aH, f, w, B, aI, C, U, aJ, V, aK int32
	var aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, r, W, D, aV, n int32
	var X, E, Y, F, aW, aX, aY, aZ, a0, x, y, a1, Z, aa, ab, G int32
	var a2, H, I, a3, J, a4, ac, ad, a5, s, K, L, ae, a6, af, ag int32
	var a7, a8, a9, ba, ah, bb, ai, bc, bd, h, t, aj, be, ak, bf, c int32
	var N, bg, o, O, bh, u int32
	_, _, _, _, _, _, _ = ar, ax, aE, aM, aS, aY, a9
	P = 0
	al = m.G0
	i = al - 32
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if am != 38 {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if an == 35 {
		goto n
	}
	af = 1
	ag = e + af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a7 + af
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a8 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	a9 = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	ah = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 8, ah)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ah
d:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	O = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 9, 3, O, O, O, o, 9084651, i+16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	u = o
b:
	m.G0 = i + 32
	m.StepsLeft = b
	return u
e:
	if 1114112 <= c {
		goto o
	}
	if c <= 255 {
		goto p
	}
	if base.B2i32(uint32(c-65536) < 4294957056)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		u = c
		goto b
	}
	o = c
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if be != 59 {
		c = t
		goto e
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aj + ak
	bf = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bf + ak
	c = t
	goto e
i:
	ai = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 6, ai)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = bd
	t = ai
	goto c
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ao == 120 {
		goto q
	}
	V = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + V
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK + V
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aL == 0 {
		goto r
	}
	l = d
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if aP&64 != 0 {
		r = l
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < aQ-aR {
		r = l
		goto j
	}
	m.StepsLeft = b - 1
	aS = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = aU
j:
	W = 0
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aV == 59 {
		s = r
		K = W
		L = D
		goto k
	}
	n = r
	X = W
	E = P
	Y = D
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E < 21 {
		goto u
	}
	F = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+52)))
	if aW&64 != 0 {
		x = n
		y = F
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if 249 < aX-Y {
		x = n
		y = F
		goto f
	}
	m.StepsLeft = b - 1
	aY = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = a0
	y = F
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((Z-48)&255) <= 9 {
		goto v
	}
	J = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 7, J)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a5 != 59 {
		o = J
		goto d
	}
	s = ac
	K = J
	L = ad
k:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L + ae
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = a6 + ae
	c = K
	goto e
q:
	Q = 3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + Q
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ap + Q
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if aq == 0 {
		goto w
	}
	j = d
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if au&64 != 0 {
		p = j
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 249 < av-aw {
		p = j
		goto l
	}
	m.StepsLeft = b - 1
	ax = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = az
l:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aA == 59 {
		h = p
		t = R
		goto c
	}
	g = p
	q = R
	z = P
	T = S
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < aB {
		h = g
		t = q
		goto c
	}
	if z < 21 {
		goto z
	}
	A = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+52)))
	if aC&64 != 0 {
		v = g
		k = A
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 249 < aD-T {
		v = g
		k = A
		goto g
	}
	m.StepsLeft = b - 1
	aE = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = aG
	k = A
g:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if uint32((f-48)&255) <= 9 {
		goto A
	}
	if 97 <= uint32(f) {
		goto B
	}
	if base.B2i32(uint32(f) < 65)|base.B2i32(70 < uint32(f))|base.B2i32(19 < k) != 0 {
		goto i
	}
	w = q<<4 + f - 55
m:
	if 1114112 <= w {
		goto C
	}
	B = w
D:
	m.StepsLeft = b - 1
	Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aJ != 59 {
		g = C
		q = B
		z = k + 1
		T = U
		goto y
	}
	h = C
	t = B
	goto c
w:
	m.StepsLeft = b - 1
	ar = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		j = at
		goto x
	}
a:
	m.StepsLeft = b
	return 0
z:
	v = g
	k = z + 1
	goto g
A:
	w = f + q<<4 - 48
	goto m
B:
	if base.B2i32(19 < k)|base.B2i32(102 < uint32(f)) != 0 {
		goto i
	}
	w = q<<4 + f - 87
	goto m
C:
	B = 1114112
	goto D
r:
	m.StepsLeft = b - 1
	aM = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = aO
	goto s
u:
	x = n
	y = E + 1
	goto f
v:
	aa = 1114112
	ab = X*10 + Z - 48
	if aa <= ab {
		goto E
	}
	G = ab
F:
	m.StepsLeft = b - 1
	Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a3 != 59 {
		n = H
		X = G
		E = y + 1
		Y = I
		goto t
	}
	s = H
	K = G
	L = I
	goto k
E:
	G = aa
	goto F
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	N = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 9, 3, N, N, N, c, 9070232, i)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	u = 65533
	goto b
p:
	if 31 < c {
		u = c
		goto b
	}
	if base.B2i32(int32(1)<<(uint(c)%32)&9728 == 0)|base.B2i32(13 < uint32(c)) != 0 {
		o = c
		goto d
	}
	u = c
	goto b
}
func Fn12347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, w, af, x, ag, o, ah, i, y, c, z, A, ai, aj, B int32
	var C, ak, al, D, am, p, j, E, F, G, an, H, I, ao, k, h int32
	var J, ap, aq, K, ar, as, L, N, at, O, au, av, aw, q, l, P int32
	var Q, R, ax, S, T, ay, n, U, az, aA, V, aB, aC, aD, W, aE int32
	var X, aF, r, aG, s, t, Y, aH, Z, aI, aa, aJ, ab, aK, aL, ac int32
	var aM, aN, aO, e, aP, aQ, f, aR, d int32
	var u, ad, v int64
	g = -1
	if l0 == 0 {
		d = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if ae == 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto h
	}
	i = x
i:
	if l1 == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if ai == -554844497 {
		goto k
	}
	base.MemoryFill(m, i, int32(0), int32(128))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, aj, l1, int32(112))
l:
	if l2 != 0 {
		goto m
	}
	B = l0
n:
	C = B
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ak == 0 {
		goto p
	}
q:
	p = 0
	if l0 == p {
		k = p
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j <= 0 {
		k = p
		goto c
	}
	E = 1
	F = j - E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != E {
		goto r
	}
	H = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	I = G + F<<2
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	k = ao
c:
	if k != 0 {
		goto t
	}
u:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = u
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 4294967295
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if az == U {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if aC == 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if X == 0 {
		goto z
	}
	s = X
A:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+356)) = 17592186044417
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = Y
	if Y != 0 {
		goto B
	}
C:
	Z = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Z
	if Z != 0 {
		goto D
	}
E:
	aa = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = aa
	if aa != 0 {
		goto F
	}
G:
	ab = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ab
	if ab == 0 {
		goto H
	}
I:
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	if ac != 0 {
		goto J
	}
K:
	aN = *(*int32)(unsafe.Add(a, _consts[99]))
	if aN == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 8063
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 8064
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = 1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if aP != 0 {
		d = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	f = m.T0[aQ].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if f != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = f
	if f != 0 {
		d = e
		goto b
	}
	d = -1
b:
	m.StepsLeft = b
	return d
f:
	m.StepsLeft = b - 1
	w = Fn12148(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = w
	if w == 0 {
		d = g
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	ag = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	o = m.T0[ag].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		d = g
		goto b
	}
	i = o
	goto i
j:
	y = 0
	base.MemoryFill(m, i, y, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8100
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8101
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 8083
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8082
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8090
	*(*int32)(unsafe.Add(a, uint32(c))) = 8068
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8088
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8073
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8072
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8070
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8069
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8077
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8076
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8074
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8089
	z = 8085
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8084
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8081
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8080
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8079
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8078
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8075
	A = 8066
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8065
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8087
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8086
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = z
P:
	C = l0
	goto o
k:
	base.MemoryCopy(m, i, l1, int32(128))
	goto l
m:
	B = l2
	goto n
p:
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	D = m.T0[al].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	if D == 0 {
		d = g
		goto b
	}
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(G+j<<2-8)))
	H = an
	goto s
t:
	h = k
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J != 0 {
		goto R
	}
S:
	K = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if K != 0 {
		goto T
	}
U:
	L = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if L == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O != 0 {
		goto V
	}
W:
	av = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	if l0 == q {
		n = q
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l <= 0 {
		n = q
		goto e
	}
	P = 1
	Q = l - P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != P {
		goto X
	}
	S = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = R + Q<<2
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	n = ay
e:
	if n != 0 {
		h = n
		goto Q
	}
	goto u
R:
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto S
T:
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12587(m, O)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(R+l<<2-8)))
	S = ax
	goto Y
v:
	aA = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	V = m.T0[aA].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V
	if V == 0 {
		d = g
		goto b
	}
	goto w
x:
	aD = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	W = m.T0[aD].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = W
	if W == 0 {
		d = g
		goto b
	}
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	r = m.T0[aF].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = r
	if r == 0 {
		d = g
		goto b
	}
	s = r
	goto A
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aH | 4
	goto C
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aI | 16
	goto E
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aJ | 128
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = 8098
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aL | 256
	goto I
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aM | 2
	goto K
L:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aO | 64
	goto M
N:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 2147483647
	goto O
}
func Fn13233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aB, f, I, R, n, g, aC, aD, aE, aF, c, aG, aH, z, aI int32
	var aJ, aK, aL, o, aM, A, aN, aO, aP, S, T, h, p, U, V, B int32
	var aQ, W, X, aR, Y, aS, q, J, Z, aa, ab, r, K, ac, s, i int32
	var aT, aU, ad, aV, d, aW, C, aX, aY, aZ, D, a0, a1, a2, a3, ae int32
	var a4, af, a5, a6, ag, a7, a8, ah, E, ai, aj, ak, a9, al, am, ba int32
	var L, N, an, ao, j, t, ap, aq, F, bb, ar, as, bc, at, bd, u int32
	var O, au, av, aw, v, P, ax, w, k, be, bf, ay, bg, e, bh, G int32
	var bi, bj, bk, H, bl, bm, bn int32
	var l, x, y int64
	var az, aA float64
	Q = 0
	aB = m.G0
	f = aB - 48
	m.G0 = f
	if l1 == Q {
		goto r
	}
	if l0 == 0 {
		goto b
	}
	if l1 != 1 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae <= 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 == 4 {
		E = ae
		goto l
	}
	m.StepsLeft = b - 1
	Fn13231(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 == 4 {
		goto u
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8706424
	m.StepsLeft = b - 1
	Fn13172(m, l0, 11, 9075465, f+16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	m.G0 = f + 48
	m.StepsLeft = b
	return
r:
	if l0 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if R == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	o = Fn12451(m, R)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+132))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+128))
	m.StepsLeft = b - 1
	Fn12196(m, aN, 0, aO, 12, A+136)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
m:
	S = 0
	if o == S {
		goto w
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T == 0 {
		goto x
	}
	h = o
	p = T
	U = S
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = h + 1
	if 0 <= base.I32_extend8_s(p) {
		q = V
		goto e
	}
	B = -1
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if -65 < aQ {
		r = B
		goto c
	}
	W = h + 2
	X = 224
	if p&X != X {
		q = W
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if -65 < aR {
		r = B
		goto c
	}
	Y = 240
	if p&Y == Y {
		goto z
	}
	q = h + 3
e:
	J = U + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Z != 0 {
		h = q
		p = Z
		U = J
		goto y
	}
	aa = 0
	if aa < J {
		goto A
	}
	ab = aa
B:
	r = ab
c:
	K = r
n:
	az = base.F64_convert_i32_s(K)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(ac)+200))
	if s == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if i == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	aT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aU - 1
	D = i
g:
	m.StepsLeft = b - 1
	Fn13176(m, l0, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
v:
	n = *(*int32)(unsafe.Add(a, uint32(I)+200))
	if n == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aD - 1
	m.StepsLeft = b - 1
	Fn13176(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
o:
	aF = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	c = m.T0[aF].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if c != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn13176(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
C:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	m.StepsLeft = b - 1
	Fn13176(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
D:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+132))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+128))
	m.StepsLeft = b - 1
	Fn12196(m, aI, 0, aJ, 12, z+136)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto E
w:
	K = -1
	goto n
x:
	K = 0
	goto n
z:
	if p&248 != 240 {
		r = B
		goto c
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < aS {
		r = B
		goto c
	}
	q = h + 4
	goto e
A:
	ab = J
	goto B
f:
	ad = 0
	aV = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	d = m.T0[aV].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		D = ad
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)+132))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+128))
	m.StepsLeft = b - 1
	Fn12196(m, aX, 0, aY, 12, C+136)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = ad
	goto g
F:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	D = d
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8476838
	m.StepsLeft = b - 1
	Fn13172(m, l0, 12, 9075465, f+32)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8544650
	m.StepsLeft = b - 1
	Fn13172(m, l0, 23, 9075465, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	an = 0
	if N == an {
		goto G
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ao == 0 {
		goto H
	}
	j = N
	t = ao
	ap = an
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = j + 1
	if 0 <= base.I32_extend8_s(t) {
		u = aq
		goto h
	}
	F = -1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if -65 < bb {
		v = F
		goto d
	}
	ar = j + 2
	as = 224
	if t&as != as {
		u = ar
		goto h
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if -65 < bc {
		v = F
		goto d
	}
	at = 240
	if t&at == at {
		goto J
	}
	u = j + 3
h:
	O = ap + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if au != 0 {
		j = u
		t = au
		ap = O
		goto I
	}
	av = 0
	if av < O {
		goto K
	}
	aw = av
L:
	v = aw
d:
	P = v
q:
	aA = base.F64_convert_i32_s(P)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(ax)+200))
	if w == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if k == 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	be = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bf - 1
	H = k
j:
	m.StepsLeft = b - 1
	Fn13176(m, l0, H)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13177(m, bm, L)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
l:
	ai = 1
	aj = E - ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != ai {
		goto M
	}
	al = 0
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	am = ak + aj<<2
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	L = ba
	goto p
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < ah {
		E = ah
		goto l
	}
	L = Q
	goto p
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(ak+E<<2-8)))
	al = a9
	goto N
G:
	P = -1
	goto q
H:
	P = 0
	goto q
J:
	if t&248 != 240 {
		v = F
		goto d
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if -65 < bd {
		v = F
		goto d
	}
	u = j + 4
	goto h
K:
	aw = O
	goto L
i:
	ay = 0
	bg = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	e = m.T0[bg].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if e != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		H = ay
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)+132))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+128))
	m.StepsLeft = b - 1
	Fn12196(m, bi, 0, bj, 12, G+136)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	H = ay
	goto j
O:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	H = e
	goto j
}
func Fn13542(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, o, L, p, q, N, O, P, r, s, t, Q, u, v int64
	var w, j, R, S, k, d, g, x, y, h, z, A, B, l, C, D int64
	var e, f, E, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var c int64
	var ag, ah, ai, aj, F, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, G, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var H, I, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, n, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl int32
	i = 0
	switch l3 {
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
	case 14:
		goto v
	case 15:
		goto w
	default:
	case 17:
		goto x
	case 18:
		c = i
		goto c
	case 19:
		goto y
	case 22:
		goto z
	}
	if l0 != 0 {
		goto A
	}
b:
	c = -1
c:
	m.StepsLeft = b
	return c
f:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn26296(m, bl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	m.StepsLeft = b
	return 0
s:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+48))
	m.StepsLeft = b - 1
	af = m.T0[bj].(func(*base.Module, int32, int32, int64) int64)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
u:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	m.StepsLeft = b - 1
	ae = m.T0[bg].(func(*base.Module, int32, int32) int64)(m, l0, be)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b
	return ae
o:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b
	return ad
v:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return ac
k:
	if uint64(l2) < 64 {
		c = -1
		goto c
	}
	n = l0 + 128
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if bb != 0 {
		goto B
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ab
	m.StepsLeft = b
	return 64
t:
	if uint64(l2) <= 15 {
		goto C
	}
	if l1 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, a5, T, a6)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(a9) - 1
n:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	d = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	if uint64(l2) < 16 {
		goto d
	}
	if l1 == 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aZ {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
d:
	m.StepsLeft = b - 1
	Fn13460(m, l0, 18, 0)
	a = m.M
	b = m.StepsLeft
D:
	f = -1
H:
	if f < 0 {
		c = -1
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if uint64(E^9223372036854775807) < uint64(f) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = f
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, a0, f+E, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(a3) - 1
r:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	goto f
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	m.StepsLeft = b - 1
	S = m.T0[aU].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b
	return S
i:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	if t == 0 {
		goto J
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	u = t - Q
	if uint64(u) < uint64(l2) {
		goto K
	}
	v = l2
L:
	w = v
M:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m.StepsLeft = b - 1
	j = m.T0[aQ].(func(*base.Module, int32, int32, int64) int64)(m, l0, l1, w)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if j < 0 {
		goto N
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = R + j
	m.StepsLeft = b
	return j
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aF != 0 {
		goto O
	}
P:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if base.B2i32(r == 0) == 0 {
		goto Q
	}
R:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = s
	m.StepsLeft = b
	return s
y:
	if uint64(l2) <= 23 {
		goto S
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l1))) = P
	m.StepsLeft = b
	return 24
m:
	if l0 == 0 {
		c = i
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw == 0 {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ax != 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn26296(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn26296(m, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	G = l0 + 128
	aD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	Fn26296(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn26296(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	if 8 <= uint64(l2) {
		goto T
	}
	q = -1
U:
	m.StepsLeft = b
	return q
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m.StepsLeft = b - 1
	p = m.T0[as].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	if p != 0 {
		c = p
		goto c
	}
	goto f
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if an == 0 {
		c = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	m.StepsLeft = b
	return 0
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	L = m.T0[am].(func(*base.Module, int32, int64) int64)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return L
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		goto W
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	o = m.T0[ai].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto c
	}
	F = 0
	if l0 != 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return 0
z:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b
	return base.I64_extend_i32_u(base.B2i32(J == K))
W:
	if l0 != 0 {
		goto Z
	}
aa:
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto aa
a:
	m.StepsLeft = b
	return 0
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto Y
V:
	if l0 != 0 {
		goto ab
	}
ac:
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto ac
T:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av
	q = 8
	goto U
S:
	if l0 != 0 {
		goto ad
	}
ae:
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto ae
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	goto P
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, aK, r, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	goto R
J:
	w = l2
	goto M
K:
	v = u
	goto L
N:
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	if l0 != 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return -1
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto ag
e:
	if e == -1 {
		goto d
	}
	if uint64(e) <= uint64(d) {
		f = e
		goto H
	}
	goto d
E:
	B = -1
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(d) < uint64(l) {
		goto ah
	}
	C = l
ai:
	if l < 0 {
		goto aj
	}
	D = C
ak:
	e = D
	goto e
G:
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	z = 0
	if h < z {
		goto al
	}
	I = base.B2i32(uint64(h^9223372036854775807) < uint64(d))
am:
	if I != 0 {
		goto an
	}
	A = h + d
ao:
	e = A
	goto e
F:
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	x = 0
	if g < x {
		goto ap
	}
	H = base.B2i32(uint64(g^9223372036854775807) < uint64(k))
aq:
	if H != 0 {
		goto ar
	}
	y = g + k
as:
	e = y
	goto e
ap:
	H = base.B2i32(uint64(k) < uint64(x-g))
	goto aq
ar:
	y = -1
	goto as
al:
	I = base.B2i32(uint64(d) < uint64(z-h))
	goto am
an:
	A = -1
	goto ao
ah:
	C = B
	goto ai
aj:
	D = B
	goto ak
I:
	if l0 != 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return -1
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	goto au
C:
	if l0 != 0 {
		goto av
	}
aw:
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto aw
B:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if l0 != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b
	return -1
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	goto ay
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto b
}
func Fn14016(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, c, k, d, s, l, e, n, J, K, L, N, O, P, Q int32
	var R, S, T, t, f, u, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var o, ae, af, v, ag, ah, ai, aj, ak, al, am, an, ao, ap, g, w int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, x, p, h, aA, aB, y int32
	var aC, z, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, i, A, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, B, q, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, C, j, D, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, E, F, bh, bi int32
	var G, H int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O, Q, Y, aa, ak, am, au, aw, aH, aJ, aR, aT, a1, a3, bb, bd
	r = 0
	I = m.G0
	c = I - 560
	m.G0 = c
	base.MemoryFill(m, c+8, r, int32(552))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = G
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != 0 {
		goto c
	}
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	if s != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if d != 0 {
		goto g
	}
h:
	if k != 0 {
		goto i
	}
j:
	if d != 0 {
		goto k
	}
l:
	x = l0 + 8
	H = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(x))) = H
	if e != 0 {
		goto m
	}
n:
	if l != 0 {
		goto o
	}
p:
	if e != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q != 0 {
		goto s
	}
t:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	if B != 0 {
		goto u
	}
v:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+78)))
	if F&1 != 0 {
		goto w
	}
x:
	bi = F & 65526
	*(*uint16)(unsafe.Add(a, uint32(l0)+78)) = uint16(bi)
	m.G0 = c + 560
	m.StepsLeft = b
	return
c:
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	if J != 0 {
		goto y
	}
z:
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
y:
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		O = 75669648
		P = *(*int32)(unsafe.Add(a, _consts[105]))
		*(*int32)(unsafe.Add(a, _consts[105])) = P - L
		Q = 75669684
		R = *(*int32)(unsafe.Add(a, _consts[106]))
		*(*int32)(unsafe.Add(a, _consts[106])) = R - 1
		goto z
	}
a:
	m.StepsLeft = b
	return
e:
	f = s
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, _consts[102]))
	if U != 0 {
		goto B
	}
C:
	ac = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto A
	}
	goto f
B:
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 75669648
	Z = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = Z - W
	aa = 75669684
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = ab - 1
	goto C
g:
	o = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn13918(m, c+8, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v != 0 {
		o = v
		goto D
	}
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, _consts[102]))
	if ag != 0 {
		goto E
	}
F:
	ao = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
E:
	ah = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 75669648
	al = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = al - ai
	am = 75669684
	an = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = an - 1
	goto F
k:
	g = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, _consts[102]))
	if aq != 0 {
		goto H
	}
I:
	ay = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if w != 0 {
		g = w
		goto G
	}
	goto l
H:
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 75669648
	av = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = av - as
	aw = 75669684
	ax = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = ax - 1
	goto I
m:
	p = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if h == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if aA == 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn13919(m, c+8, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z != 0 {
		p = z
		goto J
	}
	goto n
K:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	y = aB - 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	if y != 0 {
		goto b
	}
	goto L
o:
	aD = *(*int32)(unsafe.Add(a, _consts[102]))
	if aD != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto p
M:
	aE = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 75669648
	aI = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = aI - aF
	aJ = 75669684
	aK = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aK - 1
	goto N
q:
	i = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, _consts[102]))
	if aN != 0 {
		goto P
	}
Q:
	aV = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if A != 0 {
		i = A
		goto O
	}
	goto r
P:
	aO = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 75669648
	aS = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = aS - aP
	aT = 75669684
	aU = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aU - 1
	goto Q
s:
	aX = *(*int32)(unsafe.Add(a, _consts[102]))
	if aX != 0 {
		goto R
	}
S:
	a5 = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto t
R:
	aY = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 75669648
	a2 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = a2 - aZ
	a3 = 75669684
	a4 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = a4 - 1
	goto S
u:
	j = B
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*int32)(unsafe.Add(a, _consts[102]))
	if a7 != 0 {
		goto U
	}
V:
	bf = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if D != 0 {
		j = D
		goto T
	}
	goto v
U:
	a8 = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 75669648
	bc = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = bc - a9
	bd = 75669684
	be = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = be - 1
	goto V
w:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh + 1
	goto x
}
func Fn14098(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var p, k, ar, as, at, d, B, l, q, au, C, D, r, av, E, F int32
	var s, aw, G, t, ax, H, I, u, ay, J, K, v, az, L, w, aA int32
	var N, O, P, x, aB, Q, R, e, f, S, aC, aD, i, aE, y, n int32
	var T, z, U, c, A, V, W, X, Y, Z, aa, ab, ac, ad, aF, ae int32
	var h, af int32
	var j, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, b, aq int64
	p = 0
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 45 {
		goto e
	}
	switch k - 43 {
	case 0:
		goto f
	default:
		y = l0
		n = k
		ag = j
	case 5:
		goto g
	}
h:
	if uint32((n-58)&255) < 246 {
		h = p
		goto c
	}
	if n&255 == 48 {
		goto i
	}
	c = y
	A = n
j:
	if 10 <= uint32((A-48)&255) {
		b = j
		goto a
	}
	ah = base.I64_extend_i32_u(A) & 15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((V-48)&255) {
		b = ah
		goto a
	}
	ai = ah*10 + base.I64_extend_i32_u(V)&15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((W-48)&255) {
		b = ai
		goto a
	}
	aj = ai*10 + base.I64_extend_i32_u(W)&15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((X-48)&255) {
		b = aj
		goto a
	}
	ak = aj*10 + base.I64_extend_i32_u(X)&15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((Y-48)&255) {
		b = ak
		goto a
	}
	al = ak*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((Z-48)&255) {
		b = al
		goto a
	}
	am = al*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((aa-48)&255) {
		b = am
		goto a
	}
	an = am*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((ab-48)&255) {
		b = an
		goto a
	}
	ao = an*10 + base.I64_extend_i32_u(ab)&15
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((ac-48)&255) {
		b = ao
		goto a
	}
	ap = ao*10 + base.I64_extend_i32_u(ac)&15
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((ad-48)&255) {
		b = ap
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aF-48)&255) < 10 {
		h = p
		goto c
	}
	b = ap*10 + base.I64_extend_i32_u(ad)&15
a:
	if 2147483647 < b+ag {
		h = p
		goto c
	}
	if k == 45 {
		goto k
	}
	aq = b
l:
	ae = base.I32_wrap_i64(aq)
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	h = 1
c:
	m.StepsLeft = g
	return h
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = i
	n = aE
	ag = o
	goto h
e:
	i = l0 + 1
	o = -1
	goto d
f:
	i = l0 + 1
	o = j
	goto d
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ar|32 != 120 {
		i = l0
		o = j
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[107]))))
	if at&8 == 0 {
		i = l0
		o = j
		goto d
	}
	d = l0
n:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	B = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if l == 48 {
		d = B
		goto n
	}
	q = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))))
	if au&8 == q {
		e = q
		f = q
		goto b
	}
	C = 1
	D = (int32(uint32(base.I32_extend8_s(l<<(uint(C)%32)))>>7)&9 + l) & 15
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))))
	if av&8 == 0 {
		e = D
		f = C
		goto b
	}
	E = 4
	F = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | D<<(uint(E)%32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[107]))))
	if aw&8 == 0 {
		goto o
	}
	G = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | F<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))))
	if ax&8 == 0 {
		e = G
		f = 3
		goto b
	}
	H = 4
	I = (int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15 | G<<(uint(H)%32)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[107]))))
	if ay&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 7
	K = (int32(uint32(base.I32_extend8_s(u<<1))>>(uint(J)%32))&9+u)&15 | I<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))))
	if az&8 == 0 {
		goto p
	}
	L = (int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15 | K<<4
	af = 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+af))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[107]))))
	if aA&af == 0 {
		e = L
		f = 6
		goto b
	}
	N = 7
	O = 9
	P = (int32(uint32(base.I32_extend8_s(w<<1))>>(uint(N)%32))&O+w)&15 | L<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))))
	if aB&8 == 0 {
		e = P
		f = N
		goto b
	}
	Q = 0
	R = P << 4
	if R < Q {
		h = Q
		goto c
	}
	e = R | (int32(uint32(base.I32_extend8_s(x<<1))>>7)&9+x)&15
	f = 8
b:
	S = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f+B+1))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[107]))))
	if aD&8 == S {
		ae = e
		goto m
	}
	h = S
	goto c
o:
	e = F
	f = 2
	goto b
p:
	e = K
	f = 5
	goto b
i:
	T = y
q:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	z = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if U == 48 {
		T = z
		goto q
	}
	c = z
	A = U
	goto j
k:
	aq = 0 - b
	goto l
}
func Fn14456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, z, h, X, A, B, Y, o, Z, aa, ab, ac, C, ad, ae, af int32
	var i, ag, ah, ai, aj, ak, p, al, am, an, q, ao, ap, aq, ar, r int32
	var e, j, D, f, as, E, F, at, au, av, aw, G, ax, ay, az, k int32
	var aA, aB, aC, aD, aE, s, aF, aG, aH, t, aI, aJ, aK, aL, u, c int32
	var aM, aN, aO, H, aP, aQ, g, aR, v, aS, I, l, aT, J, K, d int32
	var L, aU, aV, aW, w, x, aX, n int32
	var N, O, P, Q, y, R, S, T, U, V, aY int64
	_, _ = am, aG
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(W)+232))
	if z == 0 {
		goto f
	}
	h = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X != -429938 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B != 0 {
		d = B
		goto g
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if o != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, _consts[102]))
	if ab != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = aq
o:
	if r != 0 {
		e = r
		goto c
	}
	m.StepsLeft = b
	return 7
b:
	m.StepsLeft = b
	return n
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 4 <= L {
		goto p
	}
	w = L
q:
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+38)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w + x
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aX + x
	*(*int32)(unsafe.Add(a, uint32(d+w<<2+8))) = l1
	n = 0
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if A != 0 {
		h = A
		goto k
	}
	goto f
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(j)+232))
	if D != 0 {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F != 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	if av != 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = aK
v:
	if u == 0 {
		goto d
	}
	c = u
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -429938
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+232))
	*(*int32)(unsafe.Add(a, uint32(j)+232)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aO != 0 {
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	g = c
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 8619
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
w:
	v = 7
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aS)+232))
	if I == 0 {
		n = v
		goto b
	}
	l = I
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aT != -429938 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if K == 0 {
		n = v
		goto b
	}
	d = K
	goto g
m:
	m.StepsLeft = b - 1
	Z = Fn13942(m, o, 24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		r = Z
		goto o
	}
a:
	m.StepsLeft = b
	return 0
n:
	ac = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	C = m.T0[ac].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(ae) <= 23 {
		goto z
	}
A:
	N = *(*int64)(unsafe.Add(a, _consts[111]))
	if N <= 0 {
		goto i
	}
	O = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	P = base.I64_extend_i32_s(C)
	if N-P <= O {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
i:
	af = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	i = m.T0[af].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if i == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[105]))
	p = ai + ak
	*(*int32)(unsafe.Add(a, _consts[105])) = p
	al = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(al) < uint32(p) {
		goto D
	}
E:
	am = 75669684
	an = *(*int32)(unsafe.Add(a, _consts[106]))
	q = an + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = q
	ao = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(q) <= uint32(ao) {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = q
	e = i
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[110])) = 24
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	Q = *(*int64)(unsafe.Add(a, _consts[115]))
	if base.B2i32(Q == 0)|base.B2i32(O < Q-P) != 0 {
		goto i
	}
	m.StepsLeft = b
	return 7
C:
	m.StepsLeft = b
	return 7
D:
	*(*int32)(unsafe.Add(a, _consts[113])) = p
	goto E
d:
	m.StepsLeft = b - 1
	Fn14457(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto w
F:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H == 0 {
		g = f
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = f
	goto e
r:
	f = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as == -429938 {
		goto F
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if E != 0 {
		f = E
		goto G
	}
	goto s
t:
	m.StepsLeft = b - 1
	at = Fn13942(m, F, 20)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = at
	goto v
u:
	aw = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	G = m.T0[aw].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(ay) <= 19 {
		goto H
	}
I:
	R = *(*int64)(unsafe.Add(a, _consts[111]))
	if R <= 0 {
		goto j
	}
	S = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	T = base.I64_extend_i32_s(G)
	if R-T <= S {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
j:
	az = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	k = m.T0[az].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	s = aC + aE
	*(*int32)(unsafe.Add(a, _consts[105])) = s
	aF = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(aF) < uint32(s) {
		goto K
	}
L:
	aG = 75669684
	aH = *(*int32)(unsafe.Add(a, _consts[106]))
	t = aH + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = t
	aI = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(t) <= uint32(aI) {
		c = k
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = t
	c = k
	goto h
H:
	*(*int32)(unsafe.Add(a, _consts[110])) = 20
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	U = *(*int64)(unsafe.Add(a, _consts[115]))
	if base.B2i32(U == 0)|base.B2i32(S < U-T) != 0 {
		goto j
	}
	goto d
K:
	*(*int32)(unsafe.Add(a, _consts[113])) = s
	goto L
y:
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if J != 0 {
		l = J
		goto x
	}
	n = v
	goto b
p:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn14458(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aY
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aW
	w = 3
	goto q
}
func Fn15033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, bB, k, J, K, bC, bD, az, bE, aA, aB, bF, aC, d, l, L int32
	var aD, aE, s, aF, aG, aH, n, t, u, j, N, aI, v, aJ, aK, bG int32
	var w, bH, bI, o, bJ, bK, bL, bM, O, P, Q, aL, aM, x, R, c int32
	var S, bN, bO, aN, T, U, bP, aO, aP, V, W, X, bQ, aQ, bR, Y int32
	var y, aR, aS, aT, Z, aU, aV, aa, ab, aW, aX, ac, ad, aY, ae, af int32
	var aZ, ag, ah, a0, a1, a2, a3, a4, a5, a6, a7, bS, ai, a8, a9, aj int32
	var ba, ak, al, bb, am, an, bc, ao, ap, bd, be, z, A, bT, bf, bg int32
	var bh, bU, r, aq, ar, bi, bV, bj, e, f, as, bk, bl, bm, at, au int32
	var bW, bX, av, bn, bo, bp, bq, aw, ax, ay, B, C, br, bY, D, bZ int32
	var b0, b1, b2, b3, b4, b5, bs, bt, bu, E, b6, F, b7, b8, b9, bv int32
	var ca, G, H, I, cb, cc, bw, cd, g, h, bx, by, bz, ce, bA, p int32
	var q, cf int32
	i = 0
	bB = m.G0
	k = bB - 32
	m.G0 = k
	m.StepsLeft = a - 1
	J = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if uint32((K-48)&255) <= 2 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8854294)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bv = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 122, bv, bv)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	p = i
	q = i
c:
	m.StepsLeft = a - 1
	Fn15308(m, q)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.G0 = k + 32
	m.StepsLeft = a
	return p
e:
	p = 0
	q = bA
	goto c
f:
	bz = 0
	m.StepsLeft = a - 1
	Fn17007(m, bx, 9104265, bz)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	p = bz
	q = by
	goto c
b:
	if g == k {
		bA = h
		goto e
	}
	bx = g
	by = h
	goto f
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8854294)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bw = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, G, bw, bw)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = H
	h = I
	goto b
l:
	if J < 2 {
		goto m
	}
	if J == 2 {
		p = i
		q = i
		goto c
	}
	aA = 2
	aB = K*40 - 1920
	bF = int32(*(*int8)(unsafe.Add(b, uint32(l2)+1)))
	aC = l2 + aA
	d = k
	l = i
	L = i
	aD = J - aA
	aE = bF
	s = 24
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = aE - 32
	if aF != 14 {
		goto o
	}
	aG = 0
p:
	if aG != 0 {
		G = 131
		H = d
		I = L
		goto d
	}
	aH = 0
	n = aH
	t = aH
	u = aC
	j = L
	N = aD + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	v = base.I32_extend8_s(aI)
	aJ = aI - 32
	if base.B2i32(aJ == 0)|base.B2i32(aJ == 14) != 0 {
		goto r
	}
	if base.B2i32(uint32(v-48) < 10) == 0 {
		goto s
	}
	if t|base.B2i32(uint32(n) < 429496721) == 0 {
		goto t
	}
	if t == 0 {
		goto u
	}
	o = j
v:
	m.StepsLeft = a - 1
	bJ = Fn15397(m, o, 10)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		g = d
		h = o
		goto b
	}
	m.StepsLeft = a - 1
	bL = Fn15395(m, o, v-48)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		g = d
		h = o
		goto b
	}
	O = n
	P = 1
	Q = o
w:
	aL = 1
	aM = N - aL
	if 2 <= uint32(aM) {
		n = O
		t = P
		u = u + aL
		j = Q
		N = aM
		goto q
	}
	x = O
	R = P
	c = Q
	S = 0
x:
	if l == 0 {
		goto y
	}
	if R != 0 {
		goto g
	}
	aN = x
z:
	T = aN
	U = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = T & 127
	*(*uint8)(unsafe.Add(b, uint32(U+d))) = uint8(bP)
	aO = U + 1
	aP = int32(uint32(T) >> 7)
	if aP != 0 {
		T = aP
		U = aO
		goto A
	}
	e = aO
	f = d
	as = s
h:
	bk = e + l
	if l0 != 0 {
		goto B
	}
	F = bk
C:
	if 0 < S {
		aC = u + 1
		d = f
		l = F
		L = c
		aD = S
		aE = v
		s = as
		goto n
	}
	if f == k {
		p = F
		q = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn17007(m, f, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	p = F
	q = c
	goto c
m:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8854294)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 138, az, az)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE == 0 {
		bA = i
		goto e
	}
a:
	m.StepsLeft = a
	return 0
o:
	aG = aF
	goto p
r:
	x = n
	R = t
	c = j
	S = N - 2
	goto x
s:
	G = 130
	H = d
	I = j
	goto d
u:
	O = n*10 + v - 48
	P = 0
	Q = j
	goto w
t:
	if j != 0 {
		w = j
		goto i
	}
	m.StepsLeft = a - 1
	aK = Fn17702(m, 1)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aK != 0 {
		w = aK
		goto i
	}
	g = d
	h = 0
	goto b
i:
	m.StepsLeft = a - 1
	bH = Fn15315(m, w, n)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		g = d
		h = w
		goto b
	}
	o = w
	goto v
g:
	V = 0
	W = *(*int32)(unsafe.Add(b, uint32(c)+4))
	X = W - 1
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if bQ&4 != 0 {
		goto D
	}
	if W == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(b, uint32(c)))
	ai = *(*int32)(unsafe.Add(b, uint32(bS+X<<2)))
	a8 = 0
	a9 = 16
	aj = int32(uint32(ai) >> (uint(a9) % 32))
	if aj != 0 {
		goto F
	}
	ba = a8
G:
	if aj != 0 {
		goto H
	}
	ak = ai
I:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto J
	}
	bb = 0
K:
	if al != 0 {
		goto L
	}
	am = ak
M:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto N
	}
	bc = 0
O:
	if an != 0 {
		goto P
	}
	ao = am
Q:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto R
	}
	bd = 0
S:
	if ap != 0 {
		goto T
	}
	be = ao
U:
	z = X<<5 | base.B2i32(ai != a8) | ba | bb | bc | bd + base.B2i32(1 < uint32(be))
j:
	A = base.I32_div_s(z+6, int32(7))
	if s < A {
		goto V
	}
	r = d
	aq = s
W:
	if uint32(z+12) < 13 {
		goto X
	}
	ar = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bi = Fn15394(m, c, 128)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bi == -1 {
		g = r
		h = c
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(ar+r))) = uint8(bi)
	bj = ar + 1
	if A != bj {
		ar = bj
		goto Y
	}
	e = A
	f = r
	as = aq
	goto h
y:
	if base.B2i32(49 < uint32(K))|base.B2i32(uint32(x) <= 39) == 0 {
		goto Z
	}
	if R != 0 {
		goto aa
	}
	aN = x + aB
	goto z
Z:
	G = 147
	H = d
	I = c
	goto d
aa:
	m.StepsLeft = a - 1
	bN = Fn15395(m, c, aB)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		g = d
		h = c
		goto b
	}
	goto g
D:
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < aQ {
		goto ab
	}
	a6 = V
ac:
	if W != 0 {
		goto ad
	}
	a7 = 0
ae:
	z = a7
	goto j
ab:
	bR = *(*int32)(unsafe.Add(b, uint32(c)))
	Y = bR
	y = X
	aR = V
	aS = aQ
	aT = V
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y != 0 {
		goto ag
	}
	Z = -1
ah:
	aU = 0
	aV = 16
	aa = *(*int32)(unsafe.Add(b, uint32(Y)))
	ab = int32(uint32(aa) >> (uint(aV) % 32))
	if ab != 0 {
		goto ai
	}
	aW = aU
aj:
	aX = 0
	if ab != 0 {
		goto ak
	}
	ac = aa
al:
	ad = int32(uint32(ac) >> 8)
	if ad != 0 {
		goto am
	}
	aY = aX
an:
	if ad != 0 {
		goto ao
	}
	ae = ac
ap:
	af = int32(uint32(ae) >> 4)
	if af != 0 {
		goto aq
	}
	aZ = 0
ar:
	if af != 0 {
		goto as
	}
	ag = ae
at:
	ah = int32(uint32(ag) >> 2)
	if ah != 0 {
		goto au
	}
	a0 = 0
av:
	if ah != 0 {
		goto aw
	}
	a1 = ag
ax:
	if y != 0 {
		goto ay
	}
	a2 = aW | base.B2i32(aa != aX) | aY | aZ | a0 + base.B2i32(1 < uint32(a1))
az:
	a3 = (Z^-1)&32 + aR + a2
	a4 = 1
	a5 = aS - a4
	if a5 != 0 {
		Y = Y + 4
		y = y - a4
		aR = a3
		aS = a5
		aT = Z
		goto af
	}
	a6 = a3
	goto ac
ag:
	Z = aT
	goto ah
ai:
	aW = aV
	goto aj
ak:
	ac = ab
	goto al
am:
	aY = 8
	goto an
ao:
	ae = ad
	goto ap
aq:
	aZ = 4
	goto ar
as:
	ag = af
	goto at
au:
	a0 = 2
	goto av
aw:
	a1 = ah
	goto ax
ay:
	a2 = aU
	goto az
ad:
	a7 = a6
	goto ae
E:
	z = 0
	goto j
F:
	ba = a9
	goto G
H:
	ak = aj
	goto I
J:
	bb = 8
	goto K
L:
	am = al
	goto M
N:
	bc = 4
	goto O
P:
	ao = an
	goto Q
R:
	bd = 2
	goto S
T:
	be = ap
	goto U
V:
	if d != k {
		goto aA
	}
aB:
	bf = 0
	bg = A + 32
	m.StepsLeft = a - 1
	bh = Fn17003(m, bg, 9104265, bf)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bh == 0 {
		bx = bf
		by = c
		goto f
	}
	r = bh
	aq = bg
	goto W
aA:
	m.StepsLeft = a - 1
	Fn17007(m, d, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aB
X:
	e = 0
	f = r
	as = aq
	goto h
B:
	if l1 < bk {
		goto aC
	}
	if e < 2 {
		E = l
		goto k
	}
	if e&3 != 1 {
		goto aD
	}
	bq = e
	aw = l
aE:
	if uint32(e-2) < 3 {
		E = aw
		goto k
	}
	ax = bq + 4
	ay = aw
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = l0 + ay
	C = ax + f
	br = 5
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(C-br))))
	D = 128
	bZ = bY | D
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(C-6))))
	b1 = b0 | D
	*(*uint8)(unsafe.Add(b, uint32(B+1))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(C-7))))
	b3 = b2 | D
	*(*uint8)(unsafe.Add(b, uint32(B+2))) = uint8(b3)
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(C-8))))
	b5 = b4 | D
	*(*uint8)(unsafe.Add(b, uint32(B+3))) = uint8(b5)
	bs = 4
	bt = ay + bs
	bu = ax - bs
	if br < bu {
		ax = bu
		ay = bt
		goto aF
	}
	E = bt
k:
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(l0+E))) = uint8(b6)
	F = E + 1
	goto C
aC:
	G = 107
	H = f
	I = c
	goto d
aD:
	bl = 1
	bm = (e - bl) & 3
	at = e
	au = l
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(at+(f-bl)))))
	bX = bW | 128
	*(*uint8)(unsafe.Add(b, uint32(l0+au))) = uint8(bX)
	av = 1
	bn = au + av
	bo = at - av
	bp = bm - av
	if bp != 0 {
		bm = bp
		at = bo
		au = bn
		goto aG
	}
	bq = bo
	aw = bn
	goto aE
}
func Fn15995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ad, c, l, r, n, F, G, s, ae, H, af, I, ag, J, ah int32
	var K, L, t, N, o, ai, O, u, P, v, aj, Q, ak, w, R, S int32
	var al, T, am, U, V, an, W, X, Y, x, ao, ap, y, i, j, e int32
	var h, f, p, z, Z, aq, g, k, A, B, aa, q, C, ab, ac, ar int32
	var D, as int32
	var d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	E = 0
	ad = m.G0
	c = ad - 480
	m.G0 = c
	l = l1
	r = E
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		n = c + 288 + r
		F = 1
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		s = 4
		ae = int32(uint32(G) >> (uint(s) % 32))
		*(*uint8)(unsafe.Add(a, uint32(n+F))) = uint8(ae)
		H = 15
		af = G & H
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(af)
		I = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
		ag = int32(uint32(I) >> (uint(s) % 32))
		*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(ag)
		J = 2
		ah = I & H
		*(*uint8)(unsafe.Add(a, uint32(n+J))) = uint8(ah)
		K = r + s
		if K != 64 {
			l = l + J
			r = K
			continue
		}
		break
		break
	}
	L = 0
	t = L
	N = L
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		o = c + 288 + t
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		O = ai + N
		u = 8
		P = O + u
		v = 240
		aj = O - P&v
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aj)
		Q = o + 1
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		w = 4
		R = ak + base.I32_extend8_s(P)>>(uint(w)%32)
		S = R + u
		al = R - S&v
		*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(al)
		T = o + 2
		am = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		U = am + base.I32_extend8_s(S)>>(uint(w)%32)
		V = U + u
		an = U - V&v
		*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(an)
		W = base.I32_extend8_s(V) >> (uint(w) % 32)
		X = t + 3
		if X != 63 {
			t = X
			N = W
			continue
		}
		break
		break
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = d
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = Y
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+351)))
	ap = ao + W
	*(*uint8)(unsafe.Add(a, uint32(c)+351)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = d
	y = l0 + 120
	i = l0 + 80
	j = l0 + 40
	e = c + 208
	h = c + 168
	f = c + 248
	p = x
	z = E
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		Z = c + 8
		aq = int32(*(*int8)(unsafe.Add(a, uint32(c+288+p))))
		m.StepsLeft = b - 1
		Fn15998(m, Z, z, aq)
		a = m.M
		b = m.StepsLeft
		g = c + 128
		m.StepsLeft = b - 1
		Fn15999(m, g, l0, Z)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, l0, g, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, j, h, e)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, i, e, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, y, g, h)
		a = m.M
		b = m.StepsLeft
		if uint32(p) < 62 {
			p = p + 2
			z = z + 1
			continue
		}
		break
		break
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = aH
	k = c + 360
	m.StepsLeft = b - 1
	Fn16001(m, g, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, k, g, f)
	a = m.M
	b = m.StepsLeft
	A = c + 400
	m.StepsLeft = b - 1
	Fn16000(m, A, h, e)
	a = m.M
	b = m.StepsLeft
	B = c + 440
	m.StepsLeft = b - 1
	Fn16000(m, B, e, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16001(m, g, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, k, g, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, A, h, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, B, e, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16001(m, g, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, k, g, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, A, h, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, B, e, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16001(m, g, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, l0, g, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, j, h, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, i, e, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16000(m, y, g, h)
	a = m.M
	b = m.StepsLeft
	aa = 0
	q = aa
	C = aa
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ab = c + 8
		ac = c + 288
		ar = int32(*(*int8)(unsafe.Add(a, uint32(ac+q))))
		m.StepsLeft = b - 1
		Fn15998(m, ab, C, ar)
		a = m.M
		b = m.StepsLeft
		D = c + 128
		m.StepsLeft = b - 1
		Fn15999(m, D, l0, ab)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, l0, D, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, j, h, e)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, i, e, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn16000(m, y, D, h)
		a = m.M
		b = m.StepsLeft
		if uint32(q) < 62 {
			q = q + 2
			C = C + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	Fn17010(m, ac, 64)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 480
	m.StepsLeft = b
	return
}
func Fn16417(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, c, o, aE, aF, Z, aa, i, z, ab, ac, ad, aG, A, aH, B int32
	var p, C, aI, aJ, aK, d, q, aL, aM, aN, aO, D, E, ae, F, af int32
	var ag, aP, aQ, ah, r, G, aR, H, aS, ai, aj, aT, ak, aU, aV, aW int32
	var al, I, s, J, aX, K, aY, am, an, aZ, ao, a0, ap, a1, L, aq int32
	var a2, N, ar, g, a3, as, a4, a5, at, a6, a7, a8, a9, au, ba, bb int32
	var j, k, O, t, bc, av, u, l, v, bd, aw, be, f, e, bf, bg int32
	var bh, bi, w, P, bj, Q, bk, R, S, ax, T, bl, ay, az, bm, bn int32
	var bo, bp, U, V, W, bq, br, h, n, x, bs, bt, bu, bv, X, bw int32
	var bx, aA, by, bz, bA, Y int32
	var y, bB, bC, bD, bE, aB, bF, bG, bH, aC int64
	_, _, _ = bq, bu, bw
	aD = m.G0
	c = aD - 240
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa <= 0 {
		goto n
	}
	i = c + 36
	z = aa + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 0
	if o == ab {
		A = ab
		goto d
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == ac {
		A = ac
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = aG
d:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	p = z - 2
	C = 0
	if base.B2i32(B == C)|base.B2i32(p < C) != 0 {
		d = C
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI <= p {
		d = 0
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+p<<2)))
	d = aK
e:
	if d == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aL
	E = aN
	ae = aM
	F = aO
q:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = af
	y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aQ + 1
	if o == af {
		goto r
	}
	m.StepsLeft = b - 1
	aU = Fn16138(m, A, F)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
f:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	I = 0
	if base.B2i32(al == I)|base.B2i32(D == I) == I {
		goto s
	}
t:
	m.StepsLeft = b - 1
	ap = Fn16417(m, c+32)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aq
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	if ap != 0 {
		goto u
	}
b:
	N = 1
	ar = z - N
	if uint32(N) < uint32(ar) {
		z = ar
		goto o
	}
	h = 0
	n = -1
	x = N
c:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn17007(m, bs, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if h != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	bw = Fn15218(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if x != 0 {
		Y = n
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Y = n
g:
	m.G0 = c + 240
	m.StepsLeft = b
	return Y
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF != 0 {
		goto x
	}
	Z = -1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	goto m
x:
	Z = 0
	goto y
n:
	h = 0
	n = -1
	x = 1
	goto c
u:
	g = 0
	switch ap + 1 {
	case 0:
		goto z
	default:
		w = g
		P = g
	case 2:
		goto A
	}
h:
	if o == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Q = Fn15217(m, 58524484)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if Q != 0 {
		S = Q
		ax = Q
		goto i
	}
	R = 0
	U = R
	V = R
	W = R
j:
	m.StepsLeft = b - 1
	bq = Fn16106(m, V)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	h = U
	n = W
	x = base.B2i32(w == 0)
	goto c
p:
	q = 0
	D = q
	E = q
	ae = q
	F = q
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto f
	}
	r = F
	G = ah
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	H = Fn16829(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = b - 1
	ai = Fn16829(m, aS)
	a = m.M
	b = m.StepsLeft
	if H != ai {
		ak = ai
		goto D
	}
	aj = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aT != 0 {
		r = r + aj
		G = G + aj
		goto C
	}
	ak = H
D:
	if H-ak == 0 {
		goto f
	}
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	s = al
	J = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	m.StepsLeft = b - 1
	K = Fn16829(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	m.StepsLeft = b - 1
	am = Fn16829(m, aY)
	a = m.M
	b = m.StepsLeft
	if K != am {
		ao = am
		goto F
	}
	an = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aZ != 0 {
		s = s + an
		J = J + an
		goto E
	}
	ao = K
F:
	if K-ao != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a0 + 1
	goto t
k:
	h = 0
	n = g
	x = 1
	goto c
A:
	if aq == 0 {
		goto G
	}
	if L != 0 {
		goto H
	}
	j = g
I:
	k = c + 32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = 0
	if base.B2i32(O == t)|t == t {
		goto J
	}
	av = t
K:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = 8701568
	u = c + 52
	if j != 0 {
		goto L
	}
	f = u
M:
	e = c + 12
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8832100
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bh
	bD = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(e))) = aB
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bi
	bF = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = bG
	w = 0
	P = c + 32
	goto h
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a3 == 0 {
		Y = g
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	at = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	if at != 0 {
		w = at
		P = g
		goto h
	}
	goto k
G:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8483457)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn16181(m, 59, 786691, au, au)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto k
H:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = bb
	goto I
J:
	m.StepsLeft = b - 1
	bc = Fn26283(m, O)
	a = m.M
	b = m.StepsLeft
	av = bc
	goto K
L:
	l = c + 12
	v = 0
	if base.B2i32(j == v)|v == v {
		goto N
	}
	aw = v
O:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 8696207
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = be
	bB = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(u))) = bC
	f = c + 72
	goto M
N:
	m.StepsLeft = b - 1
	bd = Fn26283(m, j)
	a = m.M
	b = m.StepsLeft
	aw = bd
	goto O
i:
	m.StepsLeft = b - 1
	T = Fn16107(m, ax)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if T == 0 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(az)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+52))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, ae, T, w, P, bm, 9503, az+28)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	U = S
	V = T
	W = bo
	goto j
B:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = 0
	ax = bj
	goto i
P:
	ay = 0
	U = S
	V = ay
	W = ay
	goto j
v:
	m.StepsLeft = b - 1
	bu = Fn15231(m, h, 115, 0, c+12)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = base.I64_rotl(bH, int64(32))
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = aC
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = aC
	goto w
}
func Fn17208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, y, d, z, o, A, B, C, c, aF, e, aG, aH, V, aI int32
	var aJ, aK, W, aL, aM, aN, X, aO, aP, aQ, Y, aR, aS, aT, Z, aU int32
	var aV, aW, aa, aX, aY, aZ, ab, a0, a1, a2, ac, a3, a4, a5, ad, a6 int32
	var a7, a8, ae, a9, ba, bb, af, bc, bd, be, ag, bf, bg, bh, ah, bi int32
	var bj, bk, ai, bl, bm, bn, aj, bo, bp, bq, br, D, E, F, ak, al int32
	var G, k, H, p, I, J, K, i, bs, q, bt, am, bu, bv, an, bw int32
	var bx, ao, by, bz, bA, L, N, O, ap, l, g, f, h, j, aq, P int32
	var ar, bB, as, bC, bD, r, bE, bF, bG, Q, n, bH, bI, bJ, at, au int32
	var av, s, aw, bK, ax, ay, az, t, R, S, aA, u, v, bL, aB, bM int32
	var aC, bN, aD, bO, T, aE, bP, w int32
	var bQ, bR int64
	x = 0
	if l2 == x {
		goto c
	}
	if (l0|l1|l4)&3 != 0 {
		goto e
	}
	if 16 <= uint32(l2) {
		goto f
	}
	l = l0
	g = l1
	f = l2
	h = l4
a:
	if f == 0 {
		goto g
	}
	if f != 1 {
		goto h
	}
	n = 0
i:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n+h))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	bJ = bH ^ bI
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(bJ)
	at = n
j:
	if 14 < uint32(at) {
		goto d
	}
	au = 0
	av = (au - f) & 3
	if av == au {
		goto k
	}
	s = f
	aw = av
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s+h))))
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(bK)
	ax = 1
	ay = s + ax
	az = aw - ax
	if az != 0 {
		s = ay
		aw = az
		goto l
	}
	t = ay
m:
	if 12 < uint32(f) {
		goto d
	}
	R = g
	S = h
	aA = 16
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = R + t
	v = t + S
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bL)
	aB = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(v+aB))))
	*(*uint8)(unsafe.Add(a, uint32(u+aB))) = uint8(bM)
	aC = 2
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aC))))
	*(*uint8)(unsafe.Add(a, uint32(u+aC))) = uint8(bN)
	aD = 3
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(v+aD))))
	*(*uint8)(unsafe.Add(a, uint32(u+aD))) = uint8(bO)
	T = 4
	aE = aA - T
	if t != aE {
		R = R + T
		S = S + T
		aA = aE
		goto n
	}
d:
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, g, g, l3)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	w = g
o:
	if w == l4 {
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bR
c:
	m.StepsLeft = b
	return
f:
	G = l2
	H = l4
	I = x
	K = l1
	al = G
	k = H
	p = I
	J = K
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l1 + p
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	q = l0 + p
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bs ^ bt
	am = 4
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(q+am)))
	*(*int32)(unsafe.Add(a, uint32(i+am))) = bu ^ bv
	an = 8
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(q+an)))
	*(*int32)(unsafe.Add(a, uint32(i+an))) = bw ^ bx
	ao = 12
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(q+ao)))
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = by ^ bz
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, i, i, l3)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	L = 16
	N = p + L
	O = al - L
	if 15 < uint32(O) {
		G = O
		H = J
		I = N
		K = J + L
		al = G
		k = H
		p = I
		J = K
		goto p
	}
	ap = l1 + N
	l = l0 + N
	g = ap
	f = O
	h = ap - 16
	goto a
q:
	y = l2
	z = l4
	A = x
	C = l1
	U = y
	d = z
	o = A
	B = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = l1 + o
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l0 + o
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aH = aF ^ aG
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aH)
	V = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+V))))
	aK = aI ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(aK)
	W = 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	aN = aL ^ aM
	*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aN)
	X = 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	aQ = aO ^ aP
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(aQ)
	Y = 4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(aT)
	Z = 5
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+Z))))
	aW = aU ^ aV
	*(*uint8)(unsafe.Add(a, uint32(c+Z))) = uint8(aW)
	aa = 6
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+aa))))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(c+aa))) = uint8(aZ)
	ab = 7
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+ab))))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(c+ab))) = uint8(a2)
	ac = 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+ac))))
	a5 = a3 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(c+ac))) = uint8(a5)
	ad = 9
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+ad))))
	a8 = a6 ^ a7
	*(*uint8)(unsafe.Add(a, uint32(c+ad))) = uint8(a8)
	ae = 10
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e+ae))))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(c+ae))) = uint8(bb)
	af = 11
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+af))))
	be = bc ^ bd
	*(*uint8)(unsafe.Add(a, uint32(c+af))) = uint8(be)
	ag = 12
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+ag))))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(c+ag))) = uint8(bh)
	ah = 13
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e+ah))))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(c+ah))) = uint8(bk)
	ai = 14
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e+ai))))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(c+ai))) = uint8(bn)
	aj = 15
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+aj))))
	bq = bo ^ bp
	*(*uint8)(unsafe.Add(a, uint32(c+aj))) = uint8(bq)
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, c, c, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	D = 16
	E = o + D
	F = U - D
	if 15 < uint32(F) {
		y = F
		z = B
		A = E
		C = B + D
		U = y
		d = z
		o = A
		B = C
		goto r
	}
	ak = l1 + E
	l = l0 + E
	g = ak
	f = F
	h = ak - 16
	goto a
e:
	if 16 <= uint32(l2) {
		goto q
	}
	l = l0
	g = l1
	f = l2
	h = l4
	goto a
b:
	m.StepsLeft = b
	return
g:
	w = h
	goto o
h:
	j = -1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = g + j
	P = 1
	ar = j + h
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar+P))))
	as = l + j
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(as+P))))
	bD = bB ^ bC
	*(*uint8)(unsafe.Add(a, uint32(aq+P))) = uint8(bD)
	r = 2
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ar+r))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(as+r))))
	bG = bE ^ bF
	*(*uint8)(unsafe.Add(a, uint32(aq+r))) = uint8(bG)
	Q = j + r
	if 0-f&14+Q != -1 {
		j = Q
		goto s
	}
	if f&1 == 0 {
		at = Q
		goto j
	}
	n = j + 3
	goto i
k:
	t = f
	goto m
}
func Fn18012(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aP, f, o, aQ, l, d, e, n, p, B, C, D, q, E, j, F int32
	var G, aR, H, I, J, aS, aT, r, K, L, N, aU, O, aV, aW, P int32
	var Q, s, R, g, S, T, aX, U, V, W, aY, aZ, t, X, Y, Z int32
	var a0, aa, a1, a2, ab, a3, a4, ac, ad, ae, u, af, h, ag, ah, a5 int32
	var ai, aj, ak, a6, a7, v, al, am, an, a8, ao, a9, ba, bb, bc, bd int32
	var ap, aq, ar, as, w, x, i, at, au, be, av, aw, ax, bf, bg, y int32
	var ay, az, aA, bh, aB, bi, bj, bk, bl, bm, z, k, aC, aD, bn, aE int32
	var aF, aG, bo, bp, A, aH, aI, aJ, bq, aK, br, bs, aL, bt, bu, bv int32
	var bw, c, bx, by, aM, bz, aN, bA, bB, bC, aO int32
	aP = m.G0
	f = aP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 0
	m.StepsLeft = a - 1
	o = Fn17017(m, l0)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	l = 0
	d = o
	e = o
	n = 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if int32(1)<<(uint(p)%32)&9217 != 0 {
		goto e
	}
	B = 0
f:
	if B == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if n == 2 {
		goto h
	}
	z = 108
	if w&255 == 0 {
		c = z
		goto a
	}
	k = d
	aC = w
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = base.I32_extend8_s(aC)
	if uint32(aD) <= 127 {
		goto j
	}
	aE = 0
k:
	if aE != 0 {
		goto l
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bo == 0 {
		c = z
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn26283(m, k)
	b = m.M
	a = m.StepsLeft
	A = bp
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 1 {
		goto n
	}
	aH = 1
	aI = A - aH
	aJ = int32(*(*int8)(unsafe.Add(b, uint32(A+k-aH))))
	if uint32(aJ) <= 127 {
		goto o
	}
	aK = 0
p:
	if aK != 0 {
		A = aI
		goto m
	}
	br = 0
	*(*uint8)(unsafe.Add(b, uint32(aI+k+1))) = uint8(br)
n:
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bs == 0 {
		c = z
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	bt = Fn18003(m, k, aL, aL, f+12)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt == 0 {
		goto c
	}
q:
	m.StepsLeft = a - 1
	Fn17007(m, o, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(b, uint32(f)+12))
	aO = bw
r:
	m.G0 = f + 16
	m.StepsLeft = a
	return aO
c:
	aN = 0
	m.StepsLeft = a - 1
	Fn17007(m, o, 9104265, aN)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Fn17713(m, bB, 9106)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		aO = aN
		goto r
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8430005)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, c, aM, aM)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto c
e:
	B = base.B2i32(uint32(p) <= 13)
	goto f
g:
	if n == 1 {
		goto s
	}
	if p != 44 {
		goto t
	}
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(ae)
	u = 109
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if af == ae {
		c = u
		goto a
	}
	h = d
	ag = af
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = base.I32_extend8_s(ag)
	if uint32(ah) <= 127 {
		goto v
	}
	ai = 0
w:
	if ai != 0 {
		goto x
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if a6 == 0 {
		c = u
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn26283(m, h)
	b = m.M
	a = m.StepsLeft
	v = a7
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 1 {
		goto z
	}
	al = 1
	am = v - al
	an = int32(*(*int8)(unsafe.Add(b, uint32(h+v-al))))
	if uint32(an) <= 127 {
		goto A
	}
	ao = 0
B:
	if ao != 0 {
		v = am
		goto y
	}
	a9 = 0
	*(*uint8)(unsafe.Add(b, uint32(h+am+1))) = uint8(a9)
z:
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ba == 0 {
		c = u
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn26283(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bc = Fn18003(m, l, h, bb, f+12)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto c
	}
	ap = 1
	aq = 0
	ar = e + ap
	as = ap
C:
	l = aq
	d = ar
	e = e + 1
	n = as
	goto d
s:
	C = p - 44
	if C != 0 {
		goto D
	}
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(Q)
	s = 108
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if R == Q {
		c = s
		goto a
	}
	g = d
	S = R
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = base.I32_extend8_s(S)
	if uint32(T) <= 127 {
		goto F
	}
	U = 0
G:
	if U != 0 {
		goto H
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aY == 0 {
		c = s
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn26283(m, g)
	b = m.M
	a = m.StepsLeft
	t = aZ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 1 {
		goto J
	}
	X = 1
	Y = t - X
	Z = int32(*(*int8)(unsafe.Add(b, uint32(g+t-X))))
	if uint32(Z) <= 127 {
		goto K
	}
	aa = 0
L:
	if aa != 0 {
		t = Y
		goto I
	}
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(g+Y+1))) = uint8(a1)
J:
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if a2 == 0 {
		c = s
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	a3 = Fn18003(m, g, ab, ab, f+12)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 == 0 {
		goto c
	}
	ac = 1
	ad = e + ac
	l = g
	d = ad
	e = ad
	n = ac
	goto d
D:
	if C != 14 {
		aq = l
		ar = d
		as = 1
		goto C
	}
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(D)
	q = 108
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if E == D {
		c = q
		goto a
	}
	j = d
	F = E
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = base.I32_extend8_s(F)
	if uint32(G) <= 127 {
		goto N
	}
	H = 0
O:
	if H != 0 {
		goto P
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aS == 0 {
		c = q
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn26283(m, j)
	b = m.M
	a = m.StepsLeft
	r = aT
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 1 {
		goto R
	}
	K = 1
	L = r - K
	N = int32(*(*int8)(unsafe.Add(b, uint32(j+r-K))))
	if uint32(N) <= 127 {
		goto S
	}
	O = 0
T:
	if O != 0 {
		r = L
		goto Q
	}
	aV = 0
	*(*uint8)(unsafe.Add(b, uint32(j+L+1))) = uint8(aV)
R:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aW == 0 {
		c = q
		goto a
	}
	P = e + 1
	l = j
	d = P
	e = P
	n = 2
	goto d
N:
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(G<<1)+uint32(_consts[116]))))
	H = base.B2i32(8&aR != 0)
	goto O
P:
	I = j + 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if J != 0 {
		j = I
		F = J
		goto M
	}
	c = q
	goto a
S:
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(N<<1)+uint32(_consts[116]))))
	O = base.B2i32(8&aU != 0)
	goto T
F:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(T<<1)+uint32(_consts[116]))))
	U = base.B2i32(8&aX != 0)
	goto G
H:
	V = g + 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if W != 0 {
		g = V
		S = W
		goto E
	}
	c = s
	goto a
K:
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(Z<<1)+uint32(_consts[116]))))
	aa = base.B2i32(8&a0 != 0)
	goto L
t:
	e = e + 1
	n = 2
	goto d
v:
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(ah<<1)+uint32(_consts[116]))))
	ai = base.B2i32(8&a5 != 0)
	goto w
x:
	aj = h + 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ak != 0 {
		h = aj
		ag = ak
		goto u
	}
	c = u
	goto a
A:
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[116]))))
	ao = base.B2i32(8&a8 != 0)
	goto B
h:
	x = 109
	if w&255 == 0 {
		c = x
		goto a
	}
	i = d
	at = w
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = base.I32_extend8_s(at)
	if uint32(au) <= 127 {
		goto V
	}
	av = 0
W:
	if av != 0 {
		goto X
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bf == 0 {
		c = x
		goto a
	}
	m.StepsLeft = a - 1
	bg = Fn26283(m, i)
	b = m.M
	a = m.StepsLeft
	y = bg
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 1 {
		goto Z
	}
	ay = 1
	az = y - ay
	aA = int32(*(*int8)(unsafe.Add(b, uint32(i+y-ay))))
	if uint32(aA) <= 127 {
		goto aa
	}
	aB = 0
ab:
	if aB != 0 {
		y = az
		goto Y
	}
	bi = 0
	*(*uint8)(unsafe.Add(b, uint32(i+az+1))) = uint8(bi)
Z:
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bj == 0 {
		c = x
		goto a
	}
	m.StepsLeft = a - 1
	bk = Fn26283(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bl = Fn18003(m, l, i, bk, f+12)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		goto q
	}
	goto c
V:
	be = int32(*(*uint16)(unsafe.Add(b, uint32(au<<1)+uint32(_consts[116]))))
	av = base.B2i32(8&be != 0)
	goto W
X:
	aw = i + 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if ax != 0 {
		i = aw
		at = ax
		goto U
	}
	c = x
	goto a
aa:
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(aA<<1)+uint32(_consts[116]))))
	aB = base.B2i32(8&bh != 0)
	goto ab
j:
	bn = int32(*(*uint16)(unsafe.Add(b, uint32(aD<<1)+uint32(_consts[116]))))
	aE = base.B2i32(8&bn != 0)
	goto k
l:
	aF = k + 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if aG != 0 {
		k = aF
		aC = aG
		goto i
	}
	c = z
	goto a
o:
	bq = int32(*(*uint16)(unsafe.Add(b, uint32(aJ<<1)+uint32(_consts[116]))))
	aK = base.B2i32(8&bq != 0)
	goto p
}
func Fn20848(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, aj, b, e, ak, j, w, al, h, am, an, ao, F, ap, G, k int32
	var H, I, J, x, K, L, N, O, P, Q, R, S, T, U, y, aq int32
	var V, W, X, n, ar, s, z, as, at, Y, au, av, aw, ax, ay, az int32
	var aA, Z, aB, aC, aa, t, u, aD, aE, aF, ab, aG, aH, A, o, i int32
	var aI, aJ, p, q, v, aK, l, aL, aM, aN, aO, aP, ac, aQ, B, aR int32
	var aS, aT, aU, ad, ae, aV, aW, C, aX, aY, aZ, a0, a1, af, a2, D int32
	var r, a3, a4, ag, ah, ai, a5, a6, a7, a8, a9, ba, E, bb, bc, f int32
	var g, bd, be, bf int32
	var bg, bh, bi, bj int64
	_ = aK
	d = 0
	aj = m.G0
	b = aj - 1312
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = d
	j = *(*int32)(unsafe.Add(a, uint32(e)+136))
	w = *(*int32)(unsafe.Add(a, uint32(e)+100))
	al = *(*int32)(unsafe.Add(a, uint32(e)+128))
	h = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if h != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Z = Fn20856(m, e, l1, b+1308, b+648, b)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = Z
	if Z != 0 {
		f = d
		g = d
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+648))
	t = aC - aa
	if t == 0 {
		f = d
		g = d
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn20765(m, w, t, b+1304)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aE != 0 {
		f = u
		g = d
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+308))
	m.StepsLeft = c - 1
	ab = Fn20798(m, ak, aF+aa, u, t)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = ab
	if ab != 0 {
		f = u
		g = d
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1308))
	A = aH
	o = t
	i = u
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1372)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(e)+316))
	bg = *(*int64)(unsafe.Add(a, uint32(aI+A<<3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1364)) = bg
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+304))
	p = aJ + A*252
	bh = *(*int64)(unsafe.Add(a, uint32(p)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+1380)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(p)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+1388)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(p)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+1396)) = bj
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+1360)) = q
	v = 0
	aK = base.B2i32(v <= q)
	if v <= q {
		goto g
	}
	l = v
h:
	if uint32(l) <= uint32(o) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = 9
	f = i
	g = d
b:
	m.StepsLeft = c - 1
	Fn20720(m, w, f)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(be)+161)) = uint8(g)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	m.G0 = b + 1312
	m.StepsLeft = c
	return bf
e:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = c - 1
	F = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, l1, b+648)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = F
	if F != 0 {
		f = d
		g = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+652))
	k = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if uint32(G) < uint32(k) {
		f = d
		g = d
		goto b
	}
	if k == 0 {
		goto j
	}
	H = k & 3
	I = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if 4 <= uint32(k) {
		goto k
	}
	R = 0
	S = I
l:
	T = R
	U = H
	y = S
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = aq | T<<8
	W = 1
	X = U - W
	if X != 0 {
		T = V
		U = X
		y = y + W
		goto m
	}
	n = V
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1308)) = n
	ar = *(*int32)(unsafe.Add(a, uint32(e)+300))
	if uint32(ar) <= uint32(n) {
		goto n
	}
	s = G - k
	m.StepsLeft = c - 1
	z = Fn20765(m, w, s, b+1304)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	Y = 0
	if at|base.B2i32(s == Y) == Y {
		goto o
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	m.StepsLeft = c - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, aw, b+648)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aA == 0 {
		A = n
		o = s
		i = z
		goto f
	}
	f = z
	g = d
	goto b
a:
	m.StepsLeft = c
	return 0
j:
	n = 0
	goto c
k:
	J = k & -4
	x = I - 4
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = 4
	L = x + K
	N = J - K
	if N != 0 {
		J = N
		x = L
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = 16711935
	Q = base.I32_rotr(O&P, int32(8)) | base.I32_rotr(O, int32(24))&P
	if H == 0 {
		n = Q
		goto c
	}
	R = Q
	S = x + 8
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = 9
	f = 0
	g = d
	goto b
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+648))
	av = *(*int32)(unsafe.Add(a, uint32(e)+288))
	base.MemoryCopy(m, z, au+av, s)
	goto p
g:
	l = q
	goto h
i:
	if v <= q {
		goto r
	}
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	if aN != 0 {
		goto t
	}
	B = b + 648
	aR = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = c - 1
	m.T0[aR].(func(*base.Module, int32, int32, int32))(m, B, l0, 1)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = c - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, e, p, b)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = b
	ad = i + l
	ae = o - l
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = c - 1
	C = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, B, ad, ae)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = C
	if C&255 != 164 {
		D = C
		r = 0
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+160)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	m.StepsLeft = c - 1
	af = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, B, ad, ae)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = af
	D = af
	r = 1
d:
	if base.B2i32(h == 0)|D != 0 {
		f = i
		g = r
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if a4 == 0 {
		f = i
		g = r
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = (ag + ag>>31 + 32768) & -65536 >> 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = (ah + ah>>31 + 32768) & -65536 >> 16
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = (ai + ai>>31 + 32768) & -65536 >> 16
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	m.StepsLeft = c - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, a5, l1, 0, b+648)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+648))
	E = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ba << (uint(E) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bb << (uint(E) % 32)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bc << (uint(E) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = a8
	f = i
	g = r
	goto b
r:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = c - 1
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, i, o, 4330)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto s
t:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m.StepsLeft = c - 1
	ac = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l0, i+l, o-l)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = ac
	D = ac
	r = 0
	goto d
}
func Fn21007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var i, P, Q, f, j, R, S, x, y, g, p, ap, h, q, T, k int32
	var aq, ar, as, r, at, s, z, au, A, B, U, a8, t, C, V, D int32
	var av, aw, ax, ay, az, b, aA, u, l, aB, aC, aD, E, e, F, W int32
	var X, a9, Y, aE, aF, ba, aG, aH, bb, aI, Z, aJ, v, n, aa, ab int32
	var aK, aL, ac, aM, aN, bc, ad, bd, ae, af, aO, G, be, ag, ah, bf int32
	var ai, aP, aj, bg, ak, aQ, H, bh, bi, al, w, I, bj, bk, o, J int32
	var K, bl, am, bm, an, aR, bn, aS, aT, c, aU, aV, aW int32
	var ao, aX, aY, bo, aZ, L, a0, a1, bp, a2, N, a3, a4, bq, a5, O int64
	var a6, a7, br int64
	_, _, _ = ba, bb, bk
	i = 0
	if l3 != 0 {
		goto i
	}
j:
	P = l0
	Q = 4
	f = i
	j = i
	R = i
	S = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = P
	y = Q
	g = R
	p = S
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto l
	}
	ap = x + 1
	if base.B2i32(uint32(x+2) <= uint32(l1))|base.B2i32(uint32(l1) < uint32(ap)) != 0 {
		h = ap
		goto c
	}
	c = 0
a:
	if p != 0 {
		goto m
	}
	aU = c
n:
	m.StepsLeft = a
	return aU
i:
	*(*int32)(unsafe.Add(d, uint32(l3))) = 0
	goto j
d:
	x = h
	y = q
	g = aV
	p = aW
	goto k
c:
	q = 4 - y
	T = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	k = int32(uint32(T)>>(uint(y)%32)) & 15
	if k == 14 {
		goto o
	}
	if uint32(k) <= 9 {
		goto p
	}
	if k != 10 {
		ay = T
		az = h
		b = f
		aA = q
		u = k
		l = i
		aB = g
		goto e
	}
	ar = T
	as = h
	r = f
	at = q
	s = i
	z = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = ar
	A = as
	B = at
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto s
	}
	U = A + 1
	if base.B2i32(uint32(A+2) <= uint32(l1))|base.B2i32(uint32(l1) < uint32(U)) == 0 {
		goto t
	}
	a8 = int32(*(*uint8)(unsafe.Add(d, uint32(U))))
	t = a8
	C = U
u:
	V = 4 - B
	D = int32(uint32(t&255)>>(uint(B)%32)) & 15
	if 9 < uint32(D) {
		goto v
	}
	if r|D == 0 {
		goto w
	}
	if base.B2i32(r < 214748364)&base.B2i32(s < 9) == 0 {
		au = t
		A = C
		B = V
		goto r
	}
	av = s + 1
	aw = z
	ax = D + r*10
x:
	ar = t
	as = C
	r = ax
	at = V
	s = av
	z = aw
	goto q
l:
	h = x
	goto c
o:
	aV = g
	aW = 1
	goto d
p:
	if base.B2i32(f < 214748364) == 0 {
		goto y
	}
	aq = 0
	if f|k == aq {
		P = h
		Q = q
		f = aq
		R = g
		S = p
		goto b
	}
	P = h
	Q = q
	f = k + f*10
	j = j + 1
	R = g
	S = p
	goto b
y:
	aV = g + 1
	aW = p
	goto d
e:
	if uint32(u-11) <= 1 {
		goto z
	}
	Z = 0
	if b == Z {
		c = Z
		goto a
	}
	aJ = Z
A:
	v = l2 + aB + aJ
	if l3 != 0 {
		goto B
	}
	H = v + j
	if 5 < H {
		goto C
	}
	if H < -5 {
		goto f
	}
	if 0 <= H {
		goto D
	}
	bh = *(*int32)(unsafe.Add(d, uint32(25236016-H<<2)))
	bi = base.I32_div_s(b, bh)
	al = bi
	w = l + j
E:
	I = 10
	bj = base.I32_div_s(al, I)
	bk = base.B2i32(w == I)
	if w == I {
		goto F
	}
	o = al
G:
	if w == I {
		goto H
	}
	J = w
I:
	if 0 < J {
		goto J
	}
	bn = *(*int32)(unsafe.Add(d, uint32(25236016-J<<2)))
	aS = bn * o
	if 32767 < aS {
		goto K
	}
	aT = aS << 16
L:
	c = aT
	goto a
s:
	t = au
	C = A
	goto u
t:
	c = 0
	goto a
v:
	ay = t
	az = C
	b = r
	aA = V
	u = D
	l = s
	aB = z
	goto e
w:
	av = s
	aw = z - 1
	ax = 0
	goto x
f:
	c = 0
	goto a
z:
	aC = 0
	aD = ay
	E = az
	e = aC
	F = aA
	W = aC
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto N
	}
	X = E + 1
	if base.B2i32(uint32(E+2) <= uint32(l1))|base.B2i32(uint32(l1) < uint32(X)) == 0 {
		goto O
	}
	a9 = int32(*(*uint8)(unsafe.Add(d, uint32(X))))
	Y = a9
	aE = X
P:
	aF = int32(uint32(Y&255)>>(uint(F)%32)) & 15
	if uint32(aF) <= 9 {
		goto Q
	}
	if b == 0 {
		goto R
	}
	bb = base.B2i32(u == 12)
	if W == 0 {
		goto S
	}
	if u == 12 {
		goto f
	}
	c = 2147483647
	goto a
N:
	Y = aD
	aE = E
	goto P
O:
	c = 0
	goto a
Q:
	ba = base.B2i32(1000 < e)
	if 1000 < e {
		goto T
	}
	aG = aF + e*10
U:
	if 1000 < e {
		goto V
	}
	aH = W
W:
	aD = Y
	E = aE
	e = aG
	F = 4 - F
	W = aH
	goto M
T:
	aG = e
	goto U
V:
	aH = 1
	goto W
R:
	c = 0
	goto a
S:
	if u == 12 {
		goto X
	}
	aI = e
Y:
	aJ = aI
	goto A
X:
	aI = 0 - e
	goto Y
B:
	n = v + j
	aa = l + j
	if aa <= 5 {
		goto Z
	}
	aO = aa << 2
	G = *(*int32)(unsafe.Add(d, uint32(aO)+uint32(_consts[117])))
	be = base.I32_div_s(b, G)
	if 32768 <= be {
		goto aa
	}
	aj = 0
	a2 = base.I64_extend_i32_s(G)
	bg = base.B2i32(G < aj)
	if G < aj {
		goto ab
	}
	N = a2
ac:
	if N == 0 {
		goto ad
	}
	a3 = base.I64_extend_i32_s(b)
	if b < 0 {
		goto ae
	}
	a4 = a3
af:
	bq = base.I64_div_u_s(a4<<16+int64(uint64(N)>>1), N)
	ak = base.I32_wrap_i64(bq)
ag:
	if base.B2i32(b < 0)^bg != 0 {
		goto ah
	}
	aQ = ak
ai:
	*(*int32)(unsafe.Add(d, uint32(l3))) = n - 5
	c = aQ
	goto a
Z:
	if 32768 <= b {
		goto aj
	}
	if n <= 0 {
		goto g
	}
	aL = 5
	if uint32(aL) <= uint32(n) {
		goto ak
	}
	ac = n
al:
	aM = ac - aa
	if aM <= 0 {
		goto g
	}
	aN = n - ac
	bc = *(*int32)(unsafe.Add(d, uint32(aM<<2)+uint32(_consts[118])))
	ad = bc * b
	if ad < 32768 {
		ae = ad
		af = aN
		goto h
	}
	bd = base.I32_div_u_s(ad, int32(10))
	ae = bd
	af = aN + 1
h:
	*(*int32)(unsafe.Add(d, uint32(l3))) = af
	c = ae << 16
	goto a
aj:
	ao = base.I64_extend_i32_s(int32(10))
	if ao == 0 {
		goto am
	}
	aX = base.I64_extend_i32_s(b)
	if b < 0 {
		goto an
	}
	aY = aX
ao:
	bo = base.I64_div_u_s(aY<<16+int64(uint64(ao)>>1), ao)
	ab = base.I32_wrap_i64(bo)
ap:
	if base.B2i32(b < 0)^0 != 0 {
		goto aq
	}
	aK = ab
ar:
	*(*int32)(unsafe.Add(d, uint32(l3))) = v - l + 1
	c = aK
	goto a
am:
	ab = 2147483647
	goto ap
an:
	aY = 0 - aX
	goto ao
aq:
	aK = 0 - ab
	goto ar
g:
	ae = b
	af = v - l
	goto h
ak:
	ac = aL
	goto al
aa:
	ag = *(*int32)(unsafe.Add(d, uint32(aO)+uint32(_consts[119])))
	ah = 0
	aZ = base.I64_extend_i32_s(ag)
	bf = base.B2i32(ag < ah)
	if ag < ah {
		goto as
	}
	L = aZ
at:
	if L == 0 {
		goto au
	}
	a0 = base.I64_extend_i32_s(b)
	if b < 0 {
		goto av
	}
	a1 = a0
aw:
	bp = base.I64_div_u_s(a1<<16+int64(uint64(L)>>1), L)
	ai = base.I32_wrap_i64(bp)
ax:
	if base.B2i32(b < 0)^bf != 0 {
		goto ay
	}
	aP = ai
az:
	*(*int32)(unsafe.Add(d, uint32(l3))) = n - 4
	c = aP
	goto a
as:
	L = 0 - aZ
	goto at
au:
	ai = 2147483647
	goto ax
av:
	a1 = 0 - a0
	goto aw
ay:
	aP = ah - ai
	goto az
ab:
	N = 0 - a2
	goto ac
ad:
	ak = 2147483647
	goto ag
ae:
	a4 = 0 - a3
	goto af
ah:
	aQ = aj - ak
	goto ai
C:
	c = 2147483647
	goto a
D:
	al = b
	w = l - v
	goto E
F:
	o = bj
	goto G
H:
	J = 9
	goto I
J:
	K = *(*int32)(unsafe.Add(d, uint32(J<<2)+uint32(_consts[118])))
	bl = base.I32_div_s(o, K)
	if 32767 < bl {
		goto aA
	}
	am = 0
	a5 = base.I64_extend_i32_s(K)
	bm = base.B2i32(K < am)
	if K < am {
		goto aB
	}
	O = a5
aC:
	if O == 0 {
		goto aD
	}
	a6 = base.I64_extend_i32_s(o)
	if o < 0 {
		goto aE
	}
	a7 = a6
aF:
	br = base.I64_div_u_s(a7<<16+int64(uint64(O)>>1), O)
	an = base.I32_wrap_i64(br)
aG:
	if base.B2i32(o < 0)^bm != 0 {
		goto aH
	}
	aR = an
aI:
	c = aR
	goto a
aA:
	c = 0
	goto a
aB:
	O = 0 - a5
	goto aC
aD:
	an = 2147483647
	goto aG
aE:
	a7 = 0 - a6
	goto aF
aH:
	aR = am - an
	goto aI
K:
	aT = 2147483647
	goto L
m:
	aU = 0 - c
	goto n
}
func Fn21171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, d, ak, al, k, e, w, x, y, am, z, A, B, an, C, D int32
	var E, ao, g, h, i, n, q, r, s, ap, f, F, l, aq, ar, as int32
	var at, au, av, G, t, H, aw, I, ax, J, ay, K, L, u, N, o int32
	var v, O, P, az, aA, Q, b, p, aB, R, S, T, U, aC, aD, aE int32
	var V, aF, W, aG, aH, aI, aJ, X, Y, Z, aa, aK, aL, aM, ab, aN int32
	var ac, aO, aP, aQ, aR, ad, ae, af, ag, aS, aT, aU, ah, aV, ai, aW int32
	var aX, j int32
	aj = m.G0
	d = aj - 16
	m.G0 = d
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al != 1 {
		j = 6
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l0 + base.B2i32(l1 != 0)*36 + 16
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	y = Fn21188(m, e, (w+w>>31+32768)&-65536>>16, (x+x>>31+32768)&-65536>>16, k, d)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if y != 0 {
		j = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = c - 1
	B = Fn21188(m, e, (z+z>>31+32768)&-65536>>16, (A+A>>31+32768)&-65536>>16, k, d+4)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if B != 0 {
		j = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = c - 1
	E = Fn21188(m, e, (C+C>>31+32768)&-65536>>16, (D+D>>31+32768)&-65536>>16, k, d+8)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if E != 0 {
		j = E
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n != 0 {
		goto e
	}
f:
	t = n + 1
	H = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(t) <= uint32(H) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	I = n&-8 + 8
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = c - 1
	J = Fn20723(m, k, 16, H, I, ax, d+12)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != 0 {
		j = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	L = J
h:
	u = 0
	N = 4
	o = L + t<<(uint(N)%32)
	*(*int32)(unsafe.Add(a, uint32(o-N))) = u
	v = o - 16
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	O = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if O != 0 {
		goto i
	}
	Q = u
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	b = v
	p = Q
c:
	if uint32(p) <= uint32(i) {
		goto k
	}
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = aF + int32(uint32(i)>>3)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aH = aG | int32(base.Ui32(int32(128))>>(uint(i&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aI) <= uint32(h) {
		goto m
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = aN + int32(uint32(h)>>3)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aP = aO | int32(base.Ui32(int32(128))>>(uint(h&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aQ) <= uint32(g) {
		goto o
	}
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = aV + int32(uint32(g)>>3)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aX = aW | int32(base.Ui32(int32(128))>>(uint(g&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aX)
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto d
b:
	m.StepsLeft = c
	return
e:
	q = 3
	r = 128
	s = 7
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = ap
	F = n
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(i) < uint32(l) {
		goto r
	}
s:
	if uint32(h) < uint32(l) {
		goto t
	}
u:
	if uint32(g) < uint32(l) {
		goto v
	}
w:
	G = F - 1
	if G != 0 {
		f = f + 16
		F = G
		goto q
	}
	goto f
r:
	aq = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(i)>>(uint(q)%32))))))
	if int32(uint32(r)>>(uint(i&s)%32))&ar != 0 {
		b = f
		p = l
		goto c
	}
	goto s
t:
	as = *(*int32)(unsafe.Add(a, uint32(f+8)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(h)>>(uint(q)%32))))))
	if int32(uint32(r)>>(uint(h&s)%32))&at != 0 {
		b = f
		p = l
		goto c
	}
	goto u
v:
	au = *(*int32)(unsafe.Add(a, uint32(f+8)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(g)>>(uint(q)%32))))))
	if int32(uint32(r)>>(uint(g&s)%32))&av != 0 {
		b = f
		p = l
		goto c
	}
	goto w
g:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = aw
	goto h
i:
	P = int32(uint32(O) >> 3)
	if P != 0 {
		goto x
	}
y:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = aA
	goto j
x:
	az = *(*int32)(unsafe.Add(a, uint32(o-8)))
	base.MemoryFill(m, az, int32(0), P)
	goto y
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	R = 3
	S = int32(uint32(i+8) >> (uint(R) % 32))
	T = int32(uint32(aB) >> (uint(R) % 32))
	if uint32(T) < uint32(S) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	goto l
z:
	U = (S + 7) & 1073741816
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aD = Fn20723(m, k, 1, T, U, aC, d+12)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != 0 {
		j = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U << 3
	goto A
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	X = 3
	Y = int32(uint32(h+8) >> (uint(X) % 32))
	Z = int32(uint32(aJ) >> (uint(X) % 32))
	if uint32(Z) < uint32(Y) {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	goto n
B:
	aa = (Y + 7) & 1073741816
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aL = Fn20723(m, k, 1, Z, aa, aK, d+12)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != 0 {
		j = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa << 3
	goto C
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	ad = 3
	ae = int32(uint32(g+8) >> (uint(ad) % 32))
	af = int32(uint32(aR) >> (uint(ad) % 32))
	if uint32(af) < uint32(ae) {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	goto p
D:
	ag = (ae + 7) & 1073741816
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aT = Fn20723(m, k, 1, af, ag, aS, d+12)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah != 0 {
		j = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag << 3
	goto E
}
func Fn21253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, ad, ae, af, D, ag, ah, ai, t, aj, ak, al, am, l, an int32
	var ao, E, u, v, F, ap, aq, e, ar, g, as, at, au, av, G, aw int32
	var H, I, ax, w, x, J, ay, K, az, L, aA, aB, aC, N, O, P int32
	var Q, y, R, n, S, z, f, o, h, i, p, q, A, aD, B, T int32
	var U, aE, aF, aG, aH, d, aI, aJ, c, aK, C, aL, aM, j, r, aN int32
	var V, aO, aP, aQ, s, W, aR, aS, X, aT, aU, Y, aV, Z, aW, k int32
	var aa int32
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if uint32(ab) < uint32(l0+4) {
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	D = ae | af<<8
	if uint32(ad) < uint32(l0+D) {
		goto k
	}
	t = D
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if uint32(t) < uint32(aj-l0) {
		goto m
	}
	l = t
n:
	if uint32(l) <= 15 {
		goto o
	}
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	E = ao << 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	v = E | u
	F = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if base.B2i32(u&1 == F)|base.B2i32(uint32(ap) < 2) == F {
		goto q
	}
r:
	e = v & 65534
	if uint32(l) < uint32(e<<2+16) {
		goto s
	}
t:
	g = int32(uint32(v) >> 1)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if uint32(as) < 2 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	H = G | aw<<8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if (I|G)&1 != 0 {
		goto u
	}
v:
	w = 1
	x = int32(uint32(H) >> (uint(w) % 32))
	J = 8
	if base.B2i32(base.B2i32(uint32(H&65534) < uint32(g))|base.B2i32(uint32(g) < uint32(x))|base.B2i32(int32(uint32(at<<(uint(J)%32)|I)>>(uint(w)%32))+x != g) == 0)&base.B2i32(x == w<<(uint(au<<(uint(J)%32)|av)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	K = l0 + 14
	az = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if uint32(az) < 2 {
		goto f
	}
	L = e + K
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L-2))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L-1))))
	if aA<<8|aB == 65535 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	if g == 0 {
		goto w
	}
	N = l0 + e + 16
	O = N + e
	P = O + e
	Q = P + e
	y = 1
	R = g - y
	n = 0
	S = n
	z = n
	f = P
	o = K
	h = n
	i = n
	p = N
	q = O
	A = int32(uint32(u+E)>>(uint(y)%32))*6 + l0 + 17
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = 8
	T = aD << (uint(B) % 32)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = aG | aH<<(uint(B)%32)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	c = aI | aJ<<(uint(B)%32)
	if uint32(d) < uint32(c) {
		goto y
	}
z:
	C = T | U
	if base.B2i32(h == 0)|base.B2i32(uint32(z) < uint32(c)) != 0 {
		j = i
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if aL != 0 {
		goto A
	}
	if base.B2i32(uint32(z) <= uint32(d))&base.B2i32(uint32(S) <= uint32(c)) == 0 {
		goto B
	}
	j = i | 2
d:
	if C == 0 {
		goto b
	}
	if C != 65535 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	Z = 65535
	if base.B2i32(base.B2i32(h != R)|base.B2i32(1 < uint32(aV))|base.B2i32(c != Z) == 0)&base.B2i32(d == Z) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	k = 2
	aa = h + 1
	if aa != int32(uint32(v)>>(uint(y)%32)) {
		S = c
		z = d
		f = f + k
		o = o + k
		h = aa
		i = j
		p = p + k
		q = q + k
		A = A + k
		goto x
	}
	m.StepsLeft = b
	return j
i:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if ag != 0 {
		goto D
	}
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	t = ai - l0
	goto l
D:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto E
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if 2 <= uint32(ak) {
		goto F
	}
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	l = am - l0
	goto n
F:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto G
o:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = i
	goto d
B:
	j = i | 1
	goto d
C:
	r = f + C
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if aN != 0 {
		goto H
	}
	V = 65535
	if base.B2i32(base.B2i32(h != R)|base.B2i32(c != V) == 0)&base.B2i32(d == V) != 0 {
		goto c
	}
	if uint32(r) < uint32(Q) {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if uint32(r+(d-c)<<1+2) <= uint32(aO) {
		goto c
	}
g:
	m.StepsLeft = b - 1
	Fn20737(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if base.B2i32(aQ == 0)|base.B2i32(uint32(d) <= uint32(c)) != 0 {
		goto b
	}
	s = T + U
	W = c
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s+A))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s+f))))
	X = aR | aS<<8
	if X == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32((aE<<8|aF+X)&65535) < uint32(aT) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn20737(m, l1, 16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	Y = W + 1
	if uint32(Y) < uint32(d) {
		s = s + 2
		W = Y
		goto I
	}
	goto b
H:
	if base.B2i32(uint32(r) < uint32(Q))|base.B2i32(uint32(l0+l) < uint32(r+(d-c)<<1+2)) != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn21376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, al, bp, w, am, an, L, r, bq, k, ao, br, bs, bt, bu int32
	var bv, g, bw, bx, ap, aq, ar, s, by, as, at, N, l, au, O, P int32
	var av, x, aw, ax, ay, bz, bA, az, aA, aB, aC, aD, aE, Q, aF, c int32
	var aG, aH, bB, bC, y, t, bD, bE, bF, bG, bH, bI, aI, aJ, R, bJ int32
	var bK, z, aK, S, aL, aM, bL, aN, bM, n, aO, T, aP, aQ, aR, aS int32
	var bN, bO, U, o, aT, A, bP, bQ, bR, bS, V, W, aU, aV, aW, aX int32
	var aY, X, B, Y, Z, aZ, a0, aa, a1, a2, a3, a4, a5, a6, bT, a7 int32
	var a8, u, e, C, h, bU, a9, D, ab, E, bV, ba, F, ac, G, bW int32
	var ad, H, ae, I, bX, bb, bc, i, j, v, bd, bY, J, af, bZ, be int32
	var bf, bg, bh, ag, bi, ah, p, q, K, bj, b0, bk, bl, bm, bn, bo int32
	var f int32
	var ai, aj int64
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	d = l0 + 884
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+904)))
	if bp == ak {
		goto i
	}
j:
	z = 6
	aK = 0
	if base.B2i32(l1 == aK)|base.B2i32(al == aK) != 0 {
		f = z
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	m.StepsLeft = b - 1
	aL = Fn26283(m, l1)
	a = m.M
	b = m.StepsLeft
	aM = 0
	if base.B2i32(aL == aM)|base.B2i32(S == aM) != 0 {
		f = z
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = bL + 8
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(al)+14)))
	n = aN
	aO = S
	T = aN + S<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	aR = 8
	aS = aP | aQ<<(uint(aR)%32)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bM == bN|bO<<(uint(aR)%32) {
		goto l
	}
	bo = aO - 1
	if bo != 0 {
		n = n + 4
		aO = bo
		T = T + aS*10
		goto k
	}
	f = z
a:
	m.StepsLeft = b
	return f
i:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	w = 8
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if am == 0 {
		f = w
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = an
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if bq == 1111770656 {
		goto n
	}
o:
	ao = r + 16
	if uint32(ao) < uint32(an+am<<4) {
		r = ao
		goto m
	}
	f = w
	goto a
p:
	br = *(*int32)(unsafe.Add(a, uint32(r+8)))
	m.StepsLeft = b - 1
	bs = Fn20793(m, L, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	if bs|base.B2i32(uint32(k) < 8) != 0 {
		f = w
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn20800(m, L, k, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if bu != 0 {
		f = w
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+884))
	*(*int32)(unsafe.Add(a, uint32(l0)+888)) = g + k
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bw|bx<<8 != 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = 16711935
	ar = 8
	s = base.I32_rotr(ap&aq, ar) | base.I32_rotr(ap, int32(24))&aq
	if uint32(s) < uint32(ar) {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	as = 8
	at = by << (uint(as) % 32)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	l = at | N
	if base.B2i32(uint32(k) <= uint32(s))|base.B2i32(uint32(int32(uint32(s-as)>>2)) < uint32(l)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+896)) = k - s
	au = g + s
	*(*int32)(unsafe.Add(a, uint32(l0)+892)) = au
	O = g + 8
	P = O + l<<2
	if l == 0 {
		R = P
		goto g
	}
	av = N & 3
	if av != 0 {
		goto q
	}
	aE = O
	Q = P
	aF = l
r:
	if uint32(N|at-1) < 3 {
		R = Q
		goto g
	}
	c = aE
	aG = Q
	aH = aF
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	y = 8
	t = 10
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aI = aG + (bB|bC<<(uint(y)%32))*t + (bD|bE<<(uint(y)%32))*t + (bF|bG<<(uint(y)%32))*t + (bH|bI<<(uint(y)%32))*t
	aJ = aH - 4
	if aJ != 0 {
		c = c + 16
		aG = aI
		aH = aJ
		goto s
	}
	R = aI
g:
	if uint32(R) <= uint32(au) {
		goto t
	}
f:
	m.StepsLeft = b - 1
	Fn20802(m, L, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto e
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	m.StepsLeft = b
	return 8
n:
	k = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if k != 0 {
		goto p
	}
	goto o
e:
	m.StepsLeft = b
	return 0
t:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+904)) = uint8(bK)
	goto j
q:
	x = O
	aw = P
	ax = av
	ay = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	az = aw + (bz|bA<<8)*10
	aA = 1
	aB = ay - aA
	aC = x + 4
	aD = ax - aA
	if aD != 0 {
		x = aC
		aw = az
		ax = aD
		ay = aB
		goto u
	}
	aE = aC
	Q = az
	aF = aB
	goto r
l:
	if aS == 0 {
		f = z
		goto a
	}
	U = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = U + T
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	if aT&16 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	V = bP | (bQ<<16 | bR<<24 | bS<<8)
	if uint32(A) <= uint32(V) {
		goto b
	}
	W = A - V
	if uint32(W) <= uint32(aL) {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o+6)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+892))
	aW = V + aV
	if W == 0 {
		goto w
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aX == 0 {
		goto x
	}
	aY = 1
	X = l1 + aY
	B = aW
	Y = W - aY
	Z = aX
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(Y == aZ)|(base.B2i32(Z != a0)|base.B2i32(a0 == aZ)) != 0 {
		a3 = B
		a4 = Z
		goto z
	}
	aa = 1
	a1 = B + aa
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a2 != 0 {
		X = X + aa
		B = a1
		Y = Y - aa
		Z = a2
		goto y
	}
	a3 = a1
	a4 = 0
z:
	a5 = a3
	a6 = a4
A:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a7 = a6 - bT
B:
	if a7 != 0 {
		goto b
	}
	a8 = 16711935
	u = base.I32_rotr(aU, int32(24))&a8 | base.I32_rotr(aU&a8, int32(8))
	switch aT & 15 {
	case 0, 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	bn = U + 10
	if aP*10+aQ*2560 != bn {
		U = bn
		goto v
	}
	f = 6
	goto a
w:
	a7 = 0
	goto B
x:
	a5 = aW
	a6 = 0
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	m.StepsLeft = b
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b
	return 0
C:
	if uint32(A) <= uint32(u) {
		goto b
	}
	e = u + aV
	C = 0
	h = A - u
	if base.B2i32(e&3 == C)|base.B2i32(h == C) == C {
		goto F
	}
	i = e
	j = h
	v = base.B2i32(h != C)
d:
	if v == 0 {
		goto h
	}
	bd = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(bd == bY)|base.B2i32(uint32(j) < 4) == bd {
		goto G
	}
	bi = i
	ah = j
H:
	if ah == 0 {
		goto h
	}
	p = bi
	q = ah
c:
	K = p
	bj = q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 0 == b0 {
		goto J
	}
	bk = 1
	bl = bj - bk
	if bl != 0 {
		K = K + bk
		bj = bl
		goto I
	}
h:
	bm = 0
K:
	if bm == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
F:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bU == 0 {
		goto L
	}
	a9 = 1
	D = h - a9
	ab = 0
	E = e + a9
	if base.B2i32(E&3 == ab)|base.B2i32(D == ab) != 0 {
		i = E
		j = D
		v = base.B2i32(D != ab)
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bV == 0 {
		p = E
		q = D
		goto c
	}
	ba = 2
	F = h - ba
	ac = 0
	G = e + ba
	if base.B2i32(G&3 == ac)|base.B2i32(F == ac) != 0 {
		i = G
		j = F
		v = base.B2i32(F != ac)
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bW == 0 {
		p = G
		q = F
		goto c
	}
	ad = 3
	H = h - ad
	ae = 0
	I = e + ad
	if base.B2i32(I&ad == ae)|base.B2i32(H == ae) != 0 {
		i = I
		j = H
		v = base.B2i32(H != ae)
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bX == 0 {
		p = I
		q = H
		goto c
	}
	bb = 4
	bc = h - bb
	i = e + bb
	j = bc
	v = base.B2i32(bc != 0)
	goto d
L:
	p = e
	q = h
	goto c
G:
	J = i
	af = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	be = bZ ^ 0
	bf = -2139062144
	if (16843008-be|be)&bf != bf {
		p = J
		q = af
		goto c
	}
	bg = 4
	bh = J + bg
	ag = af - bg
	if 3 < uint32(ag) {
		J = bh
		af = ag
		goto M
	}
	bi = bh
	ah = ag
	goto H
J:
	bm = K
	goto K
}
func Fn22882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c4, c, R, c5, bb, bc, S, s, bd, be, bf, bg, T, U, c6, V int32
	var bh, W, X, l, bi, k, bj, bk, o, e, bl, bm, Y, bn, t, c7 int32
	var Z, c8, bo, bp, bq, u, aa, ab, br, bs, ac, ad, bt, bu, bv, v int32
	var ae, bw, c9, bx, af, ag, by, bz, ah, bA, bB, bC, w, ai, x, bD int32
	var aj, bE, ak, bF, da, al, db, dc, dd, bG, i, y, bH, am, de, df int32
	var dg, dh, bI, di, p, bJ, dj, dk, n, bK, bL, an, f, bM, bN, ao int32
	var bO, z, dl, ap, dm, bP, bQ, bR, A, aq, ar, bS, bT, as, at, bU int32
	var bV, bW, B, au, bX, dn, bY, av, aw, bZ, b0, ax, b1, b2, b3, C int32
	var ay, D, b4, az, b5, aA, b6, do, aB, dp, dq, dr, b7, j, aC, b8 int32
	var q, b9, E, ds, dt, r, ca, cb, cc, cd, ce, aD, g, cf, cg, aE int32
	var ch, F, du, aF, dv, ci, cj, ck, G, aG, aH, cl, cm, aI, aJ, cn int32
	var co, cp, H, aK, cq, dw, cr, aL, aM, cs, ct, aN, cu, cv, cw, I int32
	var aO, J, cx, aP, cy, aQ, cz, dx, aR, dy, dz, dA, cA, aS, cB, aT int32
	var cC, dB, dC, K, aU, dD, cD, cE, aV, cF, aW, h, cG, cH, aX, cI int32
	var L, dE, aY, dF, cJ, cK, cL, N, aZ, a0, cM, cN, a1, a2, cO, cP int32
	var cQ, O, a3, cR, dG, cS, a4, a5, cT, cU, a6, cV, cW, cX, P, a7 int32
	var Q, cY, a8, cZ, a9, c0, dH, ba, c1, dI, dJ, c2, c3, d int32
	_ = c6
	c4 = m.G0
	c = c4 - 208
	m.G0 = c
	R = int32(uint32(l1) >> 5)
	c5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bb = l0 + c5
	bc = bb + 2
	S = int32(*(*uint16)(unsafe.Add(b, uint32(bb))))
	if uint32(S) <= 1 {
		goto v
	}
	s = R & 65535
	bd = 0
	be = 0
	bf = S
	bg = S
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(uint32(bd+bg) >> 1)
	U = int32(*(*uint16)(unsafe.Add(b, uint32(bc+T*6))))
	c6 = base.B2i32(uint32(s) < uint32(U))
	if uint32(s) < uint32(U) {
		goto x
	}
	V = bf
y:
	bh = V & 65535
	if uint32(s) < uint32(U) {
		goto z
	}
	W = T
A:
	X = W & 65535
	if X < bh-1 {
		bd = X
		be = W
		bf = V
		bg = bh
		goto w
	}
	l = s
	bi = X * 6
B:
	k = bi + bc
	if l5 != 2 {
		goto C
	}
	bj = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if uint32(bj) <= uint32(l) {
		goto D
	}
	bk = bj << 5
	if bk < l2 {
		goto E
	}
	o = l2
F:
	if base.B2i32(l3 == 0)|base.B2i32(o <= l1) != 0 {
		i = o
		goto d
	}
	e = l1
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e < 64976 {
		goto k
	}
	bl = 30
	if uint32(e) < 65008 {
		t = bl
		goto e
	}
	if 1114111 < uint32(e) {
		goto k
	}
	bm = 65534
	if e&bm == bm {
		t = bl
		goto e
	}
k:
	m.StepsLeft = a - 1
	Y = Fn22441(m, e)
	b = m.M
	a = m.StepsLeft
	if Y == 18 {
		goto H
	}
	if 32 < uint32(Y) {
		Z = 8579841
		goto I
	}
	t = Y
e:
	c7 = *(*int32)(unsafe.Add(b, uint32(t<<2)+uint32(_consts[120])))
	Z = c7
I:
	c8 = 60
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(c8)
	bo = c + 1
	bp = 199
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bq != 0 {
		goto J
	}
	v = bo
	ae = bp
	bw = 3
K:
	if ae&65535 != 0 {
		goto L
	}
	af = v
	ag = 0
M:
	if e != 0 {
		goto N
	}
	w = 4
O:
	if ag&65535 == 0 {
		goto l
	}
	ai = e
	x = w
	bD = ag
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = ai & 15
	if uint32(aj) < 10 {
		goto Q
	}
	bE = aj + 55
R:
	*(*uint8)(unsafe.Add(b, uint32(x+(af-1)))) = uint8(bE)
	ak = bD - 1
	bF = ai >> 4
	if base.B2i32(bF == 0)&base.B2i32(x < 2) != 0 {
		goto S
	}
	if ak&65535 != 0 {
		ai = bF
		x = x - 1
		bD = ak
		goto P
	}
S:
	if ak&65535 == 0 {
		goto l
	}
	da = 62
	*(*uint8)(unsafe.Add(b, uint32(af+w))) = uint8(da)
l:
	al = (w + bw) & 65535
	db = 0
	*(*uint8)(unsafe.Add(b, uint32(c+al))) = uint8(db)
	if al != 0 {
		goto T
	}
U:
	bG = e + 1
	if o != bG {
		e = bG
		goto G
	}
	i = o
d:
	y = l2 - 1
	bH = int32(uint32(y) >> 5)
	am = bH & 65535
	if am == l {
		goto V
	}
	dh = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bI = l0 + dh
	di = int32(*(*uint16)(unsafe.Add(b, uint32(bI))))
	p = bI + di*6 + 2
	bJ = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if bJ == l {
		goto W
	}
	if uint32(l) <= uint32(bJ) {
		j = k
		goto c
	}
	n = k + 6
	if base.B2i32(l5 != 2)|base.B2i32(uint32(p) <= uint32(n)) != 0 {
		j = n
		goto c
	}
	bK = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if base.B2i32(l3 == 0)|base.B2i32(uint32(bK) <= uint32(l)) != 0 {
		j = n
		goto c
	}
	bL = bK << 5
	if bL < l2 {
		goto X
	}
	an = l2
Y:
	if an <= i {
		j = n
		goto c
	}
	f = i
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f < 64976 {
		goto m
	}
	bM = 30
	if uint32(f) < 65008 {
		z = bM
		goto f
	}
	if 1114111 < uint32(f) {
		goto m
	}
	bN = 65534
	if f&bN == bN {
		z = bM
		goto f
	}
m:
	m.StepsLeft = a - 1
	ao = Fn22441(m, f)
	b = m.M
	a = m.StepsLeft
	if ao == 18 {
		goto aa
	}
	if 32 < uint32(ao) {
		ap = 8579841
		goto ab
	}
	z = ao
f:
	dl = *(*int32)(unsafe.Add(b, uint32(z<<2)+uint32(_consts[120])))
	ap = dl
ab:
	dm = 60
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(dm)
	bP = c + 1
	bQ = 199
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bR != 0 {
		goto ac
	}
	B = bP
	au = bQ
	bX = 3
ad:
	if au&65535 != 0 {
		goto ae
	}
	av = B
	aw = 0
af:
	if f != 0 {
		goto ag
	}
	C = 4
ah:
	if aw&65535 == 0 {
		goto n
	}
	ay = f
	D = C
	b4 = aw
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = ay & 15
	if uint32(az) < 10 {
		goto aj
	}
	b5 = az + 55
ak:
	*(*uint8)(unsafe.Add(b, uint32(D+(av-1)))) = uint8(b5)
	aA = b4 - 1
	b6 = ay >> 4
	if base.B2i32(b6 == 0)&base.B2i32(D < 2) != 0 {
		goto al
	}
	if aA&65535 != 0 {
		ay = b6
		D = D - 1
		b4 = aA
		goto ai
	}
al:
	if aA&65535 == 0 {
		goto n
	}
	do = 62
	*(*uint8)(unsafe.Add(b, uint32(av+C))) = uint8(do)
n:
	aB = (C + bX) & 65535
	dp = 0
	*(*uint8)(unsafe.Add(b, uint32(c+aB))) = uint8(dp)
	if aB != 0 {
		goto am
	}
an:
	b7 = f + 1
	if an != b7 {
		f = b7
		goto Z
	}
	j = n
c:
	if uint32(p) <= uint32(j) {
		K = i
		aU = j
		goto g
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if uint32(aC) < uint32(am) {
		goto ao
	}
	cB = i
	aT = j
	cC = aC
ap:
	if cC != bH&65535 {
		K = cB
		aU = aT
		goto g
	}
	m.StepsLeft = a - 1
	dB = Fn22883(m, l0, aT, y&-32, y, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	d = dB
a:
	m.G0 = c + 208
	m.StepsLeft = a
	return d
v:
	l = R & 65535
	bi = 0
	goto B
x:
	V = T
	goto y
z:
	W = be
	goto A
o:
	if l3 == 0 {
		goto aq
	}
	cF = 1114112
	if cF <= l2 {
		goto ar
	}
	aW = l2
as:
	if aW <= aV {
		goto at
	}
	h = aV
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < 64976 {
		goto p
	}
	cG = 30
	if uint32(h) < 65008 {
		L = cG
		goto h
	}
	if 1114111 < uint32(h) {
		goto p
	}
	cH = 65534
	if h&cH == cH {
		L = cG
		goto h
	}
p:
	m.StepsLeft = a - 1
	aX = Fn22441(m, h)
	b = m.M
	a = m.StepsLeft
	if aX == 18 {
		goto av
	}
	if 32 < uint32(aX) {
		aY = 8579841
		goto aw
	}
	L = aX
h:
	dE = *(*int32)(unsafe.Add(b, uint32(L<<2)+uint32(_consts[120])))
	aY = dE
aw:
	dF = 60
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(dF)
	cJ = c + 1
	cK = 199
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cL != 0 {
		goto ax
	}
	O = cJ
	a3 = cK
	cR = 3
ay:
	if a3&65535 != 0 {
		goto az
	}
	a4 = O
	a5 = 0
aA:
	if h != 0 {
		goto aB
	}
	P = 4
aC:
	if a5&65535 == 0 {
		goto q
	}
	a7 = h
	Q = P
	cY = a5
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = a7 & 15
	if uint32(a8) < 10 {
		goto aE
	}
	cZ = a8 + 55
aF:
	*(*uint8)(unsafe.Add(b, uint32(Q+(a4-1)))) = uint8(cZ)
	a9 = cY - 1
	c0 = a7 >> 4
	if base.B2i32(c0 == 0)&base.B2i32(Q < 2) != 0 {
		goto aG
	}
	if a9&65535 != 0 {
		a7 = c0
		Q = Q - 1
		cY = a9
		goto aD
	}
aG:
	if a9&65535 == 0 {
		goto q
	}
	dH = 62
	*(*uint8)(unsafe.Add(b, uint32(a4+P))) = uint8(dH)
q:
	ba = (P + cR) & 65535
	c1 = 0
	*(*uint8)(unsafe.Add(b, uint32(c+ba))) = uint8(c1)
	if ba == c1 {
		goto r
	}
	m.StepsLeft = a - 1
	dI = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, h, 2, c, ba)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	if dI != 0 {
		goto r
	}
	d = 0
	goto a
aH:
	d = 0
	goto a
C:
	i = l1
	goto d
D:
	i = l1
	goto d
E:
	o = bk
	goto F
H:
	if e&-1024 == 55296 {
		goto aI
	}
	bn = 32
aJ:
	t = bn
	goto e
aI:
	bn = 31
	goto aJ
J:
	u = bo
	aa = bp
	ab = 1
	br = bq
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa&65535 != 0 {
		goto aL
	}
	ac = u
	ad = 0
aM:
	bt = 1
	bu = ab + bt
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(Z+bu&65535-bt))))
	if bv != 0 {
		u = ac
		aa = ad
		ab = bu
		br = bv
		goto aK
	}
	v = ac
	ae = ad
	bw = ab + 3
	goto K
aL:
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(br)
	bs = 1
	ac = u + bs
	ad = aa - bs
	goto aM
L:
	c9 = 45
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(c9)
	bx = 1
	af = v + bx
	ag = ae - bx
	goto M
N:
	by = 0
	bz = e
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = by + 1
	bA = bz >> 4
	if bA != 0 {
		by = ah
		bz = bA
		goto aN
	}
	bB = 4
	if uint32(ah) <= uint32(bB) {
		goto aO
	}
	bC = ah
aP:
	w = bC
	goto O
aO:
	bC = bB
	goto aP
Q:
	bE = aj | 48
	goto R
T:
	m.StepsLeft = a - 1
	dc = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, e, 2, c, al)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc == 0 {
		goto aH
	}
	goto U
b:
	m.StepsLeft = a
	return 0
aQ:
	if l5 == 2 {
		aV = i
		goto o
	}
	d = 1
	goto a
V:
	de = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if de != R&65535 {
		goto aQ
	}
	m.StepsLeft = a - 1
	df = Fn22883(m, l0, k, i, y, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	d = df
	goto a
aR:
	j = k + 6
	goto c
W:
	if i&31 == 0 {
		j = k
		goto c
	}
	m.StepsLeft = a - 1
	dj = Fn22883(m, l0, k, i, l<<5|31, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	if dj != 0 {
		goto aR
	}
	d = 0
	goto a
X:
	an = bL
	goto Y
aS:
	d = 0
	goto a
aa:
	if f&-1024 == 55296 {
		goto aT
	}
	bO = 32
aU:
	z = bO
	goto f
aT:
	bO = 31
	goto aU
ac:
	A = bP
	aq = bQ
	ar = 1
	bS = bR
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq&65535 != 0 {
		goto aW
	}
	as = A
	at = 0
aX:
	bU = 1
	bV = ar + bU
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(ap+bV&65535-bU))))
	if bW != 0 {
		A = as
		aq = at
		ar = bV
		bS = bW
		goto aV
	}
	B = as
	au = at
	bX = ar + 3
	goto ad
aW:
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(bS)
	bT = 1
	as = A + bT
	at = aq - bT
	goto aX
ae:
	dn = 45
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(dn)
	bY = 1
	av = B + bY
	aw = au - bY
	goto af
ag:
	bZ = 0
	b0 = f
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = bZ + 1
	b1 = b0 >> 4
	if b1 != 0 {
		bZ = ax
		b0 = b1
		goto aY
	}
	b2 = 4
	if uint32(ax) <= uint32(b2) {
		goto aZ
	}
	b3 = ax
a0:
	C = b3
	goto ah
aZ:
	b3 = b2
	goto a0
aj:
	b5 = az | 48
	goto ak
am:
	m.StepsLeft = a - 1
	dq = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, f, 2, c, aB)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	if dq == 0 {
		goto aS
	}
	goto an
g:
	if base.B2i32(l5 != 2)|base.B2i32(aU != p) != 0 {
		d = 1
		goto a
	}
	dD = int32(*(*uint16)(unsafe.Add(b, uint32(p-6))))
	cD = dD<<5 + 32
	if K < cD {
		goto a1
	}
	cE = K
a2:
	aV = cE
	goto o
ao:
	b8 = 0
	q = j
	b9 = aC
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = b9 << 5
	m.StepsLeft = a - 1
	ds = Fn22883(m, l0, q, E, E|31, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	if ds == 0 {
		d = b8
		goto a
	}
	r = q + 6
	if uint32(p) <= uint32(r) {
		K = E
		aU = r
		goto g
	}
	if l5 != 2 {
		goto i
	}
	ca = int32(*(*uint16)(unsafe.Add(b, uint32(q)+6)))
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if base.B2i32(l3 == 0)|base.B2i32(uint32(ca) <= uint32(cb+1)) != 0 {
		goto i
	}
	cc = 5
	cd = cb<<(uint(cc)%32) + 32
	ce = ca << (uint(cc) % 32)
	if ce < l2 {
		goto a4
	}
	aD = l2
a5:
	if aD <= cd {
		goto i
	}
	g = cd
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < 64976 {
		goto s
	}
	cf = 30
	if uint32(g) < 65008 {
		F = cf
		goto j
	}
	if 1114111 < uint32(g) {
		goto s
	}
	cg = 65534
	if g&cg == cg {
		F = cf
		goto j
	}
s:
	m.StepsLeft = a - 1
	aE = Fn22441(m, g)
	b = m.M
	a = m.StepsLeft
	if aE == 18 {
		goto a7
	}
	if 32 < uint32(aE) {
		aF = 8579841
		goto a8
	}
	F = aE
j:
	du = *(*int32)(unsafe.Add(b, uint32(F<<2)+uint32(_consts[120])))
	aF = du
a8:
	dv = 60
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(dv)
	ci = c + 1
	cj = 199
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if ck != 0 {
		goto a9
	}
	H = ci
	aK = cj
	cq = 3
ba:
	if aK&65535 != 0 {
		goto bb
	}
	aL = H
	aM = 0
bc:
	if g != 0 {
		goto bd
	}
	I = 4
be:
	if aM&65535 == 0 {
		goto t
	}
	aO = g
	J = I
	cx = aM
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = aO & 15
	if uint32(aP) < 10 {
		goto bg
	}
	cy = aP + 55
bh:
	*(*uint8)(unsafe.Add(b, uint32(J+(aL-1)))) = uint8(cy)
	aQ = cx - 1
	cz = aO >> 4
	if base.B2i32(cz == 0)&base.B2i32(J < 2) != 0 {
		goto bi
	}
	if aQ&65535 != 0 {
		aO = cz
		J = J - 1
		cx = aQ
		goto bf
	}
bi:
	if aQ&65535 == 0 {
		goto t
	}
	dx = 62
	*(*uint8)(unsafe.Add(b, uint32(aL+I))) = uint8(dx)
t:
	aR = (I + cq) & 65535
	dy = 0
	*(*uint8)(unsafe.Add(b, uint32(c+aR))) = uint8(dy)
	if aR != 0 {
		goto bj
	}
bk:
	cA = g + 1
	if aD != cA {
		g = cA
		goto a6
	}
i:
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
	if uint32(aS) < uint32(am) {
		q = r
		b9 = aS
		goto a3
	}
	cB = E
	aT = r
	cC = aS
	goto ap
a4:
	aD = ce
	goto a5
a7:
	if g&-1024 == 55296 {
		goto bl
	}
	ch = 32
bm:
	F = ch
	goto j
bl:
	ch = 31
	goto bm
a9:
	G = ci
	aG = cj
	aH = 1
	cl = ck
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG&65535 != 0 {
		goto bo
	}
	aI = G
	aJ = 0
bp:
	cn = 1
	co = aH + cn
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(aF+co&65535-cn))))
	if cp != 0 {
		G = aI
		aG = aJ
		aH = co
		cl = cp
		goto bn
	}
	H = aI
	aK = aJ
	cq = aH + 3
	goto ba
bo:
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(cl)
	cm = 1
	aI = G + cm
	aJ = aG - cm
	goto bp
bb:
	dw = 45
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(dw)
	cr = 1
	aL = H + cr
	aM = aK - cr
	goto bc
bd:
	cs = 0
	ct = g
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = cs + 1
	cu = ct >> 4
	if cu != 0 {
		cs = aN
		ct = cu
		goto bq
	}
	cv = 4
	if uint32(aN) <= uint32(cv) {
		goto br
	}
	cw = aN
bs:
	I = cw
	goto be
br:
	cw = cv
	goto bs
bg:
	cy = aP | 48
	goto bh
bj:
	m.StepsLeft = a - 1
	dz = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, g, 2, c, aR)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	if dz == 0 {
		d = b8
		goto a
	}
	goto bk
a1:
	cE = cD
	goto a2
aq:
	d = 1
	goto a
ar:
	aW = cF
	goto as
at:
	d = 1
	goto a
u:
	d = c2
	goto a
av:
	if h&-1024 == 55296 {
		goto bt
	}
	cI = 32
bu:
	L = cI
	goto h
bt:
	cI = 31
	goto bu
ax:
	N = cJ
	aZ = cK
	a0 = 1
	cM = cL
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aZ&65535 != 0 {
		goto bw
	}
	a1 = N
	a2 = 0
bx:
	cO = 1
	cP = a0 + cO
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(aY+cP&65535-cO))))
	if cQ != 0 {
		N = a1
		aZ = a2
		a0 = cP
		cM = cQ
		goto bv
	}
	O = a1
	a3 = a2
	cR = a0 + 3
	goto ay
bw:
	*(*uint8)(unsafe.Add(b, uint32(N))) = uint8(cM)
	cN = 1
	a1 = N + cN
	a2 = aZ - cN
	goto bx
az:
	dG = 45
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(dG)
	cS = 1
	a4 = O + cS
	a5 = a3 - cS
	goto aA
aB:
	cT = 0
	cU = h
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = cT + 1
	cV = cU >> 4
	if cV != 0 {
		cT = a6
		cU = cV
		goto by
	}
	cW = 4
	if uint32(a6) <= uint32(cW) {
		goto bz
	}
	cX = a6
bA:
	P = cX
	goto aC
bz:
	cX = cW
	goto bA
aE:
	cZ = a8 | 48
	goto aF
r:
	c2 = 1
	c3 = h + c2
	if aW != c3 {
		h = c3
		goto au
	}
	goto u
	goto u
}
func Fn24058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, cf, c, cg, ap, t, aq, ch, K, ci, L, cj, g, ck, N, cl int32
	var cm, ar, r, s, d, O, cn, co, as, P, u, v, at, au, av, Q int32
	var aw, ax, ay, j, az, aA, cp, aB, aC, aD, aE, aF, cq, cr, cs, ct int32
	var aG, w, cu, R, cv, cw, aH, S, x, aI, aJ, y, aK, aL, aM, T int32
	var aN, aO, aP, k, aQ, aR, cx, aS, aT, aU, aV, aW, cy, cz, cA, cB int32
	var cC, aX, cD, cE, cF, cG, cH, aY, aZ, cI, cJ, U, a0, cK, cL, a1 int32
	var V, z, a2, a3, A, a4, a5, a6, W, a7, l, a8, a9, cM, ba, bb int32
	var bc, bd, be, e, h, X, cN, cO, bf, Y, B, bg, bh, C, bi, bj int32
	var bk, Z, bl, bm, bn, n, bo, bp, cP, bq, br, bs, bt, bu, cQ, cR int32
	var cS, cT, cU, cV, cW, f, cX, bv, bw, cY, o, bx, aa, cZ, by, bz int32
	var ab, ac, bA, bB, c0, c1, c2, c3, i, bC, bD, bE, bF, bG, ad, D int32
	var bH, c4, E, bI, c5, ae, bJ, bK, bL, F, c6, c7, af, ag, c8, c9 int32
	var bM, ah, G, H, bN, bO, bP, ai, bQ, bR, bS, p, bT, bU, da, bV int32
	var bW, bX, bY, bZ, db, dc, dd, de, df, aj, b0, dg, dh, b1, ak, I int32
	var b2, b3, J, b4, b5, b6, al, b7, q, b8, b9, di, ca, cb, cc, cd int32
	var ce, am, an, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cq, cs, cz, cB, cE, cQ, cS, cV, db, dd, dk, dm, do
	ao = 0
	cf = m.G0
	c = cf - 144
	m.G0 = c
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ao < cg {
		goto b
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	t = base.I32_extend16_s(ap)
	aq = ap & 17
	if aq != 0 {
		K = ao
		goto c
	}
	if t&2 != 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = ch
c:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t < 0 {
		goto n
	}
	L = t >> 5
o:
	if L != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
m:
	K = l1 + 10
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	g = c + 72
	if aq != 0 {
		N = 0
		goto d
	}
	if t&2 != 0 {
		N = l1 + 10
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = ck
d:
	m.StepsLeft = b - 1
	Fn23777(m, g, N, L, c+136, 2)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = cm + 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+136))
	s = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r <= s {
		goto s
	}
	e = c + 8
	h = c + 72
	X = r - s
	cN = m.G0
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	Y = base.I32_extend16_s(bf)
	if Y < 0 {
		goto t
	}
	B = Y >> 5
u:
	if s < B {
		goto v
	}
	bg = B
w:
	bh = 0
	if bh <= s {
		goto x
	}
	C = bh
y:
	if bf&17 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	bo = c + 12
	bp = h + C<<1 + 6
B:
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(cP)
	bq = 0
	bs = bq
	bt = bq
	bu = bp
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(cN-16)+12)) = bu
	m.StepsLeft = b - 1
	cQ = Fn23871(m, ar, 0, e, 48, l4)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cS = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cV = Fn23871(m, cU+4, 0, l2, 49, l4)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bv < 0 {
		goto D
	}
	bw = bv >> 5
E:
	cY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cY <= 0 {
		goto F
	}
G:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+140))
	c8 = m.G0
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ah = base.I32_extend16_s(bM)
	if ah < af {
		goto H
	}
	G = ah >> 5
I:
	if af < G {
		goto J
	}
	H = G
K:
	if bM&17 == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	bT = c + 12
	bU = h + H<<1 + 6
N:
	da = 1
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(da)
	bV = 0
	bX = bV
	bY = bV
	bZ = bU
O:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(c8-16)+12)) = bZ
	m.StepsLeft = b - 1
	db = Fn23871(m, c7+4, 0, e, 48, l4)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dd = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b0 = 2147483647
	dg = m.G0
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ak = base.I32_extend16_s(b1)
	if ak < 0 {
		goto P
	}
	I = ak >> 5
Q:
	if aj < I {
		goto R
	}
	b2 = I
S:
	b3 = 0
	if b3 <= aj {
		goto T
	}
	J = b3
U:
	if b1&17 == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	b8 = c + 12
	b9 = h + J<<1 + 6
X:
	di = 1
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(di)
	ca = 0
	cc = ca
	cd = ca
	ce = b9
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(dg-16)+12)) = ce
	am = df
	an = e
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(am)+132))
	m.StepsLeft = b - 1
	dk = Fn23871(m, am+4, dj, an, 48, l4)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dm = Fn23018(m, an)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	do = Fn23018(m, c+72)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
n:
	L = ci
	goto o
p:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cj == 2 {
		goto r
	}
	goto q
a:
	m.StepsLeft = b
	return
s:
	d = c + 8
	O = 0
	cn = m.G0
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	P = base.I32_extend16_s(as)
	if P < O {
		goto aa
	}
	u = P >> 5
ab:
	if O < u {
		goto ac
	}
	v = u
ad:
	if as&17 == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	az = c + 12
	aA = g + v<<1 + 6
ag:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(cp)
	aB = 0
	aD = aB
	aE = aB
	aF = aA
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(cn-16)+12)) = aF
	m.StepsLeft = b - 1
	cq = Fn23871(m, ar, 0, d, 48, l4)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cs = Fn23018(m, d)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+140))
	R = cu - w
	cv = m.G0
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	S = base.I32_extend16_s(aH)
	if S < 0 {
		goto ai
	}
	x = S >> 5
aj:
	if w < x {
		goto ak
	}
	aI = x
al:
	aJ = 0
	if aJ <= w {
		goto am
	}
	y = aJ
an:
	if aH&17 == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	aQ = c + 12
	aR = g + y<<1 + 6
aq:
	cx = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(cx)
	aS = 0
	aU = aS
	aV = aS
	aW = aR
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(cv-16)+12)) = aW
	cy = *(*int32)(unsafe.Add(a, uint32(aG)+132))
	m.StepsLeft = b - 1
	cz = Fn23871(m, aG+4, cy, d, 48, l4)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn23018(m, d)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(aX)+132))
	m.StepsLeft = b - 1
	cE = Fn23871(m, aX+4, cD, l2, 49, l4)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aY < 0 {
		goto as
	}
	aZ = aY >> 5
at:
	m.StepsLeft = b - 1
	Fn23890(m, cG, 4099, l3, -1, aZ, l4)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a0 = 2147483647
	cK = m.G0
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	V = base.I32_extend16_s(a1)
	if V < 0 {
		goto au
	}
	z = V >> 5
av:
	if U < z {
		goto aw
	}
	a2 = z
ax:
	a3 = 0
	if a3 <= U {
		goto ay
	}
	A = a3
az:
	if a1&17 == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	a8 = c + 12
	a9 = g + A<<1 + 6
aC:
	cM = 1
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(cM)
	ba = 0
	bc = ba
	bd = ba
	be = a9
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(cK-16)+12)) = be
	am = cJ
	an = d
	goto Z
aa:
	u = co
	goto ab
ac:
	v = O
	goto ad
aE:
	if uint32(j) <= 1023 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aC = 65512
aG:
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(aC)
	aD = j
	aE = Q
	aF = Q
	goto ah
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	av = c + 12
	Q = au + v<<1
	aw = u - v
	if r < aw {
		goto aH
	}
	ax = aw
aI:
	ay = 0
	if ay <= r {
		goto aJ
	}
	j = ay
aK:
	if 0 <= j {
		goto aE
	}
	az = av
	aA = Q
	goto ag
ae:
	if P&2 != 0 {
		goto aL
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if at != 0 {
		au = at
		goto e
	}
	goto af
aL:
	au = c + 78
	goto e
aH:
	ax = r
	goto aI
aJ:
	j = ax
	goto aK
aF:
	aC = j<<5 | 8
	goto aG
ai:
	x = cw
	goto aj
ak:
	aI = w
	goto al
am:
	y = aI
	goto an
aM:
	if uint32(k) <= 1023 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	aT = 65512
aO:
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(aT)
	aU = k
	aV = T
	aW = T
	goto ar
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	aM = c + 12
	T = aL + y<<1
	aN = x - y
	if R < aN {
		goto aP
	}
	aO = aN
aQ:
	aP = 0
	if aP <= R {
		goto aR
	}
	k = aP
aS:
	if 0 <= k {
		goto aM
	}
	aQ = aM
	aR = T
	goto aq
ao:
	if S&2 != 0 {
		goto aT
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aK != 0 {
		aL = aK
		goto f
	}
	goto ap
aT:
	aL = c + 78
	goto f
aP:
	aO = R
	goto aQ
aR:
	k = aO
	goto aS
aN:
	aT = k<<5 | 8
	goto aO
as:
	aZ = cH
	goto at
au:
	z = cL
	goto av
aw:
	a2 = U
	goto ax
ay:
	A = a2
	goto az
aU:
	if uint32(l) <= 1023 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	bb = 65512
aW:
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(bb)
	bc = l
	bd = W
	be = W
	goto aD
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	a6 = c + 12
	W = a5 + A<<1
	a7 = z - A
	if a0 < a7 {
		goto aX
	}
	l = a7
aY:
	if 0 <= l {
		goto aU
	}
	a8 = a6
	a9 = W
	goto aC
aA:
	if V&2 != 0 {
		goto aZ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a4 != 0 {
		a5 = a4
		goto g
	}
	goto aB
aZ:
	a5 = c + 78
	goto g
aX:
	l = a0
	goto aY
aV:
	bb = l<<5 | 8
	goto aW
t:
	B = cO
	goto u
v:
	bg = s
	goto w
x:
	C = bg
	goto y
a0:
	if uint32(n) <= 1023 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	br = 65512
a2:
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(br)
	bs = n
	bt = Z
	bu = Z
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	bk = c + 12
	Z = bj + C<<1
	bl = B - C
	if X < bl {
		goto a3
	}
	bm = bl
a4:
	bn = 0
	if bn <= X {
		goto a5
	}
	n = bn
a6:
	if 0 <= n {
		goto a0
	}
	bo = bk
	bp = Z
	goto B
z:
	if Y&2 != 0 {
		goto a7
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bi != 0 {
		bj = bi
		goto h
	}
	goto A
a7:
	bj = c + 78
	goto h
a3:
	bm = X
	goto a4
a5:
	n = bm
	goto a6
a1:
	br = n<<5 | 8
	goto a2
D:
	bw = cX
	goto E
F:
	o = *(*int32)(unsafe.Add(a, uint32(f)+144))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if o == bx {
		goto a8
	}
	i = bx
a9:
	if i <= 0 {
		goto i
	}
	if i&1 != 0 {
		goto ba
	}
	ad = i
bb:
	if i == 1 {
		goto i
	}
	D = ad<<4 - 16
	bH = ad + 2
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	E = c4 + D
	ds = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(E+24))) = ds
	bI = 16
	dt = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E+bI))) = dt
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	ae = c5 + D
	bJ = ae - bI
	du = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = dv
	bK = 2
	bL = bH - bK
	if bK < bL {
		D = D - 32
		bH = bL
		goto bc
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)+140))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(F))) = 4099
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+280))
	*(*int32)(unsafe.Add(a, uint32(f)+280)) = c6 + 1
bd:
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto bd
a8:
	if o <= 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aa = Fn21879(m, o<<5)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if aa == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+140))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if o < bz {
		goto be
	}
	ab = bz
bf:
	ac = o << 1
	if ab < ac {
		goto bg
	}
	bA = ac
bh:
	bB = bA << 4
	if bB != 0 {
		goto bi
	}
bj:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+148)))
	if c0 != 0 {
		goto bk
	}
bl:
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = aa
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+280))
	i = c3
	goto a9
be:
	ab = o
	goto bf
bg:
	bA = ab
	goto bh
bi:
	base.MemoryCopy(m, aa, by, bB)
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn21881(m, by)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto bl
ba:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+140))
	bD = 4
	bE = bC + i<<(uint(bD)%32)
	bF = i - 1
	bG = bC + bF<<(uint(bD)%32)
	dq = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = dr
	ad = bF
	goto bb
H:
	G = c9
	goto I
J:
	H = af
	goto K
bm:
	if uint32(p) <= 1023 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	bW = 65512
bo:
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(bW)
	bX = p
	bY = ai
	bZ = ai
	goto O
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	bP = c + 12
	ai = bO + H<<1
	bQ = G - H
	if ag < bQ {
		goto bp
	}
	bR = bQ
bq:
	bS = 0
	if bS <= ag {
		goto br
	}
	p = bS
bs:
	if 0 <= p {
		goto bm
	}
	bT = bP
	bU = ai
	goto N
L:
	if ah&2 != 0 {
		goto bt
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bN != 0 {
		bO = bN
		goto k
	}
	goto M
bt:
	bO = c + 78
	goto k
bp:
	bR = ag
	goto bq
br:
	p = bR
	goto bs
bn:
	bW = p<<5 | 8
	goto bo
P:
	I = dh
	goto Q
R:
	b2 = aj
	goto S
T:
	J = b2
	goto U
bu:
	if uint32(q) <= 1023 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	cb = 65512
bw:
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(cb)
	cc = q
	cd = al
	ce = al
	goto Y
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	b6 = c + 12
	al = b5 + J<<1
	b7 = I - J
	if b0 < b7 {
		goto bx
	}
	q = b7
by:
	if 0 <= q {
		goto bu
	}
	b8 = b6
	b9 = al
	goto X
V:
	if ak&2 != 0 {
		goto bz
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if b4 != 0 {
		b5 = b4
		goto l
	}
	goto W
bz:
	b5 = c + 78
	goto l
bx:
	q = b0
	goto by
bv:
	cb = q<<5 | 8
	goto bw
}
func Fn24611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, j, c, Z, l, u, aa, ab, ac, v, w, x, ad, d, ae, y int32
	var z, f, n, A, B, af, o, p, ag, C, ah, ai, D, E, aj, F int32
	var G, ak, al, am, H, I, an, ao, ap, aq, g, J, h, K, L, ar int32
	var q, N, O, as, at, P, e, Q, au, r, R, S, T, av, aw, ax int32
	var ay, az, aA, U, s, aB, t, aC, V, W, aD, aE, aF, X, Y, aG int32
	var aH, aI, aJ int32
	var i, aK, aL int64
	k = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(Z) <= 31 {
		goto g
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aa)
	if l3&512 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	v = ac
i:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57585948
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 57585924
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j + -32
	x = j + -52
	ad = m.G0
	d = ad - 48
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < w {
		goto j
	}
	z = y >> 5
k:
	if z == 0 {
		goto a
	}
	f = k
	n = k
	A = k
	B = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f < 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if F < 0 {
		goto n
	}
	G = F >> 5
o:
	if G <= 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aL
	m.StepsLeft = b - 1
	Fn24143(m, d+32, d, l1, l5)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ak {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+40))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32, int32, int32))(m, x, H, I, l5)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aq <= 0 {
		f = am
		n = al
		A = I
		B = H
		goto l
	}
a:
	m.G0 = d + 48
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57585684
	h = j + -44
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ar)
	q = j + -32
	if K == q {
		goto p
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(h))) = q
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57586692
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	e = l0 + 32
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 42
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Q < au {
		goto d
	}
	if P < 0 {
		goto s
	}
	r = P >> 5
t:
	if r < 4 {
		goto d
	}
	R = 1
	S = r + R
	m.StepsLeft = b - 1
	T = Fn21879(m, S<<(uint(R)%32))
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if T == 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aw != 0 {
		goto u
	}
v:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = T
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aA <= 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57585948
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 57585924
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aH != 0 {
		goto y
	}
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57585684
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57586692
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 42
	goto e
h:
	v = 0
	goto i
j:
	z = ae
	goto k
m:
	switch n {
	case 0:
	default:
		goto b
	case 2:
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < 0 {
		goto A
	}
	E = D >> 5
B:
	if f < E {
		goto b
	}
	goto a
z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < 0 {
		goto C
	}
	p = o >> 5
D:
	if base.B2i32(uint32(p) <= uint32(f))|base.B2i32(f != p-1) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o&2 != 0 {
		goto E
	}
	C = ag
F:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+C))))
	if ah != 39 {
		goto b
	}
	goto a
C:
	p = af
	goto D
E:
	C = l1 + 6
	goto F
A:
	E = ai
	goto B
n:
	G = aj
	goto o
c:
	m.StepsLeft = b
	return
p:
	N = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	O = L << 2
	if O == 0 {
		goto q
	}
	base.MemoryCopy(m, N, q, O)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	goto r
s:
	r = at
	goto t
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn21881(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	goto v
w:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	s = base.I32_extend16_s(U)
	if U&17 != 0 {
		t = 0
		goto f
	}
	if s&2 != 0 {
		t = g + 6
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = aB
f:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s < 0 {
		goto G
	}
	V = s >> 5
H:
	W = V << 1
	if W != 0 {
		goto I
	}
J:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if X < 0 {
		goto K
	}
	Y = X >> 5
L:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(aE+Y<<1))) = uint16(aG)
	goto x
G:
	V = aC
	goto H
I:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, aD, t, W)
	goto J
K:
	Y = aF
	goto L
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn21881(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn24855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, c, cz, d, cA, cB, aK, cC, cD, cE, aL, cF, aM, v, w, Q int32
	var aN, aO, cG, cH, R, S, cI, x, aP, aQ, T, aR, aS, aT, aU, aV int32
	var aW, i, cJ, aX, y, p, U, aY, aZ, cK, cL, V, W, cM, z, a0 int32
	var a1, X, a2, a3, a4, a5, a6, a7, A, a8, cN, a9, B, q, Y, cO int32
	var ba, Z, cP, bb, C, bc, bd, aa, be, cQ, ab, bf, bg, bh, ac, D int32
	var bi, cR, bj, bk, E, r, s, bl, ad, ae, cS, cT, bm, af, F, bn int32
	var bo, G, bp, bq, br, ag, bs, bt, bu, n, bv, bw, cU, bx, by, bz int32
	var bA, bB, g, cV, ah, cW, H, bC, bD, cX, bE, bF, bG, ai, aj, cY int32
	var ak, j, cZ, al, bH, am, bI, c0, an, I, ao, bJ, bK, bL, t, c1 int32
	var bM, ap, c2, bN, bO, bP, bQ, c3, aq, J, bR, c4, c5, c6, c7, c8 int32
	var c9, h, da, ar, db, K, bS, bT, dc, bU, bV, bW, as, at, dd, au int32
	var k, de, av, bX, aw, bY, df, ax, L, ay, bZ, b0, b1, u, dg, b2 int32
	var az, dh, b3, b4, b5, b6, di, aA, N, b7, dj, dk, dl, dm, dn, do int32
	var b8, dp, l, aB, aC, dq, dr, b9, aD, O, ca, cb, P, cc, cd, ce int32
	var aE, cf, cg, ch, o, ci, cj, ds, ck, cl, cm, cn, co, e, dt, cp int32
	var cq, du, f, dv, aF, dw, dx, dy, dz, dA, dB, dC, dD, aG, aH, dE int32
	var dF, cr, dG, cs, dH, dI, aI, ct, cu, dJ, aJ, cv, dK, dL, dM, dN int32
	var dO, dP, dQ int32
	var dR, cw, cx float64
	_, _, _, _, _, _, _, _, _ = cA, c4, c7, dj, dm, dC, dE, dN, dP
	cy = m.G0
	c = cy - 160
	m.G0 = c
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cz {
		goto b
	}
	d = l0 + 16
	m.StepsLeft = b - 1
	cA = Fn23024(m, d, l2)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn24858(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aK
	if aK != 0 {
		goto m
	}
	aL = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aL
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aM < 0 {
		goto o
	}
	v = aM >> 5
p:
	w = v >> 31 & v
	Q = v - w
	aN = -1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aO&1 != 0 {
		i = aN
		goto e
	}
	cG = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	if cG == 0 {
		i = aN
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = base.I32_extend16_s(aO)
	if R&2 != 0 {
		goto q
	}
	S = cH
r:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R < 0 {
		goto s
	}
	x = R >> 5
t:
	if w < x {
		goto u
	}
	aP = x
v:
	aQ = 0
	if aQ <= w {
		goto w
	}
	T = aQ
x:
	aR = x - T
	if Q < aR {
		goto y
	}
	aS = aR
z:
	aT = 0
	if aT <= Q {
		goto A
	}
	aU = aT
B:
	m.StepsLeft = b - 1
	aV = Fn23265(m, S+T<<1, aU, 57596330, -1)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto C
	}
	aW = -1
D:
	i = aW
e:
	if i < 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aX < 0 {
		goto E
	}
	y = aX >> 5
F:
	if i < y {
		goto G
	}
	p = y
H:
	U = y - p
	aY = -1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aZ&1 != 0 {
		A = aY
		goto f
	}
	cK = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	if cK == 0 {
		A = aY
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = base.I32_extend16_s(aZ)
	if V&2 != 0 {
		goto I
	}
	W = cL
J:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V < 0 {
		goto K
	}
	z = V >> 5
L:
	if p < z {
		goto M
	}
	a0 = z
N:
	a1 = 0
	if a1 <= p {
		goto O
	}
	X = a1
P:
	a2 = z - X
	if U < a2 {
		goto Q
	}
	a3 = a2
R:
	a4 = 0
	if a4 <= U {
		goto S
	}
	a5 = a4
T:
	m.StepsLeft = b - 1
	a6 = Fn23265(m, W+X<<1, a5, 57596336, -1)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto U
	}
	a7 = -1
V:
	A = a7
f:
	if A < 0 {
		goto b
	}
	a8 = 44
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if a9 < 0 {
		goto W
	}
	B = a9 >> 5
X:
	if i < B {
		goto Y
	}
	q = B
Z:
	Y = B - q
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ba&2 != 0 {
		goto aa
	}
	Z = cO
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = base.I32_extend16_s(ba)
	if bb < 0 {
		goto ac
	}
	C = bb >> 5
ad:
	if q < C {
		goto ae
	}
	bc = C
af:
	bd = 0
	if bd <= q {
		goto ag
	}
	aa = bd
ah:
	be = 0
	cQ = m.G0
	ab = cQ - 16
	m.G0 = ab
	*(*uint16)(unsafe.Add(a, uint32(ab)+14)) = uint16(a8)
	bf = C - aa
	if Y < bf {
		goto ai
	}
	bg = bf
aj:
	bh = 0
	if bh <= Y {
		goto ak
	}
	ac = bh
al:
	if ac <= 0 {
		E = be
		goto g
	}
	D = Z + aa<<1
	bi = ac << 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if a8 == cR {
		goto an
	}
	bj = 2
	bk = bi - bj
	if bk != 0 {
		D = D + bj
		bi = bk
		goto am
	}
	E = be
g:
	m.G0 = ab + 16
	if E != 0 {
		goto ao
	}
	r = -1
ap:
	if r < 0 {
		goto aq
	}
	s = c + 96
	bl = 2
	ad = i + bl
	ae = r - i - bl
	cS = m.G0
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	af = base.I32_extend16_s(bm)
	if af < 0 {
		goto ar
	}
	F = af >> 5
as:
	if ad < F {
		goto at
	}
	bn = F
au:
	bo = 0
	if bo <= ad {
		goto av
	}
	G = bo
aw:
	if bm&17 == 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = 25677624
	bv = c + 100
	bw = d + G<<1 + 6
az:
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(cU)
	bx = 0
	bz = bx
	bA = bx
	bB = bw
aA:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(cS-16)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 57596342
	g = c + 32
	cV = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677624
	ah = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ah == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	H = Fn23267(m, ah)
	a = m.M
	b = m.StepsLeft
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if H <= 1023 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	bD = bC | -32
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H + 1
aE:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	bE = 1
	bF = cX & bE
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bG&bE != 0 {
		goto aF
	}
	if bF != 0 {
		goto aG
	}
	ai = c + 96
	aj = 0
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = base.I32_extend16_s(bG)
	if ak < aj {
		goto aH
	}
	j = ak >> 5
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ak&2 != 0 {
		goto aJ
	}
	al = cZ
aK:
	bH = 0
	if bH < j {
		goto aL
	}
	am = bH
aM:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	if bI&1 != 0 {
		goto aN
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	an = base.I32_extend16_s(bI)
	if an < 0 {
		goto aO
	}
	I = an >> 5
aP:
	if aj < I {
		goto aQ
	}
	ao = I
aR:
	bJ = I - ao
	if j < bJ {
		goto aS
	}
	bK = bJ
aT:
	bL = 0
	if bL <= j {
		goto aU
	}
	t = bL
aV:
	if al == 0 {
		goto aW
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bM = j & (j >> 31) << 1
	ap = al + bM
	if am < 0 {
		goto aX
	}
	bN = am
aY:
	if bN != t {
		goto aZ
	}
	bO = 1
	if t == 0 {
		aq = bO
		goto h
	}
	if an&2 != 0 {
		goto a0
	}
	bP = c1
a1:
	bQ = ao<<1 + bP
	if bQ == ap {
		aq = bO
		goto h
	}
	m.StepsLeft = b - 1
	c3 = Fn23278(m, bQ, ap, t)
	a = m.M
	b = m.StepsLeft
	aq = base.B2i32(c3 == 0)
h:
	J = aq
c:
	bR = base.B2i32(J == 0)
a2:
	m.StepsLeft = b - 1
	c4 = Fn23018(m, g)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c6
	if bR != 0 {
		goto i
	}
	b8 = 0
a3:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = c + 32
	aB = r + 1
	aC = A + (r ^ -1)
	dq = m.G0
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aD = base.I32_extend16_s(b9)
	if aD < 0 {
		goto a4
	}
	O = aD >> 5
a5:
	if aB < O {
		goto a6
	}
	ca = O
a7:
	cb = 0
	if cb <= aB {
		goto a8
	}
	P = cb
a9:
	if b9&17 == 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25677624
	ci = c + 36
	cj = d + P<<1 + 6
bc:
	ds = 1
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(ds)
	ck = 0
	cm = ck
	cn = ck
	co = cj
bd:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(dq-16)+12)) = co
	m.StepsLeft = b - 1
	e = Fn21879(m, 648)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if e != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	m.StepsLeft = b - 1
	dN = Fn23018(m, l)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
bg:
	m.StepsLeft = b - 1
	dP = Fn23018(m, c+96)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	cD = Fn24858(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aL = cD
	goto n
o:
	v = cF
	goto p
q:
	S = l0 + 22
	goto r
s:
	x = cI
	goto t
u:
	aP = w
	goto v
w:
	T = aP
	goto x
y:
	aS = Q
	goto z
A:
	aU = aS
	goto B
C:
	aW = (aV - S) >> 1
	goto D
E:
	y = cJ
	goto F
G:
	p = i
	goto H
I:
	W = l0 + 22
	goto J
K:
	z = cM
	goto L
M:
	a0 = p
	goto N
O:
	X = a0
	goto P
Q:
	a3 = U
	goto R
S:
	a5 = a3
	goto T
U:
	a7 = (a6 - W) >> 1
	goto V
W:
	B = cN
	goto X
Y:
	q = i
	goto Z
aa:
	Z = l0 + 22
	goto ab
ac:
	C = cP
	goto ad
ae:
	bc = q
	goto af
ag:
	aa = bc
	goto ah
ai:
	bg = Y
	goto aj
ak:
	ac = bg
	goto al
an:
	E = D
	goto g
ao:
	r = (E - Z) >> 1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
ar:
	F = cT
	goto as
at:
	bn = ad
	goto au
av:
	G = bn
	goto aw
bh:
	if uint32(n) <= 1023 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	by = 65512
bj:
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(by)
	bz = n
	bA = ag
	bB = ag
	goto aA
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = 25677624
	br = c + 100
	ag = bq + G<<1
	bs = F - G
	if ae < bs {
		goto bk
	}
	bt = bs
bl:
	bu = 0
	if bu <= ae {
		goto bm
	}
	n = bu
bn:
	if 0 <= n {
		goto bh
	}
	bv = br
	bw = ag
	goto az
ax:
	if af&2 != 0 {
		goto bo
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bp != 0 {
		bq = bp
		goto j
	}
	goto ay
bo:
	bq = l0 + 22
	goto j
bk:
	bt = ae
	goto bl
bm:
	n = bt
	goto bn
bi:
	by = n<<5 | 8
	goto bj
aB:
	cW = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cW)
	goto aE
aC:
	bD = bC&31 | H<<5
	goto aD
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 57596360
	h = c + 32
	da = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677624
	ar = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ar == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	K = Fn23267(m, ar)
	a = m.M
	b = m.StepsLeft
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if K <= 1023 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	bT = bS | -32
br:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ar
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K + 1
bs:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	bU = 1
	bV = dc & bU
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bW&bU != 0 {
		goto bt
	}
	if bV != 0 {
		goto bu
	}
	as = c + 96
	at = 0
	dd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = base.I32_extend16_s(bW)
	if au < at {
		goto bv
	}
	k = au >> 5
bw:
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if au&2 != 0 {
		goto bx
	}
	av = de
by:
	bX = 0
	if bX < k {
		goto bz
	}
	aw = bX
bA:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	if bY&1 != 0 {
		goto bB
	}
	df = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ax = base.I32_extend16_s(bY)
	if ax < 0 {
		goto bC
	}
	L = ax >> 5
bD:
	if at < L {
		goto bE
	}
	ay = L
bF:
	bZ = L - ay
	if k < bZ {
		goto bG
	}
	b0 = bZ
bH:
	b1 = 0
	if b1 <= k {
		goto bI
	}
	u = b1
bJ:
	if av == 0 {
		goto bK
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)+16))
	b2 = k & (k >> 31) << 1
	az = av + b2
	if aw < 0 {
		goto bL
	}
	b3 = aw
bM:
	if b3 != u {
		goto bN
	}
	b4 = 1
	if u == 0 {
		aA = b4
		goto k
	}
	if ax&2 != 0 {
		goto bO
	}
	b5 = dg
bP:
	b6 = ay<<1 + b5
	if b6 == az {
		aA = b4
		goto k
	}
	m.StepsLeft = b - 1
	di = Fn23278(m, b6, az, u)
	a = m.M
	b = m.StepsLeft
	aA = base.B2i32(di == 0)
k:
	N = aA
d:
	b7 = base.B2i32(N == 0)
bQ:
	m.StepsLeft = b - 1
	dj = Fn23018(m, h)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dl
	if b7 == 0 {
		b8 = 1
		goto a3
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto bg
aG:
	m.StepsLeft = b - 1
	c7 = Fn23018(m, g)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c9
	goto i
aF:
	bR = base.B2i32(bF == 0)
	goto a2
aH:
	j = cY
	goto aI
aJ:
	al = c + 38
	goto aK
aL:
	am = j
	goto aM
aN:
	J = 0
	goto c
aO:
	I = c0
	goto aP
aQ:
	ao = aj
	goto aR
aS:
	bK = j
	goto aT
aU:
	t = bK
	goto aV
aW:
	J = base.B2i32(t == 0)
	goto c
aX:
	m.StepsLeft = b - 1
	c2 = Fn23267(m, ap+bM)
	a = m.M
	b = m.StepsLeft
	bN = c2
	goto aY
aZ:
	J = 0
	goto c
a0:
	bP = c + 102
	goto a1
bp:
	db = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(db)
	goto bs
bq:
	bT = bS&31 | K<<5
	goto br
bu:
	m.StepsLeft = b - 1
	dm = Fn23018(m, h)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do
	goto bR
bt:
	b7 = base.B2i32(bV == 0)
	goto bQ
bv:
	k = dd
	goto bw
bx:
	av = c + 38
	goto by
bz:
	aw = k
	goto bA
bB:
	N = 0
	goto d
bC:
	L = df
	goto bD
bE:
	ay = at
	goto bF
bG:
	b0 = k
	goto bH
bI:
	u = b0
	goto bJ
bK:
	N = base.B2i32(u == 0)
	goto d
bL:
	m.StepsLeft = b - 1
	dh = Fn23267(m, az+b2)
	a = m.M
	b = m.StepsLeft
	b3 = dh
	goto bM
bN:
	N = 0
	goto d
bO:
	b5 = c + 102
	goto bP
a4:
	O = dr
	goto a5
a6:
	ca = aB
	goto a7
a8:
	P = ca
	goto a9
bS:
	if uint32(o) <= 1023 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	cl = 65512
bU:
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(cl)
	cm = o
	cn = aE
	co = aE
	goto bd
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25677624
	ce = c + 36
	aE = cd + P<<1
	cf = O - P
	if aC < cf {
		goto bV
	}
	cg = cf
bW:
	ch = 0
	if ch <= aC {
		goto bX
	}
	o = ch
bY:
	if 0 <= o {
		goto bS
	}
	ci = ce
	cj = aE
	goto bc
ba:
	if aD&2 != 0 {
		goto bZ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cc != 0 {
		cd = cc
		goto l
	}
	goto bb
bZ:
	cd = l0 + 22
	goto l
bV:
	cg = aC
	goto bW
bX:
	o = cg
	goto bY
bT:
	cl = o<<5 | 8
	goto bU
be:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+161)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(e))) = 57564868
	*(*int32)(unsafe.Add(a, uint32(e))) = 57596508
	m.StepsLeft = b - 1
	cq = Fn21986(m, e+320, dp+368)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn22041(m, e+524, l4)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+644)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+640)) = 57596564
	*(*int64)(unsafe.Add(a, uint32(e)+632)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+624)) = aF
	dw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dw <= aF {
		goto b0
	}
b1:
	dB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dB <= 0 {
		goto b2
	}
b3:
	aH = 0
	m.StepsLeft = b - 1
	dE = Fn22051(m, f, 3, aH, aH, aH, l4)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if cr != 0 {
		goto b4
	}
b5:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if cs != 0 {
		goto b6
	}
b7:
	dI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dI {
		goto b8
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aJ = dJ + 0
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cv&-2 == 12 {
		goto b9
	}
	cw = float64(0)
ca:
	cx = cw
cb:
	*(*float64)(unsafe.Add(a, uint32(e)+632)) = cx
cc:
	goto bf
b0:
	m.StepsLeft = b - 1
	dx = Fn24900(m, cq, b8, l4)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+644)) = dx
	m.StepsLeft = b - 1
	dz = Fn24570(m, cq, l4)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+624)) = dz
	goto b1
b2:
	m.StepsLeft = b - 1
	dC = Fn23024(m, f+8, l)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+95)) = aG
	goto b3
b4:
	dG = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = dG
	goto b5
b6:
	dH = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = dH
	goto b7
b8:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+95)) = aI
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if ct&1 != 0 {
		goto cd
	}
	cu = ct & 30
ce:
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cu)
	*(*float64)(unsafe.Add(a, uint32(e)+632)) = float64(0)
	goto cc
cd:
	cu = 2
	goto ce
b9:
	if cv != 12 {
		dL = *(*int32)(unsafe.Add(a, uint32(f)+88))
		dM = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+10)))
		dR = *(*float64)(unsafe.Add(a, uint32(dL+dM<<3)))
		cw = dR
		goto ca
	}
	dK = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+10)))
	cx = base.F64_convert_i32_s(dK)
	goto cb
}
func Fn25012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aB, R, f, u, c, k, aC, aD, aE, aF, v, aG, w, S, T int32
	var aH, U, aI, V, W, X, aJ, Y, Z, aa, aK, g, ab, x, ac, ad int32
	var ae, aL, aM, af, ag, ah, aN, y, ai, aj, ak, al, aO, aP, aQ, z int32
	var A, B, l, n, aR, aS, C, D, am, E, d, o, an, F, G, H int32
	var h, ao, aT, aU, I, J, ap, K, e, p, aq, L, N, O, i, ar int32
	var aV, aW, as int32
	var q, P, r, at, au, av, aw, ax, aX, j, s, ay, az, aA, Q, aY int64
	t = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < aB {
		goto c
	}
	R = l0 + 7212
	f = t
	u = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = f & 65535
	if c != 384 {
		goto k
	}
	Z = 8192
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g = Z
	ab = aa
	x = Z
	ac = aK
l:
	ad = 4
	ae = int32(uint32(g)>>(uint(ad)%32)) & 4094
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ae+aL))))
	af = *(*int32)(unsafe.Add(a, uint32(ac+aM<<(uint(ad)%32)+g&31<<2)))
	if af != 192 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = g
	ai = ah
	aj = ag
	ak = x
	al = ae + aN
n:
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<4+y&31<<2)))
	z = y
	A = aQ
	B = aj
	l = ak
g:
	n = l0 + 24 + u<<4
	m.StepsLeft = b - 1
	aR = Fn25014(m, l0, B, z, A, l2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto o
	}
	aw = 4311744768
	*(*int64)(unsafe.Add(a, uint32(n))) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ax
d:
	if l&65535 != 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(Q != 4311744768)&base.B2i32(Q&-4294967296 == 4294967296) != 0 {
		goto h
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn25015(m, l0, 511, Q, aY, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6442450944
h:
	as = 1
	f = l + as
	u = u + as
	goto j
c:
	m.StepsLeft = b
	return
k:
	if c == 8256 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(c) <= 55295 {
		g = c
		ab = w
		x = f
		ac = S
		goto l
	}
	T = int32(uint32(c)>>4) & 4094
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(c) < 56320 {
		goto q
	}
	U = 0
r:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(T+(aH+U)))))
	V = *(*int32)(unsafe.Add(a, uint32(S+aI<<4+c&31<<2)))
	if V != 192 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(f&65535) < 56320 {
		goto t
	}
	Y = 0
u:
	y = c
	ai = X
	aj = W
	ak = f
	al = T + (aJ + Y)
	goto n
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	if -1 <= k {
		goto v
	}
w:
	m.StepsLeft = b - 1
	aD = Fn25006(m, l0+7192, k+1, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	v = aF
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = v + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(aG+v<<3))) = 511
	goto c
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if k < aC {
		v = k
		goto x
	}
	goto w
a:
	m.StepsLeft = b
	return
q:
	U = 640
	goto r
s:
	z = c
	A = V
	B = l1
	l = f
	goto g
t:
	Y = 640
	goto u
m:
	z = g
	A = af
	B = l1
	l = x
	goto g
e:
	if base.B2i32(j == 0)|base.B2i32(j&-4294967296 == 4294967296)|base.B2i32(0 < I) != 0 {
		goto d
	}
	s = j & -49153
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if J == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	K = base.I32_div_s(J, int32(2))
	ay = *(*int64)(unsafe.Add(a, uint32(ap+K<<3)))
	if s == ay {
		i = K
		goto f
	}
	e = K
	p = 0
	aq = J
	az = ay
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(s) < uint64(az) {
		goto A
	}
	if e == p {
		goto B
	}
	L = e
	N = aq
C:
	O = base.I32_div_s(L+N, int32(2))
	aA = *(*int64)(unsafe.Add(a, uint32(ap+O<<3)))
	if s != aA {
		e = O
		p = L
		aq = N
		az = aA
		goto z
	}
	i = O
f:
	if 0 <= i {
		goto d
	}
	ar = i
D:
	m.StepsLeft = b - 1
	Fn25005(m, R, s, ar^-1, l2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn25005(m, R, r, ao^-1, l2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	I = aU
	j = aX
	goto e
b:
	if 0 <= h {
		I = C
		j = P
		goto e
	}
	ao = h
	goto i
E:
	h = -2 - d
	goto b
o:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = q
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = P
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(q == 0)|base.B2i32(q&-4294967296 == 4294967296)|base.B2i32(0 < C) != 0 {
		I = C
		j = P
		goto e
	}
	r = q & -49153
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if D == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	E = base.I32_div_s(D, int32(2))
	at = *(*int64)(unsafe.Add(a, uint32(am+E<<3)))
	if r == at {
		h = E
		goto b
	}
	d = E
	o = 0
	an = D
	au = at
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(r) < uint64(au) {
		goto H
	}
	if d == o {
		goto E
	}
	F = d
	G = an
I:
	H = base.I32_div_s(F+G, int32(2))
	av = *(*int64)(unsafe.Add(a, uint32(am+H<<3)))
	if r != av {
		d = H
		o = F
		an = G
		au = av
		goto G
	}
	h = H
	goto b
F:
	ao = -1
	goto i
H:
	if d == o {
		h = d ^ -1
		goto b
	}
	F = o
	G = d
	goto I
y:
	ar = -1
	goto D
B:
	i = -2 - e
	goto f
A:
	if e == p {
		i = e ^ -1
		goto f
	}
	L = p
	N = e
	goto C
}
func Fn25678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cG, c, H, cH, g, cI, I, cJ, d, J, cK, e, bm, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, bn, cT, bo, bp, bq, K, L, N, br, k int32
	var O, bs, P, bt, bu, Q, R, S, l, bv, T, U, bw, bx, V, by int32
	var bz, W, X, Y, n, bA, Z, aa, bB, bC, ab, bD, bE, ac, ad, ae int32
	var o, bF, af, ag, bG, bH, bI, p, ah, ai, cU, aj, ak, cV, cW, q int32
	var bJ, cX, r, bK, s, cY, cZ, c0, bL, al, bM, am, an, ao, t, bN int32
	var ap, aq, ar, c1, c2, c3, as, bO, c4, c5, c6, c7, c8, c9, bP, da int32
	var bQ, bR, bS, bT, at, au, av, u, aw, bU, ax, bV, bW, ay, az, aA int32
	var v, bX, aB, aC, bY, bZ, aD, b0, b1, aE, aF, aG, w, b2, aH, aI int32
	var b3, b4, aJ, b5, b6, aK, aL, aM, x, b7, aN, aO, b8, h, y, db int32
	var aP, aQ, b9, ca, cb, aR, cc, aS, aT, aU, z, cd, aV, aW, aX, dc int32
	var dd, de, A, ce, df, dg, dh, di, dj, aY, cf, cg, ch, dk, B, ci int32
	var cj, ck, cl, dl, aZ, a0, C, a1, cm, a2, cn, co, a3, a4, a5, D int32
	var cp, a6, a7, cq, dm, cr, a8, cs, ct, a9, ba, bb, E, cu, bc, bd int32
	var cv, dn, cw, be, cx, cy, bf, bg, bh, F, cz, bi, bj, cA, do, i int32
	var dp, bk, bl, cB, dq, j, f, dr, ds, dt, cC int32
	var cD, cE, cF int64
	_, _, _, _, _, _, _, _ = cM, cO, cQ, cU, c7, db, di, dp
	G = 0
	cG = m.G0
	c = cG - 208
	m.G0 = c
	H = -1
	cH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cH <= G {
		goto s
	}
	cC = H
t:
	m.G0 = c + 208
	m.StepsLeft = b
	return cC
s:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = c + 28
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 37
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(I)
	d = c + 84
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 93
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = J
	cK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(J)
	e = c + 140
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 149
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bm
	cL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(bm)
	m.StepsLeft = b - 1
	cM = Fn21875(m, g, base.I32_wrap_i64(cF), base.I32_wrap_i64(int64(uint64(cF)>>32)), l4)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cO = Fn21875(m, d, base.I32_wrap_i64(cE), base.I32_wrap_i64(int64(uint64(cE)>>32)), l4)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cQ = Fn21875(m, e, base.I32_wrap_i64(cD), base.I32_wrap_i64(int64(uint64(cD)>>32)), l4)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = -1
	cS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cS {
		f = H
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn <= 0 {
		j = 1
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = 0
	L = bn
	N = G
	br = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(uint32(K+L) >> 1)
	O = *(*int32)(unsafe.Add(a, uint32(cT+k<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if base.B2i32(P == 0)|base.B2i32(P != bt) != 0 {
		T = P
		U = bt
		goto h
	}
	bu = 1
	Q = bs + bu
	R = bq + bu
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if l == 0 {
		T = l
		U = S
		goto h
	}
	bv = 1
	if l == S {
		Q = Q + bv
		R = R + bv
		goto v
	}
	T = l
	U = S
h:
	bw = T - U
	if bw == 0 {
		goto w
	}
	p = bw
	ah = N
	ai = br
x:
	cU = base.B2i32(p < 0)
	if p < 0 {
		goto y
	}
	aj = K
z:
	if p < 0 {
		goto A
	}
	ak = k
B:
	if aj < ak {
		K = aj
		L = ak
		N = ah
		br = ai
		goto u
	}
	if ai == 0 {
		j = 1
		goto c
	}
	if ah == 0 {
		goto d
	}
C:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+205)) = uint8(b9)
	ca = 2
	cb = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if base.B2i32(aR == b9)|base.B2i32(aR != cc) != 0 {
		aV = aR
		aW = cc
		goto i
	}
	aS = cb + 1
	aT = 8990038
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if z == 0 {
		aV = z
		aW = aU
		goto i
	}
	cd = 1
	if z == aU {
		aS = aS + cd
		aT = aT + cd
		goto D
	}
	aV = z
	aW = aU
i:
	if aV-aW == 0 {
		j = ca
		goto c
	}
	aX = 0
	dc = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aX < dc {
		goto E
	}
F:
	A = c + 8
	ce = 8990037
	*(*int32)(unsafe.Add(a, uint32(A))) = ce
	m.StepsLeft = b - 1
	df = Fn26283(m, ce)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	di = Fn21875(m, e, dg, dh, l4)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aY = c + 24
	cf = c + 207
	cg = c + 206
	ch = c + 205
	dk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dk {
		goto e
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(B)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ci <= B {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aY)+116))
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+60))
	cl = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = 0
	a0 = ci
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(aZ+a0) >> 1)
	a1 = *(*int32)(unsafe.Add(a, uint32(dl+C<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != cn) != 0 {
		a6 = a2
		a7 = cn
		goto j
	}
	co = 1
	a3 = cm + co
	a4 = cl + co
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if D == 0 {
		a6 = D
		a7 = a5
		goto j
	}
	cp = 1
	if D == a5 {
		a3 = a3 + cp
		a4 = a4 + cp
		goto H
	}
	a6 = D
	a7 = a5
j:
	cq = a6 - a7
	if cq != 0 {
		i = cq
		goto f
	}
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(dm)
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+60))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if base.B2i32(a8 == 0)|base.B2i32(a8 != cs) != 0 {
		bc = a8
		bd = cs
		goto k
	}
	ct = 1
	a9 = cr + ct
	ba = ck + ct
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if E == 0 {
		bc = E
		bd = bb
		goto k
	}
	cu = 1
	if E == bb {
		a9 = a9 + cu
		ba = ba + cu
		goto I
	}
	bc = E
	bd = bb
k:
	cv = bc - bd
	if cv != 0 {
		i = cv
		goto f
	}
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(dn)
	cw = *(*int32)(unsafe.Add(a, uint32(a1)+116))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if base.B2i32(be == 0)|base.B2i32(be != cx) != 0 {
		bi = be
		bj = cx
		goto l
	}
	cy = 1
	bf = cw + cy
	bg = cj + cy
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if F == 0 {
		bi = F
		bj = bh
		goto l
	}
	cz = 1
	if F == bh {
		bf = bf + cz
		bg = bg + cz
		goto J
	}
	bi = F
	bj = bh
l:
	cA = bi - bj
	if cA != 0 {
		i = cA
		goto f
	}
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(do)
	cB = C
K:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+205)))
	if dq != 0 {
		f = cB
		goto b
	}
	j = ca
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	f = -1
b:
	m.StepsLeft = b - 1
	Fn21831(m, e)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, g)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt == 0 {
		cC = f
		goto t
	}
a:
	m.StepsLeft = b
	return 0
w:
	bx = *(*int32)(unsafe.Add(a, uint32(O)+60))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if base.B2i32(V == 0)|base.B2i32(V != by) != 0 {
		Z = V
		aa = by
		goto m
	}
	bz = 1
	W = bx + bz
	X = bp + bz
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if n == 0 {
		Z = n
		aa = Y
		goto m
	}
	bA = 1
	if n == Y {
		W = W + bA
		X = X + bA
		goto L
	}
	Z = n
	aa = Y
m:
	bB = Z - aa
	if bB == 0 {
		goto M
	}
	bH = bB
	bI = N
N:
	p = bH
	ah = bI
	ai = 1
	goto x
M:
	bC = *(*int32)(unsafe.Add(a, uint32(O)+116))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if base.B2i32(ab == 0)|base.B2i32(ab != bD) != 0 {
		af = ab
		ag = bD
		goto n
	}
	bE = 1
	ac = bC + bE
	ad = bo + bE
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if o == 0 {
		af = o
		ag = ae
		goto n
	}
	bF = 1
	if o == ae {
		ac = ac + bF
		ad = ad + bF
		goto O
	}
	af = o
	ag = ae
n:
	bG = af - ag
	if bG != 0 {
		bH = bG
		bI = 1
		goto N
	}
	f = k
	goto b
y:
	aj = k + 1
	goto z
A:
	ak = L
	goto B
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	q = cW
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q <= 0 {
		goto Q
	}
	bJ = q - 1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(q+(cV-1)))))
	if cX != 45 {
		q = bJ
		goto P
	}
	r = bJ
R:
	if 0 < r {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if base.B2i32(al == 0)|base.B2i32(al != bM) != 0 {
		ap = al
		aq = bM
		goto o
	}
	am = bL + 1
	an = 8452767
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if t == 0 {
		ap = t
		aq = ao
		goto o
	}
	bN = 1
	if t == ao {
		am = am + bN
		an = an + bN
		goto T
	}
	ap = t
	aq = ao
o:
	if ap-aq == 0 {
		goto U
	}
	ar = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ar < c1 {
		goto V
	}
W:
	as = c + 16
	bO = 8452766
	*(*int32)(unsafe.Add(a, uint32(as))) = bO
	m.StepsLeft = b - 1
	c4 = Fn26283(m, bO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	c7 = Fn21875(m, d, c5, c6, l4)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < c9 {
		f = H
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP <= 0 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = bQ
	au = bP
	av = bQ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(at+au) >> 1)
	aw = *(*int32)(unsafe.Add(a, uint32(da+u<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if base.B2i32(ax == 0)|base.B2i32(ax != bV) != 0 {
		aB = ax
		aC = bV
		goto p
	}
	bW = 1
	ay = bU + bW
	az = bT + bW
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if v == 0 {
		aB = v
		aC = aA
		goto p
	}
	bX = 1
	if v == aA {
		ay = ay + bX
		az = az + bX
		goto Z
	}
	aB = v
	aC = aA
p:
	bY = aB - aC
	if bY != 0 {
		h = bY
		y = av
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if base.B2i32(aD == 0)|base.B2i32(aD != b0) != 0 {
		aH = aD
		aI = b0
		goto q
	}
	b1 = 1
	aE = bZ + b1
	aF = bS + b1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if w == 0 {
		aH = w
		aI = aG
		goto q
	}
	b2 = 1
	if w == aG {
		aE = aE + b2
		aF = aF + b2
		goto aa
	}
	aH = w
	aI = aG
q:
	b3 = aH - aI
	if b3 != 0 {
		h = b3
		y = av
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)+116))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if base.B2i32(aJ == 0)|base.B2i32(aJ != b5) != 0 {
		aN = aJ
		aO = b5
		goto r
	}
	b6 = 1
	aK = b4 + b6
	aL = bR + b6
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if x == 0 {
		aN = x
		aO = aM
		goto r
	}
	b7 = 1
	if x == aM {
		aK = aK + b7
		aL = aL + b7
		goto ab
	}
	aN = x
	aO = aM
r:
	b8 = aN - aO
	if b8 != 0 {
		h = b8
		y = 1
		goto g
	}
	f = u
	goto b
Q:
	r = -1
	goto R
S:
	bK = 0
	if bK < r {
		goto ac
	}
	s = bK
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if s < cY {
		goto ae
	}
af:
	goto X
ac:
	s = r
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ+s))) = uint8(c0)
	goto af
U:
	j = 2
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ar
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c2+ar))) = uint8(c3)
	goto W
ag:
	if y == 0 {
		goto d
	}
	goto C
g:
	db = base.B2i32(h < 0)
	if h < 0 {
		goto ah
	}
	aP = at
ai:
	if h < 0 {
		goto aj
	}
	aQ = u
ak:
	if aP < aQ {
		at = aP
		au = aQ
		av = y
		goto Y
	}
	goto ag
ah:
	aP = u + 1
	goto ai
aj:
	aQ = au
	goto ak
E:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aX
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(dd+aX))) = uint8(de)
	goto F
e:
	cB = -1
	goto K
f:
	dp = base.B2i32(i < 0)
	if i < 0 {
		goto al
	}
	bk = aZ
am:
	if i < 0 {
		goto an
	}
	bl = C
ao:
	if bk < bl {
		aZ = bk
		a0 = bl
		goto G
	}
	goto e
al:
	bk = C + 1
	goto am
an:
	bl = a0
	goto ao
}
func Fn25819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bc, c, bd, i, d, be, bf, ai, aj, t, bg, ak, al, k, C int32
	var am, D, bh, bi, bj, f, l, bk, an, ao, E, bl, F, G, bm, H int32
	var ap, e, aq, ar, as, h, I, bn, bo, bp, at, au, bq, av, aw, n int32
	var br, J, g, ax, ay, K, bs, bt, bu, L, az, N, bv, bw, bx, o int32
	var aA, by, u, bz, bA, bB, bC, aB, aC, bD, aD, aE, bE, bF, bG, bH int32
	var bI, aF, aG, bJ, bK, aH, O, p, P, bL, bM, bN, Q, bO, aI, bP int32
	var R, aJ, S, aK, aL, T, U, V, v, bQ, w, W, aM, bR, X, bS int32
	var bT, bU, bV, aN, aO, bW, j, bX, bY, bZ, b0, Y, b1, aP, Z, aQ int32
	var q, x, b2, aR, aS, b3, aT, y, aa, aU, aV, aW, aX, ab, aY, aZ int32
	var b4, z, b5, b6, b7, a0, b8, r, b9, ca, cb, cc, ac, cd, a1, ad int32
	var a2, s, A, ce, a3, a4, cf, a5, B, ae, a6, a7, a8, a9, af, ba int32
	var cg, ch, ci, ag, bb, cj, ck int32
	_, _, _, _ = bZ, cb, ch, cj
	ah = 0
	bc = m.G0
	c = bc - 96
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	d = Fn23367(m, c+8, i<<1, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bf {
		goto b
	}
	ai = 1
	if i <= ai {
		goto m
	}
	aj = i
n:
	m.StepsLeft = b - 1
	t = Fn21879(m, aj<<1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if t != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.StepsLeft = b - 1
	cj = Fn23369(m, d)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck == 0 {
		m.G0 = c + 96
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
m:
	aj = ai
	goto n
o:
	ak = 0
	al = base.B2i32(i <= ak)
	if al == ak {
		goto q
	}
r:
	aw = l0 + 12
	n = ah
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aw+n<<2))) = br
	if al == 0 {
		goto t
	}
u:
	aE = n + 1
	if aE != 256 {
		n = aE
		goto s
	}
	m.StepsLeft = b - 1
	Fn21881(m, t)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+1036)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bG {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn21881(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aG = Fn21879(m, aF<<2)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	if aG == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < bK {
		goto w
	}
x:
	R = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aw + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if S < aL-1 {
		goto z
	}
A:
	bb = R + 1
	if bb != 256 {
		R = bb
		goto y
	}
	goto b
q:
	k = ah
	C = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 0
	if k < D {
		f = D
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bh <= k {
		f = D
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+k<<2)))
	f = bj
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	an = int32(*(*int16)(unsafe.Add(a, uint32(f)+24)))
	if an < 0 {
		goto C
	}
	ao = an >> 5
D:
	if l != ao {
		goto E
	}
	au = 65535
F:
	bq = base.I32_extend16_s(au)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bq)
	av = k + 1
	if i != av {
		k = av
		C = C + 2
		goto B
	}
	goto r
C:
	ao = bk
	goto D
E:
	E = f + 20
	bl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if F < 0 {
		goto G
	}
	G = F >> 5
H:
	if uint32(G) <= uint32(l) {
		h = 65535
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if F&2 != 0 {
		goto I
	}
	H = bm
J:
	ap = H + l<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if e&63488 != 55296 {
		h = e
		goto c
	}
	if e&1024 == 0 {
		goto K
	}
	if l <= 0 {
		h = e
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ap-2))))
	if as&64512 != 55296 {
		h = e
		goto c
	}
	h = e + as<<10 - 56613888
c:
	I = h
L:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	bo = Fn25824(m, bn, I)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto M
	}
	at = I & 255
N:
	au = at
	goto F
G:
	G = bl
	goto H
I:
	H = f + 26
	goto J
K:
	aq = l + 1
	if aq == G {
		h = e
		goto c
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(H+aq<<1))))
	if ar&64512 != 56320 {
		h = e
		goto c
	}
	I = e<<10 + ar - 56613888
	goto L
M:
	at = -1
	goto N
t:
	J = t
	g = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*int16)(unsafe.Add(a, uint32(J))))
	if 0 <= ax {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = 0
	if g < N {
		o = N
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bv <= g {
		o = N
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+g<<2)))
	o = bx
g:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aA != 0 {
		goto Q
	}
	u = by
R:
	if u != 0 {
		goto S
	}
	aB = 1
T:
	if aB == 0 {
		goto h
	}
	aC = o
U:
	m.StepsLeft = b - 1
	Fn23374(m, d, aC, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	aD = g + 1
	if i != aD {
		J = J + 2
		g = aD
		goto O
	}
	goto u
P:
	if ax != n {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 0
	if g < K {
		L = K
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bs <= g {
		L = K
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+g<<2)))
	L = bu
i:
	aC = L
	goto U
Q:
	u = aA
	goto R
S:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, u+4, n&255)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aB = bB
	goto T
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
w:
	aH = 0
	O = aH
	p = aH
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 0
	if p < P {
		Q = P
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bL <= p {
		Q = P
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+p<<2)))
	Q = bN
j:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bO+O))) = Q
	aI = p + 1
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI < bP {
		O = O + 4
		p = aI
		goto V
	}
	goto x
z:
	T = S
	U = S<<2 + 4
	V = aL
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = T + 1
	if V <= v {
		ag = V
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bQ+T<<2)))
	W = U
	aM = v
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(bR+W)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, w, X)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65557
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25677624
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(bW)
	j = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, w, j, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Y = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if aP < Y {
		goto Z
	}
	Z = aP >> 5
aa:
	aQ = 15
	if Z < aQ {
		goto ab
	}
	q = aQ
ac:
	x = l1 + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aR&2 != 0 {
		goto ad
	}
	aS = b2
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = base.I32_extend16_s(aR)
	if aT < 0 {
		goto af
	}
	y = aT >> 5
ag:
	if Y < y {
		goto ah
	}
	aa = y
ai:
	aU = aS + aa<<1
	if x == aU {
		goto d
	}
	aV = y - aa
	if q < aV {
		goto aj
	}
	aW = aV
ak:
	aX = 0
	if aX <= q {
		goto al
	}
	ab = aX
am:
	if ab <= 0 {
		goto d
	}
	aY = ab << 1
	if aY == 0 {
		goto d
	}
	base.MemoryCopy(m, x, aU, aY)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	aZ = 1
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(x+q<<(uint(aZ)%32)))) = uint16(b4)
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if z&aZ != 0 {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if z < 0 {
		goto ao
	}
	a0 = z >> 5
ap:
	if a0 == 0 {
		goto l
	}
	b8 = z & 30
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(b8)
l:
	r = c + 32
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, X, r, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ac = 0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if a1 < ac {
		goto aq
	}
	ad = a1 >> 5
ar:
	a2 = 15
	if ad < a2 {
		goto as
	}
	s = a2
at:
	A = l1 + 40
	ce = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if a3&2 != 0 {
		goto au
	}
	a4 = ce
av:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto aw
	}
	B = a5 >> 5
ax:
	if ac < B {
		goto ay
	}
	ae = B
az:
	a6 = a4 + ae<<1
	if A == a6 {
		goto e
	}
	a7 = B - ae
	if s < a7 {
		goto aA
	}
	a8 = a7
aB:
	a9 = 0
	if a9 <= s {
		goto aC
	}
	af = a9
aD:
	if af <= 0 {
		goto e
	}
	ba = af << 1
	if ba == 0 {
		goto e
	}
	base.MemoryCopy(m, A, a6, ba)
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(A+s<<1))) = uint16(cg)
	m.StepsLeft = b - 1
	ch = Fn23018(m, r)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
k:
	if v < ag-1 {
		T = v
		U = U + 4
		V = ag
		goto W
	}
	goto A
Y:
	aN = aM + 1
	aO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aN < aO {
		W = W + 4
		aM = aN
		goto X
	}
	ag = aO
	goto k
Z:
	Z = b1
	goto aa
ab:
	q = Z
	goto ac
ad:
	aS = c + 38
	goto ae
af:
	y = b3
	goto ag
ah:
	aa = Y
	goto ai
aj:
	aW = q
	goto ak
al:
	ab = aW
	goto am
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b5&1 != 0 {
		goto aE
	}
aF:
	goto l
aE:
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(b6)
	goto aF
ao:
	a0 = b7
	goto ap
aq:
	ad = cd
	goto ar
as:
	s = ad
	goto at
au:
	a4 = c + 38
	goto av
aw:
	B = cf
	goto ax
ay:
	ae = ac
	goto az
aA:
	a8 = s
	goto aB
aC:
	af = a8
	goto aD
}
func Fn25832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, az, c, aA, aB, aC, aD, aE, Q, R, aF, aG, aH, aI, aJ, k int32
	var aK, S, aL, aM, aN, aO, t, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, T, l, aZ, U, V, u, e, f, W, a0, a1, v, w, a2, x int32
	var X, d, Y, Z, aa, g, q, a3, y, a4, a5, a6, a7, a8, ab, ac int32
	var z, a9, ba, bb, bc, ad, A, B, C, bd, be, bf, h, bg, bh, bi int32
	var bj, D, E, ae, F, bk, af, ag, n, ah, ai, bl, aj, ak, bm, bn int32
	var bo, bp, al, am, r, bq, br, bs, bt, bu, i, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, an, bE, bF, bG, bH, G, ao, bI, o, H, I, ap int32
	var aq, bJ, bK, bL, bM, ar, J, as, at, bN, au, K, av, L, p, s int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, aw, ax, ay, N, O, P int32
	_, _, _, _, _ = aX, a5, by, bE, bG
	j = 0
	az = m.G0
	c = az - 128
	m.G0 = c
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if aA == j {
		goto f
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(aG)
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25677624
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	m.StepsLeft = b - 1
	k = m.T0[aJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 < l2 {
		goto g
	}
	aS = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aS)
	aT = 34
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32))(m, l1, k, k, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	T = 1
h:
	l = T + k
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if U < 0 {
		goto i
	}
	V = U >> 5
j:
	if 0 < V {
		goto k
	}
	n = l
	ah = j
	ai = j
l:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if aj < 0 {
		goto m
	}
	ak = aj >> 5
n:
	if 0 < ak {
		goto o
	}
	r = n
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32, int32, int32))(m, l1, l, r, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	i = r - l
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32, int32, int32, int32))(m, l1, i+k, r+i, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	by = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2+i, l3+i, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bq == ah {
		goto q
	}
	an = ai
r:
	m.StepsLeft = b - 1
	bE = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn23018(m, c - -64)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	G = i
	ao = an
s:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if bI != 0 {
		goto t
	}
u:
	m.G0 = c + 128
	m.StepsLeft = b
	return G
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, l0+8)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if Q < 0 {
		goto v
	}
	R = Q >> 5
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = R
	ao = aF
	goto s
a:
	m.StepsLeft = b
	return 0
v:
	R = aE
	goto w
g:
	S = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l1, l2-S)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if uint32(aN) < 65536 {
		goto x
	}
	t = 2
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2-t, l2, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	T = t
	goto h
x:
	t = S
	goto y
i:
	V = aZ
	goto j
k:
	u = l0 + 8
	e = l
	f = j
	W = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if v < 0 {
		goto A
	}
	w = v >> 5
B:
	if uint32(w) <= uint32(f) {
		g = 65535
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if v&2 != 0 {
		goto C
	}
	x = a2
D:
	X = x + f<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if d&63488 != 55296 {
		g = d
		goto b
	}
	if d&1024 == 0 {
		goto E
	}
	if f <= 0 {
		g = d
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(X-2))))
	if aa&64512 != 55296 {
		g = d
		goto b
	}
	g = d + aa<<10 - 56613888
b:
	q = g
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	y = Fn25825(m, a3, q)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if y == 0 {
		goto G
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if ab < 0 {
		goto H
	}
	ac = ab >> 5
I:
	if ac <= 0 {
		h = e
		goto c
	}
	z = c - -64
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l1, e, e, z)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	A = base.I32_extend16_s(ad)
	if A < 0 {
		goto J
	}
	B = A >> 5
K:
	C = B + e
	if ad&1 != 0 {
		goto L
	}
	if B == 0 {
		h = C
		goto c
	}
	bf = A & 30
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(bf)
	h = C
c:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, l1, h, h, l4)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	D = bi + h
M:
	if f == a0 {
		goto N
	}
	E = W
O:
	if uint32(q) < 65536 {
		goto P
	}
	ae = 2
Q:
	F = ae + f
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if af < 0 {
		goto R
	}
	ag = af >> 5
S:
	if F < ag {
		e = D
		f = F
		W = E
		goto z
	}
	n = D
	ah = F
	ai = E
	goto l
A:
	w = a1
	goto B
C:
	x = l0 + 14
	goto D
E:
	Y = f + 1
	if Y == w {
		g = d
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(x+Y<<1))))
	if Z&64512 != 56320 {
		g = d
		goto b
	}
	q = d<<10 + Z - 56613888
	goto F
G:
	m.StepsLeft = b - 1
	a5 = Fn23029(m, c - -64, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	D = e
	goto M
H:
	ac = a8
	goto I
J:
	B = bc
	goto K
L:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bd&1 != 0 {
		goto T
	}
U:
	h = C
	goto c
T:
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(be)
	goto U
N:
	E = e - l
	goto O
P:
	ae = 1
	goto Q
R:
	ag = bk
	goto S
m:
	ak = bl
	goto n
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32, int32, int32, int32))(m, l1, n, n, c - -64)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if al < 0 {
		goto V
	}
	am = al >> 5
W:
	r = am + n
	goto p
V:
	am = bp
	goto W
q:
	an = i
	goto r
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o < 0 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if au < 0 {
		goto Y
	}
	K = au >> 5
Z:
	if K < o {
		goto aa
	}
	P = l2 + ao
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	goto u
X:
	if 0 < l2 {
		goto ab
	}
	as = l2
	at = o
ac:
	P = as + at
	goto d
ab:
	H = 0 - o
	I = l2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = H - ap
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+40))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l1, I-ap)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if uint32(bL) < 65536 {
		goto ae
	}
	ar = -2
af:
	J = ar + I
	if H == 1 {
		goto ag
	}
	if 0 < J {
		H = aq
		I = J
		goto ad
	}
ag:
	as = J
	at = 0 - aq
	goto ac
ae:
	ar = -1
	goto af
Y:
	K = bN
	goto Z
aa:
	av = l2 + G
	L = o - K
	if L <= 0 {
		N = av
		O = L
		goto e
	}
	p = av
	s = L
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	m.StepsLeft = b - 1
	bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ <= p {
		N = p
		O = s
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if uint32(bU) < 65536 {
		goto ai
	}
	aw = 2
aj:
	ax = aw + p
	ay = 1
	if ay < s {
		p = ax
		s = s - ay
		goto ah
	}
	N = ax
	O = 0
e:
	P = N + O
	goto d
ai:
	aw = 1
	goto aj
}
func Fn25917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, P, c, Q, v, R, w, l, S, T, U, x, V, W, y, X int32
	var d, Y, Z, aa, ab, ac, z, ad, A, ae, B, af, ag, ah, n, ai int32
	var aj, g, k, ak, al, C, am, an, D, ao, p, E, F, ap, G, q int32
	var aq, r, h, ar, as, H, I, J, at, K, s, au, av, aw, t, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, L, aG, u, e, aH, N, aI, aJ int32
	var aK, aL, aM, i, aN, aO, aP, aQ, aR, aS, aT, aU, O, aV, j, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, f int32
	var a8 int64
	_, _, _, _, _, _, _, _, _, _, _ = ab, az, aB, aD, aJ, aL, aP, aR, aY, a0, a2
	o = 0
	P = m.G0
	c = P - 528
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Q {
	case 0, 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 528
	m.StepsLeft = b
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = o
	goto b
c:
	f = 0
	goto b
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
g:
	m.StepsLeft = b - 1
	aT = Fn25896(m, c+16, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn23012(m, c+460, l1+4)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn21879(m, 148)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if j != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	m.StepsLeft = b - 1
	a2 = Fn23018(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25897(m, aT)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	i = Fn21879(m, 148)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if i != 0 {
		goto s
	}
	goto e
k:
	m.StepsLeft = b - 1
	B = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	n = Fn23366(m, B, 14262, 0, ah, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aj {
		goto d
	}
	g = 1
	k = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if k < al {
		goto u
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	m.StepsLeft = b - 1
	e = Fn21879(m, 148)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	f = u
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	m.StepsLeft = b - 1
	A = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, c+4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if A != 0 {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
l:
	m.StepsLeft = b - 1
	d = Fn21879(m, 148)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d != 0 {
		goto w
	}
	goto e
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	y = m.T0[W].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y != 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
j:
	m.StepsLeft = b - 1
	v = Fn21879(m, 84)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	m.StepsLeft = b - 1
	l = Fn25993(m, v, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		T = 0
		*(*uint8)(unsafe.Add(a, uint32(l)+80)) = uint8(T)
		*(*int32)(unsafe.Add(a, uint32(l)+76)) = w
		*(*int32)(unsafe.Add(a, uint32(l))) = 57614616
		U = *(*int32)(unsafe.Add(a, uint32(w+4)+1040))
		*(*int32)(unsafe.Add(a, uint32(l)+72)) = U
		f = l
		goto b
	}
a:
	m.StepsLeft = b
	return 0
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25677624
	m.StepsLeft = b - 1
	ab = Fn23012(m, d+68, l1+4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	f = o
	goto b
u:
	m.StepsLeft = b - 1
	C = Fn21879(m, 84)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C == 0 {
		goto n
	}
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+464)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = 25677624
	D = 0
	ao = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	if ao != 0 {
		goto x
	}
	G = D
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57613242
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a8
	q = c + 460
	m.StepsLeft = b - 1
	Fn23057(m, q, c+8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = c + 16
	h = c + 396
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677624
	if uint32(g) <= 65535 {
		goto z
	}
	if 1114111 < uint32(g) {
		goto A
	}
	as = int32(uint32(g)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(as)
	H = g&1023 | -9216
	I = 8
	J = 66
B:
	*(*uint16)(unsafe.Add(a, uint32(h+I))) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(J)
A:
	m.StepsLeft = b - 1
	Fn22998(m, r, q, h)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	s = 0
	if k < s {
		t = s
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if au <= k {
		t = s
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av+k<<2)))
	t = aw
f:
	m.StepsLeft = b - 1
	ax = Fn25902(m, C, r, t, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn23018(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn23018(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn23018(m, q)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23375(m, n, ax, l3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aG <= 0 {
		g = g + L
		k = k + L
		goto t
	}
	goto d
x:
	p = 57613244
	E = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E + 1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ap != 0 {
		p = p + 2
		E = F
		goto C
	}
	G = F
	goto y
z:
	H = g
	I = 6
	J = 34
	goto B
v:
	N = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	m.StepsLeft = b - 1
	aJ = Fn23012(m, e+N, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn23012(m, e+68, l1+N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+140)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	f = u
	goto b
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	aP = Fn23012(m, i+4, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn23012(m, i+68, l1+4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = aO
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto c
q:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aY = Fn23012(m, j+4, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn23012(m, j+68, O)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = base.B2i32(aX == 1)
	*(*int64)(unsafe.Add(a, uint32(j)+132)) = 0
	goto r
}
func Fn26106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, R, l, f, S, T, v, w, x, n, y, z, A, o, B int32
	var p, C, q, D, E, d, e, g, F, G, H, r, I, J, s, h int32
	var K, t, i, j, u, L, N, O, P, Q int32
	c = *(*int32)(unsafe.Add(a, _consts[130]))
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn26283(m, c)
	a = m.M
	b = m.StepsLeft
	if uint32(l1) < uint32(S+1) {
		goto e
	}
	if (c^l0)&3 != 0 {
		goto f
	}
	if c&3 == 0 {
		d = c
		e = l0
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if v == 0 {
		goto a
	}
	w = 1
	x = l0 + w
	n = c + w
	if n&3 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	if y == 0 {
		goto a
	}
	z = 2
	A = l0 + z
	o = c + z
	if o&3 == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	if B == 0 {
		goto a
	}
	p = 3
	C = l0 + p
	q = c + p
	if q&p == 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 4
	d = c + E
	e = l0 + E
b:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	F = -2139062144
	if (16843008-g|g)&F != F {
		t = d
		i = g
		j = e
		goto c
	}
	G = d
	H = g
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	I = 4
	J = r + I
	s = G + I
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	K = -2139062144
	if (16843008-h|h)&K == K {
		G = s
		H = h
		r = J
		goto j
	}
	t = s
	i = h
	j = J
c:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	if i&255 == 0 {
		goto a
	}
	u = t + 1
	L = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	if P != 0 {
		u = u + N
		L = O
		goto k
	}
a:
	Q = l0
l:
	m.StepsLeft = b
	return Q
d:
	k = 0
	m.StepsLeft = b - 1
	R = Fn26283(m, c)
	a = m.M
	b = m.StepsLeft
	l = R + 1
	m.StepsLeft = b - 1
	f = Fn26295(m, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(f == k)|base.B2i32(l == k) == k {
		goto m
	}
n:
	if f != 0 {
		Q = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, f, c, l)
	goto n
e:
	*(*int32)(unsafe.Add(a, _consts[4])) = 68
	m.StepsLeft = b
	return 0
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = c
	i = T
	j = l0
	goto c
g:
	d = n
	e = x
	goto b
h:
	d = o
	e = A
	goto b
i:
	d = q
	e = C
	goto b
}
func Fn26568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, R, S, T, U, V, c, i, W, X, Y, e, Z, aa, t, ab int32
	var k, ac, u, ad, ae, af, ag, ah, ai, v, aj, ak, al, am, an, ao int32
	var f, ap, aq, w, ar, l, as, x, at, au, av, y, aw, ax, ay, az int32
	var z, aA, aB, aC, A, aD, aE, n, aF, aG, aH, g, aI, aJ, aK, aL int32
	var aM, j, B, o, aN, C, D, aO, aP, aQ, aR, aS, aT, E, F, aU int32
	var aV, G, aW, aX, aY, H, aZ, a0, a1, I, a2, a3, h, a4, a5, J int32
	var a6, p, a7, K, a8, a9, ba, L, bb, bc, N, bd, be, bf, O, bg int32
	var bh, q, bi, bj, bk, bl, bm, bn, bo, bp, P, bq, r, br, bs, Q int32
	var d int32
	_ = aN
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(s)+28))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S != 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto g
	}
	m.StepsLeft = b - 1
	br = Fn5341(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto h
	}
	Q = c
i:
	d = Q
b:
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aO = Fn5341(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		d = l2
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aQ == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	bl = Fn5384(m, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		d = l2
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5051(m, bn, c, 45)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+36))
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = bq | 2
	r = c
e:
	c = r + 1
	goto f
j:
	if i != 13 {
		goto l
	}
	g = c + 1
	if uint32(l2) <= uint32(g) {
		goto m
	}
	m.StepsLeft = b - 1
	aK = Fn5341(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		d = l2
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 10
	*(*uint8)(unsafe.Add(a, uint32(aM-1))) = uint8(j)
	B = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = B
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aN = base.B2i32(o == j)
	if o == j {
		goto n
	}
	C = g
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = C
	if o == j {
		goto p
	}
	D = c
q:
	r = D
	goto e
l:
	if i != 62 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3645
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+44))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = aj | 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5051(m, ak, c, l4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	am = Fn5341(m, l0, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		d = l2
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = ap - aq
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	l = Fn4902(m, ar, w+1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	if l == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x != 0 {
		goto s
	}
t:
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = *(*int32)(unsafe.Add(a, uint32(f)+24))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(au+av))) = uint8(y)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = c
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ay&16 == y {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+44)))
	if aA&1 != 0 {
		goto w
	}
	A = z
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	n = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	if n == 0 {
		goto y
	}
	base.MemoryFill(m, n, int32(0), int32(48))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	m.StepsLeft = b
	return c + 1
r:
	if l6 != i {
		r = c
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn5341(m, l0, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		d = l2
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = Z - aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	k = Fn4902(m, ab, t+1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if u != 0 {
		goto z
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+af))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, k, ad, u)
	goto A
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, l, at, x)
	goto t
u:
	m.StepsLeft = b - 1
	Fn5337(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5338(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = aC
	goto x
y:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aG != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
m:
	m.StepsLeft = b - 1
	aI = Fn5341(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3652
	m.StepsLeft = b
	return g
n:
	C = B
	goto o
p:
	D = g
	goto q
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aT
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aU == 0 {
		goto B
	}
	H = F
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	Fn5051(m, aZ, a0, 14)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+44))
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = a2 | 4
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = a4 - a5
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	p = Fn4902(m, a6, J+1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	if p == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if K != 0 {
		goto D
	}
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+24))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(a9+ba))) = uint8(L)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bb&16 == L {
		goto F
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N)+44)))
	if bd&1 != 0 {
		goto H
	}
	O = N
I:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	q = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, l0, O, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	if q == 0 {
		goto J
	}
	base.MemoryFill(m, q, int32(0), int32(48))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bk
	m.StepsLeft = b
	return l2
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aV
	G = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	H = aY
	goto C
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, p, a8, K)
	goto E
F:
	m.StepsLeft = b - 1
	Fn5337(m, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5338(m, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = bf
	goto I
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bj != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
h:
	Q = l2
	goto i
}
