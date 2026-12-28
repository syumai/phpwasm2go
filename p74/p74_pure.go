//go:build !arm64 && !amd64

package p74

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p68"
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
	Fn742(m, l3, 8423845, 9, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn742(m, l3, 8782992, 7, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = 3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn742(m, l3, 8659610, F, int32(uint32(av&8)>>(uint(F)%32)))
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
	ap = Fn24344(m, C, 3, h)
	a = m.M
	b = m.StepsLeft
	if l2 != h {
		goto t
	}
	D = 4
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap&-5 | D
	m.StepsLeft = b - 1
	aq = Fn24344(m, C, 4, i)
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
	w = Fn24345(m, f+8, 1, q)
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
	A = Fn24397(m, y, g+-52, z, z)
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
	aS = Fn24397(m, aR, aO, aN, base.B2i32(aM&Q != 0))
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
	aH = Fn24398(m, aD, aF, aE, aC&1)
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
	Fn3110(m, l0, 0, 2, 1, 54, 8527702, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, P)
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
func Fn2086(m *base.Module, l0 int32, l1 int32) {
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
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		d = 3
		bi = *(*int64)(unsafe.Add(a, uint32(c+aQ<<(uint(d)%32))))
		aR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		bj = *(*int64)(unsafe.Add(a, uint32(c+aR<<(uint(d)%32))))
		aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		bk = *(*int64)(unsafe.Add(a, uint32(c+aS<<(uint(d)%32))))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		bl = *(*int64)(unsafe.Add(a, uint32(c+aT<<(uint(d)%32))))
		P = bl + (j + G)
		e = 32
		Q = base.I64_rotl(D^P, e)
		R = J + Q
		f = 40
		S = base.I64_rotl(j^R, f)
		T = bk + (S + P)
		aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		bm = *(*int64)(unsafe.Add(a, uint32(c+aU<<(uint(d)%32))))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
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
		aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		bo = *(*int64)(unsafe.Add(a, uint32(c+aW<<(uint(d)%32))))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		bp = *(*int64)(unsafe.Add(a, uint32(c+aX<<(uint(d)%32))))
		ad = bp + (k + H)
		ae = base.I64_rotl(K^ad, e)
		af = L + ae
		ag = base.I64_rotl(k^af, f)
		ah = bo + (ag + ad)
		ai = base.I64_rotl(ah^ae, g)
		aj = base.I64_rotl(ac^ai, e)
		aY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		bq = *(*int64)(unsafe.Add(a, uint32(c+aY<<(uint(d)%32))))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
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
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		bs = *(*int64)(unsafe.Add(a, uint32(c+a0<<(uint(d)%32))))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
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
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		bu = *(*int64)(unsafe.Add(a, uint32(c+a2<<(uint(d)%32))))
		a3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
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
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		bw = *(*int64)(unsafe.Add(a, uint32(c+a4<<(uint(d)%32))))
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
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
func Fn2202(m *base.Module, l0 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(aq-3) < uint32(n) {
		goto w
	}
	ar = l0 + 16
	m.StepsLeft = b - 1
	f = Fn5035(m, 4, n, 24)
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
	aU = *(*int32)(unsafe.Add(a, _consts[20]))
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
	B = Fn5037(m, f, 1, c, 24)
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
	Fn4527(m, 8500843, q)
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
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	if av != 0 {
		goto I
	}
	aw = 74433188
	*(*int32)(unsafe.Add(a, _consts[21])) = aw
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
	Y = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[22])))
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
	Fn4527(m, 8500787, q+16)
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
	Fn4984(m, f)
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
	v = Fn5032(m, c&-8+24)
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
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = 8826476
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
	Q = 8826476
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
	C = 8826476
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
	B = 8826476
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
	I = 8826476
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
func Fn3022(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aS, c, I, ak, aT, J, K, al, am, an, aU, aV, f, aW, ao int32
	var ap, aq, aX, L, N, O, P, aY, d, o, aZ, a0, ar, a1, a2, Q int32
	var R, a3, as, S, at, A, B, a4, au, a5, a6, av, T, aw, U, V int32
	var a7, a8, a9, W, ba, bb, ax, bc, bd, p, X, be, ay, e, bf, bg int32
	var bh, bi, q, bj, bk, bl, r, bm, bn, bo, bp, s, bq, br, bs, bt int32
	var az, aA, bu, bv, bw, bx, by, aB, t, Y, Z, bz, C, aC, u, bA int32
	var aa, ab, aD, aE, g, D, bB, bC, aF, h, bD, bE, bF, bG, bH, v int32
	var bI, bJ, aG, aH, w, ac, ad, bK, E, aI, x, bL, ae, af, aJ, aK int32
	var i, F, bM, bN, aL, j, bO, bP, bQ, bR, bS, aM, y, ag, ah, bT int32
	var G, aN, z, bU, ai, aj, aO, aP, k, H, bV, bW, aQ, l, bX, bY int32
	var bZ, b0, b1, aR int32
	_, _, _, _, _, _, _, _ = a0, a1, bE, bG, bP, bR, bY, b0
	n = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(I) {
		goto q
	}
	J = 1
	if I == 0 {
		d = n
		o = J
		goto f
	}
	K = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 6 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	f = aV
j:
	if I != 2 {
		d = f
		o = J
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aW - 2 {
	case 0:
		goto s
	case 1:
		d = f
		o = J
		goto f
	default:
	}
	ao = 2
	ap = l0 - -64
	m.StepsLeft = b - 1
	aq = Fn712(m, ap, ao)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aq != 2 {
		goto t
	}
	L = ao
	N = ap
	O = 2
	P = 9
k:
	m.StepsLeft = b - 1
	Fn691(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn330(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	W = n
v:
	m.StepsLeft = b - 1
	ba = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	p = bd
	X = bc * 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto l
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if be == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+20)))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != 0 {
		goto x
	}
y:
	if ay != 0 {
		goto z
	}
A:
	if o != 0 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ag <= 47 {
		goto D
	}
E:
	G = y + 16
	aN = c + 8
	z = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = base.B2i32(bU == 45)
	aj = int32(*(*int8)(unsafe.Add(a, uint32(G+ai))))
	if base.B2i32(aj == 48)&base.B2i32(2 <= uint32(ah)) != 0 {
		l = z
		goto c
	}
	aO = ah - ai
	aP = 10
	if base.B2i32(aP < aO)|base.B2i32(aO == aP)&base.B2i32(51 <= aj) != 0 {
		l = z
		goto c
	}
	k = aj - 48
	H = ai + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = k
	if ah == H {
		goto G
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	aQ = (bW - 48) & 255
	if 9 < uint32(aQ) {
		l = z
		goto c
	}
	k = k*10 + aQ
	H = H + 1
	goto F
t:
	d = f
	o = base.B2i32(aq != 0)
	goto f
s:
	d = f
	o = 0
	goto f
q:
	ak = 0
	m.StepsLeft = b - 1
	Fn690(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		L = ak
		N = n
		O = n
		P = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	am = 1
	if al == am {
		f = n
		goto j
	}
	m.StepsLeft = b - 1
	an = Fn708(m, K, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if an != 0 {
		f = an
		goto j
	}
	L = 5
	N = K
	O = am
	P = 9
	goto k
u:
	a0 = 57530296
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar == 0 {
		goto H
	}
	Q = ar
I:
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	as = *(*int32)(unsafe.Add(a, uint32(R+(a3|Q)<<2)))
	if as == -1 {
		goto m
	}
	S = as + R
	at = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if at == d {
		U = S
		goto n
	}
	A = S
	B = at
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(a4 != Q) != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != a5 {
		goto o
	}
	m.StepsLeft = b - 1
	a6 = Fn24540(m, B+16, d+16, au)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		U = A
		goto n
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if av == -1 {
		goto m
	}
	T = av + R
	aw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aw != d {
		A = T
		B = aw
		goto J
	}
	U = T
n:
	V = U
K:
	if V == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	W = a9
	goto v
H:
	m.StepsLeft = b - 1
	a1 = Fn4538(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = a2
	goto I
m:
	V = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8745304, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
b:
	aR = 24
	p = p + aR
	X = X - aR
	goto w
x:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bf != W {
		goto b
	}
	goto y
z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bg == 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	bh = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn741(m, c+8, 8667930, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn741(m, c+8, 8667918, 11)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aA != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn741(m, c+8, 8667827, 21)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	m.StepsLeft = b - 1
	Fn740(m, c+8, 8479019, 6, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y <= 47 {
		goto S
	}
T:
	C = t + 16
	aC = c + 28
	u = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = base.B2i32(bA == 45)
	ab = int32(*(*int8)(unsafe.Add(a, uint32(C+aa))))
	if base.B2i32(ab == 48)&base.B2i32(2 <= uint32(Z)) != 0 {
		h = u
		goto d
	}
	aD = Z - aa
	aE = 10
	if base.B2i32(aE < aD)|base.B2i32(aD == aE)&base.B2i32(51 <= ab) != 0 {
		h = u
		goto d
	}
	g = ab - 48
	D = aa + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g
	if Z == D {
		goto V
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	aF = (bC - 48) & 255
	if 9 < uint32(aF) {
		h = u
		goto d
	}
	g = g*10 + aF
	D = D + 1
	goto U
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&64 == 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn744(m, c+8, 8667930, 12, q)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto p
W:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk + 1
	goto X
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bm&64 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn744(m, c+8, 8667930, 12, r)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto p
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
	goto Z
O:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bq&64 == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn744(m, c+8, 8667918, 11, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto P
aa:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
	goto ab
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(az)+28))
	m.StepsLeft = b - 1
	Fn746(m, c+8, 8667827, 21, aA, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto R
h:
	m.StepsLeft = b - 1
	bG = Fn4590(m, aB, t, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
S:
	if Y != 45 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bz-58)&255) < 246 {
		goto h
	}
	goto T
ac:
	if h == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bE = Fn4606(m, aB, bD, c+8)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
d:
	goto ac
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB == 45 {
		goto ad
	}
	if g < 0 {
		h = u
		goto d
	}
ae:
	h = 1
	goto d
ad:
	if g-1 < 0 {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0 - g
	goto ae
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bI&64 != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ + 1
	aG = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac <= 47 {
		goto ah
	}
ai:
	E = w + 16
	aI = c + 28
	x = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = base.B2i32(bL == 45)
	af = int32(*(*int8)(unsafe.Add(a, uint32(E+ae))))
	if base.B2i32(af == 48)&base.B2i32(2 <= uint32(ad)) != 0 {
		j = x
		goto e
	}
	aJ = ad - ae
	aK = 10
	if base.B2i32(aK < aJ)|base.B2i32(aJ == aK)&base.B2i32(51 <= af) != 0 {
		j = x
		goto e
	}
	i = af - 48
	F = ae + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	if ad == F {
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aL = (bN - 48) & 255
	if 9 < uint32(aL) {
		j = x
		goto e
	}
	i = i*10 + aL
	F = F + 1
	goto aj
af:
	aG = 6
	goto ag
i:
	m.StepsLeft = b - 1
	bR = Fn4590(m, aH, w, c+8)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ah:
	if ac != 45 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bK-58)&255) < 246 {
		goto i
	}
	goto ai
al:
	if j == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bP = Fn4606(m, aH, bO, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
e:
	goto al
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM == 45 {
		goto am
	}
	if i < 0 {
		j = x
		goto e
	}
an:
	j = 1
	goto e
am:
	if i-1 < 0 {
		j = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0 - i
	goto an
g:
	m.StepsLeft = b - 1
	b0 = Fn4590(m, aM, y, 57623504)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
D:
	if ag != 45 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((bT-58)&255) < 246 {
		goto g
	}
	goto E
ao:
	if l == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bY = Fn4606(m, aM, bX, 57623504)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
c:
	goto ao
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bV == 45 {
		goto ap
	}
	if k < 0 {
		l = z
		goto c
	}
aq:
	l = 1
	goto c
ap:
	if k-1 < 0 {
		l = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0 - k
	goto aq
}
func Fn3197(m *base.Module, l0 int32, l1 int32) int32 {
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
	as = Fn3185(m, l0, u)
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
	j = Fn5044(m, q&-8+24)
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
	E = Fn3178(m, l0, w, x-r)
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
	t = Fn5037(m, c, 1, h, 24)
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
	d = Fn5044(m, g&32760+24)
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
	ag = Fn3180(m, l0)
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
	C = Fn3178(m, l0, B, g-f)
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
	Fn4984(m, d)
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
	p = Fn5037(m, d, 1, f, 24)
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
	i = Fn5032(m, f&-8+24)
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
	Fn24566(m, d)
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
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto b
n:
	m.StepsLeft = b - 1
	Fn4984(m, c)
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
	l = Fn5032(m, h&-8+24)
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
	o = Fn5049(m, c, 1, n, 24)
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
	k = Fn5044(m, n&-8+24)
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
func Fn3338(m *base.Module, l0 int32, l1 int32) {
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
	Fn4683(m, k)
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
	Fn4984(m, s)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4475(m, at)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = c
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
	Fn4699(m, ac)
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
	Fn4422(m, k)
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
	Fn3340(m, ak)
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
	Fn4683(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
R:
	m.StepsLeft = b - 1
	Fn4422(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
L:
	ax = 57623816
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[26])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[28])) = az
	*(*int32)(unsafe.Add(a, _consts[27])) = y
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aA - d
	if S == 16384 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if 31 < uint32(aG) {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[30]))
	if S == aH {
		aI = 57624924
		aJ = *(*int32)(unsafe.Add(a, _consts[31]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
		*(*int32)(unsafe.Add(a, _consts[31])) = d
		aK = 57624928
		aL = *(*int32)(unsafe.Add(a, _consts[29]))
		*(*int32)(unsafe.Add(a, _consts[29])) = aL + 1
		goto k
	}
u:
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
S:
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	if 31 < uint32(aB) {
		goto u
	}
	aC = 57624932
	aD = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	aE = 57624936
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = aF + 1
	goto k
}
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Y = Fn4404(m, l1, z, l4)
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
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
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
	g = Fn5032(m, i&-8+24)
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
	Fn4517(m, 2, 8455381, 0)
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
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn4984(m, c)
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
	Fn4517(m, 2, 8798344, o)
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
	d = Fn4722(m, l2)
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
	Fn4984(m, d)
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
	Fn3323(m, an, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4984(m, c)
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
	Fn4984(m, d)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	e = L
	f = 6
	goto c
t:
	G = 0
	m.StepsLeft = b - 1
	Fn4523(m, G, 8455439, G)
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
	Fn4984(m, c)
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
	n = Fn5037(m, c, 1, l, 24)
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
	h = Fn5032(m, l&-8+24)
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
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3513(m)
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
	Fn4699(m, bk)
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
	Fn4699(m, br)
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
	Fn4699(m, bw)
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
	U = Fn4586(m, i)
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
	e = Fn3518(m, t, l0+aW, l0)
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
	Fn4683(m, j)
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
	Fn3512(m, c, l0+as, l0+at, l1, l0)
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
	Fn4699(m, ay)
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
	Fn3511(m, g, l0+ai, l0+aj, l1, l0)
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
	Fn4699(m, ao)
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
	Fn4422(m, g)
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
	aB = Fn3320(m, Q)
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
	Fn4699(m, aG)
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
	h = Fn4558(m)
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
	Fn3305(m)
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
	Fn4618(m, h)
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
	a4 = Fn3326(m, e, u, 2, int32(uint32(a3)>>31), f+12)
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
	Fn4699(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3526(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3513(m)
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
	Fn3323(m, W, l0)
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
	Fn4699(m, br)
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
	Fn4699(m, by)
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
	X = Fn4586(m, i)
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
	e = Fn3518(m, t, l0+a3, l0)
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
	Fn4683(m, j)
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
	Fn3512(m, c, l0+av, l0+aw, l1, l0)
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
	Fn4699(m, aB)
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
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 57623504
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3511(m, g, K, l0+am, l1, l0)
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
	Fn4699(m, ar)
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
	Fn4422(m, g)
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
	aE = Fn3320(m, R)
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
	Fn4699(m, aL)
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
	h = Fn4558(m)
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
	Fn3305(m)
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
	Fn4618(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn3323(m, S, l0)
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
	bb = Fn3326(m, e, u, 2, int32(uint32(ba)>>31), f+12)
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
	Fn4699(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3540(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3541(m, p, a7, l1, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	i = 57623504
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
	Fn4683(m, n)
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
	Fn4699(m, bL)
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
	ba = Fn3542(m, H, I, c, f+12, 0, l0)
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
	aL = Fn4436(m, d)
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
	aZ = Fn4592(m, aY, j, c)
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
	w = Fn4431(m, e)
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
	aT = Fn24540(m, t+16, j+16, ad)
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
	Z = Fn4586(m, Y)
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
	bh = Fn3326(m, g, c, 1, int32(uint32(bg)>>31), f+12)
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
	Fn4699(m, n)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn5037(m, e, 1, C, 24)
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
	Fn4984(m, e)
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
	aD = Fn4725(m, l)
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
	j = Fn5032(m, W&-8+24)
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
	Fn4984(m, c)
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
	Fn4984(m, t)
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
	Fn4699(m, a6)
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
	i = Fn5032(m, H&-8+24)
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
	aG = Fn4725(m, k)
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
	Fn3316(m, l0)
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
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = Fn3269(m, u, 388)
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
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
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
	a0 = Fn3253(m, c, aZ, l+15)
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
	Fn4699(m, a3)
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
	Fn3280(m, F, G-20, B, c)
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
	bV = Fn3294(m, J, bU)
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
	ak = Fn3269(m, q, 388)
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
	bh = Fn3294(m, be, bg)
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
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ah-1)>>2)) < uint32(bk) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	aj = Fn3262(m, q, 0, 128)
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
	bl = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(as-1)>>2)) < uint32(bt) {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	au = Fn3262(m, u, 0, 128)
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
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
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
	bR = Fn3282(m, P, d, W, 0)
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
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn3513(m)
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
	a4 = Fn3319(m, j, o, e+32, l4)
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
	aQ = Fn4586(m, s)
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
	ad = Fn3320(m, k)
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
	af = Fn4558(m)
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
	Fn3316(m, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 57623504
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
	if d == 57623504 {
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
	Fn5028(m, w)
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
	Fn4422(m, f)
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
	ai = Fn4404(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3299(m)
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
	Fn3522(m)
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
	Fn4517(m, 8, 8463551, e)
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
	Fn4517(m, 8, 8463551, e+16)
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
	l = Fn4558(m)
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
	Fn3305(m)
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
	Fn4618(m, l)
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
	Fn3316(m, l4)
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
	U = Fn4604(m, j, 57623504)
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
	Fn3313(m)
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
	be = Fn4608(m, j, z)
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
	a7 = Fn4595(m, j, u)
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
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, I, J, K, L, n, o, p, q, h, i, r, s, t int32
	var u, v, w, N, O, P, Q, x, R, S, T, y, U, V, z, W int32
	var j, A, B, X, c, C, Y, D, Z, k, E, F, aa, d, G, ab int32
	var H, ac, ad, ae, af, ag, ah, ai, aj, e, ak, al int32
	_, _ = O, S
	if l2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	g = l1 - f
	if g <= 49 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch K - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	m.StepsLeft = b - 1
	H = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	if uint32(l1-H) < 3 {
		goto a
	}
	if l3 != 0 {
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch ad - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
a:
	m.StepsLeft = b
	return
c:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	m.StepsLeft = b
	return
f:
	if g < 5 {
		goto a
	}
	l = l0 + f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if I == 46 {
		goto a
	}
	e = l
	goto c
g:
	J = 40
	*(*uint16)(unsafe.Add(a, uint32(l0+f))) = uint16(J)
	goto h
l:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5379(m, l0, l1, D, base.B2i32(uint32(Z-3) < 2))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	E = l1 - k
	if E <= 49 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+k))) = 2128928
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G != 3 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn5379(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5379(m, l0, l1, z, base.B2i32(uint32(W-3) < 2))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	A = l1 - j
	if A <= 49 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = 2108448
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 4 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn5379(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	o = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	p = 0
	if p < o {
		goto y
	}
	q = p
z:
	h = q
A:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i != 0 {
		goto B
	}
	v = h
C:
	if v+10 <= g {
		goto D
	}
	m.StepsLeft = b - 1
	T = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	y = T + l0
	U = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	L = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(L+l0))) = 18388512781062179
	goto b
x:
	h = 0
	goto A
y:
	q = o
	goto z
B:
	if i == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	r = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	s = 0
	if s < r {
		goto F
	}
	t = s
G:
	u = t
H:
	v = u + h + 1
	goto C
E:
	u = 0
	goto H
F:
	t = r
	goto G
D:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto I
	}
J:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn24547(m, R+l0, x)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	m.StepsLeft = b - 1
	N = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn24547(m, N+l0, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = 58
	*(*uint16)(unsafe.Add(a, uint32(P+l0))) = uint16(Q)
	goto J
u:
	if A < 5 {
		goto a
	}
	B = l0 + j
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	if X == 46 {
		goto a
	}
	e = B
	goto c
d:
	m.StepsLeft = b - 1
	Fn5379(m, l0, l1, c, 0)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	if C == 2 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y == 1 {
		goto d
	}
	goto w
r:
	if E < 5 {
		goto a
	}
	F = l0 + k
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(F-1))))
	if aa == 46 {
		goto a
	}
	e = F
	goto c
e:
	m.StepsLeft = b - 1
	Fn5379(m, l0, l1, d, 0)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	if G == 2 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == 1 {
		goto e
	}
	goto t
m:
	ac = 41
	*(*uint16)(unsafe.Add(a, uint32(l0+H))) = uint16(ac)
	goto n
q:
	m.StepsLeft = b - 1
	ai = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = 43
	*(*uint16)(unsafe.Add(a, uint32(ai+l0))) = uint16(aj)
	goto a
p:
	m.StepsLeft = b - 1
	ag = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = 42
	*(*uint16)(unsafe.Add(a, uint32(ag+l0))) = uint16(ah)
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ae = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	af = 63
	*(*uint16)(unsafe.Add(a, uint32(ae+l0))) = uint16(af)
	m.StepsLeft = b
	return
}
func Fn6080(m *base.Module, l0 int32) {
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
	ak = Fn6070(m, l0)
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
	Fn6076(m, l0, l)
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
	F = Fn5289(m, 8933543, 1, aC, aD, e+28)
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
	aH = Fn5292(m, aG, H, e+20, G, e+24, 0)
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
	L = 8656148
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
	Fn5295(m, aR)
	b = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	ac = Fn5289(m, 8933543, 1, aT, aU, e+28)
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
	Fn6078(m, l0, aW)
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
		ad = 8669693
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
	ad = 8718081
J:
	a = ad
a:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 9060072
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
	Fn6065(m, l0, af, g, ah, 9060072, z, z, z, 9047519, e)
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
	Fn5295(m, aM)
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
	aa = Fn5289(m, i+Z, Z, aO, aP, e+28)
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
	a = 8619413
	goto a
bK:
	a = 8400753
	goto a
bJ:
	a = 8680400
	goto a
bI:
	a = 8680429
	goto a
bH:
	a = 8627969
	goto a
bG:
	a = 8770411
	goto a
bF:
	a = 8765196
	goto a
bE:
	a = 8457584
	goto a
bD:
	a = 8537315
	goto a
bC:
	a = 8620842
	goto a
bB:
	a = 8423480
	goto a
bA:
	a = 8537393
	goto a
bz:
	a = 8537120
	goto a
by:
	a = 8535879
	goto a
bx:
	a = 8391907
	goto a
bw:
	a = 8629092
	goto a
bv:
	a = 8423855
	goto a
bu:
	a = 8478919
	goto a
bt:
	a = 8629725
	goto a
bs:
	a = 8614681
	goto a
br:
	a = 8714956
	goto a
bq:
	a = 8695888
	goto a
bp:
	a = 8757966
	goto a
bo:
	a = 8478044
	goto a
bn:
	a = 8586621
	goto a
bm:
	a = 8761222
	goto a
bl:
	a = 8390645
	goto a
bk:
	a = 8394728
	goto a
bj:
	a = 8762652
	goto a
bi:
	a = 8738460
	goto a
bh:
	a = 8739902
	goto a
bg:
	a = 8711658
	goto a
bf:
	a = 8535531
	goto a
be:
	a = 8394459
	goto a
bd:
	a = 8738484
	goto a
bc:
	a = 8614608
	goto a
bb:
	a = 8646240
	goto a
ba:
	a = 8637222
	goto a
a9:
	a = 8496209
	goto a
a8:
	a = 8506957
	goto a
a7:
	a = 8394854
	goto a
a6:
	a = 8535168
	goto a
a5:
	a = 8622074
	goto a
a4:
	a = 8477992
	goto a
a3:
	a = 8715399
	goto a
a2:
	a = 8478165
	goto a
a1:
	a = 8470286
	goto a
a0:
	a = 8536582
	goto a
aZ:
	a = 8786806
	goto a
aY:
	a = 8503296
	goto a
aX:
	a = 8781836
	goto a
aW:
	a = 8393506
	goto a
aV:
	a = 8718272
	goto a
aU:
	a = 8529831
	goto a
aT:
	a = 8711279
	goto a
aS:
	a = 8783341
	goto a
aR:
	a = 8538436
	goto a
M:
	a = 8545525
	goto a
U:
	a = 8655851
	goto a
aP:
	a = 8391938
	goto a
aO:
	a = 8510417
	goto a
i:
	a = 8443174
	goto a
aN:
	a = 8787071
	goto a
aB:
	a = 8655512
	goto a
aM:
	a = 8646339
	goto a
aL:
	a = 8593987
	goto a
aG:
	a = 8628688
	goto a
aF:
	a = 8787893
	goto a
I:
	a = 8443443
	goto a
H:
	a = 8390665
	goto a
ay:
	a = 9011068
	goto a
az:
	a = 8703542
	goto a
V:
	a = 9025745
	goto a
W:
	a = 9014077
	goto a
ax:
	a = 9013054
	goto a
aw:
	a = 8744502
	goto a
ao:
	a = 8765374
	goto a
R:
	a = 9013071
	goto a
aC:
	a = 8696688
	goto a
al:
	a = 8764912
	goto a
ak:
	a = 8773235
	goto a
am:
	a = 8772100
	goto a
aK:
	a = 8764544
	goto a
an:
	a = 8455822
	goto a
aQ:
	a = 8455962
	goto a
aD:
	a = 8764837
	goto a
av:
	a = 9013041
	goto a
Q:
	a = 8455901
	goto a
aj:
	a = 8764991
	goto a
ai:
	a = 8765029
	goto a
as:
	a = 8764874
	goto a
ah:
	a = 8764951
	goto a
ag:
	a = 8587081
	goto a
ar:
	a = 8587041
	goto a
af:
	a = 8586999
	goto a
aJ:
	a = 8755946
	goto a
aE:
	a = 8773119
	goto a
ae:
	a = 8587542
	goto a
ad:
	a = 8687224
	goto a
aq:
	a = 8704097
	goto a
ac:
	a = 8702785
	goto a
aA:
	a = 8987357
	goto a
au:
	a = 8648070
	goto a
at:
	a = 8648221
	goto a
ap:
	a = 8440136
	goto a
ab:
	a = 8765094
	goto a
aa:
	a = 8765064
	goto a
Y:
	a = 8500195
	goto a
Z:
	a = 8765170
	goto a
aH:
	a = 8455859
	goto a
X:
	a = 8765141
	goto a
aI:
	a = 8561123
	goto a
T:
	a = 9013096
	goto a
S:
	a = 8703200
	goto a
P:
	a = 8644477
	goto a
O:
	a = 8644447
	goto a
N:
	a = 8443388
	goto a
F:
	a = 8536918
	goto a
L:
	a = 8670654
	goto a
K:
	a = 8669728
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
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	if O != 3031 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if P&1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Y = Fn4558(m)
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
	Fn745(m, d, 8395331, 9, x)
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
	Fn745(m, d, 8705288, 10, y)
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
	Fn745(m, d, 8875294, 9, z)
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
	Fn745(m, d, 8614747, 12, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
u:
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if ai&4 == 0 {
		q = B
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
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
	an = *(*int32)(unsafe.Add(a, _consts[45]))
	ao = *(*int32)(unsafe.Add(a, _consts[46]))
	C = 0
	m.StepsLeft = b - 1
	Fn3258(m, q, an, ao, c+112, 3, c - -64, C, C)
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
	aM = Fn4721(m, c+112)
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
	aP = Fn6089(m, l2, aO+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = aP
c:
	m.StepsLeft = b - 1
	Fn4700(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+80)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+112)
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
	Fn6215(m, l2, 9074021, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = 0
	goto c
f:
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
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
	R = *(*int32)(unsafe.Add(a, _consts[42]))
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
	g = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn5032(m, g&-8+24)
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
	i = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5032(m, i&-8+24)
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
	Fn741(m, d, 8395331, 9)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn741(m, d, 8705288, 10)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn741(m, d, 8875294, 9)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn741(m, d, 8614747, 12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
x:
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	av = *(*int32)(unsafe.Add(a, _consts[48]))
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
	k = Fn5314(m, 0)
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
	aK = Fn6086(m, k, 0)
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
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	D = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + D
	m.StepsLeft = b - 1
	Fn6215(m, l2, 8778170, c+D)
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
	Fn791(m, 57626028, E)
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
	f = Fn3245(m)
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
	Fn4525(m, 8617170, c+32)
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
	Fn4984(m, f)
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
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4700(m, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
H:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
E:
	m.StepsLeft = b - 1
	aI = Fn6218(m, n)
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
	Fn6215(m, l2, 9050886, L)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	o = L
	goto c
}
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eo = Fn6480(m, l0, l1, 57158900, l3)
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
	eq = 57158900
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
	ad = *(*int32)(unsafe.Add(a, _consts[49]))
	es = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if es&4 == 0 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(a, _consts[51]))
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
	y = (a2^-1)*48 + 10813648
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
	eR = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, 10813648, 12)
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
	ed = 57159000
	bG = 0
	if l1 == 0 {
		goto ai
	}
	ee = m.G0
	e = ee - 16
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ef&4 == 0 {
		goto aj
	}
ak:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[53]))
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
	eh = *(*int32)(unsafe.Add(a, _consts[53]))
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
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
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
	eB = Fn6516(m, l0, l1)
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
	eD = Fn6517(m, l0, 12)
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
	p = a2*48 + 10813600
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
func Fn7653(m *base.Module, l0 int32) int32 {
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
	g = Fn11757(m, 20, 9076928, 0)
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
	k = Fn7473(m, l0, 401, c+12)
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
	an = Fn6640(m, w)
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
	aq = Fn6640(m, x)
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
	h = Fn7473(m, l0, 89, c+12)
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
	Q = Fn6267(m, 3566)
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
	l = Fn7646(m, A, 0, P)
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
	aB = Fn6583(m, aA)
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
	aF = Fn6272(m, aE, l)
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
	aI = Fn6275(m, aH, l)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, R, 8676457)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn11755(m, 34, 524303, S, S)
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
	Fn7645(m, I)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = H
B:
	m.StepsLeft = b - 1
	Fn6278(m, h, 3467)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn6278(m, bG, 3565)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	m.StepsLeft = b - 1
	Fn7580(m, k)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, ac, 8676457)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn11755(m, 34, ab, ad, ad)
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
	Fn7580(m, k)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6432(m, G)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
C:
	m.StepsLeft = b - 1
	bx = Fn6640(m, t)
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
	Fn7580(m, k)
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
	Fn6282(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn7645(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6278(m, h, 3467)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b - 1
	d = Fn7473(m, l0, 747, c+12)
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
	a0 = Fn6583(m, aZ)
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
	a3 = Fn6583(m, a2)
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
	C = Fn6272(m, a7, u)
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
	bp = Fn6275(m, bn, bo)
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
	Fn6278(m, d, 3560)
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
	t = Fn7473(m, l0, 748, c+12)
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
	n = Fn7646(m, F, bc, bd&16)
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
	bj = Fn6275(m, bi, n)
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
	Fn7645(m, n)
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
func Fn7739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	m.StepsLeft = b - 1
	as = Fn6356(m, l2, 9068201, c+144)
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
	aE = Fn7740(m, C, l2, l3+2)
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
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 9076928
	m.StepsLeft = b - 1
	af = Fn6356(m, l2, 9067305, c+176)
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
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9076928
	m.StepsLeft = b - 1
	ah = Fn6356(m, l2, 9034879, c+160)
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
	ak = Fn7500(m, l2, aj)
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
	am = Fn6356(m, l2, 9076877, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9076928
	m.StepsLeft = b - 1
	av = Fn6356(m, l2, 9067329, c+128)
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
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 9076928
	m.StepsLeft = b - 1
	ax = Fn6356(m, l2, 9034946, c+112)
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
	aA = Fn7500(m, l2, az)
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
	aC = Fn6356(m, l2, 9076877, B)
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
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	m.StepsLeft = b - 1
	aK = Fn6356(m, l2, 9068216, c+96)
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
	aU = Fn7740(m, G, l2, l3+4)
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
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9076928
	m.StepsLeft = b - 1
	aN = Fn6356(m, l2, 9033136, c+80)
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
	aQ = Fn6843(m, l2, aP)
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
	aS = Fn6356(m, l2, 9076877, F)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9076928
	m.StepsLeft = b - 1
	aX = Fn6356(m, l2, 9067847, c - -64)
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
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	a3 = Fn6356(m, l2, 9034961, c+48)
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
	a5 = Fn6843(m, l2, w)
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9076928
	m.StepsLeft = b - 1
	bb = Fn6356(m, l2, 9067906, c+32)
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
	bh = Fn6583(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn6576(m, bh)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = c + 192
	m.StepsLeft = b - 1
	bk = Fn6582(m, R, 128, l, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	S = 9076928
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
	U = 9076928
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if n != 0 {
		goto W
	}
	V = 9076928
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	m.StepsLeft = b - 1
	bm = Fn6356(m, l2, 9043739, c)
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
	a7 = Fn6356(m, l2, 9076877, J)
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
	T = 9004434
	goto T
U:
	U = 9004586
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
func Fn7833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aC = Fn7584(m, c+32, ay, C)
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
	aK = Fn6573(m, aJ)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn8044(m, l1, aK, q, 0)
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
	Fn11763(m, bc, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+204))
	m.StepsLeft = a - 1
	Fn11763(m, d, be, 9076928, 0)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 217, r, r)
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
	f = Fn6597(m, l4, c+212, l0)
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
	aY = Fn7615(m, l5, 0, c+204, aX, f)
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
	j = Fn11757(m, I, 9076928, 0)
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
	a4 = Fn7615(m, l5, j, c+208, J, f)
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
	Fn6433(m, l3, j, a9)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 217, t, t)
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
	*(*int32)(unsafe.Add(b, uint32(g))) = 8754141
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
	ab = Fn8433(m, l, g)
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
	ag = Fn8041(m, c+220, c+12, o)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 786691, v, v)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 198, u, u)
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
	al = Fn8041(m, c+216, c+12, o)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 786691, w, w)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 524294, z, z)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, A, 8410065)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 217, B, B)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, D, 8410065)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 198, E, E)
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
	aP = Fn6573(m, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aR = Fn8044(m, l2, aP, q, 0)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 786691, G, G)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 524294, H, H)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410065)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 524294, L, L)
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
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, dX, f, dY, dZ, cd, d0, I, ce, J, K, L, i, cf, N, O int32
	var P, cg, Q, R, S, j, ch, T, U, d1, d2, V, ci, W, X, Y int32
	var k, cj, Z, aa, d3, d4, ck, ab, cl, ac, ad, ae, l, cm, af, ag int32
	var ah, cn, ai, aj, ak, n, co, al, am, an, cp, ao, ap, aq, o, cq int32
	var ar, as, d5, d6, at, cr, au, av, aw, p, cs, ax, ay, az, d7, d8 int32
	var aA, ct, aB, aC, aD, q, cu, aE, aF, aG, cv, aH, aI, aJ, r, cw int32
	var aK, aL, d9, ea, aM, cx, aN, aO, aP, s, cy, aQ, aR, eb, ec, aS int32
	var cz, aT, aU, aV, t, cA, aW, aX, ed, ee, aY, u, aZ, cB, cC, cD int32
	var ef, cE, cF, cG, cH, cI, a0, cJ, cK, cL, cM, eg, cN, a1, cO, eh int32
	var ei, a2, cP, a3, a4, a5, v, cQ, a6, a7, a8, w, a9, cR, cS, cT int32
	var ej, cU, cV, cW, cX, cY, ba, cZ, c0, c1, c2, ek, c3, bb, c4, el int32
	var em, bc, c5, bd, be, bf, x, c6, bg, bh, en, eo, c7, ep, c8, eq int32
	var bi, c9, er, es, da, et, db, eu, ev, bj, dc, bk, bl, bm, y, dd int32
	var bn, bo, bp, z, bq, de, df, dg, ew, dh, di, dj, dk, dl, br, dm int32
	var dn, do, dp, ex, dq, bs, dr, ey, d, ez, eA, eB, ds, eC, eD, eE int32
	var eF, eG, g, bt, eH, eI, eJ, bu, bv, dt, bw, bx, by, A, du, bz int32
	var bA, eK, eL, eM, eN, bB, dv, bC, bD, bE, B, dw, bF, bG, eO, eP int32
	var bH, dx, bI, bJ, bK, C, dy, bL, bM, eQ, eR, bN, dz, bO, bP, bQ int32
	var D, dA, bR, bS, bT, E, bU, dB, dC, dD, eS, dE, dF, dG, dH, dI int32
	var bV, dJ, dK, dL, dM, eT, dN, bW, dO, eU, e, eV, eW, eX, dP, eY int32
	var eZ, e0, h, bX, e1, e2, e3, bY, bZ, dQ, b0, b1, b2, F, dR, b3 int32
	var b4, e4, e5, b5, dS, b6, b7, b8, G, dT, b9, ca, cb, e6, e7, cc int32
	var e8, e9, fa, fb, dU, fc, c int32
	var dV, fd, fe, dW, ff, fg int64
	H = 0
	dX = m.G0
	f = dX - 16
	m.G0 = f
	if l2 == H {
		goto G
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ce = int32(*(*uint8)(unsafe.Add(b, _consts[55])))
	if base.B2i32(I == 0)|base.B2i32(I != ce) != 0 {
		N = I
		O = ce
		goto c
	}
	J = l1 + 1
	K = 8720225
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if i == 0 {
		N = i
		O = L
		goto c
	}
	cf = 1
	if i == L {
		J = J + cf
		K = K + cf
		goto H
	}
	N = i
	O = L
c:
	if N-O == 0 {
		goto I
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ct = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	if base.B2i32(aA == 0)|base.B2i32(aA != ct) != 0 {
		aE = aA
		aF = ct
		goto d
	}
	aB = l1 + 1
	aC = 8605870
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if q == 0 {
		aE = q
		aF = aD
		goto d
	}
	cu = 1
	if q == aD {
		aB = aB + cu
		aC = aC + cu
		goto J
	}
	aE = q
	aF = aD
d:
	if aE-aF == 0 {
		goto K
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cP = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != cP) != 0 {
		a6 = a2
		a7 = cP
		goto e
	}
	a3 = l1 + 1
	a4 = 8475769
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if v == 0 {
		a6 = v
		a7 = a5
		goto e
	}
	cQ = 1
	if v == a5 {
		a3 = a3 + cQ
		a4 = a4 + cQ
		goto L
	}
	a6 = v
	a7 = a5
e:
	if a6-a7 == 0 {
		goto M
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c5 = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	if base.B2i32(bc == 0)|base.B2i32(bc != c5) != 0 {
		bg = bc
		bh = c5
		goto f
	}
	bd = l1 + 1
	be = 8559482
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if x == 0 {
		bg = x
		bh = bf
		goto f
	}
	c6 = 1
	if x == bf {
		bd = bd + c6
		be = be + c6
		goto N
	}
	bg = x
	bh = bf
f:
	if bg-bh == 0 {
		goto O
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	if base.B2i32(bj == 0)|base.B2i32(bj != dc) != 0 {
		bn = bj
		bo = dc
		goto g
	}
	bk = l1 + 1
	bl = 8505898
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if y == 0 {
		bn = y
		bo = bm
		goto g
	}
	dd = 1
	if y == bm {
		bk = bk + dd
		bl = bl + dd
		goto P
	}
	bn = y
	bo = bm
g:
	if bn-bo == 0 {
		goto Q
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if base.B2i32(bv == 0)|base.B2i32(bv != dt) != 0 {
		bz = bv
		bA = dt
		goto h
	}
	bw = l1 + 1
	bx = 8748122
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if A == 0 {
		bz = A
		bA = by
		goto h
	}
	du = 1
	if A == by {
		bw = bw + du
		bx = bx + du
		goto R
	}
	bz = A
	bA = by
h:
	if bz-bA == 0 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	eN = *(*int32)(unsafe.Add(b, uint32(eM)))
	if eN != 912 {
		goto i
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dv = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if base.B2i32(bB == 0)|base.B2i32(bB != dv) != 0 {
		bF = bB
		bG = dv
		goto j
	}
	bC = l1 + 1
	bD = 8748099
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	if B == 0 {
		bF = B
		bG = bE
		goto j
	}
	dw = 1
	if B == bE {
		bC = bC + dw
		bD = bD + dw
		goto T
	}
	bF = B
	bG = bE
j:
	if bF-bG == 0 {
		goto U
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dx = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if base.B2i32(bH == 0)|base.B2i32(bH != dx) != 0 {
		bL = bH
		bM = dx
		goto k
	}
	bI = l1 + 1
	bJ = 8747972
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if C == 0 {
		bL = C
		bM = bK
		goto k
	}
	dy = 1
	if C == bK {
		bI = bI + dy
		bJ = bJ + dy
		goto V
	}
	bL = C
	bM = bK
k:
	if bL-bM == 0 {
		goto W
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dz = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if base.B2i32(bN == 0)|base.B2i32(bN != dz) != 0 {
		bR = bN
		bS = dz
		goto l
	}
	bO = l1 + 1
	bP = 8605903
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(bO))))
	if D == 0 {
		bR = D
		bS = bQ
		goto l
	}
	dA = 1
	if D == bQ {
		bO = bO + dA
		bP = bP + dA
		goto X
	}
	bR = D
	bS = bQ
l:
	if bR-bS != 0 {
		goto i
	}
	bT = l2
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = bT + 1
	bU = int32(*(*int8)(unsafe.Add(b, uint32(bT))))
	dB = bU & 255
	if base.B2i32(dB == 32)|base.B2i32(4294967290 < uint32(bU-14)) != 0 {
		bT = E
		goto Y
	}
	dC = 1
	switch dB - 43 {
	case 0:
		dD = dC
		goto m
	default:
	case 2:
		goto Z
	}
	dE = E - 1
	dF = bU
	dG = dC
aa:
	dH = 0
	dI = dF - 48
	if uint32(dI) <= 9 {
		goto ab
	}
	bW = dH
ac:
	if dG != 0 {
		goto ad
	}
	dO = bW
ae:
	eU = m.G0
	e = eU - 80
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+76)) = dO
	if l0 != 0 {
		goto af
	}
ag:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8605885)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 147, dP, dP)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bY = -2
n:
	m.G0 = e + 80
	c = bY
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
G:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8528402)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cd = 0
	m.StepsLeft = a - 1
	Fn11755(m, 4, 147, cd, cd)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 == 0 {
		c = H
		goto b
	}
a:
	m.StepsLeft = a
	return 0
ah:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8528402)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	dU = 0
	m.StepsLeft = a - 1
	Fn11755(m, 4, 118, dU, dU)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	c = -2
	goto b
I:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cg = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	if base.B2i32(P == 0)|base.B2i32(P != cg) != 0 {
		T = P
		U = cg
		goto o
	}
	Q = l2 + 1
	R = 8963552
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if j == 0 {
		T = j
		U = S
		goto o
	}
	ch = 1
	if j == S {
		Q = Q + ch
		R = R + ch
		goto ai
	}
	T = j
	U = S
o:
	if T-U == 0 {
		goto aj
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	ci = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
	if base.B2i32(V == 0)|base.B2i32(V != ci) != 0 {
		Z = V
		aa = ci
		goto p
	}
	W = l2 + 1
	X = 8696662
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if k == 0 {
		Z = k
		aa = Y
		goto p
	}
	cj = 1
	if k == Y {
		W = W + cj
		X = X + cj
		goto ak
	}
	Z = k
	aa = Y
p:
	if Z-aa == 0 {
		goto al
	}
	ck = 4
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cl = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if base.B2i32(ab == 0)|base.B2i32(ab != cl) != 0 {
		af = ab
		ag = cl
		goto q
	}
	ac = l2 + 1
	ad = 8564095
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if l == 0 {
		af = l
		ag = ae
		goto q
	}
	cm = 1
	if l == ae {
		ac = ac + cm
		ad = ad + cm
		goto am
	}
	af = l
	ag = ae
q:
	if af-ag == 0 {
		az = ck
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cn = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if base.B2i32(ah == 0)|base.B2i32(ah != cn) != 0 {
		al = ah
		am = cn
		goto s
	}
	ai = l2 + 1
	aj = 8563464
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if n == 0 {
		al = n
		am = ak
		goto s
	}
	co = 1
	if n == ak {
		ai = ai + co
		aj = aj + co
		goto an
	}
	al = n
	am = ak
s:
	if al-am == 0 {
		az = ck
		goto r
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cp = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	if base.B2i32(an == 0)|base.B2i32(an != cp) != 0 {
		ar = an
		as = cp
		goto t
	}
	ao = l2 + 1
	ap = 8965988
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if o == 0 {
		ar = o
		as = aq
		goto t
	}
	cq = 1
	if o == aq {
		ao = ao + cq
		ap = ap + cq
		goto ao
	}
	ar = o
	as = aq
t:
	if ar-as == 0 {
		goto ap
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cr = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if base.B2i32(at == 0)|base.B2i32(at != cr) != 0 {
		ax = at
		ay = cr
		goto u
	}
	au = l2 + 1
	av = 8477162
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if p == 0 {
		ax = p
		ay = aw
		goto u
	}
	cs = 1
	if p == aw {
		au = au + cs
		av = av + cs
		goto aq
	}
	ax = p
	ay = aw
u:
	if ax-ay != 0 {
		goto ah
	}
	az = 6
r:
	m.StepsLeft = a - 1
	d7 = Fn8715(m, l0, az)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	c = d7
	goto b
aj:
	m.StepsLeft = a - 1
	d1 = Fn8715(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = d1
	goto b
al:
	m.StepsLeft = a - 1
	d3 = Fn8715(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	c = d3
	goto b
ap:
	m.StepsLeft = a - 1
	d5 = Fn8715(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	c = d5
	goto b
K:
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cv = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if base.B2i32(aG == 0)|base.B2i32(aG != cv) != 0 {
		aK = aG
		aL = cv
		goto v
	}
	aH = l2 + 1
	aI = 8429823
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if r == 0 {
		aK = r
		aL = aJ
		goto v
	}
	cw = 1
	if r == aJ {
		aH = aH + cw
		aI = aI + cw
		goto ar
	}
	aK = r
	aL = aJ
v:
	if aK-aL == 0 {
		goto as
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cx = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	if base.B2i32(aM == 0)|base.B2i32(aM != cx) != 0 {
		aQ = aM
		aR = cx
		goto w
	}
	aN = l2 + 1
	aO = 8414038
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if s == 0 {
		aQ = s
		aR = aP
		goto w
	}
	cy = 1
	if s == aP {
		aN = aN + cy
		aO = aO + cy
		goto at
	}
	aQ = s
	aR = aP
w:
	if aQ-aR == 0 {
		goto au
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	cz = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	if base.B2i32(aS == 0)|base.B2i32(aS != cz) != 0 {
		aW = aS
		aX = cz
		goto x
	}
	aT = l2 + 1
	aU = 8564904
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if t == 0 {
		aW = t
		aX = aV
		goto x
	}
	cA = 1
	if t == aV {
		aT = aT + cA
		aU = aU + cA
		goto av
	}
	aW = t
	aX = aV
x:
	if aW-aX == 0 {
		goto aw
	}
	aY = l2
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = aY + 1
	aZ = int32(*(*int8)(unsafe.Add(b, uint32(aY))))
	cB = aZ & 255
	if base.B2i32(cB == 32)|base.B2i32(4294967290 < uint32(aZ-14)) != 0 {
		aY = u
		goto ax
	}
	cC = 1
	switch cB - 43 {
	case 0:
		cD = cC
		goto y
	default:
	case 2:
		goto ay
	}
	cE = u - 1
	cF = aZ
	cG = cC
az:
	cH = 0
	cI = cF - 48
	if uint32(cI) <= 9 {
		goto aA
	}
	a1 = cH
aB:
	if cG != 0 {
		goto aC
	}
	cO = a1
aD:
	m.StepsLeft = a - 1
	eh = Fn8721(m, l0, cO)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	c = eh
	goto b
as:
	m.StepsLeft = a - 1
	d9 = Fn8721(m, l0, -1)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	c = d9
	goto b
au:
	m.StepsLeft = a - 1
	eb = Fn8721(m, l0, -3)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c = eb
	goto b
aw:
	m.StepsLeft = a - 1
	ed = Fn8721(m, l0, -2)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c = ed
	goto b
y:
	ef = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	cE = u
	cF = ef
	cG = cD
	goto az
ay:
	cD = 0
	goto y
aA:
	a0 = cE + 1
	cJ = cI
	cK = cH
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = 10
	cM = cK*cL - cJ
	eg = int32(*(*int8)(unsafe.Add(b, uint32(a0))))
	cN = eg - 48
	if uint32(cN) < uint32(cL) {
		a0 = a0 + 1
		cJ = cN
		cK = cM
		goto aE
	}
	a1 = cM
	goto aB
aC:
	cO = 0 - a1
	goto aD
M:
	a8 = l2
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = a8 + 1
	a9 = int32(*(*int8)(unsafe.Add(b, uint32(a8))))
	cR = a9 & 255
	if base.B2i32(cR == 32)|base.B2i32(4294967290 < uint32(a9-14)) != 0 {
		a8 = w
		goto aF
	}
	cS = 1
	switch cR - 43 {
	case 0:
		cT = cS
		goto z
	default:
	case 2:
		goto aG
	}
	cU = w - 1
	cV = a9
	cW = cS
aH:
	cX = 0
	cY = cV - 48
	if uint32(cY) <= 9 {
		goto aI
	}
	bb = cX
aJ:
	if cW != 0 {
		goto aK
	}
	c4 = bb
aL:
	m.StepsLeft = a - 1
	el = Fn8722(m, l0, c4)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	c = el
	goto b
z:
	ej = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	cU = w
	cV = ej
	cW = cT
	goto aH
aG:
	cT = 0
	goto z
aI:
	ba = cU + 1
	cZ = cY
	c0 = cX
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = 10
	c2 = c0*c1 - cZ
	ek = int32(*(*int8)(unsafe.Add(b, uint32(ba))))
	c3 = ek - 48
	if uint32(c3) < uint32(c1) {
		ba = ba + 1
		cZ = c3
		c0 = c2
		goto aM
	}
	bb = c2
	goto aJ
aK:
	c4 = 0 - bb
	goto aL
O:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 0
	m.StepsLeft = a - 1
	en = Fn6569(m, f+12, l2)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		c = H
		goto b
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	ep = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ep != 0 {
		bi = c7
		goto A
	}
	m.StepsLeft = a - 1
	c8 = Fn6515(m, c7)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if c8 != 0 {
		bi = c8
		goto A
	}
	db = 0
aN:
	eu = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Fn6513(m, eu)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	c = db
	goto b
A:
	m.StepsLeft = a - 1
	c9 = Fn8439(m, l0, 6, 4, 4100, 0, bi)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	da = 0
	if es|base.B2i32(da < c9) == da {
		goto aO
	}
aP:
	db = c9
	goto aN
aO:
	m.StepsLeft = a - 1
	Fn6513(m, bi)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aP
Q:
	bp = l2
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = bp + 1
	bq = int32(*(*int8)(unsafe.Add(b, uint32(bp))))
	de = bq & 255
	if base.B2i32(de == 32)|base.B2i32(4294967290 < uint32(bq-14)) != 0 {
		bp = z
		goto aQ
	}
	df = 1
	switch de - 43 {
	case 0:
		dg = df
		goto B
	default:
	case 2:
		goto aR
	}
	dh = z - 1
	di = bq
	dj = df
aS:
	dk = 0
	dl = di - 48
	if uint32(dl) <= 9 {
		goto aT
	}
	bs = dk
aU:
	if dj != 0 {
		goto aV
	}
	dr = bs
aW:
	ey = m.G0
	d = ey - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = dr
	if l0 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8505880)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 147, ds, ds)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bu = -2
C:
	m.G0 = d + 80
	c = bu
	goto b
B:
	ew = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	dh = z
	di = ew
	dj = dg
	goto aS
aR:
	dg = 0
	goto B
aT:
	br = dh + 1
	dm = dl
	dn = dk
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	do = 10
	dp = dn*do - dm
	ex = int32(*(*int8)(unsafe.Add(b, uint32(br))))
	dq = ex - 48
	if uint32(dq) < uint32(do) {
		br = br + 1
		dm = dq
		dn = dp
		goto aZ
	}
	bs = dp
	goto aU
aV:
	dr = 0 - bs
	goto aW
a0:
	m.StepsLeft = a - 1
	eD = Fn8431(m, l0, 8905050)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	eF = Fn8431(m, l0, 8844427)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto D
	}
	bu = -1
	goto C
aX:
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ez&6 != 0 {
		goto a0
	}
	goto aY
D:
	g = d + 32
	*(*int64)(unsafe.Add(b, uint32(g)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(g))) = 8505978
	bt = d + 8
	*(*int32)(unsafe.Add(b, uint32(bt)+16)) = 0
	dV = 0
	*(*int64)(unsafe.Add(b, uint32(bt)+8)) = dV
	*(*int64)(unsafe.Add(b, uint32(bt))) = dV
	eH = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+68)) = eH
	fd = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*int64)(unsafe.Add(b, uint32(d)+60)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(d)+52)) = fe
	m.StepsLeft = a - 1
	eI = Fn8435(m, l0, g)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bu = eI
	goto C
S:
	m.StepsLeft = a - 1
	eK = Fn8443(m, l0, 51184, 4101, l2)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	c = eK
	goto b
i:
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dQ = int32(*(*uint8)(unsafe.Add(b, _consts[73])))
	if base.B2i32(bZ == 0)|base.B2i32(bZ != dQ) != 0 {
		b3 = bZ
		b4 = dQ
		goto E
	}
	b0 = l1 + 1
	b1 = 8747960
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(b0))))
	if F == 0 {
		b3 = F
		b4 = b2
		goto E
	}
	dR = 1
	if F == b2 {
		b0 = b0 + dR
		b1 = b1 + dR
		goto a1
	}
	b3 = F
	b4 = b2
