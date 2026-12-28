package p72

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p66"
	"unsafe"
)

func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, l, c, t, n, o, ag, ah, ai, p, u, aj, f, v, q int32
	var w, ak, x, al, y, z, A, B, am, C, h, an, ao, i, ap, D int32
	var aq, E, ar, as, at, au, F, av, aw, ax, G, H, I, ay, az, J int32
	var K, L, aA, aB, aC, aD, aE, aF, aG, aH, r, N, aI, O, P, aJ int32
	var aK, aL, aM, Q, aN, aO, j, R, S, T, U, V, W, s, X, Y int32
	var aP, aQ, Z, aR, aS, k, aT, aU, aa, aV, ab, ac, ad, d int32
	var aW, aX, aY, aZ, ae, af, a0, a1, a2, a3 int64
	g = m.G0
	e = g + -64
	m.G0 = e
	l = -2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = l
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto i
	default:
		d = l
	case 3:
		goto j
	case 6:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ax - 2 {
	case 0:
		goto n
	default:
		d = l
		goto a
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
	}
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	m.StepsLeft = b - 1
	Fn742(m, l3, 8422663, 9, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn742(m, l3, 8773098, 7, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = 3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn742(m, l3, 8652880, F, int32(uint32(av&8)>>(uint(F)%32)))
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto c
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(E)
	d = E
	goto a
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	an = base.B2i32(l2 != h)
	ao = m.G0
	i = ao - 16
	m.G0 = i
	m.StepsLeft = b - 1
	ap = Fn23508(m, C, 3, h)
	a = m.M
	b = m.StepsLeft
	if l2 != h {
		goto t
	}
	D = 4
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap&-5 | D
	m.StepsLeft = b - 1
	aq = Fn23508(m, C, 4, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	if aq == -1 {
		d = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(an)
	d = am
	goto a
m:
	if l2 == -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(l2)
e:
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == n {
		d = n
		goto a
	}
	if l2 != 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if ag&4 != 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah != 1 {
		y = o
		goto w
	}
f:
	ai = 12801
	p = g + -48
	u = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	v = -1
	if p == u {
		q = v
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2147482 < uint64(ae) {
		q = v
		goto g
	}
	af = 1000
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a1 = base.I64_div_s(a0, af)
	q = base.I32_wrap_i64(ae*af + a1)
g:
	m.StepsLeft = b - 1
	w = Fn23509(m, f+8, 1, q)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < w {
		goto x
	}
	x = w
y:
	if x <= 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	y = al
w:
	z = 1
	m.StepsLeft = b - 1
	A = Fn23558(m, y, g+-52, z, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		d = n
		goto a
	}
	if 0 <= A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	d = 0 - base.B2i32(B != 6)&base.B2i32(B != 35)
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW != -1 {
		t = c + 8
		aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	aX = int64(*(*int32)(unsafe.Add(a, _consts[1])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	goto e
x:
	x = ak
	goto y
t:
	D = h
	goto u
b:
	m.StepsLeft = b
	return 0
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>1)&12)+uint32(_consts[2])))
	if uint32(aa-4) < 4294967293 {
		ac = 28
		goto h
	}
	m.StepsLeft = b - 1
	aV = m.Wasi_snapshot_preview1.Sock_shutdown(m, aT, aa)
	a = m.M
	b = m.StepsLeft
	ab = aV & 65535
	if ab != 0 {
		ac = ab
		goto h
	}
	ad = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ad
	goto c
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	Q = 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if j&Q != 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aS = Fn23558(m, aR, aO, aN, base.B2i32(aM&Q != 0))
	a = m.M
	b = m.StepsLeft
	k = aS
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = k
	goto c
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aG != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aH = Fn23559(m, aD, aF, aE, aC&1)
	a = m.M
	b = m.StepsLeft
	r = aH
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = r
	N = 0
	if r != -1 {
		d = N
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	O = 0
	m.StepsLeft = b - 1
	P = Fn847(m, aI, O, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	m.StepsLeft = b - 1
	Fn3109(m, l0, 0, 2, 1, 54, 8524179, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, P)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = N
	goto a
p:
	J = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	L = J - K&1
	m.StepsLeft = b - 1
	aA = Fn846(m, (l3+56)&(K<<30>>31), L&(l3+48), L&(l3+52))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aA
	d = J
	goto a
o:
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	I = G - H&1
	m.StepsLeft = b - 1
	ay = Fn846(m, (l3+56)&(H<<30>>31), I&(l3+48), I&(l3+52))
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ay
	d = G
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = -1
	d = 0
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	r = -1
	goto C
A:
	R = 52
	S = l3 + R
	T = j & 1
	U = 48
	V = l3 + U
	W = l3 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	s = -1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto D
	}
	if j&2 != 0 {
		goto E
	}
F:
	if T == 0 {
		k = s
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = Z
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	k = s
	goto d
D:
	Y = 0 - T
	m.StepsLeft = b - 1
	Fn845(m, g+-48, X, j<<30>>31&W, Y&V, Y&S)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	k = s
	goto d
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	goto F
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	ad = -1
	goto z
}
func Fn1826(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, a7, aj, a8, ak, a9, ba, c, al, am, an, bb, l, bc, ao int32
	var bd, be, bf, bg, bh, g, bi, ap, bj, C, aq, ar, as, at, bk, au int32
	var av, aw, bl, bm, bn, t, bo, ax, u, h, i, D, bp, ay, n, bq int32
	var az, br, bs, E, bt, bu, aA, aB, aC, bv, bw, bx, j, v, F, by int32
	var G, aD, aE, aF, aG, aH, o, d, e, H, I, bz, aI, p, bA, aJ int32
	var bB, bC, J, bD, K, bE, bF, bG, w, L, bH, aK, bI, aL, bJ, N int32
	var bK, bL, bM, k, x, O, bN, P, aM, aN, aO, aP, Q, aQ, aR, aS int32
	var R, bO, S, aT, aU, aV, aW, bP, aX, aY, aZ, bQ, a0, bR, bS, a1 int32
	var T, f, q, U, V, bT, bU, W, bV, bW, a2, bX, a3, X, Y, bY int32
	var r, a4, y, bZ, Z, z, b0, b1, aa, A, b2, b3, B, b4, s, a5 int32
	var b5, b6, ab, ac, b7, a6, b8, ad, ae, af, ag, b9 int32
	var ca, cb, cc int64
	ah = 0
	ai = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != ai {
		goto j
	}
	ak = l0 + 48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 10 {
		goto k
	}
	c = ak
l:
	al = 1
	am = 6
	an = 9
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(bc) {
		goto m
	}
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bh
o:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bi == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj&4 != 0 {
		goto p
	}
	S = 8
	aT = ap + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT - 1
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = S + 24
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aV+S))))
	if bP == 0 {
		S = aW
		aT = aU
		goto q
	}
	aX = aW + aV
	aY = aX - 32
	cb = *(*int64)(unsafe.Add(a, uint32(aY)))
	aZ = aX - 24
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l1))) = cb
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4609(m, bR, aY)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	a1 = 0
	T = a1
	f = a0
	q = a1
	U = 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(T) < uint32(bT) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = f
	if q == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4570(m, bY)
	a = m.M
	b = m.StepsLeft
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 0
	y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bZ&4 != 0 {
		goto t
	}
	aa = 8
	A = a4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == y {
		B = y
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+aa))))
	if b3 != 0 {
		goto v
	}
	aa = aa + 24
	A = A + 1
	goto u
d:
	m.StepsLeft = b - 1
	Fn691(m, ae, af, 0, ad, ag)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	aj = 1
	m.StepsLeft = b - 1
	Fn690(m, aj, aj)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		ad = 0
		ae = ai
		af = ah
		ag = ah
		goto d
	}
b:
	m.StepsLeft = b
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = ba + 8
	goto l
m:
	m.StepsLeft = b - 1
	ao = Fn4584(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if be&64 != 0 {
		g = ao
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	goto n
a:
	m.StepsLeft = b
	return
p:
	C = 8
	aq = ap + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq - 1
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = C + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as+C))))
	if bk == 0 {
		C = at
		aq = ar
		goto w
	}
	au = at + as
	av = au - 24
	ca = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = au - 16
	bl = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l1))) = ca
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4608(m, bm, av)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if bo == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	j = bw
	v = bx
	F = bv * 12
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto z
	}
	aH = 0
	o = aH
	d = aH
	e = j
	H = 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(bz) <= uint32(o) {
		aS = I
		R = d
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	p = aI + H
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bA != 0 {
		goto B
	}
	aQ = d
	aR = e
C:
	o = o + 1
	d = aQ
	e = aR
	H = H + 16
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bO)+36)) = R
	goto e
x:
	ax = 0
	u = ax
	h = t
	i = ax
	D = 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bp) <= uint32(u) {
		aS = h
		R = i
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = ay + D
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bq != 0 {
		goto E
	}
	aB = h
	aC = i
F:
	u = u + 1
	h = aB
	i = aC
	D = D + 16
	goto D
E:
	if u != i {
		goto G
	}
	aA = h
H:
	aB = aA
	aC = i + 1
	goto F
G:
	az = 4
	br = *(*int32)(unsafe.Add(a, uint32(n-az)))
	bs = *(*int32)(unsafe.Add(a, uint32(n-8)))
	E = ay + i<<(uint(az)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bu
	goto H
z:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if t == by {
		goto I
	}
	aF = j
J:
	aG = 12
	j = aF
	v = v + aG
	F = F - aG
	goto y
I:
	G = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(G) < uint32(j) {
		goto K
	}
	aD = j
L:
	if uint32(G) < 0 {
		goto M
	}
	aE = aD
N:
	aF = aE
	goto J
K:
	aD = G
	goto L
M:
	aE = j
	goto N
B:
	if o == d {
		Q = e
		goto g
	}
	aJ = 4
	bB = *(*int32)(unsafe.Add(a, uint32(p-aJ)))
	bC = *(*int32)(unsafe.Add(a, uint32(p-8)))
	J = aI + d<<(uint(aJ)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if o != e {
		Q = e
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if bE != 0 {
		goto O
	}
	N = K
P:
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	k = bL
	x = bM
	O = bK * 12
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto R
	}
	Q = k
g:
	aQ = d + 1
	aR = Q
	goto C
O:
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	w = bG
	L = bF * 12
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(c)))
		N = bJ
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if bH != K {
		goto h
	}
	aK = w + 4
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bI != e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
h:
	aL = 12
	w = w + aL
	L = L - aL
	goto S
R:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if N == bN {
		goto T
	}
	aO = k
U:
	aP = 12
	k = aO
	x = x + aP
	O = O - aP
	goto Q
T:
	P = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(P) < uint32(k) {
		goto V
	}
	aM = k
W:
	if uint32(P) < uint32(e+1) {
		goto X
	}
	aN = aM
Y:
	aO = aN
	goto U
V:
	aM = P
	goto W
X:
	aN = k
	goto Y
s:
	bU = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = bU + U
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W-12))))
	if bV == 0 {
		X = f
		Y = q
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if bW != 0 {
		X = f
		Y = q
		goto i
	}
	a2 = W - 4
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if f != bX {
		goto Z
	}
	a3 = q
aa:
	X = f + 1
	Y = a3
i:
	T = T + 1
	f = X
	q = Y
	U = U + 24
	goto r
Z:
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = 1
	goto aa
ab:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b4 != 10 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 == 1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a5 - 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	if a6&65280 == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = B
	goto ab
t:
	Z = 8
	z = a4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == y {
		B = y
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+Z))))
	if b1 == 0 {
		Z = Z + 16
		z = z + 1
		goto ad
	}
	B = z
	goto c
v:
	B = A
	goto c
ac:
	cc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(l1))) = cc
	m.StepsLeft = b - 1
	Fn5026(m, s)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn2085(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	a := m.M
	var aP, A, c, b, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, B int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, C, j, k, l int64
	var n, D, E, F, G, H, I, J, K, L, N, O, bi, bj, bk, bl int64
	var P, e, Q, R, f, S, T, bm, bn, U, V, W, X, Y, g, Z int64
	var aa, h, ab, ac, bo, bp, ad, ae, af, ag, ah, ai, aj, bq, br, ak int64
	var al, am, an, ao, ap, aq, ar, as, o, p, q, at, bs, bt, au, av int64
	var aw, ax, ay, az, aA, r, s, t, aB, bu, bv, aC, aD, aE, aF, aG int64
	var aH, u, v, w, aI, bw, bx, aJ, aK, aL, aM, aN, x, y, z, aO int64
	var by, bz, bA, bB, bC, bD, bE, bF int64
	aP = m.G0
	A = 128
	c = aP - A
	base.MemoryCopy(m, c, l1, A)
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	be = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	b = 0
	C = bh
	j = ba
	k = bb
	l = bc
	n = bd
	D = a6 ^ 6620516959819538809
	E = a8 ^ -7276294671716946913
	F = a9 ^ 5840696475078001361
	G = be
	H = bf
	I = bg
	J = -6534734903238641935
	K = a7 ^ 2270897969802886507
	L = 4354685564936845355
	N = -4942790177534073029
	O = 7640891576956012808
	for {
		i--
		if i < 0 {
			i = base.StepsOut(m, i)
		}
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		d = 3
		bi = *(*int64)(unsafe.Add(a, uint32(c+aQ<<(uint(d)%32))))
		aR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		bj = *(*int64)(unsafe.Add(a, uint32(c+aR<<(uint(d)%32))))
		aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		bk = *(*int64)(unsafe.Add(a, uint32(c+aS<<(uint(d)%32))))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		bl = *(*int64)(unsafe.Add(a, uint32(c+aT<<(uint(d)%32))))
		P = bl + (j + G)
		e = 32
		Q = base.I64_rotl(D^P, e)
		R = J + Q
		f = 40
		S = base.I64_rotl(j^R, f)
		T = bk + (S + P)
		aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		bm = *(*int64)(unsafe.Add(a, uint32(c+aU<<(uint(d)%32))))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		bn = *(*int64)(unsafe.Add(a, uint32(c+aV<<(uint(d)%32))))
		U = bn + (C + n)
		V = base.I64_rotl(F^U, e)
		W = O + V
		X = base.I64_rotl(n^W, f)
		Y = bm + (X + U)
		g = 48
		Z = base.I64_rotl(Y^V, g)
		aa = Z + W
		h = 1
		ab = base.I64_rotl(aa^X, h)
		ac = bj + (T + ab)
		aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		bo = *(*int64)(unsafe.Add(a, uint32(c+aW<<(uint(d)%32))))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		bp = *(*int64)(unsafe.Add(a, uint32(c+aX<<(uint(d)%32))))
		ad = bp + (k + H)
		ae = base.I64_rotl(K^ad, e)
		af = L + ae
		ag = base.I64_rotl(k^af, f)
		ah = bo + (ag + ad)
		ai = base.I64_rotl(ah^ae, g)
		aj = base.I64_rotl(ac^ai, e)
		aY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		bq = *(*int64)(unsafe.Add(a, uint32(c+aY<<(uint(d)%32))))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		br = *(*int64)(unsafe.Add(a, uint32(c+aZ<<(uint(d)%32))))
		ak = br + (l + I)
		al = base.I64_rotl(E^ak, e)
		am = N + al
		an = base.I64_rotl(l^am, f)
		ao = bq + (an + ak)
		ap = base.I64_rotl(ao^al, g)
		aq = ap + am
		ar = aj + aq
		as = base.I64_rotl(ar^ab, f)
		o = bi + (as + ac)
		p = base.I64_rotl(o^aj, g)
		q = p + ar
		at = base.I64_rotl(q^as, h)
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		bs = *(*int64)(unsafe.Add(a, uint32(c+a0<<(uint(d)%32))))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		bt = *(*int64)(unsafe.Add(a, uint32(c+a1<<(uint(d)%32))))
		au = base.I64_rotl(Q^T, g)
		av = au + R
		aw = base.I64_rotl(av^S, h)
		ax = bt + (ah + aw)
		ay = base.I64_rotl(ap^ax, e)
		az = aa + ay
		aA = base.I64_rotl(az^aw, f)
		r = bs + (aA + ax)
		s = base.I64_rotl(r^ay, g)
		t = s + az
		aB = base.I64_rotl(t^aA, h)
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		bu = *(*int64)(unsafe.Add(a, uint32(c+a2<<(uint(d)%32))))
		a3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		bv = *(*int64)(unsafe.Add(a, uint32(c+a3<<(uint(d)%32))))
		aC = af + ai
		aD = base.I64_rotl(aC^ag, h)
		aE = bv + (ao + aD)
		aF = base.I64_rotl(Z^aE, e)
		aG = av + aF
		aH = base.I64_rotl(aG^aD, f)
		u = bu + (aH + aE)
		v = base.I64_rotl(u^aF, g)
		w = v + aG
		aI = base.I64_rotl(w^aH, h)
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		bw = *(*int64)(unsafe.Add(a, uint32(c+a4<<(uint(d)%32))))
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		bx = *(*int64)(unsafe.Add(a, uint32(c+a5<<(uint(d)%32))))
		aJ = base.I64_rotl(an^aq, h)
		aK = bx + (aJ + Y)
		aL = base.I64_rotl(au^aK, e)
		aM = aC + aL
		aN = base.I64_rotl(aM^aJ, f)
		x = bw + (aN + aK)
		y = base.I64_rotl(x^aL, g)
		z = y + aM
		aO = base.I64_rotl(z^aN, h)
		B = b - -64
		if B != 768 {
			b = B
			C = x
			j = aB
			k = aI
			l = aO
			n = at
			D = y
			E = s
			F = v
			G = o
			H = r
			I = u
			J = w
			K = p
			L = z
			N = q
			O = t
			continue
		}
		break
		break
	}
	by = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x ^ by ^ t
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u ^ bz ^ q
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r ^ bA ^ z
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o ^ bB ^ w
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at ^ bC ^ v
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aO ^ bD ^ s
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aI ^ bE ^ p
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aB ^ bF ^ y
	m.StepsLeft = i
	return
}
func Fn2201(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a1, q, n, aq, a2, a3, ar, f, a4, j, h, c, d, r, k int32
	var X, as, at, au, av, aw, ax, a5, ay, Y, az, aA, aB, aC, a6, a7 int32
	var w, i, x, aD, aE, y, aF, z, s, g, a8, Z, aa, a9, e, aG int32
	var aH, H, l, I, ba, J, ab, K, bb, L, ac, N, bc, aI, O, ad int32
	var P, bd, aJ, o, p, A, aK, be, Q, ae, bf, aL, aM, aN, aO, af int32
	var aP, ag, t, u, R, aQ, bg, aR, aS, ah, aT, ai, aj, bh, S, bi int32
	var ak, al, bj, aU, bk, bl, bm, aV, bn, bo, bp, bq, B, br, bs, v int32
	var bt, aW, bu, bv, C, aX, aY, aZ, T, bw, bx, by, bz, am, an, bA int32
	var U, bB, V, ao, D, E, F, G, ap, a0 int32
	W = 0
	a1 = m.G0
	q = a1 - 32
	m.G0 = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(aq-3) < uint32(n) {
		goto w
	}
	ar = l0 + 16
	m.StepsLeft = b - 1
	f = Fn5033(m, 4, n, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n << 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	h = 0
	c = W
	d = W
	r = W
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(n) {
		goto y
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(bj)
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(aU+1) < uint32(c) {
		goto z
	}
	if uint64(base.I64_extend_i32_u(n)<<2|1-base.I64_extend_i32_u(c)) < 4097 {
		goto A
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bp&64 != 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn5035(m, f, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bs & -513
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	ap = C
m:
	m.G0 = q + 32
	m.StepsLeft = b
	return ap
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	m.StepsLeft = b - 1
	Fn4525(m, 8498133, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[3]))
		ap = a3
		goto m
	}
b:
	m.StepsLeft = b
	return 0
c:
	h = D + 1
	c = E
	d = F
	r = G
	goto x
h:
	*(*uint8)(unsafe.Add(a, uint32(V+j))) = uint8(g)
	D = h
	E = V + 1
	F = ao
	G = z
	goto c
i:
	aZ = 0
	if base.B2i32(d == aZ)|base.B2i32(uint32(z) <= uint32(h)) == aZ {
		goto B
	}
	if d != 0 {
		goto C
	}
	am = 39
D:
	if e == 0 {
		goto E
	}
	an = e + j
	bA = int32(*(*int8)(unsafe.Add(a, uint32(an-1))))
	if 0 <= bA {
		U = e
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(am)
	U = e + 2
n:
	bB = 92
	*(*uint8)(unsafe.Add(a, uint32(U+j))) = uint8(bB)
	V = U + 1
	ao = d
	goto h
o:
	aX = g - 96
	if int32(1)<<(uint(aX)%32)&2013265921 != 0 {
		goto F
	}
	aY = 0
G:
	if base.B2i32(g == 10)|base.B2i32(uint32(g-91) < 4)|aY != 0 {
		goto i
	}
	if g != 255 {
		V = e
		ao = d
		goto h
	}
	goto i
y:
	if uint32(h) < uint32(r) {
		z = r
		goto j
	}
	k = h + ar
	X = n - h
	as = 0
	if k == as {
		i = as
		goto p
	}
	if X == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	au = base.I32_extend8_s(at)
	if 0 <= au {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	if av != 0 {
		goto I
	}
	aw = 62910020
	*(*int32)(unsafe.Add(a, _consts[23])) = aw
	ax = aw
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a5 == 0 {
		w = 1
		goto e
	}
	ay = at - 194
	if 50 < uint32(ay) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[24])))
	az = 6
	if base.B2i32(Y<<(uint(X*az-az)%32) < 0)&base.B2i32(uint32(X) <= 3) != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aB = int32(uint32(aA) >> 3)
	if 7 < uint32(aB-16|(aB+Y>>26)) {
		goto a
	}
	aC = aA - 128 | Y<<6
	if 0 <= aC {
		w = 2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 63 < uint32(a6-128) {
		goto a
	}
	if 0 <= aC<<6 {
		w = 3
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 63 < uint32(a7-128) {
		goto a
	}
	w = 4
e:
	i = w
p:
	if i < 0 {
		goto K
	}
	if uint32(i) < 2 {
		z = r
		goto j
	}
	x = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == x {
		goto q
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	if uint32(aD) < 48 {
		goto q
	}
	if base.B2i32(uint32(i) < 3)|base.B2i32(base.I32_extend8_s(aD) < 58) != 0 {
		x = x + 1
		goto L
	}
q:
	if uint32(x) < uint32(i) {
		goto M
	}
	aE = h + i
	y = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != i {
		goto O
	}
P:
	if uint32(y) < uint32(i) {
		z = aE
		goto j
	}
	if i != 0 {
		goto Q
	}
R:
	D = h + i - 1
	E = c + i
	F = d
	G = aE
	goto c
j:
	s = h + ar
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((g-48)&255) {
		e = c
		goto k
	}
	if d != 0 {
		goto S
	}
	Z = 39
T:
	if c == 0 {
		goto U
	}
	aa = c + j
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(aa-1))))
	if 0 <= a9 {
		e = c
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(Z)
	e = c + 2
k:
	aG = g - 34
	if 29 < uint32(aG) {
		goto o
	}
	aH = int32(1) << (uint(aG) % 32)
	if aH&905970134 != 0 {
		goto i
	}
	if aH&33 == 0 {
		goto o
	}
	if d == 0 {
		goto V
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aT != g {
		ai = aT
		goto r
	}
	ak = e
	al = 0
s:
	V = ak
	ao = al
	goto h
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	w = -1
	goto e
H:
	i = base.B2i32(au != 0)
	goto p
I:
	ax = av
	goto J
K:
	D = h
	E = c
	F = d
	G = r
	goto c
M:
	D = h
	E = c
	F = d
	G = r
	goto c
O:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
	if base.B2i32(aF < 0)|base.B2i32(uint32((aF-48)&255) < 10) != 0 {
		y = y + 1
		goto N
	}
	goto P
Q:
	base.MemoryCopy(m, c+j, k, i)
	goto R
S:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = a8
	goto T
U:
	e = 0
	goto k
r:
	if e == 0 {
		goto W
	}
	aj = e + j
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aj-1))))
	if 0 <= bh {
		S = e
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(ai)
	S = e + 2
t:
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(S+j))) = uint8(bi)
	ak = S + 1
	al = d
	goto s
X:
	ai = 39
	goto r
V:
	H = s + 1
	l = n + (h ^ -1)
	I = 0
	if base.B2i32(H&3 == I)|base.B2i32(l == I) == I {
		goto Y
	}
	o = H
	p = l
	A = base.B2i32(l != I)
f:
	if A == 0 {
		goto u
	}
	aK = g & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(aK == be)|base.B2i32(uint32(p) < 4) == 0 {
		goto Z
	}
	aP = o
	ag = p
aa:
	if ag == 0 {
		goto u
	}
	t = aP
	u = ag
d:
	R = t
	aQ = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if g&255 == bg {
		goto ac
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		R = R + aR
		aQ = aS
		goto ab
	}
u:
	ah = 0
ad:
	if ah == 0 {
		goto X
	}
	ak = e
	al = ah
	goto s
Y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ba == g&255 {
		goto ae
	}
	J = l - 1
	ab = 0
	K = s + 2
	if base.B2i32(K&3 == ab)|base.B2i32(J == ab) != 0 {
		o = K
		p = J
		A = base.B2i32(J != ab)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb == g&255 {
		t = K
		u = J
		goto d
	}
	L = l - 2
	ac = 0
	a0 = 3
	N = s + a0
	if base.B2i32(N&a0 == ac)|base.B2i32(L == ac) != 0 {
		o = N
		p = L
		A = base.B2i32(L != ac)
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bc == g&255 {
		t = N
		u = L
		goto d
	}
	aI = 3
	O = l - aI
	ad = 0
	P = s + 4
	if base.B2i32(P&aI == ad)|base.B2i32(O == ad) != 0 {
		o = P
		p = O
		A = base.B2i32(O != ad)
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bd == g&255 {
		t = P
		u = O
		goto d
	}
	aJ = l - 4
	o = s + 5
	p = aJ
	A = base.B2i32(aJ != 0)
	goto f
ae:
	t = H
	u = l
	goto d
Z:
	Q = o
	ae = p
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	aL = bf ^ aK*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		t = Q
		u = ae
		goto d
	}
	aN = 4
	aO = Q + aN
	af = ae - aN
	if 3 < uint32(af) {
		Q = aO
		ae = af
		goto af
	}
	aP = aO
	ag = af
	goto aa
ac:
	ah = R
	goto ad
W:
	S = 0
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU
	m.StepsLeft = b - 1
	Fn4525(m, 8498077, q+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bl&64 != 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bm - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
v:
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = bo
	goto m
A:
	C = f
	goto g
l:
	m.StepsLeft = b - 1
	v = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aW = c + 1
	if aW != 0 {
		goto ag
	}
ah:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bu&64 != 0 {
		C = v
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bv - 1
	C = v
	goto g
ag:
	base.MemoryCopy(m, v+16, j, aW)
	goto ah
F:
	aY = base.B2i32(uint32(aX) <= 30)
	goto G
B:
	T = e + j
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(g)
	bx = 92
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(by)
	D = h
	E = e + 4
	F = d
	G = z
	goto c
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = bz
	goto D
E:
	U = 0
	goto n
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, V, k, g, W, s, t, u, X, Y, Z, p, v int32
	var l, aa, w, x, ab, ac, ad, ae, af, y, ag, ah, z, ai, aj, ak int32
	var q, A, B, al, am, C, an, ao, f, d, ap, r, aq, ar, D, n int32
	var E, as, i, at, F, au, av, aw, ax, ay, G, az, H, aA, aB, aC int32
	var aD, I, J, aE, aF, aG, aH, aI, K, aJ, L, aK, aL, aM, aN, aO int32
	var N, O, aP, aQ, aR, aS, aT, P, aU, aV, Q, R, aW, aX, aY, aZ int32
	var a0, a1, a2, S, a3, a4, T, a5, U, a6, a7, a8, a9, ba, h int32
	if l0 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	c = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	switch j + (e ^ -1) {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = a5
d:
	if h != 0 {
		c = h
		goto p
	}
c:
	m.StepsLeft = b
	return 1
f:
	if l2 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U == a6 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, l3, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = f
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	goto t
u:
	if f != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if a2 != 0 {
		goto w
	}
	S = 0
	if base.B2i32(l2 == S)|base.B2i32(e == j) == S {
		goto x
	}
h:
	T = 8814851
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto y
	}
	if f != 0 {
		goto z
	}
	P = 0
	if base.B2i32(l2 == P)|base.B2i32(e == j) == P {
		goto A
	}
B:
	Q = 8814851
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
C:
	if l2 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, l3, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = f
	goto d
D:
	if d == 0 {
		goto u
	}
	goto e
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if an != 46 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ao != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == 0 {
		goto D
	}
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap-r != 2 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq != 46 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ar != 46 {
		goto e
	}
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 46 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(g == 0)|base.B2i32(c != W) != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == t {
		goto E
	}
F:
	if l1 == 0 {
		goto k
	}
	l = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(l) {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 58 {
		l = l + 1
		goto G
	}
	goto b
H:
	y = 0
	if base.B2i32(l2 == y)|base.B2i32(e == j) == y {
		goto I
	}
J:
	if k == 0 {
		goto K
	}
	C = 8814851
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
M:
	if l2 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == ab {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, l3, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto d
j:
	if g == 0 {
		goto H
	}
	goto k
E:
	if l0 == 0 {
		goto N
	}
	u = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		p = u
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		p = u
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(Z != 0)
m:
	v = p
O:
	if v == 0 {
		goto b
	}
	goto F
N:
	v = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	goto M
a:
	m.StepsLeft = b
	return 0
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
K:
	if l0 == 0 {
		goto P
	}
	z = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		q = z
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		q = z
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(ak != 0)
n:
	A = q
Q:
	if A != 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
P:
	A = 0
	goto Q
R:
	B = 8814851
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	I = 8814851
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
U:
	if l2 != 0 {
		goto V
	}
	L = c
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, l3, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = f
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	goto U
T:
	if l2 != 0 {
		goto Y
	}
	H = c
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, H)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
Y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != au {
		goto ab
	}
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == az {
		goto aa
	}
	H = G
	goto Z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, l3, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto ac
V:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != aE {
		goto ad
	}
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == aJ {
		goto X
	}
	L = K
	goto W
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32))(m, l3, J)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto ae
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = N
	if l2 == N {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l3, O)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
A:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto f
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ad, u, ae, g, d, af, A, B, f, ag, ah, C, ai, aj, ak int32
	var al, p, am, an, i, ao, J, K, ap, aq, D, L, ar, N, as, at int32
	var v, O, P, q, j, au, w, c, r, x, E, av, s, h, aw, ax int32
	var F, Q, n, ay, az, o, aA, aB, k, aC, R, aD, S, T, aE, aF int32
	var G, U, t, aG, aH, l, aI, V, W, X, aJ, aK, y, aL, H, Y int32
	var Z, aM, aa, I, e int32
	var ab, aN, ac int64
	z = 0
	ad = m.G0
	u = ad - 144
	m.G0 = u
	if l1 == z {
		goto q
	}
	if l1 != -1 {
		goto r
	}
	g = 0
s:
	if uint32(g-1) <= 32766 {
		goto t
	}
	N = 8192
	m.StepsLeft = b - 1
	as = Fn3184(m, l0, u)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		q = N
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if ab <= 0 {
		q = N
		goto c
	}
	aN = int64(*(*int32)(unsafe.Add(a, uint32(l0)+104)))
	ac = ab - aN
	if ac <= 0 {
		goto u
	}
	v = base.I32_wrap_i64(ac) - -8192
v:
	if uint32(g) < uint32(v) {
		goto w
	}
	O = v
x:
	if l1 != -1 {
		goto y
	}
	P = v
z:
	q = P
c:
	m.StepsLeft = b - 1
	j = Fn5042(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 22
	w = j + 16
	c = j
	r = z
	x = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn3177(m, l0, w, x-r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < E {
		goto A
	}
	h = r
B:
	if h == 0 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn5035(m, c, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aH & -513
	y = t
g:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h)+16)) = uint8(aL)
	e = y
b:
	m.G0 = u + 144
	m.StepsLeft = b
	return e
q:
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	e = ae
	goto b
d:
	e = 0
	goto b
r:
	g = l1
	goto s
t:
	m.StepsLeft = b - 1
	d = Fn5042(m, g&32760+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	A = d + 16
	B = A
	f = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn3179(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn3177(m, l0, B, g-f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C <= 0 {
		goto i
	}
	B = B + C
	f = f + C
	goto D
a:
	m.StepsLeft = b
	return 0
E:
	D = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		e = D
		goto b
	}
	if L&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = D
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(aj)
	if uint32(int32(uint32(g)>>1)) <= uint32(f) {
		goto G
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	p = Fn5035(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an & -513
	e = p
	goto b
H:
	if f == 0 {
		goto E
	}
	goto h
i:
	goto H
G:
	e = d
	goto b
j:
	m.StepsLeft = b - 1
	i = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 22
	J = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = f + J
	if K != 0 {
		goto I
	}
J:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		e = i
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	e = i
	goto b
I:
	base.MemoryCopy(m, i+16, A, K)
	goto J
F:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	e = D
	goto b
u:
	v = 8192
	goto v
w:
	O = l1
	goto x
y:
	P = O
	goto z
k:
	w = I + s + 16
	c = I
	r = s
	x = n
	goto e
l:
	I = k
	goto k
m:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto b
n:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Z
	goto b
C:
	H = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		e = H
		goto b
	}
	if Y&128 != 0 {
		aa = H
		goto m
	}
	Z = H
	goto n
f:
	m.StepsLeft = b - 1
	l = Fn5030(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 22
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	W = h + V
	if W != 0 {
		goto K
	}
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		y = l
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK - 1
	y = l
	goto g
M:
	w = w + E
	r = s
	goto e
N:
	F = x - -8192
	if uint32(g) < uint32(F) {
		goto O
	}
	Q = F
P:
	if l1 != -1 {
		goto Q
	}
	n = F
R:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	o = Fn5047(m, c, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aB & -513
	I = o
	goto k
A:
	s = r + E
	if uint32(s+2048) < uint32(x) {
		goto M
	}
	if s != g {
		goto N
	}
	h = g
	goto B
O:
	Q = l1
	goto P
Q:
	n = Q
	goto R
p:
	G = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		e = G
		goto b
	}
	if U&128 == 0 {
		Z = G
		goto n
	}
	aa = G
	goto m
o:
	m.StepsLeft = b - 1
	k = Fn5042(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 22
	R = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = aD + R
	if S != 0 {
		goto S
	}
T:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF - 1
	goto l
S:
	T = 16
	base.MemoryCopy(m, k+T, c+T, S)
	goto T
K:
	X = 16
	base.MemoryCopy(m, l+X, c+X, W)
	goto L
}
func Fn3336(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, V, W, l, n, A, B, t, C, c, i, u, v, e, f, w int32
	var D, X, Y, E, F, Z, o, g, h, x, p, G, H, I, j, J int32
	var aa, K, ab, L, ac, ad, N, ae, k, af, O, ag, ah, ai, aj, ak int32
	var al, q, P, r, am, Q, an, ao, ap, s, aq, ar, R, as, at, au int32
	var av, aw, ax, d, y, ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, T, U int32
	_, _, _, _, _ = ax, aC, aE, aI, aK
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	l = W + l1*28
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if uint32(n-68) < 2 {
		goto f
	}
	A = n - 112
	if int32(1)<<(uint(A)%32)&65603 != 0 {
		goto v
	}
	B = 0
w:
	if B != 0 {
		goto f
	}
	switch n - 59 {
	case 0, 2:
		goto f
	case 1:
		t = l
		goto p
	default:
	}
	if n != 209 {
		t = l
		goto p
	}
f:
	t = l - 28
p:
	C = t
	c = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	u = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + 24
	e = u
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch f - 106 {
	case 0, 10, 11, 14:
		goto g
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		goto c
	case 6, 7, 12, 22:
		goto h
	case 13:
		goto i
	case 23, 24, 25:
		goto d
	default:
	}
	w = f - 50
	if uint32(w) <= 19 {
		goto A
	}
B:
	switch f - 199 {
	case 0:
		goto i
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
	}
	if f == 165 {
		goto i
	}
	if f == 185 {
		goto g
	}
	switch f - 209 {
	case 0:
		goto h
	default:
	case 3:
		goto d
	}
c:
	F = 28
	v = v - F
	e = e - F
	goto z
o:
	m.StepsLeft = b
	return
v:
	B = base.B2i32(uint32(A) <= 16)
	goto w
q:
	i = U + i
	u = e - 28
	goto y
d:
	U = 1
	goto q
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z != 0 {
		goto D
	}
	G = e
E:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if I != 0 {
		goto F
	}
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ae&32 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	O = af - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ah&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4681(m, k)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aj&8 != 0 {
		goto I
	}
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if P&4194304 != 0 {
		goto K
	}
	if P&262144 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aq&64 != 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	R = ar - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4473(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aw&4 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		C = G
		c = T
		goto x
	}
	goto o
l:
	goto C
i:
	if i == 0 {
		goto l
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto l
g:
	if i != 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if X == 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	E = Y
	goto s
h:
	if i != 0 {
		U = -1
		goto q
	}
	E = 0
	goto s
A:
	D = int32(1) << (uint(w) % 32)
	if D&229377 != 0 {
		goto g
	}
	if D&788992 != 0 {
		goto h
	}
	if w == 10 {
		goto d
	}
	goto B
D:
	o = v
	g = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = h - 59
	if uint32(x) <= 10 {
		goto N
	}
O:
	switch h - 128 {
	case 0:
		goto b
	case 1, 2, 3:
		goto m
	default:
	}
	if uint32(h-112) < 2 {
		goto b
	}
	switch h - 209 {
	case 0:
		goto b
	case 1, 2:
		p = g
		goto n
	case 3:
		goto m
	default:
	}
	if h == 118 {
		goto b
	}
	if h != 202 {
		p = g
		goto n
	}
m:
	p = g + 1
n:
	o = o - 28
	g = p
	goto M
P:
	G = o - 52
	goto E
b:
	if g == 0 {
		goto P
	}
	p = g - 1
	goto n
N:
	if int32(1)<<(uint(x)%32)&1541 != 0 {
		goto b
	}
	if x == 1 {
		goto m
	}
	goto O
F:
	j = H + 48
	J = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aa == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ab - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4697(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	N = J - 1
	if N != 0 {
		j = j + 16
		J = N
		goto Q
	}
	goto G
a:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn4420(m, k)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3338(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto J
K:
	r = q - 48
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = am - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q-44)))
	if ao&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4681(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
R:
	m.StepsLeft = b - 1
	Fn4420(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
L:
	ax = 46101800
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[25])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = az
	*(*int32)(unsafe.Add(a, _consts[26])) = y
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aA - d
	if S == 16384 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(aG) {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	if S == aH {
		aI = 46102908
		aJ = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
		*(*int32)(unsafe.Add(a, _consts[30])) = d
		aK = 46102912
		aL = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, _consts[28])) = aL + 1
		goto k
	}
u:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
S:
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	if 31 < uint32(aB) {
		goto u
	}
	aC = 46102916
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	aE = 46102920
	aF = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aF + 1
	goto k
}
func Fn3510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, o, p, O, P, i, g, Q, y, R, t, S, T, U, c, V int32
	var W, X, z, Y, Z, aa, A, ab, ac, ad, ae, af, ag, j, B, ah int32
	var ai, aj, ak, al, am, an, ao, d, ap, aq, C, ar, as, at, D, au int32
	var av, aw, ax, ay, u, v, az, aA, E, aB, F, aC, aD, k, q, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, aN, aO, aP, r, w, l int32
	var aQ, aR, n, aS, aT, h, aU, aV, I, J, aW, aX, s, K, aY, aZ int32
	var x, a0, a1, a2, a3, L, a4, e, f int32
	N = m.G0
	o = N - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != 1 {
		goto f
	}
	c = p
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 4 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + z
	m.StepsLeft = b - 1
	Y = Fn4402(m, l1, z, l4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[33]))
	if ae == 0 {
		j = Y
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ag
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn5030(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	y = g + 16
	if i != 0 {
		goto n
	}
o:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
	goto k
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, y, p+16, i)
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - 1
	goto q
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0-B {
		goto r
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ak != 6 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = aC
	q = aD
d:
	switch q {
	case 0:
		goto t
	case 1:
		goto h
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8453421, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	if aN == 0 {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aP
	f = 0
	goto c
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = W
	goto g
m:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ad
	f = 1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8787898, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aj
	f = 1
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	d = Fn4720(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		k = u
		q = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		k = u
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = u
	q = v
	goto d
v:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	Fn3321(m, an, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aw
	f = 1
	goto c
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ay
	f = 0
	goto c
h:
	r = j>>31&B + j
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(r) {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0 & -513
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a1+r+16))) = uint8(k)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = l4 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	e = L
	f = 6
	goto c
t:
	G = 0
	m.StepsLeft = b - 1
	Fn4521(m, G, 8453479, G)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aG
	f = 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aM
	f = 1
	goto c
z:
	l = r + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aQ&64 != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn5035(m, c, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT & -513
	s = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	K = r - w
	if K != 0 {
		goto B
	}
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+l+16))) = uint8(aZ)
	goto A
i:
	m.StepsLeft = b - 1
	h = Fn5030(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aV + 1
	if I != 0 {
		goto D
	}
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		s = h
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX - 1
	s = h
	goto j
D:
	J = 16
	base.MemoryCopy(m, h+J, c+J, I)
	goto E
B:
	base.MemoryFill(m, s+w+16, int32(32), K)
	goto C
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, C, D, ag, k, n, E, F, G, H, c, I, J int32
	var g, ah, ai, aj, ak, al, q, am, K, an, L, ao, ap, aq, N, ar int32
	var as, at, au, av, r, aw, O, ax, P, ay, az, Q, aA, aB, aC, aD int32
	var s, aE, R, aF, S, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, T int32
	var aP, aQ, d, i, aR, U, aS, aT, aU, aV, t, aW, e, aX, aY, u int32
	var aZ, a0, v, a1, a2, a3, a4, a5, V, a6, w, a7, l, a8, o, a9 int32
	var x, ba, bb, y, W, bc, j, bd, X, be, bf, bg, bh, z, bi, Y int32
	var bj, Z, bk, bl, bm, bn, bo, A, bp, aa, bq, ab, br, bs, bt, B int32
	var bu, ac, bv, ad, bw, bx, by int32
	var bz int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto n
	}
	k = p
	n = C
o:
	E = n & 255
	if E == 7 {
		goto p
	}
	if E == 10 {
		goto q
	}
	c = k
	I = n
r:
	J = I & 255
	switch J - 6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if uint32(J) <= 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3511(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bj - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4697(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4697(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bu == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4697(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
n:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	n = ag
	goto o
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn4584(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = U
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3516(m, t, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto w
	}
	w = e
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
j:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	o = l
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if W&65280 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
p:
	d = k
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3510(m, c, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4697(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3509(m, g, l0+ai, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4697(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4420(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	if n&255 != 10 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn3318(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4697(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	t = i
	goto i
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto A
	}
	V = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = V
		goto j
	}
	w = V
	goto x
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3324(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto y
z:
	m.StepsLeft = b - 1
	Fn4697(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f, ag, p, B, C, ah, k, n, D, E, F, G, c, H, I int32
	var g, ai, aj, J, ak, al, K, am, an, ao, q, ap, L, aq, N, ar int32
	var as, at, O, au, av, aw, ax, ay, r, az, P, aA, Q, aB, aC, R int32
	var aD, aE, aF, S, aG, aH, aI, s, aJ, T, aK, U, aL, aM, aN, aO int32
	var h, aP, aQ, aR, aS, aT, V, aU, aV, W, aW, aX, d, i, aY, X int32
	var aZ, a0, a1, a2, t, a3, e, a4, a5, u, a6, a7, v, a8, a9, ba int32
	var bb, bc, Y, bd, w, be, l, bf, o, bg, x, bh, bi, y, Z, bj int32
	var j, bk, aa, bl, bm, bn, bo, z, bp, ab, bq, ac, br, bs, bt, bu int32
	var bv, A, bw, ad, bx, ae, by, bz, bA int32
	var bB int64
	af = m.G0
	f = af - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ag
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3511(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3321(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bp == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4697(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
f:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+8)) = 1
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bw == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4697(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ah
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aY) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	X = Fn4584(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 != 0 {
		t = X
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a2
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3516(m, t, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a6 == 0 {
		l = e
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7 == 10 {
		goto v
	}
	w = e
w:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	l = w
i:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	o = l
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bi
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Z&65280 == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3510(m, c, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aA - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4697(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 46101488
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3509(m, g, K, l0+am, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ap == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4697(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4420(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	K = J
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn3318(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S)+8)))
	if aG == 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4697(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	h = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aQ != 2 {
		d = c
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
	m.StepsLeft = b - 1
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn3321(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a8 != 0 {
		goto D
	}
	Y = v + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bd == 0 {
		l = Y
		goto i
	}
	w = Y
	goto w
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn3324(m, e, u, 2, int32(uint32(ba)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn4697(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, c, ay, v, R, S, az, p, T, U, aA, V, e, W, aB int32
	var aC, q, aD, r, aE, aF, j, aG, w, aH, aI, d, x, aJ, aK, aL int32
	var aM, k, X, aN, aO, Y, Z, aP, y, z, aa, aQ, ab, A, ac, s int32
	var t, aR, ad, aS, aT, ae, B, af, C, D, ag, aU, aV, aW, ah, aX int32
	var aY, aZ, a0, a1, E, a2, a3, F, ai, a4, G, a5, aj, a6, a7, a8 int32
	var ak, H, I, a9, ba, bb, g, bc, bd, J, be, bf, bg, bh, bi, al int32
	var bj, K, bk, h, L, bl, am, bm, o, bn, N, bo, bp, O, an, bq int32
	var l, br, bs, bt, bu, bv, bw, bx, by, i, bz, ao, ap, aq, ar, bA int32
	var P, as, bB, u, bC, at, bD, n, bE, au, bF, bG, bH, bI, Q, bJ int32
	var av, bK, aw, bL, bM, bN int32
	var bO int64
	_, _ = aL, aZ
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ay
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R == 12 {
		goto q
	}
	p = v
	T = R
r:
	switch T&255 - 8 {
	case 0:
		V = p
		goto e
	default:
	case 2:
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3539(m, p, a7, l1, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	i = 46101488
f:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ao = 0
	if base.B2i32(bz == ao)|base.B2i32(i == ao) != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ap&65280 == 0 {
		u = i
		goto g
	}
	if ap&255 == 10 {
		goto v
	}
	P = i
w:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
	u = P
g:
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bC
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(at))) = bO
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	au = bE - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bG&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, n)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bJ == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bK - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4697(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bN + 56
c:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bs, c, bt+bu)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = bx
	goto f
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto y
	}
	K = g
z:
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if am&65280 == 0 {
		o = h
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	o = h
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + bp
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if an&65280 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
	goto b
l:
	I = ak + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if H == 0 {
		g = I
		goto i
	}
	m.StepsLeft = b - 1
	ba = Fn3540(m, H, I, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = ba
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aB + aC
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != aD {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto A
	}
	if r < 0 {
		goto B
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a5&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a6
	H = aj
	goto l
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aA != 8 {
		goto t
	}
	V = U + 8
	goto e
q:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	p = S
	T = az
	goto r
A:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = r
	H = aE
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aG) {
		goto E
	}
	d = e
	x = W
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aJ != 0 {
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aK&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aL = Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto G
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+204))
	if aU != 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aV&128 == 0 {
		l = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aW != 0 {
		goto I
	}
J:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aZ = Fn4590(m, aY, j, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a3
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	goto b
E:
	m.StepsLeft = b - 1
	w = Fn4429(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if w == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aI
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(X) {
		goto K
	}
	y = k
L:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z+(aa|aQ)<<2)))
	if ab == -1 {
		goto n
	}
	A = ab + z
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac == j {
		C = A
		goto o
	}
	s = A
	t = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aR != aa) != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != aS {
		goto p
	}
	m.StepsLeft = b - 1
	aT = Fn23700(m, t+16, j+16, ad)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		C = s
		goto o
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae == -1 {
		goto n
	}
	B = ae + z
	af = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if af != j {
		s = B
		t = af
		goto M
	}
	C = B
o:
	D = C
N:
	if D != 0 {
		g = D
		goto i
	}
	goto H
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aN&64 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X - 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aO
P:
	m.StepsLeft = b - 1
	Z = Fn4584(m, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	y = Z
	goto L
O:
	Y = k
	goto P
n:
	D = 0
	goto N
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
	goto J
C:
	aj = G
	goto D
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if be != 0 {
		goto Q
	}
	al = J + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bj == 0 {
		h = al
		goto j
	}
	K = al
	goto z
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn3324(m, g, c, 1, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto k
v:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = aq + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if bA == 0 {
		u = ar
		goto g
	}
	P = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn4697(m, n)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, k, af, l, ag, ah, f, e, p, ai, v, aj, ak, w, al, am int32
	var x, q, an, y, ao, z, A, ap, B, aq, C, h, ar, as, D, at int32
	var E, F, au, G, H, i, av, I, r, aw, J, ax, K, ay, az, L int32
	var aA, n, aB, aC, aD, aE, c, N, aF, aG, aH, o, aI, aJ, d, O int32
	var aK, P, aL, Q, aM, aN, R, S, aO, T, aP, U, aQ, aR, V, W int32
	var j, aS, X, s, aT, Y, aU, aV, aW, Z, aX, aY, aa, aZ, a0, a1 int32
	var ab, t, a2, a3, u, a4, ac, a5, ad, a6, a7, a8, a9, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ag != 6 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = A & ap & 512
	if A&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 1 {
		goto e
	}
	C = p + q
	m.StepsLeft = b - 1
	h = Fn5035(m, e, 1, C, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = as & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = at + 1
	if E != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D | B
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	aD = Fn4723(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 6 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		d = o
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	d = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == 0 {
		goto s
	}
	W = S + O
	m.StepsLeft = b - 1
	j = Fn5030(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	X = j + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto t
	}
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aT + 1
	if Y != 0 {
		goto v
	}
w:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aU&aV&512 | 22
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto c
	}
	t = d
j:
	m.StepsLeft = b - 1
	Fn4982(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a4 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4697(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
	w = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		g = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = l1
		goto b
	}
	goto f
x:
	w = 6
	goto y
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + an
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao&64 != 0 {
		goto z
	}
	z = 262
A:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	g = l1
	goto b
z:
	z = 6
	goto A
e:
	H = p + q
	m.StepsLeft = b - 1
	i = Fn5030(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	I = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = aw + 1
	if J != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B | 22
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		g = l1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	L = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		goto f
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	F = 16
	base.MemoryCopy(m, p+h+F, f+F, E)
	goto o
B:
	base.MemoryCopy(m, I, e+16, r)
	goto C
D:
	base.MemoryCopy(m, I+r, f+16, J)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		c = n
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
	c = n
	goto g
q:
	if N == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aG = Fn4723(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto h
F:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto G
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL&64 != 0 {
		goto H
	}
	Q = 262
I:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		t = c
		goto j
	}
	goto c
H:
	Q = 6
	goto I
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aO
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP&64 != 0 {
		goto J
	}
	U = 262
K:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		t = d
		goto j
	}
	goto c
J:
	U = 6
	goto K
t:
	base.MemoryCopy(m, X, c+16, s)
	goto u
v:
	base.MemoryCopy(m, X+s, d+16, Y)
	goto w
}
func Fn3716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, l, e, aP, c, B, aQ, f, C, aR, aS, n, aT, aU, D, aV int32
	var X, aW, aX, aY, aZ, a0, a1, Y, Z, a2, aa, a3, a4, a5, a6, E int32
	var a7, a8, F, a9, ba, G, ab, o, ac, H, bb, d, I, ad, ae, af int32
	var J, ag, bc, j, bd, be, bf, bg, bh, bi, q, bj, bk, ah, bl, ai int32
	var aj, bm, ak, bn, g, bo, r, bp, al, am, K, L, an, ao, bq, br int32
	var ap, s, aq, t, ar, u, bs, bt, as, bu, at, au, bv, av, bw, h int32
	var bx, v, by, aw, ax, N, O, ay, az, bz, bA, aA, w, aB, x, aC int32
	var P, p, bB, bC, bD, bE, k, Q, bF, bG, R, bH, bI, bJ, S, i int32
	var bK, y, bL, aD, aE, T, U, aF, aG, bM, bN, aH, z, aI, A, aJ int32
	var bO, V, bP, aK, aL, bQ, W, bR, bS, bT, bU, bV, bW, bX, bY, aM int32
	var bZ, aN int32
	var b0, b1 int64
	aO = m.G0
	l = aO - 16
	m.G0 = l
	e = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = l0 + aP
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B) <= uint32(aQ) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&255 == 11 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if C&65280 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
a:
	aM = e + 28
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if bZ == 64 {
		e = aM
		goto t
	}
	aN = aM
v:
	m.G0 = l + 16
	m.StepsLeft = b
	return aN
l:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = bY
	goto v
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if a9&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ba = *(*int32)(unsafe.Add(a, uint32(F)+28))
	G = ba + B*20
	ab = G - 12
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o&33554431 == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 10 {
		goto w
	}
	d = c
	I = 0
	ad = ac
x:
	ae = ad & 255
	if int32(uint32(o)>>(uint(ae)%32))&1 != 0 {
		goto a
	}
	if base.B2i32(o&29360128 == 0)|base.B2i32(ae != 8) != 0 {
		goto d
	}
	af = G - 16
	if o&4194304 != 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bs&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	av = Fn3267(m, u, 388)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if av == 0 {
		goto d
	}
	h = av
m:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if v == h {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if by&1 != 0 {
		goto A
	}
	aA = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = base.B2i32(w == h)
	if w == h {
		x = aB
		goto f
	}
	if w != 0 {
		aA = w
		goto B
	}
	x = aB
f:
	aC = x
C:
	if aC != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(ab)))
	if P&4096 != 0 {
		goto D
	}
E:
	if P&32768 == 0 {
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bD != 8 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, _consts[35]))
	k = bE
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bF == 8 {
		goto G
	}
	if Q != 0 {
		S = Q
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R != 0 {
		goto H
	}
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bJ
	goto F
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aT != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if X&65280 != 0 {
		goto K
	}
L:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	a0 = Fn3251(m, c, aZ, l+15)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a0 != 0 {
		goto M
	}
	if Y != 0 {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if a5&1 != 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(n))) = b1
	goto c
J:
	b0 = *(*int64)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = b0
	goto c
K:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW + 1
	goto L
b:
	m.StepsLeft = b
	return 0
M:
	if Y == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto l
w:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	d = H + 8
	I = H
	ad = bb
	goto x
h:
	m.StepsLeft = b - 1
	Fn3278(m, F, G-20, B, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto l
N:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	m.StepsLeft = b - 1
	bV = Fn3292(m, J, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		goto a
	}
	goto h
y:
	J = *(*int32)(unsafe.Add(a, uint32(af)))
	if o&524288 != 0 {
		goto N
	}
	ag = J + 4
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	j = ag
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag+bc<<3) <= uint32(j) {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if bd&8 != 0 {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ak = Fn3267(m, q, 388)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if ak == 0 {
		goto i
	}
	g = ak
p:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if r == g {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bp&1 != 0 {
		goto R
	}
	ap = r
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == g)
	if s == g {
		t = aq
		goto j
	}
	if s != 0 {
		ap = s
		goto S
	}
	t = aq
j:
	ar = t
T:
	if ar != 0 {
		goto a
	}
i:
	j = j + 8
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	m.StepsLeft = b - 1
	bh = Fn3292(m, be, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
	goto i
Q:
	bk = *(*int32)(unsafe.Add(a, _consts[36]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ah-1)>>2)) < uint32(bk) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	aj = Fn3260(m, q, 0, 128)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if aj != 0 {
		g = aj
		goto p
	}
	goto i
U:
	bl = *(*int32)(unsafe.Add(a, _consts[37]))
	ai = *(*int32)(unsafe.Add(a, uint32(bl+ah)))
	if ai != 0 {
		g = ai
		goto p
	}
	goto V
R:
	al = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if al == 0 {
		goto W
	}
	am = al + 1
	K = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = am - 1
	an = 0
	ao = base.B2i32(L != an)
	if L == an {
		t = ao
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+288))
	br = *(*int32)(unsafe.Add(a, uint32(bq+K)))
	if br != g {
		am = L
		K = K + 4
		goto X
	}
	t = ao
	goto j
W:
	ar = 0
	goto T
z:
	bt = *(*int32)(unsafe.Add(a, _consts[36]))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(as-1)>>2)) < uint32(bt) {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	au = Fn3260(m, u, 0, 128)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if au != 0 {
		h = au
		goto m
	}
	goto d
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[37]))
	at = *(*int32)(unsafe.Add(a, uint32(bu+as)))
	if at != 0 {
		h = at
		goto m
	}
	goto Z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aw == 0 {
		goto aa
	}
	ax = aw + 1
	N = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ax - 1
	ay = 0
	az = base.B2i32(O != ay)
	if O == ay {
		x = az
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+N)))
	if bA != h {
		ax = O
		N = N + 4
		goto ab
	}
	x = az
	goto f
aa:
	aC = 0
	goto C
D:
	p = 0
	m.StepsLeft = b - 1
	bB = Fn790(m, d, p, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 0 {
		goto a
	}
	goto E
e:
	if I != 0 {
		goto ac
	}
q:
	V = 0
	bP = *(*int32)(unsafe.Add(a, _consts[35]))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	if aK == V {
		W = V
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		W = V
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	W = int32(uint32(bQ) >> 31)
r:
	m.StepsLeft = b - 1
	bR = Fn3280(m, P, d, W, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		goto a
	}
	goto h
s:
	if i == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if y == i {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bL&1 != 0 {
		goto ad
	}
	aH = y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(z == i)
	if z == i {
		A = aI
		goto k
	}
	if z != 0 {
		aH = z
		goto ae
	}
	A = aI
k:
	aJ = A
af:
	if aJ != 0 {
		goto a
	}
	goto e
n:
	i = 0
	goto s
ag:
	i = S
	goto s
g:
	goto ag
G:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = bG
	goto g
H:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bH != 1 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bI != 0 {
		S = 0
		goto g
	}
	goto I
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aD == 0 {
		goto ah
	}
	aE = aD + 1
	T = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = aE - 1
	aF = 0
	aG = base.B2i32(U != aF)
	if U == aF {
		A = aG
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)+288))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+T)))
	if bN != i {
		aE = U
		T = T + 4
		goto ai
	}
	A = aG
	goto k
ah:
	aJ = 0
	goto af
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bO != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn3775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, I, J, s, K, c, L, N, O, P, Q, R, S, T, U int32
	var V, W, h, X, Y, Z, aa, i, j, ab, ac, k, t, ad, ae, af int32
	var ag, ah, ai, u, aj, ak, al, v, am, w, an, ao, ap, x, l, aq int32
	var n, ar, as, d, y, at, au, av, aw, z, ax, ay, az, A, aA, g int32
	var aB, B, f, aC, aD, C, D, aE, aF, aG, aH, aI, e, o, aJ, aK int32
	var aL, E, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, p, a2, F, G, a3, a4, a5, a6, H int32
	_, _, _, _, _ = aI, aN, aP, aT, aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + q
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3321(m, q, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 46101488
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3771(m, s, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[33]))
	if N != 0 {
		goto l
	}
	switch c + 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if W != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if X != 62 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if Y != 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	if Z != 1727 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + ac
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if t&65280 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
f:
	m.StepsLeft = b - 1
	Fn176(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a5 + 28
j:
	s = r
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return H
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = a6
	goto g
l:
	if uint32(c-1) <= 4294967293 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	goto d
o:
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 2
	goto b
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	goto b
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 0 {
		goto q
	}
	u = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = al + 3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = am & 776
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao != 1 {
		goto s
	}
	x = v
t:
	l = x << 4
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(aq-n) < uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = n + l
	d = n
	y = w | 1114112
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if at&16 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	av = Fn3272(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = av
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ay != 0 {
		goto y
	}
z:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if A != 0 {
		f = A
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn5030(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if B == 0 {
		f = g
		goto h
	}
	base.MemoryFill(m, g, int32(0), B)
	f = g
h:
	if f&1 != 0 {
		goto A
	}
	C = f
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int32)(unsafe.Add(a, _consts[35])) = d
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	if D == 1727 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF | 131072
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aH&4 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = d
e:
	m.StepsLeft = b - 1
	Fn176(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5028(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a1 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if a2 != 149 {
		goto E
	}
	G = p
F:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3&6 == 0 {
		H = G
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 0
	goto d
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ai
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	x = ap + v
	goto t
u:
	m.StepsLeft = b - 1
	ar = Fn3276(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	y = w | 1376256
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn3273(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
A:
	aC = *(*int32)(unsafe.Add(a, _consts[37]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+f)))
	C = aD
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aE | 1
D:
	aI = 46101800
	e = *(*int32)(unsafe.Add(a, _consts[26]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[25])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = aK
	*(*int32)(unsafe.Add(a, _consts[26])) = o
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = aL - e
	if E == 16384 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(aR) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
	if E == aS {
		aT = 46102908
		aU = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
		*(*int32)(unsafe.Add(a, _consts[30])) = e
		aV = 46102912
		aW = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, _consts[28])) = aW + 1
		goto e
	}
i:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
G:
	aM = *(*int32)(unsafe.Add(a, _consts[31]))
	if 31 < uint32(aM) {
		goto i
	}
	aN = 46102916
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	aP = 46102920
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aQ + 1
	goto e
E:
	*(*int32)(unsafe.Add(a, _consts[39])) = p
	F = 46102176
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = F
	goto F
}
func Fn3833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, ab, c, Q, k, A, B, ac, ad, ae, af, ag, h, C, ah int32
	var ai, aj, ak, f, al, am, an, ao, R, D, ap, aq, d, ar, as, at int32
	var au, E, F, av, G, aw, ax, v, H, ay, az, aA, w, aB, aC, aD int32
	var r, aE, S, aF, l, aG, aH, aI, aJ, aK, T, aL, aM, aN, aO, i int32
	var s, aP, aQ, aR, aS, aT, n, j, U, aU, aV, o, aW, aX, g, I int32
	var J, aY, x, V, t, aZ, K, L, W, X, p, y, a0, a1, Y, q int32
	var a2, a3, a4, a5, a6, u, a7, a8, a9, N, z, ba, bb, bc, Z, bd int32
	var be, bf, O, P int32
	var bg int64
	_ = ai
	aa = m.G0
	e = aa - 48
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + ab
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch Q - 7 {
	case 0:
		i = l0
		goto i
	default:
		h = l0
		C = Q
	case 3:
		goto s
	}
t:
	switch C - 6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if uint32(C) <= 2 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3511(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto x
	}
	o = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch aW - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	a4 = Fn3317(m, j, o, e+32, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 - 4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aP) < 2 {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn4584(m, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aS&64 != 0 {
		n = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT - 1
	n = i
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 7 {
		i = A
		goto i
	}
	if 2 < uint32(B) {
		h = A
		C = B
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ac == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ad = Fn3318(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
F:
	m.StepsLeft = b - 1
	af = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
		n = A
		goto c
	}
a:
	m.StepsLeft = b
	return
v:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	if l1 == 0 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3314(m, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 46101488
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	m.StepsLeft = b - 1
	d = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, D, 1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 46101488 {
		goto G
	}
	if d == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != 10 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if aB != 1 {
		r = d
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	m.StepsLeft = b - 1
	Fn5026(m, w)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = d
f:
	if r == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
g:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = aE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4420(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
u:
	if l1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	ai = Fn4402(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3297(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
I:
	m.StepsLeft = b - 1
	Fn3520(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
j:
	if l2 != 1 {
		D = l1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao == 1 {
		goto K
	}
	R = 0
L:
	D = l1 + R
	goto k
K:
	R = 16
	goto L
G:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8461351, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
H:
	if E == 0 {
		goto l
	}
	if d == c {
		v = d
		H = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		v = c
		H = G
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = c
	H = ax
m:
	if H&255 == 8 {
		r = v
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8461351, e+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = v
	goto f
w:
	m.StepsLeft = b - 1
	l = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aH != 2 {
		n = h
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	m.StepsLeft = b - 1
	Fn3303(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	T = aK - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		n = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, l)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aM != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3314(m, l4)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
x:
	m.StepsLeft = b - 1
	U = Fn4602(m, j, 46101488)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if U != 0 {
		P = U
		goto h
	}
	m.StepsLeft = b - 1
	Fn3311(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
o:
	if O != 0 {
		P = O
		goto h
	}
	goto E
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ba&4 == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bb) <= uint32(z) {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = bc + z<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if bd != 0 {
		P = Z
		goto h
	}
q:
	m.StepsLeft = b - 1
	be = Fn4606(m, j, z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = be
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	z = N
	goto p
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = a9
	goto r
e:
	m.StepsLeft = b - 1
	a7 = Fn4593(m, j, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = a7
	goto o
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	o = a3 + 8
	goto y
A:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < I {
		u = g
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I <= 47 {
		goto M
	}
N:
	x = g + 16
	V = e + 44
	t = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	K = base.B2i32(aZ == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(x+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		q = t
		goto d
	}
	W = J - K
	X = 10
	if base.B2i32(X < W)|base.B2i32(W == X)&base.B2i32(51 <= L) != 0 {
		q = t
		goto d
	}
	p = L - 48
	y = K + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	if J == y {
		goto P
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	Y = (a1 - 48) & 255
	if 9 < uint32(Y) {
		q = t
		goto d
	}
	p = p*10 + Y
	y = y + 1
	goto O
z:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	N = aX
	goto r
M:
	if I != 45 {
		u = g
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aY-58)&255) < 246 {
		u = g
		goto e
	}
	goto N
Q:
	if q == 0 {
		u = g
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = a2
	goto p
d:
	goto Q
P:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a0 == 45 {
		goto R
	}
	if p < 0 {
		q = t
		goto d
	}
S:
	q = 1
	goto d
R:
	if p-1 < 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0 - p
	goto S
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	u = a6
	goto e
}
func Fn6078(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var aj, e, ak, al, f, am, d, n, q, an, ao, D, ap, aq, ar, as int32
	var at, au, E, av, aw, ax, ay, az, aA, aB, aC, aD, F, aE, aF, G int32
	var aG, H, aH, aI, r, I, J, s, h, K, L, t, u, v, aJ, N int32
	var O, w, P, Q, aK, o, R, S, T, U, i, x, V, W, p, j int32
	var X, Y, aL, aM, aN, Z, aO, aP, aa, aQ, y, ab, aR, aS, aT, aU int32
	var ac, aV, aW, aX, g, ad, a, ae, af, ag, ah, z, aY, aZ, ai, a0 int32
	var a1, a2, A, B, C, k, l, a3 int32
	aj = m.G0
	e = aj - 240
	m.G0 = e
	m.StepsLeft = c - 1
	ak = Fn6068(m, l0)
	b = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	am = *(*int32)(unsafe.Add(b, uint32(f)+20))
	d = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if am-d < 4 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = *(*int32)(unsafe.Add(b, uint32(f)+52))
	if q&1 != 0 {
		goto k
	}
	switch n - 239 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto b
	case 15:
		goto m
	case 16:
		goto n
	default:
	}
	switch n - 60 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto p
	default:
	}
	if n != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if D|ap == 0 {
		goto q
	}
	if D != 60 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if at != 63 {
		goto b
	}
	k = 6
	l = 3
e:
	*(*int32)(unsafe.Add(b, uint32(f)+52)) = k | q
	m.StepsLeft = c - 1
	Fn6074(m, l0, l)
	b = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
b:
	m.G0 = e + 240
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
k:
	if n != 239 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if an != 187 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if ao != 191 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = d + 3
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = d + B
	k = A
	l = C
	goto e
l:
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if a1 != 187 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if a2 != 191 {
		goto b
	}
	A = 2
	B = 3
	C = 1
	goto f
m:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if a0 != 255 {
		goto b
	}
	A = 6
	B = 2
	C = 3
	goto f
n:
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if aZ != 254 {
		goto b
	}
	ai = 2
	A = 4
	B = ai
	C = ai
	goto f
p:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if ay != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if az != 111 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if aA != 167 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if aB != 148 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+52)) = q | 8
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	F = Fn5287(m, 8919808, 1, aC, aD, e+28)
	b = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	if F != 0 {
		g = F
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 199
	aF = *(*int32)(unsafe.Add(b, uint32(f)+20))
	G = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = aF - G
	aG = *(*int32)(unsafe.Add(b, uint32(e)+28))
	H = e + 32
	m.StepsLeft = c - 1
	aH = Fn5290(m, aG, H, e+20, G, e+24, 0)
	b = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+20))
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(H+r))) = uint8(I)
	if r <= I {
		goto d
	}
	J = r
	s = 0
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = e + 32 + s
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K != 101 {
		goto s
	}
	L = 8649479
	if base.B2i32(h == L)|0 != 0 {
		goto h
	}
	if h == 0 {
		goto t
	}
	t = h
	u = L
	v = 7
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	O = aJ - N
	if O != 0 {
		P = O
		goto v
	}
	if v == 0 {
		goto h
	}
	w = 1
	if N != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto u
	}
h:
	P = 0
v:
	Q = P
w:
	if Q != 0 {
		goto x
	}
	o = h + 9
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = 1
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o-R))))
	T = S - 9
	U = 0
	if base.B2i32(23 < uint32(T))|base.B2i32(R<<(uint(T)%32)&8388627 == U) == U {
		goto z
	}
	if S != 61 {
		goto d
	}
	i = o
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	V = x - 9
	W = 0
	if base.B2i32(23 < uint32(V))|base.B2i32(int32(1)<<(uint(V)%32)&8388627 == W) == W {
		goto B
	}
	switch x - 34 {
	case 0, 5:
		goto C
	default:
	}
d:
	aR = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = c - 1
	Fn5293(m, aR)
	b = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	ac = Fn5287(m, 8919808, 1, aT, aU, e+28)
	b = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if ac != 0 {
		g = ac
		goto g
	}
D:
	aW = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = c - 1
	Fn6076(m, l0, aW)
	b = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto b
o:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if au != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	av = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if E|av == 0 {
		goto E
	}
	if E != 63 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if ax != 0 {
		goto b
	}
	k = 4
	l = 2
	goto e
q:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if aq != 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if ar != 60 {
		goto b
	}
	k = 8
	l = 5
	goto e
E:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if aw != 0 {
		goto b
	}
	k = 8
	l = 4
	goto e
g:
	switch g - 1 {
	case 0:
		goto F
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		ad = 8662756
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 17:
		goto N
	case 18:
		goto O
	case 19:
		goto P
	case 20:
		goto Q
	case 22:
		goto R
	case 23:
		goto S
	case 24:
		goto T
	case 31:
		goto U
	case 32:
		goto V
	case 33:
		goto W
	case 35, 36:
		goto X
	case 37:
		goto Y
	case 38:
		goto Z
	case 42:
		goto aa
	case 43:
		goto ab
	case 45:
		goto ac
	case 47:
		goto ad
	case 48:
		goto ae
	case 49:
		goto af
	case 50:
		goto ag
	case 51:
		goto ah
	case 53:
		goto ai
	case 54:
		goto aj
	case 55:
		goto ak
	case 56:
		goto al
	case 58:
		goto am
	case 59:
		goto an
	case 60:
		goto ao
	case 61:
		goto ap
	case 63:
		goto aq
	case 66:
		goto ar
	case 68:
		goto as
	case 69:
		goto at
	case 70:
		goto au
	case 72:
		goto av
	case 73:
		goto aw
	case 74:
		goto ax
	case 77:
		goto ay
	case 78:
		goto az
	case 79:
		goto aA
	case 80:
		goto aB
	case 81:
		goto aC
	case 82:
		goto aD
	case 83:
		goto aE
	case 84:
		goto aF
	case 85:
		goto aG
	case 87:
		goto aH
	case 88:
		goto aI
	case 91:
		goto aJ
	case 94:
		goto aK
	case 95:
		goto aL
	case 109:
		goto aM
	case 113:
		goto aN
	case 114:
		goto i
	case 115:
		goto aO
	case 116:
		goto aP
	case 117:
		goto aQ
	default:
	}
	switch g - 1500 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	case 8:
		goto aZ
	case 9:
		goto a0
	case 10:
		goto a1
	case 11:
		goto a2
	case 12:
		goto a3
	case 13:
		goto a4
	case 14:
		goto a5
	case 15:
		goto i
	case 16:
		goto a6
	case 17:
		goto a7
	case 18:
		goto a8
	case 19:
		goto a9
	case 20:
		goto ba
	case 21:
		goto bb
	case 22:
		goto bc
	case 23:
		goto bd
	case 24:
		goto be
	case 25:
		goto bf
	case 26:
		goto bg
	case 27:
		goto bh
	case 28:
		goto bi
	case 29:
		goto bj
	case 30:
		goto bk
	case 31:
		goto bl
	case 32:
		goto bm
	case 33:
		goto bn
	case 34:
		goto bo
	case 35:
		goto bp
	case 36:
		goto bq
	case 37:
		goto br
	case 38:
		goto bs
	case 39:
		goto bt
	case 40:
		goto bu
	case 41:
		goto bv
	case 42:
		goto bw
	case 43:
		goto bx
	case 44:
		goto by
	case 45:
		goto bz
	case 46:
		goto bA
	case 47:
		goto bB
	case 48:
		goto bC
	case 49:
		goto bD
	case 50:
		goto bE
	case 51:
		goto bF
	case 52:
		goto bG
	case 53:
		goto bH
	case 54:
		goto bI
	case 55:
		goto bJ
	case 56:
		goto bK
	case 57:
		goto bL
	default:
	}
G:
	ad = 8710016
J:
	a = ad
a:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 9042438
	*(*int32)(unsafe.Add(b, uint32(e))) = a
	if ae != 0 {
		goto bM
	}
	af = 1
bN:
	if g == 32 {
		goto bO
	}
	ag = 3
bP:
	if ae != 0 {
		goto bQ
	}
	ah = 3
bR:
	z = 0
	m.StepsLeft = c - 1
	Fn6063(m, l0, af, g, ah, 9042438, z, z, z, 9030441, e)
	b = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	goto b
j:
	ab = s + 1
	if ab < y {
		J = y
		s = ab
		goto r
	}
	goto d
s:
	if K == 62 {
		goto d
	}
	y = J
	goto j
t:
	Q = -1
	goto w
x:
	aK = *(*int32)(unsafe.Add(b, uint32(e)+20))
	y = aK
	goto j
z:
	o = o + 1
	goto y
B:
	i = i + 1
	goto A
C:
	p = i + 1
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	X = 255
	Y = 0
	if base.B2i32(base.B2i32(uint32((j-48)&X) < 10)|base.B2i32(uint32((j&-33-65)&X) < 26)|base.B2i32(uint32(j-45) < 2) == Y)&base.B2i32(j != 95) == Y {
		goto bT
	}
	if j != x {
		goto d
	}
	aL = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = c - 1
	Fn5293(m, aM)
	b = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	Z = 1
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	aa = Fn5287(m, i+Z, Z, aO, aP, e+28)
	b = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if aa == 0 {
		goto D
	}
	g = aa
	goto g
bT:
	p = p + 1
	goto bS
bL:
	a = 8613822
	goto a
bK:
	a = 8400402
	goto a
bJ:
	a = 8673358
	goto a
bI:
	a = 8673387
	goto a
bH:
	a = 8622232
	goto a
bG:
	a = 8761021
	goto a
bF:
	a = 8756096
	goto a
bE:
	a = 8455615
	goto a
bD:
	a = 8533606
	goto a
bC:
	a = 8615240
	goto a
bB:
	a = 8422310
	goto a
bA:
	a = 8533684
	goto a
bz:
	a = 8533411
	goto a
by:
	a = 8532240
	goto a
bx:
	a = 8391805
	goto a
bw:
	a = 8623319
	goto a
bv:
	a = 8422673
	goto a
bu:
	a = 8476560
	goto a
bt:
	a = 8623952
	goto a
bs:
	a = 8609269
	goto a
br:
	a = 8706925
	goto a
bq:
	a = 8688533
	goto a
bp:
	a = 8749069
	goto a
bo:
	a = 8475685
	goto a
bn:
	a = 8582149
	goto a
bm:
	a = 8752225
	goto a
bl:
	a = 8390618
	goto a
bk:
	a = 8394511
	goto a
bj:
	a = 8753575
	goto a
bi:
	a = 8730216
	goto a
bh:
	a = 8731644
	goto a
bg:
	a = 8703636
	goto a
bf:
	a = 8531892
	goto a
be:
	a = 8394298
	goto a
bd:
	a = 8730240
	goto a
bc:
	a = 8609196
	goto a
bb:
	a = 8639939
	goto a
ba:
	a = 8631233
	goto a
a9:
	a = 8493658
	goto a
a8:
	a = 8504096
	goto a
a7:
	a = 8394637
	goto a
a6:
	a = 8531529
	goto a
a5:
	a = 8616458
	goto a
a4:
	a = 8475633
	goto a
a3:
	a = 8707345
	goto a
a2:
	a = 8475806
	goto a
a1:
	a = 8468000
	goto a
a0:
	a = 8532895
	goto a
aZ:
	a = 8776822
	goto a
aY:
	a = 8500464
	goto a
aX:
	a = 8771942
	goto a
aW:
	a = 8393365
	goto a
aV:
	a = 8710207
	goto a
aU:
	a = 8526192
	goto a
aT:
	a = 8703257
	goto a
aS:
	a = 8773425
	goto a
aR:
	a = 8534672
	goto a
M:
	a = 8541720
	goto a
U:
	a = 8649182
	goto a
aP:
	a = 8391836
	goto a
aO:
	a = 8507427
	goto a
i:
	a = 8441695
	goto a
aN:
	a = 8777087
	goto a
aB:
	a = 8648843
	goto a
aM:
	a = 8640038
	goto a
aL:
	a = 8589286
	goto a
aG:
	a = 8622915
	goto a
aF:
	a = 8777804
	goto a
I:
	a = 8441964
	goto a
H:
	a = 8390638
	goto a
ay:
	a = 8992545
	goto a
az:
	a = 8695997
	goto a
V:
	a = 9009173
	goto a
W:
	a = 8997613
	goto a
ax:
	a = 8996590
	goto a
aw:
	a = 8736104
	goto a
ao:
	a = 8756274
	goto a
R:
	a = 8996607
	goto a
aC:
	a = 8689315
	goto a
al:
	a = 8755812
	goto a
ak:
	a = 8763548
	goto a
am:
	a = 8762475
	goto a
aK:
	a = 8755444
	goto a
an:
	a = 8453862
	goto a
aQ:
	a = 8454002
	goto a
aD:
	a = 8755737
	goto a
av:
	a = 8996577
	goto a
Q:
	a = 8453941
	goto a
aj:
	a = 8755891
	goto a
ai:
	a = 8755929
	goto a
as:
	a = 8755774
	goto a
ah:
	a = 8755851
	goto a
ag:
	a = 8582609
	goto a
ar:
	a = 8582569
	goto a
af:
	a = 8582527
	goto a
aJ:
	a = 8747109
	goto a
aE:
	a = 8763432
	goto a
ae:
	a = 8583070
	goto a
ad:
	a = 8679979
	goto a
aq:
	a = 8696530
	goto a
ac:
	a = 8695240
	goto a
aA:
	a = 8972772
	goto a
au:
	a = 8641769
	goto a
at:
	a = 8641920
	goto a
ap:
	a = 8438657
	goto a
ab:
	a = 8755994
	goto a
aa:
	a = 8755964
	goto a
Y:
	a = 8497485
	goto a
Z:
	a = 8756070
	goto a
aH:
	a = 8453899
	goto a
X:
	a = 8756041
	goto a
aI:
	a = 8557015
	goto a
T:
	a = 8996632
	goto a
S:
	a = 8695655
	goto a
P:
	a = 8638176
	goto a
O:
	a = 8638146
	goto a
N:
	a = 8441909
	goto a
F:
	a = 8533220
	goto a
L:
	a = 8663717
	goto a
K:
	a = 8662791
	goto a
bM:
	af = 5
	goto bN
bO:
	ag = 2
	goto bP
bQ:
	ah = ag
	goto bR
}
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, R, S, T, g, h, U, t, V, u, i, j int32
	var W, v, X, w, Y, Z, d, x, aa, ab, y, ac, ad, z, ae, af int32
	var A, ag, ah, B, ai, l, aj, ak, p, al, am, q, an, ao, C, ap int32
	var aq, ar, as, D, at, au, av, n, aw, E, ax, e, ay, f, az, F int32
	var aA, G, aB, H, aC, I, aD, J, aE, aF, K, aG, k, aH, aI, aJ int32
	var aK, aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, L, aU, aV, o, aW int32
	var aX, aY, aZ, s int32
	_ = aI
	N = m.G0
	c = N - 128
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[40]))
	if O != 3031 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if P&1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if Q == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	u = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	if l0 != 0 {
		goto l
	}
	w = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	m.StepsLeft = b - 1
	Y = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	d = c + 96
	x = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if x == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn745(m, d, 8395114, 9, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	if y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn745(m, d, 8697497, 10, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+224))
	if z == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn745(m, d, 8862652, 9, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
s:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+228))
	if A == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn745(m, d, 8609335, 12, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
u:
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if ai&4 == 0 {
		q = B
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[43]))
	base.MemoryCopy(m, l, ak, int32(156))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if al&64 != 0 {
		q = l
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	q = l
g:
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = *(*int32)(unsafe.Add(a, _consts[45]))
	C = 0
	m.StepsLeft = b - 1
	Fn3256(m, q, an, ao, c+112, 3, c - -64, C, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch aq {
	case 0:
		goto v
	case 1:
		goto b
	default:
	case 6:
		goto w
	case 9:
		goto x
	}
	m.StepsLeft = b - 1
	aM = Fn4719(m, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
w:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	aP = Fn6087(m, l2, aO+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = aP
c:
	m.StepsLeft = b - 1
	Fn4698(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+80)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+112)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	s = o
h:
	m.G0 = c + 128
	m.StepsLeft = b
	return s
b:
	if l1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn6213(m, l2, 9056289, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = 0
	goto c
f:
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = aS
	goto h
i:
	R = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		s = S
		goto h
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	g = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn5030(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	t = h + 16
	if g != 0 {
		goto z
	}
A:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	u = 262
	goto k
z:
	base.MemoryCopy(m, t, l1, g)
	goto A
l:
	m.StepsLeft = b - 1
	i = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5030(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	v = j + 16
	if i != 0 {
		goto B
	}
C:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	w = 262
	goto m
B:
	base.MemoryCopy(m, v, l0, i)
	goto C
n:
	m.StepsLeft = b - 1
	Fn741(m, d, 8395114, 9)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn741(m, d, 8697497, 10)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn741(m, d, 8862652, 9)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn741(m, d, 8609335, 12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
x:
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	av = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	n = Fn102(m, c+112, 0, au, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
	m.StepsLeft = b - 1
	k = Fn5312(m, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 3036
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3035
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	aK = Fn6084(m, k, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = aK
F:
	if r != 0 {
		o = r
		goto c
	}
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	D = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + D
	m.StepsLeft = b - 1
	Fn6213(m, l2, 8768334, c+D)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
D:
	E = c + 48
	m.StepsLeft = b - 1
	Fn791(m, 46104012, E)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn787(m, E, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + F
	m.StepsLeft = b - 1
	Fn4523(m, 8611616, c+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	H = aB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&64 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto e
	}
	if I&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn23726(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
H:
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
E:
	m.StepsLeft = b - 1
	aI = Fn6216(m, n)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = 0
	goto F
y:
	L = 0
	m.StepsLeft = b - 1
	Fn6213(m, l2, 9033808, L)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	o = L
	goto c
}
func Fn6946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, d, g, A, ec, ed, bG, ee, e, R, S, ef, eg, s, t, k int32
	var aE, aF, bH, bI, B, C, bJ, bK, aG, bL, bM, aH, bN, bO, bP, bQ int32
	var bR, aI, eh, bS, bT, aJ, bU, aK, bV, bW, bX, bY, bZ, T, b0, ei int32
	var U, b1, b2, aL, aM, V, b3, b4, ej, W, b5, b6, ek, X, b7, b8 int32
	var b9, ca, D, cb, el, Y, cc, aN, aO, Z, cd, ce, em, aa, cf, cg int32
	var en, ab, ch, ci, cj, E, aP, eo, ep, eq, aQ, ck, er, f, ac, ad int32
	var es, et, u, v, l, aR, aS, cl, cm, F, G, cn, co, aT, cp, cq int32
	var aU, cr, cs, ct, cu, cv, aV, eu, cw, cx, aW, cy, aX, cz, cA, cB int32
	var cC, cD, ae, cE, ev, af, cF, cG, aY, aZ, ag, cH, cI, ew, ah, cJ int32
	var cK, ex, ai, cL, cM, cN, cO, H, cP, ey, aj, cQ, a0, a1, ak, cR int32
	var cS, ez, al, cT, cU, eA, am, cV, cW, cX, I, an, cY, eB, eC, eD int32
	var eE, h, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, c, cZ int32
	var c0, c1, c2, c3, c4, a2, n, o, p, c5, a3, c6, c7, c8, c9, da int32
	var db, a4, a5, dc, a6, dd, a7, de, a8, df, a9, dg, J, ba, bb, bc int32
	var bd, q, dh, di, dj, dk, dl, dm, be, dn, ao, ap, aq, bf, do, dp int32
	var dq, dr, bg, ds, dt, du, dv, dw, bh, dx, bi, w, x, y, dy, K int32
	var bj, bk, bl, bm, bn, bo, L, N, dz, ar, bp, dA, dB, O, as, at int32
	var au, av, bq, br, dC, dD, dE, bs, bt, dF, eR, eS, i, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, dG, e5, aw, bu, e6, dH, bv int32
	var P, bw int32
	var ax, e7, bx, Q, dI, e8, z, dJ, r, e9, by, j, dK, fa, bz, dL int64
	var dM, dN, ay, fb, dO, az, fc, bA, dP, dQ, aA, fd, dR, aB, fe, dS int64
	var ff, bB, dT, dU, fg, dV, fh, dW, fi, dX, fj, bC, dY, fk, fl, dZ int64
	var fm, fn, aC, d0, fo, fp, d1, fq, fr, d2, bD, d3, fs, ft, d4, bE int64
	var d5, fu, fv, d6, fw, fx, aD, d7, fy, fz, d8, fA, fB, d9, ea, bF int64
	_ = ed
	eb = m.G0
	d = eb - 96
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(ec != 0) == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	eo = Fn6478(m, l0, l1, 45637476, l3)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	P = eo
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return P
p:
	eq = 45637476
	aQ = 0
	if l1 != 0 {
		goto q
	}
	ck = aQ
r:
	if ck == 0 {
		goto s
	}
	er = m.G0
	f = er - 16
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	es = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if es&4 == 0 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto v
	}
	l = v
w:
	if l <= 0 {
		ae = aQ
		goto x
	}
	aR = ad
	aS = ac
	cl = l
	cm = aQ
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	cn = F ^ G
	co = 31
	aT = (F - G ^ G | cn ^ F) >> (uint(co) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	cp = -1
	cq = aT ^ cp
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cq
	aU = (G ^ (F ^ (G - F) | cn)) >> (uint(co) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aU
	cr = aU ^ cp
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cr
	cs = 1
	ct = cr&(aT|cm&cq) | aU&cs
	cu = 4
	cv = cl - cs
	if cv != 0 {
		aR = aR + cu
		aS = aS + cu
		cl = cv
		cm = ct
		goto y
	}
	ae = ct
x:
	if u <= v {
		H = ae
		goto e
	}
	cE = u - l
	if cE&1 != 0 {
		goto z
	}
	aY = ae
	aZ = l
A:
	if cE == 1 {
		H = aY
		goto e
	}
	ag = ad + aZ<<2
	cH = u - aZ
	cI = aY
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ew != 0 {
		goto C
	}
	ah = -1
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	cJ = -1
	cK = ah ^ cJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cK
	ex = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ex != 0 {
		goto E
	}
	ai = cJ
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	cL = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cL
	cM = 1
	cN = cL&cM | ai&(cK&cM|cI&ah)
	cO = cH - 2
	if cO != 0 {
		ag = ag + 8
		cH = cO
		cI = cN
		goto B
	}
	H = cN
e:
	if v <= u {
		I = H
		goto c
	}
	cP = v - l
	if cP&1 != 0 {
		goto G
	}
	a0 = l
	a1 = H
H:
	if cP == 1 {
		I = a1
		goto c
	}
	ak = ac + a0<<2
	cR = v - a0
	cS = a1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ez != 0 {
		goto J
	}
	al = -1
K:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	cT = -1
	cU = al ^ cT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cU
	eA = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if eA != 0 {
		goto L
	}
	am = cT
M:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	cV = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cV
	cW = cV | am&(cU|cS&al)
	cX = cR - 2
	if cX != 0 {
		ak = ak + 8
		cR = cX
		cS = cW
		goto I
	}
	I = cW
c:
	an = I
f:
	if an == 0 {
		goto N
	}
	if 0 < an {
		goto O
	}
	if l0 != l1 {
		goto P
	}
	c = g
Q:
	if 13 <= A {
		goto R
	}
S:
	c1 = 12
	if A <= c1 {
		goto T
	}
	c2 = A
U:
	c3 = c2 << 2
	c4 = 96 - c3
	if c4 == 0 {
		goto g
	}
	base.MemoryFill(m, c3+d, int32(0), c4)
g:
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(d)+80)))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+48)))
	bx = ax + e7
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(d)+84)))
	dI = bx + Q
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+92)))
	dJ = dI + e8 - z
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(dJ)
	r = int64(*(*uint32)(unsafe.Add(a, uint32(d)+88)))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(d)+52)))
	j = 32
	dK = r + (e9 + (z + by - bx) + dJ>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(dK)
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	dL = z + bz
	dM = by + Q
	dN = fa + (dL - dM) + dK>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(dN)
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(d)+60)))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dO = ay + (fb + (dI - (bz + (r + z)))) + dN>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(dO)
	az = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bA = 1
	dP = z << (uint(bA) % 64)
	dQ = az + (fc + (r + (by + (bx + Q<<(uint(bA)%64) - dP)) - ay)) + dO>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(dQ)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(d)+68)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	dR = aA + (fd + (dL + dM + r<<(uint(bA)%64) - az)) + dQ>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(dR)
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+72)))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	dS = aB + (fe + (ay + (r + bz + dP) - aA)) + dR>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(dS)
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+76)))
	dT = z + bB
	dU = ff + (az + (ay + dT) - aB) + dS>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(dU)
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	dV = fg + (aA + (az + ax) - bB) + dU>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(dV)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	dW = fh + (aB + (aA + Q - ax)) + dV>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(dW)
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	dX = fi + (bB + (r + aB - Q)) + dW>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(dX)
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	bC = fj + (dT + ax - r) + dX>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(bC)
	a2 = base.I32_wrap_i64(int64(uint64(bC) >> (uint(j) % 64)))
	if 0 < a2 {
		goto V
	}
	if 0 <= bC {
		bs = 1
		bt = 3224
		goto h
	}
	w = c
	x = c
	y = (a2^-1)*48 + 10794864
	dy = 12
	dY = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	dZ = fk + (dY + fl)
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(dZ)
	K = 4
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(y+K))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(x+K))))
	aC = 32
	d0 = fm + fn + int64(uint64(dZ)>>(uint(aC)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+K))) = uint32(d0)
	bj = 8
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(y+bj))))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(x+bj))))
	d1 = fo + fp + int64(uint64(d0)>>(uint(aC)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bj))) = uint32(d1)
	bk = 12
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(y+bk))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(x+bk))))
	d2 = fq + fr + int64(uint64(d1)>>(uint(aC)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bk))) = uint32(d2)
	bD = int64(uint64(d2) >> (uint(aC) % 64))
	bl = 16
	bm = w + bl
	bn = y + bl
	bo = x + bl
	L = dy - K
	if uint32(K) <= uint32(L) {
		w = bm
		x = bo
		y = bn
		dy = L
		dY = bD
		goto W
	}
	if L == 0 {
		bF = bD
		goto i
	}
	d3 = bD
	N = 0
	dz = L
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bn+N))))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(bo+N))))
	d4 = fs + (d3 + ft)
	*(*uint32)(unsafe.Add(a, uint32(bm+N))) = uint32(d4)
	bE = int64(uint64(d4) >> 32)
	ar = N + 4
	bp = dz - 1
	if bp != 0 {
		d3 = bE
		N = ar
		dz = bp
		goto X
	}
	if uint32(L) < 4 {
		bF = bE
		goto i
	}
	dA = 0
	dB = dA
	d5 = bE
	O = dA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = O + (bm + ar)
	at = O + (bn + ar)
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	au = O + (bo + ar)
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	d6 = fu + (d5 + fv)
	*(*uint32)(unsafe.Add(a, uint32(as))) = uint32(d6)
	av = 4
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(at+av))))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(au+av))))
	aD = 32
	d7 = fw + (fx + int64(uint64(d6)>>(uint(aD)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+av))) = uint32(d7)
	bq = 8
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(at+bq))))
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(au+bq))))
	d8 = fy + (fz + int64(uint64(d7)>>(uint(aD)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+bq))) = uint32(d8)
	br = 12
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(at+br))))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(au+br))))
	d9 = fA + (fB + int64(uint64(d8)>>(uint(aD)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+br))) = uint32(d9)
	ea = int64(uint64(d9) >> (uint(aD) % 64))
	dC = dB + av
	if bp != dC {
		dB = dC
		d5 = ea
		O = O + 16
		goto Y
	}
	bF = ea
i:
	dD = base.I32_wrap_i64(bF)
	if dD != 0 {
		goto Z
	}
	dE = 3225
aa:
	bs = dD
	bt = dE
h:
	if bs != 0 {
		goto ab
	}
	dF = d
ac:
	m.StepsLeft = b - 1
	eR = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, 10794864, 12)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto ad
	}
	i = d
ae:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e4
	dG = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = dG
	bu = e5 + 48 - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if e6 != 0 {
		bv = aw
		goto ag
	}
	dH = 1
	if dH < aw {
		aw = aw - dH
		bu = bu - 4
		goto af
	}
	bv = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	if bv == 0 {
		goto ah
	}
j:
	P = 1
	goto b
n:
	ed = 45637576
	bG = 0
	if l1 == 0 {
		goto ai
	}
	ee = m.G0
	e = ee - 16
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ef&4 == 0 {
		goto aj
	}
ak:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	if s < t {
		goto al
	}
	k = t
am:
	if k <= 0 {
		T = bG
		goto an
	}
	aE = S
	aF = R
	bH = k
	bI = bG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aE)))
	C = *(*int32)(unsafe.Add(a, uint32(aF)))
	bJ = B ^ C
	bK = 31
	aG = (B - C ^ C | bJ ^ B) >> (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG
	bL = -1
	bM = aG ^ bL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bM
	aH = (C ^ (B ^ (C - B) | bJ)) >> (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	bN = aH ^ bL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN
	bO = 1
	bP = bN&(aG|bI&bM) | aH&bO
	bQ = 4
	bR = bH - bO
	if bR != 0 {
		aE = aE + bQ
		aF = aF + bQ
		bH = bR
		bI = bP
		goto ao
	}
	T = bP
an:
	if s <= t {
		D = T
		goto k
	}
	b0 = s - k
	if b0&1 != 0 {
		goto ap
	}
	aL = T
	aM = k
aq:
	if b0 == 1 {
		D = aL
		goto k
	}
	V = S + aM<<2
	b3 = s - aM
	b4 = aL
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(V)))
	if ej != 0 {
		goto as
	}
	W = -1
at:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	b5 = -1
	b6 = W ^ b5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b6
	ek = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ek != 0 {
		goto au
	}
	X = b5
av:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	b7 = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b7
	b8 = 1
	b9 = b7&b8 | X&(b6&b8|b4&W)
	ca = b3 - 2
	if ca != 0 {
		V = V + 8
		b3 = ca
		b4 = b9
		goto ar
	}
	D = b9
k:
	if t <= s {
		E = D
		goto d
	}
	cb = t - k
	if cb&1 != 0 {
		goto aw
	}
	aN = k
	aO = D
ax:
	if cb == 1 {
		E = aO
		goto d
	}
	Z = R + aN<<2
	cd = t - aN
	ce = aO
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if em != 0 {
		goto az
	}
	aa = -1
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	cf = -1
	cg = aa ^ cf
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	en = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if en != 0 {
		goto aB
	}
	ab = cf
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	ch = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ch
	ci = ch | ab&(cg|ce&aa)
	cj = cd - 2
	if cj != 0 {
		Z = Z + 8
		cd = cj
		ce = ci
		goto ay
	}
	E = ci
d:
	aP = E
l:
	if aP < 0 {
		goto p
	}
	goto o
ai:
	aP = 0 - base.B2i32(l1 == 0)
	goto l
aD:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, _consts[52]))
	bS = aI - eh
	if bS != 0 {
		E = bS
		goto d
	}
	bT = aI<<2 - 4
	aJ = bT + R
	bU = aI + 1
	aK = S + bT
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU - 1
	if bV <= 0 {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	bY = 4
	if bX == bW {
		aJ = aJ - bY
		bU = bV
		aK = aK - bY
		goto aE
	}
	if uint32(bW) < uint32(bX) {
		goto aG
	}
	bZ = -1
aH:
	E = bZ
	goto d
aj:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if eg&4 == 0 {
		goto aD
	}
	goto ak
al:
	k = s
	goto am
aF:
	aP = 0
	goto l
aG:
	bZ = 1
	goto aH
ap:
	ei = *(*int32)(unsafe.Add(a, uint32(S+k<<2)))
	if ei != 0 {
		goto aI
	}
	U = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	b1 = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b1
	b2 = 1
	aL = b1&b2 | U&T
	aM = k + b2
	goto aq
aI:
	U = 0
	goto aJ
as:
	W = 0
	goto at
au:
	X = 0
	goto av
aw:
	el = *(*int32)(unsafe.Add(a, uint32(R+k<<2)))
	if el != 0 {
		goto aK
	}
	Y = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	cc = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	aN = k + 1
	aO = cc | Y&D
	goto ax
aK:
	Y = 0
	goto aL
az:
	aa = 0
	goto aA
aB:
	ab = 0
	goto aC
a:
	m.StepsLeft = b
	return 0
q:
	ck = eq
	goto r
s:
	an = base.B2i32(l1 == 0) - 0
	goto f
aM:
	aV = *(*int32)(unsafe.Add(a, _consts[50]))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = aV - eu
	if cw != 0 {
		I = cw
		goto c
	}
	cx = aV<<2 - 4
	aW = cx + ac
	cy = aV + 1
	aX = ad + cx
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = cy - 1
	if cz <= 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = 4
	if cB == cA {
		aW = aW - cC
		cy = cz
		aX = aX - cC
		goto aN
	}
	if uint32(cA) < uint32(cB) {
		goto aP
	}
	cD = -1
aQ:
	I = cD
	goto c
t:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if et&4 == 0 {
		goto aM
	}
	goto u
v:
	l = u
	goto w
aO:
	an = 0
	goto f
aP:
	cD = 1
	goto aQ
z:
	ev = *(*int32)(unsafe.Add(a, uint32(ad+l<<2)))
	if ev != 0 {
		goto aR
	}
	af = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	cF = af ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cF
	cG = 1
	aY = cF&cG | af&ae
	aZ = l + cG
	goto A
aR:
	af = 0
	goto aS
C:
	ah = 0
	goto D
E:
	ai = 0
	goto F
G:
	ey = *(*int32)(unsafe.Add(a, uint32(ac+l<<2)))
	if ey != 0 {
		goto aT
	}
	aj = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	cQ = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cQ
	a0 = l + 1
	a1 = cQ | aj&H
	goto H
aT:
	aj = 0
	goto aU
J:
	al = 0
	goto K
L:
	am = 0
	goto M
N:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY
	goto j
O:
	if l0 == l1 {
		P = 1
		goto b
	}
	m.StepsLeft = b - 1
	eB = Fn6514(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	P = base.B2i32(eB != 0)
	goto b
P:
	m.StepsLeft = b - 1
	eD = Fn6515(m, l0, 12)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		eF = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(h))) = eF
		eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = eG
		eH = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = eH
		eI = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = eI
		eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(g)+20))
		*(*int32)(unsafe.Add(a, uint32(h)+20)) = eK
		eL = *(*int32)(unsafe.Add(a, uint32(g)+24))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = eL
		eM = *(*int32)(unsafe.Add(a, uint32(g)+28))
		*(*int32)(unsafe.Add(a, uint32(h)+28)) = eM
		eN = *(*int32)(unsafe.Add(a, uint32(g)+32))
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = eN
		eO = *(*int32)(unsafe.Add(a, uint32(g)+36))
		*(*int32)(unsafe.Add(a, uint32(h)+36)) = eO
		eP = *(*int32)(unsafe.Add(a, uint32(g)+40))
		*(*int32)(unsafe.Add(a, uint32(h)+40)) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(g)+44))
		*(*int32)(unsafe.Add(a, uint32(h)+44)) = eQ
		c = h
		goto Q
	}
	P = 0
	goto b
R:
	cZ = A<<2 - 48
	if cZ != 0 {
		goto aV
	}
aW:
	if 23 < uint32(A) {
		goto g
	}
	goto S
aV:
	c0 = 48
	base.MemoryCopy(m, d+c0, g+c0, cZ)
	goto aW
T:
	c2 = c1
	goto U
V:
	n = c
	o = c
	p = a2*48 + 10794816
	c5 = 12
	a3 = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = c6 - a3
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c7 - c8
	c9 = 4
	da = *(*int32)(unsafe.Add(a, uint32(o+c9)))
	if uint32(c6) < uint32(a3) {
		goto aY
	}
	db = 0
aZ:
	a4 = da + (db - base.B2i32(uint32(c7) < uint32(c8)))
	a5 = 4
	dc = *(*int32)(unsafe.Add(a, uint32(p+a5)))
	*(*int32)(unsafe.Add(a, uint32(n+c9))) = a4 - dc
	a6 = 8
	dd = *(*int32)(unsafe.Add(a, uint32(o+a6)))
	a7 = dd - base.B2i32(uint32(a4) < uint32(dc)) - base.B2i32(uint32(da) < uint32(a4))
	de = *(*int32)(unsafe.Add(a, uint32(p+a6)))
	*(*int32)(unsafe.Add(a, uint32(n+a6))) = a7 - de
	a8 = 12
	df = *(*int32)(unsafe.Add(a, uint32(o+a8)))
	a9 = df - base.B2i32(uint32(a7) < uint32(de)) - base.B2i32(uint32(dd) < uint32(a7))
	dg = *(*int32)(unsafe.Add(a, uint32(p+a8)))
	*(*int32)(unsafe.Add(a, uint32(n+a8))) = a9 - dg
	J = base.B2i32(uint32(df) < uint32(a9)) + base.B2i32(uint32(a9) < uint32(dg))
	ba = 16
	bb = n + ba
	bc = p + ba
	bd = o + ba
	q = c5 - a5
	if uint32(a5) <= uint32(q) {
		n = bb
		o = bd
		p = bc
		c5 = q
		a3 = J
		goto aX
	}
	if q == 0 {
		bi = J
		goto m
	}
	if q&1 != 0 {
		goto a0
	}
	dk = bb
	dl = bd
	dm = bc
	be = J
	dn = q
a1:
	if q == 1 {
		bi = be
		goto m
	}
	ao = dk
	ap = dl
	aq = dm
	bf = be
	do = dn
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	dq = dp - bf
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq - dr
	bg = 4
	ds = *(*int32)(unsafe.Add(a, uint32(ap+bg)))
	dt = base.B2i32(uint32(dq) < uint32(dr)) + base.B2i32(uint32(dp) < uint32(bf))
	du = ds - dt
	dv = *(*int32)(unsafe.Add(a, uint32(aq+bg)))
	*(*int32)(unsafe.Add(a, uint32(ao+bg))) = du - dv
	dw = base.B2i32(uint32(du) < uint32(dv)) + base.B2i32(uint32(ds) < uint32(dt))
	bh = 8
	dx = do - 2
	if dx != 0 {
		ao = ao + bh
		ap = ap + bh
		aq = aq + bh
		bf = dw
		do = dx
		goto a2
	}
	bi = dw
m:
	bs = bi
	bt = 3224
	goto h
aY:
	db = -1
	goto aZ
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	di = dh - J
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = di - dj
	bw = 20
	dk = n + bw
	dl = o + bw
	dm = p + bw
	be = base.B2i32(uint32(di) < uint32(dj)) + base.B2i32(uint32(dh) < uint32(J))
	dn = q - 1
	goto a1
Z:
	dE = 3224
	goto aa
ab:
	dF = c
	goto ac
ad:
	i = dF
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, V, c, W, X, v, Y, Z, aa, ab, ac, ad, d, ae, af, w int32
	var ag, x, ah, y, ai, z, aj, ak, A, al, B, C, am, an, D, ao int32
	var E, ap, aq, F, ar, as, at, G, au, l, H, n, av, h, aw, e int32
	var ax, I, ay, az, aA, J, aB, aC, aD, aE, aF, i, aG, aH, K, aI int32
	var aJ, aK, j, L, o, aL, f, p, q, r, aM, aN, aO, s, aP, aQ int32
	var N, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, t, O, a1, u, a2 int32
	var a3, P, a4, Q, a5, a6, a7, a8, R, a9, S, ba, bb, T, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, g int32
	var bp, U int64
	_, _, _, _ = aE, bd, bh, bl
	k = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	if l0 == k {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if Z != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if aa != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402074)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11752(m, 59, 524550, 8405730, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = k
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return g
j:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402074)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786690, v, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		g = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	d = Fn11755(m, 52, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if y != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
	z = 0
o:
	if z == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l2
	B = 1
q:
	if B == 0 {
		goto d
	}
	if l3 != 0 {
		goto r
	}
s:
	if d == 0 {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	l = 1
g:
	if l == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if H == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(H)+20))
	if n == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, uint32(n)+40))
	h = av
w:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if aw == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn11755(m, 20, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	I = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = I
	if I == 0 {
		goto x
	}
	aC = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+44)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	aE = Fn8275(m, aD, 3370, c+40)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+40))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+44)))
	if aG&1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	K = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	bp = *(*int64)(unsafe.Add(b, uint32(d)+4))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_rotl(bp, int64(32))
	m.StepsLeft = a - 1
	aI = Fn8852(m, h)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if i == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(b, uint32(i)))
	j = aK
A:
	if 0 < j {
		goto B
	}
C:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(aR)
	m.StepsLeft = a - 1
	Fn7227(m, h, c)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	aU = aT | 1
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(aU)
	m.StepsLeft = a - 1
	Fn7227(m, h, c)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, aW, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn6261(m, aY)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if a0 == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402134)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 524303, T, T)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	bl = Fn7219(m, d, 0)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn7230(m, d)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = 0
	goto c
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, w, 8402074)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 524347, x, x)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = w
	goto c
l:
	ai = *(*int32)(unsafe.Add(b, uint32(y)+20))
	if ai != 0 {
	}
	goto m
n:
	z = d
	goto o
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8680799)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786690, A, A)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	goto q
r:
	if l3 != 0 {
		goto E
	}
	C = 0
F:
	if C == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	E = 1
H:
	if E == 0 {
		goto d
	}
	goto s
E:
	C = d
	goto F
G:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8676505)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786690, D, D)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	goto H
t:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577889)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786690, F, F)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = 0
	goto g
u:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577889)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 524550, G, G)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	goto g
I:
	bj = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn6261(m, bj)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
e:
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = bg
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = 8480588
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	U = 0
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = U
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = U
	m.StepsLeft = a - 1
	bh = Fn7229(m, d, c)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = d
	goto c
v:
	h = 0
	goto w
x:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402134)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 524303, J, J)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = a - 1
	Fn6261(m, i)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
z:
	j = -1
	goto A
B:
	L = 0
	m.StepsLeft = a - 1
	o = Fn11754(m, j<<2, 9059171, L)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	if o == 0 {
		goto I
	}
	f = L
	p = o
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+40))
	r = 0
	if base.B2i32(q == r)|base.B2i32(f < r) != 0 {
		s = r
		goto h
	}
	aM = *(*int32)(unsafe.Add(b, uint32(q)))
	if aM <= f {
		s = 0
		goto h
	}
	aN = *(*int32)(unsafe.Add(b, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(b, uint32(aN+f<<2)))
	s = aO
h:
	m.StepsLeft = a - 1
	aP = Fn8851(m, aI, s)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = aP
	N = f + 1
	if j != N {
		f = N
		p = p + 4
		goto J
	}
	goto C
K:
	m.StepsLeft = a - 1
	bd = Fn7219(m, d, 0)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
D:
	t = 0
	if d == t {
		u = t
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if O == 0 {
		u = t
		goto i
	}
	m.StepsLeft = a - 1
	a1 = Fn6277(m, O)
	b = m.M
	a = m.StepsLeft
	u = a1
i:
	if u == 0 {
		goto K
	}
	if d == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 3372
	Q = 1
M:
	if Q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	a5 = Fn7219(m, d, e)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto b
	}
	if d == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 3373
	S = 1
O:
	if S == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(e))) = l0
	goto e
L:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8457660)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786690, P, P)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = 0
	goto M
N:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8555981)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786690, R, R)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	S = 0
	goto O
}
func Fn7337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, d, f, g, e, aL, h, i, aM int32
	var j, k, aN, l, n, aO, aP, aQ, aR, aS, aT, aU, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, c, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z + aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af + ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al + am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an + ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ar - as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at - au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = av - aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax - ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = az - aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aB - aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aD - aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF - aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aH - aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aJ - aK
	d = 80
	m.StepsLeft = b - 1
	Fn7329(m, l0+d, l0, l2)
	a = m.M
	b = m.StepsLeft
	f = 40
	g = l0 + f
	m.StepsLeft = b - 1
	Fn7329(m, g, g, l2+f)
	a = m.M
	b = m.StepsLeft
	e = 120
	m.StepsLeft = b - 1
	Fn7329(m, l0+e, l2+e, l1+e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7329(m, l0, l1+d, l2+d)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h - i
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j - k
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l - n
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o - p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q - r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s - t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w - x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y - z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + z
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + x
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u + v
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + r
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + p
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h + i
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A + B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B - A
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c = 1
	D = aL << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = C + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	F = aM << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E + F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = aN << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = G + H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	J = aU << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I + J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	L = aT << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = K + L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	O = aS << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Q = aR << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P + Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	S = aQ << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R + S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	U = aP << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = T + U
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = D - C
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = F - E
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = H - G
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = J - I
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = L - K
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = O - N
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = Q - P
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = S - R
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = U - T
	V = aO << (uint(c) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = V - W
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V + W
	m.StepsLeft = b
	return
}
func Fn7650(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, c, K, ag, ah, ai, g, aj, k, ak, al, w, L, am, an int32
	var ao, N, x, ap, aq, ar, O, h, as, P, at, i, au, y, Q, av int32
	var p, z, aw, ax, ay, A, l, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, R, aL, S, aM, aN, T, aO, aP, q, aQ, aR, d, aS int32
	var aT, r, aU, U, aV, V, s, B, aW, aX, aY, j, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, u, a7, C, a8, D, E, a9, ba, bb, o, W, F int32
	var bc, bd, n, be, bf, bg, bh, bi, bj, bk, bl, bm, X, bn, bo, bp int32
	var bq, Y, Z, br, aa, e, bs, t, bt, bu, bv, f, bw, bx, by, G int32
	var bz, bA, H, I, bB, ab, bC, ac, bD, ad, bE, ae, bF, bG, bH, bI int32
	var bJ, J int32
	v = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if K != 0 {
		J = K
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(ah == 1) == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ai != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn11754(m, 20, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = g
	m.StepsLeft = b - 1
	k = Fn7470(m, l0, 401, c+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if am == 258 {
		f = v
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn6638(m, w)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N == 0 {
		goto g
	}
	x = N
r:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ap == 258 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn6638(m, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
g:
	O = 0
	m.StepsLeft = b - 1
	h = Fn7470(m, l0, 89, c+12)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if h == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	y = au
v:
	if y <= 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Q = Fn6265(m, 3566)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	if Q == 0 {
		goto x
	}
	p = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 0
	if base.B2i32(h == z)|base.B2i32(p < z) != 0 {
		A = z
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw <= p {
		A = 0
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+p<<2)))
	A = ay
h:
	m.StepsLeft = b - 1
	l = Fn7643(m, A, 0, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	aB = Fn6581(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 746 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aF = Fn6270(m, aE, l)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= aF {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aI = Fn6273(m, aH, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, R, 8669453)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 524303, S, S)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	H = R
	I = l
k:
	m.StepsLeft = b - 1
	Fn7642(m, I)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = H
B:
	m.StepsLeft = b - 1
	Fn6276(m, h, 3467)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn6276(m, bG, 3565)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	m.StepsLeft = b - 1
	Fn7577(m, k)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
d:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	J = bJ
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return J
o:
	J = 0
	goto f
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ac, 8669453)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, ab, ad, ad)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ae = ac
	goto B
e:
	m.StepsLeft = b - 1
	Fn7577(m, k)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6430(m, G)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
C:
	m.StepsLeft = b - 1
	bx = Fn6638(m, t)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	G = t
	goto e
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bw | 2048
	G = f
	goto e
p:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == -1 {
		goto g
	}
	f = v
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if L != 0 {
		x = L
		goto r
	}
	f = 0
	goto b
s:
	f = 0
	goto b
t:
	if P != -1 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn7577(m, k)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
D:
	f = 0
	goto b
u:
	y = -1
	goto v
w:
	H = O
	I = 0
	goto k
x:
	ab = 524303
	goto l
E:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn6280(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn7642(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6276(m, h, 3467)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b - 1
	d = Fn7470(m, l0, 747, c+12)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d == 0 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aU
H:
	if U == 0 {
		goto I
	}
	if d == 0 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aV
K:
	if V <= 0 {
		e = 1
		goto c
	}
	s = v
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	if base.B2i32(d == B)|base.B2i32(s < B) != 0 {
		j = B
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= s {
		j = 0
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+s<<2)))
	j = aY
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	a0 = Fn6581(m, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 746 {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	a3 = Fn6581(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 746 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = m.G0
	u = a6 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	C = Fn6270(m, a7, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = 0
	if base.B2i32(D == E)|base.B2i32(C < E) != 0 {
		o = E
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a9 <= C {
		o = 0
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+C<<2)))
	o = bb
n:
	m.G0 = u + 16
	if o == 0 {
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bm | 1
	X = o
P:
	bn = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bp = Fn6273(m, bn, bo)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
R:
	Y = 1
	Z = s + Y
	if d == 0 {
		goto S
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = br
T:
	if Z < aa {
		s = Z
		goto L
	}
	e = Y
c:
	m.StepsLeft = b - 1
	Fn6276(m, d, 3560)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e <= 0 {
		f = q
		goto b
	}
U:
	m.StepsLeft = b - 1
	t = Fn7470(m, l0, 748, c+12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if t == 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bv != 258 {
		goto C
	}
	f = t
	goto b
z:
	ab = 524299
	goto l
j:
	T = p + 1
	if y != T {
		p = T
		goto y
	}
	goto E
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aN | 2048
	H = -1
	I = l
	goto k
A:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	goto j
F:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aT == -1 {
		goto U
	}
	f = q
	goto b
G:
	U = -1
	goto H
I:
	e = -1
	goto c
J:
	V = -1
	goto K
M:
	e = -1
	goto c
N:
	e = -1
	goto c
O:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W == 0 {
		goto R
	}
	F = 0
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	n = Fn7643(m, F, bc, bd&16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if n == 0 {
		e = F
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh | 6
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	bj = Fn6273(m, bi, n)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		X = n
		goto P
	}
	m.StepsLeft = b - 1
	Fn7642(m, n)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = F
	goto c
Q:
	e = 0
	goto c
S:
	aa = -1
	goto T
V:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu != -1 {
		f = q
		goto b
	}
	G = q
	goto e
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, c, ae, af, ag, ah, ai, aj, ak, al, am, an, z, ao, A int32
	var h, o, p, ap, aq, ar, f, q, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, B, aC, aD, C, aE, aF, D, aG, E, i, r, s, aH, aI int32
	var aJ, e, t, aK, aL, aM, aN, aO, aP, aQ, aR, F, aS, aT, G, aU int32
	var aV, aW, aX, aY, H, aZ, I, j, u, v, a0, a1, a2, w, a3, a4 int32
	var a5, a6, J, a7, a8, K, L, a9, N, ba, bb, bc, O, bd, P, Q int32
	var k, x, y, be, bf, bg, l, bh, bi, n, bj, R, bk, bl, S, T int32
	var U, V, bm, bn, W, X, bo, Y, Z, bp, aa, ab, bq, ac, d int32
	_ = bk
	g = 0
	ad = m.G0
	c = ad - 320
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ao
n:
	if A <= 0 {
		d = 1
		goto b
	}
	h = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	if base.B2i32(o == p)|base.B2i32(h < p) != 0 {
		f = p
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if ap <= h {
		f = 0
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+h<<2)))
	f = ar
d:
	q = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	m.StepsLeft = b - 1
	as = Fn6354(m, l2, 9050540, c+144)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as <= 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn7737(m, C, l2, l3+2)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	d = 0
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 9059171
	m.StepsLeft = b - 1
	af = Fn6354(m, l2, 9049671, c+176)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9059171
	m.StepsLeft = b - 1
	ah = Fn6354(m, l2, 9018130, c+160)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		d = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ak = Fn7497(m, l2, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak <= 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn6354(m, l2, 9059145, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		d = g
		goto b
	}
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	A = -1
	goto n
s:
	d = 1
	goto b
p:
	d = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9059171
	m.StepsLeft = b - 1
	av = Fn6354(m, l2, 9049695, c+128)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 9059171
	m.StepsLeft = b - 1
	ax = Fn6354(m, l2, 9018189, c+112)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aA = Fn7497(m, l2, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	aC = Fn6354(m, l2, 9059145, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		d = B
		goto b
	}
	goto r
t:
	d = 0
	goto b
u:
	d = 0
	goto b
v:
	d = 0
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aG
x:
	if 0 < E {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ab == 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq
B:
	if q < ac {
		h = q
		goto o
	}
	goto s
w:
	E = -1
	goto x
y:
	i = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	if base.B2i32(r == s)|base.B2i32(i < s) != 0 {
		e = s
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH <= i {
		e = 0
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+i<<2)))
	e = aJ
f:
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	m.StepsLeft = b - 1
	aK = Fn6354(m, l2, 9050555, c+96)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM != 0 {
		goto E
	}
F:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aU = Fn7737(m, G, l2, l3+4)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto g
	}
	d = 0
	goto b
D:
	d = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9059171
	m.StepsLeft = b - 1
	aN = Fn6354(m, l2, 9016457, c+80)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN <= 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aQ = Fn6841(m, l2, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		goto H
	}
	F = 0
	m.StepsLeft = b - 1
	aS = Fn6354(m, l2, 9059145, F)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS <= 0 {
		d = F
		goto b
	}
	goto F
G:
	d = 0
	goto b
H:
	d = 0
	goto b
g:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9059171
	m.StepsLeft = b - 1
	aX = Fn6354(m, l2, 9050186, c - -64)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H == 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aZ
K:
	if I <= 0 {
		goto c
	}
	j = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = 0
	if base.B2i32(u == v)|base.B2i32(j < v) != 0 {
		w = v
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a0 <= j {
		w = 0
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	w = a2
h:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	a3 = Fn6354(m, l2, 9018204, c+48)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		goto M
	}
	m.StepsLeft = b - 1
	a5 = Fn6841(m, l2, w)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < a5 {
		goto N
	}
	d = 0
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ba == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9059171
	m.StepsLeft = b - 1
	bb = Fn6354(m, l2, 9050245, c+32)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb <= 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bd
Q:
	if P <= 0 {
		goto i
	}
	Q = 0
	k = Q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = 0
	if base.B2i32(x == y)|base.B2i32(k < y) != 0 {
		l = y
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if be <= k {
		l = 0
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+k<<2)))
	l = bg
j:
	m.StepsLeft = b - 1
	bh = Fn6581(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn6574(m, bh)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = c + 192
	m.StepsLeft = b - 1
	bk = Fn6580(m, R, 128, l, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	S = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if n != 0 {
		goto S
	}
	T = S
T:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = T
	*(*int32)(unsafe.Add(a, uint32(c+16))) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	if n != 0 {
		goto U
	}
	U = 9059171
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if n != 0 {
		goto W
	}
	V = 9059171
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	m.StepsLeft = b - 1
	bm = Fn6354(m, l2, 9026707, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm <= 0 {
		d = Q
		goto b
	}
	W = k + 1
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bo
Z:
	if W < Y {
		k = W
		goto R
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == 0 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bp
ab:
	if t < aa {
		i = t
		goto C
	}
	goto z
I:
	d = 0
	goto b
J:
	I = -1
	goto K
M:
	d = 0
	goto b
N:
	J = 0
	m.StepsLeft = b - 1
	a7 = Fn6354(m, l2, 9059145, J)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 <= 0 {
		d = J
		goto b
	}
	K = j + 1
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L == 0 {
		goto ac
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a9
ad:
	if N <= K {
		goto c
	}
	j = K
	goto L
ac:
	N = -1
	goto ad
O:
	d = 0
	goto b
P:
	P = -1
	goto Q
S:
	T = 8989451
	goto T
U:
	U = 8989603
	goto V
W:
	V = n
	goto X
Y:
	Y = -1
	goto Z
aa:
	aa = -1
	goto ab
A:
	ac = -1
	goto B
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, Q, c, R, k, S, i, T, U, r, V, s, l, W, X, Y int32
	var t, Z, g, n, aa, ab, ac, o, ad, ae, u, af, ag, ah, ai, aj int32
	var v, ak, al, am, an, ao, w, ap, x, p, aq, ar, y, as, at, z int32
	var au, av, A, aw, B, ax, ay, az, aA, aB, C, aC, aD, aE, D, aF int32
	var E, aG, aH, aI, q, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, F int32
	var f, aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, H, a2, I, j, a3 int32
	var J, K, a4, a5, a6, a7, L, a8, a9, ba, N, bb, O, d, e, bc int32
	var bd, be, bf, bg int32
	var P, bh, bi int64
	h = 0
	Q = m.G0
	c = Q - 224
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+216)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+220)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+204)) = h
	if l5 == h {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(l5)))
	k = R
h:
	S = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	i = *(*int32)(unsafe.Add(b, uint32(S)+72))
	if i == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if s == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(s)+108))
	if x != 0 {
		goto k
	}
l:
	if k == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(b, uint32(k)))
	az = *(*int32)(unsafe.Add(b, uint32(i)))
	if az != 1172 {
		goto n
	}
	C = 1172
o:
	m.StepsLeft = a - 1
	aC = Fn7581(m, c+32, ay, C)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+8)))
	if aI&4 != 0 {
		goto q
	}
	q = -1
r:
	if l1 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	aK = Fn6571(m, aJ)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn8041(m, l1, aK, q, 0)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto e
	}
	d = 0
	e = 0
b:
	bc = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	Fn11760(m, bc, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+204))
	m.StepsLeft = a - 1
	Fn11760(m, d, be, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.G0 = c + 224
	m.StepsLeft = a
	return bg
g:
	k = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 217, r, r)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		d = 0
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	O = 0
	d = O
	e = O
	goto b
d:
	F = 0
	m.StepsLeft = a - 1
	f = Fn6595(m, l4, c+212, l0)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f <= 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	aY = Fn7612(m, l5, 0, c+204, aX, f)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+204))
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = I
	m.StepsLeft = a - 1
	j = Fn11754(m, I, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if j != 0 {
		goto u
	}
	K = 0
v:
	if K == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	a4 = Fn7612(m, l5, j, c+208, J, f)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	Fn6431(m, l3, j, a9)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = 0
	bb = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	*(*int32)(unsafe.Add(b, uint32(l3)+12)) = N | bb&-16 | 8
	d = N
	e = f
	goto b
j:
	l = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	if l != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 217, t, t)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
A:
	g = c + 160
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = 128
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(b, uint32(g))) = 8745324
	n = c + 12
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = 0
	P = 0
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = P
	*(*int64)(unsafe.Add(b, uint32(n))) = P
	aa = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+196)) = aa
	bh = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+188)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(c)+12))
	*(*int64)(unsafe.Add(b, uint32(c)+180)) = bi
	m.StepsLeft = a - 1
	ab = Fn8430(m, l, g)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+176))
	if o == 0 {
		goto B
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 32
	m.StepsLeft = a - 1
	ag = Fn8038(m, c+220, c+12, o)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 786691, v, v)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
y:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if W&49648 != 0 {
		goto A
	}
	goto z
B:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 198, u, u)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
f:
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 32
	m.StepsLeft = a - 1
	al = Fn8038(m, c+216, c+12, o)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 786691, w, w)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = a - 1
	p = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l5, l0, l4, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if p == 1 {
		goto C
	}
	y = 0
	if p <= y {
		goto D
	}
	if p != 2 {
		goto d
	}
	goto l
C:
	ar = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = ar
	goto c
D:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524294, z, z)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = 0
	e = y
	goto b
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, A, 8409666)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 217, B, B)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = 0
	e = A
	goto b
n:
	aA = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(b, uint32(aA)))
	C = aB
	goto o
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, D, 8409666)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 198, E, E)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = 0
	e = D
	goto b
q:
	q = 5
	goto r
e:
	if l2 == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	aP = Fn6571(m, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aR = Fn8041(m, l2, aP, q, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto d
	}
	d = 0
	e = 0
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 786691, G, G)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = F
	e = 0
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524294, H, H)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = F
	e = f
	goto b
u:
	K = J
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	d = j
	e = f
	goto b
x:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8409666)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524294, L, L)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = j
	e = f
	goto b
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a5, c, y, a6, U, r, z, A, V, W, a7, X, a8, Y, B int32
	var a9, d, ba, f, g, Z, bb, aa, j, bc, ab, bd, ac, be, ad, bf int32
	var ae, bg, af, bh, ag, bi, ah, bj, ai, bk, aj, bl, ak, bm, al, bn int32
	var am, bo, an, bp, bq, br, ao, bs, bt, ap, aq, s, C, t, D, ar int32
	var E, as, F, l, G, H, at, au, av, bu, aw, bv, ax, I, bw, e int32
	var bx, h, i, ay, by, az, k, bz, aA, bA, aB, bB, aC, bC, aD, bD int32
	var aE, bE, aF, bF, aG, bG, aH, bH, aI, bI, aJ, bJ, aK, bK, aL, bL int32
	var aM, bM, bN, bO, aN, bP, bQ, aO, J, aP, aQ, bR, bS, bT, aR, aS int32
	var aT, bU, bV, bW, bX, aU, u, n, o, bY, bZ, b0, aV, p, aW, aX int32
	var b1, aY, b2, b3, K, b4, b5, b6, L, v, b7, b8, b9, ca, w int32
	var N, q, aZ, a0, O, x, P, Q, cb, cc, a1, cd, ce, a2, cf, cg int64
	var ch, ci, R, cj, ck, cl, S, cm, a3, cn, co, cp, cq, a4, cr, cs int64
	var ct, cu int64
	T = 0
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	N = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	y = int32(uint32(l3) >> 4)
	q = N + base.I64_extend_i32_u(y)
	if base.B2i32(y == T)|base.B2i32(4294967295 < uint64(q)) != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 == 0 {
		goto d
	}
	U = base.I32_clz(int32(uint32(base.I32_wrap_i64(q)) >> 1))
	r = 32 - U
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(z) < uint32(r) {
		goto g
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aq != 0 {
		goto i
	}
	w = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
c:
	o = l3 & 15
	if o != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = q
	w = 1
	goto b
i:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, l2, y, bU, bV+1, l0+120, aq, l0+136)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aU = l3 & -16
	u = l1 + aU
	n = l2 + aU
	goto c
d:
	aZ = N + 1
	if uint64(q) < uint64(aZ) {
		u = l1
		n = l2
		goto c
	}
	C = l1
	D = l2
	O = N
	P = aZ
	s = C
	t = D
	a0 = O
	x = P
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0&1 == 0 {
		J = 0
		goto e
	}
	ar = 0
	E = -1
	Q = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	F = ar - as
	if Q&2 == 0 {
		ar = F
		E = E - as
		Q = int64(uint64(Q) >> 1)
		goto m
	}
	l = 0 - F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) <= uint32(G) {
		J = l
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(H) <= uint32(l) {
		goto n
	}
o:
	ax = E + G
	I = G << 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = bw + I
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	h = 1
	i = e + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	by = ay << (uint(h) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(by)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	k = 7
	bz = az<<(uint(h)%32) | int32(uint32(ay)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bz)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	bA = aA<<(uint(h)%32) | int32(uint32(az)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bB = aB<<(uint(h)%32) | int32(uint32(aA)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	bC = aC<<(uint(h)%32) | int32(uint32(aB)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(bC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	bD = aD<<(uint(h)%32) | int32(uint32(aC)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(bD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	bE = aE<<(uint(h)%32) | int32(uint32(aD)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(bE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bF = aF<<(uint(h)%32) | int32(uint32(aE)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	bG = aG<<(uint(h)%32) | int32(uint32(aF)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	bH = aH<<(uint(h)%32) | int32(uint32(aG)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(bH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	bI = aI<<(uint(h)%32) | int32(uint32(aH)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(bI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bJ = aJ<<(uint(h)%32) | int32(uint32(aI)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bK = aK<<(uint(h)%32) | int32(uint32(aJ)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(bK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bL = aL<<(uint(h)%32) | int32(uint32(aK)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bM = aM<<(uint(h)%32) | int32(uint32(aL)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bO = bN<<(uint(h)%32) | int32(uint32(aM)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bO)
	aN = e + 31
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bQ = bP ^ int32(uint32(bx)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bQ)
	aO = ax + 1
	if aO != 0 {
		ax = aO
		I = I + 16
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	J = l
e:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aP == 0 {
		goto f
	}
	aQ = aP + J<<4
	cb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	a1 = cb ^ cc
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = a1
	cd = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	a2 = cd ^ ce
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = a2
	cf = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cf ^ a1
	cg = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cg ^ a2
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32, int32, int32))(m, c, c, bR)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(c)))
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	R = ch ^ ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = R ^ cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	S = ck ^ cl
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = S ^ cm
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(t))) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	aR = 16
	aS = t + aR
	aT = s + aR
	a3 = x + 1
	if uint64(a3) <= uint64(q) {
		C = aT
		D = aS
		O = x
		P = a3
		s = C
		t = D
		a0 = O
		x = P
		goto l
	}
	u = aT
	n = aS
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(A) <= uint32(r) {
		goto q
	}
r:
	Y = U + z - 32
	B = z << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = a9 + B
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	f = 1
	g = d + 16
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	bb = Z << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bb)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	j = 7
	bc = aa<<(uint(f)%32) | int32(uint32(Z)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(bc)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	bd = ab<<(uint(f)%32) | int32(uint32(aa)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(bd)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	be = ac<<(uint(f)%32) | int32(uint32(ab)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(be)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bf = ad<<(uint(f)%32) | int32(uint32(ac)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(bf)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	bg = ae<<(uint(f)%32) | int32(uint32(ad)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bg)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	bh = af<<(uint(f)%32) | int32(uint32(ae)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(bh)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bi = ag<<(uint(f)%32) | int32(uint32(af)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bi)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	bj = ah<<(uint(f)%32) | int32(uint32(ag)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(bj)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	bk = ai<<(uint(f)%32) | int32(uint32(ah)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(bk)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	bl = aj<<(uint(f)%32) | int32(uint32(ai)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(bl)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bm = ak<<(uint(f)%32) | int32(uint32(aj)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bm)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bn = al<<(uint(f)%32) | int32(uint32(ak)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bn)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bo = am<<(uint(f)%32) | int32(uint32(al)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bo)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bp = an<<(uint(f)%32) | int32(uint32(am)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	br = bq<<(uint(f)%32) | int32(uint32(an)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(br)
	ao = d + 31
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bt = bs ^ int32(uint32(ba)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bt)
	ap = Y + 1
	if ap != 0 {
		Y = ap
		B = B + 16
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	goto h
q:
	V = 4
	W = A + (r-A)&60 + V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	X = Fn11757(m, a7, W<<(uint(V)%32), 9059171, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if X == 0 {
		w = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = X
	goto r
a:
	m.StepsLeft = b
	return 0
t:
	w = 0
	goto b
f:
	goto t
n:
	at = 0
	au = 4
	av = H + (at-(F+H))&-4 + au
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = av
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	aw = Fn11757(m, bu, av<<(uint(au)%32), 9059171, at)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aw
	goto o
j:
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	co = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = cn ^ co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cp ^ cq
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32, int32, int32))(m, l0+120, c, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aV = 0
	if o != 1 {
		goto u
	}
	v = aV
v:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(n+v))) = uint8(b9)
w:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(c))) = a4
	if o != 0 {
		goto x
	}
y:
	ca = 128
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(ca)
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	cs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = cr ^ cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cu = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ct ^ cu
	goto k
u:
	p = aV
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = n + p
	aX = p + c
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = u + p
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	b3 = b1 ^ b2
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(b3)
	K = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+K))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+K))))
	b6 = b4 ^ b5
	*(*uint8)(unsafe.Add(a, uint32(aW+K))) = uint8(b6)
	L = p + 2
	if l3&14 != L {
		p = L
		goto z
	}
	if l3&1 == 0 {
		goto w
	}
	v = L
	goto v
x:
	base.MemoryCopy(m, c, n, o)
	goto y
}
func Fn9720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ad, i, ae, af, n, ag, ah, ai, aj, E, ak, al, am, F, an int32
	var ao, ap, G, aq, ar, as, at, o, v, au, H, av, aw, ax, ay, az int32
	var aA, aB, w, c, aC, I, aD, aE, J, aF, aG, K, aH, aI, L, q int32
	var k, aJ, N, O, aK, x, P, Q, R, S, T, aL, aM, j, aN, y int32
	var g, aO, aP, aQ, U, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, z, a3, A, r, s, V, l, h, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, B, bj, W, X, d, e, bk, Y int32
	var C, D, t, u, bl, Z, aa, ab, bm, p int32
	var ac, bn, bo, bp int64
	f = 0
	ad = m.G0
	i = ad - 80
	m.G0 = i
	m.StepsLeft = a - 1
	ae = Fn9721(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		p = f
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if ar != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	c = Fn8667(m, n)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if base.B2i32(I == 0)|base.B2i32(c == I) != 0 {
		goto l
	}
	J = 154
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659456)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, J, K, K)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = c
	u = f
d:
	m.StepsLeft = a - 1
	Fn6420(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = t
	aa = u
	ab = 0
n:
	m.StepsLeft = a - 1
	Fn11760(m, aa, Z, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = ab
c:
	m.G0 = i + 80
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
h:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if ag != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659456)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 114, E, E)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = f
	goto c
q:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659456)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 150, F, F)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = f
	goto c
o:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ah != 0 {
		goto q
	}
	goto p
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659456)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, G, G)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = f
	goto c
e:
	if Y != 0 {
		Z = C
		aa = D
		ab = 1
		goto n
	}
	t = C
	u = D
	goto d
j:
	as = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(i)+76)) = l2
	o = i + 32
	*(*int64)(unsafe.Add(b, uint32(o)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = i + 76
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(o))) = 8656227
	v = i + 12
	*(*int32)(unsafe.Add(b, uint32(v)+16)) = 0
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = ac
	*(*int64)(unsafe.Add(b, uint32(v))) = ac
	au = *(*int32)(unsafe.Add(b, uint32(i)+28))
	*(*int32)(unsafe.Add(b, uint32(i)+68)) = au
	bn = *(*int64)(unsafe.Add(b, uint32(i)+20))
	*(*int64)(unsafe.Add(b, uint32(i)+60)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(i)+12))
	*(*int64)(unsafe.Add(b, uint32(i)+52)) = bo
	H = 0
	m.StepsLeft = a - 1
	av = Fn8672(m, n, o)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		w = H
		goto f
	}
	m.StepsLeft = a - 1
	ax = Fn8669(m, n, at, as)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		w = H
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(i)+76))
	m.StepsLeft = a - 1
	aA = Fn8670(m, n, l1, 0, az)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = base.B2i32(aA != 0)
f:
	Y = w
	C = 0
	D = f
	goto e
k:
	t = 0
	u = f
	goto d
g:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if aI != 0 {
		goto r
	}
	q = f
s:
	m.StepsLeft = a - 1
	k = Fn11755(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if k == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aM = m.G0
	j = aM - 16
	m.G0 = j
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = q
	aN = 0
	*(*uint8)(unsafe.Add(b, uint32(j)+11)) = uint8(aN)
	if x != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = 16777216
	y = base.I32_div_s(aL, int32(8))
	m.StepsLeft = a - 1
	g = Fn8666(m, N)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	if O == 1 {
		goto x
	}
y:
	U = j - y + 8
	m.StepsLeft = a - 1
	aR = Fn8669(m, g, U, y)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		d = g
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	aT = Fn8669(m, g, P, Q)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		d = g
		e = f
		goto b
	}
	if T != 0 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	aX = Fn8669(m, g, R, S)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		d = g
		e = f
		goto b
	}
	if q != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	a1 = Fn8670(m, g, k, 0, c)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		d = g
		e = f
		goto b
	}
	if uint32(l2) < uint32(c) {
		goto D
	}
	z = c
E:
	if z != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	Fn7028(m, g)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if uint32(l2) <= uint32(c) {
		goto H
	}
	A = c
	r = l2 - c
	s = 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 16711935
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = base.I32_rotr(s, int32(24))&V | base.I32_rotr(s&V, int32(8))
	l = 0
	m.StepsLeft = a - 1
	h = Fn8666(m, N)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if h == 0 {
		goto J
	}
	if base.B2i32(O != 1) == 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	a7 = Fn8669(m, h, U, y)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		d = h
		e = l
		goto b
	}
	m.StepsLeft = a - 1
	a9 = Fn8669(m, h, P, Q)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		d = h
		e = l
		goto b
	}
	if T != 0 {
		goto M
	}
N:
	m.StepsLeft = a - 1
	bd = Fn8669(m, h, R, S)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		d = h
		e = l
		goto b
	}
	if q != 0 {
		goto O
	}
P:
	m.StepsLeft = a - 1
	bh = Fn8670(m, h, k, 0, c)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		d = h
		e = l
		goto b
	}
	if uint32(r) < uint32(c) {
		goto Q
	}
	B = c
R:
	if B != 0 {
		goto S
	}
T:
	m.StepsLeft = a - 1
	Fn7028(m, h)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	W = 1
	X = A + c
	if uint32(X) < uint32(l2) {
		A = X
		r = r - c
		s = s + W
		goto I
	}
	d = 0
	e = W
b:
	m.StepsLeft = a - 1
	Fn7028(m, d)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.G0 = j + 16
	Y = e
	C = c
	D = k
	goto e
l:
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aD != 0 {
		goto g
	}
	aE = base.I32_div_u_s(l2, c)
	bp = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+12)))
	if int64(uint64(base.I64_extend_i32_u(aE))>>(uint(bp)%64)) == 0 {
		goto g
	}
	J = 105
	goto m
r:
	L = l2 << 3
	q = base.I32_rotr(L&16711928, int32(8)) | base.I32_rotr(L, int32(24))&16711935
	goto s
t:
	t = c
	u = 0
	goto d
u:
	base.MemoryCopy(m, k, aK, x)
	goto v
w:
	d = 0
	e = f
	goto b
x:
	m.StepsLeft = a - 1
	aP = Fn8669(m, g, k, x)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = g
		e = f
		goto b
	}
	goto y
z:
	m.StepsLeft = a - 1
	aV = Fn8669(m, g, j+11, 1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		d = g
		e = f
		goto b
	}
	goto A
B:
	m.StepsLeft = a - 1
	aZ = Fn8669(m, g, j+12, 4)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		d = g
		e = f
		goto b
	}
	goto C
D:
	z = l2
	goto E
F:
	base.MemoryCopy(m, l1, k, z)
	goto G
H:
	d = 0
	e = 1
	goto b
J:
	d = 0
	e = l
	goto b
K:
	m.StepsLeft = a - 1
	a5 = Fn8669(m, h, k, c)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		d = h
		e = l
		goto b
	}
	goto L
M:
	m.StepsLeft = a - 1
	bb = Fn8669(m, h, j+11, 1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		d = h
		e = l
		goto b
	}
	goto N
O:
	m.StepsLeft = a - 1
	bf = Fn8669(m, h, j+12, 4)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		d = h
		e = l
		goto b
	}
	goto P
Q:
	B = r
	goto R
S:
	base.MemoryCopy(m, A+l1, k, B)
	goto T
}
func Fn9761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, as, c, f, at, au, y, av, u, aw, ax, ay, z, az, aA, aB int32
	var aC, A, aD, aE, aF, B, aG, l, n, o, C, D, aH, g, aI, aJ int32
	var aK, E, aL, v, aM, aN, aO, F, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, G, aZ, a0, H, I, J, K, a1, a2, j, L, a3, N, O int32
	var a4, P, Q, R, a5, a6, p, a7, q, a8, a9, ba, bb, bc, bd, be int32
	var bf, S, T, U, bg, V, W, bh, X, Y, Z, aa, bi, bj, ab, h int32
	var bk, bl, bm, bn, ac, bo, r, i, w, s, x, ad, ae, af, ag, t int32
	var bp, bq, br, ah, bs, bt, bu, ai, bv, bw, bx, by, bz, bA, bB, aj int32
	var bC, ak, bD, k, bE, bF, d, al, am, bG, an, ao, ap, aq, bH, bI int32
	var ar, bJ, bK int64
	_ = bE
	e = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(f) < uint32(l1) {
		goto g
	}
	if l3 != 0 {
		goto h
	}
	u = 29
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(aw) < uint32(u) {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aA {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 185, B, B)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = e
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != 0 {
		goto m
	}
n:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(bI == 1)
g:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 181, y, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	u = l4
	goto i
j:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 195, z, z)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = e
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o != 0 {
		goto o
	}
	H = l
	I = f
	J = n
p:
	r = H
	i = e
	w = I
	s = J
d:
	x = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ae = ad + x
	if uint32(ae) <= uint32(x) {
		goto q
	}
	af = ae
r:
	if ad != 0 {
		goto s
	}
	ag = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ag
	m.StepsLeft = b - 1
	t = Fn9767(m, l0, c+8, w, s, r, l2)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if base.B2i32(uint32(s) <= uint32(t))&base.B2i32(uint32(t) <= uint32(r)) == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l3 != 0 {
		goto v
	}
	ai = 10914368
w:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, bt, t, bu, i, ai, u)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9768(m, l0, by, t)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if bw == 0 {
		goto x
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ak
	bD = m.G0
	k = bD - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	ar = 1000000000
	m.StepsLeft = b - 1
	bE = Fn23525(m, 0, ar, k+8)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bK = base.I64_div_u_s(bJ, ar)
	m.G0 = k + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bK
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bF
	d = i
	goto b
l:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 192, A, A)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = e
	goto b
y:
	K = c + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = a3
A:
	m.StepsLeft = b - 1
	O = Fn11564(m, N, 6)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if O == 0 {
		h = e
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Q == 0 {
		goto c
	}
	R = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, P, R, R, a5, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn11754(m, p, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a9, q, 0, ba, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == p {
		goto B
	}
	m.StepsLeft = b - 1
	Fn11758(m, q, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	S = 4
	T = O + S
	U = j + 8
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	V = bg + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	*(*int32)(unsafe.Add(a, uint32(U|S))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W == 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bh
D:
	Y = *(*int32)(unsafe.Add(a, _consts[54]))
	if Y != 0 {
		aa = Y
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	if Z != 0 {
		aa = Z
		goto f
	}
	ab = 0
E:
	h = ab
e:
	m.G0 = j + 16
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(bk) <= uint32(h) {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 190, ac, ac)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = h
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if D != 0 {
		goto H
	}
	if C == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	H = a0 + l
	I = int32(uint32(f)>>1) + f
	J = n + o
	goto p
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, C, 0, f, o, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	v = Fn11754(m, g, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if v == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aQ, v, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == g {
		goto K
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 190, G, G)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = g
	goto b
I:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 190, E, E)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = e
	goto b
J:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 190, F, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = g
	goto b
K:
	r = l
	i = g
	w = f
	s = n
	goto d
z:
	N = 0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	h = p
	goto e
C:
	X = 0
	goto D
f:
	m.StepsLeft = b - 1
	bi = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, X, K, o, a1, U, 8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ab = bi
	goto E
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(h) <= uint32(bl) {
		r = l
		i = h
		w = f
		s = n
		goto d
	}
	goto G
q:
	af = x
	goto r
s:
	ag = af
	goto t
u:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 189, ah, ah)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = i
	goto b
v:
	ai = l3
	goto w
x:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8668961)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 188, aj, aj)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = i
	goto b
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am == 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bG
M:
	ao = *(*int32)(unsafe.Add(a, _consts[56]))
	if ao == 0 {
		goto N
	}
	aq = ao
O:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32, int32))(m, an, al, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
P:
	goto n
L:
	an = 0
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, _consts[57]))
	if ap == 0 {
		goto P
	}
	aq = ap
	goto O
}
func Fn9892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d6, h, d7, x, d8, d9, q, ea, eb, bN, ec, ed, ee, bO, ef int32
	var eg, eh, bP, ei, ej, ek, bQ, el, bR, em, en, y, S, bS, bT, bU int32
	var eo, bV, ep, bW, eq, bX, er, es, et, eu, T, U, V, bY, ev, d int32
	var z, i, ew, A, ex, bZ, ey, ez, eA, eB, W, n, b0, X, Y, Z int32
	var eC, b1, eD, aa, B, b2, b3, b4, ab, b5, b6, ac, ad, b7, b8, ae int32
	var af, b9, ag, ah, ca, ai, aj, cb, cc, cd, ce, cf, cg, ch, ci, eE int32
	var ak, cj, ck, al, cl, am, an, cm, ao, ap, cn, aq, ar, co, cp, as int32
	var at, au, av, eF, cq, eG, aw, C, cr, cs, ct, ax, cu, cv, ay, az int32
	var cw, cx, aA, aB, cy, aC, aD, cz, aE, aF, cA, cB, cC, cD, cE, cF int32
	var cG, cH, eH, aG, cI, cJ, aH, cK, aI, aJ, cL, aK, aL, cM, aM, aN int32
	var cN, cO, aO, aP, aQ, aR, eI, cP, eJ, aS, D, cQ, cR, cS, aT, cT int32
	var cU, aU, aV, cV, cW, aW, aX, cX, aY, aZ, cY, a0, a1, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, eK, a2, c7, c8, a3, c9, a4, a5, da, a6, a7 int32
	var db, a8, a9, dc, dd, ba, bb, bc, bd, eL, de, eM, be, E, df, dg int32
	var dh, bf, di, dj, bg, bh, dk, dl, bi, bj, dm, bk, bl, dn, bm, bn int32
	var do, dp, dq, dr, ds, dt, du, dv, eN, bo, dw, dx, bp, dy, bq, br int32
	var dz, bs, bt, dA, bu, bv, dB, dC, bw, r, dD, dE, bx, F, eO, G int32
	var dF, H, dG, dH, eP, dI, eQ, dJ, dK, I, by, dL, J, bz, eR, eS int32
	var dM, eT, dN, dO, o, eU, dP, K, dQ, l, eV, k, eW, eX, eY, eZ int32
	var e0, e1, dR, e2, c, e3, bA, e4, e, bB, e5, bC, e6, e7, e8, e9 int32
	var fa, dS, bD, fb, fc, fd, f, fe, bE, ff, bF, fg, fh, fi, fj, fk int32
	var dT, bG, fl, fm, fn, fo, fp, fq, s, fr, j, fs, dU, ft, fu, fv int32
	var t, dV, dW, bH, L, fw, N, dX, O, dY, dZ, fx, d0, fy, d1, d2 int32
	var P, bI, d3, Q, R, u, fz, fA, fB, d4, fC, g, fD, bJ, fE, bK int32
	var fF, fG, fH, fI, fJ, d5, bL, fK, fL, fM, fN, fO, bM, fP, v, w int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd int64
	_, _ = fo, fN
	p = 0
	d6 = m.G0
	h = d6 - 16
	m.G0 = h
	if l1&7 == p {
		goto u
	}
	if l1&4 == 0 {
		y = 1
		goto i
	}
	if l2 == 1 {
		goto v
	}
	m.StepsLeft = b - 1
	em = Fn7265(m, l0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	y = base.B2i32(em != 0)
i:
	S = 0
	bS = base.B2i32(l1&2 == S)
	if bS|base.B2i32(y == S) == S {
		goto w
	}
	U = y & bS
x:
	if l1&1 == 0 {
		K = U
		goto j
	}
	if U == 0 {
		w = p
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	bY = h + 8
	if bY != 0 {
		goto y
	}
z:
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 0 {
		K = V
		goto j
	}
	z = h + 12
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	m.StepsLeft = b - 1
	i = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if i != 0 {
		goto A
	}
	dP = p
B:
	K = base.B2i32(dP != 0)
j:
	dQ = 3
	if l1&dQ != dQ {
		goto C
	}
	if K == 0 {
		w = p
		goto c
	}
	l = 0
	eV = m.G0
	k = eV - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eW == l {
		v = l
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eX == 0 {
		v = l
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if eY == 0 {
		v = l
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if eZ == 0 {
		v = l
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn7262(m, e0, k+12, k+8)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	c = Fn11755(m, 100, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if c != 0 {
		goto D
	}
E:
	if c == 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fc == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8866408
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8823271
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432445
	fd = m.G0
	f = fd - 32
	m.G0 = f
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fe != 0 {
		goto F
	}
	dT = 0
G:
	m.StepsLeft = b - 1
	Fn1120(m, f+12)
	a = m.M
	b = m.StepsLeft
	bG = c + dT*20
	fl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bG)+32)) = fl
	f4 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = f5
	m.G0 = f + 32
	fm = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c+16, fm)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
l:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	s = Fn6440(m, fq)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	j = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if j == 0 {
		goto H
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	fu = Fn7281(m, s, l0, ft, j)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		Q = s
		R = j
		u = 0
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		goto I
	}
	dV = 0
J:
	if dV == 0 {
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bH != 0 {
		goto L
	}
	L = 1
M:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bH != fw {
		P = L
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dX < N {
		P = L
		goto f
	}
	if dX <= N {
		goto N
	}
O:
	if bH != 0 {
		goto P
	}
	d2 = -1
Q:
	P = d2
f:
	bI = P
m:
	Q = s
	R = j
	u = base.B2i32(bI == 0)
e:
	m.StepsLeft = b - 1
	Fn6511(m, R)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6444(m, Q)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fB == 0 {
		goto n
	}
	if u == 1 {
		goto R
	}
	d4 = 8617432
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	fC = m.G0
	g = fC - 32
	m.G0 = g
	fD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fD != 0 {
		goto T
	}
	d5 = 0
U:
	m.StepsLeft = b - 1
	Fn1120(m, g+12)
	a = m.M
	b = m.StepsLeft
	bL = c + d5*20
	fK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(bL)+32)) = fK
	gc = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = gd
	m.G0 = g + 32
	fL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	fN = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c+16, fL)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bM = 8689694
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
n:
	m.StepsLeft = b - 1
	Fn6283(m, c)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	v = u
d:
	m.G0 = k + 16
	w = base.B2i32(v != 0)
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return w
u:
	w = 1
	goto c
v:
	d7 = m.G0
	x = d7 - 16
	m.G0 = x
	m.StepsLeft = b - 1
	d8 = Fn7264(m, l0, x+12)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto V
	}
	bR = 0
W:
	m.G0 = x + 16
	y = base.B2i32(bR != 0)
	goto i
a:
	m.StepsLeft = b
	return 0
V:
	q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if q&1 != 0 {
		goto X
	}
Y:
	if q&8 != 0 {
		goto Z
	}
aa:
	if q&128 != 0 {
		goto ab
	}
ac:
	if q&256 != 0 {
		goto ad
	}
ae:
	bR = base.B2i32(q == 0)
	goto W
X:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8411973)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = b - 1
	Fn11752(m, 5, 117, bN, bN)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8411973)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = b - 1
	Fn11752(m, 5, 120, bO, bO)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8411973)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bP = 0
	m.StepsLeft = b - 1
	Fn11752(m, 5, 126, bP, bP)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8411973)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn11752(m, 5, 103, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto ae
w:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bT
	bU = h + 12
	if bU != 0 {
		goto af
	}
ag:
	bV = 0
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ep == bV {
		T = bV
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l0 != 0 {
		goto ah
	}
	bX = 0
ai:
	if bX != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	et = Fn7266(m, l0, bW)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	T = et
o:
	U = base.B2i32(T != 0)
	goto x
af:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eo
	goto ag
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bX = base.B2i32(3 < eq)
	goto ai
aj:
	m.StepsLeft = b - 1
	er = Fn7267(m, l0, bW, h+8)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	T = er
	goto o
y:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ev
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto ak
	}
	W = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == W {
		o = W
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b0 == 0 {
		goto al
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = bc - 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eL&4 != 0 {
		goto am
	}
	if bc == 0 {
		goto an
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(eN+bd<<2)))
	dw = 0
	dx = 16
	bp = int32(uint32(bo) >> (uint(dx) % 32))
	if bp != 0 {
		goto ao
	}
	dy = dw
ap:
	if bp != 0 {
		goto aq
	}
	bq = bo
ar:
	br = int32(uint32(bq) >> 8)
	if br != 0 {
		goto as
	}
	dz = 0
at:
	if br != 0 {
		goto au
	}
	bs = bq
av:
	bt = int32(uint32(bs) >> 4)
	if bt != 0 {
		goto aw
	}
	dA = 0
ax:
	if bt != 0 {
		goto ay
	}
	bu = bs
az:
	bv = int32(uint32(bu) >> 2)
	if bv != 0 {
		goto aA
	}
	dB = 0
aB:
	if bv != 0 {
		goto aC
	}
	dC = bu
aD:
	bw = bd<<5 | base.B2i32(bo != dw) | dy | dz | dA | dB + base.B2i32(1 < uint32(dC))
p:
	o = base.B2i32(bw == b0)
b:
	m.StepsLeft = b - 1
	Fn6511(m, i)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dP = o
	goto B
g:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if base.B2i32(J == bz)|base.B2i32(d == bz) != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	eR = Fn6528(m, d, 45600040)
	a = m.M
	b = m.StepsLeft
	if eR < 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	eS = Fn6528(m, d, J)
	a = m.M
	b = m.StepsLeft
	if eS < 0 {
		goto aG
	}
	dM = 32
aH:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	dN = dM | eT
aI:
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	dO = 0
aJ:
	o = base.B2i32(dO != 0)
	goto b
aK:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto aL
	}
	dD = 0
aM:
	if dD == 0 {
		goto aN
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bx != 0 {
		goto aO
	}
	F = 1
aP:
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bx != eO {
		I = F
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dF < G {
		I = F
		goto h
	}
	if dF <= G {
		goto aQ
	}
aR:
	if bx != 0 {
		goto aS
	}
	dK = -1
aT:
	I = dK
h:
	by = I
q:
	if by < 0 {
		goto aU
	}
	dL = A
aV:
	J = dL
	goto g
ak:
	if l0 == 0 {
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bZ = ex
aX:
	if bZ == 0 {
		J = A
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ey == 0 {
		J = A
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	eA = Fn6469(m, i, 45600040, ez)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA != 0 {
		goto aK
	}
	o = 0
	goto b
aW:
	bZ = 0
	goto aX
al:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = Y - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if eC&4 != 0 {
		goto aY
	}
	if Y == 0 {
		goto aZ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(eE+Z<<2)))
	cj = 0
	ck = 16
	al = int32(uint32(ak) >> (uint(ck) % 32))
	if al != 0 {
		goto a0
	}
	cl = cj
a1:
	if al != 0 {
		goto a2
	}
	am = ak
a3:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto a4
	}
	cm = 0
a5:
	if an != 0 {
		goto a6
	}
	ao = am
a7:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto a8
	}
	cn = 0
a9:
	if ap != 0 {
		goto ba
	}
	aq = ao
bb:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto bc
	}
	co = 0
bd:
	if ar != 0 {
		goto be
	}
	cp = aq
bf:
	as = Z<<5 | base.B2i32(ak != cj) | cl | cm | cn | co + base.B2i32(1 < uint32(cp))
r:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = au - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eF&4 != 0 {
		goto bg
	}
	if au == 0 {
		goto bh
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(eH+av<<2)))
	cI = 0
	cJ = 16
	aH = int32(uint32(aG) >> (uint(cJ) % 32))
	if aH != 0 {
		goto bi
	}
	cK = cI
bj:
	if aH != 0 {
		goto bk
	}
	aI = aG
bl:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto bm
	}
	cL = 0
bn:
	if aJ != 0 {
		goto bo
	}
	aK = aI
bp:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto bq
	}
	cM = 0
br:
	if aL != 0 {
		goto bs
	}
	aM = aK
bt:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto bu
	}
	cN = 0
bv:
	if aN != 0 {
		goto bw
	}
	cO = aM
bx:
	aO = av<<5 | base.B2i32(aG != cI) | cK | cL | cM | cN + base.B2i32(1 < uint32(cO))
s:
	if as <= aO {
		o = W
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = aQ - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eI&4 != 0 {
		goto by
	}
	if aQ == 0 {
		goto bz
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(eK+aR<<2)))
	c7 = 0
	c8 = 16
	a3 = int32(uint32(a2) >> (uint(c8) % 32))
	if a3 != 0 {
		goto bA
	}
	c9 = c7
bB:
	if a3 != 0 {
		goto bC
	}
	a4 = a2
bD:
	a5 = int32(uint32(a4) >> 8)
	if a5 != 0 {
		goto bE
	}
	da = 0
bF:
	if a5 != 0 {
		goto bG
	}
	a6 = a4
bH:
	a7 = int32(uint32(a6) >> 4)
	if a7 != 0 {
		goto bI
	}
	db = 0
bJ:
	if a7 != 0 {
		goto bK
	}
	a8 = a6
bL:
	a9 = int32(uint32(a8) >> 2)
	if a9 != 0 {
		goto bM
	}
	dc = 0
bN:
	if a9 != 0 {
		goto bO
	}
	dd = a8
bP:
	ba = aR<<5 | base.B2i32(a2 != c7) | c9 | da | db | dc + base.B2i32(1 < uint32(dd))
t:
	o = base.B2i32(1 < ba)
	goto b
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < b1 {
		goto bQ
	}
	ch = X
bR:
	if Y != 0 {
		goto bS
	}
	ci = 0
bT:
	as = ci
	goto r
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = eD
	B = Z
	b2 = X
	b3 = b1
	b4 = X
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto bV
	}
	ab = -1
bW:
	b5 = 0
	b6 = 16
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = int32(uint32(ac) >> (uint(b6) % 32))
	if ad != 0 {
		goto bX
	}
	b7 = b5
bY:
	b8 = 0
	if ad != 0 {
		goto bZ
	}
	ae = ac
b0:
	af = int32(uint32(ae) >> 8)
	if af != 0 {
		goto b1
	}
	b9 = b8
b2:
	if af != 0 {
		goto b3
	}
	ag = ae
b4:
	ah = int32(uint32(ag) >> 4)
	if ah != 0 {
		goto b5
	}
	ca = 0
b6:
	if ah != 0 {
		goto b7
	}
	ai = ag
b8:
	aj = int32(uint32(ai) >> 2)
	if aj != 0 {
		goto b9
	}
	cb = 0
ca:
	if aj != 0 {
		goto cb
	}
	cc = ai
cc:
	if B != 0 {
		goto cd
	}
	cd = b7 | base.B2i32(ac != b8) | b9 | ca | cb + base.B2i32(1 < uint32(cc))
ce:
	ce = (ab^-1)&32 + b2 + cd
	cf = 1
	cg = b3 - cf
	if cg != 0 {
		aa = aa + 4
		B = B - cf
		b2 = ce
		b3 = cg
		b4 = ab
		goto bU
	}
	ch = ce
	goto bR
bV:
	ab = b4
	goto bW
bX:
	b7 = b6
	goto bY
bZ:
	ae = ad
	goto b0
b1:
	b9 = 8
	goto b2
b3:
	ag = af
	goto b4
b5:
	ca = 4
	goto b6
b7:
	ai = ah
	goto b8
b9:
	cb = 2
	goto ca
cb:
	cc = aj
	goto cc
cd:
	cd = b5
	goto ce
bS:
	ci = ch
	goto bT
aZ:
	as = 0
	goto r
a0:
	cl = ck
	goto a1
a2:
	am = al
	goto a3
a4:
	cm = 8
	goto a5
a6:
	ao = an
	goto a7
a8:
	cn = 4
	goto a9
ba:
	aq = ap
	goto bb
bc:
	co = 2
	goto bd
be:
	cp = ar
	goto bf
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cq {
		goto cf
	}
	cG = at
cg:
	if au != 0 {
		goto ch
	}
	cH = 0
ci:
	aO = cH
	goto s
cf:
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = eG
	C = av
	cr = at
	cs = cq
	ct = at
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto ck
	}
	ax = -1
cl:
	cu = 0
	cv = 16
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = int32(uint32(ay) >> (uint(cv) % 32))
	if az != 0 {
		goto cm
	}
	cw = cu
cn:
	cx = 0
	if az != 0 {
		goto co
	}
	aA = ay
cp:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto cq
	}
	cy = cx
cr:
	if aB != 0 {
		goto cs
	}
	aC = aA
ct:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto cu
	}
	cz = 0
cv:
	if aD != 0 {
		goto cw
	}
	aE = aC
cx:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto cy
	}
	cA = 0
cz:
	if aF != 0 {
		goto cA
	}
	cB = aE
cB:
	if C != 0 {
		goto cC
	}
	cC = cw | base.B2i32(ay != cx) | cy | cz | cA + base.B2i32(1 < uint32(cB))
cD:
	cD = (ax^-1)&32 + cr + cC
	cE = 1
	cF = cs - cE
	if cF != 0 {
		aw = aw + 4
		C = C - cE
		cr = cD
		cs = cF
		ct = ax
		goto cj
	}
	cG = cD
	goto cg
ck:
	ax = ct
	goto cl
cm:
	cw = cv
	goto cn
co:
	aA = az
	goto cp
cq:
	cy = 8
	goto cr
cs:
	aC = aB
	goto ct
cu:
	cz = 4
	goto cv
cw:
	aE = aD
	goto cx
cy:
	cA = 2
	goto cz
cA:
	cB = aF
	goto cB
cC:
	cC = cu
	goto cD
ch:
	cH = cG
	goto ci
bh:
	aO = 0
	goto s
bi:
	cK = cJ
	goto bj
bk:
	aI = aH
	goto bl
bm:
	cL = 8
	goto bn
bo:
	aK = aJ
	goto bp
bq:
	cM = 4
	goto br
bs:
	aM = aL
	goto bt
bu:
	cN = 2
	goto bv
bw:
	cO = aN
	goto bx
by:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cP {
		goto cE
	}
	c5 = aP
cF:
	if aQ != 0 {
		goto cG
	}
	c6 = 0
cH:
	ba = c6
	goto t
cE:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = eJ
	D = aR
	cQ = aP
	cR = cP
	cS = aP
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto cJ
	}
	aT = -1
cK:
	cT = 0
	cU = 16
	aU = *(*int32)(unsafe.Add(a, uint32(aS)))
	aV = int32(uint32(aU) >> (uint(cU) % 32))
	if aV != 0 {
		goto cL
	}
	cV = cT
cM:
	cW = 0
	if aV != 0 {
		goto cN
	}
	aW = aU
cO:
	aX = int32(uint32(aW) >> 8)
	if aX != 0 {
		goto cP
	}
	cX = cW
cQ:
	if aX != 0 {
		goto cR
	}
	aY = aW
cS:
	aZ = int32(uint32(aY) >> 4)
	if aZ != 0 {
		goto cT
	}
	cY = 0
cU:
	if aZ != 0 {
		goto cV
	}
	a0 = aY
cW:
	a1 = int32(uint32(a0) >> 2)
	if a1 != 0 {
		goto cX
	}
	cZ = 0
cY:
	if a1 != 0 {
		goto cZ
	}
	c0 = a0
c0:
	if D != 0 {
		goto c1
	}
	c1 = cV | base.B2i32(aU != cW) | cX | cY | cZ + base.B2i32(1 < uint32(c0))
c2:
	c2 = (aT^-1)&32 + cQ + c1
	c3 = 1
	c4 = cR - c3
	if c4 != 0 {
		aS = aS + 4
		D = D - c3
		cQ = c2
		cR = c4
		cS = aT
		goto cI
	}
	c5 = c2
	goto cF
cJ:
	aT = cS
	goto cK
cL:
	cV = cU
	goto cM
cN:
	aW = aV
	goto cO
cP:
	cX = 8
	goto cQ
cR:
	aY = aX
	goto cS
cT:
	cY = 4
	goto cU
cV:
	a0 = aZ
	goto cW
cX:
	cZ = 2
	goto cY
cZ:
	c0 = a1
	goto c0
c1:
	c1 = cT
	goto c2
cG:
	c6 = c5
	goto cH
bz:
	ba = 0
	goto t
bA:
	c9 = c8
	goto bB
bC:
	a4 = a3
	goto bD
bE:
	da = 8
	goto bF
bG:
	a6 = a5
	goto bH
bI:
	db = 4
	goto bJ
bK:
	a8 = a7
	goto bL
bM:
	dc = 2
	goto bN
bO:
	dd = a9
	goto bP
am:
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < de {
		goto c3
	}
	du = bb
c4:
	if bc != 0 {
		goto c5
	}
	dv = 0
c6:
	bw = dv
	goto p
c3:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eM
	E = bd
	df = bb
	dg = de
	dh = bb
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto c8
	}
	bf = -1
c9:
	di = 0
	dj = 16
	bg = *(*int32)(unsafe.Add(a, uint32(be)))
	bh = int32(uint32(bg) >> (uint(dj) % 32))
	if bh != 0 {
		goto da
	}
	dk = di
db:
	dl = 0
	if bh != 0 {
		goto dc
	}
	bi = bg
dd:
	bj = int32(uint32(bi) >> 8)
	if bj != 0 {
		goto de
	}
	dm = dl
df:
	if bj != 0 {
		goto dg
	}
	bk = bi
dh:
	bl = int32(uint32(bk) >> 4)
	if bl != 0 {
		goto di
	}
	dn = 0
dj:
	if bl != 0 {
		goto dk
	}
	bm = bk
dl:
	bn = int32(uint32(bm) >> 2)
	if bn != 0 {
		goto dm
	}
	do = 0
dn:
	if bn != 0 {
		goto do
	}
	dp = bm
dp:
	if E != 0 {
		goto dq
	}
	dq = dk | base.B2i32(bg != dl) | dm | dn | do + base.B2i32(1 < uint32(dp))
dr:
	dr = (bf^-1)&32 + df + dq
	ds = 1
	dt = dg - ds
	if dt != 0 {
		be = be + 4
		E = E - ds
		df = dr
		dg = dt
		dh = bf
		goto c7
	}
	du = dr
	goto c4
c8:
	bf = dh
	goto c9
da:
	dk = dj
	goto db
dc:
	bi = bh
	goto dd
de:
	dm = 8
	goto df
dg:
	bk = bj
	goto dh
di:
	dn = 4
	goto dj
dk:
	bm = bl
	goto dl
dm:
	do = 2
	goto dn
do:
	dp = bn
	goto dp
dq:
	dq = di
	goto dr
c5:
	dv = du
	goto c6
an:
	bw = 0
	goto p
ao:
	dy = dx
	goto ap
aq:
	bq = bp
	goto ar
as:
	dz = 8
	goto at
au:
	bs = br
	goto av
aw:
	dA = 4
	goto ax
ay:
	bu = bt
	goto az
aA:
	dB = 2
	goto aB
aC:
	dC = bv
	goto aD
aL:
	dD = i
	goto aM
aN:
	if i != 0 {
		goto ds
	}
	dE = base.B2i32(r != 0)
dt:
	by = dE
	goto q
ds:
	dE = -1
	goto dt
aO:
	F = -1
	goto aP
aQ:
	H = G<<2 - 4
	dG = G + 1
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = dG - 1
	if dH <= 0 {
		goto dv
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i)))
	dI = *(*int32)(unsafe.Add(a, uint32(eP+H)))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dJ = *(*int32)(unsafe.Add(a, uint32(eQ+H)))
	if uint32(dJ) < uint32(dI) {
		I = F
		goto h
	}
	if uint32(dJ) <= uint32(dI) {
		H = H - 4
		dG = dH
		goto du
	}
	goto aR
dv:
	by = 0
	goto q
aS:
	dK = 1
	goto aT
aU:
	dL = i
	goto aV
aE:
	dN = 64
	goto aI
aF:
	dM = 16
	goto aH
aG:
	dO = 1
	goto aJ
C:
	w = K
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dR
	bA = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	e4 = m.G0
	e = e4 - 32
	m.G0 = e
	if dR != 0 {
		goto dw
	}
	dS = 0
dx:
	m.StepsLeft = b - 1
	Fn1120(m, e+12)
	a = m.M
	b = m.StepsLeft
	bD = c + dS*20
	fb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(bD)+32)) = fb
	fW = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = fX
	m.G0 = e + 32
	goto E
dw:
	bB = e + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = 0
	m.StepsLeft = b - 1
	Fn6741(m, bB, 8674962, e5, bC)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e6
	fQ = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6741(m, bB, 8681485, e7, bC)
	a = m.M
	b = m.StepsLeft
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e8
	fS = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = fT
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6741(m, bB, 8790800, e9, bC)
	a = m.M
	b = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fa
	fU = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fV
	dS = 3
	goto dx
k:
	d3 = 0
	Q = d3
	R = p
	u = d3
	goto e
F:
	bE = f + 12
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = 0
	m.StepsLeft = b - 1
	Fn6741(m, bE, 8674962, ff, bF)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fg
	fY = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fZ
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6741(m, bE, 8681485, fh, bF)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fi
	f0 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6741(m, bE, 8790800, fj, bF)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fk
	f2 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f3
	dT = 3
	goto G
H:
	dU = 0
	Q = s
	R = dU
	u = dU
	goto e
I:
	dV = j
	goto J
K:
	if j != 0 {
		goto dy
	}
	dW = base.B2i32(t != 0)
dz:
	bI = dW
	goto m
dy:
	dW = -1
	goto dz
L:
	L = -1
	goto M
N:
	O = N<<2 - 4
	dY = N + 1
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = dY - 1
	if dZ <= 0 {
		goto dB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	d0 = *(*int32)(unsafe.Add(a, uint32(fx+O)))
	fy = *(*int32)(unsafe.Add(a, uint32(t)))
	d1 = *(*int32)(unsafe.Add(a, uint32(fy+O)))
	if uint32(d1) < uint32(d0) {
		P = L
		goto f
	}
	if uint32(d1) <= uint32(d0) {
		O = O - 4
		dY = dZ
		goto dA
	}
	goto O
dB:
	bI = 0
	goto m
P:
	d2 = 1
	goto Q
R:
	d4 = 8478831
	goto S
T:
	bJ = g + 12
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 0
	m.StepsLeft = b - 1
	Fn6741(m, bJ, 8674962, fE, bK)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fF
	f6 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f7
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6741(m, bJ, 8681485, fG, bK)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fH
	f8 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f9
	fI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6741(m, bJ, 8790800, fI, bK)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fJ
	ga = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gb
	d5 = 3
	goto U
}
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, a5, a6, W, a7, X, a8, w, Y, Z, a9, aa, ab, x, ac int64
	var ad, ae, ba, bb, af, bc, ag, bd, y, ah, ai, be, aj, ak, p, z int64
	var n, bf, bg, bh, c, o, bi, al, e, bj, bk, am, bl, an, bm, d int32
	var i, bn, A, q, bo, bp, bq, br, bs, bt, ao, B, ap, aq, bu, bv int32
	var bw, ar, as, at, au, av, r, aw, j, ax, s, C, ay, k, az, aA int32
	var aB, aC, aD, D, aE, aF, aG, E, aH, aI, aJ, l, aK, aL, aM, aN int32
	var F, aO, aP, aQ, G, t, bx, by, bz, bA, bB, aR, aS, bC, bD, H int32
	var f, aT, I, aU, aV, u, J, bE, bF, aW, aX, aY, K, L, N, O int32
	var bG, bH, bI, bJ, bK, aZ, P, Q, R, a0, a1, a2, S, a3, T, a4 int32
	var bL, bM, g, bN, bO, h, bP, bQ, v int32
	U = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	bh = m.G0
	c = bh - 1168
	m.G0 = c
	m.StepsLeft = a - 1
	o = Fn10646(m, l3, l4, l0+8, bf, bg, c, c+1036)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+1036))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	bj = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if bj == 0 {
		goto g
	}
	d = 0
	if l2 < d {
		h = d
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+144))
	bn = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if l2 != bn {
		h = d
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(l2) < uint32(A) {
		h = d
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+148))
	bo = *(*int32)(unsafe.Add(b, uint32(e)+152))
	bp = *(*int32)(unsafe.Add(b, uint32(i)+32))
	bq = *(*int32)(unsafe.Add(b, uint32(i)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+1132)) = l2 - A
	*(*int32)(unsafe.Add(b, uint32(c)+1128)) = l1 + A
	br = *(*int32)(unsafe.Add(b, uint32(q)+36))
	m.StepsLeft = a - 1
	m.T0[br].(func(*base.Module, int32))(m, c+1136)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(b, uint32(e)+144))
	ao = *(*int32)(unsafe.Add(b, uint32(bt)+12))
	B = e + ao<<1
	ap = e + ao*3
	aq = c + 1072
	bu = *(*int32)(unsafe.Add(b, uint32(bo)))
	m.StepsLeft = a - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, n, l1, B, ap, o, al, aq, 49)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		g = d
		goto b
	}
	ar = bp*bq + 7
	if 399 < uint32(ar) {
		g = d
		goto b
	}
	as = 3
	at = int32(uint32(ar) >> (uint(as) % 32))
	au = 49 - at
	av = *(*int32)(unsafe.Add(b, uint32(i)+16))
	r = *(*int32)(unsafe.Add(b, uint32(i)+24))
	aw = av - r + 7
	j = int32(uint32(aw) >> (uint(as) % 32))
	if uint32(au) < uint32(j) {
		g = d
		goto b
	}
	ax = r + 7
	s = int32(uint32(ax) >> 3)
	if uint32(au-j) < uint32(s) {
		g = d
		goto b
	}
	C = aq + at
	if j != 0 {
		goto h
	}
	x = 0
i:
	E = 0
	if s != 0 {
		goto j
	}
	G = E
k:
	t = c + 1136
	bx = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[bx].(func(*base.Module, int32, int64))(m, t, x)
	b = m.M
	a = m.StepsLeft
	by = *(*int32)(unsafe.Add(b, uint32(q)+8))
	m.StepsLeft = a - 1
	m.T0[by].(func(*base.Module, int32, int32))(m, t, 3)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(b, uint32(q)+12))
	m.StepsLeft = a - 1
	m.T0[bA].(func(*base.Module, int32, int32))(m, t, G)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aR = c + 1128
	aS = c + 1040
	m.StepsLeft = a - 1
	bC = Fn10645(m, n, aR, c+1072, B, t, aS)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		g = E
		goto b
	}
	H = m.G0
	f = H + -64
	m.G0 = f
	aT = *(*int32)(unsafe.Add(b, uint32(n)))
	I = *(*int32)(unsafe.Add(b, uint32(aT)+144))
	aU = *(*int32)(unsafe.Add(b, uint32(I)+20))
	aV = *(*int32)(unsafe.Add(b, uint32(I)+24))
	u = *(*int32)(unsafe.Add(b, uint32(I)+12))
	J = *(*int32)(unsafe.Add(b, uint32(aT)+148))
	bE = *(*int32)(unsafe.Add(b, uint32(J)+36))
	m.StepsLeft = a - 1
	m.T0[bE].(func(*base.Module, int32))(m, H+-32)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if u != 0 {
		goto l
	}
m:
	if aU != 0 {
		goto n
	}
o:
	P = 0
	if u == P {
		T = P
		goto e
	}
	Q = f
	R = ap
	a0 = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if a1 == a2 {
		goto q
	}
	T = a1 - a2
e:
	a4 = base.B2i32(T == 0)
r:
	m.StepsLeft = a - 1
	Fn6420(m, f, 32)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.G0 = f - -64
	if a4 == 0 {
		g = E
		goto b
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+1132))
	g = base.B2i32(bM == 0)
b:
	m.StepsLeft = a - 1
	Fn6420(m, c+1072, 49)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+1040, 32)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = g
c:
	if l3 == o {
		v = h
		goto d
	}
	if c != o {
		goto s
	}
	m.StepsLeft = a - 1
	Fn6420(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	v = h
d:
	m.G0 = c + 1168
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
f:
	v = 0
	goto d
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, am, 8619701)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 128, an, an)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	h = am
	goto c
h:
	ay = j & 3
	if 32 <= uint32(aw) {
		goto t
	}
	aD = C
	Y = U
u:
	D = aD
	aE = ay
	Z = Y
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(D))))
	aa = a9 | Z<<8
	aF = 1
	aG = aE - aF
	if aG != 0 {
		D = D + aF
		aE = aG
		Z = aa
		goto v
	}
	ab = aa
w:
	x = ab & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(r-av - -64))%64))
	goto i
t:
	k = C
	az = j & 536870908
	V = U
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int64(*(*uint8)(unsafe.Add(b, uint32(k+3))))
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(k+1))))
	W = 16
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(k))))
	X = 8
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(k+2))))
	w = a5 | ((a6|(V<<(uint(W)%64)|a7<<(uint(X)%64)))<<(uint(W)%64) | a8<<(uint(X)%64))
	aA = 4
	aB = k + aA
	aC = az - aA
	if aC != 0 {
		k = aB
		az = aC
		V = w
		goto x
	}
	if ay == 0 {
		ab = w
		goto w
	}
	aD = aB
	Y = w
	goto u
j:
	aH = C + j
	ac = -1
	aI = s & 3
	ad = 0
	if 32 <= uint32(ax) {
		goto y
	}
	aN = aH
	ah = ad
z:
	F = aN
	aO = aI
	ai = ah
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int64(*(*uint8)(unsafe.Add(b, uint32(F))))
	aj = be | ai<<8
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		F = F + aP
		aO = aQ
		ai = aj
		goto A
	}
	ak = aj
B:
	G = base.I32_wrap_i64(ak & (ac<<(uint(base.I64_extend_i32_u(r))%64) ^ ac))
	goto k
y:
	aJ = s & 536870908
	l = aH
	ae = ad
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int64(*(*uint8)(unsafe.Add(b, uint32(l+3))))
	bb = int64(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	af = 16
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(l))))
	ag = 8
	bd = int64(*(*uint8)(unsafe.Add(b, uint32(l+2))))
	y = ba | ((bb|(ae<<(uint(af)%64)|bc<<(uint(ag)%64)))<<(uint(af)%64) | bd<<(uint(ag)%64))
	aK = 4
	aL = l + aK
	aM = aJ - aK
	if aM != 0 {
		aJ = aM
		l = aL
		ae = y
		goto C
	}
	if aI == 0 {
		ak = y
		goto B
	}
	aN = aL
	ah = y
	goto z
l:
	base.MemoryCopy(m, f, aS, u)
	goto m
n:
	aW = -1
	aX = 0
	K = G
	N = aX
	z = x
	aY = K
	L = N
	p = z
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = H + -32
	bG = *(*int32)(unsafe.Add(b, uint32(J)))
	m.StepsLeft = a - 1
	m.T0[bG].(func(*base.Module, int32, int32))(m, O, L)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(J)+4))
	m.StepsLeft = a - 1
	m.T0[bI].(func(*base.Module, int32, int64))(m, O, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bJ = Fn10224(m, n, aY, aR, f, B, O, f)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		a4 = aX
		goto r
	}
	aZ = L + 1
	if aU != aZ {
		K = base.I32_wrap_i64(p) & int32(int64(aW<<(uint(aV)%32))^int64(aW))
		N = aZ
		z = int64(uint64(p) >> (uint(base.I64_extend_i32_u(aV)) % 64))
		aY = K
		L = N
		p = z
		goto D
	}
	goto o
q:
	S = 1
	a3 = a0 - S
	if a3 != 0 {
		Q = Q + S
		R = R + S
		a0 = a3
		goto p
	}
	T = P
	goto e
s:
	m.StepsLeft = a - 1
	Fn11760(m, o, al, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	v = h
	goto d
}
func Fn11084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aa, ab, e, j, v, f, ac, w, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, k, am, h, x, p, t, an, y, ao, z, c, A, B, ap int32
	var C, aq, ar, D, as, at, au, q, E, d, av, aw, F, G, ax, H int32
	var I, i, ay, J, K, L, N, az, aA, g, O, aB, aC, aD, aE, l int32
	var aF, P, Q, R, S, aG, T, r, aH, aI, aJ, aK, U, aL, n, aM int32
	var aN, aO, aP, aQ, aR, aS, V, aT, W, X, aU, aV, aW, aX, aY, u int32
	var aZ, Y, Z, a0, o int32
	var a1, a2, a3, a4 int64
	s = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = m.G0
	e = ab - 96
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = ac - 1457
	if 2 < uint32(w) {
		o = s
		goto c
	}
	if v == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[58])))
	m.StepsLeft = b - 1
	ai = Fn8109(m, aa, 8474541, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	k = Fn10723(m, ak, al, 8422223, ai)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if k == 0 {
		o = s
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	x = 0
	if base.B2i32(h == x)|j == x {
		goto i
	}
	if h == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+24))
	z = 32
	if ao|z != z {
		goto d
	}
	c = h
	A = h + 24
j:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if C == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if C == aq {
		goto e
	}
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, D, 8401881)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	m.StepsLeft = b - 1
	Fn11752(m, 57, 245, 8474605, e+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = D
f:
	m.StepsLeft = b - 1
	Fn11758(m, k, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Y = u
m:
	Z = 0
	m.StepsLeft = b - 1
	Fn11758(m, Y, 9059171, Z)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	o = Z
c:
	m.G0 = e + 96
	m.StepsLeft = b
	return o
h:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8401881)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	m.StepsLeft = b - 1
	Fn11752(m, 57, 221, 8703927, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		o = s
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = 0
	if l1 != 0 {
		goto n
	}
	X = E
o:
	m.StepsLeft = b - 1
	Fn11758(m, k, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q == 0 {
		Y = X
		goto m
	}
	o = q
	goto c
i:
	p = h
	t = k + 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if an == 0 {
		c = p
		A = p + 24
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if y != 0 {
		p = y
		t = t + 8
		goto p
	}
	goto d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if B != ap {
		goto d
	}
	goto l
b:
	u = d
	goto f
q:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8401881)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aX
	m.StepsLeft = b - 1
	Fn11752(m, 57, 786691, 8404079, e+32)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	d = Fn11754(m, q, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d == 0 {
		u = E
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch aw {
	case 0:
		goto r
	default:
		goto q
	case 2:
		goto s
	case 4:
		i = d
	}
g:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if ay != 0 {
		goto t
	}
	l = i
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aF != 0 {
		goto v
	}
	n = l
w:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aM != 0 {
		goto x
	}
	W = n
y:
	if W != d+q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = d
	goto o
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 16711935
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(H&I, int32(8)) | base.I32_rotr(H, int32(24))&I
	i = d + 4
	goto g
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	G = 8
	ax = F<<(uint(G)%32) | int32(uint32(F)>>(uint(G)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ax)
	i = d + 2
	goto g
t:
	J = i + 2
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J != d+K {
		goto z
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = 8
	az = L<<(uint(N)%32) | int32(uint32(L)>>(uint(N)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = J
	O = aA
A:
	if d+O != g {
		goto B
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(g))) = a4
	l = g + 32
	goto u
z:
	g = i
	O = K
	goto A
B:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8401881)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aD
	m.StepsLeft = b - 1
	Fn11752(m, 57, 786691, 8404079, e+80)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
v:
	P = l + 4
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P != d+Q {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = 16711935
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_rotr(R&S, int32(8)) | base.I32_rotr(R, int32(24))&S
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = aG
	r = P
D:
	if d+T != r {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if U != 0 {
		goto F
	}
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	n = r + aL
	goto w
C:
	T = Q
	r = l
	goto D
E:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8401881)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aJ
	m.StepsLeft = b - 1
	Fn11752(m, 57, 786691, 8404079, e - -64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
F:
	base.MemoryCopy(m, r, v, U)
	goto G
x:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d+aN != n {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	V = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if V != 0 {
		goto I
	}
J:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	W = n + aT
	goto y
H:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8401881)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aQ
	m.StepsLeft = b - 1
	Fn11752(m, 57, 786691, 8404079, e+48)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, n, aS, V)
	goto J
}
func Fn12341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ay, bD, c, bE, H, bF, I, az, J, aA, aB, f, bG, bH, aC, bI int32
	var K, bJ, L, aD, N, O, e, aE, q, aF, bK, aG, aH, r, i, P int32
	var aI, s, Q, R, S, T, U, V, W, X, aJ, bL, bM, aK, bN, t int32
	var n, Y, Z, aa, aL, aM, aN, aO, bO, aP, u, ab, aQ, aR, bP, ac int32
	var v, bQ, aS, aT, aU, aV, o, bR, aW, aX, w, j, ad, aY, x, ae int32
	var af, ag, ah, ai, aj, ak, al, aZ, bS, bT, a0, k, y, a1, bU, am int32
	var an, ao, bV, a2, z, A, l, ap, a3, B, bW, p, aq, a4, a5, C int32
	var D, a6, bX, bY, ar, a7, a8, a9, as, ba, bb, bZ, b0, h, b1, bc int32
	var bd, b2, at, be, E, bf, bg, bh, bi, au, F, av, bj, bk, bl, bm int32
	var bn, bo, bp, bq, b3, aw, G, br, bs, b4, b5, bt, b6, b7, d, b8 int32
	var ax, b9, bu, bv, bw, ca, cb, bx, cc, cd, ce, cf, by, bz, cg, bA int32
	var bB, bC, ch, ci, cj, g int32
	_ = b1
	ay = 0
	bD = m.G0
	c = bD - 16
	m.G0 = c
	if l1 == ay {
		goto h
	}
	if l1 < 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	az = I * l1
	if uint32(I) < uint32(l3) {
		goto j
	}
	J = I
k:
	if uint32(az) < uint32(J) {
		goto l
	}
	aA = J
m:
	aB = aA
	f = l1
n:
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	bH = Fn12319(m, l0, bG)
	b = m.M
	a = m.StepsLeft
	if bH != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	aD = base.I32_div_u_s(int32(-1), f)
	if uint32(aD) < uint32(L) {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(aD) < uint32(N) {
		goto q
	}
	O = L * f
	e = N * f
	if uint32(e^-1) < uint32(O) {
		goto r
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = N + L
	aF = aE + q - 1
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if 4 < uint32(q) {
		goto c
	}
	aG = O + e
	if 9 <= uint32(aG) {
		goto c
	}
	aH = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aH
	r = aF
	i = q
	P = aH
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = f
	n = bN
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t&1 != 0 {
		goto v
	}
	t = int32(uint32(t) >> 1)
	n = n * n
	goto u
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
h:
	m.StepsLeft = a - 1
	Fn12312(m, l2)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE == 0 {
		H = *(*int32)(unsafe.Add(b, _consts[59]))
		bF = *(*int32)(unsafe.Add(b, uint32(H)+12))
		*(*int32)(unsafe.Add(b, uint32(H)+12)) = bF + 1
		*(*int32)(unsafe.Add(b, uint32(l2))) = H
		g = ay
		goto a
	}
b:
	m.StepsLeft = a
	return 0
i:
	aB = l3
	f = 0 - l1
	goto n
j:
	J = l3
	goto k
l:
	aA = az
	goto m
o:
	aC = 0
	if l1 < aC {
		goto w
	}
	m.StepsLeft = a - 1
	Fn12312(m, l2)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[60]))
	bJ = *(*int32)(unsafe.Add(b, uint32(K)+12))
	*(*int32)(unsafe.Add(b, uint32(K)+12)) = bJ + 1
	*(*int32)(unsafe.Add(b, uint32(l2))) = K
	g = aC
	goto a
w:
	g = 4
	goto a
p:
	g = 1
	goto a
q:
	g = 2
	goto a
r:
	g = 3
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	b8 = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ax = b8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if b9 != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(bu) < 2 {
		goto e
	}
	bv = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = bu - bv
	bw = ax + bv
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bw
	ax = bw
	goto x
c:
	ac = aE
	v = q
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bQ == 0 {
		goto z
	}
	aT = v + 3
	aU = int32(uint32(aT) >> 2)
	aV = aU * f
	m.StepsLeft = a - 1
	o = Fn5033(m, aV, 12, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	aW = aV << 2
	aX = o + aW
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aX
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aX + aW
	w = aF
	j = v
	ad = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto B
	}
	k = aU
	y = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y&1 != 0 {
		goto D
	}
	bt = c + 12
	b6 = *(*int32)(unsafe.Add(b, uint32(bt)))
	m.StepsLeft = a - 1
	b7 = Fn12343(m, bt, k, b6, k, c+4)
	b = m.M
	a = m.StepsLeft
	k = b7
	y = int32(uint32(y) >> 1)
	goto C
t:
	aI = 4
	if uint32(aI) <= uint32(i) {
		goto E
	}
	s = i
F:
	if uint32(i) <= 3 {
		goto G
	}
	m.StepsLeft = a - 1
	bM = Fn12325(m, r-3)
	b = m.M
	a = m.StepsLeft
	aK = bM
H:
	*(*int32)(unsafe.Add(b, uint32(c+12+P<<2))) = aK
	r = r - s
	i = i - s
	P = P + 1
	goto s
E:
	s = aI
	goto F
G:
	R = 0
	T = 1
	V = s
	X = r
	Q = R
	S = T
	U = V
	W = X
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U == 0 {
		aK = Q
		goto H
	}
	aJ = 1
	bL = int32(*(*int8)(unsafe.Add(b, uint32(W))))
	R = S*bL + Q
	T = S * 10
	V = U - aJ
	X = W - aJ
	Q = R
	S = T
	U = V
	W = X
	goto I
v:
	Y = t
	Z = n
	aa = n
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(uint32(Y) >> 1)
	if aL != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aO = Fn12311(m, O, e)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(aO)+8))
	u = aG + aP - 1
	ab = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(aP) {
		d = aO
		goto d
	}
	aQ = 10
	aR = base.I32_div_u_s(ab, aQ)
	bP = ab - aR*aQ
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(bP)
	u = u - 1
	ab = aR
	goto L
K:
	aM = aa * aa
	if Y&2 != 0 {
		goto M
	}
	aN = 1
N:
	Y = aL
	Z = aN * Z
	aa = aM
	goto J
M:
	aN = aM
	goto N
z:
	aS = 1
	ac = ac + aS
	v = v - aS
	goto y
B:
	aY = 4
	if uint32(aY) <= uint32(j) {
		goto O
	}
	x = j
P:
	if uint32(j) <= 3 {
		goto Q
	}
	m.StepsLeft = a - 1
	bT = Fn12325(m, w-3)
	b = m.M
	a = m.StepsLeft
	a0 = bT
R:
	*(*int32)(unsafe.Add(b, uint32(o+ad<<2))) = a0
	w = w - x
	j = j - x
	ad = ad + 1
	goto A
O:
	x = aY
	goto P
Q:
	af = 0
	ah = 1
	aj = x
	al = w
	ae = af
	ag = ah
	ai = aj
	ak = al
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ai == 0 {
		a0 = ae
		goto R
	}
	aZ = 1
	bS = int32(*(*int8)(unsafe.Add(b, uint32(ak))))
	af = ag*bS + ae
	ah = ag * 10
	aj = ai - aZ
	al = ak - aZ
	ae = af
	ag = ah
	ai = aj
	ak = al
	goto S
D:
	a1 = 2
	bU = *(*int32)(unsafe.Add(b, uint32(c)+12))
	am = k
	an = o + f*int32(uint32(aT)>>(uint(a1)%32))<<(uint(a1)%32)
	ao = bU
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am != 0 {
		goto U
	}
	z = k
	A = y
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(uint32(A) >> 1)
	if ap != 0 {
		goto V
	}
	h = l << 2
	b1 = base.B2i32(uint32(e) < uint32(h))
	if uint32(e) < uint32(h) {
		goto W
	}
	bc = 1
X:
	m.StepsLeft = a - 1
	bd = Fn12311(m, bc, e)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(bd)+8))
	be = e + 1
	if uint32(e) < uint32(h) {
		goto Y
	}
	E = be - h
Z:
	if E != 0 {
		goto aa
	}
ab:
	if uint32(e) < uint32(h) {
		goto ac
	}
	bf = be
ad:
	bg = 1
	bh = l - bg
	bi = *(*int32)(unsafe.Add(b, uint32(c)+8))
	au = bh
	F = at + bf - bg
	av = bi
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au != 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(bi+bh<<2)))
	aw = b3
	G = F
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(E+at) <= uint32(G) {
		goto ah
	}
	m.StepsLeft = a - 1
	Fn4982(m, o)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	d = bd
	goto d
U:
	bV = *(*int32)(unsafe.Add(b, uint32(ao)))
	*(*int32)(unsafe.Add(b, uint32(an))) = bV
	a2 = 4
	am = am - 1
	an = an + a2
	ao = ao + a2
	goto T
V:
	a3 = c + 12
	B = c + 4
	bW = *(*int32)(unsafe.Add(b, uint32(a3)))
	m.StepsLeft = a - 1
	p = Fn12343(m, a3, z, bW, z, B)
	b = m.M
	a = m.StepsLeft
	if A&2 == 0 {
		z = p
		A = ap
		goto f
	}
	aq = c + 8
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(b, uint32(aq)))
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	D = l + p
	a6 = 1
	if base.B2i32(l != a6)|base.B2i32(p != a6) == 0 {
		goto ai
	}
	m.StepsLeft = a - 1
	Fn12332(m, a5, l, a4, p, C, D)
	b = m.M
	a = m.StepsLeft
g:
	a9 = *(*int32)(unsafe.Add(b, uint32(B)))
	as = a9 + D<<2 - 4
	ba = D + 1
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ba - 1
	bZ = *(*int32)(unsafe.Add(b, uint32(as)))
	if bZ == 0 {
		as = as - 4
		ba = bb
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(aq)))
	*(*int32)(unsafe.Add(b, uint32(aq))) = a9
	*(*int32)(unsafe.Add(b, uint32(B))) = b0
	z = p
	A = ap
	l = bb
	goto f
ai:
	bX = *(*int32)(unsafe.Add(b, uint32(a4)))
	bY = *(*int32)(unsafe.Add(b, uint32(a5)))
	ar = bX * bY
	*(*int32)(unsafe.Add(b, uint32(C))) = ar
	if D != 2 {
		goto g
	}
	a7 = 10000
	a8 = base.I32_div_u_s(ar, a7)
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = a8
	*(*int32)(unsafe.Add(b, uint32(C))) = ar - a8*a7
	goto g
W:
	bc = h - e
	goto X
Y:
	E = 0
	goto Z
aa:
	base.MemoryFill(m, at, int32(0), E)
	goto ab
ac:
	bf = h
	goto ad
af:
	bj = *(*int32)(unsafe.Add(b, uint32(av)))
	bk = 100
	bl = base.I32_div_u_s(bj, bk)
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(bj-bl*bk)+uint32(_consts[61]))))
	bn = 4
	bo = 3855
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+uint32(_consts[61]))))
	*(*int32)(unsafe.Add(b, uint32(F-3))) = (bm<<(uint(bn)%32)|bm)&bo<<16 | (bp<<(uint(bn)%32)|bp)&bo
	bq = 4
	au = au - 1
	F = F - bq
	av = av + bq
	goto ae
ah:
	br = 10
	bs = base.I32_div_u_s(aw, br)
	b4 = aw - bs*br
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(b4)
	aw = bs
	G = G - 1
	goto ag
ak:
	ca = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	cb = Fn12319(m, d, ca)
	b = m.M
	a = m.StepsLeft
	if cb != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = base.B2i32(bK == 1) & f
am:
	if l1 < 0 {
		goto an
	}
	bz = 0
	m.StepsLeft = a - 1
	Fn12312(m, l2)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	bA = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(l3) < uint32(bA) {
		goto ao
	}
	bB = bA
ap:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bB
	bC = *(*int32)(unsafe.Add(b, uint32(l2)))
	ch = *(*int32)(unsafe.Add(b, uint32(bC)+4))
	m.StepsLeft = a - 1
	ci = Fn12319(m, bC, ch)
	b = m.M
	a = m.StepsLeft
	if ci == 0 {
		g = bz
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(cj)+16)) = 0
	g = bz
	goto a
e:
	goto ak
al:
	bx = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = bx
	goto am
an:
	cc = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	cd = Fn12334(m, cc, d, l2, aB)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12312(m, c+12)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if cd != 0 {
		goto aq
	}
	by = 4
ar:
	g = by
	goto a
aq:
	by = 0
	goto ar
ao:
	bB = l3
	goto ap
}
func Fn13188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, e, am, D, E, an, ao, w, F, G, ap, aq, ar, as, H, I int32
	var at, au, av, aw, J, K, ax, ay, az, c, d, f, x, L, N, O int32
	var k, P, aA, aB, aC, Q, R, aD, i, aE, aF, aG, l, aH, n, aI int32
	var aJ, aK, h, S, aL, y, aM, aN, aO, o, aP, aQ, T, aR, U, p int32
	var aS, V, q, aT, W, aU, r, aV, X, s, aW, aX, Y, aY, aZ, a0 int32
	var a1, Z, a2, a3, a4, a5, aa, t, a6, ab, ac, a7, ad, u, a8, a9 int32
	var ba, ae, bb, bc, bd, be, bf, z, A, bg, bh, g, af, bi, j, bj int32
	var bk, bl, bm, B, ag, v, bn, ah, bo, ai, aj, bp, bq, br, bs, bt int32
	var C, bu, ak, bv int32
	_, _ = bb, bp
	al = m.G0
	e = al - 80
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto n
	}
	D = 46116336
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 76
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 72
	m.StepsLeft = b - 1
	an = Fn728(m, am, 8848991, e+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = w - 16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+76))
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	I = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if I == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+72))
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	K = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if K == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	x = w - 12
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L != 0 {
		goto s
	}
t:
	O = 11277096
u:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if P == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == aA {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12458(m, 4, k)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return
n:
	D = 46116384
	goto o
a:
	m.StepsLeft = b
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e+32)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N != 0 {
		O = N
		goto u
	}
	goto t
g:
	if l2 != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if (base.B2i32(14 < uint32(Y))|int32(base.Ui32(int32(10855))>>(uint(Y)%32)))&1 == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aZ = Fn13184(m, c, d, k, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(a1 == Z)^base.B2i32(a2 != Z) == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a4 == c {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12458(m, 8, k)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ba != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ae == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bb = Fn5471(m, d, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn13180(m, d, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 11 {
		goto A
	}
	if d == f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if B == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ag != 0 {
		goto C
	}
D:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+44))
	ai = bo
E:
	aj = ai
F:
	m.StepsLeft = b - 1
	bp = Fn5483(m, f, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l2 == 0 {
		goto G
	}
i:
	if aj != f {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bt)+44)) = d
d:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if C == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ak = bu + 1
	if ak == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
j:
	m.StepsLeft = b - 1
	Fn13496(m, f, l1, F)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
H:
	if h != 1 {
		goto c
	}
	if c == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto k
	}
	t = aa
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a6 == 1 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ab != 0 {
		t = ab
		goto I
	}
k:
	ac = 0
K:
	if ac != f {
		goto L
	}
	ad = f
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if u != 0 {
		goto N
	}
O:
	if base.B2i32(u != 0) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12457(m, 3, 8442084, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 1
	R = base.I32_rotl(aC-Q, int32(31))
	if (base.B2i32(6 < uint32(R))|int32(base.Ui32(int32(14))>>(uint(R)%32)))&Q != 0 {
		goto P
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(d == i) != 0 {
		n = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aE != aF {
		n = i
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == 9 {
		goto l
	}
	l = c
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		n = i
		goto e
	}
	if l == d {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	l = aH
	goto Q
P:
	m.StepsLeft = b - 1
	Fn12458(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
R:
	if n != 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if c != aJ {
		goto T
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if int32(1)<<(uint(h)%32)&18842 != 0 {
		goto U
	}
	S = 0
V:
	if S == 0 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch y - 9 {
	case 0, 4:
		goto X
	default:
	}
Y:
	if h == 14 {
		goto Z
	}
	if y != 13 {
		goto c
	}
aa:
	switch h - 11 {
	case 0:
		goto ab
	case 1, 2:
		goto c
	case 3:
		goto ac
	default:
		goto H
	}
e:
	goto R
l:
	n = -1
	goto e
S:
	m.StepsLeft = b - 1
	Fn12458(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn12458(m, 8, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
U:
	S = base.B2i32(uint32(h) <= 14)
	goto V
W:
	m.StepsLeft = b - 1
	Fn12458(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
X:
	if uint32(h-3) <= 1 {
		goto ad
	}
	switch y - 9 {
	case 0, 4:
		goto aa
	default:
		goto Y
	}
ad:
	m.StepsLeft = b - 1
	Fn12457(m, 3, 8442297, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	Fn12457(m, 3, 8442191, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == aV {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn12457(m, 3, 8442084, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
ab:
	aO = m.G0
	o = aO - 16
	m.G0 = o
	m.StepsLeft = b - 1
	aP = Fn13116(m, d, o+15)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		r = 0
		goto f
	}
	T = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if aR != T {
		r = T
		goto f
	}
	U = c + 12
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if p != 0 {
		goto ah
	}
	V = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if q != 0 {
		goto aj
	}
ak:
	if base.B2i32(q != 0) == 0 {
		r = 1
		goto f
	}
	W = 8442084
al:
	m.StepsLeft = b - 1
	Fn12457(m, 3, W, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	r = 0
f:
	m.G0 = o + 16
	if r != 0 {
		goto c
	}
	goto b
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if base.B2i32(p == f)|base.B2i32(aS != 1) != 0 {
		U = p + 24
		goto ag
	}
	W = 8442137
	goto al
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aT != 14 {
		V = q
		goto ai
	}
	goto ak
ae:
	X = f
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if s != 0 {
		goto an
	}
ao:
	if base.B2i32(s != 0) == 0 {
		goto c
	}
	goto af
an:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aW != 1 {
		X = s
		goto am
	}
	goto ao
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	m.StepsLeft = b - 1
	Fn12458(m, 3, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	ac = t
	goto K
L:
	m.StepsLeft = b - 1
	Fn12457(m, 3, 8442137, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a8 != 14 {
		ad = u
		goto M
	}
	goto O
A:
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	Fn5482(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto ap
	}
aq:
	if l2|base.B2i32(g == 0) != 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn13547(m, bl, g, bh)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
ap:
	if A == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = g
as:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = z
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = bi
au:
	j = g
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == bj {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bk
	goto av
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	goto au
aw:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto aq
m:
	goto aw
B:
	aj = 0
	goto F
C:
	v = ag
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bn == 14 {
		ai = v
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ah != 0 {
		v = ah
		goto ax
	}
	goto D
G:
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn13545(m, br, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ax, b, ay, d, e, l, s, az, n, z, A, B, C, t, D int32
	var k, aA, aB, u, E, F, G, H, I, J, aC, aD, K, v, L, h int32
	var aE, N, aF, f, i, O, P, Q, R, aG, aH, aI, S, aJ, aK, T int32
	var aL, U, j, V, o, W, X, aM, Y, aN, Z, aa, w, aO, ab, aP int32
	var ac, aQ, aR, aS, ad, aT, aU, ae, aV, af, aW, aX, aY, aZ, ag, a0 int32
	var ah, ai, aj, ak, al, a1, am, a2, an, p, ao, a3, a4, a5, ap, a6 int32
	var a7, aq, ar, a8, as, a9, q, x, ba, at, bb, au, bc, g int32
	var av, aw, y int64
	_ = a7
	r = 0
	ax = m.G0
	b = ax - 48
	m.G0 = b
	if l0 == r {
		goto c
	}
	if l1 == 0 {
		goto f
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if ay == 0 {
		g = r
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = -1
	s = r
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(az+s<<1))))
	if n <= l {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 1
	B = l + A
	C = 3
	t = z + B<<(uint(C)%32)
	av = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_wrap_i64(av)<<(uint(e)%32) - d
	D = base.I32_wrap_i64(int64(uint64(av)>>32))<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	k = z + n<<(uint(C)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = u + B
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F&A == 0 {
		goto h
	}
	v = t
	L = E
	h = k
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	N = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b+32, l2)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if N != 0 {
		g = N
		goto a
	}
	if uint32(v) < uint32(h) {
		goto j
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	at = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, b+32, l2)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if at != 0 {
		g = at
		goto a
	}
e:
	au = s + 1
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(au) < uint32(bc) {
		l = n
		s = au
		goto g
	}
	g = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return g
c:
	g = 20
	goto a
f:
	g = 6
	goto a
h:
	G = aB<<(uint(e)%32) - d
	H = aA<<(uint(e)%32) - d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u+n))))
	if I&1 != 0 {
		goto l
	}
	if (I^F)&2 != 0 {
		goto c
	}
	J = 2
	aC = base.I32_div_s(G+D, J)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = base.I32_div_s(H+base.I32_wrap_i64(aw), J)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	K = k
m:
	v = t - 8
	L = u + l
	h = K
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	K = k - 8
	goto m
b:
	m.StepsLeft = c
	return 0
j:
	f = v
	i = L
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = f + 8
	P = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if Q&P != 0 {
		goto o
	}
	R = Q & 2
p:
	switch R {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	af = f + 16
	if uint32(h) < uint32(af) {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if aW&3 != 2 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX<<(uint(e)%32) - d
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY<<(uint(e)%32) - d
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = aZ<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ah = a0<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = f + 24
	if uint32(ai) <= uint32(h) {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	as = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+24, b+16, b+32, l2)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if as == 0 {
		goto e
	}
	g = as
	goto a
d:
	if uint32(q) < uint32(h) {
		f = q
		i = x
		goto n
	}
	goto k
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = aK<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = aL<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if uint32(O) < uint32(h) {
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ae = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, b+40, b+32, l2)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if ae == 0 {
		goto e
	}
	g = ae
	goto a
r:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG<<(uint(e)%32) - d
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH<<(uint(e)%32) - d
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	S = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, b+24, l2)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if S != 0 {
		g = S
		goto a
	}
	q = O
	x = i + 1
	goto d
o:
	R = P
	goto p
t:
	j = f + 16
	V = U
	o = i + 2
	W = T
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = aM<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = aN<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	aa = 1
	if X&aa != 0 {
		goto w
	}
	w = X & 2
x:
	if w != 0 {
		goto y
	}
	ac = 2
	aQ = base.I32_div_s(V+Z, ac)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = base.I32_div_s(W+Y, ac)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ad = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, b+40, b+16, l2)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ad != 0 {
		g = ad
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	if uint32(j) < uint32(h) {
		j = j + 8
		V = base.I32_wrap_i64(int64(uint64(y) >> 32))
		o = o + 1
		W = base.I32_wrap_i64(y)
		goto v
	}
	goto u
w:
	w = aa
	goto x
y:
	if w != 1 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ab = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, b+40, b+24, l2)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if ab == 0 {
		q = j
		x = o
		goto d
	}
	g = ab
	goto a
s:
	aj = 3
	ak = i + aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = a1<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	an = a2<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	p = al & aj
	if p == 2 {
		goto z
	}
	if al&1 == 0 {
		goto c
	}
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	ap = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+24, b+16, b+8, l2)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if ap != 0 {
		g = ap
		goto a
	}
	a7 = base.B2i32(p == 2)
	if p == 2 {
		goto B
	}
	aq = ai
C:
	if p == 2 {
		goto D
	}
	ar = ak
E:
	q = aq
	x = ar
	goto d
z:
	ao = 2
	a3 = base.I32_div_s(an+ah, ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = base.I32_div_s(ag+am, ao)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	goto A
B:
	aq = af
	goto C
D:
	ar = i + 2
	goto E
}
func Fn14229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var U, d, f, aT, l, V, W, n, o, X, Y, p, q, Z, aa, r int32
	var s, ab, ac, t, ad, ae, af, ag, ah, u, v, ai, aj, w, x, ak int32
	var al, y, z, am, an, A, ao, ap, B, aq, ar, C, as, D, at, au int32
	var E, g, F, av, G, e, aw, ax, ay, aU, H, I, az, aA, aV, aW int32
	var aB, J, h, aC, aD, aX, K, L, aE, i, aF, N, aG, O, aH, aI int32
	var P, aJ, aK, j, aL, aY, aZ, aM, aN, aO, aP, Q, R, aQ, k, aR int32
	var S, a0, a1, a2, c, aS, T int32
	_ = aX
	U = 0
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if d != 117 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f != 110 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aT != 105 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((l-71)&255) < 250 {
		goto g
	}
	V = l - 55
h:
	W = l - 48
	if 9 < uint32(W) {
		goto i
	}
	n = W
j:
	if 15 < uint32(n) {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((o-71)&255) < 250 {
		goto k
	}
	X = o - 55
l:
	Y = o - 48
	if 9 < uint32(Y) {
		goto m
	}
	p = Y
n:
	if 15 < uint32(p) {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((q-71)&255) < 250 {
		goto o
	}
	Z = q - 55
p:
	aa = q - 48
	if 9 < uint32(aa) {
		goto q
	}
	r = aa
r:
	if 15 < uint32(r) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((s-71)&255) < 250 {
		goto s
	}
	ab = s - 55
t:
	ac = s - 48
	if 9 < uint32(ac) {
		goto u
	}
	t = ac
v:
	if 15 < uint32(t) {
		goto a
	}
	ad = 4
	ae = t | (r|(n<<8|p<<(uint(ad)%32)))<<(uint(ad)%32)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
	if af == 0 {
		T = ae
		goto d
	}
	if af != 46 {
		goto a
	}
	m.StepsLeft = b
	return ae | -2147483648
w:
	m.StepsLeft = b
	return g | -2147483648
d:
	m.StepsLeft = b
	return T
b:
	G = d
	e = U
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = G & 255
	ax = 0
	if base.B2i32(aw == ax)|base.B2i32(aw == 46) == ax {
		goto y
	}
	if e == 0 {
		goto z
	}
	H = 52
	I = U
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = H + I
	aA = az & -2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[62]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[63]))))
	aB = aV<<8 | aW
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[64]))))
	h = J & 127
	if h == d {
		goto B
	}
	aC = 1
	aD = int32(uint32(az) >> (uint(aC) % 32))
	aX = base.B2i32(h < d)
	if h < d {
		goto C
	}
	K = I
D:
	if h < d {
		goto E
	}
	L = aD
F:
	if K < L {
		H = L
		I = K
		goto A
	}
	c = 0
c:
	if G&255 == 46 {
		goto G
	}
	aS = c
H:
	T = aS
	goto d
a:
	if uint32((f-71)&255) < 250 {
		goto I
	}
	ag = f - 55
J:
	ah = f - 48
	if 9 < uint32(ah) {
		goto K
	}
	u = ah
L:
	if 15 < uint32(u) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((v-71)&255) < 250 {
		goto M
	}
	ai = v - 55
N:
	aj = v - 48
	if 9 < uint32(aj) {
		goto O
	}
	w = aj
P:
	if 15 < uint32(w) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((x-71)&255) < 250 {
		goto Q
	}
	ak = x - 55
R:
	al = x - 48
	if 9 < uint32(al) {
		goto S
	}
	y = al
T:
	if 15 < uint32(y) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((z-71)&255) < 250 {
		goto U
	}
	am = z - 55
V:
	an = z - 48
	if 9 < uint32(an) {
		goto W
	}
	A = an
X:
	if 15 < uint32(A) {
		goto b
	}
	ao = 4
	ap = A | (y|(u<<8|w<<(uint(ao)%32)))<<(uint(ao)%32)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((B-71)&255) < 250 {
		goto Y
	}
	aq = B - 55
Z:
	ar = B - 48
	if 9 < uint32(ar) {
		goto aa
	}
	C = ar
ab:
	if 15 < uint32(C) {
		g = ap
		F = l0 + 5
		goto e
	}
	as = C | ap<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((D-71)&255) < 250 {
		goto ac
	}
	at = D - 55
ad:
	au = D - 48
	if 9 < uint32(au) {
		goto ae
	}
	E = au
af:
	if 15 < uint32(E) {
		g = as
		F = l0 + 6
		goto e
	}
	g = E | as<<4
	F = l0 + 7
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if av == 0 {
		T = g
		goto d
	}
	if av == 46 {
		goto w
	}
	goto b
g:
	V = 16
	goto h
i:
	n = V
	goto j
k:
	X = 16
	goto l
m:
	p = X
	goto n
o:
	Z = 16
	goto p
q:
	r = Z
	goto r
s:
	ab = 16
	goto t
u:
	t = ab
	goto v
I:
	ag = 16
	goto J
K:
	u = ag
	goto L
M:
	ai = 16
	goto N
O:
	w = ai
	goto P
Q:
	ak = 16
	goto R
S:
	y = ak
	goto T
U:
	am = 16
	goto V
W:
	A = am
	goto X
Y:
	aq = 16
	goto Z
aa:
	C = aq
	goto ab
ac:
	at = 16
	goto ad
ae:
	E = at
	goto af
y:
	ay = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+ay))))
	G = aU
	e = e + ay
	goto x
z:
	m.StepsLeft = b
	return 0
B:
	aE = aB + 11345824
	if e != 1 {
		goto ag
	}
	k = aE
	aR = J
ah:
	S = 0
	if base.I32_extend8_s(aR) < S {
		c = S
		goto c
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= a0 {
		c = S
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	c = a1 | a2<<8
	goto c
C:
	K = aD + aC
	goto D
E:
	L = H
	goto F
ag:
	i = aE
	aF = J
	N = l0 + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	O = aG & 127
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = base.I32_extend8_s(aG)
	if base.I32_extend8_s(aF) < 0 {
		goto aj
	}
	P = 0
	if O == P {
		c = P
		goto c
	}
	aJ = 1
	if 0 <= aI {
		goto ak
	}
	aK = 3
al:
	j = i + aK + 1
	aL = O + aJ
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aM = aY | aZ<<8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[64]))))
	if aN&127 == aH {
		goto an
	}
	aO = 1
	aP = aL - aO
	if aO < aP {
		j = j + 2
		aL = aP
		goto am
	}
	c = P
	goto c
ao:
	k = Q
	aR = R
	goto ah
f:
	aQ = N + 1
	if l0+e != aQ {
		i = Q
		aF = R
		N = aQ
		goto ai
	}
	goto ao
ap:
	c = 0
	goto c
aj:
	if aH != O {
		goto ap
	}
	Q = i + 1
	R = aI
	goto f
ak:
	aK = aJ
	goto al
an:
	Q = aM + 11345824
	R = aN
	goto f
G:
	aS = c | -2147483648
	goto H
}
func Fn14719(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var d, c, g, r, h, s, C, j, u, Z, D, E, aa, e, k, v int32
	var ab, F, G, ac, i, l, w, ad, H, I, ae, f, n, x, af, J int32
	var K, ag, t, o, y, ah, L, N, ai, p, q, z, aj, O, P, ak int32
	var Q, W, X, Y, R, A, S, B, al, T, U, V, am int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= C {
		goto a
	}
	j = C
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s < j {
		goto a
	}
	u = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u <= g {
		goto o
	}
	j = j + 1
	goto m
b:
	if s <= e {
		goto c
	}
	k = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k < e {
		goto c
	}
	v = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v <= g {
		goto r
	}
	k = k - 1
	goto p
a:
	e = C
	goto b
o:
	Z = *(*int32)(unsafe.Add(b, uint32(h+j<<2)))
	D = c
	E = Z + u<<6 + c<<1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(D <= d) {
		u = u + 1
		goto n
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if aa == 0 {
		D = D + 1
		E = E + 2
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = j
	goto b
d:
	if g <= r {
		goto e
	}
	l = r
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < l {
		goto e
	}
	w = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w <= i {
		goto v
	}
	l = l + 1
	goto t
c:
	i = s
	goto d
r:
	ab = *(*int32)(unsafe.Add(b, uint32(h+k<<2)))
	F = c
	G = ab + v<<6 + c<<1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(F <= d) {
		v = v + 1
		goto q
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if ac == 0 {
		F = F + 1
		G = G + 2
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = k
	i = k
	goto d
f:
	if g <= f {
		goto g
	}
	n = g
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n < f {
		goto g
	}
	x = e
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x <= i {
		goto z
	}
	n = n - 1
	goto x
e:
	f = r
	goto f
v:
	ad = *(*int32)(unsafe.Add(b, uint32(h+w<<2)))
	H = c
	I = ad + l<<6 + c<<1
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(H <= d) {
		w = w + 1
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if ae == 0 {
		H = H + 1
		I = I + 2
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	f = l
	goto f
h:
	if d <= c {
		goto i
	}
	o = c
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < o {
		goto i
	}
	y = e
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y <= i {
		goto D
	}
	o = o + 1
	goto B
g:
	t = g
	goto h
z:
	af = *(*int32)(unsafe.Add(b, uint32(h+x<<2)))
	J = c
	K = af + n<<6 + c<<1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(J <= d) {
		x = x + 1
		goto y
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if ag == 0 {
		J = J + 1
		K = K + 2
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = n
	t = n
	goto h
j:
	if d <= p {
		goto k
	}
	q = d
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q < p {
		goto k
	}
	z = e
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z <= i {
		goto H
	}
	q = q - 1
	goto F
i:
	p = c
	goto j
D:
	ah = *(*int32)(unsafe.Add(b, uint32(h+y<<2)))
	L = f
	N = ah + f<<6 + o<<1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(L <= t) {
		y = y + 1
		goto C
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(N))))
	if ai == 0 {
		L = L + 1
		N = N - -64
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = o
	p = o
	goto j
l:
	W = (t - f) * 12
	X = (i - e) << 4
	Y = (Q - p) << 3
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = W*W + X*X + Y*Y
	R = 0
	A = e
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A <= i {
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = R
	m.StepsLeft = a
	return
k:
	Q = d
	goto l
H:
	aj = *(*int32)(unsafe.Add(b, uint32(h+z<<2)))
	O = f
	P = aj + f<<6 + q<<1
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(O <= t) {
		z = z + 1
		goto G
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
	if ak == 0 {
		O = O + 1
		P = P - -64
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = q
	Q = q
	goto l
M:
	R = S
	A = A + 1
	goto J
K:
	S = R
	B = f
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t < B {
		goto M
	}
	al = *(*int32)(unsafe.Add(b, uint32(h+A<<2)))
	T = al + B<<6 + p<<1
	U = S
	V = p
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(V <= Q) {
		S = U
		B = B + 1
		goto N
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(T))))
	T = T + 2
	U = U + base.B2i32(am != 0)
	V = V + 1
	goto O
}
func Fn15194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ac, ad, d, ae, q, af, ag, c, e, ah, r, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, f, C, D, ai, aj, ak, E, al, am, b6, an, ao, ap int32
	var F, aq, j, ar, as, b7, b8, b9, ca, at, au, av, aw, o, s, ax int32
	var ay, G, H, az, I, aA, aB, aC, aD, t, aE, aF, J, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, u, aR, aS, cb, aT, K, aU, p int32
	var L, N, g, v, w, x, k, aV, O, aW, aX, l, aY, aZ, a0, cc int32
	var cd, ce, cf, y, P, a1, a2, Q, a3, a4, a5, a6, a7, R, a8, a9 int32
	var ba, bb, cg, bc, bd, be, bf, z, bg, S, bh, bi, bj, bk, T, bl int32
	var bm, bn, ch, bo, bp, bq, U, V, br, bs, n, bt, bu, bv, ci, cj int32
	var ck, cl, bw, W, bx, by, i, h, bz, bA, X, Y, bB, Z, bC, bD int32
	var bE, bF, A, bG, bH, aa, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, B, bU, cm, bV, ab, bW, bX int32
	ac = 0
	ad = l3 * 20
	d = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[65])))
	if uint32(l2) <= uint32(d) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[66])))
	q = d - 1
	af = 3
	ag = q & af
	c = l1
	e = ac
	ah = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(l3 != 10) == 0 {
		goto h
	}
	C = c + 1
	if q == 0 {
		o = r
		s = C
		goto c
	}
	if ag == 0 {
		goto i
	}
	D = C
	ai = r
	aj = q
	ak = ag
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	al = aj - E
	am = D + E
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	an = b6 + l3*ai
	ao = ak - E
	if ao != 0 {
		D = am
		ai = an
		aj = al
		ak = ao
		goto j
	}
	ap = am
	F = an
	aq = al
k:
	if base.B2i32(uint32(d-2) < uint32(af)) == 0 {
		goto l
	}
	aw = F
m:
	o = aw
	s = c + d
c:
	if e == 0 {
		goto n
	}
	ax = int32(uint32(ae) >> 16)
	ay = ae & 65535
	G = l0
	H = l0
	az = e
	I = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(H)))
	aB = 65535
	aC = aA & aB
	aD = aC * ay
	t = 16
	aE = int32(uint32(aA) >> (uint(t) % 32))
	aF = aE * ay
	J = aF + aC*ax + int32(uint32(aD)>>(uint(t)%32))
	aG = aD&aB + I + J<<(uint(t)%32)
	*(*int32)(unsafe.Add(b, uint32(G))) = aG
	aH = aE * ax
	if uint32(J) < uint32(aF) {
		goto p
	}
	aI = aH
q:
	aJ = int32(uint32(J)>>(uint(t)%32)) + aI + base.B2i32(uint32(aG) < uint32(I))
	aK = 4
	aL = az - 1
	if aL != 0 {
		G = G + aK
		H = H + aK
		az = aL
		I = aJ
		goto o
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	aN = o + aM
	*(*int32)(unsafe.Add(b, uint32(l0))) = aN
	aO = 0
	if uint32(aM) <= uint32(aN) {
		K = aO
		goto d
	}
	aP = 1
	if e <= aP {
		goto r
	}
	aQ = e
s:
	u = l0 + 4
	aR = aQ
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = aR - 1
	if aS == 0 {
		goto u
	}
	cb = *(*int32)(unsafe.Add(b, uint32(u)))
	aT = cb + 1
	*(*int32)(unsafe.Add(b, uint32(u))) = aT
	if aT == 0 {
		u = u + 4
		aR = aS
		goto t
	}
	K = aO
d:
	aU = K + aJ
	if aU == 0 {
		p = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0+e<<2))) = aU
	p = e + 1
b:
	L = d + ah
	if uint32(L) < uint32(l2) {
		c = s
		e = p
		ah = L
		goto g
	}
	N = s
	g = p
	v = L
v:
	w = N + 1
	x = 10
	k = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if l3 == x {
		goto w
	}
	bf = l2 + d
	z = bf + (v ^ -1)
	if z <= 0 {
		goto x
	}
	bg = z & 3
	if bg == 0 {
		goto y
	}
	S = w
	bh = l3
	bi = k
	bj = z
	bk = bg
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 1
	bl = bj - T
	bm = l3 * bh
	bn = S + T
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bo = ch + l3*bi
	bp = bk - T
	if bp != 0 {
		S = bn
		bh = bm
		bi = bo
		bj = bl
		bk = bp
		goto z
	}
	bq = bn
	U = bm
	V = bo
	br = bl
A:
	if uint32(bf-v-2) < 3 {
		i = U
		h = V
		goto a
	}
	bs = l3 * l3
	n = bq
	bt = U
	bu = V
	bv = br + 4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(n+3))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(n+1))))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bw = ci + (cj+(ck+(cl+l3*bu)*l3)*l3)*l3
	W = 4
	bx = bs * bs * bt
	by = bv - W
	if W < by {
		n = n + W
		bt = bx
		bu = bw
		bv = by
		goto B
	}
	i = bx
	h = bw
a:
	if g == 0 {
		goto C
	}
	bz = int32(uint32(i) >> 16)
	bA = i & 65535
	X = l0
	Y = l0
	bB = g
	Z = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = *(*int32)(unsafe.Add(b, uint32(Y)))
	bD = 65535
	bE = bC & bD
	bF = bE * bA
	A = 16
	bG = int32(uint32(bC) >> (uint(A) % 32))
	bH = bG * bA
	aa = bH + bE*bz + int32(uint32(bF)>>(uint(A)%32))
	bI = bF&bD + Z + aa<<(uint(A)%32)
	*(*int32)(unsafe.Add(b, uint32(X))) = bI
	bJ = bG * bz
	if uint32(aa) < uint32(bH) {
		goto E
	}
	bK = bJ
F:
	bL = int32(uint32(aa)>>(uint(A)%32)) + bK + base.B2i32(uint32(bI) < uint32(Z))
	bM = 4
	bN = bB - 1
	if bN != 0 {
		X = X + bM
		Y = Y + bM
		bB = bN
		Z = bL
		goto D
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l0)))
	bP = bO + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = bP
	bQ = 0
	if uint32(bO) <= uint32(bP) {
		ab = bQ
		goto e
	}
	bR = 1
	if g <= bR {
		goto G
	}
	bS = g
H:
	bT = bS
	B = l0 + 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = bT - 1
	if bU == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(b, uint32(B)))
	bV = cm + 1
	*(*int32)(unsafe.Add(b, uint32(B))) = bV
	if bV == 0 {
		bT = bU
		B = B + 4
		goto I
	}
	ab = bQ
e:
	bW = bL + ab
	if bW != 0 {
		goto K
	}
	bX = g
L:
	m.StepsLeft = a
	return bX
f:
	N = l1
	g = ac
	v = d
	goto v
h:
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	f = 10
	o = bY + (bZ+(b0+(b1+(b2+(b3+(b4+(b5+r*f)*f)*f)*f)*f)*f)*f)*f
	s = c + 9
	goto c
i:
	ap = C
	F = r
	aq = q
	goto k
l:
	j = ap
	ar = F
	as = aq
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(j+3))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(j+2))))
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(j+1))))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	at = b7 + (b8+(b9+(ca+l3*ar)*l3)*l3)*l3
	au = 4
	av = as - au
	if av != 0 {
		j = j + au
		ar = at
		as = av
		goto M
	}
	aw = at
	goto m
n:
	if o != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = o
		p = 1
		goto b
	}
	p = 0
	goto b
p:
	aI = aH + 65536
	goto q
r:
	aQ = aP
	goto s
u:
	K = 1
	goto d
w:
	aV = l2 - v
	O = aV + 8
	if O <= 0 {
		i = x
		h = k
		goto a
	}
	aW = 3
	aX = O & aW
	if uint32(aW) <= uint32(aV+7) {
		goto N
	}
	a4 = w
	a5 = x
	a6 = k
O:
	a7 = aX
	R = a4
	a8 = a5
	a9 = a6
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = 10
	bb = a8 * ba
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bc = cg + a9*ba
	bd = 1
	be = a7 - bd
	if be != 0 {
		a7 = be
		R = R + bd
		a8 = bb
		a9 = bc
		goto P
	}
	i = bb
	h = bc
	goto a
N:
	l = w
	aY = x
	aZ = k
	a0 = O & 2147483644
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(l+3))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l+2))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	y = 10
	P = cc + (cd+(ce+(cf+aZ*y)*y)*y)*y
	a1 = 4
	a2 = l + a1
	Q = aY * 10000
	a3 = a0 - a1
	if a3 != 0 {
		l = a2
		aY = Q
		aZ = P
		a0 = a3
		goto Q
	}
	if aX == 0 {
		i = Q
		h = P
		goto a
	}
	a4 = a2
	a5 = Q
	a6 = P
	goto O
x:
	i = l3
	h = k
	goto a
y:
	bq = w
	U = l3
	V = k
	br = z
	goto A
C:
	if h != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = h
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
E:
	bK = bJ + 65536
	goto F
G:
	bS = bR
	goto H
J:
	ab = 1
	goto e
K:
	*(*int32)(unsafe.Add(b, uint32(l0+g<<2))) = bW
	bX = g + 1
	goto L
}
func Fn16297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, aP, w, aQ, aR, g, x, h, U, aS, aT, V, aU, o, W int32
	var X, i, aV, aW, y, aX, Y, aY, Z, aa, G, ab, ac, aZ, H, ad int32
	var ae, a0, af, a1, ag, a2, I, a3, d, z, A, B, a4, a5, p, a6 int32
	var a7, a8, a9, ba, q, r, ah, bb, e, C, j, ai, bc, bd, aj, be int32
	var s, ak, al, t, bf, bg, D, bh, am, bi, an, ao, J, ap, aq, bj int32
	var K, ar, as, bk, at, bl, au, bm, av, aw, L, bn, k, N, O, P int32
	var bo, ax, f, bp, bq, br, bs, bt, bu, bv, bw, u, E, bx, ay, Q int32
	var l, by, az, R, aA, bz, aB, bA, bB, aC, aD, bC, bD, bE, bF, bG int32
	var aE, S, bH, F, bI, aF, aG, bJ, bK, bL, bM, bN, n, bO, bP, aH int32
	var aI, aJ, aK, T, aL, aM, aN, aO, bQ, bR int32
	_, _, _, _, _, _ = bD, bF, bJ, bM, bO, bQ
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	aP = m.G0
	w = aP - 80
	m.G0 = w
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if aQ == aR {
		goto q
	}
	if l2 == l1 {
		q = l1
		goto b
	}
	g = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = g + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if h&63488 != 55296 {
		goto r
	}
	V = 0
	if base.B2i32(h&1024 == V)&base.B2i32(x != l2) == V {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if W&64512 != 56320 {
		I = o
		goto h
	}
	X = g + 4
	i = h<<10 + W - 56613888
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV <= i {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if aX != 0 {
		goto u
	}
	Y = 2040
v:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(y+i>>14<<1+Y))))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(y+int32(uint32(i)>>8)&62+aY<<1))))
	aa = Z & 65535
	G = int32(uint32(i) >> 4)
	ab = G & 31
	if 0 <= Z {
		goto w
	}
	H = 1
	ad = 2
	ae = y + aa&32767<<(uint(H)%32) + G&24<<(uint(H)%32) + int32(uint32(ab)>>(uint(ad)%32))&6
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	af = G & 7 << (uint(H) % 32)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ae+af)+2)))
	ag = a0<<(uint(af+ad)%32)&196608 | a1
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = X
	z = a2
	A = i
	B = ag + i&15
d:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if uint32(A) < uint32(a4) {
		q = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(a5+B<<1))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if uint32(p) < uint32(a6) {
		q = g
		goto b
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(a7) <= uint32(p) {
		goto y
	}
z:
	if p&1 != 0 {
		goto A
	}
	if d != l2 {
		g = d
		goto g
	}
	q = d
b:
	r = q
e:
	if r == l1 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	e = bb
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == ah {
		u = e
		goto c
	}
	C = e - 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if j&63488 != 55296 {
		goto C
	}
	if j&1024 != 0 {
		goto D
	}
	aj = 0
E:
	if aj == 0 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ak = e - 4
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if al&64512 != 55296 {
		L = s
		goto j
	}
	t = j + al<<10 - 56613888
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bf <= t {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+22)))
	if bh != 0 {
		goto H
	}
	am = 2040
I:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(D+t>>14<<1+am))))
	an = int32(*(*int16)(unsafe.Add(a, uint32(D+int32(uint32(t)>>8)&62+bi<<1))))
	ao = an & 65535
	J = int32(uint32(t) >> 4)
	ap = J & 31
	if 0 <= an {
		goto J
	}
	K = 1
	ar = 2
	as = D + ao&32767<<(uint(K)%32) + J&24<<(uint(K)%32) + int32(uint32(ap)>>(uint(ar)%32))&6
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	at = J & 7 << (uint(K) % 32)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(as+at)+2)))
	au = bk<<(uint(at+ar)%32)&196608 | bl
K:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = bm
	aw = au + t&15
L:
	k = ak
	N = av
	O = t
	P = aw
k:
	bo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ax = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(bo+P<<(uint(ax)%32)))))
	if f&ax == 0 {
		goto f
	}
	if base.B2i32(v == 0)|base.B2i32(f == 1) != 0 {
		u = e
		goto c
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(f) < uint32(bp) {
		goto l
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bq) <= uint32(f) {
		goto l
	}
	if 3 <= uint32(f&6) {
		goto f
	}
	u = e
c:
	E = u
m:
	bx = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ay = bx - E
	Q = ay >> 1
	m.StepsLeft = b - 1
	l = Fn15595(m, w+16, E, Q)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ay < az-R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if bB&2 != 0 {
		goto N
	}
	aC = bA
O:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aC
	aD = R
P:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = aD
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(bC)
	m.StepsLeft = b - 1
	bD = Fn15613(m, l4, l)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn15588(m, l, l1, 0, (r-l1)>>1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	S = base.I32_extend16_s(aE)
	if aE&17 != 0 {
		F = 0
		goto n
	}
	if S&2 != 0 {
		F = l + 6
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	F = bH
n:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if S < 0 {
		goto Q
	}
	aF = S >> 5
R:
	aG = 1
	m.StepsLeft = b - 1
	bJ = Fn16158(m, c, F, F+aF<<(uint(aG)%32), v, aG, l5, l6)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	bM = Fn15607(m, l)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if 0 < bL {
		goto o
	}
	n = r
p:
	if l3 != 0 {
		goto S
	}
	if l2 != 0 {
		goto T
	}
	aH = 0
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aI == aH {
		aM = n
		goto U
	}
	aJ = n
	aK = aI
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto W
	}
	T = aJ + 2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aL != aH {
		aJ = T
		aK = aL
		goto V
	}
	aM = T
U:
	aN = aM
X:
	aO = aN
Y:
	m.StepsLeft = b - 1
	bQ = Fn16139(m, l5, n, aO, l6)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
o:
	m.G0 = w + 80
	m.StepsLeft = b
	return
q:
	n = l1
	goto p
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+int32(uint32(h)>>5)&2046))))
	d = x
	z = U
	A = h
	B = aT + h&63
	goto d
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d = x
	z = I
	A = h
	B = a3 - 1
	goto d
s:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = aU
	goto h
t:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = X
	z = o
	A = i
	B = aW - 2
	goto d
u:
	Y = 128
	goto v
w:
	ac = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(y+ab<<(uint(ac)%32)+aa<<(uint(ac)%32)))))
	ag = aZ
	goto x
y:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(p) < uint32(a8) {
		q = g
		goto b
	}
	goto z
A:
	if v == 0 {
		r = d
		goto e
	}
	if p == 1 {
		r = d
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9+p&65534))))
	if uint32(ba) < 512 {
		r = d
		goto e
	}
	if d != l2 {
		g = d
		goto g
	}
	q = d
	goto b
B:
	n = l1
	goto p
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc+int32(uint32(j)>>5)&2046))))
	k = C
	N = ai
	O = j
	P = bd + j&63
	goto k
j:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = C
	N = L
	O = j
	P = bn - 1
	goto k
D:
	aj = base.B2i32(C != ah)
	goto E
F:
	be = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = be
	goto j
G:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = s
	aw = bg - 2
	goto L
H:
	am = 128
	goto I
J:
	aq = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D+ap<<(uint(aq)%32)+ao<<(uint(aq)%32)))))
	au = bj
	goto K
f:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if uint32(O) < uint32(bt) {
		E = k
		goto m
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if uint32(f) < uint32(bu) {
		E = k
		goto m
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(f) < uint32(bv) {
		e = k
		goto i
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bw) <= uint32(f) {
		e = k
		goto i
	}
	u = k
	goto c
l:
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+f&65534))))
	if uint32(bs) < 512 {
		u = e
		goto c
	}
	goto f
a:
	m.StepsLeft = b
	return
M:
	aA = az - Q<<1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = aA
	bz = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bz + Q
	aD = aA
	goto P
N:
	aC = 29
	goto O
Q:
	aF = bI
	goto R
S:
	m.StepsLeft = b - 1
	bO = Fn16158(m, c, n, l2, v, 1, l5, l6)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto o
T:
	aO = l2
	goto Y
W:
	aN = 0
	goto X
}
func Fn18413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Q, R, c, az, S, aA, aB, B, T, aC, C, i, H, U, V, d int32
	var aD, p, q, aE, aF, W, aG, I, X, D, Y, Z, r, s, k, aH int32
	var aa, ab, J, aI, K, L, aJ, N, ac, h, ad, ae, af, j, b, ag int32
	var aK, aL, f, aM, t, aN, ah, aO, aP, aQ, aR, aS, aT, u, aU, ai int32
	var aV, aW, aX, aj, aY, aZ, a0, ak, a1, a2, v, a3, a4, l, a5, a6 int32
	var a7, a8, a9, ba, al, O, bb, bc, n, bd, am, o, be, bf, bg, bh int32
	var an, bi, bj, bk, ao, bl, bm, w, bn, ap, aq, bo, E, ar, as, at int32
	var F, x, y, G, P, au, z, A, bp, av int32
	var g, aw, ax, ay int64
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if R == Q {
		goto i
	}
	d = R
j:
	aD = m.G0
	p = aD - 16
	m.G0 = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+376))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = aF
	W = int32(*(*uint16)(unsafe.Add(a, uint32(q)+240)))
	if W&17 != 0 {
		I = 0
		goto g
	}
	if W&2 != 0 {
		I = q + 242
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+252))
	I = aG
g:
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = I
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	D = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if D != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+732)) = l1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	r = l4
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+736))
	k = *(*int32)(unsafe.Add(a, uint32(d)+732))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if aa < 0 {
		goto n
	}
	ab = aa >> 5
o:
	if s < ab {
		goto p
	}
	av = r
q:
	m.G0 = p + 16
	m.StepsLeft = e
	return av
i:
	m.StepsLeft = e - 1
	c = Fn15493(m, 744)
	a = m.M
	e = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto h
	}
	if c == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+380))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+396)) = g
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+412)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	T = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 43754900
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 301989888
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 380
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+732)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aC
	C = c + 468
	i = Q
s:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(i) < 40 {
		goto t
	}
	H = 4480
u:
	if uint32(i) < 19 {
		goto v
	}
	U = H
w:
	*(*int32)(unsafe.Add(a, uint32(C-4))) = (U+i)<<13 | 455
	if i != 66 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = c + 464
	d = c
	goto j
h:
	m.StepsLeft = e
	return 0
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = S
	m.StepsLeft = e
	return S
t:
	H = 4430
	goto u
v:
	U = 4352
	goto w
x:
	if uint32(i+1) < 19 {
		goto y
	}
	V = H
z:
	*(*int32)(unsafe.Add(a, uint32(C))) = (V+i)<<13 + 8647
	C = C + 8
	i = i + 2
	goto s
y:
	V = 4352
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(D)+132)) = 0
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	if Y&1 != 0 {
		goto A
	}
	Z = Y & 30
B:
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(Z)
	goto l
A:
	Z = 2
	goto B
n:
	ab = aH
	goto o
p:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if K < J {
		goto C
	}
	L = K >> 5
D:
	if uint32(L) <= uint32(s) {
		j = 65535
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if K&2 != 0 {
		goto E
	}
	N = aJ
F:
	ac = N + s<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if h&63488 != 55296 {
		j = h
		goto a
	}
	if h&1024 == 0 {
		goto G
	}
	if s <= 0 {
		j = h
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if af&64512 != 55296 {
		j = h
		goto a
	}
	j = h + af<<10 - 56613888
a:
	b = j
H:
	if uint32(b) < 65536 {
		goto I
	}
	ag = 2
J:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+736))
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = ag + aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+376))
	f = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aM != 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai != 0 {
		goto L
	}
	if 1114112 <= uint32(b) {
		goto M
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	if a5 <= b {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if b&2096128 == 55296 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)&8388604)))
	al = ba + int32(uint32(b)>>5)&63
P:
	O = 2
	bb = *(*int32)(unsafe.Add(a, uint32(l+al<<(uint(O)%32)+2176)))
	bc = *(*int32)(unsafe.Add(a, uint32(a9+bb<<(uint(O)%32)+b&31<<(uint(O)%32))))
	n = bc
b:
	if n == 192 {
		goto Q
	}
	ap = d + 380
	aq = n
R:
	m.StepsLeft = e - 1
	Fn16173(m, d, ap, b, aq, 1, p+12)
	a = m.M
	e = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E <= 0 {
		A = r
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = 0
	if E != 1 {
		goto S
	}
	au = as
	z = r
T:
	ay = *(*int64)(unsafe.Add(a, uint32(ar+au<<3)))
	if ay == 0 {
		A = z
		goto f
	}
	if z <= 30 {
		goto U
	}
V:
	A = z + 1
f:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bp <= 0 {
		r = A
		goto m
	}
	av = A
	goto q
C:
	L = aI
	goto D
E:
	N = k + 6
	goto F
G:
	ad = s + 1
	if ad == L {
		j = h
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(N+ad<<1))))
	if ae&64512 != 56320 {
		j = h
		goto a
	}
	b = h<<10 + ae - 56613888
	goto H
I:
	ag = 1
	goto J
K:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(b) <= 55295 {
		goto W
	}
	if uint32(b) <= 65535 {
		goto X
	}
	if 1114112 <= uint32(b) {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aQ <= b {
		goto Z
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(b)>>10)&4194302)+uint32(_consts[69]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(b)>>4)&126+aS<<1))))
	u = b&31 + aT<<2
c:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(t+u<<1))))
	n = aU
	goto b
W:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(b)>>4)&268435454))))
	u = b&31 + aN<<2
	goto c
X:
	if uint32(b) < 56320 {
		goto aa
	}
	ah = 0
ab:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(t+ah+int32(uint32(b)>>4)&268435454))))
	u = b&31 + aO<<2
	goto c
aa:
	ah = 640
	goto ab
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = aP + 128
	goto c
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	u = aR
	goto c
L:
	if uint32(b) <= 55295 {
		goto ac
	}
	if uint32(b) <= 65535 {
		goto ad
	}
	if 1114111 < uint32(b) {
		v = 128
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aZ <= b {
		goto ae
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>10)&4194302)+uint32(_consts[69]))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>4)&126+a1<<1))))
	v = b&31 + a2<<2
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(ai+v<<2)))
	n = a3
	goto b
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+int32(uint32(b)>>4)&268435454))))
	v = b&31 + aW<<2
	goto d
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(b) < 56320 {
		goto af
	}
	aj = 0
ag:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+aj+int32(uint32(b)>>4)&268435454))))
	v = b&31 + aY<<2
	goto d
af:
	aj = 640
	goto ag
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	v = a0
	goto d
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	n = a4
	goto b
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2-16)))
	n = a8
	goto b
O:
	al = int32(uint32(b)>>5) + 320
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+376))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(b) <= 55295 {
		goto ah
	}
	if uint32(b) <= 65535 {
		goto ai
	}
	if 1114111 < uint32(b) {
		w = 128
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if bj <= b {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>10)&4194302)+uint32(_consts[69]))))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>4)&126+bl<<1))))
	w = b&31 + bm<<2
e:
	bn = *(*int32)(unsafe.Add(a, uint32(be+w<<2)))
	ap = am
	aq = bn
	goto R
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+int32(uint32(b)>>4)&268435454))))
	w = b&31 + bg<<2
	goto e
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(b) < 56320 {
		goto ak
	}
	an = 0
al:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh+an+int32(uint32(b)>>4)&268435454))))
	w = b&31 + bi<<2
	goto e
ak:
	an = 640
	goto al
aj:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+36))
	w = bk
	goto e
S:
	at = as
	F = ar
	x = r
am:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aw = *(*int64)(unsafe.Add(a, uint32(F)))
	if base.B2i32(aw == 0) == 0 {
		goto an
	}
	y = x
ao:
	ax = *(*int64)(unsafe.Add(a, uint32(F+8)))
	if base.B2i32(ax == 0) == 0 {
		goto ap
	}
	G = y
aq:
	P = at + 2
	if E&2147483646 != P {
		at = P
		F = F + 16
		x = G
		goto am
	}
	if E&1 == 0 {
		A = G
		goto f
	}
	au = P
	z = G
	goto T
an:
	if x <= 30 {
		goto ar
	}
as:
	y = x + 1
	goto ao
ar:
	*(*int64)(unsafe.Add(a, uint32(l3+x<<3))) = aw
	goto as
ap:
	if y <= 30 {
		goto at
	}
au:
	G = y + 1
	goto aq
at:
	*(*int64)(unsafe.Add(a, uint32(l3+y<<3))) = ax
	goto au
U:
	*(*int64)(unsafe.Add(a, uint32(l3+z<<3))) = ay
	goto V
}
func Fn18580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aV, c, aW, o, E, ae, F, G, H, p, af, I, J, ag, aX int32
	var q, aY, ah, ai, aZ, aj, r, ak, a0, a1, a2, s, a3, al, am, a4 int32
	var an, a5, t, ao, ap, a6, K, aq, u, ar, a7, as, at, a8, au, v int32
	var a9, ba, av, L, w, aw, ax, ay, bb, az, N, bc, aA, bd, f, g int32
	var h, i, be, l, bf, bg, bh, O, aB, aC, x, P, Q, aD, aE, aF int32
	var bi, aG, R, bj, aH, bk, aI, S, T, U, aJ, aK, aL, aM, bl, y int32
	var z, bm, bn, bo, bp, k, V, A, n, j, aN, e, bq, W, aO, X int32
	var Y, Z, B, aP, aa, ab, aQ, C, br, ac, aR, bs, bt, aS, ad, bu int32
	var bv, D, aT, bw, aU, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO int32
	_, _ = bz, bG
	d = 0
	aV = m.G0
	c = aV - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	m.StepsLeft = a - 1
	Fn16610(m, d)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	if base.B2i32(E == 0)|base.B2i32(E != ae) != 0 {
		I = E
		J = ae
		goto h
	}
	F = l0 + 1
	G = 8733626
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if p == 0 {
		I = p
		J = H
		goto h
	}
	af = 1
	if p == H {
		F = F + af
		G = G + af
		goto q
	}
	I = p
	J = H
h:
	if I-J == 0 {
		goto r
	}
	if o&-2 != 2 {
		goto s
	}
	s = l1 + 48
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if a3 != 6 {
		goto t
	}
	an = *(*int32)(unsafe.Add(b, uint32(s)))
	if an != 0 {
		t = an
		goto i
	}
	a5 = *(*int32)(unsafe.Add(b, 12))
	K = a5
	aq = 0
u:
	u = l1 - -64
	ar = 16
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+72)))
	if a7 != 6 {
		goto v
	}
	au = *(*int32)(unsafe.Add(b, uint32(u)))
	if au != 0 {
		v = au
		goto j
	}
	av = 0
w:
	L = 0
	if o == 2 {
		l = L
		goto d
	}
	w = l1 + 80
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+88)))
	if aw != 6 {
		goto x
	}
	az = *(*int32)(unsafe.Add(b, uint32(w)))
	if az == 0 {
		l = L
		goto d
	}
	N = az
y:
	bc = *(*int32)(unsafe.Add(b, uint32(N)+12))
	aA = N + 16
	m.StepsLeft = a - 1
	bd = Fn23713(m, aA)
	b = m.M
	a = m.StepsLeft
	if bc == bd {
		l = aA
		goto d
	}
	f = w
	g = 17
	h = 3
	i = 9
b:
	m.StepsLeft = a - 1
	Fn691(m, i, h, 0, g, f)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	j = 512
	aN = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn5031(m, aN, j<<1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aO = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	if base.B2i32(W == 0)|base.B2i32(W != aO) != 0 {
		aa = W
		ab = aO
		goto k
	}
	X = l0 + 1
	Y = 8733626
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if B == 0 {
		aa = B
		ab = Z
		goto k
	}
	aP = 1
	if B == Z {
		X = X + aP
		Y = Y + aP
		goto A
	}
	aa = B
	ab = Z
k:
	if aa-ab == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	bu = Fn16190(m, V, n, k, e, j, c+28)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	D = bu
C:
	aT = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if 0 < aT {
		goto D
	}
E:
	if j < D {
		j = D
		aN = e
		goto z
	}
	if A != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	aU = Fn16606(m, e, D, c+28)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aU != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	bz = Fn4496(m, c+24, 0, 8918397, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, uint32(c)+28))
	bC = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn16616(m, bB, bC)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn4982(m, bE)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	goto c
e:
	m.StepsLeft = a - 1
	bm = Fn20273(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bo = Fn5039(m, bm)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = bo
	V = y
	A = 1
	n = z
	goto f
l:
	m.StepsLeft = a - 1
	Fn691(m, aJ, aM, 0, aL, aK)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
g:
	aJ = 9
	aK = S
	aL = T
	aM = U
	goto l
m:
	x = aC + 16
	P = 0
	if o == 1 {
		y = P
		z = x
		goto e
	}
	Q = l1 - -64
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+72)))
	if aD != 6 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(b, uint32(Q)))
	if aG == 0 {
		y = P
		z = x
		goto e
	}
	R = aG
J:
	bj = *(*int32)(unsafe.Add(b, uint32(R)+12))
	aH = R + 16
	m.StepsLeft = a - 1
	bk = Fn23713(m, aH)
	b = m.M
	a = m.StepsLeft
	if bj == bk {
		k = aH
		V = 0
		A = d
		n = x
		goto f
	}
	aI = 2
K:
	S = Q
	T = 17
	U = aI
	goto g
r:
	if uint32(o-3) <= 4294967293 {
		goto L
	}
	q = l1 + 48
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if aY != 6 {
		goto M
	}
	aj = *(*int32)(unsafe.Add(b, uint32(q)))
	if aj != 0 {
		r = aj
		goto n
	}
	aC = 0
	goto m
L:
	ag = 1
	m.StepsLeft = a - 1
	Fn690(m, ag, 2)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aJ = ag
	aK = d
	aL = d
	aM = d
	goto l
n:
	ak = 16
	a0 = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	a1 = Fn23713(m, r+ak)
	b = m.M
	a = m.StepsLeft
	if a0 == a1 {
		aC = r
		goto m
	}
	S = q
	T = ak
	U = 1
	goto g
M:
	ah = 1
	m.StepsLeft = a - 1
	ai = Fn708(m, q, ah)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ai != 0 {
		r = ai
		goto n
	}
	S = q
	T = 16
	U = ah
	goto g
d:
	if 158 <= uint32(K) {
		goto N
	}
	if K != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	bg = Fn20273(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = bg
P:
	aB = av + 16
	if l != 0 {
		k = l
		V = O
		A = 0
		n = aB
		goto f
	}
	y = O
	z = aB
	goto e
s:
	m.StepsLeft = a - 1
	Fn690(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = d
	g = d
	h = d
	i = 1
	goto b
i:
	ao = 16
	ap = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	a6 = Fn23713(m, t+ao)
	b = m.M
	a = m.StepsLeft
	if ap == a6 {
		K = ap
		aq = t
		goto u
	}
	f = s
	g = ao
	h = 1
	i = 9
	goto b
t:
	al = 1
	m.StepsLeft = a - 1
	am = Fn708(m, s, al)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if am != 0 {
		t = am
		goto i
	}
	f = s
	g = 16
	h = al
	i = 9
	goto b
j:
	a9 = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	ba = Fn23713(m, v+16)
	b = m.M
	a = m.StepsLeft
	if a9 == ba {
		av = v
		goto w
	}
	f = u
	g = ar
	h = 2
	i = 9
	goto b
v:
	as = 2
	m.StepsLeft = a - 1
	at = Fn708(m, u, as)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if at != 0 {
		v = at
		goto j
	}
	f = u
	g = ar
	h = as
	i = 9
	goto b
x:
	if aw == 1 {
		l = L
		goto d
	}
	ax = 3
	m.StepsLeft = a - 1
	ay = Fn708(m, w, ax)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ay != 0 {
		N = ay
		goto y
	}
	f = w
	g = 17
	h = ax
	i = 9
	goto b
N:
	m.StepsLeft = a - 1
	Fn16616(m, 1, 8640024)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	goto c
O:
	O = aq + 16
	goto P
I:
	if aD == 1 {
		y = P
		z = x
		goto e
	}
	aE = 2
	m.StepsLeft = a - 1
	aF = Fn708(m, Q, aE)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aF != 0 {
		R = aF
		goto J
	}
	aI = aE
	goto K
H:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l2))) = aU
	goto c
Q:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	m.StepsLeft = a - 1
	bG = Fn4496(m, c+24, 0, 8518330, c+16)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn16616(m, bI, bJ)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn4982(m, bL)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if e != 0 {
		goto R
	}
S:
	if A != 0 {
		goto T
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	goto c
B:
	aQ = 0
	C = c + 28
	if C == aQ {
		ad = aQ
		goto p
	}
	br = *(*int32)(unsafe.Add(b, uint32(C)))
	if br <= 0 {
		goto U
	}
	aS = 0
V:
	ad = aS
p:
	D = ad
	goto C
U:
	ac = 0
	if e|base.B2i32(j == ac) != 0 {
		goto W
	}
	aR = ac
X:
	if aR == 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	bs = Fn16186(m, 8650411, k, 43452439, 0, n, n, e, j, C)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aS = bs
	goto V
W:
	aR = base.B2i32(ac <= j)
	goto X
Y:
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	ad = 0
	goto p
D:
	if aT != 15 {
		goto Q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	goto E
F:
	m.StepsLeft = a - 1
	Fn4982(m, k)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto G
R:
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = a - 1
	Fn4982(m, k)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn19239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aM, d, aN, Q, R, S, e, i, j, s, t, T, U, V, u int32
	var v, W, w, x, X, f, aO, Y, Z, aa, ab, ac, ad, ae, y, k int32
	var z, aP, af, g, l, A, n, B, ag, ah, ai, C, D, aj, E, F int32
	var ak, h, aQ, al, am, an, ao, ap, aq, ar, G, p, as, at, au, q int32
	var av, H, aw, ax, I, ay, aR, az, aA, J, aB, aS, K, aT, aU, r int32
	var aV, aW, aX, aC, aY, aD, aZ, a0, a1, a2, L, aE, N, O, P, aF int32
	var a3, a4, a5, a6, aG, a7, a8, aH, a9, aI, ba, bb, bc, bd, be, c int32
	var aJ, bf, aK, aL int64
	_, _ = aO, aQ
	o = 0
	aM = m.G0
	d = aM - 16
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < aN {
		c = o
		goto a
	}
	Q = l0 + 128
	R = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	e = o
	i = 24
	j = 5
	s = o
	t = 43778500
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 0
	U = base.B2i32(31 < j) << 2
	V = *(*int32)(unsafe.Add(a, uint32(U|s<<5)+uint32(_consts[72])))
	if V != -1 {
		goto h
	}
	f = T
i:
	aO = base.B2i32(e < f)
	if e < f {
		goto j
	}
	Y = i
k:
	if e < f {
		goto l
	}
	Z = e
m:
	if base.B2i32(j < 32)|base.B2i32(f <= e) != 0 {
		y = Z
		k = Y
		goto d
	}
	if i == 5 {
		goto n
	}
	aa = e
o:
	ab = j & 31
	ac = base.B2i32(ab != 5) | base.B2i32(S < R)
	if ac != 0 {
		goto p
	}
	ad = aa
q:
	if ac != 0 {
		goto r
	}
	ae = i
s:
	y = ad
	k = ae
d:
	z = s + 1
	aP = *(*int32)(unsafe.Add(a, uint32(z<<5)+uint32(_consts[72])))
	if int64(1)<<(uint(base.I64_extend_i32_u(z))%64)&16909312 == 0 {
		e = y
		i = k
		j = aP
		s = z
		t = t + 32
		goto g
	}
	if k == 24 {
		goto t
	}
	au = k
u:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if q < H {
		goto v
	}
	aw = q
w:
	if aw < av {
		goto x
	}
	ax = q
y:
	if ax == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	aB = J + -1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aB
	if 1^base.B2i32(aB < J) == 0 {
		goto c
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
h:
	u = U + t
	v = T
	W = V
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(Q+W<<2)))
	if w == 0 {
		goto C
	}
	if v < w {
		goto D
	}
	x = v
E:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X != -1 {
		u = u + 4
		v = x
		W = X
		goto B
	}
	f = x
	goto i
C:
	y = e
	k = i
	goto d
D:
	x = w
	goto E
j:
	Y = j
	goto k
l:
	Z = f
	goto m
n:
	aa = f
	goto o
p:
	ad = f
	goto q
r:
	ae = ab
	goto s
t:
	af = 0
	g = af
	l = 24
	A = af
	n = 3
	B = 43778884
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	ah = base.B2i32(31 < n) << 2
	ai = *(*int32)(unsafe.Add(a, uint32(ah|A<<5)+uint32(_consts[73])))
	if ai != -1 {
		goto G
	}
	h = ag
H:
	aQ = base.B2i32(g < h)
	if g < h {
		goto I
	}
	al = l
J:
	if g < h {
		goto K
	}
	am = g
L:
	if base.B2i32(n < 32)|base.B2i32(h <= g) != 0 {
		G = am
		p = al
		goto e
	}
	if l == 5 {
		goto M
	}
	an = g
N:
	ao = n & 31
	ap = base.B2i32(ao != 5) | base.B2i32(S < R)
	if ap != 0 {
		goto O
	}
	aq = an
P:
	if ap != 0 {
		goto Q
	}
	ar = l
R:
	G = aq
	p = ar
e:
	as = A + 1
	at = *(*int32)(unsafe.Add(a, uint32(as<<5)+uint32(_consts[73])))
	if at != -1 {
		g = G
		l = p
		A = as
		n = at
		B = B + 32
		goto F
	}
	au = p
	goto u
G:
	C = ah + B
	D = ag
	aj = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(Q+aj<<2)))
	if E == 0 {
		goto T
	}
	if D < E {
		goto U
	}
	F = D
V:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if ak != -1 {
		C = C + 4
		D = F
		aj = ak
		goto S
	}
	h = F
	goto H
T:
	G = g
	p = l
	goto e
U:
	F = E
	goto V
I:
	al = n
	goto J
K:
	am = h
	goto L
M:
	an = h
	goto N
O:
	aq = h
	goto P
Q:
	ar = ao
	goto R
c:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = base.I32_rem_s(aS, int32(7))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	r = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+156))
	m.StepsLeft = b - 1
	aJ = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, r, r, l3)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aC = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aC
	if 0^base.B2i32(aC < l1) != 0 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+156))
	m.StepsLeft = b - 1
	bf = m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, aY, aD, aD, l3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a2 {
		c = r
		goto a
	}
	aK = 32
	aL = base.I64_rem_s((aJ<<(uint(aK)%64)+4294967296)>>(uint(aK)%64)+1, int64(7))
	switch au - 3 {
	case 0:
		goto Y
	default:
		c = l1
		goto a
	case 2:
		goto Z
	}
v:
	aw = H
	goto w
x:
	ax = av
	goto y
z:
	if H <= 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	ay = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	az = ay - aR
	aA = I + az
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aA
	if base.B2i32(az < ay)^base.B2i32(aA < I) != 0 {
		goto A
	}
	goto c
W:
	c = 0
	goto a
b:
	m.StepsLeft = b
	return 0
X:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = r
	goto a
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+136))
	m.StepsLeft = b - 1
	aH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	aI = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI < ba {
		c = aI
		goto a
	}
	if aH != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if l2 < bd {
		goto f
	}
	c = l1 + 1
	goto a
Y:
	if K < 0 {
		goto aa
	}
	L = K
ab:
	if aL < 0 {
		goto ac
	}
	aE = 1
ad:
	N = (base.I32_wrap_i64(aL)+aE)&255 - aU
	if N < 0 {
		goto ae
	}
	O = N
af:
	P = 7 - O
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if l2 == 1 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+80))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if l2 < a5 {
		goto ah
	}
	if aF <= P {
		goto ai
	}
	aG = 1
aj:
	c = l1 + base.B2i32(base.I32_wrap_i64(bf) <= base.I32_wrap_i64(aJ)+(l2*7+L)+P+aG-7)
	goto a
aa:
	L = K + 7
	goto ab
ac:
	aE = 8
	goto ad
ae:
	O = N + 7
	goto af
ag:
	c = l1 - base.B2i32(L < O)&base.B2i32(aF <= P)
	goto a
ah:
	c = l1
	goto a
ai:
	aG = -6
	goto aj
f:
	if l2 == 1 {
		c = l1 - base.B2i32(aH != 0)
		goto a
	}
	c = l1
	goto a
}
func Fn19415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, an, j, ao, ap, n, aq, ar, as, at, g, au, av, E, k int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, q, F, aJ int32
	var aK, r, aL, G, aM, s, aN, aO, H, aP, I, J, aQ, aR, aS, K int32
	var L, aT, aU, aV, aW, i, t, N, aX, u, v, aY, w, h, O, l int32
	var P, aZ, Q, a0, a1, a2, f, R, a3, a4, a5, a6, S, a7, a8, a9 int32
	var T, ba, bb, bc, bd, U, be, bf, bg, V, x, bh, bi, W, bj, bk int32
	var bl, X, bm, bn, bo, bp, bq, br, Y, Z, d, bs, y, bt, bu, bv int32
	var bw, e, bx, z, by, bz, bA, bB, o, bC, aa, ab, bD, ac, ad, bE int32
	var ae, af, bF, bG, bH, bI, bJ, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var ag, B, bS, bT, bU, bV, C, bW, ah, bX, bY, bZ, ai, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, aj, cc int64
	var p, ak, al, D float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw, aQ, bc, bh, bo, bG, bJ, bN, bQ, bS, b2, b4, b6, b8
	am = m.G0
	c = am - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 11519572
	j = c + 284
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	m.StepsLeft = b - 1
	n = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, j)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < ar {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	g = m.T0[at].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.G0
	E = 16
	k = av - E
	m.G0 = k
	m.StepsLeft = b - 1
	aw = Fn23514(m, k)
	a = m.M
	b = m.StepsLeft
	ca = *(*int64)(unsafe.Add(a, uint32(k)))
	cb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + E
	aj = 1000
	cc = base.I64_div_s(cb, aj)
	p = base.F64_convert_i64_s(ca*aj + cc)
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 0 {
		goto m
	}
j:
	m.StepsLeft = b - 1
	aB = Fn19199(m, l1, 20, j)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn19199(m, g, 20, j)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < aI {
		goto c
	}
	q = aB - aD
	if q < -2 {
		goto c
	}
	F = q + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if aJ <= F {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	r = aK + F*12
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if q != aL {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = c + 220
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aN&1 != 0 {
		goto n
	}
o:
	H = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+228))
	I = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if I < H {
		goto p
	}
	J = I >> 5
q:
	m.StepsLeft = b - 1
	aQ = Fn15604(m, s, H, J, G, 0, aM)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+228))
	K = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if K < 0 {
		goto r
	}
	L = K >> 5
s:
	if L <= 0 {
		goto t
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+344)))
	if uint32(aT) < 32 {
		goto u
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+408)))
	if uint32(aU) < 32 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if aV == 0 {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+688)))
	if aW != 0 {
		goto e
	}
	f = n
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+100))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32, int32, int32))(m, R, f, c+284)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+344)))
	if uint32(a6) <= 31 {
		goto v
	}
	U = l0 + 340
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+408)))
	if 32 <= uint32(be) {
		goto w
	}
x:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+228))
	V = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if V < 0 {
		goto y
	}
	x = V >> 5
z:
	if 0 < x {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32, int32))(m, W, U)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, X, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	b8 = Fn15607(m, c+220)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 == 0 {
		m.G0 = c + 288
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto j
m:
	ak = float64(1.838821689216e+17)
	if base.F64_gt(p, ak) != 0 {
		goto B
	}
	al = float64(-1.84303902528e+17)
	if base.F64_lt(p, al) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aA = Fn15569(m, p)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		D = p
		goto h
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(g)+232)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16777217
	base.MemoryFill(m, g+8, int32(0), int32(216))
	goto j
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	if ay != 0 {
		D = ak
		goto h
	}
	goto g
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	if az != 0 {
		D = al
		goto h
	}
	goto g
n:
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(aO)
	goto o
p:
	J = aP
	goto q
r:
	L = aS
	goto s
t:
	f = n
	goto b
u:
	f = n
	goto b
e:
	i = 256
	t = c + 220
	N = 0
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if u < N {
		goto D
	}
	v = u >> 5
E:
	if uint32(v) <= uint32(N) {
		l = 65535
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u&2 != 0 {
		goto F
	}
	w = aY
G:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(w+0))))
	if h&63488 != 55296 {
		l = h
		goto d
	}
	if h&1024 == 0 {
		goto H
	}
	l = h
d:
	P = l
I:
	m.StepsLeft = b - 1
	aZ = Fn23874(m, P, 2)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		f = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	if Q == 0 {
		f = i
		goto b
	}
	switch n - 258 {
	case 0:
		goto i
	case 1:
		goto J
	case 2:
		goto K
	default:
		f = i
		goto b
	}
D:
	v = aX
	goto E
F:
	w = c + 226
	goto G
H:
	if 1 == v {
		l = h
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	if O&64512 != 56320 {
		l = h
		goto d
	}
	P = h<<10 + O - 56613888
	goto I
i:
	m.StepsLeft = b - 1
	Fn18363(m, c+220, Q, l0+476, 768)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = i
	goto b
K:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+691)))
	if a1 == 0 {
		f = i
		goto b
	}
	goto i
J:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+690)))
	if a0 != 0 {
		goto i
	}
	f = i
	goto b
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, S, l0+404)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
L:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 11519572
	br = *(*int32)(unsafe.Add(a, uint32(c)+228))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if Y < 0 {
		goto M
	}
	Z = Y >> 5
N:
	if 0 < Z {
		goto O
	}
	ag = U
P:
	B = c + 156
	m.StepsLeft = b - 1
	bS = Fn15589(m, B, ag, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 11519572
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	C = c + 92
	m.StepsLeft = b - 1
	Fn17380(m, bV, l0+404, B, C, c+284)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32, int32))(m, ah, C)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ai, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b4 = Fn15607(m, C)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b6 = Fn15607(m, B)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto f
w:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if bf != 0 {
		goto L
	}
	goto x
y:
	x = bg
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn15645(m, l2, c+220, 0, x)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
M:
	Z = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 43787972
	d = c + 92
	bs = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	y = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if y == 0 {
		goto Q
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if bu != 0 {
		goto R
	}
	bw = 40
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 43787976
	e = c + 24
	bx = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z == 0 {
		goto S
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(z+4))))
	if bz != 0 {
		goto T
	}
	bB = 72
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
l:
	o = c + 220
	bC = *(*int32)(unsafe.Add(a, uint32(c)+228))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if aa < 0 {
		goto U
	}
	ab = aa >> 5
V:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ac < 0 {
		goto W
	}
	ad = ac >> 5
X:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ae < 0 {
		goto Y
	}
	af = ae >> 5
Z:
	m.StepsLeft = b - 1
	Fn15637(m, o, ab, d, ad, e, af)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	m.StepsLeft = b - 1
	bJ = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	bM = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(bM)
	A = 0
	m.StepsLeft = b - 1
	bN = Fn15604(m, o, A, A, d, A, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(bP)
	m.StepsLeft = b - 1
	bQ = Fn15588(m, o, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ag = o
	goto P
Q:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bt)
	goto k
R:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto k
S:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(by)
	goto l
T:
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto l
U:
	ab = bC
	goto V
W:
	ad = bD
	goto X
Y:
	af = bE
	goto Z
}
func Fn19577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, f, aJ, aK, V, aL, W, aM, X, aN, aO, B, aP, aQ, Y int32
	var Z, aR, aa, aS, ab, ac, ad, aT, C, aU, ae, aV, p, j, c, aW int32
	var k, aX, aY, aZ, a0, a1, a2, af, ag, a3, a4, a5, h, ah, ai, a6 int32
	var q, a7, aj, g, a8, a9, ak, D, E, ba, bb, l, bc, n, r, bd int32
	var al, am, an, ao, ap, s, t, aq, u, be, ar, v, bf, as, F, at int32
	var bg, bh, bi, bj, au, bk, av, aw, G, w, H, I, ax, J, ay, bl int32
	var K, L, N, az, aA, aB, O, aC, P, aD, aE, bm, Q, bn, x, bo int32
	var d, bp, bq, y, br, i, bs, bt, bu, bv, z, bw, bx, by, e, bz int32
	var bA, A, bB, bC, bD, bE, bF, aF, aG, R, S, T, U, bG int32
	var aH, bH, bI, bJ int64
	_, _ = aY, bB
	o = 0
	aI = m.G0
	f = aI - 208
	m.G0 = f
	m.StepsLeft = b - 1
	Fn16610(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 3 {
		goto o
	}
	W = l0 + 48
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 6 {
		goto p
	}
	X = 1
	m.StepsLeft = b - 1
	aN = Fn708(m, W, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		aF = W
		aG = X
		goto h
	}
p:
	B = l0 - -64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP == 6 {
		goto q
	}
	Y = 2
	m.StepsLeft = b - 1
	Z = Fn708(m, B, Y)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if Z == 0 {
		aF = B
		aG = Y
		goto h
	}
	aa = Z
r:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aS - 2 {
	case 0:
		goto s
	case 1:
		C = 1
		goto d
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn712(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ad != 2 {
		goto t
	}
	R = ac
	S = ab
	T = 2
	U = 9
i:
	m.StepsLeft = b - 1
	Fn691(m, U, S, 0, T, R)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
j:
	m.G0 = f + 208
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	V = 3
	m.StepsLeft = b - 1
	Fn690(m, V, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = o
	S = o
	T = o
	U = 1
	goto i
h:
	R = aF
	S = aG
	T = 4
	U = 9
	goto i
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = aQ
	goto r
d:
	m.StepsLeft = b - 1
	Fn15957(m, f, aa+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ae = 0
	aV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	p = m.G0
	j = p + -64
	m.G0 = j
	c = f + 204
	m.StepsLeft = b - 1
	Fn15907(m, p+-56, aV, 1, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn15856(m, 0, 8803439, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn15843(m, k, 8803633, k, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	a1 = Fn15843(m, k, a0, 0, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(k == 0)|base.B2i32(af != 2) != 0 {
		goto u
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	m.StepsLeft = b - 1
	a3 = Fn15843(m, k, 8953190, ag, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	h = a3
	ah = a5
v:
	if 0 < ah {
		d = ae
		goto b
	}
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= ai {
		goto w
	}
	aj = ai
x:
	g = aj
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < a8 {
		d = g
		goto b
	}
	if h == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ak = a9
A:
	if ak <= 0 {
		goto e
	}
	D = ae
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn15833(m, h, D, p+-60, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	l = Fn15493(m, bb+1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if l == 0 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if n <= 0 {
		goto k
	}
	if n&1 != 0 {
		goto D
	}
	an = E
	ao = l
	ap = n
E:
	if n == 1 {
		goto k
	}
	s = an
	t = ao
	aq = ap + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(u) <= 127 {
		goto G
	}
H:
	ar = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if uint32(v) <= 127 {
		goto J
	}
K:
	as = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(as)
	F = 2
	at = aq - F
	if F < at {
		s = s + 4
		t = t + F
		aq = at
		goto F
	}
k:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bg))) = uint8(bh)
	m.StepsLeft = b - 1
	Fn16335(m, g, l, 1, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bj {
		goto e
	}
	au = D + 1
	if h == 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+108))
	av = bk
N:
	if au < av {
		D = au
		goto B
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if C|base.B2i32(0 < aw) != 0 {
		x = aw
		goto c
	}
	G = 43767056
	w = 17
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	I = Fn23713(m, H)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ax == 0 {
		goto f
	}
	J = ax
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	bl = Fn23713(m, ay)
	a = m.M
	b = m.StepsLeft
	if bl != I {
		goto l
	}
	K = 0
	if I == K {
		P = K
		goto m
	}
	L = H
	N = ay
	az = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aA == aB {
		goto R
	}
	P = aA - aB
m:
	if P != 0 {
		goto l
	}
	aE = 1
S:
	if aE == 0 {
		goto T
	}
	if w == 0 {
		goto U
	}
V:
	G = G + 4
	w = w - 1
	goto O
t:
	C = base.B2i32(ad != 0)
	goto d
s:
	C = 0
	goto d
g:
	m.StepsLeft = b - 1
	bB = Fn15938(m, f)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if A == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn19527(m, A, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto j
b:
	m.StepsLeft = b - 1
	Fn15818(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15818(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	y = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d == y)|base.B2i32(y < br) != 0 {
		z = y
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn15493(m, 28)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if i == 0 {
		goto X
	}
	if d != 0 {
		goto Y
	}
Z:
	bH = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	bv = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bv
	bI = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	z = i
n:
	m.StepsLeft = b - 1
	Fn15975(m, p+-56)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.G0 = j - -64
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bx {
		goto aa
	}
	m.StepsLeft = b - 1
	e = Fn15493(m, 112)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if e != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	A = 0
	goto g
u:
	h = a1
	ah = af
	goto v
w:
	m.StepsLeft = b - 1
	q = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if q != 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = aH
		*(*int64)(unsafe.Add(a, uint32(q))) = aH
		aj = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	g = 0
	goto y
z:
	ak = 0
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto e
D:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(r) <= 127 {
		goto ac
	}
ad:
	al = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	am = 1
	an = E + 2
	ao = l + am
	ap = n - am
	goto E
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(bd)>>(uint(r)%32))&1 != 0 {
		al = r
		goto ae
	}
	goto ad
G:
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(be)>>(uint(u)%32))&1 != 0 {
		ar = u
		goto I
	}
	goto H
J:
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(bf)>>(uint(v)%32))&1 != 0 {
		as = v
		goto L
	}
	goto K
M:
	av = 0
	goto N
c:
	if x <= 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn16336(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = 0
	goto b
U:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bn
	goto c
f:
	aE = 0
	goto S
l:
	aD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aD != 0 {
		J = aD
		goto P
	}
	goto f
R:
	O = 1
	aC = az - O
	if aC != 0 {
		L = L + O
		N = N + O
		az = aC
		goto Q
	}
	P = K
	goto m
T:
	m.StepsLeft = b - 1
	Fn16335(m, g, H, 0, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		x = Q
		goto c
	}
	if w != 0 {
		goto V
	}
	x = Q
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	m.StepsLeft = b - 1
	Fn16336(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	z = y
	goto n
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn15692(m, z)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	A = 0
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 32
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = 43437760
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 11519572
	A = e
	goto g
W:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+204))
	m.StepsLeft = b - 1
	Fn16616(m, bD, 8735062)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto j
}
func Fn20256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var s, aP, Z, aa, A, ab, aQ, e, ac, B, ad, C, D, ae, af, l int32
	var aR, ag, E, F, G, ah, ai, H, aj, n, t, I, h, c, J, u int32
	var ak, K, al, o, L, v, N, O, i, P, w, aS, p, am, an, Q int32
	var ao, aT, ap, aq, ar, aU, aV, R, x, aW, S, T, as, at, au, U int32
	var av, aX, V, d, aw, q, aY, W, X, ax, g, ay, aZ, az, aA, r int32
	var a0, aB, y, aC, aD, f, j, aE, Y, aF, aG, a1, a2, z, aH, aI int32
	var k, aJ, aK, aL, aM, aN, aO int32
	s = 0
	if l4 == s {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l4)))
	if aP <= 0 {
		goto j
	}
	aO = 0
k:
	m.StepsLeft = a
	return aO
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 12
	goto a
j:
	Z = 0
	if l2|base.B2i32(l3 == Z) != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
	if l1 == -1 {
		goto o
	}
	e = l1
p:
	if 2001 <= e {
		goto q
	}
	if e <= 0 {
		goto r
	}
	ac = e<<1 - 2
	B = e
	ad = l2 + ac
	C = l0 + ac
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 2
	ae = ad - D
	af = C - D
	l = B - 1
	if uint32(B) < uint32(D) {
		goto t
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	if aR != 45 {
		B = l
		ad = ae
		C = af
		goto s
	}
t:
	ag = l + 1
	if ag < 2 {
		n = l
		t = s
		goto f
	}
	E = l
	F = ae
	G = af
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if 128 <= uint32(ah) {
		goto v
	}
	if E <= l3 {
		goto w
	}
x:
	ai = 2
	H = 1
	aj = E - H
	if uint32(H) < uint32(aj+H) {
		E = aj
		F = F - ai
		G = G - ai
		goto u
	}
	n = l
	t = ag
f:
	if t < e {
		goto y
	}
	k = n
z:
	aJ = 0
	if base.B2i32(l4 == aJ)|base.B2i32(k < aJ) != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < aK {
		goto d
	}
	if k < l3 {
		goto A
	}
	if l3 == k {
		goto B
	}
	aM = 15
C:
	aN = aM
D:
	*(*int32)(unsafe.Add(b, uint32(l4))) = aN
d:
	aO = k
	goto k
l:
	aa = base.B2i32(l0 == Z) | base.B2i32(l1 < -1)
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	goto a
o:
	A = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = A + 2
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(l0+A))))
	if aQ != 0 {
		A = ab
		goto E
	}
	e = (ab - 2) >> 1
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 31
	goto a
r:
	n = e
	t = s
	goto f
v:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 10
	goto a
w:
	*(*uint16)(unsafe.Add(b, uint32(F))) = uint16(ah)
	goto x
y:
	I = 72
	h = n
	c = 1000000000
	J = 128
	u = s
	ak = n
	K = t
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 1
	o = al
	L = u
	v = 36
	N = l0 + K<<(uint(al)%32)
	O = K
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(N))))
	if uint32(i) <= 90 {
		goto H
	}
	if 122 < uint32(i) {
		goto g
	}
	P = i - 97
I:
	if 0 <= P {
		w = P
		goto h
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 10
	goto a
J:
	k = X
	goto z
K:
	aq = 0
	ar = p - u
	aU = base.I32_div_s(ar, int32(2))
	aV = base.I32_div_s(ar, int32(700))
	if u != 0 {
		goto L
	}
	R = aV
M:
	x = ak + 1
	aW = base.I32_div_s(R, x)
	S = R + aW
	if 456 <= S {
		goto N
	}
	U = S
	av = aq
O:
	aX = base.I32_div_s(U*36, U+38)
	V = base.I32_div_s(p, x)
	if J^2147483647 < V {
		goto b
	}
	d = V + J
	if base.B2i32(d <= 1114111)&base.B2i32(d&-2048 != 55296) == 0 {
		goto b
	}
	aw = V * x
	q = p - aw
	aY = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		goto P
	}
	W = 1
Q:
	X = W + h
	if base.B2i32(l2 == 0)|base.B2i32(l3 < X) != 0 {
		z = c
		goto e
	}
	if q <= c {
		goto R
	}
	if q-c <= 0 {
		goto S
	}
	g = c
	ay = p - aw - c + 1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto U
	}
	if 0 <= h {
		f = g
		j = c
		goto c
	}
	az = int32(*(*uint16)(unsafe.Add(b, uint32(l2+g<<1))))
	if az == 0 {
		f = g
		j = c
		goto c
	}
	aA = az
V:
	r = g + 1
	if aA&64512 != 55296 {
		y = r
		goto i
	}
	if h == r {
		y = r
		goto i
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(l2+r<<1))))
	if a0&64512 == 56320 {
		goto W
	}
	aB = r
X:
	y = aB
i:
	aC = 1
	aD = ay - aC
	if aC < aD {
		g = y
		ay = aD
		goto T
	}
	f = y
	j = c
c:
	if f < h {
		goto Y
	}
	if aY == 0 {
		goto Z
	}
aa:
	aG = l2 + f<<1
	a1 = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(b, uint32(aG))) = uint16(a1)
	a2 = d&1023 | 56320
	*(*uint16)(unsafe.Add(b, uint32(aG+2))) = uint16(a2)
	z = j
e:
	aH = 1
	aI = O + aH
	if aI < e {
		I = av + aX
		h = X
		c = z
		J = d
		u = q + aH
		ak = x
		K = aI
		goto F
	}
	goto J
h:
	aS = base.I32_div_s(L^2147483647, o)
	if aS < w {
		goto b
	}
	p = o*w + L
	am = v + (0 - I)
	if I+26 <= v {
		goto ab
	}
	an = am
ac:
	if am <= 0 {
		goto ad
	}
	Q = an
ae:
	if w < Q {
		goto K
	}
	ao = 36 - Q
	aT = base.I32_div_u_s(int32(2147483647), ao)
	if aT < o {
		goto b
	}
	ap = O + 1
	if ap < e {
		o = o * ao
		L = p
		v = v + 36
		N = N + 2
		O = ap
		goto G
	}
	goto b
H:
	if !(uint32(i) <= 57) {
		P = i - 65
		goto I
	}
	if uint32(i) < 48 {
		goto g
	}
	w = i - 22
	goto h
ab:
	an = 26
	goto ac
ad:
	Q = 1
	goto ae
L:
	R = aU
	goto M
N:
	T = S
	as = aq
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = as + 36
	au = base.I32_div_u_s(T, int32(35))
	if 15959 < uint32(T) {
		T = au
		as = at
		goto af
	}
	U = au
	av = at
	goto O
P:
	W = 2
	goto Q
R:
	if 65535 < uint32(d) {
		goto ag
	}
	ax = c + 1
ah:
	f = q
	j = ax
	goto c
ag:
	ax = q
	goto ah
S:
	f = c
	j = c
	goto c
U:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(l2+g<<1))))
	aA = aZ
	goto V
W:
	aB = g + 2
	goto X
Z:
	*(*uint16)(unsafe.Add(b, uint32(l2+f<<1))) = uint16(d)
	z = j
	goto e
Y:
	aE = 1
	Y = l2 + f<<(uint(aE)%32)
	aF = (h - f) << (uint(aE) % 32)
	if aF != 0 {
		goto ai
	}
aj:
	if 65535 < uint32(d) {
		goto aa
	}
	*(*uint16)(unsafe.Add(b, uint32(Y))) = uint16(d)
	z = j
	goto e
ai:
	base.MemoryCopy(m, Y+W<<1, Y, aF)
	goto aj
A:
	aL = 0
	*(*uint16)(unsafe.Add(b, uint32(l2+k<<1))) = uint16(aL)
	if aK == -124 {
		aN = aL
		goto D
	}
	goto d
B:
	aM = -124
	goto C
}
func Fn20370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, I, w, J, K, l, n, f, d, x, y, L, i, e int32
	var z, N, O, P, Q, R, S, T, U, V, A, W, X, Y, Z, o int32
	var aa, ab, p, ac, ad, ae, af, q, ag, ah, r, ai, g, aj, ak, al int32
	var am, s, an, ao, B, j, C, ap, aq, ar, as, at, au, D, E, k int32
	var F, av, aw, ax, ay, t, az, aA, u, h, aB, aC, aD, v, aE, aF int32
	var aG, aH int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	w = l1 << 1
	m.StepsLeft = c - 1
	J = Fn20312(m, l2, b+12, b+8, w)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	l = l0
	n = l1
	f = w + 2
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto j
	}
	if l3 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aC = Fn20312(m, l2, b+12, b+8, 3)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = 66
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(aE)
	aF = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 3
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aH
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) <= 1119 {
		goto k
	}
	if d == 8254 {
		z = 126
		goto l
	}
	x = d << 1
	if uint32(d+-8192) <= 4351 {
		i = x + 43846976
		goto e
	}
	if uint32(d-19968) <= 20991 {
		i = x + 43832128
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(d) < uint32(y) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(L) <= uint32(d) {
		goto g
	}
	i = (d-y)<<1 + 43914048
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if e != 0 {
		goto m
	}
g:
	switch d - 65504 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	if d == 0 {
		goto q
	}
	if d != 165 {
		goto r
	}
	z = 92
l:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N != 1 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = O
t:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(z)
	h = u + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
u:
	l = l + 4
	n = n - 1
	f = f - 2
	goto i
s:
	m.StepsLeft = c - 1
	ax = Fn20312(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = 74
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(az)
	aA = 10267
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	u = t + 3
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 4 {
		goto w
	}
	m.StepsLeft = c - 1
	at = Fn20312(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(D))) = 1143481371
	E = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	k = D + E
x:
	F = 127
	av = e & F
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(av)
	aw = int32(uint32(e)>>8) & F
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aw)
	h = k + 2
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 3 {
		goto y
	}
	m.StepsLeft = c - 1
	al = Fn20312(m, l2, b+12, b+8, f+1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = 66
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(an)
	ao = 9243
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ao)
	B = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	j = s + B
z:
	C = 127
	ap = g & C
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ap)
	aq = int32(uint32(g)>>8) & C
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aq)
	h = j + 2
	goto d
A:
	if uint32((e-161)&65535) <= 62 {
		goto B
	}
	if 32895 < uint32(e) {
		goto v
	}
	g = e
	goto c
h:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Y = Fn20312(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = 66
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aa)
	ab = 10267
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	p = o + 3
D:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(A)
	h = p + 1
	goto d
m:
	if 127 < uint32(e) {
		goto A
	}
	A = e
	goto h
E:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Q
	m.StepsLeft = c - 1
	Fn20559(m, d, 13322, l2)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	m.StepsLeft = c - 1
	U = Fn20312(m, l2, b+12, b+8, f-4)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto u
	}
	goto b
p:
	g = 8780
	goto c
o:
	g = 8562
	goto c
n:
	g = 8561
	goto c
r:
	if d == 65340 {
		goto F
	}
	if d != 65293 {
		goto G
	}
	g = 8541
	goto c
k:
	i = d<<1 + 43861120
	goto e
q:
	A = 0
	goto h
F:
	g = 8512
	goto c
G:
	if d != 8741 {
		goto E
	}
	g = 8514
	goto c
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = X
	goto D
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 2 {
		goto H
	}
	m.StepsLeft = c - 1
	ae = Fn20312(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = 73
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ag)
	ah = 10267
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	r = q + 3
I:
	ai = e & 127
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	h = r + 1
	goto d
H:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = ad
	goto I
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = ak
	goto z
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = as
	goto x
}
func Fn20410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, as, at, au, av, Q, R, f, g, w, c, S, aw, i, x int32
	var ax, T, U, V, y, ay, W, X, z, A, Y, Z, az, aA, j, k int32
	var l, n, aa, aB, aC, aD, B, h, C, ab, ac, D, ad, o, E, ae int32
	var F, aE, aF, p, aG, aH, q, af, G, ag, r, ah, H, ai, I, aI int32
	var J, aj, K, ak, s, al, L, am, N, aJ, e, an, aK, aL, aM, aN int32
	var aO, aP, aQ, ao, aR, aS, O, aT, t, aU, aV, P, ap, aW, aX, aY int32
	var aZ, a0, u, a1, aq, a2, a3, v int32
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	m.StepsLeft = b - 1
	au = Fn20312(m, l2, d+12, d+8, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 0 {
		goto p
	}
	R = 0
q:
	f = l0
	g = l1
	w = R
	c = Q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto r
	}
	if base.B2i32(base.B2i32(c == 230)|base.B2i32(uint32(c-12363) < 9)|(base.B2i32(c == 12791)|base.B2i32(uint32(c-596) < 150)) == 0)&base.B2i32(29 < uint32(c-12459)) != 0 {
		j = f
		k = g
		goto e
	}
	i = 0
	x = 44185136
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == -25 {
		j = f
		k = g
		goto e
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if ax == c {
		goto t
	}
	i = i - 1
	x = x + 4
	goto s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	R = 1
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto u
f:
	ab = C & 65535
	if ab|base.B2i32(12287 < uint32(c-7680)) != 0 {
		q = ab
		goto g
	}
	ac = 0
	D = 409
	ad = ac
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ad
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D <= o {
		goto x
	}
	E = o + (D - 1)
	ae = 1
	F = E >> (uint(ae) % 32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(E&2147483646<<(uint(ae)%32))+uint32(_consts[81]))))
	if uint32(c) < uint32(aE) {
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1|2)+uint32(_consts[81]))))
	if uint32(c&65535) <= uint32(aF) {
		p = F
		goto j
	}
	o = F + 1
	goto w
e:
	l = 44209152
	n = -20
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(c) < uint32(aa) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(aB) < uint32(c) {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+(c-aa)<<1))))
	B = j
	h = k
	C = aD
	goto f
l:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aA
	goto b
r:
	if g == 0 {
		goto l
	}
	S = 1
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	g = g - S
	w = S
	c = aw
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto l
t:
	if g == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = 2
	y = (base.B2i32(c == 596)|base.B2i32(c == 652)|base.B2i32(uint32(c-601) < uint32(V)))&base.B2i32(U == 769) - i
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(V)%32))+uint32(_consts[83]))))
	if U == ay {
		goto D
	}
	W = y
E:
	z = f
	A = g
	Y = W<<1 + 44209088
F:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if Z != 0 {
		B = z
		h = A
		C = Z
		goto f
	}
	j = z
	k = A
	goto e
D:
	X = 1
	z = f + 4
	A = g - X
	Y = y<<(uint(X)%32) + 44185072
	goto F
C:
	T = 0
	if l3 == T {
		goto B
	}
	W = T - i
	goto E
A:
	B = j
	h = k
	C = 0
	goto f
k:
	l = l + 8
	n = n + 4
	goto z
g:
	if base.B2i32(42663 < uint32(c-131083))|q == 0 {
		goto G
	}
	J = q
H:
	if J != 0 {
		e = J
		goto c
	}
I:
	switch c - 65093 {
	case 0:
		t = 9022
		goto h
	case 1:
		goto J
	default:
	}
	aj = 0
	if 191 < uint32(c-63773) {
		e = aj
		goto c
	}
	K = 7
	ak = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ak
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K <= s {
		goto M
	}
	al = s + (K - 1)
	L = int32(uint32(al) >> 1)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[84]))))
	if c < am {
		goto N
	}
	if uint32(c) <= uint32(am) {
		N = L
		goto m
	}
	s = L + 1
	goto L
O:
	if p < 0 {
		q = ac
		goto g
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[85]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[81]))))
	q = c + aG - aH
	goto g
j:
	goto O
x:
	p = -1
	goto j
y:
	D = F
	ad = o
	goto v
n:
	f = B
	g = h
	w = 0
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	goto n
P:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>7)&510)+uint32(_consts[86]))))
	m.StepsLeft = b - 1
	aZ = Fn20312(m, l2, d+12, d+8, h+3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = 143
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a1)
	aq = 128
	a2 = e | aq
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(a2)
	a3 = aY + 33 | aq
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(a3)
	v = u + 3
	goto d
h:
	m.StepsLeft = b - 1
	aU = Fn20312(m, l2, d+12, d+8, h+2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = 128
	aW = t ^ ap
	*(*uint8)(unsafe.Add(a, uint32(P)+1)) = uint8(aW)
	aX = int32(uint32(t)>>8) | ap
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	v = P + 2
	goto d
c:
	an = 0
	if base.B2i32(c == an)|e == an {
		goto Q
	}
	if uint32(e) <= 127 {
		goto R
	}
	if uint32(e) <= 255 {
		goto S
	}
	if 32511 < uint32(e) {
		goto P
	}
	t = e
	goto h
G:
	af = c - 131072
	G = 303
	ag = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ag
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G <= r {
		goto V
	}
	ah = r + (G - 1)
	H = int32(uint32(ah) >> 1)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah&-2)+uint32(_consts[87]))))
	if af < ai {
		goto W
	}
	if uint32(af) <= uint32(ai) {
		I = H
		goto o
	}
	r = H + 1
	goto U
X:
	if I < 0 {
		goto I
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[88]))))
	J = aI
	goto H
o:
	goto X
V:
	I = -1
	goto o
W:
	G = H
	ag = r
	goto T
J:
	t = 9021
	goto h
Y:
	if N < 0 {
		e = aj
		goto c
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[89]))))
	e = aJ
	goto c
m:
	goto Y
M:
	N = -1
	goto m
N:
	K = L
	ak = s
	goto K
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aL
	m.StepsLeft = b - 1
	Fn20559(m, c, 13337, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	m.StepsLeft = b - 1
	aP = Fn20312(m, l2, d+12, d+8, h)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto n
	}
	goto b
R:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(e)
	v = ao + 1
	goto d
S:
	m.StepsLeft = b - 1
	aR = Fn20312(m, l2, d+12, d+8, h+2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(O)+1)) = uint8(e)
	aT = 142
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	v = O + 2
	goto d
}
func Fn20449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, c, C, D, E, F, G, H, I, J, k, K, L, N int32
	var O, r, P, s, h, f, Q, R, S, T, t, g, u, v, l, U int32
	var V, W, X, w, Y, Z, aa, ab, x, ac, ad, ae, af, n, ag, ah int32
	var ai, aj, ak, al, am, an, y, i, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, o, aA, aB, aC, aD, aE, aF, aG, aH, aI, z, e int32
	var aJ, aK, aL, aM, A, aN, aO, aP, B, aQ, aR, aS, d int32
	j = l0 - 66
	p = l0 & -3
	q = l0 + -64
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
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
	switch l0 - 14 {
	case 0:
		e = 32
		goto c
	case 1:
		goto o
	default:
	}
	if l0 != 27 {
		goto p
	}
	e = c + 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
d:
	d = 0
b:
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b
	return -1
h:
	if uint32(l0) <= 127 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto r
	}
	B = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aR = m.T0[A].(func(*base.Module, int32, int32) int32)(m, B, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 0 {
		d = B
		goto b
	}
	goto d
s:
	if p == 64 {
		goto t
	}
	z = 144
u:
	e = z
	goto c
v:
	aI = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[90])))
	e = aI
	goto c
n:
	if base.B2i32(uint32(j) < 9)&int32(base.Ui32(int32(449))>>(uint(j)%32)) == 0 {
		goto w
	}
	goto v
m:
	if int32(1)<<(uint(q)%32)&21 != 0 {
		goto x
	}
	y = 1
y:
	if y == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	i = -1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		d = i
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, 36, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		d = i
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, 40, aw)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto f
	}
	d = i
	goto b
l:
	if p == 64 {
		goto z
	}
	if base.B2i32(l0 != 40) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	n = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		d = n
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, 36, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= am {
		goto f
	}
	d = n
	goto b
k:
	switch l0 - 36 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	x = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, x, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		goto f
	}
	d = x
	goto b
j:
	r = c & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = r
	if uint32(l0-33) <= 93 {
		goto D
	}
	w = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, w, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto d
	}
	d = w
	goto b
p:
	if base.B2i32(l0 != 92)|base.B2i32(c != 16) == 0 {
		goto E
	}
	if base.B2i32(l0 != 126)|base.B2i32(c != 16) == 0 {
		goto F
	}
	k = l0 - 33
	if base.B2i32(c != 32)|base.B2i32(62 < uint32(k)) == 0 {
		goto G
	}
	if c != 128 {
		goto H
	}
	if 118 < uint32(k) {
		goto h
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = c + 1
	goto c
o:
	e = 0
	goto c
E:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 165, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto d
	}
	goto e
a:
	m.StepsLeft = b
	return 0
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 8254, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto e
	}
	goto d
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0+65344, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		goto e
	}
	goto d
H:
	if 118 < uint32(k) {
		goto h
	}
	if c == 144 {
		goto I
	}
	goto h
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + P*94
	h = s - 3135
	if r == 128 {
		goto J
	}
	if uint32(h) <= 7210 {
		goto K
	}
L:
	l = -1
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto e
	}
	goto d
J:
	f = s - 3102
	if uint32(f-1161) <= 93 {
		goto M
	}
	if uint32(h) <= 7807 {
		goto N
	}
	if uint32(f-8305) <= 375 {
		goto O
	}
	if uint32(f-10749) <= 387 {
		goto P
	}
	if uint32(f-8869) < 1880 {
		goto Q
	}
	t = 0
R:
	g = t
g:
	if g <= 0 {
		goto S
	}
	u = g
T:
	l = u
	goto i
M:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[91]))))
	g = Q
	goto g
N:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[92]))))
	g = R
	goto g
O:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[93]))))
	g = S
	goto g
P:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[94]))))
	g = T
	goto g
Q:
	t = f + 48475
	goto R
S:
	u = -1
	goto T
K:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[95]))))
	if v != 0 {
		l = v
		goto i
	}
	goto L
C:
	e = c + 3
	goto c
B:
	e = c + 1
	goto c
z:
	e = 128
	goto c
A:
	e = c + 1
	goto c
x:
	y = base.B2i32(4 < uint32(q))
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	o = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, o, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		d = o
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 40, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 <= aG {
		goto f
	}
	d = o
	goto b
t:
	z = 128
	goto u
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		goto e
	}
	goto d
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aO = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+65216, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto e
	}
	goto d
	goto d
}
func Fn20456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, D, f, v, l, E, n, w, g, o, F, e, p, G, x int32
	var h, y, z, q, i, d, H, r, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, s, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, A, am, an, ao, ap, aq, ar, as, at, au int32
	var j, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, B, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, C, aV, t, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, c int32
	k = l0 << 1
	if uint32(l0) <= 1119 {
		f = k + 43861120
		goto e
	}
	if uint32(l0+-8192) <= 4351 {
		f = k + 43846976
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		f = k + 43832128
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	if l0 < u {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	if D <= l0 {
		goto g
	}
	f = (l0-u)<<1 + 43914048
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		n = v
		goto h
	}
q:
	switch l0 - 65504 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if l0 == 165 {
		goto u
	}
	if l0 == 8741 {
		goto v
	}
	if l0 != 65293 {
		goto w
	}
	d = 8541
c:
	if uint32(d-161) <= 62 {
		goto x
	}
	if uint32(d) <= 32382 {
		goto y
	}
	if 37502 < uint32(d) {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if au<<8 != 2048 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2048
	B = -1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)-94, aL)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		c = B
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d&127, aP)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto d
	}
	c = B
b:
	m.StepsLeft = b
	return c
d:
	c = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto d
f:
	m.StepsLeft = b
	return -1
i:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aV != 0 {
		goto C
	}
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, C, a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 <= ba {
		goto B
	}
	goto f
k:
	C = 0
	goto i
l:
	m.StepsLeft = b - 1
	aT = Fn20554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		goto f
	}
	goto d
v:
	d = 8514
	goto c
m:
	if 127 < uint32(i) {
		d = i
		goto c
	}
	C = i
	goto i
n:
	g = 11553
	o = 43914512
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 11647 {
		goto E
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if l0 == F {
		q = g
		goto o
	}
	g = g + 1
	o = o + 2
	goto D
h:
	w = 24159
	if uint32((n+w)&65535) <= uint32(w) {
		goto n
	}
	i = n & 65535
	goto m
g:
	l = l0 - 57344
	if 1879 < uint32(l) {
		goto q
	}
	E = base.I32_div_u_s(l&65535, int32(94))
	n = E*162 + l + 32545
	goto h
t:
	d = 8780
	goto c
s:
	d = 8562
	goto c
r:
	d = 8561
	goto c
u:
	d = 8559
	goto c
w:
	if l0 != 65340 {
		goto n
	}
	d = 8512
	goto c
F:
	if q < 0 {
		goto l
	}
	i = q
	goto m
G:
	if l0 == 0 {
		goto k
	}
	goto l
o:
	if l0 != 0 {
		goto F
	}
	goto k
E:
	e = 0
	p = 43915792
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 388 {
		goto G
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if G != l0 {
		goto I
	}
	if 28 <= e {
		h = e + 8244
		goto p
	}
	if 21 <= e {
		h = e + 8624
		goto p
	}
	if e < 0 {
		goto J
	}
	x = 8634
K:
	h = x + e
p:
	y = 94
	z = base.I32_div_s(h, y)
	q = z<<8 + 8448 | (h - z*y + 33)
	goto o
I:
	e = e + 1
	p = p + 2
	goto H
J:
	x = 10716
	goto K
x:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if H<<8 != 256 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d&127, V)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto f
	}
	goto d
L:
	r = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 27, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 40, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		c = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 73, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		c = r
		goto b
	}
	goto M
a:
	m.StepsLeft = b
	return 0
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if Z<<8 != 512 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	A = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), am)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		c = A
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d&127, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto d
	}
	c = A
	goto b
N:
	s = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, 27, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = s
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 36, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		c = s
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, 66, ai)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		c = s
		goto b
	}
	goto O
z:
	j = -1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, 27, av)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		c = j
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, 36, az)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		c = j
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, 40, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		c = j
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 63, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		c = j
		goto b
	}
	goto A
C:
	t = -1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, 27, aW)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 0 {
		c = t
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, 40, a0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		c = t
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, 66, a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		c = t
		goto b
	}
	goto j
	goto j
}
func Fn21446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, g, az, c, k, aA, f, E, p, aB, aC, F, aD, d, G, H int32
	var aE, aF, I, aG, J, aH, aI, aJ, K, L, N, O, aK, P, aL, aM int32
	var aN, Q, R, i, S, T, u, v, w, aO, U, x, aP, aQ, V, aR int32
	var y, aS, z, l, aT, q, aU, aV, W, aW, X, Y, Z, aa, aX, ab int32
	var ac, A, ad, ae, aY, af, B, e, ag, ah, aZ, ai, aj, ak, al, a0 int32
	var am, C, an, a1, D, r, a2, ao, ap, s, n, aq, a3, a4, a5, a6 int32
	var a7, a8, ar, a9, ba, bb, bc, as, bd, j, t, at, be, bf, bg, au int32
	var av, bh, bi, bj, bk, bl, o, bm, aw, ax, bn, bo, bp, bq, h int32
	ay = m.G0
	g = ay - 32
	m.G0 = g
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az != 2 {
		h = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aA == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto g
	}
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aD != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 2 <= uint32(d) {
		goto i
	}
	L = 0
j:
	if L != d {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 78393
	*(*int32)(unsafe.Add(a, uint32(g))) = 8571027
	P = 11
	m.StepsLeft = b - 1
	Fn21352(m, P, 8808890, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = P
b:
	m.G0 = g + 32
	m.StepsLeft = b
	return h
c:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bn != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	bp = Fn21443(m, ax, l1, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = bp
	goto b
g:
	p = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aC = aB & 251
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aC)
	F = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if F != 0 {
		p = F
		goto o
	}
	goto h
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	R = 16711935
	i = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	S = *(*int32)(unsafe.Add(a, uint32(k)+276))
	if S != 0 {
		goto q
	}
	z = N
	l = i
r:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = base.I32_div_u_s(aT, int32(5))
	if uint32(d) <= 1 {
		goto s
	}
	W = 2
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = base.I32_div_u_s(z, aW)
	Y = d - W
	Z = 1
	aa = q + Z
	aX = base.I32_rem_u_s(Y, aa)
	ab = Y - aX
	if X == ab+Z {
		goto t
	}
	ac = W
u:
	A = X
	ad = aa
	ae = ac + ab
v:
	aY = base.I32_div_u_s(ae+(q+(l-d)), q)
	af = d - (l + aY)
	B = A + 1
	e = af - base.B2i32(uint32(B) < uint32(d))&base.B2i32(uint32(af) < uint32(B))
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(e) {
		goto x
	}
	ak = 0
y:
	if base.B2i32(ak == e)|base.B2i32(e == B) != 0 {
		e = e - 1
		goto w
	}
	if uint32(d) < uint32(e) {
		goto z
	}
	if uint32(d) <= uint32(e) {
		s = 1
		n = 0
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am != 0 {
		goto A
	}
B:
	D = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r = Fn21460(m, c, e, D, base.B2i32(l == i))
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ao = base.B2i32(r == 0)
	ap = D - 1
	if uint32(ap) <= uint32(e) {
		s = ao
		n = r
		goto d
	}
	if r == 0 {
		D = ap
		goto C
	}
	s = ao
	n = r
d:
	aq = 0
	if base.B2i32(i == aq)|(s^1)&base.B2i32(n != 101) == aq {
		goto D
	}
	j = n
E:
	if j == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if int32(1)<<(uint(t)%32)&67 != 0 {
		goto F
	}
	at = 0
G:
	if at != 0 {
		h = j
		goto b
	}
	be = base.B2i32(t == 2)
	if be == 0 {
		goto H
	}
I:
	au = 0
	m.StepsLeft = b - 1
	av = Fn21454(m, f, au, au)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if t == 2 {
		o = av
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if bi != 0 {
		o = av
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = 14124
	bj = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 4
	h = j
	goto b
i:
	G = 2
	H = d - G
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = base.I32_div_u_s(aE, int32(5))
	I = 1
	aG = base.I32_rem_u_s(H, aF+I)
	J = H - aG
	aH = *(*int32)(unsafe.Add(a, _consts[96]))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = base.I32_div_u_s(aH, aI)
	if J+I == aJ {
		goto J
	}
	K = G
K:
	L = K + J
	goto j
J:
	K = 3
	goto K
k:
	N = *(*int32)(unsafe.Add(a, _consts[96]))
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = base.I32_div_u_s(N, O)
	if d != aK+1 {
		goto p
	}
	goto l
a:
	m.StepsLeft = b
	return 0
q:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u <= 0 {
		goto L
	}
	v = 0
	w = T + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if aO == l0 {
		x = v
		goto f
	}
	U = v + 1
	if u != U {
		v = U
		w = w + 16
		goto M
	}
	x = u
f:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+268))
	aQ = *(*int32)(unsafe.Add(a, uint32(T+x<<4)))
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aP, aQ, d, i, O)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if uint32(V) < uint32(i) {
		goto N
	}
	y = i
O:
	if y == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[96]))
	z = aS
	l = y
	goto r
L:
	x = 0
	goto f
N:
	y = V
	goto O
s:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aV = base.I32_div_u_s(z, aU)
	A = aV
	ad = q + 1
	ae = 0
	goto v
t:
	ac = 3
	goto u
x:
	ag = 2
	ah = e - ag
	aZ = base.I32_rem_u_s(ah, ad)
	ai = ah - aZ
	if ai+1 == A {
		goto P
	}
	aj = ag
Q:
	ak = aj + ai
	goto y
P:
	aj = 3
	goto Q
z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 78420
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8571027
	al = 11
	m.StepsLeft = b - 1
	Fn21352(m, al, 8808890, g+16)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = al
	goto b
A:
	C = 0
	m.StepsLeft = b - 1
	an = Fn21459(m, am, C, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if an != 0 {
		s = C
		n = an
		goto d
	}
	goto B
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	m.StepsLeft = b - 1
	a5 = Fn21450(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l == i {
		goto R
	}
S:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	as = 16711935
	*(*int32)(unsafe.Add(a, uint32(bc)+28)) = base.I32_rotr(e, int32(24))&as | base.I32_rotr(e&as, int32(8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bd)
	j = a5
	goto E
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+32)) = ar
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	*(*int32)(unsafe.Add(a, uint32(ba)+36)) = ar
	goto S
F:
	at = base.B2i32(uint32(t) <= 6)
	goto G
e:
	switch o&255 - 10 {
	case 0, 3:
		goto T
	default:
		h = j
		goto b
	}
U:
	m.StepsLeft = b - 1
	bk = Fn21461(m, f, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = bk
	goto e
H:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		goto U
	}
	goto I
T:
	bm = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = o
	if o != 0 {
		goto V
	}
	aw = 14125
W:
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = aw
	h = j
	goto b
V:
	aw = 14124
	goto W
m:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = bo
	goto n
}
func Fn21456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, e, z, ai, A, aj, ak, al, B, am, f, an, ao, ap, aq, ar int32
	var as, C, i, at, D, E, F, r, G, H, au, av, I, aw, ax, ay int32
	var J, az, j, n, s, aA, aB, d, aC, aD, o, aE, c, v, aF, aG int32
	var aH, K, aI, L, N, O, aJ, aK, P, aL, aM, Q, aN, aO, aP, aQ int32
	var aR, R, S, w, T, U, aS, V, aT, aU, aV, aW, aX, x, W, X int32
	var aY, y, Y, aZ, a0, Z, a1, a2, a3, k, a4, a5, aa, ab, ac, t int32
	var g, a6, l, a7, u, a8, a9, ba, bb, bc, p, bd, be, h int32
	var bf, bg, q, bh, ad, bi, bj, ae, bk, af, ag, bl, bm, bn, bo int64
	_, _ = aQ, aV
	ah = m.G0
	e = ah - 32
	m.G0 = e
	if l1 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+52))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+41)))
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	B = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, l1, ak&3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if B == 0 {
		goto m
	}
	j = B
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if aA == 0 {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(n)+16))
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bj + ae
	bk = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = bk + ae
	c = s
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	v = l3 & 1
	if v != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aF == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = aG + 1
	h = 0
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return h
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 65924
	*(*int32)(unsafe.Add(a, uint32(e))) = 8571027
	z = 11
	m.StepsLeft = b - 1
	Fn21352(m, z, 8808890, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		h = z
		goto b
	}
a:
	m.StepsLeft = b
	return 0
c:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	bo = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if bo == 0 {
		goto q
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = p
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if an == 2 {
		p = 7
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ap = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aq <= as {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != 0 {
		goto r
	}
s:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F == E {
		goto e
	}
	r = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if bg == 0 {
		H = r
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if G != 0 {
		r = G
		goto t
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ay = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	J = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, ax, l1, 2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J == 0 {
		p = 7
		goto c
	}
	j = J
	goto n
i:
	au = *(*int32)(unsafe.Add(a, uint32(f)+48))
	av = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m.StepsLeft = b - 1
	I = m.T0[av].(func(*base.Module, int32, int32) int32)(m, au, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	switch I {
	case 0, 5:
		goto e
	default:
		p = I
		goto c
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	H = i
	goto i
r:
	i = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if bf == 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if D != 0 {
		i = D
		goto v
	}
	goto s
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if at&8 == 0 {
		goto u
	}
	goto x
o:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = aB
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE == 0 {
		d = o
		goto y
	}
	bh = *(*int64)(unsafe.Add(a, uint32(n)+16))
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bh + ad
	bi = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = bi + ad
	c = o
	goto p
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aH == l1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = 0
	if base.B2i32(N == O)|v == O {
		goto A
	}
B:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aK) < uint32(l1) {
		goto C
	}
	if v == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	if Q != 0 {
		goto D
	}
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(l1) <= uint32(aO) {
		goto F
	}
G:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if R < S {
		goto H
	}
I:
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	if X == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
j:
	y = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if Y == y {
		h = y
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryFill(m, aZ, int32(0), Y)
	h = y
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a6&2 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == a7 {
		goto J
	}
K:
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = l
	if l != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
f:
	bn = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bn - 1
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32, int32))(m, a9, ba, 1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	p = t
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 65956
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8571027
	K = 11
	m.StepsLeft = b - 1
	Fn21352(m, K, 8808890, e+16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	t = K
	goto d
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = a0 + Z
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	k = m.T0[a3].(func(*base.Module, int32, int32, int32, int64) int32)(m, L, a1, base.I32_wrap_i64(af), af*base.I64_extend_i32_u(a2-Z))
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a5 == 1 {
		goto N
	}
	ac = 0
	if base.B2i32(k == ac)|base.B2i32(k == 522) != 0 {
		h = ac
		goto b
	}
	t = k
	goto d
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(aJ) {
		goto M
	}
	goto B
C:
	P = 13
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aL) < uint32(l1) {
		t = P
		goto d
	}
	m.StepsLeft = b - 1
	Fn21408(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = P
	goto c
D:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto E
F:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	aQ = Fn21579(m, aP, l1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto G
H:
	w = 16
	T = R
	U = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = aS + w
	aT = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if uint32(l1) <= uint32(aT) {
		goto P
	}
	x = U
Q:
	W = T + 1
	if W < x {
		w = w + 32
		T = W
		U = x
		goto O
	}
	goto I
P:
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	aV = Fn21579(m, aU, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = aX
	goto Q
N:
	aa = 0
	if base.B2i32(k == aa)|base.B2i32(k == 522) != aa {
		ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
		bl = *(*int64)(unsafe.Add(a, uint32(ab)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(ab)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bm
		h = 0
		goto b
	}
	ag = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = ag
	t = k
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	goto K
k:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = u
	goto f
R:
	a8 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+41)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	if l == 0 {
		goto R
	}
	goto k
q:
	m.StepsLeft = b - 1
	Fn21464(m, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn21802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, T, b, U, V, v, W, X, w, Y, i, x, Z, aa, j, ab int32
	var ac, ad, k, y, l, z, A, ae, af, B, ag, ah, ai, aj, g, n int32
	var C, o, D, ak, al, E, am, an, p, F, G, H, ao, ap, aq, I int32
	var ar, J, as, at, au, av, K, aw, q, ax, ay, az, aA, aB, L, aC int32
	var aD, aE, r, aF, aG, aH, aI, aJ, s, aK, aL, aM, t, aN, aO, N int32
	var aP, aQ, aR, aS, aT, O, d, e, f int32
	var aU, aV, aW, aX, aY, P, Q, R, S, u int64
	_, _ = au, aL
	h = 0
	T = m.G0
	b = T - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 200
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 14
	aU = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if U != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	m.StepsLeft = c - 1
	Fn21372(m, b+264, 8998756, b+16)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 1
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+272))
	l = *(*int32)(unsafe.Add(a, uint32(b)+280))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if z&32 != 0 {
		goto h
	}
	g = l
	n = y
	C = z
	o = h
i:
	if 64 <= uint32(C) {
		goto j
	}
	p = g
	F = n
	G = o
k:
	H = p + 1
	if uint32(F) <= uint32(H) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = H
	ap = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aq = 41
	*(*uint8)(unsafe.Add(a, uint32(ap+p))) = uint8(aq)
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if I == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+280))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(I+ar))) = uint8(J)
	as = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if as == J {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+285)))
	if at&4 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	au = Fn21380(m, b+264)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	m.StepsLeft = c - 1
	K = Fn21545(m, l0, b - -64)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	aQ = Fn21425(m, l0)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	m.StepsLeft = c - 1
	aS = Fn21382(m, 8524179, b)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aS
	O = K
o:
	e = 0
	f = O
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	m.G0 = b + 288
	m.StepsLeft = c
	return f
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 40
	v = V << 2
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	m.StepsLeft = c - 1
	Fn21372(m, b+264, 8998749, b+48)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if uint32(Y) < 2 {
		k = w
		goto d
	}
	i = v + 44646372
	x = w
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 44
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	m.StepsLeft = c - 1
	Fn21372(m, b+264, 8998749, b+32)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = x + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if uint32(j) < uint32(ab) {
		i = i + 4
		x = j
		goto p
	}
	k = j
	goto d
a:
	m.StepsLeft = c
	return 0
h:
	A = l + 11
	if uint32(y) <= uint32(A) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = A
	af = *(*int32)(unsafe.Add(a, uint32(b)+268))
	B = af + l
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(B)+7)) = ag
	aW = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(B))) = aW
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	g = aj
	n = ai
	C = ah
	o = 1
	goto i
q:
	m.StepsLeft = c - 1
	Fn21367(m, b+264, 8853722, 11)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
j:
	D = g + 14
	if uint32(n) <= uint32(D) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
	al = *(*int32)(unsafe.Add(a, uint32(b)+268))
	E = al + g
	aX = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(E)+6)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(E))) = aY
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+272))
	an = *(*int32)(unsafe.Add(a, uint32(b)+280))
	p = an
	F = am
	G = o + 1
	goto k
s:
	m.StepsLeft = c - 1
	Fn21367(m, b+264, 8853734, 14)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
l:
	m.StepsLeft = c - 1
	Fn21367(m, b+264, 8989451, 1)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
e:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(G)
	e = d
	f = 0
	goto b
n:
	q = 0
	ax = *(*int32)(unsafe.Add(a, _consts[109]))
	if ax != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	ay = Fn21362(m)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		e = q
		f = 7
		goto b
	}
u:
	aA = *(*int32)(unsafe.Add(a, _consts[110]))
	if aA != 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = c - 1
	N = m.T0[aO].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if N != 0 {
		d = N
		goto e
	}
	O = 7
	goto o
v:
	aB = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	L = m.T0[aB].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(aD) <= 23 {
		goto w
	}
x:
	P = *(*int64)(unsafe.Add(a, _consts[114]))
	if P <= 0 {
		goto f
	}
	Q = int64(*(*uint32)(unsafe.Add(a, _consts[115])))
	R = base.I64_extend_i32_s(L)
	if P-R <= Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
f:
	aE = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = c - 1
	r = m.T0[aE].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if r == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = c - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[115]))
	s = aH + aJ
	*(*int32)(unsafe.Add(a, _consts[115])) = s
	aK = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(aK) < uint32(s) {
		goto A
	}
B:
	aL = 46129400
	aM = *(*int32)(unsafe.Add(a, _consts[119]))
	t = aM + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = t
	aN = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(aN) < uint32(t) {
		goto C
	}
D:
	d = r
	goto e
w:
	*(*int32)(unsafe.Add(a, _consts[113])) = 24
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
	S = *(*int64)(unsafe.Add(a, _consts[121]))
	if base.B2i32(S == 0)|base.B2i32(Q < S-R) != 0 {
		goto f
	}
	e = q
	f = 7
	goto b
z:
	e = q
	f = 7
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[118])) = s
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[120])) = t
	goto D
}
func Fn21920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, h, c, l, n, x, o, H, i, p, y, I, J, K, L int32
	var j, z, N, q, r, O, P, Q, R, S, T, U, V, W, X, A int32
	var Y, Z, aa, s, ab, ac, ad, ae, af, t, ag, ah, ai, u, aj, ak int32
	var al, am, v, e, d, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, B, w, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, f int32
	var C, D, E, F, k, aX, aY, aZ int64
	_, _, _, _, _ = ah, aA, aC, aR, aT
	g = 0
	G = m.G0
	h = G - 16
	m.G0 = h
	if l2 == g {
		f = l1
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= 0 {
		q = n
		goto d
	}
	x = n
	o = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+12+o*24)))
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	if p == y {
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[122]))))
	if K != L {
		j = x
		goto h
	}
o:
	i = i + 1
	goto m
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return f
b:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if an != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	w = d + B*24
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(w+28))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(w+20))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(w+12))) = aZ
	aG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(aG) <= uint32(l2) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(aH) <= uint32(l2) {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l2) < uint32(aJ) {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l2
e:
	f = d
	goto c
r:
	if c != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	if W != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = al
u:
	if v != 0 {
		e = v
		goto j
	}
	d = 0
	goto b
d:
	r = q*24 + 36
	O = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(O) <= uint32(l1) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(P) <= uint32(l1) {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l1) < uint32(Q) {
		goto f
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+318)))
	if uint32(r) <= uint32(R) {
		d = l1
		goto b
	}
f:
	m.StepsLeft = b - 1
	S = Fn21378(m, c, l1, base.I64_extend_i32_u(r))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto b
g:
	if l1 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = N
	goto d
w:
	q = j
	goto d
x:
	z = o + 1
	if z < j {
		x = j
		o = z
		goto l
	}
	goto w
h:
	goto x
n:
	if p != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8520838, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = J
		goto h
	}
a:
	m.StepsLeft = b
	return 0
v:
	if 129 <= uint32(r) {
		goto f
	}
	d = l1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	d = e
	goto b
s:
	m.StepsLeft = b - 1
	U = Fn21377(m, c, 36)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = U
	goto u
t:
	X = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	A = m.T0[X].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(Z) <= 35 {
		goto y
	}
z:
	C = *(*int64)(unsafe.Add(a, _consts[114]))
	if C <= 0 {
		goto k
	}
	D = int64(*(*uint32)(unsafe.Add(a, _consts[115])))
	E = base.I64_extend_i32_s(A)
	if C-E <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
k:
	aa = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	s = m.T0[aa].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if s == 0 {
		d = g
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[115]))
	t = ad + af
	*(*int32)(unsafe.Add(a, _consts[115])) = t
	ag = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(ag) < uint32(t) {
		goto B
	}
C:
	ah = 46129400
	ai = *(*int32)(unsafe.Add(a, _consts[119]))
	u = ai + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = u
	aj = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(aj) < uint32(u) {
		goto D
	}
E:
	e = s
	goto j
y:
	*(*int32)(unsafe.Add(a, _consts[113])) = 36
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
	F = *(*int64)(unsafe.Add(a, _consts[121]))
	if base.B2i32(F == 0)|base.B2i32(D < F-E) != 0 {
		goto k
	}
	d = g
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[118])) = t
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[120])) = u
	goto E
p:
	m.StepsLeft = b - 1
	Fn21761(m, c, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(ap) <= uint32(l2) {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(aq) <= uint32(l2) {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if !(uint32(l2) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(c)+344))
		*(*int32)(unsafe.Add(a, uint32(l2))) = at
		*(*int32)(unsafe.Add(a, uint32(c)+344)) = l2
		f = l1
		goto c
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if au != 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, _consts[110]))
	if aw != 0 {
		goto I
	}
J:
	aE = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = l1
	goto c
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l2
	f = l1
	goto c
H:
	m.StepsLeft = b - 1
	Fn21357(m, c, l2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = l1
	goto c
I:
	ax = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 46129364
	aB = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aB - ay
	aC = 46129400
	aD = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = aD - 1
	goto J
i:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if aL != 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, _consts[110]))
	if aN != 0 {
		goto L
	}
M:
	aV = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l2
	goto e
K:
	m.StepsLeft = b - 1
	Fn21357(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
L:
	aO = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 46129364
	aS = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aS - aP
	aT = 46129400
	aU = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = aU - 1
	goto M
}
func Fn22131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bQ, j, X, bR, bS, k, aE, bT, aF, bU, bV, bW, c, Y, bX int32
	var aG, z, o, Z, aH, aa, aI, N, bY, aJ, ab, s, e, A, bZ, aK int32
	var aL, aM, ac, O, ad, aN, aO, b0, b1, aP, aQ, ae, aR, aS, aT, aU int32
	var B, C, p, b2, b3, af, aV, ag, ah, l, ai, aj, ak, aW, b4, aX int32
	var al, t, f, D, b5, aY, aZ, a0, am, P, an, a1, a2, b6, b7, a3 int32
	var a4, ao, a5, a6, a7, a8, E, F, q, a9, ba, ap, b8, bb, b9, bc int32
	var aq, ca, G, ar, u, g, H, cb, bd, be, bf, as, Q, at, bg, bh int32
	var cc, cd, bi, bj, au, bk, bl, bm, bn, I, J, r, ce, bo, av, cf int32
	var R, cg, bp, ch, ci, cj, ck, bq, cl, n, aw, cm, h, br, S, K int32
	var bs, bt, bu, cn, v, bv, co, bw, cp, bx, by, cq, cr, cs, w, L int32
	var x, bz, T, bA, ct, cu, cv, cw, cx, cy, ax, cz, bB, cA, cB, bC int32
	var cC, bD, cD, cE, cF, cG, cH, d, bE, bF, U, ay, bG, bH, cI, i int32
	var y, bI, az, bJ, V, cJ, aA, aB, bK, bL, bM, aC, cK, cL, cM, bN int32
	var cN, cO, bO, cP, cQ, cR, bP, cS, cT int32
	var W int64
	aD = l3
	bQ = m.G0
	j = bQ - 48
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	if bR != 0 {
		goto n
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(bS) {
		goto n
	}
	k = l2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if aE != 0 {
		k = aE
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aF
	W = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = W
	bU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bU
	bV = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aF < bV {
		goto A
	}
B:
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+40)) = uint16(cT)
n:
	m.G0 = j + 48
	m.StepsLeft = b
	return
A:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = bW
	Y = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bX | aG&98
	z = Y << 4
	o = *(*int32)(unsafe.Add(a, uint32(bT+8+z)))
	m.StepsLeft = b - 1
	Z = Fn22028(m, o)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(Z)
	aH = 0
	if Z <= 64 {
		goto D
	}
	ag = k
	ah = aH
	l = Z
E:
	ai = 65
	if l == ai {
		n = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if base.B2i32(aj == 0)&base.B2i32(ag == k) != 0 {
		goto o
	}
	if aj != 0 {
		goto F
	}
	ap = ah
G:
	if ap&1&base.B2i32(l == 66) != 0 {
		goto p
	}
	b8 = base.B2i32(uint32(l) < 67)
	if ap&2 != 0 {
		goto H
	}
	bb = 1
I:
	if bb == 0 {
		goto p
	}
	if uint32(l) < 67 {
		goto o
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b9 != 36 {
		n = l
		goto b
	}
	bc = 70
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bc)
	n = bc
b:
	aw = j + 8
	cm = m.G0
	h = cm - 48
	m.G0 = h
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if br != 139 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aw
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	m.StepsLeft = b - 1
	cH = Fn22151(m, h+12, cG)
	a = m.M
	b = m.StepsLeft
	d = cH
a:
	m.G0 = h + 48
	if d != 0 {
		goto K
	}
L:
	switch n&255 - 65 {
	case 0:
		V = 1
		goto g
	case 1:
		goto M
	case 2, 5:
		aB = 8855044
		goto q
	case 3:
		goto N
	case 4:
		goto O
	default:
	}
k:
	m.StepsLeft = b - 1
	bO = Fn21550(m, l0, o)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto l
	}
	if bO != 0 {
		goto P
	}
r:
	bP = Y + 1
	cS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if bP < cS {
		c = c + 12
		Y = bP
		goto C
	}
	goto B
p:
	cl = 65
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cl)
	n = ai
	goto b
Q:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aD)
	n = aD
	goto b
D:
	aa = k
	aI = aH
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if N == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(bY+z)+8))
	ab = 0
	if aJ == ab {
		goto S
	}
	s = aJ
	e = ab
	A = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bZ - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto T
	default:
	case 76:
		goto U
	case 78, 137, 143:
		goto V
	case 82:
		goto W
	case 86:
		B = e
		C = A
		goto h
	case 119:
		goto X
	case 121, 133, 136:
		goto Y
	case 122:
		goto Z
	}
	B = e
	C = 1
h:
	p = B | C
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+z)+8))
	m.StepsLeft = b - 1
	af = Fn22028(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(af)
	aV = p | aI
	if af < 65 {
		aa = N
		aI = aV
		goto R
	}
	ag = N
	ah = aV
	l = af
	goto E
S:
	p = 0
	goto c
Y:
	p = e | 7
	goto c
U:
	p = e | 6
	goto c
X:
	p = e | 4
	goto c
W:
	p = e | 2
	goto c
V:
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aU != 0 {
		s = aU
		goto s
	}
	B = e
	C = A
	goto h
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	O = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 2 <= O {
		goto aa
	}
	ae = A
ab:
	if O&1 == 0 {
		B = e
		C = ae
		goto h
	}
	aR = e | ae
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(ac+O<<4-8)))
	if aT != 0 {
		s = aT
		e = aR
		A = aS
		goto s
	}
	B = aR
	C = aS
	goto h
T:
	m.StepsLeft = b - 1
	aK = Fn22028(m, s)
	a = m.M
	b = m.StepsLeft
	if aK == 66 {
		goto ac
	}
	aL = 7
ad:
	if 66 < aK {
		goto ae
	}
	aM = aL
af:
	p = aM | e
	goto c
ac:
	aL = 6
	goto ad
ae:
	aM = 5
	goto af
aa:
	ad = ac + 24
	aN = A
	aO = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	b1 = Fn22150(m, b0)
	a = m.M
	b = m.StepsLeft
	aP = b1 | aN
	aQ = aO + 2
	if aQ < O {
		ad = ad + 32
		aN = aP
		aO = aQ
		goto ag
	}
	ae = aP
	goto ab
o:
	if l != 66 {
		n = l
		goto b
	}
	aq = k
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	G = *(*int32)(unsafe.Add(a, uint32(ca+z)+8))
	ar = 0
	if G == ar {
		goto ai
	}
	u = G
	g = ar
	H = ar
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch cb - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto aj
	default:
	case 76:
		goto ak
	case 78, 137, 143:
		goto al
	case 82:
		goto am
	case 86:
		I = g
		J = H
		goto i
	case 119:
		goto an
	case 121, 133, 136:
		goto ao
	case 122:
		goto ap
	}
	I = g
	J = 1
i:
	r = I | J
d:
	if r&1 == 0 {
		goto aq
	}
ar:
	ck = aG | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(ck)
as:
	n = 66
	goto b
F:
	ak = aj
	aW = ah
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b4+z)+8))
	al = 0
	if aX == al {
		goto au
	}
	t = aX
	f = al
	D = al
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch b5 - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto av
	default:
	case 76:
		goto aw
	case 78, 137, 143:
		goto ax
	case 82:
		goto ay
	case 86:
		E = f
		F = D
		goto j
	case 119:
		goto az
	case 121, 133, 136:
		goto aA
	case 122:
		goto aB
	}
	E = f
	F = 1
j:
	q = E | F
e:
	a9 = q | aW
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if ba != 0 {
		ak = ba
		aW = a9
		goto at
	}
	ap = a9
	goto G
au:
	q = 0
	goto e
aA:
	q = f | 7
	goto e
aw:
	q = f | 6
	goto e
az:
	q = f | 4
	goto e
ay:
	q = f | 2
	goto e
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a8 != 0 {
		t = a8
		goto u
	}
	E = f
	F = D
	goto j
aB:
	am = *(*int32)(unsafe.Add(a, uint32(t)+20))
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= P {
		goto aC
	}
	ao = D
aD:
	if P&1 == 0 {
		E = f
		F = ao
		goto j
	}
	a5 = f | ao
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(am+P<<4-8)))
	if a7 != 0 {
		t = a7
		f = a5
		D = a6
		goto u
	}
	E = a5
	F = a6
	goto j
av:
	m.StepsLeft = b - 1
	aY = Fn22028(m, t)
	a = m.M
	b = m.StepsLeft
	if aY == 66 {
		goto aE
	}
	aZ = 7
aF:
	if 66 < aY {
		goto aG
	}
	a0 = aZ
aH:
	q = a0 | f
	goto e
aE:
	aZ = 6
	goto aF
aG:
	a0 = 5
	goto aH
aC:
	an = am + 24
	a1 = D
	a2 = 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	b7 = Fn22150(m, b6)
	a = m.M
	b = m.StepsLeft
	a3 = b7 | a1
	a4 = a2 + 2
	if a4 < P {
		an = an + 32
		a1 = a3
		a2 = a4
		goto aI
	}
	ao = a3
	goto aD
H:
	bb = b8
	goto I
m:
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if bq != 0 {
		aq = bq
		goto ah
	}
	goto as
ai:
	r = 0
	goto d
ao:
	r = g | 7
	goto d
ak:
	r = g | 6
	goto d
an:
	r = g | 4
	goto d
am:
	r = g | 2
	goto d
al:
	bn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bn != 0 {
		u = bn
		goto t
	}
	I = g
	J = H
	goto i
ap:
	as = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(as)))
	if 2 <= Q {
		goto aJ
	}
	au = H
aK:
	if Q&1 == 0 {
		I = g
		J = au
		goto i
	}
	bk = g | au
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(as+Q<<4-8)))
	if bm != 0 {
		u = bm
		g = bk
		H = bl
		goto t
	}
	I = bk
	J = bl
	goto i
aj:
	m.StepsLeft = b - 1
	bd = Fn22028(m, u)
	a = m.M
	b = m.StepsLeft
	if bd == 66 {
		goto aL
	}
	be = 7
aM:
	if 66 < bd {
		goto aN
	}
	bf = be
aO:
	r = bf | g
	goto d
aL:
	be = 6
	goto aM
aN:
	bf = 5
	goto aO
aJ:
	at = as + 24
	bg = H
	bh = 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	cd = Fn22150(m, cc)
	a = m.M
	b = m.StepsLeft
	bi = cd | bg
	bj = bh + 2
	if bj < Q {
		at = at + 32
		bg = bi
		bh = bj
		goto aP
	}
	au = bi
	goto aK
aq:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if ce&32 != 0 {
		goto aQ
	}
	R = G
aR:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cg != 168 {
		goto m
	}
	bp = int32(*(*int16)(unsafe.Add(a, uint32(R)+32)))
	if bp < 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+bp*12)+11)))
	if cj&8 == 0 {
		goto m
	}
	goto ar
aQ:
	bo = G
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if cf&32 != 0 {
		bo = av
		goto aS
	}
	R = av
	goto aR
q:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn23713(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bM = Fn23713(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn21677(m, X, bK, base.I64_extend_i32_u(bL)+base.I64_extend_i32_u(bM)+2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	cM = cL & 65019
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cM)
	if aC == 0 {
		goto k
	}
	bN = bL + 1
	if bN != 0 {
		goto aT
	}
aU:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	cO = cN | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cO)
	goto k
v:
	if aA == 0 {
		goto k
	}
	aB = aA
	goto q
J:
	if br != 168 {
		goto aV
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(o)+32)))
	K = aw
	bs = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 0 < bu {
		goto aX
	}
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = cp
	L = 0
	x = bs
w:
	if L != 0 {
		goto aZ
	}
	bz = w
a0:
	if bz != 0 {
		K = w
		bs = x
		goto aW
	}
	T = 0
	if L == T {
		d = T
		goto a
	}
	if x != 0 {
		goto a1
	}
	if S < 0 {
		goto a2
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ax = cy + S*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+10)))
	if cz&4 != 0 {
		goto a3
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	bC = int32(uint32(cB) >> 4)
	if bC == 0 {
		d = T
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[124])))
	d = cC
	goto a
aV:
	d = 0
	goto a
a4:
	bx = *(*int32)(unsafe.Add(a, uint32(v-36)))
	by = 0
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(v-31))))
	if cq&4 == by {
		w = K
		L = bx
		x = by
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	w = K
	L = bx
	x = cs
	goto w
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(o)+28))
	v = bt + 52
	bv = bu
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(v-28)))
	if co == cn {
		goto a4
	}
	bw = bv - 1
	if bw != 0 {
		v = v + 48
		bv = bw
		goto a5
	}
	goto aY
aZ:
	bz = 0
	goto a0
a1:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ct <= S {
		d = T
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(bA+S<<4+8)))
	m.StepsLeft = b - 1
	cx = Fn22151(m, h+12, cw)
	a = m.M
	b = m.StepsLeft
	d = cx
	goto a
a2:
	d = 8845245
	goto a
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	cA = Fn23713(m, bB)
	a = m.M
	b = m.StepsLeft
	d = cA + bB + 1
	goto a
K:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bE == 0 {
		goto a6
	}
	bF = 0
	U = 67
	ay = d + 1
	bG = bE
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 66
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[122]))))
	i = cI | bF<<8
	if i <= 1668050785 {
		goto a8
	}
	if base.B2i32(i == 1668050786)|base.B2i32(i == 1952807028) != 0 {
		y = bH
		goto f
	}
x:
	if base.B2i32(i != 1919246700)&base.B2i32(i != 1718382433)&base.B2i32(i != 1685026146)|base.B2i32(U&255 != 67) == 0 {
		goto a9
	}
	if i&16777215 != 6909556 {
		y = U
		goto f
	}
	az = 68
y:
	bJ = 255
	if n&bJ == az&bJ {
		aA = d
		goto v
	}
	goto L
a6:
	az = 67
	goto y
ba:
	az = y
	goto y
f:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bI != 0 {
		bF = i
		U = y
		ay = ay + 1
		bG = bI
		goto a7
	}
	goto ba
bb:
	switch U&255 - 67 {
	case 0, 2:
		y = 65
		goto f
	default:
		goto x
	}
a8:
	if i == 1651273570 {
		goto bb
	}
	if i != 1667785074 {
		goto x
	}
	y = bH
	goto f
a9:
	y = 69
	goto f
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[125])))
	aA = cJ
	goto v
M:
	V = 5
	goto g
O:
	V = 4
	goto g
N:
	V = 2
	goto g
l:
	m.StepsLeft = b
	return
aT:
	base.MemoryCopy(m, aC+bM+1, aB, bN)
	goto aU
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.StepsLeft = b - 1
	Fn21959(m, X, c, cQ)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto l
	}
	goto r
	goto r
}
func Fn22213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, C, Y, Z, aa, D, ab, c, r, e, ac, E, ad, s, t int32
	var F, ae, G, af, g, i, ag, ah, H, ai, aj, I, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, J, av, aw, ax, ay, h, az, aA, aB int32
	var aC, aD, aE, aF, K, u, aG, aH, aI, aJ, j, k, v, L, aK, aL int32
	var l, w, N, aM, aN, n, x, O, aO, aP, o, y, P, aQ, aR, p int32
	var Q, aS, R, S, aT, aU, T, aV, aW, d, U, V, W, aX int32
	var aY, aZ, q, z, a0, a1, A, B int64
	_ = aT
	X = m.G0
	f = X - 32
	m.G0 = f
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z <= 1 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D <= 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = 0
	r = D
	e = ab
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if q&(aY|aZ^-1) != 0 {
		d = c
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z&q == 0 {
		d = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ac&2 != 0 {
		d = c
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if E != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if ag != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(i)+380))
	if H == 0 {
		A = q
		B = z
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai == 9 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	I = aj + 1
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = I
	ak = *(*int32)(unsafe.Add(a, uint32(i)+388))
	if uint32(I) < uint32(ak) {
		A = q
		B = z
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+384))
	m.StepsLeft = b - 1
	am = m.T0[H].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9
	ao = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ao + 1
e:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = a0
	B = a1
d:
	if A != B {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ap&63 == 0 {
		goto t
	}
u:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = au | 8388608
f:
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if J <= 0 {
		goto v
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	ay = ax - 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(ay)
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if az&130 != 0 {
		goto w
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if aI&1 == 0 {
		d = c
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aJ != 172 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))))
	if v == L {
		goto y
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[122]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[122]))))
	if aK == aL {
		goto g
	}
	l = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[127]))))
	if w != N {
		goto A
	}
	if w != 0 {
		goto h
	}
	p = 44662472
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if Q == 0 {
		d = c
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(base.B2i32(Q == 65))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14212
	if R == S {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn21515(m, f+4, R)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if T <= 0 {
		d = c
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	aW = aV - T<<1
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aW)
	d = c
a:
	U = 1
	if U < r {
		c = d
		r = r - U
		e = e + 48
		goto o
	}
	V = d & 65535
B:
	W = l2 - V
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if aX <= W {
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(W)
i:
	m.G0 = f + 32
	m.StepsLeft = b
	return
l:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aa == 0 {
		goto i
	}
	goto m
n:
	V = 0
	goto B
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	s = E << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+(ad-4))))
	if t == 0 {
		goto j
	}
	if t == e {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if F < 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae+F*48 == e {
		d = c
		goto a
	}
j:
	G = s - 4
	if G != 0 {
		s = G
		goto C
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9
	ah = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ah + 1
	goto s
b:
	m.StepsLeft = b
	return
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ar+as*48)+20)))
	if at&72 != 0 {
		goto f
	}
	goto u
v:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	aw = av + J
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aw)
	d = c
	goto a
w:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	m.StepsLeft = b - 1
	aD = Fn22026(m, aA, f+4, aC, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aF+1) < 3 {
		goto D
	}
	K = 20
E:
	if aD != 0 {
		goto F
	}
	u = 20
G:
	if uint32(u) <= uint32(c&65535) {
		d = c
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	aH = aG | 8192
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(aH)
	d = u
	goto a
D:
	K = 10
	goto E
F:
	u = K
	goto G
g:
	k = k + 1
	goto x
y:
	if v != 0 {
		goto g
	}
	p = 44662464
	goto c
H:
	n = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))))
	if x != O {
		goto J
	}
	if x == 0 {
		goto K
	}
L:
	n = n + 1
	goto I
h:
	l = l + 1
	goto z
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[122]))))
	if aM == aN {
		goto h
	}
	goto H
K:
	p = 44662480
	goto c
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[122]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[122]))))
	if aO == aP {
		goto L
	}
	o = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))))
	if y != P {
		goto N
	}
	if y == 0 {
		p = 44662488
		goto c
	}
k:
	o = o + 1
	goto M
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[122]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[122]))))
	if aQ != aR {
		d = c
		goto a
	}
	goto k
	goto k
}
func Fn22260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, x, y, z, aA, aB, ab, aC, aD, aE, ac, aF, f, n, o int32
	var aG, aH, ad, ae, aI, aJ, aK, t, aL, aM, aN, aO, aP, aQ, u, af int32
	var ag, ah, aR, aS, aT, aU, A, B, ai, aj, aV, aW, aX, aY, C, D int32
	var G, c, aZ, a0, ak, al, a1, a2, a3, a4, p, H, a5, a6, am, a7 int32
	var a8, a9, g, ba, d, bb, an, ao, bc, bd, be, bf, bg, q, bh, I int32
	var bi, bj, ap, bk, bl, bm, O, h, r, i, j, e, k, bn, J, P int32
	var Q, bo, R, S, T, aq, ar, as, U, at, V, W, K, X, au, av int32
	var bp, aw, ax, v, w, bq, Y, Z, L, br, bs, bt, E, F, bu, bv int32
	var ay, aa, az, N int64
	l = 0
	ay = 1
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	aa = ay<<(uint(base.I64_extend_i32_u(x))%64) | ay<<(uint(base.I64_extend_i32_u(z))%64)
	if aa&-6148914691236517206 == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
v:
	if x&2 == 0 {
		goto j
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if aA != 1 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = y
	n = z
	o = aB
d:
	if n&2 == 0 {
		goto k
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aG != 1 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = aH
g:
	if t <= 0 {
		goto l
	}
	az = aa & -281474976776194
	if az == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa&281474976776193 != 0 {
		goto y
	}
	af = 0
	if u == af {
		A = af
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	ah = 514
	if ag&ah != ah {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	if aR != 1 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	A = aS
h:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == 0 {
		goto z
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	aj = 514
	if ai&aj != aj {
		goto n
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	if aV != 1 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = A
	D = aW
o:
	if D != 0 {
		goto A
	}
z:
	v = 0
	w = l
c:
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	E = v
	F = w
e:
	m.StepsLeft = b - 1
	Fn21470(m, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21470(m, E)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto w
j:
	if x&16 != 0 {
		goto B
	}
	if x&1 != 0 {
		f = y
		n = z
		o = l
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn21476(m, s, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	f = ac
	n = aF
	o = aD
	goto d
B:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if x&1024 == 0 {
		f = y
		n = z
		o = ab
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	f = y
	n = z
	o = aC + ab
	goto d
a:
	m.StepsLeft = b
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if br&144 != 0 {
		goto C
	}
	bt = 4
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(L))) = N
p:
	E = Y
	F = Z
	goto e
l:
	Y = 0
	Z = l
	N = 1
	goto i
k:
	ad = n & 65535
	if n&16 != 0 {
		goto D
	}
	if ad&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aJ = Fn21476(m, f, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = aJ
	goto g
D:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ad&1024 == 0 {
		t = ae
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	t = aI + ae
	goto g
b:
	if i < e {
		Y = h
		Z = j
		N = 0
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = r
	P = i
	Q = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bn == bo {
		goto F
	}
G:
	W = 1
	K = J + W
	X = P + W
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto I
	}
	au = 1
	av = X - au
	bp = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if bp < -64 {
		K = K + au
		X = av
		goto H
	}
	aw = av
J:
	if e < aw {
		J = K
		P = X - 2
		Q = Q + W
		goto E
	}
	ax = 0
K:
	Y = h
	Z = j
	N = base.I64_extend_i32_u(ax)
	goto i
A:
	if o == 0 {
		goto L
	}
	O = 0
	if C == O {
		v = O
		w = l
		goto c
	}
	h = O
	r = C
	i = o
	j = l
	e = t
	k = D
	goto b
y:
	G = 0
	m.StepsLeft = b - 1
	c = Fn21478(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	al = 514
	if ak&al != al {
		goto q
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if a1 != 1 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = a2
N:
	if p == 0 {
		v = G
		w = c
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if H&2 == 0 {
		goto r
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if a5 != 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = a6
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	d = Fn21478(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if d == 0 {
		v = G
		w = c
		goto c
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	ao = 514
	if an&ao != ao {
		goto s
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bc != 1 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = bd
O:
	if q == 0 {
		goto P
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if I&2 == 0 {
		goto t
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bi != 1 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = d
	r = p
	i = g
	j = c
	e = bj
	k = q
	goto b
x:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aM = Fn21473(m, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	aP = Fn21473(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = aM
	D = aP
	goto o
m:
	if ag&1 != 0 {
		A = 0
		goto h
	}
	m.StepsLeft = b - 1
	aT = Fn21370(m, u, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	A = aT
	goto h
n:
	if ai&1 != 0 {
		v = 0
		w = l
		goto c
	}
	m.StepsLeft = b - 1
	aX = Fn21370(m, B, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = A
	D = aX
	goto o
M:
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = G
	F = 0
	goto e
q:
	if ak&1 != 0 {
		v = G
		w = c
		goto c
	}
	m.StepsLeft = b - 1
	a3 = Fn21370(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = a3
	goto N
r:
	if H&16 != 0 {
		goto Q
	}
	if H&1 != 0 {
		g = 0
		goto f
	}
	m.StepsLeft = b - 1
	a8 = Fn21476(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = a8
	goto f
Q:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H&1024 == 0 {
		g = am
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	g = a7 + am
	goto f
s:
	if an&1 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bf = Fn21370(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	q = bf
	goto O
R:
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	E = d
	F = c
	goto e
P:
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	E = d
	F = c
	goto e
t:
	if I&16 != 0 {
		goto S
	}
	if I&1 != 0 {
		h = d
		r = p
		i = g
		j = c
		e = 0
		k = q
		goto b
	}
	m.StepsLeft = b - 1
	bl = Fn21476(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	h = d
	r = p
	i = g
	j = c
	e = bl
	k = q
	goto b
S:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I&1024 == 0 {
		h = d
		r = p
		i = g
		j = c
		e = ap
		k = q
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	h = d
	r = p
	i = g
	j = c
	e = bk + ap
	k = q
	goto b
L:
	h = 0
	r = C
	i = o
	j = l
	e = t
	k = D
	goto b
F:
	R = 0
	if e == R {
		V = R
		goto u
	}
	S = J
	T = k
	aq = e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ar == as {
		goto U
	}
	V = ar - as
u:
	if V == 0 {
		ax = Q
		goto K
	}
	goto G
U:
	U = 1
	at = aq - U
	if at != 0 {
		S = S + U
		T = T + U
		aq = at
		goto T
	}
	V = R
	goto u
I:
	aw = P
	goto J
C:
	m.StepsLeft = b - 1
	Fn21417(m, L, N)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn22322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, mF, p, ay, gF, gG, mG, mH, mI, mJ, w, az, gH, gI, mK, mL int32
	var mM, mN, bi, D, cw, mO, mP, gJ, aA, mQ, mR, mS, mT, cx, cy, gK int32
	var i, c, aB, mU, gL, cz, mV, gM, mW, mX, gN, cA, mY, mZ, m0, gO int32
	var bj, gP, m1, gQ, m2, m3, m4, m5, m6, gR, m7, gS, m8, gT, gU, m9 int32
	var na, nb, cB, cC, nc, cD, gV, cE, nd, gW, gX, cF, ne, cG, bk, gY int32
	var nf, ng, gZ, nh, ni, cH, g0, nj, nk, nl, g1, g2, g3, bl, cI, nm int32
	var nn, no, cJ, cK, np, nq, g4, g5, nr, ns, g6, cL, g7, nt, cM, cN int32
	var g8, nu, nv, cO, nw, nx, bm, aC, aD, g9, ha, ny, hb, cP, aE, hc int32
	var cQ, cR, cS, cT, hd, cU, he, aF, hf, hg, hh, nz, cV, cW, aG, nA int32
	var cX, nB, nC, hi, hj, nD, nE, nF, nG, bn, bo, hk, hl, cY, j, d int32
	var aH, nH, hm, cZ, nI, hn, nJ, nK, ho, c0, nL, nM, nN, hp, bp, hq int32
	var nO, hr, nP, nQ, nR, nS, nT, hs, nU, ht, nV, hu, hv, nW, nX, nY int32
	var c1, c2, nZ, c3, hw, c4, n0, hx, hy, c5, n1, c6, bq, hz, n2, n3 int32
	var hA, n4, n5, c7, hB, n6, n7, n8, hC, hD, hE, br, c8, n9, oa, ob int32
	var c9, da, oc, od, hF, hG, oe, of, hH, db, hI, og, dc, dd, hJ, oh int32
	var oi, de, oj, ok, bs, aI, aJ, hK, hL, ol, hM, df, aK, hN, dg, dh int32
	var di, dj, hO, dk, hP, aL, hQ, hR, hS, om, dl, dm, aM, on, dn, oo int32
	var op, do, hT, dp, bt, k, e, aN, oq, hU, dq, or, hV, os, ot, hW int32
	var dr, ou, ov, ow, hX, bu, hY, ox, hZ, oy, oz, oA, oB, oC, h0, oD int32
	var h1, oE, h2, h3, oF, oG, oH, ds, dt, oI, du, h4, dv, oJ, h5, h6 int32
	var dw, oK, dx, bv, h7, oL, oM, h8, oN, oO, dy, h9, oP, oQ, oR, ia int32
	var ib, ic, bw, dz, oS, oT, oU, dA, dB, oV, oW, id, ie, oX, oY, ig int32
	var dC, ih, oZ, dD, dE, ii, o0, o1, dF, o2, o3, bx, aO, aP, ij, ik int32
	var o4, il, dG, aQ, im, dH, dI, dJ, dK, in, dL, io, aR, ip, iq, ir int32
	var o5, dM, dN, aS, o6, dO, o7, o8, dP, is, by, dQ, Y, it, dR, dS int32
	var l, f, aT, o9, iu, dT, pa, iv, pb, pc, iw, dU, pd, pe, pf, ix int32
	var bz, iy, pg, iz, ph, pi, pj, pk, pl, iA, pm, iB, pn, iC, iD, po int32
	var pp, pq, dV, dW, pr, dX, iE, dY, ps, iF, iG, dZ, pt, d0, bA, iH int32
	var pu, pv, iI, pw, px, d1, iJ, py, pz, pA, iK, iL, iM, bB, d2, pB int32
	var pC, pD, d3, d4, pE, pF, iN, iO, pG, pH, iP, d5, iQ, pI, d6, d7 int32
	var iR, pJ, pK, d8, pL, pM, bC, aU, aV, iS, iT, pN, iU, d9, aW, iV int32
	var ea, eb, ec, ed, iW, ee, iX, aX, iY, iZ, i0, pO, ef, eg, aY, pP int32
	var eh, pQ, pR, ei, ej, ek, bD, n, g, aZ, pS, i1, el, pT, i2, pU int32
	var pV, i3, em, pW, pX, pY, i4, bE, i5, pZ, i6, p0, p1, p2, p3, p4 int32
	var i7, p5, i8, p6, i9, ja, p7, p8, p9, en, eo, qa, ep, jb, eq, qb int32
	var jc, jd, er, qc, es, bF, je, qd, qe, jf, qf, qg, et, jg, qh, qi int32
	var qj, jh, ji, jj, bG, eu, qk, ql, qm, ev, ew, qn, qo, jk, jl, qp int32
	var qq, jm, ex, jn, qr, ey, ez, jo, qs, qt, eA, qu, qv, bH, a0, a1 int32
	var jp, jq, qw, jr, eB, a2, js, eC, eD, eE, eF, jt, eG, ju, a3, jv int32
	var jw, jx, qx, eH, eI, a4, qy, eJ, qz, qA, eK, jy, eL, bI, jz, jA int32
	var bJ, qB, qC, qD, qE, jB, qF, qG, a5, bK, jC, o, h, a6, qH, jD int32
	var eM, qI, jE, qJ, qK, jF, eN, qL, qM, qN, jG, bL, jH, qO, jI, qP int32
	var qQ, qR, qS, qT, jJ, qU, jK, qV, jL, jM, qW, qX, qY, eO, eP, qZ int32
	var eQ, jN, eR, q0, jO, jP, eS, q1, eT, bM, jQ, q2, q3, jR, q4, q5 int32
	var eU, jS, q6, q7, q8, jT, jU, jV, bN, eV, q9, ra, rb, eW, eX, rc int32
	var rd, jW, jX, re, rf, jY, eY, jZ, rg, eZ, e0, j0, rh, ri, e1, rj int32
	var rk, bO, a7, a8, j1, j2, rl, j3, e2, a9, j4, e3, e4, e5, e6, j5 int32
	var e7, j6, ba, j7, j8, j9, rm, e8, e9, bb, rn, fa, ro, rp, rq, rr int32
	var rs, bP, rt, ka, ru, rv, rw, rx int32
	var kb, ry, rz, E, bQ, bc, kc, kd, fb, ke, bR, kf, kg, fc, bS, kh int64
	var fd, fe, ff, ki, kj, kk, F, Z, fg, kl, km, kn, fh, fi, bT, fj int64
	var ko, kp, x, rA, rB, rC, rD, kq, kr, ks, bU, kt, fk, ku, kv, G int64
	var kw, kx, bV, fl, fm, ky, fn, aa, fo, H, kz, kA, ab, bW, fp, ac int64
	var q, bX, bd, kB, kC, fq, kD, bY, kE, kF, fr, bZ, kG, fs, ft, fu int64
	var kH, kI, kJ, I, ad, fv, kK, kL, kM, fw, fx, b0, fy, kN, kO, y int64
	var rE, rF, rG, rH, kP, kQ, kR, b1, kS, fz, kT, kU, J, kV, kW, b2 int64
	var fA, fB, kX, fC, ae, fD, K, kY, kZ, af, b3, fE, ag, r, b4, be int64
	var k0, k1, fF, k2, b5, k3, k4, fG, b6, k5, fH, fI, fJ, k6, k7, k8 int64
	var L, ah, fK, k9, la, lb, fL, fM, b7, fN, lc, ld, z, rI, rJ, rK int64
	var rL, le, lf, lg, b8, lh, fO, li, lj, N, lk, ll, b9, fP, fQ, lm int64
	var fR, ai, fS, O, ln, lo, aj, ca, fT, ak, s, cb, bf, lp, lq, fU int64
	var lr, cc, ls, lt, fV, cd, lu, fW, fX, fY, lv, lw, lx, P, al, fZ int64
	var ly, lz, lA, f0, f1, ce, f2, lB, lC, A, rM, rN, rO, rP, lD, lE int64
	var lF, cf, lG, f3, lH, lI, Q, lJ, lK, cg, f4, f5, lL, f6, am, f7 int64
	var R, lM, lN, an, ch, f8, ao, t, ci, bg, lO, lP, f9, lQ, cj, lR int64
	var lS, ga, ck, lT, gb, gc, gd, lU, lV, lW, S, ap, ge, lX, lY, lZ int64
	var gf, gg, cl, gh, l3, l4, B, rQ, rR, rS, rT, l5, l6, l7, cm, l8 int64
	var gi, l9, ma, T, mb, mc, cn, gj, gk, md, gl, aq, gm, U, me, mf int64
	var ar, co, gn, as, u, cp, bh, mg, mh, gp, mi, cq, mj, mk, gq, cr int64
	var ml, gr, gs, gt, mm, mn, mo, V, at, gu, mp, mq, mr, gv, gw, cs int64
	var gx, ms, mt, C, rU, rV, rW, rX, mu, mv, mw, ct, mx, gy, my, mz int64
	var W, mA, mB, cu, gz, gA, mC, gB, au, gC, X, mD, mE, av, cv, gD int64
	var aw, v int64
	var gE float64
	_ = mT
	ax = 0
	kb = 0
	mF = m.G0
	p = mF - 48
	m.G0 = p
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay == ax {
		w = ax
		goto af
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	gG = 514
	if gF&gG != gG {
		goto av
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+18)))
	if mG != 1 {
		goto av
	}
	mH = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	w = mH
af:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if az == 0 {
		bi = ax
		goto ag
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(az)+16)))
	gI = 514
	if gH&gI != gI {
		goto aw
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(az)+18)))
	if mK != 1 {
		goto aw
	}
	mL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bi = mL
ag:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if cw&36 != 0 {
		goto bt
	}
	if cw&8 != 0 {
		goto bu
	}
	if cw&18 == 0 {
		E = kb
		goto t
	}
	mO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if mO == 0 {
		E = kb
		goto t
	}
	mP = m.G0
	gJ = 16
	aA = mP - gJ
	m.G0 = aA
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	m.StepsLeft = b - 1
	mT = Fn21510(m, mQ, aA+8, mR, mS)
	a = m.M
	b = m.StepsLeft
	rz = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	m.G0 = aA + gJ
	E = rz
t:
	if w == 0 {
		goto G
	}
	cx = base.I32_wrap_i64(E)
	cy = ax
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = gK
	i = cy + w
	c = p + 44
	bQ = 0
	bc = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[130]))))
	switch mU {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2, 27:
		G = bc
		goto u
	case 3:
		goto ax
	case 4, 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8:
		goto bB
	case 9:
		goto bC
	case 10:
		goto bD
	case 11:
		goto bE
	case 12:
		goto bF
	case 13:
		goto bG
	case 14:
		goto bH
	case 15:
		goto bI
	case 16:
		goto bJ
	case 17:
		goto bK
	case 18:
		goto bL
	case 19:
		goto bM
	case 20:
		goto bN
	case 21:
		goto bO
	case 22:
		goto bP
	case 23:
		goto bQ
	case 24:
		goto bR
	case 25:
		goto bS
	case 26:
		goto bT
	default:
	case 29:
		goto bU
	case 30:
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
a:
	ab = 1
H:
	q = ab
g:
	hi = cy + base.I32_wrap_i64(q)
	hj = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if hj == 22 {
		goto bW
	}
	if hj != 186 {
		cy = hi
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 125909
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 8571027
	m.StepsLeft = b - 1
	Fn21352(m, 11, 8808890, p+32)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	nE = *(*int32)(unsafe.Add(a, uint32(l0)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(nE)+16)))
	if nF&1 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn21481(m, l0, 8767261, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto h
	}
G:
	m.G0 = p + 48
	m.StepsLeft = b
	return
av:
	if gF&1 != 0 {
		w = 0
		goto af
	}
	m.StepsLeft = b - 1
	mI = Fn21370(m, ay, 1)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ == 0 {
		w = mI
		goto af
	}
h:
	m.StepsLeft = b
	return
aw:
	if gH&1 != 0 {
		bi = ax
		goto ag
	}
	m.StepsLeft = b - 1
	mM = Fn21370(m, az, 1)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto h
	}
	bi = mM
	goto ag
bt:
	ry = *(*int64)(unsafe.Add(a, uint32(D)))
	E = ry
	goto t
bu:
	gE = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(gE, float64(-9.223372036854775e+18)) != 0 {
		goto bX
	}
	if base.F64_gt(gE, float64(9.223372036854775e+18)) != 0 {
		goto bY
	}
	E = base.I64_trunc_sat_f64_s(gE)
	goto t
bX:
	E = int64(-9223372036854775807 - 1)
	goto t
bY:
	E = 9223372036854775807
	goto t
bW:
	bn = 0
	bo = hi
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = hk
	hl = bo + w
	cY = hk
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = cY + hl
	d = p + 44
	bX = 0
	bd = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[130]))))
	switch nH {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2, 27:
		J = bd
		goto v
	case 3:
		goto az
	case 4, 5:
		goto b2
	case 6:
		goto b3
	case 7:
		goto b4
	case 8:
		goto b5
	case 9:
		goto b6
	case 10:
		goto b7
	case 11:
		goto b8
	case 12:
		goto b9
	case 13:
		goto ca
	case 14:
		goto cb
	case 15:
		goto cc
	case 16:
		goto cd
	case 17:
		goto ce
	case 18:
		goto cf
	case 19:
		goto cg
	case 20:
		goto ch
	case 21:
		goto ci
	case 22:
		goto cj
	case 23:
		goto ck
	case 24:
		goto cl
	case 25:
		goto cm
	case 26:
		goto cn
	default:
	case 29:
		goto co
	case 30:
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
b:
	af = 1
I:
	r = af
i:
	do = cY + base.I32_wrap_i64(r)
	hT = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if hT&-2 == 184 {
		cY = do
		goto bZ
	}
	if hT != 22 {
		dQ = do
		goto aA
	}
	dp = do
	bt = 1
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = dp + hl
	e = p + 44
	b4 = 0
	be = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[130]))))
	switch oq {
	case 0:
		goto cr
	case 1:
		goto cs
	case 2, 27:
		N = be
		goto w
	case 3:
		goto aB
	case 4, 5:
		goto ct
	case 6:
		goto cu
	case 7:
		goto cv
	case 8:
		goto cw
	case 9:
		goto cx
	case 10:
		goto cy
	case 11:
		goto cz
	case 12:
		goto cA
	case 13:
		goto cB
	case 14:
		goto cC
	case 15:
		goto cD
	case 16:
		goto cE
	case 17:
		goto cF
	case 18:
		goto cG
	case 19:
		goto cH
	case 20:
		goto cI
	case 21:
		goto cJ
	case 22:
		goto cK
	case 23:
		goto cL
	case 24:
		goto cM
	case 25:
		goto cN
	case 26:
		goto cO
	default:
	case 29:
		goto cP
	case 30:
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
c:
	aj = 1
J:
	s = aj
j:
	dP = dp + base.I32_wrap_i64(s)
	is = *(*int32)(unsafe.Add(a, uint32(p)+44))
	switch is - 22 {
	case 0:
		goto cR
	case 1:
		goto cS
	default:
	}
	if is != 186 {
		by = bt
		goto ah
	}
	dQ = dP
aA:
	Y = dQ + bo
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = it
	dR = Y + w
	dS = it
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = dS + dR
	f = p + 44
	cb = 0
	bf = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[130]))))
	switch o9 {
	case 0:
		goto cV
	case 1:
		goto cW
	case 2, 27:
		Q = bf
		goto x
	case 3:
		goto aC
	case 4, 5:
		goto cX
	case 6:
		goto cY
	case 7:
		goto cZ
	case 8:
		goto c0
	case 9:
		goto c1
	case 10:
		goto c2
	case 11:
		goto c3
	case 12:
		goto c4
	case 13:
		goto c5
	case 14:
		goto c6
	case 15:
		goto c7
	case 16:
		goto c8
	case 17:
		goto c9
	case 18:
		goto da
	case 19:
		goto db
	case 20:
		goto dc
	case 21:
		goto dd
	case 22:
		goto de
	case 23:
		goto df
	case 24:
		goto dg
	case 25:
		goto dh
	case 26:
		goto di
	default:
	case 29:
		goto dj
	case 30:
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
d:
	an = 1
K:
	t = an
k:
	ei = dS + base.I32_wrap_i64(t)
	ej = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if ej&-2 == 184 {
		dS = ei
		goto cU
	}
	if ej == 22 {
		goto dl
	}
	jA = ei
	bJ = ej
dm:
	switch bJ - 23 {
	case 0, 2:
		goto dn
	case 1:
		goto aD
	default:
	}
	if bJ != 186 {
		goto aD
	}
do:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 126098
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8571027
	m.StepsLeft = b - 1
	Fn21352(m, 11, 8808890, p+16)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	qC = *(*int32)(unsafe.Add(a, uint32(l0)))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC)+16)))
	if qD&1 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn21481(m, l0, 8767261, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto h
	}
	goto G
n:
	q = 2
	goto g
y:
	q = ac
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	ac = fp
	goto y
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ac = bW
	goto y
L:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[131]))))
	if nA&70 == 0 {
		ab = H
		goto H
	}
	cX = base.I32_wrap_i64(H) + i + 1
	kz = H
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	kA = kz + 1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+uint32(_consts[131]))))
	if nC&70 != 0 {
		cX = cX + 1
		kz = kA
		goto dp
	}
	ab = kA
	goto H
aj:
	bm = gK
	aC = gU
	aD = gT
	bV = bQ
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aC-58)&255) <= 245 {
		goto dr
	}
	ha = aD
ds:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(bm+(i+1)))))
	bm = bm + 1
	aC = ny
	aD = ha
	bV = bV + 1
	goto dq
u:
	cO = i + base.I32_wrap_i64(G)
	kw = G - 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = kw + 1
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw)+uint32(_consts[131]))))
	if nx&70 != 0 {
		cO = cO + 1
		kw = kx
		goto dt
	}
	fp = kx
	goto ai
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = 0
	goto g
bV:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nu != 187 {
		G = bc
		goto u
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nv != 191 {
		G = bc
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = 3
	goto g
bw:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ns != 39 {
		G = bc
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	g6 = i + 1
	ks = 1
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = ks + 1
	cL = g6 + 1
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[131]))))
	if nt&8 != 0 {
		g6 = cL
		ks = bU
		goto du
	}
	if g7 == 39 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cM = cL
	fk = bU
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	g8 = 0
	if base.B2i32(cN == g8)|base.B2i32(cN == 39) == g8 {
		goto dy
	}
	ku = fk
	kv = base.I64_extend_i32_u(base.B2i32(cN != 0))
dz:
	q = kv + ku
	goto g
bx:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+uint32(_consts[130]))))
	if 2 < uint32(ni) {
		G = bc
		goto u
	}
	cH = i + 2
	kp = 1
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = kp + 1
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[130]))))
	if uint32(nj) < 3 {
		cH = cH + 1
		kp = x
		goto dA
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[131]))))
	if nk&70 != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	rA = int64(*(*uint8)(unsafe.Add(a, uint32(nl)+uint32(_consts[122]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	rB = int64(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[122]))))
	rC = base.I64_rem_s(rA*3^rB<<2^x, int64(127))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rC))+uint32(_consts[132]))))
	if g2 != 0 {
		goto dC
	}
aF:
	q = x
	goto g
by:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gW == 0 {
		goto dD
	}
	gX = gW
	F = 1
	Z = bQ
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = gX & 255
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[131]))))
	if ne&70 != 0 {
		goto dF
	}
	if base.B2i32(cF != 40)|base.B2i32(Z <= 0) == 0 {
		goto dG
	}
	if cF != 58 {
		bT = F
		fj = Z
		goto aG
	}
	km = F + 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(km)))))
	if ng != 58 {
		bT = F
		fj = Z
		goto aG
	}
	kn = km
	fh = Z
dH:
	fi = kn + 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fi)))))
	if gZ != 0 {
		gX = gZ
		F = fi
		Z = fh
		goto dE
	}
	bT = fi
	fj = fh
aG:
	if fj != 0 {
		ab = bT
		goto H
	}
	ko = bT
dI:
	bW = ko
	goto T
bz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cE = i + 1
	kj = bQ
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = kj + 1
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if 246 <= uint32((nd-58)&255) {
		cE = cE + 1
		kj = kk
		goto dJ
	}
	ab = kk
	goto H
dK:
	cD = i + 1
	ff = 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if gV == 0 {
		bW = ff
		goto T
	}
	ki = ff + 1
	if gV != 93 {
		cD = cD + 1
		ff = ki
		goto dL
	}
	fp = ki
	goto ai
ax:
	gT = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gU != 48 {
		goto aj
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m9|32 != 120 {
		goto aj
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na)+uint32(_consts[131]))))
	if nb&8 == 0 {
		goto aj
	}
	cB = i + 3
	fe = 3
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[131]))))
	if nc&8 == 0 {
		goto dN
	}
dO:
	cB = cB + 1
	fe = fe + 1
	goto dM
bT:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((m8-58)&255) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto a
dP:
	gR = gL
	fc = 1
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gR == aB {
		goto dR
	}
	kh = fc
dS:
	fd = kh + 1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fd)))))
	if gS != 0 {
		gR = gS
		fc = fd
		goto dQ
	}
	bW = fd
	goto T
bS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto a
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto a
bD:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m6 != 124 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto n
bI:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m5 != 61 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto n
bG:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch m4 - 61 {
	case 0:
		goto dV
	case 1:
		goto dW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto a
bF:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch m3 - 60 {
	case 0:
		goto dX
	case 1:
		goto dY
	case 2:
		goto dZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m2 == 61 {
		goto d0
	}
	kg = 1
d1:
	q = kg
	goto g
bP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto a
bJ:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m0 != 42 {
		goto aE
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if gO == 0 {
		goto aE
	}
	bj = i + 3
	gP = gO
	bR = 3
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP == 42 {
		goto d3
	}
d4:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if gQ == 0 {
		kf = bR
		goto aH
	}
	bj = bj + 1
	gP = gQ
	bR = bR + 1
	goto d2
bO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto a
bE:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	gN = mX - 45
	if gN != 0 {
		goto d5
	}
	cA = i + 2
	fb = 2
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	switch mY {
	case 0, 10:
		goto d7
	default:
	}
	cA = cA + 1
	fb = fb + 1
	goto d6
bA:
	cz = i + 1
	kc = bQ
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = kc + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	gM = 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(mV)+uint32(_consts[131]))))
	if mW&gM != 0 {
		cz = cz + gM
		kc = kd
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	ac = kd
	goto y
bB:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gL != 0 {
		goto dP
	}
	bW = 1
	goto T
bC:
	if aB != 93 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = 1
	goto g
d9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto a
ea:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if mZ == 62 {
		goto eb
	}
	ke = 2
ec:
	q = ke
	goto g
d5:
	if gN == 17 {
		goto ea
	}
	goto d9
d7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	ac = fb
	goto y
eb:
	ke = 3
	goto ec
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	ac = kf
	goto y
ed:
	kf = bR + 1
	goto aH
d3:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if m1 == 47 {
		goto ed
	}
	goto d4
d0:
	kg = 2
	goto d1
dX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto n
dZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto n
dY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto n
dW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto n
dV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto n
dU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto a
dT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto a
ee:
	if aB == 39 {
		goto ef
	}
	fp = bS
	goto ai
dR:
	bS = fc + 1
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bS)))))
	if m7 != aB {
		goto ee
	}
	kh = bS
	goto dS
ef:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	ac = bS
	goto y
dN:
	if cC != 95 {
		aG = cC
		H = fe
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto dO
dD:
	ko = 1
	goto dI
dF:
	kn = F
	fh = Z + 1
	goto dH
dG:
	cG = i + base.I32_wrap_i64(F) + 1
	fg = F + 1
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if bk == 0 {
		goto eh
	}
	kl = fg + 1
	if bk != 41 {
		goto ei
	}
ej:
	if bk == 41 {
		ab = kl
		goto H
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = fg
	goto g
ei:
	gY = 1
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[131]))))
	if nf&gY == 0 {
		cG = cG + gY
		fg = kl
		goto eg
	}
	goto ej
dB:
	G = x + 1
	goto u
aI:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nr
	goto aF
dC:
	g3 = g2
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = g3 & 255
	rD = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[134]))))
	if x != rD {
		goto U
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[135]))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[136]))))
	if g1&223 != nm {
		goto U
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[137]))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nn != no&223 {
		goto U
	}
	if x < 3 {
		goto aI
	}
	cJ = i + 2
	cK = cI + 44641186
	kq = x - 2
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if np != nq&223 {
		goto U
	}
	g4 = 1
	kr = kq - 1
	if base.B2i32(kr == 0) == 0 {
		cJ = cJ + g4
		cK = cK + g4
		kq = kr
		goto el
	}
	goto aI
U:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[138]))))
	if g5 != 0 {
		g3 = g5
		goto ek
	}
	goto aF
dv:
	kt = 1
	if bU&kt == 0 {
		ku = bU
		kv = kt
		goto dz
	}
	goto dw
dy:
	cM = cM + 1
	fk = fk + 1
	goto dx
aJ:
	if aF|32 != 101 {
		aG = aF
		H = aa
		goto L
	}
	hg = i + he
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+1))))
	if uint32((hh-58)&255) <= 245 {
		goto em
	}
en:
	if hf == 156 {
		goto eo
	}
ep:
	cV = base.I32_wrap_i64(aa) + i + 2
	fo = aa + 2
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if uint32((cW-58)&255) <= 245 {
		goto er
	}
es:
	cV = cV + 1
	fo = fo + 1
	goto eq
aK:
	aE = hb
	cQ = aD
	cS = 154
	fm = bV
	cP = aE
	hc = cQ
	cR = cS
	fl = fm
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP == 0 {
		goto et
	}
	cT = base.I32_wrap_i64(fl)
	ky = fl
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = cT + 1
	fn = ky + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+(i+1)))))
	if 245 < uint32((cU-58)&255) {
		cT = hd
		ky = fn
		goto eu
	}
	if cU != 95 {
		he = hd
		aF = cU
		hf = hc
		aa = fn
		goto aJ
	}
	aE = 0
	cS = 183
	fm = fn
	cP = aE
	cR = cS
	fl = fm
	goto aL
ev:
	hb = 1
	goto aK
dr:
	if aC == 95 {
		g9 = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = g9
		ha = g9
		goto ds
	}
	if aC != 46 {
		he = bm
		aF = aC
		hf = aD
		aa = bV
		goto aJ
	}
	if aD != 156 {
		goto ev
	}
	hb = 0
	goto aK
et:
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	aE = 1
	cQ = cR
	cP = aE
	hc = cQ
	goto aL
em:
	switch hh - 43 {
	case 0, 2:
	default:
		aG = aF
		H = aa
		goto L
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(hg+2))))
	if uint32((nz-58)&255) < 246 {
		aG = aF
		H = aa
		goto L
	}
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto ep
er:
	if cW == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto es
	}
	aG = cW
	H = fo
	goto L
ew:
	qG = m.G0
	a5 = qG - 16
	m.G0 = a5
	bK = 0
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = jC
	o = bK + dR
	h = a5 + 12
	cp = 0
	bh = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[130]))))
	switch qH {
	case 0:
		goto ey
	case 1:
		goto ez
	case 2, 27:
		W = bh
		goto z
	case 3:
		goto aM
	case 4, 5:
		goto eA
	case 6:
		goto eB
	case 7:
		goto eC
	case 8:
		goto eD
	case 9:
		goto eE
	case 10:
		goto eF
	case 11:
		goto eG
	case 12:
		goto eH
	case 13:
		goto eI
	case 14:
		goto eJ
	case 15:
		goto eK
	case 16:
		goto eL
	case 17:
		goto eM
	case 18:
		goto eN
	case 19:
		goto eO
	case 20:
		goto eP
	case 21:
		goto eQ
	case 22:
		goto eR
	case 23:
		goto eS
	case 24:
		goto eT
	case 25:
		goto eU
	case 26:
		goto eV
	default:
	case 29:
		goto eW
	case 30:
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
e:
	av = 1
M:
	v = av
l:
	rq = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if 4294967293 < uint32(rq-186) {
		bK = bK + base.I32_wrap_i64(v)
		goto ex
	}
	m.G0 = a5 + 16
	rr = *(*int32)(unsafe.Add(a, uint32(l0)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+20))
	m.StepsLeft = b - 1
	bP = Fn21381(m, rs)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto h
	}
	ka = bK + Y
	m.StepsLeft = b - 1
	Fn21376(m, bP, w, ka)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto h
	}
	if cx < 0 {
		goto eY
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ka + w
	m.StepsLeft = b - 1
	Fn21372(m, bP, 8512210, p)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn21489(m, l0, bP, 2)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto h
	}
	goto G
o:
	r = 2
	goto i
A:
	r = ag
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	ag = fE
	goto A
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	ag = b3
	goto A
N:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[131]))))
	if on&70 == 0 {
		af = K
		goto I
	}
	dn = base.I32_wrap_i64(K) + j + 1
	kY = K
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	kZ = kY + 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+uint32(_consts[131]))))
	if op&70 != 0 {
		dn = dn + 1
		kY = kZ
		goto eZ
	}
	af = kZ
	goto I
al:
	bs = 0
	aI = hv
	aJ = hu
	b2 = bX
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aI-58)&255) <= 245 {
		goto e1
	}
	hL = aJ
e2:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(j+1)))))
	bs = bs + 1
	aI = ol
	aJ = hL
	b2 = b2 + 1
	goto e0
v:
	de = j + base.I32_wrap_i64(J)
	kV = J - 1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = kV + 1
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+uint32(_consts[131]))))
	if ok&70 != 0 {
		de = de + 1
		kV = kW
		goto e3
	}
	fE = kW
	goto ak
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto b
co:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = 0
	goto i
cp:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oh != 187 {
		J = bd
		goto v
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oi != 191 {
		J = bd
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = 3
	goto i
b0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if of != 39 {
		J = bd
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hH = j + 1
	kR = 1
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = kR + 1
	db = hH + 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[131]))))
	if og&8 != 0 {
		hH = db
		kR = b1
		goto e4
	}
	if hI == 39 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dc = db
	fz = b1
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	hJ = 0
	if base.B2i32(dd == hJ)|base.B2i32(dd == 39) == hJ {
		goto e8
	}
	kT = fz
	kU = base.I64_extend_i32_u(base.B2i32(dd != 0))
e9:
	r = kU + kT
	goto i
b1:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(n4)+uint32(_consts[130]))))
	if 2 < uint32(n5) {
		J = bd
		goto v
	}
	c7 = j + 2
	kO = 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = kO + 1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[130]))))
	if uint32(n6) < 3 {
		c7 = c7 + 1
		kO = y
		goto fa
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[131]))))
	if n7&70 != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	rE = int64(*(*uint8)(unsafe.Add(a, uint32(n8)+uint32(_consts[122]))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rF = int64(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[122]))))
	rG = base.I64_rem_s(rE*3^rF<<2^y, int64(127))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rG))+uint32(_consts[132]))))
	if hD != 0 {
		goto fc
	}
aP:
	r = y
	goto i
b2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hx == 0 {
		goto fd
	}
	hy = hx
	I = 1
	ad = bX
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = hy & 255
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[131]))))
	if n1&70 != 0 {
		goto ff
	}
	if base.B2i32(c5 != 40)|base.B2i32(ad <= 0) == 0 {
		goto fg
	}
	if c5 != 58 {
		b0 = I
		fy = ad
		goto aQ
	}
	kL = I + 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kL)))))
	if n3 != 58 {
		b0 = I
		fy = ad
		goto aQ
	}
	kM = kL
	fw = ad
fh:
	fx = kM + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fx)))))
	if hA != 0 {
		hy = hA
		I = fx
		ad = fw
		goto fe
	}
	b0 = fx
	fy = fw
aQ:
	if fy != 0 {
		af = b0
		goto I
	}
	kN = b0
fi:
	b3 = kN
	goto V
b3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	c4 = j + 1
	kI = bX
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = kI + 1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if 246 <= uint32((n0-58)&255) {
		c4 = c4 + 1
		kI = kJ
		goto fj
	}
	af = kJ
	goto I
fk:
	c3 = j + 1
	fu = 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if hw == 0 {
		b3 = fu
		goto V
	}
	kH = fu + 1
	if hw != 93 {
		c3 = c3 + 1
		fu = kH
		goto fl
	}
	fE = kH
	goto ak
az:
	hu = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hv != 48 {
		goto al
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nW|32 != 120 {
		goto al
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX)+uint32(_consts[131]))))
	if nY&8 == 0 {
		goto al
	}
	c1 = j + 3
	ft = 3
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[131]))))
	if nZ&8 == 0 {
		goto fn
	}
fo:
	c1 = c1 + 1
	ft = ft + 1
	goto fm
cn:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((nV-58)&255) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto b
fp:
	hs = hm
	fr = 1
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hs == aH {
		goto fr
	}
	kG = fr
fs:
	fs = kG + 1
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fs)))))
	if ht != 0 {
		hs = ht
		fr = fs
		goto fq
	}
	b3 = fs
	goto V
cm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto b
b7:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nT != 124 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto o
cc:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nS != 61 {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto o
ca:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nR - 61 {
	case 0:
		goto fv
	case 1:
		goto fw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto b
b9:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nQ - 60 {
	case 0:
		goto fx
	case 1:
		goto fy
	case 2:
		goto fz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto b
cb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nP == 61 {
		goto fA
	}
	kF = 1
fB:
	r = kF
	goto i
cj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto b
cd:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nN != 42 {
		goto aO
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hp == 0 {
		goto aO
	}
	bp = j + 3
	hq = hp
	bY = 3
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hq == 42 {
		goto fD
	}
fE:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hr == 0 {
		kE = bY
		goto aR
	}
	bp = bp + 1
	hq = hr
	bY = bY + 1
	goto fC
ci:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto b
ch:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto b
b8:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ho = nK - 45
	if ho != 0 {
		goto fF
	}
	c0 = j + 2
	fq = 2
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	switch nL {
	case 0, 10:
		goto fH
	default:
	}
	c0 = c0 + 1
	fq = fq + 1
	goto fG
b4:
	cZ = j + 1
	kB = bX
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = kB + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hn = 1
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+uint32(_consts[131]))))
	if nJ&hn != 0 {
		cZ = cZ + hn
		kB = kC
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	ag = kC
	goto A
b5:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hm != 0 {
		goto fp
	}
	b3 = 1
	goto V
b6:
	if aH != 93 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = 1
	goto i
fJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if nM == 62 {
		goto fL
	}
	kD = 2
fM:
	r = kD
	goto i
fF:
	if ho == 17 {
		goto fK
	}
	goto fJ
fH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	ag = fq
	goto A
fL:
	kD = 3
	goto fM
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	ag = kE
	goto A
fN:
	kE = bY + 1
	goto aR
fD:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if nO == 47 {
		goto fN
	}
	goto fE
fA:
	kF = 2
	goto fB
fx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto o
fz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto o
fy:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto o
fw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto o
fv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto o
fu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto b
ft:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto b
fO:
	if aH == 39 {
		goto fP
	}
	fE = bZ
	goto ak
fr:
	bZ = fr + 1
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bZ)))))
	if nU != aH {
		goto fO
	}
	kG = bZ
	goto fs
fP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	ag = bZ
	goto A
fn:
	if c2 != 95 {
		aM = c2
		K = ft
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto fo
fd:
	kN = 1
	goto fi
ff:
	kM = I
	fw = ad + 1
	goto fh
fg:
	c6 = j + base.I32_wrap_i64(I) + 1
	fv = I + 1
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if bq == 0 {
		goto fR
	}
	kK = fv + 1
	if bq != 41 {
		goto fS
	}
fT:
	if bq == 41 {
		af = kK
		goto I
	}
fR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = fv
	goto i
fS:
	hz = 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[131]))))
	if n2&hz == 0 {
		c6 = c6 + hz
		fv = kK
		goto fQ
	}
	goto fT
fb:
	J = y + 1
	goto v
aS:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = oe
	goto aP
fc:
	hE = hD
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = hE & 255
	rH = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[134]))))
	if y != rH {
		goto W
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[135]))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[136]))))
	if hC&223 != n9 {
		goto W
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[137]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oa != ob&223 {
		goto W
	}
	if y < 3 {
		goto aS
	}
	c9 = j + 2
	da = c8 + 44641186
	kP = y - 2
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if oc != od&223 {
		goto W
	}
	hF = 1
	kQ = kP - 1
	if base.B2i32(kQ == 0) == 0 {
		c9 = c9 + hF
		da = da + hF
		kP = kQ
		goto fV
	}
	goto aS
W:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[138]))))
	if hG != 0 {
		hE = hG
		goto fU
	}
	goto aP
e5:
	kS = 1
	if b1&kS == 0 {
		kT = b1
		kU = kS
		goto e9
	}
	goto e6
e8:
	dc = dc + 1
	fz = fz + 1
	goto e7
aT:
	if aL|32 != 101 {
		aM = aL
		K = ae
		goto N
	}
	hR = j + hP
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR+1))))
	if uint32((hS-58)&255) <= 245 {
		goto fW
	}
fX:
	if hQ == 156 {
		goto fY
	}
fZ:
	dl = base.I32_wrap_i64(ae) + j + 2
	fD = ae + 2
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if uint32((dm-58)&255) <= 245 {
		goto f1
	}
f2:
	dl = dl + 1
	fD = fD + 1
	goto f0
aU:
	aK = hM
	dg = aJ
	di = 154
	fB = b2
	df = aK
	hN = dg
	dh = di
	fA = fB
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if df == 0 {
		goto f3
	}
	dj = base.I32_wrap_i64(fA)
	kX = fA
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = dj + 1
	fC = kX + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj+(j+1)))))
	if 245 < uint32((dk-58)&255) {
		dj = hO
		kX = fC
		goto f4
	}
	if dk != 95 {
		hP = hO
		aL = dk
		hQ = hN
		ae = fC
		goto aT
	}
	aK = 0
	di = 183
	fB = fC
	df = aK
	dh = di
	fA = fB
	goto aV
f5:
	hM = 1
	goto aU
e1:
	if aI == 95 {
		hK = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hK
		hL = hK
		goto e2
	}
	if aI != 46 {
		hP = bs
		aL = aI
		hQ = aJ
		ae = b2
		goto aT
	}
	if aJ != 156 {
		goto f5
	}
	hM = 0
	goto aU
f3:
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	aK = 1
	dg = dh
	df = aK
	hN = dg
	goto aV
fW:
	switch hS - 43 {
	case 0, 2:
	default:
		aM = aL
		K = ae
		goto N
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(hR+2))))
	if uint32((om-58)&255) < 246 {
		aM = aL
		K = ae
		goto N
	}
	goto fX
fY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto fZ
f1:
	if dm == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto f2
	}
	aM = dm
	K = fD
	goto N
f6:
	dQ = dP
	goto aA
p:
	s = 2
	goto j
B:
	s = ak
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	ak = fT
	goto B
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	ak = ca
	goto B
O:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[131]))))
	if o6&70 == 0 {
		aj = O
		goto J
	}
	dO = base.I32_wrap_i64(O) + k + 1
	ln = O
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	lo = ln + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+uint32(_consts[131]))))
	if o8&70 != 0 {
		dO = dO + 1
		ln = lo
		goto f7
	}
	aj = lo
	goto J
an:
	bx = 0
	aO = h3
	aP = h2
	b9 = b4
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aO-58)&255) <= 245 {
		goto f9
	}
	ik = aP
ga:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+(k+1)))))
	bx = bx + 1
	aO = o4
	aP = ik
	b9 = b9 + 1
	goto f8
w:
	dF = k + base.I32_wrap_i64(N)
	lk = N - 1
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = lk + 1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+uint32(_consts[131]))))
	if o3&70 != 0 {
		dF = dF + 1
		lk = ll
		goto gb
	}
	fT = ll
	goto am
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto c
cP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = 0
	goto j
cQ:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o0 != 187 {
		N = be
		goto w
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if o1 != 191 {
		N = be
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = 3
	goto j
cr:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oY != 39 {
		N = be
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	ig = k + 1
	lg = 1
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = lg + 1
	dC = ig + 1
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[131]))))
	if oZ&8 != 0 {
		ig = dC
		lg = b8
		goto gc
	}
	if ih == 39 {
		goto gd
	}
ge:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dD = dC
	fO = b8
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	ii = 0
	if base.B2i32(dE == ii)|base.B2i32(dE == 39) == ii {
		goto gg
	}
	li = fO
	lj = base.I64_extend_i32_u(base.B2i32(dE != 0))
gh:
	s = lj + li
	goto j
cs:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+uint32(_consts[130]))))
	if 2 < uint32(oO) {
		N = be
		goto w
	}
	dy = k + 2
	ld = 1
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = ld + 1
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[130]))))
	if uint32(oP) < 3 {
		dy = dy + 1
		ld = z
		goto gi
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[131]))))
	if oQ&70 != 0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	rI = int64(*(*uint8)(unsafe.Add(a, uint32(oR)+uint32(_consts[122]))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	rJ = int64(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[122]))))
	rK = base.I64_rem_s(rI*3^rJ<<2^z, int64(127))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rK))+uint32(_consts[132]))))
	if ib != 0 {
		goto gk
	}
aX:
	s = z
	goto j
ct:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if h5 == 0 {
		goto gl
	}
	h6 = h5
	L = 1
	ah = b4
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = h6 & 255
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[131]))))
	if oK&70 != 0 {
		goto gn
	}
	if base.B2i32(dw != 40)|base.B2i32(ah <= 0) == 0 {
		goto gp
	}
	if dw != 58 {
		b7 = L
		fN = ah
		goto aY
	}
	la = L + 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(la)))))
	if oM != 58 {
		b7 = L
		fN = ah
		goto aY
	}
	lb = la
	fL = ah
gq:
	fM = lb + 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fM)))))
	if h8 != 0 {
		h6 = h8
		L = fM
		ah = fL
		goto gm
	}
	b7 = fM
	fN = fL
aY:
	if fN != 0 {
		aj = b7
		goto J
	}
	lc = b7
gr:
	ca = lc
	goto X
cu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dv = k + 1
	k7 = b4
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = k7 + 1
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if 246 <= uint32((oJ-58)&255) {
		dv = dv + 1
		k7 = k8
		goto gs
	}
	aj = k8
	goto J
gt:
	du = k + 1
	fJ = 1
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if h4 == 0 {
		ca = fJ
		goto X
	}
	k6 = fJ + 1
	if h4 != 93 {
		du = du + 1
		fJ = k6
		goto gu
	}
	fT = k6
	goto am
aB:
	h2 = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = h2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if h3 != 48 {
		goto an
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oF|32 != 120 {
		goto an
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(oG)+uint32(_consts[131]))))
	if oH&8 == 0 {
		goto an
	}
	ds = k + 3
	fI = 3
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[131]))))
	if oI&8 == 0 {
		goto gw
	}
gx:
	ds = ds + 1
	fI = fI + 1
	goto gv
cO:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((oE-58)&255) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto c
gy:
	h0 = hU
	fG = 1
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h0 == aN {
		goto gA
	}
	k5 = fG
gB:
	fH = k5 + 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fH)))))
	if h1 != 0 {
		h0 = h1
		fG = fH
		goto gz
	}
	ca = fH
	goto X
cN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto c
cM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto c
cL:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto c
cy:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oC != 124 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	goto p
cD:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oB != 61 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto p
cB:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oA - 61 {
	case 0:
		goto gE
	case 1:
		goto gF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto c
cA:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oz - 60 {
	case 0:
		goto gG
	case 1:
		goto gH
	case 2:
		goto gI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto c
cC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oy == 61 {
		goto gJ
	}
	k4 = 1
gK:
	s = k4
	goto j
cK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto c
cE:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ow != 42 {
		goto aW
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if hX == 0 {
		goto aW
	}
	bu = k + 3
	hY = hX
	b5 = 3
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hY == 42 {
		goto gM
	}
gN:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if hZ == 0 {
		k3 = b5
		goto aZ
	}
	bu = bu + 1
	hY = hZ
	b5 = b5 + 1
	goto gL
cJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto c
cI:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto c
cH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto c
cG:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto c
cF:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto c
cz:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	hW = ot - 45
	if hW != 0 {
		goto gO
	}
	dr = k + 2
	fF = 2
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	switch ou {
	case 0, 10:
		goto gQ
	default:
	}
	dr = dr + 1
	fF = fF + 1
	goto gP
cv:
	dq = k + 1
	k0 = b4
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = k0 + 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	hV = 1
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or)+uint32(_consts[131]))))
	if os&hV != 0 {
		dq = dq + hV
		k0 = k1
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	ak = k1
	goto B
cw:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if hU != 0 {
		goto gy
	}
	ca = 1
	goto X
cx:
	if aN != 93 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = 1
	goto j
gS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto c
gT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ov == 62 {
		goto gU
	}
	k2 = 2
gV:
	s = k2
	goto j
gO:
	if hW == 17 {
		goto gT
	}
	goto gS
gQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	ak = fF
	goto B
gU:
	k2 = 3
	goto gV
aZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	ak = k3
	goto B
gW:
	k3 = b5 + 1
	goto aZ
gM:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if ox == 47 {
		goto gW
	}
	goto gN
gJ:
	k4 = 2
	goto gK
gG:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	goto p
gI:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto p
gH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	goto p
gF:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	goto p
gE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	goto p
gD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto c
gC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto c
gX:
	if aN == 39 {
		goto gY
	}
	fT = b6
	goto am
gA:
	b6 = fG + 1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(b6)))))
	if oD != aN {
		goto gX
	}
	k5 = b6
	goto gB
gY:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	ak = b6
	goto B
gw:
	if dt != 95 {
		aS = dt
		O = fI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto gx
gl:
	lc = 1
	goto gr
gn:
	lb = L
	fL = ah + 1
	goto gq
gp:
	dx = k + base.I32_wrap_i64(L) + 1
	fK = L + 1
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if bv == 0 {
		goto g0
	}
	k9 = fK + 1
	if bv != 41 {
		goto g1
	}
g2:
	if bv == 41 {
		aj = k9
		goto J
	}
g0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fK
	goto j
g1:
	h7 = 1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[131]))))
	if oL&h7 == 0 {
		dx = dx + h7
		fK = k9
		goto gZ
	}
	goto g2
gj:
	N = z + 1
	goto w
a0:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = oX
	goto aX
gk:
	ic = ib
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = ic & 255
	rL = int64(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[134]))))
	if z != rL {
		goto Y
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[135]))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[136]))))
	if ia&223 != oS {
		goto Y
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[137]))))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oT != oU&223 {
		goto Y
	}
	if z < 3 {
		goto a0
	}
	dA = k + 2
	dB = dz + 44641186
	le = z - 2
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if oV != oW&223 {
		goto Y
	}
	id = 1
	lf = le - 1
	if base.B2i32(lf == 0) == 0 {
		dA = dA + id
		dB = dB + id
		le = lf
		goto g4
	}
	goto a0
Y:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[138]))))
	if ie != 0 {
		ic = ie
		goto g3
	}
	goto aX
gd:
	lh = 1
	if b8&lh == 0 {
		li = b8
		lj = lh
		goto gh
	}
	goto ge
gg:
	dD = dD + 1
	fO = fO + 1
	goto gf
a1:
	if aR|32 != 101 {
		aS = aR
		O = ai
		goto O
	}
	iq = k + io
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+1))))
	if uint32((ir-58)&255) <= 245 {
		goto g5
	}
g6:
	if ip == 156 {
		goto g7
	}
g8:
	dM = base.I32_wrap_i64(ai) + k + 2
	fS = ai + 2
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if uint32((dN-58)&255) <= 245 {
		goto ha
	}
hb:
	dM = dM + 1
	fS = fS + 1
	goto g9
a2:
	aQ = il
	dH = aP
	dJ = 154
	fQ = b9
	dG = aQ
	im = dH
	dI = dJ
	fP = fQ
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 0 {
		goto hc
	}
	dK = base.I32_wrap_i64(fP)
	lm = fP
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = dK + 1
	fR = lm + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+(k+1)))))
	if 245 < uint32((dL-58)&255) {
		dK = in
		lm = fR
		goto hd
	}
	if dL != 95 {
		io = in
		aR = dL
		ip = im
		ai = fR
		goto a1
	}
	aQ = 0
	dJ = 183
	fQ = fR
	dG = aQ
	dI = dJ
	fP = fQ
	goto a3
he:
	il = 1
	goto a2
f9:
	if aO == 95 {
		ij = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = ij
		ik = ij
		goto ga
	}
	if aO != 46 {
		io = bx
		aR = aO
		ip = aP
		ai = b9
		goto a1
	}
	if aP != 156 {
		goto he
	}
	il = 0
	goto a2
hc:
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	aQ = 1
	dH = dI
	dG = aQ
	im = dH
	goto a3
g5:
	switch ir - 43 {
	case 0, 2:
	default:
		aS = aR
		O = ai
		goto O
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(iq+2))))
	if uint32((o5-58)&255) < 246 {
		aS = aR
		O = ai
		goto O
	}
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto g8
ha:
	if dN == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto hb
	}
	aS = dN
	O = fS
	goto O
ah:
	if 0 < by {
		dp = dP
		bt = by
		goto cq
	}
	goto f6
cS:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 22
	by = bt - 1
	goto ah
cR:
	by = bt + 1
	goto ah
dn:
	jB = bn + 1
	if bn < cx {
		bn = jB
		bo = Y
		goto ay
	}
	qF = base.B2i32(cx < 0)
	if qF&base.B2i32(bJ != 23) != 0 {
		bn = jB
		bo = Y
		goto ay
	}
	goto ew
q:
	t = 2
	goto k
C:
	t = ao
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	ao = f8
	goto C
Z:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ao = ch
	goto C
P:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[131]))))
	if pP&70 == 0 {
		an = R
		goto K
	}
	eh = base.I32_wrap_i64(R) + l + 1
	lM = R
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	lN = lM + 1
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(pQ)+uint32(_consts[131]))))
	if pR&70 != 0 {
		eh = eh + 1
		lM = lN
		goto hf
	}
	an = lN
	goto K
ap:
	bC = 0
	aU = iD
	aV = iC
	cg = cb
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aU-58)&255) <= 245 {
		goto hh
	}
	iT = aV
hi:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(bC+(l+1)))))
	bC = bC + 1
	aU = pN
	aV = iT
	cg = cg + 1
	goto hg
x:
	d8 = l + base.I32_wrap_i64(Q)
	lJ = Q - 1
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = lJ + 1
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+uint32(_consts[131]))))
	if pM&70 != 0 {
		d8 = d8 + 1
		lJ = lK
		goto hj
	}
	f8 = lK
	goto ao
a4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto d
dj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = 0
	goto k
dk:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pJ != 187 {
		Q = bf
		goto x
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pK != 191 {
		Q = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = 3
	goto k
cV:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pH != 39 {
		Q = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iP = l + 1
	lF = 1
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = lF + 1
	d5 = iP + 1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[131]))))
	if pI&8 != 0 {
		iP = d5
		lF = cf
		goto hk
	}
	if iQ == 39 {
		goto hl
	}
hm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	d6 = d5
	f3 = cf
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	iR = 0
	if base.B2i32(d7 == iR)|base.B2i32(d7 == 39) == iR {
		goto ho
	}
	lH = f3
	lI = base.I64_extend_i32_u(base.B2i32(d7 != 0))
hp:
	t = lI + lH
	goto k
cW:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+uint32(_consts[130]))))
	if 2 < uint32(px) {
		Q = bf
		goto x
	}
	d1 = l + 2
	lC = 1
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = lC + 1
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	py = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[130]))))
	if uint32(py) < 3 {
		d1 = d1 + 1
		lC = A
		goto hq
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[131]))))
	if pz&70 != 0 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	rM = int64(*(*uint8)(unsafe.Add(a, uint32(pA)+uint32(_consts[122]))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rN = int64(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[122]))))
	rO = base.I64_rem_s(rM*3^rN<<2^A, int64(127))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rO))+uint32(_consts[132]))))
	if iL != 0 {
		goto hs
	}
a5:
	t = A
	goto k
cX:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iF == 0 {
		goto ht
	}
	iG = iF
	P = 1
	al = cb
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = iG & 255
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[131]))))
	if pt&70 != 0 {
		goto hv
	}
	if base.B2i32(dZ != 40)|base.B2i32(al <= 0) == 0 {
		goto hw
	}
	if dZ != 58 {
		ce = P
		f2 = al
		goto a6
	}
	lz = P + 1
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lz)))))
	if pv != 58 {
		ce = P
		f2 = al
		goto a6
	}
	lA = lz
	f0 = al
hx:
	f1 = lA + 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(f1)))))
	if iI != 0 {
		iG = iI
		P = f1
		al = f0
		goto hu
	}
	ce = f1
	f2 = f0
a6:
	if f2 != 0 {
		an = ce
		goto K
	}
	lB = ce
hy:
	ch = lB
	goto Z
cY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	dY = l + 1
	lw = cb
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = lw + 1
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if 246 <= uint32((ps-58)&255) {
		dY = dY + 1
		lw = lx
		goto hz
	}
	an = lx
	goto K
hA:
	dX = l + 1
	fY = 1
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if iE == 0 {
		ch = fY
		goto Z
	}
	lv = fY + 1
	if iE != 93 {
		dX = dX + 1
		fY = lv
		goto hB
	}
	f8 = lv
	goto ao
aC:
	iC = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iC
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iD != 48 {
		goto ap
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if po|32 != 120 {
		goto ap
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp)+uint32(_consts[131]))))
	if pq&8 == 0 {
		goto ap
	}
	dV = l + 3
	fX = 3
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[131]))))
	if pr&8 == 0 {
		goto hD
	}
hE:
	dV = dV + 1
	fX = fX + 1
	goto hC
di:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((pn-58)&255) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto d
hF:
	iA = iu
	fV = 1
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iA == aT {
		goto hH
	}
	lu = fV
hI:
	fW = lu + 1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fW)))))
	if iB != 0 {
		iA = iB
		fV = fW
		goto hG
	}
	ch = fW
	goto Z
dh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto d
dg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto d
df:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto d
c2:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pl != 124 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	goto q
c7:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pk != 61 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto q
c5:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pj - 61 {
	case 0:
		goto hL
	case 1:
		goto hM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto d
c4:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pi - 60 {
	case 0:
		goto hN
	case 1:
		goto hO
	case 2:
		goto hP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto d
c6:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ph == 61 {
		goto hQ
	}
	lt = 1
hR:
	t = lt
	goto k
de:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto d
c8:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pf != 42 {
		goto a4
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ix == 0 {
		goto a4
	}
	bz = l + 3
	iy = ix
	cc = 3
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iy == 42 {
		goto hT
	}
hU:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if iz == 0 {
		ls = cc
		goto a7
	}
	bz = bz + 1
	iy = iz
	cc = cc + 1
	goto hS
dd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto d
dc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto d
db:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto d
da:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto d
c9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto d
c3:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	iw = pc - 45
	if iw != 0 {
		goto hV
	}
	dU = l + 2
	fU = 2
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	switch pd {
	case 0, 10:
		goto hX
	default:
	}
	dU = dU + 1
	fU = fU + 1
	goto hW
cZ:
	dT = l + 1
	lp = cb
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = lp + 1
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	iv = 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[131]))))
	if pb&iv != 0 {
		dT = dT + iv
		lp = lq
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	ao = lq
	goto C
c0:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iu != 0 {
		goto hF
	}
	ch = 1
	goto Z
c1:
	if aT != 93 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = 1
	goto k
hZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto d
h0:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pe == 62 {
		goto h1
	}
	lr = 2
h2:
	t = lr
	goto k
hV:
	if iw == 17 {
		goto h0
	}
	goto hZ
hX:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	ao = fU
	goto C
h1:
	lr = 3
	goto h2
a7:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	ao = ls
	goto C
h3:
	ls = cc + 1
	goto a7
hT:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if pg == 47 {
		goto h3
	}
	goto hU
hQ:
	lt = 2
	goto hR
hN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	goto q
hP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto q
hO:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	goto q
hM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	goto q
hL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	goto q
hK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto d
hJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto d
h4:
	if aT == 39 {
		goto h5
	}
	f8 = cd
	goto ao
hH:
	cd = fV + 1
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(cd)))))
	if pm != aT {
		goto h4
	}
	lu = cd
	goto hI
h5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	ao = cd
	goto C
hD:
	if dW != 95 {
		aY = dW
		R = fX
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto hE
ht:
	lB = 1
	goto hy
hv:
	lA = P
	f0 = al + 1
	goto hx
hw:
	d0 = l + base.I32_wrap_i64(P) + 1
	fZ = P + 1
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if bA == 0 {
		goto h7
	}
	ly = fZ + 1
	if bA != 41 {
		goto h8
	}
h9:
	if bA == 41 {
		an = ly
		goto K
	}
h7:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fZ
	goto k
h8:
	iH = 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[131]))))
	if pu&iH == 0 {
		d0 = d0 + iH
		fZ = ly
		goto h6
	}
	goto h9
hr:
	Q = A + 1
	goto x
a8:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = pG
	goto a5
hs:
	iM = iL
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = iM & 255
	rP = int64(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[134]))))
	if A != rP {
		goto aa
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[135]))))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[136]))))
	if iK&223 != pB {
		goto aa
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[137]))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pC != pD&223 {
		goto aa
	}
	if A < 3 {
		goto a8
	}
	d3 = l + 2
	d4 = d2 + 44641186
	lD = A - 2
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if pE != pF&223 {
		goto aa
	}
	iN = 1
	lE = lD - 1
	if base.B2i32(lE == 0) == 0 {
		d3 = d3 + iN
		d4 = d4 + iN
		lD = lE
		goto ib
	}
	goto a8
aa:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[138]))))
	if iO != 0 {
		iM = iO
		goto ia
	}
	goto a5
hl:
	lG = 1
	if cf&lG == 0 {
		lH = cf
		lI = lG
		goto hp
	}
	goto hm
ho:
	d6 = d6 + 1
	f3 = f3 + 1
	goto hn
a9:
	if aX|32 != 101 {
		aY = aX
		R = am
		goto P
	}
	iZ = l + iX
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+1))))
	if uint32((i0-58)&255) <= 245 {
		goto ic
	}
id:
	if iY == 156 {
		goto ie
	}
ig:
	ef = base.I32_wrap_i64(am) + l + 2
	f7 = am + 2
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if uint32((eg-58)&255) <= 245 {
		goto ii
	}
ij:
	ef = ef + 1
	f7 = f7 + 1
	goto ih
ba:
	aW = iU
	ea = aV
	ec = 154
	f5 = cg
	d9 = aW
	iV = ea
	eb = ec
	f4 = f5
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		goto ik
	}
	ed = base.I32_wrap_i64(f4)
	lL = f4
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = ed + 1
	f6 = lL + 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+(l+1)))))
	if 245 < uint32((ee-58)&255) {
		ed = iW
		lL = f6
		goto il
	}
	if ee != 95 {
		iX = iW
		aX = ee
		iY = iV
		am = f6
		goto a9
	}
	aW = 0
	ec = 183
	f5 = f6
	d9 = aW
	eb = ec
	f4 = f5
	goto bb
im:
	iU = 1
	goto ba
hh:
	if aU == 95 {
		iS = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iS
		iT = iS
		goto hi
	}
	if aU != 46 {
		iX = bC
		aX = aU
		iY = aV
		am = cg
		goto a9
	}
	if aV != 156 {
		goto im
	}
	iU = 0
	goto ba
ik:
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	aW = 1
	ea = eb
	d9 = aW
	iV = ea
	goto bb
ic:
	switch i0 - 43 {
	case 0, 2:
	default:
		aY = aX
		R = am
		goto P
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+2))))
	if uint32((pO-58)&255) < 246 {
		aY = aX
		R = am
		goto P
	}
	goto id
ie:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto ig
ii:
	if eg == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto ij
	}
	aY = eg
	R = f7
	goto P
aD:
	Y = jA + Y
	goto cT
dl:
	ek = ei
	bD = 1
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = ek + dR
	g = p + 44
	ci = 0
	bg = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[130]))))
	switch pS {
	case 0:
		goto io
	case 1:
		goto ip
	case 2, 27:
		T = bg
		goto D
	case 3:
		goto bc
	case 4, 5:
		goto iq
	case 6:
		goto ir
	case 7:
		goto is
	case 8:
		goto it
	case 9:
		goto iu
	case 10:
		goto iv
	case 11:
		goto iw
	case 12:
		goto ix
	case 13:
		goto iy
	case 14:
		goto iz
	case 15:
		goto iA
	case 16:
		goto iB
	case 17:
		goto iC
	case 18:
		goto iD
	case 19:
		goto iE
	case 20:
		goto iF
	case 21:
		goto iG
	case 22:
		goto iH
	case 23:
		goto iI
	case 24:
		goto iJ
	case 25:
		goto iK
	case 26:
		goto iL
	default:
	case 29:
		goto iM
	case 30:
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
f:
	ar = 1
Q:
	u = ar
m:
	eK = *(*int32)(unsafe.Add(a, uint32(p)+44))
	switch eK - 22 {
	case 0:
		goto iO
	case 1:
		goto iP
	default:
	}
	if eK != 186 {
		eL = eK
		bI = bD
		goto aq
	}
	goto do
iQ:
	jA = jz
	bJ = eL
	goto dm
r:
	u = 2
	goto m
E:
	u = as
	goto m
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	as = gn
	goto E
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	as = co
	goto E
R:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[131]))))
	if qy&70 == 0 {
		ar = U
		goto Q
	}
	eJ = base.I32_wrap_i64(U) + n + 1
	me = U
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	mf = me + 1
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(qz)+uint32(_consts[131]))))
	if qA&70 != 0 {
		eJ = eJ + 1
		me = mf
		goto iR
	}
	ar = mf
	goto Q
as:
	bH = 0
	a0 = ja
	a1 = i9
	cn = ci
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a0-58)&255) <= 245 {
		goto iT
	}
	jq = a1
iU:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(bH+(n+1)))))
	bH = bH + 1
	a0 = qw
	a1 = jq
	cn = cn + 1
	goto iS
D:
	eA = n + base.I32_wrap_i64(T)
	mb = T - 1
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = mb + 1
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(qu)+uint32(_consts[131]))))
	if qv&70 != 0 {
		eA = eA + 1
		mb = mc
		goto iV
	}
	gn = mc
	goto ar
bd:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto f
iM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = 0
	goto m
iN:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qs != 187 {
		T = bg
		goto D
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qt != 191 {
		T = bg
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = 3
	goto m
io:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qq != 39 {
		T = bg
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jm = n + 1
	l7 = 1
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = l7 + 1
	ex = jm + 1
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[131]))))
	if qr&8 != 0 {
		jm = ex
		l7 = cm
		goto iW
	}
	if jn == 39 {
		goto iX
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	ey = ex
	gi = cm
iZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	jo = 0
	if base.B2i32(ez == jo)|base.B2i32(ez == 39) == jo {
		goto i0
	}
	l9 = gi
	ma = base.I64_extend_i32_u(base.B2i32(ez != 0))
i1:
	u = ma + l9
	goto m
ip:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(qf)+uint32(_consts[130]))))
	if 2 < uint32(qg) {
		T = bg
		goto D
	}
	et = n + 2
	l4 = 1
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l4 + 1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+uint32(_consts[130]))))
	if uint32(qh) < 3 {
		et = et + 1
		l4 = B
		goto i2
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+uint32(_consts[131]))))
	if qi&70 != 0 {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rQ = int64(*(*uint8)(unsafe.Add(a, uint32(qj)+uint32(_consts[122]))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	rR = int64(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[122]))))
	rS = base.I64_rem_s(rQ*3^rR<<2^B, int64(127))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rS))+uint32(_consts[132]))))
	if ji != 0 {
		goto i4
	}
be:
	u = B
	goto m
iq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jc == 0 {
		goto i5
	}
	jd = jc
	S = 1
	ap = ci
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = jd & 255
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[131]))))
	if qc&70 != 0 {
		goto i7
	}
	if base.B2i32(er != 40)|base.B2i32(ap <= 0) == 0 {
		goto i8
	}
	if er != 58 {
		cl = S
		gh = ap
		goto bf
	}
	lY = S + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(lY)))))
	if qe != 58 {
		cl = S
		gh = ap
		goto bf
	}
	lZ = lY
	gf = ap
i9:
	gg = lZ + 1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gg)))))
	if jf != 0 {
		jd = jf
		S = gg
		ap = gf
		goto i6
	}
	cl = gg
	gh = gf
bf:
	if gh != 0 {
		ar = cl
		goto Q
	}
	l3 = cl
ja:
	co = l3
	goto ab
ir:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	eq = n + 1
	lV = ci
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = lV + 1
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if 246 <= uint32((qb-58)&255) {
		eq = eq + 1
		lV = lW
		goto jb
	}
	ar = lW
	goto Q
jc:
	ep = n + 1
	gd = 1
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if jb == 0 {
		co = gd
		goto ab
	}
	lU = gd + 1
	if jb != 93 {
		ep = ep + 1
		gd = lU
		goto jd
	}
	gn = lU
	goto ar
bc:
	i9 = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = i9
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ja != 48 {
		goto as
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p7|32 != 120 {
		goto as
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(p8)+uint32(_consts[131]))))
	if p9&8 == 0 {
		goto as
	}
	en = n + 3
	gc = 3
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[131]))))
	if qa&8 == 0 {
		goto jf
	}
jg:
	en = en + 1
	gc = gc + 1
	goto je
iL:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((p6-58)&255) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto f
jh:
	i7 = i1
	ga = 1
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i7 == aZ {
		goto jj
	}
	lT = ga
jk:
	gb = lT + 1
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gb)))))
	if i8 != 0 {
		i7 = i8
		ga = gb
		goto ji
	}
	co = gb
	goto ab
iK:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto f
iJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto f
iI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto f
iv:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p4 != 124 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	goto r
iA:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p3 != 61 {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto r
iy:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch p2 - 61 {
	case 0:
		goto jn
	case 1:
		goto jo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto f
ix:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch p1 - 60 {
	case 0:
		goto jp
	case 1:
		goto jq
	case 2:
		goto jr
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto f
iz:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p0 == 61 {
		goto js
	}
	lS = 1
jt:
	u = lS
	goto m
iH:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto f
iB:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pY != 42 {
		goto bd
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if i4 == 0 {
		goto bd
	}
	bE = n + 3
	i5 = i4
	cj = 3
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i5 == 42 {
		goto jv
	}
jw:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if i6 == 0 {
		lR = cj
		goto bg
	}
	bE = bE + 1
	i5 = i6
	cj = cj + 1
	goto ju
iG:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto f
iF:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto f
iE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto f
iD:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto f
iC:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto f
iw:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	i3 = pV - 45
	if i3 != 0 {
		goto jx
	}
	em = n + 2
	f9 = 2
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	switch pW {
	case 0, 10:
		goto jz
	default:
	}
	em = em + 1
	f9 = f9 + 1
	goto jy
is:
	el = n + 1
	lO = ci
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = lO + 1
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	i2 = 1
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(pT)+uint32(_consts[131]))))
	if pU&i2 != 0 {
		el = el + i2
		lO = lP
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	as = lP
	goto E
it:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if i1 != 0 {
		goto jh
	}
	co = 1
	goto ab
iu:
	if aZ != 93 {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = 1
	goto m
jB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto f
jC:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if pX == 62 {
		goto jD
	}
	lQ = 2
jE:
	u = lQ
	goto m
jx:
	if i3 == 17 {
		goto jC
	}
	goto jB
jz:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	as = f9
	goto E
jD:
	lQ = 3
	goto jE
bg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	as = lR
	goto E
jF:
	lR = cj + 1
	goto bg
jv:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if pZ == 47 {
		goto jF
	}
	goto jw
js:
	lS = 2
	goto jt
jp:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	goto r
jr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto r
jq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	goto r
jo:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	goto r
jn:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	goto r
jm:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto f
jl:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto f
jG:
	if aZ == 39 {
		goto jH
	}
	gn = ck
	goto ar
jj:
	ck = ga + 1
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ck)))))
	if p5 != aZ {
		goto jG
	}
	lT = ck
	goto jk
jH:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	as = ck
	goto E
jf:
	if eo != 95 {
		a4 = eo
		U = gc
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto jg
i5:
	l3 = 1
	goto ja
i7:
	lZ = S
	gf = ap + 1
	goto i9
i8:
	es = n + base.I32_wrap_i64(S) + 1
	ge = S + 1
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if bF == 0 {
		goto jJ
	}
	lX = ge + 1
	if bF != 41 {
		goto jK
	}
jL:
	if bF == 41 {
		ar = lX
		goto Q
	}
jJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = ge
	goto m
jK:
	je = 1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[131]))))
	if qd&je == 0 {
		es = es + je
		ge = lX
		goto jI
	}
	goto jL
i3:
	T = B + 1
	goto D
bh:
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = qp
	goto be
i4:
	jj = ji
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = jj & 255
	rT = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[134]))))
	if B != rT {
		goto ac
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[135]))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[136]))))
	if jh&223 != qk {
		goto ac
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[137]))))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ql != qm&223 {
		goto ac
	}
	if B < 3 {
		goto bh
	}
	ev = n + 2
	ew = eu + 44641186
	l5 = B - 2
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if qn != qo&223 {
		goto ac
	}
	jk = 1
	l6 = l5 - 1
	if base.B2i32(l6 == 0) == 0 {
		ev = ev + jk
		ew = ew + jk
		l5 = l6
		goto jN
	}
	goto bh
ac:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[138]))))
	if jl != 0 {
		jj = jl
		goto jM
	}
	goto be
iX:
	l8 = 1
	if cm&l8 == 0 {
		l9 = cm
		ma = l8
		goto i1
	}
	goto iY
i0:
	ey = ey + 1
	gi = gi + 1
	goto iZ
bi:
	if a3|32 != 101 {
		a4 = a3
		U = aq
		goto R
	}
	jw = n + ju
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw+1))))
	if uint32((jx-58)&255) <= 245 {
		goto jO
	}
jP:
	if jv == 156 {
		goto jQ
	}
jR:
	eH = base.I32_wrap_i64(aq) + n + 2
	gm = aq + 2
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if uint32((eI-58)&255) <= 245 {
		goto jT
	}
jU:
	eH = eH + 1
	gm = gm + 1
	goto jS
bj:
	a2 = jr
	eC = a1
	eE = 154
	gk = cn
	eB = a2
	js = eC
	eD = eE
	gj = gk
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		goto jV
	}
	eF = base.I32_wrap_i64(gj)
	md = gj
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = eF + 1
	gl = md + 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+(n+1)))))
	if 245 < uint32((eG-58)&255) {
		eF = jt
		md = gl
		goto jW
	}
	if eG != 95 {
		ju = jt
		a3 = eG
		jv = js
		aq = gl
		goto bi
	}
	a2 = 0
	eE = 183
	gk = gl
	eB = a2
	eD = eE
	gj = gk
	goto bk
jX:
	jr = 1
	goto bj
iT:
	if a0 == 95 {
		jp = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = jp
		jq = jp
		goto iU
	}
	if a0 != 46 {
		ju = bH
		a3 = a0
		jv = a1
		aq = cn
		goto bi
	}
	if a1 != 156 {
		goto jX
	}
	jr = 0
	goto bj
jV:
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	a2 = 1
	eC = eD
	eB = a2
	js = eC
	goto bk
jO:
	switch jx - 43 {
	case 0, 2:
	default:
		a4 = a3
		U = aq
		goto R
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(jw+2))))
	if uint32((qx-58)&255) < 246 {
		a4 = a3
		U = aq
		goto R
	}
	goto jP
jQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto jR
jT:
	if eI == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto jU
	}
	a4 = eI
	U = gm
	goto R
aq:
	jz = ek + base.I32_wrap_i64(u)
	if 0 < bI {
		ek = jz
		bD = bI
		goto in
	}
	goto iQ
iP:
	jy = 22
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = jy
	eL = jy
	bI = bD - 1
	goto aq
iO:
	eL = 22
	bI = bD + 1
	goto aq
s:
	v = 2
	goto l
F:
	v = aw
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	aw = gD
	goto F
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	aw = cv
	goto F
S:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[131]))))
	if rn&70 == 0 {
		av = X
		goto M
	}
	fa = base.I32_wrap_i64(X) + o + 1
	mD = X
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	mE = mD + 1
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro)+uint32(_consts[131]))))
	if rp&70 != 0 {
		fa = fa + 1
		mD = mE
		goto jY
	}
	av = mE
	goto M
au:
	bO = jC
	a7 = jM
	a8 = jL
	cu = cp
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a7-58)&255) <= 245 {
		goto j0
	}
	j2 = a8
j1:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(bO+(o+1)))))
	bO = bO + 1
	a7 = rl
	a8 = j2
	cu = cu + 1
	goto jZ
z:
	e1 = o + base.I32_wrap_i64(W)
	mA = W - 1
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = mA + 1
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(rj)+uint32(_consts[131]))))
	if rk&70 != 0 {
		e1 = e1 + 1
		mA = mB
		goto j2
	}
	gD = mB
	goto at
bl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto e
eW:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	v = 0
	goto l
eX:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if rh != 187 {
		W = bh
		goto z
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ri != 191 {
		W = bh
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	v = 3
	goto l
ey:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if rf != 39 {
		W = bh
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	jY = o + 1
	mw = 1
j3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = mw + 1
	eY = jY + 1
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+uint32(_consts[131]))))
	if rg&8 != 0 {
		jY = eY
		mw = ct
		goto j3
	}
	if jZ == 39 {
		goto j4
	}
j5:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	eZ = eY
	gy = ct
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	j0 = 0
	if base.B2i32(e0 == j0)|base.B2i32(e0 == 39) == j0 {
		goto j7
	}
	my = gy
	mz = base.I64_extend_i32_u(base.B2i32(e0 != 0))
j8:
	v = mz + my
	goto l
ez:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q4)+uint32(_consts[130]))))
	if 2 < uint32(q5) {
		W = bh
		goto z
	}
	eU = o + 2
	mt = 1
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = mt + 1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[130]))))
	if uint32(q6) < 3 {
		eU = eU + 1
		mt = C
		goto j9
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[131]))))
	if q7&70 != 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(C)-1))))
	rU = int64(*(*uint8)(unsafe.Add(a, uint32(q8)+uint32(_consts[122]))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	rV = int64(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[122]))))
	rW = base.I64_rem_s(rU*3^rV<<2^C, int64(127))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rW))+uint32(_consts[132]))))
	if jU != 0 {
		goto kb
	}
bm:
	v = C
	goto l
eA:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jO == 0 {
		goto kc
	}
	jP = jO
	V = 1
	at = cp
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = jP & 255
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[131]))))
	if q1&70 != 0 {
		goto ke
	}
	if base.B2i32(eS != 40)|base.B2i32(at <= 0) == 0 {
		goto kf
	}
	if eS != 58 {
		cs = V
		gx = at
		goto bn
	}
	mq = V + 1
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(mq)))))
	if q3 != 58 {
		cs = V
		gx = at
		goto bn
	}
	mr = mq
	gv = at
kg:
	gw = mr + 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(gw)))))
	if jR != 0 {
		jP = jR
		V = gw
		at = gv
		goto kd
	}
	cs = gw
	gx = gv
bn:
	if gx != 0 {
		av = cs
		goto M
	}
	ms = cs
kh:
	cv = ms
	goto ad
eB:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	eR = o + 1
	mn = cp
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = mn + 1
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if 246 <= uint32((q0-58)&255) {
		eR = eR + 1
		mn = mo
		goto ki
	}
	av = mo
	goto M
kj:
	eQ = o + 1
	gt = 1
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if jN == 0 {
		cv = gt
		goto ad
	}
	mm = gt + 1
	if jN != 93 {
		eQ = eQ + 1
		gt = mm
		goto kk
	}
	gD = mm
	goto at
aM:
	jL = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = jL
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if jM != 48 {
		goto au
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qW|32 != 120 {
		goto au
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[131]))))
	if qY&8 == 0 {
		goto au
	}
	eO = o + 3
	gs = 3
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[131]))))
	if qZ&8 == 0 {
		goto km
	}
kn:
	eO = eO + 1
	gs = gs + 1
	goto kl
eV:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((qV-58)&255) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto e
ko:
	jJ = jD
	gq = 1
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jJ == a6 {
		goto kq
	}
	ml = gq
kr:
	gr = ml + 1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(gr)))))
	if jK != 0 {
		jJ = jK
		gq = gr
		goto kp
	}
	cv = gr
	goto ad
eU:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto e
eT:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto e
eS:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto e
eF:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qT != 124 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	goto s
eK:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qS != 61 {
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto s
eI:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch qR - 61 {
	case 0:
		goto ku
	case 1:
		goto kv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto e
eH:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch qQ - 60 {
	case 0:
		goto kw
	case 1:
		goto kx
	case 2:
		goto ky
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto e
eJ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qP == 61 {
		goto kz
	}
	mk = 1
kA:
	v = mk
	goto l
eR:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto e
eL:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qN != 42 {
		goto bl
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if jG == 0 {
		goto bl
	}
	bL = o + 3
	jH = jG
	cq = 3
kB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jH == 42 {
		goto kC
	}
kD:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if jI == 0 {
		mj = cq
		goto bo
	}
	bL = bL + 1
	jH = jI
	cq = cq + 1
	goto kB
eQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto e
eP:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto e
eO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto e
eN:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto e
eM:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto e
eG:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	jF = qK - 45
	if jF != 0 {
		goto kE
	}
	eN = o + 2
	gp = 2
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	switch qL {
	case 0, 10:
		goto kG
	default:
	}
	eN = eN + 1
	gp = gp + 1
	goto kF
eC:
	eM = o + 1
	mg = cp
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = mg + 1
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	jE = 1
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[131]))))
	if qJ&jE != 0 {
		eM = eM + jE
		mg = mh
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	aw = mh
	goto F
eD:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jD != 0 {
		goto ko
	}
	cv = 1
	goto ad
eE:
	if a6 != 93 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	v = 1
	goto l
kI:
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto e
kJ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if qM == 62 {
		goto kK
	}
	mi = 2
kL:
	v = mi
	goto l
kE:
	if jF == 17 {
		goto kJ
	}
	goto kI
kG:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	aw = gp
	goto F
kK:
	mi = 3
	goto kL
bo:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	aw = mj
	goto F
kM:
	mj = cq + 1
	goto bo
kC:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if qO == 47 {
		goto kM
	}
	goto kD
kz:
	mk = 2
	goto kA
kw:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	goto s
ky:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto s
kx:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	goto s
kv:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	goto s
ku:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	goto s
kt:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto e
ks:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto e
kN:
	if a6 == 39 {
		goto kO
	}
	gD = cr
	goto at
kq:
	cr = gq + 1
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(cr)))))
	if qU != a6 {
		goto kN
	}
	ml = cr
	goto kr
kO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	aw = cr
	goto F
km:
	if eP != 95 {
		bb = eP
		X = gs
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto kn
kc:
	ms = 1
	goto kh
ke:
	mr = V
	gv = at + 1
	goto kg
kf:
	eT = o + base.I32_wrap_i64(V) + 1
	gu = V + 1
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if bM == 0 {
		goto kQ
	}
	mp = gu + 1
	if bM != 41 {
		goto kR
	}
kS:
	if bM == 41 {
		av = mp
		goto M
	}
kQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	v = gu
	goto l
kR:
	jQ = 1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[131]))))
	if q2&jQ == 0 {
		eT = eT + jQ
		gu = mp
		goto kP
	}
	goto kS
ka:
	W = C + 1
	goto z
bp:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = re
	goto bm
kb:
	jV = jU
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = jV & 255
	rX = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[134]))))
	if C != rX {
		goto ae
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[135]))))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[136]))))
	if jT&223 != q9 {
		goto ae
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[137]))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if ra != rb&223 {
		goto ae
	}
	if C < 3 {
		goto bp
	}
	eW = o + 2
	eX = eV + 44641186
	mu = C - 2
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if rc != rd&223 {
		goto ae
	}
	jW = 1
	mv = mu - 1
	if base.B2i32(mv == 0) == 0 {
		eW = eW + jW
		eX = eX + jW
		mu = mv
		goto kU
	}
	goto bp
ae:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[138]))))
	if jX != 0 {
		jV = jX
		goto kT
	}
	goto bm
j4:
	mx = 1
	if ct&mx == 0 {
		my = ct
		mz = mx
		goto j8
	}
	goto j5
j7:
	eZ = eZ + 1
	gy = gy + 1
	goto j6
bq:
	if ba|32 != 101 {
		bb = ba
		X = au
		goto S
	}
	j8 = o + j6
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8+1))))
	if uint32((j9-58)&255) <= 245 {
		goto kV
	}
kW:
	if j7 == 156 {
		goto kX
	}
kY:
	e8 = base.I32_wrap_i64(au) + o + 2
	gC = au + 2
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if uint32((e9-58)&255) <= 245 {
		goto k0
	}
k1:
	e8 = e8 + 1
	gC = gC + 1
	goto kZ
br:
	a9 = j3
	e3 = a8
	e5 = 154
	gA = cu
	e2 = a9
	j4 = e3
	e4 = e5
	gz = gA
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 == 0 {
		goto k2
	}
	e6 = base.I32_wrap_i64(gz)
	mC = gz
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = e6 + 1
	gB = mC + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+(o+1)))))
	if 245 < uint32((e7-58)&255) {
		e6 = j5
		mC = gB
		goto k3
	}
	if e7 != 95 {
		j6 = j5
		ba = e7
		j7 = j4
		au = gB
		goto bq
	}
	a9 = 0
	e5 = 183
	gA = gB
	e2 = a9
	e4 = e5
	gz = gA
	goto bs
k4:
	j3 = 1
	goto br
j0:
	if a7 == 95 {
		j1 = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = j1
		j2 = j1
		goto j1
	}
	if a7 != 46 {
		j6 = bO
		ba = a7
		j7 = a8
		au = cu
		goto bq
	}
	if a8 != 156 {
		goto k4
	}
	j3 = 0
	goto br
k2:
	*(*int32)(unsafe.Add(a, uint32(h))) = e4
	a9 = 1
	e3 = e4
	e2 = a9
	j4 = e3
	goto bs
kV:
	switch j9 - 43 {
	case 0, 2:
	default:
		bb = ba
		X = au
		goto S
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(j8+2))))
	if uint32((rm-58)&255) < 246 {
		bb = ba
		X = au
		goto S
	}
	goto kW
kX:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto kY
k0:
	if e9 == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto k1
	}
	bb = e9
	X = gC
	goto S
eY:
	m.StepsLeft = b - 1
	Fn21376(m, bP, 8966688, 1)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto h
	}
	goto aN
	goto aN
}
func Fn22388(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, u, v, W, X, Y, Z, c, aa, ab, ac, ad, w, ae int32
	var x, af, y, z, A, ag, k, ah, ai, B, aj, C, ak, al, am, g int32
	var D, an, l, i, p, ao, E, ap, F, aq, G, ar, as, n, at, au int32
	var e, av, aw, ax, q, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var H, I, aJ, J, aK, aL, aM, aN, aO, aP, r, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, t, a1, a2, a3 int32
	var a4, K, a5, a6, L, a7, N, a8, f, h, O, P, j, o, Q, a9 int64
	var s, R, S, ba, bb, T int64
	_, _, _, _ = aC, aE, aU, aW
	U = m.G0
	d = U - 128
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(v)+16)))
	if 0 <= W {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = Z
k:
	if c != 0 {
		goto l
	}
	if u&16 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn21481(m, l0, 8389129, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = 74
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	a3 = a2 | 2048
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(a3)
e:
	m.G0 = d + 128
	m.StepsLeft = b
	return
f:
	if u&16 != 0 {
		goto n
	}
	H = base.I32_wrap_i64(R)
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn21481(m, l0, I, H, 1, -1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aN != 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb - 1
b:
	if e == c {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aO != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = aP - 8
	T = *(*int64)(unsafe.Add(a, uint32(r)))
	if 2 <= uint64(T) {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[110]))
	if aQ != 0 {
		goto q
	}
r:
	aY = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 26
	goto d
h:
	an = 123
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	N = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if 2 <= uint64(a8) {
		goto s
	}
	s = N
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(at+base.I32_wrap_i64(s)))) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = s
	e = g
	R = s
	goto f
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7 - 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = d
	D = am
	goto h
j:
	m.StepsLeft = b - 1
	X = Fn21498(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		c = X
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(a4) <= uint64(K+2) {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = 125
	*(*uint16)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(K)))) = uint16(ac)
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 + 2
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ad != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	L = a6 - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af == 123 {
		e = c
		R = L
		goto f
	}
	if l1 != 0 {
		g = c
		D = x
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	y = d + 26
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ag + z
	if uint32(k) <= 99 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn21823(m, d, A, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ai == 0 {
		goto i
	}
	B = 0
	m.StepsLeft = b - 1
	Fn21852(m, d, B, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
u:
	m.StepsLeft = b - 1
	Fn21823(m, c, 8389348, 2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	w = 0
	m.StepsLeft = b - 1
	Fn21852(m, c, w, w)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
x:
	if k != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(k)
	goto i
y:
	base.MemoryCopy(m, y, A, k)
	goto z
m:
	C = 0
	m.StepsLeft = b - 1
	Fn21481(m, l0, 44664304, 1, C, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
s:
	l = 0
	f = N
	h = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(h)))))
	if p != 92 {
		goto B
	}
	E = base.I32_wrap_i64(f)
	ap = 92
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(ap)
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = h + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_wrap_i64(O)))))
	*(*uint8)(unsafe.Add(a, uint32(F+E+1))) = uint8(aq)
	n = l
	j = f + 2
	o = O
c:
	Q = o + 1
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if uint64(Q) < uint64(a9) {
		l = n
		f = j
		h = Q
		goto A
	}
	s = j
	goto t
C:
	if base.B2i32(p != 64)|l == 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(f)))) = uint8(p)
	n = l
	j = f + 1
	o = h
	goto c
B:
	if p != 34 {
		goto C
	}
	ao = 34
	*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(f)))) = uint8(ao)
	n = base.B2i32(l == 0)
	j = f + 1
	o = h
	goto c
D:
	G = 0
	P = h + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(P)))))
	if ar != 44 {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(f)-1))))
		n = G
		j = f - base.I64_extend_i32_u(base.B2i32(as == 44))
		o = h
		goto c
	}
	n = G
	j = f
	o = P
	goto c
n:
	m.StepsLeft = b - 1
	Fn21855(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l1 != 0 {
		goto E
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aI != 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba - 1
	goto b
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = ax - 8
	S = *(*int64)(unsafe.Add(a, uint32(q)))
	if 2 <= uint64(S) {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	if ay != 0 {
		goto G
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(q))) = S - 1
	goto b
G:
	az = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 46129364
	aD = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aD - aA
	aE = 46129400
	aF = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = aF - 1
	goto H
o:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aJ != 0 {
		goto I
	}
	J = 14117
J:
	m.StepsLeft = b - 1
	Fn21481(m, l0, I, H, 1, J)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(aL)
	goto b
I:
	J = -1
	goto J
p:
	*(*int64)(unsafe.Add(a, uint32(r))) = T - 1
	goto g
q:
	aR = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 46129364
	aV = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aV - aS
	aW = 46129400
	aX = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = aX - 1
	goto r
}
func Fn22615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, as, c, at, Q, h, au, av, aw, k, R, ax, ay, az, S, aA int32
	var aB, aC, aD, j, d, aE, l, aF, aG, aH, aI, aJ, T, U, n, o int32
	var p, q, aK, aL, V, W, r, aM, aN, X, aO, Y, f, aP, s, aQ int32
	var aR, aS, aT, aU, aV, Z, e, g, aW, aX, aa, ab, ac, aY, aZ, a0 int32
	var a1, a2, t, a3, ad, u, v, w, a4, ae, a5, af, a6, x, y, z int32
	var ag, ah, ai, A, aj, B, a7, a8, ak, C, D, E, a9, al, ba, am int32
	var bb, F, G, H, an, ao, ap, I, aq, J, bc, K, L, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, ar, bm, bn, bo, bp, bq, br, bs, N, bt int32
	var bu, bv, bw, bx, O, by, i int32
	_, _ = be, bk
	P = 0
	as = m.G0
	c = as - 128
	m.G0 = c
	m.StepsLeft = b - 1
	at = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = 2
	m.StepsLeft = b - 1
	h = Fn22662(m, l1, at, P, Q, Q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	m.StepsLeft = b - 1
	R = Fn22473(m, h+16, aw, k, k, k)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	S = az - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if aB != 1 {
		goto h
	}
	if R != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 37, 8772098, c+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	i = 0
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 16, 8424106, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = P
	goto b
e:
	m.StepsLeft = b - 1
	Fn859(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = O
	goto b
j:
	N = 0
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 27, 8390606, N)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+106)))
	if bu&32 == 0 {
		O = N
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn4982(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = N
	goto e
f:
	m.StepsLeft = b - 1
	Fn859(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	i = 1
	goto b
h:
	j = 0
	m.StepsLeft = b - 1
	d = Fn22619(m, l0, l3, l1, 8416217, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if d == 0 {
		i = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aG != 0 {
		goto s
	}
k:
	m.StepsLeft = b - 1
	Fn859(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 61, 9003437, c+32)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = j
	goto b
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+236)))
	if aC&128 != 0 {
		goto h
	}
	goto r
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ == 4 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn859(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 44, 9003258, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = j
	goto b
v:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = 0
	m.StepsLeft = b - 1
	f = Fn22473(m, X+16, aO, Y, Y, c+124)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Z = 1
	e = aV - Z
	m.StepsLeft = b - 1
	g = Fn22476(m, f, s+17, e, 2, c+124, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+106)))
	if t&4 != 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = a3 * 24
	v = ad
	w = ad + 20
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+96))
	C = a8 * 24
	D = ak
	E = ak + 20
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto l
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a9 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(ba) < uint32(e) {
		goto c
	}
	am = al + 16
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = 0
	if e == F {
		J = F
		goto m
	}
	G = am
	H = bb + 17
	an = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao == ap {
		goto C
	}
	J = ao - ap
m:
	if J != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+am))))
	if bc != 47 {
		goto c
	}
	goto j
t:
	T = l + 16
	U = 8553036
	if T == U {
		goto D
	}
	n = T
	o = U
	p = 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto F
	}
	q = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[140]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[140]))))
	if V == W {
		n = n + q
		o = o + q
		p = p - q
		goto E
	}
	r = V - W
n:
	if r == 0 {
		goto v
	}
	goto u
D:
	r = 0
	goto n
F:
	r = 0
	goto n
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s + 17
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 27, 8520045, c+48)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4982(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = j
	goto e
x:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = aX + 17
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ac != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 16, 8423931, c - -64)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn859(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 27, 8523567, c+80)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4982(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
l:
	if t&32 != 0 {
		goto I
	}
	bj = t | 6
	*(*uint16)(unsafe.Add(a, uint32(g)+106)) = uint16(bj)
	m.StepsLeft = b - 1
	bk = Fn22645(m, f, c+124)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ar == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bm
	m.StepsLeft = b - 1
	Fn3110(m, l0, l3, l2, 27, 8523685, c+96)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn859(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4982(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto i
d:
	L = 24
	u = u - L
	v = v + L
	w = w + L
	goto y
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a4 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(a5) < uint32(e) {
		goto d
	}
	af = ae + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = 0
	if e == x {
		B = x
		goto o
	}
	y = af
	z = a6 + 17
	ag = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ah == ai {
		goto K
	}
	B = ah - ai
o:
	if B != 0 {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+af))))
	if a7 != 47 {
		goto d
	}
	goto j
K:
	A = 1
	aj = ag - A
	if aj != 0 {
		y = y + A
		z = z + A
		ag = aj
		goto J
	}
	B = x
	goto o
c:
	K = 24
	C = C - K
	D = D + K
	E = E + K
	goto A
C:
	I = 1
	aq = an - I
	if aq != 0 {
		G = G + I
		H = H + I
		an = aq
		goto B
	}
	J = F
	goto m
I:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	be = Fn4612(m, f+80, bd+17, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn4982(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn22903(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, t, k, A, ag, ah, B, ai, C, aj, ak, D, al, am, an int32
	var ao, ap, aq, E, g, ar, as, F, at, G, au, av, h, aw, ax, H int32
	var ay, I, az, aA, o, aB, d, aC, e, aD, aE, aF, aG, aH, f, aI int32
	var aJ, J, aK, K, aL, aM, L, aN, aO, aP, N, aQ, i, aR, aS, u int32
	var aT, aU, O, aV, p, aW, l, aX, P, aY, aZ, a0, v, a1, a2, Q int32
	var a3, w, a4, x, q, R, n, a5, S, T, y, z, U, V, a6, a7 int32
	var W, r, X, s, Y, j, a8, a9, Z, ba, aa, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, ab, ac, ad, ae, bl int32
	var bm, bn, bo int64
	_, _, _ = aG, bd, bj
	af = m.G0
	c = af - 80
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if k == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if aj&16 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	m.StepsLeft = b - 1
	al = Fn723(m, ak, 8389946, c - -64)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	h = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8757657, c+48)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto d
	}
	if H&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, _consts[33]))
	if aA != 0 {
		goto b
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(t-12)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aC = m.G0
	e = aC - 32
	m.G0 = e
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if aD&16 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn733(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto j
	}
c:
	m.G0 = e + 32
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
p:
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	if A != 0 {
		goto s
	}
t:
	B = 0
	m.StepsLeft = b - 1
	Fn4521(m, B, 8459948, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[141]))
	if ag == ah {
		goto b
	}
	goto t
a:
	m.StepsLeft = b
	return
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != 2 {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 != 8 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = t - 12
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if q == n {
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if a5&1 != 0 {
		goto w
	}
	W = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(r == n)
	if r == n {
		s = X
		goto e
	}
	if r != 0 {
		W = r
		goto x
	}
	s = X
e:
	Y = s
y:
	if Y != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	j = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8758674, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z&64 != 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = ba - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto f
	}
	if Z&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4982(m, j)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	if bc != 0 {
		goto b
	}
k:
	bd = 46101812
	be = *(*int32)(unsafe.Add(a, _consts[142]))
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[142])) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, bg, l0 - -64, k+8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = be
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	m.StepsLeft = b - 1
	ao = Fn728(m, an, 8389571, c+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if base.B2i32(E == 1)|base.B2i32(E == 8) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8757708, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&64 != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto g
	}
	if F&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	if av == 0 {
		goto i
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
r:
	m.StepsLeft = b - 1
	Fn23726(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
j:
	aG = 46101812
	aH = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = o
	m.StepsLeft = b - 1
	f = Fn4482(m, o, aB, 1, e+12)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = aH
	if f == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aJ != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if aL&33554431 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	L = e + 16
	m.StepsLeft = b - 1
	aN = Fn3288(m, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		i = L
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aP == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ - 1
	goto c
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
	goto C
l:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aR == 0 {
		v = f
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aS == 10 {
		goto E
	}
	p = f
F:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bn
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	P = aX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aZ&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4681(m, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
D:
	i = d
	goto l
n:
	goto c
m:
	bo = *(*int64)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(v))) = bo
	goto n
E:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aT != 0 {
		goto H
	}
	O = u + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aV == 0 {
		v = O
		goto m
	}
	p = O
	goto F
H:
	m.StepsLeft = b - 1
	Fn3325(m, f, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	Fn4697(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn691(m, ab, ae, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
u:
	Q = 2
	m.StepsLeft = b - 1
	Fn690(m, Q, Q)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	w = 0
	ab = 1
	ac = w
	ad = w
	ae = w
	goto o
v:
	ab = 9
	ac = 18
	ad = l0 + 48
	ae = 1
	goto o
w:
	S = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if S == 0 {
		goto I
	}
	T = S + 1
	y = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = T - 1
	U = 0
	V = base.B2i32(z != U)
	if z == U {
		s = V
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+y)))
	if a7 != n {
		T = z
		y = y + 4
		goto J
	}
	s = V
	goto e
I:
	Y = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn23726(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn23234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, j, D, E, F, k, h, G, l, n, H, I, o, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, p, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, r, aQ, s, d, aR, t int32
	var u, aS, v, aT, f, aU, i, aV, aW, aX, aY, aZ, w, a0, a1, x int32
	var a2, e, a3, y, z, a4, A, a5, g, a6, B, a7, a8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, J, L, O, Q, S, U, W, Y, aa, ac, ae, ag, ai, ak, am
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ao, aq, as, au, aw, ay, aA, aC, aE, aG, aI, aK, aV
	C = m.G0
	c = C - 336
	m.G0 = c
	j = c + 4
	base.MemoryFill(m, j, int32(0), int32(332))
	D = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 8541926, 9, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	m.StepsLeft = b - 1
	h = Fn781(m, j, k, 536879136)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 15097
	l = 46131140
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = l
	base.MemoryCopy(m, l, int32(10686980), int32(104))
	*(*int32)(unsafe.Add(a, _consts[145])) = 15098
	*(*int32)(unsafe.Add(a, _consts[146])) = 15099
	*(*int32)(unsafe.Add(a, _consts[147])) = 280
	*(*int32)(unsafe.Add(a, _consts[148])) = 15100
	*(*int32)(unsafe.Add(a, _consts[149])) = 130
	n = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = n
	m.StepsLeft = b - 1
	H = Fn417(m, 8875654, 14, n, 1, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = b - 1
	J = Fn417(m, 8810427, 19, o, o, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn417(m, 8814506, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn417(m, 8831727, 21, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn417(m, 8853536, 23, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn417(m, 8853579, 24, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn417(m, 8846333, 22, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn417(m, 8866521, 22, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn417(m, 8873071, 29, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn417(m, 8820280, 32, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn417(m, 8870841, 26, 10, 1, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn417(m, 8810113, 26, 11, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn417(m, 8870908, 30, 12, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn417(m, 8810140, 22, 13, 1, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn417(m, 8870939, 22, 14, 1, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	am = Fn417(m, 8870813, 27, 15, 1, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn417(m, 8870868, 39, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn417(m, 8863041, 26, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn417(m, 8869172, 26, 18, 1, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn417(m, 8869143, 28, 19, 1, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn417(m, 8851069, 32, 20, 1, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn417(m, 8869001, 34, 21, 1, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 1
	m.StepsLeft = b - 1
	aA = Fn417(m, 8869268, 23, p, p, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn417(m, 8869116, 26, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn417(m, 8818524, 24, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn417(m, 8873360, 21, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn417(m, 8878514, 21, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn419(m, 8857205, 12, 8614181, 1, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	aN = Fn4552(m, aM, 8458797, 14)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, _consts[152]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+336))
	r = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	s = 0
	m.StepsLeft = b - 1
	d = Fn266(m, q+32, aP, r, base.B2i32(aQ != r), s, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+372))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aS&64 != 0 {
		goto b
	}
	v = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	aT = *(*int32)(unsafe.Add(a, uint32(t)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aT
	m.StepsLeft = b - 1
	f = Fn4980(m, 88)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	base.MemoryCopy(m, f+16, int32(8487080), int32(65))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	aV = 46099652
	aW = *(*int32)(unsafe.Add(a, _consts[152]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	aZ = Fn4552(m, aY, 8711209, 15)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, _consts[152]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+336))
	x = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	e = Fn266(m, w+32, a1, x, base.B2i32(a2 != x), i, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[152]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+376))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a4&64 != 0 {
		goto d
	}
	A = 262
e:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	m.StepsLeft = b - 1
	g = Fn4980(m, 56)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 141733920768
		*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
		base.MemoryCopy(m, g+16, int32(8957881), int32(33))
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = g
		*(*int32)(unsafe.Add(a, _consts[153])) = 15101
		*(*int32)(unsafe.Add(a, _consts[154])) = 15102
		*(*int32)(unsafe.Add(a, _consts[155])) = 15103
		a7 = *(*int32)(unsafe.Add(a, _consts[152]))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)+112))
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = a8
		m.G0 = c + 336
		m.StepsLeft = b
		return B
	}
a:
	m.StepsLeft = b
	return 0
b:
	v = 6
	goto c
d:
	A = 6
	goto e
}
func Fn23609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, q, r, am, C, ba, D, an, E, F, bb, ao, bc, ap, h, s int32
	var aq, i, t, ar, G, bd, H, as, I, J, be, at, bf, au, j, u int32
	var av, aw, ax, v, w, ay, K, bg, L, az, N, O, bh, aA, bi, aB int32
	var k, x, aC, l, g, c, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, y, Q int32
	var n, aZ, bj, o, bk, e, R, a0, S, T, U, z, a1, V, W, X int32
	var a2, Y, Z, aa, A, a3, ab, ac, ad, bl, a4, p, ae, a5, af, ag int32
	var ah, B, a6, ai, aj, a7, f, a8, bm, bn, bo, a9, ak int32
	var bp int64
	_ = bn
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al != 0 {
		l = l1
		g = al
		goto e
	}
	q = 8859023
	r = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn23705(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == am {
		goto m
	}
	C = am - q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[156]))))
	if ba != 0 {
		h = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[157]))
	if D == 0 {
		h = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an == 0 {
		h = r
		goto b
	}
	E = an
	F = D + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bb = Fn23715(m, q, E, C)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap != 0 {
		E = ap
		F = F + 4
		goto n
	}
	h = r
b:
	s = h
q:
	if s != 0 {
		goto r
	}
s:
	i = l0*12 + 44856656
	t = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn23705(m, i, 61)
	a = m.M
	b = m.StepsLeft
	if i == ar {
		goto t
	}
	G = ar - i
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+G))))
	if bd != 0 {
		j = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[157]))
	if H == 0 {
		j = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as == 0 {
		j = t
		goto c
	}
	I = as
	J = H + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	be = Fn23715(m, i, I, G)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au != 0 {
		I = au
		J = J + 4
		goto u
	}
	j = t
c:
	u = j
x:
	if u != 0 {
		goto y
	}
z:
	aw = 67
	ax = 8918250
	v = 8869574
	w = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn23705(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if v == ay {
		goto A
	}
	K = ay - v
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[158]))))
	if bg != 0 {
		k = w
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[157]))
	if L == 0 {
		k = w
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az == 0 {
		k = w
		goto d
	}
	N = az
	O = L + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bh = Fn23715(m, v, N, K)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB != 0 {
		N = aB
		O = O + 4
		goto B
	}
	k = w
d:
	x = k
E:
	if x == 0 {
		c = ax
		P = aw
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aC == 0 {
		c = ax
		P = aw
		goto g
	}
	l = x
	g = aC
e:
	if g == 47 {
		y = l
		Q = g
		n = 0
		goto F
	}
	c = l
	P = g
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(aD == 0)|base.B2i32(aD == 47) != 0 {
		d = 1
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if base.B2i32(aE == 0)|base.B2i32(aE == 47) != 0 {
		d = 2
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if base.B2i32(aF == 0)|base.B2i32(aF == 47) != 0 {
		d = 3
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if base.B2i32(aG == 0)|base.B2i32(aG == 47) != 0 {
		d = 4
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if base.B2i32(aH == 0)|base.B2i32(aH == 47) != 0 {
		d = 5
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if base.B2i32(aI == 0)|base.B2i32(aI == 47) != 0 {
		d = 6
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if base.B2i32(aJ == 0)|base.B2i32(aJ == 47) != 0 {
		d = 7
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(aK == 0)|base.B2i32(aK == 47) != 0 {
		d = 8
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if base.B2i32(aL == 0)|base.B2i32(aL == 47) != 0 {
		d = 9
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if base.B2i32(aM == 0)|base.B2i32(aM == 47) != 0 {
		d = 10
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if base.B2i32(aN == 0)|base.B2i32(aN == 47) != 0 {
		d = 11
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if base.B2i32(aO == 0)|base.B2i32(aO == 47) != 0 {
		d = 12
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if base.B2i32(aP == 0)|base.B2i32(aP == 47) != 0 {
		d = 13
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if base.B2i32(aQ == 0)|base.B2i32(aQ == 47) != 0 {
		d = 14
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if base.B2i32(aR == 0)|base.B2i32(aR == 47) != 0 {
		d = 15
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if base.B2i32(aS == 0)|base.B2i32(aS == 47) != 0 {
		d = 16
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if base.B2i32(aT == 0)|base.B2i32(aT == 47) != 0 {
		d = 17
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(aU == 0)|base.B2i32(aU == 47) != 0 {
		d = 18
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if base.B2i32(aV == 0)|base.B2i32(aV == 47) != 0 {
		d = 19
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if base.B2i32(aW == 0)|base.B2i32(aW == 47) != 0 {
		d = 20
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if base.B2i32(aX == 0)|base.B2i32(aX == 47) != 0 {
		d = 21
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if base.B2i32(aY == 0)|base.B2i32(aY == 47) != 0 {
		d = 22
		goto a
	}
	d = 23
a:
	y = c
	Q = P
	n = d
F:
	aZ = 8918250
	if Q == 46 {
		o = aZ
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	if bj != 0 {
		o = aZ
		goto h
	}
	if Q != 67 {
		e = y
		goto G
	}
	o = y
h:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bk == 0 {
		ad = o
		goto i
	}
	e = o
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if base.B2i32(R == 0)|base.B2i32(R != a0) != 0 {
		V = R
		W = a0
		goto j
	}
	S = e + 1
	T = 8918251
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if z == 0 {
		V = z
		W = U
		goto j
	}
	a1 = 1
	if z == U {
		S = S + a1
		T = T + a1
		goto H
	}
	V = z
	W = U
j:
	if V-W == 0 {
		ad = e
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if base.B2i32(X == 0)|base.B2i32(X != a2) != 0 {
		ab = X
		ac = a2
		goto k
	}
	Y = e + 1
	Z = 8813965
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if A == 0 {
		ab = A
		ac = aa
		goto k
	}
	a3 = 1
	if A == aa {
		Y = Y + a3
		Z = Z + a3
		goto I
	}
	ab = A
	ac = aa
k:
	if ab-ac != 0 {
		goto J
	}
	ad = e
i:
	if l0 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return 0
m:
	s = 0
	goto q
M:
	h = ao + 1
	goto b
o:
	ao = E + C
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bc == 61 {
		goto M
	}
	goto p
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		l = s
		g = aq
		goto e
	}
	goto s
t:
	u = 0
	goto x
N:
	j = at + 1
	goto c
v:
	at = I + G
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bf == 61 {
		goto N
	}
	goto w
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		l = u
		g = av
		goto e
	}
	goto z
A:
	x = 0
	goto E
O:
	k = aA + 1
	goto d
C:
	aA = N + K
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bi == 61 {
		goto O
	}
	goto D
f:
	m.StepsLeft = b
	return ak
J:
	a4 = *(*int32)(unsafe.Add(a, _consts[161]))
	if a4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	f = Fn23725(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
S:
	if l0|f != 0 {
		goto T
	}
	a9 = 44716788
U:
	ak = a9
	goto f
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bl == 46 {
		ak = 44716788
		goto f
	}
	goto L
P:
	p = a4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if base.B2i32(ae == 0)|base.B2i32(ae != a5) != 0 {
		ai = ae
		aj = a5
		goto l
	}
	af = e + 1
	ag = p + 9
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if B == 0 {
		ai = B
		aj = ah
		goto l
	}
	a6 = 1
	if B == ah {
		af = af + a6
		ag = ag + a6
		goto W
	}
	ai = B
	aj = ah
l:
	if ai-aj == 0 {
		ak = p
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if a7 != 0 {
		p = a7
		goto V
	}
	goto Q
R:
	bp = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	a8 = f + 8
	if n != 0 {
		goto X
	}
Y:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+n))) = uint8(bm)
	bn = 62910252
	bo = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int32)(unsafe.Add(a, _consts[161])) = f
	goto S
X:
	base.MemoryCopy(m, a8, e, n)
	goto Y
T:
	a9 = f
	goto U
}
func Fn23610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, cD, c, cE, cF, cG, cH, cI, cJ, bc, C, bd, D, be, bf, E int32
	var bg, j, ao, bh, ap, bi, bj, bk, aq, ar, bl, as, bm, F, bn, q int32
	var r, G, cK, cL, bo, d, at, bp, H, bq, I, br, bs, J, bt, k int32
	var au, bu, av, bv, bw, bx, aw, ax, by, ay, bz, K, bA, s, t, L int32
	var cM, cN, bB, e, az, bC, N, bD, O, bE, bF, P, bG, l, aA, bH int32
	var aB, bI, bJ, bK, aC, aD, bL, aE, bM, Q, bN, u, v, R, cO, cP int32
	var bO, f, aF, bP, S, bQ, T, bR, bS, U, bT, n, aG, bU, aH, bV int32
	var bW, bX, aI, aJ, bY, aK, bZ, V, b0, w, x, W, cQ, cR, b1, g int32
	var aL, b2, X, b3, Y, b4, b5, Z, b6, o, aM, b7, aN, b8, b9, ca int32
	var aO, aP, cb, aQ, cc, aa, cd, y, z, ab, cS, cT, ce, h, aR, cf int32
	var ac, cg, ad, ch, ci, ae, cj, p, aS, ck, aT, cl, cm, cn, aU, aV int32
	var co, aW, cp, af, cq, A, aX, ag, cU, aY, i, ah, ai, aj, ak, al int32
	var aZ, am, cV, cr, a0, a1, cs, cW, ct, a2, a3, cu, cX, cv, a4, a5 int32
	var cw, cY, cx, a6, a7, cy, cZ, cz, an, a8, c0, cA, cB, a9, c1, ba int32
	var cC, B int32
	var c2, c3, c4 int64
	bb = 0
	cD = m.G0
	c = cD - 32
	m.G0 = c
	if 6 < uint32(l0) {
		B = bb
		goto n
	}
	if l0 == 6 {
		goto A
	}
	if l1 != 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[163])))
	ba = c1
C:
	if ba != 0 {
		goto D
	}
	cC = 8888826
E:
	B = cC
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
a:
	B = 0
	goto n
A:
	if l1 == 0 {
		goto F
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(c))) = c4
	if l1&3 == 0 {
		j = l1
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc == 0 {
		goto G
	}
	if bc != 59 {
		goto H
	}
	r = l1
o:
	G = r - l1
	if G <= 23 {
		goto I
	}
	d = l1
J:
	m.StepsLeft = b - 1
	at = Fn23609(m, 0, c)
	a = m.M
	b = m.StepsLeft
	if at == -1 {
		goto a
	}
	if d&3 == 0 {
		k = d
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp == 0 {
		goto K
	}
	if bp != 59 {
		goto L
	}
	t = d
p:
	L = t - d
	if L <= 23 {
		goto M
	}
	e = d
N:
	m.StepsLeft = b - 1
	az = Fn23609(m, 1, c)
	a = m.M
	b = m.StepsLeft
	if az == -1 {
		goto a
	}
	if e&3 == 0 {
		l = e
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bC == 0 {
		goto O
	}
	if bC != 59 {
		goto P
	}
	v = e
q:
	R = v - e
	if R <= 23 {
		goto Q
	}
	f = e
R:
	m.StepsLeft = b - 1
	aF = Fn23609(m, 2, c)
	a = m.M
	b = m.StepsLeft
	if aF == -1 {
		goto a
	}
	if f&3 == 0 {
		n = f
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bP == 0 {
		goto S
	}
	if bP != 59 {
		goto T
	}
	x = f
r:
	W = x - f
	if W <= 23 {
		goto U
	}
	g = f
V:
	m.StepsLeft = b - 1
	aL = Fn23609(m, 3, c)
	a = m.M
	b = m.StepsLeft
	if aL == -1 {
		goto a
	}
	if g&3 == 0 {
		o = g
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b2 == 0 {
		goto W
	}
	if b2 != 59 {
		goto X
	}
	z = g
s:
	ab = z - g
	if ab <= 23 {
		goto Y
	}
	h = g
Z:
	m.StepsLeft = b - 1
	aR = Fn23609(m, 4, c)
	a = m.M
	b = m.StepsLeft
	if aR == -1 {
		goto a
	}
	if h&3 == 0 {
		p = h
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cf == 0 {
		goto aa
	}
	if cf != 59 {
		goto ab
	}
	aX = h
t:
	ag = aX - h
	if ag <= 23 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	aY = Fn23609(m, 5, c)
	a = m.M
	b = m.StepsLeft
	if aY == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = aY
	*(*int32)(unsafe.Add(a, _consts[168])) = aR
	*(*int32)(unsafe.Add(a, _consts[169])) = aL
	*(*int32)(unsafe.Add(a, _consts[170])) = aF
	*(*int32)(unsafe.Add(a, _consts[171])) = az
	*(*int32)(unsafe.Add(a, _consts[163])) = at
	i = at
	ah = aY
	ai = aR
	aj = az
	ak = aL
	al = aF
ae:
	if i != 0 {
		goto af
	}
	aZ = 8888826
ag:
	m.StepsLeft = b - 1
	am = Fn23713(m, aZ)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto ah
	}
ai:
	cV = 59
	*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[172]))) = uint8(cV)
	cr = am + 62910257
	if aj != 0 {
		goto aj
	}
	a0 = 8888826
ak:
	m.StepsLeft = b - 1
	a1 = Fn23713(m, a0)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto al
	}
am:
	cs = cr + a1
	cW = 59
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(cW)
	ct = cs + 1
	if al != 0 {
		goto an
	}
	a2 = 8888826
ao:
	m.StepsLeft = b - 1
	a3 = Fn23713(m, a2)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto ap
	}
aq:
	cu = ct + a3
	cX = 59
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(cX)
	cv = cu + 1
	if ak != 0 {
		goto ar
	}
	a4 = 8888826
as:
	m.StepsLeft = b - 1
	a5 = Fn23713(m, a4)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto at
	}
au:
	cw = cv + a5
	cY = 59
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(cY)
	cx = cw + 1
	if ai != 0 {
		goto av
	}
	a6 = 8888826
aw:
	m.StepsLeft = b - 1
	a7 = Fn23713(m, a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto ax
	}
ay:
	cy = cx + a7
	cZ = 59
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(cZ)
	cz = cy + 1
	if ah != 0 {
		goto az
	}
	an = 8888826
aA:
	m.StepsLeft = b - 1
	a8 = Fn23713(m, an)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto aB
	}
aC:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+a8))) = uint8(c0)
	if i == aj {
		goto aD
	}
	cA = 1
aE:
	if base.B2i32(i == al)+cA+base.B2i32(i == ak)+base.B2i32(i == ai)+base.B2i32(i == ah) != 6 {
		goto aF
	}
	cB = an
aG:
	B = cB
	goto n
F:
	cE = *(*int32)(unsafe.Add(a, _consts[167]))
	cF = *(*int32)(unsafe.Add(a, _consts[168]))
	cG = *(*int32)(unsafe.Add(a, _consts[169]))
	cH = *(*int32)(unsafe.Add(a, _consts[170]))
	cI = *(*int32)(unsafe.Add(a, _consts[171]))
	cJ = *(*int32)(unsafe.Add(a, _consts[163]))
	i = cJ
	ah = cE
	ai = cF
	aj = cI
	ak = cG
	al = cH
	goto ae
h:
	r = q
	goto o
b:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = -2139062144
	if (16843008-ao|ao)&bh != bh {
		as = j
		goto u
	}
	ap = j
	bi = ao
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bi ^ 993737531
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		as = ap
		goto u
	}
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	bl = -2139062144
	if (16843008-ar|ar)&bl == bl {
		ap = aq
		bi = ar
		goto aH
	}
	as = aq
u:
	bm = as - 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bn == 0 {
		q = F
		goto h
	}
	if bn != 59 {
		bm = F
		goto aI
	}
	q = F
	goto h
H:
	C = l1 + 1
	if C&3 == 0 {
		goto aJ
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(bd == 0)|base.B2i32(bd == 59) != 0 {
		q = C
		goto h
	}
	D = l1 + 2
	if D&3 == 0 {
		goto aK
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(be == 0)|base.B2i32(be == 59) != 0 {
		q = D
		goto h
	}
	bf = 3
	E = l1 + bf
	if E&bf == 0 {
		goto aL
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(bg == 0)|base.B2i32(bg == 59) != 0 {
		q = E
		goto h
	}
	j = l1 + 4
	goto b
G:
	r = l1
	goto o
aJ:
	j = C
	goto b
aK:
	j = D
	goto b
aL:
	j = E
	goto b
I:
	if G != 0 {
		goto aM
	}
aN:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(G+c))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cL != 0 {
		goto aO
	}
	bo = l1
aP:
	d = bo
	goto J
aM:
	base.MemoryCopy(m, c, l1, G)
	goto aN
aO:
	bo = r + 1
	goto aP
i:
	t = s
	goto p
c:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	bu = -2139062144
	if (16843008-au|au)&bu != bu {
		ay = k
		goto v
	}
	av = k
	bv = au
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = bv ^ 993737531
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		ay = av
		goto v
	}
	aw = av + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = -2139062144
	if (16843008-ax|ax)&by == by {
		av = aw
		bv = ax
		goto aQ
	}
	ay = aw
v:
	bz = ay - 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = bz + 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bA == 0 {
		s = K
		goto i
	}
	if bA != 59 {
		bz = K
		goto aR
	}
	s = K
	goto i
L:
	H = d + 1
	if H&3 == 0 {
		goto aS
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(bq == 0)|base.B2i32(bq == 59) != 0 {
		s = H
		goto i
	}
	I = d + 2
	if I&3 == 0 {
		goto aT
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(br == 0)|base.B2i32(br == 59) != 0 {
		s = I
		goto i
	}
	bs = 3
	J = d + bs
	if J&bs == 0 {
		goto aU
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(bt == 0)|base.B2i32(bt == 59) != 0 {
		s = J
		goto i
	}
	k = d + 4
	goto c
K:
	t = d
	goto p
aS:
	k = H
	goto c
aT:
	k = I
	goto c
aU:
	k = J
	goto c
M:
	if L != 0 {
		goto aV
	}
aW:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c+L))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cN != 0 {
		goto aX
	}
	bB = d
aY:
	e = bB
	goto N
aV:
	base.MemoryCopy(m, c, d, L)
	goto aW
aX:
	bB = t + 1
	goto aY
j:
	v = u
	goto q
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	bH = -2139062144
	if (16843008-aA|aA)&bH != bH {
		aE = l
		goto w
	}
	aB = l
	bI = aA
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = bI ^ 993737531
	bK = -2139062144
	if (16843008-bJ|bJ)&bK != bK {
		aE = aB
		goto w
	}
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	bL = -2139062144
	if (16843008-aD|aD)&bL == bL {
		aB = aC
		bI = aD
		goto aZ
	}
	aE = aC
w:
	bM = aE - 1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = bM + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bN == 0 {
		u = Q
		goto j
	}
	if bN != 59 {
		bM = Q
		goto a0
	}
	u = Q
	goto j
P:
	N = e + 1
	if N&3 == 0 {
		goto a1
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(bD == 0)|base.B2i32(bD == 59) != 0 {
		u = N
		goto j
	}
	O = e + 2
	if O&3 == 0 {
		goto a2
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(bE == 0)|base.B2i32(bE == 59) != 0 {
		u = O
		goto j
	}
	bF = 3
	P = e + bF
	if P&bF == 0 {
		goto a3
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(bG == 0)|base.B2i32(bG == 59) != 0 {
		u = P
		goto j
	}
	l = e + 4
	goto d
O:
	v = e
	goto q
a1:
	l = N
	goto d
a2:
	l = O
	goto d
a3:
	l = P
	goto d
Q:
	if R != 0 {
		goto a4
	}
a5:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cP != 0 {
		goto a6
	}
	bO = e
a7:
	f = bO
	goto R
a4:
	base.MemoryCopy(m, c, e, R)
	goto a5
a6:
	bO = v + 1
	goto a7
k:
	x = w
	goto r
e:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	bU = -2139062144
	if (16843008-aG|aG)&bU != bU {
		aK = n
		goto x
	}
	aH = n
	bV = aG
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = bV ^ 993737531
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		aK = aH
		goto x
	}
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	bY = -2139062144
	if (16843008-aJ|aJ)&bY == bY {
		aH = aI
		bV = aJ
		goto a8
	}
	aK = aI
x:
	bZ = aK - 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = bZ + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b0 == 0 {
		w = V
		goto k
	}
	if b0 != 59 {
		bZ = V
		goto a9
	}
	w = V
	goto k
T:
	S = f + 1
	if S&3 == 0 {
		goto ba
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(bQ == 0)|base.B2i32(bQ == 59) != 0 {
		w = S
		goto k
	}
	T = f + 2
	if T&3 == 0 {
		goto bb
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(bR == 0)|base.B2i32(bR == 59) != 0 {
		w = T
		goto k
	}
	bS = 3
	U = f + bS
	if U&bS == 0 {
		goto bc
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(bT == 0)|base.B2i32(bT == 59) != 0 {
		w = U
		goto k
	}
	n = f + 4
	goto e
S:
	x = f
	goto r
ba:
	n = S
	goto e
bb:
	n = T
	goto e
bc:
	n = U
	goto e
U:
	if W != 0 {
		goto bd
	}
be:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cR != 0 {
		goto bf
	}
	b1 = f
bg:
	g = b1
	goto V
bd:
	base.MemoryCopy(m, c, f, W)
	goto be
bf:
	b1 = x + 1
	goto bg
l:
	z = y
	goto s
f:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = -2139062144
	if (16843008-aM|aM)&b7 != b7 {
		aQ = o
		goto y
	}
	aN = o
	b8 = aM
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = b8 ^ 993737531
	ca = -2139062144
	if (16843008-b9|b9)&ca != ca {
		aQ = aN
		goto y
	}
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	cb = -2139062144
	if (16843008-aP|aP)&cb == cb {
		aN = aO
		b8 = aP
		goto bh
	}
	aQ = aO
y:
	cc = aQ - 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = cc + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cd == 0 {
		y = aa
		goto l
	}
	if cd != 59 {
		cc = aa
		goto bi
	}
	y = aa
	goto l
X:
	X = g + 1
	if X&3 == 0 {
		goto bj
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(b3 == 0)|base.B2i32(b3 == 59) != 0 {
		y = X
		goto l
	}
	Y = g + 2
	if Y&3 == 0 {
		goto bk
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(b4 == 0)|base.B2i32(b4 == 59) != 0 {
		y = Y
		goto l
	}
	b5 = 3
	Z = g + b5
	if Z&b5 == 0 {
		goto bl
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(b6 == 0)|base.B2i32(b6 == 59) != 0 {
		y = Z
		goto l
	}
	o = g + 4
	goto f
W:
	z = g
	goto s
bj:
	o = X
	goto f
bk:
	o = Y
	goto f
bl:
	o = Z
	goto f
Y:
	if ab != 0 {
		goto bm
	}
bn:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ab))) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cT != 0 {
		goto bo
	}
	ce = g
bp:
	h = ce
	goto Z
bm:
	base.MemoryCopy(m, c, g, ab)
	goto bn
bo:
	ce = z + 1
	goto bp
m:
	aX = A
	goto t
g:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	ck = -2139062144
	if (16843008-aS|aS)&ck != ck {
		aW = p
		goto z
	}
	aT = p
	cl = aS
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = cl ^ 993737531
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		aW = aT
		goto z
	}
	aU = aT + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	co = -2139062144
	if (16843008-aV|aV)&co == co {
		aT = aU
		cl = aV
		goto bq
	}
	aW = aU
z:
	cp = aW - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = cp + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cq == 0 {
		A = af
		goto m
	}
	if cq != 59 {
		cp = af
		goto br
	}
	A = af
	goto m
ab:
	ac = h + 1
	if ac&3 == 0 {
		goto bs
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(cg == 0)|base.B2i32(cg == 59) != 0 {
		A = ac
		goto m
	}
	ad = h + 2
	if ad&3 == 0 {
		goto bt
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(ch == 0)|base.B2i32(ch == 59) != 0 {
		A = ad
		goto m
	}
	ci = 3
	ae = h + ci
	if ae&ci == 0 {
		goto bu
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(cj == 0)|base.B2i32(cj == 59) != 0 {
		A = ae
		goto m
	}
	p = h + 4
	goto g
aa:
	aX = h
	goto t
bs:
	p = ac
	goto g
bt:
	p = ad
	goto g
bu:
	p = ae
	goto g
ac:
	if ag != 0 {
		goto bv
	}
bw:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+c))) = uint8(cU)
	goto ad
bv:
	base.MemoryCopy(m, c, h, ag)
	goto bw
af:
	aZ = i + 8
	goto ag
ah:
	base.MemoryCopy(m, int32(62910256), aZ, am)
	goto ai
aj:
	a0 = aj + 8
	goto ak
al:
	base.MemoryCopy(m, cr, a0, a1)
	goto am
an:
	a2 = al + 8
	goto ao
ap:
	base.MemoryCopy(m, ct, a2, a3)
	goto aq
ar:
	a4 = ak + 8
	goto as
at:
	base.MemoryCopy(m, cv, a4, a5)
	goto au
av:
	a6 = ai + 8
	goto aw
ax:
	base.MemoryCopy(m, cx, a6, a7)
	goto ay
az:
	an = ah + 8
	goto aA
aB:
	base.MemoryCopy(m, cz, an, a8)
	goto aC
aD:
	cA = 2
	goto aE
aF:
	cB = 62910256
	goto aG
B:
	m.StepsLeft = b - 1
	a9 = Fn23609(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if a9 == -1 {
		B = bb
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[163]))) = a9
	ba = a9
	goto C
D:
	cC = ba + 8
	goto E
}
