package p55

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p49"
	"unsafe"
)

func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bD, f, c, ac, g, d, aH, bE, ad, aI, aJ, bF, h, aK, aL int32
	var aM, bG, i, ae, l, Q, bH, G, n, j, R, bI, H, w, o, bJ int32
	var I, J, t, af, aN, ag, ah, q, aO, x, aP, S, aQ, bK, bL, y int32
	var u, aR, ai, K, aS, aT, aU, z, T, aV, aj, L, ak, aW, aX, bM int32
	var aY, aZ, a0, a1, al, N, U, O, am, an, P, a2, a3, a4, r, bN int32
	var a5, ao, a6, ap, aq, V, a7, bO, A, ar, a8, as, a9, W, bP, ba int32
	var at, bQ, bb, X, bc, au, bd, be, bR, bS, bf, bg, av, bT, B, bh int32
	var s, bi, bj, bU, e, bk, C, aw, bl, bV, bW, bm, ax, ay, Y, bX int32
	var bY, bZ, bn, b0, b1, bo, b2, az, b3, b4, bp, b5, b6, Z, b7, b8 int32
	var bq, b9, ca, aa, cb, br, bs, bt, D, aA, bu, bv, cc, v, aB, bw int32
	var cd, ce, bx, aC, aD, ab, cf, cg, ch, by, ci, cj, bz, ck, aE, E int32
	var F, bA, cl, aF int32
	var k, bB, bC, aG, cm int64
	p = 0
	bD = m.G0
	f = bD - 80
	m.G0 = f
	m.StepsLeft = b - 1
	c = Fn26295(m, 6256)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto r
	}
	ad = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	if ad == 0 {
		goto t
	}
	if 12 <= uint32(l1) {
		goto u
	}
	h = l1
v:
	if 3 <= uint32(l3) {
		goto w
	}
	i = l3
x:
	ae = 8488131
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if bH != 0 {
		G = Q
		goto g
	}
	switch int32(1) {
	case 0:
		goto y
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
	case 8:
		goto G
	case 9:
		goto H
	default:
		G = Q
	}
g:
	if G == 0 {
		F = ae
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto I
	}
	j = 22
J:
	R = 0
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if bI != 0 {
		H = R
		goto h
	}
	switch int32(2) {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto R
	case 8:
		goto S
	case 9:
		goto T
	default:
		H = R
	}
h:
	if H == 0 {
		F = ae
		goto e
	}
	w = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if bJ != 0 {
		I = w
		goto i
	}
	switch w {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8:
		goto ac
	case 9:
		goto ad
	default:
		I = w
	}
i:
	if I == 0 {
		F = ae
		goto e
	}
	if l4 == 0 {
		aF = w
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	m.StepsLeft = b - 1
	t = Fn26295(m, 20)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto ae
	}
af:
	if t != 0 {
		goto ag
	}
ah:
	B = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	bh = 8398338
	if B == 0 {
		F = bh
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if bi == -558043678 {
		goto aj
	}
	e = B
	bk = bi
ak:
	switch bk + 558043680 {
	case 0, 3:
		goto al
	case 1:
		goto am
	default:
		E = p
	}
f:
	if E != 0 {
		aF = w
		goto m
	}
	F = bh
e:
	if l5 != 0 {
		goto an
	}
	bA = 9060314
ao:
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, F, f)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto d
	}
n:
	aF = -1
m:
	m.G0 = f + 80
	m.StepsLeft = b
	return aF
r:
	ac = c + 800
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 1180
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1181
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 47244640256
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 22
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = k
	d = c + 72
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = g
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+276)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 3736923617
	*(*int32)(unsafe.Add(a, uint32(d)+600)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c + 680
	*(*int32)(unsafe.Add(a, uint32(d)+608)) = 9165056
	*(*int32)(unsafe.Add(a, uint32(d)+644)) = 9483056
	*(*int32)(unsafe.Add(a, uint32(d)+640)) = 9417520
	*(*int32)(unsafe.Add(a, uint32(d)+636)) = 9381376
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = 9315840
	*(*uint8)(unsafe.Add(a, uint32(d)+662)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(d)+624)) = 512093189200228864
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = 10
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+612)) = bE
	*(*int64)(unsafe.Add(a, uint32(d)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+653)) = k
	base.MemoryFill(m, c+736, g, int32(44))
	*(*int32)(unsafe.Add(a, uint32(d)+720)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = c + 344
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 67108860
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 274877907008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+980)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = k
	base.MemoryFill(m, c+840, g, int32(36))
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1000)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1008)) = g
	base.MemoryFill(m, c+6176, g, int32(48))
	bB = 68719476751
	*(*int64)(unsafe.Add(a, uint32(c)+904)) = bB
	bC = 47244640260
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+960)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+968)) = bB
	ad = c
	goto s
t:
	F = 8601730
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = 47244640256
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l1
	if l5 != 0 {
		goto ap
	}
	aI = 8851735
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aI
	if l5 != 0 {
		goto ar
	}
	aJ = 8460635
as:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8814433, f+48)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	if l5 != 0 {
		goto n
	}
	h = 11
	goto v
ap:
	aI = 9104265
	goto aq
ar:
	aJ = 8573296
	goto as
d:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = 2
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l3
	if l5 != 0 {
		goto at
	}
	aK = 8922349
au:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aK
	if l5 != 0 {
		goto av
	}
	aL = 8460635
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aL
	aM = 0
	m.StepsLeft = b - 1
	Fn9110(m, aM, 2, 9015053, f+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	if l5 != 0 {
		goto n
	}
	i = aM
	goto x
at:
	aK = 9104265
	goto au
av:
	aL = 8573296
	goto aw
a:
	G = 1
	goto g
H:
	if 1073741824 < uint32(h) {
		G = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = h
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = h
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = base.B2i32(h != 0)
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = h
	goto a
C:
	if 1 < uint32(h) {
		G = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = h
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	goto a
I:
	j = l2
	goto J
b:
	H = 1
	goto h
T:
	if 1073741824 < uint32(j) {
		H = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = j
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = j
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = base.B2i32(j != 0)
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = j
	goto b
O:
	if 1 < uint32(j) {
		H = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = j
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	goto b
c:
	I = 1
	goto i
ad:
	if 1073741824 < uint32(i) {
		I = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = i
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = i
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = base.B2i32(i != 0)
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	goto c
Y:
	if 1 < uint32(i) {
		I = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = i
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(t))) = -558043678
	af = t + 4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 1180
	*(*int32)(unsafe.Add(a, uint32(af))) = 1181
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	goto af
ag:
	aN = l4 + 16
	ag = t + 4
	ah = 2097152
	q = 17
	aG = 47
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(21 < uint32(q))|base.B2i32(uint32(J) <= uint32(ah)) == 0 {
		goto ay
	}
	x = q - 10
	if base.B2i32(16 < uint32(x))|base.B2i32(uint32(q) < uint32(x))|base.B2i32(15 < uint32(q-x)) != 0 {
		av = 0
		goto o
	}
	aP = 2
	S = aP << (uint(q) % 32)
	aQ = int32(int64(int32(int64(S)+int64(int32(int64(int32(8)<<(uint(x)%32))+int64(J<<(uint(aP)%32)))))) + int64(int32(4)<<(uint(q)%32)))
	if aQ != 0 {
		goto az
	}
	y = p
aA:
	u = int32(1) << (uint(x) % 32)
	aR = u << 2
	ai = y + aR
	K = ai + aR
	if S != 0 {
		goto aB
	}
aC:
	aS = J - 7
	if uint32(aS) <= uint32(J) {
		goto aD
	}
	aT = 0
aE:
	aU = 1
	z = aU << (uint(q) % 32)
	T = K + z<<(uint(aU)%32)
	aV = T + z<<2
	aj = aV
	L = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == L {
		goto aG
	}
	cm = *(*int64)(unsafe.Add(a, uint32(L+aN)))
	ak = base.I32_wrap_i64(int64(uint64(cm&1099511627775*2297779722762296275) >> (uint(aG) % 64)))
	aW = K + ak<<1
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if aX != 0 {
		goto aH
	}
	aY = -1
aI:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	*(*int32)(unsafe.Add(a, uint32(T+ak<<2))) = L
	aZ = 32
	a0 = (aX + 1) & 65535
	if uint32(aZ) <= uint32(a0) {
		goto aJ
	}
	a1 = a0
aK:
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(a1)
	aj = aj + 4
	L = L + 1
	goto aF
ay:
	aO = 1
	ah = ah << (uint(aO) % 32)
	q = q + aO
	aG = aG - 1
	goto ax
o:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = av
	if av != 0 {
		B = t
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1731(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	goto ah
az:
	m.StepsLeft = b - 1
	bK = Fn1739(m, ag, aQ)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	y = bK
	goto aA
aB:
	base.MemoryFill(m, K, int32(0), S)
	goto aC
aD:
	aT = aS
	goto aE
aG:
	al = K
	N = 0
	U = p
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != N {
		goto aM
	}
	a4 = U << 2
	m.StepsLeft = b - 1
	r = Fn1739(m, ag, a4+int32(int64(S)+int64(int32(4)<<(uint(x)%32)))+28)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(r))) = -558043677
	a5 = r + 24
	ao = a5 + u<<2
	*(*int32)(unsafe.Add(a, uint32(ao+z<<1+a4))) = aN
	a6 = 0
	ap = u
	aq = a6
	V = a6
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != 0 {
		goto aO
	}
	A = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != z {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1740(m, ag, y)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	av = r
	goto o
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(T+ak<<2)))
	aY = bM
	goto aI
aJ:
	a1 = aZ
	goto aK
aR:
	bf = 2
	bg = N << (uint(bf) % 32)
	*(*int32)(unsafe.Add(a, uint32(y+bg))) = P
	*(*int32)(unsafe.Add(a, uint32(bg+ai))) = O
	al = al + bf
	N = N + 1
	U = P + U
	goto aL
aM:
	O = 32
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = N
	an = al
	P = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(am) {
		goto aR
	}
	if !(uint32(P) <= 65534) {
		O = O - 1
		goto aS
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if uint32(O) < uint32(a2) {
		goto aU
	}
	a3 = a2
aV:
	am = int32(int64(am) + int64(u))
	an = an + u<<1
	P = P + a3
	goto aT
aU:
	a3 = O
	goto aV
aO:
	*(*int32)(unsafe.Add(a, uint32(r+V+24))) = aq
	a7 = V + y
	bO = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	ap = ap - 1
	aq = aq + bO
	V = V + 4
	goto aN
aQ:
	ar = A & (u - 1) << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(ai+ar)))
	as = A << 1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(K+as))))
	if uint32(a8) < uint32(a9) {
		goto aW
	}
	W = a9
aX:
	if W == 0 {
		goto aY
	}
	ba = ar + y
	at = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*uint16)(unsafe.Add(a, uint32(as+ao))) = uint16(at)
	bQ = *(*int32)(unsafe.Add(a, uint32(ar+a5)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = at + W
	bb = 2
	X = u<<2 + z<<1 + r + 20 + (bQ+at)<<(uint(bb)%32)
	bc = T + A<<(uint(bb)%32)
	au = W
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au != 0 {
		goto a0
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bR | -2147483648
a1:
	A = A + 1
	goto aP
aW:
	W = a8
	goto aX
aY:
	bP = 65535
	*(*uint16)(unsafe.Add(a, uint32(as+ao))) = uint16(bP)
	goto a1
a0:
	bd = X + 4
	be = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	X = bd
	bc = aV + be<<2
	au = au - 1
	goto aZ
j:
	E = 1
	goto f
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+344))
	if b3 != 0 {
		Z = 0
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+348)))
	if b4 != 1 {
		Z = 0
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+416))
	b5 = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	if b5 != 9315840 {
		Z = 0
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	Z = base.B2i32(b6 == 9381376)
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if b7 != 0 {
		aa = p
		goto l
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+276)))
	if b8 != 1 {
		aa = p
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+344))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	if b9 != 9315840 {
		aa = p
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	aa = base.B2i32(ca == 9381376)
l:
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if cb != 0 {
		E = p
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)+792))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+720))
	if br < bs {
		goto a2
	}
	bt = bs
a3:
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bt
	D = s + 76
	aA = e + 12
	bu = -1
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + 1
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(bv) < uint32(cc) {
		goto a5
	}
	if aa != 0 {
		goto j
	}
	if Z == 0 {
		E = p
		goto f
	}
	base.MemoryCopy(m, s+344, e+272, int32(448))
	*(*int32)(unsafe.Add(a, uint32(s)+672)) = 0
	goto j
al:
	C = s + 76
	aw = 0
	if e == aw {
		az = aw
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if bl == 15 {
		az = aw
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = bV + bW
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bm
	ax = 2
	ay = C + bl<<(uint(ax)%32)
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ay+140))) = bm
	Y = 1
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = e + Y<<(uint(bX)%32)<<(uint(ax)%32) + Y<<(uint(bY)%32)<<(uint(Y)%32) + bZ<<(uint(ax)%32) + 24
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b0 != -558043680 {
		goto a6
	}
	bo = bn
a7:
	*(*int32)(unsafe.Add(a, uint32(ay)+72)) = bo
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b2 + 1
	az = Y
p:
	if az != 0 {
		goto j
	}
	E = p
	goto f
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bj)))
	e = bj
	bk = bU
	goto ak
a6:
	b1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = b1
	goto a7
a2:
	bt = br
	goto a3
a5:
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 0
	if v == aB {
		aE = aB
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if bw == 15 {
		aE = aB
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bx = cd + ce
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bx
	aC = 2
	aD = D + bw<<(uint(aC)%32)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aD+140))) = bx
	ab = 1
	cf = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = v + ab<<(uint(cf)%32)<<(uint(aC)%32) + ab<<(uint(cg)%32)<<(uint(ab)%32) + ch<<(uint(aC)%32) + 24
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if ci != -558043680 {
		goto a8
	}
	bz = by
a9:
	*(*int32)(unsafe.Add(a, uint32(aD)+72)) = bz
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ck + 1
	aE = ab
q:
	if aE != 0 {
		aA = aA + 4
		bu = bv
		goto a4
	}
	E = p
	goto f
a8:
	cj = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = cj
	goto a9
an:
	bA = 9104265
	goto ao
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, cV, W, cW, a8, cX, cY, cZ, c0, c1, a9, c2, c3, ba, X, bb int32
	var c4, c5, bc, c6, c7, bd, c8, c9, da, db, dc, dd, Y, be, Z, bf int32
	var bg, h, aa, bh, bi, ab, c, k, bj, de, g, ac, df, bk, ad, bl int32
	var bm, ae, af, ag, dg, f, ah, y, bn, bo, dh, di, dj, d, bp, dk int32
	var dl, l, ai, n, u, aj, z, bq, br, dm, bs, dn, bt, do, bu, dp int32
	var dq, dr, ds, dt, du, dv, bv, ak, al, bw, am, dw, an, bx, ao, ap int32
	var i, o, v, by, aq, dx, dy, e, A, bz, bA, bB, bC, bD, bE, bF int32
	var p, ar, as, B, bG, bH, bI, bJ, C, bK, bL, bM, bN, at, dz, au int32
	var av, bO, D, dA, bP, bQ, aw, bR, bS, E, q, ax, bT, F, ay, az int32
	var aA, aB, aC, aD, aE, aF, bU, dB, dC, bV, bW, bX, r, G, H, s int32
	var aG, bY, I, aH, aI, aJ, aK, aL, aM, aN, aO, bZ, dD, dE, b0, aP int32
	var b1, b2, b3, J, j, aQ, K, L, b4, dF, dG, b5, dH, dI, b6, dJ int32
	var b7, aR, t, b8, dK, b9, ca, cb, aS, dL, cc, cd, ce, cf, cg, ch int32
	var aT, ci, w, N, cj, x, dM, ck, dN, dO, cl, O, P, aU, aV, cm int32
	var Q, aW, dP, cn, co, aX, dQ, cp, R, cq, dR, cr, S, aY, aZ, cs int32
	var dS, dT, ct, cu, cv, dU, dV, a0, dW, dX, dY, cw, a1, cx, cy, cz int32
	var cA, cB, cC, cD, cE, a2, cF, dZ, d0, T, a3, a4, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, d1, U, a5, cO, cP, d2, d3, V, d4, a6, d5, cQ int32
	var cR, cS, cT, d6, d7, d8, cU, d9, ea, eb, ec int32
	a7 = 0
	cV = m.G0
	W = cV - 32
	m.G0 = W
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a8 = Fn2667(m, l1, cW)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2643(m, l2)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cZ = Fn2667(m, l0, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = 0
	m.StepsLeft = b - 1
	c2 = Fn2628(m, l1, c0, c1, a9)
	a = m.M
	b = m.StepsLeft
	if c2 == a9 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = Y + be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = bf + l3
	h = bg + be
	aa = 0 - h
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = a7
	c = a7
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = ab + bi
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if de != 0 {
		goto j
	}
	al = 1
	bw = c - al
	if aa != bw {
		ab = ab + al
		c = bw
		k = k - al
		goto i
	}
c:
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	dw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
a:
	m.G0 = W + 32
	m.StepsLeft = b
	return a8 ^ 1
b:
	m.StepsLeft = b
	return 0
d:
	an = 0 - f
	bx = 3
	ao = 2
	ap = int32(uint32(an+h+c+bx) >> (uint(ao) % 32))
	i = bp - g
	o = int32(uint32(i+bx) >> (uint(ao) % 32))
	v = ap - o + 1
	by = int32(uint32(ad+4) >> (uint(ao) % 32))
	aq = ap + o + v
	if 9 <= uint32(aq) {
		goto k
	}
	e = W
l:
	A = h - f + c
	bz = k - f
	if uint32(d) < uint32(bz) {
		goto m
	}
	bA = bz
n:
	bB = bA + f
	bC = 0
	bD = k + an
	if uint32(d) < uint32(bD) {
		goto o
	}
	bE = bD
p:
	bF = an - bE + h + c
	p = bC
	ar = bF
	as = (h-bB+c)<<2 + 10865376
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = p + e
	if 4 <= uint32(ar) {
		goto r
	}
	bH = k + (bC - f)
	if uint32(d) < uint32(bH) {
		goto s
	}
	bI = bH
t:
	bJ = bi + bI + (c ^ -1)
	C = A - bF
	if c != aa+bB+p {
		goto u
	}
	aw = C
	bR = bJ
	bS = B
v:
	if aw != 0 {
		goto w
	}
x:
	if uint32(v) < uint32(by) {
		goto y
	}
	bW = by
z:
	bX = 2
	r = ap<<(uint(bX)%32) + e
	G = r + o<<(uint(bX)%32)
	H = i + ac - 1
	s = i
	aG = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto B
	}
	if o == 1 {
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G-8)))
	b7 = i & 3
	if b7 != 0 {
		goto D
	}
	aR = 4
E:
	t = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(aR<<(uint(t)%32))+uint32(_consts[5])))
	dK = base.I32_div_u_s(dJ, b8)
	b9 = *(*int32)(unsafe.Add(a, uint32((5-aR)<<(uint(t)%32))+uint32(_consts[6])))
	ca = 1
	cb = (o - ca) << (uint(t) % 32)
	aS = r + cb
	dL = *(*int32)(unsafe.Add(a, uint32(aS)))
	cc = dK + b9*dL
	cd = 3
	ce = i + cd
	cf = int32(uint32(ce)>>(uint(t)%32)) - ca
	cg = -4
	ch = e + (A+cd)&cg
	aT = 0
	ci = aT
	w = aT
	N = aT - ce&cg
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == v {
		goto e
	}
	cj = (w ^ -1) << 2
	x = r + cj
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	ck = dM + ci*10000
	dN = *(*int32)(unsafe.Add(a, uint32(x-4)))
	dO = base.I32_div_u_s(dN, b8)
	cl = ck*b9 + dO
	if uint32(cl) < uint32(cc) {
		a0 = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	O = base.I32_div_u_s(cl, cc)
	P = ch
	aU = cf
	aV = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto H
	}
	R = cb + (r - o<<(uint(t)%32) - w<<2)
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	dR = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = dR*O + aV
	*(*int32)(unsafe.Add(a, uint32(R))) = cq - cr
	if uint32(cr) <= uint32(cq) {
		a0 = O
		goto f
	}
	S = ch
	aY = cf
	aZ = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dU + (dV + aZ)
	a0 = O - 1
f:
	*(*int32)(unsafe.Add(a, uint32(G+v<<(uint(t)%32)+cj))) = a0
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ci = dW
	w = w + 1
	N = N - 4
	goto F
h:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ba) < uint32(l3) {
		goto K
	}
	X = l3
L:
	m.StepsLeft = b - 1
	bb = Fn2642(m, c3, X)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = c5 + X
	if bc != 0 {
		goto M
	}
N:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	c9 = Fn2667(m, bd, c8)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto O
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = base.B2i32(dc != dd)
	goto a
K:
	X = ba
	goto L
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, c6, c7, bc)
	goto N
O:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = 0
	goto a
j:
	g = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = g + bh
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if df == 0 {
		goto Q
	}
	bk = Z - g
	if uint32(c+h) < uint32(bk) {
		goto c
	}
	ad = bg - Y + c + g
	bl = 1
	bm = bk - bl
	ae = bm
	af = 0
	ag = bh + Z - bl
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto S
	}
	f = bm
T:
	ah = 1
	y = ad + ah
	if uint32(y) <= uint32(l3) {
		goto U
	}
	bn = bf - Y + c + g + ah
V:
	m.StepsLeft = b - 1
	bo = Fn2642(m, bn, l3)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = di + dj + c
	bp = Z - f
	if bp-1 != g {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dk != 1 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	l = dl
	ai = y
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) < uint32(ai) {
		goto X
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dv)
	bv = 1
	l = l + bv
	ai = ai + bv
	goto W
Q:
	g = g + 1
	goto P
Y:
	ak = 1
	ae = ae - ak
	af = af + ak
	ag = ag - ak
	goto R
S:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dg == 0 {
		goto Y
	}
	f = af
	goto T
U:
	bn = ah
	goto V
X:
	if uint32(y) < uint32(d) {
		goto Z
	}
	n = d
aa:
	if n != 0 {
		goto ab
	}
ac:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(n) < uint32(aj) {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	do = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bt + (l + n) - (do + aj + bt)
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.StepsLeft = b - 1
	dq = Fn2667(m, bu, dp)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = base.B2i32(dt != du)
	goto a
Z:
	n = y
	goto aa
ab:
	base.MemoryCopy(m, l, bj, n)
	goto ac
ad:
	z = n
	bq = aj
	br = u
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(bq) <= uint32(z)) {
		dm = 0
		*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(dm)
		bs = *(*int32)(unsafe.Add(a, uint32(l2)))
		dn = *(*int32)(unsafe.Add(a, uint32(bs)))
		z = z + 1
		bq = dn
		br = bs
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 0
	goto ae
af:
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = 0
	goto a
k:
	m.StepsLeft = b - 1
	dx = Fn9574(m, aq, 4, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	e = dx
	goto l
m:
	bA = d
	goto n
o:
	bE = d
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	bG = 4
	p = p + bG
	ar = ar - bG
	as = as - 16
	goto q
s:
	bI = d
	goto t
u:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	bL = k - f
	if uint32(d) < uint32(bL) {
		goto ah
	}
	bM = bL
ai:
	bN = aa + (f + bM) - c + p + 4
	if uint32(bN) < uint32(C) {
		goto aj
	}
	at = C
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	au = 0
	av = dz
	bO = bK
	D = bJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(au) {
		goto am
	}
	dA = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bP = av*dA + bO
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	bQ = 1
	au = au + bQ
	av = av * 10
	bO = bP
	D = D - bQ
	goto al
ah:
	bM = d
	goto ai
aj:
	at = bN
	goto ak
am:
	aw = C - at
	bR = D
	bS = p + e + 4
	goto v
w:
	E = bR
	q = aw
	ax = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto x
	}
	bT = 4
	if uint32(bT) <= uint32(q) {
		goto ao
	}
	F = q
ap:
	if uint32(q) <= 3 {
		goto aq
	}
	m.StepsLeft = b - 1
	dC = Fn2631(m, E-3)
	a = m.M
	b = m.StepsLeft
	bV = dC
ar:
	*(*int32)(unsafe.Add(a, uint32(bS+ax<<2))) = bV
	E = E - F
	q = q - F
	ax = ax + 1
	goto an
ao:
	F = bT
	goto ap
aq:
	az = 0
	aB = 1
	aD = F
	aF = E
	ay = az
	aA = aB
	aC = aD
	aE = aF
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		bV = ay
		goto ar
	}
	bU = 1
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	az = aA*dB + ay
	aB = aA * 10
	aD = aC - bU
	aF = aE - bU
	ay = az
	aA = aB
	aC = aD
	aE = aF
	goto as
y:
	bW = v
	goto z
B:
	bY = 4
	if uint32(bY) <= uint32(s) {
		goto at
	}
	I = s
au:
	if uint32(s) <= 3 {
		goto av
	}
	m.StepsLeft = b - 1
	dE = Fn2631(m, H-3)
	a = m.M
	b = m.StepsLeft
	b0 = dE
aw:
	*(*int32)(unsafe.Add(a, uint32(r+aG<<2))) = b0
	H = H - I
	s = s - I
	aG = aG + 1
	goto A
at:
	I = bY
	goto au
av:
	aI = 0
	aK = 1
	aM = I
	aO = H
	aH = aI
	aJ = aK
	aL = aM
	aN = aO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		b0 = aH
		goto aw
	}
	bZ = 1
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	aI = aJ*dD + aH
	aK = aJ * 10
	aM = aL - bZ
	aO = aN - bZ
	aH = aI
	aJ = aK
	aL = aM
	aN = aO
	goto ax
e:
	cw = 1
	a1 = 2
	cx = int32(uint32(ad+4) >> (uint(a1) % 32))
	cy = 3
	cz = A + cy
	cA = i + cy
	cB = int32(uint32(cz)>>(uint(a1)%32)) - int32(uint32(cA)>>(uint(a1)%32)) + cw
	if uint32(cx) < uint32(cB) {
		goto ay
	}
	cC = cB
az:
	cD = -4
	cE = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	T = cF + dZ + d0 - cE
	a3 = cw - cC
	a4 = e + cz&cD + cA&cD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 != 0 {
		goto aB
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G+(bW-cE)<<2)))
	U = T
	a5 = d1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cF) <= uint32(U) {
		goto aD
	}
	if 9 <= uint32(aq) {
		goto aE
	}
aF:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	a6 = d4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if d5 != 0 {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cQ) < 2 {
		goto g
	}
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ - cR
	cS = a6 + cR
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cS
	a6 = cS
	goto aG
aH:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	dY = base.I32_div_u_s(dX, J)
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	goto e
C:
	aP = 3
	b1 = A + aP
	b2 = 2
	b3 = int32(uint32(b1) >> (uint(b2) % 32))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	j = e + b1&-4 - 8
	aQ = b3 - int32(uint32(i+aP)>>(uint(b2)%32))
	K = e + b3<<(uint(aP)%32)
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto aH
	}
	L = j + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(b4) < uint32(J) {
		goto aJ
	}
	b5 = base.I32_div_u_s(b4, J)
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	dH = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dI + (dH-b5*J)*10000
aK:
	b6 = 4
	j = j - b6
	aQ = aQ - 1
	K = K - b6
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dF + dG*10000
	goto aK
D:
	aR = b7
	goto E
H:
	cm = P + N
	Q = *(*int32)(unsafe.Add(a, uint32(cm)))
	aW = 10000
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = dP*O + aV
	co = base.I32_div_u_s(cn, aW)
	aX = cn - co*aW
	dQ = base.B2i32(uint32(Q) < uint32(aX))
	if uint32(Q) < uint32(aX) {
		goto aL
	}
	cp = Q
aM:
	*(*int32)(unsafe.Add(a, uint32(cm))) = cp - aX
	P = P + 4
	aU = aU - 1
	aV = co + dQ
	goto G
aL:
	cp = Q + aW
	goto aM
J:
	cs = S + N
	dS = *(*int32)(unsafe.Add(a, uint32(cs)))
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	ct = dS + (dT + aZ)
	cu = 10000
	cv = base.I32_div_u_s(ct, cu)
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct - cv*cu
	S = S + 4
	aY = aY - 1
	aZ = cv
	goto I
ay:
	cC = cx
	goto az
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(a4)))
	cH = 100
	cI = base.I32_div_u_s(cG, cH)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cG-cI*cH)+uint32(_consts[7]))))
	cK = 4
	cL = 3855
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[7]))))
	*(*int32)(unsafe.Add(a, uint32(T-3))) = (cJ<<(uint(cK)%32)|cJ)&cL<<16 | (cM<<(uint(cK)%32)|cM)&cL
	cN = 4
	T = T - cN
	a3 = a3 + 1
	a4 = a4 + cN
	goto aA
aD:
	cO = 10
	cP = base.I32_div_u_s(a5, cO)
	d2 = a5 - cP*cO
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(d2)
	U = U - 1
	a5 = cP
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	goto aF
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	m.StepsLeft = b - 1
	d7 = Fn2667(m, cT, d6)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		goto aO
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ea)+16)) = base.B2i32(eb != ec)
	goto a
g:
	goto aN
aO:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(d8)+16)) = cU
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = cU
	goto a
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aY, aZ, at, bV, a0, Z, bW, a1, a2, a3, bX, bY, bZ, b0, b1 int32
	var b2, b3, s, aa, t, a4, a5, n, a6, a7, b4, b5, b6, b7, b8, b9 int32
	var au, av, aw, ca, ab, D, E, u, c, f, i, F, j, cb, cc, cd int32
	var a8, G, a9, ce, H, ba, cf, bb, I, J, bc, v, cg, ch, ac, ci int32
	var ad, ax, ay, bd, cj, be, K, bf, ck, ae, cl, h, az, cm, cn, bg int32
	var co, e, cp, bh, L, N, bi, cq, aA, cr, cs, aB, aC, bj, af, bk int32
	var O, ct, cu, cv, cw, bl, P, ag, aD, cx, o, bm, Q, cy, cz, cA int32
	var cB, bn, cC, bo, bp, bq, p, cD, cE, aE, w, cF, cG, ah, aF, aG int32
	var br, cH, bs, R, cI, bt, bu, cJ, cK, aH, cL, bv, cM, S, cN, l int32
	var aI, cO, cP, bw, cQ, g, cR, bx, T, by, bz, cS, bA, bB, U, V int32
	var cT, bC, ai, aj, bD, q, W, X, x, aJ, Y, ak, d, al, y, aK int32
	var bE, bF, aL, cU, z, A, cV, cW, cX, bG, bH, am, cY, bI, an, bJ int32
	var aM, bK, bL, aN, bM, cZ, c0, bN, aO, bO, c1, c2, c3, c4, c5, c6 int32
	var c7, aP, aQ, B, c8, c9, da, db, dc, dd, de, df, dg, aR, bP, bQ int32
	var dh, di, C, ao, ap, aq, ar, as, bR, bS, dj, dk, k, dl, dm, bT int32
	var aS, bU, aT, aU, dn, do, aV int32
	var aW, aX int64
	_ = bZ
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if aY == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if at == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	a0 = bV + 1
	if a0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a0
d:
	if l2 != r {
		goto D
	}
	m.StepsLeft = b - 1
	Fn12444(m, l0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aV = 1
t:
	m.StepsLeft = b
	return aV
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	a1 = bW + 1
	if a1 != 0 {
		goto E
	}
	a3 = Z
F:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+24)))
	if bX != 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn12444(m, l0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bZ = Fn12433(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	m.StepsLeft = b - 1
	Fn2699(m, b2+8, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	as = l0
	bR = l1
G:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m.StepsLeft = b - 1
	Fn2807(m, as, bS)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)+12))
	k = dk
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		aV = 1
		goto t
	}
	m.StepsLeft = b - 1
	Fn2807(m, k, bS)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dm == 1 {
		goto H
	}
I:
	aS = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if bU != 0 {
		k = bU
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if as == aT {
		goto K
	}
	if aT != 0 {
		aS = aT
		goto J
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn12108(m, aU, 9003651, aU)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	k = aU
	goto h
l:
	s = 0
	aa = -1
	if base.B2i32(l0 == s)|base.B2i32(l2 == s) != 0 {
		C = aa
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 18 {
		C = aa
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto L
	}
	if a4 != r {
		C = aa
		goto b
	}
	a5 = r
M:
	if l2 == a5 {
		C = aa
		goto b
	}
	if uint32(t) <= 11 {
		goto N
	}
O:
	ao = l0
	ap = l1
	aq = s
	ar = 1
m:
	if ar != 0 {
		aV = aq
		goto t
	}
	as = ao
	bR = ap
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == 0 {
		goto l
	}
	a3 = a2
	goto F
a:
	m.StepsLeft = b
	return 0
b:
	ao = l0
	ap = l1
	aq = s
	ar = C
	goto m
L:
	a5 = a4
	goto M
P:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a6 = 0
	a7 = base.B2i32(n == a6)
	if a7|a7 == a6 {
		goto Q
	}
R:
	switch t - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	dh = Fn12434(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	C = dh
	goto b
N:
	if int32(1)<<(uint(t)%32)&446 != 0 {
		goto P
	}
	if t == 11 {
		C = 2
		goto b
	}
	goto O
Q:
	if t == 2 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if l0 == b6 {
		goto V
	}
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if b8 != l0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b9
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if av != 0 {
		goto X
	}
Y:
	if au != 0 {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto R
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if b4 != l0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = b5
	goto n
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b7
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = au
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = av
	goto aa
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l2 == c5 {
		goto ab
	}
	m.StepsLeft = b - 1
	c6 = Fn12433(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aP = c6
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aQ != 0 {
		goto ad
	}
	bQ = aP
ae:
	ao = l0
	ap = l1
	aq = s
	ar = bQ
	goto m
S:
	aw = 0
	ca = m.G0
	ab = ca - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aw
	D = l0
	E = l1
	u = aw
	c = l0
	f = ab
	i = -1
	F = s
	j = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j == cb {
		goto af
	}
	m.StepsLeft = b - 1
	cc = Fn12434(m, c, j)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc < 0 {
		goto ag
	}
	a8 = u
ah:
	G = a8
ai:
	a9 = -1
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ce - 1 {
	case 0:
		goto aj
	case 1:
		aA = i
		goto u
	case 2, 3, 4, 6, 7:
		goto ak
	default:
		ai = a9
		aj = i
	case 18, 19:
		q = D
		W = E
		X = a9
		x = f
		aJ = i
		Y = F
		ak = j
		goto v
	}
w:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bD != 0 {
		u = ai
		c = bD
		i = aj
		goto i
	}
	q = D
	W = E
	X = ai
	x = f
	aJ = aj
	Y = F
	ak = j
v:
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if q != c {
		goto al
	}
am:
	if d != 0 {
		goto an
	}
ao:
	m.G0 = x + 16
	ao = q
	ap = W
	aq = Y
	ar = X
	goto m
af:
	G = u
	goto ai
ag:
	a8 = -1
	goto ah
o:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cT != 1 {
		ai = U
		aj = V
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bC != 0 {
		u = U
		c = bC
		i = V
		goto i
	}
	ai = U
	aj = V
	goto w
x:
	if aC == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bk == 0 {
		goto p
	}
	O = bk
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if ct != -1 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cu != cv {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bA = aB
	bB = cw
aq:
	*(*int32)(unsafe.Add(a, uint32(af))) = bB
	U = bA
	V = bj
	goto o
u:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cr == 0 {
		goto ar
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = G
	aC = cs
	bj = aA
	af = c + 36
	goto x
ak:
	q = D
	W = E
	X = G
	x = f
	aJ = i
	Y = F
	ak = j
	goto v
aj:
	H = i + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ba == 0 {
		aA = H
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = G
	I = cf
	J = ba
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ae = m.T0[ck].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ae == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	h = ae
z:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if az != 0 {
		goto av
	}
	cn = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	bg = m.T0[cn].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if bg != 0 {
		e = bg
		goto A
	}
	L = -1
	N = h
B:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi != 0 {
		bb = L
		I = N
		J = bi
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cq != 0 {
		goto aw
	}
	U = L
	V = H
	goto o
at:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if bc == 0 {
		h = I
		goto z
	}
	v = bc
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if cg < -1 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ch != -1 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if ac != ad {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = H
q:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if bf != 0 {
		v = bf
		goto ax
	}
	h = I
	goto z
ay:
	if ac == ad {
		goto aA
	}
	if ac == 0 {
		goto aB
	}
	if ad == 0 {
		goto aC
	}
	ax = ac
	ay = ad
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bd != cj {
		goto aE
	}
	be = 1
	if bd != 0 {
		ax = ax + be
		ay = ay + be
		goto aD
	}
	K = 1
j:
	if K == 0 {
		goto q
	}
	goto az
aA:
	K = 1
	goto j
aB:
	K = 0
	goto j
aC:
	K = 0
	goto j
aE:
	K = 0
	goto j
au:
	L = -1
	N = 0
	goto B
A:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(e))) = aW
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if cp == 0 {
		goto aF
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	L = bb
	N = h
	goto B
av:
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cm
	e = az
	goto A
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto aG
aw:
	aB = L
	aC = N
	bj = H
	af = c + 36
	goto x
ar:
	U = G
	V = aA
	goto o
p:
	P = -1
	ag = f + 8
	aD = f + 12
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if o == 0 {
		T = P
		goto e
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == bm {
		goto f
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy != 120 {
		goto f
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cz != 109 {
		goto f
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if cA != 108 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	if cB != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bn = Fn12455(m, j)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn
	if bn != 0 {
		goto aH
	}
	bo = -1
aI:
	by = bo
aJ:
	if by == -1 {
		goto aK
	}
	bz = aB
aL:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = bz
	bB = cS
	goto aq
y:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if bl != 0 {
		O = bl
		goto ap
	}
	goto p
e:
	by = T
	goto aJ
f:
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bp == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		goto r
	}
	p = bq
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if cD < -1 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cE != -1 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if w == 0 {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cF == 0 {
		goto c
	}
	if cx == 2 {
		goto aN
	}
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ah != w {
		goto aP
	}
	bt = aE
aQ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt
aR:
	T = 0
	goto e
aH:
	bo = 0
	goto aI
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	aH = Fn12487(m, j, cJ, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aH == 0 {
		T = P
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bv == 0 {
		goto aS
	}
	l = bv
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aI != 0 {
		goto aU
	}
	cP = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	bw = m.T0[cP].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bw == 0 {
		T = P
		goto e
	}
	g = bw
aV:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(g))) = aX
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if cR == 0 {
		goto aW
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -8589934593
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	goto aR
c:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if bu != 0 {
		p = bu
		goto aM
	}
	goto r
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cG == 0 {
		goto c
	}
	goto aO
aP:
	if w == ah {
		goto aY
	}
	if w == 0 {
		goto aZ
	}
	if ah == 0 {
		goto a0
	}
	aF = w
	aG = ah
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if br != cH {
		goto a2
	}
	bs = 1
	if br != 0 {
		aF = aF + bs
		aG = aG + bs
		goto a1
	}
	R = 1
k:
	if R == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = cI
	goto aQ
aY:
	R = 1
	goto k
aZ:
	R = 0
	goto k
a0:
	R = 0
	goto k
a2:
	R = 0
	goto k
aS:
	cM = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	S = m.T0[cM].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if S == 0 {
		T = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = S
	l = S
	goto aT
aU:
	cO = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cO
	g = aI
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	goto aX
aK:
	bz = P
	goto aL
al:
	al = c
	y = aJ
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bE = 0
	if base.B2i32(20 < uint32(aK))|base.B2i32(int32(1)<<(uint(aK)%32)&1572866 == bE) == bE {
		goto a4
	}
	an = y
a5:
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if bJ != 0 {
		D = q
		E = W
		u = X
		c = bJ
		f = x
		i = an
		F = Y
		j = ak
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if aK == 2 {
		goto a6
	}
a7:
	if q != aM {
		al = aM
		y = an
		goto a3
	}
	goto am
a4:
	if d == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL != 0 {
		goto a8
	}
	bH = bF
a9:
	am = bH
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if y <= cY {
		goto bb
	}
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if bI != 0 {
		am = bI
		goto ba
	}
s:
	an = y - 1
	goto a5
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if cU < y {
		goto C
	}
	z = aL
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if y <= cX {
		z = A
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
C:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG == 0 {
		goto s
	}
	bH = bG
	goto a9
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	goto C
bb:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = -1
	goto bc
a6:
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if bK != 0 {
		D = q
		E = W
		u = X
		c = bK
		f = x
		i = an
		F = Y
		j = ak
		goto i
	}
	goto a7
an:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 0 {
		goto bf
	}
bg:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN != 0 {
		goto bh
	}
bi:
	c3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ao
bf:
	aN = bL
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bM != 0 {
		aN = bM
		goto bj
	}
	goto bg
bh:
	aO = bN
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aO)))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[c1].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bO != 0 {
		aO = bO
		goto bk
	}
	goto bi
ab:
	aP = 0
	goto ac
ad:
	B = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if B == 0 {
		goto g
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c8 != 120 {
		goto g
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if c9 != 109 {
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if da != 108 {
		goto g
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	if db != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dc = Fn12455(m, l2)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aR = dc
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aR
	if aR != 0 {
		goto bm
	}
	bP = -1
bn:
	bQ = bP
	goto ae
g:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	m.StepsLeft = b - 1
	df = Fn12487(m, l2, de, B)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aR = df
	goto bl
bm:
	bP = aP
	goto bn
H:
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bT != 0 {
		k = bT
		goto h
	}
	goto I
K:
	k = 0
	goto h
}
func Fn7532(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, d, aL, c0, bm, aM, c1, c2, i, c3, S, c4, c5, c6, c7 int32
	var c8, c9, aN, da, db, bn, dc, dd, de, df, aO, bo, dg, dh, bp, bq int32
	var br, di, dj, bs, aP, dk, bt, aQ, bu, s, ab, dl, dm, aR, dn, do int32
	var dp, dq, ac, ad, bv, bw, bx, aS, ae, by, aT, bz, bA, bB, dr, bC int32
	var bD, y, c, af, ds, g, ag, dt, du, dv, t, ah, aU, dw, aV, bE int32
	var bF, bG, bH, dx, u, bI, bJ, bK, f, bL, n, dy, bM, bN, bO, dz int32
	var bP, dA, bQ, z, A, j, l, dB, dC, dD, dE, dF, dG, dH, ai, aW int32
	var dI, bR, dJ, bS, dK, dL, dM, B, aj, aX, dN, aY, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, ak, C, o, al, dO, dP, dQ, b1, dR, dS, dT, am int32
	var aZ, dU, b2, dV, b3, dW, dX, dY, D, an, a0, dZ, a1, b4, b5, b6 int32
	var b7, a2, a3, v, E, F, p, d0, d1, d2, b8, d3, b9, d4, d5, d6 int32
	var d7, d8, d9, ao, a4, ea, ca, eb, cb, ec, ed, ee, G, ap, a5, ef int32
	var a6, cc, cd, ce, cf, a7, a8, T, U, aq, eg, eh, ei, H, a9, ar int32
	var ej, ek, cg, el, em, en, ch, ci, eo, as, at, V, w, ep, eq, er int32
	var es, et, eu, ev, au, ba, ew, cj, ex, ck, ey, ez, eA, I, av, bb int32
	var eB, bc, cl, cm, cn, co, cp, cq, cr, cs, q, J, k, r, eC, eD int32
	var ct, eE, eF, eG, eH, eI, eJ, eK, aw, bd, eL, cu, eM, cv, eN, eO int32
	var eP, K, ax, be, eQ, bf, cw, cx, cy, cz, cA, cB, cC, L, W, ay int32
	var eR, eS, eT, cD, h, X, N, eU, eV, eW, cE, eX, cF, eY, eZ, e0 int32
	var e1, e2, cG, az, aA, Y, e3, e4, e5, O, aB, bg, e6, bh, cH, cI int32
	var cJ, cK, e7, e8, e9, bi, aC, P, fa, fb, cL, fc, fd, fe, cM, cN int32
	var Q, aD, Z, x, ff, fg, cO, fh, fi, fj, fk, fl, fm, fn, aE, bj int32
	var fo, cP, fp, cQ, fq, fr, fs, R, aF, bk, ft, bl, cR, cS, cT, cU int32
	var cV, cW, cX, aG, fu, fv, cY, fw, fx, cZ, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, aH, aI, aJ, aK, fI int32
	_, _, _, _, _, _, _, _, _, _, _ = dD, d4, em, er, eE, eG, eY, e0, fd, fh, fj
	aa = 0
	e = m.G0
	d = e + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aL-5) <= 4294967292 {
		goto C
	}
	bm = l0 + 48
	aM = 9
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if c1 == 10 {
		goto D
	}
	i = bm
E:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c3 != 7 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c4) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	c5 = Fn11462(m, S)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if c7&64 != 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c8 - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c9 != 7 {
		goto g
	}
h:
	aN = l0 - -64
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if da == 4 {
		goto F
	}
	bn = 2
	m.StepsLeft = b - 1
	dc = Fn9635(m, aN, e+-48, bn)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto i
	}
	aH = aN
	aI = 0
	aJ = aM
	aK = bn
d:
	m.StepsLeft = b - 1
	Fn9611(m, aJ, aK, 0, aI, aH)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn9610(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 == 0 {
		aH = aa
		aI = aa
		aJ = 1
		aK = aa
		goto d
	}
a:
	m.StepsLeft = b
	return
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = c2 + 8
	goto E
g:
	aH = i
	aI = 6
	aJ = aM
	aK = 1
	goto d
i:
	if aL == 2 {
		goto G
	}
	aO = l0 + 80
	bo = 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch dg - bo {
	case 0:
		bp = 0
		bq = bo
		goto j
	default:
	case 3:
		goto H
	}
	br = 3
	m.StepsLeft = b - 1
	di = Fn9635(m, aO, e+-52, br)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto I
	}
	bs = 0
J:
	if aL == 4 {
		goto K
	}
	aP = 0
L:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+24))
	if bs == 0 {
		s = bt
		ab = aP
		goto M
	}
	aQ = bt
	bu = aP
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	s = aQ
	ab = bu
M:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dl == 4 {
		goto O
	}
P:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aR == 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do == 1 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aR)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+27)))
	if dq != 0 {
		goto f
	}
	bC = 24013032
	bD = 7
	y = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab != 0 {
		goto R
	}
	g = 0
S:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, _consts[10]))
	du = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	t = du
	ah = dv
	aU = dt * 12
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u < af {
		f = u
		goto k
	}
	if 0 <= af {
		goto V
	}
	bI = af + u
	bJ = 0
	if bJ < bI {
		goto W
	}
	bK = bJ
X:
	f = bK
k:
	if uint32(u) < uint32(f+ag) {
		goto Y
	}
	bL = ag
Z:
	if ag < 0 {
		goto aa
	}
	n = bL
ab:
	if g != 0 {
		goto ac
	}
	bM = 0
ad:
	bN = 0
	if bN < n {
		goto ae
	}
	bO = bN
af:
	m.StepsLeft = b - 1
	Fn11433(m, e+-44, bM+bO, 278, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dA&4 != 0 {
		goto ag
	}
	cs = 0
	q = bP
	J = cs
	k = cs
	r = t
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= k {
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eC) <= uint32(J) {
		goto l
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if eD != 0 {
		goto ai
	}
	cB = k
	cC = r
aj:
	q = q + 24
	J = J + 1
	k = cB
	r = cC
	goto ah
F:
	db = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = db
	goto i
G:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+24))
	aQ = df
	bu = 0
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	bs = bq
	goto J
H:
	dh = *(*int32)(unsafe.Add(a, uint32(aO)))
	bp = dh
	bq = 0
	goto j
I:
	aH = aO
	aI = 1
	aJ = aM
	aK = br
	goto d
K:
	aP = l0 + 96
	goto L
O:
	m.StepsLeft = b - 1
	Fn11863(m, ab)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto P
f:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= s {
		goto ak
	}
	aS = s
al:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	ae = aS
am:
	if uint32(s) < uint32(ae+ac) {
		goto an
	}
	by = ac
ao:
	if ac < 0 {
		goto ap
	}
	aT = by
aq:
	bz = 0
	if bz < aT {
		goto ar
	}
	bA = bz
as:
	m.StepsLeft = b - 1
	bB = Fn11437(m, bA)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bC = bB
	bD = 775
	y = bB
	goto Q
ak:
	if 0 <= ad {
		goto at
	}
	bv = s + ad
	bw = 0
	if bw < bv {
		goto au
	}
	bx = bw
av:
	aS = bx
	goto al
at:
	ae = ad
	goto am
au:
	bx = bv
	goto av
an:
	by = s - ae
	goto ao
ap:
	aT = ac + s - ae
	goto aq
ar:
	bA = aT
	goto as
R:
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	g = ds
	goto S
U:
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c == dw {
		goto aw
	}
	bG = t
ax:
	bH = 12
	t = bG
	ah = ah + bH
	aU = aU - bH
	goto T
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if uint32(aV) < uint32(t) {
		goto ay
	}
	bE = t
az:
	if uint32(aV) < 0 {
		goto aA
	}
	bF = bE
aB:
	bG = bF
	goto ax
ay:
	bE = aV
	goto az
aA:
	bF = t
	goto aB
V:
	f = af
	goto k
W:
	bK = bI
	goto X
Y:
	bL = u - f
	goto Z
aa:
	n = ag + u - f
	goto ab
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bM = dy
	goto ad
ae:
	bO = u - n
	goto af
m:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aG)
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = fv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY == aG {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn11494(m, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fB
	fE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fH
	goto e
ag:
	bQ = 0
	z = bP
	A = bQ
	j = bQ
	l = t
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= j {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dB) <= uint32(A) {
		goto n
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if dC != 0 {
		goto aE
	}
	bY = j
	bZ = l
aF:
	z = z + 16
	A = A + 1
	j = bY
	l = bZ
	goto aD
aG:
	b0 = f + n
	if y == 0 {
		goto aH
	}
	v = z
	E = A
	F = j
	p = l
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= F-f {
		T = E
		U = F
		aq = p
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d0) <= uint32(E) {
		T = E
		U = F
		aq = p
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if d1 == 0 {
		a7 = F
		a8 = p
		goto o
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	if d2 != 0 {
		goto aJ
	}
aK:
	b9 = F + 1
	m.StepsLeft = b - 1
	d4 = Fn11483(m, y, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11488(m, c, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if E != p {
		a7 = b9
		a8 = p
		goto o
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if d7 != 0 {
		goto aL
	}
aM:
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ee = *(*int32)(unsafe.Add(a, _consts[11]))
	G = ed
	ap = ee
	a5 = ec * 12
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 != 0 {
		goto aO
	}
	a7 = b9
	a8 = G
o:
	v = v + 16
	E = E + 1
	F = a7
	p = a8
	goto aI
n:
	goto aG
aE:
	m.StepsLeft = b - 1
	dD = Fn11483(m, e+-44, z)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if A == l {
		goto aP
	}
	bX = l
aQ:
	bY = j + 1
	bZ = bX
	goto aF
aP:
	if j == l {
		goto p
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dF == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, _consts[10]))
	dH = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = dH
	aW = dG * 12
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != 0 {
		goto aS
	}
p:
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dM = *(*int32)(unsafe.Add(a, _consts[11]))
	B = dL
	aj = dM
	aX = dK * 12
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != 0 {
		goto aU
	}
	bX = B
	goto aQ
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dI != c {
		goto q
	}
	bR = ai + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dJ != l {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = j
q:
	bS = 12
	ai = ai + bS
	aW = aW - bS
	goto aR
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c == dN {
		goto aV
	}
	bV = B
aW:
	bW = 12
	B = bV
	aj = aj + bW
	aX = aX - bW
	goto aT
aV:
	aY = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if uint32(aY) < uint32(B) {
		goto aX
	}
	bT = B
aY:
	if uint32(aY) < uint32(l+1) {
		goto aZ
	}
	bU = bT
a0:
	bV = bU
	goto aW
aX:
	bT = aY
	goto aY
aZ:
	bU = B
	goto a0
b:
	if g == 0 {
		ci = U
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = eh
	a9 = ei
	ar = U
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		ci = ar
		goto r
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if ej != 0 {
		goto a2
	}
	ch = ar
a3:
	H = H + (eg<<1&8 ^ 24)
	a9 = a9 - 1
	ar = ch
	goto a1
aH:
	ak = z
	C = A
	o = l
	al = j
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= al-f {
		T = C
		U = j
		aq = o
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dO) <= uint32(C) {
		T = C
		U = j
		aq = o
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if dP == 0 {
		a2 = o
		a3 = al
		goto s
	}
	m.StepsLeft = b - 1
	Fn11488(m, c, ak)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b1 = al + 1
	if C != o {
		a2 = o
		a3 = b1
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dR != 0 {
		goto a5
	}
a6:
	dW = *(*int32)(unsafe.Add(a, _consts[10]))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dY = *(*int32)(unsafe.Add(a, _consts[11]))
	D = dX
	an = dY
	a0 = dW * 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != 0 {
		goto a8
	}
	a2 = D
	a3 = b1
s:
	ak = ak + 16
	C = C + 1
	o = a2
	al = a3
	goto a4
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	dT = *(*int32)(unsafe.Add(a, _consts[11]))
	am = dT
	aZ = dS * 12
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		goto a6
	}
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if dU != c {
		goto t
	}
	b2 = am + 4
	dV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dV != o {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = b0
t:
	b3 = 12
	am = am + b3
	aZ = aZ - b3
	goto a9
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if c == dZ {
		goto ba
	}
	b6 = D
bb:
	b7 = 12
	D = b6
	an = an + b7
	a0 = a0 - b7
	goto a7
ba:
	a1 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(a1) < uint32(D) {
		goto bc
	}
	b4 = D
bd:
	if uint32(a1) < uint32(o+1) {
		goto be
	}
	b5 = b4
bf:
	b6 = b5
	goto bb
bc:
	b4 = a1
	goto bd
be:
	b5 = D
	goto bf
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = d3 + 1
	goto aK
aL:
	d8 = *(*int32)(unsafe.Add(a, _consts[10]))
	d9 = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = d9
	a4 = d8 * 12
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ea != c {
		goto u
	}
	ca = ao + 4
	eb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eb != p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = b0
u:
	cb = 12
	ao = ao + cb
	a4 = a4 - cb
	goto bg
aO:
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c == ef {
		goto bh
	}
	ce = G
bi:
	cf = 12
	G = ce
	ap = ap + cf
	a5 = a5 - cf
	goto aN
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if uint32(a6) < uint32(G) {
		goto bj
	}
	cc = G
bk:
	if uint32(a6) < uint32(p+1) {
		goto bl
	}
	cd = cc
bm:
	ce = cd
	goto bi
bj:
	cc = a6
	goto bk
bl:
	cd = G
	goto bm
r:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = eo + T<<4
	at = T
	V = ci
	w = aq
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ep) <= uint32(at) {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(as+8))))
	if eq != 0 {
		goto bo
	}
	cq = V
	cr = w
bp:
	as = as + 16
	at = at + 1
	V = cq
	w = cr
	goto bn
a2:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(H+9))))
	if ek != 0 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	em = Fn11483(m, e+-44, H)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ch = ar + 1
	goto a3
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	el = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = el + 1
	goto br
bo:
	m.StepsLeft = b - 1
	er = Fn11483(m, e+-44, as)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if at == w {
		goto bs
	}
	cp = w
bt:
	cq = V + 1
	cr = cp
	goto bp
bs:
	if V == w {
		goto v
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if et == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, _consts[10]))
	ev = *(*int32)(unsafe.Add(a, _consts[11]))
	au = ev
	ba = eu * 12
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != 0 {
		goto bv
	}
v:
	ey = *(*int32)(unsafe.Add(a, _consts[10]))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eA = *(*int32)(unsafe.Add(a, _consts[11]))
	I = ez
	av = eA
	bb = ey * 12
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb != 0 {
		goto bx
	}
	cp = I
	goto bt
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	if ew != c {
		goto w
	}
	cj = au + 4
	ex = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ex != w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = V
w:
	ck = 12
	au = au + ck
	ba = ba - ck
	goto bu
bx:
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == eB {
		goto by
	}
	cn = I
bz:
	co = 12
	I = cn
	av = av + co
	bb = bb - co
	goto bw
by:
	bc = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(bc) < uint32(I) {
		goto bA
	}
	cl = I
bB:
	if uint32(bc) < uint32(w+1) {
		goto bC
	}
	cm = cl
bD:
	cn = cm
	goto bz
bA:
	cl = bc
	goto bB
bC:
	cm = I
	goto bD
bE:
	if y == 0 {
		goto bF
	}
	h = q
	X = J
	N = k
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= N-f {
		az = h
		aA = X
		Y = N
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eU) <= uint32(X) {
		az = h
		aA = X
		Y = N
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if eV != 0 {
		goto bH
	}
	cG = N
bI:
	h = h + 24
	X = X + 1
	N = cG
	goto bG
l:
	goto bE
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if ct == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eG = Fn11468(m, e+-44, ct, q)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
bK:
	if J == r {
		goto bL
	}
	cA = r
bM:
	cB = k + 1
	cC = cA
	goto aj
bJ:
	m.StepsLeft = b - 1
	eE = Fn11483(m, e+-44, q)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bK
bL:
	if k == r {
		goto x
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if eI == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[10]))
	eK = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = eK
	bd = eJ * 12
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd != 0 {
		goto bO
	}
x:
	eN = *(*int32)(unsafe.Add(a, _consts[10]))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, _consts[11]))
	K = eO
	ax = eP
	be = eN * 12
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != 0 {
		goto bQ
	}
	cA = K
	goto bM
bO:
	eL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eL != c {
		goto y
	}
	cu = aw + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if eM != r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k
y:
	cv = 12
	aw = aw + cv
	bd = bd - cv
	goto bN
bQ:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c == eQ {
		goto bR
	}
	cy = K
bS:
	cz = 12
	K = cy
	ax = ax + cz
	be = be - cz
	goto bP
bR:
	bf = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if uint32(bf) < uint32(K) {
		goto bT
	}
	cw = K
bU:
	if uint32(bf) < uint32(r+1) {
		goto bV
	}
	cx = cw
bW:
	cy = cx
	goto bS
bT:
	cw = bf
	goto bU
bV:
	cx = K
	goto bW
c:
	e3 = *(*int32)(unsafe.Add(a, _consts[10]))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e5 = *(*int32)(unsafe.Add(a, _consts[11]))
	O = e4
	aB = e5
	bg = e3 * 12
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != 0 {
		goto bY
	}
	if g == 0 {
		cN = Y
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = e9
	aC = Y
	P = e8
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		cN = aC
		goto z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if fa != 0 {
		goto b0
	}
	cM = aC
b1:
	bi = bi - 1
	aC = cM
	P = P + (e7<<1&8 ^ 24)
	goto bZ
bF:
	L = q
	W = J
	ay = k
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= ay-f {
		az = L
		aA = W
		Y = k
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eR) <= uint32(W) {
		az = L
		aA = W
		Y = k
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if eS != 0 {
		goto b3
	}
	cD = ay
b4:
	L = L + 24
	W = W + 1
	ay = cD
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn11489(m, c, L)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cD = ay + 1
	goto b4
bH:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if eW != 0 {
		goto b5
	}
b6:
	cF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if cF == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	e0 = Fn11468(m, y, cF, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
b8:
	m.StepsLeft = b - 1
	Fn11489(m, c, h)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cG = N + 1
	goto bI
b5:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = eX + 1
	goto b6
b7:
	m.StepsLeft = b - 1
	eY = Fn11483(m, y, h)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto b8
bY:
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c == e6 {
		goto b9
	}
	cJ = O
ca:
	cK = 12
	O = cJ
	aB = aB + cK
	bg = bg - cK
	goto bX
b9:
	bh = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if uint32(bh) < uint32(O) {
		goto cb
	}
	cH = O
cc:
	if uint32(bh) < uint32(r) {
		goto cd
	}
	cI = cH
ce:
	cJ = cI
	goto ca
cb:
	cH = bh
	goto cc
cd:
	cI = O
	goto ce
z:
	Q = az
	aD = aA
	Z = cN
	x = O
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ff) <= uint32(aD) {
		goto m
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if fg != 0 {
		goto cg
	}
	cW = Z
	cX = x
ch:
	Q = Q + 24
	aD = aD + 1
	Z = cW
	x = cX
	goto cf
b0:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	if fb != 0 {
		goto ci
	}
cj:
	m.StepsLeft = b - 1
	fd = Fn11483(m, e+-44, P)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cM = aC + 1
	goto b1
ci:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	fc = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fc + 1
	goto cj
cg:
	cO = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	if cO == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	fj = Fn11468(m, e+-44, cO, Q)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
cl:
	if aD == x {
		goto cm
	}
	cV = x
cn:
	cW = Z + 1
	cX = cV
	goto ch
ck:
	m.StepsLeft = b - 1
	fh = Fn11483(m, e+-44, Q)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto cl
cm:
	if Z == x {
		goto A
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if fl == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, _consts[10]))
	fn = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = fn
	bj = fm * 12
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		goto cp
	}
A:
	fq = *(*int32)(unsafe.Add(a, _consts[10]))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fs = *(*int32)(unsafe.Add(a, _consts[11]))
	R = fr
	aF = fs
	bk = fq * 12
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto cr
	}
	cV = R
	goto cn
cp:
	fo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fo != c {
		goto B
	}
	cP = aE + 4
	fp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fp != x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = Z
B:
	cQ = 12
	aE = aE + cQ
	bj = bj - cQ
	goto co
cr:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c == ft {
		goto cs
	}
	cT = R
ct:
	cU = 12
	R = cT
	aF = aF + cU
	bk = bk - cU
	goto cq
cs:
	bl = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if uint32(bl) < uint32(R) {
		goto cu
	}
	cR = R
cv:
	if uint32(bl) < uint32(x+1) {
		goto cw
	}
	cS = cR
cx:
	cT = cS
	goto ct
cu:
	cR = bl
	goto cv
cw:
	cS = R
	goto cx
aC:
	m.StepsLeft = b - 1
	Fn11496(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11494(m, e+-44)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cZ = 0
	m.StepsLeft = b - 1
	Fn12108(m, cZ, 8595319, cZ)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	aK := m.StepsLeft
	a := m.M
	var ba, bb, bc, bd, b, a1, d, e, I, aZ, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, aL, f int32
	var g, aM, h, aN, i, j, k, l, n, o, p, q, r, s, ae, t int32
	var u, aO, v, aP, w, aQ, x, y, z, A, B, C, D, E, F, G int32
	var H, af, aR, a2, ag, ah, aS, ai, aj, aT, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, c, aU, ax, aV, ay, aW, az, aX, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aY, a0, a3, a4, a5, a6, a7 int32
	var a8, a9 int32
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = l1
	a1 = l2
	d = bc
	e = bb
	I = ba
	aZ = bd
	for {
		aK--
		if aK < 0 {
			aK = base.StepsOut(m, aK)
		}
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
		K = 4
		L = *(*int32)(unsafe.Add(a, uint32(b+K)))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
		O = 12
		P = *(*int32)(unsafe.Add(a, uint32(b+O)))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = P
		Q = 16
		R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
		S = 20
		T = *(*int32)(unsafe.Add(a, uint32(b+S)))
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
		U = *(*int32)(unsafe.Add(a, uint32(b+24)))
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b+28)))
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V
		W = *(*int32)(unsafe.Add(a, uint32(b+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = W
		X = *(*int32)(unsafe.Add(a, uint32(b+36)))
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = X
		Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Y
		Z = *(*int32)(unsafe.Add(a, uint32(b+44)))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(b+48)))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aa
		ab = *(*int32)(unsafe.Add(a, uint32(b+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ab
		ac = *(*int32)(unsafe.Add(a, uint32(b+56)))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b+60)))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ad
		aL = 7
		f = base.I32_rotl(J+(aZ+(d&(e^I)^I))-680876936, aL) + d
		g = base.I32_rotl(I+L+(f&(d^e)^e)-389564586, O) + f
		aM = 17
		h = base.I32_rotl(e+N+(g&(f^d)^d)+606105819, aM) + g
		aN = 22
		i = base.I32_rotl(d+P+(h&(f^g)^f)-1044525330, aN) + h
		j = base.I32_rotl(f+R+(i&(g^h)^g)-176418897, aL) + i
		k = base.I32_rotl(g+T+(j&(i^h)^h)+1200080426, O) + j
		l = base.I32_rotl(U+h+(k&(i^j)^i)-1473231341, aM) + k
		n = base.I32_rotl(i+V+(l&(j^k)^j)-45705983, aN) + l
		o = base.I32_rotl(j+W+(n&(k^l)^k)+1770035416, aL) + n
		p = base.I32_rotl(k+X+(o&(n^l)^l)-1958414417, O) + o
		q = base.I32_rotl(Y+l+(p&(n^o)^n)-42063, aM) + p
		r = base.I32_rotl(n+Z+(q&(o^p)^o)-1990404162, aN) + q
		s = base.I32_rotl(o+aa+(r&(p^q)^p)+1804603682, aL) + r
		ae = base.I32_rotl(p+ab+(s&(r^q)^q)-40341101, O) + s
		t = base.I32_rotl(ac+q+(ae&(r^s)^r)-1502002290, aM) + ae
		u = base.I32_rotl(r+ad+(t&(s^ae)^s)+1236535329, aN) + t
		aO = 5
		v = base.I32_rotl(s+L+((u^t)&ae^t)-165796510, aO) + u
		aP = 9
		w = base.I32_rotl(ae+U+((v^u)&t^u)-1069501632, aP) + v
		aQ = 14
		x = base.I32_rotl(Z+t+((w^v)&u^v)+643717713, aQ) + w
		y = base.I32_rotl(u+J+((w^x)&v^w)-373897302, S) + x
		z = base.I32_rotl(v+T+((y^x)&w^x)-701558691, aO) + y
		A = base.I32_rotl(w+Y+((z^y)&x^y)+38016083, aP) + z
		B = base.I32_rotl(ad+x+((A^z)&y^z)-660478335, aQ) + A
		C = base.I32_rotl(y+R+((A^B)&z^A)-405537848, S) + B
		D = base.I32_rotl(z+X+((C^B)&A^B)+568446438, aO) + C
		E = base.I32_rotl(A+ac+((D^C)&B^C)-1019803690, aP) + D
		F = base.I32_rotl(P+B+((E^D)&C^D)-187363961, aQ) + E
		G = base.I32_rotl(C+W+((E^F)&D^E)+1163531501, S) + F
		H = base.I32_rotl(D+ab+((G^F)&E^F)-1444681467, aO) + G
		af = base.I32_rotl(E+N+((H^G)&F^G)-51403784, aP) + H
		aR = base.I32_rotl(V+F+((af^H)&G^H)+1735328473, aQ) + af
		a2 = af ^ aR
		ag = base.I32_rotl(G+aa+(H&a2^af)-1926607734, S) + aR
		ah = base.I32_rotl(H+T+(a2^ag)-378558, K) + ag
		aS = 11
		ai = base.I32_rotl(af+W+(ag^aR^ah)-2022574463, aS) + ah
		aj = base.I32_rotl(Z+aR+(ah^ag^ai)+1839030562, Q) + ai
		aT = 23
		ak = base.I32_rotl(ag+ac+(ah^ai^aj)-35309556, aT) + aj
		al = base.I32_rotl(ah+L+(ak^(ai^aj))-1530992060, K) + ak
		am = base.I32_rotl(ai+R+(ak^aj^al)+1272893353, aS) + al
		an = base.I32_rotl(V+aj+(al^ak^am)-155497632, Q) + am
		ao = base.I32_rotl(ak+Y+(al^am^an)-1094730640, aT) + an
		ap = base.I32_rotl(al+ab+(ao^(am^an))+681279174, K) + ao
		aq = base.I32_rotl(am+J+(ao^an^ap)-358537222, aS) + ap
		ar = base.I32_rotl(P+an+(ap^ao^aq)-722521979, Q) + aq
		as = base.I32_rotl(ao+U+(ap^aq^ar)+76029189, aT) + ar
		at = base.I32_rotl(ap+X+(as^(aq^ar))-640364487, K) + as
		au = base.I32_rotl(aq+aa+(as^ar^at)-421815835, aS) + at
		av = base.I32_rotl(ad+ar+(at^as^au)+530742520, Q) + au
		aw = base.I32_rotl(as+N+(at^au^av)-995338651, aT) + av
		c = -1
		aU = 6
		ax = base.I32_rotl(at+J+(aw|(au^c)^av)-198630844, aU) + aw
		aV = 10
		ay = base.I32_rotl(au+V+(ax|(av^c)^aw)+1126891415, aV) + ax
		aW = 15
		az = base.I32_rotl(ac+av+(ay|(aw^c)^ax)-1416354905, aW) + ay
		aX = 21
		aA = base.I32_rotl(aw+T+(az|(ax^c)^ay)-57434055, aX) + az
		aB = base.I32_rotl(ax+aa+(aA|(ay^c)^az)+1700485571, aU) + aA
		aC = base.I32_rotl(ay+P+(aB|(az^c)^aA)-1894986606, aV) + aB
		aD = base.I32_rotl(Y+az+(aC|(aA^c)^aB)-1051523, aW) + aC
		aE = base.I32_rotl(aA+L+(aD|(aB^c)^aC)-2054922799, aX) + aD
		aF = base.I32_rotl(aB+W+(aE|(aC^c)^aD)+1873313359, aU) + aE
		aG = base.I32_rotl(aC+ad+(aF|(aD^c)^aE)-30611744, aV) + aF
		aH = base.I32_rotl(U+aD+(aG|(aE^c)^aF)-1560198380, aW) + aG
		aI = base.I32_rotl(aE+ab+(aH|(aF^c)^aG)+1309151649, aX) + aH
		aJ = base.I32_rotl(aF+R+(aI|(aG^c)^aH)-145523070, aU) + aI
		aY = base.I32_rotl(aG+Z+(aJ|(aH^c)^aI)-1120210379, aV) + aJ
		a0 = base.I32_rotl(N+aH+(aY|(aI^c)^aJ)+718787259, aW) + aY
		a3 = d + a0 + base.I32_rotl(aI+X+(a0|(aJ^c)^aY)-343485551, aX)
		a4 = a0 + e
		a5 = aY + I
		a6 = aJ + aZ
		a7 = -64
		a8 = b - a7
		a9 = a1 + a7
		if a9 != 0 {
			b = a8
			a1 = a9
			d = a3
			e = a4
			I = a5
			aZ = a6
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	m.StepsLeft = aK
	return a8
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, c, B, aw, ax, ay, g, e, C, D, az, E, F, aA, bX, bY int32
	var bZ, aB, b0, aC, aD, aE, b1, h, b2, u, b3, b4, aF, b5, aG, b6 int32
	var aH, b7, i, b8, v, G, aI, H, b9, I, ca, cb, aJ, cc, aK, aL int32
	var aM, aN, cd, aO, ce, J, j, cf, w, K, aP, L, cg, N, ch, ci int32
	var aQ, cj, aR, aS, aT, aU, ck, aV, cl, O, k, cm, x, P, aW, Q int32
	var cn, R, co, cp, aX, cq, aY, aZ, a0, a1, cr, a2, cs, S, l, T int32
	var a3, U, a4, ct, V, cu, cv, a5, cw, a6, a7, a8, a9, cx, W, cy int32
	var X, ba, cz, Y, cA, cB, cC, Z, bb, cD, cE, aa, n, ab, bc, ac int32
	var bd, cF, ad, cG, cH, be, cI, bf, bg, bh, bi, cJ, f, d, ae, bj int32
	var af, bk, cK, ag, cL, cM, bl, cN, bm, bn, bo, y, cO, cP, ah, o int32
	var ai, bp, aj, bq, cQ, ak, cR, cS, br, cT, bs, bt, bu, bv, cU, al int32
	var bw, am, bx, cV, an, cW, cX, by, cY, bz, bA, bB, bC, cZ, c0, ao int32
	var p, ap, bD, aq, bE, c1, ar, c2, c3, bF, c4, bG, bH, bI, bJ, c5 int32
	var as, bK, at, bL, c6, au, c7, c8, bM, c9, bN, bO, bP, da, q, db int32
	var dc, bQ, dd, r, de, df, bR, dg, s, dh, di, bS, dj, t, dk, dl int32
	var bT, dm, bU, bV, dn, z, av, do, dp, dq, dr, ds int32
	var A, dt, du, dv, dw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bY, b3, ca, ch, co, cu, cA, cG, cL, cR, cW, c2, c7
	bW = m.G0
	c = bW - 32
	m.G0 = c
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	if l4 != 0 {
		goto p
	}
	B = 75574960
q:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw == 0 {
		goto r
	}
s:
	if l4 != 0 {
		goto t
	}
	g = 75574952
u:
	if l4 != 0 {
		goto v
	}
	e = 960
w:
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, uint32(az)+12))
	F = E + D
	if l4 != 0 {
		goto x
	}
	aA = 964
y:
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[12])))
	if uint32(bX) <= uint32(F) {
		goto z
	}
	aC = C
	aD = D
A:
	if E != 0 {
		goto B
	}
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = F
b:
	m.StepsLeft = b - 1
	h = Fn8372(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	b3 = Fn11962(m, c+24, u, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if u != 0 {
		goto D
	}
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aH&64 != 0 {
		goto c
	}
	if aH&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9523(m, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	i = Fn8372(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto G
	}
	I = v
H:
	m.StepsLeft = b - 1
	ca = Fn11962(m, c+16, I, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = I
	aL = cc
	aM = aJ
I:
	if v != 0 {
		goto J
	}
K:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aK
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aO&64 != 0 {
		goto d
	}
	if aO&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn9523(m, i)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
d:
	J = 0
	m.StepsLeft = b - 1
	j = Fn7894(m, l0, l1, J, 11, J, J, 1)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != 0 {
		goto M
	}
	N = w
N:
	m.StepsLeft = b - 1
	ch = Fn11962(m, c+8, N, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = N
	aS = aQ
	aT = cj
O:
	if w != 0 {
		goto P
	}
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aR
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV&64 != 0 {
		goto e
	}
	if aV&128 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn9523(m, j)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
e:
	O = 0
	m.StepsLeft = b - 1
	k = Fn7894(m, l2, l3, O, 11, O, O, 1)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto S
	}
	R = x
T:
	m.StepsLeft = b - 1
	co = Fn11962(m, c, R, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = aX
	aZ = R
	a0 = cq
U:
	if x != 0 {
		goto V
	}
W:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = aZ
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&64 != 0 {
		goto f
	}
	if a2&128 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if l == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if T != 0 {
		goto Y
	}
	V = l
Z:
	m.StepsLeft = b - 1
	cu = Fn11962(m, g, V, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = a5
	a7 = V
	a8 = cw
aa:
	if l != 0 {
		goto ab
	}
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = a7
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if W == 0 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = cy + 1
	if l4 != 0 {
		goto ae
	}
	ba = 964
af:
	cz = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[12])))
	if uint32(X) < uint32(cz) {
		Z = X
		bb = W
		goto ag
	}
	Y = X
ah:
	m.StepsLeft = b - 1
	cA = Fn11962(m, g, Y, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	Z = Y
	bb = cC
ag:
	cD = 61
	*(*uint8)(unsafe.Add(a, uint32(Z+bb+15))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if n == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if ab != 0 {
		goto ai
	}
	ad = n
aj:
	m.StepsLeft = b - 1
	cG = Fn11962(m, g, ad, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	cI = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = be
	bg = ad
	bh = cI
ak:
	if n != 0 {
		goto al
	}
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bg
h:
	if l4 != 0 {
		goto an
	}
	f = 75574944
ao:
	if l4 != 0 {
		goto ap
	}
	d = 952
aq:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if ae == 0 {
		goto ar
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = bj + 27
	if l4 != 0 {
		goto as
	}
	bk = 956
at:
	cK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12])))
	if uint32(af) < uint32(cK) {
		bm = af
		bn = bj
		bo = ae
		goto au
	}
	ag = af
av:
	m.StepsLeft = b - 1
	cL = Fn11962(m, f, ag, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	cN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ag
	bn = cN
	bo = bl
au:
	y = bn + bo
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(y)+39)) = cO
	dt = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dv
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bm
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if o == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if ai != 0 {
		goto aw
	}
	ak = o
ax:
	m.StepsLeft = b - 1
	cR = Fn11962(m, f, ak, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	cT = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = ak
	bt = br
	bu = cT
ay:
	if o != 0 {
		goto az
	}
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = bs
i:
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if al == 0 {
		goto aB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bw + 9
	if l4 != 0 {
		goto aC
	}
	bx = 956
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	if uint32(am) < uint32(cV) {
		bz = am
		bA = bw
		bB = al
		goto aE
	}
	an = am
aF:
	m.StepsLeft = b - 1
	cW = Fn11962(m, f, an, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	cY = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = an
	bA = cY
	bB = by
aE:
	bC = bA + bB
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(bC)+24)) = uint8(cZ)
	dw = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = dw
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = bz
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if p == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if ap != 0 {
		goto aG
	}
	ar = p
aH:
	m.StepsLeft = b - 1
	c2 = Fn11962(m, f, ar, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ar
	bH = bF
	bI = c4
aI:
	if p != 0 {
		goto aJ
	}
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bG
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if as == 0 {
		goto aL
	}
	bK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = bK + 4
	if l4 != 0 {
		goto aM
	}
	bL = 956
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[12])))
	if uint32(at) < uint32(c6) {
		bN = at
		bO = bK
		bP = as
		goto aO
	}
	au = at
aP:
	m.StepsLeft = b - 1
	c7 = Fn11962(m, f, au, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = au
	bO = c9
	bP = bM
aO:
	*(*int32)(unsafe.Add(a, uint32(bO+bP)+16)) = 1043275810
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = bN
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto aW
	}
aX:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU
	if aw == bU {
		goto aY
	}
aZ:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	B = 75574824
	goto q
r:
	if l4 != 0 {
		goto a0
	}
	ax = 75574904
a1:
	base.MemoryFill(m, ax, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	if l4 != 0 {
		goto a2
	}
	ay = 75574972
a3:
	*(*int32)(unsafe.Add(a, uint32(ay))) = l4
	goto s
a0:
	ax = 75574768
	goto a1
a2:
	ay = 75574836
	goto a3
t:
	g = 75574816
	goto u
v:
	e = 824
	goto w
x:
	aA = 828
	goto y
z:
	m.StepsLeft = b - 1
	bY = Fn11962(m, g, F, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ == 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
		b0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
		aC = aB
		aD = b0
		goto A
	}
a:
	m.StepsLeft = b
	return
B:
	aE = 16
	base.MemoryCopy(m, aC+aD+aE, az+aE, E)
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = 16
	base.MemoryCopy(m, aF+b5+aG, h+aG, u)
	goto E
F:
	m.StepsLeft = b - 1
	Fn26296(m, h)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	aI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = aI + v
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(H) < uint32(b9) {
		aK = H
		aL = aI
		aM = G
		goto I
	}
	I = H
	goto H
J:
	aN = 16
	base.MemoryCopy(m, aL+aM+aN, i+aN, v)
	goto K
L:
	m.StepsLeft = b - 1
	Fn26296(m, i)
	a = m.M
	b = m.StepsLeft
	goto d
M:
	aP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aP + w
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(L) < uint32(cg) {
		aR = L
		aS = K
		aT = aP
		goto O
	}
	N = L
	goto N
P:
	aU = 16
	base.MemoryCopy(m, aS+aT+aU, j+aU, w)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn26296(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
S:
	aW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aW + x
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(Q) < uint32(cn) {
		aY = P
		aZ = Q
		a0 = aW
		goto U
	}
	R = Q
	goto T
V:
	a1 = 16
	base.MemoryCopy(m, aY+a0+a1, k+a1, x)
	goto W
X:
	m.StepsLeft = b - 1
	Fn26296(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = a3 + l
	if l4 != 0 {
		goto a4
	}
	a4 = 964
a5:
	ct = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	if uint32(U) < uint32(ct) {
		a6 = T
		a7 = U
		a8 = a3
		goto aa
	}
	V = U
	goto Z
a4:
	a4 = 828
	goto a5
ab:
	a9 = 16
	base.MemoryCopy(m, a6+a8+a9, S+a9, l)
	goto ac
ad:
	Y = 1
	goto ah
ae:
	ba = 828
	goto af
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = bc + n
	if l4 != 0 {
		goto a6
	}
	bd = 964
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[12])))
	if uint32(ac) < uint32(cF) {
		bf = ab
		bg = ac
		bh = bc
		goto ak
	}
	ad = ac
	goto aj
a6:
	bd = 828
	goto a7
al:
	bi = 16
	base.MemoryCopy(m, bf+bh+bi, aa+bi, n)
	goto am
an:
	f = 75574808
	goto ao
ap:
	d = 816
	goto aq
ar:
	ag = 27
	goto av
as:
	bk = 820
	goto at
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = bp + o
	if l4 != 0 {
		goto a8
	}
	bq = 956
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	if uint32(aj) < uint32(cQ) {
		bs = aj
		bt = ai
		bu = bp
		goto ay
	}
	ak = aj
	goto ax
a8:
	bq = 820
	goto a9
az:
	bv = 16
	base.MemoryCopy(m, bt+bu+bv, ah+bv, o)
	goto aA
aB:
	an = 9
	goto aF
aC:
	bx = 820
	goto aD
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bD + p
	if l4 != 0 {
		goto ba
	}
	bE = 956
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	if uint32(aq) < uint32(c1) {
		bG = aq
		bH = ap
		bI = bD
		goto aI
	}
	ar = aq
	goto aH
ba:
	bE = 820
	goto bb
aJ:
	bJ = 16
	base.MemoryCopy(m, bH+bI+bJ, ao+bJ, p)
	goto aK
aL:
	au = 4
	goto aP
aM:
	bL = 820
	goto aN
aQ:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if db&64 != 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = dc - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9523(m, q)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto aR
aS:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if de&64 != 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	bR = df - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9523(m, r)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto aT
aU:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh&64 != 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = di - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9523(m, s)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto aV
aW:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dk&64 != 0 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = dl - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9523(m, t)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto aX
aY:
	if l4 != 0 {
		goto bc
	}
	bV = 6014
bd:
	dn = m.G0
	z = dn - 16
	m.G0 = z
	m.StepsLeft = b - 1
	av = Fn9178(m, 8550795, 12, 6548, 0, 112)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = av
	m.StepsLeft = b - 1
	Fn9184(m, av, bV, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dq = Fn9179(m, av)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto be
	}
o:
	m.G0 = z + 16
	goto aZ
bc:
	bV = 6013
	goto bd
be:
	m.StepsLeft = b - 1
	Fn9163(m, z+12)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn10107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, b0, d, c, t, k, j, u, w, l, b1, n, z, A, b2, b3 int32
	var b4, b5, Z, aJ, b6, aK, b7, o, b8, H, aL, b9, I, aa, ca, ab int32
	var ac, cb, ad, ae, af, aM, aN, aO, ag, aP, ah, aQ, cc, J, cd, ai int32
	var aj, ce, cf, cg, ch, ci, cj, ck, cl, cm, x, ak, al, aR, cn, co int32
	var v, p, q, r, cp, aS, aT, e, h, f, aU, aV, aW, am, K, cq int32
	var an, cr, cs, aX, ct, cu, B, y, cv, ao, cw, cx, aY, cy, cz, C int32
	var ap, cA, aZ, a0, cB, cC, a1, cD, aq, cE, cF, cG, ar, L, D, as int32
	var N, O, P, E, cH, cI, cJ, cK, cL, cM, cN, a2, a3, cO, a4, a5 int32
	var a6, a7, cP, a8, cQ, cR, a9, Q, cS, cT, cU, ba, bb, cV, bc, cW int32
	var cX, bd, R, S, cY, cZ, be, bf, c0, c1, c2, bg, bh, c3, bi, bj int32
	var at, c4, bk, au, T, av, c5, U, bl, c6, c7, bm, bn, bo, aw, bp int32
	var c8, bq, br, bs, bt, c9, bu, da, db, bv, dc, dd, bw, de, df, dg int32
	var bx, dh, di, by, dj, V, dk, ax, dl, dm, ay, dn, az, bz, do, bA int32
	var dp, F, bB, bC, dq, dr, bD, ds, dt, du, G, dv, dw, dx, dy, dz int32
	var dA, dB, bE, bF, dC, bG, dD, dE, dF, aA, dG, W, X, dH, dI, bH int32
	var bI, dJ, dK, dL, bJ, bK, dM, bL, bM, bN, dN, bO, dO, dP, bP, bQ int32
	var bR, dQ, bS, dR, dS, dT, g, i, Y, dU, dV, dW, dX, dY, dZ, bT int32
	var bU, bV, aB, aC, aD, aE, aF, aG, aH, aI, bW, bX, bY, bZ int32
	_, _, _, _, _, _ = cF, cS, dc, de, dq, dD
	s = 0
	b0 = m.G0
	d = b0 - 32
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	c = l1
	t = s
	k = s
	j = s
	u = s
	w = s
	l = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(b1) {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(t)
q:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
r:
	t = bW
	k = bX
	j = bY
	u = 0
	w = z
	l = bZ
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	c = aB
	t = aE
	k = aF
	j = aG
	u = aH
	w = z
	l = aI
	goto i
b:
	m.StepsLeft = b - 1
	Y = Fn9966(m, 0, i, d, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if g != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = h
	bV = h<<4 + 32
D:
	aB = c
	aC = Y
	aD = bV
	aE = 0
	aF = aU
	aG = aV
	aH = u
	aI = aW
	goto j
k:
	g = f
	i = 65
	goto b
c:
	g = f
	i = 117
	goto b
s:
	g = f
	i = 106
	goto b
l:
	g = f
	i = 66
	goto b
E:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8665916, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = f
	i = 116
	goto b
F:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(bj-512) < 4)|base.B2i32(bj == 256) != 0 {
		goto n
	}
	switch aT - 518 {
	case 0:
		goto G
	case 1:
		goto n
	default:
	}
o:
	m.StepsLeft = b - 1
	Fn10004(m, d, e)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aA = base.B2i32(c != 0) & base.B2i32(h != -1)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dG - 4 {
	case 0:
		goto H
	default:
	case 4:
		goto I
	}
	if aA == 0 {
		goto m
	}
	bQ = h - 1
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bR) <= uint32(bQ) {
		goto J
	}
	bS = bQ
K:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+bS*20)+11)))
	if dS&2 == 0 {
		goto k
	}
	goto m
e:
	m.StepsLeft = b - 1
	cS = Fn10019(m, d, e, Q, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cU&3 != 0 {
		goto L
	}
	if base.B2i32(c == 0)|base.B2i32(h == -1) != 0 {
		g = f
		i = 50
		goto b
	}
	R = h - 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = base.B2i32(uint32(R) < uint32(S))
	if cY == 0 {
		goto M
	}
	be = R
N:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+be*20)+11)))
	if c0&2 != 0 {
		goto s
	}
	if uint32(R) < uint32(S) {
		goto O
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if c1&64 == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = c2
	bh = S
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(bh*20+bg)+8))
	if c3&67108864 != 0 {
		goto Q
	}
	bi = 117
R:
	g = f
	i = bi
	goto b
S:
	a6 = h - 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a7) <= uint32(a6) {
		goto T
	}
	a8 = a6
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+a8*20)+8))
	if cR&100663296 != 0 {
		goto V
	}
	a9 = 0
W:
	Q = a9
	goto e
p:
	m.StepsLeft = b - 1
	E = Fn9967(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 213
	*(*uint8)(unsafe.Add(a, uint32(E)+24)) = uint8(cI)
	if as == 0 {
		goto X
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cO == 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = L
	a4 = L<<4 + 32
Z:
	a5 = 0
	aB = c
	aC = E
	aD = a4
	aE = a5
	aF = N
	aG = O
	aH = a5
	aI = P
	goto j
aa:
	if u != 0 {
		goto E
	}
	ap = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if cA == ap {
		goto ab
	}
	aZ = H + 2
	a0 = 1
	if p == 0 {
		goto ac
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if cB != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	a1 = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l5))) = a1
	aq = a1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	cE = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	m.StepsLeft = b - 1
	cF = Fn11465(m, aq, p, d)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ar = aZ
	L = v
	D = p
	as = 0
	N = a0
	O = q
	P = r
	goto p
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(am-768) < 3)|base.B2i32(am == 516)|base.B2i32(am == 550) == 0 {
		goto af
	}
ag:
	y = 0
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cv != 256 {
		C = y
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if cw != 64 {
		C = y
		goto f
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if cx != 6 {
		C = y
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cy != 7 {
		C = y
		goto f
	}
	m.StepsLeft = b - 1
	cz = Fn26270(m, aY+16, 8867170, 7)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(cz == 0)
f:
	if C != 0 {
		Q = y
		goto e
	}
	if c != 0 {
		goto S
	}
	Q = 4
	goto e
d:
	if t != 0 {
		goto ah
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aS == 4 {
		goto aa
	}
	aT = aS
	e = H
	h = v
	f = p
	aU = 1
	aV = q
	aW = r
	goto t
u:
	if l|base.B2i32(x != j+1) == 0 {
		goto ai
	}
	al = 1
	if x != -1 {
		v = x
		p = o
		q = j
		r = al
		goto d
	}
	aR = -1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cn&64 == 0 {
		v = aR
		p = o
		q = j
		r = al
		goto d
	}
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(co)
	v = aR
	p = o
	q = j
	r = al
	goto d
v:
	x = I
	goto u
aj:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8749307, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8446494, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8665733, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8665916, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8476949, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12+w<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	z = w + 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if A != 549 {
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	o = Fn9939(m, b7+8)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = 0
	if u|base.B2i32(c == aL) == aL {
		goto ap
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	v = -1
	p = o
	q = j
	r = aQ
	goto d
aq:
	if u != 0 {
		goto al
	}
	if A == 4 {
		goto ar
	}
	J = 0
as:
	if base.B2i32(J == 0)&(k&1) != 0 {
		goto ak
	}
	if t != 0 {
		goto at
	}
	ai = j + (J ^ 1)
	if A != 4 {
		goto au
	}
	aj = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if ce == aj {
		bW = aj
		bX = k
		bY = ai
		bZ = l
		goto r
	}
	ar = n + 2
	L = z
	D = 0
	as = aj
	N = k
	O = ai
	P = l
	goto p
ao:
	if A != 258 {
		goto aq
	}
	if k&1 != 0 {
		goto an
	}
	if l3 != 0 {
		goto am
	}
	if c != 0 {
		goto av
	}
aw:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(b3)
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn10004(m, d, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = b - 1
	aJ = Fn9966(m, Z, 165, d, Z)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = j
	aK = 1
	aB = 0
	aC = aJ
	aD = j<<4 + 32
	aE = t
	aF = Z
	aG = j
	aH = aK
	aI = aK
	goto j
av:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if b2&64 == 0 {
		goto ax
	}
	goto aw
a:
	m.StepsLeft = b
	return 0
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = 1
	aa = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b9) <= uint32(I-1) {
		x = -1
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(ca+aa)))
	if ab == o {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac == cb {
		goto az
	}
aA:
	I = I + 1
	aa = aa + 20
	goto ay
az:
	ad = 0
	if ac == ad {
		ah = ad
		goto w
	}
	ae = ab + 16
	af = o + 16
	aM = ac
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aN == aO {
		goto aC
	}
	ah = aN - aO
w:
	if ah == 0 {
		goto v
	}
	goto aA
aC:
	ag = 1
	aP = aM - ag
	if aP != 0 {
		ae = ae + ag
		af = af + ag
		aM = aP
		goto aB
	}
	ah = ad
	goto w
ar:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	J = base.B2i32(cc == 1)
	goto as
at:
	if J != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8432999, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aT = A
	e = n
	h = z
	f = 0
	aU = k
	aV = ai
	aW = l
	goto t
B:
	if l == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	cf = Fn9967(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 199
	*(*uint8)(unsafe.Add(a, uint32(cf)+24)) = uint8(ch)
	goto q
ai:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	v = x
	p = ak
	q = x
	r = ak
	goto d
ah:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8432999, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	K = 0
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cq != 256 {
		B = K
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if cr != 64 {
		B = K
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if cs != 6 {
		B = K
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if ct != 7 {
		B = K
		goto g
	}
	m.StepsLeft = b - 1
	cu = Fn26270(m, aX+16, 8867170, 7)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(cu == 0)
g:
	if B == 0 {
		goto F
	}
	goto ag
ab:
	t = ap
	k = 1
	j = q
	u = 0
	w = z
	l = r
	goto i
ac:
	ar = aZ
	L = v
	D = 0
	as = ap
	N = a0
	O = q
	P = r
	goto p
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(l5)))
	aq = cC
	goto ae
X:
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+26)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if cK&64 == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	cM = Fn10001(m, d+28)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cM
	a2 = *(*int32)(unsafe.Add(a, _consts[20]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = a3 + 8
	a4 = a3
	goto Z
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cL + 1
	goto aE
Y:
	bW = 0
	bX = N
	bY = O
	bZ = P
	goto r
T:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cP&64 == 0 {
		Q = y
		goto e
	}
	a8 = a7
	goto U
V:
	a9 = 4
	goto W
L:
	if c == 0 {
		goto m
	}
	ba = h - 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bb) <= uint32(ba) {
		goto aF
	}
	bc = ba
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+bc*20)+8))
	if cX&33554432 != 0 {
		goto aH
	}
	bd = 65
aI:
	g = f
	i = bd
	goto b
aF:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cV&64 == 0 {
		goto k
	}
	bc = bb
	goto aG
aH:
	bd = 116
	goto aI
M:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cZ&64 == 0 {
		goto c
	}
	be = S
	goto N
O:
	bg = bf
	bh = R
	goto P
Q:
	bi = 65
	goto R
n:
	aw = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	switch bp - 512 {
	case 0, 1, 3:
		goto x
	case 2:
		goto y
	default:
	}
	switch bp - 768 {
	case 0, 2:
		goto x
	case 1:
		goto y
	default:
	}
	bq = 0
aK:
	if bq != 0 {
		goto o
	}
	br = 0
	if base.B2i32(c == br)|base.B2i32(h == -1) == br {
		goto aL
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dh == 256 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	G = Fn9967(m)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = 100
	*(*uint8)(unsafe.Add(a, uint32(G)+24)) = uint8(dw)
	if f != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	bG = 0
aP:
	m.StepsLeft = b - 1
	dD = Fn10019(m, d, e, 4, 1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	g = bG
	i = 185
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if c4 != 129 {
		goto o
	}
	bk = 0
	au = at + 12
	T = bk
	av = bk
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(av) < uint32(c5) {
		goto aR
	}
	if T == 0 {
		goto o
	}
	goto n
aR:
	U = *(*int32)(unsafe.Add(a, uint32(au)))
	if U != 0 {
		goto aS
	}
	bo = T
aT:
	au = au + 4
	T = bo
	av = av + 1
	goto aQ
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if c6 != 129 {
		goto aU
	}
	m.StepsLeft = b - 1
	bm = Fn10035(m, bl)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(bm)
	bn = bm
aV:
	bo = base.B2i32((bn|T)&65535 != 0)
	goto aT
aU:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	bn = c7
	goto aV
aW:
	bq = 1
	goto aK
y:
	goto aW
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aw = c8
	goto aJ
aL:
	bs = h - 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bt) <= uint32(bs) {
		goto aX
	}
	bu = bs
aY:
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+bu*20)+11)))
	if db&6 == 0 {
		goto z
	}
	bv = 1
	m.StepsLeft = b - 1
	dc = Fn10019(m, d, e, bv, bv)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = f
	i = 67
	goto b
z:
	bw = 0
	m.StepsLeft = b - 1
	de = Fn10019(m, d, e, bw, bw)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dg == 2 {
		goto aZ
	}
	bx = 117
a0:
	g = f
	i = bx
	goto b
aX:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if c9&64 == 0 {
		goto z
	}
	bu = bt
	goto aY
aZ:
	bx = 65
	goto a0
aM:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if di&65534 == 64 {
		goto a1
	}
	by = 4
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	*(*int32)(unsafe.Add(a, _consts[21])) = dj
	V = 0
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dk != 256 {
		F = V
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if dl != 64 {
		F = V
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if dm != 6 {
		F = V
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dn = *(*int32)(unsafe.Add(a, _consts[22]))
	az = *(*int32)(unsafe.Add(a, uint32(dn)+88))
	if ay == az {
		goto a3
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bz != do {
		F = V
		goto h
	}
	bA = 16
	m.StepsLeft = b - 1
	dp = Fn26270(m, ay+bA, az+bA, bz)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(dp == 0)
h:
	bB = F
a4:
	if bB != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	dt = Fn10006(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto l
	}
	goto aN
a1:
	by = 20
	goto a2
a3:
	bB = 1
	goto a4
a5:
	bC = 0
	m.StepsLeft = b - 1
	dq = Fn9966(m, d, 184, bC, bC)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	ds = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ds | 131072
	goto l
aO:
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+26)) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dy&64 == 0 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	dA = Fn10001(m, d+28)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dA
	bE = *(*int32)(unsafe.Add(a, _consts[20]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	*(*int32)(unsafe.Add(a, uint32(bE)+56)) = bF + 8
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bF
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = dC
	goto aP
a6:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
	goto a7
I:
	if aA == 0 {
		goto l
	}
	bM = h - 1
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bN) <= uint32(bM) {
		goto a8
	}
	bO = bM
a9:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+bO*20)+8))
	if dP&100663296 != 0 {
		goto ba
	}
	bP = 117
bb:
	g = f
	i = bP
	goto b
H:
	if aA == 0 {
		g = f
		i = 50
		goto b
	}
	W = h - 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dH = base.B2i32(uint32(W) < uint32(X))
	if dH == 0 {
		goto bc
	}
	bH = W
bd:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+bH*20)+11)))
	if dJ&2 != 0 {
		goto s
	}
	if uint32(W) < uint32(X) {
		goto be
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dK&64 == 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = dL
	bK = X
bf:
	dM = *(*int32)(unsafe.Add(a, uint32(bK*20+bJ)+8))
	if dM&67108864 != 0 {
		goto bg
	}
	bL = 117
bh:
	g = f
	i = bL
	goto b
bc:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dI&64 == 0 {
		goto c
	}
	bH = X
	goto bd
be:
	bJ = bI
	bK = W
	goto bf
bg:
	bL = 65
	goto bh
a8:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dN&64 == 0 {
		goto c
	}
	bO = bN
	goto a9
ba:
	bP = 67
	goto bb
J:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dQ&64 == 0 {
		goto k
	}
	bS = bR
	goto K
C:
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+26)) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dW&64 == 0 {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	dY = Fn10001(m, d+28)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dY
	bT = *(*int32)(unsafe.Add(a, _consts[20]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	*(*int32)(unsafe.Add(a, uint32(bT)+56)) = bU + 8
	bV = bU
	goto D
bi:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dX + 1
	goto bj
}
func Fn10659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aM, aN, aO, p, A, aP, g, aQ, J, aR, K, aS, L, aT, N int32
	var O, aU, n, aV, P, aW, aX, aY, Q, q, aZ, R, a0, a1, a2, S int32
	var r, a3, a4, T, U, a5, a6, a7, s, B, a8, h, a9, V, ba, W int32
	var bb, X, bc, Y, Z, bd, be, bf, bg, bh, C, bi, aa, bj, bk, bl int32
	var t, ab, bm, i, bn, ac, bo, ad, bp, ae, bq, af, ag, br, ah, o int32
	var bs, ai, bt, bu, bv, aj, u, bw, ak, bx, by, bz, al, bA, d, D int32
	var bB, bC, bD, am, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var v, bQ, bR, an, ao, ap, bS, bT, bU, E, aq, bV, bW, bX, bY, bZ int32
	var j, b0, e, F, b1, b2, b3, ar, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, w, ck, cl, as, at, cm, cn, co int32
	var x, G, cp, k, cq, au, cr, av, cs, aw, ct, ax, ay, cu, cv, cw int32
	var H, cx, az, cy, cz, cA, y, aA, cB, l, cC, aB, cD, aC, cE, aD int32
	var cF, aE, aF, cG, aG, cH, cI, aH, z, cJ, aI, cK, cL, cM, cN, cO int32
	var cP, cQ, I, f, aJ, aK, cR, cS, cT, cU, aL int32
	_, _, _, _, _, _, _, _, _, _ = bA, bF, bH, bL, bN, b0, b5, b7, cb, cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c&136249344 == 0 {
		goto s
	}
	if c&196608 == 0 {
		goto t
	}
	if c&131072 == 0 {
		goto u
	}
	if c&65536 == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+60))
	if 0 < cP {
		goto w
	}
	if c&1073741824 == 0 {
		goto d
	}
x:
	I = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if f == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ == 0 {
		I = f
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aK&1048576 == 0 {
		I = f
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cR != cN {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aJ)+60))
	if 0 < cS {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aK | 1073741824
d:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[23])) = cU
m:
	m.StepsLeft = b
	return 1
n:
	m.StepsLeft = b
	return aL + 28 | 1
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[23])) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+60))
	p = l0 + 48
	A = aO
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto A
	}
	if c&2097152 != 0 {
		goto B
	}
	if c&4194304 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Q - 48
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Q-44)))
	if a1&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[24])) = l0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a3 != 0 {
		goto D
	}
	aL = r
	goto n
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if aP == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 26 {
		goto F
	}
	N = g
	O = K
G:
	if O&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11377(m, N)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	p = p + 16
	A = A - 1
	goto z
E:
	m.StepsLeft = b - 1
	Fn12032(m, g)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
F:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if aS&2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = L
	O = aT
	goto G
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	P = aV - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aX&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, n)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn11805(m, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn11805(m, q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
D:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if a4 != 149 {
		goto I
	}
	U = r
J:
	m.StepsLeft = b
	return U | 1
I:
	*(*int32)(unsafe.Add(a, _consts[26])) = r
	T = 75658472
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = T
	goto J
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[23])) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	s = l0 + 48
	B = a7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto L
	}
	if c&1048576 != 0 {
		goto M
	}
N:
	if c&134217728 != 0 {
		goto O
	}
P:
	if c&524288 != 0 {
		goto Q
	}
R:
	if c&2097152 != 0 {
		goto S
	}
	if c&4194304 == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = aj - 48
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = bw - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak == 0 {
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(aj-44)))
	if by&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11377(m, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c&262144 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = l0
j:
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	bQ = *(*int32)(unsafe.Add(a, _consts[25]))
	if bQ != 0 {
		goto V
	}
	aL = v
	goto n
L:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+9))))
	if a8 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	V = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V == 0 {
		goto W
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W == 26 {
		goto X
	}
	Y = h
	Z = W
Y:
	if Z&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11377(m, Y)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
f:
	s = s + 16
	B = B - 1
	goto K
W:
	m.StepsLeft = b - 1
	Fn12032(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
X:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if bb&2 == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	Z = bc
	goto Y
M:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn10278(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto N
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn10287(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto P
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+60))
	aa = 4
	bj = *(*int32)(unsafe.Add(a, uint32(C)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = l0 + bi<<(uint(aa)%32) + bj<<(uint(aa)%32) + 48
	ab = bk - bl
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t+9))))
	if bm == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = bn - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac == 0 {
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad == 26 {
		goto ab
	}
	af = i
	ag = ad
ac:
	if ag&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11377(m, af)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	ah = ab + 1
	if ah != 0 {
		t = t + 16
		ab = ah
		goto Z
	}
	goto R
aa:
	m.StepsLeft = b - 1
	Fn12032(m, i)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto g
ab:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bp&2 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	ag = bq
	goto ac
S:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = bs - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai == 0 {
		goto ad
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bu&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11377(m, o)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	Fn11805(m, o)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
T:
	m.StepsLeft = b - 1
	Fn11805(m, u)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
U:
	bA = 75658096
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[24])) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, _consts[28])) = bC
	*(*int32)(unsafe.Add(a, _consts[27])) = D
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = bD - d
	if am == 16384 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
	if 31 < uint32(bJ) {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, _consts[30]))
	if am == bK {
		bL = 75659204
		bM = *(*int32)(unsafe.Add(a, _consts[31]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
		*(*int32)(unsafe.Add(a, _consts[31])) = d
		bN = 75659208
		bO = *(*int32)(unsafe.Add(a, _consts[29]))
		*(*int32)(unsafe.Add(a, _consts[29])) = bO + 1
		goto j
	}
o:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
ae:
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
	if 31 < uint32(bE) {
		goto o
	}
	bF = 75659212
	bG = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	bH = 75659216
	bI = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bI + 1
	goto j
V:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if bR != 149 {
		goto af
	}
	ao = v
ag:
	m.StepsLeft = b
	return ao | 1
af:
	*(*int32)(unsafe.Add(a, _consts[26])) = v
	an = 75658472
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	ao = an
	goto ag
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	if 0 < bS {
		goto ah
	}
	E = c
	aq = ap
ai:
	m.StepsLeft = b - 1
	Fn11835(m, aq)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11830(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn9569(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[23])) = j
	if E&262144 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = l0
k:
	if E&1073741824 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+60))
	if 0 < ch {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cj | 1073741824
p:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ck = *(*int32)(unsafe.Add(a, _consts[25]))
	if ck != 0 {
		goto al
	}
	m.StepsLeft = b
	return w + 28 | 1
ah:
	m.StepsLeft = b - 1
	Fn10224(m, l0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = c | 1073741824
	aq = bU
	goto ai
aj:
	b0 = 75658096
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, _consts[24])) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, _consts[28])) = b2
	*(*int32)(unsafe.Add(a, _consts[27])) = F
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = b3 - e
	if ar == 16384 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if 31 < uint32(b9) {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[30]))
	if ar == ca {
		cb = 75659204
		cc = *(*int32)(unsafe.Add(a, _consts[31]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
		*(*int32)(unsafe.Add(a, _consts[31])) = e
		cd = 75659208
		ce = *(*int32)(unsafe.Add(a, _consts[29]))
		*(*int32)(unsafe.Add(a, _consts[29])) = ce + 1
		goto k
	}
q:
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto k
am:
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if 31 < uint32(b4) {
		goto q
	}
	b5 = 75659212
	b6 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b6
	*(*int32)(unsafe.Add(a, _consts[33])) = e
	b7 = 75659216
	b8 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = b8 + 1
	goto k
ak:
	m.StepsLeft = b - 1
	Fn10223(m, j)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto p
al:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if cl != 149 {
		goto an
	}
	at = w
ao:
	m.StepsLeft = b
	return at | 1
an:
	*(*int32)(unsafe.Add(a, _consts[26])) = w
	as = 75658472
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	at = as
	goto ao
v:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[23])) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+60))
	x = l0 + 48
	G = co
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto aq
	}
	if c&135790592 == 0 {
		goto r
	}
	if c&1048576 != 0 {
		goto ar
	}
as:
	if c&524288 != 0 {
		goto at
	}
au:
	if c&134217728 == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn10287(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
r:
	if c&4194304 == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = aH - 48
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aI = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI == 0 {
		goto av
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aH-44)))
	if cL&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11377(m, z)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
aq:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	if cp == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	au = cq - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au == 0 {
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av == 26 {
		goto ax
	}
	ax = k
	ay = av
ay:
	if ay&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11377(m, ax)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
h:
	x = x + 16
	G = G - 1
	goto ap
aw:
	m.StepsLeft = b - 1
	Fn12032(m, k)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
ax:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cs&2 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = aw
	ay = ct
	goto ay
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn10278(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto as
at:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+60))
	az = 4
	cy = *(*int32)(unsafe.Add(a, uint32(H)+44))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = l0 + cx<<(uint(az)%32) + cy<<(uint(az)%32) + 48
	aA = cz - cA
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(y+9))))
	if cB == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = cC - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB == 0 {
		goto aA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aC == 26 {
		goto aB
	}
	aE = l
	aF = aC
aC:
	if aF&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11377(m, aE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
i:
	aG = aA + 1
	if aG != 0 {
		y = y + 16
		aA = aG
		goto az
	}
	goto au
aA:
	m.StepsLeft = b - 1
	Fn12032(m, l)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto i
aB:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if cE&2 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = aD
	aF = cF
	goto aC
av:
	m.StepsLeft = b - 1
	Fn11805(m, z)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
w:
	m.StepsLeft = b - 1
	Fn10224(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn10223(m, f)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bs, c, z, K, ap, bt, bu, g, aq, bv, ar, as, bw, q, at int32
	var au, bx, av, L, by, bz, bA, bB, aw, A, bC, bD, bE, N, bF, ax int32
	var bG, ay, bH, bI, bJ, bK, O, bL, az, bM, aA, bN, bO, aB, i, r int32
	var s, P, bP, bQ, Q, aC, bR, aD, n, R, bS, aE, bT, bU, aF, bV int32
	var aG, bW, bX, S, d, T, aH, U, bY, bZ, t, aI, b0, aJ, b1, b2 int32
	var b3, V, b4, aK, b5, aL, b6, b7, aM, b8, b9, ca, W, cb, aN, cc int32
	var aO, cd, ce, j, aP, B, cf, o, C, cg, aQ, ch, aR, X, aS, ci int32
	var cj, aT, ck, cl, cm, aU, cn, u, co, cp, aV, cq, cr, k, Y, cs int32
	var aW, ct, aX, cu, aY, cv, Z, aa, cw, e, D, v, cx, aZ, a0, cy int32
	var cz, cA, cB, a1, a2, cC, a3, ab, cD, cE, cF, cG, a4, E, cH, cI int32
	var cJ, ac, cK, a5, cL, a6, cM, cN, cO, cP, ad, cQ, a7, cR, a8, cS int32
	var cT, cU, w, a9, F, ae, G, cV, ba, cW, cX, bb, cY, bc, af, cZ int32
	var c0, c1, H, f, x, ag, h, bd, ah, I, c2, c3, p, ai, be, c4 int32
	var bf, bg, c5, c6, bh, c7, c8, c9, bi, da, y, db, dc, dd, de, l int32
	var aj, df, bj, dg, bk, dh, bl, di, bm, ak, al, am, dj, dk, an, dl int32
	var bn, dm, bo, dn, do, dp, dq, ao, dr, bp, ds, bq, dt, du, dv, dw int32
	var br int32
	var dx, dy int64
	J = 0
	bs = m.G0
	c = bs - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K&6 != 0 {
		goto z
	}
	if K != 8 {
		goto A
	}
	ap = l0 + z
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bt != 0 {
		g = ap
		goto g
	}
	m.StepsLeft = b - 1
	Fn10722(m, z, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = 75657784
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 7 {
		aB = g
		goto p
	}
	if aq != 10 {
		q = g
		goto q
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bv&12 == 0 {
		q = g
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = ar + 8
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if bw == 7 {
		aB = as
		goto p
	}
	q = as
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if at == 10 {
		goto B
	}
	av = q
	L = at
C:
	switch L {
	case 0:
		aw = 8631063
		goto r
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	bB = Fn9606(m, L)
	a = m.M
	b = m.StepsLeft
	A = bB
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	m.StepsLeft = b - 1
	Fn12110(m, 8608976, c+16)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bD&6 == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bF == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bG - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn12032(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bJ&6 == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bL == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bM - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn12032(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
b:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = dw
G:
	m.G0 = c + 48
	m.StepsLeft = b
	return br
z:
	g = l0 + z
	goto g
A:
	if K != 1 {
		g = J
		goto g
	}
	g = z
	goto g
a:
	m.StepsLeft = b
	return 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if r != 0 {
		goto H
	}
	aD = 4
	n = l0 + aD
	R = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bS = *(*int32)(unsafe.Add(a, _consts[28]))
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(R) < uint32((bS-aE)>>(uint(aD)%32)) {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	aF = Fn10284(m, bU, 0, R)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	aG = aF
J:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	bW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = 0
	d = bX
	T = aG + 48
	aH = J
	U = bW
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bY&4 != 0 {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bZ
	aI = d + 24
M:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b0 == 0 {
		Z = S
		aa = T
		goto j
	}
	if t != 0 {
		goto N
	}
	if S&1 == 0 {
		j = T
		goto s
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn12108(m, aM, 8446494, aM)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b9&6 == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = l0 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if cb == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cc - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn12032(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
B:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	L = bx
	goto C
r:
	A = aw
	goto h
E:
	aw = 8679681
	goto r
D:
	A = 8694079
	goto h
F:
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	A = bA + 16
	goto h
d:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dp&6 == 0 {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = l0 + dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if dr == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	ds = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = ds - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if bq != 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn12032(m, dt)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
k:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = dv + 28
	goto G
c:
	D = *(*int32)(unsafe.Add(a, uint32(i)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch cx - 1 {
	case 0:
		goto O
	default:
	case 3:
		goto P
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if 0 <= cz {
		goto Q
	}
R:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a1 == 10 {
		goto S
	}
	a3 = e
	ab = a1
T:
	switch ab {
	case 0:
		a4 = 8631063
		goto t
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	cG = Fn9606(m, ab)
	a = m.M
	b = m.StepsLeft
	E = cG
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn12110(m, 8609186, c)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cI&6 == 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = l0 + cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if cK == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn12032(m, cM)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
m:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cO&6 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = l0 + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if cQ == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	cR = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cR - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn12032(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
X:
	m.StepsLeft = b - 1
	Fn10722(m, s, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e = 75657784
	goto c
H:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&6 != 0 {
		goto Y
	}
	if r != 8 {
		goto Z
	}
	Q = l0 + s
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aC == 0 {
		goto X
	}
	if aC != 10 {
		e = Q
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = bR + 8
	goto c
Y:
	if r == 2 {
		goto aa
	}
	P = l0 + s
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if bP != 10 {
		e = P
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	e = bQ + 8
	goto c
aa:
	e = l0 + s
	goto c
Z:
	if r != 1 {
		e = J
		goto c
	}
	e = s
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[24])) = aE + R<<4
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = bT
	goto J
L:
	t = aH
	aI = d + 16
	goto M
j:
	S = Z
	d = aI
	T = aa
	aH = t
	U = U - 1
	goto K
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aP - 1
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(B) < uint32(C) {
		goto ab
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if ch&64 == 0 {
		aV = aQ
		goto u
	}
	aR = C
	X = aQ
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR*20)+11)))
	if ci&6 == 0 {
		aV = X
		goto u
	}
	if X == 10 {
		k = d
		goto e
	}
	if uint32(C) <= uint32(B) {
		goto ad
	}
	aT = B
ae:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aT*20)+11)))
	if ck&4 != 0 {
		k = d
		goto e
	}
af:
	m.StepsLeft = b - 1
	Fn10259(m, o, aP)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cm != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	u = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 111669149697
	dx = *(*int64)(unsafe.Add(a, uint32(d)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cp
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = u
v:
	if t != 0 {
		Z = 1
		aa = j
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = cu + aY
	cv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cv + aY
	Z = 0
	aa = j + 16
	goto j
N:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	aJ = Fn10289(m, n, t, c+44, c+32)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aJ != 0 {
		j = aJ
		goto s
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b2&6 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = l0 + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if b4 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn12032(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if aW&65280 == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct + 1
	goto v
u:
	if aV != 10 {
		k = d
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if cq&4 != 0 {
		k = d
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	k = cr + 8
	goto e
ab:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aR = B
	X = cg
	goto ac
ad:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if cj&64 == 0 {
		goto af
	}
	aT = C
	goto ae
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn + 1
	goto ah
n:
	if w < 0 {
		goto ai
	}
	F = w
aj:
	if base.B2i32(F <= 0)|base.B2i32(uint32(D) <= uint32(v)) != 0 {
		goto o
	}
	ae = D - v
	if ae < F {
		goto ak
	}
	G = F
al:
	cV = *(*int32)(unsafe.Add(a, _consts[28]))
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(G) < uint32((cV-ba)>>4) {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bb = Fn10284(m, cX, 0, G)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = bb
an:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = v
	f = c0
	x = af
	ag = c1
	h = bc + 48
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto o
	}
	bd = f + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ah == 0 {
		ak = H
		al = x
		am = h
		goto w
	}
	if H != 0 {
		goto ap
	}
	I = x - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c2 <= I {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+20))
	be = base.B2i32(uint32(I) < uint32(ai))
	if be == 0 {
		goto aq
	}
	bf = I
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+28))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bf*20)+11)))
	if c5&6 == 0 {
		goto x
	}
	if ah == 10 {
		l = f
		goto f
	}
	if be == 0 {
		goto as
	}
	bh = I
at:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh*20)+11)))
	if c7&4 != 0 {
		l = f
		goto f
	}
au:
	m.StepsLeft = b - 1
	Fn10259(m, p, x)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if c9 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	y = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 111669149697
	dc = *(*int32)(unsafe.Add(a, uint32(bd)))
	dy = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = y
y:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(bk)+28)) = dh + bl
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = di + bl
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bm
	ak = 0
	al = bm
	am = h + 16
w:
	H = ak
	f = f + (cZ<<(uint(af)%32)&8 ^ 24)
	x = al
	ag = ag - 1
	h = am
	goto ao
O:
	a0 = D - v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	w = a0
	goto n
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ
	w = aZ
	goto n
ax:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = cU
	goto n
Q:
	m.StepsLeft = b - 1
	cA = Fn9634(m, e, c+32, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto ax
	}
	goto R
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	a3 = a2 + 8
	ab = cC
	goto T
t:
	E = a4
	goto l
V:
	a4 = 8679681
	goto t
U:
	E = 8694079
	goto l
W:
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	E = cF + 16
	goto l
ai:
	a9 = D - v + w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	F = a9
	goto aj
o:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dj&6 == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = l0 + dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if dl == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	dm = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dm - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	if bo != 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn12032(m, dn)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	G = ae
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[24])) = ba + G<<4
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = cW
	goto an
ap:
	ak = H - 1
	al = x
	am = h
	goto w
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if bj&65280 == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg + 1
	goto y
x:
	if ah != 10 {
		l = f
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if dd&4 != 0 {
		l = f
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	l = de + 8
	goto f
aq:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if c4&64 == 0 {
		goto x
	}
	bf = ai
	goto ar
as:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if c6&64 == 0 {
		goto au
	}
	bh = ai
	goto at
av:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = da + 1
	goto aw
}
func Fn11128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cs, c, C, aS, ct, cu, aT, cv, cw, aU, cx, af, cy, aV, d int32
	var cz, ag, aW, r, cA, D, aX, aY, E, aZ, a0, a1, cB, cC, a2, cD int32
	var cE, ah, a3, a4, ai, cF, e, y, z, aj, F, a5, ak, cG, h, al int32
	var a6, a7, cH, am, a8, cI, s, cJ, cK, cL, cM, cN, cO, G, cP, cQ int32
	var a9, cR, ba, bb, cS, bc, cT, j, cU, H, cV, bd, be, an, ao, bf int32
	var bg, cW, cX, bh, I, bi, J, bj, K, cY, cZ, bk, c0, bl, bm, c1 int32
	var bn, c2, k, c3, L, c4, bo, bp, ap, aq, bq, br, c5, c6, bs, N int32
	var bt, O, bu, ar, A, c7, c8, c9, da, t, as, db, dc, at, dd, de int32
	var df, au, l, dg, P, dh, bv, bw, av, aw, bx, by, di, dj, bz, Q int32
	var bA, R, bB, dk, ax, dl, bC, bD, dm, ay, dn, do, dp, dq, dr, ds int32
	var az, bE, dt, du, dv, bF, bG, dw, bH, bI, bJ, aA, S, bK, dx, dy int32
	var bL, dz, f, bM, dA, dB, u, dC, dD, dE, dF, dG, dH, bN, bO, dI int32
	var g, aB, dJ, T, aC, dK, aD, i, bP, bQ, dL, aE, bR, dM, v, dN int32
	var dO, dP, dQ, dR, dS, U, dT, dU, bS, dV, bT, bU, dW, bV, dX, n int32
	var dY, V, dZ, bW, bX, aF, aG, bY, bZ, d0, d1, b0, W, b1, X, b2 int32
	var Y, d2, d3, b3, d4, b4, b5, d5, b6, d6, o, d7, Z, d8, b7, b8 int32
	var aH, aI, b9, ca, d9, ea, cb, aa, cc, ab, cd, aJ, B, eb, ec, ed int32
	var ee, w, aK, ef, eg, aL, eh, ei, ej, aM, p, ek, ac, el, ce, cf int32
	var aN, aO, cg, ch, em, en, ci, ad, cj, ae, ck, eo, aP, ep, cl, cm int32
	var eq, aQ, er, es, et, eu, ev, ew, ex, cn, ey, ez, eA, eB, eC, co int32
	var eD, eE, eF, eG, eH, eI, eJ, cp, eK, eL, q, aR, eM, eN, eO, cq int32
	var eP, eQ, eR, eS, cr, eT, eU, eV, eW, eX, eY int32
	_, _ = eA, eR
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + cs
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x) <= uint32(C) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 24013032
	bL = x
J:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dz&8 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	u = dA + dB*20
	dC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dC&33554431 != 0 {
		goto K
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eC == 0 {
		goto L
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eF) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	eG = Fn11462(m, f)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if eI&64 != 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ - 1
u:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eK = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	q = eL
	aR = eK * 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		goto d
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if eM != 0 {
		goto N
	}
O:
	cr = 24
	q = q + cr
	aR = aR - cr
	goto M
v:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return eY
i:
	m.StepsLeft = b - 1
	Fn10227(m, cH, r, aj, e)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	eX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eX + (z - eW)
	goto v
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	m.StepsLeft = b - 1
	aT = Fn11437(m, C-x+1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	m.StepsLeft = b - 1
	Fn11443(m, aT)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	af = 4
	cy = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aV = l0 + cx<<(uint(af)%32) + cy<<(uint(af)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = cz + ag<<(uint(af)%32)
	r = ct + cu*20
	cA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cA&33554431 == 0 {
		goto P
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cF | 524288
	e = aV + 48
	y = aW
	z = ag
	aj = x
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a5 == 10 {
		goto R
	}
	h = e
	al = 0
	a6 = a5
S:
	a7 = a6 & 255
	if int32(uint32(F)>>(uint(a7)%32))&1 != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(F&29360128 == 0)|base.B2i32(a7 != 8) != 0 {
		goto e
	}
	if F&4194304 != 0 {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cY&32 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bn = Fn10217(m, K, 388)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bn == 0 {
		goto e
	}
	k = bn
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if L == k {
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if c4&1 != 0 {
		goto V
	}
	bs = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	bt = base.B2i32(N == k)
	if N == k {
		O = bt
		goto j
	}
	if N != 0 {
		bs = N
		goto W
	}
	O = bt
j:
	bu = O
X:
	if bu != 0 {
		goto b
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ar&4096 != 0 {
		goto Y
	}
Z:
	if ar&32768 == 0 {
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if c9 != 8 {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, _consts[23]))
	t = da
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+16))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if db == 8 {
		goto ab
	}
	if as != 0 {
		au = as
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if at != 0 {
		goto ac
	}
ad:
	df = *(*int32)(unsafe.Add(a, uint32(t)+32))
	t = df
	goto aa
a:
	m.StepsLeft = b
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dy + (S - dx)
	bL = bK
	goto J
P:
	D = 0
	aX = ag
	aY = x
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + aV
	aZ = E + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0&65280 != 0 {
		goto af
	}
	a2 = a0
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(E+48)))
	cE = *(*int32)(unsafe.Add(a, uint32(E+52)))
	ah = D + aW
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = cE
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	a3 = 1
	a4 = aX + a3
	ai = aY + a3
	if uint32(ai) <= uint32(C) {
		D = D + 16
		aX = a4
		aY = ai
		goto ae
	}
	S = a4
	bK = ai
	goto y
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cB + 1
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a2 = cC
	goto ag
ah:
	S = bJ
	bK = aA
	goto y
b:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bE&65280 != 0 {
		goto ai
	}
	bF = bE
	bG = az
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	bH = 16
	bI = 1
	bJ = z + bI
	aA = aj + bI
	if uint32(aA) <= uint32(C) {
		e = e + bH
		y = y + bH
		z = bJ
		aj = aA
		goto Q
	}
	goto ah
R:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	h = ak + 8
	al = ak
	a6 = cG
	goto S
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	m.StepsLeft = b - 1
	dr = Fn10241(m, am, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto i
	}
	goto b
T:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if F&524288 != 0 {
		goto ak
	}
	a8 = am + 4
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	s = a8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8+cI<<3) <= uint32(s) {
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	if cJ&8 != 0 {
		goto am
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cP&32 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bc = Fn10217(m, G, 388)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bc == 0 {
		goto l
	}
	j = bc
z:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if H == j {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cV&1 != 0 {
		goto ao
	}
	bh = H
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = base.B2i32(I == j)
	if I == j {
		J = bi
		goto m
	}
	if I != 0 {
		bh = I
		goto ap
	}
	J = bi
m:
	bj = J
aq:
	if bj != 0 {
		goto b
	}
l:
	s = s + 8
	goto al
am:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	m.StepsLeft = b - 1
	cN = Fn10241(m, cK, cM)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto l
	}
	goto b
an:
	cQ = *(*int32)(unsafe.Add(a, _consts[34]))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(int32(uint32(a9-1)>>2)) < uint32(cQ) {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bb = Fn10210(m, G, 0, 128)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if bb != 0 {
		j = bb
		goto z
	}
	goto l
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[35]))
	ba = *(*int32)(unsafe.Add(a, uint32(cR+a9)))
	if ba != 0 {
		j = ba
		goto z
	}
	goto as
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(H)+272))
	if bd == 0 {
		goto at
	}
	be = bd + 1
	an = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = be - 1
	bf = 0
	bg = base.B2i32(ao != bf)
	if ao == bf {
		J = bg
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)+288))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+an)))
	if cX != j {
		be = ao
		an = an + 4
		goto au
	}
	J = bg
	goto m
at:
	bj = 0
	goto aq
U:
	cZ = *(*int32)(unsafe.Add(a, _consts[34]))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(int32(uint32(bk-1)>>2)) < uint32(cZ) {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	bm = Fn10210(m, K, 0, 128)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if bm != 0 {
		k = bm
		goto w
	}
	goto e
av:
	c0 = *(*int32)(unsafe.Add(a, _consts[35]))
	bl = *(*int32)(unsafe.Add(a, uint32(c0+bk)))
	if bl != 0 {
		k = bl
		goto w
	}
	goto aw
V:
	bo = *(*int32)(unsafe.Add(a, uint32(L)+272))
	if bo == 0 {
		goto ax
	}
	bp = bo + 1
	ap = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bp - 1
	bq = 0
	br = base.B2i32(aq != bq)
	if aq == bq {
		O = br
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+288))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+ap)))
	if c6 != k {
		bp = aq
		ap = ap + 4
		goto ay
	}
	O = br
	goto j
ax:
	bu = 0
	goto X
Y:
	A = 0
	m.StepsLeft = b - 1
	c7 = Fn9714(m, h, A, A, A, A, A)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto b
	}
	goto Z
f:
	if al != 0 {
		goto az
	}
aA:
	ax = 0
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	bC = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	if bC == ax {
		ay = ax
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if bD == 0 {
		ay = ax
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ay = int32(uint32(dm) >> 31)
A:
	m.StepsLeft = b - 1
	dn = Fn10229(m, ar, h, ay, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		goto b
	}
	goto i
B:
	if l == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if P == l {
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dh&1 != 0 {
		goto aB
	}
	bz = P
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = base.B2i32(Q == l)
	if Q == l {
		R = bA
		goto n
	}
	if Q != 0 {
		bz = Q
		goto aC
	}
	R = bA
n:
	bB = R
aD:
	if bB != 0 {
		goto b
	}
	goto f
x:
	l = 0
	goto B
aE:
	l = au
	goto B
k:
	goto aE
ab:
	dc = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = dc
	goto k
ac:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dd != 1 {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if de != 0 {
		au = 0
		goto k
	}
	goto ad
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(P)+272))
	if bv == 0 {
		goto aF
	}
	bw = bv + 1
	av = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bw - 1
	bx = 0
	by = base.B2i32(aw != bx)
	if aw == bx {
		R = by
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)+288))
	dj = *(*int32)(unsafe.Add(a, uint32(di+av)))
	if dj != l {
		bw = aw
		av = av + 4
		goto aG
	}
	R = by
	goto n
aF:
	bB = 0
	goto aD
az:
	dk = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if dk != 0 {
		goto i
	}
	goto aA
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dt + 1
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = dv
	bG = du
	goto aj
o:
	m.StepsLeft = b - 1
	Fn10227(m, dL, u, bL, g)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto v
d:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return eT + 28
K:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(dD) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	dE = Fn11462(m, f)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dG&64 != 0 {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dH - 1
C:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	g = bO
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == bO+dI*24 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aB != 0 {
		goto aI
	}
aJ:
	g = g + 24
	goto aH
aI:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aB == 10 {
		goto aK
	}
	aD = 0
	i = g
	bP = aB
aL:
	bQ = bP & 255
	if int32(uint32(T)>>(uint(bQ)%32))&1 != 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(T&29360128 == 0)|base.B2i32(bQ != 8) != 0 {
		goto g
	}
	if T&4194304 != 0 {
		goto aM
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if d2&32 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	b6 = Fn10217(m, Y, 388)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if b6 == 0 {
		goto g
	}
	o = b6
D:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	if Z == o {
		goto c
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if d8&1 != 0 {
		goto aO
	}
	cb = Z
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = base.B2i32(aa == o)
	if aa == o {
		ab = cc
		goto p
	}
	if aa != 0 {
		cb = aa
		goto aP
	}
	ab = cc
p:
	cd = ab
aQ:
	if cd != 0 {
		goto c
	}
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aJ&4096 != 0 {
		goto aR
	}
aS:
	if aJ&32768 == 0 {
		goto h
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ed != 8 {
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, _consts[23]))
	w = ee
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if ef == 8 {
		goto aU
	}
	if aK != 0 {
		aM = aK
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aL != 0 {
		goto aV
	}
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+32))
	w = ej
	goto aT
c:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ex != 0 {
		goto aX
	}
aY:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	eA = Fn11468(m, ez, dJ, g)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aJ
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC
	i = aC + 8
	bP = dK
	goto aL
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+16))
	m.StepsLeft = b - 1
	ev = Fn10241(m, aE, eu)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto o
	}
	goto c
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T&524288 != 0 {
		goto aZ
	}
	bR = aE + 4
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = bR
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bR+dM<<3) <= uint32(v) {
		goto g
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	if dN&8 != 0 {
		goto a1
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if dT&32 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	bV = Fn10217(m, U, 388)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bV == 0 {
		goto r
	}
	n = bV
F:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if V == n {
		goto c
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dZ&1 != 0 {
		goto a3
	}
	b0 = V
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = base.B2i32(W == n)
	if W == n {
		X = b1
		goto s
	}
	if W != 0 {
		b0 = W
		goto a4
	}
	X = b1
s:
	b2 = X
a5:
	if b2 != 0 {
		goto c
	}
r:
	v = v + 8
	goto a0
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	m.StepsLeft = b - 1
	dR = Fn10241(m, dO, dQ)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto r
	}
	goto c
a2:
	dU = *(*int32)(unsafe.Add(a, _consts[34]))
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(int32(uint32(bS-1)>>2)) < uint32(dU) {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	bU = Fn10210(m, U, 0, 128)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bU != 0 {
		n = bU
		goto F
	}
	goto r
a6:
	dV = *(*int32)(unsafe.Add(a, _consts[35]))
	bT = *(*int32)(unsafe.Add(a, uint32(dV+bS)))
	if bT != 0 {
		n = bT
		goto F
	}
	goto a7
a3:
	bW = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bW == 0 {
		goto a8
	}
	bX = bW + 1
	aF = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = bX - 1
	bY = 0
	bZ = base.B2i32(aG != bY)
	if aG == bY {
		X = bZ
		goto s
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(V)+288))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+aF)))
	if d1 != n {
		bX = aG
		aF = aF + 4
		goto a9
	}
	X = bZ
	goto s
a8:
	b2 = 0
	goto a5
aN:
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(int32(uint32(b3-1)>>2)) < uint32(d3) {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	b5 = Fn10210(m, Y, 0, 128)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if b5 != 0 {
		o = b5
		goto D
	}
	goto g
ba:
	d4 = *(*int32)(unsafe.Add(a, _consts[35]))
	b4 = *(*int32)(unsafe.Add(a, uint32(d4+b3)))
	if b4 != 0 {
		o = b4
		goto D
	}
	goto bb
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+272))
	if b7 == 0 {
		goto bc
	}
	b8 = b7 + 1
	aH = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = b8 - 1
	b9 = 0
	ca = base.B2i32(aI != b9)
	if aI == b9 {
		ab = ca
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+aH)))
	if ea != o {
		b8 = aI
		aH = aH + 4
		goto bd
	}
	ab = ca
	goto p
bc:
	cd = 0
	goto aQ
aR:
	B = 0
	m.StepsLeft = b - 1
	eb = Fn9714(m, i, B, B, B, B, B)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != 0 {
		goto c
	}
	goto aS
h:
	if aD != 0 {
		goto be
	}
bf:
	aP = 0
	ep = *(*int32)(unsafe.Add(a, _consts[23]))
	cl = *(*int32)(unsafe.Add(a, uint32(ep)+32))
	if cl == aP {
		aQ = aP
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if cm == 0 {
		aQ = aP
		goto G
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aQ = int32(uint32(eq) >> 31)
G:
	m.StepsLeft = b - 1
	er = Fn10229(m, aJ, i, aQ, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 0 {
		goto c
	}
	goto o
H:
	if p == 0 {
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	if ac == p {
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if el&1 != 0 {
		goto bg
	}
	ci = ac
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = base.B2i32(ad == p)
	if ad == p {
		ae = cj
		goto t
	}
	if ad != 0 {
		ci = ad
		goto bh
	}
	ae = cj
t:
	ck = ae
bi:
	if ck != 0 {
		goto c
	}
	goto h
E:
	p = 0
	goto H
bj:
	p = aM
	goto H
q:
	goto bj
aU:
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = eg
	goto q
aV:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eh != 1 {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ei != 0 {
		aM = 0
		goto q
	}
	goto aW
bg:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)+272))
	if ce == 0 {
		goto bk
	}
	cf = ce + 1
	aN = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = cf - 1
	cg = 0
	ch = base.B2i32(aO != cg)
	if aO == cg {
		ae = ch
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(ac)+288))
	en = *(*int32)(unsafe.Add(a, uint32(em+aN)))
	if en != p {
		cf = aO
		aN = aN + 4
		goto bl
	}
	ae = ch
	goto t
bk:
	ck = 0
	goto bi
be:
	eo = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	if eo != 0 {
		goto o
	}
	goto bf
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	ey = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ey + 1
	goto aY
L:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eD = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = eD + 1
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	goto d
N:
	eN = *(*int32)(unsafe.Add(a, uint32(q+20)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	if eO != 0 {
		goto bm
	}
bn:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	eR = Fn11468(m, eQ, eN, q)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto O
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	eP = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eP + 1
	goto bn
}
func Fn11703(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, h, e, bt, c, K, bu, am, bv, an, L, ao, bw, o, bx, ap int32
	var by, d, aq, g, bz, bA, bB, ar, as, bC, s, N, bD, bE, t, O int32
	var bF, u, at, bG, bH, f, bI, bJ, au, bK, av, bL, bM, aw, bN, ax int32
	var bO, p, P, bP, v, ay, Q, az, bQ, w, aA, aB, bR, aC, aD, x int32
	var aE, R, bS, bT, bU, k, aF, bV, y, bW, bX, S, bY, bZ, T, z int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, A, U, b9, ca, cb, cc, i int32
	var cd, aG, ce, aH, cf, aI, cg, aJ, aK, ch, ci, cj, aL, ck, cl, V int32
	var cm, aM, aN, cn, aO, co, aP, aQ, cp, q, aR, cq, B, cr, cs, W int32
	var ct, cu, X, Y, cv, cw, C, cx, cy, cz, cA, cB, aS, aT, cC, aU int32
	var Z, cD, cE, cF, cG, aV, D, cH, aa, r, E, cI, aW, aX, ab, ac int32
	var aY, aZ, cJ, cK, a0, F, a1, G, a2, ad, cL, ae, cM, cN, cO, cP int32
	var cQ, cR, af, cS, a3, cT, l, cU, a4, cV, cW, cX, cY, n, cZ, a5 int32
	var c0, c1, c2, a6, c3, c4, c5, c6, c7, c8, a7, ag, ah, c9, a8, da int32
	var H, ai, db, dc, dd, de, j, df, a9, dg, ba, dh, bb, di, bc, bd int32
	var dj, dk, be, dl, bf, dm, aj, bg, bh, dn, bi, ak, do, dp, dq, dr int32
	var bj, I, ds, dt, du, dv, dw, dx, dy, dz, bk, dA, dB, bl, dC, bm int32
	var bn, dD, dE, bo, dF, bp, dG, bq, br, dH, J int32
	var bs int64
	al = 0
	h = m.G0
	e = h + -64
	m.G0 = e
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l0
	K = bt
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= K {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ap = Fn11506(m, 75658420, bx)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	d = by
F:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&1073741824 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq & 2147483647
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == 0 {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bI&64 != 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
n:
	au = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if au == 0 {
		goto H
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+19)))
	if bK&2 == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+176))
	if av == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+av)))
	aw = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	ax = Fn9571(m, au<<4)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	p = 0
	P = al
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bP <= P {
		k = ax
		goto p
	}
	v = c + p
	ay = v + 32
	Q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = v + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	w = p + ax
	aA = v + 40
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bQ
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if aB&65280 != 0 {
		goto K
	}
L:
	aC = v + 44
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = aD
	if aD&4 != 0 {
		goto M
	}
N:
	p = p + 16
	P = P + 1
	goto J
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return J
D:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	am = Fn11506(m, 75658420, bu)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bv
P:
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 1073741823 < uint32(ao) {
		c = L
		K = ao
		goto C
	}
	J = L
	goto b
O:
	an = 0
	goto P
E:
	d = 0
	goto F
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bo == 26 {
		goto R
	}
	bq = c
	br = bo
S:
	if br&-1008 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn11377(m, bq)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
q:
	J = bl
	goto b
r:
	bn = 0
	m.StepsLeft = b - 1
	Fn12108(m, bn, 8592063, bn)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11805(m, c)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	J = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+6)))
	if cq&4 == 0 {
		X = aR
		goto t
	}
	m.StepsLeft = b - 1
	B = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, B, cs, int32(156))
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if ct&64 != 0 {
		X = B
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cu + 1
	X = B
t:
	Y = 0
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = h + -16
	m.StepsLeft = b - 1
	Fn10206(m, X, cv, cw, C, 1, h+-32, Y, Y)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[25]))
	if cy == 0 {
		goto T
	}
U:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw | -1073741824
	m.StepsLeft = b - 1
	Fn11704(m, c, q, g)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bl = Y
V:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = dC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto Q
	}
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq & 1073741823
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto u
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bz&64 != 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + 1
u:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if ar == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	as = Fn9571(m, ar<<4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = 0
	N = al
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	if bE <= N {
		q = as
		goto s
	}
	t = c + s
	O = *(*int32)(unsafe.Add(a, uint32(t+32)))
	bF = *(*int32)(unsafe.Add(a, uint32(t+36)))
	u = s + as
	at = *(*int32)(unsafe.Add(a, uint32(t+40)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = at
	*(*int32)(unsafe.Add(a, uint32(u+4))) = bF
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	if at&65280 != 0 {
		goto Y
	}
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(t+44)))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bH
	s = s + 16
	N = N + 1
	goto X
W:
	q = 0
	goto s
a:
	m.StepsLeft = b
	return 0
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bG + 1
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+6)))
	if bV&4 == 0 {
		T = aF
		goto v
	}
	m.StepsLeft = b - 1
	y = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, y, bX, int32(156))
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if bY&64 != 0 {
		T = y
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ + 1
	T = y
v:
	z = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn10206(m, T, b0, b1, h+-16, 1, h+-32, z, z)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b3 != 0 {
		goto aa
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if b5 != 1 {
		goto ab
	}
	if k == 0 {
		goto w
	}
	A = k
	U = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	if ca <= U {
		goto ad
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	if cc == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = cd - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aH == 26 {
		goto af
	}
	aJ = i
	aK = aH
ag:
	if aK&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11377(m, aJ)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	A = A + 16
	U = U + 1
	goto ac
H:
	k = 0
	goto p
o:
	aw = o + 32
	goto I
K:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR + 1
	goto L
M:
	x = p + bN
	aE = *(*int32)(unsafe.Add(a, uint32(x+8)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	bS = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	*(*int32)(unsafe.Add(a, uint32(aA))) = aE
	if aE&65280 != 0 {
		goto ah
	}
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU
	goto N
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bT + 1
	goto ai
f:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = cm - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN == 26 {
		goto aj
	}
	aP = c
	aQ = aN
ak:
	if aQ&-1008 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn11377(m, aP)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
x:
	J = V
	goto b
aa:
	m.StepsLeft = b - 1
	Fn11704(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	V = z
	goto f
ab:
	m.StepsLeft = b - 1
	Fn11704(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, h+-16)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12110(m, 8681080, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	V = z
	goto f
w:
	if f == 0 {
		goto g
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ci&64 != 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = cj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11496(m, f)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn11699(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	V = c
	goto f
ad:
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto w
ae:
	m.StepsLeft = b - 1
	Fn12032(m, i)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
af:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if cf&2 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = aI
	aK = cg
	goto ag
aj:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if cn&2 == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = aO
	aQ = co
	goto ak
y:
	if g == 0 {
		goto h
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dy&64 != 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = dz - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11496(m, g)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
h:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bl = dB
	goto V
T:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if cz != 8 {
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+48))
	r = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != E {
		goto am
	}
	af = aa
an:
	if c != af {
		goto ao
	}
ap:
	a3 = 0
	m.StepsLeft = b - 1
	Fn12108(m, a3, 8465051, a3)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn12033(m, h+-16)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto U
al:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 10 {
		goto aq
	}
	aU = C
	Z = aS
ar:
	switch Z {
	case 0:
		aV = 8631063
		goto A
	default:
	case 2:
		goto as
	case 3:
		goto at
	case 8:
		goto au
	}
	m.StepsLeft = b - 1
	cG = Fn9606(m, Z)
	a = m.M
	b = m.StepsLeft
	D = cG
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	m.StepsLeft = b - 1
	Fn12110(m, 8791157, h+-48)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto z
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	aU = aT + 8
	Z = cC
	goto ar
A:
	D = aV
	goto i
at:
	aV = 8679681
	goto A
as:
	D = 8694079
	goto i
au:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	D = cF + 16
	goto i
d:
	aj = h + -16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bg == 10 {
		goto av
	}
	bi = aj
	ak = bg
aw:
	switch ak {
	case 0:
		bj = 8631063
		goto B
	default:
	case 2:
		goto ax
	case 3:
		goto ay
	case 8:
		goto az
	}
	m.StepsLeft = b - 1
	dr = Fn9606(m, ak)
	a = m.M
	b = m.StepsLeft
	I = dr
j:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	m.StepsLeft = b - 1
	Fn12110(m, 9000398, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto z
am:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if cI&1 != 0 {
		goto aA
	}
	a0 = E
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = base.B2i32(F == r)
	if F == r {
		G = a1
		goto k
	}
	if F != 0 {
		a0 = F
		goto aB
	}
	G = a1
k:
	a2 = G
aC:
	if a2 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if cL != cM {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+192))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+192))
	if cN != cO {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+196))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+196))
	if cP != cQ {
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+48))
	af = cR
	goto an
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if aW == 0 {
		goto aD
	}
	aX = aW + 1
	ab = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = aX - 1
	aY = 0
	aZ = base.B2i32(ac != aY)
	if ac == aY {
		G = aZ
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+288))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+ab)))
	if cK != r {
		aX = ac
		ab = ab + 4
		goto aE
	}
	G = aZ
	goto k
aD:
	a2 = 0
	goto aC
aF:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = cU - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 == 0 {
		goto aG
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cW&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11377(m, l)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn9647(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 == 0 {
		goto aH
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c1&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11377(m, n)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
m:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	m.StepsLeft = b - 1
	Fn12033(m, d+24)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	c6 = c5 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c7 | 1073741824
	m.StepsLeft = b - 1
	Fn11808(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	ag = a7
	ah = a6
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if da <= ag {
		goto aJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a8)+184))
	be = *(*int32)(unsafe.Add(a, uint32(dk+ah)))
	if be != 0 {
		goto aK
	}
aL:
	ag = ag + 1
	ah = ah + 4
	goto aI
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if uint32(cS) < 1073741824 {
		goto aF
	}
	goto ap
aG:
	m.StepsLeft = b - 1
	Fn11805(m, l)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto l
aH:
	m.StepsLeft = b - 1
	Fn11805(m, n)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto m
aJ:
	if q == 0 {
		goto y
	}
	H = q
	ai = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	if dc <= ai {
		goto aN
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(H+9))))
	if de == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = df - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 == 0 {
		goto aO
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ba == 26 {
		goto aP
	}
	bc = j
	bd = ba
aQ:
	if bd&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11377(m, bc)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
e:
	H = H + 16
	ai = ai + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn9523(m, q)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto y
aO:
	m.StepsLeft = b - 1
	Fn12032(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
aP:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dh&2 == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = bb
	bd = di
	goto aQ
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c + 32 + (dl-32)&-16
	m.StepsLeft = b - 1
	Fn11809(m, c, bf)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 21474836480
	goto aL
av:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	bi = bh + 8
	ak = dn
	goto aw
B:
	I = bj
	goto j
ay:
	bj = 8679681
	goto B
ax:
	I = 8694079
	goto j
az:
	do = *(*int32)(unsafe.Add(a, uint32(bi)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	I = dq + 16
	goto j
R:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if dF&2 == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = bp
	br = dG
	goto S
}
func Fn12283(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, cE, j, L, at, cF, cG, cH, bk, cI, cJ, cK, cL, t, cM, bl int32
	var f, bm, N, au, O, P, bn, cN, cO, cP, cQ, cR, cS, u, cT, cU int32
	var cV, cW, cX, g, e, k, cY, bo, Q, bp, cZ, c0, bq, R, n, br int32
	var av, c1, c2, c3, c4, c5, d, c6, bs, h, bt, S, T, aw, U, bu int32
	var c7, c8, c9, da, db, dc, V, dd, de, df, bv, i, bw, W, X, ax int32
	var Y, bx, dg, dh, di, dj, dk, dl, Z, aa, dm, dn, c, do, by, ay int32
	var az, bz, dp, bA, ab, bB, bC, bD, dq, dr, ds, dt, aA, bE, aB, z int32
	var ac, aC, A, ad, aD, bF, aE, bG, q, v, bH, bI, du, aF, bJ, B int32
	var ae, bK, C, aG, dv, aH, bL, af, aI, w, dw, dx, dy, ag, D, aJ int32
	var bM, bN, E, x, ah, ai, bO, dz, bP, aK, aL, bQ, dA, bR, aj, bS int32
	var aM, aN, bT, dB, bU, ak, dC, bV, aO, aP, bW, dD, bX, al, dE, am int32
	var bY, dF, dG, bZ, aQ, b0, aR, dH, dI, dJ, aS, dK, dL, b1, aT, b2 int32
	var aU, dM, dN, dO, an, dP, b3, aV, b4, aW, aX, aY, b5, dQ, b6, F int32
	var b7, aZ, dR, b8, b9, ca, cb, a0, dS, a1, dT, cc, ao, cd, a2, a3 int32
	var dU, ce, a4, dV, dW, dX, r, s, G, H, dY, dZ, d0, d1, d2, d3 int32
	var ap, a5, cf, cg, d4, ch, l, a6, ci, I, a7, a8, a9, ba, cj, d5 int32
	var d6, d7, d8, d9, aq, ea, ck, cl, y, bb, eb, ec, ar, ed, bc, cm int32
	var cn, co, cp, ee, cq, ef, bd, cr, eg, eh, ei, ej, ek, cs, be, ct int32
	var bf, cu, el, em, cv, cw, en, o, p, cx, bg, eo, cy, ep, bh, cz int32
	var cA, eq, er, cB, es, et, cC, bi, cD, bj, eu, ev, ew, J, ex, K int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cK, cQ, cW, c4, da, dj, dI, dN, d1, d8, ei, el, ev
	as = 0
	cE = m.G0
	j = cE - 48
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cF != 60 {
		K = as
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = at + bk
	cI = *(*int32)(unsafe.Add(a, uint32(L)+32))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cI + bk
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if cJ == 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	t = Fn12245(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if t != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 9081028
	J = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 68, 3, J, J, J, J, 8534156, j)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	K = J
f:
	m.G0 = j + 48
	m.StepsLeft = b
	return K
L:
	m.StepsLeft = b - 1
	cK = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL == 0 {
		goto M
	}
a:
	m.StepsLeft = b
	return 0
N:
	bl = as
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = bm
	au = bm
	O = bl
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P == 32 {
		goto j
	}
	if 2 <= uint32((P-9)&255) {
		goto Q
	}
	if P != 10 {
		goto j
	}
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bn
	cN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cN + bn
R:
	cC = O + 1
	if cC < O {
		goto S
	}
	bi = cC
T:
	cD = 1
	bj = N + cD
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if eu != 0 {
		N = bj
		au = au + cD
		O = bi
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bj
	m.StepsLeft = b - 1
	ev = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bl = bi
	goto O
j:
	et = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = et + 1
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	if O < 5 {
		u = f
		goto k
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if cO&64 != 0 {
		u = f
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 249 < cP-au {
		u = f
		goto k
	}
	m.StepsLeft = b - 1
	cQ = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = cS
k:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if cT&64 != 0 {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if 249 < cU-cV {
		goto D
	}
	m.StepsLeft = b - 1
	cW = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
D:
	g = cH
	e = as
	k = cG
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	bp = Q - 47
	if bp != 0 {
		goto V
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if cZ != 62 {
		goto m
	}
	o = g
	p = e
c:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cx == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+56))
	if bg == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if eo != 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p <= 0 {
		goto W
	}
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32, int32, int32))(m, cy, t, o)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
n:
	if base.B2i32(o == 0)|base.B2i32(p < 2) != 0 {
		K = t
		goto f
	}
	bh = o + 4
	cz = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cA != 0 {
		goto Y
	}
Z:
	cB = cz + 2
	if cB < p {
		bh = bh + 8
		cz = cB
		goto X
	}
	K = t
	goto f
Q:
	if P != 13 {
		goto U
	}
	goto j
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < c0 {
		o = g
		p = e
		goto c
	}
	bq = 0
	R = m.G0
	n = R + -64
	m.G0 = n
	br = j + 44
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+52)))
	if c1&64 != 0 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if 249 < c2-c3 {
		goto E
	}
	m.StepsLeft = b - 1
	c4 = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	d = Fn12245(m, l0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if d != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 9081296
	an = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 68, 3, an, an, an, an, 8534156, n)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
F:
	m.G0 = n - -64
	if d == 0 {
		o = g
		p = e
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if b3 == 0 {
		r = g
		s = e
		G = k
		goto G
	}
	if e <= 0 {
		goto H
	}
	aV = g
	b4 = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == d {
		goto ac
	}
	if aW == 0 {
		goto ad
	}
	if d == 0 {
		goto ae
	}
	aX = aW
	aY = d
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if b5 != dQ {
		goto ag
	}
	b6 = 1
	if b5 != 0 {
		aX = aX + b6
		aY = aY + b6
		goto af
	}
	F = 1
g:
	if F == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	aZ = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 42, 3, d, aZ, aZ, aZ, 9083797, j+32)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
ai:
	dW = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32))(m, b3)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	r = g
	s = e
	G = k
G:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+52)))
	if dY&64 != 0 {
		ap = H
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if 249 < dZ-d0 {
		ap = H
		goto I
	}
	m.StepsLeft = b - 1
	d1 = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = d3
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cg = cf - 47
	if cg != 0 {
		goto aj
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if d4 == 62 {
		o = r
		p = s
		goto c
	}
ak:
	ch = 0
	l = ap
	a6 = a5
	ci = cf
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ch
	a7 = a6
	a8 = a6
	a9 = ci
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = a9 & 255
	if ba == 32 {
		goto o
	}
	if 2 <= uint32((a9-9)&255) {
		goto an
	}
	if ba != 10 {
		goto o
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cj
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = d5 + cj
ao:
	cs = I + 1
	if cs < I {
		goto ap
	}
	be = cs
aq:
	ct = 1
	bf = a8 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cu != 0 {
		I = be
		a7 = a7 + ct
		a8 = bf
		a9 = cu
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bf
	m.StepsLeft = b - 1
	el = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	ch = be
	l = cv
	a6 = cw
	ci = en
	goto al
ar:
	if base.B2i32(Q == 13)|base.B2i32(uint32((Q-9)&255) < 2) != 0 {
		goto m
	}
	if uint32(Q) < 32 {
		o = g
		p = e
		goto c
	}
	goto m
V:
	if bp != 15 {
		goto ar
	}
	o = g
	p = e
	goto c
aa:
	bs = bq
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = bs
	T = bt
	aw = bt
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U == 32 {
		goto p
	}
	if 2 <= uint32((U-9)&255) {
		goto au
	}
	if U != 10 {
		goto p
	}
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bu
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c7 + bu
av:
	b1 = S + 1
	if b1 < S {
		goto aw
	}
	aT = b1
ax:
	b2 = 1
	aU = T + b2
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dM != 0 {
		S = aT
		T = aU
		aw = aw + b2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aU
	m.StepsLeft = b - 1
	dN = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bs = aT
	goto as
p:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dL + 1
	goto av
ay:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	if S < 5 {
		V = h
		goto q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if c8&64 != 0 {
		V = h
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < c9-aw {
		V = h
		goto q
	}
	m.StepsLeft = b - 1
	da = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = dc
q:
	dd = *(*int32)(unsafe.Add(a, uint32(V)+16))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if de == 61 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = d
	aS = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 41, 3, d, aS, aS, aS, 9073297, R+-16)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto F
au:
	if U != 13 {
		goto ay
	}
	goto p
az:
	m.StepsLeft = b - 1
	Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bv = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = bv
	X = bw
	ax = bw
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == 32 {
		goto r
	}
	if 2 <= uint32((Y-9)&255) {
		goto aC
	}
	if Y != 10 {
		goto r
	}
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bx
	dg = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dg + bx
aD:
	bZ = W + 1
	if bZ < W {
		goto aE
	}
	aQ = bZ
aF:
	b0 = 1
	aR = X + b0
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dH != 0 {
		W = aQ
		X = aR
		ax = ax + b0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aR
	m.StepsLeft = b - 1
	dI = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bv = aQ
	goto aA
r:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dG + 1
	goto aD
aG:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	if W < 5 {
		Z = i
		goto s
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if dh&64 != 0 {
		Z = i
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if 249 < di-ax {
		Z = i
		goto s
	}
	m.StepsLeft = b - 1
	dj = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = dl
s:
	if Z != 0 {
		goto aH
	}
	c = 0
aI:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if do == 0 {
		goto t
	}
	by = 8668622
	if d == by {
		goto aJ
	}
	if d == 0 {
		goto aK
	}
	ay = d
	az = by
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bz != dp {
		goto aM
	}
	bA = 1
	if bz != 0 {
		ay = ay + bA
		az = az + bA
		goto aL
	}
	ab = 1
u:
	if ab == 0 {
		goto t
	}
	bB = 0
	if c == bB {
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bC - 73 {
	case 0:
		goto aN
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto aO
	default:
	}
	bD = bC - 105
	if bD == 0 {
		goto aP
	}
	if bD == 15 {
		goto aQ
	}
e:
	aB = bB
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = aB + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	if uint32((ac&223-65)&255) < 26 {
		aB = z
		goto aR
	}
	aC = z - 1
	if 4 <= aC {
		goto aS
	}
	if aC < 2 {
		goto b
	}
	A = 1
	if ac == 0 {
		x = A
		goto d
	}
	if ac != 45 {
		goto b
	}
	ad = c + z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32((aD-48)&255) < 10 {
		goto aT
	}
	if uint32((aD&223-65)&255) <= 25 {
		goto aU
	}
	q = ad
	v = aD
aV:
	bH = q - c
	bI = bH - z
	switch bI - 2 {
	case 0:
		ag = q
		D = v
		goto v
	default:
	case 2:
		C = q
		aG = v
		goto aW
	}
	if uint32(bI-5) < 4 {
		E = v
		goto w
	}
	if bH-3 != z {
		goto b
	}
	if v == 0 {
		x = A
		goto d
	}
	if v != 45 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((du-48)&255) < 10 {
		goto aX
	}
	aF = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 1
	B = aF + bJ
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aF+q+bJ))))
	if uint32((ae&223-65)&255) < 26 {
		aF = B
		goto aY
	}
	bK = B + q
	if B == 3 {
		ag = bK
		D = ae
		goto v
	}
	if uint32(B-6) < 4 {
		E = ae
		goto w
	}
	if B != 5 {
		goto b
	}
	C = bK
	aG = ae
aW:
	if aG == 0 {
		x = A
		goto d
	}
	if aG != 45 {
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32((dv-48)&255) < 10 {
		goto aZ
	}
	aH = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 1
	af = aH + bL
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+C+bL))))
	if uint32((aI&223-65)&255) < 26 {
		aH = af
		goto a0
	}
	if uint32(af-6) < 4 {
		E = aI
		goto w
	}
	if af != 3 {
		goto b
	}
	ag = af + C
	D = aI
v:
	if D == 0 {
		x = A
		goto d
	}
	if D != 45 {
		goto b
	}
	aJ = A
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = aJ + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ag+aJ))))
	if uint32((bN&223-65)&255) < 26 {
		aJ = bM
		goto a1
	}
	if uint32(bM-11) < 4294967292 {
		x = 0
		goto d
	}
	E = bN
w:
	ah = base.B2i32(E == 0) | base.B2i32(E == 45)
x:
	if ah != 0 {
		goto t
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = c
	bO = 1
	m.StepsLeft = b - 1
	Fn12319(m, l0, bO, 98, bO, c, ai, ai, ai, 9075261, R+-32)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
t:
	bP = 8753739
	if d == bP {
		goto a2
	}
	if d == 0 {
		goto a3
	}
	aK = d
	aL = bP
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bQ != dA {
		goto a5
	}
	bR = 1
	if bQ != 0 {
		aK = aK + bR
		aL = aL + bR
		goto a4
	}
	aj = 1
y:
	if aj == 0 {
		goto z
	}
	bS = 8452766
	if c == bS {
		goto a6
	}
	if c == 0 {
		goto a7
	}
	aM = c
	aN = bS
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bT != dB {
		goto a9
	}
	bU = 1
	if bT != 0 {
		aM = aM + bU
		aN = aN + bU
		goto a8
	}
	ak = 1
A:
	if ak != 0 {
		goto ba
	}
	bV = 8675879
	if c == bV {
		goto bb
	}
	if c == 0 {
		goto bc
	}
	aO = c
	aP = bV
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bW != dD {
		goto be
	}
	bX = 1
	if bW != 0 {
		aO = aO + bX
		aP = aP + bX
		goto bd
	}
	al = 1
B:
	if al != 0 {
		goto bf
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	bY = 1
	m.StepsLeft = b - 1
	Fn12319(m, l0, bY, 102, bY, c, am, am, am, 9083441, R+-48)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(br))) = c
	goto F
aC:
	if Y != 13 {
		goto aG
	}
	goto r
aH:
	aa = 0
	m.StepsLeft = b - 1
	dm = Fn12260(m, l0, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	c = dm
	goto aI
aJ:
	ab = 1
	goto u
aK:
	ab = 0
	goto u
aM:
	ab = 0
	goto u
d:
	ah = x
	goto x
b:
	x = 0
	goto d
h:
	aA = c + 2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32((bE&223-65)&255) < 26 {
		aA = aA + 1
		goto bg
	}
	ah = base.B2i32(bE == 0)
	goto x
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dt != 45 {
		goto e
	}
	goto h
aO:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ds == 45 {
		goto h
	}
	goto e
aQ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dr != 45 {
		goto e
	}
	goto h
aN:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dq != 45 {
		goto e
	}
	goto h
aS:
	ah = base.B2i32(ac == 0) & base.B2i32(uint32(aC) < 9)
	goto x
C:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if 9 < uint32((dw-48)&255) {
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if 9 < uint32((dx-48)&255) {
		goto b
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	ag = w + 3
	D = dy
	goto v
aT:
	w = ad
	goto C
aU:
	bF = ad
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = bF + 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if uint32((bG&223-65)&255) < 26 {
		bF = aE
		goto bh
	}
	q = aE
	v = bG
	goto aV
aX:
	w = q + 1
	goto C
aZ:
	w = C + 1
	goto C
a2:
	aj = 1
	goto y
a3:
	aj = 0
	goto y
a5:
	aj = 0
	goto y
a6:
	ak = 1
	goto A
a7:
	ak = 0
	goto A
a9:
	ak = 0
	goto A
ba:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	goto z
bb:
	al = 1
	goto B
bc:
	al = 0
	goto B
be:
	al = 0
	goto B
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 1
	goto z
aE:
	aQ = 2147483647
	goto aF
aw:
	aT = 2147483647
	goto ax
H:
	if k < e+4 {
		goto bi
	}
	ao = g
	cd = k
bj:
	a2 = 2
	a3 = ao + e<<(uint(a2)%32)
	*(*int32)(unsafe.Add(a, uint32(a3))) = d
	dU = *(*int32)(unsafe.Add(a, uint32(j)+44))
	ce = e + a2
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(ao+ce<<(uint(a2)%32)))) = a4
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = dU
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a4
	r = ao
	s = ce
	G = cd
	goto G
ac:
	F = 1
	goto g
ad:
	F = 0
	goto g
ae:
	F = 0
	goto g
ag:
	F = 0
	goto g
ah:
	b7 = b4 + 2
	if b7 < e {
		aV = aV + 8
		b4 = b7
		goto ab
	}
	goto H
J:
	m.StepsLeft = b - 1
	Fn12317(m, l0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto ai
bi:
	if k <= 0 {
		goto bk
	}
	if 99999999 < uint32(k) {
		goto J
	}
	b8 = 100000000
	b9 = 1
	ca = int32(uint32(k+b9) >> (uint(b9) % 32))
	if uint32(b8-ca) < uint32(k) {
		goto bl
	}
	cb = ca + k
bm:
	a0 = cb
bn:
	dS = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	a1 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, g, a0<<3)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if a1 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = a1
	cc = a0 << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = cc
	ao = a1
	cd = cc
	goto bj
bk:
	a0 = 11
	goto bn
bl:
	cb = b8
	goto bm
aj:
	if cg != 15 {
		goto ak
	}
	o = r
	p = s
	goto c
o:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ek + 1
	goto ao
bo:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a8
	if 5 <= I {
		goto bp
	}
	if I != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 9075572
	aq = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 65, 3, aq, aq, aq, aq, 8534156, j+16)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
i:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	if cl&64 != 0 {
		goto bq
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if bb == 0 {
		goto K
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ar = eb - ec
	if uint32(ar) < 81 {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	bc = Fn12133(m, ed, ar-80)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto br
	}
	cp = ar
bs:
	ee = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	Fn12145(m, ee, y, cp)
	a = m.M
	b = m.StepsLeft
K:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ef = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	bd = cq
	cr = ef
bt:
	if cr&64 != 0 {
		g = r
		e = s
		k = G
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if 249 < eg-eh {
		g = r
		e = s
		k = G
		goto l
	}
	m.StepsLeft = b - 1
	ei = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g = r
	e = s
	k = G
	goto l
an:
	if ba != 13 {
		goto bo
	}
	goto o
bp:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if d6&64 != 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if 249 < d7-a7 {
		goto i
	}
	m.StepsLeft = b - 1
	d8 = Fn12324(m, l0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto i
bq:
	bd = ck
	cr = cl
	goto bt
br:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+36))
	cn = cm + bc
	if uint32(cn) < uint32(cm) {
		goto bu
	}
	co = cn
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = co
	cp = ar - bc
	goto bs
bu:
	co = -1
	goto bv
ap:
	be = 2147483647
	goto aq
W:
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32, int32, int32))(m, cy, t, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	K = t
	goto f
Y:
	eq = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[eq].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto Z
S:
	bi = 2147483647
	goto T
}
func Fn12857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, am, aK, aL, aM, z, i, k, aN, aO, aP, aQ, aR, aS, s int32
	var D, E, F, aT, aU, aV, aW, aX, aY, t, G, H, I, aZ, an, j int32
	var l, a0, a1, a2, a3, a4, a5, u, J, K, L, a6, a7, a8, a9, ba int32
	var bb, v, N, O, P, bc, ao, bd, ap, aq, ar, as, Q, be, n, p int32
	var R, at, S, T, au, U, av, V, W, bf, bg, bh, bi, bj, A, aw int32
	var bk, o, ax, ay, q, X, az, Y, Z, aA, aa, aB, ab, bl, bm, B int32
	var aC, r, bn, bo, bp, aD, bq, aE, aF, aG, f, br, aH, bs, bt, bu int32
	var bv, bw, bx, w, ac, ad, ae, by, af, bz, bA, bB, bC, bD, x, ag int32
	var ah, ai, bE, bF, bG, C, h, aI, bH, bI, bJ, bK, bL, y, aj, ak int32
	var al, bM, bN, d, e, aJ int32
	if l1 != 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = c
	return
q:
	b = l1
	g = 0
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	switch am {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 11, 13:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		goto w
	}
	ap = am
x:
	if ap == 7 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn12857(m, l0, aq, b)
	a = m.M
	c = m.StepsLeft
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar != 0 {
		goto y
	}
z:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 4 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = Q
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if be != 0 {
		goto C
	}
	p = n
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	at = 10
	if uint32(at) <= uint32(R-at) {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		goto c
	}
	T = S
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = p
	au = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if au != 0 {
		T = au
		goto E
	}
	p = S
	goto h
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aJ != 0 {
		b = aJ
		g = e
		goto s
	}
	goto r
b:
	if as&-2 != 18 {
		f = b
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto F
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if bn != 0 {
		f = b
		goto d
	}
	if l2|g == 0 {
		C = b
		goto i
	}
	if g == 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = bq
	aE = r
	aF = g
	aG = r
H:
	*(*int32)(unsafe.Add(a, uint32(aF)+32)) = aE
	f = aG
d:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	switch br {
	case 0:
		h = f
		goto j
	case 1:
		goto I
	case 2:
		goto J
	default:
		d = f
		e = f
		goto a
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if aw == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = aw
	ax = A
	ay = A + 32
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bk != 0 {
		goto l
	}
	q = o
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	az = 10
	if uint32(az) <= uint32(X-az) {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if Y == 0 {
		goto e
	}
	Z = Y
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = q
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aA != 0 {
		Z = aA
		goto M
	}
	q = Y
	goto m
N:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bj
	d = b
	e = s
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bi
	d = b
	e = t
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bh
	d = b
	e = u
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bg
	d = b
	e = v
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(an-15) < 2 {
		goto S
	}
	switch an - 10 {
	case 0:
		goto T
	default:
		d = b
		e = b
		goto a
	case 8, 9:
		goto U
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto V
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(z) {
		goto W
	}
	if z != 10 {
		goto X
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto Y
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN == 17 {
		goto aa
	}
	d = b
	e = b
	goto a
v:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if aK != 65533 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
		aL = 65533
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aL)
		aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
		m.StepsLeft = c - 1
		Fn12857(m, l0, aM, b)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		d = b
		e = g
		goto a
	}
	d = b
	e = g
	goto a
V:
	d = b
	e = b
	goto a
W:
	d = b
	e = b
	goto a
aa:
	if g != 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if i == aV {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if i == aX {
		goto ad
	}
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if G == t {
		d = b
		e = t
		goto a
	}
	if i == G {
		goto O
	}
	H = G
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if I == 0 {
		d = b
		e = t
		goto a
	}
	if i != I {
		H = I
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = aZ
	d = b
	e = t
	goto a
af:
	if g != 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == aP {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == aR {
		goto ai
	}
	s = 0
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if D == s {
		d = b
		e = s
		goto a
	}
	if b == D {
		goto N
	}
	E = D
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if F == 0 {
		d = b
		e = s
		goto a
	}
	if b != F {
		E = F
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = aT
	d = b
	e = s
	goto a
X:
	if z == 17 {
		goto af
	}
	if int32(1)<<(uint(z)%32)&885504 == 0 {
		d = b
		e = b
		goto a
	}
	goto f
Y:
	d = b
	e = b
	goto a
Z:
	d = b
	e = b
	goto a
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	d = b
	e = g
	goto a
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aQ
	d = b
	e = 0
	goto a
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aS
	d = b
	e = 0
	goto a
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aU
	d = b
	e = g
	goto a
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = aW
	d = b
	e = 0
	goto a
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aY
	d = b
	e = 0
	goto a
R:
	d = b
	e = b
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = c
	return
ak:
	if g != 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if j == a8 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if j == ba {
		goto an
	}
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if N == v {
		d = b
		e = v
		goto a
	}
	if j == N {
		goto Q
	}
	O = N
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if P == 0 {
		d = b
		e = v
		goto a
	}
	if j != P {
		O = P
		goto ao
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = bc
	d = b
	e = v
	goto a
U:
	if g != 0 {
		goto ap
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == a2 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == a4 {
		goto ar
	}
	u = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if J == u {
		d = b
		e = u
		goto a
	}
	if b == J {
		goto P
	}
	K = J
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if L == 0 {
		d = b
		e = u
		goto a
	}
	if b != L {
		K = L
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = a6
	d = b
	e = u
	goto a
T:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		d = b
		e = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if l == 0 {
		d = b
		e = b
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a0&-2 == 18 {
		goto ak
	}
	d = b
	e = b
	goto a
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a1
	d = b
	e = g
	goto a
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = a3
	d = b
	e = 0
	goto a
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a5
	d = b
	e = 0
	goto a
al:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a7
	d = b
	e = g
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = a9
	d = b
	e = 0
	goto a
an:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = bb
	d = b
	e = 0
	goto a
w:
	m.StepsLeft = c - 1
	Fn12857(m, l0, ao, b)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bd
	goto x
y:
	m.StepsLeft = c - 1
	Fn12857(m, l0, ar, b)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	d = b
	e = b
	goto a
C:
	A = Q
	goto k
at:
	W = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bf
	if W != 0 {
		n = W
		goto B
	}
	goto b
c:
	if p == n {
		goto n
	}
	U = p
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if av != 0 {
		p = av
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if V == 0 {
		goto n
	}
	if V != n {
		U = V
		goto au
	}
n:
	goto at
D:
	if 8 < uint32(R) {
		goto c
	}
	if int32(1)<<(uint(R)%32)&505 != 0 {
		A = n
		goto k
	}
	goto c
o:
	aC = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aC != 0 {
		o = aC
		ax = B
		ay = B + 32
		goto K
	}
	goto b
l:
	B = o
	goto o
av:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bm
	B = ax
	goto o
e:
	if q == o {
		goto p
	}
	aa = q
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if aB != 0 {
		q = aB
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if ab == 0 {
		goto p
	}
	if ab != o {
		aa = ab
		goto aw
	}
p:
	goto av
L:
	if 8 < uint32(X) {
		goto e
	}
	if int32(1)<<(uint(X)%32)&505 != 0 {
		goto l
	}
	goto e
j:
	if l2 == 0 {
		goto ax
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aI-15) < 2 {
		goto ay
	}
	if 2 < uint32(aI-17) {
		goto az
	}
	if g != 0 {
		goto aA
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if h == bI {
		goto aB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if h == bK {
		goto aC
	}
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aj == y {
		d = h
		e = y
		goto a
	}
	if h != aj {
		goto aD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bN
	d = h
	e = y
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	d = C
	e = C
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	h = b
	goto j
G:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bo == r {
		f = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = bp
	aF = aD
	aG = aD
	goto H
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bG
	d = f
	e = x
	goto a
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bF
	d = f
	e = w
	goto a
I:
	if l2 == 0 {
		d = f
		e = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(af) {
		d = f
		e = f
		goto a
	}
	if af != 17 {
		goto aG
	}
	if g != 0 {
		goto aH
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if f == bA {
		goto aI
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if f == bC {
		goto aJ
	}
	x = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ag == x {
		d = f
		e = x
		goto a
	}
	if f == ag {
		goto aE
	}
	ah = ag
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if ai == 0 {
		d = f
		e = x
		goto a
	}
	if f != ai {
		ah = ai
		goto aK
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = bE
	d = f
	e = x
	goto a
J:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aH == 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bs != 1 {
		goto aM
	}
	if g != 0 {
		goto aN
	}
	if l2 == 0 {
		C = f
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if f == bu {
		goto aO
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if f == bw {
		goto aP
	}
	w = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ac == w {
		d = f
		e = w
		goto a
	}
	if f == ac {
		goto aF
	}
	ad = ac
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if ae == 0 {
		d = f
		e = w
		goto a
	}
	if f != ae {
		ad = ae
		goto aQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = by
	d = f
	e = w
	goto a
aL:
	d = f
	e = f
	goto a
aM:
	d = f
	e = f
	goto a
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bt
	d = f
	e = g
	goto a
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bv
	d = f
	e = 0
	goto a
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bx
	d = f
	e = 0
	goto a
aG:
	if int32(1)<<(uint(af)%32)&885504 != 0 {
		goto f
	}
	d = f
	e = f
	goto a
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bz
	d = f
	e = g
	goto a
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bB
	d = f
	e = 0
	goto a
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bD
	d = f
	e = 0
	goto a
ax:
	d = h
	e = h
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = c
	return
az:
	d = h
	e = h
	goto a
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bH
	d = h
	e = g
	goto a
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bJ
	d = h
	e = 0
	goto a
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bL
	d = h
	e = 0
	goto a
aD:
	ak = aj
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if al == 0 {
		d = h
		e = y
		goto a
	}
	if h != al {
		ak = al
		goto aR
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = bM
	d = h
	e = y
	goto a
}
func Fn12904(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, bt, bu, A, al, B, am, bv, bw, i, C, D, E, an, bx int32
	var ao, j, p, F, ap, by, bz, bA, bB, bC, bD, aq, bE, bF, G, ar int32
	var bG, bH, g, bI, h, bJ, as, H, I, at, bK, au, k, av, bL, bM int32
	var aw, bN, bO, l, J, K, bP, ax, q, bQ, ay, az, aA, bR, bS, aB int32
	var bT, n, L, N, bU, aC, r, bV, aD, aE, s, aF, bW, bX, O, P int32
	var bY, bZ, aG, b0, aH, Q, aI, aJ, b1, t, aK, b2, aL, aM, b3, b4 int32
	var aN, b5, b6, aO, b7, R, aP, aQ, aR, b8, aS, aT, b9, aU, ca, u int32
	var f, cb, S, cc, v, cd, aV, aW, w, aX, ce, aY, T, U, cf, cg int32
	var aZ, ch, a0, a1, a2, ci, V, a3, cj, x, ck, cl, a4, a5, W, a6 int32
	var cm, a7, cn, X, co, a8, cp, cq, cr, cs, ct, cu, a9, Y, cv, cw int32
	var ba, bb, Z, cx, cy, bc, bd, aa, cz, ab, cA, cB, y, be, ac, cC int32
	var bf, o, ad, bg, ae, af, ag, cD, bh, ah, cE, cF, bi, cG, cH, ai int32
	var bj, bk, aj, bl, bm, cI, z, bn, cJ, bo, bp, cK, cL, bq, cM, cN int32
	var br, cO, ak, bs, d int32
	e = 0
	c = l1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bt {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 3:
		goto c
	case 5:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 10, 18:
		goto x
	case 11, 13:
		goto y
	case 14:
		goto z
	case 15:
		goto g
	case 16:
		goto A
	case 17:
		goto B
	}
d:
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return d
c:
	d = 0
	goto b
g:
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ac == y {
		d = y
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cC == 0 {
		d = y
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf | 1
	ad = ac
	ae = y
	ag = be
	o = ad
	bg = ae
	af = ag
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == o {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if o == cD {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh != 0 {
		goto D
	}
	ai = af
E:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bj != 0 {
		ad = bj
		ae = o
		ag = ai
		o = ad
		bg = ae
		af = ag
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bk <= 0 {
		goto c
	}
	aj = 20
	bl = 0
	bm = bk
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = cI + aj
	bn = z - 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cJ&1 != 0 {
		goto G
	}
	ak = bm
H:
	bs = bl + 1
	if bs < ak {
		aj = aj + 24
		bl = bs
		bm = ak
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto c
l:
	m.StepsLeft = b - 1
	Fn12883(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
I:
	ab = 0
	m.StepsLeft = b - 1
	Fn12866(m, l0, 6, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = 0
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = 0
	goto c
J:
	aa = 0
	m.StepsLeft = b - 1
	Fn12866(m, l0, 7, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto d
y:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bd != 0 {
		c = bd
		goto r
	}
	goto J
x:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bb == 0 {
		d = e
		goto b
	}
	Z = bb
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cx = Fn12904(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto L
	}
	goto d
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a9 == 0 {
		d = e
		goto b
	}
	Y = a9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cv = Fn12904(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto N
	}
	goto d
z:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	X = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if X == 0 {
		d = e
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if co == 0 {
		d = e
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8 | 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cq = Fn12904(m, l0, cp)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8
	if cq != 0 {
		goto O
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < cu {
		goto l
	}
	d = e
	goto b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a5 == 0 {
		goto g
	}
	W = a5
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a6 = Fn12904(m, l0, W)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if a6 != 0 {
		d = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if a7 != 0 {
		W = a7
		goto P
	}
	goto g
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	aT = Fn12616(m, aS)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aT == 0 {
		goto Q
	}
	u = aT
R:
	f = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch cb {
	case 0:
		goto S
	default:
	case 9, 10, 13, 32:
		goto T
	}
	f = f + 1
	goto i
B:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s | 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aF == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	O = aF
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	P = Fn12904(m, l0, O)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if P == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = bX
	aG = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if aG != 0 {
		O = aG
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	if s&1 != 0 {
		d = P
		goto b
	}
	m.StepsLeft = b - 1
	Fn12869(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	aB = Fn12905(m, l0, bR, c, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aB != 0 {
		d = aB
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if L == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if N == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bU = Fn26283(m, L)
	a = m.M
	b = m.StepsLeft
	aC = bU + L
	if N != aC {
		goto V
	}
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aE
	m.StepsLeft = b
	return aE
v:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == C {
		goto X
	}
	if i == 0 {
		goto Y
	}
	if C == 0 {
		goto Z
	}
	D = i
	E = C
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if an != bx {
		goto ab
	}
	ao = 1
	if an != 0 {
		D = D + ao
		E = E + ao
		goto aa
	}
	j = 1
e:
	if j != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	g = Fn12841(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn12841(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = 0
	if base.B2i32(g == 0)|base.B2i32(h == as) == as {
		goto ad
	}
	if g == 0 {
		aw = e
		goto ae
	}
	av = e
af:
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aw = av
ae:
	if h != 0 {
		goto ag
	}
ah:
	if aw != 0 {
		goto j
	}
	goto d
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if A == 0 {
		d = e
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if al == 0 {
		d = e
		goto b
	}
	B = A + 1
	am = al
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch am & 255 {
	case 0:
		d = e
		goto b
	default:
		goto d
	case 9, 10, 13, 32:
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	B = B + 1
	am = bv
	goto ai
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if J == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if K == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bP = Fn26283(m, J)
	a = m.M
	b = m.StepsLeft
	ax = bP + J
	if K != ax {
		goto aj
	}
ak:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = az
	m.StepsLeft = b
	return az
X:
	j = 1
	goto e
Y:
	j = 0
	goto e
Z:
	j = 0
	goto e
ab:
	j = 0
	goto e
al:
	if aq != 1 {
		d = -1
		goto b
	}
	goto j
ac:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F == 0 {
		G = p
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ap == 0 {
		G = p
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, by, p, bz, bA, bB, i, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 <= aq {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = bF
p:
	ar = 0
	m.StepsLeft = b - 1
	Fn12866(m, l0, 5, G, ar, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
ad:
	if g == h {
		goto am
	}
	if g == 0 {
		goto an
	}
	if h == 0 {
		goto ao
	}
	H = g
	I = h
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if at != bK {
		goto aq
	}
	au = 1
	if at != 0 {
		H = H + au
		I = I + au
		goto ap
	}
	k = 1
f:
	av = base.B2i32(k != 0)
	goto af
am:
	k = 1
	goto f
an:
	k = 0
	goto f
ao:
	k = 0
	goto f
aq:
	k = 0
	goto f
ag:
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ah
ar:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	goto c
aj:
	q = ax
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bQ != 0 {
		goto ar
	}
	ay = q + 1
	if ay != K {
		q = ay
		goto as
	}
	goto ak
at:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	goto c
V:
	r = aC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bV != 0 {
		goto at
	}
	aD = r + 1
	if aD != N {
		r = aD
		goto au
	}
	goto W
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH <= 0 {
		goto c
	}
	Q = 20
	aI = 0
	aJ = aH
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = b1 + Q
	aK = t - 16
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if b2&1 != 0 {
		goto aw
	}
	R = aJ
ax:
	aP = aI + 1
	if aP < R {
		Q = Q + 24
		aI = aP
		aJ = R
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto c
aw:
	aL = t - 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != 0 {
		goto aA
	}
aB:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aO
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = b7
	goto ax
ay:
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto az
aA:
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aB
Q:
	m.StepsLeft = b - 1
	aU = Fn12616(m, 9104265)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aU == 0 {
		goto I
	}
	u = aU
	goto R
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = f
	w = u
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = w + 1
	if f == w {
		goto aD
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ce == 0 {
		w = aX
		goto aC
	}
aD:
	aY = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = aY
	if aQ != 0 {
		goto aE
	}
	V = aY
	a3 = f
aF:
	if a3 == V {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn12866(m, l0, 8, V, 0, 1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	x = -1
k:
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[ck].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = aS
	m.StepsLeft = b
	return x
T:
	S = f
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cc)
	v = S + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aV = cd - 9
	if 23 < uint32(aV) {
		f = v
		goto i
	}
	if int32(1)<<(uint(aV)%32)&8388627 != 0 {
		S = v
		goto aH
	}
	f = v
	goto i
aE:
	T = aQ
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if cf == cg {
		goto aJ
	}
aK:
	m.StepsLeft = b - 1
	aZ = Fn12904(m, l0, T)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aZ != 0 {
		x = aZ
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if a0 != 0 {
		T = a0
		goto aI
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if a2 == 0 {
		goto aL
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	V = a2
	a3 = ci
	goto aF
aJ:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 0
	goto aK
aL:
	x = 0
	goto k
aG:
	x = 0
	goto k
O:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = X
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ct <= 0 {
		d = e
		goto b
	}
	goto l
N:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if ba != 0 {
		Y = ba
		goto M
	}
	d = e
	goto b
L:
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if bc != 0 {
		Z = bc
		goto K
	}
	d = e
	goto b
D:
	ah = bh
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cE = Fn12904(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto aN
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = o
	goto h
aO:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ai = cH
	goto E
aN:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if bi != 0 {
		ah = bi
		goto aM
	}
	goto aO
G:
	bo = z - 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if bq != 0 {
		goto aR
	}
q:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = br
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = cO
	goto H
aP:
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32))(m, bp)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aQ
aR:
	cM = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn12905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, e, g, c, j, o, A, B, C, D, E, F, G, H, I int32
	var k, J, p, K, q, r, L, N, O, P, Q, s, h, R, t, S int32
	var T, U, V, W, X, Y, u, i, v, w, l, Z, aa, ab, f, x int32
	var y, ac, ad, d int32
	var ae int64
	n = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	g = -1
	if l2 == n {
		d = g
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if c == 0 {
		d = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto f
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = 0
	m.StepsLeft = b - 1
	Fn12866(m, l0, 2, J, p, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		d = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == 0 {
		d = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, L, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = g
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
h:
	switch k - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	Fn12866(m, l0, 3, P, l1, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y == 0 {
		d = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, ac, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = f
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if o == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 6 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	D = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, B, C, l1, e+12, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
k:
	if 0 <= k {
		goto h
	}
	goto g
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	H = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, F, G, l1, 0, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		k = H
		goto k
	}
a:
	m.StepsLeft = b
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto e
	}
	h = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R != 6 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != 0 {
		goto m
	}
	i = 0
n:
	if i == 0 {
		goto o
	}
p:
	if i != 0 {
		f = i
		goto c
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ae = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	m.StepsLeft = b - 1
	Z = Fn12904(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = ae
	f = Z
	goto c
j:
	m.StepsLeft = b - 1
	Fn12866(m, l0, 4, l1, 0, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 2
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	X = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, S, T, U, V, l1, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto r
	}
	u = 0
s:
	i = u
	goto n
r:
	u = -1
	goto s
o:
	v = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if v != 0 {
		h = v
		goto l
	}
	goto p
q:
	f = 0
	goto c
}
func Fn13626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var at, i, au, D, v, E, F, av, aw, G, H, ax, ay, az, I, p int32
	var q, w, J, K, L, aA, r, N, aB, s, O, aC, P, Q, R, S int32
	var T, n, x, y, U, aD, aE, o, aF, V, W, X, Y, z, Z, A int32
	var aa, aG, g, aH, ab, aI, t, aJ, ac, ad, ae, af, B, aK, ag, aL int32
	var h, j, a, b, ah, f, ai, aj, ak, k, u, C, al, am, aM, an int32
	var aN, aO, aP, l, ao, ap, aq, ar, as, e int32
	at = m.G0
	i = at - 16
	m.G0 = i
	au = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+44)))
	if au&4 == 0 {
		goto d
	}
	if uint32(l1-12593) <= 50 {
		goto m
	}
	v = l1 - 44032
	if 11171 < uint32(v) {
		goto d
	}
	E = 65535
	F = v & E
	av = base.I32_div_u_s(F, int32(588))
	aw = int32(*(*uint8)(unsafe.Add(c, uint32(av)+uint32(_consts[37]))))
	G = 28
	H = base.I32_div_u_s(F, G)
	ax = base.I32_rem_u_s(H, int32(21))
	ay = int32(*(*int8)(unsafe.Add(c, uint32(ax)+uint32(_consts[38]))))
	az = int32(*(*int8)(unsafe.Add(c, uint32((v-H*G)&E)+uint32(_consts[39]))))
	I = aw<<10 | ay<<5 | az | 32768
	p = I
	q = int32(uint32(I) >> 8)
n:
	if 0 <= base.I32_extend8_s(q) {
		goto f
	}
	w = int32(uint32(q)>>2) & 31
	if uint32(w-21) < 4294967276 {
		goto d
	}
	J = 1
	K = int32(uint32(p&224|q<<8) >> 5)
	L = 0
	if base.B2i32(J<<(uint(K)%32)&1023212796 == L)|base.B2i32(J<<(uint(p)%32)&1073479678 == L) != 0 {
		goto d
	}
	if w != 1 {
		goto o
	}
	r = i + 4
p:
	N = K & 31
	if N != 2 {
		goto q
	}
	s = r
r:
	O = p & 31
	if O != 1 {
		goto s
	}
	P = s
t:
	Q = i + 4
	R = P - Q
	if R == -4 {
		goto d
	}
	S = R >> 2
	if 0 < S {
		goto u
	}
	X = l2
v:
	e = X - l2
b:
	m.G0 = i + 16
	m.StepsLeft = d
	return e
h:
	*(*int32)(unsafe.Add(c, uint32(l0)+52)) = Z
	e = -2
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 12294 {
		z = 0
		goto i
	}
	if l1 == 12534 {
		goto w
	}
	if 20991 < uint32(l1-19968) {
		goto j
	}
	Y = int32(*(*int16)(unsafe.Add(c, uint32(l1<<1)+uint32(_consts[40]))))
	if Y < 0 {
		goto g
	}
	z = Y
i:
	Z = *(*int32)(unsafe.Add(c, uint32(l0)+52))
	A = z<<1 + 24907584
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if l3 == 0 {
		goto h
	}
	aa = int32(*(*int16)(unsafe.Add(c, uint32(A))))
	aG = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	m.StepsLeft = d - 1
	g = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, aa&32767+12288, l3)
	c = m.M
	d = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	if g < 0 {
		goto y
	}
	if uint32(l3) < uint32(g) {
		goto f
	}
	if l3 == g {
		goto h
	}
	ab = l3 - g
	aI = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	m.StepsLeft = d - 1
	t = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2+g, 12350, ab)
	c = m.M
	d = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	if t < 0 {
		ac = t
		goto k
	}
	if uint32(ab) < uint32(t) {
		goto f
	}
	e = g + t
	goto b
m:
	D = int32(*(*uint16)(unsafe.Add(c, uint32(l1<<1)+uint32(_consts[41]))))
	p = D
	q = int32(uint32(D) >> 8)
	goto n
o:
	aA = int32(*(*uint8)(unsafe.Add(c, uint32(w)+uint32(_consts[42]))))
	*(*int32)(unsafe.Add(c, uint32(i)+4)) = aA + 12592
	r = i + 8
	goto p
q:
	aB = int32(*(*uint8)(unsafe.Add(c, uint32(N)+uint32(_consts[43]))))
	*(*int32)(unsafe.Add(c, uint32(r))) = aB + 12592
	s = r + 4
	goto r
s:
	aC = int32(*(*uint8)(unsafe.Add(c, uint32(O)+uint32(_consts[44]))))
	*(*int32)(unsafe.Add(c, uint32(s))) = aC + 12592
	P = s + 4
	goto t
z:
	*(*int32)(unsafe.Add(c, uint32(l0)+52)) = T
	if o != -1 {
		e = -2
		goto b
	}
	goto d
u:
	T = *(*int32)(unsafe.Add(c, uint32(l0)+52))
	n = l3
	x = l2
	y = Q
	U = S
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if n == 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(c, uint32(y)))
	aE = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	m.StepsLeft = d - 1
	o = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, aD, n)
	c = m.M
	d = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	if o < 0 {
		goto z
	}
	if uint32(n) < uint32(o) {
		goto f
	}
	V = o + x
	W = U - 1
	if W != 0 {
		n = n - o
		x = V
		y = y + 4
		U = W
		goto A
	}
	X = V
	goto v
B:
	*(*int32)(unsafe.Add(c, uint32(l0)+52)) = T
	e = -2
	goto b
e:
	m.StepsLeft = d
	return 0
c:
	ai = f << 2
	aj = *(*int32)(unsafe.Add(c, uint32(ai)+uint32(_consts[45])))
	if aj != 0 {
		goto C
	}
	aq = l2
D:
	e = aq - l2
	goto b
E:
	f = 2131
	goto c
a:
	ah = int32(*(*int16)(unsafe.Add(c, uint32(b+(a+l1<<1)))))
	if 0 <= ah {
		f = ah
		goto c
	}
	e = -1
	goto b
g:
	h = l1 & -8
	if h == 536 {
		goto F
	}
	if uint32(l1-696) < 40 {
		goto G
	}
	if uint32(l1-976) < 48 {
		goto H
	}
	if l1 == 1415 {
		goto I
	}
	if h == 1520 {
		goto J
	}
	j = l1 & -16
	if j == 1648 {
		goto K
	}
	if l1 == 3635 {
		goto L
	}
	if uint32(l1-3760) < 48 {
		goto M
	}
	if j == 3952 {
		goto N
	}
	if uint32(l1-7680) < 160 {
		goto O
	}
	if h == 7920 {
		goto P
	}
	if uint32(l1+-8192) < 88 {
		goto Q
	}
	if h == 8360 {
		goto R
	}
	if uint32(l1-8448) < 216 {
		goto S
	}
	if uint32(l1-8720) < 96 {
		goto T
	}
	if uint32(l1-8896) < 48 {
		goto U
	}
	if uint32(l1-9216) < 240 {
		goto V
	}
	if l1&-64 == 9472 {
		goto W
	}
	if l1 == 9702 {
		goto X
	}
	if h == 9824 {
		goto Y
	}
	if l1 == 10084 {
		goto Z
	}
	if j == 10208 {
		goto aa
	}
	if j == 10624 {
		goto ab
	}
	if l1&-32 == 10720 {
		goto ac
	}
	if l1 == 10764 {
		goto ad
	}
	if h == 10864 {
		goto ae
	}
	if l1 == 11935 {
		goto af
	}
	if l1 == 12019 {
		goto E
	}
	if uint32(l1-12032) < 216 {
		goto ag
	}
	if uint32(l1-12288) < 248 {
		goto ah
	}
	if uint32(l1-12592) < 96 {
		goto ai
	}
	if uint32(l1-12784) < 528 {
		goto aj
	}
	if uint32(l1-63744) < 480 {
		goto ak
	}
	if uint32(l1-64256) < 80 {
		goto al
	}
	if uint32(l1-65096) < 40 {
		goto am
	}
	if uint32(l1-65280) < 240 {
		goto an
	}
	if l1&-1024 == 119808 {
		goto ao
	}
	if uint32(l1-126464) < 192 {
		goto ap
	}
	if uint32(l1-127232) < 80 {
		goto aq
	}
	if l1 == 127376 {
		goto ar
	}
	if uint32(l1-127488) < 88 {
		goto as
	}
	if j == 128144 {
		goto at
	}
	if l1 == 128420 {
		goto au
	}
	if uint32(l1-128512) < 72 {
		goto av
	}
	if h == 129288 {
		goto aw
	}
	if l1 == 129505 {
		goto ax
	}
	if j == 130032 {
		goto ay
	}
	if 544 <= uint32(l1-194560) {
		goto az
	}
	a = 24941584
	b = -389120
	goto a
j:
	if uint32(l1-8216) <= 2 {
		goto aA
	}
	if 344 <= uint32(l1-160) {
		goto g
	}
	a = 24931664
	b = -320
	goto a
w:
	z = 1
	goto i
k:
	*(*int32)(unsafe.Add(c, uint32(l0)+52)) = Z
	if ac != -1 {
		goto aB
	}
	if 0 <= aa {
		A = A + 2
		goto x
	}
	goto j
y:
	ac = g
	goto k
aB:
	e = -2
	goto b
aA:
	if l1 == 8218 {
		goto aC
	}
	ad = l1
aD:
	ae = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	if ae&2 != 0 {
		B = ad
		goto l
	}
	if ae&1 == 0 {
		B = 39
		goto l
	}
	if l1 == 8217 {
		goto aE
	}
	af = 96
aF:
	B = af
l:
	aK = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	m.StepsLeft = d - 1
	ag = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, B, l3)
	c = m.M
	d = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	if ag != -1 {
		e = ag
		goto b
	}
	goto g
aC:
	ad = 8216
	goto aD
aE:
	af = 180
	goto aF
F:
	a = 24932352
	b = -1072
	goto a
G:
	a = 24932368
	b = -1392
	goto a
H:
	a = 24932448
	b = -1952
	goto a
I:
	f = 654
	goto c
J:
	a = 24932544
	b = -3040
	goto a
K:
	a = 24932560
	b = -3296
	goto a
L:
	f = 678
	goto c
M:
	a = 24932592
	b = -7520
	goto a
N:
	a = 24932688
	b = -7904
	goto a
O:
	a = 24932720
	b = -15360
	goto a
P:
	a = 24933040
	b = -15840
	goto a
Q:
	a = 24933056
	b = -16384
	goto a
R:
	a = 24933232
	b = -16720
	goto a
S:
	a = 24933248
	b = -16896
	goto a
T:
	a = 24933680
	b = -17440
	goto a
U:
	a = 24933872
	b = -17792
	goto a
V:
	a = 24933968
	b = -18432
	goto a
W:
	a = 24934448
	b = -18944
	goto a
X:
	f = 2027
	goto c
Y:
	a = 24934576
	b = -19648
	goto a
Z:
	f = 2037
	goto c
aa:
	a = 24934592
	b = -20416
	goto a
ab:
	a = 24934624
	b = -21248
	goto a
ac:
	a = 24934656
	b = -21440
	goto a
ad:
	f = 2113
	goto c
ae:
	a = 24934720
	b = -21728
	goto a
af:
	f = 2129
	goto c
ag:
	a = 24934736
	b = -24064
	goto a
ah:
	a = 24935168
	b = -24576
	goto a
ai:
	a = 24935664
	b = -25184
	goto a
aj:
	a = 24935856
	b = -25568
	goto a
ak:
	a = 24936912
	b = -127488
	goto a
al:
	a = 24937872
	b = -128512
	goto a
am:
	a = 24938032
	b = -130192
	goto a
an:
	a = 24938112
	b = -130560
	goto a
ao:
	a = 24938592
	b = -239616
	goto a
ap:
	a = 24940640
	b = -252928
	goto a
aq:
	a = 24941024
	b = -254464
	goto a
ar:
	f = 8884
	goto c
as:
	a = 24941184
	b = -254976
	goto a
at:
	a = 24941360
	b = -256288
	goto a
au:
	f = 9061
	goto c
av:
	a = 24941392
	b = -257024
	goto a
aw:
	a = 24941536
	b = -258576
	goto a
ax:
	f = 9303
	goto c
ay:
	a = 24941552
	b = -260064
	goto a
az:
	e = -1
	goto b
aG:
	*(*int32)(unsafe.Add(c, uint32(l0)+52)) = ak
	ar = -1
	if l == ar {
		goto aH
	}
	as = -2
aI:
	e = as
	goto b
C:
	ak = *(*int32)(unsafe.Add(c, uint32(l0)+52))
	k = l3
	u = l2
	C = ai + 24942676
	al = aj
aJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if k == 0 {
		goto aK
	}
	am = *(*int32)(unsafe.Add(c, uint32(C)))
	aM = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	m.StepsLeft = d - 1
	an = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, u, am, k)
	c = m.M
	d = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	if an == -1 {
		goto aL
	}
	l = an
aM:
	if l < 0 {
		goto aG
	}
	if uint32(k) < uint32(l) {
		goto f
	}
	ao = u + l
	ap = al - 1
	if ap != 0 {
		k = k - l
		u = ao
		C = C + 4
		al = ap
		goto aJ
	}
	aq = ao
	goto D
aK:
	*(*int32)(unsafe.Add(c, uint32(l0)+52)) = ak
	e = -2
	goto b
aL:
	m.StepsLeft = d - 1
	aO = Fn13626(m, l0, am, u, k)
	c = m.M
	d = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	l = aO
	goto aM
aH:
	as = ar
	goto aI
}
func Fn13815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	q := m.StepsLeft
	a := m.M
	var U, V, W, X, Y, r, h, c, i, s, Z, aR, aa, ab, ac, aS int32
	var ad, ae, y, aT, af, ag, aU, ah, ai, aj, ak, al, am, an, ao, ap int32
	var v, w, aq, ar, as, z, D, E, F, at, p, k, d, b, j, au int32
	var G, av, aV, N, aw, ax, H, ay, az, aA, aB, A, aC, aW, O, aD int32
	var x, aE, t, I, J, aF, u, aG, aX, P, aH, aI, Q, aJ, aK, aL int32
	var aM, K, aN, aY, L, R, aO, B, S, T, aP, aQ, C, l, n, o int32
	var e, f, g int32
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = int32(uint32(V) >> 8)
	X = V & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Y == 27 {
		goto o
	}
	p = l2
	k = Y
	d = U
	b = W
	j = X
p:
	switch j {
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
	default:
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = q
	return d + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f<<8 + g
	m.StepsLeft = q
	return e<<1 ^ -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n<<8 | o
	m.StepsLeft = q
	return (l ^ -1) << 1
o:
	r = l2
	h = U
	c = W
	i = X
x:
	q--
	if q < 0 {
		q = base.StepsOut(m, q)
	}
	s = h + 3
	if uint32(l3) < uint32(s) {
		l = h
		n = c
		o = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch Z - 36 {
	case 0:
		goto y
	case 1, 2, 3, 5, 6, 7, 8, 9:
		e = h
		f = c
		g = i
		goto a
	case 4:
		goto z
	case 10:
		goto A
	default:
	}
	if Z != 78 {
		e = h
		f = c
		g = i
		goto a
	}
	switch c {
	case 0:
		e = h
		f = c
		g = i
		goto a
	case 1:
		goto B
	case 2:
		goto C
	default:
		goto e
	}
D:
	p = z
	k = at
	d = F
	b = D
	j = E
	goto p
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if at == 27 {
		r = z
		h = F
		c = D
		i = E
		goto x
	}
	goto D
m:
	z = as
	D = aq
	E = ar
	F = s
	goto i
d:
	aq = v
	ar = w
	as = r + 3
	goto m
C:
	ak = 2
	al = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	if al < 0 {
		e = h
		f = ak
		g = i
		goto a
	}
	am = al | -128
	an = am & 255
	if 4294967200 <= uint32(am) {
		goto E
	}
	ap = an
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i | 512
	m.StepsLeft = q
	return s
B:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	if aj < 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = (aj | 128) & 255
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i | 256
	m.StepsLeft = q
	return s
A:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	switch aU - 65 {
	case 0:
		goto H
	default:
		e = h
		f = c
		g = i
		goto a
	case 5:
		goto I
	}
y:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	switch aS - 40 {
	case 0:
		goto J
	default:
		e = h
		f = c
		g = i
		goto a
	case 24, 26:
		goto K
	case 25:
		goto L
	}
z:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	switch aR - 66 {
	case 0:
		goto M
	default:
		e = h
		f = c
		g = i
		goto a
	case 7:
	case 8:
		goto N
	}
	ac = 2
	if uint32(h+4) <= uint32(l3) {
		v = c
		w = ac
		goto d
	}
	l = s
	n = c
	o = ac
	goto b
N:
	ab = 1
	if uint32(h+4) <= uint32(l3) {
		v = c
		w = ab
		goto d
	}
	l = s
	n = c
	o = ab
	goto b
M:
	aa = 0
	if uint32(h+4) <= uint32(l3) {
		v = c
		w = aa
		goto d
	}
	l = s
	n = c
	o = aa
	goto b
J:
	y = h + 4
	if uint32(l3) < uint32(y) {
		l = h
		n = c
		o = i
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	switch aT - 67 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		e = h
		f = c
		g = i
		goto a
	}
L:
	ae = 5
	if uint32(h+4) <= uint32(l3) {
		v = c
		w = ae
		goto d
	}
	l = s
	n = c
	o = ae
	goto b
K:
	ad = 3
	if !(uint32(l3) < uint32(h+4)) {
		aq = c
		ar = ad
		as = r + 3
		goto m
	}
	l = s
	n = c
	o = ad
	goto b
O:
	ag = 6
	if uint32(l3) < uint32(h+5) {
		goto Q
	}
	z = r + 4
	D = c
	E = ag
	F = y
	goto i
P:
	af = 4
	if !(uint32(l3) < uint32(h+5)) {
		z = r + 4
		D = c
		E = af
		F = y
		goto i
	}
	l = y
	n = c
	o = af
	goto b
Q:
	l = y
	n = c
	o = ag
	goto b
I:
	ai = 2
	if uint32(h+4) <= uint32(l3) {
		v = ai
		w = i
		goto d
	}
	l = s
	n = ai
	o = i
	goto b
H:
	ah = 1
	if uint32(h+4) <= uint32(l3) {
		v = ah
		w = i
		goto d
	}
	l = s
	n = ah
	o = i
	goto b
G:
	e = h
	f = 1
	g = i
	goto a
E:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[46]))))
	if ao == 65533 {
		e = h
		f = ak
		g = i
		goto a
	}
	ap = ao
	goto F
w:
	aN = d + 2
	if uint32(l3) < uint32(aN) {
		goto R
	}
	if base.I32_extend8_s(k) < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if aY < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	R = 255
	if base.B2i32(uint32((L-74)&R) < 52)|base.B2i32(uint32((L-33)&R) < 12)|base.B2i32(uint32((L-48)&R) <= 24) == 0 {
		goto S
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 93 < uint32((aO-33)&255) {
		goto T
	}
	B = L*94 + aO
	if uint32(B) <= 4544 {
		goto U
	}
	if 6988 < uint32(B) {
		goto V
	}
	if 6894 < uint32(B) {
		goto W
	}
	S = 24307248
	T = -9090
n:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(T+(S+B<<1)))))
	if aP == 65533 {
		aQ = -1
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	aQ = 2
X:
	C = aQ
f:
	switch C + 1 {
	case 0:
		e = d
		f = b
		g = j
		goto a
	default:
		goto e
	case 3:
		goto Y
	}
v:
	aG = d + 2
	if uint32(l3) < uint32(aG) {
		goto Z
	}
	if base.I32_extend8_s(k) < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if aX < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aH = 255
	if base.B2i32(uint32((P-33)&aH) < 9)|base.B2i32(uint32((P-48)&aH) <= 71) == 0 {
		goto aa
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 93 < uint32((aI-33)&255) {
		goto ab
	}
	Q = P*94 + aI
	if 4544 < uint32(Q) {
		goto ac
	}
	if 3965 < uint32(Q) {
		goto ad
	}
	aJ = -6270
	aK = 24259680
ae:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK+Q<<1+aJ))))
	if aL == 65533 {
		aM = -1
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	aM = 2
af:
	K = aM
j:
	switch K + 1 {
	case 0:
		e = d
		f = b
		g = j
		goto a
	default:
		goto e
	case 3:
		goto ag
	}
u:
	aC = d + 2
	if uint32(l3) < uint32(aC) {
		goto ah
	}
	if base.I32_extend8_s(k) < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if aW < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 62 <= uint32((O-48)&255) {
		goto ai
	}
aj:
	x = -1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 93 < uint32((aE-33)&255) {
		u = x
		goto c
	}
	t = O*94 + aE
	if uint32(t) <= 3604 {
		goto ak
	}
	if uint32(t) <= 3886 {
		goto al
	}
	if uint32(t) <= 4544 {
		goto am
	}
	if 10345 < uint32(t) {
		u = x
		goto c
	}
	I = -9090
	J = 24230352
k:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(J+t<<1+I))))
	if aF == 65533 {
		u = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	u = 2
c:
	switch u + 1 {
	case 0:
		e = d
		f = b
		g = j
		goto a
	default:
		goto e
	case 3:
		goto an
	}
t:
	av = d + 2
	if uint32(l3) < uint32(av) {
		goto ao
	}
	if base.I32_extend8_s(k) < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if aV < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aw = 255
	if base.B2i32(uint32((N-33)&aw) < 8)|base.B2i32(uint32((N-48)&aw) <= 68) == 0 {
		goto ap
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 93 < uint32((ax-33)&255) {
		goto aq
	}
	H = N*94 + ax
	if uint32(H) <= 4544 {
		goto ar
	}
	if 10942 < uint32(H) {
		goto as
	}
	ay = -9090
	az = 24196848
at:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az+H<<1+ay))))
	if aA == 65533 {
		aB = -1
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	aB = 2
au:
	A = aB
g:
	switch A + 1 {
	case 0:
		e = d
		f = b
		g = j
		goto a
	default:
		goto e
	case 3:
		goto av
	}
s:
	if 62 < uint32((k-33)&255) {
		e = d
		f = b
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 65344
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b<<8 | 2
	goto h
r:
	if base.I32_extend8_s(k) < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	if k == 92 {
		goto aw
	}
	if k == 126 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	switch k - 10 {
	case 0, 3:
		goto ay
	default:
		G = b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G<<8 | 1
	goto h
q:
	if base.I32_extend8_s(k) < 0 {
		e = d
		f = b
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	switch k - 10 {
	case 0, 3:
		goto az
	default:
		au = b
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = au << 8
	goto h
az:
	au = 0
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 165
	G = b
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8254
	G = b
	goto l
ay:
	G = 0
	goto l
ao:
	l = d
	n = b
	o = 3
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b<<8 | 3
	m.StepsLeft = q
	return av
ap:
	A = -1
	goto g
aq:
	A = -1
	goto g
ar:
	if !(3825 <= uint32(H)) {
		ay = -6270
		az = 24195456
		goto at
	}
	A = -1
	goto g
as:
	A = -1
	goto g
ah:
	l = d
	n = b
	o = 4
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b<<8 | 4
	m.StepsLeft = q
	return aC
ai:
	aD = O - 34
	if base.B2i32(9 < uint32(aD))|base.B2i32(int32(1)<<(uint(aD)%32)&945 == 0) != 0 {
		u = -1
		goto c
	}
	goto aj
ak:
	if 3310 <= uint32(t) {
		u = x
		goto c
	}
	I = -6458
	J = 24229232
	goto k
al:
	if 3793 <= uint32(t) {
		u = x
		goto c
	}
	I = -7210
	J = 24229408
	goto k
am:
	if 4162 <= uint32(t) {
		u = x
		goto c
	}
	I = -7774
	J = 24229792
	goto k
Z:
	l = d
	n = b
	o = 5
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b<<8 | 5
	m.StepsLeft = q
	return aG
aa:
	K = -1
	goto j
ab:
	K = -1
	goto j
ac:
	aJ = -9090
	aK = 24261344
	goto ae
ad:
	K = -1
	goto j
R:
	l = d
	n = b
	o = 6
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b<<8 | 6
	m.StepsLeft = q
	return aN
S:
	C = -1
	goto f
T:
	C = -1
	goto f
U:
	if !(4250 <= uint32(B)) {
		S = 24305008
		T = -6270
		goto n
	}
	C = -1
	goto f
V:
	S = 24311952
	T = -13978
	goto n
W:
	C = -1
	goto f
}
func Fn13816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	t := m.StepsLeft
	b := m.M
	var a, bv, ah, d, e, l, ai, c, f, aj, ak, al, am, g, C, bw int32
	var bx, an, ao, by, bz, n, bA, bB, ap, u, aq, ar, as, at, au, av int32
	var aw, ax, ay, bC, az, bD, aA, aB, D, aC, aD, bE, aE, E, aF, bF int32
	var bG, bH, bI, aG, bJ, aH, aI, aJ, aK, aL, F, G, bK, H, bL, bM int32
	var I, bN, bO, o, p, aM, J, aN, aO, bP, v, aP, aQ, aR, aS, aT int32
	var aU, K, aV, bQ, w, aW, x, bR, L, bS, bT, aX, aY, aZ, bU, N int32
	var bV, bW, O, a0, bX, P, a1, a2, a3, a4, a5, Q, y, a6, bY, bZ int32
	var R, S, T, a7, b0, U, a8, a9, ba, bb, bc, V, z, bd, b1, W int32
	var b2, X, b3, b4, Y, q, r, be, Z, bf, bg, b5, A, bh, bi, bj int32
	var bk, bl, bm, aa, bn, b6, B, bo, bp, ab, b7, ac, ad, b8, b9, ca int32
	var ae, cb, cc, bq, cd, br, bs, ce, s, bt, cf, af, cg, ch, ag, ci int32
	var bu, k, h, i, j int32
	_, _ = bR, ca
	a = l2
	bv = m.G0
	ah = 16
	d = bv - ah
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	l = int32(uint32(e) >> (uint(ah) % 32))
	ai = 255
	c = e & ai
	f = int32(uint32(e)>>8) & ai
	if a&-128 == 917504 {
		goto q
	}
	if uint32(e) <= 262143 {
		goto r
	}
	g = 0
s:
	if uint32(a) <= 127 {
		goto t
	}
	by = base.B2i32(uint32(a+-8192) < 1616)
	bz = base.B2i32(uint32(a-12288) < 560)
	n = a - 19968
	bA = base.B2i32(uint32(n) < 20208)
	bB = base.B2i32(uint32(a-40448) < 432)
	ap = a - 65280
	u = int32(uint32(a)>>2) & 1073741820
	if uint32(a-40448) < 432 {
		goto u
	}
	aq = 24280896
v:
	if uint32(n) < 20208 {
		goto w
	}
	ar = aq
x:
	if uint32(a-12288) < 560 {
		goto y
	}
	as = ar
z:
	if uint32(a+-8192) < 1616 {
		goto A
	}
	at = as
B:
	if uint32(a-40448) < 432 {
		goto C
	}
	au = -16320
D:
	if uint32(n) < 20208 {
		goto E
	}
	av = au
F:
	if uint32(a-12288) < 560 {
		goto G
	}
	aw = av
H:
	if uint32(a+-8192) < 1616 {
		goto I
	}
	ax = aw
J:
	ay = u + at + ax
	bC = base.B2i32(uint32(a) < 192)
	az = base.B2i32(a&-16 == 8208)
	bD = base.B2i32(uint32(a-888) < 88)
	if uint32(a) < 192 {
		goto K
	}
	aA = -8208
L:
	if uint32(a) < 192 {
		goto M
	}
	aB = 24170560
N:
	if a == 8367 {
		goto O
	}
	D = 0
P:
	if uint32(a-888) < 88 {
		goto Q
	}
	aC = -8208
R:
	if uint32(a-888) < 88 {
		goto S
	}
	aD = 24170560
T:
	bE = a - -64
	aE = 1
	E = aE << (uint(a&15) % 32)
	aF = E - aE
	bF = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[47])))
	bG = base.B2i32(a == 165)
	bH = base.B2i32(uint32(a-65377) < 63)
	bI = base.B2i32(uint32(n) < 20912)
	if uint32(n) < 20912 {
		goto U
	}
	aG = 24247504
V:
	bJ = base.B2i32(uint32(a-8448) < 48)
	if uint32(a-8448) < 48 {
		goto W
	}
	aH = aG
X:
	if uint32(n) < 20912 {
		goto Y
	}
	aI = -16320
Z:
	if uint32(a-8448) < 48 {
		goto aa
	}
	aJ = aI
ab:
	aK = u + aH + aJ
	aL = base.B2i32(uint32(a) < 1120)
	if uint32(a) < 1120 {
		goto ac
	}
	F = aK
ad:
	G = bF
ae:
	t--
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	switch G&7 - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	default:
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	m.StepsLeft = t
	return j
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = h
	j = i
	goto b
d:
	h = k
	i = 0
	goto c
ak:
	k = e & 65535
	goto d
q:
	if uint32(a&127-65) < 26 {
		goto al
	}
	aj = a
am:
	ak = aj & 255
	switch ak - 97 {
	case 0:
		goto an
	case 1, 2, 3, 4, 5, 6, 8, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29:
		goto e
	case 7:
		goto ao
	case 9:
		goto ap
	case 10:
		goto aq
	case 14:
		goto ar
	case 25:
		goto as
	case 30:
		goto ak
	default:
	}
	if ak == 1 {
		k = e&65535 | 262144
		goto d
	}
e:
	al = 0
	if uint32(e) <= 262143 {
		goto at
	}
	am = al
au:
	h = f<<8 | am | c
	i = al
	goto c
ao:
	if l != 7 {
		goto e
	}
	k = e & 262143
	goto d
as:
	if l != 4 {
		goto e
	}
	k = e | 458752
	goto d
ar:
	if l != 6 {
		goto e
	}
	k = e & 196607
	goto d
aq:
	if l != 4 {
		goto e
	}
	k = e | 393216
	goto d
an:
	if l != 5 {
		goto e
	}
	k = e & 131071
	goto d
ap:
	if l != 4 {
		goto e
	}
	k = e | 327680
	goto d
al:
	aj = a | 32
	goto am
at:
	am = e & -65536
	goto au
r:
	g = l
	goto s
t:
	if c != 0 {
		goto av
	}
	C = 1
aw:
	if uint32(l3) < uint32(C) {
		goto ax
	}
	if c != 0 {
		goto ay
	}
	an = l1
az:
	*(*uint8)(unsafe.Add(b, uint32(an))) = uint8(a)
	switch a - 10 {
	case 0, 3:
		goto aA
	default:
		ao = f
	}
aB:
	h = ao<<8 | g<<16
	i = C
	goto c
av:
	C = 4
	goto aw
ax:
	j = -2
	goto b
ay:
	bw = 66
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(bw)
	bx = 10267
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(bx)
	an = l1 + 3
	goto az
aA:
	ao = 0
	goto aB
u:
	aq = 24280784
	goto v
w:
	ar = 24275728
	goto x
y:
	as = 24275584
	goto z
A:
	at = 24275168
	goto B
C:
	au = -10112
	goto D
E:
	av = -4992
	goto F
G:
	aw = -3072
	goto H
I:
	ax = -2048
	goto J
K:
	aA = -160
	goto L
M:
	aB = 24170432
	goto N
O:
	D = -91
	goto P
Q:
	aC = -888
	goto R
S:
	aD = 24170464
	goto T
U:
	aG = 24242272
	goto V
W:
	aH = 24242248
	goto X
Y:
	aI = -4992
	goto Z
aa:
	aJ = -2112
	goto ab
ac:
	F = u + 24241968
	goto ad
aC:
	j = -1
	goto b
a:
	bu = int32(uint32(G) >> 3)
	if bu != 0 {
		G = bu
		goto ae
	}
	goto aC
m:
	cf = base.B2i32(f == 2)
	if f == 2 {
		goto aD
	}
	af = 6
aE:
	if uint32(l3) < uint32(af) {
		goto aF
	}
	if cf == 0 {
		goto aG
	}
	ag = l1
aH:
	*(*uint8)(unsafe.Add(b, uint32(ag)+2)) = uint8(bt)
	ci = 19995
	*(*uint16)(unsafe.Add(b, uint32(ag))) = uint16(ci)
	h = g<<16 | c | 512
	i = af
	goto c
h:
	if s&255 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(s)
	if 0 <= base.I32_extend8_s(s) {
		goto a
	}
	bt = s & 127
	goto m
n:
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(a+br+bs))))
	s = ce
	goto h
aI:
	if bH == 0 {
		goto a
	}
	ca = base.B2i32(c == 2)
	if c == 2 {
		goto aJ
	}
	ae = 4
aK:
	if uint32(l3) < uint32(ae) {
		goto aL
	}
	if c == 2 {
		goto aM
	}
	cb = 73
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(cb)
	cc = 10267
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(cc)
	bq = l1 + 3
aN:
	cd = a + -64
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(cd)
	h = g<<16 | f<<8 | 2
	i = ae
	goto c
aj:
	if a == 165 {
		goto aO
	}
	if a != 8254 {
		goto aI
	}
	b9 = 126
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(b9)
	goto a
ai:
	if uint32(a) <= 1119 {
		goto aP
	}
	if uint32(a+-8192) < 1648 {
		goto aQ
	}
	if uint32(a-12288) < 992 {
		goto aR
	}
	if uint32(a-19968) < 20896 {
		goto aS
	}
	if uint32(a-44032) < 11168 {
		goto aT
	}
	if uint32(a-63744) < 272 {
		goto aU
	}
	if 239 < uint32(a-65280) {
		goto aV
	}
	q = -16320
	r = 24330800
f:
	be = r + int32(uint32(a)>>2)&1073741820 + q
	if be != 0 {
		Z = be
		goto o
	}
	B = -1
i:
	switch B + 1 {
	case 0:
		goto a
	default:
		goto l
	case 3:
		goto aW
	}
ah:
	if aL|(by|(bz|(bA|(bB|base.B2i32(uint32(ap) < 240)))))&base.B2i32(ay != 0) == 0 {
		goto a
	}
	if uint32(a) < 1120 {
		goto aX
	}
	T = ay
aY:
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(T)+2)))
	if E&a7 == 0 {
		goto a
	}
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(T))))
	U = 1
	a8 = a7 & aF
	a9 = int32(uint32(a8)>>(uint(U)%32))&5461 + a8&21845
	ba = int32(uint32(a9)>>2)&4915 + a9&13107
	bb = 1799
	bc = int32(uint32(ba)>>4)&bb + ba&bb
	V = 8
	z = int32(*(*uint16)(unsafe.Add(b, uint32(b0<<(uint(U)%32)+(bc&15+int32(uint32(bc)>>(uint(V)%32)))<<(uint(U)%32))+uint32(_consts[48]))))
	bd = int32(uint32(z) >> (uint(V) % 32))
	b1 = z<<(uint(V)%32) | bd
	*(*uint16)(unsafe.Add(b, uint32(d)+14)) = uint16(b1)
	if z&32896 != 0 {
		goto a
	}
	W = 5
	b2 = base.B2i32(c == W)
	if c == W {
		goto aZ
	}
	X = W
a0:
	if uint32(l3) < uint32(X) {
		goto a1
	}
	if b2 == 0 {
		goto a2
	}
	Y = l1
a3:
	*(*uint8)(unsafe.Add(b, uint32(Y)+1)) = uint8(z)
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(bd)
	h = g<<16 | f<<8 | 5
	i = X
	goto c
ag:
	if bG == 0 {
		goto a4
	}
	aW = 92
a5:
	x = 1
	bR = base.B2i32(c == x)
	if c == x {
		goto a6
	}
	L = 4
a7:
	if uint32(l3) < uint32(L) {
		goto a8
	}
	if c == x {
		goto a9
	}
	bS = 74
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(bS)
	bT = 10267
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(bT)
	aX = l1 + 3
ba:
	*(*uint8)(unsafe.Add(b, uint32(aX))) = uint8(aW)
	h = f<<8 | g<<16 | 1
	i = L
	goto c
af:
	if base.B2i32(255 < uint32(a)) == 0 {
		goto bb
	}
	if az|bD != 0 {
		br = aD
		bs = aC
		goto n
	}
	if base.B2i32(a == 8364) == 0 {
		s = D
		goto h
	}
	bt = 36
	goto m
bb:
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(a)
	if base.I32_extend8_s(a) < 0 {
		goto bc
	}
	if uint32(a) < 160 {
		goto a
	}
	if bC|az == 0 {
		s = D
		goto h
	}
	br = aB
	bs = aA
	goto n
bc:
	bK = base.B2i32(f == 1)
	if f == 1 {
		goto bd
	}
	H = 6
be:
	if uint32(l3) < uint32(H) {
		goto bf
	}
	if bK == 0 {
		goto bg
	}
	I = l1
bh:
	bN = 19995
	*(*uint16)(unsafe.Add(b, uint32(I))) = uint16(bN)
	bO = a & 127
	*(*uint8)(unsafe.Add(b, uint32(I)+2)) = uint8(bO)
	h = g<<16 | c | 256
	i = H
	goto c
bd:
	H = 3
	goto be
bf:
	j = -2
	goto b
bg:
	bL = 65
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(bL)
	bM = 11803
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(bM)
	I = l1 + 3
	goto bh
j:
	if (bI|base.B2i32(uint32(ap) < 96)|bJ)&base.B2i32(aK != 0)|aL == 0 {
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(F)+2)))
	if E&a0 == 0 {
		goto a
	}
	bX = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	P = 1
	a1 = a0 & aF
	a2 = int32(uint32(a1)>>(uint(P)%32))&5461 + a1&21845
	a3 = int32(uint32(a2)>>2)&4915 + a2&13107
	a4 = 1799
	a5 = int32(uint32(a3)>>4)&a4 + a3&a4
	Q = 8
	y = int32(*(*uint16)(unsafe.Add(b, uint32(bX<<(uint(P)%32)+(a5&15+int32(uint32(a5)>>(uint(Q)%32)))<<(uint(P)%32))+uint32(_consts[49]))))
	a6 = int32(uint32(y) >> (uint(Q) % 32))
	bY = y<<(uint(Q)%32) | a6
	*(*uint16)(unsafe.Add(b, uint32(d)+14)) = uint16(bY)
	if y&32896 != 0 {
		goto a
	}
	bZ = base.B2i32(c == 4)
	if c == 4 {
		goto bi
	}
	R = 6
bj:
	if uint32(l3) < uint32(R) {
		goto bk
	}
	if bZ == 0 {
		goto bl
	}
	S = l1
bm:
	*(*uint8)(unsafe.Add(b, uint32(S)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(a6)
	h = g<<16 | f<<8 | 4
	i = R
	goto c
bn:
	aY = int32(*(*int8)(unsafe.Add(b, uint32(d)+14)))
	if aY < 0 {
		goto j
	}
	aZ = int32(*(*int8)(unsafe.Add(b, uint32(d)+15)))
	if aZ < 0 {
		goto j
	}
	bU = base.B2i32(c == 3)
	if c == 3 {
		goto bo
	}
	N = 5
bp:
	if uint32(l3) < uint32(N) {
		goto bq
	}
	if bU == 0 {
		goto br
	}
	O = l1
bs:
	*(*uint8)(unsafe.Add(b, uint32(O)+1)) = uint8(aZ)
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(aY)
	h = g<<16 | f<<8 | 3
	i = N
	goto c
bt:
	aW = 126
	goto a5
a4:
	if a == 8254 {
		goto bt
	}
	if uint32(a-65377) < 63 {
		goto bu
	}
bv:
	if uint32(a) <= 255 {
		goto bw
	}
	if uint32(a-768) < 352 {
		goto bx
	}
	if uint32(a+-8192) < 800 {
		goto by
	}
	if uint32(a-9472) < 368 {
		goto bz
	}
	if a&-256 == 12288 {
		goto bA
	}
	if uint32(a-19968) < 20912 {
		goto bB
	}
	if 239 < uint32(a-65280) {
		goto bC
	}
	o = -16320
	p = 24215408
g:
	aM = p + int32(uint32(a)>>2)&1073741820 + o
	if aM != 0 {
		J = aM
		goto p
	}
	w = -1
k:
	switch w + 1 {
	case 0:
		goto j
	default:
		goto l
	case 3:
		goto bn
	}
bu:
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(bE)
	goto bv
p:
	aN = int32(1) << (uint(a&15) % 32)
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(J)+2)))
	if aN&aO == 0 {
		goto bD
	}
	bP = int32(*(*uint16)(unsafe.Add(b, uint32(J))))
	v = 1
	aP = aO & (aN - v)
	aQ = int32(uint32(aP)>>(uint(v)%32))&5461 + aP&21845
	aR = 2
	aS = int32(uint32(aQ)>>(uint(aR)%32))&4915 + aQ&13107
	aT = 1799
	aU = int32(uint32(aS)>>4)&aT + aS&aT
	K = 8
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(bP<<(uint(v)%32)+(aU&15+int32(uint32(aU)>>(uint(K)%32)))<<(uint(v)%32))+uint32(_consts[50]))))
	bQ = aV<<(uint(K)%32) | int32(uint32(aV)>>(uint(K)%32))
	*(*uint16)(unsafe.Add(b, uint32(d+14))) = uint16(bQ)
	w = aR
	goto k
bw:
	J = int32(uint32(a)>>2)&1073741820 + 24209648
	goto p
bx:
	o = -192
	p = 24209712
	goto g
by:
	o = -2048
	p = 24209808
	goto g
bz:
	o = -2368
	p = 24210016
	goto g
bA:
	o = -3072
	p = 24210112
	goto g
bB:
	o = -4992
	p = 24210176
	goto g
bC:
	w = -1
	goto k
bD:
	w = -1
	goto k
a6:
	L = x
	goto a7
a8:
	j = -2
	goto b
a9:
	aX = l1
	goto ba
bo:
	N = 2
	goto bp
bq:
	j = -2
	goto b
br:
	bV = 66
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(bV)
	bW = 9243
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(bW)
	O = l1 + 3
	goto bs
bi:
	R = 2
	goto bj
bk:
	j = -2
	goto b
bl:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1143481371
	S = l1 + 4
	goto bm
aX:
	T = u + 24274880
	goto aY
aZ:
	X = 2
	goto a0
a1:
	j = -2
	goto b
a2:
	b3 = 65
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(b3)
	b4 = 9243
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(b4)
	Y = l1 + 3
	goto a3
aW:
	bo = int32(*(*int8)(unsafe.Add(b, uint32(d)+14)))
	if bo < 0 {
		goto a
	}
	bp = int32(*(*int8)(unsafe.Add(b, uint32(d)+15)))
	if bp < 0 {
		goto a
	}
	ab = 6
	b7 = base.B2i32(c == ab)
	if c == ab {
		goto bE
	}
	ac = ab
bF:
	if uint32(l3) < uint32(ac) {
		goto bG
	}
	if b7 == 0 {
		goto bH
	}
	ad = l1
bI:
	*(*uint8)(unsafe.Add(b, uint32(ad)+1)) = uint8(bp)
	*(*uint8)(unsafe.Add(b, uint32(ad))) = uint8(bo)
	h = g<<16 | f<<8 | 6
	i = ac
	goto c
o:
	bf = int32(1) << (uint(a&15) % 32)
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(Z)+2)))
	if bf&bg == 0 {
		goto bJ
	}
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(Z))))
	A = 1
	bh = bg & (bf - A)
	bi = int32(uint32(bh)>>(uint(A)%32))&5461 + bh&21845
	bj = 2
	bk = int32(uint32(bi)>>(uint(bj)%32))&4915 + bi&13107
	bl = 1799
	bm = int32(uint32(bk)>>4)&bl + bk&bl
	aa = 8
	bn = int32(*(*uint16)(unsafe.Add(b, uint32(b5<<(uint(A)%32)+(bm&15+int32(uint32(bm)>>(uint(aa)%32)))<<(uint(A)%32))+uint32(_consts[51]))))
	b6 = bn<<(uint(aa)%32) | int32(uint32(bn)>>(uint(aa)%32))
	*(*uint16)(unsafe.Add(b, uint32(d+14))) = uint16(b6)
	B = bj
	goto i
aP:
	Z = int32(uint32(a)>>2)&1073741820 + 24321728
	goto o
aQ:
	q = -2048
	r = 24322016
	goto f
aR:
	q = -3072
	r = 24322432
	goto f
aS:
	q = -4992
	r = 24322688
	goto f
aT:
	q = -11008
	r = 24327920
	goto f
aU:
	q = -15936
	r = 24330720
	goto f
aV:
	B = -1
	goto i
bJ:
	B = -1
	goto i
bE:
	ac = 2
	goto bF
bG:
	j = -2
	goto b
bH:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1126704155
	ad = l1 + 4
	goto bI
aO:
	b8 = 92
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(b8)
	goto a
aJ:
	ae = 1
	goto aK
aL:
	j = -2
	goto b
aM:
	bq = l1
	goto aN
aD:
	af = 3
	goto aE
aF:
	j = -2
	goto b
aG:
	cg = 70
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(cg)
	ch = 11803
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(ch)
	ag = l1 + 3
	goto aH
}
func Fn14431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ck, i, L, d, ah, ai, aW, cl, aj, N, aX, cm, ak, y, aY, aZ int32
	var cn, a0, a1, al, co, cp, cq, a2, a3, p, cr, cs, ct, cu, cv, cw int32
	var cx, am, an, z, cy, ao, cz, ap, aq, a4, a5, O, cA, P, k, e int32
	var q, n, f, a6, Q, a7, a8, ar, a9, cB, as, at, cC, ba, au, A int32
	var bb, bc, cD, bd, be, av, cE, cF, cG, bf, bg, r, cH, cI, cJ, cK int32
	var cL, cM, cN, aw, ax, B, cO, ay, cP, az, aA, bh, bi, R, cQ, bj int32
	var bk, C, bl, aB, cR, bm, cS, j, aC, D, cT, l, cU, w, cV, cW int32
	var cX, cY, cZ, bn, bo, bp, c0, S, aD, c1, bq, br, bs, bt, aE, bu int32
	var aF, E, F, T, bv, c2, bw, bx, by, U, V, c3, c4, c5, c6, c7 int32
	var c8, c9, da, W, db, dc, s, bz, aG, bA, dd, o, bB, G, aH, de int32
	var x, aI, bC, df, t, u, bD, X, h, Y, bE, Z, bF, dg, bG, bH int32
	var bI, aJ, dh, bJ, H, aa, bK, bL, bM, bN, bO, di, aK, bP, aL, dj int32
	var ab, dk, dl, bQ, bR, bS, dm, I, bT, ac, dn, bU, bV, bW, ad, bX int32
	var do, bY, g, ae, bZ, b0, aM, b1, dp, aN, aO, dq, b2, aP, J, b3 int32
	var b4, dr, b5, b6, aQ, ds, dt, du, b7, b8, v, dv, dw, dx, dy, dz int32
	var dA, dB, aR, aS, K, dC, aT, dD, aU, aV, b9, ca, af, dE, cb, cc int32
	var ag, cd, b int32
	var ce, cf, cg, ch, ci, cj int64
	_ = cS
	ck = m.G0
	i = ck - 16
	m.G0 = i
	if 1001 <= uint32(l3) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) <= uint32(l1) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	ai = int32(uint32(ah) >> 4)
	if 192 <= uint32(ah) {
		goto D
	}
	aj = ai
	N = 1
E:
	aX = aj & 255
	ce = base.I64_extend_i32_u(N) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(aj)&255)
	if uint64(ce) <= uint64(base.I64_extend_i32_u(L)) {
		P = N
		k = aX
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(L-cm)) < uint64(ce) {
		goto d
	}
	P = N
	k = aX
p:
	e = l1 + P
	if l2 != e+k {
		goto F
	}
	q = 0
	n = ah & 15
	switch n {
	case 0, 1, 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5, 6:
		goto J
	case 7:
		goto K
	case 8, 9:
		goto L
	case 10:
		b = q
		goto a
	case 11:
		goto M
	case 12:
		goto N
	default:
	}
	b = l1 + 1
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return b
C:
	b = l1 + 1
	goto a
O:
	cA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = O
	k = cA
	goto p
d:
	b = l1 + 1
	goto a
P:
	ak = i + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ai - 13 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	a2 = l1 + 8
	if uint32(y) <= uint32(a2) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = a3 + l1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if cr != 0 {
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if cs != 0 {
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if ct != 0 {
		goto e
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if cu != 0 {
		ap = 0
		aq = 0
		goto q
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	am = cv<<16 | cw<<24 | cx<<8
	an = a2 + a3
	z = 9
r:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am | cy
	cf = base.I64_extend_i32_u(z) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(l1))
	if uint64(cf) <= uint64(base.I64_extend_i32_u(y)) {
		ap = z
		aq = ao
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(y-cz)) < uint64(cf) {
		goto k
	}
	ap = z
	aq = ao
q:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aq
	O = ap
s:
	if O != 0 {
		goto O
	}
	goto d
D:
	if ai != 12 {
		goto P
	}
	aW = l1 + 1
	if uint32(L) <= uint32(aW) {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aW+d))))
	aj = cl
	N = 2
	goto E
e:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	O = a5
	goto s
k:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4
	O = a4
	goto s
R:
	a0 = l1 + 4
	if uint32(y) <= uint32(a0) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a1 + l1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	am = co<<16 | cp<<24 | cq<<8
	an = a0 + a1
	z = 5
	goto r
Q:
	aY = l1 + 2
	if uint32(y) <= uint32(aY) {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ+1))))
	am = cn << 8
	an = aY + aZ
	z = 3
	goto r
F:
	b = l1 + 1
	goto a
M:
	if uint32(l2) <= uint32(e) {
		b = q
		goto a
	}
	g = e
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) <= uint32(g) {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+g))))
	aM = int32(uint32(b0) >> 4)
	if 192 <= uint32(b0) {
		goto T
	}
	aN = aM
	aO = 1
U:
	ci = base.I64_extend_i32_u(aO) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(aN)&255)
	if uint64(base.I64_extend_i32_u(ae)) < uint64(ci) {
		goto V
	}
W:
	b2 = aN & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b2
	cb = b2
	cc = aO
X:
	ag = cc + g + cb
	if uint32(l2) < uint32(ag) {
		goto Y
	}
	m.StepsLeft = c - 1
	cd = Fn14431(m, l0, g, ag, l3+1)
	a = m.M
	c = m.StepsLeft
	if cd != 0 {
		b = cd
		goto a
	}
	if uint32(ag) < uint32(l2) {
		g = ag
		goto S
	}
	b = 0
	goto a
K:
	if uint32(l2) <= uint32(e) {
		b = q
		goto a
	}
	ad = e
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad+d))))
	if bX != 39 {
		goto aa
	}
ab:
	bY = ad + 1
	if l2 != bY {
		ad = bY
		goto Z
	}
	b = q
	goto a
G:
	bV = 1
	if P+k != bV {
		goto ac
	}
	bW = 0
ad:
	b = bW
	goto a
H:
	if k == 0 {
		goto ae
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bR == 45 {
		goto af
	}
	I = e
	bT = bR
ag:
	if base.B2i32(bT&255 == 48)&base.B2i32(uint32(I) < uint32(l2-1)) == 0 {
		goto ah
	}
	b = I + 1
	goto a
I:
	if uint32(k) <= 2 {
		goto ai
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bN == 45 {
		goto aj
	}
	aK = e
	bP = bN
ak:
	if bP&255 != 48 {
		goto al
	}
	aL = aK + 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aK+d+1))))
	if dj|32 != 120 {
		b = aL
		goto a
	}
	if uint32(l2) <= uint32(aL) {
		goto am
	}
	ab = aL
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ab+d))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[52]))))
	if dl&8 == 0 {
		goto ao
	}
	bQ = ab + 1
	if uint32(bQ) < uint32(l2) {
		ab = bQ
		goto an
	}
	b = 0
	goto a
J:
	if uint32(k) <= 1 {
		goto ap
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if aG == 45 {
		goto aq
	}
	o = e
	bB = aG
ar:
	G = 0
	switch bB&255 - 46 {
	case 0:
		goto as
	default:
		t = o
		u = G
	case 2:
		goto at
	}
c:
	if uint32(t) < uint32(l2) {
		goto au
	}
	bL = u
av:
	if bL&255 != 0 {
		goto aw
	}
	bM = l1 + 1
ax:
	b = bM
	goto a
L:
	if uint32(l2) <= uint32(e) {
		b = q
		goto a
	}
	cS = base.B2i32(n != 8)
	j = e
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = j + d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if D == 39 {
		goto az
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[53]))))
	if cT != 0 {
		goto aA
	}
	if D == 34 {
		goto aB
	}
	if uint32(D) <= 31 {
		goto aC
	}
	l = j + 1
	if base.B2i32(D != 92)|base.B2i32(uint32(l2) <= uint32(l)) != 0 {
		b = l
		goto a
	}
	cU = 8435357
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if cV == w&255 {
		goto aD
	}
	cW = 8435358
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cX == w&255 {
		E = cW
		F = 8
		goto g
	}
	cY = 8435359
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if cZ == w&255 {
		E = cY
		F = 7
		goto g
	}
	bn = 6
	bo = 8435360
	bp = w & 255
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(bp == c0)|0 == 0 {
		goto aE
	}
	bu = bo
	aF = bn
aF:
	if aF == 0 {
		goto aG
	}
	E = bu
	F = aF
g:
	T = E
	bv = F
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if w&255 == c2 {
		goto aI
	}
	bw = 1
	bx = bv - bw
	if bx != 0 {
		T = T + bw
		bv = bx
		goto aH
	}
aG:
	by = 0
aJ:
	if by != 0 {
		s = l
		goto b
	}
	if w == 117 {
		goto aK
	}
	if n != 9 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	db = Fn14441(m, aC, l2-j, i+8)
	a = m.M
	c = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 629145 {
		b = l
		goto a
	}
	s = db + j - 1
b:
	bz = s + 1
	if uint32(bz) < uint32(l2) {
		j = bz
		goto ay
	}
	b = 0
	goto a
h:
	b = f + 1
	goto a
N:
	if uint32(l2) <= uint32(e) {
		goto t
	}
	f = e
	a6 = -1
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(f) {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+f))))
	ar = int32(uint32(a8) >> 4)
	if 192 <= uint32(a8) {
		goto aM
	}
	as = ar
	at = 1
aN:
	cg = base.I64_extend_i32_u(at) + (base.I64_extend_i32_u(f) + base.I64_extend_i32_u(as)&255)
	if uint64(base.I64_extend_i32_u(Q)) < uint64(cg) {
		goto aO
	}
aP:
	ba = as & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ba
	bj = ba
	bk = at
aQ:
	C = bk + f + bj
	if uint32(l2) < uint32(C) {
		goto aR
	}
	bl = 1
	aB = a6 + bl
	if aB&bl != 0 {
		goto u
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	if 4294967291 < uint32(cR&15-11) {
		goto u
	}
	b = f + 1
	goto a
t:
	b = 0
	goto a
aS:
	if aB&1 != 0 {
		goto t
	}
	b = C + 1
	goto a
aT:
	au = i + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ar - 13 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	bf = f + 8
	if uint32(A) <= uint32(bf) {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = bg + f
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if cH != 0 {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if cI != 0 {
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if cJ != 0 {
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if cK != 0 {
		az = 0
		aA = 0
		goto v
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	aw = cL<<16 | cM<<24 | cN<<8
	ax = bf + bg
	B = 9
w:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = aw | cO
	ch = base.I64_extend_i32_u(B) + (base.I64_extend_i32_u(ay) + base.I64_extend_i32_u(f))
	if uint64(ch) <= uint64(base.I64_extend_i32_u(A)) {
		az = B
		aA = ay
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(A-cP)) < uint64(ch) {
		goto l
	}
	az = B
	aA = ay
v:
	*(*int32)(unsafe.Add(a, uint32(au))) = aA
	R = az
x:
	if R == 0 {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = cQ
	bk = R
	goto aQ
aM:
	if ar != 12 {
		goto aT
	}
	a9 = f + 1
	if uint32(Q) <= uint32(a9) {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9+a7))))
	as = cB
	at = 2
	goto aN
aO:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-cC)) < uint64(cg) {
		goto h
	}
	goto aP
i:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = bi
	R = bi
	goto x
l:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = bh
	R = bh
	goto x
aV:
	bd = f + 4
	if uint32(A) <= uint32(bd) {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = be + f
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(av+2))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	aw = cE<<16 | cF<<24 | cG<<8
	ax = bd + be
	B = 5
	goto w
aU:
	bb = f + 2
	if uint32(A) <= uint32(bb) {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f+bc+1))))
	aw = cD << 8
	ax = bb + bc
	B = 3
	goto w
aR:
	b = f + 1
	goto a
u:
	m.StepsLeft = c - 1
	bm = Fn14431(m, l0, f, C, l3+1)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		b = bm
		goto a
	}
	if uint32(C) < uint32(l2) {
		f = C
		a6 = aB
		goto aL
	}
	goto aS
az:
	s = j
	goto b
aA:
	s = j
	goto b
aB:
	if n == 8 {
		b = j + 1
		goto a
	}
	s = j
	goto b
aC:
	if n == 8 {
		b = j + 1
		goto a
	}
	s = j
	goto b
aD:
	E = cU
	F = 9
	goto g
aE:
	S = bo
	aD = bn
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	bq = c1 ^ bp*16843009
	br = -2139062144
	if (16843008-bq|bq)&br != br {
		E = S
		F = aD
		goto g
	}
	bs = 4
	bt = S + bs
	aE = aD - bs
	if 3 < uint32(aE) {
		S = bt
		aD = aE
		goto aW
	}
	bu = bt
	aF = aE
	goto aF
aI:
	by = T
	goto aJ
aK:
	if uint32(l2) <= uint32(j+5) {
		b = l
		goto a
	}
	U = 0
	V = aC + 2
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[52]))))
	if c4&8 == U {
		W = U
		goto m
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[52]))))
	if c6&8 == 0 {
		W = U
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[52]))))
	if c8&8 == 0 {
		W = U
		goto m
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[52]))))
	W = int32(uint32(da)>>3) & 1
m:
	if W != 0 {
		s = l
		goto b
	}
	b = l
	goto a
ap:
	b = l1 + 1
	goto a
aX:
	b = l1 + 1
	goto a
aq:
	if k == 2 {
		goto aX
	}
	bA = e + 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d+bA))))
	o = bA
	bB = dd
	goto ar
at:
	if n == 5 {
		goto aY
	}
	bC = o + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d+bC))))
	if 245 < uint32((df-58)&255) {
		b = bC
		goto a
	}
	t = o
	u = G
	goto c
as:
	aH = o + 1
	if n == 5 {
		b = aH
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH+d))))
	if uint32((de-58)&255) < 246 {
		b = aH
		goto a
	}
	t = o + 2
	u = 1
	goto c
aY:
	x = o + 1
	if uint32(l2) < uint32(o+3) {
		b = x
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x+d))))
	if aI == 46 {
		goto aZ
	}
	if aI == 69 {
		goto a0
	}
	if aI == 101 {
		t = x
		u = G
		goto c
	}
	b = x
	goto a
aZ:
	t = x
	u = G
	goto c
a0:
	t = x
	u = G
	goto c
au:
	bD = 1
	X = l2 - bD
	h = t
	Y = u
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = h + d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if 245 < uint32((Z-58)&255) {
		bJ = Y
		goto y
	}
	if base.B2i32(Z == 101)|base.B2i32(Z == 69) == 0 {
		goto a2
	}
	if base.B2i32(aG != 45)|base.B2i32(h != e+bD) != 0 {
		goto a3
	}
	bH = 1
a4:
	if bH != 0 {
		goto a5
	}
	if h == X {
		goto a6
	}
	bI = 2
	aJ = h + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJ))))
	switch dh - 43 {
	case 0, 2:
		goto a7
	default:
		H = bI
		aa = h
	}
n:
	bK = aa + 1
	if uint32(bK) < uint32(l2) {
		h = bK
		Y = H
		goto a1
	}
	bL = H
	goto av
y:
	H = bJ
	aa = h
	goto n
a8:
	b = h + 1
	goto a
a2:
	if Z != 46 {
		goto a8
	}
	if Y&255 != 0 {
		goto a9
	}
	bF = 1
	if n != 5 {
		bJ = bF
		goto y
	}
	if h == X {
		goto ba
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	if 245 < uint32((dg-58)&255) {
		H = bF
		aa = h
		goto n
	}
	bG = h
bb:
	b = bG + 1
	goto a
a9:
	b = h + 1
	goto a
ba:
	bG = X
	goto bb
a3:
	bH = base.B2i32(Y&255 == 2) | base.B2i32(h == e)
	goto a4
a5:
	b = h + 1
	goto a
a6:
	b = l2
	goto a
a7:
	if aJ != X {
		H = bI
		aa = aJ
		goto n
	}
	b = h + 2
	goto a
aw:
	bM = 0
	goto ax
ai:
	b = l1 + 1
	goto a
aj:
	if k != 3 {
		bO = e + 1
		di = int32(*(*uint8)(unsafe.Add(a, uint32(d+bO))))
		aK = bO
		bP = di
		goto ak
	}
	b = l1 + 1
	goto a
al:
	b = l1 + 1
	goto a
am:
	b = 0
	goto a
ao:
	b = ab + 1
	goto a
ae:
	b = l1 + 1
	goto a
bc:
	b = l1 + 1
	goto a
bd:
	ac = I
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac+d))))
	if uint32((dn-58)&255) < 246 {
		goto bf
	}
	bU = ac + 1
	if uint32(bU) < uint32(l2) {
		ac = bU
		goto be
	}
	b = q
	goto a
af:
	if k == 1 {
		goto bc
	}
	bS = e + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d+bS))))
	I = bS
	bT = dm
	goto ag
ah:
	if uint32(I) < uint32(l2) {
		goto bd
	}
	b = q
	goto a
bf:
	b = ac + 1
	goto a
ac:
	bW = l1 + bV
	goto ad
bg:
	b = ad + 1
	goto a
aa:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[53]))))
	if do == 0 {
		goto bg
	}
	goto ab
f:
	b = g + 1
	goto a
bh:
	aP = i + 12
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aM - 13 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	b7 = g + 8
	if uint32(J) <= uint32(b7) {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = b8 + g
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if dv != 0 {
		goto j
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if dw != 0 {
		goto j
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if dx != 0 {
		goto j
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	if dy != 0 {
		aU = 0
		aV = 0
		goto z
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(v+7))))
	aR = dz<<16 | dA<<24 | dB<<8
	aS = b7 + b8
	K = 9
A:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = aR | dC
	cj = base.I64_extend_i32_u(K) + (base.I64_extend_i32_u(aT) + base.I64_extend_i32_u(g))
	if uint64(cj) <= uint64(base.I64_extend_i32_u(J)) {
		aU = K
		aV = aT
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(J-dD)) < uint64(cj) {
		goto o
	}
	aU = K
	aV = aT
z:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aV
	af = aU
B:
	if af == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = dE
	cc = af
	goto X
T:
	if aM != 12 {
		goto bh
	}
	b1 = g + 1
	if uint32(ae) <= uint32(b1) {
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b1+bZ))))
	aN = dp
	aO = 2
	goto U
V:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(ae-dq)) < uint64(ci) {
		goto f
	}
	goto W
j:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca
	af = ca
	goto B
o:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = b9
	af = b9
	goto B
bj:
	b5 = g + 4
	if uint32(J) <= uint32(b5) {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = b6 + g
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	aR = ds<<16 | dt<<24 | du<<8
	aS = b5 + b6
	K = 5
	goto A
bi:
	b3 = g + 2
	if uint32(J) <= uint32(b3) {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(g+b4+1))))
	aR = dr << 8
	aS = b3 + b4
	K = 3
	goto A
Y:
	b = g + 1
	goto a
}
func Fn14465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, ea, k, g, f, eb, ec, ed, ee, ef, aa, aE, eg, eh, aF, bU int32
	var ei, ej, bV, bW, o, bX, A, bY, p, aG, aH, aI, aJ, aK, aL, B int32
	var C, ek, q, r, el, em, aM, bZ, aN, aO, b0, aP, aQ, d, c, I int32
	var en, b1, aR, eo, b2, ep, eq, b3, aS, er, es, et, b4, ab, b5, eu int32
	var b6, ev, ew, ex, ey, ez, b7, eA, b8, eB, b9, ca, eC, eD, eE, aT int32
	var aU, eF, aV, cb, aW, eG, cc, cd, aX, eH, aY, ac, ce, eI, eJ, cf int32
	var eK, eL, aZ, cg, eM, eN, eO, ch, ci, cj, ad, a0, eP, eQ, eR, a1 int32
	var a2, eS, eT, ck, cl, eU, eV, cm, a3, cn, eW, a4, a5, co, eX, eY int32
	var a6, eZ, e0, ae, J, K, cp, cq, e1, cr, a7, L, cs, a8, a9, ba int32
	var bb, ct, bc, cu, N, cv, cw, cx, e2, bd, be, O, e3, bf, e4, e5 int32
	var s, e6, bg, cy, bh, bi, bj, cz, af, t, P, e7, e8, cA, bk, e9 int32
	var fa, cB, cC, bl, Q, u, fb, cD, ag, bm, cE, cF, cG, fc, cH, ah int32
	var cI, fd, fe, cJ, cK, cL, cM, ff, cN, cO, cP, cQ, cR, v, cS, cT int32
	var cU, ai, fg, fh, fi, fj, e, fk, fl, fm, cV, bn, fn, aj, ak, al int32
	var cW, cX, fo, cY, cZ, c0, fp, am, an, c1, bo, c2, c3, fq, c4, c5 int32
	var ao, fr, c6, c7, c8, c9, fs, ft, bp, bq, br, da, fu, fv, db, dc int32
	var dd, de, ap, df, fw, fx, bs, bt, bu, dg, fy, fz, dh, di, bv, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, w, fS, fT, fU, fV, fW, fX, fY, bw, fZ, aq, bx, h, dj, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var dk, by, dl, gh, dm, dn, do, gi, bz, D, gj, dp, bA, gk, ar, as int32
	var at, dq, dr, gl, ds, dt, du, gm, bB, gn, R, dv, dw, l, au, S int32
	var dx, gp, j, gq, dy, dz, gr, dA, gs, T, U, V, av, W, bC, dB int32
	var dC, bD, gt, dD, gu, dE, dF, dG, dH, X, gv, gw, gx, bE, gy, dI int32
	var gz, gA, gB int32
	var aw, Y, dJ, dK, bF, dL, ax, dM, dN, bG, ay, dO, bH, bI, bJ, dP int64
	var dQ, dR, x, E, bK, dS, dT, dU, bL, bM, az, bN, dV, dW, n, gC int64
	var gD, gE, gF, dX, dY, dZ, aA, d0, bO, d1, d2, y, d3, d4, aB, bP int64
	var bQ, d5, bR, F, bS, z, d6, d7, G, aC, bT, H, i, d8, d9, aD int64
	var gG int64
	_, _, _, _, _, _ = e6, fM, fO, gb, gd, gt
	Z = 0
	ea = m.G0
	k = ea - 32
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == Z {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+136))
	ec = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	if eb <= ec {
		goto S
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(ef) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aa) < 2 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(eg)+uint32(_consts[52]))))
	if 0 <= eh {
		goto l
	}
	if 2 <= uint32(aa-1) {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa - 2
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(o) < 16 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = bX + o
	bY = A - 6
	if bY == 0 {
		t = o
		goto p
	}
	p = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if aG == p {
		goto W
	}
	if aG&223 != 65 {
		goto X
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A-5))))
	if aH == 0 {
		goto Y
	}
	if aH&223 != 76 {
		goto Z
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A-4))))
	if aI == 0 {
		goto aa
	}
	if aI&223 != 87 {
		goto ab
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A-3))))
	if aJ == 0 {
		goto ac
	}
	if aJ&223 != 65 {
		goto ad
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A-2))))
	if aK == 0 {
		goto ae
	}
	if aK&223 != 89 {
		goto af
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	if aL == 0 {
		goto ag
	}
	if aL&223 == 83 {
		goto ah
	}
	B = 8471302
	C = aL + 24994992
i:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	q = B
	r = ek
f:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[58]))))
	if r != em {
		t = o
		goto p
	}
ah:
	aM = 0
	bZ = Z
	aN = aM
	aO = aM
	b0 = aM
	aP = Z
	aQ = Z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = aN + bX
	c = k + 28
	aw = 0
	Y = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[59]))))
	switch en {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2, 27:
		y = Y
		goto g
	case 3:
		goto x
	case 4, 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	case 8:
		goto ao
	case 9:
		goto ap
	case 10:
		goto aq
	case 11:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 15:
		goto av
	case 16:
		goto aw
	case 17:
		goto ax
	case 18:
		goto ay
	case 19:
		goto az
	case 20:
		goto aA
	case 21:
		goto aB
	case 22:
		goto aC
	case 23:
		goto aD
	case 24:
		goto aE
	case 25:
		goto aF
	case 26:
		goto aG
	default:
	case 29:
		goto aH
	case 30:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
a:
	G = 1
j:
	i = G
d:
	s = *(*int32)(unsafe.Add(a, uint32(k)+28))
	e6 = base.B2i32(s&-2 == 184)
	if s&-2 == 184 {
		goto aJ
	}
	bg = aQ
aK:
	if s&-2 == 184 {
		goto aL
	}
	cy = aP
aM:
	if s&-2 == 184 {
		goto aN
	}
	bh = aO
aO:
	if s&-2 == 184 {
		goto aP
	}
	bi = s
aQ:
	bj = aN + base.I32_wrap_i64(i)
	if s&-2 == 184 {
		goto aR
	}
	cz = bj
aS:
	if uint32(bj) < uint32(o) {
		bZ = bh
		aN = bj
		aO = bi
		b0 = bg
		aP = cz
		aQ = cy
		goto ai
	}
	if base.B2i32(bi != 97)|base.B2i32(bh != 96) != 0 {
		t = o
		goto p
	}
	af = bg
aT:
	if uint32(af) < 3 {
		goto aU
	}
	t = af
p:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(e7)+uint32(_consts[52]))))
	if 0 <= e8 {
		goto aV
	}
	cA = 2
	bk = cA
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+P-1))))
	fa = int32(*(*int8)(unsafe.Add(a, uint32(e9)+uint32(_consts[52]))))
	if 0 <= fa {
		goto aX
	}
	bl = P
	Q = t
y:
	u = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[60]))))
	if Q != fb {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[61])))
	if cD == 0 {
		goto q
	}
	ag = cD
	bm = bl
	cE = Q + 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cF != 0 {
		goto a0
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[58]))))
	cJ = 0
	cK = fe
a1:
	if cJ != cK&255 {
		goto q
	}
a2:
	cL = 1
	if u&3 == cL {
		goto a3
	}
	cM = cL
a4:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))))
	v = 0
	cS = cM
	cT = ff
	cU = u<<4 + 16
a5:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = base.I64_extend_i32_u(base.B2i32(v != 0)) + (base.I64_extend_i32_u(ai) + base.I64_extend_i32_u(v)) + 1
	if f != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	fi = Fn13928(m, d8)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto c
	}
	e = fi
a7:
	if e == 0 {
		goto b
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(fk) {
		goto a8
	}
a9:
	if ai != 0 {
		goto ba
	}
bb:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ai))) = uint8(cV)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fn = int32(*(*int8)(unsafe.Add(a, uint32(bn)+uint32(_consts[52]))))
	if fn < cV {
		goto bc
	}
bd:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	if am == 0 {
		goto z
	}
	an = 0
	if e == an {
		ao = an
		goto A
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c1 == 0 {
		ao = an
		goto A
	}
	bo = e + 1
	c2 = c1
	c3 = an
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c2&255)+uint32(_consts[58]))))
	c4 = fq + c3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if c5 != 0 {
		bo = bo + 1
		c2 = c5
		c3 = c4
		goto be
	}
	ao = c4
A:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	c6 = ao & 255
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+ao&15)+64)))
	c9 = c7 + c8*12
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+7)))
	if c6 != fs {
		goto B
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c9)))
	bp = e
	bq = ft
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if br == da {
		goto bg
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[58]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[58]))))
	if fu != fv {
		goto B
	}
bh:
	db = 1
	bp = bp + db
	bq = bq + db
	goto bf
b:
	m.G0 = k + 32
	m.StepsLeft = b
	return
S:
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ed
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8526562, k+16)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
T:
	aF = aE + 1
	bU = aa - 2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(ei)+uint32(_consts[52]))))
	if ej < 0 {
		goto l
	}
	bV = 1
	bW = bU - bV
	if bW != 0 {
		aF = aF + bV
		bU = bW
		goto bi
	}
	goto U
C:
	v = cP
	cS = cQ
	cT = cR
	cU = 0
	goto a5
aU:
	cP = af
	cQ = 1
	cR = 65
	goto C
V:
	af = o
	goto aT
W:
	q = 8471297
	r = p
	goto f
X:
	B = 8471297
	C = aG + 24994992
	goto i
Y:
	q = 8471298
	r = p
	goto f
Z:
	B = 8471298
	C = aH + 24994992
	goto i
aa:
	q = 8471299
	r = p
	goto f
ab:
	B = 8471299
	C = aI + 24994992
	goto i
ac:
	q = 8471300
	r = p
	goto f
ad:
	B = 8471300
	C = aJ + 24994992
	goto i
ae:
	q = 8471301
	r = p
	goto f
af:
	B = 8471301
	C = aK + 24994992
	goto i
ag:
	q = 8471302
	r = p
	goto f
e:
	i = 2
	goto d
h:
	i = H
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	H = bT
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	H = aC
	goto h
k:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[52]))))
	if e3&70 == 0 {
		G = z
		goto j
	}
	bf = base.I32_wrap_i64(z) + d + 1
	d6 = z
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	d7 = d6 + 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[52]))))
	if e5&70 != 0 {
		bf = bf + 1
		d6 = d7
		goto bj
	}
	G = d7
	goto j
s:
	ae = 0
	J = ca
	K = b9
	aB = aw
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((J-58)&255) <= 245 {
		goto bl
	}
	cq = K
bm:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+(d+1)))))
	ae = ae + 1
	J = e1
	K = cq
	aB = aB + 1
	goto bk
g:
	a6 = d + base.I32_wrap_i64(y)
	d3 = y - 1
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3 + 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[52]))))
	if e0&70 != 0 {
		a6 = a6 + 1
		d3 = d4
		goto bn
	}
	bT = d4
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = 0
	goto d
aI:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eX != 187 {
		y = Y
		goto g
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eY != 191 {
		y = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	i = 3
	goto d
aj:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eV != 39 {
		y = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	cm = d + 1
	dZ = 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = dZ + 1
	a3 = cm + 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[52]))))
	if eW&8 != 0 {
		cm = a3
		dZ = aA
		goto bo
	}
	if cn == 39 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	a4 = a3
	bO = aA
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	co = 0
	if base.B2i32(a5 == co)|base.B2i32(a5 == 39) == co {
		goto bs
	}
	d1 = bO
	d2 = base.I64_extend_i32_u(base.B2i32(a5 != 0))
bt:
	i = d2 + d1
	goto d
ak:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[59]))))
	if 2 < uint32(eL) {
		y = Y
		goto g
	}
	aZ = d + 2
	dW = 1
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = dW + 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[59]))))
	if uint32(eM) < 3 {
		aZ = aZ + 1
		dW = n
		goto bu
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[52]))))
	if eN&70 != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(n)-1))))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[58]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[58]))))
	gE = base.I64_rem_s(gC*3^gD<<2^n, int64(127))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gE))+uint32(_consts[63]))))
	if ci != 0 {
		goto bw
	}
E:
	i = n
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cc == 0 {
		goto bx
	}
	cd = cc
	x = 1
	E = aw
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = cd & 255
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[52]))))
	if eH&70 != 0 {
		goto bz
	}
	if base.B2i32(aX != 40)|base.B2i32(E <= 0) == 0 {
		goto bA
	}
	if aX != 58 {
		az = x
		bN = E
		goto F
	}
	dT = x + 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(dT)))))
	if eJ != 58 {
		az = x
		bN = E
		goto F
	}
	dU = dT
	bL = E
bB:
	bM = dU + 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bM)))))
	if cf != 0 {
		cd = cf
		x = bM
		E = bL
		goto by
	}
	az = bM
	bN = bL
F:
	if bN != 0 {
		G = az
		goto j
	}
	dV = az
bC:
	aC = dV
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aW = d + 1
	dQ = aw
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ + 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if 246 <= uint32((eG-58)&255) {
		aW = aW + 1
		dQ = dR
		goto bD
	}
	G = dR
	goto j
bE:
	aV = d + 1
	bJ = 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cb == 0 {
		aC = bJ
		goto m
	}
	dP = bJ + 1
	if cb != 93 {
		aV = aV + 1
		bJ = dP
		goto bF
	}
	bT = dP
	goto r
x:
	b9 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ca != 48 {
		goto s
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eC|32 != 120 {
		goto s
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[52]))))
	if eE&8 == 0 {
		goto s
	}
	aT = d + 3
	bI = 3
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[52]))))
	if eF&8 == 0 {
		goto bH
	}
bI:
	aT = aT + 1
	bI = bI + 1
	goto bG
aG:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((eB-58)&255) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto a
bJ:
	b7 = b1
	bG = 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 == I {
		goto bL
	}
	dO = bG
bM:
	bH = dO + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bH)))))
	if b8 != 0 {
		b7 = b8
		bG = bH
		goto bK
	}
	aC = bH
	goto m
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto a
aq:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ez != 124 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto e
av:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ey != 61 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto e
at:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ex - 61 {
	case 0:
		goto bP
	case 1:
		goto bQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto a
as:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ew - 60 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ev == 61 {
		goto bU
	}
	dN = 1
bV:
	i = dN
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto a
aw:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if et != 42 {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if b4 == 0 {
		goto D
	}
	ab = d + 3
	b5 = b4
	ax = 3
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 42 {
		goto bX
	}
bY:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b6 == 0 {
		dM = ax
		goto G
	}
	ab = ab + 1
	b5 = b6
	ax = ax + 1
	goto bW
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto a
ar:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	b3 = eq - 45
	if b3 != 0 {
		goto bZ
	}
	aS = d + 2
	bF = 2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch er {
	case 0, 10:
		goto b1
	default:
	}
	aS = aS + 1
	bF = bF + 1
	goto b0
an:
	aR = d + 1
	dJ = aw
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = dJ + 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	b2 = 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[52]))))
	if ep&b2 != 0 {
		aR = aR + b2
		dJ = dK
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	H = dK
	goto h
ao:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b1 != 0 {
		goto bJ
	}
	aC = 1
	goto m
ap:
	if I != 93 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	i = 1
	goto d
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if es == 62 {
		goto b5
	}
	dL = 2
b6:
	i = dL
	goto d
bZ:
	if b3 == 17 {
		goto b4
	}
	goto b3
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	H = bF
	goto h
b5:
	dL = 3
	goto b6
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	H = dM
	goto h
b7:
	dM = ax + 1
	goto G
bX:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eu == 47 {
		goto b7
	}
	goto bY
bU:
	dN = 2
	goto bV
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto e
bT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto e
bS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto e
bQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto e
bP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto e
bO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto a
b8:
	if I == 39 {
		goto b9
	}
	bT = ay
	goto r
bL:
	ay = bG + 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ay)))))
	if eA != I {
		goto b8
	}
	dO = ay
	goto bM
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	H = ay
	goto h
bH:
	if aU != 95 {
		O = aU
		z = bI
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto bI
bx:
	dV = 1
	goto bC
bz:
	dU = x
	bL = E + 1
	goto bB
bA:
	aY = d + base.I32_wrap_i64(x) + 1
	bK = x + 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ac == 0 {
		goto cb
	}
	dS = bK + 1
	if ac != 41 {
		goto cc
	}
cd:
	if ac == 41 {
		G = dS
		goto j
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = bK
	goto d
cc:
	ce = 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))))
	if eI&ce == 0 {
		aY = aY + ce
		bK = dS
		goto ca
	}
	goto cd
bv:
	y = n + 1
	goto g
H:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[64]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	goto E
bw:
	cj = ci
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = cj & 255
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[65]))))
	if n != gF {
		goto n
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[66]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[67]))))
	if ch&223 != eP {
		goto n
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[68]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eQ != eR&223 {
		goto n
	}
	if n < 3 {
		goto H
	}
	a1 = d + 2
	a2 = a0 + 24995618
	dX = n - 2
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eS != eT&223 {
		goto n
	}
	ck = 1
	dY = dX - 1
	if base.B2i32(dY == 0) == 0 {
		a1 = a1 + ck
		a2 = a2 + ck
		dX = dY
		goto cf
	}
	goto H
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[69]))))
	if cl != 0 {
		cj = cl
		goto ce
	}
	goto E
bp:
	d0 = 1
	if aA&d0 == 0 {
		d1 = aA
		d2 = d0
		goto bt
	}
	goto bq
bs:
	a4 = a4 + 1
	bO = bO + 1
	goto br
I:
	if N|32 != 101 {
		O = N
		z = F
		goto k
	}
	cw = d + cu
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+1))))
	if uint32((cx-58)&255) <= 245 {
		goto cg
	}
ch:
	if cv == 156 {
		goto ci
	}
cj:
	bd = base.I32_wrap_i64(F) + d + 2
	bS = F + 2
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32((be-58)&255) <= 245 {
		goto cl
	}
cm:
	bd = bd + 1
	bS = bS + 1
	goto ck
J:
	L = cr
	a8 = K
	ba = 154
	bQ = aB
	a7 = L
	cs = a8
	a9 = ba
	bP = bQ
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto cn
	}
	bb = base.I32_wrap_i64(bP)
	d5 = bP
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = bb + 1
	bR = d5 + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+(d+1)))))
	if 245 < uint32((bc-58)&255) {
		bb = ct
		d5 = bR
		goto co
	}
	if bc != 95 {
		cu = ct
		N = bc
		cv = cs
		F = bR
		goto I
	}
	L = 0
	ba = 183
	bQ = bR
	a7 = L
	a9 = ba
	bP = bQ
	goto K
cp:
	cr = 1
	goto J
bl:
	if J == 95 {
		cp = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = cp
		cq = cp
		goto bm
	}
	if J != 46 {
		cu = ae
		N = J
		cv = K
		F = aB
		goto I
	}
	if K != 156 {
		goto cp
	}
	cr = 0
	goto J
cn:
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	L = 1
	a8 = a9
	a7 = L
	cs = a8
	goto K
cg:
	switch cx - 43 {
	case 0, 2:
	default:
		O = N
		z = F
		goto k
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cw+2))))
	if uint32((e2-58)&255) < 246 {
		O = N
		z = F
		goto k
	}
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto cj
cl:
	if be == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto cm
	}
	O = be
	z = bS
	goto k
aJ:
	bg = b0
	goto aK
aL:
	cy = aQ
	goto aM
aN:
	bh = bZ
	goto aO
aP:
	bi = aO
	goto aQ
aR:
	cz = aP
	goto aS
aV:
	bl = P
	Q = t
	goto y
cq:
	cC = P + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cC
	bl = cC
	Q = t - cA
	goto y
aX:
	cB = bk + 1
	if cB != t {
		bk = cB
		goto aW
	}
	goto cq
cr:
	cP = Q
	cQ = cN
	cR = 65
	goto C
q:
	cN = 1
	cO = u + cN
	if cO != 6 {
		u = cO
		goto aY
	}
	goto cr
a0:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[58]))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[58]))))
	if cG != cH {
		cJ = cG
		cK = cH
		goto a1
	}
	ah = 1
	cI = cE - ah
	if uint32(ah) < uint32(cI) {
		ag = ag + ah
		bm = bm + ah
		cE = cI
		goto aZ
	}
	goto a2
a3:
	cM = 5
	goto a4
a6:
	m.StepsLeft = b - 1
	fg = Fn13942(m, f, d8)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto c
	}
	e = fg
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn14486(m, l0, e, l1)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto c
	}
	goto a9
ba:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, e, fm, ai)
	goto bb
bc:
	if bn == 91 {
		goto cs
	}
	aj = bn
ct:
	ak = 1
	al = e
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ak+e))))
	if aj == cW {
		goto cv
	}
	cY = ak
	cZ = cW
cw:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cZ)
	c0 = 1
	ak = cY + c0
	al = al + c0
	goto cu
cs:
	aj = 93
	goto ct
cx:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(fp)
	goto bd
cv:
	cX = ak + 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e+cX))))
	if aj != fo {
		goto cx
	}
	cY = cX
	cZ = aj
	goto cw
z:
	d9 = 12
	aD = base.I64_extend16_s(base.I64_extend_i32_u(am))*d9 + d9
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		goto cy
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(fU) <= uint32(w) {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(fV) <= uint32(w) {
		goto cz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(w) < uint32(fW) {
		goto t
	}
	gG = int64(*(*uint16)(unsafe.Add(a, uint32(f)+318)))
	if uint64(aD) <= uint64(gG) {
		aq = w
		bx = am
		goto L
	}
t:
	m.StepsLeft = b - 1
	fX = Fn13943(m, f, w, aD)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto c
	}
	bw = fX
cA:
	if bw == 0 {
		goto cB
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	aq = bw
	bx = fZ
L:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	h = aq + base.I32_extend16_s(bx)*12
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dj != 0 {
		goto cC
	}
	do = 0
cD:
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(do)
	if v == 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	gi = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	bz = e + gi&1073741823
	D = bz + 1
	if v != 0 {
		goto cF
	}
cG:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(D+v))) = uint8(dp)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	gk = int32(*(*int8)(unsafe.Add(a, uint32(bA)+uint32(_consts[52]))))
	if gk < dp {
		goto cH
	}
cI:
	bB = 0
	gn = m.G0
	R = gn - 16
	m.G0 = R
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dv == bB {
		goto cJ
	}
	dw = 0
	l = bz + 2
	au = 67
	S = bB
	dx = dv
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[58]))))
	j = gp | dw<<8
	if j <= 1668050785 {
		goto cL
	}
	if base.B2i32(j != 1668050786)&base.B2i32(j != 1952807028) != 0 {
		goto u
	}
	dA = 66
cM:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	T = dA
	U = S
	V = gs
v:
	if V != 0 {
		dw = j
		l = l + 1
		au = T
		S = U
		dx = V
		goto cK
	}
	av = T
	W = U
M:
	if h != 0 {
		goto cN
	}
cO:
	m.G0 = R + 16
	gv = base.I32_extend8_s(av)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(gv)
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	gx = gw | 4
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(gx)
cP:
	bE = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	if bE <= 255 {
		goto cQ
	}
cR:
	dI = 1
	gz = bE + dI
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(gz)
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+36)))
	gB = gA + dI
	*(*uint16)(unsafe.Add(a, uint32(g)+36)) = uint16(gB)
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	goto b
cS:
	if bv < 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8530749, k)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto c
	}
	if f == 0 {
		goto N
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(fB) <= uint32(e) {
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(fC) <= uint32(e) {
		goto cT
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(e) < uint32(fE) {
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	goto b
w:
	goto cS
B:
	dc = 1
	dd = base.I32_extend16_s(fr)
	if dd <= dc {
		goto cU
	}
	de = dd
cV:
	ap = 0
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = c7 + ap*12
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(df)+7)))
	if fw != c6 {
		goto P
	}
	fx = *(*int32)(unsafe.Add(a, uint32(df)))
	bs = e
	bt = fx
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bu == dg {
		goto cY
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[58]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[58]))))
	if fy != fz {
		goto P
	}
cZ:
	dh = 1
	bs = bs + dh
	bt = bt + dh
	goto cX
bg:
	if br != 0 {
		goto bh
	}
	bv = c8
	goto w
cU:
	de = dc
	goto cV
c0:
	bv = -1
	goto w
P:
	di = ap + 1
	if di != de {
		ap = di
		goto cW
	}
	goto c0
cY:
	if bu != 0 {
		goto cZ
	}
	bv = ap
	goto w
N:
	fI = *(*int32)(unsafe.Add(a, _consts[70]))
	if fI != 0 {
		goto c1
	}
c2:
	fQ = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[fQ].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto c
	}
	goto b
O:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if fG == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn13922(m, f, e)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto c
	}
	goto b
cT:
	fD = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = e
	goto b
c1:
	fJ = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto c
	}
	fM = 75669648
	fN = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = fN - fK
	fO = 75669684
	fP = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fP - 1
	goto c2
cC:
	dk = dj
	by = e + 1
	dl = 0
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dk&255)+uint32(_consts[58]))))
	dm = gh + dl
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dn != 0 {
		dk = dn
		by = by + 1
		dl = dm
		goto c3
	}
	do = dm
	goto cD
cB:
	if f == 0 {
		goto Q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(f0) <= uint32(e) {
		goto R
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(f1) <= uint32(e) {
		goto c4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(e) < uint32(f3) {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = f4
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	goto b
cy:
	m.StepsLeft = b - 1
	fS = Fn13942(m, f, aD)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto c
	}
	bw = fS
	goto cA
cz:
	if 129 <= uint64(aD) {
		goto t
	}
	aq = w
	bx = am
	goto L
Q:
	f7 = *(*int32)(unsafe.Add(a, _consts[70]))
	if f7 != 0 {
		goto c5
	}
c6:
	gf = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[gf].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto c
	}
	goto b
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if f5 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn13922(m, f, e)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto c
	}
	goto b
c4:
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = e
	goto b
c5:
	f8 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto c
	}
	gb = 75669648
	gc = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = gc - f9
	gd = 75669684
	ge = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ge - 1
	goto c6
cE:
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(cT)
	goto cP
cF:
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, D, gj, v)
	goto cG
cH:
	if bA == 91 {
		goto c7
	}
	ar = bA
c8:
	as = 1
	at = D
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(D+as))))
	if ar == dq {
		goto da
	}
	ds = as
	dt = dq
db:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dt)
	du = 1
	as = ds + du
	at = at + du
	goto c9
c7:
	ar = 93
	goto c8
dc:
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gm)
	goto cI
da:
	dr = as + 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(D+dr))))
	if ar != gl {
		goto dc
	}
	ds = dr
	dt = ar
	goto db
cJ:
	av = 67
	W = bB
	goto M
u:
	if base.B2i32(j != 1919246700)&base.B2i32(j != 1718382433)&base.B2i32(j != 1685026146)|base.B2i32(au != 67) == 0 {
		goto dd
	}
	if j&16777215 != 6909556 {
		dA = au
		goto cM
	}
	av = 68
	W = S
	goto M
de:
	switch au - 67 {
	case 0, 2:
		goto df
	default:
		goto u
	}
cL:
	if j == 1651273570 {
		goto de
	}
	if j != 1667785074 {
		goto u
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	T = 66
	U = l
	V = gq
	goto v
df:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dy == 40 {
		goto dg
	}
	dz = S
dh:
	T = 65
	U = dz
	V = dy
	goto v
dg:
	dz = l
	goto dh
dd:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	T = 69
	U = S
	V = gr
	goto v
cN:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
	bC = 1
	if 66 < uint32(av) {
		X = bC
		goto o
	}
	if W == 0 {
		goto di
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dB == 0 {
		X = bC
		goto o
	}
	dC = dB
	bD = W
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 246 <= uint32((dC-58)&255) {
		goto dk
	}
	dG = bD + 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dH != 0 {
		dC = dH
		bD = dG
		goto dj
	}
	X = bC
o:
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(X)
	goto cO
di:
	X = 5
	goto o
dk:
	m.StepsLeft = b - 1
	gt = Fn14098(m, bD, R+12)
	a = m.M
	b = m.StepsLeft
	dD = 254
	gu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dE = base.I32_div_s(gu, int32(4))
	if dD <= dE {
		goto dl
	}
	dF = dE
dm:
	X = dF + 1
	goto o
dl:
	dF = dD
	goto dm
cQ:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	*(*uint8)(unsafe.Add(a, uint32(g+gy&15)+64)) = uint8(bE)
	goto cR
}
func Fn14971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ad, b, ae, f, af, ag, g, ah, j, ai, aj, D, u, E, i, F int32
	var G, ak, al, am, an, e, ao, ap, H, aq, ar, d, as, at, au, av int32
	var aw, ax, ay, az, aA, k, I, aB, J, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, l, aM, K, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, a6, a7, a8, a9, ba, n int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, N, bo int32
	var bp, O, bq, br, bs, o, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var v, bD, bE, bF, bG, bH, bI, bJ, w, bK, bL, bM, bN, P, bO, bP int32
	var bQ, bR, bS, bT, Q, bU, bV, bW, bX, bY, bZ, R, b0, b1, b2, S int32
	var b3, x, b4, b5, b6, b7, b8, p, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck int32
	var T, cl, U, V, q, W, y, cm, cn, r, z, co, cp, cq, X, A int64
	var Y, cr, B, cs, ct, Z, aa, s, cu, t, cv, cw, ab, cx, C, cy int64
	var ac int64
	_, _, _, _, _, _, _, _, _, _, _ = aO, aU, aW, bf, bh, bo, bx, bz, bR, cd, cf
	ad = m.G0
	b = ad - 144
	m.G0 = b
	if l1 < 2 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	f = Fn14963(m, l0, ae, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	g = b + 42
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(l1 == 2)
	if ai == 0 {
		goto o
	}
p:
	D = 1
	u = D
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = l2 + u<<2
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	G = 514
	if F&G != G {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if ak != 1 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = al
r:
	if e == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	ao = Fn26283(m, e)
	a = m.M
	c = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap == 36 {
		goto s
	}
	if j&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	l = Fn13947(m, 8878847, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn14057(m, l0)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b7 != 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = b8 - 8
	ac = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2 <= uint64(ac) {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	if b9 != 0 {
		goto w
	}
x:
	ch = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	m.T0[ch].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
i:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	m.StepsLeft = c - 1
	Fn14458(m, f)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
g:
	m.G0 = b + 144
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
o:
	aj = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	goto p
y:
	if l1 == 2 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cy) <= uint64(C) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = 93
	*(*uint8)(unsafe.Add(a, uint32(b1+base.I32_wrap_i64(C)))) = uint8(b2)
A:
	S = 0
	m.StepsLeft = c - 1
	Fn14452(m, b+16, S, S)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if j&16 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = 74
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(b4)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	b6 = b5 | 2048
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(b6)
	goto b
h:
	if F&1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	am = Fn13935(m, i, 1)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	goto r
j:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(h) < uint32(bm) {
		goto B
	}
	if h == -2 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn14433(m, l0, e, h)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
s:
	H = 0
	m.StepsLeft = c - 1
	aq = Fn14422(m, f, H, e+1, H)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = aq
	goto j
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cs) <= uint64(B) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+base.I32_wrap_i64(B)))) = uint8(a4)
E:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if a5 == 0 {
		goto F
	}
G:
	L = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	a7 = Fn14422(m, f, L, a6, L)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a9 != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = ba - 8
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	if 2 <= uint64(Z) {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, _consts[70]))
	if bb != 0 {
		goto I
	}
J:
	bj = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	m.T0[bj].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = a7
	goto j
K:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	a1 = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(a1)
	goto c
t:
	d = ao & 1073741823
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(as)
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = int64(*(*uint16)(unsafe.Add(a, uint32(at)+16)))
	if base.B2i32(int64(1)<<(uint(cl)%64)&1347440720 == T) == 0 {
		goto L
	}
	if d == 0 {
		goto K
	}
	k = 0
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	if I != 95 {
		goto N
	}
O:
	J = k + 1
	if d != J {
		k = J
		goto M
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	aC = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aC)
	if 99 <= uint32(d) {
		goto Q
	}
	if d != 0 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(d + 1)
	goto c
L:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	au = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av == 45 {
		goto T
	}
	q = U
U:
	W = 100
	if d == 0 {
		goto V
	}
	y = q + base.I64_extend_i32_u(d)
	if 100 <= uint64(y) {
		goto W
	}
	if d != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	r = y
	z = W
l:
	if uint64(z) <= uint64(r+2) {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 93
	*(*uint16)(unsafe.Add(a, uint32(az+base.I32_wrap_i64(r)))) = uint16(aA)
	co = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co + 2
	goto c
T:
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	aw = 35
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(aw)
	q = V
	goto U
V:
	r = q
	z = W
	goto l
W:
	m.StepsLeft = c - 1
	Fn14423(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	r = cn
	z = cm
	goto l
X:
	base.MemoryCopy(m, g+base.I32_wrap_i64(q), e, d)
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn14423(m, b+16, 8838725, 2)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
aa:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(aE != 91)|base.B2i32(uint32(d) < 3) != 0 {
		goto m
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d+e-1))))
	if aF != 93 {
		goto m
	}
	if 100 <= uint32(d) {
		goto ab
	}
	if d != 0 {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(d)
	goto c
ae:
	if d != k {
		goto aa
	}
	goto P
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[52]))))
	if aB&6 == 0 {
		goto ae
	}
	goto O
Q:
	m.StepsLeft = c - 1
	Fn14423(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
R:
	base.MemoryCopy(m, b+43, e, d)
	goto S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 2
	aH = 8750
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(aH)
	if 98 <= uint32(d) {
		goto af
	}
	if d != 0 {
		goto ag
	}
ah:
	X = base.I64_extend_i32_u(d + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	A = X
	Y = 100
ai:
	if uint64(Y) <= uint64(A+1) {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = 34
	*(*uint8)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(A)))) = uint8(aL)
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr + 1
	goto c
ab:
	m.StepsLeft = c - 1
	Fn14423(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
ac:
	base.MemoryCopy(m, g, e, d)
	goto ad
af:
	m.StepsLeft = c - 1
	Fn14423(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	A = cp
	Y = cq
	goto ai
ag:
	base.MemoryCopy(m, b+44, e, d)
	goto ah
aj:
	m.StepsLeft = c - 1
	Fn14423(m, b+16, 9051781, 1)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
u:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	aO = Fn13985(m, aN, l, -1, K, -1)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[70]))
	if aQ != 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	m.T0[aY].(func(*base.Module, int32))(m, l)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
ak:
	aR = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 75669648
	aV = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = aV - aS
	aW = 75669684
	aX = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = aX - 1
	goto al
D:
	m.StepsLeft = c - 1
	Fn14448(m, b+16, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto E
F:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct - 1
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(n))) = Z - 1
	goto k
I:
	bc = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 75669648
	bg = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = bg - bd
	bh = 75669684
	bi = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bi - 1
	goto J
d:
	R = u + 1
	if R != l1 {
		u = R
		goto q
	}
	goto y
B:
	if l1 == 2 {
		goto am
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = bN + base.I32_wrap_i64(s)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(P-1))))
	if bO&223 == 91 {
		goto e
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cu) <= uint64(s) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s + 1
	bQ = 44
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bQ)
e:
	m.StepsLeft = c - 1
	bR = Fn14451(m, f, h, b+16)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
am:
	if j&D != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	Fn14429(m, f, h, l0, 0)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if j&18 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+h))))
	if uint32(bJ&15) < 11 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = 74
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(bK)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	bM = bL | 2048
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(bM)
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	N = b + 16
	m.StepsLeft = c - 1
	bo = Fn14451(m, f, h, N)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = c - 1
	Fn14452(m, N, O, O)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if br != 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = bs - 8
	aa = *(*int64)(unsafe.Add(a, uint32(o)))
	if 2 <= uint64(aa) {
		goto ap
	}
	bt = *(*int32)(unsafe.Add(a, _consts[70]))
	if bt != 0 {
		goto aq
	}
ar:
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	m.T0[bB].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = 74
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	bF = bE | 2048
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bF)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(o))) = aa - 1
	goto n
aq:
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 75669648
	by = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = by - bv
	bz = 75669684
	bA = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bA - 1
	goto ar
an:
	m.StepsLeft = c - 1
	Fn14448(m, b+16, 44)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bZ+base.I32_wrap_i64(ab)))) = 1819047278
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx + 4
	goto d
C:
	if l1 == 2 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if t == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = bT + base.I32_wrap_i64(t)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Q-1))))
	if bU&223 == 91 {
		goto f
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cv) <= uint64(t) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t + 1
	bW = 44
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bW)
f:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(ab+4) < uint64(cw) {
		goto as
	}
	m.StepsLeft = c - 1
	Fn14423(m, b+16, 8631063, 4)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
at:
	m.StepsLeft = c - 1
	Fn14448(m, b+16, 44)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto f
z:
	m.StepsLeft = c - 1
	Fn14448(m, b+16, 93)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto A
v:
	*(*int64)(unsafe.Add(a, uint32(p))) = ac - 1
	goto i
w:
	ca = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = 75669648
	ce = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ce - cb
	cf = 75669684
	cg = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cg - 1
	goto x
}
func Fn20891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cA, h, bm, cB, am, bn, cC, aK, aL, aM, bo, bp, bq, K, cD int32
	var cE, br, L, cF, cG, bs, f, an, bt, U, bu, aN, bv, y, cH, cI int32
	var bw, bx, by, bz, bA, V, bB, bC, cJ, G, H, N, O, z, c, d int32
	var e, W, X, A, I, P, ao, Q, J, s, t, k, l, w, x, B int32
	var C, aO, Y, n, bD, ap, bE, o, bF, p, cK, u, i, cL, v, j int32
	var aq, q, r, cM, bG, cN, bH, cO, cP, bI, cQ, cR, cS, aP, cT, cU int32
	var cV, ar, cW, as, cX, at, au, bJ, cY, cZ, c0, aQ, aR, aS, aT, c1 int32
	var D, E, bK, bL, bM, aU, bN, bO, c2, c3, bP, c4, c5, bQ, c6, c7 int32
	var c8, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, c9, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, Z, av, aa, aw, ax, ay, az, aA, bb, aB, aC, ab int32
	var ac, ad, ae, af, ag, ah, ai, bc, aD, da, db, aE, b9, dc, dd, R int32
	var ca, cb, bd, aF, be, cc, cd, de, ce, df, cf, dg, cg, ch, dh, aG int32
	var aj, ci, cj, g, ck, di, cl, S, bf, bg, cm, cn, bh, dj, dk, bi int32
	var co, cp, dl, cq, aH, bj, cr, F, cs, dm, aI, ak, bk, al, ct, dn int32
	var do, dp, cu, cv, dq, dr, cw, ds, dt, du, cx, cy, dv, dw, cz, T int32
	var bl, dx, dy, dz, dA, dB, dC, dD, dE int64
	_, _, _, _ = cK, cL, cV, cW
	aJ = 0
	cA = m.G0
	h = cA - 32
	m.G0 = h
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+2756))
	am = l0 + l1*1348
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = aJ
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = bl
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(h)+23)) = aJ
	bn = *(*int32)(unsafe.Add(a, uint32(am)+76))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	aK = base.I32_div_u_s(cC, int32(14))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bo = aL + aM*40
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == aJ {
		goto m
	}
	if aM <= 0 {
		goto c
	}
	L = aL
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(L+14))))
	*(*int32)(unsafe.Add(a, uint32(L+24))) = cF
	cG = int32(*(*int16)(unsafe.Add(a, uint32(L+12))))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = cG
	bs = L + 40
	if uint32(bs) < uint32(bo) {
		L = bs
		goto n
	}
c:
	f = am + 52
	if 0 < bp {
		goto o
	}
p:
	aH = 0
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == aH {
		T = aH
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if cr == 0 {
		T = aH
		goto a
	}
	F = bj
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F+36)))
	dm = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(F+40)))
	al = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	if ak < al {
		goto r
	}
	if ak < aI {
		goto s
	}
t:
	du = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(du)+28))
	if al <= cx {
		goto d
	}
	cy = F + 10
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	dw = dv + int32(uint32(al-cx)>>1)
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(dw)
d:
	cz = F + 44
	if uint32(cz) < uint32(bj+cr*44) {
		F = cz
		goto q
	}
	T = aH
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return T
m:
	if aM <= 0 {
		goto c
	}
	K = aL
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*int16)(unsafe.Add(a, uint32(K+12))))
	*(*int32)(unsafe.Add(a, uint32(K+24))) = cD
	cE = int32(*(*int16)(unsafe.Add(a, uint32(K+14))))
	*(*int32)(unsafe.Add(a, uint32(K+28))) = cE
	br = K + 40
	if uint32(br) < uint32(bo) {
		K = br
		goto u
	}
	goto c
o:
	an = am + 80
	bt = bn >> 31
	U = bn ^ bt - bt
	bu = 0
	aN = bq
	bv = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cH&64 != 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)+36))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(cI)+3)))
	bx = bw >> 31
	if bw^bx-bx != U {
		goto x
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	bz = by >> 31
	if by^bz-bz != U {
		goto y
	}
	bA = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(V)+3)))
	bC = bB >> 31
	if bB^bC-bC != U {
		goto A
	}
	if y != V {
		bA = V
		goto z
	}
	G = V
b:
	H = 0
	N = -32000
	O = 32000
	z = O
	c = bu
	d = G
	e = H
	W = H
	X = H
	A = N
	I = O
	P = O
	ao = H
	Q = N
	J = N
	s = O
	t = N
	k = O
	l = N
	w = O
	x = N
	B = H
	C = H
	aO = bv
	Y = H
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 0 {
		goto B
	}
	bR = z
	bS = W
	bT = X
	bU = A
	bV = I
	bW = P
	bX = Q
	bY = J
	bZ = s
	b0 = t
	b1 = k
	b2 = l
	b3 = w
	b4 = x
	b5 = B
	b6 = C
	b7 = c
C:
	b8 = 0
	Z = b7
	av = bR
	aa = e
	aw = bS
	ax = bT
	ay = bU
	az = bV
	aA = bW
	bb = b8
	aB = bX
	aC = bY
	ab = bZ
	ac = b0
	ad = b1
	ae = b2
	af = b3
	ag = b4
	ah = b5
	ai = b6
	bc = b8
h:
	if d == G {
		goto D
	}
	aD = Y
E:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc|int32(uint32(da&64)>>6) != 0 {
		goto F
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	b9 = aE >> 31
	if aE^b9-b9 == U {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if d == dc {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = av
	c = Z
	d = dd
	e = aa
	W = aw
	X = ax
	A = ay
	I = az
	P = aA
	ao = 0
	Q = aB
	J = aC
	s = ab
	t = ac
	k = ad
	l = ae
	w = af
	x = ag
	B = ah
	C = ai
	Y = aD
	goto e
w:
	G = y
	goto b
x:
	G = y
	goto b
y:
	G = y
	goto b
A:
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+32))
	G = cJ
	goto b
G:
	cq = aN + 4
	if uint32(cq) < uint32(bq+bp<<2) {
		bu = Z
		aN = cq
		bv = aO
		goto v
	}
	goto p
B:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if J < n {
		goto H
	}
	bD = J
I:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bE = ap & 3
	if bE != 0 {
		goto J
	}
	o = bD
K:
	if n < I {
		goto L
	}
	bF = I
M:
	if bE != 0 {
		goto N
	}
	p = bF
O:
	cK = base.B2i32(A < n)
	if A < n {
		goto P
	}
	u = W
Q:
	if A < n {
		goto R
	}
	i = A
S:
	cL = base.B2i32(n < z)
	if n < z {
		goto T
	}
	v = X
U:
	if n < z {
		goto V
	}
	j = z
W:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q < aq {
		goto X
	}
	q = Q
Y:
	if aq < P {
		goto Z
	}
	r = P
aa:
	if ap&64 != 0 {
		goto f
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if aO != cM {
		goto j
	}
	if d == G {
		goto j
	}
	Z = c
	av = j
	aa = e
	aw = u
	ax = v
	ay = i
	az = p
	aA = r
	bb = 1
	aB = q
	aC = o
	ab = s
	ac = t
	ad = k
	ae = l
	af = w
	ag = x
	ah = B
	ai = C
	bc = 1
	goto h
H:
	bD = n
	goto I
J:
	o = J
	goto K
L:
	bF = n
	goto M
N:
	p = I
	goto O
P:
	u = ap
	goto Q
R:
	i = n
	goto S
T:
	v = ap
	goto U
V:
	j = n
	goto W
X:
	q = aq
	goto Y
Z:
	r = aq
	goto aa
ab:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cT == cU {
		goto ac
	}
	if t < q {
		goto ad
	}
	D = t
ae:
	if r < s {
		goto af
	}
	E = s
ag:
	bK = l - k
	bL = 31
	bM = bK >> (uint(bL) % 32)
	aU = i - j
	bN = aU >> (uint(bL) % 32)
	if uint32(aU^bN-bN) < uint32(bK^bM-bM) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bP = 1
	c4 = int32(uint32(D-E) >> (uint(bP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c4)
	c5 = int32(uint32(E+D) >> (uint(bP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(c5)
	bQ = 0
	if base.B2i32((u|v)&3 == bQ)|base.B2i32(aK <= o-p) == bQ {
		goto ai
	}
aj:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aU)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c8
	dx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dB
	aV = j
	aW = u
	aX = v
	aY = i
	aZ = p
	a0 = E
	a1 = D
	a2 = o
	a3 = E
	a4 = D
	a5 = j
	a6 = i
	a7 = p
	a8 = o
	a9 = v
	ba = u
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 - 1
	bR = aV
	bS = aW
	bT = aX
	bU = aY
	bV = aZ
	bW = a0
	bX = a1
	bY = a2
	bZ = a3
	b0 = a4
	b1 = a5
	b2 = a6
	b3 = a7
	b4 = a8
	b5 = a9
	b6 = ba
	b7 = 0
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bH = 1
	cO = int32(uint32(q-r) >> (uint(bH) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
	cP = int32(uint32(r+q) >> (uint(bH) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cP)
	bI = 0
	if base.B2i32((u|v)&3 == bI)|base.B2i32(aK <= o-p) == bI {
		goto ak
	}
al:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	cS = i - j
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cS)
	aP = 0
	Z = aP
	av = j
	aa = c
	aw = u
	ax = v
	ay = i
	az = p
	aA = r
	bb = aP
	aB = q
	aC = o
	ab = r
	ac = q
	ad = j
	ae = i
	af = p
	ag = o
	ah = v
	ai = u
	bc = aP
	goto h
j:
	if e == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bG == cN {
		goto ab
	}
	goto f
ak:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cR = cQ | 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cR)
	goto al
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	cV = base.B2i32(i < l)
	if i < l {
		goto am
	}
	ar = i
an:
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(ar)
	cW = base.B2i32(k < j)
	if k < j {
		goto ao
	}
	as = j
ap:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(as)
	cX = ar - as
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(cX)
	if q < t {
		goto aq
	}
	at = q
ar:
	if s < r {
		goto as
	}
	au = r
at:
	bJ = 1
	cY = int32(uint32(at-au) >> (uint(bJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cY)
	cZ = int32(uint32(au+at) >> (uint(bJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i < l {
		goto au
	}
	aQ = u
av:
	if k < j {
		goto aw
	}
	aR = v
ax:
	if o < x {
		goto ay
	}
	aS = o
az:
	if w < p {
		goto aA
	}
	aT = p
aB:
	c1 = c0&254 | base.B2i32((aQ|aR)&3 != 0)&base.B2i32(aS-aT < aK)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c1)
	aV = as
	aW = aQ
	aX = aR
	aY = ar
	aZ = aT
	a0 = au
	a1 = at
	a2 = aS
	a3 = s
	a4 = t
	a5 = k
	a6 = l
	a7 = w
	a8 = x
	a9 = B
	ba = C
	goto k
am:
	ar = l
	goto an
ao:
	as = k
	goto ap
aq:
	at = t
	goto ar
as:
	au = s
	goto at
au:
	aQ = C
	goto av
aw:
	aR = B
	goto ax
ay:
	aS = x
	goto az
aA:
	aT = w
	goto aB
ad:
	D = q
	goto ae
af:
	E = r
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	bO = 1
	c2 = int32(uint32(D-E) >> (uint(bO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c2)
	c3 = int32(uint32(E+D) >> (uint(bO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(c3)
	aV = j
	aW = u
	aX = v
	aY = i
	aZ = p
	a0 = r
	a1 = q
	a2 = o
	a3 = E
	a4 = D
	a5 = k
	a6 = l
	a7 = w
	a8 = x
	a9 = B
	ba = C
	goto k
ai:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c7 = c6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c7)
	goto aj
D:
	if Y != 0 {
		goto G
	}
	aD = 1
	goto E
F:
	db = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = av
	c = Z
	d = db
	e = aa
	W = aw
	X = ax
	A = ay
	I = az
	P = aA
	ao = bb
	Q = aB
	J = aC
	s = ab
	t = ac
	k = ad
	l = ae
	w = af
	x = ag
	B = ah
	C = ai
	Y = aD
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1001 <= uint32(R) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	if uint32(R) <= 17 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(R) < uint32(aF) {
		aG = bd
		aj = R
		goto g
	}
	be = aF + int32(uint32(aF)>>2) + 4
	if bd == an {
		goto aE
	}
	m.StepsLeft = b - 1
	cf = Fn20723(m, bm, 44, aF, be, bd, h+28)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cg != 0 {
		T = cg
		goto a
	}
	ch = cf
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = be
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = ch
	aj = dh
g:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + ci
	cj = 44
	g = aG + aj*cj
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ck)
	dC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g)+1)) = dC
	di = *(*int32)(unsafe.Add(a, uint32(h)+23))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = di
	dD = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+17)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+9)) = dE
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 32000
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = d
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aE)
	if aa != 0 {
		goto aG
	}
	cl = ck
aH:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bg = bf & 3
	if bg != 0 {
		goto aI
	}
	cm = S
aJ:
	if bg != 0 {
		goto aK
	}
	cn = S
aL:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if d == dj {
		goto aM
	}
	co = g
	cp = ci
aN:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = S
	c = co
	d = dl
	e = cl
	W = bf
	X = bf
	A = S
	I = cn
	P = bh
	ao = cp
	Q = bh
	J = cm
	s = ab
	t = ac
	k = ad
	l = ae
	w = af
	x = ag
	B = ah
	C = ai
	aO = aE
	Y = aD
	goto e
aC:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	T = ca
	goto a
aD:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cb != 0 {
		aG = cb
		aj = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	aG = an
	aj = R
	goto g
aE:
	cc = 0
	m.StepsLeft = b - 1
	cd = Fn20723(m, bm, 44, cc, be, cc, h+28)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ce != 0 {
		T = ce
		goto a
	}
	base.MemoryCopy(m, cd, an, int32(792))
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = df
	goto aF
l:
	m.StepsLeft = b
	return 0
aG:
	cl = g - cj
	goto aH
aI:
	cm = -32000
	goto aJ
aK:
	cn = 32000
	goto aL
aM:
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(bh)
	if bg != 0 {
		goto aO
	}
aP:
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(bi)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(S)
	co = bi
	cp = bi
	goto aN
aO:
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dk)
	goto aP
r:
	if aI < ak {
		goto aQ
	}
aR:
	dp = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(dp)+28))
	if cu <= al {
		goto d
	}
	cv = F + 10
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	dr = dq + int32(uint32(cu-al)>>1)
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(dr)
	goto d
aQ:
	ct = F + 10
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	do = dn + int32(uint32(ak-aI)>>1)
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(do)
	goto aR
s:
	cw = F + 10
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	dt = ds + int32(uint32(aI-ak)>>1)
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(dt)
	goto t
}
func Fn21579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, fr, l, fs, ft, fu, fv, cz, fw, cA, fx, fy, fz, fA, cB, aO int32
	var aP, fB, cC, cD, fC, aQ, k, fD, t, fE, cE, cF, cG, cH, cI, cJ int32
	var aR, fF, n, i, cK, cL, cM, cN, cO, fG, fH, fI, cP, cQ, fJ, fK int32
	var g, aS, c, fL, j, aT, cR, S, cS, T, cT, cU, aU, aV, cV, aW int32
	var cW, aX, fM, aY, u, aZ, fN, fO, a0, cX, U, cY, V, cZ, c0, a1 int32
	var a2, c1, a3, c2, a4, fP, a5, v, a6, fQ, fR, a7, c3, W, c4, X int32
	var c5, c6, a8, a9, c7, ba, c8, bb, fS, bc, w, bd, fT, fU, be, c9 int32
	var Y, da, Z, db, dc, bf, bg, dd, bh, de, bi, fV, bj, x, bk, fW int32
	var fX, bl, df, aa, dg, ab, dh, di, bm, bn, dj, bo, dk, bp, fY, bq int32
	var y, br, fZ, bs, dl, ac, dm, ad, dn, do, bt, bu, dp, bv, dq, bw int32
	var f0, bx, z, by, f1, f2, bz, dr, ae, ds, af, dt, du, bA, bB, dv int32
	var bC, dw, bD, f3, bE, A, bF, f4, B, ag, dx, ah, dy, ai, dz, dA int32
	var bG, bH, dB, bI, dC, bJ, f5, bK, C, bL, f6, f7, f8, f9, ga, gb int32
	var d, aj, bM, dD, ak, dE, al, dF, dG, bN, bO, dH, bP, dI, bQ, gc int32
	var bR, D, bS, gd, E, am, dJ, an, dK, ao, dL, dM, bT, bU, dN, bV int32
	var dO, bW, ge, bX, F, bY, gf, gg, e, ap, bZ, dP, aq, dQ, ar, dR int32
	var dS, b0, b1, dT, b2, dU, b3, gh, b4, G, b5, gi, H, as, dV, at int32
	var dW, au, dX, dY, b6, b7, dZ, b8, d0, b9, gj, ca, I, cb, gk, gl int32
	var gm, gn, gp, gq, f, av, cc, d1, aw, d2, ax, d3, d4, cd, ce, d5 int32
	var cf, d6, cg, gr, ch, J, ci, gs, K, ay, d7, az, d8, aA, d9, ea int32
	var cj, ck, eb, cl, ec, cm, gt, cn, L, co, gu, gv, gw, ed, gx, gy int32
	var gz, p, gA, aB, cp, gB, gC, gD, aC, aD, ee, aE, ef, eg, eh, ei int32
	var gE, gF, gG, aF, aG, aH, ej, ek, gH, gI, gJ, gK, gL, q, el, gM int32
	var h, em, en, eo, r, ep, eq, s, aI, cq, er, es, cr, et, eu, ev int32
	var ew, cs, ex, gN, ey, ez, eA, ct, eB, gO, eC, eD, N, gP, cu, eE int32
	var eF, eG, aJ, gQ, o, eH, cv, eI, eJ, eK, eL, cw, eM, aK, eN, O int32
	var aL, eO, eP, eQ, eR, eS, eT, eU, eV, cx, eW, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, aM, P, g1, g2, Q, aN, eX, g3, R int32
	var g4, eY, g5, eZ, g6, g7, e0, g8, e1, g9, ha, e2, hb, e3, hc, hd int64
	var e4, he, e5, hf, hg, e6, hh, e7, hi, hj, e8, hk, e9, hl, hm, fa int64
	var hn, fb, ho, hp, fc, hq, fd, hr, hs, fe, ht, ff, hu, hv, fg, hw int64
	var fh, hx, hy, fi, hz, fj, hA, hB, fk, hC, fl, hD, hE, fm, hF, fn int64
	var hG, hH, fo, hI, fp, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, fq, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	_, _ = fG, gv
	cy = 0
	fr = m.G0
	l = fr - 48
	m.G0 = l
	if l0 == cy {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fs == 0 {
		goto R
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ft) < 4 {
		goto S
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fu != 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if fv == 0 {
		goto m
	}
	k = -18
a:
	if k != 0 {
		R = k
		goto c
	}
	if 2 < uint32(l1) {
		R = -26
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = l1
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fD
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = t
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fE
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cG = t << 3
	if uint32(cG) < uint32(cF) {
		goto T
	}
	cH = cG
U:
	cI = 2
	cJ = t << (uint(cI) % 32)
	aR = base.I32_div_u_s(cH, cJ)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aR << (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aR * cJ
	if uint32(t) < uint32(cE) {
		goto V
	}
W:
	fF = m.G0
	n = fF - 80
	m.G0 = n
	i = l + 4
	cK = 0
	if base.B2i32(i == cK)|base.B2i32(l0 == cK) != 0 {
		q = -25
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l0
	cL = -22
	cM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 4194303 < uint32(cM) {
		q = cL
		goto d
	}
	cN = cM << 10
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cO != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	cP = Fn26295(m, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	cQ = cP
Y:
	if cQ == 0 {
		q = cL
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fK = m.G0
	g = fK - 256
	m.G0 = g
	aS = 0
	if base.B2i32(n == aS)|base.B2i32(l0 == aS) == aS {
		goto Z
	}
aa:
	m.G0 = g + 256
	ed = 0
	gx = *(*int32)(unsafe.Add(a, _consts[75]))
	if gx != 0 {
		goto ab
	}
ac:
	gz = m.G0
	p = gz - 1024
	m.G0 = p
	gA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if gA != 0 {
		goto ad
	}
ae:
	gI = *(*int32)(unsafe.Add(a, _consts[75]))
	if gI != 0 {
		goto af
	}
ag:
	m.G0 = p + 1024
	gK = *(*int32)(unsafe.Add(a, _consts[75]))
	if gK == 0 {
		q = ed
		goto d
	}
	m.StepsLeft = b - 1
	Fn21584(m, n, 72)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	q = ed
d:
	m.G0 = n + 80
	if q != 0 {
		R = q
		goto c
	}
	el = 0
	gM = m.G0
	h = gM - 80
	m.G0 = h
	em = -25
	if i == el {
		aJ = em
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if en == 0 {
		aJ = em
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eo != 0 {
		goto ah
	}
ai:
	aJ = 0
n:
	m.G0 = h + 80
	if aJ != 0 {
		R = aJ
		goto c
	}
	gQ = m.G0
	o = gQ - 2048
	m.G0 = o
	eH = 0
	if base.B2i32(l0 == eH)|base.B2i32(i == eH) != 0 {
		goto e
	}
	cv = 1024
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eK = eJ << 10
	base.MemoryCopy(m, o+cv, eI+eK-cv, cv)
	eL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if 2 <= uint32(eL) {
		goto aj
	}
ak:
	cx = 1024
	eW = o + cx
	base.MemoryCopy(m, o, eW, cx)
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn21597(m, gR, gS, o, cx)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, _consts[75]))
	if gU != 0 {
		goto al
	}
am:
	gX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = gY
	aN = gX << 10
f:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if eX != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn26296(m, Q)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = o + 2048
	R = 0
c:
	m.G0 = l + 48
	m.StepsLeft = b
	return R
Q:
	k = -25
	goto a
R:
	k = -1
	goto a
S:
	k = -2
	goto a
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fw == 0 {
		goto ao
	}
	if uint32(cz) < 8 {
		goto ap
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fx != 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fy == 0 {
		goto o
	}
	k = -20
	goto a
ao:
	if cz != 0 {
		goto aq
	}
	cA = -6
ar:
	k = cA
	goto a
aq:
	cA = -19
	goto ar
ap:
	k = -6
	goto a
o:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fz != 0 {
		goto as
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fA != 0 {
		k = -21
		goto a
	}
as:
	cB = -14
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(aO) < 8 {
		aQ = cB
		goto g
	}
	if 2097152 < uint32(aO) {
		goto at
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aO) < uint32(aP<<3) {
		aQ = cB
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fB == 0 {
		goto au
	}
	if aP == 0 {
		goto av
	}
	if 16777215 < uint32(aP) {
		goto aw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cC == 0 {
		goto ax
	}
	if 16777215 < uint32(cC) {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if fC != 0 {
		goto az
	}
	if cD == 0 {
		goto p
	}
	k = -24
	goto a
g:
	k = aQ
	goto a
at:
	k = -15
	goto a
au:
	k = -12
	goto a
av:
	k = -16
	goto a
aw:
	k = -17
	goto a
ax:
	k = -28
	goto a
ay:
	k = -29
	goto a
p:
	aQ = 0
	goto g
az:
	if cD != 0 {
		goto p
	}
	k = -23
	goto a
T:
	cH = cF
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = t
	goto W
X:
	m.StepsLeft = b - 1
	fG = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, i, cN)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH == 0 {
		fI = *(*int32)(unsafe.Add(a, uint32(i)))
		cQ = fI
		goto Y
	}
b:
	m.StepsLeft = b
	return 0
Z:
	c = g + 16
	if c != 0 {
		goto aA
	}
aB:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fL
	j = g + 12
	aT = 4
	cR = 0
	if base.B2i32(c == cR)|base.B2i32(j == cR) != 0 {
		goto q
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if g4 != 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(S+aT) < 129 {
		aY = j
		u = aT
		aZ = S
		goto r
	}
	cS = g + 112
	T = 128 - S
	if T != 0 {
		goto aC
	}
aD:
	eY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eY + 128
	g5 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g5 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(eY)))
	m.StepsLeft = b - 1
	Fn21595(m, c, cS)
	a = m.M
	b = m.StepsLeft
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cT
	cU = j + T
	aU = aT - T
	if uint32(aU) < 129 {
		aY = cU
		u = aU
		aZ = cT
		goto r
	}
	aV = cU
	cV = aU
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eZ + 128
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g6 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(eZ)))
	m.StepsLeft = b - 1
	Fn21595(m, c, aV)
	a = m.M
	b = m.StepsLeft
	aW = 128
	cW = aV + aW
	aX = cV - aW
	if uint32(aW) < uint32(aX) {
		aV = cW
		cV = aX
		goto aE
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+224))
	aY = cW
	u = aX
	aZ = fM
r:
	if u != 0 {
		goto aF
	}
aG:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fN + u
q:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fO
	a0 = 4
	cX = 0
	if base.B2i32(c == cX)|base.B2i32(j == cX) != 0 {
		goto s
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if g7 != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(U+a0) < 129 {
		a5 = j
		v = a0
		a6 = U
		goto t
	}
	cY = g + 112
	V = 128 - U
	if V != 0 {
		goto aH
	}
aI:
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e0 + 128
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g8 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e0)))
	m.StepsLeft = b - 1
	Fn21595(m, c, cY)
	a = m.M
	b = m.StepsLeft
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cZ
	c0 = j + V
	a1 = a0 - V
	if uint32(a1) < 129 {
		a5 = c0
		v = a1
		a6 = cZ
		goto t
	}
	a2 = c0
	c1 = a1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e1 + 128
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g9 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e1)))
	m.StepsLeft = b - 1
	Fn21595(m, c, a2)
	a = m.M
	b = m.StepsLeft
	a3 = 128
	c2 = a2 + a3
	a4 = c1 - a3
	if uint32(a3) < uint32(a4) {
		a2 = c2
		c1 = a4
		goto aJ
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a5 = c2
	v = a4
	a6 = fP
t:
	if v != 0 {
		goto aK
	}
aL:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fQ + v
s:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fR
	a7 = 4
	c3 = 0
	if base.B2i32(c == c3)|base.B2i32(j == c3) != 0 {
		goto u
	}
	ha = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if ha != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(W+a7) < 129 {
		bc = j
		w = a7
		bd = W
		goto v
	}
	c4 = g + 112
	X = 128 - W
	if X != 0 {
		goto aM
	}
aN:
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e2 + 128
	hb = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hb + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e2)))
	m.StepsLeft = b - 1
	Fn21595(m, c, c4)
	a = m.M
	b = m.StepsLeft
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = c5
	c6 = j + X
	a8 = a7 - X
	if uint32(a8) < 129 {
		bc = c6
		w = a8
		bd = c5
		goto v
	}
	a9 = c6
	c7 = a8
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e3 + 128
	hc = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hc + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e3)))
	m.StepsLeft = b - 1
	Fn21595(m, c, a9)
	a = m.M
	b = m.StepsLeft
	ba = 128
	c8 = a9 + ba
	bb = c7 - ba
	if uint32(ba) < uint32(bb) {
		a9 = c8
		c7 = bb
		goto aO
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bc = c8
	w = bb
	bd = fS
v:
	if w != 0 {
		goto aP
	}
aQ:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fT + w
u:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fU
	be = 4
	c9 = 0
	if base.B2i32(c == c9)|base.B2i32(j == c9) != 0 {
		goto w
	}
	hd = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hd != 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(Y+be) < 129 {
		bj = j
		x = be
		bk = Y
		goto x
	}
	da = g + 112
	Z = 128 - Y
	if Z != 0 {
		goto aR
	}
aS:
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e4 + 128
	he = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = he + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e4)))
	m.StepsLeft = b - 1
	Fn21595(m, c, da)
	a = m.M
	b = m.StepsLeft
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = db
	dc = j + Z
	bf = be - Z
	if uint32(bf) < 129 {
		bj = dc
		x = bf
		bk = db
		goto x
	}
	bg = dc
	dd = bf
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e5 + 128
	hf = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hf + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e5)))
	m.StepsLeft = b - 1
	Fn21595(m, c, bg)
	a = m.M
	b = m.StepsLeft
	bh = 128
	de = bg + bh
	bi = dd - bh
	if uint32(bh) < uint32(bi) {
		bg = de
		dd = bi
		goto aT
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bj = de
	x = bi
	bk = fV
x:
	if x != 0 {
		goto aU
	}
aV:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fW + x
w:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fX
	bl = 4
	df = 0
	if base.B2i32(c == df)|base.B2i32(j == df) != 0 {
		goto y
	}
	hg = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hg != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(aa+bl) < 129 {
		bq = j
		y = bl
		br = aa
		goto z
	}
	dg = g + 112
	ab = 128 - aa
	if ab != 0 {
		goto aW
	}
aX:
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e6 + 128
	hh = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hh + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e6)))
	m.StepsLeft = b - 1
	Fn21595(m, c, dg)
	a = m.M
	b = m.StepsLeft
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dh
	di = j + ab
	bm = bl - ab
	if uint32(bm) < 129 {
		bq = di
		y = bm
		br = dh
		goto z
	}
	bn = di
	dj = bm
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e7 + 128
	hi = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hi + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e7)))
	m.StepsLeft = b - 1
	Fn21595(m, c, bn)
	a = m.M
	b = m.StepsLeft
	bo = 128
	dk = bn + bo
	bp = dj - bo
	if uint32(bo) < uint32(bp) {
		bn = dk
		dj = bp
		goto aY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bq = dk
	y = bp
	br = fY
z:
	if y != 0 {
		goto aZ
	}
a0:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fZ + y
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fJ
	bs = 4
	dl = 0
	if base.B2i32(c == dl)|base.B2i32(j == dl) != 0 {
		goto A
	}
	hj = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hj != 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ac+bs) < 129 {
		bx = j
		z = bs
		by = ac
		goto B
	}
	dm = g + 112
	ad = 128 - ac
	if ad != 0 {
		goto a1
	}
a2:
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e8 + 128
	hk = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hk + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e8)))
	m.StepsLeft = b - 1
	Fn21595(m, c, dm)
	a = m.M
	b = m.StepsLeft
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dn
	do = j + ad
	bt = bs - ad
	if uint32(bt) < 129 {
		bx = do
		z = bt
		by = dn
		goto B
	}
	bu = do
	dp = bt
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e9 + 128
	hl = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hl + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e9)))
	m.StepsLeft = b - 1
	Fn21595(m, c, bu)
	a = m.M
	b = m.StepsLeft
	bv = 128
	dq = bu + bv
	bw = dp - bv
	if uint32(bv) < uint32(bw) {
		bu = dq
		dp = bw
		goto a3
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bx = dq
	z = bw
	by = f0
B:
	if z != 0 {
		goto a4
	}
a5:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f1 + z
A:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f2
	bz = 4
	dr = 0
	if base.B2i32(c == dr)|base.B2i32(j == dr) != 0 {
		goto C
	}
	hm = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hm != 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ae+bz) < 129 {
		bE = j
		A = bz
		bF = ae
		goto D
	}
	ds = g + 112
	af = 128 - ae
	if af != 0 {
		goto a6
	}
a7:
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fa + 128
	hn = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hn + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fa)))
	m.StepsLeft = b - 1
	Fn21595(m, c, ds)
	a = m.M
	b = m.StepsLeft
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dt
	du = j + af
	bA = bz - af
	if uint32(bA) < 129 {
		bE = du
		A = bA
		bF = dt
		goto D
	}
	bB = du
	dv = bA
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fb + 128
	ho = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ho + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fb)))
	m.StepsLeft = b - 1
	Fn21595(m, c, bB)
	a = m.M
	b = m.StepsLeft
	bC = 128
	dw = bB + bC
	bD = dv - bC
	if uint32(bC) < uint32(bD) {
		bB = dw
		dv = bD
		goto a8
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bE = dw
	A = bD
	bF = f3
D:
	if A != 0 {
		goto a9
	}
ba:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f4 + A
C:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		goto h
	}
	dx = 0
	if base.B2i32(c == dx)|base.B2i32(B == dx) != 0 {
		goto h
	}
	hp = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hp != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ah+ag) < 129 {
		bK = B
		C = ag
		bL = ah
		goto F
	}
	dy = g + 112
	ai = 128 - ah
	if ai != 0 {
		goto bb
	}
bc:
	fc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fc + 128
	hq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hq + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fc)))
	m.StepsLeft = b - 1
	Fn21595(m, c, dy)
	a = m.M
	b = m.StepsLeft
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dz
	dA = B + ai
	bG = ag - ai
	if uint32(bG) < 129 {
		bK = dA
		C = bG
		bL = dz
		goto F
	}
	bH = dA
	dB = bG
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fd + 128
	hr = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hr + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fd)))
	m.StepsLeft = b - 1
	Fn21595(m, c, bH)
	a = m.M
	b = m.StepsLeft
	bI = 128
	dC = bH + bI
	bJ = dB - bI
	if uint32(bI) < uint32(bJ) {
		bH = dC
		dB = bJ
		goto bd
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bK = dC
	C = bJ
	bL = f5
F:
	if C != 0 {
		goto be
	}
bf:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f6 + C
h:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if f7&1 == 0 {
		goto E
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn21584(m, f8, f9)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
E:
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gb
	d = g + 16
	aj = g + 12
	bM = 4
	dD = 0
	if base.B2i32(d == dD)|base.B2i32(aj == dD) != 0 {
		goto G
	}
	hs = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if hs != 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(ak+bM) < 129 {
		bR = aj
		D = bM
		bS = ak
		goto H
	}
	dE = g + 112
	al = 128 - ak
	if al != 0 {
		goto bg
	}
bh:
	fe = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fe + 128
	ht = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ht + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fe)))
	m.StepsLeft = b - 1
	Fn21595(m, d, dE)
	a = m.M
	b = m.StepsLeft
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = dF
	dG = aj + al
	bN = bM - al
	if uint32(bN) < 129 {
		bR = dG
		D = bN
		bS = dF
		goto H
	}
	bO = dG
	dH = bN
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ff + 128
	hu = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hu + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(ff)))
	m.StepsLeft = b - 1
	Fn21595(m, d, bO)
	a = m.M
	b = m.StepsLeft
	bP = 128
	dI = bO + bP
	bQ = dH - bP
	if uint32(bP) < uint32(bQ) {
		bO = dI
		dH = bQ
		goto bi
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d)+224))
	bR = dI
	D = bQ
	bS = gc
H:
	if D != 0 {
		goto bj
	}
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = gd + D
G:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 0 {
		goto bl
	}
bm:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gg
	e = g + 16
	ap = g + 12
	bZ = 4
	dP = 0
	if base.B2i32(e == dP)|base.B2i32(ap == dP) != 0 {
		goto I
	}
	hy = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if hy != 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(aq+bZ) < 129 {
		b4 = ap
		G = bZ
		b5 = aq
		goto J
	}
	dQ = g + 112
	ar = 128 - aq
	if ar != 0 {
		goto bn
	}
bo:
	fi = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fi + 128
	hz = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hz + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fi)))
	m.StepsLeft = b - 1
	Fn21595(m, e, dQ)
	a = m.M
	b = m.StepsLeft
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dR
	dS = ap + ar
	b0 = bZ - ar
	if uint32(b0) < 129 {
		b4 = dS
		G = b0
		b5 = dR
		goto J
	}
	b1 = dS
	dT = b0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fj + 128
	hA = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hA + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fj)))
	m.StepsLeft = b - 1
	Fn21595(m, e, b1)
	a = m.M
	b = m.StepsLeft
	b2 = 128
	dU = b1 + b2
	b3 = dT - b2
	if uint32(b2) < uint32(b3) {
		b1 = dU
		dT = b3
		goto bp
	}
	gh = *(*int32)(unsafe.Add(a, uint32(e)+224))
	b4 = dU
	G = b3
	b5 = gh
J:
	if G != 0 {
		goto bq
	}
br:
	gi = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = gi + G
I:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as == 0 {
		goto i
	}
	dV = 0
	if base.B2i32(e == dV)|base.B2i32(H == dV) != 0 {
		goto i
	}
	hB = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if hB != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(at+as) < 129 {
		ca = H
		I = as
		cb = at
		goto L
	}
	dW = g + 112
	au = 128 - at
	if au != 0 {
		goto bs
	}
bt:
	fk = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fk + 128
	hC = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hC + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fk)))
	m.StepsLeft = b - 1
	Fn21595(m, e, dW)
	a = m.M
	b = m.StepsLeft
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dX
	dY = H + au
	b6 = as - au
	if uint32(b6) < 129 {
		ca = dY
		I = b6
		cb = dX
		goto L
	}
	b7 = dY
	dZ = b6
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fl + 128
	hD = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hD + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fl)))
	m.StepsLeft = b - 1
	Fn21595(m, e, b7)
	a = m.M
	b = m.StepsLeft
	b8 = 128
	d0 = b7 + b8
	b9 = dZ - b8
	if uint32(b8) < uint32(b9) {
		b7 = d0
		dZ = b9
		goto bu
	}
	gj = *(*int32)(unsafe.Add(a, uint32(e)+224))
	ca = d0
	I = b9
	cb = gj
L:
	if I != 0 {
		goto bv
	}
bw:
	gk = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = gk + I
i:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if gl&2 == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn21584(m, gm, gn)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
K:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gq
	f = g + 16
	av = g + 12
	cc = 4
	d1 = 0
	if base.B2i32(f == d1)|base.B2i32(av == d1) != 0 {
		goto M
	}
	hE = *(*int64)(unsafe.Add(a, uint32(f)+80))
	if hE != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(aw+cc) < 129 {
		ch = av
		J = cc
		ci = aw
		goto N
	}
	d2 = g + 112
	ax = 128 - aw
	if ax != 0 {
		goto bx
	}
by:
	fm = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fm + 128
	hF = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hF + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fm)))
	m.StepsLeft = b - 1
	Fn21595(m, f, d2)
	a = m.M
	b = m.StepsLeft
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = d3
	d4 = av + ax
	cd = cc - ax
	if uint32(cd) < 129 {
		ch = d4
		J = cd
		ci = d3
		goto N
	}
	ce = d4
	d5 = cd
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fn + 128
	hG = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hG + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fn)))
	m.StepsLeft = b - 1
	Fn21595(m, f, ce)
	a = m.M
	b = m.StepsLeft
	cf = 128
	d6 = ce + cf
	cg = d5 - cf
	if uint32(cf) < uint32(cg) {
		ce = d6
		d5 = cg
		goto bz
	}
	gr = *(*int32)(unsafe.Add(a, uint32(f)+224))
	ch = d6
	J = cg
	ci = gr
N:
	if J != 0 {
		goto bA
	}
bB:
	gs = *(*int32)(unsafe.Add(a, uint32(f)+224))
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = gs + J
M:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K != 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	gv = Fn21596(m, g+16, n, 64)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto b
	}
	goto aa
aA:
	base.MemoryFill(m, c - -64, int32(0), int32(176))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c))) = 7640891576939301192
	goto aB
aC:
	base.MemoryCopy(m, S+cS, j, T)
	goto aD
aF:
	base.MemoryCopy(m, c+aZ+96, aY, u)
	goto aG
aH:
	base.MemoryCopy(m, U+cY, j, V)
	goto aI
aK:
	base.MemoryCopy(m, c+a6+96, a5, v)
	goto aL
aM:
	base.MemoryCopy(m, W+c4, j, X)
	goto aN
aP:
	base.MemoryCopy(m, c+bd+96, bc, w)
	goto aQ
aR:
	base.MemoryCopy(m, Y+da, j, Z)
	goto aS
aU:
	base.MemoryCopy(m, c+bk+96, bj, x)
	goto aV
aW:
	base.MemoryCopy(m, aa+dg, j, ab)
	goto aX
aZ:
	base.MemoryCopy(m, c+br+96, bq, y)
	goto a0
a1:
	base.MemoryCopy(m, ac+dm, j, ad)
	goto a2
a4:
	base.MemoryCopy(m, c+by+96, bx, z)
	goto a5
a6:
	base.MemoryCopy(m, ae+ds, j, af)
	goto a7
a9:
	base.MemoryCopy(m, c+bF+96, bE, A)
	goto ba
bb:
	base.MemoryCopy(m, ah+dy, B, ai)
	goto bc
be:
	base.MemoryCopy(m, c+bL+96, bK, C)
	goto bf
bg:
	base.MemoryCopy(m, ak+dE, aj, al)
	goto bh
bj:
	base.MemoryCopy(m, d+bS+96, bR, D)
	goto bk
bl:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if am == 0 {
		goto j
	}
	dJ = 0
	if base.B2i32(d == dJ)|base.B2i32(E == dJ) != 0 {
		goto j
	}
	hv = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if hv != 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(an+am) < 129 {
		bX = E
		F = am
		bY = an
		goto O
	}
	dK = g + 112
	ao = 128 - an
	if ao != 0 {
		goto bE
	}
bF:
	fg = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fg + 128
	hw = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hw + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fg)))
	m.StepsLeft = b - 1
	Fn21595(m, d, dK)
	a = m.M
	b = m.StepsLeft
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = dL
	dM = E + ao
	bT = am - ao
	if uint32(bT) < 129 {
		bX = dM
		F = bT
		bY = dL
		goto O
	}
	bU = dM
	dN = bT
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fh + 128
	hx = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hx + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fh)))
	m.StepsLeft = b - 1
	Fn21595(m, d, bU)
	a = m.M
	b = m.StepsLeft
	bV = 128
	dO = bU + bV
	bW = dN - bV
	if uint32(bV) < uint32(bW) {
		bU = dO
		dN = bW
		goto bG
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+224))
	bX = dO
	F = bW
	bY = ge
O:
	if F != 0 {
		goto bH
	}
bI:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = gf + F
j:
	goto bm
bE:
	base.MemoryCopy(m, an+dK, E, ao)
	goto bF
bH:
	base.MemoryCopy(m, d+bY+96, bX, F)
	goto bI
bn:
	base.MemoryCopy(m, aq+dQ, ap, ar)
	goto bo
bq:
	base.MemoryCopy(m, e+b5+96, b4, G)
	goto br
bs:
	base.MemoryCopy(m, at+dW, H, au)
	goto bt
bv:
	base.MemoryCopy(m, e+cb+96, ca, I)
	goto bw
bx:
	base.MemoryCopy(m, aw+d2, av, ax)
	goto by
bA:
	base.MemoryCopy(m, f+ci+96, ch, J)
	goto bB
bC:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ay == 0 {
		goto k
	}
	d7 = 0
	if base.B2i32(f == d7)|base.B2i32(K == d7) != 0 {
		goto k
	}
	hH = *(*int64)(unsafe.Add(a, uint32(f)+80))
	if hH != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(az+ay) < 129 {
		cn = K
		L = ay
		co = az
		goto P
	}
	d8 = g + 112
	aA = 128 - az
	if aA != 0 {
		goto bJ
	}
bK:
	fo = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fo + 128
	hI = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hI + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fo)))
	m.StepsLeft = b - 1
	Fn21595(m, f, d8)
	a = m.M
	b = m.StepsLeft
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = d9
	ea = K + aA
	cj = ay - aA
	if uint32(cj) < 129 {
		cn = ea
		L = cj
		co = d9
		goto P
	}
	ck = ea
	eb = cj
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fp + 128
	hJ = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hJ + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fp)))
	m.StepsLeft = b - 1
	Fn21595(m, f, ck)
	a = m.M
	b = m.StepsLeft
	cl = 128
	ec = ck + cl
	cm = eb - cl
	if uint32(cl) < uint32(cm) {
		ck = ec
		eb = cm
		goto bL
	}
	gt = *(*int32)(unsafe.Add(a, uint32(f)+224))
	cn = ec
	L = cm
	co = gt
P:
	if L != 0 {
		goto bM
	}
bN:
	gu = *(*int32)(unsafe.Add(a, uint32(f)+224))
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = gu + L
k:
	goto bD
bJ:
	base.MemoryCopy(m, az+d8, K, aA)
	goto bK
bM:
	base.MemoryCopy(m, f+co+96, cn, L)
	goto bN
ab:
	m.StepsLeft = b - 1
	Fn21584(m, n - -64, 8)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	goto ac
ad:
	aB = 0
	cp = cy
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 0
	m.StepsLeft = b - 1
	Fn21597(m, p, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = -1024
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC + (gC + gD*aB)
	ee = 1024
	aE = p + aC
	hK = *(*int64)(unsafe.Add(a, uint32(aE+ee)))
	*(*int64)(unsafe.Add(a, uint32(aD+ee))) = hK
	ef = 1032
	hL = *(*int64)(unsafe.Add(a, uint32(aE+ef)))
	*(*int64)(unsafe.Add(a, uint32(aD+ef))) = hL
	eg = 1040
	hM = *(*int64)(unsafe.Add(a, uint32(aE+eg)))
	*(*int64)(unsafe.Add(a, uint32(aD+eg))) = hM
	eh = 1048
	hN = *(*int64)(unsafe.Add(a, uint32(aE+eh)))
	*(*int64)(unsafe.Add(a, uint32(aD+eh))) = hN
	ei = aC + 32
	if ei != 0 {
		aC = ei
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 1
	m.StepsLeft = b - 1
	Fn21597(m, p, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	gG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aF = -1024
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aF + (gF + gG*aB)
	aH = p + aF
	hO = *(*int64)(unsafe.Add(a, uint32(aH+1024)))
	*(*int64)(unsafe.Add(a, uint32(aG+2048))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(aH+1032)))
	*(*int64)(unsafe.Add(a, uint32(aG+2056))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(aH+1040)))
	*(*int64)(unsafe.Add(a, uint32(aG+2064))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(aH+1048)))
	*(*int64)(unsafe.Add(a, uint32(aG+2072))) = hR
	ej = aF + 32
	if ej != 0 {
		aF = ej
		goto bQ
	}
	ek = cp + 1
	gH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(ek) < uint32(gH) {
		aB = aB + 1024
		cp = ek
		goto bO
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn21584(m, p, 1024)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto b
	}
	goto ag
ah:
	r = h + 73
	ep = 1
	eq = eo
	s = el
	aI = en
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep != 0 {
		goto bS
	}
	cu = eq
	eE = aI
	eF = 0
bT:
	eG = s + 1
	if uint32(eG) < uint32(cu) {
		ep = eF
		eq = cu
		s = eG
		aI = eE
		goto bR
	}
	goto ai
bS:
	if aI != 0 {
		goto bU
	}
	eA = aI
bV:
	if eA == 0 {
		goto bW
	}
	ct = 0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = eB
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = eB
	gO = 3
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(gO)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	hX = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hX
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ct
	hY = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h))) = hY
	m.StepsLeft = b - 1
	Fn21592(m, i, h)
	a = m.M
	b = m.StepsLeft
	eC = ct + 1
	eD = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(eC) < uint32(eD) {
		ct = eC
		goto bX
	}
	N = eD
l:
	gP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = gP
	eE = N
	eF = N
	goto bT
bU:
	cq = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = fq
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = fq
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cq
	hS = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = hS
	m.StepsLeft = b - 1
	Fn21592(m, i, h+48)
	a = m.M
	b = m.StepsLeft
	er = cq + 1
	es = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(er) < uint32(es) {
		cq = er
		goto bY
	}
	if es == 0 {
		goto bZ
	}
	cr = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = et
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(eu)
	hT = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = hT
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cr
	hU = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hU
	m.StepsLeft = b - 1
	Fn21592(m, i, h+32)
	a = m.M
	b = m.StepsLeft
	ev = cr + eu
	ew = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(ev) < uint32(ew) {
		cr = ev
		goto b0
	}
	if ew == 0 {
		goto b1
	}
	cs = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ex
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = ex
	gN = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	hV = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hV
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cs
	hW = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hW
	m.StepsLeft = b - 1
	Fn21592(m, i, h+16)
	a = m.M
	b = m.StepsLeft
	ey = cs + 1
	ez = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(ey) < uint32(ez) {
		cs = ey
		goto b2
	}
	eA = ez
	goto bV
bZ:
	N = 0
	goto l
b1:
	N = 0
	goto l
bW:
	N = 0
	goto l
aj:
	cw = eJ<<11 + eI - 1024
	eM = 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 1024
	O = o + eN + aK
	hZ = *(*int64)(unsafe.Add(a, uint32(O)))
	aL = aK + cw
	h0 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(O))) = hZ ^ h0
	eO = 8
	eP = O + eO
	h1 = *(*int64)(unsafe.Add(a, uint32(eP)))
	h2 = *(*int64)(unsafe.Add(a, uint32(aL+eO)))
	*(*int64)(unsafe.Add(a, uint32(eP))) = h1 ^ h2
	eQ = 16
	eR = O + eQ
	h3 = *(*int64)(unsafe.Add(a, uint32(eR)))
	h4 = *(*int64)(unsafe.Add(a, uint32(aL+eQ)))
	*(*int64)(unsafe.Add(a, uint32(eR))) = h3 ^ h4
	eS = 24
	eT = O + eS
	h5 = *(*int64)(unsafe.Add(a, uint32(eT)))
	h6 = *(*int64)(unsafe.Add(a, uint32(aL+eS)))
	*(*int64)(unsafe.Add(a, uint32(eT))) = h5 ^ h6
	eU = aK + 32
	if eU != eN {
		aK = eU
		goto b4
	}
	eV = eM + 1
	if eV != eL {
		cw = cw + eK
		eM = eV
		goto b3
	}
	goto ak
b5:
	m.StepsLeft = b - 1
	Fn21584(m, o, 1024)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = g0 << 10
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == 0 {
		Q = P
		aN = aM
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[75]))
	if g1 == 0 {
		Q = P
		aN = aM
		goto f
	}
	m.StepsLeft = b - 1
	Fn21584(m, P, aM)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto b
	}
	Q = P
	aN = aM
	goto f
al:
	m.StepsLeft = b - 1
	Fn21584(m, eW, 1024)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, _consts[75]))
	if gW != 0 {
		goto b5
	}
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int32))(m, Q, aN)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, db, c, dc, aG, bq, ad, aH, dd, ae, de, df, dg, i, dh, di int32
	var dj, dk, aI, br, P, bs, aJ, bt, dl, bu, dm, bv, aK, aL, bw, bx int32
	var by, dn, aM, bz, aN, bA, bB, bC, bD, bE, bF, bG, Q, R, bH, aO int32
	var aP, aQ, bI, bJ, bK, aR, bL, bM, bN, H, aS, aT, aU, aV, aW, aX int32
	var aY, bO, bP, g, bQ, bR, bS, bT, bU, bV, af, bW, ag, ah, do, bX int32
	var dp, aZ, dq, bY, dr, bZ, a0, b0, b1, b2, a1, a2, b3, ds, b4, b5 int32
	var b6, S, T, w, f, b7, ai, r, l, I, o, aj, h, J, ak, K int32
	var al, s, x, U, dt, e, b8, d, b9, a3, du, ca, a4, a5, dv, cb int32
	var dw, dx, dy, am, cc, a6, cd, ce, cf, dz, dA, a7, dB, dC, dD, dE int32
	var dF, dG, dH, dI, an, ao, dJ, cg, dK, V, dL, dM, a8, ap, aq, dN int32
	var ch, ci, W, ar, dO, cj, dP, a9, ck, cl, cm, cn, co, cp, j, p int32
	var y, q, t, z, X, cq, as, cr, cs, L, ct, cu, at, cv, au, av int32
	var cw, dQ, cx, dR, cy, dS, dT, cz, ba, cA, cB, cC, bb, bc, cD, dU int32
	var cE, cF, cG, aw, dV, cH, cI, cJ, bd, be, bf, bg, u, n, N, Y int32
	var ax, v, O, ay, Z, aa, ab, dW, bh, dX, az, aA, aB, bi, aC, cK int32
	var cL, aD, cM, cN, aE, aF, cO, dY, cP, dZ, bj, d0, d1, cQ, cR, cS int32
	var cT, cU, cV, bk, bl, cW, d2, cX, cY, cZ, bm, c0, A, c1, c2, c3 int32
	var B, C, D, E, F, G, c4, c5, bn, bo, bp, d3, c6, c7, c8, c9 int32
	var da, ac int32
	_, _ = dt, dN
	k = 0
	db = m.G0
	c = db - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if l4 == k {
		ac = k
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dc {
		ac = k
		goto d
	}
	aG = 0
	if l2|base.B2i32(l3 == aG) != 0 {
		goto r
	}
	bq = aG
s:
	if bq == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	ad = c + 20
	m.StepsLeft = b - 1
	aH = Fn23152(m, 8668631, l1, ad)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn23154(m, aH, 25348160, 0, ad)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	df = Fn23153(m, ae, 25348181, c+16, ad)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn23153(m, ae, 25348191, c+12, ad)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if ae != 0 {
		goto u
	}
v:
	if aH != 0 {
		goto w
	}
x:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dk != 0 {
		goto y
	}
	aI = 25348080
z:
	br = -1
	m.StepsLeft = b - 1
	P = Fn23265(m, aI, br, 25348098, br)
	a = m.M
	b = m.StepsLeft
	bs = -1
	m.StepsLeft = b - 1
	aJ = Fn23265(m, aI, bs, 25348106, bs)
	a = m.M
	b = m.StepsLeft
	bt = 0
	if base.B2i32(base.B2i32(P == 0)|base.B2i32(aJ == bt) == bt)&base.B2i32(uint32(P) <= uint32(aJ)) != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ac = k
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return ac
r:
	bq = base.B2i32(aG <= l3)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ac = k
	goto d
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn23135(m, ae)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn23135(m, aH)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto x
f:
	bO = 1
	bP = bO
	g = aS
	bQ = bO
	bR = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 0
	if g == bS {
		S = l2
		T = bS
		goto e
	}
	if l3 < g {
		S = l2
		T = g
		goto e
	}
	bT = 0
	if g <= bT {
		S = l2
		T = bT
		goto e
	}
	bU = g & 3
	bV = 0
	if 4 <= uint32(g) {
		goto D
	}
	b1 = l2
	b2 = bV
E:
	a1 = b1
	a2 = H + b2<<1
	b3 = bU
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(ds)
	b4 = 2
	b5 = a1 + b4
	b6 = b3 - 1
	if b6 != 0 {
		a1 = b5
		a2 = a2 + b4
		b3 = b6
		goto F
	}
	S = b5
	T = g
e:
	w = 0
	f = g
	b7 = S
	ai = bP
	r = w
	l = T
	I = w
	o = g
	aj = bQ
	h = w
	J = w
	ak = w
	K = w
	al = w
	s = bR
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l3 - f
	U = 0
	dt = base.B2i32(U < x)
	if U < x {
		goto H
	}
	e = U
I:
	b8 = l2 + f<<1
	if U < x {
		goto J
	}
	d = b7
K:
	if I == aX {
		goto L
	}
	if ai&255 == 0 {
		goto M
	}
	switch J {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
		an = h
	}
R:
	m.StepsLeft = b - 1
	ao = Fn22771(m, an, c+20, l4)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if ao == 0 {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dK <= 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	W = d
	ar = e
k:
	dO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dO == 15 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	cj = Fn21965(m, l0, ao, l1, W, ar, l4)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a9 == 0 {
		goto X
	}
	if cj == 0 {
		goto Y
	}
	cl = a9
Z:
	if U < x {
		goto aa
	}
	cm = W
ab:
	cn = cm
	co = cl
	cp = e
ac:
	j = cn
	p = co + cj
	y = cp
	q = r
	t = 1
	z = an
b:
	if 0 < p {
		goto ad
	}
	if t != 0 {
		bd = f
		be = j
		bf = K
		bg = 1
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f != q {
		goto ae
	}
	cH = 0
af:
	cI = f - cH
	cJ = cI - q
	bd = cI
	be = j
	bf = cJ
	bg = base.B2i32(0 < cJ)
l:
	u = bd
	n = be
	N = bg
	Y = q
	ax = t
	v = aj
	O = z
	ay = J + 1
	Z = ak
	aa = bf
	ab = al
g:
	dW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dW == 15 {
		goto ag
	}
ah:
	if ax == 0 {
		goto ai
	}
	G = u
	c4 = n
	c5 = l
	bn = I
	bo = o
	bp = s
aj:
	if bn < 2 {
		f = G
		b7 = c4
		ai = N
		r = Y
		l = c5
		I = bn
		o = bo
		aj = v
		h = O
		J = ay
		ak = Z
		K = aa
		al = ab
		s = bp
		goto G
	}
	if O != 0 {
		goto ak
	}
al:
	if bp != 0 {
		bP = N
		g = bo
		bQ = v
		bR = 1
		goto C
	}
	c6 = 0
	if base.B2i32(l4 == c6)|base.B2i32(G < c6) != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < c7 {
		goto h
	}
	if G < l3 {
		goto am
	}
	if l3 == G {
		goto an
	}
	c9 = 15
ao:
	da = c9
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = da
h:
	ac = G
	goto d
aq:
	H = i
	aS = aO
	aT = aQ
	aU = 65289
	aV = 65341
	aW = aP
	aX = bH
	aY = 65339
	goto f
y:
	aI = df
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = (aJ - P - 6) >> 1
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch dl {
	case 0:
		goto m
	default:
	case 9:
		goto ar
	}
as:
	bB = -1
	m.StepsLeft = b - 1
	bC = Fn23265(m, i, bB, 25348098, bB)
	a = m.M
	b = m.StepsLeft
	bD = -1
	m.StepsLeft = b - 1
	bE = Fn23265(m, i, bD, 25348106, bD)
	a = m.M
	b = m.StepsLeft
	bF = 0
	if base.B2i32(bC == 0)|base.B2i32(bE == bF) == bF {
		goto at
	}
	goto B
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9
	H = 25348128
	aS = k
	aT = 40
	aU = 41
	aV = 93
	aW = 5
	aX = k
	aY = 91
	goto f
ar:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	dm = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	bv = bu - dm
	if bv|base.B2i32(bu == 0) != 0 {
		aN = bv
		goto n
	}
	aK = i + 2
	aL = 25348130
	bw = 9
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = bw - 1
	if bx == 0 {
		goto av
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	aM = by - dn
	if by == 0 {
		aN = aM
		goto n
	}
	bz = 2
	if aM == 0 {
		aK = aK + bz
		aL = aL + bz
		bw = bx
		goto au
	}
	aN = aM
n:
	bA = aN
aw:
	if bA != 0 {
		goto as
	}
	goto m
av:
	bA = 0
	goto aw
at:
	bG = 1
	Q = (bE - i) >> (uint(bG) % 32)
	R = (bC - i) >> (uint(bG) % 32)
	bH = base.B2i32(Q < R)
	if Q < R {
		goto ax
	}
	aO = R
ay:
	if R < Q {
		goto az
	}
	aP = R
aA:
	aQ = 65288
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bI == aQ {
		bM = i
		goto aB
	}
	bJ = i
	bK = bI
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto aD
	}
	aR = bJ + 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if bL != aQ {
		bJ = aR
		bK = bL
		goto aC
	}
	bM = aR
aB:
	bN = bM
aE:
	if bN != 0 {
		goto aq
	}
	H = i
	aS = aO
	aT = 40
	aU = 41
	aV = 93
	aW = aP
	aX = bH
	aY = 91
	goto f
ax:
	aO = Q
	goto ay
az:
	aP = Q
	goto aA
aD:
	bN = 0
	goto aE
D:
	af = 0
	bW = bV
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = l2 + af
	ah = af + H
	do = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(do)
	bX = 2
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(ah+bX))))
	*(*uint16)(unsafe.Add(a, uint32(ag+bX))) = uint16(dp)
	aZ = 4
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(ah+aZ))))
	*(*uint16)(unsafe.Add(a, uint32(ag+aZ))) = uint16(dq)
	bY = 6
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(ah+bY))))
	*(*uint16)(unsafe.Add(a, uint32(ag+bY))) = uint16(dr)
	bZ = af + 8
	a0 = bW + aZ
	if g&2147483644 != a0 {
		af = bZ
		bW = a0
		goto aF
	}
	b0 = l2 + bZ
	if bU == 0 {
		S = b0
		T = g
		goto e
	}
	b1 = b0
	b2 = a0
	goto E
H:
	e = x
	goto I
J:
	d = b8
	goto K
L:
	if aj == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	a3 = Fn21960(m, l0, l1, d, e, l4)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	u = a3 + f
	n = d
	N = ai
	Y = r
	ax = 0
	v = base.B2i32(0 < a3)
	O = h
	ay = J
	Z = a3
	aa = K
	ab = f
	goto g
aG:
	b9 = 0
	u = f
	n = d
	N = ai
	Y = r
	ax = b9
	v = b9
	O = h
	ay = J
	Z = ak
	aa = K
	ab = al
	goto g
M:
	ca = 0
	u = f
	n = d
	N = ca
	Y = r
	ax = ca
	v = aj
	O = h
	ay = J
	Z = ak
	aa = K
	ab = al
	goto g
Q:
	m.StepsLeft = b - 1
	dG = Fn22821(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if h != 0 {
		goto aH
	}
aI:
	an = dG
	goto R
P:
	m.StepsLeft = b - 1
	dE = Fn21963(m, l0, l1, d, e, l4)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	j = d
	p = dE
	y = e
	q = r
	t = 1
	z = h
	goto b
O:
	m.StepsLeft = b - 1
	dC = Fn21962(m, l0, l1, d, e, l4)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	j = d
	p = dC
	y = e
	q = r
	t = 1
	z = h
	goto b
N:
	a4 = 0
	a5 = 1
	dv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a4 < dv {
		goto aJ
	}
	cb = 0
	if base.B2i32(x <= cb)|d == cb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	m.StepsLeft = b - 1
	Fn22816(m, c+20, l0, c+76)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < dx {
		goto aL
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dy == 0 {
		goto aM
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	dz = Fn21961(m, 8668631, l1, 25348052, 0, cf, cf, d, e, l4)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	a7 = dz
o:
	m.StepsLeft = b - 1
	Fn21831(m, c+20)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	j = d
	p = a7
	y = e
	q = f
	t = a5
	z = h
	goto b
aJ:
	j = d
	p = a4
	y = e
	q = f
	t = a5
	z = h
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = d
	p = a4
	y = e
	q = f
	t = a5
	z = h
	goto b
aL:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	a7 = 0
	goto o
aM:
	am = 0
	if base.B2i32(l4 == am)|0 != 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cc {
		goto i
	}
	if am < e {
		goto aN
	}
	if e == am {
		goto aO
	}
	cd = 15
aP:
	ce = cd
aQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ce
i:
	a7 = am
	goto o
aN:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(d+a6))) = uint16(a6)
	if cc == -124 {
		ce = a6
		goto aQ
	}
	goto i
aO:
	cd = -124
	goto aP
aH:
	m.StepsLeft = b - 1
	Fn22766(m, h)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aI
S:
	cg = 0
	j = d
	p = cg
	y = e
	q = r
	t = cg
	z = an
	goto b
aR:
	m.StepsLeft = b - 1
	V = Fn21961(m, 8668631, l1, 25348199, 0, ao, ao, d, e, l4)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	if V == 0 {
		goto aS
	}
	if V < e {
		goto aT
	}
aU:
	a8 = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	ap = 0
	aq = e - a8
	dN = base.B2i32(aq <= ap)
	if aq <= ap {
		goto aV
	}
	ch = aq
aW:
	if aq <= ap {
		goto aX
	}
	ci = a8
aY:
	W = d + ci<<1
	ar = ch
	goto k
T:
	if base.B2i32(x <= 0)|d != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto U
aS:
	W = d
	ar = e
	goto k
aT:
	dM = 61
	*(*uint16)(unsafe.Add(a, uint32(d+V<<1))) = uint16(dM)
	goto aU
aV:
	ch = ap
	goto aW
aX:
	ci = 0
	goto aY
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto W
X:
	cn = W
	co = 0
	cp = ar
	goto ac
Y:
	ck = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ck
	cl = ck
	goto Z
aa:
	cm = b8
	goto ab
ad:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = X + p
	if y < cq {
		aw = j
		goto j
	}
	as = j
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if aT != cr {
		goto a0
	}
	cs = aY
a1:
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(cs)
a2:
	L = as + 2
	if uint32(L) < uint32(j+p<<1) {
		as = L
		goto aZ
	}
	if X <= 0 {
		aw = L
		goto j
	}
	ct = X & 3
	cu = 0
	if 4 <= uint32(X) {
		goto a3
	}
	cB = L
	cC = cu
a4:
	bb = cB
	bc = P + 6 + cC<<1
	cD = ct
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(dU)
	cE = 2
	cF = bb + cE
	cG = cD - 1
	if cG != 0 {
		bb = cF
		bc = bc + cE
		cD = cG
		goto a5
	}
	aw = cF
j:
	bd = f + cq
	be = aw
	bf = K
	bg = 1
	goto l
a0:
	if cr != aU {
		goto a2
	}
	cs = aV
	goto a1
a3:
	at = 0
	cv = cu
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = L + at
	av = at + P
	cw = 6
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(av+cw))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(dQ)
	cx = 8
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(av+cx))))
	*(*uint16)(unsafe.Add(a, uint32(au+2))) = uint16(dR)
	cy = 4
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(av+10))))
	*(*uint16)(unsafe.Add(a, uint32(au+cy))) = uint16(dS)
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(av+12))))
	*(*uint16)(unsafe.Add(a, uint32(au+cw))) = uint16(dT)
	cz = at + cx
	ba = cv + cy
	if X&2147483644 != ba {
		at = cz
		cv = ba
		goto a6
	}
	cA = L + cz
	if ct == 0 {
		aw = cA
		goto j
	}
	cB = cA
	cC = ba
	goto a4
ae:
	cH = dV
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto ah
ai:
	bh = 0
	if base.B2i32(v == bh)|base.B2i32(N&255 == bh) == bh {
		goto a7
	}
	if I == 0 {
		goto a8
	}
	if u <= 0 {
		B = u
		C = n
		D = l
		E = o
		F = s
		goto c
	}
	if v != 0 {
		goto a9
	}
	A = aa
ba:
	c1 = 0
	if base.B2i32(l2 == c1)|base.B2i32(o == c1) != 0 {
		B = A
		C = n
		D = l
		E = o
		F = s
		goto c
	}
	if l3 < A+o {
		goto bb
	}
	if v != 0 {
		goto bc
	}
	c2 = Y
bd:
	if A <= 0 {
		goto p
	}
	c3 = A << 1
	if c3 == 0 {
		goto p
	}
	base.MemoryCopy(m, l2, l2+c2<<1, c3)
p:
	B = A
	C = n
	D = l
	E = o
	F = s
c:
	G = B
	c4 = C
	c5 = D
	bn = I + 1
	bo = E
	bp = F
	goto aj
a7:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto be
	}
	az = aW
bf:
	aA = l + 3
	aB = az - aA
	bi = aB + u
	if l3 < bi {
		bm = n
		goto q
	}
	aC = l2 + u<<1
	if aB <= 0 {
		goto bg
	}
	cK = 3
	cL = aB & cK
	if uint32(cK) <= uint32(az-l-4) {
		goto bh
	}
	cU = aC
	cV = aA
bi:
	bk = cU
	bl = H + cV<<1
	cW = cL
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(d2)
	cX = 2
	cY = bk + cX
	cZ = cW - 1
	if cZ != 0 {
		bk = cY
		bl = bl + cX
		cW = cZ
		goto bj
	}
	bm = cY
q:
	B = bi
	C = bm
	D = az
	E = o
	F = s
	goto c
be:
	az = dX
	goto bf
bg:
	B = bi
	C = aC
	D = aA
	E = o
	F = s
	goto c
bh:
	aD = 0
	cM = aB & 2147483644
	cN = aA
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aC + aD
	aF = H + l<<1 + aD
	cO = 6
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(aF+cO))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(dY)
	cP = 8
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aF+cP))))
	*(*uint16)(unsafe.Add(a, uint32(aE+2))) = uint16(dZ)
	bj = 4
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aF+10))))
	*(*uint16)(unsafe.Add(a, uint32(aE+bj))) = uint16(d0)
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(aF+12))))
	*(*uint16)(unsafe.Add(a, uint32(aE+cO))) = uint16(d1)
	cQ = aD + cP
	cR = cN + bj
	cS = cM - bj
	if cS != 0 {
		aD = cQ
		cM = cS
		cN = cR
		goto bk
	}
	cT = aC + cQ
	if cL == 0 {
		bm = cT
		goto q
	}
	cU = cT
	cV = cR
	goto bi
a8:
	c0 = 0
	B = c0
	C = n
	D = l
	E = c0
	F = s
	goto c
a9:
	A = Z
	goto ba
bb:
	B = A
	C = n
	D = l
	E = 0
	F = 1
	goto c
bc:
	c2 = ab
	goto bd
ak:
	m.StepsLeft = b - 1
	Fn22766(m, O)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto al
am:
	c8 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+G<<1))) = uint16(c8)
	if c7 == -124 {
		da = c8
		goto ap
	}
	goto h
an:
	c9 = -124
	goto ao
}
func Fn21972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, jT, e, jU, cQ, fl, fm, cR, cS, fn, n, fo, a4, a5, cT, a6 int32
	var cU, cV, fp, Z, a7, a8, aa, jV, fq, fr, fs, ft, G, fu, cW, fv int32
	var fw, jW, fx, ab, fy, a9, fz, fA, jX, jY, jZ, fB, o, ba, bb, cX int32
	var bc, cY, cZ, fC, ac, bd, be, ad, j0, fD, fE, fF, fG, H, fH, c0 int32
	var fI, fJ, j1, fK, ae, fL, bf, bg, bh, fM, fN, fO, f, j, p, g int32
	var h, j2, fP, fQ, c1, c2, fR, q, fS, bi, bj, c3, bk, c4, c5, fT int32
	var af, bl, bm, ag, j3, fU, fV, fW, fX, I, fY, c6, fZ, f0, j4, f1 int32
	var ah, f2, ai, f3, f4, t, j5, u, j6, j7, j8, f5, f6, f7, j9, J int32
	var f8, f9, r, bn, bo, c7, bp, c8, c9, ga, aj, bq, br, ak, ka, gb int32
	var gc, gd, ge, K, gf, da, gg, gh, kb, gi, al, gj, bs, bt, db, kc int32
	var gk, gl, dc, gm, gn, dd, de, df, bu, gp, dg, dh, gq, di, dj, gr int32
	var dk, dl, gs, gt, kd, gu, gv, gw, dm, gx, gy, dn, do, dp, bv, gz int32
	var dq, dr, gA, d, ke, kf, kg, bw, bx, gB, ds, dt, gC, gD, by, bz int32
	var du, bA, dv, dw, gE, am, bB, bC, an, kh, gF, gG, gH, gI, L, gJ int32
	var dx, gK, gL, ki, gM, ao, gN, bD, gO, dy, dz, gP, gQ, bE, bF, dA int32
	var bG, dB, dC, gR, ap, bH, bI, aq, kj, gS, gT, gU, gV, N, gW, dD int32
	var gX, gY, kk, gZ, ar, g0, as, g1, g2, v, kl, w, km, kn, ko, g3 int32
	var g4, g5, kp, O, dE, g6, bJ, bK, dF, bL, dG, dH, g7, at, bM, bN int32
	var au, kq, g8, g9, ha, hb, P, hc, dI, hd, he, kr, hf, av, hg, bO int32
	var hh, bP, bQ, dJ, bR, dK, dL, hi, aw, bS, bT, ax, ks, hj, hk, hl int32
	var hm, Q, hn, dM, ho, hp, kt, hq, ay, hr, bU, ku, az, bV, dN, bW int32
	var dO, dP, hs, aA, bX, bY, aB, kv, ht, hu, hv, hw, R, hx, dQ, hy int32
	var hz, kw, hA, aC, hB, bZ, dR, hC, hD, dS, dT, dU, b0, hE, dV, dW int32
	var hF, hG, x, kx, y, ky, kz, kA, hH, hI, hJ, kB, aD, dX, hK, dY int32
	var hL, hM, aE, hN, hO, dZ, hP, hQ, d0, d1, d2, b1, hR, d3, d4, hS int32
	var kC, d5, kD, c, kE, kF, kG, d6, hT, hU, kH, kI, d7, kJ, kK, b2 int32
	var hV, hW, hX, kL, hY, d8, d9, hZ, b3, b4, ea, b5, eb, ec, h0, aF int32
	var b6, b7, aG, kM, h1, h2, h3, h4, S, h5, ed, h6, h7, kN, h8, aH int32
	var h9, b8, ia, b9, ca, ee, cb, ef, eg, ib, aI, cc, cd, aJ, kO, ic int32
	var id, ie, ig, T, ih, eh, ii, ij, kP, ik, aK, il, ce, ei, im, in int32
	var aL, ej, io, cf, cg, ek, ch, el, em, ip, aM, ci, cj, aN, kQ, iq int32
	var ir, is, it, U, iu, en, iv, iw, kR, ix, aO, iy, ck, kS, kT, kU int32
	var eo, ep, iz, eq, iA, cl, cm, er, cn, es, et, iB, aP, co, cp, aQ int32
	var kV, iC, iD, iE, iF, V, iG, eu, iH, iI, kW, iJ, aR, iK, cq, iL int32
	var kX, aS, cr, ev, cs, ew, kY, aT, ct, cu, aU, kZ, iM, k0, iN, W int32
	var iO, ex, iP, iQ, k1, iR, iS, iT, z, k2, A, k3, k4, k5, iU, iV int32
	var iW, k6, aV, ey, aW, ez, iX, k7, k8, aX, cv, eA, cw, eB, k9, aY int32
	var cx, cy, aZ, la, iY, lb, iZ, X, i0, eC, i1, i2, lc, eD, i3, B int32
	var ld, C, le, lf, lg, i4, i5, i6, lh, s, i7, eE, cz, i8, li, lj int32
	var lk, a0, cA, eF, cB, eG, ll, a1, cC, cD, a2, lm, i9, ln, ja, Y int32
	var jb, eH, jc, jd, lo, je, jf, jg, D, lp, E, lq, lr, ls, jh, ji int32
	var jj, lt, a3, eI, jk, eJ, cE, jl, jm, jn, lu, lv, lw, lx, ly, lz int32
	var cF, cG, eK, jo, eL, jp, jq, eM, eN, eO, cH, jr, eP, eQ, eR, js int32
	var eS, jt, ju, eT, eU, eV, cI, jv, eW, eX, jw, lA, lB, eY, eZ, jx int32
	var lC, jy, e0, jz, jA, e1, e2, e3, cJ, jB, e4, e5, jC, cK, jD, e6 int32
	var jE, jF, e7, e8, e9, cL, jG, fa, fb, jH, lD, jI, lE, jJ, fc, jK int32
	var lF, jL, fd, jM, jN, fe, ff, fg, cM, jO, fh, fi, jP, cN, jQ, k int32
	var i, l, jR, cO, lG, lH int32
	var lI, fj, jS, cP, fk int64
	_, _, _, _ = k1, lc, lo, lG
	F = 0
	jT = m.G0
	e = jT - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = jU
	lI = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = lI
	cQ = -1
	fl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if fm == F {
		bg = cQ
		bh = F
		goto z
	}
	cR = fm
	cS = fl + 1
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fn == 0 {
		goto a5
	}
	fB = cR & 255
	o = e + 12
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ba == 0 {
		goto a6
	}
	bb = ba + 1
	cX = int32(uint32(fB)>>23)&256 + fB
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 0 <= cY {
		goto a7
	}
	if 16 <= uint32(bc) {
		goto a8
	}
	fI = bc
	fJ = bb
a9:
	m.StepsLeft = b - 1
	j1 = Fn21968(m, o, fJ, fI, cX)
	a = m.M
	b = m.StepsLeft
	bf = j1
A:
	if bf&1 != 0 {
		cR = fn
		cS = cS + 1
		goto a4
	}
	bg = cQ
	bh = F
z:
	if 0 < l3 {
		fM = bg
		fN = bh
		fj = 0
		goto ay
	}
	cO = -224
B:
	m.StepsLeft = b - 1
	lG = Fn21966(m, e+12)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto b
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return cO
ay:
	fO = -1
	f = l4
	j = fO
	p = F
	g = fO
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+p<<2)))
	if fN == 0 {
		bt = fM
		goto az
	}
	if p != 0 {
		goto bb
	}
bc:
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if fQ == 0 {
		goto C
	}
	c1 = fQ
	c2 = fP + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if fR == 0 {
		goto be
	}
	f9 = c1 & 255
	r = e + 12
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bn == 0 {
		goto bf
	}
	bo = bn + 1
	c7 = int32(uint32(f9)>>23)&256 + f9
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 0 <= c8 {
		goto bg
	}
	if 16 <= uint32(bp) {
		goto bh
	}
	gg = bp
	gh = bo
bi:
	m.StepsLeft = b - 1
	kb = Fn21968(m, r, gh, gg, c7)
	a = m.M
	b = m.StepsLeft
	bs = kb
D:
	if bs&1 != 0 {
		c1 = fR
		c2 = c2 + 1
		goto bd
	}
C:
	db = 0
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)))
	gl = *(*int32)(unsafe.Add(a, uint32(h)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if base.B2i32(dc == db)|base.B2i32(dc != gm) != 0 {
		dg = dc
		dh = gm
		goto aA
	}
	gn = 1
	dd = gk + gn
	de = gl + gn
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if bu == 0 {
		dg = bu
		dh = df
		goto aA
	}
	gp = 1
	if bu == df {
		dd = dd + gp
		de = de + gp
		goto bj
	}
	dg = bu
	dh = df
aA:
	if dg-dh != 0 {
		goto bk
	}
	gq = db
bl:
	di = db
	dj = gq
	gr = 1
bm:
	if l5 == 1 {
		goto bn
	}
	dk = dj
bo:
	dl = (f + 7) >> 3
	if dl < dk {
		k = f
		i = j
		l = g
		goto a
	}
	gs = gr ^ -1
	gt = 0
	if gs&base.B2i32(di == gt) == gt {
		goto bp
	}
	d = e + 12
	ke = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jS = base.I64_extend_i32_s(ke-kf) | base.I64_extend_i32_u(kg+2)<<59
	bw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gB == 0 {
		goto c
	}
	ds = gB
	dt = bx + 1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gC == 0 {
		goto br
	}
	hh = ds & 255
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP == 0 {
		goto bs
	}
	bQ = bP + 1
	dJ = int32(uint32(hh)>>23)&256 + hh
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dK {
		goto bt
	}
	if 16 <= uint32(bR) {
		goto bu
	}
	ho = bR
	hp = bQ
bv:
	m.StepsLeft = b - 1
	kt = Fn21968(m, d, hp, ho, dJ)
	a = m.M
	b = m.StepsLeft
	bU = kt
E:
	if bU&1 != 0 {
		ds = gC
		dt = dt + 1
		goto bq
	}
c:
	ku = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = ku + base.I32_wrap_i64(jS)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(int64(uint64(jS)>>59)) - 2
	if az == 0 {
		goto bw
	}
	bV = az + 1
	dN = 42
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dO {
		goto bx
	}
	if 16 <= uint32(bW) {
		goto by
	}
	hy = bW
	hz = bV
bz:
	m.StepsLeft = b - 1
	kw = Fn21968(m, d, hz, hy, dN)
	a = m.M
	b = m.StepsLeft
	bZ = kw
F:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if base.B2i32(dR == 0)|base.B2i32(dR != hC) != 0 {
		dV = dR
		dW = hC
		goto aB
	}
	hD = 1
	dS = bx + hD
	dT = bw + hD
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if b0 == 0 {
		dV = b0
		dW = dU
		goto aB
	}
	hE = 1
	if b0 == dU {
		dS = dS + hE
		dT = dT + hE
		goto bA
	}
	dV = b0
	dW = dU
aB:
	if dV-dW != 0 {
		goto bB
	}
	dX = 0
bC:
	if bZ == 2 {
		goto bD
	}
	hK = dX
bE:
	dY = hK
bF:
	hL = dY
	hM = dY & -257
bG:
	aE = hM + dk
	if dl < aE {
		k = f
		i = j
		l = g
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	if base.B2i32(dZ == 0)|base.B2i32(dZ != hP) != 0 {
		d3 = dZ
		d4 = hP
		goto aC
	}
	hQ = 1
	d0 = hN + hQ
	d1 = hO + hQ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if b1 == 0 {
		d3 = b1
		d4 = d2
		goto aC
	}
	hR = 1
	if b1 == d2 {
		d0 = d0 + hR
		d1 = d1 + hR
		goto bH
	}
	d3 = b1
	d4 = d2
aC:
	if d3-d4 == 0 {
		eJ = aE
		goto aD
	}
	hS = 0
	if gs&base.B2i32(hL&256 == hS) == hS {
		goto bI
	}
	d5 = dl - aE
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d5 < kD {
		k = f
		i = j
		l = g
		goto a
	}
	c = e + 12
	kE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d6 = 2
	cP = base.I64_extend_i32_s(kE-kF) | base.I64_extend_i32_u(kG+d6)<<59
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(hU+kH))))
	d7 = *(*int32)(unsafe.Add(a, uint32(hT+kI<<(uint(d6)%32))))
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(hU+kJ))))
	b2 = *(*int32)(unsafe.Add(a, uint32(hT+kK<<(uint(d6)%32))))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	hW = int32(*(*int8)(unsafe.Add(a, uint32(d7))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+1)))
	if hX|kL != 0 {
		goto bJ
	}
	hZ = hW | 128
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 0 {
		goto bK
	}
	b4 = b3 + 1
	ea = int32(uint32(hZ)>>23)&256 + hZ
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= eb {
		goto bL
	}
	if 16 <= uint32(b5) {
		goto bM
	}
	h6 = b5
	h7 = b4
bN:
	m.StepsLeft = b - 1
	kN = Fn21968(m, c, h7, h6, ea)
	a = m.M
	b = m.StepsLeft
	b8 = kN
G:
	if b8&1 == 0 {
		goto aE
	}
	ia = hV | 128
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 == 0 {
		goto bO
	}
	ca = b9 + 1
	ee = int32(uint32(ia)>>23)&256 + ia
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= ef {
		goto bP
	}
	if 16 <= uint32(cb) {
		goto bQ
	}
	ii = cb
	ij = ca
bR:
	m.StepsLeft = b - 1
	kP = Fn21968(m, c, ij, ii, ee)
	a = m.M
	b = m.StepsLeft
	ce = kP
H:
	if ce < 2 {
		goto aE
	}
	je = e + 20
bS:
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = 1
	D = jf + jg
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	E = int32(uint32(lp) >> (uint(jg) % 32))
	if E <= 80 {
		goto bT
	}
	if uint32(E) <= 107 {
		goto bU
	}
	if uint32(E) <= 125 {
		goto bV
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == 126 {
		goto bW
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	a3 = lt | (ji<<16 | jj<<24 | jh<<8)
t:
	eI = a3
aF:
	jk = eI
bX:
	eJ = jk + aE
aD:
	cE = eJ << 3
	if cE == 0 {
		goto bY
	}
	if cE < f {
		goto bZ
	}
	if base.B2i32(f != cE)|base.B2i32(j < 0) != 0 {
		k = f
		i = j
		l = g
		goto a
	}
	if l6 == 1 {
		goto b0
	}
b1:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	eK = *(*int32)(unsafe.Add(a, uint32(l2+j<<2)))
	jo = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	if base.B2i32(eL == 0)|base.B2i32(eL != jp) != 0 {
		eP = eL
		eQ = jp
		goto aG
	}
	jq = 1
	eM = cG + jq
	eN = jo + jq
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if cH == 0 {
		eP = cH
		eQ = eO
		goto aG
	}
	jr = 1
	if cH == eO {
		eM = eM + jr
		eN = eN + jr
		goto b2
	}
	eP = cH
	eQ = eO
aG:
	if eP-eQ != 0 {
		goto b3
	}
	eR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	js = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if base.B2i32(eS == 0)|base.B2i32(eS != jt) != 0 {
		eW = eS
		eX = jt
		goto aH
	}
	ju = 1
	eT = eR + ju
	eU = js + ju
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if cI == 0 {
		eW = cI
		eX = eV
		goto aH
	}
	jv = 1
	if cI == eV {
		eT = eT + jv
		eU = eU + jv
		goto b4
	}
	eW = cI
	eX = eV
aH:
	if eW-eX != 0 {
		goto b5
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if base.B2i32(e6 == 0)|base.B2i32(e6 != jE) != 0 {
		fa = e6
		fb = jE
		goto aI
	}
	jF = 1
	e7 = cK + jF
	e8 = jD + jF
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if cL == 0 {
		fa = cL
		fb = e9
		goto aI
	}
	jG = 1
	if cL == e9 {
		e7 = e7 + jG
		e8 = e8 + jG
		goto b6
	}
	fa = cL
	fb = e9
aI:
	if fa-fb != 0 {
		goto b7
	}
	jP = g & -2
b8:
	cN = jP
aJ:
	if cN&1 != 0 {
		goto b9
	}
	jQ = j
ca:
	k = f
	i = jQ
	l = cN
a:
	jR = p + 1
	if jR != l3 {
		f = k
		j = i
		p = jR
		g = l
		goto ba
	}
	if i < 0 {
		cO = -224
		goto B
	}
	cO = i<<10 | k
	goto B
a5:
	n = e + 12
	fo = (cR | 128) & 255
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a4 == 0 {
		goto cb
	}
	a5 = a4 + 1
	cT = int32(uint32(fo)>>23)&256 + fo
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 <= cU {
		goto cc
	}
	if 16 <= uint32(a6) {
		goto cd
	}
	fv = a6
	fw = a5
ce:
	m.StepsLeft = b - 1
	jW = Fn21968(m, n, fw, fv, cT)
	a = m.M
	b = m.StepsLeft
	a9 = jW
I:
	if a9&1 == 0 {
		bg = cQ
		bh = F
		goto z
	}
	fz = 0
	fA = 1
	if l3 < 2 {
		bg = fz
		bh = fA
		goto z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fM = fz
	fN = fA
	fj = base.I64_extend_i32_s(jX-jY) | base.I64_extend_i32_u(jZ+2)<<59
	goto ay
cb:
	a9 = 0
	goto I
aK:
	a9 = fy&1 ^ 3
	goto I
d:
	a9 = ab
	goto I
J:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fx
	ab = fx
	goto d
cc:
	if a6 != cT {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a5
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cU - cV
	if cU != 0 {
		ab = cV
		goto d
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32(fp) < 32 {
		ab = cV
		goto d
	}
	fy = fp
	goto aK
cd:
	Z = a6
	a7 = a4
	a8 = a5
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = Z & 255
	if uint32(aa) <= 31 {
		goto cg
	}
	if Z&1 != 0 {
		goto J
	}
	if uint32(aa) < 162 {
		G = a8
		goto K
	}
	if uint32(aa) <= 215 {
		G = a7 + 2
		goto K
	}
	if uint32(aa) <= 251 {
		G = a7 + 3
		goto K
	}
	ft = 1
	G = a8 + int32(uint32(Z)>>(uint(ft)%32))&ft + 3
K:
	fu = G + 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 16 <= uint32(cW) {
		Z = cW
		a7 = G
		a8 = fu
		goto cf
	}
	fv = cW
	fw = fu
	goto ce
cg:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cT != jV {
		goto J
	}
	fq = a7 + 2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z - 17
	fr = 1
	if aa != 16 {
		ab = fr
		goto d
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if uint32(fs) < 32 {
		ab = fr
		goto d
	}
	fy = fs
	goto aK
a6:
	bf = 0
	goto A
aL:
	bf = fL&1 ^ 3
	goto A
e:
	bf = ae
	goto A
L:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fK
	ae = fK
	goto e
a7:
	if bc != cX {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bb
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cY - cZ
	if cY != 0 {
		ae = cZ
		goto e
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32(fC) < 32 {
		ae = cZ
		goto e
	}
	fL = fC
	goto aL
a8:
	ac = bc
	bd = ba
	be = bb
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = ac & 255
	if uint32(ad) <= 31 {
		goto ci
	}
	if ac&1 != 0 {
		goto L
	}
	if uint32(ad) < 162 {
		H = be
		goto M
	}
	if uint32(ad) <= 215 {
		H = bd + 2
		goto M
	}
	if uint32(ad) <= 251 {
		H = bd + 3
		goto M
	}
	fG = 1
	H = be + int32(uint32(ac)>>(uint(fG)%32))&fG + 3
M:
	fH = H + 1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 16 <= uint32(c0) {
		ac = c0
		bd = H
		be = fH
		goto ch
	}
	fI = c0
	fJ = fH
	goto a9
ci:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cX != j0 {
		goto L
	}
	fD = bd + 2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac - 17
	fE = 1
	if ad != 16 {
		ae = fE
		goto e
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if uint32(fF) < 32 {
		ae = fE
		goto e
	}
	fL = fF
	goto aL
az:
	if bt < 0 {
		goto C
	}
	di = bt & 384
	dj = bt & 2147483263
	gr = 0
	goto bm
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = base.I32_wrap_i64(int64(uint64(fj)>>59)) - 2
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j2 + base.I32_wrap_i64(fj)
	goto bc
be:
	q = e + 12
	fS = (c1 | 128) & 255
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bi == 0 {
		goto cj
	}
	bj = bi + 1
	c3 = int32(uint32(fS)>>23)&256 + fS
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 <= c4 {
		goto ck
	}
	if 16 <= uint32(bk) {
		goto cl
	}
	fZ = bk
	f0 = bj
cm:
	m.StepsLeft = b - 1
	j4 = Fn21968(m, q, f0, fZ, c3)
	a = m.M
	b = m.StepsLeft
	ai = j4
N:
	if ai < 2 {
		goto C
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f4 = 1
	t = f3 + f4
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	u = int32(uint32(j5) >> (uint(f4) % 32))
	if u <= 80 {
		goto cn
	}
	if uint32(u) <= 107 {
		goto co
	}
	if uint32(u) <= 125 {
		goto cp
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 126 {
		goto cq
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	J = j9 | (f6<<16 | f7<<24 | f5<<8)
u:
	if ai == 2 {
		goto cr
	}
	f8 = J
cs:
	bt = f8
	goto az
cj:
	ai = 0
	goto N
aM:
	ai = f2&1 ^ 3
	goto N
f:
	ai = ah
	goto N
O:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f1
	ah = f1
	goto f
ck:
	if bk != c3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bj
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c4 - c5
	if c4 != 0 {
		ah = c5
		goto f
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if uint32(fT) < 32 {
		ah = c5
		goto f
	}
	f2 = fT
	goto aM
cl:
	af = bk
	bl = bi
	bm = bj
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af & 255
	if uint32(ag) <= 31 {
		goto cu
	}
	if af&1 != 0 {
		goto O
	}
	if uint32(ag) < 162 {
		I = bm
		goto P
	}
	if uint32(ag) <= 215 {
		I = bl + 2
		goto P
	}
	if uint32(ag) <= 251 {
		I = bl + 3
		goto P
	}
	fX = 1
	I = bm + int32(uint32(af)>>(uint(fX)%32))&fX + 3
P:
	fY = I + 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 16 <= uint32(c6) {
		af = c6
		bl = I
		bm = fY
		goto ct
	}
	fZ = c6
	f0 = fY
	goto cm
cu:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if c3 != j3 {
		goto O
	}
	fU = bl + 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = af - 17
	fV = 1
	if ag != 16 {
		ah = fV
		goto f
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if uint32(fW) < 32 {
		ah = fV
		goto f
	}
	f2 = fW
	goto aM
cn:
	J = u - 16
	goto u
co:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	J = j6 | u<<8 - 20736
	goto u
cp:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	J = j7 | (u<<16 | j8<<8) - 7077888
	goto u
cq:
	J = f6<<8 | f7<<16 | f5
	goto u
cr:
	f8 = J | 256
	goto cs
bf:
	bs = 0
	goto D
aN:
	bs = gj&1 ^ 3
	goto D
g:
	bs = al
	goto D
Q:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gi
	al = gi
	goto g
bg:
	if bp != c7 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bo
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c8 - c9
	if c8 != 0 {
		al = c9
		goto g
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32(ga) < 32 {
		al = c9
		goto g
	}
	gj = ga
	goto aN
bh:
	aj = bp
	bq = bn
	br = bo
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aj & 255
	if uint32(ak) <= 31 {
		goto cw
	}
	if aj&1 != 0 {
		goto Q
	}
	if uint32(ak) < 162 {
		K = br
		goto R
	}
	if uint32(ak) <= 215 {
		K = bq + 2
		goto R
	}
	if uint32(ak) <= 251 {
		K = bq + 3
		goto R
	}
	ge = 1
	K = br + int32(uint32(aj)>>(uint(ge)%32))&ge + 3
R:
	gf = K + 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 16 <= uint32(da) {
		aj = da
		bq = K
		br = gf
		goto cv
	}
	gg = da
	gh = gf
	goto bi
cw:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if c7 != ka {
		goto Q
	}
	gb = bq + 2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj - 17
	gc = 1
	if ak != 16 {
		al = gc
		goto g
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if uint32(gd) < 32 {
		al = gc
		goto g
	}
	gj = gd
	goto aN
bk:
	gq = kc
	goto bl
bn:
	dk = dj >> 2
	goto bo
bp:
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gu = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if base.B2i32(dm == gu)|base.B2i32(dm != gx) != 0 {
		dq = dm
		dr = gx
		goto aO
	}
	gy = 1
	dn = gv + gy
	do = gw + gy
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if bv == 0 {
		dq = bv
		dr = dp
		goto aO
	}
	gz = 1
	if bv == dp {
		dn = dn + gz
		do = do + gz
		goto cx
	}
	dq = bv
	dr = dp
aO:
	if dq-dr != 0 {
		goto cy
	}
	gA = gu
cz:
	hL = di
	hM = gA
	goto bG
cy:
	gA = kd
	goto cz
br:
	gD = (ds | 128) & 255
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by == 0 {
		goto cA
	}
	bz = by + 1
	du = int32(uint32(gD)>>23)&256 + gD
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dv {
		goto cB
	}
	if 16 <= uint32(bA) {
		goto cC
	}
	gK = bA
	gL = bz
cD:
	m.StepsLeft = b - 1
	ki = Fn21968(m, d, gL, gK, du)
	a = m.M
	b = m.StepsLeft
	bD = ki
S:
	if bD&1 == 0 {
		goto c
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if gO == 0 {
		goto c
	}
	dy = gO
	dz = bw + 1
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if gP == 0 {
		goto cF
	}
	g6 = dy & 255
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ == 0 {
		goto cG
	}
	bK = bJ + 1
	dF = int32(uint32(g6)>>23)&256 + g6
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dG {
		goto cH
	}
	if 16 <= uint32(bL) {
		goto cI
	}
	hd = bL
	he = bK
cJ:
	m.StepsLeft = b - 1
	kr = Fn21968(m, d, he, hd, dF)
	a = m.M
	b = m.StepsLeft
	bO = kr
T:
	if bO&1 != 0 {
		dy = gP
		dz = dz + 1
		goto cE
	}
	goto c
cA:
	bD = 0
	goto S
aP:
	bD = gN&1 ^ 3
	goto S
h:
	bD = ao
	goto S
U:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gM
	ao = gM
	goto h
cB:
	if bA != du {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dv - dw
	if dv != 0 {
		ao = dw
		goto h
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32(gE) < 32 {
		ao = dw
		goto h
	}
	gN = gE
	goto aP
cC:
	am = bA
	bB = by
	bC = bz
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am & 255
	if uint32(an) <= 31 {
		goto cL
	}
	if am&1 != 0 {
		goto U
	}
	if uint32(an) < 162 {
		L = bC
		goto V
	}
	if uint32(an) <= 215 {
		L = bB + 2
		goto V
	}
	if uint32(an) <= 251 {
		L = bB + 3
		goto V
	}
	gI = 1
	L = bC + int32(uint32(am)>>(uint(gI)%32))&gI + 3
V:
	gJ = L + 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 16 <= uint32(dx) {
		am = dx
		bB = L
		bC = gJ
		goto cK
	}
	gK = dx
	gL = gJ
	goto cD
cL:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if du != kh {
		goto U
	}
	gF = bB + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am - 17
	gG = 1
	if an != 16 {
		ao = gG
		goto h
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if uint32(gH) < 32 {
		ao = gG
		goto h
	}
	gN = gH
	goto aP
cF:
	gQ = (dy | 128) & 255
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE == 0 {
		goto cM
	}
	bF = bE + 1
	dA = int32(uint32(gQ)>>23)&256 + gQ
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dB {
		goto cN
	}
	if 16 <= uint32(bG) {
		goto cO
	}
	gX = bG
	gY = bF
cP:
	m.StepsLeft = b - 1
	kk = Fn21968(m, d, gY, gX, dA)
	a = m.M
	b = m.StepsLeft
	as = kk
W:
	if as <= 1 {
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g2 = 1
	v = g1 + g2
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	w = int32(uint32(kl) >> (uint(g2) % 32))
	if w <= 80 {
		goto cQ
	}
	if uint32(w) <= 107 {
		goto cR
	}
	if uint32(w) <= 125 {
		goto cS
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 126 {
		goto cT
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	O = kp | (g4<<16 | g5<<24 | g3<<8)
v:
	if as == 2 {
		goto cU
	}
	dE = O
cV:
	if 0 <= dE {
		dY = dE
		goto bF
	}
	goto c
cM:
	as = 0
	goto W
aQ:
	as = g0&1 ^ 3
	goto W
i:
	as = ar
	goto W
X:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gZ
	ar = gZ
	goto i
cN:
	if bG != dA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bF
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dB - dC
	if dB != 0 {
		ar = dC
		goto i
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if uint32(gR) < 32 {
		ar = dC
		goto i
	}
	g0 = gR
	goto aQ
cO:
	ap = bG
	bH = bE
	bI = bF
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap & 255
	if uint32(aq) <= 31 {
		goto cX
	}
	if ap&1 != 0 {
		goto X
	}
	if uint32(aq) < 162 {
		N = bI
		goto Y
	}
	if uint32(aq) <= 215 {
		N = bH + 2
		goto Y
	}
	if uint32(aq) <= 251 {
		N = bH + 3
		goto Y
	}
	gV = 1
	N = bI + int32(uint32(ap)>>(uint(gV)%32))&gV + 3
Y:
	gW = N + 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if 16 <= uint32(dD) {
		ap = dD
		bH = N
		bI = gW
		goto cW
	}
	gX = dD
	gY = gW
	goto cP
cX:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if dA != kj {
		goto X
	}
	gS = bH + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap - 17
	gT = 1
	if aq != 16 {
		ar = gT
		goto i
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if uint32(gU) < 32 {
		ar = gT
		goto i
	}
	g0 = gU
	goto aQ
cQ:
	O = w - 16
	goto v
cR:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	O = km | w<<8 - 20736
	goto v
cS:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	O = kn | (w<<16 | ko<<8) - 7077888
	goto v
cT:
	O = g4<<8 | g5<<16 | g3
	goto v
cU:
	dE = O | 256
	goto cV
cG:
	bO = 0
	goto T
aR:
	bO = hg&1 ^ 3
	goto T
j:
	bO = av
	goto T
Z:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hf
	av = hf
	goto j
cH:
	if bL != dF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dG - dH
	if dG != 0 {
		av = dH
		goto j
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if uint32(g7) < 32 {
		av = dH
		goto j
	}
	hg = g7
	goto aR
cI:
	at = bL
	bM = bJ
	bN = bK
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at & 255
	if uint32(au) <= 31 {
		goto cZ
	}
	if at&1 != 0 {
		goto Z
	}
	if uint32(au) < 162 {
		P = bN
		goto aa
	}
	if uint32(au) <= 215 {
		P = bM + 2
		goto aa
	}
	if uint32(au) <= 251 {
		P = bM + 3
		goto aa
	}
	hb = 1
	P = bN + int32(uint32(at)>>(uint(hb)%32))&hb + 3
aa:
	hc = P + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 16 <= uint32(dI) {
		at = dI
		bM = P
		bN = hc
		goto cY
	}
	hd = dI
	he = hc
	goto cJ
cZ:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dF != kq {
		goto Z
	}
	g8 = bM + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at - 17
	g9 = 1
	if au != 16 {
		av = g9
		goto j
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	if uint32(ha) < 32 {
		av = g9
		goto j
	}
	hg = ha
	goto aR
bs:
	bU = 0
	goto E
aS:
	bU = hr&1 ^ 3
	goto E
k:
	bU = ay
	goto E
ab:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hq
	ay = hq
	goto k
bt:
	if bR != dJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dK - dL
	if dK != 0 {
		ay = dL
		goto k
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if uint32(hi) < 32 {
		ay = dL
		goto k
	}
	hr = hi
	goto aS
bu:
	aw = bR
	bS = bP
	bT = bQ
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = aw & 255
	if uint32(ax) <= 31 {
		goto c1
	}
	if aw&1 != 0 {
		goto ab
	}
	if uint32(ax) < 162 {
		Q = bT
		goto ac
	}
	if uint32(ax) <= 215 {
		Q = bS + 2
		goto ac
	}
	if uint32(ax) <= 251 {
		Q = bS + 3
		goto ac
	}
	hm = 1
	Q = bT + int32(uint32(aw)>>(uint(hm)%32))&hm + 3
ac:
	hn = Q + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 16 <= uint32(dM) {
		aw = dM
		bS = Q
		bT = hn
		goto c0
	}
	ho = dM
	hp = hn
	goto bv
c1:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if dJ != ks {
		goto ab
	}
	hj = bS + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw - 17
	hk = 1
	if ax != 16 {
		ay = hk
		goto k
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	if uint32(hl) < 32 {
		ay = hk
		goto k
	}
	hr = hl
	goto aS
bw:
	bZ = 0
	goto F
aT:
	bZ = hB&1 ^ 3
	goto F
l:
	bZ = aC
	goto F
ad:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hA
	aC = hA
	goto l
bx:
	if bW != dN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bV
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dO - dP
	if dO != 0 {
		aC = dP
		goto l
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if uint32(hs) < 32 {
		aC = dP
		goto l
	}
	hB = hs
	goto aT
by:
	aA = bW
	bX = az
	bY = bV
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA & 255
	if uint32(aB) <= 31 {
		goto c3
	}
	if aA&1 != 0 {
		goto ad
	}
	if uint32(aB) < 162 {
		R = bY
		goto ae
	}
	if uint32(aB) <= 215 {
		R = bX + 2
		goto ae
	}
	if uint32(aB) <= 251 {
		R = bX + 3
		goto ae
	}
	hw = 1
	R = bY + int32(uint32(aA)>>(uint(hw)%32))&hw + 3
ae:
	hx = R + 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 16 <= uint32(dQ) {
		aA = dQ
		bX = R
		bY = hx
		goto c2
	}
	hy = dQ
	hz = hx
	goto bz
c3:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if dN != kv {
		goto ad
	}
	ht = bX + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA - 17
	hu = 1
	if aB != 16 {
		aC = hu
		goto l
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	if uint32(hv) < 32 {
		aC = hu
		goto l
	}
	hB = hv
	goto aT
bB:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hG = 1
	x = hF + hG
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	y = int32(uint32(kx) >> (uint(hG) % 32))
	if y <= 80 {
		goto c4
	}
	if uint32(y) <= 107 {
		goto c5
	}
	if uint32(y) <= 125 {
		goto c6
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 126 {
		goto c7
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	aD = kB | (hI<<16 | hJ<<24 | hH<<8)
w:
	dX = aD
	goto bC
c4:
	aD = y - 16
	goto w
c5:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aD = ky | y<<8 - 20736
	goto w
c6:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aD = kz | (y<<16 | kA<<8) - 7077888
	goto w
c7:
	aD = hI<<8 | hJ<<16 | hH
	goto w
bD:
	hK = dX | 256
	goto bE
bI:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eJ = kC + aE
	goto aD
aE:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = lk + base.I32_wrap_i64(cP)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(cP)>>59)) - 2
	if a0 == 0 {
		goto af
	}
	cA = a0 + 1
	eF = 42
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= eG {
		goto c8
	}
	if 16 <= uint32(cB) {
		goto c9
	}
	jc = cB
	jd = cA
da:
	m.StepsLeft = b - 1
	lo = Fn21968(m, c, jd, jc, eF)
	a = m.M
	b = m.StepsLeft
af:
	je = e + 20
	goto bS
db:
	ei = 0
	im = hW
	in = hV
	aL = 0
	ej = d7 + hY
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = base.I32_extend8_s(im) | 128
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf == 0 {
		goto dd
	}
	cg = cf + 1
	ek = int32(uint32(io)>>23)&256 + io
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= el {
		goto de
	}
	if 16 <= uint32(ch) {
		goto df
	}
	iv = ch
	iw = cg
dg:
	m.StepsLeft = b - 1
	kR = Fn21968(m, c, iw, iv, ek)
	a = m.M
	b = m.StepsLeft
	ck = kR
ag:
	if ck&1 != 0 {
		goto dh
	}
	if ei&1 != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d8
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = k8 + d9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	if aX == 0 {
		goto ah
	}
	cv = aX + 1
	eA = 42
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= eB {
		goto dj
	}
	if 16 <= uint32(cw) {
		goto dk
	}
	i1 = cw
	i2 = cv
dl:
	m.StepsLeft = b - 1
	lc = Fn21968(m, c, i2, i1, eA)
	a = m.M
	b = m.StepsLeft
ah:
	eD = 1
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = i3 + eD
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	C = int32(uint32(ld) >> (uint(eD) % 32))
	if C <= 80 {
		goto dm
	}
	if uint32(C) <= 107 {
		goto dn
	}
	if uint32(C) <= 125 {
		goto do
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C == 126 {
		goto dp
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	s = lh | (i5<<16 | i6<<24 | i4<<8)
x:
	if d5 < s {
		eI = s
		goto aF
	}
	if s < aL {
		goto dq
	}
	i7 = s
dr:
	eE = eD
	cz = i7
aU:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if i8 != 0 {
		goto ds
	}
	jk = cz
	goto bX
bJ:
	hY = 1
	d8 = base.I32_wrap_i64(int64(uint64(cP)>>59)) - 2
	d9 = base.I32_wrap_i64(cP)
	goto db
bK:
	b8 = 0
	goto G
aV:
	b8 = h9&1 ^ 3
	goto G
m:
	b8 = aH
	goto G
ai:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h8
	aH = h8
	goto m
bL:
	if b5 != ea {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eb - ec
	if eb != 0 {
		aH = ec
		goto m
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if uint32(h0) < 32 {
		aH = ec
		goto m
	}
	h9 = h0
	goto aV
bM:
	aF = b5
	b6 = b3
	b7 = b4
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aF & 255
	if uint32(aG) <= 31 {
		goto du
	}
	if aF&1 != 0 {
		goto ai
	}
	if uint32(aG) < 162 {
		S = b7
		goto aj
	}
	if uint32(aG) <= 215 {
		S = b6 + 2
		goto aj
	}
	if uint32(aG) <= 251 {
		S = b6 + 3
		goto aj
	}
	h4 = 1
	S = b7 + int32(uint32(aF)>>(uint(h4)%32))&h4 + 3
aj:
	h5 = S + 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 16 <= uint32(ed) {
		aF = ed
		b6 = S
		b7 = h5
		goto dt
	}
	h6 = ed
	h7 = h5
	goto bN
du:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ea != kM {
		goto ai
	}
	h1 = b6 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF - 17
	h2 = 1
	if aG != 16 {
		aH = h2
		goto m
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if uint32(h3) < 32 {
		aH = h2
		goto m
	}
	h9 = h3
	goto aV
bO:
	ce = 0
	goto H
aW:
	ce = il&1 ^ 3
	goto H
n:
	ce = aK
	goto H
ak:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ik
	aK = ik
	goto n
bP:
	if cb != ee {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ef - eg
	if ef != 0 {
		aK = eg
		goto n
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if uint32(ib) < 32 {
		aK = eg
		goto n
	}
	il = ib
	goto aW
bQ:
	aI = cb
	cc = b9
	cd = ca
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aI & 255
	if uint32(aJ) <= 31 {
		goto dw
	}
	if aI&1 != 0 {
		goto ak
	}
	if uint32(aJ) < 162 {
		T = cd
		goto al
	}
	if uint32(aJ) <= 215 {
		T = cc + 2
		goto al
	}
	if uint32(aJ) <= 251 {
		T = cc + 3
		goto al
	}
	ig = 1
	T = cd + int32(uint32(aI)>>(uint(ig)%32))&ig + 3
al:
	ih = T + 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 16 <= uint32(eh) {
		aI = eh
		cc = T
		cd = ih
		goto dv
	}
	ii = eh
	ij = ih
	goto bR
dw:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ee != kO {
		goto ak
	}
	ic = cc + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI - 17
	id = 1
	if aJ != 16 {
		aK = id
		goto n
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	if uint32(ie) < 32 {
		aK = id
		goto n
	}
	il = ie
	goto aW
dd:
	ck = 0
	goto ag
aX:
	ck = iy&1 ^ 3
	goto ag
o:
	ck = aO
	goto ag
am:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ix
	aO = ix
	goto o
de:
	if ch != ek {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cg
	em = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = el - em
	if el != 0 {
		aO = em
		goto o
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if uint32(ip) < 32 {
		aO = em
		goto o
	}
	iy = ip
	goto aX
df:
	aM = ch
	ci = cf
	cj = cg
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aM & 255
	if uint32(aN) <= 31 {
		goto dy
	}
	if aM&1 != 0 {
		goto am
	}
	if uint32(aN) < 162 {
		U = cj
		goto an
	}
	if uint32(aN) <= 215 {
		U = ci + 2
		goto an
	}
	if uint32(aN) <= 251 {
		U = ci + 3
		goto an
	}
	it = 1
	U = cj + int32(uint32(aM)>>(uint(it)%32))&it + 3
an:
	iu = U + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 16 <= uint32(en) {
		aM = en
		ci = U
		cj = iu
		goto dx
	}
	iv = en
	iw = iu
	goto dg
dy:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ek != kQ {
		goto am
	}
	iq = ci + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM - 17
	ir = 1
	if aN != 16 {
		aO = ir
		goto o
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if uint32(is) < 32 {
		aO = ir
		goto o
	}
	iy = is
	goto aX
dh:
	if hX != 0 {
		goto dz
	}
	fk = 0
dA:
	eo = ei
	ep = b2 + hY
	iz = in
	eq = aL
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = base.I32_extend8_s(iz) | 128
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl == 0 {
		goto dC
	}
	cm = cl + 1
	er = int32(uint32(iA)>>23)&256 + iA
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= es {
		goto dD
	}
	if 16 <= uint32(cn) {
		goto dE
	}
	iH = cn
	iI = cm
dF:
	m.StepsLeft = b - 1
	kW = Fn21968(m, c, iI, iH, er)
	a = m.M
	b = m.StepsLeft
	cq = kW
ao:
	if 1 < cq {
		goto dG
	}
	iL = 1
	if eo&iL != 0 {
		ey = iL
		aW = 0
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d8
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = kX + d9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	if aS == 0 {
		goto ap
	}
	cr = aS + 1
	ev = 42
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= ew {
		goto dI
	}
	if 16 <= uint32(cs) {
		goto dJ
	}
	iP = cs
	iQ = cr
dK:
	m.StepsLeft = b - 1
	k1 = Fn21968(m, c, iQ, iP, ev)
	a = m.M
	b = m.StepsLeft
ap:
	iR = 1
dL:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iT = 1
	z = iS + iT
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	A = int32(uint32(k2) >> (uint(iT) % 32))
	if A <= 80 {
		goto dM
	}
	if uint32(A) <= 107 {
		goto dN
	}
	if uint32(A) <= 125 {
		goto dO
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 126 {
		goto dP
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	aV = k6 | (iV<<16 | iW<<24 | iU<<8)
y:
	ey = iR
	aW = aV
dH:
	if d5 < aW {
		eI = aW
		goto aF
	}
	if aW < eq {
		goto dQ
	}
	ez = aW
dR:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if iX != 0 {
		goto dS
	}
	eE = ey
	cz = ez
	goto aU
dz:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fk = base.I64_extend_i32_s(kS-kT) | base.I64_extend_i32_u(kU+2)<<59
	goto dA
dC:
	cq = 0
	goto ao
aY:
	cq = iK&1 ^ 3
	goto ao
p:
	cq = aR
	goto ao
aq:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iJ
	aR = iJ
	goto p
dD:
	if cn != er {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm
	et = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = es - et
	if es != 0 {
		aR = et
		goto p
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if uint32(iB) < 32 {
		aR = et
		goto p
	}
	iK = iB
	goto aY
dE:
	aP = cn
	co = cl
	cp = cm
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP & 255
	if uint32(aQ) <= 31 {
		goto dU
	}
	if aP&1 != 0 {
		goto aq
	}
	if uint32(aQ) < 162 {
		V = cp
		goto ar
	}
	if uint32(aQ) <= 215 {
		V = co + 2
		goto ar
	}
	if uint32(aQ) <= 251 {
		V = co + 3
		goto ar
	}
	iF = 1
	V = cp + int32(uint32(aP)>>(uint(iF)%32))&iF + 3
ar:
	iG = V + 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 16 <= uint32(eu) {
		aP = eu
		co = V
		cp = iG
		goto dT
	}
	iH = eu
	iI = iG
	goto dF
dU:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if er != kV {
		goto aq
	}
	iC = co + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP - 17
	iD = 1
	if aQ != 16 {
		aR = iD
		goto p
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	if uint32(iE) < 32 {
		aR = iD
		goto p
	}
	iK = iE
	goto aY
dG:
	iR = eo
	goto dL
aZ:
	goto ap
q:
	goto ap
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto q
dI:
	if cs != ev {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ew - 1
	if ew != 0 {
		goto q
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if uint32(kY) < 32 {
		goto q
	}
	goto aZ
dJ:
	aT = cs
	ct = aS
	cu = cr
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT & 255
	if uint32(aU) <= 31 {
		goto dW
	}
	if aT&1 != 0 {
		goto as
	}
	if uint32(aU) < 162 {
		W = cu
		goto at
	}
	if uint32(aU) <= 215 {
		W = ct + 2
		goto at
	}
	if uint32(aU) <= 251 {
		W = ct + 3
		goto at
	}
	iN = 1
	W = cu + int32(uint32(aT)>>(uint(iN)%32))&iN + 3
at:
	iO = W + 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 16 <= uint32(ex) {
		aT = ex
		ct = W
		cu = iO
		goto dV
	}
	iP = ex
	iQ = iO
	goto dK
dW:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if ev != kZ {
		goto as
	}
	iM = ct + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iM
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT - 17
	if aU != 16 {
		goto q
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	if uint32(k0) < 32 {
		goto q
	}
	goto aZ
dM:
	aV = A - 16
	goto y
dN:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aV = k3 | A<<8 - 20736
	goto y
dO:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aV = k4 | (A<<16 | k5<<8) - 7077888
	goto y
dP:
	aV = iV<<8 | iW<<16 | iU
	goto y
dQ:
	ez = eq
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(fk)>>59)) - 2
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k7 + base.I32_wrap_i64(fk)
	eo = ey
	ep = ep + 1
	iz = iX
	eq = ez
	goto dB
di:
	eE = 1
	cz = aL
	goto aU
a0:
	goto ah
r:
	goto ah
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto r
dj:
	if cw != eA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eB - 1
	if eB != 0 {
		goto r
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if uint32(k9) < 32 {
		goto r
	}
	goto a0
dk:
	aY = cw
	cx = aX
	cy = cv
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY & 255
	if uint32(aZ) <= 31 {
		goto dY
	}
	if aY&1 != 0 {
		goto au
	}
	if uint32(aZ) < 162 {
		X = cy
		goto av
	}
	if uint32(aZ) <= 215 {
		X = cx + 2
		goto av
	}
	if uint32(aZ) <= 251 {
		X = cx + 3
		goto av
	}
	iZ = 1
	X = cy + int32(uint32(aY)>>(uint(iZ)%32))&iZ + 3
av:
	i0 = X + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if 16 <= uint32(eC) {
		aY = eC
		cx = X
		cy = i0
		goto dX
	}
	i1 = eC
	i2 = i0
	goto dl
dY:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if eA != la {
		goto au
	}
	iY = cx + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iY
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY - 17
	if aZ != 16 {
		goto r
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if uint32(lb) < 32 {
		goto r
	}
	goto a0
dm:
	s = C - 16
	goto x
dn:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = le | C<<8 - 20736
	goto x
do:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = lf | (C<<16 | lg<<8) - 7077888
	goto x
dp:
	s = i5<<8 | i6<<16 | i4
	goto x
dq:
	i7 = aL
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d8
	li = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = li + d9
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	ei = eE
	im = i8
	in = lj
	aL = cz
	ej = ej + 1
	goto dc
a1:
	goto af
s:
	goto af
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto s
c8:
	if cB != eF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eG - 1
	if eG != 0 {
		goto s
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if uint32(ll) < 32 {
		goto s
	}
	goto a1
c9:
	a1 = cB
	cC = a0
	cD = cA
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 & 255
	if uint32(a2) <= 31 {
		goto d0
	}
	if a1&1 != 0 {
		goto aw
	}
	if uint32(a2) < 162 {
		Y = cD
		goto ax
	}
	if uint32(a2) <= 215 {
		Y = cC + 2
		goto ax
	}
	if uint32(a2) <= 251 {
		Y = cC + 3
		goto ax
	}
	ja = 1
	Y = cD + int32(uint32(a1)>>(uint(ja)%32))&ja + 3
ax:
	jb = Y + 1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 16 <= uint32(eH) {
		a1 = eH
		cC = Y
		cD = jb
		goto dZ
	}
	jc = eH
	jd = jb
	goto da
d0:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if eF != lm {
		goto aw
	}
	i9 = cC + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1 - 17
	if a2 != 16 {
		goto s
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if uint32(ln) < 32 {
		goto s
	}
	goto a1
bT:
	a3 = E - 16
	goto t
bU:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a3 = lq | E<<8 - 20736
	goto t
bV:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a3 = lr | (E<<16 | ls<<8) - 7077888
	goto t
bW:
	a3 = ji<<8 | jj<<16 | jh
	goto t
bY:
	jl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jn = jl ^ jm
	if f <= jn {
		k = f
		i = j
		l = g
		goto a
	}
	if l6 == 1 {
		goto d1
	}
d2:
	if jm != jl {
		k = jn
		i = p
		l = -1
		goto a
	}
	cO = p << 10
	goto B
d1:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	m.StepsLeft = b - 1
	lu = Fn21972(m, l0, h, e+28, 1, f, l5, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto b
	}
	if lu < 0 {
		k = f
		i = j
		l = g
		goto a
	}
	goto d2
b:
	m.StepsLeft = b
	return 0
bZ:
	if l6 == 1 {
		goto d3
	}
d4:
	k = cE
	i = p
	l = -1
	goto a
d3:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	m.StepsLeft = b - 1
	lw = Fn21972(m, l0, h, e+28, 1, f, l5, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto b
	}
	if lw < 0 {
		k = f
		i = j
		l = g
		goto a
	}
	goto d4
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	m.StepsLeft = b - 1
	ly = Fn21972(m, l0, h, e+28, 1, f, l5, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto b
	}
	if ly < 0 {
		k = f
		i = j
		l = g
		goto a
	}
	goto b1
b3:
	jP = -4
	goto b8
b5:
	if g&-2147483646 == 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	jw = Fn22031(m, cF, cG, 9104265)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto b
	}
	lB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eY = jw << 2
	eZ = lB
	jx = jw
d6:
	lC = *(*int32)(unsafe.Add(a, uint32(cF)+264))
	jy = *(*int32)(unsafe.Add(a, uint32(lC+jx*28)+4))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if base.B2i32(e0 == 0)|base.B2i32(e0 != jz) != 0 {
		e4 = e0
		e5 = jz
		goto a2
	}
	jA = 1
	e1 = eZ + jA
	e2 = jy + jA
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if cJ == 0 {
		e4 = cJ
		e5 = e3
		goto a2
	}
	jB = 1
	if cJ == e3 {
		e1 = e1 + jB
		e2 = e2 + jB
		goto d7
	}
	e4 = cJ
	e5 = e3
a2:
	if e4-e5 != 0 {
		goto d8
	}
	jC = eY | 1
d9:
	cN = jC
	goto aJ
d5:
	eY = g
	eZ = eR
	jx = int32(uint32(g) >> 2)
	goto d6
d8:
	jC = eY & -4
	goto d9
b7:
	if g&-2147483646 == 2 {
		goto ea
	}
	m.StepsLeft = b - 1
	jH = Fn22031(m, cF, cG, cK)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto b
	}
	jI = 2
	lE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jJ = jH
	fc = lE
	jK = jH<<(uint(jI)%32) | jI
eb:
	lF = *(*int32)(unsafe.Add(a, uint32(cF)+264))
	jL = *(*int32)(unsafe.Add(a, uint32(lF+jJ*28)+8))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(jL))))
	if base.B2i32(fd == 0)|base.B2i32(fd != jM) != 0 {
		fh = fd
		fi = jM
		goto a3
	}
	jN = 1
	fe = fc + jN
	ff = jL + jN
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if cM == 0 {
		fh = cM
		fi = fg
		goto a3
	}
	jO = 1
	if cM == fg {
		fe = fe + jO
		ff = ff + jO
		goto ec
	}
	fh = cM
	fi = fg
a3:
	cN = jK | base.B2i32(fh-fi == 0)
	goto aJ
ea:
	jJ = int32(uint32(g) >> 2)
	fc = cK
	jK = g & 2147483646
	goto eb
b9:
	jQ = p
	goto ca
}
func Fn22008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dB, V, bO, bP, aW, aX, bQ, bR, bS, bT, bU, P, dC, dD, dE, f int32
	var d, bV, e, aY, W, bW, dF, dG, dH, dI, dJ, dK, dL, dM, h, bX int32
	var aZ, bY, dN, l, dO, c, dP, j, bZ, b0, a0, dQ, b1, dR, dS, dT int32
	var dU, dV, X, dW, b2, dX, b3, dY, a1, b4, Y, b5, b6, b7, dZ, d0 int32
	var b8, b9, d1, d2, ca, Q, cb, Z, G, aa, R, s, t, ab, d3, cc int32
	var ac, a2, ad, d4, cd, ae, a3, af, d5, a4, ag, a5, ah, d6, ce, cf int32
	var A, B, S, d7, ai, a6, d8, cg, ch, ci, cj, a7, ck, a8, H, I int32
	var aj, cl, d9, cm, cn, a9, u, ak, ea, co, v, cp, al, cq, eb, am int32
	var ba, ec, cr, ed, an, ee, cs, ef, bb, ct, eg, eh, cu, ei, cv, cw int32
	var w, x, ao, ej, cx, ap, bc, aq, ek, cy, ar, bd, as, el, be, at int32
	var bf, au, em, cz, cA, C, D, T, en, av, bg, eo, cB, cC, cD, cE int32
	var bh, cF, bi, J, K, aw, cG, ep, cH, cI, bj, cJ, L, cK, cL, o int32
	var eq, ax, cM, ay, cN, er, bk, cO, cP, bl, cQ, cR, bm, bn, bo, az int32
	var cS, bp, bq, cT, cU, es, aA, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, aB, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, br, bs, aC, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, cV int32
	var aD, bt, e3, cW, aE, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, cX, fg, fh, fi, fj, fk, cY, n, cZ, fl, fm, bu, fn, fo, fp int32
	var fq, fr, fs, c0, ft, c1, E, fu, fv, aF, fw, fx, fy, c2, c3, fz int32
	var fA, c4, fB, c5, fC, fD, fE, fF, k, fG, c6, fH, c7, fI, bv, c8 int32
	var c9, U, fJ, aG, fK, fL, fM, aH, da, fN, db, fO, dc, dd, fP, fQ int32
	var fR, aI, de, df, fS, aJ, dg, dh, di, fT, dj, g, i, fU, p, dk int32
	var dl, dm, bw, bx, aK, aL, by, dn, bz, bA, aM, aN, bB, do, aO, bC int32
	var aP, aQ, bD, dp, bE, dq, q, y, r, N, fV, bF, aR, aS, bG, dr int32
	var bH, ds, dt, bI, aT, bJ, aU, du, dv, dw, bK, bL, aV, dx, bM, dy int32
	var dz, bN, z, F, fW, fX, O int32
	var fY, fZ, f0, dA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dZ, eg, et, ex, ez, eD, eG, eK, eM, eQ, eS, eW, eY, e1, e4, e8
	_, _ = fa, fe
	dB = m.G0
	V = dB - 80
	m.G0 = V
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bO {
		O = V
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bP == 0 {
		goto w
	}
	if bO == -124 {
		goto x
	}
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aX = Fn26283(m, aW)
	a = m.M
	b = m.StepsLeft
	bQ = aX + 1
	bR = l0 + 36
	if aW == bR {
		goto z
	}
	bS = bQ
A:
	m.StepsLeft = b - 1
	bT = Fn26274(m, aW, 64)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bT != 0 {
		goto B
	}
	P = aX
C:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l0
	d = l3
	bV = bU
	e = V
	aY = P
	W = bS
	bW = bQ
	dF = bP
	dG = bR
	dH = P + 1
	dI = aX - P
	dJ = P ^ -1
	dK = dC
	dL = dD
	dM = dE
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + 56
	bX = W + dJ
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bV + aY
	*(*int32)(unsafe.Add(a, uint32(h))) = 25347092
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aZ)
	if aZ < bX {
		goto E
	}
	bY = aZ
F:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dF
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dM
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dK
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dL
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dI
	dN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dN + aY
	fY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f0
	l = 0
	dO = m.G0
	c = dO - 240
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if dP <= l {
		goto G
	}
	bv = l
H:
	m.G0 = c + 240
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c8 != 15 {
		goto I
	}
	c9 = bv + dH
	m.StepsLeft = b - 1
	U = Fn21879(m, c9)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if U == 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bW != 0 {
		goto K
	}
L:
	if aG != dG {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	bV = U
	W = c9
	goto D
c:
	m.G0 = O + 80
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	O = V
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto y
z:
	bS = 157
	goto A
B:
	P = bT - bU
	goto C
I:
	if 0 < c8 {
		O = e
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aH = bv + aY
	da = 0
	if base.B2i32(d == da)|base.B2i32(aH < da) != 0 {
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fN {
		goto l
	}
	if aH < W {
		goto O
	}
	if W == aH {
		goto P
	}
	dc = 15
Q:
	dd = dc
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
l:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+196))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if fP != fQ {
		O = e
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fR {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+32))
	de = 64
	m.StepsLeft = b - 1
	df = Fn26275(m, aI, de)
	a = m.M
	b = m.StepsLeft
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if fS == de {
		goto S
	}
	aJ = 0
T:
	dg = 0
	dh = 61
	m.StepsLeft = b - 1
	di = Fn26275(m, aI, dh)
	a = m.M
	b = m.StepsLeft
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if fT == dh {
		goto U
	}
	dj = dg
V:
	if base.B2i32(aJ == dg)|base.B2i32(uint32(dj) <= uint32(aJ)) == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aI
h:
	O = e
	goto c
E:
	bY = bX
	goto F
G:
	j = e + 24
	bZ = e + 16
	b0 = e + 8
	a0 = c + 184
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+8)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a0))) = c + 193
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = b1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(b1)
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if dS == -124 {
		goto X
	}
Y:
	dT = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if dT == 0 {
		goto Z
	}
	dA = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dA
	*(*int64)(unsafe.Add(a, uint32(c))) = dA
	m.StepsLeft = b - 1
	Fn22813(m, c+128, c, d)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if dV <= 0 {
		goto aa
	}
	c6 = l
ab:
	m.StepsLeft = b - 1
	Fn21831(m, c+128)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	c7 = c6
ac:
	m.StepsLeft = b - 1
	Fn21831(m, c+184)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bv = c7
	goto H
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c7 = l
	goto ac
a:
	m.StepsLeft = b
	return
aa:
	X = c - -64
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(X))) = X + 9
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b2
	dX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b3 != 0 {
		goto ad
	}
ae:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < d1 {
		k = l
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 2 <= uint32(d2) {
		goto af
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if c0 == 0 {
		k = l
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+180))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	E = c0 + ft + 2
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	m.StepsLeft = b - 1
	aF = m.T0[fv].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, E, E, c1, E, c+8)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if aF != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = 15
	k = E
b:
	m.StepsLeft = b - 1
	Fn21831(m, c - -64)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	c6 = k
	goto ab
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(b0)))
	a1 = dY
	b4 = b3
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	b5 = base.I32_extend8_s(Y)
	if base.B2i32(uint32((b5&223-65)&255) < 26)|base.B2i32(uint32((Y-48)&255) < 10) != 0 {
		goto aj
	}
	b6 = Y - 43
	if int32(1)<<(uint(b6)%32)&21 != 0 {
		goto ak
	}
	b7 = 0
al:
	if base.B2i32(Y == 95)|b7 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		k = l
		goto b
	}
aj:
	m.StepsLeft = b - 1
	dZ = Fn21874(m, c - -64, b5, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b8 = 1
	b9 = b4 - b8
	if b9 != 0 {
		a1 = a1 + b8
		b4 = b9
		goto ai
	}
	goto ae
ak:
	b7 = base.B2i32(uint32(b6) <= 4)
	goto al
af:
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ca == 0 {
		goto i
	}
	Q = ca
	cb = 0
	Z = l
	G = 64
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	R = cb + 1
	s = aa + R
	t = Q - R
	ab = 0
	if base.B2i32(s&3 == ab)|base.B2i32(t == ab) == ab {
		goto an
	}
	A = s
	B = t
	S = base.B2i32(t != ab)
j:
	if S == 0 {
		goto m
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(61 == d7)|base.B2i32(uint32(B) < 4) == 0 {
		goto ao
	}
	ck = A
	a8 = B
ap:
	if a8 == 0 {
		goto m
	}
	H = ck
	I = a8
e:
	aj = H
	cl = I
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if 61 == d9 {
		goto ar
	}
	cm = 1
	cn = cl - cm
	if cn != 0 {
		aj = aj + cm
		cl = cn
		goto aq
	}
m:
	a9 = 0
as:
	if a9 == 0 {
		goto i
	}
	u = a9 - aa
	if u == -1 {
		goto i
	}
	if uint32(Q) <= uint32(R) {
		v = R
		goto n
	}
	ak = R
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ak+aa))))
	if ea != 32 {
		v = ak
		goto n
	}
	co = ak + 1
	if Q != co {
		ak = co
		goto at
	}
	v = Q
n:
	if uint32(v) < uint32(u) {
		goto au
	}
	cp = u
av:
	al = u
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(v) {
		am = cp
		goto ax
	}
	cq = al - 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(al+(aa-1)))))
	if eb == 32 {
		al = cq
		goto aw
	}
	am = cq + 1
ax:
	if v == am {
		goto ay
	}
	ba = c + 8
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(ba)+8)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(ba))) = c + 17
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cr
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(cr)
	if uint32(v) < uint32(am) {
		goto az
	}
aA:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ei {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(u) <= uint32(cv) {
		goto aB
	}
	L = -1
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = u + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(cL) {
		goto aE
	}
aF:
	if L == -1 {
		goto aG
	}
	ax = L
aH:
	if uint32(ax) < uint32(o) {
		goto aI
	}
	cM = o
aJ:
	ay = ax
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(o) {
		bk = cM
		goto aL
	}
	cN = ay - 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ay+(cK-1)))))
	if er == 32 {
		ay = cN
		goto aK
	}
	bk = cN + 1
aL:
	if o == bk {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if base.B2i32(bl == 0)|base.B2i32(bl != cQ) != 0 {
		bp = bl
		bq = cQ
		goto q
	}
	cR = 1
	bm = cO + cR
	bn = cP + cR
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if az == 0 {
		bp = az
		bq = bo
		goto q
	}
	cS = 1
	if az == bo {
		bm = bm + cS
		bn = bn + cS
		goto aM
	}
	bp = az
	bq = bo
q:
	cT = bp - bq
	if cT == 0 {
		goto aN
	}
	if 0 <= cT {
		br = Z
		bs = G
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Z|base.B2i32(eF == 0) != 0 {
		br = Z
		bs = G
		goto r
	}
	aB = c + 184
	m.StepsLeft = b - 1
	eG = Fn21874(m, aB, base.I32_extend8_s(G), d)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	m.StepsLeft = b - 1
	eK = Fn21875(m, aB, eI, eJ, d)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eM = Fn21874(m, aB, 61, d)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	eQ = Fn21875(m, aB, eO, eP, d)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	br = 1
	bs = 59
r:
	aC = c + 184
	m.StepsLeft = b - 1
	eS = Fn21874(m, aC, base.I32_extend8_s(bs), d)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	eW = Fn21875(m, aC, eU, eV, d)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eY = Fn21874(m, aC, 61, d)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	e1 = Fn21875(m, aC, e0+o, bk-o, d)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cV = br
aO:
	aD = cV
	bt = 59
aP:
	if L != -1 {
		goto aQ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cW = 0
	if aD|base.B2i32(e3 == cW) == cW {
		goto aR
	}
	cX = aD
aS:
	m.StepsLeft = b - 1
	Fn21831(m, c+8)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if cX != 0 {
		goto aT
	}
aU:
	fi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = fi
	goto b
aV:
	n = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if n <= 0 {
		k = n
		goto b
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cZ
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	m.StepsLeft = b - 1
	bu = m.T0[fm].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, n, n, cZ, n, c+8)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if bu == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fo < n {
		goto s
	}
	if n != 0 {
		goto aW
	}
aX:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	m.StepsLeft = b - 1
	m.T0[fr].(func(*base.Module, int32, int32, int32))(m, h, bu, n)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	k = n
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	k = l
	goto b
an:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if d3 == 61 {
		goto aY
	}
	cc = 1
	ac = t - cc
	a2 = 0
	ad = s + cc
	if base.B2i32(ad&3 == a2)|base.B2i32(ac == a2) != 0 {
		A = ad
		B = ac
		S = base.B2i32(ac != a2)
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if d4 == 61 {
		H = ad
		I = ac
		goto e
	}
	cd = 2
	ae = t - cd
	a3 = 0
	af = s + cd
	if base.B2i32(af&3 == a3)|base.B2i32(ae == a3) != 0 {
		A = af
		B = ae
		S = base.B2i32(ae != a3)
		goto j
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if d5 == 61 {
		H = af
		I = ae
		goto e
	}
	a4 = 3
	ag = t - a4
	a5 = 0
	ah = s + a4
	if base.B2i32(ah&a4 == a5)|base.B2i32(ag == a5) != 0 {
		A = ah
		B = ag
		S = base.B2i32(ag != a5)
		goto j
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if d6 == 61 {
		H = ah
		I = ag
		goto e
	}
	ce = 4
	cf = t - ce
	A = s + ce
	B = cf
	S = base.B2i32(cf != 0)
	goto j
aY:
	H = s
	I = t
	goto e
ao:
	ai = A
	a6 = B
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	cg = d8 ^ 1027423549
	ch = -2139062144
	if (16843008-cg|cg)&ch != ch {
		H = ai
		I = a6
		goto e
	}
	ci = 4
	cj = ai + ci
	a7 = a6 - ci
	if 3 < uint32(a7) {
		ai = cj
		a6 = a7
		goto aZ
	}
	ck = cj
	a8 = a7
	goto ap
ar:
	a9 = aj
	goto as
au:
	cp = v
	goto av
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	k = l
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn21831(m, c+8)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(L) < uint32(cY) {
		Q = cY
		cb = L
		Z = aD
		G = bt
		goto am
	}
	goto i
o:
	m.StepsLeft = b - 1
	Fn21831(m, c+8)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	k = l
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto o
az:
	an = v
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(ee+an))))
	if base.B2i32(base.B2i32(uint32((cs&223-65)&255) < 26) == 0)&base.B2i32(10 <= uint32((cs-48)&255)) != 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ef+an))))
	if uint32((bb-65)&255) < 26 {
		goto a1
	}
	ct = bb
a2:
	m.StepsLeft = b - 1
	eg = Fn21874(m, c+8, ct, d)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cu = an + 1
	if am != cu {
		an = cu
		goto a0
	}
	goto aA
a1:
	ct = bb | 32
	goto a2
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	w = cw + u
	x = cv - u
	ao = 0
	if base.B2i32(w&3 == ao)|base.B2i32(x == ao) == ao {
		goto a3
	}
	C = w
	D = x
	T = base.B2i32(x != ao)
k:
	if T == 0 {
		goto t
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(59 == en)|base.B2i32(uint32(D) < 4) == 0 {
		goto a4
	}
	cF = C
	bi = D
a5:
	if bi == 0 {
		goto t
	}
	J = cF
	K = bi
f:
	aw = J
	cG = K
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if 59 == ep {
		goto a7
	}
	cH = 1
	cI = cG - cH
	if cI != 0 {
		aw = aw + cH
		cG = cI
		goto a6
	}
t:
	bj = 0
a8:
	if bj != 0 {
		goto a9
	}
	cJ = -1
ba:
	L = cJ
	goto aC
a3:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ej == 59 {
		goto bb
	}
	cx = 1
	ap = x - cx
	bc = 0
	aq = w + cx
	if base.B2i32(aq&3 == bc)|base.B2i32(ap == bc) != 0 {
		C = aq
		D = ap
		T = base.B2i32(ap != bc)
		goto k
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ek == 59 {
		J = aq
		K = ap
		goto f
	}
	cy = 2
	ar = x - cy
	bd = 0
	as = w + cy
	if base.B2i32(as&3 == bd)|base.B2i32(ar == bd) != 0 {
		C = as
		D = ar
		T = base.B2i32(ar != bd)
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if el == 59 {
		J = as
		K = ar
		goto f
	}
	be = 3
	at = x - be
	bf = 0
	au = w + be
	if base.B2i32(au&be == bf)|base.B2i32(at == bf) != 0 {
		C = au
		D = at
		T = base.B2i32(at != bf)
		goto k
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if em == 59 {
		J = au
		K = at
		goto f
	}
	cz = 4
	cA = x - cz
	C = w + cz
	D = cA
	T = base.B2i32(cA != 0)
	goto k
bb:
	J = w
	K = x
	goto f
a4:
	av = C
	bg = D
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	cB = eo ^ 993737531
	cC = -2139062144
	if (16843008-cB|cB)&cC != cC {
		J = av
		K = bg
		goto f
	}
	cD = 4
	cE = av + cD
	bh = bg - cD
	if 3 < uint32(bh) {
		av = cE
		bg = bh
		goto bc
	}
	cF = cE
	bi = bh
	goto a5
a7:
	bj = aw
	goto a8
a9:
	cJ = bj - cw
	goto ba
aE:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(o+cK))))
	if eq == 32 {
		o = o + 1
		goto aD
	}
	goto aF
aG:
	ax = cL
	goto aH
aI:
	cM = ax
	goto aJ
aN:
	cU = 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if es == 0 {
		aD = cU
		bt = G
		goto aP
	}
	aA = c + 184
	m.StepsLeft = b - 1
	et = Fn21874(m, aA, base.I32_extend8_s(G), d)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+180))
	m.StepsLeft = b - 1
	ex = Fn21875(m, aA, ev, ew, d)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ez = Fn21874(m, aA, 61, d)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	eD = Fn21875(m, aA, eB, eC, d)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cV = cU
	goto aO
aR:
	aE = c + 184
	m.StepsLeft = b - 1
	e4 = Fn21874(m, aE, base.I32_extend8_s(bt), d)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	m.StepsLeft = b - 1
	e8 = Fn21875(m, aE, e6, e7, d)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fa = Fn21874(m, aE, 61, d)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	fe = Fn21875(m, aE, fc, fd, d)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cX = 1
	goto aS
aT:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if fh <= 0 {
		goto aV
	}
	goto aU
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 15
	k = n
	goto b
aW:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+184))
	base.MemoryCopy(m, bu, fp, n)
	goto aX
bd:
	fy = 64
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(fy)
	c2 = aF + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if c3 != 0 {
		goto be
	}
bf:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	c4 = c2 + fA
	fB = 61
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(fB)
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if c5 != 0 {
		goto bg
	}
bh:
	fD = *(*int32)(unsafe.Add(a, uint32(h)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	m.StepsLeft = b - 1
	m.T0[fE].(func(*base.Module, int32, int32, int32))(m, h, aF, E)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	k = E
	goto b
ag:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= fx {
		goto bd
	}
	goto ah
be:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	base.MemoryCopy(m, c2, fz, c3)
	goto bf
bg:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	base.MemoryCopy(m, c4+1, fC, c5)
	goto bh
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	O = e
	goto c
K:
	base.MemoryCopy(m, U, aG, bW)
	goto L
M:
	fK = *(*int32)(unsafe.Add(a, uint32(f)+196))
	if aG == fK {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	Fn21881(m, aG)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto N
bi:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = U
	goto bj
O:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(fM+aH))) = uint8(db)
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if fO == -124 {
		dd = db
		goto R
	}
	goto l
P:
	dc = -124
	goto Q
S:
	aJ = df
	goto T
U:
	dj = di
	goto V
W:
	g = aJ - aI
	m.StepsLeft = b - 1
	i = Fn21879(m, g+1)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if i == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = i
	p = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if (i^p)&3 != 0 {
		goto bl
	}
	dk = 0
	dl = base.B2i32(g != dk)
	if p&3 == dk {
		goto bm
	}
	if g == 0 {
		goto bn
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dm)
	if dm == 0 {
		goto bo
	}
	bw = 1
	bx = i + bw
	aK = g - bw
	aL = 0
	by = p + bw
	if base.B2i32(by&3 == aL)|base.B2i32(aK == aL) == aL {
		goto bp
	}
	q = aK
	y = by
	r = bx
	N = base.B2i32(aK != aL)
g:
	if N == 0 {
		bN = r
		goto u
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if fV == 0 {
		goto bq
	}
	if uint32(q) < 4 {
		aT = q
		bJ = y
		aU = r
		goto v
	}
	bF = q
	aR = y
	aS = r
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aR)))
	dr = -2139062144
	if (16843008-bG|bG)&dr != dr {
		du = bF
		dv = aR
		dw = aS
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG
	bH = 4
	ds = aS + bH
	dt = aR + bH
	bI = bF - bH
	if 3 < uint32(bI) {
		bF = bI
		aR = dt
		aS = ds
		goto br
	}
	aT = bI
	bJ = dt
	aU = ds
v:
	if aT == 0 {
		bN = aU
		goto u
	}
	du = aT
	dv = bJ
	dw = aU
bs:
	bK = du
	bL = dv
	aV = dw
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(dx)
	if dx == 0 {
		goto bu
	}
	bM = 1
	dy = aV + bM
	dz = bK - bM
	if dz != 0 {
		bK = dz
		bL = bL + bM
		aV = dy
		goto bt
	}
	bN = dy
u:
	z = 0
	F = bN
d:
	if z != 0 {
		goto bv
	}
bw:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(i+g))) = uint8(fW)
	fX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if fX <= g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	goto h
bk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto h
bl:
	aT = g
	bJ = p
	aU = i
	goto v
bm:
	q = g
	y = p
	r = i
	N = dl
	goto g
bn:
	q = g
	y = p
	r = i
	N = dl
	goto g
bo:
	z = g
	F = i
	goto d
bp:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dn)
	if dn == 0 {
		z = aK
		F = bx
		goto d
	}
	bz = 2
	bA = i + bz
	aM = g - bz
	aN = 0
	bB = p + bz
	if base.B2i32(bB&3 == aN)|base.B2i32(aM == aN) != aN {
		q = aM
		y = bB
		r = bA
		N = base.B2i32(aM != aN)
		goto g
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(do)
	if do == 0 {
		z = aM
		F = bA
		goto d
	}
	aO = 3
	bC = i + aO
	aP = g - aO
	aQ = 0
	bD = p + aO
	if base.B2i32(bD&aO == aQ)|base.B2i32(aP == aQ) != aQ {
		q = aP
		y = bD
		r = bC
		N = base.B2i32(aP != aQ)
		goto g
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(dp)
	if dp == 0 {
		z = aP
		F = bC
		goto d
	}
	bE = 4
	dq = g - bE
	q = dq
	y = p + bE
	r = i + bE
	N = base.B2i32(dq != 0)
	goto g
bq:
	z = q
	F = r
	goto d
bu:
	z = bK
	F = aV
	goto d
bv:
	base.MemoryFill(m, F, int32(0), z)
	goto bw
}
func Fn22196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bd, c, be, bf, bg, bh, bi, bj, bk, C, bl, q, bm, bn, ag int32
	var bo, bp, bq, r, br, j, ah, bs, bt, d, D, s, bu, t, bv, u int32
	var bw, bx, k, by, bz, E, f, bA, bB, F, g, bC, bD, ai, e, v int32
	var G, H, bE, bF, bG, aj, bH, bI, bJ, bK, bL, ak, bM, l, al, bN int32
	var am, bO, an, ao, bP, bQ, bR, bS, I, ap, aq, ar, bT, as, bU, n int32
	var o, at, au, bV, av, bW, bX, bY, bZ, b0, b1, aw, J, K, b2, b3 int32
	var b4, ax, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, ay, az, L int32
	var N, cg, ch, ci, aA, cj, ck, cl, cm, cn, co, cp, cq, cr, aB, w int32
	var cs, ct, cu, cv, x, aC, cw, cx, cy, cz, cA, aD, aE, cB, cC, cD int32
	var cE, aF, cF, cG, cH, cI, O, aG, aH, aI, P, h, aJ, i, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, y, aS, Q, aT, R, aU, aV, S, aW, T int32
	var aX, aY, z, A, cJ, B, cK, cL, cM, cN, aZ, cO, cP, a0, cQ, a1 int32
	var cR, a2, cS, cT, cU, cV, cW, U, V, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, W, X, c5, c6, c7, c8, Y, Z int32
	var a3, c9, a4 int64
	var da, db, dc, dd, de, df, a5, aa, a6, a7, a8, a9, ab, ac, ad, ae float32
	var ba, af, bb, bc float32
	_, _, _ = bh, c5, c7
	p = 0
	bd = m.G0
	c = bd - 160
	m.G0 = c
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < be {
		Y = c
		Z = p
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a3 = base.I64_extend_i32_s(l2)
	m.StepsLeft = b - 1
	Fn23294(m, l1, a3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn23289(m, l1, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c9 = Fn23293(m, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if base.I64_extend_i32_s(l3) <= c9 {
		Y = c
		Z = p
		goto e
	}
	m.StepsLeft = b - 1
	Fn23294(m, l1, a3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn23390(m, c+140, l6)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn23390(m, c+120, l6)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bn {
		W = c
		X = p
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, ag, l1, l2, l3, C, q, l6)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	r = 0
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	if r < br {
		W = c
		X = r
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	d = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25434924
	D = d << 4
	m.StepsLeft = b - 1
	s = Fn21879(m, D)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = d << 2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bv {
		goto b
	}
	if s == 0 {
		goto k
	}
	if D == 0 {
		goto b
	}
	base.MemoryFill(m, s, int32(0), D)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25434924
	m.StepsLeft = b - 1
	u = Fn21879(m, t)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	bx = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bx {
		goto c
	}
	if u == 0 {
		goto l
	}
	if t == 0 {
		goto c
	}
	base.MemoryFill(m, u, int32(0), t)
c:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25434924
	m.StepsLeft = b - 1
	k = Fn21879(m, 16)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bz {
		goto g
	}
	if k == 0 {
		goto m
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(k))) = a4
g:
	E = d * j << 2
	m.StepsLeft = b - 1
	f = Fn21879(m, E)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bB {
		goto d
	}
	if f == 0 {
		goto n
	}
	if E == 0 {
		goto d
	}
	base.MemoryFill(m, f, int32(0), E)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25434924
	F = d << 3
	m.StepsLeft = b - 1
	g = Fn21879(m, F)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d << 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	bD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bD {
		U = g
		V = r
		goto h
	}
	if g == 0 {
		goto o
	}
	if F != 0 {
		goto p
	}
q:
	if 0 < j {
		goto r
	}
	I = g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	aq = 25434924
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	ar = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I + d<<(uint(ar)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	as = bT << (uint(ar) % 32)
	if as != 0 {
		goto t
	}
u:
	if 0 < j {
		goto v
	}
w:
	cR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a2 = cR - bf
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25434924
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn21881(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25434924
	cU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn21881(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = cW
	V = a2
h:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25434924
	m.StepsLeft = b - 1
	Fn21881(m, U)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, f)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25434924
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn21881(m, cZ)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25434924
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn21881(m, c1)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25434924
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	Fn21881(m, c3)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	W = c
	X = V
f:
	m.StepsLeft = b - 1
	c5 = Fn23392(m, q)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c7 = Fn23392(m, C)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Y = W
	Z = X
e:
	m.G0 = Y + 160
	m.StepsLeft = b
	return Z
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	U = 0
	V = r
	goto h
p:
	base.MemoryFill(m, g, int32(0), F)
	goto q
r:
	ai = j - 1
	e = ai
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25434924
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + e*d<<2
	if ai != e {
		goto z
	}
A:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25435208
	al = 2
	bN = *(*int32)(unsafe.Add(a, uint32(ah+e<<(uint(al)%32))))
	am = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bO + bN*am<<(uint(al)%32)
	an = 88
	ao = 104
	m.StepsLeft = b - 1
	Fn22195(m, d, l+72, l+an, l+ao, c+24, c+40, c+an, c+ao)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25434924
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn21881(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if 0 < e {
		e = e - 1
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	I = bS
	goto s
z:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25434924
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + (e+1)*d<<2
	if v < d {
		goto B
	}
	ak = v
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25434924
	m.StepsLeft = b - 1
	Fn21881(m, ak)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto A
B:
	G = v
	H = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	m.StepsLeft = b - 1
	da = m.T0[bF].(func(*base.Module, int32, int32) float32)(m, c+24, H)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*float32)(unsafe.Add(a, uint32(bG+G))) = da
	aj = H + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, c+40)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aj < bJ {
		G = G + 4
		H = aj
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = bL
	goto C
t:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	base.MemoryFill(m, bU, int32(0), as)
	goto u
v:
	n = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25435208
	at = 2
	au = n << (uint(at) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(ah+au)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW + bV*av<<(uint(at)%32)
	m.StepsLeft = b - 1
	Fn22195(m, d, o+28, o+44, o+60, c+8, c+40, c+88, c+104)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + d*n<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25434924
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, c+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if 0 < b0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25434924
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn21881(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	m.StepsLeft = b - 1
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c+72)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if 0 < ce {
		goto H
	}
I:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	co = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c+72)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if 0 < cq {
		goto J
	}
K:
	O = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if O < 2 {
		z = 0
		goto i
	}
	aG = O - 1
	aH = 3
	aI = aG & aH
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a5 = *(*float32)(unsafe.Add(a, uint32(P)))
	if uint32(O-2) < uint32(aH) {
		goto L
	}
	h = 1
	aJ = 0
	i = P + 16
	aa = a5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*float32)(unsafe.Add(a, uint32(i)))
	a7 = *(*float32)(unsafe.Add(a, uint32(i-4)))
	a8 = *(*float32)(unsafe.Add(a, uint32(i-8)))
	a9 = *(*float32)(unsafe.Add(a, uint32(i-12)))
	aK = base.F32_lt(aa, a9)
	if aK != 0 {
		goto N
	}
	ab = aa
O:
	aL = base.F32_lt(ab, a8)
	if aL != 0 {
		goto P
	}
	ac = ab
Q:
	aM = base.F32_lt(ac, a7)
	if aM != 0 {
		goto R
	}
	ad = ac
S:
	aN = base.F32_lt(ad, a6)
	if aN != 0 {
		goto T
	}
	ae = ad
U:
	aO = h + 3
	if aK != 0 {
		goto V
	}
	aP = aJ
W:
	if aL != 0 {
		goto X
	}
	aQ = aP
Y:
	if aM != 0 {
		goto Z
	}
	aR = aQ
aa:
	if aN != 0 {
		goto ab
	}
	y = aR
ac:
	aS = h + 4
	if aG&-4 != aO {
		h = aS
		aJ = y
		i = i + 16
		aa = ae
		goto M
	}
	if aI == 0 {
		z = y
		goto i
	}
	Q = aS
	aT = y
	ba = ae
ad:
	R = Q
	aU = aI
	aV = aT
	S = P + Q<<2
	af = ba
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*float32)(unsafe.Add(a, uint32(S)))
	aW = base.F32_lt(af, bb)
	if aW != 0 {
		goto af
	}
	bc = af
ag:
	if aW != 0 {
		goto ah
	}
	T = aV
ai:
	aX = 1
	aY = aU - aX
	if aY != 0 {
		R = R + aX
		aU = aY
		aV = T
		S = S + 4
		af = bc
		goto ae
	}
	z = T
i:
	A = 0
	if base.B2i32(n == A)|base.B2i32(base.B2i32(z == A)|base.B2i32(z == 3) == A) == A {
		goto aj
	}
ak:
	a1 = n + 1
	if a1 != j {
		n = a1
		goto E
	}
	goto w
F:
	aw = 0
	J = aw
	K = aw
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	m.StepsLeft = b - 1
	db = m.T0[b3].(func(*base.Module, int32, int32) float32)(m, c+8, K)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*float32)(unsafe.Add(a, uint32(b4+J))) = db
	ax = K + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, c+24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if ax < b7 {
		J = J + 4
		K = ax
		goto al
	}
	goto G
H:
	ay = cb + 132
	az = 0
	L = az
	N = az
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	m.StepsLeft = b - 1
	dc = m.T0[ch].(func(*base.Module, int32, int32) float32)(m, ay, N)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*float32)(unsafe.Add(a, uint32(ci+L))) = dc
	aA = N + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	m.StepsLeft = b - 1
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, c+72)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aA < cl {
		L = L + 4
		N = aA
		goto am
	}
	goto I
J:
	aB = cn + 116
	w = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c+56)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if 0 < cu {
		goto ao
	}
ap:
	aF = w + 1
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	m.StepsLeft = b - 1
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, c+72)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aF < cH {
		w = aF
		goto an
	}
	goto K
ao:
	x = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = c + 56
	cw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	m.StepsLeft = b - 1
	dd = m.T0[cx].(func(*base.Module, int32, int32) float32)(m, aC, x)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(aB)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	m.StepsLeft = b - 1
	de = m.T0[cz].(func(*base.Module, int32, int32, int32) float32)(m, aB, x, w)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aD = cA + w<<2
	df = *(*float32)(unsafe.Add(a, uint32(aD)))
	*(*float32)(unsafe.Add(a, uint32(aD))) = base.F32_add(base.F32_mul(dd, de), df)
	aE = x + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aE < cD {
		x = aE
		goto aq
	}
	goto ap
L:
	Q = 1
	aT = 0
	ba = a5
	goto ad
N:
	ab = a9
	goto O
P:
	ac = a8
	goto Q
R:
	ad = a7
	goto S
T:
	ae = a6
	goto U
V:
	aP = h
	goto W
X:
	aQ = h + 1
	goto Y
Z:
	aR = h + 2
	goto aa
ab:
	y = aO
	goto ac
af:
	bc = bb
	goto ag
ah:
	T = R
	goto ai
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(bs+au)))
	B = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= B {
		goto ar
	}
j:
	m.StepsLeft = b - 1
	cL = Fn23398(m, l4, B+1, l6)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto as
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aZ = cN
at:
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(cO+aZ<<2))) = cJ
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cP + 1
as:
	a0 = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if a0 < cQ {
		a2 = a0
		goto x
	}
	goto ak
ar:
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B < cK {
		aZ = B
		goto at
	}
	goto j
	goto j
}
func Fn22667(m *base.Module, l0 int32, l1 int32) {
	j := m.StepsLeft
	a := m.M
	var r, d, ad, co, g, cp, A, cq, s, p, Q, ae, n, af, B, t int32
	var aI, aJ, aK, ag, h, u, i, ah, v, ai, C, R, aL, cr, aj, ak int32
	var aM, al, aN, am, aO, aP, cs, ct, aQ, an, ao, aR, aS, aT, aU, aV int32
	var aW, b, e, c, w, o, q, f, aX, cu, aY, ap, D, E, aZ, a0 int32
	var cv, cw, cx, cy, a1, a2, a3, cz, a4, a5, a6, a7, cA, a8, a9, ba int32
	var bb, bc, bd, cB, be, cC, aq, ar, as, bf, cD, bg, bh, bi, bj, cE int32
	var bk, bl, bm, bn, cF, bo, bp, bq, br, bs, bt, cG, bu, cH, bv, bw int32
	var bx, by, cI, bz, bA, bB, cJ, bC, cK, S, T, U, bD, cL, bE, bF int32
	var bG, bH, cM, bI, bJ, bK, bL, cN, bM, bN, at, bO, bP, bQ, bR, cO int32
	var bS, cP, bT, bU, bV, bW, cQ, bX, bY, bZ, cR, b0, cS, V, W, X int32
	var Y, F, G, H, I, J, au, av, aw, b1, b2, b3, b4, b5, b6, b7 int32
	var ax, Z, ay, aa, b8, b9, az, aA, aB, aC, aD, aE, aF, aG, l, k int32
	var K, L, x, ab, N, ac, cT, ca, cb, cU, cc, aH, cd, cV, ce, cf int32
	var cW, y, z, cg, cX, cY, ch, cZ, ci, cj, ck, c0, c1, O, P, c2 int32
	var cl, cm, cn int32
	r = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+52))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = co
	p = cp
	Q = r
	ae = base.B2i32(ad&16777216 == r)
	n = cq
	af = r
	B = ad
	t = int32(uint32(ad) >> 16)
h:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if ae == 0 {
		goto q
	}
	if uint32(A) <= uint32(n) {
		goto r
	}
	aW = 1
	b = s
	e = p
	c = af
	w = n
	o = B
	q = t
s:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(g) <= uint32(e) {
		goto t
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if uint32((f-32)&65535) <= 94 {
		goto u
	}
	switch q & 255 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		F = b
		G = e
		H = c
		I = o
		J = q
	}
b:
	au = w + 2
	if uint32(au) < uint32(A) {
		b = F
		e = G
		c = H
		w = au
		o = I
		q = J
		goto s
	}
	l = F
	k = G
	K = H
	L = au
	x = I
	ab = aW
	N = J
	ac = r
c:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ca = 0
	if base.B2i32(cT == ca)|base.B2i32(uint32(L) < uint32(A)) == ca {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = l
	cm = k
	cn = cZ&-268435456 | (ac | x&255 | base.I32_extend8_s(N)<<16)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cn
	m.StepsLeft = j
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	l = az
	k = aA
	K = aB
	L = aC
	x = aD
	ab = aE
	N = aF
	ac = aG
	goto c
i:
	b8 = 16777216
	b9 = 0
	if base.B2i32(uint32(Z) < uint32(g))|base.B2i32(uint32(A) <= uint32(aa)) != 0 {
		l = ax
		k = Z
		K = ay
		L = aa
		x = B
		ab = b9
		N = t
		ac = b8
		goto c
	}
	az = ax
	aA = Z
	aB = ay
	aC = aa
	aD = B
	aE = b9
	aF = t
	aG = b8
	goto d
j:
	ax = b4
	Z = b5
	ay = b6
	aa = b7
	goto i
A:
	b4 = b1
	b5 = b2
	b6 = b3
	b7 = v + 2
	goto j
k:
	goto A
q:
	aI = A - n
	aJ = aI >> 1
	aK = g - p
	if aJ < aK {
		goto B
	}
	ag = aK
C:
	if ag <= 0 {
		b4 = s
		b5 = p
		b6 = Q
		b7 = n
		goto j
	}
	h = s
	u = p
	i = Q
	ah = aI - 2
	v = n
	ai = ag
D:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	C = u + 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if base.B2i32(R == 38)|base.B2i32(94 < uint32((R-32)&65535)) == 0 {
		goto E
	}
	aL = 38
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aL)
	if R == aL {
		goto F
	}
	if h != 0 {
		goto G
	}
	aQ = 0
H:
	s = aQ
	p = C
	Q = i
	ae = 1
	n = v
	af = i
	t = 0
	goto h
B:
	ag = aJ
	goto C
l:
	aV = 2
	h = aR
	u = aS
	i = aT
	ah = ah - aV
	v = v + aV
	ai = aU
	goto D
m:
	if ai < 2 {
		goto I
	}
	aR = ao
	aS = C
	aT = an
	aU = ai - 1
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	an = i + 1
	ao = h + 4
	goto m
E:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(R)
	if h != 0 {
		goto J
	}
	an = i
	ao = 0
	goto m
F:
	if uint32(C) < uint32(g) {
		goto K
	}
	if h != 0 {
		goto L
	}
	aO = i
	aP = 0
M:
	cs = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cs)
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ax = aP
	Z = C
	ay = aO
	aa = v + 2
	goto i
K:
	cr = 45
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cr)
	if h != 0 {
		goto N
	}
	aj = i
	ak = 0
O:
	aM = ah >> 1
	al = u + 2
	aN = g - al
	if aM < aN {
		goto P
	}
	am = aN
Q:
	if 0 < am {
		aR = ak
		aS = al
		aT = aj
		aU = am
		goto l
	}
	b1 = ak
	b2 = al
	b3 = aj
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aj = i + 1
	ak = h + 8
	goto O
P:
	am = aM
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aO = i + 1
	aP = h + 4
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aQ = h + 4
	goto H
I:
	b1 = ao
	b2 = C
	b3 = an
	goto k
r:
	l = s
	k = p
	K = af
	L = n
	x = B
	ab = 1
	N = t
	ac = r
	goto c
e:
	s = av
	p = aw
	Q = c
	ae = 0
	n = w
	B = o
	t = q
	goto h
t:
	az = b
	aA = e
	aB = c
	aC = w
	aD = o
	aE = aW
	aF = q
	aG = r
	goto d
u:
	if q&255 == 0 {
		goto R
	}
	aX = o & 255
	if uint32(aX) <= 62 {
		goto S
	}
	aY = 44
T:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aY)
	ap = e + 1
	if b == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c - 1
	D = ap
	E = b + 4
V:
	if uint32(D) < uint32(g) {
		goto W
	}
	aZ = D
	a0 = E
X:
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cv)
	cw = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cw)
	az = a0
	aA = aZ
	aB = c
	aC = w
	aD = o
	aE = 0
	aF = q
	aG = 16777216
	goto d
W:
	cy = 45
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cy)
	a1 = D + 1
	a2 = 0
	if E == a2 {
		av = a2
		aw = a1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c - 1
	av = E + 4
	aw = a1
	goto e
Y:
	cx = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cx)
	av = 0
	aw = e + 2
	goto e
U:
	if uint32(ap) < uint32(g) {
		goto Y
	}
	aZ = ap
	a0 = 0
	goto X
R:
	D = e
	E = b
	goto V
S:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[77]))))
	aY = cu
	goto T
x:
	bD = (o | int32(uint32(f&61440)>>12)) & 255
	if uint32(bD) <= 62 {
		goto Z
	}
	bE = 44
aa:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bE)
	bF = e + 1
	if uint32(bF) < uint32(g) {
		goto ab
	}
	if b != 0 {
		goto ac
	}
	bT = c
	bU = 0
ad:
	bV = 63
	bW = int32(uint32(f)>>6) & bV
	if bW != bV {
		goto ae
	}
	bX = 44
af:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(bX)
	bY = 63
	bZ = f & bY
	if bZ != bY {
		goto ag
	}
	b0 = 44
ah:
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(b0)
	cS = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	V = bU
	W = bF
	X = bT
	Y = 0
f:
	F = V
	G = W
	H = X
	I = Y
	J = 0
	goto b
w:
	bf = (o | int32(uint32(f&49152)>>14)) & 255
	if uint32(bf) <= 62 {
		goto ai
	}
	bg = 44
aj:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bg)
	bh = e + 1
	if uint32(bh) < uint32(g) {
		goto ak
	}
	if b != 0 {
		goto al
	}
	bv = c
	bw = 0
am:
	bx = 63
	by = int32(uint32(f)>>8) & bx
	if by != bx {
		goto an
	}
	bz = 44
ao:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(bz)
	bA = 63
	bB = int32(uint32(f)>>2) & bA
	if bB != bA {
		goto ap
	}
	bC = 44
aq:
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(bC)
	cK = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	S = bw
	T = bh
	U = bv
g:
	F = S
	G = T
	H = U
	I = f << 4 & 48
	J = 2
	goto b
v:
	a3 = int32(uint32(f) >> 10)
	if a3 != 63 {
		goto ar
	}
	a4 = 44
as:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a4)
	a5 = e + 1
	if uint32(a5) < uint32(g) {
		goto at
	}
	if b != 0 {
		goto au
	}
	ba = c
	bb = 0
av:
	bc = 63
	bd = int32(uint32(f)>>4) & bc
	if bd != bc {
		goto aw
	}
	be = 44
ax:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(be)
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aq = bb
	ar = a5
	as = ba
n:
	F = aq
	G = ar
	H = as
	I = f << 2 & 60
	J = 1
	goto b
ar:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[77]))))
	a4 = cz
	goto as
at:
	a6 = 63
	a7 = int32(uint32(f)>>4) & a6
	if a7 != a6 {
		goto ay
	}
	a8 = 44
az:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a8)
	a9 = e + 2
	if b == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aq = b + 8
	ar = a9
	as = c + 1
	goto n
ay:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[77]))))
	a8 = cA
	goto az
aA:
	aq = 0
	ar = a9
	as = c
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ba = c + 1
	bb = b + 4
	goto av
aw:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[77]))))
	be = cB
	goto ax
ai:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[77]))))
	bg = cD
	goto aj
ak:
	bi = 63
	bj = int32(uint32(f)>>8) & bi
	if bj != bi {
		goto aB
	}
	bk = 44
aC:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bk)
	bl = e + 2
	if uint32(bl) < uint32(g) {
		goto aD
	}
	if b != 0 {
		goto aE
	}
	bq = c
	br = 0
aF:
	bs = 63
	bt = int32(uint32(f)>>2) & bs
	if bt != bs {
		goto aG
	}
	bu = 44
aH:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(bu)
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	S = br
	T = bl
	U = bq
	goto g
aB:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[77]))))
	bk = cE
	goto aC
aD:
	bm = 63
	bn = int32(uint32(f)>>2) & bm
	if bn != bm {
		goto aI
	}
	bo = 44
aJ:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bo)
	bp = e + 3
	if b == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	S = b + 12
	T = bp
	U = c + 1
	goto g
aI:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[77]))))
	bo = cF
	goto aJ
aK:
	S = 0
	T = bp
	U = c
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bq = c + 1
	br = b + 8
	goto aF
aG:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[77]))))
	bu = cG
	goto aH
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bv = c + 1
	bw = b + 4
	goto am
an:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[77]))))
	bz = cI
	goto ao
ap:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[77]))))
	bC = cJ
	goto aq
Z:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[77]))))
	bE = cL
	goto aa
ab:
	bG = 63
	bH = int32(uint32(f)>>6) & bG
	if bH != bG {
		goto aL
	}
	bI = 44
aM:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bI)
	bJ = e + 2
	if uint32(bJ) < uint32(g) {
		goto aN
	}
	if b != 0 {
		goto aO
	}
	bO = c
	bP = 0
aP:
	bQ = 63
	bR = f & bQ
	if bR != bQ {
		goto aQ
	}
	bS = 44
aR:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(bS)
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	V = bP
	W = bJ
	X = bO
	Y = 0
	goto f
aL:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[77]))))
	bI = cM
	goto aM
aN:
	bK = 63
	bL = f & bK
	if bL != bK {
		goto aS
	}
	bM = 44
aT:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bM)
	bN = e + 3
	at = 0
	if b == at {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	V = b + 12
	W = bN
	X = c + 1
	Y = at
	goto f
aS:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[77]))))
	bM = cN
	goto aT
aU:
	V = 0
	W = bN
	X = c
	Y = at
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bO = c + 1
	bP = b + 8
	goto aP
aQ:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[77]))))
	bS = cO
	goto aR
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bT = c + 1
	bU = b + 4
	goto ad
ae:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[77]))))
	bX = cQ
	goto af
ag:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77]))))
	b0 = cR
	goto ah
a:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = O
	cm = P
	cn = c2&-268435456 | 16777216
	goto z
o:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(d)+63)))
	c0 = ck + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(c0)
	c1 = 45
	*(*uint8)(unsafe.Add(a, uint32(ck+d+76))) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	O = ci
	P = cj
	goto a
y:
	if ab == 0 {
		goto aV
	}
	if N&255 == 0 {
		y = l
		z = k
		goto p
	}
	if uint32(k) < uint32(g) {
		goto aW
	}
	cd = x & 255
	if uint32(cd) <= 62 {
		goto aX
	}
	ce = 44
aY:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(d)+63)))
	cW = cf + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(d+cf+76))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	y = l
	z = k
p:
	if uint32(z) < uint32(g) {
		goto aZ
	}
	ci = y
	cj = z
	goto o
aV:
	O = l
	P = k
	goto a
aZ:
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cY)
	ch = z + 1
	if y == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K - 1
	O = y + 4
	P = ch
	goto a
a1:
	cg = 0
	if uint32(g) <= uint32(aH) {
		ci = cg
		cj = aH
		goto o
	}
	cX = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cX)
	O = cg
	P = k + 2
	goto a
aW:
	cb = x & 255
	if uint32(cb) <= 62 {
		goto a2
	}
	cc = 44
a3:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cc)
	aH = k + 1
	if l == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K - 1
	y = l + 4
	z = aH
	goto p
a2:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[77]))))
	cc = cU
	goto a3
aX:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[77]))))
	ce = cV
	goto aY
a0:
	O = 0
	P = ch
	goto a
}
func Fn22723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, cw, a2, c, a3, h, S, cx, a4, r, an, d, a5, a6, cy, cz int32
	var Y, ao, ap, cA, cB, a7, a8, Z, a9, ba, cC, bb, bc, C, aa, cD int32
	var aq, bd, ar, be, as, bf, bg, bh, T, at, ab, l, n, i, U, e int32
	var au, cE, bi, D, t, E, av, bj, bk, cF, cG, aw, bl, bm, bn, bo int32
	var ax, bp, bq, ac, cH, ay, br, cI, j, k, o, p, bs, az, aA, F int32
	var u, bt, cJ, bu, cK, aB, bv, bw, aC, cL, bx, aD, cM, aE, by, bz int32
	var aF, cN, bA, bB, bC, bD, bE, aG, bF, cO, bG, bH, V, v, bI, aH int32
	var w, bJ, bK, x, y, cP, f, bL, bM, cQ, cR, aI, bN, W, cS, X int32
	var bO, aJ, bP, bQ, ad, bR, cT, bS, aK, bT, aL, ae, af, ag, ah, cU int32
	var cV, cW, cX, aM, aN, cY, z, q, G, A, H, I, J, bU, bV, cZ int32
	var bW, bX, c0, s, B, K, L, N, O, bY, c1, c2, bZ, c3, c4, c5 int32
	var c6, c7, c8, b0, b1, b2, b3, b4, b5, g, c9, da, ai, P, aj, b6 int32
	var aO, aP, ak, aQ, b7, b8, b9, Q, al, ca, cb, aR, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, aS, aT, aU, aV, cl, cm, cn, co, aW, aX, cp int32
	var cq, cr, aY, cs, ct, cu, cv, aZ, a0, a1, R, db int32
	am = 0
	cw = m.G0
	a2 = 16
	c = cw - a2
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if cx&a2 != 0 {
		goto q
	}
	a4 = 188
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+36)))
	if a5 <= 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = a5
	ao = cy
	ap = cz
t:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(S)+201)))
	a7 = Y - base.I32_extend8_s(ao) + (r - an)
	if a7 <= 0 {
		C = r
		goto d
	}
	a8 = r - 1
	Z = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if 0 <= Z {
		C = r
		goto d
	}
	if base.B2i32(a7 == 1)|base.B2i32(4294967231 < uint32(Z)) == 0 {
		goto u
	}
	if uint32((Z+62)&255) < 46 {
		goto v
	}
	bc = r
w:
	C = bc
d:
	aa = *(*int32)(unsafe.Add(a, uint32(S+a4)))
	cD = *(*int32)(unsafe.Add(a, uint32(S)+208))
	aq = *(*int32)(unsafe.Add(a, uint32(S)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(S)+52))
	ar = 0
	be = cA - a3
	if base.B2i32(ap == ar)|base.B2i32(be <= ar) == ar {
		goto x
	}
	bf = an
	bg = am
	bh = 1
y:
	T = bf
	at = bh
	ab = ap
	l = be
	n = an
	i = Y
	U = bg
	e = ao
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		goto z
	}
	if uint32(C) <= uint32(T) {
		g = T
		goto e
	}
	j = T
	k = l
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k <= 0 {
		goto B
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	p = o & 255
	if 0 <= o {
		goto C
	}
	F = 1
	u = j + F
	if 4294967264 <= uint32(o) {
		goto D
	}
	aD = 0
	if uint32(o) < 4294967234 {
		bC = aD
		goto i
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aE = cM ^ 128
	if 63 < uint32(aE) {
		goto f
	}
	by = j + 2
	bz = p & 31
	aF = 1
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aq+bz<<(uint(aF)%32)))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cN<<(uint(aF)%32)+aE<<(uint(aF)%32)))))
	if bA != 0 {
		z = by
		q = bA
		G = p
		A = k
		H = u
		I = F
		J = aD
		goto a
	}
	s = by
	B = bz<<6 | aE
	K = k
	L = u
	N = F
	O = aD
c:
	bY = 25667448
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = 0
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = b - 1
	c4 = Fn22710(m, h, c1, B, c+8, bY, c+12, c2+K, bZ, -1, c3, l2)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ < c5 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if 0 <= c6 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = s
	b1 = B
	b2 = L
	b3 = N
	b4 = O
	b5 = c7 - c8
G:
	T = b0
	at = 1
	ab = b1
	l = b5
	n = b2
	i = b3
	e = b4
	goto h
q:
	a4 = 192
	goto r
s:
	a6 = 0
	Y = a6
	ao = am
	ap = a6
	goto t
u:
	a9 = r - 2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ba&240 != 224 {
		C = r
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ba&15)+uint32(_consts[78]))))
	if int32(uint32(cC)>>(uint(int32(uint32(Z&224)>>5))%32))&1 != 0 {
		goto H
	}
	bb = r
I:
	C = bb
	goto d
H:
	bb = a9
	goto I
v:
	bc = a8
	goto w
x:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	bf = am
	bg = Y
	bh = as
	goto y
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = db
	goto g
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c9 {
		R = g
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if 0 <= da {
		R = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(ai) <= uint32(g) {
		R = g
		goto b
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(P)
	aj = 1
	if 0 <= P {
		aO = aj
		goto j
	}
	if 50 < uint32((P+62)&255) {
		aO = 0
		goto j
	}
	if 4294967279 < uint32(P) {
		goto K
	}
	b6 = 2
L:
	aO = base.B2i32(4294967263 < uint32(P)) + b6
j:
	aP = P & 255
	ak = g + 1
	if uint32(ai) <= uint32(ak) {
		goto M
	}
	aQ = d + 37
	b7 = g ^ -1 + ai
	b8 = 3
	b9 = b7 & b8
	if uint32(ai-g-2) < uint32(b8) {
		goto N
	}
	Q = ak
	al = aj
	ca = aP
	cb = b7 & -4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ + base.I32_extend8_s(al)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cc)
	cd = 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cd))))
	*(*uint8)(unsafe.Add(a, uint32(aR+cd))) = uint8(ce)
	cf = 2
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cf))))
	*(*uint8)(unsafe.Add(a, uint32(aR+cf))) = uint8(cg)
	ch = 3
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ch))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+base.I32_extend8_s(al+ch)))) = uint8(ci)
	cj = 12
	ck = 6
	aS = ci + ((ce+(ca<<(uint(cj)%32)+cc<<(uint(ck)%32)))<<(uint(cj)%32) + cg<<(uint(ck)%32))
	aT = 4
	aU = Q + aT
	aV = al + aT
	cl = cb - aT
	if cl != 0 {
		Q = aU
		al = aV
		ca = aS
		cb = cl
		goto O
	}
	if b9 == 0 {
		aZ = aU
		a0 = aV
		a1 = aS
		goto k
	}
	cm = aU
	cn = aV
	co = aS
P:
	aW = cm
	aX = cn
	cp = co
	cq = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+base.I32_extend8_s(aX)))) = uint8(cr)
	aY = 1
	cs = aW + aY
	ct = aX + aY
	cu = cr + cp<<6
	cv = cq - aY
	if cv != 0 {
		aW = cs
		aX = ct
		cp = cu
		cq = cv
		goto Q
	}
	aZ = cs
	a0 = ct
	a1 = cu
k:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aO
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a1
	R = aZ
	goto b
e:
	goto J
a:
	if uint32(q&65535) <= 255 {
		goto R
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU + bV
	cZ = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(cZ)
	if A <= bV {
		goto S
	}
	bW = -2
T:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX + 1
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(q)
	b0 = z
	b1 = G
	b2 = H
	b3 = I
	b4 = J
	b5 = A + bW
	goto G
U:
	if W&65535 == 0 {
		s = w
		B = f
		K = l
		L = x
		N = y
		O = e
		goto c
	}
	z = w
	q = W
	G = f
	A = l
	H = x
	I = y
	J = e
	goto a
V:
	X = U & 255
	bO = V + (X - aH)
	if base.I32_extend8_s(v) <= base.I32_extend8_s(U) {
		aN = bO
		goto l
	}
	aJ = v & 255
	bP = (v - X) & 3
	if bP == 0 {
		goto W
	}
	bQ = V - aJ
	ad = X
	bR = bP
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(ad+(d+37)))) = uint8(cT)
	bS = 1
	aK = ad + bS
	bT = bR - bS
	if bT != 0 {
		ad = aK
		bR = bT
		goto X
	}
	aL = aK
	ae = aK + bQ
Y:
	if 4294967292 < uint32(X-aJ) {
		aN = ae
		goto l
	}
	af = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af + (aL + d)
	ah = af + ae
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag+37))) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ah+1))))
	*(*uint8)(unsafe.Add(a, uint32(ag+38))) = uint8(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ah+2))))
	*(*uint8)(unsafe.Add(a, uint32(ag+39))) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ah+3))))
	*(*uint8)(unsafe.Add(a, uint32(ag+40))) = uint8(cX)
	aM = af + 4
	if aJ-aL != aM {
		af = aM
		goto Z
	}
	aN = aM + ae
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(v)
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto g
m:
	cP = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[79])))
	f = bK - cP
	if 4 <= au {
		goto aa
	}
ab:
	bM = 2
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(bd+f>>10<<1))))
	cR = *(*int32)(unsafe.Add(a, uint32(bd+int32(uint32(f)>>(uint(bM)%32))&252+cQ<<(uint(bM)%32))))
	aI = cR
ac:
	bN = f & 15
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aa+aI<<5&2097120+bN<<1))))
	if int32(uint32(aI)>>(uint(bN)%32))&65536 != 0 {
		z = w
		q = W
		G = f
		A = l
		H = x
		I = y
		J = e
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+35)))
	if cS|base.B2i32(uint32(f-57344) < 6400) != 0 {
		goto U
	}
	if 131071 < uint32(f-983040) {
		s = w
		B = f
		K = l
		L = x
		N = y
		O = e
		goto c
	}
	if W&65535 != 0 {
		z = w
		q = W
		G = f
		A = l
		H = x
		I = y
		J = e
		goto a
	}
	s = w
	B = f
	K = l
	L = x
	N = y
	O = e
	goto c
n:
	bI = 255
	aH = v & bI
	if aH != e&bI {
		goto V
	}
	w = V
	bJ = aH
	bK = bH
	x = V
	y = v
	goto m
z:
	au = base.I32_extend8_s(e)
	if au <= base.I32_extend8_s(i) {
		bH = ab
		V = n
		v = i
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = e & 255
	D = n
	t = i
	E = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cE) <= uint32(D) {
		goto ae
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bj = base.I32_extend8_s(av)
	bk = 0
	if base.B2i32(base.B2i32(uint32(bi) < 3) == bk)&base.B2i32(uint32(t&255) < 2) == bk {
		aw = base.B2i32(bj < -64)
		goto o
	}
	if bi == 3 {
		goto af
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>4))+uint32(_consts[80]))))
	aw = cG & (int32(1) << (uint(E&7) % 32))
o:
	if aw == 0 {
		goto ag
	}
	bl = 1
	bm = D + bl
	bn = E<<6 + av
	bo = base.I32_extend8_s(t + bl)
	if bo < au {
		D = bm
		t = bo
		E = bn
		goto ad
	}
	w = bm
	bJ = e & 255
	bK = bn
	x = n
	y = i
	goto m
ae:
	ax = 255
	bp = t & ax
	bq = U & ax
	if base.I32_extend8_s(t) <= base.I32_extend8_s(U) {
		goto ah
	}
	ac = bq
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ac+(n-i&255)))))
	*(*uint8)(unsafe.Add(a, uint32(d+37+ac))) = uint8(cH)
	ay = ac + 1
	if uint32(ay) < uint32(bp) {
		ac = ay
		goto ai
	}
	br = n - i&255 + ay
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e & ax
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = br
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cI
	goto g
af:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(E&15)+uint32(_consts[78]))))
	aw = cF & (int32(1) << (uint(int32(uint32(bj&224)>>5)) % 32))
	goto o
ag:
	bH = E
	V = D
	v = t
	goto n
ah:
	br = D + (bq - bp)
	goto aj
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	R = j
	goto b
ak:
	aG = 1
	bF = j + aG
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cO<<(uint(aG)%32)+p<<(uint(aG)%32)))))
	if bG != 0 {
		z = bF
		q = bG
		G = p
		A = k
		H = n
		I = i
		J = e
		goto a
	}
	s = bF
	B = p
	K = k
	L = n
	N = i
	O = e
	goto c
C:
	if int32(uint32(cD)>>(uint(int32(uint32(p)>>2))%32))&1 == 0 {
		goto ak
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs + az
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(o)
	aA = j + az
	if aA != C {
		j = aA
		k = k - az
		goto A
	}
	g = aA
	goto e
p:
	T = j
	at = 0
	ab = p
	l = k
	n = u
	i = F
	U = bD
	e = bE
	goto h
i:
	bD = 0
	bE = bC
	goto p
f:
	if 4294967279 < uint32(o) {
		goto al
	}
	bB = 2
am:
	bC = base.B2i32(4294967263 < uint32(o)) + bB
	goto i
an:
	if uint32(o) <= 4294967284 {
		goto f
	}
	bD = 0
	bE = 0
	goto p
D:
	if 4294967277 < uint32(o) {
		goto an
	}
	bt = p & 15
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[78]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if int32(uint32(cJ)>>(uint(int32(uint32(bu)>>5))%32))&1 == 0 {
		goto f
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	aB = cK ^ 128
	if 63 < uint32(aB) {
		goto f
	}
	bv = j + 3
	bw = bu&63 | bt<<6
	aC = 1
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(aq+bw<<(uint(aC)%32)))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cL<<(uint(aC)%32)+aB<<(uint(aC)%32)))))
	if bx != 0 {
		z = bv
		q = bx
		G = p
		A = k
		H = u
		I = F
		J = e
		goto a
	}
	s = bv
	B = bw<<6 | aB
	K = k
	L = u
	N = F
	O = e
	goto c
al:
	bB = 3
	goto am
aa:
	bL = 0
	if cB&1 == bL {
		aI = bL
		goto ac
	}
	goto ab
W:
	aL = X
	ae = bO
	goto Y
S:
	*(*uint8)(unsafe.Add(a, uint32(h)+76)) = uint8(q)
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+63)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	R = z
	goto b
R:
	bW = -1
	goto T
E:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c4
	g = s
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	g = s
	goto e
K:
	b6 = 3
	goto L
M:
	aZ = ak
	a0 = aj
	a1 = aP
	goto k
N:
	cm = ak
	cn = aj
	co = aP
	goto P
}
func Fn23785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, bz, d, aA, bA, Q, aB, aC, bB, bC, aD, aE, G, aF, bD, aG int32
	var bE, bF, aH, aI, bG, p, bH, R, aJ, bI, aK, S, aL, aM, q, T int32
	var aN, U, bJ, H, bK, V, W, bL, x, aO, X, aP, bM, Y, I, Z int32
	var aQ, aR, aS, u, bN, aT, aa, bO, y, bP, ab, ac, aU, aV, ad, aW int32
	var ae, aX, aY, aZ, a0, a1, z, a2, a3, bQ, a4, af, ag, bR, bS, bT int32
	var a5, g, J, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, h, a6, ah, a7, a8, A, n, ca, a9, B, cb, cc, cd int32
	var ce, C, c, ba, ai, l, cf, aj, bb, cg, bc, v, bd, K, j, ch int32
	var ci, cj, ck, cl, cm, be, cn, e, co, cp, cq, cr, cs, ak, ct, cu int32
	var cv, r, al, bf, am, cw, L, cx, an, ao, cy, D, bg, ap, bh, cz int32
	var aq, N, ar, bi, bj, bk, w, cA, bl, as, cB, E, cC, at, au, bm int32
	var bn, av, bo, aw, bp, bq, br, bs, bt, F, bu, bv, i, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, bw, O, P int32
	var bx, k, c9, da, db, dc, dd, de, by, df, f, dg, dh, di, dj, dk int32
	var ax, dl, dm, dn, do, dp, dq, dr, ay, ds, dt, du, dv, o, dw, dx int32
	var dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var s, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, t, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em int64
	_, _, _, _, _, _, _, _, _ = bE, bS, cb, cj, cl, db, dd, dp, dz
	az = 0
	bz = m.G0
	d = bz - 352
	m.G0 = d
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if az < aA {
		goto p
	}
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+292)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25677624
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 57563548
	Q = 0
	aB = 65
	base.MemoryFill(m, d+220, Q, aB)
	base.MemoryFill(m, d+84, Q, aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if l2 == Q {
		goto q
	}
	m.StepsLeft = b - 1
	Fn23788(m, d+12, l2, aC, d+152)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
r:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+292)))
	if aD&1 != 0 {
		goto s
	}
	aE = aD & 30
t:
	*(*uint16)(unsafe.Add(a, uint32(d)+292)) = uint16(aE)
	G = az
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(G+(d+132)))))
	if 0 < aF {
		goto v
	}
w:
	aI = G + 1
	if aI != 16 {
		G = aI
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = d + 288
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if R < 0 {
		goto x
	}
	aJ = R >> 5
y:
	if aJ == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if R&2 != 0 {
		goto z
	}
	aK = bI
A:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if uint32((S-65)&65535) < 26 {
		goto B
	}
	if 25 < uint32((S-97)&65535) {
		goto i
	}
	aL = -280
C:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+bG+S<<2)))
	if aM == 0 {
		goto i
	}
	q = aM
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	if aN&1 != 0 {
		goto E
	}
	U = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if T < U {
		goto F
	}
	H = T >> 5
G:
	bK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	V = base.I32_extend16_s(aN)
	if V&2 != 0 {
		goto H
	}
	W = bK
I:
	bL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V < 0 {
		goto J
	}
	x = V >> 5
K:
	aO = 0
	if aO < x {
		goto L
	}
	X = aO
M:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if aP&1 != 0 {
		z = 255
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = base.I32_extend16_s(aP)
	if Y < 0 {
		goto N
	}
	I = Y >> 5
O:
	if U < I {
		goto P
	}
	Z = I
Q:
	aQ = I - Z
	if H < aQ {
		goto R
	}
	aR = aQ
S:
	aS = 0
	if aS <= H {
		goto T
	}
	u = aS
U:
	if W == 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aT = x >> 31 & x << 1
	aa = W + aT
	if X < 0 {
		goto W
	}
	y = X
X:
	bP = base.B2i32(u < y)
	ab = base.B2i32(y < u) - bP
	if u < y {
		goto Y
	}
	ac = y
Z:
	if ac <= 0 {
		z = ab
		goto f
	}
	if Y&2 != 0 {
		goto aa
	}
	aU = bN
ab:
	aV = Z<<1 + aU
	if aV == aa {
		z = ab
		goto f
	}
	ad = aV
	aW = ac + 1
	ae = aa
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if aX == aY {
		goto ad
	}
	z = int32(uint32(aX-aY)>>15) | 1
f:
	a2 = base.I32_extend8_s(z)
ae:
	a3 = a2
af:
	if a3 == 0 {
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if a4 != 0 {
		q = a4
		goto D
	}
i:
	af = 0
ah:
	if af == 0 {
		goto k
	}
	ag = 0
	if base.B2i32(l3 == ag)&base.B2i32(l2 != ag) == ag {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	bS = Fn23024(m, l4, af)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	g = d + 152
	J = d + 4
	if J != 0 {
		goto ak
	}
al:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+116)))
	if bU != 0 {
		h = 0
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+117)))
	if bV != 0 {
		h = 1
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+118)))
	if bW != 0 {
		h = 2
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+119)))
	if bX != 0 {
		h = 3
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+120)))
	if bY != 0 {
		h = 4
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+121)))
	if bZ != 0 {
		h = 5
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+122)))
	if b0 != 0 {
		h = 6
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+123)))
	if b1 != 0 {
		h = 7
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+124)))
	if b2 != 0 {
		h = 8
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+125)))
	if b3 != 0 {
		h = 9
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+126)))
	if b4 != 0 {
		h = 10
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+127)))
	if b5 != 0 {
		h = 11
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	if b6 != 0 {
		h = 12
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+129)))
	if b7 != 0 {
		h = 13
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+130)))
	if b8 != 0 {
		h = 14
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+131)))
	if b9 == 0 {
		goto am
	}
	h = 15
c:
	a6 = d + 252
	ah = int32(*(*int8)(unsafe.Add(a, uint32(h+a6))))
	if uint32(ah-65) < 26 {
		goto an
	}
	if 25 < uint32(ah-97) {
		goto ao
	}
	a7 = -280
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+a5+ah&65535<<2)))
	if a8 != 0 {
		goto aq
	}
ar:
	B = 0
j:
	if B != 0 {
		goto as
	}
	C = a5
at:
	c = d + 152
	ba = 0
	ai = base.B2i32(l2 != ba)
	l = d + 288
	cf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if aj < ba {
		goto au
	}
	bb = aj >> 5
av:
	if bb == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if aj&2 != 0 {
		goto aw
	}
	bc = cg
ax:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if uint32((v-65)&65535) < 26 {
		goto ay
	}
	if 26 <= uint32((v-97)&65535) {
		goto l
	}
	bd = -280
az:
	K = *(*int32)(unsafe.Add(a, uint32(bd+C+v<<2)))
	if K == 0 {
		goto aA
	}
	if K != 0 {
		goto aB
	}
aC:
	O = 0
aD:
	if O == 0 {
		goto aE
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(C)+212)))
	if do == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dp = Fn23024(m, O+72, l1)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(O)+136)) = uint8(ai)
d:
	m.StepsLeft = b - 1
	dz = Fn23018(m, d+288)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
aF:
	m.G0 = d + 352
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aA
	goto aF
q:
	m.StepsLeft = b - 1
	Fn23788(m, d+12, l1, aC, d+152)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
s:
	aE = 2
	goto t
v:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(G+(d+116)))))
	aG = aF
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bD)
	m.StepsLeft = b - 1
	bE = Fn22999(m, d+288, d+4, 0, 1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aH = aG - 1
	if aH != 0 {
		aG = aH
		goto aG
	}
	goto w
x:
	aJ = bH
	goto y
z:
	aK = d + 294
	goto A
B:
	aL = -256
	goto C
E:
	a3 = (T ^ -1) & 1
	goto af
F:
	H = bJ
	goto G
H:
	W = q + 10
	goto I
J:
	x = bL
	goto K
L:
	X = x
	goto M
N:
	I = bM
	goto O
P:
	Z = U
	goto Q
R:
	aR = H
	goto S
T:
	u = aR
	goto U
V:
	a2 = base.I32_extend8_s(base.B2i32(u != 0))
	goto ae
W:
	m.StepsLeft = b - 1
	bO = Fn23267(m, aa+aT)
	a = m.M
	b = m.StepsLeft
	y = bO
	goto X
Y:
	ac = u
	goto Z
aa:
	aU = d + 294
	goto ab
ad:
	aZ = 2
	a0 = 1
	a1 = aW - a0
	if a0 < a1 {
		ad = ad + aZ
		aW = a1
		ae = ae + aZ
		goto ac
	}
	z = ab
	goto f
ag:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+136)))
	*(*uint8)(unsafe.Add(a, uint32(d+11))) = uint8(bQ)
	af = q + 72
	goto ah
ai:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if bR != 0 {
		goto k
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto al
am:
	B = 0
	goto j
an:
	a7 = -256
	goto ap
ao:
	B = 0
	goto j
aq:
	A = a8
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if J != 0 {
		goto aI
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(n)+100))
	dK = *(*int64)(unsafe.Add(a, uint32(a6)))
	dL = *(*int64)(unsafe.Add(a, uint32(n+108)))
	dM = *(*int64)(unsafe.Add(a, uint32(d+260)))
	if dJ^dK|(dL^dM) != 0 {
		goto g
	}
	dN = *(*int64)(unsafe.Add(a, uint32(n)+116))
	dO = *(*int64)(unsafe.Add(a, uint32(g)+116))
	dP = *(*int64)(unsafe.Add(a, uint32(n+124)))
	dQ = *(*int64)(unsafe.Add(a, uint32(d+276)))
	if base.B2i32(dN^dO|(dP^dQ) == 0) == 0 {
		goto g
	}
m:
	B = A + 72
	goto j
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+140))
	if a9 != 0 {
		A = a9
		goto aH
	}
	goto ar
aI:
	dB = *(*int64)(unsafe.Add(a, uint32(n)+68))
	dC = *(*int64)(unsafe.Add(a, uint32(g)+68))
	dD = *(*int64)(unsafe.Add(a, uint32(n+76)))
	dE = *(*int64)(unsafe.Add(a, uint32(d+228)))
	if dB^dC|(dD^dE) != 0 {
		goto g
	}
	dF = *(*int64)(unsafe.Add(a, uint32(n)+84))
	dG = *(*int64)(unsafe.Add(a, uint32(g)+84))
	dH = *(*int64)(unsafe.Add(a, uint32(n+92)))
	dI = *(*int64)(unsafe.Add(a, uint32(d+244)))
	if base.B2i32(dF^dG|(dH^dI) == 0) == 0 {
		goto g
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A)+136)))
	if ca == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	goto m
as:
	m.StepsLeft = b - 1
	cb = Fn23024(m, l4, B)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	if l2 != 0 {
		goto aJ
	}
aK:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	C = ce
	goto at
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cd != 0 {
		goto d
	}
	goto aK
e:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto d
n:
	dv = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dv {
		o = j
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+136)) = uint8(ai)
	if 97 <= uint32(v) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(C+v<<2-256))) = j
	goto d
o:
	dr = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dr {
		o = k
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+136)) = uint8(ai)
	ay = *(*int32)(unsafe.Add(a, uint32(P)+140))
	if ay != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(P)+140)) = k
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65567
	goto d
au:
	bb = cf
	goto av
aw:
	bc = d + 294
	goto ax
ay:
	bd = -256
	goto az
aA:
	m.StepsLeft = b - 1
	j = Fn21879(m, 144)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if j == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 57563564
	m.StepsLeft = b - 1
	cj = Fn23012(m, j+4, l)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 0
	m.StepsLeft = b - 1
	cl = Fn23012(m, j+72, l1)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = be
	cn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if be < cn {
		o = j
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn21879(m, 136)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if e != 0 {
		goto aP
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cs {
		o = j
		goto e
	}
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ak != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = e
	if e != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	o = j
	goto e
aO:
	ci = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ci {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto d
aP:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = 57563548
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = s
	dR = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = d6
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	*(*uint8)(unsafe.Add(a, uint32(e)+132)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cq <= 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn23071(m, e)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto n
aR:
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aS
aB:
	r = K
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	if bf&1 != 0 {
		goto aU
	}
	am = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if al < am {
		goto aV
	}
	L = al >> 5
aW:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	an = base.I32_extend16_s(bf)
	if an&2 != 0 {
		goto aX
	}
	ao = cx
aY:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if an < 0 {
		goto aZ
	}
	D = an >> 5
a0:
	bg = 0
	if bg < D {
		goto a1
	}
	ap = bg
a2:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bh&1 != 0 {
		F = 255
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = base.I32_extend16_s(bh)
	if aq < 0 {
		goto a3
	}
	N = aq >> 5
a4:
	if am < N {
		goto a5
	}
	ar = N
a6:
	bi = N - ar
	if L < bi {
		goto a7
	}
	bj = bi
a8:
	bk = 0
	if bk <= L {
		goto a9
	}
	w = bk
ba:
	if ao == 0 {
		goto bb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bl = D >> 31 & D << 1
	as = ao + bl
	if ap < 0 {
		goto bc
	}
	E = ap
bd:
	cC = base.B2i32(w < E)
	at = base.B2i32(E < w) - cC
	if w < E {
		goto be
	}
	au = E
bf:
	if au <= 0 {
		F = at
		goto h
	}
	if aq&2 != 0 {
		goto bg
	}
	bm = cA
bh:
	bn = ar<<1 + bm
	if bn == as {
		F = at
		goto h
	}
	av = bn
	bo = au + 1
	aw = as
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bp == bq {
		goto bj
	}
	F = int32(uint32(bp-bq)>>15) | 1
h:
	bu = base.I32_extend8_s(F)
bk:
	bv = bu
bl:
	if bv != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+68))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cD != cE {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF != cG {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cH != cI {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cJ != cK {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cL != cM {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cN != cO {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cP != cQ {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cR != cS {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cT != cU {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cV != cW {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cX != cY {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cZ != c0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if c1 != c2 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c3 != c4 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if c5 != c6 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if c7 == c8 {
		O = r
		goto aD
	}
b:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if bw != 0 {
		r = bw
		goto aT
	}
	goto aC
aU:
	bv = (al ^ -1) & 1
	goto bl
aV:
	L = cw
	goto aW
aX:
	ao = r + 10
	goto aY
aZ:
	D = cy
	goto a0
a1:
	ap = D
	goto a2
a3:
	N = cz
	goto a4
a5:
	ar = am
	goto a6
a7:
	bj = L
	goto a8
a9:
	w = bj
	goto ba
bb:
	bu = base.I32_extend8_s(base.B2i32(w != 0))
	goto bk
bc:
	m.StepsLeft = b - 1
	cB = Fn23267(m, as+bl)
	a = m.M
	b = m.StepsLeft
	E = cB
	goto bd
be:
	au = w
	goto bf
bg:
	bm = d + 294
	goto bh
bj:
	br = 2
	bs = 1
	bt = bo - bs
	if bs < bt {
		av = av + br
		bo = bt
		aw = aw + br
		goto bi
	}
	F = at
	goto h
aE:
	P = K
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)+140))
	if bx != 0 {
		P = bx
		goto bm
	}
	m.StepsLeft = b - 1
	k = Fn21879(m, 144)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if k == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 57563564
	m.StepsLeft = b - 1
	db = Fn23012(m, k+4, l)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = 0
	m.StepsLeft = b - 1
	dd = Fn23012(m, k+72, l1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = by
	df = *(*int32)(unsafe.Add(a, uint32(l5)))
	if by < df {
		o = k
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn21879(m, 136)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if f != 0 {
		goto bo
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dk {
		o = k
		goto e
	}
bp:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if ax != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = f
	if f != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	o = k
	goto e
bn:
	da = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < da {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto d
bo:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = 57563548
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+92)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+108)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+116)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+124)) = t
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(f)+92)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(f)+108)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(f)+124)) = el
	em = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(f)+116)) = em
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	*(*uint8)(unsafe.Add(a, uint32(f)+132)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l5)))
	if di <= 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn23071(m, f)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto o
bq:
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto br
aM:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	m.StepsLeft = b - 1
	m.T0[dt].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aN
aL:
	*(*int32)(unsafe.Add(a, uint32(C+v<<2-280))) = j
	goto d
}
func Fn24687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bF, c, bG, al, bH, bI, bJ, bK, L, bL, bM, bN, bO, r, am int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, s, b2, b3 int32
	var b4, b5, b6, o, p, q, T, d, f, an, x, b7, U, ao, ap, V int32
	var b8, W, aq, b9, ar, as, N, at, ca, cb, au, cc, y, O, X, Y int32
	var z, av, aw, ax, cd, ay, az, aA, Z, aB, aC, ce, cf, aD, cg, A int32
	var aa, aE, aF, P, aG, ab, ch, aH, ci, Q, aI, cj, ck, aJ, aK, aL int32
	var cl, cm, cn, aM, co, cp, cq, cr, aN, aO, cs, ct, cu, cv, aP, aQ int32
	var cw, cx, cy, cz, aR, ac, aS, cA, cB, aT, cC, aU, B, ad, cD, ae int32
	var aV, cE, cF, cG, C, cH, cI, cJ, aW, cK, aX, D, af, cL, ag, aY int32
	var aZ, cM, cN, cO, g, ah, R, cP, E, cQ, cR, cS, a0, cT, S, cU int32
	var t, a1, h, cV, cW, cX, cY, cZ, c0, c1, c2, c3, a2, c4, a3, a4 int32
	var c5, F, a5, c6, c7, a6, c8, ai, a7, c9, da, db, dc, dd, k, a8 int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var a9, du, dv, dw, dx, ba, dy, bb, bc, dz, dA, dB, dC, dD, G, H int32
	var u, bd, i, dE, dF, dG, dH, dI, dJ, dK, dL, dM, be, dN, bf, bg int32
	var dO, I, bh, dP, dQ, bi, dR, aj, bj, dS, dT, dU, dV, dW, l, bk int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var bl, ed, ee, ef, eg, bm, eh, bn, bo, ei, ej, ek, el, em, J, v int32
	var w, bp, j, en, eo, ep, eq, er, es, et, eu, ev, bq, ew, br, bs int32
	var ex, K, bt, ey, ez, bu, eA, ak, bv, eB, eC, eD, eE, eF, n, bw int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var bx, eW, eX, eY, eZ, by, bz, bA, e0, bB, e1, e2, e3, e4, e5, bC int32
	var bD, bE, e6, e7, e8, e9, fa int32
	_, _, _, _ = ca, ce, cj, cR
	e = 0
	bF = m.G0
	c = bF - 160
	m.G0 = c
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < bG {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if base.B2i32(3 < uint32(al))|base.B2i32(al == 1) != 0 {
		o = e
		p = e
		q = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	m.StepsLeft = b - 1
	bJ = Fn24367(m, bH, bI)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		o = e
		p = e
		q = e
		goto b
	}
	L = 1
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	m.StepsLeft = b - 1
	bN = Fn24367(m, bL, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		o = e
		p = e
		q = L
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	am = 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	switch bP {
	case 0:
		goto p
	default:
		s = am
	case 2:
		goto q
	}
c:
	if s == 0 {
		o = e
		p = s
		q = L
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if b2 != 3 {
		o = e
		p = s
		q = L
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	m.StepsLeft = b - 1
	b5 = Fn24367(m, b3, b4)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	o = b5
	p = 1
	q = L
b:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = T
	d = l1 + 4
	f = l0 + 948
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	x = base.I32_extend16_s(an)
	if an&17 != 0 {
		U = T
		goto e
	}
	if x&2 != 0 {
		U = l0 + 958
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = b7
e:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = x >> 5
	if x < 0 {
		goto r
	}
	V = ap
s:
	if V != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	aL = 0
v:
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cl {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+140))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if o == 0 {
		goto w
	}
	aN = e
x:
	if p == 0 {
		goto y
	}
	aP = e
z:
	if q == 0 {
		goto A
	}
	aR = e
B:
	ac = aL - (cn + cm)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aN|aP|aR == 0 {
		g = ac
		ah = aS
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = l1 + 8
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cC != 0 {
		goto C
	}
	aU = aT
D:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1+aU+aS<<1))))
	ad = 0
	if B < ad {
		ae = ad
		goto g
	}
	if uint32(B) <= 255 {
		goto E
	}
	if 27 < uint32(B-8206) {
		ae = ad
		goto g
	}
	ae = base.B2i32(uint32(B-8232) < 4294967272)
g:
	aV = ae
F:
	if aV == 0 {
		goto G
	}
	C = ac
H:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cJ != 0 {
		goto I
	}
	aW = aT
J:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aX = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1+aW+cK<<(uint(aX)%32)+C<<(uint(aX)%32)-2))))
	af = 0
	if D < af {
		ag = af
		goto h
	}
	if uint32(D) <= 255 {
		goto K
	}
	if 27 < uint32(D-8206) {
		ag = af
		goto h
	}
	ag = base.B2i32(uint32(D-8232) < 4294967272)
h:
	aY = ag
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aY != 0 {
		g = C
		ah = aZ
		goto f
	}
	m.StepsLeft = b - 1
	cM = Fn23869(m, d, C+aZ, 32, 0, l4)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	g = cM + C
	ah = cO
f:
	m.StepsLeft = b - 1
	R = Fn24293(m, l2+4, l1+288, d, ah, l4)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	E = c + 8
	*(*int64)(unsafe.Add(a, uint32(E)+124)) = 20
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cQ)
	m.StepsLeft = b - 1
	cR = Fn24293(m, l3+4, l1+352, E, 0, l4)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a0 = g + R
	cT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	S = Fn23874(m, d, a0+cT, E, l4)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if o != 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+8))
	m.StepsLeft = b - 1
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, d, a9, a9+R, l4)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bb = dw + R
	bc = dy + (bb + g)
	dz = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ba, d, bc, bc+(dz+S), l4)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	G = dC + S
	H = bb
N:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if p != 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	m.StepsLeft = b - 1
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, d, bl, bl+H, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bn = ef + H
	bo = eh + (bn + g)
	ei = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	m.StepsLeft = b - 1
	el = m.T0[ek].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bm, d, bo, bo+(ei+G), l4)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	J = el + G
	v = bn
P:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if q != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eW = *(*int32)(unsafe.Add(a, uint32(w)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	m.StepsLeft = b - 1
	eY = m.T0[eX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, d, bx, bx+v, l4)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	bz = eY + v
	bA = bz + g
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bB = bA + e0
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e2 = *(*int32)(unsafe.Add(a, uint32(by)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	m.StepsLeft = b - 1
	e4 = m.T0[e3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, by, d, bB, bB+(e1+J), l4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bC = bA
	bD = e4 + J
	bE = bz
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn23890(m, l1, 4098, 0, e6, bE, l4)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn23890(m, l1, 4098, 1, bC+e8, bD, l4)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23863(m, E)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
d:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
p:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	s = base.B2i32(1 < b0)
	goto c
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, r, 39)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		s = am
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+24))
	m.StepsLeft = b - 1
	bW = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, r, 40)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	s = bW
	goto c
S:
	W = l0 + 952
	if V != 1 {
		goto T
	}
	N = 65535
U:
	at = 0
	m.StepsLeft = b - 1
	ca = Fn23872(m, d, at, W, 2, N-254, at, l4)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = N - 253
	O = au
	X = cc
	Y = au >> 5
	z = N - 256
V:
	if O < 0 {
		goto W
	}
	av = Y
X:
	if uint32(av) <= uint32(y) {
		goto Y
	}
	aw = 1
	ax = y + aw
	cd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if O&2 != 0 {
		goto Z
	}
	ay = cd
aa:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(aw)%32)+ay))))
	if uint32(az) < 256 {
		A = ax
		aa = O
		aE = X
		aF = Y
		P = z
		goto ab
	}
	aA = az
	Z = ax
ac:
	aB = aA - 256
	aC = aB + Z
	m.StepsLeft = b - 1
	ce = Fn23872(m, d, z, W, Z, aC, 0, l4)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aD = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = aC + 1
	aa = aD
	aE = cg
	aF = aD >> 5
	P = aB + z
ab:
	aG = 0
	if aa < aG {
		goto ad
	}
	ab = aF
ae:
	if ab != A {
		goto af
	}
	aJ = aG
	aK = P
ag:
	*(*int32)(unsafe.Add(a, uint32(c+144))) = z
	*(*int32)(unsafe.Add(a, uint32(c+140))) = aJ
	aL = aK
	goto v
r:
	V = ao
	goto s
t:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if b8 == 2 {
		goto S
	}
	goto u
T:
	aq = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x&aq != 0 {
		goto ah
	}
	ar = b9
ai:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+2)))
	if uint32(as) < 256 {
		y = aq
		O = x
		X = ao
		Y = ap
		z = 0
		goto V
	}
	N = as
	goto U
ah:
	ar = l0 + 958
	goto ai
W:
	av = X
	goto X
Y:
	aA = 65535
	Z = y + 1
	goto ac
Z:
	ay = l0 + 958
	goto aa
ad:
	ab = aE
	goto ae
af:
	if uint32(A) < uint32(ab) {
		goto aj
	}
	Q = 65279
ak:
	aI = A + 1
	m.StepsLeft = b - 1
	cj = Fn23872(m, d, P, W, aI, Q+aI, 0, l4)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aJ = Q
	aK = Q + P
	goto ag
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aa&2 != 0 {
		goto al
	}
	aH = ch
am:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1+aH))))
	Q = ci - 256
	goto ak
al:
	aH = l0 + 958
	goto am
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aN = base.B2i32(0 < cq)
	goto x
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	cs = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aP = base.B2i32(0 < cu)
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aR = base.B2i32(0 < cy)
	goto B
C:
	aU = cB
	goto D
E:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))))
	aV = int32(uint32(cD)>>2) & 1
	goto F
G:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	cF = Fn23869(m, d, cE, 32, 0, l4)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	C = cF + ac
	goto H
I:
	aW = cI
	goto J
K:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[82]))))
	aY = int32(uint32(cL)>>2) & 1
	goto L
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	h = c + 148
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+28))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, t, h)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if cY == 0 {
		k = t
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	m.StepsLeft = b - 1
	m.T0[c1].(func(*base.Module, int32, int32))(m, a1, h)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c3 == 0 {
		k = t
		goto i
	}
	a2 = l0 + 1480
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = 5
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	if a4 <= 0 {
		ai = a3
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	F = c5
	a5 = a4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if cZ == c6 {
		goto ao
	}
ap:
	a6 = a5 - 1
	if a6 != 0 {
		F = F + 12
		a5 = a6
		goto an
	}
	ai = a3
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = *(*int32)(unsafe.Add(a, uint32(a7)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+8))
	m.StepsLeft = b - 1
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, a7, c9, ai)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	k = dc
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	de = *(*int32)(unsafe.Add(a, uint32(c)+140))
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	m.StepsLeft = b - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, d, a8, de+(a8+(S+a0)), l4)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dh + dj
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	m.StepsLeft = b - 1
	dm = m.T0[dl].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dm + do
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dt - dr
	G = S
	H = R
	goto N
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ai = c8
	goto j
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if c7 == c4 {
		goto aq
	}
	goto ap
O:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	i = c + 148
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+28))
	m.StepsLeft = b - 1
	m.T0[dF].(func(*base.Module, int32, int32))(m, u, i)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if dH == 0 {
		l = u
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+28))
	m.StepsLeft = b - 1
	m.T0[dK].(func(*base.Module, int32, int32))(m, bd, i)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if dM == 0 {
		l = u
		goto k
	}
	be = l0 + 1480
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = 5
	bg = *(*int32)(unsafe.Add(a, uint32(be)+48))
	if bg <= 0 {
		aj = bf
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(be)))
	I = dO
	bh = bg
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if dI == dP {
		goto as
	}
at:
	bi = bh - 1
	if bi != 0 {
		I = I + 12
		bh = bi
		goto ar
	}
	aj = bf
l:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bj)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, bj, dS, aj)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	l = dV
k:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	m.StepsLeft = b - 1
	d0 = m.T0[dZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, d, bk, dX+(bk+(G+g+H)), l4)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d0 + d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	m.StepsLeft = b - 1
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d5 + d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	m.StepsLeft = b - 1
	ea = m.T0[d9].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ec - ea
	J = G
	v = H
	goto P
au:
	dR = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aj = dR
	goto l
as:
	dQ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dQ == dN {
		goto au
	}
	goto at
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	j = c + 148
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+28))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32, int32))(m, w, j)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if eq == 0 {
		n = w
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bp)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+28))
	m.StepsLeft = b - 1
	m.T0[et].(func(*base.Module, int32, int32))(m, bp, j)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if ev == 0 {
		n = w
		goto m
	}
	bq = l0 + 1480
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = 5
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	if bs <= 0 {
		ak = br
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bq)))
	K = ex
	bt = bs
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if er == ey {
		goto aw
	}
o:
	bu = bt - 1
	if bu != 0 {
		K = K + 12
		bt = bu
		goto av
	}
	ak = br
n:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	eB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(bv)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	m.StepsLeft = b - 1
	eE = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, bv, eB, ak)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	n = eE
m:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	m.StepsLeft = b - 1
	eJ = m.T0[eI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, d, bw, eG+(bw+(J+g+v)), l4)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eJ + eL
	eM = *(*int32)(unsafe.Add(a, uint32(n)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	m.StepsLeft = b - 1
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = eO + eQ
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	m.StepsLeft = b - 1
	eT = m.T0[eS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eV - eT
	bC = g + v
	bD = J
	bE = v
	goto R
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ak = eA
	goto n
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ez == ew {
		goto ax
	}
	goto o
	goto o
}