E:
	if b3-b4 == 0 {
		goto a2
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	dS = int32(*(*uint8)(unsafe.Add(b, _consts[74])))
	if base.B2i32(b5 == 0)|base.B2i32(b5 != dS) != 0 {
		b9 = b5
		ca = dS
		goto F
	}
	b6 = l1 + 1
	b7 = 8624178
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if G == 0 {
		b9 = G
		ca = b8
		goto F
	}
	dT = 1
	if G == b8 {
		b6 = b6 + dT
		b7 = b7 + dT
		goto a3
	}
	b9 = G
	ca = b8
F:
	if b9-ca != 0 {
		c = -2
		goto b
	}
	m.StepsLeft = a - 1
	cb = Fn6317(m, l2, f+8)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if cb == 0 {
		goto a4
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	cc = Fn8720(m, l0, cb, e7)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if 0 < cc {
		c = cc
		goto b
	}
	m.StepsLeft = a - 1
	Fn11761(m, cb, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	c = cc
	goto b
U:
	m.StepsLeft = a - 1
	eO = Fn8443(m, l0, 4, 4101, l2)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c = eO
	goto b
W:
	m.StepsLeft = a - 1
	eQ = Fn8443(m, l0, 4, 1, l2)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	c = eQ
	goto b
m:
	eS = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	dE = E
	dF = eS
	dG = dD
	goto aa
Z:
	dD = 0
	goto m
ab:
	bV = dE + 1
	dJ = dI
	dK = dH
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dL = 10
	dM = dK*dL - dJ
	eT = int32(*(*int8)(unsafe.Add(b, uint32(bV))))
	dN = eT - 48
	if uint32(dN) < uint32(dL) {
		bV = bV + 1
		dJ = dN
		dK = dM
		goto a5
	}
	bW = dM
	goto ac
ad:
	dO = 0 - bW
	goto ae
a6:
	m.StepsLeft = a - 1
	eZ = Fn8431(m, l0, 8844427)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		bY = -1
		goto n
	}
	h = e + 32
	*(*int64)(unsafe.Add(b, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = e + 76
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(h))) = 8605961
	bX = e + 12
	*(*int32)(unsafe.Add(b, uint32(bX)+16)) = 0
	dW = 0
	*(*int64)(unsafe.Add(b, uint32(bX)+8)) = dW
	*(*int64)(unsafe.Add(b, uint32(bX))) = dW
	e1 = *(*int32)(unsafe.Add(b, uint32(e)+28))
	*(*int32)(unsafe.Add(b, uint32(e)+68)) = e1
	ff = *(*int64)(unsafe.Add(b, uint32(e)+20))
	*(*int64)(unsafe.Add(b, uint32(e)+60)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(e)+12))
	*(*int64)(unsafe.Add(b, uint32(e)+52)) = fg
	m.StepsLeft = a - 1
	e2 = Fn8435(m, l0, h)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bY = e2
	goto n
af:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if eV&6 != 0 {
		goto a6
	}
	goto ag
a2:
	m.StepsLeft = a - 1
	e4 = Fn8443(m, l0, 1536, 4105, l2)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	c = e4
	goto b
a4:
	c = 0
	goto b
}
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = Fn11760(m, a7, W<<(uint(V)%32), 9076928, 0)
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
	aw = Fn11760(m, bu, av<<(uint(au)%32), 9076928, at)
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
func Fn9723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn9724(m, l0, l3)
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
	c = Fn8670(m, n)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666258)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, J, K, K)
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
	Fn6422(m, l1, l2)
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
	Fn11763(m, aa, Z, 9076928, 0)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666258)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 114, E, E)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666258)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 150, F, F)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666258)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 105, G, G)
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
	*(*int32)(unsafe.Add(b, uint32(o))) = 8663011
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
	av = Fn8675(m, n, o)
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
	ax = Fn8672(m, n, at, as)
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
	aA = Fn8673(m, n, l1, 0, az)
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
	k = Fn11758(m, c, 9076928, 0)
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
	g = Fn8669(m, N)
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
	aR = Fn8672(m, g, U, y)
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
	aT = Fn8672(m, g, P, Q)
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
	aX = Fn8672(m, g, R, S)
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
	a1 = Fn8673(m, g, k, 0, c)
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
	Fn7030(m, g)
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
	h = Fn8669(m, N)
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
	a7 = Fn8672(m, h, U, y)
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
	a9 = Fn8672(m, h, P, Q)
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
	bd = Fn8672(m, h, R, S)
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
	bh = Fn8673(m, h, k, 0, c)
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
	Fn7030(m, h)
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
	Fn7030(m, d)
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
	aP = Fn8672(m, g, k, x)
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
	aV = Fn8672(m, g, j+11, 1)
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
	aZ = Fn8672(m, g, j+12, 4)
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
	a5 = Fn8672(m, h, k, c)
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
	bb = Fn8672(m, h, j+11, 1)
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
	bf = Fn8672(m, h, j+12, 4)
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
func Fn9764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 185, B, B)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 181, y, y)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 195, z, z)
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
	t = Fn9770(m, l0, c+8, w, s, r, l2)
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
	ai = 10933152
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
	Fn9771(m, l0, by, t)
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
	bE = Fn24361(m, 0, ar, k+8)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 192, A, A)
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
	O = Fn11567(m, N, 6)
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
	q = Fn11757(m, p, 9076928, 0)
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
	Fn11761(m, q, 9076928, 0)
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
	Y = *(*int32)(unsafe.Add(a, _consts[75]))
	if Y != 0 {
		aa = Y
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[76]))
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 190, ac, ac)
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
	v = Fn11757(m, g, 9076928, 0)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 190, G, G)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 190, E, E)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 190, F, F)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 189, ah, ah)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8675965)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 188, aj, aj)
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
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[78]))
	if ap == 0 {
		goto P
	}
	aq = ap
	goto O
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	em = Fn7267(m, l0)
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
	i = Fn6267(m, 1)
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
	Fn7264(m, e0, k+12, k+8)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	c = Fn11758(m, 100, 9076928, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8879117
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8835106
	*(*int32)(unsafe.Add(a, uint32(c))) = 8433710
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
	s = Fn6442(m, fq)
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
	j = Fn6267(m, 1)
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
	fu = Fn7283(m, s, l0, ft, j)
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
	Fn6513(m, R)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6446(m, Q)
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
	d4 = 8623073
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
	bM = 8697067
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
n:
	m.StepsLeft = b - 1
	Fn6285(m, c)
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
	d8 = Fn7266(m, l0, x+12)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412669)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 117, bN, bN)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412669)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 120, bO, bO)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412669)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bP = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 126, bP, bP)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412669)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 103, bQ, bQ)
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
	et = Fn7268(m, l0, bW)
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
	er = Fn7269(m, l0, bW, h+8)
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
	Fn6513(m, i)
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
	eR = Fn6530(m, d, 57121464)
	a = m.M
	b = m.StepsLeft
	if eR < 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	eS = Fn6530(m, d, J)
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
	eA = Fn6471(m, i, 57121464, ez)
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
	bA = 9076928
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
	Fn6743(m, bB, 8682095, e5, bC)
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
	Fn6743(m, bB, 8688730, e7, bC)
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
	Fn6743(m, bB, 8801833, e9, bC)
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
	Fn6743(m, bE, 8682095, ff, bF)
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
	Fn6743(m, bE, 8688730, fh, bF)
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
	Fn6743(m, bE, 8801833, fj, bF)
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
	d4 = 8481190
	goto S
T:
	bJ = g + 12
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 0
	m.StepsLeft = b - 1
	Fn6743(m, bJ, 8682095, fE, bK)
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
	Fn6743(m, bJ, 8688730, fG, bK)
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
	Fn6743(m, bJ, 8801833, fI, bK)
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
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn10649(m, l3, l4, l0+8, bf, bg, c, c+1036)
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
	bC = Fn10648(m, n, aR, c+1072, B, t, aS)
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
	Fn6422(m, f, 32)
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
	Fn6422(m, c+1072, 49)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+1040, 32)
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
	Fn6422(m, c, 1024)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, am, 8625422)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 128, an, an)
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
	bJ = Fn10227(m, n, aY, aR, f, B, O, f)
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
	Fn11763(m, o, al, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	v = h
	goto d
}
func Fn12827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[79]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[79]))))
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
	W = *(*int32)(unsafe.Add(a, _consts[80]))
	if W != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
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
	S = Fn12250(m, c, l1, base.I64_extend_i32_u(r))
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
	Fn12288(m, l0, 8524321, h)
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
	U = Fn12249(m, c, 36)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = U
	goto u
t:
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	A = m.T0[X].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(Z) <= 35 {
		goto y
	}
z:
	C = *(*int64)(unsafe.Add(a, _consts[84]))
	if C <= 0 {
		goto k
	}
	D = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	E = base.I64_extend_i32_s(A)
	if C-E <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
k:
	aa = *(*int32)(unsafe.Add(a, _consts[81]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	t = ad + af
	*(*int32)(unsafe.Add(a, _consts[85])) = t
	ag = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(ag) < uint32(t) {
		goto B
	}
C:
	ah = 57636696
	ai = *(*int32)(unsafe.Add(a, _consts[89]))
	u = ai + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = u
	aj = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(aj) < uint32(u) {
		goto D
	}
E:
	e = s
	goto j
y:
	*(*int32)(unsafe.Add(a, _consts[83])) = 36
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
	F = *(*int64)(unsafe.Add(a, _consts[91]))
	if base.B2i32(F == 0)|base.B2i32(D < F-E) != 0 {
		goto k
	}
	d = g
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[88])) = t
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[90])) = u
	goto E
p:
	m.StepsLeft = b - 1
	Fn12668(m, c, l2)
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
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
	if aw != 0 {
		goto I
	}
J:
	aE = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn12229(m, c, l2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = l1
	goto c
I:
	ax = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 57636660
	aB = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aB - ay
	aC = 57636696
	aD = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aD - 1
	goto J
i:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if aL != 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	if aN != 0 {
		goto L
	}
M:
	aV = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn12229(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
L:
	aO = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 57636660
	aS = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aS - aP
	aT = 57636696
	aU = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aU - 1
	goto M
}
func Fn13038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Z = Fn12935(m, o)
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
	cH = Fn13058(m, h+12, cG)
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
		aB = 8867501
		goto q
	case 3:
		goto N
	case 4:
		goto O
	default:
	}
k:
	m.StepsLeft = b - 1
	bO = Fn12452(m, l0, o)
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
	af = Fn12935(m, b3)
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
	aK = Fn12935(m, s)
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
	b1 = Fn13057(m, b0)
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
	aY = Fn12935(m, t)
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
	b7 = Fn13057(m, b6)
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
	bd = Fn12935(m, u)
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
	cd = Fn13057(m, cc)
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
	bL = Fn24553(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bM = Fn24553(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn12584(m, X, bK, base.I64_extend_i32_u(bL)+base.I64_extend_i32_u(bM)+2)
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
	cC = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[93])))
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
	cx = Fn13058(m, h+12, cw)
	a = m.M
	b = m.StepsLeft
	d = cx
	goto a
a2:
	d = 8857498
	goto a
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	cA = Fn24553(m, bB)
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
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[79]))))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[94])))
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
	Fn12866(m, X, c, cQ)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto l
	}
	goto r
	goto r
}
func Fn13120(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))))
	if v == L {
		goto y
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[79]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[79]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[96]))))
	if w != N {
		goto A
	}
	if w != 0 {
		goto h
	}
	p = 11134696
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
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7905
	if R == S {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn12414(m, f+4, R)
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
	aD = Fn12933(m, aA, f+4, aC, 1)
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
	p = 11134688
	goto c
H:
	n = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[97]))))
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[79]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[79]))))
	if aM == aN {
		goto h
	}
	goto H
K:
	p = 11134704
	goto c
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[79]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[79]))))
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[98]))))
	if y != P {
		goto N
	}
	if y == 0 {
		p = 11134712
		goto c
	}
