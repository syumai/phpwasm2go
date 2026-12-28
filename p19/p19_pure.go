package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p13"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, w, ab, a9, ba, bb, ac, bc, bd, be, bf, G, ad, bg, ae, af int64
	var bh, c, ag, ah, ai, o, bi, x, bj, bk, H, I, bl, bm, aj, p int32
	var bn, i, l, bo, ak, q, bp, al, am, J, an, bq, br, bs, bt, bu int32
	var ao, ap, aq, ar, K, as, at, au, L, av, aw, bv, N, ax, bw, bx int32
	var by, bz, j, k, bA, O, bB, bC, bD, bE, P, bF, bG, e, bH, bI int32
	var bJ, bK, bL, bM, r, ay, az, bN, bO, bP, Q, bQ, g, bR, s, t int32
	var y, bS, d, aA, aB, z, R, aC, aD, bT, A, bU, B, bV, aE, C int32
	var bW, S, n, aF, aG, aH, aI, T, aJ, aK, aL, U, aM, aN, bX, u int32
	var aO, bY, bZ, aP, b0, b1, b2, aQ, b3, b4, b5, aR, aS, b6, b7, b8 int32
	var aT, aU, V, aV, W, aW, b9, X, ca, aX, v, aY, cb, cc, cd, D int32
	var Y, ce, aZ, Z, cf, cg, f, h, ch, ci, a0, a1, cj, a2, a3, ck int32
	var E, cl, a4, cm, a5, cn, co, aa, a6, a7, a8, cp, cq, cr, cs int32
	_, _, _, _ = be, bn, bp, cl
	F = 0
	bh = m.G0
	c = bh - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = F
	ag = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	ah = l0
	ai = ag
	w = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(ah) {
		goto g
	}
	o = c + 48
	bi = m.G0
	x = bi - 16
	m.G0 = x
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(bk) <= uint32(bj) {
		I = 0
		goto h
	}
	m.StepsLeft = b - 1
	H = Fn46(m, o, x+8)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		I = H
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(x)+8))
	a9 = int64(uint64(ab) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(a9)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = base.I32_wrap_i64(ab) & 7
	I = H
h:
	m.G0 = x + 16
	if I == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch bl - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	e = c + 48
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch bH {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	case 5:
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bM
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	ay = r
s:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(az) < uint32(ay) {
		goto t
	}
u:
	G = w
i:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ah = bO
	ai = bN
	w = G
	goto l
v:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Q = c - -64
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bQ < 0 {
		goto w
	}
	g = Q
x:
	bR = m.G0
	s = bR - 16
	m.G0 = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	y = c + 36
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	ad = *(*int64)(unsafe.Add(a, _consts[3]))
	if base.B2i32(ad == 0)|base.B2i32(w != ad) != 0 {
		D = 1
		goto e
	}
	bS = m.G0
	d = bS - 192
	m.G0 = d
	aA = -1
	aB = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA != 1 {
		goto z
	}
	aD = aB
A:
	if aD == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 4
C:
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aX
	v = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.G0 = d + 192
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aY|base.B2i32(uint32(v) < 256) == aX {
		goto D
	}
	if aY|base.B2i32(v == 4) != 1 {
		D = v
		goto e
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(cd)
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	D = v
e:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = Y
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ce != 0 {
		goto E
	}
	aZ = D
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = aZ
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if Z != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = Z + Y + 8
	cf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn6210(m, y, 11299312, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	f = c + 24
	m.StepsLeft = b - 1
	h = Fn42(m, c+12, y)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a0 < 0 {
		goto I
	}
	a1 = a0
J:
	if a1 != 0 {
		goto K
	}
L:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if cn < 0 {
		goto M
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a6 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ae = base.I64_extend_i32_u(a6) | base.I64_extend_i32_u(aa)<<32
P:
	af = ae
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 != 0 {
		goto R
	}
S:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(y)+11)))
	if cp < 0 {
		goto T
	}
U:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(Q)+11)))
	if cr < 0 {
		goto V
	}
W:
	m.G0 = c + 80
	m.StepsLeft = b
	return af
g:
	goto v
n:
	i = c + 36
	l = c + 48
	bo = m.G0
	ak = 16
	q = bo - ak
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	m.StepsLeft = b - 1
	bp = Fn46(m, l, q+8)
	a = m.M
	b = m.StepsLeft
	bb = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	J = base.I32_wrap_i64(bb)
	if uint32(al) < uint32(am+J) {
		goto X
	}
	m.StepsLeft = b - 1
	Fn6210(m, i, am, J)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = by + J
Y:
	bz = m.G0
	j = bz - 32
	m.G0 = j
	k = c - -64
	bA = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	if bA < 0 {
		goto Z
	}
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bE
	bd = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bd
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(P)
	m.G0 = j + 32
	bF = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if bF < P {
		goto ab
	}
ac:
	G = w
	goto i
m:
	bm = m.G0
	aj = 16
	p = bm - aj
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	bn = Fn46(m, c+48, p+8)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + aj
	G = ba
	goto i
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	an = 8593637
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if bq == 0 {
		goto ad
	}
	br = 8593638
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bs == 0 {
		N = br
		goto j
	}
	bt = 8593639
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bu == 0 {
		N = bt
		goto j
	}
	ao = 8593635
	ap = 8593636
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 4
	ar = ao + aq
	K = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = K
		goto ae
	}
	au = ar
	L = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	aw = au + av
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bv != 0 {
		au = aw
		L = L + av
		goto af
	}
	N = aw
j:
	ax = N - an
ag:
	m.StepsLeft = b - 1
	Fn6210(m, i, an, ax)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto Y
ad:
	ax = 0
	goto ag
a:
	m.StepsLeft = b
	return 0
Z:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = O
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	bB = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	if bB < O {
		goto ah
	}
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bD
	bc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bc
	goto aa
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn6405(m, bC)
	a = m.M
	b = m.StepsLeft
	goto ai
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn6405(m, bG)
	a = m.M
	b = m.StepsLeft
	goto ac
r:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	r = bL + 4
	goto d
q:
	m.StepsLeft = b - 1
	bf = Fn40(m, e)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	r = bK + base.I32_wrap_i64(bf)
	goto d
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	r = bJ + 8
	goto d
o:
	m.StepsLeft = b - 1
	be = Fn40(m, e)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	goto u
w:
	g = bP
	goto x
z:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = z
	R = d + 16
	*(*int32)(unsafe.Add(a, _consts[4])) = R
	aC = d + 12
	if 0|base.B2i32(aC == z) == z {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aD = z
	goto A
aj:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aC
	goto ak
B:
	if g&3 == 0 {
		n = g
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bT == 0 {
		goto al
	}
	A = g + 1
	if A&3 == 0 {
		n = A
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bU == 0 {
		u = A
		goto c
	}
	B = g + 2
	if B&3 == 0 {
		n = B
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bV == 0 {
		u = B
		goto c
	}
	aE = 3
	C = g + aE
	if C&aE == 0 {
		n = C
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bW == 0 {
		u = C
		goto c
	}
	S = g + 4
	if S&3 != 0 {
		u = S
		goto c
	}
	n = S
b:
	aF = n - 5
	aG = n - 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	T = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = T
		goto am
	}
	aL = aI
	U = T
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bX != 0 {
		aL = aN
		U = U + aM
		goto an
	}
	u = aN
c:
	aO = u - g
ao:
	m.StepsLeft = b - 1
	bY = Fn3115(m, g, aO)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto f
	}
	if bY != 0 {
		goto ap
	}
aq:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if b0 == 11201324 {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if b3 == 2 {
		goto as
	}
	aS = 4
at:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aS
	m.StepsLeft = b - 1
	Fn493(m, aQ, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto f
	}
k:
	m.StepsLeft = b - 1
	Fn1292(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 == 0 {
		goto C
	}
f:
	b8 = int32(m.ExcTag)
	bg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b8 == 0 {
		goto au
	}
	m.ExcPending = 1
	goto a
al:
	aO = 0
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 2
	goto aq
ar:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = b1 | 256
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto f
	}
	goto k
as:
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b4 == b5 {
		goto av
	}
	aR = 4
aw:
	aS = aR
	goto at
av:
	aR = 2
	goto aw
au:
	aT = int32(bg)
	m.G0 = d
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = d + 12
	W = 0
	aW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if base.B2i32(aW == W)|base.B2i32(aV == W) == W {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if X == 0 {
		goto az
	}
	aA = X
	aB = aU
	goto y
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b9 == aV {
		goto aA
	}
	X = 0
aB:
	goto ay
aA:
	X = aW
	goto aB
az:
	m.StepsLeft = b - 1
	Fn6208(m, V, aU)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cb = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(cb)
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	m.StepsLeft = b - 1
	Fn6199(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	D = v
	goto e
E:
	aZ = 3
	goto F
G:
	base.MemoryCopy(m, Y+11299320, int32(19687936), Z)
	goto H
I:
	a1 = ci
	goto J
K:
	m.StepsLeft = b - 1
	Fn47(m, f, 1, 2)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a2 < 0 {
		goto aC
	}
	a3 = a2
aD:
	m.StepsLeft = b - 1
	Fn48(m, f, base.I64_extend_i32_u(a3))
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	E = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	cl = base.B2i32(E < 0)
	if E < 0 {
		goto aE
	}
	a4 = h
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E < 0 {
		goto aG
	}
	a5 = E
aH:
	m.StepsLeft = b - 1
	Fn49(m, f, a4, a5)
	a = m.M
	b = m.StepsLeft
	goto L
aC:
	a3 = cj
	goto aD
aE:
	a4 = ck
	goto aF
aG:
	a5 = cm
	goto aH
M:
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn6405(m, co)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	if aa == 0 {
		ae = 0
		goto P
	}
	m.StepsLeft = b - 1
	Fn6405(m, aa)
	a = m.M
	b = m.StepsLeft
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	af = 0
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6405(m, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto S
T:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn6405(m, cq)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn6405(m, cs)
	a = m.M
	b = m.StepsLeft
	goto W
}
func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var h, b, D, j, f, l, n, E, ab, ac, ad, r, F, c, ae, af int32
	var s, G, i, ag, ah, H, ai, t, d, I, aj, u, ak, al, am, an int32
	var ao, ap, J, aq, ar, as, K, L, at, M, v, N, au, w, O, P int32
	var x, g, y, z, Q, R, A, B, e, av, aw, k, ax, ay, S, az int32
	var aA, T, U, aB, aC, V, C, o, W, aD, aE, aF, p, X, aG, aH int32
	var Y, q, Z, aI, aa, aJ int32
	h = 0 - l2
	b = l0
	D = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = b + l2
	f = D
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 16 < uint32(f) {
		goto i
	}
	switch f {
	case 0, 1:
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	w = 0 - l2
	O = b + l2*6
	P = b + l2
	x = b
	g = P
	y = 0
	z = b - l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(O) <= uint32(g) {
		goto o
	}
	m.StepsLeft = a - 1
	aE = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, g+w, g)
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto d
	}
	p = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		Y = b
		goto q
	}
	X = p - l2
	m.StepsLeft = a - 1
	aG = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, p+z, g)
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 < aG {
		p = X
		goto p
	}
	Y = X + g
q:
	q = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = q + l2
	if uint32(Z) <= uint32(Y) {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, Z, q)
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = q + w
	goto r
i:
	l = b + f*l2
	n = b + int32(uint32(f)>>1)*l2
	if 1024 <= uint32(f) {
		goto s
	}
	m.StepsLeft = a - 1
	Fn67(m, b, n, h+l, l3, l4)
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
t:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, j, n)
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = h + l
	F = j + l2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = F
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, j, c)
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < ae {
		goto w
	}
	G = r + h
	if c == G {
		d = c
		goto c
	}
	i = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto y
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, i)
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = l2 + c
	if i != t {
		r = i
		F = t
		goto u
	}
	d = t
c:
	I = d + h
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, j, I)
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = l - d
	if I-b < u {
		goto z
	}
	an = base.I32_div_u_s(u, l2)
	m.StepsLeft = a - 1
	Fn68(m, d, an, l2, l3, l4)
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = base.I32_div_u_s(d-b, l2)
	f = ap - 1
	goto h
s:
	E = int32(uint32(f)>>2) * l2
	m.StepsLeft = a - 1
	Fn66(m, b, b+E, n, E+n, h+l, l3, l4)
	a = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto t
	}
a:
	m.StepsLeft = a
	return
w:
	s = l2 + c
	if s != r {
		c = s
		goto v
	}
	d = s
	goto c
y:
	H = i + h
	if H != c {
		i = H
		goto x
	}
	d = c
	goto c
z:
	ak = base.I32_div_u_s(d-b, l2)
	m.StepsLeft = a - 1
	Fn68(m, b, ak-1, l2, l3, l4)
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = base.I32_div_u_s(u, l2)
	b = d
	D = am
	goto g
b:
	m.StepsLeft = a
	return
k:
	aa = b + l2
	m.StepsLeft = a - 1
	Fn67(m, b, aa, aa+l2, l3, l4)
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	M = b + l2
	v = l2 << 1
	N = b + v
	m.StepsLeft = a - 1
	Fn66(m, b, M, N, v+M, N+v, l3, l4)
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
l:
	K = b + l2
	L = l2 << 1
	m.StepsLeft = a - 1
	Fn65(m, b, K, b+L, K+L, l3, l4)
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
j:
	J = b + l2
	m.StepsLeft = a - 1
	aq = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, J)
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, J)
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
o:
	Q = 0
	R = l2 << 2
	A = Q
	B = b + l2*5
	e = O
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b+l2*f) <= uint32(e) {
		goto b
	}
	m.StepsLeft = a - 1
	av = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e+w, e)
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto e
	}
	k = A
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, k+(b+l2*3), e)
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto C
	}
	if k == l2*-3 {
		C = b
		goto f
	}
	U = k - l2<<1
	if Q-R != U {
		k = U
		goto B
	}
	m.StepsLeft = a - 1
	aB = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < aB {
		goto D
	}
	V = b
E:
	C = V
f:
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = o + e
	if uint32(W) <= uint32(C) {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, W, o+B)
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = o - l2
	goto F
e:
	A = A + l2
	B = l2 + B
	e = l2 + e
	goto A
C:
	S = k + (b + R)
	m.StepsLeft = a - 1
	az = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, S, e)
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		goto G
	}
	T = 0
H:
	C = T + S
	goto f
G:
	T = l2
	goto H
D:
	V = P
	goto E
d:
	x = x + l2
	g = l2 + g
	y = y - l2
	z = l2 + z
	goto n
}
func Fn169(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, L, b, r, s, N, t, O, u, v, j, P, Q, w, e, g int32
	var R, S, x, y, k, z, T, U, V, n, A, W, X, Y, d, Z int32
	var aa, h, ab, ac, ad, ae, af, ag, ah, ai, B, aj, C, ak, al, am int32
	var an, ao, ap, aq, f, ar, as, at, au, av, l, aw, D, ax, ay, E int32
	var i, F, az, aA, o, p, G, aB, aC, aD, H, I, J, K, aE int32
	var aF, aG int64
	_, _ = W, ak
	q = 0
	L = m.G0
	b = L - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 8 {
		goto j
	}
	u = r - 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if P&8 != 0 {
		goto m
	}
	w = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = c - 1
	R = Fn170(m, e, j, g)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	k = e + y
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	if z&16777216 != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	d = Fn4861(m)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.MemoryFill(m, d+8, int32(0), int32(40))
	*(*int64)(unsafe.Add(a, uint32(d))) = 73014444033
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa & 805306368
	h = d + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if ab != 1 {
		goto p
	}
	base.MemoryCopy(m, h, k, int32(92))
q:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ac == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 1 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if g == af {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ah | 67108864
	ai = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = c - 1
	B = Fn4873(m, ai)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if C == 0 {
		goto d
	}
	base.MemoryFill(m, B, int32(0), C)
d:
	m.StepsLeft = c - 1
	ak = Fn3105(m, b+48, b+28)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if am == 1 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+7)))
	if ao&4 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = c - 1
	Fn4827(m, ap)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(d&-2097152)))
	if f == au {
		goto w
	}
	m.StepsLeft = c - 1
	Fn4824(m, 8502842)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn661(m, H, I, 0, K, J)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
i:
	s = 1
	m.StepsLeft = c - 1
	Fn660(m, s, -1)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		H = s
		I = t
		J = t
		K = q
		goto f
	}
a:
	m.StepsLeft = c
	return
j:
	H = 9
	I = 1
	J = l0 + 48
	K = 18
	goto f
k:
	v = l0 - -64
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Q
	goto n
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if E == 0 {
		goto b
	}
	if E != 10 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F - 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	if G&65280 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	aG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aG
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)+208))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	Fn171(m, b+8, k, g, T, j, int32(uint32(z&8388608)>>23), U&805306368)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + A
	m.StepsLeft = c - 1
	W = Fn3105(m, b+A, b+28)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y - 1
	goto g
p:
	base.MemoryCopy(m, h, k, int32(156))
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ad
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	if ag&4 == 0 {
		goto d
	}
	goto u
h:
	goto g
v:
	as = *(*int32)(unsafe.Add(a, uint32(f)+212))
	m.StepsLeft = c - 1
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
y:
	m.StepsLeft = c - 1
	Fn4824(m, 8569732)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av - 224
	l = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if d == l {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = 16711935
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aw ^ (d + 220 ^ (base.I32_rotr(l, int32(24))&D | base.I32_rotr(l&D, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d
	goto h
x:
	aF = *(*int64)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	m.StepsLeft = c - 1
	Fn4869(m, i)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, u, v, Y, Z, w, x, y, z, aa, ab, A int64
	var B, ac, C, d, D, l, E, F, G, n, o, ad, H, p, I, e int32
	var q, J, K, ae, f, g, af, h, ag, L, N, c, O, P, Q, R int32
	var S, T, i, r, U, V, W, X, ah, j, s, ai, k int32
	t = 0
	B = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ac < B {
		k = 0
		goto a
	}
	C = 1
	d = B - C
	D = d << 2
	l = 20
	E = D + l
	F = l0 + E
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	n = l1 + l
	o = n + D
	ad = *(*int32)(unsafe.Add(b, uint32(o)))
	H = ad + C
	p = base.I32_div_u_s(G, H)
	I = l0 + l
	if uint32(G) < uint32(H) {
		h = d
		goto b
	}
	e = I
	q = n
	u = t
	v = t
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int64(*(*uint32)(unsafe.Add(b, uint32(e))))
	Z = int64(*(*uint32)(unsafe.Add(b, uint32(q))))
	w = Z*base.I64_extend_i32_u(p) + v
	x = Y - (u + w&4294967295)
	*(*uint32)(unsafe.Add(b, uint32(e))) = uint32(x)
	J = 4
	y = 32
	K = q + J
	if uint32(K) <= uint32(o) {
		e = e + J
		q = K
		u = int64(uint64(x)>>(uint(y)%64)) & 1
		v = int64(uint64(w) >> (uint(y) % 64))
		goto e
	}
	ae = *(*int32)(unsafe.Add(b, uint32(F)))
	if ae != 0 {
		h = d
		goto b
	}
	f = d
	g = E
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < 25 {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0+g-4)))
	if af != 0 {
		goto c
	}
	f = f - 1
	g = g - 4
	goto f
a:
	m.StepsLeft = a
	return k
b:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	N = ag - L
	if N != 0 {
		goto g
	}
	c = L<<2 + 16
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	P = *(*int32)(unsafe.Add(b, uint32(l1+c)))
	if O != P {
		goto i
	}
	R = 4
	if 24 < c+R {
		c = c - R
		goto h
	}
	S = 0
j:
	T = S
k:
	if T < 0 {
		k = p
		goto a
	}
	i = I
	r = n
	z = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(i))))
	ab = int64(*(*uint32)(unsafe.Add(b, uint32(r))))
	A = aa - (z + ab)
	*(*uint32)(unsafe.Add(b, uint32(i))) = uint32(A)
	U = 4
	V = r + U
	if uint32(V) <= uint32(o) {
		i = i + U
		r = V
		z = int64(uint64(A)>>32) & 1
		goto l
	}
	W = p + 1
	X = h<<2 + 20
	ah = *(*int32)(unsafe.Add(b, uint32(l0+X)))
	if ah != 0 {
		k = W
		goto a
	}
	j = X
	s = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j < 25 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0+j-4)))
	if ai != 0 {
		goto d
	}
	j = j - 4
	s = s - 1
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	h = f
	goto b
c:
	goto n
g:
	S = N
	goto j
i:
	if uint32(O) < uint32(P) {
		goto o
	}
	Q = 1
p:
	T = Q
	goto k
o:
	Q = -1
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = s
	k = W
	goto a
d:
	goto q
}
func Fn398(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, g, ae, af, y, z, A, aW, ag, p, ah, aX, aY, aZ, a0, ai int32
	var h, w, a1, a2, q, a3, a4, a5, aj, a6, a7, ak, c, i, al, am int32
	var B, C, a8, a9, an, k, ba, bb, D, E, j, bc, ao, F, G, H int32
	var ap, aq, ar, I, as, J, bd, at, au, K, L, N, O, be, bf, av int32
	var aw, P, bg, l, bh, ax, ay, Q, R, S, T, bi, bj, az, aA, U int32
	var bk, V, aB, W, X, aC, aD, aE, Y, aF, aG, r, bl, Z, aa, ab int32
	var aH, aI, aJ, ac, aK, aL, d, n, s, bm, bn, bo, bp, bq, br, bs int32
	var bt, t, bu, bv, bw, bx, by, e, ad, bz, bA, bB, bC, bD, bE, f int32
	var aM, bF, bG, bH, bI, bJ, u, aN, bK, aO, bL, o, aP, bM, aQ, bN int32
	var x, bO, aR, bP, aS, bQ, bR, v, aT, bS, aU, bT int32
	var bU, bV, bW, bX int64
	aV = m.G0
	g = aV - 32
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = 1
	y = ae & af
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = z + 16
	m.StepsLeft = b - 1
	aW = Fn6393(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn6381(m, A, 92, aW+af)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto t
	}
	ak = ae
	c = z
	i = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if ak&-256 != 2147483392 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	if al != 0 {
		goto v
	}
	am = 11295648
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	if B == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto y
	}
z:
	am = B + 32
	goto w
t:
	p = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = p&-8 + 24
	if y != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aZ = Fn4873(m, ah)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = 22
	h = aZ
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	w = h + 16
	if p != 0 {
		goto C
	}
D:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+w))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(w+(ag-a2-16)) {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	aj = m.T0[a5].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = a7
	c = aj
	i = aj
	goto u
A:
	m.StepsLeft = b - 1
	aX = Fn4825(m, ah)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		ai = 150
		h = aX
		goto B
	}
a:
	m.StepsLeft = b
	return 0
C:
	base.MemoryCopy(m, w, A, p)
	goto D
F:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a4)
	q = q + 1
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	D = 8560687
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if c == E {
		r = D
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if j == bc {
		goto G
	}
H:
	if uint32(j) < 2 {
		goto h
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(j+c)+14)))
	if bd == 24412 {
		r = D
		goto c
	}
	if j == 3 {
		goto I
	}
	l = j
J:
	if 4 <= uint32(l) {
		goto K
	}
	if l == 2 {
		goto L
	}
	V = l
M:
	if uint32(V) < 3 {
		goto h
	}
	aB = V
N:
	W = aB + c + 13
	X = 8422794
	aC = 3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aD == aE {
		goto P
	}
	aG = aD - aE
Q:
	if aG != 0 {
		goto h
	}
R:
	r = 8560639
c:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, r, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == 24 {
		goto S
	}
	if y|base.B2i32(Z&-2 != 4) != 0 {
		goto l
	}
	d = c + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z == 4 {
		goto T
	}
	t = 0
	if n|32 != 102 {
		e = t
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bu|32 != 97 {
		e = t
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bv|32 != 108 {
		e = t
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bw|32 != 115 {
		e = t
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bx|32 != 101 {
		e = t
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[19]))
	e = by
b:
	ad = e
m:
	if ad != 0 {
		goto d
	}
l:
	bz = *(*int32)(unsafe.Add(a, _consts[20]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bA&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bD = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = bD
V:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	m.StepsLeft = b - 1
	aM = Fn4436(m, bz, c, g+16)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aM == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = bH
e:
	if i == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aT&64 != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = bS - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto f
	}
	if aT&128 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
f:
	m.G0 = g + 32
	m.StepsLeft = b
	return v
n:
	if k == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ba&64 == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	goto g
v:
	an = al
aa:
	k = an
	goto n
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+104))
	an = a9
	goto aa
x:
	k = 0
	goto n
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a8 != 1 {
		goto ab
	}
	goto z
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
	goto Z
G:
	ao = 16
	F = 0
	if j == F {
		J = F
		goto o
	}
	G = c + ao
	H = E + ao
	ap = j
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aq == ar {
		goto ad
	}
	J = aq - ar
o:
	if J == 0 {
		r = D
		goto c
	}
	goto H
ad:
	I = 1
	as = ap - I
	if as != 0 {
		G = G + I
		H = H + I
		ap = as
		goto ac
	}
	J = F
	goto o
p:
	r = 8560590
	goto c
I:
	at = c + 16
	au = 8408626
	if at == au {
		goto ae
	}
	K = at
	L = au
	N = 3
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto ag
	}
	O = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[17]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[17]))))
	if av == aw {
		K = K + O
		L = L + O
		N = N - O
		goto af
	}
	P = av - aw
q:
	if P == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = bg
	goto J
ae:
	P = 0
	goto q
ag:
	P = 0
	goto q
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l+c)+12))
	if bh == 1952803932 {
		goto p
	}
	aB = l
	goto N
L:
	ax = c + 16
	ay = 8422795
	if ax == ay {
		goto ah
	}
	Q = ax
	R = ay
	S = 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto aj
	}
	T = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[17]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[17]))))
	if az == aA {
		Q = Q + T
		R = R + T
		S = S - T
		goto ai
	}
	U = az - aA
r:
	if U == 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = bk
	goto M
ah:
	U = 0
	goto r
aj:
	U = 0
	goto r
P:
	Y = 1
	aF = aC - Y
	if aF != 0 {
		W = W + Y
		X = X + Y
		aC = aF
		goto O
	}
	aG = 0
	goto Q
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8559120, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aN&64 != 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = bK - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto i
	}
	if aN&128 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto al
	}
am:
	x = 0
	if y != 0 {
		v = x
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bO == 0 {
		v = x
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bP - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		v = x
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4546(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = x
	goto e
S:
	aa = c + 16
	ab = 8598160
	aH = 24
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aI == aJ {
		goto ao
	}
	aL = aI - aJ
ap:
	if aL != 0 {
		goto l
	}
	goto d
ao:
	ac = 1
	aK = aH - ac
	if aK != 0 {
		aa = aa + ac
		ab = ab + ac
		aH = aK
		goto an
	}
	aL = 0
	goto ap
T:
	s = 0
	if n != 78 {
		goto aq
	}
ar:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bm|32 != 117 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bn|32 != 108 {
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bo|32 != 108 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, _consts[21]))
	ad = bp
	goto m
s:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bq|32 != 114 {
		e = s
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if br|32 != 117 {
		e = s
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bs|32 != 101 {
		e = s
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = bt
	goto m
aq:
	if base.B2i32(n == 84)|base.B2i32(n == 116) != 0 {
		goto s
	}
	if n != 110 {
		e = s
		goto b
	}
	goto ar
j:
	if n != 84 {
		e = s
		goto b
	}
	goto s
U:
	m.StepsLeft = b - 1
	bB = Fn4825(m, 32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = bB
	goto V
as:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
W:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bG&1 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
ak:
	m.StepsLeft = b - 1
	Fn6405(m, u)
	a = m.M
	b = m.StepsLeft
	goto i
al:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aP&64 != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = bM - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto k
	}
	if aP&128 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto am
at:
	m.StepsLeft = b - 1
	Fn6405(m, o)
	a = m.M
	b = m.StepsLeft
	goto k
X:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aA, c, O, aB, P, aC, Q, aD, R, S, T, U, aE, j, d int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f, V, A int32
	var s, aS, aT, aU, e, W, X, Y, aV, B, Z, aa, p, ab, C, aW int32
	var aX, aY, D, ac, aZ, E, a0, F, ad, t, a1, a2, a3, a4, a5, a6 int32
	var g, a7, u, a8, v, a9, ae, w, ba, G, k, af, ag, ah, ai, H int32
	var aj, ak, al, I, am, an, bb, q, l, h, bc, ao, bd, be, bf, bg int32
	var bh, bi, ap, bj, bk, bl, bm, aq, bn, bo, i, bp, ar, bq, br, bs int32
	var bt, bu, as, bv, bw, bx, by, bz, bA, J, at, au, K, bB, x, av int32
	var r, bC, L, N, aw, ax, n, y, bD, bE, ay, o, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, az, bN int32
	_, _, _, _, _ = a5, bs, bv, bG, bI
	z = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	O = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aB != O {
		goto n
	}
	Q = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD == 8 {
		goto o
	}
	R = Q
	S = 9
	T = 18
	U = 1
p:
	m.StepsLeft = b - 1
	Fn661(m, S, U, 0, T, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
o:
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	m.StepsLeft = b - 1
	d = Fn4341(m, c+24, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if aH != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if d != aI {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&32 != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	aL = Fn4494(m, d, base.B2i32(aK != 10206340))
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
r:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bL&64 != 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	az = bM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
n:
	P = 1
	m.StepsLeft = b - 1
	Fn660(m, P, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		R = z
		S = O
		T = z
		U = 0
		goto p
	}
a:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto c
h:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aO = Fn4409(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = aR
	V = 0
	A = aQ
	s = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto r
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS&4 != 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = aT
	W = aU
	X = s
	Y = f + 24
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aV == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 12 {
		goto v
	}
	p = f
	ab = B
	C = base.B2i32(B != 13)
w:
	if e != 0 {
		goto x
	}
	D = ab
y:
	if D&255 == 10 {
		goto z
	}
	F = p
	ad = D
A:
	if ad&255 != 13 {
		i = F
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if a1&2 != 0 {
		goto B
	}
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	a5 = Fn4664(m, a4, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g&3 == 0 {
		k = g
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a7 == 0 {
		goto D
	}
	u = g + 1
	if u&3 == 0 {
		k = u
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		q = u
		goto f
	}
	v = g + 2
	if v&3 == 0 {
		k = v
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a9 == 0 {
		q = v
		goto f
	}
	ae = 3
	w = g + ae
	if w&ae == 0 {
		k = w
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 0 {
		q = w
		goto f
	}
	G = g + 4
	if G&3 != 0 {
		q = G
		goto f
	}
	k = G
e:
	af = k - 5
	ag = k - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	H = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = H
		goto E
	}
	al = ai
	I = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bb != 0 {
		al = an
		I = I + am
		goto F
	}
	q = an
f:
	l = q - g
G:
	m.StepsLeft = b - 1
	h = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ao = h + 16
	if l != 0 {
		goto H
	}
I:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ao))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	bf = Fn777(m, be, j, h, 1, c+8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bh&64 != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bi - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	if bk == 0 {
		i = bf
		goto j
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl&64 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = bm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4547(m, l1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto c
t:
	e = V
	W = s
	X = s + 1
	Y = f + 16
	goto u
d:
	f = Y
	V = e
	A = A - 1
	s = X
	goto s
v:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aa != 0 {
		p = Z
		ab = aa
		C = 0
		goto w
	}
	goto d
x:
	m.StepsLeft = b - 1
	aW = Fn4295(m, j, e, C)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	D = aY
	goto y
j:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bp != 0 {
		goto J
	}
K:
	if e == 0 {
		goto L
	}
	if C != 0 {
		goto M
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if as != 0 {
		J = as
		goto m
	}
	m.StepsLeft = b - 1
	bv = Fn4664(m, e, c+40, c+44, c+4)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4446(m, bx, by, bz, i)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
z:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ == 1 {
		goto N
	}
	E = p
O:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	F = E
	ad = a0
	goto A
N:
	E = ac + 8
	goto O
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto d
	}
	goto C
D:
	l = 0
	goto G
H:
	base.MemoryCopy(m, ao, g, l)
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bq + 1
	goto K
L:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bs = Fn4448(m, br, W, i)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto i
m:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = base.I32_extend8_s(J)
	if 57 < au {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if au <= 47 {
		goto P
	}
Q:
	x = e + 16
	av = c + 44
	r = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	L = base.B2i32(bC == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(x+L))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(K)) != 0 {
		o = r
		goto b
	}
	aw = K - L
	ax = 10
	if base.B2i32(ax < aw)|base.B2i32(aw == ax)&base.B2i32(51 <= N) != 0 {
		o = r
		goto b
	}
	n = N - 48
	y = L + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = n
	if K == y {
		goto S
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	ay = (bE - 48) & 255
	if 9 < uint32(ay) {
		o = r
		goto b
	}
	n = n*10 + ay
	y = y + 1
	goto R
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	J = bu
	goto m
g:
	m.StepsLeft = b - 1
	bI = Fn4439(m, at, e, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
P:
	if J&255 != 45 {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((bB-58)&255) < 246 {
		goto g
	}
	goto Q
T:
	if o == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bG = Fn4450(m, at, bF, i)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto i
b:
	goto T
S:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bD == 45 {
		goto U
	}
	if n < 0 {
		o = r
		goto b
	}
V:
	o = 1
	goto b
U:
	if n-1 < 0 {
		o = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0 - n
	goto V
}
func Fn622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var by, cS, c, cT, B, cU, C, cV, bz, D, cW, aa, j, bA, bB, bC int32
	var bD, ab, bE, bF, bG, ac, bH, bI, cX, s, g, ad, bJ, bK, bL, cY int32
	var e, k, f, ae, bM, af, ag, ah, E, bN, ai, aj, bO, ak, al, bP int32
	var bQ, am, bR, an, ao, ap, F, bS, aq, ar, bT, as, at, bU, bV, au int32
	var bW, av, aw, ax, G, bX, ay, az, bY, aA, aB, bZ, b0, aC, b1, aD int32
	var aE, aF, H, b2, aG, aH, b3, aI, aJ, b4, b5, b6, aK, I, cZ, J int32
	var aL, b7, b8, c0, c1, aM, aN, b9, ca, aO, cb, aP, aQ, aR, K, cc int32
	var aS, aT, cd, aU, aV, ce, cf, aW, cg, aX, aY, aZ, L, ch, a0, a1 int32
	var ci, a2, a3, cj, ck, c2, a4, l, t, cl, cm, c3, n, o, a5, cn int32
	var a6, a7, a8, N, co, a9, ba, cp, cq, c4, c5, bb, bc, cr, cs, p int32
	var c6, ct, O, bd, P, c7, cu, Q, be, R, c8, bf, S, bg, T, c9 int32
	var cv, cw, h, i, u, da, U, bh, db, cx, cy, cz, cA, bi, cB, bj int32
	var q, r, V, cC, dc, cD, cE, bk, v, bl, cF, bm, bn, bo, W, cG int32
	var bp, bq, w, x, cH, cI, cJ, y, z, X, A, cK, cL, br, Y, bs int32
	var bt, Z, cM, dd, de, bu, bv, cN, cO, cP, df, dg, bw, bx, cQ, cR int32
	var d int32
	_, _, _, _ = c0, c4, dd, df
	by = 0
	cS = m.G0
	c = cS - 192
	m.G0 = c
	if l1&3 == by {
		j = l1
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cT == 0 {
		goto x
	}
	B = l1 + 1
	if B&3 == 0 {
		j = B
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if cU == 0 {
		s = B
		goto d
	}
	C = l1 + 2
	if C&3 == 0 {
		j = C
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if cV == 0 {
		s = C
		goto d
	}
	bz = 3
	D = l1 + bz
	if D&bz == 0 {
		j = D
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if cW == 0 {
		s = D
		goto d
	}
	aa = l1 + 4
	if aa&3 != 0 {
		s = aa
		goto d
	}
	j = aa
c:
	bA = j - 5
	bB = j - 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 4
	bD = bA + bC
	ab = bB + bC
	bE = *(*int32)(unsafe.Add(b, uint32(ab)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = ab
		goto y
	}
	bG = bD
	ac = ab
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 1
	bI = bG + bH
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if cX != 0 {
		bG = bI
		ac = ac + bH
		goto z
	}
	s = bI
d:
	g = s - l1
A:
	ad = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	if l0 != 0 {
		goto B
	}
C:
	if ad&1 != 0 {
		goto D
	}
	bK = ad
E:
	bL = 1
	cY = bK | bL
	*(*uint8)(unsafe.Add(b, _consts[23])) = uint8(cY)
	e = *(*int32)(unsafe.Add(b, _consts[24]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	f = *(*int32)(unsafe.Add(b, _consts[25]))
	if k|base.B2i32(f != bL) != 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bM = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if base.B2i32(ae == 0)|base.B2i32(ae != bM) != 0 {
		ai = ae
		aj = bM
		goto i
	}
	af = l1 + 1
	ag = 8575398
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if E == 0 {
		ai = E
		aj = ah
		goto i
	}
	bN = 1
	if E == ah {
		af = af + bN
		ag = ag + bN
		goto F
	}
	ai = E
	aj = ah
i:
	if ai-aj != 0 {
		goto h
	}
	bO = 11
	if l0 == 0 {
		d = bO
		goto a
	}
	ak = l0
	al = 8488364
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(bP)
	bQ = 1
	if bP != 0 {
		ak = ak + bQ
		al = al + bQ
		goto G
	}
	d = bO
a:
	m.G0 = c + 192
	m.StepsLeft = a
	return d
x:
	g = 0
	goto A
j:
	if f != 1 {
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cn = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if base.B2i32(a5 == 0)|base.B2i32(a5 != cn) != 0 {
		a9 = a5
		ba = cn
		goto l
	}
	a6 = l1 + 1
	a7 = 8575089
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if N == 0 {
		a9 = N
		ba = a8
		goto l
	}
	co = 1
	if N == a8 {
		a6 = a6 + co
		a7 = a7 + co
		goto H
	}
	a9 = N
	ba = a8
l:
	if a9-ba != 0 {
		goto k
	}
	cp = 14
	if l0 == 0 {
		d = cp
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	cq = c - -64
	m.StepsLeft = a - 1
	c4 = Fn6362(m, cq, 120, 8523418, c)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto e
	}
	bb = l0
	bc = cq
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	*(*uint8)(unsafe.Add(b, uint32(bb))) = uint8(cr)
	cs = 1
	if cr != 0 {
		bb = bb + cs
		bc = bc + cs
		goto I
	}
	d = cp
	goto a
D:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cb = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if base.B2i32(aO == 0)|base.B2i32(aO != cb) != 0 {
		aS = aO
		aT = cb
		goto m
	}
	aP = l1 + 1
	aQ = 8577267
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if K == 0 {
		aS = K
		aT = aR
		goto m
	}
	cc = 1
	if K == aR {
		aP = aP + cc
		aQ = aQ + cc
		goto J
	}
	aS = K
	aT = aR
m:
	if aS-aT == 0 {
		goto K
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cg = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(aW == 0)|base.B2i32(aW != cg) != 0 {
		a0 = aW
		a1 = cg
		goto n
	}
	aX = l1 + 1
	aY = 8575169
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if L == 0 {
		a0 = L
		a1 = aZ
		goto n
	}
	ch = 1
	if L == aZ {
		aX = aX + ch
		aY = aY + ch
		goto L
	}
	a0 = L
	a1 = aZ
n:
	if a0-a1 == 0 {
		goto M
	}
	if uint32(g) < 2 {
		a4 = l1
		l = g
		goto o
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c2 != 34 {
		a4 = l1
		l = g
		goto o
	}
	a4 = l1 + 1
	l = g - 2
o:
	if l0 == 0 {
		d = l
		goto a
	}
	t = by
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != t {
		goto O
	}
	c3 = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+l))) = uint8(c3)
	d = l
	goto a
B:
	bJ = 2
	if uint32(ad) < uint32(bJ) {
		bK = bJ
		goto E
	}
	goto C
h:
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bR = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if base.B2i32(am == 0)|base.B2i32(am != bR) != 0 {
		aq = am
		ar = bR
		goto p
	}
	an = l1 + 1
	ao = 8577267
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if F == 0 {
		aq = F
		ar = ap
		goto p
	}
	bS = 1
	if F == ap {
		an = an + bS
		ao = ao + bS
		goto P
	}
	aq = F
	ar = ap
p:
	if aq-ar == 0 {
		goto Q
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bW = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(au == 0)|base.B2i32(au != bW) != 0 {
		ay = au
		az = bW
		goto q
	}
	av = l1 + 1
	aw = 8575169
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if G == 0 {
		ay = G
		az = ax
		goto q
	}
	bX = 1
	if G == ax {
		av = av + bX
		aw = aw + bX
		goto R
	}
	ay = G
	az = ax
q:
	if ay-az == 0 {
		goto S
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	b1 = int32(*(*uint8)(unsafe.Add(b, _consts[30])))
	if base.B2i32(aC == 0)|base.B2i32(aC != b1) != 0 {
		aG = aC
		aH = b1
		goto r
	}
	aD = l1 + 1
	aE = 8574266
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if H == 0 {
		aG = H
		aH = aF
		goto r
	}
	b2 = 1
	if H == aF {
		aD = aD + b2
		aE = aE + b2
		goto T
	}
	aG = H
	aH = aF
r:
	if aG-aH == 0 {
		goto U
	}
	if uint32(g) < 2 {
		goto V
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if b6 != 34 {
		goto W
	}
	aK = g - 2
	I = l1 + 1
X:
	if aK == 0 {
		goto Y
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	J = aK
	aL = I
	b7 = cZ
Z:
	if b7&255 != 39 {
		n = J
		o = aL
		goto j
	}
	if l0 != 0 {
		goto aa
	}
ab:
	d = J + 6
	goto a
Q:
	bT = 9
	if l0 == 0 {
		d = bT
		goto a
	}
	as = l0
	at = 8575684
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bU)
	bV = 1
	if bU != 0 {
		as = as + bV
		at = at + bV
		goto ac
	}
	d = bT
	goto a
S:
	bY = 9
	if l0 == 0 {
		d = bY
		goto a
	}
	aA = l0
	aB = 8577694
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	*(*uint8)(unsafe.Add(b, uint32(aA))) = uint8(bZ)
	b0 = 1
	if bZ != 0 {
		aA = aA + b0
		aB = aB + b0
		goto ad
	}
	d = bY
	goto a
U:
	b3 = 17
	if l0 == 0 {
		d = b3
		goto a
	}
	aI = l0
	aJ = 8465803
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	*(*uint8)(unsafe.Add(b, uint32(aI))) = uint8(b4)
	b5 = 1
	if b4 != 0 {
		aI = aI + b5
		aJ = aJ + b5
		goto ae
	}
	d = b3
	goto a
V:
	aK = g
	I = l1
	goto X
W:
	J = g
	aL = l1
	b7 = b6
	goto Z
Y:
	n = 0
	o = I
	goto j
aa:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aL + 1
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = J - 2
	b8 = c - -64
	m.StepsLeft = a - 1
	c0 = Fn6362(m, b8, 120, 8574780, c+48)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto e
	}
	aM = l0
	aN = b8
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(b9)
	ca = 1
	if b9 != 0 {
		aM = aM + ca
		aN = aN + ca
		goto af
	}
	goto ab
e:
	m.StepsLeft = a
	return 0
K:
	cd = 3
	if l0 == 0 {
		d = cd
		goto a
	}
	aU = l0
	aV = 8575690
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(ce)
	cf = 1
	if ce != 0 {
		aU = aU + cf
		aV = aV + cf
		goto ag
	}
	d = cd
	goto a
M:
	ci = 9
	if l0 == 0 {
		d = ci
		goto a
	}
	a2 = l0
	a3 = 8577694
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	*(*uint8)(unsafe.Add(b, uint32(a2))) = uint8(cj)
	ck = 1
	if cj != 0 {
		a2 = a2 + ck
		a3 = a3 + ck
		goto ah
	}
	d = ci
	goto a
O:
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(a4+t))))
	if cl == 39 {
		goto ai
	}
	cm = cl
aj:
	*(*uint8)(unsafe.Add(b, uint32(l0+t))) = uint8(cm)
	t = t + 1
	goto N
ai:
	cm = 34
	goto aj
k:
	p = 0
	if base.B2i32(e&3 == p)|base.B2i32(f == p) == p {
		goto ak
	}
	h = e
	i = f
	u = base.B2i32(f != p)
f:
	if u == 0 {
		goto s
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(10 == da)|base.B2i32(uint32(i) < 4) == 0 {
		goto al
	}
	cB = h
	bj = i
am:
	if bj == 0 {
		goto s
	}
	q = cB
	r = bj
b:
	V = q
	cC = r
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if 10 == dc {
		goto ao
	}
	cD = 1
	cE = cC - cD
	if cE != 0 {
		V = V + cD
		cC = cE
		goto an
	}
s:
	bk = 0
ap:
	if bk != 0 {
		goto aq
	}
	v = f
ar:
	if v == 0 {
		Y = n
		bs = o
		bt = e
		Z = p
		goto t
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cF = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	if base.B2i32(bl == 0)|base.B2i32(bl != cF) != 0 {
		bp = bl
		bq = cF
		goto u
	}
	bm = l1 + 1
	bn = 8575256
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if W == 0 {
		bp = W
		bq = bo
		goto u
	}
	cG = 1
	if W == bo {
		bm = bm + cG
		bn = bn + cG
		goto as
	}
	bp = W
	bq = bo
u:
	if bp-bq == 0 {
		goto at
	}
	if k == 39 {
		w = n
		x = o
		goto g
	}
	if k != 34 {
		y = n
		z = v
		X = o
		A = e
		goto v
	}
	w = n
	x = o
g:
	cH = 1
	cI = e + cH
	cJ = v - cH
	if cJ == 0 {
		Y = w
		bs = x
		bt = cI
		Z = p
		goto t
	}
	y = w
	z = cJ
	X = x
	A = cI
v:
	cK = 1
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(z+A-cK))))
	if base.B2i32(cL != 39)&base.B2i32(cL != 34) != 0 {
		goto au
	}
	br = z - cK
av:
	if 34 <= uint32(br) {
		goto aw
	}
	Y = y
	bs = X
	bt = A
	Z = br
t:
	if l0 != 0 {
		goto ax
	}
ay:
	d = Y + Z + 3
	goto a
aw:
	if l0 != 0 {
		goto az
	}
w:
	d = y + 36
	goto a
ak:
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if c6 == 10 {
		goto aA
	}
	ct = 1
	O = f - ct
	bd = 0
	P = e + ct
	if base.B2i32(P&3 == bd)|base.B2i32(O == bd) != 0 {
		h = P
		i = O
		u = base.B2i32(O != bd)
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if c7 == 10 {
		q = P
		r = O
		goto b
	}
	cu = 2
	Q = f - cu
	be = 0
	R = e + cu
	if base.B2i32(R&3 == be)|base.B2i32(Q == be) != 0 {
		h = R
		i = Q
		u = base.B2i32(Q != be)
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if c8 == 10 {
		q = R
		r = Q
		goto b
	}
	bf = 3
	S = f - bf
	bg = 0
	T = e + bf
	if base.B2i32(T&bf == bg)|base.B2i32(S == bg) != 0 {
		h = T
		i = S
		u = base.B2i32(S != bg)
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if c9 == 10 {
		q = T
		r = S
		goto b
	}
	cv = 4
	cw = f - cv
	h = e + cv
	i = cw
	u = base.B2i32(cw != 0)
	goto f
aA:
	q = e
	r = f
	goto b
al:
	U = h
	bh = i
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = *(*int32)(unsafe.Add(b, uint32(U)))
	cx = db ^ 168430090
	cy = -2139062144
	if (16843008-cx|cx)&cy != cy {
		q = U
		r = bh
		goto b
	}
	cz = 4
	cA = U + cz
	bi = bh - cz
	if 3 < uint32(bi) {
		U = cA
		bh = bi
		goto aB
	}
	cB = cA
	bj = bi
	goto am
ao:
	bk = V
	goto ap
aq:
	v = bk - e
	goto ar
at:
	if k == 34 {
		goto aC
	}
	if k != 39 {
		y = n
		z = v
		X = o
		A = e
		goto v
	}
	w = 20
	x = 8471535
	goto g
aC:
	w = 20
	x = 8471556
	goto g
au:
	br = z
	goto av
ax:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = bt
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bs
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = Y
	cM = c - -64
	m.StepsLeft = a - 1
	dd = Fn6362(m, cM, 120, 8574768, c+16)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto e
	}
	bu = l0
	bv = cM
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	*(*uint8)(unsafe.Add(b, uint32(bu))) = uint8(cN)
	cO = 1
	if cN != 0 {
		bu = bu + cO
		bv = bv + cO
		goto aD
	}
	goto ay
az:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 30
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = y
	cP = c - -64
	m.StepsLeft = a - 1
	df = Fn6362(m, cP, 120, 8576313, c+32)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto e
	}
	bw = l0
	bx = cP
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	*(*uint8)(unsafe.Add(b, uint32(bw))) = uint8(cQ)
	cR = 1
	if cQ != 0 {
		bw = bw + cR
		bx = bx + cR
		goto aE
	}
	goto w
	goto w
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a0, dY, f, a1, a2, b1, b2, b3, a3, b4, b5, l, dZ, Y, d0, Z int32
	var d1, aa, d2, a4, y, b6, b7, b8, b9, a5, ca, cb, cc, a6, cd, ce int32
	var d3, O, z, d4, d5, c, g, ab, d6, cf, ac, a7, ad, d7, cg, ae int32
	var a8, af, d8, a9, ag, ba, ah, d9, ch, ci, o, p, P, ea, ai, bb int32
	var eb, cj, ck, cl, cm, bc, cn, bd, A, B, aj, co, ec, cp, cq, Q int32
	var ed, d, ak, ee, cr, al, be, am, ef, cs, an, bf, ao, eg, bg, ap int32
	var bh, aq, eh, ct, cu, q, r, R, ei, ar, bi, ej, cv, cw, cx, cy int32
	var bj, cz, bk, C, D, as, cA, ek, cB, cC, n, at, el, cD, au, bl int32
	var av, em, cE, aw, bm, ax, en, bn, ay, bo, az, eo, cF, cG, s, t int32
	var S, ep, aA, bp, eq, cH, cI, cJ, cK, bq, cL, br, E, F, aB, cM int32
	var er, cN, cO, aC, cP, es, et, eu, ev, cQ, cR, ew, cS, bs, bt, cT int32
	var cU, cV, bu, cW, cX, ex, cY, ey, ez, eA, bv, bw, cZ, bx, by, i int32
	var c0, c1, h, e, aD, eB, aE, bz, aF, eC, aG, bA, aH, eD, c2, aI int32
	var bB, aJ, eE, c3, u, v, T, eF, aK, bC, eG, c4, c5, c6, c7, bD int32
	var c8, bE, G, H, aL, c9, eH, da, db, I, U, eI, aM, bF, aN, eJ int32
	var aO, bG, aP, eK, dc, aQ, bH, aR, eL, dd, w, x, V, eM, aS, bI int32
	var eN, de, df, dg, dh, bJ, di, bK, J, K, aT, dj, eO, dk, dl, L int32
	var dm, bL, bM, dn, do, dp, bN, dq, dr, eP, ds, eQ, aU, bO, bP, bQ int32
	var dt, du, dv, bR, dw, dx, dy, eR, dz, eS, dA, eT, dB, dC, bS, dD int32
	var eU, dE, bT, dF, aV, eV, eW, dG, eX, eY, bU, eZ, e0, bV, W, dH int32
	var k, e1, e2, e3, dI, e4, e5, dJ, e6, aW, e7, aX, e8, dK, aY, e9 int32
	var bW, N, dL, dM, dN, dO, bX, dP, dQ, dR, bY, dS, dT, fa, X, bZ int32
	var aZ, fb, b0, fc, fd, dU, fe, dV, ff, fg, j, dW, dX int32
	var fh int64
	_, _ = e2, e4
	a0 = 0
	dY = m.G0
	f = dY - 32
	m.G0 = f
	a1 = l1
	a2 = 8558602
	b1 = 5
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if b2 == b3 {
		goto y
	}
	b5 = b2 - b3
z:
	if b5 != 0 {
		j = a0
		goto b
	}
	l = l1 + 5
	if l&3 == 0 {
		y = l
		goto h
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if dZ == 0 {
		goto A
	}
	Y = l1 + 6
	if Y&3 == 0 {
		y = Y
		goto h
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if d0 == 0 {
		O = Y
		goto i
	}
	Z = l1 + 7
	if Z&3 == 0 {
		y = Z
		goto h
	}
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if d1 == 0 {
		O = Z
		goto i
	}
	aa = l1 + 8
	if aa&3 == 0 {
		y = aa
		goto h
	}
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if d2 == 0 {
		O = aa
		goto i
	}
	a4 = l1 + 9
	if a4&3 != 0 {
		O = a4
		goto i
	}
	y = a4
h:
	b6 = y - 5
	b7 = y - 4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = 4
	b9 = b6 + b8
	a5 = b7 + b8
	ca = *(*int32)(unsafe.Add(b, uint32(a5)))
	cb = -2139062144
	if (16843008-ca|ca)&cb == cb {
		b6 = b9
		b7 = a5
		goto B
	}
	cc = b9
	a6 = a5
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = 1
	ce = cc + cd
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if d3 != 0 {
		cc = ce
		a6 = a6 + cd
		goto C
	}
	O = ce
i:
	z = O - l
D:
	if uint32(z) < 2 {
		c = l
		g = z
		goto q
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if d4 != 47 {
		c = l
		g = z
		goto q
	}
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	if d5 != 47 {
		c = l
		g = z
		goto q
	}
	c = l1 + 7
	g = z - 2
q:
	ab = 0
	if base.B2i32(c&3 == ab)|base.B2i32(g == ab) == ab {
		goto E
	}
	o = c
	p = g
	P = base.B2i32(g != ab)
j:
	if P == 0 {
		goto s
	}
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(44 == ea)|base.B2i32(uint32(p) < 4) == 0 {
		goto F
	}
	cn = o
	bd = p
G:
	if bd == 0 {
		goto s
	}
	A = cn
	B = bd
c:
	aj = A
	co = B
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if 44 == ec {
		goto I
	}
	cp = 1
	cq = co - cp
	if cq != 0 {
		aj = aj + cp
		co = cq
		goto H
	}
s:
	Q = 0
J:
	if Q == 0 {
		goto K
	}
	if c != Q {
		goto L
	}
	m.StepsLeft = a - 1
	ez = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = ez
	dB = g
M:
	dC = dB
	bS = 0
N:
	dD = f + 8
	m.StepsLeft = a - 1
	Fn712(m, dD, 8561265, 6, bS)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dE = 1
	bT = dC - dE
	dF = Q + dE
	if bS != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	bU = Fn4882(m, dF, bT)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e0 = Fn829(m, bU, bU, bT)
	b = m.M
	a = m.StepsLeft
	bV = bU
	W = 0
	dH = e0
P:
	m.StepsLeft = a - 1
	k = Fn914(m, 0, -1)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if k != 0 {
		goto Q
	}
R:
	if W != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn4827(m, bV)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	j = k
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return j
y:
	a3 = 1
	b4 = b1 - a3
	if b4 != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		b1 = b4
		goto x
	}
	b5 = a0
	goto z
A:
	z = 0
	goto D
E:
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if d6 == 44 {
		goto T
	}
	cf = 1
	ac = g - cf
	a7 = 0
	ad = c + cf
	if base.B2i32(ad&3 == a7)|base.B2i32(ac == a7) != 0 {
		o = ad
		p = ac
		P = base.B2i32(ac != a7)
		goto j
	}
	d7 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if d7 == 44 {
		A = ad
		B = ac
		goto c
	}
	cg = 2
	ae = g - cg
	a8 = 0
	af = c + cg
	if base.B2i32(af&3 == a8)|base.B2i32(ae == a8) != 0 {
		o = af
		p = ae
		P = base.B2i32(ae != a8)
		goto j
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if d8 == 44 {
		A = af
		B = ae
		goto c
	}
	a9 = 3
	ag = g - a9
	ba = 0
	ah = c + a9
	if base.B2i32(ah&a9 == ba)|base.B2i32(ag == ba) != 0 {
		o = ah
		p = ag
		P = base.B2i32(ag != ba)
		goto j
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if d9 == 44 {
		A = ah
		B = ag
		goto c
	}
	ch = 4
	ci = g - ch
	o = c + ch
	p = ci
	P = base.B2i32(ci != 0)
	goto j
T:
	A = c
	B = g
	goto c
F:
	ai = o
	bb = p
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eb = *(*int32)(unsafe.Add(b, uint32(ai)))
	cj = eb ^ 741092396
	ck = -2139062144
	if (16843008-cj|cj)&ck != ck {
		A = ai
		B = bb
		goto c
	}
	cl = 4
	cm = ai + cl
	bc = bb - cl
	if 3 < uint32(bc) {
		ai = cm
		bb = bc
		goto U
	}
	cn = cm
	bd = bc
	goto G
I:
	Q = aj
	goto J
K:
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 61, 8536672, 0)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed == 0 {
		j = a0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
r:
	cZ = g - d
	bx = bv
	by = n
	i = bw
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c0 = 0
	if base.B2i32(by == c0)|base.B2i32(by != i) == c0 {
		goto W
	}
	if bx == 0 {
		dB = cZ
		goto M
	}
	m.StepsLeft = a - 1
	Fn4547(m, f+8)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	dA = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 61, 8536697, dA)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	j = dA
	goto b
L:
	d = Q - c
	ak = 0
	if base.B2i32(c&3 == ak)|base.B2i32(d == ak) == ak {
		goto X
	}
	q = c
	r = d
	R = base.B2i32(d != ak)
k:
	if R == 0 {
		goto t
	}
	ei = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(59 == ei)|base.B2i32(uint32(r) < 4) == 0 {
		goto Y
	}
	cz = q
	bk = r
Z:
	if bk == 0 {
		goto t
	}
	C = cz
	D = bk
d:
	as = C
	cA = D
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ek = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if 59 == ek {
		goto ab
	}
	cB = 1
	cC = cA - cB
	if cC != 0 {
		as = as + cB
		cA = cC
		goto aa
	}
t:
	n = 0
ac:
	at = 0
	if base.B2i32(c&3 == at)|base.B2i32(d == at) == at {
		goto ad
	}
	s = c
	t = d
	S = base.B2i32(d != at)
l:
	if S == 0 {
		goto u
	}
	ep = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if base.B2i32(47 == ep)|base.B2i32(uint32(t) < 4) == 0 {
		goto ae
	}
	cL = s
	br = t
af:
	if br == 0 {
		goto u
	}
	E = cL
	F = br
e:
	aB = E
	cM = F
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if 47 == er {
		goto ah
	}
	cN = 1
	cO = cM - cN
	if cO != 0 {
		aB = aB + cN
		cM = cO
		goto ag
	}
u:
	aC = 0
ai:
	if n|aC == 0 {
		goto aj
	}
	m.StepsLeft = a - 1
	et = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = et
	if n == 0 {
		goto ak
	}
	cQ = 0
	if base.B2i32(aC == cQ)|base.B2i32(uint32(n) <= uint32(aC)) == cQ {
		goto al
	}
	if base.B2i32(d != 7)|base.B2i32(n != c) == 0 {
		goto am
	}
an:
	m.StepsLeft = a - 1
	Fn4547(m, f+8)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cY = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 61, 8483910, cY)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	j = cY
	goto b
X:
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ee == 59 {
		goto ao
	}
	cr = 1
	al = d - cr
	be = 0
	am = c + cr
	if base.B2i32(am&3 == be)|base.B2i32(al == be) != 0 {
		q = am
		r = al
		R = base.B2i32(al != be)
		goto k
	}
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if ef == 59 {
		C = am
		D = al
		goto d
	}
	cs = 2
	an = d - cs
	bf = 0
	ao = c + cs
	if base.B2i32(ao&3 == bf)|base.B2i32(an == bf) != 0 {
		q = ao
		r = an
		R = base.B2i32(an != bf)
		goto k
	}
	eg = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if eg == 59 {
		C = ao
		D = an
		goto d
	}
	bg = 3
	ap = d - bg
	bh = 0
	aq = c + bg
	if base.B2i32(aq&bg == bh)|base.B2i32(ap == bh) != 0 {
		q = aq
		r = ap
		R = base.B2i32(ap != bh)
		goto k
	}
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if eh == 59 {
		C = aq
		D = ap
		goto d
	}
	ct = 4
	cu = d - ct
	q = c + ct
	r = cu
	R = base.B2i32(cu != 0)
	goto k
ao:
	C = c
	D = d
	goto d
Y:
	ar = q
	bi = r
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ej = *(*int32)(unsafe.Add(b, uint32(ar)))
	cv = ej ^ 993737531
	cw = -2139062144
	if (16843008-cv|cv)&cw != cw {
		C = ar
		D = bi
		goto d
	}
	cx = 4
	cy = ar + cx
	bj = bi - cx
	if 3 < uint32(bj) {
		ar = cy
		bi = bj
		goto ap
	}
	cz = cy
	bk = bj
	goto Z
ab:
	n = as
	goto ac
ad:
	el = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if el == 47 {
		goto aq
	}
	cD = 1
	au = d - cD
	bl = 0
	av = c + cD
	if base.B2i32(av&3 == bl)|base.B2i32(au == bl) != 0 {
		s = av
		t = au
		S = base.B2i32(au != bl)
		goto l
	}
	em = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if em == 47 {
		E = av
		F = au
		goto e
	}
	cE = 2
	aw = d - cE
	bm = 0
	ax = c + cE
	if base.B2i32(ax&3 == bm)|base.B2i32(aw == bm) != 0 {
		s = ax
		t = aw
		S = base.B2i32(aw != bm)
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if en == 47 {
		E = ax
		F = aw
		goto e
	}
	bn = 3
	ay = d - bn
	bo = 0
	az = c + bn
	if base.B2i32(az&bn == bo)|base.B2i32(ay == bo) != 0 {
		s = az
		t = ay
		S = base.B2i32(ay != bo)
		goto l
	}
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if eo == 47 {
		E = az
		F = ay
		goto e
	}
	cF = 4
	cG = d - cF
	s = c + cF
	t = cG
	S = base.B2i32(cG != 0)
	goto l
aq:
	E = c
	F = d
	goto e
ae:
	aA = s
	bp = t
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eq = *(*int32)(unsafe.Add(b, uint32(aA)))
	cH = eq ^ 791621423
	cI = -2139062144
	if (16843008-cH|cH)&cI != cI {
		E = aA
		F = bp
		goto e
	}
	cJ = 4
	cK = aA + cJ
	bq = bp - cJ
	if 3 < uint32(bq) {
		aA = cK
		bp = bq
		goto ar
	}
	cL = cK
	br = bq
	goto af
ah:
	aC = aB
	goto ai
aj:
	cP = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 61, 8483910, cP)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	j = cP
	goto b
ak:
	m.StepsLeft = a - 1
	Fn716(m, f+8, 8482808, 9, c, d)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bv = 0
	bw = c
	goto r
al:
	cR = n - c
	m.StepsLeft = a - 1
	Fn716(m, f+8, 8482808, 9, c, cR)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bv = d - cR
	bw = n
	goto r
am:
	cS = 7
	bs = c
	bt = 8561264
	cT = cS
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if cU == cV {
		goto at
	}
	cX = cU - cV
au:
	if cX == 0 {
		bv = cS
		bw = c
		goto r
	}
	goto an
at:
	bu = 1
	cW = cT - bu
	if cW != 0 {
		bs = bs + bu
		bt = bt + bu
		cT = cW
		goto as
	}
	cX = 0
	goto au
W:
	c1 = 1
	h = i + c1
	e = bx - c1
	aD = 0
	if base.B2i32(h&3 == aD)|base.B2i32(e == aD) == aD {
		goto av
	}
	u = h
	v = e
	T = base.B2i32(e != aD)
m:
	if T == 0 {
		goto v
	}
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if base.B2i32(61 == eF)|base.B2i32(uint32(v) < 4) == 0 {
		goto aw
	}
	c8 = u
	bE = v
ax:
	if bE == 0 {
		goto v
	}
	G = c8
	H = bE
f:
	aL = G
	c9 = H
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if 61 == eH {
		goto az
	}
	da = 1
	db = c9 - da
	if db != 0 {
		aL = aL + da
		c9 = db
		goto ay
	}
v:
	I = 0
aA:
	U = 0
	if base.B2i32(h&3 == U)|base.B2i32(e == U) == U {
		goto aB
	}
	w = h
	x = e
	V = base.B2i32(e != U)
n:
	if V == 0 {
		goto w
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if base.B2i32(59 == eM)|base.B2i32(uint32(x) < 4) == 0 {
		goto aC
	}
	di = w
	bK = x
aD:
	if bK == 0 {
		goto w
	}
	J = di
	K = bK
g:
	aT = J
	dj = K
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eO = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if 59 == eO {
		goto aF
	}
	dk = 1
	dl = dj - dk
	if dl != 0 {
		aT = aT + dk
		dj = dl
		goto aE
	}
w:
	L = 0
aG:
	if base.B2i32(L == 0)|base.B2i32(uint32(I) <= uint32(L)) != 0 {
		goto aH
	}
	dm = U
aI:
	if dm == 0 {
		goto aJ
	}
	aU = I - h
	if L != 0 {
		goto aK
	}
	bO = e - aU
aL:
	if aU == 9 {
		goto aM
	}
aN:
	dy = 1
	m.StepsLeft = a - 1
	Fn716(m, f+8, h, aU, I+dy, bO-dy)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
aO:
	dz = aU + bO
	bx = e - dz
	by = L
	i = h + dz
	goto V
av:
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if eB == 61 {
		goto aP
	}
	aE = e - 1
	bz = 0
	aF = i + 2
	if base.B2i32(aF&3 == bz)|base.B2i32(aE == bz) != 0 {
		u = aF
		v = aE
		T = base.B2i32(aE != bz)
		goto m
	}
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if eC == 61 {
		G = aF
		H = aE
		goto f
	}
	aG = e - 2
	bA = 0
	dW = 3
	aH = i + dW
	if base.B2i32(aH&dW == bA)|base.B2i32(aG == bA) != 0 {
		u = aH
		v = aG
		T = base.B2i32(aG != bA)
		goto m
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if eD == 61 {
		G = aH
		H = aG
		goto f
	}
	c2 = 3
	aI = e - c2
	bB = 0
	aJ = i + 4
	if base.B2i32(aJ&c2 == bB)|base.B2i32(aI == bB) != 0 {
		u = aJ
		v = aI
		T = base.B2i32(aI != bB)
		goto m
	}
	eE = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eE == 61 {
		G = aJ
		H = aI
		goto f
	}
	c3 = e - 4
	u = i + 5
	v = c3
	T = base.B2i32(c3 != 0)
	goto m
aP:
	G = h
	H = e
	goto f
aw:
	aK = u
	bC = v
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = *(*int32)(unsafe.Add(b, uint32(aK)))
	c4 = eG ^ 1027423549
	c5 = -2139062144
	if (16843008-c4|c4)&c5 != c5 {
		G = aK
		H = bC
		goto f
	}
	c6 = 4
	c7 = aK + c6
	bD = bC - c6
	if 3 < uint32(bD) {
		aK = c7
		bC = bD
		goto aQ
	}
	c8 = c7
	bE = bD
	goto ax
az:
	I = aL
	goto aA
aB:
	eI = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if eI == 59 {
		goto aR
	}
	aM = e - 1
	bF = 0
	aN = i + 2
	if base.B2i32(aN&3 == bF)|base.B2i32(aM == bF) != 0 {
		w = aN
		x = aM
		V = base.B2i32(aM != bF)
		goto n
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if eJ == 59 {
		J = aN
		K = aM
		goto g
	}
	aO = e - 2
	bG = 0
	dX = 3
	aP = i + dX
	if base.B2i32(aP&dX == bG)|base.B2i32(aO == bG) != 0 {
		w = aP
		x = aO
		V = base.B2i32(aO != bG)
		goto n
	}
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if eK == 59 {
		J = aP
		K = aO
		goto g
	}
	dc = 3
	aQ = e - dc
	bH = 0
	aR = i + 4
	if base.B2i32(aR&dc == bH)|base.B2i32(aQ == bH) != 0 {
		w = aR
		x = aQ
		V = base.B2i32(aQ != bH)
		goto n
	}
	eL = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if eL == 59 {
		J = aR
		K = aQ
		goto g
	}
	dd = e - 4
	w = i + 5
	x = dd
	V = base.B2i32(dd != 0)
	goto n
aR:
	J = h
	K = e
	goto g
aC:
	aS = w
	bI = x
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eN = *(*int32)(unsafe.Add(b, uint32(aS)))
	de = eN ^ 993737531
	df = -2139062144
	if (16843008-de|de)&df != df {
		J = aS
		K = bI
		goto g
	}
	dg = 4
	dh = aS + dg
	bJ = bI - dg
	if 3 < uint32(bJ) {
		aS = dh
		bI = bJ
		goto aS
	}
	di = dh
	bK = bJ
	goto aD
aF:
	L = aT
	goto aG
aH:
	dm = I
	goto aI
aJ:
	if e != 6 {
		goto aT
	}
	bL = h
	bM = 8561265
	dn = 6
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	if do == dp {
		goto aV
	}
	dr = do - dp
aW:
	if dr == 0 {
		dC = cZ
		bS = 1
		goto N
	}
aT:
	m.StepsLeft = a - 1
	Fn4547(m, f+8)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 64, 8439215, ds)
	b = m.M
	a = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	j = ds
	goto b
aV:
	bN = 1
	dq = dn - bN
	if dq != 0 {
		bL = bL + bN
		bM = bM + bN
		dn = dq
		goto aU
	}
	dr = 0
	goto aW
aK:
	bO = L - I
	goto aL
aM:
	bP = h
	bQ = 8482808
	dt = 9
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if du == dv {
		goto aY
	}
	dx = du - dv
aZ:
	if dx == 0 {
		goto aO
	}
	goto aN
aY:
	bR = 1
	dw = dt - bR
	if dw != 0 {
		bP = bP + bR
		bQ = bQ + bR
		dt = dw
		goto aX
	}
	dx = 0
	goto aZ
O:
	m.StepsLeft = a - 1
	aV = Fn893(m, dF, bT, 1)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if aV != 0 {
		eY = *(*int32)(unsafe.Add(b, uint32(aV)+12))
		bV = aV + 16
		W = aV
		dH = eY
		goto P
	}
	m.StepsLeft = a - 1
	Fn4547(m, dD)
	b = m.M
	a = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	dG = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l5, l3, 70, 8492842, dG)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	j = dG
	goto b
Q:
	m.StepsLeft = a - 1
	e2 = Fn905(m, k, bV, dH)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	dI = 0
	m.StepsLeft = a - 1
	e4 = Fn909(m, k, dI, dI, f+28)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	dJ = k + 66
	if l2&3 == 0 {
		N = l2
		goto o
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if e6 == 0 {
		goto a0
	}
	aW = l2 + 1
	if aW&3 == 0 {
		N = aW
		goto o
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if e7 == 0 {
		X = aW
		goto p
	}
	aX = l2 + 2
	if aX&3 == 0 {
		N = aX
		goto o
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if e8 == 0 {
		X = aX
		goto p
	}
	dK = 3
	aY = l2 + dK
	if aY&dK == 0 {
		N = aY
		goto o
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if e9 == 0 {
		X = aY
		goto p
	}
	bW = l2 + 4
	if bW&3 != 0 {
		X = bW
		goto p
	}
	N = bW
o:
	dL = N - 5
	dM = N - 4
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dN = 4
	dO = dL + dN
	bX = dM + dN
	dP = *(*int32)(unsafe.Add(b, uint32(bX)))
	dQ = -2139062144
	if (16843008-dP|dP)&dQ == dQ {
		dL = dO
		dM = bX
		goto a1
	}
	dR = dO
	bY = bX
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dS = 1
	dT = dR + dS
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	if fa != 0 {
		dR = dT
		bY = bY + dS
		goto a2
	}
	X = dT
p:
	bZ = X - l2
a3:
	if 15 <= uint32(bZ) {
		goto a4
	}
	aZ = bZ
a5:
	if aZ != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(b, uint32(k))) = 8662312
	fb = 0
	*(*uint8)(unsafe.Add(b, uint32(dJ+aZ))) = uint8(fb)
	b0 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if fc == 114 {
		goto a8
	}
	dU = 0
a9:
	*(*int32)(unsafe.Add(b, uint32(b0)+8)) = dU
	fh = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(b0)+16)) = fh
	fe = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(b0)+24)) = fe
	goto R
a0:
	bZ = 0
	goto a3
a4:
	aZ = 15
	goto a5
a6:
	base.MemoryCopy(m, dJ, l2, aZ)
	goto a7
a8:
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	dU = base.B2i32(fd != 43)
	goto a9
S:
	dV = *(*int32)(unsafe.Add(b, uint32(W)+4))
	if dV&64 != 0 {
		j = k
		goto b
	}
	if dV&128 != 0 {
		goto ba
	}
	m.StepsLeft = a - 1
	Fn4827(m, W)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	j = k
	goto b
ba:
	m.StepsLeft = a - 1
	Fn6405(m, W)
	b = m.M
	a = m.StepsLeft
	j = k
	goto b
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, b, W, d, X, i, Y, Z, j, aa, f, k, ab, ac int32
	var l, ad, ae, n, af, ag, o, ah, p, ai, q, aj, ak, r, al, s int32
	var am, an, g, ao, t, u, ap, v, w, aq, x, ar, as, y, at, z int32
	var e, A, au, av, aw, ax, ay, az, aA, B, C, D, E, aB, F, G int64
	var aC, H, I, aD, J, K, aE, L, N, aF, O, P, aG, aH, aI, aJ int64
	var aK, aL, h, Q, aM, aN, R, S int64
	if l2&1 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if T == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if U != 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	if A != -9999999 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if au != -9999999 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if av != -9999999 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aw != -9999999 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if ax != -9999999 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if ay == -9999999 {
		goto i
	}
b:
	az = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if az == -9999999 {
		goto j
	}
k:
	if A == -9999999 {
		goto d
	}
l:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aB == -9999999 {
		goto m
	}
n:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aC == -9999999 {
		goto o
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aD == -9999999 {
		goto q
	}
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if aE == -9999999 {
		goto s
	}
t:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aF == -9999999 {
		goto u
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if V != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == 0 {
		goto w
	}
	if l2&2 != 0 {
		g = b
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	d = Fn926(m, W)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aL
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aM
	if h == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	i = Fn4873(m, base.I32_wrap_i64(h)<<3)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	j = Fn4873(m, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = f << 3
	if k != 0 {
		goto y
	}
z:
	if f != 0 {
		goto A
	}
B:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	R = aN
C:
	m.StepsLeft = c - 1
	l = Fn4873(m, base.I32_wrap_i64(R)*20)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = ae * 20
	if n != 0 {
		goto D
	}
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	o = Fn4873(m, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p != 0 {
		goto F
	}
G:
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if S == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	q = Fn4873(m, base.I32_wrap_i64(S)<<4)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = q
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = ak << 4
	if r == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryCopy(m, q, al, r)
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto H
	}
I:
	g = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao == -9999999 {
		goto J
	}
K:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ap == -9999999 {
		goto L
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aq != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if x != 0 {
		goto N
	}
	y = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if at != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = z
h:
	m.StepsLeft = c
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if D != -9999999 {
		goto P
	}
	E = 0
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto l
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aA != -9999999 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if B != -9999999 {
		goto R
	}
	C = 0
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = C
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto k
R:
	C = B
	goto S
P:
	E = D
	goto Q
m:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F != -9999999 {
		goto T
	}
	G = 0
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	goto n
T:
	G = F
	goto U
o:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if H != -9999999 {
		goto V
	}
	I = 0
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	goto p
V:
	I = H
	goto W
q:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if J != -9999999 {
		goto X
	}
	K = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	goto r
X:
	K = J
	goto Y
s:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if L != -9999999 {
		goto Z
	}
	N = 0
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	goto t
Z:
	N = L
	goto aa
u:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if O != -9999999 {
		goto ab
	}
	P = 0
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = P
	goto v
ab:
	P = O
	goto ac
w:
	g = 0
	goto f
a:
	m.StepsLeft = c
	return
x:
	R = Q
	goto C
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, i, ab, k)
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	base.MemoryCopy(m, j, ac, f)
	goto B
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	base.MemoryCopy(m, l, af, n)
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, o, ai, p)
	goto G
H:
	m.StepsLeft = c - 1
	am = Fn4881(m, s)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = am
	goto I
J:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if t != -9999999 {
		goto ad
	}
	u = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u
	goto K
ad:
	u = t
	goto ae
L:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if v != -9999999 {
		goto af
	}
	w = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	goto M
af:
	w = v
	goto ag
N:
	m.StepsLeft = c - 1
	ar = Fn4881(m, x)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = ar
	goto O
}
func Fn1038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ch, g, ci, cj, ck, aB, cl, aC, T, aD, aE, U, V, W, D, aF int32
	var X, Y, c, cm, aG, aH, h, i, cn, co, cp, cq, cr, cs, ct, e int32
	var cu, d, cv, Z, cw, p, aI, cx, cy, cz, aJ, cA, cB, cC, cD, cE int32
	var cF, cG, E, aK, aa, cH, t, cI, cJ, cK, cL, u, cM, cN, cO, cP int32
	var aL, aM, ab, aN, aO, cQ, aP, aQ, aR, v, aS, aT, aU, ac, aV, q int32
	var cR, aW, cS, cT, aX, cU, cV, cW, cX, ad, aY, aZ, ae, cY, F, a0 int32
	var cZ, a1, G, a2, a3, a4, af, c0, H, a5, c1, a6, I, c2, c3, f int32
	var c4, a7, j, k, c5, c6, c7, c8, c9, da, db, l, n, dc, dd, ag int32
	var de, r, a8, df, dg, dh, a9, di, dj, dk, dl, dm, dn, do, J, ba int32
	var ah, dp, w, dq, dr, ds, dt, x, du, dv, dw, dx, bb, bc, dy, y int32
	var bd, be, bf, ai, bg, s, dz, bh, dA, dB, bi, o int32
	var bj, bk, bl, bm, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, bn, bo, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, bp, bq, eo, ep, K, eq, er, es, et, aj int64
	var br, bs, ak, eu, bt, ev, bu, bv, z, bw, L, bx, al, by, bz, bA int64
	var N, A, am, ew, ex, bB, ey, ez, bC, an, bD, ao, bE, ap, eA, bF int64
	var aq, ar, O, eB, bG, eC, eD, bH, bI, eE, eF, eG, eH, eI, eJ, bJ int64
	var bK, P, as, eK, eL, eM, bL, eN, eO, eP, bM, bN, eQ, bO, bP, bQ int64
	var bR, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, bS int64
	var bT, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, at, fv, bU, bV, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, bW, bX, fH, fI, B, bY int64
	var Q, bZ, au, b0, b1, b2, R, C, av, fJ, fK, b3, fL, fM, b4, aw int64
	var b5, ax, b6, ay, fN, b7, az, aA, S, fO, b8, fP, fQ, b9, ca int64
	var fR, fS, cb, cc, cd, fT, fU, ce, cf, cg float64
	_, _ = cH, dp
	ch = m.G0
	g = ch - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if ci != 3 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if cj != 3 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(cl)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(T == 0)|base.B2i32(T != aD) != 0 {
		X = T
		Y = aD
		goto o
	}
	aE = 1
	U = aB + aE
	V = aC + aE
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if D == 0 {
		X = D
		Y = W
		goto o
	}
	aF = 1
	if D == W {
		U = U + aF
		V = V + aF
		goto w
	}
	X = D
	Y = W
o:
	if X-Y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l1
	m.StepsLeft = b - 1
	c = Fn959(m)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	aG = g + 28
	aH = g + 24
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if cn != 3 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+216))
	if co != 3 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+64))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.StepsLeft = b - 1
	ct = Fn6386(m, cq, cs)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(i)))
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	if bk < bj {
		goto b
	}
	if bj != bk {
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if bm < bl {
		goto b
	}
	if bl != bm {
		goto c
	}
	dC = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dD < dC {
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dF = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dE == dF {
		goto x
	}
y:
	dI = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dI != dJ {
		goto q
	}
	dK = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dL = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dK != dL {
		goto q
	}
	dM = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dN = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if dN < dM {
		goto b
	}
q:
	dO = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dP = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dO != dP {
		goto h
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dR = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dQ != dR {
		goto h
	}
	dS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dT = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if dS != dT {
		goto h
	}
	dU = *(*int64)(unsafe.Add(a, uint32(i)+40))
	dV = *(*int64)(unsafe.Add(a, uint32(h)+40))
	if dV < dU {
		goto b
	}
h:
	dW = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dX = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dW != dX {
		goto c
	}
	dY = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dZ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dY != dZ {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	d1 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if d0 != d1 {
		goto c
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	d3 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	if d2 != d3 {
		goto c
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(i)+48))
	d5 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if d5 < d4 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+56))
	d = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d8 = *(*int64)(unsafe.Add(a, uint32(d)))
	d9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = d8 - d9
	ea = *(*int64)(unsafe.Add(a, uint32(d)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ea - eb
	ec = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ed = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ec - ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ef = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ee - ef
	eg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	eh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eg - eh
	ei = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ej = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ei - ej
	ek = *(*int64)(unsafe.Add(a, uint32(d)+48))
	el = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ek - el
	Z = 0
	cw = m.G0
	p = cw - 16
	m.G0 = p
	aI = *(*int32)(unsafe.Add(a, uint32(e)+216))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if aI != cx {
		E = Z
		goto i
	}
	switch aI - 1 {
	case 0, 1:
		goto z
	case 2:
		goto A
	default:
		E = Z
	}
i:
	aK = E
B:
	if aK != 0 {
		goto C
	}
	eo = *(*int64)(unsafe.Add(a, uint32(e)+176))
	ep = *(*int64)(unsafe.Add(a, uint32(d)+176))
	cb = base.F64_abs(base.F64_div(base.F64_convert_i64_s(eo-ep), float64(86400)))
	cc = float64(2.147483647e+09)
	if base.F64_le(cb, cc) != 0 {
		goto D
	}
	cd = cc
E:
	aM = base.I32_trunc_sat_f64_s(cd)
F:
	m.G0 = p + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_s(aM)
	ab = cv - cu
	aN = 3600
	aO = base.I32_div_s(ab, aN)
	cQ = base.I32_div_s(base.I32_extend16_s(ab-aO*aN), int32(60))
	K = base.I64_extend_i32_s(ab)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eq = *(*int64)(unsafe.Add(a, uint32(d)+176))
	er = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if eq < er {
		goto G
	}
	aR = aP
H:
	bu = base.I64_extend16_s(base.I64_extend_i32_u(cQ))
	bv = base.I64_extend_i32_s(aO)
	if aR != 0 {
		goto I
	}
	v = d
J:
	z = 0
	bw = 1000000
	aS = c + 40
	m.StepsLeft = b - 1
	Fn950(m, z, bw, bw, c+48, aS)
	a = m.M
	b = m.StepsLeft
	L = 60
	aT = c + 32
	m.StepsLeft = b - 1
	Fn950(m, z, L, L, aS, aT)
	a = m.M
	b = m.StepsLeft
	aU = c + 24
	m.StepsLeft = b - 1
	Fn950(m, z, L, L, aT, aU)
	a = m.M
	b = m.StepsLeft
	bx = 24
	ac = c + 16
	m.StepsLeft = b - 1
	Fn950(m, z, bx, bx, aU, ac)
	a = m.M
	b = m.StepsLeft
	al = 12
	aV = 8
	q = c + aV
	m.StepsLeft = b - 1
	Fn950(m, z, al, al, q, c)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn950(m, 1, 13, al, v+aV, v)
	a = m.M
	b = m.StepsLeft
	by = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(v)))
	if cR != 0 {
		goto K
	}
	ao = bz
	bE = bA
	ap = by
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= ap {
		goto r
	}
	eA = *(*int64)(unsafe.Add(a, uint32(q)))
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = eA - bF
	aq = ao - bF
	cT = base.B2i32(aq <= 0)
	if aq <= 0 {
		goto M
	}
	ar = aq
N:
	O = bE - base.I64_extend_i32_u(cT)
	if O&3 == 0 {
		goto O
	}
P:
	aX = 9024592
Q:
	eD = int64(*(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar)<<2+aX))))
	bH = ap + eD
	*(*int64)(unsafe.Add(a, uint32(ac))) = bH
	ao = ar
	bE = O
	ap = bH
	goto L
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	f = Fn959(m)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 0
	a7 = g + 4
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if c5 != 3 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+216))
	if c6 != 3 {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.StepsLeft = b - 1
	db = Fn6386(m, c8, da)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto j
	}
	bO = *(*int64)(unsafe.Add(a, uint32(k)))
	bP = *(*int64)(unsafe.Add(a, uint32(j)))
	if bP < bO {
		goto d
	}
	if bO != bP {
		goto e
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if bR < bQ {
		goto d
	}
	if bQ != bR {
		goto e
	}
	eR = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eS = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eS < eR {
		goto d
	}
	eT = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eU = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eT == eU {
		goto R
	}
S:
	eX = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eX != eY {
		goto s
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	e0 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if eZ != e0 {
		goto s
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	e2 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if e2 < e1 {
		goto d
	}
s:
	e3 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	e4 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if e3 != e4 {
		goto k
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	e6 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if e5 != e6 {
		goto k
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	e8 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if e7 != e8 {
		goto k
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	fa = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if fa < e9 {
		goto d
	}
k:
	fb = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if fb != fc {
		goto e
	}
	fd = *(*int64)(unsafe.Add(a, uint32(k)+24))
	fe = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if fd != fe {
		goto e
	}
	ff = *(*int64)(unsafe.Add(a, uint32(k)+32))
	fg = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if ff != fg {
		goto e
	}
	fh = *(*int64)(unsafe.Add(a, uint32(k)+40))
	fi = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if fh != fi {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(k)+48))
	fk = *(*int64)(unsafe.Add(a, uint32(j)+48))
	if fk < fj {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	fn = *(*int64)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fo = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fn - fo
	fp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fp - fq
	fr = *(*int64)(unsafe.Add(a, uint32(l)+16))
	fs = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fr - fs
	ft = *(*int64)(unsafe.Add(a, uint32(l)+24))
	fu = *(*int64)(unsafe.Add(a, uint32(n)+24))
	at = ft - fu
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = at
	dc = *(*int32)(unsafe.Add(a, uint32(n)+216))
	if dc != 3 {
		goto T
	}
	bV = at
U:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if dd != 3 {
		goto V
	}
W:
	fx = *(*int64)(unsafe.Add(a, uint32(l)+32))
	fy = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = fx - fy
	fz = int64(*(*int32)(unsafe.Add(a, uint32(n)+56)))
	fA = *(*int64)(unsafe.Add(a, uint32(l)+40))
	fB = *(*int64)(unsafe.Add(a, uint32(n)+40))
	fC = int64(*(*int32)(unsafe.Add(a, uint32(l)+56)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fz + (fA - (fB + fC))
	fD = *(*int64)(unsafe.Add(a, uint32(l)+48))
	fE = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = fD - fE
	ag = 0
	de = m.G0
	r = de - 16
	m.G0 = r
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+216))
	df = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if a8 != df {
		J = ag
		goto l
	}
	switch a8 - 1 {
	case 0, 1:
		goto X
	case 2:
		goto Y
	default:
		J = ag
	}
l:
	ba = J
Z:
	if ba != 0 {
		goto aa
	}
	fH = *(*int64)(unsafe.Add(a, uint32(n)+176))
	fI = *(*int64)(unsafe.Add(a, uint32(l)+176))
	ce = base.F64_abs(base.F64_div(base.F64_convert_i64_s(fH-fI), float64(86400)))
	cf = float64(2.147483647e+09)
	if base.F64_le(ce, cf) != 0 {
		goto ab
	}
	cg = cf
ac:
	bc = base.I32_trunc_sat_f64_s(cg)
ad:
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = base.I64_extend_i32_s(bc)
	dy = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if dy != 0 {
		goto ae
	}
	y = l
af:
	B = 0
	bY = 1000000
	bd = f + 40
	m.StepsLeft = b - 1
	Fn950(m, B, bY, bY, f+48, bd)
	a = m.M
	b = m.StepsLeft
	Q = 60
	be = f + 32
	m.StepsLeft = b - 1
	Fn950(m, B, Q, Q, bd, be)
	a = m.M
	b = m.StepsLeft
	bf = f + 24
	m.StepsLeft = b - 1
	Fn950(m, B, Q, Q, be, bf)
	a = m.M
	b = m.StepsLeft
	bZ = 24
	ai = f + 16
	m.StepsLeft = b - 1
	Fn950(m, B, bZ, bZ, bf, ai)
	a = m.M
	b = m.StepsLeft
	au = 12
	bg = 8
	s = f + bg
	m.StepsLeft = b - 1
	Fn950(m, B, au, au, s, f)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(f)+68))
	m.StepsLeft = b - 1
	Fn950(m, 1, 13, au, y+bg, y)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(y)))
	if dz != 0 {
		goto ag
	}
	ax = b1
	b6 = b2
	ay = b0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= ay {
		goto t
	}
	fN = *(*int64)(unsafe.Add(a, uint32(s)))
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = fN - b7
	az = ax - b7
	dB = base.B2i32(az <= 0)
	if az <= 0 {
		goto ai
	}
	aA = az
aj:
	S = b6 - base.I64_extend_i32_u(dB)
	if S&3 == 0 {
		goto ak
	}
u:
	bi = 9024592
al:
	fQ = int64(*(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aA)<<2+bi))))
	b9 = ay + fQ
	*(*int64)(unsafe.Add(a, uint32(ai))) = b9
	ax = aA
	b6 = S
	ay = b9
	goto ah
p:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(aH))) = i
	*(*int32)(unsafe.Add(a, uint32(aG))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto c
g:
	bn = *(*int64)(unsafe.Add(a, uint32(i)+176))
	bo = *(*int64)(unsafe.Add(a, uint32(h)+176))
	if bo < bn {
		goto b
	}
	if bn != bo {
		goto c
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(i)+48))
	d7 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if d6 <= d7 {
		goto c
	}
	goto b
x:
	dG = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dH = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dH < dG {
		goto b
	}
	goto y
A:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.StepsLeft = b - 1
	cG = Fn6386(m, cD, cF)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		E = Z
		goto i
	}
	E = 1
	goto i
z:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aJ = 3600
	cA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aK = base.B2i32(cy+cz*aJ == cA+cB*aJ)
	goto B
C:
	m.StepsLeft = b - 1
	aa = Fn957(m, e, d)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(aa < 0)
	if aa < 0 {
		goto am
	}
	t = d
an:
	cI = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	Fn967(m, cI, cJ, cK, cL, p+8)
	a = m.M
	b = m.StepsLeft
	if aa < 0 {
		goto ao
	}
	u = e
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+48))
	m.StepsLeft = b - 1
	Fn967(m, cM, cN, cO, cP, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	em = Fn952(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	en = Fn952(m, d)
	a = m.M
	b = m.StepsLeft
	bp = em - en
	bq = bp >> 63
	aL = base.I32_wrap_i64(bp ^ bq - bq)
	fR = *(*float64)(unsafe.Add(a, uint32(p)))
	fS = *(*float64)(unsafe.Add(a, uint32(p)+8))
	aM = aL - base.B2i32(0 < aL)&base.F64_lt(fR, fS)
	goto F
am:
	t = e
	goto an
ao:
	u = d
	goto ap
D:
	cd = cb
	goto E
G:
	aQ = 1 - aP
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aQ
	es = *(*int64)(unsafe.Add(a, uint32(c)+40))
	et = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aj = 60
	br = es - K + et*aj
	bs = br >> 63
	ak = br ^ bs - bs
	eu = base.I64_rem_s(ak, aj)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eu
	bt = base.I64_div_s(ak, int64(3600))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	ev = base.I64_div_s(bt*-3600+ak, aj)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ev
	aR = aQ
	goto H
I:
	v = e
	goto J
aq:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch cU {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
v:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+176))
	eN = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if bL-eN < 86400 {
		o = c
		goto a
	}
	eO = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	a3 = g + 20
	a4 = g + 8
	af = 0
	c0 = m.G0
	H = c0 - 16
	m.G0 = H
	if a2 == af {
		I = af
		goto m
	}
	m.StepsLeft = b - 1
	a5 = Fn930(m, a2, bL-eO, H+8)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		I = af
		goto m
	}
	if a3 != 0 {
		goto at
	}
au:
	a6 = 1
	if a4 == 0 {
		I = a6
		goto m
	}
	eP = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(a4))) = eP
	I = a6
m:
	m.G0 = H + 16
	if I == 0 {
		o = c
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bN <= bM {
		o = c
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM < bN-base.I64_extend_i32_s(c2-c3) {
		o = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 24
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eQ - 1
	o = c
	goto a
r:
	bI = 12
	m.StepsLeft = b - 1
	Fn950(m, 0, bI, bI, q, c)
	a = m.M
	b = m.StepsLeft
	goto aq
K:
	N = bz
	A = bA
	am = by
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= am {
		goto r
	}
	ew = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ew - 1
	if A&3 == 0 {
		goto aw
	}
ax:
	aW = 9024592
ay:
	ez = int64(*(*int32)(unsafe.Add(a, uint32(aW+base.I32_wrap_i64(N)<<2))))
	bC = am + ez
	*(*int64)(unsafe.Add(a, uint32(ac))) = bC
	an = N + 1
	cS = base.B2i32(12 < an)
	if 12 < an {
		goto az
	}
	bD = an
aA:
	N = bD
	A = A + base.I64_extend_i32_u(cS)
	am = bC
	goto av
aw:
	ex = base.I64_rem_s(A, int64(400))
	bB = 0
	ey = base.I64_rem_s(A, int64(100))
	if base.B2i32(ex == bB)|base.B2i32(ey != bB) != 0 {
		aW = 9024528
		goto ay
	}
	goto ax
az:
	bD = N - 11
	goto aA
M:
	ar = ao + 11
	goto N
O:
	eB = base.I64_rem_s(O, int64(400))
	bG = 0
	eC = base.I64_rem_s(O, int64(100))
	if base.B2i32(eB == bG)|base.B2i32(eC != bG) != 0 {
		aX = 9024528
		goto Q
	}
	goto P
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cX != 1 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ad == 0 {
		o = c
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aY = g + 20
	aZ = g + 8
	ae = 0
	cY = m.G0
	F = cY - 16
	m.G0 = F
	if ad == ae {
		G = ae
		goto n
	}
	m.StepsLeft = b - 1
	a0 = Fn930(m, ad, eI, F+8)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		G = ae
		goto n
	}
	if aY != 0 {
		goto aB
	}
aC:
	a1 = 1
	if aZ == 0 {
		G = a1
		goto n
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eJ
	G = a1
n:
	m.G0 = F + 16
	if G == 0 {
		o = c
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+176))
	bK = bJ + 86400
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(P < bK)&base.B2i32(bK <= K+P) != 0 {
		o = c
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(d)+176))
	eK = base.I64_rem_s(K-bJ+as, int64(86400))
	if base.B2i32(as < P)|base.B2i32(eK <= as-P) != 0 {
		o = c
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eL - bv
	eM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eM - bu
	o = c
	goto a
as:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cV != 0 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cW == 0 {
		o = c
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(d)+176))
	eF = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if 86399 < eE+K-eF {
		o = c
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eG - bv
	eH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eH - bu
	o = c
	goto a
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cZ
	goto aC
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c1
	goto au
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 1
	goto e
j:
	bS = *(*int64)(unsafe.Add(a, uint32(k)+176))
	bT = *(*int64)(unsafe.Add(a, uint32(j)+176))
	if bT < bS {
		goto d
	}
	if bS != bT {
		goto e
	}
	fl = *(*int64)(unsafe.Add(a, uint32(k)+48))
	fm = *(*int64)(unsafe.Add(a, uint32(j)+48))
	if fl <= fm {
		goto e
	}
	goto d
R:
	eV = *(*int64)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if eW < eV {
		goto d
	}
	goto S
T:
	fv = int64(*(*int32)(unsafe.Add(a, uint32(n)+68)))
	bU = at + fv
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bU
	bV = bU
	goto U
V:
	fw = int64(*(*int32)(unsafe.Add(a, uint32(l)+68)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bV - fw
	goto W
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+64))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.StepsLeft = b - 1
	do = Fn6386(m, dl, dn)
	a = m.M
	b = m.StepsLeft
	if do != 0 {
		J = ag
		goto l
	}
	J = 1
	goto l
X:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+68))
	a9 = 3600
	di = *(*int32)(unsafe.Add(a, uint32(l)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+68))
	ba = base.B2i32(dg+dh*a9 == di+dj*a9)
	goto Z
aa:
	m.StepsLeft = b - 1
	ah = Fn957(m, n, l)
	a = m.M
	b = m.StepsLeft
	dp = base.B2i32(ah < 0)
	if ah < 0 {
		goto aD
	}
	w = l
aE:
	dq = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+40))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	Fn967(m, dq, dr, ds, dt, r+8)
	a = m.M
	b = m.StepsLeft
	if ah < 0 {
		goto aF
	}
	x = n
aG:
	du = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+48))
	m.StepsLeft = b - 1
	Fn967(m, du, dv, dw, dx, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fF = Fn952(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn952(m, l)
	a = m.M
	b = m.StepsLeft
	bW = fF - fG
	bX = bW >> 63
	bb = base.I32_wrap_i64(bW ^ bX - bX)
	fT = *(*float64)(unsafe.Add(a, uint32(r)))
	fU = *(*float64)(unsafe.Add(a, uint32(r)+8))
	bc = bb - base.B2i32(0 < bb)&base.F64_lt(fT, fU)
	goto ad
aD:
	w = n
	goto aE
aF:
	x = l
	goto aG
ab:
	cg = ce
	goto ac
ae:
	y = n
	goto af
aH:
	o = f
	goto a
t:
	ca = 12
	m.StepsLeft = b - 1
	Fn950(m, 0, ca, ca, s, f)
	a = m.M
	b = m.StepsLeft
	goto aH
ag:
	R = b1
	C = b2
	av = b0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= av {
		goto t
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fJ - 1
	if C&3 == 0 {
		goto aJ
	}
aK:
	bh = 9024592
aL:
	fM = int64(*(*int32)(unsafe.Add(a, uint32(bh+base.I32_wrap_i64(R)<<2))))
	b4 = av + fM
	*(*int64)(unsafe.Add(a, uint32(ai))) = b4
	aw = R + 1
	dA = base.B2i32(12 < aw)
	if 12 < aw {
		goto aM
	}
	b5 = aw
aN:
	R = b5
	C = C + base.I64_extend_i32_u(dA)
	av = b4
	goto aI
aJ:
	fK = base.I64_rem_s(C, int64(400))
	b3 = 0
	fL = base.I64_rem_s(C, int64(100))
	if base.B2i32(fK == b3)|base.B2i32(fL != b3) != 0 {
		bh = 9024528
		goto aL
	}
	goto aK
aM:
	b5 = R - 11
	goto aN
ai:
	aA = ax + 11
	goto aj
ak:
	fO = base.I64_rem_s(S, int64(400))
	b8 = 0
	fP = base.I64_rem_s(S, int64(100))
	if base.B2i32(fO == b8)|base.B2i32(fP != b8) != 0 {
		bi = 9024528
		goto al
	}
	goto u
	goto u
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aD, d, f, K, aE, x, aF, aG, L, aH, aI, e, y, aJ, aK int32
	var N, O, P, aL, aM, k, z, Q, aN, aO, R, S, T, aP, aQ, g int32
	var U, A, V, aR, aS, W, X, Y, aT, aU, h, Z, aa, B, ab, aV int32
	var aW, ac, ad, ae, aX, aY, l, af, ag, ah, C, ai, aZ, a0, aj, ak int32
	var al, a1, a2, n, o, p, q, r, c, a3, a4, s, a5, D, am, an int32
	var a6, a7, a8, E, a9, ba, t, bb, bc, ao, u, ap, aq, ar, bd, v int32
	var as, at, au, be, bf, av, bg, i, j, F, G, H, I, bh int32
	var bi, bj, w, aw, ax, ay, az, bk, bl, aA, bm, bn, bo, bp, bq, aB int64
	var br, aC int64
	J = 0
	aD = m.G0
	d = aD - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-7) <= 4294967289 {
		goto l
	}
	x = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF == 4 {
		goto m
	}
	L = 1
	m.StepsLeft = b - 1
	aH = Fn685(m, x, d+28, L)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto e
	}
	F = 9
	G = x
	H = L
	I = 0
f:
	m.StepsLeft = b - 1
	Fn661(m, F, H, 0, I, G)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return
l:
	K = 1
	m.StepsLeft = b - 1
	Fn660(m, K, 6)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		F = K
		G = J
		H = J
		I = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	e = 1
	if f == e {
		n = e
		o = e
		p = e
		q = e
		r = e
		goto d
	}
	y = l0 - -64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aJ - 1 {
	case 0:
		N = 0
		O = e
		goto g
	default:
	case 3:
		goto n
	}
	P = 2
	m.StepsLeft = b - 1
	aL = Fn685(m, y, d+24, P)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		i = y
		j = P
		goto b
	}
	k = 0
o:
	if uint32(f) < 3 {
		goto p
	}
	z = l0 + 80
	Q = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aN - Q {
	case 0:
		R = Q
		S = 0
		goto h
	default:
	case 3:
		goto q
	}
	T = 3
	m.StepsLeft = b - 1
	aP = Fn685(m, z, d+20, T)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		i = z
		j = T
		goto b
	}
	g = 0
r:
	if f != 3 {
		goto s
	}
	U = g
t:
	Z = U
	aa = 1
u:
	af = Z
	ag = aa
	ah = 1
v:
	n = 1
	o = af
	p = ag
	q = ah
	r = k
d:
	m.StepsLeft = b - 1
	c = Fn955(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	E = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	ba = m.G0
	t = ba - 16
	m.G0 = t
	m.StepsLeft = b - 1
	bb = Fn6225(m, t)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto x
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)))
	aA = bl
y:
	m.G0 = t + 16
	m.StepsLeft = b - 1
	Fn937(m, c, aA)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = E
z:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	if r == 0 {
		goto A
	}
B:
	if o == 0 {
		goto C
	}
D:
	if p == 0 {
		goto E
	}
F:
	if q == 0 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn953(m, c, ao)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	v = d + 4
	aB = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if uint64(aB-2147483648) <= 18446744069414584319 {
		goto K
	}
	if v != 0 {
		goto L
	}
	aC = aB
M:
	at = base.I32_wrap_i64(aC)
N:
	au = at
O:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	goto c
m:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	goto e
b:
	F = 9
	G = i
	H = j
	I = 1
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = O
	goto o
n:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	N = aK
	O = 0
	goto g
Q:
	C = l0 + 128
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aZ - ai {
	case 0:
		aj = ai
		ak = 0
		goto i
	default:
	case 3:
		goto R
	}
	al = 6
	m.StepsLeft = b - 1
	a1 = Fn685(m, C, d+8, al)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		i = C
		j = al
		goto b
	}
	n = 0
	o = g
	p = h
	q = l
	r = k
	goto d
S:
	B = l0 + 112
	ab = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aV - ab {
	case 0:
		ac = 0
		ad = ab
		goto j
	default:
	case 3:
		goto T
	}
	ae = 5
	m.StepsLeft = b - 1
	aX = Fn685(m, B, d+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		i = B
		j = ae
		goto b
	}
	l = 0
U:
	if f == 6 {
		goto Q
	}
	af = g
	ag = h
	ah = l
	goto v
s:
	A = l0 + 96
	V = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aR - V {
	case 0:
		W = V
		X = 0
		goto k
	default:
	case 3:
		goto V
	}
	Y = 4
	m.StepsLeft = b - 1
	aT = Fn685(m, A, d+16, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		i = A
		j = Y
		goto b
	}
	h = 0
W:
	if 5 <= uint32(f) {
		goto S
	}
	Z = g
	aa = h
	goto u
p:
	U = 1
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	g = R
	goto r
q:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	R = 0
	S = aO
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	h = W
	goto W
V:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	W = 0
	X = aS
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	l = ad
	goto U
T:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = aW
	ad = 0
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	n = aj
	o = g
	p = h
	q = l
	r = k
	goto d
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = 0
	ak = a0
	goto i
w:
	a4 = m.G0
	s = a4 - 16
	m.G0 = s
	m.StepsLeft = b - 1
	a5 = Fn6225(m, s)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto X
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)))
	w = bj
Y:
	m.G0 = s + 16
	D = 0
	m.StepsLeft = b - 1
	Fn934(m, w, c, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	aw = 86400
	ax = base.I64_rem_s(w, aw)
	ay = ax>>63&aw + ax
	am = base.I32_wrap_i64(ay)
	an = 60
	a6 = base.I32_rem_u_s(am, an)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(a6)
	a7 = base.I32_div_u_s(am, int32(3600))
	az = base.I64_extend_i32_u(a7)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az
	a8 = base.I32_div_s(base.I32_wrap_i64(az*4294963696+ay), an)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(a8)
	ao = 0
	goto z
X:
	m.StepsLeft = b - 1
	bi = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	w = bi
	goto Y
x:
	m.StepsLeft = b - 1
	bk = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	aA = bk
	goto y
A:
	bn = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bn
	goto B
C:
	bo = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bo
	goto D
E:
	bp = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	goto F
G:
	bq = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bq
	goto H
I:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(u) < 70 {
		goto Z
	}
	if 100 < uint32(u) {
		ar = u
		goto aa
	}
	ap = 1900
ab:
	aq = ap + u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	ar = aq
aa:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(ar)
	goto J
Z:
	ap = 2000
	goto ab
K:
	as = 0
	if v == as {
		at = as
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	au = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	br = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aC = br
	goto M
P:
	av = 0
	m.StepsLeft = b - 1
	Fn6150(m, av, 2, 8441095, av)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, s, d, D, E, aq, t, ar, as, F, G, at, p, u, v, au int32
	var av, H, I, J, aw, ax, q, ay, K, az, aA, L, N, O, P, Q int32
	var R, S, aB, aC, c, aD, w, T, U, aE, aF, aG, x, aH, aI, V int32
	var aJ, aK, W, r, aL, aM, aN, aO, X, Y, y, aP, e, j, Z, aa int32
	var ab, ac, ad, f, aQ, h, aR, aS, k, aT, aU, l, aV, aW, ae, aX int32
	var aY, z, af, g, ag, aZ, a0, ah, a1, a2, n, a3, a4, i, a5, ai int32
	var aj, a6, a7, A, a8 int32
	var a9, ba, ak, B, al, am, an, ao, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, C, bk, bl, bm, ap, bn, bo, bp, bq int64
	o = 0
	s = m.G0
	d = s + -64
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(D-3) <= 4294967293 {
		goto i
	}
	t = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto j
	}
	F = 1
	m.StepsLeft = b - 1
	G = Fn678(m, t, F)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G != 0 {
		p = G
		goto d
	}
	L = t
	N = F
	O = 4
k:
	P = 9
	Q = L
	R = O
	S = N
l:
	m.StepsLeft = b - 1
	Fn661(m, P, S, 0, R, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn955(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	x = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	bb = int64(*(*int32)(unsafe.Add(a, uint32(d)+60)))
	m.StepsLeft = b - 1
	Fn937(m, c, bb)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = x
n:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(bc)
	bd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(bd)
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(be)
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(bf)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ - 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK - 1900
	bg = *(*int64)(unsafe.Add(a, uint32(c)))
	bh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bj = Fn941(m, bg, bh, bi, 0)
	a = m.M
	b = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(bj)
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if C&3 == 0 {
		goto o
	}
p:
	W = 9024208
q:
	bo = int64(*(*int32)(unsafe.Add(a, uint32(W+base.I32_wrap_i64(bk)<<2))))
	bp = bl + bo - 1
	*(*uint32)(unsafe.Add(a, uint32(d)+40)) = uint32(bp)
	if l2 != 0 {
		goto r
	}
	bq = int64(*(*int32)(unsafe.Add(a, uint32(d)+60)))
	m.StepsLeft = b - 1
	r = Fn931(m, bq, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = r
	Y = aO
s:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	m.StepsLeft = b - 1
	y = Fn4863(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	e = y
	j = 256
	Z = -5
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = e + 16
	ab = *(*int32)(unsafe.Add(a, _consts[32]))
	if ab != 0 {
		goto u
	}
	ac = 28076628
	*(*int32)(unsafe.Add(a, _consts[32])) = ac
	ad = ac
v:
	m.StepsLeft = b - 1
	f = Fn6283(m, aa, j, p+16, s+-52, ad)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if f&j == f {
		goto w
	}
	g = e
	ag = j
x:
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l2 == 0 {
		goto y
	}
z:
	ah = 0
	if base.B2i32(f == ah)|base.B2i32(ag == f) == ah {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC != 0 {
		goto c
	}
	goto e
i:
	E = 1
	m.StepsLeft = b - 1
	Fn660(m, E, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		P = E
		Q = o
		R = o
		S = o
		goto l
	}
a:
	m.StepsLeft = b
	return
d:
	u = 1
	if D != u {
		goto C
	}
	J = u
D:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aw == 0 {
		goto e
	}
	if J == 0 {
		goto c
	}
	ax = m.G0
	q = ax - 16
	m.G0 = q
	m.StepsLeft = b - 1
	ay = Fn6225(m, q)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto E
	}
	ba = *(*int64)(unsafe.Add(a, uint32(q)))
	ak = ba
F:
	m.G0 = q + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+60)) = uint32(ak)
	goto c
j:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	p = as
	goto d
G:
	K = 2
	m.StepsLeft = b - 1
	az = Fn685(m, v, s+-4, K)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto B
	}
	L = v
	N = K
	O = 1
	goto k
C:
	v = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch au - 1 {
	case 0:
		H = u
		I = 0
	default:
		goto G
	case 3:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = I
	J = H
	goto D
H:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	H = 0
	I = av
	goto I
E:
	m.StepsLeft = b - 1
	a9 = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	ak = a9
	goto F
m:
	B = int64(*(*int32)(unsafe.Add(a, uint32(d)+60)))
	w = 0
	m.StepsLeft = b - 1
	Fn934(m, B, c, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	al = 86400
	am = base.I64_rem_s(B, al)
	an = am>>63&al + am
	T = base.I32_wrap_i64(an)
	U = 60
	aE = base.I32_rem_u_s(T, U)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(aE)
	aF = base.I32_div_u_s(T, int32(3600))
	ao = base.I64_extend_i32_u(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	aG = base.I32_div_s(base.I32_wrap_i64(ao*4294963696+an), U)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(aG)
	V = 0
	goto n
o:
	bm = base.I64_rem_s(C, int64(400))
	ap = 0
	bn = base.I64_rem_s(C, int64(100))
	if base.B2i32(bm == ap)|base.B2i32(bn != ap) != 0 {
		W = 9024144
		goto q
	}
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	X = o
	Y = 8524828
	goto s
u:
	ad = ab
	goto v
w:
	h = j << 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aR&64 != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn4877(m, e, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU & -513
	z = k
J:
	af = Z + 1
	if af != 0 {
		e = z
		j = h
		Z = af
		goto t
	}
	g = z
	ag = h
	goto x
f:
	m.StepsLeft = b - 1
	l = Fn4873(m, h|24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = aW + 1
	if ae != 0 {
		goto K
	}
L:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aX&64 == 0 {
		goto M
	}
N:
	z = l
	goto J
K:
	base.MemoryCopy(m, l+16, aa, ae)
	goto L
M:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aY - 1
	goto N
y:
	m.StepsLeft = b - 1
	Fn964(m, X)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto z
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a1&64 != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn4877(m, g, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4 & -513
	A = n
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
g:
	m.StepsLeft = b - 1
	i = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ai = f + 1
	if ai != 0 {
		goto O
	}
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a6&64 != 0 {
		A = i
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 - 1
	A = i
	goto h
O:
	aj = 16
	base.MemoryCopy(m, i+aj, g+aj, ai)
	goto P
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, e, Q, R, S, f, T, U, V, W int32
	var g, X, h, Y, Z, i, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, d, aC, j, k, aD, aE, aF int32
	var l, n, o, p, q, r, s int64
	_ = aC
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	u = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	if l == -9999999 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8443506, 4, base.I32_wrap_i64(l))
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if n == -9999999 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8468137, 5, base.I32_wrap_i64(n))
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if o == -9999999 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8394813, 3, base.I32_wrap_i64(o))
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	p = *(*int64)(unsafe.Add(b, uint32(l1)+24))
	if p == -9999999 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8432930, 4, base.I32_wrap_i64(p))
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
k:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+32))
	if q == -9999999 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8479263, 6, base.I32_wrap_i64(q))
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+40))
	if r == -9999999 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8498793, 6, base.I32_wrap_i64(r))
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
o:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+48))
	if s == -9999999 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn713(m, l0, 8451632, 8, base.F64_div(base.F64_convert_i64_s(s), float64(1e+06)))
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn1136(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn965(m, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+212))
	m.StepsLeft = a - 1
	Fn712(m, l0, 8485732, 12, base.B2i32(N != 0))
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+212))
	if P == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	if e == -9999999 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8482996, 9, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
s:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	switch S - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
b:
	ag = *(*int32)(unsafe.Add(b, uint32(l1)+196))
	if ag != 0 {
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn956(m, l1)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8443506, 4, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8468137, 5, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8394813, 3, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8432930, 4, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8479263, 6, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8498793, 6, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8451632, 8, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8482996, 9, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
u:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if i == -9999999 {
		goto y
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8484938, 4, i)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	Fn712(m, l0, 8401616, 6, base.B2i32(ac != 0))
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	m.StepsLeft = a - 1
	Fn715(m, l0, 8442891, 7, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	if g != 0 {
		goto A
	}
B:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn715(m, l0, 8500044, 5, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
t:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if f == -9999999 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn710(m, l0, 8484938, 4, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
D:
	V = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	Fn712(m, l0, 8401616, 6, base.B2i32(V != 0))
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8484938, 4, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto D
A:
	m.StepsLeft = a - 1
	Fn715(m, l0, 8442891, 7, g)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto B
y:
	m.StepsLeft = a - 1
	Fn712(m, l0, 8484938, 4, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
w:
	m.StepsLeft = a - 1
	ah = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = ah
	aj = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	Fn710(m, c, 8443506, 4, aj)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	Fn710(m, c, 8468137, 5, al)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	m.StepsLeft = a - 1
	Fn710(m, c, 8394813, 3, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l1)+96))
	m.StepsLeft = a - 1
	Fn710(m, c, 8432930, 4, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+104))
	m.StepsLeft = a - 1
	Fn710(m, c, 8479263, 6, ar)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	m.StepsLeft = a - 1
	Fn710(m, c, 8498793, 6, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	if av != 0 {
		goto E
	}
F:
	ay = *(*int32)(unsafe.Add(b, uint32(l1)+172))
	if ay == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)+152))
	if az != 1 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+160))
	m.StepsLeft = a - 1
	Fn710(m, c, 8412733, 8, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if d != 0 {
		goto G
	}
H:
	m.StepsLeft = a - 1
	Fn717(m, l0, 8476941, 8, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
E:
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+128))
	m.StepsLeft = a - 1
	Fn710(m, c, 8394782, 7, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto F
G:
	aC = base.B2i32(d == 1)
	if d == 1 {
		goto I
	}
	j = 8468125
J:
	if d == 1 {
		goto K
	}
	k = 17
L:
	m.StepsLeft = a - 1
	Fn712(m, c, j, k, 1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto H
I:
	j = 8468106
	goto J
K:
	k = 18
	goto L
}
func Fn1425(m *base.Module, l0 float64, l1 int32, l2 int32) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f := m.M
	var n, g, o, i, p, j, q, V, W, r, X int32
	var l, s int64
	var Y, Z, b, t, u, v, w, x, k, y, a, e, z, A, B, C float64
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, c float64
	var T, U, h float64
	_ = V
	n = m.G0
	g = n + -64
	m.G0 = g
	l = base.I64_reinterpret_f64(l0) & 9223372036854775807
	s = 9218868437227405312
	if base.B2i32(l1 == 0)&base.F64_eq(l0, base.F64_trunc(l0))|(base.B2i32(l == 0)|base.B2i32(l == s)|base.B2i32(uint64(s) < uint64(l))) != 0 {
		h = l0
		goto b
	}
	o = -2147483647
	if l1 <= o {
		goto d
	}
	i = l1
e:
	p = i >> 31
	j = i ^ p - p
	if 23 <= uint32(j) {
		goto f
	}
	Z = *(*float64)(unsafe.Add(f, uint32(j<<3)+uint32(_consts[33])))
	b = Z
g:
	if base.F64_ge(l0, float64(0)) != 0 {
		goto h
	}
	if 0 < l1 {
		goto i
	}
	v = base.F64_div(l0, b)
j:
	w = base.F64_ceil(v)
	x = w
	k = base.F64_add(w, float64(-1))
k:
	if 0 < l1 {
		goto l
	}
	y = base.F64_mul(b, k)
m:
	if base.F64_eq(y, l0) != 0 {
		goto n
	}
	a = x
o:
	if base.F64_ge(base.F64_abs(a), float64(1e+16)) != 0 {
		h = l0
		goto b
	}
	e = base.F64_abs(l0)
	switch l2 - 2 {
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
		c = a
		goto a
	case 6:
		goto u
	default:
	}
	z = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto v
	}
	A = base.F64_mul(b, z)
w:
	if base.F64_ge(e, base.F64_abs(A)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
a:
	if uint32(j) <= 22 {
		goto x
	}
	*(*float64)(unsafe.Add(f, uint32(g))) = c
	*(*int32)(unsafe.Add(f, uint32(g)+8)) = 0 - i
	q = n + -48
	m.StepsLeft = d - 1
	V = Fn864(m, q, 39, 8516097, g)
	f = m.M
	d = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	r = 0
	*(*uint8)(unsafe.Add(f, uint32(g)+55)) = uint8(r)
	m.StepsLeft = d - 1
	T = Fn286(m, q, r)
	f = m.M
	d = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if uint64(base.I64_reinterpret_f64(T)&9223372036854775807) < 9218868437227405312 {
		goto y
	}
	U = l0
z:
	h = U
b:
	m.G0 = g - -64
	m.StepsLeft = d
	return h
d:
	i = o
	goto e
f:
	m.StepsLeft = d - 1
	Y = Fn6328(m, float64(10), base.F64_convert_i32_u(j))
	f = m.M
	d = m.StepsLeft
	b = Y
	goto g
h:
	if 0 < l1 {
		goto A
	}
	t = base.F64_div(l0, b)
B:
	u = base.F64_floor(t)
	x = u
	k = base.F64_add(u, float64(1))
	goto k
A:
	t = base.F64_mul(l0, b)
	goto B
i:
	v = base.F64_mul(l0, b)
	goto j
l:
	y = base.F64_div(k, b)
	goto m
n:
	a = k
	goto o
r:
	P = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto C
	}
	Q = base.F64_mul(b, P)
D:
	R = base.F64_abs(Q)
	if base.F64_lt(R, e) != 0 {
		goto E
	}
	if base.F64_ne(e, R) != 0 {
		c = a
		goto a
	}
	S = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_ne(base.F64_sub(a, base.F64_add(S, S)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
q:
	K = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto F
	}
	L = base.F64_mul(b, K)
G:
	N = base.F64_abs(L)
	if base.F64_lt(N, e) != 0 {
		goto H
	}
	if base.F64_ne(e, N) != 0 {
		c = a
		goto a
	}
	O = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_eq(base.F64_sub(a, base.F64_add(O, O)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
u:
	if 0 < l1 {
		goto I
	}
	J = base.F64_mul(b, a)
J:
	if base.F64_gt(e, base.F64_abs(J)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
t:
	if 0 < l1 {
		goto K
	}
	G = base.F64_mul(b, a)
L:
	if base.F64_gt(e, base.F64_abs(G)) != 0 {
		goto M
	}
	H = a
N:
	if base.F64_lt(l0, float64(0)) != 0 {
		goto O
	}
	I = a
P:
	c = I
	goto a
s:
	if 0 < l1 {
		goto Q
	}
	D = base.F64_mul(b, a)
R:
	if base.F64_gt(e, base.F64_abs(D)) != 0 {
		goto S
	}
	E = a
T:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto U
	}
	F = a
V:
	c = F
	goto a
p:
	B = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto W
	}
	C = base.F64_mul(b, B)
X:
	if base.F64_gt(e, base.F64_abs(C)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
v:
	A = base.F64_div(z, b)
	goto w
W:
	C = base.F64_div(B, b)
	goto X
Q:
	D = base.F64_div(a, b)
	goto R
S:
	E = base.F64_add(a, float64(1))
	goto T
U:
	F = E
	goto V
K:
	G = base.F64_div(a, b)
	goto L
M:
	H = base.F64_add(a, float64(-1))
	goto N
O:
	I = H
	goto P
I:
	J = base.F64_div(a, b)
	goto J
F:
	L = base.F64_div(K, b)
	goto G
H:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
C:
	Q = base.F64_div(P, b)
	goto D
E:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
x:
	if !(0 < l1) {
		h = base.F64_mul(b, c)
		goto b
	}
	h = base.F64_div(c, b)
	goto b
c:
	m.StepsLeft = d
	return float64(0)
y:
	U = T
	goto z
}
func Fn1454(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, ap, q, aq, G, ar, r, as, H, at, I, J, K, L int32
	var N, O, au, av, aw, P, Q, l, R, s, t, S, ax int32
	var ay, u, c, az, v, g, T, d, U, V, j, aA, aB, W, X, Y float64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, Z, aL, aa, ab, aM, aN, aO float64
	var e, ac, ad, ae, n, aP, aQ, aR, aS, aT, aU, aV, af, o, aW, ag float64
	var ah, h, w, x, ai, aj, ak, y, z, i, al, am, p, aX, aY float64
	var k, A, B, f, an, ao, C int64
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto i
	}
	q = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 5 {
		goto j
	}
	G = 1
	m.StepsLeft = b - 1
	u = Fn688(m, q, G)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if base.F64_ne(u, u) != 0 {
		I = q
		J = G
		goto k
	}
	c = u
l:
	if E == 1 {
		goto m
	}
	r = l0 - -64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 5 {
		goto n
	}
	H = 2
	m.StepsLeft = b - 1
	v = Fn688(m, r, H)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if base.F64_eq(v, v) != 0 {
		g = v
		goto e
	}
	I = r
	J = H
k:
	K = 9
	L = I
	N = J
	O = 20
o:
	m.StepsLeft = b - 1
	Fn661(m, K, N, 0, O, L)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	m.StepsLeft = b - 1
	aX = Fn6324(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn6324(m, g)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(aX, aY)
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	if base.F64_eq(g, float64(10)) != 0 {
		goto r
	}
	if base.F64_eq(g, float64(1)) != 0 {
		goto s
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto p
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	m.StepsLeft = b - 1
	aW = Fn6324(m, c)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	m.StepsLeft = b
	return
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw == 1 {
		goto g
	}
	if base.F64_ne(g, float64(2)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	k = base.I64_reinterpret_f64(c)
	if uint64(k-4606800540372828160) <= 581272283906047 {
		goto t
	}
	P = base.I32_wrap_i64(int64(uint64(k) >> 48))
	if uint32(P-32752) <= 4294934559 {
		goto u
	}
	A = k
v:
	B = A - 4604367669032910848
	l = base.I32_wrap_i64(int64(uint64(B)>>46)) & 63 << 4
	aL = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	aa = base.F64_add(aL, base.F64_convert_i64_s(B>>52))
	ab = *(*float64)(unsafe.Add(a, _consts[35]))
	aM = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	aN = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	aO = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	e = base.F64_mul(aM, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(A-B&-4503599627370496), aN), aO))
	ac = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & -4294967296)
	ad = base.F64_mul(ab, ac)
	ae = base.F64_add(aa, ad)
	n = base.F64_mul(e, e)
	aP = *(*float64)(unsafe.Add(a, _consts[39]))
	aQ = *(*float64)(unsafe.Add(a, _consts[40]))
	aR = *(*float64)(unsafe.Add(a, _consts[41]))
	aS = *(*float64)(unsafe.Add(a, _consts[42]))
	aT = *(*float64)(unsafe.Add(a, _consts[43]))
	aU = *(*float64)(unsafe.Add(a, _consts[44]))
	aV = *(*float64)(unsafe.Add(a, _consts[45]))
	af = base.F64_add(ae, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(n, n), base.F64_add(base.F64_mul(e, aP), aQ)), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(e, aR), aS)), base.F64_add(base.F64_mul(e, aT), aU)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(e, ac), ab), base.F64_mul(aV, e)), base.F64_add(ad, base.F64_sub(aa, ae)))))
w:
	o = af
b:
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 1 {
		goto f
	}
	goto g
i:
	F = 1
	m.StepsLeft = b - 1
	Fn660(m, F, 2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		K = F
		L = D
		N = D
		O = 0
		goto o
	}
a:
	m.StepsLeft = b
	return
j:
	ay = *(*float64)(unsafe.Add(a, uint32(q)))
	c = ay
	goto l
n:
	az = *(*float64)(unsafe.Add(a, uint32(r)))
	g = az
	goto e
t:
	T = *(*float64)(unsafe.Add(a, _consts[35]))
	d = base.F64_add(c, float64(-1))
	U = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d) & -4294967296)
	V = base.F64_mul(T, U)
	j = base.F64_mul(d, d)
	aA = *(*float64)(unsafe.Add(a, _consts[46]))
	aB = *(*float64)(unsafe.Add(a, _consts[47]))
	W = base.F64_mul(j, base.F64_add(base.F64_mul(d, aA), aB))
	X = base.F64_add(V, W)
	Y = base.F64_mul(j, j)
	aC = *(*float64)(unsafe.Add(a, _consts[48]))
	aD = *(*float64)(unsafe.Add(a, _consts[49]))
	aE = *(*float64)(unsafe.Add(a, _consts[50]))
	aF = *(*float64)(unsafe.Add(a, _consts[51]))
	aG = *(*float64)(unsafe.Add(a, _consts[52]))
	aH = *(*float64)(unsafe.Add(a, _consts[53]))
	aI = *(*float64)(unsafe.Add(a, _consts[54]))
	aJ = *(*float64)(unsafe.Add(a, _consts[55]))
	aK = *(*float64)(unsafe.Add(a, _consts[45]))
	o = base.F64_add(X, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(d, aC), aD)), base.F64_add(base.F64_mul(d, aE), aF))), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(d, aG), aH)), base.F64_add(base.F64_mul(d, aI), aJ)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(d, U), T), base.F64_mul(d, aK)), base.F64_add(W, base.F64_sub(V, X)))))
	goto b
u:
	if base.F64_eq(c, float64(0)) != 0 {
		o = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if k == 9218868437227405312 {
		af = c
		goto w
	}
	Q = 32752
	if base.B2i32(P&Q != Q)&base.B2i32(0 <= k) != 0 {
		A = base.I64_reinterpret_f64(base.F64_mul(c, float64(4.503599627370496e+15))) - 234187180623265792
		goto v
	}
	Z = base.F64_sub(c, c)
	o = base.F64_div(Z, Z)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	f = base.I64_reinterpret_f64(c)
	if f <= 4503599627370495 {
		goto x
	}
	if 9218868437227405311 < uint64(f) {
		am = c
		goto h
	}
	R = -1023
	an = int64(uint64(f) >> 32)
	if an != 1072693248 {
		goto y
	}
	if base.I32_wrap_i64(f) != 0 {
		C = f
		s = R
		t = 1072693248
		goto c
	}
	p = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return
h:
	p = am
	goto d
c:
	S = t + 614242
	ag = base.F64_convert_i32_s(int32(uint32(S)>>20) + s)
	ah = base.F64_mul(ag, float64(0.30102999566361177))
	h = base.F64_add(base.F64_reinterpret_i64(C&4294967295|base.I64_extend_i32_u(S&1048575+1072079006)<<32), float64(-1))
	w = base.F64_mul(h, base.F64_mul(h, float64(0.5)))
	x = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(h, w)) & -4294967296)
	ai = float64(0.4342944818781689)
	aj = base.F64_mul(x, ai)
	ak = base.F64_add(ah, aj)
	y = base.F64_div(h, base.F64_add(h, float64(2)))
	z = base.F64_mul(y, y)
	i = base.F64_mul(z, z)
	al = base.F64_add(base.F64_mul(y, base.F64_add(w, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(z, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(h, x), w))
	am = base.F64_add(ak, base.F64_add(base.F64_add(aj, base.F64_sub(ah, ak)), base.F64_add(base.F64_mul(al, ai), base.F64_add(base.F64_mul(ag, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(al, x), float64(2.5082946711645275e-11))))))
	goto h
z:
	ao = base.I64_reinterpret_f64(base.F64_mul(c, float64(1.8014398509481984e+16)))
	C = ao
	s = -1077
	t = base.I32_wrap_i64(int64(uint64(ao) >> 32))
	goto c
x:
	if base.F64_eq(c, float64(0)) != 0 {
		goto A
	}
	if 0 <= f {
		goto z
	}
	p = base.F64_div(base.F64_sub(c, c), float64(0))
	goto d
A:
	p = base.F64_div(float64(-1), base.F64_mul(c, c))
	goto d
y:
	C = f
	s = R
	t = base.I32_wrap_i64(an)
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	m.StepsLeft = b
	return
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var K, c, e, aL, aM, y, k, L, N, l, z, O, f, n, P, Q int32
	var R, S, T, U, aN, s, h, V, W, X, Y, aO, Z, aa, ab, ac int32
	var ad, t, d, i, o, ae, af, aP, ag, ah, A, ai, B, aj, ak, al int32
	var am, an, j, p, u, ao, ap, aQ, aq, ar, as, C, D, at, au, E int32
	var F, v, q, r, av, aR, aS, aw, ax, G, ay, H, az, I, aA, J int32
	var aB, aC, aD, aE, aF, aG, aH, w, aI, x, aT, aU, aJ, aK, g int32
	if l3 != 0 {
		goto f
	}
	K = 0
g:
	if K == 0 {
		goto h
	}
	c = l2 + l3
	e = l0 + l1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	y = aL
	k = l0 + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(y&255 != 48)|base.B2i32(uint32(e) <= uint32(k)) == 0 {
		goto j
	}
k:
	N = 1
	l = l2 + N
	z = aM
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(z&255 != 48)|base.B2i32(uint32(c) <= uint32(l)) == 0 {
		goto m
	}
n:
	f = k - N
	n = y
	P = z
	Q = l - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = n & 255
	S = R - 9
	T = 0
	if base.B2i32(23 < uint32(S))|base.B2i32(int32(1)<<(uint(S)%32)&8388639 == T) == T {
		goto o
	}
	s = P
	h = Q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = s & 255
	W = V - 9
	X = 0
	if base.B2i32(23 < uint32(W))|base.B2i32(int32(1)<<(uint(W)%32)&8388639 == X) == X {
		goto q
	}
	Z = 48
	aa = 255
	ab = 9
	if base.B2i32(uint32(ab) < uint32((n-Z)&aa))|base.B2i32(uint32(ab) < uint32((s-Z)&aa)) == 0 {
		goto r
	}
	G = n
	ay = f
	H = s
	az = h
s:
	if l4 != 0 {
		goto t
	}
	aC = G
	aD = H
u:
	aE = 255
	aF = aC & aE
	aG = aD & aE
	if uint32(aF) < uint32(aG) {
		goto b
	}
	if uint32(aG) < uint32(aF) {
		goto v
	}
	aH = 1
	w = ay + aH
	aI = base.B2i32(uint32(e) <= uint32(w))
	x = az + aH
	if aI|base.B2i32(uint32(c) <= uint32(x)) == 0 {
		goto w
	}
	aJ = 1
	if uint32(e) <= uint32(w) {
		goto x
	}
	aK = aJ
y:
	g = aK
a:
	m.StepsLeft = a
	return g
f:
	K = l1
	goto g
h:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - base.B2i32(uint32(l1) < uint32(l3))
j:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if uint32((L-48)&255) < 10 {
		y = L
		k = k + 1
		goto i
	}
	goto k
m:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if uint32((O-48)&255) < 10 {
		l = l + 1
		z = O
		goto l
	}
	goto n
b:
	m.StepsLeft = a
	return -1
o:
	U = f + 1
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	f = U
	n = aN
	goto d
q:
	Y = h + 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	s = aO
	h = Y
	goto p
r:
	ac = 48
	if base.B2i32(R == ac)|base.B2i32(V == ac) == 0 {
		goto z
	}
	j = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = j + h
	u = f + j
	ao = base.B2i32(u == e)
	if ao == 0 {
		goto B
	}
C:
	if p == c {
		goto D
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aq = aQ - 58
	if ao|base.B2i32(uint32(aq&255) < 246) != 0 {
		goto E
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if 9 < uint32((ar-48)&255) {
		goto b
	}
	as = ar
F:
	C = 1
	if p == c {
		g = C
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if 9 < uint32((D-48)&255) {
		g = C
		goto a
	}
	at = as & 255
	if uint32(at) < uint32(D) {
		goto b
	}
	if uint32(D) < uint32(at) {
		g = C
		goto a
	}
	j = j + 1
	goto A
e:
	av = base.B2i32(q == e)
	if av|base.B2i32(r == c) == 0 {
		goto G
	}
	aw = 1
	if q == e {
		goto H
	}
	ax = aw
I:
	m.StepsLeft = a
	return ax
D:
	q = f + j
	r = j + h
	goto e
c:
	if v == 0 {
		q = E
		r = F
		goto e
	}
	g = v
	goto a
z:
	ad = 0
	t = ad
	d = ad
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t + h
	o = f + t
	ae = base.B2i32(o == e)
	if ae == 0 {
		goto K
	}
L:
	if i == c {
		goto M
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ag = aP - 58
	if ae|base.B2i32(uint32(ag&255) < 246) != 0 {
		goto N
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if 9 < uint32((ah-48)&255) {
		goto b
	}
	A = ah
O:
	ai = 1
	if i == c {
		g = ai
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if 9 < uint32((B-48)&255) {
		g = ai
		goto a
	}
	if d != 0 {
		goto P
	}
	aj = -1
Q:
	ak = 1
	if uint32(d) <= uint32(ak) {
		goto R
	}
	al = d
S:
	if uint32(B) < uint32(A) {
		goto T
	}
	am = d
U:
	if uint32(A) < uint32(B) {
		goto V
	}
	an = am
W:
	t = t + 1
	d = an
	goto J
M:
	E = o
	F = i
	v = d
	goto c
N:
	if 246 <= uint32(ag&255) {
		goto b
	}
	E = o
	F = i
	v = d
	goto c
K:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if uint32((af-48)&255) < 10 {
		A = af
		goto O
	}
	goto L
P:
	aj = d
	goto Q
R:
	al = ak
	goto S
T:
	am = al
	goto U
V:
	an = aj
	goto W
E:
	if 245 < uint32(aq&255) {
		goto X
	}
	au = 0
Y:
	E = u
	F = p
	v = au
	goto c
B:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if uint32((ap-48)&255) < 10 {
		as = ap
		goto F
	}
	goto C
X:
	au = -1
	goto Y
G:
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	G = aS
	ay = q
	H = aR
	az = r
	goto s
H:
	ax = av&base.B2i32(r == c) - aw
	goto I
t:
	I = G & 255
	if uint32(I-97) < 26 {
		goto Z
	}
	aA = I
aa:
	J = H & 255
	if uint32(J-97) < 26 {
		goto ab
	}
	aB = J
ac:
	aC = aA
	aD = aB
	goto u
Z:
	aA = I & 95
	goto aa
ab:
	aB = J & 95
	goto ac
v:
	m.StepsLeft = a
	return 1
w:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	f = w
	n = aU
	P = aT
	Q = x
	goto d
x:
	aK = aI&base.B2i32(uint32(c) <= uint32(x)) - aJ
	goto y
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, an, ao, n, L, N, ap, d, p, aq, q, O, ar int32
	var r, P, as, at, au, Q, e, s, av, t, R, aw, S, T, ax, ay int32
	var U, f, u, v, az, g, w, aA, aB, aC, aD, aE, aF, V, c, x int32
	var aG, o, aH, aI, h, i, aJ, aK, y, aL, W, z, A, B, X, Y int32
	var Z, C, aa, D, aM, aN, aO, aP, aQ, aR, aS, ab, j, E, aT, ac int32
	var aU, aV, k, l, aW, aX, F, aY, ad, G, H, I, ae, af, ag, J int32
	var ah, K, aZ, a0, ai int32
	var a1, a2, a3, a4 float64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj != 7 {
		goto p
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch al - 2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	am = Fn683(m, l3, 3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch am {
	case 0:
		goto i
	default:
	case 2:
		goto r
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	N = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap != 4 {
		goto s
	}
	e = N
	s = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 0 {
		goto j
	}
	if t == 10 {
		goto u
	}
	S = e
	T = t
v:
	if T != 4 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == ay {
		goto e
	}
j:
	if av&4 != 0 {
		goto w
	}
	U = 24
x:
	e = e + U
	s = s - 1
	goto t
p:
	m.StepsLeft = b - 1
	Fn666(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch az - 4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	c = v
	x = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aH - 4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
h:
	m.StepsLeft = b - 1
	aO = Fn4601(m, l1, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		goto a
	}
c:
	goto e
r:
	m.StepsLeft = b - 1
	Fn666(m, 3, 2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	goto e
s:
	d = N
	p = L
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 0 {
		goto l
	}
	if q == 10 {
		goto F
	}
	r = q
	P = d
G:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as != r {
		goto l
	}
	if uint32(r) < 4 {
		goto k
	}
	m.StepsLeft = b - 1
	at = Fn4607(m, l1, P)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto k
	}
l:
	if aq&4 != 0 {
		goto H
	}
	Q = 24
I:
	d = d + Q
	p = p - 1
	goto E
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	r = ar
	P = O + 8
	goto G
H:
	Q = 16
	goto I
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	T = aw
	goto v
w:
	U = 16
	goto x
z:
	j = v
	E = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ac != 6 {
		goto K
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == l {
		goto g
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if aW <= 57 {
		goto L
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if F != aY {
		goto f
	}
	ad = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = k + ad
	I = l + ad
	ae = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if af == ag {
		goto O
	}
	K = af - ag
m:
	if K != 0 {
		goto f
	}
	goto g
y:
	g = v
	w = u
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch aB {
	case 0:
		goto n
	default:
	case 4:
		goto Q
	}
	m.StepsLeft = b - 1
	aC = Fn4601(m, l1, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		goto e
	}
n:
	if aA&4 != 0 {
		goto R
	}
	V = 24
S:
	g = g + V
	w = w - 1
	goto P
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE != aF {
		goto n
	}
	goto e
R:
	V = 16
	goto S
a:
	if aG&4 != 0 {
		goto T
	}
	ab = 24
U:
	c = c + ab
	x = x - 1
	goto A
V:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != aS {
		goto a
	}
	goto c
W:
	a4 = *(*float64)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(a4, base.F64_convert_i32_s(aQ)) != 0 {
		goto c
	}
	goto a
D:
	if o != 6 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == i {
		goto c
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if aJ <= 57 {
		goto X
	}
Y:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y != aL {
		goto a
	}
	W = 16
	z = 0
	if y == z {
		D = z
		goto o
	}
	A = h + W
	B = i + W
	X = y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Y == Z {
		goto aa
	}
	D = Y - Z
o:
	if D != 0 {
		goto a
	}
	goto c
C:
	switch o - 4 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		goto h
	}
B:
	switch o - 4 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		goto h
	}
ab:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(a3, base.F64_convert_i32_s(aI)) != 0 {
		goto a
	}
	goto c
ac:
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(a1, a2) != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	aM = Fn4630(m, h, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto a
	}
	goto c
X:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if aK < 58 {
		goto ad
	}
	goto Y
aa:
	C = 1
	aa = X - C
	if aa != 0 {
		A = A + C
		B = B + C
		X = aa
		goto Z
	}
	D = z
	goto o
T:
	ab = 16
	goto U
f:
	if aT&4 != 0 {
		goto ae
	}
	ai = 24
af:
	j = j + ai
	E = E - 1
	goto J
K:
	if ac == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aU = Fn4601(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		goto g
	}
	goto f
ag:
	m.StepsLeft = b - 1
	aZ = Fn4630(m, k, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto g
	}
	goto f
L:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if aX < 58 {
		goto ag
	}
	goto M
O:
	J = 1
	ah = ae - J
	if ah != 0 {
		H = H + J
		I = I + J
		ae = ah
		goto N
	}
	K = G
	goto m
ae:
	ai = 16
	goto af
}
func Fn1760(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, n, i, W, o, aM, aN, j, k, X, p, aO, aP int64
	var c, d, Y, Z, z, aQ, aR, q, A, e, aa, aS, ab, aT, aU, aV int32
	var ac, ad, aW, B, r, ae, s, aX, af, aY, aZ, C, a0, a1, ag, ah int32
	var D, E, a2, ai, a3, a4, aj, F, a5, ak, al, a6, am, a7, an, ao int32
	var a8, a9, ba, f, t, G, bb, H, ap, aq, ar, as, at, bc, I, J int32
	var K, g, au, u, bd, av, be, bf, aw, L, bg, bh, bi, bj, v, N int32
	var bk, ax, bl, ay, bm, bn, bo, h, w, O, bp, P, az, aA, aB, aC int32
	var Q, bq, aD, aE, x, R, br, S, bs, bt, aF, T, bu, aG, aH, bv int32
	var aI, bw, aJ, bx, by, bz, y, U, bA, aK, bB, aL int32
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&4 != 0 {
		goto l
	}
	if z&16 != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = aQ + 20
	A = aR
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e != 0 {
		goto n
	}
o:
	q = q + 24
	A = A - 1
	goto m
a:
	m.StepsLeft = b
	return
e:
	V = base.I64_extend_i32_u(d)
	if ac&255 == 0 {
		goto p
	}
	ao = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[56]))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, _consts[57]))
	f = a9
	t = ba
	G = a8 * 12
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if at == bc {
		goto f
	}
	I = 8
	J = at
	K = ao
	g = f
	j = l
	k = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(J)) <= uint64(j) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = au + I
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bd != 0 {
		goto t
	}
	aD = J
	aE = g
	X = k
u:
	I = I + 16
	J = aD
	K = K + 1
	g = aE
	j = j + 1
	k = X
	goto s
l:
	ac = int32(uint32(z) >> 16)
	goto e
d:
	m.StepsLeft = b - 1
	Fn4424(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	ac = aV
	goto e
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto c
	}
	if aa&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto o
v:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b
	return
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == aW {
		goto g
	}
	B = 8
	r = ad
	n = l
	i = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(r)) <= uint64(n) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ae + B
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX != 0 {
		goto x
	}
	ah = r
	W = i
y:
	B = B + 16
	r = ah
	n = n + 1
	i = W
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	D = d - 1
	E = d<<4 - 8
	o = V - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	ai = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, Y, 0, D)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a4 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(ai) != o {
		goto A
	}
B:
	D = D - 1
	E = E - 16
	o = o - 1
	goto z
x:
	if n != i {
		goto C
	}
	ag = r
D:
	ah = ag
	W = i + 1
	goto y
C:
	af = 4
	aY = *(*int32)(unsafe.Add(a, uint32(s-af)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s-8)))
	C = ae + base.I32_wrap_i64(i)<<(uint(af)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = a1
	goto D
A:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = aj + E
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = ai << 4
	al = aj + ak
	aM = *(*int64)(unsafe.Add(a, uint32(al)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	am = F - 8
	aN = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = aM
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = a7 + ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(an))) = aN
	goto B
r:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if c == bb {
		goto E
	}
	ar = f
F:
	as = 12
	f = ar
	t = t + as
	G = G - as
	goto q
E:
	H = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if uint32(H) < uint32(f) {
		goto G
	}
	ap = f
H:
	if uint32(H) < uint32(ao) {
		goto I
	}
	aq = ap
J:
	ar = aq
	goto F
G:
	ap = H
	goto H
I:
	aq = f
	goto J
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	x = d - 1
	R = d<<4 - 8
	p = V - 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	S = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, Y, 0, x)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	if bt != 0 {
		goto a
	}
	if p == base.I64_extend_i32_s(S) {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aF + R
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = S << 4
	aH = aF + aG
	aO = *(*int64)(unsafe.Add(a, uint32(aH)))
	bv = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	aI = T - 8
	aP = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = aO
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bw + aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(aJ))) = aP
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bx == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, _consts[56]))
	bz = *(*int32)(unsafe.Add(a, _consts[57]))
	y = bz
	U = by * 12
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto M
	}
h:
	x = x - 1
	R = R - 16
	p = p - 1
	goto K
t:
	if j == k {
		Q = g
		goto i
	}
	av = 4
	be = *(*int32)(unsafe.Add(a, uint32(u-av)))
	bf = *(*int32)(unsafe.Add(a, uint32(u-8)))
	aw = base.I32_wrap_i64(k)
	L = au + aw<<(uint(av)%32)
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if j != base.I64_extend_i32_s(g) {
		Q = g
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bh != 0 {
		goto N
	}
O:
	bm = *(*int32)(unsafe.Add(a, _consts[56]))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, _consts[57]))
	h = bn
	w = bo
	O = bm * 12
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto Q
	}
	Q = h
i:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = bq
	aE = Q
	X = k + 1
	goto u
N:
	bi = *(*int32)(unsafe.Add(a, _consts[56]))
	bj = *(*int32)(unsafe.Add(a, _consts[57]))
	v = bj
	N = bi * 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if bk != c {
		goto j
	}
	ax = v + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bl != K {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
j:
	ay = 12
	v = v + ay
	N = N - ay
	goto R
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if c == bp {
		goto S
	}
	aB = h
T:
	aC = 12
	h = aB
	w = w + aC
	O = O - aC
	goto P
S:
	P = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(P) < uint32(h) {
		goto U
	}
	az = h
V:
	if uint32(P) < uint32(g+1) {
		goto W
	}
	aA = az
X:
	aB = aA
	goto T
U:
	az = P
	goto V
W:
	aA = h
	goto X
M:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if bA != c {
		goto k
	}
	aK = y + 4
	bB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bB != S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
k:
	aL = 12
	y = y + aL
	U = U - aL
	goto L
}
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.StepsLeft
	a := m.M
	var O, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, i, e, c, b, d int32
	var f, g, h, Q, R, S, T, U, V, W, j, X, Y, v, Z, w int32
	var aa, aL, aM, aN, x, l, ab, ac, ad, ae, af, ag, ah, y, z, n int32
	var ai, A, aO, aP, aQ, aj, B, aR, C, ak, al, aS, aT, aU, D, aV int32
	var aW, E, am, an, ao, ap, aq, ar, as, at, F, au, G, av, aw, ax int32
	var o, ay, H, I, J, K, L, N, az, aA, aB, p, q, r, s, t int32
	var u int32
	if l2 != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = aJ
	e = aE
	c = aH
	b = aI
	d = aK
	f = aF
	g = aG
	h = aD
a:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	switch e {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		y = c
		z = b
		n = h
		goto f
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
		goto a
	}
p:
	O = l1
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aC != 0 {
		goto y
	}
	P = 0
z:
	m.StepsLeft = k
	return P
y:
	P = 4
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	m.StepsLeft = k
	return p
A:
	p = az
	q = 0
	r = aA
	s = b
	t = aB
	u = h
	goto b
g:
	goto A
d:
	e = H
	c = I
	b = J
	f = K
	g = L
	h = N
	goto a
c:
	ay = 0
	p = ay
	q = o
	r = ay
	s = b
	t = f
	u = h
	goto b
h:
	e = 5
	c = av
	b = aw
	d = ax
	goto a
i:
	au = 1
	G = 0
	i = G
	e = G
	c = c - au
	b = b + au
	d = G
	goto a
j:
	F = 1
	av = c - F
	aw = b + F
	ax = d + F
	goto h
k:
	p = 3
	q = at
	r = c
	s = b
	t = f
	u = h
	goto b
l:
	p = 2
	q = ap
	r = aq
	s = ar
	t = 0
	u = as
	goto b
m:
	ao = 1
	e = am
	c = c - ao
	b = b + ao
	d = an
	goto a
n:
	am = aj
	an = d
	goto m
x:
	D = 0
	if uint32(d) <= uint32(i) {
		i = D
		e = D
		d = D
		goto a
	}
	if f == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+i))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aW)
	E = 1
	i = i + E
	e = 6
	f = f - E
	g = g + E
	goto a
w:
	if c == 0 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B|base.B2i32(d != 1) == 0 {
		goto D
	}
E:
	C = 0
	if B == C {
		goto F
	}
G:
	al = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aS) <= uint32(d) {
		i = al
		e = C
		d = al
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if aT != aU {
		e = 6
		goto a
	}
	goto j
v:
	if c == 0 {
		goto H
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aO) <= uint32(d) {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+d))))
	if A != aQ {
		goto o
	}
	am = 5
	an = d + 1
	goto m
f:
	if f == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	ai = 1
	H = 0
	I = y
	J = z
	K = f - ai
	L = g + ai
	N = n
	goto d
e:
	l = x & 255
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		at = e
		goto k
	}
	if 64 < uint32(l) {
		goto J
	}
	ab = -48
K:
	if 96 < uint32(l) {
		goto L
	}
	ac = ab
M:
	ad = ac + l | h<<4
	ae = 1
	af = c - ae
	ag = b + ae
	ah = 2
	if e != ah {
		e = ah
		c = af
		b = ag
		h = ad
		goto a
	}
	y = af
	z = ag
	n = ad
	goto f
u:
	if c == 0 {
		goto N
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = aN
	goto e
t:
	if c == 0 {
		goto O
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(j != 32)&base.B2i32(j != 9) == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	Z = base.B2i32(Y|d == v)
	if base.B2i32(Z == v)|base.B2i32(j != 13) == v {
		goto Q
	}
	aa = 0
	if base.B2i32(Z == aa)|base.B2i32(j != 10) == aa {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aL) <= uint32(d) {
		x = j
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+Y))))
	if j != aM {
		x = j
		goto e
	}
	goto j
s:
	if c == 0 {
		goto R
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 61 {
		goto S
	}
	T = 1
	U = f
	V = g
T:
	W = 1
	H = T
	I = c - W
	J = b + W
	K = U
	L = V
	N = h
	goto d
R:
	Q = 0
	az = Q
	aA = Q
	aB = f
	goto g
S:
	if f != 0 {
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
		S = 1
		T = 0
		U = f - S
		V = g + S
		goto T
	}
	az = 2
	aA = c
	aB = 0
	goto g
O:
	o = 1
	goto c
P:
	X = 1
	H = 4
	I = c - X
	J = b + X
	K = f
	L = g
	N = h
	goto d
Q:
	w = 1
	av = c - w
	aw = b + w
	ax = w
	goto h
N:
	o = 2
	goto c
J:
	ab = -55
	goto K
L:
	ac = -87
	goto M
I:
	ap = 3
	aq = y
	ar = z
	as = n
	goto l
H:
	o = 4
	goto c
o:
	aj = 4
	if A == 32 {
		goto n
	}
	if A != 9 {
		at = aj
		goto k
	}
	goto n
C:
	o = 5
	goto c
D:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aR == 10 {
		goto i
	}
	goto E
F:
	ak = 0
	if d != 0 {
		i = ak
		e = C
		d = ak
		goto a
	}
	goto G
B:
	ap = 6
	aq = c
	ar = b
	as = h
	goto l
}
func Fn1988(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aw, e, Q, ax, B, f, ay, az, l, aA, R, S, C, D, T int32
	var U, aB, aC, V, n, W, o, X, aD, E, Y, F, aE, aF, p, q int32
	var r, s, t, aG, G, H, aH, I, aI, aJ, aK, i, J, u, Z, aa int32
	var ab, ac, ad, aL, aM, ae, aN, af, v, j, d, aO, aP, aQ, aR, w int32
	var ag, k, aS, aT, aU, ah, aV, ai, aW, aj, ak, x, aX, aY, y, aZ int32
	var al, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, c, am, z, ba, K int32
	var bb, an, bc, bd, be, bf, ao, bg, L, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, N, ap, aq, O, ar, as, at, bt, bu, A, bv int32
	var bw, bx, by, g, bz, au, bA, bB, bC, bD, bE, P, bF, bG, bH, av int32
	var bI, bJ, bK int32
	_, _, _, _, _, _, _ = aQ, a4, a8, bi, bl, bp, bI
	h = 0
	aw = m.G0
	e = aw - 32
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q&-2 != 2 {
		goto l
	}
	B = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[58]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 8 {
		goto m
	}
	E = f
n:
	Y = 1
	if E != 0 {
		goto o
	}
	p = Y
	q = 18
	r = h
	s = B
	t = 9
c:
	m.StepsLeft = b - 1
	Fn661(m, t, p, r, q, s)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aH != 7 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(I)+20))
	i = aJ
	J = aK
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto r
	}
	Z = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+Z))))
	if aa != Z {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[59]))
	if ac != ad {
		goto t
	}
	ae = ab
u:
	aN = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	af = int32(int64(u) | int64(int32(1)<<(uint(aN-1)%32)))
v:
	i = i + (aI<<1&8 ^ 24)
	J = J - 1
	u = af
	goto q
l:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		p = 0
		q = h
		r = h
		s = h
		t = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = Y
	q = 0
	r = aF + 16
	s = B
	t = 3
	goto c
e:
	F = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 7 {
		goto p
	}
	p = 2
	q = 6
	r = h
	s = F
	t = 9
	goto c
m:
	if f == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	l = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if l == f {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aA&1 != 0 {
		goto w
	}
	V = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(n == f)
	if n == f {
		o = W
		goto f
	}
	if n != 0 {
		V = n
		goto x
	}
	o = W
f:
	X = o
y:
	if X != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[58]))
	E = aD
	goto n
w:
	R = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if R == 0 {
		goto z
	}
	S = R + 1
	C = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = S - 1
	T = 0
	U = base.B2i32(D != T)
	if D == T {
		o = U
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+288))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+C)))
	if aC != f {
		S = D
		C = C + 4
		goto A
	}
	o = U
	goto f
z:
	X = 0
	goto y
j:
	if v != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn667(m, 2, 8421905, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
d:
	v = 0
	goto j
r:
	v = u
	goto j
s:
	if aa == 0 {
		af = u
		goto v
	}
	goto d
t:
	m.StepsLeft = b - 1
	aL = Fn4616(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = aM
	goto u
B:
	j = G - 8
	m.StepsLeft = b - 1
	d = Fn1960(m, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == -1 {
		goto C
	}
	w = H - 16
	ag = H - 12
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aS&4 != 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = ai + (aW|d)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto g
	}
	x = ak + ai
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if d == aX {
		goto F
	}
G:
	aj = x + 12
	goto E
C:
	aP = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	aQ = Fn498(m, aP, 8472736, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
H:
	if y != 0 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	a8 = Fn707(m, l1, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 0
	am = c - 52
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	z = c - 56
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	if Q != 2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c-32))) = 1
k:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	be = Fn1955(m, bd, d, v, z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	bp = Fn4450(m, bo, d, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-12))) = d
	*(*int32)(unsafe.Add(a, uint32(c-16))) = w
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(c-24))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	N = 0
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	if N < ap {
		goto M
	}
	aq = N
N:
	O = 11219468
	ar = aq + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = ar - 1
	if as == 0 {
		A = N
		goto P
	}
	at = O + 8
	bt = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if bt != bs {
		O = at
		ar = as
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	A = bu
P:
	*(*int32)(unsafe.Add(a, uint32(c-20))) = A
	if A == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if bv == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if bw&65 != 1 {
		goto h
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(H-8))) = uint8(bx)
h:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if by != 10472916 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn1989(m, j)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if au == 0 {
		goto Q
	}
	av = au
R:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	m.StepsLeft = b - 1
	bI = Fn4450(m, av, base.I32_rotl(z, int32(29)), e+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-8))) = g
	goto b
i:
	goto H
g:
	y = 0
	goto i
D:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aT) <= uint32(d) {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ah = aU + d<<4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if aV != 0 {
		y = ah
		goto i
	}
	goto g
F:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aY == 0 {
		y = x
		goto i
	}
	goto G
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	al = aZ - 56
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	a1 = Fn1960(m, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == d {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1963(m, w, al)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto J
S:
	a3 = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	a4 = Fn498(m, a3, 8511506, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
K:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c-32))) = an
	*(*int32)(unsafe.Add(a, uint32(c-36))) = bb
	*(*int32)(unsafe.Add(a, uint32(c-40))) = K
	if an&65280 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
	goto k
L:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	L = bg
U:
	if L == 4 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	bl = Fn498(m, bk, 8488690, L)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
T:
	L = 3
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	bi = Fn498(m, bh, 8511506, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
M:
	aq = ap
	goto N
Q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	if bA&1 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bD = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	P = bD
X:
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = P
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	m.StepsLeft = b - 1
	Fn4405(m, P, 4, 0, bF&1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+136))
	av = bH
	goto R
W:
	m.StepsLeft = b - 1
	bB = Fn4825(m, 44)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	P = bB
	goto X
}
func Fn2086(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a3, c, K, af, a4, y, a5, ag, ah, a6, ai, a7, e, aj, ak int32
	var z, a8, A, a9, B, ba, C, bb, L, j, al, am, an, ao, N, ap int32
	var aq, ar, O, as, at, bc, o, au, av, aw, D, P, bd, be, ax, bf int32
	var bg, ay, az, aA, aB, p, q, r, s, bh, t, bi, bj, bk, bl, aC int32
	var aD, bm, aE, Q, bn, f, aF, aG, E, bo, aH, k, h, i, R, bp int32
	var bq, S, br, bs, F, T, u, bt, G, bu, H, bv, I, bw, U, l int32
	var aI, aJ, aK, aL, V, aM, aN, aO, W, aP, aQ, bx, v, n, w, by int32
	var aR, bz, X, Y, aS, bA, bB, bC, bD, aT, bE, Z, aa, bF, bG, bH int32
	var d, ab, aU, aV, aW, aX, bI, bJ, bK, bL, aY, bM, bN, g, bO, aZ int32
	var J, ac, ad, bP, a0, bQ, a1, a2, ae, bR, bS, bT, bU int32
	_, _ = bA, bC
	x = 0
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(K-4) <= 4294967292 {
		goto l
	}
	y = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 != 6 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai != 0 {
		e = ai
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, 12))
	av = 0
	aw = a7
n:
	D = 0
	if K == 1 {
		t = D
		goto c
	}
	P = l0 - -64
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bd == 4 {
		goto o
	}
	ax = 2
	m.StepsLeft = b - 1
	bf = Fn685(m, P, c+12, ax)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto k
	}
	p = P
	q = D
	r = 9
	s = ax
d:
	m.StepsLeft = b - 1
	Fn661(m, r, s, 0, q, p)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if aw == 0 {
		goto p
	}
	if t != 0 {
		goto q
	}
	aC = 0
r:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 3 <= uint32(aD) {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[65])))
	Q = 0
	bn = m.G0
	f = bn - 4112
	m.G0 = f
	aF = -1
	aG = c + 8
	if aG == Q {
		d = aF
		goto e
	}
	m.StepsLeft = b - 1
	E = Fn3060(m, av+16, aC)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if E == 0 {
		d = aF
		goto e
	}
	aH = 0
	k = Q
	h = aH
	i = aH
	R = Q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bp = Fn3061(m, E, f+15)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto u
	}
	if h == i {
		goto v
	}
	F = k
	T = i
w:
	u = f + 15
	if u&3 == 0 {
		l = u
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bt == 0 {
		goto x
	}
	G = f + 16
	if G&3 == 0 {
		l = G
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bu == 0 {
		v = G
		goto g
	}
	H = f + 17
	if H&3 == 0 {
		l = H
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bv == 0 {
		v = H
		goto g
	}
	I = f + 18
	if I&3 == 0 {
		l = I
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bw == 0 {
		v = I
		goto g
	}
	U = f + 19
	if U&3 != 0 {
		v = U
		goto g
	}
	l = U
f:
	aI = l - 5
	aJ = l - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 4
	aL = aI + aK
	V = aJ + aK
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	aN = -2139062144
	if (16843008-aM|aM)&aN == aN {
		aI = aL
		aJ = V
		goto y
	}
	aO = aL
	W = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 1
	aQ = aO + aP
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bx != 0 {
		aO = aQ
		W = W + aP
		goto z
	}
	v = aQ
g:
	n = v - u
A:
	m.StepsLeft = b - 1
	w = Fn4873(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aR = w + 16
	if n != 0 {
		goto B
	}
C:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(n+aR))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(F+R))) = w
	X = h + 1
	if 10 <= uint32(T) {
		goto D
	}
E:
	Y = F
	aS = X - 1
F:
	m.StepsLeft = b - 1
	bA = Fn3023(m, E, 3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = Y
	aa = aS
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4827(m, Y)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = -1
e:
	m.G0 = f + 4112
	if d < 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aY = Fn4409(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	m.StepsLeft = b - 1
	Fn4415(m, aY)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = bO + aZ<<4
	ac = 0
	ad = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto K
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a2
	ae = d + aZ
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ae
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	bS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bS + (ae - bR)
	if d == a2 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4827(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
l:
	af = 1
	m.StepsLeft = b - 1
	Fn660(m, af, 3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 == 0 {
		p = x
		q = x
		r = af
		s = x
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	aj = 16
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = e + aj
	if z&3 == 0 {
		j = z
		goto h
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a8 == 0 {
		goto L
	}
	A = e + 17
	if A&3 == 0 {
		j = A
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a9 == 0 {
		o = A
		goto i
	}
	B = e + 18
	if B&3 == 0 {
		j = B
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ba == 0 {
		o = B
		goto i
	}
	C = e + 19
	if C&3 == 0 {
		j = C
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bb == 0 {
		o = C
		goto i
	}
	L = e + 20
	if L&3 != 0 {
		o = L
		goto i
	}
	j = L
h:
	al = j - 5
	am = j - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	N = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = N
		goto M
	}
	ar = ao
	O = N
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bc != 0 {
		ar = at
		O = O + as
		goto N
	}
	o = at
i:
	au = o - z
O:
	if ak == au {
		av = e
		aw = ak
		goto n
	}
	p = y
	q = aj
	r = 9
	s = 1
	goto d
m:
	ag = 1
	m.StepsLeft = b - 1
	ah = Fn678(m, y, ag)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ah != 0 {
		e = ah
		goto j
	}
	p = y
	q = 16
	r = 9
	s = ag
	goto d
L:
	au = 0
	goto O
k:
	ay = 3
	if K != ay {
		t = D
		goto c
	}
	az = l0 + 80
	aA = 9
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aB == aA {
		goto P
	}
	if aB == 1 {
		t = D
		goto c
	}
	p = az
	q = 15
	r = aA
	s = ay
	goto d
o:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	goto k
P:
	t = az
	goto c
p:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
q:
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	bk = Fn84(m, t, 8398808, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aC = bk
	goto r
s:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8415848, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	bC = Fn3023(m, E, 3)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	aT = 0
	if base.B2i32(aE == aT)|base.B2i32(h == aT) != 0 {
		d = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn6373(m, k, h, 4, aE)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = h
	goto e
v:
	if i != 0 {
		goto Q
	}
	S = 10
R:
	m.StepsLeft = b - 1
	br = Fn4877(m, k, S, 4, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	F = br
	T = S
	goto w
Q:
	if i < 0 {
		Y = k
		aS = i
		goto F
	}
	S = i << 1
	goto R
x:
	n = 0
	goto A
B:
	base.MemoryCopy(m, aR, u, n)
	goto C
D:
	if X != 0 {
		k = F
		h = X
		i = T
		R = R + 4
		goto t
	}
	goto E
H:
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	Fn4827(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Z = Z + 4
	aa = aa - 1
	goto G
I:
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	if aU == 0 {
		goto S
	}
	aW = aU
T:
	if uint32(ab) <= 76 {
		goto U
	}
	aX = 0
V:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[68]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	m.StepsLeft = b - 1
	bK = Fn6301(m, bI+10453308, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432141, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
S:
	aV = 28076628
	*(*int32)(unsafe.Add(a, _consts[32])) = aV
	aW = aV
	goto T
U:
	aX = ab
	goto V
K:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(bP+ac)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bQ&64 != 0 {
		goto W
	}
	a1 = 262
X:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a1
	J = J + 16
	ac = ac + 4
	ad = ad - 1
	goto J
W:
	a1 = 6
	goto X
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, q, A, B, R, S, C, D, E, r, T, F, G, U, aA int32
	var V, aB, aC, aD, d, aE, W, aF, H, aG, aH, aI, s, aJ, t, aK int32
	var X, u, aL, I, f, Y, Z, aa, ab, J, ac, ad, ae, K, af, ag int32
	var aM, j, g, k, aN, ah, ai, aO, v, aP, w, aQ, aj, x, aR, L int32
	var h, ak, al, am, an, N, ao, ap, aq, O, ar, as, aS, l, i, n int32
	var aT, at, aU, o, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, au int32
	var a5, av, a6, a7, a8, a9, ba, bb, bc, bd, be, p, bf, bg, aw, bh int32
	var y, bi, bj, P, bk, ax, bl, bm, bn, bo, ay, bp, z, bq, br, bs int32
	var bt, bu, bv, bw, bx, Q int32
	var by, bz int64
	az = m.G0
	c = az - 112
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if A == 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(B == 0)|base.B2i32(B != R) != 0 {
		F = B
		G = R
		goto g
	}
	S = 1
	C = l1 + S
	D = A + S
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if r == 0 {
		F = r
		G = E
		goto g
	}
	T = 1
	if r == E {
		C = C + T
		D = D + T
		goto n
	}
	F = r
	G = E
g:
	if F-G != 0 {
		goto f
	}
	U = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 38, 8502924, U)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = U
h:
	m.G0 = c + 112
	m.StepsLeft = b
	return Q
f:
	*(*int32)(unsafe.Add(a, _consts[69])) = l1
	V = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aB|base.B2i32(l3&128 == 0) != 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aC&1 != 0 {
		goto i
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(aD)
i:
	m.StepsLeft = b - 1
	d = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	W = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
	H = d + 8
	m.StepsLeft = b - 1
	Fn2118(m, q, l5, H)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aH != 0 {
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
q:
	m.StepsLeft = b - 1
	Fn4547(m, H)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	m.StepsLeft = b - 1
	Fn77(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		Q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return 0
o:
	if l1&3 == 0 {
		f = l1
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aI == 0 {
		goto r
	}
	s = l1 + 1
	if s&3 == 0 {
		f = s
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		j = s
		goto c
	}
	t = l1 + 2
	if t&3 == 0 {
		f = t
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		j = t
		goto c
	}
	X = 3
	u = l1 + X
	if u&X == 0 {
		f = u
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aL == 0 {
		j = u
		goto c
	}
	I = l1 + 4
	if I&3 != 0 {
		j = I
		goto c
	}
	f = I
b:
	Y = f - 5
	Z = f - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	J = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = J
		goto s
	}
	ae = ab
	K = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aM != 0 {
		ae = ag
		K = K + af
		goto t
	}
	j = ag
c:
	g = j - l1
u:
	m.StepsLeft = b - 1
	k = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ah = k + 16
	if g != 0 {
		goto v
	}
w:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(g+ah))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if l2&3 == ai {
		h = l2
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aO == 0 {
		goto x
	}
	v = l2 + 1
	if v&3 == 0 {
		h = v
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == 0 {
		l = v
		goto e
	}
	w = l2 + 2
	if w&3 == 0 {
		h = w
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aQ == 0 {
		l = w
		goto e
	}
	aj = 3
	x = l2 + aj
	if x&aj == 0 {
		h = x
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aR == 0 {
		l = x
		goto e
	}
	L = l2 + 4
	if L&3 != 0 {
		l = L
		goto e
	}
	h = L
d:
	ak = h - 5
	al = h - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 4
	an = ak + am
	N = al + am
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = N
		goto y
	}
	aq = an
	O = N
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = aq + ar
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aS != 0 {
		aq = as
		O = O + ar
		goto z
	}
	l = as
e:
	i = l - l2
A:
	m.StepsLeft = b - 1
	n = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	at = n + 16
	if i != 0 {
		goto B
	}
C:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(i+at))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	m.StepsLeft = b - 1
	o = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aW
	by = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = o
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(aY)
	bz = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz
	aZ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	a1 = Fn3109(m, a0, e, c+96, 4, c+32)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a3&64 != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	au = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	av = c + 80
	m.StepsLeft = b - 1
	Fn4547(m, c+48)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a1 == -1 {
		goto D
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bc == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bd = Fn4584(m, c+96)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo + ay
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 78, 8509188, c+ay)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = 0
l:
	m.StepsLeft = b - 1
	Fn4547(m, c+96)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, av)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	if z != 0 {
		Q = z
		goto h
	}
	goto q
r:
	g = 0
	goto u
v:
	base.MemoryCopy(m, ah, l1, g)
	goto w
x:
	i = 0
	goto A
B:
	base.MemoryCopy(m, at, l2, i)
	goto C
k:
	m.StepsLeft = b - 1
	Fn4547(m, av)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto p
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 16
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 39, 8502990, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto k
E:
	m.StepsLeft = b - 1
	p = Fn3021(m, 9230104, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if base.B2i32(l4 == 0)|base.B2i32(bg != 10) != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if bh != 6 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bi&64 == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = P
	if ax&65280 == 0 {
		z = p
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
	z = p
	goto l
F:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bj + 1
	goto G
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, b, c, g, l, n, o, P, p, q, Q, R, r, s, t, S int32
	var u, T, U, v, w, x, y, V, z, A, W, X, B, Y, Z, C int32
	var D, aa, E, F, ab, ac, f, h, G, ad, i, j, ae, af, ag, H int32
	var I, J, K, L, N, ah, O, ai, aj, ak, d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = l3
	c = 0
	g = k
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	switch g {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		goto b
	}
	if b == 8722 {
		goto i
	}
	h = b
j:
	G = h - 65377
	if uint32(G) <= 62 {
		goto k
	}
	i = h
l:
	m.StepsLeft = e - 1
	j = Fn6446(m, i, -127570, 11193424, 65510, 63785, 11151616, 40865, -16416, 11141504, 8207, -334, 11139616, 939, 167, 13261)
	a = m.M
	e = m.StepsLeft
	if j == 65535 {
		goto d
	}
	if g != 2 {
		goto m
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + J
	K = 94
	L = base.I32_div_u_s(j&65535, K)
	N = 33
	ah = L + N
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + J
	ai = j - L*K + N
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ai)
	d = c + 2
a:
	m.StepsLeft = e
	return base.I32_extend8_s(d)
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak - base.I32_extend8_s(c)
	d = 255
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj - base.I32_extend8_s(c)
	d = 254
	goto a
h:
	if uint32(b) <= 127 {
		goto n
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(aa+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	E = c + 4
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 165 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 2118789147
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 4
	d = E
	goto a
g:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto p
	}
	r = 0
q:
	if r != 0 {
		goto d
	}
	if uint32(b) <= 127 {
		goto r
	}
	if b != 8254 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + A
	W = 126
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(W)
	d = c + A
	goto a
f:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto t
	}
	l = 0
u:
	if l != 0 {
		goto d
	}
	if uint32(b) <= 127 {
		goto v
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(P+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	p = c + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 165 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2118789147
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 4
	d = p
	goto a
t:
	l = base.B2i32(uint32(b) <= 27)
	goto u
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + o
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	d = c + o
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1548363803
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + 4
	d = p
	goto a
p:
	r = base.B2i32(uint32(b) <= 27)
	goto q
r:
	if base.B2i32(b == 92)|base.B2i32(b == 126) == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(S+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(U)
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + w
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(b)
	d = c + w
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + t
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	d = c + t
	goto a
s:
	if b != 165 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + y
	V = 92
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(V)
	d = c + y
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(X+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(Z)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + D
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(b)
	d = c + D
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = 1548363803
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 4
	d = E
	goto a
i:
	h = 65293
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[78])))
	i = ad
	goto l
m:
	if uint32(l2) < uint32(f+3) {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ae)
	af = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + H
	I = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	b = i
	c = c + H
	g = I
	goto e
}
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, o, p, Z, e, q, aa, r, s, t, u, ab, ac, ad, ae, v int32
	var af, ag, ah, w, x, f, d, y, c, ai, aj, g, h, z, ak, A int32
	var al, B, C, D, am, an, ao, E, F, G, i, H, I, ap, J, K int32
	var L, N, aq, ar, as, j, at, O, au, P, Q, R, S, av, aw, ax int32
	var k, ay, T, az, U, V, W, X, aA, aB, aC, Y, aD, l int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o != 0 {
		goto g
	}
h:
	w = n
	x = 0
i:
	f = x
	d = w
	y = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.I32_extend8_s(G)
	H = G - 65
	if 190 <= uint32(H) {
		goto j
	}
	j = y&255*190 + H - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if 23750 <= uint32(j) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k == 2097151 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+Y<<2))) = k
d:
	f = 0
	goto f
e:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 15
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ae) {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag) <= uint32(af) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = ah
	x = 1
	goto i
g:
	p = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if Z != p {
		goto m
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == e {
		l = p
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(r+s) {
		goto o
	}
	u = r << 2
	if u != 0 {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	goto h
o:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(t)
	goto a
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+s<<2, q, u)
	goto q
n:
	v = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v
	l = v
	goto e
r:
	m.StepsLeft = b
	return 1
b:
	goto r
s:
	f = 1
	d = E
	y = h
	goto f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c) {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		l = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto u
	}
	if uint32((h+1)&255) <= 129 {
		goto v
	}
	E = c + 1
	if E != l2 {
		goto s
	}
	F = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	m.StepsLeft = b
	return F
t:
	m.StepsLeft = b
	return 0
u:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ak+z<<2))) = g
	goto c
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(al) < uint32(B+C) {
		goto w
	}
	D = B << 2
	if D != 0 {
		goto x
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an + ao
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
x:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, am+C<<2, A, D)
	goto y
j:
	if 0 <= i {
		goto z
	}
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ap) < uint32(J+K) {
		goto B
	}
	N = J << 2
	if N != 0 {
		goto C
	}
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto A
B:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(L)
	goto a
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+K<<2, I, N)
	goto D
k:
	if 0 <= i {
		goto E
	}
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(P+Q) {
		goto G
	}
	S = P << 2
	if S != 0 {
		goto H
	}
I:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto d
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at - 1
	goto F
G:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(R)
	goto a
H:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+Q<<2, O, S)
	goto I
l:
	if 0 <= i {
		goto J
	}
K:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(az) < uint32(U+V) {
		goto L
	}
	X = U << 2
	if X != 0 {
		goto M
	}
N:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto d
J:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay - 1
	goto K
L:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(W)
	goto a
M:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+V<<2, T, X)
	goto N
}
func Fn2540(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, af, c, q, B, r, e, s, C, D, j, E, F, ag, t, g int32
	var G, H, f, ah, k, d, u, ai, v, aj, I, ak, al, am, l, w int32
	var an, ao, J, ap, aq, h, K, L, ar, as, x, N, O, at, P, au int32
	var av, aw, i, Q, R, S, ax, T, ay, az, U, aA, y, V, W, aB int32
	var aC, z, aD, X, aE, aF, Y, aG, Z, aH, aI, aJ, n, aa, ab, ac int32
	var aK, ad, aL, aM, ae, aN, A, aO, o int32
	_, _, _ = al, au, aI
	p = 0
	af = m.G0
	c = af - 96
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == p {
		o = p
		goto b
	}
	B = l0 + 16
	r = B + q
	e = B
	s = q + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(e) {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(13 < uint32(C))|base.B2i32(int32(1)<<(uint(C)%32)&9728 == 0) != 0 {
		goto d
	}
	D = 1
	e = e + D
	s = s - D
	goto i
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return o
j:
	j = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(r) {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ag != 91 {
		o = p
		goto b
	}
	t = s
	g = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(e) {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(13 < uint32(G))|base.B2i32(int32(1)<<(uint(G)%32)&9728 == 0) != 0 {
		goto e
	}
	H = 1
	t = t - H
	g = g - H
	goto m
d:
	goto j
c:
	m.StepsLeft = b - 1
	Fn4547(m, A)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = -1
	goto b
n:
	m.StepsLeft = b - 1
	Z = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	aI = Fn2539(m, Z, 3, 8593637, c+48)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8399633
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n != 0 {
		goto o
	}
	aa = 8593637
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	if n != 0 {
		goto q
	}
	ab = 8593637
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if n != 0 {
		goto s
	}
	ac = 8593637
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	ad = Fn519(m, aK, 0, 8428809, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ae = c + 80
	m.StepsLeft = b - 1
	Fn769(m, aM, ad, 8418480, 6, ae)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	A = ae
	goto c
f:
	goto n
u:
	if E == 92 {
		goto f
	}
	j = j + 1
	goto k
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = E - 35
	if base.B2i32(28 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&268439553 == 0) != 0 {
		goto u
	}
	goto f
v:
	m.StepsLeft = b - 1
	f = Fn4873(m, t)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = e
	d = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(k) {
		goto x
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if int32(1)<<(uint(y)%32)&9728 != 0 {
		goto y
	}
	V = 0
z:
	if V == 0 {
		goto A
	}
	W = d
B:
	k = k + 1
	d = W
	goto w
e:
	goto v
a:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	aB = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8399633
	z = 8593637
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	aD = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	X = Fn519(m, aD, 0, 8428809, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = c + 80
	m.StepsLeft = b - 1
	Fn769(m, aF, X, 8418480, 6, Y)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = Y
	goto c
x:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(u)
	ai = m.G0
	v = ai - 32
	m.G0 = v
	if d == u {
		goto D
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj != 91 {
		l = f
		w = d
		goto g
	}
	I = f + d - 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ak != 93 {
		goto E
	}
	l = f + 1
	w = d - 2
g:
	m.StepsLeft = b - 1
	an = Fn2524(m, l, l+w, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = an
F:
	if v == 11289968 {
		goto G
	}
H:
	m.G0 = v + 32
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J == 0 {
		o = u
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[83]))
	if h == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K != 0 {
		goto I
	}
	x = 0
J:
	if x == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	O = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	if N != 29 {
		goto K
	}
	i = P
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8399633
	if i != 0 {
		goto M
	}
	Q = 8593637
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
	if i != 0 {
		goto O
	}
	R = 8593637
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	if i != 0 {
		goto Q
	}
	S = 8593637
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	ax = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	T = Fn519(m, ax, 0, 8428809, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)+16))
	U = c + 80
	m.StepsLeft = b - 1
	Fn769(m, az, T, 8418480, 6, U)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = U
	goto c
h:
	goto C
D:
	l = f
	w = 0
	goto g
E:
	m.StepsLeft = b - 1
	al = Fn2506(m, I, 9)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 12
	goto F
G:
	m.StepsLeft = b - 1
	Fn2497(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto H
I:
	L = K - 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = ar + as*L
	goto J
K:
	m.StepsLeft = b - 1
	au = Fn2539(m, O, N, 8593637, c+76)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = aw
	goto L
M:
	Q = 8573268
	goto N
O:
	R = i
	goto P
Q:
	S = 8573162
	goto R
y:
	V = base.B2i32(uint32(y) <= 13)
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(y)
	W = d + 1
	goto B
o:
	aa = 8573268
	goto p
q:
	ab = n
	goto r
s:
	ac = 8573162
	goto t
}
func Fn2704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, e, g, ai, k, aj, l, B, n, d, C, h, D, ak int32
	var E, F, G, al, am, an, ao, o, H, p, ap, q, aq, ar, I, as int32
	var J, K, L, at, r, N, s, au, t, av, aw, O, ax, P, Q, R int32
	var ay, az, i, u, S, v, aA, w, aB, aC, T, aD, U, V, W, aE int32
	var x, X, y, aF, z, aG, aH, Y, aI, Z, aa, ab, aJ, aK, f, ac int32
	var ad, aL, ae, A, aM, aN, aO, aP, af, j, aQ, aR int32
	_, _, _, _ = aq, av, aB, aG
	ag = m.G0
	c = ag - 96
	m.G0 = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ah - 6 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac == 10 {
		goto i
	}
	ae = l2
	A = ac
j:
	switch A {
	case 0:
		af = 8463158
		goto e
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	aP = Fn656(m, A)
	a = m.M
	b = m.StepsLeft
	j = aP
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4373(m, 8457018, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2705(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == e {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g+16))))
	k = base.I32_extend8_s(ai)
	if base.B2i32(k < 33)|base.B2i32(k == 58)|base.B2i32(k&255 == 127) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	m.StepsLeft = b - 1
	Fn4375(m, 8418894, c+80)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = l + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(n) {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto s
	}
	q = e
t:
	m.StepsLeft = b - 1
	aq = Fn4905(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = as
	K = q
	L = I
u:
	if e != 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = K
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = N + 2
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(au) {
		P = N
		Q = r
		R = s
		goto y
	}
	t = s
z:
	m.StepsLeft = b - 1
	av = Fn4905(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = ax
	Q = O
	R = t
y:
	ay = 8250
	*(*uint16)(unsafe.Add(a, uint32(P+Q)+16)) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = R
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto A
	}
	w = i
B:
	m.StepsLeft = b - 1
	aB = Fn4905(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aD
	V = T
	W = w
C:
	if i != 0 {
		goto D
	}
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = W
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = X + 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(aF) {
		Z = X
		aa = x
		ab = y
		goto G
	}
	z = y
H:
	m.StepsLeft = b - 1
	aG = Fn4905(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = aI
	aa = Y
	ab = z
G:
	aJ = 2573
	*(*uint16)(unsafe.Add(a, uint32(Z+aa)+16)) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ab
	goto b
p:
	g = g + 1
	goto n
a:
	m.StepsLeft = b
	return
c:
	d = d + f
	goto q
r:
	C = 1
	h = d + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch D - 10 {
	case 0:
		goto I
	case 1, 2:
		f = C
		goto c
	case 3:
		goto J
	default:
	}
	if D != 0 {
		f = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	m.StepsLeft = b - 1
	Fn4375(m, 8441640, c - -64)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn4375(m, 8441780, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn4375(m, 8441571, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
I:
	if 2 <= uint32(n-d) {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	m.StepsLeft = b - 1
	Fn4375(m, 8441711, c+48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
J:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ak != 10 {
		goto K
	}
	if uint32(n-d) < 3 {
		goto f
	}
	E = 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if F == 32 {
		f = E
		goto c
	}
	if F != 9 {
		goto f
	}
	f = E
	goto c
L:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(G == 9)|base.B2i32(G == 32) != 0 {
		f = 2
		goto c
	}
	goto M
s:
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = H + e
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ap) {
		J = H
		K = p
		L = o
		goto u
	}
	q = p
	goto t
v:
	base.MemoryCopy(m, J+L+16, l1+16, e)
	goto w
x:
	t = 2
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = S + i
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(aA) {
		U = S
		V = u
		W = v
		goto C
	}
	w = v
	goto B
D:
	base.MemoryCopy(m, U+V+16, B, i)
	goto E
F:
	z = 2
	goto H
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	ae = ad + 8
	A = aL
	goto j
e:
	j = af
	goto d
l:
	af = 8477279
	goto e
k:
	j = 8481381
	goto d
m:
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	j = aO + 16
	goto d
}
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, h, v, w, d, i, l, x, y, f, n, j, z, o, A int32
	var e, p, q, r, B, s, k, C, D, E, F, t, g, G, H int32
	u = m.G0
	c = u - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = w
	i = v
	l = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x&4 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = y
	n = d + 24
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 0 {
		goto h
	}
i:
	d = n
	i = i - 1
	l = f
	goto e
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	goto j
f:
	f = l
	n = d + 16
	goto g
h:
	if f != 0 {
		goto k
	}
	if j == 10 {
		goto l
	}
	e = d
	p = j
m:
	if p != 6 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2704(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn4373(m, 8498639, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
l:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	e = o + 8
	p = A
	goto m
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto o
	}
	s = e
	k = q
p:
	switch k {
	case 0:
		t = 8463158
		goto d
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	F = Fn656(m, k)
	a = m.M
	b = m.StepsLeft
	g = F
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4373(m, 8497360, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = B
	goto p
d:
	g = t
	goto b
r:
	t = 8477279
	goto d
q:
	g = 8481381
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = E + 16
	goto b
}
func Fn2761(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, N, O, aq, P, Q, R, S, T, U, V, W, ar, i, as int32
	var at, au, X, c, k, av, aw, f, Y, ax, ay, g, az, d, j, Z int32
	var l, n, o, p, aA, aB, aa, ab, q, aC, aD, ac, r, s, t, u int32
	var aE, aF, ad, ae, v, aG, w, af, x, y, z, A, aH, aI, ag, ah int32
	var B, aJ, aK, aL, ai, aj, C, D, E, F, aM, aN, ak, al, G, am int32
	var H, I, J, K, aO, aP, an, ao, L, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, ap int32
	var bk, bl, bm, bn int64
	_, _, _ = bc, be, bf
	h = m.G0
	e = h + -64
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(N) {
		goto n
	}
	if N == 0 {
		goto f
	}
	Q = l0 + 48
	R = 7
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == R {
		goto o
	}
	if S == 1 {
		goto f
	}
	T = 9
	U = Q
	V = R
	W = 1
p:
	m.StepsLeft = b - 1
	Fn661(m, T, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
q:
	m.G0 = e - -64
	m.StepsLeft = b
	return
b:
	ap = 0
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(ap)
	base.MemoryFill(m, int32(11203668), ap, int32(40))
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	m.StepsLeft = b - 1
	Fn4375(m, 8404933, h+-48)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
e:
	aX = *(*int32)(unsafe.Add(a, _consts[85]))
	if aX == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1324(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a1 == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[87]))
	bk = *(*int64)(unsafe.Add(a, _consts[88]))
	bl = *(*int64)(unsafe.Add(a, _consts[89]))
	a6 = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	a7 = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 775
	*(*int32)(unsafe.Add(a, _consts[87])) = a7
	m.StepsLeft = b - 1
	a9 = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 775
	*(*int32)(unsafe.Add(a, _consts[89])) = a9
	m.StepsLeft = b - 1
	Fn1323(m, 11299048)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 11299136
	bd = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a6
	be = 11299128
	bm = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, _consts[89])) = bl
	bf = 11299048
	bn = *(*int64)(unsafe.Add(a, _consts[87]))
	bg = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[88])) = bk
	*(*int32)(unsafe.Add(a, _consts[87])) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bg
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bm
	m.StepsLeft = b - 1
	bh = Fn4411(m, h+-16, h+-32)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	goto b
f:
	aW = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(aW)
	goto e
o:
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(as)
	if i == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+20))
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	X = 0
	c = au
	k = at
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if av&4 != 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aw
	Y = c + 24
v:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ax == 0 {
		goto d
	}
	if f == 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto x
	}
	d = f + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch j - 77 {
	case 0:
		goto g
	case 1, 2:
		goto c
	case 3:
		goto h
	default:
	}
	switch j - 109 {
	case 0:
		goto g
	case 1, 2:
		goto c
	case 3:
		goto h
	default:
	}
	if base.B2i32(j != 85)&base.B2i32(j != 117)|base.B2i32(g != 19) != 0 {
		goto c
	}
	Z = 8475794
	if d == Z {
		goto y
	}
	l = d
	n = Z
	o = 19
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto A
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[17]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[17]))))
	if aa == ab {
		l = l + p
		n = n + p
		o = o - p
		goto z
	}
	q = aa - ab
i:
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn2762(m, c, 4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != -1 {
		goto d
	}
	goto b
n:
	O = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, O)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		P = 0
		T = O
		U = P
		V = 0
		W = P
		goto p
	}
a:
	m.StepsLeft = b
	return
u:
	f = X
	Y = c + 16
	goto v
d:
	X = f
	c = Y
	k = k - 1
	goto t
w:
	m.StepsLeft = b - 1
	Fn4375(m, 8404808, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn4375(m, 8404849, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	aU = Fn2762(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		goto b
	}
	goto d
C:
	m.StepsLeft = b - 1
	aS = Fn2762(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	goto d
h:
	if g != 13 {
		goto c
	}
	am = 8475827
	if d == am {
		goto D
	}
	H = d
	I = am
	J = 13
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto F
	}
	K = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[17]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[17]))))
	if an == ao {
		H = H + K
		I = I + K
		J = J - K
		goto E
	}
	L = an - ao
j:
	if L != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn2762(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto d
	}
	goto b
g:
	if g == 16 {
		goto G
	}
	w = g
H:
	if w == 14 {
		goto I
	}
	ai = w
J:
	if ai != 24 {
		goto c
	}
	aj = 8414463
	if d == aj {
		goto K
	}
	C = d
	D = aj
	E = 24
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto M
	}
	F = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[17]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[17]))))
	if ak == al {
		C = C + F
		D = D + F
		E = E - F
		goto L
	}
	G = ak - al
k:
	if G == 0 {
		goto C
	}
	goto c
y:
	q = 0
	goto i
A:
	q = 0
	goto i
G:
	ac = 8427767
	if d == ac {
		goto N
	}
	r = d
	s = ac
	t = 16
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto P
	}
	u = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[17]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[17]))))
	if ad == ae {
		r = r + u
		s = s + u
		t = t - u
		goto O
	}
	v = ad - ae
l:
	if v == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = aG
	goto H
N:
	v = 0
	goto l
P:
	v = 0
	goto l
I:
	af = 8420116
	if d == af {
		goto Q
	}
	x = d
	y = af
	z = 14
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto S
	}
	A = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[17]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[17]))))
	if ag == ah {
		x = x + A
		y = y + A
		z = z - A
		goto R
	}
	B = ag - ah
m:
	if B == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = aL
	goto J
Q:
	B = 0
	goto m
S:
	B = 0
	goto m
T:
	m.StepsLeft = b - 1
	aJ = Fn2762(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto d
	}
	goto b
K:
	G = 0
	goto k
M:
	G = 0
	goto k
D:
	L = 0
	goto j
F:
	L = 0
	goto j
r:
	aY = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn4371(m, aY, 8483177, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
s:
	a2 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn4371(m, a3, 8502295, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2789(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, c, i, A, aa, B, ab, ac, l, ad, ae, af, ag, C, D int32
	var E, F, n, o, ah, G, ai, p, q, r, s, aj, H, I, ak, J int32
	var t, u, al, am, d, v, j, K, w, L, an, N, ao, ap, aq, ar int32
	var as, O, e, at, g, au, av, aw, P, ax, Q, x, ay, az, aA, R int32
	var aB, S, aC, T, U, aD, aE, h, aF, aG, V, aH, aI int32
	var y, aJ, z, k float64
	var W, X, Y int64
	f = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto l
	}
	B = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 9 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if C != 0 {
		goto o
	}
	D = 14
p:
	E = 1
	if C != 0 {
		goto q
	}
	F = 9
r:
	p = F
	q = B
	r = D
	s = E
d:
	m.StepsLeft = b - 1
	Fn661(m, p, s, 0, r, q)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8478572, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
e:
	if base.F64_lt(k, float64(0)) != 0 {
		u = 0
		goto f
	}
	if base.F64_ge(k, float64(1.844674407370955e+13)) != 0 {
		u = 0
		goto f
	}
	W = base.I64_trunc_sat_f64_u(base.F64_mul(k, float64(1e+06)))
	X = 1000000
	Y = base.I64_div_u_s(W, X)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W - Y*X
	u = c + 24
f:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = m.G0
	d = am - 80
	m.G0 = d
	v = 0
	base.MemoryFill(m, d+12, v, int32(68))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	if t != 0 {
		goto t
	}
	j = v
u:
	if j != 0 {
		goto v
	}
	K = v
w:
	w = c + 16
	if w != 0 {
		goto x
	}
	L = 0
y:
	an = K | L
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
	m.StepsLeft = b - 1
	N = Fn3032(m, n, 7, 0, d+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if N == 0 {
		goto z
	}
	O = N
A:
	m.G0 = d + 80
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if O != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if at == 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if au != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4548(m, g+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ax&64 != 0 {
		goto C
	}
	Q = 262
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x)+64)))
	aA = az | 16
	*(*uint16)(unsafe.Add(a, uint32(x)+64)) = uint16(aA)
E:
	m.StepsLeft = b - 1
	Fn2956(m, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aF&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		goto s
	}
	if i == 3 {
		goto F
	}
	J = 0
G:
	t = J
	k = z
	goto e
H:
	aJ = *(*float64)(unsafe.Add(a, uint32(o)))
	z = aJ
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, _consts[93]))
	t = I
	k = base.F64_convert_i32_s(ak)
	goto e
I:
	if i == 3 {
		goto J
	}
	H = 0
K:
	I = H
	goto j
l:
	A = 1
	m.StepsLeft = b - 1
	Fn660(m, A, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		p = A
		q = f
		r = f
		s = f
		goto d
	}
a:
	m.StepsLeft = b
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if i == 1 {
		I = 0
		goto j
	}
	o = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 1 {
	case 0:
		goto I
	default:
	case 4:
		goto H
	}
	G = 2
	m.StepsLeft = b - 1
	y = Fn688(m, o, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if base.F64_eq(y, y) != 0 {
		z = y
		goto i
	}
	p = 9
	q = o
	r = 21
	s = G
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, _consts[94]))
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ac == ad {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[95]))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ae == af {
		goto k
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	D = 0
	goto p
q:
	F = E
	goto r
J:
	H = l0 + 80
	goto K
F:
	J = l0 + 80
	goto G
t:
	j = c + 44
	goto u
v:
	K = 2
	goto w
x:
	L = 4
	goto y
z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ap
	if j != 0 {
		goto L
	}
M:
	if w != 0 {
		goto N
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)+72))
	O = as
	goto A
L:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	goto O
g:
	if e == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	S = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto c
	}
	if R&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != 0 {
		goto Q
	}
	U = 8436672
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	m.StepsLeft = b - 1
	Fn2961(m, n, 0, 2, 1, 12, 8431844, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto E
B:
	m.StepsLeft = b - 1
	Fn761(m, g, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
C:
	Q = 6
	goto D
P:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
Q:
	U = T + 16
	goto R
}
func Fn2954(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, s, g, aN, aO, k, aP, aQ, W, X, aR, e, Y, Z, aa int32
	var aS, aT, ab, aU, aV, aW, l, aX, ac, t, n, aY, ad, ae, H, I int32
	var af, ag, aZ, a0, ah, u, ai, v, aj, a1, ak, al, am, an, a2, d int32
	var ao, ap, a3, a4, aq, a5, a6, a7, o, a8, ar, w, p, a9, as, at int32
	var J, K, au, av, ba, bb, aw, x, ax, y, ay, bc, az, L, bd, be int32
	var z, f, h, i, j, bf, bg, aA, bh, aB, bi, aC, bj, bk, A, bl int32
	var aD, aE, bm, bn, N, bo, aF, bp, bq, B, br, aG, aH, C, bs, aI int32
	var aJ, aK, D, aL, E, O, P, Q, q, R, F, S, c, r, T, bt int32
	var bu, G, bv, bw, bx, by, bz, bA, aM int32
	_, _, _, _, _ = aN, bi, bo, bw, by
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[96]))
	if V != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	if s == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aN = 11291772
	aO = *(*int32)(unsafe.Add(a, _consts[98]))
	k = aO - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = k
	aP = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(aP) < uint32(k) {
		goto o
	}
	W = 0
p:
	X = W
q:
	*(*int32)(unsafe.Add(a, _consts[97])) = X
	if g == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[100]))
	if l0 != 0 {
		goto r
	}
	e = aR
s:
	if e == 0 {
		goto t
	}
	Z = 8461762
	aa = 8491990
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aT = Fn6393(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn4402(m, aS, Z, aT)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	aV = Fn6393(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aW = Fn4402(m, aU, aa, aV)
	a = m.M
	b = m.StepsLeft
	l = aW
v:
	if l == 0 {
		d = U
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aX != 8 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	if t != n {
		goto w
	}
	ak = ac
x:
	al = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	if al == 3 {
		goto y
	}
	am = base.B2i32(al == 2)
z:
	d = am
h:
	ao = 8461762
	ap = 8482320
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	a4 = Fn6393(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn4402(m, a3, ao, a4)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	a6 = Fn6393(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn4402(m, a5, ap, a6)
	a = m.M
	b = m.StepsLeft
	o = a7
B:
	if o != 0 {
		goto C
	}
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
d:
	f = d
	h = z
	i = base.B2i32(d == 0)
b:
	j = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if bf != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bg
	goto D
n:
	*(*int32)(unsafe.Add(a, _consts[96])) = V - 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
o:
	if !(uint32(k) <= 8) {
		aQ = *(*int32)(unsafe.Add(a, _consts[102]))
		W = aQ + k*12 - 108
		goto p
	}
	X = k*12 + 11291780
	goto q
r:
	e = l0
	goto s
t:
	Y = 1
	f = U
	h = Y
	i = Y
	goto b
u:
	l = 0
	goto v
i:
	an = 0
	m.StepsLeft = b - 1
	Fn4373(m, 8493050, an)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = an
	goto h
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if aY&1 != 0 {
		goto E
	}
	ah = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(u == n)
	if u == n {
		v = ai
		goto e
	}
	if u != 0 {
		ah = u
		goto F
	}
	v = ai
e:
	aj = v
G:
	if aj == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = a1
	goto x
E:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ad == 0 {
		goto H
	}
	ae = ad + 1
	H = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ae - 1
	af = 0
	ag = base.B2i32(I != af)
	if I == af {
		v = ag
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+288))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+H)))
	if a0 != n {
		ae = I
		H = H + 4
		goto I
	}
	v = ag
	goto e
H:
	aj = 0
	goto G
y:
	am = 2
	goto z
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn4373(m, 8482332, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
	goto d
J:
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
	goto d
K:
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
	goto d
A:
	o = 0
	goto B
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if a8 != 8 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	if w != p {
		goto L
	}
	az = ar
M:
	L = 1
	bd = *(*int32)(unsafe.Add(a, uint32(az-8)))
	switch bd - L {
	case 0:
		goto K
	case 1:
		f = d
		h = L
		i = L
		goto b
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	default:
		goto J
	}
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if a9&1 != 0 {
		goto Q
	}
	aw = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(x == p)
	if x == p {
		y = ax
		goto f
	}
	if x != 0 {
		aw = x
		goto R
	}
	y = ax
f:
	ay = y
S:
	if ay == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bc
	goto M
Q:
	as = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if as == 0 {
		goto T
	}
	at = as + 1
	J = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = at - 1
	au = 0
	av = base.B2i32(K != au)
	if K == au {
		y = av
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+288))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+J)))
	if bb != p {
		at = K
		J = J + 4
		goto U
	}
	y = av
	goto f
T:
	ay = 0
	goto S
P:
	f = d
	h = 4
	i = 0
	goto b
O:
	f = d
	h = 3
	i = 0
	goto b
N:
	f = d
	h = 2
	i = 0
	goto b
V:
	if e != 0 {
		goto W
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = N
	bo = 11291776
	aF = *(*int32)(unsafe.Add(a, _consts[99]))
	bp = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = bp
	m.StepsLeft = b - 1
	Fn2955(m, N, g, f, base.B2i32(j != N))
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = aF
	B = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(aF) < uint32(B) {
		goto X
	}
	aG = 0
Y:
	aH = aG
Z:
	*(*int32)(unsafe.Add(a, _consts[97])) = aH
aa:
	if i == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn2951(m, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	goto V
W:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bh + 1
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = aB
	bi = 11291776
	aC = *(*int32)(unsafe.Add(a, _consts[99]))
	bj = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = bj
	m.StepsLeft = b - 1
	Fn2955(m, e, g, f, base.B2i32(j != aB))
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = aC
	A = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(aC) < uint32(A) {
		goto ac
	}
	aD = 0
ad:
	aE = aD
ae:
	*(*int32)(unsafe.Add(a, _consts[97])) = aE
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn77(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aa
ac:
	if !(uint32(A) <= 8) {
		bl = *(*int32)(unsafe.Add(a, _consts[102]))
		aD = bl + A*12 - 108
		goto ad
	}
	aE = A*12 + 11291780
	goto ae
X:
	if !(uint32(B) <= 8) {
		br = *(*int32)(unsafe.Add(a, _consts[102]))
		aG = br + B*12 - 108
		goto Y
	}
	aH = B*12 + 11291780
	goto Z
af:
	aI = C
	aJ = C
	aK = C
	D = C
	aL = g
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aI
	Q = D
	R = aJ
	S = aK
	r = aL
	E = O
	P = Q
	q = R
	F = S
	c = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto ah
	}
	if q != 0 {
		goto ai
	}
aj:
	if D == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2951(m, D)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
ab:
	C = 0
	goto af
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if E != 0 {
		goto ak
	}
	aM = c
al:
	O = c
	R = aM
	S = F + 1
	r = T
	E = O
	q = R
	F = S
	c = r
	goto l
ah:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch h&255 - 2 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto g
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if P != 0 {
		goto ao
	}
	aI = E
	aJ = q
	aK = F
	D = c
	aL = T
	goto ag
am:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bu == 0 {
		goto g
	}
	goto m
an:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bt != 1 {
		goto m
	}
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = c
	Q = c
	r = T
	P = Q
	c = r
	goto l
ai:
	m.StepsLeft = b - 1
	G = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	bw = 11291784
	bx = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	by = 11291788
	bz = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = bz + 1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = c
	aM = q
	goto al
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aj, ak, t, al, G, f, u, v, am, H, h, an, I, J, K int32
	var ao, L, l, N, ap, aq, ar, as, at, c, O, P, au, av, w, x int32
	var aw, Q, y, R, n, o, ax, S, ay, az, T, z, U, A, B, p int32
	var aA, aB, V, aC, C, D, W, X, aD, E, aE, aF, Y, aG, q, aH int32
	var aI, aJ, aK, aL, F, aM, aN, Z, e, aO, aP, aQ, aa, aR, ab, i int32
	var ac, ad, aS, aT, aU, ae, aV, aW, aX, aY, af, aZ, a0, j, k, a1 int32
	var ag, a2, a3, a4, g, a5, a6, r, a7, a8, a9, ah, ba, bb, bc, bd int32
	var be, ai, bf, bg, d, bh int32
	var bi int64
	_, _, _, _ = au, aH, a5, bb
	s = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aj&32 == s {
		f = s
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ak) <= uint32(int32(uint32(t-1)>>2)) {
		f = s
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[107]))
	G = *(*int32)(unsafe.Add(a, uint32(t+al)))
	if G != 0 {
		d = G
		goto a
	}
	f = t
h:
	if l1 != 0 {
		c = l1
		goto i
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == u {
		d = u
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if am == 92 {
		goto n
	}
	m.StepsLeft = b - 1
	as = Fn4626(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	c = as
i:
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto o
	}
	w = P
p:
	x = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x+(aw|w)<<2)))
	if Q == -1 {
		goto j
	}
	y = Q + x
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R == c {
		A = y
		goto k
	}
	n = y
	o = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ax != w) != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != ay {
		goto l
	}
	m.StepsLeft = b - 1
	az = Fn6380(m, o+16, c+16, S)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		A = n
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == -1 {
		goto j
	}
	z = T + x
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U != c {
		n = z
		o = U
		goto q
	}
	A = z
k:
	B = A
r:
	if B != 0 {
		goto s
	}
	if l2&128 == 0 {
		goto t
	}
u:
	F = 0
	if l1 != 0 {
		d = F
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		d = F
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = F
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return d
n:
	if v == 1 {
		d = u
		goto a
	}
	H = v - 1
	m.StepsLeft = b - 1
	h = Fn4873(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	J = h + 16
	K = l0 + 17
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = ao - 1
	l = I
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = K + l
	if uint32(N) < uint32(K+L) {
		goto w
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(ar)
	c = h
	goto i
b:
	m.StepsLeft = b
	return 0
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(J+l))) = uint8(aq)
	l = l + 1
	goto v
o:
	m.StepsLeft = b - 1
	au = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = av
	goto p
j:
	B = 0
	goto r
s:
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	if l1 != 0 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if C&8 == 0 {
		goto x
	}
	if f == 0 {
		goto c
	}
	if C&128 == 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(aK+f))) = p
	goto c
x:
	if l2&1024 == 0 {
		goto A
	}
B:
	W = *(*int32)(unsafe.Add(a, _consts[109]))
	if W == 0 {
		goto C
	}
	Y = W
D:
	aG = m.G0
	q = aG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	m.StepsLeft = b - 1
	aH = Fn4448(m, Y, p, q)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	m.G0 = q + 16
	goto c
A:
	D = 0
	if base.B2i32(l2&2048 == D)|base.B2i32(C&1048576 == D) != 0 {
		d = D
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	X = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = X
	E = 0
	m.StepsLeft = b - 1
	Fn4405(m, X, E, E, E)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[109]))
	Y = aF
	goto D
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if aJ&1 != 0 {
		goto c
	}
	goto z
E:
	e = 0
	aO = *(*int32)(unsafe.Add(a, _consts[111]))
	if aO == e {
		goto F
	}
	if l1 != 0 {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aR&32 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != ab {
		goto H
	}
I:
	if uint32(ab) <= uint32(i) {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aT&64 != 0 {
		d = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		goto d
	}
	d = e
	goto a
t:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if aL == 0 {
		goto E
	}
	goto u
F:
	if l1 != 0 {
		d = e
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		d = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		goto d
	}
	d = e
	goto a
f:
	m.StepsLeft = b - 1
	aV = Fn4449(m, 11295688, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto J
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aZ == 92 {
		goto K
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a3&64 == 0 {
		goto L
	}
M:
	g = l0
N:
	a5 = 11296596
	bi = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, _consts[15])) = -4294967296
	a6 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	r = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = bi
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a8&64 != 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
m:
	m.StepsLeft = b - 1
	bb = Fn4459(m, 11295688, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if l1 != 0 {
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bd&64 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = be - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
g:
	if r == 0 {
		goto O
	}
	if f == 0 {
		d = r
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(bg+f))) = r
	d = r
	goto a
H:
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+16)))))
	aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>3)&28)+uint32(_consts[112])))
	if int32(uint32(aS)>>(uint(ad)%32))&ac != 0 {
		i = i + ac
		goto G
	}
	goto I
J:
	if l1 != 0 {
		d = e
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		d = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		goto d
	}
	d = e
	goto a
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = a0 - 1
	m.StepsLeft = b - 1
	k = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if j != 0 {
		goto P
	}
Q:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(a2)
	g = k
	goto N
P:
	base.MemoryCopy(m, ag, l0+17, j)
	goto Q
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
	goto M
O:
	m.StepsLeft = b
	return 0
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, B, i, f, ab, u, o, p, C, ac, ad, ae, af, ag, D int32
	var ah, v, q, r, w, ai, aj, ak, al, am, an, E, ao, ap, x, F int32
	var aq, ar, as, G, at, au, H, I, J, y, g, e, j, av, k, aw int32
	var K, L, ax, N, s, ay, az, aA, aB, z, aC, aD, aE, O, P, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, Q, aP, R, aQ, S, aR, T int32
	var aS, aT, aU, h, aV, aW, c, aX, l, aY, U, V, aZ, W, t, a0 int32
	var a1, a2, a3, A, a4, X, a5, a6, a7, a8, a9, Y, ba, Z, bb, n int32
	var bc, bd, be, bf, bg int64
	_, _, _ = aF, aL, a6
	aa = m.G0
	d = aa - 32
	m.G0 = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B != 10 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i + 8
	ab = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ab != 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	v = ah
	q = f
n:
	r = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if int32(uint32(w)>>(uint(v)%32))&r != 0 {
		n = r
		goto b
	}
	if base.B2i32(w&29360128 == 0)|base.B2i32(v != 8) != 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bd = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	m.StepsLeft = b - 1
	al = Fn3139(m, ai, d, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		n = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = an
p:
	m.StepsLeft = b - 1
	ao = Fn3130(m, E, q, l2, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		n = r
		goto b
	}
	h = q
c:
	if l3 == 0 {
		goto q
	}
	aW = m.G0
	c = aW - 48
	m.G0 = c
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	if aX != 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	m.StepsLeft = b - 1
	l = Fn4662(m, c+32)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if U == 10 {
		goto r
	}
	W = h
	t = U
s:
	if t == 0 {
		goto t
	}
	if t == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	a3 = Fn656(m, t)
	a = m.M
	b = m.StepsLeft
	A = a3
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	a6 = Fn4664(m, a5, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	m.StepsLeft = b - 1
	Fn4373(m, 8530232, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y&64 != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = ba - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto d
	}
	if Y&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	m.G0 = c + 48
i:
	n = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return n
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if F&65280 != 0 {
		goto w
	}
x:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = d + 16
	m.StepsLeft = b - 1
	at = Fn3131(m, as, G)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4547(m, d+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = f
	goto c
j:
	if base.B2i32(o&32 == 0)|base.B2i32(p != 4) != 0 {
		h = f
		goto c
	}
	goto e
l:
	v = B
	q = l1
	goto n
m:
	u = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(o)>>(uint(p)%32))&u != 0 {
		n = u
		goto b
	}
	C = 0
	if base.B2i32(o&29360128 == C)|base.B2i32(p != 8) == C {
		goto z
	}
	if l2 != 0 {
		goto j
	}
	if p == 1 {
		h = f
		goto c
	}
A:
	if o&112 != 0 {
		goto e
	}
	D = 12
	if o&D != D {
		h = f
		goto c
	}
	goto e
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bc = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	m.StepsLeft = b - 1
	af = Fn3139(m, ac, d+8, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		n = u
		goto b
	}
	if l2 == 0 {
		goto A
	}
	goto j
a:
	m.StepsLeft = b
	return 0
o:
	E = w
	goto p
w:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
	goto x
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I&1 != 0 {
		goto B
	}
	J = H + 24
C:
	y = *(*int32)(unsafe.Add(a, uint32(J)))
	g = m.G0
	e = g + -64
	m.G0 = e
	be = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = be
	m.StepsLeft = b - 1
	j = Fn4662(m, g+-16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bf
	m.StepsLeft = b - 1
	k = Fn4662(m, g+-24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 10 {
		goto D
	}
	N = f
	s = K
E:
	if s == 0 {
		goto F
	}
	if s == 8 {
		goto G
	}
	m.StepsLeft = b - 1
	aB = Fn656(m, s)
	a = m.M
	b = m.StepsLeft
	z = aB
k:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	O = g + -4
	P = g + -8
	m.StepsLeft = b - 1
	aF = Fn4664(m, aE, O, P, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aL = Fn4664(m, aK, O, P, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+-48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(g+-40))) = k
	aN = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(g+-44))) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	m.StepsLeft = b - 1
	Fn4373(m, 8530386, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Q&64 != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto f
	}
	if Q&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if S&64 != 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto g
	}
	if S&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	m.G0 = e - -64
	m.StepsLeft = b - 1
	Fn4547(m, G)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
B:
	J = I&-2 + 8
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	s = ax
	goto E
F:
	z = 8463158
	goto k
G:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	z = aA + 16
	goto k
H:
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto g
q:
	m.StepsLeft = b - 1
	Fn3140(m, l0, h)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto i
r:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	t = aZ
	goto s
t:
	A = 8463158
	goto h
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	A = a2 + 16
	goto h
v:
	m.StepsLeft = b - 1
	Fn6405(m, l)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, B, C, ad, p, l, D, E, F, G, c, H, I int32
	var h, ae, J, K, af, L, N, s, O, ag, ah, ai, aj, P, ak, al int32
	var am, an, ao, i, ap, aq, ar, as, at, Q, au, av, aw, t, ax, ay int32
	var R, az, d, j, aA, S, aB, aC, aD, aE, u, aF, e, aG, T, U int32
	var aH, aI, n, aJ, aK, v, aL, aM, aN, aO, aP, V, aQ, w, aR, f int32
	var aS, aT, q, x, aU, W, aV, o, aW, y, aX, aY, z, X, aZ, k int32
	var a0, Y, a1, a2, a3, a4, a5, a6, A, a7, Z, a8, aa, a9, ba, bb int32
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B == 12 {
		goto l
	}
	p = B
	l = r
m:
	D = p & 255
	if D == 7 {
		goto n
	}
	if D == 10 {
		goto o
	}
	c = l
	H = p
p:
	I = H & 255
	switch I - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(I) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3361(m)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bb + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	p = ad
	l = C
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aA) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	S = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		u = S
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD - 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3362(m, u, aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aH == 0 {
		goto u
	}
	n = U
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK == 10 {
		goto w
	}
	w = e
x:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
i:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS == 10 {
		goto y
	}
	q = n
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if W&65280 == 0 {
		o = f
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aY
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if X&65280 == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
n:
	d = l
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto p
d:
	m.StepsLeft = b - 1
	Fn3359(m, h, K+L, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	R = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn3171(m, N, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 11295328
	goto d
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if af == J {
		goto C
	}
	L = 0
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if O == 0 {
		goto B
	}
	if O != 10 {
		t = s
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto d
C:
	L = 16
	goto D
a:
	m.StepsLeft = b
	return 0
s:
	if p&255 != 10 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ak == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn3168(m, P)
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
	i = Fn4406(m)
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
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
t:
	u = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn3171(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 11295328
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto E
	}
	V = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = V
		goto i
	}
	w = V
	goto x
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn3174(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
	goto j
y:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, q, z, A, W, l, o, B, C, D, E, c, F, G int32
	var h, X, Y, Z, aa, ab, H, ac, ad, ae, af, I, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, J, aq, ar, d, j, as, K, at, au int32
	var av, aw, r, ax, e, ay, p, az, aA, s, aB, aC, aD, aE, aF, L int32
	var aG, t, aH, f, u, aI, N, aJ, n, aK, v, aL, aM, w, O, aN int32
	var k, aO, P, aP, aQ, aR, aS, aT, aU, x, aV, Q, aW, R, aX, aY int32
	var aZ, y, a0, S, a1, T, a2, a3, a4 int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + V
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if z == 12 {
		goto l
	}
	l = q
	o = z
m:
	B = o & 255
	if B == 7 {
		goto n
	}
	if B == 10 {
		goto o
	}
	c = l
	F = o
p:
	G = F & 255
	switch G - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(G) <= 2 {
		goto s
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
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aV == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aW - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a0 == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4546(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	l = A
	o = W
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(as) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	K = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 != 0 {
		r = K
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av - 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, r, l0+ax, l0)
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
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA == 10 {
		goto u
	}
	t = e
v:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if N&65280 == 0 {
		n = f
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	n = f
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aM
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if O&65280 == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	P = aO - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P == 0 {
		goto w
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
n:
	d = l
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = C + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if E == 7 {
		d = D
		goto c
	}
	c = D
	F = E
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+ad, ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, h, l0+Y, Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ab - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	if o&255 != 10 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ag == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ah = Fn3168(m, I)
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
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
t:
	r = j
	goto h
u:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aB != 0 {
		goto x
	}
	L = s + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aG == 0 {
		f = L
		goto i
	}
	t = L
	goto v
x:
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
	goto j
w:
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
func Fn3373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, q, y, z, X, l, o, A, B, C, D, c, E, F int32
	var h, Y, Z, G, aa, ab, H, ac, ad, ae, I, af, ag, ah, ai, J int32
	var aj, ak, al, K, am, an, ao, ap, i, aq, ar, as, at, au, L, av int32
	var aw, N, ax, ay, d, j, az, O, aA, aB, aC, aD, r, aE, e, aF int32
	var p, aG, aH, s, aI, aJ, aK, aL, aM, P, aN, t, aO, f, u, aP int32
	var Q, aQ, n, aR, v, aS, aT, w, R, aU, k, aV, S, aW, aX, aY int32
	var aZ, a0, a1, x, a2, T, a3, U, a4, a5, a6 int32
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + W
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
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N)+8)))
	if ax != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, N, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 1
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if a2 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a6 + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	l = z
	o = X
	goto l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(az) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	O = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		r = O
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aD
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, r, l0+aE, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aG == 0 {
		f = e
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH == 10 {
		goto t
	}
	t = e
u:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if Q&65280 == 0 {
		n = f
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
	n = f
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aT
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if R&65280 == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aV - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S == 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aX&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+ag, ah, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aa != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = 11295328
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, h, H, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ae - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
w:
	H = G
	goto x
a:
	m.StepsLeft = b
	return 0
r:
	if o&255 != 10 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ak = Fn3168(m, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if am == 0 {
		goto y
	}
z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao&6 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ar != 2 {
		d = c
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	L = au - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
y:
	m.StepsLeft = b - 1
	Fn3171(m, K, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
s:
	r = j
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aI != 0 {
		goto A
	}
	P = s + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aN == 0 {
		f = P
		goto h
	}
	t = P
	goto u
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = b - 1
	aL = Fn3174(m, e, p, 1, int32(uint32(aK)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = aL
	goto i
v:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, A, B, C, c, p, g, Y, D, E, Z, F int32
	var aa, ab, ac, q, ad, G, ae, H, af, ag, ah, I, ai, aj, ak, al int32
	var am, r, an, J, ao, K, ap, aq, L, ar, as, at, au, s, av, N int32
	var aw, O, ax, ay, az, aA, h, aB, aC, aD, aE, aF, P, aG, aH, d int32
	var i, aI, Q, aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v int32
	var aS, aT, aU, aV, aW, R, aX, w, aY, l, aZ, o, a0, x, a1, a2 int32
	var y, S, a3, j, a4, T, a5, a6, a7, a8, z, a9, U, ba, V, bb int32
	var bc, bd, be, bf int32
	var bg int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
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
	Fn3361(m)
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
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, bb)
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
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bf + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aI) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Q = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = Q
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3362(m, t, aN, l0)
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
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto s
	}
	w = e
t:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
h:
	bg = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bg
	o = l
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if S&65280 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	T = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, aj, l0+ak, l1, l0)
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
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z == D {
		goto w
	}
	F = 0
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, g, E+F, l0+aa, l1, l0)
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
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	I = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	F = 16
	goto x
a:
	m.StepsLeft = b
	return 0
q:
	if n != 10 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn3168(m, L)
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
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4406(m)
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
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
r:
	t = i
	goto g
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto y
	}
	R = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = R
		goto h
	}
	w = R
	goto t
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3174(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto u
v:
	m.StepsLeft = b - 1
	Fn4546(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, g, U, l, p, B, C, D, c, r, h, V, W, E, s, F int32
	var X, Y, Z, aa, G, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak int32
	var H, al, am, an, t, ao, ap, I, aq, d, j, ar, J, as, at, au int32
	var av, u, aw, e, ax, K, L, ay, az, n, aA, aB, v, aC, aD, aE int32
	var aF, aG, N, aH, w, aI, f, aJ, aK, q, x, aL, O, aM, o, aN int32
	var y, aO, aP, z, P, aQ, k, aR, Q, aS, aT, aU, aV, aW, aX, A int32
	var aY, R, aZ, S, a0, a1, a2 int32
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p == 7 {
		goto l
	}
	if p == 10 {
		goto m
	}
	c = l
	r = p
n:
	switch r - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(r) <= 2 {
		goto q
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
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aY == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a2 + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	J = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		u = J
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, u, l0+aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = l0 + K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ay == 0 {
		goto s
	}
	n = L
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB == 10 {
		goto u
	}
	w = e
v:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ == 10 {
		goto w
	}
	q = n
x:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if O&65280 == 0 {
		o = f
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	o = f
j:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aP
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if P&65280 == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q == 0 {
		goto y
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
l:
	d = l
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	r = D
	goto n
d:
	m.StepsLeft = b - 1
	Fn3359(m, h, l0+W, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
z:
	m.StepsLeft = b - 1
	Fn3171(m, E, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 11295328
	goto d
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if F == 0 {
		goto z
	}
	if F != 10 {
		t = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto d
a:
	m.StepsLeft = b
	return 0
q:
	if p != 10 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ab == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn3168(m, G)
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
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
r:
	u = j
	goto h
s:
	m.StepsLeft = b - 1
	Fn3171(m, K, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 11295328
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC != 0 {
		goto A
	}
	N = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = N
		goto i
	}
	w = N
	goto v
A:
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
	goto j
w:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
	goto x
y:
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
func Fn3387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, l, p, A, B, C, c, r, h, W, X, D, Y, Z int32
	var E, F, s, G, aa, ab, ac, ad, H, ae, af, ag, I, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, J, aq, ar, K, as, at, au, t, av int32
	var aw, L, ax, d, j, ay, N, az, aA, aB, aC, u, aD, e, aE, O int32
	var P, aF, aG, n, aH, aI, v, aJ, aK, aL, aM, aN, Q, aO, w, aP int32
	var f, aQ, aR, q, x, aS, R, aT, o, aU, y, aV, aW, z, S, aX int32
	var k, aY, T, aZ, a0, a1, a2, a3, a4 int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + V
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
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if as != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, K, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = 1
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ay) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	N = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		u = N
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aB - 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aC
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, u, l0+aD, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + O
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aF == 0 {
		goto r
	}
	n = P
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aH == 0 {
		f = e
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI == 10 {
		goto t
	}
	w = e
u:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	f = w
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aQ == 10 {
		goto v
	}
	q = n
w:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if R&65280 == 0 {
		o = f
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	o = f
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aW
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if S&65280 == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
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
e:
	m.StepsLeft = b - 1
	Fn3359(m, h, E, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn3171(m, F, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = 11295328
	goto e
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+ab, l0+ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if Y == 0 {
		goto z
	}
	E = D
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto y
	}
	if G != 10 {
		t = s
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa + 8
	goto e
z:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		E = 11295328
		goto A
	}
a:
	m.StepsLeft = b
	return 0
p:
	if p != 10 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ae == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn3168(m, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I)+8)))
	if ah == 0 {
		goto B
	}
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
f:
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
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	goto d
B:
	m.StepsLeft = b - 1
	Fn3171(m, I, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
q:
	u = j
	goto g
r:
	m.StepsLeft = b - 1
	Fn3171(m, O, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = 11295328
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aJ != 0 {
		goto D
	}
	Q = v + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aO == 0 {
		f = Q
		goto h
	}
	w = Q
	goto u
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	aM = Fn3174(m, e, n, 8, int32(uint32(aL)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = aM
	goto i
v:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aR + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, c, e, P, ap, aq, p, ar, q, as, at, i, au, u, av int32
	var aw, d, v, ax, ay, az, aA, j, Q, aB, aC, R, S, aD, w, x int32
	var T, aE, U, y, V, r, s, aF, W, aG, aH, X, z, Y, A, B int32
	var Z, aI, aJ, aK, aa, aL, aM, aN, aO, aP, C, aQ, aR, D, ab, aS int32
	var E, aT, ac, aU, aV, ad, F, G, aW, aX, aY, g, aZ, a0, H, a1 int32
	var a2, a3, a4, a5, ae, a6, I, a7, h, J, a8, af, a9, n, ba, K int32
	var bb, bc, L, ag, bd, k, be, bf, bg, bh, bi, bj, bk, bl, N, bm int32
	var ah, o, ai, aj, ak, bn, O, al, bo, t, bp, am, bq, l, br, an int32
	var bs, bt, bu, bv int32
	var bw int64
	_, _ = az, aN
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != ar {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto m
	}
	if q < 0 {
		goto n
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aT&33554431 != 0 {
		goto o
	}
	ac = 0
p:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = aU
	F = ac
q:
	G = ad + e
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aW == 0 {
		k = e
		goto c
	}
	if F == 0 {
		g = G
		goto e
	}
	m.StepsLeft = b - 1
	aX = Fn3390(m, F, G, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = aX
r:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ah = 0
	if base.B2i32(bm == ah)|base.B2i32(N == ah) != 0 {
		goto b
	}
	o = N
s:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ai&65280 == 0 {
		t = o
		goto f
	}
	if ai&255 == 10 {
		goto t
	}
	O = o
u:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bo + 1
	t = O
f:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(am))) = bw
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	an = br - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bv + 56
c:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bf, c, bg+bh)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	N = bk
	goto r
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aZ == 0 {
		h = g
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a0 == 10 {
		goto w
	}
	I = g
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	h = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if af&65280 == 0 {
		n = h
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	n = h
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bc
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ag&65280 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = q
	F = as
	goto q
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	o = 11295328
	goto s
n:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(au) {
		goto z
	}
	d = e
	v = P
A:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if ax != 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ay&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto B
	}
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+204))
	if aI != 0 {
		k = d
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aJ&128 == 0 {
		k = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aK != 0 {
		goto D
	}
E:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aN = Fn4439(m, aM, i, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aR
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if ab&65280 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
	goto b
z:
	m.StepsLeft = b - 1
	u = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = aw
	goto A
a:
	m.StepsLeft = b
	return 0
B:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Q) {
		goto F
	}
	w = j
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(T|aE)<<2)))
	if U == -1 {
		goto j
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == i {
		A = y
		goto k
	}
	r = y
	s = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aF != T) != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W != aG {
		goto l
	}
	m.StepsLeft = b - 1
	aH = Fn6380(m, s+16, i+16, W)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		A = r
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if X == -1 {
		goto j
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != i {
		r = z
		s = Y
		goto H
	}
	A = z
k:
	B = A
I:
	if B != 0 {
		g = B
		goto e
	}
	goto C
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q - 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aC
K:
	m.StepsLeft = b - 1
	S = Fn4433(m, R)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
	goto G
J:
	R = j
	goto K
j:
	B = 0
	goto I
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
	goto E
o:
	ac = E
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a1 != 0 {
		goto L
	}
	ae = H + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a6 == 0 {
		h = ae
		goto g
	}
	I = ae
	goto x
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3174(m, g, c, 1, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	n = a4
	goto h
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = aj + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if bn == 0 {
		t = ak
		goto f
	}
	O = ak
	goto u
v:
	m.StepsLeft = b - 1
	Fn4546(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, ap, c, e, P, aq, ar, o, as, p, at, au, h, av, u int32
	var aw, ax, d, v, ay, az, aA, aB, i, Q, aC, aD, R, S, aE, w int32
	var x, T, aF, U, y, V, q, r, aG, W, aH, aI, X, z, Y, A int32
	var B, Z, aJ, aK, aL, aM, aN, aO, C, aP, aQ, D, aa, aR, E, aS int32
	var ab, aT, aU, ac, F, G, aV, aW, aX, g, aY, aZ, H, a0, a1, a2 int32
	var a3, a4, ad, a5, I, a6, l, a7, s, a8, J, a9, ba, K, ae, bb int32
	var j, bc, bd, be, bf, bg, bh, bi, bj, L, bk, af, n, ag, ah, ai int32
	var bl, N, aj, bm, t, bn, ak, bo, bp, O, bq, al, br, am, bs, bt int32
	var k, bu, an, bv, bw, bx, by int32
	var bz, bA int64
	_, _ = aA, aM
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + ap
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != as {
		j = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto m
	}
	if p < 0 {
		goto n
	}
	if p&4 == 0 {
		j = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aS&33554431 != 0 {
		goto o
	}
	ab = 0
p:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = aT
	F = ab
q:
	G = ac + e
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aV == 0 {
		j = e
		goto c
	}
	if F == 0 {
		g = G
		goto e
	}
	m.StepsLeft = b - 1
	aW = Fn3390(m, F, G, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = aW
r:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	af = 0
	if base.B2i32(bk == af)|base.B2i32(L == af) != 0 {
		goto f
	}
	n = L
s:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag&65280 == 0 {
		t = n
		goto g
	}
	if ag&255 == 10 {
		goto t
	}
	N = n
u:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	t = N
g:
	bA = *(*int64)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = l0 + bn
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(ak))) = bA
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bq == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	am = br - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4546(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bu - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bw&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bd, c, be+bf)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = bi
	goto r
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aY == 0 {
		l = g
		goto h
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aZ == 10 {
		goto w
	}
	I = g
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	l = I
h:
	bz = *(*int64)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	s = l
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ba
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ae&65280 == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = p
	F = at
	goto q
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto f
	}
	n = 11295328
	goto s
n:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(av) {
		goto A
	}
	d = e
	v = P
B:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if ay != 0 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if az&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aA = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto C
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+204))
	if aJ != 0 {
		j = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aK&128 == 0 {
		j = d
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aM = Fn4439(m, aL, h, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aQ
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if aa&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
	goto b
A:
	m.StepsLeft = b - 1
	u = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = ax
	goto B
a:
	m.StepsLeft = b
	return 0
C:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(Q) {
		goto E
	}
	w = i
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(T|aF)<<2)))
	if U == -1 {
		goto j
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == h {
		A = y
		goto k
	}
	q = y
	r = V
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aG != T) != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if W != aH {
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn6380(m, r+16, h+16, W)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		A = q
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto j
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != h {
		q = z
		r = Y
		goto G
	}
	A = z
k:
	B = A
H:
	if B != 0 {
		g = B
		goto e
	}
	goto D
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aC&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aD
J:
	m.StepsLeft = b - 1
	S = Fn4433(m, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
	goto F
I:
	R = i
	goto J
j:
	B = 0
	goto H
o:
	ab = E
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a0 != 0 {
		goto K
	}
	ad = H + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a5 == 0 {
		l = ad
		goto h
	}
	I = ad
	goto x
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	a3 = Fn3174(m, g, c, 2, int32(uint32(a2)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = a3
	goto y
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = ah + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if bl == 0 {
		t = ai
		goto g
	}
	N = ai
	goto u
v:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, as, o, at, Q, au, R, c, e, S, av, aw, p, ax int32
	var q, ay, az, i, aA, v, aB, aC, d, w, aD, aE, aF, aG, j, T int32
	var aH, aI, U, V, aJ, x, y, W, aK, X, z, Y, r, s, aL, Z int32
	var aM, aN, aa, A, ab, B, C, ac, aO, aP, aQ, aR, aS, aT, D, aU int32
	var aV, E, ad, aW, F, aX, ae, aY, aZ, a0, af, G, H, a1, a2, a3 int32
	var g, a4, a5, I, a6, a7, a8, a9, ba, ag, bb, J, bc, n, bd, t int32
	var be, K, bf, bg, L, ah, bh, k, bi, bj, bk, bl, bm, bn, bo, bp int32
	var h, bq, N, ai, aj, ak, br, O, al, bs, u, bt, am, bu, bv, P int32
	var bw, an, bx, ao, by, bz, l, bA, ap, bB, bC, bD, bE int32
	var bF, bG int64
	_, _ = aF, aR
	aq = m.G0
	f = aq - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch at - 8 {
	case 0:
		R = o
		goto e
	default:
	case 2:
		goto o
	}
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, o, aZ, l1, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
q:
	h = 11295328
f:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	N = 0
	if base.B2i32(bq == N)|base.B2i32(h == N) == N {
		goto r
	}
s:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bw == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bx - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4546(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = bA - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bC&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, l)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
d:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bE + 56
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bj, c, bk+bl)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = bo
	goto f
g:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a4 == 0 {
		n = g
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a5 == 10 {
		goto u
	}
	J = g
v:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bc
	n = J
h:
	bF = *(*int64)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(n))) = bF
	t = n
w:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bg
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ah&65280 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	goto b
i:
	H = af + e
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a1 == 0 {
		k = e
		goto c
	}
	if G == 0 {
		g = H
		goto g
	}
	m.StepsLeft = b - 1
	a2 = Fn3390(m, G, H, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = a2
	goto f
e:
	c = l0 + ar
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = av + aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != ax {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto x
	}
	if q < 0 {
		goto y
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aX&33554431 != 0 {
		goto z
	}
	ae = 0
A:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	af = aY
	G = ae
	goto i
o:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if au != 8 {
		goto p
	}
	R = Q + 8
	goto e
x:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	af = q
	G = ay
	goto i
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aA) {
		goto B
	}
	d = e
	w = S
C:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if aD != 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aE&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aF = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto D
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+204))
	if aO != 0 {
		k = d
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aP&128 == 0 {
		k = d
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aR = Fn4439(m, aQ, i, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aT == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aV
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ad&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW + 1
	goto b
B:
	m.StepsLeft = b - 1
	v = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if v == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aC
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(T) {
		goto F
	}
	x = j
G:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = *(*int32)(unsafe.Add(a, uint32(y+(W|aK)<<2)))
	if X == -1 {
		goto k
	}
	z = X + y
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y == i {
		B = z
		goto l
	}
	r = z
	s = Y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aL != W) != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Z != aM {
		goto m
	}
	m.StepsLeft = b - 1
	aN = Fn6380(m, s+16, i+16, Z)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = r
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aa == -1 {
		goto k
	}
	A = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab != i {
		r = A
		s = ab
		goto H
	}
	B = A
l:
	C = B
I:
	if C != 0 {
		g = C
		goto g
	}
	goto E
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T - 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = aI
K:
	m.StepsLeft = b - 1
	V = Fn4433(m, U)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	x = V
	goto G
J:
	U = j
	goto K
k:
	C = 0
	goto I
z:
	ae = F
	goto A
u:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a6 != 0 {
		goto L
	}
	ag = I + 8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bb == 0 {
		n = ag
		goto h
	}
	J = ag
	goto v
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.StepsLeft = b - 1
	a9 = Fn3174(m, g, c, 2, int32(uint32(a8)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = a9
	goto w
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ai&65280 == 0 {
		u = h
		goto n
	}
	if ai&255 == 10 {
		goto M
	}
	O = h
N:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
	u = O
n:
	bG = *(*int64)(unsafe.Add(a, uint32(u)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + bt
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(am))) = bG
	goto s
M:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = aj + 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if br == 0 {
		u = ak
		goto n
	}
	O = ak
	goto N
t:
	m.StepsLeft = b - 1
	Fn4546(m, l)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ag, c, ah, ai, aj, G, ak, H, d, al, f, am, e, t, i int32
	var an, I, J, ao, u, ap, aq, ar, as, at, v, au, w, av, K, aw int32
	var ax, ay, az, j, L, aA, aB, N, O, aC, x, n, y, P, aD, Q int32
	var z, R, o, p, aE, S, aF, aG, T, A, U, B, C, V, aH, aI int32
	var D, aJ, W, aK, aL, k, aM, aN, q, aO, aP, aQ, aR, aS, X, aT int32
	var aU, l, Y, aV, r, aW, aX, aY, aZ, a0, a1, a2, a3, Z, a4, a5 int32
	var h, a6, E, a7, a8, F, aa, a9, g, ba, ab, bb, ac, bc, ad, bd int32
	var ae, af, be int32
	var bf int64
	s = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aj - 8 {
	case 0:
		H = l0
		goto h
	default:
	case 2:
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn3389(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	l = s
g:
	Y = 11295328
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aV - 12 {
	case 0:
		goto s
	default:
	case 3:
		h = Y
		goto d
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn4371(m, Z, 8410868, Z)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = Y
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a6 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + a8
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if aa&65280 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = ba - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac == 26 {
		goto u
	}
	ae = g
	af = ac
v:
	if af&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, ae)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	l = e
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ah + ai&-2
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == am {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	m.StepsLeft = b - 1
	D = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, V, 1, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if D == 0 {
		goto x
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aS != 15 {
		X = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
c:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = aT
	goto g
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ak != 8 {
		goto r
	}
	H = G + 8
	goto h
w:
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= t {
		goto y
	}
	if 0 < t {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(L) {
		goto z
	}
	x = j
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(P|aD)<<2)))
	if Q == -1 {
		goto k
	}
	z = Q + y
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == n {
		B = z
		goto l
	}
	o = z
	p = R
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(aE != P) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != aF {
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn6380(m, p+16, n+16, S)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		B = o
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T == -1 {
		goto k
	}
	A = T + y
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != n {
		o = A
		p = U
		goto B
	}
	B = A
l:
	C = B
C:
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	goto b
y:
	i = t + d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if an == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if e == 0 {
		l = s
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&7296 == 0 {
		goto b
	}
	if I&128 == 0 {
		goto D
	}
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au == 8 {
		goto F
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ax&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
D:
	J = *(*int32)(unsafe.Add(a, _consts[113]))
	if J == 0 {
		goto I
	}
	u = J
J:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u == ap {
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aq&8 == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	at = Fn4293(m, as, u)
	a = m.M
	b = m.StepsLeft
	v = at
n:
	if v != 0 {
		goto b
	}
	goto E
I:
	m.StepsLeft = b - 1
	ao = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	u = ao
	goto J
K:
	v = 1
	goto n
L:
	v = 0
	goto n
F:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if K&65280 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto b
G:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto H
	}
a:
	m.StepsLeft = b
	return
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L - 1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	N = aB
N:
	m.StepsLeft = b - 1
	O = Fn4433(m, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	x = O
	goto A
M:
	N = j
	goto N
k:
	C = 0
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	goto c
x:
	W = c + 16
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	k = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, V, 1, f, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if k == W {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	if aR == 0 {
		X = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
O:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aN != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if aO != 1 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(k))) = bf
	m.StepsLeft = b - 1
	Fn4869(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aW&1 == 0 {
		goto o
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX == 10 {
		goto o
	}
	m.StepsLeft = b - 1
	aY = Fn3452(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
	goto d
o:
	if l == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if a0&33554431 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	a1 = Fn3485(m, l, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
	goto d
p:
	m.StepsLeft = b - 1
	Fn3453(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = r
	goto d
t:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto e
u:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bc&2 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = ad
	af = bd
	goto v
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, f, ai, g, aj, d, s, j, F, G, H, ak, t int32
	var al, am, an, ao, ap, u, aq, I, v, ar, J, as, at, au, av, k int32
	var K, aw, ax, L, N, ay, w, n, x, O, az, P, y, Q, o, p int32
	var aA, R, aB, aC, S, z, T, A, B, U, aD, aE, C, aF, V, aG int32
	var aH, l, aI, aJ, q, aK, aL, aM, aN, aO, W, aP, e, X, aQ, r int32
	var aR, aS, aT, aU, aV, aW, aX, aY, Y, aZ, a0, i, a1, D, a2, a3 int32
	var E, Z, a4, h, a5, aa, a6, ab, a7, ac, a8, ad, ae, a9 int32
	var ba int64
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ag + ah&-2
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == aj {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = b - 1
	C = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, U, 1, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if C == 0 {
		goto p
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aO != 15 {
		W = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
c:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = aP
b:
	X = 11295328
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aQ - 12 {
	case 0:
		goto q
	default:
	case 3:
		i = X
		goto e
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn4371(m, Y, 8410868, Y)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = X
e:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a1 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = l4 + a3
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if Z&65280 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab == 26 {
		goto s
	}
	ad = h
	ae = ab
t:
	if ae&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4530(m, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
o:
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= s {
		goto u
	}
	if 0 < s {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(K) {
		goto v
	}
	w = k
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x+(O|az)<<2)))
	if P == -1 {
		goto i
	}
	y = P + x
	Q = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Q == n {
		A = y
		goto j
	}
	o = y
	p = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(aA != O) != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != aB {
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn6380(m, p+16, n+16, R)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		A = o
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if S == -1 {
		goto i
	}
	z = S + x
	T = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if T != n {
		o = z
		p = T
		goto x
	}
	A = z
j:
	B = A
y:
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	e = d
	goto b
u:
	j = s + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	if d == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G&7296 == 0 {
		e = d
		goto b
	}
	if G&128 != 0 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	if H == 0 {
		goto B
	}
	t = H
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == al {
		goto D
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if am&8 == 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	m.StepsLeft = b - 1
	ap = Fn4293(m, ao, t)
	a = m.M
	b = m.StepsLeft
	u = ap
l:
	if u != 0 {
		e = d
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	I = aq
F:
	if I == 8 {
		goto G
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3137(m, d, 8392687)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = d
	goto b
z:
	e = 0
	goto b
A:
	I = F
	goto F
B:
	m.StepsLeft = b - 1
	ak = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	t = ak
	goto C
D:
	u = 1
	goto l
E:
	u = 0
	goto l
G:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if J&65280 == 0 {
		e = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	e = d
	goto b
H:
	m.StepsLeft = b - 1
	Fn3135(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto I
	}
a:
	m.StepsLeft = b
	return
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K - 1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	L = ax
K:
	m.StepsLeft = b - 1
	N = Fn4433(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	w = N
	goto w
J:
	L = k
	goto K
i:
	B = 0
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	goto c
p:
	V = c + 16
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.StepsLeft = b - 1
	l = m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, U, 1, g, V)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l == V {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	if aN == 0 {
		W = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aJ != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if aK != 1 {
		goto c
	}
	ba = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l))) = ba
	m.StepsLeft = b - 1
	Fn4869(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aR&1 == 0 {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aS == 10 {
		goto m
	}
	m.StepsLeft = b - 1
	aT = Fn3452(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = aT
	goto e
m:
	if e == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aV&33554431 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aW = Fn3485(m, e, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	i = aW
	goto e
n:
	m.StepsLeft = b - 1
	Fn3453(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	i = r
	goto e
r:
	m.StepsLeft = b - 1
	Fn4546(m, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if a7&2 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ac
	ae = a8
	goto t
}
func Fn3529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, q, r, L, N, d, c, k, O, P, Q, R, s, S, T, U int32
	var g, V, W, X, Y, i, Z, t, u, v, aa, j, e, l, ab, w int32
	var ac, ad, h, ae, af, ag, x, ah, ai, aj, ak, al, n, f, am, y int32
	var an, ao, ap, aq, o, ar, as, at, au, z, av, aw, ax, ay, az, aA int32
	var p, aB, aC, aD, aE, A, aF, aG, B, aH, aI, aJ, aK, C, aL, aM int32
	var D, aN, E, aO, F, aP, aQ, G, aR, aS int32
	var aT, aU, H, I, J float64
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if L == 0 {
		goto h
	}
	d = r
i:
	c = l0 + K
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch k - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 10 {
		goto m
	}
	j = u
	e = d
n:
	if j == k {
		goto o
	}
	if k == 7 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	ax = Fn4263(m, aw)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch az - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto q
	case 6:
		goto r
	}
e:
	m.StepsLeft = b - 1
	B = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = B
	aJ = *(*int32)(unsafe.Add(a, _consts[115]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	m.StepsLeft = b - 1
	C = Fn4439(m, B, aK, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aM == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aN + 1
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aS + 28
h:
	m.StepsLeft = b - 1
	Fn3171(m, q, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		d = 11295328
		goto i
	}
a:
	m.StepsLeft = b
	return 0
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z&64 != 0 {
		goto t
	}
	t = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	goto b
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if S == 5 {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn4569(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	H = aU
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = H
	goto b
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	Q = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
x:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	s = P
	goto y
v:
	aT = *(*float64)(unsafe.Add(a, uint32(d)))
	H = aT
	goto w
s:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		i = g
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	i = g
	goto f
t:
	t = 6
	goto u
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	j = aa
	e = v + 8
	goto n
o:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if w&65280 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto b
c:
	m.StepsLeft = b - 1
	E = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	F = Fn4450(m, E, 0, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if aQ == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
	goto b
p:
	switch j - 5 {
	case 0:
		goto z
	case 1, 2:
		goto c
	case 3:
		goto A
	default:
	}
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10215564
	goto b
A:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = *(*int32)(unsafe.Add(a, _consts[116]))
	if ae == af {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ag != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if ah != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if ai != 253 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj&-1073741824 == 1073741824 {
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn4285(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto b
z:
	I = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(I, I) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4562(m, 7)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
d:
	n = 1
	m.StepsLeft = b - 1
	f = Fn4341(m, e, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10215564
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if ao != 0 {
		o = n
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ap != 10206340 {
		o = n
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	o = int32(uint32(aq&32) >> 5)
g:
	m.StepsLeft = b - 1
	ar = Fn4494(m, f, o)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	z = au - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
q:
	J = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(J, J) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4562(m, 8)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	p = Fn4493(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aC&64 != 0 {
		goto B
	}
	A = p
C:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = A
	goto b
B:
	m.StepsLeft = b - 1
	aD = Fn4433(m, p)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = aD
	goto C
}
func Fn3540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, j, X, k, Y, Z, e, f, s, aa, t, ab, u, v, ac, w int32
	var ad, ae, x, af, ag, y, ah, ai, z, h, aj, A, o, ak, B, al int32
	var C, am, an, D, E, ao, ap, aq, l, ar, as, c, at, n, au, av int32
	var aw, ax, d, F, ay, G, az, H, aA, aB, I, J, aC, K, aD, L int32
	var aE, aF, N, O, i, aG, P, p, aH, Q, aI, aJ, aK, R, aL, aM int32
	var S, aN, aO, aP, T, q, aQ, aR, r, aS, U, aT, V, aU, aV, aW int32
	var aX, g int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Y != 6 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = v + s
	m.StepsLeft = b - 1
	h = Fn4873(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	A = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = ak + 1
	if B != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah&ai&512 | 22
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + al
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		g = l1
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		goto e
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E != 6 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		c = l
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	c = l
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if at == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aw = Fn4570(m, j)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		goto t
	}
	O = J + F
	m.StepsLeft = b - 1
	i = Fn4873(m, O&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	P = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto u
	}
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = aH + 1
	if Q != 0 {
		goto w
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aI&aJ&512 | 22
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto c
	}
	q = d
i:
	m.StepsLeft = b - 1
	Fn4827(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aW
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&64 != 0 {
		goto y
	}
	u = 262
z:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	g = l1
	goto b
y:
	u = 6
	goto z
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	x = 262
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af&64 != 0 {
		g = l1
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ag - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		g = l1
		goto b
	}
	goto e
A:
	x = 6
	goto B
a:
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, A, f+16, o)
	goto n
o:
	base.MemoryCopy(m, o+A, e+16, B)
	goto p
q:
	if E == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ap = Fn4570(m, k)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto f
C:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto D
r:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if au&64 != 0 {
		d = n
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	d = n
	goto g
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ay
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az&64 != 0 {
		goto E
	}
	H = 262
F:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		q = c
		goto i
	}
	goto c
E:
	H = 6
	goto F
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aC
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD&64 != 0 {
		goto G
	}
	L = 262
H:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = L
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		q = d
		goto i
	}
	goto c
G:
	L = 6
	goto H
u:
	base.MemoryCopy(m, P, c+16, p)
	goto v
w:
	base.MemoryCopy(m, P+p, d+16, Q)
	goto x
}
func Fn3556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, af, ag, ah, ai, aj, v, k, ak, w, al, am, an, ao, ap int32
	var aq, ar, x, y, f, as, o, l, g, at, au, z, av, aw, A, p int32
	var B, ax, C, h, D, E, F, G, H, I, J, K, L, ay, N, q int32
	var O, P, r, az, aA, Q, R, aB, S, aC, aD, aE, aF, T, U, aG int32
	var V, aH, aI, aJ, W, i, X, aK, Y, aL, Z, aM, aN, aa, aO, aP int32
	var aQ, n, s, aR, j, aS, ab, aT, aU, aV, aW, aX, e, t, aY, aZ int32
	var a0, ac, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, u int32
	var be, ad, ae int32
	var bf int64
	_, _, _, _, _ = aX, a2, a4, a8, ba
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ag&8 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if ai == 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aj&64 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = v - 48
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ak - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(v-44)))
	if am&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao&6 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 0
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W != 0 {
		goto m
	}
n:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aO&8 == 0 {
		n = l0
		s = l1
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = l0
	s = l1
h:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aR&32 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aU&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aW&4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = c
d:
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	if bd != 0 {
		goto q
	}
	ae = s + 28
r:
	m.StepsLeft = b
	return ae
f:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq == 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1
	U = *(*int32)(unsafe.Add(a, _consts[119]))
	if U != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+56))
	V = aG
u:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, c, T)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aI == 1 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[118])) = l0
	goto g
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn4270(m, k)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + ar
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(as) < uint32(f) {
		goto x
	}
	if y&256 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + f*28
e:
	N = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(f) < uint32(N) {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r&1 != 0 {
		goto A
	}
	Q = r
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	R = *(*int32)(unsafe.Add(a, _consts[121]))
	if R == 1718 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD | 131072
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = S
	s = aC
	goto h
x:
	if y&262144 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l)+20))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if at&1 == 0 {
		goto D
	}
E:
	z = o << 4
	av = *(*int32)(unsafe.Add(a, uint32(l)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+60))
	A = av + aw
	if g == A {
		goto F
	}
	h = c + z
	D = 0
	E = g - o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = h + (A-g)<<4
	G = 40
	H = h + G
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F+G))) = I
	J = 32
	bf = *(*int64)(unsafe.Add(a, uint32(h+J)))
	*(*int64)(unsafe.Add(a, uint32(F+J))) = bf
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	K = D | I
	L = E + 1
	if L != 0 {
		h = h - 16
		D = K
		E = L
		goto G
	}
	if K&65280 == 0 {
		goto i
	}
H:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay | 524288
i:
	goto e
D:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au + g*28
	goto E
F:
	p = c + z + 41
	B = g - o
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax != 0 {
		goto H
	}
	C = B + 1
	if C != 0 {
		p = p - 16
		B = C
		goto I
	}
	goto i
y:
	q = f<<4 + c + 56
	O = f - N
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	P = O + 1
	if P != 0 {
		q = q + 16
		O = P
		goto J
	}
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[107]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+r)))
	Q = aA
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return aB | 1
t:
	V = U
	goto u
v:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto w
m:
	i = c + 48
	X = W
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aK == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aL - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	aa = X - 1
	if aa != 0 {
		i = i + 16
		X = aa
		goto K
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4270(m, j)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
p:
	aX = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[122]))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[117])) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[123])) = aZ
	*(*int32)(unsafe.Add(a, _consts[122])) = t
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = a0 - e
	if ac == 16384 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[124]))
	if 31 < uint32(a6) {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[125]))
	if ac == a7 {
		a8 = 11296748
		a9 = *(*int32)(unsafe.Add(a, _consts[126]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = a9
		*(*int32)(unsafe.Add(a, _consts[126])) = e
		ba = 11296752
		bb = *(*int32)(unsafe.Add(a, _consts[124]))
		*(*int32)(unsafe.Add(a, _consts[124])) = bb + 1
		goto d
	}
k:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
L:
	a1 = *(*int32)(unsafe.Add(a, _consts[127]))
	if 31 < uint32(a1) {
		goto k
	}
	a2 = 11296756
	a3 = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	*(*int32)(unsafe.Add(a, _consts[128])) = e
	a4 = 11296760
	a5 = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = a5 + 1
	goto d
q:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if be == 149 {
		ae = u
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = u
	ad = 11296016
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	m.StepsLeft = b
	return ad
}
func Fn3605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, f, ab, n, v, ac, F, ad, e, G, H, ae, o, af, ag, ah int32
	var w, ai, I, aj, J, ak, al, h, am, K, an, ao, x, ap, L, aq int32
	var c, ar, i, as, g, y, z, at, t, N, p, au, A, B, O, P int32
	var k, u, av, aw, Q, l, ax, ay, az, q, C, aA, aB, aC, aD, aE int32
	var R, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, s, aP, aQ, aR int32
	var aS, aT, aU, S, aV, T, aW, aX, j, U, aY, aZ, a0, a1, a2, D int32
	var a3, V, a4, W, a5, a6, a7, X int32
	var a8, a9 int64
	var d, Y, E, Z float64
	_, _ = aL, a0
	aa = m.G0
	f = aa - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ab
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ac&1 != 0 {
		goto k
	}
	if v != 10 {
		c = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	K = am - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K == 0 {
		goto l
	}
	x = h + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ap == 0 {
		c = x
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
	c = x
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch as - 1 {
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
	default:
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	Fn3619(m, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aV - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if a3 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4546(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = a7 + 28
t:
	m.G0 = f + 32
	m.StepsLeft = b
	return X
k:
	if v == 12 {
		goto u
	}
	e = n
	G = v
v:
	if G&255 == 10 {
		goto w
	}
	m.StepsLeft = b - 1
	o = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149698
	a8 = *(*int64)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = o
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if ai == 0 {
		c = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		c = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = e
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	e = F
	G = ad
	goto v
w:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	goto x
a:
	m.StepsLeft = b
	return 0
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a9
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = f + 16
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	m.StepsLeft = b - 1
	a0 = Fn4453(m, aZ, U, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	U = j
	goto h
s:
	m.StepsLeft = b - 1
	Fn3162(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	j = aS
	goto c
o:
	j = 1
	goto c
n:
	j = 0
	goto c
q:
	d = *(*float64)(unsafe.Add(a, uint32(i)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto y
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto z
	}
	s = base.I32_trunc_sat_f64_s(d)
i:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(s)) != 0 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn4556(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	j = s
	goto c
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	m.StepsLeft = b - 1
	aL = Fn4437(m, aK, r, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	if aD != 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, _consts[130]))
	r = aI
	goto e
p:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ay
	goto c
r:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < y {
		r = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y <= 47 {
		goto D
	}
E:
	t = g + 16
	N = f + 12
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = base.B2i32(au == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(t+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = p
		goto d
	}
	O = z - A
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	u = A + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	if z == u {
		goto G
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	Q = (aw - 48) & 255
	if 9 < uint32(Q) {
		l = p
		goto d
	}
	k = k*10 + Q
	u = u + 1
	goto F
D:
	if y != 45 {
		r = g
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((at-58)&255) < 246 {
		r = g
		goto e
	}
	goto E
H:
	if l == 0 {
		r = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = ax
	goto h
d:
	goto H
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av == 45 {
		goto I
	}
	if k < 0 {
		l = p
		goto d
	}
J:
	l = 1
	goto d
I:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - k
	goto J
A:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	goto B
C:
	if C&65280 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aE - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aH
	goto t
y:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = 0
	goto i
z:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Y)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto K
	}
	Z = E
L:
	s = base.I32_trunc_sat_f64_u(Z)
	goto i
K:
	Z = base.F64_add(base.F64_ceil(E), Y)
	goto L
}
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, g, Y, o, v, Z, E, aa, e, F, G, ab, p, ac, ad, ae int32
	var w, af, H, ag, I, ah, ai, i, aj, J, ak, al, x, am, K, an int32
	var c, ao, f, ap, h, y, z, aq, t, L, q, ar, A, B, N, O int32
	var k, u, as, at, P, l, au, av, aw, ax, r, C, ay, az, aA, aB int32
	var aC, Q, aD, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO, n int32
	var aP, aQ, aR, aS, aT, aU, R, aV, S, aW, aX, j, T, aY, aZ, a0 int32
	var a1, a2, U int32
	var a3, a4 int64
	var d, V, D, W float64
	_, _ = aR, a0
	X = m.G0
	g = X - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Y
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Z&1 != 0 {
		goto j
	}
	if v != 10 {
		c = o
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J == 0 {
		goto k
	}
	x = i + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if am == 0 {
		c = x
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
	c = x
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ao
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ap {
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
	case 9:
		goto t
	case 10:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3619(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = a2 + 28
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return U
j:
	if v == 12 {
		goto w
	}
	e = o
	F = v
x:
	if F&255 == 10 {
		goto y
	}
	m.StepsLeft = b - 1
	p = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 111669149698
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = p
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if af == 0 {
		c = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ag - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		c = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = e
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	e = E
	F = aa
	goto x
y:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
	goto z
a:
	m.StepsLeft = b
	return 0
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a4
	m.StepsLeft = b - 1
	Fn4869(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = g + 16
	goto b
g:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	m.StepsLeft = b - 1
	a0 = Fn4453(m, aZ, T, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	T = j
	goto g
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	m.StepsLeft = b - 1
	aR = Fn4437(m, aQ, n, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[130]))
	n = aO
	goto d
t:
	m.StepsLeft = b - 1
	Fn3162(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	j = aM
	goto c
p:
	j = 1
	goto c
o:
	j = 0
	goto c
r:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto B
	}
	s = base.I32_trunc_sat_f64_s(d)
h:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(s)) != 0 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn4556(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = s
	goto c
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB != 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[130]))
	n = aG
	goto d
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aw + 8
	goto l
q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	j = av
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < y {
		n = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y <= 47 {
		goto F
	}
G:
	t = h + 16
	L = g + 12
	q = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = base.B2i32(ar == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(t+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = q
		goto e
	}
	N = z - A
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= B) != 0 {
		l = q
		goto e
	}
	k = B - 48
	u = A + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	if z == u {
		goto I
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	P = (at - 48) & 255
	if 9 < uint32(P) {
		l = q
		goto e
	}
	k = k*10 + P
	u = u + 1
	goto H
F:
	if y != 45 {
		n = h
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((aq-58)&255) < 246 {
		n = h
		goto d
	}
	goto G
J:
	if l == 0 {
		n = h
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = au
	goto g
e:
	goto J
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if as == 45 {
		goto K
	}
	if k < 0 {
		l = q
		goto e
	}
L:
	l = 1
	goto e
K:
	if k-1 < 0 {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - k
	goto L
C:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	goto D
E:
	if C&65280 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aF
	goto v
A:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = 0
	goto h
B:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), V)), d)
	if base.F64_lt(D, float64(0)) != 0 {
		goto M
	}
	W = D
N:
	s = base.I32_trunc_sat_f64_u(W)
	goto h
M:
	W = base.F64_add(base.F64_ceil(D), V)
	goto N
}
func Fn3670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, t, au, av, aw, ax, f, ay, az, aA, i, aB, h, O, aC, j int32
	var aD, aE, u, aF, v, aG, aH, c, P, Q, aI, w, aJ, aK, R, S int32
	var x, T, U, V, aL, l, aM, e, W, aN, aO, n, o, aP, aQ, y int32
	var aR, X, z, A, B, Y, Z, aa, C, ab, D, aS, E, F, ac, aT int32
	var ad, G, ae, p, q, aU, af, aV, aW, ag, H, ah, I, r, aX, aY int32
	var ai, aj, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7, k, ak, a8, a9 int32
	var g, al, am, an, ba, J, ao, bb, s, bc, ap, bd, K, L, be, aq int32
	var bf, bg, N, bh, ar, bi, as, bj, bk, bl int32
	var bm, bn int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if au != 8 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = az + aA&-2
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay != aB {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= h {
		ai = h
		goto f
	}
	if 0 < h {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	if h != -1 {
		goto o
	}
	E = l
p:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F+(ac|aT)<<2)))
	if ad == -1 {
		goto g
	}
	G = ad + F
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae == e {
		I = G
		goto h
	}
	p = G
	q = ae
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aU != ac) != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != aV {
		goto i
	}
	m.StepsLeft = b - 1
	aW = Fn6380(m, q+16, e+16, af)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		I = p
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == -1 {
		goto g
	}
	H = ag + F
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah != e {
		p = H
		q = ah
		goto q
	}
	I = H
h:
	r = I
r:
	if r == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aY - r - 2
	g = r
c:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if al&65280 == 0 {
		s = g
		goto j
	}
	if al&255 == 10 {
		goto s
	}
	J = g
t:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
	s = J
j:
	bn = *(*int64)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = l0 + bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(ap))) = bn
b:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bh == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4546(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bl + 28
m:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn654(m, t, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 1
		goto b
	}
d:
	m.StepsLeft = b
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = ak - 1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if aq&65280 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
	goto b
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	m.StepsLeft = b - 1
	d = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a1, 0, i, l0+a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != l0+a6 {
		g = d
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a7 != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak != 1 {
		goto u
	}
	bm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(d))) = bm
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	goto b
f:
	aj = ai + f
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if aZ != 0 {
		g = aj
		goto c
	}
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&2 != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(O)))
		ai = aL
		goto f
	}
	if h&8 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = (aD+aE)<<4 + 48
	aF = *(*int32)(unsafe.Add(a, _consts[123]))
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(aF-v) < uint32(u) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = v + u
	c = v
	P = 2097928
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aI
	w = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if w&1 != 0 {
		goto x
	}
	R = w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	S = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if S != 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b
	return V | 1
v:
	m.StepsLeft = b - 1
	aG = Fn3126(m, u)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	c = aG
	P = 2360072
	goto w
x:
	aJ = *(*int32)(unsafe.Add(a, _consts[107]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+w)))
	R = aK
	goto y
z:
	x = c + 56
	T = S
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	U = T - 1
	if U != 0 {
		x = x + 16
		T = U
		goto B
	}
	goto A
o:
	W = -2 - h
	aN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aN*24) <= uint32(W) {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = aO + W
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == e {
		g = n
		goto c
	}
	if o == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != aQ {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != aR {
		goto e
	}
	X = 16
	z = 0
	if y == z {
		D = z
		goto l
	}
	A = o + X
	B = e + X
	Y = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z == aa {
		goto D
	}
	D = Z - aa
l:
	if D == 0 {
		g = n
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aS
	goto p
D:
	C = 1
	ab = Y - C
	if ab != 0 {
		A = A + C
		B = B + C
		Y = ab
		goto C
	}
	D = z
	goto l
g:
	r = 0
	goto r
s:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = am + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if ba == 0 {
		s = an
		goto j
	}
	J = an
	goto t
}
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, i, az, g, O, aA, j, aB, aC, u, aD, v, aE int32
	var aF, d, P, Q, aG, w, aH, aI, R, S, x, T, U, V, aJ, l int32
	var aK, e, W, aL, aM, n, o, aN, aO, y, aP, X, z, A, B, Y int32
	var Z, aa, C, ab, D, aQ, E, F, ac, aR, ad, G, ae, p, q, aS int32
	var af, aT, aU, ag, H, ah, I, r, aV, aW, ai, aj, aX, h, ak, al int32
	var am, aY, J, an, aZ, s, a0, ao, a1, a2, a3, a4, a5, a6, c, a7 int32
	var a8, ap, aq, ar, a9, K, as, ba, t, bb, at, bc, bd, k, au, be int32
	var bf, L, N, bg, av, bh, bi int32
	var bj, bk, bl int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = ax + ay&-2
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw != az {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= g {
		ai = g
		goto e
	}
	if 0 < g {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	if g != -1 {
		goto n
	}
	E = l
o:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F+(ac|aR)<<2)))
	if ad == -1 {
		goto f
	}
	G = ad + F
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae == e {
		I = G
		goto g
	}
	p = G
	q = ae
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aS != ac) != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != aT {
		goto h
	}
	m.StepsLeft = b - 1
	aU = Fn6380(m, q+16, e+16, af)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		I = p
		goto g
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == -1 {
		goto f
	}
	H = ag + F
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah != e {
		p = H
		q = ah
		goto p
	}
	I = H
g:
	r = I
q:
	if r == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aW - r - 2
	h = r
d:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak&65280 == 0 {
		s = h
		goto i
	}
	if ak&255 == 10 {
		goto r
	}
	J = h
s:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
	s = J
i:
	bj = *(*int64)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = l0 + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(ao))) = bj
	m.StepsLeft = b
	return l1 + 28
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.StepsLeft = b - 1
	c = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a3, 0, i, l0+a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+a8 {
		goto t
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bd != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au == 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au - 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if av&65280 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bi + 28
e:
	aj = ai + f
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if aX == 0 {
		goto a
	}
	h = aj
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g&2 != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(O)))
		ai = aJ
		goto e
	}
	if g&8 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = (aB+aC)<<4 + 48
	aD = *(*int32)(unsafe.Add(a, _consts[123]))
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(aD-v) < uint32(u) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = v + u
	d = v
	P = 776
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aG
	w = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if w&1 != 0 {
		goto x
	}
	R = w
y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	*(*int32)(unsafe.Add(a, _consts[118])) = d
	S = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if S != 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = b
	return V | 1
v:
	m.StepsLeft = b - 1
	aE = Fn3126(m, u)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		d = aE
		P = 262920
		goto w
	}
j:
	m.StepsLeft = b
	return 0
x:
	aH = *(*int32)(unsafe.Add(a, _consts[107]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+w)))
	R = aI
	goto y
z:
	x = d + 56
	T = S
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	U = T - 1
	if U != 0 {
		x = x + 16
		T = U
		goto B
	}
	goto A
n:
	W = -2 - g
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aL*24) <= uint32(W) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = aM + W
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == e {
		h = n
		goto d
	}
	if o == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN != aO {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != aP {
		goto c
	}
	X = 16
	z = 0
	if y == z {
		D = z
		goto k
	}
	A = o + X
	B = e + X
	Y = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z == aa {
		goto D
	}
	D = Z - aa
k:
	if D == 0 {
		h = n
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aQ
	goto o
D:
	C = 1
	ab = Y - C
	if ab != 0 {
		A = A + C
		B = B + C
		Y = ab
		goto C
	}
	D = z
	goto k
f:
	r = 0
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = al + 8
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aY == 0 {
		s = am
		goto i
	}
	J = am
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&65280 == 0 {
		t = c
		goto l
	}
	if ap&255 == 10 {
		goto E
	}
	K = c
F:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ba + 1
	t = K
l:
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(at))) = bk
	goto b
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq + 8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if a9 == 0 {
		t = ar
		goto l
	}
	K = ar
	goto F
u:
	bl = *(*int64)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, d, aF, c, V, W, X, Y, B, C, aG, p, aH, aI, aJ, Z int32
	var aa, aK, ab, s, aL, aM, aN, aO, D, aP, h, aQ, aR, aS, t, aT int32
	var ac, ad, aU, aV, i, aW, ae, af, ag, aX, E, ah, aY, u, aZ, a0 int32
	var q, ai, a1, a2, F, G, a3, aj, a4, a5, ak, a6, al, f, k, a7 int32
	var a8, g, H, I, a9, v, am, r, ba, J, K, an, ao, l, w, bb int32
	var bc, ap, n, bd, be, bf, bg, bh, e, aq, bi, bj, L, N, bk, ar int32
	var O, as, x, y, bl, at, bm, bn, au, P, av, Q, R, bo, o, bp int32
	var bq, br, aw, bs, ax, bt, ay, az, z, bu, bv, S, bw, T, bx, j int32
	var aA, aB, aC, by, U, aD, bz, A, bA int32
	var bB, bC, bD int64
	_ = bi
	aE = m.G0
	d = aE - 32
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aF
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch V - 7 {
	case 0:
		al = l0
		goto i
	default:
		B = l0
		C = V
	case 3:
		goto r
	}
s:
	if C != 8 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 0 {
		goto u
	}
	t = l1
v:
	if l2 == 1 {
		goto w
	}
	ad = t
x:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	m.StepsLeft = b - 1
	i = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, ad, 0, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if i != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	k = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch a7 - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	m.StepsLeft = b - 1
	be = Fn3166(m, f, k, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be - 4 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
j:
	j = 11295328
f:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA&65280 == 0 {
		A = j
		goto k
	}
	if aA&255 == 10 {
		goto F
	}
	U = j
G:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
	A = U
k:
	bD = *(*int64)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(c))) = bD
	goto e
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if Y == 7 {
		al = X
		goto i
	}
	B = X
	C = Y
	goto s
t:
	if C == 0 {
		goto H
	}
	p = B
I:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aH == 0 {
		goto J
	}
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if 2 <= uint32(aJ) {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto e
H:
	m.StepsLeft = b - 1
	Fn3165(m, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		p = 11295328
		goto I
	}
a:
	m.StepsLeft = b
	return
J:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
L:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Z == 10 {
		goto N
	}
	ab = p
	s = Z
O:
	if s == 0 {
		goto P
	}
	if s == 8 {
		goto Q
	}
	m.StepsLeft = b - 1
	aO = Fn656(m, s)
	a = m.M
	b = m.StepsLeft
	D = aO
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8393975, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto M
N:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	s = aK
	goto O
P:
	D = 8463158
	goto l
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	D = aN + 16
	goto l
u:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = 11295328
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aT == 1 {
		goto R
	}
	ac = 0
S:
	ad = t + ac
	goto x
R:
	ac = 16
	goto S
y:
	if i != c {
		goto T
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a0 != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai - 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if aj&65280 == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	goto c
T:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ae&65280 == 0 {
		u = i
		goto m
	}
	if ae&255 == 10 {
		goto V
	}
	E = i
W:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
	u = E
m:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	goto c
V:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = af + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aX == 0 {
		u = ag
		goto m
	}
	E = ag
	goto W
U:
	bC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	m.StepsLeft = b - 1
	Fn4869(m, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bp&4 != 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = ax + (bt|o)<<2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == -1 {
		goto Z
	}
	z = az + ax
	bu = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if o == bu {
		goto aa
	}
ab:
	ay = z + 12
	goto Y
d:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aq == 0 {
		goto ac
	}
	L = aq
ad:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(N+(bk|L)<<2)))
	if ar == -1 {
		goto n
	}
	O = ar + N
	as = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if as == e {
		Q = O
		goto o
	}
	x = O
	y = as
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bl != L) != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at != bm {
		goto p
	}
	m.StepsLeft = b - 1
	bn = Fn6380(m, y+16, e+16, at)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		Q = x
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if au == -1 {
		goto n
	}
	P = au + N
	av = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if av != e {
		x = P
		y = av
		goto ae
	}
	Q = P
o:
	R = Q
af:
	if R != 0 {
		j = R
		goto f
	}
	m.StepsLeft = b - 1
	Fn3157(m, e)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto j
C:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	k = bd + 8
	goto z
B:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < H {
		e = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H <= 47 {
		goto ag
	}
ah:
	v = g + 16
	am = d + 28
	r = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	J = base.B2i32(ba == 45)
	K = int32(*(*int8)(unsafe.Add(a, uint32(v+J))))
	if base.B2i32(K == 48)&base.B2i32(2 <= uint32(I)) != 0 {
		n = r
		goto b
	}
	an = I - J
	ao = 10
	if base.B2i32(ao < an)|base.B2i32(an == ao)&base.B2i32(51 <= K) != 0 {
		n = r
		goto b
	}
	l = K - 48
	w = J + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	if I == w {
		goto aj
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	ap = (bc - 48) & 255
	if 9 < uint32(ap) {
		n = r
		goto b
	}
	l = l*10 + ap
	w = w + 1
	goto ai
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a8
	goto g
ag:
	if H != 45 {
		e = g
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((a9-58)&255) < 246 {
		e = g
		goto d
	}
	goto ah
ak:
	if n != 0 {
		goto g
	}
	e = g
	goto d
b:
	goto ak
aj:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bb == 45 {
		goto al
	}
	if l < 0 {
		n = r
		goto b
	}
am:
	n = 1
	goto b
al:
	if l-1 < 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0 - l
	goto am
D:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bh
	goto g
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bg
	goto d
ac:
	m.StepsLeft = b - 1
	bi = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = bj
	goto ad
n:
	R = 0
	goto af
h:
	m.StepsLeft = b - 1
	Fn3155(m, T)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
X:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bq) <= uint32(o) {
		T = o
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = br + o<<4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bs == 0 {
		T = o
		goto h
	}
	j = aw
	goto f
an:
	if S != 0 {
		j = S
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = bw
	goto h
q:
	goto an
Z:
	S = 0
	goto q
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bv == 0 {
		S = z
		goto q
	}
	goto ab
F:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = aB + 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	if by == 0 {
		A = aC
		goto k
	}
	U = aC
	goto G
}
func Fn3870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, o, aw, j, r, ax, f, ay, d, y, z, az, s, O, p, aA int32
	var A, B, P, Q, k, t, aB, aC, R, l, aD, S, q, aE, aF, aG int32
	var T, aH, U, aI, V, W, u, aJ, aK, C, aL, aM, aN, X, aO, aP int32
	var D, E, aQ, Y, F, Z, v, w, aR, aa, aS, aT, ab, G, ac, H int32
	var ad, h, ae, aU, I, af, aV, aW, n, aX, J, aY, ag, aZ, ah, a0 int32
	var a1, ai, a2, aj, ak, a3, al, a4, e, a5, a6, a7, am, an, K, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, g int32
	var i, bo, L, bp, ao, bq, ap, br, bs, bt, bu, aq, bv, ar, as, bw int32
	var at, bx, x, by, bz, c int32
	var N, bA, au float64
	_ = aO
	av = m.G0
	o = av - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aw
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ax == 7 {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bj&1 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bm = Fn3869(m, r, j, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	i = bm
f:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bp == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4546(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
m:
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	if bt != 0 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq != 18 {
		goto v
	}
	if i != 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bw == 1 {
		x = as
		goto g
	}
	c = as
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	by = Fn3194(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = by
	goto a
c:
	i = g ^ 1
	goto f
e:
	g = 1
	goto c
s:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ay - 4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	m.StepsLeft = b - 1
	aL = Fn3867(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	if aN == 0 {
		h = aL
		goto i
	}
	i = 0
	goto f
i:
	ae = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aU&ae == 0 {
		goto z
	}
	if h == 0 {
		i = ae
		goto f
	}
	e = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a5 - 3 {
	case 0:
		goto e
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	default:
	}
I:
	g = 0
	goto c
h:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		goto J
	}
	D = X
K:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E+(aQ|D)<<2)))
	if Y == -1 {
		goto n
	}
	F = Y + E
	Z = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if Z == d {
		H = F
		goto o
	}
	v = F
	w = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(aR != D) != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != aS {
		goto p
	}
	m.StepsLeft = b - 1
	aT = Fn6380(m, w+16, d+16, aa)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		H = v
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ab == -1 {
		goto n
	}
	G = ab + E
	ac = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ac != d {
		v = G
		w = ac
		goto L
	}
	H = G
o:
	ad = H
M:
	h = ad
	goto i
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aE&4 != 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = U + (aI|q)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto j
	}
	u = W + U
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if q == aJ {
		goto P
	}
Q:
	V = u + 12
	goto O
x:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	q = S
	goto q
y:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < y {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y <= 47 {
		goto R
	}
S:
	s = d + 16
	O = o + 12
	p = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	A = base.B2i32(aA == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(s+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = p
		goto d
	}
	P = z - A
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	t = A + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	if z == t {
		goto U
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	R = (aC - 48) & 255
	if 9 < uint32(R) {
		l = p
		goto d
	}
	k = k*10 + R
	t = t + 1
	goto T
R:
	if y != 45 {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((az-58)&255) < 246 {
		goto h
	}
	goto S
V:
	if l == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aD
	goto q
d:
	goto V
U:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 45 {
		goto W
	}
	if k < 0 {
		l = p
		goto d
	}
X:
	l = 1
	goto d
W:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - k
	goto X
Y:
	h = C
	goto i
k:
	goto Y
j:
	C = 0
	goto k
N:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aF) <= uint32(q) {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = aG + q<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aH != 0 {
		C = T
		goto k
	}
	goto j
P:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aK == 0 {
		C = u
		goto k
	}
	goto Q
b:
	m.StepsLeft = b
	return 0
J:
	m.StepsLeft = b - 1
	aO = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aP
	goto K
n:
	ad = 0
	goto M
z:
	I = 0
	if h == I {
		n = I
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(af) < 2 {
		n = I
		goto l
	}
	if af != 10 {
		n = 1
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	n = base.B2i32(aW != 1)
l:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if aY == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4546(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 18 {
		goto Z
	}
	if n != 0 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a3 != 1 {
		c = ak
		goto a
	}
	x = ak
	goto g
ab:
	if n == 0 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a4 == 1 {
		x = al
		goto g
	}
	c = al
	goto a
Z:
	if ai == 34 {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto ad
	}
	aj = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = aj
	c = l1 + 28
	goto a
ad:
	aj = 3
	goto ae
aa:
	c = l1 + 56
	goto a
ac:
	c = l1 + 56
	goto a
H:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bi + 8
	goto A
G:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	g = base.B2i32(bh != 0)
	goto c
F:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if bd == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	be = Fn4585(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	g = be
	goto c
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	g = base.B2i32(ba != 0)
	goto c
D:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if 1 < uint32(an) {
		goto e
	}
	K = 0
	if an == K {
		g = K
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if a8 == 48 {
		g = K
		goto c
	}
	goto e
C:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(N, N) != 0 {
		goto af
	}
	au = N
ag:
	if base.F64_ne(au, float64(0)) != 0 {
		goto e
	}
	goto I
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a6 != 0)
	goto c
af:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(e)))
	au = bA
	goto ag
t:
	m.StepsLeft = b - 1
	bk = Fn3868(m, r, j, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	i = bk
	goto f
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bu
	goto a
ah:
	if i == 0 {
		goto ai
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bx != 1 {
		c = at
		goto a
	}
	x = at
	goto g
v:
	if aq == 34 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto aj
	}
	ar = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+bv)+8)) = ar
	c = l1 + 28
	goto a
aj:
	ar = 3
	goto ak
w:
	c = l1 + 56
	goto a
ai:
	c = l1 + 56
	goto a
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, o, aA, j, aB, r, aC, P, Q, aD, y, aE, aF, aG, aH, aI int32
	var R, f, aJ, d, z, A, aK, s, S, p, aL, B, C, T, U, k int32
	var t, aM, aN, V, l, aO, W, q, aP, aQ, aR, X, aS, Y, aT, Z int32
	var aa, u, aU, aV, D, aW, aX, aY, ab, aZ, a0, E, F, a1, ac, G int32
	var ad, v, w, a2, ae, a3, a4, af, H, ag, I, ah, h, ai, a5, J int32
	var aj, a6, a7, n, a8, K, a9, ak, ba, al, bb, bc, am, bd, an, ao int32
	var be, ap, bf, e, bg, bh, bi, aq, ar, L, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, g, i, bu, N, bv, as, bw, at, bx, by, bz int32
	var bA, au, bB, av, aw, bC, ax, bD, x, bE, bF, c int32
	var O, bG, ay float64
	_ = aZ
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch aC - 7 {
	case 0:
		R = r
		goto m
	default:
		y = r
	case 3:
		goto t
	}
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aE&1 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aH = Fn3869(m, y, j, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	i = aH
f:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bv == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bw - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4546(m, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
n:
	bz = *(*int32)(unsafe.Add(a, _consts[11]))
	if bz != 0 {
		goto w
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au != 18 {
		goto x
	}
	if i != 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bC == 1 {
		x = aw
		goto g
	}
	c = aw
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	bE = Fn3194(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	c = bE
	goto a
m:
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch aJ - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	m.StepsLeft = b - 1
	aW = Fn3867(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	if aY == 0 {
		h = aW
		goto i
	}
	i = 0
	goto f
t:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = P + 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if aD == 7 {
		R = Q
		goto m
	}
	y = Q
	goto u
v:
	m.StepsLeft = b - 1
	aF = Fn3868(m, y, j, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		i = aF
		goto f
	}
b:
	m.StepsLeft = b
	return 0
i:
	ai = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a5&ai == 0 {
		goto B
	}
	if h == 0 {
		i = ai
		goto f
	}
	e = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bg - 3 {
	case 0:
		goto e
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
K:
	g = 0
c:
	i = g ^ 1
	goto f
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab == 0 {
		goto L
	}
	E = ab
M:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(F+(a1|E)<<2)))
	if ac == -1 {
		goto o
	}
	G = ac + F
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == d {
		I = G
		goto p
	}
	v = G
	w = ad
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(a2 != E) != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != a3 {
		goto q
	}
	m.StepsLeft = b - 1
	a4 = Fn6380(m, w+16, d+16, ae)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		I = v
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if af == -1 {
		goto o
	}
	H = af + F
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ag != d {
		v = H
		w = ag
		goto N
	}
	I = H
p:
	ah = I
O:
	h = ah
	goto i
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aP&4 != 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = Y + (aT|q)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		goto j
	}
	u = aa + Y
	aU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if q == aU {
		goto R
	}
S:
	Z = u + 12
	goto Q
z:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	q = W
	goto r
A:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto T
	}
U:
	s = d + 16
	S = o + 12
	p = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = base.B2i32(aL == 45)
	C = int32(*(*int8)(unsafe.Add(a, uint32(s+B))))
	if base.B2i32(C == 48)&base.B2i32(2 <= uint32(A)) != 0 {
		l = p
		goto d
	}
	T = A - B
	U = 10
	if base.B2i32(U < T)|base.B2i32(T == U)&base.B2i32(51 <= C) != 0 {
		l = p
		goto d
	}
	k = C - 48
	t = B + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	if A == t {
		goto W
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	V = (aN - 48) & 255
	if 9 < uint32(V) {
		l = p
		goto d
	}
	k = k*10 + V
	t = t + 1
	goto V
T:
	if z != 45 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aK-58)&255) < 246 {
		goto h
	}
	goto U
X:
	if l == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aO
	goto r
d:
	goto X
W:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aM == 45 {
		goto Y
	}
	if k < 0 {
		l = p
		goto d
	}
Z:
	l = 1
	goto d
Y:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0 - k
	goto Z
aa:
	h = D
	goto i
k:
	goto aa
j:
	D = 0
	goto k
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aQ) <= uint32(q) {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = aR + q<<4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aS != 0 {
		D = X
		goto k
	}
	goto j
R:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aV == 0 {
		D = u
		goto k
	}
	goto S
L:
	m.StepsLeft = b - 1
	aZ = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = a0
	goto M
o:
	ah = 0
	goto O
B:
	J = 0
	if h == J {
		n = J
		goto l
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(aj) < 2 {
		n = J
		goto l
	}
	if aj != 10 {
		n = 1
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	n = base.B2i32(a7 != 1)
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if a9 == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ba - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4546(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am != 18 {
		goto ab
	}
	if n != 0 {
		goto ac
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if be != 1 {
		c = ao
		goto a
	}
	x = ao
	goto g
ad:
	if n == 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bf == 1 {
		x = ap
		goto g
	}
	c = ap
	goto a
ab:
	if am == 34 {
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto af
	}
	an = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+8)) = an
	c = l1 + 28
	goto a
af:
	an = 3
	goto ag
ac:
	c = l1 + 56
	goto a
ae:
	c = l1 + 56
	goto a
ah:
	g = 1
	goto c
e:
	goto ah
J:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bt + 8
	goto C
I:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	g = base.B2i32(bs != 0)
	goto c
H:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if bo == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	bp = Fn4585(m, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	g = bp
	goto c
G:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	g = base.B2i32(bl != 0)
	goto c
F:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if 1 < uint32(ar) {
		goto e
	}
	L = 0
	if ar == L {
		g = L
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if bj == 48 {
		g = L
		goto c
	}
	goto e
E:
	O = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(O, O) != 0 {
		goto ai
	}
	ay = O
aj:
	if base.F64_ne(ay, float64(0)) != 0 {
		goto e
	}
	goto K
D:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(bh != 0)
	goto c
ai:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bG = *(*float64)(unsafe.Add(a, uint32(e)))
	ay = bG
	goto aj
w:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bA
	goto a
ak:
	if i == 0 {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bD != 1 {
		c = ax
		goto a
	}
	x = ax
	goto g
x:
	if au == 34 {
		goto ak
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto am
	}
	av = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l0+bB)+8)) = av
	c = l1 + 28
	goto a
am:
	av = 3
	goto an
y:
	c = l1 + 56
	goto a
al:
	c = l1 + 56
	goto a
}
func Fn3877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, o, av, y, aw, r, ax, O, P, ay, z, az, aA, aB, aC, aD int32
	var Q, f, i, aE, d, A, B, aF, s, R, p, aG, C, D, S, T int32
	var j, t, aH, aI, U, k, aJ, V, aK, aL, E, F, aM, W, G, X int32
	var u, v, aN, Y, aO, aP, Z, H, aa, I, ab, ac, q, aQ, aR, aS int32
	var ad, aT, ae, aU, af, ag, w, aV, aW, J, aX, aY, aZ, a0, h, ah int32
	var a1, K, ai, a2, a3, l, aj, a4, ak, al, a5, am, a6, e, a7, a8 int32
	var a9, an, ao, L, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, g int32
	var n, bl, bm, ap, bn, aq, ar, bo, as, bp, x, bq, br, c int32
	var N, bs, at float64
	_ = aK
	au = m.G0
	o = au - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ax - 7 {
	case 0:
		Q = r
		goto l
	default:
		z = r
	case 3:
		goto r
	}
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if az&1 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aC = Fn3869(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	n = aC
h:
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	if bl == 0 {
		goto u
	}
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bm
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	bq = Fn3194(m, l0, x)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	c = bq
	goto a
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap != 18 {
		goto w
	}
	if n != 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bo == 1 {
		x = ar
		goto f
	}
	c = ar
	goto a
l:
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aE - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	aY = Fn3867(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a0 != 0 {
		goto v
	}
	h = aY
m:
	ah = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1&ah == 0 {
		goto C
	}
	if h == 0 {
		n = ah
		goto h
	}
	e = h
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a7 - 3 {
	case 0:
		goto e
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	default:
	}
L:
	g = 0
b:
	n = g ^ 1
	goto h
r:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = O + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if ay == 7 {
		Q = P
		goto l
	}
	z = P
	goto s
t:
	m.StepsLeft = b - 1
	aA = Fn3868(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		n = aA
		goto h
	}
d:
	m.StepsLeft = b
	return 0
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aX + 8
	goto y
n:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aQ&4 != 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = ae + (aU|q)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == -1 {
		goto i
	}
	w = ag + ae
	aV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if q == aV {
		goto O
	}
P:
	af = w + 12
	goto N
z:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	q = ac
	goto n
A:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A <= 47 {
		goto Q
	}
R:
	s = d + 16
	R = o + 12
	p = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = base.B2i32(aG == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(s+C))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(B)) != 0 {
		k = p
		goto c
	}
	S = B - C
	T = 10
	if base.B2i32(T < S)|base.B2i32(S == T)&base.B2i32(51 <= D) != 0 {
		k = p
		goto c
	}
	j = D - 48
	t = C + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	if B == t {
		goto T
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	U = (aI - 48) & 255
	if 9 < uint32(U) {
		k = p
		goto c
	}
	j = j*10 + U
	t = t + 1
	goto S
g:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		goto U
	}
	E = V
V:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F+(aM|E)<<2)))
	if W == -1 {
		goto o
	}
	G = W + F
	X = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if X == d {
		I = G
		goto p
	}
	u = G
	v = X
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aN != E) != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y != aO {
		goto q
	}
	m.StepsLeft = b - 1
	aP = Fn6380(m, v+16, d+16, Y)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		I = u
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto o
	}
	H = Z + F
	aa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aa != d {
		u = H
		v = aa
		goto W
	}
	I = H
p:
	ab = I
X:
	h = ab
	goto m
Q:
	if A != 45 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aF-58)&255) < 246 {
		goto g
	}
	goto R
Y:
	if k == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aJ
	goto n
c:
	goto Y
T:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH == 45 {
		goto Z
	}
	if j < 0 {
		k = p
		goto c
	}
aa:
	k = 1
	goto c
Z:
	if j-1 < 0 {
		k = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - j
	goto aa
U:
	m.StepsLeft = b - 1
	aK = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aL
	goto V
o:
	ab = 0
	goto X
ab:
	h = J
	goto m
j:
	goto ab
i:
	J = 0
	goto j
M:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aR) <= uint32(q) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = aS + q<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if aT != 0 {
		J = ad
		goto j
	}
	goto i
O:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aW == 0 {
		J = w
		goto j
	}
	goto P
C:
	K = 0
	if h == K {
		l = K
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ai) < 2 {
		l = K
		goto k
	}
	if ai != 10 {
		l = 1
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	l = base.B2i32(a3 != 1)
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj != 18 {
		goto ac
	}
	if l != 0 {
		goto ad
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a5 != 1 {
		c = al
		goto a
	}
	x = al
	goto f
ae:
	if l == 0 {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a6 == 1 {
		x = am
		goto f
	}
	c = am
	goto a
ac:
	if aj == 34 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto ag
	}
	ak = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = ak
	c = l1 + 28
	goto a
ag:
	ak = 3
	goto ah
ad:
	c = l1 + 56
	goto a
af:
	c = l1 + 56
	goto a
ai:
	g = 1
	goto b
e:
	goto ai
K:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bk + 8
	goto D
J:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	g = base.B2i32(bj != 0)
	goto b
I:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if bf == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	bg = Fn4585(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	g = bg
	goto b
H:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	g = base.B2i32(bc != 0)
	goto b
G:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 1 < uint32(ao) {
		goto e
	}
	L = 0
	if ao == L {
		g = L
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if ba == 48 {
		g = L
		goto b
	}
	goto e
F:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(N, N) != 0 {
		goto aj
	}
	at = N
ak:
	if base.F64_ne(at, float64(0)) != 0 {
		goto e
	}
	goto L
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a8 != 0)
	goto b
aj:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	bs = *(*float64)(unsafe.Add(a, uint32(e)))
	at = bs
	goto ak
al:
	if n == 0 {
		goto am
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bp != 1 {
		c = as
		goto a
	}
	x = as
	goto f
w:
	if ap == 34 {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto an
	}
	aq = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = aq
	c = l1 + 28
	goto a
an:
	aq = 3
	goto ao
x:
	c = l1 + 56
	goto a
am:
	c = l1 + 56
	goto a
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, l, v, w, x, V, W, c, p, y, X, d, z, A, Y, f int32
	var Z, aa, B, i, C, ab, D, ac, h, ad, E, ae, af, ag, ah, q int32
	var ai, aj, ak, r, al, am, an, ao, ap, aq, ar, as, F, at, g, au int32
	var av, G, j, H, aw, I, ax, s, k, J, ay, az, aA, K, aB, aC int32
	var aD, aE, n, aF, aG, L, aH, aI, aJ, aK, N, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, O, aT, P, Q, aU, R, t, aV, aW, aX, aY, S, o int32
	var aZ, a0, a1, a2, T, a3, u, a4, a5, a6, e int32
	var a7, a8, a9, ba int64
	_ = ao
	U = m.G0
	l = U - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 0 {
		goto j
	}
	c = w
	p = x
k:
	if p&255 == 10 {
		goto l
	}
	d = c
	z = p
m:
	switch z&255 - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 10 {
		goto p
	}
	R = d
	t = P
q:
	switch t {
	case 0:
		S = 8463158
		goto e
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	aY = Fn656(m, t)
	a = m.M
	b = m.StepsLeft
	o = aY
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+12)) = -1
	a2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a2 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a3 != 1 {
		e = T
		goto b
	}
	u = T
f:
	m.StepsLeft = b - 1
	a4 = Fn3194(m, l0, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = a4
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	Fn3171(m, v, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
		c = 11295328
		p = W
		goto k
	}
a:
	m.StepsLeft = b
	return 0
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = a6
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+256))
	if am == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aQ = Fn3647(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	if aS != 0 {
		goto c
	}
	if aQ != 0 {
		goto v
	}
	e = l1 + 28
	goto b
n:
	if c != d {
		goto w
	}
	m.StepsLeft = b - 1
	f = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a7
	B = f
	i = f + 8
	C = 2
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(D))) = a8
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ad) < 2 {
		goto y
	}
	m.StepsLeft = b - 1
	E = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if af&64 != 0 {
		q = E
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	q = ah
g:
	m.StepsLeft = b - 1
	ai = Fn4429(m, q, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+12)) = ai
	e = l1 + 28
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	d = y + 8
	z = X
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	B = A
	i = d
	C = Y + 1
	goto x
y:
	q = h
	goto g
u:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(an) < 1073741824 {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn4279(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	if aq == 0 {
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto c
h:
	if c != d {
		goto z
	}
	m.StepsLeft = b - 1
	g = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a9
	G = g
	j = g + 8
	H = 2
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(I))) = ba
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if k == 0 {
		n = s
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(J) < 2 {
		n = s
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ay&64 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J - 1
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
	K = aA
C:
	m.StepsLeft = b - 1
	aB = Fn4433(m, K)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	m.StepsLeft = b - 1
	L = m.T0[aG].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if aI == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn4429(m, L, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+12)) = aM
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aP + 28
	goto b
z:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	j = d
	H = at + 1
	goto A
B:
	K = k
	goto C
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+12)) = -1
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	if aK != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aL == 1 {
		u = N
		goto f
	}
	e = N
	goto b
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aT == 1 {
		u = O
		goto f
	}
	e = O
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	t = aU
	goto q
e:
	o = S
	goto d
s:
	S = 8477279
	goto e
r:
	o = 8481381
	goto d
t:
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = aX + 16
	goto d
}
func Fn3926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, c, d, af, o, ag, ah, w, x, ai, aj, y, ak, al, am int32
	var z, h, an, p, l, i, ao, ap, A, aq, ar, B, q, C, as, D int32
	var j, E, F, G, H, I, J, K, L, N, at, au, O, r, P, Q int32
	var s, av, aw, R, ax, ay, az, aA, aB, S, k, T, aC, U, aD, V int32
	var aE, aF, W, t, aG, aH, aI, e, u, aJ, aK, aL, X, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, g, aZ, Y, a0, Z, a1 int32
	var aa, a2, ab, ac, a3, a4, v, a5, ad, n int32
	var a6 int64
	_, _, _, _, _ = aI, aN, aP, aT, aV
	ae = m.G0
	f = ae - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&536872960 == 0 {
		goto e
	}
	if o&2048 != 0 {
		goto j
	}
	w = o
k:
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x|base.B2i32(w&536870912 == 0) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3150(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	y = aj
m:
	if y == 0 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t&134479872 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = c
b:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aY == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Z == 26 {
		goto u
	}
	ab = g
	ac = Z
v:
	if ac&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a4 != 0 {
		goto w
	}
	n = l1 + 28
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if am == 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aA == 1 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[118])) = l0
	goto p
j:
	m.StepsLeft = b - 1
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
		w = ah
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	y = x
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) < uint32(h) {
		goto A
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if au&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + h*28
f:
	O = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(h) < uint32(O) {
		goto B
	}
C:
	s = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if s&1 != 0 {
		goto D
	}
	R = s
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	n = ax | 1
	goto d
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if ao&1 == 0 {
		goto F
	}
G:
	A = p << 4
	aq = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+60))
	B = aq + ar
	if i == B {
		goto H
	}
	j = c + A
	E = 0
	F = i - p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = j + (B-i)<<4
	H = 40
	I = j + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = J
	K = 32
	a6 = *(*int64)(unsafe.Add(a, uint32(j+K)))
	*(*int64)(unsafe.Add(a, uint32(G+K))) = a6
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	L = E | J
	N = F + 1
	if N != 0 {
		j = j - 16
		E = L
		F = N
		goto I
	}
	if L&65280 == 0 {
		goto g
	}
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at | 524288
g:
	goto f
F:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + i*28
	goto G
H:
	q = c + A + 41
	C = i - p
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as != 0 {
		goto J
	}
	D = C + 1
	if D != 0 {
		q = q - 16
		C = D
		goto K
	}
	goto g
B:
	r = h<<4 + c + 56
	P = h - O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	Q = P + 1
	if Q != 0 {
		r = r + 16
		P = Q
		goto L
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, _consts[107]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s)))
	R = aw
	goto E
y:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto z
q:
	k = c + 48
	T = S
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if aC == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aD - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	W = T - 1
	if W != 0 {
		k = k + 16
		T = W
		goto M
	}
	goto r
s:
	if t&134217728 != 0 {
		goto N
	}
O:
	if t&262144 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	goto b
N:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto O
P:
	aI = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[122]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[117])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, _consts[123])) = aK
	*(*int32)(unsafe.Add(a, _consts[122])) = u
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = aL - e
	if X == 16384 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[124]))
	if 31 < uint32(aR) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[125]))
	if X == aS {
		aT = 11296748
		aU = *(*int32)(unsafe.Add(a, _consts[126]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
		*(*int32)(unsafe.Add(a, _consts[126])) = e
		aV = 11296752
		aW = *(*int32)(unsafe.Add(a, _consts[124]))
		*(*int32)(unsafe.Add(a, _consts[124])) = aW + 1
		goto b
	}
i:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
Q:
	aM = *(*int32)(unsafe.Add(a, _consts[127]))
	if 31 < uint32(aM) {
		goto i
	}
	aN = 11296756
	aO = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, _consts[128])) = e
	aP = 11296760
	aQ = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = aQ + 1
	goto b
t:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if a1&2 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	ac = a2
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if a5 == 149 {
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = v
	ad = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	n = ad
	goto d
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, w, n, aa, ab, o, ac, k, ad, x, y, ae, p, c, af, z int32
	var d, ag, e, ah, l, ai, j, q, aj, ak, r, A, al, am, f, s int32
	var an, B, ao, ap, aq, t, ar, C, as, D, at, au, E, av, g, aw int32
	var F, ax, G, ay, H, az, I, J, aA, K, aB, aC, h, aD, L, aE int32
	var N, aF, O, aG, P, Q, aH, aI, aJ, aK, u, aL, R, aM, S, aN int32
	var aO, aP, i, aQ, T, aR, U, aS, V, aT, W, X, aU, v, aV, Y int32
	var aW, aX int32
	var aY int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if n&1 != 0 {
		goto i
	}
	o = n
j:
	if o != 0 {
		p = o
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+76))
	m.StepsLeft = b - 1
	k = Fn4433(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if y&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = k
	p = k
h:
	c = l0 + Z
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = af + z&-8
	if z&1 != 0 {
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	T = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U == 26 {
		goto n
	}
	W = i
	X = U
o:
	if X&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if Y&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 28
i:
	aa = *(*int32)(unsafe.Add(a, _consts[107]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+n)))
	o = ab
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	ae = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(ae+y))) = k
	p = k
	goto h
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ag != 10 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aC == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aD - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 26 {
		goto r
	}
	P = h
	Q = N
s:
	if Q&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, P)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aJ&6 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aL == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aM - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l == 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&6 != 0 {
		goto u
	}
	if l == 1 {
		f = j
		goto c
	}
	r = l0 + j
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if A != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3623(m, j, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 11295328
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if B&65280 != 0 {
		goto w
	}
x:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == E {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F == 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == 26 {
		goto z
	}
	I = g
	J = G
A:
	if J&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4530(m, I)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto b
t:
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aY
	goto f
u:
	if l == 2 {
		goto B
	}
	q = l0 + j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aj != 10 {
		f = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	f = ak + 8
	goto c
B:
	f = l0 + j
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	f = am + 8
	goto c
v:
	if A == 10 {
		goto C
	}
	f = r
	goto c
w:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
	goto x
y:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ay&2 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = az
	goto A
q:
	m.StepsLeft = b - 1
	Fn4546(m, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aF&2 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	Q = aG
	goto s
m:
	m.StepsLeft = b - 1
	Fn4546(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
n:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if aS&2 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	X = aT
	goto o
}
func Fn4076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, h, aA, d, aB, f, t, g, J, aC, aD, u, v, aE, K, w int32
	var L, k, l, aF, N, aG, aH, O, x, P, y, n, aI, Q, aJ, R int32
	var aK, aL, S, aM, T, U, aN, V, aO, aP, o, aQ, aR, aS, W, aT int32
	var X, aU, Y, Z, p, aV, aW, i, aa, aX, ab, ac, aY, ad, aZ, j int32
	var z, ae, a0, af, A, ag, q, r, a1, ah, a2, a3, ai, B, aj, C int32
	var s, ak, a4, al, am, a5, an, a6, a7, ao, D, E, F, a8, ap, a9 int32
	var aq, ba, bb, bc, G, bd, ar, be, as, bf, bg, bh, at, au, bi, bj int32
	var H, bk, I, bl, av, bm, aw, bn, bo, bp, ax, ay, bq, br, bs, e int32
	var bt, bu, c int32
	_ = aC
	az = m.G0
	h = az - 16
	m.G0 = h
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + aB
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t == 6 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP != 0 {
		goto s
	}
	if uint32(t) <= 2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ao
	E = a7 * 24
	F = ao + 20
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a8 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a9&64 != 0 {
		goto v
	}
	aq = 262
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	m.StepsLeft = b - 1
	ba = Fn4601(m, f, h)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if ba != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bd == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = be - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4546(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
h:
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	if bh != 0 {
		goto i
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at == 18 {
		goto x
	}
	if at == 34 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = 3
	c = l1 + 28
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	bt = Fn3194(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	c = bt
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J == 0 {
		goto z
	}
	u = J
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(v+(aE|u)<<2)))
	if K == -1 {
		goto j
	}
	w = K + v
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L == g {
		y = w
		goto k
	}
	k = w
	l = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aF != u) != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N != aG {
		goto l
	}
	m.StepsLeft = b - 1
	aH = Fn6380(m, l+16, g+16, N)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		y = k
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == -1 {
		goto j
	}
	x = O + v
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P != g {
		k = x
		l = P
		goto B
	}
	y = x
k:
	n = y
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aI == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4827(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S != 18 {
		goto D
	}
	if n != 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aN != 1 {
		c = U
		goto a
	}
	e = U
	goto b
z:
	m.StepsLeft = b - 1
	aC = Fn4386(m, g)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = aD
	goto A
j:
	n = 0
	goto C
c:
	m.StepsLeft = b
	return 0
F:
	if n == 0 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aO == 1 {
		e = V
		goto b
	}
	c = V
	goto a
D:
	if S == 34 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto H
	}
	T = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = T
	c = l1 + 28
	goto a
H:
	T = 3
	goto I
E:
	c = l1 + 56
	goto a
G:
	c = l1 + 56
	goto a
i:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bs
	goto a
f:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bl == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bm - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4546(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
n:
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	if bp != 0 {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 18 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bq == 1 {
		e = ay
		goto b
	}
	c = ay
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto f
s:
	if t != 4 {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 != 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = X + (aU|o)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto d
	}
	p = Z + X
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aV {
		goto N
	}
O:
	Y = p + 12
	goto M
P:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 18 {
		goto Q
	}
	if i != 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aY == 1 {
		e = ac
		goto b
	}
	c = ac
	goto a
e:
	goto P
d:
	i = 0
	goto e
L:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aR) <= uint32(o) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = aS + o<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aT != 0 {
		i = W
		goto e
	}
	goto d
N:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aW == 0 {
		i = p
		goto e
	}
	goto O
S:
	if i == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aZ == 1 {
		e = ad
		goto b
	}
	c = ad
	goto a
Q:
	if aa == 34 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto U
	}
	ab = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l0+aX)+8)) = ab
	c = l1 + 28
	goto a
U:
	ab = 3
	goto V
R:
	c = l1 + 56
	goto a
T:
	c = l1 + 56
	goto a
t:
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z+(ae|a0)<<2)))
	if af == -1 {
		goto o
	}
	A = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ag == j {
		C = A
		goto p
	}
	q = A
	r = ag
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(a1 != ae) != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ah != a2 {
		goto q
	}
	m.StepsLeft = b - 1
	a3 = Fn6380(m, r+16, j+16, ah)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		C = q
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ai == -1 {
		goto o
	}
	B = ai + z
	aj = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aj != j {
		q = B
		r = aj
		goto W
	}
	C = B
p:
	s = C
X:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto Y
	}
	if s != 0 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a5 == 1 {
		e = am
		goto b
	}
	c = am
	goto a
o:
	s = 0
	goto X
aa:
	if s == 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if a6 == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Y:
	if ak == 34 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto ac
	}
	al = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = al
	c = l1 + 28
	goto a
ac:
	al = 3
	goto ad
Z:
	c = l1 + 56
	goto a
ab:
	c = l1 + 56
	goto a
x:
	c = l1 + 56
	goto a
g:
	H = 24
	D = D + H
	E = E - H
	F = F + H
	goto u
v:
	aq = 6
	goto w
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bi == 1 {
		e = au
		goto b
	}
	c = au
	goto a
ae:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+br)+8)) = 2
	c = l1 + 28
	goto a
J:
	if ax != 34 {
		goto ae
	}
	c = l1 + 56
	goto a
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, z, f, i, l, R, S, n, A, T, U, c, g, j, o int32
	var V, W, p, B, X, Y, d, h, k, q, Z, aa, r, C, ab, ac int32
	var e, ad, ae, af, s, ag, D, ah, E, ai, aj, ak, al, t, am, F int32
	var an, G, ao, ap, aq, ar, u, as, H, at, I, au, av, aw, ax, ay int32
	var az, aA, aB, aC, v, aD, J, aE, K, aF, aG, aH, aI, aJ, aK, w int32
	var aL, L, aM, N, aN, aO, aP, aQ, aR, aS, x, aT, O, aU, P, aV int32
	var aW, aX, aY, aZ int32
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto l
	}
	if i != 8 {
		goto m
	}
	n = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if A != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3623(m, f, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = 11295328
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3623(m, g, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = 11295328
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3171(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = 11295328
d:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	if ad != 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, _consts[131]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<2)))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32, int32, int32))(m, z, c, d, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aB&6 == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aD == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aE - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aH&6 != 0 {
		goto v
	}
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aJ&6 == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aL == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aM - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aP&6 != 0 {
		goto x
	}
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aR&6 == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aT == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aU - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aX == 1 {
		goto z
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 56
l:
	if i == 2 {
		goto A
	}
	l = l0 + f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 10 {
		c = l
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	c = S + 8
	goto b
A:
	c = l0 + f
	goto b
m:
	if i != 1 {
		c = y
		goto b
	}
	c = f
	goto b
n:
	if A != 10 {
		c = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	c = T + 8
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	if j == 2 {
		goto B
	}
	o = l0 + g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if V != 10 {
		d = o
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	d = W + 8
	goto c
B:
	d = l0 + g
	goto c
p:
	if j != 1 {
		d = y
		goto c
	}
	d = g
	goto c
q:
	if B != 10 {
		d = p
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	d = X + 8
	goto c
r:
	if k == 2 {
		goto C
	}
	q = l0 + h
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Z != 10 {
		e = q
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	e = aa + 8
	goto d
C:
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
	if C != 10 {
		e = r
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ab + 8
	goto d
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ag == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ah - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ak&6 == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aq&6 == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if as == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw
v:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 0
	goto w
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn3180(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4467(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, A, i, ah, j, h, q, r, k, ai, aj, B, C, D, E int32
	var ak, d, s, al, am, F, G, an, ao, ap, t, l, aq, H, I, J int32
	var K, ar, as, at, au, av, aw, n, e, u, v, o, ax, L, ay, N int32
	var az, O, w, P, Q, R, x, S, g, T, aA, U, aB, V, aC, aD int32
	var aE, aF, W, X, Y, aG, f, y, aH, aI, Z, aa, aJ, aK, aL, z int32
	var p, aM, ab, ac, ad, ae, aN, aO, aP, aQ, aR, aS, aT, aU, aV, af int32
	var aW, aX int32
	ag = m.G0
	c = ag - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ah&4 != 0 {
		goto i
	}
	n = i
	e = A + i*24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	u = e - 24
	v = n - 1
	o = e - 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == 0 {
		n = v
		e = u
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = e - 8
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(L+(ay|az)<<2)))
	w = v * 24
	if O != w {
		goto j
	}
	x = 0
k:
	S = e - 4
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	if g != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if x != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(aC+(aD|aE)<<2))) = V
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF - W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = X - W
	aG = base.I32_div_u_s(w, int32(24))
	if Y != aG {
		goto a
	}
	f = Y
	y = X*24 - 40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+y))))
	if aI == 0 {
		f = f - 1
		y = y - 24
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Z) < uint32(f) {
		goto r
	}
	aa = f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aJ == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	z = aK * 12
	p = aL
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == aM {
		goto u
	}
v:
	ae = 12
	z = z - ae
	p = p + ae
	goto t
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aT&8 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = aU + aV<<2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aW&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4827(m, af)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	j = i
	h = A + i<<4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	q = h - 16
	r = j - 1
	k = h - 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai == 0 {
		j = r
		h = q
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj - B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = C - B
	E = 24
	ak = base.I32_div_u_s(r*E, E)
	if D != ak {
		goto c
	}
	d = D
	s = C<<4 - 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+s))))
	if am == 0 {
		d = d - 1
		s = s - 16
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(F) < uint32(d) {
		goto z
	}
	G = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if an == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[56]))
	ap = *(*int32)(unsafe.Add(a, _consts[57]))
	t = ao * 12
	l = ap
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aq {
		goto C
	}
D:
	K = 12
	t = t - K
	l = l + K
	goto B
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ar != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
F:
	j = r
	h = q
	goto h
z:
	G = F
	goto A
C:
	H = l + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(d) {
		goto G
	}
	J = d
H:
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	goto D
G:
	J = I
	goto H
E:
	as = *(*int32)(unsafe.Add(a, uint32(h-12)))
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto F
	}
b:
	m.StepsLeft = b
	return
j:
	P = O
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + L
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != w {
		P = R
		goto I
	}
	x = Q
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&64 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	U = aA - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	if T&128 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto m
J:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = V
	goto o
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aN != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
L:
	n = v
	e = u
	goto e
r:
	aa = Z
	goto s
u:
	ab = p + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ac) < uint32(f) {
		goto M
	}
	ad = f
N:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto v
M:
	ad = ac
	goto N
K:
	aO = *(*int32)(unsafe.Add(a, uint32(e-20)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto L
w:
	m.StepsLeft = b - 1
	Fn6405(m, af)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn4575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, s, g, h, t, H, I, J, c, K, L, d, u, v, N int32
	var e, i, w, x, j, k, l, y, O, P, Q, R, z, S, T, U int32
	var V, A, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, B, ah, ai int32
	var aj, C, n, o, p, D, ak, al, E, q, r, f int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax float64
	var ay, az int64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	s = F | G<<4&240
	switch s - 68 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	switch s - 84 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	J = m.G0
	c = J - 32
	m.G0 = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto m
	}
	d = l1
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if u == 10 {
		goto o
	}
	e = l2
	i = u
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = (w<<4 | i) & 255
	switch x - 68 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	switch x - 84 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if w != 8 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	z = *(*int32)(unsafe.Add(a, uint32(R)+92))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, d, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
k:
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ap, base.F64_convert_i32_s(I))
	m.StepsLeft = b
	return 0
j:
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(H), ao)
	m.StepsLeft = b
	return 0
l:
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(an, am)
	m.StepsLeft = b
	return 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = h - g
	if base.B2i32(0 < g) == base.B2i32(t < h) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(h), base.F64_convert_i32_s(g))
	m.StepsLeft = b
	return 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = L + 8
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	e = v + 8
	i = N
	goto p
s:
	at = *(*float64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(at, base.F64_convert_i32_s(P))
	goto c
r:
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(O), as)
	goto c
t:
	aq = *(*float64)(unsafe.Add(a, uint32(e)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ar, aq)
	goto c
q:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = l - k
	if base.B2i32(j < k) == base.B2i32(y < l) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(l), base.F64_convert_i32_s(k))
	f = j
	goto d
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y&254 == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	aa = Fn4573(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ac&254 == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	ae = Fn4573(m, e, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto g
	}
v:
	m.StepsLeft = b - 1
	Fn4574(m, 8566904, d, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = -1
	if l0 != d {
		q = B
		r = 0
		goto e
	}
	f = B
	goto d
f:
	if i&255 != 8 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	A = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	W = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, d, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	f = q
	goto d
g:
	if l0 == d {
		goto y
	}
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	C = ai | aj<<4&240
	switch C - 68 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	if C-85 != 0 {
		goto C
	}
	au = *(*float64)(unsafe.Add(a, uint32(c)+16))
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(au, av)
h:
	E = 0
D:
	q = E
	r = 5
	goto e
u:
	ay = *(*int64)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	goto w
x:
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	goto g
y:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto z
C:
	ax = *(*float64)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ax, base.F64_convert_i32_s(al))
	goto h
B:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(ak), aw)
	goto h
A:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = p - o
	if base.B2i32(n < o) == base.B2i32(D < p) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		q = n
		r = 4
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(p), base.F64_convert_i32_s(o))
	E = n
	goto D
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, j, k, l, n, o, L, N, O, c, P, Q, d, p, q int32
	var R, e, f, r, s, t, u, v, w, S, T, U, V, x, W, X int32
	var Y, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, z, al int32
	var am, an, A, B, C, D, ao, ap, g, h, i, E int32
	var F, G, aq, ar, H int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, I float64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	j = J | K<<4&240
	switch j - 68 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	switch j - 84 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	O = m.G0
	c = O - 32
	m.G0 = c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 10 {
		goto n
	}
	d = l1
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p == 10 {
		goto p
	}
	e = l2
	f = p
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	s = (r<<4 | f) & 255
	switch s - 68 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	switch s - 84 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if r != 8 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	x = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	W = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
b:
	i = 0
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(I, base.F64_convert_i32_s(E))
	m.StepsLeft = b
	return 0
l:
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = N
	I = av
	goto h
k:
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = L
	I = au
	goto h
m:
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(at, as)
	m.StepsLeft = b
	return 0
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = base.I64_extend_i32_s(k) * base.I64_extend_i32_s(l)
	n = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) != n>>31 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = 4
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return 0
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(k), base.F64_convert_i32_s(l))
	o = 5
	goto w
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Q + 8
	goto o
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	e = q + 8
	f = R
	goto q
t:
	az = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(az, base.F64_convert_i32_s(T))
	goto b
s:
	ay = *(*float64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ay, base.F64_convert_i32_s(S))
	goto b
u:
	aw = *(*float64)(unsafe.Add(a, uint32(e)))
	ax = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ax, aw)
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	G = base.I64_extend_i32_s(t) * base.I64_extend_i32_s(u)
	v = base.I32_wrap_i64(G)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) != v>>31 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = 4
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	goto b
x:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(t), base.F64_convert_i32_s(u))
	w = 5
	goto y
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac&254 == 4 {
		goto z
	}
	m.StepsLeft = b - 1
	ae = Fn4573(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto A
	}
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag&254 == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	ai = Fn4573(m, e, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto i
	}
A:
	m.StepsLeft = b - 1
	Fn4574(m, 8566969, d, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = -1
	if l0 != d {
		g = 0
		h = z
		goto d
	}
	i = z
	goto g
f:
	if f != 8 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if y == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aa = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = h
	goto g
i:
	if l0 == d {
		goto D
	}
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = am | an<<4&240
	switch A - 68 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if A-85 != 0 {
		goto H
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aA, aB)
e:
	g = 5
	h = 0
	goto d
z:
	aq = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	goto B
C:
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	goto i
D:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto E
H:
	aD = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aD, base.F64_convert_i32_s(ap))
	goto e
G:
	aC = *(*float64)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aC, base.F64_convert_i32_s(ao))
	goto e
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	H = base.I64_extend_i32_s(B) * base.I64_extend_i32_s(C)
	D = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(int64(uint64(H)>>32)) == D>>31 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		g = 4
		h = 0
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(B), base.F64_convert_i32_s(C))
	goto e
}
func Fn4688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, g, aj, ak, s, al, am, K, h, c, an, d, B, C, D, L int32
	var N, ao, t, O, ap, u, P, aq, ar, as, Q, R, at, au, j, av int32
	var aw, ax, v, ay, az, o, aA, aB, S, aC, aD, f, k, E, aE, aF int32
	var aG, aH, w, aI, x, aJ, y, aK, F, l, T, U, V, W, G, X int32
	var Y, Z, H, aa, ab, aL, p, ac, q, aM, aN, aO, ad, ae, aP, aQ int32
	var af, aR, I, aS, aT, n, ag, aU, aV, aW, aX, aY, aZ, z, a0, a1 int32
	var a2, a3, A, a4, a5, a6, r, a7, a8, a9, ba, J, bb, ah, e, ai int32
	_ = aG
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch aj - 347 {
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
	case 7:
		goto w
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	e = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	ai = 1
x:
	m.StepsLeft = b
	return ai
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if bb&64 != 0 {
		goto y
	}
	ah = 262
z:
	e = ah
	goto b
j:
	J = c
	goto i
a:
	e = 6
	goto b
g:
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	goto a
w:
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r != 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	goto a
s:
	if i == 0 {
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if a3&2 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if a4&64 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
	e = 262
	goto b
r:
	if i != 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2
	goto a
t:
	I = 0
	if base.B2i32(g == I)|base.B2i32(i == I) == I {
		goto C
	}
	if g == 0 {
		goto g
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aX&64 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	e = 262
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, _consts[135]))
	if ad != 0 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	goto a
u:
	if g == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aM&64 != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	e = 262
	goto b
q:
	K = *(*int32)(unsafe.Add(a, _consts[136]))
	h = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	c = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if h != 0 {
		goto F
	}
G:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(B)
	if h == B {
		goto H
	}
	C = d + h
	D = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = D + (C - 1)
	if uint32(L) < uint32(d) {
		goto J
	}
	N = D - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ao == 47 {
		D = N
		goto I
	}
	t = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = t + C
	if uint32(d) <= uint32(O) {
		goto L
	}
	ar = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ar)
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 1 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if av != 46 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	v = Fn4877(m, c, 1, 4096, 24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 17592186044416
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az & -513
	f = v
o:
	k = f + 16
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	if k == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aF = Fn6393(m, E)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(aF+1) {
		goto N
	}
	m.StepsLeft = b - 1
	aG = Fn6387(m, k, E)
	a = m.M
	b = m.StepsLeft
h:
	if k&3 == 0 {
		l = k
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aH == 0 {
		goto O
	}
	w = f + 17
	if w&3 == 0 {
		l = w
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aI == 0 {
		p = w
		goto f
	}
	x = f + 18
	if x&3 == 0 {
		l = x
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ == 0 {
		p = x
		goto f
	}
	y = f + 19
	if y&3 == 0 {
		l = y
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aK == 0 {
		p = y
		goto f
	}
	F = f + 20
	if F&3 != 0 {
		p = F
		goto f
	}
	l = F
e:
	T = l - 5
	U = l - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	G = U + V
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = G
		goto P
	}
	Z = W
	H = G
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aL != 0 {
		Z = ab
		H = H + aa
		goto Q
	}
	p = ab
f:
	ac = p - k
R:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	J = f
	goto i
p:
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if al&64 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
	e = 262
	goto b
c:
	m.StepsLeft = b
	return 0
F:
	base.MemoryCopy(m, d, K+16, h)
	goto G
H:
	j = 0
	goto d
J:
	au = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	j = 1
	goto d
S:
	Q = h + u
	R = 1
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(d+Q+R))) = uint8(at)
	j = Q + R
	goto d
T:
	as = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(as)
	j = 1
	goto d
L:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ap != 47 {
		t = t - 1
		goto K
	}
	u = t
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = u + C
	if uint32(P) < uint32(d) {
		goto T
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aq != 47 {
		goto S
	}
	u = u - 1
	goto U
n:
	m.StepsLeft = b - 1
	o = Fn4865(m, 4120)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = aB + 1
	if S != 0 {
		goto V
	}
W:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		f = o
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD - 1
	f = o
	goto o
V:
	base.MemoryCopy(m, o+16, d, S)
	goto W
M:
	m.StepsLeft = b - 1
	aE = Fn6389(m, E)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 48
	goto h
N:
	*(*int32)(unsafe.Add(a, _consts[67])) = 68
	goto h
O:
	ac = 0
	goto R
m:
	aO = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto a
E:
	m.StepsLeft = b - 1
	ae = Fn4772(m, ad)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if aQ&64 != 0 {
		goto X
	}
	af = 262
Y:
	e = af
	goto b
X:
	af = 6
	goto Y
C:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aS != 0 {
		goto l
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if aT&64 != 0 {
		goto l
	}
	goto g
D:
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	aV = Fn4653(m, aU, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	e = 262
	goto b
B:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aZ&2 != 0 {
		ai = 0
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a0&64 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 + 1
	e = 262
	goto b
k:
	a6 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a7&64 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a8 + 1
	e = 262
	goto b
y:
	ah = 6
	goto z
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, s, ae, k, t, af, l, g, n, ag, ah, ai, aj, u, ak int32
	var al, v, w, am, an, x, o, ao, p, y, z, A, h, ap, aq, ar int32
	var q, as, at, au, B, av, aw, C, D, E, F, e, ax, ay, G, H int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, I, r, i, aK, aL int32
	var aM, aN, f, J, aO, K, aP, aQ, L, N, O, P, Q, R, aR, S int32
	var aS, T, U, aT, V, W, aU, aV, X, Y, Z, aa, d, ab, j, aW int32
	var aX, ac, aY, aZ, a0 int32
	_ = ay
	ad = m.G0
	c = ad - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+64))
	k = ae - 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if t == 3 {
		goto h
	}
	r = 0
	m.StepsLeft = b - 1
	i = Fn4814(m, l1, l2, c+8, r, r, r)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4815(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[133]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	f = aN + k*28
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if J == 61 {
		goto i
	}
j:
	if l2 == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if P == 68 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, _consts[138]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if R&8|base.B2i32(aR != 1) == 0 {
		goto k
	}
	U = 60
	if R&512 != 0 {
		d = U
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[121]))
	if aT != 1718 {
		d = U
		goto b
	}
	if Q&536872960 != 0 {
		goto l
	}
	V = -126
m:
	d = V
b:
	ab = 0
	m.StepsLeft = b - 1
	j = Fn4673(m, l0, d&255, ab, ab)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if base.B2i32(l4 != 0)&base.B2i32(l4 != 3)|base.B2i32(J == 68) != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	if aX != 4 {
		goto e
	}
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ac)
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l3
	m.StepsLeft = b - 1
	Fn4816(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(t == 3)
p:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8453073, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(s)+68))
	l = af + k*28
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if g == 68 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag != 1 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if ai != 1 {
		goto f
	}
	if g == 61 {
		goto q
	}
	x = 0
	m.StepsLeft = b - 1
	o = Fn4728(m, l0, 202, x, x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 69 {
		p = o
		goto g
	}
	if g != 59 {
		goto r
	}
	p = o
g:
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = z + 4
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	goto c
f:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	m.StepsLeft = b - 1
	h = Fn4814(m, n, l2, c+27, 1, c+26, c+8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[133]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	q = ar + k*28
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if at == 61 {
		goto s
	}
t:
	F = 0
	m.StepsLeft = b - 1
	e = Fn4728(m, l0, 212, F, F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 11294916
	G = *(*int32)(unsafe.Add(a, _consts[133]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = H + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H | as
	az = *(*int32)(unsafe.Add(a, _consts[133]))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	aB = Fn4694(m, az, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	m.StepsLeft = b - 1
	aD = Fn4708(m, c+28)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aG != 0 {
		goto u
	}
	I = A
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	goto c
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	u = aj + 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ak != 1 {
		goto w
	}
	v = u
x:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v << 4
	w = 0
	m.StepsLeft = b - 1
	am = Fn4728(m, l0, 202, w, w)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = am
	goto g
w:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	v = al + u
	goto x
a:
	m.StepsLeft = b
	return 0
s:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	B = h + au + 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if av != 1 {
		goto y
	}
	E = B
z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E << 4
	goto t
y:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(C) < uint32(h) {
		goto A
	}
	D = h
B:
	E = aw + B - D
	goto z
A:
	D = C
	goto B
u:
	m.StepsLeft = b - 1
	aH = Fn4675(m, c+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(aJ)
	I = aH
	goto v
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	K = i + aO + 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aP != 1 {
		goto C
	}
	O = K
D:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O << 4
	goto j
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(L) < uint32(i) {
		goto E
	}
	N = i
F:
	O = aQ + K - N
	goto D
E:
	N = L
	goto F
d:
	W = 60
	aU = *(*int32)(unsafe.Add(a, _consts[121]))
	if aU != 1718 {
		d = W
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[119]))
	if aV != 0 {
		d = W
		goto b
	}
	X = -125
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if Y == 69 {
		goto G
	}
	Z = 60
H:
	if Y == 59 {
		goto I
	}
	aa = Z
J:
	d = aa
	goto b
k:
	S = 60
	if P != 61 {
		d = S
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, _consts[119]))
	if aS != 0 {
		d = S
		goto b
	}
	if Q&536872960 != 0 {
		goto K
	}
	T = -127
L:
	d = T
	goto b
K:
	T = -125
	goto L
l:
	V = -125
	goto m
G:
	Z = X
	goto H
I:
	aa = X
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	goto o
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, S, T, U, d, y, k, f, V, n, W, X, z, Y, Z int32
	var q, A, aa, B, ab, C, ac, D, h, l, ad, ae, r, af, i, E int32
	var F, G, s, ag, H, p, t, I, c, e, ah, o, ai, aj, J, ak int32
	var K, al, u, L, am, N, an, O, ao, P, ap, j, g, aq, ar, as int32
	var v, at, Q, R int32
	w = base.I32_div_s(l0, int32(128))
	x = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(x)%32))+uint32(_consts[139]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<8+10263568+(l0-w<<7)<<(uint(x)%32)))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T*12)+uint32(_consts[140]))))
	d = l1
	y = 0
	k = U
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(d) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l4 == 0)|base.B2i32(uint32(f) < 192) != 0 {
		h = f
		l = 1
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	n = V & 63
	if f&32 == 0 {
		goto f
	}
	if f&16 == 0 {
		goto g
	}
	if f&8 == 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = 63
	A = Z & q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	B = aa & q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	C = ab & q
	if f&4 == 0 {
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	D = 6
	h = ac&63 | (f<<30&1073741824 | n<<24 | C<<18 | B<<12 | A<<(uint(D)%32))
	l = D
b:
	ad = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[141])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[139]))))
	r = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10263568+h&127<<(uint(r)%32)))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[140]))))
	E = 0
	if base.B2i32(int32(uint32(ad)>>(uint(i)%32))&r == E)|base.B2i32((base.B2i32(k != 13)|base.B2i32(i != 14)|y)&r == E) != 0 {
		goto c
	}
	F = 11
	if base.B2i32(k != F)|base.B2i32(i != F) == 0 {
		goto j
	}
k:
	v = 14
	at = base.B2i32(k == v)
	if k == v {
		goto l
	}
	Q = i
m:
	if i != 3 {
		goto n
	}
	R = Q
o:
	d = d + l
	y = at & base.B2i32(i == 13)
	k = R
	goto e
p:
	m.StepsLeft = b
	return d
c:
	goto p
f:
	h = f<<6&1984 | n
	l = 2
	goto b
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = W&63 | (f<<12&61440 | n<<6)
	l = 3
	goto b
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	z = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = X&z | (f<<18&1835008 | n<<12 | Y&z<<6)
	l = 4
	goto b
i:
	h = f<<24&50331648 | n<<18 | C<<12 | B<<6 | A
	l = 5
	goto b
j:
	if l4 == 0 {
		goto q
	}
	G = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G - 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if ag < -64 {
		G = s
		goto r
	}
	H = s
s:
	p = H
	t = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(l2) {
		goto d
	}
	if l4 != 0 {
		goto u
	}
	P = p - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	j = P
	g = ap
a:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&33554430)+uint32(_consts[139]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<8+10263568+g&127<<1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar*12)+uint32(_consts[140]))))
	if as != 11 {
		goto d
	}
	p = j
	t = t + 1
	goto t
q:
	H = d - 1
	goto s
v:
	if t&1 != 0 {
		goto c
	}
	goto k
d:
	goto v
u:
	I = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = I - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e&192 == 128 {
		I = c
		goto w
	}
	if uint32(e) < 192 {
		j = c
		g = e
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = ah & 63
	if e&32 == 0 {
		goto x
	}
	if e&16 == 0 {
		goto y
	}
	if e&8 == 0 {
		goto z
	}
	K = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	u = 63
	L = al & u
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	N = am & u
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	O = an & u
	if e&K == 0 {
		goto A
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	j = c
	g = ao&63 | (e<<30&1073741824 | o<<24 | O<<18 | N<<12 | L<<6)
	goto a
x:
	j = c
	g = e<<6&1984 | o
	goto a
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	j = c
	g = ai&63 | (e<<12&61440 | o<<6)
	goto a
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	J = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	j = c
	g = aj&J | (e<<18&1835008 | o<<12 | ak&J<<6)
	goto a
A:
	j = c
	g = e<<24&50331648 | o<<18 | O<<12 | N<<6 | L
	goto a
l:
	Q = v
	goto m
n:
	R = i
	goto o
}
func Fn5176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, n, f, q, r, j, i, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, x, Y, Z, aa, y, d, s, t, k, z, g, ab int32
	var ac, ad, ae, af, ag, p, ah, A, ai, B, aj, C, ak, D, E, al int32
	var am, an, F, e, u, v, l, h, ao, ap, aq, ar, G, as, at, au int32
	var w, av, H, aw, ax, ay, az, aA, I, aB, aC, o, J, aD, aE, aF int32
	K = m.G0
	c = K - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6482(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n == 32 {
			break
		}
		aF = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		*(*int32)(unsafe.Add(a, uint32(c+128+n))) = aF
		n = n + 4
		continue
		break
	}
	f = -64
	q = c
	r = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			j = c + 128
			i = 2
			L = *(*int32)(unsafe.Add(a, uint32(q)))
			N = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
			O = *(*int32)(unsafe.Add(a, uint32(N<<(uint(i)%32)+j)))
			P = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))))
			Q = *(*int32)(unsafe.Add(a, uint32(P<<(uint(i)%32)+j)))
			R = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
			S = *(*int32)(unsafe.Add(a, uint32(R<<(uint(i)%32)+j)))
			T = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
			U = *(*int32)(unsafe.Add(a, uint32(T<<(uint(i)%32)+j)))
			V = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
			W = *(*int32)(unsafe.Add(a, uint32(V<<(uint(i)%32)+j)))
			X = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
			x = *(*int32)(unsafe.Add(a, uint32(X<<(uint(i)%32)+j)))
			Y = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
			Z = *(*int32)(unsafe.Add(a, uint32(Y<<(uint(i)%32)+j)))
			aa = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
			y = *(*int32)(unsafe.Add(a, uint32(aa<<(uint(i)%32)+j)))
			*(*int32)(unsafe.Add(a, uint32(j+(r^-1)&7<<(uint(i)%32)))) = L + base.I32_rotl(O, int32(21)) + base.I32_rotl(Q&S^(U&W^x&Z)^x&y^y, int32(25))
			f = f + i
			q = q + 4
			r = r + 1
			continue
		}
		break
		break
	}
	d = -64
	s = 0
	t = 10411456
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			k = c + 128
			z = -1
			g = 2
			ab = *(*int32)(unsafe.Add(a, uint32(t)))
			ac = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))))
			ad = *(*int32)(unsafe.Add(a, uint32(c+ac<<(uint(g)%32))))
			ae = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
			af = *(*int32)(unsafe.Add(a, uint32(ae<<(uint(g)%32)+k)))
			ag = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
			p = *(*int32)(unsafe.Add(a, uint32(ag<<(uint(g)%32)+k)))
			ah = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
			A = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(g)%32)+k)))
			ai = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
			B = *(*int32)(unsafe.Add(a, uint32(ai<<(uint(g)%32)+k)))
			aj = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
			C = *(*int32)(unsafe.Add(a, uint32(aj<<(uint(g)%32)+k)))
			ak = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
			D = *(*int32)(unsafe.Add(a, uint32(ak<<(uint(g)%32)+k)))
			E = C & D
			al = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(g)%32)+k)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
			F = *(*int32)(unsafe.Add(a, uint32(an<<(uint(g)%32)+k)))
			*(*int32)(unsafe.Add(a, uint32(k+(s^z)&7<<(uint(g)%32)))) = ab + (ad + base.I32_rotl(af, int32(21))) + base.I32_rotl(p&(A&(B^z))^A&C^E&p^D&B^am&p^F&p^E^F, int32(25))
			d = d + g
			s = s + 1
			t = t + 4
			continue
		}
		break
		break
	}
	e = -64
	u = 10411648
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			l = c + 128
			h = 2
			ao = *(*int32)(unsafe.Add(a, uint32(u)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))))
			aq = *(*int32)(unsafe.Add(a, uint32(c+ap<<(uint(h)%32))))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))))
			G = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(h)%32)+l)))
			as = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))))
			at = *(*int32)(unsafe.Add(a, uint32(as<<(uint(h)%32)+l)))
			au = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))))
			w = *(*int32)(unsafe.Add(a, uint32(au<<(uint(h)%32)+l)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))))
			H = *(*int32)(unsafe.Add(a, uint32(av<<(uint(h)%32)+l)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(h)%32)+l)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))))
			az = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(h)%32)+l)))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))))
			I = *(*int32)(unsafe.Add(a, uint32(aA<<(uint(h)%32)+l)))
			aB = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
			aC = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(h)%32)+l)))
			*(*int32)(unsafe.Add(a, uint32(l+(v^-1)&7<<(uint(h)%32)))) = ao + (aq + (base.I32_rotl(G&at^w&(G&H)^ax&H^az&w^I&w^I, int32(25)) + base.I32_rotl(aC, int32(21))))
			e = e + h
			u = u + 4
			v = v + 1
			continue
		}
		break
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o != 32 {
			J = l0 + o
			aD = *(*int32)(unsafe.Add(a, uint32(J)))
			aE = *(*int32)(unsafe.Add(a, uint32(c+128+o)))
			*(*int32)(unsafe.Add(a, uint32(J))) = aD + aE
			o = o + 4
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
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, r, s, H, I, J, j, K, L, t, N, O, P, d, Q int32
	var R, S, T, U, u, V, W, X, e, Y, Z, aa, ab, ac, v, ad int32
	var ae, af, f, ag, ah, ai, aj, ak, al, w, am, an, ao, k, ap, l int32
	var x, aq, ar, as, at, au, g, av, aw, ax, ay, y, az, aA, aB, h int32
	var aC, z, aD, aE, aF, aG, A, aH, aI, aJ, i, aK, aL, aM, aN, B int32
	var C, aO, aP, aQ, n, aR, D, E, aS, aT, aU, o, p, q, aV, F int32
	var aW, aX, aY int32
	c = 11296552
	G = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[153])) = G
	r = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if r != 0 {
		goto d
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0-79))))
	if L != 0 {
		goto f
	}
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0-63))))
	if U != 0 {
		goto h
	}
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0-111))))
	if ac != 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	switch ak - 2 {
	case 0, 1:
		goto l
	default:
	case 5:
		goto m
	case 8, 9:
		goto n
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	aW = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aW - F) >> 4
	m.StepsLeft = b - 1
	aX = Fn4286(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b
	return aX
d:
	s = *(*int32)(unsafe.Add(a, _consts[153]))
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	if s == H {
		goto o
	}
	j = s
p:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	K = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = K + 16
	goto e
o:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[153]))
		j = J
		goto p
	}
a:
	m.StepsLeft = b
	return 0
f:
	t = *(*int32)(unsafe.Add(a, _consts[153]))
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if t == N {
		goto q
	}
	d = t
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0-84)))
	R = *(*int32)(unsafe.Add(a, uint32(l0-88)))
	S = *(*int32)(unsafe.Add(a, uint32(l0-80)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	T = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = T + 16
	goto g
q:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[153]))
	d = P
	goto r
h:
	u = *(*int32)(unsafe.Add(a, _consts[153]))
	V = *(*int32)(unsafe.Add(a, _consts[154]))
	if u == V {
		goto s
	}
	e = u
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	ab = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ab + 16
	goto i
s:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[153]))
	e = X
	goto t
j:
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	ad = *(*int32)(unsafe.Add(a, _consts[154]))
	if v == ad {
		goto u
	}
	f = v
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0-120)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aj + 16
	goto k
u:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[153]))
	f = af
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	aV = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aV + 16
	goto b
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if aN == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if B != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[153]))
	aS = *(*int32)(unsafe.Add(a, _consts[154]))
	if E == aS {
		goto y
	}
	o = E
z:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	p = o
	q = 776
	goto c
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0-7))))
	if ay != 0 {
		goto A
	}
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0-23))))
	if aG == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	aH = *(*int32)(unsafe.Add(a, _consts[154]))
	if A == aH {
		goto C
	}
	i = A
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	p = i
	q = aK
	goto c
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	w = *(*int32)(unsafe.Add(a, _consts[153]))
	am = *(*int32)(unsafe.Add(a, _consts[154]))
	if w == am {
		goto E
	}
	k = w
F:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	ap = *(*int32)(unsafe.Add(a, _consts[153]))
	l = ap + 16
	*(*int32)(unsafe.Add(a, _consts[153])) = l
	x = l0 - 32
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aq == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[154]))
	if as == l {
		goto G
	}
	g = l
H:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	p = g
	q = av
	goto c
E:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[153]))
	k = ao
	goto F
G:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[153]))
	g = au
	goto H
A:
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	az = *(*int32)(unsafe.Add(a, _consts[154]))
	if y == az {
		goto I
	}
	h = y
J:
	aC = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	z = 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0-z)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aF = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aF + z
	goto B
I:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[153]))
	h = aB
	goto J
C:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[153]))
	i = aJ
	goto D
w:
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	aO = *(*int32)(unsafe.Add(a, _consts[154]))
	if C == aO {
		goto K
	}
	n = C
L:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	aR = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aR + 16
	goto x
K:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[153]))
	n = aQ
	goto L
y:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[153]))
	o = aU
	goto z
}
func Fn5862(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, d, v, P, Q, R, w, S, T, r, e, U, h int32
	var V, W, X, Y, s, Z, aa, t, ab, f, ac, ad, l, n, x, i int32
	var j, ae, y, af, g, ag, ah, z, ai, aj, A, ak, al, am, B, C int32
	var D, E, an, o, ao, ap, p, aq, ar, k, as, at, au, u, av, aw int32
	var ax, F, q, ay, az, G, aA, aB, aC, H, aD, I, aE, aF, aG, J int32
	var aH, K, aI, aJ int32
	L = m.G0
	c = L - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = d - 4168
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(P) {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		r = w
		goto e
	}
	m.StepsLeft = b - 1
	S = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = S
e:
	m.StepsLeft = b - 1
	e = Fn4433(m, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn5830(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	s = 6
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Z = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	Fn5597(m, Z, 8487689, 8, e, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = d - 4152
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab != 0 {
		goto k
	}
l:
	B = d - 4148
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 1 {
		goto m
	}
	F = C
n:
	if F == 2 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto q
	}
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Q = Fn4282(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		s = 6
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	s = 262
	goto f
k:
	m.StepsLeft = b - 1
	f = Fn5810(m, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		g = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(x) <= uint32(n) {
		g = l
		goto b
	}
	i = x + (n ^ -1)
	m.StepsLeft = b - 1
	j = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	y = j + 16
	if i != 0 {
		goto s
	}
t:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	Fn5597(m, al, 8487710, 8, e, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	z = 262
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if f == 0 {
		goto c
	}
	goto u
r:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	g = ad
	goto b
s:
	base.MemoryCopy(m, y, l+n+17, i)
	goto t
v:
	z = 6
	goto w
m:
	D = 2
	E = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if E == 0 {
		p = D
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if an != 9230304 {
		p = D
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-4160)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ao&64 != 0 {
		p = 6
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	p = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	aq = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	Fn5597(m, aq, 8519353, 4, e, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4124)))
	if k != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	u = 6
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	av = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	Fn5597(m, av, 8487698, 11, e, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	F = ax
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if as&64 != 0 {
		u = 6
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
	u = 262
	goto g
o:
	q = *(*int32)(unsafe.Add(a, uint32(d-4116)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ay&64 != 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	G = 262
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aA = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	Fn5597(m, aA, 8493154, 8, e, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d-4060))))
	H = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aD&64 != 0 {
		goto A
	}
	I = 262
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	aE = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	Fn5597(m, aE, 8438801, 9, e, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d-4059))))
	J = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	aH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aH&64 != 0 {
		goto C
	}
	K = 262
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	aI = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	Fn5597(m, aI, 8482040, 9, e, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto p
y:
	G = 6
	goto z
A:
	I = 6
	goto B
C:
	K = 6
	goto D
}
func Fn5957(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, an, aS, aT, aU, aV, ao, aW, aX, ap, aY, aZ, a0, a1, a2 int32
	var d, aq, r, a3, G, s, a4, a5, H, t, a6, a7, u, ar, v, h int32
	var I, a8, as, w, J, a9, ba, x, K, bb, bc, y, bd, at, be, bf int32
	var au, av, aw, L, i, N, bg, ax, z, O, bh, bi, A, P, bj, bk int32
	var B, ay, C, o, bl, bm, az, bn, bo, bp, D, bq, Q, aA, br, bs int32
	var bt, R, bu, S, bv, T, bw, bx, by, U, aB, bz, bA, bB, V, bC int32
	var W, bD, X, bE, bF, bG, Y, aC, bH, bI, aD, j, k, Z, bJ, aE int32
	var E, aa, bK, bL, F, ab, bM, bN, l, ac, ad, aF, bO, bP, ae, af int32
	var aG, bQ, bR, ag, bS, ah, aH, ai, bT, aj, bU, bV, aI, bW, aJ, aK int32
	var aL, bX, bY, bZ, b0, b1, b2, b3, aM, b4, b5, b6, b7, ak, al, b8 int32
	var f, g, b9, ca, cb, p, cc, cd, n, ce, aN, aO, aP, aQ, cf, cg int32
	var am, ch, q, ci, aR int32
	_, _, _, _ = aW, bw, bE, bU
	e = m.G0
	c = e + -64
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aS != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aU = Fn1877(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	ao = e + -48
	m.StepsLeft = b - 1
	aW = Fn4905(m, ao, 2, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aZ = 14968
	*(*uint16)(unsafe.Add(a, uint32(ap+aY)+16)) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(an-40)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	m.StepsLeft = b - 1
	Fn1869(m, ao, e+-32, e+-40)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = an + -64
	aq = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a3&4 != 0 {
		goto u
	}
	H = 8
	t = aq
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == r {
		u = r
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+H))))
	if a7 != 0 {
		goto w
	}
	H = H + 24
	t = t + 1
	goto v
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = e + -36
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(h) < uint32(v) {
		goto x
	}
	I = h
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = a8 & 4
	if as == 0 {
		goto z
	}
	x = h
	K = h<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == I {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+K))))
	if bc != 0 {
		y = x
		goto j
	}
	x = x + 1
	K = K + 16
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(e+-36))) = u
	goto h
u:
	G = 8
	s = aq
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == r {
		u = r
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+G))))
	if a5 == 0 {
		G = G + 16
		s = s + 1
		goto B
	}
	u = s
	goto b
w:
	u = t
	goto b
C:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah == 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = aH + 2
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ai) < uint32(bT) {
		aJ = ah
		aK = ai
		aL = aH
		goto E
	}
	aj = ai
F:
	m.StepsLeft = b - 1
	bU = Fn4905(m, e+-48, aj, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = aI
	aK = aj
	aL = bW
E:
	bX = 14957
	*(*uint16)(unsafe.Add(a, uint32(aJ+aL)+16)) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = aK
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	b0 = Fn4286(m, bZ)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b2 = Fn4433(m, b0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	aM = e + -16
	m.StepsLeft = b - 1
	Fn1869(m, e+-48, aM, e+-40)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, aM)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1878(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak != 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, _consts[130]))
	q = ch
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ci&64 != 0 {
		goto H
	}
	aR = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aR
	goto c
k:
	if aw != 3 {
		goto J
	}
	goto C
x:
	I = v
	goto y
i:
	aw = 3
	goto k
j:
	bd = base.B2i32(uint32(v) <= uint32(y))
	if uint32(v) <= uint32(y) {
		goto K
	}
	at = 2
L:
	if bd|as != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be+y*24)+20))
	if bf != 0 {
		goto N
	}
	au = 2
O:
	av = au
P:
	aw = av
	goto k
z:
	w = h
	J = h*24 + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == I {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+J))))
	if ba != 0 {
		y = w
		goto j
	}
	w = w + 1
	J = J + 24
	goto Q
K:
	at = 3
	goto L
M:
	av = at
	goto P
N:
	au = 1
	goto O
J:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(i) < uint32(L) {
		goto R
	}
	N = i
S:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = bg & 4
	if ax != 0 {
		goto T
	}
	A = i
	P = i*24 + 8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == N {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+P))))
	if bk != 0 {
		B = A
		goto l
	}
	A = A + 1
	P = P + 24
	goto U
f:
	if C == 0 {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq
	Q = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	br = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if aA&65280 != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1869(m, e+-48, e+-16, e+-40)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(bv) {
		U = S
		aB = R
		goto Z
	}
	T = S
aa:
	m.StepsLeft = b - 1
	bw = Fn4905(m, e+-48, T, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T
	aB = by
Z:
	bz = 44
	*(*uint8)(unsafe.Add(a, uint32(U+aB+15))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = U
	m.StepsLeft = b - 1
	Fn1869(m, e+-48, c, e+-40)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V == 0 {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bC + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(W) < uint32(bD) {
		Y = W
		aC = V
		goto ac
	}
	X = W
ad:
	m.StepsLeft = b - 1
	bE = Fn4905(m, e+-48, X, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = X
	aC = bG
ac:
	bH = 59
	*(*uint8)(unsafe.Add(a, uint32(Y+aC+15))) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = Y
	aD = e + -36
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(k) < uint32(j) {
		goto ae
	}
	Z = k
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = bJ & 4
	if aE != 0 {
		goto ag
	}
	F = k
	ab = k*24 + 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == Z {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+ab))))
	if bN != 0 {
		l = F
		goto m
	}
	F = F + 1
	ab = ab + 24
	goto ah
R:
	N = L
	goto S
e:
	C = 0
	goto f
l:
	if uint32(L) <= uint32(B) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ax != 0 {
		goto ai
	}
	C = ay + B*24
	goto f
T:
	z = i
	O = i<<4 | 8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == N {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+O))))
	if bi != 0 {
		B = z
		goto l
	}
	z = z + 1
	O = O + 16
	goto aj
ai:
	C = ay + B<<4
	goto f
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1878(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
ak:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bl&64 != 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bm - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto al
W:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs + 1
	goto X
Y:
	T = 1
	goto aa
ab:
	X = 1
	goto ad
o:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto h
ae:
	Z = j
	goto af
g:
	goto o
m:
	if uint32(j) <= uint32(l) {
		goto g
	}
	if aE != 0 {
		goto am
	}
	ae = l
	af = l*24 + 32
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == j-1 {
		goto p
	}
	aG = ae + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+af))))
	if bR == 0 {
		ae = aG
		af = af + 24
		goto an
	}
	ag = aG
q:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ag
	goto o
ag:
	E = k
	aa = k<<4 | 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == Z {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+aa))))
	if bL != 0 {
		l = E
		goto m
	}
	E = E + 1
	aa = aa + 16
	goto ao
p:
	ag = j
	goto q
am:
	ac = l
	ad = l<<4 + 24
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == j-1 {
		goto p
	}
	aF = ac + 1
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+ad))))
	if bP == 0 {
		ac = aF
		ad = ad + 16
		goto ap
	}
	ag = aF
	goto q
D:
	aj = 2
	goto F
G:
	al = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+b8)+16)) = uint8(al)
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == al {
		q = al
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b9) <= uint32(g) {
		goto aq
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ca&64 != 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	p = Fn4877(m, f, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cd & -513
	am = p
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	q = am
	goto d
aq:
	q = f
	goto d
r:
	m.StepsLeft = b - 1
	n = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(g) < uint32(aN) {
		goto ar
	}
	aO = aN
as:
	aP = aO + 1
	if aP != 0 {
		goto at
	}
au:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cf&64 != 0 {
		am = n
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cg - 1
	am = n
	goto s
ar:
	aO = g
	goto as
at:
	aQ = 16
	base.MemoryCopy(m, n+aQ, f+aQ, aP)
	goto au
H:
	aR = 6
	goto I
}
func Fn6135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aM, c, s, aN, aO, z, ac, aP, aQ, aR, aS, ad, ae, af, aT int32
	var A, aU, ag, ah, ai, aV, aj, ak, al, t, u, v, w, aW, aX, p int32
	var am, aY, x, aZ, an, B, a0, a1, a2, C, a3, a4, a5, D, ao, E int32
	var F, g, e, q, ap, a6, a7, a8, a9, ba, bb, bc, bd, j, aq, n int32
	var be, ar, G, bf, as, H, bg, at, I, bh, au, J, bi, av, K, bj int32
	var aw, ax, bk, L, ay, bl, az, aA, y, bm, N, bn, bo, O, bp, aB int32
	var d, bq, f, aC, aD, br, bs, bt, bu, bv, P, bw, bx, i, Q, by int32
	var h, aE, bz, bA, bB, bC, bD, bE, bF, bG, bH, R, S, bI, bJ, bK int32
	var bL, bM, bN, T, U, aF, bO, aG, bP, bQ, bR, bS, bT, aH, o, bU int32
	var bV, aI, bW, aJ, V, bX, W, bY, X, bZ, b0, b1, b2, b3, k, b4 int32
	var b5, b6, b7, b8, r, b9, ca, aK, Y, Z, aa, ab int32
	var aL, cb, cc, cd, ce, cf, cg, ch, ci int64
	_ = a0
	l = 0
	aM = m.G0
	c = aM - 80
	m.G0 = c
	base.MemoryFill(m, c+32, l, int32(48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if 4 <= uint32(s) {
		goto u
	}
	if s == 0 {
		x = l
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aO == 1 {
		goto v
	}
	ac = l0 + 48
	m.StepsLeft = b - 1
	aP = Fn696(m, ac, c+32, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn697(m, c+8)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s == 1 {
		x = l
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aS - 2 {
	case 0:
		goto y
	case 1:
		A = 1
		goto k
	default:
	}
	ad = 2
	ae = l0 - -64
	m.StepsLeft = b - 1
	af = Fn682(m, ae, ad)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if af == 2 {
		goto z
	}
	A = base.B2i32(af != 0)
k:
	if s != 3 {
		p = 0
		goto g
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aU - 2 {
	case 0:
		goto A
	case 1:
		p = 1
		goto g
	default:
	}
	ag = 3
	ah = l0 + 80
	m.StepsLeft = b - 1
	ai = Fn682(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ai == 2 {
		goto B
	}
	p = base.B2i32(ai != 0)
g:
	if A != 0 {
		x = p
		goto f
	}
	am = 0
	m.StepsLeft = b - 1
	Fn6150(m, am, 8, 8396318, am)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = p
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aZ != 0 {
		goto C
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	ao = *(*int32)(unsafe.Add(a, _consts[160]))
	E = 8511915
	F = 12
	g = 5381
	e = D
	q = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = F + q
	if 8 <= uint32(ap) {
		goto E
	}
	n = E - q
	switch ap - 1 {
	case 0:
		goto F
	case 1:
		av = g
		K = n
		goto l
	case 2:
		goto G
	case 3:
		at = g
		I = n
		goto m
	case 4:
		goto H
	case 5:
		ar = g
		G = n
		goto n
	case 6:
		goto I
	default:
		L = g
	}
J:
	ay = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	az = ay + (bl|L)<<2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == -1 {
		goto L
	}
	y = aA + ay
	bm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bm != L|-2147483648 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if N == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bn != F {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn6380(m, N+16, E, F)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		O = y
		goto o
	}
h:
	az = y + 12
	goto K
i:
	m.G0 = c + 80
	m.StepsLeft = b
	return
A:
	p = 0
	goto g
d:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn661(m, t, w, aW, v, u)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
u:
	m.StepsLeft = b - 1
	Fn660(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		t = 1
		u = l
		v = 0
		w = l
		goto d
	}
a:
	m.StepsLeft = b
	return
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj != 0 {
		goto M
	}
	ak = 9
N:
	if aj != 0 {
		goto O
	}
	al = 13
P:
	t = ak
	u = ac
	v = al
	w = 1
	goto d
v:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	goto x
y:
	A = 0
	goto k
z:
	t = 9
	u = ae
	v = 2
	w = ad
	goto d
B:
	t = 9
	u = ah
	v = 2
	w = ag
	goto d
M:
	ak = 11
	goto N
O:
	al = 0
	goto P
j:
	d = c + 8
	bq = m.G0
	f = bq - 32
	m.G0 = f
	aC = *(*int32)(unsafe.Add(a, _consts[161]))
	if aC != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aD = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = aD
	m.StepsLeft = b - 1
	Fn4405(m, aD, 1, 6, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	Fn4417(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[161]))
	P = bv
R:
	bw = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(P)+16))
	i = bx
	Q = bw * 24
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto T
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if by == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aE == 0 {
		goto U
	}
V:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bA != bB {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bC != bD {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE != bF {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aE == bG {
		o = i
		goto c
	}
	m.StepsLeft = b - 1
	bH = Fn751(m, h, d)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		o = i
		goto c
	}
b:
	aH = 24
	i = i + aH
	Q = Q - aH
	goto S
C:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an == 0 {
		goto W
	}
	C = an
X:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a3 != 1 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if a4 != 3792 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8451371, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
W:
	B = 0
	m.StepsLeft = b - 1
	a0 = Fn753(m, c+40, B, 2, B, c+8, B)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = a2
	goto X
Y:
	if O != 0 {
		goto Z
	}
	aB = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	goto j
E:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))))
	j = 33
	aq = 8
	g = a6 + (a7+(a8+(a9+(ba+(bb+(bc+(bd+g*j)*j)*j)*j)*j)*j)*j)*j
	e = e + aq
	q = q - aq
	goto D
p:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	L = bk + aw*33
	goto J
l:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aw = bj + av*33
	ax = K + 1
	goto p
q:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	av = bi + au*33
	K = J + 1
	goto l
m:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	au = bh + at*33
	J = I + 1
	goto q
r:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	at = bg + as*33
	I = H + 1
	goto m
n:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	as = bf + ar*33
	H = G + 1
	goto r
I:
	be = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))))
	ar = be + g*33
	G = E - q + 1
	goto n
F:
	aw = g
	ax = n
	goto p
G:
	au = g
	J = n
	goto q
H:
	as = g
	H = n
	goto r
o:
	goto Y
L:
	O = 0
	goto o
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = bp
	goto aa
e:
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto i
Q:
	P = aC
	goto R
ab:
	if o != 0 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV == 11296320 {
		goto ad
	}
ae:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != 0 {
		goto af
	}
ag:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W != 0 {
		goto ah
	}
ai:
	X = *(*int32)(unsafe.Add(a, _consts[161]))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if bZ&128 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	b2 = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	k = b2
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b4
	cb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cc
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	m.StepsLeft = b - 1
	b5 = Fn4451(m, X, f+8)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto s
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if b7&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
s:
	if x == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(b9) < 2 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aK = 24
	Y = ca*aK - aK
	Z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aa = Y + Z
	cd = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cf
	if Y != 0 {
		goto am
	}
an:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cg = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = ci
	m.StepsLeft = b - 1
	Fn4420(m, r)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	goto ab
T:
	o = 0
	goto c
ao:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	if bI&4 == 0 {
		goto t
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if bJ&4 == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bK != bL {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bM != bN {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if T == U {
		o = i
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aF != bO {
		goto b
	}
	aG = 16
	m.StepsLeft = b - 1
	bP = Fn6380(m, T+aG, U+aG, aF)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		o = i
		goto c
	}
	goto b
U:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bz == 0 {
		goto ao
	}
	goto V
t:
	if R != S {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bQ != bR {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bS == bT {
		o = i
		goto c
	}
	goto b
ac:
	m.StepsLeft = b - 1
	Fn697(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
ad:
	m.StepsLeft = b - 1
	aI = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aI, aJ, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	goto ae
af:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bX + 1
	goto ag
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bY + 1
	goto ai
aj:
	m.StepsLeft = b - 1
	b0 = Fn4825(m, 20)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	k = b0
	goto ak
al:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto s
am:
	base.MemoryCopy(m, Z+24, Z, Y)
	goto an
}
