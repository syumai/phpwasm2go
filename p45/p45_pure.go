package p45

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p39"
	"unsafe"
)

func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, c, f, ao, bx, by, bz, ap, aq, ar, h, bA, bB, as, bC, bD int32
	var bE, F, at, au, av, bF, bG, bH, bI, G, bJ, H, bK, aw, I, J int32
	var K, ax, bL, bM, bN, ay, bO, bP, bQ, bR, u, bS, L, v, bT, bU int32
	var az, bV, bW, aA, i, w, bX, aB, x, y, aC, N, aD, bY, z, aE int32
	var aF, O, bZ, b0, aG, aH, b1, b2, aI, b3, b4, P, aJ, aK, aL, b5 int32
	var b6, b7, b8, Q, R, b9, aM, aN, S, T, U, aO, aP, j, aQ, aR int32
	var ca, aS, aT, cb, cc, cd, aU, ce, cf, cg, ch, A, ci, aV, V, cj int32
	var ck, B, aW, aX, cl, cm, W, aY, cn, co, aZ, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, C, X, cz, k, cA, cB, cC, cD, a0, cE, a1 int32
	var a2, a3, cF, cG, cH, cI, l, Y, cJ, cK, cL, cM, a4, cN, cO, cP int32
	var n, Z, cQ, aa, cR, cS, cT, cU, a5, a6, ab, cV, cW, cX, cY, o int32
	var ac, cZ, p, e, ad, a7, c0, a8, ae, a9, D, E, c1, ba, c2, c3 int32
	var bb, af, bc, ag, bd, c4, c5, c6, c7, c8, c9, da, q, be, ah, bf int32
	var bg, ai, g, db, r, dc, aj, dd, bh, de, bi, bj, bk, df, s, dg int32
	var dh, di, dj, dk, dl, dm, bl, dn, bm, do, dp, dq, dr, bn, ds, dt int32
	var bo, bp, du, dv, dw, bq, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var bs, dG, dH, t, ak, dI, dJ, dK, dL, bt, d, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, al, eh, ei, ej, ek, el int32
	var em, en, eo, ep, am, bu, an, eq int32
	var er, es, bv, et, eu int64
	_ = c4
	bw = m.G0
	c = bw - 96
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao&1 != 0 {
		goto s
	}
	if f&268435491 == 0 {
		goto g
	}
	if f&268435456 != 0 {
		goto t
	}
	if f&32 != 0 {
		goto u
	}
	if f&3 != 0 {
		goto v
	}
g:
	ap = 65536
	aq = ao & ap
	ar = f & ap
	if aq == ar {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dt
	if ar != 0 {
		goto x
	}
	bo = 8399416
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	if aq != 0 {
		goto z
	}
	bp = 8399429
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8839052, c+16)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if br == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn4579(m, l0+44, dE+br, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if l2 != 0 {
		goto B
	}
	bs = 125
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	t = dH
	ak = dG * 24
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto i
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if dI != 0 {
		goto E
	}
F:
	bt = 24
	t = t + bt
	ak = ak - bt
	goto D
t:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dB
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8840833, c - -64)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dy
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8839472, c+48)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dv
	if f&1 != 0 {
		goto G
	}
	bq = 8452709
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8839812, c+32)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if f&1 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8839652, c+80)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
w:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bA&64 != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	as = bB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4986(m, h)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bE | 131072
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if F != 0 {
		goto I
	}
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if P == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 0 {
		goto K
	}
	aU = P << 4
	if aJ == 1 {
		goto L
	}
	m.StepsLeft = b - 1
	cg = Fn5034(m, aU)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	A = cg
M:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	aV = A
	V = A + ci<<4
N:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = B + (cj + ck<<4)
	aX = aW - 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aW-8))))
	if cl == 12 {
		goto P
	}
	W = aX
Q:
	aY = V + B
	*(*int32)(unsafe.Add(a, uint32(aY-16))) = W
	*(*int32)(unsafe.Add(a, uint32(aY-8))) = 12
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cn == 11 {
		goto R
	}
S:
	aZ = B - 16
	if V+aZ != aV {
		B = aZ
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cp + cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cr != 0 {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cs != 1 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+76)))
	if cu != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	cv = Fn4531(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cv
b:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = cy
	X = cx * 24
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X != 0 {
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if a3 == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4579(m, l0+88, cF+a3, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	l = cI
	Y = cH * 24
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto j
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cJ != 0 {
		goto W
	}
X:
	a4 = 24
	l = l + a4
	Y = Y - a4
	goto V
I:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au != 0 {
		goto Y
	}
	ay = F << 4
	if at == 1 {
		goto Z
	}
	m.StepsLeft = b - 1
	bQ = Fn5034(m, ay)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = bQ
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	L = u
	v = u + bS<<4
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = bT + bU<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bV != bW {
		goto ac
	}
	x = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + az
	aC = 16
	N = *(*int32)(unsafe.Add(a, uint32(y-aC)))
	aD = 12
	bY = *(*int32)(unsafe.Add(a, uint32(y-aD)))
	z = x + v
	aE = 8
	aF = z - aE
	O = *(*int32)(unsafe.Add(a, uint32(y-aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = O
	*(*int32)(unsafe.Add(a, uint32(z-aD))) = bY
	*(*int32)(unsafe.Add(a, uint32(z-aC))) = N
	if O&65280 != 0 {
		goto ae
	}
	aG = O
af:
	aH = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(y-aH)))
	*(*int32)(unsafe.Add(a, uint32(z-aH))) = b1
	if aG&255 == 11 {
		goto ag
	}
ah:
	aI = x - 16
	if v+aI != L {
		x = aI
		goto ad
	}
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b3 + b4
	goto J
Y:
	av = (F + au) << 4
	if at == 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	bH = Fn5034(m, av)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = bH
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = 4
	I = bK << (uint(aw) % 32)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I - 16
	K = J + (G + bJ<<(uint(aw)%32))
	ax = I + (H - 16)
	er = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(K))) = es
	if J != 0 {
		I = J
		goto al
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bL == 1 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4986(m, H)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
an:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = bN
	v = K
	goto ab
aj:
	m.StepsLeft = b - 1
	bF = Fn4984(m, av)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = bF
	goto ak
am:
	m.StepsLeft = b - 1
	Fn24569(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
Z:
	m.StepsLeft = b - 1
	bO = Fn4984(m, ay)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	u = bO
	goto aa
ac:
	aA = 16
	i = v - aA
	w = az - aA
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = bv
	et = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(i))) = et
	if base.I32_wrap_i64(bv)&255 == 11 {
		goto ap
	}
aq:
	aB = 16
	if base.B2i32(L == i) == 0 {
		i = i - aB
		w = w - aB
		goto ao
	}
	goto ai
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bX&-33558529 | 33554432
	goto aq
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = b0
	goto af
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b2&-33558529 | 33554432
	goto ah
K:
	aL = (P + aK) << 4
	if aJ == 1 {
		goto ar
	}
	m.StepsLeft = b - 1
	b7 = Fn5034(m, aL)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Q = b7
as:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = 4
	S = aM << (uint(aN) % 32)
	T = R
	U = Q + b9<<(uint(aN)%32)
	aO = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = T + S
	j = 16
	eu = *(*int64)(unsafe.Add(a, uint32(aP-j)))
	aQ = U + S
	aR = 8
	ca = *(*int32)(unsafe.Add(a, uint32(aP-aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ-aR))) = ca
	*(*int64)(unsafe.Add(a, uint32(aQ-j))) = eu
	aS = U - j
	aT = aO + j
	if S != aT {
		T = T - j
		U = aS
		aO = aT
		goto at
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cb == 1 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4986(m, R)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
av:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = cd
	V = aM<<4 + aS
	goto N
ar:
	m.StepsLeft = b - 1
	b5 = Fn4984(m, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Q = b5
	goto as
au:
	m.StepsLeft = b - 1
	Fn24569(m, R)
	a = m.M
	b = m.StepsLeft
	goto av
L:
	m.StepsLeft = b - 1
	ce = Fn4984(m, aU)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	A = ce
	goto M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = cm
	goto Q
R:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = co&-67112961 | 67108864
	goto S
U:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if cz == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cA != l0 {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cB&16 != 0 {
		goto aw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a0 == -1 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = cE<<4 + a0
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
d:
	a2 = 24
	C = C + a2
	X = X - a2
	goto T
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = cC + cD
	goto ax
j:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if cN == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = cP
	Z = cO * 24
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto k
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if cQ == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if cR != l0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	if cS == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	m.StepsLeft = b - 1
	Fn363(m, l0, aa, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
e:
	a5 = 24
	n = n + a5
	Z = Z - a5
	goto ay
W:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	cL = *(*int32)(unsafe.Add(a, uint32(l+20)))
	m.StepsLeft = b - 1
	Fn376(m, cK, cL, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto X
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if a6 == 0 {
		goto h
	}
	ab = l0 + 132
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn4579(m, ab, cV+a6, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	o = cY
	ac = cX * 24
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if cZ == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad+(a7|c0)<<2)))
	if a8 == -1 {
		goto l
	}
	ae = a8 + ad
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a9 == e {
		ag = ae
		goto m
	}
	D = ae
	E = a9
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(c1 != a7) != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ba != c2 {
		goto n
	}
	m.StepsLeft = b - 1
	c3 = Fn24543(m, E+16, e+16, ba)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		ag = D
		goto m
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bb == -1 {
		goto l
	}
	af = bb + ad
	bc = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bc != e {
		D = af
		E = bc
		goto aA
	}
	ag = af
m:
	bd = ag
aB:
	if bd != 0 {
		goto aC
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if c6&4 != 0 {
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if c7 != 11 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c8&-16781313 | 16777216
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+16)))
	if da&128 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 40 <= uint32(be-ah) {
		goto aD
	}
	bf = 56
	bg = be - q
	if uint32(bg) <= uint32(bf) {
		goto aE
	}
	ai = bg
aF:
	m.StepsLeft = b - 1
	g = Fn5034(m, ai)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + ai
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 56
	r = g + 16
aG:
	base.MemoryCopy(m, r, p, int32(40))
	dc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dc | 8
	aj = r
aH:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dd != 1 {
		goto aI
	}
	m.StepsLeft = b - 1
	bh = Fn4984(m, 40)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.MemoryCopy(m, bh, aj, int32(40))
	bi = bh
aJ:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bj + 1
	bk = bj * 24
	df = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	s = bk + df
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dg&64 != 0 {
		goto aK
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = dh & -17
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if di&64 == 0 {
		goto aL
	}
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dk == 0 {
		dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		dm = Fn4541(m, e+16, dl)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = dm
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bl
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bm = (bl | dn) << 2
	do = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dp = *(*int32)(unsafe.Add(a, uint32(bm+do)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(dq+bm))) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dr + 1
f:
	bn = 24
	o = o + bn
	ac = ac - bn
	goto az
l:
	bd = 0
	goto aB
aC:
	m.StepsLeft = b - 1
	c4 = Fn377(m, l0, p, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto f
o:
	aj = p
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 40
	r = ah
	goto aG
aE:
	ai = bf
	goto aF
aI:
	bi = aj
	goto aJ
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dj + 1
	goto aM
x:
	bo = 8399539
	goto y
z:
	bp = 8399548
	goto A
G:
	bq = 8740444
	goto H
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if dN == 0 {
		goto aN
	}
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if dP == 0 {
		goto aP
	}
aQ:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if dR == 0 {
		goto aR
	}
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if dT == 0 {
		goto aT
	}
aU:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dV == 0 {
		goto aV
	}
aW:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if dX == 0 {
		goto aX
	}
aY:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if dZ == 0 {
		goto aZ
	}
a0:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d1 == 0 {
		goto a1
	}
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if d3 == 0 {
		goto a3
	}
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if d5 == 0 {
		goto a5
	}
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if d7 == 0 {
		goto a7
	}
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if d9 == 0 {
		goto a9
	}
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if eb == 0 {
		goto bb
	}
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if ed == 0 {
		goto bd
	}
be:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ef == 0 {
		goto bf
	}
bg:
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eh != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = al
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if em != 1 {
		goto bi
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if eo != 0 {
		goto bj
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am&16 == 0 {
		an = am
		goto r
	}
	bu = am | 64
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bu
	an = bu
r:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an | eq&1612759296
	m.G0 = c + 96
	m.StepsLeft = b
	return
B:
	bs = 113
	goto C
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(t+20)))
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn378(m, dJ, dK, l0, 0, bs)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto F
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = dO
	goto aO
aP:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = dQ
	goto aQ
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dS
	goto aS
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = dU
	goto aU
aV:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = dW
	goto aW
aX:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = dY
	goto aY
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d0
	goto a0
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = d2
	goto a2
a3:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d4
	goto a4
a5:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d6
	goto a6
a7:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = d8
	goto a8
a9:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = ea
	goto ba
bb:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = ec
	goto bc
bd:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ee
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = eg
	goto bg
bh:
	if al == 0 {
		goto p
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ei&32 == 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	m.StepsLeft = b - 1
	Fn4521(m, 1, 8998811, c)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = en
	goto r
bj:
	m.StepsLeft = b - 1
	Fn379(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn428(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ce, n, aC, ah, D, r, w, x, E, F, aD, cf, cg, aE, ch int32
	var K, L, N, O, P, Q, G, ci, aF, V, H, cj, aG, aH, ai, aI int32
	var ck, aJ, cl, aK, cm, cn, W, aL, g, k, h, l, co, aj, cp, X int32
	var Y, aM, aN, aO, ak, i, cq, y, aP, I, cr, cs, c, aQ, o, d int32
	var aR, J, e, z, R, aS, f, aT, Z, ct, S, cu, cv, cw, cx, cy int32
	var q, j, aU, cz, cA, cB, cC, cD, aV, aW, cE, cF, cG, aX, cH, cI int32
	var aY, aZ, a0, cJ, a1, cK, a2, cL, a3, cM, a4, a5, cN, a6, aa, cO int32
	var a7, cP, cQ, a8, a9, al, cR, am, an, cS, cT, ba, bb, cU, bc, bd int32
	var be, cV, bf, bg, cW, bh, cX, cY, bi, cZ, bj, bk, bl, bm, bn, ao int32
	var bo, bp, bq, ap, c0, T, U, br, c1, c2, bs, c3, c4, c5, c6, c7 int32
	var c8, bt, bu, bv, bw, bx, by, bz, u, c9, da, ab, db, bA, bB, aq int32
	var ar, bC, bD, dc, dd, bE, ac, bF, ad, bG, de, df, bH, bI, A, dg int32
	var dh, di, bJ, bK, dj, bL, as, dk, dl, dm, dn, bM, ae, bN, do, dp int32
	var bO, dq, B, dr, ds, bP, bQ, at, au, bR, bS, dt, du, bT, af, bU int32
	var ag, bV, dv, bW, bX, av, dw, aw, bY, dx, dy, bZ, dz, ax, dA, dB int32
	var b0, b1, dC, b2, dD, dE, b3, dF, b4, dG, dH, b5, b6, dI, dJ, b7 int32
	var s, b8, b9, p, dK, v, dL, dM, dN, dO, dP, dQ, dR, dS, dT, ay int32
	var dU, az, ca, cb, aA, dV, cc, dW, dX, t int32
	var aB, dY, cd float64
	_, _ = do, dI
	C = 0
	ce = m.G0
	n = ce - 80
	m.G0 = n
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = l1
	D = C
	r = C
	w = C
	x = C
	E = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch F - 90 {
	case 0, 7, 8, 10, 12, 14, 18, 20, 21, 22, 24, 25, 32:
		goto I
	case 1, 2, 3, 4, 5, 6, 9, 11, 13, 15, 16, 17, 19, 23, 26, 27, 28, 29, 30, 31, 33:
		goto j
	case 34:
		goto J
	default:
	}
	aD = F - 65
	if base.B2i32(18 < uint32(aD))|base.B2i32(int32(1)<<(uint(aD)%32)&313509 == 0) != 0 {
		goto K
	}
I:
	K = D
	L = r + 1
	N = w
	O = x
	P = E
h:
	ah = ah + 1
	D = K
	r = L
	w = N
	x = O
	E = P
	goto H
d:
	m.G0 = n + 80
	m.StepsLeft = b
	return t
L:
	m.StepsLeft = b - 1
	Fn727(m, 8758096)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Q = -1
	if E != 0 {
		goto N
	}
	G = r
O:
	ci = base.B2i32(uint32(l0) < uint32(G))
	aF = x & 1
	if aF != 0 {
		goto P
	}
	V = r
Q:
	if base.B2i32(ci == 0)&base.B2i32(uint32(l0) <= uint32(V)) == 0 {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if uint32(l0) <= uint32(cn) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn727(m, 8648525)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	goto M
U:
	if x&1 != 0 {
		goto L
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+27)))
	if cg&8 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn24871(m, 8472714)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	t = -1
	goto d
j:
	m.StepsLeft = b - 1
	Fn727(m, 8483391)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	switch F - 42 {
	case 0, 1:
		goto U
	case 2, 3, 4:
		goto j
	case 5:
		K = D
		L = r
		N = w
		O = x
		P = E
		goto h
	default:
	}
	if F == 33 {
		K = D
		L = r
		N = w
		O = x
		P = E
		goto h
	}
	if F == 0 {
		goto T
	}
	goto j
J:
	K = r
	L = r
	N = w
	O = x
	P = 1
	goto h
a:
	m.StepsLeft = b
	return 0
V:
	aE = r + base.B2i32(F == 43)
	K = D
	L = aE
	N = aE
	O = 1
	P = E
	goto h
N:
	G = D
	goto O
P:
	V = -1
	goto Q
R:
	if l3&2 != 0 {
		t = Q
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn3247(m)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if uint32(l0) < uint32(G) {
		goto W
	}
	aG = 8424263
X:
	if V == G {
		goto Y
	}
	aH = aG
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aH
	if uint32(l0) < uint32(G) {
		goto aa
	}
	ai = V
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ai
	if ai == 1 {
		goto ac
	}
	aI = 8527735
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	m.StepsLeft = b - 1
	Fn4528(m, 8603217, n)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aJ&64 != 0 {
		t = Q
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	aK = cl - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aK
	if aK != 0 {
		t = Q
		goto d
	}
	if aJ&128 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn4986(m, H)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	t = Q
	goto d
W:
	aG = 8430348
	goto X
Y:
	aH = 8399022
	goto Z
aa:
	ai = G
	goto ab
ac:
	aI = 9076941
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn24569(m, H)
	a = m.M
	b = m.StepsLeft
	t = Q
	goto d
S:
	if aF != 0 {
		goto af
	}
	W = w
ag:
	aL = 0
	g = l0
	k = l1
	h = aL
	l = C
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		t = aL
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = k + base.B2i32(co == 124)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cp&254 == 42 {
		goto ah
	}
	ak = aj
	i = l
ai:
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aP = cq + h<<4
	I = aP + 48
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aP+56))))
	if cr == 10 {
		goto aj
	}
	c = I
ak:
	aQ = 1
	o = g - aQ
	d = h + aQ
	aR = 0
	J = ak
	e = aR
	z = I
	R = aR
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	f = J + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aT == 33 {
		J = f
		e = aS
		goto g
	}
	if aT == 47 {
		goto al
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	switch y - 97 {
	case 0:
		goto q
	case 1:
		goto am
	case 2, 4, 6, 8, 9, 10, 12, 16, 19, 20, 21, 22, 23, 24:
		goto i
	case 3:
		goto an
	case 5:
		goto r
	case 7:
		goto s
	case 11:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 15:
		goto ar
	case 17:
		goto as
	case 18:
		goto at
	case 25:
		goto au
	default:
	}
	switch y - 65 {
	case 0:
		goto q
	case 1, 3, 4, 6:
		goto i
	case 2:
		goto av
	case 5:
		goto r
	case 7:
		goto s
	default:
	}
	switch y - 80 {
	case 0:
		goto aw
	case 1, 2:
		goto i
	case 3:
		goto ax
	default:
	}
	bz = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + bz
	u = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c9 == bz {
		goto ay
	}
az:
	if e&1 != 0 {
		goto aA
	}
aB:
	if u != 0 {
		goto aC
	}
aD:
	if e&1 != 0 {
		goto aE
	}
	bH = 18
aF:
	p = bH
c:
	dK = *(*int32)(unsafe.Add(a, _consts[2]))
	if dK != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if l3&2 != 0 {
		goto aG
	}
	if v == 0 {
		goto f
	}
	switch p - 12 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2, 3, 4, 5:
		goto i
	case 6:
		goto aJ
	case 7:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = v
	m.StepsLeft = b - 1
	Fn699(m, d, 8527715, n+32)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.StepsLeft = b - 1
	Fn4986(m, dP)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn698(m, d, p, I)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
k:
	ay = -1
	if i == 0 {
		t = ay
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	if dU == 0 {
		t = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	t = ay
	goto d
af:
	W = r - w
	goto ag
t:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cc
	g = o
	k = f
	h = d
	l = i
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 16
	dV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cc = dV
	goto t
v:
	ca = 0
	if e&base.B2i32(az == ca) == ca {
		aA = az
		goto u
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	cc = cb
	goto t
aG:
	if base.B2i32(v == 0)|base.B2i32(4294967293 < uint32(p-20)) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4986(m, v)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto k
aJ:
	m.StepsLeft = b - 1
	Fn696(m, d, v, I)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
i:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if e&1 != 0 {
		goto aL
	}
	b9 = 16
aM:
	p = b9
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(cM))) = b8
	g = o
	k = f
	h = d
	l = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	g = o
	k = f
	h = d
	l = i
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	g = o
	k = f
	h = d
	l = i
	goto b
y:
	dG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = dH
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = dG
	b5 = e & 1
	if b5 != 0 {
		goto aN
	}
	b6 = 9076941
aO:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = b6
	m.StepsLeft = b - 1
	dI = Fn4500(m, n+76, 0, 8604495, n - -64)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if b5 != 0 {
		goto aP
	}
	b7 = 30
aQ:
	p = b7
	goto c
z:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	b8 = b4
	goto x
aR:
	b3 = g - W
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF + h<<4 + 48
	g = W
	k = aM
	h = b3 + h
	l = Y
	goto b
ah:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 8
	aM = aj + 1
	aN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if g != W {
		goto aR
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	ak = aM
	i = Y
	goto ai
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	c = cs + 8
	goto ak
al:
	Z = 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ct != 7 {
		J = f
		z = c
		R = Z
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cu) < 2 {
		J = f
		z = c
		R = Z
		goto g
	}
	m.StepsLeft = b - 1
	cv = Fn4588(m, S)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if cx&64 != 0 {
		J = f
		z = c
		R = Z
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cy - 1
	J = f
	z = c
	R = Z
	goto g
A:
	m.StepsLeft = b - 1
	dD = Fn717(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	p = e & 1
	goto c
aS:
	m.StepsLeft = b - 1
	b1 = Fn710(m, c, d)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto aT
	}
	b2 = 4
aU:
	p = b2
	goto c
aV:
	m.StepsLeft = b - 1
	dA = Fn721(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto aW
	}
	b0 = 22
aX:
	p = b0
	goto c
au:
	if e&1 == 0 {
		ax = z
		goto B
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if dz != 1 {
		ax = z
		goto B
	}
	ax = 0
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	g = o
	k = f
	h = d
	l = i
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e&1 == 0 {
		goto C
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dw != 1 {
		goto C
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aw
	if y != 102 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
aY:
	m.StepsLeft = b - 1
	Fn729(m, av)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g = o
	k = f
	h = d
	l = i
	goto b
av:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(bI == 1)&e != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bI - 6 {
	case 0:
		goto D
	default:
	case 2:
		goto aZ
	}
a0:
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	if di == 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if e&1 != 0 {
		goto a3
	}
	bO = 30
a4:
	p = bO
	goto c
aq:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv == 8 {
		s = c
		goto e
	}
	bw = 0
	bx = 1
	if (e^-1|base.B2i32(bv != bx))&bx == bw {
		s = bw
		goto e
	}
	if e&1 != 0 {
		goto a5
	}
	by = 18
a6:
	p = by
	goto c
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 7 {
		goto a7
	}
	if base.B2i32(y != 72)|base.B2i32(ap != 8) == 0 {
		goto a8
	}
	bt = 1
	if (e^-1|base.B2i32(ap != bt))&bt == 0 {
		goto l
	}
	if e&1 != 0 {
		goto a9
	}
	bu = 6
ba:
	p = bu
	goto c
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(ao == 7)|base.B2i32(y == 65)&base.B2i32(ao == 8) != 0 {
		s = c
		goto e
	}
	bo = 0
	bp = 1
	if (e^-1|base.B2i32(ao != bp))&bp == bo {
		s = bo
		goto e
	}
	if e&1 != 0 {
		goto bb
	}
	bq = 6
bc:
	p = bq
	goto c
as:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bk == 9 {
		s = c
		goto e
	}
	bl = 0
	bm = 1
	if (e^-1|base.B2i32(bk != bm))&bm == bl {
		s = bl
		goto e
	}
	if e&1 != 0 {
		goto bd
	}
	bn = 14
be:
	p = bn
	goto c
am:
	if e&1 != 0 {
		goto bf
	}
	bf = 0
bg:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bg - 2 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	bh = 1
	if (e^-1|base.B2i32(bg != bh))&bh != 0 {
		goto bj
	}
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cX)
bh:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cY)
	g = o
	k = f
	h = d
	l = i
	goto b
ax:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 6 {
		goto bk
	}
	bc = 1
	if (e^-1|base.B2i32(bb != bc))&bc != 0 {
		goto aS
	}
	bd = 0
bl:
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	g = o
	k = f
	h = d
	l = i
	goto b
aw:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a8 != 6 {
		goto bm
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am == 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	an = am
bn:
	cS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	cT = Fn24556(m, an+16)
	a = m.M
	b = m.StepsLeft
	if cS == cT {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
bo:
	if e&1 != 0 {
		goto bp
	}
	ba = 16
bq:
	p = ba
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	cM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a4 != 6 {
		goto br
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 == 0 {
		goto z
	}
	aa = a6
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	a7 = aa + 16
	m.StepsLeft = b - 1
	cP = Fn24556(m, a7)
	a = m.M
	b = m.StepsLeft
	if cO != cP {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	b8 = cQ
	goto x
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1 == 6 {
		goto bt
	}
	if e&base.B2i32(a1 == 1) != 0 {
		az = 0
		goto v
	}
	m.StepsLeft = b - 1
	a2 = Fn710(m, c, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if a2 != 0 {
		aA = a2
		goto u
	}
	if e&1 != 0 {
		goto bu
	}
	a3 = 4
bv:
	p = a3
	goto c
ap:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY&254 == 4 {
		goto bw
	}
	aZ = 1
	if (e^-1|base.B2i32(aY != aZ))&aZ != 0 {
		goto aV
	}
	a0 = 0
bx:
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	g = o
	k = f
	h = d
	l = i
	goto b
an:
	if e&1 != 0 {
		goto by
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cG == 5 {
		goto E
	}
	aX = 20
bz:
	m.StepsLeft = b - 1
	aB = Fn720(m, c, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(j))) = aB
	if base.F64_eq(aB, aB) != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	p = aX
	goto c
ao:
	if e&1 != 0 {
		goto bA
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cB != 4 {
		goto A
	}
bB:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = cC
bC:
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	g = o
	k = f
	h = d
	l = i
	goto b
bD:
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cD)
	aV = 0
	goto bC
bA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch cA - 1 {
	case 0:
		goto bD
	default:
		goto A
	case 3:
		goto bB
	}
F:
	*(*float64)(unsafe.Add(a, uint32(j))) = cd
	g = o
	k = f
	h = d
	l = i
	goto b
bE:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cI)
	cd = float64(0)
	goto F
E:
	dY = *(*float64)(unsafe.Add(a, uint32(c)))
	cd = dY
	goto F
by:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch cF - 1 {
	case 0:
		goto bE
	default:
		aX = 21
		goto bz
	case 4:
		goto E
	}
bw:
	a0 = c
	goto bx
bt:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	az = cK
	goto v
bu:
	a3 = 5
	goto bv
br:
	if e&base.B2i32(a4 == 1) != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	a5 = Fn710(m, c, d)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if a5 != 0 {
		aa = a5
		goto bs
	}
	goto w
bm:
	a9 = 1
	if (e^-1|base.B2i32(a8 != a9))&a9 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	al = Fn710(m, c, d)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		an = al
		goto bn
	}
	goto bo
bp:
	ba = 17
	goto bq
bk:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = cU
	goto bl
bf:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cV)
	bf = be
	goto bg
bj:
	m.StepsLeft = b - 1
	bi = Fn714(m, c, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if bi != 2 {
		goto bF
	}
	if e&1 != 0 {
		goto bG
	}
	bj = 2
bH:
	p = bj
	goto c
bi:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cW)
	g = o
	k = f
	h = d
	l = i
	goto b
bF:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(base.B2i32(bi != 0))
	g = o
	k = f
	h = d
	l = i
	goto b
bG:
	bj = 3
	goto bH
bd:
	bn = 15
	goto be
bb:
	bq = 7
	goto bc
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	g = o
	k = f
	h = d
	l = i
	goto b
a8:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if U == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(br) < 2 {
		goto m
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if c1&64 != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	bs = c2
bJ:
	m.StepsLeft = b - 1
	c3 = Fn4588(m, bs)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = c3
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	m.StepsLeft = b - 1
	c7 = m.T0[c6].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	g = o
	k = f
	h = d
	l = i
	goto b
bI:
	bs = U
	goto bJ
a9:
	bu = 7
	goto ba
a5:
	by = 19
	goto a6
ay:
	if u == 0 {
		s = c
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(da)+16))
	if ab == u {
		s = c
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if db&1 != 0 {
		goto bK
	}
	bE = ab
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bF = base.B2i32(ac == u)
	if ac == u {
		ad = bF
		goto n
	}
	if ac != 0 {
		bE = ac
		goto bL
	}
	ad = bF
n:
	bG = ad
bM:
	if bG != 0 {
		s = c
		goto e
	}
	goto az
bK:
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if bA == 0 {
		goto bN
	}
	bB = bA + 1
	aq = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = bB - 1
	bC = 0
	bD = base.B2i32(ar != bC)
	if ar == bC {
		ad = bD
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+aq)))
	if dd != u {
		bB = ar
		aq = aq + 4
		goto bO
	}
	ad = bD
	goto n
bN:
	bG = 0
	goto bM
aA:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if de == 1 {
		s = 0
		goto e
	}
	goto aB
aC:
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = df + 16
	goto aD
aE:
	bH = 19
	goto aF
D:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	B = Fn3265(m, dq)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if A != 0 {
		goto bP
	}
	bW = B
bQ:
	if bW != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto bR
	}
	bX = 30
bS:
	p = bX
	goto c
aZ:
	m.StepsLeft = b - 1
	dg = Fn710(m, c, d)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto D
	}
	goto a0
a1:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bJ == 10 {
		goto bT
	}
	bL = c
	as = bJ
bU:
	switch as {
	case 0:
		bM = 8620815
		goto G
	default:
	case 2:
		goto bV
	case 3:
		goto bW
	case 8:
		goto bX
	}
	m.StepsLeft = b - 1
	dn = Fn688(m, as)
	a = m.M
	b = m.StepsLeft
	ae = dn
o:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ae
	if e&1 != 0 {
		goto bY
	}
	bN = 9076941
bZ:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bN
	m.StepsLeft = b - 1
	do = Fn4500(m, n+76, 0, 8600961, n+48)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a2
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	bL = bK + 8
	as = dj
	goto bU
G:
	ae = bM
	goto o
bW:
	bM = 8667609
	goto G
bV:
	ae = 8681756
	goto o
bX:
	dk = *(*int32)(unsafe.Add(a, uint32(bL)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ae = dm + 16
	goto o
bY:
	bN = 8620748
	goto bZ
a3:
	bO = 31
	goto a4
bP:
	if B == 0 {
		goto y
	}
	if B == A {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ds&1 != 0 {
		goto b0
	}
	bT = B
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = base.B2i32(af == A)
	if af == A {
		ag = bU
		goto p
	}
	if af != 0 {
		bT = af
		goto b1
	}
	ag = bU
p:
	bV = ag
b2:
	if bV == 0 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = dv
	goto bQ
b0:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if bP == 0 {
		goto b3
	}
	bQ = bP + 1
	at = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = bQ - 1
	bR = 0
	bS = base.B2i32(au != bR)
	if au == bR {
		ag = bS
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)+288))
	du = *(*int32)(unsafe.Add(a, uint32(dt+at)))
	if du != A {
		bQ = au
		at = at + 4
		goto b4
	}
	ag = bS
	goto p
b3:
	bV = 0
	goto b2
bR:
	bX = 31
	goto bS
b5:
	if bY == 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto b6
	}
	bZ = 12
b7:
	p = bZ
	goto c
C:
	m.StepsLeft = b - 1
	bY = Fn728(m, c, j, av, n+76)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if bY|base.B2i32(y != 102) != 0 {
		goto b5
	}
	goto aY
b6:
	bZ = 13
	goto b7
aW:
	b0 = 23
	goto aX
aT:
	b2 = 5
	goto aU
aN:
	b6 = 8620748
	goto aO
aP:
	b7 = 31
	goto aQ
aL:
	b9 = 17
	goto aM
aI:
	m.StepsLeft = b - 1
	Fn695(m, d, v)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto f
aH:
	m.StepsLeft = b - 1
	Fn694(m, d, v)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aK:
	m.StepsLeft = b - 1
	Fn697(m, d, v, I)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ds, r, bl, bm, dt, du, dv, bn, dw, bo, dx, dy, e, bp, l, bq int32
	var br, aa, ab, dz, J, dA, bs, ac, ad, dB, dC, dD, bt, c, dE, f int32
	var ae, af, bu, bv, bw, ag, bx, ah, dF, dG, dH, dI, ai, K, dJ, dK int32
	var by, dL, bz, bA, bB, aj, bC, bD, g, s, t, bE, bF, ak, bG, bH int32
	var bI, bJ, bK, j, al, am, bL, bM, bN, an, bO, bP, ao, ap, bQ, bR int32
	var bS, aq, bT, bU, ar, as, bV, bW, bX, at, bY, bZ, b0, b1, b2, au int32
	var b3, b4, h, u, v, b5, b6, av, b7, C, dM, b8, aw, ax, ay, L int32
	var az, aA, dN, aB, b9, dO, aC, ca, cb, cc, D, dP, cd, aD, aE, ce int32
	var cf, dQ, aF, aG, w, aH, dR, dS, cg, x, aI, dT, dU, dV, ch, dW int32
	var dX, dY, ci, dZ, d0, d1, d2, d3, aJ, d4, aK, N, E, d5, cj, aL int32
	var ck, cl, d6, aM, F, O, d7, aN, d8, cm, cn, d9, P, Q, ea, aO int32
	var co, R, aP, eb, ec, ed, S, T, ee, aQ, cp, U, aR, ef, eg, cq int32
	var eh, ei, V, W, X, ej, Y, ek, G, el, em, i, k, en, d, cr int32
	var eo, aS, ep, cs, ct, aT, eq, aU, er, es, aV, et, eu, cu, ev, cv int32
	var aW, aX, ew, cw, cx, aY, ex, aZ, ey, ez, a0, cy, eA, cz, cA, cB int32
	var cC, eB, cD, eC, cE, eD, eE, eF, eG, p, eH, cF, eI, a1, a2, eJ int32
	var a3, eK, eL, eM, eN, eO, cG, y, eP, eQ, eR, eS, eT, eU, cH, eV int32
	var a4, a5, eW, a6, eX, eY, eZ, e0, e1, cI, a7, e2, e3, e4, e5, e6 int32
	var e7, cJ, cK, cL, z, a8, a9, Z, ba, e8, e9, cM, fa, fb, bb, cN int32
	var fc, cO, fd, A, fe, ff, fg, fh, bc int32
	var cP, n, cQ, cR, cS, cT, cU, cV, cW, cX, fi, fj, cY, fk, fl, fm int64
	var o, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, fn, c9, da, db, fo int64
	var bd, dc, dd, de, H, df, dg, dh, di, be, bf, q, bg, dj, dk, dl int64
	var I, dm, dn, do, dp, bh, bi, B, fp, bj, fq, bk, dq int64
	var dr float64
	_ = fg
	ds = m.G0
	r = ds - 32
	m.G0 = r
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	if bl != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bm = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bm
	m.StepsLeft = b - 1
	Fn4559(m, bm, 4, 375, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = dv
C:
	m.StepsLeft = b - 1
	dw = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4556(m, bn, l0, dw)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto D
	}
	dy = m.G0
	e = dy - 16
	m.G0 = e
	bp = 12
	l = r + bp
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if br != 0 {
		goto E
	}
F:
	bt = 0
G:
	if bt != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	A = 0
i:
	m.G0 = e + 16
	if A == 0 {
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ff = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	m.StepsLeft = b - 1
	fg = Fn4598(m, fe, l0, ff, r+16)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bc = A
l:
	m.G0 = r + 32
	m.StepsLeft = b
	return bc
B:
	bn = bl
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	dx = *(*int32)(unsafe.Add(a, uint32(bo)))
	bc = dx
	goto l
c:
	m.StepsLeft = b - 1
	Fn971(m, c)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	A = 0
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	goto c
n:
	m.StepsLeft = b - 1
	Fn4986(m, C)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cO = cN
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	goto c
e:
	bb = 1
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8
	goto c
K:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+J<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(e+bp))) = dB + dD
	bt = 1
	goto G
E:
	aa = br - 1
	ab = bq
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(uint32(aa+ab) >> 1)
	dA = *(*int32)(unsafe.Add(a, uint32(dz+J<<3)))
	m.StepsLeft = b - 1
	bs = Fn1011(m, l0, dA)
	a = m.M
	b = m.StepsLeft
	if bs < 0 {
		goto M
	}
	if bs == 0 {
		goto K
	}
	ac = aa
	ad = J + 1
N:
	if ad <= ac {
		aa = ac
		ab = ad
		goto L
	}
	goto F
M:
	ac = J - 1
	ad = ab
	goto N
H:
	m.StepsLeft = b - 1
	c = Fn968(m, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = f
	af = 8860792
	bu = 3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bv == bw {
		goto P
	}
	ah = bv - bw
Q:
	if ah == 0 {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if dI != 1718180436 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch ai - 50 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	if ai == 0 {
		K = ai
		goto f
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = 5
	goto c
V:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g = 16711935
	s = 8
	t = 24
	bE = base.I32_rotr(bD&g, s) | base.I32_rotr(bD, t)&g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE
	bF = base.I32_rotr(bC, t)&g | base.I32_rotr(bC&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	ak = base.I32_rotr(aj, t)&g | base.I32_rotr(aj&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	bG = base.I32_rotr(bB, t)&g | base.I32_rotr(bB&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = base.I32_rotr(bA, t)&g | base.I32_rotr(bA&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	bI = base.I32_rotr(bz, t)&g | base.I32_rotr(bz&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI
	bJ = f + 44
	if aj != 0 {
		goto W
	}
	bK = bJ
X:
	j = bF*6 + bK + bE + bG<<3 + bH + bI
	al = j
	am = 8954744
	bL = 5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bM == bN {
		goto Z
	}
	bP = bM - bN
aa:
	if bP == 0 {
		goto k
	}
	ao = j
	ap = 8951715
	bQ = 5
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bR == bS {
		goto ac
	}
	bU = bR - bS
ad:
	if bU == 0 {
		goto k
	}
	ar = j
	as = 8944317
	bV = 5
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bW == bX {
		goto af
	}
	bZ = bW - bX
ag:
	if bZ == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	goto c
p:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(dL)
	if 4294967292 < uint32(by-5) {
		goto V
	}
	goto o
P:
	ag = 1
	bx = bu - ag
	if bx != 0 {
		ae = ae + ag
		af = af + ag
		bu = bx
		goto O
	}
	ah = 0
	goto Q
R:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(base.B2i32(dG == 1))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+5)))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 4
	by = dF - 48
	goto p
f:
	dJ = 16191
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(dJ)
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(dK)
	by = K
	goto p
U:
	K = 4
	goto f
T:
	K = 3
	goto f
S:
	K = 2
	goto f
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	au = *(*int32)(unsafe.Add(a, uint32(j)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	h = 16711935
	u = 8
	v = 24
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(base.I32_rotr(b4&h, u) | base.I32_rotr(b4, v)&h)
	b5 = base.I32_rotr(b3, v)&h | base.I32_rotr(b3&h, u)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(b5)
	b6 = base.I32_rotr(au, v)&h | base.I32_rotr(au&h, u)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(b6)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(base.I32_rotr(b2, v)&h | base.I32_rotr(b2&h, u))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(base.I32_rotr(b1, v)&h | base.I32_rotr(b1&h, u))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(base.I32_rotr(b0, v)&h | base.I32_rotr(b0&h, u))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 20
	av = j + 44
	if au == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	C = Fn5034(m, b6<<3)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if C == 0 {
		goto ai
	}
	cP = *(*int64)(unsafe.Add(a, uint32(c)+56))
	b8 = base.I32_wrap_i64(cP)
	aw = b8 << 3
	if aw != 0 {
		goto aj
	}
ak:
	ax = aw + av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	ay = C - 8
	L = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(L)) < uint64(cP) {
		goto am
	}
	m.StepsLeft = b - 1
	aA = Fn5034(m, b8)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aA == 0 {
		goto an
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aB != 0 {
		goto ao
	}
ap:
	b9 = aB + ax
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b9
	dO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aC = b9
	ca = aA
	cb = C
	cc = dO
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cb
	m.StepsLeft = b - 1
	D = Fn5034(m, cc*6)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aD = cd * 6
	if aD != 0 {
		goto ar
	}
as:
	aE = aD + aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aE
	ce = 1
	m.StepsLeft = b - 1
	cf = Fn5042(m, ce, cd*20+40)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cf
	if cf == 0 {
		cq = D
		goto q
	}
	aF = 0
	aG = aF
	w = aF
	aH = aF
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint64(base.I64_extend_i32_u(aG)) < uint64(fj) {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4986(m, D)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aJ = Fn5034(m, d3)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aJ
	if aJ == 0 {
		goto av
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aK != 0 {
		goto aw
	}
ax:
	N = aK + aE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	cY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(cY == 0) == 0 {
		goto ay
	}
	P = N
az:
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(c6 == 0) == 0 {
		goto aA
	}
	S = P
aB:
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if c9 == 0 {
		V = S
		goto r
	}
	m.StepsLeft = b - 1
	T = Fn5034(m, base.I32_wrap_i64(c9))
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	da = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aQ = base.I32_wrap_i64(da)
	if aQ != 0 {
		goto aC
	}
aD:
	cp = aQ + S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cp
	U = 0
	aR = 16
	db = da
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(db) <= uint64(base.I64_extend_i32_u(U)) {
		goto aF
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(T+U))))
	*(*int32)(unsafe.Add(a, uint32(ef+aR))) = eg
	fo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	U = U + 1
	aR = aR + 20
	db = fo
	goto aE
W:
	bK = bJ + ak<<2 + ak
	goto X
Z:
	an = 1
	bO = bL - an
	if bO != 0 {
		al = al + an
		am = am + an
		bL = bO
		goto Y
	}
	bP = 0
	goto aa
ac:
	aq = 1
	bT = bQ - aq
	if bT != 0 {
		ao = ao + aq
		ap = ap + aq
		bQ = bT
		goto ab
	}
	bU = 0
	goto ad
af:
	at = 1
	bY = bV - at
	if bY != 0 {
		ar = ar + at
		as = as + at
		bV = bY
		goto ae
	}
	bZ = 0
	goto ag
ah:
	b7 = 0
	aC = av
	ca = b7
	cb = b7
	cc = b5
	goto aq
ai:
	cO = 1
	goto m
aj:
	base.MemoryCopy(m, C, av, aw)
	goto ak
am:
	az = ay + 8
	n = *(*int64)(unsafe.Add(a, uint32(az)))
	cQ = 56
	cR = 65280
	cS = 40
	cT = 16711680
	cU = 24
	cV = 4278190080
	cW = 8
	cX = n<<(uint(cQ)%64) | n&cR<<(uint(cS)%64) | (n&cT<<(uint(cU)%64) | n&cV<<(uint(cW)%64)) | (int64(uint64(n)>>(uint(cW)%64))&cV | int64(uint64(n)>>(uint(cU)%64))&cT | (int64(uint64(n)>>(uint(cS)%64))&cR | int64(uint64(n)>>(uint(cQ)%64))))
	*(*int64)(unsafe.Add(a, uint32(az))) = cX
	if L == 0 {
		goto aG
	}
	fi = *(*int64)(unsafe.Add(a, uint32(ay)))
	if !(fi < cX) {
		cN = 2
		goto n
	}
aG:
	ay = az
	L = L + 1
	goto al
an:
	cN = 1
	goto n
ao:
	base.MemoryCopy(m, aA, ax, aB)
	goto ap
ar:
	base.MemoryCopy(m, D, aC, aD)
	goto as
r:
	W = -1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(W+V+2))))
	if ej != 10 {
		W = X
		goto aH
	}
	m.StepsLeft = b - 1
	Y = Fn5042(m, 1, W+2)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Y
	if X != 0 {
		goto aI
	}
aJ:
	G = X + V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G + 2
	el = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if el == 0 {
		goto aK
	}
	em = m.G0
	i = em - 16
	m.G0 = i
	m.StepsLeft = b - 1
	k = Fn5042(m, 1, 48)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	d = i + 12
	m.StepsLeft = b - 1
	cr = Fn959(m, d)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		goto b
	}
	bd = 0
	dc = 4294967296
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch ep - 43 {
	case 0:
		dd = dc
		goto s
	default:
		ct = aS
		de = dc
	case 2:
		goto aL
	}
aM:
	H = -9999999
	m.StepsLeft = b - 1
	df = Fn962(m, d)
	a = m.M
	b = m.StepsLeft
	if df == H {
		q = H
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eq != 58 {
		aV = aT
		be = bd
		bf = bd
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	m.StepsLeft = b - 1
	dg = Fn962(m, d)
	a = m.M
	b = m.StepsLeft
	if dg == -9999999 {
		q = H
		goto g
	}
	dh = dg * 4294967236
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if er != 58 {
		aV = aU
		be = dh
		bf = bd
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
	m.StepsLeft = b - 1
	di = Fn962(m, d)
	a = m.M
	b = m.StepsLeft
	if di == -9999999 {
		q = H
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = es
	be = dh
	bf = di
t:
	if aV == ct {
		q = H
		goto g
	}
	q = de * (be + df*4294963696 - bf) >> 32
g:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	if q == -9999999 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if eu == 0 {
		p = k
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = q + 3600
	m.StepsLeft = b - 1
	cu = Fn959(m, d)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cu
	if cu == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if base.B2i32(aW == 0)|base.B2i32(aW == 44) != 0 {
		goto aN
	}
	bg = 0
	dj = 4294967296
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch ew - 43 {
	case 0:
		dk = dj
		goto v
	default:
		cx = aX
		dl = dj
	case 2:
		goto aO
	}
aP:
	I = -9999999
	m.StepsLeft = b - 1
	dm = Fn962(m, d)
	a = m.M
	b = m.StepsLeft
	if dm == I {
		B = I
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ex != 58 {
		a0 = aY
		bh = bg
		bi = bg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
	m.StepsLeft = b - 1
	dn = Fn962(m, d)
	a = m.M
	b = m.StepsLeft
	if dn == -9999999 {
		B = I
		goto h
	}
	do = dn * 4294967236
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ey != 58 {
		a0 = aZ
		bh = do
		bi = bg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
	m.StepsLeft = b - 1
	dp = Fn962(m, d)
	a = m.M
	b = m.StepsLeft
	if dp == -9999999 {
		B = I
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = ez
	bh = do
	bi = dp
w:
	if a0 == cx {
		B = I
		goto h
	}
	B = dl * (bh + dm*4294963696 - bi) >> 32
h:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	if B == -9999999 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cz = cy
	cA = eA
aQ:
	if cA&255 != 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cz + 1
	cB = i + 12
	m.StepsLeft = b - 1
	cC = Fn961(m, cB)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = cC
	if cC == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if eC != 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cD + 1
	m.StepsLeft = b - 1
	cE = Fn961(m, cB)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = cE
	if cE == 0 {
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if eF == 0 {
		p = k
		goto u
	}
b:
	m.StepsLeft = b - 1
	Fn958(m, k)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	p = 0
u:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p
	if p == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cF = 0
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	fp = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bj = fp
	a1 = 8
	a2 = cF
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		goto aS
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a3 = eJ + a1
	eK = *(*int32)(unsafe.Add(a, uint32(a3-8)))
	if eH != eK {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	if cF != eL {
		goto x
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	eO = Fn24549(m, eI, eM+eN)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		cG = a2
		goto y
	}
x:
	bj = bj - 1
	a1 = a1 + 20
	a2 = a2 + 1
	goto aR
aF:
	m.StepsLeft = b - 1
	Fn4986(m, T)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	V = cp
	goto r
q:
	m.StepsLeft = b - 1
	Fn4986(m, cq)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bb = ce
	goto j
au:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(dR+w))) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cg = dS + w
	x = D + aH
	aI = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(x+aI))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	ch = 8
	dW = *(*int32)(unsafe.Add(a, uint32(cg)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	*(*int32)(unsafe.Add(a, uint32(cg))) = dT<<16 | dU<<24 | dV<<(uint(ch)%32) + dW<<(uint(aI)%32) + dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ci = 4
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+ci))))
	*(*int32)(unsafe.Add(a, uint32(dY+w+ci))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*int32)(unsafe.Add(a, uint32(d0+w+ch))) = d1
	aG = aG + aI
	w = w + 20
	aH = aH + 6
	goto at
av:
	bb = 4
	goto j
aw:
	base.MemoryCopy(m, aJ, aE, aK)
	goto ax
ay:
	m.StepsLeft = b - 1
	E = Fn5034(m, base.I32_wrap_i64(cY)*12)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aL = cj * 12
	if aL != 0 {
		goto aT
	}
aU:
	ck = aL + N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ck
	m.StepsLeft = b - 1
	cl = Fn5034(m, cj<<4)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cl
	if cl == 0 {
		cq = E
		goto q
	}
	aM = 0
	F = E
	O = 8
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(base.I64_extend_i32_u(aM)) < uint64(fk) {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn4986(m, E)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	P = ck
	goto az
aT:
	base.MemoryCopy(m, E, N, aL)
	goto aU
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aN = 8
	fl = int64(*(*int32)(unsafe.Add(a, uint32(F))))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(F+4))))
	o = fl + fm<<32
	cZ = 56
	c0 = 65280
	c1 = 40
	c2 = 16711680
	c3 = 24
	c4 = 4278190080
	c5 = 8
	*(*int64)(unsafe.Add(a, uint32(d7+O-aN))) = o<<(uint(cZ)%64) | o&c0<<(uint(c1)%64) | (o&c2<<(uint(c3)%64) | o&c4<<(uint(c5)%64)) | (int64(uint64(o)>>(uint(c5)%64))&c4 | int64(uint64(o)>>(uint(c3)%64))&c2 | (int64(uint64(o)>>(uint(c1)%64))&c0 | int64(uint64(o)>>(uint(cZ)%64))))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cm = *(*int32)(unsafe.Add(a, uint32(F+aN)))
	cn = 16711935
	*(*int32)(unsafe.Add(a, uint32(d8+O))) = base.I32_rotr(cm&cn, aN) | base.I32_rotr(cm, int32(24))&cn
	aM = aM + 1
	F = F + 12
	O = O + 16
	goto aV
aA:
	m.StepsLeft = b - 1
	Q = Fn5034(m, base.I32_wrap_i64(c6))
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aO = base.I32_wrap_i64(c7)
	if aO != 0 {
		goto aX
	}
aY:
	co = aO + P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = co
	R = 0
	aP = 12
	c8 = c7
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(R)) < uint64(c8) {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn4986(m, Q)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	S = co
	goto aB
aX:
	base.MemoryCopy(m, Q, P, aO)
	goto aY
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R))))
	*(*int32)(unsafe.Add(a, uint32(eb+aP))) = ec
	fn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	R = R + 1
	aP = aP + 20
	c8 = fn
	goto aZ
aC:
	base.MemoryCopy(m, T, S, aQ)
	goto aD
aI:
	base.MemoryCopy(m, Y, V+1, X)
	goto aJ
d:
	if ah == 0 {
		goto a1
	}
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dq
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dq
	m.StepsLeft = b - 1
	cM = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = 63
	*(*uint16)(unsafe.Add(a, uint32(cM))) = uint16(fb)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cM
	A = c
	goto i
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
	goto d
s:
	cs = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	ct = cs
	de = dd
	goto aM
aL:
	dd = -4294967296
	goto s
aN:
	cz = cv
	cA = aW
	goto aQ
v:
	cw = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	cx = cw
	dl = dk
	goto aP
aO:
	dk = -4294967296
	goto v
a2:
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = cG
	y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eP = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if eP == -9999999 {
		goto a3
	}
	cH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cH == 0 {
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fq = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bk = fq
	a4 = 8
	a5 = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto a5
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a6 = eW + a4
	eX = *(*int32)(unsafe.Add(a, uint32(a6-8)))
	if eV != eX {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	if 1 != eY {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	e1 = Fn24549(m, cH, eZ+e0)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		cI = a5
		goto A
	}
z:
	bk = bk - 1
	a4 = a4 + 20
	a5 = a5 + 1
	goto a4
y:
	goto a2
aS:
	cG = -9999999
	goto y
a3:
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	eS = Fn970(m, c, eQ, 0, eR)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(eU)+40)) = eS
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = cI
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e2 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	if e2 != -9999999 {
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	m.StepsLeft = b - 1
	e5 = Fn970(m, c, e3, 1, e4)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(e7)+44)) = e5
	goto d
A:
	goto a6
a5:
	cI = -9999999
	goto A
a1:
	cJ = *(*int32)(unsafe.Add(a, uint32(G+10)))
	cK = *(*int32)(unsafe.Add(a, uint32(G+6)))
	cL = *(*int32)(unsafe.Add(a, uint32(G+2)))
	z = 16711935
	a8 = 8
	a9 = 24
	dr = float64(100000)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(cL&z, a8)|base.I32_rotr(cL, a9)&z), dr), float64(-90))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(cK, a9)&z|base.I32_rotr(cK&z, a8)), dr), float64(-180))
	Z = base.I32_rotr(cJ, a9)&z | base.I32_rotr(cJ&z, a8)
	m.StepsLeft = b - 1
	ba = Fn5034(m, Z+1)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ba
	if Z != 0 {
		goto a7
	}
a8:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+ba))) = uint8(e9)
	A = c
	goto i
a7:
	base.MemoryCopy(m, ba, G+14, Z)
	goto a8
I:
	bc = 0
	goto l
}
func Fn2092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	a := m.M
	var da, k, bD, B, s, t, bE, bF, u, bG, bH, bI, bJ, bK, bL, bM int32
	var v, w, bN, bO, x, bP, bQ, bR, bS, bT, bU, bV, C, bW, i, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, D int32
	var cd, j, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, y, z, cv, cw, A, cx, cy, cz, cA, cB, cC, cD int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var E, cE, b, d, e, F, dr, l, G, cF, H, n, I, J, o, K int64
	var L, cG, N, ds, O, cH, P, Q, R, S, T, U, V, cI, W, dt int64
	var X, cJ, Y, Z, aa, ab, ac, ad, cK, ae, du, af, cL, ag, ah, ai int64
	var aj, ak, al, am, cM, an, cN, ao, ap, aq, ar, as, at, au, cO, av int64
	var cP, aw, ax, ay, az, aA, aB, cQ, aC, cR, aD, aE, aF, aG, aH, cS int64
	var aI, cT, aJ, cU, c, f, g, aK, dv, p, aL, cV, aM, q, aN, aO int64
	var r, aP, aQ, cW, aR, dw, aS, cX, aT, aU, aV, aW, aX, aY, aZ, cY int64
	var a0, dx, a1, cZ, a2, a3, a4, a5, a6, a7, c0, a8, dy, a9, c1, ba int64
	var bb, bc, bd, be, bf, bg, c2, bh, c3, bi, bj, bk, bl, bm, bn, bo int64
	var c4, bp, c5, bq, br, bs, bt, bu, bv, c6, bw, c7, bx, by, bz, bA int64
	var bB, c8, bC, c9, dz, dA, dB, dC, dD, dE, dF, dG int64
	da = m.G0
	k = da - 2048
	m.G0 = k
	bD = 1024
	B = k + bD
	base.MemoryCopy(m, B, l1, bD)
	s = -1024
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		t = B + s
		bE = 1024
		bF = t + bE
		db = *(*int64)(unsafe.Add(a, uint32(bF)))
		u = l0 + s
		dc = *(*int64)(unsafe.Add(a, uint32(u+bE)))
		*(*int64)(unsafe.Add(a, uint32(bF))) = db ^ dc
		bG = 1032
		bH = t + bG
		dd = *(*int64)(unsafe.Add(a, uint32(bH)))
		de = *(*int64)(unsafe.Add(a, uint32(u+bG)))
		*(*int64)(unsafe.Add(a, uint32(bH))) = dd ^ de
		bI = 1040
		bJ = t + bI
		df = *(*int64)(unsafe.Add(a, uint32(bJ)))
		dg = *(*int64)(unsafe.Add(a, uint32(u+bI)))
		*(*int64)(unsafe.Add(a, uint32(bJ))) = df ^ dg
		bK = 1048
		bL = t + bK
		dh = *(*int64)(unsafe.Add(a, uint32(bL)))
		di = *(*int64)(unsafe.Add(a, uint32(u+bK)))
		*(*int64)(unsafe.Add(a, uint32(bL))) = dh ^ di
		bM = s + 32
		if bM != 0 {
			s = bM
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, k, B, int32(1024))
	if l3 != 0 {
		v = -1024
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			w = k + v
			bN = 1024
			bO = w + bN
			dj = *(*int64)(unsafe.Add(a, uint32(bO)))
			x = l2 + v
			dk = *(*int64)(unsafe.Add(a, uint32(x+bN)))
			*(*int64)(unsafe.Add(a, uint32(bO))) = dj ^ dk
			bP = 1032
			bQ = w + bP
			dl = *(*int64)(unsafe.Add(a, uint32(bQ)))
			dm = *(*int64)(unsafe.Add(a, uint32(x+bP)))
			*(*int64)(unsafe.Add(a, uint32(bQ))) = dl ^ dm
			bR = 1040
			bS = w + bR
			dn = *(*int64)(unsafe.Add(a, uint32(bS)))
			do = *(*int64)(unsafe.Add(a, uint32(x+bR)))
			*(*int64)(unsafe.Add(a, uint32(bS))) = dn ^ do
			bT = 1048
			bU = w + bT
			dp = *(*int64)(unsafe.Add(a, uint32(bU)))
			dq = *(*int64)(unsafe.Add(a, uint32(x+bT)))
			*(*int64)(unsafe.Add(a, uint32(bU))) = dp ^ dq
			bV = v + 32
			if bV != 0 {
				v = bV
				continue
			}
			break
			break
		}
	} else {
	}
	C = 0
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		bW = 1024
		i = k + bW + C
		bX = i + 56
		E = *(*int64)(unsafe.Add(a, uint32(bX)))
		bY = i + 24
		cE = *(*int64)(unsafe.Add(a, uint32(bY)))
		b = 1
		d = 8589934590
		e = 4294967295
		F = E + cE + cE<<(uint(b)%64)&d*(E&e)
		bZ = i + 120
		dr = *(*int64)(unsafe.Add(a, uint32(bZ)))
		l = 32
		G = base.I64_rotl(F^dr, l)
		b0 = i + 88
		cF = *(*int64)(unsafe.Add(a, uint32(b0)))
		H = G + cF + cF<<(uint(b)%64)&d*(G&e)
		n = 40
		I = base.I64_rotl(H^E, n)
		J = I + F + I&e*(F<<(uint(b)%64)&d)
		o = 48
		K = base.I64_rotl(J^G, o)
		b1 = i + 40
		L = *(*int64)(unsafe.Add(a, uint32(b1)))
		b2 = i + 8
		cG = *(*int64)(unsafe.Add(a, uint32(b2)))
		N = L + cG + cG<<(uint(b)%64)&d*(L&e)
		b3 = i + 104
		ds = *(*int64)(unsafe.Add(a, uint32(b3)))
		O = base.I64_rotl(N^ds, l)
		b4 = i + 72
		cH = *(*int64)(unsafe.Add(a, uint32(b4)))
		P = O + cH + cH<<(uint(b)%64)&d*(O&e)
		Q = base.I64_rotl(P^L, n)
		R = Q + N + Q&e*(N<<(uint(b)%64)&d)
		S = base.I64_rotl(R^O, o)
		T = S + P + S&e*(P<<(uint(b)%64)&d)
		U = base.I64_rotl(T^Q, b)
		b5 = i + 32
		V = *(*int64)(unsafe.Add(a, uint32(b5)))
		cI = *(*int64)(unsafe.Add(a, uint32(i)))
		W = V + cI + cI<<(uint(b)%64)&d*(V&e)
		b6 = i + 96
		dt = *(*int64)(unsafe.Add(a, uint32(b6)))
		X = base.I64_rotl(W^dt, l)
		b7 = i - -64
		cJ = *(*int64)(unsafe.Add(a, uint32(b7)))
		Y = X + cJ + cJ<<(uint(b)%64)&d*(X&e)
		Z = base.I64_rotl(Y^V, n)
		aa = Z + W + Z&e*(W<<(uint(b)%64)&d)
		ab = U + aa + U&e*(aa<<(uint(b)%64)&d)
		ac = base.I64_rotl(K^ab, l)
		b8 = i + 48
		ad = *(*int64)(unsafe.Add(a, uint32(b8)))
		b9 = i + 16
		cK = *(*int64)(unsafe.Add(a, uint32(b9)))
		ae = ad + cK + cK<<(uint(b)%64)&d*(ad&e)
		ca = i + 112
		du = *(*int64)(unsafe.Add(a, uint32(ca)))
		af = base.I64_rotl(ae^du, l)
		cb = i + 80
		cL = *(*int64)(unsafe.Add(a, uint32(cb)))
		ag = af + cL + cL<<(uint(b)%64)&d*(af&e)
		ah = base.I64_rotl(ag^ad, n)
		ai = ah + ae + ah&e*(ae<<(uint(b)%64)&d)
		aj = base.I64_rotl(ai^af, o)
		ak = aj + ag + aj&e*(ag<<(uint(b)%64)&d)
		al = ac + ak + ac&e*(ak<<(uint(b)%64)&d)
		am = base.I64_rotl(al^U, n)
		cM = am + ab + am&e*(ab<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(i))) = cM
		an = base.I64_rotl(cM^ac, o)
		*(*int64)(unsafe.Add(a, uint32(bZ))) = an
		cN = an + al + an&e*(al<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(cb))) = cN
		*(*int64)(unsafe.Add(a, uint32(b1))) = base.I64_rotl(am^cN, b)
		ao = K + H + K&e*(H<<(uint(b)%64)&d)
		ap = base.I64_rotl(ak^ah, b)
		aq = ap + R + ap&e*(R<<(uint(b)%64)&d)
		ar = base.I64_rotl(aa^X, o)
		as = base.I64_rotl(aq^ar, l)
		at = ao + as + ao<<(uint(b)%64)&d*(as&e)
		au = base.I64_rotl(at^ap, n)
		cO = au + aq + au&e*(aq<<(uint(b)%64)&d)
		av = base.I64_rotl(cO^as, o)
		*(*int64)(unsafe.Add(a, uint32(b6))) = av
		*(*int64)(unsafe.Add(a, uint32(b2))) = cO
		cP = av + at + av&e*(at<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b0))) = cP
		*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_rotl(cP^au, b)
		aw = base.I64_rotl(ao^I, b)
		ax = aw + ai + aw&e*(ai<<(uint(b)%64)&d)
		ay = base.I64_rotl(ax^S, l)
		az = ar + Y + ar&e*(Y<<(uint(b)%64)&d)
		aA = ay + az + ay&e*(az<<(uint(b)%64)&d)
		aB = base.I64_rotl(aA^aw, n)
		cQ = aB + ax + aB&e*(ax<<(uint(b)%64)&d)
		aC = base.I64_rotl(cQ^ay, o)
		*(*int64)(unsafe.Add(a, uint32(b3))) = aC
		*(*int64)(unsafe.Add(a, uint32(b9))) = cQ
		cR = aC + aA + aC&e*(aA<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b7))) = cR
		*(*int64)(unsafe.Add(a, uint32(bX))) = base.I64_rotl(cR^aB, b)
		aD = base.I64_rotl(az^Z, b)
		aE = J + aD + J<<(uint(b)%64)&d*(aD&e)
		aF = base.I64_rotl(aE^aj, l)
		aG = aF + T + aF&e*(T<<(uint(b)%64)&d)
		aH = base.I64_rotl(aG^aD, n)
		cS = aH + aE + aH&e*(aE<<(uint(b)%64)&d)
		aI = base.I64_rotl(cS^aF, o)
		*(*int64)(unsafe.Add(a, uint32(ca))) = aI
		*(*int64)(unsafe.Add(a, uint32(bY))) = cS
		cT = aG + aI + aI&e*(aG<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b4))) = cT
		*(*int64)(unsafe.Add(a, uint32(b5))) = base.I64_rotl(aH^cT, b)
		cc = C + 128
		if cc != bW {
			C = cc
			continue
		}
		break
		break
	}
	D = 0
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		cd = k + 1024
		j = cd + D
		ce = j + 392
		aJ = *(*int64)(unsafe.Add(a, uint32(ce)))
		cf = j + 136
		cU = *(*int64)(unsafe.Add(a, uint32(cf)))
		c = 1
		f = 8589934590
		g = 4294967295
		aK = aJ + cU + cU<<(uint(c)%64)&f*(aJ&g)
		cg = j + 904
		dv = *(*int64)(unsafe.Add(a, uint32(cg)))
		p = 32
		aL = base.I64_rotl(aK^dv, p)
		ch = j + 648
		cV = *(*int64)(unsafe.Add(a, uint32(ch)))
		aM = aL + cV + cV<<(uint(c)%64)&f*(aL&g)
		q = 40
		aN = base.I64_rotl(aM^aJ, q)
		aO = aN + aK + aN&g*(aK<<(uint(c)%64)&f)
		r = 48
		aP = base.I64_rotl(aO^aL, r)
		ci = j + 264
		aQ = *(*int64)(unsafe.Add(a, uint32(ci)))
		cj = j + 8
		cW = *(*int64)(unsafe.Add(a, uint32(cj)))
		aR = aQ + cW + cW<<(uint(c)%64)&f*(aQ&g)
		ck = j + 776
		dw = *(*int64)(unsafe.Add(a, uint32(ck)))
		aS = base.I64_rotl(aR^dw, p)
		cl = j + 520
		cX = *(*int64)(unsafe.Add(a, uint32(cl)))
		aT = aS + cX + cX<<(uint(c)%64)&f*(aS&g)
		aU = base.I64_rotl(aT^aQ, q)
		aV = aU + aR + aU&g*(aR<<(uint(c)%64)&f)
		aW = base.I64_rotl(aV^aS, r)
		aX = aW + aT + aW&g*(aT<<(uint(c)%64)&f)
		aY = base.I64_rotl(aX^aU, c)
		cm = j + 256
		aZ = *(*int64)(unsafe.Add(a, uint32(cm)))
		cY = *(*int64)(unsafe.Add(a, uint32(j)))
		a0 = aZ + cY + cY<<(uint(c)%64)&f*(aZ&g)
		cn = j + 768
		dx = *(*int64)(unsafe.Add(a, uint32(cn)))
		a1 = base.I64_rotl(a0^dx, p)
		co = j + 512
		cZ = *(*int64)(unsafe.Add(a, uint32(co)))
		a2 = a1 + cZ + cZ<<(uint(c)%64)&f*(a1&g)
		a3 = base.I64_rotl(a2^aZ, q)
		a4 = a3 + a0 + a3&g*(a0<<(uint(c)%64)&f)
		a5 = aY + a4 + aY&g*(a4<<(uint(c)%64)&f)
		a6 = base.I64_rotl(aP^a5, p)
		cp = j + 384
		a7 = *(*int64)(unsafe.Add(a, uint32(cp)))
		cq = 128
		cr = j + cq
		c0 = *(*int64)(unsafe.Add(a, uint32(cr)))
		a8 = a7 + c0 + c0<<(uint(c)%64)&f*(a7&g)
		cs = j + 896
		dy = *(*int64)(unsafe.Add(a, uint32(cs)))
		a9 = base.I64_rotl(a8^dy, p)
		ct = j + 640
		c1 = *(*int64)(unsafe.Add(a, uint32(ct)))
		ba = a9 + c1 + c1<<(uint(c)%64)&f*(a9&g)
		bb = base.I64_rotl(ba^a7, q)
		bc = bb + a8 + bb&g*(a8<<(uint(c)%64)&f)
		bd = base.I64_rotl(bc^a9, r)
		be = bd + ba + bd&g*(ba<<(uint(c)%64)&f)
		bf = a6 + be + a6&g*(be<<(uint(c)%64)&f)
		bg = base.I64_rotl(bf^aY, q)
		c2 = bg + a5 + bg&g*(a5<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(j))) = c2
		bh = base.I64_rotl(c2^a6, r)
		*(*int64)(unsafe.Add(a, uint32(cg))) = bh
		c3 = bh + bf + bh&g*(bf<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(ct))) = c3
		*(*int64)(unsafe.Add(a, uint32(ci))) = base.I64_rotl(bg^c3, c)
		bi = aP + aM + aP&g*(aM<<(uint(c)%64)&f)
		bj = base.I64_rotl(be^bb, c)
		bk = bj + aV + bj&g*(aV<<(uint(c)%64)&f)
		bl = base.I64_rotl(a4^a1, r)
		bm = base.I64_rotl(bk^bl, p)
		bn = bi + bm + bi<<(uint(c)%64)&f*(bm&g)
		bo = base.I64_rotl(bn^bj, q)
		c4 = bo + bk + bo&g*(bk<<(uint(c)%64)&f)
		bp = base.I64_rotl(c4^bm, r)
		*(*int64)(unsafe.Add(a, uint32(cn))) = bp
		*(*int64)(unsafe.Add(a, uint32(cj))) = c4
		c5 = bp + bn + bp&g*(bn<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(ch))) = c5
		*(*int64)(unsafe.Add(a, uint32(cp))) = base.I64_rotl(c5^bo, c)
		bq = base.I64_rotl(bi^aN, c)
		br = bq + bc + bq&g*(bc<<(uint(c)%64)&f)
		bs = base.I64_rotl(br^aW, p)
		bt = bl + a2 + bl&g*(a2<<(uint(c)%64)&f)
		bu = bs + bt + bs&g*(bt<<(uint(c)%64)&f)
		bv = base.I64_rotl(bu^bq, q)
		c6 = bv + br + bv&g*(br<<(uint(c)%64)&f)
		bw = base.I64_rotl(c6^bs, r)
		*(*int64)(unsafe.Add(a, uint32(ck))) = bw
		*(*int64)(unsafe.Add(a, uint32(cr))) = c6
		c7 = bw + bu + bw&g*(bu<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(co))) = c7
		*(*int64)(unsafe.Add(a, uint32(ce))) = base.I64_rotl(c7^bv, c)
		bx = base.I64_rotl(bt^a3, c)
		by = aO + bx + aO<<(uint(c)%64)&f*(bx&g)
		bz = base.I64_rotl(by^bd, p)
		bA = bz + aX + bz&g*(aX<<(uint(c)%64)&f)
		bB = base.I64_rotl(bA^bx, q)
		c8 = bB + by + bB&g*(by<<(uint(c)%64)&f)
		bC = base.I64_rotl(c8^bz, r)
		*(*int64)(unsafe.Add(a, uint32(cs))) = bC
		*(*int64)(unsafe.Add(a, uint32(cf))) = c8
		c9 = bA + bC + bC&g*(bA<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(cl))) = c9
		*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_rotl(bB^c9, c)
		cu = D + 16
		if cu != cq {
			D = cu
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, l2, k, int32(1024))
	y = -1024
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		z = l2 + y
		cv = 1024
		cw = z + cv
		dz = *(*int64)(unsafe.Add(a, uint32(cw)))
		A = cd + y
		dA = *(*int64)(unsafe.Add(a, uint32(A+cv)))
		*(*int64)(unsafe.Add(a, uint32(cw))) = dz ^ dA
		cx = 1032
		cy = z + cx
		dB = *(*int64)(unsafe.Add(a, uint32(cy)))
		dC = *(*int64)(unsafe.Add(a, uint32(A+cx)))
		*(*int64)(unsafe.Add(a, uint32(cy))) = dB ^ dC
		cz = 1040
		cA = z + cz
		dD = *(*int64)(unsafe.Add(a, uint32(cA)))
		dE = *(*int64)(unsafe.Add(a, uint32(A+cz)))
		*(*int64)(unsafe.Add(a, uint32(cA))) = dD ^ dE
		cB = 1048
		cC = z + cB
		dF = *(*int64)(unsafe.Add(a, uint32(cC)))
		dG = *(*int64)(unsafe.Add(a, uint32(A+cB)))
		*(*int64)(unsafe.Add(a, uint32(cC))) = dF ^ dG
		cD = y + 32
		if cD != 0 {
			y = cD
			continue
		}
		break
		break
	}
	m.G0 = k + 2048
	m.StepsLeft = h
	return
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, h, cB, ab, c, s, l, aU, aV, J, cC, cD, cE, cF, ac, K int32
	var ad, aW, cG, aX, aY, cH, aZ, a0, a1, L, t, a2, cI, a3, ae, cJ int32
	var cK, a4, a5, cL, cM, a6, a7, cN, cO, a8, a9, cP, ba, cQ, i, bb int32
	var bc, cR, cS, af, bd, cT, be, bf, o, cU, ag, B, cV, cW, cX, cY int32
	var cZ, c0, c1, f, g, N, ah, c2, ai, bg, c3, aj, bh, bi, c4, c5 int32
	var bj, ak, bk, al, c6, c7, bl, C, c8, bm, am, an, O, ao, bn, P int32
	var c9, ap, da, bo, db, dc, bp, bq, dd, Q, de, p, D, aq, ar, br int32
	var as, df, dg, bs, R, dh, di, dj, dk, dl, dm, dn, at, E, bt, au int32
	var u, do, bu, dp, dq, dr, av, bv, aw, v, ds, bw, dt, du, dv, d int32
	var F, dw, bx, by, ax, w, dx, dy, ay, S, az, bz, dz, bA, bB, dA int32
	var bC, bD, bE, T, x, bF, dB, bG, aA, dC, dD, bH, bI, dE, dF, bJ int32
	var bK, dG, dH, bL, bM, dI, bN, bO, dJ, dK, dL, dM, aB, bP, q, aC int32
	var dN, bQ, bR, U, dO, dP, bS, dQ, dR, bT, r, G, aD, bU, dS, bV int32
	var bW, dT, bX, bY, dU, V, dV, bZ, dW, b0, b1, dX, b2, H, b3, dY int32
	var b4, aE, dZ, d0, aF, d1, d2, aG, b5, W, d3, j, k, b6, aH, b7 int32
	var X, y, b8, aI, Y, z, aJ, Z, b9, d4, aK, I, d5, aL, ca, d6 int32
	var cb, d7, aM, d8, cc, cd, d9, ea, eb, ec, ce, ed, ee, ef, cf, cg int32
	var eg, eh, aN, aO, ch, ei, ej, ci, ek, cj, el, aa, em, ck, en, eo int32
	var ep, eq, cl, cm, n, er, es, cn, aP, co, et, cp, cq, eu, aQ, aR int32
	var A, cr, ev, cs, aS, ew, ex, ct, cu, ey, ez, cv, cw, eA, eB, cx int32
	var cy, eC, cz, aT, e int32
	_ = c2
	cA = m.G0
	h = cA - 16
	m.G0 = h
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < ab {
		goto x
	}
	b7 = ab
y:
	X = 0
	if base.B2i32(l4 == X)|base.B2i32(b7 == X) != 0 {
		e = X
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y <= 0 {
		e = X
		goto c
	}
	b8 = 0
	aI = b8 - y
	Y = b8
	z = y
	aJ = y << 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = z - 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b9 <= 0 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = *(*int32)(unsafe.Add(a, uint32(d4+Z<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = d5
	ca = b9
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	cb = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if I != d7 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	if aM != d8 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aM == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	d9 = Fn5078(m, 8389528)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eb = Fn5092(m, d9, aM)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn5092(m, eb, 8389356)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if I == 0 {
		cg = ce
		goto j
	}
	m.StepsLeft = b - 1
	ee = Fn5092(m, ce, I)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aN = ee
C:
	aO = aN
	ch = aN
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, h+12, l0, cc)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ci = Fn5092(m, ej, 8579124)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ci
	m.StepsLeft = b - 1
	cj = Fn5092(m, ci, 9071009)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cj
	aa = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 1, 3086, cc, aa, cj, ch, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ck != 0 {
		goto E
	}
F:
	if aO != 0 {
		goto G
	}
H:
	cl = -1
	cm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cm == 0 {
		e = cl
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if n < z {
		e = cl
		goto c
	}
	if n == 1 {
		goto I
	}
	if n != z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
g:
	aT = 1
	if aT < z {
		aI = aI + aT
		Y = Y + aT
		z = Z
		aJ = aJ - 4
		goto z
	}
	e = 0
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	goto w
x:
	c = 0
	s = ab
	l = base.B2i32(cB != 0)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	aV = c << 2
	J = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	switch cC - 2000 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		j = c
		k = l
	}
d:
	b6 = j + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b6 < aH {
		c = b6
		s = aH
		l = k
		goto K
	}
	b7 = aH
	goto y
h:
	b2 = c - 1
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b3 < H {
		goto N
	}
	if H <= 0 {
		goto O
	}
	if 536870911 < uint32(H) {
		goto k
	}
	b4 = 1
	aE = int32(uint32(H+b4)>>(uint(b4)%32)) + H
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	aF = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, dZ, aE<<2)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if aF == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aG = d2
	b5 = aF
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b5+aG<<2))) = J
	j = b2
	k = l
	goto d
b:
	F = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if F == 0 {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if by != 0 {
		goto S
	}
	ax = bx
T:
	if ax == 0 {
		goto U
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w <= c {
		e = -1
		goto c
	}
	if w == 1 {
		goto V
	}
	ay = w - 1
	if ay == c {
		goto W
	}
	if ay <= c {
		goto l
	}
	S = (w + (c ^ -1)) & 3
	if S != 0 {
		goto X
	}
	bD = c
Y:
	if uint32(w-c-2) < 3 {
		goto l
	}
	bE = 2
	T = S << (uint(bE) % 32)
	x = c << (uint(bE) % 32)
	bF = bD ^ -1 + w
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bG = dB + T + x
	aA = 4
	dC = *(*int32)(unsafe.Add(a, uint32(bG+aA)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	bH = dD + T + x
	bI = 8
	dE = *(*int32)(unsafe.Add(a, uint32(bH+bI)))
	*(*int32)(unsafe.Add(a, uint32(bH+aA))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = dF + T + x
	bK = 12
	dG = *(*int32)(unsafe.Add(a, uint32(bJ+bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ+bI))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	bL = dH + T + x
	bM = 16
	dI = *(*int32)(unsafe.Add(a, uint32(bL+bM)))
	*(*int32)(unsafe.Add(a, uint32(bL+bK))) = dI
	bN = bF - aA
	if bN != 0 {
		x = x + bM
		bF = bN
		goto Z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ay
	j = c - 1
	k = d
	goto d
m:
	bt = E
	au = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	if u == 0 {
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if do != 0 {
		bt = u
		au = u
		goto aa
	}
	if au != 0 {
		goto ac
	}
	bu = E
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dp
	dq = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
ab:
	av = 1
	if at == 0 {
		d = av
		goto b
	}
	bv = E
	aw = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	if v == 0 {
		d = av
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ds != at {
		bv = v
		aw = v
		goto ae
	}
	if aw != 0 {
		goto af
	}
	bw = E
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dt
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = av
	goto b
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	dm = Fn6010(m, l0, f, g)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == -1 {
		e = -1
		goto c
	}
	at = dl
	E = bo
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto h
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cQ != 16 {
		j = c
		k = l
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i == 0 {
		goto aj
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bb&1 != 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if bc == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bb | 1
	m.StepsLeft = b - 1
	cR = Fn5927(m, l0, i, i+40, bc, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == -1 {
		e = -1
		goto c
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if af == 0 {
		d = l
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd == 0 {
		goto ak
	}
	if l == 0 {
		goto al
	}
	f = bd
	g = af
am:
	N = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = base.B2i32(N != ah)
	if N != ah {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bg = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if base.B2i32(ai == bg) == base.B2i32(c3 != bg) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if base.B2i32(aj == bh) == base.B2i32(bi != bh) {
		goto f
	}
	if aj != 0 {
		goto an
	}
ao:
	bj = 1
	if ai == 0 {
		d = bj
		goto b
	}
	ak = ai
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = g + 32
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	if al == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if c6 != c7 {
		bk = al
		goto aq
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bl != 0 {
		ak = bl
		goto ap
	}
	d = bj
	goto b
M:
	if l4 == 0 {
		goto ar
	}
	if s == 1 {
		goto as
	}
	ac = s - 1
	if ac == c {
		goto ai
	}
	if ac <= c {
		goto p
	}
	K = (s + (c ^ -1)) & 3
	if K != 0 {
		goto at
	}
	a0 = c
au:
	if uint32(s-c-2) < 3 {
		goto p
	}
	a1 = 2
	L = K << (uint(a1) % 32)
	t = c << (uint(a1) % 32)
	a2 = a0 ^ -1 + s
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = cI + L + t
	ae = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(a3+ae)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = cK + L + t
	a5 = 8
	cL = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	*(*int32)(unsafe.Add(a, uint32(a4+ae))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	a6 = cM + L + t
	a7 = 12
	cN = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	*(*int32)(unsafe.Add(a, uint32(a6+a5))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = cO + L + t
	a9 = 16
	cP = *(*int32)(unsafe.Add(a, uint32(a8+a9)))
	*(*int32)(unsafe.Add(a, uint32(a8+a7))) = cP
	ba = a2 - ae
	if ba != 0 {
		t = t + a9
		a2 = ba
		goto av
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ac
	goto h
ar:
	m.StepsLeft = b - 1
	Fn5872(m, l0, 8499229, 8744848)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		e = -1
		goto c
	}
a:
	m.StepsLeft = b
	return 0
as:
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto h
at:
	ad = aV
	aW = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	aX = cG + ad
	aY = 4
	cH = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cH
	aZ = aW - 1
	if aZ != 0 {
		ad = ad + aY
		aW = aZ
		goto aw
	}
	a0 = c + K
	goto au
aj:
	e = -1
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	d = l
	goto b
al:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bf - 2 {
	case 0, 19, 20, 21, 22:
		goto ax
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		ag = be
		goto q
	case 2, 3, 12:
		o = 36
		goto e
	case 4, 5, 6:
		goto ay
	case 13:
		goto az
	case 14:
		goto aA
	case 15, 23:
		goto aB
	case 24:
		goto aC
	default:
	}
	if bf != 2000 {
		ag = be
		goto q
	}
aC:
	o = 20
e:
	cU = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	ag = cU
q:
	m.StepsLeft = b - 1
	B = Fn5995(m, l0, cT, 21, ag)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if B == 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	cX = Fn6010(m, l0, B, cW)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == -1 {
		e = -1
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	f = B
	g = c1
	goto am
aA:
	o = 32
	goto e
ay:
	o = 16
	goto e
aB:
	o = 24
	goto e
ax:
	o = 12
	goto e
az:
	o = 52
	goto e
aD:
	e = -1
	goto c
aE:
	m.StepsLeft = b - 1
	dj = Fn6010(m, l0, f, g)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == -1 {
		e = -1
		goto c
	}
	d = 1
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if C != 0 {
		goto aF
	}
aG:
	bm = f + 32
	am = *(*int32)(unsafe.Add(a, uint32(f)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if an == 0 {
		goto aH
	}
	if am != 0 {
		bp = an
		bq = bm
		goto r
	}
	O = 1
	if C == 0 {
		d = O
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bn = 0
	P = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if base.B2i32(ao == bn)|base.B2i32(ao == P)|base.B2i32(P == bn) != 0 {
		goto aI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ap = 0
	m.StepsLeft = b - 1
	Fn5891(m, l0, c9, 1793, 2, ap, ap, ap, 9069778, h)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	d = O
	goto b
o:
	if N == 0 {
		goto f
	}
	if N != ah {
		goto aE
	}
	goto f
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if c4 != c5 {
		goto f
	}
	goto ao
aI:
	if ao|base.B2i32(P == 0) != 0 {
		d = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = P
	d = O
	goto b
aH:
	Q = 1
	if am == 0 {
		d = Q
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if de == 0 {
		d = Q
		goto b
	}
	D = am
	ar = 0
	p = D
	aq = ar
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = g + 32
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(br)))
	if as == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if df != dg {
		br = as
		goto aJ
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs != 0 {
		D = bs
		ar = p
		p = D
		aq = ar
		goto s
	}
	d = Q
	goto b
r:
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	at = dd
	E = bq
	goto m
aL:
	bo = f + 32
	db = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if db == 0 {
		goto ah
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bp = dc
	bq = bo
	goto r
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if c8 != 0 {
		goto aL
	}
	goto aG
aM:
	d = Q
	goto b
aK:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = R
aO:
	dh = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if R != 0 {
		D = R
		p = D
		goto s
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(bm))) = R
	goto aO
ac:
	bu = au
	goto ad
af:
	bw = aw
	goto ag
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	j = c - 1
	k = d
	goto d
S:
	bO = 2
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bx+c<<(uint(bO)%32)))) = dK
	if by < bO {
		j = c
		k = d
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aB = dL
	bP = c
	q = dM
	aC = 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = *(*int32)(unsafe.Add(a, uint32(dN+aC<<2)))
	if aB < q {
		goto aQ
	}
	if q <= 0 {
		goto aR
	}
	if 536870911 < uint32(q) {
		goto t
	}
	bR = 1
	U = int32(uint32(q+bR)>>(uint(bR)%32)) + q
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	bS = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, dO, U<<2)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bS == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l3))) = bS
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bT = U
	r = dR
aT:
	G = bP + 1
	if r <= G {
		goto aU
	}
	aD = r << 2
	bU = r
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = dS + aD
	bW = 4
	dT = *(*int32)(unsafe.Add(a, uint32(bV-bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dT
	bX = bU - 1
	if G < bX {
		aD = aD - bW
		bU = bX
		goto aV
	}
	bY = r + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bY
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dU+G<<2))) = bQ
	b0 = bY
aW:
	b1 = aC + 1
	dX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if b1 < dX {
		aB = b0
		bP = G
		q = bT
		aC = b1
		goto aP
	}
	j = G
	k = d
	goto d
R:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = dw
	goto T
U:
	e = -1
	goto c
V:
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	j = c - 1
	k = d
	goto d
X:
	az = c << 2
	bz = S
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = dz + az
	bB = 4
	dA = *(*int32)(unsafe.Add(a, uint32(bA+bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dA
	bC = bz - 1
	if bC != 0 {
		az = az + bB
		bz = bC
		goto aX
	}
	bD = c + S
	goto Y
aU:
	bZ = r + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bZ
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dW+r<<2))) = bQ
	b0 = bZ
	goto aW
t:
	V = 0
	m.StepsLeft = b - 1
	Fn5536(m, V, V, V, 16, V)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	e = -1
	goto c
aQ:
	bT = q
	r = aB
	goto aT
aR:
	U = 20
	goto aS
k:
	W = 0
	m.StepsLeft = b - 1
	Fn5536(m, W, W, W, 16, W)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	j = b2
	k = l
	goto d
N:
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = b3
	b5 = dY
	goto Q
O:
	aE = 2
	goto P
aY:
	m.StepsLeft = b - 1
	eg = Fn5092(m, cg, 8994174)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aN = eg
	goto C
j:
	goto aY
i:
	cf = ca - 1
	if cf != 0 {
		aL = aL + 4
		ca = cf
		goto A
	}
	goto g
B:
	cd = 0
	if I != 0 {
		aO = cd
		ch = I
		goto D
	}
	cg = cd
	goto j
E:
	en = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[en].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto F
G:
	ep = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[ep].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto H
I:
	er = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	m.T0[er].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto g
J:
	if (n+(Y-y))&3 != 0 {
		goto aZ
	}
	aR = Z
a0:
	if uint32(y-(Y+n)) <= 4294967292 {
		goto a1
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - 1
	goto g
aZ:
	cn = 0
	aP = aJ
	co = cn
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	cp = et + aP
	cq = 4
	eu = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp-cq))) = eu
	aQ = co - 1
	if cn-(aI+n)&3 != aQ {
		aP = aP + cq
		co = aQ
		goto a2
	}
	aR = aQ ^ -1 + z
	goto a0
a1:
	A = aR << 2
	cr = aR ^ -1 + n
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l4)))
	cs = ev + A
	aS = 4
	ew = *(*int32)(unsafe.Add(a, uint32(cs+aS)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	ct = ex + A
	cu = 8
	ey = *(*int32)(unsafe.Add(a, uint32(ct+cu)))
	*(*int32)(unsafe.Add(a, uint32(ct+aS))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	cv = ez + A
	cw = 12
	eA = *(*int32)(unsafe.Add(a, uint32(cv+cw)))
	*(*int32)(unsafe.Add(a, uint32(cv+cu))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l4)))
	cx = eB + A
	cy = 16
	eC = *(*int32)(unsafe.Add(a, uint32(cx+cy)))
	*(*int32)(unsafe.Add(a, uint32(cx+cw))) = eC
	cz = cr - aS
	if cz != 0 {
		A = A + cy
		cr = cz
		goto a3
	}
	goto u
	goto u
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bN, c, ay, bO, bP, bQ, bR, bS, bT, bU, bV, bW, az, k, bX int32
	var bY, bZ, i, aA, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, aB, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, aC, cv, aD, h, j, cw, cx, Q, R, cy, cz, cA int32
	var d, cB, cC, cD, cE, cF, aE, cG, aF, l, S, T, cH, cI, cJ, t int32
	var cK, cL, aG, cM, cN, cO, cP, cQ, cR, aH, cS, cT, cU, cV, cW, cX int32
	var aI, aJ, cY, aK, aL, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, u, db, aM, dc, aN, dd, U, V, de, df, dg, W, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, aO, dq, aP, n, dr, X, Y, ds, dt, du int32
	var Z, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, aQ, dF, aR, dG, aS int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, aa, dY, dZ, d0, d1, d2, d3, d4, aT, d5, d6, d7, d8, d9, aU int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ab, ej, aV, ek, aW, el, ac int32
	var ad, em, en, eo, ae, ep, eq, er, es, et, aX, eu, aY, ev, ew, o int32
	var ex, af, ag, ey, ez, eA, ah, eB, eC, eD, eE, eF, eG, aZ, eH, a0 int32
	var eI, a1, e, v, a2, eJ, a3, eK, w, eL, eM, x, a4, eN, a5, eO int32
	var y, eP, eQ, z, a6, eR, a7, eS, A, B, a8, eT, a9, eU, C, D int32
	var ba, eV, bb, eW, E, F, bc, eX, bd, eY, G, eZ, e0, H, be, e1 int32
	var bf, e2, I, e3, e4, e5, e6, J, bg, e7, bh, e8, K, e9, fa, fb int32
	var fc, L, bi, fd, bj, fe, N, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var ai, fo, bk, fp, bl, fq, aj, ak, fr, fs, ft, al, fu, fv, fw, fx int32
	var fy, fz, bm, fA, bn, fB, fC, p, fD, am, an, fE, fF, fG, ao, fH int32
	var fI, fJ, fK, fL, fM, fN, bo, fO, bp, fP, bq, ap, br, O, q, aq int32
	var r, bs, fQ, bt, fR, P, fS, fT, fU, fV, fW, bu, bv, ar, fX, fY int32
	var fZ, f0, f1, bw, f2, bx, as, at, f3, f4, f5, au, f6, f7, f8, f9 int32
	var by, ga, bz, s, av, aw, gb, gc, gd, ax, ge, gf, gg, gh, gi, gj int32
	var bA, bB, gk, bC, bD, bE, gl, bF, gm, gn, f int32
	var gp, bG, bH, bI, bJ, gq, bK, gr, gs, gt, bL, gu, bM, gv, gw int64
	g = 0
	bN = m.G0
	c = bN - 400
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != 0 {
		goto O
	}
P:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < bS {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 9076941
	m.StepsLeft = b - 1
	bV = Fn6358(m, l2, 9068124, c+352)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 0 < bV {
		goto v
	}
	f = g
c:
	m.G0 = c + 400
	m.StepsLeft = b
	return f
O:
	m.StepsLeft = b - 1
	bO = Fn6638(m, c+384, ay)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 1 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = l3
	gp = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 9076941
	m.StepsLeft = b - 1
	bQ = Fn6358(m, l2, 9068603, c+368)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ <= 0 {
		f = g
		goto c
	}
	goto P
a:
	m.StepsLeft = b
	return 0
v:
	az = l3 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	switch bX {
	case 0:
		goto R
	case 1:
		goto S
	default:
		f = g
		goto c
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 9076941
	m.StepsLeft = b - 1
	bT = Fn6358(m, l2, 9068105, c+336)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if 0 < bT {
		goto v
	}
	f = g
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 9076941
	m.StepsLeft = b - 1
	ct = Fn6358(m, l2, 9068313, c+320)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct <= 0 {
		f = g
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aC == 0 {
		goto T
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cv
U:
	if 0 < aD {
		goto V
	}
W:
	m.StepsLeft = b - 1
	gm = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	f = gm
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9076941
	m.StepsLeft = b - 1
	bY = Fn6358(m, l2, 9033653, c+16)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY <= 0 {
		f = g
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b0 != 0 {
		goto X
	}
	if aA != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	cp = Fn6346(m, l2, 8992066)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp <= 0 {
		f = g
		goto c
	}
i:
	m.StepsLeft = b - 1
	cr = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = cr
	goto c
X:
	if aA != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	cb = Fn6346(m, l2, 9028944)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		f = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ce = Fn7111(m, l2, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		f = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	m.StepsLeft = b - 1
	ci = Fn6358(m, l2, 8514539, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 < ci {
		goto i
	}
	f = g
	goto c
Z:
	m.StepsLeft = b - 1
	b1 = Fn6346(m, l2, 9029463)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		f = g
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	b4 = Fn7111(m, l2, b3)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	b6 = Fn6346(m, l2, 9030565)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		f = g
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	b9 = Fn7111(m, l2, b8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto i
	}
	f = g
	goto c
Y:
	m.StepsLeft = b - 1
	ck = Fn6346(m, l2, 9029629)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		f = g
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	cn = Fn7111(m, l2, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto i
	}
	f = g
	goto c
T:
	aD = -1
	goto U
V:
	h = l3 + 12
	j = g
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cw = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		f = 0
		goto c
	}
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = 0
	if base.B2i32(Q == R)|base.B2i32(j < R) != 0 {
		d = R
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cy <= j {
		d = 0
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+j<<2)))
	d = cA
w:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 9076941
	m.StepsLeft = b - 1
	cB = Fn6358(m, l2, 9068202, c+304)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if cD == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 9076941
	m.StepsLeft = b - 1
	cE = Fn6358(m, l2, 9067900, c+288)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE <= 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		goto ac
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cG
ad:
	if aF <= 0 {
		goto x
	}
	l = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 0
	if base.B2i32(S == T)|base.B2i32(l < T) != 0 {
		t = T
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if cH <= l {
		t = 0
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+l<<2)))
	t = cJ
y:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = l3 + 16
	m.StepsLeft = b - 1
	cK = Fn6358(m, l2, 8514628, c+272)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK <= 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if aG != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cO = Fn6346(m, l2, 8970827)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto b
	}
ag:
	m.StepsLeft = b - 1
	cQ = Fn6346(m, l2, 9034397)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aH != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cU = Fn6346(m, l2, 8927354)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 0 {
		goto b
	}
ai:
	m.StepsLeft = b - 1
	cW = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	aI = l + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		goto aj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cY
ak:
	if aI < aK {
		l = aI
		goto ae
	}
x:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL != 0 {
		goto al
	}
am:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto an
	}
ao:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fl != 0 {
		goto ap
	}
aq:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fZ == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9076941
	m.StepsLeft = b - 1
	f0 = Fn6358(m, l2, 9032704, c - -64)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 <= 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bw == 0 {
		goto ar
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = f2
as:
	if bx <= 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = 0
	if base.B2i32(as == at)|0 != 0 {
		au = at
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if f3 <= at {
		au = 0
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+0)))
	au = f5
z:
	m.StepsLeft = b - 1
	f6 = Fn6638(m, c+392, au)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gv
	m.StepsLeft = b - 1
	f8 = Fn6358(m, l2, 8748407, c+48)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 <= 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if by == 0 {
		goto at
	}
	ga = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = ga
au:
	if bz < 2 {
		goto j
	}
	s = 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = 0
	if base.B2i32(av == aw)|base.B2i32(s < aw) != 0 {
		ax = aw
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	if gb <= s {
		ax = 0
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+s<<2)))
	ax = gd
A:
	m.StepsLeft = b - 1
	ge = Fn6638(m, c+392, ax)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	gg = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg == 0 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gw
	m.StepsLeft = b - 1
	gi = Fn6358(m, l2, 8748407, c+32)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi <= 0 {
		goto b
	}
	bA = s + 1
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bB == 0 {
		goto aw
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = gk
ax:
	if bA < bC {
		s = bA
		goto av
	}
j:
	bD = j + 1
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bE == 0 {
		goto ay
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = gl
az:
	if bD < bF {
		j = bD
		goto aa
	}
	goto W
b:
	f = 0
	goto c
ac:
	aF = -1
	goto ad
af:
	m.StepsLeft = b - 1
	cM = Fn7765(m, aG, l2)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto ag
	}
	goto b
ah:
	m.StepsLeft = b - 1
	cS = Fn7765(m, aH, l2)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto ai
	}
	goto b
aj:
	aK = -1
	goto ak
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cZ == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 9076941
	m.StepsLeft = b - 1
	c9 = Fn6358(m, l2, 9032694, c+256)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 <= 0 {
		goto b
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	switch db {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		goto b
	}
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 != 0 {
		goto aE
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c3 != 0 {
		goto aF
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c6 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 9076941
	m.StepsLeft = b - 1
	c7 = Fn6358(m, l2, 9033177, c+208)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if 0 < c7 {
		goto h
	}
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 9076941
	m.StepsLeft = b - 1
	c1 = Fn6358(m, l2, 9033453, c+240)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if 0 < c1 {
		goto h
	}
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 9076941
	m.StepsLeft = b - 1
	c4 = Fn6358(m, l2, 9033487, c+224)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 0 < c4 {
		goto h
	}
	goto b
e:
	m.StepsLeft = b - 1
	d8 = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto b
	}
	goto am
aD:
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	switch dL {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
		goto b
	}
aC:
	dH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	dI = Fn7766(m, l2, dH)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto e
	}
	goto b
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aM == 0 {
		goto aL
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dc
aM:
	if aN <= 0 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	V = 0
	if base.B2i32(U == V)|0 != 0 {
		W = V
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if de <= V {
		W = 0
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df+0)))
	W = dg
B:
	m.StepsLeft = b - 1
	dh = Fn6638(m, c+392, W)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+392))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bG
	m.StepsLeft = b - 1
	dn = Fn6358(m, l2, 8748469, c+192)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn <= 0 {
		goto b
	}
aO:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if aO == 0 {
		goto aP
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = dq
aQ:
	if aP < 2 {
		goto e
	}
	n = 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	Y = 0
	if base.B2i32(X == Y)|base.B2i32(n < Y) != 0 {
		Z = Y
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if ds <= n {
		Z = 0
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt+n<<2)))
	Z = du
C:
	m.StepsLeft = b - 1
	dv = Fn6638(m, c+392, Z)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dx = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(c)+392))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dz != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = bI
	m.StepsLeft = b - 1
	dD = Fn6358(m, l2, 8748469, c+176)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD <= 0 {
		goto b
	}
aT:
	aQ = n + 1
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if aR == 0 {
		goto aU
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dG
aV:
	if aQ < aS {
		n = aQ
		goto aR
	}
	goto e
aL:
	aN = -1
	goto aM
aN:
	bH = bG - 1
	if 6 < uint64(bH) {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bH)<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	dl = Fn6346(m, l2, dk)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		goto aO
	}
	goto b
aP:
	aP = -1
	goto aQ
aS:
	bJ = bI - 1
	if 6 < uint64(bJ) {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bJ)<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	dB = Fn6346(m, l2, dA)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		goto aT
	}
	goto b
aU:
	aS = -1
	goto aV
f:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch dY {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
		goto b
	}
aK:
	m.StepsLeft = b - 1
	dU = Fn6346(m, l2, 9031725)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto b
	}
	goto f
aJ:
	m.StepsLeft = b - 1
	dS = Fn6346(m, l2, 9031717)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto f
	}
	goto b
aI:
	m.StepsLeft = b - 1
	dQ = Fn6346(m, l2, 9032131)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto f
	}
	goto b
aH:
	m.StepsLeft = b - 1
	dO = Fn6346(m, l2, 9032138)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 0 {
		goto f
	}
	goto b
aG:
	m.StepsLeft = b - 1
	dM = Fn6346(m, l2, 9031003)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto f
	}
	goto b
aX:
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	d6 = Fn7766(m, l2, d5)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		goto b
	}
	goto e
aW:
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	d0 = Fn6638(m, c+392, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto b
	}
	gq = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bK = gq - 1
	if uint64(bK) <= 6 {
		goto aY
	}
	aT = 0
aZ:
	if aT != 0 {
		goto e
	}
	goto b
aY:
	d2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	d3 = Fn6346(m, l2, d2)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aT = d3
	goto aZ
an:
	ea = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ea == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9076941
	m.StepsLeft = b - 1
	eh = Fn6358(m, l2, 9032739, c+160)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh <= 0 {
		goto b
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch ej {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		goto b
	}
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eb != 0 {
		goto a4
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ee == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9076941
	m.StepsLeft = b - 1
	ef = Fn6358(m, l2, 9033199, c+128)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if 0 < ef {
		goto k
	}
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9076941
	m.StepsLeft = b - 1
	ec = Fn6358(m, l2, 9033510, c+144)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if 0 < ec {
		goto k
	}
	goto b
d:
	m.StepsLeft = b - 1
	fj = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto b
	}
	goto ao
a3:
	e = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = 0
	if base.B2i32(e == v)|0 != 0 {
		w = v
		goto l
	}
	a2 = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if eJ <= a2 {
		w = v
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 == 0 {
		w = v
		goto l
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2))))
	w = int32(uint32(eK)>>7) & 1
l:
	if w != 0 {
		goto a5
	}
	z = 0
	if base.B2i32(e == z)|0 != 0 {
		A = z
		goto m
	}
	a6 = 0
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if eR <= a6 {
		A = z
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 0 {
		A = z
		goto m
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a6))))
	A = int32(uint32(eS)>>6) & 1
m:
	if A != 0 {
		goto D
	}
	B = 0
	if base.B2i32(e == B)|0 != 0 {
		C = B
		goto n
	}
	a8 = 0
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if eT <= a8 {
		C = B
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 == 0 {
		C = B
		goto n
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+a8))))
	C = int32(uint32(eU)>>5) & 1
n:
	if C != 0 {
		goto E
	}
	D = 0
	if base.B2i32(e == D)|0 != 0 {
		E = D
		goto o
	}
	ba = 0
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if eV <= ba {
		E = D
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bb == 0 {
		E = D
		goto o
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb+ba))))
	E = int32(uint32(eW)>>4) & 1
o:
	if E != 0 {
		goto F
	}
	F = 0
	if base.B2i32(e == F)|0 != 0 {
		G = F
		goto p
	}
	bc = 0
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if eX <= bc {
		G = F
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bd == 0 {
		G = F
		goto p
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bd+bc))))
	G = int32(uint32(eY)>>3) & 1
p:
	if G == 0 {
		goto d
	}
a6:
	m.StepsLeft = b - 1
	fh = Fn6346(m, l2, 8626509)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto b
	}
	goto d
a7:
	o = 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ag = 0
	if base.B2i32(af == ag)|base.B2i32(o < ag) != 0 {
		ah = ag
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(af)))
	if ey <= o {
		ah = 0
		goto G
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+o<<2)))
	ah = eA
G:
	m.StepsLeft = b - 1
	eB = Fn6638(m, c+392, ah)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eD = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto b
	}
	gs = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gs
	m.StepsLeft = b - 1
	eF = Fn6358(m, l2, 8748469, c+96)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto b
	}
	aZ = o + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if a0 == 0 {
		goto a9
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = eI
ba:
	if aZ < a1 {
		o = aZ
		goto a8
	}
	goto d
a1:
	m.StepsLeft = b - 1
	ev = Fn6346(m, l2, 8871624)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev != 0 {
		goto d
	}
	goto b
a2:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aV == 0 {
		goto bb
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = ek
bc:
	if aW <= 0 {
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(el)+4))
	ad = 0
	if base.B2i32(ac == ad)|0 != 0 {
		ae = ad
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if em <= ad {
		ae = 0
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en+0)))
	ae = eo
H:
	m.StepsLeft = b - 1
	ep = Fn6638(m, c+392, ae)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	gr = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gr
	m.StepsLeft = b - 1
	er = Fn6358(m, l2, 8748469, c+112)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if aX == 0 {
		goto bd
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = eu
be:
	if aY < 2 {
		goto d
	}
	goto a7
bb:
	aW = -1
	goto bc
bd:
	aY = -1
	goto be
a9:
	a1 = -1
	goto ba
I:
	L = 0
	if base.B2i32(e == L)|0 != 0 {
		N = L
		goto q
	}
	bi = 0
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	if fd <= bi {
		N = L
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj == 0 {
		N = L
		goto q
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bi))))
	N = int32(uint32(fe)>>3) & 1
q:
	if N == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ff = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto b
	}
	goto a6
F:
	m.StepsLeft = b - 1
	fb = Fn6346(m, l2, 8635336)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb == 0 {
		goto b
	}
	goto I
J:
	J = 0
	if base.B2i32(e == J)|0 != 0 {
		K = J
		goto r
	}
	bg = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e7 <= bg {
		K = J
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh == 0 {
		K = J
		goto r
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bg))))
	K = int32(uint32(e8)>>4) & 1
r:
	if K == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	e9 = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 == 0 {
		goto b
	}
	goto F
E:
	m.StepsLeft = b - 1
	e5 = Fn6346(m, l2, 8742337)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		goto b
	}
	goto J
K:
	H = 0
	if base.B2i32(e == H)|0 != 0 {
		I = H
		goto s
	}
	be = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e1 <= be {
		I = H
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bf == 0 {
		I = H
		goto s
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+be))))
	I = int32(uint32(e2)>>5) & 1
s:
	if I == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	e3 = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto b
	}
	goto E
D:
	m.StepsLeft = b - 1
	eZ = Fn6346(m, l2, 8746850)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		goto b
	}
	goto K
a5:
	m.StepsLeft = b - 1
	eL = Fn6346(m, l2, 8424202)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		goto b
	}
	x = 0
	if base.B2i32(e == x)|0 != 0 {
		y = x
		goto t
	}
	a4 = 0
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if eN <= a4 {
		y = x
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 == 0 {
		y = x
		goto t
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a5+a4))))
	y = int32(uint32(eO)>>6) & 1
t:
	if y == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	eP = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		goto b
	}
	goto D
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9076941
	m.StepsLeft = b - 1
	fm = Fn6358(m, l2, 9032750, c+80)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm <= 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	switch fo {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	default:
		goto b
	}
g:
	m.StepsLeft = b - 1
	fX = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX == 0 {
		goto b
	}
	goto aq
bh:
	ap = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	br = 0
	O = br
	q = br
	aq = 57176448
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(ap == r)|base.B2i32(q < r) != 0 {
		P = r
		goto u
	}
	bs = int32(uint32(q) >> 3)
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if fQ <= bs {
		P = r
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bt == 0 {
		P = r
		goto u
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bt+bs))))
	P = int32(uint32(fR)>>(uint((q^-1)&7)%32)) & 1
u:
	if P != 0 {
		goto bj
	}
	bu = O
bk:
	bv = q + 1
	if bv != 12 {
		O = bu
		q = bv
		aq = aq + 4
		goto bi
	}
	ar = 1
L:
	if ar == 0 {
		goto b
	}
	goto g
bl:
	p = 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	an = 0
	if base.B2i32(am == an)|base.B2i32(p < an) != 0 {
		ao = an
		goto M
	}
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	if fE <= p {
		ao = 0
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+p<<2)))
	ao = fG
M:
	m.StepsLeft = b - 1
	fH = Fn6638(m, c+392, ao)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fJ = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bM = gu - 1
	if 11 < uint64(bM) {
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bM)<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	fM = Fn6346(m, l2, fL)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto b
	}
	bo = p + 1
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if bp == 0 {
		goto bn
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = fP
bo:
	if bo < bq {
		p = bo
		goto bm
	}
	goto g
bf:
	m.StepsLeft = b - 1
	fB = Fn6346(m, l2, 8871624)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB != 0 {
		goto g
	}
	goto b
bg:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bk == 0 {
		goto bp
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = fp
bq:
	if bl <= 0 {
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	ak = 0
	if base.B2i32(aj == ak)|0 != 0 {
		al = ak
		goto N
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fr <= ak {
		al = 0
		goto N
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+0)))
	al = ft
N:
	m.StepsLeft = b - 1
	fu = Fn6638(m, c+392, al)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		goto b
	}
	gt = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bL = gt - 1
	if 11 < uint64(bL) {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	fx = Fn6346(m, l2, fw)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx == 0 {
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if bm == 0 {
		goto br
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = fA
bs:
	if bn < 2 {
		goto g
	}
	goto bl
bp:
	bl = -1
	goto bq
br:
	bn = -1
	goto bs
bn:
	bq = -1
	goto bo
bt:
	ar = 0
	goto L
bj:
	if O <= 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	fS = Fn6346(m, l2, 9034628)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS == 0 {
		ar = 0
		goto L
	}
bu:
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	fV = Fn6346(m, l2, fU)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		goto bt
	}
	bu = O + 1
	goto bk
ar:
	bx = -1
	goto as
at:
	bz = -1
	goto au
aw:
	bC = -1
	goto ax
ay:
	bF = -1
	goto az
}
func Fn7886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, hW, Z, ds, dt, hX, hY, du, hZ, h0, bn, bo, bp, h1, dv, h2 int32
	var bq, an, dw, dx, dy, br, dz, dA, bs, bt, dB, dC, bu, bv, dD, bw int32
	var bx, dE, by, bz, dF, dG, dH, dI, dJ, dK, dL, dM, h3, bA, dN, dO int32
	var bB, dP, bC, bD, dQ, bE, bF, dR, bG, bH, dS, dT, bI, dU, dV, h4 int32
	var dW, h5, dX, h6, dY, h7, dZ, h8, d0, h9, d1, ia, d2, ib, d3, ic int32
	var d4, id, d5, ie, d6, ig, d7, ih, d8, ii, d9, ij, ea, ik, eb, il int32
	var ec, im, in, ed, ee, io, ip, iq, ef, ir, c, is, ao, it, iu, iv int32
	var B, C, iw, ix, eg, iy, iz, iA, eh, iB, iC, ei, iD, iE, ap, iF int32
	var K, iG, H, iH, iI, iJ, ej, ek, iK, bJ, iL, el, iM, em, en, bK int32
	var iN, eo, iO, iP, iQ, iR, iS, iT, iU, ep, iV, iW, iX, eq, iY, er int32
	var iZ, i0, i1, i2, v, i3, i4, i5, i6, i7, i8, i9, es, ja, et, bL int32
	var jb, aq, bM, ar, bN, eu, bO, ev, jc, jd, bP, bQ, ew, bR, je, jf int32
	var bS, jg, jh, ex, ey, bT, aa, ab, ez, eA, bU, as, ji, at, eB, au int32
	var eC, eD, jj, eE, jk, eF, eG, av, bV, eH, jl, jm, D, jn, w, jo int32
	var eI, jp, eJ, bW, jq, aw, bX, ax, bY, eK, bZ, eL, jr, js, b0, b1 int32
	var eM, b2, jt, ju, b3, jv, jw, eN, eO, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, eP, eQ, b4, ay, jI, az, eR, aA, eS, eT, jJ, eU int32
	var jK, eV, eW, aB, b5, eX, jL, eY, b6, jM, aC, b7, aD, b8, eZ, b9 int32
	var e0, jN, jO, ca, cb, e1, cc, jP, jQ, cd, jR, jS, e2, e3, jT, jU int32
	var e4, jV, e5, jW, e6, ce, jX, aE, cf, aF, cg, e7, ch, e8, jY, jZ int32
	var ci, cj, e9, ck, j0, j1, cl, j2, j3, fa, fb, cm, aG, cn, co, j4 int32
	var fc, j5, cp, j6, fd, j7, fe, j8, j9, ff, ka, fg, kb, kc, kd, fh int32
	var ke, kf, fi, fj, cq, kg, fk, kh, fl, ki, r, kj, t, k, p, kk int32
	var f, kl, km, e, kn, ko, L, kp, I, kq, x, kr, fm, N, ac, fn int32
	var O, P, fo, cr, cs, ct, cu, fp, fq, fr, ks, kt, fs, ku, ft, cv int32
	var kv, cw, kw, kx, fu, ky, E, fv, cx, kz, cy, kA, F, fw, cz, kB int32
	var cA, kC, aH, kD, fx, kE, fy, y, kF, cB, kG, fz, kH, fA, kI, fB int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, aI, kS, kT, fC, s, fD, kU int32
	var kV, kW, fE, z, o, fF, cC, fG, cD, cE, kX, kY, kZ, aJ, cF, aK int32
	var q, k0, cG, cH, cI, cJ, cK, fH, n, fI, cL, k1, k2, Q, ad, aL int32
	var fJ, ae, cM, cN, k3, k4, k5, cO, cP, af, fK, fL, cQ, aM, k6, aN int32
	var fM, aO, fN, fO, k7, fP, k8, fQ, fR, aP, cR, fS, aQ, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, cS, ly, fT, lz, fU, lA, lB, lC, lD, fV int32
	var lE, lF, aR, lG, lH, fW, lI, fX, fY, lJ, aS, fZ, cT, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, cU, lV, lW, f0, lX, lY, f1, f2 int32
	var f3, f4, f5, l, f6, f7, f8, ag, ah, f9, ga, cV, aT, lZ, aU, gb int32
	var aV, gc, gd, l5, ge, l6, gf, gg, aW, cW, l7, l8, R, cX, gh, gi int32
	var l9, gj, ma, gk, cY, mb, mc, md, me, mf, mg, mh, mi, mj, mk, gl int32
	var gm, ai, cZ, ml, mm, mn, aj, mo, mp, mq, mr, ms, mt, mu, gn, mv int32
	var mw, mx, my, mz, mA, mB, J, c0, gp, gq, mC, gr, mD, gs, c1, mE int32
	var S, c2, gt, gu, mF, gv, mG, gw, c3, mH, T, c4, gx, gy, mI, gz int32
	var mJ, gA, c5, U, c6, gB, gC, mK, gD, mL, gE, c7, V, c8, gF, gG int32
	var mM, gH, mN, gI, c9, gJ, gK, ak, da, mO, mP, mQ, al, W, db, gL int32
	var gM, mR, gN, mS, gO, aX, mT, mU, mV, mW, X, dc, gP, gQ, mX, gR int32
	var mY, gS, aY, mZ, m0, m1, m2, gT, Y, dd, gU, gV, m3, gW, m4, gX int32
	var aZ, m5, m6, m7, m8, gY, gZ, m9, g, d, h, i, j, na, nb, nc int32
	var nd, g0, ne, g1, nf, g2, g3, ng, g4, de, nh, a0, df, a1, dg, g5 int32
	var dh, g6, ni, nj, di, dj, g7, dk, nk, nl, dl, nm, nn, g8, g9, no int32
	var np, ha, nq, hb, nr, A int32
	var hc, dm, dn, a2, hd, he, a3, hf, hg, a4, hh, hi, a5, hj, hk, a6 int64
	var hl, hm, a7, hn, ho, a8, hp, hq, a9, hr, hs, ba, ht, hu, bb, hv int64
	var hw, bc, hx, hy, bd, hz, hA, be, hB, hC, bf, hD, hE, bg, hF, hG int64
	var bh, hH, hI, bi, hJ, hK, do, hL, G, dp, am, hM, hN, hO, bj, dq int64
	var hP, hQ, hR, bk, hS, bl, hT, hU, bm, hV, dr, ns, nt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik
	_, _, _, _, _, _, _, _ = il, im, in, kS, ld, ll, mU, ns
	u = 0
	hW = m.G0
	Z = hW - 32
	m.G0 = Z
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if dt != 0 {
		goto av
	}
	du = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	if du != 0 {
		goto aw
	}
	if base.B2i32(l2 != 2)|base.B2i32(l1 < 2048) == 0 {
		goto ax
	}
	if l1 <= 511 {
		goto ay
	}
	if l3 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ff = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, ff, 8606681)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	fg = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 101, fg, fg)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	A = ff
c:
	m.G0 = Z + 32
	m.StepsLeft = b
	return A
av:
	m.StepsLeft = b - 1
	hX = m.T0[dt].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY == 0 {
		A = hX
		goto c
	}
a:
	m.StepsLeft = b
	return 0
aw:
	if l2 != 2 {
		A = 0
		goto c
	}
	m.StepsLeft = b - 1
	hZ = m.T0[du].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	A = hZ
	goto c
o:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	ha = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, ha, 8606681)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	hb = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 178, hb, hb)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	A = ha
	goto c
aA:
	m.StepsLeft = b - 1
	r = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if r == 0 {
		goto aB
	}
	t = -1
	k = 1
	m.StepsLeft = b - 1
	p = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e = Fn6444(m, km)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if e == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6449(m, e)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn6451(m, e)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn6451(m, e)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn6451(m, e)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if x == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fm = l2 & 3
	N = base.I32_div_u_s(l1, l2)
	ac = l1 - N*l2
	fn = 0
	if 4 <= uint32(l2) {
		goto aD
	}
	cs = fn
aE:
	ct = cs
	cu = Z + cs<<2
	fp = fm
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = N + base.B2i32(ct < ac)
	fq = 1
	fr = fp - fq
	if fr != 0 {
		ct = ct + fq
		cu = cu + 4
		fp = fr
		goto aF
	}
aG:
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ks + 1
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if kt == 0 {
		goto aH
	}
aI:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ft != 0 {
		cw = ft
		goto q
	}
	m.StepsLeft = b - 1
	cv = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cv
	if cv != 0 {
		cw = cv
		goto q
	}
	g = t
	d = e
	h = r
	i = f
	j = k
b:
	m.StepsLeft = b - 1
	Fn6265(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6265(m, p)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6265(m, i)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if j != 0 {
		goto aJ
	}
	g2 = g
aK:
	if d != 0 {
		goto aL
	}
r:
	m.StepsLeft = b - 1
	Fn6448(m, d)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	A = g2
	goto c
s:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fk = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, fk, 8606681)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fl = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 165, fl, fl)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	A = fk
	goto c
t:
	if l1 < 1024 {
		goto aM
	}
	if uint32(l1) < 4096 {
		goto aN
	}
	if uint32(l1) < 8192 {
		goto aO
	}
	fj = 5
aP:
	cq = fj
u:
	if l2 <= cq {
		goto aA
	}
	goto s
az:
	m.StepsLeft = b - 1
	ke = Fn6546(m, l3)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	kf = Fn6532(m, l3, 57121464)
	a = m.M
	b = m.StepsLeft
	fi = base.B2i32(0 < kf)
aR:
	if fi == 0 {
		goto o
	}
	if l2 < 2 {
		goto s
	}
	goto t
aS:
	m.StepsLeft = b - 1
	kc = Fn6546(m, l3)
	a = m.M
	b = m.StepsLeft
	if kc == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	kd = Fn6532(m, l3, 57121464)
	a = m.M
	b = m.StepsLeft
	fh = base.B2i32(0 < kd)
aU:
	if fh != 0 {
		goto t
	}
	goto o
ax:
	if l3 != 0 {
		goto aV
	}
aW:
	if l1 <= 6143 {
		goto aX
	}
	if l1 <= 8191 {
		goto aY
	}
	if l1 == 8192 {
		goto d
	}
	if l1 != 15360 {
		goto g
	}
d:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ee = Fn11569(m, ed, 5)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if ee != 0 {
		goto aZ
	}
	ef = 0
a0:
	if ef == 0 {
		cp = u
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn6444(m, ir)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if c == 0 {
		cp = u
		goto v
	}
	if l3 != 0 {
		B = l3
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if ao == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	iu = Fn6522(m, ao, 65537)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if iu != 0 {
		B = ao
		goto h
	}
	cn = ao
	co = u
w:
	m.StepsLeft = b - 1
	Fn6515(m, cn)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fc = co
a2:
	m.StepsLeft = b - 1
	Fn6448(m, c)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cp = fc
v:
	A = cp
	goto c
aV:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bp = bo - 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if h1&4 != 0 {
		goto a3
	}
	if bo == 0 {
		goto a4
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = *(*int32)(unsafe.Add(a, uint32(h3+bp<<2)))
	dN = 0
	dO = 16
	bB = int32(uint32(bA) >> (uint(dO) % 32))
	if bB != 0 {
		goto a5
	}
	dP = dN
a6:
	if bB != 0 {
		goto a7
	}
	bC = bA
a8:
	bD = int32(uint32(bC) >> 8)
	if bD != 0 {
		goto a9
	}
	dQ = 0
ba:
	if bD != 0 {
		goto bb
	}
	bE = bC
bc:
	bF = int32(uint32(bE) >> 4)
	if bF != 0 {
		goto bd
	}
	dR = 0
be:
	if bF != 0 {
		goto bf
	}
	bG = bE
bg:
	bH = int32(uint32(bG) >> 2)
	if bH != 0 {
		goto bh
	}
	dS = 0
bi:
	if bH != 0 {
		goto bj
	}
	dT = bG
bk:
	bI = bp<<5 | base.B2i32(bA != dN) | dP | dQ | dR | dS + base.B2i32(1 < uint32(dT))
x:
	if bI < 17 {
		goto aS
	}
	goto aW
a3:
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < dv {
		goto bl
	}
	dL = bn
bm:
	if bo != 0 {
		goto bn
	}
	dM = 0
bo:
	bI = dM
	goto x
bl:
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bq = h2
	an = bp
	dw = bn
	dx = dv
	dy = bn
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto bq
	}
	br = -1
br:
	dz = 0
	dA = 16
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = int32(uint32(bs) >> (uint(dA) % 32))
	if bt != 0 {
		goto bs
	}
	dB = dz
bt:
	dC = 0
	if bt != 0 {
		goto bu
	}
	bu = bs
bv:
	bv = int32(uint32(bu) >> 8)
	if bv != 0 {
		goto bw
	}
	dD = dC
bx:
	if bv != 0 {
		goto by
	}
	bw = bu
bz:
	bx = int32(uint32(bw) >> 4)
	if bx != 0 {
		goto bA
	}
	dE = 0
bB:
	if bx != 0 {
		goto bC
	}
	by = bw
bD:
	bz = int32(uint32(by) >> 2)
	if bz != 0 {
		goto bE
	}
	dF = 0
bF:
	if bz != 0 {
		goto bG
	}
	dG = by
bH:
	if an != 0 {
		goto bI
	}
	dH = dB | base.B2i32(bs != dC) | dD | dE | dF + base.B2i32(1 < uint32(dG))
bJ:
	dI = (br^-1)&32 + dw + dH
	dJ = 1
	dK = dx - dJ
	if dK != 0 {
		bq = bq + 4
		an = an - dJ
		dw = dI
		dx = dK
		dy = br
		goto bp
	}
	dL = dI
	goto bm
bq:
	br = dy
	goto br
bs:
	dB = dA
	goto bt
bu:
	bu = bt
	goto bv
bw:
	dD = 8
	goto bx
by:
	bw = bv
	goto bz
bA:
	dE = 4
	goto bB
bC:
	by = bx
	goto bD
bE:
	dF = 2
	goto bF
bG:
	dG = bz
	goto bH
bI:
	dH = dz
	goto bJ
bn:
	dM = dL
	goto bo
a4:
	bI = 0
	goto x
a5:
	dP = dO
	goto a6
a7:
	bC = bB
	goto a8
a9:
	dQ = 8
	goto ba
bb:
	bE = bD
	goto bc
bd:
	dR = 4
	goto be
bf:
	bG = bF
	goto bg
bh:
	dS = 2
	goto bi
bj:
	dT = bH
	goto bk
g:
	if 687736 < l1 {
		goto d
	}
	if l1 < 8 {
		goto d
	}
	hc = base.I64_extend_i32_u(l1) * 181704
	dm = hc
	dU = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = dU + 262144
	dn = int64(uint64(dm) >> 1)
	if 1048575 < uint64(dm) {
		dm = dn
		dU = dV
		goto bK
	}
	a2 = dn * dn
	h4 = base.B2i32(137438953471 < uint64(a2))
	if 137438953471 < uint64(a2) {
		goto bL
	}
	dW = 0
bM:
	if 137438953471 < uint64(a2) {
		goto bN
	}
	hd = 18
bO:
	he = int64(uint64(a2) >> (uint(hd) % 64))
	a3 = he * he
	h5 = base.B2i32(137438953471 < uint64(a3))
	if 137438953471 < uint64(a3) {
		goto bP
	}
	dX = 0
bQ:
	if 137438953471 < uint64(a3) {
		goto bR
	}
	hf = 18
bS:
	hg = int64(uint64(a3) >> (uint(hf) % 64))
	a4 = hg * hg
	h6 = base.B2i32(137438953471 < uint64(a4))
	if 137438953471 < uint64(a4) {
		goto bT
	}
	dY = 0
bU:
	if 137438953471 < uint64(a4) {
		goto bV
	}
	hh = 18
bW:
	hi = int64(uint64(a4) >> (uint(hh) % 64))
	a5 = hi * hi
	h7 = base.B2i32(137438953471 < uint64(a5))
	if 137438953471 < uint64(a5) {
		goto bX
	}
	dZ = 0
bY:
	if 137438953471 < uint64(a5) {
		goto bZ
	}
	hj = 18
b0:
	hk = int64(uint64(a5) >> (uint(hj) % 64))
	a6 = hk * hk
	h8 = base.B2i32(137438953471 < uint64(a6))
	if 137438953471 < uint64(a6) {
		goto b1
	}
	d0 = 0
b2:
	if 137438953471 < uint64(a6) {
		goto b3
	}
	hl = 18
b4:
	hm = int64(uint64(a6) >> (uint(hl) % 64))
	a7 = hm * hm
	h9 = base.B2i32(137438953471 < uint64(a7))
	if 137438953471 < uint64(a7) {
		goto b5
	}
	d1 = 0
b6:
	if 137438953471 < uint64(a7) {
		goto b7
	}
	hn = 18
b8:
	ho = int64(uint64(a7) >> (uint(hn) % 64))
	a8 = ho * ho
	ia = base.B2i32(137438953471 < uint64(a8))
	if 137438953471 < uint64(a8) {
		goto b9
	}
	d2 = 0
ca:
	if 137438953471 < uint64(a8) {
		goto cb
	}
	hp = 18
cc:
	hq = int64(uint64(a8) >> (uint(hp) % 64))
	a9 = hq * hq
	ib = base.B2i32(137438953471 < uint64(a9))
	if 137438953471 < uint64(a9) {
		goto cd
	}
	d3 = 0
ce:
	if 137438953471 < uint64(a9) {
		goto cf
	}
	hr = 18
cg:
	hs = int64(uint64(a9) >> (uint(hr) % 64))
	ba = hs * hs
	ic = base.B2i32(137438953471 < uint64(ba))
	if 137438953471 < uint64(ba) {
		goto ch
	}
	d4 = 0
ci:
	if 137438953471 < uint64(ba) {
		goto cj
	}
	ht = 18
ck:
	hu = int64(uint64(ba) >> (uint(ht) % 64))
	bb = hu * hu
	id = base.B2i32(137438953471 < uint64(bb))
	if 137438953471 < uint64(bb) {
		goto cl
	}
	d5 = 0
cm:
	if 137438953471 < uint64(bb) {
		goto cn
	}
	hv = 18
co:
	hw = int64(uint64(bb) >> (uint(hv) % 64))
	bc = hw * hw
	ie = base.B2i32(137438953471 < uint64(bc))
	if 137438953471 < uint64(bc) {
		goto cp
	}
	d6 = 0
cq:
	if 137438953471 < uint64(bc) {
		goto cr
	}
	hx = 18
cs:
	hy = int64(uint64(bc) >> (uint(hx) % 64))
	bd = hy * hy
	ig = base.B2i32(137438953471 < uint64(bd))
	if 137438953471 < uint64(bd) {
		goto ct
	}
	d7 = 0
cu:
	if 137438953471 < uint64(bd) {
		goto cv
	}
	hz = 18
cw:
	hA = int64(uint64(bd) >> (uint(hz) % 64))
	be = hA * hA
	ih = base.B2i32(137438953471 < uint64(be))
	if 137438953471 < uint64(be) {
		goto cx
	}
	d8 = 0
cy:
	if 137438953471 < uint64(be) {
		goto cz
	}
	hB = 18
cA:
	hC = int64(uint64(be) >> (uint(hB) % 64))
	bf = hC * hC
	ii = base.B2i32(137438953471 < uint64(bf))
	if 137438953471 < uint64(bf) {
		goto cB
	}
	d9 = 0
cC:
	if 137438953471 < uint64(bf) {
		goto cD
	}
	hD = 18
cE:
	hE = int64(uint64(bf) >> (uint(hD) % 64))
	bg = hE * hE
	ij = base.B2i32(137438953471 < uint64(bg))
	if 137438953471 < uint64(bg) {
		goto cF
	}
	ea = 0
cG:
	if 137438953471 < uint64(bg) {
		goto cH
	}
	hF = 18
cI:
	hG = int64(uint64(bg) >> (uint(hF) % 64))
	bh = hG * hG
	ik = base.B2i32(137438953471 < uint64(bh))
	if 137438953471 < uint64(bh) {
		goto cJ
	}
	eb = 0
cK:
	if 137438953471 < uint64(bh) {
		goto cL
	}
	hH = 18
cM:
	hI = int64(uint64(bh) >> (uint(hH) % 64))
	bi = hI * hI
	il = base.B2i32(137438953471 < uint64(bi))
	if 137438953471 < uint64(bi) {
		goto cN
	}
	ec = 0
cO:
	if 137438953471 < uint64(bi) {
		goto cP
	}
	hJ = 18
cQ:
	hK = int64(uint64(bi) >> (uint(hJ) % 64))
	do = 18
	hL = base.I64_div_u_s(base.I64_extend_i32_u(dV|(dW|dX|dY|dZ|d0|d1)+d2+d3+d4+d5+d6+d7+d8+d9+ea+eb+ec+base.B2i32(137438953471 < uint64(hK*hK)))<<(uint(do)%64), int64(378193))
	G = 63
	dp = 0
	am = int64(uint64(int64(uint64(hL*hc)>>(uint(do)%64))*hL) >> (uint(do) % 64))
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = 1
	hN = dp << (uint(hM) % 64)
	hO = hN | hM
	bj = dp * hO * 6
	im = base.B2i32(uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))))
	if uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))) {
		goto cS
	}
	dq = hN
cT:
	hP = 1
	hQ = dq << (uint(hP) % 64)
	hR = hQ | hP
	bk = dq * hR * 6
	hS = -1
	bl = G - 3
	hT = 0
	if uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))) {
		goto cU
	}
	hU = hT
cV:
	bm = hU + am
	in = base.B2i32(uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))))
	if uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))) {
		goto cW
	}
	hV = hT
cX:
	if uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))) {
		goto cY
	}
	dr = hQ
cZ:
	if 5 < G {
		G = G - 6
		dp = dr
		am = hV + bm
		goto cR
	}
	ns = base.I64_div_u_s(int64(uint64(dr*2064801792)>>18)-1229455, int64(181704))
	goto d
aX:
	if l1 == 2048 {
		goto d
	}
	if l1 == 3072 {
		goto d
	}
	if l1 != 4096 {
		goto g
	}
	goto d
aY:
	if l1 == 6144 {
		goto d
	}
	if l1 != 7680 {
		goto g
	}
	goto d
bL:
	dW = 131072
	goto bM
bN:
	hd = 19
	goto bO
bP:
	dX = 65536
	goto bQ
bR:
	hf = 19
	goto bS
bT:
	dY = 32768
	goto bU
bV:
	hh = 19
	goto bW
bX:
	dZ = 16384
	goto bY
bZ:
	hj = 19
	goto b0
b1:
	d0 = 8192
	goto b2
b3:
	hl = 19
	goto b4
b5:
	d1 = 4096
	goto b6
b7:
	hn = 19
	goto b8
b9:
	d2 = 2048
	goto ca
cb:
	hp = 19
	goto cc
cd:
	d3 = 1024
	goto ce
cf:
	hr = 19
	goto cg
ch:
	d4 = 512
	goto ci
cj:
	ht = 19
	goto ck
cl:
	d5 = 256
	goto cm
cn:
	hv = 19
	goto co
cp:
	d6 = 128
	goto cq
cr:
	hx = 19
	goto cs
ct:
	d7 = 64
	goto cu
cv:
	hz = 19
	goto cw
cx:
	d8 = 32
	goto cy
cz:
	hB = 19
	goto cA
cB:
	d9 = 16
	goto cC
cD:
	hD = 19
	goto cE
cF:
	ea = 8
	goto cG
cH:
	hF = 19
	goto cI
cJ:
	eb = 4
	goto cK
cL:
	hH = 19
	goto cM
cN:
	ec = 2
	goto cO
cP:
	hJ = 19
	goto cQ
cS:
	dq = hO
	goto cT
cU:
	hU = (bj ^ hS) << (uint(G) % 64)
	goto cV
cW:
	hV = (bk ^ hS) << (uint(bl) % 64)
	goto cX
cY:
	dr = hR
	goto cZ
aZ:
	m.StepsLeft = b - 1
	ip = Fn8540(m, ed, ee)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ef = ip
	goto a0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	if l1 <= 2047 {
		goto c0
	}
	m.StepsLeft = b - 1
	iz = Fn6546(m, B)
	a = m.M
	b = m.StepsLeft
	if iz == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	iA = Fn6532(m, B, 57121464)
	a = m.M
	b = m.StepsLeft
	eh = base.B2i32(0 < iA)
c2:
	if eh == 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if base.B2i32(ap == 0)|base.B2i32(K == 0)|base.B2i32(H == 0) != 0 {
		v = C
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = iI | 4
	iJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = iJ | 4
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ej == 0 {
		goto c4
	}
	bJ = ej
c5:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if iL == 0 {
		goto c6
	}
	if bJ != 0 {
		bK = bJ
		goto y
	}
	v = C
e:
	m.StepsLeft = b - 1
	Fn6520(m, K)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6520(m, H)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6520(m, ap)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if v == 0 {
		goto c7
	}
c8:
	if c != 0 {
		goto c9
	}
z:
	bT = v
A:
	if bT == 0 {
		aG = u
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab != 0 {
		goto da
	}
	ez = 0
db:
	if ez == 0 {
		goto dc
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bU != 0 {
		goto dd
	}
	as = 1
de:
	ji = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bU != ji {
		av = as
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if eB < at {
		av = as
		goto i
	}
	if eB <= at {
		goto df
	}
dg:
	if bU != 0 {
		goto dh
	}
	eG = -1
di:
	av = eG
i:
	bV = av
C:
	if bV < 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	eH = Fn7881(m, l0, l1, B, c)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if eH < 0 {
		aG = u
		goto B
	}
	if eH == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if w == 0 {
		goto dl
	}
	jx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = jx | 4
	m.StepsLeft = b - 1
	jy = Fn6522(m, w, 2)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy == 0 {
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	jC = Fn6930(m, D, w, jA, jB, c)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC == 0 {
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	jG = Fn6930(m, D, D, jE, jF, c)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		goto f
	}
	if D != 0 {
		goto dm
	}
	eP = 0
dn:
	if eP == 0 {
		goto do
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b4 != 0 {
		goto dp
	}
	ay = 1
dq:
	jI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if b4 != jI {
		aB = ay
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eR < az {
		aB = ay
		goto j
	}
	if eR <= az {
		goto dr
	}
ds:
	if b4 != 0 {
		goto dt
	}
	eW = -1
du:
	aB = eW
j:
	b5 = aB
D:
	if b5 != 0 {
		goto f
	}
	if c != 0 {
		goto dv
	}
E:
	cm = 1
F:
	aG = cm
B:
	if l3 != 0 {
		fc = aG
		goto a2
	}
	cn = B
	co = aG
	goto w
a1:
	cn = 0
	co = u
	goto w
c0:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8505928)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	eg = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 120, eg, eg)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	bT = 0
	goto A
c1:
	eh = 0
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8505928)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 178, ei, ei)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bT = 0
	goto A
c4:
	m.StepsLeft = b - 1
	ek = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ek
	bJ = ek
	goto c5
y:
	iN = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = iN | 4
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	*(*int32)(unsafe.Add(a, uint32(eo)+16)) = iO | 4
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	iQ = Fn7877(m, iP, K, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ == 0 {
		v = C
		goto e
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	iT = Fn7877(m, iS, H, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT == 0 {
		v = C
		goto e
	}
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ep = Fn7880(m, ap, K, H, l1)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if ep < 0 {
		v = C
		goto e
	}
	if ep == 0 {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	eq = Fn7880(m, ap, iW, iX, l1)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if eq < 0 {
		v = C
		goto e
	}
	if eq == 0 {
		goto G
	}
	er = 1
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = iZ + er
	v = er
	goto e
c6:
	m.StepsLeft = b - 1
	el = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	en = 0
	if base.B2i32(em == en)|base.B2i32(el == en) != 0 {
		v = C
		goto e
	}
	bK = em
	goto y
dx:
	v = C
	goto e
G:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	i1 = Fn7877(m, i0, H, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		goto dw
	}
	goto dx
c7:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn6513(m, i6)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6513(m, i8)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto c8
c9:
	es = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if es != 0 {
		goto dy
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+24))
	et = ja - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = et
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(jb+et<<2)))
	if uint32(bL) <= uint32(aq) {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bL - aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM - ar
	bN = 1
	eu = (bM - bN) & 15
	if ar&bN == 0 {
		bP = ar
		bQ = eu
		goto I
	}
	bO = 1
	ev = ar - bO
	if bM&15 != bO {
		bP = ev
		bQ = eu - bO
		goto I
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jd
	bP = ev
	bQ = 15
I:
	if bL == aq+bN {
		goto H
	}
	ew = bP
	bR = bQ
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR == 0 {
		goto dA
	}
	bS = bR - 1
dB:
	if bS != 0 {
		goto dC
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jh
	ex = 15
dD:
	ey = ew - 2
	if ey != 0 {
		ew = ey
		bR = ex
		goto dz
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	goto z
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = es - 1
	goto z
dA:
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jf
	bS = 15
	goto dB
dC:
	ex = bS - 1
	goto dD
da:
	ez = aa
	goto db
dc:
	if aa != 0 {
		goto dE
	}
	eA = base.B2i32(ab != 0)
dF:
	bV = eA
	goto C
dE:
	eA = -1
	goto dF
dd:
	as = -1
	goto de
df:
	au = at<<2 - 4
	eC = at + 1
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = eC - 1
	if eD <= 0 {
		goto dH
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aa)))
	eE = *(*int32)(unsafe.Add(a, uint32(jj+au)))
	jk = *(*int32)(unsafe.Add(a, uint32(ab)))
	eF = *(*int32)(unsafe.Add(a, uint32(jk+au)))
	if uint32(eF) < uint32(eE) {
		av = as
		goto i
	}
	if uint32(eF) <= uint32(eE) {
		au = au - 4
		eC = eD
		goto dG
	}
	goto dg
dH:
	bV = 0
	goto C
dh:
	eG = 1
	goto di
dj:
	nt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(nt, int64(32))
	goto dk
dl:
	if c != 0 {
		goto dI
	}
J:
	cm = 0
	goto F
dI:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eI != 0 {
		goto dJ
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eJ = jp - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eJ
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(jq+eJ<<2)))
	if uint32(bW) <= uint32(aw) {
		goto K
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = bW - aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX - ax
	bY = 1
	eK = (bX - bY) & 15
	if ax&bY == 0 {
		b0 = ax
		b1 = eK
		goto L
	}
	bZ = 1
	eL = ax - bZ
	if bX&15 != bZ {
		b0 = eL
		b1 = eK - bZ
		goto L
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = js
	b0 = eL
	b1 = 15
L:
	if bW == aw+bY {
		goto K
	}
	eM = b0
	b2 = b1
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == 0 {
		goto dL
	}
	b3 = b2 - 1
dM:
	if b3 != 0 {
		goto dN
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jw
	eN = 15
dO:
	eO = eM - 2
	if eO != 0 {
		eM = eO
		b2 = eN
		goto dK
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	goto J
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eI - 1
	goto J
dL:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ju
	b3 = 15
	goto dM
dN:
	eN = b3 - 1
	goto dO
f:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8429067)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 177, e4, e4)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if c != 0 {
		goto dP
	}
M:
	cm = 0
	goto F
dm:
	eP = w
	goto dn
do:
	if w != 0 {
		goto dQ
	}
	eQ = base.B2i32(D != 0)
dR:
	b5 = eQ
	goto D
dQ:
	eQ = -1
	goto dR
dp:
	ay = -1
	goto dq
dr:
	aA = az<<2 - 4
	eS = az + 1
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = eS - 1
	if eT <= 0 {
		goto dT
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(w)))
	eU = *(*int32)(unsafe.Add(a, uint32(jJ+aA)))
	jK = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = *(*int32)(unsafe.Add(a, uint32(jK+aA)))
	if uint32(eV) < uint32(eU) {
		aB = ay
		goto j
	}
	if uint32(eV) <= uint32(eU) {
		aA = aA - 4
		eS = eT
		goto dS
	}
	goto ds
dT:
	b5 = 0
	goto D
dt:
	eW = 1
	goto du
dv:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eX != 0 {
		goto dU
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eY = jL - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eY
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(jM+eY<<2)))
	if uint32(b6) <= uint32(aC) {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = b6 - aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7 - aD
	b8 = 1
	eZ = (b7 - b8) & 15
	if aD&b8 == 0 {
		ca = aD
		cb = eZ
		goto O
	}
	b9 = 1
	e0 = aD - b9
	if b7&15 != b9 {
		ca = e0
		cb = eZ - b9
		goto O
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	ca = e0
	cb = 15
O:
	if b6 == aC+b8 {
		goto N
	}
	e1 = ca
	cc = cb
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		goto dW
	}
	cd = cc - 1
dX:
	if cd != 0 {
		goto dY
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jS
	e2 = 15
dZ:
	e3 = e1 - 2
	if e3 != 0 {
		e1 = e3
		cc = e2
		goto dV
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	goto E
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eX - 1
	goto E
dW:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jQ
	cd = 15
	goto dX
dY:
	e2 = cd - 1
	goto dZ
dP:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e5 != 0 {
		goto d0
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e6 = jW - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e6
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(jX+e6<<2)))
	if uint32(ce) <= uint32(aE) {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = ce - aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf - aF
	cg = 1
	e7 = (cf - cg) & 15
	if aF&cg == 0 {
		ci = aF
		cj = e7
		goto Q
	}
	ch = 1
	e8 = aF - ch
	if cf&15 != ch {
		ci = e8
		cj = e7 - ch
		goto Q
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jZ
	ci = e8
	cj = 15
Q:
	if ce == aE+cg {
		goto P
	}
	e9 = ci
	ck = cj
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == 0 {
		goto d2
	}
	cl = ck - 1
d3:
	if cl != 0 {
		goto d4
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j3
	fa = 15
d5:
	fb = e9 - 2
	if fb != 0 {
		e9 = fb
		ck = fa
		goto d1
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	goto M
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e5 - 1
	goto M
d2:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j1
	cl = 15
	goto d3
d4:
	fa = cl - 1
	goto d5
ay:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fd = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, fd, 8606681)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fe = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 120, fe, fe)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	A = fd
	goto c
aT:
	fh = 0
	goto aU
aQ:
	fi = 0
	goto aR
aM:
	cq = 2
	goto u
aN:
	cq = 3
	goto u
aO:
	fj = 4
	goto aP
aB:
	A = 0
	goto c
p:
	g = t
	d = u
	h = r
	i = 0
	j = k
	goto b
aC:
	g = t
	d = 0
	h = r
	i = f
	j = k
	goto b
aD:
	O = fn
	P = Z
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = N + base.B2i32(O < ac)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = N + base.B2i32(O+3 < ac)
	*(*int32)(unsafe.Add(a, uint32(P+8))) = N + base.B2i32(O+2 < ac)
	fo = 4
	*(*int32)(unsafe.Add(a, uint32(P+fo))) = N + base.B2i32(O+1 < ac)
	cr = O + fo
	if cr != l2&-4 {
		O = cr
		P = P + 16
		goto d6
	}
	if fm == 0 {
		goto aG
	}
	cs = cr
	goto aE
aH:
	m.StepsLeft = b - 1
	fs = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fs
	if fs == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	goto aI
q:
	kw = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = kw | 4
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kx != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	fu = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fu
	if fu == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
d7:
	E = l0 + 32
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fv != 0 {
		cy = fv
		goto R
	}
	m.StepsLeft = b - 1
	cx = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cx
	if cx != 0 {
		cy = cx
		goto R
	}
	g = t
	d = e
	h = r
	i = f
	j = k
	goto b
R:
	kA = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = kA | 4
	F = l0 + 36
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fw != 0 {
		cA = fw
		goto S
	}
	m.StepsLeft = b - 1
	cz = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cz
	if cz != 0 {
		cA = cz
		goto S
	}
	g = t
	d = e
	h = r
	i = f
	j = k
	goto b
S:
	kC = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = kC | 4
	if l2 != 2 {
		goto d8
	}
	s = u
	fD = u
d9:
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	kV = Fn6518(m, kU, l3)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fE = 0
	z = fE
	o = r
	fF = fE
	cC = fD
	fG = u
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch z {
	case 0:
		cF = E
		aK = cC
		goto T
	case 1:
		goto eb
	default:
	}
	cD = z - 2
	cE = 0
	if base.B2i32(s == cE)|base.B2i32(cD < cE) != 0 {
		aJ = cE
		goto U
	}
	kX = *(*int32)(unsafe.Add(a, uint32(s)))
	if kX <= cD {
		aJ = 0
		goto U
	}
	kY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+cD<<2)))
	aJ = kZ
U:
	cF = aJ
	aK = aJ
T:
	q = *(*int32)(unsafe.Add(a, uint32(cF)))
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k0 | 4
	cG = *(*int32)(unsafe.Add(a, uint32(Z+z<<2)))
	cH = cG + fG
	cI = 0
	cJ = fF
	cK = cI
	fH = cI
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = -1
	fI = cK + cG
	cL = 0
	m.StepsLeft = b - 1
	k1 = Fn7258(m, q, fI, cL, cL, cL, l4, e)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	Q = cJ
	ad = cK
	aL = fH
	fJ = fI
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z <= cI {
		goto V
	}
	ae = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ae {
	case 0:
		cP = E
		goto X
	case 1:
		goto ee
	default:
	}
	cM = ae - 2
	cN = 0
	if base.B2i32(s == cN)|base.B2i32(cM < cN) != 0 {
		cO = cN
		goto Y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if k3 <= cM {
		cO = 0
		goto Y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4+cM<<2)))
	cO = k5
Y:
	cP = cO
X:
	af = *(*int32)(unsafe.Add(a, uint32(cP)))
	if af != 0 {
		goto ef
	}
	fK = 0
eg:
	if fK == 0 {
		goto eh
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cQ != 0 {
		goto ei
	}
	aM = 1
ej:
	k6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cQ != k6 {
		aP = aM
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if fM < aN {
		aP = aM
		goto k
	}
	if fM <= aN {
		goto ek
	}
el:
	if cQ != 0 {
		goto em
	}
	fR = -1
en:
	aP = fR
k:
	cR = aP
Z:
	if cR != 0 {
		goto eo
	}
	aQ = 0
	m.StepsLeft = b - 1
	k9 = Fn7258(m, q, fJ, aQ, aQ, aQ, l4, e)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 != 0 {
		ae = aQ
		goto W
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b - 1
	aH = Fn6267(m, l2-2)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if aH == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fx != 0 {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aH
	fy = l2 - 2
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn11760(m, 20, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if y != 0 {
		goto es
	}
et:
	aI = 0
eu:
	if aI == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	kS = Fn6277(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	fC = fy - 1
	if fC != 0 {
		fy = fC
		goto er
	}
	s = aH
	fD = aI
	goto d9
ep:
	m.StepsLeft = b - 1
	Fn6280(m, fx, 3727)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto eq
es:
	m.StepsLeft = b - 1
	cB = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fz = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fz
	if fz == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fA = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fA
	if fA == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fB = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	if fB != 0 {
		aI = y
		goto eu
	}
l:
	m.StepsLeft = b - 1
	Fn6515(m, cB)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	Fn6515(m, kL)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	Fn6515(m, kN)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	Fn6515(m, kP)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, y, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto et
aa:
	m.StepsLeft = b - 1
	Fn6513(m, gZ)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ev:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if ah != 0 {
		goto ew
	}
	f9 = 0
ex:
	if f9 == 0 {
		goto ey
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cV != 0 {
		goto ez
	}
	aT = 1
eA:
	lZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cV != lZ {
		aW = aT
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if gb < aU {
		aW = aT
		goto m
	}
	if gb <= aU {
		goto eB
	}
eC:
	if cV != 0 {
		goto eD
	}
	gg = -1
eE:
	aW = gg
m:
	cW = aW
ab:
	if 0 <= cW {
		goto ac
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(E)))
	l8 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l8
	*(*int32)(unsafe.Add(a, uint32(F))) = l7
	R = 0
	if base.B2i32(l == R)|0 != 0 {
		cY = R
		goto ad
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cX <= R {
		cY = R
		goto ad
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gi = gh + 0
	l9 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if cX-1 != R {
		goto eF
	}
	gk = R
eG:
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	cY = l9
ad:
	m.StepsLeft = b - 1
	mb = Fn6271(m, l, cY, 1)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb != 0 {
		goto ac
	}
	g = n
	d = e
	h = l
	i = f
	j = k
	goto b
eb:
	cF = F
	aK = cC
	goto T
ae:
	f8 = f5 + 1
	if f8 < l2 {
		z = f8
		o = l
		fF = f6
		cC = aK
		fG = f7
		goto ea
	}
	goto ev
af:
	f5 = f2
	l = f3
	f6 = f1
	f7 = f4
	goto ae
eH:
	if 2 <= z {
		goto eI
	}
eJ:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lR = Fn6518(m, lQ, I)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	lT = Fn7257(m, l4, 3, z)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	cU = Fn6517(m, q)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if cU == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	if o == 0 {
		goto eK
	}
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	f0 = lW
eL:
	m.StepsLeft = b - 1
	lX = Fn6271(m, o, cU, f0)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		gZ = cU
		goto aa
	}
	f1 = Q
	f2 = z
	f3 = o
	f4 = cH
	goto af
eM:
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
V:
	m.StepsLeft = b - 1
	lb = Fn6481(m, x, q, 57121464)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	ld = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = lf | 4
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	lh = Fn6498(m, I, x, lg, e)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == 0 {
		goto eN
	}
	switch z {
	case 0:
		goto eO
	case 1:
		goto eP
	default:
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lu = Fn6469(m, I, lt, q, e)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 0 {
		goto ag
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ee:
	cP = F
	goto X
ef:
	fK = q
	goto eg
eh:
	if q != 0 {
		goto eQ
	}
	fL = base.B2i32(af != 0)
eR:
	cR = fL
	goto Z
eQ:
	fL = -1
	goto eR
ei:
	aM = -1
	goto ej
ek:
	aO = aN<<2 - 4
	fN = aN + 1
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = fN - 1
	if fO <= 0 {
		goto eT
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(q)))
	fP = *(*int32)(unsafe.Add(a, uint32(k7+aO)))
	k8 = *(*int32)(unsafe.Add(a, uint32(af)))
	fQ = *(*int32)(unsafe.Add(a, uint32(k8+aO)))
	if uint32(fQ) < uint32(fP) {
		aP = aM
		goto k
	}
	if uint32(fQ) <= uint32(fP) {
		aO = aO - 4
		fN = fO
		goto eS
	}
	goto el
eT:
	cR = 0
	goto Z
em:
	fR = 1
	goto en
eo:
	fS = ae + 1
	if fS == z {
		goto V
	}
	ae = fS
	goto W
eN:
	m.StepsLeft = b - 1
	lj = Fn11749(m)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 25165932 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	ll = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ln = Fn7257(m, l4, 2, Q)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln != 0 {
		cJ = Q + 1
		cK = ad
		fH = aL
		goto ec
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ag:
	m.StepsLeft = b - 1
	lC = Fn6475(m, x, I, cH-4)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 1 < fV {
		goto eU
	}
	if fV != 1 {
		goto eV
	}
	lE = *(*int32)(unsafe.Add(a, uint32(x)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	aR = lF
ah:
	if 4294967288 < uint32(aR-16) {
		goto eH
	}
	m.StepsLeft = b - 1
	lG = Fn7257(m, l4, 2, Q)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fW = Q + 1
	if base.B2i32(l2 < 5) == 0 {
		goto eW
	}
	if aL != 4 {
		aS = ad
		goto n
	}
	m.StepsLeft = b - 1
	Fn6280(m, o, 3728)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fX = 0
	m.StepsLeft = b - 1
	fY = Fn6269(m, fX)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if fY != 0 {
		f1 = fW
		f2 = -1
		f3 = fY
		f4 = fX
		goto af
	}
	g = n
	d = e
	h = 0
	i = f
	j = k
	goto b
eO:
	m.StepsLeft = b - 1
	lw = Fn7257(m, l4, 3, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	cS = Fn6517(m, q)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if cS == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fT = 0
	if o == fT {
		goto eX
	}
	lz = *(*int32)(unsafe.Add(a, uint32(o)))
	fU = lz
eY:
	m.StepsLeft = b - 1
	lA = Fn6271(m, o, cS, fU)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA != 0 {
		f5 = fT
		l = o
		f6 = cJ
		f7 = cH
		goto ae
	}
	gZ = cS
	goto aa
eP:
	lp = *(*int32)(unsafe.Add(a, uint32(E)))
	lq = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	lr = Fn6469(m, I, lp, lq, e)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	goto ag
eX:
	fU = -1
	goto eY
eU:
	aR = -1
	goto ah
eV:
	aR = 0
	goto ah
n:
	fZ = aS + cG
	cT = 0
	m.StepsLeft = b - 1
	lK = Fn7258(m, q, fZ, cT, cT, cT, l4, e)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK != 0 {
		Q = fW
		ad = aS
		aL = aL + 1
		fJ = fZ
		goto ed
	}
	goto eM
eZ:
	aS = ad - 1
	goto n
eW:
	if 8 < uint32(aR) {
		goto eZ
	}
	aS = ad + 1
	goto n
eI:
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lO = Fn6518(m, lM, lN)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	goto eJ
eK:
	f0 = -1
	goto eL
ac:
	md = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	me = Fn6481(m, I, md, 57121464)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if me == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	mh = Fn6481(m, x, mg, 57121464)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if mh == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	mj = Fn6469(m, L, I, x, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	if l2 == 2 {
		goto ai
	}
	gl = 3
	if l2 <= gl {
		goto e0
	}
	gm = l2
e1:
	ai = 0
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 0
	if base.B2i32(s == cZ)|base.B2i32(ai < cZ) != 0 {
		aj = cZ
		goto aj
	}
	ml = *(*int32)(unsafe.Add(a, uint32(s)))
	if ml <= ai {
		aj = 0
		goto aj
	}
	mm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm+ai<<2)))
	aj = mn
aj:
	mo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	mq = Fn6481(m, mo, mp, 57121464)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	mt = Fn6469(m, L, L, ms, e)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt != 0 {
		goto e3
	}
	g = n
	d = e
	h = l
	i = f
	j = k
	goto b
ew:
	f9 = ag
	goto ex
ey:
	if ag != 0 {
		goto e4
	}
	ga = base.B2i32(ah != 0)
e5:
	cW = ga
	goto ab
e4:
	ga = -1
	goto e5
ez:
	aT = -1
	goto eA
eB:
	aV = aU<<2 - 4
	gc = aU + 1
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = gc - 1
	if gd <= 0 {
		goto e7
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ge = *(*int32)(unsafe.Add(a, uint32(l5+aV)))
	l6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	gf = *(*int32)(unsafe.Add(a, uint32(l6+aV)))
	if uint32(gf) < uint32(ge) {
		aW = aT
		goto m
	}
	if uint32(gf) <= uint32(ge) {
		aV = aV - 4
		gc = gd
		goto e6
	}
	goto eC
e7:
	cW = 0
	goto ab
eD:
	gg = 1
	goto eE
eF:
	gj = (cX + -1) << 2
	if gj != 0 {
		goto e8
	}
e9:
	ma = *(*int32)(unsafe.Add(a, uint32(l)))
	gk = ma - 1
	goto eG
e8:
	base.MemoryCopy(m, gi, gh+4, gj)
	goto e9
ai:
	mv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = mv | 4
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	my = Fn6498(m, mw, mx, L, e)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	mA = Fn7887(m, l0, l, p, f)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	J = 0
	if base.B2i32(l == J)|0 != 0 {
		c1 = J
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c0 <= J {
		c1 = J
		goto ak
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = gp + 0
	mC = *(*int32)(unsafe.Add(a, uint32(gq)))
	if c0-1 != J {
		goto fa
	}
	gs = J
fb:
	*(*int32)(unsafe.Add(a, uint32(l))) = gs
	c1 = mC
ak:
	m.StepsLeft = b - 1
	Fn6513(m, c1)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	S = 0
	if base.B2i32(l == S)|0 != 0 {
		c3 = S
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c2 <= S {
		c3 = S
		goto al
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gu = gt + 0
	mF = *(*int32)(unsafe.Add(a, uint32(gu)))
	if c2-1 != S {
		goto fc
	}
	gw = S
fd:
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	c3 = mF
al:
	m.StepsLeft = b - 1
	Fn6513(m, c3)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	T = 0
	if base.B2i32(p == T)|0 != 0 {
		c5 = T
		goto am
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c4 <= T {
		c5 = T
		goto am
	}
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gy = gx + 0
	mI = *(*int32)(unsafe.Add(a, uint32(gy)))
	if c4-1 != T {
		goto fe
	}
	gA = T
ff:
	*(*int32)(unsafe.Add(a, uint32(p))) = gA
	c5 = mI
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c5
	U = 0
	if base.B2i32(p == U)|0 != 0 {
		c7 = U
		goto an
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6 <= U {
		c7 = U
		goto an
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = gB + 0
	mK = *(*int32)(unsafe.Add(a, uint32(gC)))
	if c6-1 != U {
		goto fg
	}
	gE = U
fh:
	*(*int32)(unsafe.Add(a, uint32(p))) = gE
	c7 = mK
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c7
	V = 0
	if base.B2i32(f == V)|0 != 0 {
		c9 = V
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 <= V {
		c9 = V
		goto ao
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gG = gF + 0
	mM = *(*int32)(unsafe.Add(a, uint32(gG)))
	if c8-1 != V {
		goto fi
	}
	gI = V
fj:
	*(*int32)(unsafe.Add(a, uint32(f))) = gI
	c9 = mM
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c9
	if l2 == 2 {
		goto fk
	}
	gJ = 3
	if l2 <= gJ {
		goto fl
	}
	gK = l2
fm:
	ak = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 0
	if base.B2i32(s == da)|base.B2i32(ak < da) != 0 {
		al = da
		goto ap
	}
	mO = *(*int32)(unsafe.Add(a, uint32(s)))
	if mO <= ak {
		al = 0
		goto ap
	}
	mP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+ak<<2)))
	al = mQ
ap:
	W = 0
	if base.B2i32(l == W)|0 != 0 {
		aX = W
		goto aq
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if db <= W {
		aX = W
		goto aq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gM = gL + 0
	mR = *(*int32)(unsafe.Add(a, uint32(gM)))
	if db-1 != W {
		goto fo
	}
	gO = W
fp:
	*(*int32)(unsafe.Add(a, uint32(l))) = gO
	aX = mR
aq:
	mT = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	mU = Fn6518(m, mT, aX)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6513(m, aX)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	X = 0
	if base.B2i32(p == X)|0 != 0 {
		aY = X
		goto ar
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if dc <= X {
		aY = X
		goto ar
	}
	gP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gQ = gP + 0
	mX = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if dc-1 != X {
		goto fq
	}
	gS = X
fr:
	*(*int32)(unsafe.Add(a, uint32(p))) = gS
	aY = mX
ar:
	mZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	m0 = Fn6518(m, mZ, aY)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6513(m, aY)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	gT = 1
	if m0 == 0 {
		g = n
		d = e
		h = l
		i = f
		j = gT
		goto b
	}
	Y = 0
	if base.B2i32(f == Y)|0 != 0 {
		aZ = Y
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if dd <= Y {
		aZ = Y
		goto as
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = gU + 0
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if dd-1 != Y {
		goto fs
	}
	gX = Y
ft:
	*(*int32)(unsafe.Add(a, uint32(f))) = gX
	aZ = m3
as:
	m5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	m6 = Fn6518(m, m5, aZ)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6513(m, aZ)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m6 == 0 {
		g = n
		d = e
		h = l
		i = f
		j = gT
		goto b
	}
	gY = ak + 1
	if gK-2 != gY {
		ak = gY
		goto fn
	}
	g = 1
	d = e
	h = l
	i = f
	j = 0
	goto b
e0:
	gm = gl
	goto e1
e3:
	gn = ai + 1
	if gm-2 == gn {
		goto ai
	}
	ai = gn
	goto e2
fa:
	gr = (c0 + -1) << 2
	if gr != 0 {
		goto fu
	}
fv:
	mD = *(*int32)(unsafe.Add(a, uint32(l)))
	gs = mD - 1
	goto fb
fu:
	base.MemoryCopy(m, gq, gp+4, gr)
	goto fv
fc:
	gv = (c2 + -1) << 2
	if gv != 0 {
		goto fw
	}
fx:
	mG = *(*int32)(unsafe.Add(a, uint32(l)))
	gw = mG - 1
	goto fd
fw:
	base.MemoryCopy(m, gu, gt+4, gv)
	goto fx
fe:
	gz = (c4 + -1) << 2
	if gz != 0 {
		goto fy
	}
fz:
	mJ = *(*int32)(unsafe.Add(a, uint32(p)))
	gA = mJ - 1
	goto ff
fy:
	base.MemoryCopy(m, gy, gx+4, gz)
	goto fz
fg:
	gD = (c6 + -1) << 2
	if gD != 0 {
		goto fA
	}
fB:
	mL = *(*int32)(unsafe.Add(a, uint32(p)))
	gE = mL - 1
	goto fh
fA:
	base.MemoryCopy(m, gC, gB+4, gD)
	goto fB
fi:
	gH = (c8 + -1) << 2
	if gH != 0 {
		goto fC
	}
fD:
	mN = *(*int32)(unsafe.Add(a, uint32(f)))
	gI = mN - 1
	goto fj
fC:
	base.MemoryCopy(m, gG, gF+4, gH)
	goto fD
fk:
	g = 1
	d = e
	h = l
	i = f
	j = J
	goto b
fl:
	gK = gJ
	goto fm
fo:
	gN = (db + -1) << 2
	if gN != 0 {
		goto fE
	}
fF:
	mS = *(*int32)(unsafe.Add(a, uint32(l)))
	gO = mS - 1
	goto fp
fE:
	base.MemoryCopy(m, gM, gL+4, gN)
	goto fF
fq:
	gR = (dc + -1) << 2
	if gR != 0 {
		goto fG
	}
fH:
	mY = *(*int32)(unsafe.Add(a, uint32(p)))
	gS = mY - 1
	goto fr
fG:
	base.MemoryCopy(m, gQ, gP+4, gR)
	goto fH
fs:
	gW = (dd + -1) << 2
	if gW != 0 {
		goto fI
	}
fJ:
	m4 = *(*int32)(unsafe.Add(a, uint32(f)))
	gX = m4 - 1
	goto ft
fI:
	base.MemoryCopy(m, gV, gU+4, gW)
	goto fJ
aJ:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	g0 = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, g0, 8606681)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	g1 = 0
	m.StepsLeft = b - 1
	Fn11757(m, 4, 524291, g1, g1)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	g2 = g0
	goto aK
aL:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g3 != 0 {
		goto fK
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g4 = ng - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g4
	de = *(*int32)(unsafe.Add(a, uint32(d)+32))
	nh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(nh+g4<<2)))
	if uint32(de) <= uint32(a0) {
		goto at
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = de - a0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = df - a1
	dg = 1
	g5 = (df - dg) & 15
	if a1&dg == 0 {
		di = a1
		dj = g5
		goto au
	}
	dh = 1
	g6 = a1 - dh
	if df&15 != dh {
		di = g6
		dj = g5 - dh
		goto au
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nj
	di = g6
	dj = 15
au:
	if de == a0+dg {
		goto at
	}
	g7 = di
	dk = dj
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto fM
	}
	dl = dk - 1
fN:
	if dl != 0 {
		goto fO
	}
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nn
	g8 = 15
fP:
	g9 = g7 - 2
	if g9 != 0 {
		g7 = g9
		dk = g8
		goto fL
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a0
	goto r
fK:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g3 - 1
	goto r
fM:
	nk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nl
	dl = 15
	goto fN
fO:
	g8 = dl - 1
	goto fP
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dV, c, bD, dW, i, dX, bE, dY, dZ, d0, bF, d1, bG, d2, d3, d4 int32
	var d5, q, v, d6, d7, d8, d9, ea, eb, ec, ed, bH, ee, ef, ah, L int32
	var eg, eh, w, ai, aj, ak, ei, bI, ej, al, N, bJ, bK, bL, am, bM int32
	var bN, an, ao, bO, bP, ap, aq, bQ, ar, as, bR, at, au, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, ek, av, b0, b1, aw, b2, ax, ay, b3, az, aA int32
	var b4, aB, aC, b5, b6, aD, b7, aE, aF, el, em, b8, b9, en, ca, eo int32
	var ep, aG, D, eq, er, es, et, eu, cb, ev, ew, ex, aH, O, ey, ez int32
	var aI, E, eA, aJ, cc, cd, eB, ce, eC, aK, eD, eE, eF, F, eG, aL int32
	var G, eH, eI, eJ, eK, aM, H, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var cf, aN, eU, eV, eW, eX, eY, x, eZ, aO, aP, r, cg, e0, ch, ci int32
	var cj, I, ck, cl, cm, P, aQ, aR, aS, e1, cn, co, cp, e2, e3, e4 int32
	var cq, e5, J, aT, e6, e7, e8, e9, fa, cr, cs, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ct, ft, fu int32
	var fv, fw, fx, cu, cv, cw, fy, fz, cx, fA, cy, fB, fC, fD, cz, fE int32
	var fF, fG, cA, cB, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, cC, fZ, f0, f1, f2, f3, y, f4, Q, f5 int32
	var K, g, f6, cD, z, f7, h, cE, f8, f9, cF, ga, cG, aU, A, cH int32
	var cI, cJ, aV, cK, gb, cL, cM, j, gc, gd, ge, gf, gg, cN, aW, cO int32
	var gh, gi, gj, cP, gk, gl, gm, aX, cQ, gn, cR, gp, gq, gr, s, aY int32
	var aZ, a0, gs, cS, gt, a1, R, cT, cU, cV, a2, cW, cX, a3, a4, cY int32
	var cZ, a5, a6, c0, a7, a8, c1, a9, ba, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, gu, bb, da, db, bc, dc, bd, be, dd, bf, bg, de, bh, bi, df int32
	var dg, B, dh, gv, bj, bk, gw, gx, di, gy, gz, gA, dj, gB, dk, gC int32
	var e, dl, dm, f, gD, gE, dn, do, gF, gG, gH, dp, S, dq, gI, gJ int32
	var dr, ds, dt, du, dv, t, dw, gK, T, gL, dx, gM, gN, dy, gO, gP int32
	var dz, gQ, gR, dA, dB, dC, dD, dE, bl, bm, U, V, bn, dF, bo, bp int32
	var W, X, bq, dG, Y, br, Z, aa, bs, dH, bt, dI, l, o, n, C int32
	var gS, bu, ab, ac, bv, dJ, bw, dK, dL, bx, ad, by, ae, dM, dN, dO int32
	var bz, bA, af, dP, bB, dQ, dR, bC, p, u, dS, gT, gU, gV, gW, gX int32
	var k, gY, gZ, g0, g1, dT, g2, g3, g4, ag, g5, g6, g7, g8, g9, dU int32
	var ha, hb, d int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	_ = gF
	dV = m.G0
	c = dV - 128
	m.G0 = c
	m.StepsLeft = b - 1
	bD = Fn8175(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bD <= 0 {
		d = bD
		goto b
	}
	i = 1
	switch l0 {
	case 0, 8:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	case 4:
		goto y
	case 5:
		d = i
		goto b
	case 7:
		aT = i
		goto l
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, bE, 8497595)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	m.StepsLeft = b - 1
	Fn11757(m, 6, 786689, 8820734, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = bE
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
i:
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Q = Fn8436(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	f6 = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	cD = c + 108
	z = 0
	f7 = m.G0
	h = f7 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	if base.B2i32(K == z)|base.B2i32(Q == z) != 0 {
		ag = z
		goto j
	}
	cE = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if f8 != 104 {
		aU = z
		A = cE
		goto m
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if f9 != 101 {
		aU = z
		A = cE
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ga = base.B2i32(cF != 120)
	if cF != 120 {
		goto z
	}
	cG = 3
A:
	aU = cG
	A = ga
m:
	cH = aU + y
	cI = 0
	if base.B2i32(Q == cI)|base.B2i32(cH == cI) != 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cJ == 0 {
		goto n
	}
	aV = Q
	cK = cJ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gb = Fn24549(m, cH, cK)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		goto C
	}
	cL = aV + 20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM != 0 {
		aV = cL
		cK = cM
		goto B
	}
n:
	j = 0
D:
	if cD != 0 {
		goto E
	}
F:
	if j == 0 {
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch gc - 1 {
	case 0, 1:
		goto G
	default:
		e = 0
	case 3:
		goto H
	case 4:
		goto I
	}
f:
	dl = 1
	if uint32(e) <= uint32(dl) {
		goto J
	}
	dm = e
K:
	m.StepsLeft = b - 1
	f = Fn11760(m, dm, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if e == 0 {
		goto L
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch gE - 1 {
	case 0, 1:
		goto M
	default:
		k = e
	case 3:
		goto N
	case 4:
		goto O
	}
d:
	hq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(K))) = hq
	gY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6515(m, gY)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ag = 1
j:
	m.G0 = h + 16
	if ag == 0 {
		goto P
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = hb
	d = 1
	goto b
Q:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f3 == 7 {
		goto R
	}
S:
	d = aT
	goto b
T:
	switch l0 {
	case 0, 8:
		goto U
	default:
		d = J
		goto b
	}
l:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch e6 - 1 {
	case 0:
		goto Q
	case 1:
		goto V
	default:
		d = aT
		goto b
	}
v:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 != 7 {
		goto T
	}
	aT = J
	goto l
y:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aN
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eU != 2 {
		goto W
	}
	if l1 == 0 {
		y = cf
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = x
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eZ == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 7890280
	aO = l2 + 40
	aP = 50
	r = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = aO + r
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if e0 == 0 {
		goto Z
	}
	ch = r + 1
	if aP != ch {
		r = ch
		goto Y
	}
	cn = 0
	co = x
	cp = aP
aa:
	m.StepsLeft = b - 1
	e2 = Fn24556(m, co)
	a = m.M
	b = m.StepsLeft
	if 3 < uint32(e2+(cn+cp)) {
		y = aO
		goto i
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8497595)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 786691, cq, cq)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	d = -1
	goto b
x:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eP != 1 {
		d = i
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if eQ&-4 != 4 {
		d = i
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = eS
	d = i
	goto b
w:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bF == 0 {
		goto ab
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d5 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v&49648 != 0 {
		goto ac
	}
ad:
	if v&2048 != 0 {
		goto ae
	}
af:
	if v&1536 != 0 {
		goto ag
	}
ah:
	if v&12288 != 0 {
		goto ai
	}
aj:
	if v&6 != 0 {
		goto ak
	}
al:
	if v&8 == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eb != 0 {
		goto k
	}
g:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8497595)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, bH, bH)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = -2
	goto b
ab:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, bG, 8497595)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d3
	m.StepsLeft = b - 1
	Fn11757(m, 6, 524556, 8820734, c+16)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d = bG
	goto b
k:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch ef - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
		d = i
		goto b
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	}
ac:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d6 == 0 {
		goto g
	}
	goto ad
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d7 == 0 {
		goto g
	}
	goto af
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d8 == 0 {
		goto g
	}
	goto ah
ai:
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d9 == 0 {
		goto g
	}
	goto aj
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ea == 0 {
		goto g
	}
	goto al
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	H = c + 108
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = eN
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	eO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = eO
	ho = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aM))) = hp
	d = i
	goto b
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	G = c + 108
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(G))) = eH
	eK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = eK
	hm = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aL))) = hn
	d = i
	goto b
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	F = c + 108
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	eG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = eG
	hk = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aK))) = hl
	d = i
	goto b
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	E = c + 108
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cd = 0
	if base.B2i32(aJ == cd)|cc == cd {
		goto as
	}
	ce = cc
at:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	eC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = eC
	hi = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aI))) = hj
	d = i
	goto b
an:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	O = c + 108
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(O))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = ez
	hg = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aH))) = hh
	d = i
	goto b
am:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = c + 108
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = eh
	hc = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(ah))) = hd
	d = i
	goto b
au:
	if bF == 2 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, cb, 8497595)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ew
	m.StepsLeft = b - 1
	Fn11757(m, 6, 524556, 8622113, c+32)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = cb
	goto b
av:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = aj - 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if ei&4 != 0 {
		goto aw
	}
	if aj == 0 {
		goto ax
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(ek+ak<<2)))
	b0 = 0
	b1 = 16
	aw = int32(uint32(av) >> (uint(b1) % 32))
	if aw != 0 {
		goto ay
	}
	b2 = b0
az:
	if aw != 0 {
		goto aA
	}
	ax = av
aB:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto aC
	}
	b3 = 0
aD:
	if ay != 0 {
		goto aE
	}
	az = ax
aF:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto aG
	}
	b4 = 0
aH:
	if aA != 0 {
		goto aI
	}
	aB = az
aJ:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto aK
	}
	b5 = 0
aL:
	if aC != 0 {
		goto aM
	}
	b6 = aB
aN:
	aD = ak<<5 | base.B2i32(av != b0) | b2 | b3 | b4 | b5 + base.B2i32(1 < uint32(b6))
o:
	b7 = base.I32_div_s(aD+7, int32(8))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = b7
	aE = 0
	m.StepsLeft = b - 1
	aF = Fn11759(m, b7, 9076941, aE)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = aF
	if aF == 0 {
		d = aE
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	if b8 < 0 {
		goto aO
	}
	b9 = 1
	m.StepsLeft = b - 1
	en = Fn6526(m, em, aF, b8, b9, b9)
	a = m.M
	b = m.StepsLeft
	ca = en
aP:
	if ca < 0 {
		goto aQ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	D = c + 108
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	es = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(D))) = eq
	et = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = et
	he = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hf
	d = 1
	goto b
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < bI {
		goto aR
	}
	bY = ai
aS:
	if aj != 0 {
		goto aT
	}
	bZ = 0
aU:
	aD = bZ
	goto o
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	al = ej
	N = ak
	bJ = ai
	bK = bI
	bL = ai
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto aW
	}
	am = -1
aX:
	bM = 0
	bN = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(bN) % 32))
	if ao != 0 {
		goto aY
	}
	bO = bM
aZ:
	bP = 0
	if ao != 0 {
		goto a0
	}
	ap = an
a1:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto a2
	}
	bQ = bP
a3:
	if aq != 0 {
		goto a4
	}
	ar = ap
a5:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto a6
	}
	bR = 0
a7:
	if as != 0 {
		goto a8
	}
	at = ar
a9:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto ba
	}
	bS = 0
bb:
	if au != 0 {
		goto bc
	}
	bT = at
bd:
	if N != 0 {
		goto be
	}
	bU = bO | base.B2i32(an != bP) | bQ | bR | bS + base.B2i32(1 < uint32(bT))
bf:
	bV = (am^-1)&32 + bJ + bU
	bW = 1
	bX = bK - bW
	if bX != 0 {
		al = al + 4
		N = N - bW
		bJ = bV
		bK = bX
		bL = am
		goto aV
	}
	bY = bV
	goto aS
aW:
	am = bL
	goto aX
aY:
	bO = bN
	goto aZ
a0:
	ap = ao
	goto a1
a2:
	bQ = 8
	goto a3
a4:
	ar = aq
	goto a5
a6:
	bR = 4
	goto a7
a8:
	at = as
	goto a9
ba:
	bS = 2
	goto bb
bc:
	bT = au
	goto bd
be:
	bU = bM
	goto bf
aT:
	bZ = bY
	goto aU
ax:
	aD = 0
	goto o
ay:
	b2 = b1
	goto az
aA:
	ax = aw
	goto aB
aC:
	b3 = 8
	goto aD
aE:
	az = ay
	goto aF
aG:
	b4 = 4
	goto aH
aI:
	aB = aA
	goto aJ
aK:
	b5 = 2
	goto aL
aM:
	b6 = aC
	goto aN
aO:
	ca = -1
	goto aP
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	m.StepsLeft = b - 1
	Fn11763(m, eo, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = 0
	d = aE
	goto b
as:
	m.StepsLeft = b - 1
	eB = Fn24556(m, aJ)
	a = m.M
	b = m.StepsLeft
	ce = eB
	goto at
W:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8497595)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eX
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, 8756851, c - -64)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	d = aN
	goto b
X:
	y = x
	goto i
Z:
	if r == 49 {
		goto bg
	}
	ci = aO + r
	cj = r ^ -1 + aP
	I = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = I + ci
	cl = x + I
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if cm == 0 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(cm)
	P = I + 1
	if cj != P {
		I = P
		goto bh
	}
	aQ = cj
	aR = x + P
	aS = P + ci
p:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e1)
	cn = aQ
	co = aR
	cp = r
	goto aa
bg:
	aQ = 0
	aR = x
	aS = cg
	goto p
bi:
	aQ = I
	aR = cl
	aS = ck
	goto p
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch e7 - 1 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	case 3:
		goto bl
	case 4:
		goto bm
	case 6:
		goto bn
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, ct, 8497595)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fu
	m.StepsLeft = b - 1
	Fn11757(m, 6, 524556, 8799874, c+80)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	d = ct
	goto b
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fq = Fn6748(m, fo, fp, l2+28, 7)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = fq
	goto b
bm:
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	fm = Fn6741(m, fk, l2+24, fl, l2+20)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d = fm
	goto b
bl:
	ff = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	fi = Fn6739(m, ff, fg, fh)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	d = fi
	goto b
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cs != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fd = Fn6726(m, cr, l2+20)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto q
	}
	d = 0
	goto b
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	e9 = Fn6721(m, e8, l2+20)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	d = e9
	goto b
q:
	d = 1
	goto b
bo:
	m.StepsLeft = b - 1
	fb = Fn6736(m, cr, cs)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		goto q
	}
	d = 0
	goto b
U:
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fx != 1 {
		d = J
		goto b
	}
	if l0 != 0 {
		goto bp
	}
	cu = 28
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(l2+cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cw != 0 {
		goto br
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fy == 0 {
		goto bs
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	cz = fD
bt:
	switch cz - 1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	case 3:
		goto bw
	case 4:
		goto bx
	case 6:
		goto by
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cC = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, cC, 8497595)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 524556, 8799928, c+96)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	d = cC
	goto b
bp:
	cu = 20
	goto bq
by:
	fT = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	fW = Fn6750(m, fT, fV, cv)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	d = fW
	goto b
bx:
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fR = Fn6744(m, fP, fQ, cv)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	d = fR
	goto b
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fN = Fn6742(m, fL, fM)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = fN
	goto b
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cB != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	fJ = Fn6729(m, cA, J)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	d = fJ
	goto b
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	fF = Fn6723(m, fE, J)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d = fF
	goto b
br:
	cz = cw
	goto bt
bs:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cx = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, cx, 8497595)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 786691, cy, cy)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	d = cx
	goto b
bz:
	m.StepsLeft = b - 1
	fH = Fn6737(m, cA, cB)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	d = fH
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 96
	goto S
z:
	cG = 0
	goto A
C:
	j = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(cD))) = base.B2i32(j != 0)
	goto F
c:
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6515(m, g3)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ag = 0
	goto j
bA:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422611)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dT = 0
	m.StepsLeft = b - 1
	Fn11757(m, 15, 103, dT, dT)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
bB:
	m.StepsLeft = b - 1
	gC = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	e = gC + 1
	goto f
I:
	if A != 0 {
		e = f6
		goto f
	}
	m.StepsLeft = b - 1
	dk = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	if dk&1 != 0 {
		goto bA
	}
	e = int32(uint32(dk) >> 1)
	goto f
H:
	if A != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422611)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn11757(m, 15, 524550, dj, dj)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto c
G:
	if A == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	gf = Fn6571(m, h+8, g)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cN = gf
bD:
	if cN == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aW == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cO == 2 {
		goto bE
	}
	aX = aW
	cQ = cO
bF:
	if cQ != 1 {
		s = aX
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(gn != 0) == 0 {
		s = cR
		goto r
	}
	m.StepsLeft = b - 1
	gp = Fn6494(m, cR, 1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = gr
r:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = aZ - 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if gs&4 != 0 {
		goto bG
	}
	if aZ == 0 {
		goto bH
	}
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = *(*int32)(unsafe.Add(a, uint32(gu+a0<<2)))
	da = 0
	db = 16
	bc = int32(uint32(bb) >> (uint(db) % 32))
	if bc != 0 {
		goto bI
	}
	dc = da
bJ:
	if bc != 0 {
		goto bK
	}
	bd = bb
bL:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto bM
	}
	dd = 0
bN:
	if be != 0 {
		goto bO
	}
	bf = bd
bP:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto bQ
	}
	de = 0
bR:
	if bg != 0 {
		goto bS
	}
	bh = bf
bT:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto bU
	}
	df = 0
bV:
	if bi != 0 {
		goto bW
	}
	dg = bh
bX:
	B = a0<<5 | base.B2i32(bb != da) | dc | dd | de | df + base.B2i32(1 < uint32(dg))
s:
	if B&7 != 0 {
		goto bY
	}
	dh = B + 8
bZ:
	gv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gv == 1 {
		goto b0
	}
	bj = B
b1:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bk == 0 {
		goto b2
	}
	if uint32(bj) <= uint32(bk<<3) {
		e = bk
		goto f
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422611)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn11757(m, 15, 116, di, di)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto c
bC:
	m.StepsLeft = b - 1
	gd = Fn6569(m, h+8, g)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cN = gd
	goto bD
bE:
	gh = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if gh == 0 {
		gl = *(*int32)(unsafe.Add(a, uint32(h)+8))
		gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
		aX = gl
		cQ = gm
		goto bF
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422611)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = b - 1
	Fn11757(m, 15, 122, cP, cP)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto c
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < cS {
		goto b3
	}
	c8 = aY
b4:
	if aZ != 0 {
		goto b5
	}
	c9 = 0
b6:
	B = c9
	goto s
b3:
	gt = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = gt
	R = a0
	cT = aY
	cU = cS
	cV = aY
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto b8
	}
	a2 = -1
b9:
	cW = 0
	cX = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = int32(uint32(a3) >> (uint(cX) % 32))
	if a4 != 0 {
		goto ca
	}
	cY = cW
cb:
	cZ = 0
	if a4 != 0 {
		goto cc
	}
	a5 = a3
cd:
	a6 = int32(uint32(a5) >> 8)
	if a6 != 0 {
		goto ce
	}
	c0 = cZ
cf:
	if a6 != 0 {
		goto cg
	}
	a7 = a5
ch:
	a8 = int32(uint32(a7) >> 4)
	if a8 != 0 {
		goto ci
	}
	c1 = 0
cj:
	if a8 != 0 {
		goto ck
	}
	a9 = a7
cl:
	ba = int32(uint32(a9) >> 2)
	if ba != 0 {
		goto cm
	}
	c2 = 0
cn:
	if ba != 0 {
		goto co
	}
	c3 = a9
cp:
	if R != 0 {
		goto cq
	}
	c4 = cY | base.B2i32(a3 != cZ) | c0 | c1 | c2 + base.B2i32(1 < uint32(c3))
cr:
	c5 = (a2^-1)&32 + cT + c4
	c6 = 1
	c7 = cU - c6
	if c7 != 0 {
		a1 = a1 + 4
		R = R - c6
		cT = c5
		cU = c7
		cV = a2
		goto b7
	}
	c8 = c5
	goto b4
b8:
	a2 = cV
	goto b9
ca:
	cY = cX
	goto cb
cc:
	a5 = a4
	goto cd
ce:
	c0 = 8
	goto cf
cg:
	a7 = a6
	goto ch
ci:
	c1 = 4
	goto cj
ck:
	a9 = a8
	goto cl
cm:
	c2 = 2
	goto cn
co:
	c3 = ba
	goto cp
cq:
	c4 = cW
	goto cr
b5:
	c9 = c8
	goto b6
bH:
	B = 0
	goto s
bI:
	dc = db
	goto bJ
bK:
	bd = bc
	goto bL
bM:
	dd = 8
	goto bN
bO:
	bf = be
	goto bP
bQ:
	de = 4
	goto bR
bS:
	bh = bg
	goto bT
bU:
	df = 2
	goto bV
bW:
	dg = bi
	goto bX
bY:
	dh = B
	goto bZ
b0:
	bj = dh
	goto b1
b2:
	e = int32(uint32(bj+7) >> 3)
	goto f
J:
	dm = dl
	goto K
L:
	k = 0
	goto d
O:
	if A == 0 {
		goto cs
	}
	if e == 0 {
		k = e
		goto d
	}
	base.MemoryCopy(m, f, g, e)
	k = e
	goto d
N:
	if (f^g)&3 != 0 {
		goto ct
	}
	dC = 0
	dD = base.B2i32(e != dC)
	if g&3 == dC {
		goto cu
	}
	if e == 0 {
		goto cv
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dE)
	if dE == 0 {
		goto cw
	}
	bl = 1
	bm = f + bl
	U = e - bl
	V = 0
	bn = g + bl
	if base.B2i32(bn&3 == V)|base.B2i32(U == V) == V {
		goto cx
	}
	l = U
	o = bn
	n = bm
	C = base.B2i32(U != V)
h:
	if C == 0 {
		bC = n
		goto t
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gS == 0 {
		goto cy
	}
	if uint32(l) < 4 {
		ad = l
		by = o
		ae = n
		goto u
	}
	bu = l
	ab = o
	ac = n
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = -2139062144
	if (16843008-bv|bv)&dJ != dJ {
		dM = bu
		dN = ab
		dO = ac
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv
	bw = 4
	dK = ac + bw
	dL = ab + bw
	bx = bu - bw
	if 3 < uint32(bx) {
		bu = bx
		ab = dL
		ac = dK
		goto cz
	}
	ad = bx
	by = dL
	ae = dK
u:
	if ad == 0 {
		bC = ae
		goto t
	}
	dM = ad
	dN = by
	dO = ae
cA:
	bz = dM
	bA = dN
	af = dO
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dP)
	if dP == 0 {
		goto cC
	}
	bB = 1
	dQ = af + bB
	dR = bz - bB
	if dR != 0 {
		bz = dR
		bA = bA + bB
		af = dQ
		goto cB
	}
	bC = dQ
t:
	p = 0
	u = bC
e:
	if p != 0 {
		goto cD
	}
cE:
	k = e - 1
	goto d
M:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e < 0 {
		goto cF
	}
	do = 1
	m.StepsLeft = b - 1
	gF = Fn6526(m, dn, f, e, do, do)
	a = m.M
	b = m.StepsLeft
cF:
	gG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gG != 1 {
		k = e
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if base.B2i32(gH != 0) == 0 {
		k = e
		goto d
	}
	dp = e & 3
	if dp != 0 {
		goto cG
	}
	du = f
	dv = e
cH:
	if uint32(e) < 4 {
		k = e
		goto d
	}
	t = du
	dw = dv
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = -1
	gL = gK ^ T
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(gL)
	dx = t + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	gN = gM ^ T
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(gN)
	dy = t + 2
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	gP = gO ^ T
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(gP)
	dz = t + 3
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	gR = gQ ^ T
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(gR)
	dA = 4
	dB = dw - dA
	if dB != 0 {
		t = t + dA
		dw = dB
		goto cI
	}
	k = e
	goto d
cG:
	S = f
	dq = dp
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	gJ = gI ^ -1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(gJ)
	dr = 1
	ds = S + dr
	dt = dq - dr
	if dt != 0 {
		S = ds
		dq = dt
		goto cJ
	}
	du = ds
	dv = e & -4
	goto cH
ct:
	ad = e
	by = g
	ae = f
	goto u
cu:
	l = e
	o = g
	n = f
	C = dD
	goto h
cv:
	l = e
	o = g
	n = f
	C = dD
	goto h
cw:
	p = e
	u = f
	goto e
cx:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dF)
	if dF == 0 {
		p = U
		u = bm
		goto e
	}
	bo = 2
	bp = f + bo
	W = e - bo
	X = 0
	bq = g + bo
	if base.B2i32(bq&3 == X)|base.B2i32(W == X) != X {
		l = W
		o = bq
		n = bp
		C = base.B2i32(W != X)
		goto h
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dG)
	if dG == 0 {
		p = W
		u = bp
		goto e
	}
	Y = 3
	br = f + Y
	Z = e - Y
	aa = 0
	bs = g + Y
	if base.B2i32(bs&Y == aa)|base.B2i32(Z == aa) != aa {
		l = Z
		o = bs
		n = br
		C = base.B2i32(Z != aa)
		goto h
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dH)
	if dH == 0 {
		p = Z
		u = br
		goto e
	}
	bt = 4
	dI = e - bt
	l = dI
	o = g + bt
	n = f + bt
	C = base.B2i32(dI != 0)
	goto h
cy:
	p = l
	u = n
	goto e
cC:
	p = bz
	u = af
	goto e
cD:
	base.MemoryFill(m, u, int32(0), p)
	goto cE
cs:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dS
	m.StepsLeft = b - 1
	gT = Fn6318(m, f, e, h+12, g)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT != 0 {
		k = e
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6515(m, gV)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, f, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ag = dS
	goto j
P:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if g5 != 0 {
		d = aN
		goto b
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8497595)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eT
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g8
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, 8515732, c+48)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, tV, aU, tW, tX, tY, tZ, t0, lv, t1, t2, t3, t4, t5, t6, t7 int32
	var lw, t8, t9, ua, ub, uc, ud, ue, uf, lx, ug, uh, ly, bK, lz, ui int32
	var lA, lB, lC, uj, uk, lD, ul, um, aV, un, lE, uo, up, lF, uq, ur int32
	var us, ut, uu, uv, uw, ux, uy, lG, lH, uz, uA, uB, aW, uC, lI, lJ int32
	var bL, uD, n, lK, lL, uE, uF, uG, uH, uI, bM, uJ, lM, uK, uL, uM int32
	var uN, uO, uP, uQ, uR, uS, J, uT, uU, uV, uW, aJ, uX, uY, uZ, u0 int32
	var u1, u2, u3, u4, lN, u5, u6, u7, u8, u9, va, lO, vb, vc, vd, ve int32
	var vf, vg, vh, vi, vj, vk, lP, vl, vm, vn, vo, vp, vq, lQ, vr, vs int32
	var vt, vu, vv, vw, vx, vy, vz, vA, lR, vB, vC, vD, vE, vF, vG, vH int32
	var vI, lS, aX, bN, vJ, vK, vL, vM, aY, aZ, lT, lU, a0, lV, lW, lX int32
	var lY, vN, vO, vP, vQ, a1, a2, a3, lZ, l4, vR, vS, vT, a4, vU, I int32
	var l5, vV, vW, vX, bO, l6, l7, bP, bQ, l8, l9, bR, ma, mb, mc, md int32
	var me, bS, mf, aO, vY, Z, a5, bT, mg, a6, mh, a7, mi, mj, mk, ml int32
	var mm, mn, mo, bU, mp, K, mq, mr, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, bV, L, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, a8, a9, bW, mX, ba, mY, mZ int32
	var m0, m1, m2, m3, m4, vZ, aa, m5, bb, bX, m6, bc, m7, bd, m8, m9 int32
	var na, nb, nc, nd, ne, bY, nf, N, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, bZ, O, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, be, bf, b0, nN, bg int32
	var nO, nP, nQ, nR, nS, nT, nU, aM, bh, bi, nV, v0, nW, nX, ab, bj int32
	var nY, b1, nZ, n0, aP, v1, bk, v2, n1, b2, n2, aQ, v3, ac, bl, b3 int32
	var n3, bm, n4, bn, n5, n6, n7, n8, n9, oa, ob, b4, oc, P, od, oe int32
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, b5, Q int32
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int32
	var oJ, bo, bp, b6, oK, bq, oL, oM, oN, oO, oP, oQ, oR, v4, ad, oS int32
	var br, b7, oT, bs, oU, bt, oV, oW, oX, oY, oZ, o0, o1, b8, o2, R int32
	var o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var b9, S, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, bu, bv, ca, pA, bw, pB, pC, pD, pE, pF, pG, pH, v5 int32
	var pI, v6, v7, pJ, pK, pL, aN, cb, cc, cd, v8, v9, X, pM, bx, ce int32
	var pN, by, pO, bz, pP, pQ, pR, pS, pT, pU, pV, bA, bB, pW, pX, bC int32
	var pY, pZ, p0, p1, p2, p3, p4, cf, p5, T, p6, p7, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, cg, U, qm, qn, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, bD, bE, ch int32
	var qD, bF, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, wa, aR, ci, qO int32
	var cj, wb, qP, qQ, wc, wd, we, wf, ae, ck, qR, qS, qT, qU, cl, qV int32
	var bG, qW, aS, bH, qX, qY, qZ, q0, q1, q2, q3, q4, cm, q5, wg, wh int32
	var wi, wj, wk, wl, q6, q7, wm, wn, wo, V int32
	var wp, wq, wr, ws, wt, wu, wv, ww, aK, q8, Y, cn, q9, ra, rb, aL int64
	var wx, wy, co, rc, wz, wA, wB, wC, wD, wE, wF, wG, cp, rd, c, o int64
	var p, cq, wH, af, cr, re, cs, ag, ct, cu, ah, cv, cw, rf, cx, wI int64
	var cy, rg, cz, cA, cB, cC, cD, cE, cF, rh, cG, wJ, cH, ri, cI, cJ int64
	var cK, cL, cM, cN, rj, cO, wK, cP, rk, cQ, cR, cS, cT, cU, cV, cW int64
	var rl, cX, rm, cY, cZ, c0, c1, c2, c3, c4, rn, c5, ro, c6, c7, c8 int64
	var c9, da, db, rp, dc, rq, dd, de, df, dg, dh, rr, di, rs, dj, rt int64
	var d, q, r, dk, wL, ai, dl, ru, dm, aj, dn, do, ak, dp, dq, rv int64
	var dr, wM, ds, rw, dt, du, dv, dw, dx, dy, dz, rx, dA, wN, dB, ry int64
	var dC, dD, dE, dF, dG, dH, rz, dI, wO, dJ, rA, dK, dL, dM, dN, dO int64
	var dP, dQ, rB, dR, rC, dS, dT, dU, dV, dW, dX, dY, rD, dZ, rE, d0 int64
	var d1, d2, d3, d4, d5, rF, d6, rG, d7, d8, d9, ea, eb, rH, ec, rI int64
	var wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4 int64
	var ed, rJ, e, s, t, ee, w5, al, ef, rK, eg, am, eh, ei, an, ej int64
	var ek, rL, el, w6, em, rM, en, eo, ep, eq, er, es, et, rN, eu, w7 int64
	var ev, rO, ew, ex, ey, ez, eA, eB, rP, eC, w8, eD, rQ, eE, eF, eG int64
	var eH, eI, eJ, eK, rR, eL, rS, eM, eN, eO, eP, eQ, eR, eS, rT, eT int64
	var rU, eU, eV, eW, eX, eY, eZ, rV, e0, rW, e1, e2, e3, e4, e5, rX int64
	var e6, rY, e7, rZ, f, u, v, e8, w9, ao, e9, r0, fa, ap, fb, fc int64
	var aq, fd, fe, r1, ff, xa, fg, r2, fh, fi, fj, fk, fl, fm, fn, r3 int64
	var fo, xb, fp, r4, fq, fr, fs, ft, fu, fv, r5, fw, xc, fx, r6, fy int64
	var fz, fA, fB, fC, fD, fE, r7, fF, r8, fG, fH, fI, fJ, fK, fL, fM int64
	var r9, fN, sa, fO, fP, fQ, fR, fS, fT, sb, fU, sc, fV, fW, fX, fY int64
	var fZ, sd, f0, se, xd, xe, xf, xg, xh, xi, xj, xk, f1, bI, sf, xl int64
	var xm, xn, xo, xp, xq, xr, xs, f2, sg, g, w, x, f3, xt, ar, f4 int64
	var sh, f5, as, f6, f7, at, f8, f9, si, ga, xu, gb, sj, gc, gd, ge int64
	var gf, gg, gh, gi, sk, gj, xv, gk, sl, gl, gm, gn, gp, gq, gr, sm int64
	var gs, xw, gt, sn, gu, gv, gw, gx, gy, gz, gA, so, gB, sp, gC, gD int64
	var gE, gF, gG, gH, gI, sq, gJ, sr, gK, gL, gM, gN, gO, gP, ss, gQ int64
	var st, gR, gS, gT, gU, gV, su, gW, sv, gX, sw, h, y, z, gY, xx int64
	var au, gZ, sx, g0, av, g1, g2, aw, g3, g4, sy, g5, xy, g6, sz, g7 int64
	var g8, g9, ha, hb, hc, hd, sA, he, xz, hf, sB, hg, hh, hi, hj, hk int64
	var hl, sC, hm, xA, hn, sD, ho, hp, hq, hr, hs, ht, hu, sE, hv, sF int64
	var hw, hx, hy, hz, hA, hB, hC, sG, hD, sH, hE, hF, hG, hH, hI, hJ int64
	var sI, hK, sJ, hL, hM, hN, hO, hP, sK, hQ, sL, xB, xC, xD, xE, xF int64
	var xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, hR, sM, i, A, B int64
	var hS, xR, ax, hT, sN, hU, ay, hV, hW, az, hX, hY, sO, hZ, xS, h0 int64
	var sP, h1, h2, h3, h4, h5, h6, h7, sQ, h8, xT, h9, sR, ia, ib, ic int64
	var id, ie, ig, sS, ih, xU, ii, sT, ij, ik, il, im, in, io, ip, sU int64
	var iq, sV, ir, is, it, iu, iv, iw, ix, sW, iy, sX, iz, iA, iB, iC int64
	var iD, iE, sY, iF, sZ, iG, iH, iI, iJ, iK, s0, iL, s1, iM, s2, j int64
	var C, D, iN, xV, aA, iO, s3, iP, aB, iQ, iR, aC, iS, iT, s4, iU int64
	var xW, iV, s5, iW, iX, iY, iZ, i0, i1, i2, s6, i3, xX, i4, s7, i5 int64
	var i6, i7, i8, i9, ja, s8, jb, xY, jc, s9, jd, je, jf, jg, jh, ji int64
	var jj, ta, jk, tb, jl, jm, jn, jo, jp, jq, jr, tc, js, td, jt, ju int64
	var jv, jw, jx, jy, te, jz, tf, jA, jB, jC, jD, jE, tg, jF, th, xZ int64
	var x0, x1, x2, x3, x4, x5, x6, ti, tj, tk, bJ, aT, tl, tm, x7, x8 int64
	var x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, jG int64
	var tn, k, E, F, jH, yo, aD, jI, to, jJ, aE, jK, jL, aF, jM, jN int64
	var tp, jO, yp, jP, tq, jQ, jR, jS, jT, jU, jV, jW, tr, jX, yq, jY int64
	var ts, jZ, j0, j1, j2, j3, j4, tt, j5, yr, j6, tu, j7, j8, j9, ka int64
	var kb, kc, kd, tv, ke, tw, kf, kg, kh, ki, kj, kk, kl, tx, km, ty int64
	var kn, ko, kp, kq, kr, ks, tz, kt, tA, ku, kv, kw, kx, ky, tB, kz int64
	var tC, kA, tD, l, G, H, kB, ys, aG, kC, tE, kD, aH, kE, kF, aI int64
	var kG, kH, tF, kI, yt, kJ, tG, kK, kL, kM, kN, kO, kP, kQ, tH, kR int64
	var yu, kS, tI, kT, kU, kV, kW, kX, kY, tJ, kZ, yv, k0, tK, k1, k2 int64
	var k3, k4, k5, k6, k7, tL, k8, tM, k9, la, lb, lc, ld, le, lf, tN int64
	var lg, tO, lh, li, lj, lk, ll, lm, tP, ln, tQ, lo, lp, lq, lr, ls int64
	var tR, lt, tS, yw, yx, yy, yz, yA, yB, yC, yD, tT, lu, tU, yE, yF int64
	var yG, yH, yI, yJ, yK, yL, yM int64
	_ = vE
	W = 0
	tV = m.G0
	aU = tV - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	tW = Fn9815(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if tW == 0 {
		V = W
		goto c
	}
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if tY != 0 {
		goto g
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	lv = Fn8667(m, tZ, 8806240, t0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = lv
	if lv != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 150, 8806227, 0)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	V = W
c:
	m.G0 = aU + 16
	m.StepsLeft = b
	return V
a:
	m.StepsLeft = b
	return 0
g:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t5 != 0 {
		goto h
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	lw = Fn8469(m, t6, 8957077, t7)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = lw
	if lw != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 129, 8957064, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	V = W
	goto c
h:
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uc != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	lx = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 131, lx, lx)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	V = W
	goto c
s:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uh != l2 {
		goto t
	}
u:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 3 <= uint32(uq) {
		goto v
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 <= uint32(uu) {
		goto w
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(lG) < uint32(lH<<3) {
		goto x
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aW
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = uC
	lI = 2
	lJ = lH << (uint(lI) % 32)
	bL = base.I32_div_u_s(lG, lJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bL * lJ
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bL << (uint(lI) % 32)
	uD = m.G0
	n = uD - 1104
	m.G0 = n
	if l0 == aW {
		a4 = aW
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 4194303 < uint32(lK) {
		a4 = aW
		goto e
	}
	lL = lK << 10
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uE != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	uH = Fn11760(m, lL, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	bM = uH
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bM
	if bM == 0 {
		goto A
	}
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	uO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	uP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	uR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	J = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	uV = Fn8458(m, J, uU, 0)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if uV != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uS
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	aJ = n + 80
	m.StepsLeft = b - 1
	uX = Fn8459(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	if uX != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uR
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 1
	m.StepsLeft = b - 1
	uZ = Fn8459(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	if uZ != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uQ
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 2
	m.StepsLeft = b - 1
	u1 = Fn8459(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	if u1 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uP
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 3
	m.StepsLeft = b - 1
	u3 = Fn8459(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if u3 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uO
	lN = 4
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = lN
	m.StepsLeft = b - 1
	u5 = Fn8459(m, J, aJ, lN)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	if u5 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uN
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 5
	m.StepsLeft = b - 1
	u7 = Fn8459(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if u7 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uM
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 6
	m.StepsLeft = b - 1
	u9 = Fn8459(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	if u9 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 7
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lO == 0 {
		goto i
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	vc = Fn8459(m, J, lO, vb)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	if vc != 1 {
		goto b
	}
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ve == 0 {
		goto i
	}
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6424(m, vf, vg)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vi
	m.StepsLeft = b - 1
	vj = Fn8459(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	if vj != 1 {
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lP != 0 {
		goto B
	}
C:
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vo
	m.StepsLeft = b - 1
	vp = Fn8459(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	if vp != 1 {
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lQ == 0 {
		goto j
	}
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	vs = Fn8459(m, J, lQ, vr)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	if vs != 1 {
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vu == 0 {
		goto j
	}
	vv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6424(m, vv, vw)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vy
	m.StepsLeft = b - 1
	vz = Fn8459(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	if vz != 1 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if lR != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 64
	m.StepsLeft = b - 1
	vE = Fn8461(m, J, n, n+76)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn8452(m, J)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, n - -64, 8)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if vI != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn6424(m, n+80, 1024)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, n, 72)
	a = m.M
	b = m.StepsLeft
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	a4 = 1
e:
	m.G0 = n + 1104
	if a4 == 0 {
		V = W
		goto c
	}
	vU = m.G0
	I = vU - 3072
	m.G0 = I
	l5 = 1
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if vV != l5 {
		goto H
	}
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if vW == 0 {
		cj = l5
		goto k
	}
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bO = vX
	aK = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = 0
	l6 = base.B2i32(aK != q8)
	l7 = bO
	bP = bO
	bQ = 0
	Y = q8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l7 == 0 {
		goto K
	}
	cn = 0
	q9 = 1
	ra = (Y | aK) & 4294967295
	rb = Y + q9
	l8 = base.I32_wrap_i64(Y)
	l9 = bP
	bR = 0
	aL = cn
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = 1024
	base.MemoryFill(m, I+ma, int32(0), ma)
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	mc = mb - 1
	switch mc {
	case 0:
		goto l
	case 1:
		goto M
	default:
	}
m:
	co = 0
	if ra != co {
		aM = 0
		f1 = co
		goto n
	}
	me = 2
	if 1 < uint32(mc) {
		aM = me
		f1 = co
		goto n
	}
	rc = 1
	*(*int64)(unsafe.Add(a, uint32(I)+1072)) = rc
	bS = 1024
	mf = 2048
	aO = I + mf
	vY = m.G0
	Z = vY - mf
	m.G0 = Z
	base.MemoryCopy(m, Z+bS, I+bS, bS)
	a5 = -1024
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 1024
	mg = Z + bT
	a6 = mg + a5
	mh = a6 + bT
	wz = *(*int64)(unsafe.Add(a, uint32(mh)))
	a7 = I + a5
	wA = *(*int64)(unsafe.Add(a, uint32(a7+bT)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = wz ^ wA
	mi = 1032
	mj = a6 + mi
	wB = *(*int64)(unsafe.Add(a, uint32(mj)))
	wC = *(*int64)(unsafe.Add(a, uint32(a7+mi)))
	*(*int64)(unsafe.Add(a, uint32(mj))) = wB ^ wC
	mk = 1040
	ml = a6 + mk
	wD = *(*int64)(unsafe.Add(a, uint32(ml)))
	wE = *(*int64)(unsafe.Add(a, uint32(a7+mk)))
	*(*int64)(unsafe.Add(a, uint32(ml))) = wD ^ wE
	mm = 1048
	mn = a6 + mm
	wF = *(*int64)(unsafe.Add(a, uint32(mn)))
	wG = *(*int64)(unsafe.Add(a, uint32(a7+mm)))
	*(*int64)(unsafe.Add(a, uint32(mn))) = wF ^ wG
	mo = a5 + 32
	if mo != 0 {
		a5 = mo
		goto N
	}
	base.MemoryCopy(m, Z, mg, int32(1024))
	bU = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = 1024
	K = Z + mp + bU
	mq = K + 56
	cp = *(*int64)(unsafe.Add(a, uint32(mq)))
	mr = K + 24
	rd = *(*int64)(unsafe.Add(a, uint32(mr)))
	c = 1
	o = 8589934590
	p = 4294967295
	cq = cp + rd + rd<<(uint(c)%64)&o*(cp&p)
	ms = K + 120
	wH = *(*int64)(unsafe.Add(a, uint32(ms)))
	af = 32
	cr = base.I64_rotl(cq^wH, af)
	mt = K + 88
	re = *(*int64)(unsafe.Add(a, uint32(mt)))
	cs = cr + re + re<<(uint(c)%64)&o*(cr&p)
	ag = 40
	ct = base.I64_rotl(cs^cp, ag)
	cu = ct + cq + cq<<(uint(c)%64)&o*(ct&p)
	ah = 48
	cv = base.I64_rotl(cu^cr, ah)
	mu = K + 40
	cw = *(*int64)(unsafe.Add(a, uint32(mu)))
	mv = K + 8
	rf = *(*int64)(unsafe.Add(a, uint32(mv)))
	cx = cw + rf + rf<<(uint(c)%64)&o*(cw&p)
	mw = K + 104
	wI = *(*int64)(unsafe.Add(a, uint32(mw)))
	cy = base.I64_rotl(cx^wI, af)
	mx = K + 72
	rg = *(*int64)(unsafe.Add(a, uint32(mx)))
	cz = cy + rg + rg<<(uint(c)%64)&o*(cy&p)
	cA = base.I64_rotl(cz^cw, ag)
	cB = cA + cx + cx<<(uint(c)%64)&o*(cA&p)
	cC = base.I64_rotl(cB^cy, ah)
	cD = cC + cz + cz<<(uint(c)%64)&o*(cC&p)
	cE = base.I64_rotl(cD^cA, c)
	my = K + 32
	cF = *(*int64)(unsafe.Add(a, uint32(my)))
	rh = *(*int64)(unsafe.Add(a, uint32(K)))
	cG = cF + rh + rh<<(uint(c)%64)&o*(cF&p)
	mz = K + 96
	wJ = *(*int64)(unsafe.Add(a, uint32(mz)))
	cH = base.I64_rotl(cG^wJ, af)
	mA = K - -64
	ri = *(*int64)(unsafe.Add(a, uint32(mA)))
	cI = cH + ri + ri<<(uint(c)%64)&o*(cH&p)
	cJ = base.I64_rotl(cI^cF, ag)
	cK = cJ + cG + cG<<(uint(c)%64)&o*(cJ&p)
	cL = cE + cK + cK<<(uint(c)%64)&o*(cE&p)
	cM = base.I64_rotl(cv^cL, af)
	mB = K + 48
	cN = *(*int64)(unsafe.Add(a, uint32(mB)))
	mC = K + 16
	rj = *(*int64)(unsafe.Add(a, uint32(mC)))
	cO = cN + rj + rj<<(uint(c)%64)&o*(cN&p)
	mD = K + 112
	wK = *(*int64)(unsafe.Add(a, uint32(mD)))
	cP = base.I64_rotl(cO^wK, af)
	mE = K + 80
	rk = *(*int64)(unsafe.Add(a, uint32(mE)))
	cQ = cP + rk + rk<<(uint(c)%64)&o*(cP&p)
	cR = base.I64_rotl(cQ^cN, ag)
	cS = cR + cO + cO<<(uint(c)%64)&o*(cR&p)
	cT = base.I64_rotl(cS^cP, ah)
	cU = cT + cQ + cQ<<(uint(c)%64)&o*(cT&p)
	cV = cM + cU + cU<<(uint(c)%64)&o*(cM&p)
	cW = base.I64_rotl(cV^cE, ag)
	rl = cW + cL + cL<<(uint(c)%64)&o*(cW&p)
	*(*int64)(unsafe.Add(a, uint32(K))) = rl
	cX = base.I64_rotl(rl^cM, ah)
	*(*int64)(unsafe.Add(a, uint32(ms))) = cX
	rm = cX + cV + cV<<(uint(c)%64)&o*(cX&p)
	*(*int64)(unsafe.Add(a, uint32(mE))) = rm
	*(*int64)(unsafe.Add(a, uint32(mu))) = base.I64_rotl(cW^rm, c)
	cY = cv + cs + cs<<(uint(c)%64)&o*(cv&p)
	cZ = base.I64_rotl(cU^cR, c)
	c0 = cZ + cB + cB<<(uint(c)%64)&o*(cZ&p)
	c1 = base.I64_rotl(cK^cH, ah)
	c2 = base.I64_rotl(c0^c1, af)
	c3 = cY + c2 + c2<<(uint(c)%64)&o*(cY&p)
	c4 = base.I64_rotl(c3^cZ, ag)
	rn = c4 + c0 + c0<<(uint(c)%64)&o*(c4&p)
	c5 = base.I64_rotl(rn^c2, ah)
	*(*int64)(unsafe.Add(a, uint32(mz))) = c5
	*(*int64)(unsafe.Add(a, uint32(mv))) = rn
	ro = c5 + c3 + c3<<(uint(c)%64)&o*(c5&p)
	*(*int64)(unsafe.Add(a, uint32(mt))) = ro
	*(*int64)(unsafe.Add(a, uint32(mB))) = base.I64_rotl(ro^c4, c)
	c6 = base.I64_rotl(cY^ct, c)
	c7 = c6 + cS + cS<<(uint(c)%64)&o*(c6&p)
	c8 = base.I64_rotl(c7^cC, af)
	c9 = c1 + cI + cI<<(uint(c)%64)&o*(c1&p)
	da = c8 + c9 + c9<<(uint(c)%64)&o*(c8&p)
	db = base.I64_rotl(da^c6, ag)
	rp = db + c7 + c7<<(uint(c)%64)&o*(db&p)
	dc = base.I64_rotl(rp^c8, ah)
	*(*int64)(unsafe.Add(a, uint32(mw))) = dc
	*(*int64)(unsafe.Add(a, uint32(mC))) = rp
	rq = dc + da + da<<(uint(c)%64)&o*(dc&p)
	*(*int64)(unsafe.Add(a, uint32(mA))) = rq
	*(*int64)(unsafe.Add(a, uint32(mq))) = base.I64_rotl(rq^db, c)
	dd = base.I64_rotl(c9^cJ, c)
	de = cu + dd + dd<<(uint(c)%64)&o*(cu&p)
	df = base.I64_rotl(de^cT, af)
	dg = df + cD + cD<<(uint(c)%64)&o*(df&p)
	dh = base.I64_rotl(dg^dd, ag)
	rr = dh + de + de<<(uint(c)%64)&o*(dh&p)
	di = base.I64_rotl(rr^df, ah)
	*(*int64)(unsafe.Add(a, uint32(mD))) = di
	*(*int64)(unsafe.Add(a, uint32(mr))) = rr
	rs = dg + di + dg<<(uint(c)%64)&o*(di&p)
	*(*int64)(unsafe.Add(a, uint32(mx))) = rs
	*(*int64)(unsafe.Add(a, uint32(my))) = base.I64_rotl(dh^rs, c)
	mF = bU + 128
	if mF != mp {
		bU = mF
		goto O
	}
	bV = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = Z + 1024 + bV
	mG = L + 392
	dj = *(*int64)(unsafe.Add(a, uint32(mG)))
	mH = L + 136
	rt = *(*int64)(unsafe.Add(a, uint32(mH)))
	d = 1
	q = 8589934590
	r = 4294967295
	dk = dj + rt + rt<<(uint(d)%64)&q*(dj&r)
	mI = L + 904
	wL = *(*int64)(unsafe.Add(a, uint32(mI)))
	ai = 32
	dl = base.I64_rotl(dk^wL, ai)
	mJ = L + 648
	ru = *(*int64)(unsafe.Add(a, uint32(mJ)))
	dm = dl + ru + ru<<(uint(d)%64)&q*(dl&r)
	aj = 40
	dn = base.I64_rotl(dm^dj, aj)
	do = dn + dk + dk<<(uint(d)%64)&q*(dn&r)
	ak = 48
	dp = base.I64_rotl(do^dl, ak)
	mK = L + 264
	dq = *(*int64)(unsafe.Add(a, uint32(mK)))
	mL = L + 8
	rv = *(*int64)(unsafe.Add(a, uint32(mL)))
	dr = dq + rv + rv<<(uint(d)%64)&q*(dq&r)
	mM = L + 776
	wM = *(*int64)(unsafe.Add(a, uint32(mM)))
	ds = base.I64_rotl(dr^wM, ai)
	mN = L + 520
	rw = *(*int64)(unsafe.Add(a, uint32(mN)))
	dt = ds + rw + rw<<(uint(d)%64)&q*(ds&r)
	du = base.I64_rotl(dt^dq, aj)
	dv = du + dr + dr<<(uint(d)%64)&q*(du&r)
	dw = base.I64_rotl(dv^ds, ak)
	dx = dw + dt + dt<<(uint(d)%64)&q*(dw&r)
	dy = base.I64_rotl(dx^du, d)
	mO = L + 256
	dz = *(*int64)(unsafe.Add(a, uint32(mO)))
	rx = *(*int64)(unsafe.Add(a, uint32(L)))
	dA = dz + rx + rx<<(uint(d)%64)&q*(dz&r)
	mP = L + 768
	wN = *(*int64)(unsafe.Add(a, uint32(mP)))
	dB = base.I64_rotl(dA^wN, ai)
	mQ = L + 512
	ry = *(*int64)(unsafe.Add(a, uint32(mQ)))
	dC = dB + ry + ry<<(uint(d)%64)&q*(dB&r)
	dD = base.I64_rotl(dC^dz, aj)
	dE = dD + dA + dA<<(uint(d)%64)&q*(dD&r)
	dF = dy + dE + dE<<(uint(d)%64)&q*(dy&r)
	dG = base.I64_rotl(dp^dF, ai)
	mR = L + 384
	dH = *(*int64)(unsafe.Add(a, uint32(mR)))
	mS = 128
	mT = L + mS
	rz = *(*int64)(unsafe.Add(a, uint32(mT)))
	dI = dH + rz + rz<<(uint(d)%64)&q*(dH&r)
	mU = L + 896
	wO = *(*int64)(unsafe.Add(a, uint32(mU)))
	dJ = base.I64_rotl(dI^wO, ai)
	mV = L + 640
	rA = *(*int64)(unsafe.Add(a, uint32(mV)))
	dK = dJ + rA + rA<<(uint(d)%64)&q*(dJ&r)
	dL = base.I64_rotl(dK^dH, aj)
	dM = dL + dI + dI<<(uint(d)%64)&q*(dL&r)
	dN = base.I64_rotl(dM^dJ, ak)
	dO = dN + dK + dK<<(uint(d)%64)&q*(dN&r)
	dP = dG + dO + dO<<(uint(d)%64)&q*(dG&r)
	dQ = base.I64_rotl(dP^dy, aj)
	rB = dQ + dF + dF<<(uint(d)%64)&q*(dQ&r)
	*(*int64)(unsafe.Add(a, uint32(L))) = rB
	dR = base.I64_rotl(rB^dG, ak)
	*(*int64)(unsafe.Add(a, uint32(mI))) = dR
	rC = dR + dP + dP<<(uint(d)%64)&q*(dR&r)
	*(*int64)(unsafe.Add(a, uint32(mV))) = rC
	*(*int64)(unsafe.Add(a, uint32(mK))) = base.I64_rotl(dQ^rC, d)
	dS = dp + dm + dm<<(uint(d)%64)&q*(dp&r)
	dT = base.I64_rotl(dO^dL, d)
	dU = dT + dv + dv<<(uint(d)%64)&q*(dT&r)
	dV = base.I64_rotl(dE^dB, ak)
	dW = base.I64_rotl(dU^dV, ai)
	dX = dS + dW + dW<<(uint(d)%64)&q*(dS&r)
	dY = base.I64_rotl(dX^dT, aj)
	rD = dY + dU + dU<<(uint(d)%64)&q*(dY&r)
	dZ = base.I64_rotl(rD^dW, ak)
	*(*int64)(unsafe.Add(a, uint32(mP))) = dZ
	*(*int64)(unsafe.Add(a, uint32(mL))) = rD
	rE = dZ + dX + dX<<(uint(d)%64)&q*(dZ&r)
	*(*int64)(unsafe.Add(a, uint32(mJ))) = rE
	*(*int64)(unsafe.Add(a, uint32(mR))) = base.I64_rotl(rE^dY, d)
	d0 = base.I64_rotl(dS^dn, d)
	d1 = d0 + dM + dM<<(uint(d)%64)&q*(d0&r)
	d2 = base.I64_rotl(d1^dw, ai)
	d3 = dV + dC + dC<<(uint(d)%64)&q*(dV&r)
	d4 = d2 + d3 + d3<<(uint(d)%64)&q*(d2&r)
	d5 = base.I64_rotl(d4^d0, aj)
	rF = d5 + d1 + d1<<(uint(d)%64)&q*(d5&r)
	d6 = base.I64_rotl(rF^d2, ak)
	*(*int64)(unsafe.Add(a, uint32(mM))) = d6
	*(*int64)(unsafe.Add(a, uint32(mT))) = rF
	rG = d6 + d4 + d4<<(uint(d)%64)&q*(d6&r)
	*(*int64)(unsafe.Add(a, uint32(mQ))) = rG
	*(*int64)(unsafe.Add(a, uint32(mG))) = base.I64_rotl(rG^d5, d)
	d7 = base.I64_rotl(d3^dD, d)
	d8 = do + d7 + d7<<(uint(d)%64)&q*(do&r)
	d9 = base.I64_rotl(d8^dN, ai)
	ea = d9 + dx + dx<<(uint(d)%64)&q*(d9&r)
	eb = base.I64_rotl(ea^d7, aj)
	rH = eb + d8 + d8<<(uint(d)%64)&q*(eb&r)
	ec = base.I64_rotl(rH^d9, ak)
	*(*int64)(unsafe.Add(a, uint32(mU))) = ec
	*(*int64)(unsafe.Add(a, uint32(mH))) = rH
	rI = ea + ec + ea<<(uint(d)%64)&q*(ec&r)
	*(*int64)(unsafe.Add(a, uint32(mN))) = rI
	*(*int64)(unsafe.Add(a, uint32(mO))) = base.I64_rotl(eb^rI, d)
	mW = bV + 16
	if mW != mS {
		bV = mW
		goto P
	}
	base.MemoryCopy(m, aO, Z, int32(1024))
	a8 = -1024
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + aO
	bW = 1024
	mX = a9 + bW
	wP = *(*int64)(unsafe.Add(a, uint32(mX)))
	ba = Z + bW + a8
	wQ = *(*int64)(unsafe.Add(a, uint32(ba+bW)))
	*(*int64)(unsafe.Add(a, uint32(mX))) = wP ^ wQ
	mY = 1032
	mZ = a9 + mY
	wR = *(*int64)(unsafe.Add(a, uint32(mZ)))
	wS = *(*int64)(unsafe.Add(a, uint32(ba+mY)))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = wR ^ wS
	m0 = 1040
	m1 = a9 + m0
	wT = *(*int64)(unsafe.Add(a, uint32(m1)))
	wU = *(*int64)(unsafe.Add(a, uint32(ba+m0)))
	*(*int64)(unsafe.Add(a, uint32(m1))) = wT ^ wU
	m2 = 1048
	m3 = a9 + m2
	wV = *(*int64)(unsafe.Add(a, uint32(m3)))
	wW = *(*int64)(unsafe.Add(a, uint32(ba+m2)))
	*(*int64)(unsafe.Add(a, uint32(m3))) = wV ^ wW
	m4 = a8 + 32
	if m4 != 0 {
		a8 = m4
		goto Q
	}
	m.G0 = Z + 2048
	vZ = m.G0
	aa = vZ - 2048
	m.G0 = aa
	m5 = 1024
	base.MemoryCopy(m, aa+m5, aO, m5)
	bb = -1024
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1024
	m6 = aa + bX
	bc = m6 + bb
	m7 = bc + bX
	wX = *(*int64)(unsafe.Add(a, uint32(m7)))
	bd = I + bb
	wY = *(*int64)(unsafe.Add(a, uint32(bd+bX)))
	*(*int64)(unsafe.Add(a, uint32(m7))) = wX ^ wY
	m8 = 1032
	m9 = bc + m8
	wZ = *(*int64)(unsafe.Add(a, uint32(m9)))
	w0 = *(*int64)(unsafe.Add(a, uint32(bd+m8)))
	*(*int64)(unsafe.Add(a, uint32(m9))) = wZ ^ w0
	na = 1040
	nb = bc + na
	w1 = *(*int64)(unsafe.Add(a, uint32(nb)))
	w2 = *(*int64)(unsafe.Add(a, uint32(bd+na)))
	*(*int64)(unsafe.Add(a, uint32(nb))) = w1 ^ w2
	nc = 1048
	nd = bc + nc
	w3 = *(*int64)(unsafe.Add(a, uint32(nd)))
	w4 = *(*int64)(unsafe.Add(a, uint32(bd+nc)))
	*(*int64)(unsafe.Add(a, uint32(nd))) = w3 ^ w4
	ne = bb + 32
	if ne != 0 {
		bb = ne
		goto R
	}
	base.MemoryCopy(m, aa, m6, int32(1024))
	bY = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = 1024
	N = aa + nf + bY
	ng = N + 56
	ed = *(*int64)(unsafe.Add(a, uint32(ng)))
	nh = N + 24
	rJ = *(*int64)(unsafe.Add(a, uint32(nh)))
	e = 1
	s = 8589934590
	t = 4294967295
	ee = ed + rJ + rJ<<(uint(e)%64)&s*(ed&t)
	ni = N + 120
	w5 = *(*int64)(unsafe.Add(a, uint32(ni)))
	al = 32
	ef = base.I64_rotl(ee^w5, al)
	nj = N + 88
	rK = *(*int64)(unsafe.Add(a, uint32(nj)))
	eg = ef + rK + rK<<(uint(e)%64)&s*(ef&t)
	am = 40
	eh = base.I64_rotl(eg^ed, am)
	ei = eh + ee + ee<<(uint(e)%64)&s*(eh&t)
	an = 48
	ej = base.I64_rotl(ei^ef, an)
	nk = N + 40
	ek = *(*int64)(unsafe.Add(a, uint32(nk)))
	nl = N + 8
	rL = *(*int64)(unsafe.Add(a, uint32(nl)))
	el = ek + rL + rL<<(uint(e)%64)&s*(ek&t)
	nm = N + 104
	w6 = *(*int64)(unsafe.Add(a, uint32(nm)))
	em = base.I64_rotl(el^w6, al)
	nn = N + 72
	rM = *(*int64)(unsafe.Add(a, uint32(nn)))
	en = em + rM + rM<<(uint(e)%64)&s*(em&t)
	eo = base.I64_rotl(en^ek, am)
	ep = eo + el + el<<(uint(e)%64)&s*(eo&t)
	eq = base.I64_rotl(ep^em, an)
	er = eq + en + en<<(uint(e)%64)&s*(eq&t)
	es = base.I64_rotl(er^eo, e)
	no = N + 32
	et = *(*int64)(unsafe.Add(a, uint32(no)))
	rN = *(*int64)(unsafe.Add(a, uint32(N)))
	eu = et + rN + rN<<(uint(e)%64)&s*(et&t)
	np = N + 96
	w7 = *(*int64)(unsafe.Add(a, uint32(np)))
	ev = base.I64_rotl(eu^w7, al)
	nq = N - -64
	rO = *(*int64)(unsafe.Add(a, uint32(nq)))
	ew = ev + rO + rO<<(uint(e)%64)&s*(ev&t)
	ex = base.I64_rotl(ew^et, am)
	ey = ex + eu + eu<<(uint(e)%64)&s*(ex&t)
	ez = es + ey + ey<<(uint(e)%64)&s*(es&t)
	eA = base.I64_rotl(ej^ez, al)
	nr = N + 48
	eB = *(*int64)(unsafe.Add(a, uint32(nr)))
	ns = N + 16
	rP = *(*int64)(unsafe.Add(a, uint32(ns)))
	eC = eB + rP + rP<<(uint(e)%64)&s*(eB&t)
	nt = N + 112
	w8 = *(*int64)(unsafe.Add(a, uint32(nt)))
	eD = base.I64_rotl(eC^w8, al)
	nu = N + 80
	rQ = *(*int64)(unsafe.Add(a, uint32(nu)))
	eE = eD + rQ + rQ<<(uint(e)%64)&s*(eD&t)
	eF = base.I64_rotl(eE^eB, am)
	eG = eF + eC + eC<<(uint(e)%64)&s*(eF&t)
	eH = base.I64_rotl(eG^eD, an)
	eI = eH + eE + eE<<(uint(e)%64)&s*(eH&t)
	eJ = eA + eI + eI<<(uint(e)%64)&s*(eA&t)
	eK = base.I64_rotl(eJ^es, am)
	rR = eK + ez + ez<<(uint(e)%64)&s*(eK&t)
	*(*int64)(unsafe.Add(a, uint32(N))) = rR
	eL = base.I64_rotl(rR^eA, an)
	*(*int64)(unsafe.Add(a, uint32(ni))) = eL
	rS = eL + eJ + eJ<<(uint(e)%64)&s*(eL&t)
	*(*int64)(unsafe.Add(a, uint32(nu))) = rS
	*(*int64)(unsafe.Add(a, uint32(nk))) = base.I64_rotl(eK^rS, e)
	eM = ej + eg + eg<<(uint(e)%64)&s*(ej&t)
	eN = base.I64_rotl(eI^eF, e)
	eO = eN + ep + ep<<(uint(e)%64)&s*(eN&t)
	eP = base.I64_rotl(ey^ev, an)
	eQ = base.I64_rotl(eO^eP, al)
	eR = eM + eQ + eQ<<(uint(e)%64)&s*(eM&t)
	eS = base.I64_rotl(eR^eN, am)
	rT = eS + eO + eO<<(uint(e)%64)&s*(eS&t)
	eT = base.I64_rotl(rT^eQ, an)
	*(*int64)(unsafe.Add(a, uint32(np))) = eT
	*(*int64)(unsafe.Add(a, uint32(nl))) = rT
	rU = eT + eR + eR<<(uint(e)%64)&s*(eT&t)
	*(*int64)(unsafe.Add(a, uint32(nj))) = rU
	*(*int64)(unsafe.Add(a, uint32(nr))) = base.I64_rotl(rU^eS, e)
	eU = base.I64_rotl(eM^eh, e)
	eV = eU + eG + eG<<(uint(e)%64)&s*(eU&t)
	eW = base.I64_rotl(eV^eq, al)
	eX = eP + ew + ew<<(uint(e)%64)&s*(eP&t)
	eY = eW + eX + eX<<(uint(e)%64)&s*(eW&t)
	eZ = base.I64_rotl(eY^eU, am)
	rV = eZ + eV + eV<<(uint(e)%64)&s*(eZ&t)
	e0 = base.I64_rotl(rV^eW, an)
	*(*int64)(unsafe.Add(a, uint32(nm))) = e0
	*(*int64)(unsafe.Add(a, uint32(ns))) = rV
	rW = e0 + eY + eY<<(uint(e)%64)&s*(e0&t)
	*(*int64)(unsafe.Add(a, uint32(nq))) = rW
	*(*int64)(unsafe.Add(a, uint32(ng))) = base.I64_rotl(rW^eZ, e)
	e1 = base.I64_rotl(eX^ex, e)
	e2 = ei + e1 + e1<<(uint(e)%64)&s*(ei&t)
	e3 = base.I64_rotl(e2^eH, al)
	e4 = e3 + er + er<<(uint(e)%64)&s*(e3&t)
	e5 = base.I64_rotl(e4^e1, am)
	rX = e5 + e2 + e2<<(uint(e)%64)&s*(e5&t)
	e6 = base.I64_rotl(rX^e3, an)
	*(*int64)(unsafe.Add(a, uint32(nt))) = e6
	*(*int64)(unsafe.Add(a, uint32(nh))) = rX
	rY = e4 + e6 + e4<<(uint(e)%64)&s*(e6&t)
	*(*int64)(unsafe.Add(a, uint32(nn))) = rY
	*(*int64)(unsafe.Add(a, uint32(no))) = base.I64_rotl(e5^rY, e)
	nv = bY + 128
	if nv != nf {
		bY = nv
		goto S
	}
	bZ = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aa + 1024 + bZ
	nw = O + 392
	e7 = *(*int64)(unsafe.Add(a, uint32(nw)))
	nx = O + 136
	rZ = *(*int64)(unsafe.Add(a, uint32(nx)))
	f = 1
	u = 8589934590
	v = 4294967295
	e8 = e7 + rZ + rZ<<(uint(f)%64)&u*(e7&v)
	ny = O + 904
	w9 = *(*int64)(unsafe.Add(a, uint32(ny)))
	ao = 32
	e9 = base.I64_rotl(e8^w9, ao)
	nz = O + 648
	r0 = *(*int64)(unsafe.Add(a, uint32(nz)))
	fa = e9 + r0 + r0<<(uint(f)%64)&u*(e9&v)
	ap = 40
	fb = base.I64_rotl(fa^e7, ap)
	fc = fb + e8 + e8<<(uint(f)%64)&u*(fb&v)
	aq = 48
	fd = base.I64_rotl(fc^e9, aq)
	nA = O + 264
	fe = *(*int64)(unsafe.Add(a, uint32(nA)))
	nB = O + 8
	r1 = *(*int64)(unsafe.Add(a, uint32(nB)))
	ff = fe + r1 + r1<<(uint(f)%64)&u*(fe&v)
	nC = O + 776
	xa = *(*int64)(unsafe.Add(a, uint32(nC)))
	fg = base.I64_rotl(ff^xa, ao)
	nD = O + 520
	r2 = *(*int64)(unsafe.Add(a, uint32(nD)))
	fh = fg + r2 + r2<<(uint(f)%64)&u*(fg&v)
	fi = base.I64_rotl(fh^fe, ap)
	fj = fi + ff + ff<<(uint(f)%64)&u*(fi&v)
	fk = base.I64_rotl(fj^fg, aq)
	fl = fk + fh + fh<<(uint(f)%64)&u*(fk&v)
	fm = base.I64_rotl(fl^fi, f)
	nE = O + 256
	fn = *(*int64)(unsafe.Add(a, uint32(nE)))
	r3 = *(*int64)(unsafe.Add(a, uint32(O)))
	fo = fn + r3 + r3<<(uint(f)%64)&u*(fn&v)
	nF = O + 768
	xb = *(*int64)(unsafe.Add(a, uint32(nF)))
	fp = base.I64_rotl(fo^xb, ao)
	nG = O + 512
	r4 = *(*int64)(unsafe.Add(a, uint32(nG)))
	fq = fp + r4 + r4<<(uint(f)%64)&u*(fp&v)
	fr = base.I64_rotl(fq^fn, ap)
	fs = fr + fo + fo<<(uint(f)%64)&u*(fr&v)
	ft = fm + fs + fs<<(uint(f)%64)&u*(fm&v)
	fu = base.I64_rotl(fd^ft, ao)
	nH = O + 384
	fv = *(*int64)(unsafe.Add(a, uint32(nH)))
	nI = 128
	nJ = O + nI
	r5 = *(*int64)(unsafe.Add(a, uint32(nJ)))
	fw = fv + r5 + r5<<(uint(f)%64)&u*(fv&v)
	nK = O + 896
	xc = *(*int64)(unsafe.Add(a, uint32(nK)))
	fx = base.I64_rotl(fw^xc, ao)
	nL = O + 640
	r6 = *(*int64)(unsafe.Add(a, uint32(nL)))
	fy = fx + r6 + r6<<(uint(f)%64)&u*(fx&v)
	fz = base.I64_rotl(fy^fv, ap)
	fA = fz + fw + fw<<(uint(f)%64)&u*(fz&v)
	fB = base.I64_rotl(fA^fx, aq)
	fC = fB + fy + fy<<(uint(f)%64)&u*(fB&v)
	fD = fu + fC + fC<<(uint(f)%64)&u*(fu&v)
	fE = base.I64_rotl(fD^fm, ap)
	r7 = fE + ft + ft<<(uint(f)%64)&u*(fE&v)
	*(*int64)(unsafe.Add(a, uint32(O))) = r7
	fF = base.I64_rotl(r7^fu, aq)
	*(*int64)(unsafe.Add(a, uint32(ny))) = fF
	r8 = fF + fD + fD<<(uint(f)%64)&u*(fF&v)
	*(*int64)(unsafe.Add(a, uint32(nL))) = r8
	*(*int64)(unsafe.Add(a, uint32(nA))) = base.I64_rotl(fE^r8, f)
	fG = fd + fa + fa<<(uint(f)%64)&u*(fd&v)
	fH = base.I64_rotl(fC^fz, f)
	fI = fH + fj + fj<<(uint(f)%64)&u*(fH&v)
	fJ = base.I64_rotl(fs^fp, aq)
	fK = base.I64_rotl(fI^fJ, ao)
	fL = fG + fK + fK<<(uint(f)%64)&u*(fG&v)
	fM = base.I64_rotl(fL^fH, ap)
	r9 = fM + fI + fI<<(uint(f)%64)&u*(fM&v)
	fN = base.I64_rotl(r9^fK, aq)
	*(*int64)(unsafe.Add(a, uint32(nF))) = fN
	*(*int64)(unsafe.Add(a, uint32(nB))) = r9
	sa = fN + fL + fL<<(uint(f)%64)&u*(fN&v)
	*(*int64)(unsafe.Add(a, uint32(nz))) = sa
	*(*int64)(unsafe.Add(a, uint32(nH))) = base.I64_rotl(sa^fM, f)
	fO = base.I64_rotl(fG^fb, f)
	fP = fO + fA + fA<<(uint(f)%64)&u*(fO&v)
	fQ = base.I64_rotl(fP^fk, ao)
	fR = fJ + fq + fq<<(uint(f)%64)&u*(fJ&v)
	fS = fQ + fR + fR<<(uint(f)%64)&u*(fQ&v)
	fT = base.I64_rotl(fS^fO, ap)
	sb = fT + fP + fP<<(uint(f)%64)&u*(fT&v)
	fU = base.I64_rotl(sb^fQ, aq)
	*(*int64)(unsafe.Add(a, uint32(nC))) = fU
	*(*int64)(unsafe.Add(a, uint32(nJ))) = sb
	sc = fU + fS + fS<<(uint(f)%64)&u*(fU&v)
	*(*int64)(unsafe.Add(a, uint32(nG))) = sc
	*(*int64)(unsafe.Add(a, uint32(nw))) = base.I64_rotl(sc^fT, f)
	fV = base.I64_rotl(fR^fr, f)
	fW = fc + fV + fV<<(uint(f)%64)&u*(fc&v)
	fX = base.I64_rotl(fW^fB, ao)
	fY = fX + fl + fl<<(uint(f)%64)&u*(fX&v)
	fZ = base.I64_rotl(fY^fV, ap)
	sd = fZ + fW + fW<<(uint(f)%64)&u*(fZ&v)
	f0 = base.I64_rotl(sd^fX, aq)
	*(*int64)(unsafe.Add(a, uint32(nK))) = f0
	*(*int64)(unsafe.Add(a, uint32(nx))) = sd
	se = fY + f0 + fY<<(uint(f)%64)&u*(f0&v)
	*(*int64)(unsafe.Add(a, uint32(nD))) = se
	*(*int64)(unsafe.Add(a, uint32(nE))) = base.I64_rotl(fZ^se, f)
	nM = bZ + 16
	if nM != nI {
		bZ = nM
		goto T
	}
	base.MemoryCopy(m, aO, aa, int32(1024))
	be = -1024
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = be + aO
	b0 = 1024
	nN = bf + b0
	xd = *(*int64)(unsafe.Add(a, uint32(nN)))
	bg = aa + b0 + be
	xe = *(*int64)(unsafe.Add(a, uint32(bg+b0)))
	*(*int64)(unsafe.Add(a, uint32(nN))) = xd ^ xe
	nO = 1032
	nP = bf + nO
	xf = *(*int64)(unsafe.Add(a, uint32(nP)))
	xg = *(*int64)(unsafe.Add(a, uint32(bg+nO)))
	*(*int64)(unsafe.Add(a, uint32(nP))) = xf ^ xg
	nQ = 1040
	nR = bf + nQ
	xh = *(*int64)(unsafe.Add(a, uint32(nR)))
	xi = *(*int64)(unsafe.Add(a, uint32(bg+nQ)))
	*(*int64)(unsafe.Add(a, uint32(nR))) = xh ^ xi
	nS = 1048
	nT = bf + nS
	xj = *(*int64)(unsafe.Add(a, uint32(nT)))
	xk = *(*int64)(unsafe.Add(a, uint32(bg+nS)))
	*(*int64)(unsafe.Add(a, uint32(nT))) = xj ^ xk
	nU = be + 32
	if nU != 0 {
		be = nU
		goto U
	}
	m.G0 = aa + 2048
	aM = me
	f1 = rc
n:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(aM) < uint32(bh) {
		goto V
	}
	aR = l9
W:
	tT = aL + 1
	if uint64(tT) < uint64(base.I64_extend_i32_u(aR)) {
		l9 = aR
		bR = bR + 1
		aL = tT
		goto L
	}
	ci = aR
	lu = rb
	qO = aR
X:
	if lu != 4 {
		l7 = qO
		bP = ci
		bQ = bQ + 1
		Y = lu
		goto J
	}
	tU = aK + 1
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	if uint64(tU) < uint64(yE) {
		bO = ci
		aK = tU
		goto I
	}
	cj = 1
k:
	m.G0 = I + 3072
	if cj == 0 {
		goto Y
	}
	wf = m.G0
	ae = wf - 2048
	m.G0 = ae
	if l0 == 0 {
		goto f
	}
	ck = 1024
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	qT = qS << 10
	base.MemoryCopy(m, ae+ck, qR+qT-ck, ck)
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 2 <= uint32(qU) {
		goto Z
	}
aa:
	cm = 1024
	q5 = ae + cm
	base.MemoryCopy(m, ae, q5, cm)
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn9820(m, wg, l1, wh, ae, cm)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, q5, 1024)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, ae, 1024)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q6 = wl << 10
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if wm != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn11765(m, q7, q6, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
f:
	m.G0 = ae + 2048
	V = 1
	goto c
q:
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ud != 0 {
		goto s
	}
	goto r
t:
	if base.B2i32(l3 == 0)|0 != 0 {
		goto o
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ly == 0 {
		goto o
	}
	bK = l3
	lz = ly
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ui = Fn24549(m, 8663024, lz)
	a = m.M
	b = m.StepsLeft
	if ui == 0 {
		goto ad
	}
	lA = bK + 20
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	if lB != 0 {
		bK = lA
		lz = lB
		goto ac
	}
o:
	lC = 0
ae:
	if lC != 0 {
		goto af
	}
	um = m.G0
	aV = um - 16
	m.G0 = aV
	if uint32(l2) <= 3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	lF = 1
ah:
	m.G0 = aV + 16
	if lF == 0 {
		V = W
		goto c
	}
	goto u
ad:
	lC = bK
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	lD = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 106, lD, lD)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	V = W
	goto c
ag:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	lE = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, lE, 8636426)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 4
	m.StepsLeft = b - 1
	Fn11757(m, 57, 217, 8420427, aV)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	lF = lE
	goto ah
v:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 125, 8694017, 0)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	V = W
	goto c
w:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ux
	m.StepsLeft = b - 1
	Fn11757(m, 57, 234, 8400097, aU)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	V = W
	goto c
x:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8666437)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 235, 8505551, 0)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	V = W
	goto c
y:
	m.StepsLeft = b - 1
	uF = Fn6441(m, lL, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	bM = uF
	goto z
A:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	lM = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, lM, 8663152)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 235, 8395863, 0)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	a4 = lM
	goto e
B:
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	vm = Fn8459(m, J, lP, vl)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm != 1 {
		goto b
	}
	goto C
D:
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	vC = Fn8459(m, J, lR, vB)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	if vC != 1 {
		goto b
	}
	goto E
F:
	lS = 0
	aX = lS
	bN = lS
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 0
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn9820(m, vJ, n+80, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aY = -1024
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + (vL + vM*aX)
	lT = 1024
	lU = n + 80
	a0 = lU + aY
	wp = *(*int64)(unsafe.Add(a, uint32(a0+lT)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lT))) = wp
	lV = 1032
	wq = *(*int64)(unsafe.Add(a, uint32(a0+lV)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lV))) = wq
	lW = 1040
	wr = *(*int64)(unsafe.Add(a, uint32(a0+lW)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lW))) = wr
	lX = 1048
	ws = *(*int64)(unsafe.Add(a, uint32(a0+lX)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lX))) = ws
	lY = aY + 32
	if lY != 0 {
		aY = lY
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 1
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn9820(m, vN, lU, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = -1024
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 + (vP + vQ*aX)
	a3 = n + 80 + a1
	wt = *(*int64)(unsafe.Add(a, uint32(a3+1024)))
	*(*int64)(unsafe.Add(a, uint32(a2+2048))) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(a3+1032)))
	*(*int64)(unsafe.Add(a, uint32(a2+2056))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(a3+1040)))
	*(*int64)(unsafe.Add(a, uint32(a2+2064))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(a3+1048)))
	*(*int64)(unsafe.Add(a, uint32(a2+2072))) = ww
	lZ = a1 + 32
	if lZ != 0 {
		a1 = lZ
		goto ak
	}
	l4 = bN + 1
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(l4) < uint32(vR) {
		aX = aX + 1024
		bN = l4
		goto ai
	}
	goto G
H:
	cj = 0
	goto k
K:
	ci = bP
	lu = Y + 1
	qO = 0
	goto X
l:
	md = 0
	base.MemoryFill(m, I, md, int32(1024))
	base.MemoryFill(m, I+1072, md, int32(976))
	*(*int64)(unsafe.Add(a, uint32(I)+1040)) = Y
	*(*int64)(unsafe.Add(a, uint32(I)+1032)) = aL
	*(*int64)(unsafe.Add(a, uint32(I)+1024)) = aK
	*(*int64)(unsafe.Add(a, uint32(I)+1064)) = base.I64_extend_i32_u(mb)
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+76)))
	*(*int64)(unsafe.Add(a, uint32(I)+1048)) = wx
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	*(*int64)(unsafe.Add(a, uint32(I)+1056)) = wy
	goto m
M:
	if base.B2i32(aK != cn)|base.B2i32(uint64(q9) < uint64(Y)) != 0 {
		goto m
	}
	goto l
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nV = bh*l8 + aM + bi*base.I32_wrap_i64(aL)
	v0 = base.I32_rem_u_s(nV, bi)
	if v0 != 0 {
		goto al
	}
	nW = bi - 1
am:
	nX = bh*bQ + bi*bR
	ab = aM
	bj = bh
	nY = nW + nV
	b1 = (nX + aM) << 10
	bI = f1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = ab + nX
	n0 = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v1 = base.I32_rem_u_s(nZ, aP)
	if v1 == n0 {
		goto ao
	}
	bk = nY
ap:
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch v2 - 1 {
	case 0:
		goto p
	case 1:
		goto aq
	default:
	}
ar:
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	tj = bI
	pI = v5 + bk<<10
as:
	tk = *(*int64)(unsafe.Add(a, uint32(pI)))
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v7 = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(tk)>>32)), v6)
	if ra == 0 {
		goto at
	}
	bJ = base.I64_extend_i32_u(v7)
au:
	if l6 == 0 {
		goto av
	}
	if aL == bJ {
		goto aw
	}
	pK = aP - base.B2i32(ab == 0)
ax:
	pL = pK - bj
	if Y == 3 {
		aN = pL
		aT = 0
		goto d
	}
	aN = pL
	aT = base.I64_extend_i32_u(bj * base.I32_wrap_i64(rb))
d:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cc = 10
	tl = tk & 4294967295
	tm = 32
	x7 = base.I64_rem_u_s(aT+base.I64_extend_i32_u(aN-1)-int64(uint64(base.I64_extend_i32_u(aN)*int64(uint64(tl*tl)>>(uint(tm)%64)))>>(uint(tm)%64)), base.I64_extend_i32_u(aP))
	cd = cb + b1
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v9 = m.G0
	X = v9 - 2048
	m.G0 = X
	pM = 1024
	base.MemoryCopy(m, X+pM, cb+aP*base.I32_wrap_i64(bJ)<<(uint(cc)%32)+base.I32_wrap_i64(x7)<<(uint(cc)%32), pM)
	bx = -1024
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1024
	pN = X + ce
	by = pN + bx
	pO = by + ce
	x8 = *(*int64)(unsafe.Add(a, uint32(pO)))
	bz = cb + bk<<(uint(cc)%32) + bx
	x9 = *(*int64)(unsafe.Add(a, uint32(bz+ce)))
	*(*int64)(unsafe.Add(a, uint32(pO))) = x8 ^ x9
	pP = 1032
	pQ = by + pP
	ya = *(*int64)(unsafe.Add(a, uint32(pQ)))
	yb = *(*int64)(unsafe.Add(a, uint32(bz+pP)))
	*(*int64)(unsafe.Add(a, uint32(pQ))) = ya ^ yb
	pR = 1040
	pS = by + pR
	yc = *(*int64)(unsafe.Add(a, uint32(pS)))
	yd = *(*int64)(unsafe.Add(a, uint32(bz+pR)))
	*(*int64)(unsafe.Add(a, uint32(pS))) = yc ^ yd
	pT = 1048
	pU = by + pT
	ye = *(*int64)(unsafe.Add(a, uint32(pU)))
	yf = *(*int64)(unsafe.Add(a, uint32(bz+pT)))
	*(*int64)(unsafe.Add(a, uint32(pU))) = ye ^ yf
	pV = bx + 32
	if pV != 0 {
		bx = pV
		goto ay
	}
	base.MemoryCopy(m, X, pN, int32(1024))
	if base.B2i32(v8 != 16)&l6 != 0 {
		goto az
	}
aA:
	cf = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = 1024
	T = X + p5 + cf
	p6 = T + 56
	jG = *(*int64)(unsafe.Add(a, uint32(p6)))
	p7 = T + 24
	tn = *(*int64)(unsafe.Add(a, uint32(p7)))
	k = 1
	E = 8589934590
	F = 4294967295
	jH = jG + tn + tn<<(uint(k)%64)&E*(jG&F)
	p8 = T + 120
	yo = *(*int64)(unsafe.Add(a, uint32(p8)))
	aD = 32
	jI = base.I64_rotl(jH^yo, aD)
	p9 = T + 88
	to = *(*int64)(unsafe.Add(a, uint32(p9)))
	jJ = jI + to + to<<(uint(k)%64)&E*(jI&F)
	aE = 40
	jK = base.I64_rotl(jJ^jG, aE)
	jL = jK + jH + jH<<(uint(k)%64)&E*(jK&F)
	aF = 48
	jM = base.I64_rotl(jL^jI, aF)
	qa = T + 40
	jN = *(*int64)(unsafe.Add(a, uint32(qa)))
	qb = T + 8
	tp = *(*int64)(unsafe.Add(a, uint32(qb)))
	jO = jN + tp + tp<<(uint(k)%64)&E*(jN&F)
	qc = T + 104
	yp = *(*int64)(unsafe.Add(a, uint32(qc)))
	jP = base.I64_rotl(jO^yp, aD)
	qd = T + 72
	tq = *(*int64)(unsafe.Add(a, uint32(qd)))
	jQ = jP + tq + tq<<(uint(k)%64)&E*(jP&F)
	jR = base.I64_rotl(jQ^jN, aE)
	jS = jR + jO + jO<<(uint(k)%64)&E*(jR&F)
	jT = base.I64_rotl(jS^jP, aF)
	jU = jT + jQ + jQ<<(uint(k)%64)&E*(jT&F)
	jV = base.I64_rotl(jU^jR, k)
	qe = T + 32
	jW = *(*int64)(unsafe.Add(a, uint32(qe)))
	tr = *(*int64)(unsafe.Add(a, uint32(T)))
	jX = jW + tr + tr<<(uint(k)%64)&E*(jW&F)
	qf = T + 96
	yq = *(*int64)(unsafe.Add(a, uint32(qf)))
	jY = base.I64_rotl(jX^yq, aD)
	qg = T - -64
	ts = *(*int64)(unsafe.Add(a, uint32(qg)))
	jZ = jY + ts + ts<<(uint(k)%64)&E*(jY&F)
	j0 = base.I64_rotl(jZ^jW, aE)
	j1 = j0 + jX + jX<<(uint(k)%64)&E*(j0&F)
	j2 = jV + j1 + j1<<(uint(k)%64)&E*(jV&F)
	j3 = base.I64_rotl(jM^j2, aD)
	qh = T + 48
	j4 = *(*int64)(unsafe.Add(a, uint32(qh)))
	qi = T + 16
	tt = *(*int64)(unsafe.Add(a, uint32(qi)))
	j5 = j4 + tt + tt<<(uint(k)%64)&E*(j4&F)
	qj = T + 112
	yr = *(*int64)(unsafe.Add(a, uint32(qj)))
	j6 = base.I64_rotl(j5^yr, aD)
	qk = T + 80
	tu = *(*int64)(unsafe.Add(a, uint32(qk)))
	j7 = j6 + tu + tu<<(uint(k)%64)&E*(j6&F)
	j8 = base.I64_rotl(j7^j4, aE)
	j9 = j8 + j5 + j5<<(uint(k)%64)&E*(j8&F)
	ka = base.I64_rotl(j9^j6, aF)
	kb = ka + j7 + j7<<(uint(k)%64)&E*(ka&F)
	kc = j3 + kb + kb<<(uint(k)%64)&E*(j3&F)
	kd = base.I64_rotl(kc^jV, aE)
	tv = kd + j2 + j2<<(uint(k)%64)&E*(kd&F)
	*(*int64)(unsafe.Add(a, uint32(T))) = tv
	ke = base.I64_rotl(tv^j3, aF)
	*(*int64)(unsafe.Add(a, uint32(p8))) = ke
	tw = ke + kc + kc<<(uint(k)%64)&E*(ke&F)
	*(*int64)(unsafe.Add(a, uint32(qk))) = tw
	*(*int64)(unsafe.Add(a, uint32(qa))) = base.I64_rotl(kd^tw, k)
	kf = jM + jJ + jJ<<(uint(k)%64)&E*(jM&F)
	kg = base.I64_rotl(kb^j8, k)
	kh = kg + jS + jS<<(uint(k)%64)&E*(kg&F)
	ki = base.I64_rotl(j1^jY, aF)
	kj = base.I64_rotl(kh^ki, aD)
	kk = kf + kj + kj<<(uint(k)%64)&E*(kf&F)
	kl = base.I64_rotl(kk^kg, aE)
	tx = kl + kh + kh<<(uint(k)%64)&E*(kl&F)
	km = base.I64_rotl(tx^kj, aF)
	*(*int64)(unsafe.Add(a, uint32(qf))) = km
	*(*int64)(unsafe.Add(a, uint32(qb))) = tx
	ty = km + kk + kk<<(uint(k)%64)&E*(km&F)
	*(*int64)(unsafe.Add(a, uint32(p9))) = ty
	*(*int64)(unsafe.Add(a, uint32(qh))) = base.I64_rotl(ty^kl, k)
	kn = base.I64_rotl(kf^jK, k)
	ko = kn + j9 + j9<<(uint(k)%64)&E*(kn&F)
	kp = base.I64_rotl(ko^jT, aD)
	kq = ki + jZ + jZ<<(uint(k)%64)&E*(ki&F)
	kr = kp + kq + kq<<(uint(k)%64)&E*(kp&F)
	ks = base.I64_rotl(kr^kn, aE)
	tz = ks + ko + ko<<(uint(k)%64)&E*(ks&F)
	kt = base.I64_rotl(tz^kp, aF)
	*(*int64)(unsafe.Add(a, uint32(qc))) = kt
	*(*int64)(unsafe.Add(a, uint32(qi))) = tz
	tA = kt + kr + kr<<(uint(k)%64)&E*(kt&F)
	*(*int64)(unsafe.Add(a, uint32(qg))) = tA
	*(*int64)(unsafe.Add(a, uint32(p6))) = base.I64_rotl(tA^ks, k)
	ku = base.I64_rotl(kq^j0, k)
	kv = jL + ku + ku<<(uint(k)%64)&E*(jL&F)
	kw = base.I64_rotl(kv^ka, aD)
	kx = kw + jU + jU<<(uint(k)%64)&E*(kw&F)
	ky = base.I64_rotl(kx^ku, aE)
	tB = ky + kv + kv<<(uint(k)%64)&E*(ky&F)
	kz = base.I64_rotl(tB^kw, aF)
	*(*int64)(unsafe.Add(a, uint32(qj))) = kz
	*(*int64)(unsafe.Add(a, uint32(p7))) = tB
	tC = kx + kz + kx<<(uint(k)%64)&E*(kz&F)
	*(*int64)(unsafe.Add(a, uint32(qd))) = tC
	*(*int64)(unsafe.Add(a, uint32(qe))) = base.I64_rotl(ky^tC, k)
	ql = cf + 128
	if ql != p5 {
		cf = ql
		goto aB
	}
	cg = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = X + 1024 + cg
	qm = U + 392
	kA = *(*int64)(unsafe.Add(a, uint32(qm)))
	qn = U + 136
	tD = *(*int64)(unsafe.Add(a, uint32(qn)))
	l = 1
	G = 8589934590
	H = 4294967295
	kB = kA + tD + tD<<(uint(l)%64)&G*(kA&H)
	qo = U + 904
	ys = *(*int64)(unsafe.Add(a, uint32(qo)))
	aG = 32
	kC = base.I64_rotl(kB^ys, aG)
	qp = U + 648
	tE = *(*int64)(unsafe.Add(a, uint32(qp)))
	kD = kC + tE + tE<<(uint(l)%64)&G*(kC&H)
	aH = 40
	kE = base.I64_rotl(kD^kA, aH)
	kF = kE + kB + kB<<(uint(l)%64)&G*(kE&H)
	aI = 48
	kG = base.I64_rotl(kF^kC, aI)
	qq = U + 264
	kH = *(*int64)(unsafe.Add(a, uint32(qq)))
	qr = U + 8
	tF = *(*int64)(unsafe.Add(a, uint32(qr)))
	kI = kH + tF + tF<<(uint(l)%64)&G*(kH&H)
	qs = U + 776
	yt = *(*int64)(unsafe.Add(a, uint32(qs)))
	kJ = base.I64_rotl(kI^yt, aG)
	qt = U + 520
	tG = *(*int64)(unsafe.Add(a, uint32(qt)))
	kK = kJ + tG + tG<<(uint(l)%64)&G*(kJ&H)
	kL = base.I64_rotl(kK^kH, aH)
	kM = kL + kI + kI<<(uint(l)%64)&G*(kL&H)
	kN = base.I64_rotl(kM^kJ, aI)
	kO = kN + kK + kK<<(uint(l)%64)&G*(kN&H)
	kP = base.I64_rotl(kO^kL, l)
	qu = U + 256
	kQ = *(*int64)(unsafe.Add(a, uint32(qu)))
	tH = *(*int64)(unsafe.Add(a, uint32(U)))
	kR = kQ + tH + tH<<(uint(l)%64)&G*(kQ&H)
	qv = U + 768
	yu = *(*int64)(unsafe.Add(a, uint32(qv)))
	kS = base.I64_rotl(kR^yu, aG)
	qw = U + 512
	tI = *(*int64)(unsafe.Add(a, uint32(qw)))
	kT = kS + tI + tI<<(uint(l)%64)&G*(kS&H)
	kU = base.I64_rotl(kT^kQ, aH)
	kV = kU + kR + kR<<(uint(l)%64)&G*(kU&H)
	kW = kP + kV + kV<<(uint(l)%64)&G*(kP&H)
	kX = base.I64_rotl(kG^kW, aG)
	qx = U + 384
	kY = *(*int64)(unsafe.Add(a, uint32(qx)))
	qy = 128
	qz = U + qy
	tJ = *(*int64)(unsafe.Add(a, uint32(qz)))
	kZ = kY + tJ + tJ<<(uint(l)%64)&G*(kY&H)
	qA = U + 896
	yv = *(*int64)(unsafe.Add(a, uint32(qA)))
	k0 = base.I64_rotl(kZ^yv, aG)
	qB = U + 640
	tK = *(*int64)(unsafe.Add(a, uint32(qB)))
	k1 = k0 + tK + tK<<(uint(l)%64)&G*(k0&H)
	k2 = base.I64_rotl(k1^kY, aH)
	k3 = k2 + kZ + kZ<<(uint(l)%64)&G*(k2&H)
	k4 = base.I64_rotl(k3^k0, aI)
	k5 = k4 + k1 + k1<<(uint(l)%64)&G*(k4&H)
	k6 = kX + k5 + k5<<(uint(l)%64)&G*(kX&H)
	k7 = base.I64_rotl(k6^kP, aH)
	tL = k7 + kW + kW<<(uint(l)%64)&G*(k7&H)
	*(*int64)(unsafe.Add(a, uint32(U))) = tL
	k8 = base.I64_rotl(tL^kX, aI)
	*(*int64)(unsafe.Add(a, uint32(qo))) = k8
	tM = k8 + k6 + k6<<(uint(l)%64)&G*(k8&H)
	*(*int64)(unsafe.Add(a, uint32(qB))) = tM
	*(*int64)(unsafe.Add(a, uint32(qq))) = base.I64_rotl(k7^tM, l)
	k9 = kG + kD + kD<<(uint(l)%64)&G*(kG&H)
	la = base.I64_rotl(k5^k2, l)
	lb = la + kM + kM<<(uint(l)%64)&G*(la&H)
	lc = base.I64_rotl(kV^kS, aI)
	ld = base.I64_rotl(lb^lc, aG)
	le = k9 + ld + ld<<(uint(l)%64)&G*(k9&H)
	lf = base.I64_rotl(le^la, aH)
	tN = lf + lb + lb<<(uint(l)%64)&G*(lf&H)
	lg = base.I64_rotl(tN^ld, aI)
	*(*int64)(unsafe.Add(a, uint32(qv))) = lg
	*(*int64)(unsafe.Add(a, uint32(qr))) = tN
	tO = lg + le + le<<(uint(l)%64)&G*(lg&H)
	*(*int64)(unsafe.Add(a, uint32(qp))) = tO
	*(*int64)(unsafe.Add(a, uint32(qx))) = base.I64_rotl(tO^lf, l)
	lh = base.I64_rotl(k9^kE, l)
	li = lh + k3 + k3<<(uint(l)%64)&G*(lh&H)
	lj = base.I64_rotl(li^kN, aG)
	lk = lc + kT + kT<<(uint(l)%64)&G*(lc&H)
	ll = lj + lk + lk<<(uint(l)%64)&G*(lj&H)
	lm = base.I64_rotl(ll^lh, aH)
	tP = lm + li + li<<(uint(l)%64)&G*(lm&H)
	ln = base.I64_rotl(tP^lj, aI)
	*(*int64)(unsafe.Add(a, uint32(qs))) = ln
	*(*int64)(unsafe.Add(a, uint32(qz))) = tP
	tQ = ln + ll + ll<<(uint(l)%64)&G*(ln&H)
	*(*int64)(unsafe.Add(a, uint32(qw))) = tQ
	*(*int64)(unsafe.Add(a, uint32(qm))) = base.I64_rotl(tQ^lm, l)
	lo = base.I64_rotl(lk^kU, l)
	lp = kF + lo + lo<<(uint(l)%64)&G*(kF&H)
	lq = base.I64_rotl(lp^k4, aG)
	lr = lq + kO + kO<<(uint(l)%64)&G*(lq&H)
	ls = base.I64_rotl(lr^lo, aH)
	tR = ls + lp + lp<<(uint(l)%64)&G*(ls&H)
	lt = base.I64_rotl(tR^lq, aI)
	*(*int64)(unsafe.Add(a, uint32(qA))) = lt
	*(*int64)(unsafe.Add(a, uint32(qn))) = tR
	tS = lr + lt + lr<<(uint(l)%64)&G*(lt&H)
	*(*int64)(unsafe.Add(a, uint32(qt))) = tS
	*(*int64)(unsafe.Add(a, uint32(qu))) = base.I64_rotl(ls^tS, l)
	qC = cg + 16
	if qC != qy {
		cg = qC
		goto aC
	}
	base.MemoryCopy(m, cd, X, int32(1024))
	bD = -1024
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + cd
	ch = 1024
	qD = bE + ch
	yw = *(*int64)(unsafe.Add(a, uint32(qD)))
	bF = X + ch + bD
	yx = *(*int64)(unsafe.Add(a, uint32(bF+ch)))
	*(*int64)(unsafe.Add(a, uint32(qD))) = yw ^ yx
	qE = 1032
	qF = bE + qE
	yy = *(*int64)(unsafe.Add(a, uint32(qF)))
	yz = *(*int64)(unsafe.Add(a, uint32(bF+qE)))
	*(*int64)(unsafe.Add(a, uint32(qF))) = yy ^ yz
	qG = 1040
	qH = bE + qG
	yA = *(*int64)(unsafe.Add(a, uint32(qH)))
	yB = *(*int64)(unsafe.Add(a, uint32(bF+qG)))
	*(*int64)(unsafe.Add(a, uint32(qH))) = yA ^ yB
	qI = 1048
	qJ = bE + qI
	yC = *(*int64)(unsafe.Add(a, uint32(qJ)))
	yD = *(*int64)(unsafe.Add(a, uint32(bF+qI)))
	*(*int64)(unsafe.Add(a, uint32(qJ))) = yC ^ yD
	qK = bD + 32
	if qK != 0 {
		bD = qK
		goto aD
	}
	m.G0 = X + 2048
	qL = 1
	qM = ab + qL
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(qM) < uint32(qN) {
		ab = qM
		bj = qN
		nY = bk + qL
		b1 = b1 + 1024
		bI = tj
		goto an
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = wa
	goto W
al:
	nW = -1
	goto am
ao:
	bk = nZ - n0
	goto ap
p:
	n1 = ab & 127
	if n1 == 0 {
		goto aE
	}
	ti = bI
aF:
	tj = ti
	pI = I + 2048 + n1<<3
	goto as
aq:
	if base.B2i32(aK == cn)&base.B2i32(uint64(Y) < 2) == 0 {
		goto ar
	}
	goto p
aE:
	sf = bI + 1
	*(*int64)(unsafe.Add(a, uint32(I)+1072)) = sf
	b2 = 1024
	n2 = 2048
	aQ = I + n2
	v3 = m.G0
	ac = v3 - n2
	m.G0 = ac
	base.MemoryCopy(m, ac+b2, I+b2, b2)
	bl = -1024
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 1024
	n3 = ac + b3
	bm = n3 + bl
	n4 = bm + b3
	xl = *(*int64)(unsafe.Add(a, uint32(n4)))
	bn = I + bl
	xm = *(*int64)(unsafe.Add(a, uint32(bn+b3)))
	*(*int64)(unsafe.Add(a, uint32(n4))) = xl ^ xm
	n5 = 1032
	n6 = bm + n5
	xn = *(*int64)(unsafe.Add(a, uint32(n6)))
	xo = *(*int64)(unsafe.Add(a, uint32(bn+n5)))
	*(*int64)(unsafe.Add(a, uint32(n6))) = xn ^ xo
	n7 = 1040
	n8 = bm + n7
	xp = *(*int64)(unsafe.Add(a, uint32(n8)))
	xq = *(*int64)(unsafe.Add(a, uint32(bn+n7)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = xp ^ xq
	n9 = 1048
	oa = bm + n9
	xr = *(*int64)(unsafe.Add(a, uint32(oa)))
	xs = *(*int64)(unsafe.Add(a, uint32(bn+n9)))
	*(*int64)(unsafe.Add(a, uint32(oa))) = xr ^ xs
	ob = bl + 32
	if ob != 0 {
		bl = ob
		goto aG
	}
	base.MemoryCopy(m, ac, n3, int32(1024))
	b4 = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 1024
	P = ac + oc + b4
	od = P + 56
	f2 = *(*int64)(unsafe.Add(a, uint32(od)))
	oe = P + 24
	sg = *(*int64)(unsafe.Add(a, uint32(oe)))
	g = 1
	w = 8589934590
	x = 4294967295
	f3 = f2 + sg + sg<<(uint(g)%64)&w*(f2&x)
	of = P + 120
	xt = *(*int64)(unsafe.Add(a, uint32(of)))
	ar = 32
	f4 = base.I64_rotl(f3^xt, ar)
	og = P + 88
	sh = *(*int64)(unsafe.Add(a, uint32(og)))
	f5 = f4 + sh + sh<<(uint(g)%64)&w*(f4&x)
	as = 40
	f6 = base.I64_rotl(f5^f2, as)
	f7 = f6 + f3 + f3<<(uint(g)%64)&w*(f6&x)
	at = 48
	f8 = base.I64_rotl(f7^f4, at)
	oh = P + 40
	f9 = *(*int64)(unsafe.Add(a, uint32(oh)))
	oi = P + 8
	si = *(*int64)(unsafe.Add(a, uint32(oi)))
	ga = f9 + si + si<<(uint(g)%64)&w*(f9&x)
	oj = P + 104
	xu = *(*int64)(unsafe.Add(a, uint32(oj)))
	gb = base.I64_rotl(ga^xu, ar)
	ok = P + 72
	sj = *(*int64)(unsafe.Add(a, uint32(ok)))
	gc = gb + sj + sj<<(uint(g)%64)&w*(gb&x)
	gd = base.I64_rotl(gc^f9, as)
	ge = gd + ga + ga<<(uint(g)%64)&w*(gd&x)
	gf = base.I64_rotl(ge^gb, at)
	gg = gf + gc + gc<<(uint(g)%64)&w*(gf&x)
	gh = base.I64_rotl(gg^gd, g)
	ol = P + 32
	gi = *(*int64)(unsafe.Add(a, uint32(ol)))
	sk = *(*int64)(unsafe.Add(a, uint32(P)))
	gj = gi + sk + sk<<(uint(g)%64)&w*(gi&x)
	om = P + 96
	xv = *(*int64)(unsafe.Add(a, uint32(om)))
	gk = base.I64_rotl(gj^xv, ar)
	on = P - -64
	sl = *(*int64)(unsafe.Add(a, uint32(on)))
	gl = gk + sl + sl<<(uint(g)%64)&w*(gk&x)
	gm = base.I64_rotl(gl^gi, as)
	gn = gm + gj + gj<<(uint(g)%64)&w*(gm&x)
	gp = gh + gn + gn<<(uint(g)%64)&w*(gh&x)
	gq = base.I64_rotl(f8^gp, ar)
	oo = P + 48
	gr = *(*int64)(unsafe.Add(a, uint32(oo)))
	op = P + 16
	sm = *(*int64)(unsafe.Add(a, uint32(op)))
	gs = gr + sm + sm<<(uint(g)%64)&w*(gr&x)
	oq = P + 112
	xw = *(*int64)(unsafe.Add(a, uint32(oq)))
	gt = base.I64_rotl(gs^xw, ar)
	or = P + 80
	sn = *(*int64)(unsafe.Add(a, uint32(or)))
	gu = gt + sn + sn<<(uint(g)%64)&w*(gt&x)
	gv = base.I64_rotl(gu^gr, as)
	gw = gv + gs + gs<<(uint(g)%64)&w*(gv&x)
	gx = base.I64_rotl(gw^gt, at)
	gy = gx + gu + gu<<(uint(g)%64)&w*(gx&x)
	gz = gq + gy + gy<<(uint(g)%64)&w*(gq&x)
	gA = base.I64_rotl(gz^gh, as)
	so = gA + gp + gp<<(uint(g)%64)&w*(gA&x)
	*(*int64)(unsafe.Add(a, uint32(P))) = so
	gB = base.I64_rotl(so^gq, at)
	*(*int64)(unsafe.Add(a, uint32(of))) = gB
	sp = gB + gz + gz<<(uint(g)%64)&w*(gB&x)
	*(*int64)(unsafe.Add(a, uint32(or))) = sp
	*(*int64)(unsafe.Add(a, uint32(oh))) = base.I64_rotl(gA^sp, g)
	gC = f8 + f5 + f5<<(uint(g)%64)&w*(f8&x)
	gD = base.I64_rotl(gy^gv, g)
	gE = gD + ge + ge<<(uint(g)%64)&w*(gD&x)
	gF = base.I64_rotl(gn^gk, at)
	gG = base.I64_rotl(gE^gF, ar)
	gH = gC + gG + gG<<(uint(g)%64)&w*(gC&x)
	gI = base.I64_rotl(gH^gD, as)
	sq = gI + gE + gE<<(uint(g)%64)&w*(gI&x)
	gJ = base.I64_rotl(sq^gG, at)
	*(*int64)(unsafe.Add(a, uint32(om))) = gJ
	*(*int64)(unsafe.Add(a, uint32(oi))) = sq
	sr = gJ + gH + gH<<(uint(g)%64)&w*(gJ&x)
	*(*int64)(unsafe.Add(a, uint32(og))) = sr
	*(*int64)(unsafe.Add(a, uint32(oo))) = base.I64_rotl(sr^gI, g)
	gK = base.I64_rotl(gC^f6, g)
	gL = gK + gw + gw<<(uint(g)%64)&w*(gK&x)
	gM = base.I64_rotl(gL^gf, ar)
	gN = gF + gl + gl<<(uint(g)%64)&w*(gF&x)
	gO = gM + gN + gN<<(uint(g)%64)&w*(gM&x)
	gP = base.I64_rotl(gO^gK, as)
	ss = gP + gL + gL<<(uint(g)%64)&w*(gP&x)
	gQ = base.I64_rotl(ss^gM, at)
	*(*int64)(unsafe.Add(a, uint32(oj))) = gQ
	*(*int64)(unsafe.Add(a, uint32(op))) = ss
	st = gQ + gO + gO<<(uint(g)%64)&w*(gQ&x)
	*(*int64)(unsafe.Add(a, uint32(on))) = st
	*(*int64)(unsafe.Add(a, uint32(od))) = base.I64_rotl(st^gP, g)
	gR = base.I64_rotl(gN^gm, g)
	gS = f7 + gR + gR<<(uint(g)%64)&w*(f7&x)
	gT = base.I64_rotl(gS^gx, ar)
	gU = gT + gg + gg<<(uint(g)%64)&w*(gT&x)
	gV = base.I64_rotl(gU^gR, as)
	su = gV + gS + gS<<(uint(g)%64)&w*(gV&x)
	gW = base.I64_rotl(su^gT, at)
	*(*int64)(unsafe.Add(a, uint32(oq))) = gW
	*(*int64)(unsafe.Add(a, uint32(oe))) = su
	sv = gU + gW + gU<<(uint(g)%64)&w*(gW&x)
	*(*int64)(unsafe.Add(a, uint32(ok))) = sv
	*(*int64)(unsafe.Add(a, uint32(ol))) = base.I64_rotl(gV^sv, g)
	os = b4 + 128
	if os != oc {
		b4 = os
		goto aH
	}
	b5 = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ac + 1024 + b5
	ot = Q + 392
	gX = *(*int64)(unsafe.Add(a, uint32(ot)))
	ou = Q + 136
	sw = *(*int64)(unsafe.Add(a, uint32(ou)))
	h = 1
	y = 8589934590
	z = 4294967295
	gY = gX + sw + sw<<(uint(h)%64)&y*(gX&z)
	ov = Q + 904
	xx = *(*int64)(unsafe.Add(a, uint32(ov)))
	au = 32
	gZ = base.I64_rotl(gY^xx, au)
	ow = Q + 648
	sx = *(*int64)(unsafe.Add(a, uint32(ow)))
	g0 = gZ + sx + sx<<(uint(h)%64)&y*(gZ&z)
	av = 40
	g1 = base.I64_rotl(g0^gX, av)
	g2 = g1 + gY + gY<<(uint(h)%64)&y*(g1&z)
	aw = 48
	g3 = base.I64_rotl(g2^gZ, aw)
	ox = Q + 264
	g4 = *(*int64)(unsafe.Add(a, uint32(ox)))
	oy = Q + 8
	sy = *(*int64)(unsafe.Add(a, uint32(oy)))
	g5 = g4 + sy + sy<<(uint(h)%64)&y*(g4&z)
	oz = Q + 776
	xy = *(*int64)(unsafe.Add(a, uint32(oz)))
	g6 = base.I64_rotl(g5^xy, au)
	oA = Q + 520
	sz = *(*int64)(unsafe.Add(a, uint32(oA)))
	g7 = g6 + sz + sz<<(uint(h)%64)&y*(g6&z)
	g8 = base.I64_rotl(g7^g4, av)
	g9 = g8 + g5 + g5<<(uint(h)%64)&y*(g8&z)
	ha = base.I64_rotl(g9^g6, aw)
	hb = ha + g7 + g7<<(uint(h)%64)&y*(ha&z)
	hc = base.I64_rotl(hb^g8, h)
	oB = Q + 256
	hd = *(*int64)(unsafe.Add(a, uint32(oB)))
	sA = *(*int64)(unsafe.Add(a, uint32(Q)))
	he = hd + sA + sA<<(uint(h)%64)&y*(hd&z)
	oC = Q + 768
	xz = *(*int64)(unsafe.Add(a, uint32(oC)))
	hf = base.I64_rotl(he^xz, au)
	oD = Q + 512
	sB = *(*int64)(unsafe.Add(a, uint32(oD)))
	hg = hf + sB + sB<<(uint(h)%64)&y*(hf&z)
	hh = base.I64_rotl(hg^hd, av)
	hi = hh + he + he<<(uint(h)%64)&y*(hh&z)
	hj = hc + hi + hi<<(uint(h)%64)&y*(hc&z)
	hk = base.I64_rotl(g3^hj, au)
	oE = Q + 384
	hl = *(*int64)(unsafe.Add(a, uint32(oE)))
	oF = 128
	oG = Q + oF
	sC = *(*int64)(unsafe.Add(a, uint32(oG)))
	hm = hl + sC + sC<<(uint(h)%64)&y*(hl&z)
	oH = Q + 896
	xA = *(*int64)(unsafe.Add(a, uint32(oH)))
	hn = base.I64_rotl(hm^xA, au)
	oI = Q + 640
	sD = *(*int64)(unsafe.Add(a, uint32(oI)))
	ho = hn + sD + sD<<(uint(h)%64)&y*(hn&z)
	hp = base.I64_rotl(ho^hl, av)
	hq = hp + hm + hm<<(uint(h)%64)&y*(hp&z)
	hr = base.I64_rotl(hq^hn, aw)
	hs = hr + ho + ho<<(uint(h)%64)&y*(hr&z)
	ht = hk + hs + hs<<(uint(h)%64)&y*(hk&z)
	hu = base.I64_rotl(ht^hc, av)
	sE = hu + hj + hj<<(uint(h)%64)&y*(hu&z)
	*(*int64)(unsafe.Add(a, uint32(Q))) = sE
	hv = base.I64_rotl(sE^hk, aw)
	*(*int64)(unsafe.Add(a, uint32(ov))) = hv
	sF = hv + ht + ht<<(uint(h)%64)&y*(hv&z)
	*(*int64)(unsafe.Add(a, uint32(oI))) = sF
	*(*int64)(unsafe.Add(a, uint32(ox))) = base.I64_rotl(hu^sF, h)
	hw = g3 + g0 + g0<<(uint(h)%64)&y*(g3&z)
	hx = base.I64_rotl(hs^hp, h)
	hy = hx + g9 + g9<<(uint(h)%64)&y*(hx&z)
	hz = base.I64_rotl(hi^hf, aw)
	hA = base.I64_rotl(hy^hz, au)
	hB = hw + hA + hA<<(uint(h)%64)&y*(hw&z)
	hC = base.I64_rotl(hB^hx, av)
	sG = hC + hy + hy<<(uint(h)%64)&y*(hC&z)
	hD = base.I64_rotl(sG^hA, aw)
	*(*int64)(unsafe.Add(a, uint32(oC))) = hD
	*(*int64)(unsafe.Add(a, uint32(oy))) = sG
	sH = hD + hB + hB<<(uint(h)%64)&y*(hD&z)
	*(*int64)(unsafe.Add(a, uint32(ow))) = sH
	*(*int64)(unsafe.Add(a, uint32(oE))) = base.I64_rotl(sH^hC, h)
	hE = base.I64_rotl(hw^g1, h)
	hF = hE + hq + hq<<(uint(h)%64)&y*(hE&z)
	hG = base.I64_rotl(hF^ha, au)
	hH = hz + hg + hg<<(uint(h)%64)&y*(hz&z)
	hI = hG + hH + hH<<(uint(h)%64)&y*(hG&z)
	hJ = base.I64_rotl(hI^hE, av)
	sI = hJ + hF + hF<<(uint(h)%64)&y*(hJ&z)
	hK = base.I64_rotl(sI^hG, aw)
	*(*int64)(unsafe.Add(a, uint32(oz))) = hK
	*(*int64)(unsafe.Add(a, uint32(oG))) = sI
	sJ = hK + hI + hI<<(uint(h)%64)&y*(hK&z)
	*(*int64)(unsafe.Add(a, uint32(oD))) = sJ
	*(*int64)(unsafe.Add(a, uint32(ot))) = base.I64_rotl(sJ^hJ, h)
	hL = base.I64_rotl(hH^hh, h)
	hM = g2 + hL + hL<<(uint(h)%64)&y*(g2&z)
	hN = base.I64_rotl(hM^hr, au)
	hO = hN + hb + hb<<(uint(h)%64)&y*(hN&z)
	hP = base.I64_rotl(hO^hL, av)
	sK = hP + hM + hM<<(uint(h)%64)&y*(hP&z)
	hQ = base.I64_rotl(sK^hN, aw)
	*(*int64)(unsafe.Add(a, uint32(oH))) = hQ
	*(*int64)(unsafe.Add(a, uint32(ou))) = sK
	sL = hO + hQ + hO<<(uint(h)%64)&y*(hQ&z)
	*(*int64)(unsafe.Add(a, uint32(oA))) = sL
	*(*int64)(unsafe.Add(a, uint32(oB))) = base.I64_rotl(hP^sL, h)
	oJ = b5 + 16
	if oJ != oF {
		b5 = oJ
		goto aI
	}
	base.MemoryCopy(m, aQ, ac, int32(1024))
	bo = -1024
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = bo + aQ
	b6 = 1024
	oK = bp + b6
	xB = *(*int64)(unsafe.Add(a, uint32(oK)))
	bq = ac + b6 + bo
	xC = *(*int64)(unsafe.Add(a, uint32(bq+b6)))
	*(*int64)(unsafe.Add(a, uint32(oK))) = xB ^ xC
	oL = 1032
	oM = bp + oL
	xD = *(*int64)(unsafe.Add(a, uint32(oM)))
	xE = *(*int64)(unsafe.Add(a, uint32(bq+oL)))
	*(*int64)(unsafe.Add(a, uint32(oM))) = xD ^ xE
	oN = 1040
	oO = bp + oN
	xF = *(*int64)(unsafe.Add(a, uint32(oO)))
	xG = *(*int64)(unsafe.Add(a, uint32(bq+oN)))
	*(*int64)(unsafe.Add(a, uint32(oO))) = xF ^ xG
	oP = 1048
	oQ = bp + oP
	xH = *(*int64)(unsafe.Add(a, uint32(oQ)))
	xI = *(*int64)(unsafe.Add(a, uint32(bq+oP)))
	*(*int64)(unsafe.Add(a, uint32(oQ))) = xH ^ xI
	oR = bo + 32
	if oR != 0 {
		bo = oR
		goto aJ
	}
	m.G0 = ac + 2048
	v4 = m.G0
	ad = v4 - 2048
	m.G0 = ad
	oS = 1024
	base.MemoryCopy(m, ad+oS, aQ, oS)
	br = -1024
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 1024
	oT = ad + b7
	bs = oT + br
	oU = bs + b7
	xJ = *(*int64)(unsafe.Add(a, uint32(oU)))
	bt = I + br
	xK = *(*int64)(unsafe.Add(a, uint32(bt+b7)))
	*(*int64)(unsafe.Add(a, uint32(oU))) = xJ ^ xK
	oV = 1032
	oW = bs + oV
	xL = *(*int64)(unsafe.Add(a, uint32(oW)))
	xM = *(*int64)(unsafe.Add(a, uint32(bt+oV)))
	*(*int64)(unsafe.Add(a, uint32(oW))) = xL ^ xM
	oX = 1040
	oY = bs + oX
	xN = *(*int64)(unsafe.Add(a, uint32(oY)))
	xO = *(*int64)(unsafe.Add(a, uint32(bt+oX)))
	*(*int64)(unsafe.Add(a, uint32(oY))) = xN ^ xO
	oZ = 1048
	o0 = bs + oZ
	xP = *(*int64)(unsafe.Add(a, uint32(o0)))
	xQ = *(*int64)(unsafe.Add(a, uint32(bt+oZ)))
	*(*int64)(unsafe.Add(a, uint32(o0))) = xP ^ xQ
	o1 = br + 32
	if o1 != 0 {
		br = o1
		goto aK
	}
	base.MemoryCopy(m, ad, oT, int32(1024))
	b8 = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = 1024
	R = ad + o2 + b8
	o3 = R + 56
	hR = *(*int64)(unsafe.Add(a, uint32(o3)))
	o4 = R + 24
	sM = *(*int64)(unsafe.Add(a, uint32(o4)))
	i = 1
	A = 8589934590
	B = 4294967295
	hS = hR + sM + sM<<(uint(i)%64)&A*(hR&B)
	o5 = R + 120
	xR = *(*int64)(unsafe.Add(a, uint32(o5)))
	ax = 32
	hT = base.I64_rotl(hS^xR, ax)
	o6 = R + 88
	sN = *(*int64)(unsafe.Add(a, uint32(o6)))
	hU = hT + sN + sN<<(uint(i)%64)&A*(hT&B)
	ay = 40
	hV = base.I64_rotl(hU^hR, ay)
	hW = hV + hS + hS<<(uint(i)%64)&A*(hV&B)
	az = 48
	hX = base.I64_rotl(hW^hT, az)
	o7 = R + 40
	hY = *(*int64)(unsafe.Add(a, uint32(o7)))
	o8 = R + 8
	sO = *(*int64)(unsafe.Add(a, uint32(o8)))
	hZ = hY + sO + sO<<(uint(i)%64)&A*(hY&B)
	o9 = R + 104
	xS = *(*int64)(unsafe.Add(a, uint32(o9)))
	h0 = base.I64_rotl(hZ^xS, ax)
	pa = R + 72
	sP = *(*int64)(unsafe.Add(a, uint32(pa)))
	h1 = h0 + sP + sP<<(uint(i)%64)&A*(h0&B)
	h2 = base.I64_rotl(h1^hY, ay)
	h3 = h2 + hZ + hZ<<(uint(i)%64)&A*(h2&B)
	h4 = base.I64_rotl(h3^h0, az)
	h5 = h4 + h1 + h1<<(uint(i)%64)&A*(h4&B)
	h6 = base.I64_rotl(h5^h2, i)
	pb = R + 32
	h7 = *(*int64)(unsafe.Add(a, uint32(pb)))
	sQ = *(*int64)(unsafe.Add(a, uint32(R)))
	h8 = h7 + sQ + sQ<<(uint(i)%64)&A*(h7&B)
	pc = R + 96
	xT = *(*int64)(unsafe.Add(a, uint32(pc)))
	h9 = base.I64_rotl(h8^xT, ax)
	pd = R - -64
	sR = *(*int64)(unsafe.Add(a, uint32(pd)))
	ia = h9 + sR + sR<<(uint(i)%64)&A*(h9&B)
	ib = base.I64_rotl(ia^h7, ay)
	ic = ib + h8 + h8<<(uint(i)%64)&A*(ib&B)
	id = h6 + ic + ic<<(uint(i)%64)&A*(h6&B)
	ie = base.I64_rotl(hX^id, ax)
	pe = R + 48
	ig = *(*int64)(unsafe.Add(a, uint32(pe)))
	pf = R + 16
	sS = *(*int64)(unsafe.Add(a, uint32(pf)))
	ih = ig + sS + sS<<(uint(i)%64)&A*(ig&B)
	pg = R + 112
	xU = *(*int64)(unsafe.Add(a, uint32(pg)))
	ii = base.I64_rotl(ih^xU, ax)
	ph = R + 80
	sT = *(*int64)(unsafe.Add(a, uint32(ph)))
	ij = ii + sT + sT<<(uint(i)%64)&A*(ii&B)
	ik = base.I64_rotl(ij^ig, ay)
	il = ik + ih + ih<<(uint(i)%64)&A*(ik&B)
	im = base.I64_rotl(il^ii, az)
	in = im + ij + ij<<(uint(i)%64)&A*(im&B)
	io = ie + in + in<<(uint(i)%64)&A*(ie&B)
	ip = base.I64_rotl(io^h6, ay)
	sU = ip + id + id<<(uint(i)%64)&A*(ip&B)
	*(*int64)(unsafe.Add(a, uint32(R))) = sU
	iq = base.I64_rotl(sU^ie, az)
	*(*int64)(unsafe.Add(a, uint32(o5))) = iq
	sV = iq + io + io<<(uint(i)%64)&A*(iq&B)
	*(*int64)(unsafe.Add(a, uint32(ph))) = sV
	*(*int64)(unsafe.Add(a, uint32(o7))) = base.I64_rotl(ip^sV, i)
	ir = hX + hU + hU<<(uint(i)%64)&A*(hX&B)
	is = base.I64_rotl(in^ik, i)
	it = is + h3 + h3<<(uint(i)%64)&A*(is&B)
	iu = base.I64_rotl(ic^h9, az)
	iv = base.I64_rotl(it^iu, ax)
	iw = ir + iv + iv<<(uint(i)%64)&A*(ir&B)
	ix = base.I64_rotl(iw^is, ay)
	sW = ix + it + it<<(uint(i)%64)&A*(ix&B)
	iy = base.I64_rotl(sW^iv, az)
	*(*int64)(unsafe.Add(a, uint32(pc))) = iy
	*(*int64)(unsafe.Add(a, uint32(o8))) = sW
	sX = iy + iw + iw<<(uint(i)%64)&A*(iy&B)
	*(*int64)(unsafe.Add(a, uint32(o6))) = sX
	*(*int64)(unsafe.Add(a, uint32(pe))) = base.I64_rotl(sX^ix, i)
	iz = base.I64_rotl(ir^hV, i)
	iA = iz + il + il<<(uint(i)%64)&A*(iz&B)
	iB = base.I64_rotl(iA^h4, ax)
	iC = iu + ia + ia<<(uint(i)%64)&A*(iu&B)
	iD = iB + iC + iC<<(uint(i)%64)&A*(iB&B)
	iE = base.I64_rotl(iD^iz, ay)
	sY = iE + iA + iA<<(uint(i)%64)&A*(iE&B)
	iF = base.I64_rotl(sY^iB, az)
	*(*int64)(unsafe.Add(a, uint32(o9))) = iF
	*(*int64)(unsafe.Add(a, uint32(pf))) = sY
	sZ = iF + iD + iD<<(uint(i)%64)&A*(iF&B)
	*(*int64)(unsafe.Add(a, uint32(pd))) = sZ
	*(*int64)(unsafe.Add(a, uint32(o3))) = base.I64_rotl(sZ^iE, i)
	iG = base.I64_rotl(iC^ib, i)
	iH = hW + iG + iG<<(uint(i)%64)&A*(hW&B)
	iI = base.I64_rotl(iH^im, ax)
	iJ = iI + h5 + h5<<(uint(i)%64)&A*(iI&B)
	iK = base.I64_rotl(iJ^iG, ay)
	s0 = iK + iH + iH<<(uint(i)%64)&A*(iK&B)
	iL = base.I64_rotl(s0^iI, az)
	*(*int64)(unsafe.Add(a, uint32(pg))) = iL
	*(*int64)(unsafe.Add(a, uint32(o4))) = s0
	s1 = iJ + iL + iJ<<(uint(i)%64)&A*(iL&B)
	*(*int64)(unsafe.Add(a, uint32(pa))) = s1
	*(*int64)(unsafe.Add(a, uint32(pb))) = base.I64_rotl(iK^s1, i)
	pi = b8 + 128
	if pi != o2 {
		b8 = pi
		goto aL
	}
	b9 = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = ad + 1024 + b9
	pj = S + 392
	iM = *(*int64)(unsafe.Add(a, uint32(pj)))
	pk = S + 136
	s2 = *(*int64)(unsafe.Add(a, uint32(pk)))
	j = 1
	C = 8589934590
	D = 4294967295
	iN = iM + s2 + s2<<(uint(j)%64)&C*(iM&D)
	pl = S + 904
	xV = *(*int64)(unsafe.Add(a, uint32(pl)))
	aA = 32
	iO = base.I64_rotl(iN^xV, aA)
	pm = S + 648
	s3 = *(*int64)(unsafe.Add(a, uint32(pm)))
	iP = iO + s3 + s3<<(uint(j)%64)&C*(iO&D)
	aB = 40
	iQ = base.I64_rotl(iP^iM, aB)
	iR = iQ + iN + iN<<(uint(j)%64)&C*(iQ&D)
	aC = 48
	iS = base.I64_rotl(iR^iO, aC)
	pn = S + 264
	iT = *(*int64)(unsafe.Add(a, uint32(pn)))
	po = S + 8
	s4 = *(*int64)(unsafe.Add(a, uint32(po)))
	iU = iT + s4 + s4<<(uint(j)%64)&C*(iT&D)
	pp = S + 776
	xW = *(*int64)(unsafe.Add(a, uint32(pp)))
	iV = base.I64_rotl(iU^xW, aA)
	pq = S + 520
	s5 = *(*int64)(unsafe.Add(a, uint32(pq)))
	iW = iV + s5 + s5<<(uint(j)%64)&C*(iV&D)
	iX = base.I64_rotl(iW^iT, aB)
	iY = iX + iU + iU<<(uint(j)%64)&C*(iX&D)
	iZ = base.I64_rotl(iY^iV, aC)
	i0 = iZ + iW + iW<<(uint(j)%64)&C*(iZ&D)
	i1 = base.I64_rotl(i0^iX, j)
	pr = S + 256
	i2 = *(*int64)(unsafe.Add(a, uint32(pr)))
	s6 = *(*int64)(unsafe.Add(a, uint32(S)))
	i3 = i2 + s6 + s6<<(uint(j)%64)&C*(i2&D)
	ps = S + 768
	xX = *(*int64)(unsafe.Add(a, uint32(ps)))
	i4 = base.I64_rotl(i3^xX, aA)
	pt = S + 512
	s7 = *(*int64)(unsafe.Add(a, uint32(pt)))
	i5 = i4 + s7 + s7<<(uint(j)%64)&C*(i4&D)
	i6 = base.I64_rotl(i5^i2, aB)
	i7 = i6 + i3 + i3<<(uint(j)%64)&C*(i6&D)
	i8 = i1 + i7 + i7<<(uint(j)%64)&C*(i1&D)
	i9 = base.I64_rotl(iS^i8, aA)
	pu = S + 384
	ja = *(*int64)(unsafe.Add(a, uint32(pu)))
	pv = 128
	pw = S + pv
	s8 = *(*int64)(unsafe.Add(a, uint32(pw)))
	jb = ja + s8 + s8<<(uint(j)%64)&C*(ja&D)
	px = S + 896
	xY = *(*int64)(unsafe.Add(a, uint32(px)))
	jc = base.I64_rotl(jb^xY, aA)
	py = S + 640
	s9 = *(*int64)(unsafe.Add(a, uint32(py)))
	jd = jc + s9 + s9<<(uint(j)%64)&C*(jc&D)
	je = base.I64_rotl(jd^ja, aB)
	jf = je + jb + jb<<(uint(j)%64)&C*(je&D)
	jg = base.I64_rotl(jf^jc, aC)
	jh = jg + jd + jd<<(uint(j)%64)&C*(jg&D)
	ji = i9 + jh + jh<<(uint(j)%64)&C*(i9&D)
	jj = base.I64_rotl(ji^i1, aB)
	ta = jj + i8 + i8<<(uint(j)%64)&C*(jj&D)
	*(*int64)(unsafe.Add(a, uint32(S))) = ta
	jk = base.I64_rotl(ta^i9, aC)
	*(*int64)(unsafe.Add(a, uint32(pl))) = jk
	tb = jk + ji + ji<<(uint(j)%64)&C*(jk&D)
	*(*int64)(unsafe.Add(a, uint32(py))) = tb
	*(*int64)(unsafe.Add(a, uint32(pn))) = base.I64_rotl(jj^tb, j)
	jl = iS + iP + iP<<(uint(j)%64)&C*(iS&D)
	jm = base.I64_rotl(jh^je, j)
	jn = jm + iY + iY<<(uint(j)%64)&C*(jm&D)
	jo = base.I64_rotl(i7^i4, aC)
	jp = base.I64_rotl(jn^jo, aA)
	jq = jl + jp + jp<<(uint(j)%64)&C*(jl&D)
	jr = base.I64_rotl(jq^jm, aB)
	tc = jr + jn + jn<<(uint(j)%64)&C*(jr&D)
	js = base.I64_rotl(tc^jp, aC)
	*(*int64)(unsafe.Add(a, uint32(ps))) = js
	*(*int64)(unsafe.Add(a, uint32(po))) = tc
	td = js + jq + jq<<(uint(j)%64)&C*(js&D)
	*(*int64)(unsafe.Add(a, uint32(pm))) = td
	*(*int64)(unsafe.Add(a, uint32(pu))) = base.I64_rotl(td^jr, j)
	jt = base.I64_rotl(jl^iQ, j)
	ju = jt + jf + jf<<(uint(j)%64)&C*(jt&D)
	jv = base.I64_rotl(ju^iZ, aA)
	jw = jo + i5 + i5<<(uint(j)%64)&C*(jo&D)
	jx = jv + jw + jw<<(uint(j)%64)&C*(jv&D)
	jy = base.I64_rotl(jx^jt, aB)
	te = jy + ju + ju<<(uint(j)%64)&C*(jy&D)
	jz = base.I64_rotl(te^jv, aC)
	*(*int64)(unsafe.Add(a, uint32(pp))) = jz
	*(*int64)(unsafe.Add(a, uint32(pw))) = te
	tf = jz + jx + jx<<(uint(j)%64)&C*(jz&D)
	*(*int64)(unsafe.Add(a, uint32(pt))) = tf
	*(*int64)(unsafe.Add(a, uint32(pj))) = base.I64_rotl(tf^jy, j)
	jA = base.I64_rotl(jw^i6, j)
	jB = iR + jA + jA<<(uint(j)%64)&C*(iR&D)
	jC = base.I64_rotl(jB^jg, aA)
	jD = jC + i0 + i0<<(uint(j)%64)&C*(jC&D)
	jE = base.I64_rotl(jD^jA, aB)
	tg = jE + jB + jB<<(uint(j)%64)&C*(jE&D)
	jF = base.I64_rotl(tg^jC, aC)
	*(*int64)(unsafe.Add(a, uint32(px))) = jF
	*(*int64)(unsafe.Add(a, uint32(pk))) = tg
	th = jD + jF + jD<<(uint(j)%64)&C*(jF&D)
	*(*int64)(unsafe.Add(a, uint32(pq))) = th
	*(*int64)(unsafe.Add(a, uint32(pr))) = base.I64_rotl(jE^th, j)
	pz = b9 + 16
	if pz != pv {
		b9 = pz
		goto aM
	}
	base.MemoryCopy(m, aQ, ad, int32(1024))
	bu = -1024
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + aQ
	ca = 1024
	pA = bv + ca
	xZ = *(*int64)(unsafe.Add(a, uint32(pA)))
	bw = ad + ca + bu
	x0 = *(*int64)(unsafe.Add(a, uint32(bw+ca)))
	*(*int64)(unsafe.Add(a, uint32(pA))) = xZ ^ x0
	pB = 1032
	pC = bv + pB
	x1 = *(*int64)(unsafe.Add(a, uint32(pC)))
	x2 = *(*int64)(unsafe.Add(a, uint32(bw+pB)))
	*(*int64)(unsafe.Add(a, uint32(pC))) = x1 ^ x2
	pD = 1040
	pE = bv + pD
	x3 = *(*int64)(unsafe.Add(a, uint32(pE)))
	x4 = *(*int64)(unsafe.Add(a, uint32(bw+pD)))
	*(*int64)(unsafe.Add(a, uint32(pE))) = x3 ^ x4
	pF = 1048
	pG = bv + pF
	x5 = *(*int64)(unsafe.Add(a, uint32(pG)))
	x6 = *(*int64)(unsafe.Add(a, uint32(bw+pF)))
	*(*int64)(unsafe.Add(a, uint32(pG))) = x5 ^ x6
	pH = bu + 32
	if pH != 0 {
		bu = pH
		goto aN
	}
	m.G0 = ad + 2048
	ti = sf
	goto aF
at:
	bJ = aL
	goto au
av:
	if Y == 0 {
		goto aO
	}
	pJ = bj * l8
	if aL == bJ {
		goto aP
	}
	aN = pJ - base.B2i32(ab == 0)
	aT = 0
	goto d
aO:
	aN = ab - 1
	aT = 0
	goto d
aP:
	aN = ab + pJ - 1
	aT = 0
	goto d
aw:
	pK = ab + aP - 1
	goto ax
az:
	bA = -1024
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = bA + X
	pW = 1024
	pX = bB + pW
	yg = *(*int64)(unsafe.Add(a, uint32(pX)))
	bC = bA + cd
	yh = *(*int64)(unsafe.Add(a, uint32(bC+pW)))
	*(*int64)(unsafe.Add(a, uint32(pX))) = yg ^ yh
	pY = 1032
	pZ = bB + pY
	yi = *(*int64)(unsafe.Add(a, uint32(pZ)))
	yj = *(*int64)(unsafe.Add(a, uint32(bC+pY)))
	*(*int64)(unsafe.Add(a, uint32(pZ))) = yi ^ yj
	p0 = 1040
	p1 = bB + p0
	yk = *(*int64)(unsafe.Add(a, uint32(p1)))
	yl = *(*int64)(unsafe.Add(a, uint32(bC+p0)))
	*(*int64)(unsafe.Add(a, uint32(p1))) = yk ^ yl
	p2 = 1048
	p3 = bB + p2
	ym = *(*int64)(unsafe.Add(a, uint32(p3)))
	yn = *(*int64)(unsafe.Add(a, uint32(bC+p2)))
	*(*int64)(unsafe.Add(a, uint32(p3))) = ym ^ yn
	p4 = bA + 32
	if p4 != 0 {
		bA = p4
		goto aQ
	}
	goto aA
Y:
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	qP = wb << 10
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if wc != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn11765(m, qQ, qP, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	V = W
	goto c
aR:
	m.StepsLeft = b - 1
	Fn6443(m, qQ, qP, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	V = W
	goto c
Z:
	cl = qS<<11 + qR - 1024
	qV = 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qW = 1024
	aS = ae + qW + bG
	yF = *(*int64)(unsafe.Add(a, uint32(aS)))
	bH = bG + cl
	yG = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = yF ^ yG
	qX = 8
	qY = aS + qX
	yH = *(*int64)(unsafe.Add(a, uint32(qY)))
	yI = *(*int64)(unsafe.Add(a, uint32(bH+qX)))
	*(*int64)(unsafe.Add(a, uint32(qY))) = yH ^ yI
	qZ = 16
	q0 = aS + qZ
	yJ = *(*int64)(unsafe.Add(a, uint32(q0)))
	yK = *(*int64)(unsafe.Add(a, uint32(bH+qZ)))
	*(*int64)(unsafe.Add(a, uint32(q0))) = yJ ^ yK
	q1 = 24
	q2 = aS + q1
	yL = *(*int64)(unsafe.Add(a, uint32(q2)))
	yM = *(*int64)(unsafe.Add(a, uint32(bH+q1)))
	*(*int64)(unsafe.Add(a, uint32(q2))) = yL ^ yM
	q3 = bG + 32
	if q3 != qW {
		bG = q3
		goto aT
	}
	q4 = qV + 1
	if q4 != qU {
		cl = cl + qT
		qV = q4
		goto aS
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6443(m, q7, q6, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cJ, c, cK, cL, cM, be, cN, cO, cP, ah, bf, bg, cQ, bh, bi int32
	var cR, ai, bj, cS, r, cT, cU, cV, bk, cW, d, cX, cY, bl, cZ, e int32
	var s, c0, c1, bm, c2, c3, u, c4, c5, c6, bn, c7, c8, bo, c9, v int32
	var da, db, bp, dc, dd, de, df, bq, j, dg, aj, dh, di, n, br, ak int32
	var dj, dk, H, bs, dl, bt, al, dm, dn, am, do, dp, T, an, dq, dr int32
	var ds, dt, bu, du, dv, dw, w, dx, bv, ao, dy, dz, dA, I, ap, bw int32
	var aq, bx, ar, by, as, at, au, U, bz, av, aw, bA, V, dB, J, ax int32
	var dC, bB, W, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, bC, bD int32
	var bE, bF, bG, dO, dP, dQ, bH, dR, dS, dT, ay, dU, dV, o, bI, az int32
	var x, dW, bJ, aA, dX, dY, dZ, y, d0, d1, d2, d3, d4, d5, bK, d6 int32
	var aB, d7, d8, bL, d9, ea, X, aC, eb, ec, ed, ee, aD, ef, eg, eh int32
	var ei, ej, aE, bM, bN, aF, ek, el, em, en, K, bO, eo, bP, ep, aG int32
	var eq, er, L, es, et, bQ, eu, f, ev, ew, ex, bR, ey, ez, eA, bS int32
	var aH, eB, eC, bT, aI, eD, bU, eE, bV, eF, bW, eG, eH, eI, Y, eJ int32
	var eK, eL, bX, eM, z, aJ, aK, eN, eO, eP, bY, eQ, Z, eR, p, bZ int32
	var eS, b0, g, eT, h, aL, eU, b1, eV, l, eW, b2, eX, A, eY, b3 int32
	var eZ, e0, b4, e1, N, aa, e2, e3, e4, O, e5, P, B, b5, e6, aM int32
	var b6, b7, C, aN, e7, e8, e9, aO, aP, b8, aQ, fa, b9, fb, fc, fd int32
	var ca, cb, t, Q, ab, aR, fe, aS, ff, cc, fg, cd, aT, fh, D, ce int32
	var fi, aU, cf, cg, E, aV, fj, fk, fl, aW, aX, ch, aY, fm, ci, fn int32
	var fo, fp, cj, ck, fq, fr, cl, fs, cm, ft, aZ, fu, a0, a1, cn, co int32
	var fv, cp, fw, q, fx, fy, cq, fz, fA, cr, cs, fB, fC, ct, fD, ac int32
	var a2, fE, a3, fF, cu, fG, cv, a4, ad, fH, fI, fJ, fK, cw, cx, fL int32
	var fM, ae, fN, fO, a5, a6, a7, a8, af, a9, fP, ba, cy, cz, F, cA int32
	var cB, cC, fQ, fR, fS, fT, k, ag, i, cD, fU, fV, fW, fX, cE, fY int32
	var fZ, f0, f1, f2, f3, cF, f4, f5, f6, f7, f8, cG, f9, bb, cH, ga int32
	var gb, gc, R, gd, ge, gf, gg, gh, bc, bd, gi, gj, G, gk, cI int32
	var gl, gm int64
	_, _, _ = cT, f5, ge
	S = 0
	cJ = m.G0
	c = cJ - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = S
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 92
	m.StepsLeft = b - 1
	cL = Fn730(m, cK, 9027384, c+16)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != -1 {
		goto I
	}
	cI = c
J:
	m.G0 = cI + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	be = c + 100
	base.MemoryFill(m, be, int32(0), int32(60))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	cO = Fn11825(m, be, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		G = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bf == 10 {
		goto K
	}
	bh = ah
	bi = bf
L:
	if bi&255 == 1 {
		goto M
	}
	ai = 0
	m.StepsLeft = b - 1
	bj = Fn11840(m, bh, ai, ai, ai, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bj
	r = bj
N:
	if r != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cT = Fn11843(m, c+100)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cV != 0 {
		goto l
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn24281(m, bk, 2, 8404930, bk)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	G = c
h:
	m.StepsLeft = b - 1
	Fn11827(m, G+100)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cI = G
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	bh = bg + 8
	bi = cQ
	goto L
M:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	r = cR
	goto N
l:
	m.StepsLeft = b - 1
	d = Fn6604(m, 57167020)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if d != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	G = c
	goto h
O:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = m.G0
	e = cZ - 288
	m.G0 = e
	s = c + 100
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bm = Fn6819(m, c0, c1, 8702021)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bm == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn6818(m, c3, bm)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bn = Fn11822(m, c5, c6, 8502469)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bn != 0 {
		goto P
	}
	v = S
Q:
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	de = Fn6641(m, dd, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bq = de
S:
	if bq == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn6604(m, 57158600)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(cY)))
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	di = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	n = di
	br = S
	ak = dh
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto U
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dj&4 != 0 {
		goto V
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = dk
	bs = n + 24
W:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	bt = 0
	if base.B2i32(dl == bt)|base.B2i32(H == bt) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn6586(m, H+16)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if al != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8703986, e - -64)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
i:
	n = bs
	br = H
	ak = ak - 1
	goto T
b:
	m.G0 = e + 288
	if z != 0 {
		bc = d
		bd = c
		goto m
	}
	aJ = c + 52
	aK = 0
	m.StepsLeft = b - 1
	Fn7789(m, aJ, aK, aK, d, aK)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn7790(m, aJ, eO)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if bY == 0 {
		k = d
		ag = l1
		i = c
		cD = r
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = 0
	eR = m.G0
	p = eR - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	m.StepsLeft = b - 1
	bZ = Fn7791(m, eQ, aJ, bY, p+12)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b0 = 0
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(d == Z)|base.B2i32(bZ == b0)|base.B2i32(g == b0) != 0 {
		goto Y
	}
	eT = m.G0
	h = eT - 16
	m.G0 = h
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL
	if g == aL {
		goto Z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = eU
aa:
	if b1 <= 0 {
		a5 = d
		a6 = l1
		a7 = 1
		a8 = c
		af = p
		a9 = r
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	l = Fn7452(m, eV, 172, -1)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if l != -1 {
		goto ab
	}
	a0 = Z
ac:
	a1 = 0
	if a0 != 0 {
		goto ad
	}
	cn = g
ae:
	m.StepsLeft = b - 1
	co = Fn6599(m, cn, h+12, 57165836)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if co <= 0 {
		ae = a1
		goto j
	}
	cp = d + 24
	fw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fw != 0 {
		goto af
	}
ag:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	fJ = Fn7488(m, cp, 172, 16, fI, co)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto ah
	}
	cx = a1
ai:
	fL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn11763(m, fL, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ae = cx
j:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6280(m, fN, 3455)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	a5 = d
	a6 = l1
	a7 = ae
	a8 = c
	af = p
	a9 = r
o:
	m.G0 = h + 16
	fP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ba = a5
	cy = a6
	cz = a7
	F = a8
	cA = af
	cB = a9
	cC = fP
aj:
	m.StepsLeft = b - 1
	Fn6280(m, cC, 3455)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.G0 = cA + 16
	if cz != 0 {
		k = ba
		ag = cy
		i = F
		cD = cB
		goto n
	}
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(F)+132))
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8519903, F)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bc = ba
	bd = F
m:
	m.StepsLeft = b - 1
	Fn7480(m, bc)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	G = bd
	goto h
p:
	Y = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if d == Y {
		bX = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	eK = Fn7427(m, d+20, eJ)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bX = eK
ak:
	if bX != 0 {
		z = Y
		goto b
	}
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	z = Y
	goto b
e:
	z = -1
	goto b
d:
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto e
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	bo = Fn6818(m, c8, bn)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bo == 0 {
		goto d
	}
	v = bo
	goto Q
R:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8593414)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524550, bp, bp)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = 0
	goto S
al:
	m.StepsLeft = b - 1
	Fn6875(m, j)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bl == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bl)))
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	o = dV
	bI = 0
	az = dU
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto an
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if em&4 != 0 {
		goto ao
	}
	en = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = en
	bO = o + 24
ap:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if eo == 0 {
		goto c
	}
	if K == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	aG = Fn6586(m, K+16)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aG != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8703581, e+32)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
c:
	o = bO
	bI = K
	az = az - 1
	goto am
f:
	m.StepsLeft = b - 1
	Fn6875(m, j)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto e
U:
	w = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = dx
au:
	if bv <= w {
		goto av
	}
	ao = 0
	if base.B2i32(u == ao)|base.B2i32(w < ao) != 0 {
		I = ao
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if dy <= w {
		I = 0
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+w<<2)))
	I = dA
q:
	ap = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	bw = Fn24556(m, ap)
	a = m.M
	b = m.StepsLeft
	if uint32(bw) < 9 {
		goto k
	}
	aq = bw - 8
	bx = ap + aq
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if base.B2i32(ar == 0)|base.B2i32(ar != by) != 0 {
		av = ar
		aw = by
		goto r
	}
	as = 8449228
	at = bx + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if U == 0 {
		av = U
		aw = au
		goto r
	}
	bz = 1
	if U == au {
		as = as + bz
		at = at + bz
		goto aw
	}
	av = U
	aw = au
r:
	if av-aw != 0 {
		goto k
	}
	bA = 200
	if uint32(bA) <= uint32(aq) {
		goto ax
	}
	V = aq
ay:
	if V != 0 {
		goto az
	}
aA:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+80+V))) = uint8(dB)
	J = e + 80 | 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	switch ax - 44 {
	case 0, 2:
		goto aC
	case 1:
		goto s
	default:
	}
	if ax == 0 {
		goto aD
	}
	if ax != 58 {
		goto s
	}
aC:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dC != 0 {
		goto aE
	}
	bB = e + 80
aF:
	W = bB
aG:
	m.StepsLeft = b - 1
	dD = Fn6586(m, W)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dF = Fn6848(m, j, dD, -1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if 0 <= dF {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	dI = Fn6852(m, j, W, 4096, dH, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto aH
	}
	if j == 0 {
		goto aI
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	bC = Fn6281(m, dN)
	a = m.M
	b = m.StepsLeft
	bD = 0
	if bD < bC {
		goto aJ
	}
	bE = bD
aK:
	bF = bE
aL:
	if bF == 0 {
		goto aM
	}
k:
	w = w + 1
	goto as
V:
	H = br
	bs = n + 16
	goto W
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dn == 7 {
		goto aN
	}
	m.StepsLeft = b - 1
	du = Fn11837(m, n, j, al)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != -1 {
		goto i
	}
	goto f
aN:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	do = *(*int32)(unsafe.Add(a, uint32(am)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+16))
	T = dp
	an = do
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto i
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if dr != 0 {
		goto aP
	}
aQ:
	if dq&4 != 0 {
		goto aR
	}
	bu = 24
aS:
	T = T + bu
	an = an - 1
	goto aO
aP:
	m.StepsLeft = b - 1
	ds = Fn11837(m, T, j, al)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == -1 {
		goto f
	}
	goto aQ
aR:
	bu = 16
	goto aS
av:
	if d != 0 {
		goto aT
	}
	bH = 0
aU:
	if bH != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
aM:
	bG = 0
	m.StepsLeft = b - 1
	Fn24281(m, bG, 2, 8707963, bG)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto f
at:
	bv = -1
	goto au
ax:
	V = bA
	goto ay
az:
	base.MemoryCopy(m, e+80, ap, V)
	goto aA
aD:
	W = e + 80
	goto aG
s:
	J = J + 1
	goto aB
aE:
	bB = J
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8990247, e)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aI:
	bF = 0
	goto aL
aJ:
	bE = bC
	goto aK
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	dP = Fn6877(m, d+16, j)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bH = dP
	goto aU
an:
	x = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aW
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = dW
aX:
	if bJ <= x {
		goto p
	}
	aA = 0
	if base.B2i32(v == aA)|base.B2i32(x < aA) != 0 {
		y = aA
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if dX <= x {
		y = 0
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+x<<2)))
	y = dZ
t:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	d1 = Fn6586(m, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	d4 = Fn7452(m, d3, d1, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if 0 <= d4 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = 0
	if d == aB {
		goto aY
	}
	ea = m.G0
	X = ea - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aC = Fn6579(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if aC == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	aD = Fn7486(m, aC, 4096, d6, -1)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6565(m, aC)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if aD == 0 {
		aE = aB
		goto v
	}
	m.StepsLeft = b - 1
	eh = Fn7485(m, d+24, aD)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6899(m, aD)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aE = eh
v:
	m.G0 = X + 16
	bM = 0
	if aE == bM {
		aF = bM
		goto w
	}
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
	aF = bN
w:
	if aF != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(y)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8989777, e+16)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto e
aW:
	bJ = -1
	goto aX
u:
	x = x + 1
	goto aV
aY:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8420473)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bL = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786690, bL, bL)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aF = 0
	goto w
aZ:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8420529)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	m.StepsLeft = b - 1
	Fn11757(m, 11, 119, 8515850, X)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aE = aB
	goto v
ao:
	K = bI
	bO = o + 16
	goto ap
aq:
	bP = 0
	m.StepsLeft = b - 1
	Fn24281(m, bP, 2, 8760440, bP)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto c
ar:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if er == 6 {
		goto a0
	}
	m.StepsLeft = b - 1
	bQ = Fn4724(m, o)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if bQ == 0 {
		goto e
	}
	f = bQ
x:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ez = Fn7488(m, d+24, aG, 4096, f+16, ev)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		aH = 0
		goto y
	}
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	aH = bS
y:
	if aH == 0 {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bV&64 != 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = eF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto c
	}
	if bV&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto c
a0:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if es&64 != 0 {
		f = L
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = et + 1
	f = L
	goto x
a1:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8896173)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bR = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786690, bR, bR)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aH = 0
	goto y
a2:
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8990282, e+48)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bT&64 != 0 {
		goto e
	}
	aI = -1
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = eD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		z = aI
		goto b
	}
	if bT&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	z = aI
	goto b
a4:
	m.StepsLeft = b - 1
	Fn24569(m, f)
	a = m.M
	b = m.StepsLeft
	z = aI
	goto b
a3:
	m.StepsLeft = b - 1
	Fn24569(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 3
	fU = *(*int32)(unsafe.Add(a, uint32(i)+152))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if k == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	m.StepsLeft = b - 1
	f2 = Fn7834(m, 57166872, k+28, 0, fZ, k, fU, fV, f0, f1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cF = f2
a6:
	if cF != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = b - 1
	Fn24281(m, cG, 2, 8428785, cG)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	bb = k
a8:
	if cD == 0 {
		goto a9
	}
ba:
	if bb == 0 {
		G = i
		goto h
	}
	bc = bb
	bd = i
	goto m
Y:
	ba = d
	cy = l1
	cz = bZ
	F = c
	cA = p
	cB = r
	cC = g
	goto aj
Z:
	b1 = -1
	goto aa
ab:
	m.StepsLeft = b - 1
	b2 = Fn7493(m, d, 172)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b2
	if b2 == 0 {
		goto bb
	}
	A = h + 8
	if A != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8490922)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786690, b4, b4)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aZ = 0
z:
	if aZ == 0 {
		goto bd
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = fu
	goto ac
bb:
	a5 = d
	a6 = l1
	a7 = 0
	a8 = c
	af = p
	a9 = r
	goto o
A:
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = ft
	goto z
be:
	N = Z
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if base.B2i32(g == aa)|base.B2i32(N < aa) != 0 {
		O = aa
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e2 <= N {
		O = 0
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+N<<2)))
	O = e4
B:
	if O != 0 {
		goto bg
	}
	P = aa
bh:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto g
	}
	b5 = 0
	if B == b5 {
		goto bi
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = e6
bj:
	b6 = 0
	if b6 < aM {
		goto bk
	}
	b7 = b6
bl:
	C = b5
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == b7 {
		goto g
	}
	aN = 0
	if base.B2i32(B == aN)|base.B2i32(C < aN) != 0 {
		aO = aN
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e7 <= C {
		aO = 0
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+C<<2)))
	aO = e9
C:
	aP = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b9 = aQ - fa
	if b9 != 0 {
		goto bn
	}
	if aQ == 0 {
		goto bo
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	fd = Fn24543(m, fb, fc, aQ)
	a = m.M
	b = m.StepsLeft
	ca = fd
bp:
	cb = ca
bq:
	if cb != 0 {
		C = aP
		goto bm
	}
	if aP == 0 {
		goto g
	}
	t = aP - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = 0
	if base.B2i32(Q == ab)|base.B2i32(t < ab) != 0 {
		aT = ab
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aR <= t {
		aT = ab
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = fe + t<<2
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aR-1 != t {
		goto bs
	}
	cd = t
bt:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	aT = ff
D:
	m.StepsLeft = b - 1
	Fn7451(m, aT)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	if D == 0 {
		goto g
	}
	ce = 0
	if D == ce {
		goto bu
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = fi
bv:
	cf = 0
	if cf < aU {
		goto bw
	}
	cg = cf
bx:
	E = ce
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == cg {
		goto g
	}
	aV = 0
	if base.B2i32(D == aV)|base.B2i32(E < aV) != 0 {
		aW = aV
		goto E
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D)))
	if fj <= E {
		aW = 0
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+E<<2)))
	aW = fl
E:
	aX = E + 1
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ci = aY - fm
	if ci != 0 {
		goto bz
	}
	if aY == 0 {
		goto bA
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	fp = Fn24543(m, fn, fo, aY)
	a = m.M
	b = m.StepsLeft
	cj = fp
bB:
	ck = cj
bC:
	if ck != 0 {
		E = aX
		goto by
	}
	if aX != 0 {
		t = aX - 1
		goto br
	}
g:
	m.StepsLeft = b - 1
	fq = Fn7456(m, A, O)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		goto bD
	}
	aZ = 0
	goto z
bc:
	if g == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = eY
bF:
	if b3 <= 0 {
		goto A
	}
	goto be
bE:
	b3 = -1
	goto bF
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = e5
	goto bh
bi:
	aM = -1
	goto bj
bk:
	b7 = aM
	goto bl
bn:
	ca = b9
	goto bp
bo:
	cb = 0
	goto bq
bs:
	cc = (aR + (t ^ -1)) << 2
	if cc != 0 {
		goto bG
	}
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(Q)))
	cd = fg - 1
	goto bt
bG:
	base.MemoryCopy(m, aS, aS+4, cc)
	goto bH
bu:
	aU = -1
	goto bv
bw:
	cg = aU
	goto bx
bz:
	cj = ci
	goto bB
bA:
	ck = 0
	goto bC
bD:
	cl = N + 1
	if g == 0 {
		goto bI
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = fs
bJ:
	if cm <= cl {
		goto A
	}
	N = cl
	goto bf
bI:
	cm = -1
	goto bJ
bd:
	ae = 0
	goto j
ad:
	cn = a0
	goto ae
af:
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	if q == 0 {
		goto bK
	}
	if q == 0 {
		goto bL
	}
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	cr = fA
bM:
	cs = 0
	if base.B2i32(l < cr)&base.B2i32(cs <= l) == cs {
		goto bN
	}
	ac = 0
	if base.B2i32(q == ac)|base.B2i32(l < ac) != 0 {
		a4 = ac
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a2 <= l {
		a4 = ac
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = fE + l<<2
	fF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a2-1 != l {
		goto bO
	}
	cv = l
bP:
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	a4 = fF
F:
	ad = a4
G:
	if ad == 0 {
		ae = a1
		goto j
	}
	m.StepsLeft = b - 1
	Fn6899(m, ad)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto ag
bK:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8527989)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786690, cq, cq)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ad = 0
	goto G
bL:
	cr = -1
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8527989)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524550, ct, ct)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ad = 0
	goto G
bO:
	cu = (a2 + (l ^ -1)) << 2
	if cu != 0 {
		goto bQ
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	cv = fG - 1
	goto bP
bQ:
	base.MemoryCopy(m, a3, a3+4, cu)
	goto bR
ah:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	cx = cw
	goto ai
a5:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8598613)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cE = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786690, cE, cE)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cF = 0
	goto a6
a7:
	f4 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	f5 = Fn739(m, ag, f4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f7-8))) = k
	bb = 0
	goto a8
a9:
	cH = i + 32
	ga = *(*int32)(unsafe.Add(a, uint32(i)+152))
	m.StepsLeft = b - 1
	Fn12019(m, cH, ga, 1)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)+84))
	R = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if gd != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn4703(m, R+8)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = gm
	gh = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gh
H:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = 0
	goto ba
bS:
	m.StepsLeft = b - 1
	ge = Fn796(m, R, cH)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Y, b7, i, aT, aU, A, aV, I, Z, n, c, aa, aW, b8, b9, ca int32
	var K, cb, cc, ab, aX, p, x, aY, aZ, cd, a0, L, ce, cf, ac, cg int32
	var ch, ci, cj, ck, cl, B, ad, ae, af, cm, cn, co, cp, cq, cr, cs int32
	var ct, a1, cu, cv, cw, cx, cy, cz, y, h, j, a2, a3, cA, cB, a4 int32
	var ag, ah, ai, aj, cC, a5, ak, cD, a6, cE, a7, cF, a8, cG, al, N int32
	var am, O, cH, cI, a9, cJ, an, ao, P, cK, cL, ba, bb, bc, ap, bd int32
	var cM, cN, J, cO, cP, cQ, cR, cS, cT, cU, cV, aq, ar, cW, cX, cY int32
	var as, at, au, cZ, c0, c1, av, be, aw, ax, c2, c3, bf, c4, c5, c6 int32
	var ay, bg, az, aA, c7, c8, bh, c9, da, db, aB, bi, dc, aC, z, aD int32
	var bj, aE, bk, dd, b, aF, r, de, bl, aG, bm, df, bn, aH, bo, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bp, aI, ds, dt, v int32
	var w, C, du, bq, dv, dw, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var dG, aJ, bs, dH, dI, dJ, Q, R, S, bt, dK, dL, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, f, bD, bE, s, dM, dN, T, dO, dP, bF, dQ int32
	var dR, aK, bG, dS, bH, dT, bI, bJ, dU, D, E, bK, t, dV, dW, U int32
	var dX, dY, bL, dZ, d0, aL, bM, d1, bN, d2, bO, bP, d3, F, g, bQ int32
	var u, d4, d5, V, d6, d7, bR, d8, d9, aM, bS, ea, bT, eb, bU, k int32
	var ec, ed, o, aN, ee, bV, ef, eg, eh, ei, ej, ek, el, aO, em, en int32
	var eo, ep, bW, aP, bX, eq, er, es, bY, et, bZ, b0, W, aQ, eu, aR int32
	var ev, b1, ew, b2, G, H, b3, ex, ey, X, aS, b4, b5, ez, eA, l int32
	var b6, q, eB, d int32
	Y = 0
	b7 = m.G0
	i = b7 - 32
	m.G0 = i
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aT - 1
	if aT < 2 {
		d = Y
		goto a
	}
	aU = 12
	A = l4 + aU
	aV = 8
	I = l4 + aV
	Z = i | aV
	n = l0
	c = Y
	aa = Y
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aW - 118 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		p = n
		x = aW
	}
M:
	aY = x - 133
	if 19 < uint32(aY) {
		goto r
	}
	aZ = int32(1) << (uint(aY) % 32)
	if aZ&21 == 0 {
		goto N
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	ad = ck + (p + cl<<8)
	af = p + cj
	B = ad
	ae = af
O:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm != 120 {
		goto P
	}
	m.StepsLeft = e - 1
	cn = Fn12129(m, ae, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if cn == 0 {
		d = c
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ad = co + (B + cp<<8)
	af = B + 3
	B = ad
	ae = af
	goto O
a:
	m.G0 = i + 32
	m.StepsLeft = e
	return d
Q:
	d = 1
	goto a
L:
	K = n
R:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ab = cb + (K + cc<<8)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX == 120 {
		K = ab
		goto R
	}
	p = ab
	x = aX
	goto M
K:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	n = b9 + (n + ca<<8)
	goto h
J:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	n = n + b8
	goto h
r:
	switch x - 121 {
	case 0, 3:
		goto S
	case 1, 2:
		goto s
	default:
	}
	if x != 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = base.B2i32(cq != 0)
	goto a
N:
	if aZ&786432 == 0 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a0 = cd - 133
	if base.B2i32(4 < uint32(a0))|base.B2i32(int32(1)<<(uint(a0)%32)&21 == 0) != 0 {
		d = c
		goto a
	}
	L = p + 1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ac = ce + (L + cf<<8)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cg == 120 {
		L = ac
		goto T
	}
	m.StepsLeft = e - 1
	ch = Fn12129(m, ac+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if ch == 0 {
		d = c
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))))
	n = p + ci
	goto h
P:
	n = ae
	aa = 1
	goto h
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	y = Fn12128(m, p, l1, l2, cz, i)
	a = m.M
	e = m.StepsLeft
	if y == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h == 29 {
		aC = I
		z = Z
		aD = i
		bj = i | aU
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 29 {
		aC = Z
		z = I
		aD = l4
		bj = A
		goto t
	}
	a2 = 110
	a3 = base.B2i32(h == a2)
	if a3|base.B2i32(j == a2) != 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	if h == 111 {
		goto u
	}
	if j != 111 {
		goto v
	}
u:
	if a3|base.B2i32(l1 == 0)&base.B2i32(h == 111) != 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l4 == i {
		goto V
	}
	a4 = l5
W:
	ag = I
	ah = h
	ai = y - cB
	aj = a4
X:
	switch ah - 6 {
	case 0:
		goto Y
	case 1:
		a6 = c
		goto w
	case 2:
		goto Z
	case 3:
		a7 = c
		goto x
	case 4:
		goto aa
	case 5:
		a8 = c
		goto y
	default:
	}
	switch ah - 110 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
		d = c
		goto a
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cr == 0 {
		d = c
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a1 = p - (cs | ct<<8)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	switch cu - 127 {
	case 0, 1, 6:
		goto ad
	case 2, 3:
		goto ae
	case 4, 5:
		d = c
		goto a
	case 7:
		goto af
	default:
	case 10, 11, 15, 16:
		goto ag
	}
z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))))
	n = p + cy
	goto h
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	if cx != 0 {
		d = c
		goto a
	}
	goto z
ae:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+3)))
	d = base.B2i32(aa == 0) & base.B2i32(cw != 126)
	goto a
ad:
	d = base.B2i32(aa == 0)
	goto a
af:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(cv-29) < 2 {
		goto z
	}
	d = c
	goto a
f:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eB != 0 {
		n = y
		c = q
		goto h
	}
	goto Q
t:
	if i == aD {
		goto ah
	}
	aE = l5
ai:
	bk = z + 4
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = dd
	aF = aC
aj:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch r - 6 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 16, 20, 21, 22, 24:
		d = c
		goto a
	case 9, 10:
		goto aq
	case 11, 15:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 17, 19:
		goto av
	case 18:
		goto b
	case 23:
		goto aw
	case 25:
		goto ax
	default:
	}
	switch r - 110 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		d = c
		goto a
	}
v:
	if uint32(h-15) <= 1 {
		goto aB
	}
	bi = 6
	if base.B2i32(16 < uint32(h-bi))|base.B2i32(20 < uint32(j-bi)) != 0 {
		d = c
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h*21+j)+uint32(_consts[12]))))
	if dc == 0 {
		d = c
		goto a
	}
	q = c
	goto f
U:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = Z
	ah = j
	ai = l5 - cA
	aj = y
	goto X
V:
	a4 = y
	goto W
A:
	q = bb
	goto f
m:
	ao = 0
	P = ao
aC:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(P+an))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P+ai))))
	if cK&cL != 0 {
		d = ao
		goto a
	}
	ba = P + 1
	if ba != 32 {
		P = ba
		goto aC
	}
	bb = ao
	goto A
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	an = aj - cJ
	goto m
n:
	if al == 0 {
		an = N
		goto m
	}
	am = 0
	O = am
aD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(O+ai))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	if cH&(cI^-1) != 0 {
		d = am
		goto a
	}
	a9 = O + 1
	if a9 != 32 {
		O = a9
		goto aD
	}
	bb = am
	goto A
y:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a8
	N = cG + 160
	goto n
aa:
	a8 = 1
	goto y
x:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a7
	N = cF
	goto n
Z:
	a7 = 1
	goto x
w:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a6
	N = cE - -64
	goto n
Y:
	a6 = 1
	goto w
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = aj - cC
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	if ak&4 != 0 {
		d = c
		goto a
	}
	if ak&2 != 0 {
		an = a5 + 3
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cD != 0 {
		n = y
		goto h
	}
	d = (ak ^ -1) & 1
	goto a
aB:
	if j == 24 {
		q = c
		goto f
	}
	if 1 < uint32(j-15) {
		d = c
		goto a
	}
	bc = 16
	ap = base.B2i32(j == bc)
	bd = base.B2i32(h == bc)
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN*14)+uint32(_consts[13]))))
	switch J - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5, 6, 7:
		goto aJ
	case 8, 9, 10:
		goto aK
	case 11, 12, 13:
		goto aL
	case 14, 15, 16:
	default:
		d = c
		goto a
	}
	if h != 16 {
		d = c
		goto a
	}
	bg = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = J<<2 + 11101282
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az+c7*30)+uint32(_consts[14]))))
	if c8 == bg {
		aB = bg
		goto B
	}
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-59))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9*30+az)+uint32(_consts[14]))))
	if da == bh {
		aB = bh
		goto B
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA-57))))
	aB = base.B2i32(az != db) | base.B2i32(j != 16)
B:
	if aB != ap {
		d = c
		goto a
	}
	q = c
	goto f
aL:
	if j != 16 {
		d = c
		goto a
	}
	be = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = J<<2 + 11101282
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-48))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+c2*30)+uint32(_consts[14]))))
	if c3 == be {
		ay = be
		goto C
	}
	bf = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-47))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+aw)+uint32(_consts[14]))))
	if c5 == bf {
		ay = bf
		goto C
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-45))))
	ay = base.B2i32(aw != c6) | base.B2i32(h != 16)
C:
	if ay != bd {
		d = c
		goto a
	}
	q = c
	goto f
aK:
	if h != 16 {
		d = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = J<<2 + 11101282
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(au-36))))
	if at == cZ {
		av = 0
		goto D
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(au-35))))
	if at == c0 {
		av = 0
		goto D
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(au-34))))
	av = base.B2i32(at != c1) | base.B2i32(j != 16)
D:
	if av != ap {
		d = c
		goto a
	}
	q = c
	goto f
aJ:
	if j != 16 {
		d = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = J<<2 + 11101282
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ar-24))))
	if aq == cW {
		as = 0
		goto E
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar-23))))
	if aq == cX {
		as = 0
		goto E
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ar-22))))
	as = base.B2i32(aq != cY) | base.B2i32(h != 16)
E:
	if as != bd {
		d = c
		goto a
	}
	q = c
	goto f
aI:
	if h != 16 {
		d = c
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU*30)+uint32(_consts[14]))))
	if cV != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aH:
	if j != 16 {
		d = c
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+cR*30)+uint32(_consts[14]))))
	if cS != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aG:
	if h == j {
		d = c
		goto a
	}
	q = c
	goto f
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(h == j)^base.B2i32(cO == cP) == 0 {
		d = c
		goto a
	}
	q = c
	goto f
aE:
	if base.B2i32(ap == 0)|base.B2i32(h != 16) != 0 {
		d = c
		goto a
	}
	q = c
	goto f
ah:
	aE = y
	goto ai
aM:
	q = c
	goto f
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if b6 != -1 {
		b = b6
		aF = aF + 4
		goto aj
	}
	goto aM
e:
	if l == 0 {
		d = c
		goto a
	}
	goto b
aN:
	b4 = b - 8232
	if int32(1)<<(uint(b4)%32)&131 != 0 {
		goto aO
	}
	b5 = 0
aP:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b5|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8287)|base.B2i32(b == 12288))) != 0 {
		l = w
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[16])))
	l = base.B2i32(r == 15) ^ base.B2i32(eA != 6)
	goto e
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = aE - dJ + 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = R & 1
	if 255 < uint32(b) {
		goto o
	}
	bt = R & 2
	if R&4 == 0 {
		goto aQ
	}
	if bt == 0 {
		goto o
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	if int32(uint32(dL)>>(uint(b&7)%32))&1 == 0 {
		goto o
	}
	aS = base.B2i32(S == 0)
F:
	if aS != 0 {
		d = c
		goto a
	}
	goto b
G:
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aE-dH+int32(uint32(b)>>3)))))
	if int32(uint32(dI)>>(uint(b&7)%32))&1 == 0 {
		goto b
	}
	d = c
	goto a
ay:
	if 255 < uint32(b) {
		goto b
	}
	goto G
az:
	if uint32(b) <= 255 {
		goto G
	}
	d = c
	goto a
aq:
	bp = base.I32_div_s(b, int32(128))
	aI = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(aI)%32))+uint32(_consts[17]))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+11022992+(b-bp<<7)<<(uint(aI)%32)))))
	v = dt * 12
	w = base.B2i32(r == 15)
	C = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	switch du - aI {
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
	case 6, 7:
		goto aX
	case 8:
		goto aY
	case 9:
		goto aZ
	default:
		d = c
		goto a
	}
av:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
au:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2)|base.B2i32(b == 133) != 0 {
		goto b
	}
	d = c
	goto a
ar:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
as:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287)))|base.B2i32(b == 12288) != 0 {
		goto b
	}
	d = c
	goto a
at:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287))) != 0 {
		d = c
		goto a
	}
	if b != 12288 {
		goto b
	}
	d = c
	goto a
ao:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+b))))
	if dr&16 != 0 {
		goto b
	}
	d = c
	goto a
ap:
	if 254 < uint32(b) {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+b))))
	if dp&16 == 0 {
		goto b
	}
	d = c
	goto a
am:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+b))))
	if dn&1 != 0 {
		goto b
	}
	d = c
	goto a
an:
	if 255 < uint32(b) {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+b))))
	if dl&1 == 0 {
		goto b
	}
	d = c
	goto a
ak:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+b))))
	if dj&8 != 0 {
		goto b
	}
	d = c
	goto a
al:
	if 255 < uint32(b) {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+b))))
	if dh&8 == 0 {
		goto b
	}
	d = c
	goto a
ax:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = df
	aH = bk
a0:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b != bn {
		goto a1
	}
	if b != -1 {
		goto b
	}
	d = c
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = de
	aG = bk
a2:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b == bl {
		d = c
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bm != -1 {
		bl = bm
		aG = aG + 4
		goto a2
	}
	goto b
a1:
	bo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bo != -1 {
		bn = bo
		aH = aH + 4
		goto a0
	}
	d = c
	goto a
aZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))))
	aJ = dG<<2 + 10985568
a3:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(b) < uint32(bs) {
		goto a4
	}
	if b != bs {
		aJ = aJ + 4
		goto a3
	}
	l = w
	goto e
aY:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[16])))
	switch dF - 1 {
	case 0, 2:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(b != 95)
	goto e
aX:
	if uint32(b+-8192) < 11 {
		l = w
		goto e
	}
	br = b - 9
	if base.B2i32(23 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&8388639 == 0) != 0 {
		goto aN
	}
	l = w
	goto e
aW:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[16])))
	l = base.B2i32(r == 15) ^ base.B2i32(dD&-3 != 1)
	goto e
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	if C == dz {
		l = w
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))))
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10986304+int32(uint32(C)>>3)&536870908)))
	l = (int32(uint32(dB)>>(uint(C)%32)) ^ base.B2i32(r == 15) ^ -1) & 1
	goto e
aU:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dy)
	goto e
aT:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dx)
	goto e
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[16])))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dw)
	goto e
aR:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))))
	switch bq - 5 {
	case 0, 4:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(bq != 8)
	goto e
a4:
	l = w ^ 1
	goto e
l:
	aS = X
	goto F
o:
	bu = base.B2i32(uint32(b-8298) < 4294967292)
	bv = 10
	bw = 6
	bx = base.I32_div_s(b, int32(128))
	by = 1
	if R&2 != 0 {
		goto a5
	}
	bz = by
a6:
	bA = b - 9
	bB = b - 8232
	bC = base.B2i32(b == 6158)
	f = Q + bz
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bD {
	case 0:
		X = S
		goto l
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	k = base.B2i32(bD == 3)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(by)%32))+uint32(_consts[17]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+11022992+ec<<8))))
	o = ed * 12
	aN = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee {
	case 0:
		goto g
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	case 7, 8:
		goto bf
	case 9:
		goto bg
	default:
		X = aN
		goto l
	case 11:
		goto bh
	case 12:
		goto bi
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	}
aQ:
	if bt == 0 {
		X = S
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	aS = int32(uint32(dK)>>(uint(b&7)%32)) & 1
	goto F
a5:
	bz = 33
	goto a6
d:
	f = f + 3
	goto p
c:
	X = base.B2i32(S == 0)
	goto l
g:
	if k == 0 {
		goto d
	}
	goto c
H:
	if int32(1)<<(uint(bB)%32)&131 != 0 {
		goto bo
	}
	b3 = 0
bp:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b3|(bC|base.B2i32(b == 5760)|(base.B2i32(b == 12288)|base.B2i32(base.B2i32(b != 8287) == 0))) != 0 {
		goto g
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[16])))
	if k^base.B2i32(ey != 6) == 0 {
		goto d
	}
	goto c
bq:
	if int32(1)<<(uint(bA)%32)&8388639 != 0 {
		goto g
	}
	goto H
i:
	if base.B2i32(uint32(b) < uint32(F))|base.B2i32(uint32(H) < uint32(b)) != 0 {
		f = G
		goto p
	}
	goto c
br:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	b2 = 6
	G = g + b2
	H = ew&63 | (u<<30&1073741824 | V<<24 | bU<<18 | bT<<12 | bS<<(uint(b2)%32))
	goto i
a8:
	bK = f + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(t) < 192 {
		F = t
		g = bK
		goto j
	}
	if t&32 == 0 {
		goto bs
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	U = dW & 63
	if t&16 == 0 {
		goto bt
	}
	if t&8 == 0 {
		goto bu
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aL = 63
	bM = d0 & aL
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bN = d1 & aL
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bO = d2 & aL
	if t&4 == 0 {
		goto bv
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	F = d3&63 | (t<<30&1073741824 | U<<24 | bO<<18 | bN<<12 | bM<<6)
	g = f + 7
j:
	bQ = g + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(u) < 192 {
		G = bQ
		H = u
		goto i
	}
	if u&32 == 0 {
		goto bw
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	V = d5 & 63
	if u&16 == 0 {
		goto bx
	}
	if u&8 == 0 {
		goto by
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aM = 63
	bS = d9 & aM
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bT = ea & aM
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bU = eb & aM
	if u&4 != 0 {
		goto br
	}
	G = g + 5
	H = u<<24&50331648 | V<<18 | bU<<12 | bT<<6 | bS
	goto i
a7:
	bE = f + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(s) < 192 {
		D = s
		E = bE
		goto k
	}
	if s&32 == 0 {
		goto bz
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	T = dN & 63
	if s&16 == 0 {
		goto bA
	}
	if s&8 == 0 {
		goto bB
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aK = 63
	bG = dR & aK
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bH = dS & aK
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bI = dT & aK
	if s&4 == 0 {
		goto bC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	D = dU&63 | (s<<30&1073741824 | T<<24 | bI<<18 | bH<<12 | bG<<6)
	E = f + 7
k:
	if b != D {
		f = E
		goto p
	}
	goto c
bz:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	D = s<<6&1984 | dM&63
	E = f + 3
	goto k
bA:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dO&63 | (s<<12&61440 | T<<6)
	E = f + 4
	goto k
bB:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bF = 63
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dP&bF | (s<<18&1835008 | T<<12 | dQ&bF<<6)
	E = f + 5
	goto k
bC:
	bJ = 6
	D = s<<24&50331648 | T<<18 | bI<<12 | bH<<(uint(bJ)%32) | bG
	E = f + bJ
	goto k
bs:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	F = t<<6&1984 | dV&63
	g = f + 3
	goto j
bt:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dX&63 | (t<<12&61440 | U<<6)
	g = f + 4
	goto j
bu:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bL = 63
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dY&bL | (t<<18&1835008 | U<<12 | dZ&bL<<6)
	g = f + 5
	goto j
bv:
	bP = 6
	F = t<<24&50331648 | U<<18 | bO<<12 | bN<<(uint(bP)%32) | bM
	g = f + bP
	goto j
bw:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	G = g + 2
	H = u<<6&1984 | d4&63
	goto i
bx:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 3
	H = d6&63 | (u<<12&61440 | V<<6)
	goto i
by:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bR = 63
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 4
	H = d7&bR | (u<<18&1835008 | V<<12 | d8&bR<<6)
	goto i
bD:
	if k^base.B2i32(bV != 8) != 0 {
		goto c
	}
	goto d
bn:
	if base.B2i32(uint32(b-48) < uint32(bv))|base.B2i32(uint32(b&-33-65) < uint32(bw))|base.B2i32(uint32(b-65296) < uint32(bv))|base.B2i32(uint32(b-65313) < uint32(bw)) != 0 {
		goto g
	}
	if k^base.B2i32(uint32(b-65351) < 4294967290) == 0 {
		goto d
	}
	goto c
bm:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[16])))
	if base.B2i32(b1 != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(b1 != 5))^k == 0 {
		goto d
	}
	goto c
bl:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	if 253 < uint32((aQ-29)&255) {
		aR = 0
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[16])))
	if eu != 0 {
		aR = 1
		goto I
	}
	aR = base.B2i32(aQ == 1) & (bu & base.B2i32(b != 1564))
I:
	if aR != k {
		goto d
	}
	goto c
bk:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[16])))
	if b0 == 6 {
		W = aN
		goto q
	}
	if b0 == 0 {
		goto bE
	}
	W = 1
q:
	if W != k {
		goto d
	}
	goto c
bj:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[21]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10987072+int32(uint32(bY)>>3)&28)))
	if (k^int32(uint32(et)>>(uint(bY)%32)))&1 != 0 {
		goto d
	}
	goto c
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))))
	if k^base.B2i32(eq != int32(uint32(er)>>11)) == 0 {
		goto d
	}
	goto c
bh:
	if base.B2i32(159 < uint32(b)) == 0 {
		goto bF
	}
	if k^base.B2i32(b&-2048 == 55296) == 0 {
		goto d
	}
	goto c
bg:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	bX = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[16])))
	if base.B2i32(bX == 1)|base.B2i32(aP == 12)|base.B2i32(bX == 3) != 0 {
		goto g
	}
	if k^base.B2i32(aP != 16) == 0 {
		goto d
	}
	goto c
bf:
	if uint32(b+-8192) < 11 {
		goto g
	}
	if base.B2i32(23 < uint32(bA)) == 0 {
		goto bq
	}
	goto H
be:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	bW = *(*int32)(unsafe.Add(a, uint32(ep<<2)+uint32(_consts[16])))
	if bW == 1 {
		goto g
	}
	if k^base.B2i32(bW != 3) == 0 {
		goto d
	}
	goto c
bd:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))))
	if aO == em {
		goto g
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))))
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10986304+int32(uint32(aO)>>3)&28)))
	if (k^int32(uint32(eo)>>(uint(aO)%32)))&1 != 0 {
		goto d
	}
	goto c
bc:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))))
	if k^base.B2i32(ek != el) == 0 {
		goto d
	}
	goto c
bb:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	if k^base.B2i32(ei != ej) == 0 {
		goto d
	}
	goto c
ba:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[16])))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if k^base.B2i32(eg != eh) == 0 {
		goto d
	}
	goto c
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	switch bV - 5 {
	case 0, 4:
		goto g
	default:
		goto bD
	}
bF:
	if base.B2i32(b == 36)|base.B2i32(b == 64) != 0 {
		goto g
	}
	if k^base.B2i32(b != 96) == 0 {
		goto d
	}
	goto c
bE:
	if bC|(base.B2i32(b == 1564)|base.B2i32(bZ != 1)) != 0 {
		W = aN
		goto q
	}
	W = bu
	goto q
bo:
	b3 = base.B2i32(uint32(bB) <= 7)
	goto bp
aO:
	b5 = base.B2i32(uint32(b4) <= 7)
	goto aP
}
func Fn12412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, f, e, aD, bn, bo, aE, bp, aF, bq, aG, aH, br, I, aI, J int32
	var K, bs, bt, bu, aJ, bv, aK, bw, bx, by, u, bz, bA, aL, aM, L int32
	var aN, aO, aP, N, aQ, bB, bC, aR, aS, aT, aU, aV, aW, aX, v, bD int32
	var bE, O, P, Q, aY, bF, bG, aZ, a0, R, a1, i, w, S, T, U int32
	var V, W, X, l, n, bH, j, k, bI, bJ, Y, Z, x, a2, bK, y int32
	var aa, a3, bL, bM, bN, bO, z, bP, ab, ac, ad, bQ, ae, r, a4, af int32
	var ag, ah, A, B, bR, s, t, bS, bT, C, ai, a5, bU, bV, D, aj int32
	var a6, bW, bX, E, ak, a7, bY, bZ, F, al, a8, b0, b1, G, b2, b3 int32
	var am, h, an, a9, c, ba, b4, b5, b6, b7, b8, bb, b9, ca, cb, H int32
	var cc, cd, ce, cf, cg, ao, ch, ci, cj, ap, ck, cl, cm, cn, aq, d int32
	var ar, co, as, cp, cq, cr, cs, p, bc, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, at, cK, cL, cM, cN, cO int32
	var au, av, cP, aw, cQ, ax, cR, ay, cS, az, aA, cT, aB, cU, cV, cW int32
	var bd, cX, cY, cZ, g, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, q, di, dj, dk, be, dl, bf, dm, dn int32
	var bg, do, dp, dq, aC, dr, ds, o int32
	var bh, bi, bj, bk, bl int64
	_, _, _, _, _, _ = bP, ci, cE, cG, dc, de
	bm = m.G0
	f = bm - 48
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aD&16 != 0 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if bn != 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(bp)
	aF = l0 + 4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if bq&1 == 0 {
		goto A
	}
B:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 2 <= I {
		goto C
	}
D:
	if aD&1 == 0 {
		goto E
	}
F:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+91)))
	if bx == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = by | 16
j:
	m.StepsLeft = b - 1
	u = Fn12424(m, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto G
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+43)))
	if dm != 1 {
		o = u
		goto d
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if dn&4 == 0 {
		o = u
		goto d
	}
H:
	if l1&1 != 0 {
		goto I
	}
	aC = 8710464
J:
	if l3 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8523038, f)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
f:
	o = 0
d:
	m.G0 = f + 48
	m.StepsLeft = b
	return o
b:
	if 1 < uint32(l1) {
		o = 0
		goto d
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dq = dp | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dq)
	goto H
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	do = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = do + 1
	goto f
A:
	aG = 0
	m.StepsLeft = b - 1
	aH = Fn12423(m, e, aG, aF, aG)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if aH != 0 {
		bg = aH
		goto n
	}
	goto B
a:
	m.StepsLeft = b
	return 0
C:
	aI = 4
	J = I<<(uint(aI)%32) - aI
	K = I + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+J)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+78)))
	if bu&1 == 0 {
		goto M
	}
N:
	aK = K - 1
	if 2 < uint32(aK) {
		J = J - 16
		K = aK
		goto L
	}
	goto D
M:
	m.StepsLeft = b - 1
	aJ = Fn12423(m, e, K-2, aF, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aJ != 0 {
		bg = aJ
		goto n
	}
	goto N
E:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bw & -2
	goto F
G:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bz&4 != 0 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if bA != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aL == 0 {
		goto O
	}
	aM = aL
	L = l2 + 1
	aN = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = (aN + aM&223) * -1640531535
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aP != 0 {
		aM = aP
		L = L + 1
		aN = aO
		goto P
	}
	N = aO
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+408))
	if aQ != 0 {
		goto R
	}
	aS = e + 400
	aT = e + 404
S:
	aU = 57637052
	aV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aV == 0 {
		R = aU
		goto k
	}
	aW = aT
	aX = aV
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(aW)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if N != bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = bE
	P = l2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aY {
		goto V
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[22]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[22]))))
	if bF != bG {
		goto o
	}
W:
	aZ = 1
	O = O + aZ
	P = P + aZ
	goto U
O:
	N = 0
	goto Q
R:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+396))
	bC = base.I32_rem_u_s(N, bB)
	aR = aQ + bC<<3
	aS = aR
	aT = aR + 4
	goto S
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if a1 != 0 {
		h = a1
		goto l
	}
	i = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if w == i {
		goto X
	}
	if w&223 != 80 {
		goto Y
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if S == 0 {
		goto Z
	}
	if S&223 != 82 {
		goto aa
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if T == 0 {
		goto ab
	}
	if T&223 != 65 {
		goto ac
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if U == 0 {
		goto ad
	}
	if U&223 != 71 {
		goto ae
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if V == 0 {
		goto af
	}
	if V&223 != 77 {
		goto ag
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if W == 0 {
		goto ah
	}
	if W&223 != 65 {
		goto ai
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	if X == 0 {
		goto aj
	}
	if X == 95 {
		goto ak
	}
	l = 8820036
	n = X + 11112448
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	j = l
	k = bH
c:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[22]))))
	if k != bJ {
		ae = w
		goto p
	}
ak:
	Y = 0
	Z = 62
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(Y+Z) >> 1)
	a2 = x << 4
	bK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[23])))
	y = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+y+7))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+bK))))
	if aa == a3 {
		goto an
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[22]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[22]))))
	z = bN - bO
	if z != 0 {
		goto ao
	}
ap:
	y = y + 1
	goto am
aq:
	R = aU
	goto k
o:
	a0 = aX - 1
	if a0 != 0 {
		aW = v
		aX = a0
		goto T
	}
	goto aq
V:
	if Q != 0 {
		goto W
	}
	R = v
	goto k
l:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if a9 != 0 {
		o = a9
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ba != 0 {
		goto ar
	}
as:
	if c != 0 {
		goto at
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b7 != 0 {
		goto au
	}
	cl = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aq = cm
av:
	if aq == 0 {
		goto b
	}
	d = aq
q:
	base.MemoryFill(m, d, int32(0), int32(80))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ar != 0 {
		goto aw
	}
ax:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if c == bc {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(ct) <= uint32(d) {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cu) <= uint32(d) {
		goto ay
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(cw) {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	goto b
p:
	r = 0
	a4 = ae & 255
	if a4 == r {
		goto az
	}
	if ae&223 != 74 {
		goto aA
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if af == 0 {
		goto aB
	}
	if af&223 != 83 {
		goto aC
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if ag == 0 {
		goto aD
	}
	if ag&223 != 79 {
		goto aE
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if ah == 0 {
		goto aF
	}
	if ah&223 == 78 {
		goto aG
	}
	A = 8573927
	B = ah + 11112448
m:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = A
	t = bR
g:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[22]))))
	if t != bT {
		goto b
	}
aG:
	C = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	if ai == a5 {
		goto aI
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[22]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[22]))))
	if bU == bV {
		goto t
	}
	D = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[27]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+D))))
	if aj != a6 {
		goto aK
	}
	if aj == 0 {
		goto aL
	}
aM:
	D = D + 1
	goto aJ
X:
	j = 8820030
	k = i
	goto c
Y:
	l = 8820030
	n = w + 11112448
	goto e
Z:
	j = 8820031
	k = i
	goto c
aa:
	l = 8820031
	n = S + 11112448
	goto e
ab:
	j = 8820032
	k = i
	goto c
ac:
	l = 8820032
	n = T + 11112448
	goto e
ad:
	j = 8820033
	k = i
	goto c
ae:
	l = 8820033
	n = U + 11112448
	goto e
af:
	j = 8820034
	k = i
	goto c
ag:
	l = 8820034
	n = V + 11112448
	goto e
ah:
	j = 8820035
	k = i
	goto c
ai:
	l = 8820035
	n = W + 11112448
	goto e
aj:
	j = 8820036
	k = i
	goto c
u:
	if ad != 0 {
		h = ad
		goto l
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ae = bQ
	goto p
aN:
	ad = 0
	goto u
v:
	goto aN
ao:
	bP = base.B2i32(z < 0)
	if z < 0 {
		goto aO
	}
	ab = x + 1
aP:
	if z < 0 {
		goto aQ
	}
	ac = Z
aR:
	if ab <= ac {
		Y = ab
		Z = ac
		goto al
	}
	goto v
an:
	if aa != 0 {
		goto ap
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(x))%64)&290482313538568320 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bL = Fn12448(m, e, l2, 11117476, a2+11117584)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ad = bL
	goto u
aO:
	ab = Y
	goto aP
aQ:
	ac = x - 1
	goto aR
az:
	s = 8573924
	t = r
	goto g
aA:
	A = 8573924
	B = a4 + 11112448
	goto m
aB:
	s = 8573925
	t = r
	goto g
aC:
	A = 8573925
	B = af + 11112448
	goto m
aD:
	s = 8573926
	t = r
	goto g
aE:
	A = 8573926
	B = ag + 11112448
	goto m
aF:
	s = 8573927
	t = r
	goto g
w:
	if am == 0 {
		goto b
	}
	h = am
	goto l
h:
	m.StepsLeft = b - 1
	b2 = Fn12448(m, e, G, 57385364, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	am = b2
	goto w
t:
	C = C + 1
	goto aH
aI:
	if ai != 0 {
		goto t
	}
	G = 8643905
	goto h
aS:
	E = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[28]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+E))))
	if ak != a7 {
		goto aU
	}
	if ak == 0 {
		goto aV
	}
aW:
	E = E + 1
	goto aT
aL:
	G = 8719206
	goto h
aK:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[22]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[22]))))
	if bW == bX {
		goto aM
	}
	goto aS
aX:
	F = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[29]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+F))))
	if al != a8 {
		goto aZ
	}
	if al == 0 {
		goto a0
	}
a1:
	F = F + 1
	goto aY
aV:
	G = 8643915
	goto h
aU:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[22]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[22]))))
	if bY == bZ {
		goto aW
	}
	goto aX
a0:
	G = 8719216
	goto h
aZ:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[22]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[22]))))
	if b0 == b1 {
		goto a1
	}
	am = 0
	goto w
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ba != b4 {
		goto b
	}
	goto as
at:
	m.StepsLeft = b - 1
	b5 = Fn12251(m, c, 80)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aq = b5
	goto av
au:
	b8 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bb = m.T0[b8].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(ca) <= 79 {
		goto a2
	}
a3:
	bh = *(*int64)(unsafe.Add(a, _consts[32]))
	if bh <= 0 {
		goto x
	}
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[33])))
	bj = base.I64_extend_i32_s(bb)
	if bh-bj <= bi {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
x:
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	H = m.T0[cb].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[33]))
	ao = ce + cg
	*(*int32)(unsafe.Add(a, _consts[33])) = ao
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(ch) < uint32(ao) {
		goto a5
	}
a6:
	ci = 57636696
	cj = *(*int32)(unsafe.Add(a, _consts[37]))
	ap = cj + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = ap
	ck = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(ap) <= uint32(ck) {
		d = H
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = ap
	d = H
	goto q
a2:
	*(*int32)(unsafe.Add(a, _consts[31])) = 80
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[34])) = 1
	bk = *(*int64)(unsafe.Add(a, _consts[39]))
	if base.B2i32(bk == 0)|base.B2i32(bi < bk-bj) != 0 {
		goto x
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, _consts[36])) = ao
	goto a6
a7:
	if as != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	cK = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cN | 32768
	m.StepsLeft = b - 1
	cO = Fn24556(m, p)
	a = m.M
	b = m.StepsLeft
	au = cO + at
	m.StepsLeft = b - 1
	av = Fn12251(m, c, base.I64_extend_i32_u(au))
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aw = 0
	if base.B2i32(av == aw)|base.B2i32(au == aw) == aw {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn12425(m, l0, d, av)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn12425(m, l0, d, ax)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		aB = ax
		goto y
	}
	m.StepsLeft = b - 1
	cS = Fn24556(m, ay)
	a = m.M
	b = m.StepsLeft
	az = cS + 1
	m.StepsLeft = b - 1
	aA = Fn12251(m, c, base.I64_extend_i32_u(az))
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aA == 0 {
		aB = ax
		goto y
	}
	if az != 0 {
		goto bc
	}
bd:
	aB = aA
y:
	m.StepsLeft = b - 1
	Fn12425(m, l0, d, aB)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cV + 1
	cW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = b - 1
	bd = Fn12426(m, c, d, h, cW, f+44)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cY - 1
	if bd == 0 {
		goto be
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8527715, f+32)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	if g == 0 {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(c1) <= uint32(g) {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(c2) <= uint32(g) {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(g) < uint32(c4) {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = di | 16384
	dj = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if dj == 0 {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	Fn12228(m, c, q)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
bi:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bf
	o = bf
	goto d
aw:
	m.StepsLeft = b - 1
	co = Fn24556(m, ar)
	a = m.M
	b = m.StepsLeft
	as = co + 1
	bl = base.I64_extend_i32_u(as)
	if c != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	cr = Fn12237(m, bl)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	p = cr
bk:
	if p != 0 {
		goto a7
	}
	goto ax
bj:
	m.StepsLeft = b - 1
	cp = Fn12251(m, c, bl)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	p = cp
	goto bk
r:
	cA = *(*int32)(unsafe.Add(a, _consts[24]))
	if cA != 0 {
		goto bl
	}
bm:
	cI = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[cI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
s:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if cy == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn12231(m, c, d)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto b
bl:
	cB = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 57636660
	cF = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = cF - cC
	cG = 57636696
	cH = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cH - 1
	goto bm
a8:
	base.MemoryCopy(m, p, ar, as)
	goto a9
ba:
	base.MemoryCopy(m, av, p, au)
	goto bb
bc:
	base.MemoryCopy(m, aA, ay, az)
	goto bd
be:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	o = cZ
	goto d
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if c6 != 0 {
		goto bn
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c8 != 0 {
		goto bo
	}
bp:
	dg = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto i
bf:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = g
	goto i
bn:
	m.StepsLeft = b - 1
	Fn12231(m, c, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto i
bo:
	c9 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 57636660
	dd = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = dd - da
	de = 57636696
	df = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = df - 1
	goto bp
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(q)+24))
	be = dk - 1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = be
	if be != 0 {
		goto bi
	}
	goto bh
I:
	aC = 8416718
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8517419, f+16)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, e, i, cG, aZ, cH, cI, a0, a1, a2, Z, a3, cJ, a4, a5 int32
	var cK, d, cL, O, a6, cM, cN, a7, cO, cP, cQ, cR, cS, a8, a9, P int32
	var cT, aa, ab, ac, ba, cU, cV, bb, bc, cW, cX, cY, cZ, c0, c1, bd int32
	var c2, be, c3, bf, bg, bh, bi, c4, ad, bj, bk, bl, bm, c5, c6, Q int32
	var ae, bn, bo, bp, af, bq, br, ag, bs, c7, c8, bt, bu, bv, bw, bx int32
	var by, bz, R, c9, da, ah, ai, aj, bA, db, dc, bB, bC, ak, dd, de int32
	var bD, bE, bF, S, al, D, E, df, dg, dh, di, dj, bG, bH, bI, am int32
	var bJ, dk, n, an, bK, dl, dm, dn, do, bL, dp, ao, j, ap, bM, bN int32
	var bO, aq, bP, ar, dq, dr, as, bQ, bR, ds, dt, du, bS, dv, c, dw int32
	var dx, dy, bT, q, bU, at, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, au, dM, dN, k, dO, dP, dQ, dR, dS, dT, bV, dU, dV int32
	var dW, bW, bX, F, dX, dY, dZ, d0, d1, bY, av, d2, d3, d4, d5, G int32
	var bZ, b0, b1, b2, b3, d6, b4, d7, d8, aw, b5, d9, ea, b6, b7, b8 int32
	var T, eb, b9, H, ax, ay, ec, ed, ee, r, u, w, az, aA, I, aB int32
	var v, ef, x, ca, cb, eg, eh, ei, ej, ek, el, cc, aC, aD, cd, em int32
	var en, eo, ce, cf, cg, ep, J, eq, U, l, er, es, aE, ch, ci, et int32
	var eu, ev, ew, V, aF, ex, ey, ez, cj, eA, W, ck, eB, eC, eD, cl int32
	var eE, eF, eG, eH, eI, eJ, K, cm, eK, eL, eM, cn, eN, aG, eO, co int32
	var eP, eQ, eR, eS, eT, cp, eU, eV, cq, eW, cr, eX, eY, eZ, e0, e1 int32
	var cs, e2, e3, aH, aI, aJ, aK, aL, ct, aM, aN, aO, e4, X, cu, aP int32
	var aQ, aR, aS, cv, Y, e5, cw, aT, e6, cx, aU, e7, e8, e9, fa, fb int32
	var fc, fd, fe, cy, ff, fg, fh, fi, fj, fk, aV, cz, cA, cB, cC, cD int32
	var fl, fm, aW, L, fn, fo, fp, fq, fr, fs, cE, ft, fu, fv, fw, fx int32
	var cF, N, fy, fz, fA, fB, fC, y, z, A, B, C, s, o, t, g int32
	var h, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV int32
	var fW, aX, aY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dz, dM, dV, d0, d3, d9, ei, ek, ey, eE, eG, eI, eL, eP, eU, eY
	_, _, _, _, _, _ = e0, e9, fd, fn, fQ, fS
	f = 0
	p = m.G0
	e = p + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cG != 0 {
		s = l1
		o = l2
		t = e
		g = f
		h = i
		goto b
	}
	aZ = l1 + 52
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if cI&1 != 0 {
		goto F
	}
	a5 = aZ
G:
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	d = Fn12412(m, l0, 0, cH, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(a6)+536))
	if cM == 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn12228(m, a6, O)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	cQ = cP | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(cQ)
	if d == 0 {
		s = l1
		o = l2
		t = e
		g = f
		h = i
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cR + 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if cS&2 == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8522394, e)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cY = cX | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cY)
	s = l1
	o = l2
	t = e
	g = f
	h = i
b:
	m.StepsLeft = b - 1
	Fn12667(m, h, s)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if o != 0 {
		goto L
	}
M:
	if g == 0 {
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(h)+364))
	if uint32(fF) <= uint32(g) {
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+356))
	if uint32(fG) <= uint32(g) {
		goto N
	}
	fI = *(*int32)(unsafe.Add(a, uint32(h)+360))
	if uint32(g) < uint32(fI) {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = fJ
	*(*int32)(unsafe.Add(a, uint32(h)+344)) = g
c:
	m.G0 = t - -64
	m.StepsLeft = b
	return
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a1 == 0 {
		goto O
	}
	a2 = -1
	Z = a0 + 12
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = a2 + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a1 != cJ {
		a2 = a3
		Z = Z + 16
		goto P
	}
	a4 = a3
Q:
	a5 = a0 + a4<<4
	goto G
O:
	a4 = -32768
	goto Q
a:
	m.StepsLeft = b
	return
H:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+24))
	a7 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = a7
	if a7 != 0 {
		goto l
	}
	goto I
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cZ == 0 {
		goto R
	}
S:
	be = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if c3&be == 0 {
		goto T
	}
o:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	bk = bf
	bl = d + 43
	bm = base.B2i32(bf == 2)
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int64)(unsafe.Add(a, uint32(c5)+32))
	if fW&16384 == 0 {
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if c6 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bn == 0 {
		goto V
	}
	bo = bn
	bp = 0
	af = ae + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = (bp + bo&223) * -1640531535
	br = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if br != 0 {
		bo = br
		bp = bq
		af = af + 1
		goto W
	}
	ag = bq
X:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	if bs != 0 {
		goto Y
	}
	bu = Q + 60
	bv = Q - -64
Z:
	bw = 57637052
	bx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bx == 0 {
		ak = bw
		goto h
	}
	by = bv
	bz = bx
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(by)))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ag != c9 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ah = da
	ai = ae
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj == bA {
		goto ac
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[22]))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[22]))))
	if db != dc {
		goto p
	}
ad:
	bB = 1
	ah = ah + bB
	ai = ai + bB
	goto ab
J:
	P = a9
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = a8
	ab = cT
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ac == ba {
		goto ag
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[22]))))
	if cU != cV {
		goto ah
	}
ai:
	bb = 1
	aa = aa + bb
	ab = ab + bb
	goto af
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if bc != 0 {
		P = bc
		goto ae
	}
	goto K
ag:
	if ac != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = P
	goto m
q:
	if bF != 1 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	dg = Fn12869(m, l0, d)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		s = l1
		o = l2
		t = e
		g = f
		h = i
		goto b
	}
al:
	m.StepsLeft = b - 1
	di = Fn12941(m, l0, d, al)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		s = l1
		o = l2
		t = e
		g = f
		h = i
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bH == 0 {
		goto am
	}
	bI = -1
	am = bG + 12
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = bI + 1
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bH != dk {
		bI = bJ
		am = am + 16
		goto an
	}
	n = bJ
ao:
	an = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(bK)+372))
	if dl == an {
		ao = f
		goto r
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+201)))
	if dm != 0 {
		ao = f
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	do = *(*int32)(unsafe.Add(a, uint32(bG+n<<4)))
	m.StepsLeft = b - 1
	bL = Fn12837(m, l0, 9, dn, 0, do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if bL == 1 {
		s = l1
		o = l2
		t = e
		g = f
		h = i
		goto b
	}
	ao = bL
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j
	ap = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ap
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != 0 {
		goto ap
	}
	ar = an
aq:
	if E != 0 {
		goto ar
	}
	as = f
	bQ = f
as:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR != 0 {
		c = bR
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ds == 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	bS = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if bS != 0 {
		c = bS
		goto s
	}
	y = l1
	z = l2
	A = e
	B = f
	C = i
d:
	if as == 0 {
		s = y
		o = z
		t = A
		g = B
		h = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+280)) = bQ
	s = y
	o = z
	t = A
	g = B
	h = C
	goto b
T:
	bg = d + 43
	bh = 0
	m.StepsLeft = b - 1
	bi = Fn12939(m, l0, d, 129, bh, bh)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	bj = base.B2i32(ad == 2)
	if bi != 0 {
		bF = ad
		S = be
		al = bi
		D = bg
		E = bj
		goto q
	}
	bk = ad
	bl = bg
	bm = bj
	goto U
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	if bd == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	if c2 == 0 {
		goto o
	}
	goto S
t:
	bF = bk
	S = base.B2i32(bE != 0)
	al = 0
	D = bl
	E = bm
	goto q
u:
	bE = bD
	goto t
g:
	bD = 0
	goto u
av:
	if de != 0 {
		bD = 1
		goto u
	}
	goto g
V:
	ag = 0
	goto X
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	c8 = base.I32_rem_u_s(ag, c7)
	bt = bs + c8<<3
	bu = bt
	bv = bt + 4
	goto Z
h:
	dd = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if dd != 0 {
		goto aw
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+48))
	goto av
ax:
	ak = bw
	goto h
p:
	bC = bz - 1
	if bC != 0 {
		by = R
		bz = bC
		goto aa
	}
	goto ax
ac:
	if aj != 0 {
		goto ad
	}
	ak = R
	goto h
aw:
	bE = 1
	goto t
aj:
	df = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if 0 < df {
		goto al
	}
	goto ak
am:
	n = -32768
	goto ao
ap:
	bN = bM
	bO = an
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if bP != 0 {
		bN = bP
		bO = aq
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aq + ap
	ar = aq
	goto aq
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = dr
	as = l0
	bQ = dq
	goto as
s:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if dw == 0 {
		goto az
	}
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bT != 0 {
		goto aB
	}
	q = l0
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	at = int32(1) << (uint(n) % 32)
	if bU&at != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = int32(int64(at) | int64(bU))
	if n != 1 {
		goto v
	}
	m.StepsLeft = b - 1
	dz = Fn12308(m, q)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
v:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = int32(int64(dB) | int64(at))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	dD = dC | S
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(dD)
	if E != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = aX
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = aX
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	m.StepsLeft = b - 1
	dF = Fn12847(m, p+-44, l2)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 0 {
		y = l1
		z = l2
		A = e
		B = f
		C = i
		goto d
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if dH&1 == 0 {
		k = f
		goto e
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if dI != 0 {
		k = f
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if dJ != 0 {
		k = f
		goto e
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dK&8 != 0 {
		k = f
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	au = dL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = au
	m.StepsLeft = b - 1
	dM = Fn12703(m, c, 72, 0, au)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	k = au
e:
	if (base.B2i32(l2|ao != 0)|S)&1 != 0 {
		goto w
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dO == 1 {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12921(m, l0, n, dP, 1, dQ)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dS&128 == 0 {
		goto aF
	}
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bW == 0 {
		goto aH
	}
	if k != 0 {
		goto aI
	}
	bX = -1
aJ:
	F = bW
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(F)+55)))
	if dX&3 != 2 {
		goto x
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dY&128 == 0 {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	m.StepsLeft = b - 1
	d0 = Fn12704(m, c, 149, dZ, n, bX)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if b0 != 0 {
		F = b0
		goto aK
	}
	N = 0
f:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if fy != 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if fz != 0 {
		goto i
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if fA&2 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn12949(m, l0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
i:
	if k != 0 {
		goto aL
	}
aM:
	y = l1
	z = l2
	A = e
	B = N
	C = i
	goto d
at:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	du = dt | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(du)
	goto au
az:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	dy = dx | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+153)) = uint8(dy)
	goto aA
aB:
	q = bT
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn12942(m, l0, d, l2, j)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = j
	goto aE
w:
	b1 = 1
	b2 = 20
	if S&b1 != 0 {
		goto aN
	}
	b3 = 28
aO:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if int32(uint32(d6&64)>>6) != 0 {
		goto aP
	}
	b4 = b3
aQ:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if d7&128 == 0 {
		goto aR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 == b7 {
		H = b7
		goto z
	}
	T = b8
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(T)+55)))
	if eb&3 == 2 {
		H = T
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if b9 != 0 {
		T = b9
		goto aS
	}
	H = 0
z:
	ax = int32(*(*int16)(unsafe.Add(a, uint32(H)+50)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b6 + ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ay + 1
	m.StepsLeft = b - 1
	ec = Fn12703(m, c, 119, ay, ax)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12943(m, l0, H)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	r = ax
	u = H
	w = ay
	az = f
	aA = ec
	I = b6 + 1
aT:
	aB = 0
	m.StepsLeft = b - 1
	v = Fn12903(m, l0, l1, l2, aB, aB, aB, b4, ap)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if v == 0 {
		y = l1
		z = l2
		A = e
		B = f
		C = i
		goto d
	}
	aY = *(*int64)(unsafe.Add(a, uint32(v)+20))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+46)))
	if x != 1 {
		goto aU
	}
aV:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	if eh&1 != 0 {
		goto aW
	}
aX:
	if k != 0 {
		goto aY
	}
aZ:
	cc = base.I32_wrap_i64(int64(uint64(aY) >> 32))
	if u != 0 {
		goto a0
	}
	cg = 1
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = ep + cg
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = J
	m.StepsLeft = b - 1
	Fn12944(m, c, d, j, -1, J)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if x == 0 {
		goto a1
	}
	U = J
a2:
	m.StepsLeft = b - 1
	l = Fn12251(m, i, base.I64_extend_i32_u(ar+2))
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if l == 0 {
		goto a3
	}
	aE = ar + 1
	if aE != 0 {
		goto a4
	}
a5:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aE))) = uint8(ch)
	ci = base.I32_wrap_i64(aY)
	if ch <= ci {
		goto a6
	}
a7:
	if 0 <= aY {
		goto a8
	}
a9:
	if aA != 0 {
		goto ba
	}
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = ew - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V
	if E != 0 {
		goto j
	}
	if x != 2 {
		goto bc
	}
	m.StepsLeft = b - 1
	aF = Fn12841(m, c, 15)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ey = Fn12945(m, l0, d, 114, 8, j, l, p+-4, p+-8)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aF != cj-1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aF
j:
	cq = 0
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if eW == 1 {
		goto be
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l+(cr-j)))))
	if eX == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	eY = Fn12431(m, c, 27, cr, V, U, r)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
bf:
	aK = l
	aL = U
	ct = r
	aM = V
	aN = 0
	aO = cq
bg:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if e4 != 1 {
		goto bh
	}
	X = aK
	cu = aL
	aP = aM
	aQ = aN
	aR = aO
bi:
	aS = 0
	cv = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cv == aS {
		aT = aS
		goto A
	}
	Y = cv
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == e5 {
		goto bk
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if cw != 0 {
		Y = cw
		goto bj
	}
	aT = aS
A:
	m.StepsLeft = b - 1
	Fn12947(m, l0, d)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cx != 0 {
		goto bl
	}
	aU = l0
bm:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+27)))
	e8 = e7 | 2
	*(*uint16)(unsafe.Add(a, uint32(aU)+27)) = uint16(e8)
	if x != 1 {
		goto B
	}
	m.StepsLeft = b - 1
	e9 = Fn12842(m, c, 123, j)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if fb != 0 {
		goto B
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(fc)
B:
	m.StepsLeft = b - 1
	fd = Fn12834(m, c, 7, 0, 1, cu, aT, -12)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cy <= 0 {
		aV = X
		cz = aP
		cA = aQ
		cB = aR
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fg = 2
	*(*uint16)(unsafe.Add(a, uint32(ff+cy*20-18))) = uint16(fg)
	if aQ == 0 {
		cC = X
		cD = aP
		goto D
	}
	aW = X
	L = aR
bn:
	if u != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn12852(m, c, L)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+83)))
	if fw != 0 {
		goto bp
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cF = fx + L*20
bq:
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = fu
	N = aW
	goto f
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k != 0 {
		goto br
	}
	bV = -1
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	dV = Fn12834(m, c, 149, dT, n, bV, dU, -1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto aG
br:
	bV = k
	goto bs
aH:
	N = 0
	goto f
aI:
	bX = k
	goto aJ
x:
	bY = *(*int32)(unsafe.Add(a, uint32(F)+44))
	av = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(d2 <= av) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = av + 1
		d5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
		G = d5 + av*20
		bZ = 0
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = bZ
		*(*int32)(unsafe.Add(a, uint32(G)+12)) = bZ
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = bY
		*(*int32)(unsafe.Add(a, uint32(G))) = 149
		goto y
	}
	m.StepsLeft = b - 1
	d3 = Fn12430(m, c, 149, bY, n, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto y
aN:
	b3 = b2
	goto aO
aP:
	b4 = b2
	goto aQ
aR:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw
	b5 = 0
	m.StepsLeft = b - 1
	d9 = Fn12703(m, c, 76, b5, aw)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	r = b1
	u = b5
	w = f
	az = aw
	aA = f
	I = 0
	goto aT
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ca != 0 {
		goto bt
	}
	cb = l0
bu:
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+20)) = uint8(eg)
	goto aV
bt:
	cb = ca
	goto bu
aW:
	m.StepsLeft = b - 1
	ei = Fn12842(m, c, 145, j)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	ek = Fn12703(m, c, 87, k, 1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aZ
D:
	m.StepsLeft = b - 1
	Fn12905(m, c, cD)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12914(m, v)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	N = cC
	goto f
C:
	if cA != 0 {
		aW = aV
		L = cB
		goto bn
	}
	cC = aV
	cD = cz
	goto D
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	Fn12948(m, l0, d, al, fh, fi, aL, ct, base.B2i32(fj == 0), 11, x, cc)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aV = aK
	cz = aM
	cA = aN
	cB = aO
	goto C
k:
	aK = aH
	aL = K
	ct = cm
	aM = 0
	aN = aI
	aO = aJ
	goto bg
bv:
	cs = 0
	m.StepsLeft = b - 1
	e2 = Fn12704(m, c, 47, az, cs, K)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aH = cs
	aI = 1
	aJ = e2
	goto k
bw:
	m.StepsLeft = b - 1
	e0 = Fn12703(m, c, 135, w, K)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aH = 0
	aI = aG
	aJ = cn
	goto k
bc:
	m.StepsLeft = b - 1
	eU = Fn12945(m, l0, d, 114, 8, j, l, p+-4, p+-8)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto j
bd:
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+83)))
	if eS != 0 {
		goto bx
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cp = eT + aF*20
by:
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = cj
	goto j
E:
	m.StepsLeft = b - 1
	Fn12914(m, v)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if E == 0 {
		goto bz
	}
bA:
	if u == 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	cn = Fn12842(m, c, 35, w)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aG = 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if eO != aG {
		goto bw
	}
	co = 0
	m.StepsLeft = b - 1
	eP = Fn12704(m, c, 95, w, co, K)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aH = co
	aI = aG
	aJ = cn
	goto k
a1:
	m.StepsLeft = b - 1
	eI = Fn12703(m, c, 160, az, J)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	K = J
	cm = cg
	goto E
bB:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = eA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = W
	ck = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ck != 0 {
		goto bC
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	eC = Fn12946(m, eB, u)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cl = eC
bD:
	m.StepsLeft = b - 1
	eE = Fn12834(m, c, 98, I, r, W, cl, r)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eG = Fn12431(m, c, 140, w, W, I, r)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	K = W
	cm = 0
	goto E
a0:
	if 0 < r {
		goto bE
	}
bF:
	if x == 0 {
		goto bB
	}
	U = I
	goto a2
bE:
	aC = 0
	aD = I
	cd = r
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(u)+4))
	en = int32(*(*int16)(unsafe.Add(a, uint32(em+aC))))
	m.StepsLeft = b - 1
	Fn12944(m, c, d, j, en, aD)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ce = 1
	cf = cd - ce
	if cf != 0 {
		aC = aC + 2
		aD = aD + ce
		cd = cf
		goto bG
	}
	goto bF
a3:
	m.StepsLeft = b - 1
	Fn12914(m, v)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	y = l1
	z = l2
	A = e
	B = f
	C = i
	goto d
a4:
	base.MemoryFill(m, l, int32(1), aE)
	goto a5
a6:
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(l+(ci-j)))) = uint8(et)
	goto a7
a8:
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(l+(cc-j)))) = uint8(eu)
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn12904(m, c, aA)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto bb
bC:
	cl = ck
	goto bD
bz:
	m.StepsLeft = b - 1
	eL = Fn12945(m, l0, d, 114, 8, j, 0, p+-4, p+-8)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto bA
bx:
	cp = 57637072
	goto by
be:
	X = l
	cu = U
	aP = V
	aQ = 0
	aR = cq
	goto bi
bk:
	aT = Y
	goto A
bl:
	aU = cx
	goto bm
bo:
	m.StepsLeft = b - 1
	fn = Fn12703(m, c, 39, w, L+1)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+83)))
	if fr != 0 {
		goto bH
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cE = fs + L*20
bI:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = fp
	N = aW
	goto f
bH:
	cE = 57637072
	goto bI
bp:
	cF = 57637072
	goto bq
aL:
	m.StepsLeft = b - 1
	Fn12950(m, c, k, 8763221)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto aM
L:
	m.StepsLeft = b - 1
	Fn12232(m, h, o)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto M
n:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+536))
	if fK != 0 {
		goto bJ
	}
	fM = *(*int32)(unsafe.Add(a, _consts[24]))
	if fM != 0 {
		goto bK
	}
bL:
	fU = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[fU].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto c
N:
	fH = *(*int32)(unsafe.Add(a, uint32(h)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = fH
	*(*int32)(unsafe.Add(a, uint32(h)+352)) = g
	goto c
bJ:
	m.StepsLeft = b - 1
	Fn12231(m, h, g)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto c
bK:
	fN = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 57636660
	fR = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = fR - fO
	fS = 57636696
	fT = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = fT - 1
	goto bL
}
func Fn13073(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ci, d, C, cj, e, ck, aP, t, V, D, u, j, W, E, aQ int32
	var aR, cl, p, aS, k, X, Y, cm, cn, co, aT, aU, aV, cp, cq, l int32
	var aW, Z, aX, F, aY, aa, G, f, aZ, q, a0, cr, cs, ct, cu, cv int32
	var a1, cw, cx, ab, cy, cz, cA, ac, cB, a2, a3, ad, a4, a5, a6, cC int32
	var a7, ae, a8, a9, af, ag, ah, ba, cD, cE, bb, bc, n, H, bd, cF int32
	var ai, aj, v, ak, be, cG, cH, cI, cJ, c, cK, al, am, cL, bf, I int32
	var cM, J, bg, bh, K, bi, bj, bk, bl, bm, bn, bo, an, bp, bq, br int32
	var bs, L, bt, ao, ap, N, O, aq, bu, cN, r, o, ar, g, bv, cO int32
	var bw, i, bx, w, cP, by, cQ, cR, cS, cT, cU, P, bz, cV, as, cW int32
	var bA, cX, cY, bB, at, bC, cZ, c0, h, au, av, aw, ax, bD, ay, bE int32
	var bF, x, Q, bG, B, az, bH, c1, c2, c3, c4, bI, c5, c6, bJ, c7 int32
	var R, bK, bL, c8, c9, bM, da, aA, db, dc, dd, de, bN, bO, df, dg int32
	var dh, bP, di, dj, aB, bQ, bR, bS, dk, aC, y, S, bT, dl, aD, aE int32
	var bU, bV, bW, aF, aG, bX, bY, bZ, dm, b0, b1, b2, dn, b3, do, b4 int32
	var T, aH, aI, b5, b6, dp, dq, dr, b7, aJ, b8, ds, dt, z, du, dv int32
	var aK int32
	var dw, b9, aL, ca, aM, cb, cc, aN, dx, cd, dy, ce, cf, cg, U, dz int64
	var aO, ch, s, dA int64
	_, _ = cs, c2
	A = 0
	ci = m.G0
	d = ci - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aP = cj + ck*48
	t = aP + 8
	V = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto q
	}
	F = A
r:
	aY = 0
	if D == aY {
		aj = A
		v = aY
		goto g
	}
	aa = 0
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G <= aa {
		n = aa
		goto c
	}
	f = aa
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = D + 8 + f<<4
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7826
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cr)
	if q == a0 {
		goto e
	}
	m.StepsLeft = b - 1
	cs = Fn12416(m, d+4, q)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if cu != 0 {
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if cv&2 != 0 {
		n = f
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 != 114 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cy != 168 {
		n = f
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cz != cA {
		n = f
		goto c
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+32)))
	*(*uint16)(unsafe.Add(a, uint32(q)+32)) = uint16(ac)
	if ac < 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a2 = cB + ac&65535*12
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+10)))
	if a3&512 != 0 {
		goto u
	}
	ae = 0
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a8 == 0 {
		n = f
		goto c
	}
	if ae != 0 {
		goto w
	}
	a9 = 11115904
x:
	af = a8
	ag = a9
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == ba {
		goto z
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[22]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[22]))))
	if cD != cE {
		n = f
		goto c
	}
A:
	bb = 1
	af = af + bb
	ag = ag + bb
	goto y
q:
	W = A
	E = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 0 < aQ {
		goto C
	}
	Z = W
D:
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aX != 0 {
		W = Z
		E = aX
		goto B
	}
	F = Z
	goto r
C:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+24))
	p = cl
	aS = aQ
	k = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = p + 10
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cm = Y & 65471
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if cn != aR {
		l = k
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(p+32)))
	if dw&l2 != 0 {
		l = k
		goto d
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(p+12))))
	if base.B2i32(co&63487 == 0)|Y&128 != 0 {
		l = k
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if aT&88 == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV&3 == 0 {
		l = k
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	if cp != aR {
		l = k
		goto d
	}
	if aT&24 == 0 {
		goto h
	}
	if aV&2 != 0 {
		l = k
		goto d
	}
h:
	cq = Y | 64
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cq)
	l = k + 1
d:
	aW = aS - 1
	if aW != 0 {
		p = p + 48
		aS = aW
		k = l
		goto E
	}
	Z = l
	goto D
g:
	ak = F*24 + v<<3 + 92
	b9 = base.I64_extend_i32_u(ak)
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cI = Fn12237(m, b9)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	c = cI
G:
	if c == 0 {
		goto H
	}
	if ak != 0 {
		goto I
	}
J:
	aL = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	al = c + F<<2 + 92
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	am = al + F*12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am + v<<3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	if cL&128 == 0 {
		goto i
	}
	bf = V + 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bf)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(I)+55)))
	if cM&3 != 2 {
		bf = I + 20
		goto K
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if J == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh = 0
	if J != 1 {
		goto L
	}
	cb = aL
	bp = bh
M:
	bq = 63
	br = int32(*(*int16)(unsafe.Add(a, uint32(bg+bp<<1))))
	if bq <= br {
		goto N
	}
	bs = br
O:
	cc = int64(1)<<(uint(base.I64_extend_i32_u(bs))%64) | cb
P:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
i:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	if j == L {
		goto Q
	}
	ao = 0
	ap = ao
	N = ao
	O = j
	aq = ao
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if 0 < bu {
		goto S
	}
	ax = ap
	bD = N
	ay = aq
T:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bE != 0 {
		ap = ax
		N = bD
		O = bE
		aq = ay
		goto R
	}
	bF = ax
	x = ay
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if 0 < v {
		goto V
	}
	bL = L
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	c9 = c8 & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(c9)
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1024
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bM)
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	db = Fn13104(m, da, e, aA)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto X
	}
	bN = x & 65535
	bO = d + 4
	m.StepsLeft = b - 1
	df = Fn13119(m, l0, l1, -1, 0, c, bN, bO, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if dh != 0 {
		goto Y
	}
	aB = df
Z:
	if aB != 0 {
		z = aB
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = l1 ^ -1
	dx = *(*int64)(unsafe.Add(a, uint32(e)))
	cd = aN & dx
	if cd == 0 {
		goto aa
	}
ab:
	if bQ != 0 {
		goto ac
	}
	aC = 0
	cf = 0
ad:
	cg = 0
	y = aC
	S = aC
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA <= 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = -1
	aD = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(dl+aD*12)+8))
	if bT <= aE {
		goto ag
	}
	bY = j
	bZ = aE
ah:
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	dz = *(*int64)(unsafe.Add(a, uint32(dm+bZ*48)+32))
	aO = dz & aN
	if uint64(aO) < uint64(U) {
		goto ai
	}
	ch = U
aj:
	if uint64(cg) < uint64(aO) {
		goto ak
	}
	s = U
al:
	b0 = aD + 1
	if b0 != aA {
		U = s
		aD = b0
		goto af
	}
	if s == -1 {
		goto j
	}
	if base.B2i32(s == cd)|base.B2i32(s == cf) != 0 {
		T = 0
		aH = y
		aI = S
		goto k
	}
	b1 = 0
	m.StepsLeft = b - 1
	b2 = Fn13119(m, l0, l1, l1|s, b1, c, x&65535, d+4, b1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(e)))
	if dA != l1 {
		T = b2
		aH = y
		aI = S
		goto k
	}
	b3 = 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if do != 0 {
		goto am
	}
	b4 = b3
an:
	T = b2
	aH = b4
	aI = b3
k:
	if T == 0 {
		cg = s
		y = aH
		S = aI
		goto ae
	}
	z = T
f:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn13118(m, du, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aK = z
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return aK
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(C)+40)))
	bd = int32(uint32(H)>>9) & 1
	if H&128 == 0 {
		goto n
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(t)+13)))
	if cF < 0 {
		goto n
	}
	ai = bd | 2
o:
	aj = ai
	v = G
	goto g
c:
	if G != n {
		aj = A
		v = 0
		goto g
	}
	goto m
e:
	bc = f + 1
	if bc != G {
		f = bc
		goto s
	}
	goto m
a:
	m.StepsLeft = b
	return 0
t:
	if a1 != 168 {
		n = f
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cw == cx {
		goto e
	}
	n = f
	goto c
u:
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	a4 = Fn24556(m, ad)
	a = m.M
	b = m.StepsLeft
	a5 = a4 + ad
	if a3&4 != 0 {
		goto ao
	}
	a7 = a5
ap:
	ae = a7 + 1
	goto v
ao:
	a6 = 1
	m.StepsLeft = b - 1
	cC = Fn24556(m, a5+a6)
	a = m.M
	b = m.StepsLeft
	a7 = cC + ad + a4 + a6
	goto ap
w:
	a9 = ae
	goto x
z:
	if ah != 0 {
		goto A
	}
	goto e
n:
	if H&64 != 0 {
		ai = base.B2i32(bd == 0)
		goto o
	}
	ai = H << 23 >> 31 & 3
	goto o
F:
	m.StepsLeft = b - 1
	cG = Fn12251(m, be, b9)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	c = cG
	goto G
H:
	m.StepsLeft = b - 1
	Fn12290(m, u, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aK = 7
	goto l
I:
	base.MemoryFill(m, c, int32(0), ak)
	goto J
L:
	ca = aL
	K = bg
	bi = bh
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 63
	bk = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if bj <= bk {
		goto ar
	}
	bl = bk
as:
	bm = 63
	bn = int32(*(*int16)(unsafe.Add(a, uint32(K+2))))
	if bm <= bn {
		goto at
	}
	bo = bn
au:
	aM = int64(1)<<(uint(base.I64_extend_i32_u(bl))%64) | ca | int64(1)<<(uint(base.I64_extend_i32_u(bo))%64)
	an = bi + 2
	if J&65534 != an {
		ca = aM
		K = K + 4
		bi = an
		goto aq
	}
	if J&1 == 0 {
		cc = aM
		goto P
	}
	cb = aM
	bp = an
	goto M
ar:
	bl = bj
	goto as
at:
	bo = bm
	goto au
N:
	bs = bq
	goto O
Q:
	bt = 0
	bF = bt
	x = bt
	goto U
S:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+24))
	r = cN
	o = ap
	ar = N
	g = aq
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(r+10))))
	if bv&64 != 0 {
		goto aw
	}
	au = o
	av = g
ax:
	aw = ar + 1
	if aw < bu+N {
		r = r + 48
		o = au
		ar = aw
		g = av
		goto av
	}
	ax = au
	bD = aw
	ay = av
	goto T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bw = 12
	i = al + o*bw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(r+bw))))
	w = bx & 16383
	if w == 1 {
		goto ay
	}
	if w == 64 {
		goto az
	}
	if w&384 != 0 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bx)
	if w&60 == 0 {
		h = g
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bz == 176 {
		goto aB
	}
	as = bz
aC:
	if as != 177 {
		goto aD
	}
	bA = P
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY < 2 {
		h = g
		goto b
	}
	if o < 16 {
		goto aF
	}
	bB = 0
aG:
	at = bB | g
	bC = w - 4
	if bC != 0 {
		goto aH
	}
	c0 = 32
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(c0)
	h = at
b:
	au = o + 1
	av = h
	goto ax
ay:
	if 0 <= base.I32_extend16_s(bv) {
		goto aI
	}
aJ:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cQ)
	h = g
	goto b
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if o < 32 {
		goto aK
	}
	by = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cP | by
	goto aJ
aK:
	by = int32(1) << (uint(o) % 32)
	goto aL
az:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r+15))))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cR)
	h = g
	goto b
aA:
	if w != 256 {
		cT = 72
		*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cT)
		h = g
		goto b
	}
	cS = 71
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cS)
	h = g
	goto b
aB:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	as = cV
	goto aC
aD:
	if as != 139 {
		h = g
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bA = cW
	goto aE
aF:
	bB = int32(1) << (uint(o) % 32)
	goto aG
aH:
	if bC != 12 {
		h = at
		goto b
	}
	cZ = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cZ)
	h = at
	goto b
V:
	Q = D + 16
	bG = v
	B = L
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7826
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(c1)
	if az == bH {
		R = B
		goto p
	}
	m.StepsLeft = b - 1
	c2 = Fn12416(m, d+4, az)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if c4 != 0 {
		R = B
		goto p
	}
	bI = am + B<<3
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(az)+32)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bJ = 1
	c7 = c6 & bJ
	*(*uint8)(unsafe.Add(a, uint32(bI)+4)) = uint8(c7)
	R = B + bJ
p:
	bK = bG - 1
	if bK != 0 {
		Q = Q + 16
		bG = bK
		B = R
		goto aM
	}
	bL = R
	goto W
X:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn13118(m, dd, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aK = 7
	goto l
Y:
	bP = 0
	m.StepsLeft = b - 1
	di = Fn13119(m, l0, l1, -1, bP, c, bN, bO, bP)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aB = di
	goto Z
aa:
	bR = 0
	if bQ == bR {
		z = bR
		goto f
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	bS = Fn13119(m, l0, l1, -1, 1, c, x&65535, d+4, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if bS != 0 {
		z = bS
		goto f
	}
	dy = *(*int64)(unsafe.Add(a, uint32(e)))
	ce = dy & aN
	aC = base.B2i32(ce == 0)
	cf = ce
	goto ad
aN:
	b5 = 0
	if S == b5 {
		goto aO
	}
	aJ = b5
	b8 = y
aP:
	if aJ|b8 != 0 {
		z = aJ
		goto f
	}
	m.StepsLeft = b - 1
	ds = Fn13119(m, l0, l1, l1, 1, c, x&65535, d+4, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	z = ds
	goto f
j:
	goto aN
ag:
	bU = j
	bV = bT
	bW = aE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bW - bV
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bX <= aF {
		bU = aG
		bV = bX
		bW = aF
		goto aQ
	}
	bY = aG
	bZ = aF
	goto ah
ai:
	ch = aO
	goto aj
ak:
	s = ch
	goto al
am:
	b4 = y
	goto an
aO:
	b6 = 0
	m.StepsLeft = b - 1
	dp = Fn13119(m, l0, l1, l1, b6, c, x&65535, d+4, b6)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dr != 0 {
		goto aR
	}
	b7 = 1
aS:
	aJ = dp
	b8 = b7
	goto aP
aR:
	b7 = y
	goto aS
}
func Fn13131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, bp, bq, br, bs, bt, b, X, aw, ax, B, ay, e, f, az int32
	var bu, bv, aA, C, o, bw, D, bx, E, aB, by, aC, bz, bA, bB, bC int32
	var p, bD, aD, aE, bE, bF, bG, bH, q, aF, r, bI, aG, bJ, aH, aI int32
	var bK, l, bL, aJ, Y, bM, bN, bO, bP, s, F, bQ, bR, bS, bT, G int32
	var H, Z, bU, t, bV, bW, bX, I, bY, aK, bZ, b0, b1, J, aL, b2 int32
	var aM, aa, b3, b4, b5, b6, K, aN, ab, b7, b8, b9, ca, u, aO, ac int32
	var aP, ad, cb, cc, cd, ce, v, cf, aQ, aR, ae, cg, ch, ci, cj, w int32
	var aS, aT, af, ck, cl, cm, aU, cn, x, aV, ag, co, aW, cp, cq, cr int32
	var L, aX, cs, ct, cu, aY, cv, cw, cx, cy, aZ, a0, a1, ah, cz, cA int32
	var cB, cC, N, cD, cE, y, a2, cF, h, a3, cG, a4, a5, cH, a6, a7 int32
	var a8, j, a9, ba, z, ai, aj, cI, O, ak, cJ, al, cK, cL, cM, cN int32
	var A, bb, bc, P, bd, be, cO, am, cP, Q, cQ, cR, cS, an, R, bf int32
	var cT, S, cU, cV, cW, cX, T, cY, cZ, c0, bg, i, k, c1, ao, c2 int32
	var c3, c4, bh, c5, c6, c7, bi, c8, c9, bj, ap, da, db, aq, U, dc int32
	var dd, de, df, V, W, bk, ar, dg, dh, di, dj, n, as, g, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, bl, dF, at, dG, dH, dI, dJ, bm, dK, au, dL, dM, dN int32
	var dO, dP, bn, dQ, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bF, bN, b4, b8, cc, ch, cl, cp, cA, cL, c8, dh, dx, dz
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av == 0 {
		goto p
	}
	b = av
q:
	if l1 != 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bp == 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	bs = Fn12417(m, d)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = bs
	goto q
t:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	br = bq | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(br)
	goto u
a:
	m.StepsLeft = c
	return
r:
	if l3 != 0 {
		goto v
	}
	X = 166
w:
	if l3 != 0 {
		goto x
	}
	aw = 32
y:
	ax = 1
	B = d + 132
	ay = l4 + ax
	e = l1
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+44))
	az = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if bu != 0 {
		r = az
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if aA == 0 {
		r = az
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	if C <= 0 {
		r = C
		goto e
	}
	o = 0
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bx == 11134656 {
		goto C
	}
	E = D
D:
	aB = o + l4
	by = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aC = o + by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz <= E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = bC + E*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(p))) = 95
f:
	aF = o + 1
	if C != aF {
		o = aF
		goto A
	}
	r = C
e:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bI == 0 {
		goto F
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aG == 0 {
		goto G
	}
	aI = aG - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aI)
	bK = *(*int32)(unsafe.Add(a, uint32(B+aI&255<<2)))
	l = bK
H:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aJ = bL + r
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM <= Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = bP + Y*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = 95
J:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bQ <= F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = bT + F*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = 17
	H = F
L:
	if l == 0 {
		t = H
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(Z) {
		t = H
		goto g
	}
	bU = Z + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(B+Z<<2))) = l
	t = H
g:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bV != 0 {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bW&16 == 0 {
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bX == 91 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bY <= I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = b1 + I*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(J))) = 51
	aL = I
N:
	if l3 == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck <= af {
		goto P
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + aU
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cn + af*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(x))) = 64791
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co <= ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cr + ag*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(L))) = 131
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+83)))
	if ct != 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = cu + aX*20 - 40
U:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = cy + aL*20
W:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cv
b:
	if t != 0 {
		goto X
	}
Y:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bo != 0 {
		e = bo
		goto z
	}
	goto s
v:
	X = 165
	goto w
x:
	aw = 36
	goto y
C:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aD = bD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bE <= D {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bH + D*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(q))) = 95
	goto f
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = bw
	goto D
E:
	m.StepsLeft = c - 1
	bA = Fn12430(m, b, 95, l2, aC, aB)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto f
Z:
	m.StepsLeft = c - 1
	bF = Fn12430(m, b, 95, aE, aD, ay)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
F:
	t = 0
	goto g
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aH = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aH
	l = aH
	goto H
I:
	m.StepsLeft = c - 1
	bN = Fn12430(m, b, 95, l2, aJ, l)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = c - 1
	bR = Fn12430(m, b, 17, l, 0, 1)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	H = bR
	goto L
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a0 != 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cD == 7907 {
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if cE == 0 {
		i = l4
		k = r
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	h = *(*int32)(unsafe.Add(a, uint32(cF)))
	if h == 1 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h <= a6 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a8 + h
	j = a8 + 1
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba <= 0 {
		i = j
		k = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = a9 + 8
	aj = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	O = j + aj
	m.StepsLeft = c - 1
	ak = Fn12967(m, d, cI, O)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if ak == O {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)+108))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if cK <= al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+108)) = al + 1
	cN = *(*int32)(unsafe.Add(a, uint32(z)+104))
	A = cN + al*20
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(A))) = 82
k:
	bc = aj + 1
	if ba != bc {
		ai = ai + 16
		aj = bc
		goto ad
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P <= y {
		i = j
		k = h
		goto d
	}
	bd = 1
	be = y + bd
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+83)))
	if (P-y)&bd != 0 {
		goto af
	}
	an = y
ag:
	if be == P {
		i = j
		k = h
		goto d
	}
	R = an * 20
	bf = P - an
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if am == 0 {
		goto ai
	}
	S = 57637072
aj:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cU != 95 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cV != cW {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l2
l:
	if am == 0 {
		goto ak
	}
	T = 57637072
al:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cY != 95 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cZ != c0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l2
m:
	bg = bf - 2
	if bg != 0 {
		R = R + 40
		bf = bg
		goto ah
	}
	i = j
	k = h
d:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c1&32 != 0 {
		goto am
	}
an:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bj != 0 {
		goto ao
	}
	ap = d
ap:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+27)))
	db = da | 2
	*(*uint16)(unsafe.Add(a, uint32(ap)+27)) = uint16(db)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if aq == 0 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dc <= U {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = df + U*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(V))) = 60
	W = U
n:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dg <= ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = dj + ar*20
	as = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(as)
at:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dk != 0 {
		goto au
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = dD + dE*20
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = f
	dF = 248
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(dF)
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < at {
		goto av
	}
aw:
	if W != 0 {
		goto ax
	}
ay:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if dK == 0 {
		goto b
	}
	if k == 1 {
		goto az
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k <= dM {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	goto b
M:
	aK = 0
	m.StepsLeft = c - 1
	bZ = Fn12430(m, b, 51, l4, aK, aK)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aL = bZ
	goto N
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aM = b2 + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= aa {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = b6 + aa*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(K))) = 87
aB:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b7 <= ab {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = ca + ab*20
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(u))) = 82
aD:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aP = ac + 2
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb <= ad {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = ce + ad*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v))) = 98
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aQ = cf + 2
	aR = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg <= ae {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = cj + ae*20
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(w))) = 140
	goto j
aA:
	m.StepsLeft = c - 1
	b4 = Fn12430(m, b, 87, aM, 1, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	b8 = Fn12430(m, b, 82, l4, aN, 0)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aD
aE:
	m.StepsLeft = c - 1
	cc = Fn12430(m, b, 98, ac, 2, aP)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	ch = Fn12430(m, b, 140, aR, aQ, 0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto j
P:
	m.StepsLeft = c - 1
	cl = Fn12418(m, b, 23, aT, 0, l4, 1)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto Q
R:
	aW = 0
	m.StepsLeft = c - 1
	cp = Fn12430(m, b, 131, aV, aW, aW)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto S
T:
	aY = 57637072
	goto U
V:
	aZ = 57637072
	goto W
aa:
	a1 = a0 + (l3 ^ ax)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(cz <= ah) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
		cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
		N = cC + ah*20
		*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(N)+4)) = a1
		*(*int32)(unsafe.Add(a, uint32(N))) = 87
		goto b
	}
	m.StepsLeft = c - 1
	cA = Fn12430(m, b, 87, a1, 1, 0)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
ab:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if a3 != 0 {
		a5 = a3 - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a5)
		cH = *(*int32)(unsafe.Add(a, uint32(B+a5&255<<2)))
		j = cH
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a4 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a4
	j = a4
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6 - h
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a7 + h
	j = a7
	goto i
ae:
	m.StepsLeft = c - 1
	cL = Fn12430(m, z, 82, ak, O, 0)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto k
af:
	if am == 0 {
		goto aH
	}
	Q = 57637072
aI:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cQ != 95 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cR != cS {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l2
o:
	an = be
	goto ag
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = cP + y*20
	goto aI
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = cT + R
	goto aj
ak:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = cX + R + 20
	goto al
am:
	ao = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	m.StepsLeft = c - 1
	bh = Fn12454(m, d, c4)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bh != 0 {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bi = c7
aK:
	m.StepsLeft = c - 1
	c8 = Fn12834(m, b, 86, ao, ao, ao, bi, -2)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto an
aJ:
	bi = bh
	goto aK
ao:
	ap = bj
	goto ap
aq:
	W = 0
	goto n
ar:
	m.StepsLeft = c - 1
	dd = Fn12430(m, b, 60, aq, 0, 1)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	W = dd
	goto n
as:
	m.StepsLeft = c - 1
	dh = Fn12430(m, b, X, l3, i, bk)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto at
au:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dl&16 == 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(dm) <= uint32(f) {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(dn) <= uint32(f) {
		goto aM
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if !(uint32(f) < uint32(dp)) {
		dq = *(*int32)(unsafe.Add(a, uint32(g)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = dq
		*(*int32)(unsafe.Add(a, uint32(g)+344)) = f
		goto c
	}
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if dr != 0 {
		goto aN
	}
	dt = *(*int32)(unsafe.Add(a, _consts[24]))
	if dt != 0 {
		goto aO
	}
aP:
	dB = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = c - 1
	m.T0[dB].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
aM:
	do = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = f
	goto c
aN:
	m.StepsLeft = c - 1
	Fn12231(m, g, f)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aO:
	du = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = 57636660
	dy = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = dy - dv
	dz = 57636696
	dA = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = dA - 1
	goto aP
av:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(dG+at*20-18))) = uint16(k)
	goto aw
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+83)))
	if dI != 0 {
		goto aQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = dJ + W*20
aR:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = at
	goto ay
aQ:
	bm = 57637072
	goto aR
az:
	if i == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(au) {
		goto b
	}
	dL = au + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(B+au<<2))) = i
	goto b
X:
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+83)))
	if dO != 0 {
		goto aS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = dP + t*20
aT:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = dQ
	goto Y
aS:
	bn = 57637072
	goto aT
}
func Fn15243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a9, dm, b, d, ba, E, f, dn, bb, bc, do, bd, dp, e, be, F int32
	var dq, dr, ds, dt, du, dv, dw, dx, n, dy, bf, bg, dz, bh, bi, dA int32
	var bj, bk, bl, bm, bn, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, bo, dR, dS, ae, dT, dU, dV, bp, bq, dW, dX int32
	var dY, dZ, br, bs, d0, af, d1, d2, d3, d4, d5, d6, bt, ag, bu, d7 int32
	var d8, d9, ea, eb, ec, ah, u, r, ai, G, H, I, J, aj, ak, al int32
	var am, K, an, ao, L, ap, aq, bv, ar, as, at, au, bw, bx, ed, ee int32
	var by, ef, bz, bA, eg, av, bB, aw, eh, ei, v, bC, ax, ay, s, ej int32
	var ek, el, em, en, eo, ep, eq, w, N, er, es, az, bD, bE, o, bF int32
	var x, bG, bH, p, k, O, et, aA, aB, bI, aC, bJ, bK, aD, P, eu int32
	var aE, aF, bL, aG, bM, bN, ev, ew, i, j, aH, ex, ey, ez, bO, eA int32
	var eB, bP, eC, eD, aI, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aJ int32
	var aK, eO, eP, eQ, Q, eR, bQ, eS, eT, eU, eV, eW, eX, aL, bR, bS int32
	var eY, eZ, e0, bT, e1, e2, bU, bV, e3, e4, e5, aM, e6, bW, bX, e7 int32
	var e8, bY, e9, fa, fb, fc, y, fd, fe, bZ, ff, aN, fg, fh, fi, fj int32
	var fk, fl, aO, fm, b0, fn, fo, b1, b2, fp, fq, fr, fs, b3, ft, fu int32
	var fv, fw, fx, aP, aQ, b4, l, fy, fz, fA, fB, z, b5, aR, b6, A int32
	var b7, b8, b9, ca, R, cb, cc, h, cd, fC, ce, cf, fD, cg, fE, ch int32
	var fF, ci, fG, cj, fH, ck, fI, cl, fJ, cm, cn, co, B, cp, fK, cq int32
	var fL, cr, fM, fN, cs, ct, cu, cv, cw, fO, cx, fP, cy, C, cz, cA int32
	var cB, D, t, aS, S, T, U, V, aT, aU, aV, aW, W, aX, aY, X int32
	var aZ, a0, cC, a1, a2, a3, a4, cD, a5, fQ, fR, fS, fT, q, cE, a6 int32
	var Y, cF, a7, fU, a8, fV, fW, fX, fY, g int32
	var fZ, f0, cG, cH, cI, cJ, f1, cK, f2, f3, f4, cL, cM, cN, cO, f5 int64
	var cP, f6, f7, cQ, Z, cR, cS, cT, cU, f8, cV, aa, cW, cX, cY, cZ int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, c0, c1, ab, ac, ad int64
	var c2, c3, c4, c5, gk, gl, c6, c7, c8, c9, gm, gn, gp, da, gq, db int64
	var dc, dd, de, gr, gs, df, gt, dg, dh, di, dj, gu, gv, dk, gw, gx int64
	var gy, dl, gz int64
	_, _ = et, eu
	a9 = 0
	dm = m.G0
	b = dm - 1488
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+608))
	E = *(*int32)(unsafe.Add(a, uint32(ba)+40))
	f = *(*int32)(unsafe.Add(a, uint32(d)+760))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+1500))
	if dn == 65535 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+1192))
	if bb == 0 {
		goto l
	}
	if l2 == 0 {
		goto t
	}
	bc = 6
	do = *(*int32)(unsafe.Add(a, uint32(f)+1196))
	if uint32(do) < uint32(l2) {
		g = bc
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb+l2<<1))))
	if bd != 0 {
		e = bd
		goto g
	}
	g = bc
b:
	m.G0 = b + 1488
	m.StepsLeft = c
	return g
g:
	if l3&8 != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if be == -1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if dq&32767 != 0 {
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if dr&128 != 0 {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(F)+104))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+580))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, be, e, l3, ds, l0+76, b+708)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto d
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+710)))
	n = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dx << (uint(n) % 32)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+708)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dy << (uint(n) % 32)
	bf = int32(*(*int16)(unsafe.Add(a, uint32(b)+712)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bf << (uint(n) % 32)
	bg = int32(*(*int16)(unsafe.Add(a, uint32(b)+714)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg << (uint(n) % 32)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+716)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dz << (uint(n) % 32)
	bh = int32(*(*int16)(unsafe.Add(a, uint32(b)+718)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bh << (uint(n) % 32)
	bi = int32(*(*int16)(unsafe.Add(a, uint32(b)+720)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bi << (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1651078259
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+722)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dA << (uint(n) % 32)
	bj = l3 & 16
	if bj != 0 {
		goto u
	}
	bk = bg
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bk
	if bj != 0 {
		goto w
	}
	bl = bf
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bl
	bm = b + 32
	bn = b + 52
	dB = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+168))
	m.StepsLeft = c - 1
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 0, e, bm, bn)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if dF == 0 {
		goto m
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+342)))
	if dG == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+168))
	m.StepsLeft = c - 1
	m.T0[dI].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bm, bn)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dK
c:
	g = 0
	goto b
l:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(dp) <= uint32(l2) {
		g = 6
		goto b
	}
	e = l2
	goto g
t:
	e = 0
	goto g
d:
	if l3&16384 != 0 {
		g = 6
		goto b
	}
	if l3&17825792 != 1048576 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+932))
	if dQ == 0 {
		goto h
	}
	bo = 36
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if dR == 0 {
		g = bo
		goto b
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if dS == 0 {
		g = bo
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+188))
	m.StepsLeft = c - 1
	dU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto h
	}
	fZ = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1398163232
	bp = 0
	bq = b + 708
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	m.StepsLeft = c - 1
	m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, bp, e, bq, b+52)
	a = m.M
	c = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	m.StepsLeft = c - 1
	m.T0[dY].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bq, b+32)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ == 0 {
		br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = br
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bs
		cG = f0 * base.I64_extend_i32_u(bs)
		cH = 63
		cI = 32768
		cJ = 16
		f1 = int64(uint64(cG+cG>>(uint(cH)%64)+cI) >> (uint(cJ) % 64))
		*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(f1)
		cK = fZ * base.I64_extend_i32_u(br)
		f2 = int64(uint64(cK+cK>>(uint(cH)%64)+cI) >> (uint(cJ) % 64))
		*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(f2)
		g = bp
		goto b
	}
a:
	m.StepsLeft = c
	return 0
u:
	bk = bi
	goto v
w:
	bl = bh
	goto x
m:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+388)))
	if dL == 65535 {
		dO = int32(*(*int16)(unsafe.Add(a, uint32(d)+220)))
		dP = int32(*(*int16)(unsafe.Add(a, uint32(d)+222)))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dO - dP
		goto c
	}
	dM = int32(*(*int16)(unsafe.Add(a, uint32(d)+458)))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(d)+460)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dM - dN
	goto c
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+936))
	if d0 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+604))
	if af == 0 {
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = c - 1
	d2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = c - 1
	d5 = m.T0[d4].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, e, l3)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+580))
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ag)
	bu = b + 52
	d7 = *(*int32)(unsafe.Add(a, uint32(bt)+168))
	m.StepsLeft = c - 1
	m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, ag, e, bu, b+32)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)+168))
	m.StepsLeft = c - 1
	m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bu, b+12)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eb
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ec
	ah = l0 + 108
	u = b + 708
	r = 0
	if base.B2i32(ah == r)|base.B2i32(u == r) == r {
		goto y
	}
z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	ed = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ed - bw
	ee = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bx - ee
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if l3&1 != 0 {
		goto A
	}
	f3 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	f4 = int64(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	cL = f3 * f4
	cM = 63
	cN = 32768
	cO = 16
	f5 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	cP = f5 * base.I64_extend_i32_u(by)
	bz = base.I32_wrap_i64(int64(uint64(cL+cL>>(uint(cM)%64)+cN) >> (uint(cO) % 64)))
	bA = base.I32_wrap_i64(int64(uint64(cP+cP>>(uint(cM)%64)+cN) >> (uint(cO) % 64)))
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bA
	goto c
f:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(eg) <= uint32(e) {
		g = 6
		goto b
	}
	av = l3 & 1
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(base.B2i32(av == bB))
	aw = base.B2i32(l3&2 == bB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aw)
	if av != 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = eh
	bC = ei
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(f)+2020))
	if ax != 0 {
		goto E
	}
	ga = *(*int64)(unsafe.Add(a, uint32(f)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(f)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	ev = *(*int32)(unsafe.Add(a, uint32(f)+1444))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	i = ev
	j = ew
	aH = a9
n:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = c - 1
	m.T0[ex].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, b+708, d, l1, l0, aw, int32(uint32(l3)>>16)&15, 9373, 9374)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if l3&256 != 0 {
		goto F
	}
G:
	bO = l3 & 1024
	eA = int32(uint32(bO) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = c - 1
	bP = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, b+708, l1, e)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bP != 0 {
		g = bP
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(eD)+52))
	if aI != 0 {
		goto H
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+760))
	m.StepsLeft = c - 1
	eM = Fn15246(m, eL+1204, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aJ = eM
I:
	if aJ != 0 {
		g = aJ
		goto b
	}
	aK = b + 52
	eO = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	m.StepsLeft = c - 1
	m.T0[eO].(func(*base.Module, int32, int32, int32))(m, aK, b+708, 0)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = c - 1
	bQ = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, aK, eQ, Q)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if bQ&255 == 164 {
		goto J
	}
	aL = bQ
	bR = aw
	bS = aH
K:
	m.StepsLeft = c - 1
	Fn15245(m, d, b+12, Q)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if aL != 0 {
		g = aL
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+52))
	if e0 != 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+1232))
	if bT == 0 {
		goto M
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+1236))
	e2 = *(*int32)(unsafe.Add(a, uint32(bT+e<<2)))
	bU = e1 + e2 - 1
	bV = Q
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bU
M:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+788))
	m.StepsLeft = c - 1
	m.T0[e3].(func(*base.Module, int32))(m, b+708)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aM = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	if aM == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	bW = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if bW == 0 {
		goto o
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	gc = *(*int64)(unsafe.Add(a, uint32(b)+748))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = gc
	e8 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = c - 1
	bY = m.T0[bW].(func(*base.Module, int32, int32, int32, int32) int32)(m, e8, e, bX, b+12)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = fa
	gd = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+748)) = gd
	if bY != 0 {
		g = bY
		goto b
	}
o:
	if bO != 0 {
		goto O
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if uint32(fe) < 24 {
		goto P
	}
	bZ = 4
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1869968492
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(d)+250)))
	if ff != 0 {
		goto R
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	aO = fl
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aO
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fm)+8)) = uint8(b0)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if fn == b0 {
		goto p
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+342)))
	if fo == 0 {
		goto p
	}
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(b1)
	b2 = 1
	fp = *(*int32)(unsafe.Add(a, uint32(d)+580))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+168))
	m.StepsLeft = c - 1
	m.T0[fq].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, b2, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fs
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	aQ = b3
	b4 = b2
T:
	l = l0 + 108
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aQ
	fy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if fy != 65536 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fz != 65536 {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fA != 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fB == 0 {
		ca = aQ
		goto U
	}
i:
	z = b + 32
	b5 = 0
	if base.B2i32(l == b5)|base.B2i32(z == b5) != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR == 0 {
		goto j
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if b6 == 0 {
		goto j
	}
	gg = int64(*(*int32)(unsafe.Add(a, uint32(z)+12)))
	gh = int64(*(*int32)(unsafe.Add(a, uint32(z)+8)))
	gi = int64(*(*int32)(unsafe.Add(a, uint32(z)+4)))
	gj = int64(*(*int32)(unsafe.Add(a, uint32(z))))
	A = aR
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = A + 4
	c0 = int64(*(*int32)(unsafe.Add(a, uint32(b7))))
	c1 = gg * c0
	ab = 63
	ac = 32768
	ad = 16
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	c3 = gh * c2
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.I32_wrap_i64(int64(uint64(c1+c1>>(uint(ab)%64)+ac)>>(uint(ad)%64))) + base.I32_wrap_i64(int64(uint64(c3+c3>>(uint(ab)%64)+ac)>>(uint(ad)%64)))
	c4 = c0 * gi
	c5 = c2 * gj
	*(*int32)(unsafe.Add(a, uint32(A))) = base.I32_wrap_i64(int64(uint64(c4+c4>>(uint(ab)%64)+ac)>>(uint(ad)%64))) + base.I32_wrap_i64(int64(uint64(c5+c5>>(uint(ab)%64)+ac)>>(uint(ad)%64)))
	b8 = A + 8
	if uint32(b8) < uint32(aR+b6<<3) {
		A = b8
		goto V
	}
j:
	gk = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	gl = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	c6 = gk * gl
	c7 = 63
	c8 = 32768
	c9 = 16
	gm = int64(uint64(c6+c6>>(uint(c7)%64)+c8) >> (uint(c9) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gm)
	gn = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	gp = int64(*(*int32)(unsafe.Add(a, uint32(l0)+52)))
	da = gn * gp
	b9 = base.I32_wrap_i64(int64(uint64(da+da>>(uint(c7)%64)+c8) >> (uint(c9) % 64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b9
	ca = b9
U:
	if i|j != 0 {
		goto W
	}
	ct = ca
X:
	cu = 0
	if base.B2i32(bS == cu)&av == cu {
		goto Y
	}
Z:
	D = b + 12
	t = 0
	if base.B2i32(l == t)|base.B2i32(D == t) == t {
		goto aa
	}
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a5
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fQ - a5
	fR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD - fR
	if b4 != 0 {
		goto ac
	}
	if l3&16 == 0 {
		goto c
	}
	q = l0 + 24
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Y < a6 {
		goto ad
	}
	cF = Y
ae:
	if Y < 0 {
		goto af
	}
	a7 = a6 - Y
ag:
	fU = base.I32_div_s(a7*12, int32(10))
	if cE != 0 {
		goto ah
	}
	a8 = fU
ai:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = a8
	fV = base.I32_div_s(a8-a7, int32(2))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fY = base.I32_div_s(fX, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fW + fY
	goto c
y:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if ai == 0 {
		goto aj
	}
	G = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 1 {
		goto ak
	}
	J = G + 8
	aj = H
	ak = H
	al = I
	am = I
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aj < K {
		goto am
	}
	an = aj
an:
	if K < ak {
		goto ao
	}
	ao = ak
ap:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if am < L {
		goto aq
	}
	ap = am
ar:
	if L < al {
		goto as
	}
	aq = al
at:
	bv = J + 8
	if uint32(bv) < uint32(G+ai<<3) {
		J = bv
		aj = an
		ak = ao
		al = aq
		am = ap
		goto al
	}
	ar = an
	as = ao
	at = aq
	au = ap
q:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	goto z
aj:
	ar = 0
	as = r
	at = r
	au = r
	goto q
ak:
	ar = H
	as = H
	at = I
	au = I
	goto q
am:
	an = K
	goto an
ao:
	ao = K
	goto ap
aq:
	ap = L
	goto ar
as:
	aq = L
	goto at
A:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bz = ef
	bA = by
	goto B
C:
	v = 65536
	bC = 65536
	goto D
E:
	ay = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)+3056))
	if s == ay {
		o = ay
		goto e
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3048)))
	switch ej {
	case 0:
		goto au
	default:
		o = ay
	case 3:
		goto av
	}
e:
	if uint32(o&255) < uint32(ax) {
		goto aw
	}
	bF = ax - 1
ax:
	x = *(*int32)(unsafe.Add(a, uint32(f+bF&255<<2)+2024))
	f6 = *(*int64)(unsafe.Add(a, uint32(x)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(x)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f7
	bG = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+68))
	p = *(*int32)(unsafe.Add(a, uint32(f)+1436))
	k = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if p == k {
		i = bG
		j = bH
		aH = a9
		goto n
	}
	O = 0
	cQ = base.I64_extend_i32_s(k)
	et = base.B2i32(k < O)
	if k < O {
		goto ay
	}
	Z = cQ
az:
	if Z == 0 {
		goto aA
	}
	cR = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aB
	}
	cS = cR
aC:
	cT = base.I64_extend_i32_s(v)
	if v < 0 {
		goto aD
	}
	cU = cT
aE:
	f8 = base.I64_div_u_s(cS*cU+int64(uint64(Z)>>1), Z)
	aA = base.I32_wrap_i64(f8)
aF:
	aB = 0
	bI = v>>31 | 1
	if p < aB {
		goto aG
	}
	aC = bI
aH:
	if k < O {
		goto aI
	}
	bJ = aC
aJ:
	if bJ < 0 {
		goto aK
	}
	bK = aA
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bK
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	P = 0
	cV = base.I64_extend_i32_s(k)
	eu = base.B2i32(k < P)
	if k < P {
		goto aM
	}
	aa = cV
aN:
	if aa == 0 {
		goto aO
	}
	cW = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aP
	}
	cX = cW
aQ:
	cY = base.I64_extend_i32_s(aD)
	if aD < 0 {
		goto aR
	}
	cZ = cY
aS:
	f9 = base.I64_div_u_s(cX*cZ+int64(uint64(aa)>>1), aa)
	aE = base.I32_wrap_i64(f9)
aT:
	aF = 0
	bL = aD>>31 | 1
	if p < aF {
		goto aU
	}
	aG = bL
aV:
	if k < P {
		goto aW
	}
	bM = aG
aX:
	if bM < 0 {
		goto aY
	}
	bN = aE
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bN
	i = bG
	j = bH
	aH = 1
	goto n
av:
	el = *(*int32)(unsafe.Add(a, uint32(f)+3068))
	em = *(*int32)(unsafe.Add(a, uint32(f)+3064))
	if uint32(e-em) < uint32(el) {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+3060))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	w = s + 2
	N = ep | eq<<8
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(N) <= uint32(e) {
		goto a2
	}
a3:
	o = 0
	goto e
au:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	o = ek
	goto e
a0:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3072)))
	o = en
	goto e
a2:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	az = er | es<<8
	if uint32(e) < uint32(az) {
		goto a4
	}
	bE = w + 3
	if uint32(bE) < uint32(s+eo) {
		w = bE
		N = az
		goto a1
	}
	goto a3
a4:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(f)+3072)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(f)+3068)) = az - N
	*(*int32)(unsafe.Add(a, uint32(f)+3064)) = N
	o = bD
	goto e
aw:
	bF = o
	goto ax
ay:
	Z = 0 - cQ
	goto az
aA:
	aA = 2147483647
	goto aF
aB:
	cS = 0 - cR
	goto aC
aD:
	cU = 0 - cT
	goto aE
aG:
	aC = aB - bI
	goto aH
aI:
	bJ = aB - aC
	goto aJ
aK:
	bK = O - aA
	goto aL
aM:
	aa = 0 - cV
	goto aN
aO:
	aE = 2147483647
	goto aT
aP:
	cX = 0 - cW
	goto aQ
aR:
	cZ = 0 - cY
	goto aS
aU:
	aG = aF - bL
	goto aV
aW:
	bM = aF - aG
	goto aX
aY:
	bN = P - aE
	goto aZ
F:
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1301)) = uint8(ez)
	goto G
H:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aI)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.StepsLeft = c - 1
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, eE, e, b+52)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eK
	aJ = eH
	goto I
J:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = c - 1
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, aK, eU, Q)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aL = eW
	bR = 0
	bS = 1
	goto K
L:
	bU = 0
	bV = 0
	goto N
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fc
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = i
	ge = *(*int64)(unsafe.Add(a, uint32(b)+40))
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = gf
	goto c
P:
	bZ = 260
	goto Q
R:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aN)
	fg = *(*int32)(unsafe.Add(a, uint32(d)+580))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+168))
	m.StepsLeft = c - 1
	m.T0[fh].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, aN, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fj
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	aO = fk
	goto S
p:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(d)+388)))
	if ft != 65535 {
		goto a5
	}
	fw = int32(*(*int16)(unsafe.Add(a, uint32(d)+220)))
	fx = int32(*(*int16)(unsafe.Add(a, uint32(d)+222)))
	aP = fw - fx
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	aQ = aP
	b4 = 0
	goto T
a5:
	fu = int32(*(*int16)(unsafe.Add(a, uint32(d)+458)))
	fv = int32(*(*int16)(unsafe.Add(a, uint32(d)+460)))
	aP = fu - fv
	goto a6
W:
	if l == 0 {
		goto k
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if R == 0 {
		goto k
	}
	cb = R & 3
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 4 <= uint32(R) {
		goto a7
	}
	co = cc
a8:
	B = co
	cp = 0
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fK + j
	cq = B + 4
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fL + i
	cr = cp + 1
	if cr&65535 != cb {
		B = B + 8
		cp = cr
		goto a9
	}
k:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fM + j
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cs = fN + i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cs
	ct = cs
	goto X
a7:
	h = cc
	cd = 0
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fC + j
	ce = 4
	cf = h + ce
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + i
	cg = h + 8
	fE = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fE + j
	ch = h + 12
	fF = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = fF + i
	ci = h + 16
	fG = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = fG + j
	cj = h + 20
	fH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = fH + i
	ck = h + 24
	fI = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fI + j
	cl = h + 28
	fJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = fJ + i
	cm = h + 32
	cn = cd + ce
	if cn&65535 != R&65532 {
		h = cm
		cd = cn
		goto ba
	}
	if cb == 0 {
		goto k
	}
	co = cm
	goto a8
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bR&base.B2i32(fO != 0) != 0 {
		goto r
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	if cx == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = cx + 1
	C = fP
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gq = int64(*(*int32)(unsafe.Add(a, uint32(C))))
	db = gq * base.I64_extend_i32_s(cw)
	dc = 63
	dd = 32768
	de = 16
	gr = int64(uint64(db+db>>(uint(dc)%64)+dd) >> (uint(de) % 64))
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(gr)
	cz = C + 4
	gs = int64(*(*int32)(unsafe.Add(a, uint32(cz))))
	df = gs * base.I64_extend_i32_s(cv)
	gt = int64(uint64(df+df>>(uint(dc)%64)+dd) >> (uint(de) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cz))) = uint32(gt)
	cA = 1
	cB = cy - cA
	if uint32(cA) < uint32(cB) {
		cy = cB
		C = C + 8
		goto bb
	}
r:
	dg = base.I64_extend_i32_s(cv) * base.I64_extend_i32_s(ct)
	dh = 63
	di = 32768
	dj = 16
	gu = int64(uint64(dg+dg>>(uint(dh)%64)+di) >> (uint(dj) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(gu)
	gv = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	dk = gv * base.I64_extend_i32_s(cw)
	gw = int64(uint64(dk+dk>>(uint(dh)%64)+di) >> (uint(dj) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gw)
	goto Z
aa:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if aS == 0 {
		goto bc
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if aS == 1 {
		goto bd
	}
	V = S + 8
	aT = T
	aU = T
	aV = U
	aW = U
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aT < W {
		goto bf
	}
	aX = aT
bg:
	if W < aU {
		goto bh
	}
	aY = aU
bi:
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	if aW < X {
		goto bj
	}
	aZ = aW
bk:
	if X < aV {
		goto bl
	}
	a0 = aV
bm:
	cC = V + 8
	if uint32(cC) < uint32(S+aS<<3) {
		V = cC
		aT = aX
		aU = aY
		aV = a0
		aW = aZ
		goto be
	}
	a1 = aX
	a2 = aY
	a3 = a0
	a4 = aZ
s:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a2
	goto ab
bc:
	a1 = 0
	a2 = t
	a3 = t
	a4 = t
	goto s
bd:
	a1 = T
	a2 = T
	a3 = U
	a4 = U
	goto s
bf:
	aX = W
	goto bg
bh:
	aY = W
	goto bi
bj:
	aZ = X
	goto bk
bl:
	a0 = X
	goto bm
ac:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fT = base.I32_div_s(fS, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fT + a5
	gx = int64(*(*int32)(unsafe.Add(a, uint32(l0)+168)))
	gy = int64(*(*int32)(unsafe.Add(a, uint32(l0)+48)))
	dl = gx * gy
	gz = int64(uint64(dl+dl>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(gz)
	goto c
ad:
	cF = a6
	goto ae
af:
	a7 = cF
	goto ag
ah:
	a8 = cE
	goto ai
}
func Fn16689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, n, f, j, d, o, p, v, w, e, c, cd, fi, D, H, B int32
	var fj, I, fk, fl, q, t, fm, ce, fn, fo, cf, fp, fq, fr, fs, ft int32
	var fu, cg, fv, fw, ch, J, fx, fy, fz, K, fA, y, fB, z, sE, ci int32
	var sF, fC, sG, fD, sH, fE, sI, fF, sJ, fG, sK, fH, fI, fJ, fK, cj int32
	var ck, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ int32
	var s0, fL, fM, L, N, O, fN, fO, fP, s1, cl, fQ, cm, fR, s2, cn int32
	var fS, co, cp, fT, fU, fV, fW, fX, fY, fZ, f0, f1, s3, cq, f2, f3 int32
	var f4, P, Q, R, f5, f6, f7, s4, cr, f8, cs, f9, s5, ct, ga, cu int32
	var cv, gb, gc, gd, ge, gf, gg, gh, gi, gj, s6, cw, gk, gl, cx, r int32
	var cy, g, s, i, l, u, S, s7, s8, s9, ta, k, gm, T, gn, gp int32
	var gq, gr, U, V, W, gs, cz, gt, gu, gv, cA, gw, gx, gy, gz, gA int32
	var cB, gB, gC, gD, gE, gF, gG, gH, gI, tb, tc, gJ, X, gK, gL, gM int32
	var gN, Y, Z, aa, gO, cC, gP, gQ, gR, cD, gS, gT, gU, gV, gW, cE int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, td, te, g5, ab, ac, ad, g6, cF int32
	var g7, g8, g9, cG, ha, hb, hc, hd, he, cH, hf, hg, hh, hi, hj, hk int32
	var hl, hm, tf, tg, cI, hn, ae, af, ag, ho, hp, hq, th, cJ, hr, cK int32
	var hs, ti, cL, ht, cM, cN, hu, hv, hw, hx, hy, hz, hA, hB, hC, tj int32
	var cO, hD, hE, hF, ah, ai, aj, hG, cP, hH, hI, hJ, cQ, hK, hL, hM int32
	var hN, hO, cR, hP, hQ, hR, hS, hT, hU, hV, hW, tk, tl, hX, ak, al int32
	var am, hY, hZ, h0, tm, cS, h1, cT, h2, tn, cU, h3, cV, cW, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, to, cX, id, an, cY, ie, ao, ig, ih int32
	var ii, ij, ap, aq, ar, ik, cZ, il, im, in, c0, io, ip, iq, ir, is int32
	var c1, it, iu, iv, iw, ix, iy, iz, iA, tp, tq, iB, iC, as, at, au int32
	var iD, c2, iE, iF, iG, c3, iH, iI, iJ, iK, iL, c4, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, tr, ts, iU, iV, av, aw, ax, iW, c5, iX, iY, iZ int32
	var c6, i0, i1, i2, i3, c7, c8, i4, i5, i6, i7, i8, i9, ja, c9, jb int32
	var jc, jd, je, jf, ay, az, E, aA, aB, tt, tu, tv, tw, jg, aC, aD int32
	var aE, jh, ji, jj, tx, da, jk, db, jl, ty, dc, jm, dd, de, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, tz, df, jw, jx, jy, aF, jz, jA, jB int32
	var jC, aG, aH, aI, jD, dg, jE, jF, jG, dh, jH, jI, jJ, jK, jL, di int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, tA, tB, jU, aJ, aK, aL, jV, dj int32
	var jW, jX, jY, dk, jZ, j0, j1, j2, j3, dl, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, tC, tD, kc, kd, tE, tF, tG, tH, F, ke, kf, aM, kg, kh int32
	var ki, kj, kk, aN, aO, aP, kl, dm, km, kn, ko, dn, kp, kq, kr, ks int32
	var kt, do, ku, kv, kw, kx, ky, kz, kA, kB, tI, tJ, kC, aQ, aR, aS int32
	var kD, dp, kE, kF, kG, dq, kH, kI, kJ, kK, kL, dr, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, tK, tL, kU, kV, aT, kW, aU, aV, aW, kX, kY, kZ int32
	var tM, ds, k0, dt, k1, tN, du, k2, dv, dw, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, tO, dx, lc, dy, tP, tQ, tR, tS, ld, tT, aX, le, aY int32
	var aZ, a0, lf, lg, lh, tU, dz, li, dA, lj, tV, dB, lk, ll, dC, lm int32
	var ln, lo, lp, lq, lr, ls, lt, tW, tX, dD, dE, tY, tZ, t0, t1, G int32
	var A, lu, lv, dF, dG, lw, lx, ly, lz, lA, lB, a1, a2, a3, lC, dH int32
	var lD, lE, lF, dI, lG, lH, lI, lJ, lK, dJ, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, t2, t3, lT, a4, a5, a6, lU, dK, lV, lW, lX, dL, lY, lZ int32
	var l3, l4, l5, dM, l6, l7, l8, l9, ma, mb, mc, md, t4, t5, me, a7 int32
	var a8, a9, mf, mg, mh, t6, dN, mi, dO, mj, t7, dP, mk, ml, dQ, mm int32
	var mn, mo, mp, mq, mr, ms, mt, t8, t9, x, mu, ba, bb, bc, mv, mw int32
	var mx, ua, dR, my, dS, mz, ub, dT, mA, dU, dV, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, uc, dW, mK, mL, ud, mM, mN, bd, mO, mP, mQ, mR int32
	var mS, be, bf, bg, mT, dX, mU, mV, mW, dY, mX, mY, mZ, m0, m1, dZ int32
	var m2, m3, m4, m5, m6, m7, m8, m9, ue, uf, na, bh, bi, bj, nb, d0 int32
	var nc, nd, ne, d1, nf, ng, nh, ni, nj, d2, nk, nl, nm, nn, no, np int32
	var nq, nr, ug, uh, ns, bk, bl, bm, nt, d3, nu, nv, nw, d4, nx, ny int32
	var nz, nA, d5, d6, nB, nC, nD, nE, nF, nG, nH, d7, nI, nJ, nK, nL int32
	var ui, d8, uj, uk, ul, um, nM, bn, bo, bp, nN, d9, nO, nP, nQ, ea int32
	var nR, nS, nT, nU, nV, eb, nW, nX, nY, nZ, n0, n1, n2, n3, un, uo int32
	var n4, n5, bq, br, bs, n6, n7, n8, up, ec, n9, ed, oa, uq, ee, ob int32
	var ef, eg, oc, od, oe, of, og, oh, oi, oj, ok, ur, eh, ol, om, us int32
	var h, on, ei, ej, oo, op, oq, or, os, ot, bt, bu, bv, ou, ek, ov int32
	var ow, ox, el, oy, oz, oA, oB, oC, em, oD, oE, oF, oG, oH, oI, oJ int32
	var oK, ut, uu, oL, bw, bx, by, oM, en, oN, oO, oP, eo, oQ, oR, oS int32
	var oT, oU, ep, oV, oW, oX, oY, oZ, o0, o1, o2, uv, uw, o3, bz, bA int32
	var bB, o4, o5, o6, ux, eq, o7, er, o8, uy, es, o9, pa, et, pb, pc int32
	var pd, pe, pf, pg, ph, pi, uz, uA, pj, pk, pl, eu, ev, pm, pn, po int32
	var pp, pq, pr, bC, bD, bE, ps, ew, pt, pu, pv, ex, pw, px, py, pz int32
	var pA, ey, pB, pC, pD, pE, pF, pG, pH, pI, uB, uC, pJ, bF, bG, bH int32
	var pK, ez, pL, pM, pN, eA, pO, pP, pQ, pR, pS, eB, pT, pU, pV, pW int32
	var pX, pY, pZ, p0, uD, uE, p1, bI, bJ, bK, p2, p3, p4, uF, eC, p5 int32
	var eD, p6, uG, eE, p7, p8, eF, p9, qa, qb, qc, qd, qe, qf, qg, uH int32
	var uI, bL, uJ, uK, uL, uM, qh, bM, bN, bO, qi, qj, qk, uN, eG, ql int32
	var eH, qm, uO, eI, qn, eJ, eK, qo, qp, qq, qr, qs, qt, qu, qv, qw int32
	var uP, eL, qx, qy, uQ, uR, uS, uT, qz, eM, eN, qA, qB, qC, qD, qE int32
	var qF, bP, bQ, bR, qG, eO, qH, qI, qJ, eP, qK, qL, qM, qN, qO, eQ int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, uU, uV, qX, bS, bT, bU, qY, eR int32
	var qZ, q0, q1, eS, q2, q3, q4, q5, q6, eT, q7, q8, q9, ra, rb, rc int32
	var rd, re, uW, uX, rf, bV, bW, bX, rg, rh, ri, uY, eU, rj, eV, rk int32
	var uZ, eW, rl, rm, eX, rn, ro, rp, rq, rr, rs, rt, ru, u0, u1, rv int32
	var bY, bZ, b0, rw, rx, ry, u2, eY, rz, eZ, rA, u3, e0, rB, rC, e1 int32
	var rD, rE, rF, rG, rH, rI, rJ, rK, u4, u5, rL, b1, b2, b3, rM, e2 int32
	var rN, rO, rP, e3, rQ, rR, rS, rT, rU, e4, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, u6, u7, r3, b4, b5, b6, r4, r5, r6, u8, e5, r7, e6, r8 int32
	var u9, e7, r9, sa, e8, sb, sc, sd, se, sf, sg, sh, si, va, vb, sj int32
	var b7, b8, b9, sk, e9, sl, sm, sn, fa, so, sp, sq, sr, ss, fb, st int32
	var su, sv, sw, sx, sy, sz, sA, vc, vd, ve, vf, sB, fc, fd, ca, vg int32
	var fe, vh, ff, vi, fg, vj, fh, sC, cb, vk, vl, vm, vn, sD, cc, vo int32
	var vp, vq, vr int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sL, sN, sP, sR, sT, sV, sX, sZ, s7, s9, tt, tv, tE, tG, tP, tR
	_, _, _, _, _, _, _, _ = tY, t0, uj, ul, uJ, uL, uQ, uS
	C = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(29 < e)&base.B2i32(30 <= c) == C {
		goto o
	}
	cx = 1
	r = c + cx
	cy = 2
	g = l2 + r<<(uint(cy)%32)
	s = e + cx
	i = g + s<<(uint(cy)%32)
	l = c + e
	u = l + cx
	S = base.B2i32(uint32(c) < uint32(e))
	if S == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	s9 = Fn16566(m, i, v, e, f, c)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
q:
	k = u<<(uint(cy)%32) + i
	gm = r
	T = c<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = gm - 1
	if gn <= 0 {
		goto f
	}
	gp = *(*int32)(unsafe.Add(a, uint32(T+d)))
	gq = *(*int32)(unsafe.Add(a, uint32(T+j)))
	if gp == gq {
		gm = gn
		T = T - 4
		goto r
	}
	if uint32(gq) < uint32(gp) {
		goto f
	}
	gr = 0
	if c != 1 {
		goto s
	}
	gF = d
	gG = j
	gH = d
	gI = gr
t:
	tb = *(*int32)(unsafe.Add(a, uint32(gG)))
	tc = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = tb - tc - gI
u:
	gJ = r
	X = c<<2 - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = gJ - 1
	if gK <= 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(X+f)))
	gM = *(*int32)(unsafe.Add(a, uint32(X+d)))
	if gL == gM {
		gJ = gK
		X = X - 4
		goto v
	}
	if uint32(gL) <= uint32(gM) {
		goto x
	}
w:
	gN = 0
	if c != 1 {
		goto y
	}
	g1 = f
	g2 = f
	g3 = d
	g4 = gN
z:
	td = *(*int32)(unsafe.Add(a, uint32(g2)))
	te = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = td - te - g4
A:
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = 0
	cY = 1
B:
	ie = r
	ao = c<<2 - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = ie - 1
	if ig <= 0 {
		goto D
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ao+n)))
	ii = *(*int32)(unsafe.Add(a, uint32(ao+f)))
	if ih == ii {
		ie = ig
		ao = ao - 4
		goto C
	}
	if uint32(ih) <= uint32(ii) {
		goto E
	}
D:
	ij = 0
	if c != 1 {
		goto F
	}
	ix = l2
	iy = n
	iz = f
	iA = ij
G:
	tp = *(*int32)(unsafe.Add(a, uint32(iy)))
	tq = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = tp - tq - iA
H:
	iB = 0
	ay = iB
	az = C
	E = cY
	aA = 1
	aB = iB
b:
	*(*int32)(unsafe.Add(a, uint32(l2+c<<2))) = ay
	if S == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	tv = Fn16566(m, k, o, e, n, c)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
J:
	jg = 0
	if l != 1 {
		goto K
	}
	jr = n
	js = i
	jt = k
	ju = jg
L:
	jv = *(*int32)(unsafe.Add(a, uint32(jt)))
	tz = *(*int32)(unsafe.Add(a, uint32(js)))
	df = jv + tz
	jw = df + ju
	*(*int32)(unsafe.Add(a, uint32(jr))) = jw
	jx = base.B2i32(uint32(df) < uint32(jv)) | base.B2i32(uint32(jw) < uint32(df))
M:
	*(*int32)(unsafe.Add(a, uint32(n+l<<2))) = jx
	jy = s
	aF = e<<2 - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = jy - 1
	if jz <= 0 {
		goto O
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aF+w)))
	jB = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	if jA == jB {
		jy = jz
		aF = aF - 4
		goto N
	}
	if uint32(jA) <= uint32(jB) {
		goto P
	}
O:
	jC = 0
	if e != 1 {
		goto Q
	}
	jQ = g
	jR = w
	jS = v
	jT = jC
R:
	tA = *(*int32)(unsafe.Add(a, uint32(jR)))
	tB = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = tA - tB - jT
S:
	kc = E
	kd = 1
T:
	if S == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	tG = Fn16566(m, k, g, e, d, c)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
V:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k+l<<2))) = F
	if kd == F {
		goto W
	}
	aT = g + e<<2
	kW = 0
	if e != 1 {
		goto X
	}
	k7 = g
	k8 = g
	k9 = p
	la = kW
Y:
	lb = *(*int32)(unsafe.Add(a, uint32(k9)))
	tO = *(*int32)(unsafe.Add(a, uint32(k8)))
	dx = lb + tO
	lc = dx + la
	*(*int32)(unsafe.Add(a, uint32(k7))) = lc
	dy = base.B2i32(uint32(dx) < uint32(lb)) | base.B2i32(uint32(lc) < uint32(dx))
Z:
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy == 0 {
		dD = F
		dE = aT
		goto g
	}
	if uint32(e) < uint32(c) {
		goto aa
	}
	m.StepsLeft = b - 1
	tR = Fn16566(m, d, g, s, f, c)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
ab:
	ld = c << 2
	tT = *(*int32)(unsafe.Add(a, uint32(f+ld)))
	if tT == 0 {
		G = F
		A = aT
		goto c
	}
	aX = ld + d
	le = 0
	if s != 1 {
		goto ac
	}
	lq = aX
	lr = aX
	ls = g
	lt = le
ad:
	tW = *(*int32)(unsafe.Add(a, uint32(ls)))
	tX = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = tW + tX + lt
ae:
	G = F
	A = aT
c:
	lu = 0
	lv = l << 2
	*(*int32)(unsafe.Add(a, uint32(i+lv))) = lu
	if az != G {
		goto af
	}
	me = 0
	if u != 1 {
		goto ag
	}
	mq = d
	mr = d
	ms = i
	mt = me
ah:
	t8 = *(*int32)(unsafe.Add(a, uint32(ms)))
	t9 = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = t8 + t9 + mt
ai:
	x = lu
h:
	if G != 0 {
		goto aj
	}
	ud = *(*int32)(unsafe.Add(a, uint32(A)))
	if ud != 0 {
		goto ak
	}
	mM = 2
	mN = s
	bd = e << (uint(mM) % 32)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = mN - 1
	if mO <= 0 {
		goto am
	}
	mP = 4
	mQ = *(*int32)(unsafe.Add(a, uint32(bd+(l2+c<<(uint(mM)%32)))))
	mR = *(*int32)(unsafe.Add(a, uint32(bd+o-mP)))
	if mQ == mR {
		mN = mO
		bd = bd - mP
		goto al
	}
	if uint32(mQ) <= uint32(mR) {
		goto an
	}
am:
	mS = 0
	if e != 1 {
		goto ao
	}
	m6 = g
	m7 = g
	m8 = o
	m9 = mS
ap:
	ue = *(*int32)(unsafe.Add(a, uint32(m7)))
	uf = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = ue - uf - m9
aq:
	d8 = 0
i:
	if uint32(e) < uint32(c) {
		goto ar
	}
	m.StepsLeft = b - 1
	ul = Fn16566(m, i, g, s, j, c)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
as:
	if aA == 0 {
		goto at
	}
	n4 = f + c<<2
	n5 = 0
	if c != 1 {
		goto au
	}
	og = f
	oh = f
	oi = j
	oj = n5
av:
	ok = *(*int32)(unsafe.Add(a, uint32(oi)))
	ur = *(*int32)(unsafe.Add(a, uint32(oh)))
	eh = ok + ur
	ol = eh + oj
	*(*int32)(unsafe.Add(a, uint32(og))) = ol
	om = base.B2i32(uint32(eh) < uint32(ok)) | base.B2i32(uint32(ol) < uint32(eh))
aw:
	us = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = om + us
ax:
	h = e + r
	if d8 != x {
		goto ay
	}
	o3 = 0
	if h != 1 {
		goto az
	}
	pf = j
	pg = d
	ph = i
	pi = o3
aA:
	uz = *(*int32)(unsafe.Add(a, uint32(ph)))
	uA = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = uz + uA + pi
j:
	pj = x
aB:
	if x == kc {
		goto aC
	}
	p1 = 0
	if h != 1 {
		goto aD
	}
	qd = d
	qe = d
	qf = k
	qg = p1
aE:
	uH = *(*int32)(unsafe.Add(a, uint32(qf)))
	uI = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = uH + uI + qg
aF:
	bL = x
k:
	if uint32(e) <= uint32(r) {
		goto aG
	}
	m.StepsLeft = b - 1
	uL = Fn16566(m, i, p, e, l2, r)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
aH:
	qh = 0
	if e != 1 {
		goto aI
	}
	qs = g
	qt = w
	qu = p
	qv = qh
aJ:
	qw = *(*int32)(unsafe.Add(a, uint32(qu)))
	uP = *(*int32)(unsafe.Add(a, uint32(qt)))
	eL = qw + uP
	qx = eL + qv
	*(*int32)(unsafe.Add(a, uint32(qs))) = qx
	qy = base.B2i32(uint32(eL) < uint32(qw)) | base.B2i32(uint32(qx) < uint32(eL))
aK:
	*(*int32)(unsafe.Add(a, uint32(A))) = qy
	if S == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	uS = Fn16566(m, k, g, s, f, r)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
aM:
	if bL != aB {
		goto aN
	}
	rf = 0
	if h != 1 {
		goto aO
	}
	rr = f
	rs = d
	rt = i
	ru = rf
aP:
	u0 = *(*int32)(unsafe.Add(a, uint32(rt)))
	u1 = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = u0 + u1 + ru
d:
	if bL != 0 {
		goto aQ
	}
	rL = 0
	if h != 1 {
		goto aR
	}
	rZ = d
	r0 = k
	r1 = d
	r2 = rL
aS:
	u6 = *(*int32)(unsafe.Add(a, uint32(r0)))
	u7 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = u6 - u7 - r2
l:
	if pj != 0 {
		goto aT
	}
	sj = 0
	if h != 1 {
		goto aU
	}
	sx = j
	sy = k
	sz = j
	sA = sj
aV:
	vc = *(*int32)(unsafe.Add(a, uint32(sy)))
	vd = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = vc - vd - sA
e:
	ve = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sB = ve + vf
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fd = 2
	ca = sB << (uint(fd) % 32)
	vg = *(*int32)(unsafe.Add(a, uint32(fc+ca)))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(fe+ca)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vi = *(*int32)(unsafe.Add(a, uint32(ff+ca)))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(ca+fg)))
	fh = 0
	sC = sB - base.B2i32(vg|vh|vi|vj == fh)
	cb = sC << (uint(fd) % 32)
	vk = *(*int32)(unsafe.Add(a, uint32(fc+cb)))
	vl = *(*int32)(unsafe.Add(a, uint32(cb+fe)))
	vm = *(*int32)(unsafe.Add(a, uint32(cb+ff)))
	vn = *(*int32)(unsafe.Add(a, uint32(cb+fg)))
	sD = sC - base.B2i32(vk|vl|vm|vn == fh)
	cc = sD << (uint(fd) % 32)
	vo = *(*int32)(unsafe.Add(a, uint32(fc+cc)))
	vp = *(*int32)(unsafe.Add(a, uint32(cc+fe)))
	vq = *(*int32)(unsafe.Add(a, uint32(cc+ff)))
	vr = *(*int32)(unsafe.Add(a, uint32(cc+fg)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = sD - base.B2i32(vo|vp|vq|vr == fh) + 1
	m.StepsLeft = b
	return
o:
	cd = 2
	fi = c << (uint(cd) % 32)
	D = l2 + fi
	H = D + fi + e<<(uint(cd)%32)
	B = c + e
	fj = 1
	I = c - fj
	fk = 7
	fl = I & fk
	q = n
	t = f
	fm = fj
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto aX
	}
aY:
	if e <= c {
		goto aZ
	}
	m.StepsLeft = b - 1
	sT = Fn16566(m, D, o, e, q, c)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sV = Fn16566(m, H, w, e, t, c)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sX = Fn16566(m, q, v, e, t, c)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sZ = Fn16566(m, t, p, e, l2, c)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
a0:
	fL = B << 2
	fM = 0
	if B != 1 {
		goto a1
	}
	fX = q
	fY = q
	fZ = D
	f0 = fM
a2:
	f1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	s3 = *(*int32)(unsafe.Add(a, uint32(fY)))
	cq = f1 + s3
	f2 = cq + f0
	*(*int32)(unsafe.Add(a, uint32(fX))) = f2
	f3 = base.B2i32(uint32(cq) < uint32(f1)) | base.B2i32(uint32(f2) < uint32(cq))
a3:
	*(*int32)(unsafe.Add(a, uint32(q+fL))) = f3
	f4 = 0
	if B != 1 {
		goto a4
	}
	gf = t
	gg = t
	gh = H
	gi = f4
a5:
	gj = *(*int32)(unsafe.Add(a, uint32(gh)))
	s6 = *(*int32)(unsafe.Add(a, uint32(gg)))
	cw = gj + s6
	gk = cw + gi
	*(*int32)(unsafe.Add(a, uint32(gf))) = gk
	gl = base.B2i32(uint32(cw) < uint32(gj)) | base.B2i32(uint32(gk) < uint32(cw))
a6:
	*(*int32)(unsafe.Add(a, uint32(fL+t))) = gl
	if fm != 0 {
		q = j
		t = d
		fm = 0
		goto aW
	}
	goto e
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == 0 {
		goto a7
	}
	if fl == 0 {
		goto a8
	}
	fn = ce
	fo = fl
	cf = l2
	fp = I
	fq = q
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fn
	fr = 1
	fs = fp - fr
	ft = 4
	fu = cf + ft
	cg = fq + ft
	fv = *(*int32)(unsafe.Add(a, uint32(cg)))
	fw = fo - fr
	if fw != 0 {
		fn = fv
		fo = fw
		cf = fu
		fp = fs
		fq = cg
		goto a9
	}
	ch = fv
	J = fu
	fx = fs
	fy = cg
ba:
	if uint32(c-cd) < uint32(fk) {
		cj = ch
		ck = J
		goto m
	}
	fz = ch
	K = 0
	fA = fx
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = K + J
	*(*int32)(unsafe.Add(a, uint32(y))) = fz
	fB = 4
	z = K + fy
	sE = *(*int32)(unsafe.Add(a, uint32(z+fB)))
	*(*int32)(unsafe.Add(a, uint32(y+fB))) = sE
	ci = 8
	sF = *(*int32)(unsafe.Add(a, uint32(z+ci)))
	*(*int32)(unsafe.Add(a, uint32(y+ci))) = sF
	fC = 12
	sG = *(*int32)(unsafe.Add(a, uint32(z+fC)))
	*(*int32)(unsafe.Add(a, uint32(y+fC))) = sG
	fD = 16
	sH = *(*int32)(unsafe.Add(a, uint32(z+fD)))
	*(*int32)(unsafe.Add(a, uint32(y+fD))) = sH
	fE = 20
	sI = *(*int32)(unsafe.Add(a, uint32(z+fE)))
	*(*int32)(unsafe.Add(a, uint32(y+fE))) = sI
	fF = 24
	sJ = *(*int32)(unsafe.Add(a, uint32(z+fF)))
	*(*int32)(unsafe.Add(a, uint32(y+fF))) = sJ
	fG = 28
	sK = *(*int32)(unsafe.Add(a, uint32(z+fG)))
	*(*int32)(unsafe.Add(a, uint32(y+fG))) = sK
	fH = 32
	fI = K + fH
	fJ = *(*int32)(unsafe.Add(a, uint32(z+fH)))
	fK = fA - ci
	if fK != 0 {
		fz = fJ
		K = fI
		fA = fK
		goto bb
	}
	cj = fJ
	ck = fI + J
m:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj
	goto aY
a7:
	cj = ce
	ck = l2
	goto m
a8:
	ch = ce
	J = l2
	fx = I
	fy = q
	goto ba
aZ:
	m.StepsLeft = b - 1
	sL = Fn16566(m, D, q, c, o, e)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sN = Fn16566(m, H, t, c, w, e)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sP = Fn16566(m, q, t, c, v, e)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sR = Fn16566(m, t, l2, c, p, e)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS == 0 {
		goto a0
	}
a:
	m.StepsLeft = b
	return
a1:
	L = q
	N = q
	O = D
	fN = B & -2
	fO = fM
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)))
	s1 = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = fP + s1
	fQ = fO + cl
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	cm = 4
	fR = *(*int32)(unsafe.Add(a, uint32(O+cm)))
	s2 = *(*int32)(unsafe.Add(a, uint32(N+cm)))
	cn = fR + s2
	fS = cn + (base.B2i32(uint32(cl) < uint32(fP)) | base.B2i32(uint32(fQ) < uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(L+cm))) = fS
	co = base.B2i32(uint32(cn) < uint32(fR)) | base.B2i32(uint32(fS) < uint32(cn))
	cp = 8
	fT = L + cp
	fU = O + cp
	fV = N + cp
	fW = fN - 2
	if fW != 0 {
		L = fT
		N = fV
		O = fU
		fN = fW
		fO = co
		goto bc
	}
	if B&1 == 0 {
		f3 = co
		goto a3
	}
	fX = fT
	fY = fV
	fZ = fU
	f0 = co
	goto a2
a4:
	P = t
	Q = t
	R = H
	f5 = B & -2
	f6 = f4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(R)))
	s4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cr = f7 + s4
	f8 = f6 + cr
	*(*int32)(unsafe.Add(a, uint32(P))) = f8
	cs = 4
	f9 = *(*int32)(unsafe.Add(a, uint32(R+cs)))
	s5 = *(*int32)(unsafe.Add(a, uint32(Q+cs)))
	ct = f9 + s5
	ga = ct + (base.B2i32(uint32(cr) < uint32(f7)) | base.B2i32(uint32(f8) < uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(P+cs))) = ga
	cu = base.B2i32(uint32(ct) < uint32(f9)) | base.B2i32(uint32(ga) < uint32(ct))
	cv = 8
	gb = P + cv
	gc = R + cv
	gd = Q + cv
	ge = f5 - 2
	if ge != 0 {
		P = gb
		Q = gd
		R = gc
		f5 = ge
		f6 = cu
		goto bd
	}
	if B&1 == 0 {
		gl = cu
		goto a6
	}
	gf = gb
	gg = gd
	gh = gc
	gi = cu
	goto a5
p:
	m.StepsLeft = b - 1
	s7 = Fn16566(m, i, f, c, v, e)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	goto q
be:
	iV = 0
	if c != 1 {
		goto bf
	}
	i8 = l2
	i9 = f
	ja = n
	c9 = iV
bg:
	jb = *(*int32)(unsafe.Add(a, uint32(i9)))
	jc = *(*int32)(unsafe.Add(a, uint32(ja)))
	jd = jb - jc
	*(*int32)(unsafe.Add(a, uint32(i8))) = jd - c9
	je = base.B2i32(uint32(jb) < uint32(jc)) | base.B2i32(uint32(jd) < uint32(c9))
bh:
	jf = 1
	ay = an - je
	az = C
	E = C
	aA = jf
	aB = jf
	goto b
f:
	hF = 0
	if c != 1 {
		goto bi
	}
	hT = d
	hU = d
	hV = j
	hW = hF
bj:
	tk = *(*int32)(unsafe.Add(a, uint32(hU)))
	tl = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = tk - tl - hW
bk:
	hX = 0
	if c != 1 {
		goto bl
	}
	h8 = f
	h9 = f
	ia = d
	ib = hX
bm:
	ic = *(*int32)(unsafe.Add(a, uint32(ia)))
	to = *(*int32)(unsafe.Add(a, uint32(h9)))
	cX = ic + to
	id = cX + ib
	*(*int32)(unsafe.Add(a, uint32(h8))) = id
	an = base.B2i32(uint32(cX) < uint32(ic)) | base.B2i32(uint32(id) < uint32(cX))
bn:
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = an
	if an != 0 {
		goto be
	}
	cY = 0
	goto B
s:
	U = d
	V = j
	W = d
	gs = c & -2
	cz = gr
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(V)))
	gu = *(*int32)(unsafe.Add(a, uint32(W)))
	gv = gt - gu
	*(*int32)(unsafe.Add(a, uint32(U))) = gv - cz
	cA = 4
	gw = *(*int32)(unsafe.Add(a, uint32(V+cA)))
	gx = *(*int32)(unsafe.Add(a, uint32(W+cA)))
	gy = gw - gx
	gz = base.B2i32(uint32(gt) < uint32(gu)) | base.B2i32(uint32(gv) < uint32(cz))
	*(*int32)(unsafe.Add(a, uint32(U+cA))) = gy - gz
	gA = base.B2i32(uint32(gw) < uint32(gx)) | base.B2i32(uint32(gy) < uint32(gz))
	cB = 8
	gB = U + cB
	gC = W + cB
	gD = V + cB
	gE = gs - 2
	if gE != 0 {
		U = gB
		V = gD
		W = gC
		gs = gE
		cz = gA
		goto bo
	}
	if c&1 == 0 {
		goto u
	}
	gF = gB
	gG = gD
	gH = gC
	gI = gA
	goto t
x:
	g5 = 0
	if c != 1 {
		goto bp
	}
	hj = f
	hk = d
	hl = f
	hm = g5
bq:
	tf = *(*int32)(unsafe.Add(a, uint32(hk)))
	tg = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = tf - tg - hm
br:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = cI
	hn = 1
	if c != hn {
		goto bs
	}
	hy = l2
	hz = f
	hA = n
	hB = cI
bt:
	hC = *(*int32)(unsafe.Add(a, uint32(hA)))
	tj = *(*int32)(unsafe.Add(a, uint32(hz)))
	cO = hC + tj
	hD = cO + hB
	*(*int32)(unsafe.Add(a, uint32(hy))) = hD
	hE = base.B2i32(uint32(cO) < uint32(hC)) | base.B2i32(uint32(hD) < uint32(cO))
bu:
	ay = hE
	az = hn
	E = 1
	aA = C
	aB = 0
	goto b
y:
	Y = f
	Z = f
	aa = d
	gO = c & -2
	cC = gN
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Z)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	gR = gP - gQ
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR - cC
	cD = 4
	gS = *(*int32)(unsafe.Add(a, uint32(Z+cD)))
	gT = *(*int32)(unsafe.Add(a, uint32(aa+cD)))
	gU = gS - gT
	gV = base.B2i32(uint32(gP) < uint32(gQ)) | base.B2i32(uint32(gR) < uint32(cC))
	*(*int32)(unsafe.Add(a, uint32(Y+cD))) = gU - gV
	gW = base.B2i32(uint32(gS) < uint32(gT)) | base.B2i32(uint32(gU) < uint32(gV))
	cE = 8
	gX = Y + cE
	gY = aa + cE
	gZ = Z + cE
	g0 = gO - 2
	if g0 != 0 {
		Y = gX
		Z = gZ
		aa = gY
		gO = g0
		cC = gW
		goto bv
	}
	if c&1 == 0 {
		goto A
	}
	g1 = gX
	g2 = gZ
	g3 = gY
	g4 = gW
	goto z
bp:
	ab = f
	ac = d
	ad = f
	g6 = c & -2
	cF = g5
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g9 = g7 - g8
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9 - cF
	cG = 4
	ha = *(*int32)(unsafe.Add(a, uint32(ac+cG)))
	hb = *(*int32)(unsafe.Add(a, uint32(ad+cG)))
	hc = ha - hb
	hd = base.B2i32(uint32(g7) < uint32(g8)) | base.B2i32(uint32(g9) < uint32(cF))
	*(*int32)(unsafe.Add(a, uint32(ab+cG))) = hc - hd
	he = base.B2i32(uint32(ha) < uint32(hb)) | base.B2i32(uint32(hc) < uint32(hd))
	cH = 8
	hf = ab + cH
	hg = ad + cH
	hh = ac + cH
	hi = g6 - 2
	if hi != 0 {
		ab = hf
		ac = hh
		ad = hg
		g6 = hi
		cF = he
		goto bw
	}
	if c&1 == 0 {
		goto br
	}
	hj = hf
	hk = hh
	hl = hg
	hm = he
	goto bq
bs:
	ae = l2
	af = f
	ag = n
	ho = c & -2
	hp = cI
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	th = *(*int32)(unsafe.Add(a, uint32(af)))
	cJ = hq + th
	hr = hp + cJ
	*(*int32)(unsafe.Add(a, uint32(ae))) = hr
	cK = 4
	hs = *(*int32)(unsafe.Add(a, uint32(ag+cK)))
	ti = *(*int32)(unsafe.Add(a, uint32(af+cK)))
	cL = hs + ti
	ht = cL + (base.B2i32(uint32(cJ) < uint32(hq)) | base.B2i32(uint32(hr) < uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae+cK))) = ht
	cM = base.B2i32(uint32(cL) < uint32(hs)) | base.B2i32(uint32(ht) < uint32(cL))
	cN = 8
	hu = ae + cN
	hv = ag + cN
	hw = af + cN
	hx = ho - 2
	if hx != 0 {
		ae = hu
		af = hw
		ag = hv
		ho = hx
		hp = cM
		goto bx
	}
	if c&1 == 0 {
		hE = cM
		goto bu
	}
	hy = hu
	hz = hw
	hA = hv
	hB = cM
	goto bt
bi:
	ah = d
	ai = d
	aj = j
	hG = c & -2
	cP = hF
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ai)))
	hI = *(*int32)(unsafe.Add(a, uint32(aj)))
	hJ = hH - hI
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ - cP
	cQ = 4
	hK = *(*int32)(unsafe.Add(a, uint32(ai+cQ)))
	hL = *(*int32)(unsafe.Add(a, uint32(aj+cQ)))
	hM = hK - hL
	hN = base.B2i32(uint32(hH) < uint32(hI)) | base.B2i32(uint32(hJ) < uint32(cP))
	*(*int32)(unsafe.Add(a, uint32(ah+cQ))) = hM - hN
	hO = base.B2i32(uint32(hK) < uint32(hL)) | base.B2i32(uint32(hM) < uint32(hN))
	cR = 8
	hP = ah + cR
	hQ = aj + cR
	hR = ai + cR
	hS = hG - 2
	if hS != 0 {
		ah = hP
		ai = hR
		aj = hQ
		hG = hS
		cP = hO
		goto by
	}
	if c&1 == 0 {
		goto bk
	}
	hT = hP
	hU = hR
	hV = hQ
	hW = hO
	goto bj
bl:
	ak = f
	al = f
	am = d
	hY = c & -2
	hZ = hX
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(am)))
	tm = *(*int32)(unsafe.Add(a, uint32(al)))
	cS = h0 + tm
	h1 = hZ + cS
	*(*int32)(unsafe.Add(a, uint32(ak))) = h1
	cT = 4
	h2 = *(*int32)(unsafe.Add(a, uint32(am+cT)))
	tn = *(*int32)(unsafe.Add(a, uint32(al+cT)))
	cU = h2 + tn
	h3 = cU + (base.B2i32(uint32(cS) < uint32(h0)) | base.B2i32(uint32(h1) < uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(ak+cT))) = h3
	cV = base.B2i32(uint32(cU) < uint32(h2)) | base.B2i32(uint32(h3) < uint32(cU))
	cW = 8
	h4 = ak + cW
	h5 = am + cW
	h6 = al + cW
	h7 = hY - 2
	if h7 != 0 {
		ak = h4
		al = h6
		am = h5
		hY = h7
		hZ = cV
		goto bz
	}
	if c&1 == 0 {
		an = cV
		goto bn
	}
	h8 = h4
	h9 = h6
	ia = h5
	ib = cV
	goto bm
E:
	iC = 0
	if c != 1 {
		goto bA
	}
	iQ = l2
	iR = f
	iS = n
	iT = iC
bB:
	tr = *(*int32)(unsafe.Add(a, uint32(iR)))
	ts = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = tr - ts - iT
bC:
	iU = 1
	ay = 0
	az = C
	E = cY
	aA = iU
	aB = iU
	goto b
F:
	ap = l2
	aq = n
	ar = f
	ik = c & -2
	cZ = ij
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq)))
	im = *(*int32)(unsafe.Add(a, uint32(ar)))
	in = il - im
	*(*int32)(unsafe.Add(a, uint32(ap))) = in - cZ
	c0 = 4
	io = *(*int32)(unsafe.Add(a, uint32(aq+c0)))
	ip = *(*int32)(unsafe.Add(a, uint32(ar+c0)))
	iq = io - ip
	ir = base.B2i32(uint32(il) < uint32(im)) | base.B2i32(uint32(in) < uint32(cZ))
	*(*int32)(unsafe.Add(a, uint32(ap+c0))) = iq - ir
	is = base.B2i32(uint32(io) < uint32(ip)) | base.B2i32(uint32(iq) < uint32(ir))
	c1 = 8
	it = ap + c1
	iu = ar + c1
	iv = aq + c1
	iw = ik - 2
	if iw != 0 {
		ap = it
		aq = iv
		ar = iu
		ik = iw
		cZ = is
		goto bD
	}
	if c&1 == 0 {
		goto H
	}
	ix = it
	iy = iv
	iz = iu
	iA = is
	goto G
bA:
	as = l2
	at = f
	au = n
	iD = c & -2
	c2 = iC
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(at)))
	iF = *(*int32)(unsafe.Add(a, uint32(au)))
	iG = iE - iF
	*(*int32)(unsafe.Add(a, uint32(as))) = iG - c2
	c3 = 4
	iH = *(*int32)(unsafe.Add(a, uint32(at+c3)))
	iI = *(*int32)(unsafe.Add(a, uint32(au+c3)))
	iJ = iH - iI
	iK = base.B2i32(uint32(iE) < uint32(iF)) | base.B2i32(uint32(iG) < uint32(c2))
	*(*int32)(unsafe.Add(a, uint32(as+c3))) = iJ - iK
	iL = base.B2i32(uint32(iH) < uint32(iI)) | base.B2i32(uint32(iJ) < uint32(iK))
	c4 = 8
	iM = as + c4
	iN = au + c4
	iO = at + c4
	iP = iD - 2
	if iP != 0 {
		as = iM
		at = iO
		au = iN
		iD = iP
		c2 = iL
		goto bE
	}
	if c&1 == 0 {
		goto bC
	}
	iQ = iM
	iR = iO
	iS = iN
	iT = iL
	goto bB
bf:
	av = l2
	aw = f
	ax = n
	iW = c & -2
	c5 = iV
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aw)))
	iY = *(*int32)(unsafe.Add(a, uint32(ax)))
	iZ = iX - iY
	*(*int32)(unsafe.Add(a, uint32(av))) = iZ - c5
	c6 = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(aw+c6)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ax+c6)))
	i2 = i0 - i1
	i3 = base.B2i32(uint32(iX) < uint32(iY)) | base.B2i32(uint32(iZ) < uint32(c5))
	*(*int32)(unsafe.Add(a, uint32(av+c6))) = i2 - i3
	c7 = base.B2i32(uint32(i0) < uint32(i1)) | base.B2i32(uint32(i2) < uint32(i3))
	c8 = 8
	i4 = av + c8
	i5 = ax + c8
	i6 = aw + c8
	i7 = iW - 2
	if i7 != 0 {
		av = i4
		aw = i6
		ax = i5
		iW = i7
		c5 = c7
		goto bF
	}
	if c&1 == 0 {
		je = c7
		goto bh
	}
	i8 = i4
	i9 = i6
	ja = i5
	c9 = c7
	goto bg
I:
	m.StepsLeft = b - 1
	tt = Fn16566(m, k, n, c, o, e)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	goto J
K:
	aC = n
	aD = i
	aE = k
	jh = l & -2
	ji = jg
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	tx = *(*int32)(unsafe.Add(a, uint32(aD)))
	da = jj + tx
	jk = ji + da
	*(*int32)(unsafe.Add(a, uint32(aC))) = jk
	db = 4
	jl = *(*int32)(unsafe.Add(a, uint32(aE+db)))
	ty = *(*int32)(unsafe.Add(a, uint32(aD+db)))
	dc = jl + ty
	jm = dc + (base.B2i32(uint32(da) < uint32(jj)) | base.B2i32(uint32(jk) < uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aC+db))) = jm
	dd = base.B2i32(uint32(dc) < uint32(jl)) | base.B2i32(uint32(jm) < uint32(dc))
	de = 8
	jn = aC + de
	jo = aE + de
	jp = aD + de
	jq = jh - 2
	if jq != 0 {
		aC = jn
		aD = jp
		aE = jo
		jh = jq
		ji = dd
		goto bG
	}
	if l&1 == 0 {
		jx = dd
		goto M
	}
	jr = jn
	js = jp
	jt = jo
	ju = dd
	goto L
P:
	jU = 0
	if e != 1 {
		goto bH
	}
	j8 = g
	j9 = v
	ka = w
	kb = jU
bI:
	tC = *(*int32)(unsafe.Add(a, uint32(j9)))
	tD = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = tC - tD - kb
bJ:
	kc = E ^ 1
	kd = 0
	goto T
Q:
	aG = g
	aH = w
	aI = v
	jD = e & -2
	dg = jC
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aH)))
	jF = *(*int32)(unsafe.Add(a, uint32(aI)))
	jG = jE - jF
	*(*int32)(unsafe.Add(a, uint32(aG))) = jG - dg
	dh = 4
	jH = *(*int32)(unsafe.Add(a, uint32(aH+dh)))
	jI = *(*int32)(unsafe.Add(a, uint32(aI+dh)))
	jJ = jH - jI
	jK = base.B2i32(uint32(jE) < uint32(jF)) | base.B2i32(uint32(jG) < uint32(dg))
	*(*int32)(unsafe.Add(a, uint32(aG+dh))) = jJ - jK
	jL = base.B2i32(uint32(jH) < uint32(jI)) | base.B2i32(uint32(jJ) < uint32(jK))
	di = 8
	jM = aG + di
	jN = aI + di
	jO = aH + di
	jP = jD - 2
	if jP != 0 {
		aG = jM
		aH = jO
		aI = jN
		jD = jP
		dg = jL
		goto bK
	}
	if e&1 == 0 {
		goto S
	}
	jQ = jM
	jR = jO
	jS = jN
	jT = jL
	goto R
bH:
	aJ = g
	aK = v
	aL = w
	jV = e & -2
	dj = jU
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aK)))
	jX = *(*int32)(unsafe.Add(a, uint32(aL)))
	jY = jW - jX
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jY - dj
	dk = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(aK+dk)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aL+dk)))
	j1 = jZ - j0
	j2 = base.B2i32(uint32(jW) < uint32(jX)) | base.B2i32(uint32(jY) < uint32(dj))
	*(*int32)(unsafe.Add(a, uint32(aJ+dk))) = j1 - j2
	j3 = base.B2i32(uint32(jZ) < uint32(j0)) | base.B2i32(uint32(j1) < uint32(j2))
	dl = 8
	j4 = aJ + dl
	j5 = aL + dl
	j6 = aK + dl
	j7 = jV - 2
	if j7 != 0 {
		aJ = j4
		aK = j6
		aL = j5
		jV = j7
		dj = j3
		goto bL
	}
	if e&1 == 0 {
		goto bJ
	}
	j8 = j4
	j9 = j6
	ka = j5
	kb = j3
	goto bI
U:
	m.StepsLeft = b - 1
	tE = Fn16566(m, k, d, c, g, e)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	goto V
g:
	if uint32(e) <= uint32(r) {
		goto bM
	}
	m.StepsLeft = b - 1
	t0 = Fn16566(m, d, g, e, f, r)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	G = dD
	A = dE
	goto c
W:
	ke = 2
	kf = s
	aM = e << (uint(ke) % 32)
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = kf - 1
	if kg <= 0 {
		goto bO
	}
	kh = 4
	ki = *(*int32)(unsafe.Add(a, uint32(aM+p-kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(aM+(l2+c<<(uint(ke)%32)))))
	if ki == kj {
		kf = kg
		aM = aM - kh
		goto bN
	}
	if uint32(ki) <= uint32(kj) {
		goto bP
	}
bO:
	kk = 0
	if e != 1 {
		goto bQ
	}
	ky = g
	kz = p
	kA = g
	kB = kk
bR:
	tI = *(*int32)(unsafe.Add(a, uint32(kz)))
	tJ = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = tI - tJ - kB
bS:
	kU = 0
bT:
	kV = g + e<<2
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	dD = kU
	dE = kV
	goto g
bP:
	kC = 0
	if e != 1 {
		goto bU
	}
	kQ = g
	kR = g
	kS = p
	kT = kC
bV:
	tK = *(*int32)(unsafe.Add(a, uint32(kR)))
	tL = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = tK - tL - kT
bW:
	kU = 1
	goto bT
bQ:
	aN = g
	aO = p
	aP = g
	kl = e & -2
	dm = kk
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(aO)))
	kn = *(*int32)(unsafe.Add(a, uint32(aP)))
	ko = km - kn
	*(*int32)(unsafe.Add(a, uint32(aN))) = ko - dm
	dn = 4
	kp = *(*int32)(unsafe.Add(a, uint32(aO+dn)))
	kq = *(*int32)(unsafe.Add(a, uint32(aP+dn)))
	kr = kp - kq
	ks = base.B2i32(uint32(km) < uint32(kn)) | base.B2i32(uint32(ko) < uint32(dm))
	*(*int32)(unsafe.Add(a, uint32(aN+dn))) = kr - ks
	kt = base.B2i32(uint32(kp) < uint32(kq)) | base.B2i32(uint32(kr) < uint32(ks))
	do = 8
	ku = aN + do
	kv = aP + do
	kw = aO + do
	kx = kl - 2
	if kx != 0 {
		aN = ku
		aO = kw
		aP = kv
		kl = kx
		dm = kt
		goto bX
	}
	if e&1 == 0 {
		goto bS
	}
	ky = ku
	kz = kw
	kA = kv
	kB = kt
	goto bR
bU:
	aQ = g
	aR = g
	aS = p
	kD = e & -2
	dp = kC
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aR)))
	kF = *(*int32)(unsafe.Add(a, uint32(aS)))
	kG = kE - kF
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kG - dp
	dq = 4
	kH = *(*int32)(unsafe.Add(a, uint32(aR+dq)))
	kI = *(*int32)(unsafe.Add(a, uint32(aS+dq)))
	kJ = kH - kI
	kK = base.B2i32(uint32(kE) < uint32(kF)) | base.B2i32(uint32(kG) < uint32(dp))
	*(*int32)(unsafe.Add(a, uint32(aQ+dq))) = kJ - kK
	kL = base.B2i32(uint32(kH) < uint32(kI)) | base.B2i32(uint32(kJ) < uint32(kK))
	dr = 8
	kM = aQ + dr
	kN = aS + dr
	kO = aR + dr
	kP = kD - 2
	if kP != 0 {
		aQ = kM
		aR = kO
		aS = kN
		kD = kP
		dp = kL
		goto bY
	}
	if e&1 == 0 {
		goto bW
	}
	kQ = kM
	kR = kO
	kS = kN
	kT = kL
	goto bV
X:
	aU = g
	aV = g
	aW = p
	kX = e & -2
	kY = kW
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	tM = *(*int32)(unsafe.Add(a, uint32(aV)))
	ds = kZ + tM
	k0 = kY + ds
	*(*int32)(unsafe.Add(a, uint32(aU))) = k0
	dt = 4
	k1 = *(*int32)(unsafe.Add(a, uint32(aW+dt)))
	tN = *(*int32)(unsafe.Add(a, uint32(aV+dt)))
	du = k1 + tN
	k2 = du + (base.B2i32(uint32(ds) < uint32(kZ)) | base.B2i32(uint32(k0) < uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aU+dt))) = k2
	dv = base.B2i32(uint32(du) < uint32(k1)) | base.B2i32(uint32(k2) < uint32(du))
	dw = 8
	k3 = aU + dw
	k4 = aW + dw
	k5 = aV + dw
	k6 = kX - 2
	if k6 != 0 {
		aU = k3
		aV = k5
		aW = k4
		kX = k6
		kY = dv
		goto bZ
	}
	if e&1 == 0 {
		dy = dv
		goto Z
	}
	k7 = k3
	k8 = k5
	k9 = k4
	la = dv
	goto Y
aa:
	m.StepsLeft = b - 1
	tP = Fn16566(m, d, f, c, g, s)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	goto ab
ac:
	aY = aX
	aZ = aX
	a0 = g
	lf = s & -2
	lg = le
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a0)))
	tU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dz = lh + tU
	li = lg + dz
	*(*int32)(unsafe.Add(a, uint32(aY))) = li
	dA = 4
	lj = *(*int32)(unsafe.Add(a, uint32(a0+dA)))
	tV = *(*int32)(unsafe.Add(a, uint32(aZ+dA)))
	dB = lj + tV
	lk = dB + (base.B2i32(uint32(dz) < uint32(lh)) | base.B2i32(uint32(li) < uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aY+dA))) = lk
	ll = base.B2i32(uint32(dB) < uint32(lj)) | base.B2i32(uint32(lk) < uint32(dB))
	dC = 8
	lm = aY + dC
	ln = a0 + dC
	lo = aZ + dC
	lp = lf - 2
	if lp != 0 {
		aY = lm
		aZ = lo
		a0 = ln
		lf = lp
		lg = ll
		goto b0
	}
	if s&1 == 0 {
		goto ae
	}
	lq = lm
	lr = lo
	ls = ln
	lt = ll
	goto ad
bM:
	m.StepsLeft = b - 1
	tY = Fn16566(m, d, f, r, g, e)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	G = dD
	A = dE
	goto c
af:
	dF = l<<3 + l2 + 8
	dG = lv + d
	lw = l + 2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = lw - 1
	if lx <= 0 {
		goto b2
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dG)))
	lz = *(*int32)(unsafe.Add(a, uint32(dF)))
	lA = 4
	if ly == lz {
		dF = dF - lA
		dG = dG - lA
		lw = lx
		goto b1
	}
	if uint32(lz) <= uint32(ly) {
		goto b3
	}
b2:
	lB = 0
	if u != 1 {
		goto b4
	}
	lP = d
	lQ = i
	lR = d
	lS = lB
b5:
	t2 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	t3 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = t2 - t3 - lS
b6:
	x = 0
	goto h
b3:
	lT = 0
	if u != 1 {
		goto b7
	}
	ma = d
	mb = d
	mc = i
	md = lT
b8:
	t4 = *(*int32)(unsafe.Add(a, uint32(mb)))
	t5 = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = t4 - t5 - md
b9:
	x = 1
	goto h
b4:
	a1 = d
	a2 = i
	a3 = d
	lC = u & -2
	dH = lB
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(a2)))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)))
	lF = lD - lE
	*(*int32)(unsafe.Add(a, uint32(a1))) = lF - dH
	dI = 4
	lG = *(*int32)(unsafe.Add(a, uint32(a2+dI)))
	lH = *(*int32)(unsafe.Add(a, uint32(a3+dI)))
	lI = lG - lH
	lJ = base.B2i32(uint32(lD) < uint32(lE)) | base.B2i32(uint32(lF) < uint32(dH))
	*(*int32)(unsafe.Add(a, uint32(a1+dI))) = lI - lJ
	lK = base.B2i32(uint32(lG) < uint32(lH)) | base.B2i32(uint32(lI) < uint32(lJ))
	dJ = 8
	lL = a1 + dJ
	lM = a3 + dJ
	lN = a2 + dJ
	lO = lC - 2
	if lO != 0 {
		a1 = lL
		a2 = lN
		a3 = lM
		lC = lO
		dH = lK
		goto ca
	}
	if u&1 == 0 {
		goto b6
	}
	lP = lL
	lQ = lN
	lR = lM
	lS = lK
	goto b5
b7:
	a4 = d
	a5 = d
	a6 = i
	lU = u & -2
	dK = lT
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(a5)))
	lW = *(*int32)(unsafe.Add(a, uint32(a6)))
	lX = lV - lW
	*(*int32)(unsafe.Add(a, uint32(a4))) = lX - dK
	dL = 4
	lY = *(*int32)(unsafe.Add(a, uint32(a5+dL)))
	lZ = *(*int32)(unsafe.Add(a, uint32(a6+dL)))
	l3 = lY - lZ
	l4 = base.B2i32(uint32(lV) < uint32(lW)) | base.B2i32(uint32(lX) < uint32(dK))
	*(*int32)(unsafe.Add(a, uint32(a4+dL))) = l3 - l4
	l5 = base.B2i32(uint32(lY) < uint32(lZ)) | base.B2i32(uint32(l3) < uint32(l4))
	dM = 8
	l6 = a4 + dM
	l7 = a6 + dM
	l8 = a5 + dM
	l9 = lU - 2
	if l9 != 0 {
		a4 = l6
		a5 = l8
		a6 = l7
		lU = l9
		dK = l5
		goto cb
	}
	if u&1 == 0 {
		goto b9
	}
	ma = l6
	mb = l8
	mc = l7
	md = l5
	goto b8
ag:
	a7 = d
	a8 = d
	a9 = i
	mf = u & -2
	mg = me
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = *(*int32)(unsafe.Add(a, uint32(a9)))
	t6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	dN = mh + t6
	mi = mg + dN
	*(*int32)(unsafe.Add(a, uint32(a7))) = mi
	dO = 4
	mj = *(*int32)(unsafe.Add(a, uint32(a9+dO)))
	t7 = *(*int32)(unsafe.Add(a, uint32(a8+dO)))
	dP = mj + t7
	mk = dP + (base.B2i32(uint32(dN) < uint32(mh)) | base.B2i32(uint32(mi) < uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(a7+dO))) = mk
	ml = base.B2i32(uint32(dP) < uint32(mj)) | base.B2i32(uint32(mk) < uint32(dP))
	dQ = 8
	mm = a7 + dQ
	mn = a9 + dQ
	mo = a8 + dQ
	mp = mf - 2
	if mp != 0 {
		a7 = mm
		a8 = mo
		a9 = mn
		mf = mp
		mg = ml
		goto cc
	}
	if u&1 == 0 {
		goto ai
	}
	mq = mm
	mr = mo
	ms = mn
	mt = ml
	goto ah
ak:
	ns = 0
	if e != 1 {
		goto cd
	}
	nF = g
	nG = g
	nH = o
	d7 = ns
ce:
	nI = *(*int32)(unsafe.Add(a, uint32(nG)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nH)))
	nK = nI - nJ
	*(*int32)(unsafe.Add(a, uint32(nF))) = nK - d7
	nL = base.B2i32(uint32(nI) < uint32(nJ)) | base.B2i32(uint32(nK) < uint32(d7))
cf:
	ui = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ui - nL
	d8 = 0
	goto i
n:
	d8 = 1
	goto i
aj:
	mu = 0
	if e != 1 {
		goto cg
	}
	mF = g
	mG = g
	mH = o
	mI = mu
ch:
	mJ = *(*int32)(unsafe.Add(a, uint32(mH)))
	uc = *(*int32)(unsafe.Add(a, uint32(mG)))
	dW = mJ + uc
	mK = dW + mI
	*(*int32)(unsafe.Add(a, uint32(mF))) = mK
	mL = base.B2i32(uint32(dW) < uint32(mJ)) | base.B2i32(uint32(mK) < uint32(dW))
ci:
	*(*int32)(unsafe.Add(a, uint32(A))) = mL
	goto n
cg:
	ba = g
	bb = g
	bc = o
	mv = e & -2
	mw = mu
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bc)))
	ua = *(*int32)(unsafe.Add(a, uint32(bb)))
	dR = mx + ua
	my = mw + dR
	*(*int32)(unsafe.Add(a, uint32(ba))) = my
	dS = 4
	mz = *(*int32)(unsafe.Add(a, uint32(bc+dS)))
	ub = *(*int32)(unsafe.Add(a, uint32(bb+dS)))
	dT = mz + ub
	mA = dT + (base.B2i32(uint32(dR) < uint32(mx)) | base.B2i32(uint32(my) < uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ba+dS))) = mA
	dU = base.B2i32(uint32(dT) < uint32(mz)) | base.B2i32(uint32(mA) < uint32(dT))
	dV = 8
	mB = ba + dV
	mC = bc + dV
	mD = bb + dV
	mE = mv - 2
	if mE != 0 {
		ba = mB
		bb = mD
		bc = mC
		mv = mE
		mw = dU
		goto cj
	}
	if e&1 == 0 {
		mL = dU
		goto ci
	}
	mF = mB
	mG = mD
	mH = mC
	mI = dU
	goto ch
an:
	na = 0
	if e != 1 {
		goto ck
	}
	no = g
	np = o
	nq = g
	nr = na
cl:
	ug = *(*int32)(unsafe.Add(a, uint32(np)))
	uh = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(no))) = ug - uh - nr
cm:
	goto n
ao:
	be = g
	bf = g
	bg = o
	mT = e & -2
	dX = mS
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bf)))
	mV = *(*int32)(unsafe.Add(a, uint32(bg)))
	mW = mU - mV
	*(*int32)(unsafe.Add(a, uint32(be))) = mW - dX
	dY = 4
	mX = *(*int32)(unsafe.Add(a, uint32(bf+dY)))
	mY = *(*int32)(unsafe.Add(a, uint32(bg+dY)))
	mZ = mX - mY
	m0 = base.B2i32(uint32(mU) < uint32(mV)) | base.B2i32(uint32(mW) < uint32(dX))
	*(*int32)(unsafe.Add(a, uint32(be+dY))) = mZ - m0
	m1 = base.B2i32(uint32(mX) < uint32(mY)) | base.B2i32(uint32(mZ) < uint32(m0))
	dZ = 8
	m2 = be + dZ
	m3 = bg + dZ
	m4 = bf + dZ
	m5 = mT - 2
	if m5 != 0 {
		be = m2
		bf = m4
		bg = m3
		mT = m5
		dX = m1
		goto cn
	}
	if e&1 == 0 {
		goto aq
	}
	m6 = m2
	m7 = m4
	m8 = m3
	m9 = m1
	goto ap
ck:
	bh = g
	bi = o
	bj = g
	nb = e & -2
	d0 = na
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bi)))
	nd = *(*int32)(unsafe.Add(a, uint32(bj)))
	ne = nc - nd
	*(*int32)(unsafe.Add(a, uint32(bh))) = ne - d0
	d1 = 4
	nf = *(*int32)(unsafe.Add(a, uint32(bi+d1)))
	ng = *(*int32)(unsafe.Add(a, uint32(bj+d1)))
	nh = nf - ng
	ni = base.B2i32(uint32(nc) < uint32(nd)) | base.B2i32(uint32(ne) < uint32(d0))
	*(*int32)(unsafe.Add(a, uint32(bh+d1))) = nh - ni
	nj = base.B2i32(uint32(nf) < uint32(ng)) | base.B2i32(uint32(nh) < uint32(ni))
	d2 = 8
	nk = bh + d2
	nl = bj + d2
	nm = bi + d2
	nn = nb - 2
	if nn != 0 {
		bh = nk
		bi = nm
		bj = nl
		nb = nn
		d0 = nj
		goto co
	}
	if e&1 == 0 {
		goto cm
	}
	no = nk
	np = nm
	nq = nl
	nr = nj
	goto cl
cd:
	bk = g
	bl = g
	bm = o
	nt = e & -2
	d3 = ns
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bl)))
	nv = *(*int32)(unsafe.Add(a, uint32(bm)))
	nw = nu - nv
	*(*int32)(unsafe.Add(a, uint32(bk))) = nw - d3
	d4 = 4
	nx = *(*int32)(unsafe.Add(a, uint32(bl+d4)))
	ny = *(*int32)(unsafe.Add(a, uint32(bm+d4)))
	nz = nx - ny
	nA = base.B2i32(uint32(nu) < uint32(nv)) | base.B2i32(uint32(nw) < uint32(d3))
	*(*int32)(unsafe.Add(a, uint32(bk+d4))) = nz - nA
	d5 = base.B2i32(uint32(nx) < uint32(ny)) | base.B2i32(uint32(nz) < uint32(nA))
	d6 = 8
	nB = bk + d6
	nC = bm + d6
	nD = bl + d6
	nE = nt - 2
	if nE != 0 {
		bk = nB
		bl = nD
		bm = nC
		nt = nE
		d3 = d5
		goto cp
	}
	if e&1 == 0 {
		nL = d5
		goto cf
	}
	nF = nB
	nG = nD
	nH = nC
	d7 = d5
	goto ce
ar:
	m.StepsLeft = b - 1
	uj = Fn16566(m, i, j, c, g, s)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	goto as
at:
	nM = 0
	if c != 1 {
		goto cq
	}
	n0 = f
	n1 = j
	n2 = f
	n3 = nM
cr:
	un = *(*int32)(unsafe.Add(a, uint32(n1)))
	uo = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = un - uo - n3
cs:
	goto ax
cq:
	bn = f
	bo = j
	bp = f
	nN = c & -2
	d9 = nM
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(bo)))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)))
	nQ = nO - nP
	*(*int32)(unsafe.Add(a, uint32(bn))) = nQ - d9
	ea = 4
	nR = *(*int32)(unsafe.Add(a, uint32(bo+ea)))
	nS = *(*int32)(unsafe.Add(a, uint32(bp+ea)))
	nT = nR - nS
	nU = base.B2i32(uint32(nO) < uint32(nP)) | base.B2i32(uint32(nQ) < uint32(d9))
	*(*int32)(unsafe.Add(a, uint32(bn+ea))) = nT - nU
	nV = base.B2i32(uint32(nR) < uint32(nS)) | base.B2i32(uint32(nT) < uint32(nU))
	eb = 8
	nW = bn + eb
	nX = bp + eb
	nY = bo + eb
	nZ = nN - 2
	if nZ != 0 {
		bn = nW
		bo = nY
		bp = nX
		nN = nZ
		d9 = nV
		goto ct
	}
	if c&1 == 0 {
		goto cs
	}
	n0 = nW
	n1 = nY
	n2 = nX
	n3 = nV
	goto cr
au:
	bq = f
	br = f
	bs = j
	n6 = c & -2
	n7 = n5
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	up = *(*int32)(unsafe.Add(a, uint32(br)))
	ec = n8 + up
	n9 = n7 + ec
	*(*int32)(unsafe.Add(a, uint32(bq))) = n9
	ed = 4
	oa = *(*int32)(unsafe.Add(a, uint32(bs+ed)))
	uq = *(*int32)(unsafe.Add(a, uint32(br+ed)))
	ee = oa + uq
	ob = ee + (base.B2i32(uint32(ec) < uint32(n8)) | base.B2i32(uint32(n9) < uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bq+ed))) = ob
	ef = base.B2i32(uint32(ee) < uint32(oa)) | base.B2i32(uint32(ob) < uint32(ee))
	eg = 8
	oc = bq + eg
	od = bs + eg
	oe = br + eg
	of = n6 - 2
	if of != 0 {
		bq = oc
		br = oe
		bs = od
		n6 = of
		n7 = ef
		goto cu
	}
	if c&1 == 0 {
		om = ef
		goto aw
	}
	og = oc
	oh = oe
	oi = od
	oj = ef
	goto av
ay:
	on = 2
	ei = l<<3 + l2 + 8
	ej = d + l<<(uint(on)%32)
	oo = l + on
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = oo - 1
	if op <= 0 {
		goto cw
	}
	oq = *(*int32)(unsafe.Add(a, uint32(ei)))
	or = *(*int32)(unsafe.Add(a, uint32(ej)))
	os = 4
	if or == oq {
		ei = ei - os
		ej = ej - os
		oo = op
		goto cv
	}
	if uint32(or) <= uint32(oq) {
		goto cx
	}
cw:
	ot = 0
	if h != 1 {
		goto cy
	}
	oH = j
	oI = d
	oJ = i
	oK = ot
cz:
	ut = *(*int32)(unsafe.Add(a, uint32(oI)))
	uu = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = ut - uu - oK
cA:
	goto j
cx:
	oL = 0
	if h != 1 {
		goto cB
	}
	oZ = j
	o0 = i
	o1 = d
	o2 = oL
cC:
	uv = *(*int32)(unsafe.Add(a, uint32(o0)))
	uw = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = uv - uw - o2
cD:
	pj = x ^ 1
	goto aB
cy:
	bt = j
	bu = d
	bv = i
	ou = h & -2
	ek = ot
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bu)))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)))
	ox = ov - ow
	*(*int32)(unsafe.Add(a, uint32(bt))) = ox - ek
	el = 4
	oy = *(*int32)(unsafe.Add(a, uint32(bu+el)))
	oz = *(*int32)(unsafe.Add(a, uint32(bv+el)))
	oA = oy - oz
	oB = base.B2i32(uint32(ov) < uint32(ow)) | base.B2i32(uint32(ox) < uint32(ek))
	*(*int32)(unsafe.Add(a, uint32(bt+el))) = oA - oB
	oC = base.B2i32(uint32(oy) < uint32(oz)) | base.B2i32(uint32(oA) < uint32(oB))
	em = 8
	oD = bt + em
	oE = bv + em
	oF = bu + em
	oG = ou - 2
	if oG != 0 {
		bt = oD
		bu = oF
		bv = oE
		ou = oG
		ek = oC
		goto cE
	}
	if h&1 == 0 {
		goto cA
	}
	oH = oD
	oI = oF
	oJ = oE
	oK = oC
	goto cz
cB:
	bw = j
	bx = i
	by = d
	oM = h & -2
	en = oL
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bx)))
	oO = *(*int32)(unsafe.Add(a, uint32(by)))
	oP = oN - oO
	*(*int32)(unsafe.Add(a, uint32(bw))) = oP - en
	eo = 4
	oQ = *(*int32)(unsafe.Add(a, uint32(bx+eo)))
	oR = *(*int32)(unsafe.Add(a, uint32(by+eo)))
	oS = oQ - oR
	oT = base.B2i32(uint32(oN) < uint32(oO)) | base.B2i32(uint32(oP) < uint32(en))
	*(*int32)(unsafe.Add(a, uint32(bw+eo))) = oS - oT
	oU = base.B2i32(uint32(oQ) < uint32(oR)) | base.B2i32(uint32(oS) < uint32(oT))
	ep = 8
	oV = bw + ep
	oW = by + ep
	oX = bx + ep
	oY = oM - 2
	if oY != 0 {
		bw = oV
		bx = oX
		by = oW
		oM = oY
		en = oU
		goto cF
	}
	if h&1 == 0 {
		goto cD
	}
	oZ = oV
	o0 = oX
	o1 = oW
	o2 = oU
	goto cC
az:
	bz = j
	bA = d
	bB = i
	o4 = h & -2
	o5 = o3
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	ux = *(*int32)(unsafe.Add(a, uint32(bA)))
	eq = o6 + ux
	o7 = o5 + eq
	*(*int32)(unsafe.Add(a, uint32(bz))) = o7
	er = 4
	o8 = *(*int32)(unsafe.Add(a, uint32(bB+er)))
	uy = *(*int32)(unsafe.Add(a, uint32(bA+er)))
	es = o8 + uy
	o9 = es + (base.B2i32(uint32(eq) < uint32(o6)) | base.B2i32(uint32(o7) < uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bz+er))) = o9
	pa = base.B2i32(uint32(es) < uint32(o8)) | base.B2i32(uint32(o9) < uint32(es))
	et = 8
	pb = bz + et
	pc = bB + et
	pd = bA + et
	pe = o4 - 2
	if pe != 0 {
		bz = pb
		bA = pd
		bB = pc
		o4 = pe
		o5 = pa
		goto cG
	}
	if h&1 == 0 {
		goto j
	}
	pf = pb
	pg = pd
	ph = pc
	pi = pa
	goto aA
aC:
	pk = 2
	pl = 12
	eu = l*pl + l2 + pl
	ev = d + l<<(uint(pk)%32)
	pm = l + pk
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = pm - 1
	if pn <= 0 {
		goto cI
	}
	po = *(*int32)(unsafe.Add(a, uint32(eu)))
	pp = *(*int32)(unsafe.Add(a, uint32(ev)))
	pq = 4
	if po == pp {
		eu = eu - pq
		ev = ev - pq
		pm = pn
		goto cH
	}
	if uint32(pp) <= uint32(po) {
		goto cJ
	}
cI:
	pr = 0
	if h != 1 {
		goto cK
	}
	pF = d
	pG = d
	pH = k
	pI = pr
cL:
	uB = *(*int32)(unsafe.Add(a, uint32(pG)))
	uC = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = uB - uC - pI
cM:
	bL = x
	goto k
cJ:
	pJ = 0
	if h != 1 {
		goto cN
	}
	pX = d
	pY = k
	pZ = d
	p0 = pJ
cO:
	uD = *(*int32)(unsafe.Add(a, uint32(pY)))
	uE = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = uD - uE - p0
cP:
	bL = x ^ 1
	goto k
cK:
	bC = d
	bD = d
	bE = k
	ps = h & -2
	ew = pr
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bD)))
	pu = *(*int32)(unsafe.Add(a, uint32(bE)))
	pv = pt - pu
	*(*int32)(unsafe.Add(a, uint32(bC))) = pv - ew
	ex = 4
	pw = *(*int32)(unsafe.Add(a, uint32(bD+ex)))
	px = *(*int32)(unsafe.Add(a, uint32(bE+ex)))
	py = pw - px
	pz = base.B2i32(uint32(pt) < uint32(pu)) | base.B2i32(uint32(pv) < uint32(ew))
	*(*int32)(unsafe.Add(a, uint32(bC+ex))) = py - pz
	pA = base.B2i32(uint32(pw) < uint32(px)) | base.B2i32(uint32(py) < uint32(pz))
	ey = 8
	pB = bC + ey
	pC = bE + ey
	pD = bD + ey
	pE = ps - 2
	if pE != 0 {
		bC = pB
		bD = pD
		bE = pC
		ps = pE
		ew = pA
		goto cQ
	}
	if h&1 == 0 {
		goto cM
	}
	pF = pB
	pG = pD
	pH = pC
	pI = pA
	goto cL
cN:
	bF = d
	bG = k
	bH = d
	pK = h & -2
	ez = pJ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bG)))
	pM = *(*int32)(unsafe.Add(a, uint32(bH)))
	pN = pL - pM
	*(*int32)(unsafe.Add(a, uint32(bF))) = pN - ez
	eA = 4
	pO = *(*int32)(unsafe.Add(a, uint32(bG+eA)))
	pP = *(*int32)(unsafe.Add(a, uint32(bH+eA)))
	pQ = pO - pP
	pR = base.B2i32(uint32(pL) < uint32(pM)) | base.B2i32(uint32(pN) < uint32(ez))
	*(*int32)(unsafe.Add(a, uint32(bF+eA))) = pQ - pR
	pS = base.B2i32(uint32(pO) < uint32(pP)) | base.B2i32(uint32(pQ) < uint32(pR))
	eB = 8
	pT = bF + eB
	pU = bH + eB
	pV = bG + eB
	pW = pK - 2
	if pW != 0 {
		bF = pT
		bG = pV
		bH = pU
		pK = pW
		ez = pS
		goto cR
	}
	if h&1 == 0 {
		goto cP
	}
	pX = pT
	pY = pV
	pZ = pU
	p0 = pS
	goto cO
aD:
	bI = d
	bJ = d
	bK = k
	p2 = h & -2
	p3 = p1
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	uF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eC = p4 + uF
	p5 = p3 + eC
	*(*int32)(unsafe.Add(a, uint32(bI))) = p5
	eD = 4
	p6 = *(*int32)(unsafe.Add(a, uint32(bK+eD)))
	uG = *(*int32)(unsafe.Add(a, uint32(bJ+eD)))
	eE = p6 + uG
	p7 = eE + (base.B2i32(uint32(eC) < uint32(p4)) | base.B2i32(uint32(p5) < uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bI+eD))) = p7
	p8 = base.B2i32(uint32(eE) < uint32(p6)) | base.B2i32(uint32(p7) < uint32(eE))
	eF = 8
	p9 = bI + eF
	qa = bK + eF
	qb = bJ + eF
	qc = p2 - 2
	if qc != 0 {
		bI = p9
		bJ = qb
		bK = qa
		p2 = qc
		p3 = p8
		goto cS
	}
	if h&1 == 0 {
		goto aF
	}
	qd = p9
	qe = qb
	qf = qa
	qg = p8
	goto aE
aG:
	m.StepsLeft = b - 1
	uJ = Fn16566(m, i, l2, r, p, e)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto aH
aI:
	bM = g
	bN = w
	bO = p
	qi = e & -2
	qj = qh
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bO)))
	uN = *(*int32)(unsafe.Add(a, uint32(bN)))
	eG = qk + uN
	ql = qj + eG
	*(*int32)(unsafe.Add(a, uint32(bM))) = ql
	eH = 4
	qm = *(*int32)(unsafe.Add(a, uint32(bO+eH)))
	uO = *(*int32)(unsafe.Add(a, uint32(bN+eH)))
	eI = qm + uO
	qn = eI + (base.B2i32(uint32(eG) < uint32(qk)) | base.B2i32(uint32(ql) < uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bM+eH))) = qn
	eJ = base.B2i32(uint32(eI) < uint32(qm)) | base.B2i32(uint32(qn) < uint32(eI))
	eK = 8
	qo = bM + eK
	qp = bO + eK
	qq = bN + eK
	qr = qi - 2
	if qr != 0 {
		bM = qo
		bN = qq
		bO = qp
		qi = qr
		qj = eJ
		goto cT
	}
	if e&1 == 0 {
		qy = eJ
		goto aK
	}
	qs = qo
	qt = qq
	qu = qp
	qv = eJ
	goto aJ
aL:
	m.StepsLeft = b - 1
	uQ = Fn16566(m, k, f, r, g, s)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	goto aM
aN:
	qz = 2
	eM = l<<3 + l2 + 8
	eN = d + l<<(uint(qz)%32)
	qA = l + qz
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = qA - 1
	if qB <= 0 {
		goto cV
	}
	qC = *(*int32)(unsafe.Add(a, uint32(eM)))
	qD = *(*int32)(unsafe.Add(a, uint32(eN)))
	qE = 4
	if qC == qD {
		eM = eM - qE
		eN = eN - qE
		qA = qB
		goto cU
	}
	if uint32(qD) <= uint32(qC) {
		goto cW
	}
cV:
	qF = 0
	if h != 1 {
		goto cX
	}
	qT = f
	qU = d
	qV = i
	qW = qF
cY:
	uU = *(*int32)(unsafe.Add(a, uint32(qU)))
	uV = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = uU - uV - qW
cZ:
	goto d
cW:
	qX = 0
	if h != 1 {
		goto c0
	}
	rb = f
	rc = i
	rd = d
	re = qX
c1:
	uW = *(*int32)(unsafe.Add(a, uint32(rc)))
	uX = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = uW - uX - re
c2:
	goto d
cX:
	bP = f
	bQ = d
	bR = i
	qG = h & -2
	eO = qF
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	qI = *(*int32)(unsafe.Add(a, uint32(bR)))
	qJ = qH - qI
	*(*int32)(unsafe.Add(a, uint32(bP))) = qJ - eO
	eP = 4
	qK = *(*int32)(unsafe.Add(a, uint32(bQ+eP)))
	qL = *(*int32)(unsafe.Add(a, uint32(bR+eP)))
	qM = qK - qL
	qN = base.B2i32(uint32(qH) < uint32(qI)) | base.B2i32(uint32(qJ) < uint32(eO))
	*(*int32)(unsafe.Add(a, uint32(bP+eP))) = qM - qN
	qO = base.B2i32(uint32(qK) < uint32(qL)) | base.B2i32(uint32(qM) < uint32(qN))
	eQ = 8
	qP = bP + eQ
	qQ = bR + eQ
	qR = bQ + eQ
	qS = qG - 2
	if qS != 0 {
		bP = qP
		bQ = qR
		bR = qQ
		qG = qS
		eO = qO
		goto c3
	}
	if h&1 == 0 {
		goto cZ
	}
	qT = qP
	qU = qR
	qV = qQ
	qW = qO
	goto cY
c0:
	bS = f
	bT = i
	bU = d
	qY = h & -2
	eR = qX
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	q0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	q1 = qZ - q0
	*(*int32)(unsafe.Add(a, uint32(bS))) = q1 - eR
	eS = 4
	q2 = *(*int32)(unsafe.Add(a, uint32(bT+eS)))
	q3 = *(*int32)(unsafe.Add(a, uint32(bU+eS)))
	q4 = q2 - q3
	q5 = base.B2i32(uint32(qZ) < uint32(q0)) | base.B2i32(uint32(q1) < uint32(eR))
	*(*int32)(unsafe.Add(a, uint32(bS+eS))) = q4 - q5
	q6 = base.B2i32(uint32(q2) < uint32(q3)) | base.B2i32(uint32(q4) < uint32(q5))
	eT = 8
	q7 = bS + eT
	q8 = bU + eT
	q9 = bT + eT
	ra = qY - 2
	if ra != 0 {
		bS = q7
		bT = q9
		bU = q8
		qY = ra
		eR = q6
		goto c4
	}
	if h&1 == 0 {
		goto c2
	}
	rb = q7
	rc = q9
	rd = q8
	re = q6
	goto c1
aO:
	bV = f
	bW = d
	bX = i
	rg = h & -2
	rh = rf
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bX)))
	uY = *(*int32)(unsafe.Add(a, uint32(bW)))
	eU = ri + uY
	rj = rh + eU
	*(*int32)(unsafe.Add(a, uint32(bV))) = rj
	eV = 4
	rk = *(*int32)(unsafe.Add(a, uint32(bX+eV)))
	uZ = *(*int32)(unsafe.Add(a, uint32(bW+eV)))
	eW = rk + uZ
	rl = eW + (base.B2i32(uint32(eU) < uint32(ri)) | base.B2i32(uint32(rj) < uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bV+eV))) = rl
	rm = base.B2i32(uint32(eW) < uint32(rk)) | base.B2i32(uint32(rl) < uint32(eW))
	eX = 8
	rn = bV + eX
	ro = bX + eX
	rp = bW + eX
	rq = rg - 2
	if rq != 0 {
		bV = rn
		bW = rp
		bX = ro
		rg = rq
		rh = rm
		goto c5
	}
	if h&1 == 0 {
		goto d
	}
	rr = rn
	rs = rp
	rt = ro
	ru = rm
	goto aP
aQ:
	rv = 0
	if h != 1 {
		goto c6
	}
	rH = d
	rI = k
	rJ = d
	rK = rv
c7:
	u4 = *(*int32)(unsafe.Add(a, uint32(rJ)))
	u5 = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = u4 + u5 + rK
c8:
	goto l
c6:
	bY = d
	bZ = k
	b0 = d
	rw = h & -2
	rx = rv
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b0)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eY = ry + u2
	rz = rx + eY
	*(*int32)(unsafe.Add(a, uint32(bY))) = rz
	eZ = 4
	rA = *(*int32)(unsafe.Add(a, uint32(b0+eZ)))
	u3 = *(*int32)(unsafe.Add(a, uint32(bZ+eZ)))
	e0 = rA + u3
	rB = e0 + (base.B2i32(uint32(eY) < uint32(ry)) | base.B2i32(uint32(rz) < uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bY+eZ))) = rB
	rC = base.B2i32(uint32(e0) < uint32(rA)) | base.B2i32(uint32(rB) < uint32(e0))
	e1 = 8
	rD = bY + e1
	rE = b0 + e1
	rF = bZ + e1
	rG = rw - 2
	if rG != 0 {
		bY = rD
		bZ = rF
		b0 = rE
		rw = rG
		rx = rC
		goto c9
	}
	if h&1 == 0 {
		goto c8
	}
	rH = rD
	rI = rF
	rJ = rE
	rK = rC
	goto c7
aR:
	b1 = d
	b2 = k
	b3 = d
	rM = h & -2
	e2 = rL
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b2)))
	rO = *(*int32)(unsafe.Add(a, uint32(b3)))
	rP = rN - rO
	*(*int32)(unsafe.Add(a, uint32(b1))) = rP - e2
	e3 = 4
	rQ = *(*int32)(unsafe.Add(a, uint32(b2+e3)))
	rR = *(*int32)(unsafe.Add(a, uint32(b3+e3)))
	rS = rQ - rR
	rT = base.B2i32(uint32(rN) < uint32(rO)) | base.B2i32(uint32(rP) < uint32(e2))
	*(*int32)(unsafe.Add(a, uint32(b1+e3))) = rS - rT
	rU = base.B2i32(uint32(rQ) < uint32(rR)) | base.B2i32(uint32(rS) < uint32(rT))
	e4 = 8
	rV = b1 + e4
	rW = b3 + e4
	rX = b2 + e4
	rY = rM - 2
	if rY != 0 {
		b1 = rV
		b2 = rX
		b3 = rW
		rM = rY
		e2 = rU
		goto da
	}
	if h&1 == 0 {
		goto l
	}
	rZ = rV
	r0 = rX
	r1 = rW
	r2 = rU
	goto aS
aT:
	r3 = 0
	if h != 1 {
		goto db
	}
	sf = j
	sg = k
	sh = j
	si = r3
dc:
	va = *(*int32)(unsafe.Add(a, uint32(sh)))
	vb = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = va + vb + si
dd:
	goto e
db:
	b4 = j
	b5 = k
	b6 = j
	r4 = h & -2
	r5 = r3
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	u8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	e5 = r6 + u8
	r7 = r5 + e5
	*(*int32)(unsafe.Add(a, uint32(b4))) = r7
	e6 = 4
	r8 = *(*int32)(unsafe.Add(a, uint32(b6+e6)))
	u9 = *(*int32)(unsafe.Add(a, uint32(b5+e6)))
	e7 = r8 + u9
	r9 = e7 + (base.B2i32(uint32(e5) < uint32(r6)) | base.B2i32(uint32(r7) < uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(b4+e6))) = r9
	sa = base.B2i32(uint32(e7) < uint32(r8)) | base.B2i32(uint32(r9) < uint32(e7))
	e8 = 8
	sb = b4 + e8
	sc = b6 + e8
	sd = b5 + e8
	se = r4 - 2
	if se != 0 {
		b4 = sb
		b5 = sd
		b6 = sc
		r4 = se
		r5 = sa
		goto de
	}
	if h&1 == 0 {
		goto dd
	}
	sf = sb
	sg = sd
	sh = sc
	si = sa
	goto dc
aU:
	b7 = j
	b8 = k
	b9 = j
	sk = h & -2
	e9 = sj
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b8)))
	sm = *(*int32)(unsafe.Add(a, uint32(b9)))
	sn = sl - sm
	*(*int32)(unsafe.Add(a, uint32(b7))) = sn - e9
	fa = 4
	so = *(*int32)(unsafe.Add(a, uint32(b8+fa)))
	sp = *(*int32)(unsafe.Add(a, uint32(b9+fa)))
	sq = so - sp
	sr = base.B2i32(uint32(sl) < uint32(sm)) | base.B2i32(uint32(sn) < uint32(e9))
	*(*int32)(unsafe.Add(a, uint32(b7+fa))) = sq - sr
	ss = base.B2i32(uint32(so) < uint32(sp)) | base.B2i32(uint32(sq) < uint32(sr))
	fb = 8
	st = b7 + fb
	su = b9 + fb
	sv = b8 + fb
	sw = sk - 2
	if sw != 0 {
		b7 = st
		b8 = sv
		b9 = su
		sk = sw
		e9 = ss
		goto df
	}
	if h&1 == 0 {
		goto e
	}
	sx = st
	sy = sv
	sz = su
	sA = ss
	goto aV
}
func Fn19181(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, ek, c, a2, el, t, b8, r, em, s, X, b9, ca, cb, cc, a3 int32
	var a4, a5, Y, a6, Z, aa, ab, p, a7, q, ac, cd, a8, a9, ad, ce int32
	var an, d, H, cf, cg, ch, en, eo, ao, ci, cj, ck, cl, ba, w, ap int32
	var cm, ep, aq, eq, bb, ar, cn, bc, as, er, bd, at, es, be, au, et int32
	var bf, av, co, bg, aw, eu, cp, ax, ev, ae, cq, bh, ay, cr, bi, az int32
	var cs, ew, bj, ct, cu, ex, aA, g, l, n, o, f, L, ey, cv, cw int32
	var cx, cy, aB, ez, eA, cz, cA, cB, eB, cC, O, eC, cD, cE, cF, cG int32
	var P, eD, aC, eE, bk, bl, cH, cI, aD, cJ, cK, cL, eF, cM, aE, cN int32
	var cO, cP, af, eG, cQ, cR, cS, cT, bm, eH, Q, eI, cU, eJ, eK, ag int32
	var eL, aF, eM, eN, cV, cW, cX, eO, cY, ah, eP, cZ, c0, c1, c2, R int32
	var eQ, aG, eR, bn, bo, c3, c4, aH, c5, c6, bp, aI, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, eS, dj, e, h, i, j, k, eT int32
	var dk, eU, eV, eW, eX, eY, bq, br, eZ, e0, e1, e2, E, bs, dl, bt int32
	var dm, aJ, e3, e4, aK, S, dn, bu, I, aL, bv, bw, bx, e5, by, bz int32
	var aM, bA, bB, bC, bD, bE, e6, bF, bG, bH, aN, bI, aO, aP, aQ, aR int32
	var T, ai, x, do, dp, bJ, dq, bK, e7, bL, dr, ds, dt, du, dv, dw int32
	var y, dx, z, e8, dy, e9, dz, fa, dA, fb, dB, fc, dC, fd, dD, fe int32
	var dE, ff, aS, dF, fg, N, J, F, G, dG, dH, dI, dJ, fh, dK, bM int32
	var dL, dM, fi, dN, bN, fj, U, dO, dP, fk, dQ, fl, aj, dR, dS, fm int32
	var A, dT, dU, fn, dV, bO, fo, dW, bP, fp, fq, aT, fr, dX, dY, fs int32
	var V, dZ, bQ, d0, K, aU, bR, bS, bT, ft, bU, bV, aV, bW, bX, bY int32
	var bZ, b0, fu, b1, b2, b3, aW, b4, aX, aY, aZ, a0, W, ak, B, d1 int32
	var d2, b5, d3, b6, fv, b7, d4, d5, d6, d7, d8, d9, C, ea, D, fw int32
	var eb, fx, ec, fy, ed, fz, ee, fA, ef, fB, eg, fC, eh, fD, a1, ei int32
	var ej, fE, u, v, al int32
	_, _, _ = ex, eC, eG
	am = 0
	ek = m.G0
	c = ek - 32
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = em
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	X = s + 54
	b9 = c + 17
	ca = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if uint32(b8) < uint32(t) {
		goto D
	}
	cb = am
E:
	cc = 0
	a4 = am
	Y = base.B2i32(base.B2i32(cb == cc) == cc)
	Z = am
	ab = ca
	a7 = b8
	ac = el
	a8 = am
	a3 = a4
	a5 = Y
	a6 = Z
	aa = ab
	p = a7
	q = ac
	cd = a8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		goto F
	}
	if uint32(a2) <= uint32(q) {
		goto G
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if ce&64512 == 56320 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = p
	v = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = c + 32
	m.StepsLeft = b
	return
D:
	cb = ca
	goto E
d:
	a4 = dU
	Y = 0
	Z = ae
	ab = d
	a7 = al
	ac = H
	a8 = F
	a3 = a4
	a5 = Y
	a6 = Z
	aa = ab
	p = a7
	q = ac
	cd = a8
	goto j
c:
	dG = N >> 31
	dH = 0
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+58)))
	if base.B2i32(dI != 1)|G == dH {
		goto I
	}
	dK = c + 16
	bM = dH
	dL = dI
J:
	dM = G + X
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if fi == J&255 {
		goto K
	}
	dN = base.I32_extend8_s(J)
	bN = int32(*(*int8)(unsafe.Add(a, uint32(dN)+uint32(_consts[41]))))
	if bN != 0 {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(J)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+58)))
	U = bM + bN
	dO = fj
	dP = 0
N:
	if dO&255 == G {
		aj = U
		goto k
	}
	if G == 1 {
		goto O
	}
	fl = 19995
	*(*uint16)(unsafe.Add(a, uint32(c+16+U))) = uint16(fl)
	aj = U + 2
k:
	dR = c + 16 + aj
	if N^dG-dG == 1 {
		goto P
	}
	dS = 8
	fm = F<<(uint(dS)%32) | int32(uint32(F&65280)>>(uint(dS)%32))
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(fm)
	A = aj + 2
Q:
	switch d - 10 {
	case 0, 3:
		goto R
	default:
		dU = dP
	}
S:
	switch A - 1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
V:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	V = c + 16
	dZ = c + 28
	bQ = c + 24
	if uint32(d) < 65536 {
		goto W
	}
	d0 = -2
X:
	K = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if bQ == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aU == 0 {
		goto l
	}
	if A <= 0 {
		goto Y
	}
	if uint32(K) < uint32(t) {
		goto Z
	}
	aX = V
	aY = K
	aZ = A
	a0 = aU
g:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a0
	W = aX
	ak = aY
	B = aZ
e:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ak
	if 0 < B {
		goto aa
	}
ab:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fE <= 0 {
		al = ej
		goto d
	}
	u = ej
	v = H
	goto b
m:
	N = 1
	J = L
	F = d
	G = 0
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	u = p
	v = q
	goto b
n:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eT {
		u = p
		v = q
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+58)))
	if dk == 0 {
		goto ad
	}
ae:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if base.B2i32(eV == 0)|base.B2i32(uint32(q) < uint32(a2)) != 0 {
		u = p
		v = q
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if eW != 0 {
		u = p
		v = q
		goto b
	}
	if dk == 0 {
		goto af
	}
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+58)) = uint8(eX)
	eY = 15
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eY)
	bq = b9
	br = 1
ag:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eZ != 0 {
		goto ah
	}
	E = br
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dl = q - bs
	bt = dl >> 1
	if bt <= 0 {
		goto aj
	}
	dm = 1
	aJ = bt - dm
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(bs+aJ<<(uint(dm)%32)))))
	if e3&64512 != 56320 {
		aK = aJ
		goto h
	}
	if aJ != 0 {
		goto ak
	}
al:
	aK = bt - 2
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	S = c + 16
	dn = c + 28
	bu = c + 24
	I = *(*int32)(unsafe.Add(a, uint32(dn)))
	if bu == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bu)))
	if aL == 0 {
		goto o
	}
	if E <= 0 {
		goto am
	}
	if uint32(I) < uint32(t) {
		goto an
	}
	aO = S
	aP = I
	aQ = E
	aR = aL
i:
	*(*int32)(unsafe.Add(a, uint32(bu))) = aR
	T = aO
	ai = aP
	x = aQ
f:
	*(*int32)(unsafe.Add(a, uint32(dn))) = ai
	if 0 < x {
		goto ao
	}
ap:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = fg
	v = q
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aa
	goto n
p:
	cf = 0
	if base.B2i32(int32(1)<<(uint(d)%32)&134266880 == cf)|base.B2i32(31 < d) == cf {
		goto aq
	}
	if an == 0 {
		goto ar
	}
	if an <= 0 {
		goto as
	}
	ae = an
q:
	cq = 128
	bh = d >> 10
	ay = d & 15
	cr = int32(65536) << (uint(ay) % 32)
	bi = int32(uint32(d)>>4) & 63
	az = d - 65377
	cs = 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+35)))
	bj = 0
	ct = base.B2i32(uint32(d-57344) < 6400)
	cu = base.B2i32(131071 < uint32(d-983040))
	ex = base.B2i32(62 < uint32(az))
	aA = cs
	g = bj
	l = bj
	n = cd
	o = bj
	f = ew
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(aA+c+5))))
	switch L & 255 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	default:
	case 8:
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s+L<<2)))
	if 65536 <= d {
		goto aA
	}
aB:
	eN = *(*int32)(unsafe.Add(a, uint32(aF)+188))
	cV = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	cW = 2
	cX = 1
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(cV+bh<<(uint(cX)%32)))))
	cY = *(*int32)(unsafe.Add(a, uint32(cV+bi<<(uint(cW)%32)+eO<<(uint(cW)%32))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(eN+cY<<5&2097120+ay<<(uint(cX)%32)))))
	eP = base.B2i32(uint32(ah) < 256)
	if cr&cY != 0 {
		goto aC
	}
	cZ = 0
	if base.B2i32(ah == cZ)|cu&base.B2i32(f|ct == cZ) != 0 {
		goto r
	}
	if uint32(ah) < 256 {
		goto aD
	}
	c0 = -2
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	c5 = c0
aF:
	c6 = -2
	if base.B2i32(c5 != c6)|g != 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	bp = c6
s:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if L != 7 {
		goto aG
	}
	if base.B2i32(23901 < uint32((aI+24159)&65534))|base.B2i32(93 < uint32((aI+95)&254)) != 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	c7 = aI - 32896
	if c7 == 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	c8 = 7
	c9 = 0
	da = c7
aH:
	e = bp
	h = c8
	i = da
	j = 0
	k = c9
a:
	if aA < ae {
		goto aI
	}
aJ:
	if e != 0 {
		N = e
		J = h
		F = i
		G = j
		goto c
	}
as:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	u = p
	v = H
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = 0
	an = a6
	d = aa<<10 + ce - 56613888
	H = q + 2
	goto p
aK:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = p
	v = a9
	goto b
F:
	if uint32(a2) <= uint32(q) {
		goto n
	}
	if uint32(t) <= uint32(p) {
		goto ac
	}
	a9 = q + 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if ad&63488 != 55296 {
		goto aL
	}
	if ad&1024 != 0 {
		goto aK
	}
	Y = 1
	Z = a3
	ab = ad
	ac = a9
	a5 = Y
	a6 = Z
	aa = ab
	q = ac
	goto j
aL:
	an = a3
	d = ad
	H = a9
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = p
	v = H
	goto b
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(s)+64))
	ch = 1
	en = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<(uint(ch)%32))+uint32(_consts[42]))))
	if uint32(cg-3) <= uint32(ch) {
		goto aM
	}
	ao = 0
aN:
	ci = c + 6
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+54)))
	*(*uint8)(unsafe.Add(a, uint32(ci+ao))) = uint8(cj)
	ck = ao + 1
	cl = en & base.I32_rotl(int32(-2), cj) & -257
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s)+56)))
	if ba != 0 {
		goto aO
	}
	w = cl
	ap = ck
aP:
	cm = w & 65535
	if w&1 != 0 {
		goto aQ
	}
	aq = ap
aR:
	if cm&8 != 0 {
		goto aS
	}
	bb = cm
	ar = aq
aT:
	if bb&2 != 0 {
		goto aU
	}
	bc = bb
	as = ar
aV:
	if bc&16 != 0 {
		goto aW
	}
	bd = bc
	at = as
aX:
	if bd&4 != 0 {
		goto aY
	}
	be = bd
	au = at
aZ:
	if be&32 != 0 {
		goto a0
	}
	bf = be
	av = au
a1:
	if bf&64 != 0 {
		goto a2
	}
	bg = bf
	aw = av
a3:
	if bg&128 != 0 {
		goto a4
	}
	cp = bg
	ax = aw
a5:
	if cp&256 == 0 {
		ae = ax
		goto q
	}
	ev = 8
	*(*uint8)(unsafe.Add(a, uint32(c+6+ax))) = uint8(ev)
	ae = ax + 1
	goto q
aM:
	eo = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(eo)
	ao = 1
	goto aN
aO:
	*(*uint8)(unsafe.Add(a, uint32(ck+ci))) = uint8(ba)
	w = cl & base.I32_rotl(int32(-2), ba)
	ap = ao | 2
	goto aP
aQ:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c+6+ap))) = uint8(ep)
	aq = ap + 1
	goto aR
aS:
	eq = 3
	*(*uint8)(unsafe.Add(a, uint32(c+6+aq))) = uint8(eq)
	bb = w & 65535
	ar = aq + 1
	goto aT
aU:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(c+6+ar))) = uint8(cn)
	bc = w & 65535
	as = ar + cn
	goto aV
aW:
	er = 4
	*(*uint8)(unsafe.Add(a, uint32(c+6+as))) = uint8(er)
	bd = w & 65535
	at = as + 1
	goto aX
aY:
	es = 2
	*(*uint8)(unsafe.Add(a, uint32(c+6+at))) = uint8(es)
	be = w & 65535
	au = at + 1
	goto aZ
a0:
	et = 5
	*(*uint8)(unsafe.Add(a, uint32(c+6+au))) = uint8(et)
	bf = w & 65535
	av = au + 1
	goto a1
a2:
	co = 6
	*(*uint8)(unsafe.Add(a, uint32(c+co+av))) = uint8(co)
	bg = w & 65535
	aw = av + 1
	goto a3
a4:
	eu = 7
	*(*uint8)(unsafe.Add(a, uint32(c+6+aw))) = uint8(eu)
	cp = w & 65535
	ax = aw + 1
	goto a5
t:
	di = 0
	if base.B2i32(dh == di)|base.B2i32(f == di) != 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	if 62 < uint32(az) {
		goto a6
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(cs)%32))+uint32(_consts[43]))))
	dj = 0
	e = -2
	h = 4
	i = eS
	j = dj
	k = dj
	goto a
u:
	de = 0
	if eL|base.B2i32(g == de) == de {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	df = ag & 255
	if uint32(df) < 160 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	dg = 2
	e = dd
	h = dg
	i = df - 128
	j = dg
	k = 0
	goto a
v:
	dd = -1
	goto u
w:
	N = 1
	J = db
	F = dc
	G = 0
	goto c
a7:
	if base.B2i32(d == 8254) == 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	db = 3
	dc = 126
	goto w
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 65536 <= d {
		goto a8
	}
a9:
	Q = 1
	eI = *(*int32)(unsafe.Add(a, uint32(bm)+188))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(cU+bh<<(uint(Q)%32)))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(cU+bi<<(uint(Q)%32)+eJ<<(uint(Q)%32)))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(eI+ay<<(uint(Q)%32)+eK<<(uint(Q)%32)))))
	eL = base.B2i32(3839 < uint32(ag))
	if 3839 < uint32(ag) {
		dd = Q
		goto u
	}
	if f != 0 {
		goto ba
	}
	if 3072 <= uint32(ag) {
		goto v
	}
	e = g
	h = l
	i = n
	j = o
	k = 0
	goto a
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if 65536 <= d {
		goto bb
	}
bc:
	eA = *(*int32)(unsafe.Add(a, uint32(aB)+188))
	cz = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	cA = 2
	cB = 1
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(cz+bh<<(uint(cB)%32)))))
	cC = *(*int32)(unsafe.Add(a, uint32(cz+bi<<(uint(cA)%32)+eB<<(uint(cA)%32))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(eA+cC<<5&2097120+ay<<(uint(cB)%32)))))
	eC = base.B2i32(uint32(O) < 256)
	if cC&cr != 0 {
		goto bd
	}
	cD = 0
	if base.B2i32(O == cD)|cu&base.B2i32(f|ct == cD) != 0 {
		goto x
	}
	if uint32(O) < 256 {
		goto be
	}
	cE = -2
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	cJ = cE
bg:
	cK = -2
	if base.B2i32(cJ != cK)|g != 0 {
		dh = base.B2i32(g == 0)
		goto t
	}
	cL = cK
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cM = cL
	aE = eF
bi:
	if 61436 < uint32(aE) {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	cN = aE & 65280
	if uint32(cN) < 40705 {
		goto bj
	}
	cO = -45056
bk:
	cP = (cO + cN) << 1
	af = aE & 255
	eG = base.B2i32(uint32(af) < 159)
	if uint32(af) < 159 {
		goto bl
	}
	cQ = cP
bm:
	if uint32(af) < 127 {
		goto bn
	}
	cR = -32
bo:
	if uint32(af) < 159 {
		goto bp
	}
	cS = -126
bq:
	cT = 0
	e = cM
	h = 4
	i = cQ | (af + cS)
	j = cT
	k = cT
	goto a
ax:
	if base.B2i32(127 < uint32(d)) == 0 {
		goto br
	}
	if base.B2i32(d == 165) == 0 {
		goto a7
	}
	db = L
	dc = 92
	goto w
az:
	if 62 < uint32(az) {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(s)+64))
	switch ey - 3 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
av:
	if base.B2i32(uint32(d-160) < 96) == 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	N = 1
	J = L
	F = d - cq
	G = 2
	goto c
au:
	if base.B2i32(d < cq) == 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	goto m
bt:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cx&252 == 4 {
		goto bu
	}
	cy = cx
bv:
	N = 1
	J = cy
	F = d - 65216
	G = 0
	goto c
bs:
	cv = 8
	*(*uint8)(unsafe.Add(a, uint32(s)+55)) = uint8(cv)
	cw = 1
	N = cw
	J = cv
	F = d - 65344
	G = cw
	goto c
bu:
	cy = 3
	goto bv
br:
	if d == 92 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	if base.B2i32(d == 126) == 0 {
		goto m
	}
	e = g
	h = l
	i = n
	j = o
	k = f
	goto a
bw:
	cG = 2
	P = 0
	eD = m.G0
	aC = eD - 16
	m.G0 = aC
	m.StepsLeft = b - 1
	eE = Fn19101(m, cF, d, P, P, P, P, aC+12, base.I32_extend8_s(f), 1)
	a = m.M
	b = m.StepsLeft
	if eE < cG {
		aD = P
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bl = int32(uint32(bk)>>24) & 31
	if 3 < uint32(bl) {
		aD = P
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bk & 16777215
	cH = 0
	if bk < cH {
		goto bx
	}
	cI = cH - bl
by:
	aD = cI
y:
	m.G0 = aC + 16
	if aD == 2 {
		cL = cG
		goto bh
	}
	cJ = aD
	goto bg
z:
	dh = base.B2i32(g == 0)
	goto t
x:
	cF = *(*int32)(unsafe.Add(a, uint32(aB)+224))
	if cF != 0 {
		goto bw
	}
	goto z
bb:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+201)))
	if ez&1 == 0 {
		goto x
	}
	goto bc
bd:
	if uint32(O) < 256 {
		goto z
	}
	cM = 2
	aE = O
	goto bi
be:
	cE = -1
	goto bf
bx:
	cI = bl
	goto by
bj:
	cO = -28672
	goto bk
bl:
	cQ = cP - 256
	goto bm
bn:
	cR = -31
	goto bo
bp:
	cS = cR
	goto bq
a8:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+201)))
	if eH&1 == 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	goto a9
ba:
	if uint32(ag) <= 2047 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	goto v
r:
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)+224))
	if c1 == 0 {
		e = g
		h = l
		i = n
		j = o
		k = f
		goto a
	}
	c2 = 2
	R = 0
	eQ = m.G0
	aG = eQ - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	eR = Fn19101(m, c1, d, R, R, R, R, aG+12, base.I32_extend8_s(f), 1)
	a = m.M
	b = m.StepsLeft
	if eR < c2 {
		aH = R
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bo = int32(uint32(bn)>>24) & 31
	if 3 < uint32(bo) {
		aH = R
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bn & 16777215
	c3 = 0
	if bn < c3 {
		goto bz
	}
	c4 = c3 - bo
bA:
	aH = c4
A:
	m.G0 = aG + 16
	if aH == 2 {
		bp = c2
		goto s
	}
	c5 = aH
	goto aF
aA:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+201)))
	if eM&1 == 0 {
		goto r
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	if eP == 0 {
		bp = 2
		goto s
	}
	e = g
	h = l
	i = n
	j = o
	k = f
	goto a
aD:
	c0 = -1
	goto aE
bz:
	c4 = bo
	goto bA
aG:
	c8 = L
	c9 = 0
	da = aI
	goto aH
a6:
	e = 0
	h = l
	i = n
	j = o
	k = f
	goto a
aI:
	if e <= 0 {
		aA = aA + 1
		g = e
		l = h
		n = i
		o = j
		f = k
		goto at
	}
	goto aJ
ad:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eU == 0 {
		u = p
		v = q
		goto b
	}
	goto ae
af:
	bq = c + 16
	br = 0
	goto ag
ah:
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2)) = uint8(e1)
	e2 = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(e2)
	E = br + 3
	goto ai
aj:
	aK = -1
	goto h
ak:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bs+dl-4))))
	if e4&64512 != 55296 {
		aK = aJ
		goto h
	}
	goto al
an:
	bB = S
	bC = E
	bD = I
	bE = aL
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(bE))) = aK
	bF = 1
	bG = bC - bF
	bH = bE + 4
	aN = bD + bF
	bI = bB + bF
	if uint32(bC) < 2 {
		aO = bI
		aP = aN
		aQ = bG
		aR = bH
		goto i
	}
	if uint32(aN) < uint32(t) {
		bB = bI
		bC = bG
		bD = aN
		bE = bH
		goto bB
	}
	aO = bI
	aP = aN
	aQ = bG
	aR = bH
	goto i
o:
	if E <= 0 {
		goto bC
	}
	if uint32(t) <= uint32(I) {
		goto bD
	}
	bv = S
	bw = E
	bx = I
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(e5)
	by = 1
	bz = bw - by
	aM = bx + by
	bA = bv + by
	if uint32(bw) < 2 {
		T = bA
		ai = aM
		x = bz
		goto f
	}
	if uint32(aM) < uint32(t) {
		bv = bA
		bw = bz
		bx = aM
		goto bE
	}
	T = bA
	ai = aM
	x = bz
	goto f
am:
	aO = S
	aP = I
	aQ = E
	aR = aL
	goto i
bC:
	T = S
	ai = I
	x = E
	goto f
bD:
	T = S
	ai = I
	x = E
	goto f
ao:
	if r == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+63)) = uint8(x)
	do = r + 76
	dp = x & 7
	if dp == 0 {
		goto bF
	}
	bJ = T
	dq = dp
	bK = do
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(e7)
	bL = 1
	dr = bK + bL
	ds = bJ + bL
	dt = dq - bL
	if dt != 0 {
		bJ = ds
		dq = dt
		bK = dr
		goto bG
	}
	du = ds
	dv = dr
	dw = x & -8
bH:
	if uint32(x) < 8 {
		goto B
	}
	y = du
	dx = dw + 8
	z = dv
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e8)
	dy = 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(y+dy))))
	*(*uint8)(unsafe.Add(a, uint32(z+dy))) = uint8(e9)
	dz = 2
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(y+dz))))
	*(*uint8)(unsafe.Add(a, uint32(z+dz))) = uint8(fa)
	dA = 3
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(y+dA))))
	*(*uint8)(unsafe.Add(a, uint32(z+dA))) = uint8(fb)
	dB = 4
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(y+dB))))
	*(*uint8)(unsafe.Add(a, uint32(z+dB))) = uint8(fc)
	dC = 5
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(y+dC))))
	*(*uint8)(unsafe.Add(a, uint32(z+dC))) = uint8(fd)
	dD = 6
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(y+dD))))
	*(*uint8)(unsafe.Add(a, uint32(z+dD))) = uint8(fe)
	dE = 7
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y+dE))))
	*(*uint8)(unsafe.Add(a, uint32(z+dE))) = uint8(ff)
	aS = 8
	dF = dx - aS
	if aS < dF {
		y = y + aS
		dx = dF
		z = z + aS
		goto bI
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto ap
bF:
	du = T
	dv = do
	dw = x
	goto bH
I:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+58)) = uint8(dJ)
	fh = 15
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fh)
	dK = b9
	bM = 1
	dL = dJ
	goto J
K:
	U = bM
	dO = dL
	dP = ae
	goto N
L:
	base.MemoryCopy(m, dK, dN*6+55408656, bN)
	goto M
O:
	fk = 14
	*(*uint8)(unsafe.Add(a, uint32(c+16+U))) = uint8(fk)
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+58)) = uint8(dQ)
	aj = U + dQ
	goto k
P:
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(F)
	A = aj + 1
	goto Q
R:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+56)) = uint8(dT)
	dU = dT
	goto S
U:
	bP = p + 2
	if uint32(t) < uint32(bP) {
		goto V
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(fp)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(fq)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aT == 0 {
		goto bJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) < 65536 {
		goto bK
	}
	dX = -2
bL:
	dY = (H-fr)>>1 + dX
	*(*int32)(unsafe.Add(a, uint32(aT))) = dY
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT + 8
	al = bP
	goto d
T:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(fn)
	dV = p + 1
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bO == 0 {
		al = dV
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = (H-fo)>>(uint(dW)%32) - dW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bO + 4
	al = dV
	goto d
bJ:
	al = bP
	goto d
bK:
	dX = -1
	goto bL
W:
	d0 = -1
	goto X
Z:
	bX = V
	bY = A
	bZ = K
	b0 = aU
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(b0))) = (H-fs)>>1 + d0
	b1 = 1
	b2 = bY - b1
	b3 = b0 + 4
	aW = bZ + b1
	b4 = bX + b1
	if uint32(bY) < 2 {
		aX = b4
		aY = aW
		aZ = b2
		a0 = b3
		goto g
	}
	if uint32(aW) < uint32(t) {
		bX = b4
		bY = b2
		bZ = aW
		b0 = b3
		goto bM
	}
	aX = b4
	aY = aW
	aZ = b2
	a0 = b3
	goto g
l:
	if A <= 0 {
		goto bN
	}
	if uint32(t) <= uint32(K) {
		goto bO
	}
	bR = V
	bS = A
	bT = K
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(ft)
	bU = 1
	bV = bS - bU
	aV = bT + bU
	bW = bR + bU
	if uint32(bS) < 2 {
		W = bW
		ak = aV
		B = bV
		goto e
	}
	if uint32(aV) < uint32(t) {
		bR = bW
		bS = bV
		bT = aV
		goto bP
	}
	W = bW
	ak = aV
	B = bV
	goto e
Y:
	aX = V
	aY = K
	aZ = A
	a0 = aU
	goto g
bN:
	W = V
	ak = K
	B = A
	goto e
bO:
	W = V
	ak = K
	B = A
	goto e
aa:
	if r == 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+63)) = uint8(B)
	d1 = r + 76
	d2 = B & 7
	if d2 == 0 {
		goto bQ
	}
	b5 = W
	d3 = d2
	b6 = d1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(fv)
	b7 = 1
	d4 = b6 + b7
	d5 = b5 + b7
	d6 = d3 - b7
	if d6 != 0 {
		b5 = d5
		d3 = d6
		b6 = d4
		goto bR
	}
	d7 = d5
	d8 = d4
	d9 = B & -8
bS:
	if uint32(B) < 8 {
		goto C
	}
	C = d7
	ea = d9 + 8
	D = d8
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(fw)
	eb = 1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(C+eb))))
	*(*uint8)(unsafe.Add(a, uint32(D+eb))) = uint8(fx)
	ec = 2
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(C+ec))))
	*(*uint8)(unsafe.Add(a, uint32(D+ec))) = uint8(fy)
	ed = 3
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(C+ed))))
	*(*uint8)(unsafe.Add(a, uint32(D+ed))) = uint8(fz)
	ee = 4
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(C+ee))))
	*(*uint8)(unsafe.Add(a, uint32(D+ee))) = uint8(fA)
	ef = 5
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(C+ef))))
	*(*uint8)(unsafe.Add(a, uint32(D+ef))) = uint8(fB)
	eg = 6
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(C+eg))))
	*(*uint8)(unsafe.Add(a, uint32(D+eg))) = uint8(fC)
	eh = 7
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(C+eh))))
	*(*uint8)(unsafe.Add(a, uint32(D+eh))) = uint8(fD)
	a1 = 8
	ei = ea - a1
	if a1 < ei {
		C = C + a1
		ea = ei
		D = D + a1
		goto bT
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto ab
bQ:
	d7 = W
	d8 = d1
	d9 = B
	goto bS
}
func Fn19867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, ak, c6, c7, a4, h, J, c, k, i, K, j, c8, c9, al, da int32
	var db, dc, L, dd, de, a5, a6, df, dg, am, dh, di, dj, N, dk, dl int32
	var a7, a8, dm, dn, an, do, dp, dq, O, dr, ds, a9, ba, dt, du, ao int32
	var dv, dw, dx, P, dy, dz, bb, bc, dA, bd, dB, be, ap, d, aq, ar int32
	var as, Q, B, bf, bg, bh, dC, l, dD, dE, dF, dG, dH, R, dI, bi int32
	var dJ, bj, bk, at, bl, bm, dK, au, bn, bo, dL, bp, dM, bq, dN, S int32
	var dO, av, br, C, r, aw, bs, T, U, bt, bu, dP, dQ, dR, dS, bv int32
	var dT, dU, bw, s, bx, by, dV, dW, dX, dY, dZ, bz, bA, ax, d0, d1 int32
	var bB, bC, d2, d3, ay, d4, d5, d6, d7, bD, d8, bE, az, e, aA, aB int32
	var aC, V, D, bF, bG, bH, d9, n, ea, eb, ec, ed, ee, W, ef, bI int32
	var eg, bJ, bK, aD, bL, bM, eh, aE, bN, bO, ei, bP, ej, bQ, ek, X int32
	var el, bR, bS, E, t, aF, bT, Y, Z, bU, bV, em, en, eo, ep, bW int32
	var eq, er, bX, u, bY, bZ, es, et, eu, ev, ew, b0, b1, aG, ex, ey int32
	var b2, b3, ez, eA, aH, b4, eB, b5, aI, f, aJ, aK, aL, aa, F, b6 int32
	var b7, b8, eC, o, eD, eE, eF, eG, eH, ab, eI, b9, eJ, ca, cb, aM int32
	var cc, cd, eK, aN, ce, cf, eL, cg, eM, ch, eN, ac, eO, aO, ci, G int32
	var v, aP, cj, ad, ae, ck, cl, eP, eQ, eR, eS, cm, eT, eU, cn, w int32
	var co, cp, eV, eW, eX, eY, eZ, cq, cr, aQ, e0, e1, cs, ct, e2, e3 int32
	var aR, cu, e4, cv, aS, g, aT, aU, aV, af, H, cw, cx, cy, e5, p int32
	var e6, e7, e8, e9, fa, ag, fb, cz, fc, cA, cB, aW, cC, cD, fd, aX int32
	var cE, cF, fe, cG, ff, cH, fg, ah, fh, cI, cJ, I, x, aY, cK, ai int32
	var aj, cL, cM, fi, fj, fk, fl, cN, fm, fn, cO, y, cP, cQ, fo, fp int32
	var fq, fr, fs, cR, cS, aZ, ft, fu, cT, cU, fv, fw, a0, z, fx, cV int32
	var a1, fy, fz, fA, fB, fC, cW, cX, a2, fD int32
	var q, fE, A, fF, fG, fH, cY, fI, fJ, cZ, fK, fL, fM, c0, fN, fO int64
	var c1, fP, fQ, c2, fR, fS, c3, fT, fU, c4, fV, fW, c5, fX int64
	_, _ = d5, fA
	a3 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(c7)+23)))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = a3
	h = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	q = base.I64_extend_i32_s(h)
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	A = q - fE
	fF = int64(*(*int32)(unsafe.Add(a, uint32(l0)+508)))
	J = base.B2i32(0 <= A) & base.B2i32(A < fF)
	c = l0 + 480
	k = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	i = k + 20
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	j = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	if c8&4 != 0 {
		goto O
	}
	if a4 == 2 {
		goto P
	}
	if J == 0 {
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	ao = base.I32_wrap_i64(A)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du+ao<<1))))
	if 56319 < uint32(dv) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = ao
	P = ao
Q:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if dy <= P {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(dz+P<<1))))
	if 55295 < uint32(bb) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = P + 1
	bd = bb
R:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = dB & 2
	ap = base.B2i32(int32(uint32(be)>>1) == 0)
	d = bd
	aq = h
	ar = be
	as = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ap
	B = aq
	bf = ar
	bg = as
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(d != -1) == 0 {
		goto T
	}
	if Q != 1 {
		goto U
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	l = *(*int32)(unsafe.Add(a, uint32(dC)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(d) <= 65535 {
		goto V
	}
	if base.B2i32(1114111 < uint32(d)) == 0 {
		goto W
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = dN - 1
d:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	av = 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(dD+S<<(uint(av)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = dO + base.B2i32(uint32(K) <= uint32(br))
	C = av
	r = br
	aw = av
p:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bg+i+r<<1)+6)))
	T = j * bs
	U = i + T
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch bt {
	case 0:
		s = B
		goto e
	case 1:
		goto X
	default:
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	bw = *(*int32)(unsafe.Add(a, uint32(dU+bt<<2)))
	if bw < 0 {
		s = B
		goto e
	}
	cV = U
	a1 = bw
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = a1
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(cV)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = fy
	m.StepsLeft = b
	return a1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = a2
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = fD
	m.StepsLeft = b
	return a2
f:
	m.StepsLeft = b - 1
	Fn19700(m, c, q)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fA = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fX = Fn19699(m, c)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = 0
	cW = base.I32_wrap_i64(fX)
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = cW
	m.StepsLeft = b
	return cW
c:
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+656)) = uint8(fx)
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = z
	m.StepsLeft = b
	return z
r:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cv = e4 & 2
	aS = base.B2i32(int32(uint32(cv)>>1) == 0)
	g = cu
	aT = h
	aU = cv
	aV = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = aS
	H = aT
	cw = aU
	cx = aV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(g != -1) == 0 {
		goto aa
	}
	if af != 1 {
		goto ab
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	p = *(*int32)(unsafe.Add(a, uint32(e5)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(g) <= 65535 {
		goto ac
	}
	if base.B2i32(1114111 < uint32(g)) == 0 {
		goto ad
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ah = fg - 1
g:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+e6))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = fh + base.B2i32(uint32(K) <= uint32(cI))
	cJ = 1
	I = cJ
	x = cI
	aY = cJ
t:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cx+i+x)+3)))
	ai = j * cK
	aj = i + ai
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch cL {
	case 0:
		y = H
		goto h
	case 1:
		goto ae
	default:
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	cO = *(*int32)(unsafe.Add(a, uint32(fn+cL<<2)))
	if cO < 0 {
		y = H
		goto h
	}
	cX = aj
	a2 = cO
	goto q
u:
	eB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = eB & 2
	aI = base.B2i32(int32(uint32(b5)>>1) == 0)
	f = b4
	aJ = h
	aK = b5
	aL = j
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = aI
	F = aJ
	b6 = aK
	b7 = aL
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(f != -1) == 0 {
		goto ag
	}
	if aa != 1 {
		goto ah
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	o = *(*int32)(unsafe.Add(a, uint32(eC)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(f) <= 65535 {
		goto ai
	}
	if base.B2i32(1114111 < uint32(f)) == 0 {
		goto aj
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = eN - 1
i:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	aO = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(eD+ac<<(uint(aO)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = eO + base.B2i32(uint32(K) <= uint32(ci))
	G = aO
	v = ci
	aP = aO
w:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b7+i+v)+3)))
	ad = j * cj
	ae = i + ad
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch ck {
	case 0:
		w = F
		goto j
	case 1:
		goto ak
	default:
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	cn = *(*int32)(unsafe.Add(a, uint32(eU+ck<<2)))
	if cn < 0 {
		w = F
		goto j
	}
	cX = ae
	a2 = cn
	goto q
O:
	if a4 == 2 {
		goto al
	}
	if J == 0 {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	am = base.I32_wrap_i64(A)
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg+am<<1))))
	if 56319 < uint32(dh) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = am
	N = am
am:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if dk <= N {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(dl+N<<1))))
	if 55295 < uint32(a7) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = N + 1
	b4 = a7
	goto u
al:
	if J == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	al = base.I32_wrap_i64(A)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c9+al<<1))))
	if 56319 < uint32(da) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = al
	L = al
an:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if dd <= L {
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(de+L<<1))))
	if 55295 < uint32(a5) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = L + 1
	cu = a5
	goto r
z:
	m.StepsLeft = b - 1
	Fn19700(m, c, q)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db == 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(l0)+520))
		L = dc
		goto an
	}
a:
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b - 1
	a6 = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if a6 != -1 {
		cu = a6
		goto r
	}
	goto c
x:
	m.StepsLeft = b - 1
	Fn19700(m, c, q)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	N = dj
	goto am
y:
	m.StepsLeft = b - 1
	a8 = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if a8 != -1 {
		b4 = a8
		goto u
	}
	goto c
B:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = d8 & 2
	az = base.B2i32(int32(uint32(bE)>>1) == 0)
	e = bD
	aA = h
	aB = bE
	aC = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = az
	D = aA
	bF = aB
	bG = aC
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(e != -1) == 0 {
		goto ap
	}
	if V != 1 {
		goto aq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	n = *(*int32)(unsafe.Add(a, uint32(d9)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(e) <= 65535 {
		goto ar
	}
	if base.B2i32(1114111 < uint32(e)) == 0 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = ek - 1
k:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(X+ea))))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = el + base.B2i32(uint32(K) <= uint32(bR))
	bS = 1
	E = bS
	t = bR
	aF = bS
D:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bG+i+t<<1)+6)))
	Y = j * bT
	Z = i + Y
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	switch bU {
	case 0:
		u = D
		goto l
	case 1:
		goto at
	default:
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	bX = *(*int32)(unsafe.Add(a, uint32(er+bU<<2)))
	if bX < 0 {
		u = D
		goto l
	}
	cV = Z
	a1 = bX
	goto Y
P:
	if J == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	an = base.I32_wrap_i64(A)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(dn+an<<1))))
	if 56319 < uint32(do) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = an
	O = an
au:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if dr <= O {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ds+O<<1))))
	if 55295 < uint32(a9) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = O + 1
	bD = a9
	goto B
E:
	m.StepsLeft = b - 1
	Fn19700(m, c, q)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	O = dq
	goto au
F:
	m.StepsLeft = b - 1
	ba = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ba != -1 {
		bD = ba
		goto B
	}
	goto c
m:
	m.StepsLeft = b - 1
	Fn19700(m, c, q)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	P = dx
	goto Q
n:
	m.StepsLeft = b - 1
	bc = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bc != -1 {
		bd = bc
		goto R
	}
	goto c
av:
	if ay != h {
		z = ay
		goto b
	}
	m.StepsLeft = b - 1
	Fn19700(m, c, q)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d5 = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fK = Fn19699(m, c)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = 0
	z = base.I32_wrap_i64(fK)
	goto b
G:
	goto av
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if d0 <= ax {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d1+ax<<1))))
	if 55295 < uint32(bB) {
		goto H
	}
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = ax + bC
	ap = bC
	d = bB
	aq = s
	ar = r
	as = T
	goto o
T:
	bh = 2
	if Q == bh {
		ay = B
		goto G
	}
	C = bh
	r = 1
	aw = 0
	goto p
U:
	C = Q
	r = bf
	aw = 0
	goto p
V:
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE+int32(uint32(d)>>6)<<1))))
	S = d&63 + dF
	goto d
W:
	dG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if dG <= d {
		goto ax
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if dI != 0 {
		goto ay
	}
	bi = 2040
az:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(R+d>>14<<1+bi))))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(R+int32(uint32(d)>>8)&62+dJ<<1))))
	bk = bj & 65535
	at = int32(uint32(d) >> 4)
	bl = at & 31
	if 0 <= bj {
		goto aA
	}
	au = 1
	bn = 2
	bo = R + bk&32767<<(uint(au)%32) + at&24<<(uint(au)%32) + int32(uint32(bl)>>(uint(bn)%32))&6
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	bp = at & 7 << (uint(au) % 32)
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bo+bp)+2)))
	bq = dL<<(uint(bp+bn)%32)&196608 | dM
aB:
	S = bq + d&15
	goto d
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = dH - 2
	goto d
ay:
	bi = 128
	goto az
aA:
	bm = 1
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(R+bl<<(uint(bm)%32)+bk<<(uint(bm)%32)))))
	bq = dK
	goto aB
e:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	if 2 <= uint32(bx) {
		goto aC
	}
aD:
	if bs == 0 {
		ay = s
		goto G
	}
	if aw == 0 {
		goto aE
	}
	goto aw
X:
	if C != 0 {
		goto aF
	}
	bv = B
aG:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = dT
	s = bv
	goto e
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if bu <= dP {
		goto aH
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+40))
	m.StepsLeft = b - 1
	fH = m.T0[dR].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cY = fH
aI:
	bv = base.I32_wrap_i64(cY)
	goto aG
aH:
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	cY = fG + base.I64_extend_i32_u(bu)
	goto aI
aC:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if by <= dV {
		goto aJ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+40))
	m.StepsLeft = b - 1
	fJ = m.T0[dX].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cZ = fJ
aK:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(dZ+bx<<2))) = uint32(cZ)
	goto aD
aJ:
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	cZ = fI + base.I64_extend_i32_u(by)
	goto aK
aE:
	bz = 1
	if uint32(C) <= uint32(bz) {
		goto aL
	}
	bA = C
aM:
	Q = bA
	B = s
	bf = r
	bg = T
	goto S
aL:
	bA = bz
	goto aM
H:
	m.StepsLeft = b - 1
	d2 = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ap = 1
	d = d2
	aq = s
	ar = r
	as = T
	goto o
aN:
	if aH != h {
		z = aH
		goto b
	}
	goto f
I:
	goto aN
aO:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if ex <= aG {
		goto J
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(ey+aG<<1))))
	if 55295 < uint32(b2) {
		goto J
	}
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = aG + b3
	az = b3
	e = b2
	aA = u
	aB = t
	aC = Y
	goto C
ap:
	bH = 2
	if V == bH {
		aH = D
		goto I
	}
	E = bH
	t = 1
	aF = 0
	goto D
aq:
	E = V
	t = bF
	aF = 0
	goto D
ar:
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(eb+int32(uint32(e)>>6)<<1))))
	X = e&63 + ec
	goto k
as:
	ed = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ed <= e {
		goto aP
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if ef != 0 {
		goto aQ
	}
	bI = 2040
aR:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(W+e>>14<<1+bI))))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(W+int32(uint32(e)>>8)&62+eg<<1))))
	bK = bJ & 65535
	aD = int32(uint32(e) >> 4)
	bL = aD & 31
	if 0 <= bJ {
		goto aS
	}
	aE = 1
	bN = 2
	bO = W + bK&32767<<(uint(aE)%32) + aD&24<<(uint(aE)%32) + int32(uint32(bL)>>(uint(bN)%32))&6
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	bP = aD & 7 << (uint(aE) % 32)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bO+bP)+2)))
	bQ = ei<<(uint(bP+bN)%32)&196608 | ej
aT:
	X = bQ + e&15
	goto k
aP:
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = ee - 2
	goto k
aQ:
	bI = 128
	goto aR
aS:
	bM = 1
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(W+bL<<(uint(bM)%32)+bK<<(uint(bM)%32)))))
	bQ = eh
	goto aT
l:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	if 2 <= uint32(bY) {
		goto aU
	}
aV:
	if bT == 0 {
		aH = u
		goto I
	}
	if aF == 0 {
		goto aW
	}
	goto aO
at:
	if E != 0 {
		goto aX
	}
	bW = D
aY:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = eq
	u = bW
	goto l
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if bV <= em {
		goto aZ
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+40))
	m.StepsLeft = b - 1
	fM = m.T0[eo].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	c0 = fM
a0:
	bW = base.I32_wrap_i64(c0)
	goto aY
aZ:
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c0 = fL + base.I64_extend_i32_u(bV)
	goto a0
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if bZ <= es {
		goto a1
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+40))
	m.StepsLeft = b - 1
	fO = m.T0[eu].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	c1 = fO
a2:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(ew+bY<<2))) = uint32(c1)
	goto aV
a1:
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c1 = fN + base.I64_extend_i32_u(bZ)
	goto a2
aW:
	b0 = 1
	if uint32(E) <= uint32(b0) {
		goto a3
	}
	b1 = E
a4:
	V = b1
	D = u
	bF = t
	bG = Y
	goto ao
a3:
	b1 = b0
	goto a4
J:
	m.StepsLeft = b - 1
	ez = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	az = 1
	e = ez
	aA = u
	aB = t
	aC = Y
	goto C
a5:
	if aR != h {
		z = aR
		goto b
	}
	goto f
K:
	goto a5
a6:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if e0 <= aQ {
		goto L
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e1+aQ<<1))))
	if 55295 < uint32(cs) {
		goto L
	}
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = aQ + ct
	aI = ct
	f = cs
	aJ = w
	aK = v
	aL = ad
	goto v
ag:
	b8 = 2
	if aa == b8 {
		aR = F
		goto K
	}
	G = b8
	v = 1
	aP = 0
	goto w
ah:
	G = aa
	v = b6
	aP = 0
	goto w
ai:
	eE = *(*int32)(unsafe.Add(a, uint32(o)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(eE+int32(uint32(f)>>6)<<1))))
	ac = f&63 + eF
	goto i
aj:
	eG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eG <= f {
		goto a7
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if eI != 0 {
		goto a8
	}
	b9 = 2040
a9:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+f>>14<<1+b9))))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(ab+int32(uint32(f)>>8)&62+eJ<<1))))
	cb = ca & 65535
	aM = int32(uint32(f) >> 4)
	cc = aM & 31
	if 0 <= ca {
		goto ba
	}
	aN = 1
	ce = 2
	cf = ab + cb&32767<<(uint(aN)%32) + aM&24<<(uint(aN)%32) + int32(uint32(cc)>>(uint(ce)%32))&6
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	cg = aM & 7 << (uint(aN) % 32)
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(cf+cg)+2)))
	ch = eL<<(uint(cg+ce)%32)&196608 | eM
bb:
	ac = ch + f&15
	goto i
a7:
	eH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = eH - 2
	goto i
a8:
	b9 = 128
	goto a9
ba:
	cd = 1
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ab+cc<<(uint(cd)%32)+cb<<(uint(cd)%32)))))
	ch = eK
	goto bb
j:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if 2 <= uint32(co) {
		goto bc
	}
bd:
	if cj == 0 {
		aR = w
		goto K
	}
	if aP == 0 {
		goto be
	}
	goto a6
ak:
	if G != 0 {
		goto bf
	}
	cm = F
bg:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = eT
	w = cm
	goto j
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cl <= eP {
		goto bh
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+40))
	m.StepsLeft = b - 1
	fQ = m.T0[eR].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	c2 = fQ
bi:
	cm = base.I32_wrap_i64(c2)
	goto bg
bh:
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c2 = fP + base.I64_extend_i32_u(cl)
	goto bi
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cp <= eV {
		goto bj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+40))
	m.StepsLeft = b - 1
	fS = m.T0[eX].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	c3 = fS
bk:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(eZ+co<<2))) = uint32(c3)
	goto bd
bj:
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c3 = fR + base.I64_extend_i32_u(cp)
	goto bk
be:
	cq = 1
	if uint32(G) <= uint32(cq) {
		goto bl
	}
	cr = G
bm:
	aa = cr
	F = w
	b6 = v
	b7 = ad
	goto af
bl:
	cr = cq
	goto bm
L:
	m.StepsLeft = b - 1
	e2 = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aI = 1
	f = e2
	aJ = w
	aK = v
	aL = ad
	goto v
bn:
	if a0 != h {
		z = a0
		goto b
	}
	goto f
M:
	goto bn
bo:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if ft <= aZ {
		goto N
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(fu+aZ<<1))))
	if 55295 < uint32(cT) {
		goto N
	}
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = aZ + cU
	aS = cU
	g = cT
	aT = y
	aU = x
	aV = ai
	goto s
aa:
	cy = 2
	if af == cy {
		a0 = H
		goto M
	}
	I = cy
	x = 1
	aY = 0
	goto t
ab:
	I = af
	x = cw
	aY = 0
	goto t
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(e7+int32(uint32(g)>>6)<<1))))
	ah = g&63 + e8
	goto g
ad:
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if e9 <= g {
		goto bp
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	if fb != 0 {
		goto bq
	}
	cz = 2040
br:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(ag+g>>14<<1+cz))))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(ag+int32(uint32(g)>>8)&62+fc<<1))))
	cB = cA & 65535
	aW = int32(uint32(g) >> 4)
	cC = aW & 31
	if 0 <= cA {
		goto bs
	}
	aX = 1
	cE = 2
	cF = ag + cB&32767<<(uint(aX)%32) + aW&24<<(uint(aX)%32) + int32(uint32(cC)>>(uint(cE)%32))&6
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	cG = aW & 7 << (uint(aX) % 32)
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(cF+cG)+2)))
	cH = fe<<(uint(cG+cE)%32)&196608 | ff
bt:
	ah = cH + g&15
	goto g
bp:
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ah = fa - 2
	goto g
bq:
	cz = 128
	goto br
bs:
	cD = 1
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(ag+cC<<(uint(cD)%32)+cB<<(uint(cD)%32)))))
	cH = fd
	goto bt
h:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if 2 <= uint32(cP) {
		goto bu
	}
bv:
	if cK == 0 {
		a0 = y
		goto M
	}
	if aY == 0 {
		goto bw
	}
	goto bo
ae:
	if I != 0 {
		goto bx
	}
	cN = H
by:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = fm
	y = cN
	goto h
bx:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cM <= fi {
		goto bz
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+40))
	m.StepsLeft = b - 1
	fU = m.T0[fk].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	c4 = fU
bA:
	cN = base.I32_wrap_i64(c4)
	goto by
bz:
	fT = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c4 = fT + base.I64_extend_i32_u(cM)
	goto bA
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if cQ <= fo {
		goto bB
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+40))
	m.StepsLeft = b - 1
	fW = m.T0[fq].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	c5 = fW
bC:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint32)(unsafe.Add(a, uint32(fs+cP<<2))) = uint32(c5)
	goto bv
bB:
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	c5 = fV + base.I64_extend_i32_u(cQ)
	goto bC
bw:
	cR = 1
	if uint32(I) <= uint32(cR) {
		goto bD
	}
	cS = I
bE:
	af = cS
	H = y
	cw = x
	cx = ai
	goto Z
bD:
	cS = cR
	goto bE
N:
	m.StepsLeft = b - 1
	fv = Fn19696(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	aS = 1
	g = fv
	aT = y
	aU = x
	aV = ai
	goto s
}
func Fn21799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, e, bX, ak, bY, bZ, b0, g, al, b1, am, an, ao, b2, ap, aq int32
	var b3, b4, b5, b6, ar, as, b7, at, b8, au, z, b9, ca, cb, cc, cd int32
	var ce, cf, c, d, av, aw, ax, cg, ch, ci, cj, ck, cl, cm, f, cn int32
	var co, cp, cq, cr, L, cs, ct, ay, cu, az, cv, cw, cx, cy, N, cz int32
	var cA, aA, cB, aB, aC, aD, cC, cD, A, cE, cF, cG, cH, aE, cI, cJ int32
	var cK, cL, O, cM, P, cN, s, cO, cP, cQ, aF, aG, cR, cS, aH, B int32
	var cT, aI, aJ, cU, t, aK, cV, cW, cX, cY, aL, cZ, c0, c1, c2, c3 int32
	var aM, c4, c5, aN, c6, n, p, Q, c7, c8, aO, c9, da, R, aP, C int32
	var D, S, db, dc, aQ, T, dd, de, aR, aS, aT, aU, df, dg, dh, aV int32
	var di, dj, aW, aX, aY, aZ, dk, dl, dm, a0, dn, do, u, v, w, dp int32
	var h, E, a1, a2, a3, dq, dr, a4, ds, dt, du, dv, dw, a5, a6, x int32
	var dx, dy, dz, a7, a8, dA, dB, a9, U, ba, V, bb, dC, W, bc, bd int32
	var be, bf, bg, bh, k, dD, bi, dE, dF, dG, dH, F, dI, dJ, dK, dL int32
	var bj, dM, dN, o, G, dO, dP, dQ, dR, bk, dS, dT, bl, i, dU, dV int32
	var dW, dX, bm, bn, bo, bp, dY, H, dZ, X, bq, br, d0, d1, bs, d2 int32
	var d3, Y, Z, bt, aa, bu, bv, bw, bx, q, by, ab, bz, d4, ac, I int32
	var ad, d5, ae, d6, d7, d8, d9, ea, eb, bA, bB, ec, J, ed, af, bC int32
	var bD, ee, ef, bE, eg, eh, ag, bF, bG, ah, r, bH, l, bI, ei, bJ int32
	var bK, bL, ej, ai, ek, el int32
	var K, em, en, eo, bM, bN, ep, bO, j, aj, bP, bQ, bR, bS, bT, bU int64
	var bV, eq, y int64
	_ = en
	bW = m.G0
	e = bW - 208
	m.G0 = e
	K = 9223372036854775807
	bX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bX {
		y = K
		goto e
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 0 < ak {
		bK = ak
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = e + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	m.StepsLeft = b - 1
	bZ = Fn18117(m, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	al = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al < b1 {
		i = -1
		goto d
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if am < 0 {
		goto r
	}
	switch am & 255 {
	case 0:
		goto s
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 27
	i = -1
d:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	m.StepsLeft = b - 1
	dV = Fn18117(m, dU)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if i == -1 {
		goto t
	}
	bm = 1
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bn {
		l = bm
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+200))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if bo < bp {
		goto u
	}
	m.StepsLeft = b - 1
	H = Fn17080(m, bp*12+96)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if H == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+204))
	br = bq * 12
	if br != 0 {
		goto w
	}
x:
	if e+4 != X {
		goto y
	}
	bs = bq
z:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = bs + 8
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+200))
	Y = d3
	Z = d2
	bt = H
A:
	aa = bt + Y*12
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(aa))) = i
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = Y + bu
	if 0 < Z {
		l = bu
		goto b
	}
	bv = 192
	if base.B2i32(i&bv == bv)|base.B2i32(uint32(i) < 65536) != 0 {
		goto q
	}
	bx = Z
B:
	q = bx
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if 0 < by {
		goto D
	}
	bH = q
E:
	l = base.B2i32(0 < bH)
b:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if bI != e+4 {
		goto F
	}
G:
	if l == 0 {
		goto p
	}
	if l != 6 {
		y = K
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 0 < bJ {
		bK = bJ
		goto i
	}
	if l1 != 0 {
		goto H
	}
I:
	if l2 == 0 {
		y = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	y = K
e:
	m.G0 = e + 208
	m.StepsLeft = b
	return y
i:
	bL = bK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = bL
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ai = ej + bL<<4
	if l1 != 0 {
		goto J
	}
K:
	if l2 != 0 {
		goto L
	}
M:
	eq = *(*int64)(unsafe.Add(a, uint32(ai)))
	y = eq
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	l = bm
	goto b
N:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bw <= 0 {
		bx = bw
		goto B
	}
	l = 1
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ar == 0 {
		goto O
	}
	au = ar
P:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b9 == 0 {
		goto Q
	}
	c = z
	d = au
	av = al
R:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	m.StepsLeft = b - 1
	f = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, c, l3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if f < 0 {
		j = 4311744768
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c)+372)))
	m.StepsLeft = b - 1
	cq = Fn18151(m, co, f, cp)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto T
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 55296 <= uint32(f) {
		goto U
	}
	aV = int32(uint32(f)>>5) << 1
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(aV+di))))
	aW = f & 31
	aX = *(*int32)(unsafe.Add(a, uint32(Q+dj<<4+aW<<2)))
	if aX != 192 {
		h = aX
		E = n
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	dk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aV+dk))))
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	u = aW + dl<<2
	v = dm
	w = aY
f:
	dp = *(*int32)(unsafe.Add(a, uint32(v+u<<2)))
	h = dp
	E = w
g:
	a1 = 192
	a2 = h & 15
	if base.B2i32(h&a1 == a1)&base.B2i32(uint32(a2-3) < 4294967294) == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn17760(m, c, E, f, h, 0, l3)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dr {
		j = 1
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a4 < 2 {
		V = a4
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	m.StepsLeft = b - 1
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17765(m, d, du, l3)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a6 < a5 {
		V = a6
		goto l
	}
	x = a5
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 <= x {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	dy = Fn17604(m, d, x+1, l3)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dy == 0 {
		U = a7
		goto Z
	}
	a8 = a7
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(dA+a8<<2))) = cj
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = dB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	U = a9
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U <= ba {
		x = U
		goto W
	}
	V = ba
l:
	bb = V - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ep = *(*int64)(unsafe.Add(a, uint32(dC+bb<<3)))
	bO = ep
ab:
	j = bO
c:
	if j == 4311744768 {
		i = -1
		goto d
	}
	W = base.I32_wrap_i64(j)
	bc = 16
	bd = 65280
	be = base.I32_wrap_i64(int64(uint64(j) >> 32))
	bf = int32(uint32(W) >> 8)
	bg = int32(uint32(W)>>(uint(bc)%32))&bd | be&-65536 | bf&255
	bh = W&63 | (bf&bd | be<<(uint(bc)%32))
	if bh != 0 {
		goto ac
	}
	bl = bg
ad:
	i = bl
	goto d
r:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if an == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	i = an
	goto d
j:
	b6 = 255
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b6)
	goto k
s:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(g)+28)))
	if ap < 0 {
		goto ae
	}
	aq = ap >> 5
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32))(m, ao, aq)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto j
ae:
	aq = b2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	i = -1
	goto d
O:
	m.StepsLeft = b - 1
	as = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if as == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	at = Fn17596(m, as, l3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	au = at
	goto P
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = cf
	d = ce
	av = cc
	goto R
S:
	ax = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = *(*int64)(unsafe.Add(a, uint32(cg+ax<<3)))
	j = em
	goto c
T:
	L = 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	m.StepsLeft = b - 1
	ay = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, l3)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 0 <= ay {
		goto ai
	}
	N = L
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = N
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	m.StepsLeft = b - 1
	aA = m.T0[cA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if 0 < aB {
		goto ak
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = cU
	aK = aA
al:
	if -1 <= t {
		goto am
	}
an:
	m.StepsLeft = b - 1
	cW = Fn17604(m, d, t+1, l3)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto ao
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = cY
ap:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cZ+aL<<2))) = aK
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32, int32, int32))(m, c, N, l3)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aM
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c4 <= aM {
		goto aq
	}
	bM = 1
ar:
	j = bM
	goto c
ai:
	az = L + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(c)+372)))
	m.StepsLeft = b - 1
	cx = Fn18151(m, cv, ay, cw)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		L = az
		goto ah
	}
	N = az
	goto aj
ak:
	aC = aB
	aD = aA
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = aC - 1
	m.StepsLeft = b - 1
	en = Fn18144(m, c, l3)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cD
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= A {
		goto at
	}
au:
	m.StepsLeft = b - 1
	cF = Fn17604(m, d, A+1, l3)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = cH
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cI+aE<<2))) = aD
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cJ + 1
av:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	m.StepsLeft = b - 1
	O = m.T0[cL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P < cN {
		goto ax
	}
	aI = P
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if 0 < aJ {
		aC = aJ
		aD = O
		goto as
	}
	t = aI
	aK = O
	goto al
at:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A < cE {
		aE = A
		goto aw
	}
	goto au
ax:
	s = P
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 <= s {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	cP = Fn17604(m, d, s+1, l3)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cP == 0 {
		B = aF
		goto aC
	}
	aG = aF
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cR+aG<<2))) = O
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = cS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	B = aH
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < cT {
		s = B
		goto az
	}
	aI = B
	goto ay
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s < cO {
		aG = s
		goto aD
	}
	goto aB
am:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t < cV {
		aL = t
		goto ap
	}
	goto an
aq:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eo = *(*int64)(unsafe.Add(a, uint32(c6+aN<<3)))
	bM = eo
	goto ar
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(f)>>10)&4194302)+uint32(_consts[46]))))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(f)>>4)&126+dn<<1))))
	u = f&31 + do<<2
	v = S
	w = C
	goto f
U:
	if 65536 <= uint32(f) {
		goto aF
	}
	aQ = int32(uint32(f)>>4) & 268435454
	if uint32(f) < 56320 {
		goto aG
	}
	T = 0
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+(T+dd)))))
	aR = f & 31
	aS = *(*int32)(unsafe.Add(a, uint32(Q+de<<4+aR<<2)))
	if aS != 192 {
		h = aS
		E = n
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	df = *(*int32)(unsafe.Add(a, uint32(aU)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+(T+df)))))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	u = aR + dg<<2
	v = dh
	w = aT
	goto f
aF:
	if 1114111 < uint32(f) {
		R = 128
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if c7 <= f {
		goto aI
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>10)&4194302)+uint32(_consts[46]))))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)&126+c9<<1))))
	R = f&31 + da<<2
m:
	aP = *(*int32)(unsafe.Add(a, uint32(Q+R<<2)))
	if aP != 192 {
		h = aP
		E = n
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	S = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1114111 < uint32(f) {
		u = 128
		v = S
		w = C
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if f < db {
		goto aE
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)+36))
	u = dc
	v = S
	w = C
	goto f
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	R = c8
	goto m
aG:
	T = 640
	goto aH
V:
	a3 = h & 255
	if uint32(a3) <= 191 {
		goto aJ
	}
	bN = base.I64_extend_i32_u(h & -256)
	if a2 != 1 {
		bO = bN
		goto ab
	}
	j = bN<<32 | 83887360
	goto c
aJ:
	j = base.I64_extend_i32_u(a3<<8) | (base.I64_extend_i32_u(h<<16&-16777216) | base.I64_extend_i32_u(h&-65536)<<32)
	goto c
X:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x < dx {
		a8 = x
		goto aa
	}
	goto Y
ac:
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dD != 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if -1 <= F {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	dJ = Fn17604(m, k, F+1, l3)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		goto aM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = dL
aN:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(dM+bj<<2))) = dG
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dN + 1
aM:
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if -1 <= G {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	dP = Fn17604(m, o, G+1, l3)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = dR
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(dS+bk<<2))) = av
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dT + 1
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bg
	bl = bh | 192
	goto ad
aK:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if F < dI {
		bj = F
		goto aN
	}
	goto aL
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if G < dO {
		bk = G
		goto aQ
	}
	goto aP
t:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if 0 < dX {
		goto N
	}
	l = 6
	goto b
u:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Y = bo
	Z = bn
	bt = dY
	goto A
w:
	base.MemoryCopy(m, H, X, br)
	goto x
y:
	m.StepsLeft = b - 1
	Fn17082(m, X)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	bs = d1
	goto z
aR:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	l = 1
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	bz = by - 1
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = bz
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ac = d4 + bz*12
	I = *(*int32)(unsafe.Add(a, uint32(ac)))
	aj = 0
	switch ab {
	case 0:
		bQ = aj
		bR = aj
		goto aS
	case 1:
		bP = aj
		goto aT
	default:
	}
	bP = base.I64_extend_i32_u(I << 16 & 16711680)
aT:
	bQ = base.I64_extend_i32_u(int32(uint32(I)>>8)&255) << 32
	bR = bP
aS:
	ad = int32(uint32(I) >> 16)
	bS = base.I64_extend_i32_u(ad)
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	ae = 0
	if base.B2i32(d5 == ae)|base.B2i32(ad == ae) == ae {
		goto aU
	}
aV:
	if ad == 0 {
		goto aW
	}
aX:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(d8)
	if 2 < ab {
		goto aY
	}
	bT = 0
aZ:
	bU = bQ | (bS<<48 | bT) | bR
	if base.B2i32(bU == 0) == 0 {
		bV = bU
		goto o
	}
	r = q
h:
	if r <= 0 {
		q = r
		goto C
	}
	bH = r
	goto E
o:
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if bA < bB {
		goto a0
	}
	m.StepsLeft = b - 1
	J = Fn17080(m, bB<<4+128)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if J == 0 {
		goto aR
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bD = bC << 4
	if bD != 0 {
		goto a1
	}
a2:
	if l0 != af {
		goto a3
	}
	bE = bC
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bE + 8
	eg = *(*int32)(unsafe.Add(a, uint32(l3)))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ag = eh
	bF = J
	bG = eg
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ag + 1
	ah = bF + ag<<4
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(ah))) = bV
	r = bG
	goto h
a6:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(d9)
	if ab <= 2 {
		r = q
		goto h
	}
	bV = bS
	goto o
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if uint32(I) < uint32(d6) {
		goto a6
	}
	goto aV
aW:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+281)))
	if d7 != 0 {
		r = q
		goto h
	}
	goto aX
aY:
	bT = 65535
	goto aZ
a0:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ag = bA
	bF = ec
	bG = q
	goto a5
a1:
	base.MemoryCopy(m, J, af, bD)
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn17082(m, af)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bE = ef
	goto a4
F:
	m.StepsLeft = b - 1
	Fn17082(m, bI)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto I
J:
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ek
	goto K
L:
	el = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = el
	goto M
}
func Fn23350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, dv, g, o, aW, p, dw, q, dx, dy, aX, dz, aY, aZ, a0 int32
	var a1, dA, dB, h, r, a2, s, dC, t, dD, dE, a3, dF, a4, a5, a6 int32
	var dG, a7, i, u, a8, v, dH, w, dI, dJ, a9, dK, ba, bb, bc, bd int32
	var dL, x, dM, y, dN, z, dO, dP, dQ, A, be, dR, dS, dT, bf, B int32
	var bg, C, dU, D, dV, dW, bh, dX, bi, bj, bk, bl, dY, dZ, d0, E int32
	var F, bm, G, d1, H, d2, d3, bn, d4, bo, bp, bq, br, d5, d6, d7 int32
	var d8, bs, bt, I, bu, J, d9, K, ea, eb, bv, ec, bw, bx, by, bz int32
	var ed, ee, L, bA, N, ef, O, eg, eh, bB, ei, bC, bD, bE, P, bF int32
	var Q, ej, R, ek, el, bG, em, bH, bI, bJ, bK, en, S, eo, ep, bL int32
	var T, bM, U, eq, V, er, es, bN, et, bO, bP, bQ, bR, W, bS, X int32
	var eu, Y, ev, ew, bT, ex, bU, bV, bW, bX, bY, ey, bZ, Z, b0, aa int32
	var ez, ab, eA, eB, b1, eC, b2, b3, b4, b5, eD, eE, eF, eG, ac, ad int32
	var b6, ae, eH, af, eI, eJ, b7, eK, b8, b9, ca, cb, eL, eM, eN, cc int32
	var ag, cd, ah, eO, ai, eP, eQ, ce, eR, cf, cg, ch, eS, eT, d, eU int32
	var j, aj, ci, ak, eV, al, eW, eX, cj, eY, ck, cl, cm, cn, eZ, am int32
	var e0, an, e1, ao, e2, e3, e4, ap, co, e5, e6, cp, e7, cq, e8, aq int32
	var e9, ar, fa, as, fb, fc, fd, at, cr, fe, ff, fg, fh, fi, cs, k int32
	var au, ct, av, fj, aw, fk, fl, cu, fm, cv, cw, cx, fn, l, ax, cy int32
	var ay, fo, az, fp, fq, cz, fr, cA, cB, cC, cD, fs, cE, cF, ft, fu int32
	var aA, fv, fw, fx, fy, aB, n, fz, aC, cG, aD, fA, aE, fB, fC, cH int32
	var fD, cI, cJ, cK, cL, fE, fF, fG, fH, fI, aF, cM, aG, fJ, aH, fK int32
	var fL, cN, fM, cO, cP, cQ, fN, fO, fP, cR, e, fQ, cS, aI, fR, aJ int32
	var fS, fT, cT, fU, cU, cV, cW, cX, fV, cY, aK, fW, aL, fX, fY, cZ int32
	var fZ, c0, c1, c2, c3, f0, f1, c4, f2, f3, c5, f, f4, c6, aM, f5 int32
	var aN, f6, f7, c7, f8, c8, c9, da, db, f9, dc, aO, ga, aP, gb, gc int32
	var dd, gd, de, df, dg, dh, ge, gf, di, gg, aQ, dj, aR, gh, aS, gi int32
	var gj, dk, gk, dl, dm, dn, gl, gm, aT, do, aU, gn, aV, gp, gq, dp int32
	var gr, dq, dr, ds, dt, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dD, dI, dO, dV, d2, ea, eg, ek, er, ev, eA, eI, eP, eW, e2
	_, _, _, _, _, _, _, _, _, _, _, _ = fb, fh, fk, fp, fB, fK, fS, fX, f6, gb, gi, gp
	du = m.G0
	c = du - 32
	m.G0 = c
	if l1 == 0 {
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dB != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9030763, c+16)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf&64 != 0 {
		goto j
	}
	E = bf
k:
	if E&32 != 0 {
		goto l
	}
	bs = E
m:
	bt = 7
	switch bs&bt - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 3:
		goto p
	}
q:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = ep & 7168
	if bL != 2048 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bS + 15
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(eu) {
		bU = X
		bV = W
		bW = bS
		goto t
	}
	Y = X
u:
	m.StepsLeft = b - 1
	ev = Fn5067(m, l0, Y, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = Y
	bV = bT
	bW = ex
t:
	bX = bV + bW
	gz = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(bX)+23)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(bX)+16)) = gA
	bY = bU
v:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = bY
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bZ&16 != 0 {
		goto x
	}
	ac = bZ
y:
	if ac&128 != 0 {
		goto z
	}
	cc = ac
A:
	if cc&512 != 0 {
		goto B
	}
C:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if eT&33554431 == 0 {
		goto b
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gC
	m.StepsLeft = b - 1
	d = Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto D
	}
	al = j
E:
	m.StepsLeft = b - 1
	eW = Fn5067(m, l0, al, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = eY
	cl = al
	cm = cj
F:
	if j != 0 {
		goto G
	}
H:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = cl
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto I
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = e0 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(e1) {
		ap = an
		co = am
		goto J
	}
	ao = an
K:
	m.StepsLeft = b - 1
	e2 = Fn5067(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = ao
	co = e4
J:
	e5 = 32
	*(*uint8)(unsafe.Add(a, uint32(ap+co+15))) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = ap
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cp&64 != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto b
	}
	if cp&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto M
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = e9 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(fa) {
		at = ar
		cr = aq
		goto N
	}
	as = ar
O:
	m.StepsLeft = b - 1
	fb = Fn5067(m, l0, as, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = as
	cr = fd
N:
	fe = 36
	*(*uint8)(unsafe.Add(a, uint32(at+cr+15))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = at
	if l2 == 0 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto Q
	}
	az = l
R:
	m.StepsLeft = b - 1
	fp = Fn5067(m, l0, az, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = az
	cB = cz
	cC = fr
S:
	if l != 0 {
		goto T
	}
U:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = cA
V:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cF&16 != 0 {
		goto W
	}
	if cF&512 != 0 {
		aB = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = fx + (fy-32)&-16
d:
	n = aB
X:
	if n == 0 {
		goto e
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if fz == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		goto Y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = cG + 3
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fA) {
		cI = aC
		cJ = aD
		cK = cG
		goto Z
	}
	aE = aD
aa:
	m.StepsLeft = b - 1
	fB = Fn5067(m, l0, aE, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = cH
	cJ = aE
	cK = fD
Z:
	cL = cI + cK
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(cL)+18)) = uint8(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(cL)+16)) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = cJ
	m.StepsLeft = b - 1
	Fn23258(m, l0, n)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
e:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fI != 0 {
		goto ab
	}
f:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		goto ac
	}
	do = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = do + 3
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aU) < uint32(gn) {
		dq = aU
		dr = aT
		ds = do
		goto ad
	}
	aV = aU
ae:
	m.StepsLeft = b - 1
	gp = Fn5067(m, l0, aV, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = aV
	dr = dp
	ds = gr
ad:
	dt = dr + ds
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(dt)+18)) = uint8(gs)
	gt = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(dt)+16)) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = dq
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9014404, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto af
	}
	q = g
ag:
	m.StepsLeft = b - 1
	dx = Fn5067(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = q
	aZ = aX
	a0 = dz
ah:
	if g != 0 {
		goto ai
	}
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = aY
	goto f
a:
	m.StepsLeft = b
	return
af:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aW + g
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(dw) {
		aY = p
		aZ = o
		a0 = aW
		goto ah
	}
	q = p
	goto ag
ai:
	a1 = 16
	base.MemoryCopy(m, aZ+a0+a1, l2+a1, g)
	goto aj
h:
	m.StepsLeft = b - 1
	h = Fn24556(m, l3)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto ak
	}
	t = h
al:
	m.StepsLeft = b - 1
	dD = Fn5067(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = dF
	a5 = t
	a6 = a3
am:
	if h != 0 {
		goto an
	}
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto ap
	}
	w = i
aq:
	m.StepsLeft = b - 1
	dI = Fn5067(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = dK
	bb = w
	bc = a9
ar:
	if i != 0 {
		goto as
	}
at:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = bb
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto au
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = dM + 1
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(dN) {
		A = y
		be = x
		goto av
	}
	z = y
aw:
	m.StepsLeft = b - 1
	dO = Fn5067(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = z
	be = dQ
av:
	dR = 10
	*(*uint8)(unsafe.Add(a, uint32(A+be+15))) = uint8(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = A
	goto i
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a2 + h
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(dC) {
		a4 = a2
		a5 = s
		a6 = r
		goto am
	}
	t = s
	goto al
an:
	base.MemoryCopy(m, a4+a6+16, l3, h)
	goto ao
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = a8 + i
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(dH) {
		ba = a8
		bb = v
		bc = u
		goto ar
	}
	w = v
	goto aq
as:
	bd = 16
	base.MemoryCopy(m, ba+bc+bd, a7+bd, i)
	goto at
au:
	z = 1
	goto aw
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bg + 9
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(dU) {
		bi = B
		bj = C
		bk = bg
		goto ay
	}
	D = C
az:
	m.StepsLeft = b - 1
	dV = Fn5067(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = bh
	bj = D
	bk = dX
ay:
	bl = bi + bk
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(bl)+24)) = uint8(dY)
	gv = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = gv
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = bj
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = d0
	goto k
ax:
	D = 9
	goto az
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bm + 6
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(d1) {
		bo = F
		bp = G
		bq = bm
		goto aB
	}
	H = G
aC:
	m.StepsLeft = b - 1
	d2 = Fn5067(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = bn
	bp = H
	bq = d4
aB:
	br = bo + bq
	d5 = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(br)+20)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = bp
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = d8
	goto m
aA:
	H = 6
	goto aC
c:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = S
	goto q
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bF + 10
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(ej) {
		bH = P
		bI = Q
		bJ = bF
		goto aE
	}
	R = Q
aF:
	m.StepsLeft = b - 1
	ek = Fn5067(m, l0, R, 0)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	bI = R
	bJ = em
aE:
	bK = bH + bJ
	en = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(en)
	gw = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = gw
	S = bI
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bA + 8
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(ef) {
		bC = L
		bD = N
		bE = bA
		goto aH
	}
	O = N
aI:
	m.StepsLeft = b - 1
	eg = Fn5067(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = bB
	bD = O
	bE = ei
aH:
	*(*int64)(unsafe.Add(a, uint32(bC+bE)+16)) = 2334399943808742000
	S = bD
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto aJ
	}
	K = bt
aK:
	m.StepsLeft = b - 1
	ea = Fn5067(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = K
	by = ec
aL:
	bz = bw + by
	ed = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(bz)+19)) = ed
	ee = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = ee
	S = bx
	goto c
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bu + 7
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(d9) {
		bw = I
		bx = J
		by = bu
		goto aL
	}
	K = J
	goto aK
aG:
	O = 8
	goto aI
aD:
	R = 10
	goto aF
r:
	if bL != 4096 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bM + 13
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(eq) {
		bO = U
		bP = T
		bQ = bM
		goto aN
	}
	V = U
aO:
	m.StepsLeft = b - 1
	er = Fn5067(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = V
	bP = bN
	bQ = et
aN:
	bR = bP + bQ
	gx = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bR)+21)) = gx
	gy = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = gy
	bY = bO
	goto v
aM:
	V = 13
	goto aO
s:
	Y = 15
	goto u
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto aP
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = b0 + 7
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ez) {
		b2 = Z
		b3 = aa
		b4 = b0
		goto aQ
	}
	ab = aa
aR:
	m.StepsLeft = b - 1
	eA = Fn5067(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = b1
	b3 = ab
	b4 = eC
aQ:
	b5 = b2 + b4
	eD = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b5)+19)) = eD
	eE = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = b3
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = eG
	goto y
aP:
	ab = 7
	goto aR
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = b6 + 9
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(eH) {
		b8 = ad
		b9 = ae
		ca = b6
		goto aT
	}
	af = ae
aU:
	m.StepsLeft = b - 1
	eI = Fn5067(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = af
	ca = eK
aT:
	cb = b8 + ca
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+24)) = uint8(eL)
	gB = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(cb)+16)) = gB
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = b9
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = eN
	goto A
aS:
	af = 9
	goto aU
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto aV
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = cd + 8
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(eO) {
		cf = ag
		cg = ah
		ch = cd
		goto aW
	}
	ai = ah
aX:
	m.StepsLeft = b - 1
	eP = Fn5067(m, l0, ai, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = ce
	cg = ai
	ch = eR
aW:
	*(*int64)(unsafe.Add(a, uint32(cf+ch)+16)) = 2336349463791167862
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = cg
	goto C
aV:
	ai = 8
	goto aX
D:
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = ci + j
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(eV) {
		ck = ci
		cl = ak
		cm = aj
		goto F
	}
	al = ak
	goto E
G:
	cn = 16
	base.MemoryCopy(m, ck+cm+cn, d+cn, j)
	goto H
I:
	ao = 1
	goto K
L:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	as = 1
	goto O
P:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fh = Fn4823(m, fg, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn24556(m, cs)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto aY
	}
	aw = k
aZ:
	m.StepsLeft = b - 1
	fk = Fn5067(m, l0, aw, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = aw
	cw = cu
	cx = fm
a0:
	if k != 0 {
		goto a1
	}
a2:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = cv
	goto V
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = ct + k
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fj) {
		cv = av
		cw = au
		cx = ct
		goto a0
	}
	aw = av
	goto aZ
a1:
	base.MemoryCopy(m, cw+cx+16, cs, k)
	goto a2
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cy + l
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fo) {
		cA = ay
		cB = ax
		cC = cy
		goto S
	}
	az = ay
	goto R
T:
	cD = 16
	base.MemoryCopy(m, cB+cC+cD, l2+cD, l)
	goto U
W:
	ft = *(*int32)(unsafe.Add(a, uint32(cE)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = ft + fu<<4
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if fv != 12 {
		aB = aA
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = fw
	goto X
Y:
	aE = 3
	goto aa
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF == 0 {
		goto a3
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = cM + 2
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aG) < uint32(fJ) {
		cO = aF
		cP = aG
		cQ = cM
		goto a4
	}
	aH = aG
a5:
	m.StepsLeft = b - 1
	fK = Fn5067(m, l0, aH, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	fM = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = cN
	cP = aH
	cQ = fM
a4:
	fN = 31520
	*(*uint16)(unsafe.Add(a, uint32(cO+cQ)+16)) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = cP
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(fP)))
	if cR != 0 {
		goto a6
	}
a7:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	if c5 != 0 {
		goto a8
	}
a9:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ == 0 {
		goto ba
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = dj + 2
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aR) < uint32(gh) {
		dl = aQ
		dm = aR
		dn = dj
		goto bb
	}
	aS = aR
bc:
	m.StepsLeft = b - 1
	gi = Fn5067(m, l0, aS, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = aS
	dn = gk
bb:
	gl = 32032
	*(*uint16)(unsafe.Add(a, uint32(dl+dn)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = dm
	goto f
a3:
	aH = 2
	goto a5
a6:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+4)))
	if fQ&32 != 0 {
		goto bd
	}
	if e == 0 {
		goto be
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = cY + 5
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(fW) {
		c0 = e
		c1 = aK
		c2 = cY
		goto bf
	}
	aL = aK
bg:
	m.StepsLeft = b - 1
	fX = Fn5067(m, l0, aL, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = aL
	c2 = fZ
bf:
	c3 = c0 + c2
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(c3)+20)) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = f1
	c4 = c1
bh:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = c4
	goto a7
bd:
	if e == 0 {
		goto bi
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = cS + 11
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fR) {
		cU = e
		cV = aI
		cW = cS
		goto bj
	}
	aJ = aI
bk:
	m.StepsLeft = b - 1
	fS = Fn5067(m, l0, aJ, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cU = cT
	cV = aJ
	cW = fU
bj:
	cX = cU + cW
	fV = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(cX)+23)) = fV
	gD = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = gD
	c4 = cV
	goto bh
bi:
	aJ = 11
	goto bk
be:
	aL = 5
	goto bg
a8:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+4)))
	if f4&32 != 0 {
		goto bl
	}
	if f == 0 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = dc + 5
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aO) < uint32(ga) {
		de = f
		df = aO
		dg = dc
		goto bn
	}
	aP = aO
bo:
	m.StepsLeft = b - 1
	gb = Fn5067(m, l0, aP, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = aP
	dg = gd
bn:
	dh = de + dg
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(dh)+20)) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dh)+16)) = gf
	di = df
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = di
	goto a9
bl:
	if f == 0 {
		goto bq
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = c6 + 11
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(f5) {
		c8 = f
		c9 = aM
		da = c6
		goto br
	}
	aN = aM
bs:
	m.StepsLeft = b - 1
	f6 = Fn5067(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = aN
	da = f8
br:
	db = c8 + da
	f9 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(db)+23)) = f9
	gE = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(db)+16)) = gE
	di = c9
	goto bp
bq:
	aN = 11
	goto bs
bm:
	aP = 5
	goto bo
ba:
	aS = 2
	goto bc
ac:
	aV = 3
	goto ae
}
func Fn24220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cI, c, bb, bc, cJ, cK, cL, cM, cN, cO, cP, bd, ak, al, am int32
	var g, cQ, cR, y, be, bf, bg, cS, bh, an, cT, cU, cV, cW, bi, L int32
	var cX, ao, z, N, cY, cZ, bj, bk, c0, bl, ap, c1, c2, c3, c4, bm int32
	var O, c5, c6, A, aq, c7, c8, bn, bo, c9, bp, ar, da, db, dc, dd int32
	var bq, P, de, df, B, C, D, br, dg, dh, bs, bt, di, bu, as, dj int32
	var dk, dl, dm, bv, Q, dn, n, bw, do, bx, by, dp, bz, at, dq, dr int32
	var ds, dt, bA, R, du, dv, au, av, o, dw, bB, bC, dx, bD, aw, dy int32
	var dz, dA, dB, bE, S, dC, bF, bG, dD, dE, ax, p, dF, bH, bI, dG int32
	var bJ, ay, dH, dI, dJ, dK, bK, T, dL, bL, bM, dM, dN, az, E, dO int32
	var dP, dQ, bN, bO, dR, bP, aA, dS, dT, dU, dV, bQ, U, dW, q, k int32
	var F, r, V, W, X, Y, dX, dY, dZ, aB, d0, d1, aC, bR, d2, aD int32
	var d3, d4, d5, bS, bT, d6, d7, aE, aF, d8, d9, ea, bU, aG, aH, bV int32
	var eb, ec, ed, ee, ef, bW, eg, eh, aI, aJ, ei, ej, ek, bX, aK, aL int32
	var bY, el, em, en, eo, ep, bZ, aM, Z, b0, b1, eq, er, aN, aO, es int32
	var et, eu, b2, aP, aQ, b3, ev, ew, b4, b5, ex, ey, ez, eA, eB, eC int32
	var eD, eE, b6, eF, aR, eG, eH, s, eI, aa, eJ, aS, aT, b7, ab, eK int32
	var eL, b8, eM, eN, b9, eO, eP, eQ, i, ac, eR, j, ca, eS, eT, eU int32
	var cb, eV, aU, aV, eW, ad, eX, eY, cc, eZ, e0, aW, e1, e2, t, e3 int32
	var e4, cd, e5, ce, e6, e7, e8, e9, G, fa, fb, cf, aX, fc, fd, fe int32
	var ff, fg, ae, fh, fi, cg, fj, fk, af, fl, fm, ch, fn, fo, ag, fp int32
	var fq, ci, fr, fs, ft, fu, cj, u, fv, e, ck, cl, cm, fw, h, aY int32
	var cn, l, H, fx, fy, fz, co, fA, cp, fB, cq, cr, ah, fC, fD, I int32
	var J, fE, cs, aZ, fF, fG, ai, v, ct, a0, a1, a2, cu, cv, cw, a3 int32
	var cx, a4, a5, fH, a6, a7, aj, f, a8, cy, fI, fJ, cz, fK, fL, fM int32
	var fN, fO, cA, fP, w, cB, fQ, fR, fS, fT, fU, cC, fV, fW, fX, cD int32
	var fY, fZ, f0, cE, f1, f2, a9, cF, f3, ba, K, f4, x, f5, f6, f7 int32
	var f8, f9, ga, gb int32
	var cG, cH, gc int64
	_ = fc
	d = 0
	cI = m.G0
	c = cI - 4592
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = 8980623
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == bb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = c + 328
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = c + 332
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c + 316
	m.StepsLeft = b - 1
	cL = Fn730(m, bc, 8639385, c+288)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto b
	}
T:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+316))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if cO == 0 {
		goto U
	}
	bd = 1
	ak = 8192
	al = -1
	am = 65535
	g = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if g == 0 {
		q = al
		k = d
		F = am
		r = d
		V = bd
		W = ak
		X = d
		Y = d
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cQ == 0 {
		q = al
		k = d
		F = am
		r = d
		V = bd
		W = ak
		X = d
		Y = d
		goto g
	}
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(cR)
	m.StepsLeft = b - 1
	y = Fn4556(m, g, 8638608, 15)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto V
	}
	ao = 1
W:
	m.StepsLeft = b - 1
	z = Fn4556(m, g, 8743091, 11)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		B = al
		C = d
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn4709(m, z, c+336)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	if cZ == 1 {
		goto X
	}
	if N < 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	A = Fn4556(m, g, 8498783, 10)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		B = N
		C = d
		goto h
	}
	m.StepsLeft = b - 1
	aq = Fn4709(m, A, c+336)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	if c8 == 1 {
		goto aa
	}
	if uint32(aq) < 65536 {
		B = N
		C = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 65535
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8420257, c+224)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	B = N
	C = aq
h:
	m.StepsLeft = b - 1
	D = Fn4556(m, g, 8743152, 10)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto ab
	}
	bw = am
ac:
	au = bw
	av = 0
ad:
	m.StepsLeft = b - 1
	o = Fn4556(m, g, 8638638, 11)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		ax = d
		goto y
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if dw != 6 {
		goto ae
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG == 0 {
		goto af
	}
	if uint32(bG) < 4096 {
		ax = bF
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 4095
	m.StepsLeft = b - 1
	Fn4529(m, 8501479, c+128)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
b:
	m.G0 = c + 4592
	m.StepsLeft = b
	return
S:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = c + 324
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c + 316
	m.StepsLeft = b - 1
	cJ = Fn730(m, bc, 8640496, c+272)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != -1 {
		goto T
	}
	goto b
a:
	m.StepsLeft = b
	return
U:
	m.StepsLeft = b - 1
	Fn705(m, 1)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
g:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	dY = Fn24206(m, dX-32)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if l2 == 1 {
		goto ag
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+328))
	b6 = -1
	eF = *(*int32)(unsafe.Add(a, _consts[75]))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	eG = Fn1448(m, aR)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != 0 {
		e = b6
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn3224(m, aR, c+4588, 0, 758)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if 0 < s {
		goto ah
	}
ai:
	e = s
d:
	if 0 < e {
		goto aj
	}
	if e == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
V:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if be&254 == 2 {
		ao = base.B2i32(be != 3)
		goto W
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bf == 10 {
		goto al
	}
	bh = y
	an = bf
am:
	switch an {
	case 0:
		bi = 8620815
		goto z
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	cW = Fn688(m, an)
	a = m.M
	b = m.StepsLeft
	L = cW
i:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = L
	m.StepsLeft = b - 1
	Fn4527(m, 8601470, c+256)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
al:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	bh = bg + 8
	an = cS
	goto am
z:
	L = bi
	goto i
ao:
	bi = 8667609
	goto z
an:
	L = 8681756
	goto i
ap:
	cT = *(*int32)(unsafe.Add(a, uint32(bh)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	L = cV + 16
	goto i
X:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bj == 10 {
		goto aq
	}
	bl = z
	ap = bj
ar:
	switch ap {
	case 0:
		bm = 8620815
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
	c4 = Fn688(m, ap)
	a = m.M
	b = m.StepsLeft
	O = c4
j:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = O
	m.StepsLeft = b - 1
	Fn4527(m, 8600316, c+192)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
aq:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	bl = bk + 8
	ap = c0
	goto ar
A:
	O = bm
	goto j
at:
	bm = 8667609
	goto A
as:
	O = 8681756
	goto j
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	O = c3 + 16
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 2147483647
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8800516, c+240)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto Z
aa:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bn == 10 {
		goto av
	}
	bp = A
	ar = bn
aw:
	switch ar {
	case 0:
		bq = 8620815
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
	dd = Fn688(m, ar)
	a = m.M
	b = m.StepsLeft
	P = dd
k:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = P
	m.StepsLeft = b - 1
	Fn4527(m, 8600108, c+208)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto b
av:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+16)))
	bp = bo + 8
	ar = c9
	goto aw
B:
	P = bq
	goto k
ay:
	bq = 8667609
	goto B
ax:
	P = 8681756
	goto k
az:
	da = *(*int32)(unsafe.Add(a, uint32(bp)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	P = dc + 16
	goto k
aA:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if do != 6 {
		goto aB
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	au = br
	av = dv + 16
	goto ad
ab:
	m.StepsLeft = b - 1
	br = Fn4709(m, D, c+336)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	if dh == 1 {
		goto aC
	}
	m.StepsLeft = b - 1
	n = Fn4556(m, g, 8741956, 12)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto aA
	}
	bw = br
	goto ac
aC:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bs == 10 {
		goto aD
	}
	bu = D
	as = bs
aE:
	switch as {
	case 0:
		bv = 8620815
		goto C
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	case 8:
		goto aH
	}
	m.StepsLeft = b - 1
	dm = Fn688(m, as)
	a = m.M
	b = m.StepsLeft
	Q = dm
l:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Q
	m.StepsLeft = b - 1
	Fn4527(m, 8600367, c+160)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	bu = bt + 8
	as = di
	goto aE
C:
	Q = bv
	goto l
aG:
	bv = 8667609
	goto C
aF:
	Q = 8681756
	goto l
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(bu)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	Q = dl + 16
	goto l
aB:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bx == 10 {
		goto aI
	}
	bz = n
	at = bx
aJ:
	switch at {
	case 0:
		bA = 8620815
		goto D
	default:
	case 2:
		goto aK
	case 3:
		goto aL
	case 8:
		goto aM
	}
	m.StepsLeft = b - 1
	dt = Fn688(m, at)
	a = m.M
	b = m.StepsLeft
	R = dt
m:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = R
	m.StepsLeft = b - 1
	Fn4527(m, 8602091, c+176)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
aI:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	bz = by + 8
	at = dp
	goto aJ
D:
	R = bA
	goto m
aL:
	bA = 8667609
	goto D
aK:
	R = 8681756
	goto m
aM:
	dq = *(*int32)(unsafe.Add(a, uint32(bz)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	R = ds + 16
	goto m
y:
	m.StepsLeft = b - 1
	p = Fn4556(m, g, 8638799, 8)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		az = d
		goto E
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dF != 6 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if bM == 0 {
		goto aO
	}
	if uint32(bM) < 4096 {
		az = bL
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4095
	m.StepsLeft = b - 1
	Fn4529(m, 8501527, c+96)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto b
ae:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bB == 10 {
		goto aP
	}
	bD = o
	aw = bB
aQ:
	switch aw {
	case 0:
		bE = 8620815
		goto F
	default:
	case 2:
		goto aR
	case 3:
		goto aS
	case 8:
		goto aT
	}
	m.StepsLeft = b - 1
	dB = Fn688(m, aw)
	a = m.M
	b = m.StepsLeft
	S = dB
n:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = S
	m.StepsLeft = b - 1
	Fn4527(m, 8601986, c+144)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	bD = bC + 8
	aw = dx
	goto aQ
F:
	S = bE
	goto n
aS:
	bE = 8667609
	goto F
aR:
	S = 8681756
	goto n
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(bD)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	S = dA + 16
	goto n
af:
	m.StepsLeft = b - 1
	Fn4529(m, 8391348, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	E = Fn4556(m, g, 8499062, 5)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		q = B
		k = az
		F = au
		r = ax
		V = ao
		W = ak
		X = C
		Y = av
		goto g
	}
	m.StepsLeft = b - 1
	dO = Fn4709(m, E, c+336)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	if dQ != 1 {
		q = B
		k = az
		F = au
		r = ax
		V = ao
		W = dO
		X = C
		Y = av
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bN == 10 {
		goto aU
	}
	bP = E
	aA = bN
aV:
	switch aA {
	case 0:
		bQ = 8620815
		goto G
	default:
	case 2:
		goto aW
	case 3:
		goto aX
	case 8:
		goto aY
	}
	m.StepsLeft = b - 1
	dV = Fn688(m, aA)
	a = m.M
	b = m.StepsLeft
	U = dV
o:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	m.StepsLeft = b - 1
	Fn4527(m, 8600158, c+80)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
aN:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bH == 10 {
		goto aZ
	}
	bJ = p
	ay = bH
a0:
	switch ay {
	case 0:
		bK = 8620815
		goto H
	default:
	case 2:
		goto a1
	case 3:
		goto a2
	case 8:
		goto a3
	}
	m.StepsLeft = b - 1
	dK = Fn688(m, ay)
	a = m.M
	b = m.StepsLeft
	T = dK
p:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	m.StepsLeft = b - 1
	Fn4527(m, 8602040, c+112)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
aZ:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	bJ = bI + 8
	ay = dG
	goto a0
H:
	T = bK
	goto p
a2:
	bK = 8667609
	goto H
a1:
	T = 8681756
	goto p
a3:
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	T = dJ + 16
	goto p
aO:
	m.StepsLeft = b - 1
	Fn4529(m, 8391387, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	bP = bO + 8
	aA = dR
	goto aV
G:
	U = bQ
	goto o
aX:
	bQ = 8667609
	goto G
aW:
	U = 8681756
	goto o
aY:
	dS = *(*int32)(unsafe.Add(a, uint32(bP)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	U = dU + 16
	goto o
ag:
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if 4096 <= uint32(d0) {
		goto a4
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if aC&-1073746109 != 0 {
		goto a5
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = aD
	m.StepsLeft = b - 1
	d3 = Fn2171(m, aB+16, aC&4284, c+4440)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		e = aD
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if d5 != 0 {
		goto a6
	}
a7:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bT != 0 {
		goto a8
	}
a9:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if ea != 0 {
		goto ba
	}
bb:
	e = aD
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4096
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8484459, c+16)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	e = -1
	goto d
a5:
	bR = 0
	m.StepsLeft = b - 1
	Fn24281(m, bR, 2, 8611052, bR)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	e = -1
	goto d
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.StepsLeft = b - 1
	ee = Fn1448(m, ed)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee != 0 {
		goto bd
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	m.StepsLeft = b - 1
	eo = Fn4563(m, en)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = eo
	bZ = 0
	aM = bZ
	Z = bZ
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if uint32(b0) <= uint32(aM) {
		goto bf
	}
	if base.B2i32(uint32(aC) < 1073741824) == 0 {
		goto bg
	}
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+Z)))
	m.StepsLeft = b - 1
	Fn758(m, l1, eC)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
I:
	aM = aM + 1
	Z = Z + 4
	goto be
a6:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bS != 0 {
		goto bc
	}
	goto a7
a8:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	aE = bT + d6<<2
	aF = d7
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
		m.StepsLeft = b - 1
		Fn24569(m, d9)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
		goto a9
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = b - 1
	Fn24569(m, d8)
	a = m.M
	b = m.StepsLeft
	aE = aE + 4
	aF = aF - 1
	goto bi
ba:
	bU = 0
	aG = bU
	aH = bU
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if !(uint32(eb) <= uint32(aH)) {
		ec = *(*int32)(unsafe.Add(a, uint32(aG+bV)))
		m.StepsLeft = b - 1
		Fn24569(m, ec)
		a = m.M
		b = m.StepsLeft
		aG = aG + 4
		aH = aH + 1
		goto bj
	}
	m.StepsLeft = b - 1
	Fn24569(m, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 0
	goto bb
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bW != 0 {
		goto bk
	}
bl:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if ek != 0 {
		goto bm
	}
bn:
	e = -1
	goto d
bk:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	aI = bW + eg<<2
	aJ = eh
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
		m.StepsLeft = b - 1
		Fn24569(m, ej)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
		goto bl
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	Fn24569(m, ei)
	a = m.M
	b = m.StepsLeft
	aI = aI + 4
	aJ = aJ - 1
	goto bo
bm:
	bX = 0
	aK = bX
	aL = bX
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if !(uint32(el) <= uint32(aL)) {
		em = *(*int32)(unsafe.Add(a, uint32(aK+bY)))
		m.StepsLeft = b - 1
		Fn24569(m, em)
		a = m.M
		b = m.StepsLeft
		aK = aK + 4
		aL = aL + 1
		goto bp
	}
	m.StepsLeft = b - 1
	Fn24569(m, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 0
	goto bn
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if b1 != 0 {
		goto bq
	}
br:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if eu != 0 {
		goto bs
	}
bt:
	e = b0
	goto d
bq:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	aN = b1 + eq<<2
	aO = er
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		et = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
		m.StepsLeft = b - 1
		Fn24569(m, et)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
		goto br
	}
	es = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	Fn24569(m, es)
	a = m.M
	b = m.StepsLeft
	aN = aN + 4
	aO = aO - 1
	goto bu
bs:
	b2 = 0
	aP = b2
	aQ = b2
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if !(uint32(ev) <= uint32(aQ)) {
		ew = *(*int32)(unsafe.Add(a, uint32(aP+b3)))
		m.StepsLeft = b - 1
		Fn24569(m, ew)
		a = m.M
		b = m.StepsLeft
		aP = aP + 4
		aQ = aQ + 1
		goto bv
	}
	m.StepsLeft = b - 1
	Fn24569(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 0
	goto bt
bg:
	b4 = c + 336
	b5 = 0
	base.MemoryFill(m, b4, b5, int32(144))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+Z)))
	m.StepsLeft = b - 1
	ez = Fn24833(m, ey, b4, b5)
	a = m.M
	b = m.StepsLeft
	if ez != 0 {
		goto I
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if eA&61440 != 16384 {
		goto I
	}
	goto bh
ah:
	m.StepsLeft = b - 1
	aa = Fn12177(m, aB, c+4584)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if aa == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	eP = Fn4563(m, s)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = eP
	i = 0
	ac = d
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ac {
		goto J
	}
	base.MemoryFill(m, c+4440, int32(0), int32(144))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	j = *(*int32)(unsafe.Add(a, uint32(eR+i)))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch ca - 1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
q:
	cb = ca + (eE + 1)
	if 4096 <= uint32(cb) {
		goto bA
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	aW = Fn12178(m, e0, aa)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	t = *(*int32)(unsafe.Add(a, uint32(e2+i)))
	if aW == 0 {
		goto bB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ce = 0
	m.StepsLeft = b - 1
	e6 = Fn12169(m, aa, t+16, e5, ce, ce, aW, eF)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12179(m, aW)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	G = *(*int32)(unsafe.Add(a, uint32(e9+i)))
	if e6 < 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 47
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G + 16
	aX = c + 336
	m.StepsLeft = b - 1
	fc = Fn905(m, aX, 4096, 8515390, c - -64)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fe = Fn24833(m, aX, c+4440, 0)
	a = m.M
	b = m.StepsLeft
	if fe != 0 {
		goto bD
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	if fj&61440 == 16384 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn758(m, l1, c+336)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	ag = *(*int32)(unsafe.Add(a, uint32(fo+i)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if fp&64 != 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	ci = fq - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	if ci != 0 {
		goto c
	}
	u = ag
e:
	m.StepsLeft = b - 1
	Fn4986(m, u)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
c:
	i = i + 4
	ac = ac + 1
	goto bx
K:
	if aa == 0 {
		e = b6
		goto d
	}
	goto ai
bw:
	aS = 0
	aT = s
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	if aT == 0 {
		goto bG
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aS+b7)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if eK&64 != 0 {
		goto L
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = eL - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4986(m, ab)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
L:
	aS = aS + 4
	aT = aT - 1
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4986(m, b7)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b9 = 0
	m.StepsLeft = b - 1
	Fn24281(m, b9, 2, 8592008, b9)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto K
M:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ft&64 != 0 {
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = fu - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto c
	}
	u = j
	goto e
J:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	m.StepsLeft = b - 1
	Fn4986(m, fr)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto K
by:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if eU == 46 {
		goto M
	}
	goto q
bz:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if eS != 46 {
		goto q
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if eT != 46 {
		goto q
	}
	goto M
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4095
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8987283, c+32)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	aU = i
	aV = ac
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(aV) {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	ad = *(*int32)(unsafe.Add(a, uint32(eW+aU)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if eX&64 != 0 {
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ad)))
	cc = eY - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	if cc != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4986(m, ad)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
N:
	aU = aU + 4
	aV = aV + 1
	goto bH
bB:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if e3&64 != 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd == 0 {
		u = t
		goto e
	}
	goto c
bC:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if fa&64 != 0 {
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	cf = fb - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = cf
	if cf == 0 {
		u = G
		goto e
	}
	goto c
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8909356, c+48)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	ae = *(*int32)(unsafe.Add(a, uint32(fg+i)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if fh&64 != 0 {
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = fi - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg == 0 {
		u = ae
		goto e
	}
	goto c
bE:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	af = *(*int32)(unsafe.Add(a, uint32(fk+i)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if fl&64 != 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(af)))
	ch = fm - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch == 0 {
		u = af
		goto e
	}
	goto c
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = ck - 32
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm != 0 {
		goto bI
	}
	h = 0
bJ:
	aY = 16
	cn = ck - aY
	l = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == e {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if fx&4 != 0 {
		goto bL
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cq = cp + (fB|l)<<2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == -1 {
		goto r
	}
	ah = cr + cp
	fC = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if l == fC {
		goto bN
	}
bO:
	cq = ah + 12
	goto bM
bI:
	fw = *(*int32)(unsafe.Add(a, uint32(cm)))
	h = fw
	goto bJ
s:
	l = l + 1
	goto bK
bP:
	if I == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if V == 0 {
		goto bQ
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if r == 0 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(ai) <= uint32(v) {
		goto t
	}
	ct = J + 16
	a0 = 0
	if v == a0 {
		a4 = a0
		goto O
	}
	a1 = ct
	a2 = r + aY
	cu = v
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cv == cw {
		goto bS
	}
	a4 = cv - cw
O:
	if a4 != 0 {
		goto t
	}
	a5 = ct + v
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if fH == 47 {
		goto bT
	}
	a6 = ai - v
	a7 = a5
P:
	aj = a6
	f = 0
	a8 = a7
bU:
	if k == 0 {
		goto bV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 4097 <= uint32(cy+aj) {
		goto bW
	}
	m.StepsLeft = b - 1
	cA = Fn4553(m, k+aY, cy, a8, aj)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	w = cA
	cB = cA + 16
bX:
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	cG = 0
	m.StepsLeft = b - 1
	fR = Fn24221(m, cl, fQ+16, cB, cG, cG, -1, W)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if fT&64 != 0 {
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = fU - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
u:
	if w == 0 {
		goto v
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fW&64 != 0 {
		goto v
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	cD = fX - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4986(m, w)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
v:
	if fR == -1 {
		goto bY
	}
	if q < 0 {
		goto Q
	}
	cH = *(*int64)(unsafe.Add(a, uint32(cn)))
	gc = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if uint64(gc) <= uint64(cH) {
		goto bZ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cE&2 != 0 {
		goto b0
	}
	if cE&8 != 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	f1 = Fn24097(m, q)
	a = m.M
	b = m.StepsLeft
	if f1 == 0 {
		goto b2
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	a9 = f2 + base.I32_wrap_i64(cH)<<4
	cF = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cF != 0 {
		K = cF
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	ba = Fn24048(m, f3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ba
	if ba != 0 {
		K = ba
		goto R
	}
	m.StepsLeft = b - 1
	Fn23970(m, h+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	x = -1
f:
	if x == 0 {
		goto Q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4620(m, f5)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	goto bP
r:
	I = 0
	goto w
bL:
	fy = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(fy) <= uint32(l) {
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	co = fz + l<<4
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(co)+8)))
	if fA != 0 {
		I = co
		goto w
	}
	goto r
bN:
	fD = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if fD == 0 {
		I = ah
		goto w
	}
	goto bO
bQ:
	fE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cs = 0
	m.StepsLeft = b - 1
	aZ = Fn1614(m, J+16, fE, cs, cs)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	aj = fG
	f = aZ
	a8 = aZ + 16
	goto bU
t:
	a6 = ai
	a7 = J + 16
	goto P
bS:
	a3 = 1
	cx = cu - a3
	if cx != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		cu = cx
		goto bR
	}
	a4 = a0
	goto O
bT:
	a6 = ai + (v ^ -1)
	a7 = a5 + 1
	goto P
bV:
	w = 0
	cB = a8
	goto bX
bW:
	if f == 0 {
		goto x
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if fI&64 != 0 {
		goto x
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = fJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
x:
	fL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 4095
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj + fL
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8987329, c)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4620(m, fN)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
bY:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4620(m, fZ)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Q:
	if base.I32_extend16_s(F) < 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.StepsLeft = b - 1
	f8 = Fn24222(m, h, f7, F&65535, Y)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 != 0 {
		goto s
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4620(m, ga)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
bZ:
	m.StepsLeft = b - 1
	Fn23970(m, h+8, 18, 0)
	a = m.M
	b = m.StepsLeft
	x = -1
	goto f
b0:
	m.StepsLeft = b - 1
	Fn23970(m, h+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	x = -1
	goto f
b1:
	m.StepsLeft = b - 1
	Fn23970(m, h+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	x = -1
	goto f
b2:
	m.StepsLeft = b - 1
	Fn23970(m, h+8, 16, 0)
	a = m.M
	b = m.StepsLeft
	x = -1
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = X & 65535
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f4 | 1
	x = 0
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	goto b
}