k:
	o = o + 1
	goto M
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[79]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[79]))))
	if aQ != aR {
		d = c
		goto a
	}
	goto k
	goto k
}
func Fn13167(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12364(m, l0)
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
	Fn12347(m, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12347(m, E)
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
	aD = Fn12354(m, s, 1)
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
	aJ = Fn12354(m, f, 1)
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
	c = Fn12359(m, u)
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
	d = Fn12359(m, ba)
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
	aM = Fn12350(m, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	aP = Fn12350(m, aO)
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
	aT = Fn12242(m, u, 1)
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
	aX = Fn12242(m, B, 1)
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
	Fn12364(m, l0)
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
	a3 = Fn12242(m, c, 1)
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
	a8 = Fn12354(m, c, 1)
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
	bf = Fn12242(m, d, 1)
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
	Fn12364(m, l0)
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
	Fn12364(m, l0)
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
	bl = Fn12354(m, d, 1)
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
	Fn12291(m, L, N)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn13226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mw, xd, z, mx, my, mz, eO, o, c, bn, xe, mA, eP, xf, mB, xg int32
	var xh, mC, eQ, xi, xj, xk, mD, cD, mE, xl, mF, xm, xn, xo, xp, xq int32
	var mG, xr, mH, xs, mI, mJ, xt, xu, xv, eR, eS, xw, eT, mK, eU, xx int32
	var mL, mM, eV, xy, eW, cE, mN, xz, xA, mO, xB, xC, eX, mP, xD, xE int32
	var xF, mQ, mR, mS, cF, eY, xG, xH, xI, eZ, e0, xJ, xK, mT, mU, xL int32
	var xM, mV, e1, mW, xN, e2, e3, mX, xO, xP, e4, xQ, xR, cG, bo, bp int32
	var mY, mZ, xS, m0, e5, bq, m1, e6, e7, e8, e9, m2, fa, m3, br, m4 int32
	var m5, m6, xT, fb, fc, bs, xU, fd, xV, xW, fe, ff, cH, fg, p, d int32
	var bt, xX, m7, fh, xY, m8, xZ, x0, m9, fi, x1, x2, x3, na, cI, nb int32
	var x4, nc, x5, x6, x7, x8, x9, nd, ya, ne, yb, nf, ng, yc, yd, ye int32
	var fj, fk, yf, fl, nh, fm, yg, ni, nj, fn, yh, fo, cJ, nk, yi, yj int32
	var nl, yk, yl, fp, nm, ym, yn, yo, nn, no, np, cK, fq, yp, yq, yr int32
	var fr, fs, ys, yt, nq, nr, yu, yv, ns, ft, nt, yw, fu, fv, nu, yx int32
	var yy, fw, yz, yA, cL, bu, bv, nv, nw, yB, nx, fx, bw, ny, fy, fz int32
	var fA, fB, nz, fC, nA, bx, nB, nC, nD, yC, fD, fE, by, yD, fF, yE int32
	var yF, fG, cM, nE, fH, cN, fI, fJ, bz, cO, yG, nF, nG, fK, q, e int32
	var bA, yH, nH, fL, yI, nI, yJ, yK, nJ, fM, yL, yM, yN, nK, cP, nL int32
	var yO, nM, yP, yQ, yR, yS, yT, nN, yU, nO, yV, nP, nQ, yW, yX, yY int32
	var fN, fO, yZ, fP, nR, fQ, y0, nS, nT, fR, y1, fS, cQ, nU, y2, y3 int32
	var nV, y4, y5, fT, nW, y6, y7, y8, nX, nY, nZ, cR, fU, y9, za, zb int32
	var fV, fW, zc, zd, n0, n1, ze, zf, n2, fX, n3, zg, fY, fZ, n4, zh int32
	var zi, f0, zj, zk, cS, bB, bC, n5, n6, zl, n7, f1, bD, n8, f2, f3 int32
	var f4, f5, n9, f6, oa, bE, ob, oc, od, zm, f7, f8, bF, zn, f9, zo int32
	var zp, ga, oe, cT, gb, r, f, bG, zq, of, gc, zr, og, zs, zt, oh int32
	var gd, zu, zv, zw, oi, cU, oj, zx, ok, zy, zz, zA, zB, zC, ol, zD int32
	var om, zE, on, oo, zF, zG, zH, ge, gf, zI, gg, op, gh, zJ, oq, or int32
	var gi, zK, gj, cV, os, zL, zM, ot, zN, zO, gk, ou, zP, zQ, zR, ov int32
	var ow, ox, cW, gl, zS, zT, zU, gm, gn, zV, zW, oy, oz, zX, zY, oA int32
	var gp, oB, zZ, gq, gr, oC, z0, z1, gs, z2, z3, cX, bH, bI, oD, oE int32
	var z4, oF, gt, bJ, oG, gu, gv, gw, gx, oH, gy, oI, bK, oJ, oK, oL int32
	var z5, gz, gA, bL, z6, gB, z7, z8, gC, oM, cY, gD, oN, cZ, oO, s int32
	var g, bM, z9, oP, gE, Aa, oQ, Ab, Ac, oR, gF, Ad, Ae, Af, oS, c0 int32
	var oT, Ag, oU, Ah, Ai, Aj, Ak, Al, oV, Am, oW, An, oX, oY, Ao, Ap int32
	var Aq, gG, gH, Ar, gI, oZ, gJ, As, o0, o1, gK, At, gL, c1, o2, Au int32
	var Av, o3, Aw, Ax, gM, o4, Ay, Az, AA, o5, o6, o7, c2, gN, AB, AC int32
	var AD, gO, gP, AE, AF, o8, o9, AG, AH, pa, gQ, pb, AI, gR, gS, pc int32
	var AJ, AK, gT, AL, AM, c3, bN, bO, pd, pe, AN, pf, gU, bP, pg, gV int32
	var gW, gX, gY, ph, gZ, pi, bQ, pj, pk, pl, AO, g0, g1, bR, AP, g2 int32
	var AQ, AR, AS, g3, g4, AT, pm, g5, t, h, bS, AU, pn, g6, AV, po int32
	var AW, AX, pp, g7, AY, AZ, A0, pq, c4, pr, A1, ps, A2, A3, A4, A5 int32
	var A6, pt, A7, pu, A8, pv, pw, A9, Ba, Bb, g8, g9, Bc, ha, px, hb int32
	var Bd, py, pz, hc, Be, hd, c5, pA, Bf, Bg, pB, Bh, Bi, he, pC, Bj int32
	var Bk, Bl, pD, pE, pF, c6, hf, Bm, Bn, Bo, hg, hh, Bp, Bq, pG, pH int32
	var Br, Bs, pI, hi, pJ, Bt, hj, hk, pK, Bu, Bv, hl, Bw, Bx, c7, bT int32
	var bU, pL, pM, By, pN, hm, bV, pO, hn, ho, hp, hq, pP, hr, pQ, bW int32
	var pR, pS, pT, Bz, hs, ht, bX, BA, hu, BB, BC, hv, pU, c8, hw, u int32
	var i, bY, BD, pV, hx, BE, pW, BF, BG, pX, hy, BH, BI, BJ, pY, c9 int32
	var pZ, BK, p0, BL, BM, BN, BO, BP, p1, BQ, p2, BR, p3, p4, BS, BT int32
	var BU, hz, hA, BV, hB, p5, hC, BW, p6, p7, hD, BX, hE, da, p8, BY int32
	var BZ, p9, B0, B1, hF, qa, B2, B3, B4, qb, qc, qd, db, hG, B5, B6 int32
	var B7, hH, hI, B8, B9, qe, qf, Ca, Cb, qg, hJ, qh, Cc, hK, hL, qi int32
	var Cd, Ce, hM, Cf, Cg, dc, bZ, b0, qj, qk, Ch, ql, hN, b1, qm, hO int32
	var hP, hQ, hR, qn, hS, qo, b2, qp, qq, qr, Ci, hT, hU, b3, Cj, hV int32
	var Ck, Cl, hW, qs, dd, hX, hY, qt, de, qu, hZ, h0, v, j, b4, Cm int32
	var qv, h1, Cn, qw, Co, Cp, qx, h2, Cq, Cr, Cs, qy, df, qz, Ct, qA int32
	var Cu, Cv, Cw, Cx, Cy, qB, Cz, qC, CA, qD, qE, CB, CC, CD, h3, h4 int32
	var CE, h5, qF, h6, CF, qG, qH, h7, CG, h8, dg, qI, CH, CI, qJ, CJ int32
	var CK, h9, qK, CL, CM, CN, qL, qM, qN, dh, ia, CO, CP, CQ, ib, ic int32
	var CR, CS, qO, qP, CT, CU, qQ, id, qR, CV, ie, ig, qS, CW, CX, ih int32
	var CY, CZ, di, b5, b6, qT, qU, C0, qV, ii, b7, qW, ij, ik, il, im int32
	var qX, in, qY, b8, qZ, q0, q1, C1, io, ip, b9, C2, iq, C3, C4, ir int32
	var is, dj, it, w, k, ca, C5, q2, iu, C6, q3, C7, C8, q4, iv, C9 int32
	var Da, Db, q5, dk, q6, Dc, q7, Dd, De, Df, Dg, Dh, q8, Di, q9, Dj int32
	var ra, rb, Dk, Dl, Dm, iw, ix, Dn, iy, rc, iz, Do, rd, re, iA, Dp int32
	var iB, dl, rf, Dq, Dr, rg, Ds, Dt, iC, rh, Du, Dv, Dw, ri, rj, rk int32
	var dm, iD, Dx, Dy, Dz, iE, iF, DA, DB, rl, rm, DC, DD, rn, iG, ro int32
	var DE, iH, iI, rp, DF, DG, iJ, DH, DI, dn, cb, cc, rq, rr, DJ, rs int32
	var iK, cd, rt, iL, iM, iN, iO, ru, iP, rv, ce, rw, rx, ry, DK, iQ int32
	var iR, cf, DL, iS, DM, DN, iT, rz, iU, do, rA, A, iV, rB, rC, rD int32
	var rE, iW, x, l, cg, DO, rF, iX, DP, rG, DQ, DR, rH, iY, DS, DT int32
	var DU, rI, dp, rJ, DV, rK, DW, DX, DY, DZ, D0, rL, D1, rM, D2, rN int32
	var rO, D3, D4, D5, iZ, i0, D6, i1, rP, i2, D7, rQ, rR, i3, D8, i4 int32
	var dq, rS, D9, Ea, rT, Eb, Ec, i5, rU, Ed, Ee, Ef, rV, rW, rX, dr int32
	var i6, Eg, Eh, Ei, i7, i8, Ej, Ek, rY, rZ, El, Em, r0, i9, r1, En int32
	var ja, jb, r2, Eo, Ep, jc, Eq, Er, ds, ch, ci, r3, r4, Es, r5, jd int32
	var cj, r6, je, jf, jg, jh, r7, ji, r8, ck, r9, sa, sb, Et, jj, jk int32
	var cl, Eu, jl, Ev, Ew, sc, jm, jn, dt, y, n, cm, Ex, sd, jo, Ey int32
	var se, Ez, EA, sf, jp, EB, EC, ED, sg, du, sh, EE, si, EF, EG, EH int32
	var EI, EJ, sj, EK, sk, EL, sl, sm, EM, EN, EO, jq, jr, EP, js, sn int32
	var jt, EQ, so, sp, ju, ER, jv, dv, sq, ES, ET, sr, EU, EV, jw, ss int32
	var EW, EX, EY, st, su, sv, dw, jx, EZ, E0, E1, jy, jz, E2, E3, sw int32
	var sx, E4, E5, sy, jA, sz, E6, jB, jC, sA, E7, E8, jD, E9, Fa, dx int32
	var cn, co, sB, sC, Fb, sD, jE, cp, sE, jF, jG, jH, jI, sF, jJ, sG int32
	var cq, sH, sI, sJ, Fc, jK, jL, cr, Fd, jM, Fe, Ff, jN, sK, jO, dy int32
	var sL int32
	var dz, cs, sM, sN, jP, sO, dA, sP, sQ, jQ, dB, sR, jR, jS, jT, sS int64
	var sT, sU, Y, aF, jU, sV, sW, sX, jV, jW, dC, jX, sY, sZ, N, Fg int64
	var Fh, Fi, Fj, s0, s1, s2, dD, s3, jY, s4, s5, Z, s6, s7, dE, jZ int64
	var j0, s8, j1, aG, j2, aa, s9, ta, aH, dF, j3, aI, B, dG, ct, tb int64
	var tc, j4, td, dH, te, tf, j5, dI, tg, j6, j7, j8, th, ti, tj, ab int64
	var aJ, j9, tk, tl, tm, ka, kb, dJ, kc, tn, to, O, Fk, Fl, Fm, Fn int64
	var tp, tq, tr, dK, ts, kd, tt, tu, ac, tv, tw, dL, ke, kf, tx, kg int64
	var aK, kh, ad, ty, tz, aL, dM, ki, aM, C, dN, cu, tA, tB, kj, tC int64
	var dO, tD, tE, kk, dP, tF, kl, km, kn, tG, tH, tI, ae, aN, ko, tJ int64
	var tK, tL, kp, kq, dQ, kr, tM, tN, P, Fo, Fp, Fq, Fr, tO, tP, tQ int64
	var dR, tR, ks, tS, tT, af, tU, tV, dS, kt, ku, tW, kv, aO, kw, ag int64
	var tX, tY, aP, dT, kx, aQ, D, dU, cv, tZ, t0, ky, t1, dV, t2, t3 int64
	var kz, dW, t4, kA, kB, kC, t5, t6, t7, ah, aR, kD, t8, t9, ua, kE int64
	var kF, dX, kG, ub, uc, Q, Fs, Ft, Fu, Fv, ud, ue, uf, dY, ug, kH int64
	var uh, ui, ai, uj, uk, dZ, kI, kJ, ul, kK, aS, kL, aj, um, un, aT int64
	var d0, kM, aU, E, d1, cw, uo, up, kN, uq, d2, ur, us, kO, d3, ut int64
	var kP, kQ, kR, uu, uv, uw, ak, aV, kS, ux, uy, uz, kT, kU, d4, kV int64
	var uA, uB, R, Fw, Fx, Fy, Fz, uC, uD, uE, d5, uF, kW, uG, uH, al int64
	var uI, uJ, d6, kX, kY, uK, kZ, aW, k0, am, uL, uM, aX, d7, k1, aY int64
	var F, d8, cx, uN, uO, k2, uP, d9, uQ, uR, k3, ea, uS, k4, k5, k6 int64
	var uT, uU, uV, an, aZ, k7, uW, uX, uY, k8, k9, eb, la, uZ, u0, S int64
	var FA, FB, FC, FD, u1, u2, u3, ec, u4, lb, u5, u6, ao, u7, u8, ed int64
	var lc, ld, u9, le, a0, lf, ap, va, vb, a1, ee, lg, a2, G, ef, cy int64
	var vc, vd, lh, ve, eg, vf, vg, li, eh, vh, lj, lk, ll, vi, vj, vk int64
	var aq, a3, lm, vl, vm, vn, ln, lo, ei, lp, vo, vp, T, FE, FF, FG int64
	var FH, vq, vr, vs, ej, vt, lq, vu, vv, ar, vw, vx, ek, lr, ls, vy int64
	var lt, a4, lu, as, vz, vA, a5, el, lv, a6, H, em, cz, vB, vC, lw int64
	var vD, en, vE, vF, lx, eo, vG, ly, lz, lA, vH, vI, vJ, at, a7, lB int64
	var vK, vL, vM, lC, lD, ep, lE, vN, vO, U, FI, FJ, FK, FL, vP, vQ int64
	var vR, eq, vS, lF, vT, vU, au, vV, vW, er, lG, lH, vX, lI, a8, lJ int64
	var av, vY, vZ, a9, es, lK, ba, I, et, cA, v0, v1, lL, v2, eu, v3 int64
	var v4, lM, ev, v5, lN, lO, lP, v6, v7, v8, aw, bb, lQ, v9, wa, wb int64
	var lR, lS, ew, lT, wc, wd, V, FM, FN, FO, FP, we, wf, wg, ex, wh int64
	var lU, wi, wj, ax, wk, wl, ey, lV, lW, wm, lX, bc, lY, ay, wn, wo int64
	var bd, ez, lZ, be, J, eA, cB, wp, wq, l2, wr, eB, ws, wt, l3, eC int64
	var wu, l4, l5, l6, wv, ww, wx, az, bf, l7, wy, wz, wA, l8, l9, eD int64
	var ma, wB, wC, W, FQ, FR, FS, FT, wD, wE, wF, eE, wG, mb, wH, wI int64
	var aA, wJ, wK, eF, mc, md, wL, me, bg, mf, aB, wM, wN, bh, eG, mg int64
	var bi, K, eH, cC, wO, wP, mh, wQ, eI, wR, wS, mi, eJ, wT, mj, mk int64
	var ml, wU, wV, wW, aC, bj, mm, wX, wY, wZ, mn, mo, eK, mp, w0, w1 int64
	var X, FU, FV, FW, FX, w2, w3, w4, eL, w5, mq, w6, w7, aD, w8, w9 int64
	var eM, mr, ms, xa, mt, bk, mu, aE, xb, xc, bl, eN, mv, bm, L int64
	_ = yG
	mw = 0
	xd = m.G0
	z = xd - 16
	m.G0 = z
	if l1 == 133 {
		goto c2
	}
	bz = l1
	cO = mw
c3:
	yG = base.B2i32(bz != 126)
	if bz != 126 {
		hY = cO
		goto bm
	}
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = nF
	nG = l0 + cO
	fK = nF
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = fK + nG
	e = z + 12
	dN = 0
	cu = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[99]))))
	switch yH {
	case 0:
		goto c5
	case 1:
		goto c6
	case 2, 27:
		af = cu
		goto I
	case 3:
		goto bn
	case 4, 5:
		goto c7
	case 6:
		goto c8
	case 7:
		goto c9
	case 8:
		goto da
	case 9:
		goto db
	case 10:
		goto dc
	case 11:
		goto dd
	case 12:
		goto de
	case 13:
		goto df
	case 14:
		goto dg
	case 15:
		goto dh
	case 16:
		goto di
	case 17:
		goto dj
	case 18:
		goto dk
	case 19:
		goto dl
	case 20:
		goto dm
	case 21:
		goto dn
	case 22:
		goto do
	case 23:
		goto dp
	case 24:
		goto dq
	case 25:
		goto dr
	case 26:
		goto ds
	default:
	case 29:
		goto dt
	case 30:
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
a:
	aP = 1
ae:
	D = aP
l:
	ga = fK + base.I32_wrap_i64(D)
	oe = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if oe&-2 == 184 {
		fK = ga
		goto c4
	}
	if oe != 22 {
		gD = ga
		goto bo
	}
	cT = 1
	gb = ga
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = gb + nG
	f = z + 12
	dU = 0
	cv = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[99]))))
	switch zq {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2, 27:
		ai = cv
		goto J
	case 3:
		goto bp
	case 4, 5:
		goto dy
	case 6:
		goto dz
	case 7:
		goto dA
	case 8:
		goto dB
	case 9:
		goto dC
	case 10:
		goto dD
	case 11:
		goto dE
	case 12:
		goto dF
	case 13:
		goto dG
	case 14:
		goto dH
	case 15:
		goto dI
	case 16:
		goto dJ
	case 17:
		goto dK
	case 18:
		goto dL
	case 19:
		goto dM
	case 20:
		goto dN
	case 21:
		goto dO
	case 22:
		goto dP
	case 23:
		goto dQ
	case 24:
		goto dR
	case 25:
		goto dS
	case 26:
		goto dT
	default:
	case 29:
		goto dU
	case 30:
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
b:
	aT = 1
af:
	E = aT
m:
	gC = gb + base.I32_wrap_i64(E)
	oM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch oM - 22 {
	case 0:
		goto dW
	case 1:
		goto dX
	default:
	}
	if oM != 186 {
		cY = cT
		goto aW
	}
	gD = gC
bo:
	oN = gD + cO
	cZ = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = oO
	s = cZ + (l0 + oN)
	g = z + 12
	d1 = 0
	cw = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[99]))))
	switch z9 {
	case 0:
		goto dZ
	case 1:
		goto d0
	case 2, 27:
		al = cw
		goto K
	case 3:
		goto bq
	case 4, 5:
		goto d1
	case 6:
		goto d2
	case 7:
		goto d3
	case 8:
		goto d4
	case 9:
		goto d5
	case 10:
		goto d6
	case 11:
		goto d7
	case 12:
		goto d8
	case 13:
		goto d9
	case 14:
		goto ea
	case 15:
		goto eb
	case 16:
		goto ec
	case 17:
		goto ed
	case 18:
		goto ee
	case 19:
		goto ef
	case 20:
		goto eg
	case 21:
		goto eh
	case 22:
		goto ei
	case 23:
		goto ej
	case 24:
		goto ek
	case 25:
		goto el
	case 26:
		goto em
	default:
	case 29:
		goto en
	case 30:
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
c:
	aX = 1
ag:
	F = aX
n:
	AS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 4294967293 < uint32(AS-186) {
		cZ = base.I32_wrap_i64(F) + cZ
		goto dY
	}
	g3 = oN + cZ
	g4 = l0 + g3
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	if AT != 40 {
		hY = g3
		goto bm
	}
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = pm
	g5 = pm
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = g5 + g4
	h = z + 12
	d8 = 0
	cx = 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[99]))))
	switch AU {
	case 0:
		goto eq
	case 1:
		goto er
	case 2, 27:
		ao = cx
		goto L
	case 3:
		goto br
	case 4, 5:
		goto es
	case 6:
		goto et
	case 7:
		goto eu
	case 8:
		goto ev
	case 9:
		goto ew
	case 10:
		goto ex
	case 11:
		goto ey
	case 12:
		goto ez
	case 13:
		goto eA
	case 14:
		goto eB
	case 15:
		goto eC
	case 16:
		goto eD
	case 17:
		goto eE
	case 18:
		goto eF
	case 19:
		goto eG
	case 20:
		goto eH
	case 21:
		goto eI
	case 22:
		goto eJ
	case 23:
		goto eK
	case 24:
		goto eL
	case 25:
		goto eM
	case 26:
		goto eN
	default:
	case 29:
		goto eO
	case 30:
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
d:
	a1 = 1
ah:
	G = a1
o:
	hv = g5 + base.I32_wrap_i64(G)
	pU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if pU&-2 == 184 {
		g5 = hv
		goto ep
	}
	if pU != 22 {
		hX = hv
		goto bs
	}
	c8 = 1
	hw = hv
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = hw + g4
	i = z + 12
	ef = 0
	cy = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[99]))))
	switch BD {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2, 27:
		ar = cy
		goto M
	case 3:
		goto bt
	case 4, 5:
		goto eT
	case 6:
		goto eU
	case 7:
		goto eV
	case 8:
		goto eW
	case 9:
		goto eX
	case 10:
		goto eY
	case 11:
		goto eZ
	case 12:
		goto e0
	case 13:
		goto e1
	case 14:
		goto e2
	case 15:
		goto e3
	case 16:
		goto e4
	case 17:
		goto e5
	case 18:
		goto e6
	case 19:
		goto e7
	case 20:
		goto e8
	case 21:
		goto e9
	case 22:
		goto fa
	case 23:
		goto fb
	case 24:
		goto fc
	case 25:
		goto fd
	case 26:
		goto fe
	default:
	case 29:
		goto ff
	case 30:
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
e:
	a5 = 1
ai:
	H = a5
p:
	hW = hw + base.I32_wrap_i64(H)
	qs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch qs - 22 {
	case 0:
		goto fh
	case 1:
		goto fi
	default:
	}
	if qs != 186 {
		dd = c8
		goto aX
	}
	hX = hW
bs:
	hY = hX + g3
bm:
	qt = 0
	de = hY
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = qu
	hZ = l0 + de
	h0 = qu
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = h0 + hZ
	j = z + 12
	em = 0
	cz = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[99]))))
	switch Cm {
	case 0:
		goto fl
	case 1:
		goto fm
	case 2, 27:
		au = cz
		goto N
	case 3:
		goto bu
	case 4, 5:
		goto fn
	case 6:
		goto fo
	case 7:
		goto fp
	case 8:
		goto fq
	case 9:
		goto fr
	case 10:
		goto fs
	case 11:
		goto ft
	case 12:
		goto fu
	case 13:
		goto fv
	case 14:
		goto fw
	case 15:
		goto fx
	case 16:
		goto fy
	case 17:
		goto fz
	case 18:
		goto fA
	case 19:
		goto fB
	case 20:
		goto fC
	case 21:
		goto fD
	case 22:
		goto fE
	case 23:
		goto fF
	case 24:
		goto fG
	case 25:
		goto fH
	case 26:
		goto fI
	default:
	case 29:
		goto fJ
	case 30:
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
f:
	a9 = 1
aj:
	I = a9
q:
	ir = h0 + base.I32_wrap_i64(I)
	is = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if is&-2 == 184 {
		h0 = ir
		goto fk
	}
	if is == 22 {
		goto fL
	}
	A = is
	iV = ir
fM:
	rB = A - 114
	if int32(1)<<(uint(rB)%32)&7745 != 0 {
		goto fN
	}
	rC = 0
fO:
	if base.B2i32(A == 121)&base.B2i32(qt != 131)|rC != 0 {
		goto w
	}
	if A <= 95 {
		goto fP
	}
	if base.B2i32(A == 96)|base.B2i32(A == 133)|base.B2i32(A == 186) != 0 {
		goto w
	}
fQ:
	if base.B2i32(base.B2i32(bz != 19) == 0)&base.B2i32(A == 132) != 0 {
		goto w
	}
	if A == 19 {
		goto fR
	}
fS:
	qt = A
	de = iV + de
	goto fj
c2:
	mx = 0
	m.StepsLeft = b - 1
	my = Fn13226(m, l0, mx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = mx
	mz = l0 + my
	eO = mw
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = eO + mz
	c = z + 12
	dz = 0
	cs = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[99]))))
	switch xe {
	case 0:
		goto fU
	case 1:
		goto fV
	case 2, 27:
		Z = cs
		goto O
	case 3:
		goto bv
	case 4, 5:
		goto fW
	case 6:
		goto fX
	case 7:
		goto fY
	case 8:
		goto fZ
	case 9:
		goto f0
	case 10:
		goto f1
	case 11:
		goto f2
	case 12:
		goto f3
	case 13:
		goto f4
	case 14:
		goto f5
	case 15:
		goto f6
	case 16:
		goto f7
	case 17:
		goto f8
	case 18:
		goto f9
	case 19:
		goto ga
	case 20:
		goto gb
	case 21:
		goto gc
	case 22:
		goto gd
	case 23:
		goto ge
	case 24:
		goto gf
	case 25:
		goto gg
	case 26:
		goto gh
	default:
	case 29:
		goto gi
	case 30:
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
g:
	aH = 1
ak:
	B = aH
r:
	fe = eO + base.I32_wrap_i64(B)
	ff = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ff&-2 == 184 {
		eO = fe
		goto fT
	}
	if ff != 22 {
		fI = ff
		fJ = fe
		goto bw
	}
	cH = 1
	fg = fe
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = fg + mz
	d = z + 12
	dG = 0
	ct = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[99]))))
	switch xX {
	case 0:
		goto gl
	case 1:
		goto gm
	case 2, 27:
		ac = ct
		goto P
	case 3:
		goto bx
	case 4, 5:
		goto gn
	case 6:
		goto gp
	case 7:
		goto gq
	case 8:
		goto gr
	case 9:
		goto gs
	case 10:
		goto gt
	case 11:
		goto gu
	case 12:
		goto gv
	case 13:
		goto gw
	case 14:
		goto gx
	case 15:
		goto gy
	case 16:
		goto gz
	case 17:
		goto gA
	case 18:
		goto gB
	case 19:
		goto gC
	case 20:
		goto gD
	case 21:
		goto gE
	case 22:
		goto gF
	case 23:
		goto gG
	case 24:
		goto gH
	case 25:
		goto gI
	case 26:
		goto gJ
	default:
	case 29:
		goto gK
	case 30:
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
h:
	aL = 1
al:
	C = aL
s:
	fG = fg + base.I32_wrap_i64(C)
	cM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch cM - 22 {
	case 0:
		goto gM
	case 1:
		goto gN
	default:
	}
	if cM != 186 {
		fH = cM
		cN = cH
		goto aY
	}
	fI = cM
	fJ = fG
bw:
	bz = fI
	cO = fJ + my
	goto c3
x:
	B = 2
	goto r
Q:
	B = aI
	goto r
aZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	aI = j3
	goto Q
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	aI = dF
	goto Q
am:
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[100]))))
	if xU&70 == 0 {
		aH = aa
		goto ak
	}
	fd = base.I32_wrap_i64(aa) + o + 1
	s9 = aa
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ta = s9 + 1
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(xV)+uint32(_consts[100]))))
	if xW&70 != 0 {
		fd = fd + 1
		s9 = ta
		goto gO
	}
	aH = ta
	goto ak
a0:
	cG = 0
	bo = mJ
	bp = mI
	dE = dz
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bo-58)&255) <= 245 {
		goto gQ
	}
	mZ = bp
gR:
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(cG+(o+1)))))
	cG = cG + 1
	bo = xS
	bp = mZ
	dE = dE + 1
	goto gP
O:
	e4 = o + base.I32_wrap_i64(Z)
	s6 = Z - 1
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = s6 + 1
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(xQ)+uint32(_consts[100]))))
	if xR&70 != 0 {
		e4 = e4 + 1
		s6 = s7
		goto gS
	}
	j3 = s7
	goto aZ
by:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto g
gi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	B = 0
	goto r
gj:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xO != 187 {
		Z = cs
		goto O
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if xP != 191 {
		Z = cs
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	B = 3
	goto r
fU:
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xM != 39 {
		Z = cs
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	mV = o + 1
	s2 = 1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = s2 + 1
	e1 = mV + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[100]))))
	if xN&8 != 0 {
		mV = e1
		s2 = dD
		goto gT
	}
	if mW == 39 {
		goto gU
	}
gV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e2 = e1
	jY = dD
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	mX = 0
	if base.B2i32(e3 == mX)|base.B2i32(e3 == 39) == mX {
		goto gX
	}
	s4 = jY
	s5 = base.I64_extend_i32_u(base.B2i32(e3 != 0))
gY:
	B = s5 + s4
	goto r
fV:
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(xB)+uint32(_consts[99]))))
	if 2 < uint32(xC) {
		Z = cs
		goto O
	}
	eX = o + 2
	sZ = 1
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = sZ + 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[99]))))
	if uint32(xD) < 3 {
		eX = eX + 1
		sZ = N
		goto gZ
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[100]))))
	if xE&70 != 0 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(N)-1))))
	Fg = int64(*(*uint8)(unsafe.Add(a, uint32(xF)+uint32(_consts[79]))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Fh = int64(*(*uint8)(unsafe.Add(a, uint32(mQ)+uint32(_consts[79]))))
	Fi = base.I64_rem_s(Fg*3^Fh<<2^N, int64(127))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fi))+uint32(_consts[101]))))
	if mR != 0 {
		goto g1
	}
bz:
	B = N
	goto r
fW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mL == 0 {
		goto g2
	}
	mM = mL
	Y = 1
	aF = dz
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = mM & 255
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[100]))))
	if xy&70 != 0 {
		goto g4
	}
	if base.B2i32(eV != 40)|base.B2i32(aF <= 0) == 0 {
		goto g5
	}
	if eV != 58 {
		dC = Y
		jX = aF
		goto bA
	}
	sW = Y + 1
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(sW)))))
	if xA != 58 {
		dC = Y
		jX = aF
		goto bA
	}
	sX = sW
	jV = aF
g6:
	jW = sX + 1
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(jW)))))
	if mO != 0 {
		mM = mO
		Y = jW
		aF = jV
		goto g3
	}
	dC = jW
	jX = jV
bA:
	if jX != 0 {
		aH = dC
		goto ak
	}
	sY = dC
g7:
	dF = sY
	goto aA
fX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	eU = o + 1
	sT = dz
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sU = sT + 1
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if 246 <= uint32((xx-58)&255) {
		eU = eU + 1
		sT = sU
		goto g8
	}
	aH = sU
	goto ak
g9:
	eT = o + 1
	jT = 1
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if mK == 0 {
		dF = jT
		goto aA
	}
	sS = jT + 1
	if mK != 93 {
		eT = eT + 1
		jT = sS
		goto ha
	}
	j3 = sS
	goto aZ
bv:
	mI = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = mI
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mJ != 48 {
		goto a0
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xt|32 != 120 {
		goto a0
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(xu)+uint32(_consts[100]))))
	if xv&8 == 0 {
		goto a0
	}
	eR = o + 3
	jS = 3
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[100]))))
	if xw&8 == 0 {
		goto hc
	}
hd:
	eR = eR + 1
	jS = jS + 1
	goto hb
gh:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((xs-58)&255) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto g
he:
	mG = mA
	jQ = 1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mG == bn {
		goto hg
	}
	sR = jQ
hh:
	jR = sR + 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(jR)))))
	if mH != 0 {
		mG = mH
		jQ = jR
		goto hf
	}
	dF = jR
	goto aA
gg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto g
gf:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto g
ge:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto g
f1:
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xq != 124 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto x
f6:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xp != 61 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto x
f4:
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch xo - 61 {
	case 0:
		goto hk
	case 1:
		goto hl
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto g
f3:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch xn - 60 {
	case 0:
		goto hm
	case 1:
		goto hn
	case 2:
		goto ho
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto g
f5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xm == 61 {
		goto hp
	}
	sQ = 1
hq:
	B = sQ
	goto r
gd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto g
f7:
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xk != 42 {
		goto by
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if mD == 0 {
		goto by
	}
	cD = o + 3
	mE = mD
	dA = 3
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mE == 42 {
		goto hs
	}
ht:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if mF == 0 {
		sP = dA
		goto bB
	}
	cD = cD + 1
	mE = mF
	dA = dA + 1
	goto hr
gc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto g
gb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto g
ga:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto g
f9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto g
f8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto g
f2:
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	mC = xh - 45
	if mC != 0 {
		goto hu
	}
	eQ = o + 2
	jP = 2
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	switch xi {
	case 0, 10:
		goto hw
	default:
	}
	eQ = eQ + 1
	jP = jP + 1
	goto hv
fY:
	eP = o + 1
	sM = dz
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sN = sM + 1
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	mB = 1
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(xf)+uint32(_consts[100]))))
	if xg&mB != 0 {
		eP = eP + mB
		sM = sN
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	aI = sN
	goto Q
fZ:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mA != 0 {
		goto he
	}
	dF = 1
	goto aA
f0:
	if bn != 93 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	B = 1
	goto r
hy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto g
hz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if xj == 62 {
		goto hA
	}
	sO = 2
hB:
	B = sO
	goto r
hu:
	if mC == 17 {
		goto hz
	}
	goto hy
hw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	aI = jP
	goto Q
hA:
	sO = 3
	goto hB
bB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	aI = sP
	goto Q
hC:
	sP = dA + 1
	goto bB
hs:
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if xl == 47 {
		goto hC
	}
	goto ht
hp:
	sQ = 2
	goto hq
hm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto x
ho:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto x
hn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto x
hl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto x
hk:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto x
hj:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto g
hi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto g
hD:
	if bn == 39 {
		goto hE
	}
	j3 = dB
	goto aZ
hg:
	dB = jQ + 1
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(dB)))))
	if xr != bn {
		goto hD
	}
	sR = dB
	goto hh
hE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	aI = dB
	goto Q
hc:
	if eS != 95 {
		bs = eS
		aa = jS
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto hd
g2:
	sY = 1
	goto g7
g4:
	sX = Y
	jV = aF + 1
	goto g6
g5:
	eW = o + base.I32_wrap_i64(Y) + 1
	jU = Y + 1
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if cE == 0 {
		goto hG
	}
	sV = jU + 1
	if cE != 41 {
		goto hH
	}
hI:
	if cE == 41 {
		aH = sV
		goto ak
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	B = jU
	goto r
hH:
	mN = 1
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[100]))))
	if xz&mN == 0 {
		eW = eW + mN
		jU = sV
		goto hF
	}
	goto hI
g0:
	Z = N + 1
	goto O
bC:
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = xL
	goto bz
g1:
	mS = mR
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = mS & 255
	Fj = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[103]))))
	if N != Fj {
		goto aB
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[104]))))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[105]))))
	if mQ&223 != xG {
		goto aB
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[106]))))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xH != xI&223 {
		goto aB
	}
	if N < 3 {
		goto bC
	}
	eZ = o + 2
	e0 = eY + 11113074
	s0 = N - 2
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if xJ != xK&223 {
		goto aB
	}
	mT = 1
	s1 = s0 - 1
	if base.B2i32(s1 == 0) == 0 {
		eZ = eZ + mT
		e0 = e0 + mT
		s0 = s1
		goto hK
	}
	goto bC
aB:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[107]))))
	if mU != 0 {
		mS = mU
		goto hJ
	}
	goto bz
gU:
	s3 = 1
	if dD&s3 == 0 {
		s4 = dD
		s5 = s3
		goto gY
	}
	goto gV
gX:
	e2 = e2 + 1
	jY = jY + 1
	goto gW
bD:
	if br|32 != 101 {
		bs = br
		aa = aG
		goto am
	}
	m5 = o + m3
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+1))))
	if uint32((m6-58)&255) <= 245 {
		goto hL
	}
hM:
	if m4 == 156 {
		goto hN
	}
hO:
	fb = base.I32_wrap_i64(aG) + o + 2
	j2 = aG + 2
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if uint32((fc-58)&255) <= 245 {
		goto hQ
	}
hR:
	fb = fb + 1
	j2 = j2 + 1
	goto hP
bE:
	bq = m0
	e6 = bp
	e8 = 154
	j0 = dE
	e5 = bq
	m1 = e6
	e7 = e8
	jZ = j0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 == 0 {
		goto hS
	}
	e9 = base.I32_wrap_i64(jZ)
	s8 = jZ
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = e9 + 1
	j1 = s8 + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+(o+1)))))
	if 245 < uint32((fa-58)&255) {
		e9 = m2
		s8 = j1
		goto hT
	}
	if fa != 95 {
		m3 = m2
		br = fa
		m4 = m1
		aG = j1
		goto bD
	}
	bq = 0
	e8 = 183
	j0 = j1
	e5 = bq
	e7 = e8
	jZ = j0
	goto bF
hU:
	m0 = 1
	goto bE
gQ:
	if bo == 95 {
		mY = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = mY
		mZ = mY
		goto gR
	}
	if bo != 46 {
		m3 = cG
		br = bo
		m4 = bp
		aG = dE
		goto bD
	}
	if bp != 156 {
		goto hU
	}
	m0 = 0
	goto bE
hS:
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	bq = 1
	e6 = e7
	e5 = bq
	m1 = e6
	goto bF
hL:
	switch m6 - 43 {
	case 0, 2:
	default:
		bs = br
		aa = aG
		goto am
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(m5+2))))
	if uint32((xT-58)&255) < 246 {
		bs = br
		aa = aG
		goto am
	}
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto hO
hQ:
	if fc == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto hR
	}
	bs = fc
	aa = j2
	goto am
hV:
	fI = fH
	fJ = fG
	goto bw
y:
	C = 2
	goto s
R:
	C = aM
	goto s
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	aM = ki
	goto R
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	aM = dM
	goto R
an:
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[100]))))
	if yD&70 == 0 {
		aL = ad
		goto al
	}
	fF = base.I32_wrap_i64(ad) + p + 1
	ty = ad
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	tz = ty + 1
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yE)+uint32(_consts[100]))))
	if yF&70 != 0 {
		fF = fF + 1
		ty = tz
		goto hW
	}
	aL = tz
	goto al
a2:
	cL = 0
	bu = ng
	bv = nf
	dL = dG
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bu-58)&255) <= 245 {
		goto hY
	}
	nw = bv
hZ:
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(cL+(p+1)))))
	cL = cL + 1
	bu = yB
	bv = nw
	dL = dL + 1
	goto hX
P:
	fw = p + base.I32_wrap_i64(ac)
	tv = ac - 1
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = tv + 1
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(yz)+uint32(_consts[100]))))
	if yA&70 != 0 {
		fw = fw + 1
		tv = tw
		goto h0
	}
	ki = tw
	goto a1
bG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto h
gK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	C = 0
	goto s
gL:
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yx != 187 {
		ac = ct
		goto P
	}
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if yy != 191 {
		ac = ct
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	C = 3
	goto s
gl:
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yv != 39 {
		ac = ct
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	ns = p + 1
	tr = 1
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = tr + 1
	ft = ns + 1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+uint32(_consts[100]))))
	if yw&8 != 0 {
		ns = ft
		tr = dK
		goto h1
	}
	if nt == 39 {
		goto h2
	}
h3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	fu = ft
	kd = dK
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	nu = 0
	if base.B2i32(fv == nu)|base.B2i32(fv == 39) == nu {
		goto h5
	}
	tt = kd
	tu = base.I64_extend_i32_u(base.B2i32(fv != 0))
h6:
	C = tu + tt
	goto s
gm:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(yk)+uint32(_consts[99]))))
	if 2 < uint32(yl) {
		ac = ct
		goto P
	}
	fp = p + 2
	to = 1
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = to + 1
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[99]))))
	if uint32(ym) < 3 {
		fp = fp + 1
		to = O
		goto h7
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[100]))))
	if yn&70 != 0 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(O)-1))))
	Fk = int64(*(*uint8)(unsafe.Add(a, uint32(yo)+uint32(_consts[79]))))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Fl = int64(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[79]))))
	Fm = base.I64_rem_s(Fk*3^Fl<<2^O, int64(127))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fm))+uint32(_consts[101]))))
	if no != 0 {
		goto h9
	}
bH:
	C = O
	goto s
gn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ni == 0 {
		goto ia
	}
	nj = ni
	ab = 1
	aJ = dG
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = nj & 255
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[100]))))
	if yh&70 != 0 {
		goto ic
	}
	if base.B2i32(fn != 40)|base.B2i32(aJ <= 0) == 0 {
		goto id
	}
	if fn != 58 {
		dJ = ab
		kc = aJ
		goto bI
	}
	tl = ab + 1
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(tl)))))
	if yj != 58 {
		dJ = ab
		kc = aJ
		goto bI
	}
	tm = tl
	ka = aJ
ie:
	kb = tm + 1
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(kb)))))
	if nl != 0 {
		nj = nl
		ab = kb
		aJ = ka
		goto ib
	}
	dJ = kb
	kc = ka
bI:
	if kc != 0 {
		aL = dJ
		goto al
	}
	tn = dJ
ig:
	dM = tn
	goto aC
gp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	fm = p + 1
	ti = dG
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tj = ti + 1
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if 246 <= uint32((yg-58)&255) {
		fm = fm + 1
		ti = tj
		goto ih
	}
	aL = tj
	goto al
ii:
	fl = p + 1
	j8 = 1
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if nh == 0 {
		dM = j8
		goto aC
	}
	th = j8 + 1
	if nh != 93 {
		fl = fl + 1
		j8 = th
		goto ij
	}
	ki = th
	goto a1
bx:
	nf = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = nf
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ng != 48 {
		goto a2
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yc|32 != 120 {
		goto a2
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(yd)+uint32(_consts[100]))))
	if ye&8 == 0 {
		goto a2
	}
	fj = p + 3
	j7 = 3
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[100]))))
	if yf&8 == 0 {
		goto il
	}
im:
	fj = fj + 1
	j7 = j7 + 1
	goto ik
gJ:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 245 < uint32((yb-58)&255) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto h
in:
	nd = m7
	j5 = 1
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nd == bt {
		goto ip
	}
	tg = j5
iq:
	j6 = tg + 1
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(j6)))))
	if ne != 0 {
		nd = ne
		j5 = j6
		goto io
	}
	dM = j6
	goto aC
gI:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto h
gH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto h
gG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto h
gt:
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x9 != 124 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto y
gy:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x8 != 61 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto y
gw:
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch x7 - 61 {
	case 0:
		goto it
	case 1:
		goto iu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto h
gv:
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch x6 - 60 {
	case 0:
		goto iv
	case 1:
		goto iw
	case 2:
		goto ix
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto h
gx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x5 == 61 {
		goto iy
	}
	tf = 1
iz:
	C = tf
	goto s
gF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto h
gz:
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x3 != 42 {
		goto bG
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if na == 0 {
		goto bG
	}
	cI = p + 3
	nb = na
	dH = 3
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nb == 42 {
		goto iB
	}
iC:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if nc == 0 {
		te = dH
		goto bJ
	}
	cI = cI + 1
	nb = nc
	dH = dH + 1
	goto iA
gE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto h
gD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto h
gC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto h
gB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto h
gA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto h
gu:
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	m9 = x0 - 45
	if m9 != 0 {
		goto iD
	}
	fi = p + 2
	j4 = 2
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	switch x1 {
	case 0, 10:
		goto iF
	default:
	}
	fi = fi + 1
	j4 = j4 + 1
	goto iE
gq:
	fh = p + 1
	tb = dG
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = tb + 1
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	m8 = 1
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(xY)+uint32(_consts[100]))))
	if xZ&m8 != 0 {
		fh = fh + m8
		tb = tc
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	aM = tc
	goto R
gr:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if m7 != 0 {
		goto in
	}
	dM = 1
	goto aC
gs:
	if bt != 93 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	C = 1
	goto s
iH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto h
iI:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if x2 == 62 {
		goto iJ
	}
	td = 2
iK:
	C = td
	goto s
iD:
	if m9 == 17 {
		goto iI
	}
	goto iH
iF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	aM = j4
	goto R
iJ:
	td = 3
	goto iK
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	aM = te
	goto R
iL:
	te = dH + 1
	goto bJ
iB:
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if x4 == 47 {
		goto iL
	}
	goto iC
iy:
	tf = 2
	goto iz
iv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto y
ix:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto y
iw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto y
iu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto y
it:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto y
is:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto h
ir:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto h
iM:
	if bt == 39 {
		goto iN
	}
	ki = dI
	goto a1
ip:
	dI = j5 + 1
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(dI)))))
	if ya != bt {
		goto iM
	}
	tg = dI
	goto iq
