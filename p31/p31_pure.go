package p31

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p25"
	"math"
	"unsafe"
)

func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, k, u, d, c, v, w, x, g, l, n, y, z, o, A int32
	var B, h, C, D, E, F, i, j, e, p, q, r, G, H, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(t) < 1073741824 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4279(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn96(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x + g
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(base.B2i32(l2 != l))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8593744
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	n = Fn102(m, d, g, g, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	z = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(base.B2i32(z == 0))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = E * 24
	j = F
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if p != 0 {
		goto e
	}
	q = e
f:
	r = 24
	i = i - r
	j = j + r
	e = q
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	m.StepsLeft = b - 1
	G = Fn4429(m, h, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	m.StepsLeft = b
	return c
c:
	goto g
e:
	if p != 12 {
		goto c
	}
	q = e + 1
	goto f
}
func Fn111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	c = 11296552
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+137)))
	if y != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (E - j) >> 4
	m.StepsLeft = b
	return 0
b:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == n {
		goto h
	}
	d = g
i:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = r + 16
	goto c
h:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		d = p
		goto i
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == t {
		goto j
	}
	e = h
k:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = v
	goto k
f:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == z {
		goto l
	}
	f = i
m:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = D + 16
	goto g
l:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	f = B
	goto m
}
func Fn136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, bu, bv, w, aw, F, ax, ay, G, q, bw, r, k, H, I, az int32
	var g, c, x, aA, bx, by, bz, bA, bB, bC, bD, bE, l, aB, s, bF int32
	var aC, J, bG, aD, K, bH, aE, L, bI, aF, N, bJ, aG, O, bK, aH int32
	var aI, bL, P, aJ, bM, aK, aL, B, bN, Q, bO, bP, R, bQ, aM, S int32
	var T, aN, h, d, y, aO, bR, bS, bT, bU, bV, bW, bX, bY, n, aP int32
	var t, bZ, aQ, U, b0, aR, V, b1, aS, W, b2, aT, X, b3, aU, Y int32
	var b4, aV, aW, b5, Z, aX, b6, aY, aZ, C, b7, aa, b8, b9, ab, ca int32
	var a0, ac, ad, a1, i, e, z, a2, cb, cc, cd, ce, cf, cg, ch, ci int32
	var o, a3, u, cj, a4, ae, ck, a5, af, cl, a6, ag, cm, a7, ah, cn int32
	var a8, ai, co, a9, ba, cp, aj, bb, cq, bc, bd, D, cr, ak, cs, ct int32
	var al, cu, be, am, an, bf, j, f, A, bg, cv, cw, cx, cy, cz, cA int32
	var cB, cC, p, bh, v, cD, bi, ao, cE, bj, ap, cF, bk, aq, cG, bl int32
	var ar, cH, bm, as, cI, bn, bo, cJ, at, bp, cK, bq, br, E, cL, au int32
	var cM, cN, av, cO, bs int32
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bt == 1 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 16 <= uint32(aw-F) {
		goto I
	}
	ax = 32
	ay = aw - w
	if uint32(ay) <= uint32(ax) {
		goto J
	}
	G = ay
K:
	m.StepsLeft = b - 1
	q = Fn4873(m, G)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + G
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 32
	r = q + 16
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = r
	k = l1 + 44
	H = 8408878
	I = 9
	az = 0
	g = 5381
	c = az
	x = az
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = I + x
	if 8 <= uint32(aA) {
		goto N
	}
	s = H - x
	switch aA - 1 {
	case 0:
		goto O
	case 1:
		aG = g
		O = s
		goto f
	case 2:
		goto P
	case 3:
		aE = g
		L = s
		goto g
	case 4:
		goto Q
	case 5:
		aC = g
		J = s
		goto h
	case 6:
		goto R
	default:
		P = g
	}
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = aJ + (bM|P)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == -1 {
		goto U
	}
	B = aL + aJ
	bN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bN != P|-2147483648 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Q == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bO != I {
		goto a
	}
	m.StepsLeft = b - 1
	bP = Fn6380(m, Q+16, H, I)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		R = B
		goto i
	}
a:
	aK = B + 12
	goto T
H:
	m.StepsLeft = b - 1
	bu = Fn4825(m, 16)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		r = bu
		goto e
	}
L:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 16
	r = F
	goto e
J:
	G = ax
	goto K
V:
	if R != 0 {
		goto W
	}
	aM = 0
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	S = 8413598
	T = 12
	aN = 0
	h = 5381
	d = aN
	y = aN
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = T + y
	if 8 <= uint32(aO) {
		goto Z
	}
	t = S - y
	switch aO - 1 {
	case 0:
		goto aa
	case 1:
		aU = h
		Y = t
		goto j
	case 2:
		goto ab
	case 3:
		aS = h
		W = t
		goto k
	case 4:
		goto ac
	case 5:
		aQ = h
		U = t
		goto l
	case 6:
		goto ad
	default:
		Z = h
	}
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = aX + (b6|Z)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == -1 {
		goto ag
	}
	C = aZ + aX
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b7 != Z|-2147483648 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if b8 != T {
		goto b
	}
	m.StepsLeft = b - 1
	b9 = Fn6380(m, aa+16, S, T)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		ab = C
		goto m
	}
b:
	aY = C + 12
	goto af
N:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	l = 33
	aB = 8
	g = bx + (by+(bz+(bA+(bB+(bC+(bD+(bE+g*l)*l)*l)*l)*l)*l)*l)*l
	c = c + aB
	x = x - aB
	goto M
n:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	P = bL + aH*33
	goto S
f:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aH = bK + aG*33
	aI = O + 1
	goto n
o:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aG = bJ + aF*33
	O = N + 1
	goto f
g:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aF = bI + aE*33
	N = L + 1
	goto o
p:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aE = bH + aD*33
	L = K + 1
	goto g
h:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aD = bG + aC*33
	K = J + 1
	goto p
R:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	aC = bF + g*33
	J = H - x + 1
	goto h
O:
	aH = g
	aI = s
	goto n
P:
	aF = g
	N = s
	goto o
Q:
	aD = g
	K = s
	goto p
i:
	goto V
U:
	R = 0
	goto i
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = bQ
	goto X
ah:
	if ab != 0 {
		goto ai
	}
	a0 = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	ac = 8408015
	ad = 9
	a1 = 0
	i = 5381
	e = a1
	z = a1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = ad + z
	if 8 <= uint32(a2) {
		goto al
	}
	u = ac - z
	switch a2 - 1 {
	case 0:
		goto am
	case 1:
		a8 = i
		ai = u
		goto q
	case 2:
		goto an
	case 3:
		a6 = i
		ag = u
		goto r
	case 4:
		goto ao
	case 5:
		a4 = i
		ae = u
		goto s
	case 6:
		goto ap
	default:
		aj = i
	}
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = bb + (cq|aj)<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == -1 {
		goto as
	}
	D = bd + bb
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cr != aj|-2147483648 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ak == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cs != ad {
		goto c
	}
	m.StepsLeft = b - 1
	ct = Fn6380(m, ak+16, ac, ad)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		al = D
		goto t
	}
c:
	bc = D + 12
	goto ar
Z:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	n = 33
	aP = 8
	h = bR + (bS+(bT+(bU+(bV+(bW+(bX+(bY+h*n)*n)*n)*n)*n)*n)*n)*n
	d = d + aP
	y = y - aP
	goto Y
u:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	Z = b5 + aV*33
	goto ae
j:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aV = b4 + aU*33
	aW = Y + 1
	goto u
v:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aU = b3 + aT*33
	Y = X + 1
	goto j
k:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aT = b2 + aS*33
	X = W + 1
	goto v
w:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aS = b1 + aR*33
	W = V + 1
	goto k
l:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aR = b0 + aQ*33
	V = U + 1
	goto w
ad:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	aQ = bZ + h*33
	U = S - y + 1
	goto l
aa:
	aV = h
	aW = t
	goto u
ab:
	aT = h
	X = t
	goto v
ac:
	aR = h
	V = t
	goto w
m:
	goto ah
ag:
	ab = 0
	goto m
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	a0 = ca
	goto aj
at:
	if al != 0 {
		goto au
	}
	be = 0
av:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = be
	am = 8408122
	an = 11
	bf = 0
	j = 5381
	f = bf
	A = bf
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = an + A
	if 8 <= uint32(bg) {
		goto ax
	}
	v = am - A
	switch bg - 1 {
	case 0:
		goto ay
	case 1:
		bm = j
		as = v
		goto x
	case 2:
		goto az
	case 3:
		bk = j
		aq = v
		goto y
	case 4:
		goto aA
	case 5:
		bi = j
		ao = v
		goto z
	case 6:
		goto aB
	default:
		at = j
	}
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bq = bp + (cK|at)<<2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == -1 {
		goto aE
	}
	E = br + bp
	cL = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cL != at|-2147483648 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if au == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cM != an {
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn6380(m, au+16, am, an)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		av = E
		goto A
	}
d:
	bq = E + 12
	goto aD
al:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
	ch = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	o = 33
	a3 = 8
	i = cb + (cc+(cd+(ce+(cf+(cg+(ch+(ci+i*o)*o)*o)*o)*o)*o)*o)*o
	e = e + a3
	z = z - a3
	goto ak
B:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	aj = cp + a9*33
	goto aq
q:
	co = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a9 = co + a8*33
	ba = ai + 1
	goto B
C:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a8 = cn + a7*33
	ai = ah + 1
	goto q
r:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a7 = cm + a6*33
	ah = ag + 1
	goto C
D:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	a6 = cl + a5*33
	ag = af + 1
	goto r
s:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a5 = ck + a4*33
	af = ae + 1
	goto D
ap:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	a4 = cj + i*33
	ae = ac - z + 1
	goto s
am:
	a9 = i
	ba = u
	goto B
an:
	a7 = i
	ah = u
	goto C
ao:
	a5 = i
	af = u
	goto D
t:
	goto at
as:
	al = 0
	goto t
au:
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	be = cu
	goto av
aF:
	if av != 0 {
		goto aG
	}
	bs = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bs
	m.StepsLeft = b
	return 0
ax:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
	p = 33
	bh = 8
	j = cv + (cw+(cx+(cy+(cz+(cA+(cB+(cC+j*p)*p)*p)*p)*p)*p)*p)*p
	f = f + bh
	A = A - bh
	goto aw
E:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	at = cJ + bn*33
	goto aC
x:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bn = cI + bm*33
	bo = as + 1
	goto E
F:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bm = cH + bl*33
	as = ar + 1
	goto x
y:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bl = cG + bk*33
	ar = aq + 1
	goto F
G:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bk = cF + bj*33
	aq = ap + 1
	goto y
z:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bj = cE + bi*33
	ap = ao + 1
	goto G
aB:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
	bi = cD + j*33
	ao = am - A + 1
	goto z
ay:
	bn = j
	bo = v
	goto E
az:
	bl = j
	ar = v
	goto F
aA:
	bj = j
	ap = v
	goto G
A:
	goto aF
aE:
	av = 0
	goto A
aG:
	cO = *(*int32)(unsafe.Add(a, uint32(av)))
	bs = cO
	goto aH
}
func Fn149(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, g, i, j, k, d, e, l, n, o, p, q int32
	var b int64
	h = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	m.StepsLeft = c - 1
	g = Fn4848(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = c - 1
	j = Fn4873(m, 1792)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 == d {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = b
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o << 2
	p = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if p&1 != 0 {
		goto e
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto d
e:
	m.StepsLeft = c - 1
	Fn74(m, 11292156, 44, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn195(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, f, e, u, j, k, v, w, x, l, n, o, g, y int32
	var h, z, A, c, p, B, q, r, C, s, D, E, F int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = t
	i = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = f + u + 3
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w != 1 {
		goto b
	}
	o = j
c:
	g = o << 4
	y = *(*int32)(unsafe.Add(a, _consts[39]))
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(y-h) < uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = h + g
	c = h
	p = k & -262145
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = B << 4
	if q != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s != 0 {
		d = s
		i = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn4827(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	m.StepsLeft = b
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(e)+60))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(f) {
		goto i
	}
	n = f
j:
	o = x + j - n
	goto c
i:
	n = l
	goto j
d:
	m.StepsLeft = b - 1
	z = Fn3126(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		p = k | 262144
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	r = 48
	base.MemoryCopy(m, c+r, d+r, q)
	goto g
}
func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, E, d, p, F, g, G, h, H, q, i, I, j, e, r, s int32
	var t, u, k, v, w, x, l, y, z, J, f, A, K, L, N, c int32
	var O, P, n, Q, R, B, S, T, U, C, D, V, W, X, Y, Z int32
	var aa, ab int32
	_ = Y
	o = 0
	E = m.G0
	d = E - 336
	m.G0 = d
	p = d + 4
	base.MemoryFill(m, p, o, int32(332))
	if l0&3 == o {
		e = l0
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 0 {
		goto e
	}
	g = l0 + 1
	if g&3 == 0 {
		e = g
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G == 0 {
		f = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		e = h
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		f = h
		goto c
	}
	q = 3
	i = l0 + q
	if i&q == 0 {
		e = i
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		f = i
		goto c
	}
	j = l0 + 4
	if j&3 != 0 {
		f = j
		goto c
	}
	e = j
b:
	r = e - 5
	s = e - 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto f
	}
	x = u
	l = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J != 0 {
		x = z
		l = l + y
		goto g
	}
	f = z
c:
	A = f - l0
h:
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = 10206340
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	m.StepsLeft = b - 1
	c = Fn746(m, p, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = l1
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P | 268435456
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn4825(m, 44)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4405(m, n, 0, 131, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if B == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 2 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	U = *(*int32)(unsafe.Add(a, uint32(T+B)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
j:
	C = 8596816
	D = 11200772
k:
	m.StepsLeft = b - 1
	Fn262(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+76)))
	m.StepsLeft = b - 1
	Y = Fn731(m, c, C, c+44, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	m.StepsLeft = b - 1
	Fn747(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 11200776
	m.G0 = d + 336
	m.StepsLeft = b
	return c
e:
	A = 0
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	C = 8596752
	D = 11200768
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = n
	goto j
}
func Fn270(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, c, v, h, i, w, j, k, x, y, f, l, n, o, p int32
	var q, r, s, z, A, d, B, C, D, E, F, G, t, H, g, I int32
	var J, K int64
	e = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	h = 1
	if v != h {
		goto c
	}
	k = l0 + 48
	m.StepsLeft = b - 1
	x = Fn696(m, k, c+32, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto e
	}
	l = 9
f:
	if f != 0 {
		goto g
	}
	n = 12
h:
	o = k
	p = l
	q = f
	r = 1
	s = n
i:
	m.StepsLeft = b - 1
	Fn661(m, p, r, q, s, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn697(m, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if B == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn4371(m, D, 8495343, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		o = j
		p = h
		q = e
		r = e
		s = j
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	l = 2
	goto f
g:
	n = 0
	goto h
l:
	base.MemoryCopy(m, d+112, c+32, int32(48))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = F
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = K
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if G != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if C == 0 {
		goto l
	}
	goto k
m:
	t = *(*int32)(unsafe.Add(a, uint32(d)+120))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	goto n
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var at, b, c, au, V, W, v, w, X, x, Y, Z, d, aa, y, ab int32
	var z, o, ac, A, p, ad, B, q, ae, C, k, af, D, E, g, ag int32
	var F, av, ah, ai, e, aj, G, ak, H, r, al, I, s, am, J, t int32
	var an, K, l, ao, L, N, O, aw, u, P, ap, n, ax, Q, h, ay int32
	var R, i, az, S, j, aA, T, U, aq, ar, as int32
	_, _, _, _ = ax, ay, az, aA
	at = m.G0
	b = at - 16
	m.G0 = b
	m.StepsLeft = f - 1
	c = Fn287(m, 1)
	a = m.M
	f = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = V & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	v = V & 1048575
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = int32(uint32(W) >> 20)
	if w != 0 {
		goto f
	}
	x = v
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if Y != 0 {
		goto h
	}
	ai = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e&7 != 0 {
		goto i
	}
	ak = e & 65528
	if ak != 0 {
		goto j
	}
	H = 16
k:
	if ak != 0 {
		goto l
	}
	r = int32(uint32(e) >> 16)
m:
	al = r & 255
	if al != 0 {
		goto n
	}
	I = H | 8
o:
	if al != 0 {
		goto p
	}
	s = int32(uint32(r) >> 8)
q:
	am = s & 15
	if am != 0 {
		goto r
	}
	J = I | 4
s:
	if am != 0 {
		goto t
	}
	t = int32(uint32(s) >> 4)
u:
	an = t & 3
	if an != 0 {
		goto v
	}
	K = J | 2
w:
	if an != 0 {
		goto x
	}
	l = int32(uint32(t) >> 2)
y:
	if l&1 != 0 {
		L = l
		N = K
		goto a
	}
	if l == 0 {
		goto z
	}
	ao = 1
	L = int32(uint32(l) >> (uint(ao) % 32))
	N = K + ao
a:
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	u = O + 32
	P = 1
A:
	if w != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - 1074
	ap = 16
	n = *(*int32)(unsafe.Add(a, uint32(P<<2+c+ap)))
	ax = base.B2i32(uint32(n) < 65536)
	if uint32(n) < 65536 {
		goto C
	}
	Q = 0
D:
	if uint32(n) < 65536 {
		goto E
	}
	h = n
F:
	ay = base.B2i32(uint32(h) < 16777216)
	if uint32(h) < 16777216 {
		goto G
	}
	R = Q
H:
	if uint32(h) < 16777216 {
		goto I
	}
	i = h
J:
	az = base.B2i32(uint32(i) < 268435456)
	if uint32(i) < 268435456 {
		goto K
	}
	S = R
L:
	if uint32(i) < 268435456 {
		goto M
	}
	j = i
N:
	aA = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto O
	}
	T = S
P:
	if uint32(j) < 1073741824 {
		goto Q
	}
	U = j
R:
	if uint32(U) < 1073741824 {
		goto S
	}
	aq = T + 1
T:
	if U < 0 {
		goto U
	}
	ar = aq
V:
	as = P<<5 - ar
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	m.G0 = b + 16
	m.StepsLeft = f
	return c
e:
	m.StepsLeft = f
	return 0
f:
	X = v | 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	x = X
	goto g
h:
	Z = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d&7 != 0 {
		goto X
	}
	ab = d & 65528
	if ab != 0 {
		goto Y
	}
	z = 16
Z:
	if ab != 0 {
		goto aa
	}
	o = int32(uint32(d) >> 16)
ab:
	ac = o & 255
	if ac != 0 {
		goto ac
	}
	A = z | 8
ad:
	if ac != 0 {
		goto ae
	}
	p = int32(uint32(o) >> 8)
af:
	ad = p & 15
	if ad != 0 {
		goto ag
	}
	B = A | 4
ah:
	if ad != 0 {
		goto ai
	}
	q = int32(uint32(p) >> 4)
aj:
	ae = q & 3
	if ae != 0 {
		goto ak
	}
	C = B | 2
al:
	if ae != 0 {
		goto am
	}
	k = int32(uint32(q) >> 2)
an:
	if k&1 != 0 {
		D = k
		E = C
		goto c
	}
	if k == 0 {
		goto ao
	}
	af = 1
	D = int32(uint32(k) >> (uint(af) % 32))
	E = C + af
c:
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	g = E
d:
	ag = int32(uint32(x) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	if ag != 0 {
		goto ap
	}
	F = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto ar
	}
	ah = 0
as:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av | ah
	u = g
	P = F
	goto A
ao:
	g = 32
	goto d
X:
	if d&1 != 0 {
		goto at
	}
	aa = 2
	if d&aa != 0 {
		goto au
	}
	y = aa
av:
	D = int32(uint32(d) >> (uint(y) % 32))
	E = y
	goto c
at:
	g = 0
	goto d
au:
	y = 1
	goto av
Y:
	z = 0
	goto Z
aa:
	o = d
	goto ab
ac:
	A = z
	goto ad
ae:
	p = o
	goto af
ag:
	B = A
	goto ah
ai:
	q = p
	goto aj
ak:
	C = B
	goto al
am:
	k = q
	goto an
ap:
	F = 2
	goto aq
ar:
	ah = x << (uint(32-g) % 32)
	goto as
z:
	O = 32
	goto b
i:
	if e&1 != 0 {
		goto aw
	}
	aj = 2
	if e&aj != 0 {
		goto ax
	}
	G = aj
ay:
	L = int32(uint32(e) >> (uint(G) % 32))
	N = G
	goto a
aw:
	O = 0
	goto b
ax:
	G = 1
	goto ay
j:
	H = 0
	goto k
l:
	r = e
	goto m
n:
	I = H
	goto o
p:
	s = r
	goto q
r:
	J = I
	goto s
t:
	t = s
	goto u
v:
	K = J
	goto w
x:
	l = t
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + w - 1075
	as = 53 - u
	goto W
C:
	Q = ap
	goto D
E:
	h = n << 16
	goto F
G:
	R = Q | 8
	goto H
I:
	i = h << 8
	goto J
K:
	S = R | 4
	goto L
M:
	j = i << 4
	goto N
O:
	T = S | 2
	goto P
Q:
	U = j << 2
	goto R
S:
	aq = 32
	goto T
U:
	ar = T
	goto V
}
func Fn294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, B, i, C, D, j, k, q, l, E, r, s, d, e, c, F int32
	var t, n, f, G, u, v, w, g, x, H, I, o, p, y, z, A int32
	var J int32
	h = l1 >> 5
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = h + B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = C
	k = D
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j <= i {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn287(m, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	r = 0
	if r < h {
		goto e
	}
	s = r
f:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + (l + 20)
	if d != s<<2 {
		goto h
	}
	c = l0 + 20
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = c + F<<2
	n = l1 & 31
	if n == 0 {
		goto i
	}
	v = 0
	w = v
	g = v
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = g + c
	H = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(g+e))) = int32(int64(w) | int64(H<<(uint(n)%32)))
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	o = int32(uint32(I) >> (uint(32-n) % 32))
	p = g + 4
	if uint32(c+p) < uint32(t) {
		w = o
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(p+e))) = o
	y = i + base.B2i32(o != 0)
k:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = y
	if l0 != 0 {
		goto l
	}
a:
	m.StepsLeft = a
	return l
c:
	q = 1
	j = j << (uint(q) % 32)
	k = k + q
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	s = h
	goto f
h:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	d = d + 4
	goto g
i:
	f = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(f+c)))
	*(*int32)(unsafe.Add(b, uint32(f+e))) = G
	u = f + 4
	if uint32(c+u) < uint32(t) {
		f = u
		goto m
	}
	y = i
	goto k
l:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= z) {
		A = z << 2
		J = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[45])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = J
		*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[45]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn6405(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, l, n, d, o, p, q, r, s, c, t, H, I, e, J, f int32
	var K, g, L, u, v, w, h, j, i, x, y, z, k, A, N int32
	var B, O, P, C, D, E, Q, F int64
	_ = I
	G = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	n = G - l
	if n != 0 {
		goto b
	}
	d = l<<2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+d)))
	p = *(*int32)(unsafe.Add(b, uint32(l1+d)))
	if o != p {
		goto d
	}
	r = 4
	if 24 < d+r {
		d = d - r
		goto c
	}
	s = 0
e:
	c = s
f:
	if c == 0 {
		goto g
	}
	I = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	e = l0
i:
	J = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	f = Fn287(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = int32(uint32(c) >> 31)
	if c < 0 {
		goto k
	}
	g = l1
l:
	L = *(*int32)(unsafe.Add(b, uint32(g)+16))
	u = 20
	v = e + u
	w = *(*int32)(unsafe.Add(b, uint32(e)+16))
	h = 20
	B = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int64(*(*uint32)(unsafe.Add(b, uint32(h+e))))
	P = int64(*(*uint32)(unsafe.Add(b, uint32(g+h))))
	C = O - (B + P)
	*(*uint32)(unsafe.Add(b, uint32(h+f))) = uint32(C)
	D = int64(uint64(C)>>32) & 1
	j = h + 4
	if uint32(g+j) < uint32(g+L<<2+u) {
		h = j
		B = D
		goto m
	}
	i = j - 20
	E = D
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = i + f
	y = v + i
	if uint32(v+w<<2) <= uint32(y) {
		goto o
	}
	Q = int64(*(*uint32)(unsafe.Add(b, uint32(y))))
	F = Q - E
	*(*uint32)(unsafe.Add(b, uint32(x+20))) = uint32(F)
	i = i + 4
	E = int64(uint64(F)>>32) & 1
	goto n
b:
	s = n
	goto e
d:
	if uint32(o) < uint32(p) {
		goto p
	}
	q = 1
q:
	c = q
	goto f
p:
	q = -1
	goto q
g:
	m.StepsLeft = a - 1
	t = Fn287(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int64)(unsafe.Add(b, uint32(t)+16)) = 1
		m.StepsLeft = a
		return t
	}
j:
	m.StepsLeft = a
	return 0
h:
	e = l1
	goto i
k:
	g = l0
	goto l
a:
	m.StepsLeft = a
	return f
o:
	z = w + 1
	k = x + 16
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z - 1
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	if N == 0 {
		z = A
		k = k - 4
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = A
	goto a
	goto a
}
func Fn371(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, n, o, f, d, p, h, q, r, i, c, v, s, e int32
	var w, t, x, g, y, j, z, A int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4194304 != 0 {
		goto c
	}
	if k&16777216 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if z&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = u << 3
	o = n | 4
	f = (n + 11) & -8
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(f) <= uint32(p-h) {
		goto d
	}
	q = f + 16
	r = p - d
	if uint32(r) < uint32(q) {
		goto e
	}
	i = r
f:
	m.StepsLeft = b - 1
	c = Fn4873(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + i
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f
	e = s
g:
	if o != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w&-30408705 | 5242880
	t = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+x<<3) <= uint32(g) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn371(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = g + 8
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + f
	e = h
	goto g
e:
	i = q
	goto f
b:
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, e, l, o)
	goto i
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, c, y, e, f, n, g, z, h, A, B, o, C, p int32
	var q, r, s, D, t, E, u, F, i, G, j, H, k, I, J, K int32
	var v, l, L, N int32
	var O int64
	_, _ = A, I
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x&33554431 == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	m.StepsLeft = b - 1
	c = Fn4658(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
	h = e
e:
	m.StepsLeft = b - 1
	A = Fn4905(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = C
f:
	if e != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	u = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if l3 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(H) {
		v = i
		l = j
		goto k
	}
	k = j
l:
	m.StepsLeft = b - 1
	I = Fn4905(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = K
	l = k
k:
	L = 32
	*(*uint8)(unsafe.Add(a, uint32(v+l+15))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(z) {
		p = g
		q = f
		r = n
		goto f
	}
	h = g
	goto e
g:
	s = 16
	base.MemoryCopy(m, q+r+s, c+s, e)
	goto h
i:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	k = 1
	goto l
}
func Fn417(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, g, h, u, i, d, v, j, w, x, k, l, n, o int32
	var y, p, q, z, e, A, r, B, C, D, E, s, F int32
	_ = C
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto g
	}
	if g == 0 {
		goto c
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	j = 1
	m.StepsLeft = b - 1
	w = Fn692(m, d, c+12, c+8, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto j
	}
	k = 9
	l = d
	n = j
	o = 28
k:
	m.StepsLeft = b - 1
	Fn661(m, k, n, 0, o, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn522(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[46])) = s
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e+16, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	if E == 0 {
		goto b
	}
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = A
	goto e
f:
	if e != 0 {
		goto l
	}
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = z
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	s = q
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	e = p
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		i = 0
		k = h
		l = i
		n = f
		o = i
		goto k
	}
a:
	m.StepsLeft = b
	return
}
func Fn430(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, d, R, p, S, g, T, U, q, r, V, h, i, W, X int32
	var s, t, Y, j, k, Z, u, v, aa, ab, ac, c, ad, w, x, e int32
	var y, f, l, z, A, n, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, ae int32
	o = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 3 {
		goto f
	}
	g = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn678(m, g, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r == 0 {
		G = g
		H = q
		goto b
	}
	h = r
h:
	i = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto i
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn678(m, i, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if t == 0 {
		G = i
		H = s
		goto b
	}
	j = t
j:
	k = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto k
	}
	v = 3
	m.StepsLeft = b - 1
	aa = Fn685(m, k, d+12, v)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		I = k
		J = v
		K = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ac
l:
	if c < 0 {
		goto m
	}
	w = 16
	x = h + w
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = j + w
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x == y {
		goto n
	}
	if uint32(e) < uint32(f) {
		goto o
	}
	l = f
p:
	if uint32(c) < uint32(l) {
		goto q
	}
	z = l
r:
	m.StepsLeft = b - 1
	A = Fn6380(m, x, y, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto s
	}
	if uint32(c) < uint32(f) {
		goto t
	}
	n = f
u:
	if uint32(e) < uint32(n) {
		goto v
	}
	B = 1
w:
	if uint32(c) < uint32(e) {
		goto x
	}
	C = e
y:
	if C != n {
		goto z
	}
	D = 0
A:
	E = D
B:
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
f:
	p = 3
	m.StepsLeft = b - 1
	Fn660(m, p, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		L = 0
		N = o
		O = o
		P = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	L = K
	N = I
	O = J
	P = 9
	goto e
b:
	I = G
	J = H
	K = 4
	goto c
g:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	h = U
	goto h
i:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	j = X
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	c = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
n:
	F = 0
	goto C
o:
	l = e
	goto p
q:
	z = c
	goto r
s:
	E = A
	goto B
t:
	n = c
	goto u
v:
	B = -1
	goto w
x:
	C = c
	goto y
z:
	D = B
	goto A
}
func Fn432(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, d, V, u, W, g, X, Y, v, w, Z, h, i, aa, ab int32
	var x, y, ac, j, k, ad, z, A, ae, af, ag, c, ah, B, C, e int32
	var D, f, l, E, n, o, p, q, ai, aj, F, G, r, H, I, J int32
	var s, K, L, N, O, P, Q, R, S, T, ak int32
	t = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 3 {
		goto g
	}
	g = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn678(m, g, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w == 0 {
		K = g
		L = v
		goto b
	}
	h = w
i:
	i = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto j
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn678(m, i, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y == 0 {
		K = i
		L = x
		goto b
	}
	j = y
k:
	k = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto l
	}
	A = 3
	m.StepsLeft = b - 1
	ae = Fn685(m, k, d+12, A)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		N = k
		O = A
		P = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ag
m:
	if c < 0 {
		goto n
	}
	B = 16
	C = h + B
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = j + B
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto o
	}
	if uint32(e) < uint32(f) {
		goto p
	}
	l = f
q:
	if uint32(c) < uint32(l) {
		goto r
	}
	E = l
s:
	n = C
	o = D
	p = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto u
	}
	q = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[49]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[49]))))
	if F == G {
		n = n + q
		o = o + q
		p = p - q
		goto t
	}
	s = F - G
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn661(m, T, S, 0, Q, R)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
g:
	u = 3
	m.StepsLeft = b - 1
	Fn660(m, u, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		Q = 0
		R = t
		S = t
		T = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	Q = P
	R = N
	S = O
	T = 9
	goto f
b:
	N = K
	O = L
	P = 4
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Y
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ab
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	c = z
	goto m
n:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
o:
	s = 0
	goto d
p:
	l = e
	goto q
r:
	E = c
	goto s
u:
	if uint32(c) < uint32(f) {
		goto v
	}
	r = f
w:
	if uint32(e) < uint32(r) {
		goto x
	}
	H = 1
y:
	if uint32(c) < uint32(e) {
		goto z
	}
	I = e
A:
	if I != r {
		goto B
	}
	J = 0
C:
	s = J
	goto d
v:
	r = c
	goto w
x:
	H = -1
	goto y
z:
	I = c
	goto A
B:
	J = H
	goto C
}
func Fn455(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, h, z, A, B, i, C, j, D, E, f, d, F int32
	var G, k, H, l, n, o, p, q, r, s, I, t, u, v, g, w int32
	var J int32
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		f = l1
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if h&65280 != 0 {
		goto e
	}
	i = h
f:
	if i&255 == 6 {
		goto g
	}
	m.StepsLeft = c - 1
	j = Fn691(m, b, 1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		f = b
		d = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn666(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	w = b
h:
	m.StepsLeft = c - 1
	Fn4547(m, w)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&32 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(G) <= uint32(int32(uint32(k-1)>>2)) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[42]))
	l = *(*int32)(unsafe.Add(a, uint32(H+k)))
	if l == 0 {
		goto c
	}
	n = 3
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&n != 0 {
		goto j
	}
	p = n
k:
	if o&8 != 0 {
		goto l
	}
	q = 2
m:
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if f != b {
		goto i
	}
	w = f
	goto h
e:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	i = B
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = b
	d = C
	goto b
a:
	m.StepsLeft = c
	return
c:
	r = 2
	m.StepsLeft = c - 1
	s = Fn3112(m, d)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s == 0 {
		g = r
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if t&8 == 0 {
		g = r
		goto d
	}
	u = 3
	if t&u != 0 {
		goto n
	}
	v = u
o:
	g = v
	goto d
j:
	p = 2
	goto k
l:
	q = p
	goto m
n:
	v = 2
	goto o
}
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, e, J, k, ae, l, n, o, K, L, N, p, O, q int32
	var f, P, r, af, s, t, u, Q, R, S, v, T, w, g, U, x int32
	var ag, y, z, A, V, W, X, B, Y, C, h, Z, D, ah, E, F int32
	var G, aa, ab, ac, H, ad, I, c int32
	d = l2 + 16
	i = l1
	j = l0 + 12
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto b
	}
	P = 1
	if f == l2 {
		c = P
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	af = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if r != af {
		goto b
	}
	s = 0
	if r == s {
		w = s
		goto c
	}
	t = f + 16
	u = d
	Q = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if R == S {
		goto m
	}
	w = R - S
c:
	if w == 0 {
		c = P
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	U = 1
	if g == l2 {
		c = U
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if x != ag {
		goto d
	}
	y = 0
	if x == y {
		C = y
		goto e
	}
	z = g + 16
	A = d
	V = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if W == X {
		goto o
	}
	C = W - X
e:
	if C == 0 {
		c = U
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == 0 {
		goto f
	}
	Z = 1
	if h == l2 {
		c = Z
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if D != ah {
		goto f
	}
	E = 0
	if D == E {
		I = E
		goto g
	}
	F = h + 16
	G = d
	aa = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ab == ac {
		goto q
	}
	I = ab - ac
g:
	if I == 0 {
		c = Z
		goto a
	}
f:
	c = 0
a:
	m.StepsLeft = a
	return c
k:
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if e == 0 {
		goto h
	}
	J = 1
	if l2 == e {
		c = J
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if k != ae {
		goto h
	}
	l = 0
	if k == l {
		q = l
		goto i
	}
	n = e + 16
	o = d
	K = k
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L == N {
		goto s
	}
	q = L - N
i:
	if q == 0 {
		c = J
		goto a
	}
h:
	i = i - 1
	j = j + 4
	goto j
s:
	p = 1
	O = K - p
	if O != 0 {
		n = n + p
		o = o + p
		K = O
		goto r
	}
	q = l
	goto i
m:
	v = 1
	T = Q - v
	if T != 0 {
		t = t + v
		u = u + v
		Q = T
		goto l
	}
	w = s
	goto c
o:
	B = 1
	Y = V - B
	if Y != 0 {
		z = z + B
		A = A + B
		V = Y
		goto n
	}
	C = y
	goto e
q:
	H = 1
	ad = aa - H
	if ad != 0 {
		F = F + H
		G = G + H
		aa = ad
		goto p
	}
	I = E
	goto g
}
func Fn564(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, g, h, i, j, k, b, l, n, o, p, e, d int32
	switch l0 - 2 {
	case 0:
		b = 248
		goto a
	case 1, 3, 4, 5:
		goto d
	case 2:
		goto e
	case 6:
		goto f
	default:
	}
	switch l0 - 12 {
	case 0:
		goto g
	case 1, 2, 3:
		goto d
	case 4:
		goto h
	default:
	}
	if l0 == 32 {
		goto i
	}
	if l0 == 64 {
		goto j
	}
	if l0 == 128 {
		goto k
	}
	if l0 == 256 {
		goto l
	}
	if l0 == 1022 {
		goto m
	}
	if l0 == 4096 {
		goto n
	}
	if l0 == 16384 {
		goto o
	}
	if l0 == 32768 {
		goto p
	}
	b = 236
a:
	l = *(*int32)(unsafe.Add(c, _consts[51]))
	n = *(*int32)(unsafe.Add(c, uint32(l+b)))
	m.StepsLeft = a - 1
	o = Fn569(m, n)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 1
	d = o
c:
	*(*uint16)(unsafe.Add(c, uint32(d)+2)) = uint16(e)
	m.StepsLeft = a
	return d
f:
	b = 244
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = a - 1
	j = Fn575(m, 1)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 15
	d = j
	goto c
k:
	m.StepsLeft = a - 1
	h = Fn575(m, 1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = 7
	d = h
	goto c
n:
	m.StepsLeft = a - 1
	f = Fn575(m, 1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 12
	d = f
	goto c
m:
	b = 252
	goto a
l:
	b = 16
	goto a
o:
	b = 232
	goto a
g:
	b = 212
	goto a
j:
	b = 120
	goto a
i:
	b = 220
	goto a
h:
	b = 216
	goto a
e:
	b = 240
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, H, p, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, i int32
	var ah, j, ai, q, k, aj, l, f, r, s, t, u, n, v, w, x int32
	var o, y, z, ak, h, g, d, al, A, am, an, B, ao, C, ap, aq int32
	var ar, as, at, au, D int32
	var av, aw, ax, ay, az, aA, aB int64
	_ = U
	E = m.G0
	e = E - 160
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if G&64 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	c = e + 24
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	K = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	L = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	P = 11202028
	av = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aw
	m.StepsLeft = b - 1
	Fn407(m, P, 4)
	a = m.M
	b = m.StepsLeft
	ax = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	Q = 11202064
	ay = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	m.StepsLeft = b - 1
	Fn407(m, Q, 8)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = R
	az = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aA
	m.StepsLeft = b - 1
	Fn523(m)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	U = 11294908
	aB = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(aB, int64(32))
	V = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = W
	X = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ae
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = af
	if l1&3 == 0 {
		f = l1
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag == 0 {
		goto h
	}
	i = l1 + 1
	if i&3 == 0 {
		f = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		h = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		f = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai == 0 {
		h = j
		goto c
	}
	q = 3
	k = l1 + q
	if k&q == 0 {
		f = k
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		h = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		h = l
		goto c
	}
	f = l
b:
	r = f - 5
	s = f - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto i
	}
	x = u
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ak != 0 {
		x = z
		o = o + y
		goto j
	}
	h = z
c:
	g = h - l1
k:
	m.StepsLeft = b - 1
	d = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if g != 0 {
		goto l
	}
m:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(g+A))) = uint8(am)
	m.StepsLeft = b - 1
	Fn639(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	if uint32(l2) <= 2 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	ar = Fn637(m, 4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn628(m, e+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, e+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = ar
q:
	m.G0 = e + 160
	m.StepsLeft = b
	return D
e:
	D = 0
	goto q
f:
	p = 6
	goto g
h:
	g = 0
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	base.MemoryCopy(m, A, l1, g)
	goto m
n:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, _consts[65])) = aq
	goto p
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, i, G, j, H, p, k, I, l, f, q, r, s, t int32
	var n, u, v, w, o, x, y, J, h, g, d, K, z, L, N, O int32
	var A, c, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, B, an, C, ao, ap, D int32
	var aq, ar, as int32
	var at, au, av, aw, ax, ay, az int64
	_ = aa
	E = m.G0
	e = E - 160
	m.G0 = e
	if l2&3 == 0 {
		f = l2
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if F == 0 {
		goto e
	}
	i = l2 + 1
	if i&3 == 0 {
		f = i
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if G == 0 {
		h = i
		goto c
	}
	j = l2 + 2
	if j&3 == 0 {
		f = j
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H == 0 {
		h = j
		goto c
	}
	p = 3
	k = l2 + p
	if k&p == 0 {
		f = k
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == 0 {
		h = k
		goto c
	}
	l = l2 + 4
	if l&3 != 0 {
		h = l
		goto c
	}
	f = l
b:
	q = f - 5
	r = f - 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	t = q + s
	n = r + s
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = n
		goto f
	}
	w = t
	o = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J != 0 {
		w = y
		o = o + x
		goto g
	}
	h = y
c:
	g = h - l2
h:
	m.StepsLeft = b - 1
	d = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if g != 0 {
		goto i
	}
j:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(g+z))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if N&64 != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 1
	A = 262
l:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	c = e + 24
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	S = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	V = 11202028
	at = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = at
	au = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = au
	m.StepsLeft = b - 1
	Fn407(m, V, 4)
	a = m.M
	b = m.StepsLeft
	av = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = av
	W = 11202064
	aw = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aw
	m.StepsLeft = b - 1
	Fn407(m, W, 8)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	ax = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ay
	m.StepsLeft = b - 1
	Fn523(m)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	aa = 11294908
	az = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(az, int64(32))
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ak
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = al
	m.StepsLeft = b - 1
	Fn639(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	C = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[65])) = 8
	m.StepsLeft = b - 1
	Fn626(m, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn628(m, e+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, e+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = e + 160
	m.StepsLeft = b
	return
e:
	g = 0
	goto h
a:
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, z, l2, g)
	goto j
k:
	A = 6
	goto l
m:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	m.StepsLeft = b - 1
	Fn4827(m, D)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	goto o
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, h, i, p, e, d, q, r, s, j, k, t, l int32
	var u, v, w, f int32
	var x float64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	g = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto c
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p < i {
		f = i
		goto d
	}
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 6 {
		goto h
	}
	if uint32(e) <= 2 {
		goto i
	}
	if e == 3 {
		goto j
	}
e:
	f = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	f = 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn4619(m, d, c+12, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q - 4 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
l:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	j = 5
	goto f
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	j = 4
	goto f
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	if e == 1 {
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	m.StepsLeft = b - 1
	v = Fn681(m, 8411922, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto e
	}
	goto g
	goto g
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, i, j, k, q, f, g, r, s, c, t, u, l, v int32
	var w, n, x, y, z, A, h, e int32
	var B int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	i = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto e
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q < k {
		e = k
		goto a
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 2 {
		goto f
	}
	if f == 3 {
		goto g
	}
	if f != 8 {
		e = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	l = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
i:
	e = base.B2i32(l == 0)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	e = 1
	goto a
f:
	g = 0
	if f != 1 {
		h = g
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn681(m, 8411897, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = g
		goto a
	}
	h = g
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn705(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, y, o, z, A, p, g, B, c, d, q, C, h int32
	var r, s, D, t, E, u, v, e, f, w, i, x int32
	var F, G int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == j {
		goto a
	}
	l = l0 + 32
	n = k << 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if y&2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	A = *(*int32)(unsafe.Add(a, uint32(z+o)))
	p = A
c:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 1 {
		goto d
	}
	e = g
	f = l
	w = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	i = 16
	x = w - i
	if x != 0 {
		e = e + i
		f = f + i
		w = x
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	p = l1 + 32
	goto c
d:
	c = g
	d = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+q)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(d+r))) = s
	*(*int32)(unsafe.Add(a, uint32(d+q))) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if s&65280 != 0 {
		goto g
	}
h:
	t = 12
	E = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = E
	u = 16
	v = c + u
	if v != g+n {
		c = v
		d = d + u
		goto f
	}
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto h
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, e, r, s, c, l, t, G, u, h, n, H, i, I, v, w int32
	var o, x, p, f, g, q, J, K, y, z, A, j, k, L, N, O int32
	var d, B int32
	var C, P, D, Q, E, R int64
	F = m.G0
	e = F - 32
	m.G0 = e
	r = 24
	s = l0 + l1*r
	c = l0
	l = l0 + r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(s) {
		goto c
	}
	m.G0 = e + 32
	m.StepsLeft = a
	return
a:
	B = 24
	c = c + B
	l = l + B
	goto f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	G = *(*int32)(unsafe.Add(b, uint32(t)+72))
	if G != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	if u == 0 {
		goto a
	}
	h = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	if n == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h)+12)))
	switch H - 1 {
	case 0, 2:
		goto h
	default:
	}
i:
	h = h + 16
	goto g
h:
	i = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(i) {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(i)))
	v = i + 24
	w = *(*int32)(unsafe.Add(b, uint32(I)+20))
	o = 0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if x == o {
		j = w
		k = o
		goto b
	}
	p = n + 1
	f = w
	g = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if q == 0 {
		goto l
	}
	if g == q {
		goto d
	}
	m.StepsLeft = a - 1
	J = Fn6299(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn6299(m, q)
	b = m.M
	a = m.StepsLeft
	if J == K {
		goto d
	}
	j = f
	k = g
b:
	m.StepsLeft = a - 1
	L = Fn6299(m, k)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	O = Fn6299(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		i = v
		goto j
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+16))
	d = v - 24
	P = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = P
	D = *(*int64)(unsafe.Add(b, uint32(c)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = Q
	E = *(*int64)(unsafe.Add(b, uint32(c)))
	R = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c))) = R
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(d))) = E
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = E
	goto c
e:
	j = z
	k = o
	goto b
l:
	j = f
	k = g
	goto b
d:
	y = 1
	z = f + y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if A != 0 {
		p = p + y
		f = z
		g = A
		goto k
	}
	goto e
	goto e
}
func Fn729(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, F, e, G, r, g, d, H, I, i, J, j, K, s, k int32
	var L, o, f, t, u, v, w, p, x, y, z, q, A, B, N, h int32
	var C, D, O, P, Q, R, S, T, E, U, V, W, X, Y, Z, aa int32
	var ab, l, ac, ad int32
	n = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = m.G0
	e = F - 32
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if G != 0 {
		l = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == 0 {
		goto e
	}
	g = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if H == 1 {
		goto i
	}
j:
	g = g + 16
	goto h
k:
	m.StepsLeft = b
	return base.B2i32(l != 0)
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	m.StepsLeft = b - 1
	Fn4367(m, 16, 8487858, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 32
	goto k
e:
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if T == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W == 0 {
		l = n
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, X, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	l = n
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	m.StepsLeft = b - 1
	Fn4365(m, 32, 8511648, e+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	l = -1
	goto b
g:
	goto m
i:
	if d&3 == 0 {
		f = d
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I == 0 {
		goto n
	}
	i = d + 1
	if i&3 == 0 {
		f = i
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == 0 {
		h = i
		goto d
	}
	j = d + 2
	if j&3 == 0 {
		f = j
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		h = j
		goto d
	}
	s = 3
	k = d + s
	if k&s == 0 {
		f = k
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		h = k
		goto d
	}
	o = d + 4
	if o&3 != 0 {
		h = o
		goto d
	}
	f = o
c:
	t = f - 5
	u = f - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	p = u + v
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = p
		goto o
	}
	z = w
	q = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if N != 0 {
		z = B
		q = q + A
		goto p
	}
	h = B
d:
	C = h - d
q:
	m.StepsLeft = b - 1
	D = Fn4401(m, 11202132, d, C)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if P == 0 {
		goto g
	}
	goto j
n:
	C = 0
	goto q
a:
	m.StepsLeft = b
	return 0
}
func Fn746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, c, u, v, w, x, y, f, z, j, A, B, C, D, k int32
	var E, F, G, H, I, e, J, K, L, N, O, P, l, Q, n, R int32
	var g, h, o, p, q, i, r, s, S, T, U int32
	_, _ = B, L
	t = m.G0
	d = t - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn4825(m, 332)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(332))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	m.StepsLeft = b - 1
	Fn4668(m, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4378(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 | z | 397320
	j = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if j != 0 {
		goto d
	}
	k = f
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+76)))
	m.StepsLeft = b - 1
	G = Fn4626(m, E, base.B2i32(F == 1))
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	e = m.T0[I].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	L = Fn4437(m, K, e, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	l = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if Q == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 10 {
		goto f
	}
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&2 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	Fn363(m, c, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	m.StepsLeft = b - 1
	B = Fn731(m, c, j, c+44, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	k = D
	goto e
f:
	g = n + 16
	h = 8490281
	o = 10
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto i
	}
	s = p - q
j:
	if s == 0 {
		goto b
	}
	goto g
i:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto h
	}
	s = 0
	goto j
}
func Fn754(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, i, k, l, n, h, o, p, q, c, r, s, t, u, e int32
	var v, w, x, y, f, z, A, B, g, C, D int32
	_ = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	l = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn722(m, l1, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn722(m, l1, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4451(m, r, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	goto h
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aB, cx, k, d, e, cy, i, aC, X, aD, cz, aE, C, r, aF, cA int32
	var Y, aG, aH, aI, D, cB, aJ, aK, Z, aL, cC, aM, E, s, aN, cD int32
	var aa, aO, aP, aQ, F, cE, aR, aS, ab, aT, cF, aU, G, t, aV, cG int32
	var ac, aW, aX, aY, H, cH, aZ, a0, ad, a1, cI, a2, I, u, a3, cJ int32
	var ae, a4, a5, a6, cK, a7, cL, a8, h, j, l, af, a9, ba, bb, bc int32
	var ag, bd, be, bf, ah, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, J, K, ai, aj, ak, bv, bw, cM, o, p, v, al int32
	var bx, am, by, bz, bA, bB, bC, bD, f, cN, bE, cO, bF, cP, bG, cQ int32
	var bH, cR, bI, cS, bJ, cT, bK, cU, cV, bL, bM, bN, g, bO, an, bP int32
	var cW, bQ, L, w, bR, cX, ao, bS, bT, bU, N, cY, bV, bW, ap, bX int32
	var cZ, bY, O, x, bZ, c0, aq, b0, b1, b2, P, c1, b3, b4, ar, b5 int32
	var c2, b6, Q, y, b7, c3, as, b8, b9, ca, R, c4, cb, cc, at, cd int32
	var c5, ce, S, z, cf, c6, au, cg, ch, ci, c7, b, n, c8, T, c9 int32
	var U, da, cj, V, db, av, q, ck, cl, cm, cn, aw, co, cp, cq, ax int32
	var cr, cs, dc, A, ct, B, dd, de, cu, df, cv, dg, cw, dh, di, ay int32
	var dj, az, dk, aA, dl, dm, dn, W int32
	_, _, _, _, _, _, _, _ = cA, cD, cG, cJ, cX, c0, c3, c6
	aB = 0
	cx = m.G0
	k = cx - 32
	m.G0 = k
	if l0 == aB {
		W = aB
		goto g
	}
	d = k + 28
	e = 0
	cy = m.G0
	i = cy - 16
	switch e {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 5
	n = -1
b:
	if n == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	az = Fn4876(m, 2, 4, 0)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	m.StepsLeft = c - 1
	aA = Fn4849(m)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	dm = 1
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dn
	W = 1
g:
	m.G0 = k + 32
	m.StepsLeft = c
	return W
a:
	n = b
	goto b
n:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a7 == 58 {
		goto p
	}
	a8 = l0
q:
	h = 0
	j = a8
	l = -1
	af = a7
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = 0
	if base.B2i32(af&255 == 58)&base.B2i32(l < a9) == a9 {
		goto s
	}
	ah = 1
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ah)%32)))) = uint16(bg)
	bh = j + ah
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bi == bg {
		goto t
	}
	if h != 7 {
		bL = bh
		bM = h
		bN = bi
		goto k
	}
u:
	n = 0
	goto b
m:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	X = aC - 48
	if 9 < uint32(X) {
		b = e
		goto a
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32(aD-48) {
		goto v
	}
	if aC == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	aE = 48
	C = cz - aE
	r = 10
	aF = X*r + aD - aE
	cA = base.B2i32(uint32(C) < uint32(r))
	if uint32(C) < uint32(r) {
		goto w
	}
	Y = aF
x:
	if 255 < uint32(Y) {
		b = e
		goto a
	}
	if uint32(C) < uint32(r) {
		goto y
	}
	aG = 2
z:
	aH = Y
	aI = aG
A:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aH)
	D = l0 + aI
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cB != 46 {
		b = e
		goto a
	}
	aJ = D + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	Z = aK - 48
	if 9 < uint32(Z) {
		b = e
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aL-48) {
		goto B
	}
	if aK == 48 {
		b = e
		goto a
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aM = 48
	E = cC - aM
	s = 10
	aN = Z*s + aL - aM
	cD = base.B2i32(uint32(E) < uint32(s))
	if uint32(E) < uint32(s) {
		goto C
	}
	aa = aN
D:
	if 255 < uint32(aa) {
		b = e
		goto a
	}
	if uint32(E) < uint32(s) {
		goto E
	}
	aO = 2
F:
	aP = aa
	aQ = aO
G:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aP)
	F = aQ + aJ
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cE != 46 {
		b = e
		goto a
	}
	aR = F + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ab = aS - 48
	if 9 < uint32(ab) {
		b = e
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if 9 < uint32(aT-48) {
		goto H
	}
	if aS == 48 {
		b = e
		goto a
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	aU = 48
	G = cF - aU
	t = 10
	aV = ab*t + aT - aU
	cG = base.B2i32(uint32(G) < uint32(t))
	if uint32(G) < uint32(t) {
		goto I
	}
	ac = aV
J:
	if 255 < uint32(ac) {
		b = e
		goto a
	}
	if uint32(G) < uint32(t) {
		goto K
	}
	aW = 2
L:
	aX = ac
	aY = aW
M:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aX)
	H = aY + aR
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cH != 46 {
		b = e
		goto a
	}
	aZ = H + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ad = a0 - 48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	if uint32(a1-48) <= 9 {
		goto N
	}
	a5 = 1
	a6 = ad
O:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(a6)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a5+aZ))))
	n = base.B2i32(cK == 0)
	goto b
v:
	aH = X
	aI = 1
	goto A
w:
	Y = C + aF*r
	goto x
y:
	aG = 3
	goto z
B:
	aP = Z
	aQ = 1
	goto G
C:
	aa = E + aN*s
	goto D
E:
	aO = 3
	goto F
H:
	aX = ab
	aY = 1
	goto M
I:
	ac = G + aV*t
	goto J
K:
	aW = 3
	goto L
N:
	if a0 == 48 {
		b = e
		goto a
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	a2 = 48
	I = cI - a2
	u = 10
	a3 = ad*u + a1 - a2
	cJ = base.B2i32(uint32(I) < uint32(u))
	if uint32(I) < uint32(u) {
		goto P
	}
	ae = a3
Q:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(I) < uint32(u) {
		goto R
	}
	a4 = 2
S:
	a5 = a4
	a6 = ae
	goto O
P:
	ae = I + a3*u
	goto Q
R:
	a4 = 3
	goto S
p:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cL == 58 {
		a8 = l0 + 1
		goto q
	}
	n = 0
	goto b
T:
	g = 0
	bO = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	an = bO - 48
	if 9 < uint32(an) {
		b = g
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bP-48) {
		goto U
	}
	if bO == 48 {
		b = g
		goto a
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bQ = 48
	L = cW - bQ
	w = 10
	bR = an*w + bP - bQ
	cX = base.B2i32(uint32(L) < uint32(w))
	if uint32(L) < uint32(w) {
		goto V
	}
	ao = bR
W:
	if 255 < uint32(ao) {
		b = g
		goto a
	}
	if uint32(L) < uint32(w) {
		goto X
	}
	bS = 2
Y:
	bT = ao
	bU = bS
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bT)
	N = p + bU
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cY != 46 {
		b = g
		goto a
	}
	bV = N + 1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	ap = bW - 48
	if 9 < uint32(ap) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(bX-48) {
		goto aa
	}
	if bW == 48 {
		b = g
		goto a
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	bY = 48
	O = cZ - bY
	x = 10
	bZ = ap*x + bX - bY
	c0 = base.B2i32(uint32(O) < uint32(x))
	if uint32(O) < uint32(x) {
		goto ab
	}
	aq = bZ
ac:
	if 255 < uint32(aq) {
		b = g
		goto a
	}
	if uint32(O) < uint32(x) {
		goto ad
	}
	b0 = 2
ae:
	b1 = aq
	b2 = b0
af:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b1)
	P = b2 + bV
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c1 != 46 {
		b = g
		goto a
	}
	b3 = P + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	ar = b4 - 48
	if 9 < uint32(ar) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32(b5-48) {
		goto ag
	}
	if b4 == 48 {
		b = g
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	b6 = 48
	Q = c2 - b6
	y = 10
	b7 = ar*y + b5 - b6
	c3 = base.B2i32(uint32(Q) < uint32(y))
	if uint32(Q) < uint32(y) {
		goto ah
	}
	as = b7
ai:
	if 255 < uint32(as) {
		b = g
		goto a
	}
	if uint32(Q) < uint32(y) {
		goto aj
	}
	b8 = 2
ak:
	b9 = as
	ca = b8
al:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b9)
	R = ca + b3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c4 != 46 {
		b = g
		goto a
	}
	cb = R + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	at = cc - 48
	if 9 < uint32(at) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if uint32(cd-48) <= 9 {
		goto am
	}
	ch = 1
	ci = at
an:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ci)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ch+cb))))
	b = base.B2i32(c7 == 0)
	goto a
k:
	h = h + 1
	j = bL
	l = bM
	af = bN
	goto r
ao:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	bL = ai + 1
	bM = l
	bN = cV
	goto k
h:
	if v < 0 {
		goto i
	}
	bx = 1
	am = i + v<<(uint(bx)%32)
	by = (o-v)<<(uint(bx)%32) + 2
	if by != 0 {
		goto ap
	}
aq:
	if 6 < o {
		goto i
	}
	bz = 1
	bA = 7 - o
	if bA <= bz {
		goto ar
	}
	bB = bA
as:
	bC = bB << 1
	if bC == 0 {
		goto i
	}
	base.MemoryFill(m, am, int32(0), bC)
i:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	f = 8
	cN = bD<<(uint(f)%32) | int32(uint32(bD)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cN)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cO = bE<<(uint(f)%32) | int32(uint32(bE)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cO)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cP = bF<<(uint(f)%32) | int32(uint32(bF)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cP)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cQ = bG<<(uint(f)%32) | int32(uint32(bG)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cQ)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cR = bH<<(uint(f)%32) | int32(uint32(bH)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cR)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cS = bI<<(uint(f)%32) | int32(uint32(bI)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cS)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cT = bJ<<(uint(f)%32) | int32(uint32(bJ)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cT)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cU = bK<<(uint(f)%32) | int32(uint32(bK)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cU)
	if al == 0 {
		goto T
	}
	n = 1
	goto b
d:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(J)
	ai = j + K
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj == 0 {
		goto at
	}
	ak = 0
	if h == 7 {
		b = ak
		goto a
	}
	if aj == 58 {
		goto ao
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(aj != 46) != 0 {
		b = ak
		goto a
	}
	bv = 1
	bw = h + bv
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bw&7<<(uint(bv)%32)))) = uint16(cM)
	o = bw
	p = j
	v = l
	al = ak
	goto h
l:
	bk = 4
	bl = bj + ag<<(uint(bk)%32)
	bm = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bn = bm - 48
	if 10 <= uint32(bn) {
		goto au
	}
	bp = bn
av:
	bq = bl<<(uint(bk)%32) + bp
	br = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bs = br - 48
	if 10 <= uint32(bs) {
		goto aw
	}
	bu = bs
ax:
	J = bq<<4 + bu
	K = 4
	goto d
ay:
	bj = bf - 87
	goto l
s:
	ba = base.I32_extend8_s(af)
	bb = ba - 48
	if 10 <= uint32(bb) {
		goto az
	}
	ag = bb
aA:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	be = bd - 48
	if uint32(be) < 10 {
		bj = be
		goto l
	}
	bf = bd | 32
	if uint32(bf-97) <= 5 {
		goto ay
	}
	J = ag
	K = 1
	goto d
az:
	bc = ba | 32
	if 5 < uint32(bc-97) {
		goto u
	}
	ag = bc - 87
	goto aA
t:
	o = h
	p = bh
	v = h
	al = ah
	goto h
aB:
	J = bq
	K = 3
	goto d
aC:
	J = bl
	K = 2
	goto d
au:
	bo = bm | 32
	if 5 < uint32(bo-97) {
		goto aC
	}
	bp = bo - 87
	goto av
aw:
	bt = br | 32
	if 5 < uint32(bt-97) {
		goto aB
	}
	bu = bt - 87
	goto ax
at:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = j
		v = l
		al = 1
		goto h
	}
	n = 0
	goto b
ap:
	base.MemoryCopy(m, am-o<<1+14, am, by)
	goto aq
ar:
	bB = bz
	goto as
U:
	bT = an
	bU = 1
	goto Z
V:
	ao = L + bR*w
	goto W
X:
	bS = 3
	goto Y
aa:
	b1 = ap
	b2 = 1
	goto af
ab:
	aq = O + bZ*x
	goto ac
ad:
	b0 = 3
	goto ae
ag:
	b9 = ar
	ca = 1
	goto al
ah:
	as = Q + b7*y
	goto ai
aj:
	b8 = 3
	goto ak
am:
	if cc == 48 {
		b = g
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	ce = 48
	S = c5 - ce
	z = 10
	cf = at*z + cd - ce
	c6 = base.B2i32(uint32(S) < uint32(z))
	if uint32(S) < uint32(z) {
		goto aD
	}
	au = cf
aE:
	if 255 < uint32(au) {
		b = g
		goto a
	}
	if uint32(S) < uint32(z) {
		goto aF
	}
	cg = 2
aG:
	ch = cg
	ci = au
	goto an
aD:
	au = S + cf*z
	goto aE
aF:
	cg = 3
	goto aG
o:
	if l0&3 == 0 {
		q = l0
		goto e
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c8 == 0 {
		goto aH
	}
	T = l0 + 1
	if T&3 == 0 {
		q = T
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c9 == 0 {
		A = T
		goto f
	}
	U = l0 + 2
	if U&3 == 0 {
		q = U
		goto e
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if da == 0 {
		A = U
		goto f
	}
	cj = 3
	V = l0 + cj
	if V&cj == 0 {
		q = V
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if db == 0 {
		A = V
		goto f
	}
	av = l0 + 4
	if av&3 != 0 {
		A = av
		goto f
	}
	q = av
e:
	ck = q - 5
	cl = q - 4
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = 4
	cn = ck + cm
	aw = cl + cm
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	cp = -2139062144
	if (16843008-co|co)&cp == cp {
		ck = cn
		cl = aw
		goto aI
	}
	cq = cn
	ax = aw
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = 1
	cs = cq + cr
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dc != 0 {
		cq = cs
		ax = ax + cr
		goto aJ
	}
	A = cs
f:
	ct = A - l0
aK:
	if 256 <= uint32(ct) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 52
aM:
	if l2 != 0 {
		goto aN
	}
	ay = 0
	m.StepsLeft = c - 1
	Fn6150(m, ay, 2, 8509242, ay)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	W = ay
	goto g
aH:
	ct = 0
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[83])) = 1
	goto aM
aN:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dd&64 != 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	cu = de - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn4827(m, B)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto c
	}
j:
	cv = 0
	dg = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dg
	m.StepsLeft = c - 1
	cw = Fn4348(m, cv, 8516111, k+16)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cw
	*(*int32)(unsafe.Add(a, uint32(k))) = cw + 16
	m.StepsLeft = c - 1
	Fn6150(m, 0, 2, 8432873, k)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di == 0 {
		W = cv
		goto g
	}
c:
	m.StepsLeft = c
	return 0
}
func Fn921(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var G, H, I, J, j, e, c, f, aE, aF, aG, g, k, aH, K, aI int32
	var L, aJ, aK, aL, N, l, O, n, o, P, Q, R, S, T, p, U int32
	var V, W, aM, X, Y, Z, q, r, aN, aa, d, ab, h, aO, aP, aQ int32
	var i, s, aR, ac, aS, ad, aT, aU, aV, ae, t, af, u, v, ag, ah int32
	var ai, aj, ak, w, al, am, an, aW, ao, ap, aq, x, y, aX, ar, as int32
	var aY, aZ, at, a0, au, av, aw, a1, ax, a2, ay int32
	var az, z, a3, a4, a5, aA, a6, a7, A, B, aB, a8, a9, C, aC, ba int64
	var bb, D, E, aD, bc, bd, F, be, bf, bg, bh int64
	G = 0
	az = 0
	H = l2 + 8
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = I << 3
	j = H + J
	z = l1 - 1
	a3 = base.I64_div_s(z, int64(4))
	a4 = base.I64_div_s(z, int64(-100))
	a5 = base.I64_div_s(z, int64(400))
	aA = (l1*365+a3+a4+a5)*86400 - 62167132800
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if base.B2i32(l1&3 == az) == G {
		f = G
		goto a
	}
	a6 = base.I64_rem_s(l1, int64(100))
	if base.B2i32(a6 == 0) == 0 {
		f = 1
		goto a
	}
	a7 = base.I64_rem_s(l1, int64(400))
	f = base.B2i32(a7 == 0)
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aE - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		B = az
	}
b:
	aB = B
h:
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	C = aA + aB + a8 - a9
	d = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ab = 0
	aC = 0
	if base.B2i32(l1&3 == aC) == ab {
		h = ab
		goto c
	}
	ba = base.I64_rem_s(l1, int64(100))
	if base.B2i32(ba == 0) == 0 {
		h = 1
		goto c
	}
	bb = base.I64_rem_s(l1, int64(400))
	h = base.B2i32(bb == 0)
c:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		E = aC
	}
d:
	aD = E
l:
	bc = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	bd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	F = aD + aA + bc - bd
	if C < F {
		goto m
	}
	at = 8
	*(*int64)(unsafe.Add(a, uint32(j+at))) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = 3
	av = a0 << (uint(au) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+av))) = F
	aw = l2 + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(a1)+44)))
	*(*int64)(unsafe.Add(a, uint32(av+aw+at))) = bg
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(a2)+40)))
	*(*int64)(unsafe.Add(a, uint32(aw+ax<<(uint(au)%32)))) = bh
	ay = ax
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 2
	m.StepsLeft = b
	return
e:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = (base.I64_extend_i32_u(f&base.B2i32(59 < aa)) + base.I64_extend_i32_s(aa-1)) * 86400
	goto b
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(g < 3)))
	aH = base.I32_div_s(k, int32(400))
	K = base.I32_rem_s(k, int32(100))
	aI = base.I32_div_s(k, int32(-100))
	L = 1
	aJ = base.I32_rem_s(g+9, int32(12))
	aK = base.I32_div_s(base.I32_extend16_s(aJ*26+24), int32(10))
	aL = base.I32_div_s(base.I32_extend8_s(K), int32(4))
	N = 7
	l = base.I32_rem_s(aH+K+aI<<(uint(L)%32)+base.I32_extend16_s(aK+L)+base.I32_extend8_s(aL), N)
	if l < 0 {
		goto o
	}
	O = l
p:
	n = aG - O
	if n < 0 {
		goto q
	}
	o = n
r:
	P = f*48 + 8662416
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= Q {
		goto s
	}
	S = R
t:
	T = S
	p = o * 86400
	U = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = T - 1
	if V == 0 {
		goto v
	}
	W = U + 7
	aM = *(*int32)(unsafe.Add(a, uint32(P+g<<2-4)))
	if W < aM {
		T = V
		p = p + 604800
		U = W
		goto u
	}
v:
	X = g - 1
	Y = 0
	if Y < X {
		goto w
	}
	Z = Y
x:
	q = Z
	r = P
	A = base.I64_extend_i32_s(p)
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		B = A
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	q = q - 1
	r = r + 4
	A = A + base.I64_extend_i32_s(aN*86400)
	goto y
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.I64_extend_i32_s(aF * 86400)
	goto h
o:
	O = l + N
	goto p
q:
	o = n + 7
	goto r
s:
	S = Q
	goto t
w:
	Z = X
	goto x
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = (base.I64_extend_i32_u(h&base.B2i32(59 < ar)) + base.I64_extend_i32_s(ar-1)) * 86400
	goto d
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(i < 3)))
	aR = base.I32_div_s(s, int32(400))
	ac = base.I32_rem_s(s, int32(100))
	aS = base.I32_div_s(s, int32(-100))
	ad = 1
	aT = base.I32_rem_s(i+9, int32(12))
	aU = base.I32_div_s(base.I32_extend16_s(aT*26+24), int32(10))
	aV = base.I32_div_s(base.I32_extend8_s(ac), int32(4))
	ae = 7
	t = base.I32_rem_s(aR+ac+aS<<(uint(ad)%32)+base.I32_extend16_s(aU+ad)+base.I32_extend8_s(aV), ae)
	if t < 0 {
		goto z
	}
	af = t
A:
	u = aQ - af
	if u < 0 {
		goto B
	}
	v = u
C:
	ag = h*48 + 8662416
	ah = 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai <= ah {
		goto D
	}
	aj = ai
E:
	ak = aj
	w = v * 86400
	al = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = ak - 1
	if am == 0 {
		goto G
	}
	an = al + 7
	aW = *(*int32)(unsafe.Add(a, uint32(ag+i<<2-4)))
	if an < aW {
		ak = am
		w = w + 604800
		al = an
		goto F
	}
G:
	ao = i - 1
	ap = 0
	if ap < ao {
		goto H
	}
	aq = ap
I:
	x = aq
	y = ag
	D = base.I64_extend_i32_s(w)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		E = D
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	x = x - 1
	y = y + 4
	D = D + base.I64_extend_i32_s(aX*86400)
	goto J
j:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = base.I64_extend_i32_s(aP * 86400)
	goto l
z:
	af = t + ae
	goto A
B:
	v = u + 7
	goto C
D:
	aj = ah
	goto E
H:
	aq = ao
	goto I
m:
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(j+8))) = F
	as = l2 + J
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	be = int64(*(*int32)(unsafe.Add(a, uint32(aY)+44)))
	*(*int64)(unsafe.Add(a, uint32(as)+56)) = be
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+40)))
	*(*int64)(unsafe.Add(a, uint32(as - -64))) = bf
	ay = I
	goto n
}
func Fn923(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aF, c, D, aG, aH, aI, aJ, E, aK, aL, e, n, F, G, aM int32
	var aN, aO, d, H, I, J, o, h, K, L, N, aP, aQ, O, aR, P int32
	var Q, R, aS, S, aT, T, U, V, W, p, i, X, Y, Z, aU, aV int32
	var aa, aW, ab, ac, ad, aX, ae, aY, af, ag, ah, ai, q, j, aj, ak int32
	var al, aZ, a0, am, a1, an, ao, ap, a2, aq, a3, ar, as, at, au, g int32
	var r, av, a4, a5, s int32
	var a6, aw, ax, ay, az, f, aA, k, t, a7, a8, a9, aB, ba, bb, bc int64
	var u, bd, be, bf, v, bg, bh, bi, bj, w, bk, bl, bm, aC, bn, bo int64
	var bp, x, bq, br, bs, y, bt, bu, bv, bw, aD, l, z, bx, by, bz int64
	var aE, bA, bB, bC, A, bD, bE, bF, B, bG, bH, bI, bJ, bK, bL int64
	C = 0
	aF = m.G0
	c = aF - 336
	m.G0 = c
	base.MemoryFill(m, c+8, C, int32(104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if aG == C {
		goto b
	}
	e = c + 112
	n = 0
	m.StepsLeft = b - 1
	Fn934(m, l1, e, c+120, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	aw = 86400
	ax = base.I64_rem_s(l1, aw)
	ay = ax>>63&aw + ax
	F = base.I32_wrap_i64(ay)
	G = 60
	aM = base.I32_rem_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(aM)
	aN = base.I32_div_u_s(F, int32(3600))
	az = base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aO = base.I32_div_s(base.I32_wrap_i64(az*4294963696+ay), G)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(aO)
	f = *(*int64)(unsafe.Add(a, uint32(c)+112))
	aA = 1
	k = f - aA
	d = c + 8
	H = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I << 3
	o = H + J
	t = k - aA
	a7 = base.I64_div_s(t, int64(4))
	a8 = base.I64_div_s(t, int64(-100))
	a9 = base.I64_div_s(t, int64(400))
	aB = (k*365+a7+a8+a9)*86400 - 62167132800
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	ba = Fn922(m, K, k)
	a = m.M
	b = m.StepsLeft
	bb = int64(*(*int32)(unsafe.Add(a, uint32(K)+16)))
	bc = *(*int64)(unsafe.Add(a, uint32(h)+8))
	u = aB + ba + bb - bc
	L = *(*int32)(unsafe.Add(a, uint32(h)+36))
	m.StepsLeft = b - 1
	bd = Fn922(m, L, k)
	a = m.M
	b = m.StepsLeft
	be = int64(*(*int32)(unsafe.Add(a, uint32(L)+16)))
	bf = *(*int64)(unsafe.Add(a, uint32(h)+24))
	v = bd + aB + be - bf
	if u < v {
		goto c
	}
	O = 8
	*(*int64)(unsafe.Add(a, uint32(o+O))) = u
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	P = 3
	Q = aR << (uint(P) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+Q))) = v
	R = c + 64
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(aS)+44)))
	*(*int64)(unsafe.Add(a, uint32(Q+R+O))) = bi
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(aT)+40)))
	*(*int64)(unsafe.Add(a, uint32(R+S<<(uint(P)%32)))) = bj
	T = S
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 2
	U = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = V << 3
	p = U + W
	w = f - 1
	bk = base.I64_div_s(w, int64(4))
	bl = base.I64_div_s(w, int64(-100))
	bm = base.I64_div_s(w, int64(400))
	aC = (f*365+bk+bl+bm)*86400 - 62167132800
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	X = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	bn = Fn922(m, X, f)
	a = m.M
	b = m.StepsLeft
	bo = int64(*(*int32)(unsafe.Add(a, uint32(X)+16)))
	bp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aC + bn + bo - bp
	Y = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	bq = Fn922(m, Y, f)
	a = m.M
	b = m.StepsLeft
	br = int64(*(*int32)(unsafe.Add(a, uint32(Y)+16)))
	bs = *(*int64)(unsafe.Add(a, uint32(i)+24))
	y = bq + aC + br - bs
	if x < y {
		goto e
	}
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(p+aa))) = x
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = 3
	ac = aW << (uint(ab) % 32)
	*(*int64)(unsafe.Add(a, uint32(U+ac))) = y
	ad = c + 64
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(aX)+44)))
	*(*int64)(unsafe.Add(a, uint32(ac+ad+aa))) = bv
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(aY)+40)))
	*(*int64)(unsafe.Add(a, uint32(ad+ae<<(uint(ab)%32)))) = bw
	af = ae
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 2
	aD = 1
	l = f + aD
	ag = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah << 3
	q = ag + ai
	z = l - aD
	bx = base.I64_div_s(z, int64(4))
	by = base.I64_div_s(z, int64(-100))
	bz = base.I64_div_s(z, int64(400))
	aE = (l*365+bx+by+bz)*86400 - 62167132800
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = b - 1
	bA = Fn922(m, aj, l)
	a = m.M
	b = m.StepsLeft
	bB = int64(*(*int32)(unsafe.Add(a, uint32(aj)+16)))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	A = aE + bA + bB - bC
	ak = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	bD = Fn922(m, ak, l)
	a = m.M
	b = m.StepsLeft
	bE = int64(*(*int32)(unsafe.Add(a, uint32(ak)+16)))
	bF = *(*int64)(unsafe.Add(a, uint32(j)+24))
	B = bD + aE + bE - bF
	if A < B {
		goto g
	}
	am = 8
	*(*int64)(unsafe.Add(a, uint32(q+am))) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 3
	ao = a1 << (uint(an) % 32)
	*(*int64)(unsafe.Add(a, uint32(ag+ao))) = B
	ap = c + 64
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bI = int64(*(*int32)(unsafe.Add(a, uint32(a2)+44)))
	*(*int64)(unsafe.Add(a, uint32(ao+ap+am))) = bI
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(a3)+40)))
	*(*int64)(unsafe.Add(a, uint32(ap+aq<<(uint(an)%32)))) = bJ
	ar = aq
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 2
	as = 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(at) <= uint32(as) {
		goto i
	}
	au = at
j:
	g = c - -64
	r = au - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	if r == av {
		s = av
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < bK {
		goto l
	}
	g = g + 8
	r = r - 1
	goto k
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return s
b:
	if l2 != 0 {
		goto m
	}
	E = D
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+40))
	s = aK + aL*20
	goto a
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(aH+aI<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	E = aJ
	goto n
c:
	*(*int64)(unsafe.Add(a, uint32(o))) = u
	*(*int64)(unsafe.Add(a, uint32(o+8))) = v
	N = d + J
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aP)+44)))
	*(*int64)(unsafe.Add(a, uint32(N)+56)) = bg
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(aQ)+40)))
	*(*int64)(unsafe.Add(a, uint32(N - -64))) = bh
	T = I
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(p))) = x
	*(*int64)(unsafe.Add(a, uint32(p+8))) = y
	Z = d + W
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bt = int64(*(*int32)(unsafe.Add(a, uint32(aU)+44)))
	*(*int64)(unsafe.Add(a, uint32(Z)+56)) = bt
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bu = int64(*(*int32)(unsafe.Add(a, uint32(aV)+40)))
	*(*int64)(unsafe.Add(a, uint32(Z - -64))) = bu
	af = V
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(q))) = A
	*(*int64)(unsafe.Add(a, uint32(q+8))) = B
	al = d + ai
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bG = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+44)))
	*(*int64)(unsafe.Add(a, uint32(al)+56)) = bG
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(a0)+40)))
	*(*int64)(unsafe.Add(a, uint32(al - -64))) = bH
	ar = ah
	goto h
i:
	au = as
	goto j
o:
	s = a4 + a5*20
	goto a
l:
	if l2 != 0 {
		goto p
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	goto o
p:
	bL = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bL
	goto q
}
func Fn930(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, R, v, S, c, w, T, U, V, j, x, y, z, h, k int32
	var A, W, X, l, B, e, i, n, Y, C, D, Z, E, aa, d, F int32
	var ab, ac, ad, ae, G, af, ag, o, H, I, J, g, p, K, ah, ai int32
	var q, aj, ak, al, am, an, ao, ap, L, aq int32
	var N, r, O, ar, as, at, P, s, au, t, Q, av, aw, ax int64
	_ = Y
	u = 0
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if base.B2i32(N == 0) == u {
		goto d
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if R != 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if as != 1 {
		L = 0
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b
	return aq
c:
	m.StepsLeft = b
	return L
h:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	if l1 < at {
		goto g
	}
	B = base.I32_wrap_i64(N) - 1
	P = *(*int64)(unsafe.Add(a, uint32(f+B<<3)))
	if l1 < P {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if Z != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al-1))))
	m.StepsLeft = b
	return aj + am*20
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f != 0 {
		goto h
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	v = 0
	S = m.G0
	c = S - 336
	m.G0 = c
	base.MemoryFill(m, c+8, v, int32(104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	T = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if T == v {
		goto k
	}
	m.StepsLeft = b - 1
	Fn935(m, c+112, l1)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(c)+112))
	O = 1
	j = c + 8
	m.StepsLeft = b - 1
	Fn921(m, l0, r-O, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn921(m, l0, r, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn921(m, l0, r+O, j)
	a = m.M
	b = m.StepsLeft
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(y) <= uint32(x) {
		goto l
	}
	z = y
m:
	h = c - -64
	k = z - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if k == A {
		l = A
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(h-40)))
	if l1 < ar {
		goto o
	}
	h = h + 8
	k = k - 1
	goto n
p:
	m.StepsLeft = b
	return l
a:
	m.G0 = c + 336
	goto p
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(w)+40))
	l = U + V*20
	goto a
l:
	z = x
	goto m
q:
	l = W + X*20
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	goto q
r:
	ax = *(*int64)(unsafe.Add(a, uint32(f+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ax
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+e))))
	L = an + ap*20
	goto c
i:
	e = u
	i = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto r
	}
	n = int32(uint32(e+i) >> 1)
	s = *(*int64)(unsafe.Add(a, uint32(f+n<<3)))
	Y = base.B2i32(l1 < s)
	if l1 < s {
		goto t
	}
	C = i
u:
	if l1 < s {
		goto v
	}
	D = n
w:
	e = D
	i = C
	goto s
t:
	C = n
	goto u
v:
	D = e
	goto w
j:
	E = 0
	aa = m.G0
	d = aa - 336
	m.G0 = d
	base.MemoryFill(m, d+8, E, int32(104))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ab = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if ab == E {
		goto x
	}
	m.StepsLeft = b - 1
	Fn935(m, d+112, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(d)+112))
	Q = 1
	o = d + 8
	m.StepsLeft = b - 1
	Fn921(m, l0, t-Q, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn921(m, l0, t, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn921(m, l0, t+Q, o)
	a = m.M
	b = m.StepsLeft
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(I) <= uint32(H) {
		goto y
	}
	J = I
z:
	g = d - -64
	p = J - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if p == K {
		q = K
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < av {
		goto B
	}
	g = g + 8
	p = p - 1
	goto A
C:
	m.StepsLeft = b
	return q
b:
	m.G0 = d + 336
	goto C
x:
	if l2 != 0 {
		goto D
	}
	G = F
E:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+40))
	q = af + ag*20
	goto b
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int64)(unsafe.Add(a, uint32(ac+ad<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = ae
	goto E
y:
	J = H
	goto z
F:
	q = ah + ai*20
	goto b
B:
	if l2 != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	goto F
G:
	aw = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	goto H
}
func Fn984(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, d, j, w, k, x, l, y, n, o, p, q, z, c, A int32
	var B, C, D, E, r, s, e, f, t, F, g, G, H, I, J, K int32
	var L, u, N, O int32
	var h, P int64
	_ = N
	i = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto e
	}
	l = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 7 {
		goto f
	}
	n = 9
	o = l
	p = 6
	q = 1
g:
	m.StepsLeft = b - 1
	Fn661(m, n, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn706(m, c, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if D == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if E == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 999999999 < uint32(e) {
		goto a
	}
	f = c - 16
	h = base.I64_extend_i32_u(s)
	if 9223372035 < uint64(h) {
		goto h
	}
	if 999999999 < uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	t = 0
	F = (base.B2i32(e != t) | base.B2i32(h != 0)) & base.B2i32(r == 3)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(F)
	g = t
d:
	if g != 0 {
		goto j
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2147483648 <= uint64(P) {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if I == base.B2i32(J == 3) {
		goto c
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 16
	u = 0
	m.StepsLeft = b - 1
	N = Fn519(m, u, u, 8409810, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto c
e:
	k = 1
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = j
		o = i
		p = i
		q = 0
		goto g
	}
b:
	m.StepsLeft = b
	return
h:
	g = 10
	goto d
i:
	g = 11
	goto d
j:
	m.StepsLeft = b - 1
	Fn985(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
k:
	m.StepsLeft = b - 1
	Fn986(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1026(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, f, j, B, r, g, C, D, R, s, S, E, T, c, e, U int32
	var v, F, G, H, V, W, d, k, X, Y, w, x, I, Z, aa int32
	var y, h, z, l, n, t, J, o, K, L, A, ab, ac, ad, N, u int64
	var O, i, P, p, q int64
	var ae float64
	_ = Y
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = Q + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	B = 58
	if base.B2i32(j == B)|base.B2i32(j == 46)|base.B2i32(245 < uint32((j-B)&255)) == 0 {
		goto f
	}
	r = j
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 0
	if base.B2i32(base.B2i32(r == 46)|base.B2i32(r == 58) == C)&base.B2i32(9 < uint32((r-48)&255)) == C {
		goto h
	}
	m.StepsLeft = a - 1
	s = Fn4880(m, 1, g)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	E = g - 1
	if E != 0 {
		goto i
	}
j:
	T = m.G0
	c = T - 128
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	e = c + 16
	y = 0
	*(*int64)(unsafe.Add(b, uint32(e)+88)) = y
	U = *(*int32)(unsafe.Add(b, uint32(e)+40))
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int64)(unsafe.Add(b, uint32(e)+96)) = base.I64_extend_i32_s(U - v)
	F = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(F-v) <= y) != 0 {
		goto k
	}
	G = v + base.I32_wrap_i64(y)
l:
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = G
	H = 1
	m.StepsLeft = a - 1
	Fn1011(m, c, e, H, H)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(b, uint32(c)))
	z = *(*int64)(unsafe.Add(b, uint32(c)+8))
	W = m.G0
	d = W - 32
	m.G0 = d
	l = z & 281474976710655
	n = int64(uint64(z)>>48) & 32767
	k = base.I32_wrap_i64(n)
	if uint32(k-15361) <= 2045 {
		goto m
	}
	if base.B2i32(h|l == 0)|base.B2i32(n != 32767) == 0 {
		goto n
	}
	if 17406 < uint32(k) {
		goto o
	}
	Y = base.B2i32(n == 0)
	if n == 0 {
		goto p
	}
	w = 15361
q:
	x = w - k
	if 112 < x {
		goto r
	}
	if n == 0 {
		goto s
	}
	A = l | 281474976710656
t:
	if k != w {
		goto u
	}
	I = 0
v:
	m.StepsLeft = a - 1
	Fn6421(m, d, h, A, x)
	b = m.M
	a = m.StepsLeft
	ad = *(*int64)(unsafe.Add(b, uint32(d)+8))
	N = *(*int64)(unsafe.Add(b, uint32(d)))
	u = ad<<4 | int64(uint64(N)>>60)
	O = base.I64_extend_i32_u(I) | N&1152921504606846975
	if 576460752303423489 <= uint64(O) {
		goto w
	}
	if O != 576460752303423488 {
		i = u
		goto c
	}
	i = u&1 + u
c:
	Z = base.B2i32(4503599627370495 < uint64(i))
	if 4503599627370495 < uint64(i) {
		goto x
	}
	P = i
y:
	p = P
	q = base.I64_extend_i32_u(Z)
a:
	m.G0 = d + 32
	m.G0 = c + 128
	m.StepsLeft = a - 1
	Fn4827(m, s)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	ae = Fn6328(m, float64(10), base.F64_convert_i32_s(7-g))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_reinterpret_i64(z&int64(-9223372036854775807-1)|q<<52|p), ae))
f:
	if j == 0 {
		m.StepsLeft = a
		return -9999999
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	f = f + 1
	goto e
h:
	D = f + g
	*(*int32)(unsafe.Add(b, uint32(l0))) = D
	R = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	r = R
	g = g + 1
	goto g
b:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, s, f, E)
	goto j
k:
	G = F
	goto l
m:
	t = l<<4 | int64(uint64(h)>>60)
	J = h & 1152921504606846975
	if 576460752303423489 <= uint64(J) {
		goto z
	}
	if J != 576460752303423488 {
		o = t
		goto d
	}
	o = t&1 + t
d:
	X = base.B2i32(4503599627370495 < uint64(o))
	if 4503599627370495 < uint64(o) {
		goto A
	}
	K = o
B:
	p = K
	q = base.I64_extend_i32_u(X) + base.I64_extend_i32_u(k-15360)
	goto a
z:
	o = t + 1
	goto d
A:
	K = 0
	goto B
n:
	p = l<<4 | int64(uint64(h)>>60) | 2251799813685248
	q = 2047
	goto a
o:
	p = 0
	q = 2047
	goto a
p:
	w = 15360
	goto q
r:
	L = 0
	p = L
	q = L
	goto a
s:
	A = l
	goto t
u:
	m.StepsLeft = a - 1
	Fn6420(m, d+16, h, A, 128-x)
	b = m.M
	a = m.StepsLeft
	ab = *(*int64)(unsafe.Add(b, uint32(d)+16))
	ac = *(*int64)(unsafe.Add(b, uint32(d)+24))
	I = base.B2i32(ab|ac != 0)
	goto v
w:
	i = u + 1
	goto c
x:
	P = i ^ 4503599627370496
	goto y
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, A, c, j, k, B, e, C, D, l, n, E, f, g, F, G int32
	var o, H, I, p, q, r, s, t, u, v, J, K, d, L, h, N int32
	var w, O, x, P, Q, y int32
	var R, S, z int64
	i = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn678(m, e, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	p = e
	q = l
	r = 4
h:
	s = 9
	t = r
	u = p
	v = q
i:
	m.StepsLeft = a - 1
	Fn661(m, s, v, 0, t, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	O = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	x = Fn1090(m, f+16, O, base.I64_extend_i32_s(w), l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	Q = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if Q&64 != 0 {
		goto k
	}
	y = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto j
m:
	N = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = N
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	w = h
	goto c
e:
	K = m.G0
	d = K - 16
	m.G0 = d
	m.StepsLeft = a - 1
	L = Fn6225(m, d)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto n
	}
	S = *(*int64)(unsafe.Add(b, uint32(d)))
	z = S
o:
	m.G0 = d + 16
	h = base.I32_wrap_i64(z)
	goto d
f:
	k = 1
	m.StepsLeft = a - 1
	Fn660(m, k, 2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		s = k
		t = 0
		u = i
		v = i
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	if j == 1 {
		goto e
	}
	g = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch F - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto p
	}
	o = 2
	m.StepsLeft = a - 1
	H = Fn685(m, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	p = g
	q = o
	r = 1
	goto h
g:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	f = D
	goto b
p:
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	h = G
	goto d
n:
	m.StepsLeft = a - 1
	R = Fn6229(m, 0)
	b = m.M
	a = m.StepsLeft
	z = R
	goto o
k:
	y = 6
	goto l
}
func Fn1100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, c, y, k, z, d, A, B, l, C, D, e, E, F, n int32
	var G, H, f, I, o, p, J, K, L, g, q, h, i, r, s, t int32
	var u, N int32
	var v, w, O int64
	j = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 3 {
		goto e
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 4 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	C = Fn685(m, d, c+12, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		h = d
		i = l
		goto b
	}
g:
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto h
	}
	n = 2
	m.StepsLeft = b - 1
	G = Fn685(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		h = e
		i = n
		goto b
	}
i:
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto j
	}
	p = 3
	m.StepsLeft = b - 1
	J = Fn685(m, f, c+4, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = f
		i = p
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = L
k:
	if 4294934529 <= uint32(g-32768) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn661(m, t, s, u, u, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
e:
	k = 3
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		r = j
		s = j
		t = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	r = h
	s = i
	t = 9
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto i
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	g = o
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
l:
	v = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	w = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(uint64(v-13) < 18446744073709551604)|base.B2i32(w <= 0) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	O = Fn944(m, base.I64_extend_i32_u(g), v)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(w <= O)
p:
	if q != 0 {
		goto n
	}
	goto m
o:
	q = 0
	goto p
}
func Fn1114(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, N, s, O, P, y, z, Q, t, u, v, e, A, c, R int32
	var f, S, B, C, w, x, D, E, T, U, F, g, G, h, H, V int32
	var I, J, K, L, W, i, j, k, l, n, X, o, p, q, Y, Z int32
	var aa int32
	_ = Z
	d = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto g
	}
	if r == 0 {
		goto h
	}
	s = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	y = 1
	m.StepsLeft = a - 1
	z = Fn678(m, s, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if z != 0 {
		t = z
		goto f
	}
	i = 0
	j = 4
	k = s
	l = y
	n = 9
c:
	m.StepsLeft = a - 1
	Fn661(m, n, l, i, j, k)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Z = Fn1107(m, Y-8, p, q, 0, o, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	o = e
	p = u
	q = v
	goto a
g:
	m.StepsLeft = a - 1
	Fn660(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto c
	}
b:
	m.StepsLeft = a
	return
h:
	o = 0
	p = d
	q = d
	goto a
f:
	u = t + 16
	v = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if r != 2 {
		goto j
	}
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 8 {
		goto k
	}
	I = A
l:
	if I&255 == 1 {
		o = 0
		p = u
		q = v
		goto a
	}
	J = 0
	K = 2
	L = *(*int32)(unsafe.Add(b, _consts[84]))
	if L == J {
		goto m
	}
	W = *(*int32)(unsafe.Add(b, uint32(L)+4))
	i = W + 16
	j = 0
	k = e
	l = K
	n = 4
	goto c
i:
	P = *(*int32)(unsafe.Add(b, uint32(s)))
	t = P
	goto f
j:
	o = 0
	p = u
	q = v
	goto a
k:
	c = *(*int32)(unsafe.Add(b, _consts[84]))
	if c == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(R)+16))
	if f == c {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if S&1 != 0 {
		goto n
	}
	F = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(g == c)
	if g == c {
		h = G
		goto e
	}
	if g != 0 {
		F = g
		goto o
	}
	h = G
e:
	H = h
p:
	if H != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	I = V
	goto l
n:
	B = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if B == 0 {
		goto q
	}
	C = B + 1
	w = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = C - 1
	D = 0
	E = base.B2i32(x != D)
	if x == D {
		h = E
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(f)+288))
	U = *(*int32)(unsafe.Add(b, uint32(T+w)))
	if U != c {
		C = x
		w = w + 4
		goto r
	}
	h = E
	goto e
q:
	H = 0
	goto p
m:
	i = J
	j = 19
	k = e
	l = K
	n = 9
	goto c
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, p, E, F, G, d, H, I, i, J, j, K, q, k, L int32
	var l, f, r, s, t, u, n, v, w, x, o, y, z, N, h, g int32
	var e, O, A, P, B, Q, R, S, T, U, V, C, W, X, Y, Z int32
	var aa, ab, ac int32
	D = m.G0
	c = D - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn4664(m, l1, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H != 42 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn769(m, X, l0, Y, Z, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn769(m, ab, l0, l1+16, p, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	if d&3 == 0 {
		f = d
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I == 0 {
		goto h
	}
	i = d + 1
	if i&3 == 0 {
		f = i
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == 0 {
		h = i
		goto d
	}
	j = d + 2
	if j&3 == 0 {
		f = j
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		h = j
		goto d
	}
	q = 3
	k = d + q
	if k&q == 0 {
		f = k
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		h = k
		goto d
	}
	l = d + 4
	if l&3 != 0 {
		h = l
		goto d
	}
	f = l
c:
	r = f - 5
	s = f - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto i
	}
	x = u
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N != 0 {
		x = z
		o = o + y
		goto j
	}
	h = z
d:
	g = h - d
k:
	m.StepsLeft = b - 1
	e = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = e + 16
	if g != 0 {
		goto l
	}
m:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g+A))) = uint8(P)
	m.StepsLeft = b - 1
	B = Fn3112(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if B != 0 {
		goto n
	}
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	g = 0
	goto k
l:
	base.MemoryCopy(m, A, d, g)
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn769(m, B, l0, R, S, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1157(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, d, j, k, l, f, n, o, p, g, c, q, r, s, t int32
	var u, h, v, w, x, y, z, A int32
	var B int64
	i = m.G0
	e = 16
	d = i - e
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	if k == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	n = Fn699(m, j, f, 8535708, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	f = l0 + e
	goto d
b:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn1116(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch t - 1 {
	case 0:
		goto g
	case 1:
	case 2:
		goto h
	default:
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + A*3600
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
h:
	B = *(*int64)(unsafe.Add(a, uint32(c)+176))
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	h = Fn931(m, B, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b - 1
	Fn964(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1163(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, u, j, v, d, w, x, k, y, z, e, A, B, l int32
	var C, D, f, E, F, n, G, H, g, h, o, p, q, r, I, J int32
	var s, K, L, N, O, P int32
	i = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 3 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	y = Fn685(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = d
		h = k
		goto b
	}
f:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	l = 2
	m.StepsLeft = b - 1
	C = Fn685(m, e, c+8, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = e
		h = l
		goto b
	}
h:
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 4 {
		goto i
	}
	n = 3
	m.StepsLeft = b - 1
	G = Fn685(m, f, c+4, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	g = f
	h = n
b:
	o = g
	p = h
	q = 9
j:
	r = 0
	m.StepsLeft = b - 1
	Fn661(m, q, p, r, r, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = Fn1049(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1162(m, c+16, L, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto k
d:
	j = 3
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = i
		p = i
		q = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	goto c
}
func Fn1174(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, b, q, r, f, g, h, s, t, u, i, j, v, w, x int32
	var y, k, l, z, A, B, C, D, E, d, F, G, n, H, I, o int32
	_ = D
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 23
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(e)
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if r == 8 {
		goto c
	}
	h = e
d:
	m.StepsLeft = c - 1
	s = Fn699(m, q, h, 8519182, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	j = i - 8
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	l = k - 8
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = c - 1
	D = Fn707(m, l1, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	n = Fn1038(m, F, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-16))) = n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if I == 1 {
		goto g
	}
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d-12))) = o
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(o)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	h = l0 + f
	goto d
a:
	m.StepsLeft = c
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = c - 1
	Fn1116(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn1116(m, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 0
	goto h
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, f, d, g, h, i, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, e int32
	_, _, _ = l, u, y
	j = m.G0
	a = j - 272
	m.G0 = a
	f = a + 48
	base.MemoryFill(m, f, int32(0), int32(224))
	d = l1 + 16
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	g = *(*int32)(unsafe.Add(b, _consts[87]))
	if g != 0 {
		goto e
	}
	h = 9024116
f:
	m.StepsLeft = c - 1
	i = Fn1013(m, a+36, a+44, f, a+40, h)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = i
	if uint32(i-360000) <= 4294247296 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = q
	r = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
b:
	e = 0
c:
	m.G0 = a + 272
	m.StepsLeft = c
	return e
e:
	h = g
	goto f
a:
	m.StepsLeft = c
	return 0
j:
	m.StepsLeft = c - 1
	Fn1153(m, l0, a+48)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4827(m, B)
	b = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 1
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	m.StepsLeft = c - 1
	y = Fn4346(m, l2, 8568967, a+32)
	b = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	goto c
g:
	if l2 != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4827(m, o)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	l = Fn4346(m, l2, 8568996, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto l
h:
	s = *(*int32)(unsafe.Add(b, uint32(a)+36))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t == 0 {
		goto j
	}
	if l2 != 0 {
		goto m
	}
d:
	w = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4827(m, w)
	b = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	u = Fn4346(m, l2, 8568967, a+16)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1201(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, h, i, z, e, A, B, j, k, C, f, D, g, E int32
	var F, l, G, H, n, o, p, q, r, s, t, I, u, J, v, K int32
	var L, w, x, N, O, P, Q, R, S int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn678(m, e, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto d
	}
	n = e
	o = j
	p = 4
g:
	q = 9
	r = p
	s = n
	t = o
h:
	m.StepsLeft = b - 1
	Fn661(m, q, t, 0, r, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, _consts[88]))
	if u != 0 {
		goto i
	}
	v = J
j:
	m.StepsLeft = b - 1
	K = Fn707(m, l1, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(w-24))) = 0
	x = w - 32
	N = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	O = Fn1202(m, x, N, f+16, D, c+12)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1203(m, x, Q, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		q = i
		r = 0
		s = d
		t = d
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == 1 {
		goto c
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto k
	}
	l = 2
	m.StepsLeft = b - 1
	G = Fn685(m, g, c+8, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	n = g
	o = l
	p = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = B
	goto d
k:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto c
i:
	v = u
	goto j
}
func Fn1283(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, g, q, r, i, s, j, t, u, d, e, v, k, w, x int32
	var y, z, f, A, l, B, C, D, E, F, n, o, G, H int32
	var p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == h {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&1 != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	base.MemoryFill(m, c, int32(0), int32(44))
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn697(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4827(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn4270(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1329(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, r, e, s, f, t, g, u, h, v int32
	var c, w, x, i, y, j, z, A int32
	_ = z
	k = m.G0
	d = k - 16384
	m.G0 = d
	m.StepsLeft = b - 1
	Fn72(m, 11203368)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	if n != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if o == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if p&1 != 0 {
		goto b
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q = Fn1325(m, d, 16384)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 16384 {
		goto g
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, _consts[94]))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	if h != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, _consts[97]))
	if c != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if j != 0 {
		goto r
	}
c:
	m.G0 = d + 16384
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	goto k
l:
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	goto o
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto q
r:
	m.StepsLeft = b - 1
	z = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, u, ah, p, bd, v, be, w, bf, ai, x, bg, G, j, aj, ak int32
	var al, am, H, an, ao, ap, I, aq, ar, bh, q, k, as, d, J, r int32
	var f, at, bi, bj, bk, bl, bm, bn, bo, bp, h, au, l, bq, av, K int32
	var br, aw, L, bs, ax, N, bt, ay, O, bu, az, P, bv, aA, aB, bw int32
	var Q, aC, bx, aD, aE, y, by, R, bz, bA, S, aF, bB, aG, c, bC int32
	var aH, z, A, aI, bD, bE, B, bF, C, bG, aJ, D, bH, T, n, aK int32
	var aL, aM, aN, U, aO, aP, aQ, V, aR, aS, bI, s, E, aT, e, W int32
	var t, g, aU, bJ, bK, bL, bM, bN, bO, bP, bQ, i, aV, o, bR, aW int32
	var X, bS, aX, Y, bT, aY, Z, bU, aZ, aa, bV, a0, ab, bW, a1, a2 int32
	var bX, ac, a3, bY, a4, a5, F, bZ, ad, b0, b1, ae, a6, a7, b2, b3 int32
	var b4, a8, a9, b5, b6, b7, b8, b9, ba, ca, cb, af, bb, cc, ag int32
	bc = m.G0
	u = bc - 16
	m.G0 = u
	ah = *(*int32)(unsafe.Add(a, _consts[99]))
	if ah != 0 {
		goto z
	}
	p = 11203712
A:
	if l0&3 == 0 {
		j = l0
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd == 0 {
		goto B
	}
	v = l0 + 1
	if v&3 == 0 {
		j = v
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if be == 0 {
		q = v
		goto c
	}
	w = l0 + 2
	if w&3 == 0 {
		j = w
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bf == 0 {
		q = w
		goto c
	}
	ai = 3
	x = l0 + ai
	if x&ai == 0 {
		j = x
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg == 0 {
		q = x
		goto c
	}
	G = l0 + 4
	if G&3 != 0 {
		q = G
		goto c
	}
	j = G
b:
	aj = j - 5
	ak = j - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 4
	am = aj + al
	H = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = H
		goto C
	}
	ap = am
	I = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	ar = ap + aq
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bh != 0 {
		ap = ar
		I = I + aq
		goto D
	}
	q = ar
c:
	k = q - l0
E:
	as = 0
	d = 5381
	J = as
	r = as
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + J
	at = k + r
	if 8 <= uint32(at) {
		goto G
	}
	l = l0 - r
	switch at - 1 {
	case 0:
		goto H
	case 1:
		az = d
		P = l
		goto j
	case 2:
		goto I
	case 3:
		ax = d
		N = l
		goto k
	case 4:
		goto J
	case 5:
		av = d
		K = l
		goto l
	case 6:
		goto K
	default:
		Q = d
	}
L:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aD = aC + (bx|Q)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == -1 {
		goto N
	}
	y = aE + aC
	by = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if by != Q|-2147483648 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bz != k {
		goto f
	}
	m.StepsLeft = b - 1
	bA = Fn6380(m, R+16, l0, k)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		S = y
		goto m
	}
f:
	aD = y + 12
	goto M
g:
	m.G0 = u + 16
	m.StepsLeft = b
	return ag
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = l0
	bb = 0
	m.StepsLeft = b - 1
	Fn6150(m, bb, 2, af, u)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ag = bb
	goto g
n:
	af = 8574917
	goto h
O:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if z != 0 {
		ag = z
		goto g
	}
	if aI == 0 {
		af = aF
		goto h
	}
	goto n
z:
	p = ah
	goto A
B:
	k = 0
	goto E
P:
	if S == 0 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.StepsLeft = b - 1
	ba = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if ba == 0 {
		goto n
	}
	ag = ba
	goto g
G:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = 33
	au = 8
	d = bi + (bj+(bk+(bl+(bm+(bn+(bo+(bp+d*h)*h)*h)*h)*h)*h)*h)*h
	J = J + au
	r = r - au
	goto F
o:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	Q = bw + aA*33
	goto L
j:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aA = bv + az*33
	aB = P + 1
	goto o
p:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	az = bu + ay*33
	P = O + 1
	goto j
k:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ay = bt + ax*33
	O = N + 1
	goto p
q:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ax = bs + aw*33
	N = L + 1
	goto k
l:
	br = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aw = br + av*33
	L = K + 1
	goto q
K:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	av = bq + d*33
	K = l0 - r + 1
	goto l
H:
	aA = d
	aB = l
	goto o
I:
	ay = d
	O = l
	goto p
J:
	aw = d
	L = l
	goto q
m:
	goto P
N:
	S = 0
	goto m
Q:
	aF = 8574956
	m.StepsLeft = b - 1
	bB = Fn6393(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn6381(m, l0, 46, bB+1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		af = aF
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn4876(m, 1, k, 3)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aH = k + 1
	if aH != 0 {
		goto R
	}
S:
	z = 0
	A = c + (aG - l0)
	aI = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(A == 0)|z != 0 {
		goto O
	}
	bD = 42
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(bD)
	if c&3 == 0 {
		n = c
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bE == 0 {
		goto U
	}
	B = c + 1
	if B&3 == 0 {
		n = B
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bF == 0 {
		s = B
		goto e
	}
	C = c + 2
	if C&3 == 0 {
		n = C
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bG == 0 {
		s = C
		goto e
	}
	aJ = 3
	D = c + aJ
	if D&aJ == 0 {
		n = D
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bH == 0 {
		s = D
		goto e
	}
	T = c + 4
	if T&3 != 0 {
		s = T
		goto e
	}
	n = T
d:
	aK = n - 5
	aL = n - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	U = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = U
		goto V
	}
	aQ = aN
	V = U
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI != 0 {
		aQ = aS
		V = V + aR
		goto W
	}
	s = aS
e:
	E = s - c
X:
	aT = 0
	e = 5381
	W = aT
	t = aT
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + W
	aU = E + t
	if 8 <= uint32(aU) {
		goto Z
	}
	o = c - t
	switch aU - 1 {
	case 0:
		goto aa
	case 1:
		a0 = e
		ab = o
		goto r
	case 2:
		goto ab
	case 3:
		aY = e
		Z = o
		goto s
	case 4:
		goto ac
	case 5:
		aW = e
		X = o
		goto t
	case 6:
		goto ad
	default:
		ac = e
	}
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a4 = a3 + (bY|ac)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == -1 {
		goto ag
	}
	F = a5 + a3
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bZ != ac|-2147483648 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ad == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if b0 != E {
		goto i
	}
	m.StepsLeft = b - 1
	b1 = Fn6380(m, ad+16, c, E)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		ae = F
		goto u
	}
i:
	a4 = F + 12
	goto af
a:
	m.StepsLeft = b
	return 0
R:
	base.MemoryCopy(m, c, l0, aH)
	goto S
v:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(b5)
	m.StepsLeft = b - 1
	b6 = Fn6393(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b7 = Fn6381(m, c, 46, b6+1)
	a = m.M
	b = m.StepsLeft
	z = a9
	A = b7
	aI = a8
	goto T
U:
	E = 0
	goto X
ah:
	if ae == 0 {
		goto ai
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a8 = a7
	a9 = b3
	goto v
Z:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	i = 33
	aV = 8
	e = bJ + (bK+(bL+(bM+(bN+(bO+(bP+(bQ+e*i)*i)*i)*i)*i)*i)*i)*i
	W = W + aV
	t = t - aV
	goto Y
w:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	ac = bX + a1*33
	goto ae
r:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a1 = bW + a0*33
	a2 = ab + 1
	goto w
x:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	a0 = bV + aZ*33
	ab = aa + 1
	goto r
s:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aZ = bU + aY*33
	aa = Z + 1
	goto x
y:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aY = bT + aX*33
	Z = Y + 1
	goto s
t:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aX = bS + aW*33
	Y = X + 1
	goto y
ad:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aW = bR + e*33
	X = c - t + 1
	goto t
aa:
	a1 = e
	a2 = o
	goto w
ab:
	aZ = e
	aa = o
	goto x
ac:
	aX = e
	Y = o
	goto y
u:
	goto ah
ag:
	ae = 0
	goto u
ai:
	a6 = 0
	a8 = a6
	a9 = a6
	goto v
}
func Fn1354(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, F, G, d, H, i, I, j, J, p, k, K, l, e int32
	var q, r, s, t, n, u, v, w, o, x, y, L, f, z, g, N int32
	var A, O, h, P, Q, R, S, T, U, V, W, X, B, Y, Z, aa int32
	var ab, ac, ad, C, ae, af, ag int32
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if E == 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(b, _consts[100]))
	if G == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1356(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = V
	m.StepsLeft = a - 1
	Fn1357(m, 1, c - -64)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1358(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if B != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1356(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aa
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8454235
	m.StepsLeft = a - 1
	Fn1359(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1358(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1412(m, l0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(b, _consts[100]))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = C
	m.StepsLeft = a - 1
	Fn1355(m, 8583500, c+16)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if F == 0 {
		goto j
	}
	goto f
g:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d&3 == 0 {
		e = d
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H == 0 {
		goto l
	}
	i = d + 1
	if i&3 == 0 {
		e = i
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		f = i
		goto d
	}
	j = d + 2
	if j&3 == 0 {
		e = j
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		f = j
		goto d
	}
	p = 3
	k = d + p
	if k&p == 0 {
		e = k
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K == 0 {
		f = k
		goto d
	}
	l = d + 4
	if l&3 != 0 {
		f = l
		goto d
	}
	e = l
c:
	q = e - 5
	r = e - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	n = r + s
	u = *(*int32)(unsafe.Add(b, uint32(n)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = n
		goto m
	}
	w = t
	o = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		w = y
		o = o + x
		goto n
	}
	f = y
d:
	z = f - d
o:
	m.StepsLeft = a - 1
	g = Fn826(m, d, z)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = g + 16
	O = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = A
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(A+O) {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = R
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = g
	m.StepsLeft = a - 1
	Fn1355(m, 8591462, c+48)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
l:
	z = 0
	goto o
a:
	m.StepsLeft = a
	return
q:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(Q)
	h = h + 1
	goto p
i:
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	m.StepsLeft = a - 1
	Fn1355(m, 8584828, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1360(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, e, H, I, q, r, s, t, J, K, L, N, d, O, j int32
	var P, k, Q, u, l, R, n, f, v, w, x, y, o, z, A, B int32
	var p, C, D, S, h, g, i, T, E, U, F int32
	G = m.G0
	b = G - 416
	m.G0 = b
	e = b + 26
	H = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(e)+65)) = q
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = r
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(e)+130)) = s
	t = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	*(*uint16)(unsafe.Add(a, uint32(e)+134)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(e)+195)) = s
	*(*uint16)(unsafe.Add(a, uint32(e)+199)) = uint16(t)
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(e)+263)) = J
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+325)) = q
	switch l0 - 109 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 5:
		goto g
	case 6:
		d = b + 26
		goto a
	case 9:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 286
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 221
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 91
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 26
	m.StepsLeft = c - 1
	L = Fn4348(m, 0, 8430060, b)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	F = L
i:
	m.G0 = b + 416
	m.StepsLeft = c
	return F
a:
	if d&3 == 0 {
		f = d
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O == 0 {
		goto j
	}
	j = d + 1
	if j&3 == 0 {
		f = j
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
		h = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		f = k
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Q == 0 {
		h = k
		goto c
	}
	u = 3
	l = d + u
	if l&u == 0 {
		f = l
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R == 0 {
		h = l
		goto c
	}
	n = d + 4
	if n&3 != 0 {
		h = n
		goto c
	}
	f = n
b:
	v = f - 5
	w = f - 4
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto k
	}
	B = y
	p = o
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = 1
	D = B + C
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S != 0 {
		B = D
		p = p + C
		goto l
	}
	h = D
c:
	g = h - d
m:
	m.StepsLeft = c - 1
	i = Fn4873(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if g != 0 {
		goto n
	}
o:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(U)
	F = i
	goto i
g:
	d = b + 156
	goto a
e:
	d = b + 286
	goto a
h:
	d = b + 221
	goto a
f:
	d = b + 91
	goto a
d:
	m.StepsLeft = c
	return 0
j:
	g = 0
	goto m
n:
	base.MemoryCopy(m, E, d, g)
	goto o
}
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, e, o, p, q, f, r, g, h, s, t, i, c int32
	var u, d, v int32
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	if j != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	Fn6405(m, r)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto c
	}
	if base.B2i32(l5 == 2)|base.B2i32(l5 == 8)|base.B2i32(l5 == 64) != 0 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn6150(m, h, 8192, 8505623, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = t
f:
	m.StepsLeft = b - 1
	c = Fn4825(m, i+1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto g
	}
h:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(v)
a:
	m.StepsLeft = b
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if k != 0 {
		goto i
	}
j:
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto a
	}
	if base.B2i32(l5 == 2)|base.B2i32(l5 == 8)|base.B2i32(l5 == 64) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[111])) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 != 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	f = 262
n:
	*(*int32)(unsafe.Add(a, _consts[109])) = f
	goto a
i:
	m.StepsLeft = b - 1
	Fn4547(m, 11208064)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[109])) = 0
		goto j
	}
b:
	m.StepsLeft = b
	return 0
k:
	e = 0
	m.StepsLeft = b - 1
	Fn6150(m, e, 8192, 8505623, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto l
m:
	f = 6
	goto n
c:
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
	goto a
e:
	i = g
	goto f
g:
	base.MemoryCopy(m, c, l1+16, d)
	goto h
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var x, V, y, W, z, o, X, A, Y, B, C, D, E, Z, i, F int32
	var p, f int32
	var aa, q, j, k, a, G, l, n, H, c, r, I, g, J, K, L float64
	var h, N, O, s, P, Q, R, S, t, b, ab, T, U, u float64
	var v, w int64
	x = 1
	V = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if V != x {
		goto h
	}
	o = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if X == 5 {
		goto i
	}
	A = 1
	m.StepsLeft = d - 1
	q = Fn688(m, o, A)
	e = m.M
	d = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if base.F64_eq(q, q) != 0 {
		j = q
		goto c
	}
	B = A
	C = o
	D = 9
	E = 20
j:
	m.StepsLeft = d - 1
	Fn661(m, D, B, 0, E, C)
	e = m.M
	d = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	m.StepsLeft = d
	return
c:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	k = base.F64_copysign(float64(0.5), j)
	a = base.F64_abs(j)
	v = base.I64_reinterpret_f64(a)
	if uint64(v) <= 4649454526309335039 {
		goto k
	}
	m.StepsLeft = d - 1
	ab = Fn6318(m, base.F64_add(a, float64(-1416.0996898839683)))
	e = m.M
	d = m.StepsLeft
	T = float64(2.247116418577895e+307)
	U = base.F64_mul(base.F64_add(k, k), base.F64_mul(base.F64_mul(ab, T), T))
l:
	u = U
d:
	*(*float64)(unsafe.Add(e, uint32(l1))) = u
	m.StepsLeft = d
	return
h:
	y = 1
	m.StepsLeft = d - 1
	Fn660(m, y, y)
	e = m.M
	d = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		z = 0
		B = z
		C = 0
		D = x
		E = z
		goto j
	}
b:
	m.StepsLeft = d
	return
i:
	aa = *(*float64)(unsafe.Add(e, uint32(o)))
	j = aa
	goto c
k:
	w = base.I64_reinterpret_f64(a)
	i = base.I32_wrap_i64(int64(uint64(w)>>32)) & 2147483647
	if 1078159482 <= uint32(i) {
		goto m
	}
	if uint32(i) < 1071001155 {
		goto n
	}
	if 1072734897 < uint32(i) {
		goto e
	}
	if 0 <= w {
		goto o
	}
	p = -1
	l = float64(-1.9082149292705877e-10)
	n = base.F64_add(a, float64(0.6931471803691238))
f:
	H = base.F64_sub(n, l)
	c = H
	f = p
	r = base.F64_sub(base.F64_sub(n, H), l)
p:
	I = base.F64_mul(c, float64(0.5))
	g = base.F64_mul(c, I)
	J = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	K = base.F64_sub(float64(3), base.F64_mul(J, I))
	L = base.F64_mul(g, base.F64_div(base.F64_sub(J, K), base.F64_sub(float64(6), base.F64_mul(c, K))))
	if f == 0 {
		goto q
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(L, r)), r), g)
	switch f + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	O = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto t
	}
	Q = float64(1)
	R = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto u
	}
	S = base.F64_add(base.F64_sub(c, base.F64_add(h, R)), Q)
v:
	t = base.F64_mul(S, O)
g:
	b = t
a:
	if uint64(v) <= 4607182418800017407 {
		goto w
	}
	u = base.F64_mul(k, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
	goto d
n:
	if uint32(i) < 1016070144 {
		t = a
		goto g
	}
	c = a
	f = 0
	r = float64(0)
	goto p
e:
	F = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	G = base.F64_convert_i32_s(F)
	p = F
	l = base.F64_mul(G, float64(1.9082149292705877e-10))
	n = base.F64_add(a, base.F64_mul(G, float64(-0.6931471803691238)))
	goto f
m:
	if base.F64_ne(a, a) != 0 {
		t = a
		goto g
	}
	if w < 0 {
		goto x
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
x:
	b = float64(-1)
	goto a
o:
	p = 1
	l = float64(1.9082149292705877e-10)
	n = base.F64_add(a, float64(-0.6931471803691238))
	goto f
q:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, L), g))
	goto a
s:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto y
	}
	N = base.F64_sub(c, h)
	b = base.F64_add(base.F64_add(N, N), float64(1))
	goto a
r:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, h), float64(0.5)), float64(-0.5))
	goto a
y:
	b = base.F64_mul(base.F64_sub(h, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
t:
	s = base.F64_add(base.F64_sub(c, h), float64(1))
	if f == 1024 {
		goto z
	}
	P = base.F64_mul(s, O)
A:
	b = base.F64_add(P, float64(-1))
	goto a
z:
	P = base.F64_mul(base.F64_add(s, s), float64(8.98846567431158e+307))
	goto A
u:
	S = base.F64_add(base.F64_sub(Q, R), base.F64_sub(c, h))
	goto v
w:
	if uint64(v) < 4490088828488384512 {
		U = j
		goto l
	}
	u = base.F64_mul(k, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
	goto d
}
func Fn1441(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, ar, G, as, H, r, at, I, au, J, K, L, N, av, n, O int32
	var s, f, j, P, Q int32
	var aw, t, R, b, S, o, p, T, d, u, U, g, V, W, X, i float64
	var Y, Z, v, aa, ab, ac, ad, w, e, ae, af, ax, ay, az, ag, ah float64
	var ai, aA, aB, k, x, aC, aD, aE, aF, aG, y, aj, z, ak, l, al float64
	var am, an, ao, ap, h, aH, aq, q float64
	var A, B, C, D, aI, E int64
	F = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != F {
		goto j
	}
	r = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 5 {
		goto k
	}
	I = 1
	m.StepsLeft = c - 1
	t = Fn688(m, r, I)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if base.F64_eq(t, t) != 0 {
		R = t
		goto e
	}
	J = I
	K = r
	L = 9
	N = 20
l:
	m.StepsLeft = c - 1
	Fn661(m, L, J, 0, N, K)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(R)
	A = base.I64_reinterpret_f64(b)
	if uint64(A) <= 4604418530035630079 {
		goto m
	}
	if uint64(A) <= 4649454526309335039 {
		goto n
	}
	m.StepsLeft = c - 1
	aH = Fn6318(m, base.F64_add(b, float64(-1416.0996898839683)))
	a = m.M
	c = m.StepsLeft
	aq = float64(2.247116418577895e+307)
	q = base.F64_mul(base.F64_mul(aH, aq), aq)
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = c
	return
j:
	G = 1
	m.StepsLeft = c - 1
	Fn660(m, G, G)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		H = 0
		J = H
		K = 0
		L = F
		N = H
		goto l
	}
d:
	m.StepsLeft = c
	return
k:
	aw = *(*float64)(unsafe.Add(a, uint32(r)))
	R = aw
	goto e
m:
	if uint64(A) < 4490088828488384512 {
		q = float64(1)
		goto c
	}
	B = base.I64_reinterpret_f64(b)
	n = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1078159482 <= uint32(n) {
		goto o
	}
	if uint32(n) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(n) {
		goto f
	}
	if 0 <= B {
		goto q
	}
	s = -1
	o = float64(-1.9082149292705877e-10)
	p = base.F64_add(b, float64(0.6931471803691238))
g:
	T = base.F64_sub(p, o)
	d = T
	f = s
	u = base.F64_sub(base.F64_sub(p, T), o)
r:
	U = base.F64_mul(d, float64(0.5))
	g = base.F64_mul(d, U)
	V = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	W = base.F64_sub(float64(3), base.F64_mul(V, U))
	X = base.F64_mul(g, base.F64_div(base.F64_sub(V, W), base.F64_sub(float64(6), base.F64_mul(d, W))))
	if f == 0 {
		goto s
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(X, u)), u), g)
	switch f + 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	Z = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto v
	}
	ab = float64(1)
	ac = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto w
	}
	ad = base.F64_add(base.F64_sub(d, base.F64_add(i, ac)), ab)
x:
	w = base.F64_mul(ad, Z)
h:
	e = w
a:
	ae = float64(1)
	af = base.F64_add(e, ae)
	q = base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(af, af)), ae)
	goto c
p:
	if uint32(n) < 1016070144 {
		w = b
		goto h
	}
	d = b
	f = 0
	u = float64(0)
	goto r
f:
	O = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	S = base.F64_convert_i32_s(O)
	s = O
	o = base.F64_mul(S, float64(1.9082149292705877e-10))
	p = base.F64_add(b, base.F64_mul(S, float64(-0.6931471803691238)))
	goto g
o:
	if base.F64_ne(b, b) != 0 {
		w = b
		goto h
	}
	if B < 0 {
		goto y
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto f
	}
	e = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
y:
	e = float64(-1)
	goto a
q:
	s = 1
	o = float64(1.9082149292705877e-10)
	p = base.F64_add(b, float64(-0.6931471803691238))
	goto g
s:
	e = base.F64_sub(d, base.F64_sub(base.F64_mul(d, X), g))
	goto a
u:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto z
	}
	Y = base.F64_sub(d, i)
	e = base.F64_add(base.F64_add(Y, Y), float64(1))
	goto a
t:
	e = base.F64_add(base.F64_mul(base.F64_sub(d, i), float64(0.5)), float64(-0.5))
	goto a
z:
	e = base.F64_mul(base.F64_sub(i, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
v:
	v = base.F64_add(base.F64_sub(d, i), float64(1))
	if f == 1024 {
		goto A
	}
	aa = base.F64_mul(v, Z)
B:
	e = base.F64_add(aa, float64(-1))
	goto a
A:
	aa = base.F64_mul(base.F64_add(v, v), float64(8.98846567431158e+307))
	goto B
w:
	ad = base.F64_add(base.F64_sub(ab, ac), base.F64_sub(d, i))
	goto x
n:
	C = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(C)>>52)) & 2047
	if uint32(j-969) < 63 {
		goto C
	}
	if uint32(j) < 969 {
		goto D
	}
	if uint32(j) < 1033 {
		P = 0
		goto i
	}
	if C == -4503599627370496 {
		goto E
	}
	if j == 2047 {
		goto F
	}
	if C < 0 {
		goto G
	}
	m.StepsLeft = c - 1
	ay = Fn6317(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ay
b:
	q = base.F64_mul(base.F64_add(h, base.F64_div(float64(1), h)), float64(0.5))
	goto c
i:
	az = *(*float64)(unsafe.Add(a, _consts[112]))
	ag = *(*float64)(unsafe.Add(a, _consts[113]))
	ah = base.F64_add(base.F64_mul(b, az), ag)
	ai = base.F64_sub(ah, ag)
	aA = *(*float64)(unsafe.Add(a, _consts[114]))
	aB = *(*float64)(unsafe.Add(a, _consts[115]))
	k = base.F64_add(base.F64_mul(ai, aA), base.F64_add(base.F64_mul(ai, aB), b))
	x = base.F64_mul(k, k)
	aC = *(*float64)(unsafe.Add(a, _consts[116]))
	aD = *(*float64)(unsafe.Add(a, _consts[117]))
	aE = *(*float64)(unsafe.Add(a, _consts[118]))
	aF = *(*float64)(unsafe.Add(a, _consts[119]))
	D = base.I64_reinterpret_f64(ah)
	Q = base.I32_wrap_i64(D) << 4 & 2032
	aG = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	y = base.F64_add(base.F64_mul(base.F64_mul(x, x), base.F64_add(base.F64_mul(k, aC), aD)), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(aG, k)))
	aI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	E = aI + D<<45
	if P == 0 {
		goto H
	}
	ap = base.F64_reinterpret_i64(E)
	h = base.F64_add(base.F64_mul(ap, y), ap)
	goto b
C:
	P = j
	goto i
D:
	h = float64(1)
	goto b
E:
	h = float64(0)
	goto b
F:
	h = base.F64_add(b, float64(1))
	goto b
G:
	m.StepsLeft = c - 1
	ax = Fn6316(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ax
	goto b
H:
	if D&2147483648 == 0 {
		goto I
	}
	z = base.F64_reinterpret_i64(E + 4602678819172646912)
	ak = base.F64_mul(z, y)
	l = base.F64_add(ak, z)
	if base.F64_lt(l, float64(1)) != 0 {
		goto J
	}
	an = l
K:
	ao = base.F64_mul(an, float64(2.2250738585072014e-308))
L:
	h = ao
	goto b
I:
	aj = base.F64_reinterpret_i64(E - 4544132024016830464)
	ao = base.F64_mul(base.F64_add(base.F64_mul(aj, y), aj), float64(5.486124068793689e+303))
	goto L
J:
	al = float64(1)
	am = base.F64_add(l, al)
	an = base.F64_add(base.F64_add(am, base.F64_add(base.F64_add(ak, base.F64_sub(z, l)), base.F64_add(l, base.F64_sub(al, am)))), float64(-1))
	goto K
}
func Fn1443(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var s, Q, t, R, u, n, S, v, T, w, x, y, z, U, o, j int32
	var V, p, d, e, W, A, X, B, C, b, D, E, k, F, G, H float64
	var f, I, J, q, K, r, g, L, l, h, N float64
	var O, i, P int64
	s = 1
	Q = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if Q != s {
		goto h
	}
	n = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if S == 5 {
		goto i
	}
	v = 1
	m.StepsLeft = a - 1
	p = Fn688(m, n, v)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if base.F64_eq(p, p) != 0 {
		d = p
		goto d
	}
	w = v
	x = n
	y = 9
	z = 20
j:
	m.StepsLeft = a - 1
	Fn661(m, y, w, 0, z, x)
	c = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	e = base.F64_abs(d)
	O = base.I64_reinterpret_f64(d)
	o = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if 1049 <= uint32(o) {
		goto k
	}
	if 1024 <= uint32(o) {
		goto l
	}
	if uint32(o) < 997 {
		h = e
		goto a
	}
	B = base.F64_mul(d, d)
	C = float64(1)
	b = base.F64_add(e, base.F64_div(B, base.F64_add(base.F64_sqrt(base.F64_add(B, C)), C)))
	D = float64(0)
	i = base.I64_reinterpret_f64(b)
	if i <= 4601133429810003967 {
		goto m
	}
	if uint64(i) <= 9218868437227405311 {
		goto e
	}
	l = b
b:
	h = l
a:
	if O < 0 {
		goto n
	}
	N = h
o:
	*(*float64)(unsafe.Add(c, uint32(l1))) = N
	m.StepsLeft = a
	return
h:
	t = 1
	m.StepsLeft = a - 1
	Fn660(m, t, t)
	c = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		u = 0
		w = u
		x = 0
		y = s
		z = u
		goto j
	}
c:
	m.StepsLeft = a
	return
i:
	V = *(*float64)(unsafe.Add(c, uint32(n)))
	d = V
	goto d
k:
	m.StepsLeft = a - 1
	W = Fn6324(m, e)
	c = m.M
	a = m.StepsLeft
	h = base.F64_add(W, float64(0.6931471805599453))
	goto a
l:
	A = float64(1)
	m.StepsLeft = a - 1
	X = Fn6324(m, base.F64_add(base.F64_add(e, e), base.F64_div(A, base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), A))))))
	c = m.M
	a = m.StepsLeft
	h = X
	goto a
f:
	l = L
	goto b
g:
	q = base.F64_div(f, base.F64_add(f, float64(2)))
	K = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	r = base.F64_mul(q, q)
	g = base.F64_mul(r, r)
	L = base.F64_add(base.F64_mul(I, float64(0.6931471803691238)), base.F64_add(f, base.F64_sub(base.F64_add(base.F64_mul(q, base.F64_add(K, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(r, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), J), K)))
	goto f
e:
	E = float64(1)
	k = base.F64_add(b, E)
	P = base.I64_reinterpret_f64(k)
	j = base.I32_wrap_i64(int64(uint64(P)>>32)) + 614242
	if 1074790399 < uint32(j) {
		goto p
	}
	F = base.F64_sub(b, base.F64_add(k, float64(-1)))
q:
	if uint32(j) <= 1129316351 {
		goto r
	}
	G = float64(0)
s:
	H = base.F64_convert_i32_s(int32(uint32(j)>>20) - 1023)
	f = base.F64_add(base.F64_reinterpret_i64(P&4294967295|base.I64_extend_i32_u(j&1048575+1072079006)<<32), float64(-1))
	I = H
	J = base.F64_add(base.F64_mul(H, float64(1.9082149292705877e-10)), G)
	goto g
m:
	if 13830554455654793216 <= uint64(i) {
		goto t
	}
	if uint32(base.I32_wrap_i64(int64(uint64(i)>>31))) < 2034237440 {
		goto u
	}
	if 13822319959671308288 <= uint64(i) {
		goto e
	}
	f = b
	I = D
	J = D
	goto g
t:
	if base.F64_eq(b, float64(-1)) != 0 {
		L = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	l = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
u:
	l = b
	goto b
p:
	F = base.F64_add(base.F64_sub(b, k), E)
	goto q
r:
	G = base.F64_div(F, k)
	goto s
n:
	N = base.F64_neg(h)
	goto o
}
func Fn1474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, w, h, x, e, y, z, i, A, B, f, C, j, k int32
	var D, E, l, n, o, p, q, r, F, G, d, H, s, I, J, t int32
	var K, u, L, N, O int32
	_, _ = I, L
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	A = Fn685(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = e
		n = i
		goto f
	}
g:
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	D = Fn685(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	l = f
	n = k
f:
	o = l
	p = n
	q = 9
j:
	r = 0
	m.StepsLeft = b - 1
	Fn661(m, q, p, r, r, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if d == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(d != -1)|base.B2i32(t != -2147483648) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = base.I32_div_s(t, d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
	goto c
d:
	h = 2
	m.StepsLeft = b - 1
	Fn660(m, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = g
		p = g
		q = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = j
	goto c
k:
	H = *(*int32)(unsafe.Add(a, _consts[122]))
	s = 0
	m.StepsLeft = b - 1
	I = Fn519(m, H, s, 8446412, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, _consts[123]))
	u = 0
	m.StepsLeft = b - 1
	L = Fn519(m, K, u, 8440938, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, g, p, q, h, i, j, r, k, s, l, t, u, v int32
	var n, w, o, x, y, d int32
	base.MemoryFill(m, l2, int32(0), int32(256))
	f = l0 + l1
	b = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(f) {
		goto g
	}
	m.StepsLeft = a
	return
a:
	b = d + 1
	goto f
d:
	d = g
	goto a
g:
	e = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	g = b + 3
	if uint32(f) <= uint32(g) {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if p != 46 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(b)+2)))
	if q != 46 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if uint32(h) < uint32(e) {
		goto b
	}
	i = (h-e)&255 + 1
	if i == 0 {
		goto d
	}
	base.MemoryFill(m, l2+e, int32(1), i)
	goto d
b:
	j = b + 1
	if base.B2i32(e != 46)|base.B2i32(uint32(f) <= uint32(j)) != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if r != 46 {
		goto e
	}
	if uint32(b) <= uint32(l0) {
		goto h
	}
	if uint32(f) <= uint32(b+2) {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(b-1))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(b)+2)))
	if uint32(v) < uint32(u) {
		goto j
	}
	o = 0
	m.StepsLeft = a - 1
	Fn6150(m, o, 2, 8490977, o)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	d = b
	goto a
e:
	y = 1
	*(*uint8)(unsafe.Add(c, uint32(l2+e))) = uint8(y)
	d = b
	goto a
h:
	k = 0
	m.StepsLeft = a - 1
	Fn6150(m, k, 2, 8574167, k)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = b
		goto a
	}
c:
	m.StepsLeft = a
	return
i:
	l = 0
	m.StepsLeft = a - 1
	Fn6150(m, l, 2, 8574113, l)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	d = b
	goto a
j:
	n = 0
	m.StepsLeft = a - 1
	Fn6150(m, n, 2, 8470320, n)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	d = b
	goto a
}
func Fn1543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, c, q, r, H, d, I, J, s, t, K, u, L, f, g int32
	var v, w, x, h, i, j, k, N, y, l, n, z, O, o, P, A int32
	var B, C, Q, p, D, R, S, T, E, F, U int32
	e = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch I - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn678(m, d, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t == 0 {
		goto k
	}
	u = t
l:
	f = u
	g = 0
m:
	if q == 1 {
		goto b
	}
	v = l0 - -64
	w = 7
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == w {
		goto n
	}
	if x == 1 {
		goto b
	}
	h = 9
	i = v
	j = w
	k = 2
d:
	m.StepsLeft = b - 1
	Fn661(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn1542(m, F, E, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
o:
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	E = g
	F = T
	goto e
p:
	if f != 0 {
		E = y
		F = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8455687, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
b:
	if g != 0 {
		goto o
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if n == l {
		p = l
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O == 1 {
		C = z
		goto g
	}
	m.StepsLeft = b - 1
	o = Fn3091(m, n)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch P - 1 {
	case 0:
		C = o
		goto g
	case 1:
		goto q
	default:
		p = l
	}
f:
	D = p
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4373(m, 8457256, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
n:
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != 0 {
		goto p
	}
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = r
		i = e
		j = 0
		k = e
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e
	g = L
	goto m
k:
	h = 9
	i = d
	j = 26
	k = s
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	u = J
	goto l
g:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	p = Q + 16
	goto f
q:
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A != 0 {
		goto s
	}
	B = 8455274
t:
	D = B
	goto r
s:
	B = A + 16
	goto t
}
func Fn1556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, i, C, n, D, E, F, s, G, t, H, I, j, f, g int32
	var e, J, d, o, p, q, r, u, v, K, k, w, L, l, x, N int32
	var O, P, y, z, Q, R, h, A, S int32
	B = m.G0
	c = B - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		j = l1
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if n&65280 != 0 {
		goto d
	}
	s = n
e:
	if s&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn691(m, c, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		j = c
		f = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = c
g:
	m.StepsLeft = b - 1
	Fn4547(m, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	e = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	d = e + 16
	if g != 0 {
		goto i
	}
j:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == o {
		goto k
	}
	q = d + p
	r = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = r + (q - 1)
	if uint32(u) < uint32(d) {
		goto m
	}
	v = r - 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K == 47 {
		r = v
		goto l
	}
	k = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = k + q
	if uint32(d) <= uint32(w) {
		goto o
	}
	O = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	if j != c {
		goto h
	}
	A = j
	goto g
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = F
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = c
	f = G
	goto c
a:
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, d, f+16, g)
	goto j
k:
	h = 0
	goto b
m:
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(R)
	h = 1
	goto b
p:
	y = p + l
	z = 1
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+y+z))) = uint8(Q)
	h = y + z
	goto b
q:
	P = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	h = 1
	goto b
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L != 47 {
		k = k - 1
		goto n
	}
	l = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l + q
	if uint32(x) < uint32(d) {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != 47 {
		goto p
	}
	l = l - 1
	goto r
}
func Fn1586(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, v, j, w, f, x, y, k, l, z, n, o, p, q, A int32
	var c, d, B, r, s, C, D, e, E, t, F, g, G, u int32
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn678(m, f, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = f
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[125]))))
	if s == r {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(F)
	g = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G&64 != 0 {
		goto l
	}
	u = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	g = c
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto c
i:
	base.MemoryCopy(m, t, c+16, d)
	goto j
l:
	u = 6
	goto m
}
func Fn1587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, v, j, w, f, x, y, k, l, z, n, o, p, q, A int32
	var c, d, B, r, s, C, D, e, E, t, F, g, G, u int32
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn678(m, f, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = f
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto g
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r&255)+uint32(_consts[49]))))
	if s == r {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(F)
	g = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G&64 != 0 {
		goto l
	}
	u = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	g = c
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto c
i:
	base.MemoryCopy(m, t, c+16, d)
	goto j
l:
	u = 6
	goto m
}
func Fn1600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, h, z, e, A, B, i, j, C, c, f, D, E, k, l int32
	var F, n, o, p, q, r, s, G, g, t, H, u, I, J, v, w int32
	var K, L, x int32
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto c
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = b - 1
	j = Fn678(m, e, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		n = e
		o = i
		goto e
	}
	c = j
f:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = b - 1
	l = Fn678(m, f, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	n = f
	o = k
e:
	p = 4
	q = n
	r = o
	s = 9
h:
	m.StepsLeft = b - 1
	Fn661(m, s, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u == 0 {
		goto j
	}
	v = 16
	m.StepsLeft = b - 1
	w = Fn1601(m, c+v, t, g+v, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto k
	}
	x = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
c:
	h = 2
	m.StepsLeft = b - 1
	Fn660(m, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		p = d
		q = d
		r = d
		s = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	c = B
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = E
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
k:
	x = 6
	goto l
}
func Fn1618(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, R, v, S, g, T, w, x, U, y, V, c, z, A, h, W int32
	var i, X, j, Y, k, Z, n, d, B, C, D, E, o, F, G, H int32
	var p, I, J, aa, e, K, L, N, O, P, ab, ac, l, ad, f, ae int32
	var af, ag, Q, ah, ai, aj, ak, q, r, s, t, al int32
	u = 0
	R = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if R != 2 {
		goto f
	}
	g = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T != 6 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y != 0 {
		c = y
		goto e
	}
	V = *(*int32)(unsafe.Add(b, 12))
	L = V
	N = 0
h:
	O = l0 - -64
	m.StepsLeft = a - 1
	P = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ac == 10 {
		goto i
	}
	f = O
j:
	m.StepsLeft = a - 1
	Fn4548(m, f)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(f))) = P
	Q = f
k:
	m.StepsLeft = a - 1
	ah = Fn4882(m, N+16, L)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, 3, ah, Q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	v = 2
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		q = 1
		r = 0
		s = u
		t = u
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	z = 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + z
	if h&3 == 0 {
		d = h
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if W == 0 {
		goto m
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		e = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		e = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		e = k
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		e = n
		goto c
	}
	d = n
b:
	B = d - 5
	C = d - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto n
	}
	H = E
	p = o
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa != 0 {
		H = J
		p = p + I
		goto o
	}
	e = J
c:
	K = e - h
p:
	if A == K {
		L = A
		N = c
		goto h
	}
	q = 9
	r = g
	s = 1
	t = z
	goto d
g:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, g, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto e
	}
	q = 9
	r = g
	s = w
	t = 16
	goto d
m:
	K = 0
	goto p
q:
	m.StepsLeft = a - 1
	af = Fn764(m, l, P)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto l
	}
	Q = l + 8
	goto k
i:
	l = *(*int32)(unsafe.Add(b, uint32(O)))
	ad = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if ad != 0 {
		goto q
	}
	f = l + 8
	goto j
}
func Fn1632(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, j, f, w, x, k, l, y, n, o, p int32
	var q, z, g, d, e, A, r, B, C, D, s, E, F int32
	var G int64
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn678(m, f, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	n = k
	o = f
	p = 9
	q = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, p, n, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	e = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(B)
	if uint32(d) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9216760
	m.StepsLeft = b - 1
	C = Fn1658(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn1631(m, c, s+16, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		n = j
		o = 0
		p = h
		q = j
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x
	goto b
g:
	base.MemoryCopy(m, r, g+16, d)
	goto h
}
func Fn1649(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, i, t, j, k, l, u, v, d, w, n, o, x, y int32
	var e, f, g, h, z, A, p, B, C, D, E, q, F, G, H int32
	var I, J int64
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	k = l0 + 48
	l = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 7 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto g
	}
	o = 2
	m.StepsLeft = b - 1
	x = Fn685(m, d, c+12, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	e = o
	f = d
	g = l
	h = 0
c:
	m.StepsLeft = b - 1
	Fn661(m, g, e, 0, h, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(v-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	B = Fn1830(m, c, k, p, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 7 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	q = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b - 1
	G = Fn4451(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto d
e:
	i = 2
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = 0
		e = j
		f = 0
		g = 1
		h = j
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	e = 1
	f = k
	g = l
	h = 6
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = n
	goto d
}
func Fn1653(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, t, f, g, u, h, n, v, o, w, d int64
	var x, c, p, q, i, y, z, A, B, r, j, k, C, D, E, F int32
	var s, G, H int32
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = 0
	l = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[48]))
	if A != 0 {
		d = e
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(c)+16))
	f = t<<(uint(base.I64_extend_i32_u(i<<3))%64) | l
	B = *(*int32)(unsafe.Add(b, uint32(c)+24))
	r = B + i
	if uint32(r) < 8 {
		i = r
		l = f
		goto c
	}
	if l1 == -1 {
		goto d
	}
	g = l1 + 1
	if g&l1 == 0 {
		goto e
	}
	u = base.I64_rem_u_s(int64(-1), g)
	j = 0
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(-2-u) < uint64(h) {
		goto g
	}
	w = base.I64_rem_u_s(h, g)
	d = w
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	d = f
	goto a
e:
	d = l1 & f
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	G = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	Fn4371(m, G, 8414534, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = e
	goto a
g:
	if j == 50 {
		goto h
	}
	k = 0
	n = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[48]))
	if E != 0 {
		d = e
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(c)+16))
	o = v<<(uint(base.I64_extend_i32_u(k<<3))%64) | n
	F = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = F + k
	if uint32(s) < 8 {
		k = s
		n = o
		goto i
	}
	j = j + 1
	h = o
	goto f
}
func Fn1665(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, c, t, u, v, l, w, x, y, z, d, e, n, f int32
	var g, o, h, i, j, p int32
	var A, B, k int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if t == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	l = 8
	m.StepsLeft = b - 1
	w = Fn1661(m, c+l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn1662(m, 11208102)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = B
e:
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(z)
	d = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(int64(uint64(k) >> 32))
f:
	n = base.I32_div_s(e, int32(52774))
	f = (e+n*-52774)*40692 + n*-3791
	if f < 0 {
		goto g
	}
	g = f
h:
	*(*int32)(unsafe.Add(a, _consts[130])) = g
	o = base.I32_div_s(d, int32(53668))
	h = (d+o*-53668)*40014 + o*-12211
	if h < 0 {
		goto i
	}
	i = h
j:
	*(*int32)(unsafe.Add(a, _consts[129])) = i
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	j = i - g
	if j <= 0 {
		goto k
	}
	p = j
l:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(p)), float64(4.656613e-10))
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	d = u
	e = v
	goto f
d:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = A
	goto e
g:
	g = f + 2147483399
	goto h
i:
	i = h + 2147483563
	goto j
k:
	p = j + 2147483562
	goto l
}
func Fn1667(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, c, d, w, x, i, j, y, e, z, A, k, B, C, f int32
	var D, l, n, E, F, G, g, o, H, I, J, p, q, r, s, t int32
	var u, K int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == h {
		goto e
	}
	i = 1
	if base.B2i32(d != i)&base.B2i32(uint32(d) < 3) == 0 {
		goto f
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	B = Fn685(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = e
		q = k
		goto c
	}
h:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	E = Fn685(m, f, c+8, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		p = f
		q = n
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = G
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < o {
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn1664(m, o, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn1663(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn661(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	j = 2
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	s = i
	t = h
	goto d
c:
	r = p
	s = 9
	t = q
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	g = l
	goto j
k:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8569468, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, e, w, x, j, k, y, f, z, A, l, B, C, g int32
	var D, n, o, E, F, G, d, h, H, I, J, K, p, q, r, s int32
	var t, u, L int32
	i = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == i {
		goto e
	}
	j = 1
	if base.B2i32(e != j)&base.B2i32(uint32(e) < 3) == 0 {
		goto f
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	B = Fn685(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = f
		q = l
		goto c
	}
h:
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	o = 2
	m.StepsLeft = b - 1
	E = Fn685(m, g, c+8, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		p = g
		q = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d < h {
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn1664(m, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn1663(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn661(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	k = 2
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	s = j
	t = i
	goto d
c:
	r = p
	s = 9
	t = q
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	d = n
	goto j
k:
	m.StepsLeft = b - 1
	H = Fn1664(m, d, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
}
func Fn1670(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, e, A, c, B, p, C, D, E, F, G, q, H, I, J int32
	var K, r int32
	s = m.G0
	d = s - 16
	m.G0 = d
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != g {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	w = Fn685(m, f, d+12, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = j
	l = f
	n = 9
g:
	o = 0
	m.StepsLeft = b - 1
	Fn661(m, n, k, o, o, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	if e <= 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn4873(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	D = Fn1476(m, p, C, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p+I))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = z
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn660(m, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	e = i
	goto c
h:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	r = 6
	goto k
}
func Fn1730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, r, K, s, t, L, N, c, u, e, O, P, Q, R, S int32
	var v, w, x, y, z, A, T, d, U, V, f, W, i, j, B, X int32
	var Y, k, l, C, Z, aa, n, o, ab, ac, ad, ae, D, g, E, F int32
	var G, af, p, H, ag, h, ah, I int32
	var ai int64
	q = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != q {
		goto g
	}
	t = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 10 {
		goto h
	}
	c = t
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto j
	}
	w = u
k:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
l:
	m.StepsLeft = b - 1
	Fn661(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1731(m, c, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 != 0 {
		goto n
	}
	k = f
	l = f*24 - 16
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	C = k - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+l))))
	if aa == 0 {
		k = C
		l = l - 24
		goto o
	}
	n = C
d:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+27)))
	if ae == 0 {
		goto p
	}
e:
	D = 0
	m.StepsLeft = b - 1
	g = Fn1733(m, d, D)
	a = m.M
	b = m.StepsLeft
	if g == D {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&65280 == 0 {
		h = g
		goto f
	}
	if E&255 == 10 {
		goto r
	}
	p = g
s:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
	h = p
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ai
	I = ah
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	c = N + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	n = f
	goto d
n:
	i = f
	j = f<<4 - 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	B = i - 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+j))))
	if Y == 0 {
		i = B
		j = j - 16
		goto u
	}
	n = B
	goto d
q:
	I = 2
	goto t
r:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = F + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if af == 0 {
		h = G
		goto f
	}
	p = G
	goto s
}
func Fn1734(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, r, N, s, t, O, P, c, u, e, Q, R, S, T, U int32
	var v, w, x, y, z, A, V, d, W, X, B, f, C, Y, i, j int32
	var D, Z, aa, k, l, E, ab, ac, n, o, ad, ae, af, ag, F, g int32
	var G, H, I, ah, p, J, ai, h, aj, K int32
	var ak int64
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != q {
		goto g
	}
	t = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 10 {
		goto h
	}
	c = t
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto j
	}
	w = u
k:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
l:
	m.StepsLeft = b - 1
	Fn661(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1731(m, c, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if X == 0 {
		goto m
	}
	B = d + 32
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(C) {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+27)))
	if ag == 0 {
		goto p
	}
c:
	F = 0
	m.StepsLeft = b - 1
	g = Fn1733(m, d, F)
	a = m.M
	b = m.StepsLeft
	if g == F {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G&65280 == 0 {
		h = g
		goto d
	}
	if G&255 == 10 {
		goto r
	}
	p = g
s:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	h = p
d:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ak
	K = aj
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	c = P + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Q) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y&4 != 0 {
		goto u
	}
	k = f
	l = f*24 - 16
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	E = k - 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+l))))
	if ac == 0 {
		k = E
		l = l - 24
		goto v
	}
	n = E
f:
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	goto o
e:
	n = C
	goto f
u:
	i = f
	j = f<<4 - 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto e
	}
	D = i - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+j))))
	if aa == 0 {
		i = D
		j = j - 16
		goto w
	}
	n = D
	goto f
q:
	K = 2
	goto t
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = H + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if ah == 0 {
		h = I
		goto d
	}
	p = I
	goto s
}
func Fn1735(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, y, T, z, A, U, V, d, B, h, W, X, Y, Z, aa int32
	var C, D, E, F, G, H, ab, c, ac, ad, I, e, f, n, ae, J int32
	var j, o, af, ag, k, p, ah, ai, g, q, r, K, aj, ak, s, t int32
	var L, al, am, u, v, an, ao, ap, aq, i, N, O, P, ar, w, Q int32
	var as, l, at, R int32
	var au int64
	x = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != x {
		goto j
	}
	A = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 10 {
		goto k
	}
	d = A
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 7 {
		goto m
	}
	D = B
n:
	if D == 8 {
		goto a
	}
	E = 1
	F = d
	G = 9
	H = 6
o:
	m.StepsLeft = b - 1
	Fn661(m, G, E, 0, H, F)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn1731(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == 0 {
		goto p
	}
	I = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(f) < uint32(e) {
		goto q
	}
	n = f
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ae & 4
	if J != 0 {
		goto s
	}
	k = f
	p = f*24 + 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == n {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+p))))
	if ai != 0 {
		g = k
		goto d
	}
	k = k + 1
	p = p + 24
	goto t
j:
	y = 1
	m.StepsLeft = b - 1
	Fn660(m, y, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		z = 0
		E = z
		F = 0
		G = x
		H = z
		goto o
	}
b:
	m.StepsLeft = b
	return
k:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	d = V + 8
	goto l
m:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(W) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 7 {
		goto a
	}
	D = C
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ao == 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+27)))
	if aq == 0 {
		goto u
	}
f:
	m.StepsLeft = b - 1
	i = Fn1733(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&65280 == 0 {
		l = i
		goto g
	}
	if N&255 == 10 {
		goto w
	}
	w = i
x:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	l = w
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	R = at
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
u:
	m.StepsLeft = b
	return
q:
	n = e
	goto r
c:
	goto e
d:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if J != 0 {
		goto z
	}
	s = g
	t = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == e-1 {
		goto h
	}
	L = s + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+t))))
	if am == 0 {
		s = L
		t = t + 24
		goto A
	}
	u = L
i:
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	goto e
s:
	j = f
	o = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == n {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+o))))
	if ag != 0 {
		g = j
		goto d
	}
	j = j + 1
	o = o + 16
	goto B
h:
	u = e
	goto i
z:
	q = g
	r = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == e-1 {
		goto h
	}
	K = q + 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+r))))
	if ak == 0 {
		q = K
		r = r + 16
		goto C
	}
	u = K
	goto i
v:
	R = 2
	goto y
w:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = O + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if ar == 0 {
		l = P
		goto g
	}
	w = P
	goto x
}
func Fn1736(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, r, I, s, t, J, K, c, u, e, L, N, O, P, Q int32
	var v, w, x, y, z, A, R, d, S, T, B, g, U, l, h, V int32
	var W, n, i, X, Y, j, o, Z, aa, ab, ac, f, C, D, E, ad int32
	var p, F, ae, k, af, G int32
	var ag int64
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != q {
		goto f
	}
	t = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 10 {
		goto g
	}
	c = t
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto i
	}
	w = u
j:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
k:
	m.StepsLeft = b - 1
	Fn661(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1731(m, c, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == 0 {
		goto l
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 != 0 {
		goto m
	}
	n = 8
	i = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == g {
		j = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+n))))
	if Y != 0 {
		goto o
	}
	n = n + 24
	i = i + 1
	goto n
f:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto k
	}
c:
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	c = K + 8
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(L) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+27)))
	if ac == 0 {
		goto q
	}
d:
	m.StepsLeft = b - 1
	f = Fn1733(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&65280 == 0 {
		k = f
		goto e
	}
	if C&255 == 10 {
		goto s
	}
	p = f
t:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	k = p
e:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	G = af
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
q:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = j
	goto p
m:
	l = 8
	h = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == g {
		j = g
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+l))))
	if W == 0 {
		l = l + 16
		h = h + 1
		goto v
	}
	j = h
	goto b
o:
	j = i
	goto b
r:
	G = 2
	goto u
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = D + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ad == 0 {
		k = E
		goto e
	}
	p = E
	goto t
}
func Fn1754(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, e, i, r, s, j, f, t, u, v, c, w, x, y, k int32
	var z, l, A, n, B, C, D, E, F, o, G, H, g, h, p, I int32
	var J int32
	q = m.G0
	d = q - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if s&8 == 0 {
		goto d
	}
	j = 10
e:
	f = 0
	m.StepsLeft = a - 1
	Fn661(m, j, e, f, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[79]))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u)+27)))
	if v&2 != 0 {
		goto f
	}
	n = l0 + 48
	m.StepsLeft = a - 1
	B = Fn3122(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 7 {
		goto g
	}
	o = e
h:
	m.StepsLeft = a - 1
	G = Fn4409(m, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	g = 0
	h = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e {
		goto b
	}
	p = g + 1
	m.StepsLeft = a - 1
	I = Fn1755(m, B, l1, h, p)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		g = p
		h = h + 16
		goto i
	}
	goto b
c:
	i = 1
	m.StepsLeft = a - 1
	Fn660(m, i, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = i
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	c = Fn3094(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(d))) = x
	m.StepsLeft = a - 1
	Fn4371(m, 0, 8392257, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	F = *(*int32)(unsafe.Add(b, uint32(E)+24))
	o = F
	goto h
}
func Fn1779(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, l, C, n, o, D, p, q, r, s, E, e, F, f, t int32
	var g, h, G, i, u, v, w, H, c, x, y, z, I, j, A, J int32
	var d, K int32
	var L int64
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto b
	}
	o = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 7 {
		goto c
	}
	p = 6
	q = o
	r = 9
	s = 1
d:
	m.StepsLeft = b - 1
	Fn661(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 1
	t = 8
	g = F<<(uint(f)%32)&t ^ 24
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = G
	u = h + f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v == 0 {
		goto g
	}
	w = i + (0 - g)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+(g*(h-f)+t)))))
	if H == 0 {
		i = w
		u = v
		goto f
	}
	c = w + g*h
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x&65280 == 0 {
		d = c
		goto a
	}
	if x&255 == 10 {
		goto h
	}
	j = c
i:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	d = j
a:
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l1))) = L
g:
	m.StepsLeft = b
	return
b:
	l = 1
	m.StepsLeft = b - 1
	Fn660(m, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto d
	}
e:
	m.StepsLeft = b
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if I == 0 {
		d = z
		goto a
	}
	j = z
	goto i
}
func Fn1874(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, p, q, d, g, r, s, E, h, F, G, e, t, i, u int32
	var v, H, j, f, w, k, x, l, I, n, J, K, y, L, o, z int32
	var A, B, N, C, O int32
	_ = J
	D = m.G0
	c = D - 32
	m.G0 = c
	p = c + 31
	if l1 < 0 {
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(G)
	e = l1
	t = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 10
	v = base.I32_div_u_s(e, u)
	H = e - v*u | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(H)
	if 9 < uint32(e) {
		e = v
		t = i
		goto b
	}
	j = i
c:
	f = p - j
	w = f + 3
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto d
	}
	n = w
e:
	m.StepsLeft = a - 1
	J = Fn4905(m, l0, n, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = n
	A = L
g:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = z
	B = o + A
	N = 14953
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(N)
	C = B + 18
	if f != 0 {
		goto h
	}
i:
	O = 59
	*(*uint8)(unsafe.Add(b, uint32(C+f))) = uint8(O)
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(q)
	d = q - l1
	g = c + 30
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = base.I32_div_u_s(d, r)
	E = d - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(E)
	h = g - 1
	if 9 < uint32(d) {
		d = s
		g = h
		goto j
	}
	F = 45
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(F)
	j = h
	goto c
d:
	x = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = x + w
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l) < uint32(I) {
		o = k
		z = l
		A = x
		goto g
	}
	n = l
	goto e
f:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, C, j, f)
	goto i
}
func Fn1885(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, i, q, j, e, f, g, r, c, k, s, l, t, u, d int32
	var n, v, o, w, x, y int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		goto d
	}
e:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(y)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4463(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4827(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	e = j
	f = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(r) <= uint32(f) {
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(g+e)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	l = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(u+e+4)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	o = v - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = e + 8
	f = f + 1
	goto h
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6405(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
i:
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto e
j:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
l:
	m.StepsLeft = a - 1
	Fn6405(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
}
func Fn1944(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, j, g, A, o, B, C, c, p, d, D, k, l, h, E, q int32
	var F, G, e, r, H, I, s, J, t, u, v, w, f, i, K, x int32
	var L, N, n, O, P, Q, R int32
	var y int64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if z&2 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	B = Fn4880(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
h:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p <= 0 {
		goto i
	}
	d = p
j:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	k = int32(uint32(D&2) >> 1)
	if k != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn4880(m, 1, 48)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
l:
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = I & 2
	if e == 0 {
		goto o
	}
	if s != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	L = Fn4880(m, d, 8)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = L
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return -1
g:
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = a - 1
	g = Fn6404(m, j)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g-4))))
	o = 0
	if base.B2i32(A&3 == o)|base.B2i32(j == o) != 0 {
		goto c
	}
	base.MemoryFill(m, g, int32(0), j)
c:
	c = g
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	d = 64
	goto j
k:
	l = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(48)))
	m.StepsLeft = a - 1
	h = Fn6404(m, l)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h-4))))
	q = 0
	if base.B2i32(E&3 == q)|base.B2i32(l == q) != 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), l)
d:
	e = h
	goto l
m:
	if d <= 0 {
		goto s
	}
	r = d
t:
	m.StepsLeft = a - 1
	Fn4405(m, e, r, 0, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(e)+44)) = uint8(k)
	goto n
s:
	r = 64
	goto t
o:
	if s != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
p:
	t = 8
	u = 0
	if d == u {
		f = u
		goto e
	}
	y = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(t)
	v = base.I32_wrap_i64(y)
	if uint32(d|t) < 65536 {
		f = v
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(y)>>32)) != 0 {
		goto v
	}
	w = v
w:
	f = w
e:
	m.StepsLeft = a - 1
	i = Fn6404(m, f)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i-4))))
	x = 0
	if base.B2i32(K&3 == x)|base.B2i32(f == x) != 0 {
		goto f
	}
	base.MemoryFill(m, i, int32(0), f)
f:
	n = i
	goto q
v:
	w = -1
	goto w
r:
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn1941(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if Q&2 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
y:
	goto b
x:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto y
}
func Fn2010(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, o, c, S, T, p, B, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ao, f, ae, af, ap, aq, ar, as, at, au, av, aw, ax, ag int32
	var r, s, t, u, v, w, x, y, C, g, ah, z, h, D, d, E int32
	var A, F, e, G, i, H, j, I, k, J, K, L, N, O, ay, az int32
	var ai, l, aA, aB, P, aj, Q, ak, al, n, am, an int32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = R + o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(c) < uint32(R) {
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
		p = T
	} else {
		p = S
	}
	B = l0 + 44
	U = 56
	if uint32(o) < uint32(U) {
		q = U
	} else {
		q = 120
	}
	V = q - o
	if V != 0 {
		base.MemoryCopy(m, B+o, int32(9224128), V)
	} else {
	}
	W = B + q
	X = 5
	Y = 65280
	Z = 11
	aa = 16711680
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = int32(uint32(c)>>21)&255 | (int32(uint32(c)>>(uint(X)%32))&Y | (c<<(uint(Z)%32)&aa | c<<27))
	ab = p << 3
	ac = 24
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(uint32(p)>>(uint(X)%32))&Y | (p<<(uint(Z)%32)&aa | (ab|int32(uint32(c)>>29))<<(uint(ac)%32)) | int32(uint32(ab)>>(uint(ac)%32))
	ad = q + 8
	ao = m.G0
	f = ao - 256
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = ae + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	if uint32(af) < uint32(ae) {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + 1
	} else {
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = B
	r = aq
	s = ar
	t = as
	u = at
	v = au
	w = av
	x = aw
	y = ax
	C = int32(uint32(ad) >> 2)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if C != 0 {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ah = ag + g
				if g == 64 {
					break
				}
				ak = *(*int32)(unsafe.Add(a, uint32(ah)))
				al = 16711935
				*(*int32)(unsafe.Add(a, uint32(g+f))) = base.I32_rotr(ak&al, int32(8)) | base.I32_rotr(ak, int32(24))&al
				g = g + 4
				continue
				break
			}
			z = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if z == 192 {
					break
				}
				l = z + f
				aA = *(*int32)(unsafe.Add(a, uint32(l)))
				aB = *(*int32)(unsafe.Add(a, uint32(l+36)))
				P = *(*int32)(unsafe.Add(a, uint32(l+56)))
				aj = 4
				Q = *(*int32)(unsafe.Add(a, uint32(l+aj)))
				*(*int32)(unsafe.Add(a, uint32(l - -64))) = aA + (aB + (base.I32_rotl(P, int32(15)) ^ base.I32_rotl(P, int32(13)) ^ int32(uint32(P)>>10))) + (base.I32_rotl(Q, int32(25)) ^ base.I32_rotl(Q, int32(14)) ^ int32(uint32(Q)>>3))
				z = z + aj
				continue
				break
			}
			D = 0
			E = u
			F = t
			G = y
			H = x
			I = w
			J = s
			L = r
			O = v
			h = D
			d = E
			A = F
			e = G
			i = H
			j = I
			k = J
			K = L
			N = O
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h != 256 {
					ay = *(*int32)(unsafe.Add(a, uint32(h+f)))
					az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
					ai = ay + (az + ((A^k)&d ^ k + K + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7)))))
					D = h + 4
					E = ai + N
					F = d
					G = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (i&j ^ e&(i^j)) + ai
					H = e
					I = i
					J = A
					L = k
					O = j
					h = D
					d = E
					A = F
					e = G
					i = H
					j = I
					k = J
					K = L
					N = O
					continue
				}
				break
				break
			}
			ag = ah
			r = r + K
			s = k + s
			t = A + t
			u = d + u
			v = v + N
			w = j + w
			x = i + x
			y = e + y
			C = C - 16
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = f + 256
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n != 32 {
			am = *(*int32)(unsafe.Add(a, uint32(l0+n)))
			an = 16711935
			*(*int32)(unsafe.Add(a, uint32(l1+n))) = base.I32_rotr(am&an, int32(8)) | base.I32_rotr(am, int32(24))&an
			n = n + 4
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var h, A, c, p, e, f, i, j, g, d, k, l, n, q, r, B int32
	var s, t, u, v, C, w, x, o, y, D, E, z int32
	h = 0
	A = m.G0
	c = A - 16
	p = l0
	e = h
	f = h
	i = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 18 {
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
			j = 0
			g = j
			d = p
			k = j
			l = j
			n = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 4 {
					q = 8
					r = l << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					s = r | B
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
					t = k << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
					u = int32(*(*int8)(unsafe.Add(a, uint32(d))))
					v = t | u
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
					C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					if C != 0 {
						w = d + 1
					} else {
						w = l0
					}
					if g != 0 {
						x = u & 128
					} else {
						x = 0
					}
					g = g + 1
					d = w
					k = v
					l = s
					n = x | n
					continue
				}
				break
				break
			}
			o = e << 2
			y = *(*int32)(unsafe.Add(a, uint32(c+8+l3&1<<2)))
			*(*int32)(unsafe.Add(a, uint32(l1+o))) = y
			D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
			*(*int32)(unsafe.Add(a, uint32(l2+o))) = y ^ D
			p = d
			e = e + 1
			f = k ^ l | f
			i = n
			continue
		}
		break
		break
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 65536
	*(*int32)(unsafe.Add(a, uint32(l2))) = E ^ (z-(f&65535|int32(uint32(f)>>16)))&(l3<<15&(i<<9))&z
	m.StepsLeft = b
	return
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, l, x, y, k, c, z, h, A, B, n, C, D, f, s int32
	var E, t, d, F, i, o, G, H, g, u, I, v, e, p, w, q int32
	var J int32
	r = 9229536
	if l2 != 0 {
		e = r
		goto a
	}
	if l0 != 0 {
		goto g
	}
	switch l1 {
	case 0, 1:
		e = r
		goto a
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	e = 0
a:
	m.StepsLeft = b
	return e
f:
	if w&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return q
g:
	j = 0
	if l0 == j {
		k = j
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn4404(m, 11289756, l0)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		k = j
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 13 {
		k = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	k = y
c:
	m.StepsLeft = b
	return k
i:
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7235369726244254305
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if d == i {
		g = i
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn4404(m, 11289756, d)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		g = i
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G != 13 {
		g = i
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	g = H
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		e = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	v = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = g
		goto a
	}
	p = d
	w = u
	q = g
	goto f
h:
	m.StepsLeft = b - 1
	c = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(h)
	A = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = B
	if c == h {
		f = h
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn4404(m, 11289756, c)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		f = h
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if C != 13 {
		f = h
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	f = D
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	t = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		e = f
		goto a
	}
	p = c
	w = s
	q = f
	goto f
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn6405(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return q
}
func Fn2040(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, D, E, h, F, e, i, G, H, I, J, K, r, L, j int32
	var s, t, u, N, O, P, Q, R, k, S, f, g, l, T, U, V int32
	var W, v, X, w, Y, Z, aa, ab, n, x, y, ac, o, ad, ae, af int32
	var ag, ah, ai, aj, p, z, A, ak, q, al, am, an, ao, B, ap, aq int32
	var c int32
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if D == 0 {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if E == 0 {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if h == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	e = l0 + 53
	i = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if G != h {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if H != 1 {
		goto g
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(J)
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	j = l0 + 101
	s = L + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 1
	if t == 0 {
		goto h
	}
	u = j + 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if N != r {
		j = u
		s = t
		goto k
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(P)
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	f = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == S {
		goto m
	}
	v = l0 + 102 + f<<1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if k != X {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto n
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	n = l0 + 168
	x = ab + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x - 1
	if y == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 12
	if ac != w {
		n = o
		x = y
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag == 0 {
		goto c
	}
i:
	B = 0
q:
	if B != 0 {
		c = d
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap != 0 {
		goto r
	}
s:
	c = 0
a:
	m.StepsLeft = b
	return c
g:
	e = e + 3
	i = i - 1
	goto j
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if Q == 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if R == 0 {
		c = d
		goto a
	}
	goto d
m:
	g = l0 + 54
	l = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(T) <= uint32(l) {
		B = 1
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if U == k {
		goto u
	}
v:
	g = g + 3
	l = l + 1
	goto t
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	m.StepsLeft = b - 1
	W = Fn2042(m, l0, V, 1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto i
	}
	goto v
b:
	f = f + 1
	goto l
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	p = l0 + 265
	z = aj + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z - 1
	if A == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p + 3
	if ak != w {
		p = q
		z = A
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != 0 {
		goto i
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto b
	}
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto e
	}
	goto o
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
	goto s
}
func Fn2100(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, O, f, u, P, v, Q, g, R, w, x, S, y, T, c, z int32
	var A, h, U, i, V, j, W, k, X, n, d, B, C, D, E, o int32
	var F, G, H, p, I, J, Y, e, K, q, r, s, t, Z, L, N int32
	var aa, ab int32
	l = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	u = 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P != u {
		goto g
	}
	g = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y != 0 {
		c = y
		goto f
	}
	T = *(*int32)(unsafe.Add(b, 12))
	L = 0
	N = T
i:
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = 52
	*(*int32)(unsafe.Add(b, uint32(f))) = L + 16
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8573408, f)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
g:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		q = u
		r = l
		s = l
		t = l
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	z = 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + z
	if h&3 == 0 {
		d = h
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if U == 0 {
		goto k
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		e = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		e = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		e = k
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		e = n
		goto c
	}
	d = n
b:
	B = d - 5
	C = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto l
	}
	H = E
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Y != 0 {
		H = J
		p = p + I
		goto m
	}
	e = J
c:
	K = e - h
n:
	if A == K {
		L = c
		N = A
		goto i
	}
	q = 9
	r = g
	s = 1
	t = z
	goto e
h:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, g, w)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto f
	}
	q = 9
	r = g
	s = w
	t = 16
	goto e
k:
	K = 0
	goto n
j:
	m.StepsLeft = a - 1
	Fn673(m, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2104(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, R, S, T, U, d, A, V, W, o, p, X, B, q, C int32
	var g, h, Y, D, Z, aa, E, r, F, s, t, ab, ac, i, G, j int32
	var e, H, ad, ae, u, v, af, I, w, J, k, l, ag, K, ah, ai int32
	var L, x, N, y, z, aj, ak, O, P, al, am, an, ao, ap, aq, ar int32
	var as, Q, at, n int32
	_, _, _, _ = U, V, ad, an
	f = m.G0
	c = f + -64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + -4
	m.StepsLeft = b - 1
	S = Fn698(m, R, 8532791, f+-16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto j
	}
k:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	U = 11291900
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto l
	}
	o = A
m:
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	X = *(*int32)(unsafe.Add(a, _consts[136]))
	B = *(*int32)(unsafe.Add(a, uint32(p+(X|o)<<2)))
	if B == -1 {
		goto c
	}
	q = B + p
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C == d {
		s = q
		goto d
	}
	g = q
	h = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(Y != o) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != Z {
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn6380(m, h+16, d+16, D)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		s = g
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto c
	}
	r = E + p
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F != d {
		g = r
		h = F
		goto n
	}
	s = r
d:
	t = s
o:
	if t == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, _consts[137]))
	if G != 0 {
		goto q
	}
	j = 11291900
r:
	if j != 11291900 {
		goto s
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + 16
	O = 0
	P = 8
	m.StepsLeft = b - 1
	Fn2960(m, i, O, P, P, O, 47, 8482276, f+-48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = W
	goto m
c:
	t = 0
	goto o
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 16
	m.StepsLeft = b - 1
	Fn2957(m, 8495787, 0, 8, 42, 8482236, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 2
	goto b
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	an = Fn3057(m, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aq = Fn3055(m, ap, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		n = 3
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + 16
	Q = 2
	m.StepsLeft = b - 1
	Fn2960(m, i, 0, 8, Q, 1, 47, 8439804, f+-32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = Q
	goto b
q:
	j = G
	goto r
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto u
	}
	u = H
v:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v+(af|u)<<2)))
	if I == -1 {
		goto g
	}
	w = I + v
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if J == e {
		y = w
		goto h
	}
	k = w
	l = J
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ag != u) != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != ah {
		goto i
	}
	m.StepsLeft = b - 1
	ai = Fn6380(m, l+16, e+16, K)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		y = k
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == -1 {
		goto g
	}
	x = L + v
	N = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if N != e {
		k = x
		l = N
		goto w
	}
	y = x
h:
	z = y
x:
	if z == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if aj != i {
		goto f
	}
	goto t
u:
	m.StepsLeft = b - 1
	ad = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = ae
	goto v
g:
	z = 0
	goto x
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, u, F, d, G, H, e, I, f, J, v, g, K, w, h int32
	var L, i, N, j, O, k, P, Q, l, R, n, S, x, o, T, U int32
	var p, V, W, q, X, r, Y, y, z, A, c, s, Z, B, C, D int32
	t = 0
	if uint32(l2) <= uint32(l1) {
		c = t
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = E - 48
	switch u {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3, 4, 5, 6, 7, 8, 9:
		goto g
	default:
		c = t
	}
a:
	m.StepsLeft = b
	return c
b:
	s = l1 + 2
	if uint32(s) < uint32(l2) {
		goto h
	}
	C = l2
i:
	D = C
j:
	m.StepsLeft = b
	return D
g:
	W = u & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(q) <= 2 {
		goto k
	}
l:
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto m
	}
	z = l2
n:
	A = z
o:
	c = A
	goto a
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = N - 48
	switch j {
	case 0, 1, 2, 3, 4:
		goto q
	case 5:
		goto r
	case 6, 7, 8, 9:
		goto s
	default:
		c = i
		goto a
	}
c:
	m.StepsLeft = b
	return l2
f:
	w = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= uint32(w) {
		goto t
	}
u:
	i = l1 + 1
	if uint32(i) < uint32(l2) {
		goto p
	}
	goto c
e:
	H = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 2 {
		goto v
	}
w:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = (J - 48) & 255
	if 9 < uint32(v) {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 2 {
		goto x
	}
y:
	goto b
d:
	F = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(d) <= 2 {
		goto z
	}
A:
	m.StepsLeft = b
	return l1 + 1
z:
	G = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l0+d)+1)) = uint8(F)
	goto A
v:
	I = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0+e)+1)) = uint8(H)
	goto w
x:
	K = g + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l0+g)+1)) = uint8(v)
	goto y
t:
	L = h + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0+h)+1)) = uint8(w)
	goto u
s:
	U = j & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(p) <= 2 {
		goto B
	}
C:
	m.StepsLeft = b
	return l1 + 2
r:
	Q = 5
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) <= 2 {
		goto D
	}
E:
	n = l1 + 2
	if uint32(l2) <= uint32(n) {
		c = l2
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = (S - 48) & 255
	if 5 < uint32(x) {
		c = n
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(o) <= 2 {
		goto F
	}
G:
	m.StepsLeft = b
	return l1 + 3
q:
	O = j & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) <= 2 {
		goto H
	}
I:
	goto b
H:
	P = k + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0+k)+1)) = uint8(O)
	goto I
D:
	R = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0+l)+1)) = uint8(Q)
	goto E
F:
	T = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0+o)+1)) = uint8(x)
	goto G
B:
	V = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0+p)+1)) = uint8(U)
	goto C
k:
	X = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0+q)+1)) = uint8(W)
	goto l
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = (Y - 48) & 255
	if !(9 < uint32(y)) {
		m.StepsLeft = b - 1
		Fn2179(m, l0, y)
		a = m.M
		b = m.StepsLeft
		z = l1 + 2
		goto n
	}
	A = r
	goto o
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = (Z - 48) & 255
	if !(9 < uint32(B)) {
		m.StepsLeft = b - 1
		Fn2179(m, l0, B)
		a = m.M
		b = m.StepsLeft
		C = l1 + 3
		goto i
	}
	D = s
	goto j
}
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, c, u, v, w, i, x, y, z, A, j, d, B, g, C int32
	var D, k, l, n, o, e, E, F, G, p, f, H, h, I, J, q int32
	var r, K int32
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t != 91 {
		goto e
	}
	o = l1 + 1
	m.StepsLeft = a - 1
	e = Fn2196(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(F)+16)) = o
	if uint32(l2) <= uint32(e) {
		q = l2
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G != 58 {
		goto g
	}
	p = e + 1
	f = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l2) {
		goto i
	}
	h = l2
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(I)+40)) = p
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(J)+44)) = h
	q = h
f:
	r = q
k:
	m.StepsLeft = a
	return r
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(s)+20)) = l2
	m.StepsLeft = a
	return l2
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn2191(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	c = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	y = Fn2204(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	if uint32(l2) <= uint32(c) {
		k = l2
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if A != 58 {
		goto p
	}
	j = c + 1
	d = j
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto r
	}
	g = l2
s:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(C)+40)) = j
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(D)+44)) = g
	k = g
o:
	l = k
t:
	n = l
u:
	m.StepsLeft = a
	return n
m:
	m.StepsLeft = a - 1
	u = Fn2204(m, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		n = l2
		goto u
	}
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	i = Fn2197(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto l
	}
	goto b
p:
	l = c
	goto t
v:
	d = d + 1
	goto q
r:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((B-48)&255) <= 9 {
		goto v
	}
	g = d
	goto s
g:
	r = e
	goto k
w:
	f = f + 1
	goto h
i:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32((H-48)&255) <= 9 {
		goto w
	}
	h = f
	goto j
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Z, J, c, y, d, n, aa, K, o, z, p, ab, L, q, A int32
	var r, ac, B, s, C, t, ad, N, O, e, f, j, ae, u, D, af int32
	var P, Q, R, S, E, T, F, g, h, v, U, ag, V, W, w, k int32
	var ah, X, ai, i, l, aj, Y, ak, al, G, H, I int32
	m.StepsLeft = b - 1
	x = Fn2223(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if x == 0 {
		goto h
	}
	J = 1
	c = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if c == 0 {
		I = J
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		I = J
		goto d
	}
	d = y - c
	n = 0
	if base.B2i32(c&3 == n)|base.B2i32(d == n) == n {
		goto i
	}
	e = c
	f = d
	j = base.B2i32(d != n)
b:
	if j == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(58 == ae)|base.B2i32(uint32(f) < 4) == 0 {
		goto j
	}
	T = e
	F = f
k:
	if F == 0 {
		goto e
	}
	g = T
	h = F
a:
	v = g
	U = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 58 == ag {
		goto m
	}
	V = 1
	W = U - V
	if W != 0 {
		v = v + V
		U = W
		goto l
	}
e:
	w = 0
n:
	if w|base.B2i32(c == y) == 0 {
		goto o
	}
	if w == 0 {
		goto f
	}
	i = w - c
	if i <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn4873(m, i&2147483640+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	Y = l + 16
	if i != 0 {
		goto p
	}
q:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(ak)
	G = l
	H = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	I = H
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = I
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return -1
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 58 {
		goto r
	}
	K = 1
	o = d - K
	z = 0
	p = c + K
	if base.B2i32(p&3 == z)|base.B2i32(o == z) != 0 {
		e = p
		f = o
		j = base.B2i32(o != z)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 58 {
		g = p
		h = o
		goto a
	}
	L = 2
	q = d - L
	A = 0
	r = c + L
	if base.B2i32(r&3 == A)|base.B2i32(q == A) != 0 {
		e = r
		f = q
		j = base.B2i32(q != A)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ac == 58 {
		g = r
		h = q
		goto a
	}
	B = 3
	s = d - B
	C = 0
	t = c + B
	if base.B2i32(t&B == C)|base.B2i32(s == C) != 0 {
		e = t
		f = s
		j = base.B2i32(s != C)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad == 58 {
		g = t
		h = s
		goto a
	}
	N = 4
	O = d - N
	e = c + N
	f = O
	j = base.B2i32(O != 0)
	goto b
r:
	g = c
	h = d
	goto a
j:
	u = e
	D = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	P = af ^ 976894522
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = u
		h = D
		goto a
	}
	R = 4
	S = u + R
	E = D - R
	if 3 < uint32(E) {
		u = S
		D = E
		goto s
	}
	T = S
	F = E
	goto k
m:
	w = v
	goto n
o:
	m.StepsLeft = b - 1
	k = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if d != 0 {
		goto t
	}
u:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(ai)
	G = k
	H = 262
	goto g
t:
	base.MemoryCopy(m, X, c, d)
	goto u
f:
	al = *(*int32)(unsafe.Add(a, _consts[124]))
	G = al
	H = 6
	goto g
p:
	base.MemoryCopy(m, Y, c, i)
	goto q
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, r, s, f, i, t, g, j, u, v, w, x, h int32
	var k, y, l, n, z, o, A, B, C, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 127 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn6446(m, d, -127488, 11051552, 65511, 63744, 10981072, 55204, -16426, 10970928, 8212, -322, 10969024, 945, 161, 13277)
	a = m.M
	b = m.StepsLeft
	if f == 65535 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(x) < uint32(h+2) {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 190
	n = base.I32_div_u_s(f&65535, l)
	z = n - 127
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(z)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = f - n*l + 65
	*(*uint8)(unsafe.Add(a, uint32(o+A))) = uint8(B)
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = C + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c = p
	goto c
g:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto g
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(d)
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(t) < uint32(g+j) {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto b
h:
	m.StepsLeft = b
	return 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+j, i, g)
	goto j
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, g, h, b, i, t, j, u, k, v, l, w, n, f, o, p int32
	var q, r, x, s, y, d int32
	c = l3
	if uint32(c) <= 127 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 8254 {
		goto c
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + j
	u = 126
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	d = j
a:
	m.StepsLeft = e
	return base.I32_extend8_s(d)
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + h
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	d = h
	goto a
d:
	if uint32(l2) < uint32(b+2) {
		d = 254
		goto a
	}
	if uint32(c-65377) <= 62 {
		goto e
	}
	if c == 8722 {
		goto f
	}
	n = c
g:
	m.StepsLeft = e - 1
	f = Fn6446(m, n, -127570, 11193424, 65510, 63785, 11151616, 40865, -16416, 11141504, 8207, -334, 11139616, 939, 167, 13261)
	a = m.M
	e = m.StepsLeft
	if f == 65535 {
		d = 255
		goto a
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + o
	p = 94
	q = base.I32_div_u_s(f&65535, p)
	r = 95
	x = q - r
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + o
	y = f - q*p - r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(y)
h:
	d = 2
	goto a
c:
	if c != 165 {
		goto d
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + i
	t = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	d = i
	goto a
e:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + k
	v = 142
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
	w = c - -64
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	goto h
f:
	n = 65293
	goto g
}
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, h, c, l, i, j, n, o, k, p, q, g, r, s, f, d int32
	var e int32
	_ = l
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	c = h & 255
	if 0 <= h {
		goto c
	}
	if c&224 == 192 {
		goto d
	}
	if c&240 == 224 {
		goto e
	}
	if c&248 == 240 {
		goto f
	}
	f = a + 1
b:
	d = f
	e = 2097151
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	return e
c:
	l = base.B2i32(l1-a <= 0)
	if l1-a <= 0 {
		goto g
	}
	i = a + 1
h:
	if l1-a <= 0 {
		goto i
	}
	j = c
j:
	d = i
	e = j
	goto a
g:
	i = l1
	goto h
i:
	j = 2097151
	goto j
d:
	if l1-a < 2 {
		f = l1
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + 2
	e = c<<6&1984 | n&127
	goto a
e:
	if l1-a < 3 {
		f = l1
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	k = 127
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + 3
	e = o&k | (c<<12&61440 | p&k<<6)
	goto a
f:
	if l1-a < 4 {
		f = l1
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	g = 127
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	d = a + 4
	e = q&g | (c<<18&1835008 | r&g<<12 | s&g<<6)
	goto a
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, f, g, d, u, v, l, n, o, w, c, x, y, p int32
	var h, z, q, r, A, s, B, t, C, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[138])))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139])))
	if uint32(j) < uint32(k+l1+6) {
		goto d
	}
	h = k
e:
	if l3 == 0 {
		goto f
	}
	r = h
g:
	if l1 != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139])))
	s = A + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139]))) = s + 1
	B = 46
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(t)
	i = t
a:
	m.StepsLeft = b
	return i
d:
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[140])))
	g = l1 + (j-f)<<(uint(e)%32) + 6
	if l2 == f {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn2268(m, f, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o == 0 {
		i = e
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[138]))) = c + g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[140]))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139])))
	p = c + (y - x)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139]))) = p
	h = p
	goto e
j:
	m.StepsLeft = b - 1
	d = Fn2267(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d == 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[140])))
	n = v - l
	if n == 0 {
		c = d
		goto c
	}
	base.MemoryCopy(m, d, l, n)
	c = d
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 757952120
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139])))
	q = z + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[139]))) = q
	r = q
	goto g
h:
	base.MemoryCopy(m, r, l0, l1)
	goto i
}
func Fn2506(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, y, l, z, n, o, f, p, b, q, A, r, s, B, t int32
	var C, g, D, h, u, E, i, F, j, v, e, w, x int32
	k = *(*int32)(unsafe.Add(a, _consts[141]))
	if k == 0 {
		goto d
	}
	b = k
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(A) <= uint32(q) {
		goto f
	}
	i = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = F + i*j
	if j != 0 {
		goto h
	}
i:
	e = v
j:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	x = w
k:
	m.StepsLeft = c
	return x
b:
	m.StepsLeft = c
	return 2
d:
	m.StepsLeft = c - 1
	d = Fn2269(m, 16)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	if d != 0 {
		goto l
	}
	f = 3
m:
	if f != 0 {
		x = f
		goto k
	}
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	if p == 0 {
		goto b
	}
	b = p
	goto e
a:
	m.StepsLeft = c
	return 0
l:
	if d != 0 {
		goto n
	}
	o = 3
o:
	f = o
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	l = Fn2267(m, 240)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto p
	}
	n = 2
q:
	o = n
	goto o
p:
	n = 0
	goto q
f:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 4294967167 < uint32(s) {
		h = r
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	t = s + 128
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	g = Fn2268(m, B, t*C<<2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = g
c:
	u = 0
	if h == u {
		e = u
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = E
	goto g
h:
	base.MemoryFill(m, v, int32(0), j)
	goto i
}
func Fn2508(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l0-160) <= 2096991 {
		goto a
	}
	b = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&b)+uint32(_consts[142]))))
	c = base.B2i32(d != b)
b:
	return c
a:
	a = 2
	if base.B2i32(l0&2095104 == 55296)|base.B2i32(1114111 < uint32(l0))|(base.B2i32(uint32(l0-64976) < 32)|base.B2i32(uint32(l0-65534) < uint32(a)))|(base.B2i32(uint32(l0-131070) < uint32(a))|base.B2i32(uint32(l0-196606) < uint32(a))|(base.B2i32(uint32(l0-262142) < uint32(a))|base.B2i32(uint32(l0-327678) < uint32(a))))|(base.B2i32(uint32(l0-393214) < uint32(a))|base.B2i32(uint32(l0-458750) < uint32(a))|(base.B2i32(uint32(l0-524286) < uint32(a))|base.B2i32(uint32(l0-589822) < uint32(a)))|(base.B2i32(uint32(l0-655358) < uint32(a))|base.B2i32(uint32(l0-720894) < uint32(a))|(base.B2i32(uint32(l0-786430) < uint32(a))|base.B2i32(uint32(l0-851966) < uint32(a)))))|(base.B2i32(uint32(l0-917502) < uint32(a))|base.B2i32(uint32(l0-983038) < uint32(a))|(base.B2i32(uint32(l0-1048574) < uint32(a))|base.B2i32(uint32(l0-1114110) < uint32(a)))) != 0 {
		c = 0
		goto b
	}
	return 1
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, r, h, s, t, u, i, v, w, x, e int32
	var j, y, z, k, f, l, A, g, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _ = v, D
	n = m.G0
	c = n - 32
	m.G0 = c
	if l5 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&16 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = u
e:
	m.StepsLeft = b - 1
	v = Fn707(m, l1, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = x
f:
	j = *(*int32)(unsafe.Add(a, uint32(e-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 != 0 {
		goto g
	}
	k = 0
h:
	f = c + 16
	if l6 != 0 {
		goto i
	}
	l = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	g = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2+16, y, k, l, l4^1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn2583(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e-4))) = g
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if o == 0 {
		e = d
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8528665, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	i = h
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = z
	goto h
i:
	l = f
	goto j
k:
	if l4 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	F = Fn2583(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	m.StepsLeft = b - 1
	Fn4547(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10215564
	m.StepsLeft = b - 1
	D = Fn2583(m, l6, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, t, u, N, v, p, O, P, w, x, Q, y, e, z, q, c int32
	var f, R, A, B, r, s, C, D, S, T, E, g, F, h, G, U int32
	var V, H, I, J, K, W, i, j, k, l, n, X, d, L, Y int32
	o = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto f
	}
	p = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, p, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if x != 0 {
		y = x
		goto e
	}
	i = 0
	j = 9
	k = w
	l = p
	n = 4
c:
	m.StepsLeft = a - 1
	Fn661(m, j, k, i, n, l)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	if d != 0 {
		goto h
	}
	L = 0
i:
	m.StepsLeft = a - 1
	Fn2582(m, l0, l1, y, L, l2, l2, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	u = 1
	m.StepsLeft = a - 1
	Fn660(m, u, 2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		v = 0
		i = v
		j = u
		k = o
		l = o
		n = v
		goto c
	}
b:
	m.StepsLeft = a
	return
e:
	if t == 1 {
		d = o
		goto a
	}
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 8 {
		goto j
	}
	H = z
k:
	if H == 1 {
		d = 0
		goto a
	}
	I = 0
	J = 2
	K = *(*int32)(unsafe.Add(b, _consts[143]))
	if K == I {
		goto l
	}
	W = *(*int32)(unsafe.Add(b, uint32(K)+4))
	i = W + 16
	j = 4
	k = J
	l = e
	n = 0
	goto c
g:
	P = *(*int32)(unsafe.Add(b, uint32(p)))
	y = P
	goto e
j:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, _consts[143]))
	if c == 0 {
		d = q
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)+16))
	if f == c {
		d = q
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if R&1 != 0 {
		goto m
	}
	E = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = base.B2i32(g == c)
	if g == c {
		h = F
		goto d
	}
	if g != 0 {
		E = g
		goto n
	}
	h = F
d:
	G = h
o:
	if G != 0 {
		goto p
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	H = V
	goto k
m:
	A = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if A == 0 {
		goto q
	}
	B = A + 1
	r = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = B - 1
	C = 0
	D = base.B2i32(s != C)
	if s == C {
		h = D
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+r)))
	if T != c {
		B = s
		r = r + 4
		goto r
	}
	h = D
	goto d
q:
	G = 0
	goto o
p:
	U = *(*int32)(unsafe.Add(b, uint32(e)))
	d = U
	goto a
l:
	i = I
	j = 9
	k = J
	l = e
	n = 19
	goto c
h:
	L = d - 8
	goto i
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, h, t, i, u, d, v, j, w, x, k, y, z, A int32
	var l, n, B, C, o, D, E, F, e, G, p, H, q, r, f, I int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 1 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	y = Fn685(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		q = d
		r = 9
		f = k
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A
h:
	m.StepsLeft = b - 1
	B = m.T0[l2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn773(m, D, o, 8402371, 4, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if p&65280 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn661(m, r, f, 0, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		q = g
		r = h
		f = g
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = l
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn770(m, w, j, 8402371, 4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, n, e, f, d, c, z, g, o, h, A, i, B, C, p, D int32
	var q, r, s, E, F, j, t, k, G, l, H, I, u, J, v, w int32
	var x, K int32
	_, _ = B, H
	y = m.G0
	n = 16
	e = y - n
	m.G0 = e
	f = l1 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == d {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	switch z - 10 {
	case 0, 3:
		goto e
	default:
	}
	c = c + 1
	goto c
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto f
	}
	l = d
g:
	m.StepsLeft = b - 1
	H = Fn4905(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = l
	w = u
	x = J
h:
	if d != 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto k
	}
	i = c
l:
	m.StepsLeft = b - 1
	B = Fn4905(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = i
	r = p
	s = D
m:
	if c != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8504165, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = o + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(A) {
		q = h
		r = g
		s = o
		goto m
	}
	i = h
	goto l
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, r+s+16, f, c)
	goto o
f:
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = t + d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(G) {
		v = k
		w = j
		x = t
		goto h
	}
	l = k
	goto g
i:
	base.MemoryCopy(m, w+x+16, f, d)
	goto j
}
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, h, r, s, t, u, v, i, d, w, j, e, x, y int32
	var z, k, A, B, C, g, l, n, D, o, E, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	if l2 != 4097 {
		f = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	r = Fn3031(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn3038(m, h, l1, 4096, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		f = -1
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	m.StepsLeft = a - 1
	d = Fn1553(m, l1, v, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if 4095 <= uint32(j) {
		goto d
	}
	e = j
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		goto f
	}
g:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	k = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[139]))) = uint8(B)
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = C
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 4097
	if g == 0 {
		f = l
		goto a
	}
	n = l1 - 1 + g
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	o = D - 9
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == 0) != 0 {
		f = l
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(E)
	g = g - 1
	goto h
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	e = 4095
	goto e
f:
	base.MemoryCopy(m, l1, d+16, e)
	goto g
}
func Fn2696(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, Q, f, w, R, x, S, g, T, y, z, U, A, B, c, C int32
	var V, h, W, i, X, j, Y, k, Z, o, d, D, E, F, G, p int32
	var H, I, J, q, K, L, aa, e, N, r, s, t, u, ab, v, ac int32
	var O, ad, ae, af, ag, P, l, ah int32
	n = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	w = 1
	R = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if R != w {
		goto g
	}
	g = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T != 6 {
		goto h
	}
	A = 0
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	if B == A {
		v = A
		goto e
	}
	c = B
i:
	C = 16
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + C
	if h&3 == 0 {
		d = h
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if W == 0 {
		goto j
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		e = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		e = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		e = k
		goto c
	}
	o = c + 20
	if o&3 != 0 {
		e = o
		goto c
	}
	d = o
b:
	D = d - 5
	E = d - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	p = E + F
	H = *(*int32)(unsafe.Add(b, uint32(p)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = p
		goto k
	}
	J = G
	q = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aa != 0 {
		J = L
		q = q + K
		goto l
	}
	e = L
c:
	N = e - h
m:
	if V == N {
		v = c
		goto e
	}
	r = 9
	s = g
	t = 1
	u = C
f:
	m.StepsLeft = a - 1
	Fn661(m, r, t, 0, u, s)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[144])))
	if ac == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(b, uint32(v)+12))
	if 4096 <= uint32(ae) {
		goto o
	}
	ag = m.G0
	P = 16
	l = ag - P
	m.G0 = l
	*(*int32)(unsafe.Add(b, uint32(l))) = v + P
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8502354, l)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = l + 16
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
g:
	x = 1
	m.StepsLeft = a - 1
	Fn660(m, x, x)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		r = w
		s = n
		t = n
		u = n
		goto f
	}
a:
	m.StepsLeft = a
	return
h:
	y = 1
	m.StepsLeft = a - 1
	z = Fn678(m, g, y)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto i
	}
	r = 9
	s = g
	t = y
	u = 16
	goto f
j:
	N = 0
	goto m
n:
	O = 0
	m.StepsLeft = a - 1
	Fn6150(m, O, 2, 8510088, O)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
o:
	*(*int32)(unsafe.Add(b, uint32(f))) = 4096
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8419046, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
}
func Fn2762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, l, y, d, n, z, f, A, o, B, g, p, C, q int32
	var D, E, e, r, F, s, t, G, u, i, H, I, J, K, v, h int32
	var L, w, j int32
	x = m.G0
	c = x - 32
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[146]))) = uint8(w)
	j = w
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto g
	}
	d = l0
	n = k
h:
	switch n - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		goto k
	}
	u = d
	i = s
l:
	switch i {
	case 0:
		v = 8463158
		goto e
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn656(m, i)
	a = m.M
	b = m.StepsLeft
	h = K
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4375(m, 8404895, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = -1
	goto d
a:
	r = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145]))) = e
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[146]))) = uint8(F)
	j = 0
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto a
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	f = Fn324(m, z, c+28)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8531687, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p&64 != 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = f
		goto a
	}
	if p&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = f
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	d = l + 8
	n = y
	goto h
b:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	i = G
	goto l
e:
	h = v
	goto c
n:
	v = 8477279
	goto e
m:
	h = 8481381
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto c
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, g, j, r, s, t, e, i, c, k, u, l, v, w, n, x int32
	var y, z, d, o, p, h, A, B, f int32
	q = m.G0
	g = q - 16
	m.G0 = g
	j = l1 + 4
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = s
	i = t
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		m.G0 = g + 16
		m.StepsLeft = a
		return base.B2i32(c != 0)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if k == 0 {
		f = c
		goto a
	}
	if k == 10 {
		goto e
	}
	l = e
f:
	v = *(*int32)(unsafe.Add(b, _consts[147]))
	w = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	n = Fn85(m, l, 8461762, v, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if n == 0 {
		f = c
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn887(m, n, 536870915, g+12, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if d == -1 {
		f = c
		goto a
	}
	if 1023 < d {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = j + o<<2
	h = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(p) {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = o + 1
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	if B < d {
		goto i
	}
j:
	f = c + 1
a:
	e = e + (r<<1&8 ^ 24)
	i = i - 1
	c = f
	goto d
e:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	l = u + 8
	goto f
b:
	m.StepsLeft = a
	return 0
h:
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if d != A {
		h = h + 4
		goto g
	}
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	goto j
}
func Fn2814(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bA, ar, bB, as, at, bC, au, av, aw, ax, bD, E, ay, az, bE int32
	var y, F, G, aA, g, c, t, aB, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var k, aC, p, bN, aD, H, bO, aE, I, bP, aF, J, bQ, aG, K, bR int32
	var aH, L, bS, aI, aJ, bT, N, aK, bU, aL, aM, z, bV, O, bW, bX int32
	var u, aN, aO, bY, A, aP, aQ, P, Q, aR, h, d, v, aS, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, l, aT, q, b7, aU, R, b8, aV, S, b9 int32
	var aW, T, ca, aX, U, cb, aY, V, cc, aZ, a0, cd, W, a1, ce, a2 int32
	var a3, B, cf, X, cg, ch, a4, a5, Y, Z, a6, i, e, w, a7, ci int32
	var cj, ck, cl, cm, cn, co, cp, n, a8, r, cq, a9, aa, cr, ba, ab int32
	var cs, bb, ac, ct, bc, ad, cu, bd, ae, cv, be, bf, cw, af, bg, cx int32
	var bh, bi, C, cy, ag, cz, cA, bj, bk, ah, ai, bl, j, f, x, bm int32
	var cB, cC, cD, cE, cF, cG, cH, cI, o, bn, s, cJ, bo, aj, cK, bp int32
	var ak, cL, bq, al, cM, br, am, cN, bs, an, cO, bt, bu, cP, ao, bv int32
	var cQ, bw, bx, D, cR, ap, cS, cT, by, cU, cV, cW, cX, bz, cY int32
	aq = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bA != aq {
		goto J
	}
	at = l0 + 48
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bC == 7 {
		goto K
	}
	au = 1
	av = 9
	aw = at
	ax = 6
L:
	m.StepsLeft = b - 1
	Fn661(m, av, au, 0, ax, aw)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b
	return
K:
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	ay = *(*int32)(unsafe.Add(a, _consts[149]))
	if ay == 0 {
		goto M
	}
	y = ay
N:
	F = 8461762
	G = 6
	aA = 0
	g = 5381
	c = aA
	t = aA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = G + t
	if 8 <= uint32(aB) {
		goto P
	}
	p = F - t
	switch aB - 1 {
	case 0:
		goto Q
	case 1:
		aH = g
		L = p
		goto h
	case 2:
		goto R
	case 3:
		aF = g
		J = p
		goto i
	case 4:
		goto S
	case 5:
		aD = g
		H = p
		goto j
	case 6:
		goto T
	default:
		N = g
	}
U:
	aK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aL = aK + (bU|N)<<2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto W
	}
	z = aM + aK
	bV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bV != N|-2147483648 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if O == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bW != G {
		goto b
	}
	m.StepsLeft = b - 1
	bX = Fn6380(m, O+16, F, G)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		u = z
		goto k
	}
b:
	aL = z + 12
	goto V
J:
	ar = 1
	m.StepsLeft = b - 1
	Fn660(m, ar, ar)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		as = 0
		au = as
		av = aq
		aw = 0
		ax = as
		goto L
	}
a:
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	az = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = az
	y = az
	goto N
c:
	m.StepsLeft = b - 1
	cV = Fn2806(m, y, E)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != -1 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
Z:
	if u == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aN == 10 {
		goto aa
	}
	A = u
	aP = aN
ab:
	if aP != 7 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	P = 8491990
	Q = 10
	aR = 0
	h = 5381
	d = aR
	v = aR
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = Q + v
	if 8 <= uint32(aS) {
		goto ad
	}
	q = P - v
	switch aS - 1 {
	case 0:
		goto ae
	case 1:
		aY = h
		V = q
		goto l
	case 2:
		goto af
	case 3:
		aW = h
		T = q
		goto m
	case 4:
		goto ag
	case 5:
		aU = h
		R = q
		goto n
	case 6:
		goto ah
	default:
		W = h
	}
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	a2 = a1 + (ce|W)<<2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == -1 {
		goto ak
	}
	B = a3 + a1
	cf = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cf != W|-2147483648 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if cg != Q {
		goto d
	}
	m.StepsLeft = b - 1
	ch = Fn6380(m, X+16, P, Q)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		a4 = B
		goto o
	}
d:
	a2 = B + 12
	goto aj
P:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	k = 33
	aC = 8
	g = bF + (bG+(bH+(bI+(bJ+(bK+(bL+(bM+g*k)*k)*k)*k)*k)*k)*k)*k
	c = c + aC
	t = t - aC
	goto O
p:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	N = bT + aI*33
	goto U
h:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aI = bS + aH*33
	aJ = L + 1
	goto p
q:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aH = bR + aG*33
	L = K + 1
	goto h
i:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aG = bQ + aF*33
	K = J + 1
	goto q
r:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aF = bP + aE*33
	J = I + 1
	goto i
j:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aE = bO + aD*33
	I = H + 1
	goto r
T:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	aD = bN + g*33
	H = F - t + 1
	goto j
Q:
	aI = g
	aJ = p
	goto p
R:
	aG = g
	K = p
	goto q
S:
	aE = g
	I = p
	goto r
k:
	goto Z
W:
	u = 0
	goto k
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	A = aO + 8
	aP = bY
	goto ab
e:
	m.StepsLeft = b - 1
	Fn4375(m, 8398078, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b
	return
al:
	if a4 != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = 8482320
	Z = 11
	a6 = 0
	i = 5381
	e = a6
	w = a6
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = Z + w
	if 8 <= uint32(a7) {
		goto an
	}
	r = Y - w
	switch a7 - 1 {
	case 0:
		goto ao
	case 1:
		bd = i
		ae = r
		goto s
	case 2:
		goto ap
	case 3:
		bb = i
		ac = r
		goto t
	case 4:
		goto aq
	case 5:
		a9 = i
		aa = r
		goto u
	case 6:
		goto ar
	default:
		af = i
	}
as:
	bg = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	bh = bg + (cx|af)<<2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == -1 {
		goto au
	}
	C = bi + bg
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cy != af|-2147483648 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ag == 0 {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cz != Z {
		goto f
	}
	m.StepsLeft = b - 1
	cA = Fn6380(m, ag+16, Y, Z)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		bj = C
		goto v
	}
f:
	bh = C + 12
	goto at
ad:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))))
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))))
	l = 33
	aT = 8
	h = bZ + (b0+(b1+(b2+(b3+(b4+(b5+(b6+h*l)*l)*l)*l)*l)*l)*l)*l
	d = d + aT
	v = v - aT
	goto ac
w:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	W = cd + aZ*33
	goto ai
l:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aZ = cc + aY*33
	a0 = V + 1
	goto w
x:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aY = cb + aX*33
	V = U + 1
	goto l
m:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aX = ca + aW*33
	U = T + 1
	goto x
y:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aW = b9 + aV*33
	T = S + 1
	goto m
n:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aV = b8 + aU*33
	S = R + 1
	goto y
ah:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))))
	aU = b7 + h*33
	R = P - v + 1
	goto n
ae:
	aZ = h
	a0 = q
	goto w
af:
	aX = h
	U = q
	goto x
ag:
	aV = h
	S = q
	goto y
o:
	goto al
ak:
	a4 = 0
	goto o
av:
	if bj != 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = 8440175
	ai = 13
	bl = 0
	j = 5381
	f = bl
	x = bl
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = ai + x
	if 8 <= uint32(bm) {
		goto ax
	}
	s = ah - x
	switch bm - 1 {
	case 0:
		goto ay
	case 1:
		bs = j
		an = s
		goto z
	case 2:
		goto az
	case 3:
		bq = j
		al = s
		goto A
	case 4:
		goto aA
	case 5:
		bo = j
		aj = s
		goto B
	case 6:
		goto aB
	default:
		ao = j
	}
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bw = bv + (cQ|ao)<<2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx == -1 {
		goto aE
	}
	D = bx + bv
	cR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cR != ao|-2147483648 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ap == 0 {
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cS != ai {
		goto g
	}
	m.StepsLeft = b - 1
	cT = Fn6380(m, ap+16, ah, ai)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		by = D
		goto C
	}
g:
	bw = D + 12
	goto aD
an:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))))
	cm = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))))
	n = 33
	a8 = 8
	i = ci + (cj+(ck+(cl+(cm+(cn+(co+(cp+i*n)*n)*n)*n)*n)*n)*n)*n
	e = e + a8
	w = w - a8
	goto am
D:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	af = cw + be*33
	goto as
s:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	be = cv + bd*33
	bf = ae + 1
	goto D
E:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bd = cu + bc*33
	ae = ad + 1
	goto s
t:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bc = ct + bb*33
	ad = ac + 1
	goto E
F:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bb = cs + ba*33
	ac = ab + 1
	goto t
u:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ba = cr + a9*33
	ab = aa + 1
	goto F
ar:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))))
	a9 = cq + i*33
	aa = Y - w + 1
	goto u
ao:
	be = i
	bf = r
	goto D
ap:
	bc = i
	ad = r
	goto E
aq:
	ba = i
	ab = r
	goto F
v:
	goto av
au:
	bj = 0
	goto v
aF:
	if by == 0 {
		goto c
	}
	goto e
ax:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[174]))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[176]))))
	cE = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))))
	o = 33
	bn = 8
	j = cB + (cC+(cD+(cE+(cF+(cG+(cH+(cI+j*o)*o)*o)*o)*o)*o)*o)*o
	f = f + bn
	x = x - bn
	goto aw
G:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	ao = cP + bt*33
	goto aC
z:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bt = cO + bs*33
	bu = an + 1
	goto G
H:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bs = cN + br*33
	an = am + 1
	goto z
A:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	br = cM + bq*33
	am = al + 1
	goto H
I:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bq = cL + bp*33
	al = ak + 1
	goto A
B:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bp = cK + bo*33
	ak = aj + 1
	goto I
aB:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))))
	bo = cJ + j*33
	aj = ah - x + 1
	goto B
ay:
	bt = j
	bu = s
	goto G
az:
	br = j
	am = s
	goto H
aA:
	bp = j
	ak = s
	goto I
C:
	goto aF
aE:
	by = 0
	goto C
X:
	cX = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = cX
	bz = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cY + 1
	goto Y
}
func Fn2827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, f, w, g, h, x, y, d, z, A, B, C, i, j, k int32
	var l, n, o, p, D, q, r, E, c, s, F, G, H, I, t int32
	var u int64
	e = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != e {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	if i != 0 {
		goto f
	}
	j = 9
g:
	if i != 0 {
		goto h
	}
	k = 14
i:
	l = k
	n = j
	o = h
	p = 1
j:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	s = 8
	m.StepsLeft = b - 1
	F = Fn3032(m, q, s, r, c+s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2961(m, q, 8446218, 2, 1, 56, 8446178, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = r
l:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn660(m, f, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, _consts[147]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = H
	goto l
}
func Fn2829(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, y, j, k, l, n, o, p, q, r, z, c, e, A int32
	var B, C, s, D, E, F, G, H, I, J, K, t, u, L, f, N int32
	var v, O, P, Q, g, R, w, x int32
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	if h == 1 {
		c = d
		goto b
	}
	k = l0 - -64
	l = 9
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if n == l {
		goto f
	}
	if n == 1 {
		c = d
		goto b
	}
	o = k
	p = 15
	q = l
	r = 2
g:
	m.StepsLeft = a - 1
	Fn661(m, q, r, 0, p, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch A - 6 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	m.StepsLeft = a - 1
	F = Fn4566(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
h:
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(b, _consts[149]))
	if t != 0 {
		f = t
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[149])) = u
	f = u
d:
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	v = 0
	m.StepsLeft = a - 1
	O = Fn3058(m, N+16, v, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2954(m, f)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = O
k:
	if g != 0 {
		goto l
	}
	x = 2
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
c:
	m.StepsLeft = a
	return
e:
	i = 1
	m.StepsLeft = a - 1
	Fn660(m, i, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		j = 0
		o = j
		p = d
		q = i
		r = j
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	c = k
	goto b
i:
	B = *(*int32)(unsafe.Add(b, _consts[147]))
	C = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	s = Fn85(m, e, 8461762, B, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(s)+40))
	g = E
	goto k
j:
	I = *(*int32)(unsafe.Add(b, _consts[182]))
	m.StepsLeft = a - 1
	J = Fn84(m, c, 8398808, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
	goto d
l:
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if R != 0 {
		goto n
	}
	w = 3
o:
	x = w
	goto m
n:
	w = 2
	goto o
}
func Fn2831(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, e, h, D, i, E, j, k, F, G, f, H, I, J, K, l int32
	var n, o, p, q, r, s, L, c, N, t, u, O, P, v, w, Q int32
	var R, S, x, T, U, V, W, X, d, y, z, Y, Z, g, A, B int32
	_ = T
	C = m.G0
	e = C - 16
	m.G0 = e
	h = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D != h {
		goto f
	}
	k = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 9 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, _consts[48]))
	if l != 0 {
		goto i
	}
	n = 9
j:
	if l != 0 {
		goto k
	}
	o = 14
l:
	p = o
	q = k
	r = n
	s = 1
m:
	m.StepsLeft = a - 1
	Fn661(m, r, s, 0, p, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 536870915
	u = 0
	m.StepsLeft = a - 1
	O = Fn887(m, c, t, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		x = t
		goto e
	}
	v = 536870913
	w = 0
	m.StepsLeft = a - 1
	Q = Fn887(m, c, v, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		x = v
		goto e
	}
	m.StepsLeft = a - 1
	Fn2956(m, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
f:
	i = 1
	m.StepsLeft = a - 1
	Fn660(m, i, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		j = 0
		p = j
		q = 0
		r = h
		s = j
		goto m
	}
a:
	m.StepsLeft = a
	return
g:
	G = *(*int32)(unsafe.Add(b, _consts[147]))
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if G == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, _consts[148]))
	J = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if I == J {
		goto d
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	n = 1
	goto j
k:
	o = 0
	goto l
e:
	m.StepsLeft = a - 1
	T = Fn887(m, c, x, e+12, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2956(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(e)+12))
	X = m.G0
	d = X - 32
	m.G0 = d
	m.StepsLeft = a - 1
	y = Fn6235(m, W, d+8)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		g = y
		goto b
	}
	z = 59
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if Y != 2 {
		g = z
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if Z&36 != 0 {
		g = z
		goto b
	}
	A = 1
n:
	m.G0 = d + 32
	if A != 0 {
		goto o
	}
	B = 2
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = B
	goto c
b:
	*(*int32)(unsafe.Add(b, _consts[83])) = g
	A = 0
	goto n
o:
	B = 3
	goto p
}
func Fn2843(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, N, c, r, O, s, P, k, Q, R, t, u, S, v, w, x int32
	var y, T, l, z, A, U, V, W, h, X, i, Y, B, j, Z, n int32
	var d, C, D, E, F, o, G, H, I, p, J, K, aa, f, e, g int32
	var ab, L, ac int32
	q = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	r = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != r {
		goto f
	}
	k = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Q == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn678(m, k, t)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto e
	}
	v = k
	w = 9
	x = t
	y = 4
h:
	m.StepsLeft = a - 1
	Fn661(m, w, x, 0, y, v)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = a
	return
e:
	z = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if z != 4 {
		goto i
	}
	A = 1
j:
	m.StepsLeft = a - 1
	U = Fn6275(m, A, l+16, c, 40)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto k
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		goto l
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if X == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Y == 0 {
		f = i
		goto c
	}
	B = 3
	j = c + B
	if j&B == 0 {
		d = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Z == 0 {
		f = j
		goto c
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	d = n
b:
	C = d - 5
	D = d - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	o = D + E
	G = *(*int32)(unsafe.Add(b, uint32(o)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = o
		goto m
	}
	I = F
	p = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa != 0 {
		I = K
		p = p + J
		goto n
	}
	f = K
c:
	e = f - c
o:
	m.StepsLeft = a - 1
	g = Fn4873(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	L = g + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(e+L))) = uint8(ac)
	goto d
f:
	s = 1
	m.StepsLeft = a - 1
	Fn660(m, s, s)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		v = q
		w = r
		x = q
		y = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
g:
	R = *(*int32)(unsafe.Add(b, uint32(k)))
	l = R
	goto e
i:
	if z == 16 {
		A = 2
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
l:
	e = 0
	goto o
p:
	base.MemoryCopy(m, L, c, e)
	goto q
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, B, X, Y, Z, aa, ab, ac, ad, ae, e, k, af, ag, C, h int32
	var ah, ai, l, aj, ak, D, i, E, al, F, G, f, H, am, I, J int32
	var g, K, L, an, ao, ap, n, o, N, aq, O, ar, as, at, P, au int32
	var Q, av, j, p, q, r, aw, ax, ay, az, aA, aB, s, t, u, aC int32
	var R, v, w, x, S, T, U, y, V, z, aD, aE, aF, aG, W, aH int32
	var A, aI, b int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == d {
		goto g
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != Z {
		b = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != ab {
		b = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != ad {
		b = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == ae {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto i
	}
	h = e
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 0 {
		goto k
	}
	i = 0
l:
	E = 1
	if h != 0 {
		goto m
	}
	G = E
	f = ah
	H = e
n:
	if i != 0 {
		goto o
	}
	J = E
	g = ai
	K = e
p:
	if f == g {
		p = 1
		goto d
	}
	if J&((H|K)&G) == 0 {
		j = e
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L != an {
		j = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao != ap {
		j = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n != o {
		goto q
	}
r:
	if L == 2 {
		goto s
	}
	if h != 0 {
		goto t
	}
	P = f + 56
u:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if i != 0 {
		goto v
	}
	Q = g + 56
w:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = base.B2i32(au == av)
c:
	p = j
d:
	if p != 0 {
		goto b
	}
	b = d
a:
	m.StepsLeft = c
	return b
b:
	W = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aH != W {
		b = W
		goto a
	}
	A = 0
	m.StepsLeft = c - 1
	Fn4371(m, A, 8501681, A)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto x
	}
	b = A
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aw&4 == 0 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if ax&4 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay != az {
		b = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aA != aB {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != aC {
		b = d
		goto a
	}
	R = 16
	v = 0
	if u == v {
		z = v
		goto f
	}
	w = s + R
	x = t + R
	S = u
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T == U {
		goto A
	}
	z = T - U
f:
	if z == 0 {
		goto b
	}
	b = d
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X == 0 {
		goto y
	}
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = *(*int32)(unsafe.Add(a, _consts[183]))
	if af == ag {
		goto B
	}
	C = 0
C:
	h = C
	goto j
B:
	C = k
	goto C
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[183]))
	if aj == ak {
		goto D
	}
	D = 0
E:
	i = D
	goto l
D:
	D = l
	goto E
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	F = int32(uint32(al) >> 7)
	G = F
	f = h + 48
	H = F
	goto n
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	I = int32(uint32(am) >> 7)
	J = I
	g = i + 48
	K = I
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if N != aq {
		j = e
		goto c
	}
	O = 16
	m.StepsLeft = c - 1
	ar = Fn6380(m, n+O, o+O, N)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		j = e
		goto c
	}
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)+68))
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	p = base.B2i32(as == at)
	goto d
t:
	P = h + 212
	goto u
v:
	Q = i + 212
	goto w
e:
	if q != r {
		b = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aD != aE {
		b = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF != aG {
		b = d
		goto a
	}
	goto b
A:
	y = 1
	V = S - y
	if V != 0 {
		w = w + y
		x = x + y
		S = V
		goto z
	}
	z = v
	goto f
x:
	m.StepsLeft = c
	return 0
}
func Fn2895(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, P, d, u, Q, v, R, h, S, w, x, T, U, c, y, V int32
	var f, W, i, X, j, Y, k, Z, n, e, z, A, B, C, o, D int32
	var E, F, p, G, H, aa, g, I, q, r, s, t, ab, ac, ad, ae int32
	var af, J, K, L, N, O, ag, ah, ai, aj int32
	l = 0
	P = m.G0
	d = P - 4208
	m.G0 = d
	u = 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != u {
		goto f
	}
	h = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S != 6 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(h)))
	c = U
h:
	y = 16
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = c + y
	if f&3 == 0 {
		e = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if W == 0 {
		goto i
	}
	i = c + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		g = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		g = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		g = k
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	e = n
b:
	z = e - 5
	A = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto j
	}
	F = C
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa != 0 {
		F = H
		p = p + G
		goto k
	}
	g = H
c:
	I = g - f
l:
	if V == I {
		goto m
	}
	q = 9
	r = h
	s = 1
	t = y
e:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = d + 4208
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	ac = Fn1384(m, f, d+16)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	ae = Fn1387(m, d+16)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = 52
	J = *(*int32)(unsafe.Add(b, _consts[83]))
	K = *(*int32)(unsafe.Add(b, _consts[184]))
	if K == 0 {
		goto p
	}
	N = K
q:
	if uint32(J) <= 76 {
		goto r
	}
	O = 0
s:
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(O<<1)+uint32(_consts[185]))))
	ah = *(*int32)(unsafe.Add(b, uint32(N)+20))
	m.StepsLeft = a - 1
	ai = Fn6301(m, ag+10453308, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
f:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		q = u
		r = l
		s = l
		t = l
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, h, w)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto h
	}
	q = 9
	r = h
	s = w
	t = 16
	goto e
i:
	I = 0
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
p:
	L = 28076628
	*(*int32)(unsafe.Add(b, _consts[184])) = L
	N = L
	goto q
r:
	O = J
	goto s
}
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, P, d, u, Q, v, R, h, S, w, x, T, U, c, y, V int32
	var f, W, i, X, j, Y, k, Z, n, e, z, A, B, C, o, D int32
	var E, F, p, G, H, aa, g, I, q, r, s, t, ab, ac, ad, ae int32
	var af, J, K, L, N, O, ag, ah, ai, aj int32
	l = 0
	P = m.G0
	d = P - 4208
	m.G0 = d
	u = 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != u {
		goto f
	}
	h = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S != 6 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(h)))
	c = U
h:
	y = 16
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = c + y
	if f&3 == 0 {
		e = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if W == 0 {
		goto i
	}
	i = c + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		g = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		g = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		g = k
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	e = n
b:
	z = e - 5
	A = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto j
	}
	F = C
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa != 0 {
		F = H
		p = p + G
		goto k
	}
	g = H
c:
	I = g - f
l:
	if V == I {
		goto m
	}
	q = 9
	r = h
	s = 1
	t = y
e:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = d + 4208
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	ac = Fn1384(m, f, d+16)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	ae = Fn1387(m, d+16)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = 52
	J = *(*int32)(unsafe.Add(b, _consts[83]))
	K = *(*int32)(unsafe.Add(b, _consts[184]))
	if K == 0 {
		goto p
	}
	N = K
q:
	if uint32(J) <= 76 {
		goto r
	}
	O = 0
s:
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(O<<1)+uint32(_consts[185]))))
	ah = *(*int32)(unsafe.Add(b, uint32(N)+20))
	m.StepsLeft = a - 1
	ai = Fn6301(m, ag+10453308, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
f:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		q = u
		r = l
		s = l
		t = l
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, h, w)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto h
	}
	q = 9
	r = h
	s = w
	t = 16
	goto e
i:
	I = 0
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
p:
	L = 28076628
	*(*int32)(unsafe.Add(b, _consts[184])) = L
	N = L
	goto q
r:
	O = J
	goto s
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, h, i, j, k, z, A, l, n, B, o, p, C int32
	var D, e, E, q, r, s, t, F, G, H, I, f, J, g, u, v int32
	var K, L, N int32
	var O, w int64
	_ = E
	m.StepsLeft = b - 1
	d = Fn2926(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y < 0 {
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|i&16 != 0 {
		goto d
	}
	j = h
e:
	if j == 0 {
		goto f
	}
	p = h
g:
	if p != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = D & 61440
	E = base.B2i32(e == 4096)
	if e == 4096 {
		goto h
	}
	q = 0
i:
	r = 0
	if e != 8192 {
		goto j
	}
	s = r
k:
	if e == 4096 {
		goto l
	}
	t = s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C&-35 | q | t
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F&32 == 0 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = m.G0
	f = I - 16
	m.G0 = f
	m.StepsLeft = b - 1
	J = m.Wasi_snapshot_preview1.Fd_tell(m, H, f+8)
	a = m.M
	b = m.StepsLeft
	g = J & 65535
	if g != 0 {
		goto p
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	w = O
q:
	m.G0 = f + 16
	v = base.I32_wrap_i64(w)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = v
	if v != -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[83]))
	if K != 70 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = L | 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N & -33
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
d:
	j = i & 4
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = A
s:
	m.StepsLeft = b - 1
	n = Fn6224(m, l, c+32)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto t
	}
	o = 4
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B&-5 | o
	p = n
	goto g
r:
	m.StepsLeft = b - 1
	z = Fn6348(m, k)
	a = m.M
	b = m.StepsLeft
	l = z
	goto s
t:
	o = 0
	goto u
h:
	q = 2
	goto i
j:
	s = 32
	goto k
l:
	t = r
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = -1
	G = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = G | 1
	m.StepsLeft = b
	return d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	m.StepsLeft = b
	return d
p:
	if g == 76 {
		goto v
	}
	u = g
w:
	*(*int32)(unsafe.Add(a, _consts[83])) = u
	w = -1
	goto q
v:
	u = 70
	goto w
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, g, w, h, x, i, j, k, y, z, A, c, B, C, D int32
	var E, l, n, F, o, p, q, r, G, s, t int32
	var H, e, f, u int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v&32 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= i {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	z = Fn6357(m, y, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C&128 != 0 {
		goto e
	}
	n = 1
f:
	m.StepsLeft = b - 1
	e = m.T0[B].(func(*base.Module, int32, int64, int32) int64)(m, c, 0, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e < 0 {
		u = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p == 0 {
		f = e
		goto h
	}
	q = p
	r = 20
i:
	G = *(*int32)(unsafe.Add(a, uint32(r+c)))
	f = e + base.I64_extend_i32_s(G-q)
h:
	if f < 2147483648 {
		u = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 61
	s = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = z
k:
	m.StepsLeft = b
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if g != 0 {
		goto l
	}
	h = 0
m:
	m.StepsLeft = b - 1
	Fn2960(m, 0, h, 8, 2, 1, 6, 8461347, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = w
	goto m
a:
	m.StepsLeft = b
	return 0
d:
	j = -1
	m.StepsLeft = b - 1
	H = Fn6230(m, i, base.I64_extend_i32_s(l1), l2)
	a = m.M
	b = m.StepsLeft
	k = base.I32_wrap_i64(H)
	if k == j {
		t = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	m.StepsLeft = b
	return 0
b:
	s = base.I32_wrap_i64(u)
	goto j
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == E {
		goto n
	}
	l = 2
o:
	n = l
	goto f
n:
	l = 1
	goto o
g:
	q = o
	r = 4
	goto i
}
func Fn2970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, k, w, l, x, y, e, z, A, B, C, n, o, p int32
	var q, f, r, D, E, s, F, G, H, I, t, u, J, K, g, h int32
	var i, j, L int32
	d = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto d
	}
	l = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto e
	}
f:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if o != 0 {
		goto g
	}
	p = 9
h:
	if o != 0 {
		goto i
	}
	q = 14
j:
	g = p
	h = l
	i = n
	j = q
b:
	m.StepsLeft = b - 1
	Fn661(m, g, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		g = 1
		h = d
		i = d
		j = d
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto l
	}
	s = 2
	m.StepsLeft = b - 1
	F = Fn685(m, f, c+12, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = 9
		h = f
		i = s
		j = d
		goto b
	}
m:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 2
	if k != t {
		goto n
	}
	u = 0
o:
	m.StepsLeft = b - 1
	Fn2969(m, r, I, t, u, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2956(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
e:
	y = *(*int32)(unsafe.Add(a, _consts[147]))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto c
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	p = n
	goto h
i:
	q = 0
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	goto m
n:
	u = l0 + 80
	goto o
}
func Fn2978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, j, A, k, l, B, C, e, D, E, F, G, n, o, p int32
	var q, r, s, t, H, c, I, u, J, f, v, g, w, K, d, h int32
	var L, N, x, O, P, Q, R, S, y int32
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != i {
		goto d
	}
	l = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if n != 0 {
		goto g
	}
	o = 9
h:
	if n != 0 {
		goto i
	}
	p = 14
j:
	q = p
	r = o
	s = l
	t = 1
k:
	m.StepsLeft = b - 1
	Fn661(m, r, t, 0, q, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if I&128 != 0 {
		goto l
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if v == f {
		d = f
		h = 1
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if g == 0 {
		d = f
		h = 1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	d = g
	h = 0
c:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if N&1 != 0 {
		goto m
	}
	x = 67
n:
	m.StepsLeft = b - 1
	O = Fn3023(m, c, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
p:
	if O != 0 {
		goto q
	}
	y = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		q = k
		r = i
		s = 0
		t = k
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[147]))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[148]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == F {
		goto b
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
g:
	o = 1
	goto h
i:
	p = 0
	goto j
l:
	u = 0
	m.StepsLeft = b - 1
	Fn6150(m, u, 2, 8507068, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
m:
	x = 83
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn77(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
q:
	y = 2
	goto r
}
func Fn3012(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, af, c, E, ag, F, ah, l, ai, G, H, aj, ak, d, I, al int32
	var h, am, n, an, o, ao, p, ap, u, e, J, K, L, N, v, O int32
	var P, Q, w, R, S, aq, i, T, x, y, z, A, ar, as, at, au int32
	var av, aw, q, ax, r, ay, U, s, az, B, f, V, W, X, Y, C int32
	var Z, aa, ab, D, ac, ad, aA, j, g, k, aB, ae, aC int32
	t = 0
	af = m.G0
	c = af - 4096
	m.G0 = c
	E = 1
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ag != E {
		goto h
	}
	l = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ai != 6 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l)))
	d = ak
j:
	I = 16
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = d + I
	if h&3 == 0 {
		e = h
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if am == 0 {
		goto k
	}
	n = d + 17
	if n&3 == 0 {
		e = n
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if an == 0 {
		i = n
		goto c
	}
	o = d + 18
	if o&3 == 0 {
		e = o
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ao == 0 {
		i = o
		goto c
	}
	p = d + 19
	if p&3 == 0 {
		e = p
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ap == 0 {
		i = p
		goto c
	}
	u = d + 20
	if u&3 != 0 {
		i = u
		goto c
	}
	e = u
b:
	J = e - 5
	K = e - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	v = K + L
	O = *(*int32)(unsafe.Add(b, uint32(v)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = v
		goto l
	}
	Q = N
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aq != 0 {
		Q = S
		w = w + R
		goto m
	}
	i = S
c:
	T = i - h
n:
	if al == T {
		goto o
	}
	x = 9
	y = l
	z = 1
	A = I
g:
	m.StepsLeft = a - 1
	Fn661(m, x, z, 0, A, y)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	as = Fn1382(m, h, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
h:
	F = 1
	m.StepsLeft = a - 1
	Fn660(m, F, F)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		x = E
		y = t
		z = t
		A = t
		goto g
	}
a:
	m.StepsLeft = a
	return
i:
	G = 1
	m.StepsLeft = a - 1
	H = Fn678(m, l, G)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H != 0 {
		d = H
		goto j
	}
	x = 9
	y = l
	z = G
	A = 16
	goto g
k:
	T = 0
	goto n
p:
	m.StepsLeft = a - 1
	au = Fn1387(m, c)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto q
	}
	if c&3 == 0 {
		f = c
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aw == 0 {
		goto r
	}
	q = c + 1
	if q&3 == 0 {
		f = q
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ax == 0 {
		j = q
		goto e
	}
	r = c + 2
	if r&3 == 0 {
		f = r
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ay == 0 {
		j = r
		goto e
	}
	U = 3
	s = c + U
	if s&U == 0 {
		f = s
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if az == 0 {
		j = s
		goto e
	}
	B = c + 4
	if B&3 != 0 {
		j = B
		goto e
	}
	f = B
d:
	V = f - 5
	W = f - 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 4
	Y = V + X
	C = W + X
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = C
		goto s
	}
	ab = Y
	D = C
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 1
	ad = ab + ac
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aA != 0 {
		ab = ad
		D = D + ac
		goto t
	}
	j = ad
e:
	g = j - c
u:
	m.StepsLeft = a - 1
	k = Fn4873(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	ae = k + 16
	if g != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	aC = 0
	*(*uint8)(unsafe.Add(b, uint32(g+ae))) = uint8(aC)
	goto f
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
r:
	g = 0
	goto u
v:
	base.MemoryCopy(m, ae, c, g)
	goto w
}
func Fn3030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, g, d, j, k, l, n, o, e, p, q, f, r, h, s int32
	var t int32
	m.StepsLeft = b - 1
	c = Fn4884(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	m.StepsLeft = b - 1
	d = Fn3029(m, l0, g, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(l)
	if uint32(int32(uint32(l1)>>1)) <= uint32(d) {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4877(m, c, 1, d, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = q & -513
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	f = Fn4873(m, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = d + 1
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return f
f:
	base.MemoryCopy(m, f+16, g, h)
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t - 1
	goto i
}
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, w, x, y, z, g, A, j, B, k, e int32
	var f, n, C, D, c, E, o, p, F, q, l, h, i, G, H, I int32
	var J, K int32
	_ = x
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		g = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if s&1 != 0 {
		g = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if t == u {
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, 0, l0+104)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = z
b:
	if g == 9230104 {
		goto d
	}
	j = l2
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	k = l1
	e = l2
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto g
	}
	p = f
h:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (F^B)&8 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l, 8, i, i, i, G, H, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return p
c:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	j = A
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = K + c
	k = k + c
	e = e - c
	f = f + c
	goto f
g:
	if uint32(j) < uint32(e) {
		goto j
	}
	n = e
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if 0 < c {
		goto i
	}
	if f != 0 {
		goto l
	}
	o = c
m:
	p = o
	goto h
j:
	n = j
	goto k
l:
	o = f
	goto m
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, l, f, aW, Z, aX, aY, aZ, a0, s, a1, t, a2, u, a3, aa int32
	var v, a4, F, g, ab, ac, ad, ae, G, af, ag, ah, H, ai, aj, a5 int32
	var n, w, ak, c, I, o, d, al, a6, a7, a8, a9, ba, bb, bc, bd int32
	var e, am, h, be, an, J, bf, ao, K, bg, ap, L, bh, aq, N, bi int32
	var ar, O, bj, as, at, bk, P, au, bl, av, aw, x, bm, Q, bn, bo int32
	var R, bp, bq, br, bs, y, bt, z, bu, ax, A, bv, S, i, ay, az int32
	var aA, aB, T, aC, aD, aE, U, aF, aG, bw, p, aH, bx, by, q, bz int32
	var bA, B, bB, aI, bC, j, bD, aJ, bE, bF, bG, bH, V, bI, C, bJ int32
	var D, bK, aK, E, bL, W, k, aL, aM, aN, aO, X, aP, aQ, aR, Y int32
	var aS, aT, bM, r, aU, bN, bO int32
	_ = bN
	aV = m.G0
	l = aV - 16
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aW) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Z = Fn4433(m, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aY&64 != 0 {
		s = Z
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = a0
i:
	if l1&3 == 0 {
		g = l1
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a1 == 0 {
		goto s
	}
	t = l1 + 1
	if t&3 == 0 {
		g = t
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a2 == 0 {
		n = t
		goto c
	}
	u = l1 + 2
	if u&3 == 0 {
		g = u
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a3 == 0 {
		n = u
		goto c
	}
	aa = 3
	v = l1 + aa
	if v&aa == 0 {
		g = v
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a4 == 0 {
		n = v
		goto c
	}
	F = l1 + 4
	if F&3 != 0 {
		n = F
		goto c
	}
	g = F
b:
	ab = g - 5
	ac = g - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	G = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = G
		goto t
	}
	ah = ae
	H = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a5 != 0 {
		ah = aj
		H = H + ai
		goto u
	}
	n = aj
c:
	w = n - l1
v:
	ak = 0
	c = 5381
	I = ak
	o = ak
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + I
	al = w + o
	if 8 <= uint32(al) {
		goto x
	}
	h = l1 - o
	switch al - 1 {
	case 0:
		goto y
	case 1:
		ar = c
		O = h
		goto j
	case 2:
		goto z
	case 3:
		ap = c
		L = h
		goto k
	case 4:
		goto A
	case 5:
		an = c
		J = h
		goto l
	case 6:
		goto B
	default:
		P = c
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = au + (bl|P)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == -1 {
		goto E
	}
	x = aw + au
	bm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bm != P|-2147483648 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bn != w {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn6380(m, Q+16, l1, w)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		R = x
		goto m
	}
h:
	av = x + 12
	goto D
r:
	s = f
	goto i
a:
	m.StepsLeft = b
	return
s:
	w = 0
	goto v
F:
	if R == 0 {
		goto G
	}
	q = R
H:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bz == 10 {
		goto I
	}
	B = l3
J:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bB != 0 {
		goto K
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bD) < 2 {
		goto M
	}
	m.StepsLeft = b - 1
	aJ = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bF&64 != 0 {
		V = aJ
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bG - 1
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	V = bH
n:
	if l2&3 == 0 {
		k = l2
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bI == 0 {
		goto N
	}
	C = l2 + 1
	if C&3 == 0 {
		k = C
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bJ == 0 {
		r = C
		goto e
	}
	D = l2 + 2
	if D&3 == 0 {
		k = D
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bK == 0 {
		r = D
		goto e
	}
	aK = 3
	E = l2 + aK
	if E&aK == 0 {
		k = E
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bL == 0 {
		r = E
		goto e
	}
	W = l2 + 4
	if W&3 != 0 {
		r = W
		goto e
	}
	k = W
d:
	aL = k - 5
	aM = k - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 4
	aO = aL + aN
	X = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = X
		goto O
	}
	aR = aO
	Y = X
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	aT = aR + aS
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bM != 0 {
		aR = aT
		Y = Y + aS
		goto P
	}
	r = aT
e:
	aU = r - l2
Q:
	m.StepsLeft = b - 1
	bN = Fn4444(m, V, l2, aU, B)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.G0 = l + 16
	m.StepsLeft = b
	return
x:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	am = 8
	c = a6 + (a7+(a8+(a9+(ba+(bb+(bc+(bd+c*e)*e)*e)*e)*e)*e)*e)*e
	I = I + am
	o = o - am
	goto w
o:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	P = bk + as*33
	goto C
j:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	as = bj + ar*33
	at = O + 1
	goto o
p:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ar = bi + aq*33
	O = N + 1
	goto j
k:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aq = bh + ap*33
	N = L + 1
	goto p
q:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ap = bg + ao*33
	L = K + 1
	goto k
l:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ao = bf + an*33
	K = J + 1
	goto q
B:
	be = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	an = be + c*33
	J = l1 - o + 1
	goto l
y:
	as = c
	at = h
	goto o
z:
	aq = c
	N = h
	goto p
A:
	ao = c
	K = h
	goto q
m:
	goto F
E:
	R = 0
	goto m
G:
	m.StepsLeft = b - 1
	bp = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&3 == 0 {
		i = l1
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bs == 0 {
		goto R
	}
	y = l1 + 1
	if y&3 == 0 {
		i = y
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bt == 0 {
		p = y
		goto g
	}
	z = l1 + 2
	if z&3 == 0 {
		i = z
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bu == 0 {
		p = z
		goto g
	}
	ax = 3
	A = l1 + ax
	if A&ax == 0 {
		i = A
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bv == 0 {
		p = A
		goto g
	}
	S = l1 + 4
	if S&3 != 0 {
		p = S
		goto g
	}
	i = S
f:
	ay = i - 5
	az = i - 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 4
	aB = ay + aA
	T = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = T
		goto S
	}
	aE = aB
	U = T
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	aG = aE + aF
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bw != 0 {
		aE = aG
		U = U + aF
		goto T
	}
	p = aG
g:
	aH = p - l1
U:
	m.StepsLeft = b - 1
	bx = Fn4444(m, br, l1, aH, l)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	q = bx
	goto H
R:
	aH = 0
	goto U
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = bA + 8
	goto J
K:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bC + 1
	goto L
M:
	V = j
	goto n
N:
	aU = 0
	goto Q
}
func Fn3100(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, k, d, l, n, o, p, i, f, q, j int32
	g = *(*int32)(unsafe.Add(a, _consts[186]))
	if g == -1 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b
	return j
c:
	h = 11295648
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto g
	}
h:
	h = c + 32
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if n == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if o != 149 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[187]))
	if i != 0 {
		f = i
		goto b
	}
a:
	f = d
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = q
	goto d
f:
	m.StepsLeft = b
	return 0
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 1 {
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+68))
	f = l
	goto b
}
func Fn3168(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, p, k, g, e, q, f, l, r, c, d, s, t, u int32
	var v, w, x, y, z, n, A, o, B int32
	var C int64
	_ = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&1 != 0 {
		goto c
	}
	k = l0 + 24
	g = l0 + 28
d:
	e = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = base.B2i32(uint32(g) <= uint32(e))
	if uint32(g) <= uint32(e) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if l&128|base.B2i32(l&33554431 == 0) != 0 {
		e = e + 4
		goto e
	}
	r = m.G0
	c = r - 32
	m.G0 = c
	C = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	d = Fn4662(m, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	w = Fn4664(m, v, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	m.StepsLeft = b - 1
	Fn4373(m, 8530143, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
f:
	m.StepsLeft = b
	return q
c:
	i = h & -2
	j = i + 8
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	k = j
	g = j + p<<2
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, v, w, x, c, y, h, z, A, B, f, e, l int32
	var i, n, o, j, d, C, p, g, q, r, D int32
	k = *(*int32)(unsafe.Add(a, _consts[188]))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 92 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4403(m, k, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
d:
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = (B + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(l-i) {
		goto g
	}
	n = f + 16
	o = l - e
	if uint32(o) < uint32(n) {
		goto h
	}
	j = o
i:
	m.StepsLeft = b - 1
	d = Fn4873(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	p = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = p + f
	g = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
a:
	m.StepsLeft = b
	return c
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	u = Fn4401(m, k, l0+17, t-1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	if h == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto j
h:
	j = n
	goto i
k:
	base.MemoryFill(m, g, int32(0), q)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(D+r))) = g
	m.StepsLeft = b
	return c
}
func Fn3182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, l, u, v, w, x, c, y, h, z, A, B, f, e, n int32
	var i, o, p, j, d, C, q, g, r, s, D int32
	k = *(*int32)(unsafe.Add(a, _consts[188]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 92 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4401(m, k, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
d:
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = (B + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(n-i) {
		goto g
	}
	o = f + 16
	p = n - e
	if uint32(p) < uint32(o) {
		goto h
	}
	j = p
i:
	m.StepsLeft = b - 1
	d = Fn4873(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	q = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = q + f
	g = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
a:
	m.StepsLeft = b
	return c
c:
	l = 1
	m.StepsLeft = b - 1
	u = Fn4401(m, k, l0+l, l1-l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	if h == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto j
h:
	j = o
	goto i
k:
	base.MemoryFill(m, g, int32(0), r)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(D+s))) = g
	m.StepsLeft = b
	return c
}
func Fn3279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4607(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = v
	c = t
b:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	if A != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
e:
	e = d
	c = 0
	goto b
f:
	e = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if E == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3285(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4607(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = v
	c = t ^ 1
b:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	if A != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
e:
	e = d
	c = 1
	goto b
f:
	e = d
	c = 0
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if E == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, g, r, s, c, t, u, h, v, w, x, y, k, z int32
	var f, A, e, B, l, C, D, E, i, F, G, j, H, n, I, o int32
	var J, K, L int32
	var N, O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = p + l0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if r == 12 {
		goto e
	}
	c = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		i = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 10 {
		goto g
	}
	f = c
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = N
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L + 28
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = s
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(i))) = O
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if v != 0 {
		goto j
	}
	k = h + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if z == 0 {
		i = k
		goto c
	}
	f = k
	goto h
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	Fn3175(m, c, d, 2, int32(uint32(x)>>31))
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, d, q, r, h, s, t, u, v, k, w, e, i, x, l int32
	var f, y, z, n, A, B, C, g, j, D, o, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		g = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 10 {
		goto d
	}
	e = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if l&65280 != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if o&65280 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s != 0 {
		goto i
	}
	k = h + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if w == 0 {
		g = k
		goto b
	}
	e = k
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn3175(m, d, c, 1, int32(uint32(u)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, A, d, o, p, B, j, t, h, C, q, r, u int32
	var v, f, k, D, E, w, g, F, G, H, I, J, i, K, L, N int32
	var s, l, O, P, Q, x, R, S, T, n int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch z - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn3167(m, l0, e, c, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	switch H - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	n = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(P) <= uint32(l) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q + l<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R != 0 {
		n = x
		goto d
	}
f:
	m.StepsLeft = b - 1
	S = Fn4455(m, l0, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	n = S
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	l = s
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N
	goto g
b:
	m.StepsLeft = b - 1
	K = Fn4442(m, l0, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	n = K
	goto d
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	e = G + 8
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		i = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto n
	}
o:
	j = d + 16
	t = c + 12
	h = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = base.B2i32(C == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(j+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto a
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto a
	}
	f = r - 48
	k = q + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == k {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	w = (E - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto a
	}
	f = f*10 + w
	k = k + 1
	goto p
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	s = A
	goto g
n:
	if o != 45 {
		i = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((B-58)&255) < 246 {
		i = d
		goto b
	}
	goto o
r:
	if g == 0 {
		i = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = F
	goto e
a:
	goto r
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 45 {
		goto s
	}
	if f < 0 {
		g = h
		goto a
	}
t:
	g = 1
	goto a
s:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto t
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	i = J
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn3420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, e, l, n, u, f, o, g, p, v, w, c, x, y, z int32
	var A, d, B, h, C, D, i, q, E, F, j, G, r, H, s, I int32
	var J, K int32
	_ = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 12 {
		goto e
	}
	f = e
	o = l
f:
	if o != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	p = g + 8
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		c = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn3421(m, g, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = p
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + D
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if q&65280 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if G == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = H - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 28
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[190])))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, c, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	f = n
	o = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, v, w, e, x, f, o, p, y, g, q, h, r, z, A int32
	var c, B, C, D, E, d, F, i, G, H, j, s, I, J, k, K int32
	var t, L, u, N, O, P int32
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 0 {
		goto e
	}
	e = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 12 {
		goto g
	}
	g = f
	q = o
h:
	if q != 10 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = h + 8
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z == 0 {
		c = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn3421(m, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = r
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + H
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
e:
	m.StepsLeft = b - 1
	Fn3171(m, l, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 11295328
		goto f
	}
a:
	m.StepsLeft = b
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[190])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	g = p
	q = y
	goto h
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, k, c, l, s, f, n, t, u, d, v, w, x, y, e int32
	var z, g, A, B, h, o, C, D, i, E, p, F, q, G, H, I int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + r
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 10 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		d = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn3421(m, f, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = n
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + B
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[190])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto f
e:
	if l != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 1
	if k < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4253(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn3501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4620(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j - 1
	if j <= k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4253(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, n, o, p, q, J, d, g, r, K, s, h int32
	var t, e, f, L, u, N, O, v, i, w, j, k, x, l, P, y int32
	var z, Q, A, R, S, T, B, C, U, V, W, X, Y, D, Z, E int32
	var aa, ab, ac int32
	_, _ = G, Y
	F = m.G0
	c = F - 16
	m.G0 = c
	G = 11295588
	H = *(*int32)(unsafe.Add(a, _consts[191]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	o = *(*int32)(unsafe.Add(a, _consts[191]))
	if o&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = o & 4437
	p = *(*int32)(unsafe.Add(a, _consts[192]))
	if p == 0 {
		goto f
	}
	l = p
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	if P != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[193]))
	if y == 0 {
		goto h
	}
	B = l
	C = y
i:
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	W = Fn4436(m, C, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto a
	}
	Y = 11295944
	D = *(*int32)(unsafe.Add(a, _consts[192]))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = Z
	E = *(*int32)(unsafe.Add(a, _consts[192]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+36)))
	*(*uint8)(unsafe.Add(a, uint32(E)+37)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[192]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+38)) = uint8(ac)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, _consts[194]))
	J = *(*int32)(unsafe.Add(a, _consts[51]))
	d = *(*int32)(unsafe.Add(a, uint32(J)+80))
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(g+(r|K)<<2)))
	if s == -1 {
		goto c
	}
	h = s + g
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == d {
		j = h
		goto d
	}
	e = h
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(L != r) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn6380(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		j = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	i = v + g
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w != d {
		e = i
		f = w
		goto j
	}
	j = i
d:
	k = j
k:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[192])) = x
	l = x
	goto g
c:
	k = 0
	goto k
h:
	m.StepsLeft = b - 1
	z = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = z
	A = 0
	m.StepsLeft = b - 1
	Fn4405(m, z, 8, A, A)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[193]))
		T = *(*int32)(unsafe.Add(a, _consts[192]))
		B = T
		C = S
		goto i
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, I, t, u, J, e, j, v, K, w, k, x, g, h, L int32
	var y, N, O, z, l, A, n, o, P, Q, f, R, p, S, T, B int32
	var U, V, W, d, i, X, C, Y, Z, D, E, F, q, aa, r, ab int32
	var ac, c, G, ad int32
	s = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if t == s {
		goto f
	}
	d = t
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = i + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 1 {
		goto h
	}
	F = C
i:
	q = F << 4
	aa = *(*int32)(unsafe.Add(a, _consts[39]))
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(aa-r) < uint32(q) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = r + q
	c = r
	G = s
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
f:
	u = *(*int32)(unsafe.Add(a, _consts[188]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(J)+16))
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(v|K)<<2)))
	if w == -1 {
		goto a
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == e {
		n = k
		goto b
	}
	g = k
	h = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(L != v) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != N {
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn6380(m, h+16, e+16, y)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = g
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto a
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != e {
		g = l
		h = A
		goto l
	}
	n = l
b:
	o = n
m:
	if o == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if p&1 != 0 {
		goto o
	}
	B = p
p:
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3183(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(V+W))) = f
	d = f
	goto g
a:
	o = 0
	goto m
n:
	m.StepsLeft = b - 1
	P = Fn3554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = b
		return P
	}
e:
	m.StepsLeft = b
	return 0
o:
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	T = *(*int32)(unsafe.Add(a, uint32(S+p)))
	B = T
	goto p
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(D) < uint32(i) {
		goto q
	}
	E = i
r:
	F = Z + C - E
	goto i
q:
	E = D
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	ab = Fn3126(m, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	c = ab
	G = 262144
	goto k
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, g, p, e, q, r, s, t, h, j, u, f, v, k, w int32
	var l, x, d, y, z, A, B, C, D, n, E, o, F, G, H int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if p&1 != 0 {
		goto d
	}
	if g == 0 {
		goto e
	}
	h = c
	j = g
f:
	if j == 10 {
		goto g
	}
	f = h
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	d = f
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	m.StepsLeft = b - 1
	A = Fn4451(m, z, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if D == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	d = c
	goto b
d:
	if g == 10 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	d = c
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto k
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	h = 11295328
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	f = u + 8
	goto h
}
func Fn3638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, t, u, d, i, j, v, w, e, x, k, y, l, z, A int32
	var g, B, c, n, o, C, D, E, F, G, p, H, I, h, J, q int32
	var K, r, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t == 12 {
		goto e
	}
	d = f
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if v == 0 {
		goto g
	}
	e = j
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 8 {
	case 0:
		l = d
		goto c
	default:
	case 2:
		goto i
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	d = u
	goto f
g:
	m.StepsLeft = b - 1
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 11295328
		goto h
	}
b:
	m.StepsLeft = b
	return 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	c = g
	n = g
k:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+44))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, o, n, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 8 {
		goto a
	}
	l = k + 8
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	n = A
	goto k
}
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, q, c, r, s, f, t, i, u, j, v, w int32
	var x, y, g, z, A, d, B, C, k, D, E, h int32
	var F, G int64
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3190(m, l0+4, o, e+12, p+q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		h = l1 + 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8494786, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = E + 28
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if t == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = x
	goto b
}
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, i, k, v, l, w, x, y, z, c, n, A, f, B, o int32
	var p, q, g, d, r, C, s, D, E, F, G, H, t, I, J, j int32
	var K, L, h int32
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == B {
		goto a
	}
	if n&4 == 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4327(m, c, E, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = H
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
d:
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8528708, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = z
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	t = m.T0[l].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + J
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = L + 28
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto h
	}
	p = c
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	if f != g {
		goto l
	}
	s = 1
m:
	if s != 0 {
		goto a
	}
	goto f
h:
	p = o
	goto i
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = D
	goto j
k:
	d = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(q == d) != 0 {
		s = base.B2i32(d != r)
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = C
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = K
	goto b
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, v, h, k, w, e, i, l, j, x, d, y, z, A int32
	var B, n, o, C, D, E, p, F, G, H, I, f, J, q, r, s int32
	var g int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t == 0 {
		goto e
	}
	c = l1
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v - 6 {
	case 0:
		goto g
	default:
		g = 0
	case 2:
		goto h
	}
b:
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b - 1
	Fn3164(m, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 11295328
		goto f
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f < 0 {
		goto i
	}
	s = f
j:
	if uint32(s) < uint32(q) {
		g = 1
		goto b
	}
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, p, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	g = base.B2i32(H != 0)
	goto b
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 4 {
		goto k
	}
	o = c
l:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	f = C
	goto d
m:
	m.StepsLeft = b - 1
	D = Fn4559(m, e, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = D
	goto d
k:
	if h == 10 {
		goto n
	}
	e = c
	i = h
o:
	l = i & 255
	if 6 <= uint32(l) {
		goto p
	}
	n = i
q:
	if n&255 != 4 {
		goto m
	}
	o = e
	goto l
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	e = k + 8
	i = w
	goto o
p:
	if l != 6 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < x {
		goto a
	}
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	z = Fn4553(m, j+16, y, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 4 {
		g = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	n = B
	goto q
i:
	r = q + f
	if r < 0 {
		goto a
	}
	s = r
	goto j
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, d, e, w, j, n, x, f, h, k, y, z, g, A, B int32
	var C, o, p, D, E, F, q, G, H, I, J, i, r, s, t, l int32
	var K, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto d
	}
	d = l1
e:
	e = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch w - 6 {
	case 0:
		goto f
	default:
		c = e
	case 2:
		goto g
	}
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	Fn3164(m, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 11295328
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i < 0 {
		goto h
	}
	l = i
i:
	if uint32(s) <= uint32(l) {
		c = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+r)+16)))
	m.StepsLeft = b
	return base.B2i32(K == 48)
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, d, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = base.B2i32(I == 0)
	goto a
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 4 {
		goto j
	}
	p = d
k:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	i = D
	goto c
l:
	m.StepsLeft = b - 1
	E = Fn4559(m, f, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = E
	goto c
j:
	if j == 10 {
		goto m
	}
	f = d
	h = j
n:
	if 6 <= uint32(h) {
		goto o
	}
	o = h
p:
	if o != 4 {
		goto l
	}
	p = f
	goto k
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	f = n + 8
	h = x
	goto n
o:
	if h != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	m.StepsLeft = b - 1
	A = Fn4553(m, k+16, z, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 4 {
		c = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	o = C
	goto p
h:
	t = s + i
	if t < 0 {
		c = e
		goto a
	}
	l = t
	goto i
}
func Fn3878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, q, r, s, t, c, u, v, w, e, f, x, k, l int32
	var y, n, z, A, B, C, g, h, D, o, E, i int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3190(m, j, r, d+12, s+t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= 12 {
		goto e
	}
	k = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) <= uint32(k) {
		goto f
	}
	n = k
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+n*20)+11)))
	if A&2 == 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	B = Fn3879(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = B
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto c
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 != 0 {
		goto i
	}
j:
	i = l1 + 28
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(x)>>(uint(f<<1)%32))&64 != 0 {
		goto h
	}
	goto a
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if y&64 == 0 {
		goto a
	}
	n = l
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto j
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, s, t, u, d, v, w, g, x, j, y, k, z int32
	var A, B, C, e, f, D, l, n, E, o, F, G, H, I, J, p int32
	var K, h int32
	var L int64
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = l0 + 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3190(m, i, s, c+12, t+u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) <= 12 {
		goto f
	}
	l = f - 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(n) <= uint32(l) {
		goto g
	}
	o = l
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o*20)+11)))
	if G&2 == 0 {
		goto b
	}
i:
	m.StepsLeft = b - 1
	H = Fn3879(m, l0, l1, f, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = B
	goto c
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + J
	L = *(*int64)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	h = l1 + 28
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(D)>>(uint(f<<1)%32))&64 != 0 {
		goto i
	}
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if E&64 == 0 {
		goto b
	}
	o = n
	goto h
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, d, c, i, j, f, k, q, l, r, s, t, u, n, v int32
	var e, w, x, g, y, o, z, A int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = h + p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = i - 1
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(k) <= uint32(j) {
		goto d
	}
	l = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+l*20)+11)))
	if s&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3160(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if o&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if q&64 == 0 {
		goto a
	}
	l = k
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	goto g
}
func Fn3901(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, t, i, u, v, w, j, x, y, k, c, e, z, f int32
	var A, l, B, n, C, D, E, F, o, G, p, H, q, I, r, s int32
	var J, K int32
	d = 1
	g = 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(h)>>(uint(u)%32))&d == 0 {
		c = d
		e = g
		goto a
	}
	if h == 512 {
		goto e
	}
f:
	c = 0
	e = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	if E != 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto h
	}
	if c == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if H != 1 {
		r = p
		goto d
	}
	s = p
j:
	m.StepsLeft = b - 1
	J = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.StepsLeft = b
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	j = Fn4475(m, 11199636, w)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	k = y
l:
	if k == 0 {
		c = d
		e = g
		goto a
	}
	goto f
k:
	k = 0
	goto l
c:
	m.StepsLeft = b
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
d:
	m.StepsLeft = b
	return r
m:
	if c != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if I == 1 {
		s = q
		goto j
	}
	r = q
	goto d
h:
	if o == 34 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = e
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, t, f, g, u, v, h, i, w, x, y, j, z, A, k int32
	var B, C, l, c, n, D, o, p, E, q, F, r, s, G, H int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(d)>>(uint(g)%32))&1 != 0 {
		j = f
		goto e
	}
	if g != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(d)>>(uint(w)%32))&1 == 0 {
		c = e
		goto a
	}
	j = i + 8
e:
	if d != 512 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	k = Fn4475(m, 11199636, A)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = C
h:
	if l != 0 {
		goto b
	}
	c = e
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if E != 1 {
		r = p
		goto c
	}
	s = p
k:
	m.StepsLeft = b - 1
	G = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	m.StepsLeft = b
	return G
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
f:
	if g != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	if v != 0 {
		goto l
	}
	h = 1
	c = int32(uint32(d)>>(uint(h)%32)) & h
	goto a
d:
	m.StepsLeft = b
	return 0
b:
	c = 1
	goto a
g:
	l = 0
	goto h
c:
	m.StepsLeft = b
	return r
m:
	if c == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if F == 1 {
		s = q
		goto k
	}
	r = q
	goto c
i:
	if n == 34 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	o = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = o
	m.StepsLeft = b
	return l1 + 28
o:
	o = 3
	goto p
j:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, d, s, t, c, u, i, j, k, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, G, H, I, q, J int32
	var K, L, g int32
	var N int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 7 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto f
	}
	o = d
	h = l
g:
	switch h {
	case 0:
		p = 8463158
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	D = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+12)) = -1
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	if H != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if J != 1 {
		g = q
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn3194(m, l0, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	k = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	w = Fn4429(m, k, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+12)) = w
		g = l1 + 28
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto g
d:
	f = p
	goto b
i:
	p = 8477279
	goto d
h:
	f = 8481381
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = I
	goto c
}
func Fn3939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, d, k, l, w, c, n, o, x, p, e, q, y, z, f int32
	var A, B, g, C, D, E, h, F, r, s, G, H, I, J, i, K int32
	var t, L, u, N, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 12 {
		goto e
	}
	c = d
	n = k
f:
	switch n&255 - 8 {
	case 0:
		p = c
		goto c
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3389(m, c, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if K == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = y + z
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, q, 2, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3940(m, e, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if x != 8 {
		goto h
	}
	p = o + 8
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	c = l
	n = w
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D == 15 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h != 0 {
		goto k
	}
	s = 0
l:
	m.StepsLeft = b - 1
	Fn3505(m, g, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 1
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if F&33554431 != 0 {
		goto m
	}
	r = 0
n:
	s = r
	goto l
m:
	r = h
	goto n
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, E, F, c, G, f, H, p, q, j, k, r, s, I int32
	var J, t, g, u, h, v, K, i, d, l, L, w, N, x, O, P int32
	var Q, R, y, S, z, A, T, B, U, C, D, V, W int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + e
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if E != 8 {
		i = e
		d = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if c == 0 {
		i = e
		d = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c == f {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto g
	}
	t = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto b
	}
	if g != 0 {
		t = g
		goto h
	}
	h = u
b:
	v = h
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = K
	d = v
a:
	l = l0 + i
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if L == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	x = N - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
c:
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	if Q != 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if T != 1 {
		C = A
		goto e
	}
	D = A
m:
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, D)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b
	return V
f:
	i = e
	d = 1
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto n
	}
	q = p + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		q = k
		j = j + 4
		goto o
	}
	h = s
	goto b
n:
	v = 0
	goto i
d:
	m.StepsLeft = b
	return 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
e:
	m.StepsLeft = b
	return C
p:
	if d == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if U == 1 {
		D = B
		goto m
	}
	C = B
	goto e
k:
	if y == 34 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto r
	}
	z = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = z
	m.StepsLeft = b
	return l1 + 28
r:
	z = 3
	goto s
l:
	m.StepsLeft = b
	return l1 + 56
q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, f, C, l, n, i, j, o, p, D, E int32
	var q, g, r, h, s, F, G, d, H, I, t, J, u, v, K, w int32
	var L, x, y, N, O int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto a
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3165(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
a:
	d = 0
d:
	H = *(*int32)(unsafe.Add(b, _consts[48]))
	if H != 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if K != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = a - 1
	N = Fn3194(m, l0, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return N
h:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	e = F + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0+A)))
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if c == f {
		d = 1
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto m
	}
	q = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto b
	}
	if g != 0 {
		q = g
		goto n
	}
	h = r
b:
	s = h
o:
	d = s
	goto d
m:
	l = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if l == 0 {
		goto p
	}
	n = l + 1
	i = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		n = j
		i = i + 4
		goto q
	}
	h = p
	goto b
p:
	s = 0
	goto o
c:
	m.StepsLeft = a
	return 0
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return I
e:
	m.StepsLeft = a
	return x
r:
	if d == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if L == 1 {
		y = w
		goto l
	}
	x = w
	goto e
j:
	if t == 34 {
		goto r
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(b, uint32(l0+J)+8)) = u
	m.StepsLeft = a
	return l1 + 28
t:
	u = 3
	goto u
k:
	m.StepsLeft = a
	return l1 + 56
s:
	m.StepsLeft = a
	return l1 + 56
}
func Fn3957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, C, f, D, l, n, i, j, o, p, E int32
	var F, q, g, r, h, s, G, H, I, d, J, K, t, L, u, v int32
	var N, w, O, x, y, P, Q int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3165(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
d:
	J = *(*int32)(unsafe.Add(b, _consts[48]))
	if J == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return K
i:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if N != 1 {
		x = v
		goto e
	}
	y = v
m:
	m.StepsLeft = a - 1
	P = Fn3194(m, l0, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return P
h:
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	e = H + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn3118(m, 0, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+G)+8)) = 0
	goto j
a:
	m.StepsLeft = a
	return 0
n:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(C)+16))
	if c == f {
		d = 1
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto o
	}
	q = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto b
	}
	if g != 0 {
		q = g
		goto p
	}
	h = r
b:
	s = h
q:
	d = s
	goto d
o:
	l = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if l == 0 {
		goto r
	}
	n = l + 1
	i = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+288))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		n = j
		i = i + 4
		goto s
	}
	h = p
	goto b
r:
	s = 0
	goto q
e:
	m.StepsLeft = a
	return x
t:
	if d == 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if O == 1 {
		y = w
		goto m
	}
	x = w
	goto e
k:
	if t == 34 {
		goto t
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	u = 2
w:
	*(*int32)(unsafe.Add(b, uint32(l0+L)+8)) = u
	m.StepsLeft = a
	return l1 + 28
v:
	u = 3
	goto w
l:
	m.StepsLeft = a
	return l1 + 56
u:
	m.StepsLeft = a
	return l1 + 56
}
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, t, u, g, v, w, h, i, x, y, z, A, B, C, j int32
	var c, d, D, k, E, l, F, G, H, I, n, J, o, p, K, q int32
	var L, r, s, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 8 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = h & 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, w, i, x+h&-2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = C
	c = A ^ i
e:
	d = l0 + j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if D == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	if H != 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if K != 1 {
		r = p
		goto c
	}
	s = p
i:
	m.StepsLeft = b - 1
	N = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = e
	c = u & 1
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
c:
	m.StepsLeft = b
	return r
j:
	if c == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if L == 1 {
		s = q
		goto i
	}
	r = q
	goto c
g:
	if n == 34 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	o = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = o
	m.StepsLeft = b
	return l1 + 28
l:
	o = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, e, t, f, g, u, h, i, v, w, x, y, z int32
	var A, B, c, C, D, j, E, k, l, F, n, G, o, p, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 8 {
	case 0:
		f = d
		goto a
	default:
	case 2:
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = B & 1
b:
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if C != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if F != 1 {
		o = l
		goto c
	}
	p = l
i:
	m.StepsLeft = b - 1
	H = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = b
	return H
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = A & 1
	goto b
a:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = h & 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, u, i, v+h&-2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	c = y ^ i
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if t != 8 {
		goto j
	}
	f = e + 8
	goto a
d:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D
c:
	m.StepsLeft = b
	return o
k:
	if c == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if G == 1 {
		p = n
		goto i
	}
	o = n
	goto c
g:
	if j == 34 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
h:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, e, k, l, D, c, n, o, p, E, q, h, F, G int32
	var H, I, r, f, J, K, s, L, i, N, t, O, u, P, Q, R int32
	var v, S, w, T, U, g, V, W, x, X, j, Y, y, Z, z, aa int32
	var ab, ac, A int32
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k - 8 {
	case 0:
		v = e
		goto c
	default:
		c = e
		n = k
	case 2:
		goto g
	}
h:
	if n == 8 {
		v = c
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto i
	}
	q = c
	h = o
j:
	switch h {
	case 0:
		r = 8463158
		goto d
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	I = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	f = I
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4373(m, 8430658, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if N == s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = R
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	g = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	x = 262
p:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ac + 28
	goto n
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	c = l + 8
	n = D
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	h = E
	goto j
d:
	f = r
	goto a
l:
	r = 8477279
	goto d
k:
	f = 8481381
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = H + 16
	goto a
b:
	m.StepsLeft = b
	return 0
o:
	x = 6
	goto p
}
func Fn4004(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, o, p, q, r, s, t, u, d, g, v, h, e, i, w int32
	var j, f, x, y, k, z, A, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if n&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t&16 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if j&65280 == 0 {
		goto b
	}
	f = i
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	o = Fn4002(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = c
		return o
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn4365(m, 8, 8494935, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if h&65280 != 0 {
		f = g
		goto e
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto g
}
func Fn4006(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, g, u, d, e, v, f int32
	var w, x, h, i, y, z, A, j int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if k&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if r&16 != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto f
	}
	h = f
g:
	if h&255 != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i <= y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	l = Fn4002(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = c
		return l
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn4365(m, 8, 8494935, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	h = x
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	goto i
}
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, q, r, d, e, s, g, t, u, f, v, h int32
	var w, i, x, y, z, j, A, B, C, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+72)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	if g&65280 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if z != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if j <= A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	n = Fn4002(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto h
}
func Fn4017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, h, i, j, u, v, e, k, w, d, f int32
	var x, g, y, z, l, n, A, B, C, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if p&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+56)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+72)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto d
	}
	e = i
	k = j
e:
	if k == 10 {
		goto f
	}
	d = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 != 0 {
		goto h
	}
	l = g
i:
	if l&255 != 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n <= A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	q = Fn4002(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return q
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn3171(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	e = 11295328
	k = v
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	d = w + 8
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	l = z
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	goto k
}
func Fn4065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, f, i, e, p, q, r, s, t, j, h, u, d, v int32
	var k, w, l, x, y, g, z, A int32
	var B int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&1 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	j = f
	h = c
f:
	if j != 10 {
		d = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	d = u + 8
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		g = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	g = d
a:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn194(m, l0+n, z&-4, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = b
	return l1 + 28
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	g = c
	goto a
d:
	if f == 10 {
		goto h
	}
	if f == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	g = c
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto j
b:
	m.StepsLeft = b
	return 0
e:
	if i&2 != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	if s != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	j = t
	h = 11295328
	goto f
}
func Fn4096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, u, c, v, g, h, w, i, x, j, y, z, A, d, B int32
	var e, C, k, D, l, E, F, G, H, n, I, o, p, J, q, K int32
	var r, s, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4091(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	if G != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if d != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if J != 1 {
		r = p
		goto d
	}
	s = p
k:
	m.StepsLeft = b - 1
	L = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	z = Fn4090(m, y, f, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
d:
	m.StepsLeft = b
	return r
l:
	if d == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if K == 1 {
		s = q
		goto k
	}
	r = q
	goto d
i:
	if n == 34 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, d, r, s, t, u, v, c, w, e, x, g, y, h int32
	var z, A, B, C, i, D, j, k, E, l, F, n, o, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4091(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	if B != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if E != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	G = Fn3194(m, l0, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	t = Fn4090(m, s, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if F == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, d, i, t, u, v, w, c, e, f, x, j, y, k int32
	var z, A, B, C, l, D, n, o, E, p, F, q, r, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != t {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn4607(m, g, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = u
	e = w
b:
	f = l0 + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	if B != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if E != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	G = Fn3194(m, l0, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
e:
	c = 0
	e = d
	goto b
f:
	c = 1
	e = d
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if F == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, r, h, s, i, t, u, v, w, x, f, j, y, k int32
	var z, A, B, C, g, l, D, n, o, E, p, e int32
	var F int64
	_, _ = u, z
	q = m.G0
	c = q - 48
	m.G0 = c
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	m.StepsLeft = b - 1
	d = Fn4662(m, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if t&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn4664(m, h, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn4373(m, 8478423, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = -2147483648
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		e = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		e = g
		goto b
	}
	if l&128 != 0 {
		p = g
		goto c
	}
	o = g
e:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = o
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	e = p
	goto b
d:
	m.StepsLeft = b - 1
	u = Fn4664(m, h, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	m.StepsLeft = b - 1
	Fn4373(m, 8478263, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 2147483647
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		e = f
		goto b
	}
	if j&128 == 0 {
		o = f
		goto e
	}
	p = f
	goto c
}
func Fn4255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, c, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	g = m.G0
	d = g - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != 0 {
		goto d
	}
	c = d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if f&65280 != 0 {
		goto f
	}
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if j&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4620(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 5 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4254(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	c = l2
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn4618(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn3138(m, l0, l1, int32(uint32(t)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if c != d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn4547(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
}
func Fn4270(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, w, x, y, z, A, B, k, C, l, D, d, e, E, F int32
	var G, H, n, I, J, o, p, K, L, f, N, g, q, O, h, P int32
	var Q, r, s, R, S, T, U, V, i, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, v int32
	_, _, _, _, _, _ = P, R, U, W, Y, ad
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&15 == 1 {
		goto b
	}
	if c&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c | 256
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 2718 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = k
f:
	if l != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[196]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(D+d<<2))) = l0 | 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&512 == 0 {
		goto g
	}
	n = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1024 <= uint32(n) {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn4827(m, l0-J)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[196]))
	ad = 11295960
	ae = *(*int32)(unsafe.Add(a, _consts[197]))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(ac+d<<2))) = ae<<(uint(v)%32) | v
	*(*int32)(unsafe.Add(a, _consts[197])) = d
b:
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = C
	goto f
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if y == 0 {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 512
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = H
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o & 1023
	p = int32(uint32(o)>>10) & 1048575
	K = *(*int32)(unsafe.Add(a, _consts[198]))
	if 524288 <= uint32(K) {
		goto k
	}
	U = 11294792
	V = *(*int32)(unsafe.Add(a, _consts[199]))
	i = 2
	t = V + p<<(uint(i)%32)
	W = 11294800
	X = *(*int32)(unsafe.Add(a, _consts[200]))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = X<<(uint(i)%32) | u
	Y = 11294816
	Z = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[201])) = Z - u
	aa = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[200])) = (t - aa) >> (uint(i) % 32)
l:
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[199]))
	f = L + p<<2
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&-4 != l0 {
		goto m
	}
	h = f
n:
	P = 11294800
	Q = *(*int32)(unsafe.Add(a, _consts[200]))
	r = 2
	s = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q<<(uint(r)%32) | s
	R = 11294816
	S = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[201])) = S - s
	T = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[200])) = (h - T) >> (uint(r) % 32)
	goto l
m:
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = g + 2097152
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	if l0 != O&-4 {
		g = q
		goto o
	}
	h = q
	goto n
}
func Fn4305(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, A, B, Z, aa, n, o, ab, C, p, D, h, i, ac int32
	var E, ad, ae, F, q, G, r, s, af, ag, ah, f, d, H, I, t int32
	var u, J, ai, K, c, aj, v, L, j, N, O, w, ak, al, g, P int32
	var Q, am, an, x, R, S, k, T, U, l, V, y, W, ao, z, ap int32
	var aq int32
	_ = Z
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Y != 0 {
		goto l
	}
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4291(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
n:
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d&14 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[203]))
	if H == 0 {
		goto o
	}
	c = H
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj == c {
		goto c
	}
	if d&8 != 0 {
		goto q
	}
r:
	if d&4 != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+32))
	x = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if c == 0 {
		goto t
	}
	R = 1
	if x == c {
		y = R
		goto f
	}
	S = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c != k {
		goto v
	}
	T = 0
w:
	if T != 0 {
		S = k
		goto u
	}
	if k != 0 {
		y = R
		goto f
	}
	U = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if l != 0 {
		goto y
	}
	V = 0
z:
	if V != 0 {
		U = l
		goto x
	}
	y = base.B2i32(l != 0)
f:
	W = y
A:
	if W != 0 {
		z = d
		goto d
	}
B:
	m.StepsLeft = b - 1
	Fn4294(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
l:
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto C
	}
	n = B
D:
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(ab|n)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == l1 {
		r = p
		goto h
	}
	h = p
	i = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != n) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != ad {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn6380(m, i+16, l1+16, E)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		r = h
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != l1 {
		h = q
		i = G
		goto E
	}
	r = q
h:
	s = r
F:
	if s != 0 {
		goto n
	}
	goto m
C:
	m.StepsLeft = b - 1
	Z = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = aa
	goto D
g:
	s = 0
	goto F
b:
	m.StepsLeft = b
	return
d:
	if z&16 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8517979, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
c:
	z = d
	goto d
o:
	I = 11295648
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	if t == 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto I
	}
J:
	I = t + 32
	goto G
K:
	c = K
	goto p
j:
	goto K
H:
	K = 0
	goto j
I:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J|base.B2i32(ai != 1) != 0 {
		K = J
		goto j
	}
	goto J
q:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		g = v
		goto e
	}
	L = l0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if c != j {
		goto M
	}
	N = 0
N:
	if N != 0 {
		L = j
		goto L
	}
	if j == 0 {
		g = v
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn4404(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ak&4 == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if al == c {
		g = w
		goto e
	}
k:
	g = 0
e:
	if g != 0 {
		goto O
	}
P:
	if d&1 != 0 {
		goto c
	}
	goto r
M:
	N = j
	goto N
O:
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = 16
	if base.B2i32(P&Q == 0)|d&Q != 0 {
		z = P
		goto d
	}
	goto P
s:
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am != l0 {
		goto a
	}
	goto B
t:
	W = 0
	goto A
v:
	T = k
	goto w
y:
	V = base.B2i32(x != l)
	goto z
}
func Fn4419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, q, h, r, s, t, u, v, w, x, d, i, y, j, k int32
	var l, c, e, f, z, n, A, o, B, C int32
	var D int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = p << 5
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&128 != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn4873(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
b:
	if d == 0 {
		goto e
	}
	i = h + q<<2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -5
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = d + j<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - j<<1
	c = k
	e = l
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(z) {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4420(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn4825(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	u = Fn4884(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
e:
	m.StepsLeft = b
	return -1
g:
	n = 8
	A = *(*int32)(unsafe.Add(a, uint32(f+n)))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c+o))) = e
	*(*int32)(unsafe.Add(a, uint32(c+n))) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	c = c + 24
	e = e + 1
	f = f + o
	goto f
h:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn4440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, g, c, f, p, h, q, r, s, t, u, v, w, e int32
	var i, x, j, k, y, z, A, l int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(g)>>5)+g) < uint32(o) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= 33554431 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215132
	*(*int32)(unsafe.Add(a, uint32(d))) = c << 1
	m.StepsLeft = b - 1
	Fn4822(m, l1, 8567679, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	l = -1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b - 1
	Fn4420(m, l0)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto f
d:
	f = c << 6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn4873(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
c:
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - c<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	i = e + c<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = x * 24
	if j != 0 {
		goto i
	}
j:
	k = p<<2 + h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	r = Fn4825(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	t = Fn4884(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
i:
	base.MemoryCopy(m, i, h, j)
	goto j
k:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, e, p, q, r, s, t, u, v, w, x, y, z, f int32
	var g, A, h, i, c, j, B, k, C, D, d int32
	var E int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e&12 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) < uint32(u) {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4440(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		d = -1
		goto b
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x&64 == 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = f * 24
	c = h + i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = h + (j|B)<<2
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	d = c
b:
	m.StepsLeft = b
	return d
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4387(m, l1+16, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto e
f:
	if e&8 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn4419(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = -1
		goto b
	}
	goto g
j:
	m.StepsLeft = b - 1
	p = Fn4418(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto c
	}
	d = -1
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z & -17
	goto i
}
func Fn4479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, h, t, q, f, i, u, v, g, j, w, x, e, k, l int32
	var r, y, z, n, o, s, A, B, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(d) < uint32(c) {
		goto e
	}
	h = d
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = t & 4
	if q != 0 {
		goto g
	}
	g = d
	j = d*24 + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == h {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		e = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto h
e:
	h = c
	goto f
a:
	m.StepsLeft = a
	return -1
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if q != 0 {
		goto i
	}
	n = e
	o = e*24 + 32
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == c-1 {
		goto c
	}
	s = n + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+o))))
	if B == 0 {
		n = s
		o = o + 24
		goto j
	}
	p = s
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return 0
g:
	f = d
	i = d<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v != 0 {
		e = f
		goto b
	}
	f = f + 1
	i = i + 16
	goto k
c:
	p = c
	goto d
i:
	k = e
	l = e<<4 + 24
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == c-1 {
		goto c
	}
	r = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+l))))
	if z == 0 {
		k = r
		l = l + 16
		goto l
	}
	p = r
	goto d
}
func Fn4482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var i, c, j, s, n, o, f, k, t, u, p, g, l, v, w, h int32
	var q, x, r, e, y, z, A, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) < uint32(i) {
		goto c
	}
	j = c
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = s & 4
	if n != 0 {
		goto e
	}
	p = 1
	g = c
	l = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == j {
		d = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	if w != 0 {
		h = g
		q = p
		goto b
	}
	g = g + 1
	l = l + 24
	goto f
c:
	j = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return
b:
	if uint32(i) <= uint32(h) {
		d = q
		goto a
	}
	if n != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = x + h*24
	e = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
i:
	d = 4
	goto a
e:
	o = 1
	f = c
	k = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		d = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+k))))
	if u != 0 {
		h = f
		q = o
		goto b
	}
	f = f + 1
	k = k + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn4499(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, l, C, n, o, D, p, q, r, s, E, F, h, c, G int32
	var H, I, t, J, u, K, v, w, d, L, N, e, x, i, O, P int32
	var f, j, Q, y, z, g, R, S, T, U, V, A, W int32
	_, _ = F, T
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto g
	}
	o = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 8 {
		goto h
	}
	p = 18
	q = 9
	r = o
	s = 1
i:
	m.StepsLeft = b - 1
	Fn661(m, q, s, 0, p, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	F = 11296504
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	c = int32(uint32(h) >> 3)
	G = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
	if G&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[205]))
	K = *(*int32)(unsafe.Add(a, _consts[206]))
	v = u + (K|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto b
	}
	d = w + u
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == L {
		goto l
	}
m:
	v = d + 12
	goto k
g:
	l = 1
	m.StepsLeft = b - 1
	Fn660(m, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, _consts[207]))
	m.StepsLeft = b - 1
	T = Fn707(m, l1, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = V - 8
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	m.StepsLeft = b - 1
	Fn4495(m, h, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if e == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x & -4
	switch x & 3 {
	case 0:
		g = i
		goto e
	default:
		goto c
	case 2:
		goto o
	}
d:
	goto n
b:
	e = 0
	goto d
j:
	H = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[205]))
	t = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if J != 0 {
		e = t
		goto d
	}
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if N == 0 {
		e = d
		goto d
	}
	goto m
e:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 8
	m.StepsLeft = b
	return
o:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = P
	j = O * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Q != 0 {
		goto q
	}
f:
	z = 24
	f = f + z
	j = j - z
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&3 == 0 {
		g = y
		goto e
	}
	goto f
	goto f
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, c, L, N, O, p, P, q, Q, r, s, f, R, S int32
	var g, t, d, T, U, h, k, V, u, e, W, X, Y, v, Z, w int32
	var aa, x, y, i, ab, ac, l, z, ad, ae, af, A, ag, ah, B, ai int32
	var aj, ak, C, al, D, am, E, F, j, an, ao, n, G, ap, aq, ar int32
	var H, as, at, I, au int32
	_ = K
	o = 11296552
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	K = 11296504
	c = int32(uint32(l0) >> 3)
	L = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
	if L&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[205]))
	Q = *(*int32)(unsafe.Add(a, _consts[206]))
	r = q + (Q|c)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	f = s + q
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == R {
		goto k
	}
l:
	r = f + 12
	goto j
a:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (au - I) >> 4
	m.StepsLeft = b
	return
m:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = t & -4
	switch t&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
c:
	goto m
b:
	g = 0
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(N) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[205]))
	p = O + c<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if P != 0 {
		g = p
		goto c
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if S == 0 {
		g = f
		goto c
	}
	goto l
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ai&4 != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (am|c)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	j = F + D
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c == an {
		goto r
	}
s:
	E = j + 12
	goto q
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = U
	k = T * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if V == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&3 != 1 {
		goto e
	}
	e = u & -4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W&4 != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = w + (aa|c)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto f
	}
	i = y + w
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == ab {
		goto w
	}
x:
	x = i + 12
	goto v
e:
	B = 24
	h = h + B
	k = k - B
	goto t
y:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if z == ad {
		goto z
	}
	A = z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 13
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ah + 16
	goto e
g:
	goto y
f:
	l = 0
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(X) <= uint32(c) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = Y + c<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Z != 0 {
		l = v
		goto g
	}
	goto f
w:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ac == 0 {
		l = i
		goto g
	}
	goto x
z:
	m.StepsLeft = b - 1
	Fn4543(m, o)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[1]))
		A = af
		goto A
	}
B:
	m.StepsLeft = b
	return
C:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if G == ap {
		goto D
	}
	H = G
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 13
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = at + 16
	goto a
h:
	goto C
d:
	n = 0
	goto h
p:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aj) <= uint32(c) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ak + c<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if al != 0 {
		n = C
		goto h
	}
	goto d
r:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ao == 0 {
		n = j
		goto h
	}
	goto s
D:
	m.StepsLeft = b - 1
	Fn4543(m, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ar
	goto E
}
func Fn4510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, w, n, o, x, e, f, y, h, z, A, B, p, C, q int32
	var D, r, s, i, E, F, g, c, G, H, I, t, u, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, d int32
	var j, W, v float64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto f
	}
	n = l1
	o = k
g:
	if o != 8 {
		goto h
	}
	e = 0
	f = l0 - 48
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	h = int32(uint32(y) >> 3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = q + (D|h)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	i = s + q
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == E {
		goto k
	}
l:
	r = i + 12
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = w
	goto g
h:
	m.StepsLeft = b - 1
	Fn4373(m, 8410458, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return d
m:
	if g == 0 {
		d = e
		goto a
	}
	if l2 != 0 {
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = base.B2i32(V != 1)
	goto a
d:
	goto m
c:
	g = 0
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(A) <= uint32(h) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = B + h<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		g = p
		goto d
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if F == 0 {
		g = i
		goto d
	}
	goto l
n:
	c = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 3 {
	case 0:
		goto b
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
	default:
		d = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	c = U + 8
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b
	return base.B2i32(T != 0)
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 17 {
		d = 1
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	m.StepsLeft = b
	return Q
s:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto b
	}
	if u == 0 {
		d = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if J != 48 {
		goto b
	}
	d = e
	goto a
q:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	v = j
w:
	if base.F64_eq(v, float64(0)) != 0 {
		d = e
		goto a
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
v:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	v = W
	goto w
}
func Fn4534(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var n, h, e, o, p, c, f, i, q, r, s, d, x, j, g, k int32
	var t, u, y, l, v, z, w int32
	n = *(*int32)(unsafe.Add(b, _consts[198]))
	h = *(*int32)(unsafe.Add(b, _consts[201]))
	if n != h+1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	if h != 0 {
		goto d
	}
	w = 1
e:
	*(*int32)(unsafe.Add(b, _consts[198])) = w
	*(*int32)(unsafe.Add(b, _consts[200])) = 0
	goto c
d:
	e = *(*int32)(unsafe.Add(b, _consts[199]))
	o = 2
	p = 4
	c = e + p
	f = e + n<<(uint(o)%32) - p
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(f) {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(b, _consts[201]))
	w = z + 1
	goto e
f:
	i = c - 4
	q = c + (-4 - e)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = q + r
	d = i + r
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if x&3 != 1 {
		i = d
		q = s
		goto h
	}
	j = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = j - 4
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k&3 == 1 {
		j = g
		goto i
	}
	t = g + 4
	if uint32(t) <= uint32(d) {
		c = d
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	u = k & -4
	y = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = s >> 2
	if 524288 <= uint32(l) {
		goto j
	}
	v = l
k:
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = y&-1073740801 + v<<10
	if uint32(e+h<<(uint(o)%32)) < uint32(g) {
		c = i + 8
		f = g
		goto a
	}
	goto g
j:
	v = l&524287 | 524288
	goto k
}
func Fn4564(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, l, n, f, h, o, p, x, i, y, z, g, q, j int32
	var r, s, A, k, e, d, B, t, C, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if uint32(l0) <= 9 {
		goto a
	}
	l = c + 15
	if l0 < 0 {
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(z)
	g = l0
	q = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q - 1
	r = 10
	s = base.I32_div_u_s(g, r)
	A = g - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(A)
	if 9 < uint32(g) {
		g = s
		q = j
		goto c
	}
	k = j
d:
	e = l - k
	m.StepsLeft = a - 1
	d = Fn4873(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	t = d + 16
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 534
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(e+t))) = uint8(C)
	u = d
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	w = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[209])))
	u = w
	goto h
b:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(n)
	f = n - l0
	h = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 10
	p = base.I32_div_u_s(f, o)
	x = f - p*o | 48
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(x)
	i = h - 1
	if 9 < uint32(f) {
		f = p
		h = i
		goto i
	}
	y = 45
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(y)
	k = i
	goto d
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, t, k, e)
	goto g
}
func Fn4569(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, n, o, p, q, r, f, s, t, u, v int32
	var w, x, y, z, A, B, C int32
	var D, E, g, F, h, e float64
	i = m.G0
	d = i - 32
	m.G0 = d
	c = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch j - 3 {
	case 0:
		goto d
	case 1:
		goto e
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
	e = float64(0)
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
d:
	e = float64(1)
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, f, d+16, 5)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto l
	}
m:
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if B == 5 {
		goto n
	}
	h = float64(1)
o:
	e = h
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if r != 0 {
		goto p
	}
	g = float64(0)
q:
	e = g
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn286(m, o+16, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = E
	goto a
f:
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	e = D
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = base.F64_convert_i32_s(l)
	goto a
b:
	m.StepsLeft = b
	return float64(0)
p:
	g = float64(1)
	goto q
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430418, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto m
n:
	h = F
	goto o
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = n | o<<4&240
	switch e - 68 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch e - 84 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = 2
	}
c:
	return d
b:
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
	goto c
a:
	j = 5
	goto d
f:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
h:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
e:
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto i
	case 1:
		d = f
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
j:
	h = base.I32_div_s(c, b)
	if c == h*b {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto d
}
func Fn4635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, z, c, R, S, T, h, f, i, U, V, g, W, X int32
	var A, B, j, k, l, n, Y, Z, C, D, o, aa, e, ab, E, F int32
	var p, q, r, s, ac, ad, G, H, t, ae, u, I, v, w, J, K int32
	var L, x, N, O, af, y, ag int32
	_ = S
	P = m.G0
	d = P - 32
	m.G0 = d
	Q = m.G0
	z = 16
	c = Q - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + z
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	m.StepsLeft = b - 1
	S = Fn4637(m, l0, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 10216832
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if U == h {
		goto j
	}
k:
	f = f + 8
	goto i
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b - 1
	Fn4365(m, 8192, y, d+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	goto a
e:
	y = 8561407
	goto b
f:
	y = 8560397
	goto b
l:
	if base.B2i32(i != 0) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8501489, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = c + 16
	goto l
c:
	goto n
j:
	m.StepsLeft = b - 1
	V = Fn4594(m, T, h, i, h)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	goto k
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch g {
	case 0:
		goto a
	case 1:
		goto o
	default:
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0+g)+14)))
	if X == 24412 {
		goto e
	}
	if g == 3 {
		goto p
	}
	e = g
q:
	if 4 <= uint32(e) {
		goto r
	}
	if e == 2 {
		goto s
	}
	u = e
t:
	if uint32(u) < 3 {
		goto a
	}
	I = u
u:
	v = l0 + I + 13
	w = 8422794
	J = 3
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K == L {
		goto w
	}
	O = K - L
x:
	if O != 0 {
		goto a
	}
y:
	y = 8560439
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if W != 95 {
		goto a
	}
	goto e
p:
	A = l0 + 16
	B = 8408626
	if A == B {
		goto z
	}
	j = A
	k = B
	l = 3
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto B
	}
	n = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[49]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[49]))))
	if C == D {
		j = j + n
		k = k + n
		l = l - n
		goto A
	}
	o = C - D
g:
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = aa
	goto q
z:
	o = 0
	goto g
B:
	o = 0
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+e)+12))
	if ab == 1952803932 {
		goto f
	}
	I = e
	goto u
s:
	E = l0 + 16
	F = 8422795
	if E == F {
		goto C
	}
	p = E
	q = F
	r = 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto E
	}
	s = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[49]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[49]))))
	if G == H {
		p = p + s
		q = q + s
		r = r - s
		goto D
	}
	t = G - H
h:
	if t == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = ae
	goto t
C:
	t = 0
	goto h
E:
	t = 0
	goto h
w:
	x = 1
	N = J - x
	if N != 0 {
		v = v + x
		w = w + x
		J = N
		goto v
	}
	O = 0
	goto x
d:
	m.StepsLeft = b
	return
}
func Fn4651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, c, k, l, n, u, v, o, e, w, p, q, f, r int32
	var i, s, x, y, z, d, A, B, C, D, j int32
	_, _ = y, C
	g = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	c = g
	k = l1 + 12
	l = -1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + 1
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(u) <= uint32(n) {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	o = *(*int32)(unsafe.Add(b, uint32(v)+8))
	m.StepsLeft = a - 1
	e = Fn4649(m, l0, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e == 0 {
		j = g
		goto d
	}
	p = 7
	if e&p != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		i = 8501428
		goto a
	}
	f = c | e
	r = 96
	if f&r == r {
		goto j
	}
	switch l0 {
	case 0, 3:
		goto e
	default:
		d = f
	}
b:
	if d == 0 {
		j = g
		goto d
	}
	if e&c == 0 {
		c = d
		k = k + 4
		l = n
		goto f
	}
	A = *(*int32)(unsafe.Add(b, _consts[211]))
	B = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(b, uint32(h))) = B
	m.StepsLeft = a - 1
	C = Fn519(m, A, 0, 8501349, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	j = g
d:
	m.G0 = h + 16
	m.StepsLeft = a
	return j
g:
	j = c
	goto d
c:
	m.StepsLeft = a
	return 0
a:
	s = 0
	x = *(*int32)(unsafe.Add(b, _consts[211]))
	m.StepsLeft = a - 1
	y = Fn498(m, x, i, s)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = s
	goto b
h:
	q = c & p
	goto i
e:
	if c&7168 == 0 {
		d = f
		goto b
	}
	if e&7168 == 0 {
		d = f
		goto b
	}
	i = 8501428
	goto a
j:
	switch l0 {
	case 0:
	case 1:
		i = 8496879
		goto a
	default:
		d = f
		goto b
	case 3:
		goto e
	}
	i = 8389238
	goto a
}
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, z, A, e, V, W, B, X, Y, C, Z, aa, k, D, d int32
	var E, ab, ac, l, n, ad, F, o, G, g, h, ae, H, af, ag, I int32
	var p, J, q, K, ah, ai, L, aj, ak, r, al, am, an, c, s, N int32
	var ao, ap, t, u, aq, O, v, P, i, j, ar, Q, as, at, R, w int32
	var S, x, T, au, av, aw, ax, ay, az, y int32
	_, _, _, _ = ab, ao, aw, ay
	U = m.G0
	f = U - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[213]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	W = *(*int32)(unsafe.Add(a, _consts[214]))
	B = base.B2i32(V&4 == 0) | int32(uint32(W&32768)>>15)
	if B != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = b - 1
	C = Fn4436(m, A, z, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C == 0 {
		k = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aa
b:
	if k == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	r = Fn374(m, e, l2, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, _consts[213]))
	if B != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn4459(m, s, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	y = 0
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return y
k:
	m.StepsLeft = b - 1
	X = Fn4456(m, A, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		k = X
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, _consts[213]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto p
	}
	l = E
q:
	n = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(ad|l)<<2)))
	if F == -1 {
		goto e
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == d {
		q = o
		goto f
	}
	g = o
	h = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ae != l) != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn6380(m, h+16, d+16, H)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		q = g
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == -1 {
		goto e
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != d {
		g = p
		h = J
		goto r
	}
	q = p
f:
	K = q
s:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn676(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	ab = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = ac
	goto q
e:
	K = 0
	goto s
m:
	m.StepsLeft = b - 1
	Fn384(m, e, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = e
	goto d
n:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn384(m, r, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = r
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto t
	}
	t = N
u:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	O = *(*int32)(unsafe.Add(a, uint32(u+(aq|t)<<2)))
	if O == -1 {
		goto h
	}
	v = O + u
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P == c {
		x = v
		goto i
	}
	i = v
	j = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ar != t) != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != as {
		goto j
	}
	m.StepsLeft = b - 1
	at = Fn6380(m, j+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		x = i
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == -1 {
		goto h
	}
	w = R + u
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S != c {
		i = w
		j = S
		goto v
	}
	x = w
i:
	T = x
w:
	au = *(*int32)(unsafe.Add(a, _consts[213]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aw = Fn4456(m, au, T, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	ao = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = ap
	goto u
h:
	T = 0
	goto w
}
func Fn4664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, w, x, f, y, z, d, g, k, c, A, B, l, n, o int32
	var p, q, h, r, s, C, t, D, u, v, i int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 == 0 {
		i = j
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = x
f:
	u = t
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	i = v
a:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = D
	v = -1
	goto g
i:
	f = l0 + 16
	if 3 <= uint32(e) {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8487472, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w == 0 {
		goto i
	}
	goto e
l:
	d = l0 + 17
	g = e - 2
	m.StepsLeft = b - 1
	k = Fn6379(m, d, 0, g)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
	c = g
n:
	if uint32(c) < uint32(g) {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8487443, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y != 0 {
		goto l
	}
	goto k
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	n = c + d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o - c - 2
	m.StepsLeft = b - 1
	q = Fn6379(m, n, l, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto r
	}
	h = p
s:
	if h+c+2 != o {
		goto t
	}
	r = 0
u:
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + s + 2
	if l3 == 0 {
		i = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = C - s - 2
	goto f
m:
	c = k - d
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+f+1))))
	if A == 0 {
		goto q
	}
	goto p
r:
	h = q - n
	goto s
t:
	r = h + 1
	goto u
h:
	m.StepsLeft = b
	return -1
}
func Fn4679(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, t, e, l, h, u, n, v, o, w, i, f int32
	var a, p, j, q, b, r, k, s float64
	g = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	switch l - 5 {
	case 0:
		goto e
	default:
		n = l
	case 2:
		f = g
		goto a
	}
f:
	if n != 6 {
		goto b
	}
	*(*int64)(unsafe.Add(d, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(d, uint32(l0)))
	m.StepsLeft = c - 1
	o = Fn4619(m, v, 0, e+8)
	d = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if o == 0 {
		f = g
		goto a
	}
	if o != 5 {
		goto b
	}
	b = *(*float64)(unsafe.Add(d, uint32(e)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		i = 0
		goto c
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(b)
c:
	if base.F64_ne(base.F64_convert_i32_s(i), b) != 0 {
		f = g
		goto a
	}
b:
	f = 1
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
e:
	a = *(*float64)(unsafe.Add(d, uint32(l0)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(a)&9223372036854775807) {
		h = 0
		goto d
	}
	if base.F64_lt(a, float64(-2.147483648e+09))|base.F64_gt(a, float64(2.147483647e+09)) != 0 {
		goto i
	}
	h = base.I32_trunc_sat_f64_s(a)
d:
	if base.F64_ne(base.F64_convert_i32_s(h), a) != 0 {
		f = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	n = u
	goto f
i:
	p = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(a, base.F64_mul(base.F64_trunc(base.F64_mul(a, float64(2.3283064365386963e-10))), p)), a)
	if base.F64_lt(j, float64(0)) != 0 {
		goto j
	}
	q = j
k:
	h = base.I32_trunc_sat_f64_u(q)
	goto d
j:
	q = base.F64_add(base.F64_ceil(j), p)
	goto k
g:
	m.StepsLeft = c
	return 0
h:
	r = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), r)), b)
	if base.F64_lt(k, float64(0)) != 0 {
		goto l
	}
	s = k
m:
	i = base.I32_trunc_sat_f64_u(s)
	goto c
l:
	s = base.F64_add(base.F64_ceil(k), r)
	goto m
}
func Fn4733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, q, r, g, k, s, e, c, h, d, t, u, v, w, l int32
	var x, y, z, A, n, B, C, D, f, E, F, o, G, H, i int32
	_ = p
	p = 11294888
	j = *(*int32)(unsafe.Add(a, _consts[215]))
	if j <= 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[216]))
	r = *(*int32)(unsafe.Add(a, _consts[217]))
	g = q + r*(j-1)
g:
	if g == 0 {
		goto c
	}
	k = l1 + 8
	s = *(*int32)(unsafe.Add(a, _consts[216]))
	e = l0
	c = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(c) {
		goto i
	}
j:
	m.StepsLeft = b
	return base.B2i32(e == 0)
c:
	m.StepsLeft = b
	return 1
f:
	g = 0
	goto g
b:
	e = i
	c = c - 12
	goto h
d:
	if e < 2 {
		goto c
	}
	if h != 0 {
		goto k
	}
l:
	i = e - 1
	goto b
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h - 159 {
	case 0:
		goto m
	case 1, 2:
		goto d
	case 3:
		goto n
	default:
	}
	if h != 62 {
		goto d
	}
	goto j
m:
	m.StepsLeft = b - 1
	n = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 671
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	i = e
	goto b
n:
	m.StepsLeft = b - 1
	d = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(u)
	v = 162
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	if l1 == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(l)
	if l == 1 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	i = e
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	x = Fn4675(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	goto e
k:
	m.StepsLeft = b - 1
	f = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(F)
	o = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	*(*uint8)(unsafe.Add(a, uint32(f)+25)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	goto l
}
func Fn4823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, W, X, w, x, o, p, Y, Z, y, z, A, B, i, q int32
	var aa, j, ab, ac, ad, ae, C, r, af, D, E, ag, ah, ai, s, F int32
	var aj, ak, f, G, al, am, an, k, ao, l, ap, H, n, aq, t, d int32
	var I, J, K, L, u, N, O, P, v, Q, R, ar, g, e, h, as int32
	var S, T, at, au, U int32
	_ = al
	V = m.G0
	c = V - 1024
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[218]))
	if W == 0 {
		goto g
	}
h:
	m.G0 = c + 1024
	m.StepsLeft = b
	return
g:
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	if X != 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[219])))
	if ag == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, _consts[36]))
	ai = *(*int32)(unsafe.Add(a, _consts[220]))
	s = ah
	F = ai
k:
	if s != 0 {
		f = s
		G = F
		goto l
	}
j:
	aj = *(*int32)(unsafe.Add(a, _consts[51]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	f = ak
	G = 0
l:
	m.StepsLeft = b - 1
	al = Fn6366(m, c, 1024, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an == 0 {
		goto m
	}
	k = c + 1
	if k&3 == 0 {
		d = k
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ao == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		d = l
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap == 0 {
		g = l
		goto b
	}
	H = 3
	n = c + H
	if n&H == 0 {
		d = n
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aq == 0 {
		g = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		g = t
		goto b
	}
	d = t
a:
	I = d - 5
	J = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	u = J + K
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = u
		goto n
	}
	P = L
	v = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar != 0 {
		P = R
		v = v + Q
		goto o
	}
	g = R
b:
	e = g - c
p:
	m.StepsLeft = b - 1
	h = Fn4825(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	S = h + 16
	if e != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[221])) = h
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(T)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 == T {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[222])) = G
	*(*int32)(unsafe.Add(a, _consts[223])) = f
	U = 1
	*(*int32)(unsafe.Add(a, _consts[218])) = U
	*(*uint8)(unsafe.Add(a, _consts[189])) = uint8(U)
	goto h
i:
	w = *(*int32)(unsafe.Add(a, _consts[224]))
	if w != 0 {
		goto u
	}
	x = 11295648
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if o == 0 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto x
	}
y:
	x = o + 32
	goto v
e:
	A = *(*int32)(unsafe.Add(a, _consts[186]))
	if A == -1 {
		goto z
	}
	D = A
A:
	E = D
B:
	s = z
	F = E
	goto k
u:
	y = w
C:
	z = y
	goto e
D:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+104))
	y = Z
	goto C
w:
	z = 0
	goto e
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 1 {
		goto D
	}
	goto y
z:
	B = 11295648
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == 0 {
		goto F
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q != 0 {
		goto G
	}
H:
	B = i + 32
	goto E
I:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	if ac == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ad != 149 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ae != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[187]))
	if C != 0 {
		r = C
		goto f
	}
c:
	r = j
f:
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	D = af
	goto A
F:
	E = 0
	goto B
G:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa != 1 {
		goto I
	}
	goto H
J:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+68))
	r = ab
	goto f
d:
	m.StepsLeft = b
	return
m:
	e = 0
	goto p
q:
	base.MemoryCopy(m, S, c, e)
	goto r
s:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
	goto t
}
func Fn4831(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, e, f, h, p, q, r, s, i, t, u, g, v, w int32
	var x, y, j, z, A, k int32
	var l, n int64
	_ = w
	o = m.G0
	d = o - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[225]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+148))
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if base.B2i32(uint32(f) <= uint32(e))&base.B2i32(uint32(l0) <= uint32(e-f)) == 0 {
		goto d
	}
e:
	l = *(*int64)(unsafe.Add(a, uint32(c)+240))
	if l == 0 {
		goto b
	}
	n = l - 1
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4833(m, c, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	g = Fn6404(m, l0)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	w = Fn4450(m, v, int32(uint32(g)>>3), d+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = y + l0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = g
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return k
c:
	k = 0
	goto g
f:
	m.StepsLeft = b - 1
	Fn4835(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4834(m, c, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if base.B2i32(h&1 == 0)&base.B2i32(uint32(p-f) < uint32(l0)) != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[218]))
	if q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4832(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	i = s
j:
	if i != 0 {
		goto c
	}
	goto e
i:
	i = h
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn4873(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, v, w, x, j, d, f, k, g, l, n, y, h, o, p int32
	var q, e, i, z, r, A, s, t, B, C, D, E, F, G, H int32
	c = *(*int32)(unsafe.Add(b, _consts[225]))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u != 0 {
		goto b
	}
	j = 8
	if uint32(l0) <= uint32(j) {
		goto c
	}
	d = l0
d:
	if uint32(l0) <= 3072 {
		goto e
	}
	if uint32(l0) <= 2093056 {
		goto f
	}
	m.StepsLeft = a - 1
	F = Fn4839(m, c, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
b:
	v = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return w
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = j
	goto d
g:
	m.StepsLeft = a - 1
	Fn4824(m, 8502842)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = d - 1
	if uint32(l0) <= 64 {
		goto h
	}
	k = base.I32_clz(f)
	g = int32(uint32(f)>>(uint(29-k)%32)) - k<<2 + 104
i:
	l = g << 2
	n = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[226])))
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = n + y
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(h) < uint32(o) {
		goto j
	}
	p = h
k:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	q = c + l + 20
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	B = Fn4837(m, c, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
h:
	g = int32(uint32(f) >> 3)
	goto i
j:
	p = o
	goto k
l:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(q))) = i
	m.StepsLeft = a
	return e
m:
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = e + n - 4
	A = *(*int32)(unsafe.Add(b, uint32(r)))
	s = z ^ (A ^ r)
	t = 16711935
	if i != base.I32_rotr(s&t, int32(8))|base.I32_rotr(s, int32(24))&t {
		goto g
	}
	goto n
f:
	m.StepsLeft = a - 1
	D = Fn4838(m, c, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
}
func Fn4896(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, t, u, v, w, x, y, h, i, j, k, l, z, f, n int32
	var A, e, g, B, C, o, D, p, q, E, F, r, s int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[225]))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto e
	}
	h = d
	i = d
	j = d
	k = d
	l = d
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	if z != 1 {
		goto a
	}
	f = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 30 {
		goto a
	}
	n = f << 2
	A = *(*int32)(unsafe.Add(a, uint32(n+(b+20))))
	e = A
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	o = e + C - 4
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B ^ D ^ o
	q = 16711935
	if g == base.I32_rotr(p&q, int32(8))|base.I32_rotr(p, int32(24))&q {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	Fn4824(m, 8502842)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+224))
	v = *(*int32)(unsafe.Add(a, uint32(b)+220))
	w = *(*int32)(unsafe.Add(a, uint32(b)+208))
	x = *(*int32)(unsafe.Add(a, uint32(b)+212))
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	h = y
	i = w
	j = x
	k = u
	l = v
	goto f
a:
	m.StepsLeft = c - 1
	Fn4830(m, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
h:
	f = f + 1
	goto g
c:
	m.StepsLeft = c
	return
i:
	if h|j == 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	s = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto j
k:
	r = 0
	if i == r {
		s = r
		goto l
	}
	goto d
	goto d
}
func Fn4907(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, t, u, U, V, W, g, X, h, Y, v, i, Z, j, d int32
	var w, x, y, z, k, A, B, C, l, D, E, aa, e, f, n, F int32
	var o, ab, p, ac, ad, G, ae, H, I, J, af, K, L, ag, N, q int32
	var O, r, ah, s, ai, aj, P, ak, Q, R, S, al, am int32
	_, _, _ = U, ac, ai
	T = m.G0
	c = T - 1088
	m.G0 = c
	t = 1
	if uint32(l2) <= uint32(t) {
		goto e
	}
	u = l2
f:
	m.StepsLeft = b - 1
	U = Fn308(m, l1, u, 46, 69, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 0 {
		goto g
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 0 {
		e = h
		goto b
	}
	v = 3
	i = c + v
	if i&v == 0 {
		d = i
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Z == 0 {
		e = i
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	w = d - 5
	x = d - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	k = x + y
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = k
		goto h
	}
	C = z
	l = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 0 {
		C = E
		l = l + D
		goto i
	}
	e = E
b:
	f = e - c
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto k
	}
	p = f
l:
	m.StepsLeft = b - 1
	ac = Fn4905(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = p
	I = G
	J = ae
m:
	if f != 0 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = H
	if base.B2i32(l3 == 0)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807)) != 0 {
		goto d
	}
	K = 46
	m.StepsLeft = b - 1
	L = Fn6385(m, c, K)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ag == K {
		goto p
	}
	N = 0
q:
	if N != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = O + 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(ah) {
		Q = q
		R = r
		S = O
		goto s
	}
	s = r
t:
	m.StepsLeft = b - 1
	ai = Fn4905(m, l0, s, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = s
	S = ak
s:
	al = 12334
	*(*uint16)(unsafe.Add(a, uint32(Q+S)+16)) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = R
d:
	m.G0 = c + 1088
	m.StepsLeft = b
	return
e:
	u = t
	goto f
c:
	m.StepsLeft = b
	return
g:
	f = 0
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = F + f
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(ab) {
		H = o
		I = n
		J = F
		goto m
	}
	p = o
	goto l
n:
	base.MemoryCopy(m, I+J+16, c, f)
	goto o
p:
	N = L
	goto q
r:
	s = 2
	goto t
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, s, t, u, f, v, w, x, y, g, z, A, h int32
	var d, B, j, e int32
	var C, D, E, F, k, i, l, n, o int64
	p = m.G0
	c = p - 192
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(b, _consts[227]))
	h = l1
	d = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	m.G0 = c + 192
	m.StepsLeft = a
	return
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+139)) = uint8(r)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+139)))
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn1475(m, c+160, 32, c, 128)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+184))
	i = C
h:
	l = *(*int64)(unsafe.Add(b, uint32(c)+176))
	n = *(*int64)(unsafe.Add(b, uint32(c)+160))
	o = *(*int64)(unsafe.Add(b, uint32(c)+168))
	if l|(n|o)|i == 0 {
		goto g
	}
	g = l0 + 8
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	goto d
b:
	f = c + 139
	m.StepsLeft = a - 1
	D = Fn1662(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+160)) = D
	m.StepsLeft = a - 1
	E = Fn1662(m, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+168)) = E
	m.StepsLeft = a - 1
	F = Fn1662(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+176)) = F
	m.StepsLeft = a - 1
	k = Fn1662(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+184)) = k
		i = k
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, c, l0+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 8
	if uint32(j) <= uint32(d) {
		goto i
	}
	e = d
j:
	if e != 0 {
		goto k
	}
l:
	h = e + h
	d = d - e
	goto e
i:
	e = j
	goto j
k:
	base.MemoryCopy(m, h, c, e)
	goto l
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var b, e, z, k, s, t, u, l, i, n, o, A, c, d, v, w int32
	var p, q, x, y, f, g, h, r int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b
	if base.B2i32(l2 < b)|base.B2i32(uint32(l1) <= uint32(e)) == b {
		goto e
	}
	t = e
	u = 0
f:
	l = l3
	i = t
	n = u
	o = b
b:
	if uint32(l1) <= uint32(i) {
		r = b
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 9 < uint32((A-48)&255) {
		r = b
		goto c
	}
	c = i
	d = b
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((v-48)&255) {
		goto d
	}
	w = c + 1
	p = d*10 + v - 48
	if uint32(p) <= uint32(l) {
		c = w
		d = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l4
	f = w
	g = p
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = h
c:
	m.StepsLeft = j
	return r
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch z - 43 {
	case 0:
		goto h
	default:
		l = l3
		i = e
		n = b
		o = b
		goto b
	case 2:
	}
	s = 1
	t = e + s
	u = s
	goto f
h:
	k = 1
	l = l3 - l2
	i = e + k
	n = k
	o = k
	goto b
d:
	q = 1
	x = 0
	if base.B2i32(n == x)|base.B2i32(l2 < x) != 0 {
		f = c
		g = d
		h = q
		goto a
	}
	if d == 0 {
		goto i
	}
	if o != 0 {
		goto j
	}
	if l2 < d {
		goto k
	}
	f = c
	g = l2 - d + 1
	h = q
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 126
	y = 0
	f = c
	g = y
	h = y
	goto a
j:
	f = c
	g = l2 + d
	h = q
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 115
	f = c
	g = d
	h = 0
	goto a
}
func Fn4959(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, e, i, j, f, g, k, l, n, o, p, q, r, s, h int32
	var t, u, v, w int32
	a = l0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto c
	case 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto b
	case 10, 11, 12, 14:
		goto e
	case 21, 26:
		goto f
	case 36, 38, 40, 42, 44:
		goto g
	case 49:
		goto h
	case 51, 52:
		goto i
	default:
	}
	if 2 <= uint32(d-4) {
		goto b
	}
i:
	if l1 == 0 {
		goto b
	}
c:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[228]))))
	a = a + w
	goto a
j:
	m.StepsLeft = c
	return a
b:
	goto j
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[228]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = u + (a + v)
	goto a
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if q != 149 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	h = r + (a + s<<8)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t != 121 {
		goto b
	}
	a = h + 3
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	a = o + (a + p<<8) + 4
	goto a
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = l + (a + n<<8)
	goto a
e:
	if l1 == 0 {
		goto b
	}
	e = a
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	f = i + (e + j<<8)
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if g == 120 {
		e = f
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[228]))))
	a = f + k
	goto a
}
func Fn4973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, G, h, H, i, I, q, j, J, l, d, r, s, t, u int32
	var n, v, w, x, o, y, z, K, e, A, L, f, B, C, N, D int32
	var g, E, F, O, k int32
	if l1 == 0 {
		goto f
	}
	switch l0 {
	case 0, 9, 14:
		goto g
	case 1, 8, 13:
		goto h
	default:
		k = -34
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
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 15:
		goto q
	}
d:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
o:
	g = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = l1 + g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[230]))))
	if F != 0 {
		goto s
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(O)
	k = g + 1
	goto d
e:
	m.StepsLeft = b
	return D + 1
n:
	L = *(*int32)(unsafe.Add(a, _consts[229]))
	f = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l1 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L+f))))
	if C != 0 {
		goto u
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(N)
	D = f
	goto e
v:
	c = *(*int32)(unsafe.Add(a, _consts[229]))
	if c&3 == 0 {
		d = c
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G == 0 {
		goto w
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		e = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		e = i
		goto c
	}
	q = 3
	j = c + q
	if j&q == 0 {
		d = j
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		e = j
		goto c
	}
	l = c + 4
	if l&3 != 0 {
		e = l
		goto c
	}
	d = l
b:
	r = d - 5
	s = d - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto x
	}
	x = u
	o = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 0 {
		x = z
		o = o + y
		goto y
	}
	e = z
c:
	A = e - c
z:
	D = A
	goto e
f:
	p = -34
	if 15 < uint32(l0) {
		k = p
		goto d
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		m.StepsLeft = b
		return 4
	}
	if l0 == 10 {
		goto v
	}
	if l0 != 11 {
		k = p
		goto d
	}
	m.StepsLeft = b
	return 17
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1088
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 250
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10000000
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20000000
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10000000
	goto a
w:
	A = 0
	goto z
u:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	f = f + 1
	goto t
s:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	g = g + 1
	goto r
}
func Fn4978(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ag, i, B, ah, C, d, b, ai, g, aj, ak, al, am, an, D, ao int32
	var E, ap, F, aq, G, ar, H, I, as, at, au, av, aw, ax, J, j int32
	var e, c, ay, h, az, aA, aB, aC, aD, K, aE, L, aF, N, aG, O int32
	var aH, P, Q, aI, aJ, aK, aL, aM, aN, R, k, p, aO, S, aP, T int32
	var aQ, w, l, aR, aS, q, aT, t, aU, u, aV, v, aW, x, n, U int32
	var V, W, X, y, Y, Z, aa, z, ab, ac, aX, r, o, s, aY, ad int32
	var aZ, a0, a1, A, ae, af int32
	ag = m.G0
	i = ag - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == 0 {
		goto k
	}
	ae = B
l:
	m.G0 = i + 16
	m.StepsLeft = f
	return ae
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = i + 8
	if 0|b == C {
		goto m
	}
	if d == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if ai != 1346589253 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g&1 == 0 {
		goto p
	}
	switch int32(19) {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 21:
		goto L
	case 22:
		goto M
	case 23:
		goto N
	case 24:
		goto O
	case 25:
		goto P
	case 26:
		goto Q
	default:
		J = -34
	}
R:
	j = J
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = i + 12
	if 0|c == 0 {
		goto S
	}
	if e == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ay != 1346589253 {
		goto U
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if h&1 == 0 {
		goto V
	}
	switch int32(18) {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	case 10:
		goto ag
	case 11:
		goto ah
	case 12:
		goto ai
	case 13:
		goto aj
	case 14:
		goto ak
	case 15:
		goto al
	case 16:
		goto am
	case 17:
		goto an
	case 18:
		goto ao
	case 19:
		goto ap
	case 20:
		goto aq
	case 21:
		goto ar
	case 22:
		goto as
	case 23:
		goto at
	case 24:
		goto au
	case 25:
		goto av
	case 26:
		goto aw
	default:
		R = -34
	}
ax:
	k = R
d:
	p = 0
	aO = base.B2i32(j < p)
	if base.B2i32(aO == p)&base.B2i32(p <= k) == p {
		goto ay
	}
	m.StepsLeft = f - 1
	T = Fn4880(m, ah+1, 4)
	a = m.M
	f = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	w = l0
az:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if w == 0 {
		A = T
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	q = l + 2
	if q&3 == 0 {
		n = q
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aT == 0 {
		goto aA
	}
	af = 3
	t = l + af
	if t&af == 0 {
		n = t
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aU == 0 {
		r = t
		goto f
	}
	u = l + 4
	if u&3 == 0 {
		n = u
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aV == 0 {
		r = u
		goto f
	}
	v = l + 5
	if v&3 == 0 {
		n = v
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aW == 0 {
		r = v
		goto f
	}
	x = l + 6
	if x&3 != 0 {
		r = x
		goto f
	}
	n = x
e:
	U = n - 5
	V = n - 4
aB:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	W = 4
	X = U + W
	y = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = y
		goto aB
	}
	aa = X
	z = y
aC:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ab = 1
	ac = aa + ab
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aX != 0 {
		aa = ac
		z = z + ab
		goto aC
	}
	r = ac
f:
	o = r - q
aD:
	m.StepsLeft = f - 1
	s = Fn4873(m, o&-8+24)
	a = m.M
	f = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ad = s + 16
	if o != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(T+aR<<10+aS<<2))) = s
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ad))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0 + a1
	w = w - 1
	goto az
m:
	j = 4
	goto c
n:
	j = -51
	goto c
o:
	j = -31
	goto c
p:
	j = -32
	goto c
h:
	j = -55
	goto c
a:
	J = 0
	goto R
M:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	goto a
K:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 112
	goto a
H:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	goto a
I:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	goto a
G:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	goto a
F:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == -1 {
		goto h
	}
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>13) & 1
	goto a
B:
	if g&128 != 0 {
		goto aG
	}
	H = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>7) & 1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>10) & 1
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G == -1 {
		goto h
	}
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>11) & 1
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>22) & 1
	goto a
O:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq<<3 + 88
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = (d + 20) & (g << 25 >> 31)
	goto a
v:
	if g&16 != 0 {
		goto aI
	}
	F = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto a
w:
	if g&16 != 0 {
		goto aK
	}
	E = int32(uint32(g)>>8) & 2
aL:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto a
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	goto a
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != -1 {
		goto a
	}
	goto h
u:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	goto a
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	goto a
s:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	goto a
aK:
	E = 1
	goto aL
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+88))
	F = ap
	goto aJ
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+92))
	H = ar
	goto aH
S:
	k = 4
	goto d
T:
	k = -51
	goto d
U:
	k = -31
	goto d
V:
	k = -32
	goto d
i:
	k = -55
	goto d
b:
	R = 0
	goto ax
as:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	goto b
aq:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 112
	goto b
an:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	goto b
ao:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	goto b
am:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto b
al:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	goto b
ak:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == -1 {
		goto i
	}
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>13) & 1
	goto b
ah:
	if h&128 != 0 {
		goto aM
	}
	P = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>7) & 1
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & 1
	goto b
av:
	O = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == -1 {
		goto i
	}
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>11) & 1
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>22) & 1
	goto b
au:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG<<3 + 88
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = (e + 20) & (h << 25 >> 31)
	goto b
ab:
	if h&16 != 0 {
		goto aO
	}
	N = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	goto b
ac:
	if h&16 != 0 {
		goto aQ
	}
	L = int32(uint32(h)>>8) & 2
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto b
aw:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	goto b
ar:
	K = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != -1 {
		goto b
	}
	goto i
aa:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	goto b
Z:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	goto b
Y:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto b
X:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	goto b
W:
	az = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto b
aQ:
	L = 1
	goto aR
aO:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+88))
	N = aF
	goto aP
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+92))
	P = aH
	goto aN
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	ae = A
	goto l
ay:
	if j < p {
		goto aS
	}
	S = k
aT:
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	m.StepsLeft = f - 1
	Fn6150(m, 0, 2, 8516605, i)
	a = m.M
	f = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	A = C
	goto j
aS:
	S = j
	goto aT
g:
	m.StepsLeft = f
	return 0
aA:
	o = 0
	goto aD
aE:
	base.MemoryCopy(m, ad, q, o)
	goto aF
}
func Fn5049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var k, s, a, l, t, b, e, f, g, n, c, h, i, o, j, p int32
	var q, r, u int32
	_ = t
	k = l0 + l2&-8
	s = *(*int32)(unsafe.Add(d, uint32(k)))
	a = l2 & 7
	l = a << 3
	t = base.B2i32(uint32(a) < 4)
	if uint32(a) < 4 {
		b = l1 << (uint(l) % 32)
	} else {
		b = 0
	}
	e = (int32(uint32(b)>>1)^b)&572662306*3 ^ b
	f = (int32(uint32(e)>>2)^e)&202116108*5 ^ e
	g = (int32(uint32(f)>>4)^f)&15728880*17 ^ f
	n = (int32(uint32(g)>>8)^g)&65280*257 ^ g
	if uint32(a) < 4 {
		c = 0
	} else {
		c = l1 << (uint(l-32) % 32)
	}
	h = (int32(uint32(c)>>1)^c)&572662306*3 ^ c
	i = (int32(uint32(h)>>2)^h)&202116108*5 ^ h
	o = 4
	j = (int32(uint32(i)>>(uint(o)%32))^i)&15728880*17 ^ i
	p = (int32(uint32(j)>>8)^j)&65280*257 ^ j
	q = 16
	*(*int32)(unsafe.Add(d, uint32(k))) = s ^ (n&65535 | p<<(uint(q)%32))
	r = l0 + (l2|o)&-4
	u = *(*int32)(unsafe.Add(d, uint32(r)))
	*(*int32)(unsafe.Add(d, uint32(r))) = u ^ (p&-65536 | int32(uint32(n)>>(uint(q)%32)))
	return
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, d, c, C, e, n, o, f, p, q, r, g, s, t, u int32
	var h, v, w, x, y, i, j, k, l, z, A, D int32
	B = m.G0
	b = B - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l4 != 0 {
		base.MemoryCopy(m, b+8+l3, l2, l4)
	} else {
	}
	d = 3
	c = l0 + l1<<(uint(d)%32)
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 1
	o = 572662306
	f = (int32(uint32(e)>>(uint(n)%32))^e)&o*d ^ e
	p = 2
	q = 202116108
	r = 5
	g = (int32(uint32(f)>>(uint(p)%32))^f)&q*r ^ f
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(g)>>(uint(s)%32))^g)&t*u ^ g
	v = 8
	w = 65280
	x = 257
	y = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = (int32(uint32(i)>>(uint(n)%32))^i)&o*d ^ i
	k = (int32(uint32(j)>>(uint(p)%32))^j)&q*r ^ j
	l = (int32(uint32(k)>>(uint(s)%32))^k)&t*u ^ k
	z = (int32(uint32(l)>>(uint(v)%32))^l)&w*x ^ l
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = C ^ (y&65535 | z<<(uint(A)%32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D ^ (z&-65536 | int32(uint32(y)>>(uint(A)%32)))
	return
}
func Fn5145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var d, s, t, u, v, w, x, j, y, k, e, f, g, h, i, c int32
	var l, z, n, o, p, q, r, A int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		j = base.I32_rotl(t, int32(7)) + base.I32_rotl(u, int32(1)) + base.I32_rotl(v, int32(12)) + base.I32_rotl(w, int32(18))
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		j = x + 374761393
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = l1 + 24
	e = k
	f = d & 15
	g = j + y
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(f) <= 3 {
			break
		}
		r = 4
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		e = e + r
		f = f - r
		g = base.I32_rotl(A*-1028477379+g, int32(17)) * 668265263
		continue
		break
	}
	h = k + d&12
	i = d & 3
	c = g
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 0 {
			l = 1
			z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			h = h + l
			i = i - l
			c = base.I32_rotl(z*374761393+c, int32(11)) * -1640531535
			continue
		}
		break
		break
	}
	n = (int32(uint32(c)>>15) ^ c) * -2048144777
	o = (int32(uint32(n)>>13) ^ n) * -1028477379
	p = int32(uint32(o)>>16) ^ o
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotr(p&q, int32(8)) | base.I32_rotr(p, int32(24))&q
	m.StepsLeft = b
	return
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, af, F, ag, G int64
	var i, j, ah, q, H, c, r, s, t, u, ai, v, I, J, w, K int32
	var L, k, e, N, O, x, P, Q, l, R, S, d, T, y, z, A int32
	var aj, B, U, V, C, W, X, n, f, Y, Z, D, aa, o, g, ab int32
	var ac, p, ad, h, E int32
	if l1 != 0 {
		ae = *(*int64)(unsafe.Add(b, uint32(l0)+528))
		*(*int64)(unsafe.Add(b, uint32(l0)+528)) = ae + base.I64_extend_i32_u(l2)
		i = *(*int32)(unsafe.Add(b, uint32(l0)+512))
		j = 256 - i
		if uint32(l2) <= uint32(j) {
			if l2 != 0 {
				base.MemoryCopy(m, l0+i+256, l1, l2)
			} else {
			}
			ah = *(*int32)(unsafe.Add(b, uint32(l0)+512))
			E = ah + l2
		} else {
			q = l1 + l2
			H = *(*int32)(unsafe.Add(b, uint32(l0)+560))
			if H != 0 {
				c = H
			} else {
				c = l0 - -64
			}
			if i != 0 {
				r = l0 + 256
				if j != 0 {
					base.MemoryCopy(m, r+i, l1, j)
				} else {
				}
				s = l0 + 520
				t = *(*int32)(unsafe.Add(b, uint32(l0)+536))
				u = 4
				ai = *(*int32)(unsafe.Add(b, uint32(l0)+540))
				v = *(*int32)(unsafe.Add(b, uint32(s)))
				I = c + v<<3
				J = t - v
				if uint32(u) < uint32(J) {
					Q = r
					l = u
					R = I
					S = v
				} else {
					w = r
					K = u
					L = I
					k = J
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						m.StepsLeft = a - 1
						Fn5171(m, l0, w, L, k)
						b = m.M
						a = m.StepsLeft
						e = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if e != 64 {
								N = l0 + e
								af = *(*int64)(unsafe.Add(b, uint32(c+ai+e)))
								F = *(*int64)(unsafe.Add(b, uint32(N)))
								*(*int64)(unsafe.Add(b, uint32(N))) = (af ^ int64(uint64(F)>>47) ^ F) * 2654435761
								e = e + 8
								continue
							}
							break
							break
						}
						O = w + k<<6
						x = K - k
						if uint32(t) <= uint32(x) {
							w = O
							K = x
							L = c
							k = t
							continue
						}
						break
						break
					}
					P = 0
					*(*int32)(unsafe.Add(b, uint32(s))) = P
					Q = O
					l = x
					R = c
					S = P
				}
				if l != 0 {
					m.StepsLeft = a - 1
					Fn5171(m, l0, Q, R, l)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(s))) = l + S
				} else {
				}
				*(*int32)(unsafe.Add(b, uint32(l0)+512)) = 0
				d = l1 + j
			} else {
				d = l1
			}
			T = q - d
			if 257 <= T {
				y = l0 + 520
				z = *(*int32)(unsafe.Add(b, uint32(l0)+536))
				A = int32(uint32(d^-1+q) >> 6)
				aj = *(*int32)(unsafe.Add(b, uint32(l0)+540))
				B = *(*int32)(unsafe.Add(b, uint32(y)))
				U = c + B<<3
				V = z - B
				if uint32(A) < uint32(V) {
					o = d
					g = A
					ab = U
					ac = B
				} else {
					C = d
					W = A
					X = U
					n = V
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						m.StepsLeft = a - 1
						Fn5171(m, l0, C, X, n)
						b = m.M
						a = m.StepsLeft
						f = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if f != 64 {
								Y = l0 + f
								ag = *(*int64)(unsafe.Add(b, uint32(c+aj+f)))
								G = *(*int64)(unsafe.Add(b, uint32(Y)))
								*(*int64)(unsafe.Add(b, uint32(Y))) = (ag ^ int64(uint64(G)>>47) ^ G) * 2654435761
								f = f + 8
								continue
							}
							break
							break
						}
						Z = C + n<<6
						D = W - n
						if uint32(z) <= uint32(D) {
							C = Z
							W = D
							X = c
							n = z
							continue
						}
						break
						break
					}
					aa = 0
					*(*int32)(unsafe.Add(b, uint32(y))) = aa
					o = Z
					g = D
					ab = c
					ac = aa
				}
				if g != 0 {
					m.StepsLeft = a - 1
					Fn5171(m, l0, o, ab, g)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(y))) = g + ac
					p = o + g<<6
				} else {
					p = o
				}
				base.MemoryCopy(m, l0+448, p+-64, int32(64))
				ad = p
				h = q - p
			} else {
				ad = d
				h = T
			}
			if h == 0 {
				E = h
			} else {
				base.MemoryCopy(m, l0+256, ad, h)
				E = h
			}
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+512)) = E
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, n, o, x, y, z, e, f, i, A, p, B, C, D, E int32
	var q, r, F, s, t, G, H, I, c, j, J, K, k, L, N, O int32
	var P, g, h, l, Q, u, R, S, T, U, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	o = 2
	x = int32(uint32(n) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	z = y<<3&56 | n<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(z)
	e = d + 8
	f = l1 + 32
	i = o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto c
	}
	r = 118
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = int32(uint32(F)>>3) & 127
	if uint32(s) < uint32(r) {
		goto d
	}
	t = 246
e:
	m.StepsLeft = b - 1
	Fn5177(m, l1, 10412160, t-s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5177(m, l1, d+6, 10)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = 15
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I + c&j
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + int32(uint32(c)>>27)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = 31
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + int32(uint32(c)>>4)&k
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L + int32(uint32(c)>>9)&j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N + int32(uint32(c)>>13)&k
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + int32(uint32(c)>>18)&j
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P + int32(uint32(c)>>22)&k
	g = l0
	h = l1
	l = 7
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	p = 1
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(E)
	q = 4
	e = e + q
	f = f + q
	i = i - p
	goto b
d:
	t = r
	goto e
a:
	m.StepsLeft = b
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	u = 1
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(U)
	v = 4
	g = g + v
	h = h + v
	l = l - u
	goto f
}
func Fn5212(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, E, f, F, G, o, p, H, q, g, I, J, r, s, K int32
	var h, L, N, t, u, v, O, d, w, x, P, Q, i, j, R, y int32
	var z, k, l, n, A, B, C, D, S int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto g
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn678(m, f, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		y = f
		z = o
		goto c
	}
	q = p
i:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 6 {
		goto j
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn678(m, g, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		y = g
		z = r
		goto c
	}
	h = s
k:
	L = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if e == 2 {
		i = c
		j = c
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch N - 2 {
	case 0:
		goto l
	case 1:
		d = 1
		goto e
	default:
	}
	t = 3
	u = l0 + 80
	m.StepsLeft = a - 1
	v = Fn682(m, u, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v == 2 {
		k = u
		l = 2
		n = t
		goto b
	}
	d = base.B2i32(v != 0)
e:
	w = 4
	if e != w {
		i = d
		j = c
		goto d
	}
	x = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if P != 7 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(b, uint32(x)))
	i = d
	j = Q
d:
	m.StepsLeft = a - 1
	Fn5209(m, l1, q, h+16, L, i, 1, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn661(m, D, C, 0, B, A)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn660(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		A = c
		B = c
		C = c
		D = 1
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	A = k
	B = l
	C = n
	D = 9
	goto f
c:
	k = y
	l = 4
	n = z
	goto b
h:
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	q = G
	goto i
j:
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	h = J
	goto k
l:
	d = 0
	goto e
m:
	k = x
	l = 6
	n = w
	goto b
}
func Fn5381(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, g, i, t, u, j, v, c, w, k, l, h, n, o int32
	var x, f, d, e, y, p, z, A, B int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if g == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w&12582912 == 4194304 {
		goto a
	}
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	n = h - 1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		h = n
		goto f
	}
	f = o
h:
	if f == 0 {
		goto a
	}
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(z)
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[231]))
	if t == u {
		goto c
	}
	goto l
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto c
g:
	f = 0
	goto h
i:
	base.MemoryCopy(m, p, f+1, d)
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, e, i, x, y, d, l, z, n, o, A, B, j int32
	var C, D, E, F, k, f, p, G, g, h, H, q, r, s, I, J int32
	var K, L, N, O, P, Q, t int32
	_ = P
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = w
	i = v * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&4 != 0 {
		goto h
	}
i:
	if l1 == base.B2i32(l&16 == 0) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&16 != 0 {
		goto j
	}
	if o&512 != 0 {
		k = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+32))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	k = E + (F-32)&-16
d:
	f = k
k:
	if f == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p == 0 {
		goto a
	}
	if p == 10 {
		goto l
	}
	g = f
m:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if q&65280 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&15 != 8 {
		goto n
	}
	s = 0
o:
	if s == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4551(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K == 11 {
		goto q
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	P = Fn4437(m, O, y, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	t = 24
	e = e + t
	i = i - t
	goto g
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	goto r
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z != l0 {
		goto a
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(n)+36))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A + B<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 12 {
		k = j
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	f = D
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	g = G + 8
	goto m
n:
	s = r & 128
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto e
b:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	L = Fn3103(m, c, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn5516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, f, g, p, q, h, r, d, i, e, s, t int32
	var j, u, v, w, x int32
	var y, z, A int64
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if f == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if s&2 != 0 {
		goto g
	}
	if e == 0 {
		goto c
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u&33554431 == 0 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	Fn5337(m, c+16, l1, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[48]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[231]))
	if p == q {
		goto a
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		goto l
	}
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	m.StepsLeft = b - 1
	Fn5337(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	if e != 0 {
		goto h
	}
	y = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	m.StepsLeft = b - 1
	Fn5337(m, c+24, l1, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn5519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, i, j, v, w, k, x, c, y, l, n, z, A, g int32
	var B, C, D, E, h, d, o, F, e, f, G, p, q, r, H, I int32
	var J, K, L, N, O int32
	_ = L
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if i == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&16 != 0 {
		goto i
	}
	if n&512 != 0 {
		h = 0
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+32))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	h = D + (E-32)&-16
b:
	d = h
j:
	if d == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 0 {
		goto c
	}
	if o == 10 {
		goto k
	}
	e = d
l:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if p&65280 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&15 != 8 {
		goto m
	}
	r = 0
n:
	if r == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4551(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 11 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	L = Fn3103(m, l1, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8414121, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	if j != 0 {
		goto p
	}
q:
	k = 0
	m.StepsLeft = b - 1
	Fn4371(m, k, 8410174, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[231]))
	if v == w {
		goto e
	}
	goto q
h:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8414121, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l)+36))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	g = z + A<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 12 {
		h = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	d = C
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	e = F + 8
	goto l
m:
	r = q & 128
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	goto d
}
func Fn5521(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, g, q, r, h, s, i, t, u, v, w int32
	var j, e, x, y, z, A, B, C, D, E, F, k, f, G, H, I int32
	var J, K, L, N int32
	_, _ = C, L
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[48]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[231]))
	if q == r {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	u = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(w)+36))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto j
	}
	k = j
k:
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn5319(m, G, f, 0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[51]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+352))
	m.StepsLeft = b - 1
	L = Fn4437(m, I, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t != 0 {
		goto i
	}
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn5319(m, x, e, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+348))
	m.StepsLeft = b - 1
	C = Fn4437(m, z, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = F
	goto k
}
func Fn5522(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, N, v, O, e, c, P, i, f, Q, w, x, j, k, y int32
	var z, R, S, A, g, B, h, C, T, l, U, D, E, V, W, F int32
	var X, Y, n, G, Z, o, p, q, r, s, aa, H, I, J, K, ab int32
	var ac, L, t int32
	d = 0
	u = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != u {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[233]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto h
	}
	n = c
i:
	G = 1
	if n == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = G
	q = e
	r = Z + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn661(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if I == 0 {
		t = H
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if J == 0 {
		t = H
		goto e
	}
	K = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l-8)))
	ac = *(*int32)(unsafe.Add(a, uint32(J+base.B2i32(ab != 1)<<(uint(K)%32))))
	if ac != 0 {
		goto l
	}
	L = K
m:
	t = L
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto d
g:
	v = 1
	m.StepsLeft = b - 1
	Fn660(m, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		o = u
		p = d
		q = d
		r = d
		s = 0
		goto b
	}
c:
	m.StepsLeft = b
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto n
	}
	A = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto a
	}
	if g != 0 {
		A = g
		goto o
	}
	h = B
a:
	C = h
p:
	if C == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	l = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	if E != 0 {
		goto r
	}
s:
	F = 0
	m.StepsLeft = b - 1
	Fn4371(m, F, 8410174, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = b
	return
q:
	Y = *(*int32)(unsafe.Add(a, _consts[233]))
	n = Y
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto t
	}
	x = w + 1
	j = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		h = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+j)))
	if S != c {
		x = k
		j = j + 4
		goto u
	}
	h = z
	goto a
t:
	C = 0
	goto p
r:
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	W = *(*int32)(unsafe.Add(a, _consts[231]))
	if V == W {
		goto d
	}
	goto s
j:
	o = 9
	p = G
	q = e
	r = d
	s = 18
	goto b
l:
	L = 3
	goto m
}
func Fn5567(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, c, h, t, u, i, v, w, x, y, j, z int32
	var k, l, A, B, f, C, D, d, g, E, n, F, G, H, I, J int32
	var K, o int32
	_ = J
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if c == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if y&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if j == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	k = *(*int32)(unsafe.Add(a, uint32(z+j)))
	if k != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	A = Fn700(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
e:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = D
	g = C * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if F&64 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	Fn5566(m, c, G, n, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn4452(m, I, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	o = 24
	d = d + o
	g = g - o
	goto j
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, _consts[48]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	m.StepsLeft = b - 1
	Fn4371(m, i, 8410174, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[231]))
	if t == u {
		goto b
	}
	goto l
c:
	f = c + 132
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		f = l
		goto e
	}
	goto d
	goto d
}
func Fn5575(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, g, s, e, t, u, h, v, w, i, j, k int32
	var l, x, y, n, z, o, A, B, C, p, D, E, F int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-32)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto f
	}
	h = 1
	m.StepsLeft = b - 1
	v = Fn685(m, e, c+12, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	i = e
	j = 9
	k = h
g:
	l = 0
	m.StepsLeft = b - 1
	Fn661(m, j, k, l, l, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch y {
	case 0, 3:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+184))
	A = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[234]))
	if d != B {
		goto h
	}
i:
	p = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn483(m, l1, p, D, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = l0
	F = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = A
	goto c
e:
	m.StepsLeft = b - 1
	Fn660(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		j = f
		k = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto b
d:
	n = 0
	m.StepsLeft = b - 1
	Fn4371(m, n, 8503717, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, _consts[79])) = C
	goto i
}
func Fn5608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, n, g, o, p, q, r, h, s, t, i, u, d, v int32
	var j, w, x, y, z, A, B, C, D, E, F, e, G, H, k, I int32
	var J, K, L, N int32
	_, _, _ = p, y, K
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	f = l1 - 20
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	g = l2
f:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	p = Fn112(m, l1, o, f, 8409151, 9, 0, 2, g, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1-28))))
	if r != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
	if t != 0 {
		goto h
	}
i:
	d = l1 - 56
	if l2 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	j = Fn5601(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1-40)))
	if j == x {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn4451(m, j, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	g = c
	goto f
a:
	m.StepsLeft = a
	return
g:
	h = 0
	m.StepsLeft = a - 1
	Fn4371(m, h, 8503093, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = u + 1
	goto i
l:
	m.StepsLeft = a - 1
	A = Fn5602(m, c, d, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto m
	}
	m.StepsLeft = a - 1
	e = Fn5601(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1-40)))
	if e == H {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	K = Fn4453(m, e, J, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if v != 1 {
		goto l
	}
	goto k
m:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(b, uint32(C)+4))
	m.StepsLeft = a - 1
	Fn4372(m, D, l2, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn5603(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn4438(m, e, k, l3)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5618(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, q, r, s, t, u, v, w, x, i, y, d, z, j int32
	var A, B, C, D, E, F, e, G, H, I, f, g, h, o, J, K int32
	var p, L, N, k int32
	_, _, _, _ = r, u, E, H
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l&16777216 != 0 {
		goto g
	}
	if l&33554432 != 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if x == 7 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(y) < 1073741824 {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn4279(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(D) < 1073741824 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn4282(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d
c:
	g = f + 24
	h = *(*int32)(unsafe.Add(b, uint32(f)+24))
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(o) < 2 {
		k = g
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if J&64 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = o - 1
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	p = K
l:
	m.StepsLeft = a - 1
	L = Fn4433(m, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = L
	k = g
d:
	m.StepsLeft = a
	return k
g:
	n = c + 56
	q = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if 1073741824 <= uint32(q) {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if t != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn4284(m, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return c + 80
m:
	m.StepsLeft = a - 1
	r = Fn4282(m, n)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
h:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	c = w - 56
	goto f
i:
	m.StepsLeft = a
	return c
b:
	G = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if G != 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn4284(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = e
	goto c
j:
	j = c + 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if A != 0 {
		k = j
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = B
	m.StepsLeft = a
	return j
k:
	p = h
	goto l
}
func Fn5680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, f, g, h, r, s, i, t, u, v, j, w, x, y int32
	var z, d, A, B, k, C, D, l, E, n, F, G, o, H, I, J int32
	var c, K, L, N int32
	_ = A
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto e
	}
	f = l0 + 44
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+h*40)))
	m.StepsLeft = b - 1
	Fn97(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4547(m, t+i*40+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	if v != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = 0
	m.StepsLeft = b - 1
	A = Fn112(m, y, z, f, 8458809, 11, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4371(m, e, 8508962, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	k = Fn4874(m, g, 40)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if n != 0 {
		goto i
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	if G != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	m.StepsLeft = b - 1
	Fn3107(m, o, I, J, c, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(L)
	m.StepsLeft = b - 1
	Fn5681(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = *(*int32)(unsafe.Add(a, _consts[235]))
	if w == x {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5689(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, e, t, u, v, w, x, i, f, y, j, k, l, z, n int32
	var g, o, p, q, A, h, r, B, d, C int32
	var D int64
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	m.StepsLeft = c - 1
	v = Fn698(m, u, 8577942, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if x == 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= f {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if k == 0 {
		goto h
	}
	n = k + j*40
	g = n + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o&65280 == 0 {
		d = g
		goto d
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	d = h
d:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(e-84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = i
	goto c
f:
	y = *(*int32)(unsafe.Add(a, uint32(e-84)))
	if f <= y {
		j = f
		goto c
	}
	goto g
h:
	l = 0
	m.StepsLeft = c - 1
	Fn4371(m, l, 8508962, l)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		d = q
		goto d
	}
	h = q
	goto j
}
func Fn5759(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, W, i, X, A, Y, Z, aa, ab, ac, ad, ae, e int32
	var c, q, r, af, j, B, h, ag, s, t, C, D, f, k, ah, ai int32
	var E, g, l, aj, ak, al, F, am, G, an, H, I, n, ao, ap, u int32
	var J, aq, ar, v, w, as, K, x, L, o, p, at, N, au, av, O int32
	var y, P, z, Q, R, S int32
	_, _ = ad, aq
	T = m.G0
	d = T - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	m.StepsLeft = b - 1
	V = Fn698(m, U, 8532791, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(i-48)))
	if X == -1 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i-39))))
	if Z&1 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(i-16)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= 47 {
		goto m
	}
n:
	j = c + 16
	B = d + 28
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = base.B2i32(ag == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(j+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		g = h
		goto a
	}
	C = r - s
	D = 10
	if base.B2i32(D < C)|base.B2i32(C == D)&base.B2i32(51 <= t) != 0 {
		g = h
		goto a
	}
	f = t - 48
	k = s + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	if r == k {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	E = (ai - 48) & 255
	if 9 < uint32(E) {
		g = h
		goto a
	}
	f = f*10 + E
	k = k + 1
	goto o
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	A = 0
	m.StepsLeft = b - 1
	Fn4371(m, A, 8508962, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[236]))
	m.StepsLeft = b - 1
	ad = Fn519(m, ac, 0, 8568060, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto b
g:
	if R != 0 {
		goto q
	}
	S = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto s
	}
	v = J
t:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w+(as|v)<<2)))
	if K == -1 {
		goto h
	}
	x = K + w
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L == c {
		z = x
		goto i
	}
	o = x
	p = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(at != v) != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != au {
		goto j
	}
	m.StepsLeft = b - 1
	av = Fn6380(m, p+16, c+16, N)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		z = o
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O == -1 {
		goto h
	}
	y = O + w
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != c {
		o = y
		p = P
		goto u
	}
	z = y
i:
	Q = z
v:
	R = Q
	goto g
m:
	if q != 45 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((af-58)&255) < 246 {
		goto c
	}
	goto n
w:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = G + (an|l)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto e
	}
	n = I + G
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ao {
		goto z
	}
A:
	H = n + 12
	goto y
a:
	goto w
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 45 {
		goto B
	}
	if f < 0 {
		g = h
		goto a
	}
C:
	g = 1
	goto a
B:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - f
	goto C
D:
	R = u
	goto g
f:
	goto D
e:
	u = 0
	goto f
x:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(l) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = al + l<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if am != 0 {
		u = F
		goto f
	}
	goto e
z:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ap == 0 {
		u = n
		goto f
	}
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ar
	goto t
h:
	Q = 0
	goto v
q:
	S = 3
	goto r
}
func Fn5796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, s, f, t, c, g, u, h, n, d, v, w, x, y, e int32
	var z, A, o, B, C, p, D, i, q, E, F, G, H, j, I, r int32
	var J, K, L int32
	k = 0
	l = 11296552
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	f = l0 - 88
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto a
	}
	c = k
	g = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0-84)))
	if u < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = n + c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if v != 0 {
		goto d
	}
	i = h
	q = n
e:
	E = *(*int32)(unsafe.Add(a, uint32(q+c)))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if F == i {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = I + 16
	c = c + 40
	g = g + 1
	goto c
a:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (J - r) >> 4
	m.StepsLeft = b - 1
	K = Fn4286(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b
	return K
d:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == h {
		goto h
	}
	e = h
i:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(d+o)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	p = C + o
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	i = p
	q = D
	goto e
h:
	m.StepsLeft = b - 1
	Fn4543(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		e = y
		goto i
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4543(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	j = H
	goto g
}
func Fn5810(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, j, t, k, h, i, o, u, v, l, n, p, c, f int32
	var w, q, x, d, y, z, g int32
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 9230304 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	h = e + 12
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i == k {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if o == 0 {
		goto d
	}
	if h == 0 {
		n = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)+56))
	p = v
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = f + 16
	if c != 0 {
		goto g
	}
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(x)
	g = f
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		g = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	g = d
	goto a
c:
	p = n
	goto e
d:
	l = 0
	if h == l {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = l
	goto c
f:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, q, p, c)
	goto h
i:
	g = 0
	goto a
}
func Fn5820(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, d, p, q, r, s, i, t, j, u, v, k, w, e, x int32
	var y, z, A, l, B, g, h, C, D, E, F, G, H, I, J, K int32
	var n, L, f, N, O int32
	_, _, _, _ = x, C, J, N
	o = m.G0
	c = o - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	q = Fn698(m, p, 8465502, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if s == 0 {
		goto d
	}
	j = d - 4120
	u = *(*int32)(unsafe.Add(b, uint32(j)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if v < u {
		goto e
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if A <= z {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(l)+16))
	g = c + 32
	h = 0
	m.StepsLeft = a - 1
	C = Fn112(m, l, B, d-4108, 8499992, 5, g, h, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn4584(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(b, uint32(n)+16))
	f = 0
	m.StepsLeft = a - 1
	N = Fn112(m, n, L, d-4112, 8398844, 4, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	i = 0
	m.StepsLeft = a - 1
	Fn4371(m, i, 8500381, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(k)+16))
	e = 0
	m.StepsLeft = a - 1
	x = Fn112(m, k, w, d-4116, 8498800, 6, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
f:
	H = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = H
	I = *(*int32)(unsafe.Add(b, _consts[237]))
	m.StepsLeft = a - 1
	J = Fn519(m, I, 0, 8491117, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, h, t, k, u, c, v, w, g, i, l, n, e, f int32
	var x, o, y, d, z, A, p, B, C, q, D int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = j - 4152
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn5810(m, j-4168)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= uint32(i) {
		d = g
		goto b
	}
	n = i + 1
	e = l - n
	m.StepsLeft = b - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(y)
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4371(m, k, 8500381, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	p = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	if c == 0 {
		goto c
	}
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = w
	goto b
g:
	base.MemoryCopy(m, o, g+n+16, e)
	goto h
j:
	p = 6
	goto k
}
func Fn5826(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, O, r, P, s, Q, d, R, i, S, j, T, t, k, U, n int32
	var e, u, v, w, x, o, y, z, A, p, B, C, V, f, D, E int32
	var c, W, F, G, q, H, I, X, l, g, h, Y, J, Z, aa, ab int32
	var K, ac, ad, ae, L, af, ag int32
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(b, uint32(r-4128)))
	if P == 0 {
		goto g
	}
	d = r - 4104
	if d&3 == 0 {
		e = d
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if R == 0 {
		goto h
	}
	i = d + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S == 0 {
		f = i
		goto c
	}
	j = d + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if T == 0 {
		f = j
		goto c
	}
	t = 3
	k = d + t
	if k&t == 0 {
		e = k
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if U == 0 {
		f = k
		goto c
	}
	n = d + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
b:
	u = e - 5
	v = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto i
	}
	A = x
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 0 {
		A = C
		p = p + B
		goto j
	}
	f = C
c:
	D = f - d
k:
	E = 0
	m.StepsLeft = a - 1
	c = Fn1553(m, d, D, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = c + 16
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = G
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto m
	}
	H = q - 1
	I = H + F
	X = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if X != 46 {
		q = H
		goto l
	}
	l = I
n:
	if l != 0 {
		goto o
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ad&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	L = ae - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = L
	if L != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(b, _consts[124]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = ag
e:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
g:
	s = 0
	m.StepsLeft = a - 1
	Fn4371(m, s, 8500381, s)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	D = 0
	goto k
m:
	l = 0
	goto n
o:
	g = G + (l - F ^ -1)
	m.StepsLeft = a - 1
	h = Fn4873(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	J = h + 16
	if g != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(g+J))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aa&64 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)))
	K = ab - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return
p:
	base.MemoryCopy(m, J, l+1, g)
	goto q
}
func Fn5827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, c, n, x, y, z, i, A, o, B, d, C, j, e, p int32
	var q, f, r, k, D, E, s, F, t, G, g, h, H, I, u, J int32
	var K, v int32
	l = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	y = Fn698(m, x, 8412329, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	i = n - 4152
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn5810(m, n-4168)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = G
	h = t + 16
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn1553(m, h, g, H, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if K&64 != 0 {
		goto f
	}
	v = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = 0
	m.StepsLeft = b - 1
	Fn4371(m, o, 8500381, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = base.B2i32(e != 0) & base.B2i32(uint32(e) < uint32(p))
	if q != 0 {
		goto h
	}
	f = j + 16
i:
	if q != 0 {
		goto j
	}
	r = 0
k:
	k = p + r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		g = k
		h = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		g = k
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = k
	h = f
	goto b
h:
	f = j + e + 17
	goto i
j:
	r = e ^ -1
	goto k
f:
	v = 6
	goto g
}
func Fn5886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, f, p, g, h, i, q, r, s, j, d, t, u int32
	var v, w, x, e, y, k, z int32
	_ = r
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if o == 0 {
		goto e
	}
	g = c - 4096
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto f
	}
	d = h
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c-4144))))
	if t&8 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	f = 0
	m.StepsLeft = b - 1
	Fn4371(m, f, 8500381, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(c-4112)))
	y = *(*int32)(unsafe.Add(a, uint32(c-4108)))
	k = *(*int32)(unsafe.Add(a, uint32(c-4104)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if k&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	m.StepsLeft = b
	return
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto k
	}
	goto a
f:
	i = c - 4104
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn5880(m, l0+16, c-4168)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto l
	}
	d = j
	goto g
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c-4104))))
	if u != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, f, o, p, c, q, g, r, i, s, t, d, u, v int32
	var j, w, h, x, k int32
	var y int64
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn4455(m, l0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	d = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	k = d
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
c:
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = c
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if i&65280 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if j&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto b
}
func Fn5941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, j, C, k, D, l, n, E, o, p, q, r, F, G, f int32
	var H, I, J, g, s, t, K, u, v, L, d, N, O, w, P, Q int32
	var h, x, y, z, R, i, A, S, e, T int32
	var U int64
	_ = P
	B = m.G0
	c = B - 16
	m.G0 = c
	j = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != j {
		goto e
	}
	n = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	o = 1
	p = n
	q = 9
	r = 18
g:
	m.StepsLeft = b - 1
	Fn661(m, q, o, 0, r, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G + -64
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	I = Fn5935(m, c+8, f, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto h
	}
	g = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	u = Fn4475(m, f, K)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = u
j:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	d = L
k:
	m.StepsLeft = b - 1
	Fn5937(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	h = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x&65280 == 0 {
		e = h
		goto d
	}
	if x&255 == 10 {
		goto m
	}
	i = h
n:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
	e = i
d:
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	goto b
e:
	k = 1
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	d = 0
	goto k
i:
	m.StepsLeft = b - 1
	t = Fn4404(m, f, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		v = t
		goto j
	}
	goto c
l:
	O = *(*int32)(unsafe.Add(a, _consts[238]))
	w = 0
	m.StepsLeft = b - 1
	P = Fn519(m, O, w, 8497171, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if R == 0 {
		e = z
		goto d
	}
	i = z
	goto n
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, d, y, e, z, A, B, k, C, l, D, n, o int32
	var f, E, F, g, p, q, c, G, H, I, r, s, h, J, K, L int32
	var N, O, P, Q, R, S, T, i int32
	var j, U, t float64
	if l1 == 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 8 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if v&1 == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	w = Fn4317(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b
	return w
h:
	d = l0 + -64
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (D|e)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	f = o + l
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == E {
		goto k
	}
l:
	n = f + 12
	goto j
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
m:
	if g == 0 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	p = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch G - 3 {
	case 0:
		goto a
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		p = c
		goto n
	default:
		goto d
	}
e:
	goto m
c:
	g = 0
	goto e
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(e) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = B + e<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 0 {
		g = k
		goto e
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if F == 0 {
		g = f
		goto e
	}
	goto l
a:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return i
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i = base.B2i32(T != 0)
	goto f
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 1 < uint32(s) {
		goto a
	}
	h = 0
	if s == h {
		i = h
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if J != 48 {
		goto a
	}
	i = h
	goto f
p:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto u
	}
	t = j
v:
	if base.F64_eq(t, float64(0)) != 0 {
		goto d
	}
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
u:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	t = U
	goto v
}
func Fn6002(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, f, j, k, A, B, C, D, l, n, o, p int32
	var q, g, d, r, E, F, h, s, t, u, G, i, v, H, e, I int32
	var J int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	y = Fn698(m, x, 8465502, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= f {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	Fn671(m, B, 1, 8491134, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(j-12)))
	l = D & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	g = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	if base.B2i32(d == r)|base.B2i32(f <= g) == r {
		goto l
	}
	if d == 0 {
		goto m
	}
	h = d + 8
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&65280 == 0 {
		e = h
		goto c
	}
	if s&255 == 10 {
		goto n
	}
	i = h
o:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	e = i
c:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-24)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f < A {
		goto f
	}
	goto e
g:
	o = n
	goto h
i:
	p = 4
	goto j
l:
	q = d + o
	g = g + 1
	goto k
m:
	E = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	Fn671(m, E, 1, 8408305, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if G == 0 {
		e = u
		goto c
	}
	i = u
	goto o
}
func Fn6017(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, o, I, J, K, d, p, L, N, O, u, P, v, Q, w int32
	var x, j, R, S, e, f, q, T, U, V, y, W, z, X, A, B int32
	var k, Y, Z, g, h, r, aa, ab, ac, C, ad, D, ae, E, F, l int32
	var af, ag, i, ah, ai, aj, ak, al, am, G, an, s, ao, ap, aq, n int32
	var t, ar, as, at, au, av int32
	_ = al
	H = m.G0
	c = H - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	J = Fn698(m, I, 8469514, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L&4 != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + (Q|p)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto d
	}
	j = x + v
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p == R {
		goto m
	}
n:
	w = j + 12
	goto l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	G = 24
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o-12))) = an
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	n = ap
	t = aq
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn706(m, o, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	ak = *(*int32)(unsafe.Add(a, _consts[238]))
	m.StepsLeft = b - 1
	al = Fn498(m, ak, 8520075, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T&4 != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = z + (X|q)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto e
	}
	k = B + z
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if q == Y {
		goto u
	}
v:
	A = k + 12
	goto t
f:
	goto r
d:
	e = 0
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(N) <= uint32(p) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = O + 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if P != 0 {
		e = u
		goto f
	}
	goto d
m:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S == 0 {
		e = j
		goto f
	}
	goto n
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aa&4 != 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = D + (ae|r)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto g
	}
	l = F + D
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == af {
		goto z
	}
A:
	E = l + 12
	goto y
h:
	goto w
e:
	g = 0
	goto h
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(U) <= uint32(q) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = V + 16
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if W != 0 {
		g = y
		goto h
	}
	goto e
u:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if Z == 0 {
		g = k
		goto h
	}
	goto v
B:
	if base.B2i32(e == 0)|base.B2i32(g == 0)|base.B2i32(i == 0) != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah != 4 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 7 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj == 7 {
		goto o
	}
	goto b
i:
	goto B
g:
	i = 0
	goto i
x:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ab) <= uint32(r) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = ac + 32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ad != 0 {
		i = C
		goto i
	}
	goto g
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ag == 0 {
		i = l
		goto i
	}
	goto A
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if ar != 0 {
		goto C
	}
j:
	n = n + (ao<<1&8 ^ G)
	t = t - 1
	goto p
C:
	as = *(*int32)(unsafe.Add(a, uint32(o-G)))
	m.StepsLeft = b - 1
	Fn5989(m, as, n)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn6019(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, s, t, i, u, v, f, w, g int32
	var x, y, z, A, B, C, D, e, h, E, F, j, G, H, I, k int32
	var J, K, L int32
	_ = G
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-24)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(r) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	g = Fn4409(m, w+2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4471(m, g, f, 303)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	Fn5597(m, A, 8423479, 5, g, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	e = q
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	Fn5597(m, K, 8400505, 6, g, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	s = Fn4282(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = e + 8
	m.StepsLeft = b - 1
	G = Fn4453(m, F, h, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if I != 0 {
		goto h
	}
i:
	e = E
	h = h + 1
	goto e
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	goto i
}
func Fn6040(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, f, t, i, u, c, v, w, x, j, k, d, e, y int32
	var g, z, A, B, l, n, o, C, D, p, E, q, F int32
	var G int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = h - 12
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = h - 16
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c = Fn4409(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4415(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 0
	d = k
	e = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= e {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	l = B + d
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	n = d + (x + j<<4)
	o = 8
	C = *(*int32)(unsafe.Add(a, uint32(l+o)))
	*(*int32)(unsafe.Add(a, uint32(n+o))) = C
	*(*int64)(unsafe.Add(a, uint32(n))) = G
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	p = D + d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if E != 0 {
		goto f
	}
g:
	d = d + 16
	e = e + 1
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	g = e + j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + (A - z)
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	goto g
}
func Fn6216(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, k, t, u, l, b, v, w, n, x, y, z, e, A int32
	var B, C, d, D, o, p, q, f, E, r, F, s, g, G, H, I int32
	var J, K int32
	_, _ = v, x
	h = 1
	if uint32(l0) <= uint32(h) {
		goto f
	}
	i = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	j = Fn6404(m, i)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto g
	}
	m.StepsLeft = c
	return j
f:
	i = h
	goto c
h:
	u = m.G0
	l = u - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	v = Fn6359(m, 8580612, 11, 1, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	m.StepsLeft = c - 1
	x = Fn6212(m, b, 8492071, n)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 1
	B = 10
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(B)
i:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[242]))
	if k == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module))(m)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	C = m.G0
	d = C - 16
	m.G0 = d
	D = 10
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(D)
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q&8 != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + E
	r = 0
l:
	if r != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = F
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == g {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 10 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	H = 10
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
b:
	m.G0 = d + 16
	goto i
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, b, d+15, 1)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		goto b
	}
	goto b
j:
	s = o
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = q | 32
	r = -1
	goto l
}
func Fn6227(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, b, Z, p, q, r, aa, d, j, s, ab, g, ac, t, u int32
	var v, ad, ae, af, w, x int32
	var e, f, y, h, z, A, k, B, C, D, i, E, F, G, H, I int64
	var J, ag, K, L, N, ah, ai, l, O, n, P, Q, R, S, T, U int64
	var V, W, o int64
	X = 0
	e = 0
	Y = m.G0
	b = Y - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(X)
	Z = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 999999999 < uint32(p) {
		x = 28
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		o = e
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = b + 20
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if f|int64(-9223372036854775807-1) == 0 {
		goto b
	}
	if uint64(f) < 2 {
		goto c
	}
	j = 16
	s = d + j
	ab = m.G0
	g = ab - j
	m.G0 = g
	ac = m.G0
	t = ac - j
	m.G0 = t
	y = 3087900671
	h = 3671234140
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(h) {
		goto f
	}
	k = h
g:
	B = -4 - k*-1266874889709551616
	C = 4000000000
	D = base.I64_div_u_s(B, C)
	i = D
	E = B - D*C
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(i) {
		goto i
	}
	H = i
j:
	I = H + k<<32
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	J = 9223372036
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	u = 16
	m.G0 = t + u
	*(*int64)(unsafe.Add(a, uint32(s))) = I
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = J
	m.G0 = g + u
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	K = *(*int64)(unsafe.Add(a, uint32(d)+24))
	L = 0
	if K == L {
		goto k
	}
	v = base.B2i32(uint64(K) < uint64(L))
l:
	if v != 0 {
		goto b
	}
c:
	N = 0
	m.StepsLeft = c - 1
	Fn6422(m, d, 1000000000, N, f, N)
	a = m.M
	c = m.StepsLeft
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	m.G0 = d + 48
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 0
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = l - O&1
	if ad|base.B2i32(n^O != l)|base.B2i32(n < l) != 0 {
		o = -1
		goto a
	}
	P = -1
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	R = Q + base.I64_extend_i32_u(p)
	S = 0
	T = base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q))) + n
	U = S - T&1
	if U < S {
		goto m
	}
	V = R
n:
	if U^T != 0 {
		goto o
	}
	W = V
p:
	o = W
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	m.StepsLeft = c - 1
	ae = Fn6240(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (ae|af)&65535 != 0 {
		goto q
	}
	w = 0
r:
	x = w
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto c
f:
	z = h - 1
	A = y + 4000000000
	if uint64(A) < 4294967296 {
		y = A
		h = z
		goto e
	}
	k = z
	goto g
i:
	F = i - 1
	G = E + 4000000000
	if uint64(G) < 4294967296 {
		i = F
		E = G
		goto h
	}
	H = F
	goto j
k:
	v = base.B2i32(uint64(ag) < uint64(f))
	goto l
m:
	V = P
	goto n
o:
	W = P
	goto p
q:
	w = 58
	goto r
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, c, o, p, q, r, s, J, f, K, g, L, t, h, N, j int32
	var d, u, v, w, x, k, y, z, A, l, B, C, O, e, D, P int32
	var E, Q, i int32
	var n, F, G, H int64
	I = m.G0
	c = I - 32
	m.G0 = c
	o = int32(uint32(l2&503316480-33554432) >> 25)
	if uint32(o) <= 9 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, _consts[83])) = 28
	i = -1
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return i
d:
	m.StepsLeft = a - 1
	q = Fn6235(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto g
	}
	r = -1
	s = 4095
	H = *(*int64)(unsafe.Add(b, uint32(c)+24))
	if l1&3 == 0 {
		d = l1
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if J == 0 {
		goto h
	}
	f = l1 + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if K == 0 {
		e = f
		goto b
	}
	g = l1 + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if L == 0 {
		e = g
		goto b
	}
	t = 3
	h = l1 + t
	if h&t == 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == 0 {
		e = h
		goto b
	}
	j = l1 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	u = d - 5
	v = d - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	k = v + w
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = k
		goto i
	}
	A = x
	l = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if O != 0 {
		A = C
		l = l + B
		goto j
	}
	e = C
b:
	D = e - l1
k:
	m.StepsLeft = a - 1
	P = m.Wasi_snapshot_preview1.Path_open(m, l0, int32(uint32(l2^r)>>24)&1, l1, D, int32(uint32(l2)>>12)&s, G&H, H, l2&s, c+4)
	b = m.M
	a = m.StepsLeft
	E = P & 65535
	if E != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = Q
	goto c
m:
	if l2&67108864 != 0 {
		goto n
	}
	n = -4211012
o:
	if l2&268435456 != 0 {
		goto p
	}
	F = n
q:
	G = F
	goto d
e:
	p = int32(1) << (uint(o) % 32)
	if p&642 != 0 {
		goto m
	}
	if p&9 != 0 {
		G = -4211012
		goto d
	}
	goto f
n:
	n = -4194626
	goto o
p:
	F = n | 4194625
	goto q
g:
	*(*int32)(unsafe.Add(b, _consts[83])) = q
	i = -1
	goto c
h:
	D = 0
	goto k
l:
	*(*int32)(unsafe.Add(b, _consts[83])) = E
	i = r
	goto c
}
func Fn6266(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, N, h, O, i, P, Q, j, R, c, t, S, u, T, U, V int32
	var v, w, W, x, X, k, Y, d, l, Z, az, aa, y, aA, n, ab int32
	var e, z, o, aB, aC, p, A, ac, ad, aD, f, ae, af, B, C, ag int32
	var ah, ai, D, q, E, F, aj, ak, G, al, am, an, ao, ap, aq, aE int32
	var ar, as, at, au, g, H, av, I, aw, J, K, r, ax, ay, L int32
	s = 0
	if l0&3 == 0 {
		c = l0
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if N == 0 {
		goto j
	}
	if N != 61 {
		goto k
	}
	l = l0
d:
	if l0 != l {
		goto l
	}
m:
	m.StepsLeft = a - 1
	aa = Fn6385(m, l0, 61)
	b = m.M
	a = m.StepsLeft
	if l0 != aa {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, _consts[83])) = 28
	ad = -1
p:
	m.StepsLeft = a
	return ad
q:
	aD = *(*int32)(unsafe.Add(b, _consts[244]))
	if aD == -1 {
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(b, _consts[244]))
	if f == 0 {
		g = s
		goto e
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	if ae == 0 {
		g = s
		goto e
	}
	af = Z + 1
	B = ae
	C = f
	ag = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af == 0 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ah == 0 {
		goto v
	}
	ai = 1
	D = l0 + ai
	q = B
	E = af - ai
	F = ah
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 0
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(E == aj)|(base.B2i32(F != ak)|base.B2i32(ak == aj)) != 0 {
		an = q
		ao = F
		goto x
	}
	G = 1
	al = q + G
	am = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if am != 0 {
		D = D + G
		q = al
		E = E - G
		F = am
		goto w
	}
	an = al
	ao = 0
x:
	ap = an
	aq = ao
y:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	ar = aq - aE
z:
	if ar == 0 {
		goto A
	}
	as = ag + 1
	at = C + 4
	au = *(*int32)(unsafe.Add(b, uint32(at)))
	if au != 0 {
		B = au
		C = at
		ag = as
		goto t
	}
	g = as
e:
	H = g << 2
	av = H + 8
	I = *(*int32)(unsafe.Add(b, _consts[245]))
	if I == f {
		goto B
	}
	m.StepsLeft = a - 1
	J = Fn6404(m, av)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto f
	}
	K = 0
	if base.B2i32(g == K)|base.B2i32(H == K) == K {
		goto C
	}
D:
	m.StepsLeft = a - 1
	Fn6405(m, I)
	b = m.M
	a = m.StepsLeft
	r = J
E:
	*(*int32)(unsafe.Add(b, _consts[245])) = r
	*(*int32)(unsafe.Add(b, _consts[244])) = r
	ax = r + g<<2
	*(*int32)(unsafe.Add(b, uint32(ax))) = l0
	ay = 0
	*(*int32)(unsafe.Add(b, uint32(ax+4))) = ay
	L = ay
g:
	m.StepsLeft = a
	return L
b:
	l = d
	goto d
a:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	S = -2139062144
	if (16843008-t|t)&S != S {
		x = c
		goto h
	}
	u = c
	T = t
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T ^ 1027423549
	V = -2139062144
	if (16843008-U|U)&V != V {
		x = u
		goto h
	}
	v = u + 4
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	W = -2139062144
	if (16843008-w|w)&W == W {
		u = v
		T = w
		goto F
	}
	x = v
h:
	X = x - 1
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = X + 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Y == 0 {
		d = k
		goto b
	}
	if Y != 61 {
		X = k
		goto G
	}
	d = k
	goto b
k:
	h = l0 + 1
	if h&3 == 0 {
		goto H
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(O == 0)|base.B2i32(O == 61) != 0 {
		d = h
		goto b
	}
	i = l0 + 2
	if i&3 == 0 {
		goto I
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(P == 0)|base.B2i32(P == 61) != 0 {
		d = i
		goto b
	}
	Q = 3
	j = l0 + Q
	if j&Q == 0 {
		goto J
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(R == 0)|base.B2i32(R == 61) != 0 {
		d = j
		goto b
	}
	c = l0 + 4
	goto a
j:
	l = l0
	goto d
H:
	c = h
	goto a
I:
	c = i
	goto a
J:
	c = j
	goto a
l:
	Z = l - l0
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l0+Z))))
	if az != 0 {
		goto q
	}
	goto m
K:
	m.StepsLeft = a - 1
	Fn6246(m)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, _consts[244]))
	if n == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(n)))
	if ab == 0 {
		goto c
	}
	e = n
	z = n
	o = ab
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aB = Fn6395(m, l0, o, y)
	b = m.M
	a = m.StepsLeft
	if aB != 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(o+y))))
	if aC != 61 {
		goto i
	}
	p = e
M:
	A = z + 4
	ac = *(*int32)(unsafe.Add(b, uint32(A)))
	if ac != 0 {
		e = p
		z = A
		o = ac
		goto L
	}
	if p == A {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
c:
	ad = 0
	goto p
n:
	y = aa - l0
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l0+y))))
	if aA == 0 {
		goto K
	}
	goto o
i:
	if e != z {
		goto N
	}
O:
	p = e + 4
	goto M
N:
	*(*int32)(unsafe.Add(b, uint32(e))) = o
	goto O
r:
	m.StepsLeft = a - 1
	Fn6247(m)
	b = m.M
	a = m.StepsLeft
	goto s
u:
	ar = 0
	goto z
v:
	ap = B
	aq = 0
	goto y
A:
	*(*int32)(unsafe.Add(b, uint32(C))) = l0
	L = 0
	goto g
f:
	m.StepsLeft = a - 1
	Fn6405(m, 0)
	b = m.M
	a = m.StepsLeft
	L = -1
	goto g
B:
	m.StepsLeft = a - 1
	aw = Fn6407(m, I, av)
	b = m.M
	a = m.StepsLeft
	if aw != 0 {
		r = aw
		goto E
	}
	goto f
C:
	base.MemoryCopy(m, J, f, H)
	goto D
}
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, k, l, n, x, f, o, y, p, z, d, i, q, A int32
	var r, e, s, B, t, u, g, C, v, D, j int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		x = m.G0
		f = x - 16
		m.G0 = f
		m.StepsLeft = c - 1
		o = Fn6236(m, n, b, 2, f+12)
		a = m.M
		c = m.StepsLeft
		if o != 0 {
			*(*int32)(unsafe.Add(a, _consts[83])) = o
			p = -1
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(f)+12))
			p = y
		}
		m.G0 = f + 16
		e = p
	} else {
		z = m.G0
		d = z - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		m.StepsLeft = c - 1
		i = Fn6236(m, n, d+8, 1, d+4)
		a = m.M
		c = m.StepsLeft
		if i != 0 {
			if i == 76 {
				q = 8
			} else {
				q = i
			}
			*(*int32)(unsafe.Add(a, _consts[83])) = q
			r = -1
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(d)+4))
			r = A
		}
		m.G0 = d + 16
		e = r
	}
	s = 0
	if e <= s {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = B | t
		j = s
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(e) <= uint32(u) {
			j = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + (e - u)
			C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if C != 0 {
				v = 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + v
				D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2-v))) = uint8(D)
			} else {
			}
			j = l2
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, q, c, r, H, s, t, I, J, e, u, K, k, v, d, f int32
	var l, w, x, L, N, g, O, y, i, z, A, P, B, C, Q, D int32
	var R, n, S, h, E, F, T, j, o, U, p int32
	G = m.G0
	q = 16
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = H - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = m.G0
	e = J - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	u = Fn6238(m, I, c, t, e+12)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = K
d:
	m.G0 = e + 16
	v = l2 + s
	if k != v {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + U
	p = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
c:
	*(*int32)(unsafe.Add(a, _consts[83])) = u
	k = -1
	goto d
e:
	d = k
	f = c
	l = t
	w = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto i
	}
	y = 0
j:
	i = f + y
	if uint32(g) < uint32(d) {
		goto k
	}
	z = 0
l:
	A = d - z
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + P
	if uint32(g) < uint32(d) {
		goto m
	}
	B = 4
n:
	C = f + B
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Q - A
	D = w - d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = l - O
	S = m.G0
	h = S - 16
	m.G0 = h
	E = -1
	if n < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	F = Fn6238(m, R, i, n, h+12)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = T
b:
	m.G0 = h + 16
	if D != j {
		d = j
		f = i
		l = n
		w = D
		goto g
	}
	goto f
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L | 32
	if l == 2 {
		p = x
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = l2 - N
	goto a
i:
	y = 8
	goto j
k:
	z = g
	goto l
m:
	B = 12
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[83])) = 28
	j = E
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[83])) = F
	j = E
	goto b
}
func Fn6346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, e, z, A, B, C, f, i, c, g, D, E int32
	var j, F, G, H, I, k, l, J, K, d, n, o, L, N, p, O int32
	var P, Q, R, q, r, S, T, s int32
	var U, t, V, u int64
	_, _, _, _ = G, P, U, V
	h = 0
	if l0 == h {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == N {
		goto b
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[246]))
	if v != 0 {
		goto f
	}
	e = h
g:
	z = *(*int32)(unsafe.Add(a, _consts[247]))
	if z != 0 {
		goto h
	}
	f = e
i:
	i = *(*int32)(unsafe.Add(a, _consts[248]))
	if i != 0 {
		goto j
	}
	o = f
k:
	m.StepsLeft = b
	return o
f:
	w = *(*int32)(unsafe.Add(a, _consts[246]))
	m.StepsLeft = b - 1
	x = Fn6346(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = x
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, _consts[247]))
	m.StepsLeft = b - 1
	B = Fn6346(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B | e
	goto i
j:
	c = i
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == E {
		d = g
		goto c
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, j, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	d = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		c = n
		g = d
		goto l
	}
	o = d
	goto k
m:
	d = -1
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	U = m.T0[J].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(k-l), 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != r {
		goto p
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	m.StepsLeft = b
	return s
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, y, p, q, z, d, A, B, e, h, C, r, i, j int32
	var k, s, D, E, l, f, n, t, F, G, u, H, v, w, x int32
	g = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	c = Fn1341(m, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	z = m.G0
	d = z - 256
	m.G0 = d
	switch l3 {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	i = l3
	j = l5
	k = l4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto i
	}
	f = p
	n = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d+t))))
	G = F + t
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(G)
	u = 1
	f = f + u
	n = n - u
	goto j
f:
	m.StepsLeft = a
	return 0
a:
	m.G0 = d + 256
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != v {
		goto k
	}
l:
	g = H + g
	goto b
g:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	e = p
	h = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == C {
		goto n
	}
o:
	r = 1
	e = e + r
	h = h - r
	goto m
n:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(A)
	goto o
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	E = D - s
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(E)
	l = 1
	i = i - l
	j = j + l
	k = k + l
	goto h
k:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v
	w = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if w != 0 {
		goto p
	}
	x = l1
q:
	*(*int32)(unsafe.Add(b, uint32(x))) = c
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	goto l
p:
	x = w
	goto q
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	goto e
}
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, v, n, o, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if 0 <= i {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(j*12+l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d == 2097151 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
	goto f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
h:
	m.StepsLeft = c
	return 1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
	goto j
}
func Fn6454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, e, p, f, j, q, r, k, s, t, u, v, w, l int32
	var g, x, h, n, y, z, i int32
	_ = y
	d = 0
	o = m.G0
	c = o - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+588)) = d
	m.StepsLeft = a - 1
	e = Fn2682(m, l0, l1, d, l3, d, c+588, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn2960(m, l0, l3, l2, 2, 1, 66, 8430325, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+588))
	if l == 0 {
		i = d
		goto b
	}
	g = l
c:
	m.StepsLeft = a - 1
	Fn2581(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	if e == h {
		i = h
		goto b
	}
	n = h
e:
	m.StepsLeft = a - 1
	y = Fn3023(m, e, 3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = n
b:
	m.G0 = c + 592
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+588))
	j = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = j
	m.StepsLeft = a - 1
	Fn3041(m, e, l6, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = c - -64
	m.StepsLeft = a - 1
	s = Fn2683(m, e, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(s-300) <= 4294967195 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn2581(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 1
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn2960(m, l0, l3, l2, 2, 1, 19, 8430869, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = f
	goto c
g:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = k
	m.StepsLeft = a - 1
	Fn2960(m, l0, l3, l2, 2, 1, l5, l4, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	goto c
}
func Fn6464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, n, o, p, h, i, q, r, s, t, u, v, w, x int32
	var y, z, A, j, B, d, C, D, k int32
	var e, E, l float64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		j = l2
		goto c
	}
	if uint32(g) < 4 {
		j = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n - 3 {
	case 0:
		goto a
	case 1:
		goto e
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
		d = l3
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = D
l:
	m.StepsLeft = b
	return k + 28
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = j
	k = l1
	goto l
a:
	d = l2
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if A == 0 {
		d = l3
		goto b
	}
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto d
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		d = l3
		goto b
	}
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if t == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto m
	}
	if u == 0 {
		d = l3
		goto b
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto a
	}
	if i == 0 {
		d = l3
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if q != 48 {
		goto a
	}
	d = l3
	goto b
f:
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(e, e) != 0 {
		goto n
	}
	l = e
o:
	if base.F64_eq(l, float64(0)) != 0 {
		d = l3
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto a
	}
	d = l3
	goto b
n:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(c)))
		l = E
		goto o
	}
m:
	m.StepsLeft = b
	return 0
}
