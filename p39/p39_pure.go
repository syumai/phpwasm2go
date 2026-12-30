package p39

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p33"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, bW, b, aR, aS, aT, n, aU, Q, z, h, e, A, i, f, s int32
	var y, aV, aW, aX, aY, aZ, bX, bY, bZ, b0, a0, ai, b1, b2, a1, a2 int32
	var b3, a3, aj, ak, R, b4, b5, b6, b7, b8, a4, t, u, b9, a5, a6 int32
	var ca, G, v, C, cb, a7, a8, H, al, a9, cc, ba, am, bb, S, T int32
	var cd, bc, ce, cf, bd, an, be, ao, ap, bf, cg, ch, I, ci, U, V int32
	var bg, cj, D, ck, J, cl, cm, K, aq, ar, bh, cn, bi, as, bj, W int32
	var X, co, bk, cp, cq, bl, at, bm, au, av, bn, cr, cs, aw, ct, cu int32
	var ax, bo, bp, cv, bq, cw, E, cx, ay, cy, cz, L, br, az, bs, cA int32
	var bt, aA, bu, Y, Z, cB, bv, cC, cD, bw, aB, bx, aC, aD, by, cE int32
	var bz, cF, aa, aE, N, O, bA, cG, bB, cH, cI, ab, cJ, cK, ac, ad int32
	var F, cL, cM, cN, cO, bC, cP, cQ, bD, cR, cS, aF, cT, bE, bF, d int32
	var j, k, o, g, p, P, l, q, aG, bG, cU, r, bH, cV, w, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, ae, bI, c4, aH, c5, bJ, aI, bK, c6 int32
	var bL, aJ, bM, af, ag, c7, bN, c8, c9, bO, aK, bP, aL, bQ, aM, da int32
	var db, B, dc, dd, de, df, dg, dh, bR, di, dj, aN, dk, dl, dm, dn int32
	var do, dp, bS, bT, aO, bU, aP, bV, dq, aQ, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, ah int32
	var dC int64
	_, _, _ = b9, cP, cR
	x = 0
	bW = m.G0
	b = bW - 320
	m.G0 = b
	aR = l0 + 44
	aS = l0 + 88
	aT = l0 + 132
	n = x
	aU = -1
	Q = x
	z = x
	h = x
	e = x
	A = x
	i = x
	f = x
	s = x
	y = x
	aV = x
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aU == 1 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aW&8 != 0 {
		goto E
	}
	a0 = aW & 128
	ai = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b1 == 2 {
		goto F
	}
	a1 = a0
G:
	if a1 == 0 {
		t = ai
		u = 0
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a2 == 0 {
		a4 = ai
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b3 == 0 {
		t = ai
		u = l0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	a3 = 1
	aj = y & a3
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aj)
	ak = Q & a3
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ak)
	m.StepsLeft = c - 1
	R = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	c = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if R == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ak)
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = R
	m.StepsLeft = c - 1
	b6 = Fn4591(m, b5, l2, b+216)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ak)
	m.StepsLeft = c - 1
	Fn408(m, R, l2)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ah = R
f:
	m.G0 = b + 320
	m.StepsLeft = c
	return ah
d:
	ah = 0
	goto f
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto I
a:
	dp = int32(m.ExcTag)
	dC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dp == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	m.StepsLeft = c
	return 0
k:
	if bG == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	aN = aG & 1
	if aN == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aN)
	dn = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(dn)
	m.StepsLeft = c - 1
	Fn4510(m)
	a = m.M
	c = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto J
D:
	d = n
	j = s
	k = A
	o = z
	g = h
	p = e
	P = Q
	l = i
	q = f
	aG = y
	bG = aV
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	aX = 1
	aY = y & aX
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aY)
	aZ = Q & aX
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(aZ)
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0
	m.StepsLeft = c - 1
	bY = Fn4591(m, bX, l2, b+184)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(aZ)
	m.StepsLeft = c - 1
	Fn408(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ah = l0
	goto f
e:
	b9 = 57623408
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	G = 2
	v = z
	C = a6
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C != a6+ca*24 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	D = bg
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D != bg+cj*24 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	E = bq
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == bq+cw*24 {
		goto U
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cx == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+12)))
	if cy&4 != 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if cz&33554431 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	br = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(br)
	az = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(az+(bs|cA)<<2)))
	if bt == -1 {
		goto l
	}
	aA = bt + az
	bu = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if bu == L {
		aC = aA
		goto m
	}
	Y = aA
	Z = bu
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if base.B2i32(Z == 0)|base.B2i32(cB != bs) != 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bv != cC {
		goto n
	}
	m.StepsLeft = c - 1
	cD = Fn24543(m, Z+16, L+16, bv)
	a = m.M
	c = m.StepsLeft
	if cD == 0 {
		aC = Y
		goto m
	}
n:
	bw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bw == -1 {
		goto l
	}
	aB = bw + az
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bx != L {
		Y = aB
		Z = bx
		goto V
	}
	aC = aB
m:
	aD = aC
W:
	if aD == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	cE = *(*int32)(unsafe.Add(a, uint32(by)+32))
	if cE&33554431 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(br)
	m.StepsLeft = c - 1
	bz = Fn389(m, ay, by)
	a = m.M
	c = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if bz != 2 {
		aa = bz
		aE = v
		goto g
	}
b:
	E = E + 24
	goto T
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = b2 & a0
	goto G
j:
	t = a4
	u = l0
	goto e
H:
	a4 = 0
	goto j
o:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bA&128 != 0 {
		goto X
	}
	if bA&134217728 == 0 {
		ac = e
		ad = f
		F = l0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	cI = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cI)
	m.StepsLeft = c - 1
	ab = Fn400(m, l0)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cK & -134217729
	ac = ab
	ad = f
	F = ab
p:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	cL = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cL)
	cM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
	m.StepsLeft = c - 1
	cN = Fn4591(m, cM, l2, b+248)
	a = m.M
	c = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto d
	}
	bC = 0
	cP = 57623408
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if t != 0 {
		goto Y
	}
	bD = F
Z:
	*(*int32)(unsafe.Add(a, _consts[4])) = bD
	cR = 57623760
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = b + 16
	*(*int32)(unsafe.Add(a, _consts[3])) = aF
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bE = b + 12
	bF = 0
	if 0|base.B2i32(bE == bF) == bF {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = a5
	if aa == -1 {
		goto d
	}
	N = aa
	O = aE
	goto o
ab:
	aa = I
	aE = I
	goto g
Q:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cb == 0 {
		U = G
		V = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	a7 = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	H = *(*int32)(unsafe.Add(a, uint32(C)+20))
	al = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(al+(a9|cc)<<2)))
	if ba == -1 {
		goto q
	}
	am = ba + al
	bb = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bb == H {
		ao = am
		goto r
	}
	S = am
	T = bb
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if base.B2i32(T == 0)|base.B2i32(cd != a9) != 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bc != ce {
		goto s
	}
	m.StepsLeft = c - 1
	cf = Fn24543(m, T+16, H+16, bc)
	a = m.M
	c = m.StepsLeft
	if cf == 0 {
		ao = S
		goto r
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bd == -1 {
		goto q
	}
	an = bd + al
	be = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if be != H {
		S = an
		T = be
		goto ac
	}
	ao = an
r:
	ap = ao
ad:
	if ap == 0 {
		U = G
		V = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(a7)
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	cg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = c - 1
	I = Fn381(m, bf, cg, a8, ch, l0, 0, 14)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	switch I - 1 {
	case 0:
		goto ae
	case 1:
		U = G
		V = I
	default:
		goto ab
	}
h:
	G = U
	v = V
	C = C + 24
	goto P
q:
	ap = 0
	goto ad
ae:
	U = 1
	V = I
	goto h
S:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ck == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cl&4 != 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if cm&33554431 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	aq = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ar+(bh|cn)<<2)))
	if bi == -1 {
		goto t
	}
	as = bi + ar
	bj = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if bj == K {
		au = as
		goto u
	}
	W = as
	X = bj
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(co != bh) != 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bk != cp {
		goto v
	}
	m.StepsLeft = c - 1
	cq = Fn24543(m, X+16, K+16, bk)
	a = m.M
	c = m.StepsLeft
	if cq == 0 {
		au = W
		goto u
	}
v:
	bl = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bl == -1 {
		goto t
	}
	at = bl + ar
	bm = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bm != K {
		W = at
		X = bm
		goto af
	}
	au = at
u:
	av = au
ag:
	if av == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	cr = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	if cr&33554431 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aq)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if cs&2 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if aw == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ct == 0 {
		goto ah
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cu != 0 {
		goto i
	}
	ax = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aq)
	bo = 0
	m.StepsLeft = c - 1
	bp = Fn384(m, J, bn, ax, bo, bo)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if bp != 2 {
		aa = bp
		aE = v
		goto g
	}
c:
	D = D + 24
	goto R
t:
	av = 0
	goto ag
i:
	ax = 0
	goto w
ah:
	ax = 1
	goto w
U:
	*(*int32)(unsafe.Add(a, _consts[4])) = a5
	N = G
	O = v
	goto o
l:
	aD = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	cG = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cG)
	m.StepsLeft = c - 1
	bB = Fn400(m, l0)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ac = e
	ad = bB
	F = bB
	goto p
Y:
	bD = bC
	goto Z
ai:
	d = F
	j = N
	k = u
	o = O
	g = cS
	p = ac
	P = t
	l = cQ
	q = ad
	aG = cT
	bG = bC
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bE
	goto ai
M:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+324))
	*(*int32)(unsafe.Add(a, _consts[6])) = cU
	r = aG & 1
	if r == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	w = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	m.StepsLeft = c - 1
	Fn375(m, d, l1, base.B2i32(j == 2))
	a = m.M
	c = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if cX != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn362(m, d)
	a = m.M
	c = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c0&83 == 16 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn391(m, d)
	a = m.M
	c = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c3 | 8
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	if w != 0 {
		B = d
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+180))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = c - 1
	aH = m.T0[c4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, k, l1, bI, ae)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if aH != 0 {
		goto ap
	}
	aM = d
aq:
	if ae == 0 {
		B = aM
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4618(m, ae)
	a = m.M
	c = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn5031(m, ae)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	B = aM
x:
	if r == 0 {
		goto ar
	}
as:
	de = *(*int32)(unsafe.Add(a, uint32(B)+4))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de)+4)))
	if df&32 == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, _consts[7]))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(dg) <= uint32(int32(uint32(bR-1)>>2)) {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(di+bR))) = B
y:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn408(m, B, l2)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ah = B
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	bH = 1
	cV = P & bH
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(cV)
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bH)
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn379(m, d, l1)
	a = m.M
	c = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn397(m, d)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aI+(bK|c6)<<2)))
	if bL == -1 {
		goto z
	}
	aJ = bL + aI
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bM == l2 {
		aL = aJ
		goto A
	}
	af = aJ
	ag = bM
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if base.B2i32(ag == 0)|base.B2i32(c7 != bK) != 0 {
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bN != c8 {
		goto B
	}
	m.StepsLeft = c - 1
	c9 = Fn24543(m, ag+16, l2+16, bN)
	a = m.M
	c = m.StepsLeft
	if c9 == 0 {
		aL = af
		goto A
	}
B:
	bO = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bO == -1 {
		goto z
	}
	aK = bO + aI
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bP != l2 {
		af = aK
		ag = bP
		goto at
	}
	aL = aK
A:
	bQ = aL
au:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aH
	aM = aH
	goto aq
z:
	bQ = 0
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4523(m)
	a = m.M
	c = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4524(m)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto as
N:
	dk = 0
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aN)
	dl = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(dl)
	m.StepsLeft = c - 1
	Fn4524(m)
	a = m.M
	c = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto O
K:
	bS = int32(dC)
	m.G0 = b
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = b + 12
	aP = 0
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if base.B2i32(bV == aP)|base.B2i32(bU == aP) == aP {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if aQ != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	Fn24344(m, aO, bT)
	a = m.M
	c = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dq == bU {
		goto ay
	}
	aQ = 0
az:
	goto aw
ay:
	aQ = bV
	goto az
ax:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+319)))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	du = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+287)))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	n = dx
	aU = aQ
	Q = dr
	z = dt
	h = dA
	e = dw
	A = ds
	i = dy
	f = dv
	s = du
	y = dz
	aV = bT
	goto C
}
func Fn2928(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, cy, c, aq, a4, cz, U, cA, cB, a5, a6, cC, ar, t, cD, a7 int32
	var as, at, au, av, cE, u, V, B, f, cF, g, cG, e, cH, n, C int32
	var D, q, a8, a9, aw, W, cI, ba, x, v, X, E, bb, bc, ax, Y int32
	var ay, bd, be, bf, cJ, bg, bh, bi, bj, bk, az, bl, bm, bn, bo, cK int32
	var bp, aA, bq, Z, br, cL, cM, aB, o, aC, L, aa, h, y, bs, aD int32
	var bt, cN, cO, cP, cQ, bu, cR, cS, cT, cU, bv, cV, cW, cX, cY, bw int32
	var cZ, c0, c1, c2, bx, c3, c4, c5, c6, by, c7, c8, c9, da, bz, db int32
	var dc, dd, de, bA, bB, df, r, bC, F, dg, ab, p, j, i, N, bD int32
	var O, d, w, bE, bF, aE, aF, dh, di, bG, dj, G, aG, bH, bI, bJ int32
	var bK, aH, ac, ad, dk, dl, bL, dm, aI, dn, do, bM, dp, ae, H, bN int32
	var dq, dr, ds, bO, bP, aJ, af, aK, aL, aM, P, bQ, I, bR, bS, dt int32
	var ag, du, aN, bT, aO, bU, bV, bW, dv, ah, dw, dx, bX, dy, bY, ai int32
	var aP, aQ, dz, bZ, b0, b1, aR, b2, aj, aS, aT, dA, b3, ak, aU, aV int32
	var dB, b4, b5, aW, b6, al, aX, aY, dC, b7, Q, R, aZ, dD, dE, b8 int32
	var b9, ca, cb, cc, cd, S, T, a0, dF, dG, ce, cf, cg, ch, ci, cj int32
	var ck, k, l, dH, dI, dJ, dK, s, a1, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, a2, dY, dZ, d0, d1, d2, d3, d4, d5, cl int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, am, cm, ei, ej int32
	var ek, el, an, cn, em, en, eo, ep, ao, co, eq, er, es, et, eu, ev int32
	var ew, ex, J, K, cp int32
	var ey, ez, cq, eA, eB, ap float64
	var a3 float32
	var z, cr, cs, ct, cu, cv, cw, cx int64
	A = 0
	cy = m.G0
	c = cy - 336
	m.G0 = c
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aq == A {
		goto x
	}
	U = l0 + 48
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cA == 6 {
		goto y
	}
	a5 = 1
	m.StepsLeft = a - 1
	a6 = Fn710(m, U, a5)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if a6 != 0 {
		ar = a6
		goto l
	}
	as = 9
	at = a5
	au = U
	av = 4
m:
	m.StepsLeft = a - 1
	Fn693(m, as, at, 0, av, au)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
b:
	m.G0 = c + 336
	m.StepsLeft = a
	return
z:
	if t != 0 {
		goto A
	}
	u = 0
B:
	V = ar + 16
	B = *(*int32)(unsafe.Add(b, uint32(ar)+12))
	m.StepsLeft = a - 1
	f = Fn5037(m, B, 1, 0)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn5037(m, B, 4, 0)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5037(m, B, 4, 0)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	n = A
	C = 0
	D = A
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) < uint32(B) {
		goto D
	}
	if n < t {
		goto E
	}
F:
	aB = 0
	o = aB
	aC = g
	L = aB
	aa = aB
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa != D {
		goto H
	}
	m.StepsLeft = a - 1
	F = Fn5034(m, L&-8+24)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(F)+12)) = L
	ab = 0
	*(*int32)(unsafe.Add(b, uint32(F)+8)) = ab
	*(*int64)(unsafe.Add(b, uint32(F))) = 94489280513
	p = F + 16
	j = ab
	i = ab
	N = ab
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N != D {
		goto J
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = 0
	*(*uint8)(unsafe.Add(b, uint32(j+p))) = uint8(dK)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	*(*int32)(unsafe.Add(b, uint32(F)+12)) = j
	goto b
x:
	a4 = 1
	m.StepsLeft = a - 1
	Fn692(m, a4, -1)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz == 0 {
		as = a4
		at = A
		au = A
		av = A
		goto m
	}
a:
	m.StepsLeft = a
	return
l:
	t = aq - 1
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if cD&8 == 0 {
		goto z
	}
	if t != 0 {
		goto K
	}
	a7 = 1
L:
	as = 10
	at = a7
	au = U
	av = A
	goto m
y:
	cB = *(*int32)(unsafe.Add(b, uint32(U)))
	ar = cB
	goto l
K:
	a7 = aq
	goto L
A:
	u = l0 - -64
	goto B
g:
	switch q&255 + -64 {
	case 0, 24, 56:
		goto M
	case 1, 8, 26, 33, 40:
		goto N
	default:
	case 3, 9, 35, 41:
		goto O
	case 5, 7, 37, 39:
		goto P
	case 10, 16:
		goto Q
	case 12, 19, 44, 51:
		goto n
	case 14, 22, 46, 54:
		goto R
	case 17, 49:
		goto o
	case 36, 38:
		goto p
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn4529(m, 8732904, c)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
q:
	s = a8
	a1 = x
	goto g
D:
	q = int32(*(*int8)(unsafe.Add(b, uint32(C+V))))
	a8 = 1
	a9 = 2
	aw = 62
	W = C + a8
	if uint32(B) <= uint32(W) {
		goto S
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(W+V))))
	switch cI - 60 {
	case 0:
		goto T
	default:
		x = W
		v = 1
		X = a9
		E = aw
	case 2:
		goto U
	}
h:
	if uint32(B) <= uint32(x) {
		goto q
	}
	bb = x + V
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if bc == 42 {
		goto V
	}
	if 9 < uint32((bc-48)&255) {
		goto q
	}
	ax = bb
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = ax + 1
	ay = int32(*(*int8)(unsafe.Add(b, uint32(ax))))
	bd = ay & 255
	if base.B2i32(bd == 32)|base.B2i32(4294967290 < uint32(ay-14)) != 0 {
		ax = Y
		goto W
	}
	be = 1
	switch bd - 43 {
	case 0:
		bf = be
		goto r
	default:
	case 2:
		goto X
	}
	bg = Y - 1
	bh = ay
	bi = be
Y:
	bj = 0
	bk = bh - 48
	if uint32(bk) <= 9 {
		goto Z
	}
	aA = bj
aa:
	if bi != 0 {
		goto ab
	}
	bq = aA
ac:
	Z = x
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = Z + 1
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(Z+V))))
	if 9 < uint32((cL-48)&255) {
		goto ae
	}
	if uint32(Z) < uint32(B) {
		Z = br
		goto ad
	}
ae:
	s = bq
	a1 = br - 1
	goto g
S:
	x = W
	v = 1
	X = a9
	E = aw
	goto h
U:
	x = C + 2
	v = 0
	X = 1
	E = aw
	goto h
T:
	ba = 0
	x = C + 2
	v = ba
	X = ba
	E = 60
	goto h
V:
	s = -1
	a1 = x + 1
	goto g
r:
	cJ = int32(*(*int8)(unsafe.Add(b, uint32(Y))))
	bg = Y
	bh = cJ
	bi = bf
	goto Y
X:
	bf = 0
	goto r
Z:
	az = bg + 1
	bl = bk
	bm = bj
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = 10
	bo = bm*bn - bl
	cK = int32(*(*int8)(unsafe.Add(b, uint32(az))))
	bp = cK - 48
	if uint32(bp) < uint32(bn) {
		az = az + 1
		bl = bp
		bm = bo
		goto af
	}
	aA = bo
	goto aa
ab:
	bq = 0 - aA
	goto ac
E:
	*(*int32)(unsafe.Add(b, uint32(c)+320)) = t - n
	m.StepsLeft = a - 1
	Fn24281(m, 0, 2, 8770397, c+320)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto F
H:
	h = *(*int32)(unsafe.Add(b, uint32(aC)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(aa+f))))
	switch y + -64 {
	case 0:
		goto ag
	case 1, 3, 26, 33, 35, 56:
		goto ah
	default:
		r = o
	case 5, 36, 37:
		goto ai
	case 7, 38, 39:
		goto aj
	case 8, 40:
		goto ak
	case 9, 41:
		goto al
	case 12, 14, 22, 44:
		goto am
	case 19, 46, 51, 54:
		goto an
	case 24:
		goto ao
	}
d:
	if r < L {
		goto ap
	}
	bC = r
aq:
	o = r
	aC = aC + 4
	L = bC
	aa = aa + 1
	goto G
ag:
	r = h
	goto d
ao:
	bA = o - h
	if 0 <= bA {
		r = bA
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+304)) = 88
	bB = 0
	m.StepsLeft = a - 1
	Fn24281(m, bB, 2, 8650679, c+304)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	r = bB
	goto d
ai:
	bz = 0
	if base.B2i32(bz <= h)&base.B2i32(uint32(h) <= uint32(int32(uint32(o^2147483640)>>3))) == bz {
		goto ar
	}
	r = h<<3 + o
	goto d
aj:
	by = 0
	if base.B2i32(by <= h)&base.B2i32(uint32(h) <= uint32(int32(uint32(o^2147483644)>>2))) == by {
		goto as
	}
	r = h<<2 + o
	goto d
am:
	bx = 0
	if base.B2i32(bx <= h)&base.B2i32(uint32(h) <= uint32(int32(uint32(o^2147483644)>>2))) == bx {
		goto at
	}
	r = h<<2 + o
	goto d
al:
	bw = 0
	if base.B2i32(bw <= h)&base.B2i32(uint32(h) <= uint32(int32(uint32(o^2147483644)>>2))) == bw {
		goto au
	}
	r = h<<2 + o
	goto d
an:
	bv = 0
	if base.B2i32(bv <= h)&base.B2i32(uint32(h) <= uint32(int32(uint32(o^2147483646)>>1))) == bv {
		goto av
	}
	r = h<<1 + o
	goto d
ah:
	bu = 0
	if base.B2i32(h <= o^2147483647)&base.B2i32(bu <= h) == bu {
		goto aw
	}
	r = o + h
	goto d
ak:
	bs = base.I32_div_s(h, int32(2))
	aD = bs + (h - bs<<1)
	bt = 0
	if base.B2i32(bt <= aD)&base.B2i32(aD <= o^2147483647) != bt {
		r = o + aD
		goto d
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+192)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+192)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
aw:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+208)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+224)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
au:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+240)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+240)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
at:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+256)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+256)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+272)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+272)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
ar:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+288)) = y
	m.StepsLeft = a - 1
	Fn4529(m, 8649955, c+288)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto b
ap:
	bC = L
	goto aq
J:
	bD = 1
	O = N << 2
	d = *(*int32)(unsafe.Add(b, uint32(g+O)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f+N))))
	switch w + -64 {
	case 0:
		goto ax
	case 1, 33:
		aE = d
		goto s
	default:
		k = j
		l = i
	case 3, 35:
		goto ay
	case 5, 36, 37:
		goto az
	case 7, 38, 39:
		goto aA
	case 8, 40:
		goto aB
	case 9, 41:
		goto aC
	case 12, 44:
		goto aD
	case 14:
		aW = bD
		goto i
	case 19, 51:
		goto aE
	case 22:
		goto aF
	case 24:
		goto aG
	case 26:
		goto aH
	case 46:
		aR = bD
		goto j
	case 54:
		goto aI
	case 56:
		goto aJ
	}
c:
	j = k
	i = l
	N = N + 1
	goto I
ax:
	if d <= j {
		goto t
	}
	ck = d - j
	if ck == 0 {
		goto t
	}
	base.MemoryFill(m, j+p, int32(0), ck)
t:
	k = d
	l = i
	goto c
aG:
	ch = j - d
	ci = 0
	if ci < ch {
		goto aK
	}
	cj = ci
aL:
	k = cj
	l = i
	goto c
aJ:
	if d != 0 {
		goto aM
	}
aN:
	k = j + d
	l = i
	goto c
az:
	cd = d >> 31 & d
	S = j
	T = u + i<<4
	a0 = d - cd
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0 == 0 {
		goto aP
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(T+8))))
	if dF == 5 {
		goto aQ
	}
	m.StepsLeft = a - 1
	eB = Fn4726(m, T)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ap = eB
aR:
	if base.B2i32(w == 101) == 0 {
		goto aS
	}
aT:
	*(*float64)(unsafe.Add(b, uint32(S+p))) = ap
u:
	S = S + 8
	T = T + 16
	a0 = a0 - 1
	goto aO
aA:
	b7 = d >> 31 & d
	Q = j
	R = u + i<<4
	aZ = d - b7
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aZ == 0 {
		goto aV
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(R+8))))
	if dD == 5 {
		goto aW
	}
	m.StepsLeft = a - 1
	ez = Fn4726(m, R)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cq = ez
aX:
	a3 = base.F32_demote_f64(cq)
	if base.B2i32(w == 103) == 0 {
		goto aY
	}
aZ:
	*(*float32)(unsafe.Add(b, uint32(Q+p))) = a3
v:
	Q = Q + 4
	R = R + 16
	aZ = aZ - 1
	goto aU
i:
	b6 = d >> 31 & d
	al = j
	aX = d - b6
	aY = u + i<<4
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aX == 0 {
		goto a1
	}
	m.StepsLeft = a - 1
	Fn2929(m, aY, 4, aW, al+p)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	al = al + 4
	aX = aX - 1
	aY = aY + 16
	goto a0
aD:
	b4 = *(*int32)(unsafe.Add(b, uint32(O+e)))
	if b4 != 2 {
		goto a2
	}
	b5 = 0
a3:
	aW = b5
	goto i
aF:
	aW = 0
	goto i
aC:
	b3 = d >> 31 & d
	ak = j
	aU = d - b3
	aV = u + i<<4
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aU == 0 {
		goto a5
	}
	m.StepsLeft = a - 1
	Fn2929(m, aV, 4, 0, ak+p)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ak = ak + 4
	aU = aU - 1
	aV = aV + 16
	goto a4
j:
	b2 = d >> 31 & d
	aj = j
	aS = d - b2
	aT = u + i<<4
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aS == 0 {
		goto a7
	}
	m.StepsLeft = a - 1
	Fn2929(m, aT, 2, aR, aj+p)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aj = aj + 2
	aS = aS - 1
	aT = aT + 16
	goto a6
aE:
	b0 = *(*int32)(unsafe.Add(b, uint32(O+e)))
	if b0 != 2 {
		goto a8
	}
	b1 = 0
a9:
	aR = b1
	goto j
aI:
	aR = 0
	goto j
ay:
	bY = d >> 31 & d
	ai = j
	aP = d - bY
	aQ = u + i<<4
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aP == 0 {
		goto bb
	}
	m.StepsLeft = a - 1
	Fn2929(m, aQ, 1, 0, ai+p)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bZ = 1
	ai = ai + bZ
	aP = aP - bZ
	aQ = aQ + 16
	goto ba
aB:
	aI = u + i<<4
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+8)))
	if dn == 6 {
		goto bc
	}
	m.StepsLeft = a - 1
	bM = Fn4727(m, aI)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ae = bM
	H = bM
bd:
	bN = base.I32_extend8_s(w)
	dq = *(*int32)(unsafe.Add(b, uint32(ae)+12))
	if uint32(dq) < uint32(d) {
		goto be
	}
	bO = d
bf:
	if w != 104 {
		goto bg
	}
	bP = 0
bh:
	aJ = 1
	af = i + aJ
	aK = ae + 16
	aL = bP
	aM = bO
	P = j - aJ
	bQ = aJ
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < aM {
		goto bj
	}
	ah = P + 1
	if H == 0 {
		k = ah
		l = af
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(H)+4)))
	if dw&64 != 0 {
		k = ah
		l = af
		goto c
	}
	dx = *(*int32)(unsafe.Add(b, uint32(H)))
	bX = dx - 1
	*(*int32)(unsafe.Add(b, uint32(H))) = bX
	if bX != 0 {
		k = ah
		l = af
		goto c
	}
	m.StepsLeft = a - 1
	Fn4986(m, H)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	k = ah
	l = af
	goto c
s:
	aF = u + i<<4
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(aF)+8)))
	if dh == 6 {
		goto bk
	}
	m.StepsLeft = a - 1
	bG = Fn4727(m, aF)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	G = bG
	aG = bG
bl:
	bH = j + p
	if d != 0 {
		goto bm
	}
bn:
	bK = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if uint32(bK) < uint32(aE) {
		goto bo
	}
	aH = aE
bp:
	if aH != 0 {
		goto bq
	}
br:
	ac = i + 1
	ad = j + d
	if G == 0 {
		k = ad
		l = ac
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(G)+4)))
	if dk&64 != 0 {
		k = ad
		l = ac
		goto c
	}
	dl = *(*int32)(unsafe.Add(b, uint32(G)))
	bL = dl - 1
	*(*int32)(unsafe.Add(b, uint32(G))) = bL
	if bL != 0 {
		k = ad
		l = ac
		goto c
	}
	m.StepsLeft = a - 1
	Fn4986(m, G)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	k = ad
	l = ac
	goto c
aH:
	bE = 1
	if d <= bE {
		goto bs
	}
	bF = d
bt:
	aE = bF - 1
	goto s
bs:
	bF = bE
	goto bt
bk:
	di = *(*int32)(unsafe.Add(b, uint32(aF)))
	G = 0
	aG = di
	goto bl
bm:
	if w != 90 {
		goto bu
	}
	bI = 0
bv:
	if w != 97 {
		goto bw
	}
	bJ = 0
bx:
	base.MemoryFill(m, bH, bJ, d)
	goto bn
bu:
	bI = 32
	goto bv
bw:
	bJ = bI
	goto bx
bo:
	aH = bK
	goto bp
bq:
	base.MemoryCopy(m, bH, aG+16, aH)
	goto br
bc:
	do = *(*int32)(unsafe.Add(b, uint32(aI)))
	ae = do
	H = 0
	goto bd
be:
	*(*int32)(unsafe.Add(b, uint32(c)+176)) = bN
	m.StepsLeft = a - 1
	Fn24281(m, 0, 2, 8650520, c+176)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(b, uint32(ae)+12))
	bO = ds
	goto bf
bg:
	bP = 4
	goto bh
bj:
	I = int32(*(*int8)(unsafe.Add(b, uint32(aK))))
	bR = I - 48
	if uint32(bR&255) < 10 {
		ag = bR
		goto k
	}
	if uint32((I-65)&255) <= 5 {
		goto by
	}
	if uint32((I-97)&255) <= 5 {
		goto bz
	}
	*(*int32)(unsafe.Add(b, uint32(c)+164)) = I
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = bN
	bS = 0
	m.StepsLeft = a - 1
	Fn24281(m, bS, 2, 8807434, c+160)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ag = bS
k:
	if bQ == 0 {
		goto bA
	}
	aN = 0
	bT = P + 1
	*(*uint8)(unsafe.Add(b, uint32(p+bT))) = uint8(aN)
	aO = bT
	bU = aN
	bV = aN
bB:
	bW = 1
	dv = int32(int64(bV) | int64(ag<<(uint(aL)%32)))
	*(*uint8)(unsafe.Add(b, uint32(aO+p))) = uint8(dv)
	aK = aK + bW
	aL = aL ^ 4
	aM = aM - bW
	P = aO
	bQ = bU
	goto bi
by:
	ag = I - 55
	goto k
bz:
	ag = I - 87
	goto k
bA:
	du = int32(*(*uint8)(unsafe.Add(b, uint32(P+p))))
	aO = P
	bU = 1
	bV = du
	goto bB
bb:
	k = ai
	l = i + d - bY
	goto c
a8:
	b1 = b0
	goto a9
a7:
	k = aj
	l = i + d - b2
	goto c
a5:
	k = ak
	l = i + d - b3
	goto c
a2:
	b5 = b4
	goto a3
a1:
	k = al
	l = i + d - b6
	goto c
aV:
	k = Q
	l = i + d - b7
	goto c
aW:
	ey = *(*float64)(unsafe.Add(b, uint32(R)))
	cq = ey
	goto aX
bC:
	b9 = Q + p
	ca = 0
	if base.B2i32(base.B2i32(w == 71) == ca)&base.B2i32(b8 != 1) == ca {
		goto bD
	}
	*(*float32)(unsafe.Add(b, uint32(b9))) = a3
	goto v
aY:
	b8 = *(*int32)(unsafe.Add(b, uint32(O+e)))
	if b8 != 0 {
		goto bC
	}
	goto aZ
bD:
	cb = base.I32_reinterpret_f32(a3)
	cc = 16711935
	*(*int32)(unsafe.Add(b, uint32(b9))) = base.I32_rotr(cb&cc, int32(8)) | base.I32_rotr(cb, int32(24))&cc
	goto v
aP:
	k = S
	l = i + d - cd
	goto c
aQ:
	eA = *(*float64)(unsafe.Add(b, uint32(T)))
	ap = eA
	goto aR
bE:
	cf = S + p
	cg = 0
	if base.B2i32(base.B2i32(w == 69) == cg)&base.B2i32(ce != 1) == cg {
		goto bF
	}
	*(*float64)(unsafe.Add(b, uint32(cf))) = ap
	goto u
aS:
	ce = *(*int32)(unsafe.Add(b, uint32(O+e)))
	if ce != 0 {
		goto bE
	}
	goto aT
bF:
	z = base.I64_reinterpret_f64(ap)
	cr = 56
	cs = 65280
	ct = 40
	cu = 16711680
	cv = 24
	cw = 4278190080
	cx = 8
	*(*int64)(unsafe.Add(b, uint32(cf))) = z<<(uint(cr)%64) | z&cs<<(uint(ct)%64) | (z&cu<<(uint(cv)%64) | z&cw<<(uint(cx)%64)) | (int64(uint64(z)>>(uint(cx)%64))&cw | int64(uint64(z)>>(uint(cv)%64))&cu | (int64(uint64(z)>>(uint(ct)%64))&cs | int64(uint64(z)>>(uint(cr)%64))))
	goto u
aM:
	base.MemoryFill(m, j+p, int32(0), d)
	goto aN
aK:
	cj = ch
	goto aL
e:
	*(*uint8)(unsafe.Add(b, uint32(f+D))) = uint8(q)
	cp = D << 2
	*(*int32)(unsafe.Add(b, uint32(g+cp))) = J
	*(*int32)(unsafe.Add(b, uint32(cp+e))) = X
	n = K
	C = a1
	D = D + 1
	goto C
f:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = q
	m.StepsLeft = a - 1
	Fn4529(m, 8472059, c+96)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
p:
	if s < 0 {
		goto bG
	}
	ao = s
bH:
	if ao^2147483647 < n {
		goto f
	}
	co = ao + n
	if co <= t {
		J = ao
		K = co
		goto e
	}
	goto f
P:
	if v != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+148)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = E
	m.StepsLeft = a - 1
	Fn4529(m, 8478511, c+144)
	b = m.M
	a = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
O:
	if v == 0 {
		goto bI
	}
	if s < 0 {
		goto bJ
	}
	an = s
bK:
	if an^2147483647 < n {
		goto f
	}
	cn = an + n
	if t < cn {
		goto f
	}
	J = an
	K = cn
	goto e
n:
	if s < 0 {
		goto bL
	}
	am = s
bM:
	if am^2147483647 < n {
		goto f
	}
	cm = am + n
	if cm <= t {
		J = am
		K = cm
		goto e
	}
	goto f
R:
	if v != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = E
	m.StepsLeft = a - 1
	Fn4529(m, 8478511, c+112)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4529(m, 8860393, 0)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
Q:
	if v != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = E
	m.StepsLeft = a - 1
	Fn4529(m, 8478511, c+80)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
N:
	if v == 0 {
		goto bN
	}
	if t <= n {
		goto bO
	}
	if s < 0 {
		goto bP
	}
	cl = s
bQ:
	J = cl
	K = n + 1
	goto e
M:
	if v == 0 {
		goto bR
	}
	if 0 <= s {
		J = s
		K = n
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = q
	m.StepsLeft = a - 1
	Fn24281(m, 0, 2, 8772960, c+16)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	J = 1
	K = n
	goto e
bR:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = q
	m.StepsLeft = a - 1
	Fn4529(m, 9012567, c+32)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
bN:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = q
	m.StepsLeft = a - 1
	Fn4529(m, 9012567, c - -64)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
bO:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = q
	m.StepsLeft = a - 1
	Fn4529(m, 8472452, c+48)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
bP:
	a2 = u + n<<4
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(a2)+8)))
	if dY == 6 {
		goto w
	}
	m.StepsLeft = a - 1
	dZ = Fn4723(m, a2)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
w:
	d4 = *(*int32)(unsafe.Add(b, uint32(a2)))
	d5 = *(*int32)(unsafe.Add(b, uint32(d4)+12))
	cl = d5 + base.B2i32(q == 90)
	goto bQ
bL:
	am = t - n
	goto bM
bI:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = q
	m.StepsLeft = a - 1
	Fn4529(m, 9012567, c+128)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
bJ:
	an = t - n
	goto bK
bG:
	ao = t - n
	goto bH
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, gK, c, i, e, gL, gM, gN, db, gO, bo, gP, gQ, G, gR, bp int32
	var gS, gT, dc, gU, dd, gV, gW, gX, de, df, bq, br, f, dg, bs, dh int32
	var H, di, dj, aD, ad, gY, u, dk, gZ, g0, g1, aE, g2, g3, aF, g4 int32
	var bt, dl, bu, dm, dn, g5, g6, aG, do, bv, ae, bw, g7, g8, g9, ha int32
	var dp, bx, dq, dr, hb, hc, aH, hd, he, hf, hg, by, bz, af, bA, bB int32
	var aI, ag, hh, ds, k, ah, bC, aJ, dt, du, s, I, aK, dv, dw, dx int32
	var hi, dy, hj, dz, aL, hk, aM, bD, dA, bE, bF, bG, bH, w, F, ai int32
	var J, aj, K, dB, aN, hl, hm, dC, dD, D, bI, ak, hn, dE, bJ, dF int32
	var ho, bK, hp, dG, dH, hq, dI, hr, bL, hs, dJ, ht, bM, hu, dK, hv int32
	var hw, bN, al, L, dL, dM, dN, dO, dP, bO, bP, bQ, hx, bR, bS, aO int32
	var bT, am, aP, z, bU, dQ, bV, dR, dS, hy, dT, hz, hA, an, aQ, dU int32
	var hB, S, bW, T, ao, U, dV, hC, hD, dW, hE, dX, hF, hG, dY, dZ int32
	var hH, d0, hI, hJ, hK, d1, hL, d2, hM, hN, N, d3, d4, V, d5, d6 int32
	var d7, d8, d9, ea, hO, eb, hP, hQ, ec, ap, ed, O, ee, hR, ef, aR int32
	var eg, eh, W, ei, ej, ek, el, em, en, hS, eo, hT, hU, ep, aq, eq int32
	var aS, hV, hW, bX, P, aT, C, er, hX, bY, bZ, hY, b0, b1, es, et int32
	var v, ar, eu, ev, b2, aU, b3, b4, ew, ex, b5, ey, ez, eA, eB, eC int32
	var eD, hZ, eE, eF, eG, b6, aV, b7, b8, eH, eI, b9, eJ, eK, eL, eM int32
	var eN, eO, h0, eP, eQ, ca, aW, cb, cc, eR, eS, cd, eT, eU, eV, eW int32
	var eX, eY, h1, eZ, e0, e1, h2, e2, ce, h3, cf, e3, as, e4, cg, e5 int32
	var e6, h4, at, e7, e8, h5, h6, A, h7, e9, h8, fa, h9, ia, fb, ch int32
	var fc, fd, ci, cj, ck, aX, fe, cl, cm, ff, ib, fg, ic, id, ie, fh int32
	var ig, aY, fi, ih, E, ii, ij, ik, au, il, im, in, fj, fk, fl, aZ int32
	var io, av, a0, a1, ip, iq, fm, fn, fo, ir, is, it, iu, iv, cn, fp int32
	var iw, ix, fq, iy, aw, a2, fr, co, iz, cp, fs, cq, cr, iA, ft, iB int32
	var fu, ax, cs, iC, Q, iD, fv, fw, iE, fx, ct, iF, cu, fy, X, fz int32
	var cv, fA, fB, iG, ay, fC, fD, iH, iI, iJ, iK, B, iL, iM, iN, x int32
	var y, iO, iP, a3, fE, fF, fG, a4, cw, cx, iQ, fH, iR, iS, iT, iU int32
	var a5, fI, Y, fJ, iV, fK, fL, Z, fM, fN, cy, cz, cA, iW, cB, iX int32
	var fO, aa, fP, iY, fQ, fR, a6, fS, fT, fU, a7, cC, cD, iZ, cE, i0 int32
	var i1, ab, i2, i3, i4, i5, fV, i6, i7, a8, i8, i9, fW, ja, jb, fX int32
	var jc, fY, jd, je, jf, a9, jg, jh, cF, cG, ji, jj, jk, jl, fZ, jm int32
	var jn, jo, f0, jp, jq, jr, f1, f2, js, f3, cH, jt, cI, f4, t, f5 int32
	var cJ, f6, f7, ju, az, f8, f9, jv, jw, ga, gb, jx, R, gc, jy, jz int32
	var jA, gd, jB, ge, gf, jC, gg, cK, gh, gi, jD, aA, gj, gk, jE, jF int32
	var gl, jG, cL, gm, jH, cM, gn, aB, cN, gp, cO, cP, cQ, ba, gq, cR int32
	var cS, jI, jJ, cT, gr, cU, cV, cW, bb, gs, cX, cY, jK, jL, cZ, c0 int32
	var gt, c1, c2, c3, bc, gu, c4, c5, jM, jN, gv, jO, ac, c6, bd, be int32
	var jP, jQ, jR, jS, gw, jT, bf, bg, bh, bi, bj, bk, bl, bm, bn, jU int32
	var jV, gx, jW, l, p, n, g, h, q, j, o, r, jX, jY, jZ, j0 int32
	var gy, gz, c7, gA, gB, j1, j2, c8, j3, j4, gC, j5, gD, j6, j7, j8 int32
	var gE, j9, aC, gF, gG, gH, gI, ka, kb, kc, kd, ke, kf, kg, gJ, kh int32
	var ki, kj, kk, kl, c9, da int32
	_, _, _, _, _, _, _, _, _ = hn, iR, iX, i0, je, jn, j6, kb, kf
	d = 0
	gK = m.G0
	c = gK + -64
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	e = Fn6661(m)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if e == 0 {
		goto ap
	}
	m.StepsLeft = a - 1
	bo = Fn6311(m, 8449433)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = bo
	if bo == 0 {
		l = l0
		p = l1
		n = l2
		g = c
		h = d
		q = e
		j = d
		o = d
		r = i
		goto b
	}
	if l0 == 0 {
		bp = d
		goto p
	}
	gQ = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if gQ == 0 {
		goto aq
	}
ar:
	bp = 1
p:
	if bp == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dd = Fn6792(m, l0, bo)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if dd != 0 {
		goto at
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gw = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 103, gw, gw)
	b = m.M
	a = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	l = l0
	p = l1
	n = l2
	g = c
	h = d
	q = e
	j = d
	o = d
	r = i
b:
	m.StepsLeft = a - 1
	Fn6662(m, q)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(b, uint32(g)+44))
	m.StepsLeft = a - 1
	Fn11763(m, jY, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if h == 0 {
		goto au
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(h)))
	gy = j0
av:
	if 0 < gy {
		goto aw
	}
ax:
	m.StepsLeft = a - 1
	Fn6265(m, h)
	b = m.M
	a = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if n != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = o
	gD = g + 48
	m.StepsLeft = a - 1
	j6 = Fn6364(m, gD, 13, 8751397, g+16)
	b = m.M
	a = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = 9030151
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = gD
	m.StepsLeft = a - 1
	Fn11753(m, 2, g)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if gE != r {
		goto aA
	}
aB:
	if j == 0 {
		goto aC
	}
	gJ = 0
	kh = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	Fn11763(m, kh, 9076941, gJ)
	b = m.M
	a = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	Fn11763(m, kj, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, j, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	c9 = gJ
	da = g
q:
	m.G0 = da - -64
	m.StepsLeft = a
	return c9
a:
	m.StepsLeft = a
	return 0
ap:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	db = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524295, db, db)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	l = l0
	p = l1
	n = l2
	g = c
	h = d
	q = e
	j = d
	o = d
	r = i
	goto b
aq:
	m.StepsLeft = a - 1
	G = Fn6249(m, 3156, 3157)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if G != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = G
	if G == 0 {
		bp = d
		goto p
	}
	goto ar
aD:
	*(*int32)(unsafe.Add(b, uint32(G)+24)) = 3161
	*(*int32)(unsafe.Add(b, uint32(G)+20)) = 3160
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = 3158
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = 3159
	goto aE
as:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dc = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524302, dc, dc)
	b = m.M
	a = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	l = l0
	p = l1
	n = l2
	g = c
	h = d
	q = e
	j = d
	o = d
	r = i
	goto b
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	gx = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524295, gx, gx)
	b = m.M
	a = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	l = bf
	p = bg
	n = bh
	g = bi
	h = bj
	q = bk
	j = bl
	o = bm
	r = bn
	goto b
at:
	m.StepsLeft = a - 1
	gW = Fn6663(m, e, 512)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		bf = l0
		bg = l1
		bh = l2
		bi = c
		bj = d
		bk = e
		bl = d
		bm = d
		bn = i
		goto e
	}
	de = l0 + 12
	df = l0 + 16
	bq = l1
	br = 1
	f = d
	dg = dd
	bs = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dh = 0
	H = bq
	di = br
	dj = dh
	aD = dh
	ad = bs
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gY = *(*int32)(unsafe.Add(b, uint32(e)+4))
	u = gY + aD
	dk = 0
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(dk)
	if H == dk {
		goto s
	}
	m.StepsLeft = a - 1
	gZ = Fn6347(m, H, u, 511)
	b = m.M
	a = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if 0 <= gZ {
		goto s
	}
	l = l0
	p = H
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = ad
	r = i
	goto b
aG:
	bf = l0
	bg = k
	bh = l2
	bi = c
	bj = f
	bk = e
	bl = d
	bm = bd
	bn = i
	goto e
s:
	g1 = 0
	*(*uint8)(unsafe.Add(b, uint32(u)+511)) = uint8(g1)
	m.StepsLeft = a - 1
	aE = Fn24556(m, u)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(2 < aE)&di != 0 {
		goto aH
	}
	bt = aE
aI:
	dl = base.B2i32(bt != 0)
	if (dj|dl)&1 != 0 {
		by = H
		bz = dl
		af = bt
		goto t
	}
	bu = 0
	if f == bu {
		aG = bu
		goto u
	}
	dm = *(*int32)(unsafe.Add(b, uint32(f)))
	if dm == 0 {
		aG = bu
		goto u
	}
	dn = dm - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = dn
	g5 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g6 = *(*int32)(unsafe.Add(b, uint32(g5+dn<<2)))
	aG = g6
u:
	if aG != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = a - 1
	Fn6662(m, e)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn11763(m, he, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6265(m, f)
	b = m.M
	a = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	c9 = 1
	da = c
	goto q
l:
	dt = 0
	if base.B2i32(bC == dt)|base.B2i32(ah != aJ) == dt {
		goto aL
	}
	du = 0
	*(*uint8)(unsafe.Add(b, uint32(ah+u))) = uint8(du)
	s = ad + 1
	I = *(*int32)(unsafe.Add(b, uint32(e)+4))
	aK = ah + aD
	if aK <= du {
		goto f
	}
	dv = aK + I
	dw = int32(*(*int8)(unsafe.Add(b, uint32(dv-1))))
	if dw < 0 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	hi = int32(*(*uint8)(unsafe.Add(b, uint32(dx+dw<<1))))
	if hi&32 == 0 {
		goto f
	}
	if aK == 1 {
		goto v
	}
	dy = int32(*(*int8)(unsafe.Add(b, uint32(dv-2))))
	if dy < 0 {
		goto v
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(dx+dy<<1))))
	if hj&32 != 0 {
		goto f
	}
v:
	dz = 1
	c6 = dz
	bd = s
	be = aK - dz
w:
	m.StepsLeft = a - 1
	jP = Fn6663(m, e, be+512)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP != 0 {
		H = k
		di = 0
		dj = c6
		aD = be
		ad = bd
		goto aF
	}
	goto aG
x:
	ag = aI
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hh = int32(*(*uint8)(unsafe.Add(b, uint32(ag+(u-1)))))
	switch hh - 10 {
	case 0, 3:
		goto aN
	default:
		k = bA
		ah = ag
		bC = bB
		aJ = aI
		goto l
	}
aH:
	g2 = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	g3 = int32(*(*uint8)(unsafe.Add(b, uint32(u+2))))
	if g2^48111|(g3^191) != 0 {
		bA = H
		bB = 1
		aI = aE
		goto x
	}
	aF = aE - 3
	if aF != 0 {
		goto aO
	}
aP:
	g4 = 0
	*(*uint8)(unsafe.Add(b, uint32(aF+u))) = uint8(g4)
	bt = aF
	goto aI
aO:
	base.MemoryCopy(m, u, u+3, aF)
	goto aP
t:
	if af <= 0 {
		k = by
		ah = af
		bC = bz
		aJ = af
		goto l
	}
	bA = by
	bB = bz
	aI = af
	goto x
aJ:
	bv = H
	bw = aG
	do = bv
	ae = bw
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6334(m, do)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g8 = Fn6347(m, ae, u, 511)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 < 0 {
		goto aR
	}
	ha = 0
	*(*uint8)(unsafe.Add(b, uint32(u)+511)) = uint8(ha)
	m.StepsLeft = a - 1
	dp = Fn24556(m, u)
	b = m.M
	a = m.StepsLeft
	if dp != 0 {
		goto aS
	}
	bx = 0
	if f == bx {
		aH = bx
		goto y
	}
	dq = *(*int32)(unsafe.Add(b, uint32(f)))
	if dq == 0 {
		aH = bx
		goto y
	}
	dr = dq - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = dr
	hb = *(*int32)(unsafe.Add(b, uint32(f)+4))
	hc = *(*int32)(unsafe.Add(b, uint32(hb+dr<<2)))
	aH = hc
y:
	if aH != 0 {
		bv = ae
		bw = aH
		do = bv
		ae = bw
		goto aQ
	}
	goto aK
aR:
	l = l0
	p = ae
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = ad
	r = i
	goto b
aS:
	by = ae
	bz = 1
	af = dp
	goto t
aT:
	k = bA
	ah = 0
	bC = bB
	aJ = aI
	goto l
aN:
	ds = 1
	if ds < ag {
		ag = ag - ds
		goto aM
	}
	goto aT
aL:
	c6 = 1
	bd = ad
	be = aJ + aD
	goto w
f:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	if aL < 0 {
		bG = I
		bH = aL
		goto z
	}
	hk = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aM = I
	bD = aL
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dA = int32(*(*uint16)(unsafe.Add(b, uint32(hk+bD&255<<1))))
	if dA&2048 != 0 {
		dK = aM
		goto A
	}
	if dA&16 == 0 {
		bG = aM
		bH = bD
		goto z
	}
	bE = aM + 1
	bF = int32(*(*int8)(unsafe.Add(b, uint32(bE))))
	if 0 <= bF {
		aM = bE
		bD = bF
		goto aU
	}
	bG = bE
	bH = bF
z:
	w = bG
	F = bH
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= base.I32_extend8_s(F) {
		goto aV
	}
aW:
	dJ = w + 1
	ht = int32(*(*uint8)(unsafe.Add(b, uint32(dJ))))
	w = dJ
	F = ht
	goto d
B:
	if base.I32_extend8_s(bN) < 0 {
		N = I
		goto C
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	L = I + 1
	dL = bN
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dM = dL & 255
	dN = int32(*(*uint16)(unsafe.Add(b, uint32(al+dM<<1))))
	if dN&24 != 16 {
		goto aY
	}
	dO = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	dP = L + 1
	if 0 <= dO {
		L = dP
		dL = dO
		goto aX
	}
	N = dP - 1
C:
	d3 = int32(*(*int8)(unsafe.Add(b, uint32(N))))
	if d3 < 0 {
		O = N
		goto D
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	V = N
	d5 = d3
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = d4 + d5&255<<1
	d7 = int32(*(*uint16)(unsafe.Add(b, uint32(d6))))
	if d7&32 != 0 {
		goto a0
	}
	hP = int32(*(*uint16)(unsafe.Add(b, uint32(d6))))
	if hP&775 == 0 {
		goto a1
	}
a2:
	ap = V + 1
E:
	ed = int32(*(*int8)(unsafe.Add(b, uint32(ap))))
	if 0 <= ed {
		V = ap
		d5 = ed
		goto aZ
	}
	O = ap
D:
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ee != 58 {
		goto F
	}
	hR = int32(*(*uint8)(unsafe.Add(b, uint32(O)+1)))
	if hR != 58 {
		goto F
	}
	ef = 0
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(ef)
	aR = O + 2
	eg = int32(*(*int8)(unsafe.Add(b, uint32(aR))))
	if eg < ef {
		aS = aR
		goto G
	}
	eh = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	W = aR
	ei = eg
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ej = eh + ei&255<<1
	ek = int32(*(*uint16)(unsafe.Add(b, uint32(ej))))
	if ek&32 != 0 {
		goto a4
	}
	hT = int32(*(*uint16)(unsafe.Add(b, uint32(ej))))
	if hT&775 == 0 {
		goto a5
	}
a6:
	aq = W + 1
H:
	eq = int32(*(*int8)(unsafe.Add(b, uint32(aq))))
	if 0 <= eq {
		W = aq
		ei = eq
		goto a3
	}
	aS = aq
G:
	hV = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	bX = hV
	P = N
	aT = aS
	C = aR
a7:
	er = 0
	if er <= base.I32_extend8_s(bX) {
		goto a8
	}
	v = aT
	ar = er
a9:
	eu = 8817129
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if ev == 0 {
		goto ba
	}
	b2 = C + 1
	aU = eu
	b3 = 6
	b4 = ev
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ew = 0
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if base.B2i32(b3 == ew)|(base.B2i32(b4 != ex)|base.B2i32(ex == ew)) != 0 {
		eA = aU
		eB = b4
		goto bc
	}
	b5 = 1
	ey = aU + b5
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if ez != 0 {
		b2 = b2 + b5
		aU = ey
		b3 = b3 - b5
		b4 = ez
		goto bb
	}
	eA = ey
	eB = 0
bc:
	eC = eA
	eD = eB
bd:
	hZ = int32(*(*uint8)(unsafe.Add(b, uint32(eC))))
	if eD-hZ == 0 {
		goto be
	}
	eP = 8719572
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if eQ == 0 {
		goto bf
	}
	ca = C + 1
	aW = eP
	cb = 7
	cc = eQ
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eR = 0
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if base.B2i32(cb == eR)|(base.B2i32(cc != eS)|base.B2i32(eS == eR)) != 0 {
		eV = aW
		eW = cc
		goto bh
	}
	cd = 1
	eT = aW + cd
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(ca))))
	if eU != 0 {
		ca = ca + cd
		aW = eT
		cb = cb - cd
		cc = eU
		goto bg
	}
	eV = eT
	eW = 0
bh:
	eX = eV
	eY = eW
bi:
	h1 = int32(*(*uint8)(unsafe.Add(b, uint32(eX))))
	if eY-h1 != 0 {
		goto bj
	}
	if (ar^1)&base.B2i32(v == C+8) != 0 {
		goto g
	}
bk:
	aw = 0
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aw
	a2 = 8892374
	m.StepsLeft = a - 1
	Fn24381(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fr = Fn24548(m, a2, 61)
	b = m.M
	a = m.StepsLeft
	if a2 == fr {
		goto bl
	}
	co = fr - a2
	iz = int32(*(*uint8)(unsafe.Add(b, uint32(co)+uint32(_consts[10]))))
	if iz != 0 {
		ax = aw
		goto h
	}
	cp = *(*int32)(unsafe.Add(b, _consts[11]))
	if cp == 0 {
		ax = aw
		goto h
	}
	fs = *(*int32)(unsafe.Add(b, uint32(cp)))
	if fs == 0 {
		ax = aw
		goto h
	}
	cq = fs
	cr = cp + 4
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	iA = Fn24558(m, a2, cq, co)
	b = m.M
	a = m.StepsLeft
	if iA == 0 {
		goto bn
	}
bo:
	fu = *(*int32)(unsafe.Add(b, uint32(cr)))
	if fu != 0 {
		cq = fu
		cr = cr + 4
		goto bm
	}
	ax = aw
h:
	cs = ax
bp:
	if cs == 0 {
		goto bq
	}
	Q = cs
br:
	iD = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if iD != 61 {
		goto bs
	}
	fv = v + 1
	fw = int32(*(*int8)(unsafe.Add(b, uint32(v)+1)))
	if fw < 0 {
		X = fv
		goto m
	}
	iE = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	fx = fw
	ct = fv
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iF = int32(*(*uint16)(unsafe.Add(b, uint32(iE+fx&255<<1))))
	if iF&24 != 16 {
		X = ct
		goto m
	}
	cu = ct + 1
	fy = int32(*(*int8)(unsafe.Add(b, uint32(cu))))
	if 0 <= fy {
		fx = fy
		ct = cu
		goto bt
	}
	X = cu
m:
	fz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cv = X - 1
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fA = cv + 1
	fB = int32(*(*int8)(unsafe.Add(b, uint32(fA))))
	if fB < 0 {
		goto I
	}
	iG = int32(*(*uint8)(unsafe.Add(b, uint32(fz+fB<<1))))
	if iG&8 == 0 {
		goto I
	}
	ay = cv
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ay) < uint32(X) {
		goto J
	}
	fC = int32(*(*int8)(unsafe.Add(b, uint32(ay))))
	if fC < 0 {
		goto J
	}
	fD = 1
	iH = int32(*(*uint8)(unsafe.Add(b, uint32(fz+fC<<(uint(fD)%32)))))
	if iH&16 != 0 {
		ay = ay - fD
		goto bv
	}
J:
	iI = 0
	*(*uint8)(unsafe.Add(b, uint32(ay+1))) = uint8(iI)
	m.StepsLeft = a - 1
	iJ = Fn6809(m, l0, P, c+48, X)
	b = m.M
	a = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if iJ != 0 {
		goto bw
	}
	f0 = f
bx:
	l = l0
	p = k
	n = l2
	g = c
	h = f0
	q = e
	j = d
	o = s
	r = i
	goto b
A:
	hv = 0
	*(*uint8)(unsafe.Add(b, uint32(dK))) = uint8(hv)
	hw = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bN = hw
	goto B
K:
	hu = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	w = bM
	F = hu
	goto d
aV:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	J = F & 255
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(ai+J<<1))))
	if aj&128 != 0 {
		dK = w
		goto A
	}
	if aj&1024 != 0 {
		goto by
	}
	if aj&64 != 0 {
		goto bz
	}
	if aj&32 != 0 {
		goto bA
	}
	if aj&8 != 0 {
		bN = aL
		goto B
	}
	goto aW
by:
	K = w
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dB = K + 1
	aN = int32(*(*int8)(unsafe.Add(b, uint32(K)+1)))
	if 0 <= aN {
		goto bB
	}
bC:
	if aN&255 != J {
		K = dB
		goto L
	}
	hm = int32(*(*uint8)(unsafe.Add(b, uint32(K)+2)))
	if hm == J {
		K = K + 2
		goto L
	}
	dC = F
bD:
	if dC&255 == J {
		goto bE
	}
	dD = dB
bF:
	bM = dD
	goto K
bB:
	hl = int32(*(*uint8)(unsafe.Add(b, uint32(ai+aN<<1))))
	if hl&8 != 0 {
		dC = aN
		goto bD
	}
	goto bC
bE:
	dD = K + 2
	goto bF
bz:
	D = w
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = D + 1
	ak = int32(*(*int8)(unsafe.Add(b, uint32(D)+1)))
	if ak < 0 {
		D = bI
		goto i
	}
	hn = base.B2i32(ak&255 == J)
	if ak&255 == J {
		goto M
	}
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(ai+ak<<1))))
	if dE&8 != 0 {
		goto M
	}
	if dE&32 == 0 {
		D = bI
		goto i
	}
	bJ = D + 2
	dF = int32(*(*int8)(unsafe.Add(b, uint32(D)+2)))
	if dF < 0 {
		D = bJ
		goto i
	}
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(ai+dF<<1))))
	if ho&8 != 0 {
		bM = bJ
		goto K
	}
	D = bJ
	goto i
bG:
	if ak&255 == J {
		goto bH
	}
	bK = bI
bI:
	hp = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	w = bK
	F = hp
	goto d
M:
	goto bG
bH:
	bK = D + 2
	goto bI
bA:
	dG = int32(*(*int8)(unsafe.Add(b, uint32(w)+1)))
	if dG < 0 {
		goto bJ
	}
	dI = 1
	hr = int32(*(*uint16)(unsafe.Add(b, uint32(ai+dG<<(uint(dI)%32)))))
	if hr&8 != 0 {
		goto bK
	}
	bL = w + 2
bL:
	hs = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	w = bL
	F = hs
	goto d
bJ:
	dH = w + 2
	hq = int32(*(*uint8)(unsafe.Add(b, uint32(dH))))
	w = dH
	F = hq
	goto d
bK:
	bL = w + dI
	goto bL
c:
	c6 = ac
	bd = s
	be = 0
	goto w
aY:
	if dN&8 != 0 {
		ac = 0
		goto c
	}
	if dM != 91 {
		goto bM
	}
	bO = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	if bO < 0 {
		aO = L
		bT = bO
		goto N
	}
	bP = L
	bQ = bO
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hx = int32(*(*uint16)(unsafe.Add(b, uint32(al+bQ&255<<1))))
	if hx&24 != 16 {
		aO = bP
		bT = bQ
		goto N
	}
	bR = bP + 1
	bS = int32(*(*int8)(unsafe.Add(b, uint32(bR))))
	if 0 <= bS {
		bP = bR
		bQ = bS
		goto bN
	}
	aO = bR
	bT = bS
N:
	am = aO
	aP = bT
bO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.I32_extend8_s(aP) < 0 {
		goto bP
	}
	z = am
	bU = aP
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dQ = al + bU&255<<1
	bV = int32(*(*uint16)(unsafe.Add(b, uint32(dQ))))
	if bV&32 != 0 {
		goto bR
	}
	if bV&775 == 0 {
		goto bS
	}
bT:
	S = z + 1
O:
	bW = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	if 0 <= bW {
		z = S
		bU = bW
		goto bQ
	}
	T = S
	ao = S
	U = bW
j:
	dV = U & 255
	if dV != 0 {
		goto bU
	}
bV:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dW = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 100, dW, dW)
	b = m.M
	a = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
bM:
	N = L - 1
	goto C
bW:
	dX = 0
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(dX)
	m.StepsLeft = a - 1
	hF = Fn6809(m, l0, dX, c+44, aO)
	b = m.M
	a = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF == 0 {
		l = l0
		p = k
		n = l2
		g = c
		h = f
		q = e
		j = d
		o = s
		r = i
		goto b
	}
	dY = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	dZ = Fn6785(m, l0, dY)
	b = m.M
	a = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if dZ != 0 {
		d2 = dZ
		goto P
	}
	m.StepsLeft = a - 1
	d0 = Fn6792(m, l0, dY)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if d0 != 0 {
		d2 = d0
		goto P
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	d1 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 103, d1, d1)
	b = m.M
	a = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
bP:
	T = am
	ao = am
	U = aP
	goto j
bR:
	dR = int32(*(*int8)(unsafe.Add(b, uint32(z)+1)))
	if dR < 0 {
		goto bX
	}
	dS = 1
	hy = int32(*(*uint16)(unsafe.Add(b, uint32(al+dR<<(uint(dS)%32)))))
	if hy&8 != 0 {
		goto bY
	}
	dT = z + 2
bZ:
	S = dT
	goto O
bX:
	S = z + 2
	goto O
bY:
	dT = z + dS
	goto bZ
Q:
	hA = int32(*(*uint16)(unsafe.Add(b, uint32(dQ))))
	if hA&24 != 16 {
		goto b0
	}
	an = z + 1
b1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*int8)(unsafe.Add(b, uint32(an))))
	if aQ < 0 {
		T = an
		ao = z
		U = aQ
		goto j
	}
	dU = 1
	hB = int32(*(*uint16)(unsafe.Add(b, uint32(al+aQ<<(uint(dU)%32)))))
	if hB&24 == 16 {
		an = an + dU
		goto b1
	}
	T = an
	ao = z
	U = aQ
	goto j
bS:
	if bV&4096 == 0 {
		goto Q
	}
	hz = *(*int32)(unsafe.Add(b, uint32(de)))
	if hz == 0 {
		goto Q
	}
	goto bT
b0:
	T = z
	ao = z
	U = bU
	goto j
bU:
	if dV == 93 {
		goto bW
	}
	if am != T {
		am = T
		aP = U
		goto bO
	}
	goto bV
P:
	m.StepsLeft = a - 1
	hM = Fn6663(m, e, 512)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		bf = l0
		bg = k
		bh = l2
		bi = c
		bj = f
		bk = e
		bl = d
		bm = s
		bn = i
		goto e
	}
	bq = k
	br = 0
	dg = d2
	bs = s
	goto r
F:
	hW = *(*int32)(unsafe.Add(b, uint32(c)+44))
	bX = ee
	P = hW
	aT = O
	C = N
	goto a7
a0:
	d8 = V + 2
	d9 = int32(*(*int8)(unsafe.Add(b, uint32(V)+1)))
	if d9 < 0 {
		ap = d8
		goto E
	}
	ea = 1
	hO = int32(*(*uint16)(unsafe.Add(b, uint32(d4+d9<<(uint(ea)%32)))))
	if hO&8 != 0 {
		goto b2
	}
	eb = d8
b3:
	ap = eb
	goto E
b2:
	eb = V + ea
	goto b3
a1:
	hQ = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ec = 0
	if base.B2i32(hQ == ec)|base.B2i32(d7&4096 == ec) != 0 {
		O = V
		goto D
	}
	goto a2
a4:
	el = W + 2
	em = int32(*(*int8)(unsafe.Add(b, uint32(W)+1)))
	if em < 0 {
		aq = el
		goto H
	}
	en = 1
	hS = int32(*(*uint16)(unsafe.Add(b, uint32(eh+em<<(uint(en)%32)))))
	if hS&8 != 0 {
		goto b4
	}
	eo = el
b5:
	aq = eo
	goto H
b4:
	eo = W + en
	goto b5
a5:
	hU = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ep = 0
	if base.B2i32(hU == ep)|base.B2i32(ek&4096 == ep) != 0 {
		aS = W
		goto G
	}
	goto a6
a8:
	hX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bY = aT
	bZ = bX
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hY = int32(*(*uint16)(unsafe.Add(b, uint32(hX+bZ&255<<1))))
	if hY&24 == 16 {
		goto b7
	}
	es = bY
	et = bZ
b8:
	v = es
	ar = base.B2i32(et&255 == 61)
	goto a9
b7:
	b0 = bY + 1
	b1 = int32(*(*int8)(unsafe.Add(b, uint32(b0))))
	if 0 <= b1 {
		bY = b0
		bZ = b1
		goto b6
	}
	es = b0
	et = b1
	goto b8
k:
	f5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cJ = t - 1
b9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f6 = cJ + 1
	f7 = int32(*(*int8)(unsafe.Add(b, uint32(f6))))
	if f7 < 0 {
		goto R
	}
	ju = int32(*(*uint8)(unsafe.Add(b, uint32(f5+f7<<1))))
	if ju&8 == 0 {
		goto R
	}
	az = cJ
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(az) < uint32(t) {
		goto S
	}
	f8 = int32(*(*int8)(unsafe.Add(b, uint32(az))))
	if f8 < 0 {
		goto S
	}
	f9 = 1
	jv = int32(*(*uint8)(unsafe.Add(b, uint32(f5+f8<<(uint(f9)%32)))))
	if jv&16 != 0 {
		az = az - f9
		goto ca
	}
S:
	jw = 0
	*(*uint8)(unsafe.Add(b, uint32(az+1))) = uint8(jw)
	ga = 58
	m.StepsLeft = a - 1
	gb = Fn24548(m, t, ga)
	b = m.M
	a = m.StepsLeft
	jx = int32(*(*uint8)(unsafe.Add(b, uint32(gb))))
	if jx == ga {
		goto cb
	}
	R = 0
cc:
	gc = 0
	if base.B2i32(R == gc)|base.B2i32(t == R) == gc {
		goto cd
	}
ce:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	gd = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 122, gd, gd)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
T:
	f1 = v + 1
	f2 = int32(*(*int8)(unsafe.Add(b, uint32(v)+1)))
	if f2 < 0 {
		t = f1
		goto k
	}
	js = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f3 = f2
	cH = f1
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jt = int32(*(*uint16)(unsafe.Add(b, uint32(js+f3&255<<1))))
	if jt&24 != 16 {
		t = cH
		goto k
	}
	cI = cH + 1
	f4 = int32(*(*int8)(unsafe.Add(b, uint32(cI))))
	if 0 <= f4 {
		f3 = f4
		cH = cI
		goto cf
	}
	t = cI
	goto k
g:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = v
	m.StepsLeft = a - 1
	Fn11757(m, 14, 101, 8515530, c+32)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
ba:
	eC = eu
	eD = 0
	goto bd
be:
	eE = C + 7
	if eE == v {
		goto cg
	}
	if ar != 0 {
		goto T
	}
	t = v
	goto k
ch:
	eF = 8719572
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(eE))))
	if eG == 0 {
		goto ci
	}
	b6 = C + 8
	aV = eF
	b7 = 7
	b8 = eG
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eH = 0
	eI = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if base.B2i32(b7 == eH)|(base.B2i32(b8 != eI)|base.B2i32(eI == eH)) != 0 {
		eL = aV
		eM = b8
		goto ck
	}
	b9 = 1
	eJ = aV + b9
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if eK != 0 {
		b6 = b6 + b9
		aV = eJ
		b7 = b7 - b9
		b8 = eK
		goto cj
	}
	eL = eJ
	eM = 0
ck:
	eN = eL
	eO = eM
cl:
	h0 = int32(*(*uint8)(unsafe.Add(b, uint32(eN))))
	if eO-h0 != 0 {
		goto g
	}
	if v != C+15 {
		goto bk
	}
	goto g
cg:
	if ar == 0 {
		goto ch
	}
	goto T
ci:
	eN = eF
	eO = 0
	goto cl
bf:
	eX = eP
	eY = 0
	goto bi
bj:
	if ar == 0 {
		goto g
	}
	eZ = 0
	*(*uint8)(unsafe.Add(b, uint32(aT))) = uint8(eZ)
	e0 = v + 1
	e1 = int32(*(*int8)(unsafe.Add(b, uint32(v)+1)))
	if e1 < eZ {
		as = e0
		goto U
	}
	h2 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e2 = e1
	ce = e0
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h3 = int32(*(*uint16)(unsafe.Add(b, uint32(h2+e2&255<<1))))
	if h3&24 != 16 {
		as = ce
		goto U
	}
	cf = ce + 1
	e3 = int32(*(*int8)(unsafe.Add(b, uint32(cf))))
	if 0 <= e3 {
		e2 = e3
		ce = cf
		goto cm
	}
	as = cf
U:
	e4 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cg = as - 1
cn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e5 = cg + 1
	e6 = int32(*(*int8)(unsafe.Add(b, uint32(e5))))
	if e6 < 0 {
		goto V
	}
	h4 = int32(*(*uint8)(unsafe.Add(b, uint32(e4+e6<<1))))
	if h4&8 == 0 {
		goto V
	}
	at = cg
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(at) < uint32(as) {
		goto W
	}
	e7 = int32(*(*int8)(unsafe.Add(b, uint32(at))))
	if e7 < 0 {
		goto W
	}
	e8 = 1
	h5 = int32(*(*uint8)(unsafe.Add(b, uint32(e4+e7<<(uint(e8)%32)))))
	if h5&16 != 0 {
		at = at - e8
		goto co
	}
W:
	h6 = 0
	*(*uint8)(unsafe.Add(b, uint32(at+1))) = uint8(h6)
	m.StepsLeft = a - 1
	A = Fn11759(m, 12, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if A == 0 {
		l = l0
		p = k
		n = l2
		g = c
		h = f
		q = e
		j = d
		o = s
		r = i
		goto b
	}
	m.StepsLeft = a - 1
	e9 = Fn6311(m, C)
	b = m.M
	a = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	fa = 0
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = fa
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = e9
	if e9 == fa {
		goto cp
	}
	m.StepsLeft = a - 1
	h9 = Fn6809(m, l0, P, A+8, as)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 == 0 {
		goto cq
	}
	fb = *(*int32)(unsafe.Add(b, uint32(c)+44))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(fb))))
	if base.B2i32(ch == 0)|base.B2i32(ch != fc) != 0 {
		cl = ch
		cm = fc
		goto X
	}
	fd = 1
	ci = P + fd
	cj = fb + fd
cr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(cj))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	if aX == 0 {
		cl = aX
		cm = ck
		goto X
	}
	fe = 1
	if aX == ck {
		ci = ci + fe
		cj = cj + fe
		goto cr
	}
	cl = aX
	cm = ck
X:
	if cl-cm == 0 {
		aY = dg
		goto n
	}
	m.StepsLeft = a - 1
	ff = Fn6785(m, l0, P)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ff != 0 {
		aY = ff
		goto n
	}
	m.StepsLeft = a - 1
	fg = Fn6792(m, l0, P)
	b = m.M
	a = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if fg != 0 {
		aY = fg
		goto n
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	fh = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 103, fh, fh)
	b = m.M
	a = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = A
	o = s
	r = i
	goto b
V:
	cg = e5
	goto cn
cp:
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = A
	o = s
	r = i
	goto b
cq:
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = A
	o = s
	r = i
	goto b
n:
	fi = 0
	ih = *(*int32)(unsafe.Add(b, uint32(aY)))
	*(*int32)(unsafe.Add(b, uint32(A))) = ih
	E = *(*int32)(unsafe.Add(b, uint32(aY)+8))
	m.StepsLeft = a - 1
	ii = Fn6277(m, E, A)
	b = m.M
	a = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		cn = fi
		goto Y
	}
	ik = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	au = Fn6253(m, ik, A)
	b = m.M
	a = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	in = *(*int32)(unsafe.Add(b, uint32(im)+56))
	if in != 0 {
		goto cs
	}
	fk = 1
	if au == 0 {
		cn = fk
		goto Y
	}
	fl = 0
	if E == fl {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(E)))
	if aZ <= 0 {
		goto o
	}
	io = *(*int32)(unsafe.Add(b, uint32(E)+4))
	av = io
	a0 = aZ<<2 - 4
	a1 = fl
ct:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ip = *(*int32)(unsafe.Add(b, uint32(av)))
	if au == ip {
		goto cu
	}
	fn = 4
	fo = a1 + 1
	if aZ != fo {
		av = av + fn
		a0 = a0 - fn
		a1 = fo
		goto ct
	}
o:
	ir = *(*int32)(unsafe.Add(b, uint32(au)+4))
	m.StepsLeft = a - 1
	Fn11763(m, ir, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(b, uint32(au)+8))
	m.StepsLeft = a - 1
	Fn11763(m, it, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, au, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	cn = fk
Y:
	fp = cn
cv:
	if fp != 0 {
		ac = fi
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	fq = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524302, fq, fq)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = A
	o = s
	r = i
	goto b
cs:
	if E == 0 {
		goto Z
	}
	fj = *(*int32)(unsafe.Add(b, uint32(E)))
	if fj == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(E))) = fj - 1
Z:
	fp = 0
	goto cv
cu:
	if a1 != aZ-1 {
		goto cw
	}
	fm = a1
cx:
	*(*int32)(unsafe.Add(b, uint32(E))) = fm
	goto o
cw:
	if a0 != 0 {
		goto cy
	}
cz:
	iq = *(*int32)(unsafe.Add(b, uint32(E)))
	fm = iq - 1
	goto cx
cy:
	base.MemoryCopy(m, av, av+4, a0)
	goto cz
bl:
	cs = 0
	goto bp
cA:
	ax = ft + 1
	goto h
bn:
	ft = cq + co
	iB = int32(*(*uint8)(unsafe.Add(b, uint32(ft))))
	if iB == 61 {
		goto cA
	}
	goto bo
bq:
	iC = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	Q = iC
	goto br
bs:
	X = v
	goto m
I:
	cv = fA
	goto bu
bw:
	B = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if Q == 0 {
		goto cB
	}
	iL = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if iL == 47 {
		goto cC
	}
	m.StepsLeft = a - 1
	iM = Fn24556(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	iN = Fn24556(m, B)
	b = m.M
	a = m.StepsLeft
	x = iM + iN + 2
	m.StepsLeft = a - 1
	y = Fn11759(m, x, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if y == 0 {
		goto cD
	}
	if 2 <= uint32(x) {
		goto cE
	}
	if x == 0 {
		fH = Q
		goto cF
	}
	cw = y
	cx = Q
aa:
	iQ = 0
	*(*uint8)(unsafe.Add(b, uint32(cw))) = uint8(iQ)
	fH = cx
cF:
	m.StepsLeft = a - 1
	iR = Fn24556(m, fH)
	b = m.M
	a = m.StepsLeft
	iS = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if iS != 0 {
		goto cG
	}
cH:
	a5 = 8976546
	fI = 0
	if x == fI {
		goto cI
	}
	Y = fI
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = y + Y
	iV = int32(*(*uint8)(unsafe.Add(b, uint32(fJ))))
	if iV == 0 {
		goto cK
	}
	fK = Y + 1
	if x != fK {
		Y = fK
		goto cJ
	}
	cB = a5
ab:
	m.StepsLeft = a - 1
	iX = Fn24556(m, cB)
	b = m.M
	a = m.StepsLeft
cL:
	fO = 0
	if x == fO {
		goto cM
	}
	aa = fO
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fP = y + aa
	iY = int32(*(*uint8)(unsafe.Add(b, uint32(fP))))
	if iY == 0 {
		goto cO
	}
	fQ = aa + 1
	if x != fQ {
		aa = fQ
		goto cN
	}
	cE = B
ac:
	m.StepsLeft = a - 1
	i0 = Fn24556(m, cE)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn11763(m, B, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	ab = y
ad:
	i2 = *(*int32)(unsafe.Add(b, uint32(df)))
	if i2 == 0 {
		goto ae
	}
	i3 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if i3 == 47 {
		goto ae
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 125, fV, fV)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, ab, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
cB:
	ab = B
	goto ad
cC:
	ab = B
	goto ad
cD:
	m.StepsLeft = a - 1
	Fn11763(m, B, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
cE:
	a3 = 0
cP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fE = y + a3
	fF = Q + a3
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(fF))))
	if fG == 0 {
		goto cQ
	}
	*(*uint8)(unsafe.Add(b, uint32(fE))) = uint8(fG)
	a4 = a3 + 1
	if x-1 != a4 {
		a3 = a4
		goto cP
	}
	cw = y + a4
	cx = Q + a4
	goto aa
cQ:
	cw = fE
	cx = fF
	goto aa
cG:
	m.StepsLeft = a - 1
	iT = Fn24556(m, y)
	b = m.M
	a = m.StepsLeft
	iU = int32(*(*uint8)(unsafe.Add(b, uint32(iT+y-1))))
	if iU == 47 {
		goto cL
	}
	goto cH
cI:
	cB = a5
	goto ab
cK:
	if Y == x-1 {
		goto cR
	}
	fL = y + Y
	Z = 0
cS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fM = Z + fL
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[12]))))
	if fN == 0 {
		goto cT
	}
	*(*uint8)(unsafe.Add(b, uint32(fM))) = uint8(fN)
	cy = Z + 1
	if Y^-1+x != cy {
		Z = cy
		goto cS
	}
	cz = Z + 8976547
	cA = cy + fL
af:
	iW = 0
	*(*uint8)(unsafe.Add(b, uint32(cA))) = uint8(iW)
	cB = cz
	goto ab
cR:
	cz = a5
	cA = fJ
	goto af
cT:
	cz = a5 + Z
	cA = fM
	goto af
cM:
	cE = B
	goto ac
cO:
	if aa == x-1 {
		goto cU
	}
	fR = y + aa
	a6 = 0
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fS = a6 + fR
	fT = B + a6
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(fT))))
	if fU == 0 {
		goto cW
	}
	*(*uint8)(unsafe.Add(b, uint32(fS))) = uint8(fU)
	a7 = a6 + 1
	if aa^-1+x != a7 {
		a6 = a7
		goto cV
	}
	cC = B + a7
	cD = a7 + fR
ag:
	iZ = 0
	*(*uint8)(unsafe.Add(b, uint32(cD))) = uint8(iZ)
	cE = cC
	goto ac
cU:
	cC = B
	cD = fP
	goto ag
cW:
	cC = fT
	cD = fS
	goto ag
ae:
	m.StepsLeft = a - 1
	a8 = Fn6796(m, ab, 8558653)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, ab, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto cX
	}
	cF = k
	cG = f
cY:
	m.StepsLeft = a - 1
	ji = Fn6663(m, e, 512)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji == 0 {
		bf = l0
		bg = cF
		bh = l2
		bi = c
		bj = cG
		bk = e
		bl = d
		bm = s
		bn = i
		goto e
	}
	bq = cF
	br = 0
	f = cG
	bs = s
	goto r
cZ:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566774)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	fZ = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524303, fZ, fZ)
	b = m.M
	a = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	jn = Fn6331(m, a8)
	b = m.M
	a = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	f0 = a9
	goto bx
cX:
	if f != 0 {
		a9 = f
		goto ah
	}
	m.StepsLeft = a - 1
	fW = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	if fW != 0 {
		a9 = fW
		goto ah
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	fX = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, fX, 8566774)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fY = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524303, fY, fY)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	je = Fn6331(m, a8)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	l = l0
	p = k
	n = l2
	g = c
	h = fX
	q = e
	j = d
	o = s
	r = i
	goto b
ah:
	m.StepsLeft = a - 1
	jg = Fn6277(m, a9, k)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg == 0 {
		goto cZ
	}
	cF = a8
	cG = a9
	goto cY
R:
	cJ = f6
	goto b9
c0:
	ge = 1
	gf = R + ge
	jC = 0
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(jC)
	gg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cK = t - ge
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gh = cK + 1
	gi = int32(*(*int8)(unsafe.Add(b, uint32(gh))))
	if gi < 0 {
		goto ai
	}
	jD = int32(*(*uint8)(unsafe.Add(b, uint32(gg+gi<<1))))
	if jD&8 == 0 {
		goto ai
	}
	aA = cK
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) < uint32(t) {
		goto aj
	}
	gj = int32(*(*int8)(unsafe.Add(b, uint32(aA))))
	if gj < 0 {
		goto aj
	}
	gk = 1
	jE = int32(*(*uint8)(unsafe.Add(b, uint32(gg+gj<<(uint(gk)%32)))))
	if jE&16 != 0 {
		aA = aA - gk
		goto c2
	}
aj:
	jF = 0
	*(*uint8)(unsafe.Add(b, uint32(aA+1))) = uint8(jF)
	gl = int32(*(*int8)(unsafe.Add(b, uint32(R)+1)))
	if gl < 0 {
		aB = gf
		goto ak
	}
	jG = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cL = gf
	gm = gl
c3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jH = int32(*(*uint16)(unsafe.Add(b, uint32(jG+gm&255<<1))))
	if jH&24 != 16 {
		aB = cL
		goto ak
	}
	cM = cL + 1
	gn = int32(*(*int8)(unsafe.Add(b, uint32(cM))))
	if 0 <= gn {
		cL = cM
		gm = gn
		goto c3
	}
	aB = cM
ak:
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	gp = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	if base.B2i32(cN == 0)|base.B2i32(cN != gp) != 0 {
		cR = cN
		cS = gp
		goto al
	}
	cO = t + 1
	cP = 8751851
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(cO))))
	if ba == 0 {
		cR = ba
		cS = cQ
		goto al
	}
	gq = 1
	if ba == cQ {
		cO = cO + gq
		cP = cP + gq
		goto c4
	}
	cR = ba
	cS = cQ
al:
	if cR-cS == 0 {
		goto c5
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	gr = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if base.B2i32(cT == 0)|base.B2i32(cT != gr) != 0 {
		cX = cT
		cY = gr
		goto am
	}
	cU = t + 1
	cV = 8638531
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(cV))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(cU))))
	if bb == 0 {
		cX = bb
		cY = cW
		goto am
	}
	gs = 1
	if bb == cW {
		cU = cU + gs
		cV = cV + gs
		goto c6
	}
	cX = bb
	cY = cW
am:
	if cX-cY == 0 {
		goto c7
	}
	cZ = 0
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	gt = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if base.B2i32(c0 == cZ)|base.B2i32(c0 != gt) != 0 {
		c4 = c0
		c5 = gt
		goto an
	}
	c1 = t + 1
	c2 = 8540086
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(c2))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(c1))))
	if bc == 0 {
		c4 = bc
		c5 = c3
		goto an
	}
	gu = 1
	if bc == c3 {
		c1 = c1 + gu
		c2 = c2 + gu
		goto c8
	}
	c4 = bc
	c5 = c3
an:
	if c4-c5 != 0 {
		ac = cZ
		goto c
	}
	jM = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11763(m, jM, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gv = Fn6311(m, aB)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = gv
	if gv != 0 {
		ac = cZ
		goto c
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
cb:
	R = gb
	goto cc
cd:
	jy = int32(*(*uint8)(unsafe.Add(b, uint32(R)+1)))
	if jy != 0 {
		goto c0
	}
	goto ce
ai:
	cK = gh
	goto c1
c5:
	m.StepsLeft = a - 1
	jI = Fn6812(m, aB, de)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != 0 {
		ac = 0
		goto c
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
c7:
	m.StepsLeft = a - 1
	jK = Fn6812(m, aB, df)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if jK != 0 {
		ac = 0
		goto c
	}
	l = l0
	p = k
	n = l2
	g = c
	h = f
	q = e
	j = d
	o = s
	r = i
	goto b
au:
	gy = -1
	goto av
aw:
	gz = p
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c7 = 0
	if h == c7 {
		c8 = c7
		goto ao
	}
	gA = *(*int32)(unsafe.Add(b, uint32(h)))
	if gA == 0 {
		c8 = c7
		goto ao
	}
	gB = gA - 1
	*(*int32)(unsafe.Add(b, uint32(h))) = gB
	j1 = *(*int32)(unsafe.Add(b, uint32(h)+4))
	j2 = *(*int32)(unsafe.Add(b, uint32(j1+gB<<2)))
	c8 = j2
ao:
	m.StepsLeft = a - 1
	Fn6334(m, gz)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if h == 0 {
		goto da
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(h)))
	gC = j4
db:
	if 0 < gC {
		gz = c8
		goto c9
	}
	goto ax
da:
	gC = -1
	goto db
ay:
	*(*int32)(unsafe.Add(b, uint32(n))) = o
	goto az
aA:
	j9 = m.G0
	aC = j9 - 32
	m.G0 = aC
	gF = *(*int32)(unsafe.Add(b, _consts[16]))
	if gF == 0 {
		goto dc
	}
	gH = gF
dd:
	gI = aC + 4
	ka = *(*int32)(unsafe.Add(b, uint32(gH)+8))
	m.StepsLeft = a - 1
	kb = m.T0[ka].(func(*base.Module, int32) int32)(m, gI)
	b = m.M
	a = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aC)+12)) = gE
	kd = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	ke = *(*int32)(unsafe.Add(b, uint32(kd)+16))
	m.StepsLeft = a - 1
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, gI)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.G0 = aC + 32
	*(*int32)(unsafe.Add(b, uint32(l)+8)) = 0
	goto aB
dc:
	gG = 57158248
	*(*int32)(unsafe.Add(b, _consts[16])) = gG
	gH = gG
	goto dd
aC:
	c9 = 0
	da = g
	goto q
}
func Fn13077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, fg, aH, T, t, fh, cC, fi, fj, fk, fl, cD, fm, aq, U, cE int32
	var fn, aI, fo, cF, ad, ar, ae, fp, cG, fq, fr, fs, as, cH, cI, ft int32
	var fu, aJ, aK, cJ, cK, cL, cM, a9, cN, cO, cP, cQ, ba, bb, af, fv int32
	var fw, cR, at, cS, fx, cT, J, cU, fy, V, fz, cV, ag, fA, bc, cW int32
	var cX, C, cY, bd, be, bf, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, aL, db, dc, dd, de, bg, aM, bh, df, bi, aN, aO, dg, dh int32
	var di, dj, ah, dk, bj, bk, dl, dm, dn, do, bl, dp, dq, dr, aP, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ds, W, ai, j, au int32
	var fB, fC, k, fD, av, d, D, fE, o, aw, aQ, dt, fF, l, fG, ax int32
	var fH, fI, du, dv, dw, dx, fJ, dy, dz, dA, fK, bO, dB, fL, u, v int32
	var fM, fN, x, X, y, fO, fP, e, fQ, dC, fR, fS, fT, fU, E, dD int32
	var dE, dF, fV, fW, fX, aR, dG, dH, dI, bP, dJ, dK, dL, dM, bQ, fY int32
	var dN, dO, aS, dP, dQ, dR, bR, dS, dT, dU, dV, bS, fZ, dW, bT, dX int32
	var dY, dZ, d0, d1, d2, d3, aT, d4, d5, d6, bU, d7, d8, d9, f0, ea int32
	var eb, ay, Y, Z, f1, f2, bV, K, F, bW, p, ec, f3, ed, f4, ee int32
	var bX, ef, eg, eh, ei, f5, f6, f7, ej, ek, f8, f9, ga, gb, gc, gd int32
	var bY, q, z, ge, gf, gg, el, em, en, L, aU, bZ, aV, az, b0, gh int32
	var eo, ep, eq, aW, aA, aj, er, b1, b2, es, et, gi, eu, aX, aB, ak int32
	var aY, ev, aZ, ew, ex, gj, f, g, h, i, ey, N, aC, al, am, G int32
	var b3, b4, an, a0, ez, ao, b5, b6, b7, b8, b9, ca, cb, eA, cc, eB int32
	var cd, ce, cf, cg, ch, eC, eD, eE, eF, eG, eH, ci, eI, eJ, a1, eK int32
	var O, eL, eM, eN, eO, eP, gk, gl, cj, ck, cl, eQ, eR, gm, c, cm int32
	var w, r, P, n, cn, gn, gp, gq, eS, gr, gs, gt, gu, gv, gw, gx int32
	var eT, gy, H, a2, Q, gz, gA, eU, gB, eV, eW, eX, eY, gC, gD, eZ int32
	var gE, gF, gG, gH, e0, gI, aa, R, e1, gJ, gK, e2, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, A, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, s, ap, a3, hb, B, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, I int32
	var a4, aD, ab, ac, ht, e3, aE, aF, e4, co, hu, aG, a5, hv, cp, e5 int64
	var hw, cq, cr, e6, a6, cs, e7, ct, e8, cu, cv, cw, e9, a7, cx, fa int64
	var cy, fb, cz, fc, cA, fd, a8, cB, fe, ff, hx, hy, hz, hA, hB, hC int64
	var hD int64
	_, _, _, _ = g5, g7, hn, hp
	S = 0
	fg = m.G0
	aH = fg - 16
	m.G0 = aH
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(t) < 2 {
		J = 1
		goto l
	}
	if t == 2 {
		J = 5
		goto l
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if fh != 0 {
		J = 1
		goto l
	}
	if uint32(t) < 4 {
		goto g
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if cC&16 != 0 {
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(T)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+123)))
	if fj&32 != 0 {
		goto g
	}
	fk = cC | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = fl + 8
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aq = fm
	U = S
	a4 = 1
	aD = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD + U*48
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+12)))
	if fn&34 != 0 {
		goto G
	}
	if aq != 0 {
		ad = aq
		goto r
	}
	at = 0
	aG = aD
h:
	cS = U + 1
	if cS != t {
		aq = at
		U = cS
		a4 = a4 << 1
		aD = aG
		goto F
	}
g:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if fx&32 != 0 {
		goto H
	}
	cT = 12
I:
	J = cT
l:
	if l1 == 0 {
		V = S
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cU == 0 {
		V = S
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cU)))
	V = fy
s:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	cV = t << 2
	m.StepsLeft = b - 1
	ag = Fn12251(m, fz, base.I64_extend_i32_s((V+J*(cV+32))<<1))
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto b
	}
	if ag == 0 {
		I = aH
		goto c
	}
	bc = 1
	cW = V << (uint(bc) % 32)
	cX = J << 5
	C = ag + cX
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(C))) = a5
	cY = J<<(uint(bc)%32) | bc
	bd = ag + 24
	be = cX + C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = cV + be
	cZ = 1
	c0 = cY - cZ
	if uint32(cZ) < uint32(c0) {
		cY = c0
		bd = bd + 32
		be = bf
		goto J
	}
	if V == 0 {
		goto K
	}
	if cW != 0 {
		goto L
	}
M:
	if t != 0 {
		goto N
	}
	c4 = V
O:
	*(*uint8)(unsafe.Add(a, uint32(C)+22)) = uint8(c4)
	c5 = 48
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(T)+16)))
	if c5 <= c6 {
		goto P
	}
	c7 = c6
Q:
	c8 = bf
	c9 = c7
R:
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(c9)
	if t == 0 {
		goto S
	}
	da = 10
	aL = 1
	db = J - aL
	dc = t - aL
	dd = l0
	de = l1
	bg = ag
	aM = ag
	bh = t
	df = S
	bi = C
	aN = aH
	aO = T
	dg = S
	dh = J
	di = V
	dj = c8
	ah = S
	dk = S
	bj = dc
	bk = aL
	dl = l1 - da
	dm = db & -2
	dn = db & aL
	do = base.B2i32(da < l1)
	bl = dc
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk <= 0 {
		goto U
	}
	dr = 0
	aP = dd
	bm = de
	bn = bg
	bo = aM
	bp = bh
	bq = df
	br = bi
	bs = aN
	bt = dr
	bu = bi
	bv = aO
	bw = dg
	bx = dh
	by = di
	bz = dj
	bA = ah
	bB = dk
	bC = bj
	bD = ah << 2
	bE = bk
	bF = dr
	bG = dl
	bH = dm
	bI = dn
	bJ = do
	bK = bl
	bL = bg + 84
	bM = ah & 65535
	bN = base.B2i32(ah == bl)
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aP)+60))
	if ds != 0 {
		goto W
	}
	N = aP
	aC = bm
	al = bn
	am = bo
	G = bp
	b3 = bq
	b4 = br
	an = bs
	a0 = bt
	ez = bu
	ao = bv
	b5 = bw
	b6 = bx
	b7 = by
	b8 = bz
	b9 = bA
	ca = bB
	cb = bC
	eA = bD
	cc = bE
	eB = bF
	cd = bG
	ce = bH
	cf = bI
	cg = bJ
	ch = bK
	eC = bL
	eD = bM
	eE = bN
X:
	eF = eB + 1
	if eF != cc {
		aP = N
		bm = aC
		bn = al
		bo = am
		bp = G
		bq = b3
		br = b4
		bs = an
		bt = a0
		bu = ez + 32
		bv = ao
		bw = b5
		bx = b6
		by = b7
		bz = b8
		bA = b9
		bB = ca
		bC = cb
		bD = eA
		bE = cc
		bF = eF
		bG = cd
		bH = ce
		bI = cf
		bJ = cg
		bK = ch
		bL = eC
		bM = eD
		bN = eE
		goto V
	}
	eG = 1
	eH = b9 + eG
	if eH != G {
		dd = N
		de = aC
		bg = b4
		aM = am
		bh = G
		df = b3
		bi = al
		aN = an
		aO = ao
		dg = b5
		dh = b6
		di = b7
		dj = b8
		ah = eH
		dk = ca
		bj = cb - eG
		bk = a0
		dl = cd
		dm = ce
		dn = cf
		do = cg
		bl = ch
		goto T
	}
	if a0 == 0 {
		s = am
		ap = an
		a3 = ao
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+24))
	eJ = 0
	if G != 1 {
		goto Y
	}
	ck = eJ
Z:
	cl = N + 760 + ck*104
	eQ = *(*int32)(unsafe.Add(a, uint32(eI+ck<<2)))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+68)) = uint8(eR)
	gm = *(*int32)(unsafe.Add(a, uint32(ci+eR*48)+24))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = gm
	c = N
	cm = aC
	w = al
	r = am
	P = G
	n = an
	cn = ao
t:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if base.B2i32(cm == 0)|base.B2i32(gn&384 != 256) != 0 {
		goto n
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if gp != 0 {
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = P - 1
	gr = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+eS<<2)))
	m.StepsLeft = b - 1
	gt = Fn13100(m, c, gq, w, 128, eS&65535, gs, n+8)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if gt != gw {
		goto n
	}
	gx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(gx)
n:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	gy = eT & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gy)
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto i
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(w)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(a2)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if Q&128 != 0 {
		goto aa
	}
	hB = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hB
	if a2 <= 0 {
		goto ab
	}
	e0 = 0
	if base.B2i32(P == e0)|(base.B2i32(Q&3 == e0)|base.B2i32(a2 != 1)) != 0 {
		aa = Q
		R = H
		goto d
	}
	gI = eT | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gI)
	aa = Q
	R = H
d:
	e1 = 0
	if base.B2i32(aa&512 == e1)|base.B2i32(P == e1) != 0 {
		goto i
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(R)))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(c)+45)))
	if gJ != gK {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	e2 = P - 1
	gL = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+e2<<2)))
	m.StepsLeft = b - 1
	gN = Fn13100(m, c, R, w, 0, e2, gM, n+8)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if gN != gQ {
		goto i
	}
	hD = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hD
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	gS = gR | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gS)
i:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(gT)
	A = *(*int32)(unsafe.Add(a, uint32(cn)))
	if A == 0 {
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(A)+364))
	if uint32(gU) <= uint32(r) {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(A)+356))
	if uint32(gV) <= uint32(r) {
		goto ac
	}
	gX = *(*int32)(unsafe.Add(a, uint32(A)+360))
	if uint32(r) < uint32(gX) {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)+344))
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	*(*int32)(unsafe.Add(a, uint32(A)+344)) = r
	I = n
c:
	m.G0 = I + 16
	m.StepsLeft = b
	return
r:
	ar = ad
	ae = 0
	ab = 0
	ac = aD
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	cG = cD + fp*48
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+12)))
	if fq&34 == 0 {
		goto ae
	}
	cI = ae
	e4 = ab
	co = ac
af:
	if cI < 3 {
		at = ad
		aG = co
		goto h
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	fu = ft | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(fu)
	aJ = ad
	aK = 32768
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if uint32(U) <= uint32(cJ) {
		goto ah
	}
	a9 = aK
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	if cN != 0 {
		aJ = cN
		aK = a9
		goto ag
	}
	cO = a9
aj:
	cP = 32767
	cQ = base.I32_extend16_s(cO) + 1
	if cP <= cQ {
		goto ak
	}
	ba = cQ
al:
	if ba <= -32768 {
		goto am
	}
	bb = ba
an:
	af = ad
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if hu&e4 == 0 {
		goto o
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(af)+44)))
	if fv != 0 {
		goto o
	}
	fw = int32(*(*int16)(unsafe.Add(a, uint32(af)+20)))
	if base.I32_extend16_s(bb) <= fw {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(af)+20)) = uint16(bb)
o:
	cR = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if cR != 0 {
		af = cR
		goto ao
	}
	at = ad
	aG = co
	goto h
G:
	if uint32(t) < uint32(U+3) {
		goto g
	}
	if aq == 0 {
		goto ap
	}
	aI = aq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if uint32(U&255) < uint32(fo) {
		ad = aI
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if cF != 0 {
		aI = cF
		goto aq
	}
	at = 0
	aG = aD
	goto h
ap:
	at = 0
	aG = aD
	goto h
ae:
	ht = *(*int64)(unsafe.Add(a, uint32(ar)))
	if ht&a4 == 0 {
		as = ae
		aE = ab
		aF = ac
		goto p
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if e3&(ab|ac) != 0 {
		as = ae
		aE = ab
		aF = ac
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if fr == fs {
		goto ar
	}
	as = ae + 1
	aE = ab | e3
	aF = ac
p:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if cH != 0 {
		ar = cH
		ae = as
		ab = aE
		ac = aF
		goto ad
	}
	cI = as
	e4 = aE
	co = aF
	goto af
ar:
	as = ae
	aE = ab
	aF = a4 | ac
	goto p
ah:
	if uint32(U) < uint32(cJ) {
		cO = aK
		goto aj
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+20)))
	cL = base.I32_extend16_s(aK)
	if cL < cK {
		goto as
	}
	cM = cL
at:
	a9 = cM
	goto ai
as:
	cM = cK
	goto at
ak:
	ba = cP
	goto al
am:
	bb = -32768
	goto an
H:
	cT = 18
	goto I
b:
	m.StepsLeft = b
	return
K:
	c1 = 48
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(T)+16)))
	if c1 <= c2 {
		goto au
	}
	c3 = c2
av:
	c8 = 0
	c9 = c3
	goto R
au:
	c3 = c1
	goto av
L:
	base.MemoryFill(m, bf, int32(0), cW)
	goto M
N:
	c4 = -1
	goto O
P:
	c7 = c5
	goto Q
m:
	m.StepsLeft = b - 1
	Fn12290(m, a3, 8574785, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	if B == 0 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(B)+364))
	if uint32(hc) <= uint32(s) {
		goto x
	}
	hd = *(*int32)(unsafe.Add(a, uint32(B)+356))
	if uint32(hd) <= uint32(s) {
		goto aw
	}
	hf = *(*int32)(unsafe.Add(a, uint32(B)+360))
	if uint32(s) < uint32(hf) {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(B)+344))
	*(*int32)(unsafe.Add(a, uint32(s))) = hg
	*(*int32)(unsafe.Add(a, uint32(B)+344)) = s
	I = ap
	goto c
S:
	c = l0
	cm = l1
	w = C
	r = ag
	P = t
	n = aH
	cn = T
	goto t
U:
	if ah+1 == bh {
		s = aM
		ap = aN
		a3 = aO
		goto m
	}
	dp = bj
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = dp - 1
	if dq != 0 {
		dp = dq
		goto ax
	}
	s = aM
	ap = aN
	a3 = aO
	goto m
W:
	W = aP
	ai = bm
	j = ds
	au = bn
	fB = bo
	fC = bp
	k = bq
	fD = br
	av = bs
	d = bt
	D = bu
	fE = bv
	o = bw
	aw = bx
	aQ = by
	dt = bz
	fF = bA
	l = bB
	fG = bC
	ax = bD
	fH = bE
	fI = bF
	du = bG
	dv = bH
	dw = bI
	dx = bJ
	fJ = bK
	dy = bL
	dz = bM
	dA = bN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int64)(unsafe.Add(a, uint32(j)))
	cp = *(*int64)(unsafe.Add(a, uint32(D)))
	if hv&(cp^-1) != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if e5&cp != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(D)+16)))
	if bO < 3 {
		goto az
	}
	dB = 0
aA:
	if dB != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(j)+20)))
	u = base.I32_extend16_s(bO + fL)
	v = int32(*(*int16)(unsafe.Add(a, uint32(j)+18)))
	if v == 0 {
		x = u
		goto e
	}
	if u <= v {
		goto aB
	}
	if v+49 < u {
		x = u
		goto e
	}
	if v+31 < u {
		goto aC
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(u-v)+uint32(_consts[17]))))
	x = u + fN
e:
	X = base.I32_extend16_s(x)
	y = int32(*(*int16)(unsafe.Add(a, uint32(D)+20)))
	if y <= X {
		goto aD
	}
	if X+49 < y {
		e = y
		goto f
	}
	if X+31 < y {
		goto aE
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(y-X)+uint32(_consts[17]))))
	e = y + fP
f:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+22)))
	dC = int32(*(*int8)(unsafe.Add(a, uint32(D)+22)))
	if dC < 0 {
		goto aF
	}
	hw = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = hw
	E = dC
aG:
	dD = 0
	if base.B2i32(E < dD)|base.B2i32(aQ <= E) == dD {
		goto aH
	}
	K = e - 2
	F = e
j:
	bW = base.I32_extend16_s(fQ + bO)
	if 0 < d {
		goto aI
	}
aJ:
	f4 = base.B2i32(d < aw)
	if d < aw {
		bX = d
		goto y
	}
	if base.I32_extend16_s(k) < base.I32_extend16_s(F) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	ee = 65535
	if F&ee != k&ee {
		bX = l
		goto y
	}
	if base.I32_extend16_s(o) <= base.I32_extend16_s(K) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	bX = l
y:
	q = au + bX<<5
	z = f4 + d
k:
	hy = *(*int64)(unsafe.Add(a, uint32(j)+8))
	hz = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(q))) = hy | hz
	*(*uint8)(unsafe.Add(a, uint32(q)+22)) = uint8(E)
	*(*uint16)(unsafe.Add(a, uint32(q)+20)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(q)+18)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(bW)
	hA = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = hA
	if ax != 0 {
		goto aK
	}
aL:
	gg = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(gg+ax))) = j
	if z < aw {
		f = k
		g = z
		h = o
		i = l
		goto a
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(au)+16)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(au)+18)))
	if uint32(aw) < 2 {
		goto aM
	}
	en = 0
	L = dy
	aU = en
	bZ = en
	aV = el
	az = em
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(L-34))))
	if base.I32_extend16_s(az) < b0 {
		goto aO
	}
	eo = 65535
	if b0&eo != az&eo {
		aW = bZ
		aA = aV
		aj = az
		goto z
	}
	ep = int32(*(*int16)(unsafe.Add(a, uint32(L-32))))
	if ep <= base.I32_extend16_s(aV) {
		aW = bZ
		aA = aV
		aj = az
		goto z
	}
	eq = ep
aP:
	aW = aU + 1
	aA = eq
	aj = b0
z:
	er = 2
	b1 = aU + er
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(L-er))))
	if b2 <= base.I32_extend16_s(aj) {
		goto aQ
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	eu = gi
aR:
	aX = b1
	aB = eu
	ak = b2
A:
	aY = L - -64
	if b1 != dv {
		L = aY
		aU = b1
		bZ = aX
		aV = aB
		az = ak
		goto aN
	}
	if dw == 0 {
		goto q
	}
	ev = aU + 3
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(aY-34))))
	if aZ <= base.I32_extend16_s(ak) {
		goto aS
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(aY-32))))
	f = aZ
	g = z
	h = gj
	i = ev
a:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if ey != 0 {
		j = ey
		k = f
		d = g
		o = h
		l = i
		goto ay
	}
	N = W
	aC = ai
	al = au
	am = fB
	G = fC
	b3 = f
	b4 = fD
	an = av
	a0 = g
	ez = D
	ao = fE
	b5 = h
	b6 = aw
	b7 = aQ
	b8 = dt
	b9 = fF
	ca = i
	cb = fG
	eA = ax
	cc = fH
	eB = fI
	cd = du
	ce = dv
	cf = dw
	cg = dx
	ch = fJ
	eC = dy
	eD = dz
	eE = dA
	goto X
az:
	dB = fK & 64
	goto aA
aB:
	if u+49 < v {
		goto aT
	}
	if u+31 < v {
		goto aU
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(v-u)+uint32(_consts[17]))))
	x = v + fM
	goto e
aT:
	x = v
	goto e
aU:
	x = v + 1
	goto e
aC:
	x = u + 1
	goto e
aD:
	if y+49 < X {
		goto aV
	}
	if y+31 < X {
		goto aW
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(X-y)+uint32(_consts[17]))))
	e = x + fO
	goto f
aV:
	e = x
	goto f
aW:
	e = x + 1
	goto f
aE:
	e = y + 1
	goto f
aF:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(W)+40)))
	m.StepsLeft = b - 1
	fT = Fn13100(m, W, fR, D, fS, dz, j, av+8)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto b
	}
	E = fT
	goto aG
aH:
	dE = dt + E<<1
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	if dF == 0 {
		goto aX
	}
	ay = dF
aY:
	Y = base.I32_extend16_s(e)
	Z = base.I32_extend16_s(ay)
	if Z <= Y {
		goto aZ
	}
	if Y+49 < Z {
		bV = ay
		goto B
	}
	if Y+31 < Z {
		goto a0
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z-Y)+uint32(_consts[17]))))
	bV = ay + f2
B:
	K = e
	F = bV + 3
	goto j
aX:
	fV = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aR = base.I32_div_s(fX+59, int32(30))
	cq = base.I64_extend_i32_s(aR)
	if 8 <= uint32(aR) {
		goto a1
	}
	if uint32(aR) < 2 {
		dN = 0
		goto a2
	}
	dL = 40
	ct = cq
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = ct << 1
	dM = dL - 10
	if uint64(ct) < 4 {
		dL = dM
		ct = e8
		goto a3
	}
	bQ = dM
	cu = e8
C:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cu)&7<<1)+uint32(_consts[18]))))
	dN = bQ + fY - 10
a2:
	dO = dN + ai
	if E != 0 {
		goto a4
	}
	bT = dO
a5:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(W)+40)))
	if dX&16384 != 0 {
		goto a6
	}
	if int32(uint32(dX&256)>>8) != 0 {
		goto a7
	}
	d1 = ai
a8:
	if dx != 0 {
		goto a9
	}
	d2 = ai
ba:
	d3 = bT
	aT = d2
bb:
	if 11 <= base.I32_extend16_s(aT) {
		goto bc
	}
	ea = 0
bd:
	eb = ea + d3
	*(*uint16)(unsafe.Add(a, uint32(dE))) = uint16(eb)
	ay = eb
	goto aY
a1:
	dG = 40
	if 256 <= uint32(aR) {
		goto be
	}
	bP = dG
	a6 = cq
bf:
	if uint64(a6) < 16 {
		bQ = bP
		cu = a6
		goto C
	}
	dJ = bP
	cs = a6
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int64(uint64(cs) >> 1)
	dK = dJ + 10
	if 31 < uint64(cs) {
		dJ = dK
		cs = e7
		goto bg
	}
	bQ = dK
	cu = e7
	goto C
be:
	dH = dG
	cr = cq
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(uint64(cr) >> 4)
	dI = dH + 40
	if 4095 < uint64(cr) {
		dH = dI
		cr = e6
		goto bh
	}
	bP = dI
	a6 = e6
	goto bf
a4:
	aS = base.I32_div_s((aQ-E)*100, aQ)
	cv = base.I64_extend_i32_s(aS)
	if 8 <= uint32(aS) {
		goto bi
	}
	if uint32(aS) < 2 {
		dW = 65470
		goto bj
	}
	dU = 40
	cy = cv
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = cy << 1
	dV = dU - 10
	if uint64(cy) < 4 {
		dU = dV
		cy = fb
		goto bk
	}
	bS = dV
	cz = fb
D:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&7<<1)+uint32(_consts[18]))))
	dW = bS + fZ - 76
bj:
	bT = dW + dO
	goto a5
bi:
	dP = 40
	if 256 <= uint32(aS) {
		goto bl
	}
	bR = dP
	a7 = cv
bm:
	if uint64(a7) < 16 {
		bS = bR
		cz = a7
		goto D
	}
	dS = bR
	cx = a7
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int64(uint64(cx) >> 1)
	dT = dS + 10
	if 31 < uint64(cx) {
		dS = dT
		cx = fa
		goto bn
	}
	bS = dT
	cz = fa
	goto D
bl:
	dQ = dP
	cw = cv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int64(uint64(cw) >> 4)
	dR = dQ + 40
	if 4095 < uint64(cw) {
		dQ = dR
		cw = e9
		goto bo
	}
	bR = dR
	a7 = e9
	goto bm
a6:
	if E != 0 {
		goto bp
	}
	dY = 10
bq:
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(W)+42)))
	if dZ < ai {
		goto br
	}
	d0 = ai
bs:
	d3 = bT + dY
	aT = d0
	goto bb
bp:
	dY = 16
	goto bq
br:
	d0 = dZ
	goto bs
a7:
	d1 = du
	goto a8
a9:
	d2 = d1
	goto ba
bc:
	fc = base.I64_extend_i32_u(aT) & 65535
	d4 = 40
	if 256 <= uint32(aT&65535) {
		goto bt
	}
	bU = d4
	a8 = fc
bu:
	if 16 <= uint64(a8) {
		goto bv
	}
	d9 = bU
	ff = a8
bw:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ff)&7<<1)+uint32(_consts[18]))))
	ea = d9 + f0 - 43
	goto bd
bt:
	d5 = d4
	cA = fc
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int64(uint64(cA) >> 4)
	d6 = d5 + 40
	if 4095 < uint64(cA) {
		d5 = d6
		cA = fd
		goto bx
	}
	bU = d6
	a8 = fd
	goto bu
bv:
	d7 = bU
	cB = a8
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = d7 + 10
	fe = int64(uint64(cB) >> 1)
	if 31 < uint64(cB) {
		d7 = d8
		cB = fe
		goto by
	}
	d9 = d8
	ff = fe
	goto bw
aZ:
	if Z+49 < Y {
		bV = e
		goto B
	}
	if !(Z+31 < Y) {
		f1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y-Z)+uint32(_consts[17]))))
		K = e
		F = e + f1 + 3
		goto j
	}
	K = e
	F = e + 4
	goto j
a0:
	K = e
	F = ay + 4
	goto j
bz:
	ef = int32(*(*int16)(unsafe.Add(a, uint32(p+18))))
	if ef < base.I32_extend16_s(F) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	eg = 65535
	if ef&eg != F&eg {
		q = p
		z = d
		goto k
	}
	eh = int32(*(*int16)(unsafe.Add(a, uint32(p+16))))
	if eh < bW {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	if eh != bW {
		q = p
		z = d
		goto k
	}
	ei = p + 20
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(ei))))
	if f5 < base.I32_extend16_s(K) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if f6 != K&65535 {
		q = p
		z = d
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ej = *(*int32)(unsafe.Add(a, uint32(f7+ax)))
	ek = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if f8&2 == 0 {
		bY = ek
		goto E
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+41)))
	if f9&2 == 0 {
		bY = ek
		goto E
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gb = int32(*(*int16)(unsafe.Add(a, uint32(ga)+48)))
	gc = *(*int32)(unsafe.Add(a, uint32(ej)+32))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(gc)+48)))
	bY = base.B2i32(gd <= gb)
E:
	if bY != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	q = p
	z = d
	goto k
aI:
	p = au
	ec = d
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int64)(unsafe.Add(a, uint32(p)))
	if cp|e5 == hx {
		goto bB
	}
bC:
	ed = ec - 1
	if ed != 0 {
		p = p + 32
		ec = ed
		goto bA
	}
	goto aJ
bB:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+22))))
	if base.B2i32(0 <= base.I32_extend8_s(f3^E))|dA != 0 {
		goto bz
	}
	goto bC
aK:
	ge = *(*int32)(unsafe.Add(a, uint32(q)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+24))
	base.MemoryCopy(m, ge, gf, ax)
	goto aL
aM:
	f = em
	g = z
	h = el
	i = 0
	goto a
aO:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(L-32))))
	eq = gh
	goto aP
aQ:
	es = 65535
	if b2&es != aj&es {
		aX = aW
		aB = aA
		ak = aj
		goto A
	}
	et = int32(*(*int16)(unsafe.Add(a, uint32(L))))
	if et <= base.I32_extend16_s(aA) {
		aX = aW
		aB = aA
		ak = aj
		goto A
	}
	eu = et
	goto aR
q:
	f = ak
	g = z
	h = aB
	i = aX
	goto a
aS:
	ew = 65535
	if aZ&ew != ak&ew {
		goto q
	}
	ex = int32(*(*int16)(unsafe.Add(a, uint32(aY-32))))
	if ex <= base.I32_extend16_s(aB) {
		goto q
	}
	f = aZ
	g = z
	h = ex
	i = ev
	goto a
Y:
	a1 = eI
	eK = eJ
	O = N
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(O+848))) = eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+16)))
	*(*uint8)(unsafe.Add(a, uint32(O+828))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	*(*int32)(unsafe.Add(a, uint32(O+952))) = eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+16)))
	*(*uint8)(unsafe.Add(a, uint32(O+932))) = uint8(eO)
	eP = 48
	gk = *(*int32)(unsafe.Add(a, uint32(ci+eM*eP)+24))
	*(*int32)(unsafe.Add(a, uint32(O+764))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ci+eO*eP)+24))
	*(*int32)(unsafe.Add(a, uint32(O+868))) = gl
	cj = eK + 2
	if G&254 != cj {
		a1 = a1 + 8
		eK = cj
		O = O + 208
		goto bD
	}
	if G&1 == 0 {
		c = N
		cm = aC
		w = al
		r = am
		P = G
		n = an
		cn = ao
		goto t
	}
	ck = cj
	goto Z
aa:
	gz = *(*int32)(unsafe.Add(a, uint32(H)))
	if gz != a2 {
		aa = Q
		R = H
		goto d
	}
	gA = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(gA)
	aa = Q
	R = H
	goto d
ab:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(eU)
	if P == eU {
		aa = Q
		R = H
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eV = P - 1
	eW = *(*int32)(unsafe.Add(a, uint32(gB+eV<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+40))
	eY = 260
	if eX&4096|base.B2i32(eX&eY == eY) != 0 {
		aa = Q
		R = H
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	gC = Fn13100(m, c, H, w, 2048, eV, eW, n+8)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if gC == gE {
		goto bE
	}
bF:
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	aa = gH
	R = eZ
	goto d
bE:
	hC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hC
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	gG = gF | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gG)
	goto bF
u:
	g1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if g1 != 0 {
		goto bG
	}
bH:
	g9 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[g9].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto b
	}
	I = n
	goto c
v:
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+536))
	if gZ == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn12231(m, A, r)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto b
	}
	I = n
	goto c
ac:
	gW = *(*int32)(unsafe.Add(a, uint32(A)+352))
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	*(*int32)(unsafe.Add(a, uint32(A)+352)) = r
	I = n
	goto c
bG:
	g2 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	g3 = m.T0[g2].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto b
	}
	g5 = 57636660
	g6 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = g6 - g3
	g7 = 57636696
	g8 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = g8 - 1
	goto bH
w:
	hj = *(*int32)(unsafe.Add(a, _consts[19]))
	if hj != 0 {
		goto bI
	}
bJ:
	hr = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[hr].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto b
	}
	I = ap
	goto c
x:
	hh = *(*int32)(unsafe.Add(a, uint32(B)+536))
	if hh == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn12231(m, B, s)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto b
	}
	I = ap
	goto c
aw:
	he = *(*int32)(unsafe.Add(a, uint32(B)+352))
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	*(*int32)(unsafe.Add(a, uint32(B)+352)) = s
	I = ap
	goto c
bI:
	hk = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto b
	}
	hn = 57636660
	ho = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ho - hl
	hp = 57636696
	hq = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = hq - 1
	goto bJ
}
func Fn13123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cu, eN, i, eO, bd, eP, eQ, cv, ag, cw, cx, eR, bD, bE, eS, cy int32
	var cz, bF, cA, cB, cC, aM, eT, eU, cD, cE, eV, aW, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, bG, e7, e8, bH, cF, e9, be, cG, cH int32
	var cI, bI, cJ, cK, cL, fa, aX, cM, aY, cN, cO, k, j, d, l, c int32
	var h, r, g, s, t, f, p, z, n, o, q, u, D, A, v, w int32
	var x, E, F, G, H, I, J, aE, fb, fc, bJ, fd, fe, ff, aN, fg int32
	var cP, cQ, cR, fh, fi, fj, fk, cS, fl, fm, fn, fo, fp, fq, bf, cT int32
	var cU, bK, aZ, fr, bL, bM, cV, cW, cX, cY, bg, bN, cZ, bh, bO, fs int32
	var ft, fu, c0, bi, a0, bP, fv, fw, fx, c1, a1, a2, bQ, bR, c2, bj int32
	var bS, fy, fz, fA, c3, bk, bl, bm, c4, a3, c5, c6, c7, bT, c8, c9 int32
	var da, db, bU, fB, av, fC, fD, fE, dc, dd, de, bV, df, dg, dh, fF int32
	var di, dj, fG, fH, fI, dk, dl, dm, bW, bX, fJ, dn, do, fK, dp, fL int32
	var bn, dq, bo, dr, fM, ds, fN, dt, du, fO, bp, dv, fP, dw, dx, fQ int32
	var dy, fR, fS, bY, fT, dz, bq, fU, ah, bZ, b0, fV, fW, aO, K, fX int32
	var fY, dA, fZ, f0, dB, f1, b1, f2, dC, f3, f4, b2, b3, dD, f5, f6 int32
	var br, dE, dF, dG, dH, dI, dJ, dK, f7, f8, f9, b4, dL, b5, ga, dM int32
	var dN, gb, dO, gc, gd, ge, gf, dP, gg, gh, a4, gi, dQ, bs, gj, a5 int32
	var gk, dR, gl, b6, dS, gm, dT, gn, gp, gq, b7, b8, b9, dU, dV, gr int32
	var gs, dW, aw, ca, dX, bt, gt, gu, gv, gw, gx, dY, dZ, d0, gy, gz int32
	var d1, cb, gA, gB, gC, B, L, N, ae, aF, d2, gD, d3, gE, d4, d5 int32
	var gF, gG, gH, gI, gJ, d6, gK, gL, cc, d7, d8, bu, aG, bv, bw, ax int32
	var aH, d9, gM, ea, aP, eb, gN, gO, ec, cd, ed, ee, ef, eg, ce, eh int32
	var cf, cg, ch, ci, bx, aI, ei, ej, ek, el, gP, em, gQ, gR, gS, gT int32
	var a6, aJ, gU, gV, ay, aK, aA, gW, gX, aL, cj, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, en, eo, ck, g6, g7, g8, by, g9, ha, ep, hb, hc, eq int32
	var hd, he, hf, hg, hh, hi, hj, O, P, Q, R, S, T, ai, U, C int32
	var aj, ak, al, am, V, W, X, Y, an, Z, aa, ab, ac, ao, ap, aq int32
	var ar, as, at, er, hk, a7, aQ, aB, a8, az, e, au, af, aR, aS, aT int32
	var aU, aV, a9, ba, bb, es, hl, hm, hn, et, ho, hp, hq, eu, hr, hs int32
	var bz, ht, hu, hv, ev, hw, hx, ew, hy, hz, ex, hA, hB, ey, hC, hD int32
	var hE, aC, aD int32
	var ez, eA, cl, eB, bA, cm, eC, eD, y, eE, hF, hG, eF, hH, cn, co int64
	var eG, bB, cp, eH, cq, eI, cr, eJ, cs, eK, bC, ct, eL, eM, ad, bc int64
	_, _ = hi, hD
	cu = 0
	eN = m.G0
	i = eN - 96
	m.G0 = i
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bd)+40))
	if eP != 0 {
		goto F
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = eR
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if bD&32 != 0 {
		goto G
	}
	bE = 447
H:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+55)))
	if eS&4 != 0 {
		goto I
	}
	cy = bE
J:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cy
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+22)))
	ez = *(*int64)(unsafe.Add(a, uint32(ag)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+44)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+46)))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+28)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+26)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+24)))
	eT = 257
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(eU+aM<<1))))
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+32)))
	if cD == eV {
		bG = 65535
		goto k
	}
	aW = base.I32_extend16_s(cD)
	if 0 <= aW {
		goto K
	}
	if aW != -2 {
		bG = aW
		goto k
	}
	e0 = 65534
	*(*uint16)(unsafe.Add(a, uint32(i)+72)) = uint16(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+aM<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e4
	m.StepsLeft = b - 1
	e5 = Fn13072(m, i)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bH = e5
L:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(ag)+18)) = uint16(cF)
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(e9))))
	if 11 <= be {
		goto M
	}
	aX = cu
N:
	cM = bF + 1
	if bH == 0 {
		a7 = l0
		aQ = l1
		aB = l2
		a8 = l3
		az = cF
		e = ag
		au = aM
		af = i
		aR = cv
		aS = bF
		aT = cz
		aU = bD
		aV = cA
		a9 = cB
		ba = cC
		bb = cM
		bc = ez
		goto i
	}
	aY = base.I32_extend16_s(aX)
	cN = 31
	cO = 49
	k = l0
	j = l1
	d = l2
	l = l3
	c = ag
	h = bH
	r = 0
	g = aM
	s = i
	t = cu
	f = bd
	p = aY
	z = aX
	n = cv
	o = bF
	q = cz
	u = bD
	D = be
	A = cA
	v = cB
	w = cC
	x = cM
	E = aX + 1
	F = aX & 65535
	G = aY + cN
	H = aY + cO
	I = aY - cN
	J = aY - cO
	y = ez
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if aE != 256 {
		goto P
	}
Q:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(fc+g<<1))))
	if 0 <= bJ {
		goto R
	}
	if bJ != -1 {
		goto l
	}
	O = k
	P = j
	Q = d
	R = l
	S = 0
	T = c
	ai = r
	U = g
	C = s
	aj = t
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
b:
	m.StepsLeft = b - 1
	er = Fn13071(m, C)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if S != 0 {
		a7 = O
		aQ = P
		aB = Q
		a8 = R
		az = S
		e = T
		au = U
		af = C
		aR = V
		aS = W
		aT = X
		aU = Y
		aV = Z
		a9 = aa
		ba = ab
		bb = ac
		bc = ad
		goto i
	}
	if er != 0 {
		k = O
		j = P
		d = Q
		l = R
		c = T
		h = er
		r = ai
		g = U
		s = C
		t = aj
		f = ak
		p = al
		z = am
		n = V
		o = W
		q = X
		u = Y
		D = an
		A = Z
		v = aa
		w = ab
		x = ac
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		J = at
		y = ad
		goto O
	}
	a7 = O
	aQ = P
	aB = Q
	a8 = R
	az = S
	e = T
	au = U
	af = C
	aR = V
	aS = W
	aT = X
	aU = Y
	aV = Z
	a9 = aa
	ba = ab
	bb = ac
	bc = ad
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+46)) = uint16(aV)
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(a9)
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(ba)
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aU
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(aS)
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(aT)
	if au != aV {
		aC = az
		aD = af
		goto d
	}
	es = au + 1
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+50)))
	if base.B2i32(au != aS)|base.B2i32(uint32(hl) <= uint32(es)) != 0 {
		aC = az
		aD = af
		goto d
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+55)))
	if hm&192 != 128 {
		aC = az
		aD = af
		goto d
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+121)))
	if hn&64 != 0 {
		aC = az
		aD = af
		goto d
	}
	et = es << 1
	ho = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hp = int32(*(*int16)(unsafe.Add(a, uint32(et+ho))))
	if hp < 42 {
		aC = az
		aD = af
		goto d
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+15)))
	if hq&4 != 0 {
		aC = az
		aD = af
		goto d
	}
	m.StepsLeft = b - 1
	eu = Fn13104(m, aR, e, bb)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if eu != 0 {
		aC = eu
		aD = af
		goto d
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	bz = 1
	ht = hs + bz
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(ht)
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+46)))
	hv = hu + bz
	*(*uint16)(unsafe.Add(a, uint32(e)+46)) = uint16(hv)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(e)+44)))
	hw = ev + bz
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = hx | 32768
	ew = 0
	hy = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(hy+ev<<2))) = ew
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	ex = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ex+au<<(uint(bz)%32)))))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(et+ex))))
	ey = hA - hB
	hC = hz - ey
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(hC)
	m.StepsLeft = b - 1
	hD = Fn13123(m, a7, aQ, aB, base.I32_extend16_s(a8+ey+5))
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+46)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aU
	aC = ew
	aD = af
d:
	m.G0 = aD + 96
	m.StepsLeft = b
	return aC
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aC = eQ
	aD = i
	goto d
G:
	bE = 24
	goto H
I:
	cy = bE & 387
	goto J
k:
	*(*uint16)(unsafe.Add(a, uint32(i)+72)) = uint16(bG)
	m.StepsLeft = b - 1
	e7 = Fn13071(m, i)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bH = e7
	goto L
K:
	eW = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+aW*12)+5)))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(eX)
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eZ
	bG = aW
	goto k
a:
	m.StepsLeft = b
	return 0
M:
	eA = base.I64_extend_i32_u(be) & 65535
	cG = 40
	if 256 <= uint32(be) {
		goto S
	}
	bI = cG
	bA = eA
T:
	if 16 <= uint64(bA) {
		goto U
	}
	cL = bI
	eD = bA
V:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eD)&7<<1)+uint32(_consts[18]))))
	aX = cL + fa - 43
	goto N
S:
	cH = cG
	cl = eA
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int64(uint64(cl) >> 4)
	cI = cH + 40
	if 4095 < uint64(cl) {
		cH = cI
		cl = eB
		goto W
	}
	bI = cI
	bA = eB
	goto T
U:
	cJ = bI
	cm = bA
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int64(uint64(cm) >> 1)
	cK = cJ + 10
	if 31 < uint64(cm) {
		cJ = cK
		cm = eC
		goto X
	}
	cL = cK
	eD = eC
	goto V
l:
	aN = 0
	eE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if eE&hF != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	if aE == 16 {
		goto Y
	}
Z:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cP&88 == 0 {
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if cR&3 == 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	fi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fh != fi {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	if cP&24 == 0 {
		goto s
	}
	if cR&2 != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
s:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if fj != 0 {
		goto aa
	}
ab:
	cS = 1
ac:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	fm = cS | fl
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(g)
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if uint32(fn) <= uint32(o) {
		goto ad
	}
	bf = o
	eF = eE
ae:
	cT = 1
	cU = bf + cT
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(cU)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bK+bf<<2))) = h
	hH = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = (hH | y) & (eF ^ -1)
	if aE&cT != 0 {
		goto af
	}
	if aE&130 != 0 {
		goto ag
	}
	if aE&256 != 0 {
		goto ah
	}
	du = 1
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if dv == 176 {
		goto ai
	}
	dw = dv
aj:
	dx = dw & 255
	if dx != 177 {
		goto ak
	}
	dy = bp
al:
	fR = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bY = fS
am:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	dz = fT - g
	if bY < dz {
		goto an
	}
	bq = dz
ao:
	if bq < 2 {
		aw = du
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = du
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = ah << 4
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	fV = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(bZ+fW)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if fX&16 != 0 {
		goto aq
	}
	dA = K
ar:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fZ != 168 {
		aw = ah
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if f0 != fU {
		aw = ah
		goto c
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+32)))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = ah + g
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f1+b1<<1))))
	if dB != f2 {
		aw = ah
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dC+b1))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+dC))))
	if f3 != f4 {
		aw = ah
		goto c
	}
	b2 = base.I32_extend16_s(dB)
	m.StepsLeft = b - 1
	b3 = Fn12937(m, aO)
	a = m.M
	b = m.StepsLeft
	dD = 65
	f5 = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+bZ)+8))
	m.StepsLeft = b - 1
	br = Fn12937(m, f6)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(b3 < dD)|base.B2i32(br < dD) == 0 {
		goto as
	}
	if br < 65 {
		goto at
	}
	dH = br
au:
	dI = dH | 64
av:
	dJ = 68
	if b2 < 0 {
		b4 = dJ
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f7 = int32(*(*int16)(unsafe.Add(a, uint32(dK)+34)))
	if f7 <= b2 {
		b4 = dJ
		goto t
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+b2*12)+5)))
	b4 = f9
t:
	dL = 255
	if dI&dL != b4&dL {
		aw = ah
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b5 == 139 {
		a4 = K
		goto m
	}
	if b5 == 176 {
		goto aw
	}
	dM = b5
ax:
	dN = dM & 255
	if dN != 177 {
		goto ay
	}
	dO = K
az:
	gc = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if gd < 2 {
		a4 = K
		goto m
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if ge == 139 {
		goto aA
	}
	dP = K
aB:
	gg = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+bZ)+8))
	a4 = gh
m:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+5)))
	dQ = gi & 4
	if dQ != 0 {
		goto aC
	}
	bs = aO
aD:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+5)))
	if gj&2 != 0 {
		goto aE
	}
	if dQ != 0 {
		goto aF
	}
	a5 = a4
aG:
	if a5 != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	dR = Fn12454(m, f, bs)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if dR != 0 {
		dT = dR
		goto aJ
	}
	b6 = a5
u:
	m.StepsLeft = b - 1
	dS = Fn12454(m, f, b6)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if dS == 0 {
		aw = ah
		goto c
	}
	dT = dS
aJ:
	gn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+b1<<2)))
	gq = *(*int32)(unsafe.Add(a, uint32(dT)))
	b7 = gp
	b8 = gq
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b9 == dU {
		goto aL
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[24]))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[24]))))
	if gr != gs {
		aw = ah
		goto c
	}
aM:
	dW = 1
	b7 = b7 + dW
	b8 = b8 + dW
	goto aK
P:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if fb&128 == 0 {
		goto l
	}
	goto Q
R:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+bJ*12)+4)))
	if ff&15 == 0 {
		goto l
	}
	O = k
	P = j
	Q = d
	R = l
	S = 0
	T = c
	ai = r
	U = g
	C = s
	aj = t
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
	goto b
Y:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if fg&256 != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	goto Z
aa:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if fk-1 == g {
		cS = 2
		goto ac
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	fo = Fn13104(m, n, c, x)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != 0 {
		a7 = k
		aQ = j
		aB = d
		a8 = l
		az = aN
		e = c
		au = g
		af = s
		aR = n
		aS = o
		aT = q
		aU = u
		aV = A
		a9 = v
		ba = w
		bb = x
		bc = y
		goto i
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	hG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bf = fq
	eF = hG
	goto ae
v:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	em = 3
	if gP&em == em {
		goto aN
	}
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(d)+48)))
	gR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gS = int32(*(*int16)(unsafe.Add(a, uint32(gR)+40)))
	gT = base.I32_div_s(gQ*15, gS)
	a6 = gT + aI&65535 + 1
aO:
	aJ = base.I32_extend16_s(a6)
	if aJ <= p {
		goto aP
	}
	if H < aJ {
		ay = a6
		goto g
	}
	if G < aJ {
		goto aQ
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ-p)+uint32(_consts[17]))))
	ay = a6 + gV
g:
	if ek&67109184 != 0 {
		aL = ay
		goto f
	}
	aK = base.I32_extend16_s(ay)
	aA = base.I32_extend16_s(aI + 16)
	if aA <= aK {
		goto aR
	}
	if aK+49 < aA {
		goto aS
	}
	if aK+31 < aA {
		goto aT
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aA-aK)+uint32(_consts[17]))))
	aL = aA + gX
f:
	cj = l + ej
	gY = aI + cj
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(gY)
	gZ = aL + cj
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn13122(m, g0, c, D)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if g2&4 != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	g4 = Fn13120(m, k, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if en&2 != 0 {
		goto aW
	}
	eo = aI
aX:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(eo)
	if en&16 != 0 {
		goto n
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	if uint32(g6) <= uint32(ck) {
		goto n
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(g7) <= uint32(ck) {
		goto aY
	}
aZ:
	if uint32(ck) < 4 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	g9 = *(*int32)(unsafe.Add(a, uint32(by)+304))
	if g9 != 0 {
		goto a0
	}
a1:
	ep = *(*int32)(unsafe.Add(a, uint32(by)+380))
	if ep == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hb == 9 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(f)+104))
	eq = hc + 1
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = eq
	hd = *(*int32)(unsafe.Add(a, uint32(by)+388))
	if uint32(eq) < uint32(hd) {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(by)+384))
	m.StepsLeft = b - 1
	hf = m.T0[ep].(func(*base.Module, int32) int32)(m, he)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 9
	hh = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = hh + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
o:
	m.StepsLeft = b - 1
	hi = Fn13123(m, k, j, d, base.I32_extend16_s(cj))
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(q)
	O = k
	P = j
	Q = d
	R = l
	S = g4
	T = c
	ai = ei
	U = g
	C = s
	aj = el
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
	goto b
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(bx)
	aI = bx
	ei = cf
	ej = cg
	ek = ch
	el = ci
	goto v
j:
	if ax == 0 {
		aP = aH
		goto x
	}
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(ax)+8)))
	if d9 <= 0 {
		goto a2
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+10)))
	if gM&128 != 0 {
		goto a3
	}
	ea = aH - 20
a4:
	aP = ea
x:
	eb = 0
	if base.B2i32(aG == eb)|base.B2i32(ax == eb) != 0 {
		cd = aP
		goto y
	}
	gN = int32(*(*int16)(unsafe.Add(a, uint32(aG)+8)))
	if gN <= 0 {
		cd = aP
		goto y
	}
	gO = int32(*(*int16)(unsafe.Add(a, uint32(ax)+8)))
	if 0 < gO {
		goto a5
	}
	ec = aP
a6:
	cd = ec
y:
	ed = 0
	ee = base.I32_extend16_s(bu) - base.B2i32(aG != ed) - base.B2i32(ax != ed)
	ef = 10
	eg = base.I32_extend16_s(cd)
	if eg <= ef {
		goto a7
	}
	ce = eg
a8:
	if ee < ce {
		goto a9
	}
	eh = ce
ba:
	cf = aG
	cg = bv
	ch = bw
	ci = ax
	bx = eh
	goto p
bb:
	d7 = 0
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	bu = d8
	aG = d7
	bv = d7
	bw = cb
	ax = h
	aH = d8
	goto j
e:
	if N&2 != 0 {
		goto bc
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	d4 = gE + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(d4)
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if 0 < d5 {
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = int32(*(*int16)(unsafe.Add(a, uint32(gF+g<<1))))
	if gG < 0 {
		goto z
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	cf = B
	cg = L
	ch = N
	ci = ae
	bx = gH + (d5 - L)
	goto p
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+5)))
	if fr&16 != 0 {
		goto bd
	}
	bm = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if c4 == bm {
		av = bm
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if a3 == 0 {
		av = bm
		goto h
	}
	cn = base.I64_extend_i32_s(a3)
	if 8 <= uint32(a3) {
		goto be
	}
	if a3 == 1 {
		av = bm
		goto h
	}
	da = 40
	cq = cn
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = cq << 1
	db = da - 10
	if uint64(cq) < 4 {
		da = db
		cq = eI
		goto bf
	}
	bU = db
	cr = eI
A:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cr)&7<<1)+uint32(_consts[18]))))
	av = base.I32_extend16_s(bU + fB - 10)
h:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if base.B2i32(fC&128 == 0)|base.B2i32(p < 10) != 0 {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(fD+g<<1))))
	if 11 <= av {
		goto bg
	}
	di = 0
bh:
	if (di+(fE-(av+F))+10)&32768 == 0 {
		goto B
	}
	dj = 0
	if 1 < l {
		O = k
		P = j
		Q = d
		R = l
		S = dj
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+122)))
	if fG&2 != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = dj
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fH | 1048576
B:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dk = fI | 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dk
	B = r
	L = av
	N = dk
	ae = t
	goto e
bd:
	bL = 46
	bM = cU & 65535
	if uint32(bM) < 2 {
		av = bL
		goto h
	}
	if bM == 2 {
		goto bi
	}
	cW = 1
	cX = bM - cW
	cY = 0
	bg = bK
	bN = bL
	cZ = cY
	bh = cY
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bO == 0 {
		bi = bN
		a0 = bh
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fs != aZ {
		bi = bN
		a0 = bh
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ft == fu {
		goto bk
	}
	c0 = bh
bl:
	bi = 0
	a0 = c0
C:
	bP = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	if bP == 0 {
		a1 = bi
		a2 = a0
		goto D
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if fv != aZ {
		a1 = bi
		a2 = a0
		goto D
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if fw == fx {
		goto bm
	}
	c1 = a0
bn:
	a1 = 0
	a2 = c1
D:
	bQ = cZ + 2
	if cX&-2 != bQ {
		bg = bg + 8
		bN = a1
		cZ = bQ
		bh = a2
		goto bj
	}
	if cX&cW == 0 {
		bk = a1
		bl = a2
		goto q
	}
	bR = a1
	c2 = bQ
	bj = a2
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(bK+c2<<2)))
	if bS == 0 {
		bk = bR
		bl = bj
		goto q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fy != aZ {
		bk = bR
		bl = bj
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bS)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if fz == fA {
		goto bp
	}
	c3 = bj
bq:
	bk = 0
	bl = c3
q:
	if bl == 0 {
		av = bk
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(bf)
	O = k
	P = j
	Q = d
	R = l
	S = 0
	T = c
	ai = r
	U = g
	C = s
	aj = t
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
	goto b
bi:
	cV = 0
	bR = bL
	c2 = cV
	bj = cV
	goto bo
bk:
	c0 = 1
	goto bl
bm:
	c1 = 1
	goto bn
bp:
	c3 = 1
	goto bq
be:
	c5 = 40
	if 256 <= uint32(a3) {
		goto br
	}
	bT = c5
	bB = cn
bs:
	if uint64(bB) < 16 {
		bU = bT
		cr = bB
		goto A
	}
	c8 = bT
	cp = bB
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = int64(uint64(cp) >> 1)
	c9 = c8 + 10
	if 31 < uint64(cp) {
		c8 = c9
		cp = eH
		goto bt
	}
	bU = c9
	cr = eH
	goto A
br:
	c6 = c5
	co = cn
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int64(uint64(co) >> 4)
	c7 = c6 + 40
	if 4095 < uint64(co) {
		c6 = c7
		co = eG
		goto bu
	}
	bT = c7
	bB = eG
	goto bs
bg:
	eJ = base.I64_extend_i32_u(av)
	dc = 40
	if 256 <= uint32(av) {
		goto bv
	}
	bV = dc
	bC = eJ
bw:
	if 16 <= uint64(bC) {
		goto bx
	}
	dh = bV
	eM = bC
by:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eM)&7<<1)+uint32(_consts[18]))))
	di = (dh + fF - 43) & 65535
	goto bh
bv:
	dd = dc
	cs = eJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int64(uint64(cs) >> 4)
	de = dd + 40
	if 4095 < uint64(cs) {
		dd = de
		cs = eK
		goto bz
	}
	bV = de
	bC = eK
	goto bw
bx:
	df = bV
	ct = bC
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = df + 10
	eL = int64(uint64(ct) >> 1)
	if 31 < uint64(ct) {
		df = dg
		ct = eL
		goto bA
	}
	dh = dg
	eM = eL
	goto by
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = 1
	bW = dl | dm
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bW
	bX = 4097
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(fJ+g<<(uint(dm)%32)))))
	if dn == -1 {
		bn = bX
		goto r
	}
	if l|base.B2i32(dn < 0) != 0 {
		bo = bW
		goto E
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if do-1 != g {
		bo = bW
		goto E
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if fK&8 != 0 {
		bn = bX
		goto r
	}
	dp = 0
	if base.B2i32(aE&2 == dp)|base.B2i32(do != 1) == dp {
		goto bB
	}
bC:
	bn = 65537
r:
	dq = bn | dl
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dq
	bo = dq
E:
	dr = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+25)))
	if uint32(fM) < 2 {
		B = r
		L = dr
		N = bo
		ae = t
		goto e
	}
	ds = bo | 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	B = r
	L = dr
	N = ds
	ae = t
	goto e
bB:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if fL != 0 {
		bn = bX
		goto r
	}
	goto bC
ah:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dt = fN | 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dt
	B = r
	L = 0
	N = dt
	ae = t
	goto e
c:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aE&36 != 0 {
		goto bD
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aw)
	cb = ca | 18
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cb
	if ca&32 == 0 {
		goto bb
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	gC = *(*int32)(unsafe.Add(a, uint32(gA+gB<<2-8)))
	B = gC
	L = 0
	N = cb
	ae = h
	goto e
ai:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
	dw = fP
	goto aj
ak:
	if dx != 139 {
		bY = 1
		goto am
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	dy = fQ
	goto al
an:
	bq = bY
	goto ao
aq:
	fY = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dA = fY
	goto ar
as:
	dE = 67
	if 66 < uint32(br) {
		goto bE
	}
	dF = 65
bF:
	if 66 < uint32(b3) {
		goto bG
	}
	dG = dF
bH:
	dI = dG
	goto av
bE:
	dF = dE
	goto bF
bG:
	dG = dE
	goto bH
at:
	dH = b3
	goto au
aw:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	dM = ga
	goto ax
ay:
	if dN != 139 {
		a4 = K
		goto m
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dO = gb
	goto az
aA:
	gf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dP = gf
	goto aB
aC:
	bs = a4
	goto aD
aE:
	b6 = bs
	goto u
aF:
	a5 = aO
	goto aG
aH:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+5)))
	if gk&2 != 0 {
		b6 = a5
		goto u
	}
	goto aI
aL:
	if b9 != 0 {
		goto aM
	}
	dV = ah + 1
	if dV != bq {
		ah = dV
		goto ap
	}
	aw = bq
	goto c
bD:
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(aw)
	dX = ca | 34
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dX
	bt = 0
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if gt&1 == bt {
		B = h
		L = bt
		N = dX
		ae = bt
		goto e
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	m.StepsLeft = b - 1
	gv = Fn13104(m, n, c, gu+1)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv == 0 {
		gx = *(*int32)(unsafe.Add(a, uint32(c)+52))
		dY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
		dZ = h + 48
		*(*int32)(unsafe.Add(a, uint32(gx+dY<<2))) = dZ
		d0 = 1
		gy = dY + d0
		*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(gy)
		gz = *(*int32)(unsafe.Add(a, uint32(c)+40))
		d1 = gz | 16
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(d0)
		B = h
		L = bt
		N = d1
		ae = dZ
		goto e
	}
	a7 = k
	aQ = j
	aB = d
	a8 = l
	az = 0
	e = c
	au = g
	af = s
	aR = n
	aS = o
	aT = q
	aU = u
	aV = A
	a9 = v
	ba = w
	bb = x
	bc = y
	goto i
bc:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if B == 0 {
		goto bI
	}
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(B)+8)))
	if d2 <= 0 {
		goto bJ
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+10)))
	if gD&128 != 0 {
		goto bK
	}
	d3 = aF - 20
bL:
	bu = aF
	aG = B
	bv = L
	bw = N
	ax = ae
	aH = d3
	goto j
bI:
	bu = aF
	aG = 0
	bv = L
	bw = N
	ax = ae
	aH = aF
	goto j
bJ:
	bu = aF
	aG = B
	bv = L
	bw = N
	ax = ae
	aH = aF + d2
	goto j
bK:
	d3 = aF
	goto bL
z:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d6 = gJ + d4&65535<<1
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(d6-2))))
	cc = gI + (gK - gL)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(cc)
	if aE&256 == 0 {
		aI = cc
		ei = B
		ej = L
		ek = N
		el = ae
		goto v
	}
	cf = B
	cg = L
	ch = N
	ci = ae
	bx = cc + 10
	goto p
a2:
	aP = aH + d9
	goto x
a3:
	ea = aH
	goto a4
a5:
	ec = aP - 20
	goto a6
a7:
	ce = ef
	goto a8
a9:
	eh = ee
	goto ba
aN:
	a6 = aI + 16
	goto aO
aP:
	if aJ < J {
		ay = z
		goto g
	}
	if aJ < I {
		ay = E
		goto g
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(p-aJ)+uint32(_consts[17]))))
	ay = z + gU
	goto g
aQ:
	ay = a6 + 1
	goto g
aR:
	if aA+49 < aK {
		aL = ay
		goto f
	}
	if !(aA+31 < aK) {
		gW = int32(*(*uint8)(unsafe.Add(a, uint32(aK-aA)+uint32(_consts[17]))))
		aL = ay + gW
		goto f
	}
	aL = ay + 1
	goto f
aS:
	aL = aA
	goto f
aT:
	aL = aI + 17
	goto f
aU:
	g3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(g3)
	goto aV
aW:
	eo = q
	goto aX
aY:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if g8&3 == 2 {
		goto n
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ha + 1
	goto a1
}
func Fn13136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, t, aq, bN, c, B, aW, aX, ar, bO, bP, bQ, as, z, aY int32
	var at, au, av, aZ, a0, a1, a2, bR, a3, a4, a5, a6, a7, bS, H, bT int32
	var l, a8, bU, bV, Z, bW, A, e, bX, a9, bY, bZ, b0, b1, n, b2 int32
	var b3, b4, aw, b5, ax, b6, o, b7, b8, b9, ay, ca, cb, cc, cd, ce int32
	var cf, cg, ba, ch, f, ci, bb, cj, ck, cl, cm, p, cn, co, cp, az int32
	var cq, cr, cs, g, ct, bc, cu, cv, cw, cx, q, cy, cz, cA, aA, cB int32
	var cC, cD, cE, cF, cG, cH, aB, h, cI, bd, cJ, cK, cL, cM, r, cN int32
	var cO, cP, aC, cQ, cR, cS, aD, cT, be, cU, aa, aE, cV, aF, cW, cX int32
	var C, cY, cZ, bf, c0, c1, bg, c2, c3, bh, c4, bi, c5, u, c6, c7 int32
	var D, c8, c9, da, aG, db, dc, dd, de, aH, aI, af, df, aJ, dg, ag int32
	var dh, di, aK, ah, bj, dj, ai, aL, E, x, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, bk, dB, F, dC, ab int32
	var d, dD, bl, dE, dF, bm, dG, k, dH, bn, dI, dJ, dK, bo, dL, y int32
	var dM, dN, dO, aM, aN, aO, bp, dP, bq, dQ, dR, dS, dT, aP, dU, v int32
	var dV, br, bs, aj, bt, dW, aQ, dX, dY, dZ, d0, ak, aR, d1, d2, d3 int32
	var d4, d5, d6, ac, d7, d8, ad, al, d9, ea, i, eb, aS, aT, ec, w int32
	var ed, bu, bv, bw, bx, am, ee, ef, aU, eg, eh, ei, ej, ek, by, el int32
	var em, en, eo, ep, j, eq, bz, bA, er, es, et, bB, bC, bD, eu, bE int32
	var ev, ew, ex, ey, ez, bF, an, ao, eA, bG, eB, bH, eC, eD, eE, eF int32
	var eG, eH, aV, bI, bJ, ae int32
	var bK, I, ap, J, K, L, N, O, P, Q, R, bL, S, T, eI, eJ int64
	var eK, eL, U, V, W, bM, X, Y int64
	_, _, _ = c0, dv, dx
	s = 0
	G = m.G0
	t = G + -64
	m.G0 = t
	aq = base.B2i32(l3 != s)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aq)+25)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if bK&34359738368 == 0 {
		goto s
	}
	B = s
t:
	if base.B2i32(base.B2i32(bK&524288 == 0) == 0)&base.B2i32(B == 7) != 0 {
		ae = s
		goto b
	}
	aW = l2 + aq<<2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	if aX|base.B2i32(B == 0) != 0 {
		ae = aX
		goto b
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = ar
	m.StepsLeft = b - 1
	bO = Fn12985(m, l0, l1, l2, G+-32, G+-36)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		ae = ar
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 < bQ {
		goto u
	}
	ai = s
	aL = s
	E = s
v:
	x = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if x == 0 {
		goto c
	}
	if c == 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(dk) <= uint32(x) {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(dl) <= uint32(x) {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(x) < uint32(dn) {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = x
c:
	bk = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(dB)))
	if F != 0 {
		goto x
	}
	ab = bk
y:
	if B != 7 {
		goto z
	}
	m.StepsLeft = b - 1
	d = Fn12251(m, c, 82)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if d != 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn12251(m, dL, 52)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if y == 0 {
		goto B
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(y))) = V
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = V
	dN = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(dN)
	dO = 72
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(dO)
	aM = y
	aN = 1
C:
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = aN
	aO = aM
	bp = aN
D:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(dP)+140))
	if bq < bp {
		goto E
	}
F:
	dR = 2
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(dR)
	aP = aO
h:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn12251(m, dU, 56)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if v != 0 {
		goto G
	}
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d5 = Fn12798(m, d4, aP)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	d7 = Fn12789(m, l0, d5, v, aL, ac, ac, ac, ac, ac)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ad = 0
	al = d7
I:
	d9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ea + 1
	m.StepsLeft = b - 1
	i = Fn12251(m, c, 84)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if i == 0 {
		goto J
	}
	aS = 0
	base.MemoryFill(m, i, aS, int32(84))
	aT = i + 40
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aT
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	w = Fn12251(m, ec, 56)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if w == 0 {
		goto K
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(w+48))) = X
	bu = w + 24
	*(*int64)(unsafe.Add(a, uint32(bu))) = X
	bv = w + 8
	*(*int64)(unsafe.Add(a, uint32(bv))) = X
	*(*int64)(unsafe.Add(a, uint32(w+16))) = X
	*(*int64)(unsafe.Add(a, uint32(w+32))) = X
	*(*int64)(unsafe.Add(a, uint32(w+40))) = X
	bw = w + 52
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(bu))) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = w
	if F == bx {
		aU = aS
		goto i
	}
	m.StepsLeft = b - 1
	am = Fn12251(m, c, base.I64_extend_i32_u(ab+1))
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if am == 0 {
		aU = aS
		goto i
	}
	if ab != 0 {
		goto L
	}
M:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(am+ab))) = uint8(ef)
	aU = am
i:
	*(*int32)(unsafe.Add(a, uint32(bv))) = aU
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(bw))) = eg
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+23)))
	ei = eh | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+23)) = uint8(ei)
N:
	if ad != 0 {
		goto O
	}
	by = 0
P:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = by
	m.StepsLeft = b - 1
	el = Fn12875(m, c, ai, 1)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = el
	m.StepsLeft = b - 1
	en = Fn12874(m, c, al, 1)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = en
	if E == 0 {
		an = 0
		ao = aT
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn12251(m, ep, 52)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12232(m, ey, E)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bF = 0
R:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bF
	an = j
	ao = aT
j:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+312))
	bG = eA - 1
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = bG
	if bG != 0 {
		goto S
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+318)))
	bH = eB
T:
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(bH)
	if ad != 0 {
		goto U
	}
V:
	if an != 0 {
		goto W
	}
X:
	if ai != 0 {
		goto Y
	}
Z:
	if al != 0 {
		goto aa
	}
ab:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if eG == 1 {
		goto ac
	}
	switch B - 7 {
	case 0:
		aV = 139
		goto k
	default:
	case 3:
		goto ad
	}
ae:
	aV = 130
k:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = i
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(aW+28))) = i
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bI
	if l3 != 0 {
		goto af
	}
	bJ = -127
ag:
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bJ)
	ae = i
b:
	m.G0 = t - -64
	m.StepsLeft = b
	return ae
s:
	B = bN
	goto t
a:
	m.StepsLeft = b
	return 0
u:
	as = G + -20
	z = s
	aY = s
	at = s
	au = s
	av = s
	aZ = s
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if a0 != 0 {
		goto ai
	}
	a1 = l2 + 36
aj:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if a2 != 0 {
		goto ak
	}
	a3 = l1 + 32
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a5 = 0
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(a3))))
	a7 = a6 * 12
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(a7+bS)))
	if H != 0 {
		goto am
	}
	l = a5
an:
	a8 = a4 * 12
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a8+bV)))
	if Z != 0 {
		goto ao
	}
	A = a5
ap:
	m.StepsLeft = b - 1
	e = Fn12251(m, c, 56)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if e != 0 {
		goto aq
	}
ar:
	ap = base.I64_extend_i32_u(l + 53)
	m.StepsLeft = b - 1
	n = Fn12251(m, c, ap)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if n != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	ax = Fn12776(m, l0, 142, e, n)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn12251(m, c, base.I64_extend_i32_u(A+53))
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if o != 0 {
		goto au
	}
av:
	if ax != 0 {
		goto aw
	}
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	cf = Fn13144(m, l0, ax, o, l1, a6, cd, a4, base.B2i32(1 < ce))
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn12813(m, l0, aY, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if l3 != 0 {
		goto ay
	}
	aB = au
az:
	if (base.B2i32(B != 10)|aq)&base.B2i32(B != 7) == 0 {
		ah = z
		goto l
	}
	switch B - 9 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	m.StepsLeft = b - 1
	bi = Fn12251(m, c, 52)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bi != 0 {
		u = bi
		goto m
	}
	D = 0
d:
	if z == 0 {
		goto aC
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	db = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aG < db {
		goto aD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dd = Fn12867(m, dc, z, D)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aH = dd
aE:
	if aH != 0 {
		af = aH
		goto n
	}
	ah = 0
l:
	bj = aZ + 1
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bj < dj {
		z = ah
		aY = ba
		at = at + 2
		au = aB
		av = av + 4
		aZ = bj
		goto ah
	}
	ai = ah
	aL = ba
	E = aB
	goto v
ai:
	a1 = a0 + av
	goto aj
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = bR + at
	goto al
am:
	m.StepsLeft = b - 1
	bT = Fn24556(m, H)
	a = m.M
	b = m.StepsLeft
	l = bT & 1073741823
	goto an
ao:
	m.StepsLeft = b - 1
	bW = Fn24556(m, Z)
	a = m.M
	b = m.StepsLeft
	A = bW & 1073741823
	goto ap
aq:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	*(*uint8)(unsafe.Add(a, uint32(e)+55)) = uint8(a9)
	bY = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bY)
	bZ = 60
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 52
	b0 = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(e)+52)) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(e)+54)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	goto ar
as:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(n))) = J
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = J
	b3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(b3)
	b4 = 60
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b4)
	aw = n + 52
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	if l != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aw))) = uint8(b5)
	goto at
aF:
	base.MemoryCopy(m, aw, H, l)
	goto aG
au:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(o))) = K
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = K
	b8 = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+34)) = uint16(b8)
	b9 = 60
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(b9)
	ay = o + 52
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	if A != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(A+ay))) = uint8(ca)
	goto av
aH:
	base.MemoryCopy(m, ay, Z, A)
	goto aI
aw:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+a7)+5)))
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(cc)
	goto ax
ay:
	m.StepsLeft = b - 1
	f = Fn12251(m, c, 56)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if f != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b - 1
	p = Fn12251(m, c, ap)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if p != 0 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	cr = Fn12776(m, l0, 142, f, p)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn12251(m, c, 56)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if g != 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	q = Fn12251(m, c, ap)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if q != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	cC = Fn12776(m, l0, 142, g, q)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cE = Fn12776(m, l0, 45, cr, cC)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn12813(m, l0, au, cE)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aB = cG
	goto az
aJ:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bb
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*uint8)(unsafe.Add(a, uint32(f)+55)) = uint8(bb)
	cj = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(cj)
	ck = 60
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 52
	cl = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(f)+54)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	goto aK
aL:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(p))) = N
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = N
	co = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+34)) = uint16(co)
	cp = 60
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cp)
	az = p + 52
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = az
	if l != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(l+az))) = uint8(cq)
	goto aM
aR:
	base.MemoryCopy(m, az, H, l)
	goto aS
aN:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bc
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	*(*uint8)(unsafe.Add(a, uint32(g)+55)) = uint8(bc)
	cu = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(cu)
	cv = 60
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 52
	cw = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(g)+52)) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(g)+54)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1
	goto aO
aP:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(q))) = P
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = P
	cz = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(cz)
	cA = 60
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cA)
	aA = q + 52
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	if l != 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aA))) = uint8(cB)
	goto aQ
aT:
	base.MemoryCopy(m, aA, H, l)
	goto aU
m:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(u))) = S
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = S
	c6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(c6)
	c7 = 122
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	D = u
	goto d
aA:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	be = cT + a8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(be)+10)))
	if cU&96 != 0 {
		goto o
	}
	aa = 0
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(be)+8)))
	if aE == aa {
		C = aa
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+43)))
	if cV != 0 {
		C = aa
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	if aF == 0 {
		C = aa
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cW < aE {
		C = aa
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aF+aE<<4-8)))
	C = cX
e:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+372))
	if cZ == 0 {
		goto p
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bf
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(as))) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 7850
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = l0
	if C == bf {
		goto p
	}
	m.StepsLeft = b - 1
	c0 = Fn12416(m, G+-28, C)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
p:
	if C == 0 {
		goto o
	}
	bg = 0
	m.StepsLeft = b - 1
	c2 = Fn12856(m, c, C, bg, bg)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	D = c2
	goto d
aB:
	m.StepsLeft = b - 1
	h = Fn12251(m, c, 56)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if h != 0 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	r = Fn12251(m, c, ap)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if r != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	cR = Fn12776(m, l0, 142, h, r)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	D = cR
	goto d
aV:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(h))) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*uint8)(unsafe.Add(a, uint32(h)+55)) = uint8(bd)
	cJ = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(cJ)
	cK = 60
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 52
	cL = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(h)+52)) = uint16(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(h)+54)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	goto aW
aX:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(r))) = R
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = R
	cO = 65535
	*(*uint16)(unsafe.Add(a, uint32(r)+34)) = uint16(cO)
	cP = 60
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cP)
	aC = r + 52
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aC
	if l != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aC))) = uint8(cQ)
	goto aY
aZ:
	base.MemoryCopy(m, aC, H, l)
	goto a0
o:
	m.StepsLeft = b - 1
	bh = Fn12251(m, c, 52)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if bh != 0 {
		u = bh
		goto m
	}
	D = 0
	goto d
n:
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	aJ = 0
	if Z == aJ {
		aK = aJ
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ag = Fn12251(m, dg, base.I64_extend_i32_u(A+1))
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if ag == 0 {
		aK = aJ
		goto q
	}
	if A != 0 {
		goto a1
	}
a2:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+A))) = uint8(di)
	aK = ag
q:
	*(*int32)(unsafe.Add(a, uint32(af+df<<4-4))) = aK
	ah = af
	goto l
aD:
	*(*int32)(unsafe.Add(a, uint32(z))) = aG + 1
	aI = z + aG<<4
	*(*int32)(unsafe.Add(a, uint32(aI+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aI+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = D
	af = z
	goto n
aC:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c9 = Fn12798(m, c8, D)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aH = c9
	goto aE
a1:
	base.MemoryCopy(m, ag, Z, A)
	goto a2
f:
	dr = *(*int32)(unsafe.Add(a, _consts[19]))
	if dr != 0 {
		goto a3
	}
a4:
	dz = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[dz].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto c
g:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if dp == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12231(m, c, x)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
w:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = x
	goto c
a3:
	ds = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = 57636660
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = dw - dt
	dx = 57636696
	dy = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dy - 1
	goto a4
x:
	m.StepsLeft = b - 1
	dC = Fn24556(m, F)
	a = m.M
	b = m.StepsLeft
	ab = dC & 1073741823
	goto y
z:
	ad = aL
	al = bk
	goto I
a5:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12232(m, dS, d)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aP = 0
	goto h
A:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	dE = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(dE)
	dF = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	eI = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = eI
	eJ = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(d)+73)) = eL
	*(*uint8)(unsafe.Add(a, uint32(d)+81)) = uint8(bl)
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn12251(m, dG, 52)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if k == 0 {
		goto a5
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(k))) = U
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = U
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bn
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1
	dI = 65535
	*(*uint16)(unsafe.Add(a, uint32(k)+34)) = uint16(dI)
	dJ = 72
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dK & 4194824
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bo <= bn {
		aO = k
		bp = bm
		goto D
	}
	aM = k
	aN = bo + 1
	goto C
B:
	aP = 0
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bq
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8991591, G+-48)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto F
G:
	br = v + 24
	W = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = W
	*(*int64)(unsafe.Add(a, uint32(v+48))) = W
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	bs = v + 8
	*(*int64)(unsafe.Add(a, uint32(bs))) = W
	*(*int64)(unsafe.Add(a, uint32(v+16))) = W
	*(*int64)(unsafe.Add(a, uint32(v+32))) = W
	*(*int64)(unsafe.Add(a, uint32(v+40))) = W
	*(*int32)(unsafe.Add(a, uint32(br))) = -1
	aj = 0
	bt = v + 52
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	if F == aj {
		aR = aj
		goto r
	}
	m.StepsLeft = b - 1
	dW = Fn24556(m, F)
	a = m.M
	b = m.StepsLeft
	aQ = dW + 1
	bM = base.I64_extend_i32_u(aQ)
	if c != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	dZ = Fn12237(m, bM)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ak = dZ
a7:
	if ak == 0 {
		aR = aj
		goto r
	}
	if aQ != 0 {
		goto a8
	}
a9:
	aR = ak
r:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+23)))
	d2 = d1 | 1
	*(*uint8)(unsafe.Add(a, uint32(v)+23)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(bs))) = aR
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(bt))) = d3
	goto H
a6:
	m.StepsLeft = b - 1
	dX = Fn12251(m, c, bM)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ak = dX
	goto a7
a8:
	base.MemoryCopy(m, ak, F, aQ)
	goto a9
J:
	an = E
	ao = 0
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 0
	goto N
L:
	base.MemoryCopy(m, am, F, ab)
	goto M
O:
	m.StepsLeft = b - 1
	ej = Fn12856(m, c, ad, 1, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	by = ej
	goto P
Q:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(j))) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Y
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = bz
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Y
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bA
	er = 65535
	*(*uint16)(unsafe.Add(a, uint32(j)+34)) = uint16(er)
	es = 19
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	et = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = et & 4194824
	bB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bz < bB {
		goto ba
	}
	bD = bA
bb:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(eu)+140))
	if bE < bD {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	ew = Fn12856(m, c, j, 1, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bF = ew
	goto R
ba:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bC
	bD = bC
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8991591, t)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto bd
S:
	bH = 0
	goto T
U:
	m.StepsLeft = b - 1
	Fn12232(m, c, ad)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn12232(m, c, an)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn12436(m, c, ai)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn12668(m, c, al, 1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12637(m, c, i)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ae = 0
	goto b
ad:
	if l3 != 0 {
		goto ae
	}
	aV = 129
	goto k
af:
	bJ = -126
	goto ag
}
func Fn15330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dv, c, B, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, a9, ar, dG int32
	var N, dH, ba, bb, bc, as, h, dI, dJ, at, dK, au, dL, dM, bd, av int32
	var dN, O, dO, be, bf, dP, bg, aw, dQ, ax, dR, g, dS, aa, dT, ab int32
	var dU, u, dV, dW, dX, dY, dZ, d0, d1, d2, d3, v, bh, ay, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, d4, br, C, d5, d6, d7, bs, y, bt int32
	var d8, bu, bv, ac, P, az, bw, aA, bx, by, d9, aB, bz, bA, w, bB int32
	var ea, eb, bC, bD, ec, ed, ee, ef, eg, aC, ad, aD, Q, bE, eh, aE int32
	var ei, i, ej, ek, n, el, em, bF, en, eo, bG, bH, bI, bJ, bK, bL int32
	var D, bM, bN, aF, bO, bP, bQ, bR, s, ae, aG, aH, bS, R, bT, S int32
	var ep, af, bU, bV, eq, ag, bW, er, bX, bY, es, bZ, b0, aI, aJ, ah int32
	var et, T, U, eu, ev, ew, aK, ai, aL, t, aM, ex, ey, z, b1, b2 int32
	var ez, eA, b3, E, b4, b5, eB, eC, aj, b6, aN, F, x, b7, aO, eD int32
	var eE, ak, aP, b8, b9, V, ca, cb, aQ, cc, aR, cd, ce, cf, cg, k int32
	var W, eF, eG, eH, eI, aS, eJ, eK, eL, eM, X, eN, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, eO, eP, G, Y, cr, cs, eQ, ct, al, cu int32
	var cv, eR, cw, cx, am, cy, eS, cz, H, cA, cB, eT, cC, cD, cE, p int32
	var q, o, r, I, d, j, Z, eU, eV, aT, aU, cF, cG, cH, eW, aV int32
	var aW, eX, cI, eY, cJ, aX, cK, aY, A, cL, cM, eZ, cN, e0, e1, cO int32
	var cP, cQ, cR, cS, cT, e2, cU, aZ, e3, cV, cW, l, cX, J, cY, cZ int32
	var c0, c1, an, c2, c3, c4, c5, c6, c7, c8, K, a0, c9, da, db, dc int32
	var e4, dd, e5, ao, de, df, dg, a1, L, dh, di, a2, dj, a3, dk, a4 int32
	var dl, ap, dm, dn, do, dp, a5, dq, a6, dr, a7, ds, aq, e6, dt, e7 int32
	var a8, e8, e9, du, fa, fb, fc, e, f int32
	var fd, fe int64
	dv = m.G0
	c = dv - 32
	m.G0 = c
	B = 2
	m.StepsLeft = b - 1
	dw = Fn14985(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	if dw != 0 {
		e = B
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn15005(m, l0, 22181856, l1+132)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	if dy != 0 {
		e = B
		f = c
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = dA + dB<<16
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if dC != 1346785840 {
		e = B
		f = c
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if 4 < uint32(dD) {
		e = B
		f = c
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if uint32(dE) < 58 {
		e = B
		f = c
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dF != 3338 {
		e = B
		f = c
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	m.StepsLeft = b - 1
	ar = Fn14985(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	if ar != 0 {
		e = ar
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn14984(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba != 0 {
		e = ba
		f = c
		goto a
	}
	bb = 8
	if 13106 < uint32(N) {
		e = bb
		f = c
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(uint32(bc-a9) <= uint32(N*5+2))|base.B2i32(uint32(bc) <= uint32(N*23+95)) != 0 {
		e = bb
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	if l2 < as {
		e = as
		f = c
		goto a
	}
	h = l2 & 65535
	if uint32(N) <= uint32(h) {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	m.StepsLeft = b - 1
	at = Fn14985(m, l0, dJ)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	if at != 0 {
		e = at
		f = c
		goto a
	}
	au = c + 12
	m.StepsLeft = b - 1
	dL = Fn14984(m, l0, au)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		e = bd
		f = c
		goto a
	}
	if uint32(dL) <= uint32(h) {
		e = 6
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn14986(m, l0, h*5)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	if av != 0 {
		e = av
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn14984(m, l0, au)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if be != 0 {
		e = be
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn15003(m, l0, au)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bg != 0 {
		e = bg
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = bf
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = O
	m.StepsLeft = b - 1
	aw = Fn14985(m, l0, bf)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	if aw != 0 {
		e = aw
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn14993(m, l0, O)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	if ax != 0 {
		e = ax
		f = c
		goto a
	}
	if uint32(O) < 13 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aa = 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ab = 24
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	u = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = (dS<<(uint(aa)%32) | dT<<(uint(ab)%32) | dU<<(uint(u)%32)) >> (uint(u) % 32)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = (dV<<(uint(aa)%32) | dW<<(uint(ab)%32) | dX<<(uint(u)%32)) >> (uint(u) % 32)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = (dY<<(uint(aa)%32) | dZ<<(uint(ab)%32) | d0<<(uint(u)%32)) >> (uint(u) % 32)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = (d1<<(uint(aa)%32) | d2<<(uint(ab)%32) | d3<<(uint(u)%32)) >> (uint(u) % 32)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bh = v & 4
	if bh != 0 {
		goto s
	}
	bk = 0
t:
	bl = v & 32
	if bl != 0 {
		goto u
	}
	bm = 14
v:
	bn = v & 16
	if bn != 0 {
		goto w
	}
	bo = 13
x:
	if uint32(O) < uint32(bk+bo) {
		goto d
	}
	bp = g + 13
	if bh == 0 {
		y = bp
		goto j
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if v&8 != 0 {
		goto y
	}
	br = bq
	C = g + 14
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = br
	if v&3 != 0 {
		y = C
		goto j
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	bs = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = (d5<<16 | d6<<24 | d7<<(uint(bs)%32)) >> (uint(bs) % 32)
	y = C + 3
j:
	if bn == 0 {
		goto A
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bl != 0 {
		goto B
	}
	bu = bt
	bv = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = bu
	ac = bv
D:
	P = g + O
	if v&64 == 0 {
		goto E
	}
	az = ac + 1
	if uint32(P) < uint32(az) {
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bw != 0 {
		goto F
	}
	bA = az
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = bA
H:
	bB = w + 5
	if uint32(P) < uint32(bB) {
		goto d
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bC = 8
	bD = ea | eb<<(uint(bC)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = bD
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = ec | (ed<<(uint(bC)%32) | ee<<16)
	if dI == 0 {
		goto g
	}
	if uint32(P) < uint32(w+6) {
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = ef<<16 | bD
g:
	m.StepsLeft = b - 1
	Fn14995(m, l0)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	if aC != 0 {
		e = aC
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+428)) = l1 + 424
	*(*int32)(unsafe.Add(a, uint32(l1)+424)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+288)) = Q
	m.StepsLeft = b - 1
	bE = Fn14985(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	if bE != 0 {
		e = bE
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn14993(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	if aE != 0 {
		e = aE
		f = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+436)) = i
	if uint32(ad) < 15 {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+296)) = ej | ek<<(uint(n)%32)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bF = el | em<<(uint(n)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+300)) = bF
	en = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bG = en | eo<<(uint(n)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+304)) = bG
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	*(*int32)(unsafe.Add(a, uint32(l1)+308)) = base.I32_extend16_s(bH<<(uint(n)%32) | int32(uint32(bH)>>(uint(n)%32)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+312)) = base.I32_extend16_s(bI<<(uint(n)%32) | int32(uint32(bI)>>(uint(n)%32)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1)+316)) = base.I32_extend16_s(bJ<<(uint(n)%32) | int32(uint32(bJ)>>(uint(n)%32)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+320)) = base.I32_extend16_s(bK<<(uint(n)%32) | int32(uint32(bK)>>(uint(n)%32)))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(i)+14)))
	D = bL & 255
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = D
	bM = i + 15
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	bN = 0
	if base.B2i32(bF == bN)|base.B2i32(bG == bN) != 0 {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	aF = D & 4
	if aF == 0 {
		goto I
	}
	bR = bM
J:
	s = i + ad
	if bL < 0 {
		goto K
	}
	T = bR
L:
	U = T + 3
	if uint32(s) < uint32(U) {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aK = eu | (ev<<8 | ew<<16)
	if aK != 0 {
		goto M
	}
	aN = U
N:
	F = aN + 1
	if uint32(s) < uint32(F) {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*int32)(unsafe.Add(a, uint32(l1)+392)) = x
	if uint32(s) < uint32(F+x<<1) {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	b7 = 0
	m.StepsLeft = b - 1
	aO = Fn14968(m, Q, 4, b7, x, b7, c+12)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+396)) = aO
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eE != 0 {
		I = l0
		d = l1
		j = c
		Z = h
		goto e
	}
	if x == 0 {
		k = F
		goto k
	}
	if x != 1 {
		goto O
	}
	aR = F
	cd = 0
P:
	ce = 2
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	cg = 8
	*(*int32)(unsafe.Add(a, uint32(aO+cd<<(uint(ce)%32)))) = base.I32_extend16_s(cf<<(uint(cg)%32) | int32(uint32(cf)>>(uint(cg)%32)))
	k = aR + ce
k:
	W = k + 8
	if uint32(s) < uint32(W) {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k + 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(l1)+400)) = eF
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k + 2
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+404)) = eG
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k + 4
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	aS = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+356)) = eH | eI<<(uint(aS)%32)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+344)) = eJ | eK<<(uint(aS)%32)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	X = eL | eM<<(uint(aS)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+408)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+412)) = W + aD - eN
	if X == 0 {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	ch = 1
	ci = int32(uint32(D)>>3) & ch
	cj = D & 16
	ck = 4
	cl = D & 32
	cm = 5
	cn = D & 2
	if cn != 0 {
		goto Q
	}
	co = ck
R:
	if uint32(s) < uint32(W+X*(ci|int32(uint32(aF)>>(uint(ch)%32))+int32(uint32(cj)>>(uint(ck)%32))+int32(uint32(cl)>>(uint(cm)%32))+co)) {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	cp = 0
	m.StepsLeft = b - 1
	cq = Fn14968(m, Q, 16, cp, X, cp, c+12)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = cq
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eP != 0 {
		I = l0
		d = l1
		j = c
		Z = h
		goto e
	}
	G = cq
	Y = W
	cr = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cn != 0 {
		goto T
	}
	ct = cs
	al = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if aF != 0 {
		goto V
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	cw = eR
	cx = al
W:
	*(*int32)(unsafe.Add(a, uint32(G+4))) = cw
	am = cx + ci
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cj != 0 {
		goto X
	}
	cz = cy
	H = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cl != 0 {
		goto Z
	}
	cC = H + 2
	cD = cB<<8 | cA
aa:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cD
	cE = cr - 1
	if cE != 0 {
		G = G + 16
		Y = cC
		cr = cE
		goto S
	}
	I = l0
	d = l1
	j = c
	Z = h
e:
	m.StepsLeft = b - 1
	Fn14995(m, I)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = eV
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aT
	if aT != 0 {
		e = aT
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(d)+408))
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU + cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = cG | cF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cH
	if aU == 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+416))
	aV = eW + 12
	aW = aU
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eX == 0 {
		goto ac
	}
	if aW != 0 {
		cJ = cH
		goto ad
	}
l:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if eY == 0 {
		goto ae
	}
	cJ = cG & -2
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if aX&1 != 0 {
		goto af
	}
	cK = 16
ag:
	aY = cJ | (aX^-1)&4 | cK
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	A = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if A != 0 {
		goto ah
	}
	cM = aY
ai:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if eZ != 0 {
		goto aj
	}
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+372))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cN
	if cN == 0 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e1
	fd = *(*int64)(unsafe.Add(a, uint32(d)+308))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(d)+316))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = fe
	cO = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(cQ)
	cR = base.I32_extend16_s(cP) - base.I32_extend16_s(cQ)
	cS = base.I32_div_u_s(cO&65535*12, int32(10))
	if base.I32_extend16_s(cS) < cR {
		goto an
	}
	cT = cS
ao:
	*(*uint16)(unsafe.Add(a, uint32(d)+74)) = uint16(cT)
	if A != 0 {
		goto ap
	}
	dd = aX
aq:
	if dd&4 == 0 {
		goto ar
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ao == 0 {
		goto as
	}
	de = ao & 3
	df = *(*int32)(unsafe.Add(a, uint32(d)+416))
	dg = 0
	if 4 <= uint32(ao) {
		goto at
	}
	do = dg
	dp = df
au:
	a5 = do
	dq = de
	a6 = dp + 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dr < a5 {
		goto aw
	}
	a7 = dr
ax:
	ds = dq - 1
	if ds != 0 {
		a5 = a7
		dq = ds
		a6 = a6 + 16
		goto av
	}
	aq = a7
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+76)) = uint16(aq)
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	*(*uint16)(unsafe.Add(a, uint32(d)+78)) = uint16(e6)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	e7 = base.I32_div_u_s(dt, int32(30))
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(e7)
	a8 = 0
	e8 = base.I32_div_u_s(dt, int32(10))
	e9 = a8 - e8
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 281489831782755
	m.StepsLeft = b - 1
	du = Fn14969(m, 22181672, a8, j+12, a8)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if fb == 0 {
		e = du
		f = j
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fc | 64
	e = du
	f = j
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
r:
	e = 6
	f = c
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	goto g
s:
	if v&8 != 0 {
		goto ay
	}
	ay = 1
az:
	bi = 3
	if v&bi != 0 {
		goto aA
	}
	bj = ay + bi
aB:
	bk = bj
	goto t
ay:
	ay = 2
	goto az
aA:
	bj = ay
	goto aB
u:
	bm = 15
	goto v
w:
	bo = bm
	goto x
y:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	br = base.I32_extend16_s(d4 | bq<<8)
	C = g + 15
	goto z
A:
	ac = y
	goto D
B:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bu = base.I32_extend16_s(d8 | bt<<8)
	bv = y + 2
	goto C
E:
	w = ac
	goto H
F:
	aA = az
	bx = bw
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = aA + 2
	if uint32(P) < uint32(by) {
		goto f
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = by + d9
	if uint32(P) < uint32(aB) {
		goto f
	}
	bz = bx - 1
	if bz != 0 {
		aA = aB
		bx = bz
		goto aC
	}
	bA = aB
	goto G
c:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8
	I = p
	d = q
	j = o
	Z = r
	goto e
I:
	if uint32(ad) < 17 {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+15)))
	bP = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+328)) = base.I32_extend16_s(bO<<(uint(bP)%32) | int32(uint32(bO)>>(uint(bP)%32)))
	bQ = i + 17
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ
	bR = bQ
	goto J
K:
	ae = c + 28
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	aH = aG + 1
	if uint32(s) < uint32(aH) {
		aI = aG
		aJ = 8
		goto m
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bS != 0 {
		goto aD
	}
	b0 = aH
aE:
	aI = b0
	aJ = 0
m:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI
	ah = aJ
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	if ah != 0 {
		I = l0
		d = l1
		j = c
		Z = h
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = et
	goto L
aD:
	R = aH
	bT = bS
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + 2
	if uint32(s) < uint32(S) {
		goto aG
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	af = S + ep
	if uint32(s) < uint32(af) {
		goto aH
	}
	bU = *(*int32)(unsafe.Add(a, _consts[33]))
	if bU == 0 {
		goto o
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	eq = *(*int32)(unsafe.Add(a, _consts[34]))
	if bV != eq {
		goto aI
	}
	bX = bU
aJ:
	m.StepsLeft = b - 1
	bY = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, S, af, l1+288)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto b
	}
	if bY != 0 {
		aI = S
		aJ = bY
		goto m
	}
o:
	bZ = bT - 1
	if bZ != 0 {
		R = af
		bT = bZ
		goto aF
	}
	b0 = af
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(ae))) = R
	ah = 8
	goto n
aH:
	*(*int32)(unsafe.Add(a, uint32(ae))) = S
	ah = 8
	goto n
aI:
	ag = 22181992
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bW == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bV != er {
		ag = ag + 8
		goto aK
	}
	bX = bW
	goto aJ
M:
	ai = aK + U
	if uint32(s) < uint32(ai) {
		p = l0
		q = l1
		o = c
		r = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	aL = aK
	t = U
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = t + 4
	if uint32(ai) < uint32(aM) {
		goto p
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	z = ex | ey<<8
	if base.B2i32(uint32(z) < 4)|base.B2i32(uint32(aL) < uint32(z)) != 0 {
		goto p
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	b2 = 8
	switch (b1<<(uint(b2)%32)|int32(uint32(b1)>>(uint(b2)%32)))&65535 - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
i:
	b6 = aL - z
	if b6 != 0 {
		aL = b6
		t = t + z
		goto aL
	}
p:
	aN = ai
	goto N
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	if aj != 0 {
		e = aj
		f = c
		goto a
	}
	goto i
aO:
	m.StepsLeft = b - 1
	eB = Fn15331(m, aM, z-4, Q, l1+376)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	aj = eB
	goto q
aN:
	if uint32(z) < 36 {
		goto i
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+14)))
	E = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+332)) = base.I32_extend16_s(b3<<(uint(E)%32) | int32(uint32(b3)>>(uint(E)%32)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = base.I32_extend16_s(b4<<(uint(E)%32) | int32(uint32(b4)>>(uint(E)%32)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+18)))
	*(*int32)(unsafe.Add(a, uint32(l1)+340)) = base.I32_extend16_s(b5<<(uint(E)%32) | int32(uint32(b5)>>(uint(E)%32)))
	goto i
aM:
	m.StepsLeft = b - 1
	ez = Fn15331(m, aM, z-4, Q, l1+372)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	aj = ez
	goto q
O:
	ak = F
	aP = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = aP + aO
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	V = 8
	*(*int32)(unsafe.Add(a, uint32(b8))) = base.I32_extend16_s(b9<<(uint(V)%32) | int32(uint32(b9)>>(uint(V)%32)))
	ca = 4
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	*(*int32)(unsafe.Add(a, uint32(b8+ca))) = base.I32_extend16_s(cb<<(uint(V)%32) | int32(uint32(cb)>>(uint(V)%32)))
	aQ = ak + ca
	cc = aP + V
	if x<<2&1016 != cc {
		ak = aQ
		aP = cc
		goto aP
	}
	if x&1 == 0 {
		k = aQ
		goto k
	}
	aR = aQ
	cd = x & 254
	goto P
Q:
	co = cm
	goto R
T:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	ct = eQ | cs<<8
	al = Y + 2
	goto U
V:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	cv = 8
	cw = base.I32_extend16_s(cu<<(uint(cv)%32) | int32(uint32(cu)>>(uint(cv)%32)))
	cx = al + 2
	goto W
X:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	cz = eS | cy<<8
	H = am + 2
	goto Y
Z:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	cC = H + 3
	cD = eT | (cA<<8 | cB<<16)
	goto aa
ac:
	cI = aW - 1
	if cI != 0 {
		aV = aV + 16
		aW = cI
		goto ab
	}
	goto l
ae:
	e = 3
	f = j
	goto a
af:
	cK = 32
	goto ag
ah:
	cL = aY | 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cL
	cM = cL
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM | 64
	goto ak
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e0
	goto am
an:
	cT = cR
	goto ao
ap:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cU = 0
	m.StepsLeft = b - 1
	aZ = Fn14968(m, e2, 16, cU, A, cU, j+24)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aZ
	cV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if cV != 0 {
		e = cV
		f = j
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+388))
	if A != 1 {
		goto aQ
	}
	K = aZ
	a0 = cW
aR:
	c9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(c9)
	da = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(da)
	db = 6
	dc = c9 << (uint(db) % 32)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = da << (uint(db) % 32)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dc
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+324))
	dd = e4
	goto aq
aQ:
	l = aZ
	cX = A & -2
	J = cW
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint16)(unsafe.Add(a, uint32(l+cY))) = uint16(cZ)
	c0 = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(J+c0)))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(c1)
	an = 6
	*(*int32)(unsafe.Add(a, uint32(l+8))) = cZ << (uint(an) % 32)
	c2 = *(*int32)(unsafe.Add(a, uint32(J+40)))
	*(*uint16)(unsafe.Add(a, uint32(l+16))) = uint16(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	*(*uint16)(unsafe.Add(a, uint32(l+18))) = uint16(c3)
	c4 = c1 << (uint(an) % 32)
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c4
	*(*int32)(unsafe.Add(a, uint32(l+c0))) = c4
	c5 = c2 << (uint(an) % 32)
	*(*int32)(unsafe.Add(a, uint32(l+28))) = c5
	*(*int32)(unsafe.Add(a, uint32(l+24))) = c3 << (uint(an) % 32)
	*(*int32)(unsafe.Add(a, uint32(l+20))) = c5
	c6 = J + 72
	c7 = l + 32
	c8 = cX - cY
	if c8 != 0 {
		l = c7
		cX = c8
		J = c6
		goto aT
	}
	if A&1 == 0 {
		goto aS
	}
	K = c7
	a0 = c6
	goto aR
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	aq = e5
	goto h
as:
	aq = 0
	goto h
at:
	a1 = dg
	L = df
	dh = ao & -4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if di < a1 {
		goto aV
	}
	a2 = di
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(L+20)))
	if dj < a2 {
		goto aX
	}
	a3 = dj
aY:
	dk = *(*int32)(unsafe.Add(a, uint32(L+36)))
	if dk < a3 {
		goto aZ
	}
	a4 = dk
a0:
	dl = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if dl < a4 {
		goto a1
	}
	ap = dl
a2:
	dm = L - -64
	dn = dh - 4
	if dn != 0 {
		a1 = ap
		L = dm
		dh = dn
		goto aU
	}
	if de == 0 {
		aq = ap
		goto h
	}
	do = ap
	dp = dm
	goto au
aV:
	a2 = a1
	goto aW
aX:
	a3 = a2
	goto aY
aZ:
	a4 = a3
	goto a0
a1:
	ap = a4
	goto a2
aw:
	a7 = a5
	goto ax
}
func Fn15737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, am, d, eR, u, eS, an, eT, eU, f, lW, g, lX, eV, lY, lZ int32
	var cU, eW, eX, eY, eZ, e0, e1, e2, cV, cW, e3, e4, e5, l4, l5, l6 int32
	var l7, cX, e6, ao, l8, e7, l9, e8, e9, cY, fa, ma, mb, fb, mc, fc int32
	var md, fd, fe, ff, l, fg, fh, me, fi, ap, mf, mg, fj, cZ, c0, fk int32
	var fl, fm, c1, c2, c3, c4, c5, c6, c7, c8, bB, c9, da, db, dc, dd int32
	var fn, aq, c, e, de, fo, df, fp, dg, mh, mi, fq, mj, dh, mk, fr int32
	var bC, bD, bE, B, C, D, E, ml, bF, fs, bG, ft, fu, fv, di, dj int32
	var dk, dl, fw, fx, fy, fz, dm, dn, do, dp, fA, mm, fB, mn, fC, mo int32
	var fD, mp, fE, fF, fG, fH, fI, fJ, fK, fL, v, fM, ar, fN, F, G int32
	var mq, mr, dq, H, ms, dr, I, fO, fP, mt, mu, ds, fQ, dt, du, mv int32
	var dv, bH, fR, dw, fS, bI, fT, fU, n, J, as, fV, fW, fX, fY, dx int32
	var bJ, dy, fZ, h, at, f0, f1, o, mw, f2, f3, mx, f4, f5, f6, f7 int32
	var f8, au, dz, K, av, bK, f9, my, ga, aw, gb, gc, gd, ge, gf, gg int32
	var gh, gi, mz, gj, gk, gl, bL, gm, gn, gp, gq, gr, dA, gs, bM, L int32
	var gt, ax, ay, gu, gv, az, gw, gx, bN, gy, gz, aA, bO, bP, gA, gB int32
	var dB, gC, bQ, bR, aB, dC, aC, aD, mA, gD, gE, gF, gG, gH, mB, N int32
	var gI, aE, aF, gJ, gK, aG, gL, gM, bS, gN, gO, aH, bT, bU, gP, gQ int32
	var dD, gR, bV, bW, aI, dE, aJ, aK, mC, gS, gT, gU, gV, gW, mD, gX int32
	var gY, mE, dF, gZ, O, g0, mF, dG, g1, g2, g3, g4, g5, g6, bX, g7 int32
	var g8, g9, dH, ha, hb, aL, dI, dJ, hc, hd, he, hf, hg, P, aM, hh int32
	var hi, hj, hk, dK, bY, dL, hl, i, aN, hm, hn, p, mG, ho, hp, mH int32
	var hq, hr, hs, ht, hu, aO, dM, Q, aP, bZ, hv, mI, hw, aQ, hx, hy int32
	var hz, hA, hB, hC, hD, hE, mJ, hF, hG, hH, b0, hI, hJ, hK, hL, hM int32
	var dN, hN, aR, hO, aS, b1, b2, b3, mK, hP, dO, mL, dP, dQ, b4, mM int32
	var dR, mN, dS, hQ, mO, mP, dT, dU, mQ, dV, hR, hS, hT, hU, hV, hW int32
	var hX, hY, R, S, hZ, aT, aU, h0, h1, aV, h2, h3, b5, h4, h5, aW int32
	var b6, b7, h6, h7, dW, h8, b8, b9, aX, dX, aY, aZ, mR, h9, ia, ib int32
	var ic, id, mS, T, ie, a0, a1, ig, ih, a2, ii, ij, ca, ik, il, a3 int32
	var cb, cc, im, in, dY, io, cd, ce, a4, dZ, a5, a6, mT, ip, iq, ir int32
	var is, it, mU, iu, iv, iw, cf, d0, ix, iy, iz, iA, cg, d1, iB, U int32
	var d2, d3, mV, mW, a7, iC, iD, iE, iF, iG, d4, iH, V, d5, d6, iI int32
	var iJ, iK, iL, iM, iN, W, a8, iO, iP, iQ, iR, d7, ch, d8, iS, j int32
	var a9, iT, iU, q, mX, iV, iW, mY, iX, iY, iZ, i0, i1, ba, d9, X int32
	var bb, ci, i2, mZ, i3, bc, i4, i5, i6, i7, i8, i9, ja, jb, m0, jc int32
	var jd, je, cj, jf, jg, jh, ji, jj, ea, jk, bd, jl, be, ck, cl, cm int32
	var cn, m1, jm, eb, m2, ec, ed, co, m3, ee, m4, ef, eg, m5, m6, eh int32
	var ei, m7, ej, jn, jo, jp, jq, jr, js, jt, Y, Z, ju, bf, bg, jv int32
	var jw, bh, jx, jy, cp, jz, jA, bi, cq, cr, jB, jC, ek, jD, cs, ct int32
	var bj, el, bk, bl, m8, jE, jF, jG, jH, jI, m9, aa, jJ, bm, bn, jK int32
	var jL, bo, jM, jN, cu, jO, jP, bp, cv, cw, jQ, jR, em, jS, cx, cy int32
	var bq, en, br, bs, na, jT, jU, jV, jW, jX, nb, jY, jZ, ab, w, cz int32
	var eo, k, nc, j0, j1, j2, j3, nd, j4, j5, j6, j7, ep, j8, j9, ka int32
	var kb, kc, kd, eq, er, es, et, eu, ev, ew, ke, kf, ex, kg, ey, kh int32
	var ki, ez, bt, x, eA, eB, cA, kj, eC, kk, kl, eD, km, eE, bu, eF int32
	var kn, ko, kp, kq, kr, eG, ks, kt, ku, cB, cC, ne, eH, bv, kv, kw int32
	var kx, ky, cD, kz, kA, nf, kB, kC, kD, ac, y, ad, ae, bw, cE, cF int32
	var ng, nh, z, A int32
	var bx, ni, nj, nk, nl, eI, eJ, eK, kE, nm, nn, no, np, kF, cG, kG int64
	var kH, nq, kI, kJ, cH, cI, cJ, kK, kL, kM, kN, kO, nr, ns, kP, kQ int64
	var kR, kS, nt, nu, kT, eL, eM, cK, kU, cL, by, bz, kV, kW, kX, kY int64
	var kZ, k0, k1, k2, k3, k4, k5, k6, k7, cM, k8, k9, nv, la, lb, cN int64
	var cO, cP, lc, ld, le, nw, nx, lf, lg, lh, li, ny, nz, lj, eN, cQ int64
	var eO, cR, bA, lk, af, r, s, eP, ll, eQ, lm, ln, lo, lp, lq, lr int64
	var ls, lt, lu, lv, ag, ah, ai, lw, lx, ly, lz, lA, lB, lC, lD, cS int64
	var lE, lF, nA, lG, lH, aj, ak, al, lI, lJ, lK, lL, lM, lN, nB, nC int64
	var lO, lP, lQ, lR, nD, nE, lS, nF, nG, nH, lT, cT, lU, lV, nI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mw, mx, my, mz, mB, mD, mG, mH, mI, mJ, mS, mU, mX, mY, mZ, m0
	_, _ = m9, nb
	t = 0
	am = m.G0
	d = am + -64
	m.G0 = d
	eR = 6
	if l1 == t {
		z = d
		A = eR
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		z = d
		A = eR
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eS != 0 {
		goto t
	}
	fb = t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fb
	mc = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fe
	ff = 6
	if base.B2i32(l3 == fe)|base.B2i32(uint32(l2-33) < 4294967265) != 0 {
		ac = ff
		y = d
		ad = t
		ae = t
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		goto v
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3)))
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	me = base.I32_div_u_s(int32(2147483647), fh)
	if uint32(me) < uint32(fg) {
		ac = 10
		y = d
		ad = l
		ae = t
		goto c
	}
	fi = 0
	m.StepsLeft = b - 1
	ap = Fn14915(m, l, 12, fi, fg*fh, fi, am+-20)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if mg != 0 {
		bw = d
		cE = l
		cF = ap
		goto e
	}
	fj = 19
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cZ == 0 {
		ac = fj
		y = d
		ad = l
		ae = ap
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c0 == 0 {
		ac = fj
		y = d
		ad = l
		ae = ap
		goto c
	}
	fk = l2 << 16
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fm != 0 {
		goto w
	}
	ez = d
	bt = cZ
	x = fk
	eA = c0
	eB = l
	cA = ap
	kj = fl
	eC = fd
	kk = fc
x:
	if eA <= 0 {
		bw = ez
		cE = eB
		cF = cA
		goto e
	}
	if eC != 0 {
		goto y
	}
	kl = -1
z:
	eD = cA
	km = 0
	eE = kj
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bt {
		goto B
	}
C:
	kD = km + 1
	if kD != eA {
		eD = eD + bt*12
		km = kD
		eE = bt + eE
		goto A
	}
	bw = ez
	cE = eB
	cF = cA
e:
	m.StepsLeft = b - 1
	Fn14912(m, cE, cF)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	z = bw
	A = nh
b:
	m.G0 = z - -64
	m.StepsLeft = b
	return A
t:
	an = eS
	eT = t
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	if eU != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	ao = Fn14957(m, u, 16, d)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e7 != 0 {
		z = d
		A = e7
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if e9 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn14912(m, u, an)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if e8 != 0 {
		an = e8
		eT = ao
		goto D
	}
	fb = ao
	goto u
E:
	f = eU
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch lW - 1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		z = d
		A = 6
		goto b
	}
M:
	goto F
p:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if e6 != 0 {
		f = e6
		goto I
	}
	goto M
q:
	if cX != 0 {
		z = d
		A = cX
		goto b
	}
	goto p
L:
	nm = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = no
	np = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = np
	m.StepsLeft = b - 1
	l6 = Fn15741(m, u, d, 32, am+-16)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cX = l6
	goto q
K:
	eI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eK
	cU = 1
	eW = base.I32_wrap_i64(eK) + (base.I32_wrap_i64(eI) - base.I32_wrap_i64(eJ)<<(uint(cU)%32))
	eX = 31
	eY = eW >> (uint(eX) % 32)
	eZ = eW ^ eY - eY
	kE = 32
	e0 = base.I32_wrap_i64(int64(uint64(eK)>>(uint(kE)%64))) + (base.I32_wrap_i64(int64(uint64(eI)>>(uint(kE)%64))) - base.I32_wrap_i64(int64(uint64(eJ)>>31))&-2)
	e1 = e0 >> (uint(eX) % 32)
	e2 = e0 ^ e1 - e1
	if uint32(e2) < uint32(eZ) {
		goto N
	}
	cV = e2
O:
	if 9 <= uint32(cV) {
		goto P
	}
	e5 = cU
Q:
	m.StepsLeft = b - 1
	l4 = Fn15740(m, u, d, e5, am+-16)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	cX = l4
	goto q
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	g = Fn14957(m, u, 40, d)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	if eV != 0 {
		z = d
		A = eV
		goto b
	}
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bx
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(g))) = bx
	lY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = lY
	ni = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = nl
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = lZ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	goto p
a:
	m.StepsLeft = b
	return 0
N:
	cV = eZ
	goto O
P:
	cW = cV
	e3 = cU
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = e3 << 1
	if 35 < uint32(cW) {
		cW = int32(uint32(cW) >> 2)
		e3 = e4
		goto R
	}
	e5 = e4
	goto Q
G:
	cY = e9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cY)+36))
	m.StepsLeft = b - 1
	Fn14912(m, u, cY)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if fa != 0 {
		cY = fa
		goto S
	}
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = ac
	bw = y
	cE = ad
	cF = ae
	goto e
v:
	ac = ff
	y = d
	ad = 0
	ae = t
	goto c
w:
	c1 = l2
	c2 = d
	c3 = cZ
	c4 = fk
	c5 = c0
	c6 = l
	c7 = ap
	c8 = fl
	bB = fm
	c9 = md
	da = fd
	db = am + -55
	dc = fc
	dd = base.B2i32(mc == 1)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if fn != 0 {
		goto U
	}
	kd = c1
	eq = c2
	er = c3
	es = c4
	et = c5
	eu = c6
	ev = c7
	ew = c8
	ke = bB
	kf = c9
	ex = da
	kg = db
	ey = dc
	kh = dd
V:
	ki = *(*int32)(unsafe.Add(a, uint32(ke)+12))
	if ki != 0 {
		c1 = kd
		c2 = eq
		c3 = er
		c4 = es
		c5 = et
		c6 = eu
		c7 = ev
		c8 = ew
		bB = ki
		c9 = kf
		da = ex
		db = kg
		dc = ey
		dd = kh
		goto T
	}
	ez = eq
	bt = er
	x = es
	eA = et
	eB = eu
	cA = ev
	kj = ew
	eC = ex
	kk = ey
	goto x
U:
	aq = c1
	c = c2
	e = fn
	de = c3
	fo = c4
	df = c5
	fp = c6
	dg = c7
	mh = c8
	mi = bB
	fq = c9
	mj = da
	dh = db
	mk = dc
	fr = dd
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ml = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch ml - 1 {
	case 0:
		dm = E
		dn = D
		do = E
		dp = D
		goto r
	case 1:
		di = C
		dj = B
		dk = B
		dl = C
		goto s
	case 2:
		goto X
	default:
		fE = bE
		fF = bE
		fG = bE
		fH = bE
	}
Y:
	fI = fE - aq
	fJ = aq + fF
	if fJ <= fI {
		goto Z
	}
	fK = aq + fG
	fL = fH - aq
	v = fI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL < fK {
		goto ab
	}
ac:
	kb = v + 1
	if kb < fJ {
		v = kb
		goto aa
	}
Z:
	kc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if kc != 0 {
		e = kc
		goto W
	}
	kd = aq
	eq = c
	er = de
	es = fo
	et = df
	eu = fp
	ev = dg
	ew = mh
	ke = mi
	kf = fq
	ex = mj
	kg = dh
	ey = mk
	kh = fr
	goto V
r:
	if dn < bC {
		goto ad
	}
	fA = dn
ae:
	mm = base.I32_div_s(fA+63, int32(64))
	if bC < dp {
		goto af
	}
	fB = dp
ag:
	mn = base.I32_div_s(fB-63, int32(64))
	if do < bD {
		goto ah
	}
	fC = do
ai:
	mo = base.I32_div_s(fC+63, int32(64))
	if bD < dm {
		goto aj
	}
	fD = dm
ak:
	mp = base.I32_div_s(fD-63, int32(64))
	fE = mn
	fF = mm
	fG = mo
	fH = mp
	goto Y
s:
	if D < dk {
		goto al
	}
	fw = dk
am:
	if E < dl {
		goto an
	}
	fx = dl
ao:
	if dj < D {
		goto ap
	}
	fy = dj
aq:
	if di < E {
		goto ar
	}
	fz = di
as:
	dm = fx
	dn = fy
	do = fz
	dp = fw
	goto r
X:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if B < bF {
		goto at
	}
	fs = bF
au:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if C < bG {
		goto av
	}
	ft = bG
aw:
	if bF < B {
		goto ax
	}
	fu = bF
ay:
	if bG < C {
		goto az
	}
	fv = bG
aA:
	di = fv
	dj = fu
	dk = fs
	dl = ft
	goto s
at:
	fs = B
	goto au
av:
	ft = C
	goto aw
ax:
	fu = B
	goto ay
az:
	fv = C
	goto aA
al:
	fw = D
	goto am
an:
	fx = E
	goto ao
ap:
	fy = D
	goto aq
ar:
	fz = E
	goto as
ad:
	fA = bC
	goto ae
af:
	fB = bC
	goto ag
ah:
	fC = bD
	goto ai
aj:
	fD = bD
	goto ak
aB:
	ac = 6
	y = c
	ad = fp
	ae = dg
	goto c
ab:
	if fq != 0 {
		goto aC
	}
	fM = df + (v ^ -1)
aD:
	ar = v<<6 | 32
	fN = ar << 10
	F = fL
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(F|v < 0)|base.B2i32(de <= F)|base.B2i32(df <= v) != 0 {
		goto d
	}
	G = F<<6 | 32
	mq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch mq - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		goto aB
	}
aC:
	fM = v
	goto aD
d:
	ka = F + 1
	if ka < fK {
		F = ka
		goto aE
	}
	goto ac
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if fo < w {
		goto d
	}
	if fr != 0 {
		goto aI
	}
	eo = cz
aJ:
	k = dg + fM*de*12 + F*12
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if nc != 0 {
		goto aK
	}
aL:
	j9 = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+9)) = uint16(j9)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(j9)
	goto d
aH:
	iw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ix = 1
	iy = iw + (cf - d0<<(uint(ix)%32))
	iz = 6
	iA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iB = iA + (cg - d1<<(uint(ix)%32))
	U = 3
	d2 = (d0 - cf) * U
	d3 = (d1 - cg) * U
	eN = base.I64_extend_i32_s(iy * U)
	mV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = base.I64_extend_i32_s(mV + ((d0-iw)*U - cf))
	eO = base.I64_extend_i32_s(iB * U)
	mW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = base.I64_extend_i32_s(mW + ((d1-iA)*U - cg))
	a7 = 0
	iC = a7
	iD = 2147483647
	iE = a7
	iF = a7
	iG = a7
	d4 = a7
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = iC
	V = d4 << 14
	d5 = iD
	d6 = 0
	iI = iE
	iJ = iF
	iK = iG
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = base.I64_extend_i32_u(V)
	lk = bA * base.I64_extend_i32_s(d2)
	af = 63
	r = 32768
	s = 16
	eP = int64(uint64(bA*bA+r) >> (uint(s) % 64))
	ll = 4294967295
	eQ = eP & ll
	lm = eQ * eN
	ln = int64(uint64(bA*eQ+r)>>(uint(s)%64)) & ll
	lo = ln * cQ
	iL = cf + base.I32_wrap_i64(int64(uint64(lk+lk>>(uint(af)%64)+r)>>(uint(s)%64))) + base.I32_wrap_i64(int64(uint64(lm+lm>>(uint(af)%64)+r)>>(uint(s)%64))) + base.I32_wrap_i64(int64(uint64(lo+lo>>(uint(af)%64)+r)>>(uint(s)%64)))
	iM = 10
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (iL - ar) << (uint(iM) % 32)
	lp = cR * ln
	lq = eO * eQ
	lr = bA * base.I64_extend_i32_s(d3)
	iN = base.I32_wrap_i64(int64(uint64(lp+lp>>(uint(af)%64)+r)>>(uint(s)%64))) + (base.I32_wrap_i64(int64(uint64(lq+lq>>(uint(af)%64)+r)>>(uint(s)%64))) + (cg + base.I32_wrap_i64(int64(uint64(lr+lr>>(uint(af)%64)+r)>>(uint(s)%64)))))
	*(*int32)(unsafe.Add(a, uint32(c))) = (iN - G) << (uint(iM) % 32)
	if c == 0 {
		goto aO
	}
	ls = *(*int64)(unsafe.Add(a, uint32(c)))
	lt = int64(uint64(ls) >> 32)
	W = base.I32_wrap_i64(lt)
	a8 = base.I32_wrap_i64(ls)
	if a8 == 0 {
		goto aP
	}
	iP = a8 >> 31
	iQ = a8 ^ iP - iP
	if lt == 0 {
		goto aQ
	}
	iR = W >> 31
	d7 = iQ | (W ^ iR - iR)
	ch = base.I32_clz(d7)
	d8 = ch - 2
	if uint32(d7) <= 1073741823 {
		goto aR
	}
	iS = 2 - ch
	j = W >> (uint(iS) % 32)
	a9 = a8 >> (uint(iS) % 32)
aS:
	iT = 0
	iU = iT - j
	q = iT - a9
	if a9 < j {
		goto aT
	}
	mY = base.B2i32(j < q)
	if j < q {
		goto aU
	}
	iX = j
aV:
	if j < q {
		goto aW
	}
	iY = a9
aX:
	iZ = iX
	i0 = iY
aY:
	i1 = 1
	ba = i1
	d9 = i0
	X = iZ
	bb = i1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 0
	i2 = (ba + d9) >> (uint(bb) % 32)
	mZ = base.B2i32(ci < X)
	if ci < X {
		goto a0
	}
	i3 = i2
a1:
	bc = X + i3
	i4 = 0
	i5 = (ba + X) >> (uint(bb) % 32)
	if ci < X {
		goto a2
	}
	i6 = i4 - i5
a3:
	i7 = d9 + i6
	i8 = 1
	i9 = ba << (uint(i8) % 32)
	ja = bb + i8
	jb = (i7 + i9) >> (uint(ja) % 32)
	m0 = base.B2i32(0 < bc)
	if 0 < bc {
		goto a4
	}
	jc = jb
a5:
	jd = (bc + i9) >> (uint(ja) % 32)
	if 0 < bc {
		goto a6
	}
	je = 0 - jd
a7:
	cj = i7 + je
	jf = 2
	jg = bb + jf
	if jg != 23 {
		ba = ba << (uint(jf) % 32)
		d9 = cj
		X = bc + jc
		bb = jg
		goto aZ
	}
	jh = 0
	ji = cj >> 31
	jj = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cj^ji-ji)*3688454934+1073741824) >> 32))
	if cj < jh {
		goto a8
	}
	ea = jj
a9:
	if uint32(d7) <= 536870911 {
		goto ba
	}
	jk = ea << (uint(2-ch) % 32)
bb:
	bd = jk
g:
	if bd < d5 {
		goto bc
	}
	be = iH
	ck = d5
	cl = iI
	cm = iJ
	cn = iK
bd:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)))
	jm = 1024
	eb = base.I32_div_s(m1, jm)
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = base.I32_div_s(m2, jm)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ec
	lu = eP * 3 & 4294967295
	lv = lu * cQ
	ag = 63
	ah = 32768
	ai = 16
	lw = base.I64_extend_i32_u(V << 1)
	lx = lw * eN
	ed = base.I32_wrap_i64(int64(uint64(lv+lv>>(uint(ag)%64)+ah)>>(uint(ai)%64))) + (d2 + base.I32_wrap_i64(int64(uint64(lx+lx>>(uint(ag)%64)+ah)>>(uint(ai)%64))))
	co = 64
	m3 = base.I32_div_s(ec*ed, co)
	ly = lu * cR
	lz = lw * eO
	ee = base.I32_wrap_i64(int64(uint64(ly+ly>>(uint(ag)%64)+ah)>>(uint(ai)%64))) + (d3 + base.I32_wrap_i64(int64(uint64(lz+lz>>(uint(ag)%64)+ah)>>(uint(ai)%64))))
	m4 = base.I32_div_s(eb*ee, co)
	ef = m3 + m4
	eg = 6
	lA = base.I64_extend_i32_u(V * eg)
	lB = lA * cR
	m5 = base.I32_div_s(eb*(iB*iz+base.I32_wrap_i64(int64(uint64(lB+lB>>(uint(ag)%64)+ah)>>(uint(ai)%64)))), co)
	lC = cQ * lA
	m6 = base.I32_div_s(ec*(iy*iz+base.I32_wrap_i64(int64(uint64(lC+lC>>(uint(ag)%64)+ah)>>(uint(ai)%64)))), co)
	eh = int32(uint32(ee*ee)>>(uint(eg)%32)) + int32(uint32(ed*ed)>>(uint(eg)%32)) + m5 + m6
	ei = 0
	lD = base.I64_extend_i32_s(eh)
	m7 = base.B2i32(eh < ei)
	if eh < ei {
		goto be
	}
	cS = lD
bf:
	if cS == 0 {
		goto bg
	}
	lE = base.I64_extend_i32_s(ef)
	if ef < 0 {
		goto bh
	}
	lF = lE
bi:
	nA = base.I64_div_u_s(lF<<16+int64(uint64(cS)>>1), cS)
	ej = base.I32_wrap_i64(nA)
bj:
	if base.B2i32(ef < 0)^m7 != 0 {
		goto bk
	}
	jn = ej
bl:
	jo = V - jn
	if uint32(jo) <= 65536 {
		goto bm
	}
bn:
	jp = d4 + 1
	if jp != 5 {
		iC = be
		iD = ck
		iE = cl
		iF = cm
		iG = cn
		d4 = jp
		goto aM
	}
	lG = base.I64_extend_i32_u(be << 1)
	lH = lG * eO
	aj = 63
	ak = 32768
	al = 16
	lI = base.I64_extend_i32_s(cm * 3)
	lJ = cR * lI
	jq = base.I32_wrap_i64(int64(uint64(lH+lH>>(uint(aj)%64)+ak)>>(uint(al)%64))) + (d3 + base.I32_wrap_i64(int64(uint64(lJ+lJ>>(uint(aj)%64)+ak)>>(uint(al)%64))))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jq
	lK = lG * eN
	lL = cQ * lI
	jr = base.I32_wrap_i64(int64(uint64(lK+lK>>(uint(aj)%64)+ak)>>(uint(al)%64))) + (d2 + base.I32_wrap_i64(int64(uint64(lL+lL>>(uint(aj)%64)+ak)>>(uint(al)%64))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jr
	js = cn - G<<10
	lM = base.I64_extend_i32_s(jr) * base.I64_extend_i32_s(js)
	jt = cl - fN
	lN = base.I64_extend_i32_s(jq) * base.I64_extend_i32_s(jt)
	if be&-65537 == 0 {
		goto bo
	}
	jY = 65536
bp:
	if base.I32_wrap_i64(int64(uint64(lM+lM>>(uint(aj)%64)+ak)>>(uint(al)%64))) < base.I32_wrap_i64(int64(uint64(lN+lN>>(uint(aj)%64)+ak)>>(uint(al)%64))) {
		goto bq
	}
	jZ = -1
br:
	ab = jY
	w = ck
	cz = jZ
	goto f
aG:
	mE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = 1
	g0 = mE + (dF - gZ<<(uint(O)%32))
	mF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g2 = mF + (dG - g1<<(uint(O)%32))
	g3 = gZ - dF
	g4 = g3 << (uint(O) % 32)
	g5 = g1 - dG
	g6 = g5 << (uint(O) % 32)
	eL = base.I64_extend_i32_s(g0)
	eM = base.I64_extend_i32_s(g2)
	bX = 0
	g7 = bX
	g8 = 2147483647
	g9 = bX
	dH = bX
	ha = bX
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = g7
	aL = dH << 14
	dI = g8
	dJ = 0
	hc = g9
	hd = ha
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = base.I64_extend_i32_u(aL)
	kU = cK * base.I64_extend_i32_s(g4)
	cL = 63
	by = 32768
	bz = 16
	kV = int64(uint64(cK*cK+by)>>(uint(bz)%64)) & 4294967295
	kW = kV * eL
	he = dF + base.I32_wrap_i64(int64(uint64(kU+kU>>(uint(cL)%64)+by)>>(uint(bz)%64))) + base.I32_wrap_i64(int64(uint64(kW+kW>>(uint(cL)%64)+by)>>(uint(bz)%64)))
	hf = 10
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (he - ar) << (uint(hf) % 32)
	kX = eM * kV
	kY = cK * base.I64_extend_i32_s(g6)
	hg = base.I32_wrap_i64(int64(uint64(kX+kX>>(uint(cL)%64)+by)>>(uint(bz)%64))) + (dG + base.I32_wrap_i64(int64(uint64(kY+kY>>(uint(cL)%64)+by)>>(uint(bz)%64))))
	*(*int32)(unsafe.Add(a, uint32(c))) = (hg - G) << (uint(hf) % 32)
	if c == 0 {
		goto bu
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(c)))
	k0 = int64(uint64(kZ) >> 32)
	P = base.I32_wrap_i64(k0)
	aM = base.I32_wrap_i64(kZ)
	if aM == 0 {
		goto bv
	}
	hi = aM >> 31
	hj = aM ^ hi - hi
	if k0 == 0 {
		goto bw
	}
	hk = P >> 31
	dK = hj | (P ^ hk - hk)
	bY = base.I32_clz(dK)
	dL = bY - 2
	if uint32(dK) <= 1073741823 {
		goto bx
	}
	hl = 2 - bY
	i = P >> (uint(hl) % 32)
	aN = aM >> (uint(hl) % 32)
by:
	hm = 0
	hn = hm - i
	p = hm - aN
	if aN < i {
		goto bz
	}
	mH = base.B2i32(i < p)
	if i < p {
		goto bA
	}
	hq = i
bB:
	if i < p {
		goto bC
	}
	hr = aN
bD:
	hs = hq
	ht = hr
bE:
	hu = 1
	aO = hu
	dM = ht
	Q = hs
	aP = hu
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 0
	hv = (aO + dM) >> (uint(aP) % 32)
	mI = base.B2i32(bZ < Q)
	if bZ < Q {
		goto bG
	}
	hw = hv
bH:
	aQ = Q + hw
	hx = 0
	hy = (aO + Q) >> (uint(aP) % 32)
	if bZ < Q {
		goto bI
	}
	hz = hx - hy
bJ:
	hA = dM + hz
	hB = 1
	hC = aO << (uint(hB) % 32)
	hD = aP + hB
	hE = (hA + hC) >> (uint(hD) % 32)
	mJ = base.B2i32(0 < aQ)
	if 0 < aQ {
		goto bK
	}
	hF = hE
bL:
	hG = (aQ + hC) >> (uint(hD) % 32)
	if 0 < aQ {
		goto bM
	}
	hH = 0 - hG
bN:
	b0 = hA + hH
	hI = 2
	hJ = aP + hI
	if hJ != 23 {
		aO = aO << (uint(hI) % 32)
		dM = b0
		Q = aQ + hF
		aP = hJ
		goto bF
	}
	hK = 0
	hL = b0 >> 31
	hM = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b0^hL-hL)*3688454934+1073741824) >> 32))
	if b0 < hK {
		goto bO
	}
	dN = hM
bP:
	if uint32(dK) <= 536870911 {
		goto bQ
	}
	hN = dN << (uint(2-bY) % 32)
bR:
	aR = hN
h:
	if aR < dI {
		goto bS
	}
	aS = hb
	b1 = dI
	b2 = hc
	b3 = hd
bT:
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	hP = 1024
	dO = base.I32_div_s(mK, hP)
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	mL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = base.I32_div_s(mL, hP)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dP
	k1 = base.I64_extend_i32_u(aL << 1)
	k2 = k1 * eL
	k3 = 63
	k4 = 32768
	k5 = 16
	dQ = g4 + base.I32_wrap_i64(int64(uint64(k2+k2>>(uint(k3)%64)+k4)>>(uint(k5)%64)))
	b4 = 64
	mM = base.I32_div_s(dP*dQ, b4)
	k6 = k1 * eM
	dR = g6 + base.I32_wrap_i64(int64(uint64(k6+k6>>(uint(k3)%64)+k4)>>(uint(k5)%64)))
	mN = base.I32_div_s(dO*dR, b4)
	dS = mM + mN
	hQ = 6
	mO = base.I32_div_s(dO*(g2<<(uint(O)%32)), b4)
	mP = base.I32_div_s(dP*(g0<<(uint(O)%32)), b4)
	dT = int32(uint32(dR*dR)>>(uint(hQ)%32)) + int32(uint32(dQ*dQ)>>(uint(hQ)%32)) + mO + mP
	dU = 0
	k7 = base.I64_extend_i32_s(dT)
	mQ = base.B2i32(dT < dU)
	if dT < dU {
		goto bU
	}
	cM = k7
bV:
	if cM == 0 {
		goto bW
	}
	k8 = base.I64_extend_i32_s(dS)
	if dS < 0 {
		goto bX
	}
	k9 = k8
bY:
	nv = base.I64_div_u_s(k9<<16+int64(uint64(cM)>>1), cM)
	dV = base.I32_wrap_i64(nv)
bZ:
	if base.B2i32(dS < 0)^mQ != 0 {
		goto b0
	}
	hR = dV
b1:
	hS = aL - hR
	if uint32(hS) <= 65536 {
		goto b2
	}
b3:
	hT = dH + 1
	if hT != 5 {
		g7 = aS
		g8 = b1
		g9 = b2
		dH = hT
		ha = b3
		goto bs
	}
	la = base.I64_extend_i32_s(aS)
	lb = eM * la
	cN = 63
	cO = 32768
	cP = 16
	hU = 1
	hV = (g5 + base.I32_wrap_i64(int64(uint64(lb+lb>>(uint(cN)%64)+cO)>>(uint(cP)%64)))) << (uint(hU) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hV
	lc = eL * la
	hW = (g3 + base.I32_wrap_i64(int64(uint64(lc+lc>>(uint(cN)%64)+cO)>>(uint(cP)%64)))) << (uint(hU) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hW
	hX = b3 - G<<10
	ld = base.I64_extend_i32_s(hW) * base.I64_extend_i32_s(hX)
	hY = b2 - fN
	le = base.I64_extend_i32_s(hV) * base.I64_extend_i32_s(hY)
	if aS&-65537 == 0 {
		goto b4
	}
	iu = 65536
b5:
	if base.I32_wrap_i64(int64(uint64(ld+ld>>(uint(cN)%64)+cO)>>(uint(cP)%64))) < base.I32_wrap_i64(int64(uint64(le+le>>(uint(cN)%64)+cO)>>(uint(cP)%64))) {
		goto b6
	}
	iv = -1
b7:
	ab = iu
	w = b1
	cz = iv
	goto f
aF:
	mr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	H = mr - dq
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ms = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = ms - dr
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	fO = 65536
	fP = 64
	mt = base.I32_div_s(I*(ar-dr), fP)
	mu = base.I32_div_s(H*(G-dq), fP)
	ds = mt + mu
	fQ = 6
	dt = int32(uint32(I*I)>>(uint(fQ)%32)) + int32(uint32(H*H)>>(uint(fQ)%32))
	du = 0
	kF = base.I64_extend_i32_s(dt)
	mv = base.B2i32(dt < du)
	if dt < du {
		goto b8
	}
	cG = kF
b9:
	if cG == 0 {
		goto ca
	}
	kG = base.I64_extend_i32_s(ds)
	if ds < 0 {
		goto cb
	}
	kH = kG
cc:
	nq = base.I64_div_u_s(kH<<16+int64(uint64(cG)>>1), cG)
	dv = base.I32_wrap_i64(nq)
cd:
	if base.B2i32(ds < 0)^mv != 0 {
		goto ce
	}
	bH = dv
cf:
	fR = 0
	if fR < bH {
		goto cg
	}
	dw = fR
ch:
	if 65536 <= dw {
		goto ci
	}
	fS = dw
cj:
	kI = base.I64_extend_i32_u(fS)
	bI = 10
	kJ = kI * base.I64_extend_i32_s(I<<(uint(bI)%32))
	cH = 63
	cI = 32768
	cJ = 16
	fT = base.I32_wrap_i64(int64(uint64(kJ+kJ>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) + (dr-ar)<<(uint(bI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fT
	kK = kI * base.I64_extend_i32_s(H<<(uint(bI)%32))
	fU = base.I32_wrap_i64(int64(uint64(kK+kK>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) + (dq-G)<<(uint(bI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	kL = base.I64_extend_i32_s(fU) * base.I64_extend_i32_s(I)
	kM = base.I64_extend_i32_s(fT) * base.I64_extend_i32_s(H)
	n = c + 48
	if n == 0 {
		goto ck
	}
	kN = *(*int64)(unsafe.Add(a, uint32(n)))
	kO = int64(uint64(kN) >> 32)
	J = base.I32_wrap_i64(kO)
	as = base.I32_wrap_i64(kN)
	if as == 0 {
		goto cl
	}
	fW = as >> 31
	fX = as ^ fW - fW
	if kO == 0 {
		goto cm
	}
	fY = J >> 31
	dx = fX | (J ^ fY - fY)
	bJ = base.I32_clz(dx)
	dy = bJ - 2
	if uint32(dx) <= 1073741823 {
		goto cn
	}
	fZ = 2 - bJ
	h = J >> (uint(fZ) % 32)
	at = as >> (uint(fZ) % 32)
co:
	f0 = 0
	f1 = f0 - h
	o = f0 - at
	if at < h {
		goto cp
	}
	mx = base.B2i32(h < o)
	if h < o {
		goto cq
	}
	f4 = h
cr:
	if h < o {
		goto cs
	}
	f5 = at
ct:
	f6 = f4
	f7 = f5
cu:
	f8 = 1
	au = f8
	dz = f7
	K = f6
	av = f8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 0
	f9 = (au + dz) >> (uint(av) % 32)
	my = base.B2i32(bK < K)
	if bK < K {
		goto cw
	}
	ga = f9
cx:
	aw = K + ga
	gb = 0
	gc = (au + K) >> (uint(av) % 32)
	if bK < K {
		goto cy
	}
	gd = gb - gc
cz:
	ge = dz + gd
	gf = 1
	gg = au << (uint(gf) % 32)
	gh = av + gf
	gi = (ge + gg) >> (uint(gh) % 32)
	mz = base.B2i32(0 < aw)
	if 0 < aw {
		goto cA
	}
	gj = gi
cB:
	gk = (aw + gg) >> (uint(gh) % 32)
	if 0 < aw {
		goto cC
	}
	gl = 0 - gk
cD:
	bL = ge + gl
	gm = 2
	gn = av + gm
	if gn != 23 {
		au = au << (uint(gm) % 32)
		dz = bL
		K = aw + gj
		av = gn
		goto cv
	}
	gp = 0
	gq = bL >> 31
	gr = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bL^gq-gq)*3688454934+1073741824) >> 32))
	if bL < gp {
		goto cE
	}
	dA = gr
cF:
	if uint32(dx) <= 536870911 {
		goto cG
	}
	gs = dA << (uint(2-bJ) % 32)
cH:
	bM = gs
i:
	if 65535 <= uint32(bH-1) {
		goto cI
	}
	gX = fO
cJ:
	if base.I32_wrap_i64(int64(uint64(kL+kL>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) < base.I32_wrap_i64(int64(uint64(kM+kM>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) {
		goto cK
	}
	gY = -1
cL:
	ab = gX
	w = bM
	cz = gY
	goto f
b8:
	cG = 0 - kF
	goto b9
ca:
	dv = 2147483647
	goto cd
cb:
	kH = 0 - kG
	goto cc
ce:
	bH = du - dv
	goto cf
cg:
	dw = bH
	goto ch
ci:
	fS = fO
	goto cj
ck:
	bM = 0
	goto i
cl:
	fV = J >> 31
	bM = J ^ fV - fV
	goto i
cm:
	gs = fX
	goto cH
cn:
	h = J << (uint(dy) % 32)
	at = as << (uint(dy) % 32)
	goto co
cp:
	mw = base.B2i32(o < h)
	if o < h {
		goto cM
	}
	f2 = f1
cN:
	if o < h {
		goto cO
	}
	f3 = o
cP:
	f6 = f2
	f7 = f3
	goto cu
cM:
	f2 = o
	goto cN
cO:
	f3 = h
	goto cP
cq:
	f4 = at
	goto cr
cs:
	f5 = f1
	goto ct
cw:
	ga = bK - f9
	goto cx
cy:
	gd = gc
	goto cz
cA:
	gj = gb - gi
	goto cB
cC:
	gl = gk
	goto cD
cE:
	dA = gp - gr
	goto cF
cG:
	bM = int32(int64(dA)+int64(int32(1)<<(uint(bJ-3)%32))) >> (uint(dy) % 32)
	goto i
cI:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gt = L >> 31
	ax = L ^ gt - gt
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		goto cQ
	}
	gv = ay >> 31
	az = ay ^ gv - gv
	if L == 0 {
		goto cR
	}
	gx = 1
	if uint32(ax) < uint32(az) {
		goto cS
	}
	bN = ax + int32(uint32(az)>>(uint(gx)%32))
cT:
	gy = base.I32_clz(bN)
	if uint32(bN) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(gy)%32))) {
		goto cU
	}
	gz = -16
cV:
	aA = gz + gy
	if 0 < aA {
		goto cW
	}
	dB = 0 - aA
	gC = int32(uint32(bN) >> (uint(dB) % 32))
	bQ = int32(uint32(ax) >> (uint(dB) % 32))
	bR = int32(uint32(az) >> (uint(dB) % 32))
cX:
	aB = 65536 - gC
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 16
	aC = aB*bR>>(uint(dC)%32) + bR
	aD = aB*bQ>>(uint(dC)%32) + bQ
	mA = base.I32_div_s(aC*aC+aD*aD, int32(-512))
	gD = mA * ((aB + 65536) >> 8)
	if 65535 < gD {
		aB = int32(uint32(gD)>>(uint(dC)%32)) + aB
		goto cY
	}
	gE = 0
	if L < gE {
		goto cZ
	}
	gF = aD
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gF
	gG = 0
	if ay < gG {
		goto c1
	}
	gH = aC
c2:
	*(*int32)(unsafe.Add(a, uint32(c))) = gH
	mB = base.I32_div_s(bR*aC+bQ*aD, int32(65536))
	if !(0 < aA) {
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gI = N >> 31
	aE = N ^ gI - gI
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF == 0 {
		goto c3
	}
	gK = aF >> 31
	aG = aF ^ gK - gK
	if N == 0 {
		goto c4
	}
	gM = 1
	if uint32(aE) < uint32(aG) {
		goto c5
	}
	bS = aE + int32(uint32(aG)>>(uint(gM)%32))
c6:
	gN = base.I32_clz(bS)
	if uint32(bS) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(gN)%32))) {
		goto c7
	}
	gO = -16
c8:
	aH = gO + gN
	if 0 < aH {
		goto c9
	}
	dD = 0 - aH
	gR = int32(uint32(bS) >> (uint(dD) % 32))
	bV = int32(uint32(aE) >> (uint(dD) % 32))
	bW = int32(uint32(aG) >> (uint(dD) % 32))
da:
	aI = 65536 - gR
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 16
	aJ = aI*bW>>(uint(dE)%32) + bW
	aK = aI*bV>>(uint(dE)%32) + bV
	mC = base.I32_div_s(aJ*aJ+aK*aK, int32(-512))
	gS = mC * ((aI + 65536) >> 8)
	if 65535 < gS {
		aI = int32(uint32(gS)>>(uint(dE)%32)) + aI
		goto db
	}
	gT = 0
	if N < gT {
		goto dc
	}
	gU = aK
dd:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gU
	gV = 0
	if aF < gV {
		goto de
	}
	gW = aJ
df:
	*(*int32)(unsafe.Add(a, uint32(n))) = gW
	mD = base.I32_div_s(bW*aJ+bV*aK, int32(65536))
	if !(0 < aH) {
	}
k:
	nr = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	ns = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	kP = nr * ns
	kQ = 63
	kR = 32768
	kS = 16
	nt = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	nu = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	kT = nt * nu
	gX = base.I32_wrap_i64(int64(uint64(kP+kP>>(uint(kQ)%64)+kR)>>(uint(kS)%64))) - base.I32_wrap_i64(int64(uint64(kT+kT>>(uint(kQ)%64)+kR)>>(uint(kS)%64)))
	goto cJ
cQ:
	if L == 0 {
		goto j
	}
	if L < 0 {
		goto dg
	}
	gu = 65536
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gu
	goto j
dg:
	gu = -65536
	goto dh
cR:
	if ay < 0 {
		goto di
	}
	gw = 65536
dj:
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	goto j
di:
	gw = -65536
	goto dj
cS:
	bN = int32(uint32(ax)>>(uint(gx)%32)) + az
	goto cT
cU:
	gz = -15
	goto cV
cW:
	bO = az << (uint(aA) % 32)
	bP = ax << (uint(aA) % 32)
	gA = 1
	if uint32(bP) < uint32(bO) {
		goto dk
	}
	gB = int32(int64(int32(uint32(bO)>>(uint(gA)%32))) + int64(bP))
dl:
	gC = gB
	bQ = bP
	bR = bO
	goto cX
dk:
	gB = int32(int64(bO) + int64(int32(uint32(bP)>>(uint(gA)%32))))
	goto dl
cZ:
	gF = gE - aD
	goto c0
c1:
	gH = gG - aC
	goto c2
c3:
	if N == 0 {
		goto k
	}
	if N < 0 {
		goto dm
	}
	gJ = 65536
dn:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gJ
	goto k
dm:
	gJ = -65536
	goto dn
c4:
	if aF < 0 {
		goto do
	}
	gL = 65536
dp:
	*(*int32)(unsafe.Add(a, uint32(n))) = gL
	goto k
do:
	gL = -65536
	goto dp
c5:
	bS = int32(uint32(aE)>>(uint(gM)%32)) + aG
	goto c6
c7:
	gO = -15
	goto c8
c9:
	bT = aG << (uint(aH) % 32)
	bU = aE << (uint(aH) % 32)
	gP = 1
	if uint32(bU) < uint32(bT) {
		goto dq
	}
	gQ = int32(int64(int32(uint32(bT)>>(uint(gP)%32))) + int64(bU))
dr:
	gR = gQ
	bV = bU
	bW = bT
	goto da
dq:
	gQ = int32(int64(bT) + int64(int32(uint32(bU)>>(uint(gP)%32))))
	goto dr
dc:
	gU = gT - aK
	goto dd
de:
	gW = gV - aJ
	goto df
cK:
	gY = 1
	goto cL
bu:
	aR = 0
	goto h
bv:
	hh = P >> 31
	aR = P ^ hh - hh
	goto h
bw:
	hN = hj
	goto bR
bx:
	i = P << (uint(dL) % 32)
	aN = aM << (uint(dL) % 32)
	goto by
bz:
	mG = base.B2i32(p < i)
	if p < i {
		goto ds
	}
	ho = hn
dt:
	if p < i {
		goto du
	}
	hp = p
dv:
	hs = ho
	ht = hp
	goto bE
ds:
	ho = p
	goto dt
du:
	hp = i
	goto dv
bA:
	hq = aN
	goto bB
bC:
	hr = hn
	goto bD
bG:
	hw = bZ - hv
	goto bH
bI:
	hz = hy
	goto bJ
bK:
	hF = hx - hE
	goto bL
bM:
	hH = hG
	goto bN
bO:
	dN = hK - hM
	goto bP
bQ:
	aR = int32(int64(dN)+int64(int32(1)<<(uint(bY-3)%32))) >> (uint(dL) % 32)
	goto h
bS:
	hO = 10
	aS = aL
	b1 = aR
	b2 = he << (uint(hO) % 32)
	b3 = hg << (uint(hO) % 32)
	goto bT
bU:
	cM = 0 - k7
	goto bV
bW:
	dV = 2147483647
	goto bZ
bX:
	k9 = 0 - k8
	goto bY
b0:
	hR = dU - dV
	goto b1
b2:
	if uint32(dJ&65535) < 3 {
		hb = aS
		aL = hS
		dI = b1
		dJ = dJ + 1
		hc = b2
		hd = b3
		goto bt
	}
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	R = c + 48
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hZ = S >> 31
	aT = S ^ hZ - hZ
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if aU == 0 {
		goto dw
	}
	h1 = aU >> 31
	aV = aU ^ h1 - h1
	if S == 0 {
		goto dx
	}
	h3 = 1
	if uint32(aT) < uint32(aV) {
		goto dy
	}
	b5 = aT + int32(uint32(aV)>>(uint(h3)%32))
dz:
	h4 = base.I32_clz(b5)
	if uint32(b5) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(h4)%32))) {
		goto dA
	}
	h5 = -16
dB:
	aW = h5 + h4
	if 0 < aW {
		goto dC
	}
	dW = 0 - aW
	h8 = int32(uint32(b5) >> (uint(dW) % 32))
	b8 = int32(uint32(aT) >> (uint(dW) % 32))
	b9 = int32(uint32(aV) >> (uint(dW) % 32))
dD:
	aX = 65536 - h8
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = 16
	aY = aX*b9>>(uint(dX)%32) + b9
	aZ = aX*b8>>(uint(dX)%32) + b8
	mR = base.I32_div_s(aY*aY+aZ*aZ, int32(-512))
	h9 = mR * ((aX + 65536) >> 8)
	if 65535 < h9 {
		aX = int32(uint32(h9)>>(uint(dX)%32)) + aX
		goto dE
	}
	ia = 0
	if S < ia {
		goto dF
	}
	ib = aZ
dG:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ib
	ic = 0
	if aU < ic {
		goto dH
	}
	id = aY
dI:
	*(*int32)(unsafe.Add(a, uint32(R))) = id
	mS = base.I32_div_s(b9*aY+b8*aZ, int32(65536))
	if !(0 < aW) {
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = T >> 31
	a0 = T ^ ie - ie
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 == 0 {
		goto dJ
	}
	ih = a1 >> 31
	a2 = a1 ^ ih - ih
	if T == 0 {
		goto dK
	}
	ij = 1
	if uint32(a0) < uint32(a2) {
		goto dL
	}
	ca = a0 + int32(uint32(a2)>>(uint(ij)%32))
dM:
	ik = base.I32_clz(ca)
	if uint32(ca) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(ik)%32))) {
		goto dN
	}
	il = -16
dO:
	a3 = il + ik
	if 0 < a3 {
		goto dP
	}
	dY = 0 - a3
	io = int32(uint32(ca) >> (uint(dY) % 32))
	cd = int32(uint32(a0) >> (uint(dY) % 32))
	ce = int32(uint32(a2) >> (uint(dY) % 32))
dQ:
	a4 = 65536 - io
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 16
	a5 = a4*ce>>(uint(dZ)%32) + ce
	a6 = a4*cd>>(uint(dZ)%32) + cd
	mT = base.I32_div_s(a5*a5+a6*a6, int32(-512))
	ip = mT * ((a4 + 65536) >> 8)
	if 65535 < ip {
		a4 = int32(uint32(ip)>>(uint(dZ)%32)) + a4
		goto dR
	}
	iq = 0
	if T < iq {
		goto dS
	}
	ir = a6
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ir
	is = 0
	if a1 < is {
		goto dU
	}
	it = a5
dV:
	*(*int32)(unsafe.Add(a, uint32(c))) = it
	mU = base.I32_div_s(ce*a5+cd*a6, int32(65536))
	if !(0 < a3) {
	}
m:
	nw = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	nx = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	lf = nw * nx
	lg = 63
	lh = 32768
	li = 16
	ny = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	nz = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	lj = ny * nz
	iu = base.I32_wrap_i64(int64(uint64(lf+lf>>(uint(lg)%64)+lh)>>(uint(li)%64))) - base.I32_wrap_i64(int64(uint64(lj+lj>>(uint(lg)%64)+lh)>>(uint(li)%64)))
	goto b5
dw:
	if S == 0 {
		goto l
	}
	if S < 0 {
		goto dW
	}
	h0 = 65536
dX:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h0
	goto l
dW:
	h0 = -65536
	goto dX
dx:
	if aU < 0 {
		goto dY
	}
	h2 = 65536
dZ:
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	goto l
dY:
	h2 = -65536
	goto dZ
dy:
	b5 = int32(uint32(aT)>>(uint(h3)%32)) + aV
	goto dz
dA:
	h5 = -15
	goto dB
dC:
	b6 = aV << (uint(aW) % 32)
	b7 = aT << (uint(aW) % 32)
	h6 = 1
	if uint32(b7) < uint32(b6) {
		goto d0
	}
	h7 = int32(int64(int32(uint32(b6)>>(uint(h6)%32))) + int64(b7))
d1:
	h8 = h7
	b8 = b7
	b9 = b6
	goto dD
d0:
	h7 = int32(int64(b6) + int64(int32(uint32(b7)>>(uint(h6)%32))))
	goto d1
dF:
	ib = ia - aZ
	goto dG
dH:
	id = ic - aY
	goto dI
dJ:
	if T == 0 {
		goto m
	}
	if T < 0 {
		goto d2
	}
	ig = 65536
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ig
	goto m
d2:
	ig = -65536
	goto d3
dK:
	if a1 < 0 {
		goto d4
	}
	ii = 65536
d5:
	*(*int32)(unsafe.Add(a, uint32(c))) = ii
	goto m
d4:
	ii = -65536
	goto d5
dL:
	ca = int32(uint32(a0)>>(uint(ij)%32)) + a2
	goto dM
dN:
	il = -15
	goto dO
dP:
	cb = a2 << (uint(a3) % 32)
	cc = a0 << (uint(a3) % 32)
	im = 1
	if uint32(cc) < uint32(cb) {
		goto d6
	}
	in = int32(int64(int32(uint32(cb)>>(uint(im)%32))) + int64(cc))
d7:
	io = in
	cd = cc
	ce = cb
	goto dQ
d6:
	in = int32(int64(cb) + int64(int32(uint32(cc)>>(uint(im)%32))))
	goto d7
dS:
	ir = iq - a6
	goto dT
dU:
	it = is - a5
	goto dV
b6:
	iv = 1
	goto b7
aO:
	bd = 0
	goto g
aP:
	iO = W >> 31
	bd = W ^ iO - iO
	goto g
aQ:
	jk = iQ
	goto bb
aR:
	j = W << (uint(d8) % 32)
	a9 = a8 << (uint(d8) % 32)
	goto aS
aT:
	mX = base.B2i32(q < j)
	if q < j {
		goto d8
	}
	iV = iU
d9:
	if q < j {
		goto ea
	}
	iW = q
eb:
	iZ = iV
	i0 = iW
	goto aY
d8:
	iV = q
	goto d9
ea:
	iW = j
	goto eb
aU:
	iX = a9
	goto aV
aW:
	iY = iU
	goto aX
a0:
	i3 = ci - i2
	goto a1
a2:
	i6 = i5
	goto a3
a4:
	jc = i4 - jb
	goto a5
a6:
	je = jd
	goto a7
a8:
	ea = jh - jj
	goto a9
ba:
	bd = int32(int64(ea)+int64(int32(1)<<(uint(ch-3)%32))) >> (uint(d8) % 32)
	goto g
bc:
	jl = 10
	be = V
	ck = bd
	cl = iL << (uint(jl) % 32)
	cm = base.I32_wrap_i64(eP)
	cn = iN << (uint(jl) % 32)
	goto bd
be:
	cS = 0 - lD
	goto bf
bg:
	ej = 2147483647
	goto bj
bh:
	lF = 0 - lE
	goto bi
bk:
	jn = ei - ej
	goto bl
bm:
	if uint32(d6&65535) < 3 {
		iH = be
		V = jo
		d5 = ck
		d6 = d6 + 1
		iI = cl
		iJ = cm
		iK = cn
		goto aN
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jt
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	Y = c + 48
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ju = Z >> 31
	bf = Z ^ ju - ju
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bg == 0 {
		goto ec
	}
	jw = bg >> 31
	bh = bg ^ jw - jw
	if Z == 0 {
		goto ed
	}
	jy = 1
	if uint32(bf) < uint32(bh) {
		goto ee
	}
	cp = bf + int32(uint32(bh)>>(uint(jy)%32))
ef:
	jz = base.I32_clz(cp)
	if uint32(cp) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(jz)%32))) {
		goto eg
	}
	jA = -16
eh:
	bi = jA + jz
	if 0 < bi {
		goto ei
	}
	ek = 0 - bi
	jD = int32(uint32(cp) >> (uint(ek) % 32))
	cs = int32(uint32(bf) >> (uint(ek) % 32))
	ct = int32(uint32(bh) >> (uint(ek) % 32))
ej:
	bj = 65536 - jD
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 16
	bk = bj*ct>>(uint(el)%32) + ct
	bl = bj*cs>>(uint(el)%32) + cs
	m8 = base.I32_div_s(bk*bk+bl*bl, int32(-512))
	jE = m8 * ((bj + 65536) >> 8)
	if 65535 < jE {
		bj = int32(uint32(jE)>>(uint(el)%32)) + bj
		goto ek
	}
	jF = 0
	if Z < jF {
		goto el
	}
	jG = bl
em:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jG
	jH = 0
	if bg < jH {
		goto en
	}
	jI = bk
eo:
	*(*int32)(unsafe.Add(a, uint32(Y))) = jI
	m9 = base.I32_div_s(ct*bk+cs*bl, int32(65536))
	if !(0 < bi) {
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = aa >> 31
	bm = aa ^ jJ - jJ
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn == 0 {
		goto ep
	}
	jL = bn >> 31
	bo = bn ^ jL - jL
	if aa == 0 {
		goto eq
	}
	jN = 1
	if uint32(bm) < uint32(bo) {
		goto er
	}
	cu = bm + int32(uint32(bo)>>(uint(jN)%32))
es:
	jO = base.I32_clz(cu)
	if uint32(cu) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(jO)%32))) {
		goto et
	}
	jP = -16
eu:
	bp = jP + jO
	if 0 < bp {
		goto ev
	}
	em = 0 - bp
	jS = int32(uint32(cu) >> (uint(em) % 32))
	cx = int32(uint32(bm) >> (uint(em) % 32))
	cy = int32(uint32(bo) >> (uint(em) % 32))
ew:
	bq = 65536 - jS
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = 16
	br = bq*cy>>(uint(en)%32) + cy
	bs = bq*cx>>(uint(en)%32) + cx
	na = base.I32_div_s(br*br+bs*bs, int32(-512))
	jT = na * ((bq + 65536) >> 8)
	if 65535 < jT {
		bq = int32(uint32(jT)>>(uint(en)%32)) + bq
		goto ex
	}
	jU = 0
	if aa < jU {
		goto ey
	}
	jV = bs
ez:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jV
	jW = 0
	if bn < jW {
		goto eA
	}
	jX = br
eB:
	*(*int32)(unsafe.Add(a, uint32(c))) = jX
	nb = base.I32_div_s(cy*br+cx*bs, int32(65536))
	if !(0 < bp) {
	}
o:
	nB = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	nC = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	lO = nB * nC
	lP = 63
	lQ = 32768
	lR = 16
	nD = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	nE = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	lS = nD * nE
	jY = base.I32_wrap_i64(int64(uint64(lO+lO>>(uint(lP)%64)+lQ)>>(uint(lR)%64))) - base.I32_wrap_i64(int64(uint64(lS+lS>>(uint(lP)%64)+lQ)>>(uint(lR)%64)))
	goto bp
ec:
	if Z == 0 {
		goto n
	}
	if Z < 0 {
		goto eC
	}
	jv = 65536
eD:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jv
	goto n
eC:
	jv = -65536
	goto eD
ed:
	if bg < 0 {
		goto eE
	}
	jx = 65536
eF:
	*(*int32)(unsafe.Add(a, uint32(Y))) = jx
	goto n
eE:
	jx = -65536
	goto eF
ee:
	cp = int32(uint32(bf)>>(uint(jy)%32)) + bh
	goto ef
eg:
	jA = -15
	goto eh
ei:
	cq = bh << (uint(bi) % 32)
	cr = bf << (uint(bi) % 32)
	jB = 1
	if uint32(cr) < uint32(cq) {
		goto eG
	}
	jC = int32(int64(int32(uint32(cq)>>(uint(jB)%32))) + int64(cr))
eH:
	jD = jC
	cs = cr
	ct = cq
	goto ej
eG:
	jC = int32(int64(cq) + int64(int32(uint32(cr)>>(uint(jB)%32))))
	goto eH
el:
	jG = jF - bl
	goto em
en:
	jI = jH - bk
	goto eo
ep:
	if aa == 0 {
		goto o
	}
	if aa < 0 {
		goto eI
	}
	jK = 65536
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jK
	goto o
eI:
	jK = -65536
	goto eJ
eq:
	if bn < 0 {
		goto eK
	}
	jM = 65536
eL:
	*(*int32)(unsafe.Add(a, uint32(c))) = jM
	goto o
eK:
	jM = -65536
	goto eL
er:
	cu = int32(uint32(bm)>>(uint(jN)%32)) + bo
	goto es
et:
	jP = -15
	goto eu
ev:
	cv = bo << (uint(bp) % 32)
	cw = bm << (uint(bp) % 32)
	jQ = 1
	if uint32(cw) < uint32(cv) {
		goto eM
	}
	jR = int32(int64(int32(uint32(cv)>>(uint(jQ)%32))) + int64(cw))
eN:
	jS = jR
	cx = cw
	cy = cv
	goto ew
eM:
	jR = int32(int64(cv) + int64(int32(uint32(cw)>>(uint(jQ)%32))))
	goto eN
ey:
	jV = jU - bs
	goto ez
eA:
	jX = jW - br
	goto eB
bq:
	jZ = 1
	goto br
aI:
	eo = 0 - cz
	goto aJ
aK:
	j0 = *(*int32)(unsafe.Add(a, uint32(k)))
	j1 = j0 - w
	j2 = j1 >> 31
	if uint32(j1^j2-j2) <= 32 {
		goto eO
	}
	if j0 <= w {
		goto d
	}
	goto aL
eO:
	j3 = 0
	*(*uint16)(unsafe.Add(a, uint32(dh))) = uint16(j3)
	*(*uint8)(unsafe.Add(a, uint32(dh)+2)) = uint8(j3)
	nF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nF
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	nd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nd
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j5 = 31
	j6 = j4 >> (uint(j5) % 32)
	j7 = ab >> (uint(j5) % 32)
	if uint32(ab^j7-j7) < uint32(j4^j6-j6) {
		goto eP
	}
	ep = c
eQ:
	nG = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nG
	j8 = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j8
	nH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = nH
	goto d
eP:
	ep = c + 48
	goto eQ
y:
	kl = eC>>31 | 1
	goto z
B:
	bu = eD
	eF = eE
	kn = kl
	ko = bt
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if kp != 0 {
		goto eS
	}
	eG = kn
	ks = x
eT:
	kt = base.I32_extend8_s(eG)
	if kk != 0 {
		goto eU
	}
	ku = kt
eV:
	cB = ks * ku
	*(*int32)(unsafe.Add(a, uint32(bu))) = cB
	cC = 0
	lT = base.I64_extend_i32_s(x)
	ne = base.B2i32(x < cC)
	if x < cC {
		goto eW
	}
	cT = lT
eX:
	if cT == 0 {
		goto eY
	}
	lU = base.I64_extend_i32_s(cB)
	if cB < 0 {
		goto eZ
	}
	lV = lU
e0:
	nI = base.I64_div_u_s(lV<<16+int64(uint64(cT)>>1), cT)
	eH = base.I32_wrap_i64(nI)
e1:
	if base.B2i32(cB < 0)^ne != 0 {
		goto e2
	}
	bv = eH
e3:
	kv = bv >> 31
	kw = bv ^ kv - kv
	kx = int32(uint32(kw) >> 9)
	if 65535 < uint32(kw) {
		goto e4
	}
	ky = kx
e5:
	if 0 < bv {
		goto e6
	}
	cD = kx
e7:
	if 128 <= uint32(cD) {
		goto e8
	}
	kz = cD
e9:
	if bv < 0 {
		goto fa
	}
	kA = cD
fb:
	nf = kA ^ 128
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(nf)
	kB = 1
	kC = ko - kB
	if kC != 0 {
		bu = bu + 12
		eF = eF + kB
		kn = eG
		ko = kC
		goto eR
	}
	goto C
eS:
	kq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kq < x {
		goto fc
	}
	kr = x
fd:
	eG = kp
	ks = kr
	goto eT
fc:
	kr = kq
	goto fd
eU:
	ku = 0 - kt
	goto eV
eW:
	cT = 0 - lT
	goto eX
eY:
	eH = 2147483647
	goto e1
eZ:
	lV = 0 - lU
	goto e0
e2:
	bv = cC - eH
	goto e3
e4:
	ky = 127
	goto e5
e6:
	cD = ky
	goto e7
e8:
	kz = 128
	goto e9
fa:
	kA = cC - kz
	goto fb
}
func Fn16438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bH, cW, eN, aJ, y, eO, eP, aK, eQ, cX, cY, bI, bJ, cZ, c0 int32
	var eR, eS, c1, aL, c2, aM, c3, eT, bK, c4, aN, eU, V, eV, c5, c6 int32
	var c7, eW, eX, aO, aP, aQ, aR, aS, eY, W, X, eZ, c, r, e0, c8 int32
	var Y, c9, da, e1, e2, e3, e4, e5, z, e6, A, e7, aT, e8, e9, fa int32
	var fb, fc, fd, db, fe, ff, fg, fh, fi, Z, dc, dd, de, B, fj, fk int32
	var f, df, dg, dh, di, bL, bM, bN, bO, dj, fl, dk, k, l, aa, n int32
	var C, bP, bQ, aU, D, dl, dm, fm, fn, O, dn, fo, fp, P, aV, fq int32
	var do, dp, fr, bR, dq, dr, fs, ft, ds, bS, fu, fv, ab, ac, dt, fw int32
	var du, fx, s, ad, dv, fy, bT, bU, bV, fz, dw, dx, dy, d, E, F int32
	var G, j, fA, fB, bW, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, dz, dA, fY, dB, fZ int32
	var dC, dD, f0, f1, dE, dF, dG, ae, H, f2, f3, f4, dH, f5, f6, f7 int32
	var dI, f8, f9, ga, dJ, gb, gc, bX, gd, ge, gf, bY, af, dK, aW, bZ int32
	var gg, I, b0, b1, b2, aX, b3, gh, aY, gi, gj, gk, gl, gm, gn, dL int32
	var gp, gq, gr, gs, gt, ag, b4, dM, gu, gv, dN, b5, t, b6, u, gw int32
	var aZ, gx, gy, gz, gA, gB, gC, dO, gD, gE, gF, gG, gH, ah, b7, ai int32
	var gI, a0, gJ, gK, gL, gM, gN, gO, dP, gP, gQ, gR, gS, gT, aj, b8 int32
	var dQ, gU, gV, gW, dR, Q, gX, gY, a1, ak, b9, al, v, am, a2, gZ int32
	var g0, g1, g2, g3, g4, dS, g5, g6, g7, g8, g9, an, dT, ao, ha, a3 int32
	var o, e, R, ap, p, h, w, dU, dV, dW, dX, hb, hc, dY, dZ, d0 int32
	var d1, a4, ca, cb, a5, hd, he, d2, cc, cd, hf, hg, d3, a6, ce, cf int32
	var a7, hh, hi, d4, hj, d5, a8, a9, cg, ch, ba, hk, hl, hm, d6, hn int32
	var d7, bb, aq, ho, d8, hp, hq, d9, hr, hs, ht, ea, eb, ec, ed, bc int32
	var bd, be, bf, bg, bh, bi, hu, ci, ar, J, hv, bj, hw, hx, hy, hz int32
	var hA, hB, ee, hC, hD, hE, hF, hG, as, S, hH, cj, bk, hI, hJ, hK int32
	var hL, bl, bm, bn, bo, ef, hM, at, ck, cl, hN, hO, eg, cm, cn, co int32
	var hP, hQ, eh, cp, cq, cr, hR, hS, ei, cs, ct, cu, hT, hU, ej, cv int32
	var hV, hW, cw, au, K, ek, bp, hX, hY, hZ, h0, h1, h2, el, h3, h4 int32
	var h5, h6, h7, av, T, h8, h9, ia, cx, ib, ic, id, ie, em, ig, ih int32
	var ii, en, ij, ik, il, cy, aw, L, eo, bq, im, in, io, ip, iq, ir int32
	var ep, is, it, iu, iv, iw, ax, ay, ix, cz, cA, iy, iz, iA, br, bs int32
	var bt, cB, cC, iB, iC, eq, cD, cE, cF, iD, iE, er, cG, cH, cI, iF int32
	var iG, es, cJ, iH, iI, iJ, cK, az, N, et, bu, iK, iL, iM, iN, iO int32
	var iP, eu, iQ, iR, iS, iT, iU, aA, ev, iV, iW, bv, bw, iX, cL, cM int32
	var i, ew, q, aB, ex, ey, bx, U, by, iY, iZ, i0, i1, i2, i3, ez int32
	var i4, i5, i6, i7, i8, aC, bz, eA, bA, bB, i9, ja, jb, jc, jd, je int32
	var eB, jf, jg, jh, ji, jj, aD, cN, eC, jk, jl, jm, jn, cO, eD, eE int32
	var eF, cP, bC, cQ, aE, bD, bE, jo, jp, jq, jr, js, jt, eG, ju, jv int32
	var jw, jx, jy, aF, cR, bF, jz, jA, jB, jC, jD, jE, eH, jF, jG, jH int32
	var jI, jJ, aG, cS, eI, jK, jL, aH, jM, jN, cT, x, eJ, jO, jP, jQ int32
	var jR, eK, jS, jT, jU, jV, jW, jX, bG, jY, cU, jZ, j0, j1, j2, j3 int32
	var eL, eM, j4, j5, cV, j6, j7, aI, j8, j9, ka, kb, kc int32
	_, _, _, _, _, _ = fu, fA, jQ, jT, jW, j6
	g = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bH-4) <= 4294967292 {
		goto ae
	}
	aJ = l0 + 48
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eO == 8 {
		goto af
	}
	bK = y
ag:
	c4 = 1
	if bK != 0 {
		goto ah
	}
	aO = 9
	aP = aJ
	aQ = 18
	aR = g
	aS = c4
y:
	m.StepsLeft = b - 1
	Fn693(m, aO, aS, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = *(*int32)(unsafe.Add(a, uint32(eZ-40)))
	m.StepsLeft = b - 1
	r = Fn16425(m, X, 2)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if r == 0 {
		goto ai
	}
	if W != 0 {
		goto aj
	}
	c8 = 0
ak:
	Y = 0
	if base.B2i32(c == Y)|base.B2i32(r == Y) != 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < c9 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn15759(m, 8973314, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
f:
	kb = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	m.T0[kb].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
an:
	W = 0
	X = V
	goto e
ae:
	cW = 1
	m.StepsLeft = b - 1
	Fn692(m, cW, 3)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN == 0 {
		aO = cW
		aP = g
		aQ = g
		aR = g
		aS = g
		goto y
	}
a:
	m.StepsLeft = b
	return
ah:
	eX = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aO = 3
	aP = aJ
	aQ = 0
	aR = eX + 16
	aS = c4
	goto y
z:
	aN = 1
	if bH == aN {
		W = aN
		X = g
		goto e
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eU != 1 {
		goto ao
	}
	V = 0
ap:
	if bH != 3 {
		W = aN
		X = V
		goto e
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch eV - 2 {
	case 0:
		goto an
	case 1:
		W = aN
		X = V
		goto e
	default:
	}
	c5 = 3
	c6 = l0 + 80
	m.StepsLeft = b - 1
	c7 = Fn714(m, c6, c5)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if c7 == 2 {
		goto aq
	}
	W = base.B2i32(c7 != 0)
	X = V
	goto e
af:
	if y == 0 {
		goto z
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	if aK == y {
		goto z
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if eQ&1 != 0 {
		goto ar
	}
	c1 = aK
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c2 = base.B2i32(aL == y)
	if aL == y {
		aM = c2
		goto A
	}
	if aL != 0 {
		c1 = aL
		goto as
	}
	aM = c2
A:
	c3 = aM
at:
	if c3 != 0 {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, _consts[35]))
	bK = eT
	goto ag
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	if cX == 0 {
		goto au
	}
	cY = cX + 1
	bI = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = cY - 1
	cZ = 0
	c0 = base.B2i32(bJ != cZ)
	if bJ == cZ {
		aM = c0
		goto A
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+bI)))
	if eS != y {
		cY = bJ
		bI = bI + 4
		goto av
	}
	aM = c0
	goto A
au:
	c3 = 0
	goto at
ao:
	V = l0 - -64
	goto ap
aq:
	aO = 9
	aP = c6
	aQ = 2
	aR = 0
	aS = c5
	goto y
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
aj:
	c8 = -1
	goto ak
aw:
	m.StepsLeft = b - 1
	e2 = Fn15754(m, c9, da)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		goto ax
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if e5 != 0 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dd < 3 {
		B = 1
		goto az
	}
	if uint32(dd) < 17 {
		goto aA
	}
	de = 8
aB:
	B = de
az:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if fj != 0 {
		goto d
	}
	switch B - 4 {
	case 0, 4:
		goto aC
	case 1, 2, 3:
		f = B
		goto g
	default:
	}
	if B != 1 {
		f = B
		goto g
	}
aC:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if int32(1)<<(uint(B)%32) < fk {
		goto d
	}
	f = B
g:
	df = 1
	switch c8 + df {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	default:
	}
d:
	if c == c {
		goto f
	}
	m.StepsLeft = b - 1
	Fn15764(m, c)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto f
al:
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < da {
		goto aw
	}
	goto am
ax:
	m.StepsLeft = b - 1
	Fn15759(m, 8715357, 0)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto f
ay:
	z = g
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e6 <= z {
		goto aI
	}
	A = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e7 <= A {
		goto aK
	}
	aT = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if z < e8 {
		Z = aT
		goto h
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if e9 < z {
		Z = aT
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if A < fa {
		Z = aT
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if fb < A {
		Z = aT
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if fc != 0 {
		goto aL
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+z<<2)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh+A))))
	Z = fi
h:
	dc = Z
aM:
	if dc&2130706432 == 0 {
		A = A + 1
		goto aJ
	}
	f = 32
	goto g
aI:
	f = 24
	goto g
aK:
	z = z + 1
	goto aH
aL:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	db = 2
	fe = *(*int32)(unsafe.Add(a, uint32(fd+z<<(uint(db)%32))))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+A<<(uint(db)%32))))
	dc = ff
	goto aM
aA:
	de = 4
	goto aB
B:
	dl = bP & base.B2i32(D == 3)
	if dl != 0 {
		goto aN
	}
	dm = 0
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = base.I32_div_s(fm*f+31, int32(32))
	O = fn << 2
	dn = 1
	if uint32(dn) < uint32(D-dn) {
		bU = g
		bV = D
		goto C
	}
	fo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if fo != 0 {
		dw = g
		dx = D
		dy = g
		goto J
	}
	fp = m.G0
	P = fp - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	m.StepsLeft = b - 1
	aV = Fn24323(m, 8754431, P+12)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if do == 0 {
		s = aV
		goto i
	}
	dp = 16
	fr = m.G0
	bR = fr - dp
	m.G0 = bR
	m.StepsLeft = b - 1
	dq = Fn24380(m, do+dp, bR+12, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	dr = -1
	if dq == dr {
		goto aP
	}
	fs = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	ft = Fn24377(m, dq, fs)
	a = m.M
	b = m.StepsLeft
	ds = ft
aQ:
	m.G0 = bR + 16
	bS = 0
	if base.B2i32(ds == bS)|base.B2i32(aV == bS) == bS {
		goto aR
	}
	ab = aV
aS:
	ac = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if dt&64 != 0 {
		s = ab
		goto i
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	du = fw - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		s = ab
		goto i
	}
	if dt&128 != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn4986(m, ac)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	s = ab
i:
	m.G0 = P + 16
	if s == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	dv = Fn16096(m, s)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if dv != 0 {
		goto aV
	}
	bT = 0
	switch f - 4 {
	case 0, 4:
		bU = s
		bV = bT
		goto C
	default:
		d = r
		E = bT
		F = s
		G = bT
		j = g
	}
D:
	m.StepsLeft = b - 1
	fA = Fn16112(m, 8868825, 2, d)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bW = aa + aU + dm + 14
	m.StepsLeft = b - 1
	Fn16339(m, d, j+bW)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16340(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16340(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, bW)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, aa)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16339(m, d, fH)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn16339(m, d, fJ)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16340(m, d, 1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16340(m, d, f)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, G)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, j)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, int32(uint32(aU)>>2))
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if aa == 108 {
		goto aW
	}
	if dl == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, l)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dC = n
	dD = k
aY:
	m.StepsLeft = b - 1
	Fn16339(m, d, dC)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, dD)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
aX:
	if bQ == 0 {
		goto K
	}
	dE = int32(1) << (uint(f) % 32)
	dF = 0
	if dF < dE {
		goto aZ
	}
	dG = dF
a0:
	ae = c + 2064
	H = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == H {
		goto K
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H < f2 {
		goto a2
	}
	dJ = 0
	m.StepsLeft = b - 1
	Fn16103(m, dJ, d)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bX = dJ
L:
	m.StepsLeft = b - 1
	Fn16103(m, bX&255, d)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	ae = ae + 4
	H = H + 1
	goto a1
E:
	dj = 0
	fl = base.B2i32(uint32(f) < 9)
	if uint32(f) < 9 {
		goto a3
	}
	dk = dj
a4:
	k = bO
	l = bN
	aa = 40
	n = bM
	C = dj
	bP = 1
	bQ = fl
	aU = dk
	D = bL
	goto B
M:
	bL = dh
	bM = Y
	bN = di
	bO = g
	goto E
N:
	dh = dg
	di = 0
	goto M
F:
	dg = 0
	goto N
O:
	bL = 3
	bM = 2016
	bN = 63488
	bO = 31
	goto E
aE:
	if f == 32 {
		goto a5
	}
	if f != 16 {
		goto F
	}
	goto O
P:
	dh = 2
	di = 0
	goto M
aG:
	if f != 4 {
		goto d
	}
	goto P
aF:
	if f == 8 {
		dg = 1
		goto N
	}
	goto d
aD:
	if base.I32_popcnt(f) != 1 {
		goto F
	}
	switch base.I32_ctz(f) - 2 {
	case 0:
		goto P
	case 1:
		bL = df
		bM = Y
		bN = Y
		bO = g
		goto E
	case 2:
		goto O
	case 3:
		k = 255
		l = 16711680
		aa = 108
		n = 65280
		C = -16777216
		bP = g
		bQ = g
		aU = g
		D = 3
		goto B
	default:
		goto F
	}
a5:
	k = 255
	l = 16711680
	aa = 108
	n = 65280
	C = -16777216
	bP = g
	bQ = g
	aU = g
	D = 3
	goto B
a3:
	dk = int32(4) << (uint(f) % 32)
	goto a4
aN:
	dm = 12
	goto aO
J:
	d = r
	E = 0
	F = dw
	G = dx
	j = dy
	goto D
C:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dw = bU
	dx = bV
	dy = fz * O
	goto J
aP:
	*(*int32)(unsafe.Add(a, _consts[43])) = 44
	ds = dr
	goto aQ
aR:
	m.StepsLeft = b - 1
	fu = Fn24500(m, aV)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ab = 0
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn24569(m, ac)
	a = m.M
	b = m.StepsLeft
	s = ab
	goto i
aU:
	ad = 0
	switch f - 4 {
	case 0, 4:
		bU = ad
		bV = ad
		goto C
	default:
		d = r
		E = ad
		F = ad
		G = ad
		j = g
		goto D
	}
aV:
	d = dv
	E = r
	F = s
	G = D
	j = g
	goto D
aW:
	m.StepsLeft = b - 1
	Fn16339(m, d, l)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, n)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, k)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, C)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, 1934772034)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dz = 10
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = 0
	m.StepsLeft = b - 1
	Fn16339(m, d, dA)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dB = dz - 1
	if dB != 0 {
		dz = dB
		goto a6
	}
	dC = dA
	dD = 0
	goto aY
K:
	switch f - 4 {
	case 0:
		goto a7
	case 1, 2, 3:
		goto b
	case 4:
		goto a8
	default:
	}
	if f == 32 {
		goto a9
	}
	if f == 16 {
		goto ba
	}
	if f == 24 {
		goto bb
	}
	if f != 1 {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = gf
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY <= 0 {
		x = j
		goto c
	}
	af = bY - 1
	dK = 0
	aW = dK
	bZ = dK
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW < gg {
		goto be
	}
	m.StepsLeft = b - 1
	Fn16341(m, d, O-bZ)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	bY = af
	goto bc
aZ:
	dG = dE
	goto a0
a2:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if f3 != 0 {
		goto bf
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	dH = f4
bg:
	m.StepsLeft = b - 1
	Fn16103(m, dH&255, d)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if f6 != 0 {
		goto bh
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ae-1024)))
	dI = f7
bi:
	m.StepsLeft = b - 1
	Fn16103(m, dI&255, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if f9 != 0 {
		goto bj
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ae-2048)))
	bX = ga
	goto L
bf:
	dH = H
	goto bg
bh:
	dI = int32(uint32(H) >> 8)
	goto bi
bj:
	bX = int32(uint32(H) >> 16)
	goto L
G:
	if aI == 0 {
		goto d
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	m.StepsLeft = b - 1
	m.T0[j8].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto d
Q:
	eM = 0
	if base.B2i32(E == 0)|base.B2i32(eL == eM) == eM {
		goto bk
	}
	cV = E
bl:
	if F == 0 {
		aI = cV
		goto G
	}
	m.StepsLeft = b - 1
	j6 = Fn24500(m, F)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	aI = cV
	goto G
c:
	eJ = 1
	if uint32(G-eJ) <= uint32(eJ) {
		goto bm
	}
bn:
	if F == 0 {
		aI = E
		goto G
	}
	m.StepsLeft = b - 1
	jW = Fn16114(m, d, 0)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn5046(m, 1024)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if bG != 0 {
		goto R
	}
bo:
	eL = 1
	goto Q
b:
	eL = base.B2i32(F != 0)
	goto Q
bp:
	cL = dN
	cM = j
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cL <= 0 {
		x = cM
		goto c
	}
	i = cL - 1
	ew = 0
	q = ew
	aB = ew
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q < ex {
		goto bs
	}
	if aB < 0 {
		goto b
	}
	aH = aB
j:
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	cL = i
	cM = aH + cM + 2
	goto bq
k:
	m.StepsLeft = b - 1
	Fn4986(m, Q)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if bv == 0 {
		goto b
	}
	x = bw
	goto c
bt:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = iJ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cK <= 0 {
		x = j
		goto c
	}
	az = cK - 1
	N = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N < et {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn16341(m, d, O-et)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	cK = az
	goto bu
ba:
	il = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = il
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cy <= 0 {
		x = j
		goto c
	}
	aw = cy - 1
	L = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L < eo {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn16341(m, d, O-eo<<1)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	cy = aw
	goto bx
bb:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = hW
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw <= 0 {
		x = j
		goto c
	}
	au = cw - 1
	K = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K < ek {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn16341(m, d, ek*-3+O)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	cw = au
	goto bA
a9:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = hu
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci <= 0 {
		x = j
		goto c
	}
	ar = ci - 1
	J = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hv <= J {
		ci = ar
		goto bD
	}
	bj = 0
	hw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if ar < hw {
		as = bj
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if hx < ar {
		as = bj
		goto l
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if J < hy {
		as = bj
		goto l
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if hz < J {
		as = bj
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if hA != 0 {
		goto bF
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+ar<<2)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+J))))
	as = hG
l:
	S = as
bG:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if hH != 0 {
		goto bH
	}
	bk = S << 2
	hI = *(*int32)(unsafe.Add(a, uint32(c+6200+bk)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bk+(c+2064))))
	hK = *(*int32)(unsafe.Add(a, uint32(bk+(c+1040))))
	hL = *(*int32)(unsafe.Add(a, uint32(bk+(c+16))))
	bl = hI
	bm = hJ
	bn = hK
	bo = hL
bI:
	if bl <= 0 {
		at = 255
		goto S
	}
	if 126 < uint32(bl) {
		at = 0
		goto S
	}
	ef = 127
	hM = base.I32_div_u_s((ef-bl)*255&65535, ef)
	at = hM
S:
	ck = 0
	if l == ck {
		cm = ck
		goto T
	}
	m.StepsLeft = b - 1
	cl = Fn16352(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hN = Fn16353(m, l)
	a = m.M
	b = m.StepsLeft
	if cl <= 0 {
		cm = ck
		goto T
	}
	hO = base.I32_div_u_s(bo<<(uint(cl)%32)-bo+127, int32(255))
	if 32 <= uint32(cl) {
		goto bJ
	}
	eg = hO
bK:
	cm = eg << (uint(hN) % 32) & l
T:
	cn = 0
	if n == cn {
		cp = cn
		goto U
	}
	m.StepsLeft = b - 1
	co = Fn16352(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hP = Fn16353(m, n)
	a = m.M
	b = m.StepsLeft
	if co <= 0 {
		cp = cn
		goto U
	}
	hQ = base.I32_div_u_s(bn<<(uint(co)%32)-bn+127, int32(255))
	if 32 <= uint32(co) {
		goto bL
	}
	eh = hQ
bM:
	cp = eh << (uint(hP) % 32) & n
U:
	cq = 0
	if k == cq {
		cs = cq
		goto V
	}
	m.StepsLeft = b - 1
	cr = Fn16352(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hR = Fn16353(m, k)
	a = m.M
	b = m.StepsLeft
	if cr <= 0 {
		cs = cq
		goto V
	}
	hS = base.I32_div_u_s(bm<<(uint(cr)%32)-bm+127, int32(255))
	if 32 <= uint32(cr) {
		goto bN
	}
	ei = hS
bO:
	cs = ei << (uint(hR) % 32) & k
V:
	ct = 0
	if C == ct {
		cv = ct
		goto W
	}
	m.StepsLeft = b - 1
	cu = Fn16352(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hT = Fn16353(m, C)
	a = m.M
	b = m.StepsLeft
	if cu <= 0 {
		cv = ct
		goto W
	}
	hU = base.I32_div_u_s(at<<(uint(cu)%32)-at+127, int32(255))
	if 32 <= uint32(cu) {
		goto bP
	}
	ej = hU
bQ:
	cv = ej << (uint(hT) % 32) & C
W:
	m.StepsLeft = b - 1
	Fn16339(m, d, cm|cp|cs|cv)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	J = J + 1
	goto bE
a8:
	if G != 1 {
		goto bt
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = 1
	m.StepsLeft = b - 1
	Q = Fn5047(m, gW<<(uint(dR)%32), dR)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = gY
	ak = j
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = base.B2i32(a1 <= 0)
	if a1 <= 0 {
		bv = b9
		bw = ak
		goto k
	}
	al = a1 - 1
	v = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v < am {
		goto bT
	}
	m.StepsLeft = b - 1
	ao = Fn5046(m, am)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if ao == 0 {
		bv = b9
		bw = ak
		goto k
	}
	if am != 0 {
		goto bU
	}
bV:
	a3 = 0
	o = ao
	e = a3
	R = a3
	ap = a3
	p = ao
	h = Q
	w = a3
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R < am {
		goto bX
	}
	if e != 0 {
		goto bY
	}
	aq = w
bZ:
	m.StepsLeft = b - 1
	Fn4986(m, ao)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if aq < 0 {
		bv = b9
		bw = ak
		goto k
	}
	d8 = aq + ak
	m.StepsLeft = b - 1
	hp = Fn16112(m, Q, aq, d)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if hp != aq {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	a1 = al
	ak = d8 + 2
	goto bR
a7:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 2 {
		goto bp
	}
	b5 = dN
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 <= 0 {
		x = j
		goto c
	}
	t = b5 - 1
	b6 = O
	u = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < gw {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn16341(m, d, b6)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	b5 = t
	goto b1
be:
	b0 = aW
	b2 = 0
	b3 = 7
	I = b0
	b1 = b2
	aX = b3
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == -1 {
		goto X
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if gh <= I {
		goto X
	}
	aY = 0
	gi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if af < gi {
		ag = aY
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if gj < af {
		ag = aY
		goto m
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if I < gk {
		ag = aY
		goto m
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if gl < I {
		ag = aY
		goto m
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if gm != 0 {
		goto b5
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+af<<2)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs+I))))
	ag = gt
m:
	b4 = ag
b6:
	if 1 < uint32(b4) {
		goto b
	}
	dM = 1
	b0 = I + dM
	b2 = int32(int64(b4<<(uint(aX)%32)) | int64(b1))
	b3 = aX - dM
	I = b0
	b1 = b2
	aX = b3
	goto b4
b7:
	m.StepsLeft = b - 1
	Fn16103(m, b1, d)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aW = aW + 8
	bZ = bZ + 1
	goto bd
X:
	goto b7
b5:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	dL = 2
	gp = *(*int32)(unsafe.Add(a, uint32(gn+af<<(uint(dL)%32))))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+I<<(uint(dL)%32))))
	b4 = gq
	goto b6
b3:
	aZ = 0
	gx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if t < gx {
		ah = aZ
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if gy < t {
		ah = aZ
		goto n
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if u < gz {
		ah = aZ
		goto n
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if gA < u {
		ah = aZ
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if gB != 0 {
		goto b8
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+t<<2)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+u))))
	ah = gH
n:
	b7 = ah
b9:
	if 15 < uint32(b7) {
		goto b
	}
	ai = u + 1
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai < gI {
		goto ca
	}
	dQ = 0
cb:
	m.StepsLeft = b - 1
	Fn16103(m, dQ|b7<<4, d)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	b6 = b6 - 1
	u = u + 2
	goto b2
b8:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	dO = 2
	gD = *(*int32)(unsafe.Add(a, uint32(gC+t<<(uint(dO)%32))))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+u<<(uint(dO)%32))))
	b7 = gE
	goto b9
ca:
	a0 = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if t < gJ {
		aj = a0
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if gK < t {
		aj = a0
		goto o
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if ai < gL {
		aj = a0
		goto o
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if gM < ai {
		aj = a0
		goto o
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if gN != 0 {
		goto cc
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+t<<2)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS+ai))))
	aj = gT
o:
	b8 = aj
cd:
	if 15 < uint32(b8) {
		goto b
	}
	dQ = b8
	goto cb
cc:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	dP = 2
	gP = *(*int32)(unsafe.Add(a, uint32(gO+t<<(uint(dP)%32))))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+ai<<(uint(dP)%32))))
	b8 = gQ
	goto cd
bT:
	a2 = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if al < gZ {
		an = a2
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if g0 < al {
		an = a2
		goto p
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if v < g1 {
		an = a2
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if g2 < v {
		an = a2
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if g3 != 0 {
		goto ce
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+al<<2)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+v))))
	an = g9
p:
	dT = an
cf:
	*(*uint8)(unsafe.Add(a, uint32(v+Q))) = uint8(dT)
	v = v + 1
	goto bS
ce:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	dS = 2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+al<<(uint(dS)%32))))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+v<<(uint(dS)%32))))
	dT = g6
	goto cf
bU:
	base.MemoryCopy(m, ao, Q, am)
	goto bV
q:
	o = bc
	e = bi
	R = bd + 1
	ap = be
	p = bf
	h = bg
	w = bh
	goto bW
Y:
	ed = 1
	bc = o + ed
	bd = R
	be = 0
	bf = p
	bg = h
	bh = w
	bi = e + ed
	goto q
Z:
	bc = o
	bd = R - 1
	be = eb
	bf = p
	bg = ea + h
	bh = ec
	bi = 0
	goto q
bX:
	switch e {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
	if ap != 1 {
		goto ci
	}
	if 127 < e {
		goto cj
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dY = hc
	dZ = hb
ck:
	d0 = 255
	if dY&d0 == dZ&d0 {
		goto cl
	}
cj:
	d1 = 1
	if uint32(e) <= 128 {
		goto cm
	}
	d2 = 0
cn:
	cc = d2
co:
	ea = cc
	eb = d1
	ec = cc + w
	goto Z
ci:
	if e <= 127 {
		goto cp
	}
cq:
	d3 = 0
	if uint32(e) <= 128 {
		goto cr
	}
	d5 = 0
cs:
	a8 = d5
aa:
	ea = a8
	eb = d3
	ec = a8 + w
	goto Z
cl:
	cd = 1
	bc = o + cd
	bd = R
	be = cd
	bf = p
	bg = h
	bh = w
	bi = e + cd
	goto q
ch:
	dV = 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o-dV))))
	if base.B2i32(ap == dV)|base.B2i32(dW == dX) != 0 {
		dY = dW
		dZ = dX
		goto ck
	}
	goto Y
cg:
	dU = 1
	bc = o + dU
	bd = R
	be = 0
	bf = o
	bg = h
	bh = w
	bi = dU
	goto q
cm:
	if d1|base.B2i32(2 < uint32(e)) == 0 {
		goto ct
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(he)
	cc = 2
	goto co
cu:
	d2 = e << 1
	goto cn
ct:
	a4 = h
	ca = e
	cb = p
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca == 0 {
		goto cu
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	*(*uint8)(unsafe.Add(a, uint32(a4+a5))) = uint8(hd)
	a4 = a4 + 2
	ca = ca - a5
	cb = cb + a5
	goto cv
cp:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if hf != hg {
		goto Y
	}
	goto cq
cr:
	if d3|base.B2i32(2 < uint32(e)) == 0 {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(e)
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hi)
	d4 = h + 2
	if e != 0 {
		goto cx
	}
cy:
	if e&1 == 0 {
		goto cz
	}
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(d4+e))) = uint8(hj)
	a8 = e + 3
	goto aa
cA:
	d5 = e << 1
	goto cs
cw:
	a6 = h
	ce = e
	cf = p
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 0 {
		goto cA
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	*(*uint8)(unsafe.Add(a, uint32(a6+a7))) = uint8(hh)
	a6 = a6 + 2
	ce = ce - a7
	cf = cf + a7
	goto cB
cx:
	base.MemoryCopy(m, d4, p, e)
	goto cy
cz:
	a8 = e + 2
	goto aa
bY:
	if uint32(e) <= 128 {
		goto cC
	}
	d7 = 0
cD:
	bb = d7
H:
	aq = bb + w
	goto bZ
cC:
	if ap|base.B2i32(2 < uint32(e)) == 0 {
		goto cE
	}
	if ap != 0 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(e)
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hm)
	d6 = h + 2
	if e != 0 {
		goto cG
	}
cH:
	if e&1 == 0 {
		goto cI
	}
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(d6+e))) = uint8(hn)
	bb = e + 3
	goto H
cJ:
	d7 = e << 1
	goto cD
cE:
	a9 = h
	cg = e
	ch = p
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		goto cJ
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*uint8)(unsafe.Add(a, uint32(a9+ba))) = uint8(hk)
	a9 = a9 + 2
	cg = cg - ba
	ch = ch + ba
	goto cK
cF:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(hl)
	bb = 2
	goto H
cG:
	base.MemoryCopy(m, d6, p, e)
	goto cH
cI:
	bb = e + 2
	goto H
b0:
	d9 = 0
	m.StepsLeft = b - 1
	Fn15759(m, 9048865, d9)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	bv = d9
	bw = d8
	goto k
bF:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	ee = 2
	hC = *(*int32)(unsafe.Add(a, uint32(hB+ar<<(uint(ee)%32))))
	hD = *(*int32)(unsafe.Add(a, uint32(hC+J<<(uint(ee)%32))))
	S = hD
	goto bG
bH:
	cj = 255
	bl = int32(uint32(S)>>24) & 127
	bm = S & cj
	bn = int32(uint32(S)>>8) & cj
	bo = int32(uint32(S)>>16) & cj
	goto bI
bJ:
	eg = bo << 24
	goto bK
bL:
	eh = bn << 24
	goto bM
bN:
	ei = bm << 24
	goto bO
bP:
	ej = at << 24
	goto bQ
bC:
	bp = 0
	hX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if au < hX {
		av = bp
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if hY < au {
		av = bp
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if K < hZ {
		av = bp
		goto r
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if h0 < K {
		av = bp
		goto r
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if h1 != 0 {
		goto cL
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+au<<2)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+K))))
	av = h7
r:
	T = av
cM:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if h8 != 0 {
		goto cN
	}
	cx = T << 2
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c+2064+cx))))
	m.StepsLeft = b - 1
	Fn16103(m, ib, d)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if id != 0 {
		goto cO
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cx+(c+1040))))
	em = ie
cP:
	m.StepsLeft = b - 1
	Fn16103(m, em&255, d)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if ih == 0 {
		goto cQ
	}
cR:
	en = int32(uint32(T) >> 16)
cS:
	m.StepsLeft = b - 1
	Fn16103(m, en&255, d)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	K = K + 1
	goto bB
cL:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	el = 2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+au<<(uint(el)%32))))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+K<<(uint(el)%32))))
	T = h4
	goto cM
cQ:
	ii = *(*int32)(unsafe.Add(a, uint32(cx+(c+16))))
	en = ii
	goto cS
cN:
	m.StepsLeft = b - 1
	Fn16103(m, T&255, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, int32(uint32(T)>>8)&255, d)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto cR
cO:
	em = int32(uint32(T) >> 8)
	goto cP
bz:
	bq = 0
	im = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if aw < im {
		ax = bq
		goto s
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if in < aw {
		ax = bq
		goto s
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if L < io {
		ax = bq
		goto s
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if ip < L {
		ax = bq
		goto s
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if iq != 0 {
		goto cT
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu+aw<<2)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv+L))))
	ax = iw
s:
	ay = ax
cU:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if ix != 0 {
		goto cV
	}
	cA = ay << 2
	iy = *(*int32)(unsafe.Add(a, uint32(c+2064+cA)))
	iz = *(*int32)(unsafe.Add(a, uint32(cA+(c+1040))))
	iA = *(*int32)(unsafe.Add(a, uint32(cA+(c+16))))
	br = iy
	bs = iz
	bt = iA
cW:
	cB = 0
	if l == cB {
		cD = cB
		goto ab
	}
	m.StepsLeft = b - 1
	cC = Fn16352(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iB = Fn16353(m, l)
	a = m.M
	b = m.StepsLeft
	if cC <= 0 {
		cD = cB
		goto ab
	}
	iC = base.I32_div_u_s(bt<<(uint(cC)%32)-bt+127, int32(255))
	if 32 <= uint32(cC) {
		goto cX
	}
	eq = iC
cY:
	cD = eq << (uint(iB) % 32) & l
ab:
	cE = 0
	if n == cE {
		cG = cE
		goto ac
	}
	m.StepsLeft = b - 1
	cF = Fn16352(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iD = Fn16353(m, n)
	a = m.M
	b = m.StepsLeft
	if cF <= 0 {
		cG = cE
		goto ac
	}
	iE = base.I32_div_u_s(bs<<(uint(cF)%32)-bs+127, int32(255))
	if 32 <= uint32(cF) {
		goto cZ
	}
	er = iE
c0:
	cG = er << (uint(iD) % 32) & n
ac:
	cH = 0
	if k == cH {
		cJ = cH
		goto ad
	}
	m.StepsLeft = b - 1
	cI = Fn16352(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iF = Fn16353(m, k)
	a = m.M
	b = m.StepsLeft
	if cI <= 0 {
		cJ = cH
		goto ad
	}
	iG = base.I32_div_u_s(br<<(uint(cI)%32)-br+127, int32(255))
	if 32 <= uint32(cI) {
		goto c1
	}
	es = iG
c2:
	cJ = es << (uint(iF) % 32) & k
ad:
	m.StepsLeft = b - 1
	Fn16340(m, d, cD|cG|cJ)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	L = L + 1
	goto by
cT:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	ep = 2
	is = *(*int32)(unsafe.Add(a, uint32(ir+aw<<(uint(ep)%32))))
	it = *(*int32)(unsafe.Add(a, uint32(is+L<<(uint(ep)%32))))
	ay = it
	goto cU
cV:
	cz = 255
	br = ay & cz
	bs = int32(uint32(ay)>>8) & cz
	bt = int32(uint32(ay)>>16) & cz
	goto cW
cX:
	eq = bt << 24
	goto cY
cZ:
	er = bs << 24
	goto c0
c1:
	es = br << 24
	goto c2
bw:
	bu = 0
	iK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if az < iK {
		aA = bu
		goto t
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if iL < az {
		aA = bu
		goto t
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if N < iM {
		aA = bu
		goto t
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if iN < N {
		aA = bu
		goto t
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if iO != 0 {
		goto c3
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS+az<<2)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+N))))
	aA = iU
t:
	ev = aA
c4:
	m.StepsLeft = b - 1
	Fn16103(m, ev&255, d)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	N = N + 1
	goto bv
c3:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	eu = 2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+az<<(uint(eu)%32))))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+N<<(uint(eu)%32))))
	ev = iR
	goto c4
I:
	q = q + U
	aB = cT
	goto br
bs:
	ey = 255
	bx = ex - q
	if ey <= bx {
		goto c5
	}
	U = bx
c6:
	if bx <= 2 {
		goto c7
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, U, d)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	cO = 1
	eD = U + cO
	eE = int32(uint32(eD) >> (uint(cO) % 32))
	eF = aB + eE
	cP = eE
	bC = cO
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP != 0 {
		goto c9
	}
	if eD&2 == 0 {
		cT = eF + 2
		goto I
	}
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	cT = eF + 3
	goto I
c5:
	U = ey
	goto c6
c7:
	by = 0
	iY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if i < iY {
		aC = by
		goto u
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if iZ < i {
		aC = by
		goto u
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if q < i0 {
		aC = by
		goto u
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if i1 < q {
		aC = by
		goto u
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if i2 != 0 {
		goto da
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+i<<2)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7+q))))
	aC = i8
u:
	bz = aC
db:
	if 15 < uint32(bz) {
		goto dc
	}
	if bx == 2 {
		goto dd
	}
	eC = bz
de:
	m.StepsLeft = b - 1
	Fn16103(m, U&255, d)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, eC|bz<<4, d)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	cT = aB + 2
	goto I
da:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	ez = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3+i<<(uint(ez)%32))))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4+q<<(uint(ez)%32))))
	bz = i5
	goto db
dc:
	aH = 1
	goto j
dd:
	eA = 1
	bA = q + eA
	bB = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if i < i9 {
		aD = bB
		goto v
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if ja < i {
		aD = bB
		goto v
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if bA < jb {
		aD = bB
		goto v
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if jc < bA {
		aD = bB
		goto v
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if jd != 0 {
		goto df
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh+i<<2)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+bA))))
	aD = jj
v:
	cN = aD
dg:
	if 15 < uint32(cN) {
		aH = eA
		goto j
	}
	eC = cN
	goto de
df:
	je = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	eB = 2
	jf = *(*int32)(unsafe.Add(a, uint32(je+i<<(uint(eB)%32))))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+bA<<(uint(eB)%32))))
	cN = jg
	goto dg
c9:
	cQ = 1
	aE = bC + q
	bD = aE - cQ
	bE = 0
	jo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if i < jo {
		aF = bE
		goto w
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if jp < i {
		aF = bE
		goto w
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if bD < jq {
		aF = bE
		goto w
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if jr < bD {
		aF = bE
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if js != 0 {
		goto dh
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw+i<<2)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+bD))))
	aF = jy
w:
	cR = aF
di:
	if 15 < uint32(cR) {
		aH = cQ
		goto j
	}
	if bC < U {
		goto dj
	}
	eI = 0
dk:
	m.StepsLeft = b - 1
	Fn16103(m, eI|cR<<4, d)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	cP = cP - 1
	bC = bC + 2
	goto c8
dh:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	eG = 2
	ju = *(*int32)(unsafe.Add(a, uint32(jt+i<<(uint(eG)%32))))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+bD<<(uint(eG)%32))))
	cR = jv
	goto di
dj:
	bF = 0
	jz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if i < jz {
		aG = bF
		goto x
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if jA < i {
		aG = bF
		goto x
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if aE < jB {
		aG = bF
		goto x
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if jC < aE {
		aG = bF
		goto x
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if jD != 0 {
		goto dl
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH+i<<2)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI+aE))))
	aG = jJ
x:
	cS = aG
dm:
	if 15 < uint32(cS) {
		aH = cQ
		goto j
	}
	eI = cS
	goto dk
dl:
	jE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	eH = 2
	jF = *(*int32)(unsafe.Add(a, uint32(jE+i<<(uint(eH)%32))))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+aE<<(uint(eH)%32))))
	cS = jG
	goto dm
bm:
	m.StepsLeft = b - 1
	Fn16103(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16103(m, 1, d)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jQ = Fn16114(m, d, 2)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	eK = x + 2
	m.StepsLeft = b - 1
	Fn16339(m, d, eK+bW)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jT = Fn16114(m, d, 34)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16339(m, d, eK)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto bn
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cU = Fn16113(m, bG, 1024, d)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if 4294967293 < uint32(cU-1) {
		goto dn
	}
	m.StepsLeft = b - 1
	j0 = Fn16112(m, bG, cU, E)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 == cU {
		goto R
	}
	m.StepsLeft = b - 1
	Fn15759(m, 9048865, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
dn:
	m.StepsLeft = b - 1
	Fn4986(m, bG)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto bo
bk:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	m.T0[j4].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cV = 0
	goto bl
}
func Fn16695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, eD, ak, bS, aS, y, bT, eE, L, N, k, l, ad, bU, bV, aT int32
	var bW, bX, bY, aU, bZ, eF, b0, aV, b1, eG, b2, b3, b4, aW, b5, z int32
	var A, B, C, O, b6, b7, eH, n, o, v, aX, al, am, an, b8, c int32
	var P, b9, aY, ao, ca, aZ, cb, cc, cd, ce, cf, a0, cg, ch, ci, cj int32
	var ck, cl, a1, cm, a2, cn, Q, R, co, cp, cq, cr, a3, cs, ct, cu int32
	var cv, cw, cx, cy, cz, a4, a5, ap, S, cA, a6, aq, cB, a7, cC, cD int32
	var cE, cF, cG, a8, cH, cI, cJ, cK, cL, cM, a9, cN, ba, cO, T, U int32
	var cP, cQ, cR, cS, bb, cT, cU, cV, cW, cX, cY, cZ, c0, bc, bd, c1 int32
	var eI, eJ, ar, c2, eK, be, eL, c3, as, c4, c5, eM, at, c6, eN, ae int32
	var c7, D, af, c8, bf, c9, ag, da, db, dc, dd, de, eO, df, eP, eQ int32
	var eR, dg, eS, dh, di, eT, bg, bh, dj, V, W, X, Y, ah, au, dk int32
	var dl, dm, bi, dn, bj, do, dp, dq, bk, d, bl, w, bm, e, bn, x int32
	var bo, bp, ai, E, bq, Z, br, h, bs, i, bt, j, bu, av, F, dr int32
	var ds, dt, du, aw, dv, dw, dx, bv, eU, dy, bw, ax, bx, ay, by, aa int32
	var bz, az, bA, dz, bB, dA, bC, aA, dB, bD, aB, aC, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, aD, G, dM, dN, dO, dP, aE, dQ, dR, dS int32
	var bE, eV, dT, bF, aF, bG, aG, bH, ab, bI, aH, bJ, dU, bK, dV, bL int32
	var aI, dW, bM, bN, aJ, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, bO, f, g, H, I, J, K, p, ec, aK, eW, ed int32
	var aL, aM, eX, ee, bP, eY, ef, eg, eh, ei, aN, ej, ek, el, em, en int32
	var eo, q, ep, aO, eZ, eq, aP, aQ, e0, er, bQ, e1, es, et, eu, ev int32
	var bR, ew, ex, ey, ez, eA, eB, eC, r, s, t, u, aR, ac int32
	_, _, _, _ = eW, eX, eZ, e0
	aj = 0
	eD = m.G0
	ak = eD - 32
	m.G0 = ak
	if l2 < 3 {
		ac = aj
		goto c
	}
	bS = 1
	aS = int32(uint32(l2) >> (uint(bS) % 32))
	y = aS + bS
	if uint32(l2) <= 399 {
		goto q
	}
	m.StepsLeft = a - 1
	be = Fn16696(m, l3, l0, l1, l2, aS, l4)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	c3 = base.B2i32(be != 0)
	if be != 0 {
		goto r
	}
	as = l2
s:
	c4 = int32(uint32(l2*3)>>2) + 1
	if as <= c4 {
		ae = as
		c7 = c3
		goto g
	}
	m.StepsLeft = a - 1
	c5 = Fn16693(m, as, l0, l1, y, l3, l4)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if c5 == 0 {
		ac = c3
		goto c
	}
	at = c5
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if at <= c4 {
		goto u
	}
	m.StepsLeft = a - 1
	c6 = Fn16693(m, at, l0, l1, y, l3, l4)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if c6 != 0 {
		at = c6
		goto t
	}
d:
	ac = 1
c:
	m.G0 = ak + 32
	m.StepsLeft = a
	return ac
h:
	if dj != 2 {
		ac = al
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(bg)+4))
	W = *(*int32)(unsafe.Add(b, uint32(bg)))
	X = *(*int32)(unsafe.Add(b, uint32(bh)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(bh)))
	ah = ak + 8
	au = 0
	dk = 2
	if base.B2i32(uint32(V) < uint32(dk))|base.B2i32(uint32(X) < uint32(dk)) != 0 {
		aR = au
		goto e
	}
	if (base.B2i32(V != X)|base.B2i32(uint32(W) <= uint32(Y)))&base.B2i32(uint32(V) <= uint32(X)) == 0 {
		goto v
	}
	dm = X - V - base.B2i32(uint32(Y) < uint32(W))
	if uint32(dm) < 2 {
		aR = au
		goto e
	}
	bi = V
	dn = W
	bj = dm
	do = Y - W
	dp = 1
	dq = 0
w:
	bk = 1
	bl = bi
	bm = dn
	bn = bj
	bo = do
	ai = base.B2i32(uint32(bi) < uint32(bj))
	bq = bk
	br = bk
	bs = dp
	bt = dq
	bu = bk
	d = bl
	w = bm
	e = bn
	x = bo
	bp = ai
	E = bq
	Z = br
	h = bs
	i = bt
	j = bu
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp == 0 {
		goto x
	}
	if d == e {
		goto y
	}
	if uint32(e) <= 65535 {
		goto z
	}
	G = e - d - base.B2i32(uint32(x) < uint32(w))
	if uint32(G) < 2 {
		goto A
	}
	dM = x - w
	if uint32(G) <= uint32(d) {
		goto B
	}
	dN = 1
	if uint32(G) < 256 {
		goto C
	}
	dO = 9
D:
	if uint32(G) < 16777216 {
		goto E
	}
	dP = 25
F:
	if uint32(G) < 65536 {
		goto G
	}
	aE = dP
H:
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(G)>>(uint(aE)%32)))+uint32(_consts[44]))))
	if uint32(d) < 256 {
		goto I
	}
	dR = 9
J:
	if uint32(d) < 16777216 {
		goto K
	}
	dS = 25
L:
	if uint32(d) < 65536 {
		goto M
	}
	bE = dS
N:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(d)>>(uint(bE)%32)))+uint32(_consts[44]))))
	dT = bE + eV
	bF = aE + dQ - dT
	bG = G
	bH = dM
	bI = int32(int64(int32(uint32(int32(uint32(w)>>(uint(dN)%32)))>>(uint(31-bF)%32))) + int64(d<<(uint(bF)%32)))
	bJ = w << (uint(bF) % 32)
	bK = 0
	bL = aE ^ -1 + dT - dQ
	aF = bG
	aG = bH
	ab = bI
	aH = bJ
	dU = bK
	dV = bL
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aF == ab {
		goto P
	}
	aI = base.B2i32(uint32(ab) < uint32(aF))
Q:
	if aI != 0 {
		goto R
	}
	dW = 0
S:
	if aI != 0 {
		goto T
	}
	bM = 0
U:
	bN = aF - dW - base.B2i32(uint32(aG) < uint32(bM))
	aJ = 1
	dX = aG - bM
	dY = dU<<(uint(aJ)%32) | aI
	dZ = dV + aJ
	if dZ != 0 {
		bG = bN
		bH = dX
		bI = int32(uint32(ab) >> (uint(aJ) % 32))
		bJ = ab<<31 | int32(uint32(aH)>>(uint(aJ)%32))
		bK = dY
		bL = dZ
		aF = bG
		aG = bH
		ab = bI
		aH = bJ
		dU = bK
		dV = bL
		goto O
	}
	d0 = base.B2i32(1 < uint32(bN))
	d1 = dY + d0
	d2 = d1*j + h
	d3 = d1*i + Z
	if d0 == 0 {
		r = d3
		s = d2
		t = i
		u = j
		goto b
	}
	d4 = bN
	d5 = dX
	d6 = d3
	d7 = d2
V:
	bn = d4
	bo = d5
	ai = 0
	bq = d6
	bs = d7
	e = bn
	x = bo
	bp = ai
	E = bq
	h = bs
	goto i
q:
	m.StepsLeft = a - 1
	bT = Fn16693(m, l2, l0, l1, y, l3, l4)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if bT == 0 {
		n = l0
		o = l1
		v = l2
		aX = y
		al = aj
		am = aj
		goto j
	}
	L = l0
	N = l1
	k = bT
	l = y
	ad = aj
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = l << 6
	bV = k<<5 + ad<<1
	if uint32(bU) < uint32(bV+32) {
		goto X
	}
	if ad == 0 {
		goto Y
	}
	b3 = l
	b4 = ad - 1
Z:
	aW = int32(uint32(bU-bV) >> 5)
	b5 = aW << 2
	z = L + b5
	A = N + b5
	B = k - aW
	C = b3 - aW
	O = b4
f:
	b6 = 1
	if B <= 2 {
		n = z
		o = A
		v = B
		aX = C
		al = b6
		am = O
		goto j
	}
	m.StepsLeft = a - 1
	b7 = Fn16693(m, B, z, A, C, l3, l4)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if b7 != 0 {
		L = z
		N = A
		k = b7
		l = C
		ad = O
		goto W
	}
	n = z
	o = A
	v = B
	aX = C
	al = b6
	am = O
j:
	if am == 0 {
		bg = n
		bh = o
		dj = v
		goto h
	}
	an = n - 4
	b8 = 32
	c = b8 - am
	P = b8 - c
	b9 = *(*int32)(unsafe.Add(b, uint32(n)))
	aY = int32(uint32(b9) >> (uint(c) % 32))
	ao = v - 1
	if ao == 0 {
		a4 = n
		a5 = aY
		goto k
	}
	ca = ao & 3
	if ca != 0 {
		goto aa
	}
	a1 = n
	cm = n
	a2 = aY
	cn = ao
ab:
	if uint32(v-2) < 3 {
		a4 = a1
		a5 = a2
		goto k
	}
	Q = a1
	R = cm + 16
	co = a2
	cp = cn
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = 12
	cr = *(*int32)(unsafe.Add(b, uint32(R-cq)))
	*(*int32)(unsafe.Add(b, uint32(Q))) = int32(int64(cr<<(uint(P)%32)) + int64(co))
	a3 = 4
	cs = 8
	ct = *(*int32)(unsafe.Add(b, uint32(R-cs)))
	*(*int32)(unsafe.Add(b, uint32(Q+a3))) = int32(int64(ct<<(uint(P)%32)) | int64(int32(uint32(cr)>>(uint(c)%32))))
	cu = *(*int32)(unsafe.Add(b, uint32(R-a3)))
	*(*int32)(unsafe.Add(b, uint32(Q+cs))) = int32(int64(cu<<(uint(P)%32)) | int64(int32(uint32(ct)>>(uint(c)%32))))
	cv = *(*int32)(unsafe.Add(b, uint32(R)))
	*(*int32)(unsafe.Add(b, uint32(Q+cq))) = int32(int64(cv<<(uint(P)%32)) | int64(int32(uint32(cu)>>(uint(c)%32))))
	cw = 16
	cx = Q + cw
	cy = int32(uint32(cv) >> (uint(c) % 32))
	cz = cp - a3
	if cz != 0 {
		Q = cx
		R = R + cw
		co = cy
		cp = cz
		goto ac
	}
	a4 = cx
	a5 = cy
k:
	*(*int32)(unsafe.Add(b, uint32(a4))) = a5
	*(*int32)(unsafe.Add(b, uint32(an))) = b9 << (uint(P) % 32)
	ap = o - 4
	S = 32 - c
	cA = *(*int32)(unsafe.Add(b, uint32(o)))
	a6 = int32(uint32(cA) >> (uint(c) % 32))
	aq = v - 1
	if aq == 0 {
		bc = o
		bd = a6
		goto l
	}
	cB = aq & 3
	if cB != 0 {
		goto ad
	}
	a9 = o
	cN = o
	ba = a6
	cO = aq
ae:
	if uint32(v-2) < 3 {
		bc = a9
		bd = ba
		goto l
	}
	T = a9
	U = cN + 16
	cP = ba
	cQ = cO
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = 12
	cS = *(*int32)(unsafe.Add(b, uint32(U-cR)))
	*(*int32)(unsafe.Add(b, uint32(T))) = int32(int64(cS<<(uint(S)%32)) + int64(cP))
	bb = 4
	cT = 8
	cU = *(*int32)(unsafe.Add(b, uint32(U-cT)))
	*(*int32)(unsafe.Add(b, uint32(T+bb))) = int32(int64(cU<<(uint(S)%32)) | int64(int32(uint32(cS)>>(uint(c)%32))))
	cV = *(*int32)(unsafe.Add(b, uint32(U-bb)))
	*(*int32)(unsafe.Add(b, uint32(T+cT))) = int32(int64(cV<<(uint(S)%32)) | int64(int32(uint32(cU)>>(uint(c)%32))))
	cW = *(*int32)(unsafe.Add(b, uint32(U)))
	*(*int32)(unsafe.Add(b, uint32(T+cR))) = int32(int64(cW<<(uint(S)%32)) | int64(int32(uint32(cV)>>(uint(c)%32))))
	cX = 16
	cY = T + cX
	cZ = int32(uint32(cW) >> (uint(c) % 32))
	c0 = cQ - bb
	if c0 != 0 {
		T = cY
		U = U + cX
		cP = cZ
		cQ = c0
		goto af
	}
	bc = cY
	bd = cZ
l:
	*(*int32)(unsafe.Add(b, uint32(bc))) = bd
	*(*int32)(unsafe.Add(b, uint32(ap))) = cA << (uint(S) % 32)
	c1 = v << 2
	eI = *(*int32)(unsafe.Add(b, uint32(ap+c1)))
	eJ = *(*int32)(unsafe.Add(b, uint32(c1+an)))
	ar = v + base.B2i32(eI|eJ != 0)
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ar < 3 {
		goto ah
	}
	m.StepsLeft = a - 1
	c2 = Fn16693(m, ar, an, ap, aX, l3, l4)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if c2 != 0 {
		ar = c2
		goto ag
	}
	goto d
a:
	m.StepsLeft = a
	return 0
X:
	z = L
	A = N
	B = k
	C = l
	O = ad
	goto f
Y:
	aT = 0
	bW = l + 1
	if k == bW {
		goto ai
	}
	bX = k << 2
	bY = k - 1
	aU = L + bX - 4
	bZ = bY
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eF = *(*int32)(unsafe.Add(b, uint32(aU)))
	if eF != 0 {
		goto ak
	}
	b0 = bZ - 1
	if l != b0 {
		aU = aU - 4
		bZ = b0
		goto aj
	}
	z = L
	A = N
	B = k
	C = l
	O = aT
	goto f
ai:
	z = L
	A = N
	B = k
	C = l
	O = aT
	goto f
ak:
	aV = N + bX - 4
	b1 = bY
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = *(*int32)(unsafe.Add(b, uint32(aV)))
	if eG != 0 {
		b3 = bW
		b4 = 31
		goto Z
	}
	b2 = b1 - 1
	if l != b2 {
		aV = aV - 4
		b1 = b2
		goto al
	}
	z = L
	A = N
	B = k
	C = l
	O = aT
	goto f
aa:
	aZ = n
	cb = n
	cc = ca
	cd = aY
	ce = ao
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cf = 4
	a0 = cb + cf
	cg = *(*int32)(unsafe.Add(b, uint32(a0)))
	*(*int32)(unsafe.Add(b, uint32(aZ))) = int32(int64(cd) + int64(cg<<(uint(P)%32)))
	ch = 1
	ci = ce - ch
	cj = aZ + cf
	ck = int32(uint32(cg) >> (uint(c) % 32))
	cl = cc - ch
	if cl != 0 {
		aZ = cj
		cb = a0
		cc = cl
		cd = ck
		ce = ci
		goto am
	}
	a1 = cj
	cm = a0
	a2 = ck
	cn = ci
	goto ab
ad:
	a7 = o
	cC = o
	cD = cB
	cE = a6
	cF = aq
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = 4
	a8 = cC + cG
	cH = *(*int32)(unsafe.Add(b, uint32(a8)))
	*(*int32)(unsafe.Add(b, uint32(a7))) = int32(int64(cE) + int64(cH<<(uint(S)%32)))
	cI = 1
	cJ = cF - cI
	cK = a7 + cG
	cL = int32(uint32(cH) >> (uint(c) % 32))
	cM = cD - cI
	if cM != 0 {
		a7 = cK
		cC = a8
		cD = cM
		cE = cL
		cF = cJ
		goto an
	}
	a9 = cK
	cN = a8
	ba = cL
	cO = cJ
	goto ae
ah:
	bg = an
	bh = ap
	dj = ar
	goto h
g:
	if ae <= aS+3 {
		goto m
	}
	D = ak + 8
	af = 1
	c8 = y<<(uint(af)%32) - ae + af
	bf = ae - c8
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = af
	c9 = base.I32_div_s(bf+af, int32(2))
	ag = c9 + af
	*(*int32)(unsafe.Add(b, uint32(D))) = ag
	if ag == 0 {
		goto n
	}
	da = c9<<4 + 16
	if da == 0 {
		goto n
	}
	base.MemoryFill(m, l4, int32(0), da)
n:
	db = l4 + ag*12
	dc = 1
	*(*int32)(unsafe.Add(b, uint32(db))) = dc
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(D)+20)) = db
	*(*int32)(unsafe.Add(b, uint32(D)+16)) = l4 + ag<<3
	*(*int32)(unsafe.Add(b, uint32(D)+12)) = l4 + ag<<2
	*(*int32)(unsafe.Add(b, uint32(l4))) = dc
	dd = 2
	de = c8 << (uint(dd) % 32)
	eO = base.I32_div_s(bf+1, dd)
	df = l4 + eO<<4 + 16
	m.StepsLeft = a - 1
	eP = Fn16695(m, l0+de, l1+de, bf, D, df)
	b = m.M
	a = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn16689(m, l3, D, df)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto d
r:
	as = be
	goto s
u:
	ae = at
	c7 = 1
	goto g
m:
	m.StepsLeft = a - 1
	dg = Fn16693(m, ae, l0, l1, y, l3, l4)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if dg == 0 {
		ac = c7
		goto c
	}
	dh = dg
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	di = Fn16693(m, dh, l0, l1, y, l3, l4)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if di != 0 {
		dh = di
		goto ao
	}
	goto d
ap:
	if aR == 0 {
		ac = al
		goto c
	}
	m.StepsLeft = a - 1
	Fn16688(m, l3, ah, l4)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	goto ap
v:
	dl = V - X - base.B2i32(uint32(W) < uint32(Y))
	if uint32(dl) < 2 {
		aR = au
		goto e
	}
	bi = dl
	dn = W - Y
	bj = X
	do = Y
	dp = au
	dq = 1
	goto w
b:
	*(*int32)(unsafe.Add(b, uint32(ah)+12)) = u
	*(*int32)(unsafe.Add(b, uint32(ah)+8)) = s
	*(*int32)(unsafe.Add(b, uint32(ah)+4)) = t
	*(*int32)(unsafe.Add(b, uint32(ah))) = r
	aR = 1
	goto e
o:
	bO = eb
	f = d8
	g = d9
	H = ea
	I = h
	J = i
	K = j
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO == 0 {
		goto aq
	}
	q = f - g
	if uint32(q) < 131072 {
		r = H
		s = I
		t = J
		u = K
		goto b
	}
	if uint32(q) <= uint32(g) {
		goto ar
	}
	if base.B2i32(uint32(q) < uint32(g<<3))&base.B2i32(uint32(g) <= 536870911) == 0 {
		goto as
	}
	aO = g << 2
	eZ = base.B2i32(uint32(q) < uint32(aO))
	if uint32(q) < uint32(aO) {
		goto at
	}
	eq = aO
au:
	aP = q - eq
	aQ = g << 1
	e0 = base.B2i32(uint32(aP) < uint32(aQ))
	if uint32(aP) < uint32(aQ) {
		goto av
	}
	er = aQ
aw:
	bQ = aP - er
	e1 = base.B2i32(uint32(g) <= uint32(bQ))
	if uint32(g) <= uint32(bQ) {
		goto ax
	}
	es = 0
ay:
	if uint32(aP) < uint32(aQ) {
		goto az
	}
	et = 2
aA:
	if uint32(q) < uint32(aO) {
		goto aB
	}
	eu = 4
aC:
	ev = et | eu | e1
	bR = bQ - es
aD:
	ew = base.B2i32(131071 < uint32(bR))
	ex = ev + ew
	ey = ex*K + I
	ez = ex*J + H
	if ew == 0 {
		r = ez
		s = ey
		t = J
		u = K
		goto b
	}
	eA = bR
	eB = ez
	eC = ey
aE:
	bO = 0
	f = eA
	H = eB
	I = eC
	goto p
aF:
	d8 = e<<(uint(aD)%32) | int32(uint32(x)>>(uint(aD)%32))
	d9 = d<<(uint(aD)%32) | int32(uint32(w)>>(uint(aD)%32))
	ea = Z
	eb = 1
	goto o
x:
	if d == e {
		r = E
		s = h
		t = i
		u = j
		goto b
	}
	if uint32(d) <= 65535 {
		goto aG
	}
	F = d - e - base.B2i32(uint32(w) < uint32(x))
	if uint32(F) < 2 {
		r = E
		s = h
		t = i
		u = j
		goto b
	}
	dr = w - x
	if uint32(F) <= uint32(e) {
		goto aH
	}
	ds = 1
	if uint32(F) < 256 {
		goto aI
	}
	dt = 9
aJ:
	if uint32(F) < 16777216 {
		goto aK
	}
	du = 25
aL:
	if uint32(F) < 65536 {
		goto aM
	}
	aw = du
aN:
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(F)>>(uint(aw)%32)))+uint32(_consts[44]))))
	if uint32(e) < 256 {
		goto aO
	}
	dw = 9
aP:
	if uint32(e) < 16777216 {
		goto aQ
	}
	dx = 25
aR:
	if uint32(e) < 65536 {
		goto aS
	}
	bv = dx
aT:
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(e)>>(uint(bv)%32)))+uint32(_consts[44]))))
	dy = bv + eU
	bw = aw + dv - dy
	bx = F
	by = dr
	bz = int32(int64(int32(uint32(int32(uint32(x)>>(uint(ds)%32)))>>(uint(31-bw)%32))) + int64(e<<(uint(bw)%32)))
	bA = x << (uint(bw) % 32)
	bB = 0
	bC = aw ^ -1 + dy - dv
	ax = bx
	ay = by
	aa = bz
	az = bA
	dz = bB
	dA = bC
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ax == aa {
		goto aV
	}
	aA = base.B2i32(uint32(aa) < uint32(ax))
aW:
	if aA != 0 {
		goto aX
	}
	dB = 0
aY:
	if aA != 0 {
		goto aZ
	}
	bD = 0
a0:
	aB = ax - dB - base.B2i32(uint32(ay) < uint32(bD))
	aC = 1
	dC = ay - bD
	dD = dz<<(uint(aC)%32) | aA
	dE = dA + aC
	if dE != 0 {
		bx = aB
		by = dC
		bz = int32(uint32(aa) >> (uint(aC) % 32))
		bA = aa<<31 | int32(uint32(az)>>(uint(aC)%32))
		bB = dD
		bC = dE
		ax = bx
		ay = by
		aa = bz
		az = bA
		dz = bB
		dA = bC
		goto aU
	}
	dF = dD + base.B2i32(1 < uint32(aB))
	dG = dF*h + j
	dH = E*dF + i
	if uint32(aB) < 2 {
		r = E
		s = h
		t = dH
		u = dG
		goto b
	}
	dI = aB
	dJ = dC
	dK = dH
	dL = dG
a1:
	bl = dI
	bm = dJ
	ai = 1
	br = E
	bt = dK
	bu = dL
	d = bl
	w = bm
	bp = ai
	Z = br
	i = bt
	j = bu
	goto i
aG:
	av = 16
	d8 = e<<(uint(av)%32) | int32(uint32(x)>>(uint(av)%32))
	d9 = d<<(uint(av)%32) | int32(uint32(w)>>(uint(av)%32))
	ea = E
	eb = 0
	goto o
aH:
	dI = F
	dJ = dr
	dK = E + i
	dL = h + j
	goto a1
aI:
	dt = ds
	goto aJ
aK:
	du = 17
	goto aL
aM:
	aw = dt
	goto aN
aO:
	dw = 1
	goto aP
aQ:
	dx = 17
	goto aR
aS:
	bv = dw
	goto aT
aV:
	aA = base.B2i32(uint32(az) <= uint32(ay))
	goto aW
aX:
	dB = aa
	goto aY
aZ:
	bD = az
	goto a0
y:
	r = Z
	s = h
	t = i
	u = j
	goto b
z:
	aD = 16
	goto aF
A:
	r = Z
	s = h
	t = i
	u = j
	goto b
B:
	d4 = G
	d5 = dM
	d6 = Z + i
	d7 = h + j
	goto V
C:
	dO = dN
	goto D
E:
	dP = 17
	goto F
G:
	aE = dO
	goto H
I:
	dR = 1
	goto J
K:
	dS = 17
	goto L
M:
	bE = dR
	goto N
P:
	aI = base.B2i32(uint32(aH) <= uint32(aG))
	goto Q
R:
	dW = ab
	goto S
T:
	bM = aH
	goto U
aq:
	p = g - f
	if uint32(p) < 131072 {
		r = H
		s = I
		t = J
		u = K
		goto b
	}
	if uint32(p) <= uint32(f) {
		goto a2
	}
	if base.B2i32(uint32(p) < uint32(f<<3))&base.B2i32(uint32(f) <= 536870911) == 0 {
		goto a3
	}
	aK = f << 2
	eW = base.B2i32(uint32(p) < uint32(aK))
	if uint32(p) < uint32(aK) {
		goto a4
	}
	ed = aK
a5:
	aL = p - ed
	aM = f << 1
	eX = base.B2i32(uint32(aL) < uint32(aM))
	if uint32(aL) < uint32(aM) {
		goto a6
	}
	ee = aM
a7:
	bP = aL - ee
	eY = base.B2i32(uint32(f) <= uint32(bP))
	if uint32(f) <= uint32(bP) {
		goto a8
	}
	ef = 0
a9:
	if uint32(aL) < uint32(aM) {
		goto ba
	}
	eg = 2
bb:
	if uint32(p) < uint32(aK) {
		goto bc
	}
	eh = 4
bd:
	ei = eg | eh | eY
	aN = bP - ef
be:
	ej = ei + base.B2i32(131071 < uint32(aN))
	ek = ej*I + K
	el = ej*H + J
	if uint32(aN) < 131072 {
		r = H
		s = I
		t = el
		u = ek
		goto b
	}
	em = aN
	en = el
	eo = ek
bf:
	bO = 1
	g = em
	J = en
	K = eo
	goto p
a2:
	em = p
	en = H + J
	eo = I + K
	goto bf
a3:
	ec = base.I32_div_u_s(p, f)
	ei = ec
	aN = p - ec*f
	goto be
a4:
	ed = 0
	goto a5
a6:
	ee = 0
	goto a7
a8:
	ef = f
	goto a9
ba:
	eg = 0
	goto bb
bc:
	eh = 0
	goto bd
ar:
	eA = q
	eB = H + J
	eC = I + K
	goto aE
as:
	ep = base.I32_div_u_s(q, g)
	ev = ep
	bR = q - ep*g
	goto aD
at:
	eq = 0
	goto au
av:
	er = 0
	goto aw
ax:
	es = g
	goto ay
az:
	et = 0
	goto aA
aB:
	eu = 0
	goto aC
}
func Fn16696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bv, bw, fg, fh, fi, B, as, at, au, q, bx, by, av, bz, bA int32
	var bB, bC, bD, bE, bF, bG, aw, bH, bI, C, ax, bJ, bK, bL, D, bM int32
	var j, bN, k, fj, ay, fk, bO, fl, bP, fm, bQ, fn, bR, fo, bS, fp int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, az, E, b1, b2, F, b3, b4, b5 int32
	var b6, b7, G, aA, b8, b9, H, I, ca, cb, l, cc, n, fq, aB, fr int32
	var cd, fs, ce, ft, cf, fu, cg, fv, ch, fw, ci, cj, ck, cl, fx, aC int32
	var aD, cm, fy, fz, fA, r, J, aE, fB, cn, u, K, aF, fC, co, v int32
	var f, fD, aG, L, fE, cp, aH, fF, N, aI, fG, cq, aJ, fH, aK, O int32
	var fI, cr, aL, fJ, P, aM, fK, cs, s, o, t, p, ct, fL, fM, fN int32
	var fO, fP, fQ, cu, cv, aN, cw, cx, aO, e, w, cy, cz, fR, fS, cA int32
	var c, cB, cC, cD, cE, cF, cG, cH, fT, fU, d, Q, i, R, cI, h int32
	var cJ, S, T, U, cK, cL, cM, fV, aP, cN, aQ, cO, fW, aR, cP, aS int32
	var aT, cQ, cR, cS, cT, cU, cV, cW, cX, cY, fX, aU, cZ, c0, c1, V int32
	var c2, c3, fY, c4, aV, c5, c6, W, fZ, c7, X, c8, c9, da, Y, Z int32
	var aa, db, dc, dd, f0, aW, de, aX, df, f1, aY, dg, aZ, a0, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, f2, a1, dq, dr, ds, ab, dt, du, f3 int32
	var dv, ac, dw, dx, ad, f4, dy, g, f5, f6, f7, f8, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, ae, af, ag, dI, a2, dJ, dK, dL, a3, dM, dN int32
	var dO, dP, a4, a5, dQ, dR, dS, dT, dU, dV, dW, a6, dX, dY, dZ, a7 int32
	var d0, ah, d1, f9, ga, a8, d2, a9, d3, d4, d5, d6, d7, d8, d9, ea int32
	var ba, eb, ec, ai, ed, bb, ee, ef, eg, aj, x, eh, y, gb, bc, ei int32
	var ej, ek, el, em, en, bd, be, gc, gd, eo, ep, eq, er, es, et, eu int32
	var ak, al, am, ev, bf, ew, ex, ey, bg, ez, eA, eB, eC, bh, bi, eD int32
	var eE, eF, eG, eH, eI, eJ, bj, eK, eL, eM, bk, eN, an, eO, bl, eP int32
	var bm, eQ, eR, eS, eT, eU, eV, eW, eX, bn, eY, eZ, ao, e0, e1, bo int32
	var ap, e2, e3, z, e4, A, ge, bp, e5, e6, e7, e8, e9, fa, bq, br int32
	var fb, fc, bs, bt, fd, bu, gf, gg, fe, ff, gh, aq int32
	var gi, gj, gk, gl, gm, gn int64
	ar = 0
	if l3 <= 999 {
		goto o
	}
	B = l3 - l4
	if l3 != l4 {
		goto p
	}
q:
	cm = 2
	m.StepsLeft = b - 1
	fy = Fn16695(m, l5, l5+l3<<(uint(cm)%32)-l4<<(uint(cm)%32), B, l0, l5+B<<3)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 0 {
		goto r
	}
	fA = m.G0
	r = fA - 16
	m.G0 = r
	J = l3
	aE = l3<<2 + l1 - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fB != 0 {
		u = J
		goto t
	}
	cn = 1
	if cn < J {
		J = J - cn
		aE = aE - 4
		goto s
	}
	u = 0
t:
	K = l3
	aF = l3<<2 + l2 - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fC != 0 {
		v = K
		goto v
	}
	co = 1
	if co < K {
		K = K - co
		aF = aF - 4
		goto u
	}
	v = 0
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= 0 {
		s = f
		o = f
		t = f
		p = f
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = fD + f<<2 - 4
	L = f
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if fE != 0 {
		aH = L
		goto x
	}
	cp = 1
	if cp < L {
		aG = aG - 4
		L = L - cp
		goto w
	}
	aH = 0
x:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = f
	aI = fF + f<<2 - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fG != 0 {
		aJ = N
		goto z
	}
	cq = 1
	if cq < N {
		N = N - cq
		aI = aI - 4
		goto y
	}
	aJ = 0
z:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = fH + f<<2 - 4
	O = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fI != 0 {
		aL = O
		goto B
	}
	cr = 1
	if cr < O {
		aK = aK - 4
		O = O - cr
		goto A
	}
	aL = 0
B:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = f
	aM = fJ + f<<2 - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fK != 0 {
		s = P
		o = aJ
		t = aH
		p = aL
		goto e
	}
	cs = 1
	if cs < P {
		P = P - cs
		aM = aM - 4
		goto C
	}
	s = 0
	o = aJ
	t = aH
	p = aL
e:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ct
	if o == ct {
		goto D
	}
	if p == 0 {
		goto E
	}
	cu = u - t
	cv = v - p
	if cu < cv {
		goto F
	}
	aN = cv
G:
	cw = u - o
	cx = v - s
	if cw < cx {
		goto H
	}
	aO = cx
I:
	if aO < aN {
		goto J
	}
	e = aO
K:
	w = e + 2
	if 16 <= w {
		goto L
	}
	cA = w
M:
	c = cA
b:
	cB = c >> 1
	if cB < f {
		goto N
	}
	cC = cB
O:
	cD = 0
	if cD < c {
		goto P
	}
	cE = cD
Q:
	cF = (c+cE)<<2 + c<<3
	cG = cF + 16
	if uint32(cG) <= 32512 {
		goto R
	}
	m.StepsLeft = b - 1
	fT = Fn16532(m, r+12, cG)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	d = fT
S:
	Q = c << 2
	i = d + Q
	R = i + Q
	if l3 <= c {
		g = l3
		goto f
	}
	cI = Q + l1
	h = l3 - c
	cJ = 0
	if h != 1 {
		goto T
	}
	cU = l1
	cV = l1
	cW = cI
	cX = cJ
U:
	cY = *(*int32)(unsafe.Add(a, uint32(cW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cV)))
	aU = cY + fX
	cZ = aU + cX
	*(*int32)(unsafe.Add(a, uint32(cU))) = cZ
	c0 = base.B2i32(uint32(aU) < uint32(cY)) | base.B2i32(uint32(cZ) < uint32(aU))
V:
	if c0 == 0 {
		aV = ar
		goto g
	}
	if c < h {
		goto W
	}
	c1 = c
X:
	V = l1 + (l3<<2 - Q)
	c2 = c + c1 - l3 + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = c2 - 1
	if c3 == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(V)))
	c4 = fY + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 == 0 {
		V = V + 4
		c2 = c3
		goto Y
	}
	aV = ar
g:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = c5 + aV
	*(*int32)(unsafe.Add(a, uint32(l1))) = c6
	if uint32(c6) < uint32(c5) {
		goto aa
	}
ab:
	X = 0
	if h == X {
		ac = X
		goto c
	}
	c8 = c << 2
	c9 = l2 + c8
	da = 0
	if h != 1 {
		goto ac
	}
	dl = l2
	dm = l2
	dn = c9
	do = da
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(dn)))
	f2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	a1 = dp + f2
	dq = a1 + do
	*(*int32)(unsafe.Add(a, uint32(dl))) = dq
	dr = base.B2i32(uint32(a1) < uint32(dp)) | base.B2i32(uint32(dq) < uint32(a1))
ae:
	if dr == 0 {
		ac = X
		goto c
	}
	if c < h {
		goto af
	}
	ds = c
ag:
	ab = l2 + (l3<<2 - c8)
	dt = c + ds - l3 + 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt - 1
	if du == 0 {
		goto ai
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	dv = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dv
	if dv == 0 {
		ab = ab + 4
		dt = du
		goto ah
	}
	ac = X
c:
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	dx = dw + ac
	*(*int32)(unsafe.Add(a, uint32(l2))) = dx
	if uint32(dw) <= uint32(dx) {
		g = c
		goto f
	}
	ad = l2 + 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	dy = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dy
	if dy == 0 {
		ad = ad + 4
		goto aj
	}
	g = c
f:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn16590(m, d, c, l1, g, f5, s, R)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn16590(m, i, c, l2, g, f7, o, R)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	dz = g + s
	if c <= dz {
		goto h
	}
	dA = (c - dz) << 2
	if dA == 0 {
		goto h
	}
	dB = 2
	base.MemoryFill(m, d+g<<(uint(dB)%32)+s<<(uint(dB)%32), int32(0), dA)
h:
	dC = g + o
	if c <= dC {
		goto i
	}
	dD = (c - dC) << 2
	if dD == 0 {
		goto i
	}
	dE = 2
	base.MemoryFill(m, i+g<<(uint(dE)%32)+o<<(uint(dE)%32), int32(0), dD)
i:
	dF = 1
	dG = e + dF
	dH = 0
	if c != dF {
		goto ak
	}
	dU = d
	dV = d
	dW = i
	a6 = dH
al:
	dX = *(*int32)(unsafe.Add(a, uint32(dV)))
	dY = *(*int32)(unsafe.Add(a, uint32(dW)))
	dZ = dX - dY
	*(*int32)(unsafe.Add(a, uint32(dU))) = dZ - a6
	a7 = base.B2i32(uint32(dX) < uint32(dY)) | base.B2i32(uint32(dZ) < uint32(a6))
am:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 - a7
	if uint32(d0) < uint32(a7) {
		goto an
	}
ao:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn16590(m, i, c, l1, g, f9, p, R)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if dG != 0 {
		goto ap
	}
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn16590(m, d, c, l2, g, gc, t, R)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	eo = g + p
	if c <= eo {
		goto j
	}
	ep = (c - eo) << 2
	if ep == 0 {
		goto j
	}
	eq = 2
	base.MemoryFill(m, i+g<<(uint(eq)%32)+p<<(uint(eq)%32), int32(0), ep)
j:
	er = g + t
	if c <= er {
		goto k
	}
	es = (c - er) << 2
	if es == 0 {
		goto k
	}
	et = 2
	base.MemoryFill(m, d+g<<(uint(et)%32)+t<<(uint(et)%32), int32(0), es)
k:
	eu = 0
	if c != 1 {
		goto ar
	}
	eH = d
	eI = d
	eJ = i
	bj = eu
as:
	eK = *(*int32)(unsafe.Add(a, uint32(eI)))
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eM = eK - eL
	*(*int32)(unsafe.Add(a, uint32(eH))) = eM - bj
	bk = base.B2i32(uint32(eK) < uint32(eL)) | base.B2i32(uint32(eM) < uint32(bj))
at:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eN - bk
	if uint32(eN) < uint32(bk) {
		goto au
	}
av:
	if dG != 0 {
		goto aw
	}
ax:
	fb = 2
	fc = e << (uint(fb) % 32)
	bs = l2 + fc
	bt = l1 + fc
	fd = e + fb
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = fd - 1
	gf = *(*int32)(unsafe.Add(a, uint32(bt)))
	gg = *(*int32)(unsafe.Add(a, uint32(bs)))
	fe = 4
	if gf|gg == 0 {
		bs = bs - fe
		bt = bt - fe
		fd = bu
		goto ay
	}
	ff = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ff == 0 {
		aq = bu
		goto d
	}
	m.StepsLeft = b - 1
	Fn16533(m, ff)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aq = bu
d:
	m.G0 = r + 16
	m.StepsLeft = b
	return aq
o:
	bv = l4 << 2
	m.StepsLeft = b - 1
	bw = Fn16699(m, l1+bv, l2+bv, l3-l4, l0, l5)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if bw <= 0 {
		goto az
	}
	m.StepsLeft = b - 1
	fh = Fn16690(m, l0, bw+l4, l1, l2, l4, l5)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi == 0 {
		m.StepsLeft = b
		return fh
	}
a:
	m.StepsLeft = b
	return 0
az:
	m.StepsLeft = b
	return 0
p:
	as = l4 << 2
	at = l1 + as
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = B - 1
	if q != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = au
	fx = *(*int32)(unsafe.Add(a, uint32(l2+as)))
	aC = fx
	aD = l5 + l3<<2 - as
l:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	goto q
aA:
	bx = B - 2
	by = q & 7
	if by == 0 {
		goto aB
	}
	av = l5
	bz = by
	bA = au
	bB = q
	bC = at
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA
	bD = 1
	bE = bB - bD
	bF = 4
	bG = av + bF
	aw = bC + bF
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	bI = bz - bD
	if bI != 0 {
		av = bG
		bz = bI
		bA = bH
		bB = bE
		bC = aw
		goto aC
	}
	C = bG
	ax = bH
	bJ = bE
	bK = aw
aD:
	if 7 <= uint32(bx) {
		goto aE
	}
	bX = ax
	bY = C
aF:
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX
	bZ = 2
	b0 = l4 << (uint(bZ) % 32)
	az = l5 + l3<<(uint(bZ)%32) - b0
	E = l2 + b0
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	b2 = q & 7
	if b2 != 0 {
		goto aG
	}
	aA = b1
	b8 = E
	b9 = q
	H = az
aH:
	if uint32(bx) < 7 {
		aC = aA
		aD = H
		goto l
	}
	I = 0
	ca = aA
	cb = b9
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = I + H
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	cc = 4
	n = I + b8
	fq = *(*int32)(unsafe.Add(a, uint32(n+cc)))
	*(*int32)(unsafe.Add(a, uint32(l+cc))) = fq
	aB = 8
	fr = *(*int32)(unsafe.Add(a, uint32(n+aB)))
	*(*int32)(unsafe.Add(a, uint32(l+aB))) = fr
	cd = 12
	fs = *(*int32)(unsafe.Add(a, uint32(n+cd)))
	*(*int32)(unsafe.Add(a, uint32(l+cd))) = fs
	ce = 16
	ft = *(*int32)(unsafe.Add(a, uint32(n+ce)))
	*(*int32)(unsafe.Add(a, uint32(l+ce))) = ft
	cf = 20
	fu = *(*int32)(unsafe.Add(a, uint32(n+cf)))
	*(*int32)(unsafe.Add(a, uint32(l+cf))) = fu
	cg = 24
	fv = *(*int32)(unsafe.Add(a, uint32(n+cg)))
	*(*int32)(unsafe.Add(a, uint32(l+cg))) = fv
	ch = 28
	fw = *(*int32)(unsafe.Add(a, uint32(n+ch)))
	*(*int32)(unsafe.Add(a, uint32(l+ch))) = fw
	ci = 32
	cj = I + ci
	ck = *(*int32)(unsafe.Add(a, uint32(n+ci)))
	cl = cb - aB
	if cl != 0 {
		I = cj
		ca = ck
		cb = cl
		goto aI
	}
	aC = ck
	aD = cj + H
	goto l
aB:
	C = l5
	ax = au
	bJ = q
	bK = at
	goto aD
aE:
	bL = ax
	D = ar
	bM = bJ
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = C + D
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	bN = 4
	k = D + bK
	fj = *(*int32)(unsafe.Add(a, uint32(k+bN)))
	*(*int32)(unsafe.Add(a, uint32(j+bN))) = fj
	ay = 8
	fk = *(*int32)(unsafe.Add(a, uint32(k+ay)))
	*(*int32)(unsafe.Add(a, uint32(j+ay))) = fk
	bO = 12
	fl = *(*int32)(unsafe.Add(a, uint32(k+bO)))
	*(*int32)(unsafe.Add(a, uint32(j+bO))) = fl
	bP = 16
	fm = *(*int32)(unsafe.Add(a, uint32(k+bP)))
	*(*int32)(unsafe.Add(a, uint32(j+bP))) = fm
	bQ = 20
	fn = *(*int32)(unsafe.Add(a, uint32(k+bQ)))
	*(*int32)(unsafe.Add(a, uint32(j+bQ))) = fn
	bR = 24
	fo = *(*int32)(unsafe.Add(a, uint32(k+bR)))
	*(*int32)(unsafe.Add(a, uint32(j+bR))) = fo
	bS = 28
	fp = *(*int32)(unsafe.Add(a, uint32(k+bS)))
	*(*int32)(unsafe.Add(a, uint32(j+bS))) = fp
	bT = 32
	bU = D + bT
	bV = *(*int32)(unsafe.Add(a, uint32(k+bT)))
	bW = bM - ay
	if bW != 0 {
		bL = bV
		D = bU
		bM = bW
		goto aJ
	}
	bX = bV
	bY = C + bU
	goto aF
aG:
	F = 0
	b3 = b1
	b4 = q
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(F+az))) = b3
	b5 = b4 - 1
	b6 = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(F+E+b6)))
	G = F + b6
	if G != b2<<2 {
		F = G
		b3 = b7
		b4 = b5
		goto aK
	}
	aA = b7
	b8 = G + E
	b9 = b5
	H = G + az
	goto aH
r:
	m.StepsLeft = b
	return 0
D:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	fM = Fn16697(m, l2, v, l1, u, fL, p)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	aq = fM
	goto d
E:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	fP = Fn16697(m, l1, u, l2, v, fO, o)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	aq = fP
	goto d
F:
	aN = cu
	goto G
H:
	aO = cw
	goto I
J:
	e = aN
	goto K
L:
	if uint32(w) <= 60 {
		goto aL
	}
	if uint32(w) <= 120 {
		goto aM
	}
	if uint32(w) <= 598 {
		goto aN
	}
	cy = 1
	cz = int32(uint32(e+3) >> (uint(cy) % 32))
	m.StepsLeft = b - 1
	fR = Fn16579(m, cz, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fS = Fn16580(m, cz, fR)
	a = m.M
	b = m.StepsLeft
	cA = fS << (uint(cy) % 32)
	goto M
aL:
	c = (e + 3) & 126
	goto b
aM:
	c = (e + 5) & 252
	goto b
aN:
	c = (e + 9) & 2040
	goto b
N:
	cC = c
	goto O
P:
	cE = cC
	goto Q
R:
	cH = r - (cF+31)&-16
	m.G0 = cH
	d = cH
	goto S
T:
	S = l1
	T = l1
	U = cI
	cK = h & -2
	cL = cJ
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	fV = *(*int32)(unsafe.Add(a, uint32(T)))
	aP = cM + fV
	cN = cL + aP
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	aQ = 4
	cO = *(*int32)(unsafe.Add(a, uint32(U+aQ)))
	fW = *(*int32)(unsafe.Add(a, uint32(T+aQ)))
	aR = cO + fW
	cP = aR + (base.B2i32(uint32(aP) < uint32(cM)) | base.B2i32(uint32(cN) < uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(S+aQ))) = cP
	aS = base.B2i32(uint32(aR) < uint32(cO)) | base.B2i32(uint32(cP) < uint32(aR))
	aT = 8
	cQ = S + aT
	cR = U + aT
	cS = T + aT
	cT = cK - 2
	if cT != 0 {
		S = cQ
		T = cS
		U = cR
		cK = cT
		cL = aS
		goto aO
	}
	if h&1 == 0 {
		c0 = aS
		goto V
	}
	cU = cQ
	cV = cS
	cW = cR
	cX = aS
	goto U
W:
	c1 = h
	goto X
Z:
	aV = 1
	goto g
aa:
	W = l1 + 4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	c7 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = c7
	if c7 == 0 {
		W = W + 4
		goto aP
	}
	goto ab
ac:
	Y = l2
	Z = l2
	aa = c9
	db = h & -2
	dc = da
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aW = dd + f0
	de = dc + aW
	*(*int32)(unsafe.Add(a, uint32(Y))) = de
	aX = 4
	df = *(*int32)(unsafe.Add(a, uint32(aa+aX)))
	f1 = *(*int32)(unsafe.Add(a, uint32(Z+aX)))
	aY = df + f1
	dg = aY + (base.B2i32(uint32(aW) < uint32(dd)) | base.B2i32(uint32(de) < uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(Y+aX))) = dg
	aZ = base.B2i32(uint32(aY) < uint32(df)) | base.B2i32(uint32(dg) < uint32(aY))
	a0 = 8
	dh = Y + a0
	di = aa + a0
	dj = Z + a0
	dk = db - 2
	if dk != 0 {
		Y = dh
		Z = dj
		aa = di
		db = dk
		dc = aZ
		goto aQ
	}
	if h&1 == 0 {
		dr = aZ
		goto ae
	}
	dl = dh
	dm = dj
	dn = di
	do = aZ
	goto ad
af:
	ds = h
	goto ag
ai:
	ac = 1
	goto c
ak:
	ae = d
	af = d
	ag = i
	dI = c & -2
	a2 = dH
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	dK = *(*int32)(unsafe.Add(a, uint32(ag)))
	dL = dJ - dK
	*(*int32)(unsafe.Add(a, uint32(ae))) = dL - a2
	a3 = 4
	dM = *(*int32)(unsafe.Add(a, uint32(af+a3)))
	dN = *(*int32)(unsafe.Add(a, uint32(ag+a3)))
	dO = dM - dN
	dP = base.B2i32(uint32(dJ) < uint32(dK)) | base.B2i32(uint32(dL) < uint32(a2))
	*(*int32)(unsafe.Add(a, uint32(ae+a3))) = dO - dP
	a4 = base.B2i32(uint32(dM) < uint32(dN)) | base.B2i32(uint32(dO) < uint32(dP))
	a5 = 8
	dQ = ae + a5
	dR = ag + a5
	dS = af + a5
	dT = dI - 2
	if dT != 0 {
		ae = dQ
		af = dS
		ag = dR
		dI = dT
		a2 = a4
		goto aR
	}
	if c&1 == 0 {
		a7 = a4
		goto am
	}
	dU = dQ
	dV = dS
	dW = dR
	a6 = a4
	goto al
an:
	ah = d + 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = d1 - 1
	if d1 == 0 {
		ah = ah + 4
		goto aS
	}
	goto ao
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto aT
	}
	d2 = e & 7
	if d2 == 0 {
		goto aU
	}
	a9 = l1
	d3 = d
	d4 = a8
	d5 = e
	d6 = 0 - d2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = d4
	d7 = 1
	d8 = d5 - d7
	d9 = 4
	ea = a9 + d9
	ba = d3 + d9
	eb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ec = d6 + d7
	if ec != 0 {
		a9 = ea
		d3 = ba
		d4 = eb
		d5 = d8
		d6 = ec
		goto aV
	}
	ai = ea
	ed = ba
	bb = eb
	ee = d8
aW:
	if uint32(e) < 8 {
		bd = ai
		be = bb
		goto m
	}
	ef = bb
	eg = ee
	aj = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = ai + aj
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	eh = 4
	y = ed + aj
	gb = *(*int32)(unsafe.Add(a, uint32(y+eh)))
	*(*int32)(unsafe.Add(a, uint32(x+eh))) = gb
	bc = 8
	gi = *(*int64)(unsafe.Add(a, uint32(y+bc)))
	*(*int64)(unsafe.Add(a, uint32(x+bc))) = gi
	ei = 16
	gj = *(*int64)(unsafe.Add(a, uint32(y+ei)))
	*(*int64)(unsafe.Add(a, uint32(x+ei))) = gj
	ej = 24
	gk = *(*int64)(unsafe.Add(a, uint32(y+ej)))
	*(*int64)(unsafe.Add(a, uint32(x+ej))) = gk
	ek = 32
	el = aj + ek
	em = *(*int32)(unsafe.Add(a, uint32(y+ek)))
	en = eg - bc
	if en != 0 {
		ef = em
		eg = en
		aj = el
		goto aX
	}
	bd = ai + el
	be = em
m:
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	goto aq
aT:
	bd = l1
	be = a8
	goto m
aU:
	ai = l1
	ed = d
	bb = a8
	ee = e
	goto aW
ar:
	ak = d
	al = d
	am = i
	ev = c & -2
	bf = eu
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(al)))
	ex = *(*int32)(unsafe.Add(a, uint32(am)))
	ey = ew - ex
	*(*int32)(unsafe.Add(a, uint32(ak))) = ey - bf
	bg = 4
	ez = *(*int32)(unsafe.Add(a, uint32(al+bg)))
	eA = *(*int32)(unsafe.Add(a, uint32(am+bg)))
	eB = ez - eA
	eC = base.B2i32(uint32(ew) < uint32(ex)) | base.B2i32(uint32(ey) < uint32(bf))
	*(*int32)(unsafe.Add(a, uint32(ak+bg))) = eB - eC
	bh = base.B2i32(uint32(ez) < uint32(eA)) | base.B2i32(uint32(eB) < uint32(eC))
	bi = 8
	eD = ak + bi
	eE = am + bi
	eF = al + bi
	eG = ev - 2
	if eG != 0 {
		ak = eD
		al = eF
		am = eE
		ev = eG
		bf = bh
		goto aY
	}
	if c&1 == 0 {
		bk = bh
		goto at
	}
	eH = eD
	eI = eF
	eJ = eE
	bj = bh
	goto as
au:
	an = d + 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = eO - 1
	if eO == 0 {
		an = an + 4
		goto aZ
	}
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a0
	}
	eP = e & 7
	if eP == 0 {
		goto a1
	}
	bm = l2
	eQ = d
	eR = 0 - eP
	eS = e
	eT = bl
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eT
	eU = 1
	eV = eS - eU
	eW = 4
	eX = bm + eW
	bn = eQ + eW
	eY = *(*int32)(unsafe.Add(a, uint32(bn)))
	eZ = eR + eU
	if eZ != 0 {
		bm = eX
		eQ = bn
		eR = eZ
		eS = eV
		eT = eY
		goto a2
	}
	ao = eX
	e0 = bn
	e1 = eV
	bo = eY
a3:
	if uint32(e) < 8 {
		bq = ao
		br = bo
		goto n
	}
	ap = 0
	e2 = e1
	e3 = bo
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = ao + ap
	*(*int32)(unsafe.Add(a, uint32(z))) = e3
	e4 = 4
	A = e0 + ap
	ge = *(*int32)(unsafe.Add(a, uint32(A+e4)))
	*(*int32)(unsafe.Add(a, uint32(z+e4))) = ge
	bp = 8
	gl = *(*int64)(unsafe.Add(a, uint32(A+bp)))
	*(*int64)(unsafe.Add(a, uint32(z+bp))) = gl
	e5 = 16
	gm = *(*int64)(unsafe.Add(a, uint32(A+e5)))
	*(*int64)(unsafe.Add(a, uint32(z+e5))) = gm
	e6 = 24
	gn = *(*int64)(unsafe.Add(a, uint32(A+e6)))
	*(*int64)(unsafe.Add(a, uint32(z+e6))) = gn
	e7 = 32
	e8 = ap + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(A+e7)))
	fa = e2 - bp
	if fa != 0 {
		ap = e8
		e2 = fa
		e3 = e9
		goto a4
	}
	bq = ao + e8
	br = e9
n:
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	goto ax
a0:
	bq = l2
	br = bl
	goto n
a1:
	ao = l2
	e0 = d
	e1 = e
	bo = bl
	goto a3
}
func Fn16699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, L, o, p, e, i, N, j, w, x, O, f, y, P, d, q int32
	var c, g, k, r, z, h, A, B, C, D, E, Q, s, F, R, S int32
	var T, U, l, t, G, H, I, J, K, u, V, n int32
	v = 0
	L = m.G0
	o = L - 32
	m.G0 = o
	p = base.I32_div_s(l2, int32(2))
	e = p + 1
	if l2 <= e {
		n = v
		goto b
	}
	if l2 < 400 {
		goto g
	}
	m.StepsLeft = a - 1
	i = Fn16696(m, l3, l0, l1, l2, p, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	j = l2
i:
	w = int32(uint32(l2*3)>>2) + 1
	if j <= w {
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn16693(m, j, l0, l1, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x == 0 {
		n = i
		goto b
	}
	f = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f <= w {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn16693(m, f, l0, l1, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y != 0 {
		f = y
		goto k
	}
	n = f
b:
	m.G0 = o + 32
	m.StepsLeft = a
	return n
c:
	J = H
	K = I
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn16693(m, J, l0, l1, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		J = u
		K = u
		goto m
	}
	n = K
	goto b
g:
	H = l2
	I = v
	goto c
d:
	if d <= p+3 {
		l = d
		t = q
		goto e
	}
	c = o + 8
	g = 1
	k = e<<(uint(g)%32) - d + g
	r = d - k
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	z = base.I32_div_s(r+g, int32(2))
	h = z + g
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h == 0 {
		goto f
	}
	A = z<<4 + 16
	if A == 0 {
		goto f
	}
	base.MemoryFill(m, l4, int32(0), A)
f:
	B = l4 + h*12
	C = 1
	*(*int32)(unsafe.Add(b, uint32(B))) = C
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l4 + h<<3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4 + h<<2
	*(*int32)(unsafe.Add(b, uint32(l4))) = C
	D = 2
	E = k << (uint(D) % 32)
	Q = base.I32_div_s(r+1, D)
	s = l4 + Q<<4 + 16
	m.StepsLeft = a - 1
	F = Fn16699(m, l0+E, l1+E, r, c, s)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if F <= 0 {
		l = d
		t = q
		goto e
	}
	m.StepsLeft = a - 1
	S = Fn16690(m, c, k+F, l0, l1, k, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16689(m, l3, c, s)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = S
	t = 1
e:
	if t != 0 {
		goto n
	}
	G = 0
o:
	H = l
	I = G
	goto c
a:
	m.StepsLeft = a
	return 0
h:
	j = i
	goto i
j:
	d = j
	q = base.B2i32(i != 0)
	goto d
l:
	d = f
	q = 1
	goto d
n:
	G = l
	goto o
}
func Fn19227(m *base.Module, l0 int32, l1 int32) {
	t := m.StepsLeft
	a := m.M
	var b, c, bl, P, w, ak, bm, i, o, k, j, e, u, g, al, A int32
	var h, Z, bn, cZ, c0, c1, c2, c3, bo, c4, c5, am, c6, c7, an, bp int32
	var ao, bq, br, bs, c8, ap, aq, Q, ar, c9, bt, bu, as, da, at, bv int32
	var au, bw, bx, by, db, av, aw, R, ax, ay, bz, az, bA, bB, bC, dc int32
	var aA, aB, bD, d, B, f, bE, dd, bF, aC, bG, aD, bH, bI, bJ, de int32
	var aE, aF, df, H, S, aG, bK, dg, aH, bL, aI, bM, bN, bO, dh, bP int32
	var bQ, di, dj, bR, dk, bS, bT, dl, bU, bV, aJ, bW, aK, bX, bY, bZ int32
	var dm, aL, aM, v, T, dn, aN, aO, do, aP, b0, dp, b1, aQ, b2, b3 int32
	var b4, dq, dr, b5, aR, ds, aS, dt, du, b6, b7, b8, dv, dw, b9, ca int32
	var aT, dx, aU, dy, dz, U, V, dA, l, dB, I, dC, dD, aV, cb, aW int32
	var cc, cd, ce, dE, aX, aY, W, aZ, cf, a0, cg, a1, ch, a2, dF, dG int32
	var ci, aa, dH, dI, cj, ck, dJ, cl, ab, p, J, cm, cn, a3, x, dK int32
	var co, dL, cp, a4, dM, cq, cr, cs, dN, dO, ac, K, ad, ct, a5, cu int32
	var cv, cw, dP, a6, a7, cx, a8, cy, cz, cA, dQ, a9, ba, r, L, X int32
	var cB, dR, cC, cD, bb, cE, cF, cG, dS, Y, dT, y, cH, cI, bc, cJ int32
	var bd, cK, cL, cM, dU, C, D, E, ae, af, be, ag, bf, ah, dV, dW int32
	var dX, dY, ai, cN, cO, dZ, cP, bg, d0, q, n, cQ, d1, cR, N, s int32
	var aj, z, d2, cS, cT, cU, d3, d4, d5, O, cV, d6, bh, d7, cW, bi int32
	var d8, bj, cX, cY, d9, bk, F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto B
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = 0
	if base.B2i32(uint32(P) <= uint32(w))|base.B2i32(bm < ak) == bm {
		goto C
	}
	N = b
	s = bl
	aj = ak
	z = w
i:
	if 0 < aj {
		F = s
		G = z
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if base.B2i32(d2 == 0)|base.B2i32(z != P) != 0 {
		F = s
		G = z
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	cT = cS - 217
	cU = 0
	if base.B2i32(23 < uint32(cT))|base.B2i32(int32(1)<<(uint(cT)%32)&12582913 == cU) == cU {
		goto D
	}
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(d5)
E:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O == 65535 {
		F = s
		G = z
		goto c
	}
	cV = 2
	if base.B2i32(O < 161)|base.B2i32(uint32(O-2404) < uint32(cV))|base.B2i32(uint32(O-8204) < uint32(cV)) == 0 {
		goto F
	}
	bh = O
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s) < uint32(d7) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(bj)+65)))
	cY = 1
	d9 = cX + cY
	*(*uint8)(unsafe.Add(a, uint32(bj)+65)) = uint8(d9)
	*(*uint16)(unsafe.Add(a, uint32(bj+cX<<(uint(cY)%32)+116))) = uint16(bh)
	bk = s
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	F = bk
	G = z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	m.StepsLeft = t
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = t
	return
C:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 0 - w
	k = b + 116
	j = bl
	e = w
	u = ak
I:
	t--
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	g = 0
J:
	t--
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	al = base.B2i32(uint32(i) <= uint32(j))
	if al == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	F = j
	G = e
	goto c
L:
	N = b
	s = j
	aj = u
	z = A + 1
	goto i
l:
	d1 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d1)
	cR = g + 1
	if uint32(e+cR) < uint32(P) {
		g = cR
		goto J
	}
	goto L
b:
	if n <= 0 {
		goto M
	}
N:
	N = b
	s = q
	aj = n
	z = A + 1
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	cP = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bg = 1
	d0 = cP + bg
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(d0)
	*(*uint16)(unsafe.Add(a, uint32(b+cP<<(uint(bg)%32)+116))) = uint16(bt)
	F = Q
	G = A + bg
	goto c
K:
	A = e + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Z != 239 {
		goto P
	}
	if uint32((h-66)&255) <= 9 {
		goto Q
	}
	if h != 64 {
		goto R
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = c3
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	goto l
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(h)
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(cN)+36)) = uint8(cO)
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = cN
	s = ai
	aj = dZ
	z = A + cO
	goto i
m:
	switch h - 217 {
	case 0, 22, 23:
		goto T
	case 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 18, 19, 20, 21:
		goto U
	case 7:
		goto V
	case 15:
		goto W
	case 16:
		goto X
	case 17:
		goto Y
	default:
	}
	switch h - 10 {
	case 0, 3:
		goto Z
	default:
	}
U:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[45]))))
	if uint32(h) < 161 {
		ab = ci
		goto j
	}
	aa = ci
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa&127)+uint32(_consts[46]))))
	if dH&dI != 0 {
		ab = aa
		goto j
	}
	cj = 65535
	if h != 208 {
		goto ab
	}
	ck = aa
ac:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if dJ != 768 {
		goto ad
	}
	cl = ck
ae:
	ab = cl
j:
	p = ab
	J = h
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(J)
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cm == 65535 {
		ae = d
		af = p
		be = f
		goto n
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	a3 = base.B2i32(cn != 256)
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a3|base.B2i32(79 < uint32(x-2560)) == 0 {
		goto af
	}
	if x == 0 {
		r = d
		L = f
		goto ag
	}
o:
	if uint32(d) < uint32(i) {
		goto ah
	}
	cy = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cy
	cz = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cA = 1
	dQ = cz + cA
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dQ)
	*(*uint16)(unsafe.Add(a, uint32(k+cz<<(uint(cA)%32)))) = uint16(x)
	a9 = d
	ba = cy
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	r = a9
	L = ba
ag:
	if a3|base.B2i32(p != 2306) == 0 {
		goto ai
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3|base.B2i32(p != 2381)|base.B2i32(uint32(Y-2384) < 4294967216) != 0 {
		y = Y
		goto g
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[47]))))
	if dT&1 == 0 {
		y = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 256
	C = r
	D = 2381
	E = L
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	ae = C
	af = D
	be = E
n:
	if af == 65535 {
		goto aj
	}
	ag = ae
	bf = af
	ah = be
q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if dV == 0 {
		q = ag
		n = ah
		goto b
	}
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(dW)
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dY
	q = ag
	n = ah
	goto b
ak:
	at = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if at != 0 {
		goto al
	}
	R = j
	ax = u
am:
	if h == 232 {
		goto an
	}
	ay = 8205
ao:
	if uint32(R) < uint32(i) {
		goto ap
	}
	bA = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	bB = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bC = 1
	dc = bB + bC
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dc)
	*(*uint16)(unsafe.Add(a, uint32(b+bB<<(uint(bC)%32)+116))) = uint16(ay)
	aA = R
	aB = bA
r:
	bD = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bD)
	d = aA
	B = bD
	f = aB
	goto m
aq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	da = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(da)
	ai = j
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	ai = j
	goto f
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 191 {
		goto as
	}
	am = 2386
at:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(am&114)+uint32(_consts[46]))))
	if c5&c6 == 0 {
		goto s
	}
	c7 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c7)
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if an != 0 {
		goto au
	}
	Q = j
	ar = u
av:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	bt = c9 + am
	if uint32(i) <= uint32(Q) {
		goto O
	}
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bt)
	bu = Q + 2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as == 0 {
		q = bu
		n = ar
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as + 4
	*(*int32)(unsafe.Add(a, uint32(as))) = w ^ -1 + e + g
	q = bu
	n = ar
	goto b
P:
	if Z == 217 {
		goto ak
	}
	if Z != 240 {
		d = j
		B = Z
		f = u
		goto m
	}
	if 77 < uint32((h+95)&255) {
		goto aq
	}
	switch h - 184 {
	case 0, 7:
		goto ar
	default:
		goto s
	}
R:
	if uint32((h-33)&255) < 31 {
		goto l
	}
	c4 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ai = j
	goto f
Q:
	bn = h & 15 << 2
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[48]))))
	c0 = cZ << 7
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(c0)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[49]))))
	bo = c1
	goto S
as:
	am = 2416
	goto at
au:
	if al == 0 {
		goto aw
	}
	bq = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bq
	br = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bs = 1
	c8 = br + bs
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(c8)
	*(*uint16)(unsafe.Add(a, uint32(b+br<<(uint(bs)%32)+116))) = uint16(an)
	ap = j
	aq = bq
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	Q = ap
	ar = aq
	goto av
aw:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(an)
	bp = j + 2
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao == 0 {
		ap = bp
		aq = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao + 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = e - w + g
	ap = bp
	aq = u
	goto t
al:
	if al == 0 {
		goto ax
	}
	bw = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bw
	bx = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	by = 1
	db = bx + by
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(db)
	*(*uint16)(unsafe.Add(a, uint32(b+bx<<(uint(by)%32)+116))) = uint16(at)
	av = j
	aw = bw
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	R = av
	ax = aw
	goto am
ax:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(at)
	bv = j + 2
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == 0 {
		av = bv
		aw = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au + 4
	*(*int32)(unsafe.Add(a, uint32(au))) = e - w + g
	av = bv
	aw = u
	goto u
an:
	ay = 32
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(ay)
	bz = R + 2
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az == 0 {
		aA = bz
		aB = ax
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az + 4
	*(*int32)(unsafe.Add(a, uint32(az))) = w ^ -1 + e + g
	aA = bz
	aB = ax
	goto r
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	ai = ae
	goto f
X:
	if B == 232 {
		goto ay
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(B == 192)&base.B2i32(bV == 256) == 0 {
		goto az
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ != 0 {
		goto aA
	}
	v = d
	T = f
aB:
	if uint32(v) < uint32(i) {
		goto aC
	}
	b6 = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = b6
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	b8 = 1
	dv = b7 + b8
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dv)
	dw = 2652
	*(*uint16)(unsafe.Add(a, uint32(k+b7<<(uint(b8)%32)))) = uint16(dw)
	b9 = v
	ca = b6
aD:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	dx = aT + 2
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dx)
	aU = 1
	dy = 2637
	*(*uint16)(unsafe.Add(a, uint32(k+aT<<(uint(aU)%32)))) = uint16(dy)
	dz = 2617
	*(*uint16)(unsafe.Add(a, uint32(k+base.I32_extend8_s(aT+aU)<<(uint(aU)%32)))) = uint16(dz)
	U = b9
	V = ca
h:
	dA = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	q = U
	n = V
	goto b
aE:
	if bE&135 != 0 {
		goto aF
	}
	bU = 65535
aG:
	p = bU
	J = 224
	goto e
Z:
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bT)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(bT)%32))+uint32(_consts[45]))))
	ab = dl
	goto j
W:
	if B == 232 {
		goto aH
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dk != 0 {
		goto aI
	}
	bS = 65535
aJ:
	p = bS
	J = 232
	goto e
Y:
	if B == 234 {
		goto aK
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dj&128 != 0 {
		goto aL
	}
	bR = 65535
aM:
	p = bR
	J = 234
	goto e
T:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bF == 65535 {
		q = d
		n = f
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aC != 0 {
		goto aN
	}
	H = bF
	S = d
	aG = f
aO:
	bK = 2
	if base.B2i32(H < 161)|base.B2i32(uint32(H-2404) < uint32(bK))|base.B2i32(uint32(H-8204) < uint32(bK)) == 0 {
		goto aP
	}
	aH = H
aQ:
	if uint32(S) < uint32(i) {
		goto aR
	}
	bM = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bM
	bN = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bO = 1
	dh = bN + bO
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dh)
	*(*uint16)(unsafe.Add(a, uint32(k+bN<<(uint(bO)%32)))) = uint16(aH)
	bP = S
	bQ = bM
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	q = bP
	n = bQ
	goto b
V:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(bE&128 == 0)|base.B2i32(B&255 != 164) != 0 {
		goto aE
	}
	dd = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dd)
	ag = d
	bf = 2308
	ah = f
	goto q
aN:
	if uint32(d) < uint32(i) {
		goto aT
	}
	bH = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
	bI = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bJ = 1
	de = bI + bJ
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(de)
	*(*uint16)(unsafe.Add(a, uint32(k+bI<<(uint(bJ)%32)))) = uint16(aC)
	aE = d
	aF = bH
v:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = df
	S = aE
	aG = aF
	goto aO
aT:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aC)
	bG = d + 2
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD == 0 {
		aE = bG
		aF = f
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD + 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = e + o + g
	aE = bG
	aF = f
	goto v
aP:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	aH = H + dg
	goto aQ
aR:
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aH)
	bL = S + 2
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aI == 0 {
		bP = bL
		bQ = aG
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI + 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = e + o + g - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	q = bL
	n = aG
	goto b
aK:
	di = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(di)
	ag = d
	bf = 2405
	ah = f
	goto q
aL:
	bR = 2404
	goto aM
aH:
	p = 8204
	J = 65534
	goto e
aI:
	bS = 2381
	goto aJ
aF:
	bU = 2374
	goto aG
ay:
	p = 8205
	J = 65534
	goto e
w:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[45]))))
	aa = dG
	goto aa
a:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I&255)+uint32(_consts[46]))))
	if dB&dC == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	dD = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dD)
	if bV != 256 {
		ae = d
		af = I
		be = f
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aV != 0 {
		goto aU
	}
	W = d
	aZ = f
aV:
	cf = 2
	if base.B2i32(uint32(I-2404) < uint32(cf))|base.B2i32(uint32(I-8204) < uint32(cf)) != 0 {
		goto aW
	}
	a0 = I + 256
aX:
	if uint32(W) < uint32(i) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ch = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	a2 = 1
	dF = ch + a2
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dF)
	*(*uint16)(unsafe.Add(a, uint32(b+ch<<(uint(a2)%32)+116))) = uint16(a0)
	F = W
	G = A + a2
	goto c
aZ:
	l = 55417132
	goto a
a0:
	l = 55417128
	goto a
a1:
	l = 55417124
	goto a
a2:
	l = 55417120
	goto a
a3:
	l = 55417116
	goto a
a4:
	l = 55417112
	goto a
a5:
	l = 55417108
	goto a
a6:
	l = 55417104
	goto a
a7:
	l = 55417100
	goto a
a8:
	l = 55417096
	goto a
a9:
	l = 55417092
	goto a
ba:
	l = 55417088
	goto a
bb:
	l = 55417084
	goto a
bc:
	l = 55417080
	goto a
az:
	switch B&255 - 161 {
	case 0:
		goto ba
	default:
		goto w
	case 5:
		l = 55417076
		goto a
	case 6:
		goto a1
	case 9:
		goto a2
	case 18:
		goto a9
	case 19:
		goto a8
	case 20:
		goto a7
	case 25:
		goto a6
	case 30:
		goto a5
	case 31:
		goto a4
	case 40:
		goto a3
	case 58:
		goto a0
	case 59:
		goto aZ
	case 62:
		goto bb
	case 73:
		goto bc
	}
aA:
	if uint32(d) < uint32(i) {
		goto bd
	}
	bX = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	bY = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bZ = 1
	dm = bY + bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dm)
	*(*uint16)(unsafe.Add(a, uint32(k+bY<<(uint(bZ)%32)))) = uint16(aJ)
	aL = d
	aM = bX
x:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	v = aL
	T = aM
	goto aB
bd:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aJ)
	bW = d + 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aK == 0 {
		aL = bW
		aM = f
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK + 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = e + o + g
	aL = bW
	aM = f
	goto x
aC:
	dn = 2652
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(dn)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN != 0 {
		goto be
	}
bf:
	aO = v + 2
	if 0 < T {
		goto bg
	}
	if uint32(aO) < uint32(i) {
		goto bh
	}
	b5 = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = b5
	aR = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	ds = aR + 2
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(ds)
	aS = 1
	dt = 2637
	*(*uint16)(unsafe.Add(a, uint32(k+aR<<(uint(aS)%32)))) = uint16(dt)
	du = 2617
	*(*uint16)(unsafe.Add(a, uint32(k+base.I32_extend8_s(aR+aS)<<(uint(aS)%32)))) = uint16(du)
	U = aO
	V = b5
	goto h
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aN + 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = e + o + g - 1
	goto bf
bg:
	b9 = aO
	ca = T
	goto aD
bh:
	do = 2637
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(do)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP != 0 {
		goto bi
	}
bj:
	b0 = v + 4
	if uint32(b0) < uint32(i) {
		goto bk
	}
	b2 = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = b2
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	b4 = 1
	dq = b3 + b4
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dq)
	dr = 2617
	*(*uint16)(unsafe.Add(a, uint32(k+b3<<(uint(b4)%32)))) = uint16(dr)
	U = b0
	V = b2
	goto h
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aP + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = e + o + g - 1
	goto bj
bk:
	dp = 2617
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(dp)
	b1 = v + 6
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ == 0 {
		U = b1
		V = T
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aQ + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + o + g - 1
	U = b1
	V = T
	goto h
aU:
	if uint32(d) < uint32(i) {
		goto bl
	}
	cc = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cc
	cd = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	ce = 1
	dE = cd + ce
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dE)
	*(*uint16)(unsafe.Add(a, uint32(k+cd<<(uint(ce)%32)))) = uint16(aV)
	aX = d
	aY = cc
y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	W = aX
	aZ = aY
	goto aV
bl:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aV)
	cb = d + 2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW == 0 {
		aX = cb
		aY = f
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aW + 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = e + o + g
	aX = cb
	aY = f
	goto y
aW:
	a0 = I
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(a0)
	cg = W + 2
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a1 == 0 {
		q = cg
		n = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1 + 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = e + o + g - 1
	q = cg
	n = aZ
	goto b
ab:
	ck = cj
	goto ac
ad:
	cl = cj
	goto ae
af:
	if cm != 2381 {
		goto o
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[50]))))
	if base.B2i32(dK&1 == 0)|base.B2i32(p+256 != x) != 0 {
		goto o
	}
	co = e + o + g - 2
	if uint32(d) < uint32(i) {
		goto bm
	}
	cq = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cq
	cr = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cs = 1
	dN = cr + cs
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dN)
	dO = 2673
	*(*uint16)(unsafe.Add(a, uint32(k+cr<<(uint(cs)%32)))) = uint16(dO)
	ac = x
	K = d
	ad = cq
z:
	if uint32(K) < uint32(i) {
		goto bn
	}
	cu = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cu
	cv = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cw = 1
	dP = cv + cw
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dP)
	*(*uint16)(unsafe.Add(a, uint32(k+cv<<(uint(cw)%32)))) = uint16(ac)
	a6 = K
	a7 = cu
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	q = a6
	n = a7
	goto b
bm:
	dL = 2673
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dL)
	cp = d + 2
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a4 == 0 {
		ac = x
		K = cp
		ad = f
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4 + 4
	dM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ac = dM
	K = cp
	ad = f
	goto z
bn:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ac)
	ct = K + 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a5 == 0 {
		a6 = ct
		a7 = ad
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a5 + 4
	a6 = ct
	a7 = ad
	goto A
ah:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	cx = d + 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a8 == 0 {
		a9 = cx
		ba = f
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a8 + 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = e + o + g
	a9 = cx
	ba = f
	goto p
g:
	cH = 2
	if base.B2i32(y < 161)|base.B2i32(uint32(y-2404) < uint32(cH))|base.B2i32(uint32(y-8204) < uint32(cH)) == 0 {
		goto bo
	}
	bc = y
bp:
	if uint32(r) < uint32(i) {
		goto bq
	}
	cK = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cK
	cL = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cM = 1
	dU = cL + cM
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dU)
	*(*uint16)(unsafe.Add(a, uint32(k+cL<<(uint(cM)%32)))) = uint16(bc)
	C = r
	D = p
	E = cK
	goto d
ai:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(X-2384) < 4294967216 {
		y = X
		goto g
	}
	cB = X + 256
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[47]))))
	if uint32(dR) < 2 {
		y = X
		goto g
	}
	if !(uint32(r) < uint32(i)) {
		cE = 15
		*(*int32)(unsafe.Add(a, uint32(l1))) = cE
		cF = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
		cG = 1
		dS = cF + cG
		*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dS)
		*(*uint16)(unsafe.Add(a, uint32(k+cF<<(uint(cG)%32)))) = uint16(cB)
		C = r
		D = 2416
		E = cE
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cB)
	cC = r + 2
	cD = 2416
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bb == 0 {
		C = cC
		D = cD
		E = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bb + 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = e + o + g - 1
	C = cC
	D = cD
	E = L
	goto d
bo:
	cI = y + cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	bc = cI
	goto bp
bq:
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bc)
	cJ = r + 2
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bd == 0 {
		C = cJ
		D = p
		E = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bd + 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = e + o + g - 1
	C = cJ
	D = p
	E = L
	goto d
M:
	cQ = A + 1
	if uint32(cQ) < uint32(P) {
		j = q
		e = cQ
		u = n
		goto I
	}
	goto N
D:
	*(*uint8)(unsafe.Add(a, uint32(N)+37)) = uint8(cS)
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(d3)
	d4 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d4)
	goto E
F:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	bh = O + d6
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bh)
	cW = s + 2
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bi == 0 {
		bk = cW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bi + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d8 ^ -1 + P
	bk = cW
	goto k
}
func Fn20489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eP, ki, c, kj, eQ, s, d, eR, cz, eS, eT, cA, aD, bL, kk, C int32
	var t, eU, kl, eV, km, eW, eX, kn, eY, ko, eZ, e0, kp, e1, kq, e2 int32
	var e3, e4, kr, ks, cB, aE, kt, e5, e6, e7, ku, e8, bM, e9, cC, kv int32
	var fa, cD, fb, kw, fc, cE, fd, kx, cF, fe, ky, ff, fg, aj, kz, cG int32
	var kA, fh, fi, aF, w, n, aG, fj, cH, fk, e, fl, kB, kC, D, kD int32
	var cI, kE, bN, fm, fn, kF, kG, kH, kI, kJ, kK, kL, aH, kM, aI, y int32
	var fo, kN, fp, kO, fq, fr, kP, kQ, cJ, aJ, kR, fs, ft, fu, kS, fv int32
	var bO, fw, cK, kT, fx, cL, fy, kU, fz, cM, fA, kV, cN, fB, kW, fC int32
	var fD, aK, kX, kY, kZ, k0, aL, k1, aM, z, fE, k2, fF, k3, fG, fH int32
	var k4, k5, cO, aN, k6, fI, fJ, fK, k7, fL, bP, fM, cP, k8, fN, cQ int32
	var fO, k9, fP, cR, fQ, la, cS, fR, lb, fS, fT, aO, lc, ld, le, lf int32
	var aP, bf, lg, h, P, lh, cT, cU, fU, li, fV, fW, fX, fY, fZ, cV int32
	var cW, bg, lj, o, lk, ll, cX, bQ, lm, f0, cY, cZ, aQ, ln, c0, f1 int32
	var lo, f2, lp, f3, f4, c1, f5, c2, f6, lq, bR, f7, f8, bh, f9, c3 int32
	var lr, c4, ga, ls, gb, gc, c5, gd, lt, ge, Q, R, S, bi, gf, gg int32
	var gh, c6, bS, lu, E, lv, gi, gj, c7, lw, gk, c8, c9, bj, gl, lx int32
	var gm, da, gn, bT, gp, gq, bk, gr, gs, gt, ly, gu, bU, db, bV, T int32
	var ak, al, am, gv, gw, gx, lz, gy, dc, dd, lA, gz, bl, lB, lC, F int32
	var lD, de, lE, bW, gA, gB, lF, lG, lH, lI, lJ, lK, lL, aR, aS, bX int32
	var lM, i, lN, U, lO, df, dg, gC, lP, gD, gE, gF, gG, gH, dh, di int32
	var bm, lQ, p, lR, lS, dj, bY, lT, gI, dk, dl, aT, lU, dm, gJ, lV int32
	var gK, lW, gL, gM, dn, gN, do, gO, lX, bZ, gP, gQ, bn, gR, dp, lY int32
	var dq, gS, lZ, gT, gU, dr, gV, l6, gW, V, W, X, bo, gX, gY, gZ int32
	var ds, b0, l7, G, l8, g0, g1, dt, l9, g2, du, dv, bp, g3, ma, g4 int32
	var dw, g5, b1, g6, g7, bq, g8, g9, ha, mb, hb, b2, dx, b3, Y, an int32
	var ao, ap, hc, hd, he, mc, hf, dy, dz, md, me, hg, az, mf, mg, mh int32
	var H, mi, dA, mj, b4, hh, hi, mk, ml, mm, mn, mo, mp, mq, dB, b5 int32
	var mr, ms, A, mt, mu, hj, hk, mv, hl, b6, hm, br, mw, hn, mx, ho int32
	var bs, my, dC, bt, dD, hp, mz, hq, dE, mA, hr, mB, dF, hs, mC, dG int32
	var mD, mE, mF, mG, mH, mI, mJ, dH, Z, b7, ht, hu, b8, mK, mL, mM int32
	var mN, aa, mO, mP, b9, hv, mQ, hw, ca, bu, hx, mR, hy, mS, hz, bv int32
	var mT, cb, bw, dI, hA, mU, hB, dJ, hC, mV, hD, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, dK, m8, m9, na, nb, nc, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, aA, dL, cc, nq, hE, nr int32
	var ns, I, nt, nu, hF, nv, hG, hH, bx, hI, dM, nw, hJ, nx, hK, ny int32
	var hL, nz, hM, cd, ce, hN, hO, nA, hP, nB, nC, ab, hQ, hR, nD, nE int32
	var nF, nG, hS, nH, nI, nJ, nK, nL, nM, nN, hT, hU, nO, nP, nQ, nR int32
	var nS, nT, nU, dN, nV, hV, nW, dO, hW, nX, dP, nY, nZ, n0, n1, cf int32
	var cg, ch, n2, n3, n4, aB, aU, aV, n5, n6, n7, q, B, g, J, n8 int32
	var dQ, n9, ci, hX, hY, oa, ob, oc, od, oe, of, og, oh, hZ, f, h0 int32
	var h1, oi, oj, aW, aX, cj, ok, j, ol, ac, om, dR, dS, h2, on, h3 int32
	var h4, h5, h6, h7, dT, dU, by, oo, r, op, oq, dV, ck, or, h8, dW int32
	var dX, aY, os, dY, h9, ot, ia, ou, ib, ic, dZ, id, d0, ie, ov, cl int32
	var ig, ih, bz, ii, d1, ow, d2, ij, ox, ik, il, d3, im, oy, in, ad int32
	var ae, af, bA, io, ip, iq, d4, cm, oz, K, oA, ir, is, d5, oB, it int32
	var d6, d7, bB, iu, oC, iv, d8, iw, cn, ix, iy, bC, iz, iA, iB, oD int32
	var iC, co, d9, cp, ag, aq, ar, as, iD, iE, iF, oE, iG, ea, eb, oF int32
	var oG, iH, bD, oH, ec, oI, oJ, oK, at, aZ, iI, ed, a0, cq, oL, L int32
	var u, iJ, oM, iK, oN, iL, iM, oO, iN, oP, iO, iP, oQ, iQ, oR, iR int32
	var iS, iT, oS, oT, ee, a1, oU, iU, iV, iW, oV, iX, cr, iY, ef, oW int32
	var iZ, eg, i0, oX, i1, eh, i2, oY, ei, i3, oZ, i4, i5, a2, o0, ej int32
	var o1, o2, o3, au, a3, ek, a4, cs, o4, N, v, i6, o5, i7, o6, i8 int32
	var i9, o7, ja, o8, jb, jc, o9, jd, pa, je, jf, jg, pb, pc, el, a5 int32
	var pd, jh, ji, jj, pe, jk, ct, jl, em, pf, jm, en, jn, pg, jo, eo int32
	var jp, ph, ep, jq, pi, jr, js, a6, pj, eq, pk, pl, pm, ah, aC, bE int32
	var jt, pn, po, O, pp, ju, er, jv, jw, pq, jx, bF, jy, es, pr, jz int32
	var ps, jA, pt, jB, pu, jC, et, eu, jD, jE, pv, jF, cu, a7, pw, px int32
	var py, jG, pz, ev, jH, pA, pB, pC, pD, pE, pF, ew, cv, cw, cx, cy int32
	var pG, pH, pI, jI, jJ, jK, jL, av, bG, bH, jM, jN, pJ, pK, pL, pM int32
	var x, pN, pO, jO, pP, jP, jQ, jR, ex, jS, bI, pQ, jT, pR, jU, pS int32
	var jV, pT, jW, ey, ez, jX, jY, pU, jZ, eA, j0, j1, eB, eC, pV, pW int32
	var pX, j2, pY, eD, j3, eE, pZ, p0, p1, j4, j5, eF, eG, eH, p2, p3 int32
	var p4, aw, a8, a9, eI, eJ, p5, j6, p6, p7, p8, p9, qa, qb, qc, qd int32
	var qe, qf, qg, j7, qh, j8, qi, qj, j9, qk, ql, qm, ax, ba, bb, ka int32
	var qn, qo, qp, kb, kc, qq, qr, ay, bc, bd, qs, qt, qu, kd, ke, qv int32
	var qw, be, bJ, bK, qx, kf, kg, qy, qz, qA, qB, kh, ai, qC, qD, k int32
	var l, qE, qF, eK, eL int32
	var qG, eM, qH, eN, qI, eO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kH, lH, mm, my, mT, m1, nJ, nL, oc, pw, pV, qb, qk, qq, qv, qC
	_ = qE
	eP = 0
	ki = m.G0
	c = ki - 304
	m.G0 = c
	if l5 != 0 {
		goto az
	}
aA:
	kj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if eQ < 0 {
		goto aB
	}
	s = eQ >> 5
aC:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(l1 == 2)|base.B2i32(3 < uint32(l1)) == 0 {
		goto aD
	}
	eR = -1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 55356824
	cz = base.B2i32(l1 == 4)
	eS = 2
	switch l1 - eS {
	case 0, 2:
		eT = cz
		goto T
	default:
		aF = cz | base.B2i32(l1 == eS)
		w = eP
		n = eR
		aG = 2147483647
		fj = cz
	}
aE:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cH
	fk = l4 & 2
	e = c + 96
	fl = c + 160
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	if fl == cH {
		goto aF
	}
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fl
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(kC)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 32
aG:
	switch l1 {
	case 0:
		dJ = 1
		goto x
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		dB = 6
		goto U
	case 4:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	case 7, 9, 11, 13, 15:
		goto aM
	case 8, 10, 12, 14, 16:
		goto aN
	case 17:
		goto aO
	case 18:
		goto aP
	case 19:
		goto aQ
	default:
		q = aF
		B = w
		g = n
	}
c:
	if d < g {
		goto aR
	}
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[51]))))
	hZ = 32
	f = c + hZ
	h0 = c + 240
	h1 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(h1)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	if h0 == h1 {
		goto aS
	}
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(oj)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hZ
aT:
	if base.B2i32(19 < uint32(l1))|base.B2i32(s <= g) != 0 {
		at = g
		aZ = aG
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aW)
	aX = c + 228
	cj = c + 28
	ok = m.G0
	j = ok - 32
	m.G0 = j
	if cj != 0 {
		goto aU
	}
aV:
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	om = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dR < 0 {
		goto aW
	}
	dS = dR >> 5
aX:
	if dS <= ac {
		goto aY
	}
	if uint32(dS) <= uint32(ac) {
		goto aZ
	}
	h2 = 1
	on = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dR&2 != 0 {
		goto a0
	}
	h3 = on
a1:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(h2)%32)+h3))))
	if h4&65503 == 90 {
		goto a2
	}
	switch h4 - 43 {
	case 0:
		h5 = h2
		goto V
	default:
	case 2:
		goto a3
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ac
	bD = aW
z:
	m.G0 = j + 32
	oH = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if oH != -1 {
		at = g
		aZ = aG
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if ec == s {
		goto W
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if oI != 0 {
		goto W
	}
	if ec <= g {
		at = g
		aZ = aG
		goto y
	}
	m.StepsLeft = b - 1
	Fn17177(m, f)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)+232))
	at = oK
	aZ = bD
y:
	iI = B | oh
	if iI&32|base.B2i32(s <= at) != 0 {
		au = at
		a3 = aZ
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ed)
	a0 = c + 228
	cq = c + 28
	oL = m.G0
	L = oL - 16
	m.G0 = L
	u = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ed
	if cq == ed {
		goto a4
	}
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(iM)
	m.StepsLeft = b - 1
	oO = Fn20497(m, l0, l2, u, L+12)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if iN <= iM {
		goto a5
	}
	oP = 1
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(oP)
	iO = oO
	iP = iN
a6:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = u + iP
	a2 = iO
m:
	m.G0 = L + 16
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if o0 != -1 {
		au = at
		a3 = aZ
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if ej == s {
		goto X
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if o1 != 0 {
		goto X
	}
	if ej <= at {
		au = at
		a3 = aZ
		goto A
	}
	m.StepsLeft = b - 1
	Fn17177(m, f)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	au = o3
	a3 = a2
A:
	if iI&64|base.B2i32(s <= au) != 0 {
		ah = au
		aC = a3
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ek)
	a4 = c + 228
	cs = c + 28
	o4 = m.G0
	N = o4 - 16
	m.G0 = N
	v = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ek
	if cs == ek {
		goto a7
	}
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(i9)
	m.StepsLeft = b - 1
	o7 = Fn20497(m, l0, l2, v, N+12)
	a = m.M
	b = m.StepsLeft
	ja = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ja <= i9 {
		goto a8
	}
	o8 = 1
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(o8)
	jb = o7
	jc = ja
a9:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = v + jc
	a6 = jb
n:
	m.G0 = N + 16
	pj = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if pj != -1 {
		ah = au
		aC = a3
		goto B
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if eq == s {
		goto Y
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if pk != 0 {
		goto Y
	}
	if eq <= au {
		ah = au
		aC = a3
		goto B
	}
	m.StepsLeft = b - 1
	Fn17177(m, f)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ah = pm
	aC = a6
B:
	bE = 0
	if l4&1 == bE {
		goto ba
	}
	if s <= ah {
		goto bb
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	pn = *(*int32)(unsafe.Add(a, uint32(jt)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+60))
	m.StepsLeft = b - 1
	O = m.T0[po].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, jt, l2, d, 118, c+224)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < ju {
		goto bc
	}
	er = -1
	if O == 0 {
		goto bd
	}
	jv = -1
	jw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jw == 0 {
		goto be
	}
	pq = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	jx = pq
bf:
	if jx <= 0 {
		cu = er
		a7 = jv
		goto Z
	}
	bF = 0
	jy = er
	es = jv
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	jz = Fn17344(m, pr, bF)
	a = m.M
	b = m.StepsLeft
	if jz == 0 {
		goto bh
	}
	ps = *(*int32)(unsafe.Add(a, uint32(jz)+68))
	jA = ps
bi:
	if es < jA+d {
		goto bj
	}
	et = jy
	eu = es
bk:
	jD = bF + 1
	jE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jE == 0 {
		goto bl
	}
	pv = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = pv
bm:
	if jD < jF {
		bF = jD
		jy = et
		es = eu
		goto bg
	}
	cu = et
	a7 = eu
Z:
	if a7 <= ah {
		ew = q
		goto aa
	}
	m.StepsLeft = b - 1
	pw = Fn20493(m, l0, O, cu, f)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	jG = Fn17344(m, py, cu)
	a = m.M
	b = m.StepsLeft
	if jG == 0 {
		goto bn
	}
	pz = *(*int32)(unsafe.Add(a, uint32(jG)))
	ev = pz
bo:
	if base.I32_popcnt(ev) != 1 {
		goto bp
	}
	jH = 2147483647
	switch base.I32_ctz(ev) - 1 {
	case 0, 3:
		cv = q
		cw = a7
		cx = 1
		cy = jH
		goto C
	case 1, 4:
		goto bq
	default:
	}
bp:
	cv = q
	cw = a7
	cx = 0
	cy = 2147483647
C:
	pG = *(*int32)(unsafe.Add(a, uint32(O)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	m.StepsLeft = b - 1
	m.T0[pH].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	jI = cv
	jJ = cw
	jK = cx
	jL = cy
br:
	if 0 < ju {
		ai = jI
		goto d
	}
	av = jJ
	bG = jK
	bH = jL
bs:
	if base.B2i32(fk == 0)|base.B2i32(l1 == 4)|base.B2i32(s <= av) != 0 {
		aw = av
		a8 = bG
		a9 = bH
		goto o
	}
	jM = c + 224
	m.StepsLeft = b - 1
	jN = Fn20494(m, l0, jM)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < pK {
		aw = av
		a8 = bG
		a9 = bH
		goto o
	}
	pL = *(*int32)(unsafe.Add(a, uint32(jN)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+60))
	m.StepsLeft = b - 1
	x = m.T0[pM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, jN, l2, d, 118, jM)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if pO <= 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	eE = 0
	if x == eE {
		ai = eE
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(x)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+4))
	m.StepsLeft = b - 1
	m.T0[p0].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	ai = eE
d:
	m.StepsLeft = b - 1
	qC = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	k = c
	l = ai
b:
	m.StepsLeft = b - 1
	qE = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	eK = k
	eL = l
ab:
	m.G0 = eK + 304
	m.StepsLeft = b
	return eL
az:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto aA
aB:
	s = kj
	goto aC
h:
	if A != 0 {
		goto bu
	}
bv:
	if aU == 0 {
		k = c
		l = aB
		goto b
	}
	q = aB
	B = w
	g = aV
	goto c
p:
	n2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+4))
	m.StepsLeft = b - 1
	m.T0[n3].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	aB = cf
	aU = cg
	aV = ch
	goto h
bw:
	if bw < 0 {
		goto bx
	}
	if l5 != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bv
	m.StepsLeft = b - 1
	nY = Fn20493(m, l0, aa, bw, e)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n0 = Fn20507(m, nY)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	cf = n0
	cg = 0
	ch = cb
	goto p
bA:
	q = aK
	B = w | 64
	g = n
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	np = m.G0
	aA = np - 144
	m.G0 = aA
	dL = c + 228
	cc = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	m.StepsLeft = b - 1
	Fn17177(m, e)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	nr = *(*int32)(unsafe.Add(a, uint32(hE)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+60))
	m.StepsLeft = b - 1
	I = m.T0[ns].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, hE, l2, cc, 64, aA+12)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if nu <= 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = cc
bD:
	if I != 0 {
		goto bE
	}
bF:
	m.G0 = aA + 144
	nR = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if nR != -1 {
		q = aF
		B = w
		g = n
		goto c
	}
	nS = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = nS
	m.StepsLeft = b - 1
	nT = Fn20507(m, e)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	k = c
	l = nT
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	m.StepsLeft = b - 1
	nj = Fn20496(m, l2, c+228, e)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if nl != -1 {
		q = aF
		B = w
		g = n
		goto c
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = nm
	m.StepsLeft = b - 1
	nn = Fn20507(m, nj)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	k = c
	l = nn
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	m.StepsLeft = b - 1
	nd = Fn20495(m, l2, c+228, e)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if nf != -1 {
		q = aF
		B = w
		g = n
		goto c
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ng
	m.StepsLeft = b - 1
	nh = Fn20507(m, nd)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	k = c
	l = nh
	goto b
x:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = hC
	mV = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if hC < mV {
		goto ac
	}
	hD = 57648556
	mW = *(*int32)(unsafe.Add(a, _consts[52]))
	if mW != 0 {
		goto D
	}
	mX = *(*int32)(unsafe.Add(a, _consts[52]))
	if mX != 0 {
		goto D
	}
	mY = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if mY == 0 {
		goto bG
	}
bH:
	m0 = *(*int32)(unsafe.Add(a, _consts[52]))
	if m0 != 0 {
		goto D
	}
	m1 = 57644176
	m2 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = hD
	*(*int32)(unsafe.Add(a, _consts[55])) = m2
	*(*int32)(unsafe.Add(a, _consts[52])) = hD
D:
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if m3 == 0 {
		goto bI
	}
bJ:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < m6 {
		goto ac
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	m.StepsLeft = b - 1
	dK = Fn20463(m, m7, l2, d, dJ, e, c+240, c+224)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if m9 <= 0 {
		goto bK
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	k = c
	l = 0
	goto b
aI:
	dJ = 5
	goto x
aH:
	dJ = 3
	goto x
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	mr = *(*int32)(unsafe.Add(a, uint32(b5)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+60))
	m.StepsLeft = b - 1
	A = m.T0[ms].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b5, l2, d, dB, c+224)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < mu {
		goto bL
	}
	if A == 0 {
		dH = b5
		Z = n
		goto E
	}
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hk == 0 {
		goto bM
	}
	mv = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = mv
bN:
	if hl <= 0 {
		dH = b5
		Z = n
		goto E
	}
	b6 = 0
	hm = -1
	br = n
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	hn = Fn17344(m, mw, b6)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		goto bP
	}
	mx = *(*int32)(unsafe.Add(a, uint32(hn)+68))
	ho = mx
bQ:
	bs = ho + d
	my = base.B2i32(br < bs)
	if br < bs {
		goto bR
	}
	dC = br
bS:
	if br < bs {
		goto bT
	}
	bt = hm
bU:
	dD = b6 + 1
	hp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hp == 0 {
		goto bV
	}
	mz = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	hq = mz
bW:
	if dD < hq {
		b6 = dD
		hm = bt
		br = dC
		goto bO
	}
	if bt < 0 {
		dH = dD
		Z = dC
		goto E
	}
	if l5 != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bs
	m.StepsLeft = b - 1
	mD = Fn20493(m, l0, A, bt, e)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mF = Fn20507(m, mD)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	mH = *(*int32)(unsafe.Add(a, uint32(A)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	k = c
	l = mF
	goto b
aJ:
	dB = 48
	goto U
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aR)
	aS = c + 228
	bX = c + 28
	lM = m.G0
	i = lM - 32
	m.G0 = i
	if bX != 0 {
		goto bZ
	}
b0:
	U = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	df = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if df < 0 {
		goto b1
	}
	dg = df >> 5
b2:
	if dg <= U {
		goto b3
	}
	if uint32(dg) <= uint32(U) {
		goto b4
	}
	gC = 1
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if df&2 != 0 {
		goto b5
	}
	gD = lP
b6:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(gC)%32)+gD))))
	if gE&65503 == 90 {
		goto b7
	}
	switch gE - 43 {
	case 0:
		gF = gC
		goto ad
	default:
	case 2:
		goto b8
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = U
	az = aR
F:
	m.G0 = i + 32
	mf = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if mf != -1 {
		q = az
		B = w
		g = n
		goto c
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if mg == 0 {
		q = az
		B = w
		g = n
		goto c
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = mh
	if az == 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	mp = Fn20310(m, az)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	k = c
	l = mp
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	aP = c + 228
	bf = 0
	lg = m.G0
	h = lg - 32
	m.G0 = h
	P = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cT = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if cT < 0 {
		goto ca
	}
	cU = cT >> 5
cb:
	if cU <= P {
		goto cc
	}
	if uint32(cU) <= uint32(P) {
		goto cd
	}
	fU = 1
	li = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cT&2 != 0 {
		goto ce
	}
	fV = li
cf:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(fU)%32)+fV))))
	if fW&65503 == 90 {
		goto cg
	}
	switch fW - 43 {
	case 0:
		fX = fU
		goto ae
	default:
	case 2:
		goto ch
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = P
	bl = bf
G:
	m.G0 = h + 32
	lB = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if lB != -1 {
		q = aF
		B = w
		g = n
		goto c
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = lC
	if bl == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	lK = Fn20310(m, bl)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	k = c
	l = lK
	goto b
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	aL = c + 228
	k1 = m.G0
	aM = k1 - 16
	m.G0 = aM
	z = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 0
	fE = aM + 12
	m.StepsLeft = b - 1
	k2 = Fn20497(m, l0, l2, z, fE)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if 0 < fF {
		goto cj
	}
	m.StepsLeft = b - 1
	k3 = Fn20498(m, l0, l2, z, fE)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if 0 < fG {
		goto ck
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1028)))
	if fH&1 != 0 {
		goto cl
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	cO = base.I32_extend16_s(fH)
	if cO < 0 {
		goto cm
	}
	aN = cO >> 5
cn:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if cO&2 != 0 {
		goto co
	}
	fI = k6
cp:
	fJ = 0
	if fJ < aN {
		goto cq
	}
	fK = fJ
cr:
	m.StepsLeft = b - 1
	k7 = Fn18323(m, l2, z, aN, fI, aN&(aN>>31), fK)
	a = m.M
	b = m.StepsLeft
	fL = k7
cs:
	if fL != 0 {
		goto ct
	}
	fR = 0
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	fS = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1028)))
	if fS < fR {
		goto cu
	}
	fT = fS >> 5
cv:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = fT + z
	aO = fR
q:
	m.G0 = aM + 16
	lc = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if lc == -1 {
		goto cw
	}
	q = aO
	B = w | 32
	g = n
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	aH = c + 228
	kM = m.G0
	aI = kM - 16
	m.G0 = aI
	y = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 0
	fo = aI + 12
	m.StepsLeft = b - 1
	kN = Fn20497(m, l0, l2, y, fo)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if 0 < fp {
		goto cx
	}
	m.StepsLeft = b - 1
	kO = Fn20498(m, l0, l2, y, fo)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if 0 < fq {
		goto cy
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1028)))
	if fr&1 != 0 {
		goto cz
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	cJ = base.I32_extend16_s(fr)
	if cJ < 0 {
		goto cA
	}
	aJ = cJ >> 5
cB:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if cJ&2 != 0 {
		goto cC
	}
	fs = kR
cD:
	ft = 0
	if ft < aJ {
		goto cE
	}
	fu = ft
cF:
	m.StepsLeft = b - 1
	kS = Fn18323(m, l2, y, aJ, fs, aJ&(aJ>>31), fu)
	a = m.M
	b = m.StepsLeft
	fv = kS
cG:
	if fv != 0 {
		goto cH
	}
	fB = 0
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	fC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1028)))
	if fC < fB {
		goto cI
	}
	fD = fC >> 5
cJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fD + y
	aK = fB
r:
	m.G0 = aI + 16
	kX = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if kX != -1 {
		goto bA
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = kY
	m.StepsLeft = b - 1
	kZ = Fn20491(m, aK)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k = c
	l = kZ
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cG
	if aj == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	kK = Fn20310(m, aj)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	eK = c
	eL = kK
	goto ab
T:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(cA)
	aD = c + 228
	bL = c + 96
	kk = m.G0
	C = kk - 16
	m.G0 = C
	t = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cA
	if bL == cA {
		goto cL
	}
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(eX)
	m.StepsLeft = b - 1
	kn = Fn20497(m, l0, l2, t, C+12)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if eY <= eX {
		goto cM
	}
	ko = 1
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(ko)
	eZ = kn
	e0 = eY
cN:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = t + e0
	aj = eZ
s:
	m.G0 = C + 16
	kz = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if kz == -1 {
		goto cO
	}
	fh = -1
	fi = 2147483647
cP:
	aF = aj
	w = 96
	n = fh
	aG = fi
	fj = eT
	goto aE
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 55356824
	eT = eP
	goto T
ag:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1028)))
	if e4&1 != 0 {
		goto cQ
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	cB = base.I32_extend16_s(e4)
	if cB < 0 {
		goto cR
	}
	aE = cB >> 5
cS:
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if cB&2 != 0 {
		goto cT
	}
	e5 = kt
cU:
	e6 = 0
	if e6 < aE {
		goto cV
	}
	e7 = e6
cW:
	m.StepsLeft = b - 1
	ku = Fn18323(m, l2, t, aE, e5, aE&(aE>>31), e7)
	a = m.M
	b = m.StepsLeft
	e8 = ku
cX:
	if e8 != 0 {
		goto cY
	}
	fe = 0
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	ff = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1028)))
	if ff < fe {
		goto cZ
	}
	fg = ff >> 5
c0:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = fg + t
	aj = fe
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = t + e3
	aj = e2
	goto s
cM:
	m.StepsLeft = b - 1
	kp = Fn20498(m, l0, l2, t, C+12)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if e1 <= 0 {
		goto ag
	}
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(kq)
	e2 = kp
	e3 = e1
	goto ah
cL:
	eU = C + 12
	m.StepsLeft = b - 1
	kl = Fn20497(m, l0, l2, t, eU)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 < eV {
		eZ = kl
		e0 = eV
		goto cN
	}
	m.StepsLeft = b - 1
	km = Fn20498(m, l0, l2, t, eU)
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 < eW {
		e2 = km
		e3 = eW
		goto ah
	}
	goto ag
cQ:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	e8 = (kr ^ -1) & 1
	goto cX
cR:
	aE = ks
	goto cS
cT:
	e5 = l0 + 1030
	goto cU
cV:
	e7 = aE
	goto cW
cY:
	bM = 0
	e9 = 55445328
	m.StepsLeft = b - 1
	cC = Fn17121(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kv = Fn18323(m, l2, t, cC, e9, bM, cC)
	a = m.M
	b = m.StepsLeft
	if kv == bM {
		cF = cC
		goto H
	}
	fa = 55445336
	m.StepsLeft = b - 1
	cD = Fn17121(m, fa)
	a = m.M
	b = m.StepsLeft
	fb = 0
	m.StepsLeft = b - 1
	kw = Fn18323(m, l2, t, cD, fa, fb, cD)
	a = m.M
	b = m.StepsLeft
	if kw == fb {
		cF = cD
		goto H
	}
	fc = 55445344
	m.StepsLeft = b - 1
	cE = Fn17121(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = 0
	m.StepsLeft = b - 1
	kx = Fn18323(m, l2, t, cE, fc, fd, cE)
	a = m.M
	b = m.StepsLeft
	if kx == fd {
		cF = cE
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = t
	aj = bM
	goto s
H:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cF + t
	aj = bM
	goto s
cZ:
	fg = ky
	goto c0
cO:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if cG == s {
		goto af
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if kA != 0 {
		goto af
	}
	fh = cG
	fi = aj
	goto cP
aF:
	kB = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(kB)
	goto aG
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 55445392
	D = c + 240
	kD = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kD)
	*(*int32)(unsafe.Add(a, uint32(D))) = 23198628
	cI = *(*int32)(unsafe.Add(a, uint32(c+160)))
	if cI == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	bN = Fn17121(m, cI)
	a = m.M
	b = m.StepsLeft
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if bN <= 1023 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bN
	fn = fm | -32
c3:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cI
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bN + 1
c4:
	m.StepsLeft = b - 1
	kF = Fn20507(m, D)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kH = Fn17194(m, D)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kJ
	eK = c
	eL = kF
	goto ab
c1:
	kE = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kE)
	goto c4
c2:
	fn = fm&31 | bN<<5
	goto c3
a:
	m.StepsLeft = b
	return 0
cy:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = y + fq
	aK = kO
	goto r
cx:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = y + fp
	aK = kN
	goto r
cz:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	fv = (kP ^ -1) & 1
	goto cG
cA:
	aJ = kQ
	goto cB
cC:
	fs = l0 + 1030
	goto cD
cE:
	fu = aJ
	goto cF
cH:
	bO = 0
	fw = 55445328
	m.StepsLeft = b - 1
	cK = Fn17121(m, fw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kT = Fn18323(m, l2, y, cK, fw, bO, cK)
	a = m.M
	b = m.StepsLeft
	if kT == bO {
		cN = cK
		goto I
	}
	fx = 55445336
	m.StepsLeft = b - 1
	cL = Fn17121(m, fx)
	a = m.M
	b = m.StepsLeft
	fy = 0
	m.StepsLeft = b - 1
	kU = Fn18323(m, l2, y, cL, fx, fy, cL)
	a = m.M
	b = m.StepsLeft
	if kU == fy {
		cN = cL
		goto I
	}
	fz = 55445344
	m.StepsLeft = b - 1
	cM = Fn17121(m, fz)
	a = m.M
	b = m.StepsLeft
	fA = 0
	m.StepsLeft = b - 1
	kV = Fn18323(m, l2, y, cM, fz, fA, cM)
	a = m.M
	b = m.StepsLeft
	if kV == fA {
		cN = cM
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = y
	aK = bO
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cN + y
	aK = bO
	goto r
cI:
	fD = kW
	goto cJ
ck:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = z + fG
	aO = k3
	goto q
cj:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = z + fF
	aO = k2
	goto q
cl:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	fL = (k4 ^ -1) & 1
	goto cs
cm:
	aN = k5
	goto cn
co:
	fI = l0 + 1030
	goto cp
cq:
	fK = aN
	goto cr
ct:
	bP = 0
	fM = 55445328
	m.StepsLeft = b - 1
	cP = Fn17121(m, fM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k8 = Fn18323(m, l2, z, cP, fM, bP, cP)
	a = m.M
	b = m.StepsLeft
	if k8 == bP {
		cS = cP
		goto J
	}
	fN = 55445336
	m.StepsLeft = b - 1
	cQ = Fn17121(m, fN)
	a = m.M
	b = m.StepsLeft
	fO = 0
	m.StepsLeft = b - 1
	k9 = Fn18323(m, l2, z, cQ, fN, fO, cQ)
	a = m.M
	b = m.StepsLeft
	if k9 == fO {
		cS = cQ
		goto J
	}
	fP = 55445344
	m.StepsLeft = b - 1
	cR = Fn17121(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = 0
	m.StepsLeft = b - 1
	la = Fn18323(m, l2, z, cR, fP, fQ, cR)
	a = m.M
	b = m.StepsLeft
	if la == fQ {
		cS = cR
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = z
	aO = bP
	goto q
J:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cS + z
	aO = bP
	goto q
cu:
	fT = lb
	goto cv
cw:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ld
	m.StepsLeft = b - 1
	le = Fn20491(m, aO)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	k = c
	l = le
	goto b
ca:
	cU = lh
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = P
	bl = bf
	goto G
ae:
	fY = -1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = fY
	fZ = P + 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = fZ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 55356824
	cV = 0
	cW = h + 20
	bg = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	lj = m.G0
	o = lj - 32
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	lk = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = lk
	qG = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(o))) = qG
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if cX < cV {
		goto c5
	}
	bQ = cX >> 5
c6:
	if bQ <= bg {
		Q = cV
		R = fY
		S = bf
		goto e
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cX&2 != 0 {
		goto c7
	}
	f0 = lm
c8:
	cY = bg<<1 + f0
	cZ = bg
	aQ = bf
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cZ) < uint32(bQ) {
		goto da
	}
	c0 = 65535
db:
	if c0 == 58 {
		goto dc
	}
	f3 = aQ << 2
	f4 = o + f3
	c1 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if c1 == -1 {
		goto t
	}
	f5 = c0 - 48
	if 10 <= uint32(f5&65535) {
		goto dd
	}
	c2 = f5
de:
	if c2 < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = c1 + 1
	f6 = o + 16 + f3
	lq = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = lq*10 + c2
	bR = aQ + base.B2i32(0 < c1)
ai:
	f7 = cZ + 1
	if bQ <= f7 {
		goto t
	}
	f8 = 2
	if bR <= f8 {
		cY = cY + f8
		cZ = f7
		aQ = bR
		goto c9
	}
t:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if bh == 0 {
		goto df
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if 24 <= c3 {
		goto dg
	}
	c4 = c3 * 3600000
	ga = 0
	ls = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ls != 2 {
		Q = bh
		R = ga
		S = c4
		goto e
	}
	gb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 59 < gb {
		Q = bh
		R = ga
		S = c4
		goto e
	}
	gc = bh + 3
	c5 = gb*60000 + c4
	gd = 1
	lt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lt != 2 {
		goto dh
	}
	ge = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if 59 < ge {
		goto di
	}
	Q = bh + 6
	R = 2
	S = ge*1000 + c5
e:
	if R < 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = Q + bg
	bi = S
dk:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if gf == -1 {
		goto dl
	}
	if gf == -1 {
		dd = bi
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = P
	gz = 0
dm:
	bl = gz
	goto G
ch:
	fX = -1
	goto ae
ce:
	fV = l2 + 6
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = P + 1
	bl = bf
	goto G
c5:
	bQ = ll
	goto c6
c7:
	f0 = l2 + 6
	goto c8
da:
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	c0 = ln
	goto db
dc:
	if aQ == 0 {
		goto dn
	}
	f2 = o + aQ<<2
	lp = *(*int32)(unsafe.Add(a, uint32(f2)))
	if lp != -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	bR = aQ
	goto ai
dn:
	f1 = 0
	lo = *(*int32)(unsafe.Add(a, uint32(o)))
	if lo != 0 {
		bR = f1
		goto ai
	}
	Q = 0
	R = -1
	S = f1
	goto e
dd:
	c2 = -1
	goto de
df:
	f9 = 0
	Q = f9
	R = -1
	S = f9
	goto e
dg:
	lr = base.I32_div_u_s(c3, int32(10))
	Q = 1
	R = 0
	S = lr * 3600000
	goto e
dh:
	Q = gc
	R = gd
	S = c5
	goto e
di:
	Q = gc
	R = gd
	S = c5
	goto e
dj:
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = bg
	bi = 0
	goto dk
K:
	lA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = lA
	gz = dd * fX
	goto dm
dl:
	gg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if 3 < gg-P {
		dd = bi
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fZ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55356824
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	gh = 0
	c6 = h + 8
	bS = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	lu = m.G0
	E = lu - 32
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = eM
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eM
	*(*int64)(unsafe.Add(a, uint32(E))) = eM
	lv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	gj = base.I32_extend16_s(gi)
	if gj < gh {
		goto do
	}
	c7 = gj >> 5
dp:
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if gi&2 != 0 {
		goto dq
	}
	gk = lw
dr:
	c8 = bS<<1 + gk
	c9 = E
	bj = gh
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = bj + bS
	if base.B2i32(c7 <= gl)|base.B2i32(uint32(c7) <= uint32(gl)) != 0 {
		bT = bj
		goto aj
	}
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	gm = lx - 48
	if 10 <= uint32(gm&65535) {
		goto dt
	}
	da = gm
du:
	if da < 0 {
		bT = bj
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	gn = bj + 1
	if gn != 6 {
		c8 = c8 + 2
		c9 = c9 + 4
		bj = gn
		goto ds
	}
	bT = 6
aj:
	if 0 < bT {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = bS
	gx = 0
dx:
	lz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if lz != -1 {
		dc = bi
		goto ak
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gy <= gg {
		dc = bi
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gy
	dc = gx
ak:
	dd = dc
	goto K
do:
	c7 = lv
	goto dp
dq:
	gk = l2 + 6
	goto dr
dt:
	da = -1
	goto du
dy:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bV + bS
	gw = 60
	gx = ((ak*gw+al)*gw + am) * 1000
	goto dx
dv:
	gp = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bk = 10
	gr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gt = gr + gs*bk
	ly = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gu = gr*bk + gq
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	db = bU*bk + gs
	bV = bT
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 0
	switch bV - 1 {
	case 0:
		goto dA
	case 1:
		goto dB
	case 2:
		goto dC
	case 3:
		goto dD
	case 4:
		goto dE
	case 5:
		goto dF
	default:
		ak = T
		al = T
		am = T
	}
i:
	if base.B2i32(base.B2i32(23 < ak)|base.B2i32(59 < al) == 0)&base.B2i32(am < 60) != 0 {
		goto dy
	}
	gv = bV - 1
	if 0 < gv {
		bV = gv
		goto dz
	}
	goto dw
dF:
	ak = db
	al = gu
	am = ly + gp*bk
	goto i
dE:
	ak = bU
	al = gt
	am = gp + gq*bk
	goto i
dD:
	ak = db
	al = gu
	am = T
	goto i
dC:
	ak = bU
	al = gt
	am = T
	goto i
dB:
	ak = db
	al = T
	am = T
	goto i
dA:
	ak = bU
	al = T
	am = T
	goto i
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 55445392
	F = c + 240
	lD = 8
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(lD)
	*(*int32)(unsafe.Add(a, uint32(F))) = 23198628
	de = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if de == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	bW = Fn17121(m, de)
	a = m.M
	b = m.StepsLeft
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if bW <= 1023 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bW
	gB = gA | -32
dI:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = de
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(gB)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bW + 1
dJ:
	m.StepsLeft = b - 1
	lF = Fn20507(m, F)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lH = Fn17194(m, F)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lJ
	k = c
	l = lF
	goto b
dG:
	lE = 2
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(lE)
	goto dJ
dH:
	gB = gA&31 | bW<<5
	goto dI
bZ:
	lN = 0
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(lN)
	goto b0
b1:
	dg = lO
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = U
	az = aR
	goto F
ad:
	gG = -1
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gG
	gH = U + 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = gH
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 55356824
	dh = 0
	di = i + 20
	bm = *(*int32)(unsafe.Add(a, uint32(di)+4))
	lQ = m.G0
	p = lQ - 32
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	lR = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = lR
	qH = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(p))) = qH
	lS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dj < dh {
		goto dK
	}
	bY = dj >> 5
dL:
	if bY <= bm {
		V = dh
		W = gG
		X = aR
		goto f
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dj&2 != 0 {
		goto dM
	}
	gI = lT
dN:
	dk = bm<<1 + gI
	dl = bm
	aT = aR
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dl) < uint32(bY) {
		goto dP
	}
	dm = 65535
dQ:
	if dm == 58 {
		goto dR
	}
	gL = aT << 2
	gM = p + gL
	dn = *(*int32)(unsafe.Add(a, uint32(gM)))
	if dn == -1 {
		goto u
	}
	gN = dm - 48
	if 10 <= uint32(gN&65535) {
		goto dS
	}
	do = gN
dT:
	if do < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = dn + 1
	gO = p + 16 + gL
	lX = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = lX*10 + do
	bZ = aT + base.B2i32(0 < dn)
al:
	gP = dl + 1
	if bY <= gP {
		goto u
	}
	gQ = 2
	if bZ <= gQ {
		dk = dk + gQ
		dl = gP
		aT = bZ
		goto dO
	}
u:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == 0 {
		goto dU
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if 24 <= dp {
		goto dV
	}
	dq = dp * 3600000
	gS = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if lZ != 2 {
		V = bn
		W = gS
		X = dq
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if 59 < gT {
		V = bn
		W = gS
		X = dq
		goto f
	}
	gU = bn + 3
	dr = gT*60000 + dq
	gV = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if l6 != 2 {
		goto dW
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if 59 < gW {
		goto dX
	}
	V = bn + 6
	W = 2
	X = gW*1000 + dr
f:
	if W < 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = V + bm
	bo = X
dZ:
	gX = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if gX == -1 {
		goto d0
	}
	if gX == -1 {
		dz = bo
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = U
	hg = 0
d1:
	az = hg
	goto F
b8:
	gF = -1
	goto ad
b5:
	gD = l2 + 6
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = U + 1
	az = aR
	goto F
dK:
	bY = lS
	goto dL
dM:
	gI = l2 + 6
	goto dN
dP:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	dm = lU
	goto dQ
dR:
	if aT == 0 {
		goto d2
	}
	gK = p + aT<<2
	lW = *(*int32)(unsafe.Add(a, uint32(gK)))
	if lW != -1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	bZ = aT
	goto al
d2:
	gJ = 0
	lV = *(*int32)(unsafe.Add(a, uint32(p)))
	if lV != 0 {
		bZ = gJ
		goto al
	}
	V = 0
	W = -1
	X = gJ
	goto f
dS:
	do = -1
	goto dT
dU:
	gR = 0
	V = gR
	W = -1
	X = gR
	goto f
dV:
	lY = base.I32_div_u_s(dp, int32(10))
	V = 1
	W = 0
	X = lY * 3600000
	goto f
dW:
	V = gU
	W = gV
	X = dr
	goto f
dX:
	V = gU
	W = gV
	X = dr
	goto f
dY:
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bm
	bo = 0
	goto dZ
L:
	md = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = md
	if bX != 0 {
		goto d3
	}
d4:
	hg = dz * gF
	goto d1
d0:
	gY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if 3 < gY-U {
		dz = bo
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gH
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 55356824
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	gZ = 0
	ds = i + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	l7 = m.G0
	G = l7 - 32
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = eN
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(G))) = eN
	l8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	g1 = base.I32_extend16_s(g0)
	if g1 < gZ {
		goto d5
	}
	dt = g1 >> 5
d6:
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g0&2 != 0 {
		goto d7
	}
	g2 = l9
d8:
	du = b0<<1 + g2
	dv = G
	bp = gZ
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = bp + b0
	if base.B2i32(dt <= g3)|base.B2i32(uint32(dt) <= uint32(g3)) != 0 {
		b1 = bp
		goto am
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	g4 = ma - 48
	if 10 <= uint32(g4&65535) {
		goto ea
	}
	dw = g4
eb:
	if dw < 0 {
		b1 = bp
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	g5 = bp + 1
	if g5 != 6 {
		du = du + 2
		dv = dv + 4
		bp = g5
		goto d9
	}
	b1 = 6
am:
	if 0 < b1 {
		goto ec
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = b0
	he = 0
ee:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if mc != -1 {
		dy = bo
		goto an
	}
	hf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if hf <= gY {
		dy = bo
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = hf
	dy = he
an:
	dz = dy
	goto L
d5:
	dt = l8
	goto d6
d7:
	g2 = l2 + 6
	goto d8
ea:
	dw = -1
	goto eb
ef:
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = b3 + b0
	hd = 60
	he = ((an*hd+ao)*hd + ap) * 1000
	goto ee
ec:
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bq = 10
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ha = g8 + g9*bq
	mb = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hb = g8*bq + g7
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	dx = b2*bq + g9
	b3 = b1
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 0
	switch b3 - 1 {
	case 0:
		goto eh
	case 1:
		goto ei
	case 2:
		goto ej
	case 3:
		goto ek
	case 4:
		goto el
	case 5:
		goto em
	default:
		an = Y
		ao = Y
		ap = Y
	}
j:
	if base.B2i32(base.B2i32(23 < an)|base.B2i32(59 < ao) == 0)&base.B2i32(ap < 60) != 0 {
		goto ef
	}
	hc = b3 - 1
	if 0 < hc {
		b3 = hc
		goto eg
	}
	goto ed
em:
	an = dx
	ao = hb
	ap = mb + g6*bq
	goto j
el:
	an = b2
	ao = ha
	ap = g6 + g7*bq
	goto j
ek:
	an = dx
	ao = hb
	ap = Y
	goto j
ej:
	an = b2
	ao = ha
	ap = Y
	goto j
ei:
	an = dx
	ao = Y
	ap = Y
	goto j
eh:
	an = b2
	ao = Y
	ap = Y
	goto j
d3:
	me = 1
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(me)
	goto d4
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 55445392
	H = c + 240
	mi = 8
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(mi)
	*(*int32)(unsafe.Add(a, uint32(H))) = 23198628
	dA = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if dA == 0 {
		goto en
	}
	m.StepsLeft = b - 1
	b4 = Fn17121(m, dA)
	a = m.M
	b = m.StepsLeft
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if b4 <= 1023 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b4
	hi = hh | -32
ep:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dA
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(hi)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b4 + 1
eq:
	m.StepsLeft = b - 1
	mk = Fn20507(m, H)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mm = Fn17194(m, H)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mo
	k = c
	l = mk
	goto b
en:
	mj = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(mj)
	goto eq
eo:
	hi = hh&31 | b4<<5
	goto ep
bL:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	hj = 0
	aB = hj
	aU = hj
	aV = n
	goto h
E:
	b7 = 1
	ht = 0
	if base.B2i32(fk == ht)|base.B2i32(fj == ht) != 0 {
		aB = dH
		aU = b7
		aV = Z
		goto h
	}
	hu = c + 224
	m.StepsLeft = b - 1
	b8 = Fn20494(m, l0, hu)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < mL {
		aB = b8
		aU = b7
		aV = Z
		goto h
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b8)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+60))
	m.StepsLeft = b - 1
	aa = m.T0[mN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b8, l2, d, dB, hu)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < mP {
		goto er
	}
	if aa == 0 {
		goto es
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if hv == 0 {
		goto et
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	hw = mQ
eu:
	if hw <= 0 {
		cf = b8
		cg = b7
		ch = Z
		goto p
	}
	ca = 0
	bu = Z
	hx = -1
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	hy = Fn17344(m, mR, ca)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto ew
	}
	mS = *(*int32)(unsafe.Add(a, uint32(hy)+68))
	hz = mS
ex:
	bv = hz + d
	mT = base.B2i32(bu < bv)
	if bu < bv {
		goto ey
	}
	cb = bu
ez:
	if bu < bv {
		goto eA
	}
	bw = hx
eB:
	dI = ca + 1
	hA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if hA == 0 {
		goto eC
	}
	mU = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = mU
eD:
	if dI < hB {
		ca = dI
		bu = cb
		hx = bw
		goto ev
	}
	goto bw
bM:
	hl = 0
	goto bN
bP:
	ho = 0
	goto bQ
bR:
	dC = bs
	goto bS
bT:
	bt = b6
	goto bU
bV:
	hq = 0
	goto bW
bX:
	dE = 0
	mA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	hr = Fn17344(m, mA, bt)
	a = m.M
	b = m.StepsLeft
	if hr == dE {
		goto eE
	}
	mB = *(*int32)(unsafe.Add(a, uint32(hr)))
	dF = mB
eF:
	if base.I32_popcnt(dF) != 1 {
		dG = dE
		goto ao
	}
	hs = base.I32_ctz(dF) - 1
	if 4 < uint32(hs) {
		dG = dE
		goto ao
	}
	mC = *(*int32)(unsafe.Add(a, uint32(hs<<2)+uint32(_consts[58])))
	dG = mC
ao:
	*(*int32)(unsafe.Add(a, uint32(l5))) = dG
	goto bY
eE:
	dF = 0
	goto eF
er:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	b9 = 0
	if aa != 0 {
		cf = b9
		cg = b9
		ch = Z
		goto p
	}
	aB = b9
	aU = b9
	aV = Z
	goto h
es:
	aB = 0
	aU = b7
	aV = Z
	goto h
et:
	hw = 0
	goto eu
ew:
	hz = 0
	goto ex
ey:
	cb = bv
	goto ez
eA:
	bw = ca
	goto eB
eC:
	hB = 0
	goto eD
bK:
	if dK <= 0 {
		q = dK
		B = w
		g = n
		goto c
	}
	if l5 != 0 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dK + d
	m.StepsLeft = b - 1
	nb = Fn20507(m, e)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	k = c
	l = nb
	goto b
bG:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	mZ = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(mZ)
	goto bH
bI:
	m.StepsLeft = b - 1
	m4 = Fn20458(m, l0+320, c+224)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = m4
	goto bJ
eG:
	na = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(l5))) = na
	goto eH
bB:
	if I == 0 {
		goto v
	}
	hF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hF == 0 {
		goto eI
	}
	nv = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = nv
eJ:
	if hG <= 0 {
		goto v
	}
	hH = -1
	bx = 0
	hI = hH
	dM = hH
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	hJ = Fn17344(m, nw, bx)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		goto eL
	}
	nx = *(*int32)(unsafe.Add(a, uint32(hJ)+68))
	hK = nx
eM:
	if dM < hK+cc {
		goto eN
	}
	cd = hI
	ce = dM
eO:
	hN = bx + 1
	hO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hO == 0 {
		goto eP
	}
	nA = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	hP = nA
eQ:
	if hN < hP {
		bx = hN
		hI = cd
		dM = ce
		goto eK
	}
	if ce <= 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = ce
	m.StepsLeft = b - 1
	nB = Fn20397(m, I, cd, e)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB != 0 {
		goto v
	}
	ab = aA + 16
	hQ = aA + 80
	hR = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(hR)
	*(*int32)(unsafe.Add(a, uint32(ab))) = 23198628
	if hQ == hR {
		goto eR
	}
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = hQ
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(nE)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 32
eS:
	m.StepsLeft = b - 1
	nF = Fn20398(m, I, cd, ab)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if nF != 0 {
		goto eT
	}
eU:
	m.StepsLeft = b - 1
	nL = Fn17194(m, ab)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
v:
	nN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hT = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if hT < 0 {
		goto eV
	}
	hU = hT >> 5
eW:
	if hU != 0 {
		goto bD
	}
	goto bC
eI:
	hG = 0
	goto eJ
eL:
	hK = 0
	goto eM
eN:
	ny = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	hL = Fn17344(m, ny, bx)
	a = m.M
	b = m.StepsLeft
	if hL == 0 {
		goto eX
	}
	nz = *(*int32)(unsafe.Add(a, uint32(hL)+68))
	hM = nz
eY:
	cd = bx
	ce = hM + cc
	goto eO
eX:
	hM = 0
	goto eY
eP:
	hP = 0
	goto eQ
eR:
	nD = 2
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(nD)
	goto eS
eT:
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	nH = *(*int32)(unsafe.Add(a, uint32(hS)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+32))
	m.StepsLeft = b - 1
	nJ = m.T0[nI].(func(*base.Module, int32, int32, int32, int32) int32)(m, hS, ab, l0+524, e)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto eU
eV:
	hU = nN
	goto eW
bE:
	nO = *(*int32)(unsafe.Add(a, uint32(I)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	m.StepsLeft = b - 1
	m.T0[nP].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto bF
bx:
	cf = dI
	cg = 1
	ch = cb
	goto p
by:
	dN = 0
	nV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	hV = Fn17344(m, nV, bw)
	a = m.M
	b = m.StepsLeft
	if hV == dN {
		goto eZ
	}
	nW = *(*int32)(unsafe.Add(a, uint32(hV)))
	dO = nW
e0:
	if base.I32_popcnt(dO) != 1 {
		dP = dN
		goto ap
	}
	hW = base.I32_ctz(dO) - 1
	if 4 < uint32(hW) {
		dP = dN
		goto ap
	}
	nX = *(*int32)(unsafe.Add(a, uint32(hW<<2)+uint32(_consts[58])))
	dP = nX
ap:
	*(*int32)(unsafe.Add(a, uint32(l5))) = dP
	goto bz
eZ:
	dO = 0
	goto e0
bu:
	n5 = *(*int32)(unsafe.Add(a, uint32(A)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+4))
	m.StepsLeft = b - 1
	m.T0[n6].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	goto bv
aR:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g
	if aG == 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	of = Fn20310(m, aG)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	k = c
	l = of
	goto b
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 55445392
	J = c + 240
	n8 = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(n8)
	*(*int32)(unsafe.Add(a, uint32(J))) = 23198628
	dQ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if dQ == 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	ci = Fn17121(m, dQ)
	a = m.M
	b = m.StepsLeft
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if ci <= 1023 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ci
	hY = hX | -32
e4:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dQ
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(hY)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ci + 1
e5:
	m.StepsLeft = b - 1
	oa = Fn20507(m, J)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn17194(m, J)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = oe
	k = c
	l = oa
	goto b
e2:
	n9 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(n9)
	goto e5
e3:
	hY = hX&31 | ci<<5
	goto e4
aS:
	oi = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(oi)
	goto aT
aq:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	ai = eI
	goto d
l:
	if d < be {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	ai = 0
	goto d
aa:
	if O == 0 {
		jI = ew
		jJ = ah
		jK = bE
		jL = aC
		goto br
	}
	cv = ew
	cw = ah
	cx = bE
	cy = aC
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eq
	m.StepsLeft = b - 1
	pE = Fn20491(m, a6)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	ai = pE
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ej
	m.StepsLeft = b - 1
	pC = Fn20491(m, a2)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	ai = pC
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ec
	m.StepsLeft = b - 1
	pA = Fn20491(m, bD)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	ai = pA
	goto d
aU:
	ol = 0
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(ol)
	goto aV
aW:
	dS = om
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ac
	bD = aW
	goto z
V:
	h6 = -1
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = h6
	h7 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h7
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 55356824
	dT = 0
	dU = j + 20
	by = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	oo = m.G0
	r = oo - 32
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = dT
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	op = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = op
	qI = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(r))) = qI
	oq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dV < dT {
		goto e7
	}
	ck = dV >> 5
e8:
	if ck <= by {
		ad = dT
		ae = h6
		af = aW
		goto g
	}
	or = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dV&2 != 0 {
		goto e9
	}
	h8 = or
fa:
	dW = by<<1 + h8
	dX = by
	aY = aW
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dX) < uint32(ck) {
		goto fc
	}
	dY = 65535
fd:
	if dY == 58 {
		goto fe
	}
	ib = aY << 2
	ic = r + ib
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)))
	if dZ == -1 {
		goto w
	}
	id = dY - 48
	if 10 <= uint32(id&65535) {
		goto ff
	}
	d0 = id
fg:
	if d0 < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = dZ + 1
	ie = r + 16 + ib
	ov = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ov*10 + d0
	cl = aY + base.B2i32(0 < dZ)
ar:
	ig = dX + 1
	if ck <= ig {
		goto w
	}
	ih = 2
	if cl <= ih {
		dW = dW + ih
		dX = ig
		aY = cl
		goto fb
	}
w:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if bz == 0 {
		goto fh
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if 24 <= d1 {
		goto fi
	}
	d2 = d1 * 3600000
	ij = 0
	ox = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ox != 2 {
		ad = bz
		ae = ij
		af = d2
		goto g
	}
	ik = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if 59 < ik {
		ad = bz
		ae = ij
		af = d2
		goto g
	}
	il = bz + 3
	d3 = ik*60000 + d2
	im = 1
	oy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if oy != 2 {
		goto fj
	}
	in = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if 59 < in {
		goto fk
	}
	ad = bz + 6
	ae = 2
	af = in*1000 + d3
g:
	if ae < 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = ad + by
	bA = af
fm:
	io = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if io == -1 {
		goto fn
	}
	if io == -1 {
		eb = bA
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ac
	iH = 0
fo:
	bD = iH
	goto z
a3:
	h5 = -1
	goto V
a0:
	h3 = l2 + 6
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ac + 1
	bD = aW
	goto z
e7:
	ck = oq
	goto e8
e9:
	h8 = l2 + 6
	goto fa
fc:
	os = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	dY = os
	goto fd
fe:
	if aY == 0 {
		goto fp
	}
	ia = r + aY<<2
	ou = *(*int32)(unsafe.Add(a, uint32(ia)))
	if ou != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	cl = aY
	goto ar
fp:
	h9 = 0
	ot = *(*int32)(unsafe.Add(a, uint32(r)))
	if ot != 0 {
		cl = h9
		goto ar
	}
	ad = 0
	ae = -1
	af = h9
	goto g
ff:
	d0 = -1
	goto fg
fh:
	ii = 0
	ad = ii
	ae = -1
	af = ii
	goto g
fi:
	ow = base.I32_div_u_s(d1, int32(10))
	ad = 1
	ae = 0
	af = ow * 3600000
	goto g
fj:
	ad = il
	ae = im
	af = d3
	goto g
fk:
	ad = il
	ae = im
	af = d3
	goto g
fl:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = by
	bA = 0
	goto fm
M:
	oF = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = oF
	if cj != 0 {
		goto fq
	}
fr:
	iH = eb * h5
	goto fo
fn:
	ip = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if 3 < ip-ac {
		eb = bA
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 55356824
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	iq = 0
	d4 = j + 8
	cm = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	oz = m.G0
	K = oz - 32
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = eO
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(K))) = eO
	oA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	is = base.I32_extend16_s(ir)
	if is < iq {
		goto fs
	}
	d5 = is >> 5
ft:
	oB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ir&2 != 0 {
		goto fu
	}
	it = oB
fv:
	d6 = cm<<1 + it
	d7 = K
	bB = iq
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = bB + cm
	if base.B2i32(d5 <= iu)|base.B2i32(uint32(d5) <= uint32(iu)) != 0 {
		cn = bB
		goto as
	}
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	iv = oC - 48
	if 10 <= uint32(iv&65535) {
		goto fx
	}
	d8 = iv
fy:
	if d8 < 0 {
		cn = bB
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	iw = bB + 1
	if iw != 6 {
		d6 = d6 + 2
		d7 = d7 + 4
		bB = iw
		goto fw
	}
	cn = 6
as:
	if 0 < cn {
		goto fz
	}
fA:
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = cm
	iF = 0
fB:
	oE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if oE != -1 {
		ea = bA
		goto at
	}
	iG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iG <= ip {
		ea = bA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = iG
	ea = iF
at:
	eb = ea
	goto M
fs:
	d5 = oA
	goto ft
fu:
	it = l2 + 6
	goto fv
fx:
	d8 = -1
	goto fy
fC:
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = cp + cm
	iE = 60
	iF = ((aq*iE+ar)*iE + as) * 1000
	goto fB
fz:
	ix = *(*int32)(unsafe.Add(a, uint32(K)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bC = 10
	iz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iB = iz + iA*bC
	oD = *(*int32)(unsafe.Add(a, uint32(K)+20))
	iC = iz*bC + iy
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	d9 = co*bC + iA
	cp = cn
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	switch cp - 1 {
	case 0:
		goto fE
	case 1:
		goto fF
	case 2:
		goto fG
	case 3:
		goto fH
	case 4:
		goto fI
	case 5:
		goto fJ
	default:
		aq = ag
		ar = ag
		as = ag
	}
k:
	if base.B2i32(base.B2i32(23 < aq)|base.B2i32(59 < ar) == 0)&base.B2i32(as < 60) != 0 {
		goto fC
	}
	iD = cp - 1
	if 0 < iD {
		cp = iD
		goto fD
	}
	goto fA
fJ:
	aq = d9
	ar = iC
	as = oD + ix*bC
	goto k
fI:
	aq = co
	ar = iB
	as = ix + iy*bC
	goto k
fH:
	aq = d9
	ar = iC
	as = ag
	goto k
fG:
	aq = co
	ar = iB
	as = ag
	goto k
fF:
	aq = d9
	ar = ag
	as = ag
	goto k
fE:
	aq = co
	ar = ag
	as = ag
	goto k
fq:
	oG = 1
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(oG)
	goto fr
au:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1028)))
	if iT&1 != 0 {
		goto fK
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	ee = base.I32_extend16_s(iT)
	if ee < 0 {
		goto fL
	}
	a1 = ee >> 5
fM:
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if ee&2 != 0 {
		goto fN
	}
	iU = oU
fO:
	iV = 0
	if iV < a1 {
		goto fP
	}
	iW = iV
fQ:
	m.StepsLeft = b - 1
	oV = Fn18323(m, l2, u, a1, iU, a1&(a1>>31), iW)
	a = m.M
	b = m.StepsLeft
	iX = oV
fR:
	if iX != 0 {
		goto fS
	}
	i3 = 0
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1028)))
	if i4 < i3 {
		goto fT
	}
	i5 = i4 >> 5
fU:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = i5 + u
	a2 = i3
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = u + iS
	a2 = iR
	goto m
a5:
	m.StepsLeft = b - 1
	oQ = Fn20498(m, l0, l2, u, L+12)
	a = m.M
	b = m.StepsLeft
	iQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if iQ <= 0 {
		goto au
	}
	oR = 1
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(oR)
	iR = oQ
	iS = iQ
	goto av
a4:
	iJ = L + 12
	m.StepsLeft = b - 1
	oM = Fn20497(m, l0, l2, u, iJ)
	a = m.M
	b = m.StepsLeft
	iK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 < iK {
		iO = oM
		iP = iK
		goto a6
	}
	m.StepsLeft = b - 1
	oN = Fn20498(m, l0, l2, u, iJ)
	a = m.M
	b = m.StepsLeft
	iL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 < iL {
		iR = oN
		iS = iL
		goto av
	}
	goto au
fK:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	iX = (oS ^ -1) & 1
	goto fR
fL:
	a1 = oT
	goto fM
fN:
	iU = l0 + 1030
	goto fO
fP:
	iW = a1
	goto fQ
fS:
	cr = 0
	iY = 55445328
	m.StepsLeft = b - 1
	ef = Fn17121(m, iY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oW = Fn18323(m, l2, u, ef, iY, cr, ef)
	a = m.M
	b = m.StepsLeft
	if oW == cr {
		ei = ef
		goto N
	}
	iZ = 55445336
	m.StepsLeft = b - 1
	eg = Fn17121(m, iZ)
	a = m.M
	b = m.StepsLeft
	i0 = 0
	m.StepsLeft = b - 1
	oX = Fn18323(m, l2, u, eg, iZ, i0, eg)
	a = m.M
	b = m.StepsLeft
	if oX == i0 {
		ei = eg
		goto N
	}
	i1 = 55445344
	m.StepsLeft = b - 1
	eh = Fn17121(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = 0
	m.StepsLeft = b - 1
	oY = Fn18323(m, l2, u, eh, i1, i2, eh)
	a = m.M
	b = m.StepsLeft
	if oY == i2 {
		ei = eh
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = u
	a2 = cr
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ei + u
	a2 = cr
	goto m
fT:
	i5 = oZ
	goto fU
aw:
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1028)))
	if jg&1 != 0 {
		goto fV
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	el = base.I32_extend16_s(jg)
	if el < 0 {
		goto fW
	}
	a5 = el >> 5
fX:
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if el&2 != 0 {
		goto fY
	}
	jh = pd
fZ:
	ji = 0
	if ji < a5 {
		goto f0
	}
	jj = ji
f1:
	m.StepsLeft = b - 1
	pe = Fn18323(m, l2, v, a5, jh, a5&(a5>>31), jj)
	a = m.M
	b = m.StepsLeft
	jk = pe
f2:
	if jk != 0 {
		goto f3
	}
	jq = 0
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	jr = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1028)))
	if jr < jq {
		goto f4
	}
	js = jr >> 5
f5:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = js + v
	a6 = jq
	goto n
ax:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = v + jf
	a6 = je
	goto n
a8:
	m.StepsLeft = b - 1
	o9 = Fn20498(m, l0, l2, v, N+12)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jd <= 0 {
		goto aw
	}
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(pa)
	je = o9
	jf = jd
	goto ax
a7:
	i6 = N + 12
	m.StepsLeft = b - 1
	o5 = Fn20497(m, l0, l2, v, i6)
	a = m.M
	b = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < i7 {
		jb = o5
		jc = i7
		goto a9
	}
	m.StepsLeft = b - 1
	o6 = Fn20498(m, l0, l2, v, i6)
	a = m.M
	b = m.StepsLeft
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < i8 {
		je = o6
		jf = i8
		goto ax
	}
	goto aw
fV:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	jk = (pb ^ -1) & 1
	goto f2
fW:
	a5 = pc
	goto fX
fY:
	jh = l0 + 1030
	goto fZ
f0:
	jj = a5
	goto f1
f3:
	ct = 0
	jl = 55445328
	m.StepsLeft = b - 1
	em = Fn17121(m, jl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pf = Fn18323(m, l2, v, em, jl, ct, em)
	a = m.M
	b = m.StepsLeft
	if pf == ct {
		ep = em
		goto O
	}
	jm = 55445336
	m.StepsLeft = b - 1
	en = Fn17121(m, jm)
	a = m.M
	b = m.StepsLeft
	jn = 0
	m.StepsLeft = b - 1
	pg = Fn18323(m, l2, v, en, jm, jn, en)
	a = m.M
	b = m.StepsLeft
	if pg == jn {
		ep = en
		goto O
	}
	jo = 55445344
	m.StepsLeft = b - 1
	eo = Fn17121(m, jo)
	a = m.M
	b = m.StepsLeft
	jp = 0
	m.StepsLeft = b - 1
	ph = Fn18323(m, l2, v, eo, jo, jp, eo)
	a = m.M
	b = m.StepsLeft
	if ph == jp {
		ep = eo
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = v
	a6 = ct
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ep + v
	a6 = ct
	goto n
f4:
	js = pi
	goto f5
ba:
	be = ah
	bJ = bE
	bK = aC
	goto l
bb:
	av = ah
	bG = bE
	bH = aC
	goto bs
bc:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	ew = 0
	goto aa
bd:
	cu = er
	a7 = -1
	goto Z
be:
	jx = 0
	goto bf
bh:
	jA = 0
	goto bi
bj:
	pt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	jB = Fn17344(m, pt, bF)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		goto f6
	}
	pu = *(*int32)(unsafe.Add(a, uint32(jB)+68))
	jC = pu
f7:
	et = bF
	eu = jC + d
	goto bk
f6:
	jC = 0
	goto f7
bl:
	jF = 0
	goto bm
bn:
	ev = 0
	goto bo
bq:
	cv = q
	cw = a7
	cx = 2
	cy = jH
	goto C
o:
	if s <= aw {
		ax = aw
		ba = a8
		bb = a9
		goto P
	}
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eI
	eJ = c + 224
	p5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if p5 <= eI {
		goto f8
	}
	j7 = 0
f9:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < qh {
		goto aq
	}
	m.StepsLeft = b - 1
	j8 = Fn20463(m, j7, l2, d, 7, e, c+28, eJ)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < qj {
		goto aq
	}
	if j8 <= 0 {
		ax = aw
		ba = a8
		bb = a9
		goto P
	}
	j9 = j8 + d
	if j9 <= aw {
		ax = aw
		ba = a8
		bb = a9
		goto P
	}
	m.StepsLeft = b - 1
	qk = Fn17176(m, f, e, 0)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = j9
	ba = qm
	bb = 2147483647
P:
	ka = base.B2i32(l1 == 17)
	if ka|base.B2i32(s <= ax) != 0 {
		ay = ax
		bc = ba
		bd = bb
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	m.StepsLeft = b - 1
	qn = Fn20495(m, l2, c+228, e)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	qp = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if qp != -1 {
		ay = ax
		bc = ba
		bd = bb
		goto Q
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if kb <= ax {
		ay = ax
		bc = ba
		bd = bb
		goto Q
	}
	kc = 0
	m.StepsLeft = b - 1
	qq = Fn17176(m, f, qn, kc)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	ay = kb
	bc = kc
	bd = 2147483647
Q:
	if ka|base.B2i32(s <= ay) != 0 {
		be = ay
		bJ = bc
		bK = bd
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = -1
	m.StepsLeft = b - 1
	qs = Fn20496(m, l2, c+228, e)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if qu != -1 {
		be = ay
		bJ = bc
		bK = bd
		goto l
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if kd <= ay {
		be = ay
		bJ = bc
		bK = bd
		goto l
	}
	ke = 0
	m.StepsLeft = b - 1
	qv = Fn17176(m, f, qs, ke)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	be = kd
	bJ = ke
	bK = 2147483647
	goto l
R:
	p2 = *(*int32)(unsafe.Add(a, uint32(x)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+4))
	m.StepsLeft = b - 1
	m.T0[p3].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	aw = eF
	a8 = eG
	a9 = eH
	goto o
ay:
	eF = eB
	eG = j5
	eH = j4
	goto R
ga:
	j4 = j3
	j5 = 2
	goto ay
bt:
	if x != 0 {
		goto gb
	}
	j1 = -1
	if -2 < av {
		aw = av
		a8 = bG
		a9 = bH
		goto o
	}
	eB = j1
	eC = j1
gc:
	m.StepsLeft = b - 1
	pV = Fn20493(m, l0, x, eC, f)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	j2 = Fn17344(m, pX, eC)
	a = m.M
	b = m.StepsLeft
	if j2 == 0 {
		goto gd
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j2)))
	eD = pY
ge:
	if base.I32_popcnt(eD) != 1 {
		goto gf
	}
	j3 = 2147483647
	switch base.I32_ctz(eD) - 1 {
	case 0, 3:
		eF = eB
		eG = 1
		eH = j3
		goto R
	case 1, 4:
		goto ga
	default:
	}
gf:
	j4 = 2147483647
	j5 = 0
	goto ay
gb:
	jO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if jO == 0 {
		goto gg
	}
	pP = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	jP = pP
gh:
	if jP <= 0 {
		goto gi
	}
	jR = -1
	ex = jR
	jS = jR
	bI = 0
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	jT = Fn17344(m, pQ, bI)
	a = m.M
	b = m.StepsLeft
	if jT == 0 {
		goto gk
	}
	pR = *(*int32)(unsafe.Add(a, uint32(jT)+68))
	jU = pR
gl:
	if ex < jU+d {
		goto gm
	}
	ey = ex
	ez = jS
gn:
	jX = bI + 1
	jY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if jY == 0 {
		goto gp
	}
	pU = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	jZ = pU
gq:
	if jX < jZ {
		ex = ey
		jS = ez
		bI = jX
		goto gj
	}
	eA = ey
	j0 = ez
gr:
	if av < eA {
		eB = eA
		eC = j0
		goto gc
	}
	eF = av
	eG = bG
	eH = bH
	goto R
gg:
	jP = 0
	goto gh
gi:
	jQ = -1
	eA = jQ
	j0 = jQ
	goto gr
gk:
	jU = 0
	goto gl
gm:
	pS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	jV = Fn17344(m, pS, bI)
	a = m.M
	b = m.StepsLeft
	if jV == 0 {
		goto gs
	}
	pT = *(*int32)(unsafe.Add(a, uint32(jV)+68))
	jW = pT
gt:
	ey = jW + d
	ez = bI
	goto gn
gs:
	jW = 0
	goto gt
gp:
	jZ = 0
	goto gq
gd:
	eD = 0
	goto ge
f8:
	j6 = 57648556
	p6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if p6 != 0 {
		goto S
	}
	p7 = *(*int32)(unsafe.Add(a, _consts[52]))
	if p7 != 0 {
		goto S
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if p8 == 0 {
		goto gu
	}
gv:
	qa = *(*int32)(unsafe.Add(a, _consts[52]))
	if qa != 0 {
		goto S
	}
	qb = 57644176
	qc = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = j6
	*(*int32)(unsafe.Add(a, _consts[55])) = qc
	*(*int32)(unsafe.Add(a, _consts[52])) = j6
S:
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if qd == 0 {
		goto gw
	}
gx:
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	j7 = qg
	goto f9
gu:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	p9 = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(p9)
	goto gv
gw:
	m.StepsLeft = b - 1
	qe = Fn20458(m, l0+320, eJ)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = qe
	goto gx
e6:
	qx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kf = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if kf < 0 {
		goto gy
	}
	kg = kf >> 5
gz:
	if 0 < kg {
		goto gA
	}
	m.StepsLeft = b - 1
	qA = Fn20491(m, bK)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	kh = qA
gB:
	if l5 != 0 {
		goto gC
	}
gD:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = be
	ai = kh
	goto d
gy:
	kg = qx
	goto gz
gA:
	m.StepsLeft = b - 1
	qy = Fn20507(m, f)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	kh = qy
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bJ
	goto gD
}
func Fn21867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dY, c, C, bw, D, dZ, E, d0, d1, bx, d2, by, bz, bA, d3 int32
	var d4, d5, F, d6, d7, bB, G, bC, H, v, bD, bE, d8, I, d9, ea int32
	var bF, w, J, bG, bH, eb, K, x, L, bI, N, ec, O, ed, ee, bJ int32
	var ef, bK, bL, bM, eg, eh, P, Q, bN, ei, R, S, ej, ek, bO, T int32
	var U, el, V, em, W, bP, en, eo, ep, X, bQ, Y, eq, er, bR, bS int32
	var h, s, e, d, bT, es, bU, y, Z, aa, bV, ab, et, ac, eu, ev int32
	var bW, ew, bX, bY, bZ, ex, ey, ez, z, ad, b0, ae, eA, af, eB, eC int32
	var b1, eD, b2, b3, b4, eE, eF, i, b5, j, eG, f, b6, ag, eH, ah int32
	var eI, eJ, b7, eK, b8, b9, ca, cb, eL, eM, eN, cc, ai, eO, aj, eP int32
	var eQ, cd, eR, ce, cf, cg, ch, eS, eT, eU, ak, ci, al, eV, am, eW int32
	var eX, cj, eY, ck, cl, cm, eZ, A, an, cn, ao, e0, ap, e1, e2, co int32
	var e3, cp, cq, cr, e4, cs, ct, cu, aq, cv, ar, e5, as, e6, e7, cw int32
	var e8, at, cx, cy, t, e9, au, fa, fb, fc, fd, k, av, cz, aw, fe int32
	var ax, ff, fg, cA, fh, ay, cB, cC, u, fi, az, fj, fk, fl, fm, cD int32
	var g, aA, l, cE, aB, fn, aC, fo, fp, cF, fq, cG, cH, cI, cJ, fr int32
	var fs, ft, cK, aD, fu, aE, fv, fw, cL, fx, cM, cN, cO, fy, fz, cP int32
	var aF, fA, aG, fB, fC, cQ, fD, cR, cS, cT, fE, fF, n, fG, aH, fH int32
	var aI, fI, fJ, fK, cU, aJ, fL, fM, cV, aK, fN, aL, fO, fP, cW, fQ int32
	var cX, cY, cZ, fR, fS, aM, c0, aN, fT, aO, fU, fV, c1, fW, c2, c3 int32
	var c4, fX, fY, aP, c5, aQ, fZ, aR, f0, f1, c6, f2, c7, c8, c9, f3 int32
	var f4, aS, da, aT, f5, aU, f6, f7, db, f8, dc, dd, de, f9, ga, aV int32
	var df, aW, gb, aX, gc, gd, dg, ge, dh, di, dj, gf, gg, aY, dk, aZ int32
	var gh, a0, gi, gj, dl, gk, dm, dn, do, gl, gm, o, dp, a1, gn, a2 int32
	var gp, gq, dq, gr, dr, ds, dt, du, gs, gt, gu, gv, a3, gw, a4, gx int32
	var gy, gz, dv, a5, gA, gB, p, dw, a6, gC, a7, gD, gE, dx, gF, dy int32
	var dz, dA, dB, gG, gH, gI, gJ, a8, gK, a9, gL, gM, gN, dC, ba, gO int32
	var gP, q, dD, bb, gQ, bc, gR, gS, dE, gT, dF, dG, dH, dI, gU, gV int32
	var gW, gX, bd, gY, be, gZ, g0, g1, dJ, bf, g2, g3, r, dK, bg, g4 int32
	var bh, g5, g6, dL, g7, dM, dN, dO, dP, g8, g9, ha, hb, bi, hc, bj int32
	var hd, he, hf, dQ, bk, hg, hh, bl, dR, bm, hi, bn, hj, hk, dS, hl int32
	var bo, dT, dU, bp, hm, hn, bq, dV, ho, br, hp, bs, hq, bt, hr, hs int32
	var ht, dW, bu, hu, hv, bv int32
	var dX float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, ed, en, eu, eB, eI, eP, eW, e1, e6, ff, fo, fv, fB, fI, fO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fU, f0, f6, gc, gi, gp, gx, gD, gL, gR, gZ, g5, hd, hj, hr
	B = 0
	dY = m.G0
	c = dY - 48
	m.G0 = c
	if l2 == B {
		goto l
	}
	if l3&32 == 0 {
		goto e
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < d5 {
		goto e
	}
	F = 0
	m.StepsLeft = b - 1
	d6 = Fn4708(m, l1, l2, c+4, c+8, F, F, F)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	switch d6 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bN = l2 + Q + 2
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bN) < uint32(ei) {
		T = P
		U = Q
		goto g
	}
	R = bN
	S = Q
p:
	m.StepsLeft = b - 1
	ej = Fn5067(m, l0, R, 1)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if base.B2i32(ej == 0)|base.B2i32(R == -1) != 0 {
		bv = -1
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO != 0 {
		T = bO
		U = S
		goto g
	}
	W = 1
	bP = S
q:
	m.StepsLeft = b - 1
	en = Fn5067(m, l0, W, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W
	bQ = ep
	Y = bP
r:
	eq = 34
	*(*uint8)(unsafe.Add(a, uint32(X+bQ+15))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bR = l3 & 256
	bS = l3 & 1
	h = l1
	s = l2
	e = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+d))))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>3)&28)+uint32(_consts[59])))
	if int32(uint32(es)>>(uint(bT)%32))&1 != 0 {
		goto u
	}
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + d + bU
	y = d + bU
	if s != y {
		d = y
		goto t
	}
	Z = e + y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto v
	}
	ac = Z
w:
	m.StepsLeft = b - 1
	eu = Fn5067(m, l0, ac, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = bW
	bY = ew
	bZ = ac
x:
	if Z != 0 {
		goto y
	}
z:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = bZ
A:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br == 0 {
		goto B
	}
	hp = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = hp + 1
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bs) < uint32(hq) {
		dW = br
		bu = bs
		goto C
	}
	bt = bs
D:
	m.StepsLeft = b - 1
	hr = Fn5067(m, l0, bt, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = ht
	bu = bt
C:
	hu = 34
	*(*uint8)(unsafe.Add(a, uint32(dW+bu+15))) = uint8(hu)
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hv)+12)) = bu
f:
	bv = 0
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return bv
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bw + 2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(dZ) {
		by = bw
		bz = D
		bA = C
		goto F
	}
	E = D
G:
	m.StepsLeft = b - 1
	d0 = Fn5067(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = d2
	bz = E
	bA = bx
F:
	d3 = 8738
	*(*uint16)(unsafe.Add(a, uint32(by+bA)+16)) = uint16(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = bz
	goto f
E:
	E = 2
	goto G
a:
	m.StepsLeft = b
	return 0
n:
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(dX)&9223372036854775807) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn21868(m, l0, dX, l3)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto f
m:
	bB = c + 47
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < 0 {
		goto H
	}
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ea)
	bF = bB
	w = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = bF - 1
	bG = 10
	bH = base.I32_div_u_s(w, bG)
	eb = w - bH*bG | 48
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(eb)
	if 9 < uint32(w) {
		bF = J
		w = bH
		goto I
	}
	K = J
J:
	x = bB - K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto K
	}
	O = x
L:
	m.StepsLeft = b - 1
	ed = Fn5067(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = O
	bL = bJ
	bM = ef
M:
	if x != 0 {
		goto N
	}
O:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = bK
	goto f
H:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bC)
	H = c + 46
	v = bC - G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 10
	bE = base.I32_div_u_s(v, bD)
	d8 = v - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d8)
	I = H - 1
	if 9 < uint32(v) {
		H = I
		v = bE
		goto P
	}
	d9 = 45
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(d9)
	K = I
	goto J
K:
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bI + x
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(ec) {
		bK = N
		bL = L
		bM = bI
		goto M
	}
	O = N
	goto L
N:
	base.MemoryCopy(m, bL+bM+16, K, x)
	goto O
g:
	el = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = el + 1
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(em) {
		X = V
		bQ = T
		Y = U
		goto r
	}
	W = V
	bP = U
	goto q
o:
	R = l2 + 2
	S = B
	goto p
u:
	ey = *(*int32)(unsafe.Add(a, _consts[60]))
	if ey != 0 {
		goto Q
	}
	z = e + d
	if z != 0 {
		goto R
	}
	i = h
S:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= b5 {
		goto T
	}
	m.StepsLeft = b - 1
	j = Fn1289(m, 0, i, s-d, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eG == 0 {
		goto U
	}
	if l3&1048576 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	if l3&512 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto W
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ci + 4
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(eV) {
		ck = ci
		cl = al
		cm = ak
		goto X
	}
	am = al
Y:
	m.StepsLeft = b - 1
	eW = Fn5067(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = eY
	cl = am
	cm = cj
X:
	*(*int32)(unsafe.Add(a, uint32(ck+cm)+16)) = 1819047278
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = cl
i:
	bv = -1
	goto h
v:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bV + e + y
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(et) {
		bX = aa
		bY = bV
		bZ = ab
		goto x
	}
	ac = ab
	goto w
y:
	base.MemoryCopy(m, bX+bY+16, h, Z)
	goto z
j:
	if bq == 0 {
		goto A
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = dV
	s = bq
	e = ho
	goto s
T:
	g = b5 & 255
	switch g - 8 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto d
	case 4:
		goto ac
	case 5:
		goto ad
	default:
	}
	switch g - 34 {
	case 0:
		goto ae
	case 1, 2, 3:
		goto d
	case 4:
		goto af
	case 5:
		goto ag
	default:
	}
	switch g - 60 {
	case 0:
		goto ah
	case 1:
		goto d
	case 2:
		goto ai
	default:
	}
	if g == 47 {
		goto aj
	}
	if g != 92 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 0 {
		goto ak
	}
	aG = 2
al:
	m.StepsLeft = b - 1
	fB = Fn5067(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = cQ
	cS = aG
	cT = fD
am:
	fE = 23644
	*(*uint16)(unsafe.Add(a, uint32(cR+cT)+16)) = uint16(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cS
b:
	bq = d ^ -1 + s
	dV = i + 1
	goto j
c:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = s - cD - d
	dV = i + cD
	goto j
U:
	if bR != 0 {
		goto an
	}
	if uint32(j) < 65536 {
		k = j
		goto k
	}
	cs = j + 16711680
	ct = int32(uint32(cs) >> 10)
	cu = ct&10239 | 55296
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto ao
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = cv + 6
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(e5) {
		at = aq
		cx = ar
		cy = cv
		goto ap
	}
	as = ar
aq:
	m.StepsLeft = b - 1
	e6 = Fn5067(m, l0, as, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = cw
	cx = as
	cy = e8
ap:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cx
	t = at + cy
	e9 = 30044
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(e9)
	au = 15
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct&au)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>12))+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs)>>14)&au)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>8)&au)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(fd)
	k = j&1023 | 56320
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = cz + 6
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(fe) {
		ay = av
		cB = aw
		cC = cz
		goto as
	}
	ax = aw
at:
	m.StepsLeft = b - 1
	ff = Fn5067(m, l0, ax, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ay = cA
	cB = ax
	cC = fh
as:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cB
	u = ay + cC
	fi = 30044
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(fi)
	az = 15
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(k&az)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&az)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&az)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(fm)
	goto c
Q:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = Y
	goto i
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto au
	}
	af = z
av:
	m.StepsLeft = b - 1
	eB = Fn5067(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = af
	b3 = b1
	b4 = eD
aw:
	if z != 0 {
		goto ax
	}
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = b2
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = h + eF
	goto S
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = e + b0 + d
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(eA) {
		b2 = ae
		b3 = ad
		b4 = b0
		goto aw
	}
	af = ae
	goto av
ax:
	base.MemoryCopy(m, b3+b4+16, h, z)
	goto ay
V:
	if bR != 0 {
		goto az
	}
	if f == 0 {
		goto aA
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = cc + 6
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(eO) {
		ce = f
		cf = ai
		cg = cc
		goto aB
	}
	aj = ai
aC:
	m.StepsLeft = b - 1
	eP = Fn5067(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = cd
	cf = aj
	cg = eR
aB:
	ch = ce + cg
	eS = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(ch)+20)) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = cf
	goto c
az:
	if f == 0 {
		goto aD
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = b6 + 3
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(eH) {
		b8 = f
		b9 = ag
		ca = b6
		goto aE
	}
	ah = ag
aF:
	m.StepsLeft = b - 1
	eI = Fn5067(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = ah
	ca = eK
aE:
	cb = b8 + ca
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+18)) = uint8(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(cb)+16)) = uint16(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = b9
	goto c
aD:
	ah = 3
	goto aF
aA:
	aj = 6
	goto aC
W:
	am = 4
	goto Y
an:
	if base.B2i32(l3&2048 == 0)&base.B2i32(4294967293 < uint32(j-8234)) != 0 {
		k = j
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 0 {
		goto aG
	}
	ap = A
aH:
	m.StepsLeft = b - 1
	e1 = Fn5067(m, l0, ap, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	e3 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = ap
	cq = co
	cr = e3
aI:
	if A != 0 {
		goto aJ
	}
aK:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = cp
	goto c
aG:
	cn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = cn + A
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(e0) {
		cp = ao
		cq = an
		cr = cn
		goto aI
	}
	ap = ao
	goto aH
aJ:
	base.MemoryCopy(m, cq+cr+16, i, A)
	goto aK
ao:
	as = 6
	goto aq
ar:
	ax = 6
	goto at
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		goto aL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = dR + 6
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bm) < uint32(hi) {
		bo = bl
		dT = bm
		dU = dR
		goto aM
	}
	bn = bm
aN:
	m.StepsLeft = b - 1
	hj = Fn5067(m, l0, bn, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	hl = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bo = dS
	dT = bn
	dU = hl
aM:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dT
	bp = bo + dU
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = 808482140
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+21)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+20)) = uint8(hn)
	goto b
ag:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 != 0 {
		goto aO
	}
	if r == 0 {
		goto aP
	}
	hb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bi = hb + 1
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) < uint32(hc) {
		dQ = r
		bk = bi
		goto aQ
	}
	bj = bi
aR:
	m.StepsLeft = b - 1
	hd = Fn5067(m, l0, bj, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = hf
	bk = bj
aQ:
	hg = 39
	*(*uint8)(unsafe.Add(a, uint32(dQ+bk+15))) = uint8(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = bk
	goto b
af:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 != 0 {
		goto aS
	}
	if q == 0 {
		goto aT
	}
	gX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = gX + 1
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bd) < uint32(gY) {
		dJ = q
		bf = bd
		goto aU
	}
	be = bd
aV:
	m.StepsLeft = b - 1
	gZ = Fn5067(m, l0, be, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = g1
	bf = be
aU:
	g2 = 38
	*(*uint8)(unsafe.Add(a, uint32(dJ+bf+15))) = uint8(g2)
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = bf
	goto b
ai:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS != 0 {
		goto aW
	}
	if p == 0 {
		goto aX
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = gJ + 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(gK) {
		dC = p
		ba = a8
		goto aY
	}
	a9 = a8
aZ:
	m.StepsLeft = b - 1
	gL = Fn5067(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = gN
	ba = a9
aY:
	gO = 62
	*(*uint8)(unsafe.Add(a, uint32(dC+ba+15))) = uint8(gO)
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gP)+12)) = ba
	goto b
ah:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS != 0 {
		goto a0
	}
	if o == 0 {
		goto a1
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = gv + 1
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(gw) {
		dv = o
		a5 = a3
		goto a2
	}
	a4 = a3
a3:
	m.StepsLeft = b - 1
	gx = Fn5067(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = gz
	a5 = a4
a2:
	gA = 60
	*(*uint8)(unsafe.Add(a, uint32(dv+a5+15))) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = a5
	goto b
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto a4
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dk + 2
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(gh) {
		dm = aY
		dn = aZ
		do = dk
		goto a5
	}
	a0 = aZ
a6:
	m.StepsLeft = b - 1
	gi = Fn5067(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = dl
	dn = a0
	do = gk
a5:
	gl = 29788
	*(*uint16)(unsafe.Add(a, uint32(dm+do)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = dn
	goto b
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == 0 {
		goto a7
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = df + 2
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(gb) {
		dh = aV
		di = aW
		dj = df
		goto a8
	}
	aX = aW
a9:
	m.StepsLeft = b - 1
	gc = Fn5067(m, l0, aX, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ge = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = dg
	di = aX
	dj = ge
a8:
	gf = 29276
	*(*uint16)(unsafe.Add(a, uint32(dh+dj)+16)) = uint16(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = di
	goto b
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS == 0 {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = da + 2
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aT) < uint32(f5) {
		dc = aS
		dd = aT
		de = da
		goto bb
	}
	aU = aT
bc:
	m.StepsLeft = b - 1
	f6 = Fn5067(m, l0, aU, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = db
	dd = aU
	de = f8
bb:
	f9 = 28252
	*(*uint16)(unsafe.Add(a, uint32(dc+de)+16)) = uint16(f9)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = dd
	goto b
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP == 0 {
		goto bd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = c5 + 2
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aQ) < uint32(fZ) {
		c7 = aP
		c8 = aQ
		c9 = c5
		goto be
	}
	aR = aQ
bf:
	m.StepsLeft = b - 1
	f0 = Fn5067(m, l0, aR, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = c6
	c8 = aR
	c9 = f2
be:
	f3 = 26204
	*(*uint16)(unsafe.Add(a, uint32(c7+c9)+16)) = uint16(f3)
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = c8
	goto b
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto bg
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = c0 + 2
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(fT) {
		c2 = aM
		c3 = aN
		c4 = c0
		goto bh
	}
	aO = aN
bi:
	m.StepsLeft = b - 1
	fU = Fn5067(m, l0, aO, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = c1
	c3 = aO
	c4 = fW
bh:
	fX = 25180
	*(*uint16)(unsafe.Add(a, uint32(c2+c4)+16)) = uint16(fX)
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = c3
	goto b
aj:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 != 0 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = cV + 2
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(fN) {
		cX = n
		cY = aK
		cZ = cV
		goto bl
	}
	aL = aK
bm:
	m.StepsLeft = b - 1
	fO = Fn5067(m, l0, aL, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = cW
	cY = aL
	cZ = fQ
bl:
	fR = 12124
	*(*uint16)(unsafe.Add(a, uint32(cX+cZ)+16)) = uint16(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fS)+12)) = cY
	goto b
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aF = cP + 2
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fA) {
		cR = aA
		cS = aF
		cT = cP
		goto am
	}
	aG = aF
	goto al
ae:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 != 0 {
		goto bn
	}
	if l == 0 {
		goto bo
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = cK + 2
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fu) {
		cM = l
		cN = aD
		cO = cK
		goto bp
	}
	aE = aD
bq:
	m.StepsLeft = b - 1
	fv = Fn5067(m, l0, aE, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = cL
	cN = aE
	cO = fx
bp:
	fy = 8796
	*(*uint16)(unsafe.Add(a, uint32(cM+cO)+16)) = uint16(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = cN
	goto b
bn:
	if l == 0 {
		goto br
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = cE + 6
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fn) {
		cG = l
		cH = aB
		cI = cE
		goto bs
	}
	aC = aB
bt:
	m.StepsLeft = b - 1
	fo = Fn5067(m, l0, aC, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = cF
	cH = aC
	cI = fq
bs:
	cJ = cG + cI
	fr = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(cJ)+20)) = uint16(fr)
	fs = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = cH
	goto b
br:
	aC = 6
	goto bt
bo:
	aE = 2
	goto bq
bj:
	if n == 0 {
		goto bu
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = fG + 1
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(fH) {
		cU = n
		aJ = aH
		goto bv
	}
	aI = aH
bw:
	m.StepsLeft = b - 1
	fI = Fn5067(m, l0, aI, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = fK
	aJ = aI
bv:
	fL = 47
	*(*uint8)(unsafe.Add(a, uint32(cU+aJ+15))) = uint8(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = aJ
	goto b
bu:
	aI = 1
	goto bw
bk:
	aL = 2
	goto bm
bg:
	aO = 2
	goto bi
bd:
	aR = 2
	goto bf
ba:
	aU = 2
	goto bc
a7:
	aX = 2
	goto a9
a4:
	a0 = 2
	goto a6
a0:
	if o == 0 {
		goto bx
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = dp + 6
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(gn) {
		dr = o
		ds = a1
		dt = dp
		goto by
	}
	a2 = a1
bz:
	m.StepsLeft = b - 1
	gp = Fn5067(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	dr = dq
	ds = a2
	dt = gr
by:
	du = dr + dt
	gs = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(du)+20)) = uint16(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = ds
	goto b
bx:
	a2 = 6
	goto bz
a1:
	a4 = 1
	goto a3
aW:
	if p == 0 {
		goto bA
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a6 = dw + 6
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a6) < uint32(gC) {
		dy = p
		dz = a6
		dA = dw
		goto bB
	}
	a7 = a6
bC:
	m.StepsLeft = b - 1
	gD = Fn5067(m, l0, a7, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = dx
	dz = a7
	dA = gF
bB:
	dB = dy + dA
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(dB)+20)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(dB)+16)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = dz
	goto b
bA:
	a7 = 6
	goto bC
aX:
	a9 = 1
	goto aZ
aS:
	if q == 0 {
		goto bD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = dD + 6
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(gQ) {
		dF = q
		dG = bb
		dH = dD
		goto bE
	}
	bc = bb
bF:
	m.StepsLeft = b - 1
	gR = Fn5067(m, l0, bc, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gT = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dF = dE
	dG = bc
	dH = gT
bE:
	dI = dF + dH
	gU = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+20)) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = dG
	goto b
bD:
	bc = 6
	goto bF
aT:
	be = 1
	goto aV
aO:
	if r == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = dK + 6
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(g4) {
		dM = r
		dN = bg
		dO = dK
		goto bH
	}
	bh = bg
bI:
	m.StepsLeft = b - 1
	g5 = Fn5067(m, l0, bh, 0)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	dM = dL
	dN = bh
	dO = g7
bH:
	dP = dM + dO
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(dP)+20)) = uint16(g8)
	g9 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(dP)+16)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = dN
	goto b
bG:
	bh = 6
	goto bI
aP:
	bj = 1
	goto aR
aL:
	bn = 6
	goto aN
B:
	bt = 1
	goto D
}
func Fn23021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a4, c, E, a5, a6, a7, F, a8, a9, G, g, H, I, J, ba int32
	var K, L, N, bb, O, P, o, Q, bc, e, R, bd, S, be, bf, bg int32
	var bh, p, q, r, bi, bj, bk, T, U, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, s, V, bw, j, bx, t, W, by, bz, bA, bB, X int32
	var bC, bD, bE, bF, bG, bH, bI, Y, bJ, bK, Z, aa, ab, bL, bM, bN int32
	var bO, bP, bQ, u, bR, bS, v, bT, bU, bV, bW, bX, h, bY, bZ, ac int32
	var ad, ae, af, f, b0, b1, w, ag, b2, b3, ah, ai, b4, b5, b6, b7 int32
	var b8, aj, b9, ca, cb, cc, cd, ce, ak, cf, cg, ch, ci, al, cj, ck int32
	var cl, cm, cn, co, cp, am, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, an, cD, cE, ao, ap, aq, ar, cF, cG, cH, cI, cJ, cK int32
	var cL, as, cM, cN, cO, cP, cQ, cR, cS, cT, at, cU, cV, cW, cX, x int32
	var cY, au, cZ, c0, c1, c2, c3, k, av, i, y, c4, c5, aw, c6, ax int32
	var c7, ay, c8, az, c9, da, db, dc, dd, de, df, dg, dh, di, aA, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, aB, ds, dt, du, dv, aC, z, aD int32
	var dw, dx, dy, dz, dA, aE, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aF int32
	var dK, dL, aG, aH, dM, dN, dO, dP, dQ, dR, dS, aI, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, aJ, d2, d3, d4, d5, d6, d7, aK, d8, d9, aL int32
	var aM, ea, eb, ec, ed, ee, ef, eg, aN, eh, ei, ej, ek, el, em, en int32
	var eo, ep, aO, eq, er, es, et, eu, ev, ew, ex, ey, aP, ez, eA, A int32
	var aQ, aR, eB, eC, eD, eE, eF, eG, eH, eI, aS, eJ, eK, aT, eL, eM int32
	var eN, aU, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, aV, e0 int32
	var e1, e2, e3, e4, e5, B, aW, e6, e7, e8, e9, fa, fb, fc, fd, aX int32
	var aY, fe, ff, fg, fh, fi, fj, fk, aZ, fl, fm, l, a0, C, fn, a1 int32
	var fo, fp, fq, fr, fs, ft, a2, fu, fv, fw, d int32
	var n, fx, a3, fy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bJ, bR, bV, b5, b7, cf, ch, cq, cD, cM, cO, cR, cV, cZ, dj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dB, dK, dT, d2, d8, eh, eq, ez, eJ, eO, e0, e3, e9, fl, fu
	D = 0
	a4 = m.G0
	c = a4 - 496
	m.G0 = c
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if E&16 != 0 {
		d = D
		goto b
	}
	if E&4 != 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn23013(m, a7, F+16, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+412)) = n
	base.MemoryFill(m, c+348, int32(0), int32(42))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 67324752
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = n
	G = 18
	*(*uint8)(unsafe.Add(a, uint32(c)+374)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 33639248
	*(*uint16)(unsafe.Add(a, uint32(c)+436)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+390)) = 947566
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(c)+398)) = uint8(g)
	H = -1
	I = 255
	J = 2
	ba = *(*int32)(unsafe.Add(a, uint32((g^H)&I<<(uint(J)%32))+uint32(_consts[76])))
	K = 8
	L = int32(uint32(g)>>(uint(K)%32)) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+399)) = uint8(L)
	N = ba ^ 16777215
	bb = *(*int32)(unsafe.Add(a, uint32((L^N)&I<<(uint(J)%32))+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+394)) = bb ^ int32(uint32(N)>>(uint(K)%32)) ^ H
	if g&4096 != 0 {
		goto l
	}
m:
	if g&8192 != 0 {
		goto n
	}
o:
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = fx
	o = c + 440
	a3 = *(*int64)(unsafe.Add(a, uint32(c+488)))
	if 18310926899920143615 <= uint64(a3-67908586878892801) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[43])) = 61
	e = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if R < 80 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = 5
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = bd<<(uint(S)%32) + be<<11 + int32(uint32(bf)>>1)
	q = bg + (R<<9 + bh<<(uint(S)%32)) + 24608
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+420)) = uint8(q)
	r = 8
	bi = int32(uint32(q) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+421)) = uint8(bi)
	*(*uint16)(unsafe.Add(a, uint32(c)+418)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+356)) = uint16(p)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+420)))
	*(*uint16)(unsafe.Add(a, uint32(c)+358)) = uint16(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	T = int32(uint32(bk)>>3) & 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(U)+12)))
	bm = T + bl
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+353)))
	bo = bn | r
	*(*uint8)(unsafe.Add(a, uint32(c)+353)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(U)+12)))
	bq = T + bp
	*(*uint16)(unsafe.Add(a, uint32(c)+434)) = uint16(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+414)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+415)))
	bt = bs | r
	*(*uint8)(unsafe.Add(a, uint32(c)+415)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(c)+414)) = uint8(br)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+386)) = bv
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	V = s & 2
	if V == 0 {
		goto g
	}
	if s&8 != 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bD = Fn23008(m, l0, bC, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == -1 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z&61440 != 0 {
		goto w
	}
x:
	ab = 0
	m.StepsLeft = b - 1
	bL = Fn22996(m, l0, ab, ab)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == -1 {
		goto y
	}
	m.StepsLeft = b - 1
	v = Fn22991(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = -1
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bV = Fn2881(m, c+440, v, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bX ^ -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+430)) = h
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if bY&240 == 0 {
		goto z
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ac = bZ & 61440
	if ac == 8192 {
		goto A
	}
	ad = 0
B:
	if ac == 4096 {
		goto C
	}
	ae = ad
D:
	af = 0
	m.StepsLeft = b - 1
	f = Fn1405(m, ae, af, af)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if f == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aj = Fn3076(m, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	if aj == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ch = Fn3191(m, v)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	cj = Fn22996(m, l0, al, al)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == -1 {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn1411(m, cs+24, f)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cw = Fn3200(m, v, cu, cv, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1413(m, f)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	an = 16
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = cC + an
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cB + an
	m.StepsLeft = b - 1
	cD = Fn4500(m, cz, 0, 9016132, c+320)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = 2
b:
	m.G0 = c + 496
	m.StepsLeft = b
	return d
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a5 != 0 {
		d = D
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = base.B2i32(a6 == 0)
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	O = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+354)) = uint8(O)
	goto m
n:
	P = 12
	*(*uint16)(unsafe.Add(a, uint32(c)+354)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(c)+416)) = uint16(P)
	goto o
p:
	Q = 0
	m.StepsLeft = b - 1
	Fn24419(m, c+472, c+476, Q, c+480)
	a = m.M
	b = m.StepsLeft
	fy = int64(*(*int32)(unsafe.Add(a, uint32(o)+36)))
	m.StepsLeft = b - 1
	bc = Fn24418(m, a3+fy, o)
	a = m.M
	b = m.StepsLeft
	if Q <= bc {
		e = o
		goto r
	}
	goto q
s:
	p = 0
	q = 33
	goto t
c:
	y = l0 + 24
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if c4 != 0 {
		goto I
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aw = base.B2i32(c5 != 0)
J:
	if aw != 0 {
		goto K
	}
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(c8)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = az
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dd = Fn3184(m, dc, c+408, 30)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 30 {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	dm = Fn3184(m, dl, c+344, 46)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 46 {
		goto N
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.StepsLeft = b - 1
	aD = Fn3184(m, dv, aC+16, z)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if du&8 != 0 {
		goto O
	}
	if z != aD {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	eb = Fn3184(m, ea, aL+16, aM)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == aM {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eg + aN
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ef + aN
	m.StepsLeft = b - 1
	eh = Fn4500(m, ed, 0, 9018922, c+128)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	d = 2
	goto b
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+422)) = av
	i = k
	goto c
H:
	m.StepsLeft = b - 1
	cO = Fn1412(m, f)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	cR = Fn3191(m, cQ)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1413(m, f)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	at = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	cV = Fn3193(m, cU, at, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	x = *(*int32)(unsafe.Add(a, uint32(cX)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+426)) = x
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	au = 0
	m.StepsLeft = b - 1
	cZ = Fn3193(m, cY, au, au)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	c3 = c2 | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(c3)
	k = at
	goto d
g:
	ao = int32(uint32(V) >> 1)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+430)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+426)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar == 0 {
		k = ao
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	cG = Fn3193(m, ar, cF, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != -1 {
		k = ao
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	as = 16
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cL + as
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = cK + as
	m.StepsLeft = b - 1
	cM = Fn4500(m, cI, 0, 9019382, c+336)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	d = 2
	goto b
u:
	bw = s & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(bw)
	j = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bx != 2 {
		i = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	by = *(*int32)(unsafe.Add(a, uint32(W)+180))
	if t == by {
		i = j
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(W)+184))
	if t == bz {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	bA = Fn3174(m, t, 3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = X
	i = j
	goto c
v:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH + Y
	m.StepsLeft = b - 1
	bJ = Fn4500(m, bF, 0, 9018575, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = 2
	goto b
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(Z == aa)|base.B2i32(aa == 0) != 0 {
		goto g
	}
	goto x
y:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bQ + u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bP + u
	m.StepsLeft = b - 1
	bR = Fn4500(m, bN, 0, 9019382, c+u)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = 2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+426)) = h
	k = 0
	goto d
A:
	ad = 8477573
	goto B
C:
	ae = 8675939
	goto D
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = 16
	ag = b1 + w
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ah = b3 + w
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if b4&w != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = ag
	m.StepsLeft = b - 1
	b7 = Fn4500(m, ai, 0, 9017490, c+256)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d = 2
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ag
	m.StepsLeft = b - 1
	b5 = Fn4500(m, ai, 0, 9017433, c+272)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d = 2
	goto b
F:
	m.StepsLeft = b - 1
	Fn1408(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = 16
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = ce + ak
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = cd + ak
	m.StepsLeft = b - 1
	cf = Fn4500(m, cb, 0, 9019301, c+288)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d = 2
	goto b
G:
	m.StepsLeft = b - 1
	Fn1408(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = 16
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = cp + am
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = co + am
	m.StepsLeft = b - 1
	cq = Fn4500(m, cm, 0, 9019382, c+304)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = 2
	goto b
I:
	aw = 1
	goto J
K:
	m.StepsLeft = b - 1
	Fn23175(m, y)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ax != 0 {
		goto R
	}
	ay = 0
S:
	*(*uint16)(unsafe.Add(a, uint32(c)+376)) = uint16(ay)
	goto L
R:
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = c7
	goto S
M:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = di + aA
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = dh + aA
	m.StepsLeft = b - 1
	dj = Fn4500(m, df, 0, 9017726, c+240)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d = 2
	goto b
N:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aB = 16
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dr + aB
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dq + aB
	m.StepsLeft = b - 1
	ds = Fn4500(m, do, 0, 9019023, c+224)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d = 2
	goto b
h:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ek = Fn3184(m, ej, c+390, 18)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 18 {
		goto T
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	et = Fn3184(m, es, c+390, 18)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 18 {
		goto U
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	aQ = 0
	if i|base.B2i32(A&2 == aQ) == aQ {
		goto V
	}
	fd = A & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(fd)
	if A&8 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aX == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY != 0 {
		goto W
	}
X:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fk + aZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fj + aZ
	m.StepsLeft = b - 1
	fl = Fn4500(m, fh, 0, 9019454, c+48)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	d = 2
	goto b
O:
	if z != aD {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dE = Fn3184(m, dD, 8976546, 1)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 1 {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	dN = Fn3184(m, dM, aG+16, aH)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != aH {
		goto aa
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	dW = Fn3184(m, dV, 8976546, 1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 1 {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aJ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d1 + aJ
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = d0 + aJ
	m.StepsLeft = b - 1
	d2 = Fn4500(m, dY, 0, 9018712, c+160)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d = 2
	goto b
Y:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dA + aE
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = dz + aE
	m.StepsLeft = b - 1
	dB = Fn4500(m, dx, 0, 9018818, c+208)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	d = 2
	goto b
Z:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = dJ + aF
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = dI + aF
	m.StepsLeft = b - 1
	dK = Fn4500(m, dG, 0, 9018818, c+192)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	d = 2
	goto b
aa:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = 16
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = dS + aI
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = dR + aI
	m.StepsLeft = b - 1
	dT = Fn4500(m, dP, 0, 9018712, c+176)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	d = 2
	goto b
P:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d7 + aK
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d6 + aK
	m.StepsLeft = b - 1
	d8 = Fn4500(m, d4, 0, 9019112, c+144)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	d = 2
	goto b
T:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ep + aO
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eo + aO
	m.StepsLeft = b - 1
	eq = Fn4500(m, em, 0, 9017638, c+112)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	d = 2
	goto b
U:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey + aP
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ex + aP
	m.StepsLeft = b - 1
	ez = Fn4500(m, ev, 0, 9017548, c+96)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	d = 2
	goto b
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	a0 = az + db + int32(uint32(c9)>>3)&1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == l {
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	fo = Fn3184(m, fn, C+16, a1)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == a1 {
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a2 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ft + a2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fs + a2
	m.StepsLeft = b - 1
	fu = Fn4500(m, fq, 0, 9019211, c+32)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	d = 2
	goto b
V:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aR != 0 {
		goto ab
	}
	aT = 2
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	eM = Fn23008(m, l0, eL, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM == -1 {
		d = aT
		goto b
	}
	aU = 0
	m.StepsLeft = b - 1
	eO = Fn22996(m, l0, aU, aU)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eQ = Fn22991(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	eU = Fn3200(m, eQ, eS, eT, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eZ + aV
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eY + aV
	m.StepsLeft = b - 1
	e0 = Fn4500(m, eW, 0, 9018514, c - -64)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	d = aT
	goto b
j:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e5 != 2 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)+180))
	if B == e6 {
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)+184))
	if B == e7 {
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	e9 = Fn3174(m, B, 3)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
f:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	fc = fb & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(fc)
	goto e
ac:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	e3 = Fn3174(m, e2, 3)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	goto j
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	eD = Fn3200(m, aR, eB, eC, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto ac
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = eI + aS
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eH + aS
	m.StepsLeft = b - 1
	eJ = Fn4500(m, eF, 0, 9018640, c+80)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	d = 2
	goto b
W:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ff = Fn3200(m, aY, fe, aX, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto e
	}
	goto X
i:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = fw + 1
	d = l
	goto b
}
func Fn23195(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aL, c, W, U, d, aM, X, aN, aO, aP, aQ, aR, aS, e, aT int32
	var Y, aU, aV, aW, aX, aY, aZ, f, a0, Z, a1, a2, a3, a4, a5, a6 int32
	var g, a7, aa, a8, a9, ba, bb, bc, bd, h, be, ab, bf, bg, bh, bi int32
	var bj, bk, i, bl, ac, bm, bn, bo, bp, bq, br, j, bs, ad, bt, bu int32
	var bv, bw, bx, by, k, bz, ae, bA, bB, bC, bD, bE, bF, l, bG, af int32
	var bH, bI, bJ, bK, bL, bM, n, bN, ag, bO, bP, bQ, bR, bS, bT, o int32
	var bU, ah, bV, bW, bX, bY, bZ, b0, p, b1, ai, b2, b3, b4, b5, b6 int32
	var b7, q, b8, aj, b9, ca, cb, cc, cd, ce, r, cf, ak, cg, ch, ci int32
	var cj, ck, cl, s, cm, al, cn, co, cp, cq, cr, cs, t, ct, am, cu int32
	var cv, cw, cx, cy, cz, u, cA, an, cB, cC, cD, cE, cF, cG, v, cH int32
	var ao, cI, cJ, cK, cL, cM, cN, w, cO, ap, cP, cQ, cR, cS, cT, cU int32
	var x, cV, aq, cW, cX, cY, cZ, c0, c1, y, c2, ar, c3, c4, c5, c6 int32
	var c7, c8, z, c9, as, da, db, dc, dd, de, df, A, dg, at, dh, di int32
	var dj, dk, dl, dm, B, dn, au, do, dp, dq, dr, ds, dt, C, du, av int32
	var dv, dw, dx, dy, dz, dA, D, dB, aw, dC, dD, dE, dF, dG, dH, E int32
	var dI, ax, dJ, dK, dL, dM, dN, dO, F, dP, ay, dQ, dR, dS, dT, dU int32
	var dV, G, dW, az, dX, dY, dZ, d0, d1, d2, H, d3, aA, d4, d5, d6 int32
	var d7, d8, d9, I, ea, aB, eb, ec, ed, ee, ef, eg, J, eh, aC, ei int32
	var ej, ek, el, em, en, K, eo, aD, ep, eq, er, es, et, eu, L, ev int32
	var aE, ew, ex, ey, ez, eA, eB, N, eC, aF, eD, eE, eF, eG, eH, eI int32
	var O, eJ, aG, eK, eL, eM, eN, eO, eP, P, eQ, aH, eR, eS, eT, eU int32
	var eV, eW, Q, eX, aI, eY, eZ, e0, e1, e2, e3, R, e4, aJ, e5, e6 int32
	var e7, e8, e9, fa, S, fb, aK, fc, fd, fe, ff, fg, fh, T, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx int64
	V = 0
	aL = m.G0
	c = aL - 16
	m.G0 = c
	base.MemoryFill(m, l0, V, int32(320))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+144)) = uint8(W)
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	d = l0 + 276
	m.StepsLeft = b - 1
	Fn4559(m, d, V, 15003, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	X = Fn4598(m, d, 8487802, 4, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Y = Fn4598(m, d, 8807505, 1, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Z = Fn4598(m, d, 8805683, 2, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aa = Fn4598(m, d, 8560943, 3, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ab = Fn4598(m, d, 8980975, 3, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ab != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ac = Fn4598(m, d, 8741451, 3, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ac != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ad = Fn4598(m, d, 8643998, 1, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ad != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ae = Fn4598(m, d, 8644715, 3, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if ae != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	af = Fn4598(m, d, 8644744, 3, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if af != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ag = Fn4598(m, d, 8420598, 3, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if ag != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ah = Fn4598(m, d, 8741480, 3, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if ah != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ai = Fn4598(m, d, 8563134, 3, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ai != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aj = Fn4598(m, d, 8802822, 3, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aj != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ak = Fn4598(m, d, 8632365, 3, c)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if ak != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	al = Fn4598(m, d, 8561624, 3, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if al != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	am = Fn4598(m, d, 8479259, 3, c)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if am != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	an = Fn4598(m, d, 8660865, 3, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if an != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ao = Fn4598(m, d, 8611023, 3, c)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if ao != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ap = Fn4598(m, d, 8619981, 4, c)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if ap != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aq = Fn4598(m, d, 8495434, 5, c)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if aq != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ar = Fn4598(m, d, 8571320, 3, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if ar != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	as = Fn4598(m, d, 8695885, 3, c)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if as != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	at = Fn4598(m, d, 8644433, 3, c)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if at != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	au = Fn4598(m, d, 8657905, 4, c)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if au != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	av = Fn4598(m, d, 8496563, 2, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if av != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aw = Fn4598(m, d, 8634750, 4, c)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if aw != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ax = Fn4598(m, d, 8752173, 3, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if ax != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ay = Fn4598(m, d, 8742945, 3, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if ay != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	az = Fn4598(m, d, 8417265, 3, c)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if az != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aA = Fn4598(m, d, 8950150, 3, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if aA != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aB = Fn4598(m, d, 8644429, 3, c)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if aB != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aC = Fn4598(m, d, 8657888, 4, c)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aC != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aD = Fn4598(m, d, 8661419, 3, c)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if aD != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aE = Fn4598(m, d, 8644787, 3, c)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if aE != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aF = Fn4598(m, d, 8659007, 3, c)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if aF != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aG = Fn4598(m, d, 8660783, 3, c)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if aG != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aH = Fn4598(m, d, 8661102, 4, c)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if aH != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aI = Fn4598(m, d, 8418032, 3, c)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if aI != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aJ = Fn4598(m, d, 8615702, 3, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if aJ != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aK = Fn4598(m, d, 8619858, 3, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if aK != 0 {
		goto aB
	}
aC:
	fj = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fj
	fr = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, _consts[80])) = fr
	fs = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, _consts[82])) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, _consts[84])) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[86])) = fu
	fv = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[88])) = fv
	fw = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, _consts[90])) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[92])) = fx
	fk = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[94])) = fk
	fl = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[96])) = fl
	fm = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = fm
	fn = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fn
	fo = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[102])) = fo
	fp = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[104])) = fp
	fq = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[106])) = fq
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if aO&128 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	aR = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = aR
aE:
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(e))) = 8619961
	goto c
aD:
	m.StepsLeft = b - 1
	aP = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = aP
	goto aE
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if aV&128 != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	aY = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = aY
aG:
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = 8597857
	goto e
aF:
	m.StepsLeft = b - 1
	aW = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = aW
	goto aG
f:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if a2&128 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	a5 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = a5
aI:
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = 8597857
	goto g
aH:
	m.StepsLeft = b - 1
	a3 = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = a3
	goto aI
h:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if a9&128 != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	bc = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = bc
aK:
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = 8597857
	goto i
aJ:
	m.StepsLeft = b - 1
	ba = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = ba
	goto aK
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bg&128 != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	bj = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = bj
aM:
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = 8597857
	goto k
aL:
	m.StepsLeft = b - 1
	bh = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	i = bh
	goto aM
l:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bn&128 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	bq = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = bq
aO:
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	bs = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 8597857
	goto m
aN:
	m.StepsLeft = b - 1
	bo = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	j = bo
	goto aO
n:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bu&128 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	bx = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	k = bx
aQ:
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(k))) = 8597857
	goto o
aP:
	m.StepsLeft = b - 1
	bv = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = bv
	goto aQ
p:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bB&128 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	bE = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	l = bE
aS:
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l))) = 8597857
	goto q
aR:
	m.StepsLeft = b - 1
	bC = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	l = bC
	goto aS
r:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bI&128 != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	bL = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	n = bL
aU:
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	bN = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(n))) = 8597857
	goto s
aT:
	m.StepsLeft = b - 1
	bJ = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	n = bJ
	goto aU
t:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bP&128 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	bS = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = bS
aW:
	*(*int32)(unsafe.Add(a, uint32(ag))) = o
	bU = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(o))) = 8597857
	goto u
aV:
	m.StepsLeft = b - 1
	bQ = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	o = bQ
	goto aW
v:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bW&128 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	bZ = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	p = bZ
aY:
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(p))) = 8597857
	goto w
aX:
	m.StepsLeft = b - 1
	bX = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = bX
	goto aY
x:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if b3&128 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	b6 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	q = b6
a0:
	*(*int32)(unsafe.Add(a, uint32(ai))) = q
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = 9076941
	goto y
aZ:
	m.StepsLeft = b - 1
	b4 = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	q = b4
	goto a0
z:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ca&128 != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	cd = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	r = cd
a2:
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 9076941
	goto A
a1:
	m.StepsLeft = b - 1
	cb = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	r = cb
	goto a2
B:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ch&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	ck = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	s = ck
a4:
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	cm = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(s))) = 8632359
	goto C
a3:
	m.StepsLeft = b - 1
	ci = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	s = ci
	goto a4
D:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if co&128 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	cr = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	t = cr
a6:
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	ct = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(t))) = 8561613
	goto E
a5:
	m.StepsLeft = b - 1
	cp = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	t = cp
	goto a6
F:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cv&128 != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	cy = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	u = cy
a8:
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(u))) = 8479254
	goto G
a7:
	m.StepsLeft = b - 1
	cw = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	u = cw
	goto a8
H:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cC&128 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	cF = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	v = cF
ba:
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	cH = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(v))) = 8660854
	goto I
a9:
	m.StepsLeft = b - 1
	cD = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	v = cD
	goto ba
J:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cJ&128 != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	cM = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	w = cM
bc:
	*(*int32)(unsafe.Add(a, uint32(ao))) = w
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(w))) = 8619961
	goto K
bb:
	m.StepsLeft = b - 1
	cK = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	w = cK
	goto bc
L:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cQ&128 != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	cT = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	x = cT
be:
	*(*int32)(unsafe.Add(a, uint32(ap))) = x
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(x))) = 8619961
	goto M
bd:
	m.StepsLeft = b - 1
	cR = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	x = cR
	goto be
N:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cX&128 != 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	c0 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	y = c0
bg:
	*(*int32)(unsafe.Add(a, uint32(aq))) = y
	c2 = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(y))) = 8619961
	goto O
bf:
	m.StepsLeft = b - 1
	cY = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	y = cY
	goto bg
P:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if c4&128 != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	c7 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	z = c7
bi:
	*(*int32)(unsafe.Add(a, uint32(ar))) = z
	c9 = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(z))) = 8571312
	goto Q
bh:
	m.StepsLeft = b - 1
	c5 = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	z = c5
	goto bi
R:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if db&128 != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	de = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	A = de
bk:
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	dg = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(A))) = 8657893
	goto S
bj:
	m.StepsLeft = b - 1
	dc = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	A = dc
	goto bk
T:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if di&128 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	dl = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	B = dl
bm:
	*(*int32)(unsafe.Add(a, uint32(at))) = B
	dn = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(dn)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(B))) = 8657893
	goto U
bl:
	m.StepsLeft = b - 1
	dj = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	B = dj
	goto bm
V:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dp&128 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	ds = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	C = ds
bo:
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(C))) = 8657893
	goto W
bn:
	m.StepsLeft = b - 1
	dq = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	C = dq
	goto bo
X:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dw&128 != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	dz = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	D = dz
bq:
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	dB = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(D))) = 8435217
	goto Y
bp:
	m.StepsLeft = b - 1
	dx = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	D = dx
	goto bq
Z:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dD&128 != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	dG = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	E = dG
bs:
	*(*int32)(unsafe.Add(a, uint32(aw))) = E
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(E))) = 8634744
	goto aa
br:
	m.StepsLeft = b - 1
	dE = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	E = dE
	goto bs
ab:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dK&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	dN = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	F = dN
bu:
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	dP = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(F))) = 8634744
	goto ac
bt:
	m.StepsLeft = b - 1
	dL = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	F = dL
	goto bu
ad:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dR&128 != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	dU = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	G = dU
bw:
	*(*int32)(unsafe.Add(a, uint32(ay))) = G
	dW = 2
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(G))) = 8742914
	goto ae
bv:
	m.StepsLeft = b - 1
	dS = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	G = dS
	goto bw
af:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dY&128 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	d1 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	H = d1
by:
	*(*int32)(unsafe.Add(a, uint32(az))) = H
	d3 = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(d3)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(H))) = 8698358
	goto ag
bx:
	m.StepsLeft = b - 1
	dZ = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	H = dZ
	goto by
ah:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if d5&128 != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	d8 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	I = d8
bA:
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	ea = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(ea)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(I))) = 8950144
	goto ai
bz:
	m.StepsLeft = b - 1
	d6 = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	I = d6
	goto bA
aj:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ec&128 != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	ef = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	J = ef
bC:
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(J))) = 8657882
	goto ak
bB:
	m.StepsLeft = b - 1
	ed = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	J = ed
	goto bC
al:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ej&128 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	em = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	K = em
bE:
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	eo = 2
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(K))) = 8657882
	goto am
bD:
	m.StepsLeft = b - 1
	ek = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	K = ek
	goto bE
an:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eq&128 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	et = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	L = et
bG:
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	ev = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(L))) = 8661407
	goto ao
bF:
	m.StepsLeft = b - 1
	er = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	L = er
	goto bG
ap:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ex&128 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	eA = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	N = eA
bI:
	*(*int32)(unsafe.Add(a, uint32(aE))) = N
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(eC)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(N))) = 8644776
	goto aq
bH:
	m.StepsLeft = b - 1
	ey = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	N = ey
	goto bI
ar:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eE&128 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eH = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	O = eH
bK:
	*(*int32)(unsafe.Add(a, uint32(aF))) = O
	eJ = 2
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(O))) = 8639793
	goto as
bJ:
	m.StepsLeft = b - 1
	eF = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	O = eF
	goto bK
at:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eL&128 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	eO = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	P = eO
bM:
	*(*int32)(unsafe.Add(a, uint32(aG))) = P
	eQ = 2
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(P))) = 8661090
	goto au
bL:
	m.StepsLeft = b - 1
	eM = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	P = eM
	goto bM
av:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eS&128 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eV = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Q = eV
bO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(Q))) = 8661090
	goto aw
bN:
	m.StepsLeft = b - 1
	eT = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Q = eT
	goto bO
ax:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eZ&128 != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	e2 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	R = e2
bQ:
	*(*int32)(unsafe.Add(a, uint32(aI))) = R
	e4 = 2
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(R))) = 8418026
	goto ay
bP:
	m.StepsLeft = b - 1
	e0 = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	R = e0
	goto bQ
az:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if e6&128 != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	e9 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	S = e9
bS:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S
	fb = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(S))) = 8615691
	goto aA
bR:
	m.StepsLeft = b - 1
	e7 = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	S = e7
	goto bS
aB:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if fd&128 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	fg = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	T = fg
bU:
	*(*int32)(unsafe.Add(a, uint32(aK))) = T
	fi = 2
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(T))) = 8619792
	goto aC
bT:
	m.StepsLeft = b - 1
	fe = Fn4984(m, 12)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	T = fe
	goto bU
}
func Fn23212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dM, c, dN, dO, k, y, bi, z, dP, A, dQ, dR, bj, dS, bk, bl int32
	var bm, dT, bn, l, B, bo, C, dU, D, dV, dW, bp, dX, bq, br, bs int32
	var bt, dY, E, dZ, F, d0, d1, n, G, bu, H, d2, I, d3, d4, bv int32
	var d5, bw, bx, by, d6, bz, o, J, bA, K, d7, L, d8, d9, bB, ea int32
	var bC, bD, bE, bF, eb, N, ec, O, ed, p, ee, ef, eg, q, P, eh int32
	var ei, r, Q, bG, R, ej, S, ek, el, bH, em, bI, bJ, bK, en, eo int32
	var ep, bL, T, s, U, bM, V, eq, W, er, es, bN, et, bO, bP, bQ int32
	var eu, X, ev, i, Y, bR, Z, ew, aa, ex, ey, bS, ez, bT, bU, bV int32
	var bW, eA, eB, ab, bX, ac, eC, ad, eD, eE, bY, eF, bZ, b0, b1, b2 int32
	var eG, eH, eI, b3, eJ, eK, t, b4, eL, ae, eM, b5, eN, eO, b6, b7 int32
	var eP, eQ, b8, b9, eR, eS, eT, af, ca, ag, eU, ah, eV, eW, cb, eX int32
	var cc, cd, ce, cf, eY, eZ, e0, ai, cg, aj, e1, ak, e2, e3, ch, e4 int32
	var ci, cj, ck, e5, e6, cl, al, cm, am, e7, an, e8, e9, cn, fa, co int32
	var cp, cq, cr, fb, fc, fd, ao, ap, cs, aq, fe, ar, ff, fg, ct, fh int32
	var cu, cv, cw, cx, fi, fj, fk, fl, cy, as, cz, at, fm, au, fn, fo int32
	var cA, fp, cB, cC, cD, cE, fq, fr, fs, ft, cF, d, fu, cG, av, fv int32
	var aw, fw, fx, cH, fy, cI, cJ, cK, cL, fz, fA, cM, ax, fB, ay, fC int32
	var fD, cN, fE, cO, cP, cQ, cR, az, fF, aA, fG, fH, cS, fI, cT, cU int32
	var cV, cW, fJ, cX, aB, fK, aC, fL, fM, cY, fN, cZ, c0, c1, aD, fO int32
	var u, fP, aE, c2, aF, fQ, aG, fR, fS, c3, fT, c4, c5, c6, c7, fU int32
	var fV, aH, c8, aI, fW, aJ, fX, fY, c9, fZ, da, db, dc, dd, f0, de int32
	var f1, f2, aK, f3, aL, f4, aM, f5, f6, f7, aN, df, f8, f9, dg, v int32
	var aO, dh, aP, ga, aQ, gb, gc, di, gd, dj, dk, dl, dm, ge, aR, dn int32
	var aS, gf, aT, gg, gh, do, gi, dp, dq, dr, ds, gj, gk, gl, gm, gn int32
	var gp, gq, aU, gr, gs, gt, e, gu, gv, gw, aV, gx, gy, w, dt, aW int32
	var aX, gz, aY, gA, aZ, gB, gC, gD, a0, du, gE, gF, gG, gH, dv, a1 int32
	var a2, a3, x, gI, gJ, gK, dw, a4, gL, gM, f, dx, a5, dy, gN, gO int32
	var dz, gP, a6, gQ, a7, gR, a8, gS, gT, gU, a9, dA, gV, gW, gX, j int32
	var ba, gY, gZ, g0, g1, bb, g2, bc, g3, bd, g4, g5, g6, be, dB, g7 int32
	var g8, g, g9, ha, dC, hb, hc, hd, he, dD, hf, dE, hg, h, hh, hi int32
	var dF, hj, dG, hk, bf, dH, bg, hl, bh, hm, hn, dI, ho, dJ, dK, dL int32
	var hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dQ, dV, d3, d8, ee, ek, er, ev, ex, eD, eV, e2, e8, ff, fn, fw
	_, _, _, _, _, _, _, _, _, _, _, _ = fC, fG, fL, fR, fX, f5, gb, gg, gB, gS, g4, hm
	dM = m.G0
	c = dM - 224
	m.G0 = c
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch dN - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
e:
	m.StepsLeft = b - 1
	r = Fn24556(m, l3)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto p
	}
	S = r
q:
	m.StepsLeft = b - 1
	ek = Fn5067(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = S
	bJ = bH
	bK = em
r:
	if r != 0 {
		goto s
	}
t:
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = bI
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if eo&64 == 0 {
		goto u
	}
	T = 9030905
v:
	m.StepsLeft = b - 1
	s = Fn24556(m, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto w
	}
	W = s
x:
	m.StepsLeft = b - 1
	er = Fn5067(m, l0, W, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = W
	bP = bN
	bQ = et
y:
	if s != 0 {
		goto z
	}
A:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = bO
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ev = base.B2i32(X == 2)
	if X == 2 {
		goto B
	}
	i = 9
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != 0 {
		goto D
	}
	aa = i
E:
	m.StepsLeft = b - 1
	ex = Fn5067(m, l0, aa, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = aa
	bU = bS
	bV = ez
F:
	if i != 0 {
		goto G
	}
H:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = bT
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if eB&8 != 0 {
		goto I
	}
J:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eI != 1 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if b3 == 0 {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = eJ
	m.StepsLeft = b - 1
	Fn5070(m, l0, 8517125, c+208)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
i:
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t == 0 {
		goto b
	}
	if l2 != t {
		goto K
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b4 == 0 {
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ae = Fn4557(m, b4+44, eL)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b5 == eN {
		goto b
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if eO&4 != 0 {
		goto b
	}
	b6 = b5
	b7 = 8839690
L:
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = eP
	m.StepsLeft = b - 1
	Fn5070(m, l0, b7, c+192)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b8 == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 == 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eR
	m.StepsLeft = b - 1
	Fn5070(m, l0, 8841241, c+176)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
j:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if eT&32 != 0 {
		goto M
	}
N:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = cg + 2
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(e1) {
		ci = ai
		cj = aj
		ck = cg
		goto P
	}
	ak = aj
Q:
	m.StepsLeft = b - 1
	e2 = Fn5067(m, l0, ak, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ch
	cj = ak
	ck = e4
P:
	e5 = 8254
	*(*uint16)(unsafe.Add(a, uint32(ci+ck)+16)) = uint16(e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = cj
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cl&64 != 0 {
		goto R
	}
	ao = cl
S:
	if ao&32 != 0 {
		goto T
	}
	cy = ao
U:
	if cy&16 != 0 {
		goto V
	}
W:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ft != 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = c8 + 9
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fW) {
		da = aI
		db = aH
		dc = c8
		goto Z
	}
	aJ = aI
aa:
	m.StepsLeft = b - 1
	fX = Fn5067(m, l0, aJ, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = aJ
	db = c9
	dc = fZ
Z:
	dd = db + dc
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(dd)+24)) = uint8(f0)
	hx = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = hx
	de = da
ab:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = de
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if f2&16 != 0 {
		goto ac
	}
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO != 0 {
		goto ae
	}
	aQ = v
af:
	m.StepsLeft = b - 1
	gb = Fn5067(m, l0, aQ, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = aQ
	dk = di
	dl = gd
ag:
	if v != 0 {
		goto ah
	}
ai:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = dj
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR == 0 {
		goto aj
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = dn + 5
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(gf) {
		dp = aR
		dq = aS
		dr = dn
		goto ak
	}
	aT = aS
al:
	m.StepsLeft = b - 1
	gg = Fn5067(m, l0, aT, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	gi = *(*int32)(unsafe.Add(a, uint32(do)+12))
	dp = do
	dq = aT
	dr = gi
ak:
	ds = dp + dr
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	*(*uint8)(unsafe.Add(a, uint32(ds)+20)) = uint8(gj)
	gk = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = dq
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gm == 2 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 0
	m.StepsLeft = b - 1
	Fn5070(m, c+216, 9034898, c+144)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aU != 0 {
		goto ao
	}
	e = 0
ap:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if gu&64 == 0 {
		f = e
		goto c
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gv != 2 {
		f = e
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if gw == 0 {
		f = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if aV&1 != 0 {
		goto aq
	}
	w = aV
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if dt == 0 {
		f = e
		goto c
	}
	aW = e + 16
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX == 0 {
		goto as
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = gz + 1
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(gA) {
		a0 = aY
		du = aX
		goto at
	}
	aZ = aY
au:
	m.StepsLeft = b - 1
	gB = Fn5067(m, l0, aZ, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = aZ
	du = gD
at:
	gE = 10
	*(*uint8)(unsafe.Add(a, uint32(a0+du+15))) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aW
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9036765, c+128)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a1 = gH * 24
	a2 = dv
	a3 = dv + 20
	x = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aW
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9035083, c+96)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+216))
	f = gM
c:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dx == 0 {
		g = f
		goto k
	}
	a5 = f + 16
	dy = 1
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dz = gN + int32(uint32(gO)>>14)&dy
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a6 != 0 {
		goto ax
	}
	a8 = dy
ay:
	m.StepsLeft = b - 1
	gS = Fn5067(m, l0, a8, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = a8
	dA = gU
az:
	gV = 10
	*(*uint8)(unsafe.Add(a, uint32(a9+dA+15))) = uint8(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a5
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9036717, c+80)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	j = 0
	ba = dx
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == dz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a5
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9034898, c - -64)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23213(m, l0, l1, ba, j, base.B2i32(uint32(j) < uint32(gP)))
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bb == 0 {
		goto aC
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = g2 + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bc) < uint32(g3) {
		be = bc
		dB = bb
		goto aD
	}
	bd = bc
aE:
	m.StepsLeft = b - 1
	g4 = Fn5067(m, l0, bd, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = bd
	dB = g6
aD:
	g7 = 10
	*(*uint8)(unsafe.Add(a, uint32(be+dB+15))) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g8)+12)) = be
	j = j + 1
	ba = ba + 20
	goto aA
f:
	eh = 10
	*(*uint8)(unsafe.Add(a, uint32(q+P+15))) = uint8(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = q
	goto e
g:
	m.StepsLeft = b - 1
	ee = Fn5067(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p
	P = eg
	goto f
l:
	p = 1
	goto g
n:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn24556(m, l3)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto aF
	}
	I = n
aG:
	m.StepsLeft = b - 1
	d3 = Fn5067(m, l0, I, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = I
	bx = bv
	by = d5
aH:
	if n != 0 {
		goto aI
	}
aJ:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = bw
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto aK
	}
	L = o
aL:
	m.StepsLeft = b - 1
	d8 = Fn5067(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = L
	bD = bB
	bE = ea
aM:
	if o != 0 {
		goto aN
	}
aO:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = bC
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ec + 1
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(ed) {
		q = O
		P = N
		goto f
	}
	p = O
	goto g
o:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if dO == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn24556(m, l3)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto aP
	}
	A = k
aQ:
	m.StepsLeft = b - 1
	dQ = Fn5067(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = A
	bl = bj
	bm = dS
aR:
	if k != 0 {
		goto aS
	}
aT:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	l = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto aU
	}
	D = l
aV:
	m.StepsLeft = b - 1
	dV = Fn5067(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = D
	br = bp
	bs = dX
aW:
	if l != 0 {
		goto aX
	}
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = bq
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = dZ + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d0) <= uint32(F) {
		p = F
		goto g
	}
	q = F
	P = E
	goto f
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bi + k
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(dP) {
		bk = z
		bl = y
		bm = bi
		goto aR
	}
	A = z
	goto aQ
a:
	m.StepsLeft = b
	return
aS:
	base.MemoryCopy(m, bl+bm+16, l3, k)
	goto aT
aU:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bo + l
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(dU) {
		bq = C
		br = B
		bs = bo
		goto aW
	}
	D = C
	goto aV
aX:
	bt = 16
	base.MemoryCopy(m, br+bs+bt, bn+bt, l)
	goto aY
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bu + n
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(d2) {
		bw = H
		bx = G
		by = bu
		goto aH
	}
	I = H
	goto aG
aI:
	base.MemoryCopy(m, bx+by+16, l3, n)
	goto aJ
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bA + o
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(d7) {
		bC = K
		bD = J
		bE = bA
		goto aM
	}
	L = K
	goto aL
aN:
	bF = 16
	base.MemoryCopy(m, bD+bE+bF, bz+bF, o)
	goto aO
p:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bG + r
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(ej) {
		bI = R
		bJ = Q
		bK = bG
		goto r
	}
	S = R
	goto q
s:
	base.MemoryCopy(m, bJ+bK+16, l3, r)
	goto t
u:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ep != 0 {
		goto aZ
	}
	bL = 9030867
a0:
	T = bL
	goto v
aZ:
	bL = 9030916
	goto a0
w:
	bM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = bM + s
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(eq) {
		bO = V
		bP = U
		bQ = bM
		goto y
	}
	W = V
	goto x
z:
	base.MemoryCopy(m, bP+bQ+16, T, s)
	goto A
B:
	i = 5
	goto C
D:
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = bR + i
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ew) {
		bT = Z
		bU = Y
		bV = bR
		goto F
	}
	aa = Z
	goto E
G:
	if X == 2 {
		goto a1
	}
	bW = 8625806
a2:
	base.MemoryCopy(m, bU+bV+16, bW, i)
	goto H
a1:
	bW = 8545700
	goto a2
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto a3
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = bX + 12
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ac) < uint32(eC) {
		bZ = ab
		b0 = ac
		b1 = bX
		goto a4
	}
	ad = ac
a5:
	m.StepsLeft = b - 1
	eD = Fn5067(m, l0, ad, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = bY
	b0 = ad
	b1 = eF
a4:
	b2 = bZ + b1
	eG = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = eG
	hs = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = hs
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = b0
	goto J
a3:
	ad = 12
	goto a5
K:
	b6 = t
	b7 = 8838888
	goto L
M:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto a6
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = ca + 6
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(eU) {
		cc = af
		cd = ag
		ce = ca
		goto a7
	}
	ah = ag
a8:
	m.StepsLeft = b - 1
	eV = Fn5067(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = cb
	cd = ah
	ce = eX
a7:
	cf = cc + ce
	eY = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(cf)+20)) = uint16(eY)
	eZ = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = cd
	goto N
a6:
	ah = 6
	goto a8
O:
	ak = 2
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 0 {
		goto a9
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = cm + 9
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(e7) {
		co = al
		cp = am
		cq = cm
		goto ba
	}
	an = am
bb:
	m.StepsLeft = b - 1
	e8 = Fn5067(m, l0, an, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	fa = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	co = cn
	cp = an
	cq = fa
ba:
	cr = co + cq
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	*(*uint8)(unsafe.Add(a, uint32(cr)+24)) = uint8(fb)
	ht = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(cr)+16)) = ht
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = cp
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = fd
	goto S
a9:
	an = 9
	goto bb
T:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = cs + 6
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(fe) {
		cu = ap
		cv = aq
		cw = cs
		goto bd
	}
	ar = aq
be:
	m.StepsLeft = b - 1
	ff = Fn5067(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = ct
	cv = ar
	cw = fh
bd:
	cx = cu + cw
	fi = int32(*(*uint16)(unsafe.Add(a, _consts[117])))
	*(*uint16)(unsafe.Add(a, uint32(cx)+20)) = uint16(fi)
	fj = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = cv
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = fl
	goto U
bc:
	ar = 6
	goto be
V:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 0 {
		goto bf
	}
	cz = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cz + 7
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(fm) {
		cB = as
		cC = at
		cD = cz
		goto bg
	}
	au = at
bh:
	m.StepsLeft = b - 1
	fn = Fn5067(m, l0, au, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = cA
	cC = au
	cD = fp
bg:
	cE = cB + cD
	fq = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(cE)+19)) = fq
	fr = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = cC
	goto W
bf:
	au = 7
	goto bh
X:
	cF = 7
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch fu&cF - 1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	case 3:
		goto bk
	}
	if d == 0 {
		goto bl
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = cX + 19
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fK) {
		cZ = d
		c0 = aB
		c1 = cX
		goto bm
	}
	aC = aB
bn:
	m.StepsLeft = b - 1
	fL = Fn5067(m, l0, aC, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	fN = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = cY
	c0 = aC
	c1 = fN
bm:
	aD = cZ + c1
	fO = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(aD)+31)) = fO
	hv = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = hw
	u = c0
h:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto bo
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = c2 + 7
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fQ) {
		c4 = aF
		c5 = aE
		c6 = c2
		goto bp
	}
	aG = aF
bq:
	m.StepsLeft = b - 1
	fR = Fn5067(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fT = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = aG
	c5 = c3
	c6 = fT
bp:
	c7 = c5 + c6
	fU = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(c7)+19)) = fU
	fV = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = fV
	de = c4
	goto ab
bj:
	if d == 0 {
		goto br
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = cR + 10
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(az) < uint32(fF) {
		cT = d
		cU = az
		cV = cR
		goto bs
	}
	aA = az
bt:
	m.StepsLeft = b - 1
	fG = Fn5067(m, l0, aA, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = cS
	cU = aA
	cV = fI
bs:
	cW = cT + cV
	fJ = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	*(*uint16)(unsafe.Add(a, uint32(cW)+24)) = uint16(fJ)
	hu = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(cW)+16)) = hu
	u = cU
	goto h
bk:
	if d == 0 {
		goto bu
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = cM + 8
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ax) < uint32(fB) {
		cO = d
		cP = ax
		cQ = cM
		goto bv
	}
	ay = ax
bw:
	m.StepsLeft = b - 1
	fC = Fn5067(m, l0, ay, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = cN
	cP = ay
	cQ = fE
bv:
	*(*int64)(unsafe.Add(a, uint32(cO+cQ)+16)) = 2334399943808742000
	u = cP
	goto h
bi:
	if d != 0 {
		goto bx
	}
	aw = cF
by:
	m.StepsLeft = b - 1
	fw = Fn5067(m, l0, aw, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fy = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = cH
	cJ = aw
	cK = fy
bz:
	cL = cI + cK
	fz = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(cL)+19)) = fz
	fA = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = fA
	u = cJ
	goto h
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = cG + 7
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fv) {
		cI = d
		cJ = av
		cK = cG
		goto bz
	}
	aw = av
	goto by
bu:
	ay = 8
	goto bw
br:
	aA = 10
	goto bt
bl:
	aC = 19
	goto bn
bo:
	aG = 7
	goto bq
Y:
	aJ = 9
	goto aa
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto bA
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = f3 + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aL) < uint32(f4) {
		aN = aL
		df = aK
		goto bB
	}
	aM = aL
bC:
	m.StepsLeft = b - 1
	f5 = Fn5067(m, l0, aM, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = aM
	df = f7
bB:
	f8 = 38
	*(*uint8)(unsafe.Add(a, uint32(aN+df+15))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = aN
	goto ad
bA:
	aM = 1
	goto bC
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = dh + v
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(ga) {
		dj = aP
		dk = aO
		dl = dh
		goto ag
	}
	aQ = aP
	goto af
ah:
	dm = 16
	base.MemoryCopy(m, dk+dl+dm, dg+dm, v)
	goto ai
aj:
	aT = 5
	goto al
am:
	hy = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = gn
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = hy
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9039014, c+160)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto an
ao:
	gr = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+gr)+16)) = uint8(gs)
	gt = *(*int32)(unsafe.Add(a, uint32(c)+216))
	e = gt
	goto ap
aq:
	gx = *(*int32)(unsafe.Add(a, _consts[8]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+aV)))
	w = gy
	goto ar
as:
	aZ = 1
	goto au
aw:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if gI != 0 {
		goto bD
	}
	dw = x
bE:
	a4 = 24
	a1 = a1 - a4
	a2 = a2 + a4
	a3 = a3 + a4
	x = dw
	goto av
bD:
	gJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = x
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9058747, c+112)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dw = x + 1
	goto bE
k:
	if g != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if hc&32 != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9035083, c)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	m.G0 = c + 224
	m.StepsLeft = b
	return
ax:
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = gQ + 1
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a7) < uint32(gR) {
		a9 = a7
		dA = a6
		goto az
	}
	a8 = a7
	goto ay
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a5
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9035083, c+48)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+216))
	g = gZ
	goto k
aC:
	bd = 1
	goto aE
bF:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if g9&64 != 0 {
		goto m
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	dC = ha - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4986(m, g)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	goto bG
bH:
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	he = *(*int32)(unsafe.Add(a, uint32(hd-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	if he&536870912 != 0 {
		goto bJ
	}
	dD = 8572722
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dD
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9030855, c+32)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hg = *(*int32)(unsafe.Add(a, uint32(dE-12)))
	if hg&33554431 == 0 {
		goto d
	}
	hz = *(*int64)(unsafe.Add(a, uint32(dE-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hz
	m.StepsLeft = b - 1
	h = Fn4821(m, c+24)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9031044, c+16)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dF&64 != 0 {
		goto d
	}
	hj = *(*int32)(unsafe.Add(a, uint32(h)))
	dG = hj - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto d
	}
	if dF&128 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn4986(m, h)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf == 0 {
		goto bM
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = dH + 2
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(hl) {
		dJ = bf
		dK = bg
		dL = dH
		goto bN
	}
	bh = bg
bO:
	m.StepsLeft = b - 1
	hm = Fn5067(m, l0, bh, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ho = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	dJ = dI
	dK = bh
	dL = ho
bN:
	hp = 2653
	*(*uint16)(unsafe.Add(a, uint32(dJ+dL)+16)) = uint16(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = dK
	goto bI
bJ:
	dD = 8572638
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn24569(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
bM:
	bh = 2
	goto bO
}
func Fn24111(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bZ, eE, eF, eG, ae, eH, aD, I, b0, eI, b1, b2, b3, eJ, b4 int32
	var x, eK, eL, eM, b5, y, aE, eN, J, b6, eO, eP, b7, eQ, eR, b8 int32
	var aF, b9, ca, eS, eT, cb, aG, cc, eU, eV, aH, t, af, eW, cd, ag int32
	var ce, cf, cg, eX, ah, g, eY, eZ, ai, e0, e1, e2, e3, aI, ch, e4 int32
	var e5, ci, e6, cj, ck, e7, e8, cl, e9, cm, aJ, z, fa, aK, fb, aL int32
	var fc, aj, cn, K, aM, fd, fe, co, ff, aN, aO, cp, L, cq, cr, fg int32
	var fh, cs, ct, r, cu, fi, fj, fk, cv, fl, fm, fn, fo, aP, e, aQ int32
	var cw, j, cx, cy, fp, fq, fr, cz, fs, ft, fu, fv, aR, fw, A, h int32
	var f, ak, fx, cA, fy, fz, al, aS, d, B, fA, aT, am, cB, l, fB int32
	var fC, fD, an, fE, aU, fF, fG, fH, aV, fI, fJ, fK, fL, i, aW, aX int32
	var fM, fN, fO, u, fP, aY, fQ, fR, cC, cD, fS, fT, cE, cF, aZ, fU int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, cG, cH, f7, f8 int32
	var cI, f9, ao, ap, a0, ga, gb, gc, gd, ge, gf, gg, gh, aq, gi, cJ int32
	var a1, gj, gk, gl, gm, cK, gn, gp, gq, o, gr, gs, N, cL, cM, gt int32
	var gu, cN, gv, a2, gw, a3, gx, gy, cO, cP, gz, cQ, gA, gB, gC, gD int32
	var O, cR, cS, gE, gF, cT, a4, cU, a5, cV, cW, v, cX, gG, a6, c int32
	var a7, cY, cZ, gH, gI, c0, gJ, gK, c1, gL, gM, gN, c2, c3, gO, gP int32
	var gQ, gR, c4, c5, gS, gT, gU, c6, gV, gW, c7, gX, gY, c8, gZ, g0 int32
	var c9, g1, g2, da, g3, g4, db, dc, g5, g6, dd, g7, g8, de, g9, ha int32
	var df, dg, hb, hc, dh, di, hd, he, dj, hf, hg, dk, ar, hh, hi, dl int32
	var dm, hj, hk, hl, dn, do, hm, dp, hn, ho, dq, dr, hp, hq, ds, hr int32
	var dt, P, hs, du, ht, a8, dv, hu, hv, dw, dx, hw, hx, a9, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, ba, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, bb, n, hS, bc, hT, bd, dy, be, hU, hV, hW, dz, C int32
	var Q, dA, dB, hX, hY, dC, hZ, h0, h1, h2, h3, h4, bf, h5, h6, dD int32
	var h7, p, h8, bg, dE, h9, ia, ib, ic, dF, id, ie, R, ig, ih, ii int32
	var ij, S, dG, dH, ik, il, dI, im, bh, bi int32
	var bj, as, dJ, dK, dL, at, T, dM, w, dN, U, D, dO, au, dP, dQ int64
	var E, in, bk, bl, dR, av, k, io, aw, dS, dT, V, bm, ax, bn, dU int64
	var dV, W, bo, bp, dW, dX, ay, az, bq, X, br, bs, bt, dY, dZ, bu int64
	var Y, Z, d0, d1, F, ip, d2, iq, ir, d3, d4, s, bv, bw, is, it int64
	var d5, bx, by, aA, iu, aa, iv, d6, d7, d8, ab, d9, aB, ea, iw, ix int64
	var iy, G, eb, ec, H, bz, ed, ac, bA, bB, iz, bC, ee, iA, bD, ef int64
	var iB, bE, eg, iC, bF, eh, iD, bG, ei, iE, bH, ej, iF, bI, ek, iG int64
	var bJ, el, iH, bK, em, iI, bL, bM, iJ, bN, en, iK, bO, eo, iL, bP int64
	var ep, iM, bQ, bR, iN, bS, eq, iO, er, es, bT, et, iP, bU, eu, iQ int64
	var bV, ev, iR, bW, ew, iS, bX, ex, iT, iU, ey, iV, q, iW, iX, iY int64
	var ez, bY, eA, iZ, aC, eB, eC, eD float64
	_, _ = fE, hI
	ad = 0
	bj = 0
	bZ = -1
	if l0 == ad {
		bh = bZ
		goto j
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eE == 0 {
		goto aS
	}
aT:
	ae = 1
q:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(as == 0) == 0 {
		goto aU
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eL&16 == 0 {
		dD = ae
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aH = eM
	t = ad
	af = l0 + 24
	av = -1
	k = bj
s:
	if aH&8 != 0 {
		goto e
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	io = *(*int64)(unsafe.Add(a, uint32(eW)+24))
	if io&131072 == 0 {
		goto e
	}
	if av != -1 {
		bv = av
		goto t
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aw == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aw == 1 {
		goto aV
	}
	dT = 0
	ag = cd
	V = dT
	bm = -1
	ax = dT
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ce == 0 {
		goto aX
	}
	bn = *(*int64)(unsafe.Add(a, uint32(ce)+80))
	if uint64(V) < uint64(bn) {
		goto aY
	}
	dU = V
aZ:
	if uint64(bn) < uint64(V) {
		goto a0
	}
	dV = ax
a1:
	W = dU
	bo = dV
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	if cf == 0 {
		goto a3
	}
	bp = *(*int64)(unsafe.Add(a, uint32(cf)+80))
	if uint64(W) < uint64(bp) {
		goto a4
	}
	dW = W
a5:
	if uint64(bp) < uint64(W) {
		goto a6
	}
	dX = ax + 1
a7:
	ay = dW
	az = dX
a8:
	bq = ax + 2
	if aw&-2 != bq {
		ag = ag + 32
		V = ay
		bm = az
		ax = bq
		goto aW
	}
	if aw&1 == 0 {
		bu = ay
		Y = az
		goto u
	}
	X = ay
	br = az
	bs = bq
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(bs)<<4)))
	if cg == 0 {
		bu = X
		Y = br
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(cg)+80))
	if uint64(bt) < uint64(X) {
		goto ba
	}
	dY = bs
bb:
	if uint64(X) < uint64(bt) {
		goto bc
	}
	dZ = X
bd:
	bu = dZ
	Y = dY
u:
	if Y == -1 {
		bv = bu
		goto t
	}
	Z = 0
	eX = m.G0
	ah = eX - 16
	m.G0 = ah
	g = l0 + 8
	m.StepsLeft = b - 1
	d0 = Fn23991(m, l0, Y, g)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if d0 == 0 {
		s = Z
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(eZ+base.I32_wrap_i64(Y)<<4)))
	d1 = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	F = d0 + d1
	if base.B2i32(uint64(d1) <= uint64(F))&base.B2i32(0 <= F) == 0 {
		goto be
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+12)))
	if e0&8 == 0 {
		goto bf
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e2 = Fn23988(m, e1, F, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e2 < 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	ip = Fn23990(m, aI, ah+12, 4)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if ip != 4 {
		goto bh
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if e9 == 134695760 {
		goto bi
	}
	d2 = F
bj:
	cm = 1
	iq = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	if 4294967294 < uint64(iq) {
		aJ = cm
		goto v
	}
	ir = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	if 4294967294 < uint64(ir) {
		aJ = cm
		goto v
	}
	aJ = 0
v:
	if aJ != 0 {
		goto bk
	}
	d3 = 12
bl:
	d4 = d2 + d3
	if d4 < 0 {
		goto bm
	}
	s = d4
d:
	m.G0 = ah + 16
	if s != 0 {
		bw = s
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn24569(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return -1
y:
	bi = l0 + 8
	if bi != 0 {
		goto bn
	}
bo:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b - 1
	Fn24569(m, y)
	a = m.M
	b = m.StepsLeft
	goto y
j:
	m.StepsLeft = b
	return bh
aS:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eF&8 == 0 {
		ae = ad
		goto q
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if eG&4 != 0 {
		ae = ad
		goto q
	}
	goto aT
f:
	m.StepsLeft = b - 1
	Fn24108(m, l0)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	bh = 0
	goto j
r:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h7&8|dD == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h8 != 0 {
		goto bp
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dE == 3 {
		R = 0
		goto i
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if h9 != 0 {
		goto bq
	}
	dF = dE
br:
	if dF != 0 {
		goto bs
	}
bt:
	m.StepsLeft = b - 1
	iY = Fn23973(m, p, 0, 0, 15)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if iY < 0 {
		R = -1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 3
	R = 0
i:
	if 0 <= R {
		goto f
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig+12)))
	if ih == 22 {
		goto bu
	}
bv:
	S = l0 + 8
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dG == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	dH = Fn23965(m, dG)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto A
	}
	ik = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dI = il
bx:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dI
A:
	m.StepsLeft = b
	return -1
B:
	dN = 0
	aE = 12
	U = dN
	D = -1
	dO = as
	au = dN
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = eN + aE
	b6 = *(*int32)(unsafe.Add(a, uint32(J-12)))
	if b6 == 0 {
		E = D
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J-4)))
	if eO != 0 {
		goto C
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eP != 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b7 == 0 {
		E = D
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eQ == 0 {
		E = D
		goto k
	}
C:
	dP = *(*int64)(unsafe.Add(a, uint32(b6)+80))
	if uint64(D) < uint64(dP) {
		goto bz
	}
	dQ = dP
bA:
	E = dQ
k:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eR == 0 {
		goto bB
	}
	bk = U
	bl = dO
bC:
	dR = au + 1
	if uint64(dR) < uint64(bl) {
		aE = aE + 16
		U = bk
		D = E
		dO = bl
		au = dR
		goto by
	}
	if uint64(bk) < uint64(w) {
		goto z
	}
	aG = l0 + 24
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if base.B2i32(cc&8 == 0)|base.B2i32(uint64(w) < 2) != 0 {
		aH = cc
		t = y
		af = aG
		av = E
		k = w
		goto s
	}
	m.StepsLeft = b - 1
	Fn24536(m, y, base.I32_wrap_i64(w), 16, 15669)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = eV
	t = y
	af = aG
	av = E
	k = w
	goto s
bD:
	if x == 0 {
		goto f
	}
	if uint64(as) < uint64(T) {
		goto y
	}
	m.StepsLeft = b - 1
	b5 = Fn24568(m, base.I32_wrap_i64(T)<<4)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		bh = bZ
		goto j
	}
	y = b5
	w = T
	goto B
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aD = ae
	I = eH + 12
	dJ = as
	dK = bj
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	eI = *(*int32)(unsafe.Add(a, uint32(I-4)))
	if eI != 0 {
		goto bF
	}
	b2 = 1
	if b0&b2 != 0 {
		at = 0
		x = b2
		goto l
	}
	dL = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if b3 == 0 {
		at = dL
		x = aD
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if eJ != 0 {
		goto bG
	}
	b4 = aD
bH:
	at = dL
	x = b4
l:
	T = dK + at
	dM = dJ - 1
	if dM != 0 {
		aD = x
		I = I + 16
		dJ = dM
		dK = T
		goto bE
	}
	if T != 0 {
		goto bD
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eK&16 != 0 {
		y = 0
		w = bj
		goto B
	}
	dD = x
	goto r
bF:
	b1 = 1
	at = base.I64_extend_i32_u(b0^b1) & 255
	x = b1
	goto l
bG:
	b4 = 1
	goto bH
bz:
	dQ = D
	goto bA
bB:
	if uint64(w) <= uint64(U) {
		goto z
	}
	b8 = y + base.I32_wrap_i64(U)<<4
	*(*int64)(unsafe.Add(a, uint32(b8))) = au
	aF = 0
	b9 = l0 + 8
	m.StepsLeft = b - 1
	ca = Fn24054(m, l0, au, aF, b9)
	a = m.M
	b = m.StepsLeft
	if ca == aF {
		goto bI
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ca)+48))
	m.StepsLeft = b - 1
	eT = Fn24028(m, eS, 0, aF, b9)
	a = m.M
	b = m.StepsLeft
	cb = eT
bJ:
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = cb
	in = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bk = U + 1
	bl = in
	goto bC
bI:
	cb = 0
	goto bJ
a:
	m.StepsLeft = b
	return 0
D:
	ct = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r == ct {
		aP = ct
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cu != 0 {
		goto bK
	}
bL:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cv != 0 {
		goto bM
	}
bN:
	aP = 0
E:
	if aP == 0 {
		goto bO
	}
	bf = l0 + 8
	if bf != 0 {
		goto bP
	}
bQ:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn23975(m, h5)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto x
e:
	cn = -1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = K + 12
	fd = *(*int32)(unsafe.Add(a, uint32(K)))
	if fd != 0 {
		aN = cn
		aO = 28
		goto F
	}
	fe = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if fe == 1 {
		aN = cn
		aO = 18
		goto F
	}
	co = 0
	m.StepsLeft = b - 1
	it = Fn23973(m, K, co, 0, 8)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if it < 0 {
		cp = -1
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = 1
	aN = co
	aO = 0
F:
	if aM != 0 {
		goto bS
	}
bT:
	cp = aN
bR:
	if 0 <= cp {
		d5 = 0
		goto D
	}
	L = l0 + 8
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cq == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	cr = Fn23965(m, cq)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto G
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = fh
bV:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cs
G:
	goto x
w:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if fa != 0 {
		goto bW
	}
	fb = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if fb == 1 {
		goto bX
	}
	m.StepsLeft = b - 1
	is = Fn23973(m, z, 0, bw, 17)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if is < 0 {
		aj = -1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = 1
	aj = 0
m:
	if 0 <= aj {
		d5 = bw
		goto D
	}
	goto e
t:
	if bv == 0 {
		goto e
	}
	bw = bv
	goto w
aV:
	dS = 0
	X = dS
	br = -1
	bs = dS
	goto a9
aX:
	W = V
	bo = bm
	goto a2
aY:
	dU = bn
	goto aZ
a0:
	dV = bm
	goto a1
a3:
	ay = W
	az = bo
	goto a8
a4:
	dW = bp
	goto a5
a6:
	dX = bo
	goto a7
ba:
	dY = br
	goto bb
bc:
	dZ = bt
	goto bd
be:
	if g != 0 {
		goto bY
	}
bZ:
	s = Z
	goto d
bY:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	goto bZ
bf:
	s = F
	goto d
bg:
	if aI == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	ch = Fn23965(m, aI)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto H
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = e5
b1:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ci
H:
	s = Z
	goto d
b0:
	if g == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	ci = 0
	goto b1
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cj == 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	ck = Fn23965(m, cj)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto I
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = e8
b3:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cl
I:
	s = Z
	goto d
b2:
	if g == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	cl = 0
	goto b3
bi:
	d2 = F + 4
	goto bj
bk:
	d3 = 20
	goto bl
bm:
	if g != 0 {
		goto b4
	}
b5:
	s = Z
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	goto b5
bW:
	aK = z + 12
	if aK != 0 {
		goto b6
	}
b7:
	aj = -1
	goto m
b6:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = 28
	goto b7
bX:
	aL = z + 12
	if aL != 0 {
		goto b8
	}
b9:
	aj = -1
	goto m
b8:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = 18
	goto b9
bS:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	goto bT
bU:
	if L == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 18
	cs = 0
	goto bV
bK:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	fj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32, float64, int32))(m, fi, float64(0), fj)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto bL
bM:
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	fm = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	fn = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, fl, fm)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != 0 {
		aP = -1
		goto E
	}
	goto bN
bO:
	if base.B2i32(k == 0) == 0 {
		goto ca
	}
cb:
	cK = -1
	gn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	iy = Fn24032(m, gn)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if iy < 0 {
		bb = cK
		goto J
	}
	gq = m.G0
	o = gq - 160
	m.G0 = o
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = Fn24032(m, gr)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if G < 0 {
		goto cc
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gv&8 != 0 {
		goto cd
	}
ce:
	if k == 0 {
		goto K
	}
	a3 = t
	eb = k
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(a3)))
	cO = gx + gy<<4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cP != 0 {
		goto cg
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = gz
ch:
	m.StepsLeft = b - 1
	gA = Fn24046(m, l0, cQ, 512)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if 0 <= gA {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	q = -1
c:
	m.G0 = o + 160
	if q < 0 {
		bb = cK
		goto J
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	iW = Fn24032(m, hQ)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	bb = base.I32_wrap_i64(iW >> 63)
J:
	m.StepsLeft = b - 1
	Fn24569(m, t)
	a = m.M
	b = m.StepsLeft
	if bb < 0 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	hS = *(*int32)(unsafe.Add(a, uint32(n)))
	if hS != 0 {
		goto cj
	}
	hT = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if hT != 1 {
		goto ck
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if 2 <= uint32(dy) {
		goto cl
	}
	if dy != 1 {
		goto M
	}
	m.StepsLeft = b - 1
	hU = Fn23974(m, n)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if 0 <= hU {
		goto M
	}
	C = -1
g:
	if C == 0 {
		goto cm
	}
	Q = l0 + 8
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dA == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	dB = Fn23965(m, dA)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto N
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = hY
co:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dC
N:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn24060(m, hZ)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
L:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn23975(m, h1)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
cm:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn24060(m, h3)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto f
ca:
	e = l0 + 8
	ez = base.F64_convert_i64_u(k)
	aQ = t
	bx = 0
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.F64_div(base.F64_convert_i64_u(bx), ez)
	by = bx + 1
	eA = base.F64_div(base.F64_convert_i64_u(by), ez)
	cw = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if j == cw {
		aR = cw
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = eA
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = bY
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cx == 0 {
		goto P
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(j)+32))
	aC = base.F64_add(base.F64_mul(base.F64_sub(eA, bY), float64(0)), bY)
	eB = *(*float64)(unsafe.Add(a, uint32(j)+40))
	cy = 0
	eC = float64(1)
	if base.B2i32(base.F64_lt(iZ, base.F64_sub(aC, eB)) == cy)&(base.B2i32(base.F64_lt(eB, eC) == cy)|base.F64_ne(aC, eC)) != 0 {
		goto P
	}
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32, float64, int32))(m, fp, aC, fq)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = aC
P:
	cz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cz != 0 {
		goto cq
	}
cr:
	aR = 0
O:
	if aR != 0 {
		goto cs
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = *(*int64)(unsafe.Add(a, uint32(aQ)))
	A = fw + base.I32_wrap_i64(aA)<<4
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h != 0 {
		goto ct
	}
cu:
	f = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ak != 0 {
		al = 1
		goto Q
	}
	if f != 0 {
		goto cv
	}
cw:
	cA = 0
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fy&8 == cA {
		al = cA
		goto Q
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	al = base.B2i32(fz&4 == 0)
Q:
	aS = A + 4
	if f != 0 {
		aT = al
		am = aS
		goto R
	}
	m.StepsLeft = b - 1
	d = Fn24568(m, 112)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	if d != 0 {
		i = d
		aW = aS
		aX = al
		goto n
	}
	if e != 0 {
		goto cz
	}
b:
	m.StepsLeft = b - 1
	Fn24569(m, t)
	a = m.M
	b = m.StepsLeft
	goto L
cq:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	ft = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	fu = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, fs, ft)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != 0 {
		aR = -1
		goto O
	}
	goto cr
h:
	if by != k {
		aQ = aQ + 16
		bx = by
		goto cp
	}
	goto cb
cs:
	if e != 0 {
		goto cA
	}
cB:
	goto b
cA:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 32
	goto cB
ct:
	iu = *(*int64)(unsafe.Add(a, uint32(h)+80))
	if uint64(iu) < uint64(d5) {
		goto h
	}
	goto cu
n:
	m.StepsLeft = b - 1
	fM = Fn24042(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM < 0 {
		goto b
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fO&8 != 0 {
		goto cC
	}
cD:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d6 = Fn24032(m, fQ)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if d6 < 0 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = d6
	if aX != 0 {
		goto cF
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+92)))
	if fY != 1 {
		goto cG
	}
cH:
	m.StepsLeft = b - 1
	f1 = Fn24046(m, l0, i, 256)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d7 = Fn23991(m, l0, aA, e)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if d7 == 0 {
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f5 = Fn23988(m, f4, d7, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 < 0 {
		goto cI
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	f9 = m.G0
	ao = f9 + -8192
	m.G0 = ao
	ap = l0 + 8
	eD = base.F64_convert_i64_u(d8)
	ab = d8
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto cK
	}
	a0 = -1
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	d9 = 8192
	if uint64(d9) <= uint64(ab) {
		goto cL
	}
	aB = ab
cM:
	m.StepsLeft = b - 1
	gb = Fn24021(m, ga, ao, aB, ap)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb < 0 {
		aq = a0
		goto o
	}
	m.StepsLeft = b - 1
	gd = Fn24024(m, l0, ao, aB)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd < 0 {
		aq = a0
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ea = ab - aB
	m.StepsLeft = b - 1
	gg = Fn24061(m, gf, base.F64_div(base.F64_sub(eD, base.F64_convert_i64_u(ea)), eD))
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg == 0 {
		ab = ea
		goto cJ
	}
	if ap != 0 {
		goto cN
	}
cO:
	aq = a0
o:
	m.G0 = ao - -8192
	if aq < 0 {
		goto b
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if gi&8 == 0 {
		goto h
	}
	cJ = 1
	iw = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if 4294967294 < uint64(iw) {
		a1 = cJ
		goto S
	}
	ix = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if 4294967294 < uint64(ix) {
		a1 = cJ
		goto S
	}
	a1 = 0
S:
	m.StepsLeft = b - 1
	gj = Fn24114(m, l0, i, a1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj < 0 {
		goto b
	}
	goto h
R:
	if h == 0 {
		i = f
		aW = am
		aX = aT
		goto n
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if cB == 0 {
		goto cP
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&16 == 0 {
		goto cQ
	}
cR:
	if l&4 == 0 {
		goto cS
	}
cT:
	an = 0
	fE = base.B2i32(ak != an)
	if l&1 == an {
		goto cU
	}
	if l&64 != 0 {
		goto p
	}
	if ak != an {
		aV = 0
		goto T
	}
cV:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+92)))
	aV = fH
T:
	*(*uint16)(unsafe.Add(a, uint32(f)+92)) = uint16(aV)
p:
	if l&8 == 0 {
		goto cW
	}
cX:
	if l&2 == 0 {
		goto cY
	}
cZ:
	if l&32 == 0 {
		goto c0
	}
c1:
	if l&128 == 0 {
		goto c2
	}
U:
	if cB == 0 {
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(am)))
	i = fL
	aW = am
	aX = aT
	goto n
c3:
	aT = 1
	am = A + 4
	goto R
cv:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fx&65 != 0 {
		goto c3
	}
	goto cw
cx:
	if h != 0 {
		goto c4
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	m.StepsLeft = b - 1
	Fn2623(m, d+52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = B
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = -2118778880
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aa
c5:
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto cy
c4:
	base.MemoryCopy(m, d, h, int32(112))
	goto c5
cz:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto b
cP:
	if e != 0 {
		goto c6
	}
c7:
	goto U
c6:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 20
	goto c7
cQ:
	fB = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = fB
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(fC)
	goto cR
cS:
	fD = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = fD
	goto cT
cU:
	if ak != an {
		goto c8
	}
	fF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = fG
	if l&64 == 0 {
		goto cV
	}
	goto p
c8:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	if l&64 == aU {
		aV = aU
		goto T
	}
	goto p
cW:
	iv = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = iv
	goto cX
cY:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = fI
	goto cZ
c0:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fJ
	goto c1
c2:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = fK
	goto U
cC:
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 65535
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8
	fP = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(fP)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1310720
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = aY
	*(*uint16)(unsafe.Add(a, uint32(u)+68)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = aY
	goto cD
cE:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cC == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	cD = Fn23965(m, cC)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = fT
da:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cE
V:
	goto b
c9:
	if e == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	cE = 0
	goto da
db:
	m.StepsLeft = b - 1
	gl = Fn24113(m, l0, cF, i)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if 0 <= gl {
		goto h
	}
	goto b
cF:
	cF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cF != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	aZ = Fn24104(m, l0, aA, 8, 0, e)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if aZ == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fV = Fn24113(m, l0, aZ, i)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23996(m, aZ)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if 0 <= fV {
		goto h
	}
	goto b
cG:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	f0 = fZ & 65527
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(f0)
	goto cH
cI:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cG == 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	cH = Fn23965(m, cG)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto W
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = f8
dd:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cI
W:
	goto b
dc:
	if e == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	cI = 0
	goto dd
cK:
	aq = 0
	goto o
cL:
	aB = d9
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = 32
	goto cO
cc:
	N = l0 + 8
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cL == 0 {
		goto de
	}
	m.StepsLeft = b - 1
	cM = Fn23965(m, cL)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(N))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = gu
df:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cN
X:
	q = -1
	goto c
de:
	if N == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 18
	cN = 0
	goto df
cd:
	a2 = 0
	m.StepsLeft = b - 1
	gw = Fn2141(m, a2, a2, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o + 44
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = gw
	goto ce
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	H = -1
	gC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bz = Fn24032(m, gC)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if bz < 0 {
		goto dg
	}
	a4 = o + 48
	ed = 98
	cU = 0
	if a4 == 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	cW = Fn24568(m, 24)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		a6 = cU
		goto Y
	}
	v = cW
	cX = a4
di:
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cX
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(gG)
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(base.B2i32(a4 == 0))
	a6 = v
Y:
	c = a6
dj:
	if c == 0 {
		goto dk
	}
	cY = 0
	ac = bz - G
	if base.B2i32(base.B2i32(65535 < uint64(k))|base.B2i32(4294967295 < uint64(G)) == cY)&base.B2i32(uint64(ac) < 4294967296) == cY {
		goto dl
	}
dm:
	di = 4
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hd != 1 {
		goto Z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bR = bQ + base.I64_extend_i32_u(di)
	if uint64(bR) < uint64(bQ) {
		goto Z
	}
	iN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bR) <= uint64(iN) {
		goto dn
	}
Z:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(he)
aa:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hf != 1 {
		goto ab
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bS) {
		goto ab
	}
	eq = bS + 4
	iO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eq) <= uint64(iO) {
		goto do
	}
ab:
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hg)
ac:
	er = 65535
	if uint64(er) <= uint64(k) {
		goto dp
	}
	es = k
dq:
	ar = base.I32_wrap_i64(es)
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hh != 1 {
		goto ad
	}
	bT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bT) {
		goto ad
	}
	et = bT + 2
	iP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(et) <= uint64(iP) {
		goto dr
	}
ad:
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hi)
ae:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hk != 1 {
		goto af
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bU) {
		goto af
	}
	eu = bU + 2
	iQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eu) <= uint64(iQ) {
		goto ds
	}
af:
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hl)
ag:
	if 4294967294 < uint64(ac) {
		goto dt
	}
	dp = base.I32_wrap_i64(ac)
du:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hn != 1 {
		goto ah
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bV) {
		goto ah
	}
	ev = bV + 4
	iR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ev) <= uint64(iR) {
		goto dv
	}
ah:
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ho)
ai:
	if 4294967294 < uint64(G) {
		goto dw
	}
	dr = base.I32_wrap_i64(G)
dx:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hp != 1 {
		goto aj
	}
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bW) {
		goto aj
	}
	ew = bW + 4
	iS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ew) <= uint64(iS) {
		goto dy
	}
aj:
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hq)
ak:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hr != 0 {
		goto dz
	}
	dt = 32
dA:
	P = *(*int32)(unsafe.Add(a, uint32(l0+dt)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hs&8 != 0 {
		a8 = 22
		goto al
	}
	du = 0
	if P == du {
		a8 = du
		goto al
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	a8 = ht
al:
	dv = a8 & 65535
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hu != 1 {
		goto am
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bX) {
		goto am
	}
	ex = bX + 2
	iT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ex) <= uint64(iT) {
		goto dB
	}
am:
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hv)
an:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hx == 0 {
		goto dC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hB == 1 {
		goto dD
	}
	ey = 0
dE:
	m.StepsLeft = b - 1
	hC = Fn24024(m, l0, hA, ey)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if c != 0 {
		goto dF
	}
dG:
	if hC < 0 {
		q = H
		goto c
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hG&8 != 0 {
		goto dH
	}
	if P == 0 {
		goto ao
	}
	hN = *(*int32)(unsafe.Add(a, uint32(P)))
	iV = int64(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	m.StepsLeft = b - 1
	hO = Fn24024(m, l0, hN, iV)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO < 0 {
		q = H
		goto c
	}
ao:
	q = ac
	goto c
cg:
	cQ = cP
	goto ch
ci:
	ec = eb - 1
	if ec == 0 {
		goto K
	}
	a3 = a3 + 16
	eb = ec
	goto cf
dg:
	O = l0 + 8
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cR == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	cS = Fn23965(m, cR)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto ap
	}
	gE = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = gF
dJ:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cT
ap:
	q = H
	goto c
dI:
	if O == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 18
	cT = 0
	goto dJ
dh:
	m.StepsLeft = b - 1
	a5 = Fn24568(m, base.I32_wrap_i64(ed))
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		a6 = cU
		goto Y
	}
	m.StepsLeft = b - 1
	cV = Fn24568(m, 24)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		v = cV
		cX = a5
		goto di
	}
	m.StepsLeft = b - 1
	Fn24569(m, a5)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto dj
dk:
	a7 = l0 + 8
	if a7 != 0 {
		goto dK
	}
dL:
	q = H
	goto c
dK:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = 14
	goto dL
dl:
	cZ = 4
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gH != 1 {
		goto aq
	}
	bA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bB = bA + base.I64_extend_i32_u(cZ)
	if uint64(bB) < uint64(bA) {
		goto aq
	}
	iz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bB) <= uint64(iz) {
		goto dM
	}
aq:
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gI)
ar:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gJ != 1 {
		goto as
	}
	bC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bC) {
		goto as
	}
	ee = bC + 8
	iA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ee) <= uint64(iA) {
		goto dN
	}
as:
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gK)
at:
	gL = 45
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gM != 1 {
		goto au
	}
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bD) {
		goto au
	}
	ef = bD + 2
	iB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ef) <= uint64(iB) {
		goto dO
	}
au:
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gN)
av:
	gP = 45
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gQ != 1 {
		goto aw
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(bE) {
		goto aw
	}
	eg = bE + 2
	iC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eg) <= uint64(iC) {
		goto dP
	}
aw:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gR)
ax:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gT != 1 {
		goto ay
	}
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bF) {
		goto ay
	}
	eh = bF + 4
	iD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eh) <= uint64(iD) {
		goto dQ
	}
ay:
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gU)
az:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gV != 1 {
		goto aA
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bG) {
		goto aA
	}
	ei = bG + 4
	iE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ei) <= uint64(iE) {
		goto dR
	}
aA:
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gW)
aB:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gX != 1 {
		goto aC
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bH) {
		goto aC
	}
	ej = bH + 8
	iF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ej) <= uint64(iF) {
		goto dS
	}
aC:
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gY)
aD:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gZ != 1 {
		goto aE
	}
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bI) {
		goto aE
	}
	ek = bI + 8
	iG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ek) <= uint64(iG) {
		goto dT
	}
aE:
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g0)
aF:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g1 != 1 {
		goto aG
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bJ) {
		goto aG
	}
	el = bJ + 8
	iH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(el) <= uint64(iH) {
		goto dU
	}
aG:
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g2)
aH:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g3 != 1 {
		goto aI
	}
	bK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bK) {
		goto aI
	}
	em = bK + 8
	iI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(em) <= uint64(iI) {
		goto dV
	}
aI:
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g4)
aJ:
	dc = 4
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g5 != 1 {
		goto aK
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bM = bL + base.I64_extend_i32_u(dc)
	if uint64(bM) < uint64(bL) {
		goto aK
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bM) <= uint64(iJ) {
		goto dW
	}
aK:
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g6)
aL:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g7 != 1 {
		goto aM
	}
	bN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bN) {
		goto aM
	}
	en = bN + 4
	iK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(en) <= uint64(iK) {
		goto dX
	}
aM:
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g8)
aN:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g9 != 1 {
		goto aO
	}
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bO) {
		goto aO
	}
	eo = bO + 8
	iL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(eo) <= uint64(iL) {
		goto dY
	}
aO:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ha)
aP:
	dg = 1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hb != dg {
		goto aQ
	}
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(bP) {
		goto aQ
	}
	ep = bP + 4
	iM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ep) <= uint64(iM) {
		goto dZ
	}
aQ:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hc)
aR:
	goto dm
dM:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c0 == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB
	base.MemoryCopy(m, c0+base.I32_wrap_i64(bA), int32(9076905), cZ)
	goto ar
dN:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c1 == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ee
	*(*int64)(unsafe.Add(a, uint32(c1+base.I32_wrap_i64(bC)))) = 44
	goto at
dO:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c2 == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ef
	c3 = c2 + base.I32_wrap_i64(bD)
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(c3)+1)) = uint8(gO)
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(gL)
	goto av
dP:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c4 == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eg
	c5 = c4 + base.I32_wrap_i64(bE)
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(c5)+1)) = uint8(gS)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(gP)
	goto ax
dQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c6 == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(c6+base.I32_wrap_i64(bF)))) = 0
	goto az
dR:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c7 == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ei
	*(*int32)(unsafe.Add(a, uint32(c7+base.I32_wrap_i64(bG)))) = 0
	goto aB
dS:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c8 == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ej
	*(*int64)(unsafe.Add(a, uint32(c8+base.I32_wrap_i64(bH)))) = k
	goto aD
dT:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c9 == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ek
	*(*int64)(unsafe.Add(a, uint32(c9+base.I32_wrap_i64(bI)))) = k
	goto aF
dU:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if da == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = el
	*(*int64)(unsafe.Add(a, uint32(da+base.I32_wrap_i64(bJ)))) = ac
	goto aH
dV:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if db == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = em
	*(*int64)(unsafe.Add(a, uint32(db+base.I32_wrap_i64(bK)))) = G
	goto aJ
dW:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dd == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bM
	base.MemoryCopy(m, dd+base.I32_wrap_i64(bL), int32(9076900), dc)
	goto aL
dX:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if de == 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = en
	*(*int32)(unsafe.Add(a, uint32(de+base.I32_wrap_i64(bN)))) = 0
	goto aN
dY:
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if df == 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eo
	*(*int64)(unsafe.Add(a, uint32(df+base.I32_wrap_i64(bO)))) = bz
	goto aP
dZ:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dh == 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(dh+base.I32_wrap_i64(bP)))) = dg
	goto aR
dn:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dj == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bR
	base.MemoryCopy(m, dj+base.I32_wrap_i64(bQ), int32(9076910), di)
	goto aa
do:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dk == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(bS)))) = 0
	goto ac
dp:
	es = er
	goto dq
dr:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dl == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = et
	dm = dl + base.I32_wrap_i64(bT)
	hj = int32(uint32(ar) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dm)+1)) = uint8(hj)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(ar)
	goto ae
ds:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dn == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eu
	do = dn + base.I32_wrap_i64(bU)
	hm = int32(uint32(ar) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(do)+1)) = uint8(hm)
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(ar)
	goto ag
dt:
	dp = -1
	goto du
dv:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ev
	*(*int32)(unsafe.Add(a, uint32(dq+base.I32_wrap_i64(bV)))) = dp
	goto ai
dw:
	dr = -1
	goto dx
dy:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ds == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ew
	*(*int32)(unsafe.Add(a, uint32(ds+base.I32_wrap_i64(bW)))) = dr
	goto ak
dz:
	dt = 36
	goto dA
dB:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dw == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ex
	dx = dw + base.I32_wrap_i64(bX)
	hw = int32(uint32(dv) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dx)+1)) = uint8(hw)
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dv)
	goto an
dC:
	a9 = l0 + 8
	if a9 != 0 {
		goto d0
	}
d1:
	if c != 0 {
		goto d2
	}
d3:
	q = H
	goto c
d0:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = 20
	goto d1
d2:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hy == 1 {
		goto d4
	}
d5:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	goto d3
d4:
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24569(m, hz)
	a = m.M
	b = m.StepsLeft
	goto d5
dD:
	iU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ey = iU
	goto dE
dF:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hE == 1 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	goto dG
d6:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24569(m, hF)
	a = m.M
	b = m.StepsLeft
	goto d7
dH:
	hH = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = hH
	ba = o + 16
	m.StepsLeft = b - 1
	hI = Fn24523(m, ba, 23, 8826404, o)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hK = Fn24556(m, ba)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hL = Fn24024(m, l0, ba, base.I64_extend_i32_u(hK))
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if 0 <= hL {
		goto ao
	}
	q = H
	goto c
cj:
	bc = n + 12
	if bc != 0 {
		goto d8
	}
d9:
	C = -1
	goto g
d8:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = 28
	goto d9
ck:
	bd = n + 12
	if bd != 0 {
		goto ea
	}
eb:
	C = -1
	goto g
ea:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = 18
	goto eb
cl:
	be = n + 12
	if be != 0 {
		goto ec
	}
ed:
	C = -1
	goto g
ec:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = 29
	goto ed
M:
	m.StepsLeft = b - 1
	iX = Fn23973(m, n, 0, 0, 9)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if !(iX < 0) {
		dz = 0
		*(*int32)(unsafe.Add(a, uint32(n)+36)) = dz
		C = dz
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 2
	C = -1
	goto g
cn:
	if Q == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 18
	dC = 0
	goto co
bP:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = 32
	goto bQ
bp:
	bg = p + 12
	if bg != 0 {
		goto ee
	}
ef:
	R = -1
	goto i
ee:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = 28
	goto ef
bq:
	m.StepsLeft = b - 1
	ia = Fn23974(m, p)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia < 0 {
		R = -1
		goto i
	}
	ic = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dF = ic
	goto br
bs:
	m.StepsLeft = b - 1
	Fn23975(m, p)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto bt
bu:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+12)+4))
	if ij == 44 {
		goto f
	}
	goto bv
bw:
	if S == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 18
	dI = 0
	goto bx
bn:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = 20
	goto bo
}