iN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	aM = dI
	goto R
il:
	if fk != 95 {
		by = fk
		ad = j7
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto im
ia:
	tn = 1
	goto ig
ic:
	tm = ab
	ka = aJ + 1
	goto ie
id:
	fo = p + base.I32_wrap_i64(ab) + 1
	j9 = ab + 1
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if cJ == 0 {
		goto iP
	}
	tk = j9 + 1
	if cJ != 41 {
		goto iQ
	}
iR:
	if cJ == 41 {
		aL = tk
		goto al
	}
iP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	C = j9
	goto s
iQ:
	nk = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[100]))))
	if yi&nk == 0 {
		fo = fo + nk
		j9 = tk
		goto iO
	}
	goto iR
h8:
	ac = O + 1
	goto P
bK:
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = yu
	goto bH
h9:
	np = no
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = np & 255
	Fn = int64(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[103]))))
	if O != Fn {
		goto aD
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[104]))))
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[105]))))
	if nn&223 != yp {
		goto aD
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[106]))))
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yq != yr&223 {
		goto aD
	}
	if O < 3 {
		goto bK
	}
	fr = p + 2
	fs = fq + 11113074
	tp = O - 2
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if ys != yt&223 {
		goto aD
	}
	nq = 1
	tq = tp - 1
	if base.B2i32(tq == 0) == 0 {
		fr = fr + nq
		fs = fs + nq
		tp = tq
		goto iT
	}
	goto bK
aD:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[107]))))
	if nr != 0 {
		np = nr
		goto iS
	}
	goto bH
h2:
	ts = 1
	if dK&ts == 0 {
		tt = dK
		tu = ts
		goto h6
	}
	goto h3
h5:
	fu = fu + 1
	kd = kd + 1
	goto h4
bL:
	if bx|32 != 101 {
		by = bx
		ad = aK
		goto an
	}
	nC = p + nA
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC+1))))
	if uint32((nD-58)&255) <= 245 {
		goto iU
	}
iV:
	if nB == 156 {
		goto iW
	}
iX:
	fD = base.I32_wrap_i64(aK) + p + 2
	kh = aK + 2
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if uint32((fE-58)&255) <= 245 {
		goto iZ
	}
i0:
	fD = fD + 1
	kh = kh + 1
	goto iY
bM:
	bw = nx
	fy = bv
	fA = 154
	kf = dL
	fx = bw
	ny = fy
	fz = fA
	ke = kf
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fx == 0 {
		goto i1
	}
	fB = base.I32_wrap_i64(ke)
	tx = ke
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = fB + 1
	kg = tx + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+(p+1)))))
	if 245 < uint32((fC-58)&255) {
		fB = nz
		tx = kg
		goto i2
	}
	if fC != 95 {
		nA = nz
		bx = fC
		nB = ny
		aK = kg
		goto bL
	}
	bw = 0
	fA = 183
	kf = kg
	fx = bw
	fz = fA
	ke = kf
	goto bN
i3:
	nx = 1
	goto bM
hY:
	if bu == 95 {
		nv = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = nv
		nw = nv
		goto hZ
	}
	if bu != 46 {
		nA = cL
		bx = bu
		nB = bv
		aK = dL
		goto bL
	}
	if bv != 156 {
		goto i3
	}
	nx = 0
	goto bM
i1:
	*(*int32)(unsafe.Add(a, uint32(d))) = fz
	bw = 1
	fy = fz
	fx = bw
	ny = fy
	goto bN
iU:
	switch nD - 43 {
	case 0, 2:
	default:
		by = bx
		ad = aK
		goto an
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(nC+2))))
	if uint32((yC-58)&255) < 246 {
		by = bx
		ad = aK
		goto an
	}
	goto iV
iW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto iX
iZ:
	if fE == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto i0
	}
	by = fE
	ad = kh
	goto an
aY:
	if 0 < cN {
		cH = cN
		fg = fG
		goto gk
	}
	goto hV
gN:
	nE = 22
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = nE
	fH = nE
	cN = cH - 1
	goto aY
gM:
	fH = 22
	cN = cH + 1
	goto aY
z:
	D = 2
	goto l
S:
	D = aQ
	goto l
a3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	aQ = kx
	goto S
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	aQ = dT
	goto S
ao:
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[100]))))
	if zn&70 == 0 {
		aP = ag
		goto ae
	}
	f9 = base.I32_wrap_i64(ag) + q + 1
	tX = ag
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	tY = tX + 1
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(zo)+uint32(_consts[100]))))
	if zp&70 != 0 {
		f9 = f9 + 1
		tX = tY
		goto i4
	}
	aP = tY
	goto ae
a4:
	cS = 0
	bB = nQ
	bC = nP
	dS = dN
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bB-58)&255) <= 245 {
		goto i6
	}
	n6 = bC
i7:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(cS+(q+1)))))
	cS = cS + 1
	bB = zl
	bC = n6
	dS = dS + 1
	goto i5
I:
	f0 = q + base.I32_wrap_i64(af)
	tU = af - 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tV = tU + 1
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(zj)+uint32(_consts[100]))))
	if zk&70 != 0 {
		f0 = f0 + 1
		tU = tV
		goto i8
	}
	kx = tV
	goto a3
bO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto a
dt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	D = 0
	goto l
du:
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if zh != 187 {
		af = cu
		goto I
	}
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if zi != 191 {
		af = cu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	D = 3
	goto l
c5:
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if zf != 39 {
		af = cu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	n2 = q + 1
	tQ = 1
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = tQ + 1
	fX = n2 + 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(n3)+uint32(_consts[100]))))
	if zg&8 != 0 {
		n2 = fX
		tQ = dR
		goto i9
	}
	if n3 == 39 {
		goto ja
	}
jb:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	fY = fX
	ks = dR
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	n4 = 0
	if base.B2i32(fZ == n4)|base.B2i32(fZ == 39) == n4 {
		goto jd
	}
	tS = ks
	tT = base.I64_extend_i32_u(base.B2i32(fZ != 0))
je:
	D = tT + tS
	goto l
c6:
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(y4)+uint32(_consts[99]))))
	if 2 < uint32(y5) {
		af = cu
		goto I
	}
	fT = q + 2
	tN = 1
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = tN + 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[99]))))
	if uint32(y6) < 3 {
		fT = fT + 1
		tN = P
		goto jf
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[100]))))
	if y7&70 != 0 {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(P)-1))))
	Fo = int64(*(*uint8)(unsafe.Add(a, uint32(y8)+uint32(_consts[79]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Fp = int64(*(*uint8)(unsafe.Add(a, uint32(nX)+uint32(_consts[79]))))
	Fq = base.I64_rem_s(Fo*3^Fp<<2^P, int64(127))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fq))+uint32(_consts[101]))))
	if nY != 0 {
		goto jh
	}
bP:
	D = P
	goto l
c7:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if nS == 0 {
		goto ji
	}
	nT = nS
	ae = 1
	aN = dN
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = nT & 255
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[100]))))
	if y1&70 != 0 {
		goto jk
	}
	if base.B2i32(fR != 40)|base.B2i32(aN <= 0) == 0 {
		goto jl
	}
	if fR != 58 {
		dQ = ae
		kr = aN
		goto bQ
	}
	tK = ae + 1
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(tK)))))
	if y3 != 58 {
		dQ = ae
		kr = aN
		goto bQ
	}
	tL = tK
	kp = aN
jm:
	kq = tL + 1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(kq)))))
	if nV != 0 {
		nT = nV
		ae = kq
		aN = kp
		goto jj
	}
	dQ = kq
	kr = kp
bQ:
	if kr != 0 {
		aP = dQ
		goto ae
	}
	tM = dQ
jn:
	dT = tM
	goto aE
c8:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	fQ = q + 1
	tH = dN
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = tH + 1
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if 246 <= uint32((y0-58)&255) {
		fQ = fQ + 1
		tH = tI
		goto jo
	}
	aP = tI
	goto ae
jp:
	fP = q + 1
	kn = 1
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if nR == 0 {
		dT = kn
		goto aE
	}
	tG = kn + 1
	if nR != 93 {
		fP = fP + 1
		kn = tG
		goto jq
	}
	kx = tG
	goto a3
bn:
	nP = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = nP
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if nQ != 48 {
		goto a4
	}
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yW|32 != 120 {
		goto a4
	}
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(yX)+uint32(_consts[100]))))
	if yY&8 == 0 {
		goto a4
	}
	fN = q + 3
	km = 3
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[100]))))
	if yZ&8 == 0 {
		goto js
	}
jt:
	fN = fN + 1
	km = km + 1
	goto jr
ds:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if 245 < uint32((yV-58)&255) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto a
ju:
	nN = nH
	kk = 1
jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nN == bA {
		goto jw
	}
	tF = kk
jx:
	kl = tF + 1
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(kl)))))
	if nO != 0 {
		nN = nO
		kk = kl
		goto jv
	}
	dT = kl
	goto aE
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto a
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto a
dc:
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yT != 124 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	goto z
dh:
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yS != 61 {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto z
df:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch yR - 61 {
	case 0:
		goto jA
	case 1:
		goto jB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto a
de:
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch yQ - 60 {
	case 0:
		goto jC
	case 1:
		goto jD
	case 2:
		goto jE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto a
dg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yP == 61 {
		goto jF
	}
	tE = 1
jG:
	D = tE
	goto l
do:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto a
di:
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yN != 42 {
		goto bO
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if nK == 0 {
		goto bO
	}
	cP = q + 3
	nL = nK
	dO = 3
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nL == 42 {
		goto jI
	}
jJ:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if nM == 0 {
		tD = dO
		goto bR
	}
	cP = cP + 1
	nL = nM
	dO = dO + 1
	goto jH
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto a
dm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto a
dl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto a
dk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto a
dj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto a
dd:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	nJ = yK - 45
	if nJ != 0 {
		goto jK
	}
	fM = q + 2
	kj = 2
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	switch yL {
	case 0, 10:
		goto jM
	default:
	}
	fM = fM + 1
	kj = kj + 1
	goto jL
c9:
	fL = q + 1
	tA = dN
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tB = tA + 1
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	nI = 1
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(yI)+uint32(_consts[100]))))
	if yJ&nI != 0 {
		fL = fL + nI
		tA = tB
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	aQ = tB
	goto S
da:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if nH != 0 {
		goto ju
	}
	dT = 1
	goto aE
db:
	if bA != 93 {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	D = 1
	goto l
jO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto a
jP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if yM == 62 {
		goto jQ
	}
	tC = 2
jR:
	D = tC
	goto l
jK:
	if nJ == 17 {
		goto jP
	}
	goto jO
jM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	aQ = kj
	goto S
jQ:
	tC = 3
	goto jR
bR:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	aQ = tD
	goto S
jS:
	tD = dO + 1
	goto bR
jI:
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if yO == 47 {
		goto jS
	}
	goto jJ
jF:
	tE = 2
	goto jG
jC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	goto z
jE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto z
jD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	goto z
jB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	goto z
jA:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	goto z
jz:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto a
jy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto a
jT:
	if bA == 39 {
		goto jU
	}
	kx = dP
	goto a3
jw:
	dP = kk + 1
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(dP)))))
	if yU != bA {
		goto jT
	}
	tF = dP
	goto jx
jU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	aQ = dP
	goto S
js:
	if fO != 95 {
		bF = fO
		ag = km
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto jt
ji:
	tM = 1
	goto jn
jk:
	tL = ae
	kp = aN + 1
	goto jm
jl:
	fS = q + base.I32_wrap_i64(ae) + 1
	ko = ae + 1
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if cQ == 0 {
		goto jW
	}
	tJ = ko + 1
	if cQ != 41 {
		goto jX
	}
jY:
	if cQ == 41 {
		aP = tJ
		goto ae
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	D = ko
	goto l
jX:
	nU = 1
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[100]))))
	if y2&nU == 0 {
		fS = fS + nU
		ko = tJ
		goto jV
	}
	goto jY
jg:
	af = P + 1
	goto I
bS:
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = ze
	goto bP
jh:
	nZ = nY
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = nZ & 255
	Fr = int64(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[103]))))
	if P != Fr {
		goto aF
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[104]))))
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[105]))))
	if nX&223 != y9 {
		goto aF
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[106]))))
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if za != zb&223 {
		goto aF
	}
	if P < 3 {
		goto bS
	}
	fV = q + 2
	fW = fU + 11113074
	tO = P - 2
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	if zc != zd&223 {
		goto aF
	}
	n0 = 1
	tP = tO - 1
	if base.B2i32(tP == 0) == 0 {
		fV = fV + n0
		fW = fW + n0
		tO = tP
		goto j0
	}
	goto bS
aF:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[107]))))
	if n1 != 0 {
		nZ = n1
		goto jZ
	}
	goto bP
ja:
	tR = 1
	if dR&tR == 0 {
		tS = dR
		tT = tR
		goto je
	}
	goto jb
jd:
	fY = fY + 1
	ks = ks + 1
	goto jc
bT:
	if bE|32 != 101 {
		bF = bE
		ag = aO
		goto ao
	}
	oc = q + oa
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc+1))))
	if uint32((od-58)&255) <= 245 {
		goto j1
	}
j2:
	if ob == 156 {
		goto j3
	}
j4:
	f7 = base.I32_wrap_i64(aO) + q + 2
	kw = aO + 2
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if uint32((f8-58)&255) <= 245 {
		goto j6
	}
j7:
	f7 = f7 + 1
	kw = kw + 1
	goto j5
bU:
	bD = n7
	f2 = bC
	f4 = 154
	ku = dS
	f1 = bD
	n8 = f2
	f3 = f4
	kt = ku
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f1 == 0 {
		goto j8
	}
	f5 = base.I32_wrap_i64(kt)
	tW = kt
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = f5 + 1
	kv = tW + 1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5+(q+1)))))
	if 245 < uint32((f6-58)&255) {
		f5 = n9
		tW = kv
		goto j9
	}
	if f6 != 95 {
		oa = n9
		bE = f6
		ob = n8
		aO = kv
		goto bT
	}
	bD = 0
	f4 = 183
	ku = kv
	f1 = bD
	f3 = f4
	kt = ku
	goto bV
ka:
	n7 = 1
	goto bU
i6:
	if bB == 95 {
		n5 = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = n5
		n6 = n5
		goto i7
	}
	if bB != 46 {
		oa = cS
		bE = bB
		ob = bC
		aO = dS
		goto bT
	}
	if bC != 156 {
		goto ka
	}
	n7 = 0
	goto bU
j8:
	*(*int32)(unsafe.Add(a, uint32(e))) = f3
	bD = 1
	f2 = f3
	f1 = bD
	n8 = f2
	goto bV
j1:
	switch od - 43 {
	case 0, 2:
	default:
		bF = bE
		ag = aO
		goto ao
	}
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(oc+2))))
	if uint32((zm-58)&255) < 246 {
		bF = bE
		ag = aO
		goto ao
	}
	goto j2
j3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto j4
j6:
	if f8 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto j7
	}
	bF = f8
	ag = kw
	goto ao
kb:
	gD = gC
	goto bo
A:
	E = 2
	goto m
T:
	E = aU
	goto m
a5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	aU = kM
	goto T
aG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	aU = d0
	goto T
ap:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[100]))))
	if z6&70 == 0 {
		aT = aj
		goto af
	}
	gB = base.I32_wrap_i64(aj) + r + 1
	um = aj
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	un = um + 1
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(z7)+uint32(_consts[100]))))
	if z8&70 != 0 {
		gB = gB + 1
		um = un
		goto kc
	}
	aT = un
	goto af
a6:
	cX = 0
	bH = oo
	bI = on
	dZ = dU
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bH-58)&255) <= 245 {
		goto ke
	}
	oE = bI
kf:
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+(r+1)))))
	cX = cX + 1
	bH = z4
	bI = oE
	dZ = dZ + 1
	goto kd
J:
	gs = r + base.I32_wrap_i64(ai)
	uj = ai - 1
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = uj + 1
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(z2)+uint32(_consts[100]))))
	if z3&70 != 0 {
		gs = gs + 1
		uj = uk
		goto kg
	}
	kM = uk
	goto a5
bW:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto b
dU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	E = 0
	goto m
dV:
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if z0 != 187 {
		ai = cv
		goto J
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if z1 != 191 {
		ai = cv
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	E = 3
	goto m
dw:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zY != 39 {
		ai = cv
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	oA = r + 1
	uf = 1
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = uf + 1
	gp = oA + 1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(oB)+uint32(_consts[100]))))
	if zZ&8 != 0 {
		oA = gp
		uf = dY
		goto kh
	}
	if oB == 39 {
		goto ki
	}
kj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	gq = gp
	kH = dY
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	oC = 0
	if base.B2i32(gr == oC)|base.B2i32(gr == 39) == oC {
		goto kl
	}
	uh = kH
	ui = base.I64_extend_i32_u(base.B2i32(gr != 0))
km:
	E = ui + uh
	goto m
dx:
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(zN)+uint32(_consts[99]))))
	if 2 < uint32(zO) {
		ai = cv
		goto J
	}
	gk = r + 2
	uc = 1
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = uc + 1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+uint32(_consts[99]))))
	if uint32(zP) < 3 {
		gk = gk + 1
		uc = Q
		goto kn
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+uint32(_consts[100]))))
	if zQ&70 != 0 {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(Q)-1))))
	Fs = int64(*(*uint8)(unsafe.Add(a, uint32(zR)+uint32(_consts[79]))))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Ft = int64(*(*uint8)(unsafe.Add(a, uint32(ov)+uint32(_consts[79]))))
	Fu = base.I64_rem_s(Fs*3^Ft<<2^Q, int64(127))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fu))+uint32(_consts[101]))))
	if ow != 0 {
		goto kp
	}
bX:
	E = Q
	goto m
dy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if oq == 0 {
		goto kq
	}
	or = oq
	ah = 1
	aR = dU
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = or & 255
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+uint32(_consts[100]))))
	if zK&70 != 0 {
		goto ks
	}
	if base.B2i32(gi != 40)|base.B2i32(aR <= 0) == 0 {
		goto kt
	}
	if gi != 58 {
		dX = ah
		kG = aR
		goto bY
	}
	t9 = ah + 1
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(t9)))))
	if zM != 58 {
		dX = ah
		kG = aR
		goto bY
	}
	ua = t9
	kE = aR
ku:
	kF = ua + 1
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(kF)))))
	if ot != 0 {
		or = ot
		ah = kF
		aR = kE
		goto kr
	}
	dX = kF
	kG = kE
bY:
	if kG != 0 {
		aT = dX
		goto af
	}
	ub = dX
kv:
	d0 = ub
	goto aG
dz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	gh = r + 1
	t6 = dU
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = t6 + 1
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if 246 <= uint32((zJ-58)&255) {
		gh = gh + 1
		t6 = t7
		goto kw
	}
	aT = t7
	goto af
kx:
	gg = r + 1
	kC = 1
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if op == 0 {
		d0 = kC
		goto aG
	}
	t5 = kC + 1
	if op != 93 {
		gg = gg + 1
		kC = t5
		goto ky
	}
	kM = t5
	goto a5
bp:
	on = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = on
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if oo != 48 {
		goto a6
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zF|32 != 120 {
		goto a6
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(zG)+uint32(_consts[100]))))
	if zH&8 == 0 {
		goto a6
	}
	ge = r + 3
	kB = 3
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[100]))))
	if zI&8 == 0 {
		goto kA
	}
kB:
	ge = ge + 1
	kB = kB + 1
	goto kz
dT:
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 245 < uint32((zE-58)&255) {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto b
kC:
	ol = of
	kz = 1
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ol == bG {
		goto kE
	}
	t4 = kz
kF:
	kA = t4 + 1
	om = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(kA)))))
	if om != 0 {
		ol = om
		kz = kA
		goto kD
	}
	d0 = kA
	goto aG
dS:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto b
dR:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto b
dQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto b
dD:
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zC != 124 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	goto A
dI:
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zB != 61 {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto A
dG:
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch zA - 61 {
	case 0:
		goto kI
	case 1:
		goto kJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto b
dF:
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch zz - 60 {
	case 0:
		goto kK
	case 1:
		goto kL
	case 2:
		goto kM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto b
dH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zy == 61 {
		goto kN
	}
	t3 = 1
kO:
	E = t3
	goto m
dP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto b
dJ:
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zw != 42 {
		goto bW
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if oi == 0 {
		goto bW
	}
	cU = r + 3
	oj = oi
	dV = 3
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oj == 42 {
		goto kQ
	}
kR:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if ok == 0 {
		t2 = dV
		goto bZ
	}
	cU = cU + 1
	oj = ok
	dV = dV + 1
	goto kP
dO:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto b
dM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto b
dK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto b
dE:
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	oh = zt - 45
	if oh != 0 {
		goto kS
	}
	gd = r + 2
	ky = 2
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	switch zu {
	case 0, 10:
		goto kU
	default:
	}
	gd = gd + 1
	ky = ky + 1
	goto kT
dA:
	gc = r + 1
	tZ = dU
kV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = tZ + 1
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	og = 1
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(zr)+uint32(_consts[100]))))
	if zs&og != 0 {
		gc = gc + og
		tZ = t0
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	aU = t0
	goto T
dB:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if of != 0 {
		goto kC
	}
	d0 = 1
	goto aG
dC:
	if bG != 93 {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	E = 1
	goto m
kW:
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto b
kX:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if zv == 62 {
		goto kY
	}
	t1 = 2
kZ:
	E = t1
	goto m
kS:
	if oh == 17 {
		goto kX
	}
	goto kW
kU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	aU = ky
	goto T
kY:
	t1 = 3
	goto kZ
bZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	aU = t2
	goto T
k0:
	t2 = dV + 1
	goto bZ
kQ:
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if zx == 47 {
		goto k0
	}
	goto kR
kN:
	t3 = 2
	goto kO
kK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	goto A
kM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto A
kL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	goto A
kJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	goto A
kI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	goto A
kH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto b
kG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto b
k1:
	if bG == 39 {
		goto k2
	}
	kM = dW
	goto a5
kE:
	dW = kz + 1
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(dW)))))
	if zD != bG {
		goto k1
	}
	t4 = dW
	goto kF
k2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	aU = dW
	goto T
kA:
	if gf != 95 {
		bL = gf
		aj = kB
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto kB
kq:
	ub = 1
	goto kv
ks:
	ua = ah
	kE = aR + 1
	goto ku
kt:
	gj = r + base.I32_wrap_i64(ah) + 1
	kD = ah + 1
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if cV == 0 {
		goto k4
	}
	t8 = kD + 1
	if cV != 41 {
		goto k5
	}
k6:
	if cV == 41 {
		aT = t8
		goto af
	}
k4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	E = kD
	goto m
k5:
	os = 1
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[100]))))
	if zL&os == 0 {
		gj = gj + os
		kD = t8
		goto k3
	}
	goto k6
ko:
	ai = Q + 1
	goto J
b0:
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = zX
	goto bX
kp:
	ox = ow
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = ox & 255
	Fv = int64(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[103]))))
	if Q != Fv {
		goto aH
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[104]))))
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[105]))))
	if ov&223 != zS {
		goto aH
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[106]))))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zT != zU&223 {
		goto aH
	}
	if Q < 3 {
		goto b0
	}
	gm = r + 2
	gn = gl + 11113074
	ud = Q - 2
k8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if zV != zW&223 {
		goto aH
	}
	oy = 1
	ue = ud - 1
	if base.B2i32(ue == 0) == 0 {
		gm = gm + oy
		gn = gn + oy
		ud = ue
		goto k8
	}
	goto b0
aH:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[107]))))
	if oz != 0 {
		ox = oz
		goto k7
	}
	goto bX
ki:
	ug = 1
	if dY&ug == 0 {
		uh = dY
		ui = ug
		goto km
	}
	goto kj
kl:
	gq = gq + 1
	kH = kH + 1
	goto kk
b1:
	if bK|32 != 101 {
		bL = bK
		aj = aS
		goto ap
	}
	oK = r + oI
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(oK+1))))
	if uint32((oL-58)&255) <= 245 {
		goto k9
	}
la:
	if oJ == 156 {
		goto lb
	}
lc:
	gz = base.I32_wrap_i64(aS) + r + 2
	kL = aS + 2
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if uint32((gA-58)&255) <= 245 {
		goto le
	}
lf:
	gz = gz + 1
	kL = kL + 1
	goto ld
b2:
	bJ = oF
	gu = bI
	gw = 154
	kJ = dZ
	gt = bJ
	oG = gu
	gv = gw
	kI = kJ
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gt == 0 {
		goto lg
	}
	gx = base.I32_wrap_i64(kI)
	ul = kI
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = gx + 1
	kK = ul + 1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(gx+(r+1)))))
	if 245 < uint32((gy-58)&255) {
		gx = oH
		ul = kK
		goto lh
	}
	if gy != 95 {
		oI = oH
		bK = gy
		oJ = oG
		aS = kK
		goto b1
	}
	bJ = 0
	gw = 183
	kJ = kK
	gt = bJ
	gv = gw
	kI = kJ
	goto b3
li:
	oF = 1
	goto b2
ke:
	if bH == 95 {
		oD = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = oD
		oE = oD
		goto kf
	}
	if bH != 46 {
		oI = cX
		bK = bH
		oJ = bI
		aS = dZ
		goto b1
	}
	if bI != 156 {
		goto li
	}
	oF = 0
	goto b2
lg:
	*(*int32)(unsafe.Add(a, uint32(f))) = gv
	bJ = 1
	gu = gv
	gt = bJ
	oG = gu
	goto b3
k9:
	switch oL - 43 {
	case 0, 2:
	default:
		bL = bK
		aj = aS
		goto ap
	}
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(oK+2))))
	if uint32((z5-58)&255) < 246 {
		bL = bK
		aj = aS
		goto ap
	}
	goto la
lb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto lc
le:
	if gA == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto lf
	}
	bL = gA
	aj = kL
	goto ap
aW:
	if 0 < cY {
		cT = cY
		gb = gC
		goto dv
	}
	goto kb
dX:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 22
	cY = cT - 1
	goto aW
dW:
	cY = cT + 1
	goto aW
B:
	F = 2
	goto n
U:
	F = aY
	goto n
a7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	aY = k1
	goto U
aI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	aY = d7
	goto U
aq:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[100]))))
	if AP&70 == 0 {
		aX = am
		goto ag
	}
	g2 = base.I32_wrap_i64(am) + s + 1
	uL = am
lj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	uM = uL + 1
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(AQ)+uint32(_consts[100]))))
	if AR&70 != 0 {
		g2 = g2 + 1
		uL = uM
		goto lj
	}
	aX = uM
	goto ag
a8:
	c3 = oO
	bN = oY
	bO = oX
	d6 = d1
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bN-58)&255) <= 245 {
		goto ll
	}
	pe = bO
lm:
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(c3+(s+1)))))
	c3 = c3 + 1
	bN = AN
	bO = pe
	d6 = d6 + 1
	goto lk
K:
	gT = s + base.I32_wrap_i64(al)
	uI = al - 1
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = uI + 1
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(AL)+uint32(_consts[100]))))
	if AM&70 != 0 {
		gT = gT + 1
		uI = uJ
		goto ln
	}
	k1 = uJ
	goto a7
b4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto c
en:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	F = 0
	goto n
eo:
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if AJ != 187 {
		al = cw
		goto K
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if AK != 191 {
		al = cw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	F = 3
	goto n
dZ:
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if AH != 39 {
		al = cw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	pa = s + 1
	uE = 1
lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = uE + 1
	gQ = pa + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[100]))))
	if AI&8 != 0 {
		pa = gQ
		uE = d5
		goto lo
	}
	if pb == 39 {
		goto lp
	}
lq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	gR = gQ
	kW = d5
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	pc = 0
	if base.B2i32(gS == pc)|base.B2i32(gS == 39) == pc {
		goto ls
	}
	uG = kW
	uH = base.I64_extend_i32_u(base.B2i32(gS != 0))
lt:
	F = uH + uG
	goto n
d0:
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(Aw)+uint32(_consts[99]))))
	if 2 < uint32(Ax) {
		al = cw
		goto K
	}
	gM = s + 2
	uB = 1
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = uB + 1
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[99]))))
	if uint32(Ay) < 3 {
		gM = gM + 1
		uB = R
		goto lu
	}
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[100]))))
	if Az&70 != 0 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(R)-1))))
	Fw = int64(*(*uint8)(unsafe.Add(a, uint32(AA)+uint32(_consts[79]))))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Fx = int64(*(*uint8)(unsafe.Add(a, uint32(o5)+uint32(_consts[79]))))
	Fy = base.I64_rem_s(Fw*3^Fx<<2^R, int64(127))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fy))+uint32(_consts[101]))))
	if o6 != 0 {
		goto lw
	}
b5:
	F = R
	goto n
d1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if o0 == 0 {
		goto lx
	}
	o1 = o0
	ak = 1
	aV = d1
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = o1 & 255
	At = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[100]))))
	if At&70 != 0 {
		goto lz
	}
	if base.B2i32(gK != 40)|base.B2i32(aV <= 0) == 0 {
		goto lA
	}
	if gK != 58 {
		d4 = ak
		kV = aV
		goto b6
	}
	uy = ak + 1
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(uy)))))
	if Av != 58 {
		d4 = ak
		kV = aV
		goto b6
	}
	uz = uy
	kT = aV
lB:
	kU = uz + 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(kU)))))
	if o3 != 0 {
		o1 = o3
		ak = kU
		aV = kT
		goto ly
	}
	d4 = kU
	kV = kT
b6:
	if kV != 0 {
		aX = d4
		goto ag
	}
	uA = d4
lC:
	d7 = uA
	goto aI
d2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	gJ = s + 1
	uv = d1
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uw = uv + 1
	As = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if 246 <= uint32((As-58)&255) {
		gJ = gJ + 1
		uv = uw
		goto lD
	}
	aX = uw
	goto ag
lE:
	gI = s + 1
	kR = 1
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if oZ == 0 {
		d7 = kR
		goto aI
	}
	uu = kR + 1
	if oZ != 93 {
		gI = gI + 1
		kR = uu
		goto lF
	}
	k1 = uu
	goto a7
bq:
	oX = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = oX
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if oY != 48 {
		goto a8
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Ao|32 != 120 {
		goto a8
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(Ap)+uint32(_consts[100]))))
	if Aq&8 == 0 {
		goto a8
	}
	gG = s + 3
	kQ = 3
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[100]))))
	if Ar&8 == 0 {
		goto lH
	}
lI:
	gG = gG + 1
	kQ = kQ + 1
	goto lG
em:
	An = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if 245 < uint32((An-58)&255) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto c
lJ:
	oV = oP
	kO = 1
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oV == bM {
		goto lL
	}
	ut = kO
lM:
	kP = ut + 1
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(kP)))))
	if oW != 0 {
		oV = oW
		kO = kP
		goto lK
	}
	d7 = kP
	goto aI
el:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto c
ek:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto c
ej:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto c
d6:
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Al != 124 {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	goto B
eb:
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Ak != 61 {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto B
d9:
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch Aj - 61 {
	case 0:
		goto lP
	case 1:
		goto lQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto c
d8:
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch Ai - 60 {
	case 0:
		goto lR
	case 1:
		goto lS
	case 2:
		goto lT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto c
ea:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Ah == 61 {
		goto lU
	}
	us = 1
lV:
	F = us
	goto n
ei:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto c
ec:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Af != 42 {
		goto b4
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if oS == 0 {
		goto b4
	}
	c0 = s + 3
	oT = oS
	d2 = 3
lW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oT == 42 {
		goto lX
	}
lY:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if oU == 0 {
		ur = d2
		goto b7
	}
	c0 = c0 + 1
	oT = oU
	d2 = d2 + 1
	goto lW
eh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto c
eg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto c
ef:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
ee:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto c
ed:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto c
d7:
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	oR = Ac - 45
	if oR != 0 {
		goto lZ
	}
	gF = s + 2
	kN = 2
l0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	switch Ad {
	case 0, 10:
		goto l1
	default:
	}
	gF = gF + 1
	kN = kN + 1
	goto l0
d3:
	gE = s + 1
	uo = d1
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	up = uo + 1
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	oQ = 1
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(Aa)+uint32(_consts[100]))))
	if Ab&oQ != 0 {
		gE = gE + oQ
		uo = up
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	aY = up
	goto U
d4:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if oP != 0 {
		goto lJ
	}
	d7 = 1
	goto aI
d5:
	if bM != 93 {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	F = 1
	goto n
l3:
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto c
l4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if Ae == 62 {
		goto l5
	}
	uq = 2
l6:
	F = uq
	goto n
lZ:
	if oR == 17 {
		goto l4
	}
	goto l3
l1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	aY = kN
	goto U
l5:
	uq = 3
	goto l6
b7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	aY = ur
	goto U
l7:
	ur = d2 + 1
	goto b7
lX:
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if Ag == 47 {
		goto l7
	}
	goto lY
lU:
	us = 2
	goto lV
lR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	goto B
lT:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto B
lS:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	goto B
lQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	goto B
lP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	goto B
lO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto c
lN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto c
l8:
	if bM == 39 {
		goto l9
	}
	k1 = d3
	goto a7
lL:
	d3 = kO + 1
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(d3)))))
	if Am != bM {
		goto l8
	}
	ut = d3
	goto lM
l9:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	aY = d3
	goto U
lH:
	if gH != 95 {
		bR = gH
		am = kQ
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto lI
lx:
	uA = 1
	goto lC
lz:
	uz = ak
	kT = aV + 1
	goto lB
lA:
	gL = s + base.I32_wrap_i64(ak) + 1
	kS = ak + 1
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if c1 == 0 {
		goto mb
	}
	ux = kS + 1
	if c1 != 41 {
		goto mc
	}
md:
	if c1 == 41 {
		aX = ux
		goto ag
	}
mb:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	F = kS
	goto n
mc:
	o2 = 1
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[100]))))
	if Au&o2 == 0 {
		gL = gL + o2
		kS = ux
		goto ma
	}
	goto md
lv:
	al = R + 1
	goto K
b8:
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = AG
	goto b5
lw:
	o7 = o6
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = o7 & 255
	Fz = int64(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[103]))))
	if R != Fz {
		goto aJ
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[104]))))
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+uint32(_consts[105]))))
	if o5&223 != AB {
		goto aJ
	}
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+uint32(_consts[106]))))
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if AC != AD&223 {
		goto aJ
	}
	if R < 3 {
		goto b8
	}
	gO = s + 2
	gP = gN + 11113074
	uC = R - 2
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if AE != AF&223 {
		goto aJ
	}
	o8 = 1
	uD = uC - 1
	if base.B2i32(uD == 0) == 0 {
		gO = gO + o8
		gP = gP + o8
		uC = uD
		goto mf
	}
	goto b8
aJ:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[107]))))
	if o9 != 0 {
		o7 = o9
		goto me
	}
	goto b5
lp:
	uF = 1
	if d5&uF == 0 {
		uG = d5
		uH = uF
		goto lt
	}
	goto lq
ls:
	gR = gR + 1
	kW = kW + 1
	goto lr
b9:
	if bQ|32 != 101 {
		bR = bQ
		am = aW
		goto aq
	}
	pk = s + pi
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+1))))
	if uint32((pl-58)&255) <= 245 {
		goto mg
	}
mh:
	if pj == 156 {
		goto mi
	}
mj:
	g0 = base.I32_wrap_i64(aW) + s + 2
	k0 = aW + 2
mk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if uint32((g1-58)&255) <= 245 {
		goto ml
	}
mm:
	g0 = g0 + 1
	k0 = k0 + 1
	goto mk
ca:
	bP = pf
	gV = bO
	gX = 154
	kY = d6
	gU = bP
	pg = gV
	gW = gX
	kX = kY
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gU == 0 {
		goto mn
	}
	gY = base.I32_wrap_i64(kX)
	uK = kX
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = gY + 1
	kZ = uK + 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+(s+1)))))
	if 245 < uint32((gZ-58)&255) {
		gY = ph
		uK = kZ
		goto mo
	}
	if gZ != 95 {
		pi = ph
		bQ = gZ
		pj = pg
		aW = kZ
		goto b9
	}
	bP = 0
	gX = 183
	kY = kZ
	gU = bP
	gW = gX
	kX = kY
	goto cb
mp:
	pf = 1
	goto ca
ll:
	if bN == 95 {
		pd = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = pd
		pe = pd
		goto lm
	}
	if bN != 46 {
		pi = c3
		bQ = bN
		pj = bO
		aW = d6
		goto b9
	}
	if bO != 156 {
		goto mp
	}
	pf = 0
	goto ca
mn:
	*(*int32)(unsafe.Add(a, uint32(g))) = gW
	bP = 1
	gV = gW
	gU = bP
	pg = gV
	goto cb
mg:
	switch pl - 43 {
	case 0, 2:
	default:
		bR = bQ
		am = aW
		goto aq
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(pk+2))))
	if uint32((AO-58)&255) < 246 {
		bR = bQ
		am = aW
		goto aq
	}
	goto mh
mi:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto mj
ml:
	if g1 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto mm
	}
	bR = g1
	am = k0
	goto aq
C:
	G = 2
	goto o
V:
	G = a2
	goto o
a9:
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	a2 = lg
	goto V
aK:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	a2 = ee
	goto V
ar:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[100]))))
	if BA&70 == 0 {
		a1 = ap
		goto ah
	}
	hu = base.I32_wrap_i64(ap) + t + 1
	va = ap
mq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	vb = va + 1
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(BB)+uint32(_consts[100]))))
	if BC&70 != 0 {
		hu = hu + 1
		va = vb
		goto mq
	}
	a1 = vb
	goto ah
ba:
	c7 = 0
	bT = pw
	bU = pv
	ed = d8
mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bT-58)&255) <= 245 {
		goto ms
	}
	pM = bU
mt:
	By = int32(*(*uint8)(unsafe.Add(a, uint32(c7+(t+1)))))
	c7 = c7 + 1
	bT = By
	bU = pM
	ed = ed + 1
	goto mr
L:
	hl = t + base.I32_wrap_i64(ao)
	u7 = ao - 1
mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u8 = u7 + 1
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(Bw)+uint32(_consts[100]))))
	if Bx&70 != 0 {
		hl = hl + 1
		u7 = u8
		goto mu
	}
	lg = u8
	goto a9
cc:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto d
eO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	G = 0
	goto o
eP:
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Bu != 187 {
		ao = cx
		goto L
	}
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if Bv != 191 {
		ao = cx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	G = 3
	goto o
eq:
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Bs != 39 {
		ao = cx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	pI = t + 1
	u3 = 1
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = u3 + 1
	hi = pI + 1
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+uint32(_consts[100]))))
	if Bt&8 != 0 {
		pI = hi
		u3 = ec
		goto mv
	}
	if pJ == 39 {
		goto mw
	}
mx:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	hj = hi
	lb = ec
my:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	pK = 0
	if base.B2i32(hk == pK)|base.B2i32(hk == 39) == pK {
		goto mz
	}
	u5 = lb
	u6 = base.I64_extend_i32_u(base.B2i32(hk != 0))
mA:
	G = u6 + u5
	goto o
er:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(Bh)+uint32(_consts[99]))))
	if 2 < uint32(Bi) {
		ao = cx
		goto L
	}
	he = t + 2
	u0 = 1
mB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = u0 + 1
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(pC)+uint32(_consts[99]))))
	if uint32(Bj) < 3 {
		he = he + 1
		u0 = S
		goto mB
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(pC)+uint32(_consts[100]))))
	if Bk&70 != 0 {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(S)-1))))
	FA = int64(*(*uint8)(unsafe.Add(a, uint32(Bl)+uint32(_consts[79]))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	FB = int64(*(*uint8)(unsafe.Add(a, uint32(pD)+uint32(_consts[79]))))
	FC = base.I64_rem_s(FA*3^FB<<2^S, int64(127))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FC))+uint32(_consts[101]))))
	if pE != 0 {
		goto mD
	}
cd:
	G = S
	goto o
es:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	py = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if py == 0 {
		goto mE
	}
	pz = py
	an = 1
	aZ = d8
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = pz & 255
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+uint32(_consts[100]))))
	if Be&70 != 0 {
		goto mG
	}
	if base.B2i32(hc != 40)|base.B2i32(aZ <= 0) == 0 {
		goto mH
	}
	if hc != 58 {
		eb = an
		la = aZ
		goto ce
	}
	uX = an + 1
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(uX)))))
	if Bg != 58 {
		eb = an
		la = aZ
		goto ce
	}
	uY = uX
	k8 = aZ
mI:
	k9 = uY + 1
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(k9)))))
	if pB != 0 {
		pz = pB
		an = k9
		aZ = k8
		goto mF
	}
	eb = k9
	la = k8
ce:
	if la != 0 {
		a1 = eb
		goto ah
	}
	uZ = eb
mJ:
	ee = uZ
	goto aK
et:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	hb = t + 1
	uU = d8
mK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uV = uU + 1
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if 246 <= uint32((Bd-58)&255) {
		hb = hb + 1
		uU = uV
		goto mK
	}
	a1 = uV
	goto ah
mL:
	ha = t + 1
	k6 = 1
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if px == 0 {
		ee = k6
		goto aK
	}
	uT = k6 + 1
	if px != 93 {
		ha = ha + 1
		k6 = uT
		goto mM
	}
	lg = uT
	goto a9
br:
	pv = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = pv
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if pw != 48 {
		goto ba
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A9|32 != 120 {
		goto ba
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(Ba)+uint32(_consts[100]))))
	if Bb&8 == 0 {
		goto ba
	}
	g8 = t + 3
	k5 = 3
mN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[100]))))
	if Bc&8 == 0 {
		goto mO
	}
mP:
	g8 = g8 + 1
	k5 = k5 + 1
	goto mN
eN:
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if 245 < uint32((A8-58)&255) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto d
mQ:
	pt = pn
	k3 = 1
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pt == bS {
		goto mS
	}
	uS = k3
mT:
	k4 = uS + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(k4)))))
	if pu != 0 {
		pt = pu
		k3 = k4
		goto mR
	}
	ee = k4
	goto aK
eM:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto d
eL:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto d
eK:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto d
ex:
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A6 != 124 {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	goto C
eC:
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A5 != 61 {
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto C
eA:
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch A4 - 61 {
	case 0:
		goto mW
	case 1:
		goto mX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto d
ez:
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch A3 - 60 {
	case 0:
		goto mY
	case 1:
		goto mZ
	case 2:
		goto m0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto d
eB:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A2 == 61 {
		goto m1
	}
	uR = 1
m2:
	G = uR
	goto o
eJ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto d
eD:
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A0 != 42 {
		goto cc
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if pq == 0 {
		goto cc
	}
	c4 = t + 3
	pr = pq
	d9 = 3
m3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pr == 42 {
		goto m4
	}
m5:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if ps == 0 {
		uQ = d9
		goto cf
	}
	c4 = c4 + 1
	pr = ps
	d9 = d9 + 1
	goto m3
eI:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto d
eH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto d
eG:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto d
eF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto d
eE:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto d
ey:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	pp = AX - 45
	if pp != 0 {
		goto m6
	}
	g7 = t + 2
	k2 = 2
m7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	switch AY {
	case 0, 10:
		goto m8
	default:
	}
	g7 = g7 + 1
	k2 = k2 + 1
	goto m7
eu:
	g6 = t + 1
	uN = d8
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uO = uN + 1
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	po = 1
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(AV)+uint32(_consts[100]))))
	if AW&po != 0 {
		g6 = g6 + po
		uN = uO
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	a2 = uO
	goto V
ev:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if pn != 0 {
		goto mQ
	}
	ee = 1
	goto aK
ew:
	if bS != 93 {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	G = 1
	goto o
na:
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto d
nb:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if AZ == 62 {
		goto nc
	}
	uP = 2
nd:
	G = uP
	goto o
m6:
	if pp == 17 {
		goto nb
	}
	goto na
m8:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	a2 = k2
	goto V
nc:
	uP = 3
	goto nd
cf:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	a2 = uQ
	goto V
ne:
	uQ = d9 + 1
	goto cf
m4:
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if A1 == 47 {
		goto ne
	}
	goto m5
m1:
	uR = 2
	goto m2
mY:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	goto C
m0:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto C
mZ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	goto C
mX:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	goto C
mW:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	goto C
mV:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto d
mU:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto d
nf:
	if bS == 39 {
		goto ng
	}
	lg = ea
	goto a9
mS:
	ea = k3 + 1
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(ea)))))
	if A7 != bS {
		goto nf
	}
	uS = ea
	goto mT
ng:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	a2 = ea
	goto V
mO:
	if g9 != 95 {
		bX = g9
		ap = k5
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto mP
mE:
	uZ = 1
	goto mJ
mG:
	uY = an
	k8 = aZ + 1
	goto mI
mH:
	hd = t + base.I32_wrap_i64(an) + 1
	k7 = an + 1
nh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if c5 == 0 {
		goto ni
	}
	uW = k7 + 1
	if c5 != 41 {
		goto nj
	}
nk:
	if c5 == 41 {
		a1 = uW
		goto ah
	}
ni:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	G = k7
	goto o
nj:
	pA = 1
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[100]))))
	if Bf&pA == 0 {
		hd = hd + pA
		k7 = uW
		goto nh
	}
	goto nk
mC:
	ao = S + 1
	goto L
cg:
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = Br
	goto cd
mD:
	pF = pE
nl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = pF & 255
	FD = int64(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[103]))))
	if S != FD {
		goto aL
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[104]))))
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[105]))))
	if pD&223 != Bm {
		goto aL
	}
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[106]))))
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Bn != Bo&223 {
		goto aL
	}
	if S < 3 {
		goto cg
	}
	hg = t + 2
	hh = hf + 11113074
	u1 = S - 2
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	if Bp != Bq&223 {
		goto aL
	}
	pG = 1
	u2 = u1 - 1
	if base.B2i32(u2 == 0) == 0 {
		hg = hg + pG
		hh = hh + pG
		u1 = u2
		goto nm
	}
	goto cg
aL:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[107]))))
	if pH != 0 {
		pF = pH
		goto nl
	}
	goto cd
mw:
	u4 = 1
	if ec&u4 == 0 {
		u5 = ec
		u6 = u4
		goto mA
	}
	goto mx
mz:
	hj = hj + 1
	lb = lb + 1
	goto my
ch:
	if bW|32 != 101 {
		bX = bW
		ap = a0
		goto ar
	}
	pS = t + pQ
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS+1))))
	if uint32((pT-58)&255) <= 245 {
		goto nn
	}
no:
	if pR == 156 {
		goto np
	}
nq:
	hs = base.I32_wrap_i64(a0) + t + 2
	lf = a0 + 2
nr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if uint32((ht-58)&255) <= 245 {
		goto ns
	}
nt:
	hs = hs + 1
	lf = lf + 1
	goto nr
ci:
	bV = pN
	hn = bU
	hp = 154
	ld = ed
	hm = bV
	pO = hn
	ho = hp
	lc = ld
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hm == 0 {
		goto nu
	}
	hq = base.I32_wrap_i64(lc)
	u9 = lc
nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pP = hq + 1
	le = u9 + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq+(t+1)))))
	if 245 < uint32((hr-58)&255) {
		hq = pP
		u9 = le
		goto nv
	}
	if hr != 95 {
		pQ = pP
		bW = hr
		pR = pO
		a0 = le
		goto ch
	}
	bV = 0
	hp = 183
	ld = le
	hm = bV
	ho = hp
	lc = ld
	goto cj
nw:
	pN = 1
	goto ci
ms:
	if bT == 95 {
		pL = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = pL
		pM = pL
		goto mt
	}
	if bT != 46 {
		pQ = c7
		bW = bT
		pR = bU
		a0 = ed
		goto ch
	}
	if bU != 156 {
		goto nw
	}
	pN = 0
	goto ci
nu:
	*(*int32)(unsafe.Add(a, uint32(h))) = ho
	bV = 1
	hn = ho
	hm = bV
	pO = hn
	goto cj
nn:
	switch pT - 43 {
	case 0, 2:
	default:
		bX = bW
		ap = a0
		goto ar
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(pS+2))))
	if uint32((Bz-58)&255) < 246 {
		bX = bW
		ap = a0
		goto ar
	}
	goto no
np:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto nq
ns:
	if ht == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto nt
	}
	bX = ht
	ap = lf
	goto ar
nx:
	hX = hW
	goto bs
D:
	H = 2
	goto p
W:
	H = a6
	goto p
bb:
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	a6 = lv
	goto W
aM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	a6 = el
	goto W
as:
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[100]))))
	if Cj&70 == 0 {
		a5 = as
		goto ai
	}
	hV = base.I32_wrap_i64(as) + u + 1
	vz = as
ny:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	vA = vz + 1
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(Ck)+uint32(_consts[100]))))
	if Cl&70 != 0 {
		hV = hV + 1
		vz = vA
		goto ny
	}
	a5 = vA
	goto ai
bc:
	dc = 0
	bZ = p4
	b0 = p3
	ek = ef
nz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bZ-58)&255) <= 245 {
		goto nA
	}
	qk = b0
nB:
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(dc+(u+1)))))
	dc = dc + 1
	bZ = Ch
	b0 = qk
	ek = ek + 1
	goto nz
M:
	hM = u + base.I32_wrap_i64(ar)
	vw = ar - 1
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = vw + 1
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(Cf)+uint32(_consts[100]))))
	if Cg&70 != 0 {
		hM = hM + 1
		vw = vx
		goto nC
	}
	lv = vx
	goto bb
ck:
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	goto e
ff:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	H = 0
	goto p
fg:
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if Cd != 187 {
		ar = cy
		goto M
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if Ce != 191 {
		ar = cy
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	H = 3
	goto p
eR:
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if Cb != 39 {
		ar = cy
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 155
	qg = u + 1
	vs = 1
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = vs + 1
	hJ = qg + 1
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+uint32(_consts[100]))))
	if Cc&8 != 0 {
		qg = hJ
		vs = ej
		goto nD
	}
	if qh == 39 {
		goto nE
	}
nF:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	hK = hJ
	lq = ej
nG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	qi = 0
	if base.B2i32(hL == qi)|base.B2i32(hL == 39) == qi {
		goto nH
	}
	vu = lq
	vv = base.I64_extend_i32_u(base.B2i32(hL != 0))
nI:
	H = vv + vu
	goto p
eS:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(B0)+uint32(_consts[99]))))
	if 2 < uint32(B1) {
		ar = cy
		goto M
	}
	hF = u + 2
	vp = 1
nJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = vp + 1
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+uint32(_consts[99]))))
	if uint32(B2) < 3 {
		hF = hF + 1
		vp = T
		goto nJ
	}
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+uint32(_consts[100]))))
	if B3&70 != 0 {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(T)-1))))
	FE = int64(*(*uint8)(unsafe.Add(a, uint32(B4)+uint32(_consts[79]))))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	FF = int64(*(*uint8)(unsafe.Add(a, uint32(qb)+uint32(_consts[79]))))
	FG = base.I64_rem_s(FE*3^FF<<2^T, int64(127))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FG))+uint32(_consts[101]))))
	if qc != 0 {
		goto nL
	}
cl:
	H = T
	goto p
eT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if p6 == 0 {
		goto nM
	}
	p7 = p6
	aq = 1
	a3 = ef
nN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = p7 & 255
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[100]))))
	if BX&70 != 0 {
		goto nO
	}
	if base.B2i32(hD != 40)|base.B2i32(a3 <= 0) == 0 {
		goto nP
	}
	if hD != 58 {
		ei = aq
		lp = a3
		goto cm
	}
	vm = aq + 1
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(vm)))))
	if BZ != 58 {
		ei = aq
		lp = a3
		goto cm
	}
	vn = vm
	ln = a3
nQ:
	lo = vn + 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(lo)))))
	if p9 != 0 {
		p7 = p9
		aq = lo
		a3 = ln
		goto nN
	}
	ei = lo
	lp = ln
cm:
	if lp != 0 {
		a5 = ei
		goto ai
	}
	vo = ei
nR:
	el = vo
	goto aM
eU:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	hC = u + 1
	vj = ef
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = vj + 1
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if 246 <= uint32((BW-58)&255) {
		hC = hC + 1
		vj = vk
		goto nS
	}
	a5 = vk
	goto ai
nT:
	hB = u + 1
	ll = 1
nU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if p5 == 0 {
		el = ll
		goto aM
	}
	vi = ll + 1
	if p5 != 93 {
		hB = hB + 1
		ll = vi
		goto nU
	}
	lv = vi
	goto bb
bt:
	p3 = 156
	*(*int32)(unsafe.Add(a, uint32(i))) = p3
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if p4 != 48 {
		goto bc
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BS|32 != 120 {
		goto bc
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+uint32(_consts[100]))))
	if BU&8 == 0 {
		goto bc
	}
	hz = u + 3
	lk = 3
nV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[100]))))
	if BV&8 == 0 {
		goto nW
	}
nX:
	hz = hz + 1
	lk = lk + 1
	goto nV
fe:
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if 245 < uint32((BR-58)&255) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 142
	goto e
nY:
	p1 = pV
	li = 1
nZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p1 == bY {
		goto n0
	}
	vh = li
n1:
	lj = vh + 1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(lj)))))
	if p2 != 0 {
		p1 = p2
		li = lj
		goto nZ
	}
	el = lj
	goto aM
fd:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	goto e
fc:
	*(*int32)(unsafe.Add(a, uint32(i))) = 103
	goto e
fb:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25
	goto e
eY:
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BP != 124 {
		goto n2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 112
	goto D
e3:
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BO != 61 {
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	goto D
e1:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch BN - 61 {
	case 0:
		goto n4
	case 1:
		goto n5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 55
	goto e
e0:
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch BM - 60 {
	case 0:
		goto n6
	case 1:
		goto n7
	case 2:
		goto n8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 57
	goto e
e2:
	*(*int32)(unsafe.Add(a, uint32(i))) = 54
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BL == 61 {
		goto n9
	}
	vg = 1
oa:
	H = vg
	goto p
fa:
	*(*int32)(unsafe.Add(a, uint32(i))) = 111
	goto e
e4:
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BJ != 42 {
		goto ck
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if pY == 0 {
		goto ck
	}
	c9 = u + 3
	pZ = pY
	eg = 3
ob:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pZ == 42 {
		goto oc
	}
od:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if p0 == 0 {
		vf = eg
		goto cn
	}
	c9 = c9 + 1
	pZ = p0
	eg = eg + 1
	goto ob
e9:
	*(*int32)(unsafe.Add(a, uint32(i))) = 109
	goto e
e8:
	*(*int32)(unsafe.Add(a, uint32(i))) = 107
	goto e
e7:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto e
e6:
	*(*int32)(unsafe.Add(a, uint32(i))) = 23
	goto e
e5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 22
	goto e
eZ:
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	pX = BG - 45
	if pX != 0 {
		goto oe
	}
	hy = u + 2
	lh = 2
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	switch BH {
	case 0, 10:
		goto og
	default:
	}
	hy = hy + 1
	lh = lh + 1
	goto of
eV:
	hx = u + 1
	vc = ef
oh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vd = vc + 1
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	pW = 1
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(BE)+uint32(_consts[100]))))
	if BF&pW != 0 {
		hx = hx + pW
		vc = vd
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	a6 = vd
	goto W
eW:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if pV != 0 {
		goto nY
	}
	el = 1
	goto aM
eX:
	if bY != 93 {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	H = 1
	goto p
oi:
	*(*int32)(unsafe.Add(a, uint32(i))) = 108
	goto e
oj:
	*(*int32)(unsafe.Add(a, uint32(i))) = 113
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if BI == 62 {
		goto ok
	}
	ve = 2
ol:
	H = ve
	goto p
oe:
	if pX == 17 {
		goto oj
	}
	goto oi
og:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	a6 = lh
	goto W
ok:
	ve = 3
	goto ol
cn:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	a6 = vf
	goto W
om:
	vf = eg + 1
	goto cn
oc:
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if BK == 47 {
		goto om
	}
	goto od
n9:
	vg = 2
	goto oa
n6:
	*(*int32)(unsafe.Add(a, uint32(i))) = 105
	goto D
n8:
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	goto D
n7:
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
	goto D
n5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 106
	goto D
n4:
	*(*int32)(unsafe.Add(a, uint32(i))) = 58
	goto D
n3:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	goto e
n2:
	*(*int32)(unsafe.Add(a, uint32(i))) = 104
	goto e
on:
	if bY == 39 {
		goto oo
	}
	lv = eh
	goto bb
n0:
	eh = li + 1
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(eh)))))
	if BQ != bY {
		goto on
	}
	vh = eh
	goto n1
oo:
	*(*int32)(unsafe.Add(a, uint32(i))) = 118
	a6 = eh
	goto W
nW:
	if hA != 95 {
		b3 = hA
		as = lk
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 183
	goto nX
nM:
	vo = 1
	goto nR
nO:
	vn = aq
	ln = a3 + 1
	goto nQ
nP:
	hE = u + base.I32_wrap_i64(aq) + 1
	lm = aq + 1
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if da == 0 {
		goto oq
	}
	vl = lm + 1
	if da != 41 {
		goto or
	}
os:
	if da == 41 {
		a5 = vl
		goto ai
	}
oq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	H = lm
	goto p
or:
	p8 = 1
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[100]))))
	if BY&p8 == 0 {
		hE = hE + p8
		lm = vl
		goto op
	}
	goto os
nK:
	ar = T + 1
	goto M
co:
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = Ca
	goto cl
nL:
	qd = qc
ot:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = qd & 255
	FH = int64(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[103]))))
	if T != FH {
		goto aN
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[104]))))
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[105]))))
	if qb&223 != B5 {
		goto aN
	}
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[106]))))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if B6 != B7&223 {
		goto aN
	}
	if T < 3 {
		goto co
	}
	hH = u + 2
	hI = hG + 11113074
	vq = T - 2
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if B8 != B9&223 {
		goto aN
	}
	qe = 1
	vr = vq - 1
	if base.B2i32(vr == 0) == 0 {
		hH = hH + qe
		hI = hI + qe
		vq = vr
		goto ou
	}
	goto co
aN:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[107]))))
	if qf != 0 {
		qd = qf
		goto ot
	}
	goto cl
nE:
	vt = 1
	if ej&vt == 0 {
		vu = ej
		vv = vt
		goto nI
	}
	goto nF
nH:
	hK = hK + 1
	lq = lq + 1
	goto nG
cp:
	if b2|32 != 101 {
		b3 = b2
		as = a4
		goto as
	}
	qq = u + qo
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq+1))))
	if uint32((qr-58)&255) <= 245 {
		goto ov
	}
ow:
	if qp == 156 {
		goto ox
	}
oy:
	hT = base.I32_wrap_i64(a4) + u + 2
	lu = a4 + 2
oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if uint32((hU-58)&255) <= 245 {
		goto oA
	}
oB:
	hT = hT + 1
	lu = lu + 1
	goto oz
cq:
	b1 = ql
	hO = b0
	hQ = 154
	ls = ek
	hN = b1
	qm = hO
	hP = hQ
	lr = ls
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hN == 0 {
		goto oC
	}
	hR = base.I32_wrap_i64(lr)
	vy = lr
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qn = hR + 1
	lt = vy + 1
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR+(u+1)))))
	if 245 < uint32((hS-58)&255) {
		hR = qn
		vy = lt
		goto oD
	}
	if hS != 95 {
		qo = qn
		b2 = hS
		qp = qm
		a4 = lt
		goto cp
	}
	b1 = 0
	hQ = 183
	ls = lt
	hN = b1
	hP = hQ
	lr = ls
	goto cr
oE:
	ql = 1
	goto cq
nA:
	if bZ == 95 {
		qj = 183
		*(*int32)(unsafe.Add(a, uint32(i))) = qj
		qk = qj
		goto nB
	}
	if bZ != 46 {
		qo = dc
		b2 = bZ
		qp = b0
		a4 = ek
		goto cp
	}
	if b0 != 156 {
		goto oE
	}
	ql = 0
	goto cq
oC:
	*(*int32)(unsafe.Add(a, uint32(i))) = hP
	b1 = 1
	hO = hP
	hN = b1
	qm = hO
	goto cr
ov:
	switch qr - 43 {
	case 0, 2:
	default:
		b3 = b2
		as = a4
		goto as
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(qq+2))))
	if uint32((Ci-58)&255) < 246 {
		b3 = b2
		as = a4
		goto as
	}
	goto ow
ox:
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	goto oy
oA:
	if hU == 95 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 183
		goto oB
	}
	b3 = hU
	as = lu
	goto as
aX:
	if 0 < dd {
		c8 = dd
		hw = hW
		goto eQ
	}
	goto nx
fi:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 22
	dd = c8 - 1
	goto aX
fh:
	dd = c8 + 1
	goto aX
oF:
	m.G0 = z + 16
	m.StepsLeft = b
	return de
E:
	I = 2
	goto q
X:
	I = ba
	goto q
bd:
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	ba = lK
	goto X
aO:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	ba = es
	goto X
at:
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[100]))))
	if C2&70 == 0 {
		a9 = av
		goto aj
	}
	iq = base.I32_wrap_i64(av) + v + 1
	vY = av
oG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	vZ = vY + 1
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(C3)+uint32(_consts[100]))))
	if C4&70 != 0 {
		iq = iq + 1
		vY = vZ
		goto oG
	}
	a9 = vZ
	goto aj
be:
	di = 0
	b5 = qE
	b6 = qD
	er = em
oH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((b5-58)&255) <= 245 {
		goto oI
	}
	qU = b6
oJ:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(di+(v+1)))))
	di = di + 1
	b5 = C0
	b6 = qU
	er = er + 1
	goto oH
N:
	ih = v + base.I32_wrap_i64(au)
	vV = au - 1
oK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vW = vV + 1
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(CY)+uint32(_consts[100]))))
	if CZ&70 != 0 {
		ih = ih + 1
		vV = vW
		goto oK
	}
	lK = vW
	goto bd
cs:
	*(*int32)(unsafe.Add(a, uint32(j))) = 110
	goto f
fJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	I = 0
	goto q
fK:
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CW != 187 {
		au = cz
		goto N
	}
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if CX != 191 {
		au = cz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	I = 3
	goto q
fl:
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CU != 39 {
		au = cz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 155
	qQ = v + 1
	vR = 1
oL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = vR + 1
	id = qQ + 1
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+uint32(_consts[100]))))
	if CV&8 != 0 {
		qQ = id
		vR = eq
		goto oL
	}
	if qR == 39 {
		goto oM
	}
oN:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	ie = id
	lF = eq
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	qS = 0
	if base.B2i32(ig == qS)|base.B2i32(ig == 39) == qS {
		goto oP
	}
	vT = lF
	vU = base.I64_extend_i32_u(base.B2i32(ig != 0))
oQ:
	I = vU + vT
	goto q
fm:
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(CJ)+uint32(_consts[99]))))
	if 2 < uint32(CK) {
		au = cz
		goto N
	}
	h9 = v + 2
	vO = 1
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = vO + 1
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[99]))))
	if uint32(CL) < 3 {
		h9 = h9 + 1
		vO = U
		goto oR
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[100]))))
	if CM&70 != 0 {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(U)-1))))
	FI = int64(*(*uint8)(unsafe.Add(a, uint32(CN)+uint32(_consts[79]))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	FJ = int64(*(*uint8)(unsafe.Add(a, uint32(qL)+uint32(_consts[79]))))
	FK = base.I64_rem_s(FI*3^FJ<<2^U, int64(127))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FK))+uint32(_consts[101]))))
	if qM != 0 {
		goto oT
	}
ct:
	I = U
	goto q
fn:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if qG == 0 {
		goto oU
	}
	qH = qG
	at = 1
	a7 = em
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = qH & 255
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[100]))))
	if CG&70 != 0 {
		goto oW
	}
	if base.B2i32(h7 != 40)|base.B2i32(a7 <= 0) == 0 {
		goto oX
	}
	if h7 != 58 {
		ep = at
		lE = a7
		goto cu
	}
	vL = at + 1
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(vL)))))
	if CI != 58 {
		ep = at
		lE = a7
		goto cu
	}
	vM = vL
	lC = a7
oY:
	lD = vM + 1
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(lD)))))
	if qJ != 0 {
		qH = qJ
		at = lD
		a7 = lC
		goto oV
	}
	ep = lD
	lE = lC
cu:
	if lE != 0 {
		a9 = ep
		goto aj
	}
	vN = ep
oZ:
	es = vN
	goto aO
fo:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	h6 = v + 1
	vI = em
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = vI + 1
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if 246 <= uint32((CF-58)&255) {
		h6 = h6 + 1
		vI = vJ
		goto o0
	}
	a9 = vJ
	goto aj
o1:
	h5 = v + 1
	lA = 1
o2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if qF == 0 {
		es = lA
		goto aO
	}
	vH = lA + 1
	if qF != 93 {
		h5 = h5 + 1
		lA = vH
		goto o2
	}
	lK = vH
	goto bd
bu:
	qD = 156
	*(*int32)(unsafe.Add(a, uint32(j))) = qD
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if qE != 48 {
		goto be
	}
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CB|32 != 120 {
		goto be
	}
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(CC)+uint32(_consts[100]))))
	if CD&8 == 0 {
		goto be
	}
	h3 = v + 3
	lz = 3
o3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	CE = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+uint32(_consts[100]))))
	if CE&8 == 0 {
		goto o4
	}
o5:
	h3 = h3 + 1
	lz = lz + 1
	goto o3
fI:
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 245 < uint32((CA-58)&255) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 142
	goto f
o6:
	qB = qv
	lx = 1
o7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qB == b4 {
		goto o8
	}
	vG = lx
o9:
	ly = vG + 1
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(ly)))))
	if qC != 0 {
		qB = qC
		lx = ly
		goto o7
	}
	es = ly
	goto aO
fH:
	*(*int32)(unsafe.Add(a, uint32(j))) = 115
	goto f
fG:
	*(*int32)(unsafe.Add(a, uint32(j))) = 103
	goto f
fF:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	goto f
fs:
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cy != 124 {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 112
	goto E
fx:
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cx != 61 {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	goto E
fv:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Cw - 61 {
	case 0:
		goto pc
	case 1:
		goto pd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 55
	goto f
fu:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Cv - 60 {
	case 0:
		goto pe
	case 1:
		goto pf
	case 2:
		goto pg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 57
	goto f
fw:
	*(*int32)(unsafe.Add(a, uint32(j))) = 54
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cu == 61 {
		goto ph
	}
	vF = 1
pi:
	I = vF
	goto q
fE:
	*(*int32)(unsafe.Add(a, uint32(j))) = 111
	goto f
fy:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cs != 42 {
		goto cs
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if qy == 0 {
		goto cs
	}
	df = v + 3
	qz = qy
	en = 3
pj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qz == 42 {
		goto pk
	}
pl:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if qA == 0 {
		vE = en
		goto cv
	}
	df = df + 1
	qz = qA
	en = en + 1
	goto pj
fD:
	*(*int32)(unsafe.Add(a, uint32(j))) = 109
	goto f
fC:
	*(*int32)(unsafe.Add(a, uint32(j))) = 107
	goto f
fB:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto f
fA:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23
	goto f
fz:
	*(*int32)(unsafe.Add(a, uint32(j))) = 22
	goto f
ft:
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	qx = Cp - 45
	if qx != 0 {
		goto pm
	}
	h2 = v + 2
	lw = 2
pn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	switch Cq {
	case 0, 10:
		goto po
	default:
	}
	h2 = h2 + 1
	lw = lw + 1
	goto pn
fp:
	h1 = v + 1
	vB = em
pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = vB + 1
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	qw = 1
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(Cn)+uint32(_consts[100]))))
	if Co&qw != 0 {
		h1 = h1 + qw
		vB = vC
		goto pp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	ba = vC
	goto X
fq:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if qv != 0 {
		goto o6
	}
	es = 1
	goto aO
fr:
	if b4 != 93 {
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	I = 1
	goto q
pq:
	*(*int32)(unsafe.Add(a, uint32(j))) = 108
	goto f
pr:
	*(*int32)(unsafe.Add(a, uint32(j))) = 113
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if Cr == 62 {
		goto ps
	}
	vD = 2
pt:
	I = vD
	goto q
pm:
	if qx == 17 {
		goto pr
	}
	goto pq
po:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	ba = lw
	goto X
ps:
	vD = 3
	goto pt
cv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	ba = vE
	goto X
pu:
	vE = en + 1
	goto cv
pk:
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if Ct == 47 {
		goto pu
	}
	goto pl
ph:
	vF = 2
	goto pi
pe:
	*(*int32)(unsafe.Add(a, uint32(j))) = 105
	goto E
pg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	goto E
pf:
	*(*int32)(unsafe.Add(a, uint32(j))) = 56
	goto E
pd:
	*(*int32)(unsafe.Add(a, uint32(j))) = 106
	goto E
pc:
	*(*int32)(unsafe.Add(a, uint32(j))) = 58
	goto E
pb:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	goto f
pa:
	*(*int32)(unsafe.Add(a, uint32(j))) = 104
	goto f
pv:
	if b4 == 39 {
		goto pw
	}
	lK = eo
	goto bd
o8:
	eo = lx + 1
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(eo)))))
	if Cz != b4 {
		goto pv
	}
	vG = eo
	goto o9
pw:
	*(*int32)(unsafe.Add(a, uint32(j))) = 118
	ba = eo
	goto X
o4:
	if h4 != 95 {
		b9 = h4
		av = lz
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 183
	goto o5
oU:
	vN = 1
	goto oZ
oW:
	vM = at
	lC = a7 + 1
	goto oY
oX:
	h8 = v + base.I32_wrap_i64(at) + 1
	lB = at + 1
px:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if dg == 0 {
		goto py
	}
	vK = lB + 1
	if dg != 41 {
		goto pz
	}
pA:
	if dg == 41 {
		a9 = vK
		goto aj
	}
py:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	I = lB
	goto q
pz:
	qI = 1
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[100]))))
	if CH&qI == 0 {
		h8 = h8 + qI
		lB = vK
		goto px
	}
	goto pA
oS:
	au = U + 1
	goto N
cw:
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = CT
	goto ct
oT:
	qN = qM
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = qN & 255
	FL = int64(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[103]))))
	if U != FL {
		goto aP
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<1)+uint32(_consts[104]))))
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[105]))))
	if qL&223 != CO {
		goto aP
	}
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[106]))))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CP != CQ&223 {
		goto aP
	}
	if U < 3 {
		goto cw
	}
	ib = v + 2
	ic = ia + 11113074
	vP = U - 2
pC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if CR != CS&223 {
		goto aP
	}
	qO = 1
	vQ = vP - 1
	if base.B2i32(vQ == 0) == 0 {
		ib = ib + qO
		ic = ic + qO
		vP = vQ
		goto pC
	}
	goto cw
aP:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[107]))))
	if qP != 0 {
		qN = qP
		goto pB
	}
	goto ct
oM:
	vS = 1
	if eq&vS == 0 {
		vT = eq
		vU = vS
		goto oQ
	}
	goto oN
oP:
	ie = ie + 1
	lF = lF + 1
	goto oO
cx:
	if b8|32 != 101 {
		b9 = b8
		av = a8
		goto at
	}
	q0 = v + qY
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0+1))))
	if uint32((q1-58)&255) <= 245 {
		goto pD
	}
pE:
	if qZ == 156 {
		goto pF
	}
pG:
	io = base.I32_wrap_i64(a8) + v + 2
	lJ = a8 + 2
pH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	if uint32((ip-58)&255) <= 245 {
		goto pI
	}
pJ:
	io = io + 1
	lJ = lJ + 1
	goto pH
cy:
	b7 = qV
	ij = b6
	il = 154
	lH = er
	ii = b7
	qW = ij
	ik = il
	lG = lH
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ii == 0 {
		goto pK
	}
	im = base.I32_wrap_i64(lG)
	vX = lG
pL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qX = im + 1
	lI = vX + 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(im+(v+1)))))
	if 245 < uint32((in-58)&255) {
		im = qX
		vX = lI
		goto pL
	}
	if in != 95 {
		qY = qX
		b8 = in
		qZ = qW
		a8 = lI
		goto cx
	}
	b7 = 0
	il = 183
	lH = lI
	ii = b7
	ik = il
	lG = lH
	goto cz
pM:
	qV = 1
	goto cy
oI:
	if b5 == 95 {
		qT = 183
		*(*int32)(unsafe.Add(a, uint32(j))) = qT
		qU = qT
		goto oJ
	}
	if b5 != 46 {
		qY = di
		b8 = b5
		qZ = b6
		a8 = er
		goto cx
	}
	if b6 != 156 {
		goto pM
	}
	qV = 0
	goto cy
pK:
	*(*int32)(unsafe.Add(a, uint32(j))) = ik
	b7 = 1
	ij = ik
	ii = b7
	qW = ij
	goto cz
pD:
	switch q1 - 43 {
	case 0, 2:
	default:
		b9 = b8
		av = a8
		goto at
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0+2))))
	if uint32((C1-58)&255) < 246 {
		b9 = b8
		av = a8
		goto at
	}
	goto pE
pF:
	*(*int32)(unsafe.Add(a, uint32(j))) = 154
	goto pG
pI:
	if ip == 95 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 183
		goto pJ
	}
	b9 = ip
	av = lJ
	goto at
w:
	goto oF
fL:
	dj = 1
	it = ir
pN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = it + hZ
	k = z + 12
	et = 0
	cA = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[99]))))
	switch C5 {
	case 0:
		goto pO
	case 1:
		goto pP
	case 2, 27:
		ax = cA
		goto Y
	case 3:
		goto cA
	case 4, 5:
		goto pQ
	case 6:
		goto pR
	case 7:
		goto pS
	case 8:
		goto pT
	case 9:
		goto pU
	case 10:
		goto pV
	case 11:
		goto pW
	case 12:
		goto pX
	case 13:
		goto pY
	case 14:
		goto pZ
	case 15:
		goto p0
	case 16:
		goto p1
	case 17:
		goto p2
	case 18:
		goto p3
	case 19:
		goto p4
	case 20:
		goto p5
	case 21:
		goto p6
	case 22:
		goto p7
	case 23:
		goto p8
	case 24:
		goto p9
	case 25:
		goto qa
	case 26:
		goto qb
	default:
	case 29:
		goto qc
	case 30:
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
i:
	bd = 1
au:
	J = bd
t:
	iT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch iT - 22 {
	case 0:
		goto qe
	case 1:
		goto qf
	default:
	}
	if iT != 186 {
		iU = iT
		do = dj
		goto bf
	}
	goto w
qg:
	A = iU
	iV = rA
	goto fM
F:
	J = 2
	goto t
Z:
	J = be
	goto t
bg:
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	be = lZ
	goto Z
aQ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	be = ez
	goto Z
av:
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[100]))))
	if DL&70 == 0 {
		bd = ay
		goto au
	}
	iS = base.I32_wrap_i64(ay) + w + 1
	wn = ay
qh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	wo = wn + 1
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(DM)+uint32(_consts[100]))))
	if DN&70 != 0 {
		iS = iS + 1
		wn = wo
		goto qh
	}
	bd = wo
	goto au
bh:
	dn = 0
	cb = rb
	cc = ra
	ey = et
qi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cb-58)&255) <= 245 {
		goto qj
	}
	rr = cc
qk:
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(dn+(w+1)))))
	dn = dn + 1
	cb = DJ
	cc = rr
	ey = ey + 1
	goto qi
Y:
	iJ = w + base.I32_wrap_i64(ax)
	wk = ax - 1
ql:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wl = wk + 1
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(DH)+uint32(_consts[100]))))
	if DI&70 != 0 {
		iJ = iJ + 1
		wk = wl
		goto ql
	}
	lZ = wl
	goto bg
cB:
	*(*int32)(unsafe.Add(a, uint32(k))) = 110
	goto i
qc:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	J = 0
	goto t
qd:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if DF != 187 {
		ax = cA
		goto Y
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if DG != 191 {
		ax = cA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	J = 3
	goto t
pO:
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if DD != 39 {
		ax = cA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 155
	rn = w + 1
	wg = 1
qm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = wg + 1
	iG = rn + 1
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(ro)+uint32(_consts[100]))))
	if DE&8 != 0 {
		rn = iG
		wg = ex
		goto qm
	}
	if ro == 39 {
		goto qn
	}
qo:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	iH = iG
	lU = ex
qp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	rp = 0
	if base.B2i32(iI == rp)|base.B2i32(iI == 39) == rp {
		goto qq
	}
	wi = lU
	wj = base.I64_extend_i32_u(base.B2i32(iI != 0))
qr:
	J = wj + wi
	goto t
pP:
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(Ds)+uint32(_consts[99]))))
	if 2 < uint32(Dt) {
		ax = cA
		goto Y
	}
	iC = w + 2
	wd = 1
qs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = wd + 1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(rh)+uint32(_consts[99]))))
	if uint32(Du) < 3 {
		iC = iC + 1
		wd = V
		goto qs
	}
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(rh)+uint32(_consts[100]))))
	if Dv&70 != 0 {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(V)-1))))
	FM = int64(*(*uint8)(unsafe.Add(a, uint32(Dw)+uint32(_consts[79]))))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	FN = int64(*(*uint8)(unsafe.Add(a, uint32(ri)+uint32(_consts[79]))))
	FO = base.I64_rem_s(FM*3^FN<<2^V, int64(127))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FO))+uint32(_consts[101]))))
	if rj != 0 {
		goto qu
	}
cC:
	J = V
	goto t
pQ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if rd == 0 {
		goto qv
	}
	re = rd
	aw = 1
	bb = et
qw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = re & 255
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[100]))))
	if Dp&70 != 0 {
		goto qx
	}
	if base.B2i32(iA != 40)|base.B2i32(bb <= 0) == 0 {
		goto qy
	}
	if iA != 58 {
		ew = aw
		lT = bb
		goto cD
	}
	wa = aw + 1
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(wa)))))
	if Dr != 58 {
		ew = aw
		lT = bb
		goto cD
	}
	wb = wa
	lR = bb
qz:
	lS = wb + 1
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(lS)))))
	if rg != 0 {
		re = rg
		aw = lS
		bb = lR
		goto qw
	}
	ew = lS
	lT = lR
cD:
	if lT != 0 {
		bd = ew
		goto au
	}
	wc = ew
qA:
	ez = wc
	goto aQ
pR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	iz = w + 1
	v7 = et
qB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v8 = v7 + 1
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if 246 <= uint32((Do-58)&255) {
		iz = iz + 1
		v7 = v8
		goto qB
	}
	bd = v8
	goto au
qC:
	iy = w + 1
	lP = 1
qD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if rc == 0 {
		ez = lP
		goto aQ
	}
	v6 = lP + 1
	if rc != 93 {
		iy = iy + 1
		lP = v6
		goto qD
	}
	lZ = v6
	goto bg
cA:
	ra = 156
	*(*int32)(unsafe.Add(a, uint32(k))) = ra
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rb != 48 {
		goto bh
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dk|32 != 120 {
		goto bh
	}
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(Dl)+uint32(_consts[100]))))
	if Dm&8 == 0 {
		goto bh
	}
	iw = w + 3
	lO = 3
qE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[100]))))
	if Dn&8 == 0 {
		goto qF
	}
qG:
	iw = iw + 1
	lO = lO + 1
	goto qE
qb:
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if 245 < uint32((Dj-58)&255) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 142
	goto i
qH:
	q8 = q2
	lM = 1
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q8 == ca {
		goto qJ
	}
	v5 = lM
qK:
	lN = v5 + 1
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(lN)))))
	if q9 != 0 {
		q8 = q9
		lM = lN
		goto qI
	}
	ez = lN
	goto aQ
qa:
	*(*int32)(unsafe.Add(a, uint32(k))) = 115
	goto i
p9:
	*(*int32)(unsafe.Add(a, uint32(k))) = 103
	goto i
p8:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25
	goto i
pV:
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dh != 124 {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 112
	goto F
p0:
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dg != 61 {
		goto qM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	goto F
pY:
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch Df - 61 {
	case 0:
		goto qN
	case 1:
		goto qO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 55
	goto i
pX:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch De - 60 {
	case 0:
		goto qP
	case 1:
		goto qQ
	case 2:
		goto qR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 57
	goto i
pZ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 54
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dd == 61 {
		goto qS
	}
	v4 = 1
qT:
	J = v4
	goto t
p7:
	*(*int32)(unsafe.Add(a, uint32(k))) = 111
	goto i
p1:
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Db != 42 {
		goto cB
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if q5 == 0 {
		goto cB
	}
	dk = w + 3
	q6 = q5
	eu = 3
qU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q6 == 42 {
		goto qV
	}
qW:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if q7 == 0 {
		v3 = eu
		goto cE
	}
	dk = dk + 1
	q6 = q7
	eu = eu + 1
	goto qU
p6:
	*(*int32)(unsafe.Add(a, uint32(k))) = 109
	goto i
p5:
	*(*int32)(unsafe.Add(a, uint32(k))) = 107
	goto i
p4:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto i
p3:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23
	goto i
p2:
	*(*int32)(unsafe.Add(a, uint32(k))) = 22
	goto i
pW:
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	q4 = C8 - 45
	if q4 != 0 {
		goto qX
	}
	iv = w + 2
	lL = 2
qY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	switch C9 {
	case 0, 10:
		goto qZ
	default:
	}
	iv = iv + 1
	lL = lL + 1
	goto qY
pS:
	iu = w + 1
	v0 = et
q0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = v0 + 1
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	q3 = 1
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(C6)+uint32(_consts[100]))))
	if C7&q3 != 0 {
		iu = iu + q3
		v0 = v1
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	be = v1
	goto Z
pT:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if q2 != 0 {
		goto qH
	}
	ez = 1
	goto aQ
pU:
	if ca != 93 {
		goto qC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	J = 1
	goto t
q1:
	*(*int32)(unsafe.Add(a, uint32(k))) = 108
	goto i
q2:
	*(*int32)(unsafe.Add(a, uint32(k))) = 113
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if Da == 62 {
		goto q3
	}
	v2 = 2
q4:
	J = v2
	goto t
qX:
	if q4 == 17 {
		goto q2
	}
	goto q1
qZ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	be = lL
	goto Z
q3:
	v2 = 3
	goto q4
cE:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	be = v3
	goto Z
q5:
	v3 = eu + 1
	goto cE
qV:
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Dc == 47 {
		goto q5
	}
	goto qW
qS:
	v4 = 2
	goto qT
qP:
	*(*int32)(unsafe.Add(a, uint32(k))) = 105
	goto F
qR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	goto F
qQ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 56
	goto F
qO:
	*(*int32)(unsafe.Add(a, uint32(k))) = 106
	goto F
qN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 58
	goto F
qM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	goto i
qL:
	*(*int32)(unsafe.Add(a, uint32(k))) = 104
	goto i
q6:
	if ca == 39 {
		goto q7
	}
	lZ = ev
	goto bg
qJ:
	ev = lM + 1
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(ev)))))
	if Di != ca {
		goto q6
	}
	v5 = ev
	goto qK
q7:
	*(*int32)(unsafe.Add(a, uint32(k))) = 118
	be = ev
	goto Z
qF:
	if ix != 95 {
		cf = ix
		ay = lO
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 183
	goto qG
qv:
	wc = 1
	goto qA
qx:
	wb = aw
	lR = bb + 1
	goto qz
qy:
	iB = w + base.I32_wrap_i64(aw) + 1
	lQ = aw + 1
q8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	if dl == 0 {
		goto q9
	}
	v9 = lQ + 1
	if dl != 41 {
		goto ra
	}
rb:
	if dl == 41 {
		bd = v9
		goto au
	}
q9:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	J = lQ
	goto t
ra:
	rf = 1
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[100]))))
	if Dq&rf == 0 {
		iB = iB + rf
		lQ = v9
		goto q8
	}
	goto rb
qt:
	ax = V + 1
	goto Y
cF:
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = DC
	goto cC
qu:
	rk = rj
rc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = rk & 255
	FP = int64(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[103]))))
	if V != FP {
		goto aR
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[104]))))
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[105]))))
	if ri&223 != Dx {
		goto aR
	}
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[106]))))
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dy != Dz&223 {
		goto aR
	}
	if V < 3 {
		goto cF
	}
	iE = w + 2
	iF = iD + 11113074
	we = V - 2
rd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if DA != DB&223 {
		goto aR
	}
	rl = 1
	wf = we - 1
	if base.B2i32(wf == 0) == 0 {
		iE = iE + rl
		iF = iF + rl
		we = wf
		goto rd
	}
	goto cF
aR:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[107]))))
	if rm != 0 {
		rk = rm
		goto rc
	}
	goto cC
qn:
	wh = 1
	if ex&wh == 0 {
		wi = ex
		wj = wh
		goto qr
	}
	goto qo
qq:
	iH = iH + 1
	lU = lU + 1
	goto qp
cG:
	if ce|32 != 101 {
		cf = ce
		ay = bc
		goto av
	}
	rx = w + rv
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(rx+1))))
	if uint32((ry-58)&255) <= 245 {
		goto re
	}
rf:
	if rw == 156 {
		goto rg
	}
rh:
	iQ = base.I32_wrap_i64(bc) + w + 2
	lY = bc + 2
ri:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	if uint32((iR-58)&255) <= 245 {
		goto rj
	}
rk:
	iQ = iQ + 1
	lY = lY + 1
	goto ri
cH:
	cd = rs
	iL = cc
	iN = 154
	lW = ey
	iK = cd
	rt = iL
	iM = iN
	lV = lW
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iK == 0 {
		goto rl
	}
	iO = base.I32_wrap_i64(lV)
	wm = lV
rm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ru = iO + 1
	lX = wm + 1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+(w+1)))))
	if 245 < uint32((iP-58)&255) {
		iO = ru
		wm = lX
		goto rm
	}
	if iP != 95 {
		rv = ru
		ce = iP
		rw = rt
		bc = lX
		goto cG
	}
	cd = 0
	iN = 183
	lW = lX
	iK = cd
	iM = iN
	lV = lW
	goto cI
rn:
	rs = 1
	goto cH
qj:
	if cb == 95 {
		rq = 183
		*(*int32)(unsafe.Add(a, uint32(k))) = rq
		rr = rq
		goto qk
	}
	if cb != 46 {
		rv = dn
		ce = cb
		rw = cc
		bc = ey
		goto cG
	}
	if cc != 156 {
		goto rn
	}
	rs = 0
	goto cH
rl:
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	cd = 1
	iL = iM
	iK = cd
	rt = iL
	goto cI
re:
	switch ry - 43 {
	case 0, 2:
	default:
		cf = ce
		ay = bc
		goto av
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(rx+2))))
	if uint32((DK-58)&255) < 246 {
		cf = ce
		ay = bc
		goto av
	}
	goto rf
rg:
	*(*int32)(unsafe.Add(a, uint32(k))) = 154
	goto rh
rj:
	if iR == 95 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 183
		goto rk
	}
	cf = iR
	ay = lY
	goto av
bf:
	rA = it + base.I32_wrap_i64(J)
	if 0 < do {
		dj = do
		it = rA
		goto pN
	}
	goto qg
qf:
	rz = 22
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = rz
	iU = rz
	do = dj - 1
	goto bf
qe:
	iU = 22
	do = dj + 1
	goto bf
fN:
	rC = base.B2i32(uint32(rB) <= 12)
	goto fO
fP:
	if 3 <= uint32(A-23) {
		goto fQ
	}
	goto w
fR:
	if bz != 126 {
		goto w
	}
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = rD
	rE = iV + hZ
	iW = rD
ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = iW + rE
	l = z + 12
	eA = 0
	cB = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[99]))))
	switch DO {
	case 0:
		goto rp
	case 1:
		goto rq
	case 2, 27:
		aA = cB
		goto aa
	case 3:
		goto cJ
	case 4, 5:
		goto rr
	case 6:
		goto rs
	case 7:
		goto rt
	case 8:
		goto ru
	case 9:
		goto rv
	case 10:
		goto rw
	case 11:
		goto rx
	case 12:
		goto ry
	case 13:
		goto rz
	case 14:
		goto rA
	case 15:
		goto rB
	case 16:
		goto rC
	case 17:
		goto rD
	case 18:
		goto rE
	case 19:
		goto rF
	case 20:
		goto rG
	case 21:
		goto rH
	case 22:
		goto rI
	case 23:
		goto rJ
	case 24:
		goto rK
	case 25:
		goto rL
	case 26:
		goto rM
	default:
	case 29:
		goto rN
	case 30:
		goto rO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
j:
	bh = 1
aw:
	K = bh
u:
	sc = iW + base.I32_wrap_i64(K)
	jm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if jm&-2 == 184 {
		iW = sc
		goto ro
	}
	if jm == 22 {
		goto rP
	}
	sL = jm
rQ:
	if sL != 132 {
		goto w
	}
	goto fS
G:
	K = 2
	goto u
ab:
	K = bi
	goto u
bi:
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	bi = mg
	goto ab
aS:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	bi = eG
	goto ab
ax:
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[100]))))
	if Eu&70 == 0 {
		bh = aB
		goto aw
	}
	jl = base.I32_wrap_i64(aB) + x + 1
	wM = aB
rR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	wN = wM + 1
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(Ev)+uint32(_consts[100]))))
	if Ew&70 != 0 {
		jl = jl + 1
		wM = wN
		goto rR
	}
	bh = wN
	goto aw
bj:
	ds = 0
	ch = rO
	ci = rN
	eF = eA
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ch-58)&255) <= 245 {
		goto rT
	}
	r4 = ci
rU:
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(ds+(x+1)))))
	ds = ds + 1
	ch = Es
	ci = r4
	eF = eF + 1
	goto rS
aa:
	jc = x + base.I32_wrap_i64(aA)
	wJ = aA - 1
rV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = wJ + 1
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(Eq)+uint32(_consts[100]))))
	if Er&70 != 0 {
		jc = jc + 1
		wJ = wK
		goto rV
	}
	mg = wK
	goto bi
cK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 110
	goto j
rN:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	K = 0
	goto u
rO:
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if Eo != 187 {
		aA = cB
		goto aa
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if Ep != 191 {
		aA = cB
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	K = 3
	goto u
rp:
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if Em != 39 {
		aA = cB
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 155
	r0 = x + 1
	wF = 1
rW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = wF + 1
	i9 = r0 + 1
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	En = int32(*(*uint8)(unsafe.Add(a, uint32(r1)+uint32(_consts[100]))))
	if En&8 != 0 {
		r0 = i9
		wF = eE
		goto rW
	}
	if r1 == 39 {
		goto rX
	}
rY:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	ja = i9
	mb = eE
rZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	r2 = 0
	if base.B2i32(jb == r2)|base.B2i32(jb == 39) == r2 {
		goto r0
	}
	wH = mb
	wI = base.I64_extend_i32_u(base.B2i32(jb != 0))
r1:
	K = wI + wH
	goto u
rq:
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(Eb)+uint32(_consts[99]))))
	if 2 < uint32(Ec) {
		aA = cB
		goto aa
	}
	i5 = x + 2
	wC = 1
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = wC + 1
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+uint32(_consts[99]))))
	if uint32(Ed) < 3 {
		i5 = i5 + 1
		wC = W
		goto r2
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+uint32(_consts[100]))))
	if Ee&70 != 0 {
		goto r3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(W)-1))))
	FQ = int64(*(*uint8)(unsafe.Add(a, uint32(Ef)+uint32(_consts[79]))))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	FR = int64(*(*uint8)(unsafe.Add(a, uint32(rV)+uint32(_consts[79]))))
	FS = base.I64_rem_s(FQ*3^FR<<2^W, int64(127))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FS))+uint32(_consts[101]))))
	if rW != 0 {
		goto r4
	}
cL:
	K = W
	goto u
rr:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if rQ == 0 {
		goto r5
	}
	rR = rQ
	az = 1
	bf = eA
r6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = rR & 255
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[100]))))
	if D8&70 != 0 {
		goto r7
	}
	if base.B2i32(i3 != 40)|base.B2i32(bf <= 0) == 0 {
		goto r8
	}
	if i3 != 58 {
		eD = az
		ma = bf
		goto cM
	}
	wz = az + 1
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(wz)))))
	if Ea != 58 {
		eD = az
		ma = bf
		goto cM
	}
	wA = wz
	l8 = bf
r9:
	l9 = wA + 1
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(l9)))))
	if rT != 0 {
		rR = rT
		az = l9
		bf = l8
		goto r6
	}
	eD = l9
	ma = l8
cM:
	if ma != 0 {
		bh = eD
		goto aw
	}
	wB = eD
sa:
	eG = wB
	goto aS
rs:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	i2 = x + 1
	ww = eA
sb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = ww + 1
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	if 246 <= uint32((D7-58)&255) {
		i2 = i2 + 1
		ww = wx
		goto sb
	}
	bh = wx
	goto aw
sc:
	i1 = x + 1
	l6 = 1
sd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	if rP == 0 {
		eG = l6
		goto aS
	}
	wv = l6 + 1
	if rP != 93 {
		i1 = i1 + 1
		l6 = wv
		goto sd
	}
	mg = wv
	goto bi
cJ:
	rN = 156
	*(*int32)(unsafe.Add(a, uint32(l))) = rN
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if rO != 48 {
		goto bj
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if D3|32 != 120 {
		goto bj
	}
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(D4)+uint32(_consts[100]))))
	if D5&8 == 0 {
		goto bj
	}
	iZ = x + 3
	l5 = 3
se:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+uint32(_consts[100]))))
	if D6&8 == 0 {
		goto sf
	}
sg:
	iZ = iZ + 1
	l5 = l5 + 1
	goto se
rM:
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if 245 < uint32((D2-58)&255) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 142
	goto j
sh:
	rL = rF
	l3 = 1
si:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rL == cg {
		goto sj
	}
	wu = l3
sk:
	l4 = wu + 1
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(l4)))))
	if rM != 0 {
		rL = rM
		l3 = l4
		goto si
	}
	eG = l4
	goto aS
rL:
	*(*int32)(unsafe.Add(a, uint32(l))) = 115
	goto j
rK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 103
	goto j
rJ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25
	goto j
rw:
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if D0 != 124 {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 112
	goto G
rB:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if DZ != 61 {
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto G
rz:
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	switch DY - 61 {
	case 0:
		goto sn
	case 1:
		goto so
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 55
	goto j
ry:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	switch DX - 60 {
	case 0:
		goto sp
	case 1:
		goto sq
	case 2:
		goto sr
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 57
	goto j
rA:
	*(*int32)(unsafe.Add(a, uint32(l))) = 54
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if DW == 61 {
		goto ss
	}
	wt = 1
st:
	K = wt
	goto u
rI:
	*(*int32)(unsafe.Add(a, uint32(l))) = 111
	goto j
rC:
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if DU != 42 {
		goto cK
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if rI == 0 {
		goto cK
	}
	dp = x + 3
	rJ = rI
	eB = 3
su:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rJ == 42 {
		goto sv
	}
sw:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if rK == 0 {
		ws = eB
		goto cN
	}
	dp = dp + 1
	rJ = rK
	eB = eB + 1
	goto su
rH:
	*(*int32)(unsafe.Add(a, uint32(l))) = 109
	goto j
rG:
	*(*int32)(unsafe.Add(a, uint32(l))) = 107
	goto j
rF:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto j
rE:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23
	goto j
rD:
	*(*int32)(unsafe.Add(a, uint32(l))) = 22
	goto j
rx:
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	rH = DR - 45
	if rH != 0 {
		goto sx
	}
	iY = x + 2
	l2 = 2
sy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	switch DS {
	case 0, 10:
		goto sz
	default:
	}
	iY = iY + 1
	l2 = l2 + 1
	goto sy
rt:
	iX = x + 1
	wp = eA
sA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wq = wp + 1
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	rG = 1
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(DP)+uint32(_consts[100]))))
	if DQ&rG != 0 {
		iX = iX + rG
		wp = wq
		goto sA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	bi = wq
	goto ab
ru:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if rF != 0 {
		goto sh
	}
	eG = 1
	goto aS
rv:
	if cg != 93 {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	K = 1
	goto u
sB:
	*(*int32)(unsafe.Add(a, uint32(l))) = 108
	goto j
sC:
	*(*int32)(unsafe.Add(a, uint32(l))) = 113
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if DT == 62 {
		goto sD
	}
	wr = 2
sE:
	K = wr
	goto u
sx:
	if rH == 17 {
		goto sC
	}
	goto sB
sz:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	bi = l2
	goto ab
sD:
	wr = 3
	goto sE
cN:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	bi = ws
	goto ab
sF:
	ws = eB + 1
	goto cN
sv:
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if DV == 47 {
		goto sF
	}
	goto sw
ss:
	wt = 2
	goto st
sp:
	*(*int32)(unsafe.Add(a, uint32(l))) = 105
	goto G
sr:
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto G
sq:
	*(*int32)(unsafe.Add(a, uint32(l))) = 56
	goto G
so:
	*(*int32)(unsafe.Add(a, uint32(l))) = 106
	goto G
sn:
	*(*int32)(unsafe.Add(a, uint32(l))) = 58
	goto G
sm:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto j
sl:
	*(*int32)(unsafe.Add(a, uint32(l))) = 104
	goto j
sG:
	if cg == 39 {
		goto sH
	}
	mg = eC
	goto bi
sj:
	eC = l3 + 1
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(eC)))))
	if D1 != cg {
		goto sG
	}
	wu = eC
	goto sk
sH:
	*(*int32)(unsafe.Add(a, uint32(l))) = 118
	bi = eC
	goto ab
sf:
	if i0 != 95 {
		cl = i0
		aB = l5
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 183
	goto sg
r5:
	wB = 1
	goto sa
r7:
	wA = az
	l8 = bf + 1
	goto r9
r8:
	i4 = x + base.I32_wrap_i64(az) + 1
	l7 = az + 1
sI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	if dq == 0 {
		goto sJ
	}
	wy = l7 + 1
	if dq != 41 {
		goto sK
	}
sL:
	if dq == 41 {
		bh = wy
		goto aw
	}
sJ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	K = l7
	goto u
sK:
	rS = 1
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[100]))))
	if D9&rS == 0 {
		i4 = i4 + rS
		l7 = wy
		goto sI
	}
	goto sL
r3:
	aA = W + 1
	goto aa
cO:
	El = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(l))) = El
	goto cL
r4:
	rX = rW
sM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = rX & 255
	FT = int64(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[103]))))
	if W != FT {
		goto aT
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[104]))))
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[105]))))
	if rV&223 != Eg {
		goto aT
	}
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[106]))))
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if Eh != Ei&223 {
		goto aT
	}
	if W < 3 {
		goto cO
	}
	i7 = x + 2
	i8 = i6 + 11113074
	wD = W - 2
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if Ej != Ek&223 {
		goto aT
	}
	rY = 1
	wE = wD - 1
	if base.B2i32(wE == 0) == 0 {
		i7 = i7 + rY
		i8 = i8 + rY
		wD = wE
		goto sN
	}
	goto cO
aT:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[107]))))
	if rZ != 0 {
		rX = rZ
		goto sM
	}
	goto cL
rX:
	wG = 1
	if eE&wG == 0 {
		wH = eE
		wI = wG
		goto r1
	}
	goto rY
r0:
	ja = ja + 1
	mb = mb + 1
	goto rZ
cP:
	if ck|32 != 101 {
		cl = ck
		aB = bg
		goto ax
	}
	sa = x + r8
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa+1))))
	if uint32((sb-58)&255) <= 245 {
		goto sO
	}
sP:
	if r9 == 156 {
		goto sQ
	}
sR:
	jj = base.I32_wrap_i64(bg) + x + 2
	mf = bg + 2
sS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if uint32((jk-58)&255) <= 245 {
		goto sT
	}
sU:
	jj = jj + 1
	mf = mf + 1
	goto sS
cQ:
	cj = r5
	je = ci
	jg = 154
	md = eF
	jd = cj
	r6 = je
	jf = jg
	mc = md
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jd == 0 {
		goto sV
	}
	jh = base.I32_wrap_i64(mc)
	wL = mc
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = jh + 1
	me = wL + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh+(x+1)))))
	if 245 < uint32((ji-58)&255) {
		jh = r7
		wL = me
		goto sW
	}
	if ji != 95 {
		r8 = r7
		ck = ji
		r9 = r6
		bg = me
		goto cP
	}
	cj = 0
	jg = 183
	md = me
	jd = cj
	jf = jg
	mc = md
	goto cR
sX:
	r5 = 1
	goto cQ
rT:
	if ch == 95 {
		r3 = 183
		*(*int32)(unsafe.Add(a, uint32(l))) = r3
		r4 = r3
		goto rU
	}
	if ch != 46 {
		r8 = ds
		ck = ch
		r9 = ci
		bg = eF
		goto cP
	}
	if ci != 156 {
		goto sX
	}
	r5 = 0
	goto cQ
sV:
	*(*int32)(unsafe.Add(a, uint32(l))) = jf
	cj = 1
	je = jf
	jd = cj
	r6 = je
	goto cR
sO:
	switch sb - 43 {
	case 0, 2:
	default:
		cl = ck
		aB = bg
		goto ax
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(sa+2))))
	if uint32((Et-58)&255) < 246 {
		cl = ck
		aB = bg
		goto ax
	}
	goto sP
sQ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 154
	goto sR
sT:
	if jk == 95 {
		*(*int32)(unsafe.Add(a, uint32(l))) = 183
		goto sU
	}
	cl = jk
	aB = mf
	goto ax
rP:
	jn = sc
	dt = 1
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = jn + rE
	n = z + 12
	eH = 0
	cC = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[99]))))
	switch Ex {
	case 0:
		goto sZ
	case 1:
		goto s0
	case 2, 27:
		aD = cC
		goto ac
	case 3:
		goto cS
	case 4, 5:
		goto s1
	case 6:
		goto s2
	case 7:
		goto s3
	case 8:
		goto s4
	case 9:
		goto s5
	case 10:
		goto s6
	case 11:
		goto s7
	case 12:
		goto s8
	case 13:
		goto s9
	case 14:
		goto ta
	case 15:
		goto tb
	case 16:
		goto tc
	case 17:
		goto td
	case 18:
		goto te
	case 19:
		goto tf
	case 20:
		goto tg
	case 21:
		goto th
	case 22:
		goto ti
	case 23:
		goto tj
	case 24:
		goto tk
	case 25:
		goto tl
	case 26:
		goto tm
	default:
	case 29:
		goto tn
	case 30:
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
k:
	bl = 1
ay:
	L = bl
v:
	jN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch jN - 22 {
	case 0:
		goto tp
	case 1:
		goto tq
	default:
	}
	if jN == 186 {
		goto w
	}
	jO = jN
	dy = dt
cT:
	if 0 < dy {
		jn = jn + base.I32_wrap_i64(L)
		dt = dy
		goto sY
	}
	sL = jO
	goto rQ
H:
	L = 2
	goto v
ad:
	L = bm
	goto v
bk:
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	bm = mv
	goto ad
aU:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	bm = eN
	goto ad
az:
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[100]))))
	if Fd&70 == 0 {
		bl = aE
		goto ay
	}
	jM = base.I32_wrap_i64(aE) + y + 1
	xb = aE
tr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	xc = xb + 1
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(Fe)+uint32(_consts[100]))))
	if Ff&70 != 0 {
		jM = jM + 1
		xb = xc
		goto tr
	}
	bl = xc
	goto ay
bl:
	dx = 0
	cn = sm
	co = sl
	eM = eH
ts:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cn-58)&255) <= 245 {
		goto tt
	}
	sC = co
tu:
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(dx+(y+1)))))
	dx = dx + 1
	cn = Fb
	co = sC
	eM = eM + 1
	goto ts
ac:
	jD = y + base.I32_wrap_i64(aD)
	w8 = aD - 1
tv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w9 = w8 + 1
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(E9)+uint32(_consts[100]))))
	if Fa&70 != 0 {
		jD = jD + 1
		w8 = w9
		goto tv
	}
	mv = w9
	goto bk
cU:
	*(*int32)(unsafe.Add(a, uint32(n))) = 110
	goto k
tn:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	L = 0
	goto v
to:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if E7 != 187 {
		aD = cC
		goto ac
	}
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if E8 != 191 {
		aD = cC
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 184
	L = 3
	goto v
sZ:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if E5 != 39 {
		aD = cC
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 155
	sy = y + 1
	w4 = 1
tw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = w4 + 1
	jA = sy + 1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(sz)+uint32(_consts[100]))))
	if E6&8 != 0 {
		sy = jA
		w4 = eL
		goto tw
	}
	if sz == 39 {
		goto tx
	}
ty:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	jB = jA
	mq = eL
tz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	sA = 0
	if base.B2i32(jC == sA)|base.B2i32(jC == 39) == sA {
		goto tA
	}
	w6 = mq
	w7 = base.I64_extend_i32_u(base.B2i32(jC != 0))
tB:
	L = w7 + w6
	goto v
s0:
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(EU)+uint32(_consts[99]))))
	if 2 < uint32(EV) {
		aD = cC
		goto ac
	}
	jw = y + 2
	w1 = 1
tC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = w1 + 1
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+uint32(_consts[99]))))
	if uint32(EW) < 3 {
		jw = jw + 1
		w1 = X
		goto tC
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+uint32(_consts[100]))))
	if EX&70 != 0 {
		goto tD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(X)-1))))
	FU = int64(*(*uint8)(unsafe.Add(a, uint32(EY)+uint32(_consts[79]))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	FV = int64(*(*uint8)(unsafe.Add(a, uint32(st)+uint32(_consts[79]))))
	FW = base.I64_rem_s(FU*3^FV<<2^X, int64(127))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FW))+uint32(_consts[101]))))
	if su != 0 {
		goto tE
	}
cV:
	L = X
	goto v
s1:
	*(*int32)(unsafe.Add(a, uint32(n))) = 157
	so = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if so == 0 {
		goto tF
	}
	sp = so
	aC = 1
	bj = eH
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = sp & 255
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[100]))))
	if ER&70 != 0 {
		goto tH
	}
	if base.B2i32(ju != 40)|base.B2i32(bj <= 0) == 0 {
		goto tI
	}
	if ju != 58 {
		eK = aC
		mp = bj
		goto cW
	}
	wY = aC + 1
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(wY)))))
	if ET != 58 {
		eK = aC
		mp = bj
		goto cW
	}
	wZ = wY
	mn = bj
tJ:
	mo = wZ + 1
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(mo)))))
	if sr != 0 {
		sp = sr
		aC = mo
		bj = mn
		goto tG
	}
	eK = mo
	mp = mn
cW:
	if mp != 0 {
		bl = eK
		goto ay
	}
	w0 = eK
tK:
	eN = w0
	goto aU
s2:
	*(*int32)(unsafe.Add(a, uint32(n))) = 157
	jt = y + 1
	wV = eH
tL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wW = wV + 1
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	if 246 <= uint32((EQ-58)&255) {
		jt = jt + 1
		wV = wW
		goto tL
	}
	bl = wW
	goto ay
tM:
	js = y + 1
	ml = 1
tN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if sn == 0 {
		eN = ml
		goto aU
	}
	wU = ml + 1
	if sn != 93 {
		js = js + 1
		ml = wU
		goto tN
	}
	mv = wU
	goto bk
cS:
	sl = 156
	*(*int32)(unsafe.Add(a, uint32(n))) = sl
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if sm != 48 {
		goto bl
	}
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EM|32 != 120 {
		goto bl
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(EN)+uint32(_consts[100]))))
	if EO&8 == 0 {
		goto bl
	}
	jq = y + 3
	mk = 3
tO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+uint32(_consts[100]))))
	if EP&8 == 0 {
		goto tP
	}
tQ:
	jq = jq + 1
	mk = mk + 1
	goto tO
tm:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if 245 < uint32((EL-58)&255) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 142
	goto k
tR:
	sj = sd
	mi = 1
tS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sj == cm {
		goto tT
	}
	wT = mi
tU:
	mj = wT + 1
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(mj)))))
	if sk != 0 {
		sj = sk
		mi = mj
		goto tS
	}
	eN = mj
	goto aU
tl:
	*(*int32)(unsafe.Add(a, uint32(n))) = 115
	goto k
tk:
	*(*int32)(unsafe.Add(a, uint32(n))) = 103
	goto k
tj:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25
	goto k
s6:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EJ != 124 {
		goto tV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 112
	goto H
tb:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EI != 61 {
		goto tW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 53
	goto H
s9:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch EH - 61 {
	case 0:
		goto tX
	case 1:
		goto tY
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 55
	goto k
s8:
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch EG - 60 {
	case 0:
		goto tZ
	case 1:
		goto t0
	case 2:
		goto t1
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 57
	goto k
ta:
	*(*int32)(unsafe.Add(a, uint32(n))) = 54
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EF == 61 {
		goto t2
	}
	wS = 1
t3:
	L = wS
	goto v
ti:
	*(*int32)(unsafe.Add(a, uint32(n))) = 111
	goto k
tc:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ED != 42 {
		goto cU
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if sg == 0 {
		goto cU
	}
	du = y + 3
	sh = sg
	eI = 3
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sh == 42 {
		goto t5
	}
t6:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if si == 0 {
		wR = eI
		goto cX
	}
	du = du + 1
	sh = si
	eI = eI + 1
	goto t4
th:
	*(*int32)(unsafe.Add(a, uint32(n))) = 109
	goto k
tg:
	*(*int32)(unsafe.Add(a, uint32(n))) = 107
	goto k
tf:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto k
te:
	*(*int32)(unsafe.Add(a, uint32(n))) = 23
	goto k
td:
	*(*int32)(unsafe.Add(a, uint32(n))) = 22
	goto k
s7:
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	sf = EA - 45
	if sf != 0 {
		goto t7
	}
	jp = y + 2
	mh = 2
t8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	switch EB {
	case 0, 10:
		goto t9
	default:
	}
	jp = jp + 1
	mh = mh + 1
	goto t8
s3:
	jo = y + 1
	wO = eH
ua:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wP = wO + 1
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	se = 1
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(Ey)+uint32(_consts[100]))))
	if Ez&se != 0 {
		jo = jo + se
		wO = wP
		goto ua
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 184
	bm = wP
	goto ad
s4:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if sd != 0 {
		goto tR
	}
	eN = 1
	goto aU
s5:
	if cm != 93 {
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	L = 1
	goto v
ub:
	*(*int32)(unsafe.Add(a, uint32(n))) = 108
	goto k
uc:
	*(*int32)(unsafe.Add(a, uint32(n))) = 113
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if EC == 62 {
		goto ud
	}
	wQ = 2
ue:
	L = wQ
	goto v
t7:
	if sf == 17 {
		goto uc
	}
	goto ub
t9:
	*(*int32)(unsafe.Add(a, uint32(n))) = 185
	bm = mh
	goto ad
ud:
	wQ = 3
	goto ue
cX:
	*(*int32)(unsafe.Add(a, uint32(n))) = 185
	bm = wR
	goto ad
uf:
	wR = eI + 1
	goto cX
t5:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if EE == 47 {
		goto uf
	}
	goto t6
t2:
	wS = 2
	goto t3
tZ:
	*(*int32)(unsafe.Add(a, uint32(n))) = 105
	goto H
t1:
	*(*int32)(unsafe.Add(a, uint32(n))) = 53
	goto H
t0:
	*(*int32)(unsafe.Add(a, uint32(n))) = 56
	goto H
tY:
	*(*int32)(unsafe.Add(a, uint32(n))) = 106
	goto H
tX:
	*(*int32)(unsafe.Add(a, uint32(n))) = 58
	goto H
tW:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	goto k
tV:
	*(*int32)(unsafe.Add(a, uint32(n))) = 104
	goto k
ug:
	if cm == 39 {
		goto uh
	}
	mv = eJ
	goto bk
tT:
	eJ = mi + 1
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(eJ)))))
	if EK != cm {
		goto ug
	}
	wT = eJ
	goto tU
uh:
	*(*int32)(unsafe.Add(a, uint32(n))) = 118
	bm = eJ
	goto ad
tP:
	if jr != 95 {
		cr = jr
		aE = mk
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 183
	goto tQ
tF:
	w0 = 1
	goto tK
tH:
	wZ = aC
	mn = bj + 1
	goto tJ
tI:
	jv = y + base.I32_wrap_i64(aC) + 1
	mm = aC + 1
ui:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	if dv == 0 {
		goto uj
	}
	wX = mm + 1
	if dv != 41 {
		goto uk
	}
ul:
	if dv == 41 {
		bl = wX
		goto ay
	}
uj:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	L = mm
	goto v
uk:
	sq = 1
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[100]))))
	if ES&sq == 0 {
		jv = jv + sq
		mm = wX
		goto ui
	}
	goto ul
tD:
	aD = X + 1
	goto ac
cY:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(n))) = E4
	goto cV
tE:
	sv = su
um:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = sv & 255
	FX = int64(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[103]))))
	if X != FX {
		goto aV
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[104]))))
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[105]))))
	if st&223 != EZ {
		goto aV
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[106]))))
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if E0 != E1&223 {
		goto aV
	}
	if X < 3 {
		goto cY
	}
	jy = y + 2
	jz = jx + 11113074
	w2 = X - 2
un:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if E2 != E3&223 {
		goto aV
	}
	sw = 1
	w3 = w2 - 1
	if base.B2i32(w3 == 0) == 0 {
		jy = jy + sw
		jz = jz + sw
		w2 = w3
		goto un
	}
	goto cY
aV:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[107]))))
	if sx != 0 {
		sv = sx
		goto um
	}
	goto cV
tx:
	w5 = 1
	if eL&w5 == 0 {
		w6 = eL
		w7 = w5
		goto tB
	}
	goto ty
tA:
	jB = jB + 1
	mq = mq + 1
	goto tz
cZ:
	if cq|32 != 101 {
		cr = cq
		aE = bk
		goto az
	}
	sI = y + sG
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+1))))
	if uint32((sJ-58)&255) <= 245 {
		goto uo
	}
up:
	if sH == 156 {
		goto uq
	}
ur:
	jK = base.I32_wrap_i64(bk) + y + 2
	mu = bk + 2
us:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if uint32((jL-58)&255) <= 245 {
		goto ut
	}
uu:
	jK = jK + 1
	mu = mu + 1
	goto us
c0:
	cp = sD
	jF = co
	jH = 154
	ms = eM
	jE = cp
	sE = jF
	jG = jH
	mr = ms
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jE == 0 {
		goto uv
	}
	jI = base.I32_wrap_i64(mr)
	xa = mr
uw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = jI + 1
	mt = xa + 1
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI+(y+1)))))
	if 245 < uint32((jJ-58)&255) {
		jI = sF
		xa = mt
		goto uw
	}
	if jJ != 95 {
		sG = sF
		cq = jJ
		sH = sE
		bk = mt
		goto cZ
	}
	cp = 0
	jH = 183
	ms = mt
	jE = cp
	jG = jH
	mr = ms
	goto c1
ux:
	sD = 1
	goto c0
tt:
	if cn == 95 {
		sB = 183
		*(*int32)(unsafe.Add(a, uint32(n))) = sB
		sC = sB
		goto tu
	}
	if cn != 46 {
		sG = dx
		cq = cn
		sH = co
		bk = eM
		goto cZ
	}
	if co != 156 {
		goto ux
	}
	sD = 0
	goto c0
uv:
	*(*int32)(unsafe.Add(a, uint32(n))) = jG
	cp = 1
	jF = jG
	jE = cp
	sE = jF
	goto c1
uo:
	switch sJ - 43 {
	case 0, 2:
	default:
		cr = cq
		aE = bk
		goto az
	}
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(sI+2))))
	if uint32((Fc-58)&255) < 246 {
		cr = cq
		aE = bk
		goto az
	}
	goto up
uq:
	*(*int32)(unsafe.Add(a, uint32(n))) = 154
	goto ur
ut:
	if jL == 95 {
		*(*int32)(unsafe.Add(a, uint32(n))) = 183
		goto uu
	}
	cr = jL
	aE = mu
	goto az
tq:
	sK = 22
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = sK
	jO = sK
	dy = dt - 1
	goto cT
tp:
	jO = 22
	dy = dt + 1
	goto cT
}
func Fn13229(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	mT = Fn12408(m, mQ, aA+8, mR, mS)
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
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[99]))))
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
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 125909
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 8575399
	m.StepsLeft = b - 1
	Fn12224(m, 11, 8820234, p+32)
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
	Fn12362(m, l0, 8777055, -1, 1, 0)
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
	mI = Fn12242(m, ay, 1)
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
	mM = Fn12242(m, az, 1)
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
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[99]))))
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
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[99]))))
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
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[99]))))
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
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 126098
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8575399
	m.StepsLeft = b - 1
	Fn12224(m, 11, 8820234, p+16)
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
	Fn12362(m, l0, 8777055, -1, 1, 0)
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
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[100]))))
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
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+uint32(_consts[100]))))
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
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw)+uint32(_consts[100]))))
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
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[100]))))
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
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+uint32(_consts[99]))))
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
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[99]))))
	if uint32(nj) < 3 {
		cH = cH + 1
		kp = x
		goto dA
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[100]))))
	if nk&70 != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	rA = int64(*(*uint8)(unsafe.Add(a, uint32(nl)+uint32(_consts[79]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	rB = int64(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[79]))))
	rC = base.I64_rem_s(rA*3^rB<<2^x, int64(127))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rC))+uint32(_consts[101]))))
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
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[100]))))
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
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na)+uint32(_consts[100]))))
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
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[100]))))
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
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(mV)+uint32(_consts[100]))))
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
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[100]))))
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
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[102]))))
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
	rD = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[103]))))
	if x != rD {
		goto U
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[104]))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[105]))))
	if g1&223 != nm {
		goto U
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[106]))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nn != no&223 {
		goto U
	}
	if x < 3 {
		goto aI
	}
	cJ = i + 2
	cK = cI + 11113074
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
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[107]))))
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
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[99]))))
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
	bP = Fn12253(m, rs)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto h
	}
	ka = bK + Y
	m.StepsLeft = b - 1
	Fn12248(m, bP, w, ka)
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
	Fn12244(m, bP, 8515312, p)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12375(m, l0, bP, 2)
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
	on = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[100]))))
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
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+uint32(_consts[100]))))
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
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+uint32(_consts[100]))))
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
	og = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[100]))))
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
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(n4)+uint32(_consts[99]))))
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
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[99]))))
	if uint32(n6) < 3 {
		c7 = c7 + 1
		kO = y
		goto fa
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[100]))))
	if n7&70 != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	rE = int64(*(*uint8)(unsafe.Add(a, uint32(n8)+uint32(_consts[79]))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rF = int64(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[79]))))
	rG = base.I64_rem_s(rE*3^rF<<2^y, int64(127))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rG))+uint32(_consts[101]))))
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
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[100]))))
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
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX)+uint32(_consts[100]))))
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
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[100]))))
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
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+uint32(_consts[100]))))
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
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[100]))))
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
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[102]))))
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
	rH = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[103]))))
	if y != rH {
		goto W
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[104]))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[105]))))
	if hC&223 != n9 {
		goto W
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[106]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oa != ob&223 {
		goto W
	}
	if y < 3 {
		goto aS
	}
	c9 = j + 2
	da = c8 + 11113074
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
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[107]))))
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
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[100]))))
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
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+uint32(_consts[100]))))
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
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+uint32(_consts[100]))))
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
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[100]))))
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
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+uint32(_consts[99]))))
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
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[99]))))
	if uint32(oP) < 3 {
		dy = dy + 1
		ld = z
		goto gi
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[100]))))
	if oQ&70 != 0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	rI = int64(*(*uint8)(unsafe.Add(a, uint32(oR)+uint32(_consts[79]))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	rJ = int64(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[79]))))
	rK = base.I64_rem_s(rI*3^rJ<<2^z, int64(127))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rK))+uint32(_consts[101]))))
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
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[100]))))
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
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(oG)+uint32(_consts[100]))))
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
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[100]))))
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
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or)+uint32(_consts[100]))))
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
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[100]))))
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
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[102]))))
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
	rL = int64(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[103]))))
	if z != rL {
		goto Y
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[104]))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[105]))))
	if ia&223 != oS {
		goto Y
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[106]))))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oT != oU&223 {
		goto Y
	}
	if z < 3 {
		goto a0
	}
	dA = k + 2
	dB = dz + 11113074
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
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[107]))))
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
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[100]))))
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
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(pQ)+uint32(_consts[100]))))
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
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+uint32(_consts[100]))))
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
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[100]))))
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
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+uint32(_consts[99]))))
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
	py = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[99]))))
	if uint32(py) < 3 {
		d1 = d1 + 1
		lC = A
		goto hq
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[100]))))
	if pz&70 != 0 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	rM = int64(*(*uint8)(unsafe.Add(a, uint32(pA)+uint32(_consts[79]))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rN = int64(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[79]))))
	rO = base.I64_rem_s(rM*3^rN<<2^A, int64(127))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rO))+uint32(_consts[101]))))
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
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[100]))))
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
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp)+uint32(_consts[100]))))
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
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[100]))))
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
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[100]))))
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
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[100]))))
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
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[102]))))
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
	rP = int64(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[103]))))
	if A != rP {
		goto aa
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[104]))))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[105]))))
	if iK&223 != pB {
		goto aa
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[106]))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pC != pD&223 {
		goto aa
	}
	if A < 3 {
		goto a8
	}
	d3 = l + 2
	d4 = d2 + 11113074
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
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[107]))))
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
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[99]))))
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
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[100]))))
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
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(qz)+uint32(_consts[100]))))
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
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(qu)+uint32(_consts[100]))))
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
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[100]))))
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
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(qf)+uint32(_consts[99]))))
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
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+uint32(_consts[99]))))
	if uint32(qh) < 3 {
		et = et + 1
		l4 = B
		goto i2
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+uint32(_consts[100]))))
	if qi&70 != 0 {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rQ = int64(*(*uint8)(unsafe.Add(a, uint32(qj)+uint32(_consts[79]))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	rR = int64(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[79]))))
	rS = base.I64_rem_s(rQ*3^rR<<2^B, int64(127))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rS))+uint32(_consts[101]))))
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
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[100]))))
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
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(p8)+uint32(_consts[100]))))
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
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[100]))))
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
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(pT)+uint32(_consts[100]))))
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
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[100]))))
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
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[102]))))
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
	rT = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[103]))))
	if B != rT {
		goto ac
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[104]))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[105]))))
	if jh&223 != qk {
		goto ac
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[106]))))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ql != qm&223 {
		goto ac
	}
	if B < 3 {
		goto bh
	}
	ev = n + 2
	ew = eu + 11113074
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
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[107]))))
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
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[100]))))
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
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro)+uint32(_consts[100]))))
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
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(rj)+uint32(_consts[100]))))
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
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+uint32(_consts[100]))))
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
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q4)+uint32(_consts[99]))))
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
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[99]))))
	if uint32(q6) < 3 {
		eU = eU + 1
		mt = C
		goto j9
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[100]))))
	if q7&70 != 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(C)-1))))
	rU = int64(*(*uint8)(unsafe.Add(a, uint32(q8)+uint32(_consts[79]))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	rV = int64(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[79]))))
	rW = base.I64_rem_s(rU*3^rV<<2^C, int64(127))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rW))+uint32(_consts[101]))))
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
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[100]))))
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
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[100]))))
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
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[100]))))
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
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[100]))))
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
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[100]))))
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
	re = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[102]))))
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
	rX = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[103]))))
	if C != rX {
		goto ae
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[104]))))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[105]))))
	if jT&223 != q9 {
		goto ae
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[106]))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if ra != rb&223 {
		goto ae
	}
	if C < 3 {
		goto bp
	}
	eW = o + 2
	eX = eV + 11113074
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
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[107]))))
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
	Fn12248(m, bP, 8980933, 1)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto h
	}
	goto aN
	goto aN
}
func Fn13295(m *base.Module, l0 int32, l1 int32) {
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
	Fn12362(m, l0, 8389137, 2, 1, 0)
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
	Fn12362(m, l0, I, H, 1, -1)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aQ != 0 {
		goto q
	}
r:
	aY = *(*int32)(unsafe.Add(a, _consts[92]))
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
	X = Fn12385(m, l0, 0)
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
	Fn12730(m, d, A, k)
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
	Fn12759(m, d, B, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
u:
	m.StepsLeft = b - 1
	Fn12730(m, c, 8389356, 2)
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
	Fn12759(m, c, w, w)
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
	Fn12362(m, l0, 11136528, 1, C, C)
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
	Fn12762(m, e)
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
	ay = *(*int32)(unsafe.Add(a, _consts[80]))
	if ay != 0 {
		goto G
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[92]))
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
	az = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 57636660
	aD = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aD - aA
	aE = 57636696
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aF - 1
	goto H
o:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aJ != 0 {
		goto I
	}
	J = 7810
J:
	m.StepsLeft = b - 1
	Fn12362(m, l0, I, H, 1, J)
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
	aR = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 57636660
	aV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aV - aS
	aW = 57636696
	aX = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aX - 1
	goto r
}
func Fn13505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bH = Fn13483(m, l0, bG)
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
	Fn13476(m, l2)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE == 0 {
		H = *(*int32)(unsafe.Add(b, _consts[108]))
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
	Fn13476(m, l2)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[109]))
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
	o = Fn5035(m, aV, 12, 0)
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
	b7 = Fn13507(m, bt, k, b6, k, c+4)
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
	bM = Fn13489(m, r-3)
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
	aO = Fn13475(m, O, e)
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
	bT = Fn13489(m, w-3)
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
	bd = Fn13475(m, bc, e)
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
	Fn4984(m, o)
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
	p = Fn13507(m, a3, z, bW, z, B)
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
	Fn13496(m, a5, l, a4, p, C, D)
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
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(bj-bl*bk)+uint32(_consts[110]))))
	bn = 4
	bo = 3855
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+uint32(_consts[110]))))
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
	cb = Fn13483(m, d, ca)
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
	Fn13476(m, l2)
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
	ci = Fn13483(m, bC, ch)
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
	cc = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	cd = Fn13498(m, cc, d, l2, aB)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn13476(m, c+12)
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
func Fn14352(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	D = 57639216
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 76
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 72
	m.StepsLeft = b - 1
	an = Fn728(m, am, 8861352, e+48)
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
	O = 11323640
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
	Fn13622(m, 4, k)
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
	D = 57639264
	goto o
a:
	m.StepsLeft = b
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, e)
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
	Fn4523(m, 0, 8840991, e+16)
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
	Fn4523(m, 0, 8840991, e+32)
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
	aZ = Fn14348(m, c, d, k, 0)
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
	Fn13622(m, 8, k)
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
	bb = Fn5473(m, d, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn14344(m, d, bd)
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
	bp = Fn5485(m, f, d)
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
	Fn14660(m, f, l1, F)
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
	Fn13621(m, 3, 8443563, 1)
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
	Fn13622(m, 3, 1)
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
	Fn13622(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn13622(m, 8, 1)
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
	Fn13622(m, 3, 1)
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
	Fn13621(m, 3, 8443776, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	Fn13621(m, 3, 8443670, 1)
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
	Fn13621(m, 3, 8443563, 1)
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
	aP = Fn14280(m, d, o+15)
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
	W = 8443563
al:
	m.StepsLeft = b - 1
	Fn13621(m, 3, W, 1)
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
	W = 8443616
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
	Fn13622(m, 3, k)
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
	Fn13621(m, 3, 8443616, 1)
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
	Fn5484(m, f)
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
	Fn14711(m, bl, g, bh)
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
	Fn14709(m, br, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn14735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, a7, c, a8, g, a9, at, Y, A, au, av, ba, e, v, G, L int32
	var w, H, N, aw, Z, j, k, O, l, bb, ax, bc, bd, B, ay, az int32
	var be, aa, bf, t, ab, bg, aA, bh, aB, P, ac, C, bi, aC, bj, aD int32
	var Q, bk, aE, D, ad, bl, aF, E, F, aG, aH, aI, aJ, aK, ae, R int32
	var af, ag, bm, bn, aL, ah, aM, aN, aO, aP, ai, S, aj, ak, bo, bp int32
	var aQ, aR, aS, aT, aU, aV, al, T, am, an, bq, br, aW, U, h, bs int32
	var aX, aY, bt, bu, ao, bv, f, x, I, V, y, J, W, aZ, ap, n int32
	var o, a0, p, bw, a1, bx, by, K, X, a2, a3, q, r, aq, ar, as int32
	var z, s, a4, bz, bA, u, bB, a5, bC, bD, bE, bF, bG, bH, bI, a6 int32
	var i int32
	d = 0
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = a8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(g) {
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	at = a9 - 9
	if base.B2i32(23 < uint32(at))|base.B2i32(int32(1)<<(uint(at)%32)&8388627 == 0) != 0 {
		goto k
	}
	g = g + 1
	goto s
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
e:
	if s != 0 {
		goto t
	}
u:
	bA = *(*int32)(unsafe.Add(b, uint32(c)+4))
	u = bA
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(u) {
		goto l
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	a5 = bB - 9
	if base.B2i32(23 < uint32(a5))|base.B2i32(int32(1)<<(uint(a5)%32)&8388627 == 0) != 0 {
		goto l
	}
	u = u + 1
	goto v
i:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ar
	z = 0
	s = as
	goto e
j:
	ar = aq
	as = 0
	goto i
w:
	U = Y
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(U) {
		q = U
		r = d
		goto b
	}
	h = U
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(h) {
		goto m
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aX = bs - 9
	if base.B2i32(23 < uint32(aX))|base.B2i32(int32(1)<<(uint(aX)%32)&8388627 == 0) != 0 {
		goto m
	}
	h = h + 1
	goto y
z:
	aR = c + 4
	aS = 3
	aT = *(*int32)(unsafe.Add(b, uint32(aR)))
	aU = aS + aT
	if uint32(l1) < uint32(aU) {
		goto A
	}
	aV = aU
B:
	*(*int32)(unsafe.Add(b, uint32(aR))) = aV
	al = 8667597
	T = aT
	am = aS
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(am == 0)|base.B2i32(uint32(l1) <= uint32(T)) != 0 {
		aW = 1
		goto D
	}
	an = 1
	bq = int32(*(*int8)(unsafe.Add(b, uint32(al))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bq == br {
		al = al + an
		T = T + an
		am = am - an
		goto C
	}
	aW = 0
D:
	z = 1
	s = aW
	goto e
E:
	ah = 4
	aM = c + ah
	aN = *(*int32)(unsafe.Add(b, uint32(aM)))
	aO = ah + aN
	if uint32(l1) < uint32(aO) {
		goto F
	}
	aP = aO
G:
	*(*int32)(unsafe.Add(b, uint32(aM))) = aP
	ai = 8681744
	S = aN
	aj = ah
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(aj == 0)|base.B2i32(uint32(l1) <= uint32(S)) != 0 {
		aQ = 1
		goto I
	}
	ak = 1
	bo = int32(*(*int8)(unsafe.Add(b, uint32(ai))))
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bo == bp {
		ai = ai + ak
		S = S + ak
		aj = aj - ak
		goto H
	}
	aQ = 0
I:
	z = 1
	s = aQ
	goto e
J:
	aG = c + 4
	aH = 3
	aI = *(*int32)(unsafe.Add(b, uint32(aG)))
	aJ = aH + aI
	if uint32(l1) < uint32(aJ) {
		goto K
	}
	aK = aJ
L:
	*(*int32)(unsafe.Add(b, uint32(aG))) = aK
	ae = 8620803
	R = aI
	af = aH
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(af == 0)|base.B2i32(uint32(l1) <= uint32(R)) != 0 {
		aL = 1
		goto N
	}
	ag = 1
	bm = int32(*(*int8)(unsafe.Add(b, uint32(ae))))
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bm == bn {
		ae = ae + ag
		R = R + ag
		af = af - ag
		goto M
	}
	aL = 0
N:
	z = 1
	s = aL
	goto e
O:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = g + base.B2i32(bf == 45)
	ab = d
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(t) {
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if uint32((bg-58)&255) < 246 {
		goto n
	}
	aA = 1
	t = t + aA
	ab = aA
	goto P
Q:
	if l1 != g {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	i = d
	goto a
k:
	goto Q
R:
	if 500 < uint32(l3) {
		i = d
		goto a
	}
	Y = g + 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = Y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 123 {
		goto w
	}
	if A != 91 {
		goto S
	}
	O = Y
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(O) {
		aq = O
		goto j
	}
	l = O
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(l) {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	ax = bb - 9
	if base.B2i32(23 < uint32(ax))|base.B2i32(int32(1)<<(uint(ax)%32)&8388627 == 0) != 0 {
		goto o
	}
	l = l + 1
	goto U
S:
	if A == 102 {
		goto E
	}
	if A == 110 {
		goto J
	}
	if A == 116 {
		goto z
	}
	if A != 34 {
		goto O
	}
	au = 4
	av = c + au
	ba = *(*int32)(unsafe.Add(b, uint32(av)))
	e = ba
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 0
	if uint32(l1) <= uint32(e) {
		j = e
		k = v
		goto c
	}
	G = e + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if L != 92 {
		goto V
	}
	if l1 == G {
		j = G
		k = v
		goto c
	}
	w = e + 2
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	switch H - 110 {
	case 0, 4, 6:
		e = w
		goto g
	case 1, 2, 3, 5:
		j = w
		k = v
		goto c
	case 7:
		goto W
	default:
	}
	switch H - 98 {
	case 0, 4:
		e = w
		goto g
	case 1, 2, 3:
		j = w
		k = v
		goto c
	default:
	}
	if base.B2i32(H == 34)|base.B2i32(H == 47)|base.B2i32(H == 92) != 0 {
		e = w
		goto g
	}
	j = w
	k = v
c:
	*(*int32)(unsafe.Add(b, uint32(av))) = j
	z = au
	s = k
	goto e
X:
	j = aw + 3
	k = 0
	goto c
Y:
	j = G
	k = 1
	goto c
Z:
	if L != 34 {
		e = G
		goto g
	}
	goto Y
V:
	if L != 0 {
		goto Z
	}
	j = G
	k = L
	goto c
W:
	if l1-w < 4 {
		goto aa
	}
	N = v
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = N + e
	if N == 4 {
		e = e + 6
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aw+2))))
	if base.B2i32(base.B2i32(245 < uint32((Z-58)&255))|base.B2i32(uint32(Z-97) < 6) == 0)&base.B2i32(5 < uint32(Z-65)) != 0 {
		goto X
	}
	N = N + 1
	goto ab
aa:
	j = l1
	k = v
	goto c
ac:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	if l1 == l {
		aq = l
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if bc != 93 {
		goto ad
	}
	az = l
ae:
	be = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	aa = 1
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = be + aa
	ar = az + aa
	as = aa
	goto i
o:
	goto ac
af:
	O = B + 1
	goto T
ad:
	m.StepsLeft = a - 1
	bd = Fn14735(m, c+8, l1, l2, l3+2)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(bd == 0)|base.B2i32(B == l1) != 0 {
		aq = B
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ay == 44 {
		goto af
	}
	if ay != 93 {
		ar = B
		as = 0
		goto i
	}
	az = B
	goto ae
ag:
	if l1 == t {
		goto ah
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aB = base.B2i32(bh == 46)
	P = t
	ac = ab
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = P + aB
	if uint32(l1) <= uint32(C) {
		goto p
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if uint32((bi-58)&255) < 246 {
		goto p
	}
	aC = 1
	P = P + aC
	ac = aC
	goto ai
n:
	goto ag
f:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = E
	z = 2
	s = F
	goto e
ah:
	E = t
	F = ab
	goto f
aj:
	if base.B2i32(ac == 0)|base.B2i32(l1 == C) != 0 {
		E = C
		F = ac
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bj|32 != 101 {
		goto ak
	}
	aD = P + aB
	Q = aD + 1
	if l1 == Q {
		goto al
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	switch bk - 43 {
	case 0, 2:
		goto am
	default:
		aE = Q
	}
an:
	D = aE
	ad = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(D) {
		E = D
		F = ad
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if uint32((bl-58)&255) < 246 {
		E = D
		F = ad
		goto f
	}
	aF = 1
	D = D + aF
	ad = aF
	goto ao
p:
	goto aj
ak:
	E = C
	F = 1
	goto f
al:
	E = Q
	F = 0
	goto f
am:
	aE = aD + 2
	goto an
K:
	aK = l1
	goto L
F:
	aP = l1
	goto G
A:
	aV = l1
	goto B
b:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	z = 3
	s = r
	goto e
ap:
	q = K
	r = d
	goto b
aq:
	q = h + 1
	r = d
	goto b
ar:
	q = p + 1
	r = d
	goto b
as:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = K
	q = X
	r = d
	goto b
q:
	q = a3
	r = 1
	goto b
at:
	if a2 != 125 {
		goto as
	}
	a3 = X
	goto q
au:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if l1 == h {
		q = h
		r = d
		goto b
	}
	aY = h + 1
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bt == 125 {
		goto av
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aY
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bu != 34 {
		goto aq
	}
	ao = c + 12
	bv = *(*int32)(unsafe.Add(b, uint32(ao)))
	f = bv
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 0
	if uint32(l1) <= uint32(f) {
		n = f
		o = x
		goto d
	}
	I = f + 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if V != 92 {
		goto aw
	}
	if l1 == I {
		n = I
		o = x
		goto d
	}
	y = f + 2
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	switch J - 110 {
	case 0, 4, 6:
		f = y
		goto h
	case 1, 2, 3, 5:
		n = y
		o = x
		goto d
	case 7:
		goto ax
	default:
	}
	switch J - 98 {
	case 0, 4:
		f = y
		goto h
	case 1, 2, 3:
		n = y
		o = x
		goto d
	default:
	}
	if base.B2i32(J == 34)|base.B2i32(J == 47)|base.B2i32(J == 92) != 0 {
		f = y
		goto h
	}
	n = y
	o = x
d:
	*(*int32)(unsafe.Add(b, uint32(ao))) = n
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o == 0 {
		q = a0
		r = d
		goto b
	}
	p = a0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(p) {
		goto r
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	a1 = bw - 9
	if base.B2i32(23 < uint32(a1))|base.B2i32(int32(1)<<(uint(a1)%32)&8388627 == 0) != 0 {
		goto r
	}
	p = p + 1
	goto ay
m:
	goto au
av:
	a3 = aY
	goto q
az:
	n = aZ + 3
	o = 0
	goto d
aA:
	n = I
	o = 1
	goto d
aB:
	if V != 34 {
		f = I
		goto h
	}
	goto aA
aw:
	if V != 0 {
		goto aB
	}
	n = I
	o = V
	goto d
ax:
	if l1-y < 4 {
		goto aC
	}
	W = x
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = W + f
	if W == 4 {
		f = f + 6
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(aZ+2))))
	if base.B2i32(base.B2i32(245 < uint32((ap-58)&255))|base.B2i32(uint32(ap-97) < 6) == 0)&base.B2i32(5 < uint32(ap-65)) != 0 {
		goto az
	}
	W = W + 1
	goto aD
aC:
	n = l1
	o = x
	goto d
aE:
	if p == l1 {
		q = p
		r = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p + 1
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if bx != 58 {
		goto ar
	}
	m.StepsLeft = a - 1
	by = Fn14735(m, ao, l1, l2, l3+2)
	b = m.M
	a = m.StepsLeft
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if base.B2i32(by == 0)|base.B2i32(K == l1) != 0 {
		goto ap
	}
	X = K + 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if a2 == 44 {
		U = X
		goto x
	}
	goto at
r:
	goto aE
t:
	a4 = l2 + z<<2
	bz = *(*int32)(unsafe.Add(b, uint32(a4)))
	*(*int32)(unsafe.Add(b, uint32(a4))) = bz + 1
	goto u
aF:
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	if l3 != 0 {
		goto aG
	}
	if s == 0 {
		i = d
		goto a
	}
	if u == l1 {
		goto aH
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bE != bF {
		i = d
		goto a
	}
	m.StepsLeft = a - 1
	bG = Fn14735(m, c+4, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	if bG == 0 {
		i = d
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if bH != 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if bI != 0 {
		goto aJ
	}
	a6 = 0
aK:
	i = a6
	goto a
l:
	goto aF
aG:
	i = s
	goto a
aH:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if bC == 0 {
		bD = *(*int32)(unsafe.Add(b, uint32(l2)+12))
		i = base.B2i32(bD != 0)
		goto a
	}
	i = 1
	goto a
aI:
	i = 2
	goto a
aJ:
	a6 = 2
	goto aK
}
func Fn14974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15515(m *base.Module, l0 int32) int32 {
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[111]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[112]))))
	aB = aV<<8 | aW
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[113]))))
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
	aE = aB + 22192928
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
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[113]))))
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
	Q = aM + 22192928
	R = aN
	goto f
G:
	aS = c | -2147483648
	goto H
}
func Fn16268(m *base.Module, l0 int32, l1 int32) {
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
func Fn16743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[114])))
	if uint32(l2) <= uint32(d) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[115])))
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
func Fn17882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	l = Fn17180(m, w+16, E, Q)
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
	bD = Fn17198(m, l4, l)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn17173(m, l, l1, 0, (r-l1)>>1)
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
	bJ = Fn17743(m, c, F, F+aF<<(uint(aG)%32), v, aG, l5, l6)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	bM = Fn17192(m, l)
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
	bQ = Fn17724(m, l5, n, aO, l6)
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
	bO = Fn17743(m, c, n, l2, v, 1, l5, l6)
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
func Fn19372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, e, r, L, N, O, P, Q, R, S, y, T, U, V, i, W int32
	var X, l, Y, z, Z, aa, ab, ac, ad, ae, af, ag, ah, n, ai, aj int32
	var s, ak, A, al, am, an, ao, ap, aq, ar, as, o, at, au, t, av int32
	var B, aw, ax, ay, az, aA, aB, aC, aD, C, aE, u, v, aF, aG, aH int32
	var c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf, bg, bh, E, d, g, bi, h, w, bj, F, x, G int32
	var H, bk, bl, bm, bn, bo, j, bp, bq, I, br, p, k, bs, bt, q int32
	var bu, J, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, f int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ad, al, ao, aw, az, aM, aO, aQ, aS, aU, aW, aY, a0, a2, a4
	_, _, _, _ = a6, a8, bv, bz
	K = m.G0
	e = K - 80
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L <= 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 <= N {
		goto h
	}
	y = r
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, l0, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	switch l1 + 10 {
	case 0, 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(r)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Q = Fn17677(m, O, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = S
	goto i
a:
	m.StepsLeft = b
	return
d:
	m.G0 = e + 80
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	goto d
p:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32))(m, l0, p)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	f = l2
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	q = Fn19344(m, e+4, bt, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = q + 4
	m.StepsLeft = b - 1
	bv = Fn17200(m, k+8, J)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 55421848
	bx = *(*int32)(unsafe.Add(a, uint32(q)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+72)))
	*(*uint8)(unsafe.Add(a, uint32(k)+76)) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn17192(m, J)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32, int32))(m, l0, k+4)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f = -1
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+68))
	m.StepsLeft = b - 1
	be = Fn17677(m, bd, l2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto e
	}
	f = l2
	goto b
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = m.G0
	u = aE - 848
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	c = Fn19359(m, u+8, aF, aG, aH, l3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn19400(m, C+300, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55422796
	m.StepsLeft = b - 1
	Fn17560(m, c+784)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn17192(m, c+720)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn17192(m, c+656)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn17192(m, c+592)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn17192(m, c+528)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn17192(m, c+464)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn17192(m, c+400)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn17192(m, c+336)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn17192(m, c+272)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn17192(m, c+208)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn17192(m, c+144)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn17192(m, c+76)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn17192(m, c+12)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.G0 = u + 848
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = l1
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	t = Fn19352(m, e+4, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	B = t + 4
	m.StepsLeft = b - 1
	aw = Fn17200(m, o+232, B)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 55421848
	ay = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+296)) = ay
	m.StepsLeft = b - 1
	az = Fn17192(m, B)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l0, o+228)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = -5
	goto b
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	s = Fn19349(m, e+4, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = s + 4
	m.StepsLeft = b - 1
	al = Fn17200(m, n+160, A)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	an = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = an
	m.StepsLeft = b - 1
	ao = Fn17192(m, A)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, l0, n+156)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = -4
	goto b
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	l = Fn19355(m, e+4, X, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = l + 4
	m.StepsLeft = b - 1
	Z = Fn17200(m, i+84, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 55421848
	ab = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+72)))
	*(*uint8)(unsafe.Add(a, uint32(i)+152)) = uint8(ac)
	m.StepsLeft = b - 1
	ad = Fn17192(m, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, l0, i+80)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = -2
	goto b
e:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bh {
		goto d
	}
	E = 0
	d = bg + 1140
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == bi {
		goto q
	}
r:
	m.StepsLeft = b - 1
	j = Fn17078(m, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if j != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(br+I<<2))) = j
	p = j
f:
	if p != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
q:
	if g == 8 {
		goto u
	}
	h = g << 1
v:
	if h <= 0 {
		p = E
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn17078(m, h<<2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if w == 0 {
		p = E
		goto f
	}
	if g <= 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g < F {
		goto w
	}
	x = F
x:
	if x < h {
		goto y
	}
	G = h
z:
	H = G << 2
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, w, bk, H)
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bl != 0 {
		goto A
	}
B:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	goto r
u:
	h = 32
	goto v
w:
	x = g
	goto x
y:
	G = x
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn17080(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto B
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = 55423252
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bq
	goto t
}
func Fn19640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bg, c, Z, bh, bi, bj, t, bk, bl, aa, ab, bm, bn, bo, bp int32
	var bq, br, u, bs, bt, ac, ad, bu, bv, bw, bx, by, bz, v, bA, bB int32
	var ae, af, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ag, d, bL, f, w int32
	var ah, g, x, bM, ai, aj, y, h, z, bN, A, bO, B, ak, al, bP int32
	var am, an, i, j, bQ, bR, ao, ap, aq, k, bS, ar, bT, as, at, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, l, C, au, n, D, b3, av, aw int32
	var E, o, F, b4, G, b5, H, ax, ay, b6, az, aA, p, q, b7, b8 int32
	var aB, aC, aD, r, b9, aE, ca, aF, aG, cb, cc, cd, ce, cf, cg, aH int32
	var aI, aJ, aK, aL, I, aM, aN, J, ch, aO, aP, ci, cj, ck, aQ, cl int32
	var aR, cm, cn, co, cp, cq, cr, K, aS, cs, aT, ct, aU, cu, cv, cw int32
	var cx, cy, aV, cz, cA, cB, L, aW, cC, cD, cE, cF, cG, N, cH, aX int32
	var aY, cI, cJ, O, aZ, cK, cL, cM, cN, cO, P, cP, a0, a1, cQ, cR int32
	var a2, a3, cS, a4, a5, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var e, Q, R, a6, S, s, T, U, a7, V, a8, a9, W, X, ba, bb int64
	var bc, bd, be, bf, c2 int64
	var c3, c4 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh, bp, bx, bF, bH, bJ, bU, bW, b0, cb, cd, cj, cm, cp, cw, cz
	_, _, _, _, _, _ = cI, cQ, cT, cW, cY, c0
	Y = 0
	bg = m.G0
	c = bg - 608
	m.G0 = c
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 0 < e {
		goto g
	}
	Z = base.I32_wrap_i64(e)
h:
	switch Z + 6 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	ag = c + 16
	d = c + 80
	if e < 0 {
		goto o
	}
	if e == 0 {
		goto p
	}
	Q = e
	f = 512
	w = d
q:
	ah = 0
	if base.B2i32(f == ah)|base.B2i32(Q == 0) != 0 {
		h = w
		z = base.B2i32(f != ah)
		goto d
	}
	R = Q
	g = f - 1
	x = w
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 10
	S = base.I64_div_s(R, a6)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R-S*a6))+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bM)
	ai = 0
	aj = base.B2i32(g != ai)
	y = x + 2
	if g == ai {
		h = y
		z = aj
		goto d
	}
	if S != 0 {
		R = S
		g = g - 1
		x = y
		goto r
	}
	h = y
	z = aj
d:
	if z == 0 {
		B = h
		goto s
	}
	A = h
t:
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bO)
	B = A
s:
	ak = 2
	al = B - ak
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bP == 45 {
		goto u
	}
	am = 0
v:
	an = d + am
	if uint32(an) < uint32(al) {
		goto w
	}
x:
	m.StepsLeft = b - 1
	k = Fn17180(m, ag, d, (B-d)>>1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ar = 0
	bT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if as < ar {
		goto y
	}
	at = as >> 5
z:
	m.StepsLeft = b - 1
	bU = Fn17230(m, l1, k, ar, at)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn17192(m, k)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bY != 10 {
		goto A
	}
B:
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	if a8 <= 0 {
		J = Y
		goto e
	}
	m.StepsLeft = b - 1
	c3 = Fn24468(m, base.F64_convert_i64_u(a8))
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c4 = Fn24468(m, base.F64_convert_i32_s(cg))
	a = m.M
	b = m.StepsLeft
	aH = base.I32_trunc_sat_f64_s(base.F64_div(c3, c4))
	aI = aH + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = aI & 65535
	if aJ == 0 {
		goto C
	}
	a9 = base.I64_extend_i32_u(aJ)
	if aK&1 != 0 {
		goto D
	}
	W = 1
E:
	aL = int32(uint32(aK) >> 1)
	if aL != 0 {
		goto F
	}
	be = W
G:
	bf = be
H:
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	if c2 < bf {
		goto I
	}
	aN = aI
J:
	J = base.I32_extend16_s(aN)
e:
	ch = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	aO = J - ch
	if aO <= 0 {
		goto b
	}
	aP = aO
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 62
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ci)
	m.StepsLeft = b - 1
	cj = Fn17173(m, l1, c+80, 0, 1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aQ = aP - 1
	if aQ != 0 {
		aP = aQ
		goto K
	}
b:
	cl = 58
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cl)
	aR = c + 80
	m.StepsLeft = b - 1
	cm = Fn17173(m, l1, aR, 0, 1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(co)
	m.StepsLeft = b - 1
	cp = Fn17173(m, l1, aR, 0, 1)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if K < 0 {
		goto L
	}
	aS = K >> 5
M:
	if aS == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K&2 != 0 {
		goto N
	}
	aT = cs
O:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if ct != 32 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aU != 0 {
		goto P
	}
Q:
	cv = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cv)
	m.StepsLeft = b - 1
	cw = Fn17173(m, l1, c+80, 0, 1)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
c:
	cy = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 23198628
	aV = c + 80
	m.StepsLeft = b - 1
	cz = Fn17174(m, aV, l0+16, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23198628
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if L != 0 {
		goto R
	}
S:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O != 0 {
		goto T
	}
U:
	a2 = c + 80
	a3 = 0
	cS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if a4 < a3 {
		goto V
	}
	a5 = a4 >> 5
W:
	m.StepsLeft = b - 1
	cT = Fn17230(m, l1, a2, a3, a5)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+606)) = uint16(cV)
	m.StepsLeft = b - 1
	cW = Fn17173(m, l1, c+606, 0, 1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cY = Fn17192(m, c+16)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c0 = Fn17192(m, a2)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.G0 = c + 608
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	bJ = Fn17173(m, l1, 55426642, 0, 3)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 55426642
	goto b
j:
	m.StepsLeft = b - 1
	bH = Fn17173(m, l1, 55426650, 0, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 55426650
	goto b
k:
	bz = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bz)
	v = c + 80
	m.StepsLeft = b - 1
	bA = Fn17173(m, l1, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if ae != 0 {
		goto X
	}
	af = 46
Y:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(af)
	m.StepsLeft = b - 1
	bC = Fn17173(m, bA, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bE)
	m.StepsLeft = b - 1
	bF = Fn17173(m, bC, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
l:
	br = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(br)
	u = c + 80
	m.StepsLeft = b - 1
	bs = Fn17173(m, l1, u, 0, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if ac != 0 {
		goto Z
	}
	ad = 46
aa:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ad)
	m.StepsLeft = b - 1
	bu = Fn17173(m, bs, u, 0, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bw)
	m.StepsLeft = b - 1
	bx = Fn17173(m, bu, u, 0, 1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
m:
	bj = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bj)
	t = c + 80
	m.StepsLeft = b - 1
	bk = Fn17173(m, l1, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aa != 0 {
		goto ab
	}
	ab = 46
ac:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ab)
	m.StepsLeft = b - 1
	bm = Fn17173(m, bk, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bo)
	m.StepsLeft = b - 1
	bp = Fn17173(m, bm, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	bh = Fn17173(m, l1, 55426636, 0, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55426636
	goto b
g:
	Z = -7
	goto h
a:
	m.StepsLeft = b
	return
ab:
	ab = aa
	goto ac
Z:
	ad = ac
	goto aa
X:
	af = ae
	goto Y
p:
	bN = 48
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bN)
	A = c + 82
	goto t
o:
	bL = 45
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bL)
	Q = 0 - e
	f = 511
	w = c + 82
	goto q
u:
	am = ak
	goto v
w:
	i = al
	j = an
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bQ)
	ao = 2
	ap = i - ao
	aq = j + ao
	if uint32(aq) < uint32(ap) {
		i = ap
		j = aq
		goto ad
	}
	goto x
y:
	at = bT
	goto z
A:
	bZ = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bZ)
	m.StepsLeft = b - 1
	b0 = Fn17173(m, l1, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	s = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	if s < 0 {
		goto ae
	}
	if s == 0 {
		goto af
	}
	T = s
	l = 512
	C = d
ag:
	au = 0
	if base.B2i32(l == au)|base.B2i32(T == 0) != 0 {
		o = C
		F = base.B2i32(l != au)
		goto f
	}
	U = T
	n = l - 1
	D = C
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 10
	V = base.I64_div_s(U, a7)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(U-V*a7))+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(b3)
	av = 0
	aw = base.B2i32(n != av)
	E = D + 2
	if n == av {
		o = E
		F = aw
		goto f
	}
	if V != 0 {
		U = V
		n = n - 1
		D = E
		goto ah
	}
	o = E
	F = aw
f:
	if F == 0 {
		H = o
		goto ai
	}
	G = o
aj:
	b5 = 0
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(b5)
	H = G
ai:
	ax = 2
	ay = H - ax
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if b6 == 45 {
		goto ak
	}
	az = 0
al:
	aA = d + az
	if uint32(aA) < uint32(ay) {
		goto am
	}
an:
	m.StepsLeft = b - 1
	r = Fn17180(m, ag, d, (H-d)>>1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aE = 0
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if aF < aE {
		goto ao
	}
	aG = aF >> 5
ap:
	m.StepsLeft = b - 1
	cb = Fn17230(m, l1, r, aE, aG)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn17192(m, r)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cf == 0 {
		J = Y
		goto e
	}
	goto B
af:
	b4 = 48
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(b4)
	G = c + 82
	goto aj
ae:
	b2 = 45
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(b2)
	T = 0 - s
	l = 511
	C = c + 82
	goto ag
ak:
	az = ax
	goto al
am:
	p = ay
	q = aA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b7)
	aB = 2
	aC = p - aB
	aD = q + aB
	if uint32(aD) < uint32(aC) {
		p = aC
		q = aD
		goto aq
	}
	goto an
ao:
	aG = ca
	goto ap
C:
	bf = 0
	goto H
D:
	W = a9
	goto E
F:
	I = aL
	X = a9
	ba = W
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = X * X
	if I&1 != 0 {
		goto as
	}
	bc = 1
at:
	bd = bc * ba
	aM = int32(uint32(I)>>1) & 32767
	if aM != 0 {
		I = aM
		X = bb
		ba = bd
		goto ar
	}
	be = bd
	goto G
as:
	bc = bb
	goto at
I:
	aN = aH
	goto J
L:
	aS = cr
	goto M
N:
	aT = l0 + 22
	goto O
P:
	cu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if cu == 0 {
		goto c
	}
	goto Q
R:
	aW = c + 16
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	m.StepsLeft = b - 1
	m.T0[cD].(func(*base.Module, int32, int32))(m, L, aW)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	N = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if aX < N {
		goto au
	}
	aY = aX >> 5
av:
	m.StepsLeft = b - 1
	cI = Fn17228(m, aV, cG, N, aW, N, aY)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto S
au:
	aY = cH
	goto av
T:
	aZ = c + 16
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32, int32))(m, O, aZ)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	P = 0
	cP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if a0 < P {
		goto aw
	}
	a1 = a0 >> 5
ax:
	m.StepsLeft = b - 1
	cQ = Fn17228(m, c+80, cO, P, aZ, P, a1)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto U
aw:
	a1 = cP
	goto ax
V:
	a5 = cS
	goto W
}
func Fn19804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, j, at, f, au, g, av, h, aw, t, y, ax, ay, az, aA int32
	var aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, z, a1, S, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, l, A, T, bb, U, bc, bd, be, bf int32
	var bg, bh, V, B, bi, bj, W, i, bk, n, X, bl, bm, bn, Y, p int32
	var u, bo, Z, aa, bp, bq, br, bs, q, v, ab, bt, bu, C, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, e, bH, D, bI, r, bJ int32
	var bK, bL, bM, bN, c, ac, bO, bP, ad, bQ, ae, af, bR, bS, ag, bT int32
	var bU, bV, ah, w, bW, ai, bX, aj, E, bY, bZ, b0, b1, F, G, b2 int32
	var b3, b4, b5, H, ak, o, s, b6, b7, al, am, an, b8, I, b9, ca int32
	var cb, cc, cd, ce, x, cf, ao, cg, ap, J, ch, ci, cj, ck, K, L int32
	var cl, cm, cn, co, N, aq, cp, cq, cr, cs, ct, cu int32
	var O, P, Q, R, cv, cw, cx, cy, cz, ar int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aG, aL, aN, aS, aU, a3, bd, bw, bz, bC, bE, bK, bM, ca, cd
	_, _, _ = cp, cr, ct
	as = m.G0
	d = as - 256
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55431504
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55429332
	j = l0 + 4
	O = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = O
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(j))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55430008
	f = l0 + 156
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = P
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(f))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 208
	g = l0 + 308
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Q
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(g))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 360
	h = l0 + 460
	R = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = R
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(h))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 512
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+624)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = t
	y = l0 + 632
	m.StepsLeft = b - 1
	Fn17301(m, y, 10863, 10742, t, d+104)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ay <= 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+620)) = 0
	m.StepsLeft = b - 1
	az = Fn18315(m, l3)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 55430036
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 23198628
	cv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cv
	k = d + 104
	m.StepsLeft = b - 1
	Fn17231(m, k, d+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18412(m, f, k, l3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn17192(m, k)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn17708(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 55430068
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 23198628
	cw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cw
	m.StepsLeft = b - 1
	Fn17231(m, k, d+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18412(m, g, k, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn17192(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn17708(m, g)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 55430138
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 23198628
	cx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cx
	m.StepsLeft = b - 1
	Fn17231(m, k, d+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18412(m, h, k, l3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn17192(m, k)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn17708(m, h)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 57
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 55430204
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 23198628
	cy = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cy
	z = d + 40
	m.StepsLeft = b - 1
	Fn17231(m, z, d+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn18410(m, d+104, z, l3)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn17192(m, z)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+624)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 <= 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ct = Fn17664(m, S)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
b:
	m.G0 = d + 256
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 10741
	goto l
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32))(m, l0, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, l0, S)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = m.G0
	l = ba - 240
	m.G0 = l
	A = 0
	m.StepsLeft = b - 1
	T = Fn17527(m, l+24, 8818075, A, A, A)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn17826(m, l+228, 8528548, T, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bd = Fn17523(m, T)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bf <= 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	bE = Fn17827(m, U)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.G0 = l + 240
	bG = m.G0
	e = bG - 272
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 12
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 55430320
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+60)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 23198628
	cz = *(*int64)(unsafe.Add(a, uint32(e)+120))
	*(*int64)(unsafe.Add(a, uint32(e))) = cz
	D = e + 56
	m.StepsLeft = b - 1
	Fn17231(m, D, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn18410(m, e+120, D, l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn17192(m, D)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn17708(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = e + 8
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 55172720
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	if r == ac {
		goto r
	}
	m.StepsLeft = b - 1
	bO = Fn17673(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bO - 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	if ad != 0 {
		goto s
	}
	ae = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4294967296
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bR < af {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = 0
	m.StepsLeft = b - 1
	bT = Fn17675(m, bS, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bV = Fn17674(m, bU, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV
c:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w <= bW {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ai < bX {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b2 <= G {
		ak = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	m.StepsLeft = b - 1
	b5 = Fn17342(m, b4, G)
	a = m.M
	b = m.StepsLeft
	H = b5
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	ak = 1
w:
	if ak != 0 {
		goto e
	}
x:
	m.StepsLeft = b - 1
	cp = Fn18058(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn17664(m, r)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.G0 = e + 272
	goto o
p:
	m.StepsLeft = b - 1
	Fn17829(m, l+12, U, 8491051, l3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bh {
		goto f
	}
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = l + 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if B == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)+104))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+108))
	W = base.B2i32(bi < bj-1)
A:
	if W == 0 {
		goto f
	}
	i = l + 24
	bk = m.G0
	n = bk - 16
	m.G0 = n
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	bl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	bm = Fn17413(m, bl, n+12, X, l3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bm
	Y = 8
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(i))) = 23198628
	u = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	if u == 0 {
		goto B
	}
	Z = -1
	aa = base.B2i32(p == Z)
	if aa&0|base.B2i32(p < Z) != 0 {
		goto g
	}
	if aa|0 != 0 {
		goto C
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(u+p<<1))))
	if bp != 0 {
		goto g
	}
	q = p
	v = 8
h:
	if q <= 1023 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	ab = v | -32
E:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q + 1
i:
	bt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bt
	m.G0 = n + 16
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	C = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if C != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn17313(m, bu, C, 1, l3)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn17192(m, l+24)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bB <= 0 {
		goto y
	}
f:
	m.StepsLeft = b - 1
	bC = Fn17827(m, l+12)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto q
z:
	W = 0
	goto A
B:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bo)
	goto i
C:
	if p != -1 {
		q = p
		v = 8
		goto h
	}
	m.StepsLeft = b - 1
	br = Fn17119(m, u)
	a = m.M
	b = m.StepsLeft
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	q = br
	v = bs
	goto h
g:
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto i
D:
	ab = v&31 | q<<5
	goto E
F:
	m.StepsLeft = b - 1
	bw = Fn17186(m, C, i)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto G
r:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	ar = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ar
	goto c
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bQ
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 1
	H = 0
	goto d
v:
	aj = 1
	E = ai + aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bZ = Fn17675(m, bY, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	b1 = Fn17674(m, b0, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F + aj
	H = 0
	goto d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = e + 56
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23198628
	if uint32(s) <= 65535 {
		goto H
	}
	if 1114111 < uint32(s) {
		goto I
	}
	b7 = int32(uint32(s)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(b7)
	al = s&1023 | -9216
	am = 8
	an = 66
J:
	*(*uint16)(unsafe.Add(a, uint32(o+am))) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(an)
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	I = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if I != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn17313(m, b8, I, 1, l3)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn17192(m, o)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x <= cf {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ao < cg {
		goto N
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cl <= L {
		aq = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+44))
	m.StepsLeft = b - 1
	co = Fn17342(m, cn, L)
	a = m.M
	b = m.StepsLeft
	N = co
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	aq = 1
O:
	if aq != 0 {
		goto e
	}
	goto x
H:
	al = s
	am = 6
	an = 34
	goto J
K:
	m.StepsLeft = b - 1
	ca = Fn17186(m, I, o)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 1
	N = 0
	goto j
N:
	ap = 1
	J = ao + ap
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ci = Fn17675(m, ch, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ck = Fn17674(m, cj, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ck
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + ap
	N = 0
	goto j
}
func Fn19998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn17078(m, 744)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 55433956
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
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	if a5 <= b {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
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
	Fn17758(m, d, ap, b, aq, 1, p+12)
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
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(b)>>10)&4194302)+uint32(_consts[119]))))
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
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>10)&4194302)+uint32(_consts[119]))))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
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
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>10)&4194302)+uint32(_consts[119]))))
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
func Fn20165(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn18195(m, d)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if base.B2i32(E == 0)|base.B2i32(E != ae) != 0 {
		I = E
		J = ae
		goto h
	}
	F = l0 + 1
	G = 8741893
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
	bd = Fn24553(m, aA)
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
	e = Fn5033(m, aN, j<<1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aO = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if base.B2i32(W == 0)|base.B2i32(W != aO) != 0 {
		aa = W
		ab = aO
		goto k
	}
	X = l0 + 1
	Y = 8741893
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
	bu = Fn17775(m, V, n, k, e, j, c+28)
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
	aU = Fn18191(m, e, D, c+28)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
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
	bz = Fn4498(m, c+24, 0, 8932091, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, uint32(c)+28))
	bC = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn18201(m, bB, bC)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn4984(m, bE)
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
	bm = Fn21857(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bo = Fn5041(m, bm)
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
	bk = Fn24553(m, aH)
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
	a1 = Fn24553(m, r+ak)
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
	bg = Fn21857(m)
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
	a6 = Fn24553(m, t+ao)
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
	ba = Fn24553(m, v+16)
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
	Fn18201(m, 1, 8646325)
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
	bG = Fn4498(m, c+24, 0, 8521545, c+16)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn18201(m, bI, bJ)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn4984(m, bL)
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
	bs = Fn17771(m, 8657094, k, 55131495, 0, n, n, e, j, C)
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
	Fn4984(m, k)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto G
R:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = a - 1
	Fn4984(m, k)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn20824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = 55457556
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 0
	U = base.B2i32(31 < j) << 2
	V = *(*int32)(unsafe.Add(a, uint32(U|s<<5)+uint32(_consts[122])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(z<<5)+uint32(_consts[122])))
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
	B = 55457940
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	ah = base.B2i32(31 < n) << 2
	ai = *(*int32)(unsafe.Add(a, uint32(ah|A<<5)+uint32(_consts[123])))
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
	at = *(*int32)(unsafe.Add(a, uint32(as<<5)+uint32(_consts[123])))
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
func Fn21000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 23198628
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
	aw = Fn24350(m, k)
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
	aB = Fn20784(m, l1, 20, j)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn20784(m, g, 20, j)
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
	aQ = Fn17189(m, s, H, J, G, 0, aM)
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
	b8 = Fn17192(m, c+220)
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
	aA = Fn17154(m, p)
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
	aZ = Fn24735(m, P, 2)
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
	Fn19948(m, c+220, Q, l0+476, 768)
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
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 23198628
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
	bS = Fn17174(m, B, ag, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 23198628
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	C = c + 92
	m.StepsLeft = b - 1
	Fn18965(m, bV, l0+404, B, C, c+284)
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
	b4 = Fn17192(m, C)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b6 = Fn17192(m, B)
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
	bh = Fn17230(m, l2, c+220, 0, x)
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
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 55467028
	d = c + 92
	bs = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 55467032
	e = c + 24
	bx = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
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
	Fn17222(m, o, ab, d, ad, e, af)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	m.StepsLeft = b - 1
	bJ = Fn17192(m, d)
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
	bN = Fn17189(m, o, A, A, d, A, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(bP)
	m.StepsLeft = b - 1
	bQ = Fn17173(m, o, d, 0, 1)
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
func Fn21162(m *base.Module, l0 int32, l1 int32) {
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
	Fn18195(m, o)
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
	Fn17542(m, f, aa+16)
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
	Fn17492(m, p+-56, aV, 1, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn17441(m, 0, 8814783, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn17428(m, k, 8814977, k, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	a1 = Fn17428(m, k, a0, 0, c)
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
	a3 = Fn17428(m, k, 8967089, ag, c)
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
	E = Fn17418(m, h, D, p+-60, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	l = Fn17078(m, bb+1)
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
	Fn17920(m, g, l, 1, c)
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
	G = 55446112
	w = 17
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	I = Fn24553(m, H)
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
	bl = Fn24553(m, ay)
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
	bB = Fn17523(m, f)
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
	Fn21112(m, A, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto j
b:
	m.StepsLeft = b - 1
	Fn17403(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17403(m, k)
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
	i = Fn17078(m, 28)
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
	bH = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	bv = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bv
	bI = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	z = i
n:
	m.StepsLeft = b - 1
	Fn17560(m, p+-56)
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
	e = Fn17078(m, 112)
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
	q = Fn17078(m, 16)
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
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[128])))
	if int32(uint32(bd)>>(uint(r)%32))&1 != 0 {
		al = r
		goto ae
	}
	goto ad
G:
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[128])))
	if int32(uint32(be)>>(uint(u)%32))&1 != 0 {
		ar = u
		goto I
	}
	goto H
J:
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[128])))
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
	Fn17921(m, g)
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
	Fn17920(m, g, H, 0, c)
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
	Fn17921(m, d)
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
	Fn17277(m, z)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 55116816
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23198628
	A = e
	goto g
W:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+204))
	m.StepsLeft = b - 1
	Fn18201(m, bD, 8743460)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto j
}
func Fn21840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn21954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	J = Fn21896(m, l2, b+12, b+8, w)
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
	aC = Fn21896(m, l2, b+12, b+8, 3)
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
		i = x + 55526032
		goto e
	}
	if uint32(d-19968) <= 20991 {
		i = x + 55511184
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(d) < uint32(y) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(L) <= uint32(d) {
		goto g
	}
	i = (d-y)<<1 + 55593104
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
	ax = Fn21896(m, l2, b+12, b+8, f)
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
	at = Fn21896(m, l2, b+12, b+8, f+2)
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
	al = Fn21896(m, l2, b+12, b+8, f+1)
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
	Y = Fn21896(m, l2, b+12, b+8, f)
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
	Fn22143(m, d, 14029, l2)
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
	U = Fn21896(m, l2, b+12, b+8, f-4)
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
	i = d<<1 + 55540176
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
	ae = Fn21896(m, l2, b+12, b+8, f)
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
func Fn21994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	au = Fn21896(m, l2, d+12, d+8, l1)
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
	x = 55864192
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
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(E&2147483646<<(uint(ae)%32))+uint32(_consts[131]))))
	if uint32(c) < uint32(aE) {
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1|2)+uint32(_consts[131]))))
	if uint32(c&65535) <= uint32(aF) {
		p = F
		goto j
	}
	o = F + 1
	goto w
e:
	l = 55888208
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
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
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
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(V)%32))+uint32(_consts[133]))))
	if U == ay {
		goto D
	}
	W = y
E:
	z = f
	A = g
	Y = W<<1 + 55888144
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
	Y = y<<(uint(X)%32) + 55864128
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
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[134]))))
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
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[135]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[131]))))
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
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>7)&510)+uint32(_consts[136]))))
	m.StepsLeft = b - 1
	aZ = Fn21896(m, l2, d+12, d+8, h+3)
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
	aU = Fn21896(m, l2, d+12, d+8, h+2)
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
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah&-2)+uint32(_consts[137]))))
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
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[138]))))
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[139]))))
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
	Fn22143(m, c, 14044, l2)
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
	aP = Fn21896(m, l2, d+12, d+8, h)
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
	aR = Fn21896(m, l2, d+12, d+8, h+2)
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
func Fn22033(m *base.Module, l0 int32, l1 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[140])))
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
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[141]))))
	g = Q
	goto g
N:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[142]))))
	g = R
	goto g
O:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[143]))))
	g = S
	goto g
P:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[144]))))
	g = T
	goto g
Q:
	t = f + 48475
	goto R
S:
	u = -1
	goto T
K:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[145]))))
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
func Fn22040(m *base.Module, l0 int32, l1 int32) int32 {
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
		f = k + 55540176
		goto e
	}
	if uint32(l0+-8192) <= 4351 {
		f = k + 55526032
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		f = k + 55511184
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	if l0 < u {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[130]))
	if D <= l0 {
		goto g
	}
	f = (l0-u)<<1 + 55593104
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
	aT = Fn22138(m, l0, l1)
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
	o = 55593568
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
	p = 55594848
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
func Fn23141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = 2
	m.StepsLeft = b - 1
	h = Fn23188(m, l1, at, P, Q, Q)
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
	R = Fn22999(m, h+16, aw, k, k, k)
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
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if aB != 1 {
		goto h
	}
	if R != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn3111(m, l0, l3, l2, 37, 8781992, c+16)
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
	Fn3111(m, l0, l3, l2, 16, 8425288, c)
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
	Fn3111(m, l0, l3, l2, 27, 8390633, N)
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
	Fn4984(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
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
	d = Fn23145(m, l0, l3, l1, 8416932, l2)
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
	Fn3111(m, l0, l3, l2, 61, 9019978, c+32)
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
	Fn3111(m, l0, l3, l2, 44, 9019799, c+112)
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
	f = Fn22999(m, X+16, aO, Y, Y, c+124)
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
	g = Fn23002(m, f, s+17, e, 2, c+124, Z)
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
	U = 8557114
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[147]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[147]))))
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
	Fn3111(m, l0, l3, l2, 27, 8523471, c+48)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4984(m, aT)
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
	Fn3111(m, l0, l3, l2, 16, 8425113, c - -64)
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
	Fn3111(m, l0, l3, l2, 27, 8527090, c+80)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4984(m, aZ)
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
	bk = Fn23171(m, f, c+124)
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
	Fn3111(m, l0, l3, l2, 27, 8527208, c+96)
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
	Fn4984(m, bq)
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
	be = Fn4614(m, f+80, bd+17, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn4984(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23429(m *base.Module, l0 int32, l1 int32) {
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
	al = Fn723(m, ak, 8389957, c - -64)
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
	h = Fn3245(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8766830, c+48)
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
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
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
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	if A != 0 {
		goto s
	}
t:
	B = 0
	m.StepsLeft = b - 1
	Fn4523(m, B, 8462118, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[148]))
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
	j = Fn3245(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8767847, c)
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
	Fn4984(m, j)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	bc = *(*int32)(unsafe.Add(a, _consts[34]))
	if bc != 0 {
		goto b
	}
k:
	bd = 57623828
	be = *(*int32)(unsafe.Add(a, _consts[149]))
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[149])) = bf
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
	*(*int32)(unsafe.Add(a, _consts[149])) = be
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	m.StepsLeft = b - 1
	ao = Fn728(m, an, 8389582, c+32)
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
	g = Fn3245(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8766881, c+16)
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
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	if av == 0 {
		goto i
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
r:
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
j:
	aG = 57623828
	aH = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = o
	m.StepsLeft = b - 1
	f = Fn4484(m, o, aB, 1, e+12)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = aH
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
	aN = Fn3290(m, K, L, 0)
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
	Fn4683(m, l)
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
	Fn3327(m, f, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	Fn4699(m, l)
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
	Fn24566(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn23760(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 8545731, 9, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10705764
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	m.StepsLeft = b - 1
	h = Fn781(m, j, k, 536879136)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 15457
	l = 57654148
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = l
	base.MemoryCopy(m, l, int32(10705764), int32(104))
	*(*int32)(unsafe.Add(a, _consts[152])) = 15458
	*(*int32)(unsafe.Add(a, _consts[153])) = 15459
	*(*int32)(unsafe.Add(a, _consts[154])) = 280
	*(*int32)(unsafe.Add(a, _consts[155])) = 15460
	*(*int32)(unsafe.Add(a, _consts[156])) = 130
	n = 0
	*(*int32)(unsafe.Add(a, _consts[157])) = n
	m.StepsLeft = b - 1
	H = Fn417(m, 8888691, 14, n, 1, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = b - 1
	J = Fn417(m, 8821806, 19, o, o, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn417(m, 8826112, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn417(m, 8843726, 21, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn417(m, 8865981, 23, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn417(m, 8866024, 24, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn417(m, 8858590, 22, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn417(m, 8879230, 22, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn417(m, 8885921, 29, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn417(m, 8832054, 32, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn417(m, 8883613, 26, 10, 1, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn417(m, 8821482, 26, 11, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn417(m, 8883680, 30, 12, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn417(m, 8821509, 22, 13, 1, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn417(m, 8883711, 22, 14, 1, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	am = Fn417(m, 8883585, 27, 15, 1, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn417(m, 8883640, 39, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn417(m, 8875683, 26, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn417(m, 8881895, 26, 18, 1, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn417(m, 8881866, 28, 19, 1, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn417(m, 8863441, 32, 20, 1, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn417(m, 8881724, 34, 21, 1, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 1
	m.StepsLeft = b - 1
	aA = Fn417(m, 8882014, 23, p, p, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn417(m, 8881839, 26, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn417(m, 8830279, 24, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn417(m, 8886258, 21, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn417(m, 8891732, 21, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn419(m, 8869703, 12, 8619772, 1, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	aN = Fn4554(m, aM, 8460910, 14)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, _consts[159]))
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
	t = *(*int32)(unsafe.Add(a, _consts[159]))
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
	f = Fn4982(m, 88)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	base.MemoryCopy(m, f+16, int32(8489593), int32(65))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	aV = 57621668
	aW = *(*int32)(unsafe.Add(a, _consts[159]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	aZ = Fn4554(m, aY, 8719345, 15)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, _consts[159]))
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
	y = *(*int32)(unsafe.Add(a, _consts[159]))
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
	g = Fn4982(m, 56)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 141733920768
		*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
		base.MemoryCopy(m, g+16, int32(8971847), int32(33))
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = g
		*(*int32)(unsafe.Add(a, _consts[160])) = 15461
		*(*int32)(unsafe.Add(a, _consts[161])) = 15462
		*(*int32)(unsafe.Add(a, _consts[162])) = 15463
		a7 = *(*int32)(unsafe.Add(a, _consts[159]))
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
func Fn24097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, h, f, L, l, g, q, i, N, j, O, P, Q, r, R int64
	var S, T, U, s, V, t, W, n, u, X, c int64
	var Y, d, v, Z, aa, ab, ac, w, ad, ae, x, af, ag, ah, ai, aj int32
	var ak, al, k, am, an, ao, y, ap, aq, ar, as, z, at, au, A, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, B, aE, aF, C, aG, aH, D, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, E, F, G, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, H, be, bf, bg, bh, bi, bj, I, bk, J, o, K, bl int32
	_, _ = aM, aS
	e = 0
	Y = m.G0
	d = Y - 96
	m.G0 = d
	switch l4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	case 14:
		goto o
	case 19:
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn23985(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	c = X
a:
	m.G0 = d + 96
	m.StepsLeft = b
	return c
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = -4294967276
	bk = m.G0
	J = bk - 16
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d
	o = d
	n = int64(1) << (uint(base.I64_extend_i32_u(int32(19))) % 64)
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = o + 4
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	u = int64(*(*int32)(unsafe.Add(a, uint32(o))))
	if 0 <= u {
		o = K
		n = n | int64(1)<<(uint(u)%64)
		goto q
	}
	c = n | 63
	goto a
p:
	if uint64(l3) <= 23 {
		goto r
	}
	bd = 2110
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(bd)
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = W | 20
	H = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if bf != 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	I = bi
t:
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(I)
	c = 24
	goto a
n:
	if l1 == 0 {
		c = e
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn24566(m, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = b - 1
	Fn24566(m, l1)
	a = m.M
	b = m.StepsLeft
	c = e
	goto a
m:
	if 8 <= uint64(l3) {
		goto u
	}
	t = -1
v:
	c = t
	goto a
l:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1 == 1 {
		goto w
	}
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(a4)
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	s = U & 4294967223
	*(*int64)(unsafe.Add(a, uint32(l2))) = s | 64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a5 != 1 {
		c = e
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l2))) = s | 68
	c = e
	goto a
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	c = base.I64_extend_i32_u(aZ) - 1
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak != 0 {
		c = -1
		goto a
	}
	h = 0
	if l3 == h {
		c = h
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if al != 0 {
		c = h
		goto a
	}
	k = l1 + 40
	f = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l3 - f
	am = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+36))
	m.StepsLeft = b - 1
	y = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, l2+base.I32_wrap_i64(f), d+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+32))
	l = L + f
	if y == 2 {
		goto y
	}
	g = l
z:
	switch y - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
d:
	if uint64(l) < uint64(l3) {
		f = g
		goto x
	}
c:
	if base.B2i32(g == 0) == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV != 0 {
		goto E
	}
	r = 0
F:
	c = r
	goto a
i:
	p = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = p
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	m.StepsLeft = b - 1
	Z = Fn23976(m, l0, d+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto G
	}
H:
	if l0 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	w = Fn23963(m, l0)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ae
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
f:
	c = p
	goto a
K:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, d+32, d+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		c = base.I64_extend_i32_u(ai) - 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	ab = Fn23978(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 0 <= ab {
		goto K
	}
	goto H
I:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	x = 0
	goto J
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aT != 0 {
		goto c
	}
	if l1 != 0 {
		goto L
	}
M:
	goto c
y:
	g = f
	goto z
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aE != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn23988(m, l0, k, 8192)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if j < 0 {
		goto N
	}
	if j == 0 {
		goto O
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= P {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = j
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int64) int32)(m, aP, k, j)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if ar != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn23988(m, l0, k, 1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if q < 0 {
		goto R
	}
	if q == 0 {
		goto S
	}
T:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if aB != 1 {
		goto e
	}
	if l1 != 0 {
		goto U
	}
V:
	goto c
e:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if i < 0 {
		goto W
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if base.B2i32(aC != 1)|base.B2i32(uint64(l) < uint64(i)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = i
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(aD)
	B = base.I32_wrap_i64(i)
	if B != 0 {
		goto X
	}
Y:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	c = N
	goto a
R:
	if l0 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	z = Fn23963(m, l0)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = au
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
g:
	goto c
Z:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	A = 0
	goto aa
S:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto e
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(l1))) = 21
	goto V
W:
	if l1 != 0 {
		goto ab
	}
ac:
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto ac
X:
	base.MemoryCopy(m, l2, k, B)
	goto Y
N:
	if l0 == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	C = Fn23963(m, l0)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aH
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
h:
	goto c
ad:
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	D = 0
	goto ae
O:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[164])))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[163])))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= O {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto d
P:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aO)
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto M
D:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aU)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Q + g
	c = g
	goto a
E:
	r = -1
	goto F
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a2 != 1 {
		T = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = T & 4294967223
		c = e
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if a3 != 0 {
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E == -1 {
		goto ag
	}
	F = E
ah:
	G = F
ai:
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(G)
	R = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S | 72
	c = e
	goto a
af:
	G = 0
	goto ai
ag:
	F = 8
	goto ah
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a7
	t = 8
	goto v
r:
	if l1 != 0 {
		goto aj
	}
ak:
	c = -1
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	goto ak
s:
	I = 0
	goto t
}
func Fn24446(m *base.Module, l0 int32, l1 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[165])))
	ba = c1
C:
	if ba != 0 {
		goto D
	}
	cC = 8902361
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
	c2 = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, _consts[168]))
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
	at = Fn24445(m, 0, c)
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
	az = Fn24445(m, 1, c)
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
	aF = Fn24445(m, 2, c)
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
	aL = Fn24445(m, 3, c)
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
	aR = Fn24445(m, 4, c)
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
	aY = Fn24445(m, 5, c)
	a = m.M
	b = m.StepsLeft
	if aY == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = aY
	*(*int32)(unsafe.Add(a, _consts[170])) = aR
	*(*int32)(unsafe.Add(a, _consts[171])) = aL
	*(*int32)(unsafe.Add(a, _consts[172])) = aF
	*(*int32)(unsafe.Add(a, _consts[173])) = az
	*(*int32)(unsafe.Add(a, _consts[165])) = at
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
	aZ = 8902361
ag:
	m.StepsLeft = b - 1
	am = Fn24553(m, aZ)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto ah
	}
ai:
	cV = 59
	*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[174]))) = uint8(cV)
	cr = am + 74433425
	if aj != 0 {
		goto aj
	}
	a0 = 8902361
ak:
	m.StepsLeft = b - 1
	a1 = Fn24553(m, a0)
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
	a2 = 8902361
ao:
	m.StepsLeft = b - 1
	a3 = Fn24553(m, a2)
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
	a4 = 8902361
as:
	m.StepsLeft = b - 1
	a5 = Fn24553(m, a4)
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
	a6 = 8902361
aw:
	m.StepsLeft = b - 1
	a7 = Fn24553(m, a6)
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
	an = 8902361
aA:
	m.StepsLeft = b - 1
	a8 = Fn24553(m, an)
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
	cE = *(*int32)(unsafe.Add(a, _consts[169]))
	cF = *(*int32)(unsafe.Add(a, _consts[170]))
	cG = *(*int32)(unsafe.Add(a, _consts[171]))
	cH = *(*int32)(unsafe.Add(a, _consts[172]))
	cI = *(*int32)(unsafe.Add(a, _consts[173]))
	cJ = *(*int32)(unsafe.Add(a, _consts[165]))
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
	base.MemoryCopy(m, int32(74433424), aZ, am)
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
	cB = 74433424
	goto aG
B:
	m.StepsLeft = b - 1
	a9 = Fn24445(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if a9 == -1 {
		B = bb
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[165]))) = a9
	ba = a9
	goto C
D:
	cC = ba + 8
	goto E
}
